# Shared handoff — 0.17.0 Beta to 1.0 RC

Updated 2026-12-30. Baseline: published v0.17.0-beta, develop commit b9bbc3353c181f338a9538807caef0ad1634b310.

The owner reports that the updated launcher on their PC appears to work normally. The exact update route has not been independently established. The review found substantial localization, recovery and installer improvements. Release API digests for both EXEs matched docs/RELEASE_VALIDATION_0.17.0.md. The new GitHub Actions runs 52796334867 and 52799250525 were still queued at the time of this review. Do not count these as passing until verified.

## Next development task

1. Reconcile CI and release validation. Inspect both runs and investigate failures or queue blockers. Verify the public 0.16.4 → 0.17.0 GitHub updater in an isolated Windows fixture if it has not already been demonstrated. Do not repeat this on the owner's working installation.
2. Review remaining synchronous work on the Win32 UI thread (ZIP inspection, hashing, extraction, process checks and preparation). Fix reproducible stalls using serialized, bounded work and correct UI-thread result handling. Preserve cancellation and mutation exclusion; do not make a broad rewrite without evidence.
3. Review Russian/English coverage, including dynamic status and diagnostic strings, rare errors, dialogs, keyboard navigation, and text fit. Keep stable internal action/status identifiers independent of display language. Restart-to-apply is acceptable for now.
4. Measure idle/active/minimized CPU, RAM, handle and GDI object counts using documented repeatable Windows tests. Look for monotonic growth across repeated operations. Do not claim FPS neutrality without actual measurements; real WoW tests require separate owner coordination.
5. Revisit remaining recovery, filesystem and provenance gaps from docs/STABILITY_AUDIT_0.16.4.md. Keep conservative behavior for ambiguous recovery, unrecognized data and failed checks. Independent signing and physical-storage limitations must remain accurately documented.
6. Run regression tests, update the roadmap/checklist against actual evidence, and save a concise findings and test report in docs. State what is ready for RC and what is not.

No new features or cosmetic redesign. Do not publish a release as part of this task. If the owner needs to do something, specify the single practical action and reason. Otherwise continue through the ordered tasks within the current session and report results, including any blockers. Preserve the existing working installation.

## Handoff protocol

Before starting: inspect current local and remote state and reconcile unrelated changes without overwriting them. After completing work: record the commit(s), commands/results, remaining risks, and the next proposed step here or in a linked report. The independent reviewer can inspect these results on GitHub in a later chat turn. This file does not automatically start a Codex session.
