# Contributing Guide: Refactoring and Optimization

Applies to any project. Replace `<placeholders>` with your project's own tools and commands.

## 1. Principles

- Improve incrementally. Do not rewrite from scratch without a written, approved reason.
- Refactoring preserves behavior. Bug fixes and features go in separate changes.
- Measure before and after optimizing.
- Keep the main branch releasable at all times.
- Prefer the simplest design that solves a current problem.

## 2. Before changing code (Phase 0)

1. **Define the goal.** Name the actual pain (slow requests, frequent bugs, hard changes) and a measurable target.
2. **Make it run.** Document setup, build, test and deploy steps. Record versions and required services.
3. **Map the system.** List entry points, modules, data stores, external integrations, background jobs and dependencies between them.
4. **Record a baseline.** Latency (p50/p95/p99), throughput, error rate, CPU, memory, slow queries, test results.
5. **Protect behavior.** Add characterization tests for critical flows. They capture what the system does now, including odd behavior. Log suspected bugs separately.
6. **Check safety.** Confirm backups, restore procedure, monitoring and rollback.

## 3. Prioritize

Keep a backlog. For each item record the problem, evidence, impact, risk, effort and success measure.

Order of work:

1. Security flaws and data-integrity risks.
2. Problems affecting users now.
3. Code that changes often and is hard to change.
4. Everything else. Stable, rarely touched code can stay as it is.

## 4. Target architecture

Write a short decision record: context, options, decision, trade-offs. Default to a modular monolith organized by business domain.

- Each module owns its data and exposes a small public interface.
- Business rules do not depend on transport, database or vendor SDKs.
- Dependencies point one way, with no cycles.
- Consumers define the narrow interfaces they need.
- Wire dependencies in one composition root.
- Shared libraries contain no business logic.
- Enforce boundaries automatically in CI.

## 5. Refactoring loop

1. Pick one small, bounded area.
2. Confirm tests cover its current behavior.
3. Create a seam (interface, facade or adapter).
4. Move or replace the implementation behind it.
5. Verify tests and compare against the baseline.
6. Release, observe, then delete the old code.

For risky replacements, use feature flags or route traffic gradually. For schema changes, use expand → migrate/backfill → switch → contract.

## 6. Optimization

1. Reproduce the problem under a realistic load.
2. Profile to find the bottleneck.
3. Change one thing.
4. Measure again; revert if the gain does not justify the complexity.

Check queries and indexes, N+1 calls, algorithms, blocking I/O, connection pools, unbounded concurrency and missing timeouts. Every cache needs an owner, an invalidation rule and a size or expiry limit.

## 7. Code standards

- Follow the language's official style and run its formatter.
- Use descriptive names, proportional to scope.
- Split files and functions by responsibility; avoid catch-all `utils` or `models` files.
- Validate input at system boundaries.
- Handle errors explicitly, with context. Use consistent error codes.
- Never commit secrets or log sensitive data.

## 8. Testing

- Unit tests for business rules, without real network or database.
- Integration tests for queries, migrations and external adapters.
- End-to-end tests for a few critical flows.
- Test error and edge cases, not only success.
- All checks must pass: `<format>`, `<lint>`, `<test>`, `<build>`.

## 9. Branches and commits

- Branch from `<main-branch>` as `<type>/<short-description>`.
- Types: `feature`, `bugfix`, `hotfix`, `refactor`, `chore`, `docs`.
- Use Conventional Commits: `<type>(<scope>): <description>`, e.g. `refactor(orders): isolate pricing rules`.
- Keep branches short-lived and protect release branches.

## 10. Pull / merge requests

Each request includes:

- Problem and linked issue
- What changed and what intentionally did not
- Test evidence
- Before/after measurements for performance work
- Risk and rollback plan

At least one approval is required. Reviewers check behavior, readability, module boundaries, security and tests.

## 11. Definition of done

- [ ] Behavior preserved, or changes approved and documented
- [ ] Checks pass
- [ ] Success measure met
- [ ] Monitoring shows no regression after release
- [ ] Dead code and temporary flags removed, or tracked
- [ ] Documentation updated

## 12. Spec-driven development (OpenSpec)

