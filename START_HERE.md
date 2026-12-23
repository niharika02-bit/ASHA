# START HERE — Project Asha

This file is the practical guide for **running, testing, navigating and presenting** the complete Project Asha stack.

If you only read one file before the hackathon demo, read this one.

---

# 1. What you are about to run

Project Asha has four services:

```text
Browser
   │
   ▼
Next.js frontend :3000
   │
   ▼
Go/Gin API :8080
   ├──────────────► PostgreSQL :5432
   │
   └──────────────► FastAPI AI contract :8000
```

The frontend is the polished product experience.

The Go API is the operational trust boundary. It owns authorization, redaction, workflow transitions, candidate review, family-safe updates, audit events and persistence.

PostgreSQL stores the demo state persistently.

FastAPI simulates responsible AI decision-support contracts without running a real biometric model.

---

# 2. Recommended setup: Docker

## Install

Install Docker Desktop.

Verify:

```bash
docker --version
docker compose version
```

## Start the project

Open a terminal in the `project-asha` directory and run:

```bash
docker compose up --build
```

The first run downloads/builds dependencies, so it needs internet access for package/module/image retrieval. Continue once the services report healthy/running. After your first successful install/build, commit the generated dependency lock/checksum files if this repository is going into shared source control.

In a second terminal:

```bash
make doctor
```

Then:

```bash
make smoke
```

If `make` is unavailable on your OS, run:

```bash
bash scripts/doctor.sh
bash scripts/smoke-test.sh
```

## Open the site

Go to:

```text
http://localhost:3000
```

Also bookmark:

```text
http://localhost:3000/settings
http://localhost:8080/ready
http://localhost:8000/docs
```

---

# 3. Confirm that the backend is really connected

Open:

```text
http://localhost:3000/settings
```

You want to see values similar to:

```text
API                  ready
Storage              postgres
Database             ok
AI decision support  ok
```

What each means:

- `ready` — Go API is responding and its required repository is healthy.
- `postgres` — UI mutations are being persisted to PostgreSQL, not only local React state.
- `Database ok` — the API successfully pinged PostgreSQL.
- `AI decision support ok` — the Go API can reach FastAPI.

If AI says `degraded-fallback`, the Go API can still demonstrate the workflow, but check the `ai-service` Docker logs before presenting.

Useful command:

```bash
docker compose ps
```

Logs:

```bash
docker compose logs -f --tail=100
```

Only API logs:

```bash
docker compose logs -f api
```

Only AI service:

```bash
docker compose logs -f ai-service
```

---

# 4. Reset the demo before exploring

Run:

```bash
make reset
```

This restores the prepared synthetic dataset and the Ananya demo scenario.

Use it whenever you want a clean presentation state.

The reset is server-side. In PostgreSQL mode it resets the demo tables and reseeds the known synthetic baseline. It also removes Asha-managed `asset-*` files and private media sidecars from the demo upload volume, so repeated tests do not leave synthetic uploads behind.

---

# 5. Understand the role switcher

The app supports demo roles:

```text
Citizen
Family
Police
NGO
Hospital
```

The browser sends a demo identity header pair such as:

```text
X-Asha-Role: Police
X-Asha-User: aarav-sharma
```

or:

```text
X-Asha-Role: Family
X-Asha-User: mehra-family
```

This is **not production authentication**.

However, it is important that the backend still enforces the role. Hiding a button in React is never treated as authorization.

A useful demonstration:

1. switch to `Citizen`,
2. navigate to `/matches`,
3. the connected backend returns `403`,
4. the screen explains that responder access is required,
5. switch back to `Police`,
6. the match queue loads.

That is a good judge-facing proof that role privacy is not cosmetic.

---

# 6. Site navigation — what every page is for

## `/` — Landing page

**Use as:** Citizen / public visitor

This is the visual story of Asha.

It communicates:

- every minute matters,
- disconnected information is the problem,
- Asha connects the response network,
- a sighting becomes a signal,
- AI assists but does not decide,
- privacy changes by role,
- the system is a coordination layer rather than a directory.

Use this page to begin a pitch if you have 3–5 minutes.

## `/command` — Command Center

**Use as:** Police

This is the primary judge-wow operational screen.

