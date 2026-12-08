#!/usr/bin/env bash
set -euo pipefail

RULE_PATH="${LEDTUI_UDEV_RULE_PATH:-/etc/udev/rules.d/99-ledtui.rules}"
SKIP_RELOAD="${LEDTUI_SKIP_SYSTEM_RELOAD:-0}"
RULE_CONTENT='SUBSYSTEM=="hidraw", ATTRS{idVendor}=="0db0", ATTRS{idProduct}=="0076", GROUP="wheel", MODE="0660", RUN+="/usr/bin/setfacl -m g:wheel:rw $devnode"'

RULE_DIR="$(dirname "$RULE_PATH")"
CHECK_DIR="$RULE_DIR"
while [ ! -d "$CHECK_DIR" ] && [ "$CHECK_DIR" != "/" ]; do
    CHECK_DIR="$(dirname "$CHECK_DIR")"
done

if [ -f "$RULE_PATH" ] && [ "$(cat "$RULE_PATH")" = "$RULE_CONTENT" ]; then
    echo "udev rule already up to date: $RULE_PATH"
else
    if [ -w "$CHECK_DIR" ] 2>/dev/null; then
        mkdir -p "$RULE_DIR"
        printf '%s\n' "$RULE_CONTENT" > "$RULE_PATH"
    else
        sudo mkdir -p "$RULE_DIR"
        printf '%s\n' "$RULE_CONTENT" | sudo tee "$RULE_PATH" >/dev/null
    fi
    echo "Installed udev rule: $RULE_PATH"
fi

if [ "$SKIP_RELOAD" != "1" ]; then
    sudo udevadm control --reload-rules
    sudo udevadm trigger --action=change --subsystem-match=hidraw
    echo "Reloaded udev rules; wheel group now has rootless access to 0db0:0076."
fi
