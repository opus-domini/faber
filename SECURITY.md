# Security Policy

## Security Model

Faber is designed to operate safely on both newly created and untrusted brownfield Go repositories:

- **Root confinement (`os.OpenRoot`):** `faber` opens the target repository as a Go `os.Root` and reads and writes repository files through that handle, so `..` components and symlinks cannot resolve outside the repository root. Writes go through `internal/safefs`, which also rejects symlinks in ancestor directories and at the leaf before mutating anything on disk.
- **Per-file atomic writes and two-phase preflight:** every file `faber` writes, including managed harness files and `.faber.json`, goes through `WriteFileAtomic`: a unique `O_CREATE|O_EXCL` temp file inside the `os.Root`, permissions set, then a rename into place. An interrupted write leaves the old or the new content at the target path, never a truncated file. Writes are atomic per file, not across files, and are not fsynced, so power loss is out of scope. `faber init` and `faber update` classify every managed file before writing: both stop before the first write if any conflict remains. `--force` permits replacement of local edits. It cannot bypass schema or version checks. Older releases can still exhibit their original behavior, so [pin the binary](docs/guide/upgrades.md#choose-the-binary).
- **No telemetry and no network calls:** `faber` sends no telemetry and never checks for updates. Its own Go code (outside tests) imports neither `net` nor `net/http`, and all templates are embedded in the binary (`//go:embed`). The binary links `net` only because `github.com/spf13/pflag` imports it for IP-typed flags. `faber check`, `faber init`, `faber update`, `faber version`, and `faber completion` start no other process. Two commands run local programs:
  - `faber new` runs `git init -b main` in the new repository; pass `--git-init=false` to skip it.
  - `faber doctor` runs a version probe for each tool it finds on `PATH` (`go`, `git`, `make`, `golangci-lint`, `mise`, `govulncheck`, `node`, and `npm`). It also reads, without writing, the nearest `go.mod` in the current directory or above it, refusing a symlinked `go.mod`.

  Those programs follow their own network settings: for example, `go version` tries to download a newer Go toolchain when the current directory's `go.mod` requires one and `GOTOOLCHAIN` allows it.
- **Minimal supply-chain surface:** `faber` is compiled as a static binary (`CGO_ENABLED=0`) with two direct module dependencies (`github.com/spf13/cobra` and `golang.org/x/mod`). `govulncheck` scans for known vulnerabilities (`make vuln`), and CI runs that scan on every push to `main` after the fast gate passes; the release workflow's `release-gate` job stops publication unless that mainline CI run succeeded on the release commit. CI and release workflows check out code with `persist-credentials: false`, grant least-privilege `permissions`, and pin every GitHub Action to a commit SHA.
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
