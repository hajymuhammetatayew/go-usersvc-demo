# Design

## Context

See `proposal.md` for motivation. The repository currently declares Go 1.25.0 in `go.mod` and the Docker builder image. CI reads the version from `go.mod`. `Contributing.md` already requests Go 1.27.4, while the README still says Go 1.25. The Go 1.27.4 release is available. `internal/config.getEnv` and Firebase message construction each contain an empty-string fallback with equivalent semantics to `cmp.Or`.

## Goals / Non-Goals

**Goals:**
- Make the module minimum, container build toolchain, README, and CI-selected toolchain align on Go 1.27.4.
- Use `cmp.Or` only for string zero-value fallback selection where it preserves existing behavior.
- Verify the fallback behavior with focused tests and avoid adding a module dependency.

**Non-Goals:**
- Update the CI workflow when it already selects Go through `go-version-file: go.mod`.
- Replace error handling, validation, parsing, conditional routing, or other branches with `cmp.Or` where that would change semantics or reduce clarity.
- Change APIs, runtime behavior, dependency versions, or application architecture.

## Decisions

1. **Set `go 1.27.4` in `go.mod` without adding a redundant `toolchain` directive.** Go's module reference accepts patch-level Go versions, and absent a separate `toolchain` directive the selected toolchain defaults to the `go` line. The Docker builder image will use `golang:1.27.4-alpine`; CI already reads `go.mod`.
2. **Use standard-library `cmp.Or` for `getEnv` and Firebase's email default.** In both cases, the current branch selects a default when a string is empty, which is exactly the zero-value behavior of `cmp.Or`. Do not use it for parsed durations (where a valid zero value differs from a parse failure), required-secret validation, Firebase topic routing, or request validation.
3. **Add focused regression tests.** Test that `getEnv` returns an environment value when non-empty and its fallback when the variable is missing or empty. Extend Firebase builder tests to check that missing/empty email uses the existing fallback in both notification and data payloads.
4. **Keep the workflow file untouched.** `actions/setup-go` reads `go-version-file: go.mod`; validation will confirm that CI therefore selects Go 1.27.4 after the module update.

## Risks / Trade-offs

- [Developers with older locally installed Go may need toolchain auto-download or a manual Go 1.27.4 install] → Document the new README requirement and keep CI and container builds pinned to the same release.
- [Go patch releases can trigger dependency/toolchain metadata updates] → Use Go 1.27.4 to run `go mod tidy`, inspect `go.mod`/`go.sum`, and keep unrelated dependency changes out.

## Migration Plan

No runtime or data migration is needed. Update the toolchain declarations and equivalent fallback expressions, then run formatting, lint, build, and tests with Go 1.27.4. Rollback consists of reverting the version alignment and the two behavior-preserving fallback substitutions.
