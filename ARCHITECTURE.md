# Project Asha — Architecture

## AI-Assisted Missing Person Search & Response Network

This document explains how the current hackathon system is structured, what security/privacy decisions are enforced by the backend, how data moves across services, and how the prototype can evolve without replacing its core product model.

The central architectural principle is:

> **The frontend presents information. The Go API decides access and workflow. The AI service suggests. Authorized humans decide.**

---

# 1. System context

Project Asha is not intended to become a second national missing-person database. It is designed as a response coordination layer around verified missing-person information.

Conceptually:

```text
Missing-person record / verified case
                ↓
        targeted response context
                ↓
       citizen / partner signals
                ↓
     quality + candidate triage
                ↓
        authorized human review
                ↓
      verified operational lead
                ↓
      search / responder action
                ↓
       privacy-safe family update
                ↓
             closure
```

The architecture keeps those responsibilities separate so the product can later integrate with external government or partner systems instead of replacing them.

---

# 2. Current deployment topology

The Docker development stack contains four services plus two persistent volumes.

```text
┌─────────────────────────────────────────────────────────────────┐
│                        User Browser                             │
│                                                                 │
│  Citizen | Family | Police | NGO | Hospital                     │
└──────────────────────────────┬──────────────────────────────────┘
                               │ HTTP
                               ▼
┌─────────────────────────────────────────────────────────────────┐
│ Next.js / React frontend                                      │
│ localhost:3000                                                 │
│                                                                 │
│ - UI state                                                     │
│ - role switcher                                                │
│ - map visualization                                            │
│ - API abstraction                                              │
│ - demo controller                                              │
└──────────────────────────────┬──────────────────────────────────┘
                               │ REST / JSON / multipart
                               ▼
┌─────────────────────────────────────────────────────────────────┐
│ Go Operational API                                             │
│ localhost:8080                                                 │
│                                                                 │
│ TRUST BOUNDARY                                                  │
│ - role checks                                                  │
│ - record ownership checks                                      │
│ - consent checks                                               │
│ - field redaction                                              │
│ - workflow/state transitions                                   │
│ - media acceptance                                             │
│ - AI orchestration                                             │
│ - audit / timeline / notifications                             │
└───────────────┬─────────────────────────────┬───────────────────┘
                │                             │
                │ SQL                         │ HTTP
                ▼                             ▼
┌───────────────────────────┐     ┌───────────────────────────────┐
│ PostgreSQL 16             │     │ Python / FastAPI AI service   │
│ localhost:5432            │     │ localhost:8000                │
│                           │     │                               │
│ - cases                   │     │ - quality contract            │
│ - consent                 │     │ - candidate-ranking contract  │
│ - sightings               │     │ - explainability factors      │
│ - matches                 │     │ - deterministic demo output   │
│ - timelines               │     │                               │
│ - audit                   │     │ NO autonomous identification  │
│ - demo state              │     │                               │
└───────────────────────────┘     └───────────────────────────────┘
                │
                │ local Docker volume
                ▼
┌───────────────────────────┐
│ Private media volume      │
│ /data/uploads             │
│                           │
│ No public static route    │
└───────────────────────────┘
```

Docker volumes:

```text
asha_postgres
asha_media
```

---

# 3. Frontend architecture

## Technology

```text
Next.js 15
React 19
TypeScript
Framer Motion
Lucide
Zustand
Recharts
CSS design system
```

The current visual map is a custom hackathon geographic visualization. A future deployment can replace it with Mapbox/React Map GL without changing the API domain model.

## Main directories

```text
app/          Next.js App Router pages
components/   page-level and reusable product UI
services/     API client
hooks/        API resource lifecycle / fallback handling
lib/          Zustand role/demo state and utilities
types/        TypeScript API/domain contracts
data/         typed synthetic visual fallback data
```

## API abstraction

All connected screens should call:

```text
services/api.ts
```

instead of embedding `fetch()` calls throughout components.

The API client is responsible for:

- API root configuration,
- demo identity headers,
- multipart upload handling,
- JSON parsing,
- normalized error objects,
- request timeout behavior.

This means the frontend can later move from the hackathon header identity to bearer/session authentication in one concentrated layer.

## Fallback behavior

`useApiResource()` supports a visual fallback dataset if the backend is not reachable.

This is useful for hackathon resilience, but the UI explicitly labels fallback mode.

