# Phase 1 Implementation Specification — Go API v1

**User Story Format with Function Signatures and Test-Aligned Requirements**

---

## Implementation Order

Implement phases in this exact order. Each phase depends on previous ones.

1. **Phase 2** - Configuration System (foundation)
2. **Phase 3** - Logging Platform (needed everywhere)
3. **Phase 4** - Database Foundation (needed for users)
4. **Phase 5** - Migrations (needed before users)
5. **Phase 6** - Health Check Endpoint (simplest endpoint)
6. **Phase 7** - Router & Route Registration (needed for all endpoints)
7. **Phase 8** - Middleware Contracts (needed before handlers)
8. **Phase 9** - Users Vertical Slice (full feature)
9. **Phase 1** - Entry Point & Process Lifecycle (wires everything)
10. **Phase 10** - Dockerization (final step)

---

## Phase 2 — Configuration System

### User Story

**As a** system operator  
**I want** the application to load configuration from environment variables  
**So that** I can configure the application without rebuilding or hardcoding values

**As a** developer  
**I want** configuration validation to fail fast  
**So that** I know immediately if required configuration is missing

### File: `internal/config/config.go`

### Required Types

```go
type Config struct {
    Port        string
    DatabaseURL string
    LogLevel    string
}
```

### Required Functions

**Function:** `Load() (*Config, error)`

**Requirements:**
- Reads environment variables: `PORT`, `DATABASE_URL`, `LOG_LEVEL`
- Returns error if any required environment variable is missing
- Returns `*Config` populated with environment variable values
- Does not set defaults for missing values (fail fast)

**Test Alignment:**
- Must pass `TestLoad` with all test cases
- Must handle missing `PORT` → return error
- Must handle missing `DATABASE_URL` → return error
- Must handle missing `LOG_LEVEL` → return error
- Must successfully load when all env vars present

---

**Function:** `(c *Config) Validate() error`

**Requirements:**
- Validates that `Port` is not empty
- Validates that `DatabaseURL` is not empty
- Validates that `LogLevel` is one of: "debug", "info", "warn", "error"
- Returns descriptive error if validation fails
- Returns `nil` if all validations pass

**Test Alignment:**
- Must pass `TestConfig_Validate` with all test cases
- Must reject empty port
- Must reject empty database URL
- Must reject empty log level
- Must reject invalid log level values
- Must accept valid config

---

## Phase 3 — Logging Platform

### User Story

**As a** developer  
**I want** structured JSON logging throughout the application  
**So that** I can easily parse and analyze logs in production

**As a** system operator  
**I want** log level filtering  
**So that** I can control verbosity without code changes

**As a** developer  
**I want** context-aware logging with request IDs  
**So that** I can trace requests across the system

### File: `internal/platform/logger.go`

### Required Functions

**Function:** `NewLogger(level string) (*slog.Logger, error)`

**Requirements:**
- Accepts log level string: "debug", "info", "warn", "error"
- Returns error for invalid log level values
- Creates JSON-formatted logger using `slog.NewJSONHandler`
- Configures handler with appropriate log level
- Returns `*slog.Logger` instance

**Test Alignment:**
- Must pass `TestNewLogger` with all test cases
- Must accept valid log levels: debug, info, warn, error
- Must reject invalid log level
- Must return non-nil logger on success

---

**Log Format Requirements:**
- Output must be JSON format
- One log event per line
- Required fields: `time` (timestamp), `level`, `msg` (message)
- Optional fields: `request_id`, `component`
- Must support field injection via structured logging

**Test Alignment:**
- Must pass `TestLogger_LogFormat` - verify JSON structure
- Must pass `TestLogger_ContextAwareLogging` - verify context fields
- Must pass `TestLogger_LogLevelFiltering` - verify level filtering works
- Must pass `TestLogger_StructuredFields` - verify field injection

---

## Phase 4 — Database Foundation

### User Story

**As a** developer  
**I want** a database connection pool with proper lifecycle management  
**So that** the application can efficiently handle database operations

**As a** system operator  
**I want** database connectivity validated on startup  
**So that** the application fails fast if the database is unreachable

**As a** developer  
**I want** all database operations to support context timeouts  
**So that** queries don't hang indefinitely

### File: `internal/db/postgres.go`

### Required Types

```go
type Postgres struct {
    DB *sql.DB
}
```

### Required Functions

