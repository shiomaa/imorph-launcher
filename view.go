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
	if len(paths)>1 { return gameRunView{fmt.Sprintf("Запущено: %d",len(paths)),"Запущено несколько клиентов",false} }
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
		v.Button="Запустить "+installed
		v.Body=installed+" уже установлен. Повторная загрузка "+selected+" не требуется."
	case "addon":
		v.Body=installed+" уже установлен. Все необходимые файлы скачаны."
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
	Game, Build, Selected, Effective, Installed, Latest, Source, Checked, Registered string
	Count int
	Valid, Compatible, AddonKnown, AddonNeedsWork, AddonError bool
}
func(d detailsSummary) text()string{
	value:=func(s string)string{if s==""{return "Не определено"};return s}
	variant:=d.Selected
	if d.Effective!=""&&d.Effective!=d.Selected{variant=d.Effective+" (выбран "+d.Selected+")"}
	installed:=d.Installed
	if installed==""{installed="Не зарегистрирован"}
	files:="Проверка не пройдена"
	if d.Count==0{files="Нет данных для проверки"}else if d.Valid{files=fmt.Sprintf("%d из %d файлов совпадают",d.Count,d.Count)}
	addon:="Нет данных"
	if d.AddonError{addon="Не удалось проверить"}else if d.AddonNeedsWork{addon="Требуется подготовка iMorph"}else if d.AddonKnown{addon="В порядке"}
	status:="Совместимость не подтверждена"
	if d.Compatible{status="Версия совместима по данным проверки"}
	return strings.Join([]string{
		status,"",
		"World of Warcraft",
		"Версия игры: "+value(d.Game),
		"Сборка: "+value(d.Build),"",
		"iMorph",
		"Вариант: "+value(variant),
		"Установленная версия: "+installed,
		"Версия для этой сборки: "+value(d.Latest),
		"Целостность: "+files,
		"Игровые файлы: "+addon,"",
		"Обновления",
		"Источник проверки: imorph.dev",
		"Источник установки: "+value(d.Source),
		"Последняя проверка сайта: "+value(d.Checked),
		"Последняя регистрация файлов: "+value(d.Registered),
	},"\r\n")
}
func detailsReleaseLabel(game string,releases []Release,siteOK bool)string{
	if game==""{return "Сборка не определена"}
	if !siteOK{return "Не удалось проверить"}
	if !hasGame(releases,game){return "Не опубликована"}
	return bestRelease(releases,game).Morph
}
