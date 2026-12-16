# Install Faber

Faber is one static binary for Linux and macOS, on amd64 and arm64. It needs no runtime. The repository you adopt needs no particular language or toolchain.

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

A script reads the same facts as JSON. `faber version --json` lists every command the binary supports under `capabilities`, so automation can confirm a command exists before it relies on it.

## Shell completion

The installer sets up completion for bash, zsh and fish. For zsh, add `fpath=(~/.local/share/zsh/site-functions $fpath)` before `compinit`. For a manual setup, `faber completion <shell>` prints the script.

## Verify the signature

Each release publishes checksums signed with Sigstore. The installer checks the archive digest. To check the signature as well, follow [Verify a downloaded release](../internals/releasing.md#verify-a-downloaded-release).

## Build from source

Contributors build with Go, Node and Make. The versions are pinned in `mise.toml`. Node builds the interface of [`faber ui`](../reference/cli.md#faber-ui) and nothing else.

```bash
git clone https://github.com/opus-domini/faber.git
cd faber
make install
```

`make install` builds the interface, then `bin/faber` with the interface inside it, and copies the binary to `~/.local/bin`. A binary built by `go install`, or by `go build` where `make build` never ran, lacks the interface: it refuses `faber ui` and runs every other command.

**Next:** [Adopt a repository](adoption.md) or [try the tutorial](quickstart.md) in an empty directory.
