# GetMostRecent

`gmr` moves the most recently created files from one directory to another
directory. The main use: pull the files you just downloaded into the directory
you are working in.

```sh
gmr          # move the newest file in ~/Downloads to the current directory
gmr 3        # move the 3 newest files
gmr -f ~/Documents -t ~/Desktop 2
```

`gmr` and `get-most-recent` are the same program.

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
- **Output**: the destination path of each moved file, one per line, newest
  first.
- **Exit codes**: `0` success, `1` the move failed, `2` the command line was
  not valid.

Incomplete downloads (for example, `.crdownload` files) get no special
treatment. If a download is still in progress, `gmr` can select the partial
file.

## Install

Requires [Go](https://go.dev/dl/).

```sh
go install github.com/zparmley/GetMostRecent/cmd/...@latest
```

Or, from a clone of this repository: `go install ./cmd/...`

This installs `gmr` and `get-most-recent` into `$(go env GOPATH)/bin`.

## Platform support

macOS only for now. The code builds on Linux and Windows, but reading the
creation time is not implemented there yet, so `gmr` exits with an error.

## Roadmap

- Linux and Windows support.
- `--by`: select the recency metric (creation time or modification time).
- `--lte`: ask for "up to N files", so that fewer files is not an error.
- An option to skip incomplete downloads.
- Prebuilt binaries, a `curl ... | sh` installer, and a Homebrew formula.

## Development

```sh
go test ./...
go vet ./...
```

The code has no third-party dependencies. `cmd/gmr` and `cmd/get-most-recent`
are entry points; the logic is in `internal/gmr`.

### Releasing

A push of a version tag publishes a GitHub Release with prebuilt macOS
binaries:

```sh
git tag v0.1.0
git push origin v0.1.0
```

The `release` workflow (`.github/workflows/release.yml`) runs the tests and
then [GoReleaser](https://goreleaser.com) (`.goreleaser.yaml`). To test the
release build without publishing, run
`goreleaser release --snapshot --clean`.

### Public repository

This repository is public. Do not commit secrets, credentials, personal data,
or machine-specific paths. Every dependency and asset must have a license that
is compatible with the MIT License.

## License

[MIT](LICENSE)
