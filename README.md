# api_practices_golang

A production-style REST API built with Go demonstrating layered architecture, JWT authentication, input validation, idempotency, graceful shutdown, and CORS — all wired together without any framework magic.

---

## Features

- Layered architecture — handler → service → repository
- JWT authentication with protected routes
- Password hashing with bcrypt
- Input validation on all write endpoints
- Idempotency support on `POST /register`
- CORS configured for frontend integration
- Graceful shutdown on `SIGINT`
- Environment-based configuration via `.env`

---

## Tech Stack

| Concern | Library |
|---|---|
| HTTP framework | [Echo v3](https://github.com/labstack/echo) |
| Database | MySQL (`database/sql` + `go-sql-driver/mysql`) |
| JWT | [golang-jwt/jwt v5](https://github.com/golang-jwt/jwt) |
| Password hashing | `golang.org/x/crypto/bcrypt` |
| Env loading | [godotenv](https://github.com/joho/godotenv) |
| UUID generation | [google/uuid](https://github.com/google/uuid) |

---

## Project Structure

```
.
├── cmd/
│   ├── main.go          # entry point — DB setup, middleware, graceful shutdown
│   └── routes.go        # all route registrations in one place
├── internals/
│   ├── auth/
│   │   └── auth.go      # JWT token generation
│   ├── handler/
│   │   └── handler.go   # HTTP handlers, request binding, validation
│   ├── idempotency/
│   │   └── store.go     # in-memory idempotency key store with TTL
│   ├── middleware/
│   │   └── middleware.go # JWT verification middleware
│   ├── models/
│   │   └── models.go    # shared data structs
│   ├── repository/
│   │   └── database.go  # all SQL queries
│   └── services/
│       └── services.go  # business logic layer
├── .env                 # local environment variables (gitignored)
├── go.mod
└── go.sum
```

---

## Prerequisites

- Go 1.21+
- MySQL 8.0+

---

## Setup

**1. Clone the repo**

```bash
git clone https://github.com/AbhishekBadgujar/api_practices_golang.git
cd api_practices_golang
```

**2. Install dependencies**

```bash
go mod tidy
```

**3. Create the database and table**

```sql
CREATE DATABASE userdb;
USE userdb;

CREATE TABLE user_data (
    id           VARCHAR(36)  PRIMARY KEY,
    name         VARCHAR(50)  NOT NULL,
    email        VARCHAR(100) NOT NULL UNIQUE,
    age          INT          NOT NULL,
    password_hash VARCHAR(255) NOT NULL DEFAULT '',
    created_at   DATETIME     NOT NULL
);
```

**4. Configure environment**

Create a `.env` file in the project root:

```env
MY_SQL_DSN=root:yourpassword@tcp(localhost:3306)/userdb
JWT_SECRET=your-secret-key-change-this
```

> If your password contains `@`, URL-encode it as `%40`. Example: `Abhi@2000` → `Abhi%402000`.

**5. Run the server**

```bash
go run ./cmd
```

Server starts on `http://localhost:8080`.

---

## API Reference

### Authentication

Public routes require no token. Protected routes require a `Bearer` token in the `Authorization` header obtained from `POST /login`.

```
Authorization: Bearer <token>
```

---

### POST /register

Create a new user account. Supports idempotency via the optional `Idempotency-Key` header.

**Request**

```bash
curl -X POST http://localhost:8080/register \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: 550e8400-e29b-41d4-a716-446655440000" \
  -d '{
    "name": "Abhishek Badgujar",
    "email": "abhishek@example.com",
    "age": 25,
    "password": "secret123"
  }'
```

**Response `201 Created`**

```json
{
  "name": "Abhishek Badgujar",
  "uid": "a1b2c3d4",
  "email": "abhishek@example.com",
  "age": 25
}
```

**Validation rules**
- `name` — required, 2–50 characters, letters and spaces only
- `email` — required
- `age` — required, 1–120
- `password` — required, minimum 8 characters

**Idempotency behaviour**

Sending the same `Idempotency-Key` within 24 hours returns the original `201` response without creating a duplicate record. Safe to retry on network failures.

---

### POST /login

Authenticate and receive a JWT token.

**Request**

```bash
curl -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "abhishek@example.com",
    "password": "secret123"
  }'
```

**Response `200 OK`**

```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

**Error responses**

| Status | Body | Reason |
|---|---|---|
| `400` | `"email and password are required"` | Missing field |
| `401` | `"invalid credentials"` | Wrong email or password |

> The same error message is returned whether the email doesn't exist or the password is wrong — this prevents user enumeration.

---

### GET /getAllUsers

Fetch all users. **Protected.**

**Request**

```bash
curl http://localhost:8080/getAllUsers \
  -H "Authorization: Bearer <token>"
```

**Response `200 OK`**

```json
[
  {
    "name": "Abhishek Badgujar",
    "uid": "a1b2c3d4",
    "email": "abhishek@example.com",
    "age": 25
  },
  {
    "name": "Aditya Sharma",
    "uid": "e5f6g7h8",
    "email": "aditya@example.com",
    "age": 26
  }
]
```

---

### GET /getUser/:uid

Fetch a single user by ID. **Protected.**

**Request**

```bash
curl http://localhost:8080/getUser/a1b2c3d4 \
  -H "Authorization: Bearer <token>"
```

**Response `200 OK`**

```json
{
  "name": "Abhishek Badgujar",
  "uid": "a1b2c3d4",
  "email": "abhishek@example.com",
  "age": 25
}
```

**Error responses**

| Status | Body | Reason |
|---|---|---|
| `400` | `"uid parameter is required"` | Empty `:uid` |
| `404` | error message | User not found |

---

### PUT /updateUser/:uid

Update an existing user. **Protected.**

**Request**

```bash
curl -X PUT http://localhost:8080/updateUser/a1b2c3d4 \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Abhishek B",
    "uid": "a1b2c3d4",
    "email": "new@example.com",
    "age": 26
  }'
```

**Response `200 OK`**

```json
{
  "name": "Abhishek B",
  "uid": "a1b2c3d4",
  "email": "new@example.com",
  "age": 26
}
```

---

### DELETE /deleteUser/:uid

Delete a user by ID. **Protected.**

**Request**

```bash
curl -X DELETE http://localhost:8080/deleteUser/a1b2c3d4 \
  -H "Authorization: Bearer <token>"
```

**Response `200 OK`**

```json
"User Deleted"
```

**Error responses**

| Status | Body | Reason |
|---|---|---|
| `404` | `"user with uid a1b2c3d4 not found"` | No matching record |

---

## Common Error Responses

**Missing or invalid token**

```json
{
  "message": "missing token"
}
```
```json
{
  "message": "invalid token"
}
```

Both return `401 Unauthorized`. Include `Authorization: Bearer <token>` on all protected routes.

---

## Running in Production

- Replace `JWT_SECRET` with a long random string (32+ characters).
- The idempotency store is in-memory — it resets on restart and is not shared across multiple instances. For multi-instance deployments, back it with Redis or a database table.
- Set `MY_SQL_DSN` via system environment variables instead of a `.env` file.
