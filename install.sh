#!/usr/bin/env bash
# SubMaster installer (Iran server). Asks nothing: installs the panel with a
# free random panel port, a free random subscription port, two secret paths
# and a random login, then opens the SSH menu. Running it again updates the
# binary and keeps every setting.
#   bash <(curl -fsSL https://raw.githubusercontent.com/sahand363/submaster/main/install.sh)
# A given version:  bash <(curl -fsSL …/install.sh) v0.1.0
set -euo pipefail
REPO="sahand363/submaster"
BIN=/usr/local/bin/submaster
DIR=/etc/submaster
LOG=/var/log/submaster-install.log
step(){ printf '\r\033[K[%3s%%] %s\n' "$1" "$2"; }
logtail(){ echo "----- last 20 lines of $LOG -----"; tail -n 20 "$LOG" 2>/dev/null; echo "-----"; }
fail(){ echo; echo "ERROR: $*"; logtail; echo "Full log: $LOG"; exit 1; }

[ "$(id -u)" -eq 0 ] || { echo "Run as root"; exit 1; }
: > "$LOG"
step 5 "Checking system"
command -v curl >/dev/null || { apt-get update -qq >>"$LOG" 2>&1 && apt-get install -y -qq curl >>"$LOG" 2>&1; } || fail "curl is required"
command -v systemctl >/dev/null || fail "systemd is required"
case "$(uname -m)" in
  x86_64|amd64) ARCH=amd64 ;;
  aarch64|arm64) ARCH=arm64 ;;
  *) fail "Unsupported architecture: $(uname -m)" ;;
esac
VER="${1:-latest}"
if [ "$VER" = "latest" ]; then BASE="https://github.com/$REPO/releases/latest/download"
else BASE="https://github.com/$REPO/releases/download/$VER"; fi

step 15 "Downloading SubMaster ($ARCH)"
TMP=$(mktemp -d); trap 'rm -rf "$TMP"' EXIT
curl -fsSL --retry 3 "$BASE/submaster-linux-$ARCH" -o "$TMP/submaster-linux-$ARCH" >>"$LOG" 2>&1 || fail "download failed ($BASE)"
curl -fsSL --retry 3 "$BASE/SHA256SUMS" -o "$TMP/SHA256SUMS" >>"$LOG" 2>&1 || fail "SHA256SUMS download failed"
step 35 "Verifying SHA256"
(cd "$TMP" && grep " submaster-linux-$ARCH\$" SHA256SUMS | sha256sum -c --quiet -) >>"$LOG" 2>&1 || fail "checksum mismatch"
install -m 755 "$TMP/submaster-linux-$ARCH" "$BIN"
step 45 "Installed: $("$BIN" version 2>/dev/null)"

step 55 "Installing systemd service"
cat > /etc/systemd/system/submaster.service <<'UNIT'
[Unit]
Description=SubMaster subscription aggregator
After=network-online.target
Wants=network-online.target

[Service]
ExecStart=/usr/local/bin/submaster serve
Restart=on-failure
RestartSec=3
Environment=SUBMASTER_DIR=/etc/submaster
LimitNOFILE=65535

[Install]
WantedBy=multi-user.target
UNIT
systemctl daemon-reload

step 70 "Creating panel settings (free ports, secret paths, random login)"
mkdir -p "$DIR" && chmod 700 "$DIR"
SUBMASTER_DIR=$DIR "$BIN" init > "$TMP/init.txt" 2>>"$LOG" || fail "init failed"

step 90 "Starting SubMaster"
systemctl enable submaster >>"$LOG" 2>&1
systemctl restart submaster
sleep 1
systemctl is-active --quiet submaster || { journalctl -u submaster -n 20 --no-pager -o cat >>"$LOG" 2>&1; fail "submaster did not start (journalctl -u submaster)"; }
step 100 "Done"
cat "$TMP/init.txt"
echo "  Open the menu any time with: submaster"
echo
if [ -e /dev/tty ]; then
  sleep 2
  SUBMASTER_DIR=$DIR "$BIN" menu </dev/tty || true
fi
