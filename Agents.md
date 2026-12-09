# AGENTS.md

Instructions for AI coding agents working in this repository. Read `CONTRIBUTING.md` first; it is the source of truth. This file only summarizes the rules that matter most.

## Workflow

- Non-trivial changes go through OpenSpec: propose → apply → archive. Specs live in `openspec/`.
- Do not write code before the proposal is approved by a human.
- Refactoring must not change behavior. Bug fixes and features go in separate changes.
- Keep changes small and focused on one module or concern.
- Do not edit generated files by hand (for example the OpenAPI spec or mocks).

## Architecture

- Layout: `cmd/`, `internal/<module>/{handler,dto,service,repo,domain,client}`, `internal/platform/`, `pkg/`.
- Request flow: `handler` → `service` → `repo` → database.
- `handler` parses requests and writes responses. No business logic or SQL.
- `service` holds business logic and declares the interfaces it needs.
- `repo` holds all database access. No business decisions.
- `domain` imports no other layer. `service` does not import `dto`.
- `pkg/` never imports `internal/` and contains no business logic.
- Modules talk through public service interfaces and never read each other's tables.

## Code rules

- Files are named `<feature>_<layer>.go`, tests `<feature>_<layer>_test.go`.
- Do not create `utils.go`, `common.go` or `helpers.go`.
- Use constructor injection (`New...`). No globals, no `init()` side effects.
- Pass `context.Context` through all layers and set timeouts on external calls.
- Wrap errors with context. Never log secrets or personal data.
- Follow `gofmt` and the project's lint rules.

## Commands

Use the `Justfile`; run `just` to list commands.

```bash
just fmt
just lint
just test
just test-race
just cover
just test-integration
just build
```

Before finishing any task, run `just fmt`, `just lint`, `just test` and `just test-race`, and fix failures.

## Testing

- Add or update tests next to the changed code.
- `service`: unit tests with fakes. `handler`: `httptest` with a fake service. `repo`: integration tests against a real database.
- Before refactoring code that has no tests, add characterization tests first.

## Boundaries

- Ask before adding a new dependency, changing the database schema, or changing a public API.
- Schema changes use migrations in `migrations/`, in expand → migrate → contract steps.
- Never commit secrets, `.env` files or build output.
- If requirements are unclear, ask instead of guessing.
