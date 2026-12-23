//go:build windows

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const profileConfig = base + `\iMorphLauncherProfiles.json`

var activeProfile = gameProfiles[0]
var activeEdition = "Base"
var auditPath = base + `\iMorphUpdate.log`
var profileBtn, gameSelectBtn, editionBaseBtn, editionNetBtn, editionMenuBtn uintptr
var prefs struct {
	Product         string
	Editions, Paths map[string]string
}

func initProfiles() {
	if b, e := os.ReadFile(profileConfig); e == nil {
		_ = json.Unmarshal(b, &prefs)
	}
	if prefs.Editions == nil {
		prefs.Editions = map[string]string{}
	}
	if prefs.Paths == nil {
		prefs.Paths = map[string]string{}
	}
	p, ok := profileByID(prefs.Product)
	if !ok {
		p = gameProfiles[0]
	}
	ed := editionName(prefs.Editions[p.ID])
	if ed == "" {
		ed = "Base"
	}
	activateProfile(p, ed)
}
func persistPrefs() error {
	b, e := json.MarshalIndent(prefs, "", "  ")
	if e != nil {
		return e
	}
	f, e := os.CreateTemp(base, "profiles-*.tmp")
	if e != nil {
		return e
	}
	name := f.Name()
	defer os.Remove(name)
	if _, e = f.Write(b); e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		return e
	}
	return os.Rename(name, profileConfig)
}
func activateProfile(p gameProfile, ed string) {
	activeProfile, activeEdition = p, ed
	install, statePath, auditPath = profilePaths(base, p, ed)
	gamePath = detectGamePath(p, load().WowPath)
}
func detectGamePath(p gameProfile, stored string) string {
	var candidates []string
	candidates = append(candidates, prefs.Paths[p.ID], stored)
	// Existing Retail location is a useful root for sibling clients.
	var retail State
	if b, e := os.ReadFile(filepath.Join(base, "iMorphLauncher.json")); e == nil {
		_ = json.Unmarshal(b, &retail)
	}
	roots := []string{filepath.Join(os.Getenv("ProgramFiles(x86)"), "World of Warcraft"), filepath.Join(os.Getenv("ProgramFiles"), "World of Warcraft"), `C:\Program Files (x86)\World of Warcraft`, `C:\Program Files\World of Warcraft`}
	if r, ok := profileForPath(retail.WowPath); ok && r.ID == "retail" {
		roots = append([]string{filepath.Dir(filepath.Dir(retail.WowPath))}, roots...)
	}
	if r, ok := profileForPath(prefs.Paths["retail"]); ok && r.ID == "retail" {
		roots = append([]string{filepath.Dir(filepath.Dir(prefs.Paths["retail"]))}, roots...)
	}
	for _, root := range roots {
		for _, exe := range p.Exes {
			candidates = append(candidates, filepath.Join(root, p.Folder, exe))
		}
	}
	for _, path := range candidates {
		if actual, ok := profileForPath(path); ok && actual.ID == p.ID {
			if st, e := os.Stat(path); e == nil && st.Mode().IsRegular() {
				return path
			}
		}
	}
	// Return the standard location for a clear diagnostic; never pick a different product.
	return filepath.Join(`C:\Program Files (x86)\World of Warcraft`, p.Folder, p.Exes[0])
}
func changeProfile(p gameProfile, ed string) {
	if downloading || (p.ID == activeProfile.ID && ed == activeEdition) {
		return
	}
	prefs.Product = p.ID
	prefs.Editions[p.ID] = ed
	if e := persistPrefs(); e != nil {
		message("Не удалось сохранить выбор: "+e.Error(), 0x10)
		return
	}
	activateProfile(p, ed)
	updateProfileUI()
	keepLabel()
	refresh()
}
func updateProfileUI() {
	if profileBtn != 0 {
		setButton(profileBtn, activeProfile.Short+" · "+activeEdition)
	}
	if gameSelectBtn != 0 {
		setButton(gameSelectBtn, "Игра: "+activeProfile.Label)
	}
	for _, x := range []struct {
		h  uintptr
		ed string
	}{{editionBaseBtn, "Base"}, {editionNetBtn, "Net"}, {editionMenuBtn, "Menu"}} {
		if x.h != 0 {
			label := x.ed
			if x.ed == activeEdition {
				label = "✓ " + label
			}
			setButton(x.h, label)
		}
	}
	if hwnd != 0 {
		textSet(hwnd, "iMorph Launcher | "+activeProfile.Short+" · Beta 0.12")
	}
}
func gameMenu() {
	if downloading || launcherBusy {
		return
	}
	pickerFromSettings = settingsOpen
	settingsOpen = false
	detailsOpen = false
	linkOpen = false
	gamePickerOpen = true
	for i, p := range gameProfiles {
		label := p.Label
		if p.ID == activeProfile.ID {
			label = "✓ " + label
		}
		if st, e := os.Stat(detectGamePath(p, "")); e != nil || !st.Mode().IsRegular() {
			label += " — не установлен"
		} else {
			label += " — найден"
		}
		setButton(gameChoiceButtons[i], label)
	}
	applyPanels()
}
func pickGame(i int) {
	if !gamePickerOpen || i < 0 || i >= len(gameProfiles) {
		return
	}
	p := gameProfiles[i]
	ed := editionName(prefs.Editions[p.ID])
	if ed == "" {
		ed = "Base"
	}
	gamePickerOpen = false
	settingsOpen = pickerFromSettings
	applyPanels()
	changeProfile(p, ed)
}
func selectedChoice(h uintptr) bool {
	if h == editionBaseBtn {
		return activeEdition == "Base"
	}
	if h == editionNetBtn {
		return activeEdition == "Net"
	}
	if h == editionMenuBtn {
		return activeEdition == "Menu"
	}
	for i, b := range gameChoiceButtons {
		if h == b {
			return gameProfiles[i].ID == activeProfile.ID
		}
	}
	return false
}
func chooseEdition(ed string) { changeProfile(activeProfile, ed) }

// The external runner does not accept a verified target path. Refuse ambiguous launches.
// Only OS-reported executable paths are read; no game process is modified here.
func singleGameRunning() error {
	script := `$ErrorActionPreference='Stop'; try { $p=@(Get-Process | Where-Object {$_.ProcessName -ieq 'Wow' -or $_.ProcessName -ieq 'WowClassic'}); foreach($w in $p){if([string]::IsNullOrWhiteSpace($w.Path)){throw 'unknown'}; $w.Path}; } catch { 'UNKNOWN' }`
	b, e := cmdHidden("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script).Output()
	if e != nil {
		return errors.New("Не удалось определить запущенный клиент WoW")
	}
	var paths []string
	for _, s := range strings.Split(string(b), "\n") {
		if s = strings.TrimSpace(s); s != "" {
			paths = append(paths, s)
		}
	}
	if len(paths) != 1 || !strings.EqualFold(filepath.Clean(paths[0]), filepath.Clean(gamePath)) {
		return fmt.Errorf("Открой только выбранный клиент (%s). Не удалось подтвердить единственный подходящий запущенный WoW.", activeProfile.Short)
	}
	return nil
}
