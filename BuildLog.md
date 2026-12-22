# GetMostRecent Build Log

This is the build log for GetMostRecent.

**Stop!** Before contributing to this file, **read and understand**
`BuildLogGuidelines.md`. Reading `BuildLogGuidelines.md` also explains how to
interpret this file.

## Current State

### Baseline

**Public open source repository (MIT License): every commit must be free of
secrets and private data, and every dependency and asset must have a license
compatible with MIT. Read the rules in [CLAUDE.md](CLAUDE.md) before every
commit.** The Go CLI (`gmr`) works on macOS and covers both
user stories; `go test ./...` passes and `go vet ./...` is clean. `v0.1.0`
is released, and the install script works; `--show` is not released yet.

### Living Docs

- [README.md](README.md) — Usage, behavior, install, platform support, and
  roadmap.
- [CLAUDE.md](CLAUDE.md) — Agent instructions, including the rules for a public
  open source repository (secrets, private data, license compatibility).
- [LICENSE](LICENSE) — MIT License.
- [.goreleaser.yaml](.goreleaser.yaml) and
  [.github/workflows/release.yml](.github/workflows/release.yml) — The release
  build and the workflow that runs it.
- [Taskfile.yml](Taskfile.yml) and [scripts/release.sh](scripts/release.sh) —
  The developer tasks and the release command.
- [install.sh](install.sh) — The `curl ... | sh` install script.

### Active Open Questions

None open.

### Next Steps

- Human: push the local commits and release `--show` with
  `task release:minor`.
- Human: check the logo in `README.md` on GitHub in the light theme and the
  dark theme.
- Check that Gatekeeper accepts the installed binary on one other Mac.
- Make `scripts/release.sh` handle the `/v2` module path for `v2.0.0` and
  later (D-036): at minimum refuse the release when the module path does not
  match the new major version; better, rewrite `go.mod` and the imports.
- Add a workflow that runs the tests on each push and pull request.
- Add a Homebrew formula (GoReleaser can generate it; this needs a tap
  repository and one access token as a repository secret).
- Implement `--lte` (D-016). Confirm the form with the human first; see the
  `Findings` of `2026-12-21.2`.
- Implement `--by created|modified` (D-017).
- Implement `birthTime` for Linux (`birthtime_linux.go`) and Windows
  (`birthtime_windows.go`), then add those platforms to `.goreleaser.yaml` and
  `install.sh`.

## 2026-12-21.0 Initial session

Author: zparmley, claude-code/claude-fable-5-2
Areas: cli, packaging, docs

### Summary

Added a build log (`BuildLogGuidelines.md` and `BuildLog.md`) to the existing
GetMostRecent project to track development across sessions. GetMostRecent is a
CLI (`get-most-recent`, `gmr`) that moves the most recent files from one
directory to another directory.

### Outcomes

- Created the build log (`BuildLog.md`) and added the build log guidelines
  (`BuildLogGuidelines.md`).
- Documented the initial GetMostRecent concept.
- Verification: The repository holds an uncommitted `uv` Python package skeleton
  (`pyproject.toml`, `src/getmostrecent/__init__.py`). The `getmostrecent` entry
  point only prints a placeholder message. No tests exist, and the skeleton was
  not run.

### Decisions

- **D-001**: Name the tool GetMostRecent, with the commands `get-most-recent`
  and `gmr` — Given by the human. The skeleton currently registers
  `getmostrecent` instead.
- **D-002**: The CLI takes three optional options: `-f`/`--from` (default
  `~/Downloads`), `-t`/`--to` (default `.`), and `-n`/`--number` (default `1`) —
  Given by the human.
- **D-003**: The default recency metric is the time a file was added to the
  source directory, not the time the file was modified — Given by the human.
  User Story 1 depends on download order.
- **D-004**: Support only `uv tool install` for now, and keep `curl ... | sh`
  and `brew install` possible — Given by the human. Early choices must not block
  later distribution methods.
- **D-005**: Build for macOS now, and keep other platforms possible — Given by
  the human. Early choices must not block multi-platform support.

### Open Questions

- **Q-001**: Which implementation language does GetMostRecent use: Python (the
  current skeleton), a compiled language (for example, Go or Rust), or a shell
  script? The answer affects `curl ... | sh` and `brew install` distribution and
  multi-platform support.
- **Q-002**: How does the CLI measure the time a file was added on each
  platform? macOS records a date added that is different from the creation time
  and the modification time. Linux and Windows do not record an equivalent
  value.
- **Q-003**: Which option name selects the recency metric (`added` or
  `modified`), and does the first version include the option?
- **Q-004**: Which directory entries are candidates to move? Decide for
  subdirectories, hidden files (for example, `.DS_Store`), and incomplete
  downloads (for example, `.crdownload`).
- **Q-005**: What does the CLI do when the destination already contains a file
  with the same name, or when the source directory contains fewer files than
  `--number`?

### Next Steps

- Resolve Q-001 (implementation language) before writing code.
- Implement the CLI with `--from`, `--to`, and `--number`, and add tests that
  cover User Story 1 and User Story 2.
