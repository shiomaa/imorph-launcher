package main

// Presentation is deliberately independent of Windows and network I/O.
type View struct {
	Title, Body, Button, Action, Tone string
	Site, Discord, ManualFile         bool
}

func viewFor(game, registeredGame, morph string, valid, allowed, siteOK, siteHasGame, archiveFound bool) View {
	if game == "" {
		return View{"Не найдена игра", "Укажи расположение выбранной версии WoW.", "Найти WoW", "wow", "error", false, false, false}
	}
	if archiveFound {
		return View{"Найден архив обновления", "В загрузках есть архив для этой версии игры. Проверь его перед установкой.", "Установить обновление", "found", "update", false, !siteHasGame, true}
	}
	if allowed {
		return View{"Готов к запуску", "Заявленная версия совпадает. Файлы проверены.", "Запустить iMorph", "launch", "ready", false, false, false}
	}
	if siteHasGame {
		if morph == "" {
			return View{"Настроим iMorph", "Скачай официальный архив iMorph и установи его.", "Скачать iMorph", "site", "update", false, false, true}
		}
		if registeredGame != game {
			return View{"Доступно обновление", "WoW обновился. Скачай подходящую версию iMorph.", "Скачать обновление", "site", "update", false, false, true}
		}
		if !valid {
			return View{"Проверь файлы iMorph", "Файлы отсутствуют или изменились. Скачай совместимую версию заново.", "Скачать iMorph", "site", "error", false, false, true}
		}
		return View{"Доступно обновление", "Установленная версия не подтверждена сайтом. Скачай подходящий архив.", "Скачать обновление", "site", "update", false, false, true}
	}
	if !siteOK {
		return View{"Не удалось проверить", "Сайт не подтвердил версию. Повтори проверку или посмотри релизы в Discord.", "Повторить проверку", "refresh", "neutral", true, true, true}
	}
	return View{"Ожидается обновление", "На сайте пока нет версии iMorph для твоей игры. Проверь релизы в Discord.", "Проверить обновления", "refresh", "wait", false, true, true}
}
