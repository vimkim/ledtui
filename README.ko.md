<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="./assets/readme/hero-dark.svg">
    <source media="(prefers-color-scheme: light)" srcset="./assets/readme/hero-light.svg">
    <img src="./assets/readme/hero-light.svg" width="100%" alt="ledtui: Linux hidraw 기반 메인보드 ARGB 제어 도구">
  </picture>
</p>

<p align="center"><a href="./README.md">English</a> · <strong>한국어</strong></p>

`ledtui`는 Linux `hidraw` 장치로 MSI Mystic Light 761바이트 메인보드 ARGB 헤더(`0db0:0076`)를 제어하는 Bubble Tea 터미널 UI 겸 CLI 도구입니다. OpenRGB의 보드 목록에 아직 등록되지 않은 `MAG B860 TOMAHAWK WIFI (MS-7E39)` 같은 메인보드에서도 `0x50` / `0x51` USB HID 리포트를 직접 보내 조명을 끄거나 색상을 바꿉니다.

## 동작 방식

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="./assets/readme/how-it-works-dark.svg">
    <source media="(prefers-color-scheme: light)" srcset="./assets/readme/how-it-works-light.svg">
    <img src="./assets/readme/how-it-works-light.svg" width="100%" alt="ledtui 데이터 흐름: CLI와 TUI가 state.json에 저장한 색상이 internal/msi761 HID 드라이버를 거쳐 /dev/hidraw0으로 전달된다">
  </picture>
</p>

`cmd/ledtui`의 CLI와 `internal/tui`의 TUI는 존마다 색상, 밝기, 별칭을 `~/.config/ledtui/state.json`에 저장하고, 실제로 낼 색상을 `internal/msi761` 드라이버로 넘깁니다. 드라이버는 `/sys/class/hidraw`에서 `0db0:0076` 장치를 찾아 290바이트 `0x50` 다이렉트 모드 설정 리포트를 한 번 보내고, 이어서 `JARGB_1`, `JARGB_2`, `JARGB_3`, `JAF` 존마다 727바이트 `0x51` 프레임을 하나씩 보냅니다. `0x50`을 쓸 때는 항상 `byte[289]`를 `0x00`으로 두므로 MCU 플래시에는 아무것도 기록하지 않습니다.

## 빠른 시작

`ledtui`를 `~/.local/bin`에 설치하고, 시뮬레이션 TUI를 띄워 본 뒤 메뉴에서 다른 작업을 고르세요.

```sh
just install
ledtui --demo
just --choose
```

`0db0:0076` 보드에서는 `wheel` 그룹용 udev 규칙을 한 번 설치해 두면 `sudo` 없이 `/dev/hidraw0`을 열 수 있습니다. 설치한 뒤 장치 인식 상태를 확인하세요. 규칙을 설치하지 않고 내용만 보려면 `ledtui udev-rule`을 실행합니다.

```sh
just setup-udev
ledtui status
```

## 사용법과 설정

인자 없이 `ledtui`를 실행하면 대화형 TUI가 열리며, 스크립트용 하위 명령도 바로 쓸 수 있습니다.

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

대화형 TUI 단축키:

| 키 | 동작 |
| --- | --- |
| `Up` / `Down` 또는 `j` / `k` | 존 또는 슬라이더 선택 이동 |
| `Tab` | Zones 패널과 Controls 패널 전환 |
| `Left` / `Right` 또는 `h` / `l` | 선택 슬라이더(Zones에서는 밝기)를 `5` 단위로 조절 |
| `Shift+Left` / `Shift+Right` 또는 `H` / `L` | `15` 단위로 조절 |
| `[` / `]` | `1` 단위로 미세 조절 |
| `Space` 또는 `o` | 선택한 존 켜기/끄기 토글 |
| `x` | 모든 존 즉시 끄기 |
| `0`-`9` | 프리셋 색상 적용 (`0`은 끄기) |
| `#` | `#RRGGBB` 16진수 색상 입력 (`Enter` 적용, `Esc` 취소) |
| `n` | 선택한 존 별칭 설정 (`Enter` 저장, 빈 값 삭제, `Esc` 취소) |
| `R` | 초기 `0x50` 백업(`factory_0x50.bin`) 복원 |
| `s` | `~/.config/ledtui/state.json` 저장 |
| `q` 또는 `Ctrl+C` | 상태 저장 후 종료 |

설정 파일과 부팅 적용:

- `~/.config/ledtui/state.json`에 각 존의 활성화 여부, 색상, 밝기, 별칭을 저장합니다.
- `~/.config/ledtui/factory_0x50.bin`에 최초 290바이트 `0x50` 설정을 한 번만 보관해 `ledtui restore`와 `R` 복원에 사용합니다.
- `just setup-boot`는 systemd oneshot 서비스 `ledtui-apply.service`를 등록해 부팅할 때 저장된 상태를 적용합니다. `just remove-boot`로 제거하고, `ledtui systemd-unit`으로 원본 유닛을 출력합니다.
- `scripts/probe_msi761.py`는 표준 라이브러리만 사용해 `0x50` 덤프와 저수준 패킷을 점검하는 Python 보조 스크립트입니다.

## 개발

`just --choose`로 작업 목록을 고르거나 전체 검증을 실행하세요.

```sh
just --choose
just doctor
just check
just test
just fmt
just build
```

동작 방식 다이어그램의 원본은 `assets/readme/source/how-it-works.json`입니다. 이 파일을 고친 뒤에는 Archify로 SVG 두 개를 다시 만드세요. Archify 스킬이 `~/.claude/skills/archify`에 없으면 `ARCHIFY`를 지정합니다.

```sh
just readme-diagrams
```

## 라이선스

아직 저장소에 라이선스 파일이 없습니다.
