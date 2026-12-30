//go:build windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestInstallationPathsRejectJunction(t *testing.T) {
	dir := t.TempDir()
	outside := filepath.Join(dir, "outside")
	if err := os.Mkdir(outside, 0700); err != nil {
		t.Fatal(err)
	}
	junction := filepath.Join(dir, "junction")
	cmd := exec.Command("pwsh.exe", "-NoProfile", "-NonInteractive", "-Command",
		"$ErrorActionPreference = 'Stop'; New-Item -ItemType Junction -Path $env:IMORPH_TEST_JUNCTION -Target $env:IMORPH_TEST_OUTSIDE | Out-Null")
	cmd.Env = append(os.Environ(), "IMORPH_TEST_JUNCTION="+junction, "IMORPH_TEST_OUTSIDE="+outside)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("create test junction: %v\n%s", err, out)
	}
	t.Cleanup(func() {
		if err := os.Remove(junction); err != nil {
			t.Errorf("remove test junction: %v", err)
		}
	})
	belowJunction := filepath.Join(junction, "child")
	if err := ensureOrdinaryDirectory(belowJunction); err == nil {
		t.Fatal("created a directory through a junction")
	}
	if err := atomicDataFile(filepath.Join(junction, "prefs.json"), []byte("{}")); err == nil {
		t.Fatal("wrote settings through a junction")
	}
	entries, err := os.ReadDir(outside)
	if err != nil || len(entries) != 0 {
		t.Fatalf("junction target changed: %v (%v)", entries, err)
	}
}
