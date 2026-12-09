# Tasks

## 1. Firebase topic payload tests

- [x] 1.1 Update the configured-topic test to assert `Topic == "users"` and `To == ""`; add a default-topic test asserting `To == "/topics/default"` and `Topic == ""`. Verify with `go test ./internal/infrastructure/firebase`.

## 2. Scope verification

- [x] 2.1 Confirm the implementation changes are limited to tests under `internal/infrastructure/firebase`, with no production code, dependency, Dockerfile, CI, or public API changes; inspect the final diff.
