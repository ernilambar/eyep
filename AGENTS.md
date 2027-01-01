# AGENTS.md

## Overview

`eyep` is a CLI that inspects geographical and network details for an IP address or the local machine. Core stack: Go with `github.com/spf13/pflag` for flag parsing, tested with `go test`.

## Setup

- Runtime dependencies: none (single static binary)
- Build dependency: Go 1.27+
- One third-party module: `github.com/spf13/pflag` (resolved by the Go module system)

## Commands

- Run all tests: `go test ./...`
- Vet: `go vet ./...`
- Format check: `gofmt -l .`
- Markdown format: `npx prettier@3 --write "**/*.md"` after editing any Markdown file
- Run the CLI directly: `go run . -h`
- Build: `go build -o eyep .`

## Conventions

- **Standard library plus pflag** — the standard library is the default; `github.com/spf13/pflag` is the only allowed third-party module, for POSIX/GNU-style CLI flag parsing in `main.go`. Do not add other dependencies.
- **gofmt** — tabs for indentation; `gofmt -l .` must print nothing.
- **Every user-facing error goes to stderr** with a clear message and a non-zero exit code.
- **Tests use `httptest` and injected backends, never real network calls** — see `runWith` in `main.go` and `testBackend` in `api_test.go`.
- **Keep `CHANGELOG.md` current with [flatlog](https://github.com/ernilambar/flatlog)** — `npx @nilambar/flatlog@3.4.0 bullet "Added: ..."` for each user-facing change, `npx @nilambar/flatlog@3.4.0 release <version>` when tagging. Prefixes: `Added:`, `Changed:`, `Fixed:`.
- **`VERSION` is the single source of truth** for the release tag. It is embedded into the binary and the release workflow rejects a tag that disagrees with it.

## Quality Gate

Before declaring a task complete, run in order and confirm each exits 0:

1. `gofmt -l .` — formatting check (must print nothing)
2. `go vet ./...` — static analysis
3. `go test ./...` — full test suite
4. `npx @nilambar/flatlog@3.4.0 validate` — changelog structure (see `CHANGELOG.md`)
5. `npx prettier@3 --check "**/*.md"` — Markdown formatting check
