#!/usr/bin/env python3
"""Hardware verification script for MSI Mystic Light 761-byte USB HID controllers (0db0:0076)."""

import argparse
import fcntl
import glob
import os
from pathlib import Path
import stat
import sys

TARGET_HID_ID = "0003:00000DB0:00000076"
SETUP_REPORT_ID = 0x50
SETUP_REPORT_SIZE = 290
PER_LED_REPORT_ID = 0x51
PER_LED_REPORT_SIZE = 727
NUM_LEDS_PER_ZONE = 240

ZONE_ROW_NAMES = [
    "JARGB_1",
    "JARGB_2",
    "JARGB_3",
    "JAF",
    "JPIPE1",
    "JPIPE2",
    "JPIPE3",
    "JPIPE4",
    "JPIPE5",
    "JRGB1",
    "JRGB2",
    "Onboard1",
    "Onboard2",
    "Onboard3",
    "Onboard4",
    "Onboard5",
    "Onboard6",
    "All",
]

DIRECT_ZONES = {
    "jaf": (0x08, 0x00),
    "jargb1": (0x04, 0x00),
    "jargb2": (0x04, 0x01),
    "jargb3": (0x04, 0x02),
}

ARGB_ACTIVE_ROW = bytes(
    [0x09, 0xFF, 0x00, 0x00, 0x00, 0xFF, 0x00, 0x00, 0x00, 0xFF, 0xFF, 0xFF, 0xFF, 0x03, 0x15, 0x78]
)
ZEROED_ROW = bytes([0x00] * 15 + [0x1E])
SELECT_ALL_ROW = bytes(
    [0x09, 0xFF, 0x00, 0x00, 0x00, 0xFF, 0x00, 0x00, 0x00, 0xFF, 0xFF, 0xFF, 0xFF, 0x03, 0x95, 0x1E]
)


def hidiocsfeature(length: int) -> int:
    """Compute Linux HIDIOCSFEATURE(len) ioctl request code."""
    return (3 << 30) | (length << 16) | (ord("H") << 8) | 0x06


def hidiocgfeature(length: int) -> int:
    """Compute Linux HIDIOCGFEATURE(len) ioctl request code."""
    return (3 << 30) | (length << 16) | (ord("H") << 8) | 0x07


def get_feature_report(fd: int, report_id: int, length: int) -> bytes:
    """Read a HID feature report from an open hidraw file descriptor."""
    buf = bytearray(length)
    buf[0] = report_id
    fcntl.ioctl(fd, hidiocgfeature(length), buf, True)
    return bytes(buf)


def send_feature_report(fd: int, payload: bytes) -> int:
    """Send a HID feature report to an open hidraw file descriptor."""
    buf = bytearray(payload)
    return fcntl.ioctl(fd, hidiocsfeature(len(buf)), buf, True)


def build_direct_setup_packet() -> bytes:
    """Build the 290-byte 0x50 direct-mode setup packet matching OpenRGB MSIMotherboard761Controller."""
    packet = bytearray([SETUP_REPORT_ID])
    for _ in range(4):
        packet.extend(ARGB_ACTIVE_ROW)
    for _ in range(4, 17):
        packet.extend(ZEROED_ROW)
    packet.extend(SELECT_ALL_ROW)
    packet.append(0x00)  # Save byte must stay 0x00 (volatile, do not write to MCU flash)
    assert len(packet) == SETUP_REPORT_SIZE
    assert packet[0] == SETUP_REPORT_ID
    assert packet[289] == 0x00
    return bytes(packet)


def build_per_led_packet(hdr0: int, hdr1: int, r: int, g: int, b: int) -> bytes:
    """Build a 727-byte 0x51 per-LED direct color packet for a single zone."""
    packet = bytes([PER_LED_REPORT_ID, 0x09, hdr0, hdr1, 0x00, 0x00, NUM_LEDS_PER_ZONE]) + bytes([r, g, b]) * NUM_LEDS_PER_ZONE
    assert len(packet) == PER_LED_REPORT_SIZE
    return packet


def parse_uevent(uevent_path: Path) -> dict[str, str]:
    """Parse KEY=VALUE entries from a sysfs uevent file."""
    data: dict[str, str] = {}
    for line in uevent_path.read_text(encoding="utf-8", errors="replace").splitlines():
        if "=" in line:
            key, value = line.split("=", 1)
            data[key.strip()] = value.strip()
    return data


def read_dmi_board() -> str:
    """Read DMI board vendor/name strings if available."""
    parts = []
    for name in ("board_vendor", "board_name"):
        p = Path("/sys/class/dmi/id") / name
        if p.is_file():
            try:
                parts.append(p.read_text(encoding="utf-8", errors="replace").strip())
            except OSError:
                pass
    return " / ".join(parts) if parts else "unknown"


