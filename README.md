<div align="center">
  <a href="https://biolynq.in">
    <img src="apps/web/public/brand/logo-mark.svg" alt="BioLynq logo" width="84" height="84" />
  </a>

  <h1>BioLynq</h1>

  <p>
    A high-throughput <strong>Link-in-Bio, URL Shortener, Telemetry, and Analytics</strong> platform with an S3-compatible upload pipeline (<strong>RustFS</strong> locally, <strong>Cloudflare R2</strong> in production), a modular TypeScript SDK, a Next.js 16 creator studio &amp; public bio app, and an isolated <strong>Admin Portal</strong> (<code>apps/admin</code>).
  </p>

  <p>
    <a href="https://biolynq.in"><strong>biolynq.in</strong></a>
  </p>
</div>

---

## Key Features

### Creator Studio & Public Bio App (`apps/web`)
- **Public Bio Pages (`/<username>`):** 14 categorized themes (including anime-inspired designs like One Piece, Doraemon, Demon Slayer, and Sakura), SVG backdrop art, optional custom background images, pinned link badges below `@username`, link thumbnails, animated Join BioLynq CTA footer, and React `cache()`-deduplicated SSR metadata.
- **Share Modal & QR Code:** Lazy-loaded share dialog with copy link, downloadable PNG QR code (`qrcode.react`), Web Share API, and 9 social share options.
- **Landing, Pricing, Checkout & Auth Experience:** Animated landing page with theme carousel, live stats & Product Hunt badge, reusable `SiteNavbar` and `SiteFooter`, live INR-only **`/pricing`** page (with `Suspense` streaming skeleton, `Monthly` | `6 Months` | `Annual` selector, and annual discount callouts) routing to a dedicated **`/checkout`** page (live discount coupon validation, order summary, Razorpay Checkout modal, post-payment polling, and 100%-off instant activation), split-screen login/register pages with Google OAuth & Email OTP, required Terms/Privacy acceptance (persisted in Postgres), clear toast + banner error messages (including suspension reason and OAuth error mapping for suspended/deleted accounts), server-side session guards (`getServerSession()`), and Concept B Swiss Minimal brand logo/favicons.
- **Trust Center (`/privacy`, `/terms`, `/abuse`):** Privacy & Cookie Notice, Terms of Service (including INR payments, billing & refund policy), and Acceptable Use / Abuse Reporting Policy linked from the landing footer, signup forms, public bio footer, and sitemap.
- **Full Creator Dashboard (`/dashboard`):**
  - **Responsive Shell:** Collapsible mobile/tablet sidebar drawer (`< lg`), bottom-drawer `Dialog` rendering on small/medium screens, and dynamic `UpgradeDialog` prompts for gated perks.
  - **Overview (`/dashboard`) & Analytics (`/dashboard/analytics`):** Basic `7d` analytics for Free users, **Overview** and **Profile Page** tabs with plan-gated 7d/30d/90d ranges, bot filter toggle, lazy-loaded Recharts trend chart, and 6-dimension breakdowns (plus `/dashboard/links/[id]` and `/dashboard/short-links/[id]`).
  - **Bio Links (`/dashboard/links`):** Create (with optional inline **Shorten** toggle + live alias availability check), inline **Edit modal** (title, URL, thumbnail, pin), pin/unpin, reorder, toggle active, delete, and per-link analytics.
  - **Short Links (`/dashboard/short-links`):** Create with Base62/custom alias check, inline **Edit modal** (destination URL, optional expiration, active toggle), linked bio-link badge, copy short URL, and detailed analytics.
  - **Profile & Appearance (`/dashboard/profile`):** Two-tab editor with clean Identity, Visibility, Theme, and Custom Background cards, live side-by-side preview, and real-time username availability polling (paid themes, custom backgrounds, and branding removal gated by plan).
  - **Plan & Billing (`/dashboard/billing`):** Current plan hero card with expiry status (`No expiry` for Free, `Lifetime`, or days left), **Redeem Voucher** card (with responsive **Plan Unlocked** perks modal and **Continue** button), tabbed **Included perks | Payment history** (including redeemed voucher history), **Check status** pull-reconciliation on pending orders, printable/PDF invoices (`/dashboard/billing/invoice/<id>`) and voucher receipts (`/dashboard/billing/voucher/<id>`) via zero-hop Next.js rewrites, and available INR upgrades.
  - **Settings (`/dashboard/settings`):** Active device session viewer with per-device revoke & **Sign out all devices**, Change Password form (auto-revoking other devices), and **Danger Zone Soft Delete Account** (shadcn `Dialog` requiring typed `DELETE` + required reason, irreversible warning, recorded in `account_deletion_events`, revokes all sessions, purges caches, and sends an async confirmation email).
