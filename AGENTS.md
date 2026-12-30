# iMorph Launcher — repository working agreements

This is a lightweight native Windows x64 launcher written in Go. The owner prefers concise Russian communication and minimal manual involvement.

- Work on the development branch or a dedicated feature branch based on it. Inspect the local working tree and remote changes before editing; preserve unrelated user work. Do not force-push or rewrite shared history.
- Read ROADMAP.md, docs/RELEASE_CHECKLIST.md and the current task in docs/NEXT_TASK.md when asked to continue development. Treat that task as the current shared handoff, not permission for unrelated changes.
- Preserve the accepted compact UI, bilingual behavior, existing game/edition profiles and no-resident-service design. Prefer small, testable fixes and no unnecessary dependencies.
- Never alter the user's live WoW installation, WTF, unrelated addons, personal files or production launcher configuration for tests. Use isolated synthetic fixtures, temporary directories and disposable test environments. Ask before physical-device tests, system changes or destructive actions.
- Run the appropriate build and test commands from build.py and .github/workflows/ci.yml, inspect the final diff, and preserve the existing verification and publication gates. Do not bypass a failing test. Report untested behavior and distinguish local, CI and real-game tests.
- Do not expose credentials, bundle original iMorph binaries, or claim publisher authenticity merely from a locally computed checksum. No new release or tag without explicit authorization and completed relevant release checks.
- Record meaningful findings, exact test results, residual risks and next steps in repository documentation; use the shared task file for handoffs. Ask the owner only for genuinely necessary decisions or actions, using plain Russian.
