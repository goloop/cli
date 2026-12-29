# goloop CLI - reference

`goloop` scaffolds and inspects goloop-first Go projects. Full English
reference; Ukrainian in [DOC.UK.md](DOC.UK.md).

## Contents

- [Design](#design)
- [new](#new)
- [check](#check)
- [doctor](#doctor)
- [status](#status)
- [version](#version)
- [Scope](#scope)

## Design

The tool is a small dispatcher over `os.Args[1]`: one subcommand per top-level
argument, with per-command flags parsed inline. There is no third-party
dependency and no hidden state. It orchestrates the toolchain by running your
existing tools; it never commits, pushes or deploys.

## new

```text
goloop new <name> [--module path] [--dir path] [--force]
```

Scaffolds a minimal goloop-first service:

| File | Purpose |
|------|---------|
| `main.go` | a `run()` service built on `goloop/app` |
| `go.mod` | module set to `--module` (default `github.com/example/<name>`) |
| `.env` | starter configuration |
| `.gitignore` | build-artifact ignores |
| `README.md` | how to run |

The name must match `^[a-z][a-z0-9]*(-[a-z0-9]+)*$` and must not be a reserved
word. `--dir` must not traverse above the working directory (no `..` segment).
Without `--force`, an existing target directory is left untouched.

## check

```sh
goloop check --deny-file rules.txt .
```

List forbidden substrings in a text file, one per line. Pass its path with `--deny-file` or set `GOLOOP_DENY_FILE`. Matching ignores case and covers the text of every file and the name of every file and directory, so a forbidden name is a match even when the file is clean. The scan skips the rule file and the directories `.git`, `node_modules`, `vendor`, and `dist`. A symbolic link is checked by its name and its target path and is not followed; pipes, sockets and devices are checked by name only. Use `--all` to include binary files. Exit status 0 means clean, 1 indicates a match or read error, and 2 indicates a usage error.

## doctor

```text
goloop doctor
```

Checks for `go` and `git` (required) and `docker` and `node` (optional),
printing each tool's path or a missing note. Exits non-zero when a required tool
is absent.

## status

```text
goloop status
```

Reads `go.mod` in the current directory and prints the module path, Go version
and any required `github.com/goloop/*` dependencies. It understands both the
single-line (`require path v1`) and block (`require ( ... )`) forms, and ignores
`replace` directives (which redirect a dependency rather than declare one).

## version

```text
goloop version
```

Prints the CLI version and platform. Override the version at build time with
`-ldflags "-X main.Version=v1.2.3"`.

## Scope

The MVP is `new`, `check`, `doctor`, `status` and `version`. Multi-repo project
topologies, deploy scaffolding and container smoke tests are intentionally out
of the first version.

## Release v1.0.0

Report directory traversal errors instead of marking an unreadable path as clean. The v1 release keeps the existing import path and public API. Future incompatible changes require a new major version.

## Usage notes

The service template uses app v1.0.2 and sets a read-header timeout on its HTTP server. `--module` takes slash-separated elements of ASCII letters, digits and `-`, `.`, `_`, `~`; anything else is refused before a file is written. The --force flag overwrites the files supplied by the template and leaves unrelated files in the target directory.
