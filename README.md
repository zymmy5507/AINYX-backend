# Ainyx Backend — Go User API

A production-quality RESTful API for managing users with dynamic age calculation, built with **GoFiber**, **SQLC**, **PostgreSQL**, and **Uber Zap**.

---

## Tech Stack

| Concern | Library |
|---|---|
| HTTP framework | [GoFiber v2](https://gofiber.io) |
| Database access | [SQLC](https://sqlc.dev) + [lib/pq](https://github.com/lib/pq) |
| Input validation | [go-playground/validator v10](https://github.com/go-playground/validator) |
| Logging | [Uber Zap](https://github.com/uber-go/zap) |
| Unique request IDs | [google/uuid](https://github.com/google/uuid) |
| Containerisation | Docker + Docker Compose |

---

## Project Structure

```
ainyx-backend/
├── cmd/server/main.go          # Entry point – wires dependencies and starts Fiber
├── config/config.go            # Environment-variable configuration loader
├── db/
│   ├── migrations/             # Plain SQL schema migrations
│   └── sqlc/                   # SQLC-generated (and hand-verified) DB layer
├── internal/
│   ├── handler/                # HTTP layer – parse request, call service, write response
│   ├── repository/             # Data-access interface + PostgreSQL implementation
│   ├── service/                # Business logic (age calculation, orchestration)
│   ├── routes/                 # Route registration + global middleware wiring
│   ├── middleware/             # RequestID injection, request-duration logger
│   ├── models/                 # Shared types: domain model, request/response DTOs
│   └── logger/                 # Uber Zap initialisation helper
├── Dockerfile                  # Multi-stage build → tiny scratch image
├── docker-compose.yml          # One-command local dev environment
└── .env.example                # Sample environment variables
```

---

## Running Locally (Docker — recommended)

```bash
# 1. Clone
git clone https://github.com/<your-username>/ainyx-backend.git
cd ainyx-backend

# 2. Start Postgres + API
docker-compose up --build

# API is available at http://localhost:8080
```

The migration in `db/migrations/001_create_users.sql` is applied automatically by
the Postgres container on first start via the `docker-entrypoint-initdb.d` mount.

---

## Running Locally (without Docker)

### Prerequisites
- Go 1.22+
- PostgreSQL 14+

```bash
# 1. Create the database
psql -U postgres -c "CREATE DATABASE ainyx_db;"
psql -U postgres -d ainyx_db -f db/migrations/001_create_users.sql

# 2. Set environment variables (or copy .env.example → .env and export)
export DB_HOST=localhost DB_PORT=5432 DB_USER=postgres \
       DB_PASSWORD=password DB_NAME=ainyx_db SERVER_PORT=8080

# 3. Download dependencies
go mod download

# 4. Run
go run ./cmd/server
```

---

## API Reference

### Create User
```
POST /users
Content-Type: application/json

{ "name": "Alice", "dob": "1990-05-10" }
```
**201 Created**
```json
{ "id": 1, "name": "Alice", "dob": "1990-05-10" }
```

---

### Get User by ID
```
GET /users/1
```
**200 OK**
```json
{ "id": 1, "name": "Alice", "dob": "1990-05-10", "age": 35 }
```

---

### Update User
```
PUT /users/1
Content-Type: application/json

{ "name": "Alice Updated", "dob": "1991-03-15" }
```
**200 OK**
```json
{ "id": 1, "name": "Alice Updated", "dob": "1991-03-15" }
```

---

### Delete User
```
DELETE /users/1
```
**204 No Content**

---

### List Users (paginated)
```
GET /users?page=1&page_size=10
```
**200 OK**
```json
{
  "data": [{ "id": 1, "name": "Alice", "dob": "1990-05-10", "age": 35 }],
  "total": 1,
  "page": 1,
  "page_size": 10
}
```

---

### Health Check
```
GET /health
```
**200 OK** `{ "status": "ok" }`

---

## Running Tests

```bash
go test ./...
```

The unit tests in `internal/models/user_test.go` cover the `CalculateAge` function
across multiple scenarios: birthday already passed, birthday today, birthday in the
future, and a newborn edge case.

---

## Design Decisions

**Layered architecture (handler → service → repository)**
Each layer has one job. The handler only speaks HTTP; the service holds all business
logic; the repository abstracts the database. This makes each layer independently
testable without mocking the whole stack.

**SQLC for the data-access layer**
SQLC generates type-safe Go from plain SQL, so there is no ORM magic to debug. Every
query is visible, auditable, and optimised by hand.

**Age calculated in Go, not SQL**
`CalculateAge` in `internal/models/user.go` uses `time.Now()` so the value is always
accurate to the current date. Delegating it to SQL (`AGE()` or `DATE_PART`) would
couple the calculation to the database and make it harder to unit-test.

**Uber Zap for logging**
Zap is zero-allocation structured logging. Each request gets an `X-Request-ID` header
(generated or echoed) and is logged with method, path, status, duration, and IP.

**`scratch` base image in Docker**
The multi-stage build compiles a statically-linked binary and copies only that into a
`scratch` image, resulting in a ~10 MB container with zero attack surface.
# AINYX-backend
