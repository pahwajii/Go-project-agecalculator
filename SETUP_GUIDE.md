# Setup Guide

This project is a GoFiber REST API for users with `name`, `dob`, and dynamically calculated `age`.

## Requirements

- Go 1.21 or newer
- PostgreSQL 13 or newer
- Docker and Docker Compose, optional

## Quick Start With Docker

```bash
cd D:\my_coding_work\Go-project-agecalculator
docker-compose up --build
```

The API will be available at:

```text
http://localhost:3000
```

## Local Setup

1. Install dependencies:

```bash
go mod download
```

2. Create a PostgreSQL database:

```sql
CREATE DATABASE age_calculator;
```

3. Run the migration:

```bash
psql -U user -d age_calculator -f db/migrations/001_create_users_table.sql
```

4. Create your environment file:

```bash
cp .env.example .env
```

Default values:

```text
DATABASE_URL=postgres://user:password@localhost:5432/age_calculator?sslmode=disable
PORT=3000
```

5. Run the server:

```bash
go run ./cmd/server
```

## Endpoints

Required routes:

```text
POST   /users
GET    /users
GET    /users/:id
PUT    /users/:id
DELETE /users/:id
GET    /health
```

Compatibility routes are also registered under `/api/v1/users`.

## Example Requests

Create:

```bash
curl -X POST http://localhost:3000/users \
  -H "Content-Type: application/json" \
  -d "{\"name\":\"Alice\",\"dob\":\"1990-05-10\"}"
```

Get:

```bash
curl http://localhost:3000/users/1
```

List with pagination:

```bash
curl "http://localhost:3000/users?limit=10&offset=0"
```

Update:

```bash
curl -X PUT http://localhost:3000/users/1 \
  -H "Content-Type: application/json" \
  -d "{\"name\":\"Alice Updated\",\"dob\":\"1991-03-15\"}"
```

Delete:

```bash
curl -X DELETE http://localhost:3000/users/1
```

## Response Shape

Create and update responses:

```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10"
}
```

Get and list responses include dynamically calculated age:

```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10",
  "age": 36
}
```

## SQLC

SQL queries live in `db/queries/users.sql`.

Generated code is checked in under `db/sqlc`.

Regenerate after query changes:

```bash
sqlc generate
```

## Verification

```bash
go test ./...
go build ./cmd/server
```
