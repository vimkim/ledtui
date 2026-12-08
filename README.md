# ledtui

Terminal UI and CLI for controlling MSI Mystic Light 761-byte motherboard ARGB headers (`0db0:0076`) directly via Linux `hidraw` — including boards not yet listed in OpenRGB's hardcoded board table (such as `MAG B860 TOMAHAWK WIFI (MS-7E39)`).

## Features

- **Direct HID control**: Speaks Feature Reports `0x50` (290 bytes) and `0x51` (727 bytes) over `/dev/hidrawN` with `save=0x00` (volatile, never flashes MCU EEPROM).
- **Per-zone & synced control**: Manage `JARGB_1`, `JARGB_2`, `JARGB_3`, and `JAF` individually or together.
- **Interactive TUI**: Bubble Tea interface with RGB & brightness sliders, `0`–`9` quick presets, `#RRGGBB` hex input, one-key blackout (`x`), and factory `0x50` restore (`R`).
- **CLI & boot persistence**: Scriptable subcommands (`off`, `color`, `apply`, `restore`, `status`) and `state.json` persistence under `~/.config/ledtui/`.

## Install

```bash
just install
```

This builds and installs `~/.local/bin/ledtui`.

## Rootless Access (udev rule)

By default `/dev/hidraw0` is owned by `root`. Print and install the udev rule so members of `wheel` can run `ledtui` without `sudo`:

```bash
ledtui udev-rule
```

## Usage

Launch the interactive TUI:

```bash
ledtui
```

Try without hardware (simulated controller):

```bash
ledtui --demo
```

CLI subcommands:

```bash
ledtui status
ledtui off
ledtui off --zone jaf
ledtui color 38BDF8 --brightness 60
ledtui apply
ledtui restore
ledtui systemd-unit
```

## TUI Keybindings

| Key | Action |
| --- | --- |
| `↑` / `↓` or `j` / `k` | Move selection (zones or sliders) |
| `Tab` | Switch focus between Zones and Controls |
| `←` / `→` or `h` / `l` | Adjust active slider (or Brightness in Zones pane) by `±5` |
| `Shift+←` / `Shift+→` or `H` / `L` | Adjust by `±15` |
| `[` / `]` | Fine adjust by `±1` |
| `Space` or `o` | Toggle selected zone(s) ON / OFF |
| `x` | Blackout — turn all zones OFF immediately |
| `0`–`9` | Apply quick preset (`0` = Off) |
| `#` | Enter `#RRGGBB` hex color (`Enter` apply, `Esc` cancel) |
| `R` | Restore factory `0x50` setup (`~/.config/ledtui/factory_0x50.bin`) |
| `s` | Save `state.json` |
| `q` / `Ctrl+C` | Save state and quit |

## Boot-Time Persistence

Generate a systemd oneshot unit that applies your saved `state.json` (or turns LEDs off) at boot:

```bash
ledtui systemd-unit
```
