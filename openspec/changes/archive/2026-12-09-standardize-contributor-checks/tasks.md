# Tasks

## 1. Add shared Just commands

- [x] 1.1 Add the root `Justfile` with `fmt`, `lint`, `test`, `test-race`, `cover`, and `build` recipes; verify `just --list` shows all six recipes and each maps to the intended Go command.
- [x] 1.2 Ensure package-wide checks install the pinned Swagger generator and generate the ignored docs package where needed; verify `just build` succeeds without changing `go.mod`/`go.sum` or committing generated `docs/` output.

## 2. Add GitHub Actions checks

- [x] 2.1 Add a push and pull-request workflow that selects Go from `go.mod`, installs pinned versions of Just, golangci-lint, and govulncheck, and prepares generated Swagger docs; verify workflow YAML parses and all tool versions are explicit.
- [x] 2.2 Run formatting, lint, build, `test-race`, and `govulncheck` in distinct CI steps using the Justfile recipes where available; verify each requested check is represented and formatting violations fail the job.

## 3. Verify contributor and CI commands

- [x] 3.1 Run `just fmt`, `just lint`, `just build`, `just test-race`, `just cover`, and `govulncheck ./...` locally; verify successful exit statuses or record any command failure and its cause for CI review.
- [x] 3.2 Confirm the workflow does not modify application source or the Dockerfile and that CI runs the same lint, build, test, and vulnerability commands contributors can run locally; verify with the workflow diff and command definitions.

### Verification notes

- `just build` passed after generated Swagger docs were prepared; `go.mod` and `go.sum` remained unchanged.
- `just fmt` reports 44 pre-existing unformatted Go files. It is non-mutating by design so this change does not edit application source.
- `just lint` reports 27 existing findings (22 `errcheck`, 1 `ineffassign`, 4 `staticcheck`).
- `just test-race` and `just cover` report the Firebase topic assertion failure. Their integration package run did not complete; PostgreSQL test-container startup could not access `/var/run/docker.sock` (`docker info`: permission denied).
- `govulncheck ./...` exits 3 and reports 33 vulnerabilities across 10 modules and the Go standard library. Dependency remediation is outside this change's scope.
