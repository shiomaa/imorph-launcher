# Development roadmap

## Current baseline — 0.16.4 Beta
- [x] Native Windows interface, separate game/edition profiles, installation/update management, artwork, diagnostics and item reference.
- [x] Published beta with passing release CI and Windows smoke tests.
- [x] Initial static stability/security review: [audit](docs/STABILITY_AUDIT_0.16.4.md).
- Keep the accepted UI and current working features unchanged unless a reproducible defect requires a change.

## 0.17.x — Stability and security
- [ ] Recoverable installation transactions and failure injection tests.
- [ ] Cross-process coordination for launcher and installer operations.
- [ ] Archive provenance and filesystem boundary hardening.
- [ ] Bounded input handling and responsive UI during slow operations.
- [ ] Runtime resource measurements and review of update trust.

## Pre-RC — Russian / English localization
- [ ] Language choice in setup and application Settings, shared persistent preference.
- [ ] Complete translation of UI, dialogs, diagnostics and user-facing errors; stable language-independent internal identifiers.
- [ ] Verify language persistence across restart and upgrade, text fit and both language variants in Windows smoke tests.
- Language milestone may be released as a separate beta after core stability work; no version number is committed yet.

## 1.0 RC and stable
- [ ] Meet the [release checklist](docs/RELEASE_CHECKLIST.md), document limitations and collect practical Windows/game feedback.
- [ ] Review signing, update provenance and third-party asset rights.
- [ ] Publish exact tested binaries and checksums; do not imply untested compatibility or zero FPS impact.
