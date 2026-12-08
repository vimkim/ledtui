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
SYSTEM_BIN="${LEDTUI_SYSTEM_BIN:-/usr/local/bin/ledtui}"
SKIP_RELOAD="${LEDTUI_SKIP_SYSTEM_RELOAD:-0}"
CONFIG_HOME="${LEDTUI_CONFIG_HOME:-${XDG_CONFIG_HOME:-$HOME/.config}}"

if [ -n "${LEDTUI_BIN:-}" ]; then
    SRC_BIN="$LEDTUI_BIN"
elif [ -x "$HOME/.local/bin/ledtui" ]; then
    SRC_BIN="$HOME/.local/bin/ledtui"
elif [ -x "./ledtui" ]; then
    SRC_BIN="./ledtui"
elif command -v ledtui >/dev/null 2>&1; then
    SRC_BIN="$(command -v ledtui)"
else
    echo "Error: ledtui binary not found; run 'just install' first." >&2
    exit 1
fi

if [ ! -x "$SRC_BIN" ]; then
    echo "Error: ledtui binary is not executable: $SRC_BIN (run 'just install' first)." >&2
    exit 1
fi

SYS_BIN_DIR="$(dirname "$SYSTEM_BIN")"
SYS_CHECK_DIR="$SYS_BIN_DIR"
while [ ! -d "$SYS_CHECK_DIR" ] && [ "$SYS_CHECK_DIR" != "/" ]; do
    SYS_CHECK_DIR="$(dirname "$SYS_CHECK_DIR")"
done

if [ "$SRC_BIN" != "$SYSTEM_BIN" ]; then
    if [ ! -x "$SYSTEM_BIN" ] || ! cmp -s "$SRC_BIN" "$SYSTEM_BIN"; then
        if [ -w "$SYS_CHECK_DIR" ] 2>/dev/null; then
            install -Dm755 "$SRC_BIN" "$SYSTEM_BIN"
        else
            sudo install -Dm755 "$SRC_BIN" "$SYSTEM_BIN"
        fi
        echo "Installed system binary: $SYSTEM_BIN"
    else
        echo "System binary already up to date: $SYSTEM_BIN"
    fi
fi

if [ "$SKIP_RELOAD" != "1" ] && command -v restorecon >/dev/null 2>&1; then
    sudo restorecon "$SYSTEM_BIN"
fi

UNIT_CONTENT="[Unit]
Description=Apply saved ledtui motherboard RGB state
After=systemd-udev-settle.service

[Service]
Type=oneshot
Environment=XDG_CONFIG_HOME=${CONFIG_HOME}
ExecStart=${SYSTEM_BIN} ${MODE}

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
    echo "Installed systemd unit: $UNIT_PATH (ExecStart=${SYSTEM_BIN} ${MODE})"
fi

if [ "$SKIP_RELOAD" != "1" ]; then
    UNIT_NAME="$(basename "$UNIT_PATH")"
    sudo systemctl daemon-reload
    sudo systemctl enable "$UNIT_NAME"
    echo "Enabled boot autostart ($UNIT_NAME)."
    echo "Test now: sudo systemctl start $UNIT_NAME  |  Disable later: just remove-boot"
fi
