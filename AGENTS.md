# AGENTS.md

This file documents contributor guidance for humans and coding agents working in this repository.

## Project Snapshot
- Name: `gover`
- Language: Go (module: `github.com/jamessanford/gover`)
- Purpose: inspect Go build metadata from binaries and running processes
- Platforms: Linux first (`/proc` path), with non-Linux fallback using gopsutil

## Current Layout
- `main.go`: CLI flags, run flow, and output formatting (table/json/package)
- `buildinfo.go`: core inspection logic (`ProcessInfo`, `Inspect`, buildinfo parsing)
- `process_linux.go`: Linux `/proc` helpers (`listGoPIDs`, cmdline/env reads)
- `process_default.go`: non-Linux process helpers via `gopsutil`
- `env.go`: Go runtime env filtering
- `sort.go`: Go version compare + sort behavior
- `*_test.go`: unit tests

## Engineering Rules
- Prefer simple, explicit control flow over clever abstractions.
- Keep one concept represented in one place (avoid duplicate APIs).
- Match real CLI behavior in docs and tests; do not leave stale flag examples.
- Preserve scan semantics:
  - no args => scan mode, skip non-Go/inaccessible targets
  - explicit targets => return non-zero when any target fails

## Verification
Run these before opening a PR or merging:

```bash
go vet ./...
go test ./...
make test
```

## Editing Guidance for Agents
- Read existing files before modifying; follow established style.
- Keep changes focused; avoid unrelated refactors.
- Never use destructive git commands (`reset --hard`, force push) unless explicitly requested.
- Do not amend commits unless explicitly requested.

## Documentation Policy
- Keep `README.md` examples synchronized with actual flags and behavior.
- Update this file when architecture, workflow, or verification steps change.
