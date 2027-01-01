#!/usr/bin/env python3
"""Enroll an ArfaTunnel node, install its engine, and run a restricted HTTPS heartbeat."""
import argparse
import getpass
import hashlib
import json
import os
import pathlib
import re
import secrets
import shutil
import subprocess
import sys
import tempfile
import time
import urllib.error
import urllib.parse
import urllib.request

STATE = pathlib.Path("/etc/arfatunnel-agent")
CONFIG = STATE / "identity.json"
PROGRAM = pathlib.Path("/usr/local/lib/arfatunnel-agent/connect.py")
UNIT = pathlib.Path("/etc/systemd/system/arfatunnel-agent.service")
ENGINE = pathlib.Path("/usr/local/bin/arfatunnel")
ENGINE_HASH = "f10cb5300234ca2b15fe164f8b1cf0b960f9dcccf6498a094b1a5d6a7b641e79"
RELEASE = "https://github.com/ahmadreza0000/ArfaTunnel/releases/download/v0.4.0/arfatunnel-linux-amd64"

class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args):
        return None

def send(cfg, invite=None):
    data = {"id": cfg["id"]}
    if invite:
        data["key"] = cfg["key"]
    req = urllib.request.Request(cfg["panel"] + "/api/https-node/contact",
        data=json.dumps(data).encode(), headers={"Authorization": "Bearer " + (invite or cfg["key"]),
        "Content-Type": "application/json"})
    with urllib.request.build_opener(NoRedirect()).open(req, timeout=15) as result:
        return json.load(result)["name"]

def save(path, data, mode):
    path.parent.mkdir(parents=True, exist_ok=True)
    fd, tmp = tempfile.mkstemp(dir=path.parent)
    try:
        with os.fdopen(fd, "wb") as f:
            f.write(data)
            os.fchmod(f.fileno(), mode)
            f.flush()
            os.fsync(f.fileno())
        os.replace(tmp, path)
    finally:
        pathlib.Path(tmp).unlink(missing_ok=True)

def install_engine():
    if ENGINE.exists():
        version = subprocess.check_output([str(ENGINE), "-v"], text=True).splitlines()[0]
        if version not in ("v0.3.0", "v0.4.0"):
            raise ValueError("Unexpected installed ArfaTunnel version")
        print("Using existing engine", version)
        return
    if os.uname().machine != "x86_64":
        raise ValueError("The packaged engine requires Linux x86_64.")
    with tempfile.TemporaryDirectory(dir=ENGINE.parent) as tmp:
        stage = pathlib.Path(tmp) / "engine"
        subprocess.run(["curl","-fsSL","--proto","=https","--proto-redir","=https",
            "--connect-timeout","15","--max-time","240","-o",str(stage),RELEASE],check=True)
        if hashlib.sha256(stage.read_bytes()).hexdigest() != ENGINE_HASH:
            raise ValueError("Engine checksum mismatch")
        stage.chmod(0o755)
        if subprocess.check_output([str(stage),"-v"],text=True).splitlines()[0] != "v0.4.0":
            raise ValueError("Engine version mismatch")
        os.link(stage, ENGINE)

def install(panel):
    if os.geteuid() != 0:
        raise ValueError("Run as root")
    panel = panel.rstrip("/")
    parts = urllib.parse.urlsplit(panel)
    if parts.scheme != "https" or not parts.hostname or parts.username or parts.password or parts.query or parts.fragment:
        raise ValueError("Use the full HTTPS panel address")
    STATE.mkdir(mode=0o700,parents=True,exist_ok=True)
    import fcntl
    lock = (STATE / "install.lock").open("a")
    fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
    cfg = json.loads(CONFIG.read_text()) if CONFIG.exists() else None
    if cfg and cfg["panel"] != panel:
        raise ValueError("Existing registration belongs to another panel")
    name = None
    if cfg:
        try:
            name = send(cfg)
        except urllib.error.HTTPError as ex:
            if ex.code != 401: raise
    if name is None:
        code = getpass.getpass("Pairing code from Servers > HTTPS nodes: ").strip()
        if not re.fullmatch(r"[0-9a-f]{24}\.[0-9a-f]{64}",code):
            raise ValueError("Invalid pairing code format")
        node, invite = code.split(".")
        cfg = {"panel":panel,"id":node,"key":secrets.token_hex(32)}
        # Keep a recoverable identity if the response is lost after the server commits.
        pending = STATE / "pending.json"
        if pending.exists():
            old = json.loads(pending.read_text())
            if old["panel"] == panel and old["id"] == node:
                cfg = old
        save(pending,json.dumps(cfg).encode(),0o600)
        try:
            name = send(cfg,invite)
        except urllib.error.HTTPError as ex:
            if ex.code != 401: raise
            name = send(cfg)
        os.replace(pending,CONFIG)
    install_engine()
    save(PROGRAM,pathlib.Path(__file__).read_bytes(),0o755)
    PROGRAM.parent.chmod(0o755)
    save(UNIT,b"""[Unit]
Description=ArfaTunnel outbound HTTPS node
After=network-online.target
Wants=network-online.target
[Service]
Type=simple
DynamicUser=yes
LoadCredential=identity:/etc/arfatunnel-agent/identity.json
ExecStart=/usr/bin/python3 -I /usr/local/lib/arfatunnel-agent/connect.py --heartbeat
NoNewPrivileges=yes
ProtectSystem=strict
ProtectHome=yes
PrivateTmp=yes
RestrictAddressFamilies=AF_UNIX AF_INET AF_INET6
Restart=on-failure
RestartSec=10
[Install]
WantedBy=multi-user.target
""",0o644)
    subprocess.run(["systemctl","daemon-reload"],check=True)
    subprocess.run(["systemctl","enable","arfatunnel-agent"],check=True)
    subprocess.run(["systemctl","restart","arfatunnel-agent"],check=True)
    subprocess.run(["systemctl","is-active","--quiet","arfatunnel-agent"],check=True)
    print("Paired:",name,"— open Servers > HTTPS nodes.")

def heartbeat():
    cfg=json.loads((pathlib.Path(os.environ["CREDENTIALS_DIRECTORY"])/"identity").read_text())
    while True:
        try:
            send(cfg)
        except (ValueError,OSError) as exc:
            print("Panel contact failed:",str(exc),file=sys.stderr,flush=True)
        time.sleep(30)

if __name__ == "__main__":
    args = argparse.ArgumentParser()
    args.add_argument("--panel")
    args.add_argument("--heartbeat",action="store_true")
    opts=args.parse_args()
    try:
        if opts.heartbeat: heartbeat()
        elif opts.panel: install(opts.panel)
        else: args.error("--panel https://your-panel is required")
    except (OSError,ValueError,subprocess.SubprocessError) as e:
        sys.exit("ArfaTunnel: "+str(e))