Authorization errors are treated differently from network failures:

```text
403 from backend
→ connected = true
→ forbidden = true
→ do not pretend backend is offline
```

That distinction is important. A permission denial is a successful security decision, not a connectivity error.

---

# 4. Go API architecture

## Technology

```text
Go 1.23
gin-gonic/gin
pgx/v5
```

## Directory layout

```text
backend-go/
├── cmd/server/main.go
│
├── internal/api/
│   ├── router.go
│   └── router_test.go
│
├── internal/config/
│   └── config.go
│
├── internal/models/
│   └── models.go
│
├── internal/repository/
│   ├── repository.go
│   ├── memory.go
│   ├── postgres.go
│   └── schema.sql
│
├── internal/service/
│   ├── app.go
│   ├── app_test.go
│   ├── ai_client.go
│   └── media_store.go
│
└── migrations/
    └── 001_init.sql
```

## Layer responsibilities

### `internal/api`

HTTP boundary.

Responsibilities:

- route registration,
- request identity extraction,
- role checks,
- family ownership checks,
- public/partner visibility checks,
- output redaction,
- request validation,
- HTTP status/error mapping,
- CORS,
- request IDs,
- security-oriented response headers.

The API layer should not contain business workflow decisions that belong in `service.App`.

### `internal/service`

Application/workflow layer.

Responsibilities:

- case creation,
- state transition rules,
- sighting processing,
- AI orchestration,
- match creation,
- human review,
- sighting verification,
- audit/timeline/family side effects,
- safe closure behavior,
- demo progression.

### `internal/repository`

Persistence abstraction.

Both implementations satisfy the same `Store` interface:

```text
MemoryStore
PostgresStore
```

This makes service tests fast and lets local developers run without PostgreSQL if needed.

### `internal/models`

Domain/transport structures shared across the API/service/repository layers.

---

# 5. Repository abstraction

The `repository.Store` interface exposes domain operations rather than arbitrary SQL.

Examples:

```text
ListCases
GetCase
CreateCase
UpdateCaseStatus
GetConsent
UpsertConsent
CreateSighting
UpdateSightingState
CreateMatch
ReviewMatch
RemoveMatchesForCase
CreateAudit
CreateTimelineEvent
CreateFamilyUpdate
GetDemoState
ResetDemo
```

The service layer does not know whether those operations are backed by an in-memory map or PostgreSQL.

This is particularly useful for:

- deterministic tests,
- hackathon demo resilience,
- future repository migrations.

---

# 6. PostgreSQL schema

## `cases`

Stores case-level operational state.

Important fields:

```text
id
owner_user_id
name
age
status
risk
last_seen_at
last_seen_lat
last_seen_lng
last_seen_label
clothing
height
medical
identifiers JSONB
reference_asset_ids JSONB
image_tone
created_at
updated_at
```

`owner_user_id` is not returned in the JSON case payload. It exists for backend record-level family authorization.

## `consent_records`

One record per case:

```text
public_profile
facial_matching
local_alerts
partner_sharing
```

Consent is intentionally independent from case state.

## `sightings`

Stores precise report data.

Important fields:

```text
case_id nullable
lat
lng
location_label
state
notes
direction
image_quality
precise_restricted
asset_id
duplicate_of nullable
```

The API redacts/approximates this data based on role.

### Duplicate suppression boundary

The current backend implements **exact-asset retry suppression**. Before quality analysis/candidate ranking, a sighting with an explicit asset ID is compared with existing non-duplicate sightings. If the same private asset has already been submitted, Asha stores the retry as:

```text
state = duplicate
duplicate_of = original sighting id
```

and exits before the AI candidate call. An activity event and audit event explain the suppression. This protects the queue from double-submits while preserving an evidence trail.

This does **not** detect visually similar but byte/asset-distinct images. Perceptual hashing or embedding-based duplicate detection belongs behind an evaluated future decision-support component.

## `match_candidates`

Stores AI-assisted review candidates.

Important fields:

```text
sighting_id
case_id
similarity
image_quality
time_relevance
distance_plausibility
duplicate_risk
lead_score
state
reasons JSONB
human_reviewer_id
reviewed_at
```

Candidate state is not identity state.

## Other tables

```text
organizations
volunteer_tasks
activity_events
notifications
family_updates
timeline_events
audit_events
demo_state
```

---

# 7. Schema bootstrap and migrations

