# Security policy

## Security model

- **Confined access.** Faber uses `os.Root` for repository file operations and checks managed paths for symlinks. Commands work on the nearest adopted directory, or on the one named with `-C`. Avoid concurrent changes to its directory layout.
- **Preflight and atomic writes.** `init` and `update` inspect every managed path before applying a batch. Conflicts stop adoption. Only `update --force` can replace local edits to previously managed files. Review the affected paths before using it. Individual files are published atomically. A failed batch can leave some completed writes. Inspect the working tree before retrying.
- **Execution.** The CLI never runs project code, transmits telemetry or checks for updates. The optional `docs serve` command listens on loopback. Only preview documentation you trust. Browsers execute scripts from the site and fetch dependencies from a CDN.
- **Local cleanup.** `work clean` deletes the disposable workspace in an adopted repository. Use `--dry-run` to confirm the target. Store private notes and reference material separately.
- **Releases.** The release workflow checks mainline CI for the release revision before signing the checksums with Sigstore. The installer checks the archive digest. Follow the [verification guide](docs/internals/releasing.md#verify-a-downloaded-release) to verify the signature.

## Supported versions

Security fixes land on `main` and ship in the next release.

| Version | Supported |
|---|---|
| Latest release | Yes |
| Earlier releases | No. Upgrade to the latest. |

## Reporting a vulnerability

Please **do not** report security vulnerabilities through public GitHub issues, pull requests, or discussions.

Report vulnerabilities privately using GitHub Security Advisories:

- **Advisory form:** https://github.com/opus-domini/faber/security/advisories/new

To help triage and fix the issue quickly, please include:

1. The affected `faber` version (`faber version --json`) and operating system.
2. Clear reproduction steps or a minimal proof of concept (for example, a symlink traversal path, manifest parsing edge case, or installer verification issue).
3. Your assessment of potential impact and any suggested remediation.

We will acknowledge your report, investigate and validate the impact, prepare a fix, and coordinate disclosure through the GitHub Security Advisory once a patch is ready.
