# Proposal

## Why

The current `golangci-lint run ./...` reports 26 findings: unchecked resource cleanup and test-operation errors, plus four `staticcheck` findings. Addressing these makes the repository lint-clean while preserving application results and making cleanup/test failures visible where they matter.

## What Changes

- Handle or explicitly mark best-effort cleanup errors in the API entrypoints, Firebase response handling, RabbitMQ constructor cleanup, and testcontainer helpers.
- Check repository, migration, mock-cache, and service results that are currently ignored in tests.
- Apply the `staticcheck` suggestions for the embedded logger and use a typed request-context key.
- Keep the change limited to the reported findings; do not suppress the linters or add dependencies.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. This is an internal error-handling and static-analysis cleanup with no intended API or user-visible behavior change; `skip_specs: true` is set in the change metadata.

## Impact

- Affected files are the three command entrypoints, Firebase/RabbitMQ/PostgreSQL infrastructure, service and testcontainer tests/helpers, the logger, and HTTP request-ID middleware.
- No public API, database schema, dependency, or generated-file changes.
