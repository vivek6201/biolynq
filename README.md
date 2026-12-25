# BioLynq

A high-throughput **Link-in-Bio, URL Shortener, Telemetry, and Analytics** platform with an S3-compatible upload pipeline (**RustFS** locally, **Cloudflare R2** in production), a modular TypeScript SDK, a Next.js 16 creator studio & public bio app, and an isolated **Admin Portal** (planned UI).

---

## Key Features

### Creator Studio & Public Bio App (`apps/web`)
- **Public Bio Pages (`/<username>`):** 14 categorized themes (including anime-inspired designs like One Piece, Doraemon, Demon Slayer, and Sakura), SVG backdrop art, optional custom background images, pinned link badges below `@username`, link thumbnails, animated Join BioLynq CTA footer, and React `cache()`-deduplicated SSR metadata.
- **Share Modal & QR Code:** Lazy-loaded share dialog with copy link, downloadable PNG QR code (`qrcode.react`), Web Share API, and 9 social share options.
- **Landing & Auth Experience:** Animated landing page with theme carousel & live stats, split-screen login/register pages, server-side session guards (`getServerSession()`), and Concept B Swiss Minimal brand logo/favicons.
- **Full Creator Dashboard (`/dashboard`):**
  - **Bio Links (`/dashboard/links`):** Create (with optional inline **Shorten** toggle + live alias availability check), inline **Edit modal** (title, URL, thumbnail, pin), pin/unpin, reorder, toggle active, delete, and per-link analytics.
  - **Short Links (`/dashboard/short-links`):** Create with Base62/custom alias check, inline **Edit modal** (destination URL, optional expiration, active toggle), linked bio-link badge, copy short URL, and detailed analytics.
  - **Profile & Appearance (`/dashboard/profile`):** Two-tab editor with clean Identity, Visibility, Theme, and Custom Background cards, live side-by-side preview, and real-time username availability polling.
  - **Analytics (`/dashboard/analytics`):** **Overview** and **Profile Page** tabs with 7d/30d/90d ranges, bot filter toggle, lazy-loaded Recharts trend chart, and 6-dimension breakdowns (plus `/dashboard/links/[id]` and `/dashboard/short-links/[id]`).
  - **Settings (`/dashboard/settings`):** Active device session viewer with per-device revoke & **Sign out all devices**, plus responsive Change Password form (auto-revoking other devices).
- **SEO & Performance:** Dynamic `/sitemap.xml` and `/robots.txt`, per-page metadata, `next/dynamic` lazy loading for modals/charts/hidden tabs, native `loading="lazy"` images, customized shadcn/ui v4 (`@base-ui/react`) components, light/dark mode, and `motion` (`motion/react`) animations.

### TypeScript API SDK (`packages/api-client`)
- Framework-agnostic, `fetch`-based, fully typed SDK reusable across Next.js and React Native.
- Modular structure (`auth`, `profile`, `links`, `shortener`, `analytics`, `uploads`) with shared Zod form schemas and standardized `snake_case` response types.

### Backend API & Telemetry Worker (`services/backend`)
- **High-Speed Redirect Engine (`/s/:code`, `/l/:linkId`):** `302 Found` redirects with `Cache-Control: no-store`, cache-aside + negative caching, and a bounded 4-worker click telemetry pool (`8192` queue, `100`-event batch pipelining / `100ms` flush).
- **Async Telemetry Worker (`cmd/worker`):** Consumes `bl:v1:stream:clicks` via Redis Streams with `ReadPending` + `XAUTOCLAIM` crash recovery, user-agent/device/bot enrichment, UTF-8 safe truncation, daily rotating HMAC-SHA256 IP hashing (raw IPs are never stored), atomic HyperLogLog unique visitor tracking (`48h` TTL), and transactional writes to PostgreSQL (`click_events`, `daily_link_stats`, `daily_app_stats`). ACKs only after DB commit.
- **S3 / R2 Presigned Uploads (`POST /v1/uploads/presign`):** Direct client-to-object-store PUT uploads for avatars, link thumbnails, and bio backgrounds with MIME/size validation and SSRF-safe asset URL validation (`shared.ValidateAssetURL`).
- **In-Depth Analytics APIs:** Pre-aggregated KPI totals & daily timeseries from `daily_*` tables, plus 9-dimension breakdowns (`referrer`, `device`, `os`, `browser`, `country`, `city`, `utm_source`, `utm_medium`, `utm_campaign`) from `click_events` via bounded `errgroup` concurrency (`SetLimit(3)`), strict query validation, bot filtering, and short-TTL caching. Shortened bio links automatically resolve their attached `short_link_id` in detailed analytics without double-counting overview totals.
- **Isolated Auth & Admin Backend:** Separate `users`/`sessions` and `admins`/`admin_sessions` tables (`admin` / `super_admin` roles), Argon2id password hashing (concurrency-capped), transactional session revocation, and immutable `admin_audit_logs`.

