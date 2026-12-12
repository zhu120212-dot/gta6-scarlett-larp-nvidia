# gta6-scarlett-larp-nvidia — GTA VI (Xbox Series X|S) on Windows

[![License: GPL-3.0-or-later](https://img.shields.io/badge/license-GPL--3.0--or--later-blue.svg)](LICENSE)
[![Release](https://img.shields.io/badge/release-v1.4.0-brightgreen)](https://github.com/zhu120212-dot/gta6-scarlett-larp-nvidia/releases)
[![Language: Rust](https://img.shields.io/badge/language-Rust-orange)](#)
[![GPU: NVIDIA DLSS](https://img.shields.io/badge/GPU-NVIDIA%20DLSS%20frame%20gen-76B900)](#)

An independently maintained, NVIDIA-tuned **larp** distribution for a
**Scarlett-era Xbox Series title** the user dumps from their own console —
a clean-room GDK / XGameRuntime translation layer for the **Scarlett**
console SDK that maps `d3d12_xs` → `d3d12`, recompiles RDNA2 shaders to DXIL
at runtime, and passes DirectStorage I/O through to the host filesystem. No
emulation, no virtualization.

## What this is not

- **Not an installer and not a "PC port" download.** Nothing is fetched, patched
  or installed by the launcher; it starts a translation layer you build or
  receive from this repository's releases.
- **No game content is hosted here.** The repository and the release bundle
  contain no title executable, no `.rpf` archive and no decryption keys. Supply
  your own dump from hardware you own.
- **No bypass of any store, DRM or entitlement check.** The layer translates
  GDK/XGameRuntime calls; it does not unlock anything.
- **Not affiliated with the platform holder or the publisher.**

If a download elsewhere claims to install the title for you, it is not this
project.

**This repository contains no game files, code or assets.** You need your own
copy of the game. It is not affiliated with or endorsed by the game's
developer or publisher.

---

## At a glance

| | |
|---|---|
| **Target** | Scarlett-era Xbox Series title, run from your own dump |
| **Approach** | `d3d12_xs` → `d3d12` translation, RDNA2 → DXIL shader recompiler, DirectStorage passthrough — no emulation |
| **GPU / driver path** | NVIDIA RTX 40/50, Streamline DLSS-G, Reflex |
| **Measured** | 24–31 fps on an RTX 5060 Laptop (8 GB) + 16 GB RAM, Windows 11 |
| **Launcher** | `launch.exe` + `picker.ps1` graphics panel; seeds `settings.ini`, runs the layer from a clean dir |
| **Not included** | No game data, no title executable, no `.rpf` archives |

---

## Why test this

Most GTA VI PC efforts are source forks that share one thing: software-paced
frame output and controller-only input. This distribution is different because
it ships real, independently-built work on top of the translation layer, all
of it verifiable in the repo:

- **Frame generation that knows when not to run** — DLSS-G optical flow has
  nothing to interpolate below ~28 fps, and the frames it invents there come
  out as blocks. This build gates generation on the title's own frame time
  with 28/32 hysteresis (`dlssfg.rs` `generation_allowed`), so it pauses
  instead of producing artefacts.
- **Auto resolution that closes the loop** — the render scale steps down the
  same ladder the settings menu offers, holding a target frame rate, and
  steps back up when the GPU has room (`dlss.rs` `auto_scale`). It rides the
  title's existing frame-reset path, so no new plumbing was needed.
- **Native PC mouse & keyboard** — a full WASD + mouse bind set written from
  scratch (`controls.ini`), editable live in-game via `F10`.
- **A graphics menu, not a text file** — `launch.exe` opens a keyboard-driven
  panel (preset / VRS / frame generation / display mode / auto resolution)
  and writes the chosen quality keys into `settings.ini` in place.
- **Unedited video evidence** — three open-world sessions with the frame-rate
  readout visible in the window title bar (see below). Not a text claim.

---

## What's inside

The source tree carries the launcher source, the picker script and the
configuration. The built package (`launch.exe` and `tools\larp\*`) is attached to the
[latest release](https://github.com/zhu120212-dot/gta6-scarlett-larp-nvidia/releases);
build it yourself from this tree with the steps under *Building from source*.

Source layout (what this repository contains):

```
.
├── launch.go                  launcher source (Go, no dependencies)
├── picker.ps1                 the graphics panel (WinForms, one file)
├── launcher.ini               preset / workers / overrides
├── controls.ini               PC mouse & keyboard bindings
├── settings.ini               quality-preset template
├── Cargo.toml                 Rust workspace (the translation layer)
├── crates/                    larp-core .. larp-gpu, larp-hle, larp-shader
└── docs/                      setup, controls, environment variables
```

The release bundle adds what is built rather than written: `launch.exe`
(compiled from `launch.go`) and `tools\larp\` (`larp.exe` compiled from
`crates/`, plus the `dlss\` runtime and the `shader-replace\` files).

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
| CPU submission | ✅ Not the limit | Measured 0.12 ms preparing / 38 ms frame |
| GPU load | ⚠️ The limit | 83% busy; the frame time is the card's work |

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
| GPU busy | ~83% of the frame |
| Frame breakdown | 31.5 ms GPU work + 0.12 ms translation + I/O |

Those figures are from **v1.3** (8 GB VRAM, 16 GB RAM). The interesting part
of the breakdown is what is *not* in it: the translation layer costs 0.12 ms
of a 38 ms frame, so CPU-side work is not what limits this. The card is.

**Evidence.** The readouts below were taken from the larp window title bar during
unedited screen recordings (`30 fps` capture, 2560×1528):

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
| Game | Your own the title's own executable + its `.rpf` archives (your dump) |

---

## Usage

1. Download `larp-NVIDIA-complete-v1.4.zip` from
   **[Releases](https://github.com/zhu120212-dot/gta6-scarlett-larp-nvidia/releases)** and
   extract it.
2. Place your own dump in the folder (the title's executable and its `.rpf` archives)
   in the same folder as `launch.exe`.
3. Double-click **`launch.exe`**.

The launcher verifies every required file first. If anything is missing it
shows a dialog listing exactly what is absent; otherwise it opens the graphics
panel:

```
 QUALITY PRESET            < MEDIUM  >
 VARIABLE RATE SHADING     < OFF     >
 FRAME GENERATION          < ON      >
 BACK UP SETTINGS.INI      < ON      >
 DISPLAY MODE              < FULLSCREEN >
 AUTO RESOLUTION           < 60      >
```

Arrow keys move and change, Enter launches, Esc cancels without starting
anything. The panel is drawn by `picker.ps1` (plain WinForms, one file, no runtime to
install), which is shipped inside the release bundle and lives beside
`launch.exe`; its answer overrides `launcher.ini` for that run. If the file is
not present — a source-only build — the launcher resolves the step from RAM
(`preset = auto`) instead of stopping.

For unattended runs — a benchmark, a recording — set `preset` in
`launcher.ini` to `low` / `medium` / `high` / `ultra` and the panel is skipped.

---

## Optimizations in this build

Everything below is set by `launch.exe`; nothing needs editing by hand.

| Switch | What it does |
|--------|--------------|
| `LARP_UPSCALER=dlss` | NVIDIA DLSS in place of the title's own upscaler |
| `LARP_UPSCALER_SCALE` | Render scale, from the preset (performance / balanced / quality) |
| `LARP_AUTO_SCALE=30/60` | Holds that frame rate by stepping the render scale (see below) |
| `LARP_FRAME_GENERATION=3x` | DLSS-G, 2 generated frames per title frame |
| `LARP_VRS=off` | Variable rate shading; off by default, see the note below |
| `LARP_DISPLAY_MODE` | Borderless full screen or windowed |
| `LARP_NO_TEARING=1` | Composed flip, no tearing |
| `LARP_OWNERLESS_VIEWS=65536` | Prevents the 70-minute frame-time doubling |
| `LARP_PRELOAD_THREADS` | Pipeline-compile workers; unset = from cores and RAM |
| `LARP_QUAD_PREWARM=0` | No quad-mask variants built ahead of use |
| `LARP_DSTORAGE_CACHE_GB` | DirectStorage cache, sized from free disk space |
| `LARP_CONTROLS=mnk` | In-house PC mouse & keyboard bindings |

`launch.exe` copies `settings.ini` into the package's `data\7952987A\` folder
and points larp at it (`LARP_DATA_DIR`), so the quality presets take effect
with no `%LOCALAPPDATA%` setup and survive across launches. The preset writes
only the 13 keys that move frame time; the other 400+ lines of the file keep
whatever they had, comments included (verified: 21,640 bytes and 441 lines in,
same out).

### Auto resolution and the frame-generation band

These two are one mechanism and only make sense together.

DLSS-G invents frames between the title's own. Below roughly 28 fps there is
too much motion between two frames for optical flow to find correspondences,
so it extrapolates — and extrapolated frames are the blocky halo you see
around moving edges. Measured on this hardware at 20 fps: visible blocks on
every moving object.

So generation is gated:

```rust
// dlssfg.rs — 28/32 hysteresis, the gap is what keeps a rate sitting on the
// line from flickering between the two states
let each = if generation_allowed() { each } else { 0 };
```

That alone would leave frame generation permanently off on a card that cannot
reach 28 fps. The other half steps the render scale instead of letting the
rate fall through that line:

```rust
// dlss.rs — the same ladder the settings menu offers
const SCALES: [f64; 6] = [1.0, 0.77, 2.0 / 3.0, 0.58, 0.5, 1.0 / 3.0];
```

Down after 45 frames over 115% of the target budget, up after 210 frames
under 80%, 150-frame cooldown after either. Every step makes the title rebuild
its render targets, so those counts are deliberately wide — an oscillating
scale would be worse than a soft picture.

The loop was already there: `ask_scale` existed for the settings menu, and
`render_frame_begins` already raises the title's frame reset when what is
asked differs from what it was told. What was missing was something deciding
*when* to ask.

### VRS is off by default, and here is why

`crates/larp-gpu/src/vrs.rs` sets `RSSetShadingRate` on every list reset (a
reset returns the rate to 1x1 and the title never sets one). It is implemented
and it works — and it makes the picture worse with DLSS on.

At `1x2` the DLSS input and the frame-generation motion vectors stop being
per-pixel. The reconstructor reads per-pixel data; given a coarser rate it
turns the whole image into horizontal bands. Measured: `1x2` gave **19 fps**
where `1x1` gave **26** — slower, not faster, because the upscaler fell back
to a path that does more work. So the default is off, and the menu row is
there for anyone running with the upscaler and frame generation both off.

### What was measured and rejected

Recorded so nobody repeats the work:

| Attempt | Result |
|---------|--------|
| `--stream-budget 1200` on a 16 GB machine | 377 streamed-memory refusals of 65.4 MB, budget at 1199.5 of 1200.0 MB, then the title's own assert (`0x80000003`). 2000 is the floor. |
| `LARP_QUAD_PREWARM=1` | 93,318 pipelines to build; Windows commit headroom fell under 4 GiB and the layer dropped 57k of them to avoid OOM. Off. |
| `LARP_PRELOAD_THREADS=high` (15 workers) | 15 x ~500 MB of driver compile working set on a 16 GB machine: free RAM to 670 MB, pagefile 10.2 GB, disk queue 61, and 5 pipelines/s instead of 30-50. The layer's own RAM-aware cap is right. |
| `LARP_KEPT_MIPS_MB=128` | That is the hard floor in `mips.rs`; evicted mips were re-streamed every frame and the screen showed blocky low-detail textures. |
| Static pass memoization | `preparing` is 0.12 ms of a 38 ms frame. A content signature costs about as much as the translation it would skip. Not worth the correctness risk. |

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

---

If this build is useful, a star keeps it visible to others searching for a Scarlett-era compatibility layer.
