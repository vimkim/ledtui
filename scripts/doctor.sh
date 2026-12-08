#!/usr/bin/env bash
set -euo pipefail

UDEV_RULE_PATH="${LEDTUI_UDEV_RULE_PATH:-/etc/udev/rules.d/99-ledtui.rules}"
UNIT_PATH="${LEDTUI_UNIT_PATH:-/etc/systemd/system/ledtui-apply.service}"
CONFIG_HOME="${LEDTUI_CONFIG_HOME:-${XDG_CONFIG_HOME:-$HOME/.config}}"
CONFIG_DIR="${CONFIG_HOME}/ledtui"

if [ -n "${LEDTUI_BIN:-}" ]; then
    BIN_PATH="$LEDTUI_BIN"
elif [ -x "$HOME/.local/bin/ledtui" ]; then
    BIN_PATH="$HOME/.local/bin/ledtui"
elif command -v ledtui >/dev/null 2>&1; then
    BIN_PATH="$(command -v ledtui)"
else
    BIN_PATH=""
fi

failures=0

# 1. Binary
if [ -n "$BIN_PATH" ] && [ -x "$BIN_PATH" ]; then
    echo "[OK]   binary: $BIN_PATH"
else
    echo "[FAIL] binary: not found (remedy: run 'just install')"
    failures=$((failures + 1))
fi

# 2. MSI 0db0:0076 hidraw discovery + 3. write access
dev_path=""
for uevent in /sys/class/hidraw/hidraw*/device/uevent; do
    [ -f "$uevent" ] || continue
    if grep -qi '^HID_ID=0003:00000DB0:00000076$' "$uevent"; then
        hidraw_name="$(basename "$(dirname "$(dirname "$uevent")")")"
        dev_path="/dev/${hidraw_name}"
        break
    fi
done

if [ -n "$dev_path" ] && [ -e "$dev_path" ]; then
    echo "[OK]   device: $dev_path (MSI 0db0:0076)"
    if [ -r "$dev_path" ] && [ -w "$dev_path" ]; then
        echo "[OK]   access: $dev_path is readable and writable by $(id -un)"
    else
        echo "[WARN] access: $dev_path lacks rootless read/write (remedy: run 'just setup-udev')"
    fi
else
    echo "[FAIL] device: MSI Mystic Light 0db0:0076 hidraw device not found"
    failures=$((failures + 1))
fi

# 4. udev rule
if [ -f "$UDEV_RULE_PATH" ] && grep -q '0076' "$UDEV_RULE_PATH"; then
    echo "[OK]   udev rule: $UDEV_RULE_PATH"
else
    echo "[WARN] udev rule: missing $UDEV_RULE_PATH (remedy: run 'just setup-udev')"
fi

# 5. Boot service
if [ -f "$UNIT_PATH" ]; then
    if [ "$UNIT_PATH" = "/etc/systemd/system/ledtui-apply.service" ]; then
        unit_name="$(basename "$UNIT_PATH")"
        if systemctl is-enabled "$unit_name" >/dev/null 2>&1; then
            if systemctl is-failed "$unit_name" >/dev/null 2>&1; then
                echo "[WARN] boot service: $UNIT_PATH (enabled, last run failed — check 'journalctl -u ledtui-apply.service')"
            else
                echo "[OK]   boot service: $UNIT_PATH (enabled)"
            fi
        else
            echo "[WARN] boot service: $UNIT_PATH present but not enabled (remedy: run 'just setup-boot')"
        fi
    elif grep -q '^ExecStart=' "$UNIT_PATH"; then
        echo "[OK]   boot service: $UNIT_PATH"
    else
        echo "[WARN] boot service: $UNIT_PATH missing ExecStart"
    fi
else
    echo "[WARN] boot service: not installed (remedy: run 'just setup-boot')"
fi

# 6. Config files
if [ -f "$CONFIG_DIR/state.json" ]; then
    echo "[OK]   state: $CONFIG_DIR/state.json"
else
    echo "[WARN] state: $CONFIG_DIR/state.json not created yet"
fi

if [ -f "$CONFIG_DIR/factory_0x50.bin" ]; then
    echo "[OK]   backup: $CONFIG_DIR/factory_0x50.bin"
else
    echo "[WARN] backup: $CONFIG_DIR/factory_0x50.bin not captured yet"
fi

if [ "$failures" -gt 0 ]; then
    exit 1
fi