- Register the `get-most-recent` and `gmr` commands, and write `README.md`.

### Changelog

- `BuildLogGuidelines.md` — Added the build log format, language, and workflow
  guidelines.
- `BuildLog.md` — Created the GetMostRecent build log and recorded the initial
  session.

### Additional Details

#### Initial Concept

GetMostRecent is a CLI with one purpose: move the most recent files from one
directory to another directory. The main use is to pull files that a browser
just downloaded into the current working directory.

The command names are `get-most-recent` and `gmr`. The CLI takes three options.
No option is required.

| Option | Meaning | Default |
|---|---|---|
| `-f`, `--from` | Directory to move files from | `~/Downloads` |
| `-t`, `--to` | Directory to move files to | `.` |
| `-n`, `--number` | Number of files to move | `1` |

Constraints and future direction:

- Distribution: `uv tool install` is sufficient for now. A later release must be
  able to support a `curl ... | sh` installer or `brew install`. Do not make a
  choice now that prevents those install methods.
- Platforms: only the current platform (macOS) must work now. Do not make a
  choice now that prevents support for other platforms.
- Recency metric: the default metric is the time a file was added to the source
  directory. A later release can add an option to select the metric (for
  example, `added` or `modified`).
- Implementation language: the repository starts as a Python package, but the
  language is not fixed. See Q-001.

#### User Story 1

The exploratory user story below illustrates the intended utility of
GetMostRecent as envisioned during this first session. Do not treat this user
story as a fixed specification.

1. The user downloads 3 files in Google Chrome.
2. The user opens a terminal and changes to some directory.
3. The user runs `gmr -n 3`.
4. The CLI moves the 3 files most recently added to `~/Downloads` into the
   current working directory.

#### User Story 2

The exploratory user story below illustrates the intended utility of
GetMostRecent as envisioned during this first session. Do not treat this user
story as a fixed specification.

1. The user creates 3 files in `~/Documents` with a text editor, in this order:
   `a.txt`, `b.txt`, `c.txt`.
2. The user opens a terminal and stays in the starting directory, `~`.
3. The user runs `gmr -f ~/Documents -t ~/Desktop -n 2`.
4. The CLI moves `b.txt` and `c.txt` from `~/Documents` to `~/Desktop`. `a.txt`
   stays in `~/Documents`.

## 2026-12-21.1 Switch to Go and implement the CLI

Author: zparmley, claude-code/claude-fable-5-2
Areas: cli, packaging, docs, licensing

### Summary

The human resolved Q-001 through Q-005. Replaced the Python skeleton with a Go
module and implemented the CLI with tests for both user stories. Declared the
project a public open source repository under the MIT License and recorded the
rules that this status puts on every commit.

### Outcomes

- **The project is a public open source repository under the MIT License.**
  The rules for secrets, private data, and license compatibility are in
  `CLAUDE.md` and apply to every commit.
- Removed the Python skeleton (`pyproject.toml`, `.python-version`,
  `src/getmostrecent/`).
- Implemented the CLI in Go. `gmr` and `get-most-recent` are the same program.
  - `gmr [options] [number]` with `-f`/`--from`, `-t`/`--to`, `-a`/`--all`,
    `--force`, and `-h`/`--help`.
  - The CLI checks all preconditions first. On an error, the CLI moves nothing.
  - The CLI prints the destination path of each moved file, newest first. Exit
    codes: `0` success, `1` move failed, `2` command line not valid.
- Wrote `README.md` with usage, behavior, install, and roadmap.
- Verification: `go test ./...` passes (11 tests in `internal/gmr`).
  `go vet ./...` is clean for `darwin`, and for `GOOS=linux` and
  `GOOS=windows`. A manual run of the built binaries in a temporary directory
  gave the expected results. The CLI was not run against the real
  `~/Downloads`.
- No commit exists. All files are untracked.

### Decisions

- **D-006**: Implement GetMostRecent in Go — A single static binary makes
  `curl ... | sh` and `brew install` simple, and Go compiles for macOS, Linux,
  and Windows from one machine. Until release tooling exists, install with
  `go install ./cmd/...`. (Rejected: Python, Rust, shell script; Resolves
  Q-001; Supersedes the `uv tool install` part of D-004)
- **D-007**: The recency metric is the creation time ("birth time") of the
  file — The human clarified that "added" meant "created". (Resolves Q-002;
  Supersedes D-003)
- **D-008**: The first version has no option to select the recency metric. The
  option is on the roadmap, with `modified` as the first metric to add after
  `created` — Given by the human. The option name is Q-007. (Resolves Q-003)
- **D-009**: Candidates are regular files only. The CLI never moves
  directories or symbolic links. The CLI skips hidden files (names that start
  with `.`) unless the user passes `-a`/`--all` — Given by the human; `--all`
  matches `ls -a`. Incomplete downloads (for example, `.crdownload`) get no
  special treatment for now, because a hidden exclusion rule is not obvious to
  users; an option to skip them is on the roadmap. (Resolves Q-004)
