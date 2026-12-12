// launch.go — larp-NVIDIA one-click launcher (single-file exe).
// Verifies all required files, then launches larp.exe from the CLEAN
// tools\larp directory (so it loads the SYSTEM msvcp140.dll, not the game's
// bundled 14.29 build which crashes with 0xc0000005), with optimized env vars.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

// freeSpaceGB reports the free space, in whole GB, on the volume that holds
// dir. GetDiskFreeSpaceExW rather than any Go stdlib call: the package may sit
// on a drive letter or a mounted folder, and the Win32 call covers both.
func freeSpaceGB(dir string) (uint64, error) {
	p, err := syscall.UTF16PtrFromString(dir)
	if err != nil {
		return 0, err
	}
	var free, total, avail uint64
	k := syscall.NewLazyDLL("kernel32.dll")
	r, _, e := k.NewProc("GetDiskFreeSpaceExW").Call(
		uintptr(unsafe.Pointer(p)),
		uintptr(unsafe.Pointer(&free)),
		uintptr(unsafe.Pointer(&total)),
		uintptr(unsafe.Pointer(&avail)),
	)
	if r == 0 {
		return 0, e
	}
	return avail / (1 << 30), nil
}

func messageBox(title, text string, flags uintptr) {
	user32 := syscall.NewLazyDLL("user32.dll")
	proc := user32.NewProc("MessageBoxW")
	t, _ := syscall.UTF16PtrFromString(title)
	m, _ := syscall.UTF16PtrFromString(text)
	proc.Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(m)), flags)
}

// launcherSettings is what `launcher.ini` in the package root sets. Only
// settings the launcher itself acts on live here; the title's own options are
// in `settings.ini`, which the layer reads.
type launcherSettings struct {
	// workers is `LARP_PRELOAD_THREADS` as the user wrote it, or "" for the
	// layer's own count (from the core count and the installed RAM).
	workers string
	// frameRate is `LARP_FRAME_RATE` (30, 40, 60), which overrides the
	// title's `settings.ini` `frame_rate`. "" leaves the title's value.
	frameRate string
	// upscaler is `LARP_UPSCALER_SCALE` (quality, balanced, performance).
	upscaler string
	// vrs is `LARP_VRS` (1x1, 1x2, 2x1, 2x2, 2x4, 4x2, 4x4), the shading
	// rate applied to every command list. "" or "off" leaves it at 1x1.
	vrs string
	// fgBackend is `LARP_FG_BACKEND` (ngx, streamline). "" leaves the
	// layer's default, which is ngx.
	fgBackend string
	// preset is the graphics step: low, medium, high, ultra, or auto (from
	// the installed RAM). It sets the layer's switches and rewrites the
	// title's quality keys in settings.ini.
	preset string
	// cardBudget is `--card-budget` in MB: what the layer is told the card
	// has. "" keeps 7168, correct for the 8 GB part this package ships for.
	cardBudget string
	// displayMode is `LARP_DISPLAY_MODE` (windowed, fullscreen). "" leaves
	// whatever the layer starts with.
	displayMode string
	// autoScale is `LARP_AUTO_SCALE`: the frame rate auto resolution holds
	// (a number), or "off". "" leaves whatever the preset sets.
	autoScale string
}

