# Design

## Context

See [proposal.md](proposal.md) for the security motivation and the client-visible 401 body change. The auth middleware currently emits logs through Go's standard logger, logs a bearer token prefix and user ID, and includes token validation errors in its response body. The repository also has a structured logger used by other middleware, but this change is scoped to the auth middleware and its tests.

## Goals / Non-Goals

**Goals:**

- Ensure neither bearer token text nor token validation details appear in auth logs or 401 responses.
- Keep failure logging on the logger already used by this middleware, with fixed non-sensitive reason labels.
- Make malformed Authorization headers fail as authentication failures; preserve the 401 status.
- Test all specified request cases, including absence of token text from body and captured logs.

**Non-Goals:**

- Change password policy, CORS, other middleware, or token validation semantics.
- Introduce dependencies or alter public APIs.
- Change successful request behavior beyond avoiding sensitive success logs.

## Decisions

- Parse the Authorization value as a bearer scheme and a non-empty credential before validation. Missing header, malformed scheme/shape, and invalid credential map to fixed reason labels; no token text or validator error is used in the log message.
- Return the same generic JSON error body (`unauthorized`) with status 401 for all three failure categories. This intentionally replaces the current differentiated response messages.
- Keep using the standard logger already used by `NewAuthMiddleware`; capture and restore its output in serial `httptest` cases. Do not use the token manager's error value as a log field, since parser errors can contain attacker-controlled or sensitive details.
- Do not log the token or user ID on successful validation. Continue attaching the validated user ID to request context and calling the next handler.

## Risks / Trade-offs

- [Clients may depend on the previous detailed 401 body] → Document the response change as client-visible and retain the existing status code.
- [Header parsing could reject malformed credentials that previously reached token validation] → Treat malformed values as unauthorized, as required, and cover the defined cases in tests.
- [Global standard logger output capture can interfere with parallel tests] → Keep these middleware tests non-parallel and restore logger output after each case.

## Migration Plan

No data or deployment migration is required. Deploy the middleware change normally. Clients that inspect 401 message text must treat the body as a generic unauthorized response. Rollback is the normal code rollback; it restores the previous detailed error behavior and token-prefix logging.
