# Tasks

## 1. Secure HTTP authentication middleware

- [x] 1.1 Update the HTTP auth middleware and add `httptest` cases for missing header, malformed header, invalid token, and valid token; assert generic 401 responses for failures, successful continuation for valid token, safe non-sensitive failure reasons, and no token text in body or logs; verify with `go test ./internal/transport/http`.

## 2. Scope verification

- [x] 2.1 Confirm the implementation diff is limited to `internal/transport/http/middleware.go` and its tests, with no password policy, CORS, other package, public API, or dependency changes; inspect the final diff.
