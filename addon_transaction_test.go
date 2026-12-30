package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestAddonRecoveryCrashStates(t *testing.T) {
	for _, step := range []string{"intent", "parked", "installed", "undo-quarantined", "undo-restored", "fresh-installed", "inactive-and-new", "modified"} {
		t.Run(step, func(t *testing.T) {
			_, wow, manifest := addonFixture(t, "iMorph")
			root, err := retailAddonRoot(wow)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(root, 0755); err != nil {
				t.Fatal(err)
			}
			unrelated := filepath.Join(root, "KeepMe", "KeepMe.toc")
			writeAddonTestFile(t, unrelated, "unrelated")
			child := exec.Command(os.Args[0], "-test.run=^TestAddonRecoveryCrashChild$")
			child.Env = append(os.Environ(), "IMORPH_TEST_ADDONS="+root, "IMORPH_TEST_ADDON_STEP="+step)
			out, err := child.CombinedOutput()
			var exited *exec.ExitError
			if !errors.As(err, &exited) || exited.ExitCode() != 85 {
				t.Fatalf("expected interrupted fixture, got %v\n%s", err, out)
			}
			status, work, err := addonStatus(wow, manifest)
			if err != nil || !work || status != addonRecoveryStatus {
				t.Fatalf("pending status = %q, %t, %v", status, work, err)
			}
			found, err := recoverAddons(root)
			dest := filepath.Join(root, "iMorph")
			if step == "modified" {
				if !found || err == nil {
					t.Fatalf("modified install should block recovery, got %t, %v", found, err)
				}
				assertAddonTestFile(t, filepath.Join(dest, "user.lua"), "keep this edit")
				assertAddonTestFile(t, filepath.Join(filepath.Dir(root), addonBackupDir, "iMorph-crash", "iMorph.toc"), "previous")
				if _, err := os.Stat(addonJournalPath(root)); err != nil {
					t.Fatal("journal was lost:", err)
				}
				// The separate inactive addon also stays parked until the
				// ambiguous installation can be reviewed and retried.
				assertAddonTestFile(t, filepath.Join(filepath.Dir(root), addonBackupDir, "iMorphNet-inactive-crash", "iMorphNet", "iMorphNet.toc"), "inactive previous")
			} else {
				if !found || err != nil {
					t.Fatalf("recovery = %t, %v", found, err)
				}
				if step == "fresh-installed" || step == "inactive-and-new" {
					if _, err := os.Lstat(dest); !os.IsNotExist(err) {
						t.Fatalf("fresh addon remained active: %v", err)
					}
				} else {
					assertAddonTestFile(t, filepath.Join(dest, "iMorph.toc"), "previous")
				}
				if step == "inactive-and-new" {
					assertAddonTestFile(t, filepath.Join(root, "iMorphNet", "iMorphNet.toc"), "inactive previous")
				}
				if found, err := recoverAddons(root); found || err != nil {
					t.Fatalf("recovery was not idempotent: %t, %v", found, err)
				}
			}
			assertAddonTestFile(t, unrelated, "unrelated")
		})
	}
}

func TestAddonRecoveryCrashChild(t *testing.T) {
	root, step := os.Getenv("IMORPH_TEST_ADDONS"), os.Getenv("IMORPH_TEST_ADDON_STEP")
	if root == "" || step == "" {
		t.Skip("fixture subprocess only")
	}
	rename := func(from, to string) {
		t.Helper()
		if err := os.Rename(from, to); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(filepath.Dir(root), addonBackupDir), 0755); err != nil {
		t.Fatal(err)
	}
	var tx addonTransaction
	if step == "inactive-and-new" || step == "modified" {
		dest := filepath.Join(root, "iMorphNet")
		backup := addonBackupDir + "/iMorphNet-inactive-crash/iMorphNet"
		writeAddonTestFile(t, filepath.Join(dest, "iMorphNet.toc"), "inactive previous")
		if err := os.MkdirAll(filepath.Dir(filepath.Join(filepath.Dir(root), filepath.FromSlash(backup))), 0755); err != nil {
			t.Fatal(err)
		}
		if err := tx.record(root, addonChange{Name: "iMorphNet", Backup: backup}); err != nil {
			t.Fatal(err)
		}
		rename(dest, filepath.Join(filepath.Dir(root), filepath.FromSlash(backup)))
	}
	dest := filepath.Join(root, "iMorph")
	stage := filepath.Join(filepath.Dir(root), addonStagePrefix+"crash")
	writeAddonTestFile(t, filepath.Join(stage, "iMorph.toc"), "new")
	change := addonChange{
		Name: "iMorph", Stage: filepath.Base(stage),
		Files: map[string]string{"iMorph.toc": fmt.Sprintf("%x", sha256.Sum256([]byte("new")))},
	}
	if step != "fresh-installed" && step != "inactive-and-new" {
		change.Backup = addonBackupDir + "/iMorph-crash"
		writeAddonTestFile(t, filepath.Join(dest, "iMorph.toc"), "previous")
	}
	if err := tx.record(root, change); err != nil {
		t.Fatal(err)
	}
	if step == "intent" {
		os.Exit(85)
	}
	backup := filepath.Join(filepath.Dir(root), filepath.FromSlash(change.Backup))
	if change.Backup != "" {
		rename(dest, backup)
	}
	if step == "parked" {
		os.Exit(85)
	}
	rename(stage, dest)
	switch step {
	case "modified":
		writeAddonTestFile(t, filepath.Join(dest, "user.lua"), "keep this edit")
	case "undo-quarantined", "undo-restored":
		rename(dest, stage)
		if step == "undo-restored" {
			rename(backup, dest)
		}
	}
	os.Exit(85)
}

func TestAddonRecoveryRejectsInvalidJournal(t *testing.T) {
	_, wow, _ := addonFixture(t, "iMorph")
	root, err := retailAddonRoot(wow)
	if err != nil {
		t.Fatal(err)
	}
	previous := filepath.Join(root, "iMorph", "iMorph.toc")
	writeAddonTestFile(t, previous, "previous")
	journal := addonJournalPath(root)
	for _, backup := range []string{"../iMorph", addonBackupDir + "/iMorph-other"} {
		tx := addonTransaction{Schema: 1, Changes: []addonChange{{
			Name: "iMorph", Stage: addonStagePrefix + "crash", Backup: backup,
			Files: map[string]string{"iMorph.toc": strings.Repeat("a", 64)},
		}}}
		data, err := json.Marshal(tx)
		if err != nil {
			t.Fatal(err)
		}
		writeAddonTestFile(t, journal, string(data))
		if found, err := recoverAddons(root); !found || err == nil {
			t.Fatalf("accepted unsafe journal: %t, %v", found, err)
		}
		assertAddonTestFile(t, journal, string(data))
		assertAddonTestFile(t, previous, "previous")
	}
}

func writeAddonTestFile(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
}

func assertAddonTestFile(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil || string(got) != want {
		t.Fatalf("%s = %q (%v), want %q", path, got, err, want)
	}
}
