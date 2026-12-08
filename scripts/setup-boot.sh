#!/usr/bin/env bash
set -euo pipefail

MODE="${1:-apply}"
case "$MODE" in
    apply|off) ;;
    *)
        echo "Usage: $0 [apply|off]" >&2
        exit 1
        ;;
esac

UNIT_PATH="${LEDTUI_UNIT_PATH:-/etc/systemd/system/ledtui-apply.service}"
SKIP_RELOAD="${LEDTUI_SKIP_SYSTEM_RELOAD:-0}"
CONFIG_HOME="${LEDTUI_CONFIG_HOME:-${XDG_CONFIG_HOME:-$HOME/.config}}"

if [ -n "${LEDTUI_BIN:-}" ]; then
    BIN_PATH="$LEDTUI_BIN"
elif [ -x "$HOME/.local/bin/ledtui" ]; then
    BIN_PATH="$HOME/.local/bin/ledtui"
elif command -v ledtui >/dev/null 2>&1; then
    BIN_PATH="$(command -v ledtui)"
else
    echo "Error: ledtui binary not found; run 'just install' first." >&2
    exit 1
fi

if [ ! -x "$BIN_PATH" ]; then
    echo "Error: ledtui binary is not executable: $BIN_PATH (run 'just install' first)." >&2
    exit 1
fi

UNIT_CONTENT="[Unit]
Description=Apply saved ledtui motherboard RGB state
After=systemd-udev-settle.service

[Service]
Type=oneshot
Environment=XDG_CONFIG_HOME=${CONFIG_HOME}
ExecStart=${BIN_PATH} ${MODE}

[Install]
WantedBy=multi-user.target"

UNIT_DIR="$(dirname "$UNIT_PATH")"
CHECK_DIR="$UNIT_DIR"
while [ ! -d "$CHECK_DIR" ] && [ "$CHECK_DIR" != "/" ]; do
    CHECK_DIR="$(dirname "$CHECK_DIR")"
done

if [ -f "$UNIT_PATH" ] && [ "$(cat "$UNIT_PATH")" = "$UNIT_CONTENT" ]; then
    echo "systemd unit already up to date: $UNIT_PATH"
else
    if [ -w "$CHECK_DIR" ] 2>/dev/null; then
        mkdir -p "$UNIT_DIR"
        printf '%s\n' "$UNIT_CONTENT" > "$UNIT_PATH"
    else
        sudo mkdir -p "$UNIT_DIR"
        printf '%s\n' "$UNIT_CONTENT" | sudo tee "$UNIT_PATH" >/dev/null
    fi
    echo "Installed systemd unit: $UNIT_PATH (ExecStart=${BIN_PATH} ${MODE})"
fi

if [ "$SKIP_RELOAD" != "1" ]; then
    UNIT_NAME="$(basename "$UNIT_PATH")"
    sudo systemctl daemon-reload
    sudo systemctl enable "$UNIT_NAME"
    echo "Enabled boot autostart ($UNIT_NAME)."
    echo "Test now: sudo systemctl start $UNIT_NAME  |  Disable later: just remove-boot"
fi
