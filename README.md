# BioLynq

A high-throughput **Link-in-Bio, URL Shortener, Telemetry, and Analytics** platform with an isolated **Admin Portal** and planned **Custom Bio-Forms** and **Mobile Deep-Linking** support.

---

## Key Features

- **Public Bio Pages (`/<username>`):** Fast, customizable creator pages with dynamic themes, active links, `singleflight` caching, and non-blocking `profile_view` tracking.
- **Bio Links & Inline Shortener:** Full CRUD with soft deletes, single-query batch reordering, URL safety/SSRF validation, and an optional **Convert to Short Link** toggle (`shorten: true`) with real-time alias availability checks and Base62 code generation.
- **High-Speed Redirect Engine (`/s/:code`, `/l/:linkId`):** `302 Found` redirects with `Cache-Control: no-store`, cache-aside + negative caching, and a bounded 4-worker click telemetry pool (`8192` queue, `100`-event batch pipelining / `100ms` flush).
- **Async Telemetry Worker (`cmd/worker`):** Consumes `bl:v1:stream:clicks` via Redis Streams with `ReadPending` + `XAUTOCLAIM` crash recovery, user-agent/device/bot enrichment, UTF-8 safe truncation, daily rotating HMAC-SHA256 IP hashing (raw IPs are never stored), atomic HyperLogLog unique visitor tracking (`48h` TTL), and transactional writes to PostgreSQL (`click_events`, `daily_link_stats`, `daily_app_stats`). ACKs only after DB commit.
- **In-Depth Analytics APIs:** Pre-aggregated KPI totals & daily timeseries from `daily_*` tables, plus 9-dimension breakdowns (`referrer`, `device`, `os`, `browser`, `country`, `city`, `utm_source`, `utm_medium`, `utm_campaign`) from `click_events` via bounded `errgroup` concurrency (`SetLimit(3)`), strict query validation, bot filtering, and 60s caching.
- **Isolated Auth & Admin Portal:** Separate `users`/`sessions` and `admins`/`admin_sessions` tables (`admin` / `super_admin` roles), Argon2id password hashing (concurrency-capped), and immutable `admin_audit_logs`.
- **Planned:** Admin moderation endpoints, TypeScript API SDK (`fetch`-based), Next.js creator & admin UIs, GeoIP `.mmdb` enrichment, Custom Bio Forms, and Mobile Deep-Linking.

---

## Tech Stack

| Layer | Technology |
| :--- | :--- |
| **Frontend & Monorepo** | Next.js 16 (App Router), React 19, TypeScript, Tailwind CSS, shadcn/ui, Bun, Turborepo |
| **Backend API & Worker** | Go 1.26, Fiber v2, `go-playground/validator/v10`, Argon2id, `singleflight`, `errgroup`, `mileusna/useragent` |
| **Database & Migrations** | PostgreSQL 16, GORM, Atlas (`atlas-provider-gorm`) |
| **Cache, Streams & Rate Limit** | Redis 7 (`go-redis/v9`), Redis Streams, HyperLogLog, single-RTT Lua sliding-window rate limiter |
| **Infrastructure & Dev** | Docker, Docker Compose, `air` (Go hot-reload), `golangci-lint`, `Makefile` |

---

## Architecture & Repository Layout