---

## Tech Stack

| Layer | Technology |
| :--- | :--- |
| **Frontend & Monorepo** | Next.js 16.5 (App Router), React 19, TypeScript, Tailwind CSS v4, shadcn/ui v4 (`@base-ui/react`), `motion/react`, SWR, Zustand, React Hook Form, Zod, Recharts, `qrcode.react`, Bun, Turborepo |
| **Shared Packages** | `@workspace/api-client` (TS SDK + Zod schemas), `@workspace/ui` (customized shadcn/ui components) |
| **Backend API & Worker** | Go 1.26, Fiber v2, `go-playground/validator/v10`, Argon2id, `singleflight`, `errgroup`, `mileusna/useragent`, AWS SDK v2 (S3/R2) |
| **Database & Migrations** | PostgreSQL 16, GORM, Atlas (`atlas-provider-gorm`) |
| **Cache, Streams & Rate Limit** | Redis 7 (`go-redis/v9`), Redis Streams, HyperLogLog, single-RTT Lua sliding-window rate limiter |
| **Object Storage** | **RustFS** (`rustfs/rustfs:latest`) for local S3 dev (`:9000` API / `:9001` Console), **Cloudflare R2** for production |
| **Infrastructure & Dev** | Docker, Docker Compose, `air` (Go hot-reload), `golangci-lint`, `Makefile` |

---

## Architecture & Repository Layout

```text
biolynq/
├── apps/
│   ├── web/                       # Next.js creator studio + public bio pages (:3000)
│   │   ├── app/                   # App Router pages, robots.txt, dynamic sitemap.xml
│   │   ├── components/            # Shared UI wrappers (form, primitives, password-input, motion)
│   │   ├── features/              # Feature-first modules (auth, bio, dashboard, analytics, links, profile, settings, landing)
│   │   └── hooks/                 # Shared hooks (use-biolynq-data, use-availability, use-copy, use-image-upload)
│   └── admin/                     # Separate Next.js app (Admin portal starter, :3001)
├── packages/
│   ├── api-client/                # Modular, framework-agnostic TS SDK & shared Zod schemas
│   ├── ui/                        # Customized shadcn/ui v4 components (@workspace/ui)
│   ├── eslint-config/             # Shared ESLint config
│   └── typescript-config/         # Shared TypeScript config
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
│       │   │   ├── storage/       # S3-compatible presigned upload adapter (RustFS / Cloudflare R2)
│       │   │   └── stream/        # Generic stream adapter (PublishJSONBatch, ReadGroup, ReadPending, XAUTOCLAIM, Ack)
│       │   ├── config/            # .env + environment config loader
│       │   ├── db/                # GORM PostgreSQL connection & pool tuning
│       │   ├── models/            # GORM schema structs (source of truth for Atlas)
│       │   ├── repository/        # Module-based repositories (analytics, auth, dberr, link, profile, telemetry)
│       │   ├── services/          # Business logic (analytics, auth, link, profile, redirect, shortener, telemetry)
│       │   ├── shared/            # Sentinel errors, cache JSON helpers, SSRF/asset URL safety
│       │   └── utils/             # Unified APIResponse envelope & validator
│       └── tests/                 # Modular test suite mirroring internal/
├── infra/
│   ├── atlas/                     # atlas.hcl & versioned SQL migrations
│   └── docker/                    # Multi-stage Dockerfiles (backend, web, admin)
├── docker-compose.yml             # postgres, redis, storage (RustFS), api, worker
├── Makefile
└── .env.example
```

---

## API Reference (36 Endpoints)

All JSON responses follow the unified envelope with `snake_case` fields:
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
| `GET` | `/v1/auth/sessions` | User | List active device sessions for the user |
| `DELETE` | `/v1/auth/sessions/:id` | User | Revoke a specific session owned by the user (transactional) |
| `POST` | `/v1/auth/change-password` | User | Verify current password, update hash, revoke other sessions |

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
| `PATCH` | `/v1/profile` | User | Partial update + cache invalidation |
| `GET` | `/v1/public/profiles/sitemap` | Public | Published usernames for dynamic `sitemap.xml` |
| `GET` | `/v1/public/profiles/check-username?username=...` | Public | Real-time username format & availability check |
| `GET` | `/v1/public/profiles/:username` | Public | Published bio page + active links (cached) + async `profile_view` |

