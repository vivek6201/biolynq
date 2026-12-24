# BioLynq

A high-throughput **Link-in-Bio, URL Shortener, Telemetry, and Custom Bio-Forms** platform with an isolated **Admin Portal** and future **Mobile Deep-Linking** support.

---

## Vision & Planned Features

- **Public Bio Pages (`/<username>`):** Fast, customizable creator pages with dynamic themes and active links.
- **Creator Studio (`apps/web`):** Manage bio links, drag-and-drop ordering, profile customization, and analytics dashboards.
- **Inline Link Shortener:** When creating a bio link, toggle **Convert to Short Link** with an optional custom alias (checked for availability in real time).
- **Click & Page-View Telemetry:** Non-blocking click ingestion via Redis Streams and background batch workers into PostgreSQL (`click_events` + `daily_link_stats` rollups).
- **Custom Bio Forms:** Attachable lead/contact forms with server-side validation, CSV exports, and HMAC-signed webhooks.
- **Separate Admin Panel (`apps/admin`):** Isolated admin authentication (`admin` / `super_admin`), user/link moderation, platform telemetry, and immutable `admin_audit_logs`.
- **Native Mobile Deep-Linking:** Universal Links (iOS) / App Links (Android) with in-app WebView fallback for a future mobile app.

---

## Tech Stack

| Layer | Technology |
| :--- | :--- |
| **Frontend & Monorepo** | Next.js 16 (App Router), React 19, TypeScript, Tailwind CSS, shadcn/ui, Bun, Turborepo |
| **Backend API & Worker** | Go 1.26, Fiber v2, `go-playground/validator/v10`, Argon2id, `singleflight` |
| **Database & Migrations** | PostgreSQL 16, GORM, Atlas (`atlas-provider-gorm`) |
| **Cache, Sessions & Rate Limit** | Redis 7 (`go-redis/v9`), Redis Lua sliding-window rate limiter |
| **Infrastructure & Dev** | Docker, Docker Compose, `air` (Go hot-reload), `golangci-lint`, `Makefile` |

---

## Architecture & Repository Layout

```text
biolynq/
├── apps/
│   ├── web/                       # Next.js app (Public bio pages + Creator dashboard, :3000)
│   └── admin/                     # Separate Next.js app (Admin portal, :3001)
├── services/
│   └── backend/                   # Go + Fiber backend (Adapter + Service + Repository)
│       ├── cmd/
│       │   ├── api/               # HTTP API composition root (:8080)
│       │   ├── seed/              # Super-admin seed CLI (make seed-admin)
│       │   └── worker/            # Background worker composition root
│       ├── internal/
│       │   ├── adapters/
│       │   │   ├── cache/         # Generic cache adapter (Store, GetOrSet + singleflight, dynamic Keys)
│       │   │   ├── http/          # Fiber inbound adapter (handler/, middleware/, router/)
│       │   │   └── stream/        # Generic event stream adapter (Publisher, Consumer, TelemetryPublisher)
│       │   ├── config/            # .env + environment config loader
│       │   ├── db/                # GORM PostgreSQL connection & pool tuning
│       │   ├── models/            # GORM schema structs (source of truth for Atlas)
│       │   ├── repository/        # Persistence interfaces & GORM implementations
│       │   ├── services/          # Business logic (auth, admin auth, profile, link, shortener, redirect)
│       │   └── utils/             # Unified APIResponse envelope & validator
│       └── tests/                 # Modular test suite mirroring internal/
├── packages/
│   ├── ui/                        # Shared UI components
│   ├── eslint-config/             # Shared ESLint config
│   └── typescript-config/         # Shared TypeScript config
├── infra/
│   ├── atlas/                     # atlas.hcl & versioned SQL migrations
│   └── docker/                    # Multi-stage Dockerfiles (backend, web, admin)
├── docker-compose.yml
├── Makefile
└── .env.example
```

---

### Request & Redirect Flow Architecture

```text
  Client Request
       │
       ▼
  [ Fiber HTTP Adapter ] (recover, requestid, slog RequestLogger, helmet, CORS, CSRF, RateLimit)
       │
       ├──► /v1/*  ──► [ Services ] ──► [ Repositories (GORM/Postgres) ] & [ Cache Adapter (Redis) ]
       │
       └──► /s/:code, /l/:linkId ──► [ RedirectService ]
                                           ├─► Cache HIT / singleflight MISS -> 302 Found (Cache-Control: no-store)
                                           └─► Non-blocking TrackClick -> Bounded Queue (8192)
                                                   └─► 4 Fixed Workers (100-event batch pipeline / 100ms)
                                                           └─► [ Stream Adapter: bl:v1:stream:clicks ]
```

---

## What Is Built So Far

### Database Schema (11 Migrated Tables via GORM + Atlas)
- `users`, `profiles`, `sessions`
- `admins`, `admin_sessions`, `admin_audit_logs`
- `bio_links` (with optional `short_link_id`), `short_links`
- `click_events` (geo, device/OS/browser, UTM, bot flag), `daily_link_stats`, `daily_app_stats`
- Soft deletes (`deleted_at`) enabled across `users`, `profiles`, `admins`, `bio_links`, and `short_links`.

