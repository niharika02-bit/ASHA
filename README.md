# Project Asha

## AI-Assisted Missing Person Search & Response Network

**Right lead. Right responder. Right time.**

Project Asha is a civic-tech response platform for coordinating missing-person searches across families, citizens, police, NGOs, volunteers, hospitals, shelters and AI-assisted decision-support systems.

Asha is intentionally **not another missing-person database**. The product focuses on the operational gap between a verified case and a safe, coordinated field response:

```text
Verified Case
    ↓
Targeted Alert / Search Context
    ↓
Citizen Sighting
    ↓
Image Quality Screening
    ↓
AI-Assisted Candidate Ranking
    ↓
Authorized Human Review
    ↓
Corroborated Sighting Verification
    ↓
Search Coordination
    ↓
Privacy-Safe Family Update
    ↓
Safe Case Closure
```

The core product principle is:

> **AI suggests. Humans verify. Communities act.**

The hackathon build uses fictional/synthetic data and a deterministic AI contract service. It does **not** perform real biometric identification.

---

# What is included

This ZIP is a complete multi-service project:

```text
project-asha/
├── app/                       Next.js App Router pages
├── components/                polished civic-tech UI
├── data/                      typed visual fallback data
├── hooks/                     backend-aware React hooks
├── lib/                       Zustand demo/role state
├── services/                  typed frontend API client
├── types/                     frontend domain contracts
│
├── backend-go/                Go operational API
│   ├── cmd/server/            application entrypoint
│   ├── internal/api/          Gin routes, RBAC, redaction, HTTP boundary
│   ├── internal/config/       environment configuration
│   ├── internal/models/       API/domain models
│   ├── internal/repository/   PostgreSQL + memory repositories
│   ├── internal/service/      workflow rules, AI orchestration, media storage
│   ├── migrations/            SQL migration snapshots
│   ├── API.md                 endpoint reference
│   └── Dockerfile
│
├── ai-service/                FastAPI decision-support contract
│   ├── main.py
│   ├── test_contract.py
│   └── Dockerfile
│
├── scripts/
│   ├── doctor.sh              environment/service checks
│   └── smoke-test.sh          end-to-end backend smoke test
│
├── docker-compose.yml         PostgreSQL + AI + API + frontend
├── Dockerfile                 Next.js container
├── Makefile                   common commands
├── .env.example               local configuration reference
├── START_HERE.md              run + test + navigation walkthrough
└── ARCHITECTURE.md            detailed architecture and data-flow guide
```

---

# Fastest way to run the entire project

## Requirements

Install **Docker Desktop** (or Docker Engine + Docker Compose).

From the project root:

```bash
docker compose up --build
```

Open:

- Frontend: `http://localhost:3000`
- Runtime status: `http://localhost:3000/settings`
- Go API health: `http://localhost:8080/health`
- Go API readiness: `http://localhost:8080/ready`
- API metadata: `http://localhost:8080/api/v1/meta`
- FastAPI health: `http://localhost:8000/health`
- FastAPI interactive docs: `http://localhost:8000/docs`

The stack uses:

| Service | Port | Purpose |
|---|---:|---|
| Next.js | 3000 | product frontend |
| Go/Gin API | 8080 | operational trust boundary |
| FastAPI | 8000 | AI decision-support contract |
| PostgreSQL | 5432 | persistent application state |

When everything is connected, `/settings` should show approximately:

```text
API                  ready
Storage              postgres
Database             ok
AI decision support  ok
```

Then run:

```bash
make smoke
```

The smoke test checks the real API flow including role protection, case privacy, media upload, citizen sighting submission, exact-asset duplicate suppression, human match review, sighting verification, audit logging and demo reset.

For the full click-by-click walkthrough, read **`START_HERE.md`**.

---

# Backend: what is genuinely implemented

The Go API is not only a mock CRUD server. It owns workflow and privacy rules that the frontend cannot bypass.

## Persistent PostgreSQL mode

Docker Compose starts PostgreSQL by default. The API:

1. connects to PostgreSQL,
2. applies the embedded idempotent schema,
3. creates missing columns/indexes used by later hardening changes,
4. backfills ownership for the synthetic demo cases when needed,
5. seeds the demo dataset only when required,
6. persists runtime changes across browser refreshes and service restarts.