**Function:** `NewPostgres(databaseURL string) (*Postgres, error)`

**Requirements:**
- Opens database connection using `sql.Open("postgres", databaseURL)`
- Configures connection pool:
  - `SetMaxOpenConns(25)`
  - `SetMaxIdleConns(5)`
  - `SetConnMaxLifetime(5 * time.Minute)`
- Validates connection by calling `PingContext(context.Background())`
- Returns error if connection fails (fail fast)
- Returns `*Postgres` instance on success

**Test Alignment:**
- Must handle invalid database URL → return error
- Must handle empty database URL → return error
- Integration tests verify successful connection and ping

---

**Function:** `(p *Postgres) Close() error`

**Requirements:**
- Closes the database connection pool
- Calls `p.DB.Close()`
- Returns error if close fails

**Test Alignment:**
- Integration tests verify graceful close

---

**Function:** `(p *Postgres) Ping(ctx context.Context) error`

**Requirements:**
- Pings the database to verify connectivity
- Uses provided context for timeout/cancellation
- Returns error if ping fails

**Test Alignment:**
- Integration tests verify ping functionality

---

**Design Requirements:**
- All database operations must use `*Context` methods (e.g., `QueryContext`, `ExecContext`)
- Never use non-context methods
- Expose `*sql.DB` through struct (not raw `sql.DB` everywhere)

---

## Phase 5 — Migrations

### User Story

**As a** developer  
**I want** database schema versioned through SQL migrations  
**So that** I can track and apply schema changes consistently

### File: `migrations/001_create_users.sql`

### Required Schema

**Table:** `users`

**Columns:**
- `id` - UUID, PRIMARY KEY, generated by application
- `email` - TEXT, NOT NULL, UNIQUE
- `role` - TEXT, NOT NULL
- `created_at` - TIMESTAMP, NOT NULL, DEFAULT NOW()

**Constraints:**
- Email must be UNIQUE (enforced by database constraint)
- No hard deletes (soft deletes not required in Phase 1)
- No password storage (intentional - auth added later)

**Indexes:**
- Index on `email` column for faster lookups

**Test Alignment:**
- Manual verification: run migration and verify table structure
- Integration tests verify schema matches User model

---

## Phase 6 — Health Check Endpoint

### User Story

**As a** system operator  
**I want** a health check endpoint  
**So that** I can verify the application is running and responsive

**As a** container orchestrator  
**I want** a health check that always returns 200 when the process is alive  
**So that** I can determine liveness without external dependencies

### File: `internal/health/handler.go`

### Required Types

```go
type Handler struct {
    startTime time.Time
}

type Response struct {
    Status       string  `json:"status"`
    UptimeSeconds float64 `json:"uptime_seconds"`
}
```

### Required Functions

**Function:** `NewHandler(startTime time.Time) *Handler`

**Requirements:**
- Creates new Handler instance
- Stores start time for uptime calculation
- Returns `*Handler`

---

**Function:** `(h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request)`

**Requirements:**
- Implements `http.Handler` interface
- Only handles GET requests (router handles method matching)
- Calculates uptime: `time.Since(h.startTime).Seconds()`
- Returns JSON response with status "ok" and uptime in seconds
- Always returns HTTP 200 status code if process is alive
- Sets `Content-Type: application/json` header
- Does not require authentication
- Does not depend on database (Phase 1 requirement)

**Test Alignment:**
- Must pass `TestHandler_HealthCheck`:
  - GET /healthz returns 200
  - POST /healthz returns 405 (method not allowed)
  - GET /wrong-path returns 404
- Must pass `TestHandler_ResponseFormat`:
  - Response contains "status": "ok"
  - Response contains "uptime_seconds" as float64 > 0
- Must pass `TestHandler_AlwaysReturns200WhenAlive`
- Must pass `TestHandler_NoAuthRequired`
- Must pass `TestHandler_ContentType` - verify JSON content type

---

## Phase 7 — Router & Route Registration

### User Story

**As a** developer  
**I want** centralized route registration  
**So that** all routes are defined in one place and easy to discover

**As a** developer  
**I want** modules to register their own routes  
**So that** each module is self-contained and routes are co-located with handlers

### File: `internal/app/routes.go`

### Required Functions

**Function:** `NewRouter() *mux.Router` (or `*http.ServeMux`)

