# Golang Gin Boilerplate v4

A production-ready RESTful API boilerplate with **Clean Architecture + DDD**, built with [Gin Framework](https://github.com/gin-gonic/gin/), **PostgreSQL**, **Redis**, and comprehensive enterprise features.

## Features

### Architecture & Design
- ✅ Clean Architecture + Domain Driven Design (DDD)
- ✅ Manual Dependency Injection (no framework)
- ✅ Repository Pattern with interfaces
- ✅ Service/UseCase Layer separation
- ✅ Modular structure (convertible to microservices)

### Authentication & Authorization
- ✅ JWT-based authentication (access/refresh tokens)
- ✅ Redis-backed token storage
- ✅ OAuth2/OIDC SSO support (Keycloak, Google, etc.)
- ✅ RBAC (Role-Based Access Control)
- ✅ Permission-based authorization
- ✅ Multi-role support

### Web Layer
- ✅ Gin Framework
- ✅ Versioned REST API (`/v1`)
- ✅ Request Validation
- ✅ Standard API Response format
- ✅ Global Error Handling
- ✅ Pagination, Filtering, Sorting
- ✅ Rate Limiting (per-IP)
- ✅ CORS
- ✅ Request ID + Correlation ID
- ✅ Security Headers

### Database
- ✅ PostgreSQL with sqlx
- ✅ Database Migrations
- ✅ Soft Delete
- ✅ Audit Fields (created_by, updated_by)
- ✅ Role/Permission tables with seed data

### Infrastructure
- ✅ Redis (caching, sessions, job queue)
- ✅ Background Jobs Worker
- ✅ Scheduler (cron tasks)
- ✅ File Storage Abstraction (Local/S3/MinIO)
- ✅ Email Provider Abstraction (SMTP/SendGrid)
- ✅ SMS Provider (Twilio)
- ✅ Notification Service (multi-channel)
- ✅ Event Bus (internal pub/sub)

### Observability
- ✅ Structured Logging (Zap)
- ✅ Health Checks (liveness/readiness)
- ✅ Prometheus Metrics
- ✅ Distributed Tracing
- ✅ Audit Log System

### Security
- ✅ Security Headers (HSTS, X-Frame-Options, etc.)
- ✅ SQL Injection Prevention (parameterized queries)
- ✅ Password Hashing (bcrypt)
- ✅ CORS Configuration

### DevOps
- ✅ Multi-stage Dockerfile
- ✅ Docker Compose (PostgreSQL + Redis)
- ✅ GitHub Actions CI/CD
- ✅ Makefile with common commands
- ✅ Hot Reload (Air)

### Testing
- ✅ Unit Tests
- ✅ Mock Repositories
- ✅ Integration Tests

## Getting Started

### Prerequisites

- Go 1.23+
- PostgreSQL 16+
- Redis 7+
- Docker & Docker Compose (optional)

### Quick Start

1. **Clone the repository**
   ```bash
   git clone https://github.com/mohammadkze/gin-boilerplate.git
   cd gin-boilerplate
   ```

2. **Set up environment**
   ```bash
   cp .env_rename_me .env
   # Edit .env with your credentials
   ```

3. **Run migrations**
   ```bash
   make migrate-up
   ```

4. **Start the server**
   ```bash
   make run
   ```

### Docker Setup

```bash
# Start all services (PostgreSQL + Redis + App)
make docker-up

# Stop all services
make docker-down
```

### Development with Hot Reload

```bash
# Install Air (one-time)
go install github.com/air-verse/air@latest

# Start with hot reload
make dev
```

## Available Commands

| Command | Description |
|---------|-------------|
| `make run` | Start server on port 9000 |
| `make build` | Build binary to `bin/server` |
| `make test` | Run unit tests |
| `make lint` | Run go vet |
| `make migrate-up` | Run database migrations |
| `make migrate-down` | Rollback last migration |
| `make migrate-status` | Check migration status |
| `make docker-up` | Start all services with Docker |
| `make docker-down` | Stop all services |
| `make docker-build` | Build Docker image |
| `make dev` | Start with hot reload (Air) |
| `make clean` | Clean build artifacts |

## API Endpoints

### Authentication
| Method | Path | Auth | Description |
|--------|------|------|-------------|
| POST | `/v1/user/register` | No | Register a new user |
| POST | `/v1/user/login` | No | Login and receive JWT tokens |
| GET | `/v1/user/logout` | Bearer | Logout (invalidates token) |
| POST | `/v1/token/refresh` | No | Refresh access token |

### OAuth2/OIDC SSO
| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/v1/oauth/login` | No | Redirect to OAuth provider |
| GET | `/v1/oauth/callback` | No | OAuth callback handler |

### Articles
| Method | Path | Auth | Description |
|--------|------|------|-------------|
| POST | `/v1/article` | Bearer | Create an article |
| GET | `/v1/articles` | Bearer | Get all articles (with pagination) |
| GET | `/v1/article/:id` | Bearer | Get one article |
| PUT | `/v1/article/:id` | Bearer | Update an article |
| DELETE | `/v1/article/:id` | Bearer | Soft delete an article |

### Health & Monitoring
| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/health` | No | Full health check |
| GET | `/health/live` | No | Liveness probe |
| GET | `/health/ready` | No | Readiness probe |
| GET | `/metrics` | No | Prometheus metrics |

### Pagination & Filtering

Query articles with pagination, filtering, and sorting:

```
GET /v1/articles?page=1&limit=10&sort_by=created_at&sort_dir=DESC&search=keyword
```

**Parameters:**
- `page` — Page number (default: 1)
- `limit` — Items per page (default: 10, max: 100)
- `sort_by` — Sort field: `id`, `title`, `created_at`, `updated_at`
- `sort_dir` — Sort direction: `ASC` or `DESC`
- `search` — Search in title and content

## Configuration

### Environment Variables

```env
# Server
PORT=9000
ENV=LOCAL
SSL=FALSE
LOG_LEVEL=info

# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASS=postgres
DB_NAME=golang_gin_db
DB_SSLMODE=disable

# Redis
REDIS_HOST=127.0.0.1:6379
REDIS_PASSWORD=

# Authentication
ACCESS_SECRET=your-access-secret
REFRESH_SECRET=your-refresh-secret

# OAuth2/OIDC (optional)
OIDC_ISSUER_URL=http://localhost:8080/realms/your-realm
OIDC_CLIENT_ID=your-client-id
OIDC_CLIENT_SECRET=your-client-secret
OIDC_REDIRECT_URL=http://localhost:9000/v1/oauth/callback

# Twilio SMS (optional)
TWILIO_ACCOUNT_SID=your-account-sid
TWILIO_AUTH_TOKEN=your-auth-token
TWILIO_FROM=+1234567890

# File Storage
STORAGE_TYPE=local
STORAGE_LOCAL_PATH=./storage
STORAGE_LOCAL_URL=http://localhost:9000/files

# Email
EMAIL_TYPE=smtp
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USER=your-email@gmail.com
SMTP_PASS=your-app-password
EMAIL_FROM=noreply@example.com
```

## Project Structure

```
cmd/
  server/main.go              # Entry point with DI wiring
  migrate/main.go             # Database migration tool
internal/
  config/config.go            # Structured configuration
  domain/                     # Entities + interfaces (no dependencies)
    user.go, article.go, auth.go, sms.go, errors.go,
    role.go, pagination.go, base.go, storage.go, email.go,
    job.go, scheduler.go, notification.go, event.go, tracing.go, audit.go
  repository/
    postgres/                 # PostgreSQL implementations
      user_repo.go, article_repo.go, role_repo.go, permission_repo.go
    redis/                    # Redis implementations
      auth_repo.go
  usecase/                    # Business logic
    user_uc.go, article_uc.go, auth_uc.go, rbac_uc.go, audit_uc.go
  delivery/http/              # HTTP layer
    router.go, response.go, middleware.go, security.go
    user_handler.go, article_handler.go, auth_handler.go, oauth_handler.go
    health.go, metrics.go, ratelimit.go, request_id.go
    rbac_middleware.go, audit_middleware.go, audit_handler.go
  oauth/                      # OAuth2/OIDC provider
    provider.go, oidc_provider.go
  pkg/
    logger/logger.go          # Zap structured logging
    sms/twilio/twilio.go      # Twilio SMS provider
  infrastructure/
    storage/                  # Local + S3 file storage
    email/                    # SMTP + SendGrid email providers
    job/                      # Redis job queue + worker
    scheduler/                # Cron scheduler
    notification/             # Multi-channel notifications
    event/                    # Internal event bus
    tracing/                  # Distributed tracing
    audit/                    # Audit log system
  mocks/                      # Test mocks
  migrations/                 # Database migrations
tests/                        # Integration tests
```

## Adding New Resources

1. **Create domain entity + interfaces** in `internal/domain/`
   ```go
   type Product struct {
       ID        int64
       Name      string
       Price     float64
       CreatedAt time.Time
       UpdatedAt time.Time
       DeletedAt *time.Time
   }

   type ProductRepository interface {
       Create(product *Product) (int64, error)
       FindByID(id int64) (*Product, error)
       FindAll(pagination *PaginationParams) (*PaginatedResult[Product], error)
       Update(product *Product) error
       SoftDelete(id int64) error
   }
   ```

2. **Create use case** in `internal/usecase/`
   ```go
   type productUC struct {
       productRepo domain.ProductRepository
   }

   func NewProductUseCase(pr domain.ProductRepository) *productUC {
       return &productUC{productRepo: pr}
   }
   ```

3. **Create repository implementation** in `internal/repository/postgres/`

4. **Create HTTP handler** in `internal/delivery/http/`

5. **Register routes** in `internal/delivery/http/router.go`

6. **Wire dependencies** in `cmd/server/main.go`

7. **Create migration** in `internal/migrations/`

## Testing

### Run Unit Tests
```bash
go test ./internal/usecase/...
```

### Run Integration Tests
```bash
go test -v -tags=all -run TestArticle ./tests/*
```

### Run All Tests
```bash
make test
```

## Authentication Flow

1. **Register** → `POST /v1/user/register`
2. **Login** → `POST /v1/user/login` → Returns `access_token` (15 min) + `refresh_token` (7 days)
3. **Use Token** → `Authorization: Bearer <access_token>`
4. **Refresh** → `POST /v1/token/refresh` → Returns new tokens
5. **Logout** → `GET /v1/user/logout` → Invalidates tokens

## OAuth2/OIDC SSO

1. Configure OIDC provider in `.env`
2. Redirect user to `/v1/oauth/login`
3. User authenticates with provider (Keycloak, Google, etc.)
4. Callback at `/v1/oauth/callback` creates/links user account
5. Returns JWT tokens

## Database Migrations

```bash
# Run all pending migrations
make migrate-up

# Rollback last migration
make migrate-down

# Check migration status
make migrate-status
```

## Health Checks

```bash
# Full health check (PostgreSQL + Redis)
curl http://localhost:9000/health

# Liveness probe (for Kubernetes)
curl http://localhost:9000/health/live

# Readiness probe (for Kubernetes)
curl http://localhost:9000/health/ready
```

## Metrics

Prometheus metrics available at `/metrics`:

- `http_requests_total` — Total HTTP requests
- `http_request_duration_seconds` — Request duration
- `http_errors_total` — Total HTTP errors
- `http_active_requests` — Currently active requests
- `process_uptime_seconds` — Process uptime

## License

MIT
