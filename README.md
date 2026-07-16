# AgileSprint — Scrum Master Management System

Go-powered Agile workspace for Scrum Masters, Product Owners, and Developers — with a modern sapphire-themed UI, JWT auth, realtime boards, and a full Docker stack.

**Image:** `agilesprint/api:1.1.0`

## Technology stack

### Backend
- **Go 1.26+**
- **Gin** HTTP framework
- **GORM** ORM
- **PostgreSQL** (primary) with **SQLite** fallback for local/dev
- **JWT** authentication (access + refresh tokens, optional MFA)
- **WebSockets** realtime board / notification updates
- **Redis** cache + pub/sub (optional)
- **Swagger** (`/swagger/index.html`)
- **Prometheus** metrics (`/metrics`)
- **Docker** / Docker Compose

### Frontend
- **HTML5** + **CSS3** (custom design system)
- **Bootstrap 5** + **Bootstrap Icons**
- **Alpine.js** (reactive UI)
- **HTMX**
- **Chart.js** (burndown / velocity)
- Inter font · sapphire brand palette · light & dark modes

## Quick start (local SQLite)

```bash
go mod tidy
go run ./cmd/server
# or: make run
```

Open **http://localhost:8094**  
Swagger: http://localhost:8094/swagger/index.html

### Demo accounts

Password for **all** demo users: **`admin123`**

| Email | Role | Seeded projects |
|-------|------|-----------------|
| `admin@agilesprint.dev` | **Admin** | Customer Portal, Platform Ops |
| `scrum@agilesprint.dev` | Scrum Master | Customer Portal, Platform Ops |
| `po@agilesprint.dev` | Product Owner | Customer Portal |
| `dev1@agilesprint.dev` | Developer | Customer Portal, Platform Ops |
| `dev2@agilesprint.dev` | Developer | Customer Portal |

On the login screen you can also **one-click** any demo account (no typing required).

### Admin capabilities

Platform admins can:

- Create organizations
- Create users
- Manage teams (org memberships & roles)
- Assign Scrum Masters to projects
- View platform-wide reports

Admin API base: `/api/v1/admin/*` (requires `system_role=admin`)

### Roles & permissions

Project-scoped roles are enforced server-side (platform admins bypass all checks).

| Role | Capabilities |
|------|--------------|
| **Admin** | Create organizations & users, manage teams, assign Scrum Masters, platform reports |
| **Scrum Master** | Create projects, sprint planning (start/complete), assign stories, move to sprint, run standups/reviews/retros, manage team roster |
| **Product Owner** | Create & prioritize backlog, set the sprint goal, accept/revoke stories |
| **Developer** | View assigned work (`/my/work-items`), update task status, log work, complete stories |

## Docker (full stack)

### Prerequisites

1. Install **Docker Desktop** for Windows / Mac / Linux.
2. Start Docker Desktop and wait until it shows **Engine running**.
3. Confirm the CLI can reach the engine:

```bash
docker info
```

If you see `failed to connect to the docker API at ... dockerDesktopLinuxEngine`, the Linux engine is not up yet — open Docker Desktop and use **Troubleshoot → Restart**, or start the Windows service (admin PowerShell):

```powershell
net start com.docker.service
```

### Start the stack

Rebuilds production image **`agilesprint/api:1.1.0`** (Go API + UI) and starts Postgres, Redis, Nginx, MailHog, Prometheus, and Grafana.

```bash
# Build image & start everything
docker compose up --build -d

# Or via Make
make docker-up

# Build the API image alone (also tags :latest)
make docker-build

# Rebuild only the API image after UI/code changes
make docker-rebuild
# equivalent:
docker compose build --no-cache api
docker compose up -d api nginx

# Stop
docker compose down
# Stop + wipe DB volumes
docker compose down -v
```

| Service | URL / Port | Credentials |
|---------|------------|-------------|
| **Nginx** (app entry) | http://localhost | — |
| **Go API** (direct) | http://localhost:8094 | demo users / `admin123` |
| **PostgreSQL** | localhost:5432 | `agile` / `agile` · db `agilesprint` |
| **Redis** | localhost:6379 | — |
| **MailHog** UI | http://localhost:8025 | SMTP `mailhog:1025` |
| **Prometheus** | http://localhost:9090 | — |
| **Grafana** | http://localhost:3000 | `admin` / `admin` |

- App via Nginx: http://localhost  
- Swagger: http://localhost/swagger/index.html  
- Health: http://localhost/health  
- Metrics: http://localhost/metrics  

Compose services: `api`, `postgres`, `redis`, `nginx`, `mailhog`, `prometheus`, `grafana`.  
Configs live under `deploy/nginx`, `deploy/prometheus`, `deploy/grafana`.

### Docker image (`1.1.0`)

| Item | Value |
|------|-------|
| Image | `agilesprint/api:1.1.0` (+ `agilesprint/api:latest` via `make docker-build`) |
| Base | Multi-stage · `golang:1.26-alpine` → `alpine:3.20` |
| User | Non-root `agilesprint` |
| Port | `8094` |
| Healthcheck | `GET /health` |
| Ships with | `/app/agilesprint` binary · `/app/ui` (sapphire UI) · `/app/docs` |
| What's new in 1.1.0 | Login redirect fix, one-click demo accounts, sapphire design system, dark mode, Bootstrap Icons |

