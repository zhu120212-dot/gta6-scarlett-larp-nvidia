# larp-NVIDIA — GTA VI (Xbox Series X|S) on Windows

An NVIDIA-optimized build of the [larp](https://github.com/larpcity/larp)
compatibility layer that runs **GTA VI (Xbox Series X|S)** natively on Windows
from game files you supply. Ships as a **single-file launcher** (`launch.exe`)
plus the runtime it needs — no scripts, double-click and play.

> This repository contains **no game files, code or assets**. You need your own
> copy of the title (`game_scarlett_master.exe` + `.rpf` archives).

---

## What's inside (complete, self-contained)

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
        └── shader-replace/    replacement compute shaders (85 .dxil)
```

`launch.exe` runs `larp.exe` from the **clean `tools\larp` directory** — this is
critical. The game root normally bundles an old VC runtime (`msvcp140.dll`
14.29), and loading it makes the C++ runtime crash with `0xc0000005`. Running
from `tools\larp` (which has no DLLs) makes `larp.exe` load the **system**
`msvcp140.dll` instead.

---

## Requirements

| Component | Minimum |
|-----------|---------|
| GPU | NVIDIA RTX 40/50, **8 GB VRAM** |
| RAM | **16 GB** |
| OS | Windows 11 |
| Game | Your own `game_scarlett_master.exe` + `.rpf` archives |

---

## Usage

1. Extract the package.
2. Place your game files (`game_scarlett_master.exe` and the `.rpf` archives)
   in the **same folder as `launch.exe`**.
3. Double-click **`launch.exe`**.

The launcher verifies every required file first. If anything is missing it
shows a dialog listing exactly what's absent; otherwise it launches the game.

---

## Real-world frame rate (verified on RTX 5060 Laptop 8 GB + 16 GB, Windows 11)

| Metric | Value |
|--------|-------|
| Title frame rate | stable ~30 fps — near-zero stutter |

---

## Optimizations

- **NVIDIA Streamline DLSS-G** frame generation (`LARP_FG_BACKEND=streamline`)
  — NVIDIA's hardware optical-flow pacing replaces larp's software pacing,
  eliminating judder.
- **Vertical sync** (`LARP_NO_TEARING=1`) — kills tearing on fixed-refresh.
- **1080p DLSS quality** upscaling + NIS sharpening (`0.4`).
- **Long-play stutter fix** — ownerless descriptor views capped at 65536
  (default 1M grows to ~16.7 GB and doubles frame time after ~70 min).
- **Disk savings** — DirectStorage cache 256 GB → 32 GB.
- **Memory-safe shader compile** — 4 workers (16 GB RAM safe).
- **PC mouse & keyboard bindings** — WASD movement, mouse aim/shoot on the
  triggers, Shift jump, Tab weapon wheel, Q cover, Ctrl sprint, scroll-wheel
  weapon cycling, plus a full aircraft key group. Editable live via `F10`.

---

## Build the launcher yourself

```bash
GOOS=windows GOARCH=amd64 go build -ldflags "-s -w" -o launch.exe launch.go
```

## License

The larp compatibility layer is GPL-3.0-or-later. This repository distributes
the unmodified upstream `larp.exe` binary plus launcher/configuration. See the
upstream [larp](https://github.com/larpcity/larp) for full terms.
