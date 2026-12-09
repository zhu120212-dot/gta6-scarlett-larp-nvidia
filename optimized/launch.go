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
	"strings"
	"syscall"
	"unsafe"
)

func messageBox(title, text string, flags uintptr) {
	user32 := syscall.NewLazyDLL("user32.dll")
	proc := user32.NewProc("MessageBoxW")
	t, _ := syscall.UTF16PtrFromString(title)
	m, _ := syscall.UTF16PtrFromString(text)
	proc.Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(m)), flags)
}

func main() {
	exe, err := os.Executable()
	if err != nil {
		exe = os.Args[0]
	}
	root := filepath.Dir(exe) // launch.exe sits in the package root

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

	env := map[string]string{
		"LARP_DATA_DIR":          dataDir,
		"LARP_PRELOAD_THREADS":  "4",
		"LARP_KEPT_MIPS_MB":     "384",
		"LARP_OWNERLESS_VIEWS":  "65536",
		"LARP_DSTORAGE_CACHE_GB": "32",
		"LARP_FG_BACKEND":       "streamline",
		"LARP_NO_TEARING":       "1",
		"LARP_RESOLUTION":       "1920x1080",
		"LARP_UPSCALER":         "dlss",
		"LARP_UPSCALER_SCALE":   "quality",
		"LARP_FRAME_GENERATION": "3x",
		"LARP_FRAME_GENERATOR":  "dlss",
		"LARP_TEXTURE_DETAIL":   "1 level down",
		"LARP_SHARPENING":       "0.4",
		"LARP_CONTROLS":         "mnk",
	}
	controlsIni := filepath.Join(root, "controls.ini")
	if _, err := os.Stat(controlsIni); err == nil {
		env["LARP_CONTROLS_INI"] = controlsIni
	}
	for k, v := range env {
		os.Setenv(k, v)
	}

	cmd := exec.Command(larpExe, "run", "--console", "series-s",
		"--stream-budget", "2000", "--card-budget", "7168",
		"--execute", gameExe)
	cmd.Dir = larpDir // CRITICAL: run from clean dir to load SYSTEM msvcp140.dll
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	fmt.Println("=== larp-NVIDIA launcher ===")
	fmt.Println("All checks passed. Launching game...")
	fmt.Printf("larp dir: %s\n", larpDir)

	if err := cmd.Run(); err != nil {
		fmt.Printf("Launch error: %v\n", err)
	}
	fmt.Printf("Exit code: %d\n", cmd.ProcessState.ExitCode())
	fmt.Println("Press Enter to close...")
	buf := make([]byte, 1)
	_, _ = os.Stdin.Read(buf)
}