**Requirements:**
- Creates and returns new router instance
- Returns non-nil router
- Router must support route registration

**Test Alignment:**
- Must pass `TestNewRouter` - verify router is not nil

---

**Function:** `RegisterRoutes(router *mux.Router, healthHandler *health.Handler)` (or equivalent)

**Requirements:**
- Registers all application routes
- Registers health check route: GET /healthz → healthHandler
- Centralizes all route registration
- Does not register handlers inline (use handler instances)

**Alternative Pattern (Module Registration):**

**Function:** `health.Register(router *mux.Router, handler *Handler)`

**Requirements:**
- Each module provides Register function
- Module registers its own routes
- Routes are co-located with module code

**Test Alignment:**
- Must pass `TestRouter_HealthCheckRoute` - verify route exists
- Must pass `TestRouter_ModuleRegistration` - verify registration pattern works
- Must pass `TestRouter_NoInlineHandlers` - verify design pattern
- Must pass `TestRouter_CentralizedRegistration` - verify all routes in one place

---

## Phase 8 — Middleware Contracts

### 1️⃣ Request ID Middleware

### User Story

**As a** developer  
**I want** every request to have a unique ID  
**So that** I can trace requests across logs and services

**As a** security engineer  
**I want** request IDs to always be generated by the application  
**So that** I can trust request IDs and prevent ID spoofing

### File: `internal/middleware/requestid.go`

### Required Types

```go
type contextKey string

const requestIDKey contextKey = "request_id"
```

### Required Functions

**Function:** `RequestID(next http.Handler) http.Handler`

**Requirements:**
- Returns middleware function that wraps next handler
- Generates new UUID for each request (never trusts incoming X-Request-ID header)
- Attaches request ID to request context using `context.WithValue`
- Sets `X-Request-ID` response header with generated UUID
- Must run first in middleware chain (before logging middleware)

**Test Alignment:**
- Must pass `TestRequestID`:
  - Generates new request ID when none present
  - Ignores incoming request ID and generates new one
  - Attaches request ID to context
  - X-Request-ID header contains valid UUID
- Must pass `TestRequestID_MustRunFirst` - verify request ID available in handlers
- Must pass `TestGetRequestID` - verify context extraction works

---

**Function:** `GetRequestID(ctx context.Context) string`

**Requirements:**
- Extracts request ID from context
- Returns empty string if request ID not in context
- Returns request ID string if present

---

### 2️⃣ Logging Middleware

### User Story

**As a** developer  
**I want** all HTTP requests to be logged with structured data  
**So that** I can analyze request patterns and debug issues

**As a** system operator  
**I want** request duration logged  
**So that** I can identify slow endpoints

### File: `internal/middleware/logging.go`

### Required Functions

**Function:** `Logging(logger *slog.Logger) func(http.Handler) http.Handler`

**Requirements:**
- Returns middleware function that wraps next handler
- Captures request start time
- Logs request completion with structured fields:
  - `method` - HTTP method (e.g., "GET", "POST")
  - `path` - Request path
  - `status` - HTTP status code
  - `duration_ms` - Request duration in milliseconds
  - `request_id` - Request ID from context (if present)
- Logs after request completes (after next.ServeHTTP)
- Uses provided logger instance

**Test Alignment:**
- Must pass `TestLogging` - verify all required fields logged
- Must pass `TestLogging_RequiredFields` - verify JSON structure and field presence
- Must pass `TestLogging_RequestIDPropagation` - verify request ID included in logs

---

### 3️⃣ Recovery Middleware

### User Story

**As a** developer  
**I want** panics to be caught and logged  
**So that** the application doesn't crash and I can debug issues

**As a** security engineer  
**I want** stack traces to never be exposed to clients  
**So that** sensitive information is not leaked

### File: `internal/middleware/recovery.go`

### Required Functions

**Function:** `Recovery(logger *slog.Logger) func(http.Handler) http.Handler`

**Requirements:**
- Returns middleware function that wraps next handler
- Uses `defer` and `recover()` to catch panics
- Logs panic details including stack trace using `debug.Stack()`
- Returns HTTP 500 status code on panic
- Returns generic JSON error response: `{"error": "Internal server error"}`
- Never includes stack trace in HTTP response
- Always logs stack trace internally

**Test Alignment:**
- Must pass `TestRecovery`:
  - Catches panic and returns 500
  - Does not leak stack trace in response
  - Allows normal requests to pass through
  - Logs stack trace internally