For hackathon usability, `PostgresStore` embeds and applies:

```text
internal/repository/schema.sql
```

on startup.

The statements use `CREATE TABLE IF NOT EXISTS` and compatible `ALTER TABLE ... ADD COLUMN IF NOT EXISTS` operations.

A mirrored migration file is available at:

```text
backend-go/migrations/001_init.sql
```

## Why this is acceptable for the hackathon

It eliminates a manual migration step and makes Docker startup deterministic.

## Production evolution

Replace automatic application startup migration with a migration system such as:

- goose,
- golang-migrate,
- Atlas,
- Liquibase/Flyway if organization-standard.

Migration execution should become a deployment step, not ordinary API startup behavior.

---

# 8. Demo identity and authorization

## Current hackathon identity transport

```text
X-Asha-Role
X-Asha-User
```

Valid roles:

```text
Citizen
Family
Police
NGO
Hospital
```

This is intentionally simple and must not be mistaken for real authentication.

## Authorization layers

### Route role authorization

Examples:

```text
/matches        Police only
/audit          Police only
/dashboard      Police / NGO
/sightings GET  Police / NGO
```

### Record-level authorization

Family is not authorized solely because the role says `Family`.

For a Family case read:

```text
case.owner_user_id == identity.user_id
```

must also be true.

### Consent visibility

Citizen:

```text
consent.public_profile == true
```

Hospital:

```text
consent.partner_sharing == true
```

### Field redaction

A role can have permission to read a case while still receiving a reduced representation.

Examples:

- approximate coordinates,
- no media asset IDs,
- no medical data for public users,
- no identifiers for Citizen/Hospital,
- no notes/assets on non-Police sightings.

---

# 9. Role/data policy matrix

This matrix describes the current prototype's intended server behavior.

| Data / action | Citizen | Family | Police | NGO | Hospital |
|---|---:|---:|---:|---:|---:|
| Public-consented cases | yes | own case | yes | yes | partner-shared only |
| Exact case coordinates | no | approximate | yes | approximate | approximate |
| Medical / identifiers | no | limited case data | yes | limited | no |
| Submit sighting | yes | yes | yes | yes | no |
| Precise sightings | no | no | yes | redacted | no |
| Match queue | no | no | yes | no | no |
| Review match | no | no | yes | no | no |
| Verify sighting | no | no | yes | no | no |
| Case status mutation | no | no | yes | no | no |
| Family updates | no | own case | yes | no | no |
| Volunteer tasks | public-safe | no | yes | yes | no |
| Audit log | no | no | yes | no | no |
| Analytics | no | no | yes | yes | no |
| Demo controls | no | no | yes | yes | no |

The exact matrix should be revisited with legal/product stakeholders before real deployment.

---

# 10. Case workflow state machine

Current states:

```text
                 ┌─────────────┐
                 │ under-review│
                 └──────┬──────┘
                        │ Police verification
                        ▼
                  ┌──────────┐
                  │ verified │
                  └────┬─────┘
                       │ activate search
                       ▼
                ┌──────────────┐
                │ active-search│
                └─────┬────────┘
                      │ close safely
                      ▼
                   ┌────────┐
                   │resolved│
                   └────────┘
```

The service also allows:

```text
active-search -> verified
```

for deactivation without closure.

Invalid transitions are rejected.

HTTP translates a workflow conflict to:

```text
409 Conflict
code: invalid_case_transition
```

Resolved cases do not silently reactivate.

---

# 11. Sighting → candidate → verification sequence

## Sequence

```text
Citizen UI
   │
   │ POST /media
   ▼
Go API
   │ save opaque asset
   ▼
Private media store

Citizen UI
   │
   │ POST /sightings
   ▼
Go API
   │
   ├─ validate case visibility for Citizen
   ├─ validate media asset exists
   ├─ store precise sighting
   ├─ create activity
   ├─ create notification
   ├─ create audit event
   │
   ├────────── POST /v1/quality ──────────► AI service
   │                                          │
   │◄──────── usability + quality ────────────┘
   │
   ├──────── POST /v1/candidates ─────────► AI service
   │                                          │
   │◄──── candidate ranking + factors ────────┘
   │
   ├─ ensure candidate case is active
   ├─ ensure facialMatching consent = true
   ├─ store candidate
   └─ create responder-only timeline event
```

Citizen response:

```text
sighting acknowledgement only
```

