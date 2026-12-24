# Windows beta smoke test

Test the published 0.12 installer from the release page on Windows x64. Keep the existing working installation intact; use a separate launcher directory when possible. A different launcher directory does not isolate shared settings or game add-on paths. Back up existing settings and files before changing them. Do not remove WoW files or test against a live game account merely to validate the launcher UI.

## 0.12 baseline
- [ ] Verify the installer SHA-256 against the release checksum file.
- [ ] Setup opens and permits selecting the installation directory.
- [ ] The launcher opens after installation; note any error or Windows warning without bypassing security protections.
- [ ] The existing game and variant selection are displayed correctly.
- [ ] The Settings page opens and returns to the main page.
- [ ] Resize and maximize the window; record clipped, overlapping or blurry controls.
- [ ] Close and reopen the launcher; record any unexpected setting changes.

Record Windows version, display resolution/scaling, launcher version, expected and actual behavior, and screenshots. Hide personal paths and account information in public reports.

## 0.13 acceptance (planned)
- [ ] Main screen and Settings only; one contextual primary action.
- [ ] Independent game-running and compatibility indicators.
- [ ] Clearly distinct incompatible/no available release, network error, missing files, repair and ready states.
- [ ] Contextual alternate installation sources and reinstall without duplicated main navigation.
- [ ] Adaptive navigation and readable text at minimum window size and high DPI.
- [ ] Remember window placement; no persistent background service.
- [ ] Do not claim a successful launch based solely on matching version metadata.

Automated CI cross-compilation is not a substitute for Windows runtime validation.
