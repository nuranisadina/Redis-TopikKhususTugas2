# Redis Method Tracker

A production-quality REST API server built with **Go** and **Redis**, featuring a comprehensive method tracking system that logs every HTTP request into Redis Streams.

---

## Table of Contents

1. [Project Overview](#project-overview)
2. [Architecture](#architecture)
3. [Folder Structure](#folder-structure)
4. [Redis Usage](#redis-usage)
5. [Method Tracking](#method-tracking)
6. [Setup Instructions](#setup-instructions)
7. [How to Run](#how-to-run)
8. [API Documentation](#api-documentation)
9. [Example Curl Requests](#example-curl-requests)
10. [Example Redis Stored Data](#example-redis-stored-data)
11. [Troubleshooting](#troubleshooting)
12. [AI Generation Prompt](#ai-generation-prompt)

---

## Project Overview

This project implements a RESTful API server that:

- Manages **user data** (CRUD operations) stored entirely in Redis
- Tracks **every HTTP request** with detailed metrics (endpoint, method, status code, execution time, timestamp, request ID)
- Stores tracking logs in **Redis Streams** for real-time observability
- Follows **clean architecture** with dependency injection, SOLID principles, and proper error handling
- Includes **middleware** for request tracking, request ID generation, structured logging, and panic recovery
- Supports **graceful shutdown** for production deployments

### Technology Stack

| Component      | Technology                |
|----------------|---------------------------|
| Language        | Go 1.22+                  |
| HTTP Router     | chi/v5                    |
| Data Store      | Redis (go-redis/v9)       |
| UUID            | google/uuid               |
| Configuration   | godotenv                  |
| Testing         | testify                   |
| Logging         | log/slog (structured JSON)|

---

## Architecture

The project follows **Clean Architecture** with clear separation of concerns:

```
┌──────────────────────────────────────────────┐
│                HTTP Request                   │
├──────────────────────────────────────────────┤
│  Middleware Layer                              │
│  (RequestID → Recovery → Logger → Tracker)    │
├──────────────────────────────────────────────┤
│  Handler Layer (HTTP transport)               │
│  - Parses request, validates input            │
│  - Returns standardized JSON responses        │
├──────────────────────────────────────────────┤
│  Service Layer (Business Logic)               │
│  - Orchestrates domain operations             │
│  - Applies validation rules                   │
├──────────────────────────────────────────────┤
│  Repository Layer (Data Access)               │
│  - Redis read/write operations                │
│  - JSON serialization / deserialization        │
├──────────────────────────────────────────────┤
│  Redis (Data Store)                           │
│  - User data (Hash/String)                    │
│  - Tracking logs (Stream)                     │
└──────────────────────────────────────────────┘
```

### Key Design Principles

- **Dependency Injection**: All layers receive their dependencies via constructors
- **Interface-based contracts**: Repository and Service layers expose interfaces, enabling testability
- **Error wrapping**: All errors are wrapped with `fmt.Errorf("context: %w", err)` for full traceability
- **Context timeouts**: Every Redis operation has a dedicated context timeout
- **Graceful shutdown**: The server handles SIGINT/SIGTERM and drains connections before exiting

---

## Folder Structure

```
.
├── cmd/
│   └── server/
│       └── main.go              # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go            # Environment-based configuration
│   ├── models/
│   │   ├── user.go              # User domain model
│   │   ├── request.go           # Request DTOs with validation
│   │   └── response.go          # Standard API response & tracking entry
│   ├── repository/
│   │   └── user_repository.go   # Redis-backed user persistence
│   ├── services/
│   │   └── user_service.go      # Business logic layer
│   ├── handlers/
│   │   ├── user_handler.go      # User CRUD HTTP handlers
│   │   └── health_handler.go    # Health check & tracking log endpoints
│   ├── middleware/
│   │   ├── request_id.go        # UUID-based request ID generation
│   │   ├── logger.go            # Structured request logging
│   │   ├── recovery.go          # Panic recovery
│   │   └── tracking.go          # Method tracking (writes to Redis Stream)
│   └── tracker/
│       └── tracker.go           # Redis Stream-based tracking engine
├── pkg/
│   └── redis/
│       └── client.go            # Reusable Redis client factory
├── routes/
│   └── routes.go                # Route definitions and DI wiring
├── scripts/
│   └── setup.sh                 # Setup script for local development
├── tests/
│   ├── user_service_test.go     # Unit tests for service layer
│   └── handler_test.go          # HTTP handler tests
├── .env.example                 # Environment variable template
├── .gitignore
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

### Layer Explanations

| Directory           | Purpose |
|----------------------|---------|
| `cmd/server/`        | Application bootstrap — loads config, creates Redis client, starts server with graceful shutdown |
| `internal/config/`   | Loads environment variables (with `.env` fallback via godotenv) |
| `internal/models/`   | Domain models, request/response DTOs, and input validation |
| `internal/repository/`| Data access layer — all Redis read/write operations isolated here |
| `internal/services/` | Business logic — validation, UUID generation, orchestration |
| `internal/handlers/` | HTTP handlers — thin controllers that delegate to services |
| `internal/middleware/`| Cross-cutting concerns — logging, recovery, tracking, request IDs |
| `internal/tracker/`  | Redis Stream-backed tracking engine |
| `pkg/redis/`         | Reusable Redis client with connection pooling |
| `routes/`            | Central route registration and dependency wiring |
| `tests/`             | Unit tests for service and handler layers |

---

## Redis Usage

Redis serves two primary purposes in this application:

### 1. User Data Storage

Users are stored as JSON-serialized strings with the key pattern `user:{id}`:

```
Key:   user:550e8400-e29b-41d4-a716-446655440000
Value: {"id":"550e8400-...","name":"John Doe","email":"john@example.com","created_at":"2026-01-01T10:00:00Z"}
```

A Redis **Set** (`users`) tracks all user IDs for listing operations. This enables:
- **O(1)** single-user lookups via `GET user:{id}`
- **O(n)** batch retrieval via `SMEMBERS users` → `MGET user:{id1} user:{id2} ...`
- **Atomic operations** via Redis pipelines (transactional `SET` + `SADD`)

### 2. Method Tracking Logs (Redis Stream)

Every HTTP request is logged to a Redis Stream (`tracking:requests`):

```
Stream: tracking:requests
Entry:  { "data": "{\"endpoint\":\"/users\",\"method\":\"GET\",\"status_code\":200,...}" }
```

The stream is capped at **10,000 entries** (approximate) to prevent unbounded growth.

### Connection Configuration

| Setting       | Value  | Description |
|---------------|--------|-------------|
| Pool Size     | 20     | Maximum concurrent connections |
| Min Idle Conns| 5      | Minimum idle connections maintained |
| Dial Timeout  | 5s     | Connection establishment timeout |
| Read Timeout  | 3s     | Read operation timeout |
| Write Timeout | 3s     | Write operation timeout |

---

## Method Tracking

The method tracking system captures detailed metrics for every HTTP request:

### How It Works

1. **Request arrives** → `RequestID` middleware assigns a UUID
2. **Request processed** → Handler executes, writing the response
3. **After response** → `RequestTracker` middleware calculates duration and records:

```json
{
  "endpoint": "/users",
  "method": "GET",
  "status_code": 200,
  "duration_ms": 18,
  "timestamp": "2026-01-01T10:00:00Z",
  "request_id": "550e8400-e29b-41d4-a716-446655440000"
}
```

4. **Stored asynchronously** → The tracking entry is written to Redis Stream in a goroutine to avoid blocking the response

### Viewing Tracking Logs

Retrieve the most recent 100 tracking entries:

```bash
curl http://localhost:8080/tracking/logs
```

### Redis CLI Inspection

```bash
# View last 10 tracking entries
redis-cli XREVRANGE tracking:requests + - COUNT 10

# Count total entries
redis-cli XLEN tracking:requests
```

---

## Setup Instructions

### Prerequisites

- **Go** 1.22 or later: [Download Go](https://go.dev/dl/)
- **Redis** 7.0 or later
- **Make** (optional, for Makefile commands)

### Redis Installation

#### Windows

**Option 1: Using WSL (Recommended)**

```bash
sudo apt update
sudo apt install redis-server
sudo service redis-server start
```

**Option 2: Using Memurai (Native Windows Redis)**

Download from [https://www.memurai.com/](https://www.memurai.com/) and install.

**Option 3: Using Docker**

```bash
docker run -d --name redis -p 6379:6379 redis:7-alpine
```

#### Linux (Ubuntu/Debian)

```bash
sudo apt update
sudo apt install redis-server
sudo systemctl start redis-server
sudo systemctl enable redis-server
```

#### macOS

```bash
brew install redis
brew services start redis
```

### Verify Redis is running

```bash
redis-cli ping
# Expected: PONG
```

### Environment Configuration

1. Copy the environment template:

```bash
cp .env.example .env
```

2. Edit `.env` as needed:

```env
APP_PORT=8080

REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0
```

### Install Go Dependencies

```bash
go mod tidy
```

---

## How to Run

### Using Make

```bash
# Run the server
make run

# Build the binary
make build

# Run tests
make test

# Run linter
make lint
```

### Using Go Directly

```bash
# Run the server
go run ./cmd/server/main.go

# Build the binary
go build -o bin/server.exe ./cmd/server/main.go

# Run tests
go test -v -race ./...
```

### Expected Startup Output

```json
{"time":"2026-01-01T10:00:00Z","level":"INFO","msg":"connected to redis","addr":"localhost:6379"}
{"time":"2026-01-01T10:00:00Z","level":"INFO","msg":"server starting","port":"8080"}
```

---

## API Documentation

### Base URL

```
http://localhost:8080
```

### Endpoints

| Method   | Endpoint         | Description           |
|----------|------------------|-----------------------|
| `GET`    | `/health`        | Health check          |
| `POST`   | `/users`         | Create a new user     |
| `GET`    | `/users`         | Get all users         |
| `GET`    | `/users/{id}`    | Get user by ID        |
| `DELETE` | `/users/{id}`    | Delete user by ID     |
| `GET`    | `/tracking/logs` | View tracking logs    |

### Response Format

All responses follow a standard JSON envelope:

```json
{
  "success": true,
  "message": "optional message",
  "data": {},
  "error": "optional error message"
}
```

### Endpoint Details

#### Health Check

```
GET /health
```

Response (200 OK):
```json
{
  "success": true,
  "message": "health check",
  "data": {
    "status": "connected",
    "redis": "connected",
    "timestamp": "2026-01-01T10:00:00Z",
    "service_name": "redis-method-tracker"
  }
}
```

#### Create User

```
POST /users
Content-Type: application/json

{
  "name": "John Doe",
  "email": "john@example.com"
}
```

Response (201 Created):
```json
{
  "success": true,
  "message": "user created successfully",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "John Doe",
    "email": "john@example.com",
    "created_at": "2026-01-01T10:00:00Z"
  }
}
```

Validation Rules:
- `name`: Required, 2–100 characters
- `email`: Required, valid email format

#### Get All Users

```
GET /users
```

Response (200 OK):
```json
{
  "success": true,
  "data": [
    {
      "id": "550e8400-...",
      "name": "John Doe",
      "email": "john@example.com",
      "created_at": "2026-01-01T10:00:00Z"
    }
  ]
}
```

#### Get User by ID

```
GET /users/{id}
```

Response (200 OK):
```json
{
  "success": true,
  "data": {
    "id": "550e8400-...",
    "name": "John Doe",
    "email": "john@example.com",
    "created_at": "2026-01-01T10:00:00Z"
  }
}
```

#### Delete User

```
DELETE /users/{id}
```

Response (200 OK):
```json
{
  "success": true,
  "message": "user deleted successfully"
}
```

#### View Tracking Logs

```
GET /tracking/logs
```

Response (200 OK):
```json
{
  "success": true,
  "data": [
    {
      "endpoint": "/users",
      "method": "POST",
      "status_code": 201,
      "duration_ms": 12,
      "timestamp": "2026-01-01T10:00:00Z",
      "request_id": "abc123-..."
    }
  ]
}
```

---

## Example Curl Requests

### Health Check

```bash
curl -s http://localhost:8080/health | jq
```

### Create User

```bash
curl -s -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"name":"John Doe","email":"john@example.com"}' | jq
```

### Get All Users

```bash
curl -s http://localhost:8080/users | jq
```

### Get User by ID

```bash
curl -s http://localhost:8080/users/YOUR_USER_ID | jq
```

### Delete User

```bash
curl -s -X DELETE http://localhost:8080/users/YOUR_USER_ID | jq
```

### View Tracking Logs

```bash
curl -s http://localhost:8080/tracking/logs | jq
```

---

## Example Redis Stored Data

### User Data

```bash
# View a specific user
redis-cli GET "user:550e8400-e29b-41d4-a716-446655440000"
# Output: {"id":"550e8400-...","name":"John Doe","email":"john@example.com","created_at":"2026-01-01T10:00:00Z"}

# List all user IDs
redis-cli SMEMBERS users
# Output:
# 1) "550e8400-e29b-41d4-a716-446655440000"
# 2) "6ba7b810-9dad-11d1-80b4-00c04fd430c8"
```

### Tracking Data (Redis Stream)

```bash
# View last 5 tracking entries
redis-cli XREVRANGE tracking:requests + - COUNT 5
# Output:
# 1) 1) "1704067200000-0"
#    2) 1) "data"
#       2) "{\"endpoint\":\"/users\",\"method\":\"GET\",\"status_code\":200,\"duration_ms\":5,\"timestamp\":\"2026-01-01T10:00:00Z\",\"request_id\":\"abc123\"}"

# Count total tracking entries
redis-cli XLEN tracking:requests
# Output: (integer) 42

# Get stream info
redis-cli XINFO STREAM tracking:requests
```

---

## Troubleshooting

### 1. "redis connection failed: dial tcp localhost:6379: connect: connection refused"

**Cause**: Redis server is not running.

**Fix**:
```bash
# Check if Redis is running
redis-cli ping

# Start Redis (Linux)
sudo systemctl start redis-server

# Start Redis (Docker)
docker start redis

# Start Redis (macOS)
brew services start redis
```

### 2. "NOAUTH Authentication required"

**Cause**: Redis requires a password but none is configured.

**Fix**: Set `REDIS_PASSWORD` in your `.env` file:
```env
REDIS_PASSWORD=your_redis_password
```

### 3. Port 8080 is already in use

**Fix**: Change `APP_PORT` in your `.env` file:
```env
APP_PORT=3000
```

### 4. "go: module not found" errors

**Fix**:
```bash
go mod tidy
```

### 5. Tests fail with Redis connection errors

The unit tests use **mocked** repositories and services — they do **not** require a running Redis instance. If tests fail, ensure dependencies are installed:

```bash
go mod tidy
go test -v ./tests/...
```

### 6. Graceful shutdown not working

The server listens for `SIGINT` (Ctrl+C) and `SIGTERM`. On Windows, use `Ctrl+C` in the terminal. The server will wait up to 30 seconds for active connections to drain.

---

## AI Generation Prompt

The following prompt was used to generate this project:

```
You are a senior backend engineer and Golang architect.

Your task is to generate a complete production-quality Golang project that integrates Redis and implements method tracking.

The project must follow clean architecture principles, best practices, and safe coding standards.

The output must include full source code, folder structure, documentation, and a README.md.

-------------------------------------

GENERAL REQUIREMENTS

Language:
- Golang (latest stable version)

Main datastore:
- Redis

Use a stable Redis Go client.

The application must be structured as a REST API server.

-------------------------------------

PROJECT ARCHITECTURE

Follow a clean architecture pattern with clear separation of concerns.

Use the following structure:

cmd/
    server/
        main.go

internal/
    config/
    models/
    repository/
    services/
    handlers/
    middleware/
    tracker/

pkg/
    redis/

routes/

scripts/

tests/

Root files:
- go.mod
- go.sum
- Makefile
- .env.example
- README.md

-------------------------------------

CORE FEATURES

1. Redis Integration

- create reusable Redis client
- connection pooling
- configurable timeout
- environment configuration

Redis will be used for:

1) storing user data
2) storing method tracking logs

-------------------------------------

2. REST API

Create these endpoints:

POST /users
GET /users
GET /users/{id}
DELETE /users/{id}

User model:

id
name
email
created_at

-------------------------------------

3. Method Tracking System

Implement a middleware that tracks every HTTP request.

Each request must log:

endpoint
method
status_code
execution_time_ms
timestamp
request_id

Example log:

{
  "endpoint": "/users",
  "method": "GET",
  "status": 200,
  "duration_ms": 18,
  "timestamp": "2026-01-01T10:00:00Z"
}

Tracking data must be stored in Redis using either:

- Redis Stream
or
- Redis List

-------------------------------------

4. Middleware

Include middleware for:

- request tracking
- request ID generation
- logging
- panic recovery

-------------------------------------

5. Configuration

Use environment variables.

Provide .env.example containing:

APP_PORT=8080

REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0

-------------------------------------

6. Code Quality

The code must follow:

- SOLID principles
- dependency injection
- clean code naming
- proper error handling
- context timeout for Redis operations
- structured logging
- graceful shutdown

-------------------------------------

7. Security Best Practices

Implement:

- input validation
- JSON response standards
- error wrapping
- no hardcoded credentials

-------------------------------------

8. Additional Endpoint

Create health check endpoint:

GET /health

This endpoint must check Redis connectivity.

-------------------------------------

9. Makefile

Create commands:

make run
make build
make test
make lint

-------------------------------------

10. Testing

Include at least:

- unit test for service layer
- basic API handler test

-------------------------------------

OUTPUT FORMAT

Respond in this exact order:

1. Full project folder structure
2. Installation steps
3. Redis installation instructions
4. Environment configuration
5. Complete source code for each file
6. Example API requests (curl)
7. Example Redis stored data
8. How to run the server
9. README.md content

-------------------------------------

README.md REQUIREMENTS

README.md must include:

1. Project overview
2. Architecture explanation
3. Folder structure explanation
4. Redis usage explanation
5. Method tracking explanation
6. Setup instructions
7. How to run the application
8. API documentation
9. Example curl requests
10. Troubleshooting

-------------------------------------

ADDITIONAL REQUIREMENT

At the end of README.md include a section:

"AI Generation Prompt"

This section must contain the full prompt used to generate the project so the repository remains reproducible.

-------------------------------------

Ensure the generated code is clean, readable, modular, and production-ready.
```
