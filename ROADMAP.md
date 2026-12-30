# Development roadmap

## Current baseline — 0.16.4 Beta
- [x] Native Windows interface, separate game/edition profiles, installation/update management, artwork, diagnostics and item reference.
- [x] Published beta with passing release CI and Windows smoke tests.
- [x] Initial static stability/security review: [audit](docs/STABILITY_AUDIT_0.16.4.md).
- Keep the accepted UI and current working features unchanged unless a reproducible defect requires a change.

## 0.17.x — Stability and security
- [ ] Recoverable installation transactions and failure injection tests.
  - External installation and addon interruption recovery have Windows fixture coverage. Setup rollback covers post-replacement errors. Windows PE process-kill and abrupt VM shutdown tests passed after backup publication and after replacement before restart. Both scenarios also passed with a physical USB disconnect while setup was paused, using virtual NTFS images on the USB drive. Retrying the pre-replacement case cleared the staged executable and both runs preserved the backup and settings.
- [ ] Cross-process coordination for launcher and installer operations.
- [ ] Archive provenance and filesystem boundary hardening.
- [ ] Bounded input handling and responsive UI during slow operations.
- [ ] Runtime resource measurements and review of update trust.

## Pre-RC — Russian / English localization
- [x] Language choice in setup and application Settings, shared persistent preference.
- [x] English text for setup, launcher screens, dialogs, diagnostics, the item guide and launcher-generated errors. Stored values and action IDs are shared across languages.
- [ ] Verify language persistence across restart and upgrade, text fit and both language variants in Windows smoke tests.
  - Isolated Windows smoke tests covered the setup language selector, the launcher language dialog and persistence across a restart. Windows GDI measured Russian and English text at 100%, 125%, 150%, 175% and 200%.
  - Both locales passed visual and keyboard checks on two physical 2560x1440 monitors at their current 100% scale.
  - The unmodified published 0.16.4 executable completed the upgrade to 0.17.0 using a signed local HTTPS channel in isolated Windows PE and Debian/Wine guests. Windows PE also verified rejection of an invalid signature and an installer with a mismatched SHA-256, and checked that the restarted launcher used the saved English preference and channel.
  - In isolated Windows PE, the public GitHub channel upgraded the unmodified 0.16.3 executable to 0.16.4. The installed 0.16.4 then reported it was current. The public GitHub upgrade from 0.16.4 to 0.17.0 requires a published 0.17.0 asset.
- Language support is included in the local 0.17.0 Beta candidate. See the [release validation and public GitHub gate](docs/RELEASE_VALIDATION_0.17.0.md).

## 1.0 RC and stable
- [ ] Meet the [release checklist](docs/RELEASE_CHECKLIST.md), document limitations and collect practical Windows/game feedback.
- [ ] Review signing, update provenance and third-party asset rights.
- [ ] Publish exact tested binaries and checksums; do not imply untested compatibility or zero FPS impact.