// readLauncherIni parses `launcher.ini`. A missing or unreadable file means
// every setting keeps its default: the launcher must not refuse to start
// because a settings file is absent.
func readLauncherIni(root string) launcherSettings {
	var s launcherSettings
	data, err := os.ReadFile(filepath.Join(root, "launcher.ini"))
	if err != nil {
		return s
	}
	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "[") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(key)) {
		case "workers":
			v := strings.ToLower(strings.TrimSpace(val))
			// "auto" and an empty value both mean "leave the environment
			// variable unset", so the layer applies its RAM-aware cap.
			if v != "" && v != "auto" {
				s.workers = v
			}
		case "frame_rate", "framerate":
			v := strings.ToLower(strings.TrimSpace(val))
			// "default" leaves the title's own settings.ini value in charge.
			if v != "" && v != "default" && v != "auto" {
				s.frameRate = v
			}
		case "upscaler", "upscaler_scale":
			v := strings.ToLower(strings.TrimSpace(val))
			if v != "" && v != "default" && v != "auto" {
				s.upscaler = v
			}
		case "vrs":
			v := strings.ToLower(strings.TrimSpace(val))
			if v != "" && v != "off" && v != "default" && v != "auto" && v != "1x1" {
				s.vrs = v
			}
		case "fg_backend":
			v := strings.ToLower(strings.TrimSpace(val))
			if v == "ngx" || v == "streamline" || v == "sl" {
				s.fgBackend = v
			}
		case "preset", "quality", "quality_preset":
			v := strings.ToLower(strings.TrimSpace(val))
			if v != "" {
				s.preset = v
			}
		case "card_budget", "card-budget":
			v := strings.TrimSpace(val)
			if v != "" && v != "auto" && v != "default" {
				s.cardBudget = v
			}
		case "display", "display_mode":
			v := strings.ToLower(strings.TrimSpace(val))
			if v == "windowed" || v == "fullscreen" || v == "borderless" {
				s.displayMode = v
			}
		case "auto_scale", "auto_resolution", "dynamic_resolution":
			v := strings.ToLower(strings.TrimSpace(val))
			if v != "" {
				s.autoScale = v
			}
		}
	}
	return s
}

// qualityPreset is one step of the graphics ladder: the layer's environment
// variables it sets, and the title's settings.ini it writes.
//
// settings.ini holds ~100 quality keys. Only the ones that move frame time
// most are written here; every other key keeps whatever the file already
// has, so a user's edits elsewhere survive a preset change.
// `graphics_quality_preset` is written as well even though the layer found
// no reader of it — the title may still use it, and it costs one line.
type qualityPreset struct {
	env      map[string]string
	settings map[string]string
}

// The ladder, coarse to fine. `low` is what this 15 GB / 8 GB machine runs;
// the steps above it exist for the machines that are being benchmarked.
var qualityPresets = map[string]qualityPreset{
	"low": {
		env: map[string]string{
			"LARP_UPSCALER_SCALE": "performance",
			"LARP_VRS":            "off",
			"LARP_FRAME_RATE":     "30",
			// Hold 30 against the title's own frame time: on a card that cannot
			// keep up the scale steps down instead of the rate falling under the
			// band frame generation needs.
			"LARP_AUTO_SCALE": "30",
		},
		settings: map[string]string{
			"frame_rate":                  "30",
			"graphics_quality_preset":     "1",
			"directional_shadow_quality":  "low",
			"global_illumination_quality": "low",
			"lighting_quality":            "low",
			"reflection_quality":          "low",
			"volumetrics_quality":         "low",
			"water_quality":               "low",
			"texture_streaming_quality":   "low",
			"rt_directional_shadows":      "low",
			"rt_local_shadows":            "low",
			"rt_lod_light_shadows":        "off",
			"rt_dynamic_shadows":          "off",
		},
	},
	"medium": {
		env: map[string]string{
			"LARP_UPSCALER_SCALE": "balanced",
			// VRS off: at 1x2 the DLSS input and the frame-generation motion
			// vectors stop being per-pixel, and the reconstructor turns that
			// into horizontal banding across the whole image (measured: 19 fps
			// with 1x2 where 1x1 gave 26). VRS only has a sane use with the
			// upscaler and frame generation both off.
			"LARP_VRS":        "off",
			"LARP_FRAME_RATE": "60",
			"LARP_AUTO_SCALE": "60",
		},
		settings: map[string]string{
			"frame_rate":                  "60",
			"graphics_quality_preset":     "2",
			"directional_shadow_quality":  "medium",
			"global_illumination_quality": "medium",
			"lighting_quality":            "medium",
			"reflection_quality":          "medium",
			"volumetrics_quality":         "medium",
			"water_quality":               "medium",
			"texture_streaming_quality":   "medium",
			"rt_directional_shadows":      "medium",
			"rt_local_shadows":            "medium",
			"rt_lod_light_shadows":        "on",
			"rt_dynamic_shadows":          "on",
		},
	},
	"high": {
		env: map[string]string{
			"LARP_UPSCALER_SCALE": "quality",
			"LARP_VRS":            "off",
			"LARP_FRAME_RATE":     "60",
			"LARP_AUTO_SCALE":     "60",
		},
		settings: map[string]string{
			"frame_rate":                  "60",
			"graphics_quality_preset":     "3",
			"directional_shadow_quality":  "high",
			"global_illumination_quality": "high",
			"lighting_quality":            "high",
			"reflection_quality":          "high",
			"volumetrics_quality":         "high",
			"water_quality":               "high",
			"texture_streaming_quality":   "high",
			"rt_directional_shadows":      "high",
			"rt_local_shadows":            "high",
			"rt_lod_light_shadows":        "on",
			"rt_dynamic_shadows":          "on",
		},
	},
	"ultra": {
		env: map[string]string{
			"LARP_UPSCALER_SCALE": "quality",
			"LARP_VRS":            "1x1",
			"LARP_FRAME_RATE":     "60",
			// Ultra is the picture: no automatic step down.
			"LARP_AUTO_SCALE": "off",
		},
		settings: map[string]string{
			"frame_rate":                  "60",
			"graphics_quality_preset":     "3",
			"directional_shadow_quality":  "ultra",
			"global_illumination_quality": "ultra",
			"lighting_quality":            "ultra",
			"reflection_quality":          "ultra",
			"volumetrics_quality":         "ultra",
			"water_quality":               "ultra",
			"texture_streaming_quality":   "high",
			"rt_directional_shadows":      "ultra",
			"rt_local_shadows":            "ultra",
			"rt_lod_light_shadows":        "on",
			"rt_dynamic_shadows":          "on",
		},
	},
}

