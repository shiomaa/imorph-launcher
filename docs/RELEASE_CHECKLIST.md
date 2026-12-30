# Road to 1.0

See [0.17.0 Beta release validation](RELEASE_VALIDATION_0.17.0.md) for the published candidate and public update check. The [RC audit](RC_AUDIT_0.17.0.md) records development checks and the remaining gates.

Design and scope freeze begins with the 0.16.0 beta after the details dialog is accepted on a real PC. Changes after that should address reproducible defects, reliability, safety, documentation or accessibility; no new cosmetic features unless needed to fix a problem.

## 1. Baseline acceptance
- Verify the new Details and Diagnostics screens in success, update, no-network, unpublished release, missing game, preparation and damaged-file states.
- Check keyboard navigation, copying diagnostics, source link, text fit and focus. Test 1920x1080 and 2560x1440 at 100%, 125%, 150% scaling; also check a small 1366x768 workspace and a different DPI monitor.
- Record launcher version, game/profile, selected and effective edition, steps, expected vs actual, and sanitized diagnostics for each defect.

## 2. Functional and recovery matrix
- Clean install and existing install; all six supported game profiles where a legitimate test client is available. Cover Base/Net/Menu upgrade, compatible cached expanded edition reuse, explicit ZIP installation, and no cross-profile reuse.
- Exercise absent game, closed game, multiple game processes, already-loaded status, mismatched build, missing or corrupted files, conflict between recognized addon directories, unknown directory, changed or invalid archive, unavailable site, network interruption, cancellation and retry.
- Verify that failure does not silently report success or remove unrelated addons, WTF or user preferences. Test backups and recovery with synthetic fixtures before real installations.
- Test actual launcher self-update from the immediately preceding release and clean installer; verify hashes, config preservation and failure recovery. Review update provenance and signing separately from the functional tests.

## 3. Performance
- Measure cold open/compatibility check and repeated edition/profile switch (median and slowest of 10 runs). Target cached switching around one second on the reference PC, not a guarantee.
- Record memory and CPU in foreground idle, minimized state, during a check/download, and after repeated navigation over at least 30 minutes. Confirm no surviving launcher process after closing; inspect for growth and unexpected network activity.
- Compare WoW frame times with launcher closed vs open/minimized under comparable conditions, without claiming FPS impact from a single Task Manager screenshot. Record the PC and measurement method.

## Localization (Russian and English)
- Treat localization as a separate pre-RC milestone after the high-priority stability fixes in [the audit](STABILITY_AUDIT_0.16.4.md).
- Fresh setup offers Русский / English before installation. Suggest the Windows UI language when supported, otherwise English; allow explicit override.
- Persist the selected language for the installed launcher. Preserve Russian for existing installations without an explicit preference, and never overwrite a stored language during self-update.
- Add a Language / Язык setting to the application. Apply to the entire interface, including dialogs, statuses, errors, item guide, diagnostics and progress text. Prefer immediate changes without restart if safely supported.
- Separate translation resources and stable internal status/error identifiers; never branch on translated display text. Keep version numbers, hashes, game/profile identifiers and paths language-neutral.
- Verify both languages with the fixed window, keyboard navigation, supported DPI scales, persistence, first launch and upgrade. No mixed-language UI except external/system-provided text and proper names. No network translation, external language service or additional resident process.
- Manual user acceptance: install with English, open Home and Settings, switch to Russian, restart and verify the preference persists. No real-game installation changes needed for this language check.

## 4. Release candidate
- Resolve all reproducible critical/high-severity defects and any data loss or false readiness. Publish an RC only after automated tests pass and live tests actually performed are documented.
- Collect feedback from a small group of voluntary testers on supported Windows systems. Include at least one real game patch/update cycle if feasible. Distinguish untested configurations from confirmed ones.
- Document install/uninstall, version selection, updates, backup location, known limitations (including multiple simultaneous clients), troubleshooting, and project affiliation. No original iMorph binaries should be included in launcher releases.
- Review installer Authenticode signing, update integrity/trust and third-party dependencies. If signing is not available, disclose it and assess the risk before stable distribution.

## 5. Stable 1.0
- Require passing CI, documented actual Windows tests, successful installation/update/recovery cases and no unresolved release-blocking issues.
- Tag and publish the exact tested binaries, checksums, release notes and known limitations. Maintain a rollback/recovery path. Do not mark an untested feature as verified.
