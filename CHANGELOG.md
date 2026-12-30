## 0.17.0 Beta

- Added Russian and English language selection with a shared preference across setup, launcher restarts and upgrades.
- Fixed keyboard focus traversal and focus restoration after launcher dialogs.
- Added recovery for interrupted package and addon operations, and strengthened archive and path validation.
- Improved executable replacement and rollback, backup durability and cleanup of interrupted setup staging.

[Bilingual release notes](docs/RELEASE_NOTES_0.17.0.md)

## 0.16.4 — Bounded recovery copies

- After successful archive installation and addon preparation, discard only the current operation's old external package when every file exactly matches its previous registration. Do the same for replaced/inactive addon folders when an independently registered same-profile package matches their entire contents. Empty backup directories are removed; unknown, altered, extra or unregistered data and prior accumulated backups are retained. Existing immediate rollback behavior is unchanged.
- New launcher updates retain one fixed previous executable instead of creating timestamped copies. Historical copies and legacy migration backups are not automatically deleted. Crash recovery and historical backup cleanup remain separate work.

## 0.16.3 — Consistent profile storage

- Fresh Retail Base installs use Profiles/retail/base, like every other variant. The installer no longer creates the legacy empty iMorph directory. A single empty legacy directory may be removed safely.
- When WoW is confirmed closed, migrate a verified legacy Retail Base profile into a staged directory, including extra regular files, registration and history; verify before publishing, then archive originals in Backup. Retain the old location when migration cannot be performed; preserve conflicting data. No changes to WoW AddOns, WTF or other profiles. Existing Icons folders and shortcuts are not deleted.

## 0.16.2 — Embedded application icon

- Compile icon resources with the standard GNU windres tool rather than hand-written COFF. Use DIB for 16–128 px and PNG for 256 px. Require independent native shell extraction before publication.

- Embed the supplied purple icon in launcher and installer PE resources at seven sizes from 16 to 256 px. Use native large/small window icons and executable-backed shortcuts; no external ICO is needed after a clean install.
- Build validates every linked icon frame in both executables. The 56 px source is scaled, not a higher-resolution original. No new runtime dependencies or background work.

## 0.16.1 — In-place diagnostics copy

- Copy diagnostics without destroying or recreating the dialog. Only the copy button changes to a success or failure label; the window, focus, scroll position and text remain unchanged. Repeated copying is available. No extra popup, animation, timer or background work.

## 0.16.0 — Final compatibility details layout

- Native compact status header, two grouped sections, explicit source link and check time. Distinguish readiness, preparation, missing files, unpublished releases, and network failures without equating a verified file count with runtime success.
- Move clipboard copy into diagnostics; show feedback without an extra confirmation popup. Keep keyboard-accessible native buttons and a readable fallback on small screens. No new dependencies, timers or launch/update behavior changes.

## 0.15.9 — Clear compatibility details

- Separate plain-language game, version, file integrity and update-source information from technical diagnostics. Show the effective edition, distinguish unavailable release metadata from an incompatible build, and report successful file counts only after full verification.
- Provide a separate native technical details view and explicit clipboard copy action. Keep registration time labeled as registration, not necessarily installation. No changes to launch, network, update or background behavior.

## 0.15.8 — Simplified preparation state

- Present a single iMorph preparation action instead of addon switching terminology. Keep detailed addon status in diagnostics, and distinguish preparation from release updates.
- Disable preparation until all WoW windows are confirmed closed; reuse existing foreground polling to enable it automatically. Recheck before writing. The explicit preparation click needs no second confirmation; backups and integrity checks remain intact.
- Preserve automatic addon installation after a successful archive installation and the ready expanded-edition preference. No new polling or background service.

## 0.15.7 — Avoid unnecessary addon switching

