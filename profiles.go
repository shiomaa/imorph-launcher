package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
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
func canonicalProfileDir(base string,p gameProfile,edition string)string{
	return filepath.Join(base,"Profiles",p.ID,strings.ToLower(edition))
}
func pathsInProfile(dir string)(install,state,audit string){
	return filepath.Join(dir,"iMorph"),filepath.Join(dir,"iMorphLauncher.json"),filepath.Join(dir,"iMorphUpdate.log")
}
// Treat unreadable or unusual legacy data as present: never silently replace it.
func legacyRetailPresent(base string)bool{
	install,state,audit:=pathsInProfile(base)
	for _,path:=range []string{state,audit}{if _,e:=os.Lstat(path);!os.IsNotExist(e){return true}}
	st,e:=os.Lstat(install)
	if os.IsNotExist(e){return false}
	if e!=nil||!st.IsDir()||st.Mode()&os.ModeSymlink!=0{return true}
	entries,e:=os.ReadDir(install)
	return e!=nil||len(entries)>0
}
func profilePaths(base string,p gameProfile,edition string)(install,state,audit string){
	dir:=canonicalProfileDir(base,p,edition)
	if p.ID=="retail"&&edition=="Base"{
		if st,e:=os.Lstat(dir);(e!=nil||!st.IsDir()||st.Mode()&os.ModeSymlink!=0)&&legacyRetailPresent(base){dir=base}
	}
	return pathsInProfile(dir)
}

// Check path components below the trusted data root; refuse links and unusual
// filesystem objects rather than moving them. This is a conservative migration,
// not a repair or an authorization to trust a previously unregistered archive.
func migrationDirectory(path string)error{
	st,e:=os.Lstat(path)
	if e!=nil{return e}
	if !st.IsDir()||st.Mode()&os.ModeSymlink!=0{return fmt.Errorf(diagnosticText("необычная папка: %s"),path)}
	return nil
}
func migrationFileCopy(src,dst string)error{
	st,e:=os.Lstat(src)
	if e!=nil{return e}
	if !st.Mode().IsRegular(){return fmt.Errorf(diagnosticText("необычный файл: %s"),src)}
	in,e:=os.Open(src);if e!=nil{return e};defer in.Close()
	out,e:=os.OpenFile(dst,os.O_CREATE|os.O_EXCL|os.O_WRONLY,0600);if e!=nil{return e}
	hash:=sha256.New()
	n,e:=io.Copy(io.MultiWriter(out,hash),in)
	if e==nil{e=out.Sync()}
	ce:=out.Close();if e==nil{e=ce};if e!=nil{return e}
	if n!=st.Size(){return fmt.Errorf(diagnosticText("размер файла изменился: %s"),src)}
	check,e:=os.Open(dst);if e!=nil{return e};defer check.Close()
	h:=sha256.New();if _,e=io.Copy(h,check);e!=nil{return e}
	if string(h.Sum(nil))!=string(hash.Sum(nil)){return fmt.Errorf(diagnosticText("ошибка проверки копии: %s"),src)}
	return nil
}
func migrationTreeCopy(src,dst string)error{
	if e:=migrationDirectory(src);e!=nil{return e}
	return filepath.WalkDir(src,func(path string,d os.DirEntry,e error)error{
		if e!=nil{return e}
		rel,e:=filepath.Rel(src,path);if e!=nil{return e}
		if rel=="."{return os.Mkdir(dst,0755)}
		target:=filepath.Join(dst,rel)
		if d.IsDir(){if e:=migrationDirectory(path);e!=nil{return e};return os.Mkdir(target,0755)}
		return migrationFileCopy(path,target)
	})
}