- Must pass `TestRecovery_GenericErrorResponse` - verify generic error format
- Must pass `TestRecovery_LogsStackTrace` - verify stack trace in logs

---

### 4️⃣ Security Headers Middleware

### User Story

**As a** security engineer  
**I want** baseline security headers on all responses  
**So that** the application has basic protection against common attacks

### File: `internal/middleware/security.go`

### Required Functions

**Function:** `SecurityHeaders(next http.Handler) http.Handler`

**Requirements:**
- Returns middleware function that wraps next handler
- Sets the following response headers before calling next handler:
  - `X-Frame-Options: DENY`
  - `X-Content-Type-Options: nosniff`
  - `Referrer-Policy: strict-origin-when-cross-origin`
- Headers must be set on all responses
- Headers are applied to all routes

**Test Alignment:**
- Must pass `TestSecurityHeaders` - verify all headers set correctly
- Must pass `TestSecurityHeaders_AllHeadersPresent` - verify all three headers
- Must pass `TestSecurityHeaders_AppliedToAllRoutes` - verify headers on all paths

---

## Phase 9 — Users Vertical Slice

### User Story

**As a** developer  
**I want** a complete user management feature with proper layering  
**So that** I can create and retrieve users with clean architecture

**As a** developer  
**I want** input validation and business logic separation  
**So that** I can maintain and test code easily

### File: `internal/users/model.go`

### Required Types

```go
type User struct {
    ID        uuid.UUID `json:"id" db:"id"`
    Email     string    `json:"email" db:"email"`
    Role      string    `json:"role" db:"role"`
    CreatedAt time.Time `json:"created_at" db:"created_at"`
}
```

**Requirements:**
- Struct must match database schema exactly
- JSON tags for API responses
- Database tags for SQL scanning
- All fields must be exported

**Test Alignment:**
- Must pass `TestUser_Model` - verify struct structure
- Must pass `TestUser_MatchesDBSchema` - verify field alignment
- Must pass `TestUser_JSONTags` - verify JSON serialization

---

### File: `internal/users/repository.go`

### Required Interface

```go
type Repository interface {
    Create(ctx context.Context, user *User) error
    GetByID(ctx context.Context, id uuid.UUID) (*User, error)
    GetByEmail(ctx context.Context, email string) (*User, error)
}
```

### Required Implementation

**Type:** `postgresRepository struct`

**Requirements:**
- Implements `Repository` interface
- Contains `*sql.DB` field
- All methods require `context.Context` as first parameter
- No logging in repository layer
- No HTTP logic in repository layer
- Only layer that executes SQL queries

---

**Function:** `NewRepository(db *sql.DB) Repository`

**Requirements:**
- Creates new repository instance
- Returns Repository interface

---

**Function:** `(r *postgresRepository) Create(ctx context.Context, user *User) error`

**Requirements:**
- Executes INSERT query: `INSERT INTO users (id, email, role, created_at) VALUES ($1, $2, $3, $4)`
- Uses `ExecContext` with provided context
- Returns error if email already exists (unique constraint violation)
- Returns error if database operation fails

**Test Alignment:**
- Integration tests verify create functionality
- Integration tests verify email uniqueness constraint

---

**Function:** `(r *postgresRepository) GetByID(ctx context.Context, id uuid.UUID) (*User, error)`

**Requirements:**
- Executes SELECT query: `SELECT id, email, role, created_at FROM users WHERE id = $1`
- Uses `QueryRowContext` with provided context
- Scans result into User struct
- Returns `sql.ErrNoRows` wrapped error if user not found
- Returns error if database operation fails

**Test Alignment:**
- Integration tests verify get by ID
- Integration tests verify not found error handling

---

**Function:** `(r *postgresRepository) GetByEmail(ctx context.Context, email string) (*User, error)`

**Requirements:**
- Executes SELECT query: `SELECT id, email, role, created_at FROM users WHERE email = $1`
- Uses `QueryRowContext` with provided context
- Scans result into User struct
- Returns `sql.ErrNoRows` wrapped error if user not found
- Returns error if database operation fails

**Test Alignment:**
- Integration tests verify get by email
- Integration tests verify not found error handling

---

### File: `internal/users/service.go`

### Required Types

```go
type Service struct {
    repo Repository
}
```

### Required Functions