def discover_devices() -> list[dict[str, str]]:
    """Find all hidraw devices matching MSI Mystic Light 0db0:0076."""
    matches = []
    for uevent_str in sorted(glob.glob("/sys/class/hidraw/hidraw*/device/uevent")):
        uevent_path = Path(uevent_str)
        hidraw_name = uevent_path.parent.parent.name
        info = parse_uevent(uevent_path)
        if info.get("HID_ID", "").upper() == TARGET_HID_ID:
            dev_path = f"/dev/{hidraw_name}"
            matches.append(
                {
                    "dev_path": dev_path,
                    "hidraw": hidraw_name,
                    "hid_id": info.get("HID_ID", ""),
                    "hid_name": info.get("HID_NAME", ""),
                    "hid_uniq": info.get("HID_UNIQ", ""),
                    "hid_phys": info.get("HID_PHYS", ""),
                }
            )
    return matches


def resolve_device(explicit_dev: str | None) -> dict[str, str]:
    """Resolve and validate that the target hidraw device is 0db0:0076."""
    devices = discover_devices()
    if explicit_dev:
        for dev in devices:
            if dev["dev_path"] == explicit_dev:
                return dev
        raise RuntimeError(
            f"Refusing to touch {explicit_dev}: not a verified MSI Mystic Light 0db0:0076 hidraw device."
        )
    if not devices:
        raise RuntimeError("No MSI Mystic Light (0db0:0076) hidraw device found.")
    return devices[0]


def format_permissions(dev_path: str) -> str:
    """Return human-readable mode and ownership for a device node."""
    try:
        st = os.stat(dev_path)
        return f"{stat.filemode(st.st_mode)} uid={st.st_uid} gid={st.st_gid}"
    except OSError as exc:
        return f"unavailable ({exc})"


def format_setup_report(data: bytes) -> str:
    """Format a 290-byte 0x50 setup report into readable per-zone hex rows."""
    if len(data) != SETUP_REPORT_SIZE:
        raise ValueError(f"Expected {SETUP_REPORT_SIZE} bytes, got {len(data)}")
    lines = [f"Report ID: 0x{data[0]:02X} ({len(data)} bytes)"]
    for idx, name in enumerate(ZONE_ROW_NAMES):
        start = 1 + idx * 16
        row = data[start : start + 16]
        hex_str = " ".join(f"{b:02X}" for b in row)
        lines.append(f"  [{idx:02d}] {name:<9} : {hex_str}")
    lines.append(f"  [save] byte[289] : 0x{data[289]:02X}")
    return "\n".join(lines)


def parse_hex_color(value: str) -> tuple[int, int, int]:
    """Parse RRGGBB hex string into (r, g, b)."""
    cleaned = value.strip().lstrip("#")
    if len(cleaned) != 6:
        raise ValueError(f"Color must be 6 hex digits (RRGGBB), got: {value!r}")
    r = int(cleaned[0:2], 16)
    g = int(cleaned[2:4], 16)
    b = int(cleaned[4:6], 16)
    return (r, g, b)


def open_hidraw_rw(dev_path: str) -> int:
    """Open hidraw device read/write with a clear permission hint on failure."""
    try:
        return os.open(dev_path, os.O_RDWR)
    except PermissionError as exc:
        raise RuntimeError(
            f"Permission denied opening {dev_path} ({format_permissions(dev_path)}). Run with sudo."
        ) from exc


def perform_handshake(fd: int, backup_file: str | None) -> None:
    """Read current 0x50 and 0x51 reports (optionally saving 0x50 backup) before writing."""
    current_setup = get_feature_report(fd, SETUP_REPORT_ID, SETUP_REPORT_SIZE)
    if backup_file:
        Path(backup_file).write_bytes(current_setup)
        print(f"Saved 0x50 backup ({len(current_setup)} bytes) to {backup_file}")
    # Mirror OpenRGB DetectMSIMysticLightControllers / ReadSettings()
    _ = get_feature_report(fd, PER_LED_REPORT_ID, PER_LED_REPORT_SIZE)


def cmd_info(explicit_dev: str | None) -> int:
    """Print discovered board and hidraw device information without opening /dev/hidrawN."""
    print(f"DMI Board : {read_dmi_board()}")
    devices = discover_devices()
    if not devices:
        print(f"HID Device: NOT FOUND (expected HID_ID={TARGET_HID_ID})")
        return 1
    for dev in devices:
        if explicit_dev and dev["dev_path"] != explicit_dev:
            continue
        print(f"HID Device: {dev['dev_path']} ({format_permissions(dev['dev_path'])})")
        print(f"  HID_ID  : {dev['hid_id']}")
        print(f"  HID_NAME: {dev['hid_name']}")
        print(f"  HID_UNIQ: {dev['hid_uniq']}")
        print(f"  HID_PHYS: {dev['hid_phys']}")
    return 0


def cmd_dump(explicit_dev: str | None, dump_file: str) -> int:
    """Read and display the 290-byte 0x50 setup report, optionally writing it to a file."""
    dev = resolve_device(explicit_dev)
    fd = open_hidraw_rw(dev["dev_path"])
    try:
        report = get_feature_report(fd, SETUP_REPORT_ID, SETUP_REPORT_SIZE)
    finally:
        os.close(fd)
    print(format_setup_report(report))
    if dump_file:
        Path(dump_file).write_bytes(report)
        print(f"\nSaved raw {len(report)} bytes to {dump_file}")
    return 0


