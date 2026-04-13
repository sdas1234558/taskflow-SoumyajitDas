# TaskFlow

TaskFlow is a fullstack task management application built for the take-home scope.
It includes JWT auth, project and task management, PostgreSQL migrations, and a responsive React frontend.

## 1. Overview

### Stack
- Backend: Go 1.25, chi router, pgx, golang-migrate (migration runner), JWT, bcrypt
- Frontend: React + TypeScript + React Router + Vite + shadcn/ui + Tailwind CSS
- Database: PostgreSQL 17
- Infra: Docker Compose with 3 services (`db`, `api`, `frontend`)

### Core features
- Register and login with JWT
- Protected APIs with bearer token middleware
- Projects CRUD with ownership rules
- Tasks CRUD with filters (`status`, `assignee`)
- Optimistic task status changes in UI with rollback on failure
- Task create/edit side panel with title, description, status, priority, assignee, due date
- Drag-and-drop task movement across status columns with reorder support
- Dark mode toggle persisted in localStorage

### Implemented bonus items
- Drag-and-drop to reorder tasks and move tasks across status columns
- Dark mode toggle that persists across sessions

## 2. Architecture Decisions

### Backend structure
- `backend/cmd/api`: application bootstrap and route wiring
- `backend/internal/config`: environment-based config
- `backend/internal/db`: pool connection + migration/seed runners
- `backend/internal/http`: handlers, auth middleware, response helpers
- `backend/internal/store`: SQL access logic and authorization checks

Why:
- Keeps HTTP layer thin and pushes DB/authorization checks into store functions.
- Makes route/handler logic easier to test and reason about.

### Migration strategy
- SQL migration files live in `backend/migrations` with explicit up/down scripts.
- The API process can run migrations automatically at startup (`RUN_MIGRATIONS=true`).
- Seed SQL can also run at startup (`RUN_SEED=true`) for test credentials.

Why:
- Deterministic schema bootstrapping without relying on ORM auto-migrate.
- Allows one-command local startup with seeded demo data.

### Frontend state and UX
- Auth state stored in localStorage and rehydrated on app boot.
- Protected route wrapper redirects unauthenticated users to `/login`.
- API errors and loading states are visible throughout main flows.
- Task edit/create is handled in a side panel to satisfy modal/panel requirement.
- Task board supports drag-and-drop across status columns and inline status select updates.
- Dark mode toggle is stored in localStorage (`taskflow_theme`) and applied via root `dark` class.

Tradeoffs:
- Assignee selection currently uses UUID input instead of a user picker endpoint.
- No advanced state library used; React hooks are sufficient for current scope.
- Component library choice: shadcn/ui (Radix primitives with Tailwind CSS).
- Task reordering is UI-level (in-memory order) and not persisted to DB because the current schema has no explicit sort-order column.

## 3. Running Locally

### Prerequisites
- Docker Desktop (or Docker Engine + Compose plugin)

### Start full stack
```bash
git clone <your-repo-url>
cd ZomatoApp
cp .env.example .env
docker compose up --build
```

### Access
- Frontend: http://localhost:3000
- API: http://localhost:8080
- Health: http://localhost:8080/health

Notes:
- Compose starts PostgreSQL, API, and frontend.
- API runs migrations automatically.
- API seeds test data automatically in compose mode.

If frontend code changes do not appear while using Docker Compose, rebuild and recreate the frontend container:
```bash
docker compose down
docker compose build --no-cache frontend
docker compose up -d --force-recreate
```

Then hard refresh the browser (`Ctrl+Shift+R`) or open a new incognito tab.

## 4. Running Migrations

### Automatic (default)
Migrations run automatically when API starts with:
- `RUN_MIGRATIONS=true`
- `MIGRATIONS_DIR=/app/migrations` (inside container)

### Local backend (without compose)
```bash
cd backend
export DATABASE_URL='postgres://taskflow:taskflow@localhost:5432/taskflow?sslmode=disable'
export JWT_SECRET='change-me'
export JWT_ISSUER='taskflow-api'
export APP_PORT='8080'
export RUN_MIGRATIONS='true'
export MIGRATIONS_DIR='./migrations'
export RUN_SEED='false'
export SEED_FILE='./seed/seed.sql'
go run ./cmd/api
```

### Optional seed locally
```bash
export RUN_SEED='true'
export SEED_FILE='./seed/seed.sql'
go run ./cmd/api
```

## 5. Test Credentials

When running with docker compose defaults:
- Email: `test@example.com`
- Password: `password123`

## 6. API Reference

All protected endpoints require:
`Authorization: Bearer <token>`

### Auth
- `POST /auth/register`
- `POST /auth/login`

Example register request:
```json
{ "name": "Jane Doe", "email": "jane@example.com", "password": "secret123" }
```

Example auth response:
```json
{
  "token": "<jwt>",
  "user": {
    "id": "uuid",
    "name": "Jane Doe",
    "email": "jane@example.com"
  }
}
```

### Projects
- `GET /projects`
- `POST /projects`
- `GET /projects/:id`
- `PATCH /projects/:id`
- `DELETE /projects/:id`

### Tasks
- `GET /projects/:id/tasks?status=todo&assignee=<uuid>`
- `POST /projects/:id/tasks`
- `PATCH /tasks/:id`
- `DELETE /tasks/:id`

### Error format
Validation:
```json
{ "error": "validation failed", "fields": { "email": "is required" } }
```

Auth/permission/not found:
```json
{ "error": "unauthorized" }
{ "error": "forbidden" }
{ "error": "not found" }
```

## 7. What I'd Do With More Time

- Add users endpoint + assignee dropdown in frontend instead of UUID input.
- Add pagination for project/task list endpoints.
- Add full integration test suite with dedicated ephemeral DB per test run.
- Add CI pipeline for lint/test/build and container image checks.

## Additional Notes

### Repository layout
- `backend/`
- `frontend/`
- `docker-compose.yml`

### Useful commands
```bash
# Backend tests
cd backend
go test ./...

# Frontend build
cd frontend
npm run build
```
