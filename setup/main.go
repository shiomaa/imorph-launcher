// Windows x64 setup for iMorph Launcher.
package main

import (
	"errors"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	_ "embed"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

//go:embed launcher.exe.gz
var payload []byte

const base = `C:\GamingTools`
const exeName = `iMorphLauncher.exe`
const installDirConfig = base + `\iMorphLauncherInstallDir.txt`
const maxInstallDirBytes = 4 * 32767

var selectedDir = base

const expected = "2f83aac806a8cf356bfed3b8e42f47a464a00e19d51999bcae8e72e9595977e3"

func unpack() ([]byte, error) {
	r, e := gzip.NewReader(bytes.NewReader(payload))
	if e != nil {
		return nil, e
	}
	defer r.Close()
	b, e := io.ReadAll(io.LimitReader(r, maxLauncherBytes+1))
	if e != nil {
		return nil, e
	}
	if len(b) > maxLauncherBytes || fmt.Sprintf("%x", sha256.Sum256(b)) != expected {
		return nil, errors.New(setupText("Контрольная сумма установочного файла не совпадает"))
	}
	return b, nil
}
func installFiles(dir string) (*launcherReplacement, error) {
	b, err := unpack()
	if err != nil {
		return nil, err
	}
	backupDir := filepath.Join(base, "Backup")
	for _, path := range []string{dir, base, filepath.Join(base, "Artwork"), backupDir} {
		if err := ensureOrdinaryDirectory(path); err != nil {
			return nil, fmt.Errorf(setupText("Не удалось создать %s: %w"), path, err)
		}
	}
	return replaceLauncher(filepath.Join(dir, exeName), filepath.Join(backupDir, "iMorphLauncher.previous.exe"), b, renameLauncherWriteThrough)
}

func renameLauncherWriteThrough(from, to string) error {
	// Match the long absolute paths supported by Go's Windows file APIs.
	extended := func(path string) string {
		const shortWindowsPath = 248
		if len(path) < shortWindowsPath || strings.HasPrefix(path, `\\?\`) || strings.HasPrefix(path, `\\.\`) {
			return path
		}
		path = filepath.Clean(path)
		if strings.HasPrefix(path, `\\`) {
			return `\\?\UNC\` + path[2:]
		}
		return `\\?\` + path
	}
	source, err := syscall.UTF16PtrFromString(extended(from))
	if err != nil {
		return err
	}
	destination, err := syscall.UTF16PtrFromString(extended(to))
	if err != nil {
		return err
	}
	const (
		moveFileReplaceExisting = 0x1
		moveFileWriteThrough    = 0x8
	)
	ok, _, err := kernel.NewProc("MoveFileExW").Call(uintptr(unsafe.Pointer(source)), uintptr(unsafe.Pointer(destination)), moveFileReplaceExisting|moveFileWriteThrough)
	runtime.KeepAlive(source)
	runtime.KeepAlive(destination)
	if ok == 0 {
		return &os.LinkError{Op: "rename", Old: from, New: to, Err: err}
	}
	return nil
}
func makeLinks(dir string, desktop, menu bool) error {
	if !desktop && !menu {
		return nil
	}
	script := `$ErrorActionPreference='Stop'; $w=New-Object -ComObject WScript.Shell; $t=$env:IMORPH_SETUP_TARGET; function Link($folder) { if ([string]::IsNullOrWhiteSpace($folder)) { throw 'Shortcut folder not found' }; $p=Join-Path $folder 'iMorph Launcher.lnk'; $s=$w.CreateShortcut($p); $s.TargetPath=$t; $s.WorkingDirectory=Split-Path -LiteralPath $t; $s.Description='iMorph Launcher'; $s.IconLocation=$t+',0'; $s.Save() }; `
	if desktop {
		script += `Link ([Environment]::GetFolderPath('DesktopDirectory')); `
	}
	if menu {
		script += `Link ([Environment]::GetFolderPath('Programs')); `
	}
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.Env = append(os.Environ(), "IMORPH_SETUP_TARGET="+filepath.Join(dir, exeName))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if e := cmd.Run(); e != nil {
		return fmt.Errorf(setupText("Не удалось создать один или несколько ярлыков: %w"), e)
	}
	return nil
}

var user = syscall.NewLazyDLL("user32.dll")
var kernel = syscall.NewLazyDLL("kernel32.dll")
var gdi = syscall.NewLazyDLL("gdi32.dll")
var create = user.NewProc("CreateWindowExW")
var send = user.NewProc("SendMessageW")
var hwnd, header, body, desktopBox, menuBox, back, next, cancel, foot, uiFont, headerFont uintptr
var folderLabel, folderEdit, folderBrowse uintptr
var setupLanguageLabel, setupLanguageCombo uintptr
var page int
var finished bool
var installing bool

func set(h uintptr, s string) {
	p, _ := syscall.UTF16PtrFromString(s)
	user.NewProc("SetWindowTextW").Call(h, uintptr(unsafe.Pointer(p)))
	runtime.KeepAlive(p)
}
func show(h uintptr, yes bool) {
	v := uintptr(0)
	if yes {
		v = 5
	}
	user.NewProc("ShowWindow").Call(h, v)
}
func enable(h uintptr, yes bool) {
	v := uintptr(0)
	if yes {
		v = 1
	}
	user.NewProc("EnableWindow").Call(h, v)
}
func dialog(s string, flags uintptr) uintptr {
	p, _ := syscall.UTF16PtrFromString(s)
	t, _ := syscall.UTF16PtrFromString("iMorph Launcher Setup")
	v, _, _ := user.NewProc("MessageBoxW").Call(hwnd, uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(t)), flags)
	runtime.KeepAlive(p)
	runtime.KeepAlive(t)
	return v
}
func child(cls, label string, x, y, w, h, id int, style uintptr) uintptr {
	c, _ := syscall.UTF16PtrFromString(cls)
	t, _ := syscall.UTF16PtrFromString(label)
	v, _, _ := create.Call(0, uintptr(unsafe.Pointer(c)), uintptr(unsafe.Pointer(t)), style|0x50000000, uintptr(x), uintptr(y), uintptr(w), uintptr(h), hwnd, uintptr(id), 0, 0)
	runtime.KeepAlive(c)
	runtime.KeepAlive(t)
	send.Call(v, 0x30, uiFont, 1)
	return v
}
func getText(h uintptr) string {
	n, _, _ := user.NewProc("GetWindowTextLengthW").Call(h)
	if n > 32767 {
		return ""
	}
	b := make([]uint16, n+1)
	user.NewProc("GetWindowTextW").Call(h, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
	return syscall.UTF16ToString(b)
}
func validateDir(raw string) (string, error) {
	d := strings.TrimSpace(raw)
	if !filepath.IsAbs(d) || strings.HasPrefix(d, `\\?\`) || strings.HasPrefix(d, `\\.\`) {
		return "", errors.New(setupText("Укажите полный путь к обычной папке, например C:\\GamingTools"))
	}
	d = filepath.Clean(d)
	if filepath.Dir(d) == d {
		return "", errors.New(setupText("Выберите папку, а не корень диска"))
	}
	return d, nil
}

type browseInfo struct {
	Owner, Root, Display, Title uintptr
	Flags                       uint32
	Callback, Param             uintptr
	Image                       int32
}

func browseFolder() {
	shell := syscall.NewLazyDLL("shell32.dll")
	ole := syscall.NewLazyDLL("ole32.dll")
	hr, _, _ := ole.NewProc("CoInitializeEx").Call(0, 2)
	if int32(hr) < 0 {
		dialog(setupText("Не удалось открыть выбор папки. Введите путь вручную."), 0x30)
		return
	}
	defer ole.NewProc("CoUninitialize").Call()
	var display [260]uint16
	title, _ := syscall.UTF16PtrFromString(setupText("Выберите папку установки лаунчера"))
	info := browseInfo{Owner: hwnd, Display: uintptr(unsafe.Pointer(&display[0])), Title: uintptr(unsafe.Pointer(title)), Flags: 0x41}
	pidl, _, _ := shell.NewProc("SHBrowseForFolderW").Call(uintptr(unsafe.Pointer(&info)))
	runtime.KeepAlive(title)
	runtime.KeepAlive(display)
	if pidl == 0 {
		return
	}
	defer ole.NewProc("CoTaskMemFree").Call(pidl)
	var buf [260]uint16
	v, _, _ := shell.NewProc("SHGetPathFromIDListW").Call(pidl, uintptr(unsafe.Pointer(&buf[0])))
	if v != 0 {
		set(folderEdit, syscall.UTF16ToString(buf[:]))
	} else {
		dialog(setupText("Не удалось получить путь. Введите его вручную."), 0x30)
	}
}
func render() {
	set(hwnd, setupText("iMorph Launcher — Мастер установки"))
	set(back, setupText("< Назад"))
	set(cancel, setupText("Отмена"))
	set(folderLabel, setupText("Папка установки лаунчера:"))
	set(folderBrowse, setupText("Обзор..."))
	set(desktopBox, setupText("Создать ярлык на рабочем столе"))
	set(menuBox, setupText("Создать ярлык в меню «Пуск»"))
	show(setupLanguageLabel, page == 0)
	show(setupLanguageCombo, page == 0)
	for _, h := range []uintptr{desktopBox, menuBox, folderLabel, folderEdit, folderBrowse} {
		show(h, page == 1)
	}
	height := uintptr(155)
	if page == 1 {
		height = 66
	}
	user.NewProc("SetWindowPos").Call(body, 0, 24, 75, 550, height, 0x4|0x10)
	enable(back, page == 1)
	enable(next, true)
	enable(cancel, true)
	switch page {
	case 0:
		set(header, setupText("Установка iMorph Launcher"))
		set(body, setupWelcomeBody())
		set(next, setupText("Далее >"))
		set(foot, setupText("Шаг 1 из 3  ·  Windows x64"))
	case 1:
		set(header, setupText("Параметры установки"))
		set(body, setupOptionsBody())
		set(next, setupText("Установить"))
		set(foot, setupText("Шаг 2 из 3  ·  Выберите папку и ярлыки"))
	case 2:
		set(header, setupText("Установка завершена"))
		set(body, setupDoneBody(selectedDir))
		set(next, setupText("Готово"))
		set(foot, setupText("Шаг 3 из 3  ·  Готово"))
		enable(cancel, false)
	}
}
func closeWindow() {
	if !installing {
		user.NewProc("DestroyWindow").Call(hwnd)
	}
}
func wnd(h, m, w, l uintptr) uintptr {
	switch m {
	case 0x111:
		if installing {
			return 0
		}
		switch w & 0xffff {
		case 205:
			if page == 0 && w>>16 == 1 { // CBN_SELCHANGE
				index, _, _ := send.Call(setupLanguageCombo, 0x147, 0, 0) // CB_GETCURSEL
				switch index {
				case 0:
					appLanguage = russian
				case 1:
					appLanguage = english
				}
				render()
			}
		case 203:
			if page == 1 {
				browseFolder()
			}
		case 101:
			if page == 1 {
				page = 0
				render()
			}
		case 102:
			switch page {
			case 0:
				page = 1
				render()
			case 1:
				dir, err := validateDir(getText(folderEdit))
				if err != nil {
					dialog(err.Error(), 0x30)
					break
				}
				selectedDir = dir
				installing = true
				enable(next, false)
				enable(back, false)
				enable(cancel, false)
				set(foot, setupText("Установка файлов и создание ярлыков..."))
				user.NewProc("UpdateWindow").Call(foot)
				if _, e := installFiles(selectedDir); e != nil {
					dialog(setupText("Установка не завершена.\r\n\r\n")+e.Error(), 0x10)
					installing = false
					render()
					break
				}
				if e := saveLanguage(base, appLanguage); e != nil {
					dialog(setupText("Файл лаунчера установлен, но язык не удалось сохранить: ")+e.Error(), 0x30)
					installing = false
					render()
					break
				}
				d, _, _ := send.Call(desktopBox, 0xF0, 0, 0)
				s, _, _ := send.Call(menuBox, 0xF0, 0, 0)
				if e := makeLinks(selectedDir, d == 1, s == 1); e != nil {
					dialog(setupText("Файл лаунчера установлен, но не все ярлыки созданы. Можно повторить установку.\r\n\r\n")+e.Error(), 0x30)
					installing = false
					render()
					break
				}
				if e := atomicDataFile(installDirConfig, []byte(selectedDir)); e != nil {
					dialog(setupText("Программа установлена, но путь не удалось запомнить: ")+e.Error(), 0x30)
				}
				installing = false
				finished = true
				page = 2
				render()
			case 2:
				closeWindow()
			}
		case 103:
			closeWindow()
		}
		return 0
	case 0x10:
		closeWindow()
		return 0
	case 2:
		user.NewProc("PostQuitMessage").Call(0)
		return 0
	}
	v, _, _ := user.NewProc("DefWindowProcW").Call(h, m, w, l)
	return v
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

func selfUpdateMode(args []string) error {
	if len(args) != 3 || args[2] != launcherVersion {
		return errors.New(setupText("Неверная версия или параметры самообновления"))
	}
	dir, e := validateDir(args[0])
	if e != nil {
		return e
	}
	pid, e := strconv.ParseUint(args[1], 10, 32)
	if e != nil || pid == 0 {
		return errors.New(setupText("Неверный идентификатор процесса"))
	}
	target := filepath.Join(dir, exeName)
	// Wait for the old process to release the executable. Never terminate it forcibly.
	h, _, err := kernel.NewProc("OpenProcess").Call(0x100000, 0, uintptr(pid))
	if h != 0 {
		result, _, _ := kernel.NewProc("WaitForSingleObject").Call(h, 25000)
		kernel.NewProc("CloseHandle").Call(h)
		if result != 0 {
			return errors.New(setupText("Старый лаунчер не завершился. Повторите установку вручную"))
		}
	} else if err != syscall.Errno(87) {
		return fmt.Errorf(setupText("Не удалось проверить завершение старого лаунчера: %v"), err)
	}
	// The previous launcher has exited. Acquire the same lease before
	// modifying shared state; a competing launcher/setup may have won the race.
	release, e := acquireInstallationLease(installationLockName)
	if e != nil {
		return e
	}
	defer release()
	if st, err := os.Lstat(target); err != nil || !st.Mode().IsRegular() {
		return errors.New(setupText("Установленный лаунчер не найден"))
	}
	replacement, e := installFiles(dir)
	if e != nil {
		return e
	}
	// All writes are complete. Release before starting the new launcher.
	release()
	cmd := exec.Command(target)
	cmd.Dir = dir
	if e = cmd.Start(); e != nil {
		cause := fmt.Errorf(setupText("Не удалось запустить новую версию: %w"), e)
		if replacement == nil {
			return cause
		}
		rollbackLease, lockErr := acquireInstallationLease(installationLockName)
		if lockErr != nil {
			return fmt.Errorf(setupText("%w\nВосстановление не удалось: %v\nПуть резервной копии: %s"), cause, lockErr, replacement.backup)
		}
		defer rollbackLease()
		return replacement.failed(cause, true)
	}
	_ = cmd.Process.Release()
	return nil
}
func main() {
	runtime.LockOSThread()
	if len(os.Args) > 1 && os.Args[1] == "--self-update" {
		appLanguage, _ = readLanguage(base, russian)
		if e := selfUpdateMode(os.Args[2:]); e != nil {
			dialog(setupText("Самообновление не завершено.\r\n\r\n")+e.Error(), 0x10)
		}
		return
	}
	existing := false
	for _, path := range []string{
		installDirConfig,
		filepath.Join(base, exeName),
		filepath.Join(base, "iMorphLauncherProfiles.json"),
		filepath.Join(base, "iMorphLauncher.json"),
	} {
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			existing = true
			break
		}
	}
	windowsLanguage, _, _ := kernel.NewProc("GetUserDefaultUILanguage").Call()
	appLanguage, _ = readLanguage(base, setupDefaultLanguage(uint16(windowsLanguage), existing))
	// Manual setup is mutually exclusive with the launcher and other setup
	// windows. Keep the lease through shortcuts and install-path persistence.
	release, err := acquireInstallationLease(installationLockName)
	if err != nil {
		dialog(err.Error(), 0x30)
		return
	}
	defer release()
	if b, exists, e := readOrdinaryFile(installDirConfig, maxInstallDirBytes); e == nil && exists {
		if d, e := validateDir(string(b)); e == nil {
			selectedDir = d
		}
	}
	instance, _, _ := kernel.NewProc("GetModuleHandleW").Call(0)
	cursor, _, _ := user.NewProc("LoadCursorW").Call(0, 32512)
	icon, smallIcon := embeddedAppIcons(instance)
	cls, _ := syscall.UTF16PtrFromString("iMorphSetup07")
	title, _ := syscall.UTF16PtrFromString(setupText("iMorph Launcher — Мастер установки"))
	c := wc{Instance: instance, Cursor: cursor, Background: 16, Proc: syscall.NewCallback(wnd), Class: uintptr(unsafe.Pointer(cls)), Icon: icon, IconSmall: smallIcon}
	c.Size = uint32(unsafe.Sizeof(c))
	v, _, _ := user.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&c)))
	if v == 0 {
		return
	}
	hwnd, _, _ = create.Call(0, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(title)), 0x00CA0000, 0x80000000, 0x80000000, 610, 410, 0, 0, instance, 0)
	runtime.KeepAlive(cls)
	runtime.KeepAlive(title)
	if hwnd == 0 {
		return
	}
	face, _ := syscall.UTF16PtrFromString("Segoe UI")
	f := gdi.NewProc("CreateFontW")
	uiFont, _, _ = f.Call(18, 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(face)))
	headerFont, _, _ = f.Call(25, 0, 0, 0, 600, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(face)))
	runtime.KeepAlive(face)
	if uiFont == 0 {
		uiFont, _, _ = gdi.NewProc("GetStockObject").Call(17)
	}
	if headerFont == 0 {
		headerFont = uiFont
	}
	header = child("STATIC", "", 24, 20, 550, 40, 0, 0)
	send.Call(header, 0x30, headerFont, 1)
	body = child("STATIC", "", 24, 75, 550, 150, 0, 0)
	folderLabel = child("STATIC", "", 24, 144, 550, 23, 0, 0)
	folderEdit = child("EDIT", selectedDir, 24, 168, 420, 29, 204, 0x00810080)
	folderBrowse = child("BUTTON", "", 452, 167, 112, 31, 203, 0x10000)
	desktopBox = child("BUTTON", "", 24, 208, 550, 28, 201, 3|0x10000)
	menuBox = child("BUTTON", "", 24, 241, 550, 28, 202, 3|0x10000)
	setupLanguageLabel = child("STATIC", "Язык / Language", 24, 238, 187, 26, 0, 0)
	setupLanguageCombo = child("COMBOBOX", "", 218, 234, 176, 120, 205, 0x210003)
	for _, name := range []string{"Русский", "English"} {
		text, _ := syscall.UTF16PtrFromString(name)
		send.Call(setupLanguageCombo, 0x143, 0, uintptr(unsafe.Pointer(text))) // CB_ADDSTRING
		runtime.KeepAlive(text)
	}
	var selectedLanguage uintptr
	if appLanguage == english {
		selectedLanguage = 1
	}
	send.Call(setupLanguageCombo, 0x14e, selectedLanguage, 0) // CB_SETCURSEL
	send.Call(desktopBox, 0xF1, 1, 0)
	send.Call(menuBox, 0xF1, 1, 0)
	foot = child("STATIC", "", 24, 283, 550, 24, 0, 0)
	back = child("BUTTON", "", 230, 317, 105, 34, 101, 0x10000)
	next = child("BUTTON", setupText("Далее >"), 345, 317, 105, 34, 102, 0x10000)
	cancel = child("BUTTON", "", 460, 317, 105, 34, 103, 0x10000)
	render()
	show(hwnd, true)
	user.NewProc("UpdateWindow").Call(hwnd)
	var m msg
	for {
		v, _, _ := user.NewProc("GetMessageW").Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(v) <= 0 {
			break
		}
		if v, _, _ := user.NewProc("IsDialogMessageW").Call(hwnd, uintptr(unsafe.Pointer(&m))); v != 0 {
			continue
		}
		user.NewProc("TranslateMessage").Call(uintptr(unsafe.Pointer(&m)))
		user.NewProc("DispatchMessageW").Call(uintptr(unsafe.Pointer(&m)))
	}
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