Look for:

- active case metrics,
- sightings and match-review counts,
- search map,
- operational feed,
- protected-location language,
- demo scenario controller.

Backend data involved:

```text
GET /dashboard/summary
GET /activities
GET /cases
GET /sightings
GET /demo/state
```

## `/cases/MP-2026-04831` — Case Workspace

**Use as:** Police

Synthetic case:

```text
Ananya Mehra
MP-2026-04831
```

This page combines:

- case state,
- risk and last-seen context,
- sightings,
- timeline,
- search geography,
- responsible information hierarchy.

The timeline returned to Family is filtered differently from the Police timeline.

## `/matches` — AI Match Review

**Use as:** Police

This is one of the most important screens.

You should be able to explain:

```text
Visual similarity ≠ identity.
Lead score ≠ identity.
AI ranking ≠ identity.
```

The candidate contains explainability factors such as:

- visual similarity,
- recency,
- plausible travel radius,
- image quality,
- duplicate risk.

### Button: Mark as plausible

This calls:

```text
POST /api/v1/matches/:id/review
```

The server persists an authorized human review.

For PostgreSQL, the match state and associated sighting transition to `plausible` atomically in one transaction.

### Button: Verify corroborated sighting

After a candidate has been marked plausible, a second action becomes available.

This calls:

```text
POST /api/v1/sightings/:id/verify
```

This is deliberately separate from AI review.

It represents corroboration / authorized responder verification, not AI identity confirmation.

The server then writes:

- sighting state = `verified`,
- audit event,
- operational activity,
- responder timeline event,
- privacy-safe family update.

## `/sighting` — Citizen Sighting

**Use as:** Citizen

Walk through:

1. photo,
2. location,
3. details,
4. review,
5. submit.

The browser uploads the image first:

```text
POST /api/v1/media
```

The API returns an opaque asset ID.

Then the sighting is submitted:

```text
POST /api/v1/sightings
```

Important privacy behavior:

The Citizen response does **not** reveal whether a candidate match was generated.

Even if the backend internally generates a possible candidate, the Citizen sees only that the report was securely submitted.

If the same uploaded asset is accidentally submitted twice, the backend records the second report as `duplicate`, links it to the original with `duplicateOf`, and skips another AI candidate run. This is useful to demonstrate that Asha reduces retry/double-click noise rather than amplifying it.

## `/map` — Live Search Map

**Use as:** Police / NGO

This demonstrates role-aware situational awareness.

Responder mode can receive operational sighting data.

Non-responder modes receive safe context, not precise coordinates.

## `/volunteers` — Search Campaign

**Use as:** NGO or Police

Demonstrates:

- sector assignment,
- active/completed/restricted states,
- safety-first volunteer language,
- no leaderboard/gamification around vulnerable people.

Updating a task calls:

```text
PATCH /api/v1/volunteer-tasks/:id
```

and writes an audit event.

## `/family` — Family Dashboard

**Use as:** Family

Demo family identity:

```text
X-Asha-User: mehra-family
```

This screen intentionally excludes:

- exact citizen coordinates,
- raw AI scores,
- false leads,
- private reviewer notes.

The backend also scopes Family access to the case owner. A different Family account cannot simply guess `MP-2026-04831` and retrieve its update feed.

## `/register` — Case Registration

**Use as:** Family

Walk through:

- person information,
- reference photos,
- last seen,
- risk factors,
- contact UI,
- consent,
- review.

Reference photos are uploaded as private media assets.

Submitting creates a backend case in:

```text
under-review
```

It does not immediately become an active public alert.

Consent is stored separately.

The backend case lifecycle then requires authorized state transitions.

## `/network` — Organization Network

**Use as:** Police / NGO

This explains how hospitals, shelters, NGOs and police can eventually interoperate through the Asha response layer.

## `/hospital` — Hospital Matching Concept

**Use as:** Hospital

This is future-scope / integration-ready UI.

The current AI backend should **not** be described as real hospital biometric matching.

Use this page to explain the architecture direction, not a working production feature.

## `/analytics` — Operational Analytics

**Use as:** Police / NGO

Metrics emphasize process quality:

