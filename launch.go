// launch.go — larp-NVIDIA one-click launcher (single-file exe).
// Verifies all required game files, then launches larp.exe with optimized
// environment variables. If files are missing, shows an error dialog.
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
	exeDir := filepath.Dir(exe)

	required := []string{
		"larp.exe",
		"game_scarlett_master.exe",
		filepath.Join("dlss", "nvngx_dlss.dll"),
		filepath.Join("dlss", "nvngx_dlssg.dll"),
		filepath.Join("dlss", "sl.interposer.dll"),
		filepath.Join("dlss", "sl.common.dll"),
		filepath.Join("dlss", "sl.dlss_g.dll"),
		filepath.Join("dlss", "sl.reflex.dll"),
		filepath.Join("dlss", "sl.pcl.dll"),
	}

	var missing []string
	for _, f := range required {
		if _, err := os.Stat(filepath.Join(exeDir, f)); os.IsNotExist(err) {
			missing = append(missing, f)
		}
	}

	dxil, _ := filepath.Glob(filepath.Join(exeDir, "shader-replace", "*.dxil"))
	if len(dxil) == 0 {
		missing = append(missing, filepath.Join("shader-replace", "*.dxil"))
	}

	if len(missing) > 0 {
		msg := "Missing files detected. The game cannot launch.\n\n" +
			strings.Join(missing, "\n") +
			"\n\nDownload the full package from GitHub Releases:\n" +
			"https://github.com/zhu120212-dot/larp-NVIDIA/releases"
		messageBox("larp-NVIDIA - Missing Files", msg, 0x10) // MB_ICONERROR
		os.Exit(1)
	}

	env := map[string]string{
		"LARP_PRELOAD_THREADS": "4",
		"LARP_KEPT_MIPS_MB":    "384",
		"LARP_OWNERLESS_VIEWS": "65536",
		"LARP_DSTORAGE_CACHE_GB": "32",
		"LARP_FG_BACKEND":      "streamline",
		"LARP_NO_TEARING":      "1",
		"LARP_RESOLUTION":      "1920x1080",
		"LARP_UPSCALER":        "dlss",
		"LARP_UPSCALER_SCALE":  "quality",
		"LARP_FRAME_GENERATION": "3x",
		"LARP_FRAME_GENERATOR": "dlss",
		"LARP_TEXTURE_DETAIL":  "1 level down",
		"LARP_SHARPENING":      "0.4",
		"LARP_CONTROLS":        "mnk",
	}
	controlsIni := filepath.Join(exeDir, "controls.ini")
	if _, err := os.Stat(controlsIni); err == nil {
		env["LARP_CONTROLS_INI"] = controlsIni
	}
	for k, v := range env {
		os.Setenv(k, v)
	}

	larpExe := filepath.Join(exeDir, "larp.exe")
	gameExe := filepath.Join(exeDir, "game_scarlett_master.exe")

	cmd := exec.Command(larpExe, "run", "--console", "series-s",
		"--stream-budget", "2000", "--card-budget", "7168",
		"--execute", gameExe)
	cmd.Dir = exeDir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	fmt.Println("=== larp-NVIDIA launcher ===")
	fmt.Println("All checks passed. Launching game...")

	if err := cmd.Run(); err != nil {
		fmt.Printf("Launch error: %v\n", err)
	}
	fmt.Printf("Exit code: %d\n", cmd.ProcessState.ExitCode())
	fmt.Println("Press Enter to close...")
	buf := make([]byte, 1)
	_, _ = os.Stdin.Read(buf)
}
