package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/project-asha/api/internal/models"
)

type AIClient struct {
	BaseURL string
	Client  *http.Client
}

type AIQuality struct {
	AssetID      string   `json:"asset_id"`
	Usable       bool     `json:"usable"`
	FaceDetected bool     `json:"face_detected"`
	ImageQuality float64  `json:"image_quality"`
	Warnings     []string `json:"warnings"`
	Note         string   `json:"note"`
}

type AIFactor struct {
	Name         string `json:"name"`
	Contribution int    `json:"contribution"`
}

type AICandidate struct {
	CaseID            string     `json:"case_id"`
	VisualSimilarity  float64    `json:"visual_similarity"`
	LeadScore         int        `json:"lead_score"`
	Factors           []AIFactor `json:"factors"`
	VerificationState string     `json:"verification_state"`
}

type AICandidates struct {
	SightingID string        `json:"sighting_id"`
	OutputType string        `json:"output_type"`
	Candidates []AICandidate `json:"candidates"`
}

func NewAIClient(baseURL string, timeout time.Duration) *AIClient {
	return &AIClient{BaseURL: strings.TrimRight(baseURL, "/"), Client: &http.Client{Timeout: timeout}}
}

func (a *AIClient) Health(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, a.BaseURL+"/health", nil)
	resp, err := a.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("ai health status %d", resp.StatusCode)
	}
	return nil
}

func (a *AIClient) Quality(ctx context.Context, assetID string) (AIQuality, error) {
	payload := map[string]string{"asset_id": assetID}
	var out AIQuality
	if err := a.post(ctx, "/v1/quality", payload, &out); err != nil {
		return out, err
	}
	return out, nil
}

func (a *AIClient) Candidates(ctx context.Context, sighting models.Sighting) (AICandidates, error) {
	payload := map[string]any{
		"sighting_id":   sighting.ID,
		"case_scope":    "verified_active_cases",
		"image_quality": float64(sighting.ImageQuality) / 100,
		"location":      map[string]float64{"lat": sighting.Location.Lat, "lng": sighting.Location.Lng},
	}
	var out AICandidates
	if err := a.post(ctx, "/v1/candidates", payload, &out); err != nil {
		return out, err
	}
	return out, nil
}

func (a *AIClient) post(ctx context.Context, path string, payload any, out any) error {
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.BaseURL+path, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := a.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("ai %s status %d", path, resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func fallbackQuality(input int) AIQuality {
	q := input
	if q <= 0 {
		q = 86
	}
	return AIQuality{Usable: q >= 55, FaceDetected: true, ImageQuality: float64(q) / 100, Warnings: []string{}, Note: "API fallback decision-support output; no biometric identification performed."}
}

func fallbackCandidate(s models.Sighting) AICandidates {
	return AICandidates{SightingID: s.ID, OutputType: "candidate_ranking_not_identification", Candidates: []AICandidate{{CaseID: "MP-2026-04831", VisualSimilarity: .82, LeadScore: 78, VerificationState: "awaiting_human_review", Factors: []AIFactor{{Name: "visual_similarity", Contribution: 38}, {Name: "recency", Contribution: 13}, {Name: "geographic_plausibility", Contribution: 11}, {Name: "image_quality", Contribution: 9}, {Name: "duplicate_check", Contribution: 7}}}}}
}
