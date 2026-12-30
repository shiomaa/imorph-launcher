// Windows-only local version checker and archive updater. No injected code.
package main

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const base = `C:\GamingTools`

var install = base + `\Profiles\retail\base\iMorph`
var statePath = base + `\Profiles\retail\base\iMorphLauncher.json`

const website = "https://www.imorph.dev/download"
const discordServer = "https://discord.com/channels/459575858970230784"
const discordLinkPath = base + `\iMorphDiscordChannel.txt`

var channelPattern = regexp.MustCompile(`^https://discord\.com/channels/459575858970230784/[0-9]{17,20}/?$`)

const initialWoW = `C:\Program Files (x86)\World of Warcraft\_retail_\Wow.exe`

var gamePath = initialWoW

var gamePattern = regexp.MustCompile(`\b\d+\.\d+\.\d+\.\d+\b`)

var client = &http.Client{Timeout: 8 * time.Second}

func latest() ([]Release, error) { return latestFor(activeProfile,activeEdition) }
func latestFor(profile gameProfile,edition string) ([]Release,error) {
	r,_,_,e:=cachedLatestFor(profile,edition,true)
	return r,e
}
var siteCache releasePageCache
func cachedLatestFor(profile gameProfile,edition string,force bool)([]Release,time.Time,bool,error){
	page,at,cached,e:=siteCache.get(force,time.Now,fetchReleasePage)
	if e!=nil{return nil,at,cached,e}
	r,e:=releasesFromPage(page,profile,edition)
	return r,at,cached,e
}
func fetchReleasePage() (string,error) {
	req, e := http.NewRequest("GET", website, nil)
	if e != nil {
		return "", e
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) iMorphLocalChecker/0.12")
	res, e := client.Do(req)
	if e != nil {
		return "", fmt.Errorf(launcherText("Сеть: %w"), e)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return "", fmt.Errorf("HTTP %d", res.StatusCode)
	}
	if res.Request == nil || res.Request.URL.Scheme != "https" || (res.Request.URL.Hostname() != "www.imorph.dev" && res.Request.URL.Hostname() != "imorph.dev") {
		return "", errors.New(launcherText("Неожиданный адрес сайта"))
	}
	b, e := io.ReadAll(io.LimitReader(res.Body, (4<<20)+1))
	if e != nil {
		return "", fmt.Errorf(launcherText("Чтение сайта: %w"), e)
	}
	if len(b)>4<<20{return "",errors.New(launcherText("Ответ сайта слишком большой"))}
	return string(b),nil
}
func hashReader(r io.Reader) (string, error) {
	h := sha256.New()
	_, e := io.Copy(h, r)
	if e != nil {
		return "", e
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
func hashFile(p string) (string, error) {
	f, e := os.Open(p)
	if e != nil {
		return "", e
	}
	defer f.Close()
	return hashReader(f)
}
func load() State { return loadAt(statePath) }
func save(s State) error {return saveStateAt(statePath,s)}
func cmdHidden(name string, args ...string) *exec.Cmd {
	c := exec.Command(name, args...)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return c
}
func wowVersion() (string, error) {return wowVersionFor(gamePath,activeProfile.ID)}
func wowVersionFor(path,id string) (string,error) {
	return wowVersionForContext(context.Background(), path, id)
}
func wowVersionForContext(parent context.Context, path, id string) (string,error) {
	if p, ok := profileForPath(path); !ok || p.ID != id {
		return "", errors.New(launcherText("Выбран файл другой версии игры"))
	}
	if _, e := os.Stat(path); e != nil {
		return "", e
	}
	if v:=nativeProductVersion(path);v!=""{return v,nil}
	// Keep the previous ProductVersion lookup as a compatibility fallback.
	esc := strings.ReplaceAll(path, "'", "''")
	ctx,cancel:=context.WithTimeout(parent,8*time.Second)
	defer cancel()
	cmd:=exec.CommandContext(ctx,"powershell.exe","-NoProfile","-NonInteractive","-Command","(Get-Item -LiteralPath '"+esc+"').VersionInfo.ProductVersion")
	cmd.SysProcAttr=&syscall.SysProcAttr{HideWindow:true}
	b,e:=cmd.Output()
	if e != nil {
		return "", e
	}
	v := gamePattern.FindString(string(b))
	if v == "" {
		return "", errors.New(launcherText("Версия WoW не найдена"))
	}
	return v, nil
}
func fileCheck(s State) string {return fileCheckAt(s,install)}
func fileCheckAt(s State,dir string) string {
	if s.Morph == "" {
		return "не зарегистрированы"
	}
	if e := checkManifest(dir, s.Files); e != nil {
		return e.Error()
	}
	return "SHA-256 совпадают"
}
func hashesMatch(s State) bool { return fileCheck(s) == "SHA-256 совпадают" }
func verify() (State, string, []Release, error) {
	s := load()
	g, e := wowVersion()
	if e != nil {
		return s, "", nil, e
	}
	r, e := latest()
	return s, g, r, e
}
func allowedWithHashes(s State, g string, r []Release, validFiles bool) bool {
	return g != "" && s.Game == g && releaseAllowed(r, s.Game, s.Morph, s.Source) && validFiles
}
func allowed(s State, g string, r []Release) bool { return allowedWithHashes(s, g, r, hashesMatch(s)) }

type Package struct {
	Z                                     *zip.ReadCloser
	Game, Morph, Prefix, DLL, EXE, Source string
	Files                                 map[string]string
}

func (p *Package) Close() { p.Z.Close() }
type zipCheckReader struct {
	context context.Context
	io.Reader
}

func (r zipCheckReader) Read(buffer []byte) (int, error) {
	if err := r.context.Err(); err != nil {
		return 0, err
	}
	return r.Reader.Read(buffer)
}

func zipHash(ctx context.Context, f *zip.File) (string, error) {
	r, e := f.Open()
	if e != nil {
		return "", e
	}
	defer r.Close()
	return hashReader(zipCheckReader{context: ctx, Reader: r})
}
func packageOpen(ctx context.Context, name, edition string) (*Package, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	m, ok := archiveDetails(filepath.Base(name))
	if !ok {
		return nil, errors.New(launcherText("Нужен исходный ZIP iMorph с номером сборки в названии."))
	}
	if m.Edition != edition {
		return nil, fmt.Errorf(launcherText("Архив %s, а выбран вариант %s. Выбери нужный вариант в настройках."), m.Edition, edition)
	}
	st,e:=os.Lstat(name)
	if e!=nil{return nil,e}
	if !st.Mode().IsRegular()||st.Size()<=0||st.Size()>maxMegaSize{return nil,errors.New(launcherText("Недопустимый размер или тип ZIP"))}
	z, e := zip.OpenReader(name)
	if e != nil {
		return nil, e
	}
	p := &Package{Z: z, Game: m.Game, Morph: m.Morph}
	fail := func(e error) (*Package, error) { z.Close(); return nil, e }
	if e:=validateArchiveHeaders(z.File);e!=nil{return fail(e)}
	var d, x *zip.File
	var total uint64
	for _, f := range z.File {
		n := strings.ReplaceAll(f.Name, "\\", "/")
		if f.UncompressedSize64 > 128<<20 || total+f.UncompressedSize64 > 256<<20 {
			return fail(errors.New(launcherText("Архив слишком большой")))
		}
		total += f.UncompressedSize64
		if strings.EqualFold(filepath.Base(n), "iMorph.dll") {
			if d != nil {
				return fail(errors.New(launcherText("Несколько DLL в архиве")))
			}
			d = f
		}
		if strings.EqualFold(filepath.Base(n), "RuniMorph.exe") {
			if x != nil {
				return fail(errors.New(launcherText("Несколько EXE в архиве")))
			}
			x = f
		}
	}
	if d == nil || x == nil {
		return fail(errors.New(launcherText("Не найдены iMorph.dll и RuniMorph.exe")))
	}
	dn := strings.ReplaceAll(d.Name, "\\", "/")
	xn := strings.ReplaceAll(x.Name, "\\", "/")
	p.Prefix = strings.TrimSuffix(dn, filepath.Base(dn))
	if p.Prefix != strings.TrimSuffix(xn, filepath.Base(xn)) {
		return fail(errors.New(launcherText("Файлы находятся в разных папках архива")))
	}
	p.Files = map[string]string{}
	seen := map[string]bool{}
	for _, f := range z.File {
		n := strings.ReplaceAll(f.Name, "\\", "/")
		if !strings.HasPrefix(n, p.Prefix) {
			continue
		}
		n = strings.TrimSuffix(strings.TrimPrefix(n, p.Prefix), "/")
		if n == "" {
			continue
		}
		if !safeRel(n) || seen[strings.ToLower(n)] {
			return fail(errors.New(launcherText("Недопустимый или повторяющийся путь в ZIP: ") + n))
		}
		seen[strings.ToLower(n)] = true
		if f.FileInfo().IsDir() {
			continue
		}
		if !f.Mode().IsRegular() {
			return fail(errors.New(launcherText("Неподдерживаемый тип файла в ZIP")))
		}
		sum, err := zipHash(ctx, f)
		if err != nil {
			return fail(err)
		}
		p.Files[n] = sum
		if strings.EqualFold(n, "iMorph.dll") {
			p.DLL = sum
		}
		if strings.EqualFold(n, "RuniMorph.exe") {
			p.EXE = sum
		}
	}
	if p.DLL == "" || p.EXE == "" {
		return fail(errors.New(launcherText("Основные файлы не в корне пакета")))
	}

	return p, nil
}
func (p *Package) state() State {
	return State{Game: p.Game, Morph: p.Morph, DLL: p.DLL, EXE: p.EXE, WowPath: gamePath, Source: p.Source, RegisteredAt: time.Now().Format(time.RFC3339), KeepOpen: load().KeepOpen, Files: p.Files}
}
func (p *Package) extract(dest string) error {
	seen := map[string]bool{}
	for _, f := range p.Z.File {
		n := strings.ReplaceAll(f.Name, "\\", "/")
		if !strings.HasPrefix(n, p.Prefix) {
			continue
		}
		n = strings.TrimPrefix(n, p.Prefix)
		if n == "" {
			continue
		}
		n = strings.TrimSuffix(n, "/")
		if n == "" {
			continue
		}
		parts := strings.Split(n, "/")
		for _, part := range parts {
			if part == "" || part == "." || part == ".." || strings.ContainsAny(part, `:<>"|?*`) || strings.HasSuffix(part, ".") || strings.HasSuffix(part, " ") {
				return errors.New(launcherText("Недопустимый путь в архиве"))
			}
			stem := strings.ToUpper(strings.Split(part, ".")[0])
			if stem == "CON" || stem == "PRN" || stem == "AUX" || stem == "NUL" || regexp.MustCompile(`^(COM|LPT)[1-9]$`).MatchString(stem) {
				return errors.New(launcherText("Недопустимое имя файла"))
			}
		}
		key := strings.ToLower(n)
		if seen[key] {
			return errors.New(launcherText("Повторяющийся путь в архиве"))
		}
		seen[key] = true
		target := filepath.Join(dest, filepath.FromSlash(n))
		if f.FileInfo().IsDir() {
			if e := os.MkdirAll(target, 0755); e != nil {
				return e
			}
			continue
		}
		if !f.Mode().IsRegular() {
			return errors.New(launcherText("Неподдерживаемый тип файла в архиве"))
		}
		if e := os.MkdirAll(filepath.Dir(target), 0755); e != nil {
			return e
		}
		r, e := f.Open()
		if e != nil {
			return e
		}
		w, e := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			r.Close()
			return e
		}
		_, e = io.Copy(w, r)
		ce := w.Close()
		r.Close()
		if e != nil {
			return e
		}
		if ce != nil {
			return ce
		}
	}
	return nil
}

// Read only the OS-reported list of loaded modules. No modification of the game.
func externalProcessGuard() error {
	const script = `$ErrorActionPreference='Stop'; try { $p=@(Get-Process -ErrorAction Stop); if (@($p | Where-Object {$_.ProcessName -ieq 'RuniMorph'}).Count -gt 0) { 'RUNNER'; exit }; foreach ($w in @($p | Where-Object {$_.ProcessName -ieq 'Wow' -or $_.ProcessName -ieq 'WowClassic'})) { $mods=@($w.Modules); if ($mods.Count -eq 0 -or $null -eq $mods[0]) { 'UNKNOWN'; exit }; foreach ($m in $mods) { if ($m.ModuleName -ieq 'iMorph.dll') { 'LOADED'; exit } } }; 'CLEAR' } catch { 'UNKNOWN' }`
	ctx,cancel:=context.WithTimeout(context.Background(),8*time.Second)
	defer cancel()
	cmd:=exec.CommandContext(ctx,"powershell.exe","-NoProfile","-NonInteractive","-Command",script)
	cmd.SysProcAttr=&syscall.SysProcAttr{HideWindow:true}
	b,e:=cmd.Output()
	return processGuardResult(string(b),e)
}
func updateGuard() error {
	if e:=externalProcessGuard();e!=nil{return e}
	for _, name := range []string{"iMorph.dll", "RuniMorph.exe"} {
		path := filepath.Join(install, name)
		if _, e := os.Stat(path); os.IsNotExist(e) {
			continue
		} else if e != nil {
			return e
		}
		p, e := syscall.UTF16PtrFromString(path)
		if e != nil {
			return e
		}
		h, e := syscall.CreateFile(p, syscall.GENERIC_READ, 0, nil, syscall.OPEN_EXISTING, syscall.FILE_ATTRIBUTE_NORMAL, 0)
		if e != nil {
			if errors.Is(e, syscall.Errno(32)) || errors.Is(e, syscall.Errno(33)) {
				return errors.New(launcherText("Файлы iMorph заняты. Закрой использующую их программу и повтори установку"))
			}
			return fmt.Errorf(launcherText("Не удалось проверить доступ к %s: %w"), name, e)
		}
		if e = syscall.CloseHandle(h); e != nil {
			return e
		}
	}
	return nil
}
func update(p *Package) (string, error) {
	stage, e := os.MkdirTemp(base, "imorph-stage-")
	if e != nil {
		return "", e
	}
	defer os.RemoveAll(stage)
	if e = p.extract(stage); e != nil {
		return "", e
	}
	if e = checkManifest(stage, p.Files); e != nil {
		return "", fmt.Errorf(launcherText("Ошибка проверки распаковки: %w"), e)
	}
	// Stage and verify the archive before touching the current installation.
	if g, err := wowVersion(); err != nil || g != p.Game {
		return "", errors.New(launcherText("Версия WoW изменилась или недоступна. Проверь обновления ещё раз"))
	}
	return replaceFiles(stage, p.state(), "Установка")
}

// Backup metadata is saved beside the backup, never in the program directory.
func replaceFiles(stage string, next State, action string) (string, error) {
	if e := checkManifest(stage, next.Files); e != nil { return "", e }
	if e := updateGuard(); e != nil { return "", e }
	backupRoot := filepath.Join(base, "Backup")
	if e := ensureOrdinaryDirectory(backupRoot); e != nil {
		return "", e
	}
	if e := ensureOrdinaryDirectory(filepath.Dir(install)); e != nil {
		return "", e
	}
	backup := filepath.Join(backupRoot, "iMorph-"+activeProfile.ID+"-"+strings.ToLower(activeEdition)+"-"+time.Now().Format("20060102-150405.000000"))
	pending,e:=beginExternal(base,install,statePath,backup,activeProfile,activeEdition,next)
	if e!=nil{return "",e}
	abort:=func(cause error)(string,error){
		if ce:=clearExternal(base);ce!=nil{return backup,fmt.Errorf(launcherText("%v; журнал сохранён: %v"),cause,ce)}
		return "",cause
	}
	oldExists:=false
	if pending.HadInstall {
		// Keep the previous registration in the existing backup format.
		// Unparseable old registrations remain in the journal until commit;
		// also preserve the original bytes next to the parked directory.
		data:=pending.OldState
		if !pending.HadState{data=[]byte("{}")}
		out,e:=os.OpenFile(backup+".json",os.O_CREATE|os.O_EXCL|os.O_WRONLY,0600)
		if e!=nil{return abort(e)}
		_,e=out.Write(data);if e==nil{e=out.Sync()};ce:=out.Close();if e==nil{e=ce}
		if e!=nil{return abort(e)}
		if e=os.Rename(install,backup);e!=nil{return abort(e)}
		oldExists=true
	}
	rollback:=func(cause error)(string,error){
		if oldExists {
			if re:=os.Rename(backup,install);re!=nil{return backup,fmt.Errorf(launcherText("%v; не удалось вернуть прежние файлы: %v"),cause,re)}
			_ = os.Remove(backup+".json")
		}
		return abort(cause)
	}
	if e=os.Rename(stage,install);e!=nil{return rollback(e)}
	e=checkManifest(install,next.Files)
	if e==nil{e=atomicDataFile(statePath,pending.NewState)}
	if e!=nil{
		if re:=os.Rename(install,stage);re!=nil{return backup,fmt.Errorf(launcherText("%v; не удалось убрать новые файлы: %v"),e,re)}
		return rollback(e)
	}
	if e=clearExternal(base);e!=nil{return backup,fmt.Errorf(launcherText("Файлы установлены, но журнал не завершён: %w"),e)}
	if !oldExists{backup=""}
	if e=writeAudit(action,next,backup);e!=nil{message(launcherText("Файлы установлены и проверены, но не удалось записать журнал: ")+e.Error(),0x30)}
	return backup,nil
}
func writeAudit(action string,s State,backup string)error{return writeAuditAt(auditPath,action,s,backup)}
func writeAuditAt(path,action string,s State,backup string)error{
	f, e := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	defer f.Close()
	var b strings.Builder
	fmt.Fprintf(&b, "\r\n%s | %s | iMorph %s | WoW %s | %s\r\n", time.Now().Format(time.RFC3339), action, s.Morph, s.Game, s.Source)
	if backup != "" {
		fmt.Fprintf(&b, "Backup: %s\r\n", backup)
	}
	for _, n := range sortedNames(s.Files) {
		fmt.Fprintf(&b, "%s  %s\r\n", s.Files[n], n)
	}
	if _, e = f.WriteString(b.String()); e != nil {
		return e
	}
	return f.Sync()
}

// Native Windows interface.
var user = syscall.NewLazyDLL("user32.dll")
var kernel = syscall.NewLazyDLL("kernel32.dll")
var gdi = syscall.NewLazyDLL("gdi32.dll")
var dialog = syscall.NewLazyDLL("comdlg32.dll")
var create = user.NewProc("CreateWindowExW")
var setText = user.NewProc("SetWindowTextW")
var enable = user.NewProc("EnableWindow")
var send = user.NewProc("SendMessageW")
var msgBox = user.NewProc("MessageBoxW")
var def = user.NewProc("DefWindowProcW")
var hwnd, info, launchBtn, statusLabel, foundLabel, foundBtn, discordBtn uintptr
var foundPath string
var pasteBtn uintptr
var downloadLink, downloadGame, downloadMorph string
var downloading, downloadCancelled bool
var downloadPercent int
var cancelDownload context.CancelFunc

type downloadResult struct {
	path, dir string
	err error
	link, game, morph, product, edition string
}

var downloadResults = make(chan downloadResult, 1)

type zipInspection struct {
	pkg                 *Package
	err, siteErr        error
	releases            []Release
	sourceLink, tempDir string
}

var zipInspections = make(chan zipInspection, 1)
var uiFont, headingFont, settingsBtn, keepBtn uintptr
var settingsControls []uintptr
var settingsOpen, detailsOpen, linkOpen bool
var gamePickerOpen, pickerFromSettings bool
var gamePickerControls []uintptr
var gameChoiceButtons [6]uintptr
var selfUpdateBtn, launcherUpdateStatus uintptr
var behaviorSection, serviceSection, launcherUpdateHeading uintptr
var linkControls []uintptr
var linkEdit, linkError, linkConfirmBtn, linkCancelBtn, settingsPasteBtn, settingsZipBtn uintptr
var linkEditBrush uintptr
var detailsBtn, siteBtn, checkSettingsBtn uintptr
var homeBtn, alternateBtn, reinstallBtn, gameStatusLabel, morphStatusLabel uintptr
var editionSelectBtn, gameSelectCaption, editionSelectCaption, siteCaption, siteStatusLabel uintptr
var editionPickerControls []uintptr
var artworkToggleBtn, guideBtn uintptr
var editionPickerOpen bool
var siteValueColor uintptr
var alternativesOpen bool
var homeAlternatives []uintptr
var currentAction string
var lastDetails string
var lastDetailsModel *detailsSummary
var statusColor uintptr = 0xD6B6A0
var backgroundBrush, cardBrush, navBrush uintptr
var gameCaption, morphCaption uintptr
var gameValueColor, morphValueColor uintptr
var buttonLabels = map[uintptr]string{}

func rgb(r, g, b uintptr) uintptr { return r | g<<8 | b<<16 }
func brush(c uintptr) uintptr     { v, _, _ := gdi.NewProc("CreateSolidBrush").Call(c); return v }
func downloads() string {
	// FOLDERID_Downloads
	id := [16]byte{0x90, 0xe2, 0x4d, 0x37, 0x3f, 0x12, 0x65, 0x45, 0x91, 0x64, 0x39, 0xc4, 0x92, 0x5e, 0x46, 0x7b}
	var ptr *uint16
	shell := syscall.NewLazyDLL("shell32.dll")
	v, _, _ := shell.NewProc("SHGetKnownFolderPath").Call(uintptr(unsafe.Pointer(&id[0])), 0, 0, uintptr(unsafe.Pointer(&ptr)))
	if v == 0 && ptr != nil {
		a := unsafe.Slice(ptr, 32768)
		n := 0
		for n < len(a) && a[n] != 0 {
			n++
		}
		path := syscall.UTF16ToString(a[:n])
		syscall.NewLazyDLL("ole32.dll").NewProc("CoTaskMemFree").Call(uintptr(unsafe.Pointer(ptr)))
		return path
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Downloads")
}
func findZip(g string, s State, validFiles bool) string {return findZipFor(g,s,validFiles,activeEdition)}
func findZipFor(g string,s State,validFiles bool,edition string) string {
	if g == "" {
		return ""
	}
	dir := downloads()
	entries, e := os.ReadDir(dir)
	if e != nil {
		return ""
	}
	best, bv := "", ""
	registered := s.Game == g && validFiles
	for _, f := range entries {
		if f.IsDir() {
			continue
		}
		m, ok := archiveDetails(f.Name())
		if !ok || m.Game != g || m.Edition != edition {
			continue
		}
		if registered && !versionGreater(m.Morph, s.Morph) {
			continue
		}
		if best == "" || versionGreater(m.Morph, bv) {
			best = filepath.Join(dir, f.Name())
			bv = m.Morph
		}
	}
	return best
}
func invalidate(h uintptr) { user.NewProc("InvalidateRect").Call(h, 0, 1) }

func ptr(s string) uintptr { p, _ := syscall.UTF16PtrFromString(s); return uintptr(unsafe.Pointer(p)) }

// Calls consuming strings keep their UTF16 buffers alive for the duration of the call.
func textSet(h uintptr, s string) {
	p, _ := syscall.UTF16PtrFromString(launcherLines(s))
	setText.Call(h, uintptr(unsafe.Pointer(p)))
	runtime.KeepAlive(p)
}
func systemMessage(s string, flags uintptr) uintptr {
	p, _ := syscall.UTF16PtrFromString(launcherLines(s))
	title, _ := syscall.UTF16PtrFromString("iMorph Launcher")
	v, _, _ := msgBox.Call(hwnd, uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(title)), flags)
	runtime.KeepAlive(p)
	runtime.KeepAlive(title)
	return v
}
func message(s string, flags uintptr) uintptr {
	if result, ok := showStyledMessage(s, flags); ok {
		return result
	}
	return systemMessage(s, flags)
}
func child(cls, label string, x, y, w, h, id int, style uintptr) uintptr {
	c, _ := syscall.UTF16PtrFromString(cls)
	display := label
	if cls == "BUTTON" || cls == "STATIC" {
		display = launcherLines(label)
	}
	t, _ := syscall.UTF16PtrFromString(display)
	v, _, _ := create.Call(0, uintptr(unsafe.Pointer(c)), uintptr(unsafe.Pointer(t)), style|0x50000000, uintptr(x), uintptr(y), uintptr(w), uintptr(h), hwnd, uintptr(id), 0, 0)
	runtime.KeepAlive(c)
	runtime.KeepAlive(t)
	if cls == "BUTTON" {
		buttonLabels[v] = label
	}
	send.Call(v, 0x30, uiFont, 1)
	controlRects[v] = uiRect{x, y, w, h}
	return v
}
func showControl(h uintptr,visible bool){
	if h==0{return}
	style,_,_:=user.NewProc("GetWindowLongW").Call(h,uintptr(0xfffffff0))
	if (style&0x10000000!=0)==visible{return}
	if panelBatch{
		flag:=uintptr(0x80)
		if visible{flag=0x40}
		user.NewProc("SetWindowPos").Call(h,0,0,0,0,0,0x1|0x2|0x4|0x8|0x10|flag)
		return
	}
	how:=uintptr(0);if visible{how=5}
	user.NewProc("ShowWindow").Call(h,how)
}
type refreshResult struct {
	s State
	g string
	r []Release
	err error
	files, addonText, archive string
	addonMissing bool
	addonErr error
	checkedAt time.Time
	cached bool
	reuse, lower string
}
var refreshing, refreshAgain, refreshAgainForce bool
var refreshResults = make(chan refreshResult,1)
var reinstallLink,reinstallGame,reinstallMorph string
var reuseEdition string
func effectiveEdition()string{if reuseEdition!=""{return reuseEdition};return activeEdition}
func refresh(){refreshMode(false)}
func refreshMode(force bool) {
	if downloading || launcherBusy {return}
	if refreshing { refreshAgain=true;refreshAgainForce=refreshAgainForce||force } 
	already:=refreshing
	refreshing=true
	reinstallLink,reinstallGame,reinstallMorph="","",""
	reuseEdition=""
	if linkOpen {
		closeLinkPanel()
	}
	currentAction = ""
	enable.Call(launchBtn, 0)
	setButton(launchBtn, "Проверяем…")
	textSet(statusLabel, "Проверка совместимости")
	textSet(foundLabel, "Проверяем установленную игру и файлы iMorph.")
	lastDetails=launcherText("Проверка выбранного профиля…")
	lastDetailsModel=nil
	textSet(info,lastDetails)
	statusColor = rgb(166, 169, 193)
	secondaryControls = nil
	homeAlternatives = nil
	alternativesOpen = false
	setButton(alternateBtn, "Установка iMorph")
	textSet(morphStatusLabel, "Проверка…")
	textSet(siteCaption,"Обновление iMorph")
	textSet(siteStatusLabel,"Проверка…")
	siteValueColor=rgb(166,169,193)
	morphValueColor = rgb(166,169,193)
	for _, h := range []uintptr{siteBtn, discordBtn, foundBtn, pasteBtn, reinstallBtn} {
		showControl(h, false)
	}
	enable.Call(alternateBtn,0)
	if already{return}
	window:=hwnd
	profile,edition,game,dir,state:=activeProfile,activeEdition,gamePath,install,statePath
	go func(){
		s:=loadAt(state)
		g,e:=wowVersionFor(game,profile.ID)
		var r []Release
		var checkedAt time.Time
		var cached bool
		if e==nil {r,checkedAt,cached,e=cachedLatestFor(profile,edition,force)}
		f:=fileCheckAt(s,dir)
		at,am,ae:=addonStatus(game,s.Files)
		archive:=findZipFor(g,s,f=="SHA-256 совпадают",edition)
		reuse,lower:="",""
		exactAllowed:=allowedWithHashes(s,g,r,f=="SHA-256 совпадают")
		exactNeedsAddon:=am&&ae==nil
		if g!=""&&e==nil&&(!exactAllowed||exactNeedsAddon){
			selectedReleases:=r
			for _,candidate:=range expandedEditions(profile.ID,edition){
				cd,cs,_:=profilePaths(base,profile,candidate)
				c:=loadAt(cs)
				if !reuseReleaseAllowed(g,c.Game,c.Morph,selectedReleases)||checkManifest(cd,c.Files)!=nil||!hasExpandedAddon(c.Files){continue}
				cr,ca,cc,ce:=cachedLatestFor(profile,candidate,false)
				if ce!=nil||!reuseEditionAllowed(profile.ID,edition,candidate,g,c.Game,c.Morph,selectedReleases,cr,c.Files){continue}
				ct,cm,cerr:=addonStatus(game,c.Files)
				ready:=!cm&&cerr==nil
				if !preferExpandedEdition(exactAllowed,exactNeedsAddon,reuse!="",ready,cerr!=nil){continue}
				reuse=candidate
				s,r,checkedAt,cached=c,cr,ca,cc
				f="SHA-256 совпадают"
				at,am,ae=ct,cm,cerr
				archive=""
				if ready{break}
			}
			if !exactAllowed&&reuse==""{
				for _,candidate:=range lowerEditions(profile.ID,edition){
					cd,cs,_:=profilePaths(base,profile,candidate);c:=loadAt(cs)
					if c.Game==g&&c.Morph!=""&&checkManifest(cd,c.Files)==nil{lower=candidate;break}
				}
			}
		}
		refreshResults<-refreshResult{s,g,r,e,f,at,archive,am,ae,checkedAt,cached,reuse,lower}
		user.NewProc("PostMessageW").Call(window,0x8012,0,0)
	}()
}
func finishRefresh(){
	var result refreshResult
	select {case result=<-refreshResults: default:return}
	refreshing=false
	if refreshAgain {force:=refreshAgainForce;refreshAgain,refreshAgainForce=false,false;refreshMode(force);return}
	s,g,r,e:=result.s,result.g,result.r,result.err
	reuseEdition=result.reuse
	effectiveDir,_,_:=profilePaths(base,activeProfile,effectiveEdition())
	displayGame := g
	if displayGame == "" {
		displayGame = "не определена"
	}
	m := s.Morph
	files := result.files
	validFiles := files == "SHA-256 совпадают"
	if m == "" {
		m = "не зарегистрирован"
	} else {
		m += " / WoW " + s.Game
	}
	site := "—"
	if g != "" {
		if e != nil {
			site = siteErrorLabel(e)
		} else if len(r) > 0 {
			best := bestRelease(r, g)
			site = "iMorph " + best.Morph + " / WoW " + best.Game
			if best.Outdated {
				site += " (Outdated)"
			}
		}
	}
	date := "не записана (старая регистрация)"
	if t, err := time.Parse(time.RFC3339, s.RegisteredAt); err == nil {
		date = t.Local().Format("02.01.2006 15:04")
	}
	if s.Morph == "" {
		date = "—"
	}
	source:=launcherText(archiveOriginLabel(s.Source))
	lastDetails = fmt.Sprintf(localized(
		"WoW %s / %s:  %s\r\nУстановлен:  %s\r\nСайт:  %s\r\nФайлы:  %s (%d)\r\nРегистрация:  %s\r\nИсточник:  %s",
		"WoW %s / %s:  %s\r\nInstalled:  %s\r\nWebsite:  %s\r\nFiles:  %s (%d)\r\nRegistration:  %s\r\nSource:  %s"),
		activeProfile.Short, activeEdition, launcherText(displayGame), launcherText(m), launcherText(site), launcherText(files), len(s.Files), launcherText(date), source)
	addonText, addonMissing, addonErr := result.addonText,result.addonMissing,result.addonErr
	if addonErr != nil {
		addonText = addonErr.Error()
	}
	if reuseEdition!=""{lastDetails+=localized("\r\nИспользуемый вариант: ", "\r\nEffective edition: ")+reuseEdition}
	lastDetails += localized("\r\nАддон: ", "\r\nAddon: ") + launcherText(addonText) + localized("\r\nПапка: ", "\r\nFolder: ") + effectiveDir
	if e!=nil{lastDetails+=localized("\r\nПричина проверки: ", "\r\nCheck result: ")+e.Error()}
	if g!=""&&e==nil{
		lastDetails+=localized("\r\nСайт проверен: ", "\r\nWebsite checked: ")+result.checkedAt.Local().Format("15:04:05")
		if result.cached{lastDetails+=localized(" (сохранённый результат)", " (cached)")}
	}
	textSet(info,lastDetails+localized("\r\nФон: ", "\r\nArtwork: ")+launcherText(artworkStatus(activeProfile.ID)))
	foundPath = result.archive
	canLaunch := allowedWithHashes(s, g, r, validFiles)
	checked:="Не удалось проверить"
	if g!=""&&e==nil&&!result.checkedAt.IsZero(){checked=result.checkedAt.Local().Format("02.01.2006 15:04")}
	if g==""{checked="Сборка не определена"}
	lastDetailsModel=&detailsSummary{
		Game:activeProfile.Label,Build:g,Selected:activeEdition,Effective:effectiveEdition(),
		Installed:s.Morph,Latest:detailsReleaseLabel(g,r,e==nil),Source:source,Checked:checked,Registered:date,
		Count:len(s.Files),Valid:validFiles,Compatible:canLaunch,SiteOK:e==nil&&g!="",
		AddonKnown:addonText=="файлы аддона совпадают с архивом",AddonNeedsWork:addonMissing,AddonError:addonErr!=nil,
	}
	v := viewFor(g, s.Game, s.Morph, validFiles, canLaunch, e == nil, hasGame(r, g), foundPath != "")
	if len(s.Files) == 0 && s.Morph != "" && s.Game == g && releaseAllowed(r, g, s.Morph, s.Source) {
		v = View{"Нужна проверка файлов", "Для проверки необходим исходный ZIP. Совпадающие файлы не будут заменены.", "Проверить файлы", "register", "update", false, false, true}
	}
	if v.Action == "launch" && addonErr != nil {
		v = View{"Не удалось подготовить iMorph", "Не удалось проверить игровые файлы. Причина доступна в разделе «Подробнее».", "Подробнее", "details", "error", false, false, false}
	} else if v.Action == "launch" && addonMissing {
		v = addonPreparationView()
		if result.addonText == addonRecoveryStatus {
			v.Body = addonRecoveryStatus
		}
	}
	downloadLink, downloadGame, downloadMorph = "", "", ""
	if e==nil && g!="" && len(r)>0 {
		best:=bestRelease(r,g)
		if !best.Outdated && best.Game==g && best.BaseURL!="" {reinstallLink,reinstallGame,reinstallMorph=best.BaseURL,g,best.Morph}
	}
	if v.Action == "site" && e == nil && len(r) > 0 {
		best := bestRelease(r, g)
		if !best.Outdated && best.Game == g && best.BaseURL != "" {
			downloadLink, downloadGame, downloadMorph = best.BaseURL, g, best.Morph
			v.Action = "download"
			v.Button = "Скачать и установить"
			if s.Morph!="" && v.Tone!="error" {v.Button="Обновить iMorph"}
			if v.Tone == "error" {
				v.Button = "Скачать и восстановить"
			}
			v.Body = "Совместимый архив будет проверен перед установкой."
		} else {
			v.Action="manualLink"
			v.Button="Установить по ссылке MEGA"
			v.Body="Версия найдена, но ссылка выбранного варианта не распознана."
			v.Site=true
		}
	}
	if e!=nil&&g!=""&&v.Action=="refresh"{
		v.Body=fmt.Sprintf(localized("Сайт: %s. Доступна повторная проверка или установка из файла.", "Website: %s. Check again or install from a file."), launcherText(siteErrorLabel(e)))
	}
	if reuseEdition!=""{
		v=reusedEditionView(v,reuseEdition,activeEdition)
		// The website/manual installation target remains the selected edition.
		reinstallLink,reinstallGame,reinstallMorph="","",""
	}else if result.lower!=""&&v.Action=="download"{
		v.Title=fmt.Sprintf(localized("Переход на %s", "Switch to %s"), activeEdition)
		v.Body=fmt.Sprintf(localized("Установлен %s. Совместимый архив %s будет проверен.", "%s is installed. The matching %s archive will be verified."), result.lower, activeEdition)
		v.Button=fmt.Sprintf(localized("Перейти на %s", "Switch to %s"), activeEdition)
	}
	lastDetailsModel.Action=v.Action
	currentAction = v.Action
	switch v.Tone {
	case "ready":
		statusColor = rgb(99, 220, 163)
	case "wait":
		statusColor = rgb(245, 194, 104)
	case "update":
		statusColor = rgb(125, 181, 250)
	case "error":
		statusColor = rgb(248, 112, 127)
	default:
		statusColor = rgb(194, 197, 215)
	}
	textSet(statusLabel, v.Title)
	textSet(foundLabel, v.Body)
	setButton(launchBtn, v.Button)
	enable.Call(launchBtn, 1)
	local:=localMorphState(g,s.Game,s.Morph,validFiles,canLaunch)
	displayLocal := launcherText(local)
	if reuseEdition!=""{displayLocal=reuseEdition+" · "+strings.ToLower(displayLocal)}
	textSet(morphStatusLabel,displayLocal)
	if v.Action=="launch"{readyBody,readyButton,readyMorphLabel=v.Body,v.Button,displayLocal}
	morphValueColor=rgb(245,194,104)
	if canLaunch {morphValueColor=rgb(99,220,163)} else if local=="Не установлен" {morphValueColor=rgb(125,181,250)} else if local=="Файлы не проверены" {morphValueColor=rgb(248,112,127)}
	siteLabel,siteTone:=updateSummary(v.Action,g,s.Morph,e==nil,hasGame(r,g))
	textSet(siteCaption,"Обновление iMorph")
	if v.Action=="addon"{preparationBody=v.Body;siteLabel,siteTone="Не требуется","ready"}
	siteValueColor=rgb(245,194,104)
	if siteTone=="ready"{siteValueColor=rgb(99,220,163)}else if siteTone=="update"{siteValueColor=rgb(125,181,250)}
	textSet(siteStatusLabel,siteLabel)
	if v.Action == "launch" {
		homeAlternatives = []uintptr{reinstallBtn, pasteBtn, foundBtn}
	} else if g != "" {
		if v.Discord { homeAlternatives = append(homeAlternatives, discordBtn) } else if v.Site { homeAlternatives = append(homeAlternatives, siteBtn) }
		homeAlternatives = append(homeAlternatives, pasteBtn, foundBtn)
	}
	syncAlternatives()
	refreshGameIndicator()
	arrange()
	invalidate(statusLabel)
	invalidate(foundLabel)
	invalidate(launchBtn)
}

type ofn struct {
	Size                                         uint32
	Owner, Instance, Filter, CustomFilter        uintptr
	MaxCust, FilterIndex                         uint32
	File                                         uintptr
	MaxFile                                      uint32
	FileTitle                                    uintptr
	MaxFileTitle                                 uint32
	InitialDir, Title                            uintptr
	Flags                                        uint32
	FileOffset, FileExtension                    uint16
	DefExt, CustomData, Hook, Template, Reserved uintptr
	Reserved2, FlagsEx                           uint32
}

func choose(zipFile bool) string {
	filter := "WoW (*.exe)\x00Wow.exe;WowClassic.exe\x00\x00"
	title := launcherText("Выбери файл игры: ") + activeProfile.Label
	if zipFile {
		filter = "ZIP (*.zip)\x00*.zip\x00\x00"
		title = launcherText("Выбери оригинальный ZIP iMorph")
	}
	initial:=filepath.Dir(gamePath)
	if zipFile {initial=downloads()}
	return chooseFile(filter,title,initial)
}
func chooseFile(filter,title,initial string) string {
	// UTF16FromString rejects internal NUL; construct manually.
	f := []uint16{}
	for _, c := range filter {
		f = append(f, uint16(c))
	}
	tt, _ := syscall.UTF16PtrFromString(title)
	buf := make([]uint16, 32768)
	o := ofn{Owner: hwnd, Filter: uintptr(unsafe.Pointer(&f[0])), FilterIndex: 1, File: uintptr(unsafe.Pointer(&buf[0])), MaxFile: uint32(len(buf)), Title: uintptr(unsafe.Pointer(tt)), Flags: 0x1000 | 0x800 | 0x8 | 0x80000}
	init,_:=syscall.UTF16PtrFromString(initial)
	o.InitialDir = uintptr(unsafe.Pointer(init))
	o.Size = uint32(unsafe.Sizeof(o))
	v, _, _ := dialog.NewProc("GetOpenFileNameW").Call(uintptr(unsafe.Pointer(&o)))
	runtime.KeepAlive(f)
	runtime.KeepAlive(tt)
	runtime.KeepAlive(init)
	runtime.KeepAlive(buf)
	if v == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}
func browseURL(url string) bool {
	p, _ := syscall.UTF16PtrFromString(url)
	verb, _ := syscall.UTF16PtrFromString("open")
	ret, _, _ := syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW").Call(hwnd, uintptr(unsafe.Pointer(verb)), uintptr(unsafe.Pointer(p)), 0, 0, 1)
	runtime.KeepAlive(p)
	runtime.KeepAlive(verb)
	return ret > 32
}
type discordBinding struct{ URL,Name string }
func readDiscordBinding()discordBinding{
	b,exists,e:=readOrdinaryFile(discordLinkPath,16<<10)
	if e!=nil||!exists{return discordBinding{}}
	var v discordBinding
	if json.Unmarshal(b,&v)!=nil{v=discordBinding{URL:strings.TrimSpace(string(b))}}
	if !channelPattern.MatchString(v.URL){return discordBinding{}}
	return v
}
func discordURL()string{if v:=readDiscordBinding();v.URL!=""{return v.URL};return discordServer}
func resetDiscordBinding()error{e:=os.Remove(discordLinkPath);if os.IsNotExist(e){return nil};return e}

func openDiscord() {
	v := discordURL()
	if channelPattern.MatchString(v) {
		if browseURL("discord://-" + strings.TrimPrefix(v, "https://discord.com")) {
			return
		}
	}
	if !browseURL(v) {
		message(launcherText("Не удалось открыть Discord. Проверь браузер или настройки канала."), 0x10)
	}
}
func discordMenu(){
	v:=readDiscordBinding()
	body:=launcherText("Сервер: iMorph\r\nКанал: не выбран · по умолчанию")
	choices:=[]modalChoice{{211,launcherText("Открыть сервер"),launcherText("Официальный сервер iMorph."),"link"},{212,launcherText("Привязать канал"),launcherText("Сохранить ссылку на нужный канал."),"link"}}
	if v.URL!=""{
		id:=filepath.Base(strings.TrimRight(v.URL,"/"))
		name:=v.Name
		if name==""{name=launcherText("Название не указано")}else{name+=launcherText(" (сохранённое название)")}
		body=launcherText("Сервер: iMorph\r\nКанал: ")+name+"\r\nID: "+id
		choices=[]modalChoice{{211,launcherText("Открыть канал"),launcherText("Перейти по сохранённой ссылке."),"link"},{212,"Изменить канал",launcherText("Изменить ссылку или название."),"link"},{213,launcherText("Восстановить по умолчанию"),launcherText("Открывать сервер iMorph без привязки."),"reset"}}
	}
	choice,ok:=showStyledMessage("Discord\r\n\r\n"+body,0x40,choices...)
	if !ok{return}
	switch choice{case 211:openDiscord();case 212:setDiscordChannel();case 213:if e:=resetDiscordBinding();e!=nil{message(e.Error(),0x30)}else{message(launcherText("Привязка сброшена. Теперь открывается сервер iMorph."),0x40)}}
}

func showAudit() {
	p := auditPath
	f, err := os.Open(p)
	if os.IsNotExist(err) {
		message(launcherText("История обновлений пока пуста. Она появится после проверки или установки архива."), 0x40)
		return
	}
	if err != nil {
		message(launcherText("Не удалось прочитать журнал: ")+err.Error(), 0x10)
		return
	}
	defer f.Close()
	const maxRead = 256 * 1024
	st, err := f.Stat()
	if err != nil {
		message(err.Error(), 0x10)
		return
	}
	if st.Size() > maxRead {
		if _, err = f.Seek(-maxRead, io.SeekEnd); err != nil {
			message(err.Error(), 0x10)
			return
		}
	}
	data, err := io.ReadAll(io.LimitReader(f, maxRead))
	if err != nil {
		message(err.Error(), 0x10)
		return
	}
	raw := string(data)
	if st.Size() > maxRead {
		_, raw, _ = strings.Cut(raw, "\n")
	}
	summary := auditSummary(raw, 10)
	if summary == "" {
		summary = launcherText("Пока нет записей в читаемом формате.")
	}
	message(launcherText("История обновлений")+"\r\n\r\n"+summary+launcherText("\r\n\r\nПолный журнал: ")+p, 0x40)
}
func setDiscordChannel(){
	v:=readDiscordBinding()
	result,ok:=showNativeDialog(launcherText("В Discord скопируйте ссылку на нужный канал сервера iMorph. Название можно указать для удобства."),0x24,nil,[]modalField{{launcherText("Ссылка на канал"),v.URL},{launcherText("Название канала (необязательно)"),v.Name}})
	if !ok||result!=6||len(modalFieldValues)!=2{return}
	v=discordBinding{URL:strings.TrimSpace(modalFieldValues[0]),Name:strings.TrimSpace(modalFieldValues[1])}
	if !channelPattern.MatchString(v.URL){message(launcherText("Нужна ссылка на канал официального сервера iMorph."),0x30);return}
	if len([]rune(v.Name))>80{message(launcherText("Название должно содержать не более 80 символов."),0x30);return}
	b,e:=json.Marshal(v)
	if e==nil{e=writePreferenceFile(discordLinkPath,b)}
	if e!=nil{message(e.Error(),0x30);return}
	message(launcherText("Канал сохранён. Название носит справочный характер; ссылка использует ID канала."),0x40)
}
func writePreferenceFile(path string,b []byte)error{
	f,e:=os.CreateTemp(filepath.Dir(path),"prefs-*.tmp");if e!=nil{return e}
	name:=f.Name();defer os.Remove(name)
	_,e=f.Write(b);ce:=f.Close();if e==nil{e=ce};if e!=nil{return e}
	return os.Rename(name,path)
}

func browse() { browseURL(website) }
func pasteDownload() {
	if downloading {
		return
	}
	if linkOpen {
		user.NewProc("SetFocus").Call(linkEdit)
		return
	}
	settingsOpen, detailsOpen, linkOpen = false, false, true
	alternativesOpen=false
	gamePickerOpen = false
	textSet(linkEdit, "")
	textSet(linkError, "")
	applyPanels()
	user.NewProc("SetFocus").Call(linkEdit)
}
func closeLinkPanel() {
	linkOpen = false
	textSet(linkEdit, "")
	textSet(linkError, "")
	applyPanels()
}
func submitLink() {
	if !linkOpen || downloading {
		return
	}
	n, _, _ := user.NewProc("GetWindowTextLengthW").Call(linkEdit)
	if n == 0 || n > 2048 {
		textSet(linkError, "Вставь полную ссылку на файл MEGA.")
		user.NewProc("SetFocus").Call(linkEdit)
		return
	}
	b := make([]uint16, n+1)
	user.NewProc("GetWindowTextW").Call(linkEdit, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
	link := strings.TrimSpace(syscall.UTF16ToString(b))
	if _, _, err := parseMegaLink(link); err != nil {
		textSet(linkError, "Неверная ссылка. Нужен адрес mega.nz/file/…#… целиком.")
		user.NewProc("SetFocus").Call(linkEdit)
		return
	}
	g, err := wowVersion()
	if err != nil || g == "" {
		textSet(linkError, "Сначала укажи расположение выбранной игры.")
		return
	}
	closeLinkPanel()
	startDownload(link, g, "")
}
func startDownload(link, g, m string) {
	if downloading {
		return
	}
	if _, _, err := parseMegaLink(link); err != nil {
		message(err.Error(), 0x30)
		return
	}
	if actual, err := wowVersion(); err != nil || actual != g {
		message(launcherText("Сборка WoW изменилась. Повтори проверку."), 0x30)
		refresh()
		return
	}
	dir, err := os.MkdirTemp(base, "imorph-download-")
	if err != nil {
		message(err.Error(), 0x30)
		return
	}
	if linkOpen {
		closeLinkPanel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancelDownload = cancel
	downloading = true
	downloadCancelled = false
	downloadPercent = 0
	downloadTween=progressTween{}
	statusColor = rgb(147, 181, 255)
	setArchiveControls(0)
	textSet(statusLabel, "Скачивание обновления")
	textSet(foundLabel, "Подключаемся к MEGA. Текущие файлы не изменяются.")
	setButton(launchBtn, "Отменить загрузку · 0%")
	invalidate(statusLabel)
	enable.Call(launchBtn, 1)
	window := hwnd
	product,edition:=activeProfile.ID,activeEdition
	go func() {
		defer cancel()
		bounded,stop:=context.WithTimeout(ctx,5*time.Minute);defer stop()
		client:=megaHTTP();defer client.CloseIdleConnections()
		lastProgress := -1
		path, err := retryMega(bounded,time.Second,func()(string,error){
			return downloadMegaEdition(bounded,client,link,dir,g,m,edition,func(p int){
				if p>lastProgress{lastProgress=p;user.NewProc("PostMessageW").Call(window,0x8001,uintptr(p),0)}
			})
		},func(attempt int){
			lastProgress=-1
			user.NewProc("PostMessageW").Call(window,0x8016,uintptr(attempt),0)
		})
		downloadResults <- downloadResult{path:path,dir:dir,err:err,link:link,game:g,morph:m,product:product,edition:edition}
		user.NewProc("PostMessageW").Call(window, 0x8002, 0, 0)
	}()
}
func setArchiveControls(enabled uintptr) {
	for _, control := range []uintptr{settingsBtn, homeBtn, alternateBtn, reinstallBtn, detailsBtn, guideBtn, siteBtn, discordBtn, foundBtn, pasteBtn, profileBtn, editionSelectBtn} {
		enable.Call(control, enabled)
	}
	for _, control := range settingsControls {
		if _, ok := buttonLabels[control]; ok {
			enable.Call(control, enabled)
		}
	}
}

func useZip(path string) { useZipFromLink(path, "", "") }

func useZipFromLink(path, sourceLink, tempDir string) {
	if linkOpen {
		closeLinkPanel()
	}
	if path == "" {
		path = choose(true)
	}
	if path == "" {
		if tempDir != "" {
			go os.RemoveAll(tempDir)
		}
		return
	}
	// Reuse the download operation's exclusion and cancel controls until the
	// read-only inspection has finished and the UI has consumed its result.
	ctx, cancel := context.WithCancel(context.Background())
	cancelDownload = cancel
	downloading, downloadCancelled = true, false
	downloadPercent = 0
	downloadTween = progressTween{}
	setArchiveControls(0)
	textSet(statusLabel, "Проверка ZIP-архива")
	textSet(foundLabel, "Текущие файлы не изменяются.")
	setButton(launchBtn, "Отменить проверку")
	enable.Call(launchBtn, 1)
	window, profile, edition, game := hwnd, activeProfile, activeEdition, gamePath
	go func() {
		defer cancel()
		result := zipInspection{sourceLink: sourceLink, tempDir: tempDir}
		result.pkg, result.err = packageOpen(ctx, path, edition)
		if result.err == nil {
			version, err := wowVersionForContext(ctx, game, profile.ID)
			if err != nil || version != result.pkg.Game {
				result.err = errors.New(launcherText("Архив не соответствует установленной сборке WoW."))
			} else if ctx.Err() == nil {
				result.releases, _, _, result.siteErr = cachedLatestFor(profile, edition, false)
			}
		}
		zipInspections <- result
		user.NewProc("PostMessageW").Call(window, 0x8017, 0, 0)
	}()
}

func finishZipInspection() {
	var result zipInspection
	select {
	case result = <-zipInspections:
	default:
		return
	}
	downloading, cancelDownload = false, nil
	setArchiveControls(1)
	if result.tempDir != "" {
		defer func() { go os.RemoveAll(result.tempDir) }()
	}
	if result.pkg != nil {
		defer result.pkg.Close()
	}
	defer func() {
		if live, _, _ := user.NewProc("IsWindow").Call(hwnd); live != 0 && !refreshing {
			refresh()
		}
	}()
	if downloadCancelled {
		return
	}
	if result.err != nil {
		message(result.err.Error(), 0x10)
		return
	}
	applyInspectedZip(result.pkg, result.releases, result.siteErr, result.sourceLink)
}

func applyInspectedZip(p *Package, r []Release, e error, sourceLink string) {
	confirmed:=false
	if e==nil&&!releaseAllowed(r,p.Game,p.Morph,"discord-manual"){
		message(launcherText("Эта версия отмечена как устаревшая или заменена более новой. Установка отменена."),0x30)
		return
	}
	if e == nil && published(r, p.Game, p.Morph) {
		p.Source = publishedArchiveOrigin(r,p.Game,p.Morph,sourceLink)
		if p.Source!="website-link" {
			if message(launcherText("Ручная установка\r\n\r\nСайт подтверждает номера версий, но не подлинность этого архива. Подтверди, что архив получен по официальной ссылке автора.\r\n\r\nПри замене прежние файлы временно сохраняются; другие аддоны не изменяются. Продолжить?"),0x134)!=6{return}
			confirmed=true
		}
	} else {
		if message(launcherText("Сайт не подтвердил эту пару версий.\r\n\r\nWoW: ")+p.Game+"\r\niMorph: "+p.Morph+launcherText("\r\n\r\nПодтверди, что лично сверил оба номера в официальном #release-notes (")+activeProfile.Label+" / "+activeEdition+launcherText(") и скачал именно этот ZIP по ссылке автора. Имя архива и SHA-256 не доказывают подлинность.\r\n\r\nПодтвердить вручную через Discord?"), 0x134) != 6 {
			return
		}
		p.Source = "discord-manual"
	}
	if hashesMatch(p.state()) {
		// The archive and external files are already identical. Record metadata without replacing them.
		e = save(p.state())
		if e != nil {
			message(e.Error(), 0x10)
			return
		}
		if e := writeAudit("Проверка файлов", p.state(), ""); e != nil {
			message(launcherText("Файлы проверены, но журнал не записан: ")+e.Error(), 0x30)
		}
		_, missing, addonErr := addonStatus(gamePath, p.Files)
		if addonErr == nil && missing {
			installAddonOnly()
			return
		}
		message(launcherText("Файлы уже совпадают с архивом. Переустановка не нужна."), 0x40)
	} else {
		if !confirmed&&message("Установить обновление iMorph?\r\n\r\nОбновим iMorph и его аддон, если он есть в архиве. Временно сохраним старые файлы; неизвестные и изменённые файлы не удаляются. Другие аддоны не изменятся.\r\n\r\nИспользуй только архив из официального релиза.", 0x24) != 6 {
			return
		}
		b, e := update(p)
		if e != nil {
			message(updateFailure(e.Error(), b), 0x10)
			if _,pendingErr:=os.Lstat(filepath.Join(base,pendingExternalName));!os.IsNotExist(pendingErr){
				message(launcherText("Установка не завершена. Лаунчер будет закрыт, чтобы не изменять файлы до восстановления. Открой его при закрытом WoW."),0x30)
				user.NewProc("DestroyWindow").Call(hwnd)
			}
			return
		}
		installAddonAfterUpdate(b)
		return
	}
	refresh()
}
func installAddonAfterUpdate(backup string) {
	s := load()
	var old State
	if backup!=""{old=loadAt(backup+".json")}
	names, e := syncActiveAddonAt(install,s.Files,old.Files)
	// Keep recovery data on preparation failure, even if external files installed.
	// Only remove this operation's verified old package, never older backups.
	if e==nil&&backup!=""&&checkManifest(backup,old.Files)==nil&&discardManagedTree(backup,old.Files){
		_ = os.Remove(backup+".json")
		_ = writeAudit("Временная копия удалена после проверки",s,"")
	}
	if len(names) > 0 {
		_ = writeAudit("Обновление аддонов: "+strings.Join(names, ", "), s, "")
	}
	refresh()
	if e != nil {
		message(launcherText("iMorph скачан, но подготовка ещё не завершена.\r\n\r\n")+e.Error(), 0x30)
		return
	}
	if len(names) > 0 {
		message(launcherText("iMorph установлен и подготовлен. Если WoW открыт, может понадобиться перезапуск игры."), 0x40)
		return
	}
	message("Файлы iMorph установлены.", 0x40)
}
func installAddonOnly(){installAddonFor(activeEdition)}
func installAddonFor(ed string) {
	if _, err := recoverSelectedGameAddons(); err != nil {
		message(err.Error(), 0x30)
		refresh()
		return
	}
	s,dir,err:=checkedEdition(ed)
	if err!=nil {
		message("Сначала проверь версию iMorph.", 0x30)
		refresh()
		return
	}
	// The explicit Prepare action is consent to prepare the verified files.
	// Recheck closure immediately before making any changes.
	paths,ok:=runningGamePaths()
	if !ok||len(paths)>0{
		refreshGameIndicator()
		return
	}
	names,e:=syncActiveAddonAt(dir,s.Files)
	if len(names)>0{
		_,_,audit:=profilePaths(base,activeProfile,ed)
		_ = writeAuditAt(audit,"Обновление аддонов: "+strings.Join(names,", "),s,"")
	}
	refresh()
	if e != nil {
		message(launcherText("Не удалось подготовить iMorph.\r\n\r\n")+e.Error(), 0x30)
		return
	}
	// Refresh displays the next action; no redundant success dialog.
}
func setButton(h uintptr, label string) {if h==0{return};if buttonLabels[h]==label{return};buttonLabels[h] = label; textSet(h, label); invalidate(h) }
func chooseLauncherLanguage() {
	if downloading || launcherBusy {
		return
	}
	prompt := localized("Язык / Language\r\n\r\nВыбранный язык применяется после перезапуска лаунчера.", "Language / Язык\r\n\r\nThe selected language applies after you restart the launcher.")
	choice, ok := showStyledMessage(prompt, 0x40, modalChoice{ID: 290, Title: "Русский"}, modalChoice{ID: 291, Title: "English"})
	if !ok {
		return
	}
	var selected uiLanguage
	switch choice {
	case 290:
		selected = russian
	case 291:
		selected = english
	default:
		return
	}
	if err := saveLanguage(base, selected); err != nil {
		message(localized("Не удалось сохранить язык: ", "Could not save the language: ")+err.Error(), 0x30)
		return
	}
	if selected != appLanguage {
		message(localized("Язык сохранён. Перезапусти лаунчер.", "Language saved. Restart the launcher to apply it."), 0x40)
	}
}
var closeAfterLaunch bool
func keepLabel() {
	closeAfterLaunch=!keepOpenPreference()
	setButton(keepBtn,"Закрывать после запуска")
	invalidate(keepBtn)
}
func syncAlternatives() {
	home := !settingsOpen && !gamePickerOpen && !linkOpen
	secondaryControls=nil
	alternativesOpen=false
	for _,h:=range []uintptr{siteBtn,discordBtn,foundBtn,pasteBtn,reinstallBtn}{showControl(h,false)}
	setButton(alternateBtn,"Установка iMorph")
	showControl(alternateBtn,home)
	enable.Call(alternateBtn,1)
	if !panelBatch{arrange()}
}
func showInstallationChoices(){
	if downloading||launcherBusy||refreshing{return}
	// The main action handles automatic installation and updates.
	// Opening the official site must never start an installation.
	choices:=[]modalChoice{
		modalChoice{205,"Сайт iMorph","Открыть официальный сайт загрузок.","link"},
	}
	choices=append(choices,
		modalChoice{202,"По ссылке MEGA","Установка по ссылке из официального релиза.","link"},
		modalChoice{203,"Из ZIP-архива","Установка ранее скачанного файла.","archive"})
	for _,h:=range homeAlternatives{
		if h==discordBtn{choices=append(choices,modalChoice{204,"Релизы в Discord","Открыть канал с версиями iMorph.","link"});break}
	}
	selected,ok:=showStyledMessage(activeProfile.Label+" · "+activeEdition,0x40,choices...)
	if !ok{message("Не удалось открыть окно установки.",0x30);return}
	switch selected{
	case 202:pasteDownload()
	case 203:useZip("")
	case 204:openDiscord()
	case 205:browse()
	}
}

func reinstallFromSite() {
	if downloading || launcherBusy || refreshing { return }
	if reinstallLink=="" {
		pasteDownload()
		return
	}
	// The existing archive installer independently verifies compatibility and
	// protects files in use before replacing anything.
	startDownload(reinstallLink,reinstallGame,reinstallMorph)
}

func goHome() {
	alternativesOpen=false
	settingsOpen, gamePickerOpen, detailsOpen, linkOpen = false,false,false,false
	editionPickerOpen=false
	applyPanels()
	requestArtwork(activeProfile.ID)
	refreshGameIndicator()
}

func applyPanels() {
	beginPageTransition()
	beginPanelBatch()
	defer endPanelBatch()
	home := !settingsOpen && !gamePickerOpen && !linkOpen
	for _, h := range []uintptr{statusLabel, foundLabel, launchBtn, detailsBtn, gameStatusLabel, morphStatusLabel, gameCaption, morphCaption,siteCaption,siteStatusLabel,guideBtn} {
		showControl(h, home)
	}
	syncAlternatives()
	for _, h := range linkControls {
		showControl(h, linkOpen && !settingsOpen && !gamePickerOpen)
	}
	for _, h := range settingsControls {
		showControl(h, settingsOpen && !gamePickerOpen)
	}
	for _, h := range gamePickerControls {showControl(h,gamePickerOpen&&!editionPickerOpen)}
	for _, h := range editionPickerControls {showControl(h,gamePickerOpen&&editionPickerOpen)}
	for _,h:=range []uintptr{profileBtn,editionSelectBtn,gameSelectCaption,editionSelectCaption}{showControl(h,!settingsOpen&&!linkOpen)}
	showControl(info, home && detailsOpen)
	showControl(selfUpdateBtn,settingsOpen && !gamePickerOpen)
	if settingsOpen {
		textSet(headerLabel, "Настройки")
	} else if linkOpen {
		textSet(headerLabel,"Установка iMorph")
	} else {
		textSet(headerLabel, "iMorph Launcher")
	}
	invalidate(homeBtn)
	invalidate(settingsBtn)
	if detailsOpen {
		setButton(detailsBtn, "Скрыть")
	} else {
		setButton(detailsBtn, "Подробнее")
	}
	extra := currentExtra()
	delta := extra - previousPanelExtra
	previousPanelExtra = extra
	fitPanels(delta)
}
func toggleSettings() {
	alternativesOpen=false
	editionPickerOpen=false
	gamePickerOpen = false
	settingsOpen = true
	detailsOpen = false
	linkOpen = false
	applyPanels()
}
func toggleDetails() {
	model:=lastDetailsModel
	body:="Проверка выбранного профиля ещё не завершена."
	if model!=nil{body=model.text()}
	technical:=lastDetails
	if technical==""{technical=body}
	technical="iMorph Launcher "+launcherVersion+"\r\n"+technical+localized("\r\nФон: ", "\r\nArtwork: ")+launcherText(artworkStatus(activeProfile.ID))
	if profileMigrationNote!=""{technical+="\r\n"+profileMigrationNote}
	detailed:=false
	defer func(){modalCopyPayload=""}()
	for{
		title,content:="Подробнее",body
		choices:=[]modalChoice{{281,"Диагностика","","info"},{284,"imorph.dev ↗","","link"}}
		modalDetailsModel=model
		modalCopyPayload=""
		if detailed{
			modalDetailsModel=nil
			title,content="Диагностика",technical
			modalCopyPayload=technical
			choices=[]modalChoice{{282,"Назад","","info"},{283,"Копировать","","file"}}
		}
		c,ok:=showStyledMessage(title+"\r\n\r\n"+content,0x4040,choices...)
		modalDetailsModel=nil
		if !ok{message(title+"\r\n\r\n"+content,0x40);return}
		switch c{
		case 281:detailed=true
		case 282:detailed=false
		case 284:browse()
		default:return
		}
	}
}
func chooseWow() {
	p := choose(false)
	if p == "" {
		return
	}
	if actual, ok := profileForPath(p); !ok || actual.ID != activeProfile.ID {
		message(launcherText("Выбери файл именно для ")+activeProfile.Label+launcherText(" (папка ")+activeProfile.Folder+").", 0x30)
		return
	}
	gamePath = p
	updateGameIcon(activeProfile,gamePath)
	invalidate(profileBtn)
	prefs.Paths[activeProfile.ID] = p
	if e := persistPrefs(); e != nil {
		message(e.Error(), 0x30)
	}
	s := load()
	s.WowPath = p
	if e := save(s); e != nil {
		message(e.Error(), 0x10)
	}
	refresh()
}
func checkedEdition(ed string)(State,string,error){
	dir,path,_:=profilePaths(base,activeProfile,ed)
	s:=loadAt(path)
	g,e:=wowVersion()
	if e!=nil{return s,dir,e}
	r,_,_,e:=cachedLatestFor(activeProfile,ed,false)
	if ed!=activeEdition{
		if e!=nil||!reuseReleaseAllowed(g,s.Game,s.Morph,r)||!hasExpandedAddon(s.Files){return s,dir,errors.New(launcherText("Совместимость расширенного варианта не подтверждена"))}
		selected,_,_,se:=cachedLatestFor(activeProfile,activeEdition,false)
		if se!=nil||!reuseEditionAllowed(activeProfile.ID,activeEdition,ed,g,s.Game,s.Morph,selected,r,s.Files){return s,dir,errors.New(launcherText("Совместимость выбранного варианта не подтверждена"))}
	}
	if !allowedWithHashes(s,g,r,checkManifest(dir,s.Files)==nil){return s,dir,errors.New(launcherText("Версия или файлы не подтверждены"))}
	return s,dir,nil
}
func launchChecked() {
	// Recheck the actual edition, not the selected download target.
	s,dir,e:=checkedEdition(effectiveEdition())
	if e!=nil {
		message(launcherText("Запуск недоступен: не удалось подтвердить совместимость. Проверь обновления."), 0x10)
		refresh()
		return
	}
	if _, missing, err := addonStatus(gamePath, s.Files); missing || err != nil {
		message("Сначала проверь установку аддона.", 0x30)
		refresh()
		return
	}
	if err := singleGameRunning(); err != nil {
		message(err.Error(), 0x30)
		return
	}
	if selectedMorphState()=="loaded"{
		refreshGameIndicator()
		message(launcherText("iMorph уже загружен в выбранный клиент WoW."),0x40)
		return
	}
	c := exec.Command(filepath.Join(dir, "RuniMorph.exe"))
	c.Dir = dir
	if e = c.Start(); e != nil {
		message(e.Error(), 0x10)
		return
	}
	_ = c.Process.Release()
	if !keepOpenPreference() {
		user.NewProc("DestroyWindow").Call(hwnd)
	} else {
		user.NewProc("ShowWindow").Call(hwnd, 6)
	}
}
func primary() {
	if downloading {
		downloadCancelled = true
		cancelDownload()
		setButton(launchBtn, "Отменяем…")
		enable.Call(launchBtn, 0)
		return
	}
	switch currentAction {
	case "launch":
		launchChecked()
	case "addon":
		installAddonFor(effectiveEdition())
	case "details":
		toggleDetails()
	case "refresh":
		refreshMode(true)
	case "wow":
		chooseWow()
	case "register":
		useZip("")
	case "install":
		useZip("")
	case "found":
		if foundPath != "" {
			useZip(foundPath)
		}
	case "site", "manualLink":
		pasteDownload()
	case "download":
		startDownload(downloadLink, downloadGame, downloadMorph)
	}
}
func wnd(h, m, w, l uintptr) uintptr {
	if modalWindow != 0 && (m == 0x111 || m == 0x10) {
		return 0
	}
	switch m {
	case 0x24: // WM_GETMINMAXINFO
		if l != 0 {
			v := (*minMaxInfo)(unsafe.Pointer(l))
			mw,mh:=fixedSizeForWindow(h)
			v.MinTrack.X,v.MinTrack.Y=int32(mw),int32(mh)
			v.MaxTrack.X,v.MaxTrack.Y=int32(mw),int32(mh)
		}
		return 0
	case 0x02E0: // WM_DPICHANGED: use the suggested physical monitor rectangle.
		if l != 0 {
			r := (*rect)(unsafe.Pointer(l))
			stopPageTransition()
			placeFixedWindow(h,int(r.Left),int(r.Top))
			fitPanels(0)
		}
		return 0
	case 0x112: // WM_SYSCOMMAND: block maximize/size, preserve minimize and restore.
		if w&0xfff0==0xf030||w&0xfff0==0xf000{return 0}
	case 5: // WM_SIZE
		if layoutReady && w != 1 {
			arrange()
		}
		return 0
	case 0x113: // WM_TIMER: local status and short progress interpolation.
		if w==44{tickProgressAnimation();return 0}
		if w==45{tickPageTransition();return 0}
		if w == 42 && !downloading && !launcherBusy && modalWindow == 0 && !settingsOpen && !gamePickerOpen {
			if minimized, _, _ := user.NewProc("IsIconic").Call(hwnd); minimized == 0 {pollGameIndicator(false)}
		}
		return 0
	case 0x8003:
		fitPanels(0)
		return 0
	case 0x8012:
		finishRefresh()
		return 0
	case 0x8011:
		finishPassiveUpdate()
		return 0
	case 0x8013:
		finishArtwork()
		return 0
	case 0x8015:
		if launcherPhase=="download"{launcherPercent=0;launcherTween=progressTween{};setButton(selfUpdateBtn,launcherText("Повторное скачивание · 0% · Отмена"));textSet(launcherUpdateStatus,launcherText("Соединение прервалось · повторная попытка"))}
		return 0
	case 0x8016:
		if downloading&&!downloadCancelled{
			downloadPercent=0;downloadTween=progressTween{}
			textSet(foundLabel,fmt.Sprintf(launcherText("Временная ошибка сети · попытка %d из 3."),w))
			setButton(launchBtn,"Отменить загрузку · 0%")
		}
		return 0
	case 0x8017:
		finishZipInspection()
		return 0
	case 0x8014:
		launcherProgress(int(w))
		return 0
	case 0x8010:
		finishLauncherUpdate()
		return 0
	case 0x8001:
		if downloading && !downloadCancelled {
			downloadPercent = max(downloadPercent, min(100, int(w)))
			animateDownloadProgress(downloadPercent)
			if downloadPercent == 100 {
				textSet(statusLabel, "Проверяем загрузку")
				textSet(foundLabel, "Проверяем целостность скачанного архива…")
				setButton(launchBtn, "Отменить · 100%")
			} else {
				textSet(statusLabel, "Скачивание обновления")
				textSet(foundLabel, "Текущие файлы не изменяются.")
				setButton(launchBtn, fmt.Sprintf(launcherText("Отменить загрузку · %d%%"), downloadPercent))
			}
		}
		return 0
	case 0x8002:
		var result downloadResult
		select {
		case result = <-downloadResults:
		default:
			return 0
		}
		downloading = false
		downloadPercent = 0
		cancelDownload = nil
		setArchiveControls(1)
		enable.Call(launchBtn, 1)
		if downloadCancelled {
			go os.RemoveAll(result.dir)
			refresh()
			return 0
		}
		if result.err != nil {
			go os.RemoveAll(result.dir)
			textSet(statusLabel,"Загрузка не завершена")
			textSet(foundLabel,"Установленные файлы не изменены.")
			setButton(launchBtn,"Скачивание не завершено")
			enable.Call(launchBtn,0)
			c,ok:=showStyledMessage(launcherText("Ошибка скачивания\r\n\r\n")+result.err.Error(),0x30,
				modalChoice{261,"Повторить попытку","Скачать тот же архив ещё раз.","refresh"},
				modalChoice{262,"Открыть MEGA","Скачать архив в браузере.","link"},
				modalChoice{263,"Из ZIP-архива","Установить уже скачанный файл.","archive"})
			if ok&&c==261&&result.product==activeProfile.ID&&result.edition==activeEdition&&!launcherBusy{
				startDownload(result.link,result.game,result.morph)
			}else{
				if ok&&c==262{browseURL(result.link)}
				if ok&&c==263{useZip("")}
				refresh()
			}
		} else {
			useZipFromLink(result.path, result.link, result.dir)
		}
		return 0
	case 0x10:
		if launcherBusy {
			cancelLauncherOperation()
			return 0
		}
		if downloading {
			downloadCancelled = true
			cancelDownload()
			setButton(launchBtn, "Отменяем…")
			enable.Call(launchBtn, 0)
			return 0
		}
	case 0x233: // WM_DROPFILES
		shell := syscall.NewLazyDLL("shell32.dll")
		query := shell.NewProc("DragQueryFileW")
		count, _, _ := query.Call(w, 0xffffffff, 0, 0)
		var path string
		if count == 1 {
			n, _, _ := query.Call(w, 0, 0, 0)
			if n > 0 && n < 32768 {
				buf := make([]uint16, n+1)
				query.Call(w, 0, uintptr(unsafe.Pointer(&buf[0])), n+1)
				path = syscall.UTF16ToString(buf)
				runtime.KeepAlive(buf)
			}
		}
		shell.NewProc("DragFinish").Call(w)
		if refreshing || downloading || launcherBusy || modalWindow != 0 {
			return 0
		}
		if path == "" {
			message(launcherText("Перетащи один ZIP-архив iMorph."), 0x30)
		} else {
			useZip(path)
		}
		return 0
	case 0x111:
		if launcherBusy && w&0xffff==24 {cancelLauncherOperation();return 0}
		if launcherBusy || (downloading && w&0xffff != 5) || (refreshing && !canSelectWhileChecking(w&0xffff)) {
			return 0
		}
		switch w & 0xffff {
		case 17:
			pasteDownload()
		case 18:
			submitLink()
		case 20:
			closeLinkPanel()
			user.NewProc("SetFocus").Call(launchBtn)
		case 19:
			if w>>16 == 0x300 && linkError != 0 {
				textSet(linkError, "")
			}
		case 2:
			useZip("")
		case 3:
			browse()
		case 4:
			useZip("")
		case 5:
			primary()
		case 6:
			chooseWow()
		case 7:
			gameMenu()
		case 28:
			editionMenu()
		case 29:
			setDiscordChannel()
		case 36:
			toggleArtwork()
		case 37:
			showArtworkMenu()
		case 39:
			resetLauncherPrefs()
		case 40:
			chooseLauncherLanguage()
		case 38:
			message(itemGuide,0x40)
		case 24:
			checkLauncherUpdate()
		case 25:
			reinstallFromSite()
		case 26:
			showInstallationChoices()
		case 27:
			goHome()
		case 30, 31, 32, 33, 34, 35:
			pickGame(int(w&0xffff) - 30)
		case 21:
			chooseEdition("Base")
		case 22:
			chooseEdition("Net")
		case 23:
			chooseEdition("Menu")
		case 8:
			openDiscord()
		case 9:
			useZip("")
		case 10:
			discordMenu()
		case 11:
			toggleSettings()
		case 12:
			old:=prefs.KeepOpen
			next:=!keepOpenPreference()
			prefs.KeepOpen=&next
			if e:=persistPrefs();e!=nil{prefs.KeepOpen=old;message(e.Error(),0x10)}
			keepLabel()
		case 14:
			toggleDetails()
		case 16:
			showAudit()
		}
		return 0
	case 0x14: // WM_ERASEBKGND
		paintLauncherSurface(w)
		return 1
	case 0x138: // WM_CTLCOLORSTATIC
		gdi.NewProc("SetBkMode").Call(w, 1)
		col := rgb(222, 224, 237)
		if l == statusLabel {
			col = statusColor
		}
		if l == foundLabel {
			col = rgb(166, 169, 193)
		}
		if l == linkError {
			col = rgb(248, 150, 150)
		}
		if l == gameStatusLabel && gameValueColor != 0 { col = gameValueColor }
		if l == morphStatusLabel && morphValueColor != 0 { col = morphValueColor }
		if l==siteStatusLabel&&siteValueColor!=0 {col=siteValueColor}
		gdi.NewProc("SetTextColor").Call(w, col)
		if isStatusCardControl(l) {
			gdi.NewProc("SetBkColor").Call(w,rgb(34,34,48))
			return cardBrush
		}
		if layoutReady {
			if settingsOpen && l!=headerLabel || l==info || isLinkPanelControl(l){
				gdi.NewProc("SetBkColor").Call(w,rgb(34,34,48))
				return cardBrush
			}
			b,_,_:=gdi.NewProc("GetStockObject").Call(5)
			return b
		}
		return backgroundBrush
	case 0x133: // WM_CTLCOLOREDIT
		if l == linkEdit {
			gdi.NewProc("SetTextColor").Call(w, rgb(231, 231, 242))
			gdi.NewProc("SetBkColor").Call(w, rgb(43, 42, 63))
			return linkEditBrush
		}
	case 0x2B: // WM_DRAWITEM
		d := (*drawItem)(unsafe.Pointer(l))
		if d == nil {
			return 0
		}
		if label, ok := buttonLabels[d.Hwnd]; ok {
			fill := rgb(43, 42, 63)
			fg := rgb(231, 231, 242)
			edge := rgb(75, 70, 105)
			if d.Hwnd == selfUpdateBtn {
				fill = rgb(75, 52, 126)
			}
			if selectedChoice(d.Hwnd) || (d.Hwnd == homeBtn && !settingsOpen && !gamePickerOpen) || (d.Hwnd == settingsBtn && settingsOpen) {
				fill = rgb(74, 52, 108)
			}
			if d.Hwnd == profileBtn {
				fill, edge = rgb(65,49,89), rgb(115,89,150)
				switch activeProfile.ID {
				case "forever": fill, edge = rgb(35,65,84), rgb(90,158,183)
				case "mop": fill, edge = rgb(34,70,58), rgb(102,170,135)
				case "anniversary": fill, edge = rgb(55,69,39), rgb(138,174,90)
				case "era": fill, edge = rgb(82,56,35), rgb(181,138,84)
				case "titan": fill, edge = rgb(43,58,86), rgb(112,145,204)
				}
			}
			if d.Hwnd == launchBtn {
				fill = rgb(100, 62, 174)
				edge = rgb(156, 115, 230)
			}
			if d.Hwnd == linkConfirmBtn {fill=rgb(100,62,174);edge=rgb(156,115,230)}
			if d.Hwnd==alternateBtn&&alternativesOpen{fill=rgb(74,52,108)}
			if d.Hwnd==siteBtn||d.Hwnd==discordBtn||d.Hwnd==foundBtn||d.Hwnd==pasteBtn||d.Hwnd==reinstallBtn{fill=rgb(51,48,68)}

			if d.State&0x4 != 0 {
				fill = rgb(34, 34, 48)
				fg = rgb(116, 116, 137)
				edge = rgb(47, 47, 63)
				if d.Hwnd == launchBtn {
					// Keep the primary action visibly present, even while disabled.
					fill = rgb(52, 52, 66)
					fg = rgb(153, 153, 171)
					edge = rgb(66, 66, 82)
				}
			} else if d.State&1 != 0 {
				fill = rgb((fill&255)*4/5, ((fill>>8)&255)*4/5, ((fill>>16)&255)*4/5)
			}
			// Render rounded fills at actual device resolution, not GDI's jagged outline.
			width, height := d.Rect.Right-d.Rect.Left, d.Rect.Bottom-d.Rect.Top
			radius := float64(10*max(93, uiScale)) / 100
			if d.Hwnd == launchBtn || d.Hwnd==selfUpdateBtn {
				radius = float64(12*max(93, uiScale)) / 100
			}
			focus := d.State&0x10 != 0 && d.State&4 == 0
			if focus {
				edge = rgb(190, 180, 230)
			}
			back := buttonBackdrop(d.Hwnd)
			var pixels []uint32
			if downloading && d.Hwnd == launchBtn && !downloadCancelled {
				fill = rgb(59, 43, 99)
				progress := rgb(112, 75, 190)
				if d.State&1 != 0 {
					progress = rgb(95, 65, 164)
				}
				pixels = roundedProgressPixels(int(width), int(height), radius, dibColor(back), dibColor(fill), dibColor(progress), dibColor(edge), focus, visibleDownloadProgress())
			} else if d.Hwnd==selfUpdateBtn && (launcherPhase=="download"||launcherPhase=="handoff"||launcherPhase=="cancelling") {
				fill=rgb(59,43,99)
				pixels=roundedProgressPixels(int(width),int(height),radius,dibColor(back),dibColor(fill),dibColor(rgb(112,75,190)),dibColor(edge),focus,visibleLauncherProgress())
				fg=rgb(231,231,242)
			} else {
				pixels = roundedProgressBackdrop(int(width),int(height),radius,dibColor(back),dibColor(fill),dibColor(fill),dibColor(edge),focus,0,artworkButtonBackdrop(d.Hwnd))
			}
			blitPixels(d.DC, d.Rect.Left, d.Rect.Top, width, height, pixels)
			gdi.NewProc("SetBkMode").Call(d.DC, 1)
			gdi.NewProc("SetTextColor").Call(d.DC, fg)
			selectObject := gdi.NewProc("SelectObject")
			font := buttonFont
			if d.Hwnd == launchBtn || d.Hwnd==selfUpdateBtn {
				font = primaryFont
			}
			oldFont, _, _ := selectObject.Call(d.DC, font)
			if d.Hwnd==profileBtn {
				drawProfileSelector(d,activeProfile,label,fg,fill)
			} else if d.Hwnd==editionSelectBtn {
				drawEditionSelector(d,label,fg,fill)
			} else if d.CtlID>=21&&d.CtlID<=23 {
				drawEditionCard(d,editionInfos[int(d.CtlID)-21],fg)
			} else if d.CtlID >=30 && d.CtlID<=35 {
				drawGameChoice(d,gameProfiles[int(d.CtlID)-30],label,fg,fill)
			} else if d.Hwnd==keepBtn {
				drawSettingSwitch(d,label,fg,fill,closeAfterLaunch)
			} else { drawButtonContent(d,label,fg,fill) }

			selectObject.Call(d.DC, oldFont)
			return 1
		}
	case 2:
		user.NewProc("KillTimer").Call(hwnd,42)
		user.NewProc("KillTimer").Call(hwnd,45)
		user.NewProc("KillTimer").Call(hwnd,44)
		releaseGameIcons()
		user.NewProc("PostQuitMessage").Call(0)
		return 0
	}
	v, _, _ := def.Call(h, m, w, l)
	return v
}

type rect struct{ Left, Top, Right, Bottom int32 }
type drawItem struct {
	CtlType, CtlID, ItemID, Action, State uint32
	Hwnd, DC                              uintptr
	Rect                                  rect
	Data                                  uintptr
}
type wc struct {
	Size, Style                                                uint32
	Proc                                                       uintptr
	ClsExtra, WndExtra                                         int32
	Instance, Icon, Cursor, Background, Menu, Class, IconSmall uintptr
}
type msg struct {
	Hwnd    uintptr
	Message uint32
	W, L    uintptr
	Time    uint32
	X, Y    int32
	Private uint32
}

func main() {
	runtime.LockOSThread()
	appLanguage, _ = readLanguage(base, russian)
	initDPI()
	release, err := acquireInstallationLease(installationLockName)
	if err != nil {
		systemMessage(err.Error(), 0x30)
		return
	}
	defer release()
	if err := ensureOrdinaryDirectory(base); err != nil {
		systemMessage(launcherText("Не удалось создать папку лаунчера: ")+err.Error(), 0x10)
		return
	}
	if _,e:=os.Lstat(filepath.Join(base,pendingExternalName));!os.IsNotExist(e){
		paths,ok:=runningGamePaths()
		if !ok||len(paths)>0||externalProcessGuard()!=nil{
			systemMessage(launcherText("Обнаружена незавершённая установка. Для восстановления закрой WoW и iMorph, затем открой лаунчер."),0x30)
			return
		}
		note,e:=recoverExternal(base)
		if e!=nil{systemMessage(launcherText("Восстановление требует проверки.\r\n\r\n")+e.Error(),0x10);return}
		if note!=""{systemMessage(note,0x40)}
	}
	initProfiles()
	if recovered, err := recoverSelectedGameAddons(); err != nil {
		profileMigrationNote = strings.TrimSpace(profileMigrationNote + " " + err.Error())
	} else if recovered {
		profileMigrationNote = strings.TrimSpace(profileMigrationNote + localized(" Прерванная установка аддонов восстановлена.", " The interrupted addon installation was recovered."))
	}
	instance, _, _ := kernel.NewProc("GetModuleHandleW").Call(0)
	cursor, _, _ := user.NewProc("LoadCursorW").Call(0, 32512)
	class, _ := syscall.UTF16PtrFromString("iMorphVersionLauncher")
	title, _ := syscall.UTF16PtrFromString("iMorph Launcher | Retail · Beta "+launcherVersion)
	icon, smallIcon := embeddedAppIcons(instance)
	backgroundBrush = brush(rgb(24, 24, 36))
	cardBrush = brush(rgb(34, 34, 48))
	navBrush = brush(rgb(29, 29, 42))
	linkEditBrush = brush(rgb(43, 42, 63))
	c := wc{Instance: instance, Cursor: cursor, Background: backgroundBrush, Proc: syscall.NewCallback(wnd), Class: uintptr(unsafe.Pointer(class)), Icon: icon, IconSmall: smallIcon}
	c.Size = uint32(unsafe.Sizeof(c))
	a, _, _ := user.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&c)))
	if a == 0 {
		return
	}
	ow,oh:=fixedWindowSize(windowDPI(0),0,0)
	hwnd, _, _ = create.Call(0x02000000, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title)), windowStyle, 0x80000000, 0x80000000, uintptr(ow), uintptr(oh), 0, 0, instance, 0)
	runtime.KeepAlive(class)
	runtime.KeepAlive(title)
	if hwnd == 0 {
		return
	}
	var dark uint32 = 1
	dwm := syscall.NewLazyDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
	if dwm.Find() == nil {
		dwm.Call(hwnd, 20, uintptr(unsafe.Pointer(&dark)), 4)
		var corner uint32 = 2 // DWMWCP_ROUND, ignored on older Windows.
		dwm.Call(hwnd, 33, uintptr(unsafe.Pointer(&corner)), 4)
	}
	headerLabel = child("STATIC", "iMorph Launcher", 20, 12, 302, 32, 0, 0)
	homeBtn = child("BUTTON", "Главная", 340, 10, 136, 34, 27, 0x1000B)
	settingsBtn = child("BUTTON", "Настройки", 488, 10, 136, 34, 11, 0x1000B)
	gameSelectCaption=child("STATIC","Версия игры",20,130,386,20,0,0)
	editionSelectCaption=child("STATIC","Вариант iMorph",420,130,204,20,0,0)
	profileBtn=child("BUTTON","Retail / Midnight",20,153,386,36,7,0x1000B)
	editionSelectBtn=child("BUTTON","Base",420,153,204,36,28,0x1000B)
	statusLabel = child("STATIC", "", 38, 211, 568, 38, 0, 1)
	foundLabel = child("STATIC", "", 42, 250, 560, 42, 0, 1)
	gameCaption = child("STATIC", "World of Warcraft", 42, 304, 250, 22, 0, 0)
	gameStatusLabel = child("STATIC", "Проверка…", 300, 304, 302, 22, 0, 2)
	morphCaption = child("STATIC", "iMorph", 42, 332, 250, 22, 0, 0)
	morphStatusLabel = child("STATIC", "Проверка…", 300, 332, 302, 22, 0, 2)
	siteCaption=child("STATIC","Обновление iMorph",42,356,250,22,0,0)
	siteStatusLabel=child("STATIC","Проверка…",300,356,302,22,0,2)
	launchBtn = child("BUTTON", "Проверка…", 40, 384, 564, 46, 5, 0x1000B)
		alternateBtn = child("BUTTON", "Установка iMorph",40,463,244,36,26,0x1000B)
	detailsBtn = child("BUTTON","Подробнее",294,463,150,36,14,0x1000B)
	guideBtn = child("BUTTON","Памятка",454,463,150,36,38,0x1000B)
	siteBtn = child("BUTTON", "Сайт загрузок", 20, 478, 180, 34, 3, 0x1000B)
	discordBtn = child("BUTTON", "Релизы в Discord", 218, 478, 180, 34, 8, 0x1000B)
	foundBtn = child("BUTTON", "Из ZIP-архива", 416, 478, 180, 34, 9, 0x1000B)
	pasteBtn = child("BUTTON", "По ссылке MEGA", 218, 478, 180, 34, 17, 0x1000B)
	reinstallBtn = child("BUTTON", "С сайта", 20, 478, 180, 34, 25, 0x1000B)
	info = child("STATIC", "", 20, 542, 604, 220, 0, 0)
	settingChild:=func(cls,label string,r uiRect,id int,style uintptr)uintptr{
		return child(cls,label,r.X,r.Y,r.W,r.H,id,style)
	}
	g0,g1,g2:=settingsSections[0],settingsSections[1],settingsSections[2]
	behaviorSection=settingChild("STATIC","Поведение приложения",g0.Heading,0,0)
	keepBtn=settingChild("BUTTON","",g0.Rows[0],12,0x1000B)
	artworkToggleBtn=settingChild("BUTTON","",g0.Rows[1],36,0x1000B)
	languageButton := settingChild("BUTTON", localized("Язык · Русский", "Language · English"), g0.Rows[2], 40, 0x1000B)
	serviceSection=settingChild("STATIC","Обслуживание",g1.Heading,0,0)
	settingsControls=append(settingsControls,behaviorSection,keepBtn,artworkToggleBtn,languageButton,serviceSection,
		settingChild("BUTTON","Расположение игры",g1.Rows[0],6,0x1000B),
		settingChild("BUTTON","История обновлений",g1.Rows[1],16,0x1000B),
		settingChild("BUTTON","Discord",g1.Rows[2],10,0x1000B),
		settingChild("BUTTON","Сброс настроек",g1.Rows[3],39,0x1000B))
	artworkLabel()
	launcherUpdateHeading=settingChild("STATIC","Обновления лаунчера",g2.Heading,0,0)
	launcherUpdateStatus=settingChild("STATIC",fmt.Sprintf(launcherText("Установлена версия %s · проверка…"), launcherVersion),g2.Rows[0],0,0)
	selfUpdateBtn=settingChild("BUTTON","Проверить обновления лаунчера",g2.Rows[1],24,0x1000B)
	settingsControls=append(settingsControls,launcherUpdateHeading,launcherUpdateStatus,selfUpdateBtn)
	showControl(selfUpdateBtn,false)
	for i,p:=range gameProfiles{
		gameChoiceButtons[i]=child("BUTTON",p.Label,30,202+i*46,584,40,30+i,0x1000B)
		gamePickerControls=append(gamePickerControls,gameChoiceButtons[i])
	}
	editionBaseBtn=child("BUTTON","Base",30,202,584,82,21,0x1000B)
	editionNetBtn=child("BUTTON","Net",30,294,584,82,22,0x1000B)
	editionMenuBtn=child("BUTTON","Menu",30,386,584,82,23,0x1000B)
	editionPickerControls=[]uintptr{editionBaseBtn,editionNetBtn,editionMenuBtn}
	for _,h:=range append(append([]uintptr{},gamePickerControls...),editionPickerControls...){showControl(h,false)}
	updateProfileUI()
	keepLabel()
	linkHeading = child("STATIC", "Ссылка на скачивание MEGA", 34, 69, 576, 30, 0, 0)
	linkHint := child("STATIC", launcherText("Вставь полную ссылку из официального релиза, включая ключ после #.\r\nФормат: https://mega.nz/file/ID#КЛЮЧ"), 34, 112, 576, 50, 0, 0)
	linkEdit = child("EDIT", "", 34, 176, 576, 36, 19, 0x00010080)
	send.Call(linkEdit, 0x00D3, 3, 12|(12<<16)) // EM_SETMARGINS
	send.Call(linkEdit, 0x00C5, 2048, 0)        // EM_SETLIMITTEXT
	cue, _ := syscall.UTF16PtrFromString("https://mega.nz/file/…#…")
	send.Call(linkEdit, 0x1501, 1, uintptr(unsafe.Pointer(cue))) // EM_SETCUEBANNER
	runtime.KeepAlive(cue)
	linkError = child("STATIC", "", 34, 224, 576, 48, 0, 0)
	linkConfirmBtn = child("BUTTON", "Скачать", 34, 285, 282, 42, 18, 0x1000B)
	linkCancelBtn = child("BUTTON", "Отмена", 328, 285, 282, 42, 20, 0x1000B)
	linkControls = []uintptr{linkHeading, linkHint, linkEdit, linkError, linkConfirmBtn, linkCancelBtn}
	for _, h := range linkControls {
		showControl(h, false)
	}
	for _, h := range settingsControls {
		showControl(h, false)
	}
	for _, h := range []uintptr{info, siteBtn, discordBtn, foundBtn, pasteBtn, reinstallBtn, alternateBtn} {
		showControl(h, false)
	}
	enable.Call(launchBtn, 0)

	layoutReady = true
	var initialRect rect
	user.NewProc("GetWindowRect").Call(hwnd,uintptr(unsafe.Pointer(&initialRect)))
	placeFixedWindow(hwnd,int(initialRect.Left),int(initialRect.Top))
	fitPanels(0)
	syscall.NewLazyDLL("shell32.dll").NewProc("DragAcceptFiles").Call(hwnd, 1)
	user.NewProc("ShowWindow").Call(hwnd, 5)
	user.NewProc("UpdateWindow").Call(hwnd)
	refreshMode(true) // a fresh compatibility request at every application start
	user.NewProc("SetTimer").Call(hwnd,42,3000,0)
	startPassiveUpdate() // one automatic launcher-release request per session
	applyArtworkMode()
	var m msg
	for {
		v, _, _ := user.NewProc("GetMessageW").Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(v) <= 0 {
			break
		}
		if handleLauncherKey(&m) {
			continue
		}
		user.NewProc("TranslateMessage").Call(uintptr(unsafe.Pointer(&m)))
		user.NewProc("DispatchMessageW").Call(uintptr(unsafe.Pointer(&m)))
	}
}