- **SEO, Social Cards & Performance:** Site-wide and dynamic **theme-aware per-user `1200×630` Open Graph / Twitter cards** (`next/og`), dynamic `/sitemap.xml` and `/robots.txt`, per-page metadata, `next/dynamic` lazy loading for modals/charts/hidden tabs, active-tab-gated SWR analytics queries, native `loading="lazy"` images, customized shadcn/ui v4 (`@base-ui/react`) components, light/dark mode, and `motion` (`motion/react`) animations.

### Admin Portal (`apps/admin`)
- **Isolated Admin Auth & Console:** Separate Next.js app for platform operations.
- **Users Management (`/users`):** Search/filter users, view plan badges, suspend/reactivate with generic `status_reason` (immediately takes bio pages and short links offline and surfaces reason on login), and assign plans with **1m / 6m / 1y / Lifetime / Custom `DatePicker`** presets (`free` clears expiry automatically).
- **Plans & Features (`/plans`):** Tabbed **Plans | Features** catalog UI with full plan CRUD (`ConfirmDialog` safety prompts, INR pricing, public/private/active flags) and feature create/edit dialog.
- **Payments (`/payments`):** Live INR revenue KPI strip, status filters, debounced search (email/invoice/order ID), pagination, one-click **Reconcile** against Razorpay, **Mark refunded** (`ReasonDialog` with revert to Free), and printable invoice viewer (`/payments/invoice/<id>`).
- **Coupons & Vouchers (`/coupons`):** Full RBAC-moderated promo console (**New**, **Edit**, **History**, and instant **Pause / Resume** kill switch) supporting limited-time offers (`DatePicker` with time picker), first-X redemption caps, per-user limits, plan/duration scoping, first-purchase-only rules, percent/fixed INR caps, and voucher redemption audit history (`viewer+` read, `moderator+` pause/resume, `admin`/`super_admin` create/edit).

### TypeScript API SDK (`packages/api-client`)
- Framework-agnostic, `fetch`-based, fully typed SDK reusable across Next.js and React Native.
- Modular structure (`auth`, `billing`, `profile`, `links`, `shortener`, `analytics`, `uploads`, `plans`) with shared Zod form schemas and standardized `snake_case` response types.