Police response may include whether a candidate was generated.

---

# 12. AI failure behavior

The Go service has a bounded HTTP client timeout.

If the AI service cannot provide quality output:

```text
fallbackQuality()
```

is used for the hackathon flow.

If candidate generation fails:

```text
fallbackCandidate()
```

can produce deterministic decision-support output.

The API readiness endpoint reports:

```text
aiService = degraded-fallback
```

instead of falsely reporting the AI service as healthy.

## Production recommendation

Do not simply preserve this exact fallback policy for real data.

A real deployment should define:

- synchronous vs asynchronous inference,
- retry policy,
- circuit breaker,
- queue/dead-letter handling,
- timeout budgets,
- model-version pinning,
- inference audit metadata,
- safe degraded-state UI,
- thresholds that require calibrated governance.

---

# 13. AI service contract

The current FastAPI service intentionally performs deterministic scoring.

## Quality endpoint

```text
POST /v1/quality
```

Returns:

```text
usable
face_detected
image_quality
warnings
note
```

## Candidate endpoint

```text
POST /v1/candidates
```

Returns:

```text
output_type: candidate_ranking_not_identification
human_verification_required: true
candidates[]
```

Each candidate includes factors such as:

```text
visual_similarity
recency
geographic_plausibility
image_quality
duplicate_check
```

The Go service converts those factors into user-facing explainability labels.

---

# 14. Why the AI is a separate service

Separating ML from the operational API provides several benefits.

## Deployment independence

A future model can scale on different compute than the Go API.

## Governance isolation

The model endpoint can have its own:

- model registry,
- evaluation suite,
- threshold configuration,
- access controls,
- bias monitoring,
- audit metadata,
- release process.

## API stability

The frontend and Go service should not need to know which model library/framework is used internally.

## Safer replacement

The deterministic hackathon service can be replaced with a governed model without changing the entire product architecture.

---

# 15. Human review state model

The product deliberately separates three ideas:

```text
candidate generated
lead plausible
sighting verified
```

## Candidate generated

AI output exists. No human conclusion.

## Plausible

An authorized reviewer has determined the candidate is worth further investigation.

This is not final identity confirmation.

## Verified sighting

A plausible sighting has passed an additional authorized corroboration action.

The API requires:

```text
sighting.state == plausible
```

before the Police verification endpoint can move it to `verified`.

---

# 16. Auditability

Mutations create audit events where appropriate.

Examples:

```text
media.upload
case.create
consent.update
sighting.submit
match.candidate.suppressed
match.review.plausible
match.review.rejected
sighting.verify
case.status.verified
case.status.active-search
case.status.resolved
volunteer.assignment.update
```

Each event contains:

```text
actor_id
actor_role
action
entity
entity_id
detail
created_at
```

## Current limitation

The audit table is ordinary application-writeable PostgreSQL data.

Production should move toward tamper-evident/append-only audit controls with restricted write paths and independent retention.

---

# 17. Family-safe event design

Asha has separate concepts for:

```text
operational timeline events
family updates
```

Operational timeline events can be marked:

```text
visibility = responder
visibility = family
```

Family reads receive only safe events.

`family_updates` contains simplified progress messages that are intentionally disconnected from raw candidate scores or exact citizen locations.

This separation is preferable to trying to redact a single giant investigation log at render time.

---

# 18. Media architecture

## Current hackathon implementation

The Go API accepts multipart uploads.

It:

1. enforces maximum upload size,
2. MIME-sniffs initial bytes,
3. accepts JPEG/PNG/WebP,
4. generates a random opaque asset ID,
5. writes a private filesystem file,
6. returns metadata only.

Files are not served from a public route.

Permissions are created conservatively for a local service volume.

## Future architecture

Replace local storage with:

```text
client
  ↓ upload request
API authorization
  ↓
private object store
  ↓
malware / content pipeline
  ↓
AI service through signed internal access
```

Recommended capabilities:

- server-side encryption/KMS,
- short-lived signed access,
- tenant/case prefix isolation,
- lifecycle retention,
- deletion tombstones,
- backup policy compatible with deletion obligations,
- image metadata stripping where appropriate.

---

# 19. Request tracing and HTTP safety

The Go API adds a request identifier:

```text
X-Request-ID
```

A caller can send one; otherwise the API creates one.

Responses also include protective defaults such as:

