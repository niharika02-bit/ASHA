# Project Asha Go API

The Go service is the operational trust boundary for the Project Asha hackathon build.

It owns the backend rules that should not be delegated to React:

- case lifecycle state transitions,
- role authorization,
- family case ownership,
- public/partner case eligibility,
- precise-location redaction,
- consent enforcement,
- private media validation/storage with purpose metadata,
- exact-asset retry/duplicate suppression,
- AI service orchestration,
- candidate persistence,
- transactional human review state,
- corroborated sighting verification,
- volunteer updates,
- family-safe updates,
- operational activity,
- audit events,
- demo scenario state,
- PostgreSQL persistence.

## Run with PostgreSQL

```bash
DATABASE_URL='postgres://asha:asha@localhost:5432/asha?sslmode=disable' \
AI_SERVICE_URL='http://localhost:8000' \
ALLOWED_ORIGIN='http://localhost:3000' \
go run ./cmd/server
```

On startup the service:

1. opens PostgreSQL,
2. pings it,
3. applies the embedded idempotent schema,
4. applies ownership/backfill compatibility statements,
5. seeds the synthetic dataset if the database is empty.

## Run with memory store

```bash
USE_MEMORY_STORE=true \
AI_SERVICE_URL='http://localhost:8000' \
go run ./cmd/server
```

Memory mode is useful for service development and unit tests. It is not persistent.

## Configuration

```text
PORT=8080
DATABASE_URL=postgres://...
AI_SERVICE_URL=http://localhost:8000
ALLOWED_ORIGIN=http://localhost:3000
DEMO_MODE=true
USE_MEMORY_STORE=false
ALLOW_MEMORY_FALLBACK=true
REQUEST_TIMEOUT=4s
MEDIA_DIR=./data/uploads
MAX_UPLOAD_BYTES=10485760
```

For the Docker full stack, `ALLOW_MEMORY_FALLBACK=false` is recommended so a broken database is visible rather than silently replaced by ephemeral storage.

## Health endpoints

```text
GET /health
GET /ready
GET /api/v1/meta
```

`/ready` checks repository connectivity and reports AI status.

## Demo identity

The hackathon frontend sends:

```text
X-Asha-Role
X-Asha-User
```

This is intentionally **not authentication**. It is a test transport for server-side authorization behavior.

Before any real deployment, replace it with trusted authentication/session validation and organization/case policy checks.

## Family ownership

Cases carry an internal `owner_user_id` which is not serialized publicly.

Family-only access checks both:

```text
role == Family
AND
case.owner_user_id == identity.user_id
```

This prevents one family demo identity from reading another family's updates or consent merely by knowing a case ID.

## Human review workflow

Match candidate:

```text
unverified → plausible | rejected
```

A plausible review updates the match and sighting state together in a PostgreSQL transaction.

A sighting then requires a separate Police action:

```text
plausible → verified
```

Endpoint:

```text
POST /api/v1/sightings/:id/verify
```

This distinction is intentional. Asha does not expose an `AI confirmed identity` action.

## Duplicate retry suppression

The sighting workflow checks whether an explicitly uploaded private `assetId` has already been used by a non-duplicate sighting. A second submission is stored as `state=duplicate` with `duplicateOf=<original id>` and exits before candidate ranking. The suppression is auditable.

This is retry/double-submit protection only. It does not claim to detect cropped, recompressed or visually similar images.

## Private media purpose enforcement

Uploaded files have private sidecar metadata. `reference` uploads may be attached to case registration; `sighting` uploads may be attached to sightings. The backend validates the asset and purpose rather than trusting a client-supplied ID.

## Testing

```bash
go test ./...
```

From the repository root, after the full stack is running:

```bash
make smoke
```

The smoke test exercises the HTTP contract end-to-end.

## Important files

```text
internal/api/router.go             HTTP boundary / authorization / redaction
internal/service/app.go            workflow/business rules
internal/repository/repository.go  storage interface
internal/repository/postgres.go    persistent implementation
internal/repository/memory.go      deterministic in-memory implementation
internal/repository/schema.sql     embedded idempotent schema
internal/service/ai_client.go      FastAPI client and graceful fallback
internal/service/media_store.go    private local media storage
migrations/                        schema snapshots/hardening changes
API.md                             endpoint reference
```