- **D-010**: If the destination holds a file with the same name, the CLI
  fails; `--force` overwrites. If the source directory holds fewer eligible
  files than `number`, the CLI fails — Given by the human. "Up to N files" is
  on the roadmap (Q-006). (Resolves Q-005)
- **D-011**: The CLI moves all requested files or none. The CLI checks the file
  count and all name collisions before the first move — Chosen by the agent. A
  partial move is hard for the user to undo. `--force` does not replace a
  directory.
- **D-012**: `number` is an optional positional argument, not an option.
  `gmr 3` and `gmr -t ../ 5` are valid — Given by the human. (Supersedes the
  `-n`/`--number` part of D-002)
- **D-013**: The project is open source under the MIT License and the
  repository is public — Given by the human. Every commit must be free of
  secrets and private data. Every dependency and asset must have a license
  compatible with MIT. The rules are in `CLAUDE.md`.
- **D-014**: Use only the Go standard library; no third-party dependencies —
  Chosen by the agent. No dependency means no license to check and a simpler
  build for Homebrew. (Rejected: `spf13/pflag` and `spf13/cobra` for option
  parsing)
- **D-015**: Module path `github.com/zparmley/GetMostRecent`, with entry points
  `cmd/gmr` and `cmd/get-most-recent` and all logic in `internal/gmr` — Chosen
  by the agent. `go install` names each binary after the directory of its
  `main` package, so two `cmd` directories give the two command names. The
  module path is an assumption (Q-008).

### Findings

- Go has no project generator like `uv init`. The standard start is
  `go mod init <module path>`. The `cmd/` and `internal/` layout is a
  convention, not a tool output.
- Go is installed through `mise` (`go 1.27.5`). A shell without `mise`
  activation does not have `go` on `PATH`; use `mise exec -- go ...`.
- `go mod init` wrote `go 1.27.5` to `go.mod`. This line is the minimum Go
  version for anyone who builds the module. The tests use `t.Chdir`, which
  needs Go 1.24 or later.
- The standard `flag` package stops at the first argument that is not an
  option. `parseArgs` in `internal/gmr/cli.go` calls `Parse` in a loop to allow
  `gmr 3 -t ..`. Limits of `flag`: single-dash long options (`-from`) are
  also accepted, and short options cannot be combined (`-af` is an error).
- Creation time is not the time a file arrived in a directory. A rename
  keeps the creation time, so an old file that the user moves into
  `~/Downloads` stays old. macOS also records a separate "date added"; the CLI
  does not use this value.
- Creation time is platform-specific in Go. `birthtime_darwin.go` reads
  `syscall.Stat_t.Birthtimespec`. `birthtime_other.go` returns
  `errors.ErrUnsupported` on every other platform. Linux needs `statx`
  (`golang.org/x/sys/unix`, BSD-3-Clause, or a raw system call); Windows has
  `syscall.Win32FileAttributeData.CreationTime` in the standard library.
- `os.Rename` fails with `syscall.EXDEV` when the source and the destination
  are on different filesystems. `moveFile` in `internal/gmr/move.go` then
  copies and removes. The tests cover `copyFile`, but no test moves a file
  across two real filesystems. The copy does not keep the creation time.
- The proposed syntax `<=4` (Q-006) does not work without quotes: the shell
  reads `<` as input redirection. `~4` is also not safe: `zsh` expands `~4` to
  a directory stack entry. `4?` and `4*` are glob patterns. An option (for
  example, `gmr 4 --up-to`) has no quoting problem.
- Candidates for the recency metric (Q-007), in addition to `created` and
  `modified`: `added` (the macOS "date added"; the best match for downloads,
  but macOS only), `accessed` (not reliable; many systems do not update the
  access time), and `changed` (the inode change time; on Linux, a rename
  updates this time, so it is close to `added`).

### Open Questions

- **Q-006**: Which syntax asks for "up to N files", so that fewer files is not
  an error? The human proposed `<=4`. See `Findings` for the shell problem with
  `<` and for the alternatives.
- **Q-007**: Which option name selects the recency metric, and which metrics
  does the option accept? The agent proposed `--by created|modified`.
- **Q-008**: Is `github.com/zparmley/GetMostRecent` the correct module path?
  The agent assumed this path; no GitHub repository exists yet.

### Next Steps

- Human: review the working tree against the public repository rules in
  `CLAUDE.md`, then make the first commit.
- Human: create the public GitHub repository and confirm the module path
  (Q-008).
- Resolve Q-006 and Q-007, then implement "up to N files" and the recency
  metric option.
- Implement `birthTime` for Linux (`birthtime_linux.go`) and Windows
  (`birthtime_windows.go`).
- Add a `--version` option and release tooling (prebuilt binaries, a
  `curl ... | sh` installer, a Homebrew formula).

### Changelog

- `pyproject.toml`, `.python-version`, `src/getmostrecent/` — Removed the
  Python skeleton (D-006).
- `go.mod` — Created the Go module.
- `cmd/gmr/main.go`, `cmd/get-most-recent/main.go` — Added the two entry
  points; both call `gmr.Main`.
