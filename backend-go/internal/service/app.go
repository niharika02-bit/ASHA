package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"sync/atomic"
	"time"

	"github.com/project-asha/api/internal/models"
	"github.com/project-asha/api/internal/repository"
)

var (
	ErrInvalidCaseTransition = errors.New("invalid case transition")
	ErrMatchAlreadyReviewed  = errors.New("match has already been reviewed")
)

type App struct {
	Store repository.Store
	AI    *AIClient
	seq   atomic.Uint64
}

func NewApp(store repository.Store, ai *AIClient) *App { return &App{Store: store, AI: ai} }

func (a *App) nextID(prefix string) string {
	return fmt.Sprintf("%s-%d-%02d", prefix, time.Now().UnixMilli(), a.seq.Add(1)%100)
}

func (a *App) CreateCase(ctx context.Context, in models.CreateCaseRequest, actorID, role string) (models.Case, error) {
	lastSeenAt, err := time.Parse(time.RFC3339, in.LastSeenAt)
	if err != nil {
		return models.Case{}, fmt.Errorf("lastSeenAt must be RFC3339: %w", err)
	}
	if !validPoint(in.LastSeen) {
		return models.Case{}, errors.New("invalid last-seen coordinates")
	}
	c := models.Case{ID: a.nextID("MP-2026"), OwnerUserID: actorID, Name: strings.TrimSpace(in.Name), Age: in.Age, Status: "under-review", Risk: in.Risk, LastSeenAt: lastSeenAt, LastSeen: in.LastSeen, Clothing: in.Clothing, Height: in.Height, Medical: in.Medical, Identifiers: in.Identifiers, ReferenceAssetIDs: in.ReferenceAssetIDs, ImageTone: in.ImageTone}
	if c.ImageTone == "" {
		c.ImageTone = "amber"
	}
	out, err := a.Store.CreateCase(ctx, c)
	if err != nil {
		return models.Case{}, err
	}
	_ = a.Store.CreateAudit(ctx, models.AuditEvent{ID: a.nextID("A"), ActorID: actorID, ActorRole: role, Action: "case.create", Entity: "case", EntityID: c.ID, Detail: "Case registered in under-review state", CreatedAt: time.Now()})
	_ = a.Store.CreateTimelineEvent(ctx, models.TimelineEvent{ID: a.nextID("T"), CaseID: c.ID, Title: "Case registered", Detail: "Case received and awaiting authorized verification", CreatedAt: time.Now(), Visibility: "family"})
	return out, nil
}

func (a *App) SetConsent(ctx context.Context, record models.ConsentRecord, actorID, role string) (models.ConsentRecord, error) {
	if _, err := a.Store.GetCase(ctx, record.CaseID); err != nil {
		return models.ConsentRecord{}, err
	}
	out, err := a.Store.UpsertConsent(ctx, record)
	if err != nil {
		return models.ConsentRecord{}, err
	}
	detail := fmt.Sprintf("public=%t facialMatching=%t localAlerts=%t partnerSharing=%t", out.PublicProfile, out.FacialMatching, out.LocalAlerts, out.PartnerSharing)
	_ = a.Store.CreateAudit(ctx, models.AuditEvent{ID: a.nextID("A"), ActorID: actorID, ActorRole: role, Action: "consent.update", Entity: "case", EntityID: record.CaseID, Detail: detail, CreatedAt: time.Now()})
	return out, nil
}