The prepared demo can be restored with:

```bash
make reset
```

or:

```bash
curl -X POST \
  -H 'X-Asha-Role: Police' \
  -H 'X-Asha-User: aarav-sharma' \
  http://localhost:8080/api/v1/demo/reset
```

## Memory mode

For backend development without PostgreSQL:

```bash
cd backend-go
USE_MEMORY_STORE=true \
AI_SERVICE_URL=http://localhost:8000 \
go run ./cmd/server
```

Memory mode uses the same repository interface and seeded dataset, but resets on process restart.

---

# Backend safety rules

## 1. Role authorization happens server-side

The UI role switcher is only a demo identity transport. The browser sends:

```text
X-Asha-Role
X-Asha-User
```

The Go API still decides which endpoints and fields can be returned.

Examples:

- Citizen cannot read the AI Match Queue.
- Citizen cannot read investigation timelines.
- Police can review AI candidates.
- Family receives only family-safe timeline events.
- Family access is scoped to the case registered to that demo account.
- Hospital receives only cases whose consent allows partner sharing and whose workflow state is eligible.

**Important:** header-based identity is intentionally hackathon-only. Replace it with a real identity provider + server-issued credentials before any real deployment.

## 2. Family access is case-scoped

A common prototype mistake is to protect a route with `role=Family` and then accidentally allow every family account to read every family case.

Asha stores an internal `owner_user_id` for cases. The API checks that owner before returning family-only consent, timeline or update data.

The synthetic demo account is:

```text
role: Family
user: mehra-family
case: MP-2026-04831
```

## 3. Public exposure requires consent **and** valid case state

A public user does not receive a case merely because `publicProfile=true`.

The case must also be in a public-search eligible state:

```text
verified
or
active-search
```

`under-review` and `resolved` cases do not appear to Citizen/Hospital public-style access paths.

That means safe closure is enforced by backend visibility logic even if an old consent record still says that public sharing had previously been allowed.

## 4. AI output is never an identity decision

The FastAPI service returns:

```text
candidate_ranking_not_identification
human_verification_required = true
awaiting_human_review
```

The Go service then applies additional rules before persisting a candidate:

- referenced case must exist,
- case must be `active-search`,
- facial similarity consent must be enabled,
- candidate is still saved as `unverified`, not identified.

If the AI service is unavailable, the hackathon API has a deterministic fallback so the response network can still be demonstrated. The UI and API health status expose that degradation.

## 5. Human review and sighting verification are separate states

This is deliberate:

```text
AI candidate
    ↓
match state = unverified
    ↓
Officer reviews candidate
    ↓
match state = plausible
sighting state = plausible
    ↓
Corroboration / responder verification
    ↓
sighting state = verified
```

There is no `confirm_identity` API action.

The PostgreSQL human-review write updates the match and associated sighting state in one transaction so the two cannot partially disagree after a successful commit.

## 6. Safe closure removes active matching candidates

Valid case transitions are enforced by the service layer.

Typical path:

```text
under-review → verified → active-search → resolved
```

Invalid transitions return `409 Conflict`.

Resolving a case removes its active match candidates and public visibility rules stop exposing the case as an active alert.

## 7. Precise locations are role-redacted

Sightings are stored with precise coordinates, but non-Police responses receive rounded/approximate locations and no private notes/asset IDs.

The frontend is not trusted to hide precise values after receiving them; the API redacts before serialization.

## 8. Private media is not publicly served

Uploaded JPEG/PNG/WebP images are stored in a private media directory/volume using random opaque asset IDs.

The API does not create a public `/uploads/...` URL. Each asset also has private sidecar metadata recording its intended purpose (`reference` or `sighting`), MIME type, size and creation time. Case registration accepts only `reference` assets; sighting submission accepts only `sighting` assets. This prevents callers from changing only an asset ID to move an upload between trust contexts.

`POST /api/v1/demo/reset` also purges Asha-managed `asset-*` files and metadata so repeated demos start from a clean private-upload state.

Current hackathon storage is local-volume based. A production deployment should replace it with encrypted object storage, signed access, malware/content scanning, retention policy and deletion workflows.