### Bio Links (`/v1/links`)
| Method | Path | Auth | Description |
| :--- | :--- | :--- | :--- |
| `GET` | `/v1/links` | User | List creator's bio links (with click counts & attached short link) |
| `POST` | `/v1/links` | User | Create bio link (supports `shorten: true`, `alias`, `thumbnail_url`, `is_pinned`) |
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

### Uploads (`/v1/uploads`)
| Method | Path | Auth | Description |
| :--- | :--- | :--- | :--- |
| `POST` | `/v1/uploads/presign` | User | Generate presigned S3/R2 PUT URL (`purpose`: `avatar`, `thumbnail`, `background`) |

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
- `bio_links` (`is_pinned`, `thumbnail_url`, optional `short_link_id`), `short_links`
- `click_events` (composite indexes on target/time, owner/time, occurred_at), `daily_link_stats`, `daily_app_stats`
- Soft deletes (`deleted_at`) enabled on `users`, `profiles`, `admins`, `bio_links`, and `short_links`.

---

## Setup & Running Locally

### Prerequisites
- [Docker & Docker Compose](https://www.docker.com/)
- [Go 1.26+](https://go.dev/)
- [Bun 1.3+](https://bun.sh/)
- [Atlas CLI](https://atlasgo.io/) (for generating/applying migrations locally)

### 1. Environment Configuration
```bash
cp .env.example .env
```
All backend, database, Redis, and S3/RustFS variables live in the root `.env` file:
- `DATABASE_URL` / `POSTGRES_*` — PostgreSQL connection settings
- `REDIS_URL` / `REDIS_*` — Redis connection settings
- `SESSION_SECRET` — HMAC secret for device cookies & IP salt fallback (**required** when `ENV=production`)
- `ANALYTICS_SALT` — optional dedicated secret for telemetry daily IP hashing
- `S3_ENDPOINT` — `http://localhost:9000` (RustFS locally) or your Cloudflare R2 endpoint in production
- `S3_BUCKET`, `S3_ACCESS_KEY`, `S3_SECRET_KEY`, `S3_REGION`, `S3_PUBLIC_BASE_URL` — object storage credentials & public CDN URL

### 2. Recommended Workflow (Backend + Storage in Docker, Web Locally)
```bash
# 1. Start Postgres, Redis, RustFS storage, Go API (:8080), and Telemetry Worker
docker compose up -d
make db-apply
make seed-admin

# 2. Start Next.js apps locally
bun install
bun run dev
```
- **Web App:** `http://localhost:3000`
- **Go API:** `http://localhost:8080`
- **RustFS S3 API / Console:** `http://localhost:9000` / `http://localhost:9001`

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
- [x] Auth & isolated Admin Auth (Argon2id, stateful Postgres + Redis sessions, session management, change password)
- [x] Profile Management & Public Bio Page API (14 themes, anime presets, pinned links, thumbnails, custom backgrounds)
- [x] Bio Links & Link Shortener CRUD (inline edit modals, shorten toggle, alias/username polling, batch reorder)
- [x] High-speed Redirect Engine (`/s/:code`, `/l/:linkId`) + batched Redis Stream producer
- [x] Telemetry Worker (`cmd/worker`) with enrichment, HLL dedupe, rotating IP hash & `XAUTOCLAIM`
- [x] In-depth Analytics (overview, profile page tab, per-link & per-short-link detailed analytics)
- [x] S3 / RustFS presigned uploads (ready to swap to Cloudflare R2 in production)
- [x] Modular TypeScript API SDK (`packages/api-client`) & shared Zod schemas
- [x] Creator Frontend (`apps/web`) with shadcn/ui v4, QR share modal, SEO (`sitemap.xml` / `robots.txt`), and lazy loading
- [ ] Admin Dashboard UI (`apps/admin`) & admin moderation endpoints (`admin_audit_logs`)
- [ ] Production Cloudflare R2 cutover & deployment config
- [ ] GeoIP `.mmdb` resolver, `/metrics` endpoint, Custom Bio Forms, and Mobile Deep-Linking
