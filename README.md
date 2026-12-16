# PulseWatch

Website, API and server monitoring. **Status: Phase 1 (Foundation)**.

## Setup order

1. Install Go 1.23+, Node.js 20+ LTS, PostgreSQL 14+.
2. Create the database: run `backend/db/setup.sql` as the `postgres` user.
3. Backend:
   ```
   cd backend
   copy .env.example .env        (macOS/Linux: cp .env.example .env)
   # edit .env: set JWT_SECRET to a random string of 32+ characters
   go mod tidy
   go run .
   ```
   Check http://localhost:8080/healthz -> {"status":"ok"}
4. Frontend (new terminal):
   ```
   cd frontend
   copy .env.local.example .env.local   (macOS/Linux: cp ...)
   npm install
   npm run dev
   ```
   Open http://localhost:3000

## API (Phase 1)

| Method | Path | Notes |
|---|---|---|
| POST | /api/v1/auth/register | name, email, password |
| POST | /api/v1/auth/login | returns JWT |
| GET | /api/v1/me | current user |
| GET/POST | /api/v1/monitors | list (`?q=&group=&status=`) / create |
| GET/PUT/DELETE | /api/v1/monitors/:id | scoped to the owner |
| PATCH | /api/v1/monitors/:id/pause, /resume | |

## Layout

```
backend/
  main.go                  entrypoint, graceful shutdown
  db/setup.sql             one-time DB + user creation
  internal/config          env config
  internal/database        GORM + Postgres, migrations
  internal/models          User, Monitor
  internal/auth            bcrypt + JWT
  internal/middleware      auth, role check
  internal/handlers        auth + monitor handlers
  internal/router          routes, CORS, /healthz
frontend/src
  app/                     login, register, (app)/overview, (app)/monitors
  components/              Sidebar, StatusBadge, MonitorForm, AuthForm
  lib/                     api client, auth context
```
