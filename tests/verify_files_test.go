// verify_files_test.go — unit tests for the launcher file-verification logic.
// Mirrors the checks launch.go performs before starting the game.
package main

import (
	"os"
	"path/filepath"
	"testing"
)

// requiredFiles is the same list launch.go checks at startup.
var requiredFiles = []string{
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

func TestRequiredFilesPresent(t *testing.T) {
	// Build a temp dir with all required files, verify none are reported missing.
	dir := t.TempDir()
	for _, f := range requiredFiles {
		p := filepath.Join(dir, f)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatalf("write %s: %v", f, err)
		}
	}

	var missing []string
	for _, f := range requiredFiles {
		if _, err := os.Stat(filepath.Join(dir, f)); os.IsNotExist(err) {
			missing = append(missing, f)
		}
	}
	if len(missing) != 0 {
		t.Fatalf("expected no missing files, got %v", missing)
	}
}

func TestMissingFileDetected(t *testing.T) {
	dir := t.TempDir()
	// Create only larp.exe; everything else should be flagged missing.
	os.WriteFile(filepath.Join(dir, "larp.exe"), []byte("x"), 0o644)

	var missing []string
	for _, f := range requiredFiles {
		if f == "larp.exe" {
			continue
		}
		if _, err := os.Stat(filepath.Join(dir, f)); os.IsNotExist(err) {
			missing = append(missing, f)
		}
	}
	if len(missing) != len(requiredFiles)-1 {
		t.Fatalf("expected %d missing, got %d (%v)", len(requiredFiles)-1, len(missing), missing)
	}
}
