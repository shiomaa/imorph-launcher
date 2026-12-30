package main

import (
	"fmt"
	"path/filepath"
	"strings"
)

type uiLanguage string

const (
	russian          uiLanguage = "ru"
	english          uiLanguage = "en"
	languageFileName            = "iMorphLauncherLanguage.txt"
)

// Each process chooses its UI language before creating windows. Setup may
// change its selection on the welcome page; launcher changes apply on restart.
var appLanguage = russian

func setupDefaultLanguage(windowsLanguage uint16, existing bool) uiLanguage {
	if existing || windowsLanguage&0x03ff == 0x19 {
		return russian
	}
	return english
}

func readLanguage(root string, fallback uiLanguage) (uiLanguage, error) {
	path := filepath.Join(root, languageFileName)
	data, found, err := readOrdinaryFile(path, 32)
	if err != nil || !found {
		return fallback, err
	}
	switch lang := uiLanguage(strings.TrimSpace(string(data))); lang {
	case russian, english:
		return lang, nil
	default:
		return fallback, fmt.Errorf("invalid language preference: %s", path)
	}
}

func saveLanguage(root string, lang uiLanguage) error {
	if lang != russian && lang != english {
		return fmt.Errorf("unsupported language: %q", lang)
	}
	return atomicDataFile(filepath.Join(root, languageFileName), []byte(string(lang)+"\n"))
}

func localized(ru, en string) string {
	if appLanguage == english {
		return en
	}
	return ru
}
