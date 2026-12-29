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
