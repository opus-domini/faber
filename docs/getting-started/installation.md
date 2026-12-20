# Install Faber

Faber ships one static binary for Linux and macOS, on amd64 and arm64. The [browser UI](../guides/spec-ui.md) is built in. You need no Go or Node installation to use it, and the repository you adopt can use any toolchain.

## Install the latest release

```bash
curl -fsSL https://raw.githubusercontent.com/opus-domini/faber/main/install.sh | bash
```

The installer downloads the [release](https://github.com/opus-domini/faber/releases) for your platform, verifies its SHA-256 checksum and places `faber` in `~/.local/bin`. It never uses `sudo` and never edits your shell profile. It needs Bash, curl, tar, awk and either `sha256sum` or `shasum`.

Prefer to read a script before running it? Download it first.

```bash
curl -fsSL https://raw.githubusercontent.com/opus-domini/faber/main/install.sh -o install-faber.sh
less install-faber.sh
bash install-faber.sh --release
```

| Option | Effect |
|---|---|
| `--version vX.Y.Z` | Install that release instead of the latest one. |
| `--install-dir DIR` | Install to another directory. |
| `--no-completion` | Skip shell completion. |

When piping, pass options after `bash -s --`, as in `… | bash -s -- --version vX.Y.Z`.

## Check the installation

```bash
faber version
```

The command prints the version and the commit it was built from. If the shell cannot find `faber`, add `~/.local/bin` to your `PATH`.

Run `faber version --json` before relying on project commands. `capabilities` lists the available verbs. For a guarded action, inspect `authoring.limits` and the matching row in `authoring.operations`. Check the role, command, subject, action, fields, selectors and relationships. An older binary may offer an editor without the action you need. Stop before project access if support is missing. A row with `default: false` still needs explicit opt-in for that operation.

## Shell completion

The installer sets up completion for bash, zsh and fish. For zsh, add `fpath=(~/.local/share/zsh/site-functions $fpath)` before `compinit`. For a manual setup, `faber completion <shell>` prints the script.

## Verify the signature

Each release publishes checksums signed with Sigstore. The installer checks the archive digest. To check the signature as well, follow [Verify a downloaded release](../internals/releasing.md#verify-a-downloaded-release).

## Build from source

Contributors build with Go, Node and Make. See `mise.toml` for the Go and Node versions. When reading documentation from a development branch, build from that same checkout to try changes that have yet to ship.

```bash
git clone https://github.com/opus-domini/faber.git
cd faber
make build
bin/faber ui --port 0
```

Open the printed address to explore Faber's own specs. Stop the server with Ctrl+C. Run `make install` to build and copy the binary to `~/.local/bin`.

The build uses Node to bundle the UI before Go embeds it in the binary. A Go-only build from a clean checkout lacks that bundle. Other commands still work, but `faber ui` will ask for a release binary or a full build.

**Next:** [Adopt a repository](adoption.md) or [try the tutorial](quickstart.md) in an empty directory.
