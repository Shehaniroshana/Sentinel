# Sentinel (Auth & Identity System)

Sentinel is an enterprise-grade Authentication & Identity System built with Go. It is designed with **Clean Architecture** principles to ensure scalability, maintainability, and testability.

## 🚀 Features

- **Robust Authentication**:
    - User Registration & Login
    - JWT Access Tokens (HS256)
    - Refresh Token Rotation
    - Secure Password Hashing (Bcrypt)
    - Protected Profile Endpoint (`/auth/me`)
- **Modern Architecture**:
    - **Clean Architecture**: Strict separation of Domain, Ports, and Adapters.
    - **Dependency Injection**: Modular and testable code structure.
- **Enterprise Ready**:
    - **Structured Logging**: Using Uber's Zap library.
    - **Graceful Shutdown**: Handles OS signals for safe termination.
    - **Dockerized**: Ready for containerized environments.
    - **Swagger API Docs**: Auto-generated interactive documentation.

## 🛠️ Tech Stack

- **Language**: Go 1.25+
- **Framework**: Chi Router (Lightweight & Idiomatic)
- **Database**: PostgreSQL
- **ORM**: GORM
- **Authentication**: JWT (`golang-jwt/jwt`)
- **Configuration**: Viper
- **Logging**: Zap (`go.uber.org/zap`)
- **Testing**: Testify (`stretchr/testify`)

## 🏁 Getting Started

### Prerequisites

- [Go](https://go.dev/dl/) (version 1.22 or newer - Go 1.24+ will be auto-downloaded)
- [Docker](https://www.docker.com/products/docker-desktop) & Docker Compose

### 📦 Installation

1.  **Clone the repository**:
    ```bash
    git clone https://github.com/yourusername/sentinel.git
    cd sentinel
    ```

2.  **Environment Setup**:
    Copy the example environment file:
    ```bash
    cp .env.example .env
    ```
    *Note: The default `.env` is configured for local Docker usage.*

### 🏃 Running the Application

#### Option 1: Using Docker (Recommended)
Build and start the application and database containers:
```bash
make up
```
The server will start at `http://localhost:8080`.

#### Option 2: Local Development
Ensure you have a PostgreSQL instance running and updated in `.env`.
```bash
# Using the startup script (recommended)
./start-server.sh

# Or directly with Go
GOTOOLCHAIN=auto go run cmd/server/main.go
```

## 📖 API Documentation

Sentinel comes with built-in Swagger documentation.

1.  Start the application.
2.  Navigate to **[http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html)** in your browser.

## 🗄️ Database Migrations

Sentinel includes an automatic migration system that runs on startup.

### Migration Management
```bash
# Check migration status
./migrate.sh status

# Create new migration
./migrate.sh create add_user_avatar

# Run migrations manually (optional - automatic on startup)
./migrate.sh up

# Rollback migration
./migrate.sh down 001_create_users
```

Migrations are automatically applied when the server starts. See [migrations/README.md](migrations/README.md) for detailed documentation.

## 🧪 Testing

The project includes both Unit and Integration tests.

### Run Unit Tests
Tests the business logic with mocked dependencies.
```bash
go test -v ./internal/adapters/service/...
```

### Run Integration Tests
Tests the full HTTP flow against a running server.
*Ensure the server is running on `localhost:8080` before running these tests.*
```bash
go test -v ./tests/integration/...
```

## 📂 Project Structure

```
Sentinel/
├── start-server.sh     # Server startup script with auto Go toolchain
├── migrate.sh          # Migration management script
├── cmd/
│   ├── migrate/        # Migration CLI tool
│   └── server/         # Application entry point
├── config/             # Configuration loading (Viper)
├── internal/
│   ├── adapters/       # Implementation details (HTTP, DB, etc.)
│   │   ├── handler/    # HTTP Handlers & Middleware
│   │   ├── repository/ # GORM Repository Implementations
│   │   └── service/    # Business Logic Implementations
│   ├── core/           # Pure Domain Logic
│   │   ├── domain/     # Entities (User, Token)
│   │   └── ports/      # Interfaces (Service, Repository)
│   ├── database/       # DB Connection logic
│   └── migration/      # Migration system
├── migrations/         # Database migration files (*.up.sql, *.down.sql)
├── pkg/
│   └── logger/         # Shared Logger utility
├── tests/              # Integration tests & Mocks
├── docs/               # Generated Swagger docs
├── Dockerfile
├── docker-compose.yml
└── Makefile
```