### Backend API & Telemetry Worker (`services/backend`)
- **High-Speed Redirect Engine (`/s/:code`, `/l/:linkId`):** `302 Found` redirects with `Cache-Control: no-store`, cache-aside + negative caching, and a bounded 4-worker click telemetry pool (`8192` queue, `100`-event batch pipelining / `100ms` flush).
- **Async Telemetry Worker (`cmd/worker`):** Consumes `bl:v1:stream:clicks` via Redis Streams with `ReadPending` + `XAUTOCLAIM` crash recovery, user-agent/device/bot enrichment, UTF-8 safe truncation, daily rotating HMAC-SHA256 IP hashing (raw IPs are never stored), atomic HyperLogLog unique visitor tracking (`48h` TTL), and transactional writes to PostgreSQL (`click_events`, `daily_link_stats`, `daily_app_stats`). ACKs only after DB commit.
- **S3 / R2 Presigned Uploads (`POST /v1/uploads/presign`):** Direct client-to-object-store PUT uploads for avatars, link thumbnails, and bio backgrounds with MIME/size validation and SSRF-safe asset URL validation (`shared.ValidateAssetURL`).
- **In-Depth Analytics APIs:** Pre-aggregated KPI totals & daily timeseries from `daily_*` tables, plus 9-dimension breakdowns (`referrer`, `device`, `os`, `browser`, `country`, `city`, `utm_source`, `utm_medium`, `utm_campaign`) from `click_events` via bounded `errgroup` concurrency (`SetLimit(3)`), strict query validation, bot filtering, and short-TTL caching. Shortened bio links automatically resolve their attached `short_link_id` in detailed analytics without double-counting overview totals.
- **Dynamic Plans & Entitlements Engine:** DB-driven INR-only `plans`, `features`, and `plan_features` catalog (`free` default with no expiry, `basic`, `pro`, plus custom private plans). Enforced on the backend with atomic PostgreSQL advisory-lock short-link quotas (`pg_advisory_xact_lock`), hard `403 PLAN_UPGRADE_REQUIRED` analytics limits, runtime visual perk masking on public bio pages for expired/downgraded users, and automatic fallback to `free` if an assigned plan becomes inactive. Cached sessions missing `entitlements` self-heal automatically from Postgres without poisoning Redis on transient resolver errors.
- **Pluggable Payment Engine (`internal/adapters/payment/`):** Swappable `Provider` interface & `Registry` (mirroring `oauth.Registry`) with a pure `net/http` **Razorpay** adapter (Orders API, HMAC-SHA256 webhook verification, `FetchOrderStatus`, `email`/`name` prefill) and a dev-only `mock` adapter (disabled in `ENV=production`). Webhook-first settlement (`POST /v1/webhooks/payments/:provider`) uses `FOR UPDATE` row locks, strict idempotency, server-side INR pricing, amount/currency guards, expiry stacking for renewals, sequential `BL-YYYY-00001` invoices (`payment_invoice_seq`), instant Redis session eviction, and async receipt emails.
- **Coupons, Vouchers & Shared HTML Renderer (`internal/shared/htmltemplate/`):** Unified `coupons` + `coupon_redemptions` engine supporting checkout `discount` codes (percent/fixed INR with max cap, min order, plan/duration scope, start/expiry windows, global & per-user limits, `first_purchase_only`, 100%-off atomic settlement) and free plan `voucher` codes (separate from `payments` to keep revenue clean, blocking lower-tier downgrades, stacking renewals). Printable/PDF `BL-YYYY-00001` invoices and `VR-XXXXXXXX` voucher receipts are rendered via a reusable `html/template` + `//go:embed` renderer with auto-escaping and `@media print` styling.
- **Isolated Auth, Admin Backend & Maintenance Worker:** Separate `users`/`sessions` and `admins`/`admin_sessions` tables (`admin` / `super_admin` roles), Argon2id password hashing (concurrency-capped), transactional session revocation, generic `status_reason` moderation (offline bio pages & links + instant Redis purge on suspend), immutable `admin_audit_logs`, modular `internal/bootstrap` wiring, and a generic maintenance worker in `cmd/worker` (running 12h unverified account auto-disable and 15m pending-payment reconciliation/expiry tasks).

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

## Database Schema (19 Migrated Tables via GORM + Atlas)
- `users` (`terms_accepted_at`, `terms_version`, `plan`, `plan_expires_at`, `status_reason`), `profiles`, `sessions`, `oauth_accounts`, `account_deletion_events`
- `features`, `plans`, `plan_features` (INR-only catalog seeded idempotently via Atlas migration)
- `payments` (`invoice_number` via `payment_invoice_seq`, `coupon_code`, `discount_paise`, unique `(provider, provider_order_id)`, `provider_event_id`)
- `coupons`, `coupon_redemptions` (unified promo discount & free plan voucher codes with atomic redemption history)
- `admins` (`must_change_password`), `admin_sessions`, `admin_audit_logs`
- `bio_links` (`is_pinned`, `thumbnail_url`, optional `short_link_id`), `short_links`
- `click_events` (composite indexes on target/time, owner/time, occurred_at), `daily_link_stats`, `daily_app_stats`
- Soft deletes (`deleted_at`) enabled on `users`, `profiles`, `admins`, `plans`, `bio_links`, and `short_links`.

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
- `PAYMENT_PROVIDER`, `RAZORPAY_KEY_ID`, `RAZORPAY_KEY_SECRET`, `RAZORPAY_WEBHOOK_SECRET` — pluggable payment gateway config (live webhook: `https://api.biolynq.in/v1/webhooks/payments/razorpay`)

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

## Production Infrastructure & CI/CD

- **CI (`.github/workflows/ci.yml`):** Runs `Backend Checks` (`go vet` + `go test -race`), `Migration Checks` (`atlas migrate validate`), and `Frontend Checks` (`bun --filter web typecheck`) on every PR to `main`.
- **CD (`.github/workflows/deploy-prod.yml`):** On push/merge to `main` (or manual `workflow_dispatch`):
  1. Builds and pushes `biolynq-api`, `biolynq-worker`, and `biolynq-seed` images to Docker Hub (`latest` + commit SHA).
  2. Validates and applies Atlas migrations (`atlas migrate apply --revisions-schema public`).
  3. Automatically syncs `docker-compose.prod.yml` and `Caddyfile` to the VPS via SCP.
  4. Pulls & restarts `api` and `worker` over SSH and prunes stopped containers/unused images.
  5. Builds `apps/web` with Bun and deploys to Vercel production (`vercel deploy --prebuilt --prod`), while `apps/web/vercel.json` keeps PR previews and disables duplicate Git auto-deploys on `main`.