- `internal/gmr/cli.go` — Added `Run`, `parseArgs`, the usage text, and the
  exit codes.
- `internal/gmr/move.go` — Added `Move`, `listCandidates`, `moveFile`, and
  `copyFile`.
- `internal/gmr/birthtime_darwin.go`, `internal/gmr/birthtime_other.go` —
  Added `birthTime` for macOS and a stub for other platforms.
- `internal/gmr/gmr_test.go` — Added unit tests with a fake creation time.
- `internal/gmr/stories_darwin_test.go` — Added tests for User Story 1 and
  User Story 2 against real creation times.
- `LICENSE` — Added the MIT License.
- `README.md` — Wrote usage, behavior, install, platform support, and roadmap.
- `CLAUDE.md` — Added the rules for a public open source repository.
- `.gitignore` — Replaced the Python rules with Go rules and secret file
  patterns.

## 2026-12-21.2 Resolve option names and module path

Author: zparmley, claude-code/claude-fable-5-2
Areas: cli, packaging, docs

### Summary

The human resolved Q-006, Q-007, and Q-008. This session changed no code. It
recorded the option names in `README.md` and made the first local commit.

### Outcomes

- All open questions are resolved.
- Made the first commit on `main`. The commit is local; no remote exists.
- Verification: `go test ./...` passes; `go vet ./...` is clean.

### Decisions

- **D-016**: The option `--lte` ("less than or equal") asks for "up to N
  files", so that fewer files is not an error — Given by the human. `--lte` is
  on the roadmap and is not implemented. (Rejected: the `<=4` argument syntax,
  because the shell reads `<` as input redirection; Resolves Q-006)
- **D-017**: The option `--by` selects the recency metric — Given by the human.
  `--by` is on the roadmap and is not implemented (D-008). (Resolves Q-007)
- **D-018**: The module path `github.com/zparmley/GetMostRecent` is correct —
  The human confirmed the repository name. (Resolves Q-008)
- **D-019**: Keep commits local for now. Do not create the GitHub repository,
  add a remote, or push until the human asks — Given by the human.

### Findings

- The form of `--lte` is not decided. The agent proposed `--lte <n>` (for
  example, `gmr --lte 4`) in place of the `number` argument, with an error if
  the user gives both. The alternative is a switch after the number
  (`gmr 4 --lte`). Also not decided: the exit code when `--lte` finds no
  eligible files (the agent proposed `0`).
- The Go module path in `go.mod` is also the import path in the source files
  and the address that `go install <path>/cmd/...@latest` downloads from. The
  module path must match the URL of the public repository.

### Next Steps

- Implement `--lte` (D-016). Confirm the form with the human first; see
  `Findings`.
- Implement `--by created|modified` (D-017).
- Implement `birthTime` for Linux (`birthtime_linux.go`) and Windows
  (`birthtime_windows.go`).
- Add a `--version` option and release tooling (prebuilt binaries, a
  `curl ... | sh` installer, a Homebrew formula).
- Human: create the public GitHub repository when ready. Until then, keep
  commits local (D-019).

### Changelog

- `README.md` — Named the planned options `--by` and `--lte` in the roadmap.

## 2026-12-22.0 Add the tag-triggered release workflow

Author: zparmley, claude-code/claude-fable-5-2
Areas: release, ci, cli, docs

### Summary

Added a GitHub Actions workflow that publishes a GitHub Release with prebuilt
macOS binaries when a version tag is pushed. GoReleaser builds the binaries.
Added the `--version` option, which the release build stamps with the tag. The
workflow has not run on GitHub yet; only a local snapshot build is verified.

### Outcomes

- The human created the public repository `github.com/zparmley/GetMostRecent`
  and pushed `main`.
- A push of a tag such as `v0.1.0` starts `.github/workflows/release.yml`. The
  workflow runs `go vet` and `go test`, builds `gmr` and `get-most-recent` for
  `darwin/arm64` and `darwin/amd64`, and publishes a release with
  `gmr_darwin_arm64.tar.gz`, `gmr_darwin_amd64.tar.gz`, and `checksums.txt`.
- `gmr --version` prints the version.
- Verification:
  - `go test ./...` passes and `go vet ./...` is clean.
  - `goreleaser check` passes (GoReleaser `2.20.6`).
  - `goreleaser release --snapshot --clean` builds both archives. The
    `arm64` binaries from the archive run and print the snapshot version.
  - **Not verified**: the workflow on GitHub. No tag exists and no release is
    published.
- The work is in a local commit. The agent did not push.

### Decisions

- **D-020**: Build release binaries in GitHub Actions when a version tag is
  pushed, not on a local machine — Chosen by the human. A build from the
  tagged commit is traceable and cannot include uncommitted changes.
  (Rejected: local release builds)
- **D-021**: Use GoReleaser (MIT License) to build, archive, and publish — One
  configuration file does the build matrix, archives, checksums, and release
  upload, and can later generate a Homebrew formula. GoReleaser is a build
  tool; the code still has no third-party dependency (D-014). (Rejected: a
  hand-written workflow with `go build` and `gh release create`)
