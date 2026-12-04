# URL Shortener - Codebase Architecture

This document describes how the Go codebase is organized and where new code should go. It complements the system-level design documents in the repository root.

## Goals

- Keep a modular monolith with clear boundaries between auth, URL management, and rate limiting.
- Keep transport, business logic, and infrastructure concerns separate.
- Make the API server stateless so it can scale horizontally.
- Allow unit tests to run without PostgreSQL or Redis.

## Module

The Go module lives in `src/` and is named `url-shortener`.

```text
src/
├── cmd/
│   ├── api/
│   │   └── main.go
│   └── wiki/
│       ├── main.go
│       └── wiki.go
├── internal/
│   ├── auth/
│   │   ├── db.go
│   │   ├── dto.go
│   │   ├── errors.go
│   │   ├── handler.go
│   │   ├── model.go
│   │   ├── password.go
│   │   └── service.go
│   ├── config/
│   │   ├── config.go
│   │   ├── postgres.go
│   │   └── redis.go
│   ├── httpapi/
│   │   ├── httpapi.go
│   │   └── middleware.go
│   ├── observability/
│   ├── ratelimit/
│   │   ├── errors.go
│   │   └── ratelimit.go
│   ├── session/
│   │   ├── cookie.go
│   │   ├── errors.go
│   │   ├── id.go
│   │   ├── redis.go
│   │   ├── redis_test.go
│   │   └── session.go
│   ├── shortcode/
│   │   ├── base62.go
│   │   └── base62_test.go
│   └── urls/
│       ├── db.go
│       ├── dto.go
│       ├── errors.go
│       ├── handler.go
│       ├── model.go
│       └── service.go
├── migrations/
├── deploy/
├── tests/
│   ├── integration/
│   ├── e2e/
│   └── load/
├── templates/
├── static/
├── go.mod
└── test.txt
```

Some package files are placeholders. The package boundary is the important part: implement code inside the package that owns the behavior.

## Command Entrypoints

`cmd/api` is the production API server entrypoint. This is the composition root: it loads configuration, constructs dependencies, wires the HTTP router, and starts and stops the server. Business logic must not live here.

`cmd/wiki` contains the existing standalone wiki demo. It is not part of the URL shortener and can be removed when the demo is no longer needed.

Run from `src/`:

```text
go run ./cmd/api
go run ./cmd/wiki
```

Templates and static assets are resolved relative to the current working directory, so run commands from `src/`.

## Internal Packages

| Package | Responsibility |
|---|---|
| `internal/auth` | Registration, login, logout, password hashing, credential validation, user account rules, and auth HTTP handlers. |
| `internal/session` | Session creation and validation, session IDs, Redis session storage, cookie attributes, and TTL handling. |
| `internal/urls` | URL validation and normalization, short URL creation, list, soft delete, redirect lookup, global deduplication rules, and URL HTTP handlers. |
| `internal/ratelimit` | Per-user URL creation limits and authentication endpoint limits backed by Redis. |
| `internal/shortcode` | Base62 encoding and decoding plus cryptographically secure short code generation. |
| `internal/config` | Environment and runtime configuration such as ports, connection strings, TTLs, cookie settings, and URL length limits, plus PostgreSQL pool and Redis client constructors. |
| `internal/httpapi` | Shared HTTP response helpers, authentication middleware, request context helpers, and HTTP error mapping. |
| `internal/observability` | Structured logging, request IDs, metrics, tracing, health checks, and dependency probes. |

## Dependency Direction

```text
cmd/api
   |
   +--> internal/config (env, PostgreSQL pool, Redis client)
   |
   +--> internal/auth ------> internal/session
   |
   +--> internal/urls ------> internal/ratelimit
   |         +--> internal/shortcode
   |
   +--> internal/httpapi --> internal/session
   |
   +--> internal/observability
```

Rules:

- `cmd/` may import `internal/` packages. `internal/` packages must not import `cmd/`.
- Feature modules own their layers: `handler.go` is the HTTP edge, `service.go` holds business rules, `db.go` defines persistence interfaces and implementations, `errors.go` defines sentinel errors, and `model.go`/`dto.go` hold domain and transport types.
- `internal/httpapi` provides shared HTTP helpers and middleware. Feature handlers may import it, but `internal/httpapi` must not import feature modules.
- Service and repository code must stay independent of HTTP details; only `handler.go` files import `net/http`.
- `internal/config` loads environment configuration and constructs the shared PostgreSQL pool and Redis client. Pass those clients into the feature modules; do not create package-level clients.
- `internal/shortcode` is used by `internal/urls` for new short codes. It must stay independent of storage and HTTP.
- `internal/observability` is used by transport and infrastructure code. Do not log passwords, session IDs, cookies, or secrets.

Where practical, define repository and cache interfaces in the package that consumes them, then implement those interfaces in the feature's `db.go` or in the Redis-backed files of `internal/session` and `internal/ratelimit`. This keeps business packages testable with fakes.

## Request Flows

Register and login:

```text
cmd/api -> auth handler -> auth service -> postgres
                              |
                              +-> session -> redis
                              +-> observability
```

Create short URL:

```text
cmd/api -> auth middleware -> session -> redis
        -> urls handler -> ratelimit -> redis
                        -> urls service -> postgres
                        -> shortcode
```

Redirect:

```text
cmd/api -> urls handler -> urls service -> postgres
```

Public redirects do not require authentication, sessions, or the authenticated-user creation limiter.

## Supporting Directories

`migrations/` holds ordered PostgreSQL migration files, starting with users, URLs, and user URL associations. Migrations should be safe to apply in order and should include the uniqueness constraints and indexes described in `data-model.md`.

`deploy/` holds deployment assets such as the API Dockerfile and Docker Compose configuration for the API, PostgreSQL, and Redis.

`tests/integration/` holds tests that require real PostgreSQL or Redis. `tests/e2e/` holds full user-flow tests. `tests/load/` holds load and failure test tooling. Unit tests stay next to the code they test as `*_test.go` files.

`templates/` and `static/` hold the server-rendered UI pages and stylesheet.

## Conventions

- Keep packages focused. Add a new package when a boundary is real, not for every type.
- Keep HTTP handlers thin: parse and validate transport input, call a domain service, map the result to an HTTP response.
- Keep business rules in domain packages so they can be tested without HTTP, PostgreSQL, or Redis.
- Pass dependencies through constructors. Do not hide PostgreSQL or Redis clients in package-level variables.
- Apply timeouts to PostgreSQL and Redis operations.
- Return consistent API error responses and map dependency failures to the status codes defined in `api-design.md`.
- Add the request ID to logs and trace context.
- Never log passwords, password hashes, session IDs, cookies, or database credentials.

## Verification

Run from `src/`:

```text
gofmt -l .
go build ./...
go test ./...
go vet ./...
```

Integration, end-to-end, and load tests are expected to need their respective services or tooling.

## What Is Next?

This layout is ready for the implementation phases in `todo.txt`: foundation, auth, URLs, limits, testing, observability, and deployment.
