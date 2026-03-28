![alt tag](https://upload.wikimedia.org/wikipedia/commons/2/23/Golang.png)

[![License](https://img.shields.io/github/license/siro-cc/gin-boilerplate)](https://github.com/siro-cc/gin-boilerplate/blob/master/LICENSE) [![GitHub release (latest by date)](https://img.shields.io/github/v/release/siro-cc/gin-boilerplate)](https://github.com/siro-cc/gin-boilerplate/releases) [![Go Version](https://img.shields.io/github/go-mod/go-version/siro-cc/gin-boilerplate)](https://github.com/siro-cc/gin-boilerplate/blob/master/go.mod) [![DB Version](https://img.shields.io/badge/DB-SQL--latest-blue)](https://github.com/siro-cc/gin-boilerplate/blob/master/go.mod) [![DB Version](https://img.shields.io/badge/DB-Redis--latest-blue)](https://github.com/siro-cc/gin-boilerplate/blob/master/go.mod)

# Golang Gin Boilerplate v3

A Gin-based REST API scaffold with **SQL database** support, **JWT** authentication stored in **Redis**, Swagger docs, configurable runtime settings, health checks, and graceful shutdown.

## What's Included

- [sqlx](https://github.com/jmoiron/sqlx): Lightweight SQL extensions for Go
- [jwt-go](https://github.com/golang-jwt/jwt): JSON Web Tokens (JWT) middleware
- [go-redis](https://github.com/go-redis/redis): Redis client
- [maroto](https://github.com/johnfercher/maroto): Pure Go PDF generation
- Built-in **CORS**, **RequestID**, and **Auth** middleware
- Built-in **custom form validators** with reusable error translation
- **Invoice example** — HTML preview and PDF download
- **Swagger API documentation**
- SQL migration bootstrap with driver-specific `updated_at` handling
- Config-driven CORS, TLS, DB pool sizing, and server timeouts
- Health endpoint and graceful shutdown
- Go Modules

## Getting Started

### Prerequisites

- Go 1.24+
- PostgreSQL or MySQL
- Redis

### Setup

Clone the repository:

```bash
git clone https://github.com/siro-cc/gin-boilerplate.git
cd gin-boilerplate
```

Install dependencies:

```bash
go mod download
```

Set up your environment:

```bash
cp .env.example .env
# Edit .env with your database credentials
```

Bootstrap the database by applying SQL migrations on startup:

```bash
DB_AUTO_MIGRATE=TRUE make run
```

The database layer has a single source of truth per SQL driver:

- `db/migrations/postgres/001_init.sql` and `db/migrations/mysql/001_init.sql` are the baseline migrations
- Future schema changes should be added as `002_*.sql`, `003_*.sql`, and so on
- `DB_AUTO_MIGRATE=TRUE` applies pending migrations for the selected `DB_DRIVER` and records them in `schema_migrations`

### Running

```bash
make run
```

Or directly:

```bash
go run .
```

### Building

```bash
go build -v
./gin-boilerplate
```

### Testing

Run the fast package-level test suite:

```bash
make test
```

Run the integration tests that exercise the configured SQL database and Redis:

```bash
make test_integration
```

### SSL (Optional)

To enable SSL, set `SSL=TRUE` in `.env` and generate certificates:

```bash
mkdir cert/
sh generate-certificate.sh
```

To disable SSL, set `SSL=FALSE` in `.env`.

### Health Checks

Once the app is running, use:

```bash
curl http://localhost:9000/healthz
```

The endpoint returns dependency status for the configured SQL database and Redis.

## API Endpoints

### User
| Method | Path | Auth | Description |
|--------|------|------|-------------|
| POST | `/v1/user/register` | No | Register a new user |
| POST | `/v1/user/login` | No | Login and receive JWT tokens |
| GET | `/v1/user/logout` | Bearer | Logout (invalidates token) |

### Profile
| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/v1/profile` | Bearer | Get the current user's profile |
| PUT | `/v1/profile` | Bearer | Update the current user's profile |

### Article
| Method | Path | Auth | Description |
|--------|------|------|-------------|
| POST | `/v1/article` | Bearer | Create an article |
| GET | `/v1/articles` | Bearer | Get all user articles |
| GET | `/v1/article/:id` | Bearer | Get one article |
| PUT | `/v1/article/:id` | Bearer | Update an article |
| DELETE | `/v1/article/:id` | Bearer | Delete an article |

### Auth
| Method | Path | Auth | Description |
|--------|------|------|-------------|
| POST | `/v1/token/refresh` | No | Refresh access and refresh tokens |

### Invoice (Example)
| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/v1/invoice` | No | HTML preview of a sample invoice with download button |
| GET | `/v1/invoice/download` | No | Download sample invoice as PDF |

## Swagger Docs

Generate and view API documentation:

```bash
make generate_docs
make run
```

Then open: `http://localhost:9000/swagger/index.html`

## Invoice Demo

Once the server is running, open the invoice preview in your browser:

```
http://localhost:9000/v1/invoice
```

The page shows an HTML invoice with a **Download PDF** button that generates a PDF using [maroto](https://github.com/johnfercher/maroto) (pure Go, no external dependencies).

## Trusted Proxies & CORS

By default, `SetTrustedProxies(nil)` is configured — Gin will not trust any proxy headers. If you deploy behind a reverse proxy (nginx, CloudFlare, etc.), set your trusted proxy IPs:

```go
r.SetTrustedProxies([]string{"192.168.1.0/24", "10.0.0.0/8"})
```

CORS is configured through `CORS_ALLOWED_ORIGINS` in `.env` and enforced by `middleware/cors.go`.

## Configuration

Important environment variables:

- `PORT`, `SSL`, `TLS_CERT_FILE`, `TLS_KEY_FILE`
- `ACCESS_SECRET`, `REFRESH_SECRET`, `AUTH_ACCESS_TTL`, `AUTH_REFRESH_TTL`
- `DB_DRIVER`, `DB_DSN`
- `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASS`, `DB_NAME`
- `DB_AUTO_MIGRATE`, `DB_MAX_OPEN_CONNS`, `DB_MAX_IDLE_CONNS`, `DB_CONN_MAX_LIFETIME`
- `REDIS_HOST`, `REDIS_PASSWORD`, `REDIS_DB`
- `CORS_ALLOWED_ORIGINS`
- `SERVER_READ_TIMEOUT`, `SERVER_WRITE_TIMEOUT`, `SERVER_IDLE_TIMEOUT`, `SERVER_SHUTDOWN_TIMEOUT`

## Authentication

This boilerplate uses **Bearer Token** authentication:

1. **Login** returns an `access_token` (15 min) and `refresh_token` (7 days)
2. Include the access token in requests: `Authorization: Bearer <access_token>`
3. When the access token expires, use `/v1/token/refresh` with the refresh token to get new tokens
4. Both tokens are stored in Redis and invalidated on logout

## Project Structure

```
config/         Environment-driven runtime configuration
server/         Router wiring, health endpoint, HTTP server bootstrap
controllers/    HTTP handlers
services/       Business rules and test-friendly use cases
models/         Database structs and queries (sqlx + raw SQL)
forms/          Request validation structs and reusable error translation
middleware/     CORS, RequestID, and JWT auth middleware
invoice/        Invoice HTML/PDF generation example
db/             SQL database setup, Redis, and migration runner
db/migrations/  Per-driver baseline migrations plus future versioned schema changes
docs/           Swagger documentation (auto-generated)
public/         Static files and HTML templates
```

## Feature Template

Use the authenticated `profile` flow as the reference implementation for a new feature:

- `forms/profile.go`
- `services/profile.go`
- `controllers/profile.go`
- `services/profile_test.go`
- `controllers/profile_test.go`
- `tests/profile_test.go`
- `docs/tdd-feature-template.md`

Recommended order:

1. Start from a service test.
2. Add the smallest repository interface the service needs.
3. Implement the service.
4. Add the controller test.
5. Implement the controller and register the route in `server/router.go`.
6. Finish with an integration test in `tests/`.

## Previous Versions

- **v2.0** — JWT authentication with Redis (current architecture)
- **v1.x** — Session/cookie authentication ([v1 branch](https://github.com/siro-cc/gin-boilerplate/tree/v1-session-cookies-auth))

## License

MIT
