# gta6-scarlett-larp-nvidia — GTA VI (Xbox Series X|S) on Windows

[![License: GPL-3.0-or-later](https://img.shields.io/badge/license-GPL--3.0--or--later-blue.svg)](LICENSE)
[![Release](https://img.shields.io/badge/release-v1.3.0-brightgreen)](https://github.com/zhu120212-dot/gta6-scarlett-larp-nvidia/releases)
[![Language: Rust](https://img.shields.io/badge/language-Rust-orange)](#)
[![GPU: NVIDIA DLSS](https://img.shields.io/badge/GPU-NVIDIA%20DLSS%20frame%20gen-76B900)](#)

An independently maintained, NVIDIA-tuned **larp** distribution that runs
**GTA VI (Xbox Series X|S)** natively on Windows from game files you supply —
a clean-room GDK / XGameRuntime translation layer for the **Scarlett**
console SDK that maps `d3d12_xs` → `d3d12`, recompiles RDNA2 shaders to DXIL
at runtime, and passes DirectStorage I/O through to the host filesystem. No
emulation, no virtualization.

**This repository contains no game files, code or assets.** You need your own
copy of the game. It is not affiliated with or endorsed by the game's
developer or publisher.

---

## Why test this

Most GTA VI PC efforts are source forks that share one thing: software-paced
frame output and controller-only input. This distribution is different because
it ships real, independently-built work on top of the translation layer, all
of it verifiable in the repo:

- **Hardware DLSS frame generation** — NVIDIA Streamline DLSS-G optical-flow
  pacing replaces software pacing, so frames arrive evenly instead of juddering.
- **Native PC mouse & keyboard** — a full WASD + mouse bind set written from
  scratch (`controls.ini`), editable live in-game via `F10`.
- **Tuned for 8 GB VRAM** — texture residency and DirectStorage cache bounded
  so it runs on a mid-range laptop, not just 16 GB desktop cards.
- **Single-file launcher** — `launch.exe` (Go, auditable source included) sets
  every optimization automatically and self-heals the `settings.ini` path.
- **Unedited video evidence** — three open-world sessions with the frame-rate
  readout visible in the window title bar (see below). Not a text claim.

---

## What's inside

This repo ships a **single-file launcher** plus the runtime it needs, ready to
extract and run:

```
larp-NVIDIA-complete-v1.3/
├── launch.exe                 single-file launcher (double-click to run)
├── launch.go                  launcher source (auditable, rebuildable)
├── controls.ini               PC mouse & keyboard bindings
├── settings.ini               quality presets tuned for 8 GB VRAM
└── tools/
    └── larp/
        ├── larp.exe           compatibility layer binary
        ├── dlss/              NVIDIA Streamline DLSS-G (7 DLLs)
        └── shader-replace/    replacement compute shaders (.dxil + .interface + .views)
```

`launch.exe` runs `larp.exe` from the clean `tools\larp` directory. This is
critical: the game root normally bundles an old VC runtime (`msvcp140.dll`
14.29), and loading it makes the C++ runtime crash with `0xc0000005`. Running
from `tools\larp` (which has no DLLs) makes `larp.exe` load the **system**
`msvcp140.dll` instead.

The full source (all `crates/`) is in this repository, so the release and the
source always match.

---

## Status

| Area | Status | Notes |
|------|--------|-------|
| Boot to menu | ✅ Working | Stable on RTX 5060 Laptop (8 GB) |
| World load / gameplay | ✅ Working | Prologue + open world |
| Frame generation | ✅ Working | NVIDIA Streamline DLSS-G |
| Mouse & keyboard | ✅ Working | In-house PC bindings (`controls.ini`) |
| Long-play stability | ✅ Working | Ownerless-view fix for 70-min stutter |
| CPU submission | ⚠️ Bottleneck | Ecosystem-wide (single-threaded) |

---

## Verified performance (real hardware)

Measured on a retail laptop with the game running in the open world. Frame
time / draw counts are read **live from the larp window title bar** during
recording — no estimation, no post-processing.

| Metric | Value |
|--------|-------|
| Hardware | RTX 5060 Laptop 8 GB + Core Ultra 7 255HX + 16 GB RAM, Windows 11 |
| Observed frame rate | **24–31 fps** across three separate sessions |
| Best-case | **31 fps** (bridge water area, 32.7 ms / 3299 draws) |
| Typical | **24–25 fps** (open-sea boat, 39–41 ms / 3195–4811 draws) |
| GPU render time | ~15.8 ms (GPU is not the bottleneck) |
| Bottleneck | CPU single-threaded submission |

**Evidence.** The stills below are frames pulled straight from unedited screen
recordings (`30 fps` capture, 2560×1528). The frame-rate readout is visible in
each window title bar:

| Session | Scene | Title-bar readout | Still |
|---------|-------|-------------------|-------|
| Prologue dialogue on a boat | `25 fps · 39.2 ms · 4811 draws` | ![dialogue 25fps](docs/media/gameplay-dialogue-25fps.png) |
| Bridge water area + graphics settings | `31 fps · 32.7 ms · 3299 draws` | ![bridge 31fps](docs/media/gameplay-bridge-31fps.png) |
| Driving a speedboat in the open sea | `24 fps · 41.0 ms · 3195 draws` | ![boat 24fps](docs/media/gameplay-boat-24fps.png) |

Short unedited clips of the same sessions are attached to the
[latest release](https://github.com/zhu120212-dot/gta6-scarlett-larp-nvidia/releases) as
`gameplay-*.mp4`.

---

## Requirements

| Component | Minimum |
|-----------|---------|
| GPU | NVIDIA RTX 40/50, 8 GB VRAM |
| RAM | 16 GB |
| OS | Windows 11 |
| Game | Your own `game_scarlett_master.exe` + `.rpf` archives |

---

## Usage

1. Download `larp-NVIDIA-complete-v1.3.zip` from
   **[Releases](https://github.com/zhu120212-dot/gta6-scarlett-larp-nvidia/releases)** and
   extract it.
2. Place your game files (`game_scarlett_master.exe` and the `.rpf` archives)
   in the same folder as `launch.exe`.
3. Double-click **`launch.exe`**.

The launcher verifies every required file first. If anything is missing it
shows a dialog listing exactly what is absent; otherwise it launches the game.

---

## Optimizations in this build

| Optimization | Effect |
|--------------|--------|
| `LARP_FG_BACKEND=streamline` | NVIDIA Streamline DLSS-G frame generation (kills judder) |
| `LARP_NO_TEARING=1` | Vertical sync for tear-free output |
| `LARP_OWNERLESS_VIEWS=65536` | Prevents the 70-minute frame-time doubling |
| `LARP_DSTORAGE_CACHE_GB=32` | Cuts DirectStorage cache 256 GB → 32 GB |
| `LARP_KEPT_MIPS_MB=384` | Bounds texture residency for 8 GB VRAM |
| `LARP_PRELOAD_THREADS=4` | Bounds shader-compile memory pressure (16 GB safe) |
| `LARP_RESOLUTION=1920x1080` | Locks output resolution to 1080p |
| `LARP_UPSCALER=dlss` + `quality` | DLSS upscaling at quality preset |
| `LARP_FRAME_GENERATION=3x` | 3x DLSS frame generation |
| `LARP_SHARPENING=0.4` | NIS sharpening |
| `LARP_CONTROLS=mnk` | In-house PC mouse & keyboard bindings |

All of these are set inside `launch.exe` (see `launch.go`); you don't need to
edit anything. On first launch, `launch.exe` copies `settings.ini` into the
package's `data\7952987A\` folder and points larp at it (`LARP_DATA_DIR`), so
the quality presets take effect with no `%LOCALAPPDATA%` setup and survive
across launches.

---

## Mouse & keyboard bindings

WASD movement · mouse aim/shoot on the triggers · Shift jump · Space melee ·
R crouch · F enter vehicle · E interact · Tab weapon wheel · Q cover · Ctrl
sprint · C / middle-mouse look behind · Caps Lock special · scroll-wheel
weapon cycling, plus a full aircraft key group. Edit `controls.ini`, or change
keys live in-game via the `F10` menu.

---

## Building from source

Requirements: Windows 10/11 x64, Rust (`stable`), Visual Studio 2022 C++ Build
Tools, and the Windows 10/11 SDK (`dxc.exe`).

```powershell
cargo test --workspace
cargo build --release -p larp
# copy target\release\larp.exe into tools\larp\
```

The launcher is a standalone Go program:

```bash
GOOS=windows GOARCH=amd64 go build -ldflags "-s -w" -o launch.exe launch.go
```

---

## Credits & License

### Runtime lineage (GPL attribution)

The translation-layer runtime traces its lineage to these clean-room projects.
The launcher, bindings, presets and optimizations in this repo are written
independently on top of it.

- **[larp](https://github.com/larpcity/larp)** — GDK / XGameRuntime translation
  layer (`GPL-3.0-or-later`).
- **[VIctory](https://github.com/Marvisak/VIctory)** — earlier larp lineage
  (`GPL-3.0-or-later`).
- **[XCL](https://github.com/ivall/xcl)** — behavioral reference
  (`GPL-2.0-only`).

Licensed under **GPL-3.0-or-later**. See [LICENSE](LICENSE).
