# repohealth

[![Test](https://img.shields.io/github/actions/workflow/status/mocoarow/repohealth/test.yml?branch=main&event=push&logo=github&label=test)](https://github.com/mocoarow/repohealth/actions/workflows/test.yml)
[![Codecov](https://img.shields.io/codecov/c/github/mocoarow/repohealth?logo=codecov)](https://codecov.io/gh/mocoarow/repohealth)
[![Go Reference](https://pkg.go.dev/badge/github.com/mocoarow/repohealth.svg)](https://pkg.go.dev/github.com/mocoarow/repohealth)
[![Release](https://img.shields.io/github/v/release/mocoarow/repohealth?logo=github)](https://github.com/mocoarow/repohealth/releases/latest)
[![Go Version](https://img.shields.io/github/go-mod/go-version/mocoarow/repohealth?logo=go)](go.mod)
[![License](https://img.shields.io/github/license/mocoarow/repohealth)](LICENSE)

A command-line tool that reads a repository's description from `repohealth.yml`.
Everything specific to a repository lives in that file.

## Usage

```sh
go run github.com/mocoarow/repohealth/cmd/repohealth@<version> validate -config repohealth.yml
go run github.com/mocoarow/repohealth/cmd/repohealth@<version> snapshot -config repohealth.yml
go run github.com/mocoarow/repohealth/cmd/repohealth@<version> report -config repohealth.yml -out report
go run github.com/mocoarow/repohealth/cmd/repohealth@<version> markdown -config repohealth.yml -out .repohealth/REPORT.md
```

| Command | Description |
| --- | --- |
| `validate` | Load and validate the configuration file |
| `snapshot` | Measure the HEAD commit and append the result to `.repohealth/` |
| `measure` | Measure a work tree for the ratchet and write the result as JSON to the file given by `-out` |
| `compare` | Compare the measurements given by `-base` and `-head`, print GitHub annotations, and fail when health got worse without approval |
| `report` | Write CSV files from the saved history to the directory given by `-out` |
| `markdown` | Write a Markdown report of the saved history to the file given by `-out` |

`snapshot` writes `.repohealth/history.jsonl` (one line per snapshot) and `.repohealth/latest.json` next to the configuration file. Commit `.repohealth/` so the history is shared; changes under it do not make the worktree dirty. Write the Markdown report into it (for example `.repohealth/REPORT.md`) to read the history on GitHub.

`snapshot` requires:

- A merge-commit workflow. Repositories that bring changes in by squash or rebase get 0 cross-area changes.
- A clean worktree: no uncommitted changes to tracked files.
- A full clone, not a shallow one.
- Biome on `PATH` when the repository has TypeScript.

## Configuration

```yaml
version: 1
areas:
  - name: auth
    paths: [svc-auth]
  - name: question
    paths: [svc-question]
  - name: web
    paths: [svc-web]
groups:
  - name: backend
    areas: [auth, question]
exclude:
  - "**/*_mock.go"
stablePackages:
  - "*/domain/**"
coverage:
  - file: coverage.lcov
  - file: svc-web/coverage/lcov.info
    root: svc-web
```

- `version` must be `1`.
- `areas` names must be unique. Paths are slash-separated directories relative to the directory holding the configuration file; they must exist there, must not leave it or go through a symbolic link, and must not contain one another.
- Area and group names match `^[a-z0-9][a-z0-9_-]*$`.
- `groups` are optional. Each names two or more distinct areas defined in `areas`, and group names must be unique.
- `exclude` holds doublestar glob patterns relative to the same directory. A pattern must be a clean slash-separated path, such as `gen/**` rather than `./gen/**` or `gen/`.
- `stablePackages` are optional patterns of the same form over Go package directories.
- `coverage` lists optional lcov reports. `root` is the directory their source paths are relative to, the repository root when left out. Both are clean slash-separated paths like the `exclude` patterns.