```text
X-Content-Type-Options: nosniff
Referrer-Policy: no-referrer
Cache-Control: no-store
```

CORS only permits the configured frontend origin in the hackathon configuration.

## Production evolution

Use a reverse proxy/API gateway for:

- TLS,
- HSTS,
- request-size policy,
- rate limiting,
- abuse controls,
- bot controls where relevant,
- WAF,
- structured access logs,
- distributed trace headers.

---

# 20. Health model

## `/health`

Liveness.

Answers whether the Go process is alive.

It does not promise PostgreSQL or AI are usable.

## `/ready`

Readiness.

Checks:

- repository/database,
- AI service.

Database unavailable:

```text
HTTP 503
status = not-ready
```

AI unavailable:

```text
HTTP 200
status = ready
aiService = degraded-fallback
```

because the hackathon API has a deterministic AI fallback.

## `/api/v1/meta`

Documents runtime intent including:

```text
identityMode
aiMode
humanVerificationRequired
```

This endpoint is useful for debugging and transparency during judging.

---

# 21. Demo engine architecture

The demo is not only a frontend timer.

`demo_state` is persisted by the repository.

State:

```text
step
running
updated_at
message
```

Endpoints:

```text
GET  /api/v1/demo/state
POST /api/v1/demo/advance
POST /api/v1/demo/reset
```

## Advance

Each step can write real application events such as:

- activity event,
- notification,
- match review,
- volunteer assignment,
- family update.

## Reset

Memory mode rebuilds the seed state.

PostgreSQL mode truncates the hackathon operational tables and reseeds the deterministic synthetic dataset.

The frontend now synchronizes its Demo Scenario state with the API when connected.

---

# 22. Failure and fallback modes

## Frontend cannot reach API

UI uses typed synthetic fallback data and labels it as fallback.

Mutations cannot persist.

## API cannot reach PostgreSQL

### Docker configuration

```text
ALLOW_MEMORY_FALLBACK=false
```

The API fails readiness/start behavior instead of hiding the problem.

### local development default

Memory fallback can be enabled for convenience.

## API cannot reach AI

The API reports degraded AI and uses deterministic hackathon fallback output.

## Media storage unavailable

Upload endpoint returns service-unavailable/error rather than pretending the upload succeeded.

---

# 23. Synthetic seed model

The backend seeds fictional demo data.

Primary case:

```text
Ananya Mehra
MP-2026-04831
active-search
high risk
Connaught Place, New Delhi
```

The seed includes:

- 5 missing-person cases,
- ~10 sightings,
- 5 candidate matches,
- 10 volunteer tasks,
- 5 organizations,
- activity events,
- notifications,
- family updates,
- timelines,
- audit events.

Recent sighting timestamps are generated relative to service startup so dashboard recency metrics remain useful during a demo.

---

# 24. Frontend/backend contract details

TypeScript types are defined in:

```text
types/index.ts
```

Go models are defined in:

```text
backend-go/internal/models/models.go
```

They are manually synchronized in the hackathon repo.

## Future improvement

Generate one side from an API schema.

Recommended options:

```text
OpenAPI -> TypeScript client
OpenAPI -> Go validation/contracts
```

or use a shared protobuf/Connect/gRPC approach if the architecture later warrants it.

For the current product, REST/JSON is intentionally simple and demo-friendly.

---

# 25. Important endpoint groups

## System

```text
GET /health
GET /ready
GET /api/v1/meta
```

## Media

```text
POST /api/v1/media
POST /api/v1/media/:id/quality
```

## Cases

```text
GET   /api/v1/cases
POST  /api/v1/cases
GET   /api/v1/cases/:id
PATCH /api/v1/cases/:id/status
GET   /api/v1/cases/:id/timeline
GET   /api/v1/cases/:id/consent
PUT   /api/v1/cases/:id/consent
```

## Sightings

```text
GET  /api/v1/sightings
GET  /api/v1/sightings/:id
POST /api/v1/sightings
POST /api/v1/sightings/:id/verify
```

## Matches

```text
GET  /api/v1/matches
GET  /api/v1/matches/:id
POST /api/v1/matches/:id/review
```

## Coordination

```text
GET   /api/v1/organizations
GET   /api/v1/volunteer-tasks
PATCH /api/v1/volunteer-tasks/:id
GET   /api/v1/activities
GET   /api/v1/notifications
PATCH /api/v1/notifications/read-all
```

