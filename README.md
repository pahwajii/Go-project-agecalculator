# Age Calculator API

A RESTful Go API for managing users with a name and date of birth. The API stores `dob` in PostgreSQL and calculates `age` dynamically when user details are fetched.

## Tech Stack

- Go 1.21
- GoFiber
- PostgreSQL
- SQLC-generated database access layer
- Uber Zap logging
- go-playground/validator

## Project Structure

```text
cmd/server/main.go
config/
db/
  migrations/
  queries/
  sqlc/
internal/
  db/
  handler/
  logger/
  middleware/
  models/
  repository/
  routes/
  service/
```

## Setup

1. Install dependencies:

```bash
go mod download
```

2. Start PostgreSQL. Docker Compose is the quickest option:

```bash
docker-compose up postgres
```

3. Configure the app:

```bash
cp .env.example .env
```

Default database URL:

```text
postgres://user:password@localhost:5432/age_calculator?sslmode=disable
```

4. Run the API:

```bash
go run ./cmd/server
```

The server listens on `http://localhost:3000`.

## Docker

Run the database and API together:

```bash
docker-compose up --build
```

## API

Base URL:

```text
http://localhost:3000
```

Compatibility routes are also available under `/api/v1`.

### Create User

`POST /users`

Request:

```json
{
  "name": "Alice",
  "dob": "1990-05-10"
}
```

Response `201 Created`:

```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10"
}
```

### Get User By ID

`GET /users/:id`

Response `200 OK`:

```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10",
  "age": 36
}
```

### List Users

`GET /users`

Optional pagination:

```text
GET /users?limit=10&offset=0
```

Response `200 OK`:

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

### Update User

`PUT /users/:id`

Request:

```json
{
  "name": "Alice Updated",
  "dob": "1991-03-15"
}
```

Response `200 OK`:

```json
{
  "id": 1,
  "name": "Alice Updated",
  "dob": "1991-03-15"
}
```

### Delete User

`DELETE /users/:id`

Response:

```text
204 No Content
```

## Validation And Errors

Requests require:

- `name`: required, 1 to 255 characters
- `dob`: required, `YYYY-MM-DD`

Error response format:

```json
{
  "code": "VALIDATION_ERROR",
  "message": "Validation failed: ..."
}
```

## SQLC

The SQL source lives in `db/queries/users.sql`, and generated Go code is checked in under `db/sqlc`.

If `sqlc` is installed, regenerate with:

```bash
sqlc generate
```

## Verification

```bash
go test ./...
go build ./cmd/server
```