func (a *App) CreateSighting(ctx context.Context, in models.CreateSightingRequest, actorID, role string) (models.Sighting, *models.MatchCandidate, error) {
	if !validPoint(in.Location) {
		return models.Sighting{}, nil, errors.New("invalid sighting coordinates")
	}
	if in.CaseID != nil {
		if _, err := a.Store.GetCase(ctx, *in.CaseID); err != nil {
			return models.Sighting{}, nil, fmt.Errorf("referenced case not found: %w", err)
		}
	}
	id := a.nextID("S")
	assetID := in.AssetID
	if assetID == "" {
		assetID = "asset-" + id
	}

	// Exact-asset duplicate suppression protects the operational queue from
	// retries/double-submits without pretending to solve perceptual duplicate
	// detection. Cropped/edited copies remain future AI work.
	if strings.TrimSpace(in.AssetID) != "" {
		existingSightings, err := a.Store.ListSightings(ctx, "")
		if err != nil {
			return models.Sighting{}, nil, err
		}
		for _, existing := range existingSightings {
			if existing.AssetID != assetID || existing.State == "duplicate" {
				continue
			}
			duplicateOf := existing.ID
			q := in.ImageQuality
			if q == 0 {
				q = existing.ImageQuality
			}
			duplicate := models.Sighting{
				ID: id, CaseID: in.CaseID, CreatedAt: time.Now(), Location: in.Location,
				State: "duplicate", Direction: strings.TrimSpace(in.Direction), Notes: strings.TrimSpace(in.Notes),
				ImageQuality: q, PreciseRestricted: true, AssetID: assetID, DuplicateOf: &duplicateOf,
			}
			out, err := a.Store.CreateSighting(ctx, duplicate)
			if err != nil {
				return models.Sighting{}, nil, err
			}
			_ = a.Store.CreateActivity(ctx, models.ActivityEvent{ID: a.nextID("E"), Type: "Sighting", Title: "Duplicate sighting suppressed", Detail: "Repeated upload linked to " + existing.ID + " · no new AI candidate generated", Time: "Just now", Priority: "information"})
			_ = a.Store.CreateAudit(ctx, models.AuditEvent{ID: a.nextID("A"), ActorID: actorID, ActorRole: role, Action: "sighting.duplicate.suppressed", Entity: "sighting", EntityID: duplicate.ID, Detail: "Exact uploaded asset already existed as " + existing.ID, CreatedAt: time.Now()})
			return out, nil, nil
		}
	}

	quality, err := a.AI.Quality(ctx, assetID)
	if err != nil {
		quality = fallbackQuality(in.ImageQuality)
	}
	q := int(math.Round(quality.ImageQuality * 100))
	if q == 0 {
		q = in.ImageQuality
	}
	if q == 0 {
		q = 86
	}
	s := models.Sighting{ID: id, CaseID: in.CaseID, CreatedAt: time.Now(), Location: in.Location, State: "unverified", Direction: strings.TrimSpace(in.Direction), Notes: strings.TrimSpace(in.Notes), ImageQuality: q, PreciseRestricted: true, AssetID: assetID}
	out, err := a.Store.CreateSighting(ctx, s)
	if err != nil {
		return models.Sighting{}, nil, err
	}
	_ = a.Store.CreateActivity(ctx, models.ActivityEvent{ID: a.nextID("E"), Type: "Sighting", Title: "Citizen sighting received", Detail: s.Location.Label + " · exact location protected", Time: "Just now", Priority: "important"})
	_ = a.Store.CreateNotification(ctx, models.Notification{ID: a.nextID("N"), Priority: "important", Title: "New sighting inside active search zone", Detail: s.Location.Label + " area · precise coordinates restricted", Kind: "sighting", Created: time.Now()})
	_ = a.Store.CreateAudit(ctx, models.AuditEvent{ID: a.nextID("A"), ActorID: actorID, ActorRole: role, Action: "sighting.submit", Entity: "sighting", EntityID: s.ID, Detail: "Sighting submitted with precise location restricted", CreatedAt: time.Now()})

	if !quality.Usable || !quality.FaceDetected {
		return out, nil, nil
	}
	candidates, err := a.AI.Candidates(ctx, s)
	if err != nil {
		candidates = fallbackCandidate(s)
	}
	if len(candidates.Candidates) == 0 {
		return out, nil, nil
	}
	var selected *AICandidate
	for i := range candidates.Candidates {
		candidate := &candidates.Candidates[i]
		if s.CaseID != nil && candidate.CaseID != *s.CaseID {
			continue
		}
		caseRecord, err := a.Store.GetCase(ctx, candidate.CaseID)
		if err != nil || caseRecord.Status != "active-search" {
			continue
		}
		consent, err := a.Store.GetConsent(ctx, candidate.CaseID)
		if err != nil || !consent.FacialMatching {
			continue
		}
		selected = candidate
		break
	}
	if selected == nil {
		_ = a.Store.CreateAudit(ctx, models.AuditEvent{ID: a.nextID("A"), ActorID: "asha-system", ActorRole: "System", Action: "match.candidate.suppressed", Entity: "sighting", EntityID: s.ID, Detail: "AI candidate suppressed because the case was not active or did not permit facial similarity matching", CreatedAt: time.Now()})
		return out, nil, nil
	}
	ai := *selected
	reasons := make([]models.MatchReason, 0, len(ai.Factors))
	for _, f := range ai.Factors {
		reasons = append(reasons, models.MatchReason{Label: factorLabel(f.Name), Score: f.Contribution})
	}
	m := models.MatchCandidate{ID: a.nextID("M"), SightingID: s.ID, CaseID: ai.CaseID, Similarity: math.Round(ai.VisualSimilarity * 100), ImageQuality: s.ImageQuality, TimeRelevance: "High", DistancePlausibility: "Strong", DuplicateRisk: "Low", LeadScore: ai.LeadScore, State: "unverified", Reasons: reasons}
	created, err := a.Store.CreateMatch(ctx, m)
	if err != nil {
		return out, nil, err
	}
	_ = a.Store.CreateActivity(ctx, models.ActivityEvent{ID: a.nextID("E"), Type: "AI", Title: "Possible match generated", Detail: fmt.Sprintf("%s · %s · %.0f%% visual similarity", s.ID, m.CaseID, m.Similarity), Time: "Just now", Priority: "important"})
	_ = a.Store.CreateNotification(ctx, models.Notification{ID: a.nextID("N"), Priority: "important", Title: "Possible match ready for review", Detail: "AI-assisted candidate ranking complete · human review required", Kind: "match", Created: time.Now()})
	_ = a.Store.CreateTimelineEvent(ctx, models.TimelineEvent{ID: a.nextID("T"), CaseID: m.CaseID, Title: "AI candidate generated", Detail: "Possible candidate generated for authorized human review", CreatedAt: time.Now(), Visibility: "responder"})
	return out, &created, nil
}

