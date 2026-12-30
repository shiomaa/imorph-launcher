//go:build windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestNativeProductVersionMatchesWindows(t *testing.T) {
	for _, name := range []string{"notepad.exe", "cmd.exe"} {
		p := filepath.Join(os.Getenv("SystemRoot"), "System32", name)
		if _, e := os.Stat(p); e != nil {
			t.Fatal(e)
		}
		// Windows PowerShell can resolve a different MUI resource for system
		// executables on localized hosts. CI uses PowerShell 7 for this reference.
		b, e := exec.Command("pwsh.exe", "-NoProfile", "-NonInteractive", "-Command", "(Get-Item -LiteralPath '"+strings.ReplaceAll(p, "'", "''")+"').VersionInfo.ProductVersion").Output()
		if e != nil {
			t.Fatal(e)
		}
		want := gamePattern.FindString(string(b))
		start := time.Now()
		got := nativeProductVersion(p)
		t.Logf("%s native read: %s", name, time.Since(start))
		if want == "" || got != want {
			t.Fatalf("%s native=%q expected=%q", name, got, want)
		}
	}
	if nativeProductVersion(filepath.Join(t.TempDir(), "missing.exe")) != "" {
		t.Fatal("missing file accepted")
	}
}
