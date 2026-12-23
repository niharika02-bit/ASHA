package api

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/project-asha/api/internal/config"
	"github.com/project-asha/api/internal/repository"
	"github.com/project-asha/api/internal/service"
)

func testServer() (Server, *repository.MemoryStore) {
	store := repository.NewMemoryStore()
	ai := service.NewAIClient("http://127.0.0.1:1", 10*time.Millisecond)
	cfg := config.Config{AllowedOrigin: "http://localhost:3000", DemoMode: true, RequestTimeout: 10 * time.Millisecond}
	return Server{Config: cfg, Store: store, App: service.NewApp(store, ai), AI: ai}, store
}

func req(t *testing.T, r http.Handler, method, path, role string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var b *bytes.Reader
	if body == nil {
		b = bytes.NewReader(nil)
	} else {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		b = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, b)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Asha-Role", role)
	if role == "Family" {
		req.Header.Set("X-Asha-User", "mehra-family")
	} else {
		req.Header.Set("X-Asha-User", "test-user")
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestRoleProtectionAndPublicConsent(t *testing.T) {
	s, _ := testServer()
	r := s.Router()
	if w := req(t, r, http.MethodGet, "/api/v1/matches", "Citizen", nil); w.Code != http.StatusForbidden {
		t.Fatalf("citizen matches status=%d", w.Code)
	}
	if w := req(t, r, http.MethodGet, "/api/v1/matches", "Police", nil); w.Code != http.StatusOK {
		t.Fatalf("police matches status=%d body=%s", w.Code, w.Body.String())
	}
	w := req(t, r, http.MethodGet, "/api/v1/cases", "Citizen", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("cases status=%d", w.Code)
	}
	var cases []map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 2 {
		t.Fatalf("expected 2 public-consented demo cases, got %d", len(cases))
	}
	if w := req(t, r, http.MethodGet, "/api/v1/cases/MP-2026-04798", "Citizen", nil); w.Code != http.StatusForbidden {
		t.Fatalf("private case expected 403, got %d", w.Code)
	}
}

func TestFamilyTimelineIsFiltered(t *testing.T) {
	s, _ := testServer()
	r := s.Router()
	w := req(t, r, http.MethodGet, "/api/v1/cases/MP-2026-04831/timeline", "Family", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d", w.Code)
	}
	var events []map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &events); err != nil {
		t.Fatal(err)
	}
	for _, e := range events {
		if e["visibility"] != "family" {
			t.Fatalf("family received responder event: %#v", e)
		}
	}
}

func TestCitizenSightingDoesNotRevealCandidate(t *testing.T) {
	s, _ := testServer()
	r := s.Router()
	payload := map[string]any{"caseId": "MP-2026-04831", "location": map[string]any{"lat": 28.635, "lng": 77.221, "label": "Barakhamba Road"}, "imageQuality": 92, "assetId": "test-asset"}
	w := req(t, r, http.MethodPost, "/api/v1/sightings", "Citizen", payload)
	if w.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	body := w.Body.String()
	if strings.Contains(body, "candidateGenerated") || strings.Contains(body, "\"candidate\"") {
		t.Fatalf("citizen response leaked candidate state: %s", body)
	}
}

func TestReviewPersistsAndClosureLeavesActiveMatching(t *testing.T) {
	s, store := testServer()
	r := s.Router()
	w := req(t, r, http.MethodPost, "/api/v1/matches/M-2201/review", "Police", map[string]any{"state": "plausible", "note": "test review"})
	if w.Code != http.StatusOK {
		t.Fatalf("review status=%d body=%s", w.Code, w.Body.String())
	}
	m, err := store.GetMatch(httptest.NewRequest(http.MethodGet, "/", nil).Context(), "M-2201")
	if err != nil || m.State != "plausible" {
		t.Fatalf("review not persisted: %+v err=%v", m, err)
	}
	w = req(t, r, http.MethodPatch, "/api/v1/cases/MP-2026-04831/status", "Police", map[string]any{"status": "resolved"})
	if w.Code != http.StatusOK {
		t.Fatalf("close status=%d body=%s", w.Code, w.Body.String())
	}
	matches, _ := store.ListMatches(httptest.NewRequest(http.MethodGet, "/", nil).Context())
	for _, candidate := range matches {
		if candidate.CaseID == "MP-2026-04831" {
			t.Fatalf("resolved case remained in active matching: %+v", candidate)
		}
	}
}

func TestCitizenCannotReadCaseTimeline(t *testing.T) {
	s, _ := testServer()
	r := s.Router()
	w := req(t, r, http.MethodGet, "/api/v1/cases/MP-2026-04831/timeline", "Citizen", nil)
	if w.Code != http.StatusForbidden {
		t.Fatalf("citizen timeline expected 403, got %d", w.Code)
	}
}

func TestFacialMatchingConsentSuppressesCandidate(t *testing.T) {
	s, store := testServer()
	ctx := httptest.NewRequest(http.MethodGet, "/", nil).Context()
	consent, err := store.GetConsent(ctx, "MP-2026-04831")
	if err != nil {
		t.Fatal(err)
	}
	consent.FacialMatching = false
	if _, err := store.UpsertConsent(ctx, consent); err != nil {
		t.Fatal(err)
	}
	before, _ := store.ListMatches(ctx)
	w := req(t, s.Router(), http.MethodPost, "/api/v1/sightings", "Police", map[string]any{
		"caseId":       "MP-2026-04831",
		"location":     map[string]any{"lat": 28.635, "lng": 77.221, "label": "Barakhamba Road"},
		"imageQuality": 92,
		"assetId":      "test-asset",
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if generated, _ := body["candidateGenerated"].(bool); generated {
		t.Fatalf("candidate was generated despite facial matching consent=false: %s", w.Body.String())
	}
	after, _ := store.ListMatches(ctx)
	if len(after) != len(before) {
		t.Fatalf("candidate store changed despite consent=false: before=%d after=%d", len(before), len(after))
	}
}

func TestPrivateMediaUpload(t *testing.T) {
	s, _ := testServer()
	media, err := service.NewMediaStore(t.TempDir(), 1024*1024)
	if err != nil {
		t.Fatal(err)
	}
	s.Media = media

	png, err := base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAusB9Y9ZP4sAAAAASUVORK5CYII=")
	if err != nil {
		t.Fatal(err)
	}
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField("purpose", "sighting"); err != nil {
		t.Fatal(err)
	}
	part, err := writer.CreateFormFile("file", "sighting.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(png); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/media", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("X-Asha-Role", "Citizen")
	w := httptest.NewRecorder()
	s.Router().ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("media upload status=%d body=%s", w.Code, w.Body.String())
	}
	var asset struct {
		AssetID string `json:"assetId"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &asset); err != nil {
		t.Fatal(err)
	}
	if asset.AssetID == "" || !media.Exists(asset.AssetID) {
		t.Fatalf("media asset was not stored: %q", asset.AssetID)
	}
	meta, err := media.Metadata(asset.AssetID)
	if err != nil {
		t.Fatalf("media metadata was not persisted: %v", err)
	}
	if meta.Purpose != "sighting" {
		t.Fatalf("unexpected media purpose: %q", meta.Purpose)
	}
}

func TestConsentPUTCORSPreflight(t *testing.T) {
	s, _ := testServer()
	req := httptest.NewRequest(http.MethodOptions, "/api/v1/cases/MP-2026-04831/consent", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	w := httptest.NewRecorder()
	s.Router().ServeHTTP(w, req)
	if w.Code != http.StatusNoContent {
		t.Fatalf("preflight status=%d", w.Code)
	}
	if !strings.Contains(w.Header().Get("Access-Control-Allow-Methods"), "PUT") {
		t.Fatalf("PUT missing from CORS methods: %s", w.Header().Get("Access-Control-Allow-Methods"))
	}
}

func TestFamilyCannotReadAnotherFamilyCase(t *testing.T) {
	s, _ := testServer()
	r := s.Router()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/cases/MP-2026-04812", nil)
	req.Header.Set("X-Asha-Role", "Family")
	req.Header.Set("X-Asha-User", "mehra-family")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected cross-family case access to be forbidden, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestSightingRequiresPlausibleBeforeVerification(t *testing.T) {
	s, store := testServer()
	r := s.Router()
	w := req(t, r, http.MethodPost, "/api/v1/sightings/S-1042/verify", "Police", nil)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected unverified sighting verification to fail, got %d body=%s", w.Code, w.Body.String())
	}
	if _, err := store.ReviewMatch(context.Background(), "M-2201", "plausible", "officer-test"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.UpdateSightingState(context.Background(), "S-1042", "plausible"); err != nil {
		t.Fatal(err)
	}
	w = req(t, r, http.MethodPost, "/api/v1/sightings/S-1042/verify", "Police", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected plausible sighting verification to succeed, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestCitizenCannotSubmitAgainstPrivateCase(t *testing.T) {
	s, _ := testServer()
	payload := map[string]any{
		"caseId":       "MP-2026-04798",
		"location":     map[string]any{"lat": 28.57, "lng": 77.12, "label": "Munirka"},
		"imageQuality": 88,
		"assetId":      "synthetic-private-case",
	}
	w := req(t, s.Router(), http.MethodPost, "/api/v1/sightings", "Citizen", payload)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected private case targeting to be forbidden, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestInvalidCaseTransitionReturnsConflict(t *testing.T) {
	s, _ := testServer()
	w := req(t, s.Router(), http.MethodPatch, "/api/v1/cases/MP-2026-04772/status", "Police", map[string]any{"status": "active-search"})
	if w.Code != http.StatusConflict {
		t.Fatalf("expected invalid workflow transition to return 409, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestOperationalResponsesCarryRequestAndSecurityHeaders(t *testing.T) {
	s, _ := testServer()
	w := req(t, s.Router(), http.MethodGet, "/health", "Citizen", nil)
	if w.Header().Get("X-Request-ID") == "" {
		t.Fatal("expected X-Request-ID header")
	}
	if w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("unexpected X-Content-Type-Options: %q", w.Header().Get("X-Content-Type-Options"))
	}
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("unexpected Cache-Control: %q", w.Header().Get("Cache-Control"))
	}
}

func TestContradictorySecondReviewReturnsConflict(t *testing.T) {
	s, _ := testServer()
	r := s.Router()
	first := req(t, r, http.MethodPost, "/api/v1/matches/M-2201/review", "Police", map[string]any{"state": "plausible"})
	if first.Code != http.StatusOK {
		t.Fatalf("first review status=%d body=%s", first.Code, first.Body.String())
	}
	second := req(t, r, http.MethodPost, "/api/v1/matches/M-2201/review", "Police", map[string]any{"state": "rejected"})
	if second.Code != http.StatusConflict {
		t.Fatalf("expected contradictory second review 409, got %d body=%s", second.Code, second.Body.String())
	}
}
