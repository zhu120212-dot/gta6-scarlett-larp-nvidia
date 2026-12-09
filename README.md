# larp-NVIDIA Optimized v1.2 (launcher-only)

GTA VI (Xbox Series X|S) natively on Windows — NVIDIA-optimized larp compatibility
layer with Streamline DLSS-G frame generation and in-house PC mouse & keyboard
bindings, tuned for 8 GB VRAM + 16 GB RAM.

This is the **launcher-only** package. It contains only what the one-click launcher
needs to verify and start the game.

## Contents

- `launch.exe` — single-file one-click launcher (verifies every required file,
  launches only when all are present, otherwise lists what is missing)
- `launch.bat` — fallback batch launcher (same checks, console output)
- `larp.exe` — the compatibility layer binary (required by the launcher)
- `dlss\` — NVIDIA Streamline DLSS-G DLLs (frame generation + upscaling)
- `shader-replace\` — replacement compute shaders (heapfeed)
- `controls.ini` — PC mouse & keyboard bindings (WASD + mouse aim/shoot)
- `settings.ini` — quality presets tuned for 8 GB VRAM

## Requirements

- Your own copy of the game files, including `game_scarlett_master.exe` and the
  `.rpf` archives, placed **next to** `launch.exe`
- NVIDIA RTX 40/50 GPU, 8 GB VRAM + 16 GB RAM recommended
- Windows 11

## Usage

1. Extract this zip into a folder.
2. Place your game files (`game_scarlett_master.exe` + `.rpf`) in the same folder.
3. Double-click `launch.exe`.

A full file check runs first. If anything is missing, a dialog lists exactly what.

## Real-world frame rate (verified on RTX 5060 Laptop 8 GB + 16 GB)

| Metric | Value |
|--------|-------|
| Native title frame rate | 24–27 fps |
| Visual frame rate (DLSS-G 3x) | 72–80 fps |
| GPU render time | ~15.8 ms |

No game files are included. You need your own copy of the title.