**Function:** `NewService(repo Repository) *Service`

**Requirements:**
- Creates new service instance
- Accepts Repository interface (dependency injection)
- Returns `*Service`

---

**Function:** `(s *Service) CreateUser(ctx context.Context, email, role string) (*User, error)`

**Requirements:**
- Validates email format (must contain "@" and ".")
- Validates role is one of: "user", "admin"
- Returns validation error if inputs invalid
- Generates UUID for user ID
- Sets CreatedAt to current time
- Calls `repo.Create(ctx, user)`
- Handles duplicate email error from repository
- Returns created user on success

**Test Alignment:**
- Must handle valid email and role
- Must reject invalid email format
- Must reject empty email
- Must accept valid roles
- Must reject invalid roles
- Must handle duplicate email (from repository error)

---

**Function:** `(s *Service) GetUserByID(ctx context.Context, id uuid.UUID) (*User, error)`

**Requirements:**
- Validates UUID format (should already be UUID type, but verify)
- Calls `repo.GetByID(ctx, id)`
- Returns user if found
- Returns typed error if not found
- Returns error if repository operation fails

**Test Alignment:**
- Must handle valid UUID
- Must handle invalid UUID format
- Must handle empty ID
- Must handle user not found

---

**Function:** `(s *Service) GetUserByEmail(ctx context.Context, email string) (*User, error)`

**Requirements:**
- Validates email format
- Calls `repo.GetByEmail(ctx, email)`
- Returns user if found
- Returns typed error if not found
- Returns error if repository operation fails

**Test Alignment:**
- Must handle valid email
- Must handle invalid email format
- Must handle user not found

---

**Design Requirements:**
- Service layer contains business logic
- Service layer validates inputs
- Service layer enforces business rules and invariants
- Service layer does not contain SQL or HTTP logic

---

### File: `internal/users/handler.go`

### Required Types

```go
type Handler struct {
    service *Service
}
```

### Required Functions

**Function:** `NewHandler(service *Service) *Handler`

**Requirements:**
- Creates new handler instance
- Accepts Service dependency
- Returns `*Handler`

---

**Function:** `(h *Handler) CreateUser(w http.ResponseWriter, r *http.Request)`

**Requirements:**
- Parses JSON request body into struct with `email` and `role` fields
- Returns 400 if JSON parsing fails
- Returns 400 if email or role missing
- Calls `h.service.CreateUser(r.Context(), email, role)`
- Maps service errors to HTTP status codes:
  - Validation error → 400 Bad Request
  - Duplicate email → 409 Conflict
  - Internal error → 500 Internal Server Error
- Sets `Content-Type: application/json` header
- Returns JSON response with created user (201 Created) or error
- Always returns JSON (even for errors)

**Test Alignment:**
- Must pass `TestHandler_CreateUser`:
  - Creates user with valid input → 201
  - Returns 400 for invalid JSON
  - Returns 400 for missing email
  - Returns 400 for invalid email format
  - Returns 409 for duplicate email
- Must pass `TestHandler_ErrorMapping` - verify error to status code mapping
- Must pass `TestHandler_AlwaysReturnsJSON` - verify all responses are JSON
- Must pass `TestHandler_ContentType` - verify content type header

---

**Function:** `(h *Handler) GetUserByID(w http.ResponseWriter, r *http.Request)`

**Requirements:**
- Extracts ID from URL path (router provides this)
- Validates ID is valid UUID format
- Returns 400 if UUID invalid
- Calls `h.service.GetUserByID(r.Context(), id)`
- Maps service errors to HTTP status codes:
  - Invalid UUID → 400 Bad Request
  - User not found → 404 Not Found
  - Internal error → 500 Internal Server Error
- Sets `Content-Type: application/json` header
- Returns JSON response with user (200 OK) or error
- Always returns JSON

**Test Alignment:**
- Must pass `TestHandler_GetUserByID`:
  - Returns user for valid ID → 200
  - Returns 400 for invalid UUID
  - Returns 404 for non-existent user

---

### File: `internal/users/register.go`

### Required Functions

**Function:** `Register(router *mux.Router, handler *Handler)`

**Requirements:**
- Registers user routes:
  - POST /api/users → handler.CreateUser
  - GET /api/users/{id} → handler.GetUserByID
- Uses router's method matching
- Co-locates route registration with handler code

