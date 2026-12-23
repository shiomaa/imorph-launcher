# iMorph Launcher

Unofficial Windows installation and update manager for iMorph and World of Warcraft.

**Current development baseline: Beta 0.12.** This project is in testing; compatibility checks do not guarantee successful operation in-game.

## Features

- Game profiles for Retail, Forever, Mists of Pandaria Classic, Burning Crusade Anniversary, Classic Era and Classic Titan Reforged.
- Base, Net and Menu profile selection, with separate registration and files for game profiles.
- Version and archive checks, downloads from supported public MEGA links, and local ZIP installation.
- In-game add-on installation and updating with backups.
- Native Windows interface with no persistent background service.
- Foundation for signed launcher updates; the public update channel is not configured yet.

## Installation and releases

The project is currently a development preview. Published installers, when available, will appear under [Releases](https://github.com/shiomaa/imorph-launcher/releases). The launcher does not bundle or redistribute original iMorph binaries.

## Development

Run `python3 build.py` with Go 1.23.2 and Python 3 to run the portable test suite and build the Windows x64 launcher and installer into `dist/`. GitHub Actions uses the same script and stores development builds as workflow artifacts. It does not publish releases or sign updates.

The launcher and setup are written in Go for Windows x64. See [build and release notes](docs/build-and-release.txt) for explicit build commands, test commands, and signing prerequisites. The setup embeds a locally built and compressed launcher executable, which is not committed to source control.

See the [roadmap](ROADMAP.md) for planned changes.

## Important limitations

- Windows runtime testing and the complete hosted self-update flow remain incomplete.
- The Base, Net and Menu descriptions are preliminary.
- iMorph is third-party software and is not affiliated with or endorsed by Blizzard Entertainment. Its use may violate game rules and carry account risks.
- Do not publish private signing keys, account credentials, personal configuration files or original iMorph binaries.

No license has been selected yet. This repository does not grant a general license to redistribute the source or third-party assets.