## 9. Exact-asset duplicate retries are suppressed

If the same private sighting asset ID is submitted again, the API creates an auditable sighting record with `state: "duplicate"` and `duplicateOf`, but **does not call candidate ranking again**. This handles browser retries/double-clicks without generating duplicate investigator work.

This is intentionally not presented as perceptual duplicate detection. Detecting cropped, recompressed or visually equivalent photographs remains future AI/retrieval work and would need evaluation before operational use.

The analytics endpoint counts these real duplicate-state records rather than returning a hard-coded duplicate number. Other hackathon-only metrics such as alert reach, volunteer coverage and lead-source distribution remain synthetic until delivery/field telemetry exists.

## 10. Operational mutations are audited

Examples include:

- case creation,
- consent updates,
- media upload,
- sighting submission,
- human match review,
- sighting verification,
- case-state changes,
- volunteer assignment changes.

The hackathon audit table is application-managed. A real deployment should move high-value audit events to append-only/tamper-evident storage.

---

# Main API domains

The primary API prefix is:

```text
http://localhost:8080/api/v1
```

Key domains:

```text
GET    /meta

GET    /dashboard/summary
GET    /analytics/summary

GET    /cases
POST   /cases
GET    /cases/:id
PATCH  /cases/:id/status
GET    /cases/:id/timeline
GET    /cases/:id/consent
PUT    /cases/:id/consent

POST   /media
POST   /media/:id/quality

GET    /sightings
GET    /sightings/:id
POST   /sightings
POST   /sightings/:id/verify

GET    /matches
GET    /matches/:id
POST   /matches/:id/review

GET    /volunteer-tasks
PATCH  /volunteer-tasks/:id
GET    /organizations
GET    /activities
GET    /notifications
PATCH  /notifications/read-all
GET    /family/cases/:id/updates
GET    /audit

GET    /demo/state
POST   /demo/advance
POST   /demo/reset
```

See **`backend-go/API.md`** for examples and role rules.

---

# Frontend routes

| Route | Purpose | Best demo role |
|---|---|---|
| `/` | cinematic public story | Citizen |
| `/command` | operations command center | Police |
| `/cases/MP-2026-04831` | Ananya investigation workspace | Police |
| `/matches` | AI-assisted candidate review | Police |
| `/sighting` | citizen sighting submission | Citizen |
| `/map` | live situational map | Police / NGO |
| `/volunteers` | sector/search coordination | NGO / Police |
| `/family` | privacy-safe family progress | Family |
| `/register` | case registration + consent | Family |
| `/network` | verified organization network | Police / NGO |
| `/hospital` | future hospital matching concept | Hospital |
| `/analytics` | operational metrics | Police / NGO |
| `/privacy` | role/data-access explanation | Everyone |
| `/notifications` | role-filtered notifications | role-aware |
| `/audit` | server-side mutation history | Police |
| `/settings` | service/runtime health | Everyone |
| `/future` | clearly labelled future-scope UI | Everyone |

The existing visual language is intentionally preserved: map-led, calm, serious, humane, restrained motion, warm saffron identity and strong privacy/status hierarchy.

---

# Prepared hackathon scenario

The bottom-right Demo Scenario controller drives a server-backed sequence for **Ananya Mehra**.

High-level flow:

1. verified/active case is visible,
2. a citizen sighting arrives,
3. image quality passes,
4. a possible candidate is generated,
5. explainability becomes available,
6. an authorized officer marks the candidate plausible,
7. search context updates,
8. Team Lotus receives a search assignment,
9. family receives a privacy-safe progress update.

You can reset the exact baseline before presenting:

```bash
make reset
```

Detailed presenter choreography is in `START_HERE.md`.

---

# Testing

## Full-stack smoke test

After Docker services are healthy:

```bash
make smoke
```

It verifies:

- API liveness/readiness,
- request tracing/security response headers,
- public-case consent/state filtering,
- Citizen timeline denial,
- Citizen match-queue denial,
- family ownership scope,
- invalid case-transition conflict behavior,
- private image upload,
- citizen sighting creation without leaking AI outcome,
- inability to target a non-public case by guessing its ID,
- persisted human review,
- separate sighting verification,
- audit trail creation,
- demo advance/reset.

