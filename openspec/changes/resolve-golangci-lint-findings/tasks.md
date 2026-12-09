# Tasks

## 1. Application resource cleanup

- [x] 1.1 Handle deferred Redis and RabbitMQ close errors in the API entrypoints; verify `golangci-lint run ./...` no longer reports those `errcheck` findings.
- [x] 1.2 Handle Firebase response-body and RabbitMQ constructor cleanup errors while preserving primary errors; verify the affected packages pass lint and focused tests.

## 2. Tests and testcontainer helpers

- [x] 2.1 Check migration, repository, cache, and service results in integration tests; verify the affected test packages pass.
- [x] 2.2 Report testcontainer termination errors and preserve setup failures during cleanup; verify testhelper and integration test packages pass lint and tests.

## 3. Static analysis fixes

- [x] 3.1 Apply the logger embedding simplifications and replace the request-ID context string key with a private typed key; verify the reported `staticcheck` findings are gone and request-ID middleware tests pass.

## 4. Integration verification

- [x] 4.1 Run `golangci-lint run ./...`, `go build ./...`, `go test ./...`, and `go test -race ./...`; verify all complete successfully.
