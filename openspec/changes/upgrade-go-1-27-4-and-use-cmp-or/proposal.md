# Proposal

## Why

The repository currently declares Go 1.25.0 while the contributor guide calls for Go 1.27.4. Aligning the module and container build with the requested supported release keeps developer, CI, and container builds consistent, while using `cmp.Or` for simple zero-value fallbacks makes those defaults concise without changing behavior.

## What Changes

- Raise the Go version in `go.mod` and the Docker builder image to Go 1.27.4; the CI workflow already reads its Go version from `go.mod`.
- Update the README's documented Go requirement to 1.27.4.
- Replace the empty-string fallback branches in `internal/config.getEnv` and Firebase message email selection with standard-library `cmp.Or`, preserving their current empty-value behavior.
- Add focused tests for environment fallback selection and Firebase's default email text.
- Keep application behavior and dependencies unchanged; `cmp` is part of the Go standard library.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. This change only updates the toolchain and refactors existing fallback expressions without changing observable behavior; `skip_specs: true` is set in the change metadata.

## Impact

- `go.mod`, `Dockerfile`, and `README.md`.
- `internal/config/config.go` and a focused config test.
- `internal/infrastructure/firebase/client.go` and its existing test file.
- CI continues to read the version from `go.mod`; no CI workflow change is needed.
- No dependency, API, or behavior changes.