- **Hardened Local Redis (`docker-compose.prod.yml`):** Isolated strictly on an `internal: true` Docker network (no host/public port), password-protected (`REDIS_PASSWORD`), AOF persistence (`redis_data`), `128mb` cap with `noeviction` (sized for a 1 GB RAM VPS). Optional **RedisInsight** UI lives behind `--profile monitoring`, bound strictly to `127.0.0.1:5540` for SSH-tunnel access.
- **Guarded Production Seed (`cmd/seed`):** When `ENV=production`, refuses default/weak passwords (< 12 chars) and runs on demand via `docker compose -f docker-compose.prod.yml --profile seed run --rm seed`.
- **Async Email & Audit Workers (`cmd/worker`):** Redis Streams (`bl:v1:stream:emails`, `bl:v1:stream:audit`, `bl:v1:stream:clicks`) handle OTP, verification, welcome, password reset/changed, account deletion, account suspension, and admin audit logs asynchronously with `XAUTOCLAIM` crash recovery.

---

## Roadmap
- [x] Auth & isolated Admin Auth (Argon2id, stateful Postgres + Redis sessions, Google OAuth, Email OTP, session management, change password, DB-persisted Terms acceptance, Soft Delete Account with audit trail & async emails)
- [x] Profile Management & Public Bio Page API (14 themes, anime presets, pinned links, thumbnails, custom backgrounds)
- [x] Bio Links & Link Shortener CRUD (inline edit modals, shorten toggle, alias/username polling, batch reorder)
- [x] High-speed Redirect Engine (`/s/:code`, `/l/:linkId`) + batched Redis Stream producer
- [x] Telemetry Worker (`cmd/worker`) with enrichment, GeoIP `.mmdb`, HLL dedupe, rotating IP hash & `XAUTOCLAIM`
- [x] In-depth Analytics (overview, profile page tab, per-link & per-short-link detailed analytics)
- [x] S3 / RustFS presigned uploads & production Cloudflare R2 support
- [x] Modular TypeScript API SDK (`packages/api-client`) & shared Zod schemas
- [x] Creator Frontend (`apps/web`) with shadcn/ui v4, QR share modal, dynamic theme-aware OG/Twitter cards, SEO (`sitemap.xml` / `robots.txt`), and lazy loading
- [x] Trust Center (`/privacy`, `/terms`, `/abuse`), CI/CD with auto Atlas migrations, isolated prod Redis & guarded seed
- [x] Backend test suite covering adapters, config, dberr, email, uploads, middleware, admin auth, shortener, telemetry & soft delete (`go test -race`)
- [x] Dynamic INR-only plan & feature-gating foundation (`free` / `basic` / `pro` + custom plans), entitlement enforcement, `/pricing`, and `/dashboard/billing`
- [x] Admin Dashboard UI (`apps/admin`) with `/users` moderation, plan assignment presets, and `/plans` + Features catalog CRUD
- [x] Generic maintenance worker (`cmd/worker`) with 12h unverified account auto-disable and 15m pending-payment reconciliation tasks
- [x] Live Razorpay INR billing (`internal/adapters/payment/`), webhook-first upgrades, sequential invoices, `/pricing` checkout, redesigned `/dashboard/billing`, and Admin `/payments` console
- [x] Coupons & Plan Vouchers (`/checkout`, voucher perks modal & history, `VR-XXXXXXXX` receipts, shared `htmltemplate` renderer, and RBAC-moderated Admin `/coupons` console)
- [ ] Custom Domains, Custom Bio Forms, Section Headers / Featured Spotlight Card, Link Scheduling & Password-Protected Short Links
- [ ] Bento Grid layout mode, One-Click Linktree Importer, Mobile Deep-Linking, and `/metrics` endpoint

---

## Contributing

Contributions are welcome! Please read **[CONTRIBUTING.md](./CONTRIBUTING.md)** for the repository layout, API conventions, database migration rules, and PR checklist.