- Keep a verified exact edition if its addon is ready. If its addon needs preparation, prefer an independently verified expanded edition whose addon already matches, without changing files. When the exact edition is unavailable, prefer ready expanded editions over candidates requiring addon work.
- Distinguish switching the active addon from installing or updating addon files; show an addon-specific status rather than implying an iMorph release update. Existing backup and launch checks are unchanged.
- Retain native version lookup and shared page cache from 0.15.6. In-game timing and edition behavior still require user validation.

## 0.15.6 — Faster compatibility checks

- Read the WoW ProductVersion through the native Windows version API, retaining PowerShell fallback for unavailable or ambiguous version strings. No executable launch or file hash caching.
- Share a session-only five-minute cache of the official release page across all games and editions; parse each requested profile and edition independently. Avoid a duplicate request for the expanded edition. Force refresh still fetches the page; expired metadata is never accepted on a failed request.
- Keep fresh SHA-256, addon, game process and archive compatibility checks. No extra idle timer or background service. Windows tests compare native version lookup with PowerShell.

## 0.15.5 — Edition reuse across game profiles

- Extend direct reuse and upgrade labels from Retail to all six known profiles. A compatible Menu can satisfy Net/Base and Net can satisfy Base if the exact selected edition is not already verified and current.
- Require same-profile lookup, exact game build, current published version and explicit edition links, recognized iMorphNet addon structure and full file integrity; recheck eligibility before launch. No cross-game reuse or destructive migration. Actual functional parity outside Retail still requires in-game testing.

## 0.15.4 — MEGA connectivity diagnostics

- Honor the current user's manual Windows proxy configuration for MEGA when no explicit proxy environment variables are set. No system changes or PAC/WPAD support.
- Retry temporary failures up to three total attempts, rechecking metadata and downloading a fresh archive with existing integrity verification. No quota, certificate, or unsafe redirect bypass.
- Report the failing stage, safe host, network category, proxy usage when available, and system error code without exposing transfer URLs or proxy credentials. Offer retry, browser or ZIP fallback.

## 0.15.3 — Disabled primary button clarity

- Give the disabled primary action a distinct neutral gray fill and more legible text/icon instead of blending into the card. Enabled actions, other disabled controls, launch checks and polling are unchanged.

## 0.15.2 — Loaded status

- Disable the launch button when the OS reports iMorph.dll loaded in the single selected WoW process. Refresh the indicator using the existing foreground status timer and check again before starting the runner. No new background service or memory scanning. Unknown inspection state is displayed separately; non-enumerable modules cannot be detected.

## 0.15.1 — Direct reuse of installed editions

- Remove the intermediate reuse/downgrade dialog. When a selected Retail edition is unavailable locally and a compatible expanded edition is already verified, show its actual name on the home screen and launch it directly after independent checks. If its addon needs preparation, show that action instead. The selected edition remains the exact target of manual ZIP/MEGA installation.
- Keep per-edition cached installations and preserve existing addon safety and backup checks. No change to other products. Real game compatibility and performance remain unverified.

## 0.15.0 — Edition transition preview

- Offer reuse of a verified, current, locally installed expanded Retail edition, with explicit confirmation and an exact-edition option. Other products retain exact selection. Downloads still use the chosen complete archive; no binary mixing.
- Detect incompatible simultaneous Base/Net addon directories; back up the recognized inactive directory outside AddOns when switching with WoW closed. Unrecognized folders are left untouched. Preserve WTF and unrelated addons.
- Existing per-edition folders are retained as a safe local cache; no destructive migration. One selected edition at a time. Full DLL functional parity and live in-game edition transitions remain unverified.

## 0.14.5 — Explicit website shortcut

- Replace the automatic reinstall row in the installation dialog with an always-available shortcut to the official iMorph download page. Opening the site does not modify local files. Automatic install/update and explicit MEGA/ZIP installation remain unchanged.

## 0.14.4 — Streamlined appearance controls

