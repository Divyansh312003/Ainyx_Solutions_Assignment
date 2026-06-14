# User Age API

REST API in Go for managing users with `name` and `dob`. The API stores DOB in PostgreSQL and calculates `age` dynamically with Go's `time` package whenever users are fetched.

## Tech Stack

- GoFiber for HTTP routing
- PostgreSQL for storage
- SQLC for typed database access
- Uber Zap for logging
- go-playground/validator for request validation
- Docker Compose for local API plus database startup

## Project Layout

```text
cmd/server/main.go          Application entrypoint
config/                     Environment configuration
db/migrations/              SQL migrations
db/queries/                 SQLC query definitions
db/sqlc/                    Generated SQLC data access code
internal/handler/           HTTP handlers
internal/repository/        Database repository layer
internal/service/           Business logic and age calculation
internal/routes/            Route registration
internal/middleware/        Request ID and request logging middleware
internal/models/            Request and response DTOs
internal/logger/            Zap logger setup
```

## Requirements

- Go 1.23 or newer
- PostgreSQL 14 or newer
- Optional: `sqlc` if you want to regenerate `db/sqlc`
- Optional: Docker and Docker Compose

## Environment

Create a local env file:

```bash
cp .env.example .env
```

Default values:

```env
APP_ENV=development
SERVER_PORT=8080
DATABASE_URL=postgres://postgres:postgres@localhost:5432/user_age?sslmode=disable
SHUTDOWN_TIMEOUT=10s
```

## Run With Docker

This starts PostgreSQL, applies the create-table SQL on first database initialization, builds the API, and exposes it on port `8080`.

```bash
docker compose up --build
```

Stop services:

```bash
docker compose down
```

Reset the database volume:

```bash
docker compose down -v
```

## Run Locally

Install Go dependencies:

```bash
go mod tidy
```

Create the database:

```bash
createdb user_age
```

Apply the migration

```bash
psql "$DATABASE_URL" -f db/migrations/001_create_users.up.sql
```

Start the API:

```bash
go run ./cmd/server
```

## SQLC

The generated code is committed under `db/sqlc`. Regenerate it after editing `db/queries/users.sql` or migrations:

```bash
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
sqlc generate
```

## API Endpoints

### Create User

```bash
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice","dob":"1990-05-10"}'
```

Response:

```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10"
}
```

### Get User

```bash
curl http://localhost:8080/users/1
```

Response includes calculated age:

```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10",
  "age": 36
}
```

### List Users

```bash
curl "http://localhost:8080/users?page=1&limit=50"
```

Response:

```json
[
  {
    "id": 1,
    "name": "Alice",
    "dob": "1990-05-10",
    "age": 36
  }
]
```

`page` defaults to `1`. `limit` defaults to `50` and cannot exceed `100`.

### Update User

```bash
curl -X PUT http://localhost:8080/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice Updated","dob":"1991-03-15"}'
```

### Delete User

```bash
curl -X DELETE http://localhost:8080/users/1 -i
```

Returns `204 No Content` when deleted.

### Health Check

```bash
curl http://localhost:8080/health
```

## Validation And Errors

- `name` is required and must be 2-120 characters.
- `dob` is required, must use `YYYY-MM-DD`, and cannot be in the future.
- Error responses include the `requestId` for easier log tracing.
- Responses include the `X-Request-ID` header. Supplying an incoming `X-Request-ID` reuses it.

## Tests

Run the unit tests:

```bash
go test ./...
```

The included test covers the age calculation logic, including birthdays and leap-day behavior.

## Workflow

1. Request reaches Fiber routes in `internal/routes`.
2. Handler validates JSON input with `validator`.
3. Service applies business logic and formats responses.
4. Repository calls SQLC-generated queries.
5. PostgreSQL stores only `id`, `name`, and `dob`.
6. Age is calculated dynamically when returning user details or user lists.
