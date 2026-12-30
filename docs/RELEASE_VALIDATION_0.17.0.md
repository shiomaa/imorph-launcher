# 0.17.0 Beta release validation

The local candidate was built from the `develop` working tree based on `9b0444a`, including local changes. The prepared files are in `dist/0.17.0/`. No tag, release or upload was created.

| File | SHA-256 |
|---|---|
| `iMorphLauncher.exe` | `07665a4c628caf25abe421b444c4f8f9e500c850db55d28a05328ce75f5562e7` |
| `iMorphLauncher_Setup_0.17.0.exe` | `887e0d987b984cb3fe588ed0d38137c1404482e7724d08d18fe2ee2af92d1be3` |

The bundle includes `SHA256SUMS.txt` and the [bilingual release notes](RELEASE_NOTES_0.17.0.md). Windows reported both executables as unsigned by Authenticode.

## Local checks

| Check | Result |
|---|---|
| Standard build and portable suite | Passed locally. Windows x64 launcher and setup built, and all seven icon sizes were verified in both files. The layout microbenchmark also ran. |
| Windows workflow checks | All four command groups passed locally: native Windows version API and DPI measurements, cross-process installation lease, external and addon recovery, and setup rollback and path boundaries. GitHub Actions did not run on this local working tree. |
| Clean setup with the bundled installer | Passed in isolated Windows PE. Russian and English wizard text switched correctly. English and the custom install path persisted, and the installed EXE matched the bundle and launched. Setup shortcuts were disabled in this guest. |
| Signed update with the bundled installer | Passed in isolated Windows PE from the unchanged public 0.16.4 Beta. A bad Ed25519 signature was rejected before download, a modified installer was rejected by SHA-256, and the valid installer restarted 0.17.0. Installed EXE and backup hashes matched, all four fixture settings remained byte-identical, and the restarted launcher reported the current version in English. |
| Hard VM shutdown with the bundled installer | Both points passed on separate NTFS images in Windows PE. Before replacement, the old executable and backup survived and retry installed 0.17.0 and removed the staged executable. After replacement and before relaunch, 0.17.0 and the previous backup survived and the new launcher started manually. Expected hashes and all four settings matched. |
| Physical displays and USB disconnect | Prior candidate checks covered both languages, keyboard navigation on two physical 2560×1440 monitors at 100%, and both interruption points on physical USB-backed images. See the [stability audit](STABILITY_AUDIT_0.16.4.md). |

The [1.0 checklist](RELEASE_CHECKLIST.md) still covers the full live WoW profile matrix, extended CPU and memory measurements, in-game frame times, and external tester feedback. No WoW installation was accessed in this release pass.

## Public GitHub update gate

The public releases API still listed `v0.16.4-beta` as the newest release during this pass. A previous isolated Windows test completed the public 0.16.3 → 0.16.4 upgrade and verified that 0.16.4 reported itself current. A public 0.16.4 → 0.17.0 update requires the 0.17.0 release asset to be visible. [Public 0.16.4 Beta release](https://github.com/shiomaa/imorph-launcher/releases/tag/v0.16.4-beta).

1. When publication is authorized, use `v0.17.0-beta` with the prerelease flag. The updater expects `iMorphLauncher_Setup_0.17.0.exe` in the same repository with asset state `uploaded`, the exact filename and release URL, and a GitHub `digest` prefixed with `sha256:`.
2. Compare the public installer asset size of 5,361,152 bytes and its API digest against the local bundle. Check the public copies of the launcher and checksum file against the same bundle.
3. In a fresh isolated Windows installation, start the original 0.16.4 Beta with no custom signed-channel file. Confirm that Settings discovers 0.17.0 over GitHub, downloads the exact installer, and restarts 0.17.0 after confirmation.
4. Verify the installed EXE hash, previous EXE hash and preserved fixture settings. Check for abandoned staging files and confirm that another GitHub check reports 0.17.0 as current.
