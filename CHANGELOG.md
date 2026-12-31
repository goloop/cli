# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.2.3] - 2026-12-31

Scaffold a service on app v1.0.4, which reports a fatal error that a failed start used to hide and no longer ends the process early on a single shutdown signal.

## [1.2.2] - 2026-12-29

Report the current version from a build that carries no version of its own.

## [1.2.1] - 2026-12-29

Pass over the rule file of `check` however its path is spelled. Reached through a link to the root, it was checked against itself.

Refuse a `--module` path with an element the go command rejects: a Windows device name such as CON, or a short file name such as NAME~1.

Build the tests on Windows again.

## [1.2.0] - 2026-12-29

Check the names of files and directories, not only their text.

Check a symbolic link by its name and target without following it, and no longer stall on a named pipe in the tree.

Scan files about twice as fast with a reused line buffer.

Validate `--module`, use the current app release and set a read-header timeout in new services.

## [1.1.0] - 2026-11-26

Read check rules from a project file.

Use the current app release in new services.

## [1.0.1] - 2026-11-26

Use the configured service address and show the installed version.

## [1.0.0] - 2026-10-18

Report directory traversal errors instead of marking an unreadable path as clean. The v1 release keeps the existing import path and public API. Future incompatible changes require a new major version.

## [0.2.0] - 2026-07-12

### Added
- `check --all` scans every file fail-closed. Without it, a file that looks
  binary (a NUL byte near its start) is skipped, since a compiled artifact or
  image is not source and only produces scan noise.

### Fixed
- `new --dir` rejects a value that traverses above the working directory (a
  `..` segment), so a caller-supplied directory cannot place the scaffold
  outside the intended location.

### Documentation
- Noted that the compiled `cli` binary contains the joined trace markers, so it
  must never be committed to a product repository (keep it in `.gitignore`).

## [0.1.0]

First release: `new`, `check`, `doctor`, `status` and `version` for scaffolding
and inspecting goloop-first projects, with a fail-closed trace scanner and a
go.mod parser, zero third-party dependencies.
