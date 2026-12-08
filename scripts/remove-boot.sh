#!/usr/bin/env bash
set -euo pipefail

UNIT_PATH="${LEDTUI_UNIT_PATH:-/etc/systemd/system/ledtui-apply.service}"
SKIP_RELOAD="${LEDTUI_SKIP_SYSTEM_RELOAD:-0}"
UNIT_NAME="$(basename "$UNIT_PATH")"
UNIT_DIR="$(dirname "$UNIT_PATH")"

if [ "$SKIP_RELOAD" != "1" ]; then
    sudo systemctl disable "$UNIT_NAME" 2>/dev/null || true
fi

if [ -e "$UNIT_PATH" ]; then
    if [ -w "$UNIT_DIR" ] 2>/dev/null; then
        rm -f "${UNIT_PATH:?}"
    else
        sudo rm -f "${UNIT_PATH:?}"
    fi
    echo "Removed systemd unit: $UNIT_PATH"
else
    echo "Systemd unit already absent: $UNIT_PATH"
fi

if [ "$SKIP_RELOAD" != "1" ]; then
    sudo systemctl daemon-reload
fi
