package main

import "fmt"

// Setup strings are resolved only at presentation and error construction.
// Window commands, installation paths and the handoff version stay invariant.
var setupEnglish = map[string]string{
	"iMorph Launcher — Мастер установки": "iMorph Launcher Setup",
	"Установка iMorph Launcher":          "Install iMorph Launcher",
	"Добро пожаловать в мастер установки Beta %s.\r\n\r\nМастер установит лаунчер в выбранную папку.\r\nСуществующие настройки и файлы iMorph останутся в C:\\GamingTools.\r\n\r\nПеред продолжением закройте старый лаунчер.": "Welcome to the Beta %s setup wizard.\r\n\r\nSetup installs the launcher in the folder you choose.\r\nExisting settings and iMorph files stay in C:\\GamingTools.\r\n\r\nClose the old launcher before continuing.",
	"Далее >":                    "Next >",
	"< Назад":                    "< Back",
	"Отмена":                     "Cancel",
	"Шаг 1 из 3  ·  Windows x64": "Step 1 of 3  ·  Windows x64",
	"Параметры установки":        "Installation options",
	"Выберите папку для программы и нужные ярлыки.\r\nДанные iMorph и настройки останутся в C:\\GamingTools.\r\nПри замене EXE сохраняется одна предыдущая копия в Backup.": "Choose the program folder and shortcuts.\r\niMorph data and settings stay in C:\\GamingTools.\r\nSetup keeps one previous executable in Backup.",
	"Установить": "Install",
	"Шаг 2 из 3  ·  Выберите папку и ярлыки": "Step 2 of 3  ·  Choose a folder and shortcuts",
	"Установка завершена":                    "Installation complete",
	"iMorph Launcher Beta %s установлен.\r\n\r\nПапка программы: %s\r\nДанные и настройки: C:\\GamingTools\r\n\r\nЗапустите лаунчер с нового ярлыка или из папки установки.": "iMorph Launcher Beta %s is installed.\r\n\r\nProgram folder: %s\r\nData and settings: C:\\GamingTools\r\n\r\nOpen the launcher from a shortcut or the program folder.",
	"Готово":                            "Finish",
	"Шаг 3 из 3  ·  Готово":             "Step 3 of 3  ·  Finish",
	"Папка установки лаунчера:":         "Launcher installation folder:",
	"Обзор...":                          "Browse...",
	"Создать ярлык на рабочем столе":    "Create a desktop shortcut",
	"Создать ярлык в меню «Пуск»":       "Create a Start menu shortcut",
	"Выберите папку установки лаунчера": "Choose the launcher installation folder",
	"Не удалось открыть выбор папки. Введите путь вручную.":                                   "Could not open the folder picker. Enter the path manually.",
	"Не удалось получить путь. Введите его вручную.":                                          "Could not read the selected path. Enter it manually.",
	"Укажите полный путь к обычной папке, например C:\\GamingTools":                           "Enter a full folder path, such as C:\\GamingTools",
	"Выберите папку, а не корень диска":                                                       "Choose a folder other than the drive root",
	"Установка файлов и создание ярлыков...":                                                  "Installing files and creating shortcuts...",
	"Установка не завершена.\r\n\r\n":                                                         "Installation did not complete.\r\n\r\n",
	"Файл лаунчера установлен, но не все ярлыки созданы. Можно повторить установку.\r\n\r\n":  "The launcher is installed, but some shortcuts could not be created. You can retry setup.\r\n\r\n",
	"Программа установлена, но путь не удалось запомнить: ":                                   "The launcher is installed, but the folder could not be saved: ",
	"Файл лаунчера установлен, но язык не удалось сохранить: ":                                "The launcher is installed, but the language could not be saved: ",
	"Контрольная сумма установочного файла не совпадает":                                      "The installer payload checksum does not match",
	"Не удалось создать %s: %w":                                                               "Could not create %s: %w",
	"Не удалось создать один или несколько ярлыков: %w":                                       "Could not create one or more shortcuts: %w",
	"Неверная версия или параметры самообновления":                                            "Invalid self-update version or arguments",
	"Неверный идентификатор процесса":                                                         "Invalid process ID",
	"Старый лаунчер не завершился. Повторите установку вручную":                               "The old launcher is still running. Run setup manually",
	"Не удалось проверить завершение старого лаунчера: %v":                                    "Could not verify that the old launcher stopped: %v",
	"Установленный лаунчер не найден":                                                         "The installed launcher could not be found",
	"Не удалось запустить новую версию: %w":                                                   "Could not start the new version: %w",
	"Самообновление не завершено.\r\n\r\n":                                                    "The launcher update did not complete.\r\n\r\n",
	"Недопустимый файл лаунчера: %s":                                                          "Invalid launcher file: %s",
	"Не удалось подтвердить служебную папку установщика: %s":                                  "Could not verify the setup staging folder: %s",
	"Файл лаунчера слишком большой: %s":                                                       "Launcher file is too large: %s",
	"Не удалось проверить подготовленный файл: %s":                                            "Could not verify the staged file: %s",
	"Недопустимый путь предыдущей версии: %s":                                                 "Invalid path to the previous version: %s",
	"Не удалось заменить лаунчер. Закрой старое окно iMorph Launcher и повтори установку. %w": "Could not replace the launcher. Close the old iMorph Launcher window and retry setup. %w",
	"Проверка установленного лаунчера не пройдена":                                            "The installed launcher failed verification",
	"%w\nВосстановление не удалось: %v\nПуть резервной копии: %s":                             "%w\nRecovery failed: %v\nBackup path: %s",
	"%w\nВосстановление не удалось: %v":                                                       "%w\nRecovery failed: %v",
	"%w\nПредыдущая версия восстановлена.":                                                    "%w\nThe previous version was restored.",
	"Файл лаунчера изменился: %s":                                                             "The launcher file changed: %s",
	"Резервная копия изменилась: %s":                                                          "The backup changed: %s",
	"Проверка восстановленного лаунчера не пройдена: %s":                                      "The restored launcher failed verification: %s",
}

func setupText(source string) string {
	if appLanguage == english {
		if text, ok := setupEnglish[source]; ok {
			return text
		}
	}
	return source
}

func setupWelcomeBody() string {
	return fmt.Sprintf(setupText("Добро пожаловать в мастер установки Beta %s.\r\n\r\nМастер установит лаунчер в выбранную папку.\r\nСуществующие настройки и файлы iMorph останутся в C:\\GamingTools.\r\n\r\nПеред продолжением закройте старый лаунчер."), launcherVersion)
}

func setupDoneBody(selectedDir string) string {
	return fmt.Sprintf(setupText("iMorph Launcher Beta %s установлен.\r\n\r\nПапка программы: %s\r\nДанные и настройки: C:\\GamingTools\r\n\r\nЗапустите лаунчер с нового ярлыка или из папки установки."), launcherVersion, selectedDir)
}

func setupOptionsBody() string {
	return setupText("Выберите папку для программы и нужные ярлыки.\r\nДанные iMorph и настройки останутся в C:\\GamingTools.\r\nПри замене EXE сохраняется одна предыдущая копия в Backup.")
}
