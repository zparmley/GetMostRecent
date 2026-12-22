<h1 align="center">
  <img src="assets/logo.png" alt="GetMostRecent" width="640">
</h1>

`gmr` moves the most recently created files from one directory to another
directory. The main use: pull the files you just downloaded into the directory
you are working in.

```sh
gmr          # move the newest file in ~/Downloads to the current directory
gmr 3        # move the 3 newest files
gmr -f ~/Documents -t ~/Desktop 2
```

## Usage

```text
gmr [options] [number]
```

| Argument or option | Meaning | Default |
|---|---|---|
| `number` | Number of files to move | `1` |
| `-f`, `--from <dir>` | Directory to move files from | `~/Downloads` |
| `-t`, `--to <dir>` | Directory to move files to | `.` |
| `-a`, `--all` | Include hidden files (names that start with `.`) | off |
| `--force` | Overwrite files in the destination that have the same name | off |
| `--show` | Show the files that would be moved; move nothing | off |
| `--version` | Show the version | |
| `-h`, `--help` | Show help | |

Options and `number` can be in any order: `gmr 3 -t ..` and `gmr -t .. 3` are
equal.

## Behavior

- **Recency** is the creation time of the file. A later edit does not change
  the order. A file that you move into a directory keeps its original creation
  time, so an old file that you moved into `~/Downloads` today is still old.
- **Only regular files** are moved. `gmr` never moves directories or symbolic
  links.
- **Hidden files** are skipped unless you pass `--all`.
- **All or nothing**: `gmr` checks everything before it moves the first file.
  It moves nothing and exits with an error if:
  - the source directory holds fewer eligible files than `number`, or
  - the destination already holds a file with the same name (pass `--force` to
    overwrite).
- **Preview**: `--show` does every check and prints the source path of each
  file that would be moved, newest first, but moves nothing. It fails in the
  same cases as a real move.
- **Output**: the destination path of each moved file, one per line, newest
  first.
- **Exit codes**: `0` success, `1` the move failed, `2` the command line was
  not valid.

Incomplete downloads (for example, `.crdownload` files) get no special
treatment. If a download is still in progress, `gmr` can select the partial
file.

## Install

On macOS (Apple Silicon or Intel):

```sh
curl -fsSL https://raw.githubusercontent.com/zparmley/GetMostRecent/main/install.sh | sh
```

The script downloads the latest release binary, verifies its checksum, and
installs `gmr` into `~/.local/bin`. It does not use `sudo`. To update, run the
same command again. To uninstall, delete `~/.local/bin/gmr`.

| Variable | Meaning | Default |
|---|---|---|
| `GMR_INSTALL_DIR` | Directory to install into | `~/.local/bin` |
| `GMR_VERSION` | Release to install (for example, `v0.1.0`) | latest |

For example: `curl -fsSL ... | GMR_INSTALL_DIR=/usr/local/bin sh`

### With Go

```sh
go install github.com/zparmley/GetMostRecent/cmd/gmr@latest
```

This builds `gmr` and installs it into `$(go env GOPATH)/bin`.

## Platform support

macOS only for now. The code builds on Linux and Windows, but reading the
creation time is not implemented there yet, so `gmr` exits with an error.

## Roadmap

- Linux and Windows support.
- `--by`: select the recency metric (creation time or modification time).
- `--lte`: ask for "up to N files", so that fewer files is not an error.
- An option to skip incomplete downloads.
- A Homebrew formula.

## Development

Tasks run with [go-task](https://taskfile.dev) (`brew install go-task`). Run
`task` to list them.

| Task | What it does |
|---|---|
| `task test` | Run `go vet` and the tests |
| `task build` | Build `gmr` into `bin/` |
| `task install` | Install `gmr` from the working tree |
| `task snapshot` | Run the full release build locally, without publishing (needs `goreleaser`) |
| `task release:patch` | Release the next patch version (`v1.2.3` to `v1.2.4`) |
| `task release:minor` | Release the next minor version (`v1.2.3` to `v1.3.0`) |
| `task release:major` | Release the next major version (`v1.2.3` to `v2.0.0`) |
| `task release:watch` | Follow the release workflow (needs `gh`) |

Each task is a short wrapper; without go-task, run the commands in
`Taskfile.yml` directly.

The code has no third-party dependencies. `cmd/gmr` is the entry point; the
logic is in `internal/gmr`.

### Releasing

The latest `vX.Y.Z` git tag is the version; no file holds it. A release task
(`scripts/release.sh`):

1. Checks that `main` is clean and equal to `origin/main`.
2. Runs the tests.
3. Computes the next version, shows it with the commits since the last
   release, and asks for confirmation.
4. Creates and pushes the tag.

The pushed tag starts the `release` workflow
(`.github/workflows/release.yml`), which runs
[GoReleaser](https://goreleaser.com) (`.goreleaser.yaml`) and publishes a
GitHub Release with prebuilt macOS binaries.

Never move or reuse a version tag. Fix a bad release with a new version.

### Public repository

This repository is public. Do not commit secrets, credentials, personal data,
or machine-specific paths. Every dependency and asset must have a license that
is compatible with the MIT License.

## License

[MIT](LICENSE)
