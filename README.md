# Go API Template

## Project Description

This project is a RESTful API template built with Go. It implements a layered architecture (Model-Controller-Repository) ensuring separation of concerns, maintainability, and testability. The application uses the standard library's `net/http` ServeMux for routing and `pgx` as the driver for high-performance PostgreSQL database interactions.

### Tech Stacks

- **Language**: Go 1.25 or higher
- **Database**: PostgreSQL
- **Driver**: pgx/v5 (via database/sql stdlib adapter)
- **Routing**: net/http ServeMux
- **Authentication**: JWT (Access and Refresh Tokens)

## Getting Started

### Prerequisites

- Go 1.25 or higher
- PostgreSQL instance

### Environment Variables

The application configuration is managed via environment variables. Ensure the following variables are set (e.g., in a `.env` file):

| Variable                   | Description                           | Default          |
| -------------------------- | ------------------------------------- | ---------------- |
| `ALLOWED_ORIGINS`          | Allowed origins for CORS              | `*`              |
| `PORT`                     | Port for the HTTP server to listen on | `3000`           |
| `DATABASE_URL`             | PostgreSQL connection string          | (Required)       |
| `ACCESS_TOKEN_SECRET`      | Secret key for signing access JWTs    | `access-secret`  |
| `REFRESH_TOKEN_SECRET`     | Secret key for signing refresh JWTs   | `refresh-secret` |
| `ACCESS_TOKEN_EXPIRES_IN`  | Duration for access token validity    | `15m`            |
| `REFRESH_TOKEN_EXPIRES_IN` | Duration for refresh token validity   | `168h`           |

### Installation and Execution

1.  Install dependencies

    ```bash
    go mod download
    ```

2.  Run the tests

    ```bash
    go test ./...
    ```

3.  Run the application
    ```bash
    go run cmd/server/main.go
    ```

## Project Structure

- `cmd/server/`: Entry point of the application. Handles configuration loading, database connection, dependency injection, and server startup.
- `internal/config/`: Configuration management logic.
- `internal/controllers/`: HTTP handlers responsible for parsing requests, invoking business logic, and formatting responses.
- `internal/database/`: Database connection pooling and management.
- `internal/middleware/`: HTTP middleware components (Logging, CORS, Authentication).
- `internal/models/`: Domain entities and repository interface definitions.
- `internal/repositories/`: Concrete implementations of data access layers (e.g., PostgreSQL).
- `internal/routes/`: Route registration and handler mapping.
- `internal/utils/`: Shared utilities including JWT handling and standard API response helpers.

## Development Guide

For instructions on adding new entities and running tests, please refer to [DEVELOPMENT.md](DEVELOPMENT.md).