func handleLauncherKey(m *msg) bool {
	if m.Message != 0x100 { // WM_KEYDOWN
		return false
	}
	switch m.W {
	case 0x09: // VK_TAB
		// Let Windows walk visible, enabled tab stops in both directions.
		// Do not delegate Escape: command ID 2 opens the ZIP picker here.
		handled, _, _ := user.NewProc("IsDialogMessageW").Call(hwnd, uintptr(unsafe.Pointer(m)))
		runtime.KeepAlive(m)
		return handled != 0
	case 0x0d: // VK_RETURN
		focus, _, _ := user.NewProc("GetFocus").Call()
		if linkOpen && focus == linkEdit {
			focus = linkConfirmBtn
		}
		if _, ok := buttonLabels[focus]; !ok || !launcherControlAvailable(focus) {
			return false
		}
		if m.L&(1<<30) == 0 { // Ignore repeats when Enter is held down.
			send.Call(focus, 0x00f5, 0, 0) // BM_CLICK
		}
		return true
	}
	return false
}

func launcherControlAvailable(h uintptr) bool {
	visible, _, _ := user.NewProc("IsWindowVisible").Call(h)
	enabled, _, _ := user.NewProc("IsWindowEnabled").Call(h)
	return visible != 0 && enabled != 0
}

