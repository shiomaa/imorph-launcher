# RC audit after 0.17.0 Beta

## Release validation

The public [v0.17.0-beta prerelease](https://github.com/shiomaa/imorph-launcher/releases/tag/v0.17.0-beta) points to `b9bbc3353c181f338a9538807caef0ad1634b310`. The two executables, checksum file and bilingual notes were downloaded from GitHub and matched the prepared bundle byte for byte. Both Actions runs completed successfully, including their build and native Windows jobs. [Develop run](https://github.com/shiomaa/imorph-launcher/actions/runs/52796334867), [tag run](https://github.com/shiomaa/imorph-launcher/actions/runs/52799250525).

The original published 0.16.4 Beta EXE checked GitHub from its own Settings window in isolated Windows PE. It found 0.17.0 through the default channel, downloaded the published setup and restarted into 0.17.0. Installed EXE and previous-copy SHA-256 values matched. The test profile, installation path and English preference were byte-identical. No staged executable or custom update-channel file remained. A second check in the new launcher reported the current version in English. This establishes the public update path independently of the owner's installation.

## UI responsiveness and localization

On Windows x64, hashing and reading a synthetic ZIP with 192 MiB of uncompressed data took 116, 116, 120, 120 and 132 ms across five passes, rounded to milliseconds. The old call ran directly in the Win32 command handler. ZIP reading, hashing, game-version lookup and release-page lookup now run in one worker under the existing archive-operation exclusion. Win32 controls and prompts are updated on the window thread only. Cancellation is checked between ZIP reads and aborts the version fallback process. An in-flight website lookup still uses its existing eight-second deadline. A cancelled result never enters the mutation phase. Downloaded temporary directories stay owned by the operation until the ZIP reader is closed.

The history dialog heading is now translated even when it contains dynamic entries. English manual-install confirmation now explicitly says that the website confirms version numbers while archive authenticity remains unverified, and that unrelated addons stay in place. The archive inspection and cancellation labels have both languages. Existing status IDs, log fields and persisted language settings remain compatible. Native Windows tests cover both locale layouts from 100% to 200% DPI. Earlier keyboard and physical monitor checks in the [stability audit](STABILITY_AUDIT_0.16.4.md) apply to the published beta's layout.

Extraction and filesystem mutation after confirmation, preparation, revalidation at launch and periodic process enumeration still have synchronous paths. The current change leaves their transaction and consent boundaries in place. A dedicated stalled-operation fixture can measure those paths before further changes.

## Windows resource sample

The development launcher ran in x64 Windows PE in QEMU with two virtual CPUs, 4 GiB RAM, no host shares and no WoW client. The fixture waited eight seconds after startup, sampled 12 seconds on the Home screen, alternated Home and Settings 120 times in three blocks, then minimized the app for another 12-second sample. Each boundary was sampled with `GetProcessTimes`, `GetProcessMemoryInfo`, `GetProcessHandleCount` and `GetGuiResources`. CPU is process CPU time divided by measured wall time, on the scale of one guest core. The sample can be repeated against an isolated launcher PID with the same sequence and APIs.

| Phase | CPU, one core | Working set / private MiB at end | Handles / GDI / USER at end |
|---|---:|---:|---:|
| Foreground idle, 12.01 s | 0.91% | 27.54 / 19.57 | 433 / 29 / 65 |
| Navigation block 1, 29.67 s | 67.15% | 30.49 / 19.98 | 431 / 29 / 65 |
| Navigation block 2, 29.91 s | 68.44% | 30.36 / 19.77 | 402 / 29 / 65 |
| Navigation block 3, 28.75 s | 66.73% | 31.20 / 20.59 | 402 / 29 / 65 |
| Minimized idle, 12.01 s | 0.13% | 27.34 / 20.59 | 402 / 29 / 65 |

GDI and USER counts stayed flat across the navigation blocks, and handle count declined. These are brief samples in emulated hardware and cannot establish long-run behavior or in-game frame times. The 30-minute sample and in-game measurements remain open.

The real file chooser fed the synthetic ZIP to the launcher, and the English cancel button returned to Home without a confirmation or error. For repeat measurements, a separate test-only copy of the launcher used a private Win32 test message to submit the same path directly to the production inspection code. The window serviced a `WM_NULL` while the cancel button was visible. Four completed checks displayed the expected localized game-build error and returned to the launcher. Handles stayed at 437, USER objects at 64 and GDI objects settled at 24 after the first error dialog. Private memory settled near 20.60 MiB. The launcher process exited when its window closed. This repeat sample measures ZIP checking and the launcher error dialog, independently of native file picker initialization.

## Recovery and trust

The external and addon journals still reject ambiguous, modified or unrecognized data. Current Windows tests cover interrupted moves, failed recovery, junction boundaries, rollback, and preserved unrelated files. Directory checks are preflight checks and do not close every race with concurrent filesystem replacement. The physical USB runs used an NTFS image on FAT32 with a manual disconnect after the setup pause. They cover that hardware and timing, while virtual cuts cover the immediate checkpoints in the [release validation](RELEASE_VALIDATION_0.17.0.md).

GitHub digest verification protects consistency with the uploaded asset. Default updates still trust the repository and GitHub. Independent Ed25519 verification is available for a separately configured channel. SHA-256 on a local archive does not establish upstream authorship. The published Windows executables remain unsigned by Authenticode.

## Regression status

The standard `build.py` run from an isolated source copy passed its portable and setup tests, the layout microbenchmark, the Windows x64 build, and the icon checks. All four Windows `go test` groups in `.github/workflows/ci.yml` passed locally. The native ZIP regression covers edition selection from an explicit snapshot and cancellation in the archive and hashing paths. The two child-process entry-point tests are invoked by their parent tests, and the portable symbolic-link case skipped when Windows did not permit creating the link. The separate Windows junction case passed.

The published beta and public upgrade path are verified. RC readiness still depends on the longer resource run, representative real-game validation, further measurement of the synchronous mutation paths, and the signing decision.
