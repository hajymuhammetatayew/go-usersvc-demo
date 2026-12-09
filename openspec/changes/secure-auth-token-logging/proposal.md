# Proposal

## Why

The HTTP authentication middleware exposes bearer credential material in logs and returns parser or validation details in 401 responses. These disclosures increase the impact of log access and reveal internal validation behavior to unauthenticated clients.

## What Changes

- **BREAKING**: Return a generic 401 response body (`unauthorized`) for every authentication failure, replacing the current failure-specific body text while preserving HTTP status codes.
- Never log any portion of the bearer token or return parser/validation error text to the client.
- Log only a non-sensitive authentication failure reason through the existing logger.
- Add `httptest` coverage for missing header, malformed header, invalid token, and valid token; verify response and log output do not contain token text.
- Limit code changes to the HTTP authentication middleware and its tests. Password policy (SEC-03), CORS (SEC-04), other files, and new dependencies are out of scope.

## Capabilities

### New Capabilities

- `http-authentication`: Defines HTTP bearer authentication failure responses and safe failure logging.

### Modified Capabilities

None.

## Impact

- Affected code: `internal/transport/http/middleware.go` and tests for that middleware.
- Client-visible behavior: the body of 401 authentication responses changes to a generic message; status codes remain unchanged.
- No new dependency or public API change. No changes to password policy, CORS, or other files are included.
