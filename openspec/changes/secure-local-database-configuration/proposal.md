# Proposal

## Why

The local Compose stack enables PostgreSQL trust authentication and silently falls back to the predictable password `123456`, while the migration DSN hardcodes the same credentials. Requiring one shared set of environment values removes unsafe defaults and prevents the database, application, and migration service from drifting apart.

## What Changes

- Remove `POSTGRES_HOST_AUTH_METHOD: trust` and all hardcoded PostgreSQL credentials from the Compose configuration.
- Require database user, password, and name variables with Compose interpolation that fails when a required value is missing; use the same variables for PostgreSQL initialization, the application connection settings, and the migration DSN.
- Update `.env.example` with clearly fake placeholder values such as `change-me`, and explicitly list `.env` in `.gitignore`.
- Update the Docker setup section of `Contributing.md` to explain creating `.env` from `.env.example`, starting the stack, and handling existing volumes.
- Document the one-time `docker compose down -v` step for existing local volumes. This removes local PostgreSQL and Redis data; PostgreSQL applies its initialization password only when its data directory is first created.
- **Developer-visible change**: a `.env` file with the required database variables becomes necessary to start the Compose stack.

## Capabilities

### New Capabilities

- `local-development-stack`: Defines required database configuration and credential consistency for the local Compose stack.

### Modified Capabilities

None.

## Impact

- Affected files: `docker-compose.yml`, `.env.example`, `.gitignore`, and the Docker setup section of `Contributing.md` only.
- No Go code, Dockerfile, CI, public API, or dependency changes.
- Existing local Compose volumes may need a one-time destructive reset with `docker compose down -v`; this removes local database and Redis state. PostgreSQL will then initialize using the new required password.