func canSelectWhileChecking(id uintptr)bool{
 switch id {case 7,28,21,22,23,27,11,14,30,31,32,33,34,35,8,10,29,36,37,38,39,40,24:return true}
 return false
}

const itemGuide = "Памятка iMorph\r\n\r\n" +
	"Формат: .item <слот> <ID предмета>\r\n" +
	"1 — голова     •     2 — шея\r\n" +
	"3 — плечи     •     4 — рубашка\r\n" +
	"5 — грудь     •     6 — пояс\r\n" +
	"7 — ноги     •     8 — ступни\r\n" +
	"9 — запястья     •     10 — кисти рук\r\n" +
	"11, 12 — кольца     •     13, 14 — аксессуары\r\n" +
	"15 — плащ     •     16 — основная рука\r\n" +
	"17 — вторая рука     •     18 — дальнее оружие (старые клиенты)\r\n" +
	"19 — гербовая накидка\r\n\r\n" +
	"Пример: .item 1 31063 — внешний вид головы.\r\n" +
	"Кольца и аксессуары обычно не имеют видимой модели. Поддержка отдельных слотов зависит от клиента и версии iMorph.\r\n" +
	"Номера слотов: Warcraft Wiki / InventorySlotID."

type progressTween struct{from,to int;started time.Time}
var downloadTween,launcherTween progressTween
func (p progressTween) value(now time.Time)int{return smoothProgress(p.from,p.to,int(now.Sub(p.started)/time.Millisecond),150)}
func (p *progressTween) retarget(to int,now time.Time){p.from=p.value(now);p.to=to;p.started=now}
func progressMotionAllowed()bool{
	var enabled uint32
	ok,_,_:=user.NewProc("SystemParametersInfoW").Call(0x1042,0,uintptr(unsafe.Pointer(&enabled)),0)
	return ok!=0&&enabled!=0
}
func animateDownloadProgress(p int){startProgressTween(&downloadTween,p)}
func animateLauncherProgress(p int){startProgressTween(&launcherTween,p)}
func startProgressTween(t *progressTween,p int){
	if !progressMotionAllowed(){*t=progressTween{from:p,to:p};return}
	t.retarget(p,time.Now())
	user.NewProc("SetTimer").Call(hwnd,44,16,0)
}
func visibleDownloadProgress()int{return min(downloadPercent,downloadTween.value(time.Now()))}
func visibleLauncherProgress()int{if launcherPhase=="handoff"{return 100};return min(launcherPercent,launcherTween.value(time.Now()))}
func tickProgressAnimation(){
	if minimized,_,_:=user.NewProc("IsIconic").Call(hwnd);minimized!=0{downloadTween.from=downloadTween.to;launcherTween.from=launcherTween.to;user.NewProc("KillTimer").Call(hwnd,44);return}
	now:=time.Now()
	active:=false
	if downloading&&downloadTween.from!=downloadTween.to{
		invalidate(launchBtn)
		if now.Sub(downloadTween.started)<150*time.Millisecond{active=true}else{downloadTween.from=downloadTween.to}
	}
	if launcherPhase=="download"&&launcherTween.from!=launcherTween.to{
		invalidate(selfUpdateBtn)
		if now.Sub(launcherTween.started)<150*time.Millisecond{active=true}else{launcherTween.from=launcherTween.to}
	}
	if !active{user.NewProc("KillTimer").Call(hwnd,44)}
}