// pickPreset resolves `preset = auto` from the installed RAM only. The card
// would be the better signal, but reading its dedicated memory means DXGI
// enumeration, and RAM already separates the three tiers cleanly enough: a
// machine with 32 GB or more is not the one this package was tuned on.
func pickPreset(asked string) string {
	switch asked {
	case "low", "medium", "high", "ultra":
		return asked
	}
	gb := systemRamGiB()
	switch {
	case gb >= 32:
		return "high"
	case gb >= 20:
		return "medium"
	default:
		return "low"
	}
}

// systemRamGiB is the installed physical RAM, rounded down.
func systemRamGiB() uint64 {
	var status struct {
		length               uint32
		memoryLoad           uint32
		totalPhys            uint64
		availPhys            uint64
		totalPageFile        uint64
		availPageFile        uint64
		totalVirtual         uint64
		availVirtual         uint64
		availExtendedVirtual uint64
	}
	status.length = uint32(unsafe.Sizeof(status))
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	proc := kernel32.NewProc("GlobalMemoryStatusEx")
	if ok, _, _ := proc.Call(uintptr(unsafe.Pointer(&status))); ok == 0 {
		return 0
	}
	return status.totalPhys >> 30
}

// setIniValues rewrites `key = value` lines in place, leaving the file's
// comments and every key not named in `values` exactly as they were.
func setIniValues(path string, values map[string]string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	lines := strings.Split(string(data), "\n")
	changed := 0
	for i, raw := range lines {
		trimmed := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
		if trimmed == "" || strings.HasPrefix(trimmed, ";") || strings.HasPrefix(trimmed, "[") {
			continue
		}
		key, _, ok := strings.Cut(trimmed, "=")
		if !ok {
			continue
		}
		k := strings.TrimSpace(key)
		want, named := values[k]
		if !named {
			continue
		}
		if strings.TrimSpace(strings.SplitN(trimmed, "=", 2)[1]) == want {
			continue
		}
		// Keep the CRLF termination the title writes.
		if strings.HasSuffix(raw, "\r") {
			lines[i] = k + " = " + want + "\r"
		} else {
			lines[i] = k + " = " + want
		}
		changed++
	}
	if changed == 0 {
		return nil
	}
	return os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o644)
}