- Merge thematic mode selection and download status into one row. First selection applies original images and retains the visible check mark; opening the active row shows download status and retry. Remove the duplicate row.
- Use a single counter-clockwise reset glyph for restoring settings, Discord binding and original per-game artwork; retain the sync glyph for actual checks and download retry.

## 0.14.3 — Appearance clarity

- Use identical mode names in Settings and Appearance; highlight the applied mode with a check mark. Selecting thematic or no-image mode returns to the choices with the active state visible; download status is a separate action.
- Show the configured state for each game, allow per-game restoration without deleting the saved image, and return to the game list after changes. Resetting one game preserves other games and the current global mode.

## 0.14.2 — Personalization and clearer status

- Dedicated native appearance dialog with official, shared custom, per-game custom and no-image modes. Existing custom files retained. Official download progress reports real per-profile completion and supports retrying missing files.
- Discord server/channel details, optional local name, explicit input fields and default-server reset; legacy link migration. No Discord API or automatic release reading.
- Non-destructive settings reset keeps installed files, game paths, logs and images. Close-after-launch is now a global preference.
- Replace ambiguous update-source status with action-specific update availability; technical source data stays in Details.

## 0.14.1 — Installation dialog

- Replace the home disclosure and inline installation band with a dedicated dark native modal, descriptive action rows and explicit close action. No duplicate automatic action when the primary button already downloads.
- Keep the fixed window, artwork, settings, and existing archive validation. The installer choices never initiate a download merely by opening or closing the dialog.

## 0.14.0 — Compact UI polish

- Fixed 900×560 outer window at 100% DPI; scale to monitor DPI and constrain to the work area. No maximize or manual resizing.
- Labelled installation disclosure with a grouped, neutral secondary-action band. Details open in a scroll-capable dark dialog; MEGA entry uses a separate in-window page.
- Blend rounded navigation and selector corners with the same cached artwork pixels used for the parent background. Bilinear cover scaling once per artwork/size, not per paint.
- Native setting switches, enabled static headings during transfers, Segoe UI Variable with fallback, and stable shared controls during transitions.

# Changelog

## 0.12 — development baseline

- Separate settings and game selection screens.
- Six game profiles and three iMorph variants retained from 0.11.
- Signed launcher-update manifest verification, installer integrity checks, and update handoff implemented.
- Update hosting and production signing configuration not yet provisioned.
- Full Windows self-update testing pending.

## 0.13.11 — Artwork preparation and edition descriptions

- Resolve duplicate current/history cards by selecting the first exact current card and the requested edition link, rejecting ambiguity within that card. Manual link fallback is explicit; install actions no longer silently open a browser.
- Batch native page changes, use composited child rendering, and synchronize frame geometry for short 180 ms transitions. No animation timer while idle.

- Three edition cards with concise descriptions and use cases.
- Prepare all missing official artwork profiles once per launch, active profile first; cache verified images locally. Use Windows Internet settings as an alternative transport when Go HTTP fails.
- Use a verified smaller official Midnight editorial image and a verified MoP wallpaper URL; installer creates the Artwork directory.
- Retain only the active decoded artwork frame, not all six frames. No periodic download service.
- Publisher images are not embedded into the publicly distributed installer without redistribution permission; first-time offline availability still requires a local image.

## 0.13.10 — Navigation polish and updater recovery

- Short native page entrance transitions on Home, Settings, game, variant and expanded panels, respecting Windows animation settings. No continuous animation timer.
- Restore one Discord settings button with a dark native action chooser; closing it performs neither action.
- Retry transient update download failures once, increase bounded transfer timeouts, show the failed update stage and preserve SHA-256 and size verification.

## 0.13.9 — Reference and motion polish

- Offline equipment-slot quick reference on the main screen. No commands are sent to WoW.
- Automatic official artwork downloads on first use of each game, saved with their actual image extensions; legacy caches and manual overrides remain readable.
- Limit individual art requests to 60 seconds and abort after 15 seconds without data; no recurring polling or background service.
- Short eased progress-fill transitions for both downloads, with true byte-based percentage and Windows reduced-motion preference respected.

