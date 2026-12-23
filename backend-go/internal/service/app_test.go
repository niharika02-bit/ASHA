package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/project-asha/api/internal/models"
	"github.com/project-asha/api/internal/repository"
)

func decisionSupportServer(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/health":
			_, _ = w.Write([]byte(`{"status":"ok"}`))
		case "/v1/quality":
			_ = json.NewEncoder(w).Encode(AIQuality{AssetID: "test", Usable: true, FaceDetected: true, ImageQuality: .92})
		case "/v1/candidates":
			_ = json.NewEncoder(w).Encode(AICandidates{SightingID: "test", OutputType: "candidate_ranking_not_identification", Candidates: []AICandidate{{CaseID: "MP-2026-04831", VisualSimilarity: .87, LeadScore: 84, VerificationState: "awaiting_human_review", Factors: []AIFactor{{Name: "visual_similarity", Contribution: 42}}}}})
		default:
			http.NotFound(w, r)
		}
	}))
}

func testApp(t *testing.T) (*App, *repository.MemoryStore) {
	t.Helper()
	aiServer := decisionSupportServer(t)
	t.Cleanup(aiServer.Close)
	store := repository.NewMemoryStore()
	return NewApp(store, NewAIClient(aiServer.URL, time.Second)), store
}

func TestCreateSightingRequiresActiveConsentForCandidate(t *testing.T) {
	app, store := testApp(t)
	ctx := context.Background()
	consent, err := store.GetConsent(ctx, "MP-2026-04831")
	if err != nil {
		t.Fatal(err)
	}
	consent.FacialMatching = false
	if _, err := store.UpsertConsent(ctx, consent); err != nil {
		t.Fatal(err)
	}
	before, _ := store.ListMatches(ctx)

	caseID := "MP-2026-04831"
	_, match, err := app.CreateSighting(ctx, models.CreateSightingRequest{CaseID: &caseID, Location: models.GeoPoint{Lat: 28.635, Lng: 77.221, Label: "Barakhamba Road"}, ImageQuality: 92, AssetID: "asset-test.png"}, "citizen-test", "Citizen")
	if err != nil {
		t.Fatal(err)
	}
	if match != nil {
		t.Fatalf("candidate should be suppressed when facial matching consent=false: %+v", match)
	}
	after, _ := store.ListMatches(ctx)
	if len(after) != len(before) {
		t.Fatalf("match count changed despite consent=false: before=%d after=%d", len(before), len(after))
	}

	consent.FacialMatching = true
	if _, err := store.UpsertConsent(ctx, consent); err != nil {
		t.Fatal(err)
	}
	_, match, err = app.CreateSighting(ctx, models.CreateSightingRequest{CaseID: &caseID, Location: models.GeoPoint{Lat: 28.635, Lng: 77.221, Label: "Barakhamba Road"}, ImageQuality: 92, AssetID: "asset-test-2.png"}, "citizen-test", "Citizen")
	if err != nil {
		t.Fatal(err)
	}
	if match == nil || match.CaseID != caseID || match.State != "unverified" {
		t.Fatalf("expected human-review candidate after consent=true, got %+v", match)
	}
}

func TestCaseWorkflowAndSafeClosure(t *testing.T) {
	app, store := testApp(t)
	ctx := context.Background()
	created, err := app.CreateCase(ctx, models.CreateCaseRequest{
		Name: "Synthetic Test Person", Age: 21, Risk: "high", LastSeenAt: "2026-08-19T18:00:00+05:30",
		LastSeen: models.GeoPoint{Lat: 28.63, Lng: 77.22, Label: "Central Delhi"}, Clothing: "Blue shirt", Height: "170 cm",
	}, "family-test", "Family")
	if err != nil {
		t.Fatal(err)
	}
	if created.Status != "under-review" {
		t.Fatalf("new case status=%s", created.Status)
	}
	if _, err := app.SetCaseStatus(ctx, created.ID, "active-search", "officer-test", "Police"); err == nil {
		t.Fatal("under-review -> active-search should require verification first")
	}
	if _, err := app.SetCaseStatus(ctx, created.ID, "verified", "officer-test", "Police"); err != nil {
		t.Fatal(err)
	}
	if _, err := app.SetCaseStatus(ctx, created.ID, "active-search", "officer-test", "Police"); err != nil {
		t.Fatal(err)
	}
	if _, err := app.SetCaseStatus(ctx, created.ID, "resolved", "officer-test", "Police"); err != nil {
		t.Fatal(err)
	}
	closed, err := store.GetCase(ctx, created.ID)
	if err != nil || closed.Status != "resolved" {
		t.Fatalf("case did not close: %+v err=%v", closed, err)
	}
	if _, err := app.SetCaseStatus(ctx, created.ID, "active-search", "officer-test", "Police"); err == nil {
		t.Fatal("resolved case should not silently reactivate")
	}
}

func TestHumanReviewIsIdempotent(t *testing.T) {
	app, store := testApp(t)
	ctx := context.Background()
	first, err := app.ReviewMatch(ctx, "M-2201", "plausible", "first review", "officer-test", "Police")
	if err != nil {
		t.Fatal(err)
	}
	second, err := app.ReviewMatch(ctx, "M-2201", "plausible", "duplicate click", "officer-test", "Police")
	if err != nil {
		t.Fatal(err)
	}
	if first.State != "plausible" || second.State != "plausible" {
		t.Fatalf("unexpected states: first=%s second=%s", first.State, second.State)
	}
	audit, _ := store.ListAudit(ctx, 100)
	count := 0
	for _, e := range audit {
		if e.Action == "match.review.plausible" && e.EntityID == "M-2201" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("idempotent review should write one audit event, got %d", count)
	}
}

func TestExactAssetDuplicateIsSuppressedBeforeCandidateGeneration(t *testing.T) {
	app, store := testApp(t)
	ctx := context.Background()
	caseID := "MP-2026-04831"
	request := models.CreateSightingRequest{
		CaseID:       &caseID,
		Location:     models.GeoPoint{Lat: 28.635, Lng: 77.221, Label: "Barakhamba Road"},
		ImageQuality: 92,
		AssetID:      "asset-duplicate-test.png",
	}

	first, firstMatch, err := app.CreateSighting(ctx, request, "citizen-test", "Citizen")
	if err != nil {
		t.Fatal(err)
	}
	if firstMatch == nil {
		t.Fatal("first sighting should be eligible for candidate generation")
	}

	second, secondMatch, err := app.CreateSighting(ctx, request, "citizen-test", "Citizen")
	if err != nil {
		t.Fatal(err)
	}
	if second.State != "duplicate" || second.DuplicateOf == nil || *second.DuplicateOf != first.ID {
		t.Fatalf("expected duplicate linked to %s, got %+v", first.ID, second)
	}
	if secondMatch != nil {
		t.Fatalf("duplicate must not generate another candidate: %+v", secondMatch)
	}

	matches, _ := store.ListMatches(ctx)
	count := 0
	for _, match := range matches {
		if match.SightingID == first.ID || match.SightingID == second.ID {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("expected one generated candidate across duplicate submissions, got %d", count)
	}
}
