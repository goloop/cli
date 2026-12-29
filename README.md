[![Go Reference](https://img.shields.io/badge/godoc-reference-blue)](https://pkg.go.dev/github.com/goloop/cli) [![License](https://img.shields.io/badge/license-MIT-brightgreen)](https://github.com/goloop/cli/blob/v1/LICENSE) [![Stay with Ukraine](https://img.shields.io/static/v1?label=Stay%20with&message=Ukraine%20♥&color=ffD700&labelColor=0057B8&style=flat)](https://u24.gov.ua/)

# cli

`goloop` is a small command-line tool to scaffold and inspect goloop-first Go
projects. It is a plain dispatcher over `os.Args` with no third-party
dependencies, and it never commits, pushes or deploys.

## Install

```bash
go install github.com/goloop/cli@latest
```

The binary is named `goloop`.

## Commands

```text
goloop new <name> [--module path] [--dir path] [--force]
goloop check [dir]     scan with a project rule file
goloop doctor          check that expected tools are installed
goloop status          summarize the module in the current directory
goloop version         print the CLI version
```

### new

Scaffolds a minimal goloop-first service (a `main.go` built on
[`goloop/app`](https://github.com/goloop/app), plus `go.mod`, `.env`,
`.gitignore` and `README.md`). The name must be lowercase letters, digits and
single dashes. It refuses to overwrite an existing directory without `--force`.

### check

```sh
goloop check --deny-file rules.txt .
```

List forbidden substrings in a text file, one per line. Pass its path with `--deny-file` or set `GOLOOP_DENY_FILE`. Matching ignores case and covers the text of every file and the name of every file and directory, so a forbidden name is a match even when the file is clean. The scan skips the rule file and the directories `.git`, `node_modules`, `vendor`, and `dist`. A symbolic link is checked by its name and its target path and is not followed; pipes, sockets and devices are checked by name only. Use `--all` to include binary files. Exit status 0 means clean, 1 indicates a match or read error, and 2 indicates a usage error.

### doctor

Reports which expected tools (`go`, `git`, `docker`, `node`) are installed.

## Scope

The MVP covers `new`, `check`, `doctor`, `status` and `version`. Richer project
orchestration (multi-repo topologies, deploy scaffolding, compose smoke tests)
is intentionally out of the first version.

## Documentation

- English reference: [DOC.md](DOC.md)
- Ukrainian reference: [DOC.UK.md](DOC.UK.md)

## License

MIT - see [LICENSE](LICENSE).

## Release v1.0.0

Report directory traversal errors instead of marking an unreadable path as clean. The v1 release keeps the existing import path and public API. Future incompatible changes require a new major version.