func (a *App) ReviewMatch(ctx context.Context, id, state, note, actorID, role string) (models.MatchCandidate, error) {
	if state != "plausible" && state != "rejected" {
		return models.MatchCandidate{}, errors.New("invalid review state")
	}
	existing, err := a.Store.GetMatch(ctx, id)
	if err != nil {
		return models.MatchCandidate{}, err
	}
	if existing.State == state {
		return existing, nil
	}
	if existing.State != "unverified" {
		return models.MatchCandidate{}, ErrMatchAlreadyReviewed
	}
	sightingState := ""
	if state == "plausible" {
		sightingState = "plausible"
	}
	m, err := a.Store.ReviewMatchAndSetSightingState(ctx, id, state, actorID, sightingState)
	if err != nil {
		if errors.Is(err, repository.ErrConflict) {
			return models.MatchCandidate{}, ErrMatchAlreadyReviewed
		}
		return models.MatchCandidate{}, err
	}
	_ = a.Store.CreateAudit(ctx, models.AuditEvent{ID: a.nextID("A"), ActorID: actorID, ActorRole: role, Action: "match.review." + state, Entity: "match", EntityID: id, Detail: note, CreatedAt: time.Now()})
	if state == "plausible" {
		_ = a.Store.CreateActivity(ctx, models.ActivityEvent{ID: a.nextID("E"), Type: "Verification", Title: "Lead marked plausible", Detail: m.SightingID + " · authorized human review completed", Time: "Just now", Priority: "important"})
		_ = a.Store.CreateTimelineEvent(ctx, models.TimelineEvent{ID: a.nextID("T"), CaseID: m.CaseID, Title: "Lead marked plausible", Detail: "Authorized reviewer marked a candidate lead plausible; corroboration remains required", CreatedAt: time.Now(), Visibility: "responder"})
		_ = a.Store.CreateFamilyUpdate(ctx, models.FamilyUpdate{ID: a.nextID("FU"), CaseID: m.CaseID, Title: "Lead under review", Detail: "A new lead is being reviewed by the investigation team.", CreatedAt: time.Now()})
	}
	return m, nil
}

