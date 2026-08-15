# Security notes

Quick reference for how this backend satisfies the security requirements
in the product plan. Not exhaustive — read the code, this is a map, not a
substitute.

## Transport & headers
- Intended to run behind HTTPS in production (terminate TLS at the load
  balancer / platform; the Go process itself speaks plain HTTP).
- `middleware.SecurityHeaders` sets `X-Content-Type-Options`,
  `X-Frame-Options`, a strict `Content-Security-Policy`, and related
  hardening headers on every response.
- `middleware.CORS` only allows credentialed requests from explicitly
  configured origins (`ALLOWED_ORIGINS`) — no wildcard + credentials.

## Authentication
- Passwords are hashed with bcrypt (`internal/auth/password.go`), never
  stored or logged in plaintext.
- Sessions are signed JWTs (`internal/auth/jwt.go`) carried in an
  `httpOnly`, `SameSite=Lax` cookie (`internal/auth/cookie.go`) — never
  exposed to frontend JavaScript, which mitigates token theft via XSS.
- `COOKIE_SECURE=true` should be set in any environment served over HTTPS.

## Authorization
- Every `/api/my/tags/*` handler resolves the authenticated user from the
  session (`middleware.RequireAuth`) and re-checks tag ownership in the
  service layer (`tags.Service.findOwnedTag`) before reading or writing
  anything — never trusts a tag ID in the URL alone.
- A tag that exists but belongs to someone else returns the same 404 as a
  tag that doesn't exist at all, so probing tag IDs can't be used to learn
  what exists in the system.

## Tag enumeration protection
- Public tag IDs (`internal/idgen`) are 14 random characters from a
  32-character alphabet — on the order of 2^70 possible values — generated
  with `crypto/rand`, never sequential database IDs.
- Public tag responses (`tags.PublicTagResponse`) only ever include what
  the owner's privacy settings explicitly allow; the underlying database
  ID, owner ID, email, and password hash are never serialized to a public
  route under any circumstance.

## Rate limiting
- `middleware.RateLimiter` applies a per-IP token bucket to every
  cheap-to-abuse public endpoint: tag lookup, scan, contact, found-report,
  login, and signup. In-memory and single-instance by design (see the
  comment in `internal/middleware/ratelimit.go`) — swap for a
  Redis-backed limiter only if/when the service is scaled horizontally.

## Input validation & injection protection
- All request bodies are bound and validated via struct tags
  (`binding:"required,email,max=..."` etc.) before touching the database.
- All database access goes through GORM's parameterized queries — no
  string-concatenated SQL anywhere in the codebase.

## Data minimization
- The finder never needs an account and the API never asks for one.
- `TagScanEvent` and `TagContactRequest` store only what's necessary
  (event type, timestamp, optional voluntary location/message/user-agent)
  — no finder IP, device fingerprint, or contact info is ever captured.

## Panics & error messages
- `middleware.Recovery` converts any panic into a generic 500 instead of
  crashing the process or leaking a stack trace.
- Error responses are deliberately generic ("Something went wrong. Please
  try again.") for anything that isn't a validated, expected condition —
  internal error detail is only ever written to server logs.
