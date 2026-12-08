<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="./assets/readme/hero-dark.svg">
    <source media="(prefers-color-scheme: light)" srcset="./assets/readme/hero-light.svg">
    <img src="./assets/readme/hero-light.svg" width="100%" alt="ledtui: Motherboard ARGB control over Linux hidraw">
  </picture>
</p>

<p align="center"><strong>English</strong> · <a href="./README.ko.md">한국어</a></p>

`ledtui` controls MSI Mystic Light 761-byte motherboard ARGB headers (`0db0:0076`) from a Bubble Tea terminal UI or CLI over Linux `hidraw`. It targets boards that use the `0x50` / `0x51` USB HID protocol even when they are missing from OpenRGB's hardcoded board list, such as the `MAG B860 TOMAHAWK WIFI (MS-7E39)`.

## How it works

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="./assets/readme/how-it-works-dark.svg">
    <source media="(prefers-color-scheme: light)" srcset="./assets/readme/how-it-works-light.svg">
    <img src="./assets/readme/how-it-works-light.svg" width="100%" alt="ledtui data flow from cmd/ledtui through internal/state and internal/msi761 to /dev/hidraw0">
  </picture>
</p>

`cmd/ledtui` and the `internal/tui` interface update per-zone RGB and brightness settings in `~/.config/ledtui/state.json` and pass the effective colors to `internal/msi761`. The driver discovers `0db0:0076` under `/sys/class/hidraw`, sends the 290-byte `0x50` direct-mode setup report followed by 727-byte `0x51` per-LED zone frames (`JARGB_1`, `JARGB_2`, `JARGB_3`, `JAF`), and keeps `byte[289]` at `0x00` so nothing writes to MCU flash.

## Quickstart

Install to `~/.local/bin/ledtui` and verify detection:

```sh
just install
ledtui --demo
ledtui status
```

To control `/dev/hidraw0` without `sudo`, install the `wheel` udev rule once (or run `ledtui udev-rule` to print it):

```sh
just setup-udev
```

## Usage and configuration

Run `ledtui` with no arguments to open the interactive TUI, or use scriptable subcommands:

```sh
ledtui
ledtui --demo
ledtui --device /dev/hidraw0 status
ledtui --version

ledtui off
ledtui off --zone jaf,jargb1
ledtui color 38BDF8 --brightness 60
ledtui rename jargb1 case
ledtui rename jargb3 cpu
ledtui off --zone case
ledtui apply
ledtui restore
ledtui systemd-unit
```

Interactive TUI keybindings:

| Key | Action |
| --- | --- |
| `Up` / `Down` or `j` / `k` | Move selection across zones or sliders |
| `Tab` | Switch focus between Zones and Controls |
| `Left` / `Right` or `h` / `l` | Adjust active slider (or brightness in Zones) by `5` |
| `Shift+Left` / `Shift+Right` or `H` / `L` | Adjust by `15` |
| `[` / `]` | Fine-adjust by `1` |
| `Space` or `o` | Toggle selected zone(s) on or off |
| `x` | Turn all zones off immediately |
| `0`-`9` | Apply a preset color (`0` turns off) |
| `#` | Enter `#RRGGBB` hex color (`Enter` applies, `Esc` cancels) |
| `n` | Rename selected zone (`Enter` saves, empty clears, `Esc` cancels) |
| `R` | Restore factory `0x50` backup (`factory_0x50.bin`) |
| `s` | Write `~/.config/ledtui/state.json` |
| `q` or `Ctrl+C` | Save state and quit |

Files and boot persistence:

- `~/.config/ledtui/state.json` stores each zone's enabled state, color, and brightness.
- `~/.config/ledtui/factory_0x50.bin` captures the initial 290-byte `0x50` setup report once for `ledtui restore` and `R`.
- `just setup-boot` registers a systemd oneshot service (`ledtui-apply.service`) to apply saved state on boot (`just remove-boot` removes it, `ledtui systemd-unit` prints the raw unit).
- `scripts/probe_msi761.py` is a zero-dependency Python helper for low-level `0x50` dumps and testing.

## Development

Browse interactive tasks with `just --choose` or run the full check suite:

```sh
just --choose
just doctor
just check
just test
just fmt
just build
```

The diagram source specification lives at `assets/readme/source/how-it-works.json`.
