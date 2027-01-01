#!/usr/bin/env bash
# Independent ArfaTunnel fresh installation. Does not access BackPack state.
set -Eeuo pipefail
umask 077
die(){ printf 'ERROR: %s\n' "$*" >&2; exit 1; }
[[ "$(id -u)" == 0 ]] || die 'Run as root.'
[[ $# == 3 && "$1" == "--panel" ]] || die "Usage: sudo bash $0 --panel /path/arfatunnel-binary SHA256"
src=$2; sum=$3
[[ -f "$src" && ! -L "$src" && "$sum" =~ ^[a-f0-9]{64}$ ]] || die 'Invalid binary or checksum.'
actual=$(sha256sum "$src"); [[ "${actual%% *}" == "$sum" ]] || die 'Checksum mismatch.'
bin=/usr/local/bin/arfatunnel; cfg=/etc/arfatunnel; unit=/etc/systemd/system/arfatunnel-webui.service
[[ ! -e "$bin" && ! -L "$bin" && ! -e "$unit" && ! -L "$unit" && ! -e "$cfg" && ! -L "$cfg" ]] || die 'ArfaTunnel paths already exist; refusing to overwrite.'
command -v systemctl >/dev/null || die 'systemd required.'
command -v ss >/dev/null || die 'ss required.'
if ss -H -ltn | awk '{print $4}' | grep -Eq ':17777$'; then die 'Port 17777 in use.'; fi
stage=$(mktemp /usr/local/bin/.arfatunnel.XXXXXX)
made_bin=0; made_cfg=0; made_unit=0; done_ok=0
cleanup(){
 if (( done_ok == 0 )); then
   if (( made_unit )); then systemctl disable --now arfatunnel-webui.service >/dev/null 2>&1 || true; rm -f "$unit"; systemctl daemon-reload || true; fi
   if (( made_bin )); then rm -f "$bin"; fi
   if (( made_cfg )); then rm -rf "$cfg"; fi
 fi
 rm -f "$stage"
}
trap cleanup EXIT
install -m 0755 "$src" "$stage"
[[ "$("$stage" -v | head -n1)" == "v0.3.0" ]] || die 'Not an ArfaTunnel v0.3.0 image or runtime dependencies missing.'
mkdir -m 0700 "$cfg"; made_cfg=1
# Store strong generated password; never print it to stdout.
python3 - "$cfg/webui.json" <<'PYCFG'
import os,json,secrets,sys
fd=os.open(sys.argv[1], os.O_WRONLY|os.O_CREAT|os.O_EXCL,0o600)
with os.fdopen(fd,"w") as f:
 json.dump({"password":secrets.token_urlsafe(27),"port":17777,"base_path":"/","https":False},f)
PYCFG
ln -- "$stage" "$bin"; made_bin=1
( set -o noclobber; cat > "$unit" <<'UNIT'
[Unit]
Description=ArfaTunnel local management panel
After=network.target

[Service]
Type=simple
ExecStart=/usr/local/bin/arfatunnel --webui
Restart=on-failure
RestartSec=3
UMask=0077
LimitNOFILE=1048576

[Install]
WantedBy=multi-user.target
UNIT
)
made_unit=1
systemctl daemon-reload
systemctl enable --now arfatunnel-webui.service
for _ in {1..20}; do
 if systemctl is-active --quiet arfatunnel-webui.service && curl -fsS --max-time 2 http://127.0.0.1:17777/login >/dev/null; then
   if ! ss -H -ltn 'sport = :17777' | awk '{print $4}' | grep -qx '127.0.0.1:17777'; then die 'Expected loopback listener was not found.'; fi
   done_ok=1
   echo 'ArfaTunnel active at http://127.0.0.1:17777/ (SSH forwarding; no public port).'
   exit 0
 fi
 sleep 1
done
die 'Panel did not become healthy; rolling back this fresh installation.'
