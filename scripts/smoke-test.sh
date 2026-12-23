#!/usr/bin/env sh
set -eu
ROOT="${ASHA_API_ROOT:-http://localhost:8080}"
API="$ROOT/api/v1"
POLICE="X-Asha-Role: Police"
CITIZEN="X-Asha-Role: Citizen"
FAMILY="X-Asha-Role: Family"
OTHER_FAMILY_USER="X-Asha-User: another-family"

pass(){ printf '  [ok] %s\n' "$1"; }
fail(){ printf '  [fail] %s\n' "$1" >&2; exit 1; }
cleanup(){ rm -f /tmp/asha-smoke.png /tmp/asha-*.json /tmp/asha-headers.txt; }
trap cleanup EXIT INT TERM

printf '\nProject Asha full-stack API smoke test\n'
printf 'API: %s\n\n' "$ROOT"

curl -fsS -D /tmp/asha-headers.txt "$ROOT/health" >/dev/null && pass "API liveness" || fail "API health"
grep -qi '^X-Request-ID:' /tmp/asha-headers.txt && pass "Request tracing header" || fail "Missing X-Request-ID"
grep -qi '^X-Content-Type-Options: nosniff' /tmp/asha-headers.txt && pass "Security response headers" || fail "Missing nosniff header"
curl -fsS "$ROOT/ready" >/dev/null && pass "API readiness / repository" || fail "API readiness"
curl -fsS "$API/meta" | grep -q 'humanVerificationRequired' && pass "Runtime metadata exposes human-verification contract" || fail "API metadata"

curl -fsS -X POST -H "$POLICE" "$API/demo/reset" >/dev/null && pass "Demo baseline reset" || fail "Demo reset"

curl -fsS -H "$CITIZEN" "$API/cases" >/dev/null && pass "Citizen can read consented public cases" || fail "Citizen case list"
code="$(curl -sS -o /tmp/asha-timeline-denied.json -w '%{http_code}' -H "$CITIZEN" "$API/cases/MP-2026-04831/timeline")"
[ "$code" = "403" ] && pass "Citizen blocked from investigation timeline" || fail "Expected Citizen timeline 403; got $code"
code="$(curl -sS -o /tmp/asha-match-denied.json -w '%{http_code}' -H "$CITIZEN" "$API/matches")"
[ "$code" = "403" ] && pass "Citizen blocked from AI match queue" || fail "Expected Citizen /matches 403; got $code"
code="$(curl -sS -o /tmp/asha-private-case.json -w '%{http_code}' -H "$CITIZEN" "$API/cases/MP-2026-04798")"
[ "$code" = "403" ] && pass "Private case visibility enforced server-side" || fail "Expected private case 403; got $code"

curl -fsS -H "$POLICE" "$API/matches" >/dev/null && pass "Police can read match queue" || fail "Police match queue"
curl -fsS -H "$FAMILY" -H 'X-Asha-User: mehra-family' "$API/family/cases/MP-2026-04831/updates" >/dev/null && pass "Owning family receives privacy-safe update feed" || fail "Family updates"
code="$(curl -sS -o /tmp/asha-transition.json -w '%{http_code}' -X PATCH -H "$POLICE" -H 'Content-Type: application/json' -d '{"status":"active-search"}' "$API/cases/MP-2026-04772/status")"
[ "$code" = "409" ] && pass "Invalid case state transition returns conflict" || fail "Expected invalid transition 409; got $code"

# A synthetic PNG is used only to exercise private upload storage. No real person's image is required.
printf '\211PNG\r\n\032\nASHA-SYNTHETIC-SMOKE' > /tmp/asha-smoke.png
media_response="$(curl -fsS -H "$CITIZEN" -F 'purpose=sighting' -F 'file=@/tmp/asha-smoke.png;type=image/png' "$API/media")" || fail "Private media upload"
asset_id="$(printf '%s' "$media_response" | sed -n 's/.*"assetId":"\([^"]*\)".*/\1/p')"
[ -n "$asset_id" ] && pass "Private media upload returns opaque asset ID" || fail "Media response missing assetId"

body="{\"caseId\":\"MP-2026-04831\",\"location\":{\"lat\":28.635,\"lng\":77.221,\"label\":\"Barakhamba Road\"},\"direction\":\"East\",\"notes\":\"Synthetic smoke-test sighting\",\"imageQuality\":90,\"assetId\":\"$asset_id\"}"
response="$(curl -fsS -H "$CITIZEN" -H 'Content-Type: application/json' -d "$body" "$API/sightings")" || fail "Citizen sighting submission"
printf '%s' "$response" | grep -q 'candidateGenerated' && fail "Citizen response leaked candidate-generation state"
pass "Citizen sighting persists without leaking match outcome"

duplicate_response="$(curl -fsS -H "$CITIZEN" -H 'Content-Type: application/json' -d "$body" "$API/sightings")" || fail "Duplicate sighting submission"
printf '%s' "$duplicate_response" | grep -q '"state":"duplicate"' && pass "Exact-asset retry is suppressed before another AI run" || fail "Duplicate sighting was not marked duplicate"

private_body="{\"caseId\":\"MP-2026-04798\",\"location\":{\"lat\":28.57,\"lng\":77.12,\"label\":\"Munirka\"},\"imageQuality\":90,\"assetId\":\"$asset_id\"}"
code="$(curl -sS -o /tmp/asha-private-sighting.json -w '%{http_code}' -H "$CITIZEN" -H 'Content-Type: application/json' -d "$private_body" "$API/sightings")"
[ "$code" = "403" ] && pass "Citizen cannot target a non-public case by guessed ID" || fail "Expected private-case sighting 403; got $code"

curl -fsS -X POST -H "$POLICE" -H 'Content-Type: application/json' -d '{"state":"plausible","note":"smoke test human review"}' "$API/matches/M-2201/review" >/dev/null && pass "Human candidate review persists" || fail "Match review"
curl -fsS -X POST -H "$POLICE" "$API/sightings/S-1042/verify" >/dev/null && pass "Plausible sighting can be separately verified" || fail "Sighting verification"
curl -fsS -H "$POLICE" "$API/audit?limit=30" | grep -q 'sighting.verify' && pass "Audit trail records verification" || fail "Audit trail verification event"

curl -fsS -X POST -H "$POLICE" "$API/demo/advance" >/dev/null && pass "Server-side demo engine advances" || fail "Demo advance"
curl -fsS -X POST -H "$POLICE" "$API/demo/reset" >/dev/null && pass "Demo state restored for presentation" || fail "Final demo reset"
printf '\nAll Project Asha smoke checks passed.\n'
