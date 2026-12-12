# Build a Go service

You will create `flag-service`, run the same checks as a pull request and make a request to a local HTTP endpoint. If you already have a Go repository, follow [adoption](/getting-started/adoption.md) after installation.

## 1. Install Faber

Choose a [release](https://github.com/opus-domini/faber/releases) for everyday use. The installer verifies the archive checksum, writes to `~/.local/bin` by default and offers completion for bash, zsh and fish. Review the script before running it as your own user.

```bash
curl -fsSL https://raw.githubusercontent.com/opus-domini/faber/main/install.sh -o install-faber.sh
less install-faber.sh
bash install-faber.sh --release
faber version --json
```

If the command is missing, add `~/.local/bin` to `PATH`. Use `--version vX.Y.Z` for a specific release, `--install-dir DIR` for a custom location and `--no-completion` to skip shell setup. The script leaves your shell profile alone. For zsh, add `fpath=(~/.local/share/zsh/site-functions $fpath)` before `compinit`. For signature verification, see [Verify a downloaded release](/reference/releasing.md#verify-a-downloaded-release).

**Working from a checkout?** These pages describe the source tree. To follow them before the next release, run `make build` in a clone and then `export PATH="$PWD/bin:$PATH"`. Use `./install.sh --from-source` for a local install. The source installer uses a release version only on a clean checkout at an exact `vX.Y.Z` tag. A `dev` build can create a fresh project and preview upgrades to released projects. [Version rules](/guide/upgrades.md#choose-the-binary) explain which operations require a release.

## 2. Create a Project

Use a directory where you keep your projects. Adding `--dry-run --json` first will show the file list without creating anything.

```bash
faber new flag-service --cli --api --storage
cd flag-service
```

`--cli` adds the command line, `--api` adds HTTP and a bare `--storage` selects SQLite. You can start with just `faber new my-tool`. Run `faber new --interactive` to explore the choices in a terminal.

Follow the code from `cmd/flag-service/main.go` to `internal/cli/` and `internal/api/`. The server depends on a storage interface. The linter checks where the SQLite driver may be imported. Inspect `.golangci.yml` for that rule and `.faber.json` for the declaration `storage:sqlite`.

## 3. Build and check the project

The generated `mise.toml` pins the tools. Use an activated mise shell. Without shell activation, run `mise exec -- faber doctor` and prefix Make commands with `mise exec --`. If prompted, review the project’s tool configuration before trusting it.

```bash
mise install
faber doctor
make tidy
make ci-fast
faber check .
```

- **Toolchain.** `doctor` checks Go, Git, Make and golangci-lint. Without mise, install the versions in `mise.toml` manually and skip `mise install`. On Linux the race detector also needs cgo and a C compiler. Check those separately.
- **Build.** `make tidy` resolves modules on first use. `make ci-fast` checks formatting, dependencies, lint, tests, documentation and the build. Expect `bin/flag-service` and a successful exit.
- **Structure.** Look for `cap-sqlite-depguard` and zero failed rules in the audit. The audit reads the configuration. The build actually runs the linter.

If the first build fails, follow [common failures and fixes](/guide/troubleshooting.md#common-failure-modes-and-fixes). With `--web`, provision Node and npm and run `make build-web` before the first Go build.

## 4. Make the first request

Start the service with `make run`. It listens on loopback and creates the ignored file `flag-service.db`. Leave it running and use another terminal.

```bash
curl -fsS http://127.0.0.1:8080/healthz
```

Look for `"status":"ok"`. The handler also checks storage. A `503` means you should inspect the database connection. Stop the service with Ctrl+C. [Run the service locally](/guide/evolving-apps.md#run-the-service-locally) covers port overrides and in-memory storage.

Review the generated files before making a baseline commit under your repository’s Git policy. A baseline makes the first feature diff easy to review. Continue with [Prove a check works](/guide/verification.md) or [Understand the starter](/guide/project-blueprint.md).

## Customize your next project

Run each example from the parent directory. One chooses a PostgreSQL adapter and an embedded web UI. The other sets English documentation and Brazilian Portuguese specifications.

```bash
faber new billing-api --module github.com/acme/billing-api --cli --storage postgres --web
faber new orders-api --api --docs-lang en --specs-lang pt-BR
```

Set [team defaults](/reference/cli.md#environment-variables) for the module prefix, author and languages. The [skills catalog](/reference/skills.md#using-skills-with-your-agent) explains optional integrations.

### GitHub Actions CI Integration

The generated workflow runs `make ci-fast` on pull requests and adds `make vuln` on the main branch. If your team wants a separate structural audit, set the repository variable `FABER_VERSION` to the reviewed release tag matching the manifest. Pin the installer and the binary together. Add these steps after checkout.

```yaml
- name: Install the reviewed Faber release
  env:
    FABER_TAG: ${{ vars.FABER_VERSION }}
  run: |
    set -euo pipefail
    test -n "$FABER_TAG"
    curl -fsSL "https://raw.githubusercontent.com/opus-domini/faber/$FABER_TAG/install.sh" \
      | bash -s -- --no-completion --version "$FABER_TAG"
    echo "$HOME/.local/bin" >> "$GITHUB_PATH"

- name: Audit repository structure
  run: faber check . --json
```

A moving version can change the checks on an unrelated pull request. Coordinate the pin with [each upgrade](/guide/upgrades.md). For a pin that changes in the same diff, place the reviewed literal tag directly in `env`.
