<div align="center">

# iMorph Launcher

A lightweight Windows manager for iMorph and World of Warcraft.

![Windows x64](https://img.shields.io/badge/Windows-x64-4078C0?style=flat-square)
![Beta 0.12](https://img.shields.io/badge/Version-0.12%20Beta-7952B3?style=flat-square)
[![Build](https://github.com/shiomaa/imorph-launcher/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/shiomaa/imorph-launcher/actions/workflows/ci.yml)

**[Download 0.12 Beta — Windows x64](https://github.com/shiomaa/imorph-launcher/releases/tag/v0.12-beta) · [All releases](https://github.com/shiomaa/imorph-launcher/releases) · [Changelog](CHANGELOG.md) · [Roadmap](ROADMAP.md) · [Report a bug](https://github.com/shiomaa/imorph-launcher/issues)**

</div>

## Overview

Manage game profiles, check iMorph compatibility, install or update files, and launch your existing iMorph installation from a native Windows interface.

> [!IMPORTANT]
> This is beta software. The automated test and Windows x64 cross-compilation pipeline has passed, but complete Windows runtime and in-game validation is pending. The launcher does not include original iMorph binaries.

## Features

| Feature | Description |
| :--- | :--- |
| Game profiles | Separate configuration and files for six supported profile types |
| Variants | Base, Net and Menu selection; feature descriptions remain preliminary |
| Compatibility | Version and archive checks before installation |
| Installation sources | Supported public MEGA links and local ZIP archives |
| Add-on management | Install and update the in-game add-on with backups |
| Native interface | No persistent background service |

### Game profiles

Retail / Midnight · Forever · Mists of Pandaria Classic · Burning Crusade Anniversary · Classic Era · Classic Titan Reforged

A listed profile is not a guarantee that an upstream iMorph build is available for that client.

## Download and installation

**[Download the 0.12 Beta installer](https://github.com/shiomaa/imorph-launcher/releases/download/v0.12-beta/iMorphLauncher_Setup_0.12.exe)** · [Release notes and checksums](https://github.com/shiomaa/imorph-launcher/releases/tag/v0.12-beta)

1. Open [Releases](https://github.com/shiomaa/imorph-launcher/releases) and choose a published beta.
2. Download the Windows x64 setup executable from its **Assets** section (not the source-code ZIP).
3. Compare the downloaded file's SHA-256 with the provided checksum file if available.
4. Run setup, select an installation folder, then configure the game and iMorph profile in the launcher.

The [first successful development build](https://github.com/shiomaa/imorph-launcher/actions/runs/51234731640) is available under **Artifacts** to signed-in GitHub users.

The beta installer is not Authenticode-signed. Windows may show a reputation warning. Do not ignore security warnings or run a file whose origin or integrity you cannot verify.

## What's next

- **0.13 — Fluent Gaming:** simplified home screen, clearer status messages, adaptive navigation and game-running detection.
- **Signed launcher updates:** a dedicated GitHub release channel, trusted update verification and Windows end-to-end testing.

These are planned changes. The current public development baseline is 0.12; launcher self-update hosting and signing are not active.

## Feedback

Please use [Issues](https://github.com/shiomaa/imorph-launcher/issues) and include the launcher version, game profile, iMorph variant, steps to reproduce, expected result and actual result. Remove personal data and credentials from screenshots or logs.

## Для русскоязычных пользователей

iMorph Launcher — неофициальная программа для установки, обновления и проверки совместимости iMorph. Скачать установщик можно в разделе [Releases](https://github.com/shiomaa/imorph-launcher/releases). Текущая версия — Beta 0.12. Автообновление самого лаунчера пока не подключено.

## Development

Requires Go 1.23.2 and Python 3 for the current build script.

```sh
python3 build.py --test-only
python3 build.py
```

The build produces Windows x64 binaries and SHA-256 checksums in `dist/`. GitHub Actions runs the same script and uploads development artifacts; it does not automatically publish or sign releases.

See [build and release documentation](docs/build-and-release.txt) for details.

## Disclaimer

This independent project is not affiliated with Blizzard Entertainment or the iMorph developers. Use of iMorph may violate game rules and carry account risks. Compatibility checks cannot guarantee in-game operation. No original iMorph binaries, personal configuration files or private signing keys are distributed here.

No source license has been selected yet. Public visibility alone does not grant permission to redistribute source or third-party assets.
