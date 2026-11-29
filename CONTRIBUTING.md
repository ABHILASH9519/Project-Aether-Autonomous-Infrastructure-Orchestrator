# Contribution and branch policy

AETHER is maintained directly on the main branch at the repository owner's request. Do not create development branches for this repository. Keep commits focused, verify the remote main HEAD after pushing, inspect the GitHub Actions results, and fix failures with additional commits to main. Never rewrite main history or disable a test to obtain a passing build.

The two historical feature branches were compared with main before retirement; both have zero unique commits. The narrowly scoped retirement workflow checks their exact historical SHA and merged ancestry and uses an atomic, lease-protected ref deletion. It cannot delete main or an unexpected branch. The workflow verifies that main remains unchanged.

For a new release candidate, follow the [exact-revision checklist](docs/release-checklist.md). A published release tag is a source reference, not a development branch; retain it.