### Backend Endpoints (**25 Implemented**)
- **Health:** `GET /healthz`, `GET /readyz`
- **User Auth:** `POST /v1/auth/register`, `POST /v1/auth/login`, `POST /v1/auth/logout`, `POST /v1/auth/logout-all`, `GET /v1/auth/me`
- **Admin Auth:** `POST /v1/admin/auth/login`, `POST /v1/admin/auth/logout`, `GET /v1/admin/auth/me`
- **Profile:** `GET /v1/profile`, `PATCH /v1/profile`, `GET /v1/public/profiles/:username`
- **Bio Links:** `GET /v1/links`, `POST /v1/links` (supports inline `shorten` toggle + custom `alias`), `PATCH /v1/links/reorder`, `PATCH /v1/links/:id`, `DELETE /v1/links/:id`
- **Short Links:** `GET /v1/s/check-alias?code=...`, `GET /v1/s`, `POST /v1/s`, `PATCH /v1/s/:id`, `DELETE /v1/s/:id`
- **Redirect Engine:** `GET /s/:code`, `GET /l/:linkId` (`302 Found`, `Cache-Control: no-store`, `singleflight`, non-blocking telemetry)

### Core Engineering & Security Implemented
- Stateful `HttpOnly` cookie + `Bearer` session auth (Argon2id passwords, SHA-256-hashed tokens in Postgres + cached in Redis) + `make seed-admin` CLI.
- Dual **IP + HMAC-signed Device** sliding-window Redis Lua rate limiter on auth and redirect routes.
- `CSRFOriginCheck` middleware, Fiber `helmet` security headers, `1 MB` body limit, `slog` `RequestLogger`, `json:"-"` on sensitive fields, and SSRF/URL safety validation (`ValidateTargetURL`).
- Separated `ShortenerService` (invoked on demand by `LinkService`) with Base62 code generation and `Unscoped` alias uniqueness checks.
- Generic `cache` adapter (`singleflight`, `60s` negative caching, dynamic `Keys`) and separate `stream` adapter (`Publisher`/`Consumer` with Redis Pipeline batching).
- Regulated 4-worker click telemetry pool (`8192` bounded channel, `100`-event batching / `100ms` flush, graceful shutdown flush).
- Unified `{success, data, error, response_id}` JSON response envelope and `go-playground/validator/v10` request validation.
- Modular unit and HTTP tests (`tests/adapters/cache`, `tests/adapters/http`, `tests/adapters/stream`, `tests/services`, `tests/utils`).

---

## Setup & Running Locally

### Prerequisites
- [Docker & Docker Compose](https://www.docker.com/)
- [Go 1.26+](https://go.dev/)
- [Bun 1.3+](https://bun.sh/)
- [Atlas CLI](https://atlasgo.io/) (for generating/applying migrations locally)
- Optional: `air` for local Go hot-reload (`go install github.com/air-verse/air@latest`)

### 1. Environment Configuration
```bash
cp .env.example .env
```

### 2. Option A — Run Everything with Docker Compose
Starts PostgreSQL, Redis, runs Atlas migrations, and boots `api` (`:8080`), `worker`, `web` (`:3000`), and `admin` (`:3001`) with live hot-reload:
```bash
docker compose up --build
```

### 2. Option B — Run Infrastructure in Docker & Apps Locally
1. Start Postgres, Redis, and apply migrations:
   ```bash
   docker compose up -d postgres redis
   make db-apply
   ```
2. Start the Go API & Worker (uses `air` if installed, otherwise `go run`):
   ```bash
   make api-dev
   make worker-dev
   ```
3. Start the Next.js apps:
   ```bash
   bun install
   bun run dev
   ```

### Useful Commands
```bash
make help          # List all Make targets
make api-test      # Run Go tests with -race
make api-vet       # Run go vet
make api-lint      # Run golangci-lint
make api-build     # Build bin/api and bin/worker
make seed-admin    # Seed initial super_admin (admin@biolynq.app)
make db-diff name=<migration_name>  # Generate Atlas migration from GORM models
make db-apply      # Apply pending Atlas migrations
make db-status     # Check migration status
make db-validate   # Validate migration checksums & SQL
```

---

## Next Steps
- [x] Profile Management & Public Bio Page API
- [x] Bio Links & Link Shortener CRUD (with inline short-link toggle + alias check)
- [x] Sub-10ms Redirect Engine (`/s/:code`, `/l/:linkId`) + batch-pipelined Redis Stream producer
- [ ] Telemetry Worker (`cmd/worker`) consuming `bl:v1:stream:clicks` into PostgreSQL
- [ ] In-depth Analytics APIs (per-link, per-page, entire-app)
- [ ] Admin moderation endpoints + `AdminAuditLog` recording
- [ ] Frontend integration (`apps/web`, `apps/admin`, `packages/api-client`)
- [ ] Custom Bio Forms, Prometheus + Grafana observability, and Mobile Deep-Linking
