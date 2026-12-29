<div align="center">

# iMorph Launcher

**A lightweight, native Windows manager for iMorph and World of Warcraft.**

![Windows x64](https://img.shields.io/badge/Windows-x64-4078C0?style=flat-square)
[![Beta release](https://img.shields.io/github/v/release/shiomaa/imorph-launcher?include_prereleases&style=flat-square&color=7952B3)](https://github.com/shiomaa/imorph-launcher/releases)
[![Build](https://github.com/shiomaa/imorph-launcher/actions/workflows/ci.yml/badge.svg?branch=develop)](https://github.com/shiomaa/imorph-launcher/actions/workflows/ci.yml?query=branch%3Adevelop)

**[Download — Windows x64](https://github.com/shiomaa/imorph-launcher/releases) · [Changelog](https://github.com/shiomaa/imorph-launcher/blob/develop/CHANGELOG.md) · [Road to 1.0](https://github.com/shiomaa/imorph-launcher/blob/develop/docs/RELEASE_CHECKLIST.md) · [Report an issue](https://github.com/shiomaa/imorph-launcher/issues)**

[Русский](#русский) · [English](#overview)

</div>

## Overview

iMorph Launcher brings installation, updates, compatibility checks and game profiles into a compact native Windows interface. It is designed to minimize manual file management and avoid resident background services.

**Current status: public beta.** Development is focused on stability and release readiness rather than new cosmetic features.

## Screenshots

<div align="center">
  <img src="docs/retail-main.png" alt="Retail / Midnight — ready to launch" width="860">
  <p><em>Retail / Midnight — compatibility and launch status</em></p>
  <img src="docs/retail-settings.png" alt="Launcher settings" width="860">
  <p><em>Settings — appearance, maintenance and launcher updates</em></p>
</div>

<details>
<summary>More game profiles — Forever and Mists of Pandaria</summary>

| Forever | Mists of Pandaria Classic |
| :---: | :---: |
| <img src="docs/forever-check.png" alt="Forever — compatibility check" width="420"> | <img src="docs/mop-profile.png" alt="Mists of Pandaria — game not found" width="420"> |

</details>

*Screenshots from Beta 0.16.2 (Russian interface), illustrating the current design. The displayed version and status are examples.*

## Features

| Feature | Description |
| :--- | :--- |
| Compatibility checks | Compare the installed WoW build, release metadata and registered file hashes. |
| Profile management | Separate game and edition settings for Base, Net and Menu. |
| Installation and updates | Release discovery from imorph.dev, supported public MEGA links and local ZIP archives. |
| Addon management | Prepare the recognized iMorph addon for the selected game; unrelated addons and WTF are not targeted. |
| Recovery copies | Remove temporary copies only after verified success and exact matching of known package contents. Preserve unknown, modified and historical data. |
| Launcher updates | Check for published GitHub releases at startup and in Settings. Installation requires confirmation. |
| Native UI | Dark interface, thematic or custom backgrounds, built-in item-slot reference and copyable diagnostics. |
| Lightweight design | No resident updater or permanent background service. |

### Game profiles

Retail / Midnight · Forever · Mists of Pandaria Classic · Burning Crusade Anniversary · Classic Era · Classic Titan Reforged.

The presence of a profile does not guarantee availability of a compatible upstream release. Editions and client combinations still require real-world testing.

## Download and installation

1. Open [Releases](https://github.com/shiomaa/imorph-launcher/releases) and select the newest published beta.
2. In **Assets**, download `iMorphLauncher_Setup_<version>.exe` (not the source-code archive).
3. Compare its SHA-256 with the corresponding entry in `SHA256SUMS.txt`.
4. Run setup, select an installation folder and choose the game and iMorph variant in the launcher.

The installer is not Authenticode-signed. Windows may display a reputation warning. Do not ignore security warnings or run a file whose origin or integrity cannot be verified.

### Updates and storage

Launcher updates are available in Settings. The default update channel uses published GitHub releases and checks downloaded bytes against the release metadata; it is not an independent digital signature.

By default, launcher data is stored in `C:\GamingTools`. New iMorph installations use `Profiles/<game>/<edition>/iMorph`. A verified legacy Retail Base installation may be migrated with originals preserved in Backup. Existing historical backups are not automatically deleted.

## Known limitations

- Compatibility and file integrity checks cannot guarantee in-game operation.
- Multiple simultaneously running WoW clients can require manual resolution.
- Network or upstream release availability may affect automatic downloads.
- Automatic recovery from a power loss or process crash during installation is not implemented.
- Full coverage across Windows configurations, game clients and real patch cycles is still pending. No zero-FPS-impact claim is made.

## Feedback

Use [Issues](https://github.com/shiomaa/imorph-launcher/issues) to report bugs. Include the launcher version, game profile, iMorph variant, steps to reproduce, expected and actual behavior. The **Details → Diagnostics → Copy** action provides useful technical information. Remove personal paths, account information and credentials before posting.

## Русский

**iMorph Launcher** — лёгкая неофициальная программа для Windows, объединяющая установку, обновление и проверку совместимости iMorph в одном интерфейсе.

- Поддержка профилей Retail, Forever и четырёх вариантов Classic; выбор Base, Net и Menu.
- Проверка сборки WoW, установка из поддерживаемых источников, подготовка аддона.
- Самообновление лаунчера, тематические и пользовательские фоны, памятка и диагностика.
- Нет постоянно работающей фоновой службы. Проверенные временные копии удаляются после успешной установки; неизвестные и изменённые файлы сохраняются.

**[Скачать установщик](https://github.com/shiomaa/imorph-launcher/releases)** — выбери последнюю опубликованную Beta и скачай Setup EXE из раздела Assets. Установщик не имеет цифровой подписи. Проверяй источник и контрольную сумму файла.

Проект пока в бета-тестировании. Основная задача перед 1.0 — надёжность, восстановление после ошибок, безопасность обновлений и проверка на реальных клиентах WoW.

Если возникла ошибка, открой «Подробнее → Диагностика → Копировать» и приложи очищенный от личных данных текст к [сообщению об ошибке](https://github.com/shiomaa/imorph-launcher/issues).

## Development

Current development source: [develop branch](https://github.com/shiomaa/imorph-launcher/tree/develop). The default branch may contain an older source baseline; use the corresponding release tag when reproducing a published build.

Build requirements: Go 1.23.2, Python 3 and GNU windres (for example, the Ubuntu package `binutils-mingw-w64-x86-64`).

```sh
python3 build.py --test-only
python3 build.py
```

The build produces Windows x64 executables and SHA-256 checksums in `dist/`. CI includes portable tests, Windows version checks and release-specific smoke tests. See the [release checklist](https://github.com/shiomaa/imorph-launcher/blob/develop/docs/RELEASE_CHECKLIST.md) and [update-channel notes](https://github.com/shiomaa/imorph-launcher/blob/develop/docs/update-channel.md).

## Disclaimer

This independent project is not affiliated with Blizzard Entertainment or the iMorph developers. Use of iMorph may violate game rules and carry account risks. Original iMorph binaries are not bundled in launcher releases. Game artwork and trademarks belong to their respective owners; redistribution permission has not been independently confirmed.

No source license has been selected yet. Public visibility alone does not grant permission to redistribute source or third-party assets.
