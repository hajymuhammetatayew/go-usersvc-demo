# Design

## Context

See [proposal.md](proposal.md) for why the README needs replacement. The HTTP router exposes public health, registration, login, and refresh endpoints; authenticated user and email endpoints; and Swagger UI. The server also starts a gRPC service. Local Compose setup and its required `.env` steps are documented in `Contributing.md`.

## Goals / Non-Goals

**Goals:**

- Make the root README a concise entry point for this repository, its services, setup, and API documentation.
- Use links to the existing detailed setup and contributor instructions instead of duplicating them.
- Keep all described commands, endpoints, ports, and requirements aligned with current files.

**Non-Goals:**

- Rewrite `Contributing.md`, generated Swagger documentation, or any other file.
- Add product claims such as production readiness or imply that demo providers are real integrations.
- Change code, dependencies, service behavior, or deployment configuration.

## Decisions

- Replace the README as a whole because its current content belongs to another project; editing only its final Getting Started section would leave misleading migration-library instructions and badges in place.
- Include a short feature summary, local Compose quick start, service ports, API route overview, Swagger link, and links to contribution/testing instructions.
- Describe the project as a demo and avoid security or operational guarantees not supported by repository configuration. Refer users to `Contributing.md` for required `.env` setup rather than duplicating secret handling instructions.
- Since this changes documentation only and does not change system behavior, declare `skip_specs: true` and do not create a capability delta.

## Risks / Trade-offs

- [A concise route overview can drift as routes change] → Link to the generated Swagger UI and keep the README list limited to stable, verified routes.
- [Readers may mistake the demo for a production-ready service] → State that it is a demo and avoid unsupported readiness claims.

## Migration Plan

No runtime migration is needed. Replace `README.md`; revert that file to roll back.
