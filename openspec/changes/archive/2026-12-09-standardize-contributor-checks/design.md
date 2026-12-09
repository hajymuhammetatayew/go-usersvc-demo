# Design

## Context

See [proposal.md](proposal.md) for motivation and scope. `go.mod` declares Go 1.25.0. The existing `Makefile` has partially overlapping targets, while `Contributing.md` calls for a root `Justfile`. The repository remote is GitHub and no CI workflow exists. The Swagger package is generated into the ignored `docs/` directory; a clean checkout therefore needs generated docs before package-wide lint/build checks can resolve the router's docs import.

## Goals / Non-Goals

**Goals:**

- Provide one root command interface for the six requested checks.
- Run the same checks from GitHub Actions on pushes and pull requests.
- Make clean-checkout CI prepare generated Swagger documentation before lint/build.
- Pin or otherwise explicitly select tool versions so local and CI outcomes are reproducible.

**Non-Goals:**

- Change application behavior, Docker configuration, Go dependencies, or database configuration.
- Replace or remove the existing Makefile targets.
- Add integration-service orchestration; the requested test commands remain `go test` based.

## Decisions

1. **Use GitHub Actions.** The repository's configured origin is GitHub and no alternative CI configuration exists. Keep the workflow in `.github/workflows/` and trigger it for pushes and pull requests. Alternatives considered: a provider-neutral script alone would not provide hosted CI; another CI provider has no repository evidence.
2. **Use `go-version-file: go.mod`.** This keeps CI aligned with the declared Go version instead of duplicating the version in workflow YAML. Avoid editing `go.mod` or Dockerfile in this change.
3. **Make `fmt` a non-mutating formatting check.** `just fmt` lists files that `gofmt` would change and exits nonzero if any exist. Contributors can format the listed files with `gofmt`; CI runs the same check without rewriting application source in its checkout.
4. **Build from all packages.** The `build` recipe runs `go build ./...`, matching the other package-wide checks. Before package-wide checks, install the Swagger generator as a pinned standalone tool matching the module's declared `github.com/swaggo/swag` version, then run `swag init -g cmd/server/main.go -o ./docs`. This avoids adding missing CLI transitive checksums to `go.sum`; the ignored generated directory is not committed as hand-edited source.
5. **Use explicit tool versions.** Pin the GitHub Actions/setup tooling and the `golangci-lint` and `govulncheck` versions in the workflow. Install `just` at a pinned version as well. This avoids `latest` changing the result of an otherwise identical workflow.
6. **Keep checks as separate steps.** Run format verification, lint, build, race-enabled tests, and vulnerability scanning as distinct CI steps for clear failure attribution. The `test` recipe runs the ordinary suite; CI invokes `test-race`, which executes the same suite with `-race`. `cover` remains available locally and is not an additional required CI gate.

## Risks / Trade-offs

- [Generated Swagger output may change or generation may fail] → Install the generator at the version declared in `go.mod`, run it before type-checking steps, and surface generation failures directly.
- [Pinned tool versions need periodic maintenance] → Keep versions explicit in one workflow file and update them through a small tooling change.
- [The repository may contain pre-existing unformatted files] → Keep the formatter check non-mutating and report the baseline; source formatting can be handled in a separate approved change.
- [Race tests and vulnerability scanning can increase CI duration or fail on external advisory/data service issues] → Keep them isolated as distinct steps so failures are diagnosable; retain the requested checks as merge gates.

## Migration Plan

1. Add the Justfile recipes and verify each command is scoped to the requested Go checks.
2. Add the GitHub Actions workflow, install pinned tools, generate Swagger docs, and invoke the recipes/checks.
3. Run the workflow commands locally where dependencies and tools are available; address check failures in scope without changing application behavior or the Dockerfile.
4. Roll back by reverting the Justfile and workflow if CI blocks delivery; no application runtime or data migration is involved.
