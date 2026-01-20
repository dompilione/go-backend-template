# Testing Guide - Phase 1 Implementation

This document describes the test suite created for Phase 1 of the Go API implementation. These tests are designed for **Test-Driven Development (TDD)** - write tests first, then implement code to make them pass.

## Test Structure

Tests have been created for all phases specified in `phase1.md`:

### Phase 1 - Entry Point (`cmd/api/main_test.go`)
- Process lifecycle verification
- Signal handling
- Graceful shutdown behavior
- Failure rules

### Phase 2 - Configuration System (`internal/config/config_test.go`)
- Environment variable loading
- Required field validation
- Fail-fast behavior on missing config
- Log level validation

### Phase 3 - Logging Platform (`internal/platform/logger_test.go`)
- JSON structured logging format
- Required fields (timestamp, level, message, request_id, component)
- Context-aware logging
- Log level filtering

### Phase 4 - Database Foundation (`internal/db/postgres_test.go`)
- Connection pool setup
- Timeout enforcement
- Startup validation (ping)
- Close method

### Phase 6 - Health Check Endpoint (`internal/health/handler_test.go`)
- GET /healthz endpoint
- Response format validation
- Always returns 200 when alive
- No authentication required

### Phase 7 - Router & Route Registration (`internal/app/routes_test.go`)
- Centralized route registration
- Module registration pattern
- No inline handlers

### Phase 8 - Middleware Contracts

#### Request ID Middleware (`internal/middleware/requestid_test.go`)
- UUID generation per request
- Context attachment
- X-Request-ID header
- Never trusts incoming IDs

#### Logging Middleware (`internal/middleware/logging_test.go`)
- Request start/end logging
- Method, path, status, duration logging
- Request ID propagation

#### Recovery Middleware (`internal/middleware/recovery_test.go`)
- Panic catching
- Stack trace logging (internal only)
- Generic 500 response (no stack trace leak)

#### Security Headers Middleware (`internal/middleware/security_test.go`)
- X-Frame-Options
- X-Content-Type-Options
- Referrer-Policy

### Phase 9 - Users Vertical Slice

#### Model (`internal/users/model_test.go`)
- User struct validation
- JSON serialization
- Matches DB schema

#### Repository (`internal/users/repository_test.go`)
- Context required for all methods
- No logging
- No HTTP logic
- Row scanning

#### Service (`internal/users/service_test.go`)
- Input validation
- Business rule enforcement
- Invariant checking

#### Handler (`internal/users/handler_test.go`)
- JSON parsing
- Error to HTTP status mapping
- Always returns JSON

## Running Tests

### Run all tests
```bash
go test ./...
```

### Run tests for a specific package
```bash
go test ./internal/config
go test ./internal/health
# etc.
```

### Run tests with verbose output
```bash
go test -v ./...
```

### Run tests with coverage
```bash
go test -cover ./...
```

### Run tests in short mode (skips integration tests)
```bash
go test -short ./...
```

## TDD Workflow

1. **Run tests** - They should fail initially (red)
   ```bash
   go test ./internal/config
   ```

2. **Implement minimal code** to make tests pass (green)
   - Start with the simplest implementation
   - Focus on one test at a time

3. **Refactor** while keeping tests green
   - Improve code quality
   - Maintain test coverage

4. **Repeat** for each phase

## Test Notes

### Integration Tests
Some tests are marked with `t.Skip()` because they require:
- Running database (PostgreSQL)
- Full application setup
- External dependencies

These should be implemented using:
- `testcontainers` for database testing
- Integration test suite for full application lifecycle

### Mocking
Tests that require service/repository mocks use interfaces. Implement these interfaces in your code to enable proper testing.

### Test Helpers
Some test files include helper functions that should be moved to the actual implementation files. These are marked with comments.

## Next Steps

1. Initialize Go module (if not already done):
   ```bash
   go mod init <module-name>
   ```

2. Add dependencies as needed:
   ```bash
   go get github.com/google/uuid
   go get github.com/lib/pq
   # etc.
   ```

3. Start implementing Phase 2 (Config) - it's the foundation for everything else

4. Run tests frequently to ensure you're on the right track

5. Once all unit tests pass, implement integration tests for database-dependent functionality

## Test Coverage Goals

- **Unit tests**: Fast, isolated tests for individual components
- **Integration tests**: Tests that require external dependencies
- **End-to-end tests**: Full application lifecycle tests

Aim for high test coverage, but focus on testing behavior, not just lines of code.