func (a *App) VerifySighting(ctx context.Context, id, actorID, role string) (models.Sighting, error) {
	s, err := a.Store.GetSighting(ctx, id)
	if err != nil {
		return models.Sighting{}, err
	}
	if s.State == "verified" {
		return s, nil
	}
	if s.State != "plausible" {
		return models.Sighting{}, errors.New("only a plausible sighting can be verified")
	}
	out, err := a.Store.UpdateSightingState(ctx, id, "verified")
	if err != nil {
		return models.Sighting{}, err
	}
	_ = a.Store.CreateAudit(ctx, models.AuditEvent{ID: a.nextID("A"), ActorID: actorID, ActorRole: role, Action: "sighting.verify", Entity: "sighting", EntityID: id, Detail: "Authorized responder verified a plausible sighting", CreatedAt: time.Now()})
	_ = a.Store.CreateActivity(ctx, models.ActivityEvent{ID: a.nextID("E"), Type: "Verification", Title: "Sighting verified", Detail: id + " · corroboration completed by authorized responder", Time: "Just now", Priority: "important"})
	if s.CaseID != nil {
		_ = a.Store.CreateTimelineEvent(ctx, models.TimelineEvent{ID: a.nextID("T"), CaseID: *s.CaseID, Title: "Sighting verified", Detail: "A corroborated sighting was verified by an authorized responder", CreatedAt: time.Now(), Visibility: "responder"})
		_ = a.Store.CreateFamilyUpdate(ctx, models.FamilyUpdate{ID: a.nextID("FU"), CaseID: *s.CaseID, Title: "Verified lead progressed", Detail: "A verified lead has progressed the search operation. Sensitive location details remain protected.", CreatedAt: time.Now()})
	}
	return out, nil
}

func (a *App) SetCaseStatus(ctx context.Context, id, status, actorID, role string) (models.Case, error) {
	allowed := map[string]bool{"verified": true, "active-search": true, "under-review": true, "resolved": true}
	if !allowed[status] {
		return models.Case{}, errors.New("invalid case status")
	}
	current, err := a.Store.GetCase(ctx, id)
	if err != nil {
		return models.Case{}, err
	}
	if current.Status == status {
		return current, nil
	}
	if !validCaseTransition(current.Status, status) {
		return models.Case{}, fmt.Errorf("%w: %s -> %s", ErrInvalidCaseTransition, current.Status, status)
	}
	c, err := a.Store.UpdateCaseStatus(ctx, id, status)
	if err != nil {
		return models.Case{}, err
	}
	if status == "resolved" {
		_ = a.Store.RemoveMatchesForCase(ctx, id)
	}
	_ = a.Store.CreateAudit(ctx, models.AuditEvent{ID: a.nextID("A"), ActorID: actorID, ActorRole: role, Action: "case.status." + status, Entity: "case", EntityID: id, Detail: "Case state changed by authorized responder", CreatedAt: time.Now()})
	title := "Case status updated"
	detail := "Investigation status updated."
	if status == "resolved" {
		title = "Case safely closed"
		detail = "Public alerts stopped and the case left active matching."
	}
	_ = a.Store.CreateTimelineEvent(ctx, models.TimelineEvent{ID: a.nextID("T"), CaseID: id, Title: title, Detail: detail, CreatedAt: time.Now(), Visibility: "family"})
	_ = a.Store.CreateFamilyUpdate(ctx, models.FamilyUpdate{ID: a.nextID("FU"), CaseID: id, Title: title, Detail: detail, CreatedAt: time.Now()})
	return c, nil
}

var demoMessages = []string{
	"Ready for the prepared Ananya scenario",
	"Verified case active · alert radius visible",
	"Citizen sighting received near Barakhamba Road",
	"Image quality passed · usable face detected",
	"Candidate retrieval complete · possible match ranked",
	"Human review requested · explainability available",
	"Officer marked lead plausible",
	"Search map updated from reviewed lead",
	"Volunteer Team Lotus assigned to Sector A2",
	"Family receives privacy-safe progress update",
}

