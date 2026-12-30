//go:build windows

package main

import (
	"archive/zip"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestZipInspectionUsesSnapshotAndHonorsCancellation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "iMorph-1.0.0 (Net) [1.2.3.4].zip")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	archive := zip.NewWriter(file)
	for _, name := range []string{"iMorph.dll", "RuniMorph.exe"} {
		entry, err := archive.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write([]byte("synthetic " + name)); err != nil {
			t.Fatal(err)
		}
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	pkg, err := packageOpen(context.Background(), path, "Net")
	if err != nil {
		t.Fatal(err)
	}
	defer pkg.Close()
	if pkg.Game != "1.2.3.4" || len(pkg.Files) != 2 || pkg.DLL == "" || pkg.EXE == "" {
		t.Fatalf("unexpected inspected package: %+v", pkg)
	}
	if pkg, err := packageOpen(context.Background(), path, "Base"); err == nil {
		pkg.Close()
		t.Fatal("accepted a different edition")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := packageOpen(ctx, path, "Net"); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled inspection = %v", err)
	}
	if _, err := zipHash(ctx, pkg.Z.File[0]); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled ZIP hash = %v", err)
	}
}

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
