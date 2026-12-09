# Proposal

## Why

The root README currently describes the unrelated `golang-migrate` project, including its badges, database drivers, CLI, and Go library examples. Replace it with an accurate introduction and local setup guide for this Go user-service demo so contributors can identify the project and get it running safely.

## What Changes

- Replace the unrelated README content with a project overview describing the REST and gRPC user service, JWT authentication, and PostgreSQL, Redis, and RabbitMQ dependencies.
- Document the local Compose quick start by linking to the existing setup instructions in `Contributing.md`, including the required `.env`, API ports, and available Swagger UI.
- Include only verified routes and commands, and link to the contribution guide for development checks.
- Remove upstream `golang-migrate` project badges, claims, examples, and broken links from this README.
- Limit the change to `README.md`; no application behavior, other documentation, code, Dockerfile, CI, or dependencies change.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. This is a documentation-only change; `skip_specs: true` is set for this change.

## Impact

- Affected file: `README.md` only.
- No application or developer workflow behavior changes. The README will describe the existing requirement to create `.env` for Compose and point to the existing setup instructions.
