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
var launcherPhase string
var launcherPercent int
var launcherCancel context.CancelFunc
var skipPassiveResult bool
var launcherUpdates = make(chan launcherUpdateResult, 1)

type launcherUpdateResult struct {
	Release   launcherRelease
	Path, Dir string
	Err       error
	Download  bool
	Handoff bool
}

// Keep the top-level window enabled, including its non-client controls.
func setLauncherPhase(phase,label string){
	launcherPhase=phase
	if phase=="download"{launcherTween=progressTween{}}
	launcherBusy=phase!=""
	setButton(selfUpdateBtn,label)
	for _,h:=range append(append([]uintptr{},settingsControls...),homeBtn,settingsBtn){
		if h==selfUpdateBtn{continue}
		if _,ok:=buttonLabels[h];!ok{continue}
		if launcherBusy{enable.Call(h,0)}else{enable.Call(h,1)}
	}
	if phase=="handoff"||phase=="cancelling"{enable.Call(selfUpdateBtn,0)}else{enable.Call(selfUpdateBtn,1)}
	invalidate(selfUpdateBtn)
}
func cancelLauncherOperation(){
	if launcherCancel==nil||(launcherPhase!="check"&&launcherPhase!="download"){return}
	launcherCancel()
	setLauncherPhase("cancelling","Отмена…")
	textSet(launcherUpdateStatus,"Завершение отмены обновления")
}
func launcherProgress(percent int){
	if launcherPhase!="download"||percent<=launcherPercent{return}
	launcherPercent=min(100,percent)
	animateLauncherProgress(launcherPercent)
	if launcherPercent==100{
		setButton(selfUpdateBtn,"Проверка установщика · 100%")
		textSet(launcherUpdateStatus,"Загрузка завершена · проверка SHA-256")
	}else{
		setButton(selfUpdateBtn,fmt.Sprintf(launcherText("Скачивание · %d%%  ·  Отмена"),launcherPercent))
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
	return readLauncherReleaseContext(ctx)
}
func readLauncherReleaseContext(ctx context.Context)(launcherRelease,error){
	raw,e:=os.ReadFile(launcherUpdateConfigPath)
	if errors.Is(e,os.ErrNotExist) {return fetchGitHubRelease(ctx,updateHTTP())}
	var cfg updateConfig
	if e!=nil || len(raw)>8192 || json.Unmarshal(raw,&cfg)!=nil {
		return launcherRelease{},errors.New(launcherText("Не удалось прочитать настройки подписанного канала обновлений"))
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
	if skipPassiveResult{skipPassiveResult=false;return}
	if launcherBusy {return}
	applyLauncherCheck(result)
	updateLauncherControls()
}
func checkLauncherUpdate(){
	if launcherBusy{cancelLauncherOperation();return}
	if downloading{return}
	if passiveChecking{skipPassiveResult=true}
	launcherPercent=0
	ctx,cancel:=context.WithTimeout(context.Background(),20*time.Second)
	launcherCancel=cancel
	setLauncherPhase("check","Проверка обновлений · Отмена")
	textSet(launcherUpdateStatus,"Проверка GitHub…")
	window:=hwnd
	go func(){
		defer cancel()
		r,e:=readLauncherReleaseContext(ctx)
		if ctx.Err()!=nil{e=ctx.Err()}
		launcherUpdates<-launcherUpdateResult{Release:r,Err:e}
		user.NewProc("PostMessageW").Call(window,0x8010,0,0)
	}()
}
func finishLauncherUpdate(){
	var result launcherUpdateResult
	select{case result=<-launcherUpdates:default:return}
	cancelled:=launcherPhase=="cancelling"||errors.Is(result.Err,context.Canceled)
	launcherCancel=nil
	if result.Handoff&&result.Err==nil{
		user.NewProc("DestroyWindow").Call(hwnd)
		return
	}
	if cancelled||result.Err!=nil{
		if result.Dir!=""{go os.RemoveAll(result.Dir)}
		setLauncherPhase("","Проверить обновления лаунчера")
		if !result.Download&&!result.Handoff&&!cancelled{applyLauncherCheck(result)}
		updateLauncherControls()
		if cancelled{textSet(launcherUpdateStatus,"Обновление отменено");return}
		stage:="Проверка GitHub"
		if result.Download{stage="Скачивание или проверка установщика"}
		if result.Handoff{stage="Запуск установщика"}
		textSet(launcherUpdateStatus,localized("Ошибка: ", "Error: ")+launcherText(stage))
		message(fmt.Sprintf(localized(
			"Не удалось обновить лаунчер.\r\n\r\nЭтап: %s\r\nВерсия: %s\r\n%s\r\n\r\nОфициальный установщик также доступен на странице Releases репозитория.",
			"Could not update the launcher.\r\n\r\nStep: %s\r\nVersion: %s\r\n%s\r\n\r\nThe official installer is also available on the repository's Releases page."),
			launcherText(stage), launcherVersion, result.Err.Error()),0x30)
		return
	}
	if !result.Download{
		setLauncherPhase("","Проверить обновления лаунчера")
		applyLauncherCheck(result)
		updateLauncherControls()
		r:=result.Release
		if !newerLauncherVersion(r.Version,launcherVersion){
			message(fmt.Sprintf(launcherText("Установлена актуальная версия лаунчера: %s"), launcherVersion),0x40)
			return
		}
		prompt := fmt.Sprintf(localized(
			"Обновить лаунчер до %s?\r\n\r\n%s\r\n\r\nНастройки, файлы игры и iMorph останутся на месте. Лаунчер перезапустится.",
			"Update the launcher to %s?\r\n\r\n%s\r\n\r\nThe launcher will restart. Settings, game files and iMorph files are preserved."),
			r.Version, r.Notes)
		if message(prompt,0x24)!=6{return}
		ctx,cancel:=context.WithTimeout(context.Background(),5*time.Minute)
		launcherCancel=cancel
		launcherPercent=0
		setLauncherPhase("download","Скачивание · 0%  ·  Отмена")
		textSet(launcherUpdateStatus,localized("Скачивание версии ", "Downloading version ")+r.Version)
		window:=hwnd
		go func(){
			defer cancel()
			dir,e:=os.MkdirTemp("","imorph-launcher-update-")
			path:=""
			if e==nil{
				for attempt:=0;attempt<2;attempt++{
					path,e=downloadLauncherInstallerProgress(ctx,updateHTTP(),r,dir,30*time.Second,func(percent int){
						user.NewProc("PostMessageW").Call(window,0x8014,uintptr(percent),0)
					})
					if e==nil||ctx.Err()!=nil||!retryableUpdateError(e)||attempt==1{break}
					user.NewProc("PostMessageW").Call(window,0x8015,0,0)
					select{case <-ctx.Done():case <-time.After(time.Second):}
					if ctx.Err()!=nil{break}
				}
			}
			if ctx.Err()!=nil{e=ctx.Err()}
			launcherUpdates<-launcherUpdateResult{Release:r,Path:path,Dir:dir,Err:e,Download:true}
			user.NewProc("PostMessageW").Call(window,0x8010,0,0)
		}()
		return
	}
	launcherPercent=100
	setLauncherPhase("handoff","Установка и перезапуск…")
	textSet(launcherUpdateStatus,"Установщик скачан · передача управления")
	window:=hwnd
	go func(){
		e:=startVerifiedInstaller(result)
		launcherUpdates<-launcherUpdateResult{Release:result.Release,Dir:result.Dir,Err:e,Handoff:true}
		user.NewProc("PostMessageW").Call(window,0x8010,0,0)
	}()
}
func startVerifiedInstaller(result launcherUpdateResult)error{
	exe,e:=os.Executable()
	if e!=nil||!strings.EqualFold(filepath.Base(exe),"iMorphLauncher.exe"){return errors.New(launcherText("Не удалось определить установленный iMorphLauncher.exe. Доступна ручная установка."))}
	// Recheck on-disk bytes immediately before handing off; do not block the UI.
	digest,e:=hashFile(result.Path)
	if e!=nil||!strings.EqualFold(digest,result.Release.SHA256){return errors.New(launcherText("Контрольная сумма установщика изменилась. Запуск отменён."))}
	cmd:=exec.Command(result.Path,"--self-update",filepath.Dir(exe),strconv.Itoa(os.Getpid()),result.Release.Version)
	cmd.Dir=filepath.Dir(exe)
	if e=cmd.Start();e!=nil{return fmt.Errorf(launcherText("Не удалось запустить установщик: %w"),e)}
	_ = cmd.Process.Release()
	return nil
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
