# PulseWatch

Website, API and server monitoring. PulseWatch checks your sites on a schedule, opens an incident when something breaks and emails you.

**Live demo:** ADD_DEMO_LINK

![Overview dashboard](docs/overview.png)

## Features

- Uptime and response time checks every 1, 5 or 10 minutes
- Incidents that open and resolve automatically, with a timeline for notes
- Server monitoring (CPU, memory, disk, network) through a small Linux agent
- Email alerts and public status pages
- Read-only API keys
- Protection against SSRF: monitors can't reach private network addresses

## Screenshots

| Monitor details | Incidents |
| --- | --- |
| ![Monitor details](docs/monitor.png) | ![Incidents](docs/incidents.png) |

| Status page | Login |
| --- | --- |
| ![Status page](docs/status-page.png) | ![Login](docs/login.png) |

## Tech stack

- **Frontend:** Next.js, TypeScript, Tailwind CSS, TanStack Query, Recharts
- **Backend:** Go, Gin, GORM
- **Database:** PostgreSQL

## Run it locally

You need Go, Node.js and PostgreSQL.

**1. Database**

```bash
psql -U postgres -f backend/db/setup.sql
```

**2. Backend.** Create `backend/.env`:

```env
DATABASE_URL=postgres://pulsewatch:pulsewatch@localhost:5432/pulsewatch?sslmode=disable
JWT_SECRET=put-a-random-string-of-at-least-32-characters-here
CORS_ORIGIN=http://localhost:3000

# Optional, for email alerts
SMTP_HOST=
SMTP_PORT=587
SMTP_USERNAME=
SMTP_PASSWORD=
SMTP_FROM=
```

```bash
cd backend
go run .
```

**3. Frontend**

```bash
cd frontend
npm install
npm run dev
```

Open http://localhost:3000 and create an account.

**Optional: server agent (Linux)**

```bash
cd backend
go run ./agent
```

## Tests

```bash
cd backend
go test ./...
```
