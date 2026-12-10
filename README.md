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
    <img src="./assets/readme/how-it-works-light.svg" width="100%" alt="ledtui data flow from the CLI and TUI through state.json and the internal/msi761 HID driver to /dev/hidraw0">
  </picture>
</p>

The CLI in `cmd/ledtui` and the TUI in `internal/tui` save each zone's color, brightness, and alias to `~/.config/ledtui/state.json`, then pass the effective colors to the `internal/msi761` driver. The driver finds `0db0:0076` under `/sys/class/hidraw`, sends one 290-byte `0x50` direct-mode setup report, and then sends one 727-byte `0x51` frame per zone: `JARGB_1`, `JARGB_2`, `JARGB_3`, and `JAF`. Every `0x50` write keeps `byte[289]` at `0x00`, so `ledtui` writes nothing to MCU flash.

## Quickstart

Install `ledtui` to `~/.local/bin`, try the simulated TUI, and pick other tasks from the menu:

```sh
just install
ledtui --demo
just --choose
```

On a board with `0db0:0076`, install the `wheel` udev rule once so `ledtui` can open `/dev/hidraw0` without `sudo`, then check detection. `ledtui udev-rule` prints the rule instead of installing it.

```sh
just setup-udev
ledtui status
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

- `~/.config/ledtui/state.json` stores each zone's enabled state, color, brightness, and alias.
- `~/.config/ledtui/factory_0x50.bin` captures the initial 290-byte `0x50` setup report once for `ledtui restore` and `R`.
- `just setup-boot` registers the systemd oneshot service `ledtui-apply.service`, which applies saved state on boot. `just remove-boot` removes it, and `ledtui systemd-unit` prints the raw unit.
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

The How it works diagram comes from `assets/readme/source/how-it-works.json`. After you edit it, regenerate both SVGs with Archify. Set `ARCHIFY` if the Archify skill is not in `~/.claude/skills/archify`.

```sh
just readme-diagrams
```

## License

The repository does not include a license file yet.
