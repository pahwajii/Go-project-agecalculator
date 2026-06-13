# Quick Reference

## Commands

```bash
go mod download
go run ./cmd/server
go test ./...
go build ./cmd/server
docker-compose up --build
```

## Environment

```text
DATABASE_URL=postgres://user:password@localhost:5432/age_calculator?sslmode=disable
PORT=3000
```

## Routes

| Method | Path | Notes |
| --- | --- | --- |
| GET | `/health` | Health check |
| POST | `/users` | Create user |
| GET | `/users` | List users, supports `limit` and `offset` |
| GET | `/users/:id` | Get user with calculated age |
| PUT | `/users/:id` | Update user |
| DELETE | `/users/:id` | Delete user |

Compatibility routes also exist under `/api/v1/users`.

## Request Body

```json
{
  "name": "Alice",
  "dob": "1990-05-10"
}
```

## Responses

Create/update:

```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10"
}
```

Get/list:

```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10",
  "age": 36
}
```

Delete:

```text
204 No Content
```

## Database

```sql
CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    dob DATE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);
```
