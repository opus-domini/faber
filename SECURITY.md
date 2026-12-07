# Security Policy

## Security Model

Faber is designed to operate safely on both newly created and untrusted brownfield Go repositories:

- **Kernel-enforced root confinement (`os.OpenRoot`):** all target repository reads and writes flow through `internal/safefs`, which confines file operations to the target repository root using Go's `os.OpenRoot` and explicitly rejects symlinks in both ancestor directories and leaf files before mutating anything on disk.
- **Atomic writes and all-or-nothing preflight:** managed harness files and `.faber.json` are written through `WriteFileAtomic` (creating a unique temp file with `O_CREATE|O_EXCL` inside `os.Root`, setting file permissions, and atomically renaming into place). Both `faber init` and `faber update` complete a full preflight check before writing a single byte, preventing partial writes or truncated manifests on conflict or interruption.
- **Zero telemetry and zero network calls during operation:** `faber new`, `faber init`, `faber check`, `faber update`, `faber doctor`, `faber version`, and `faber completion` run 100% locally with embedded templates (`//go:embed`). Faber never sends telemetry, checks for updates automatically, or makes outbound network requests during repository operations.
- **Minimal supply-chain surface:** `faber` is compiled as a static binary (`CGO_ENABLED=0`) with 1 direct dependency (`github.com/spf13/cobra`). Vulnerability scanning runs via `govulncheck` (`make vuln` / `make ci-full`), CI and release workflows harden checkout with `persist-credentials: false`, least-privilege `permissions`, and SHA-pinned GitHub Actions, `./install.sh --release` verifies downloaded release archives against `faber-<version>-checksums.txt`, and every published release ships CycloneDX SBOMs plus a keyless Sigstore `cosign` bundle (`faber-<version>-checksums.txt.bundle`) signed via GitHub Actions OIDC.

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