- **D-022**: Run the release job on `macos-latest` — The tests in
  `stories_darwin_test.go` read real creation times and only run on macOS.
- **D-023**: Archive names have no version (`gmr_darwin_arm64.tar.gz`), and
  each archive holds both commands — The URL
  `releases/latest/download/gmr_darwin_arm64.tar.gz` is then stable for an
  install script.
- **D-024**: Pin each action in the workflow to a full commit hash, with the
  version in a comment — A moved tag cannot then change the code that runs
  with write access to the repository.
- **D-025**: The workflow uses no repository secrets, only the `GITHUB_TOKEN`
  that GitHub creates for each run, with `contents: write` — Fewer secrets to
  manage in a public repository (D-013).
- **D-026**: The agent commits locally and pushes only when the human asks —
  The remote now exists, so the "no remote" part of D-019 is obsolete.
  (Supersedes D-019)

### Findings

- The Go linker gives `darwin/arm64` binaries an ad hoc signature.
  `codesign -dv` on the snapshot binary shows `flags=0x20002(adhoc,
  linker-signed)`. No Apple Developer account is necessary for the build.
  Whether Gatekeeper accepts the binary on another machine is not verified.
- `-trimpath` keeps local paths out of the binary: `strings` finds no home
  directory path in the snapshot binary.
- Each archive is about 1.6 MB.
- Action versions on 2026-12-22: `actions/checkout` `v7.0.1`,
  `actions/setup-go` `v7.1.0`, `goreleaser/goreleaser-action` `v7.3.0`.
- GoReleaser is not a project tool in `mise`. To run it locally:
  `mise exec goreleaser@2.20.6 -- goreleaser check`. For a snapshot build, `go`
  must also be on `PATH`.
- `Version()` in `internal/gmr/version.go` falls back to the module version
  from `debug.ReadBuildInfo`, so `go install <module>/cmd/...@v0.1.0` also
  reports the correct version.
- The tag filter in the workflow is `v[0-9]+.[0-9]+.[0-9]+*`. GoReleaser
  requires the tag to be a semantic version.

### Next Steps

- Human: push the local commit, then push the first tag (`git tag v0.1.0`,
  `git push origin v0.1.0`). Check that the workflow publishes the release and
  that a downloaded binary runs.
- Write `install.sh` for `curl ... | sh` (detect the CPU, download from
  `releases/latest/download/`, verify against `checksums.txt`, install both
  commands into `~/.local/bin`). Then add the command to `README.md`.
- Add a workflow that runs the tests on each push and pull request.
- Add a Homebrew formula (GoReleaser can generate it; this needs a tap
  repository and one access token as a repository secret).
- Implement `--lte` (D-016). Confirm the form with the human first; see the
  `Findings` of `2026-12-21.2`.
- Implement `--by created|modified` (D-017).
- Implement `birthTime` for Linux (`birthtime_linux.go`) and Windows
  (`birthtime_windows.go`), then add those platforms to `.goreleaser.yaml`.

### Changelog

- `.github/workflows/release.yml` — Added the tag-triggered release workflow.
- `.goreleaser.yaml` — Added the GoReleaser build, archive, and checksum
  configuration.
- `internal/gmr/version.go` — Added `Version` and the `version` variable that
  the release build sets.
- `internal/gmr/cli.go` — Added the `--version` option.
- `internal/gmr/gmr_test.go` — Added a `--version` check to
  `TestRunExitCodes`.
- `README.md` — Added `--version`, the `go install ...@latest` command, and a
  `Releasing` section.

## 2026-12-22.1 Remove the `get-most-recent` command

Author: zparmley, claude-code/claude-fable-5-2
Areas: cli, release, docs

### Summary

Removed the second command name. The program now has one command, `gmr`. The
project name stays GetMostRecent. Updated the release build, `README.md`, and
the plan for the install script.

### Outcomes

- `gmr` is the only command. The `cmd/get-most-recent` entry point is gone, and
  each release archive holds one binary.
- Verification: `go test ./...` passes and `go vet ./...` is clean.
  `goreleaser check` passes, and `goreleaser release --snapshot --clean` builds
  both archives with `gmr` as the only binary. The release workflow has still
  not run on GitHub.
- The work is in a local commit. The agent did not push.

### Decisions

- **D-027**: The program has one command, `gmr`. Remove `get-most-recent` from
  the code, the release archives, the documents, and the planned install
  script — Given by the human. A small tool with one purpose does not need a
  long name and a short name. (Supersedes the `get-most-recent` part of D-001,
  the `cmd/get-most-recent` part of D-015, and the "both commands" part of
  D-023)

### Findings

- Entries before this entry mention `get-most-recent`. Those entries are
  immutable; D-027 is the current rule.
- A machine where a user ran `go install ./cmd/...` before this change still
  has a `get-most-recent` binary in `$(go env GOPATH)/bin`. `go install` does
  not remove it.

### Next Steps

- Human: push the local commits, then push the first tag (`git tag v0.1.0`,
  `git push origin v0.1.0`). Check that the workflow publishes the release and
  that a downloaded binary runs.
