# Tasks

## 1. Compose database credentials

- [x] 1.1 Update `docker-compose.yml`, `.env.example`, and `.gitignore` to require `DB_USER`, `DB_PASSWORD`, and `DB_NAME` without weak defaults, remove trust authentication and the literal migration DSN, reuse the variables across services, provide fake example values, and explicitly ignore `.env`; verify the rendered configuration uses one credential set and fails when a required value is missing.

## 2. Local setup documentation

- [x] 2.1 Update the Docker setup section of `Contributing.md` with `.env.example` copy/edit steps, stack startup instructions, URI-safe password guidance, and the one-time `docker compose down -v` reset warning including its local data-loss effect; verify each required step and warning is documented.

## 3. Scope verification

- [x] 3.1 Inspect the final diff and confirm changes are limited to `docker-compose.yml`, `.env.example`, `.gitignore`, and the Docker setup section of `Contributing.md`, with no Go code, Dockerfile, CI, dependency, or unrelated documentation changes.
