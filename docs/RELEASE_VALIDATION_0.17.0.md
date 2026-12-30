# 0.17.0 Beta release validation

The candidate was built from the `develop` working tree based on `9b0444a`. The verified source tree was committed as `b9bbc3353c181f338a9538807caef0ad1634b310` and tagged by the public [v0.17.0-beta prerelease](https://github.com/shiomaa/imorph-launcher/releases/tag/v0.17.0-beta). The prepared local files are in `dist/0.17.0/`.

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

Passed after publication. GitHub reported the prerelease flag, exact asset names, sizes and digests. Both executables, checksum file and release notes downloaded from the public endpoint matched the bundle. The unmodified 0.16.4 Beta EXE discovered, downloaded and installed the public 0.17.0 setup in isolated Windows PE. The new launcher restarted, the installed and backup hashes matched, three fixture settings remained byte-identical, and no staged executable or custom channel remained. The next GitHub check reported 0.17.0 current in English.

The develop and tag workflow runs both completed successfully on the tagged commit. [Develop CI](https://github.com/shiomaa/imorph-launcher/actions/runs/52796334867), [tag CI](https://github.com/shiomaa/imorph-launcher/actions/runs/52799250525).