## Family / audit

```text
GET /api/v1/family/cases/:id/updates
GET /api/v1/audit
```

## Demo

```text
GET  /api/v1/demo/state
POST /api/v1/demo/advance
POST /api/v1/demo/reset
```

See `backend-go/API.md` for payload examples.

---

# 26. Testing architecture

## Go service tests

`internal/service/app_test.go` tests domain behavior without PostgreSQL using `MemoryStore` and a fake HTTP AI service.

Coverage includes:

- facial-matching consent suppressing candidates,
- valid/invalid case transitions,
- safe closure,
- idempotent human review.

## HTTP tests

`internal/api/router_test.go` exercises the Gin boundary.

Coverage includes:

- role protection,
- public consent visibility,
- family timeline filtering,
- citizen candidate non-disclosure,
- family ownership,
- private-case restrictions,
- workflow conflict status,
- private media upload,
- sighting verification preconditions,
- response/request headers.

## Full-stack smoke tests

Root scripts:

```text
scripts/smoke-test.sh
scripts/smoke-test.ps1
```

These assume a running stack and verify real HTTP behavior.

---

# 27. Why PostgreSQL + memory instead of one datastore only

The memory repository is not intended as a production datastore.

It exists because it gives the project:

- unit-test speed,
- deterministic demo seed reset,
- local backend development without infrastructure,
- a clear persistence abstraction.

PostgreSQL remains the full-stack default.

---

# 28. Future geospatial architecture

The current schema stores latitude/longitude as doubles.

A production search platform should migrate geospatial operations toward PostGIS.

Examples:

```text
last-known-point GEOGRAPHY(Point, 4326)
sighting-point GEOGRAPHY(Point, 4326)
search zone GEOGRAPHY(Polygon/MultiPolygon, 4326)
```

That enables:

- distance queries,
- radius containment,
- route/search-zone overlap,
- jurisdiction boundaries,
- spatial indexes.

The API should still return role-appropriate approximations rather than leaking raw geometry.

---

# 29. Future event architecture

The current hackathon writes side effects synchronously.

For example, a sighting request can write:

- sighting,
- activity,
- notification,
- audit,
- candidate.

At larger scale, introduce an event/outbox architecture.

Example:

```text
API transaction
   ↓
Postgres domain row + outbox event
   ↓
worker / message broker
   ├─ notification dispatch
   ├─ AI processing
   ├─ analytics
   └─ partner integration
```

Possible technologies:

- PostgreSQL outbox + worker,
- NATS,
- Kafka,
- SQS/SNS,
- Pub/Sub.

Choose based on actual scale/operations needs rather than hackathon fashion.

---

# 30. Future notification architecture

The current notification table represents product events, not real push delivery.

Future design:

```text
Domain event
  ↓
Notification policy service
  ↓
recipient/geo/role eligibility
  ↓
queue
  ├─ push
  ├─ SMS
  ├─ email
  └─ partner webhook
```

Important policy considerations:

- alert fatigue,
- age/vulnerability,
- geographic targeting,
- retraction/closure,
- consent,
- do-not-notify zones/users,
- localization.

---

# 31. Future identity architecture

Replace hackathon headers with real authentication.

Possible model:

```text
Citizen
  → phone/email identity

Family
  → account + case relationship

Police / NGO / Hospital
  → organization membership
  → verified organization
  → role/permission grants
```

Authorization should become policy-based rather than relying only on role names.

For example:

```text
can_view_precise_sighting
can_review_match
can_verify_sighting
can_activate_public_alert
can_access_medical_information
```

An OPA/Cedar-style policy engine could be considered later, but ordinary Go policy code is sufficient until complexity justifies it.

---

# 32. Future hospital/shelter integration

The UI currently demonstrates the concept.

A serious implementation should be service-to-service and organization-authorized.

Potential flow:

```text
Verified hospital account
    ↓
authorized unidentified-person submission
    ↓
private media + minimum metadata
    ↓
partner-sharing policy check
    ↓
candidate retrieval against eligible active cases
    ↓
hospital/police human review
    ↓
no automatic disclosure to public/family
```

This should not become a general public reverse-face-search endpoint.

---

# 33. Safe closure architecture

Current behavior:

- case becomes resolved,
- active candidates for that case are removed,
- family/timeline/audit updates are written.

Future closure workflow should also emit a closure event consumed by:

