//go:build windows

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

const profileConfig = base + `\iMorphLauncherProfiles.json`

var activeProfile = gameProfiles[0]
var activeEdition = "Base"
var auditPath = base + `\Profiles\retail\base\iMorphUpdate.log`
var profileMigrationNote string
var profileBtn, gameSelectBtn, editionBaseBtn, editionNetBtn, editionMenuBtn uintptr
var prefs profilePreferences
var prefsReadErr error

func initProfiles() {
	closed:=true
	if legacyRetailPresent(base){paths,ok:=runningGamePaths();closed=ok&&len(paths)==0}
	note,e:=migrateRetailBase(base,closed)
	profileMigrationNote=note
	if e!=nil{profileMigrationNote=strings.TrimSpace(note+launcherText(" Перенос: ")+e.Error())}
	prefs, prefsReadErr = readProfilePreferences(profileConfig)
	if prefsReadErr != nil {
		profileMigrationNote = strings.TrimSpace(profileMigrationNote + launcherText(" Не удалось прочитать настройки: ") + prefsReadErr.Error())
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
	initArtworkPreferences()
	if prefs.KeepOpen==nil{v:=load().KeepOpen;prefs.KeepOpen=&v}
}
func persistPrefs() error {
	if prefsReadErr != nil {
		return fmt.Errorf(launcherText("Исходный файл настроек сохранён (%s): %w"), profileConfig, prefsReadErr)
	}
	b, err := json.MarshalIndent(prefs, "", "  ")
	if err != nil {
		return err
	}
	if len(b) > maxStateBytes {
		return fmt.Errorf("%s", launcherText("Файл настроек слишком большой"))
	}
	return atomicDataFile(profileConfig, b)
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
	retailProfile,_:=profileByID("retail")
	_,retailState,_:=profilePaths(base,retailProfile,"Base")
	retail := loadAt(retailState)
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
	previousProduct := prefs.Product
	previousEdition, hadEdition := prefs.Editions[p.ID]
	prefs.Product, prefs.Editions[p.ID] = p.ID, ed
	if e := persistPrefs(); e != nil {
		prefs.Product = previousProduct
		if hadEdition {
			prefs.Editions[p.ID] = previousEdition
		} else {
			delete(prefs.Editions, p.ID)
		}
		message(launcherText("Не удалось сохранить выбор: ")+e.Error(), 0x10)
		return
	}
	activateProfile(p, ed)
	updateProfileUI()
	keepLabel()
	refresh()
}
func updateProfileUI() {
	updateGameIcon(activeProfile,gamePath)
	requestSelectedArtwork()
	artworkLabel()
	if profileBtn != 0 {
		setButton(profileBtn, activeProfile.Label)
		setButton(editionSelectBtn,activeEdition)
	}
	if gameSelectBtn != 0 {
		setButton(gameSelectBtn, launcherText("Игра: ")+activeProfile.Label)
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
		textSet(hwnd, "iMorph Launcher | "+activeProfile.Short+" · Beta "+launcherVersion)
		user.NewProc("InvalidateRect").Call(hwnd,0,1)
	}
}
func gameMenu() {
	if downloading||launcherBusy{return}
	if gamePickerOpen&&!editionPickerOpen{goHome();return}
	settingsOpen,detailsOpen,linkOpen=false,false,false
	gamePickerOpen,editionPickerOpen=true,false
	updateGameChoices()
	applyPanels()
}
func editionMenu(){
	if downloading||launcherBusy{return}
	if gamePickerOpen&&editionPickerOpen{goHome();return}
	settingsOpen,detailsOpen,linkOpen=false,false,false
	gamePickerOpen,editionPickerOpen=true,true
	applyPanels()
}
func updateGameChoices() {
	for i, p := range gameProfiles {
		label := p.Label
		if p.ID == activeProfile.ID {
			label = "✓ " + label
		}
		path := detectGamePath(p,"")
		updateGameIcon(p,path)
		if st, e := os.Stat(path); e != nil || !st.Mode().IsRegular() {
			label += launcherText(" — не установлен")
		} else {
			label += launcherText(" — найден")
		}
		setButton(gameChoiceButtons[i], label)
	}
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
	goHome()
	changeProfile(p,ed)
	applyPanels()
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
func chooseEdition(ed string) {goHome();changeProfile(activeProfile,ed);applyPanels()}

// The external runner does not accept a verified target path. Refuse ambiguous launches.
// Only OS-reported executable paths are read; no game process is modified here.
func singleGameRunning() error {
	script := `$ErrorActionPreference='Stop'; try { $p=@(Get-Process | Where-Object {$_.ProcessName -ieq 'Wow' -or $_.ProcessName -ieq 'WowClassic'}); foreach($w in $p){if([string]::IsNullOrWhiteSpace($w.Path)){throw 'unknown'}; $w.Path}; } catch { 'UNKNOWN' }`
	b, e := cmdHidden("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script).Output()
	if e != nil {
		return errors.New(launcherText("Не удалось определить запущенный клиент WoW"))
	}
	var paths []string
	for _, s := range strings.Split(string(b), "\n") {
		if s = strings.TrimSpace(s); s != "" {
			paths = append(paths, s)
		}
	}
	if len(paths) != 1 || !strings.EqualFold(filepath.Clean(paths[0]), filepath.Clean(gamePath)) {
		return fmt.Errorf(launcherText("Открой только выбранный клиент (%s). Не удалось подтвердить единственный подходящий запущенный WoW."), activeProfile.Short)
	}
	return nil
}

// Read-only OS process enumeration. This is a display hint; the existing
// singleGameRunning guard still independently validates before launch.
type gameProcessEntry struct {
	Size, Usage, PID uint32
	Heap uintptr
	Module, Threads, Parent uint32
	Priority int32
	Flags uint32
	Exe [260]uint16
}
type runningGame struct {Path string; PID uint32}
func runningGamePaths() ([]string,bool){
	games,ok:=runningGames()
	paths:=make([]string,0,len(games))
	for _,game:=range games{paths=append(paths,game.Path)}
	return paths,ok
}
func runningGames() ([]runningGame, bool) {
	snapshot,_,_ := kernel.NewProc("CreateToolhelp32Snapshot").Call(2,0)
	if snapshot == 0 || snapshot == ^uintptr(0) { return nil,false }
	closeHandle := kernel.NewProc("CloseHandle")
	defer closeHandle.Call(snapshot)
	entry := gameProcessEntry{Size:uint32(unsafe.Sizeof(gameProcessEntry{}))}
	first := kernel.NewProc("Process32FirstW")
	next := kernel.NewProc("Process32NextW")
	ok,_,_ := first.Call(snapshot,uintptr(unsafe.Pointer(&entry)))
	if ok == 0 { return nil,false }
	var games []runningGame
	for {
		name := syscall.UTF16ToString(entry.Exe[:])
		if strings.EqualFold(name,"Wow.exe") || strings.EqualFold(name,"WowClassic.exe") {
			h,_,_ := kernel.NewProc("OpenProcess").Call(0x1000,0,uintptr(entry.PID))
			if h == 0 { return nil,false }
			var buf [32768]uint16
			n := uint32(len(buf))
			success,_,_ := kernel.NewProc("QueryFullProcessImageNameW").Call(h,0,uintptr(unsafe.Pointer(&buf[0])),uintptr(unsafe.Pointer(&n)))
			closeHandle.Call(h)
			if success == 0 || n == 0 || n > uint32(len(buf)) { return nil,false }
			games = append(games,runningGame{syscall.UTF16ToString(buf[:n]),entry.PID})
		}
		ok,_,err := next.Call(snapshot,uintptr(unsafe.Pointer(&entry)))
		if ok == 0 {
			if err != syscall.Errno(18) { return nil,false }
			return games,true
		}
	}
}
// Read only the normal OS loader's module list. Never inspect game memory.
type gameModuleEntry struct {
	Size, ModuleID, PID, GlobalUsage, ProcessUsage uint32
	Base uintptr
	BaseSize uint32
	Handle uintptr
	Name [256]uint16
	Path [260]uint16
}
func loadedMorphState(pid uint32)string{
	if pid==0{return "unknown"}
	snapshot,_,_:=kernel.NewProc("CreateToolhelp32Snapshot").Call(0x18,uintptr(pid))
	if snapshot==0||snapshot==^uintptr(0){return "unknown"}
	defer kernel.NewProc("CloseHandle").Call(snapshot)
	entry:=gameModuleEntry{Size:uint32(unsafe.Sizeof(gameModuleEntry{}))}
	first:=kernel.NewProc("Module32FirstW")
	next:=kernel.NewProc("Module32NextW")
	ok,_,_:=first.Call(snapshot,uintptr(unsafe.Pointer(&entry)))
	if ok==0{return "unknown"}
	for{
		if strings.EqualFold(syscall.UTF16ToString(entry.Name[:]),"iMorph.dll"){return "loaded"}
		ok,_,err:=next.Call(snapshot,uintptr(unsafe.Pointer(&entry)))
		if ok==0{if err==syscall.Errno(18){return "not-listed"};return "unknown"}
	}
}
func selectedMorphState()string{
	games,ok:=runningGames()
	if !ok||len(games)!=1||!strings.EqualFold(filepath.Clean(games[0].Path),filepath.Clean(gamePath)){return "unknown"}
	return loadedMorphState(games[0].PID)
}
var lastPolledGame gameRunView
var lastPolledMorph string
var readyBody,readyButton,readyMorphLabel,preparationBody string
var lastPreparationBlocked bool
var lastPolledAction string
func refreshGameIndicator(){pollGameIndicator(true)}
func pollGameIndicator(force bool) {
	if gameStatusLabel == 0 { return }
	games,ok:=runningGames()
	paths:=make([]string,0,len(games))
	for _,game:=range games{paths=append(paths,game.Path)}
	state:=classifyGamePaths(paths,gamePath,ok)
	if st,e:=os.Stat(gamePath);os.IsNotExist(e)||(e==nil&&!st.Mode().IsRegular()){state=gameRunView{"Не установлена","Игра не найдена",false}}
	morph:=""
	if state.Ready&&currentAction=="launch"&&!downloading&&!launcherBusy{morph=loadedMorphState(games[0].PID)}
	blocked:=!ok||len(games)>0
	if !force&&state==lastPolledGame&&lastPolledAction==currentAction&&lastPolledMorph==morph&&lastPreparationBlocked==blocked{return}
	lastPolledGame,lastPolledAction,lastPolledMorph=state,currentAction,morph
	lastPreparationBlocked=blocked
	gameValueColor = rgb(245,194,104)
	if state.Ready { gameValueColor = rgb(99,220,163) }
	textSet(gameStatusLabel,state.Label)
	if currentAction=="addon"&&!downloading&&!launcherBusy{
		v,enabled:=preparationPresenceView(ok,len(games),preparationBody)
		statusColor=rgb(125,181,250);if !enabled{statusColor=rgb(245,194,104)}
		textSet(statusLabel,v.Title);textSet(foundLabel,v.Body);setButton(launchBtn,v.Button)
		on:=uintptr(0);if enabled{on=1};enable.Call(launchBtn,on)
		invalidate(statusLabel);invalidate(foundLabel);invalidate(launchBtn)
	}
	if currentAction == "launch" && !downloading && !launcherBusy {
		v:=launchPresenceView(state,morph,readyBody,readyButton,readyMorphLabel)
		enabled:=uintptr(0);if v.Enabled{enabled=1}
		statusColor=rgb(99,220,163);if v.Warning{statusColor=rgb(245,194,104)}
		morphValueColor=rgb(99,220,163);if v.MorphWarning{morphValueColor=rgb(245,194,104)}
		textSet(statusLabel,v.Title)
		textSet(foundLabel,v.Body)
		textSet(morphStatusLabel,v.Morph)
		setButton(launchBtn,v.Button)
		enable.Call(launchBtn,enabled)
		invalidate(statusLabel)
		invalidate(foundLabel)
		invalidate(morphStatusLabel)
		invalidate(launchBtn)
	}
}


func artworkLabel(){
	label:=launcherText("Оформление · ")+launcherText(artworkModeLabel(prefs.ArtworkMode))
	setButton(artworkToggleBtn,label)
}
func toggleArtwork(){showArtworkMenu()}
func keepOpenPreference()bool{if prefs.KeepOpen!=nil{return *prefs.KeepOpen};return load().KeepOpen}
func resetLauncherPrefs(){
	if refreshing||downloading||launcherBusy||len(artworkImporting)>0{message(launcherText("Сброс доступен после завершения текущей операции."),0x40);return}
	if message("Восстановить настройки по умолчанию?\r\n\r\nБудут возвращены Retail / Base, закрытие после запуска, тематические фоны и сервер Discord. Файлы iMorph, аддоны, пути к играм, история и сохранённые изображения останутся на месте.",0x24)!=6{return}
	old:=prefs
	keep:=false
	prefs.Product=gameProfiles[0].ID
	prefs.Editions=map[string]string{}
	prefs.KeepOpen=&keep
	prefs.ArtworkMode="original"
	prefs.ArtworkIgnored=nil
	prefs.DisableArtwork=false
	if e:=persistPrefs();e!=nil{prefs=old;message(launcherText("Настройки не изменены: ")+e.Error(),0x30);return}
	e:=resetDiscordBinding()
	activateProfile(gameProfiles[0],"Base")
	updateProfileUI()
	keepLabel()
	applyArtworkMode()
	refresh()
	if e!=nil{message(launcherText("Настройки восстановлены, но не удалось сбросить Discord: ")+e.Error(),0x30)}
}

// Read current user's explicit Windows proxy settings; never change them.
func init(){megaSystemProxy=windowsMegaProxy}
type winProxyConfig struct{AutoDetect int32;AutoConfig,Proxy,Bypass uintptr}
func windowsMegaProxy()(string,string){
	var cfg winProxyConfig
	ok,_,_:=syscall.NewLazyDLL("winhttp.dll").NewProc("WinHttpGetIEProxyConfigForCurrentUser").Call(uintptr(unsafe.Pointer(&cfg)))
	free:=kernel.NewProc("GlobalFree")
	for _,p:=range []uintptr{cfg.AutoConfig,cfg.Proxy,cfg.Bypass}{if p!=0{defer free.Call(p)}}
	if ok==0||cfg.Proxy==0||cfg.AutoConfig!=0{return "",""}
	read:=func(p uintptr)string{
		if p==0{return ""}
		var out []uint16
		for i:=uintptr(0);i<32768;i++{v:=*(*uint16)(unsafe.Pointer(p+i*2));if v==0{return syscall.UTF16ToString(out)};out=append(out,v)}
		return ""
	}
	return read(cfg.Proxy),read(cfg.Bypass)
}

// Read ProductVersion directly from the same Windows version resource that
// PowerShell FileVersionInfo uses. No process launch, execution or game memory.
func nativeProductVersion(path string)string{
	p,e:=syscall.UTF16PtrFromString(path);if e!=nil{return ""}
	dll:=syscall.NewLazyDLL("version.dll")
	size,_,_:=dll.NewProc("GetFileVersionInfoSizeW").Call(uintptr(unsafe.Pointer(p)),0)
	if size==0||size>4<<20{return ""}
	buf:=make([]byte,int(size))
	defer func(){runtime.KeepAlive(buf);runtime.KeepAlive(p)}()
	ok,_,_:=dll.NewProc("GetFileVersionInfoW").Call(uintptr(unsafe.Pointer(p)),0,size,uintptr(unsafe.Pointer(&buf[0])))
	if ok==0{return ""}
	query:=dll.NewProc("VerQueryValueW")
	get:=func(key string)(uintptr,uint32){
		k,_:=syscall.UTF16PtrFromString(key)
		var ptr uintptr;var n uint32
		ok,_,_:=query.Call(uintptr(unsafe.Pointer(&buf[0])),uintptr(unsafe.Pointer(k)),uintptr(unsafe.Pointer(&ptr)),uintptr(unsafe.Pointer(&n)))
		runtime.KeepAlive(k)
		if ok==0||ptr==0||n==0{return 0,0}
		return ptr,n
	}
	start:=uintptr(unsafe.Pointer(&buf[0]));end:=start+uintptr(len(buf))
	inRange:=func(ptr,n uintptr)bool{return ptr>=start&&ptr<=end&&n<=end-ptr}
	ptr,n:=get(`\VarFileInfo\Translation`)
	if n==0||n%4!=0||!inRange(ptr,uintptr(n)){return ""}
	langs:=unsafe.Slice((*uint16)(unsafe.Pointer(ptr)),int(n)/2)
	found:=""
	for i:=0;i+1<len(langs);i+=2{
		key:=fmt.Sprintf(`\StringFileInfo\%04x%04x\ProductVersion`,langs[i],langs[i+1])
		value,length:=get(key)
		if length==0||length>32768||!inRange(value,uintptr(length)*2){continue}
		s:=syscall.UTF16ToString(unsafe.Slice((*uint16)(unsafe.Pointer(value)),int(length)))
		v:=gamePattern.FindString(s)
		if v==""{continue}
		if found!=""&&found!=v{return ""} // ambiguous translations: use old path
		found=v
	}
	return found
}
