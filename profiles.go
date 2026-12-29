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
	{"Base","Изменение внешности персонажа, экипировки и маунтов.","Главное: управление через команды и макросы."},
	{"Net","Стандартные морфы и дополнительные сетевые функции.","Главное: совместные морфы и импорт образов (если доступны)."},
	{"Menu","Сетевой аддон и графическое меню управления внешностью.","Главное: выбор образов без ручного ввода всех ID."},
}

func expandedEditions(product, selected string) []string {
	if _,ok:=profileByID(product);!ok{return nil}
	switch selected{
	case "Base":return []string{"Net","Menu"}
	case "Net":return []string{"Menu"}
	}
	return nil
}
func lowerEditions(product, selected string) []string {
	if _,ok:=profileByID(product);!ok{return nil}
	switch selected{
	case "Net":return []string{"Base"}
	case "Menu":return []string{"Net","Base"}
	}
	return nil
}

func reuseReleaseAllowed(game, registeredGame, morph string, releases []Release) bool {
	return game!=""&&game==registeredGame&&morph!=""&&published(releases,game,morph)&&releaseAllowed(releases,game,morph,"website")
}

func hasExpandedAddon(files map[string]string)bool{
	specs,e:=addonSpecs(files)
	return e==nil&&len(specs)==1&&strings.EqualFold(specs[0].name,"iMorphNet")
}

// Reuse is restricted to the same game profile, recognized expansion direction,
// and a current published release with an explicit link for both variants.
// The caller must independently verify every installed file against its manifest.
func reuseEditionAllowed(product,selected,candidate,game,registeredGame,morph string, selectedReleases,candidateReleases []Release, files map[string]string)bool{
	eligible:=false
	for _,ed:=range expandedEditions(product,selected){if ed==candidate{eligible=true;break}}
	if !eligible||!hasExpandedAddon(files){return false}
	if !reuseReleaseAllowed(game,registeredGame,morph,selectedReleases)||!reuseReleaseAllowed(game,registeredGame,morph,candidateReleases){return false}
	linked:=func(rr []Release)bool{
		for _,r:=range rr{if !r.Outdated&&r.Game==game&&r.Morph==morph&&r.BaseURL!=""{if _,_,e:=parseMegaLink(r.BaseURL);e==nil{return true}}}
		return false
	}
	return linked(selectedReleases)&&linked(candidateReleases)
}

// Keep a ready exact edition. If its addon needs work, reuse an expanded
// edition only when its own verified addon already matches the game.
// Without a usable exact edition, prefer a ready expanded edition over
// the first candidate that still needs addon preparation.
func preferExpandedEdition(exactAllowed,exactNeedsAddon,hasFallback,candidateReady,candidateError bool)bool{
	if candidateError{return false}
	if exactAllowed{return exactNeedsAddon&&candidateReady}
	return candidateReady||!hasFallback
}