func (a *App) ResetDemo(ctx context.Context) (models.DemoState, error) {
	if err := a.Store.ResetDemo(ctx); err != nil {
		return models.DemoState{}, err
	}
	state := models.DemoState{Step: 0, Running: false, UpdatedAt: time.Now(), Message: demoMessages[0]}
	_ = a.Store.SetDemoState(ctx, state)
	return state, nil
}
func (a *App) AdvanceDemo(ctx context.Context, actorID, role string) (models.DemoState, error) {
	state, err := a.Store.GetDemoState(ctx)
	if err != nil {
		return state, err
	}
	if state.Step >= 9 {
		state.Running = false
		return state, nil
	}
	state.Step++
	state.Running = state.Step < 9
	state.UpdatedAt = time.Now()
	state.Message = demoMessages[state.Step]
	switch state.Step {
	case 1:
		_, _ = a.Store.UpdateCaseStatus(ctx, "MP-2026-04831", "active-search")
	case 2:
		_ = a.Store.CreateActivity(ctx, models.ActivityEvent{ID: "DEMO-E-2", Type: "Sighting", Title: "Citizen sighting", Detail: "Barakhamba Road · exact location protected", Time: "Just now", Priority: "important"})
	case 3:
		_ = a.Store.CreateActivity(ctx, models.ActivityEvent{ID: "DEMO-E-3", Type: "AI", Title: "Sighting quality passed", Detail: "Image quality sufficient for candidate retrieval", Time: "Just now", Priority: "information"})
	case 4:
		_ = a.Store.CreateActivity(ctx, models.ActivityEvent{ID: "DEMO-E-4", Type: "AI", Title: "Possible match generated", Detail: "S-1042 · Ananya Mehra · 87% visual similarity", Time: "Just now", Priority: "important"})
	case 5:
		_ = a.Store.CreateNotification(ctx, models.Notification{ID: "DEMO-N-5", Priority: "important", Title: "Possible match ready for review", Detail: "Candidate ranking complete · authorized human review required", Kind: "match", Created: time.Now()})
	case 6:
		_, _ = a.ReviewMatch(ctx, "M-2201", "plausible", "Demo scenario human review", actorID, role)
	case 7:
		_ = a.Store.CreateActivity(ctx, models.ActivityEvent{ID: "DEMO-E-7", Type: "Alert", Title: "Search radius updated", Detail: "Reviewed lead changed the operational search area", Time: "Just now", Priority: "critical"})
	case 8:
		_, _ = a.Store.UpdateVolunteerTask(ctx, "V-02", "active", "Team Lotus")
		_ = a.Store.CreateActivity(ctx, models.ActivityEvent{ID: "DEMO-E-8", Type: "Volunteer", Title: "Search team assigned", Detail: "Team Lotus · Sector A2", Time: "Just now", Priority: "information"})
	case 9:
		_ = a.Store.CreateFamilyUpdate(ctx, models.FamilyUpdate{ID: "DEMO-FU-9", CaseID: "MP-2026-04831", Title: "Search operation progressed", Detail: "A search team has been assigned following review of a new lead.", CreatedAt: time.Now()})
	}
	if err := a.Store.SetDemoState(ctx, state); err != nil {
		return state, err
	}
	return state, nil
}

func RedactCase(c models.Case, role string) models.Case {
	if role == "Police" {
		return c
	}
	c.LastSeen.Lat = round(c.LastSeen.Lat, 2)
	c.LastSeen.Lng = round(c.LastSeen.Lng, 2)
	c.LastSeen.Label = approxLabel(c.LastSeen.Label)
	if role != "Police" {
		c.ReferenceAssetIDs = nil
	}
	if role == "Citizen" || role == "Hospital" {
		c.Medical = ""
		c.Identifiers = []string{}
	}
	return c
}

func RedactSighting(s models.Sighting, role string) models.Sighting {
	if role == "Police" {
		return s
	}
	s.Location.Lat = round(s.Location.Lat, 2)
	s.Location.Lng = round(s.Location.Lng, 2)
	s.Location.Label = approxLabel(s.Location.Label)
	s.Notes = ""
	s.AssetID = ""
	return s
}

func round(v float64, places int) float64 {
	p := math.Pow(10, float64(places))
	return math.Round(v*p) / p
}
func approxLabel(label string) string {
	if strings.Contains(strings.ToLower(label), "delhi") {
		return "Central Delhi area"
	}
	return label + " area"
}
func validCaseTransition(from, to string) bool {
	transitions := map[string]map[string]bool{
		"under-review":  {"verified": true},
		"verified":      {"active-search": true, "resolved": true},
		"active-search": {"verified": true, "resolved": true},
		"resolved":      {},
	}
	return transitions[from][to]
}

func validPoint(p models.GeoPoint) bool {
	return p.Lat >= -90 && p.Lat <= 90 && p.Lng >= -180 && p.Lng <= 180 && strings.TrimSpace(p.Label) != ""
}
func factorLabel(v string) string {
	switch v {
	case "visual_similarity":
		return "Strong visual similarity"
	case "recency":
		return "Recent sighting"
	case "geographic_plausibility":
		return "Plausible travel radius"
	case "image_quality":
		return "High-quality image"
	case "duplicate_check":
		return "No duplicate detected"
	default:
		return strings.ReplaceAll(v, "_", " ")
	}
}