- Write `install.sh` for `curl ... | sh` (detect the CPU, download from
  `releases/latest/download/`, verify against `checksums.txt`, install `gmr`
  into `~/.local/bin`). Then add the command to `README.md`.
- Add a workflow that runs the tests on each push and pull request.
- Add a Homebrew formula (GoReleaser can generate it; this needs a tap
  repository and one access token as a repository secret).
- Implement `--lte` (D-016). Confirm the form with the human first; see the
  `Findings` of `2026-12-21.2`.
- Implement `--by created|modified` (D-017).
- Implement `birthTime` for Linux (`birthtime_linux.go`) and Windows
  (`birthtime_windows.go`), then add those platforms to `.goreleaser.yaml`.

### Changelog

- `cmd/get-most-recent/main.go` — Removed (D-027).
- `cmd/gmr/main.go` — Removed the mention of the second command.
- `.goreleaser.yaml` — Removed the `get-most-recent` build and the YAML
  anchors that the two builds shared.
- `README.md` — Removed `get-most-recent`; the install command is now
  `go install github.com/zparmley/GetMostRecent/cmd/gmr@latest`.

## 2026-12-22.2 Add the task runner and the release command

Author: zparmley, claude-code/claude-fable-5-2
Areas: release, tooling, docs

### Summary

Added a `Taskfile.yml` for go-task and the script `scripts/release.sh`. The
command `task release:patch` (or `release:minor`, `release:major`) computes the
next version from the latest tag, then creates and pushes the tag. The pushed
tag starts the release workflow. No release exists yet.

### Outcomes

- `task` lists the tasks: `build`, `install`, `test`, `snapshot`,
  `release:patch`, `release:minor`, `release:major`, and `release:watch`.
- `scripts/release.sh` refuses to release unless the branch is `main`, the
  working tree is clean, and `main` is equal to `origin/main`. It runs
  `go vet` and `go test`, shows the old and new version with the commits
  between them, and asks for confirmation.
- Verification:
  - `task test`, `task build`, and `task snapshot` pass.
  - `scripts/release.sh` was tested in a temporary clone with a local bare
    repository as `origin`: the first release (`v0.1.0`), the `patch`, `minor`,
    and `major` bumps, and each refusal gave the expected result.
  - **Not verified**: `task release:watch`, the interactive confirmation
    prompt, and the release workflow on GitHub. No tag exists in the real
    repository.
- The work is in a local commit. The agent did not push.

### Decisions

- **D-028**: Use go-task (`Taskfile.yml`) as the task runner — Chosen by the
  human. go-task is a developer tool (MIT License), not a dependency of the
  code. (Rejected: `mise` tasks, `make`, `just`, Mage)
- **D-029**: The latest `vX.Y.Z` git tag is the only record of the version. No
  file holds the version — The release build already stamps the binary from
  the tag, so a version file is one more item to keep in sync.
- **D-030**: The release tasks are `release:patch`, `release:minor`, and
  `release:major`, not `task release -- patch` — go-task passes arguments only
  after `--`; separate tasks are shorter to type and appear in `task --list`.
- **D-031**: The first release is `v0.1.0` for every bump type — A version
  below `1.0.0` tells users that the interface can still change.
- **D-032**: Never move or reuse a pushed version tag. Fix a bad release with
  a new version — The Go module proxy caches each version permanently.
  `scripts/release.sh` refuses a tag that exists.

### Findings

- Go requires a module path that ends in `/v2` for version `v2.0.0` and later.
  Before the first `task release:major` after `v1`, change the module path in
  `go.mod` and the import in `cmd/gmr/main.go`; otherwise
  `go install ...@latest` does not find the new version. The step from `v0` to
  `v1.0.0` needs no change.
- `task snapshot` needs `goreleaser` on `PATH` (`brew install goreleaser`).
  The task prints this instruction when `goreleaser` is missing.
- `scripts/release.sh` reads two environment variables: `DRY_RUN=1` does all
  checks and prints the next version without a tag; `YES=1` skips the
  confirmation. Without a terminal and without `YES=1`, the script refuses.
- `git describe --dirty` (used by `task build` for the version) does not count
  untracked files as changes.

### Next Steps

- Human: push the local commit, then run `task release:patch` for the first
  release (`v0.1.0`). Check that the workflow publishes the release and that a
  downloaded binary runs.
- Write `install.sh` for `curl ... | sh` (detect the CPU, download from
  `releases/latest/download/`, verify against `checksums.txt`, install `gmr`
  into `~/.local/bin`). Then add the command to `README.md`.
- Add a workflow that runs the tests on each push and pull request.
- Add a Homebrew formula (GoReleaser can generate it; this needs a tap
  repository and one access token as a repository secret).
- Implement `--lte` (D-016). Confirm the form with the human first; see the
  `Findings` of `2026-12-21.2`.
- Implement `--by created|modified` (D-017).
- Implement `birthTime` for Linux (`birthtime_linux.go`) and Windows
  (`birthtime_windows.go`), then add those platforms to `.goreleaser.yaml`.

