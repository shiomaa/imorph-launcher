package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

func TestLanguagePreference(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, languageFileName)
	if got, err := readLanguage(root, russian); err != nil || got != russian {
		t.Fatalf("legacy installation default = %q, %v", got, err)
	}
	if got := setupDefaultLanguage(0x0419, false); got != russian {
		t.Fatalf("Russian Windows default = %q", got)
	}
	if got := setupDefaultLanguage(0x0407, false); got != english {
		t.Fatalf("unsupported Windows language default = %q", got)
	}
	if got := setupDefaultLanguage(0x0409, true); got != russian {
		t.Fatalf("existing installation default = %q", got)
	}
	for _, selection := range []uiLanguage{english, russian} {
		if err := saveLanguage(root, selection); err != nil {
			t.Fatal(err)
		}
		if got, err := readLanguage(root, english); err != nil || got != selection {
			t.Fatalf("stored language = %q, %v; want %q", got, err, selection)
		}
	}
	if err := os.WriteFile(path, []byte("unknown\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if got, err := readLanguage(root, russian); err == nil || got != russian {
		t.Fatalf("invalid language = %q, %v", got, err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "unknown\n" {
		t.Fatalf("invalid preference changed: %q, %v", data, err)
	}
}

func TestEnglishPresentationPreservesActions(t *testing.T) {
	previous := appLanguage
	t.Cleanup(func() { appLanguage = previous })
	appLanguage = english
	view := viewFor("1.2.3.4", "1.2.3.4", "5.6.7.8", true, true, true, false, false)
	if view.Action != "launch" || launcherText(view.Button) != "Launch iMorph" {
		t.Fatalf("unexpected launch action or label: %+v", view)
	}
	const input = "Диагностика\r\nC:\\Games\\World of Warcraft\r\nВерсия игры"
	const want = "Diagnostics\r\nC:\\Games\\World of Warcraft\r\nGame version"
	if got := launcherLines(input); got != want {
		t.Fatalf("translated diagnostics = %q, want %q", got, want)
	}
	appLanguage = russian
	if got := launcherLines(input); got != input {
		t.Fatalf("Russian text changed: %q", got)
	}
}

func TestEnglishErrorPreservesIdentity(t *testing.T) {
	previous := appLanguage
	t.Cleanup(func() { appLanguage = previous })
	appLanguage = english
	if got := errMegaRedirect.Error(); got != "Unsafe MEGA redirect" {
		t.Errorf("MEGA redirect: %q", got)
	}
	if !errors.Is(fmt.Errorf("redirect: %w", errMegaRedirect), errMegaRedirect) {
		t.Fatal("translation changed redirect identity")
	}
	if err := processGuardResult("", errors.New("fixture")); !strings.Contains(err.Error(), "Close WoW") {
		t.Fatalf("process guard error = %v", err)
	}
	if err := checkManifest(t.TempDir(), nil); err == nil || err.Error() != "file registration is incomplete" {
		t.Fatalf("manifest error = %v", err)
	}
}

func TestTranslationFormatArguments(t *testing.T) {
	verbs := regexp.MustCompile(`%[%vwsdf]`)
	for _, catalog := range []map[string]string{diagnosticEnglish, launcherEnglish} {
		for source, translation := range catalog {
			if !reflect.DeepEqual(verbs.FindAllString(source, -1), verbs.FindAllString(translation, -1)) {
				t.Errorf("format arguments differ for %q and %q", source, translation)
			}
		}
	}
}