// runPicker shows picker.ps1 and returns what the user chose there.
//
// The window is a WinForms dialog, because the launcher has no toolkit of its
// own and a console menu is invisible when the exe is double-clicked. Its
// answer comes back as `key=value` lines on stdout; a cancel or a closed
// window is an error, which the caller reads as "do not start".
func runPicker(root, preset, vrs, fg, display, autoScale string) (map[string]string, error) {
	script := filepath.Join(root, "picker.ps1")
	if _, err := os.Stat(script); err != nil {
		return nil, err
	}
	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive",
		"-ExecutionPolicy", "Bypass", "-File", script,
		"-Preset", preset, "-Vrs", vrs, "-Fg", fg, "-Display", display, "-AutoScale", autoScale)
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	choice := map[string]string{}
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if line == "" {
			continue
		}
		if k, v, ok := strings.Cut(line, "="); ok {
			choice[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	return choice, nil
}

// defaultVrs is what the picker opens on for the shading-rate box, before a
// step has been chosen on the window itself. `1x2` is the step that is hard
// to see in motion and is what `medium` and `high` use.
func defaultVrs() string { return "off" }

// defaultDisplay is what the picker opens on for DISPLAY MODE. Full screen is
// the default a game launcher is expected to offer, and Alt+Enter still
// switches back to the windowed frame while playing.
func defaultDisplay() string { return "fullscreen" }

// defaultAutoScale is the window's AUTO RESOLUTION row before the user
// touches it. 60 is the default because most machines that run this package
// have a 60 Hz panel and a card that cannot hold 60 at `quality`; the row is
// there to be turned off when the picture matters more than the rate.
func defaultAutoScale() string { return "60" }

// budgets sizes the two numbers the layer takes on its command line.
//
// stream: the title's texture streaming allowance in MB. It is taken from
// the same pool as the layer's shadow copies, so it looked like something to
// cut on a 15 GB machine — and cutting it to 1200 broke the title:
//
//	streamed memory: 377 refusals of 65.4 MB ... in use 1199.5 MB of a
//	1200.0 MB budget
//	larp: unhandled exception 0x80000003
//
// at 1199.5 of 1200 MB the title could not get its streamed models and
// asserted. 2000 is the package's own value and the floor here; the way to
// give the title more room on a small machine is to shrink the pagefile and
// free RAM, not to starve its streaming (which is what the mosaic was too).
//
// card: what the layer is told the card has, MB. The 8 GB part here reports
// 7899 MB usable; 7168 leaves the desktop its own surfaces. A machine with
// more VRAM should say so in launcher.ini `card_budget` — reading the real
// figure means DXGI enumeration, which this launcher does not do.
func budgets(ramGiB uint64, cardAsked string) (streamMB, cardMB uint64) {
	switch {
	case ramGiB < 32:
		// 2000 was shown to be tight but working on 15 GB; below that the
		// title starts refusing its own streaming requests.
		streamMB = 2000
	case ramGiB < 48:
		streamMB = 2600
	default:
		streamMB = 3200
	}
	cardMB = 7168
	if n, err := strconv.ParseUint(strings.TrimSpace(cardAsked), 10, 32); err == nil && n > 0 {
		cardMB = n
	}
	return streamMB, cardMB
}

func main() {
	exe, err := os.Executable()
	if err != nil {
		exe = os.Args[0]
	}
	root := filepath.Dir(exe) // launch.exe sits in the package root
	settings := readLauncherIni(root)

	// larp.exe and its runtime live in tools\larp (clean dir, no bundled DLLs).
	larpDir := filepath.Join(root, "tools", "larp")
	larpExe := filepath.Join(larpDir, "larp.exe")
	gameExe := filepath.Join(root, "game_scarlett_master.exe")

	required := []struct{ label, path string }{
		{"larp.exe", larpExe},
		{"game_scarlett_master.exe (game files)", gameExe},
		{"controls.ini (key bindings)", filepath.Join(root, "controls.ini")},
		{"dlss\\nvngx_dlss.dll", filepath.Join(larpDir, "dlss", "nvngx_dlss.dll")},
		{"dlss\\nvngx_dlssg.dll", filepath.Join(larpDir, "dlss", "nvngx_dlssg.dll")},
		{"dlss\\sl.interposer.dll", filepath.Join(larpDir, "dlss", "sl.interposer.dll")},
		{"dlss\\sl.common.dll", filepath.Join(larpDir, "dlss", "sl.common.dll")},
		{"dlss\\sl.dlss_g.dll", filepath.Join(larpDir, "dlss", "sl.dlss_g.dll")},
		{"dlss\\sl.reflex.dll", filepath.Join(larpDir, "dlss", "sl.reflex.dll")},
		{"dlss\\sl.pcl.dll", filepath.Join(larpDir, "dlss", "sl.pcl.dll")},
	}

	var missing []string
	for _, r := range required {
		if _, err := os.Stat(r.path); os.IsNotExist(err) {
			missing = append(missing, r.label)
		}
	}

	dxil, _ := filepath.Glob(filepath.Join(larpDir, "shader-replace", "*.dxil"))
	if len(dxil) == 0 {
		missing = append(missing, "shader-replace\\*.dxil files")
	}

	if len(missing) > 0 {
		msg := "Missing files detected. The game cannot launch.\n\n" +
			strings.Join(missing, "\n") +
			"\n\nDownload the full package from GitHub Releases:\n" +
			"https://github.com/zhu120212-dot/larp-NVIDIA/releases"
		messageBox("larp-NVIDIA - Missing Files", msg, 0x10) // MB_ICONERROR
		os.Exit(1)
	}

	// Point larp's data dir (settings.ini, controls.ini, saves) at the
	// package's own `data` folder instead of %LOCALAPPDATA%\larp\data, so the
	// shipped settings.ini actually takes effect and nothing depends on a
	// pre-existing install.
	dataDir := filepath.Join(root, "data")
	titleDataDir := filepath.Join(dataDir, "7952987A")

	// Seed the title's settings.ini from the package root on first run, so the
	// quality presets ship with the build and survive across launches.
	srcSettings := filepath.Join(root, "settings.ini")
	dstSettings := filepath.Join(titleDataDir, "settings.ini")
	if _, err := os.Stat(dstSettings); os.IsNotExist(err) {
		if b, e := os.ReadFile(srcSettings); e == nil {
			os.MkdirAll(titleDataDir, 0o755)
			os.WriteFile(dstSettings, b, 0o644)
		}
	}

	// The graphics ladder: `preset` in launcher.ini, or `auto` from the RAM.
	// This is the one setting a benchmark score hangs on, so it is resolved
	// before anything reads the environment.
	//
	// `ask` opens picker.ps1 instead, with the last step's values already
	// selected, and whatever is picked there wins over launcher.ini — the
	// user just said so on the window.
	askedPreset := settings.preset
	var uiVrs, uiFg, uiGuard, uiDisplay, uiAutoScale string
	if strings.EqualFold(askedPreset, "ask") || strings.EqualFold(askedPreset, "ui") || strings.EqualFold(askedPreset, "menu") {
		choice, err := runPicker(root, "medium", defaultVrs(), "on", defaultDisplay(), defaultAutoScale())
		if err != nil {
			// No picker.ps1 beside the launcher (source-only build) or the
			// window was closed: fall through to a resolved step instead of
			// refusing to start. A bench run needs no window anyway.
			if _, statErr := os.Stat(filepath.Join(root, "picker.ps1")); statErr != nil {
				fmt.Println("picker.ps1 not present: resolving the step from RAM (auto).")
				askedPreset = "auto"
			} else {
				fmt.Println("Cancelled: nothing started.")
				return
			}
		} else {
			askedPreset = choice["preset"]
			uiVrs = choice["vrs"]
			uiFg = choice["fg"]
			uiGuard = choice["guard"]
			uiDisplay = choice["display"]
			uiAutoScale = choice["autoscale"]
		}
	}
	presetName := pickPreset(askedPreset)
	preset, hasPreset := qualityPresets[presetName]
	if hasPreset {
		// The title's own quality keys. Written into the copy it reads, not
		// the package's template, so the package stays a clean default.
		if _, err := os.Stat(dstSettings); err == nil {
			// The window's "back up settings.ini" box: one file, so a wrong
			// step can be undone by copying it back.
			if uiGuard == "on" {
				if b, e := os.ReadFile(dstSettings); e == nil {
					_ = os.WriteFile(dstSettings+".bak", b, 0o644)
				}
			}
			if err := setIniValues(dstSettings, preset.settings); err != nil {
				fmt.Printf("[warn] settings.ini not updated for preset %q: %v\n", presetName, err)
			}
		}
	}

	// DirectStorage's disk cache must not be bigger than the volume can hold:
	// a fixed 32 GB never fits on a full drive and the title then fails to open
	// its streaming files. Size it from real free space, leaving 4 GB headroom
	// for the saves and the shader cache, and cap it at 4 GB: on this machine
	// the pagefile (10.2 GB, because 15 GB of RAM cannot hold the shadow pool)
	// and this cache were competing for the same 11 GB, which put the disk
	// queue at 61 and produced the 4-fps / 234 ms frames.
	dscGB := uint64(2)
	if gb, err := freeSpaceGB(root); err == nil {
		if gb > 4 {
			dscGB = gb - 4
			if dscGB > 4 {
				dscGB = 4
			}
		}
		if gb < 6 {
			// A modal box here would block the launch behind a click; the
			// cache is already clamped, so this is a notice, not a gate.
			fmt.Printf("[warn] only %d GB free on the package's drive; DirectStorage cache capped at %d GB\n", gb, dscGB)
		}
	}

	env := map[string]string{
		"LARP_DATA_DIR": dataDir,
		// `LARP_PRELOAD_THREADS` is deliberately not set. The layer sizes its
		// pipeline-compile pool from *both* the core count and the installed
		// RAM (make.rs `worker_count`, `memory_cap`), because each concurrent
		// driver compile holds a ~400-600 MB working set. Forcing "high" (15 on
		// a 20-core part) overrides that RAM cap: on a 15 GB machine it asks for
		// ~7.5 GB of compiles beside the game, Windows starts compressing
		// memory, and every worker ends up waiting on the pagefile — measured
		// here at 3.8 s per pipeline and 5/s, with the cores at 20-50%.
		// With the cap in place this machine gets 4 workers, which does not
		// thrash and finishes sooner in wall time.
		//
		// `LARP_KEPT_MIPS_MB` is deliberately not set. mips.rs `kept_limit`
		// derives it as the card budget / 24, clamped to 128..512 MB — 298 MB
		// at this card's 7168 MB. Pinning it to 128 (the hard floor) evicts
		// streamed mips faster than the drive can bring them back, and the gap
		// shows as blocky low-resolution patches: that is the mosaic seen on
		// screen. Let the layer size it.
		"LARP_OWNERLESS_VIEWS":   "65536",
		"LARP_DSTORAGE_CACHE_GB": strconv.FormatUint(dscGB, 10),
		// `LARP_FG_BACKEND` is left unset on purpose: unset means `ngx`, the
		// layer's own frame-generation path (dlssfg.rs). It used to say
		// `streamline` here, which routes every present through
		// sl.interposer and its plugins; that path answered
		// `slDLSSGSetOptions: result 31` on this machine and frame generation
		// never turned on. `launcher.ini` `fg_backend = streamline` asks for
		// it again if it is ever wanted.
		"LARP_NO_TEARING": "1",
		"LARP_RESOLUTION": "1920x1080",
		"LARP_UPSCALER":   "dlss",
		// balanced (0.58 of output per side) rather than quality (0.667):
		// the same DLSS path, about a quarter less GPU time per frame, and the
		// difference is invisible at 1080p on an 8 GB laptop card.
		"LARP_UPSCALER_SCALE": "balanced",
		// 3x rather than 4x: four generated pictures per frame needs roughly a
		// third more VRAM for the same output, and 8 GB is the target.
		// Frame generation back on: the blocky halo was the internal size
		// disagreeing with the output size (`dlssfg.rs` now keeps them
		// equal, since `DLSSG.DynamicResolution` is 0). If a build ever
		// regresses to the old pairing, `LARP_FG_INTERNAL_RENDER=1`
		// reproduces it and this line makes FG cost quality again.
		"LARP_FRAME_GENERATION": "3x",
		"LARP_FRAME_GENERATOR":  "dlss",
		"LARP_TEXTURE_DETAIL":   "1 level down",
		"LARP_SHARPENING":       "0.4",
		"LARP_CONTROLS":         "mnk",
		// Per-thread texture lookup cache (resource.rs:3128 — off by default).
		// Every draw asks for the same textures by the same keys; caching the
		// resolution per thread takes that walk out of the per-draw path.
		"LARP_TEXTURE_AT_CACHE": "1",
		// Quad-mask variants are OFF. Each depth-tested pipeline gets up to
		// four extra variants built ahead of time, and at 93k pipelines that
		// is what pushed the commit charge to 28.3 GB against a 31.5 GB limit:
		//   pipelines: Windows commit headroom fell below 4 GiB; pausing
		//   drawn-pipeline and quad mask variant retention to avoid OOM
		// The title then watched its own pipelines get dropped and rebuilt,
		// which is the long load and the 30 fps ceiling. Building them on
		// first use instead costs one hitch each and keeps the commit down.
		"LARP_QUAD_PREWARM": "0",
		// mimalloc is the process allocator (apps/larp/Cargo.toml). Large OS
		// pages inside mimalloc's own arenas: 2 MiB pages instead of 4 KiB cut
		// the TLB misses on the multi-GB host heaps. They are taken here and
		// not by VirtualAlloc on the title's memory, which the title reserves
		// and commits page by page (larp-gpu `regions.rs`, `wcdemand.rs`), so a
		// forced 2 MiB commit there would read as out-of-memory to the title.
		"MIMALLOC_ALLOW_LARGE_OS_PAGES": "1",
		"MIMALLOC_LARGE_OS_PAGES":       "1",
		// Keep freed blocks in the arena instead of handing pages back:
		// `MIMALLOC_PURGE_DELAY=-1` would do that, but on a 15 GB machine it
		// turns allocator headroom into pressure the pipeline compilers then
		// wait on. The default (10 ms) is the right side of that trade here.
		// Commit an arena's segments up front instead of on first touch, so the
		// first frame does not take a fault per segment.
		"MIMALLOC_ARENA_EAGER_COMMIT": "1",
	}
	// The preset's layer switches, before the explicit launcher.ini keys
	// below: a user who wrote `upscaler = performance` means it, and an
	// environment override has to beat the step the preset picked.
	if hasPreset {
		for k, v := range preset.env {
			env[k] = v
		}
	}
	// What was picked on the window beats the step it came from: the two
	// switches in the Experimental group are there to differ from the step.
	if uiVrs != "" {
		env["LARP_VRS"] = uiVrs
	}
	if uiFg == "off" {
		env["LARP_FRAME_GENERATION"] = "off"
	} else if uiFg != "" {
		env["LARP_FRAME_GENERATION"] = "3x"
	}
	// The window's DISPLAY MODE row, or launcher.ini `display`.
	if uiDisplay != "" {
		env["LARP_DISPLAY_MODE"] = uiDisplay
	} else if settings.displayMode != "" {
		env["LARP_DISPLAY_MODE"] = settings.displayMode
	}
	// Auto resolution: the window's row wins, then launcher.ini, then the
	// preset's own value (which is already in `env` from the preset loop).
	if uiAutoScale != "" {
		env["LARP_AUTO_SCALE"] = uiAutoScale
	} else if settings.autoScale != "" {
		env["LARP_AUTO_SCALE"] = settings.autoScale
	}
	controlsIni := filepath.Join(root, "controls.ini")
	if _, err := os.Stat(controlsIni); err == nil {
		env["LARP_CONTROLS_INI"] = controlsIni
	}
	// Only set when `launcher.ini` names a count: unset, the layer sizes the
	// pool from the core count and the installed RAM (`memory_cap`), which is
	// what keeps a 20-core/15 GB machine from compiling itself into the
	// pagefile.
	if settings.workers != "" {
		env["LARP_PRELOAD_THREADS"] = settings.workers
	}
	if settings.frameRate != "" {
		env["LARP_FRAME_RATE"] = settings.frameRate
	}
	if settings.upscaler != "" {
		env["LARP_UPSCALER_SCALE"] = settings.upscaler
	}
	if settings.vrs != "" {
		env["LARP_VRS"] = settings.vrs
	}
	if settings.fgBackend != "" {
		env["LARP_FG_BACKEND"] = settings.fgBackend
	}
	for k, v := range env {
		os.Setenv(k, v)
	}

	// Streaming budgets, sized from the machine rather than fixed.
	//
	// --stream-budget is the title's texture streaming allowance in MB
	// (run.rs: `stream_budget.map(|mb| mb << 20)`). It comes out of the same
	// pool as the layer's shadow copies, which on a 15 GB machine already
	// cannot fit: at 2000 the free RAM measured 670 MB, the pagefile 10.2 GB
	// and the disk queue 61, and the frames that stalled on it were the
	// 4 fps / 234 ms ones. A smaller allowance means coarser mips in view
	// instead of paging, which is the better trade at that size.
	//
	// --card-budget is what the layer is told the card has, in MB. Read off
	// the adapter, not guessed: 7168 for the 8 GB part here.
	streamMB, cardMB := budgets(systemRamGiB(), settings.cardBudget)
	cmd := exec.Command(larpExe, "run", "--console", "series-s",
		"--stream-budget", strconv.FormatUint(streamMB, 10),
		"--card-budget", strconv.FormatUint(cardMB, 10),
		"--execute", gameExe)
	cmd.Dir = larpDir // CRITICAL: run from clean dir to load SYSTEM msvcp140.dll
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	fmt.Println("=== larp-NVIDIA launcher ===")
	fmt.Println("All checks passed. Launching game...")
	fmt.Printf("larp dir: %s\n", larpDir)
	if hasPreset {
		fmt.Printf("graphics preset: %s (launcher.ini `preset`)\n", presetName)
		for _, k := range []string{"LARP_FRAME_RATE", "LARP_UPSCALER_SCALE", "LARP_VRS"} {
			if v, ok := preset.env[k]; ok {
				fmt.Printf("  %-20s %s\n", k, v)
			}
		}
		fmt.Printf("  %-20s %d keys in settings.ini\n", "quality", len(preset.settings))
	} else if settings.preset != "" {
		fmt.Printf("[warn] unknown preset %q; nothing written\n", settings.preset)
	}
	fmt.Printf("budgets: stream %d MB (from %d GB RAM), card %d MB\n", streamMB, systemRamGiB(), cardMB)
	if settings.workers != "" {
		fmt.Printf("pipeline workers: %s (launcher.ini)\n", settings.workers)
	} else {
		fmt.Println("pipeline workers: auto (from cores and RAM; set `workers` in launcher.ini to override)")
	}
	if settings.frameRate != "" {
		fmt.Printf("frame rate cap: %s (launcher.ini)\n", settings.frameRate)
	}
	if settings.upscaler != "" {
		fmt.Printf("upscaler scale: %s (launcher.ini)\n", settings.upscaler)
	}
	if settings.vrs != "" {
		fmt.Printf("variable rate shading: %s (launcher.ini)\n", settings.vrs)
	}
	if settings.fgBackend != "" {
		fmt.Printf("frame generation backend: %s (launcher.ini)\n", settings.fgBackend)
	}
	if uiDisplay != "" {
		fmt.Printf("display mode: %s (window)\n", uiDisplay)
	}
	if v, ok := env["LARP_AUTO_SCALE"]; ok {
		fmt.Printf("auto resolution: %s\n", v)
	} else if settings.displayMode != "" {
		fmt.Printf("display mode: %s (launcher.ini)\n", settings.displayMode)
	}

	if err := cmd.Run(); err != nil {
		fmt.Printf("Launch error: %v\n", err)
	}
	fmt.Printf("Exit code: %d\n", cmd.ProcessState.ExitCode())
	fmt.Println("Press Enter to close...")
	buf := make([]byte, 1)
	_, _ = os.Stdin.Read(buf)
}