### Changelog

- `Taskfile.yml` — Added the tasks.
- `scripts/release.sh` — Added the script that computes, creates, and pushes
  the next version tag.
- `README.md` — Replaced the manual tag commands with the tasks.

## 2026-12-22.3 Add the install script

Author: zparmley, claude-code/claude-fable-5-2
Areas: release, install, docs

### Summary

Added `install.sh`, which installs a prebuilt `gmr` binary with one
`curl ... | sh` command. Put the handling of `/v2` module paths in
`scripts/release.sh` on the roadmap. No release exists yet, so the install
command does not work until the first release is published.

### Outcomes

- `install.sh` detects the CPU, downloads the archive and `checksums.txt` from
  the latest GitHub Release, verifies the SHA-256 checksum, and installs `gmr`
  into `~/.local/bin`. It needs no `sudo`. It prints an instruction when the
  install directory is not on `PATH`.
- Verification, against a local GoReleaser snapshot build served through
  `GMR_DOWNLOAD_URL=file://...`, with temporary install directories:
  - A new install and a reinstall work, with `sh` and with `dash`, and when
    the script is piped into the shell.
  - A changed archive fails the checksum, and nothing is installed.
  - A simulated Intel Mac gets the `amd64` archive. A simulated Linux machine
    gets a clear refusal.
  - A script cut short in the download runs nothing.
  - **Not verified**: a download from a real GitHub Release (the default URL
    gives `404` until the first release), and a run on another machine.
- The work is in a local commit. The agent did not push.

### Decisions

- **D-033**: `install.sh` installs into `~/.local/bin` by default — The user
  can write to this directory without `sudo`. `GMR_INSTALL_DIR` changes the
  directory. (Rejected: `/usr/local/bin`, which needs `sudo` on most machines)
- **D-034**: `install.sh` verifies the archive against `checksums.txt` from the
  same release and installs nothing on a mismatch — The check finds a damaged
  or incomplete download. It does not protect against a release that an
  attacker replaced, because the checksums come from the same place.
- **D-035**: `install.sh` uses only `sh`, `curl`, `tar`, `shasum`, `awk`, and
  `uname`, which macOS supplies. All logic is in a `main` function that the
  last line calls — A script that is cut short in the download then runs
  nothing.
- **D-036**: Put on the roadmap: `scripts/release.sh` handles the module path
  for `v2.0.0` and later — Given by the human. See the `Findings` of
  `2026-12-22.2`. Until then, a `release:major` past `v1` needs a manual
  change to `go.mod` and `cmd/gmr/main.go` first.

### Findings

- `install.sh` reads three environment variables: `GMR_INSTALL_DIR`,
  `GMR_VERSION` (for example, `v0.1.0`; default latest), and
  `GMR_DOWNLOAD_URL` (a base URL; for tests).
- To test `install.sh` without a release: run
  `goreleaser release --snapshot --clean`, then
  `GMR_DOWNLOAD_URL="file://$PWD/dist" GMR_INSTALL_DIR=<temporary directory>
  sh install.sh`.
- A shell that runs under Rosetta on Apple Silicon reports `x86_64`.
  `install.sh` reads `sysctl.proc_translated` and installs the `arm64` binary
  in that case. This path is not tested.
- `install.sh` is served from the `main` branch
  (`raw.githubusercontent.com/.../main/install.sh`). A change to `install.sh`
  on `main` is live immediately, without a release.
- The archive names in `.goreleaser.yaml` (`gmr_<os>_<arch>.tar.gz`) and in
  `install.sh` must stay the same.

### Next Steps

- Human: push the local commit, then run `task release:patch` for the first
  release (`v0.1.0`). Check that the workflow publishes the release.
- After the first release: run the `curl ... | sh` command from `README.md` on
  this machine and on one other Mac, and check that Gatekeeper accepts the
  binary.
- Make `scripts/release.sh` handle the `/v2` module path for `v2.0.0` and
  later (D-036): at minimum refuse the release when the module path does not
  match the new major version; better, rewrite `go.mod` and the imports.
- Add a workflow that runs the tests on each push and pull request.
- Add a Homebrew formula (GoReleaser can generate it; this needs a tap
  repository and one access token as a repository secret).
- Implement `--lte` (D-016). Confirm the form with the human first; see the
  `Findings` of `2026-12-21.2`.
- Implement `--by created|modified` (D-017).
- Implement `birthTime` for Linux (`birthtime_linux.go`) and Windows
  (`birthtime_windows.go`), then add those platforms to `.goreleaser.yaml` and
  `install.sh`.

### Changelog

- `install.sh` — Added the install script.
- `README.md` — Made `curl ... | sh` the first install method; removed the
  installer from the roadmap.
- `scripts/release.sh` — Added a comment about the `/v2` module path rule.

## 2026-12-22.4 Add the `--show` option

Author: zparmley, claude-code/claude-fable-5-2
Areas: cli, docs

### Summary

The human published the first release, `v0.1.0`, and confirmed that the
install script works. Added the `--show` option, which prints the files that
`gmr` would move and moves nothing. `--show` is not in a release yet.

