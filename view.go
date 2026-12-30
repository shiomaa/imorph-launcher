package main

import (
	"fmt"
	"path/filepath"
	"strings"
)

// Presentation is deliberately independent of Windows and network I/O.
type View struct {
	Title, Body, Button, Action, Tone string
	Site, Discord, ManualFile         bool
}

func viewFor(game, registeredGame, morph string, valid, allowed, siteOK, siteHasGame, archiveFound bool) View {
	if game == "" {
		return View{"Игра не найдена", "Расположение выбранной версии WoW не определено.", "Найти WoW", "wow", "error", false, false, false}
	}
	if archiveFound {
		return View{"Найден архив обновления", "Найден архив для этой версии игры. Перед установкой выполняется проверка.", "Установить обновление", "found", "update", false, !siteHasGame, true}
	}
	if allowed {
		return View{"Готов к запуску", "Версия совместима по данным проверки. Файлы проверены.", "Запустить iMorph", "launch", "ready", false, false, false}
	}
	if siteHasGame {
		if morph == "" {
			return View{"iMorph не установлен", "На сайте доступен совместимый архив.", "Скачать iMorph", "site", "update", false, false, true}
		}
		if registeredGame != game {
			return View{"Доступно обновление", "На сайте доступна версия iMorph для текущей сборки WoW.", "Скачать обновление", "site", "update", false, false, true}
		}
		if !valid {
			return View{"Требуется восстановление", "Файлы отсутствуют или изменились. Доступен совместимый архив для восстановления.", "Скачать iMorph", "site", "error", false, false, true}
		}
		return View{"Доступно обновление", "Установленная версия не подтверждена сайтом. Доступен подходящий архив.", "Скачать обновление", "site", "update", false, false, true}
	}
	if !siteOK {
		title:="Совместимость не подтверждена"
		if morph==""{title="iMorph не установлен"}else if registeredGame!=game{title="Версия iMorph устарела"}else if !valid{title="Требуется восстановление"}
		return View{title,"Сайт недоступен. Наличие совместимой версии пока неизвестно.","Повторить проверку сайта","refresh","neutral",true,true,true}
	}
	return View{"Ожидается обновление", "Совместимая версия не найдена на сайте. Релизы в Discord доступны отдельно.", "Проверить наличие версии", "refresh", "wait", false, true, true}
}

type gameRunView struct { Label, Title string; Ready bool }

func classifyGamePaths(paths []string, selected string, verified bool) gameRunView {
	if !verified { return gameRunView{"Не удалось определить","Не удалось определить клиент",false} }
	if len(paths)==0 { return gameRunView{"Не запущен","Ожидание запуска игры",false} }
	if len(paths)>1 { return gameRunView{fmt.Sprintf(launcherText("Запущено: %d"),len(paths)),"Запущено несколько клиентов",false} }
	if selected=="" || !strings.EqualFold(filepath.Clean(paths[0]),filepath.Clean(selected)) { return gameRunView{"Не запущен · другой клиент","Выбранный клиент не запущен",false} }
	return gameRunView{"Запущен","Готов к запуску",true}
}

func localMorphState(game,registered,morph string,valid,allowed bool)string{
 if morph==""{return "Не установлен"}
 if game!=""&&registered!=game{return "Устарел"}
 if !valid{return "Файлы не проверены"}
 if allowed{return "Совместим"}
 return "Не подтверждён"
}

func updateSummary(action,game,morph string,siteOK,siteHasGame bool)(string,string){
	if game==""{return "Сборка не определена","wait"}
	if !siteOK{return "Не удалось проверить","wait"}
	switch action{
	case "launch":return "Не требуется","ready"
	case "addon":return "Требуется подготовка","update"
	case "register","details":return "Требуется проверка файлов","wait"
	case "found":return "Найден локальный архив","update"
	case "manualLink":return "Нужна ссылка на архив","wait"
	case "download","site":if morph==""{return "Доступна установка","update"};return "Доступно","update"
	}
	if !siteHasGame{return "Ожидается новая версия","wait"}
	return "Не подтверждено","wait"
}

func reusedEditionView(v View, installed, selected string) View {
	switch v.Action {
	case "launch":
		v.Button=fmt.Sprintf(localized("Запустить %s", "Launch %s"), installed)
		v.Body=fmt.Sprintf(localized("%s уже установлен. Повторная загрузка %s не требуется.", "%s is already installed. No need to download %s again."), installed, selected)
	case "addon":
		v.Body=fmt.Sprintf(localized("%s уже установлен. Все необходимые файлы скачаны.", "%s is already installed. All required files have been downloaded."), installed)
	}
	return v
}

type launchPresence struct{
	Title, Body, Button, Morph string
	Enabled, Warning, MorphWarning bool
}
func launchPresenceView(game gameRunView,morph,body,button,local string)launchPresence{
	v:=launchPresence{Title:game.Title,Body:body,Button:button,Morph:local,Enabled:game.Ready,Warning:!game.Ready}
	if !game.Ready{return v}
	switch morph{
	case "loaded":
		v.Title="iMorph уже запущен"
		v.Body="Модуль iMorph уже загружен в выбранный клиент WoW."
		v.Button="iMorph запущен"
		v.Morph="Загружен"
		v.Enabled=false
	case "unknown":
		v.Body="Совместимость проверена. Состояние запуска не определено."
		v.Morph="Запуск не проверен"
		v.MorphWarning=true
	}
	return v
}

