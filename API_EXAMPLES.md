# API Examples

Base URL:

```text
http://localhost:3000
```

The examples below use the required root `/users` routes. `/api/v1/users` is also supported as a compatibility alias.

## Create User

```bash
curl -X POST http://localhost:3000/users \
  -H "Content-Type: application/json" \
  -d "{\"name\":\"Alice\",\"dob\":\"1990-05-10\"}"
```

Response:

```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10"
}
```

## Get User

```bash
curl http://localhost:3000/users/1
```

Response:

```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10",
  "age": 36
}
```

## List Users

```bash
curl http://localhost:3000/users
```

With pagination:

```bash
curl "http://localhost:3000/users?limit=10&offset=0"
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

## Update User

```bash
curl -X PUT http://localhost:3000/users/1 \
  -H "Content-Type: application/json" \
  -d "{\"name\":\"Alice Updated\",\"dob\":\"1991-03-15\"}"
```

Response:

```json
{
  "id": 1,
  "name": "Alice Updated",
  "dob": "1991-03-15"
}
```

## Delete User

```bash
curl -X DELETE http://localhost:3000/users/1
```

Response:

```text
204 No Content
```

## Error Examples

Invalid request:

```json
{
  "code": "VALIDATION_ERROR",
  "message": "Validation failed: ..."
}
```

Missing user:

```json
{
  "code": "NOT_FOUND",
  "message": "User not found"
}
```
