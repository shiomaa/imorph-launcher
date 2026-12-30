# Stability and security review — 0.16.4 Beta

Date: 2026-12-29. Reviewed development snapshot: `3812f617b37ba8b61e2ac27e2bee3bfdd2d09878`.
Published baseline: [v0.16.4-beta](https://github.com/shiomaa/imorph-launcher/releases/tag/v0.16.4-beta).
[Release CI](https://github.com/shiomaa/imorph-launcher/actions/runs/52581483357) completed successfully, including Windows smoke tests, default artwork, installer handoff from 0.16.3, legacy migration and launcher backup rotation.

Scope: static review of core file installation, manifest and ZIP handling, addon replacement, profile storage, release discovery, download/verification, updater/setup, UI execution paths and resource management. This is not a penetration test, exhaustive line-by-line review of all rendering code, or a new real-game test. Findings below are code observations, not claims that failures have occurred on a user's machine.

## Priority 1 — fix before release candidate

### A1. Interrupted installation and recovery
- `main.go: replaceFiles, save, installAddonAfterUpdate`: previous files are parked and a new directory is installed before registration is committed. A normal returned error attempts rollback, but process termination between these steps can leave an inconsistent installation. Addon changes and external file registration are separate operations.
- `addons.go: syncAddons, installOneAddon`: rollback of conflicting folders does not unwind all earlier successful replacements when a later addon replacement fails.
- `setup/main.go: installFiles, selfUpdateMode`: a verified previous executable is retained, but a post-replacement verification/start failure does not automatically restore it.
- Remediation: design an explicit recoverable transaction/state journal with bounded temporary files, deterministic recovery and conservative handling of ambiguous or user-modified data. Do not remove historical backups without a separate user-approved policy. Never report compatibility based solely on a successful rollback.
- Acceptance: fault-injection tests around every rename, state write, post-install verification and restart; test interrupted operations using synthetic fixtures, including failed recovery itself.

### A2. Concurrent launcher/installer instances
- `main.go: main, replaceFiles`; `setup/main.go: main, installFiles`: no shared installation lock is acquired on these entry/mutation paths. The current UI busy state only coordinates operations within one process.
- Risk: two windows or simultaneous setup/update could write the same shared profile, backup or registration files.
- Remediation: coordinate mutation and recovery with a Windows-supported interprocess lock for the shared data root. Account for intentional old-to-new installer handoff; avoid a deadlock or forced process termination.
- Acceptance: concurrent process tests, stale-lock recovery after process exit, double-click launch, update while another window is open.

### A3. File provenance and trust
- `main.go: useZip`: a local archive with a matching version pair is classified as website-sourced although the actual bytes have not been independently authenticated as that site's distribution. A locally generated SHA-256 manifest establishes subsequent byte equality, not publisher identity.
- `mega.go`: TLS and MEGA file-MAC checking exist; they do not prove that a user-supplied link was published by the iMorph author.
- `selfupdate.go`: the fixed default GitHub update channel checks release asset metadata and SHA-256. It trusts the repository and GitHub; independent Ed25519 verification is only for a separately configured channel. The installer remains unsigned by Authenticode.
- Remediation: distinguish manually supplied ZIP/link provenance from official release discovery, require explicit acknowledgment for unverified sources, investigate trusted upstream checksums/signatures if available. Evaluate signed launcher distribution separately; protect release credentials and do not bundle private keys.
- Acceptance: renamed or mismatching archives, unverified local packages, changed assets, bad digests, invalid/expired signatures and failed verification without fallback. Do not imply account safety or guaranteed runtime compatibility.

### A4. Filesystem boundary and destructive operations
- `manifest.go: checkManifest, discardManagedTree`: checks relative path components and rejects links there; the root and all ancestor components are not consistently validated across operations.
- `main.go: replaceFiles`: backup root is created with MkdirAll and does not receive the same explicit directory/link checks as addon backup roots.
- `profiles.go`: migration checks its direct directories and preserves conflicts, but shared ancestor and Windows reparse-point handling deserve consistent validation.
- Remediation: use a consistent fail-closed filesystem boundary policy for the selected data root, staging, backup and game addon paths, and exclusive creation of transaction-specific files. Keep unknown data untouched. Treat concurrent filesystem changes as a separate residual risk.
- Acceptance: symlink/junction and blocked-parent cases on disposable Windows fixtures; verify that no file outside the permitted roots is overwritten or removed.

## Priority 2 — stability and responsiveness

### B1. Work on the window thread
- `main.go: useZip, update, replaceFiles, updateGuard, launchChecked, installAddonFor` run from UI handling paths. ZIP hashing/extraction, disk work and some fresh network/process checks may delay message processing. updateGuard invokes PowerShell without an explicit timeout.
- The download and normal refresh already use workers; move remaining expensive preparation to a bounded, serialized worker and marshal results back to the UI. Do not enable profile switching during a mutation. Add deadlines to external processes.
- Acceptance: synthetic slow network/disk/process scenarios, repeated operations, cancel before commit, close during safe phases. Measure responsiveness, not just completion time.

### B2. Corrupted settings and resource limits
- `main.go: loadAt` and `profile_windows.go: initProfiles/detectGamePath` ignore JSON decode errors; partially decoded values can remain. Several configuration reads allocate the full file.
- `main.go: packageOpen` bounds declared decompressed sizes but does not impose an explicit entry-count limit. Some HTTP metadata readers truncate at the cap without explicitly rejecting over-limit responses.
- Remediation: bounded config reads, reject malformed data rather than partially accepting it, preserve corrupt files for diagnosis, consistent input limits and archive path validation.
- Acceptance: truncated JSON, oversized config and archive fixtures, malformed archive paths, duplicate entries and failed writes.

### B3. Runtime footprint
- Current source has no resident launcher service. It polls game state while the launcher is open; normal network checks and artwork downloads are asynchronous, and progress animation timers are stopped when no longer active.
- User-reported Task Manager observations from prior builds were around 17–20 MB memory and 0% CPU at the sampled instant; they do not establish peak RAM, leak freedom or FPS neutrality in 0.16.4.
- Remediation: repeatable idle/minimized/active memory and CPU samples, handle/GDI object counts and frame-time comparison. Review pinned Go toolchain and CI dependencies for maintenance/security before stable publication.
- Acceptance: 30-minute repeated use, no monotonic handle growth, no resident launcher process after normal close, documented measurement method and limitations.

## Release decision

- 0.16.4 remains the public beta baseline. Do not change the accepted UI without a reproducible defect.
- Suggested next development milestone: 0.17.0, prioritized by A1–A4, not a feature release. Split fixes into small testable commits; preserve existing safety gates.
- RC1 requires completed relevant recovery, provenance, concurrency and filesystem tests, a working Windows installer/update path and honest documentation of residual limitations.
- 1.0 remains conditional on real Windows/game usage, patch-cycle validation where feasible and a decision about distribution signing and third-party artwork rights.
- No application code was changed by this review. No new runtime or performance tests were performed; the successful CI results above are from the already published beta.

## Development follow-up — A2, shared installation lease

A single machine-wide named Windows kernel object now coordinates new launcher and setup builds, independent of the executable directory. The launcher acquires it before profile migration or other writes. Manual setup holds it for the wizard lifetime; self-update waits for the old process, acquires the lease, completes replacement, then releases it before restarting the launcher. Competing processes fail closed with a readable message. The OS releases the non-inheritable handle on process termination. No persistent lock file or resident service is introduced.

Windows CI exercises same-process contention, cross-process contention, normal release and forced process exit using an isolated test name. This is a development change, not a published release. Actual launcher/setup integration and old-to-new update handoff remain release-gate tests. Older binaries that predate the lease do not cooperate; close them before manual setup. A deliberately created or inaccessible kernel object can block the app; the lease is not an authentication or security boundary. A competing start during handoff can win after replacement completes, but cannot overlap protected writes.

## Development follow-up — A1 external package recovery and initial A4/B2 work

A durable intent file records the selected profile, original registration bytes and new registration before replacing an external package. Startup can recover an unambiguous interrupted rename or registration commit, without deleting unknown files. Recovery runs under the new installation lease and requires WoW and the runner to be closed. An ambiguous/corrupted transaction blocks further writes and reports the relevant paths. This covers external package replacement, not the separate in-game addon transaction or setup executable recovery. The journal and temporary files are synced before rename; physical power-loss durability across arbitrary storage hardware is not guaranteed. Orphan staging directories and historical backups remain untouched. Manifest checking and cleanup now reject linked directory roots and ancestors; this is preflight validation and is not race-proof. State reads are bounded and malformed JSON is rejected in full. PowerShell process guard has an eight-second deadline; it still runs synchronously. Portable tests simulate each persisted state boundary with synthetic files. Native integration remains a release gate.

## Development follow-up — initial A3 provenance and input limits

A local ZIP or manually supplied MEGA link is no longer recorded as originating from the publisher website merely because its version numbers match. The exact link used by the downloader must match a current release link to receive the website origin label. Manual sources require an explicit acknowledgement of their unverified origin. Explicitly superseded/outdated releases cannot be installed via the manual-confirmation path. This does not supply independent upstream signatures or retroactively authenticate existing registrations. ZIP input is bounded by compressed size and entry count, all entry names are checked, and oversized publisher/MEGA metadata responses are rejected instead of truncated. Windows CI now includes the external recovery scenarios on its native filesystem. If an ordinary failed update leaves its recovery journal, the launcher closes rather than performing more operations. Full addon crash recovery, installer rollback, settings recovery, independent signatures, and responsiveness/performance work remain open.

## Development follow-up — addon rollback on returned errors

When a multi-addon preparation fails, undo earlier completed replacements in reverse order and restore inactive folders independently. Known new addon files are parked before restoring the predecessor; unexpected changes prevent deletion and preserve recovery data. A failed post-install verification keeps the quarantined tree. Tests cover failure after the first addon was installed, restoration of the previous tree, and preservation of unexpected files. This is immediate error rollback, not yet recovery after process termination in the middle of addon preparation. New website-link registrations are explicitly distinguished from older ambiguous website registrations. No public release or UI redesign.

## Development follow-up — setup rollback and local settings

Setup verifies staged files before replacing the launcher. If post-replacement verification fails, setup restores the verified predecessor when it can identify the file it installed. If the self-update restart fails, setup reacquires the installation lease and also checks the installed digest before restoring. Changed or inaccessible files block automatic restoration, with the backup path reported where available. The retained backup is verified again before use. This covers returned errors, including a failure to start the process. It does not detect a new launcher exiting after successful process creation or recover after setup itself is terminated.

The launcher and setup share directory validation before creating installation and backup paths. Settings reads are bounded. A malformed profile preferences file is rejected as a whole and retained for diagnosis. Windows recovery tests use temporary directories and include failed replacement, failed verification, failed restart and changed backup or target cases. A native junction fixture checks that directory creation and settings writes cannot cross the junction. An isolated installer smoke test waited for a synthetic predecessor, launched a synthetic successor and restored the predecessor when Windows rejected a separate invalid executable. The native version test uses PowerShell 7 as its reference because Windows PowerShell 5.1 can select different localized version strings for system binaries.

The local Windows x64 build completed with Go 1.23.2 and verified all seven embedded icon sizes in both executables. The portable symbolic-link test was skipped because the environment could not create its link. The separate Windows junction case passed. The smoke test did not use an installed game or a previous public release binary.

## Development follow-up — interrupted addon installation

Addon preparation records each directory move in a bounded journal in the selected client's Interface folder before changing active addons. Recovery checks all entries before moving any directories, restores recognized backups in reverse order and can be retried if recovery itself was interrupted. Modified or ambiguous trees block recovery with the journal retained. The successful install commits before cleaning verified backups. The launcher checks for a pending transaction at startup and when preparation is retried. Automatic recovery requires confirmation that all WoW clients are closed.

Local Windows tests used only disposable game layouts and terminated a test subprocess at eight states, including after both publication and partial rollback. The tests covered inactive-addon restoration, preserved unrelated and modified files, and rejected invalid journal paths. A sudden power loss and concurrent external filesystem changes are outside the verified cases.

## Development follow-up — bilingual 0.17.0 validation

The local candidate reports 0.17.0 in the launcher and setup. Russian remains the default for legacy installations, and an explicit language choice survives self-update. The Windows GDI test measures both locales at 96, 120, 144, 168 and 192 DPI across three work-area sizes. It covers Home and Settings text and the setup wizard labels and body. Physical monitor transitions and keyboard navigation remain manual checks.

The published 0.16.4 executable and setup matched the GitHub release asset SHA-256 values and the published checksum file. An isolated setup run replaced the exact published launcher executable while a test process supplied the predecessor PID. A separate run built the v0.16.4-beta updater code and used its actual installer handoff. Both started the isolated 0.17.0 launcher, verified the resulting executable and previous-copy hashes, and preserved the profile and install-path files. The first run verified the Russian legacy default. The second preserved an explicit English preference. Neither fixture used the live WoW installation.

## Development follow-up — physical displays and keyboard

The launcher now delegates Tab and Shift+Tab navigation to Windows, activates focused buttons on Enter and restores focus after the launcher closes an owned dialog. The Windows dialog handler is limited to Tab so Escape cannot invoke the launcher's ZIP-picker command.

An isolated build was inspected on both physical 2560×1440 monitors at their current 96 DPI. Both Russian and English Home and Settings screens were checked on both monitors. Keyboard checks covered visible focus, forward and reverse traversal, bypass of hidden controls, Enter, Space, and return of focus after Escape closed the language dialog. The native GDI checks at higher DPI remain a separate measurement.

## Development follow-up — full isolated update from the published executable

The unmodified public 0.16.4 Beta launcher ran in Wine 10.0 inside a Debian/QEMU guest with no host shares. Its pre-run SHA-256 matched the published checksum. From its own Settings window it fetched the signed manifest over guest-local HTTPS, confirmed 0.17.0, downloaded 5,342,208 installer bytes and handed off to setup. The unmodified 0.17.0 launcher opened after setup. The installed and previous executable hashes matched the expected payload and original release, respectively. Profile settings, the separate install path, English language preference and update-channel file all remained byte-identical.

## Development follow-up — public GitHub channel on Windows PE

A native x64 Windows PE guest booted in QEMU with a RAM-only test drive, no host shares and no WoW installation. A probe built from the tagged 0.16.4 updater queried public GitHub and found no newer release. A separate download followed GitHub's HTTPS redirect and matched the official 0.16.4 installer size and SHA-256.

The unmodified public 0.16.3 executable discovered 0.16.4 from its own Settings window. It downloaded the public installer, handed off to setup and exited. After setup, the unmodified public 0.16.4 launcher opened. The installed executable and the backup matched the SHA-256 values for 0.16.4 and 0.16.3 respectively. The fixture profile, install path and preseeded language preference remained byte-identical. Another check from the running 0.16.4 launcher displayed the current-version dialog.

The live GitHub upgrade from 0.16.4 to 0.17.0 on native Windows remains pending until the 0.17.0 release asset is public.

## Development follow-up — signed 0.16.4 to 0.17.0 upgrade on Windows PE

The unmodified public 0.16.4 Beta launcher ran in a native x64 Windows PE guest in QEMU, with a RAM-only test drive, no host shares and no WoW installation. The public launcher SHA-256 matched the published checksum. The HTTPS server listened only on guest loopback. The disposable TLS root was trusted in the guest, and the launcher used an Ed25519 public key from the fixture's update-channel file.

From its own Settings window, 0.16.4 rejected a manifest with an invalid signature before requesting the installer. It then accepted a correctly signed manifest but rejected a modified installer of the expected size on SHA-256 verification. The original executable still matched its published hash and no replacement backup was created.

The launcher then accepted the valid manifest and downloaded all 5,342,208 bytes of the exact 0.17.0 setup (SHA-256 `65eecfada57f60fe889b7aaeda8ceedaef63369d878ab2757ca6924835fe442f`). It handed off to setup and exited cleanly. The installed 0.17.0 executable and the previous 0.16.4 backup matched their expected SHA-256 values. The test profile, install path, English preference and channel configuration all remained byte-identical. The restarted 0.17.0 checked the same signed channel and showed the current-version dialog in English.

This run covers the signed test channel in Windows PE. The public GitHub upgrade remains pending.

## Development follow-up — installer interruption in Windows PE

Two disposable install directories in the native Windows PE guest received the exact public 0.16.4 launcher and the exact local 0.17.0 setup over the signed test channel. A guest debugger stopped only the downloaded setup process, checked its SHA-256, and terminated it at the selected boundary.

- After executable replacement and before relaunch, the installed 0.17.0 executable and the 0.16.4 backup matched their expected SHA-256 values. A manual start opened 0.17.0, which showed the current-version dialog in English.
- After backup publication and before executable replacement, the installed 0.16.4 executable and its backup matched the published SHA-256. The original executable opened normally and repeated the signed update without restoring files by hand. Setup installed and restarted 0.17.0, whose executable matched the candidate hash and whose update check reported the current version in English.

Both interruptions and the retry preserved the fixture profile, install path, English preference and signed channel settings byte for byte. The successful retry retained the 0.16.4 backup. That build also left the first attempt's staged launcher file in the install directory (7,294,976 bytes).

## Development follow-up — cleanup after installer interruption

Setup now uses a marked staging directory next to each destination. With the installation lease held, setup reclaims its staged payload on a retry, including an incomplete write or a retry with the requested version already installed. An unmarked non-empty directory is preserved. The installed executable is verified by SHA-256, and any later rollback uses the verified destination's file identity. This also covers filesystems that change file identity when a file moves between directories.

Both process-kill scenarios passed again in isolated native Windows PE via the signed test channel, from the exact published 0.16.4 executable and with the rebuilt 0.17.0 setup (SHA-256 `59e837a7c66c34e4e75680e282ae15cf2c6a28ef2d3815a718be2feea1f4354b`). A kill after backup publication left 0.16.4 runnable and its backup intact. The retry installed and restarted 0.17.0, reclaimed the abandoned launcher payload, and left both staging locations free of executables. A kill after replacement left no staged executable, and 0.17.0 started manually. In both scenarios the backup and the four fixture settings matched their original bytes, and an unrelated temporary file was preserved.

Those scenarios terminate setup only. The public GitHub upgrade to 0.17.0 remains outside this check.

## Development follow-up — hard power cut on a persistent virtual disk

Native Windows PE used a disposable persistent NTFS disk in QEMU, without host disks or shares. The signed test channel served the unchanged public 0.16.4 launcher and the rebuilt 0.17.0 setup described above. The baseline was flushed before starting the update. At the selected breakpoint the host killed the entire QEMU process without asking the guest to shut down or flush the filesystem. The next WinPE boot attached the same disk.

In the cut after backup publication and before replacement, the old executable and the four fixture settings survived. The staged 0.17.0 executable also survived, and its SHA-256 matched the expected payload. The newly published 0.16.4 backup was visible before the cut and absent after the cold boot. Retrying from the surviving 0.16.4 installed and started 0.17.0, removed the abandoned staged executable, and recreated a backup matching the published 0.16.4 SHA-256. The profile, install path, English preference, test channel configuration and unrelated fixture file were preserved.

A second cut used a fresh virtual disk and occurred after verification of the replaced 0.17.0 executable and the 0.16.4 backup, before the installer launched the new process. After the cold boot, the target again matched 0.16.4, the staged 0.17.0 executable was present, and the newly published backup was absent. The retry produced the same successful result as in the first case. The backup and replacement were not immediately durable in that build. Both virtual disk images passed the QEMU container consistency check. These are abrupt VM shutdown tests, and the host storage remained powered.

## Development follow-up — write-through setup renames

The Windows installer now requests write-through on its same-volume rename that replaces each destination. This applies when publishing the previous executable, replacing the launcher and restoring the previous executable on rollback. Setup still syncs and verifies prepared file contents before renaming. See [Microsoft's MoveFileExW documentation](https://learn.microsoft.com/windows/win32/api/winbase/nf-winbase-movefileexw).

The rebuilt 0.17.0 setup (SHA-256 `9563dcb7c1eab3aff57cc1a49602c3f19c846b6da50135f030ce63aa46103b0a`) was tested with the unchanged published 0.16.4 launcher via the signed test channel. A cut immediately after replacement and before relaunch preserved the installed 0.17.0 executable and the 0.16.4 backup on the virtual NTFS disk. Both SHA-256 values matched after the cold boot. The launcher started manually, reported the current version in English, and no staged executable remained.

A separate hard cut immediately after publishing the backup and before replacing the launcher preserved the installed 0.16.4, its exact backup and the prepared 0.17.0 executable. The retry from 0.16.4 installed and started 0.17.0, cleared the prepared file and retained the 0.16.4 backup. In both tests, the profile, install directory, language preference, signed channel configuration and unrelated fixture file remained byte-identical.

The host killed each VM process and booted a fresh guest with the same NTFS disk. This validates the tested virtual storage configuration. Physical power loss and a public GitHub update to 0.17.0 were not part of this test.

## Development follow-up — physical USB disconnect during update

The same signed 0.16.4-to-0.17.0 upgrade ran in isolated native Windows PE. Each guest used a separate NTFS disk image stored on the physical USB DISK 2.0 mounted as FAT32 `D:`. QEMU used write-through backing-file caching. The operator disconnected the USB device while setup was paused at the selected boundary. The host observed the loss of the device, stopped the guest, and booted a fresh guest against the same image after reconnect. The host computer and its system disk stayed powered.

In the cut before replacement, the USB device disappeared 53.3 seconds after the backup checkpoint. After reconnect, the installed 0.16.4 and its backup matched the published SHA-256, and the staged 0.17.0 executable matched the candidate hash. Retrying installed and restarted 0.17.0, removed the staged executable, and preserved the backup, four fixture settings and unrelated fixture file.

In the cut after replacement and before relaunch, the USB device disappeared 38.8 seconds after the replacement checkpoint. The same 0.17.0 executable and 0.16.4 backup survived by SHA-256. A manual launch opened 0.17.0 and reported the current version in English. No staged executable remained, and the profile, install directory, language preference, signed channel configuration and unrelated fixture file matched byte for byte. The measured delays cover manual removal at a paused setup boundary.
