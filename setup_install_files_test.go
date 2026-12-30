package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSetupEnglishPresentation(t *testing.T) {
	previous := appLanguage
	t.Cleanup(func() { appLanguage = previous })
	appLanguage = english
	if got := setupText("Установить"); got != "Install" {
		t.Fatalf("install button = %q", got)
	}
	cause := errors.New("injected restart failure")
	replacement := &launcherReplacement{target: filepath.Join(t.TempDir(), "missing.exe"), backup: "previous.exe"}
	err := replacement.failed(cause, true)
	if !errors.Is(err, cause) || !strings.Contains(err.Error(), "Recovery failed:") ||
		!strings.Contains(err.Error(), "Backup path: previous.exe") {
		t.Fatalf("unexpected English recovery error: %v", err)
	}
}

func TestLauncherReplacement(t *testing.T) {
	old := []byte("previous launcher")
	next := []byte("new launcher")
	startErr := errors.New("injected restart failure")
	tests := []struct {
		name        string
		fresh       bool
		corrupt     bool
		failRename  bool
		failStart   bool
		changeFile  bool
		badBackup   bool
		newIdentity bool
		wantTarget  string
		wantMessage string
	}{
		{name: "success", wantTarget: string(next)},
		{name: "replace fails", failRename: true, wantTarget: string(old), wantMessage: "не удалось заменить"},
		{name: "verification fails", corrupt: true, wantTarget: string(old), wantMessage: "предыдущая версия восстановлена"},
		{name: "fresh verification fails", fresh: true, corrupt: true, wantMessage: "проверка установленного лаунчера"},
		{name: "restart fails", failStart: true, wantTarget: string(old), wantMessage: "предыдущая версия восстановлена"},
		{name: "restart fails after rename changes file identity", newIdentity: true, failStart: true, wantTarget: string(old), wantMessage: "предыдущая версия восстановлена"},
		{name: "changed target", failStart: true, changeFile: true, wantTarget: "unrelated replacement", wantMessage: "восстановление не удалось"},
		{name: "changed backup", failStart: true, badBackup: true, wantTarget: string(next), wantMessage: "резервная копия изменилась"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			target := filepath.Join(dir, "installed.exe")
			backup := filepath.Join(dir, "previous.exe")
			write := func(path string, data []byte) {
				t.Helper()
				if err := os.WriteFile(path, data, 0600); err != nil {
					t.Fatal(err)
				}
			}
			if !tt.fresh {
				write(target, old)
			}
			replacing := true
			rename := func(from, to string) error {
				firstReplacement := to == target && replacing
				if firstReplacement {
					replacing = false
				}
				if firstReplacement && tt.failRename {
					return errors.New("injected rename failure")
				}
				if firstReplacement && tt.newIdentity {
					recreated := filepath.Join(dir, "recreated.exe")
					write(recreated, next)
					if err := os.Rename(recreated, to); err != nil {
						return err
					}
					return os.Remove(from)
				}
				if err := os.Rename(from, to); err != nil {
					return err
				}
				if firstReplacement && tt.corrupt {
					write(target, []byte("corrupted launcher"))
				}
				return nil
			}
			replacement, err := replaceLauncher(target, backup, next, rename)
			if tt.failStart {
				if err != nil {
					t.Fatal(err)
				}
				if tt.changeFile {
					unrelated := filepath.Join(dir, "unrelated.exe")
					write(unrelated, []byte("unrelated replacement"))
					if err := os.Rename(unrelated, target); err != nil {
						t.Fatal(err)
					}
				}
				if tt.badBackup {
					write(backup, []byte("changed backup"))
				}
				err = replacement.failed(startErr, true)
				if !errors.Is(err, startErr) {
					t.Fatalf("lost restart error: %v", err)
				}
			}
			if tt.wantMessage == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(strings.ToLower(err.Error()), tt.wantMessage) {
				t.Fatalf("error = %v, want %q", err, tt.wantMessage)
			}
			actual, err := os.ReadFile(target)
			if tt.wantTarget == "" {
				if !os.IsNotExist(err) {
					t.Fatalf("expected no installation, got %q (%v)", actual, err)
				}
			} else if err != nil || string(actual) != tt.wantTarget {
				t.Fatalf("target = %q (%v), want %q", actual, err, tt.wantTarget)
			}
			if !tt.fresh {
				wantBackup := string(old)
				if tt.badBackup {
					wantBackup = "changed backup"
				}
				actual, err := os.ReadFile(backup)
				if err != nil || string(actual) != wantBackup {
					t.Fatalf("backup = %q (%v), want %q", actual, err, wantBackup)
				}
			}
			if files, err := filepath.Glob(filepath.Join(dir, ".launcher-*.tmp")); err != nil || len(files) > 0 {
				t.Fatalf("staging files left behind: %v (%v)", files, err)
			}
			for _, destination := range []string{target, backup} {
				if _, err := os.Lstat(filepath.Join(launcherStageDir(destination), launcherStageFile)); !os.IsNotExist(err) {
					t.Fatalf("staged payload still present for %s: %v", destination, err)
				}
			}
		})
	}
}

func TestLauncherReplacementRecoversInterruptedStaging(t *testing.T) {
	for _, retry := range []string{"replace", "already installed"} {
		t.Run(retry, func(t *testing.T) {
			dir := t.TempDir()
			target := filepath.Join(dir, "installed.exe")
			backup := filepath.Join(dir, "previous.exe")
			old := []byte("previous launcher")
			next := []byte("new launcher")
			installed := old
			if retry == "already installed" {
				installed = next
			}
			unrelated := filepath.Join(dir, ".launcher-123.tmp")
			for path, content := range map[string][]byte{target: installed, backup: old, unrelated: []byte("unrelated file")} {
				if err := os.WriteFile(path, content, 0600); err != nil {
					t.Fatal(err)
				}
			}
			for _, destination := range []string{target, backup} {
				if _, _, err := stageLauncherFile(destination, []byte("partial write")); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := replaceLauncher(target, backup, next, os.Rename); err != nil {
				t.Fatal(err)
			}
			for _, destination := range []string{target, backup} {
				if _, err := os.Lstat(filepath.Join(launcherStageDir(destination), launcherStageFile)); !os.IsNotExist(err) {
					t.Fatalf("interrupted payload still present for %s: %v", destination, err)
				}
			}
			for path, want := range map[string]string{target: string(next), backup: string(old), unrelated: "unrelated file"} {
				got, err := os.ReadFile(path)
				if err != nil || string(got) != want {
					t.Fatalf("%s = %q (%v), want %q", path, got, err, want)
				}
			}
		})
	}
}

func TestLauncherReplacementPreservesUnmarkedStaging(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "installed.exe")
	backup := filepath.Join(dir, "previous.exe")
	stage := launcherStageDir(target)
	if err := os.Mkdir(stage, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(stage, launcherStageFile)
	if err := os.WriteFile(path, []byte("keep this file"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := replaceLauncher(target, backup, []byte("new launcher"), os.Rename); err == nil {
		t.Fatal("setup accepted a non-empty unmarked staging folder")
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != "keep this file" {
		t.Fatalf("unmarked file changed: %q (%v)", got, err)
	}
}