func syncActiveAddon(files map[string]string)([]string,error){return syncActiveAddonAt(install,files)}
func recoverSelectedGameAddons() (bool, error) {
	root, err := retailAddonRoot(gamePath)
	if err != nil {
		// The selected client might not be installed. No addon mutation follows
		// here, and normal preparation checks the root before it can write.
		return false, nil
	}
	pending, err := addonRecoveryNeeded(root)
	if err != nil || !pending {
		return false, err
	}
	paths, ok := runningGamePaths()
	if !ok || len(paths) > 0 {
		return false, errors.New(localized("Для восстановления аддонов закрой все клиенты WoW и повтори подготовку.", "Close all WoW clients, then retry preparation to recover the addons."))
	}
	return recoverAddons(root)
}

func syncActiveAddonAt(dir string,files map[string]string,previous ...map[string]string)([]string,error){
	specs,e:=addonSpecs(files)
	if e!=nil||len(specs)==0{return nil,e}
	root,e:=retailAddonRoot(gamePath);if e!=nil{return nil,e}
	if _, e := recoverSelectedGameAddons(); e != nil {
		return nil, e
	}
	conflicts,e:=conflictingAddons(root,specs);if e!=nil{return nil,e}
	if len(conflicts)>0{
		paths,ok:=runningGamePaths()
		if !ok||len(paths)>0{return nil,errors.New(launcherText("Для смены варианта аддона необходимо закрыть все клиенты WoW. Прежняя папка будет сохранена."))}
	}
	// The same game may already have the addon from another installed edition.
	for _,ed:=range []string{"Base","Net","Menu"}{
		d,p,_:=profilePaths(base,activeProfile,ed)
		known:=loadAt(p)
		if checkManifest(d,known.Files)==nil{previous=append(previous,known.Files)}
	}
	return syncAddons(dir,gamePath,files,previous...)
}

 // Load the embedded group icon at native large/small system sizes.
 // LR_SHARED is valid for module resources; no external file is required.
func embeddedAppIcons(instance uintptr)(uintptr,uintptr){
	load:=user.NewProc("LoadImageW")
	metrics:=user.NewProc("GetSystemMetrics")
	get:=func(x,y uintptr)uintptr{
		w,_,_:=metrics.Call(x);h,_,_:=metrics.Call(y)
		icon,_,_:=load.Call(instance,101,1,w,h,0x8000)
		return icon
	}
	large,small:=get(11,12),get(49,50)
	if large==0{large,_,_=user.NewProc("LoadIconW").Call(0,32512)}
	if small==0{small=large}
	return large,small
}
