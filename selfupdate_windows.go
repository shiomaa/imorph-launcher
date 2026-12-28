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
var availableLauncher launcherRelease
var passiveChecking bool
var launcherCheckDone bool
var launcherCheckErr error
var passiveUpdates = make(chan launcherUpdateResult,1)

func readLauncherRelease() (launcherRelease,error) {
	ctx,cancel:=context.WithTimeout(context.Background(),20*time.Second)
	defer cancel()
	raw,e:=os.ReadFile(launcherUpdateConfigPath)
	if errors.Is(e,os.ErrNotExist) {return fetchGitHubRelease(ctx,updateHTTP())}
	var cfg updateConfig
	if e!=nil || len(raw)>8192 || json.Unmarshal(raw,&cfg)!=nil {
		return launcherRelease{},errors.New("Не удалось прочитать настройки подписанного канала обновлений")
	}
	if _,e=validateUpdateConfig(cfg);e!=nil{return launcherRelease{},e}
	return fetchLauncherRelease(ctx,updateHTTP(),cfg,time.Now())
}
func startPassiveUpdate(){
	if passiveChecking || launcherBusy {return}
	passiveChecking=true
	updateLauncherControls()
	window:=hwnd
	go func(){
		r,e:=readLauncherRelease()
		passiveUpdates<-launcherUpdateResult{Release:r,Err:e}
		user.NewProc("PostMessageW").Call(window,0x8011,0,0)
	}()
}
func finishPassiveUpdate(){
	var result launcherUpdateResult
	select {case result=<-passiveUpdates:default:return}
	passiveChecking=false
	if launcherBusy {return}
	applyLauncherCheck(result)
	updateLauncherControls()
}
func checkLauncherUpdate(){
	if launcherBusy || downloading {return}
	launcherUpdateBusy(true,"Проверка обновления…")
	window:=hwnd
	go func(){
		r,e:=readLauncherRelease()
		launcherUpdates<-launcherUpdateResult{Release:r,Err:e}
		user.NewProc("PostMessageW").Call(window,0x8010,0,0)
	}()
}
func finishLauncherUpdate() {
	var result launcherUpdateResult
	select {
	case result = <-launcherUpdates:
	default:
		return
	}
	launcherUpdateBusy(false, "Проверить обновления лаунчера")
	if !result.Download {applyLauncherCheck(result)}
	updateLauncherControls()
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
			message("Установлена актуальная версия лаунчера: "+launcherVersion, 0x40)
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

func applyLauncherCheck(result launcherUpdateResult){
	launcherCheckDone=true
	launcherCheckErr=result.Err
	availableLauncher=launcherRelease{}
	if result.Err==nil && newerLauncherVersion(result.Release.Version,launcherVersion){availableLauncher=result.Release}
}
func updateLauncherControls(){
	if launcherBusy{return}
	label,status:=launcherUpdatePresentation(launcherVersion,availableLauncher.Version,launcherCheckDone,launcherCheckErr!=nil,passiveChecking)
	setButton(selfUpdateBtn,label)
	textSet(launcherUpdateStatus,status)
	invalidate(launcherUpdateStatus)
}
