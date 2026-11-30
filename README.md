
# Students API

A simple RESTful CRUD API for managing students, written in **Go** using only the standard library router (`net/http` with Go 1.22+ pattern matching) and **SQLite** for storage.

It is a small but cleanly structured project that demonstrates:

- Standard Go project layout (`cmd/`, `internal/`, `config/`)
- YAML-based configuration with environment/flag overrides
- A storage interface (easy to swap SQLite for another database)
- Request validation
- Structured logging with `log/slog`
- A request-logging middleware
- Graceful server shutdown

---

## Table of Contents

1. [Features](#features)
2. [Tech Stack](#tech-stack)
3. [Project Structure](#project-structure)
4. [Prerequisites](#prerequisites)
5. [Getting Started](#getting-started)
6. [Configuration](#configuration)
7. [Running the Server](#running-the-server)
8. [API Reference](#api-reference)
9. [Example Requests (curl)](#example-requests-curl)
10. [Validation &amp; Error Handling](#validation--error-handling)
11. [How It Works (Architecture)](#how-it-works-architecture)
12. [Logging](#logging)
13. [Graceful Shutdown](#graceful-shutdown)
14. [Database Schema](#database-schema)
15. [Known Limitations &amp; Improvement Ideas](#known-limitations--improvement-ideas)
16. [Contributing](#contributing)

---

## Features

- Create, read (single + list), update, and delete students
- JSON request/response bodies
- Input validation using `go-playground/validator`
- Pure-Go SQLite driver (`modernc.org/sqlite`) — **no CGO required**
- Config loaded from a YAML file (path via `CONFIG_PATH` env var or `-config` flag)
- Automatic creation of the database file, its folder, and the `students` table
- Consistent JSON error responses
- HTTP request logging (method, path, status, duration)
- Graceful shutdown on `SIGINT` / `SIGTERM`

---

## Tech Stack

| Purpose        | Library / Tool                                        |
| -------------- | ----------------------------------------------------- |
| Language       | Go                                                    |
| HTTP router    | `net/http` (`http.ServeMux` with method patterns) |
| Database       | SQLite via `modernc.org/sqlite`                     |
| Config loading | `github.com/ilyakaznacheev/cleanenv`                |
| Validation     | `github.com/go-playground/validator/v10`            |
| Logging        | `log/slog` (standard library)                       |

---

## Project Structure

```
students-api/
├── cmd/
│   └── students-api/
│       └── main.go                  # Application entry point
├── config/
│   └── local.yml.example            # Example configuration file
├── internal/
│   ├── config/
│   │   └── config.go                # Config struct + loader
│   ├── http/
│   │   └── handlers/
│   │       └── student/
│   │           └── student.go       # HTTP handlers (Create, Get, List, Update, Delete)
│   ├── storage/
│   │   ├── sqlite/
│   │   │   └── sqlite.go            # SQLite implementation of Storage
│   │   └── storage.go               # Storage interface + sentinel errors
│   ├── types/
│   │   └── types.go                 # Domain types (Student)
│   └── utils/
│       └── response/
│           └── response.go          # JSON response + error helpers
├── go.mod
└── go.sum
```

### What each part does

| Path                               | Responsibility                                                                                                                                  |
| ---------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------- |
| `cmd/students-api/main.go`       | Loads config, initializes storage, registers routes, wraps the router with logging middleware, starts the server and handles graceful shutdown. |
| `internal/config`                | Defines the `Config` struct and `MustLoad()` which resolves the config path and validates required fields.                                  |
| `internal/http/handlers/student` | One handler factory per endpoint plus helpers for ID parsing, body decoding/validation, and mapping storage errors to HTTP status codes.        |
| `internal/storage`               | The `Storage` interface that handlers depend on, and `ErrStudentNotFound`.                                                                  |
| `internal/storage/sqlite`        | Concrete `Storage` implementation using `database/sql` and prepared statements.                                                             |
| `internal/types`                 | The `Stuendt` struct (with validation tags).                                                                                                  |
| `internal/utils/response`        | `WriteJson`, `GeneralError`, `ValidationError` helpers and status constants.                                                              |

---

## Prerequisites

- **Go** — a recent version (see the `go` directive in `go.mod`). The project uses method-based route patterns (e.g. `"GET /api/student/{id}"`), which require **Go 1.22 or newer**.
- `curl` or any API client (Postman, Insomnia, Bruno, etc.) to test endpoints.

> No C compiler is needed — `modernc.org/sqlite` is a pure-Go SQLite implementation.

---

## Getting Started

### 1. Clone the repository

```bash
git clone https://github.com/ritam-g/students-api.git
cd students-api
```

### 2. Install dependencies

```bash
go mod download
```

### 3. Create your local config

Copy the example config and adjust it if needed:

```bash
cp config/local.yml.example config/local.yml
```

### 4. Run the server

```bash
go run ./cmd/students-api
```

You should see logs similar to:

```
level=INFO msg="storage initialized successfully" storage_path=storage/storage.db version=1.0.0
level=INFO msg="server started" address=localhost:8082
```

---

## Configuration

Configuration is stored in a YAML file. Example (`config/local.yml.example`):

```yaml
env: "dev"

storage_path: "storage/storage.db"

http_server:
  address: "localhost:8082"
```

### Config fields

| Field                   | Type   | Required | Description                                                 |
| ----------------------- | ------ | -------- | ----------------------------------------------------------- |
| `env`                 | string | yes      | Environment name (e.g. `dev`, `staging`, `prod`).     |
| `storage_path`        | string | yes      | Path to the SQLite database file. Folders are auto-created. |
| `http_server.address` | string | yes      | Host and port the server listens on.                        |

### How the config file path is resolved

The loader (`config.MustLoad`) checks, in this order:

1. **`CONFIG_PATH` environment variable**
2. **`-config` command-line flag**
3. **Default:** `config/local.yml`

```bash
# Using an environment variable
CONFIG_PATH=config/local.yml go run ./cmd/students-api

# Using a flag
go run ./cmd/students-api -config config/local.yml
```

If the file does not exist, or a required field is empty, the application exits with a descriptive error message.

---

## Running the Server

### Run directly

```bash
go run ./cmd/students-api
```

### Build a binary

```bash
go build -o bin/students-api ./cmd/students-api
./bin/students-api -config config/local.yml
```

On Windows:

```powershell
go build -o bin\students-api.exe .\cmd\students-api
.\bin\students-api.exe -config config\local.yml
```

---

## API Reference

**Base URL:** `http://localhost:8082`

| Method | Endpoint              | Description                | Success Status  |
| ------ | --------------------- | -------------------------- | --------------- |
| POST   | `/api/student`      | Create a new student       | `201 Created` |
| GET    | `/api/student/{id}` | Get a single student by ID | `200 OK`      |
| GET    | `/api/student/`     | List all students          | `200 OK`      |
| PUT    | `/api/student/{id}` | Update an existing student | `200 OK`      |
| DELETE | `/api/student/{id}` | Delete a student by ID     | `200 OK`      |

> **Note:** The list endpoint is registered as `GET /api/student/` (with a trailing slash). Requesting `/api/student` without the slash is redirected by Go's `ServeMux` to the slash version.

### Student object

```json
{
  "Id": 1,
  "Name": "Ritam",
  "Email": "ritam@example.com",
  "Age": 21
}
```

> The `Stuendt` struct currently has no `json` tags, so JSON field names are **capitalized** in responses (`Id`, `Name`, `Email`, `Age`). Go's JSON decoder matches request keys case-insensitively, so `name`, `email`, `age` also work in request bodies.

| Field     | Type   | Required (in request) | Notes                               |
| --------- | ------ | --------------------- | ----------------------------------- |
| `Id`    | int64  | no                    | Assigned by the database.           |
| `Name`  | string | **yes**         | Must not be empty.                  |
| `Email` | string | **yes**         | Must not be empty.                  |
| `Age`   | int    | **yes**         | Must be non-zero (see limitations). |

---

### `POST /api/student` — Create a student

**Request body**

```json
{
  "name": "Ritam",
  "email": "ritam@example.com",
  "age": 21
}
```

**Response — `201 Created`**

```json
{ "id": 1 }
```

---

### `GET /api/student/{id}` — Get a student

**Response — `200 OK`**

```json
{
  "Id": 1,
  "Email": "ritam@example.com",
  "Name": "Ritam",
  "Age": 21
}
```

**Response — `404 Not Found`**

```json
{
  "status": "error",
  "error": "student with id 99: student not found"
}
```

**Response — `400 Bad Request`** (non-numeric ID)

```json
{
  "status": "error",
  "error": "invalid id"
}
```

---

### `GET /api/student/` — List students

**Response — `200 OK`**

```json
[
  { "Id": 1, "Email": "ritam@example.com", "Name": "Ritam", "Age": 21 },
  { "Id": 2, "Email": "asha@example.com",  "Name": "Asha",  "Age": 22 }
]
```

If there are no students, the response body is `null` (see limitations).

---

### `PUT /api/student/{id}` — Update a student

The full student payload is required (this is a full replace of `name`, `email`, `age`).

**Request body**

```json
{
  "name": "Ritam G",
  "email": "ritam.g@example.com",
  "age": 22
}
```

**Response — `200 OK`**

```json
{
  "Id": 1,
  "Email": "ritam.g@example.com",
  "Name": "Ritam G",
  "Age": 22
}
```

**Response — `404 Not Found`** if the student does not exist.

---

### `DELETE /api/student/{id}` — Delete a student

**Response — `200 OK`**

```json
{
  "id": 1,
  "status": "ok"
}
```

**Response — `404 Not Found`** if the student does not exist.

---

## Example Requests (curl)

```bash
# Create a student
curl -X POST http://localhost:8082/api/student \
  -H "Content-Type: application/json" \
  -d '{"name":"Ritam","email":"ritam@example.com","age":21}'

# Get student with id 1
curl http://localhost:8082/api/student/1

# List all students
curl http://localhost:8082/api/student/

# Update student with id 1
curl -X PUT http://localhost:8082/api/student/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"Ritam G","email":"ritam.g@example.com","age":22}'

# Delete student with id 1
curl -X DELETE http://localhost:8082/api/student/1
```

---

## Validation & Error Handling

### Request validation

Validation tags live on the `Stuendt` struct in `internal/types/types.go`:

```go
type Stuendt struct {
    Id    int64
    Email string `validate:"required"`
    Name  string `validate:"required"`
    Age   int    `validate:"required"`
}
```

### Error response format

All errors use the same shape:

```json
{
  "status": "error",
  "error": "human readable message"
}
```

### Status codes used

| Status                        | When it happens                                              |
| ----------------------------- | ------------------------------------------------------------ |
| `200 OK`                    | Successful GET / PUT / DELETE                                |
| `201 Created`               | Student created                                              |
| `400 Bad Request`           | Invalid ID, empty body, malformed JSON, or failed validation |
| `404 Not Found`             | Student with the given ID does not exist                     |
| `500 Internal Server Error` | Unexpected database / server error                           |

### Example: validation error

Request:

```bash
curl -X POST http://localhost:8082/api/student \
  -H "Content-Type: application/json" \
  -d '{"name":"Ritam"}'
```

Response (`400`):

```json
{
  "status": "error",
  "error": "field Email is required field , field Age is required field "
}
```

### Example: empty body

```json
{
  "status": "error",
  "error": "empty body"
}
```

---

## How It Works (Architecture)

```
        ┌──────────┐     ┌────────────────────┐     ┌──────────────┐     ┌──────────┐
Client ─▶ ServeMux  ├────▶ loggingMiddleware  ├────▶ Handler       ├────▶ Storage   │
        │ (routes) │     │ (slog request log) │     │ (student pkg)│     │ interface│
        └──────────┘     └────────────────────┘     └──────────────┘     └────┬─────┘
                                                                              │
                                                                       ┌──────▼──────┐
                                                                       │ SQLite impl │
                                                                       └─────────────┘
```

1. **`main.go`** loads the config, creates the SQLite storage, and registers routes on an `http.ServeMux`.
2. The mux is wrapped by **`loggingMiddleware`**, which captures the response status code using a custom `statusResponseWriter` and logs each request.
3. **Handlers** (`student` package) receive a `storage.Storage` interface — they never depend on SQLite directly. This makes testing with a mock and switching databases straightforward.
4. Handlers use small helpers:
   - `parseStudentID` — reads and parses `{id}` from the URL path
   - `decodeAndValidateStudent` — decodes JSON and runs validation
   - `writeStorageError` — maps `storage.ErrStudentNotFound` to `404`, anything else to `500`
5. The **SQLite implementation** uses prepared statements and wraps "no rows" / "0 rows affected" into `ErrStudentNotFound`.

### The `Storage` interface

```go
type Storage interface {
    CreateStudent(name string, email string, age int) (int64, error)
    GetStudentById(id int64) (types.Stuendt, error)
    GetStudents() ([]types.Stuendt, error)
    UpdateStudent(id int64, name string, email string, age int) (types.Stuendt, error)
    DeleteStudent(id int64) (int64, error)
}
```

To add another backend (PostgreSQL, MySQL, in-memory, etc.), implement this interface and pass it to the handlers in `main.go`.

---

## Logging

The app uses Go's structured logger (`log/slog`) with a text handler writing to stdout.

Every HTTP request is logged by the middleware:

```
level=INFO msg="http request" method=POST path=/api/student status=201 duration=1.2ms
```

Handlers also log key events (creating, fetching, updating, deleting) and errors with contextual attributes such as `id` and `error`.

---

## Graceful Shutdown

The server runs in a goroutine while `main` waits for an OS signal (`SIGINT` or `SIGTERM`, e.g. `Ctrl+C`). On receiving one, it calls `server.Shutdown` with a **5-second timeout**, allowing in-flight requests to finish before exiting:

```
level=INFO msg="shutting down the server"
level=INFO msg="server shut down gracefully"
```

---

## Database Schema

Created automatically on startup if it doesn't exist:

```sql
CREATE TABLE IF NOT EXISTS students (
    id    INTEGER PRIMARY KEY AUTOINCREMENT,
    name  TEXT,
    age   INTEGER,
    email TEXT
);
```

The database file lives at the path set by `storage_path` (default: `storage/storage.db`). You can inspect it with the `sqlite3` CLI or tools like DB Browser for SQLite:

```bash
sqlite3 storage/storage.db "SELECT * FROM students;"
```

---

## Known Limitations & Improvement Ideas

These are honest notes on the current state of the project and ideas for next steps:

- **Typo in type name:** `Stuendt` should be `Student` (rename across the codebase).
- **No JSON tags:** add `json:"id"`, `json:"name"`, `json:"email"`, `json:"age"` to get consistent lowercase JSON keys in responses.
- **`Age` validation:** `validate:"required"` rejects `0`. Use something like `validate:"required,gt=0,lte=150"` for a more meaningful rule.
- **Email validation:** add `email` to the tag, e.g. `validate:"required,email"`.
- **Unique emails:** add a `UNIQUE` constraint on `email` and map the conflict to `409 Conflict`.
- **Empty list returns `null`:** initialize the slice (`students := []types.Stuendt{}`) so it returns `[]`.
- **Missing `rows.Err()` check** after iterating in `GetStudents`.
- **Validator reuse:** create one `validator.New()` instance and reuse it instead of creating it per request.
- **No pagination / filtering** on the list endpoint.
- **No tests yet:** add unit tests for handlers (using a mock `Storage`) and integration tests for the SQLite layer.
- **No authentication or rate limiting.**
- **No `.gitignore` for DB / config:** add `storage/` and `config/local.yml` to `.gitignore`.
- **Dockerfile / Makefile / CI:** useful additions for deployment and developer experience.
- **Move `flag.Parse()`** out of the config loader and into `main` for cleaner separation.

---

## Contributing

1. Fork the repository
2. Create a feature branch: `git checkout -b feature/my-feature`
3. Commit your changes: `git commit -m "Add my feature"`
4. Push to the branch: `git push origin feature/my-feature`
5. Open a Pull Request

---

## Author

**Ritam** — [github.com/ritam-g](https://github.com/ritam-g)

## License

Add a license of your choice (e.g. MIT) in a `LICENSE` file.
