# Tasks

## 1. Align the Go toolchain

- [x] 1.1 Set the `go.mod` Go directive and Docker builder image to Go 1.27.4, update the README requirement, and verify CI still selects that version through `go-version-file: go.mod`.
- [x] 1.2 Run `go mod tidy` with Go 1.27.4 and review `go.mod`/`go.sum` to verify there are no unintended dependency changes.

## 2. Replace equivalent string fallbacks

- [x] 2.1 Use `cmp.Or` in `internal/config.getEnv` and add tests for a non-empty environment value, an empty value, and a missing variable; verify `go test ./internal/config` passes.
- [x] 2.2 Use `cmp.Or` for Firebase's default email and extend builder tests to verify the fallback in the notification and data payload; verify `go test ./internal/infrastructure/firebase` passes.

## 3. Verify the upgrade

- [ ] 3.1 Run formatting, lint, build, full tests, and race tests with Go 1.27.4; verify the module, Dockerfile, README, and CI version source agree and no new dependency was added.