- sightings submitted,
- sightings verified,
- duplicates suppressed,
- review time,
- lead funnel,
- volunteer coverage.

Do not use hackathon metrics as claims about real-world recovery rates.

## `/privacy` — Privacy Center

**Use as:** Any role

Excellent page for responsible-AI judges.

Discuss:

- public vs responder visibility,
- precise location protection,
- image handling,
- facial similarity consent,
- auditability,
- safe closure.

## `/notifications`

Role-filtered operational notifications.

## `/audit`

**Use as:** Police

Displays server-side mutation history.

This is useful after you mark a match plausible or verify a sighting.

## `/settings`

Service status and backend mode.

Open this if a screen is showing fallback data and you need to determine why.

## `/future`

Clearly labelled future capabilities: integration/research concepts, not claims of working deployment features.

---

# 7. The best 2-minute hackathon demo

Before presenting:

```bash
make reset
```

Open:

```text
http://localhost:3000/command
```

Switch to **Police**.

## Beat 1 — establish the problem

Say:

> “Asha is not another missing-person database. A verified case already exists. What matters now is turning fragmented sightings into safe, coordinated action.”

Point to Ananya’s active search and the map.

## Beat 2 — trigger the prepared scenario

Use the Demo Scenario controller.

Advance through:

1. active verified case,
2. citizen sighting,
3. image-quality screening,
4. possible candidate generated,
5. human review requested.

Do not say “AI found her.”

Say:

> “The system has generated a possible candidate for authorized review.”

## Beat 3 — open `/matches`

Point to:

- similarity,
- image quality,
- recency,
- geography,
- duplicate factor,
- human state.

Say:

> “Asha exposes why the lead was ranked highly and keeps uncertainty visible.”

Click **Mark as plausible**.

Emphasize:

> “The officer—not the AI—makes the review decision.”

If you want to demonstrate the additional hardening path, click **Verify corroborated sighting** after plausible review and explain that verified sighting status represents corroboration beyond candidate ranking.

## Beat 4 — return to map / volunteer campaign

Advance the scenario.

Show:

- search context changed,
- Team Lotus assigned to Sector A2.

Say:

> “The value is the handoff from information to action.”

## Beat 5 — switch to Family

Open `/family`.

Say:

> “The family sees that the search has progressed, but they do not receive raw AI scores or a citizen’s exact coordinates.”

That is one of Asha’s strongest product decisions.

## Beat 6 — finish with privacy

Open `/privacy` if time permits.

Close with:

> “Asha is a response layer: verified information, explainable triage, human decisions, coordinated responders, and role-specific privacy.”

---

# 8. Test the backend manually

## API liveness

```bash
curl http://localhost:8080/health
```

## API readiness

```bash
curl http://localhost:8080/ready
```

## Runtime metadata

```bash
curl http://localhost:8080/api/v1/meta
```

## Police case list

```bash
curl \
  -H 'X-Asha-Role: Police' \
  -H 'X-Asha-User: aarav-sharma' \
  http://localhost:8080/api/v1/cases
```

## Citizen case list

```bash
curl \
  -H 'X-Asha-Role: Citizen' \
  -H 'X-Asha-User: citizen-demo' \
  http://localhost:8080/api/v1/cases
```

The result is intentionally narrower.

## Prove Citizen cannot access matches

```bash
curl -i \
  -H 'X-Asha-Role: Citizen' \
  http://localhost:8080/api/v1/matches
```

Expected:

```text
HTTP 403
```

## Prove family ownership scope

Owning family:

```bash
curl -i \
  -H 'X-Asha-Role: Family' \
  -H 'X-Asha-User: mehra-family' \
  http://localhost:8080/api/v1/family/cases/MP-2026-04831/updates
```

Different family:

```bash
curl -i \
  -H 'X-Asha-Role: Family' \
  -H 'X-Asha-User: another-family' \
  http://localhost:8080/api/v1/family/cases/MP-2026-04831/updates
```

Expected for the second request:

```text
HTTP 403
```

---

# 9. Run the automated smoke test

With the stack running:

```bash
make smoke
```

Expected ending:

```text
All Project Asha smoke checks passed.
```

The script ends by restoring the demo baseline, so it is safe to use shortly before presenting.

---

# 10. Check persistence

