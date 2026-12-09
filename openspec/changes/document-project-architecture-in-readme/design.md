# Design

## Context

See `proposal.md` for motivation and scope. The repository is a Go service with three executable entrypoints: `cmd/server` composes HTTP and gRPC servers together; `cmd/api` runs the HTTP server alone; `cmd/grpc` runs the gRPC server alone. The Dockerfile builds and runs `cmd/server`. The HTTP and gRPC handlers share `internal/service.UserService`; user persistence and caching are provided by PostgreSQL and Redis adapters. RabbitMQ is used for user-created notifications, while email currently uses a mock provider. The existing README does not describe these distinctions.

## Goals / Non-Goals

**Goals:**
- Describe the architecture as it exists today, including the three entrypoints and actual Compose runtime.
- Show the request path from REST/gRPC transport through services to persistence/cache adapters.
- Provide a readable directory map and clarify the roles of domain, service, transport, infrastructure, generated API docs, migrations, and protobuf code.
- Keep setup and documented commands consistent with current config and `Justfile`.

**Non-Goals:**
- Change the code to enforce a different architecture or to unify the entrypoints.
- Claim that the repository follows an idealized handler → service → repo layout where that is not what current imports implement.
- Change generated Swagger/OpenAPI output, API contracts, Dockerfile, Compose, or CI.

## Decisions

1. **Document current wiring rather than prescribe future architecture.** Use a Mermaid component/request-flow diagram. Show REST and gRPC handlers feeding the shared user service, with service dependencies on domain interfaces backed by PostgreSQL and Redis. Show RabbitMQ notification handling as an optional side path and email as a mock provider. This is more useful than presenting a generic layered template that would misrepresent the repository.
2. **Distinguish executable modes.** Explain that Compose builds the Dockerfile's `cmd/server` binary (HTTP and gRPC together), while `cmd/api` and `cmd/grpc` are standalone alternatives for development. Do not imply Compose starts the standalone binaries.
3. **Keep the directory tree selective.** Include the actual top-level directories and representative relevant packages; avoid a full generated-file listing that will quickly become stale.
4. **Document API and local setup from checked-in sources.** Preserve valid routes and ports; describe `.env.example` to `.env`, required `AUTH_SECRET`, database setup, generated Swagger UI, and Justfile recipes without inventing additional commands.
5. **Make the README self-contained for orientation and link to detailed guidance.** Use the exact `CONTRIBUTING.md` spelling and link to it for repository standards and extended development guidance.

## Risks / Trade-offs

- [Architecture details can drift as code changes] → Keep the diagram focused on stable module relationships and validate all labels and routes against source during implementation.
- [A concise tree may omit packages] → Label it as a key-package overview rather than a complete file listing.

## Migration Plan

No runtime migration is required. Replace README content, review all paths, environment variables, ports, commands, and routes against the repository, then validate the Markdown links and diagram text. Rollback consists of reverting the README-only change.