func addonPreparationView()View{
	return View{"Требуется подготовка iMorph","Все необходимые файлы уже скачаны.","Подготовить iMorph","addon","update",false,false,false}
}
func preparationPresenceView(verified bool, running int, body string)(View,bool){
	v:=addonPreparationView()
	if body!=""{v.Body=body}
	if !verified{
		v.Title="Не удалось проверить запуск игры"
		v.Body="Подготовка доступна после подтверждения, что WoW закрыт."
		v.Tone="wait"
		return v,false
	}
	if running>0{
		v.Title="Ожидание закрытия игры"
		v.Body="Для подготовки iMorph необходимо закрыть все окна WoW."
		v.Tone="wait"
		return v,false
	}
	return v,true
}

// Plain-language summary intentionally excludes paths, hashes and artwork.
type detailsSummary struct{
	Game, Build, Selected, Effective, Installed, Latest, Source, Checked, Registered, Action string
	Count int
	SiteOK bool
	Valid, Compatible, AddonKnown, AddonNeedsWork, AddonError bool
}
type detailStatus struct{Title,Body,Tone,Icon string}
func(d detailsSummary) status()detailStatus{
	switch{
	case d.Build=="":
		return detailStatus{"Игра не найдена",launcherText("Сборка выбранного WoW не определена."),"wait","info"}
	case d.Installed=="":
		body:="iMorph ещё не установлен."
		if !d.SiteOK{body="Не удалось проверить наличие версии на сайте."}
		return detailStatus{"iMorph не установлен",body,"wait","download"}
	case d.Count==0:
		return detailStatus{"Нужна проверка файлов","Нет сохранённых данных для полной проверки.","wait","info"}
	case !d.Valid:
		return detailStatus{"Требуется восстановление","Не все файлы прошли проверку целостности.","error","info"}
	case d.Action=="found":
		return detailStatus{"Найден архив обновления","Архив будет проверен перед установкой.","update","archive"}
	case d.Compatible&&d.AddonError:
		return detailStatus{"Не удалось подготовить iMorph","Причина ошибки доступна в диагностике.","error","info"}
	case d.Compatible&&d.AddonNeedsWork:
		return detailStatus{"Требуется подготовка iMorph","Все необходимые файлы уже скачаны.","update","archive"}
	case d.Compatible&&d.SiteOK:
		return detailStatus{"Версия совместима","Обновление не требуется.","ready","check"}
	case d.Compatible:
		return detailStatus{"Совместимость подтверждена","Наличие обновления на сайте не проверено.","wait","info"}
	case !d.SiteOK:
		return detailStatus{"Проверка не завершена","Не удалось получить данные с сайта iMorph.","wait","info"}
	case d.Latest=="Не опубликована":
		return detailStatus{"Ожидается обновление","Совместимая версия пока не найдена на сайте.","wait","info"}
	case d.Latest!=""&&versionGreater(d.Latest,d.Installed):
		return detailStatus{"Доступно обновление","Опубликована новая версия для этой сборки.","update","download"}
	default:
		return detailStatus{"Совместимость не подтверждена","Проверь доступную версию и файлы.","wait","info"}
	}
}
func(d detailsSummary) variant()string{
	if d.Effective!=""&&d.Effective!=d.Selected{return fmt.Sprintf(localized("%s (выбран %s)", "%s (%s selected)"),d.Effective,d.Selected)}
	return detailValue(d.Selected)
}
func detailValue(s string)string{if s==""{return "Не определено"};return s}
func(d detailsSummary) integrity()(string,string){
	if d.Count==0{return "Нет данных","wait"}
	if d.Valid{return fmt.Sprintf(launcherText("Проверено %d из %d"),d.Count,d.Count),"ready"}
	return "Проверка не пройдена","error"
}
func(d detailsSummary) readiness()(string,string){
	switch{
	case d.Installed=="":return "Не установлен","wait"
	case d.Count==0:return "Нужна проверка","wait"
	case !d.Valid:return "Нужно восстановление","error"
	case d.AddonError:return "Ошибка подготовки","error"
	case d.AddonNeedsWork:return "Нужна подготовка","update"
	case d.Compatible&&d.Action!="found"&&d.SiteOK:return "Готов","ready"
	case d.Compatible&&d.Action!="found":return "Версия проверена","wait"
	case d.Valid&&d.SiteOK&&(d.Action=="download"||d.Action=="site"||d.Action=="found"):return "Нужна установка","update"
	default:return "Не подтверждён","wait"
	}
}
func(d detailsSummary) text()string{
	status:=d.status()
	files,_:=d.integrity()
	prep,_:=d.readiness()
	installed:=d.Installed;if installed==""{installed="Не установлен"}
	return strings.Join([]string{
		launcherText(status.Title),launcherText(status.Body),"",
		"World of Warcraft",
		launcherText("Версия игры")+": "+launcherText(detailValue(d.Game)),
		launcherText("Сборка")+": "+launcherText(detailValue(d.Build)),"",
		"iMorph · "+d.variant(),
		launcherText("Установленная версия")+": "+launcherText(installed),
		launcherText("Доступная версия")+": "+launcherText(detailValue(d.Latest)),
		launcherText("Целостность файлов")+": "+launcherText(files),
		launcherText("Состояние iMorph")+": "+launcherText(prep),"",
		launcherText("Источник обновлений")+": imorph.dev",
		launcherText("Последняя проверка")+": "+launcherText(detailValue(d.Checked)),
	},"\r\n")
}
func detailsReleaseLabel(game string,releases []Release,siteOK bool)string{
	if game==""{return "Сборка не определена"}
	if !siteOK{return "Не удалось проверить"}
	if !hasGame(releases,game){return "Не опубликована"}
	return bestRelease(releases,game).Morph
}
