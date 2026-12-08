# Security Policy

## Security Model

Faber is designed to operate safely on both newly created and untrusted brownfield Go repositories:

- **Root confinement (`os.OpenRoot`):** `faber` opens the target repository as a Go `os.Root` and reads and writes repository files through that handle, so `..` components and symlinks cannot resolve outside the repository root. Writes go through `internal/safefs`, which also rejects symlinks in ancestor directories and at the leaf before mutating anything on disk.
- **Per-file atomic writes and two-phase preflight:** every file `faber` writes, including managed harness files and `.faber.json`, goes through `WriteFileAtomic`: a unique `O_CREATE|O_EXCL` temp file inside the `os.Root`, permissions set, then a rename into place. An interrupted write leaves the old or the new content at the target path, never a truncated file. Writes are atomic per file, not across files, and are not fsynced, so power loss is out of scope. `faber init` and `faber update` classify every managed file before writing: `init` writes nothing when any file conflicts and `--force` is absent, while `update` applies only the non-conflicting files, records their hashes, and keeps `faber_version` unchanged until the conflicts are reverted or overwritten with `--force`.
- **Zero telemetry and zero network calls during operation:** `faber new`, `faber init`, `faber check`, `faber update`, `faber doctor`, `faber version`, and `faber completion` run 100% locally with embedded templates (`//go:embed`). Faber never sends telemetry, checks for updates automatically, or makes outbound network requests during repository operations.
- **Minimal supply-chain surface:** `faber` is compiled as a static binary (`CGO_ENABLED=0`) with 1 direct dependency (`github.com/spf13/cobra`). `govulncheck` scans for known vulnerabilities (`make vuln`), and CI runs that scan on every push to `main` after the fast gate passes; the release workflow's `release-gate` job stops publication unless that mainline CI run succeeded on the release commit. CI and release workflows check out code with `persist-credentials: false`, grant least-privilege `permissions`, and pin every GitHub Action to a commit SHA.
- **Signed releases:** every published release ships per-archive SPDX JSON SBOMs, a SHA-256 checksums manifest (`faber-<version>-checksums.txt`), and a keyless Sigstore `cosign` bundle over that manifest (`faber-<version>-checksums.txt.bundle`), signed via GitHub Actions OIDC. `install.sh` verifies the downloaded archive against the checksums manifest but not the `cosign` signature; [Releasing and Verification](docs/reference/releasing.md#verify-a-downloaded-release) shows how to verify both.

## Supported Versions

Security fixes are applied to the latest release and the `main` branch:

| Version | Supported |
|---|---|
| `main` / latest release | Yes |
| Older pre-release snapshots | No |

## Reporting a Vulnerability

Please **do not** report security vulnerabilities through public GitHub issues, pull requests, or discussions.

Report vulnerabilities privately using GitHub Security Advisories:

- **Advisory form:** https://github.com/opus-domini/faber/security/advisories/new

To help triage and fix the issue quickly, please include:

1. The affected `faber` version (`faber version --json`) and operating system.
2. Clear reproduction steps or a minimal proof of concept (for example, a symlink traversal path, manifest parsing edge case, or installer verification issue).
3. Your assessment of potential impact and any suggested remediation.

We will acknowledge your report, investigate and validate the impact, prepare a fix, and coordinate disclosure through the GitHub Security Advisory once a patch is ready.