To prove PostgreSQL is real:

1. open `/matches` as Police,
2. mark `M-2201` plausible,
3. refresh the browser,
4. the reviewed state remains,
5. restart only the frontend:

```bash
docker compose restart web
```

6. reload `/matches`,
7. the backend state should still remain.

Then restore the demo:

```bash
make reset
```

---

# 11. Common problems

## UI loads but says demo fallback

Open `/settings`.

Check:

```bash
docker compose ps
curl http://localhost:8080/ready
```

The frontend intentionally has visual fallback data so the design does not collapse if the API is unreachable. That does **not** mean the backend is connected.

For judging, verify `/settings` first.

## `localhost:8080` unavailable

Run:

```bash
docker compose logs api
```

Common causes:

- PostgreSQL not healthy yet,
- port 8080 already used,
- build dependency download failure,
- database volume from an incompatible manual experiment.

For a clean local hackathon reset of all Docker data:

```bash
docker compose down -v
```

Then:

```bash
docker compose up --build
```

**Warning:** `down -v` deletes the local Asha PostgreSQL/media volumes.

## `localhost:8000` unavailable

```bash
docker compose logs ai-service
```

The Go API may show `degraded-fallback` and continue serving the demo. Fix the AI container before presenting if possible.

## Port already in use

Check 3000, 8080, 8000 and 5432.

Stop the conflicting process or edit Compose port mappings.

## Frontend cannot reach API in manual mode

Ensure:

```text
NEXT_PUBLIC_API_ROOT=http://localhost:8080
NEXT_PUBLIC_API_BASE_URL=http://localhost:8080/api/v1
ALLOWED_ORIGIN=http://localhost:3000
```

## Family page gives 403

Ensure the role switcher is set to Family and that the demo identity corresponds to:

```text
mehra-family
```

The backend now intentionally prevents a generic Family identity from reading arbitrary family cases.

---

# 12. Manual development mode

If you do not want Docker while coding, use four terminals.

## AI service

```bash
cd ai-service
python3 -m venv .venv
source .venv/bin/activate
pip install -r requirements.txt
uvicorn main:app --reload --port 8000
```

## Backend with memory store

```bash
cd backend-go
USE_MEMORY_STORE=true \
AI_SERVICE_URL=http://localhost:8000 \
go run ./cmd/server
```

This is the easiest non-Docker backend path.

## Frontend

From project root:

```bash
npm install
npm run dev
```

## Optional PostgreSQL

Use:

```text
postgres://asha:asha@localhost:5432/asha?sslmode=disable
```

and start the backend without `USE_MEMORY_STORE=true`.

---

# 13. Useful commands cheat sheet

```bash
# start everything
make up

# check environment/services
make doctor

# see containers
make ps

# follow logs
make logs

# run integration smoke test
make smoke

# reset prepared demo
make reset

# AI contract test
make test-ai

# Go tests
make test-backend

# frontend typecheck/build
make test-frontend

# stop stack
make down
```

---

# 14. What not to claim during the demo

Do **not** say:

- “AI identified the missing person.”
- “This is production-ready facial recognition.”
- “Asha continuously tracks people.”
- “The hospital matching integration is live.”
- “Recovery rates improve by X%.”

Say:

- “Possible candidate.”
- “AI-assisted ranking.”
- “Needs authorized human review.”
- “Corroborated sighting verification.”
- “Integration-ready future scope.”
- “Synthetic hackathon dataset.”

That language is both safer and more credible.

---

# 15. Best files to read if you are coding next

For frontend API integration:

```text
services/api.ts
hooks/useApiResource.ts
```

For backend business rules:

```text
backend-go/internal/service/app.go
```

For authorization and response redaction:

```text
backend-go/internal/api/router.go
```

For PostgreSQL persistence:

```text
backend-go/internal/repository/postgres.go
backend-go/internal/repository/schema.sql
```

For AI boundary:

```text
backend-go/internal/service/ai_client.go
ai-service/main.py
```

For architecture decisions:

```text
ARCHITECTURE.md
```

You now have a complete path from opening the ZIP to running the stack, proving the backend is connected, testing privacy rules, navigating every major page and delivering the prepared hackathon scenario.
