# Contributing to BioLynq

Thanks for contributing to **BioLynq**! This guide covers the project structure, coding conventions, local workflow, and verification steps.

---

## Getting Started

1. **Fork & clone** the repository, then create a feature branch from `main`:
   ```bash
   git checkout -b feat/your-feature-name
   ```
2. **Configure environment variables:**
   ```bash
   cp .env.example .env
   ```
3. **Start backend & infrastructure in Docker** (PostgreSQL, Redis, RustFS S3 storage, Go API, Telemetry Worker):
   ```bash
   docker compose up -d
   make db-apply
   make seed-admin
   ```
4. **Install dependencies & start the web app locally:**
   ```bash
   bun install
   bun run dev
   ```

- Web App: `http://localhost:3000`
- Go API: `http://localhost:8080`
- RustFS S3 API / Console: `http://localhost:9000` / `http://localhost:9001`

---

## Repository Layout

- `apps/web/` — Next.js 16 creator studio & public bio pages (feature-first under `features/`).
- `apps/admin/` — Separate Next.js admin portal app (`:3001`).
- `packages/api-client/` — Framework-agnostic TypeScript SDK & shared Zod form schemas.
- `packages/ui/` — Shared, customized shadcn/ui v4 (`@base-ui/react`) components.
- `services/backend/` — Go 1.26 + Fiber v2 backend (outside `apps/`):
  - `cmd/api`, `cmd/worker`, `cmd/seed` — composition roots.
  - `internal/adapters/` — HTTP (`handler/`, `middleware/`, `router/`), Redis cache, Redis Streams, S3 storage.
  - `internal/models/` — GORM models (source of truth for Atlas migrations).
  - `internal/repository/` & `internal/services/` — module-based data access & business logic.
  - `tests/` — unit tests mirroring `internal/`.
- `infra/atlas/` — Atlas config & versioned SQL migrations.

---

## Coding Conventions

### Backend (`services/backend`)
- **API responses:** Always use the unified envelope (`utils.OK`, `utils.Created`, `utils.FailMessage`) with **`snake_case`** JSON field names.
- **Database migrations:** Never call `AutoMigrate()`. Update models in `internal/models/`, then generate and verify a versioned Atlas migration:
  ```bash
  make db-diff name=<descriptive_name>
  make db-apply
  make db-validate
  ```
- **Security:** Keep secrets/hashes off JSON responses, validate user-supplied URLs via `shared.ValidateTargetURL` / `shared.ValidateAssetURL`, and scope every user mutation by `user_id`.
- **Errors & DTOs:** Reuse service input structs (e.g., `authsvc.LoginInput`) in handlers when validation matches, and gate `err.Error()` responses behind domain sentinel errors only.

### Frontend & SDK (`apps/web`, `packages/api-client`, `packages/ui`)
- **Imports:** Keep TypeScript imports extensionless.
- **Validation & state:** Put shared Zod form schemas in `packages/api-client/src/modules/*/*.schemas.ts`. Use React Hook Form + Zod for forms, SWR for data fetching, and Zustand for global state.
- **UI & animations:** Reuse components from `@workspace/ui/components/*` and `apps/web/components/ui/*`. Use `motion` (`motion/react`), never `framer-motion`.
- **Tailwind CSS v4:** Use canonical classes only (e.g., `bg-linear-to-*`, `w-md`, `min-h-140`).
- **Performance:** Lazy-load heavy charts, modals, and hidden tab panels with `next/dynamic`, and add `loading="lazy" decoding="async"` on non-hero images.
- **React cleanup:** Always clear timers/listeners inside `useEffect` cleanups (reuse `useCopyToClipboard` and `useDebouncedValue`).

---

## Verification Checklist

Run these before opening a pull request:

```bash
# Backend
cd services/backend && go vet ./... && go test -count=1 ./...

# TypeScript packages & apps
./node_modules/.bin/tsc -p packages/api-client/tsconfig.json --noEmit
./node_modules/.bin/tsc -p packages/ui/tsconfig.json --noEmit
./node_modules/.bin/tsc -p apps/web/tsconfig.json --noEmit
./node_modules/.bin/tsc -p apps/admin/tsconfig.json --noEmit

# Production build
cd apps/web && ./node_modules/.bin/next build
```

---

## Commit & Pull Request Guidelines

- Follow **Conventional Commits**:
  - `feat(web): ...`, `feat(backend): ...`, `feat(api-client): ...`, `feat(ui): ...`
  - `fix(...)`, `refactor(...)`, `style(...)`, `docs(...)`, `chore(...)`
- Keep commits small, focused, and in logical sequence.
- Never commit `.env` files, secrets, or local build artifacts.
- Open a PR describing **what changed**, **why**, and **how it was verified** (include screenshots for UI changes).
