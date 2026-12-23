//go:build windows

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const launcherUpdateConfigPath = base + `\iMorphLauncherUpdate.json`

var launcherBusy bool
var launcherUpdates = make(chan launcherUpdateResult, 1)

type launcherUpdateResult struct {
	Release   launcherRelease
	Path, Dir string
	Err       error
	Download  bool
}

func launcherUpdateBusy(b bool, label string) {
	launcherBusy = b
	setButton(selfUpdateBtn, label)
	enable.Call(hwnd, func() uintptr {
		if b {
			return 0
		}
		return 1
	}())
	if !b {
		user.NewProc("SetFocus").Call(selfUpdateBtn)
	}
}
func checkLauncherUpdate() {
	if launcherBusy || downloading {
		return
	}
	raw, e := os.ReadFile(launcherUpdateConfigPath)
	if errors.Is(e, os.ErrNotExist) {
		message("Канал самообновления ещё не настроен.\r\n\r\nДля него нужна постоянная страница релизов и публичный ключ подписи. До настройки устанавливай новые версии обычным установщиком.\r\n\r\nФайл настройки: "+launcherUpdateConfigPath, 0x40)
		return
	}
	var cfg updateConfig
	if e != nil || len(raw) > 8192 || json.Unmarshal(raw, &cfg) != nil {
		message("Не удалось прочитать настройки канала обновлений.", 0x30)
		return
	}
	if _, e = validateUpdateConfig(cfg); e != nil {
		message(e.Error(), 0x30)
		return
	}
	launcherUpdateBusy(true, "Проверяем лаунчер…")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		r, e := fetchLauncherRelease(ctx, updateHTTP(), cfg, time.Now())
		launcherUpdates <- launcherUpdateResult{Release: r, Err: e}
		user.NewProc("PostMessageW").Call(hwnd, 0x8010, 0, 0)
	}()
}
func finishLauncherUpdate() {
	var result launcherUpdateResult
	select {
	case result = <-launcherUpdates:
	default:
		return
	}
	launcherUpdateBusy(false, "Обновить лаунчер")
	if result.Err != nil {
		if result.Dir != "" {
			os.RemoveAll(result.Dir)
		}
		message("Не удалось обновить лаунчер.\r\n\r\n"+result.Err.Error(), 0x30)
		return
	}
	if !result.Download {
		r := result.Release
		if !newerLauncherVersion(r.Version, launcherVersion) {
			message("Новая версия лаунчера не найдена. Текущая версия: "+launcherVersion, 0x40)
			return
		}
		if message("Обновить лаунчер до "+r.Version+"?\r\n\r\n"+r.Notes+"\r\n\r\nНастройки, файлы игры и iMorph останутся на месте. Лаунчер перезапустится.", 0x24) != 6 {
			return
		}
		launcherUpdateBusy(true, "Скачиваем лаунчер…")
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 75*time.Second)
			defer cancel()
			dir, e := os.MkdirTemp("", "imorph-launcher-update-")
			path := ""
			if e == nil {
				path, e = downloadLauncherInstaller(ctx, updateHTTP(), r, dir)
			}
			launcherUpdates <- launcherUpdateResult{Release: r, Path: path, Dir: dir, Err: e, Download: true}
			user.NewProc("PostMessageW").Call(hwnd, 0x8010, 0, 0)
		}()
		return
	}
	exe, e := os.Executable()
	if e != nil || !strings.EqualFold(filepath.Base(exe), "iMorphLauncher.exe") {
		os.RemoveAll(result.Dir)
		message("Не удалось определить установленный iMorphLauncher.exe. Обновись обычным установщиком.", 0x30)
		return
	}
	// Check the on-disk bytes again immediately before explicit handoff.
	digest, e := hashFile(result.Path)
	if e != nil || !strings.EqualFold(digest, result.Release.SHA256) {
		os.RemoveAll(result.Dir)
		message("Контрольная сумма установщика изменилась. Запуск отменён.", 0x10)
		return
	}
	cmd := exec.Command(result.Path, "--self-update", filepath.Dir(exe), strconv.Itoa(os.Getpid()), result.Release.Version)
	cmd.Dir = filepath.Dir(exe)
	if e = cmd.Start(); e != nil {
		os.RemoveAll(result.Dir)
		message(fmt.Sprintf("Не удалось запустить установщик: %v", e), 0x10)
		return
	}
	_ = cmd.Process.Release()
	user.NewProc("DestroyWindow").Call(hwnd)
}
