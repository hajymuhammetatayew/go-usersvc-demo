# Proposal

## Why

The README gives a short service overview and setup instructions, but it does not explain how the repository is organized or how HTTP and gRPC requests flow through the application. Contributors need an architecture description grounded in the current entrypoints and dependencies so they can navigate and run the project without mistaking intended layering for implemented behavior.

## What Changes

- Rewrite and expand `README.md` to accurately describe the project's purpose, current capabilities, prerequisites, local setup, API surfaces, and development commands.
- Add a repository map and an architecture diagram covering the actual `cmd/server`, `cmd/api`, and `cmd/grpc` entrypoints; HTTP/gRPC transports; shared services; PostgreSQL, Redis, and RabbitMQ integrations.
- Explain which entrypoint Docker Compose runs and distinguish implemented behavior from optional or mock integrations.
- Correct documentation links and keep all commands and configuration names consistent with the repository.
- Keep this change documentation-only; do not change application code, Dockerfile, Compose configuration, CI, generated API docs, or public APIs.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. This documentation-only change does not alter system behavior; `skip_specs: true` is set in the change metadata.

## Impact

- Affected file: `README.md` only.
- No application behavior, APIs, dependencies, or runtime configuration changes.
