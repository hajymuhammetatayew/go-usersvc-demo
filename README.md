# Go User Service Demo

A Go demo for user management with REST and gRPC APIs, JWT authentication, PostgreSQL persistence, Redis caching, and RabbitMQ user-created events. It is intended for local development and learning; review its security and integration limits before using it outside a development environment.

## Features

- User registration, login, access-token refresh, profile, listing, update, and deletion.
- REST endpoints with bearer-token authentication on protected routes.
- A gRPC user service.
- PostgreSQL storage and Redis user caching.
- RabbitMQ publishing and consumption for user-created events.
- Swagger UI for the REST API.

Email delivery uses a mock provider, so the email endpoint does not deliver real email. The RabbitMQ consumer has a Firebase adapter, but it still posts to the retired legacy `/fcm/send` endpoint; real Firebase push delivery does not work.

## Architecture

The repository is organized as a small Go service. The diagram shows the current wiring; `cmd/server` is the executable built by the Dockerfile and used by Docker Compose. `cmd/api` and `cmd/grpc` are standalone alternatives for running one transport.

```mermaid
flowchart LR
    Compose[Docker Compose / Dockerfile]
    Server[cmd/server<br/>HTTP + gRPC composition root]
    API[cmd/api<br/>HTTP standalone]
    GRPC[cmd/grpc<br/>gRPC standalone]
    HTTP[internal/transport/http<br/>Router, handlers, middleware]
    RPC[internal/transport/grpc<br/>Handlers, interceptors]
    Auth[internal/service/AuthService<br/>internal/auth JWT manager]
    User[internal/service/UserService]
    Domain[internal/domain<br/>User, repository/cache interfaces]
    PGRepo[internal/infrastructure/postgres<br/>UserRepo]
    PG[(PostgreSQL)]
    RedisAdapter[internal/infrastructure/redis<br/>UserCache]
    Redis[(Redis)]
    Email[internal/service/EmailService]
    Mock[MockEmailProvider]
    Notify[internal/service/NotificationService]
    Producer[internal/infrastructure/rabbitmq<br/>Producer]
    Queue[(RabbitMQ)]
    Consumer[internal/infrastructure/rabbitmq<br/>Consumer]
    Firebase[internal/infrastructure/firebase<br/>legacy FCM client]

    Compose --> Server
    Server --> HTTP
    Server --> RPC
    API --> HTTP
    GRPC --> RPC
    HTTP --> User
    RPC --> User
    HTTP --> Auth
    Auth --> PGRepo
    User --> Domain
    Domain -. implemented by .-> PGRepo
    PGRepo --> PG
    Domain -. implemented by .-> RedisAdapter
    RedisAdapter --> Redis
    HTTP --> Email
    Email --> Mock
    User -. cmd/server wiring only .-> Notify
    Notify --> Producer
    Producer --> Queue
    Queue --> Consumer
    Consumer --> Firebase
```

`cmd/server/main.go` wires configuration, database and cache clients, services, transports, rate limiters, and the RabbitMQ consumer. The HTTP and gRPC handlers both call the shared user service. Services use interfaces declared in `internal/domain`; PostgreSQL and Redis adapters implement the persistence and cache interfaces. `internal/auth` provides JWT token management used by the authentication service and transport middleware.

The HTTP email endpoint is wired to `MockEmailProvider`, which returns success without sending mail. In the `cmd/server` entrypoint, user-created events are published to RabbitMQ and consumed by the Firebase adapter. The Firebase adapter currently targets the retired legacy FCM endpoint, so that integration does not deliver real pushes.

### Repository map

```text
cmd/
  server/                 # Combined REST and gRPC server; Compose entrypoint
  api/                    # Standalone REST server
  grpc/                   # Standalone gRPC server
internal/
  auth/                   # JWT token manager
  config/                 # Environment-based application configuration
  domain/                 # User types, errors, and service-facing interfaces
  service/                # User, authentication, email, notification use cases
  transport/http/         # REST routes, handlers, and middleware
  transport/grpc/         # gRPC handlers and interceptors
  infrastructure/         # PostgreSQL, Redis, RabbitMQ, Firebase adapters
  pkg/                    # Internal logger, rate limiter, HTTP helpers
pkg/pb/                   # Generated protobuf and gRPC Go code
migrations/               # PostgreSQL schema migrations
docs/                     # Generated Swagger documentation
```

## Run locally

For the full stack, you need Docker with the Compose plugin. Go 1.27.4 and [Just](https://github.com/casey/just) are needed for local development commands. The Justfile's lint and Go test/build recipes also generate Swagger docs using `swag`.

Create your local environment file and replace the fake database credentials and authentication secret before starting the stack:

```sh
cp .env.example .env
# Edit .env: set DB_USER, DB_PASSWORD, DB_NAME, and a unique AUTH_SECRET.
# Generate a secret with: openssl rand -base64 32
docker compose up --build -d
```

Compose starts PostgreSQL, Redis, RabbitMQ, applies migrations, and runs the combined `cmd/server` application. The REST API listens on <http://localhost:8080>, gRPC listens on port `50051`, and the health endpoint is <http://localhost:8080/health>. For database credential guidance and the existing-volume reset procedure, see [the local Compose setup](CONTRIBUTING.md#local-compose-setup).

The `.env.example` values are placeholders only. Do not commit `.env`. If you change database credentials after a local PostgreSQL volume has already been initialized, follow the documented reset procedure carefully; `docker compose down -v` deletes local PostgreSQL and Redis data.

## REST API

| Method | Path | Access |
| --- | --- | --- |
| `GET` | `/health` | Public |
| `POST` | `/users` | Public registration |
| `POST` | `/auth/login` | Public |
| `POST` | `/auth/refresh` | Public |
| `GET` | `/users/me` | Bearer token required |
| `GET` | `/users` | Bearer token required |
| `GET` | `/users/{id}` | Bearer token required |
| `PUT` | `/users/{id}` | Bearer token required |
| `DELETE` | `/users/{id}` | Bearer token required |
| `POST` | `/email/send` | Bearer token required; mock provider |

Swagger UI is available at <http://localhost:8080/swagger/index.html> while the application is running. The gRPC service exposes `CreateUser`, `GetUserByID`, `ListUsers`, `UpdateUser`, and `DeleteUser` on port `50051`.

## Development checks

Use the repository's Justfile so contributors can run the same named checks:

```sh
just                # List recipes
just fmt            # Check Go formatting
just lint           # Run golangci-lint
just test           # Run go test ./...
just test-race      # Run go test -race ./...
just cover          # Run go test -cover ./...
just build          # Run go build ./...
```

See [CONTRIBUTING.md](CONTRIBUTING.md) for project conventions, testing guidance, database setup details, and the full development workflow.