def cmd_set_color(
    explicit_dev: str | None,
    zones: list[str],
    rgb: tuple[int, int, int],
    backup_file: str | None,
) -> int:
    """Switch controller to direct mode (volatile) and apply an RGB color to selected zones."""
    dev = resolve_device(explicit_dev)
    setup_pkt = build_direct_setup_packet()
    fd = open_hidraw_rw(dev["dev_path"])
    try:
        perform_handshake(fd, backup_file)
        send_feature_report(fd, setup_pkt)
        for zone_name in zones:
            hdr0, hdr1 = DIRECT_ZONES[zone_name]
            pkt = build_per_led_packet(hdr0, hdr1, *rgb)
            send_feature_report(fd, pkt)
            print(
                f"Applied #{rgb[0]:02X}{rgb[1]:02X}{rgb[2]:02X} to {zone_name} "
                f"(hdr0=0x{hdr0:02X}, hdr1=0x{hdr1:02X}, {len(pkt)} bytes)"
            )
    finally:
        os.close(fd)
    return 0


def cmd_restore(explicit_dev: str | None, restore_file: str) -> int:
    """Restore a previously dumped 290-byte 0x50 setup report (with save byte forced to 0x00)."""
    raw = Path(restore_file).read_bytes()
    if len(raw) != SETUP_REPORT_SIZE:
        raise RuntimeError(f"Invalid backup size {len(raw)} bytes (expected {SETUP_REPORT_SIZE}).")
    if raw[0] != SETUP_REPORT_ID:
        raise RuntimeError(f"Invalid report ID 0x{raw[0]:02X} (expected 0x{SETUP_REPORT_ID:02X}).")
    payload = bytearray(raw)
    payload[289] = 0x00  # Never flash MCU EEPROM from this probe tool
    dev = resolve_device(explicit_dev)
    fd = open_hidraw_rw(dev["dev_path"])
    try:
        send_feature_report(fd, bytes(payload))
    finally:
        os.close(fd)
    print(f"Restored 0x50 configuration from {restore_file} (byte[289]=0x00) to {dev['dev_path']}.")
    return 0


def cmd_self_test() -> int:
    """Validate packet builders without touching hardware."""
    setup = build_direct_setup_packet()
    assert len(setup) == 290
    assert setup[0] == 0x50
    assert setup[289] == 0x00
    for zone_name, (hdr0, hdr1) in DIRECT_ZONES.items():
        pkt = build_per_led_packet(hdr0, hdr1, 0, 0, 0)
        assert len(pkt) == 727, f"Unexpected packet size for {zone_name}"
        assert pkt[:7] == bytes([0x51, 0x09, hdr0, hdr1, 0x00, 0x00, 240])
    print("Self-test passed: 0x50 setup (290B) and 0x51 per-LED (727B) packets verified.")
    return 0


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(
        description="Safe hardware probe for MSI Mystic Light 761-byte controller (0db0:0076)."
    )
    parser.add_argument(
        "--device",
        help="Explicit /dev/hidrawN path (must still match 0db0:0076).",
    )
    parser.add_argument(
        "--zone",
        action="append",
        choices=list(DIRECT_ZONES.keys()),
        help="Target zone(s) for --off or --color (default: all 4 zones).",
    )
    parser.add_argument(
        "--backup",
        metavar="FILE",
        help="Save current 290-byte 0x50 report to FILE before --off or --color.",
    )

    mode = parser.add_mutually_exclusive_group(required=True)
    mode.add_argument("--info", action="store_true", help="Read-only device discovery.")
    mode.add_argument(
        "--dump",
        nargs="?",
        const="",
        metavar="FILE",
        help="Read and print 0x50 report (optionally save raw bytes to FILE).",
    )
    mode.add_argument("--off", action="store_true", help="Turn off LEDs (RGB 000000).")
    mode.add_argument("--color", metavar="RRGGBB", help="Set solid hex color (e.g. 0044FF).")
    mode.add_argument("--restore", metavar="FILE", help="Restore 290-byte 0x50 backup file.")
    mode.add_argument("--self-test", action="store_true", help="Verify packet layout offline.")
    return parser


def main(argv: list[str] | None = None) -> int:
    parser = build_parser()
    args = parser.parse_args(argv)
    zones = args.zone or list(DIRECT_ZONES.keys())

    try:
        if args.self_test:
            return cmd_self_test()
        if args.info:
            return cmd_info(args.device)
        if args.dump is not None:
            return cmd_dump(args.device, args.dump)
        if args.off:
            return cmd_set_color(args.device, zones, (0, 0, 0), args.backup)
        if args.color is not None:
            rgb = parse_hex_color(args.color)
            return cmd_set_color(args.device, zones, rgb, args.backup)
        if args.restore:
            return cmd_restore(args.device, args.restore)
    except (RuntimeError, ValueError, OSError) as exc:
        print(f"Error: {exc}", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
