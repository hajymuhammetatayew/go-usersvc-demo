# Proposal

## Why

Contributors and CI currently lack a shared, repository-level command interface for the standard Go checks, and no CI workflow enforces the baseline. A root `Justfile` and GitHub Actions workflow will make the requested checks repeatable and catch regressions before merge.

## What Changes

- Add root `Justfile` recipes: `fmt`, `lint`, `test`, `test-race`, `cover`, and `build`.
- Add a GitHub Actions workflow that runs formatting verification, lint, build, tests with the race detector, and `govulncheck`.
- Keep the workflow aligned with the Go version declared in `go.mod` and use the Justfile commands where appropriate.
- Do not change application code or the Dockerfile.

## Capabilities

### New Capabilities

None. This change provides contributor and CI tooling without changing product behavior.

### Modified Capabilities

None.

## Impact

- Adds a root `Justfile` and a workflow under `.github/workflows/`.
- CI depends on Go, `just`, `golangci-lint`, and `govulncheck` being installed or provisioned at known versions.
- No application APIs, runtime behavior, dependencies, or Docker configuration change.
