package main

import (
	"path/filepath"
	"regexp"
	"strings"
)

// Labels on the download page are exact: Classic is MoP, not Classic Era.
type gameProfile struct {
	ID, Site, Label, Short, Folder string
	Exes                           []string
}

var gameProfiles = []gameProfile{
	{"retail", "Retail", "Retail / Midnight", "Retail", "_retail_", []string{"Wow.exe"}},
	{"forever", "Forever", "WoW Forever", "Forever", "_forever_", []string{"Wow.exe", "WowClassic.exe"}},
	{"mop", "Classic", "Mists of Pandaria Classic", "MoP Classic", "_classic_", []string{"WowClassic.exe"}},
	{"anniversary", "Anniversary", "Burning Crusade Anniversary", "TBC Anniversary", "_anniversary_", []string{"WowClassic.exe"}},
	{"era", "Classic Era", "World of Warcraft Classic (Era)", "Classic Era", "_classic_era_", []string{"WowClassic.exe"}},
	{"titan", "Classic Titan", "Classic Titan Reforged", "Classic Titan", "_classic_titan_", []string{"WowClassic.exe"}},
}

func profileByID(id string) (gameProfile, bool) {
	for _, p := range gameProfiles {
		if p.ID == id {
			return p, true
		}
	}
	return gameProfile{}, false
}
func profileForPath(path string) (gameProfile, bool) {
	if !filepath.IsAbs(path) {
		return gameProfile{}, false
	}
	for _, p := range gameProfiles {
		if strings.EqualFold(filepath.Base(filepath.Dir(path)), p.Folder) {
			for _, e := range p.Exes {
				if strings.EqualFold(filepath.Base(path), e) {
					return p, true
				}
			}
		}
	}
	return gameProfile{}, false
}
func editionName(s string) string {
	switch strings.ToLower(s) {
	case "", "base":
		return "Base"
	case "net":
		return "Net"
	case "menu":
		return "Menu"
	}
	return ""
}

// Original names observed in release posts: Base has no suffix; Net and Menu use parentheses.
var archivePattern = regexp.MustCompile(`(?i)^iMorph-([0-9]+\.[0-9]+\.[0-9]+)\s*(?:\((net|menu)\)\s*)?\[([0-9]+\.[0-9]+\.[0-9]+\.[0-9]+)\]\.zip$`)

type archiveInfo struct{ Morph, Game, Edition string }

func archiveDetails(name string) (archiveInfo, bool) {
	m := archivePattern.FindStringSubmatch(name)
	if m == nil {
		return archiveInfo{}, false
	}
	return archiveInfo{m[1], m[3], editionName(m[2])}, true
}
func profilePaths(base string, p gameProfile, edition string) (install, state, audit string) {
	dir := base
	if p.ID != "retail" || edition != "Base" {
		dir = filepath.Join(base, "Profiles", p.ID, strings.ToLower(edition))
	}
	return filepath.Join(dir, "iMorph"), filepath.Join(dir, "iMorphLauncher.json"), filepath.Join(dir, "iMorphUpdate.log")
}

type editionInfo struct { Name, Description, Usage string }
var editionInfos=[]editionInfo{
	{"Base","Стандартная версия: команды и макросы для морфов.","Для обычного изменения внешности своего персонажа."},
	{"Net","Сетевой вариант iMorph с обменом морфами.","Для совместного использования Net; функции зависят от сборки."},
	{"Menu","Вариант с графическим меню морфов.","Для выбора внешности через интерфейс вместо ввода команд."},
}