## 0.13.8 — Artwork offline import

- Increase the artwork transfer timeout from 12 to 45 seconds per request, independently of compatibility and update checks.
- Add a native local JPG/PNG picker for each profile; validated images are copied into a persistent local override and rendered without network access.
- Ignore stale artwork worker results after a user import. No AI images or new bundled game assets.
- Keep the existing download cache and startup/on-demand checks.

## 0.13.7 — Update progress and display checks

- Launcher download shows real byte-based progress, cancellation and a separate verification/handoff phase. The main window remains enabled, with conflicting commands blocked.
- Detect stalled update transfers, preserve SHA-256 verification and clean up partial downloads. Final hash and installer process startup run off the UI thread.
- Fit to actual monitor work area; avoid repeated automatic resize requests and skip unchanged native control positions.
- Geometry matrix: seven popular resolutions, five Windows DPI scales, six pages; layout microbenchmark. Native smoke testing is separate from simulated display geometry.

## 0.13.6 — Lightweight settings polish

- Check compatibility and launcher releases automatically on each application start; remove periodic idle network requests and automatic minute retries. Manual retry and per-profile session cache remain.
- Poll only local running-game state every three seconds on the visible home page; skip repaints when the result is unchanged.
- Separate settings into three consistently inset sections, with stronger heading hierarchy and the artwork setting alongside app behavior.
- Match rounded button corner backgrounds to their actual card surfaces.

## 0.13.5 — Profile state and artwork recovery

- Cache successful site metadata per game and edition for five minutes in the current session. Local build, hashes, addon and process checks remain independent.
- Explicit site recheck bypasses the cache; a failed check is retried once per minute while the active home page is open.
- Clarify the difference between an unavailable source and an unavailable compatible release.
- Align both selector chevrons on the right.
- Prefer verified official Midnight/Forever media links; retry artwork on the active page and display download errors in details.

## 0.13.4 — Update accessibility

- Always-visible, full-width launcher update button in Settings, independent of automatic discovery.
- Manual checks work before the automatic check completes and report source errors.
- Published versions with missing or unverified installer metadata are reported rather than silently treated as up to date.
- Official publisher artwork only for built-in backgrounds; no AI-generated substitutes.

## 0.13.3 — Immersive preview

- Full-window expansion artwork below native controls, cached locally with a dark overlay and a disable option.
- Independent game and variant selectors; choosing either closes the selection panel immediately.
- Snapshot-based refresh prevents stale results when switching profiles.
- Separate game, local iMorph and site statuses; network failures retain known local status.
- Segoe UI typography, lighter weights and separate Discord actions without a white popup.
- Default artwork source URLs for six profiles; source availability and actual Windows visuals remain to be tested.

## 0.13.2 — development preview

- Removed duplicate site, manual iMorph check and always-visible launcher update actions from settings.
- Compatibility checks run on a worker; launcher update discovery runs automatically while the app is open.
- Reinstall uses a verified cached download link; archive replacement safeguards remain.
- Wide-window layout, explicit game selector, larger local executable icon requests.
- Local expansion art support and cached official Midnight wallpaper. Other expansion art is user-local until sources are verified.

## 0.13 — development preview

- Preview 2: default wide layout with visible sidebar, native game banner, grouped status card and aligned status values.

- Adaptive home/settings navigation and game/variant selection page.
- Contextual installation alternatives on the home screen.
- Separate read-only game-process indicator; ambiguous launches remain blocked.
- DPI-based resizing, neutral status wording, and updated portable tests.
- Windows runtime validation pending; official game icons, final banner design and persisted window geometry not included.

## Next

- Simplified Fluent Gaming interface with one main action and contextual alternative installation methods.
- Clear, neutral status language and separate game/compatibility status.
- Verify game process identity and behavior in Windows.
- Configure a trusted GitHub release channel and test a signed update end to end.
