# iMorph Launcher 0.17.0 Beta

## Русский

- Добавлен английский интерфейс лаунчера и установщика. Язык можно сменить в настройках. При обновлении выбранный язык сохраняется, а у существующих установок без выбранного языка остаётся русский.
- Улучшена навигация с клавиатуры. Tab и Shift+Tab перемещают фокус, Enter активирует выбранную кнопку. После закрытия диалога фокус возвращается в лаунчер.
- Лаунчер умеет восстанавливать прерванные операции с пакетами и аддонами, когда состояние файлов однозначно. При конфликте или неожиданном изменении файлов он останавливается и сохраняет данные для диагностики.
- Установщик сохраняет предыдущий EXE в `C:\GamingTools\Backup\iMorphLauncher.previous.exe`. При повторном запуске он очищает свой временный EXE, оставшийся после прерванной установки. Настройки, выбранный язык и путь установки сохраняются при самообновлении.
- Усилены проверки входных файлов, архивов и путей. Лаунчер и установщик используют общую блокировку для операций с общей папкой данных.

**Файлы для Windows x64.** `iMorphLauncher_Setup_0.17.0.exe` — установщик, `iMorphLauncher.exe` — EXE лаунчера, `SHA256SUMS.txt` — контрольные суммы обоих файлов. Для ручного обновления закройте лаунчер и укажите прежнюю папку установки.

Это бета-версия. У обоих EXE нет подписи Authenticode. В комплект входит только лаунчер, без бинарных файлов iMorph. Проверки этой версии выполнялись без запуска WoW.

## English

- Added English to the launcher and setup. You can change the language in Settings. Updates preserve your choice. Existing installations with no saved preference continue to use Russian.
- Improved keyboard navigation. Tab and Shift+Tab move focus, Enter activates the focused button, and closing a dialog returns focus to the launcher.
- The launcher can recover interrupted package and addon operations when it can identify the file state. If it finds a conflict or unexpected changes, it stops and leaves the files available for diagnosis.
- Setup keeps the previous executable at `C:\GamingTools\Backup\iMorphLauncher.previous.exe`. Running setup again clears its temporary executable left by an interrupted installation. Launcher self-update preserves settings, language and the installation path.
- Strengthened validation of input files, archives and paths. The launcher and setup share a lock for operations that use the same data directory.

**Windows x64 files.** Use `iMorphLauncher_Setup_0.17.0.exe` to install, `iMorphLauncher.exe` for the standalone launcher executable, and `SHA256SUMS.txt` to verify both. For a manual upgrade, close the launcher and choose its existing installation folder.

This is a beta release. The executables are unsigned by Authenticode. This package contains the launcher only, with no iMorph binaries. Testing for this release did not run WoW.
