package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fixture(t *testing.T) (string, map[string]string) {
	t.Helper()
	d := t.TempDir()
	m := map[string]string{}
	for n, v := range map[string]string{"iMorph.dll": "dll", "RuniMorph.exe": "exe", "iMorph/iMorph.toc": "addon"} {
		p := filepath.Join(d, filepath.FromSlash(n))
		if e := os.MkdirAll(filepath.Dir(p), 0755); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(p, []byte(v), 0600); e != nil {
			t.Fatal(e)
		}
		m[n] = fmt.Sprintf("%x", sha256.Sum256([]byte(v)))
	}
	return d, m
}
func TestManifest(t *testing.T) {
	d, m := fixture(t)
	if e := checkManifest(d, m); e != nil {
		t.Fatal(e)
	}
	os.WriteFile(filepath.Join(d, "iMorph", "iMorph.toc"), []byte("changed"), 0600)
	if e := checkManifest(d, m); e == nil || !strings.Contains(e.Error(), "iMorph/iMorph.toc") {
		t.Fatal(e)
	}
}
func TestMissing(t *testing.T) {
	d, m := fixture(t)
	os.Remove(filepath.Join(d, "iMorph.dll"))
	if e := checkManifest(d, m); e == nil {
		t.Fatal("missing accepted")
	}
}
func TestUnsafe(t *testing.T) {
	for _, n := range []string{"../x", "a/../x", "a\\b", "C:/x", "/x", "a/NUL.txt", "a/x.", "a/x ", "a/\n"} {
		if safeRel(n) {
			t.Fatal(n)
		}
	}
}
func TestLegacy(t *testing.T) {
	d, _ := fixture(t)
	if checkManifest(d, nil) == nil {
		t.Fatal("legacy accepted")
	}
}
func TestRestoreCopy(t *testing.T) {
	d, m := fixture(t)
	dest := t.TempDir()
	if e := copyManifest(d, dest, m); e != nil {
		t.Fatal(e)
	}
	if e := checkManifest(dest, m); e != nil {
		t.Fatal(e)
	}
}
func TestCaseDuplicate(t *testing.T) {
	d, m := fixture(t)
	m["IMORPH.DLL"] = m["iMorph.dll"]
	if checkManifest(d, m) == nil {
		t.Fatal("duplicate accepted")
	}
}
func TestReleaseSuperseded(t *testing.T) {
	r := []Release{{Game: "1", Morph: "1.5.388"}, {Game: "1", Morph: "1.5.389"}}
	if releaseAllowed(r, "1", "1.5.388", "discord-manual") {
		t.Fatal("older allowed")
	}
	if !releaseAllowed(r, "1", "1.5.389", "website") {
		t.Fatal("newer rejected")
	}
}
func TestExplicitOutdated(t *testing.T) {
	r := []Release{{Game: "1", Morph: "1.5.388", Outdated: true}}
	if releaseAllowed(r, "1", "1.5.388", "discord-manual") {
		t.Fatal("outdated allowed")
	}
	if !releaseAllowed(nil, "1", "1.5.388", "discord-manual") {
		t.Fatal("manual fallback rejected")
	}
}