// Publish a fully verified staging directory before moving original data.
// Never overwrite a destination, remove nonempty user directories, modify WoW,
// or migrate unregistered/corrupt legacy files. The old data remains usable if
// staging fails; if archiving fails, both copies are retained.
func migrateRetailBase(base string,gameClosed bool)(string,error){
	p,_:=profileByID("retail")
	dest:=canonicalProfileDir(base,p,"Base")
	oldInstall,oldState,oldAudit:=pathsInProfile(base)
	if !legacyRetailPresent(base){
		if st,e:=os.Lstat(oldInstall);e==nil&&st.IsDir()&&st.Mode()&os.ModeSymlink==0{
			// Remove only a genuinely empty legacy directory.
			if e=os.Remove(oldInstall);e!=nil{return "",e}
		}
		return "",nil
	}
	if _,e:=os.Lstat(dest);!os.IsNotExist(e){
		if e!=nil{return "",e}
		return diagnosticText("Старая папка сохранена: новый профиль уже существует."),nil
	}
	if !gameClosed{return diagnosticText("Перенос старого Base отложен до запуска лаунчера при закрытом WoW."),nil}
	if e:=migrationDirectory(oldInstall);e!=nil{return "",e}
	st,e:=os.Lstat(oldState)
	if e!=nil||!st.Mode().IsRegular(){return diagnosticText("Старая установка сохранена без переноса: нет проверяемой регистрации."),nil}
	if st.Size()>4<<20{return "",fmt.Errorf("%s", diagnosticText("слишком большой файл регистрации"))}
	raw,e:=os.ReadFile(oldState);if e!=nil{return "",e}
	var m struct{Game,Morph string;Files map[string]string}
	if e=json.Unmarshal(raw,&m);e!=nil||m.Game==""||m.Morph==""{
		return diagnosticText("Старая установка сохранена без переноса: регистрация не подтверждена."),nil
	}
	if e=checkManifest(oldInstall,m.Files);e!=nil{return diagnosticText("Старая установка сохранена без переноса: файлы не прошли проверку."),nil}
	if e=migrationDirectory(base);e!=nil{return "",e}
	for _,dir:=range []string{filepath.Join(base,"Profiles"),filepath.Dir(dest),filepath.Join(base,"Backup")}{
		if e=os.Mkdir(dir,0755);e!=nil&&!os.IsExist(e){return "",e}
		if e=migrationDirectory(dir);e!=nil{return "",e}
	}
	stage,e:=os.MkdirTemp(filepath.Dir(dest),".base-migration-");if e!=nil{return "",e}
	defer os.RemoveAll(stage) // only our own staging directory, never original data
	newInstall,newState,newAudit:=pathsInProfile(stage)
	if e=migrationTreeCopy(oldInstall,newInstall);e!=nil{return "",e}
	if e=migrationFileCopy(oldState,newState);e!=nil{return "",e}
	if current,e:=os.ReadFile(newState);e!=nil||string(current)!=string(raw){return "",fmt.Errorf("%s", diagnosticText("регистрация изменилась во время переноса"))}
	auditExists:=false
	if _,e=os.Lstat(oldAudit);e==nil{
		auditExists=true
		if e=migrationFileCopy(oldAudit,newAudit);e!=nil{return "",e}
	}else if !os.IsNotExist(e){return "",e}
	if e=checkManifest(newInstall,m.Files);e!=nil{return "",e}
	if _,e=os.Lstat(dest);!os.IsNotExist(e){return "",fmt.Errorf("%s", diagnosticText("целевой профиль уже существует"))}
	// Reserve a unique recovery directory before committing the new profile.
	backup,e:=os.MkdirTemp(filepath.Join(base,"Backup"),"retail-base-legacy-");if e!=nil{return "",e}
	if e=os.Rename(stage,dest);e!=nil{_ = os.Remove(backup);return "",e}
	// The originals are not deleted. Rename into a unique backup directory.
	// If any rename fails, leave it in place and preserve the verified new copy.
	remaining:=[]string{oldInstall,oldState};if auditExists{remaining=append(remaining,oldAudit)}
	for _,src:=range remaining{
		if e=os.Rename(src,filepath.Join(backup,filepath.Base(src)));e!=nil{
			return diagnosticText("Base перенесён. Часть исходных файлов осталась на прежнем месте; копия: ")+backup,e
		}
	}
	return diagnosticText("Base перенесён. Исходные файлы сохранены: ")+backup,nil
}

type profilePreferences struct {
	Product         string
	Editions, Paths map[string]string
	DisableArtwork  bool
	ArtworkMode     string
	ArtworkIgnored  map[string]bool
	KeepOpen        *bool
}

func readProfilePreferences(path string) (profilePreferences, error) {
	b, exists, err := readOrdinaryFile(path, maxStateBytes)
	if err != nil || !exists {
		return profilePreferences{}, err
	}
	var prefs profilePreferences
	if err := json.Unmarshal(b, &prefs); err != nil {
		return profilePreferences{}, err
	}
	return prefs, nil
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