No non-trivial change starts without an approved spec. We use [OpenSpec](https://github.com/Fission-AI/openspec), which suits existing codebases because each change describes only what is added, modified or removed.

Flow: **propose → apply → archive**. Sections 5, 6 and 8 apply during implementation.

```
openspec/
├── specs/                       # Current behavior, by capability (source of truth)
│   └── order/spec.md
└── changes/
    ├── <change-name>/           # One active change
    │   ├── proposal.md          # Why and what: problem, scope, non-goals
    │   ├── design.md            # How: design, risks, rollback (when needed)
    │   ├── tasks.md             # Small, ordered, testable steps
    │   └── specs/               # Spec deltas: added, modified, removed
    └── archive/                 # Completed changes
```

Setup:

```bash
npm install -g @fission-ai/openspec@latest
openspec init
```

Rules:

- Start each change with a proposal, using your AI tool's OpenSpec command (e.g. `/opsx:propose`; `openspec init` shows the exact form for your tool).
- Review and approve the proposal before code is written.
- For refactoring, the proposal states which behavior must stay unchanged.
- Acceptance criteria are testable: "Given X, when Y, then Z".
- Implement the tasks in order and link the change in the merge request.
- If requirements change, update the change artifacts first.
- After merging, archive the change so `openspec/specs/` matches the code.
- Start with one module and describe existing behavior as specs gradually. Do not write specs for the whole system up front.
- Generated spec files are reviewed like code. Keep them short.

## 13. Target architecture

A starting point (Go example); adapt module names to your project.

```
project/
├── cmd/
│   ├── api/main.go              # Composition root for the HTTP server
│   └── worker/main.go           # Background jobs
├── internal/                    # Private application code
│   ├── order/                   # Business module
│   │   ├── module.go            # Wires repo, service and handler
│   │   ├── handler/             # HTTP: parse, validate format, respond
│   │   │   ├── order_handler.go
│   │   │   └── order_handler_test.go
│   │   ├── dto/                 # Request and response structs
│   │   │   └── order_dto.go
│   │   ├── service/             # Business logic and the interfaces it needs
│   │   │   ├── order_service.go
│   │   │   └── order_service_test.go
│   │   ├── repo/                # Database queries
│   │   │   ├── order_repo.go
│   │   │   └── order_repo_test.go
│   │   ├── domain/              # Entities, business rules, domain errors
│   │   │   └── order.go
│   │   └── client/              # Cache and external API adapters
│   ├── user/                    # Same structure
│   ├── billing/                 # Same structure
│   └── platform/                # App setup: config, database, middleware
├── pkg/                         # Reusable, business-independent libraries
│   ├── logger/
│   ├── httpresponse/
│   └── validator/
├── openspec/                    # Specs and changes (see section 12)
├── migrations/
├── tests/                       # End-to-end tests only
├── Justfile                     # Common commands (see section 18)
├── Dockerfile
├── compose.yaml                 # Local app and database
├── .dockerignore
├── CONTRIBUTING.md
└── go.mod
```

Request flow: `handler` → `service` → `repo` → database.

| Layer | Does | Does not |
|---|---|---|
| `handler` | Reads requests, calls the service, writes responses | Hold business logic or SQL |
| `dto` | Defines API input and output | Act as a database or domain model |
| `service` | Runs use cases and transaction boundaries | Depend on HTTP or SQL drivers |
| `repo` | Reads and writes data | Make business decisions |
| `domain` | Holds core types and rules | Import other layers |

Rules:

- `handler` maps between `dto` and service or domain types. `service` does not import `dto`.
- `service` declares the small interfaces that `repo` and `client` implement.
- `main.go` files wire everything together.
- Modules call each other only through public service interfaces and never read each other's tables.
- `pkg/` never imports `internal/` and contains no business logic. Add code there only when it is genuinely reusable.
- Create only the folders you need.

## 14. Test placement

- Keep tests next to the code, as `*_test.go` in the same package folder.
- `handler`: use `net/http/httptest` with a fake service.
- `service`: use fake repositories and clients.
- `repo`: test against a real database, marked with `//go:build integration`.
- `tests/`: only end-to-end flows across modules, marked with `//go:build e2e`.
- Run `go test ./...`, `go test -tags=integration ./...` and `go test -tags=e2e ./tests/...`.

## 15. Docker

- Use a multi-stage `Dockerfile` with pinned image versions.
- Run the final container as a non-root user.
- Keep secrets out of images and the repository.
- List `.git`, `.env` and local build output in `.dockerignore`.
- Use `compose.yaml` for local development, with a database health check.

### Local Compose setup

Create the required local environment file and replace the fake database values before starting the stack:

```sh
cp .env.example .env
# Edit .env and replace DB_USER, DB_PASSWORD and DB_NAME.
# A URI-safe password can be generated with: openssl rand -hex 24
docker compose up -d
```

Compose requires `DB_USER`, `DB_PASSWORD` and `DB_NAME`; it does not provide database credential defaults. Do not commit `.env`.

PostgreSQL applies `DB_PASSWORD` only when it first initializes its data directory. If an existing local `postgres_data` volume was initialized with different credentials, back up any local data you need, then run this one-time reset before starting the stack again:

```sh
docker compose down -v
docker compose up -d
```

`docker compose down -v` deletes the local PostgreSQL and Redis volumes, including their data.

## 16. Naming conventions

Names must let anyone find a file by keyword.

- Files use `snake_case`: `<feature>_<layer>.go`, e.g. `order_handler.go`, `order_service.go`, `order_repo.go`, `order_dto.go`.
- Tests add `_test`: `order_service_test.go`.
- Split large files by action: `order_cancel_service.go`.
- Packages are short and lowercase, without underscores. Alias clashing imports, e.g. `orderservice`, `userservice`.
- Exported names use `PascalCase`, others `camelCase`. Keep initialisms uppercase: `ID`, `HTTP`, `URL`.
- Constructors start with `New`. Avoid stutter: `service.New`, not `service.NewServiceService`.
- Avoid `utils.go`, `common.go` and `helpers.go`.

## 17. Dependency injection

Use manual constructor injection. Add a DI tool only if manual wiring becomes hard to maintain.

```go
// internal/order/service/order_service.go
type Repository interface {
    FindByID(ctx context.Context, id int64) (domain.Order, error)
}

type Service struct{ repo Repository }

func New(repo Repository) *Service { return &Service{repo: repo} }

// internal/order/module.go
func New(db *sql.DB) *orderhandler.Handler {
    repo := orderrepo.New(db)
    svc := orderservice.New(repo)
    return orderhandler.New(svc)
}
```

- `main.go` creates shared resources (config, logger, database) and passes them to each module.
- Dependencies arrive through constructors, never through globals, `init()` or a service locator.
- The consumer declares the interface; constructors return concrete types.
- Whoever creates a resource closes it.

## 18. Tooling

### Go version

- Pin the Go version in `go.mod` (`go 1.27.4` plus a `toolchain` line if needed) and use the same version in the `Dockerfile` and CI.
- Use the latest stable patch release, since patch releases carry security fixes. Check https://go.dev/dl before upgrading.
- After upgrading, run `go mod tidy`, the full test suite, and `govulncheck ./...`.

### Justfile

Keep common commands in a `Justfile` at the project root, so every contributor and CI run the same commands. It complements `README.md` and does not replace it.

```just
default:
    @just --list

fmt:
    gofmt -w .

lint:
    golangci-lint run

test:
    go test ./...

test-race:
    go test -race ./...

cover:
    go test -coverprofile=coverage.out ./...
    go tool cover -func=coverage.out

test-integration:
    go test -tags=integration ./...

test-e2e:
    go test -tags=e2e ./tests/...

build:
    go build -o bin/api ./cmd/api

up:
    docker compose up -d

down:
    docker compose down
```

`README.md` keeps the project description, setup steps and links to this guide.

### Coverage and race detector

- `go test -cover ./...` shows the percentage of code executed by tests. Use it to find untested important code, not as a target to maximize.
- `go test -coverprofile=coverage.out ./...` followed by `go tool cover -html=coverage.out` shows covered and uncovered lines.
- `go test -race ./...` detects data races, i.e. unsynchronized access to shared memory from several goroutines. Run it locally and in CI on every merge request.
- The race detector only reports races that actually happen during the run, so tests must exercise concurrent code. It slows tests and uses more memory.

## 19. API documentation (Huma)

We use [Huma](https://huma.rocks) to generate an OpenAPI 3.1 specification from Go types. It integrates with `gorilla/mux` through the `humamux` adapter, so the router does not need to be replaced.

```go
import (
    "github.com/danielgtaylor/huma/v2"
    "github.com/danielgtaylor/huma/v2/adapters/humamux"
    "github.com/gorilla/mux"
)

router := mux.NewRouter()
api := humamux.New(router, huma.DefaultConfig("My API", "1.0.0"))
```

Rules:

- Request and response types live in the module's `dto/` package. Validation and documentation use struct tags.
- A Huma handler only calls the service and maps the result to a DTO. It contains no business logic.
- Register routes in each module's `module.go`, which receives the `huma.API`.
- Give every operation a unique `OperationID`, tags and a summary.
- Migrate one module at a time. Existing `gorilla/mux` routes keep working next to Huma routes on the same router.
- Export the generated spec in CI and fail the build if it changes unexpectedly: `just openapi`.
- Do not hand-edit generated specs.

```go
// internal/order/dto/order_dto.go
type GetOrderInput struct {
    ID int64 `path:"id" doc:"Order ID"`
}

type GetOrderOutput struct {
    Body OrderResponse
}
```