### Outcomes

- `v0.1.0` is published. The human reported that the release workflow and the
  `curl ... | sh` install both work.
- `gmr --show` does every check of a real move, prints the source path of each
  selected file (newest first), and moves nothing.
- Verification: `go test ./...` passes (12 tests) and `go vet ./...` is clean.
  A manual run with `--show` in a temporary directory printed the 2 newest
  files and left both directories unchanged.
- The work is in a local commit. The agent did not push. The change needs a
  release (`task release:minor`) to reach users.

### Decisions

- **D-037**: Add `--show`: show the files that would be moved, and move
  nothing — Given by the human. The option has no short form.
- **D-038**: `--show` prints source paths, not destination paths — Chosen by
  the agent. The source paths are files that exist, so the output is correct
  input for another command. A real move prints destination paths for the same
  reason.
- **D-039**: `--show` fails in the same cases as a real move (too few files, a
  name collision without `--force`, a bad directory), with the same exit
  code — Chosen by the agent. A preview that succeeds must mean that the move
  succeeds.

### Findings

- Two untracked files, `GetMostRecent.png` and `image.svg`, are in the
  repository root. The agent did not create them and did not commit them.
  Before a commit of these files, check their license (see `CLAUDE.md`).

### Next Steps

- Human: push the local commit and release `--show` with
  `task release:minor`.
- Human: decide what to do with `GetMostRecent.png` and `image.svg`.
- Check that Gatekeeper accepts the installed binary on one other Mac.
- Make `scripts/release.sh` handle the `/v2` module path for `v2.0.0` and
  later (D-036): at minimum refuse the release when the module path does not
  match the new major version; better, rewrite `go.mod` and the imports.
- Add a workflow that runs the tests on each push and pull request.
- Add a Homebrew formula (GoReleaser can generate it; this needs a tap
  repository and one access token as a repository secret).
- Implement `--lte` (D-016). Confirm the form with the human first; see the
  `Findings` of `2026-12-21.2`.
- Implement `--by created|modified` (D-017).
- Implement `birthTime` for Linux (`birthtime_linux.go`) and Windows
  (`birthtime_windows.go`), then add those platforms to `.goreleaser.yaml` and
  `install.sh`.

### Changelog

- `internal/gmr/move.go` — Added `Options.Show`; `Move` returns the source
  paths before the first move when `Show` is set.
- `internal/gmr/cli.go` — Added the `--show` option and its help text.
- `internal/gmr/gmr_test.go` — Added `TestShowMovesNothing` and a `--show`
  case in `TestParseArgs`.
- `README.md` — Documented `--show`.

## 2026-12-22.5 Add the logo to the README

Author: zparmley, claude-code/claude-fable-5-2
Areas: docs, assets

### Summary

Moved the logo that the human supplied to `assets/logo.png` and put it at the
top of `README.md` in place of the text title.

### Outcomes

- `README.md` starts with the logo, centered, inside the `h1` heading. The
  `alt` text is "GetMostRecent".
- Verification: no code changed. The agent did not view the rendered
  `README.md` on GitHub.
- The work is in a local commit. The agent did not push.

### Decisions

- **D-040**: Keep images and other non-code assets in `assets/` — Chosen by
  the agent. The repository root stays short, and `docs/` is reserved for
  documents (for example, `docs/BuildLogArchive.md`).

### Findings

- `assets/logo.png` is a 1700 x 225 PNG wordmark with a transparent
  background (about 124 kB). `exiftool` shows no author, software, or location
  metadata in the file.
- The human supplied the logo. The agent assumed that the human owns the logo
  and releases it with the repository; the human did not state its origin or
  license.
- The logo has dark gray-blue letters on a transparent background. Contrast in
  the GitHub dark theme is lower than in the light theme.
- The untracked file `image.svg` from the `Findings` of `2026-12-22.4` is no
  longer in the repository root.

### Next Steps

- Human: push the local commits and release `--show` with
  `task release:minor`.
- Human: check the logo in `README.md` on GitHub in the light theme and the
  dark theme.
- Check that Gatekeeper accepts the installed binary on one other Mac.
- Make `scripts/release.sh` handle the `/v2` module path for `v2.0.0` and
  later (D-036): at minimum refuse the release when the module path does not
  match the new major version; better, rewrite `go.mod` and the imports.
- Add a workflow that runs the tests on each push and pull request.
- Add a Homebrew formula (GoReleaser can generate it; this needs a tap
  repository and one access token as a repository secret).
- Implement `--lte` (D-016). Confirm the form with the human first; see the
  `Findings` of `2026-12-21.2`.
- Implement `--by created|modified` (D-017).
- Implement `birthTime` for Linux (`birthtime_linux.go`) and Windows
  (`birthtime_windows.go`), then add those platforms to `.goreleaser.yaml` and
  `install.sh`.

### Changelog

- `assets/logo.png` — Added the logo (moved from `GetMostRecent.png` in the
  repository root).
- `README.md` — Replaced the text title with the logo.
