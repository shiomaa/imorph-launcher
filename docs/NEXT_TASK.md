# Shared handoff — 0.17.0 Beta to 1.0 RC

Updated 2026-12-30. Published baseline: `v0.17.0-beta` at `b9bbc335`. The RC audit started from develop commit `490c871`.

The [RC audit](RC_AUDIT_0.17.0.md) records the verified public update from 0.16.4 Beta, both successful release CI runs, and the development checks. The ZIP inspection stall was reproduced and its read-only preflight moved off the window thread. The published tag and release files are unchanged.

## Next development task

1. Reproduce and measure remaining synchronous extraction, manifest revalidation, addon preparation and launch/process checks on synthetic Windows fixtures. Move work off the UI thread only after confirming a stall and preserving mutation exclusion, game-closure checks and recovery.
2. Extend the resource sample to the 30-minute checklist run and cover repeated dialogs and profile switches. Keep in-game frame-time and patch-cycle tests separate and coordinate access to a legitimate test client with the owner.
3. Keep the remaining localization, filesystem race and release signing gates visible. Add targeted cases when new defects are reproduced. Record local results separately from GitHub Actions and real-game tests.

No new features or cosmetic redesign. Do not publish a release as part of this task. If the owner needs to do something, specify the single practical action and reason. Otherwise continue through the ordered tasks within the current session and report results, including any blockers. Preserve the existing working installation.

## Handoff protocol

Before starting: inspect current local and remote state and reconcile unrelated changes without overwriting them. After completing work: record the commit(s), commands/results, remaining risks, and the next proposed step here or in a linked report. The independent reviewer can inspect these results on GitHub in a later chat turn. This file does not automatically start a Codex session.
