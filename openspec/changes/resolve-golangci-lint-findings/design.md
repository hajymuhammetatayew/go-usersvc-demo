# Design

## Context

See `proposal.md` for motivation. The reported findings fall into three groups: application resource cleanup errors, errors ignored by tests and testcontainer setup, and staticcheck suggestions in the logger and HTTP request-ID middleware.

## Goals / Non-Goals

**Goals:**
- Preserve primary operation errors while ensuring cleanup failures are either reported or explicitly treated as best-effort.
- Make test setup and operation failures fail tests with useful context.
- Resolve the four staticcheck findings without changing logger output or request-ID values.
- Keep all changes scoped to the current 26 findings and make `golangci-lint run ./...` pass.

**Non-Goals:**
- Change endpoint behavior, response payloads, authentication, database schema, or dependencies.
- Suppress lint rules or broadly reconfigure golangci-lint.
- Refactor unrelated cleanup or error-handling code.

## Decisions

1. **Report shutdown close errors in command entrypoints.** Wrap deferred `Close` calls in small closures and log failures with the existing standard or structured logger. This preserves shutdown sequencing and keeps cleanup errors observable.
2. **Preserve primary constructor errors while handling rollback cleanup.** RabbitMQ and testcontainer setup may fail after allocating resources. Ensure cleanup is attempted and include cleanup errors with the primary failure where useful; avoid replacing the operation that caused setup to fail.
3. **Make test failures explicit.** Use `t.Cleanup` to report container termination failures, fail tests when migrations or repository operations fail, and check service/cache results before using returned values.
4. **Apply local staticcheck fixes.** Use promoted `slog.Logger.With` calls in `Logger` wrapper constructors and a private named key type for request-ID context values. Keep the Gin context key and externally visible request-ID header unchanged.
5. **Mark genuinely best-effort close errors explicitly.** For error paths where preserving the original error is more useful than returning a secondary close error, use an explicit discard with a short rationale rather than silently dropping a result.

## Risks / Trade-offs

- [Cleanup errors may add shutdown log entries or be joined to setup errors] → Include only non-secret error context and preserve the original cause.
- [Tighter test assertions may reveal existing setup or fixture failures] → Keep assertions tied to the operation whose result is used and provide clear test messages.
- [Typed request context keys differ from raw string keys] → Search for context lookups and update all request-ID consumers in the scoped middleware if any exist.

## Migration Plan

No data or runtime configuration migration is needed. Apply the fixes, run `golangci-lint run ./...`, then run the focused Go tests and the repository's required test/race checks. Rollback consists of reverting the lint-fix change.
