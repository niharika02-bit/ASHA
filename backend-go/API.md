# Project Asha Go API Reference

Base URL:

```text
http://localhost:8080
```

API prefix:

```text
/api/v1
```

Demo identity headers:

```text
X-Asha-Role: Police
X-Asha-User: aarav-sharma
```

Valid hackathon roles:

```text
Citizen
Family
Police
NGO
Hospital
```

All role checks described below happen on the server. The headers themselves are demo-only identity transport and are not secure authentication.

---

# Common response behavior

The API returns:

```text
X-Request-ID
X-Content-Type-Options: nosniff
Referrer-Policy: no-referrer
Cache-Control: no-store
```

Common error shape:

```json
{
  "error": "human-readable message",
  "code": "machine_readable_code"
}
```

Typical statuses:

```text
400 invalid payload/workflow input
403 role/resource authorization denied
404 entity not found
409 state conflict/already reviewed
500 internal failure
503 required dependency not ready
```

---

# Health / runtime

## `GET /health`

Process liveness.

## `GET /ready`

Repository readiness plus AI dependency status.

PostgreSQL failure makes the API not-ready. AI may be reported as degraded because the hackathon service supports a deterministic fallback.

## `GET /api/v1/meta`

Returns runtime metadata such as storage mode, demo mode and explicit human-verification requirement.

---

# Dashboard / analytics

## `GET /api/v1/dashboard/summary`

Roles:

```text
Police
NGO
```

## `GET /api/v1/analytics/summary`

Roles:

```text
Police
NGO
```

---

# Cases

## `GET /api/v1/cases`

Role-aware case list.

### Citizen

Only receives cases where:

```text
publicProfile consent = true
AND
status ∈ {verified, active-search}
```

### Family

Only receives cases whose internal owner matches `X-Asha-User`.

### Hospital

Only receives cases where:

```text
partnerSharing consent = true
AND
status ∈ {verified, active-search}
```

### Police / NGO

Receive responder-appropriate case lists.

## `POST /api/v1/cases`

Roles:

```text
Family
Police
NGO
```

Creates a case in:

```text
under-review
```

Example:

```json
{
  "name": "Ishita Verma",
  "age": 22,
  "risk": "high",
  "lastSeenAt": "2026-08-19T18:15:00+05:30",
  "lastSeen": {
    "lat": 28.632,
    "lng": 77.219,
    "label": "Central Delhi, New Delhi"
  },
  "clothing": "Teal kurta, black trousers",
  "height": "163 cm",
  "medical": "No known urgent medical consideration",
  "identifiers": ["Small scar above right eyebrow"],
  "referenceAssetIds": [],
  "imageTone": "amber"
}
```

If a Family identity creates the case, its internal owner is set to that user ID.

## `GET /api/v1/cases/:id`

Applies role/resource access checks and field redaction.

## `PATCH /api/v1/cases/:id/status`

Role:

```text
Police
```

Payload:

```json
{
  "status": "verified"
}
```

States:

```text
under-review
verified
active-search
resolved
```

Invalid lifecycle transitions return:

```text
409 Conflict
```

Example intended flow:

```text
under-review → verified → active-search → resolved
```

Resolving a case removes its active match candidates and it no longer qualifies for public active-case exposure.

## `GET /api/v1/cases/:id/timeline`

Roles:

```text
Family
Police
NGO
```

Family access is owner-scoped and responder-only events are filtered.

---

# Consent

## `GET /api/v1/cases/:id/consent`

Roles:

```text
Family (own case only)
Police
```

## `PUT /api/v1/cases/:id/consent`

Roles:

```text
Family (own case only)
Police
```

Example:

```json
{
  "publicProfile": true,
  "facialMatching": true,
  "localAlerts": true,
  "partnerSharing": false
}
```

Consent updates generate audit events.

---

# Private media

## `POST /api/v1/media`

Roles:

```text
Citizen
Family
Police
NGO
Hospital
```

Content type:

```text
multipart/form-data
```

Fields:

```text
purpose=sighting|reference
file=<JPEG|PNG|WebP>
```

Response example:

```json
{
  "assetId": "asset-...png",
  "purpose": "sighting",
  "contentType": "image/png",
  "sizeBytes": 12345,
  "originalName": "photo.png",
  "createdAt": "..."
}
```

The asset is private. No public file URL is returned.

