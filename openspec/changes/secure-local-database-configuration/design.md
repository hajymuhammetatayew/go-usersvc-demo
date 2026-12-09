# Design

## Context

See [proposal.md](proposal.md) for the security motivation and local-volume reset warning. Compose currently interpolates some database values with defaults, initializes PostgreSQL with trust authentication enabled, and embeds literals in the migration command. The application receives `DB_*` settings and constructs a PostgreSQL URL from them. `.env.example` exists, and the current `*.env` ignore rule already matches `.env`, but the file is not explicitly listed.

## Goals / Non-Goals

**Goals:**

- Make missing database configuration fail during Compose interpolation rather than silently selecting credentials.
- Keep PostgreSQL initialization, application settings, and migration connection values sourced from the same `DB_*` variables.
- Make the local setup process and existing-volume reset consequences clear to contributors.

**Non-Goals:**

- Change Go configuration defaults, Dockerfile, CI, schema/migrations, or runtime APIs.
- Remove unrelated defaults for Redis, RabbitMQ, or application settings.
- Preserve local PostgreSQL data while changing its initialization password; existing volumes require the documented reset step.

## Decisions

- Use Compose required-value interpolation (`${DB_USER:?set it}`, `${DB_PASSWORD:?set it}`, `${DB_NAME:?set it}`) everywhere the database identity is needed. Remove the PostgreSQL trust-auth setting. Keep service host/port and SSL mode as existing local stack values.
- Continue passing the app's `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, and `DB_NAME` environment settings. The existing application builds its URL from these fields, so document generating a URI-safe password (for example, `openssl rand -hex 24`) without changing Go code.
- Build the migration connection string from the same database variables rather than a literal DSN. Keep the variable values in the root `.env`; `.env.example` contains conspicuously fake placeholders and `.gitignore` names `.env` explicitly.
- Add setup steps to the existing Docker section of `Contributing.md`: copy `.env.example` to `.env`, replace placeholder credentials, start the stack, and describe `docker compose down -v` as a one-time reset for existing local volumes. Warn that this removes both PostgreSQL and Redis local data. Avoid adding a separate broad setup guide.
- The implementation stays within the stated file scope; the existing `internal/config` defaults are not changed because Compose supplies all database variables to the app service.

## Risks / Trade-offs

- [Existing local data is removed by `docker compose down -v`] → Make the one-time migration step and its data-loss effect explicit before the command in setup documentation.
- [Developers may use an unset or placeholder password outside local development] → Compose fails for missing variables, `.env.example` labels values as fake, and setup instructions tell users to replace them before starting.
- [URI-reserved password characters can break the application's existing DSN formatting] → Recommend a URI-safe generated value and keep application-code changes out of this scoped change.

## Migration Plan

For a new local checkout, copy `.env.example` to `.env`, replace its database placeholders, and start Compose. For an existing local volume, stop the stack and run the documented one-time `docker compose down -v` before starting again; this deletes the local PostgreSQL and Redis volumes so PostgreSQL initializes with the configured password. Rollback requires restoring the previous Compose configuration and recreating local volumes if a developer chooses to discard the new credentials.
