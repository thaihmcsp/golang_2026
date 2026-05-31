# Golang Capstone: User, Team & Asset Management

A runnable learning capstone backend that satisfies Stage 1, Stage 2, and Stage 3 requirements using one Go API service, one Go worker service, PostgreSQL, Redis, RabbitMQ, Docker Compose, GORM, Gin, JWT, bcrypt, slog, and Goose migrations.

## What is included

- User registration, login, logout, and user listing
- JWT authentication and role-based authorization
- Manager/member role model
- Team creation and manager/member management
- Folder CRUD and note CRUD
- Folder and note sharing with `read` / `write` permissions
- Folder share inheritance to notes
- Manager read-only oversight over team member assets
- CSV bulk user import using goroutines, channels, and a worker pool
- RabbitMQ event publishing from API service
- Worker service consuming events and writing audit logs
- Redis caching for teams, asset metadata, and access-control lookups
- PostgreSQL migrations with Goose
- Dockerfiles and Docker Compose
- Technical decision document and 3-minute presentation outline

## Run locally

```bash
docker compose up --build
```

The API will be available at:

```bash
http://localhost:8080
```

RabbitMQ management UI:

```bash
http://localhost:15672
# user: guest
# password: guest
```

PostgreSQL:

```bash
localhost:5432
# user: capstone
# password: capstone
# database: capstone
```

## Local development without Docker

```bash
cp .env.example .env
go mod download
go run ./cmd/migrate up
go run ./cmd/api
# in another terminal
go run ./cmd/worker
```

## Demo flow

### 1. Register a manager

```bash
curl -s -X POST http://localhost:8080/api/v1/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"username":"manager1","email":"manager1@example.com","password":"password123","role":"manager"}' | jq
```

### 2. Login

```bash
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"manager1@example.com","password":"password123"}' | jq -r .token)
```

### 3. Register a member

```bash
curl -s -X POST http://localhost:8080/api/v1/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"username":"member1","email":"member1@example.com","password":"password123","role":"member"}' | jq
```

### 4. Create a team

```bash
curl -s -X POST http://localhost:8080/api/v1/teams \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"name":"Platform Team"}' | jq
```

### 5. Create a folder

```bash
curl -s -X POST http://localhost:8080/api/v1/folders \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"name":"Architecture Notes"}' | jq
```

### 6. Create a note

```bash
curl -s -X POST http://localhost:8080/api/v1/notes \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"folder_id":1,"title":"First note","content":"This note belongs to folder 1."}' | jq
```

### 7. Bulk import users

Create a file named `users.csv`:

```csv
username,email,password,role
alice,alice@example.com,password123,member
bob,bob@example.com,password123,manager
```

Then upload it:

```bash
curl -s -X POST http://localhost:8080/api/v1/import-users \
  -H "Authorization: Bearer $TOKEN" \
  -F file=@users.csv | jq
```

### 8. View audit logs

```bash
curl -s -H "Authorization: Bearer $TOKEN" http://localhost:8080/api/v1/audit-logs | jq
```

## API overview

Public routes:

- `POST /api/v1/auth/register`
- `POST /api/v1/auth/login`
- `POST /api/v1/auth/logout`
- `GET /health`

Protected routes:

- `GET /api/v1/users`
- `POST /api/v1/import-users`
- `POST /api/v1/teams`
- `GET /api/v1/teams`
- `POST /api/v1/teams/:id/members`
- `DELETE /api/v1/teams/:id/members/:userId`
- `POST /api/v1/teams/:id/managers`
- `DELETE /api/v1/teams/:id/managers/:userId`
- `POST /api/v1/folders`
- `GET /api/v1/folders`
- `GET /api/v1/folders/:id`
- `PUT /api/v1/folders/:id`
- `DELETE /api/v1/folders/:id`
- `POST /api/v1/notes`
- `GET /api/v1/notes/:id`
- `PUT /api/v1/notes/:id`
- `DELETE /api/v1/notes/:id`
- `POST /api/v1/shares`
- `DELETE /api/v1/shares/:id`
- `GET /api/v1/audit-logs`

## Design notes

This capstone intentionally keeps the deployment shape simple: one API process and one worker process. The code is still separated internally by handlers, services, repositories, middleware, models, configuration, and infrastructure clients. That gives a beginner-friendly codebase while still demonstrating production-style boundaries.

See:

- `docs/technical_decisions.md`
- `docs/presentation_outline.md`
