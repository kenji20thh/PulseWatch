# PulseWatch

Website, API and server monitoring. **Status: Phase 2 (Monitoring engine)**.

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

## Phase 2: monitoring engine

New env vars (backend/.env, all optional):

| Var | Default | Meaning |
|---|---|---|
| WORKER_COUNT | 20 | concurrent checks |
| RETENTION_DAYS | 90 | check history kept |
| ALLOW_PRIVATE_TARGETS | false | DEV ONLY: allow localhost / LAN targets. Refused when APP_ENV=production |

New endpoints: `GET /api/v1/monitors/:id/results?range=24h|7d|30d|90d&limit=` and `GET /api/v1/monitors/:id/stats?range=...`

Run the unit tests: `cd backend && go test ./...`

SSRF protection: hostnames are resolved by PulseWatch, the resolved IP is checked against
private/loopback/link-local/metadata/reserved ranges, and that exact IP is dialed. Every redirect
hop is re-validated the same way. Proxy environment variables are ignored.