## AI contract test

```bash
make test-ai
```

## Go tests

```bash
make test-backend
```

## Frontend type/build check

```bash
make test-frontend
```

## Environment diagnostics

```bash
make doctor
```

## Dependency reproducibility note

This repository intentionally does not pretend that dependencies were vendored in the build sandbox. A fresh machine needs internet access the first time it runs `npm install`, `go mod download`/`go mod tidy`, or `docker compose up --build`. After that, your local package/module and Docker caches can be reused. For a production repository, commit generated lock/checksum files (`package-lock.json` and `go.sum`) after the first successful dependency resolution and review them in source control.

---

# Local development without Docker

Docker is recommended because it gives you the same four-service topology with one command. For debugging individual services:

## Terminal 1 — PostgreSQL

Run a local PostgreSQL 16 instance and create:

```text
user: asha
password: asha
database: asha
port: 5432
```

Or temporarily use backend memory mode and skip PostgreSQL.

## Terminal 2 — AI service

```bash
cd ai-service
python3 -m venv .venv
source .venv/bin/activate
pip install -r requirements.txt
uvicorn main:app --reload --port 8000
```

## Terminal 3 — Go API

PostgreSQL mode:

```bash
cd backend-go
DATABASE_URL='postgres://asha:asha@localhost:5432/asha?sslmode=disable' \
AI_SERVICE_URL='http://localhost:8000' \
ALLOWED_ORIGIN='http://localhost:3000' \
go run ./cmd/server
```

Memory mode:

```bash
cd backend-go
USE_MEMORY_STORE=true \
AI_SERVICE_URL='http://localhost:8000' \
go run ./cmd/server
```

## Terminal 4 — frontend

```bash
npm install
npm run dev
```

Open `http://localhost:3000`.

---

# Configuration

Copy `.env.example` if you want local overrides.

Important backend values:

```text
PORT=8080
DATABASE_URL=postgres://asha:asha@localhost:5432/asha?sslmode=disable
AI_SERVICE_URL=http://localhost:8000
ALLOWED_ORIGIN=http://localhost:3000
DEMO_MODE=true
USE_MEMORY_STORE=false
ALLOW_MEMORY_FALLBACK=true
REQUEST_TIMEOUT=4s
MEDIA_DIR=./data/uploads
MAX_UPLOAD_BYTES=10485760
```

Important frontend values:

```text
NEXT_PUBLIC_API_ROOT=http://localhost:8080
NEXT_PUBLIC_API_BASE_URL=http://localhost:8080/api/v1
```

---

# What is intentionally not production-ready

This is a strong hackathon architecture, not a claim of deployment readiness for real missing-person operations.

Before any real-world use, the project would need at minimum:

- real authentication and identity proofing,
- organization onboarding and credentialing,
- case ownership/guardian verification policy,
- formal law/policy review,
- encrypted secrets and managed key infrastructure,
- production object storage and retention/deletion controls,
- abuse/rate-limit protections,
- secure notification infrastructure,
- field-level authorization policies,
- append-only/tamper-evident audit storage,
- production observability and incident response,
- formal data classification,
- consent versioning,
- privacy impact assessment,
- model governance and bias evaluation,
- human-review SOPs,
- geospatial safety policy,
- disaster recovery/backups,
- threat modeling and penetration testing.

The AI service in this repository is intentionally a **contract stub**. It must not be presented as a validated face-recognition system.

---

# Recommended reading order

If you just received the ZIP:

1. **`START_HERE.md`** — get the site running and learn exactly where to click.
2. **`README.md`** — understand what is implemented.
3. **`ARCHITECTURE.md`** — understand service boundaries and data flow.
4. **`backend-go/API.md`** — inspect API contracts.
5. **`backend-go/internal/service/app.go`** — inspect the workflow/business rules.
6. **`backend-go/internal/api/router.go`** — inspect authorization/redaction.
7. **`ai-service/main.py`** — inspect the AI decision-support boundary.

---

# Product message

Asha should leave a judge with one clear idea:

> **Someone disappears.**  
> **A network wakes up.**  
> **Signals become verified leads.**  
> **Responders coordinate.**  
> **Privacy remains protected.**  
> **Hope becomes action.**
