# Workout Tracker API

A RESTful backend API for tracking workouts and exercises, built with Go. Features user authentication via bearer tokens, CRUD operations for workouts with exercise entries, and PostgreSQL persistence with automatic migrations.

---

## Table of Contents

- [Tech Stack](#tech-stack)
- [Architecture](#architecture)
- [Getting Started](#getting-started)
  - [Prerequisites](#prerequisites)
  - [Installation](#installation)
  - [Database Setup](#database-setup)
  - [Running the Server](#running-the-server)
- [API Reference](#api-reference)
  - [Health Check](#health-check)
  - [Users](#users)
  - [Authentication](#authentication)
  - [Workouts](#workouts)
- [Database Schema](#database-schema)
- [Project Structure](#project-structure)
- [Testing](#testing)
- [Configuration](#configuration)
- [License](#license)

---

## Tech Stack

| Layer          | Technology                                                            |
| -------------- | --------------------------------------------------------------------- |
| Language       | [Go 1.25+](https://go.dev/)                                          |
| Router         | [chi v5](https://github.com/go-chi/chi)                              |
| Database       | [PostgreSQL 12](https://www.postgresql.org/)                          |
| Driver         | [pgx v4](https://github.com/jackc/pgx)                               |
| Migrations     | [Goose](https://github.com/pressly/goose)                            |
| Authentication | Bearer token (SHA-256 hashed, base32-encoded)                        |
| Password Hash  | [bcrypt](https://pkg.go.dev/golang.org/x/crypto/bcrypt)              |
| Containers     | [Docker Compose](https://docs.docker.com/compose/)                   |
| Testing        | [testify](https://github.com/stretchr/testify) (assert & require)   |

---

## Architecture

The project follows a clean, layered architecture:

```
main.go (entry point)
  └── internal/app          → Application bootstrap & dependency wiring
       ├── internal/routes   → Route definitions (chi router)
       ├── internal/api      → HTTP handlers (request/response layer)
       ├── internal/middleware → Authentication & authorization middleware
       ├── internal/store    → Data access layer (PostgreSQL stores)
       ├── internal/tokens   → Token generation utilities
       └── internal/utils    → Shared helpers (JSON writer, ID parser)
```

**Key design decisions:**

- **Interface-driven stores** — `WorkoutStore`, `UserStore`, and `TokenStore` interfaces decouple business logic from the database implementation.
- **Embedded migrations** — SQL migration files are embedded into the binary using `embed.FS` and applied automatically on startup via Goose.
- **Middleware chain** — `Authenticate` extracts the user from the bearer token; `RequireUser` rejects anonymous access.
- **Transactional writes** — Workout creation and updates use database transactions to ensure atomicity across the `workouts` and `workout_entries` tables.

---

## Getting Started

### Prerequisites

- **Go** >= 1.25
- **Docker** & **Docker Compose** (for PostgreSQL)
- **Git**

### Installation

```bash
git clone https://github.com/Rituraj-13/workout-tracker.git
cd workout-tracker
go mod download
```

### Database Setup

Start PostgreSQL (and the test database) using Docker Compose:

```bash
docker compose up -d
```

This spins up two containers:

| Container              | Port  | Purpose         |
| ---------------------- | ----- | --------------- |
| `workoutTracker`       | 5432  | Development DB  |
| `test_workoutTracker`  | 5433  | Test DB         |

Both use the default credentials:

| Parameter | Value      |
| --------- | ---------- |
| Host      | localhost  |
| User      | postgres   |
| Password  | postgres   |
| Database  | postgres   |

> Database migrations are applied automatically when the server starts — no manual migration step required.

### Running the Server

```bash
go run main.go
```

The server starts on **port 8080** by default. Override with the `-port` flag:

```bash
go run main.go -port 3000
```

---

## API Reference

All responses are JSON. Protected endpoints require a valid `Authorization: Bearer <token>` header.

### Health Check

| Method | Endpoint  | Auth | Description          |
| ------ | --------- | ---- | -------------------- |
| GET    | `/health` | No   | Server health status |

**Response:**

```
Status is available !
```

---

### Users

#### Register a new user

```
POST /users/register
```

**Request Body:**

```json
{
  "username": "john_doe",
  "email": "john@example.com",
  "password": "securepass123",
  "bio": "Fitness enthusiast"
}
```

**Validation Rules:**

| Field      | Rule                                           |
| ---------- | ---------------------------------------------- |
| `username` | Required, max 50 characters                    |
| `email`    | Required, must be a valid email format          |
| `password` | Required, minimum 6 characters                 |
| `bio`      | Optional                                       |

**Success Response:** `201 Created`

```json
{
  "user": {
    "id": 1,
    "username": "john_doe",
    "email": "john@example.com",
    "bio": "Fitness enthusiast",
    "created_at": "2026-02-21T10:00:00Z",
    "updated_at": "2026-02-21T10:00:00Z"
  }
}
```

---

### Authentication

#### Create an authentication token

```
POST /users/authentication
```

**Request Body:**

```json
{
  "username": "john_doe",
  "password": "securepass123"
}
```

**Success Response:** `201 Created`

```json
{
  "token": "GBJC4VDEEKQ7B5XCOAJKTJ74OMIW3DR7TTCXUNG7B7Z5NXW6VSYA"
}
```

> Tokens expire after **24 hours**. Include the token in subsequent requests as:
>
> ```
> Authorization: Bearer <token>
> ```

---

### Workouts

All workout endpoints require authentication.

#### Get a workout by ID

```
GET /workouts/{id}
```

**Success Response:** `200 OK`

```json
{
  "workout": {
    "id": 1,
    "title": "Morning Cardio",
    "description": "30 minutes of running and cycling",
    "duration_minutes": 30,
    "calories_burned": 300,
    "entries": [
      {
        "id": 1,
        "exercise_name": "Running",
        "sets": 1,
        "reps": 10,
        "duration_seconds": null,
        "weight": 0,
        "notes": "Felt great!",
        "order_index": 1
      }
    ]
  }
}
```

#### Create a workout

```
POST /workouts
```

**Request Body:**

```json
{
  "title": "Evening Cardio",
  "description": "A light 30-minute jog.",
  "duration_minutes": 30,
  "calories_burned": 300,
  "entries": [
    {
      "exercise_name": "Jogging",
      "sets": 1,
      "reps": null,
      "duration_seconds": 1800,
      "weight": 0,
      "notes": "Maintain a steady pace",
      "order_index": 1
    }
  ]
}
```

> **Constraint:** Each workout entry must have either `reps` **or** `duration_seconds`, but not both.

**Success Response:** `201 Created`

#### Update a workout

```
PUT /workouts/{id}
```

Supports **partial updates** — only include the fields you want to change.

**Request Body:**

```json
{
  "title": "Updated Cardio",
  "description": "A relaxed 45-minute walk after dinner.",
  "duration_minutes": 45,
  "calories_burned": 250,
  "entries": [
    {
      "exercise_name": "Walking",
      "sets": 1,
      "duration_seconds": 2700,
      "weight": 0,
      "notes": "Keep a steady pace",
      "order_index": 1
    }
  ]
}
```

**Success Response:** `200 OK`

> Only the workout owner can update their workout. Attempting to update another user's workout returns `403 Forbidden`.

#### Delete a workout

```
DELETE /workouts/{id}
```

**Success Response:** `200 OK`

> Only the workout owner can delete their workout.

---

### Error Responses

All errors follow a consistent format:

```json
{
  "error": "Error message describing what went wrong"
}
```

| Status Code | Meaning                                          |
| ----------- | ------------------------------------------------ |
| 400         | Bad request (invalid input, malformed JSON)       |
| 401         | Unauthorized (missing or invalid token)           |
| 403         | Forbidden (not the resource owner)                |
| 404         | Resource not found                                |
| 500         | Internal server error                             |

---

## Database Schema

```
┌──────────────┐       ┌──────────────────┐       ┌───────────────────┐
│    users     │       │     workouts     │       │  workout_entries  │
├──────────────┤       ├──────────────────┤       ├───────────────────┤
│ id (PK)      │◄──┐   │ id (PK)          │◄──┐   │ id (PK)           │
│ username     │   └───│ user_id (FK)     │   └───│ workout_id (FK)   │
│ email        │       │ title            │       │ exercise_name     │
│ password_hash│       │ description      │       │ sets              │
│ bio          │       │ duration_minutes │       │ reps              │
│ created_at   │       │ calories_burned  │       │ duration_seconds  │
│ updated_at   │       │ created_at       │       │ weight            │
└──────────────┘       │ updated_at       │       │ notes             │
                       └──────────────────┘       │ order_index       │
                                                  │ created_at        │
┌──────────────┐                                  └───────────────────┘
│    tokens    │
├──────────────┤
│ hash (PK)    │
│ user_id (FK) │──► users.id
│ expires_at   │
│ scope        │
└──────────────┘
```

**Constraints:**

- Deleting a user cascades to their workouts and tokens.
- Deleting a workout cascades to its entries.
- A workout entry must have either `reps` or `duration_seconds`, but **not both** (enforced via `CHECK` constraint).

---

## Project Structure

```
.
├── main.go                         # Application entry point
├── go.mod                          # Go module definition
├── docker-compose.yml              # PostgreSQL dev & test containers
├── migrations/
│   ├── fs.go                       # Embedded filesystem for migrations
│   ├── 00001_users.sql             # Users table
│   ├── 00002_workouts.sql          # Workouts table
│   ├── 00003_workout_entries.sql   # Workout entries table
│   ├── 00004_tokens.sql            # Tokens table
│   └── 00005_user_id_alter.sql     # Add user_id FK to workouts
└── internal/
    ├── api/
    │   ├── user_handler.go         # User registration handler
    │   ├── token_handler.go        # Authentication token handler
    │   └── worout_handler.go       # Workout CRUD handlers
    ├── app/
    │   └── app.go                  # Application struct & bootstrap
    ├── middleware/
    │   └── middleware.go           # Auth middleware (Authenticate, RequireUser)
    ├── routes/
    │   └── route.go               # Route definitions
    ├── store/
    │   ├── database.go            # DB connection & migration runner
    │   ├── user_store.go          # User data access layer
    │   ├── workout_store.go       # Workout data access layer
    │   ├── workout_store_test.go  # Workout store integration tests
    │   └── tokens.go              # Token data access layer
    ├── tokens/
    │   └── tokens.go              # Token generation (SHA-256 + base32)
    └── utils/
        └── utils.go               # JSON writer, ID parameter parser
```

---

## Testing

The project includes integration tests that run against a separate test database on port **5433**.

### Run tests

Ensure the test database container is running:

```bash
docker compose up -d test_db
```

Run the tests:

```bash
go test ./internal/store/ -v
```

Tests use **table-driven test patterns** and the `testify` library for assertions. The test database is automatically truncated before each test run.

---

## Configuration

| Setting              | Default                  | How to Change             |
| -------------------- | ------------------------ | ------------------------- |
| Server port          | `8080`                   | `-port` CLI flag          |
| DB host              | `localhost`              | Modify `store/database.go`|
| DB port              | `5432`                   | Modify `store/database.go`|
| DB user              | `postgres`               | Modify `store/database.go`|
| DB password          | `postgres`               | Modify `store/database.go`|
| DB name              | `postgres`               | Modify `store/database.go`|
| Token TTL            | `24h`                    | Modify `token_handler.go` |
| Read timeout         | `10s`                    | Modify `main.go`          |
| Write timeout        | `30s`                    | Modify `main.go`          |
| Idle timeout         | `1m`                     | Modify `main.go`          |

---
