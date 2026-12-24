#!/usr/bin/env bash
# SubMaster Telegram relay installer (foreign server that can reach Telegram).
#   bash <(curl -fsSL https://raw.githubusercontent.com/sahand363/submaster/main/relay.sh) <relay code>
# The relay connects OUT to SubMaster and opens no port here, so it cannot
# clash with anything on this server. Running it again with a new code
# updates the binary and the code.
#   Remove:  bash <(curl -fsSL …/relay.sh) uninstall
set -euo pipefail
REPO="sahand363/submaster"
BIN=/usr/local/bin/submaster-relay
DIR=/etc/submaster-relay
UNIT=/etc/systemd/system/submaster-relay.service
LOG=/var/log/submaster-relay-install.log
step(){ printf '\r\033[K[%3s%%] %s\n' "$1" "$2"; }
fail(){ echo; echo "ERROR: $*"; echo "----- last 20 lines of $LOG -----"; tail -n 20 "$LOG" 2>/dev/null; exit 1; }

[ "$(id -u)" -eq 0 ] || { echo "Run as root"; exit 1; }
CODE="${1:-}"
if [ "$CODE" = "uninstall" ]; then
  systemctl disable --now submaster-relay >/dev/null 2>&1 || true
  rm -f "$UNIT" "$BIN"; rm -rf "$DIR"; systemctl daemon-reload
  echo "SubMaster relay removed."; exit 0
fi
case "$CODE" in smn1.*) ;; *) echo "Usage: relay.sh <relay code from SubMaster → Settings → Telegram bot>"; exit 1 ;; esac
: > "$LOG"
step 5 "Checking system"
command -v curl >/dev/null || fail "curl is required"
command -v systemctl >/dev/null || fail "systemd is required"
case "$(uname -m)" in
  x86_64|amd64) ARCH=amd64 ;;
  aarch64|arm64) ARCH=arm64 ;;
  *) fail "Unsupported architecture: $(uname -m)" ;;
esac
BASE="https://github.com/$REPO/releases/latest/download"
step 20 "Downloading ($ARCH)"
TMP=$(mktemp -d); trap 'rm -rf "$TMP"' EXIT
curl -fsSL --retry 3 "$BASE/submaster-linux-$ARCH" -o "$TMP/submaster-linux-$ARCH" >>"$LOG" 2>&1 || fail "download failed"
curl -fsSL --retry 3 "$BASE/SHA256SUMS" -o "$TMP/SHA256SUMS" >>"$LOG" 2>&1 || fail "SHA256SUMS download failed"
step 40 "Verifying SHA256"
(cd "$TMP" && grep " submaster-linux-$ARCH\$" SHA256SUMS | sha256sum -c --quiet -) >>"$LOG" 2>&1 || fail "checksum mismatch"
install -m 755 "$TMP/submaster-linux-$ARCH" "$BIN"
step 60 "Saving the relay code"
mkdir -p "$DIR" && chmod 700 "$DIR"
SUBMASTER_RELAY_DIR=$DIR "$BIN" tg-relay set "$CODE" >>"$LOG" 2>&1 || fail "bad relay code"
step 75 "Installing systemd service (no port is opened)"
cat > "$UNIT" <<'U'
[Unit]
Description=SubMaster Telegram relay
After=network-online.target
Wants=network-online.target

[Service]
ExecStart=/usr/local/bin/submaster-relay tg-relay run
Restart=always
RestartSec=5
Environment=SUBMASTER_RELAY_DIR=/etc/submaster-relay

[Install]
WantedBy=multi-user.target
U
systemctl daemon-reload
systemctl enable submaster-relay >>"$LOG" 2>&1
systemctl restart submaster-relay
sleep 3
systemctl is-active --quiet submaster-relay || { journalctl -u submaster-relay -n 20 --no-pager -o cat >>"$LOG" 2>&1; fail "relay did not start"; }
step 100 "Done"
journalctl -u submaster-relay -n 3 --no-pager -o cat 2>/dev/null || true
echo "  Logs: journalctl -u submaster-relay -f"
echo "  Remove: bash <(curl -fsSL https://raw.githubusercontent.com/$REPO/main/relay.sh) uninstall"