```bash
# Build the image alone
docker build -t agilesprint/api:1.1.0 -t agilesprint/api:latest \
  --build-arg VERSION=1.1.0 \
  --build-arg GO_VERSION=1.26 \
  .
```

## Configuration

| Env var | Default | Description |
|---------|---------|-------------|
| `PORT` | `8094` | HTTP port |
| `DB_DRIVER` | `sqlite` | `sqlite` or `postgres` |
| `DATABASE_URL` | postgres://… | PostgreSQL DSN |
| `DB_PATH` | `agilesprint.db` | SQLite file |
| `REDIS_URL` | `redis://localhost:6379/0` | Redis (optional) |
| `JWT_SECRET` | dev secret | JWT signing key |
| `SEED_DATA` | `true` | Seed demo users & sample projects |
| `STATIC_DIR` | `ui` | UI assets root |
| `DOCS_DIR` | `docs` | OpenAPI / Swagger assets |
| `APP_BASE_URL` | `http://localhost` | Public base URL |
| `SMTP_*` | MailHog-friendly | Outbound email |
| `SLACK_WEBHOOK_URL` / `TEAMS_WEBHOOK_URL` | — | Optional chat integrations |
| `OPENAI_API_KEY` | — | Optional AI (heuristics used if unset) |

Copy `.env.example` for a local postgres/redis profile.

## Features

### Core Agile
- Multiple organizations & projects (create / edit / archive)
- Team members with Scrum Master & Product Owner assignment
- Sprint planning (start / complete / cancel)
- Product backlog: epics, user stories, priority, story points, acceptance criteria, labels
- Comments & attachments on work items
- Scrum & Kanban boards (drag-and-drop)
- Burndown & velocity charts
- Daily standups, sprint reviews, retrospectives
- Team capacity, availability & leave calendar
- Notifications + WebSocket realtime events
- Audit logs & advanced exports (CSV / PDF)

### Auth
- JWT access tokens (72h) + rotating refresh tokens
- Register / login / logout / change password
- Forgot / reset password
- Email verification
- Optional TOTP MFA (Google Authenticator, Authy, 1Password, …)

### UI
- Branded login with one-click demo accounts for all roles
- Icon sidebar, sticky top bar, light & dark themes
- Sapphire design system (CSS variables) across the whole app

## Authentication API

| Method & path | Purpose |
|---------------|---------|
| `POST /auth/register` | Create an account (issues access + refresh token) |
| `POST /auth/login` | Sign in (supports `mfa_code` when MFA is enabled) |
| `POST /auth/refresh` | Rotate refresh token → new access token |
| `POST /auth/logout` | Revoke refresh token & clear cookie |
| `POST /auth/change-password` | Change password (authenticated) |
| `POST /auth/forgot-password` | Begin password reset (returns token in demo mode) |
| `POST /auth/reset-password` | Complete reset with token |
| `GET /auth/verify-email?token=` | Verify email address |
| `POST /auth/verify-email/resend` | Re-issue a verification link |
| `POST /auth/mfa/setup` → `/auth/mfa/enable` → `/auth/mfa/disable` | TOTP MFA |

## API

Base path: `/api/v1`  
Auth: `Authorization: Bearer <token>`  
Realtime: `GET /api/v1/ws?project_id=1&token=<jwt>`

### Role-specific endpoints

| Method & path | Allowed roles |
|---------------|---------------|
| `POST /projects/:id/work-items` | Product Owner, Scrum Master |
| `PATCH /work-items/:id` | Product Owner, Scrum Master |
| `POST /work-items/:id/assign` | Scrum Master |
| `POST /work-items/:id/move-to-sprint` | Scrum Master |
| `POST /work-items/:id/accept` | Product Owner |
| `POST /work-items/:id/worklogs` / `POST /work-items/:id/complete` | Any project member |
| `PATCH /work-items/:id/status` | Any project member |
| `POST /projects/:id/sprints`, `/sprints/:id/start`, `/sprints/:id/complete` | Scrum Master |
| `PATCH /sprints/:id/goal` | Product Owner, Scrum Master |
| `GET /my/work-items` | Authenticated user |

## Project layout

```
cmd/server/           entrypoint
internal/
  auth/               JWT + bcrypt + MFA
  database/           GORM (Postgres/SQLite)
  handlers/           Gin route adapters
  middleware/         JWT + CORS + metrics
  models/             domain models
  redisx/             Redis client
  seed/               demo users & sample data
  services/           application services
  websocket/          WebSocket hub
configs/              environment configuration
deploy/
  nginx/              reverse proxy
  prometheus/         scrape config
  grafana/            datasource + dashboards
docs/                 OpenAPI/Swagger document
ui/
  templates/          HTML shell
  css/                design system
  js/                 Alpine app + Alpine runtime
Dockerfile            multi-stage API + UI image (1.1.0)
docker-compose.yml    full stack (api, postgres, redis, nginx, mailhog, prometheus, grafana)
Makefile
.env.example
```

## Make targets

```bash
make run             # go run ./cmd/server
make build           # produce ./agilesprint binary
make test            # go test ./...
make docker-build    # build agilesprint/api:1.1.0 (+ :latest)
make docker-up       # docker compose up --build -d
make docker-rebuild  # no-cache rebuild of api + restart api/nginx
make docker-down     # docker compose down
```