- alert retraction worker,
- notification cancellation,
- media retention policy,
- embedding deletion,
- partner synchronization,
- search campaign closure,
- access-right reduction.

A production closure should be designed as a durable workflow rather than a single HTTP database update.

---

# 34. Responsible-AI architecture checklist

Before replacing the deterministic AI contract with a real face-similarity model, require:

## Legal / policy

- lawful basis,
- consent policy,
- child/vulnerable-person safeguards,
- access purpose limitation,
- jurisdiction review.

## Model evaluation

- false-positive analysis,
- false-negative analysis,
- demographic performance evaluation,
- image-quality stratification,
- threshold calibration,
- Recall@K / retrieval metrics,
- adversarial/abuse testing.

## Product controls

- uncertainty visible,
- no autonomous identity confirmation,
- human reviewer identity logged,
- explainability factors available,
- high-risk actions require stronger corroboration,
- case closure removes active matching.

## Operational controls

- versioned model,
- model hash/version stored with inference,
- rollback,
- monitoring,
- threshold configuration audit,
- incident response,
- access logs.

---

# 35. Observability evolution

Current prototype:

- stdout API logs,
- health endpoints,
- application audit events,
- request IDs.

Production target:

```text
structured logs
metrics
traces
SLO dashboards
alerts
security event monitoring
```

Useful operational metrics:

- API latency/error rate,
- database pool saturation,
- AI latency/error rate,
- media upload rejection rate,
- queue lag,
- sighting-to-review time,
- review-to-verification time,
- closure propagation time,
- unauthorized access attempts.

---

# 36. Deployment evolution

Hackathon:

```text
Docker Compose
```

Potential production topology:

```text
CDN / edge
   ↓
web frontend
   ↓
API gateway
   ↓
Go API replicas
   ↓
Postgres HA
   ↓
outbox / queue
   ├─ AI workers/service
   ├─ notifications
   ├─ partner integration
   └─ analytics

Private object storage
Secrets/KMS
Observability stack
```

Do not split into many microservices solely for appearance. Keep domain boundaries strong and extract services when deployment, ownership, scaling or governance actually require them.

---

# 37. Current known prototype limitations

The backend is intentionally much more complete than a UI mock, but it still has hackathon limitations.

1. Demo headers are not real auth.
2. Notifications use shared persisted read state rather than fully per-user notification state.
3. AI ranking is deterministic simulation.
4. No job queue/outbox.
5. Local media does not implement lifecycle deletion.
6. No signed media retrieval pipeline.
7. Auto-schema setup is not a full migration strategy.
8. No PostGIS spatial queries yet.
9. No real push/SMS provider.
10. No rate-limit/abuse platform.
11. Audit table is not tamper-evident.
12. No production secret manager.
13. No backup/disaster-recovery configuration.
14. No external government/hospital data connectors.
15. Frontend fallback data can demonstrate UI when disconnected; real production should avoid presenting stale operational data as live.

These should be described accurately during judging.

---

# 38. Architectural strengths of the current hackathon build

Even with those limitations, the current project demonstrates several meaningful design decisions:

- the backend is an authorization boundary rather than trusting React;
- family record ownership is enforced server-side;
- citizen/public visibility depends on consent;
- partner visibility depends on consent;
- exact sighting data can be redacted by role;
- AI output has a separate service boundary;
- AI candidates require active-case + facial-matching consent;
- candidate review and sighting verification are distinct actions;
- invalid case workflow transitions are rejected;
- citizen submission never reveals candidate outcome;
- closure removes a resolved case from active matching;
- sensitive mutations are audited;
- demo behavior is server-backed and resettable;
- persistence can use PostgreSQL while unit tests use the same domain logic against memory.

That is the architecture story to emphasize.

---

# 39. Core sequence for judging

```text
Verified active case
      ↓
Citizen submits private sighting
      ↓
Server stores precise report
      ↓
Quality decision-support
      ↓
Candidate ranking
      ↓
Consent + active-case policy gate
      ↓
Possible match stored
      ↓
Police reviews explainability
      ↓
Lead marked plausible
      ↓
Separate sighting verification
      ↓
Map / volunteer response
      ↓
Family-safe progress
      ↓
Audit trail
      ↓
Safe closure
```

This sequence is the architectural expression of Asha's product thesis:

**Information becomes verified action without turning AI into the decision-maker or exposing sensitive data to every participant.**