## `POST /api/v1/media/:id/quality`

Calls the AI quality contract for an uploaded asset.

---

# Sightings

## `POST /api/v1/sightings`

Roles:

```text
Citizen
Family
Police
NGO
```

Example:

```json
{
  "caseId": "MP-2026-04831",
  "location": {
    "lat": 28.635,
    "lng": 77.221,
    "label": "Barakhamba Road"
  },
  "direction": "East toward Mandi House",
  "notes": "Seen near metro exit",
  "imageQuality": 92,
  "assetId": "asset-...png"
}
```

A Citizen who supplies `caseId` can only target a case that is currently public-search eligible. Guessing a private case ID returns `403`.

Citizen/Family response does not expose match-generation outcome.

Police responses may include candidate information because the Police role is authorized to review it.

### Exact-asset duplicate behavior

Submitting the same valid sighting `assetId` again is treated as a retry/duplicate. The second sighting is persisted with:

```json
{
  "state": "duplicate",
  "duplicateOf": "<original-sighting-id>"
}
```

No second quality/candidate-ranking call is made, and the suppression is recorded in activity/audit history. This protects against double-submit/retry noise. It is not perceptual duplicate detection; cropped or re-encoded copies are outside the current hackathon backend.

## `GET /api/v1/sightings?caseId=...`

Roles:

```text
Police
NGO
```

Non-Police sighting objects are redacted/approximated where applicable.

## `GET /api/v1/sightings/:id`

Roles:

```text
Police
NGO
```

## `POST /api/v1/sightings/:id/verify`

Role:

```text
Police
```

Requires the sighting to already be:

```text
plausible
```

Transition:

```text
plausible → verified
```

This operation represents corroborated responder verification and creates activity/audit/timeline/family-safe events.

It is intentionally distinct from AI candidate review.

---

# AI match candidates

## `GET /api/v1/matches`

Role:

```text
Police
```

## `GET /api/v1/matches/:id`

Role:

```text
Police
```

## `POST /api/v1/matches/:id/review`

Role:

```text
Police
```

Example:

```json
{
  "state": "plausible",
  "note": "Reviewed visual/context factors; corroboration still required."
}
```

Allowed decisions:

```text
plausible
rejected
```

There is intentionally no:

```text
confirm_identity
```

When `plausible` is selected in PostgreSQL mode, the match and sighting are updated together in one transaction.

A second, contradictory review after a match is already reviewed returns `409 Conflict`.

---

# Organizations

## `GET /api/v1/organizations`

Returns synthetic verified partner organizations.

---

# Volunteer tasks

## `GET /api/v1/volunteer-tasks`

Roles:

```text
Citizen
Police
NGO
```

Citizen receives a safe subset/sanitized restricted task behavior.

## `PATCH /api/v1/volunteer-tasks/:id`

Roles:

```text
Police
NGO
```

Example:

```json
{
  "status": "completed",
  "team": "Team Lotus"
}
```

Mutation generates audit history.

---

# Activity feed

## `GET /api/v1/activities?limit=20`

Roles:

```text
Police
NGO
```

---

# Notifications

## `GET /api/v1/notifications?limit=30`

Role-filtered notification feed.

## `PATCH /api/v1/notifications/read-all`

Marks the current hackathon notification dataset read.

Notification receipts are a known simplification; production should track per-user/per-device delivery/read state.

---

# Family updates

## `GET /api/v1/family/cases/:id/updates`

Roles:

```text
Family (own case only)
Police
```

Family updates are deliberately privacy-safe and do not contain raw AI scores or precise citizen coordinates.

---

# Audit

## `GET /api/v1/audit?limit=100`

Role:

```text
Police
```

---

# Demo engine

Demo controls only exist when `DEMO_MODE=true`.

## `GET /api/v1/demo/state`

Roles:

```text
Police
NGO
```

## `POST /api/v1/demo/advance`

Roles:

```text
Police
NGO
```

Advances one prepared scenario event.

## `POST /api/v1/demo/reset`

Roles:

```text
Police
NGO
```

Restores the synthetic baseline.

---

# FastAPI AI contract

Separate service base:

```text
http://localhost:8000
```

Endpoints:

```text
GET  /health
GET  /v1/info
POST /v1/quality
POST /v1/candidates
```

Important semantics:

```text
candidate_ranking_not_identification
human_verification_required = true
production_model_loaded = false
```
