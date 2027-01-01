#!/usr/bin/env bash
# ArfaTunnel v0.3.0 standalone Linux installer (AGPL-3.0).
# Installs only the local CLI binary; no remote enrollment, service or firewall changes.
set -Eeuo pipefail
umask 077
die() { printf 'ArfaTunnel: %s\n' "$*" >&2; exit 1; }
version=v0.3.0
url=https://github.com/ahmadreza0000/ArfaTunnel/releases/download/v0.3.0/arfatunnel-linux-amd64
checksum=593c5c42e76a23e801bc1794775150c53de151122cfc07b534c85f28e97296d8
mode="${1:---install}"
[[ $# -le 1 && ( "$mode" == --install || "$mode" == --check ) ]] || die 'Usage: bash install-node.sh [--install|--check]'
[[ "$(uname -s)" == Linux && "$(uname -m)" == x86_64 ]] || die 'This release supports Linux x86_64 only.'
for cmd in curl sha256sum install mktemp; do command -v "$cmd" >/dev/null || die "Required command missing: $cmd"; done
if [[ "$mode" == --install ]]; then
  [[ "$(id -u)" == 0 ]] || die 'Run with sudo or as root.'
  command -v systemctl >/dev/null || die 'A systemd Linux host is required.'
  [[ ! -e /usr/local/bin/arfatunnel && ! -L /usr/local/bin/arfatunnel && ! -e /etc/arfatunnel && ! -L /etc/arfatunnel ]] || die 'Existing ArfaTunnel installation detected; refusing to overwrite.'
fi
work=$(mktemp -d)
stage=''
installed=0
made_cfg=0
cleanup() {
  [[ -z "$stage" ]] || rm -f -- "$stage"
  rm -rf -- "$work"
  if [[ "$installed" == 0 && "$made_cfg" == 1 ]]; then rmdir /etc/arfatunnel 2>/dev/null || true; fi
}
trap cleanup EXIT
printf 'Downloading %s from the pinned release...\n' "$version"
curl --proto '=https' --proto-redir '=https' --tlsv1.2 --fail --location --silent --show-error --retry 2 --connect-timeout 15 --max-time 240 "$url" -o "$work/arfatunnel"
printf '%s  %s\n' "$checksum" "$work/arfatunnel" | sha256sum -c - || die 'Checksum mismatch.'
chmod 0755 "$work/arfatunnel"
actual=$("$work/arfatunnel" -v | head -n 1) || die 'Binary cannot run. Check libc and libpcap runtime dependencies.'
[[ "$actual" == "$version" ]] || die 'Version mismatch.'
printf 'Verified %s (SHA256 and executable).\n' "$actual"
if [[ "$mode" == --check ]]; then
  echo 'Check only: no files installed and no services changed.'
  exit 0
fi
stage=$(mktemp /usr/local/bin/.arfatunnel.XXXXXX)
install -m 0755 "$work/arfatunnel" "$stage"
mkdir -m 0700 /etc/arfatunnel
made_cfg=1
ln -- "$stage" /usr/local/bin/arfatunnel
installed=1
echo 'Installed /usr/local/bin/arfatunnel'
echo 'Run: sudo arfatunnel'
echo 'No tunnel, firewall rule or remote management agent was configured automatically.'
