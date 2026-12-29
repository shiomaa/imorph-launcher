//go:build windows

package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestInstallationLease(t *testing.T) {
	name := fmt.Sprintf("Global\\iMorphLauncherLeaseTest-%d-%d", os.Getpid(), time.Now().UnixNano())
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	release, err := acquireInstallationLease(name)
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	if other, e := acquireInstallationLease(name); !errors.Is(e, errInstallationBusy) {
		if other != nil { other() }
		t.Fatalf("same-process duplicate: %v", e)
	}

	runProbe := func(mode string) {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, exe, "-test.run=^TestInstallationLeaseChild$")
		cmd.Env = append(os.Environ(), "IMORPH_TEST_LEASE="+name, "IMORPH_TEST_LEASE_MODE="+mode)
		if out, e := cmd.CombinedOutput(); e != nil {
			t.Fatalf("child %s: %v\n%s", mode, e, out)
		}
	}
	runProbe("busy")
	release()
	release() // idempotent
	runProbe("free")

	// Simulate a process crash: the child owns the lease until killed.
	marker := filepath.Join(t.TempDir(), "ready")
	cmd := exec.Command(exe, "-test.run=^TestInstallationLeaseChild$")
	cmd.Env = append(os.Environ(), "IMORPH_TEST_LEASE="+name, "IMORPH_TEST_LEASE_MODE=hold", "IMORPH_TEST_LEASE_READY="+marker)
	if e := cmd.Start(); e != nil {
		t.Fatal(e)
	}
	waited := false
	defer func() {
		if !waited { _ = cmd.Process.Kill(); _ = cmd.Wait() }
	}()
	deadline := time.Now().Add(15*time.Second)
	for {
		if _, e := os.Stat(marker); e == nil { break }
		if time.Now().After(deadline) { t.Fatal("child did not acquire lease") }
		time.Sleep(25*time.Millisecond)
	}
	if other, e := acquireInstallationLease(name); !errors.Is(e, errInstallationBusy) {
		if other != nil { other() }
		t.Fatalf("child-held lease: %v", e)
	}
	if e := cmd.Process.Kill(); e != nil { t.Fatal(e) }
	_ = cmd.Wait()
	waited = true
	final, e := acquireInstallationLease(name)
	if e != nil { t.Fatalf("lease remains after forced process exit: %v", e) }
	final()
}

func TestInstallationLeaseChild(t *testing.T) {
	name := os.Getenv("IMORPH_TEST_LEASE")
	if name == "" { t.Skip("helper process only") }
	release, e := acquireInstallationLease(name)
	switch os.Getenv("IMORPH_TEST_LEASE_MODE") {
	case "busy":
		if release != nil { release() }
		if !errors.Is(e, errInstallationBusy) { t.Fatalf("expected busy: %v", e) }
	case "free", "hold":
		if e != nil { t.Fatal(e) }
		defer release()
		if os.Getenv("IMORPH_TEST_LEASE_MODE") == "hold" {
			if e := os.WriteFile(os.Getenv("IMORPH_TEST_LEASE_READY"), []byte("ready"), 0600); e != nil { t.Fatal(e) }
			time.Sleep(45*time.Second)
			t.Fatal("parent did not terminate child")
		}
	default:
		if release != nil { release() }
		t.Fatal("unknown child mode")
	}
}