```text
biolynq/
├── apps/
│   ├── web/                       # Next.js app (Public bio pages + Creator dashboard, :3000)
│   └── admin/                     # Separate Next.js app (Admin portal, :3001)
├── services/
│   └── backend/                   # Go + Fiber backend (Modular Clean Architecture)
│       ├── cmd/
│       │   ├── api/               # HTTP API composition root (:8080)
│       │   ├── seed/              # Super-admin seed CLI (make seed-admin)
│       │   └── worker/            # Telemetry stream worker composition root
│       ├── internal/
│       │   ├── adapters/
│       │   │   ├── cache/         # Generic cache adapter (GetOrSet + singleflight, Keys, atomic HLL tracker)
│       │   │   ├── http/          # Fiber inbound adapter (handler/, middleware/, router/)
│       │   │   └── stream/        # Generic stream adapter (PublishJSONBatch, ReadGroup, ReadPending, XAUTOCLAIM, Ack)
│       │   ├── config/            # .env + environment config loader (enforces SESSION_SECRET in production)
│       │   ├── db/                # GORM PostgreSQL connection & pool tuning
│       │   ├── models/            # GORM schema structs (source of truth for Atlas)
│       │   ├── repository/        # Module-based repositories with co-located interfaces
│       │   │   ├── analytics/     # Tiered rollup + errgroup breakdown queries
│       │   │   ├── auth/          # User, Session, Admin, AdminSession repositories
│       │   │   ├── dberr/         # Sentinel DB errors & PG error mapping
│       │   │   ├── link/          # BioLink (batched CASE reorder) & ShortLink repositories
│       │   │   ├── profile/       # Profile & public bio page repository
│       │   │   └── telemetry/     # Transactional batch insert & daily rollup upserts
│       │   ├── services/          # Module-based business logic
│       │   │   ├── analytics/     # Date validation, ownership checks, bot filtering, 60s cache
│       │   │   ├── auth/          # AuthService, AdminAuthService, Argon2id semaphore
│       │   │   ├── link/          # BioLink CRUD & on-demand shortening
│       │   │   ├── profile/       # Profile management & cached public bio projection
│       │   │   ├── redirect/      # Cached 302 resolution & bounded telemetry worker pool
│       │   │   ├── shortener/     # Base62 code gen & alias availability
│       │   │   └── telemetry/     # Event enricher & stream consumer worker
│       │   ├── shared/            # Cross-module sentinel errors, cache JSON helpers, URL safety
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

### Request, Redirect & Telemetry Flow

```text
  Client Request
       │
       ▼
  [ Fiber HTTP Adapter ] (recover, requestid, slog RequestLogger, helmet, CORS, CSRF, RateLimit)
       │
       ├──► /v1/*  ──► [ Services ] ──► [ Repositories (GORM/Postgres) ] & [ Cache Adapter (Redis) ]
       │
       └──► /s/:code, /l/:linkId, /v1/public/profiles/:username
                │
                ├─► Cache HIT / singleflight MISS ──► 302 Found (no-store) or 200 JSON
                └─► Non-blocking TrackClick / TrackProfileView (strings.Clone'd metadata)
                        └─► Bounded Queue (8192) + atomic drop counter
                                └─► 4 Fixed Workers (100-event pipeline / 100ms)
                                        └─► [ Redis Stream: bl:v1:stream:clicks ]
                                                └─► [ cmd/worker: TelemetryWorker ]
                                                        ├─► ReadPending + XAUTOCLAIM recovery
                                                        ├─► Enrich (UA/bot/ref/UTM + daily salted IP hash)
                                                        ├─► Atomic HLL PFADD + EXPIRE NX (48h TTL)
                                                        ├─► TX: click_events + daily_link_stats + daily_app_stats
                                                        └─► XACK (only after DB commit)
```

---

## API Reference (30 Endpoints)

All JSON responses follow the unified envelope:
```json
{ "success": true, "data": { ... }, "error": null, "response_id": "uuid" }
```

### Health & Redirects (Public)
| Method | Path | Auth | Description |
| :--- | :--- | :--- | :--- |
| `GET` | `/healthz` | Public | Liveness check |
| `GET` | `/readyz` | Public | Readiness check (PostgreSQL + Redis) |
| `GET` | `/s/:code` | Public (Rate-limited) | Short link `302` redirect + async click tracking |
| `GET` | `/l/:linkId` | Public (Rate-limited) | Bio link `302` redirect + async click tracking |

### User Auth (`/v1/auth`)
| Method | Path | Auth | Description |
| :--- | :--- | :--- | :--- |
| `POST` | `/v1/auth/register` | Public (Rate-limited) | Create user + default profile + `biolynq_sid` cookie |
| `POST` | `/v1/auth/login` | Public (Rate-limited) | Authenticate user + issue session cookie |
| `POST` | `/v1/auth/logout` | Public | Revoke current session & clear cookie |
| `POST` | `/v1/auth/logout-all` | User | Revoke all active user sessions |
| `GET` | `/v1/auth/me` | User | Return current user principal |

### Admin Auth (`/v1/admin/auth`)
| Method | Path | Auth | Description |
| :--- | :--- | :--- | :--- |
| `POST` | `/v1/admin/auth/login` | Public (Rate-limited) | Admin login + issue isolated `biolynq_admin_sid` cookie |
| `POST` | `/v1/admin/auth/logout` | Public | Revoke admin session & clear cookie |
| `GET` | `/v1/admin/auth/me` | Admin | Return current admin principal |

### Profile (`/v1/profile` & Public Bio)
| Method | Path | Auth | Description |
| :--- | :--- | :--- | :--- |
| `GET` | `/v1/profile` | User | Get authenticated user's profile |
| `PATCH` | `/v1/profile` | User | Partial update (username uniqueness checked in DB) + cache invalidation |
| `GET` | `/v1/public/profiles/:username` | Public | Published bio page + active links (cached) + async `profile_view` event |

### Bio Links (`/v1/links`)
| Method | Path | Auth | Description |
| :--- | :--- | :--- | :--- |
| `GET` | `/v1/links` | User | List creator's bio links |
| `POST` | `/v1/links` | User | Create bio link (supports `shorten: true` + optional `alias`) |
| `PATCH` | `/v1/links/reorder` | User | Atomic single-query batch reorder |
| `PATCH` | `/v1/links/:id` | User | Update bio link + invalidate caches |
| `DELETE` | `/v1/links/:id` | User | Soft-delete bio link + invalidate caches |

### Short Links (`/v1/s`)
| Method | Path | Auth | Description |
| :--- | :--- | :--- | :--- |
| `GET` | `/v1/s/check-alias?code=...` | User | Check format, reserved words, and `Unscoped` DB uniqueness |
| `GET` | `/v1/s` | User | List creator's short links |
| `POST` | `/v1/s` | User | Create standalone short link (auto Base62 if alias omitted) |
| `PATCH` | `/v1/s/:id` | User | Update short link + invalidate redirect cache |
| `DELETE` | `/v1/s/:id` | User | Soft-delete short link + invalidate redirect cache |

### Analytics (`/v1/analytics` & `/v1/admin/analytics`)
Optional query params: `?from=YYYY-MM-DD&to=YYYY-MM-DD&include_bots=false&limit=10` (defaults to last 30 days, max 365 days, max limit 50).

| Method | Path | Auth | Description |
| :--- | :--- | :--- | :--- |
| `GET` | `/v1/analytics/overview` | User | Creator totals, daily timeseries, top links, and 9-dimension breakdowns |
| `GET` | `/v1/analytics/profile` | User | Profile page views, timeseries, and breakdowns |
| `GET` | `/v1/analytics/links/:targetType/:id` | User | Per-link analytics (`bio_link` or `short_link`, ownership enforced) |
| `GET` | `/v1/admin/analytics/overview` | Admin | Platform-wide totals, timeseries, and breakdowns |
| `GET` | `/v1/admin/analytics/top-links` | Admin | Highest-clicked links across the platform |

---

## Database Schema (11 Migrated Tables via GORM + Atlas)
- `users`, `profiles`, `sessions`
- `admins`, `admin_sessions`, `admin_audit_logs`
- `bio_links` (optional `short_link_id`), `short_links`
- `click_events` (composite indexes on target/time, owner/time, occurred_at), `daily_link_stats`, `daily_app_stats`
- Soft deletes (`deleted_at`) enabled on `users`, `profiles`, `admins`, `bio_links`, and `short_links`.

---

## Security & Performance Highlights
- **Session Auth:** Stateful `HttpOnly`, `SameSite=Lax` cookies (and `Bearer` support), SHA-256-hashed tokens, short `5m` cache TTL for admin sessions.
- **Password Hashing:** Argon2id (`64 MB`, `t=3`, `p=2`) capped to **4 concurrent hashes** via semaphore to protect small containers from OOM spikes.
- **Rate Limiting:** Single-RTT Redis Lua script checking both **IP** and **HMAC-signed `biolynq_did` cookie** windows atomically.
- **Web Hardening:** Custom `CSRFOriginCheck`, Fiber `helmet`, `1 MB` body limit, `json:"-"` on secrets/internal IDs (`OwnerUserID` kept in Redis only via `cachedPublicProfile`), SSRF-safe `ValidateTargetURL`, allowlisted SQL breakdown columns.
- **Concurrency Safety:** `strings.Clone(...)` on async `fasthttp` request slices, detached `context.WithoutCancel` + `5s` timeout inside `singleflight`, explicit Redis timeouts (`2s` dial / `500ms` read & write), `SESSION_SECRET` required when `ENV=production`.
- **Privacy:** Raw visitor IPs are never persisted; IP hashes use a daily rotating HMAC-SHA256 salt.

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
Key variables in `.env`:
- `DATABASE_URL` — PostgreSQL connection string (required)
- `REDIS_URL` — Redis connection string (default `redis://localhost:6379/0`)
- `SESSION_SECRET` — HMAC secret for device cookies & IP salt fallback (**required** when `ENV=production`)
- `ANALYTICS_SALT` — optional dedicated secret for telemetry daily IP hashing (falls back to `SESSION_SECRET`)
- `PORT` — API port (default `8080`)
- `DB_MAX_OPEN_CONNS` / `DB_MAX_IDLE_CONNS` / `DB_CONN_MAX_LIFETIME` / `DB_CONN_MAX_IDLE_TIME` — optional DB pool tuning

### 2. Option A — Run Everything with Docker Compose
Starts PostgreSQL, Redis, applies Atlas migrations, and runs `api` (`:8080`), `worker`, `web` (`:3000`), and `admin` (`:3001`):
```bash
docker compose up -d --build
make seed-admin
```

### 2. Option B — Infrastructure in Docker, Apps Locally
```bash
# 1. Start Postgres & Redis and apply migrations
docker compose up -d postgres redis
make db-apply
make seed-admin

# 2. Start Go API & Telemetry Worker (in separate terminals)
make api-dev
make worker-dev

# 3. Start Next.js apps
bun install
bun run dev
```

### Useful Commands
```bash
make help                           # List all Make targets
make api-test                       # Run Go tests with -race
make api-vet                        # Run go vet
make api-lint                       # Run golangci-lint
make api-build                      # Build bin/api and bin/worker
make seed-admin                     # Seed default super_admin (admin@biolynq.app)
make db-diff name=<migration_name>  # Generate Atlas migration from GORM models
make db-apply                       # Apply pending Atlas migrations
make db-status                      # Check migration status
make db-validate                    # Validate migration checksums & SQL
```

---

## Roadmap
- [x] Auth & isolated Admin Auth (Argon2id, stateful Postgres + Redis sessions)
- [x] Profile Management & Public Bio Page API (with `profile_view` tracking)
- [x] Bio Links & Link Shortener CRUD (inline shorten toggle, alias check, batch reorder)
- [x] High-speed Redirect Engine (`/s/:code`, `/l/:linkId`) + batched Redis Stream producer
- [x] Telemetry Worker (`cmd/worker`) with enrichment, HLL dedupe, rotating IP hash & `XAUTOCLAIM`
- [x] In-depth Analytics APIs (per-link, per-profile, platform-wide admin)
- [x] Modular package architecture & security/performance audit fixes
- [ ] Admin moderation endpoints + `admin_audit_logs` recording
- [ ] TypeScript API SDK (`fetch`-based) & Frontend integration (`apps/web`, `apps/admin`)
- [ ] GeoIP `.mmdb` resolver, `/metrics` endpoint, Custom Bio Forms, and Mobile Deep-Linking
