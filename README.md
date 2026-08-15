# BringItBack — Backend

Go + PostgreSQL (via GORM) REST API for BringItBack. Implements the data
model and endpoints described in the product plan: auth, tag registration,
the public finder-facing lookup/contact/found-report flow, and the owner's
tag management dashboard.

## Stack

- **Go** with [Gin](https://github.com/gin-gonic/gin) for routing/HTTP
- **GORM** + `gorm.io/driver/postgres` for the database layer
- **PostgreSQL** — the only datastore. No Redis, no queues, no
  microservices — this product's traffic pattern (tags are hit when
  something is lost/found, not continuously) doesn't need them yet. See
  the product plan's "future-ready architecture" section for what to add
  later, and only when there's a real requirement.

## Getting started

Requires Go 1.22+ and a PostgreSQL instance (or Docker).

### Option A — Docker Compose (Postgres + API together)

```bash
cp .env.example .env   # only needed if you want to run `go run` outside compose too
docker compose up --build
```

The API will be available at `http://localhost:8080`.

### Option B — local Go toolchain against a local/remote Postgres

```bash
cp .env.example .env
# edit .env — at minimum set DATABASE_URL and JWT_SECRET
go mod tidy      # fetches dependencies — requires network access
go run ./cmd/server
```

On startup the server auto-migrates the schema (creates tables if they
don't exist) — no separate migration step needed for this stage of the
project. See `internal/database/database.go` for when to graduate to a
real migration tool.

> **Note:** This code was written in a sandboxed environment without
> network access, so `go mod tidy` / `go build` could not be run here to
> verify it compiles. Everything was written and cross-checked by hand —
> run `go build ./...` locally as your first step.

## Project structure

```
cmd/server/          main.go — wires everything together, starts the server
internal/
  config/             environment-variable driven configuration
  database/           GORM connection + auto-migration
  models/             User, Tag, TagScanEvent, TagContactRequest, Notification
  idgen/               cryptographically random public tag ID generator
  auth/               password hashing, JWT sessions, signup/login/logout/me
  tags/                the core domain: public lookup, registration,
                       owner CRUD, lost mode, scan/contact/found-report
  notifications/       durable in-app notification records
  middleware/          auth guard, rate limiting, CORS, security headers,
                       logging, panic recovery
  routes/              maps HTTP verbs + paths to handlers
```

`internal/` is a Go convention that makes these packages unimportable from
outside this module — appropriate here since this is a single deployable
service, not a shared library.

## API reference

All routes are under `/api`. Public routes need no authentication; owner
routes require a valid session cookie (set automatically by
signup/login).

### Auth

| Method | Path | Notes |
|---|---|---|
| POST | `/api/auth/signup` | `{ name, email, password, confirmPassword }` |
| POST | `/api/auth/login` | `{ email, password }` |
| POST | `/api/auth/logout` | Clears the session cookie |
| GET | `/api/auth/me` | Current user, requires session |

### Tags — public (no account required)

| Method | Path | Notes |
|---|---|---|
| GET | `/api/tags/:tag_id` | Public tag profile, privacy-filtered |
| POST | `/api/tags/:tag_id/scan` | Logs a scan event |
| POST | `/api/tags/:tag_id/contact` | `{ method, message? }` — method is `call`, `whatsapp`, or `anonymous_message` |
| POST | `/api/tags/:tag_id/found-report` | `{ location?, note? }` |

### Tags — owner (session required)

| Method | Path | Notes |
|---|---|---|
| POST | `/api/tags/:tag_id/register` | Claims an unregistered tag ID |
| GET | `/api/my/tags` | List the signed-in user's tags |
| GET | `/api/my/tags/:tag_id` | Full tag detail, ownership-checked |
| PUT | `/api/my/tags/:tag_id` | Update details/privacy/contact info |
| DELETE | `/api/my/tags/:tag_id` | Disables the tag (soft — see `SECURITY.md`) |
| POST | `/api/my/tags/:tag_id/lost` | Turns lost mode on |
| POST | `/api/my/tags/:tag_id/found` | Turns lost mode off |
| GET | `/api/my/tags/:tag_id/scans` | Scan activity for the management page |
| POST | `/api/admin/tags/new-id` | Mints a fresh unclaimed tag ID (for batch-printing physical tags — gate behind an admin role before exposing further) |

## Connecting the frontend

The Next.js frontend currently reads from `lib/mock-data.ts` /
`lib/auth.ts`. To wire it up to this API:

1. Point `fetch` calls at `NEXT_PUBLIC_API_URL` (e.g.
   `http://localhost:8080/api`), with `credentials: 'include'` so the
   session cookie is sent.
2. Set `ALLOWED_ORIGINS` here to the frontend's origin
   (`http://localhost:3000` in development).
3. Replace the mocked functions in `lib/mock-data.ts` and `lib/auth.ts`
   one at a time — each has a comment noting exactly which endpoint it
   should call.

## Security

See `SECURITY.md` for a full rundown of how each requirement from the
product plan (rate limiting, tag enumeration protection, ownership
validation, data minimization, etc.) is implemented.