**Test Alignment:**
- Routes must be accessible and functional

---

## Phase 1 — Entry Point & Process Lifecycle

### User Story

**As a** system operator  
**I want** the application to start up cleanly with proper initialization order  
**So that** I can deploy and run the application reliably

**As a** system operator  
**I want** graceful shutdown on termination signals  
**So that** in-flight requests complete before the process exits

### File: `cmd/api/main.go`

### Required Function

**Function:** `main()`

**Requirements:**
- Loads configuration using `config.Load()`
  - Exits with error if config load fails
- Initializes logger using `platform.NewLogger(cfg.LogLevel)`
  - Exits with error if logger initialization fails
- Connects to database using `db.NewPostgres(cfg.DatabaseURL)`
  - Exits with error if database connection fails
  - Defers database close
- Builds router using `app.NewRouter()`
  - Registers all routes using `app.RegisterRoutes()` or module Register functions
- Creates HTTP server:
  - Address: `":" + cfg.Port`
  - Handler: router
  - ReadTimeout: 15 seconds
  - WriteTimeout: 15 seconds
  - IdleTimeout: 60 seconds
- Sets up signal handling:
  - Listens for SIGINT and SIGTERM
  - On signal: gracefully shuts down server with 30 second timeout
  - On signal: closes database connection
  - Logs shutdown process
  - Exits cleanly
- Starts server using `server.ListenAndServe()`
  - Logs server start with port
  - Exits with error if server fails (except ErrServerClosed during shutdown)

**Design Requirements:**
- No global variables
- No hardcoded ports (use config.Port)
- Panics should result in process exit after logging
- All errors logged before exit
- Proper cleanup on shutdown

**Test Alignment:**
- Integration tests verify full lifecycle
- Signal handling tests verify graceful shutdown
- Failure tests verify exit on config/DB/router failures

---

## Phase 10 — Dockerization

### User Story

**As a** developer  
**I want** the application containerized  
**So that** I can run it consistently across environments

**As a** system operator  
**I want** Docker Compose setup with database  
**So that** I can run the full stack with one command

### File: `docker/Dockerfile`

### Requirements

- Multi-stage build:
  - Build stage: uses `golang:1.21-alpine`
  - Runtime stage: uses `alpine:latest`
- Builds static binary with CGO disabled
- Copies only binary to runtime stage
- Runs as non-root user
- Exposes port 8080
- Healthcheck: calls `/healthz` endpoint
- CMD runs the binary

---

### File: `docker/docker-compose.yml`

### Requirements

- Two services: `api` and `postgres`
- Postgres service:
  - Uses `postgres:15-alpine` image
  - Environment variables for user, password, database
  - Persistent volume for data
  - Healthcheck using `pg_isready`
  - Exposes port 5432
- API service:
  - Builds from Dockerfile
  - Environment variables: PORT, DATABASE_URL, LOG_LEVEL
  - Depends on postgres service (waits for healthy)
  - Exposes port 8080
- Volume: `postgres_data` for database persistence

---

## Testing Strategy

### Unit Tests

Each phase has corresponding test file:
- `internal/config/config_test.go`
- `internal/platform/logger_test.go`
- `internal/db/postgres_test.go`
- `internal/health/handler_test.go`
- `internal/app/routes_test.go`
- `internal/middleware/*_test.go`
- `internal/users/*_test.go`
- `cmd/api/main_test.go`

### Integration Tests

Tests marked with `t.Skip()` require:
- Running database instance
- Full application setup
- Use testcontainers or similar for automated testing

### Test-Driven Development

1. Run tests: `go test ./internal/config`
2. Tests fail (red) - expected
3. Implement code to make tests pass (green)
4. Refactor while keeping tests green
5. Move to next phase

---

## Success Criteria

Phase 1 is complete when:

1. All unit tests pass
2. Application starts successfully with environment variables
3. Health check endpoint returns 200
4. Graceful shutdown works on SIGINT/SIGTERM
5. Docker Compose setup runs successfully
6. Users can be created and retrieved via API
7. All middleware functions correctly
8. Structured logging works throughout
9. No global variables
10. No hardcoded values

---

## Documentation References

Each phase includes links to relevant Go documentation and best practices. Refer to these when implementing:

- Go standard library packages
- Database/sql patterns
- HTTP server lifecycle
- Middleware patterns
- Structured logging
- Docker best practices
