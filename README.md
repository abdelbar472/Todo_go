# Go Todo API (3-Tier Architecture)

A simple REST API for users and todos, built with the Go standard library and SQLite. It demonstrates a clean 3-tier architecture (Handler → Service → Repository), JWT authentication, and request logging.

> Built as a hands-on project to practice a Go backend with clean architecture and authentication.

## Features

- **3-Tier Architecture** — HTTP handlers, business-logic services, and data repositories are fully separated and wired via dependency injection.
- **JWT Authentication** — `POST /signup` and `POST /login` issue a signed token (HS256, 24h expiry); todo endpoints are protected by a bearer-token middleware.
- **Password hashing** — passwords are stored hashed (SHA-256 + email salt), never in plain text.
- **SQLite storage** — pure-Go driver (`modernc.org/sqlite`), no external database or CGO needed.
- **Request logging** — every request is logged as `METHOD /path`, and login failures log the real cause.
- **Postman collection** — `todo_go_collection.json` included for quick testing.

## Tech Stack

| Layer | Technology |
| --- | --- |
| Language | Go 1.26 |
| HTTP | `net/http` (standard library, `http.ServeMux`) |
| Database | SQLite via `modernc.org/sqlite` |
| Auth | `github.com/golang-jwt/jwt/v5` |
| JSON | `encoding/json` (standard library) |

## Project Structure

```
todo_go/
├── main.go              # Entry point: wiring, request-logging middleware
├── auth/
│   └── auth.go          # JWT generate/parse + bearer-token middleware
├── user/
│   ├── model.go         # User structs & DTOs
│   ├── repository.go    # SQLite data access
│   ├── service.go       # Business logic (validation, hashing, login)
│   ├── handler.go       # HTTP handlers
│   └── routes.go        # Route registration
├── todo/
│   ├── model.go
│   ├── repository.go
│   ├── service.go
│   ├── handler.go
│   └── routes.go
└── todo_go_collection.json  # Postman collection
```

```
HTTP Request → Handler (user/todo) → Service (business logic) → Repository (SQL)
```

## Getting Started

### Prerequisites

- Go 1.26+
- (optional) Postman for API testing

### Run

```sh
go mod tidy
go run .
```

The server starts at http://localhost:8080 and logs every request:

```
2026/08/29 12:07:50 POST /login
2026/08/29 12:07:50 [login] failed, password mismatch for user "lt@t.com" (ID=6)
```

## API Reference

### Auth

#### Signup

Creates a user and returns the user plus a JWT token.

```http
POST /signup
Content-Type: application/json

{
  "name": "Khaled Abdelbar",
  "email": "khaled@example.com",
  "password": "secret123"
}
```

**Response — 201 Created**

```json
{
  "user": {
    "id": 1,
    "name": "Khaled Abdelbar",
    "email": "khaled@example.com"
  },
  "token": "<jwt-token>"
}
```

#### Login

Returns a JWT token for valid credentials.

```http
POST /login
Content-Type: application/json

{
  "email": "khaled@example.com",
  "password": "secret123"
}
```

**Response — 200 OK**

```json
{
  "token": "<jwt-token>"
}
```

Use the token in the `Authorization` header for protected routes:

```
Authorization: Bearer <jwt-token>
```

### Users

| Method | Endpoint | Description | Auth |
| --- | --- | --- | --- |
| `GET` | `/users` | List all users | No |
| `GET` | `/users/:id` | Get a user by ID | No |
| `POST` | `/users` | Create a user (no token returned) | No |
| `DELETE` | `/users/:id` | Delete a user | No |

### Todos

| Method | Endpoint | Description | Auth |
| --- | --- | --- | --- |
| `GET` | `/todos` | List all todos | Yes |
| `GET` | `/todos?user_id=1` | List todos for a user | Yes |
| `POST` | `/todos` | Create a todo | Yes |
| `PATCH` | `/todos/:id` | Toggle todo completion | Yes |
| `DELETE` | `/todos/:id` | Delete a todo | Yes |

Create a todo:

```http
POST /todos
Authorization: Bearer <jwt-token>
Content-Type: application/json

{
  "user_id": 1,
  "title": "Finish Go backend architecture"
}
```

## Configuration

- **JWT secret** — hardcoded as `change-me-in-production` in `main.go`. Replace it for real deployments.
- **Database** — auto-created at `./app.db` on first run; schema is initialized automatically.

## Roadmap / Possible improvements

- Use `golang.org/x/crypto/bcrypt` for stronger password hashing.
- Move the JWT secret and DB path to environment variables / config file.
- Scope todos to the authenticated user from the JWT instead of the request body.
- Add database migrations instead of schema auto-init.