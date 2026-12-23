# Development roadmap

## Baseline — 0.12
- [x] Repository and README created.
- [ ] Import the existing source and verify CI.
- [ ] Keep existing user settings, archives and installation paths compatible.

## 0.13 — Fluent Gaming
- [ ] Main screen and Settings only; no duplicate installation page.
- [ ] One contextual primary action: install, update, launch, repair or recheck.
- [ ] Alternative MEGA and ZIP sources under an expandable menu; direct site reinstall remains available.
- [ ] Distinguish no compatible release from network failure. Offer Discord releases when an update is pending.
- [ ] Display the selected game's running state separately from installed iMorph compatibility.
- [ ] Use neutral Russian status wording, labeled controls, crisp vector icons and adaptive layout; no blanket scaling.
- [ ] Save window size and position; keep background work stopped after closure.
- [ ] Use game-specific colors and only properly licensed or user-local game icons.

## Self-update
- [ ] Build/test on GitHub Actions without publishing automatically.
- [ ] Publish only launcher-owned artifacts through GitHub Releases.
- [ ] Provision the Ed25519 trust anchor independently of the download. Never commit the private key.
- [ ] Test invalid signatures, corrupted downloads, interrupted updates, same/older releases and successful restart in Windows.

## Release gate
A version is not stable until installation, update, recovery, game selection and the Windows UI have been tested. Compatibility metadata does not guarantee operation in-game. No original iMorph binaries or credentials are distributed here.
