# AGENTS.md

## Quick Start

1. Copy `.env_rename_me` to `.env` and edit with your credentials
2. Run migrations: `make migrate-up`
3. Run: `make run` or `go run ./cmd/server/`

## Key Commands

```bash
make run              # Start server on port 9000
make test             # Run integration tests (requires PostgreSQL + Redis)
make build            # Build binary to bin/server
make lint             # Run go vet
make docker-up        # Start all services with Docker Compose
make docker-down      # Stop all services
make migrate-up       # Run database migrations
make migrate-down     # Rollback migrations
make migrate-status   # Check migration status
```

## Critical Details

**Tests require live services:**
- PostgreSQL running on localhost:5432
- Redis running on localhost:6379
- Database `golang_gin_db` must exist

**Build tags:** Tests use `//go:build all` — always pass `-tags=all` when running tests.

**Environment:** The app loads `.env` at startup. Missing `.env` causes fatal error.

**Architecture:** Clean Architecture + DDD with manual dependency injection.

## Architecture

### Design Principles
- Clean Architecture + Domain Driven Design (DDD)
- Manual Dependency Injection (no framework)
- Repository Pattern with interfaces
- Service/UseCase Layer separation

### Project Structure
```
cmd/
  server/main.go           # Entry point with DI wiring
  migrate/main.go          # Database migration tool
internal/
  config/config.go         # Structured configuration
  domain/                  # Entities + interfaces (no dependencies)
    user.go, article.go, auth.go, sms.go, errors.go, role.go, pagination.go
  repository/
    postgres/              # PostgreSQL implementations
      user_repo.go, article_repo.go, role_repo.go, permission_repo.go
    redis/                 # Redis implementations
      auth_repo.go
  usecase/                 # Business logic
    user_uc.go, article_uc.go, auth_uc.go, rbac_uc.go
  delivery/http/           # HTTP layer
    router.go, response.go, middleware.go
    user_handler.go, article_handler.go, auth_handler.go
    oauth_handler.go, ratelimit.go, request_id.go
    health.go, security.go, rbac_middleware.go
  oauth/                   # OAuth2/OIDC provider
    provider.go, oidc_provider.go
  pkg/sms/twilio/          # SMS provider
    twilio.go
  pkg/logger/              # Structured logging
    logger.go
  mocks/                   # Test mocks
    user_repo.go, article_repo.go, auth_repo.go
  migrations/              # Database migrations
    migrator.go, 001_initial.go
tests/                     # Integration tests
```

## Features Implemented

### Authentication & Authorization
- JWT-based authentication with access/refresh tokens
- Redis-backed token storage
- OAuth2/OIDC SSO support (Keycloak, Google, etc.)
- RBAC (Role-Based Access Control)
- Permission-based authorization
- Multi-role support

### SMS Provider
- Twilio SMS integration via `internal/pkg/sms/twilio/`
- Implement `domain.SMSProvider` interface for other providers

### Database
- PostgreSQL with sqlx
- Database migrations system
- Role/Permission tables with seed data

### Middleware
- CORS
- Request ID + Correlation ID
- Rate Limiting (per-IP)
- Token Authentication
- Security Headers (X-Content-Type-Options, X-Frame-Options, etc.)

### Health Checks
- Liveness: `/health/live`
- Readiness: `/health/ready`
- Health: `/health/`

### Pagination & Filtering
- Query params: `?page=1&limit=10&sort_by=id&sort_dir=DESC&search=term`

### Observability
- Structured logging with Zap

### DevOps
- Multi-stage Dockerfile
- Docker Compose with PostgreSQL + Redis
- GitHub Actions CI/CD

## Adding New Resources

1. Create entity + repository interface in `internal/domain/`
2. Create use case in `internal/usecase/`
3. Create repository implementation in `internal/repository/postgres/`
4. Create HTTP handler in `internal/delivery/http/`
5. Register routes in `internal/delivery/http/router.go`
6. Wire dependencies in `cmd/server/main.go`

## Testing

Run unit tests:
```bash
go test ./internal/usecase/...
```

Run integration tests:
```bash
go test -v -tags=all -run TestArticle ./tests/*
```

## Common Pitfalls

- **Missing .env**: Application will crash on startup
- **Missing PostgreSQL/Redis**: Tests will fail
- **Wrong build tag**: Tests won't run without `-tags=all`
- **Docker not running**: docker-compose commands will fail
- **Port conflicts**: Ensure port 9000 is available
- **Run migrations first**: `make migrate-up` before starting
