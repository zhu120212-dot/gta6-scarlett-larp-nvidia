# larp-NVIDIA — GTA VI (Xbox Series X|S) on Windows

[![License: GPL-3.0-or-later](https://img.shields.io/badge/license-GPL--3.0--or--later-blue.svg)](LICENSE)

An NVIDIA-optimized build of the [larp](https://github.com/gamingwithhomie/larp)
compatibility layer that runs **GTA VI (Xbox Series X|S)** natively on Windows
from game files you supply. larp is a clean-room GDK / XGameRuntime
translation layer that maps `d3d12_xs` → `d3d12`, recompiles RDNA2 shaders to
DXIL at runtime, and passes DirectStorage I/O through to the host filesystem —
no emulation, no virtualization.

**This repository contains no game files, code or assets.** You need your own
copy of the game. It is not affiliated with or endorsed by the game's
developer or publisher.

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

| Metric | Value |
|--------|-------|
| Hardware | RTX 5060 Laptop 8 GB + Core Ultra 7 255HX + 16 GB RAM, Windows 11 |
| Title frame rate | **stable ~30 fps — near-zero stutter** |
| GPU render time | ~15.8 ms (GPU is not the bottleneck) |
| Bottleneck | CPU single-threaded submission |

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
   **[Releases](https://github.com/zhu120212-dot/larp-NVIDIA/releases)** and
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

### Upstream foundations

- **[larp](https://github.com/larpcity/larp)** — the compatibility layer this
  build is based on (`GPL-3.0-or-later`).
- **[VIctory](https://github.com/Marvisak/VIctory)** — original base larp is
  derived from (`GPL-3.0-or-later`).
- **[XCL](https://github.com/ivall/xcl)** — behavioral reference
  (`GPL-2.0-only`).

Licensed under **GPL-3.0-or-later**. See [LICENSE](LICENSE).
