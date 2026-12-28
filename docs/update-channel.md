# Launcher update channel

Starting in 0.13.1, the settings update button checks the fixed public GitHub repository if no custom signed channel is configured. Only published versioned releases (vX.Y[.Z] or vX.Y[.Z]-beta for prereleases), with the matching setup executable, uploaded state, size and GitHub-provided SHA-256, are accepted. Drafts and Actions artifacts are never installed. The user must confirm before execution. The installer checks the downloaded bytes again and replaces the launcher, not the game.

This default channel trusts GitHub and the repository maintainers, and does NOT provide an independent digital signature. The separately configured Ed25519 channel remains supported; signature or configuration failures never fall back to the default channel.

Release procedure: use a successful CI build, manually test Windows, publish a versioned prerelease with the exact setup filename and SHA256SUMS.txt. Never replace a released version with different bytes. Increment the version in the launcher and installer. Do not publish original game binaries or private keys.

0.12 and earlier previews require one manual installation of a newer build before the new channel can be used. The complete update handoff still needs Windows testing. Enable two-factor authentication on the repository owner account.

0.13.6: automatic release discovery runs once per startup. The persistent Settings button performs a fresh check on demand. No recurring network polling or resident updater is used.
