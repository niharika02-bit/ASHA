package repository

import (
	"context"
	"sort"
	"sync"
	"time"

	"github.com/project-asha/api/internal/models"
)

type MemoryStore struct {
	mu            sync.RWMutex
	cases         map[string]models.Case
	consents      map[string]models.ConsentRecord
	sightings     map[string]models.Sighting
	matches       map[string]models.MatchCandidate
	organizations map[string]models.Organization
	volunteers    map[string]models.VolunteerTask
	activities    []models.ActivityEvent
	notifications []models.Notification
	familyUpdates []models.FamilyUpdate
	timeline      []models.TimelineEvent
	audit         []models.AuditEvent
	demo          models.DemoState
}

func NewMemoryStore() *MemoryStore {
	s := &MemoryStore{}
	s.seed()
	return s
}

func (s *MemoryStore) Mode() string               { return "memory" }
func (s *MemoryStore) Ping(context.Context) error { return nil }
func (s *MemoryStore) Close()                     {}

func parseTime(v string) time.Time {
	t, _ := time.Parse(time.RFC3339, v)
	return t
}

func (s *MemoryStore) seed() {
	now := time.Now()
	s.cases = map[string]models.Case{
		"MP-2026-04831": {ID: "MP-2026-04831", OwnerUserID: "mehra-family", Name: "Ananya Mehra", Age: 19, Status: "active-search", Risk: "high", LastSeenAt: parseTime("2026-08-08T18:42:00+05:30"), LastSeen: models.GeoPoint{Lat: 28.6315, Lng: 77.2167, Label: "Connaught Place, New Delhi"}, Clothing: "Cream kurta, navy jeans, white sneakers", Height: "165 cm", Medical: "Carries an inhaler", Identifiers: []string{"Small crescent birthmark near left wrist", "Silver thread bracelet"}, ImageTone: "amber"},
		"MP-2026-04812": {ID: "MP-2026-04812", OwnerUserID: "sethi-family", Name: "Kabir Sethi", Age: 16, Status: "verified", Risk: "medium", LastSeenAt: parseTime("2026-08-08T16:10:00+05:30"), LastSeen: models.GeoPoint{Lat: 28.6139, Lng: 77.2090, Label: "India Gate, New Delhi"}, Clothing: "Grey hoodie, black trousers", Height: "171 cm", Identifiers: []string{"Blue backpack"}, ImageTone: "blue"},
		"MP-2026-04798": {ID: "MP-2026-04798", OwnerUserID: "das-family", Name: "Meera Das", Age: 67, Status: "active-search", Risk: "high", LastSeenAt: parseTime("2026-08-08T14:22:00+05:30"), LastSeen: models.GeoPoint{Lat: 28.5562, Lng: 77.1000, Label: "Vasant Vihar, New Delhi"}, Clothing: "Green sari, beige shawl", Height: "157 cm", Medical: "May appear disoriented", Identifiers: []string{"Round glasses"}, ImageTone: "emerald"},
		"MP-2026-04772": {ID: "MP-2026-04772", OwnerUserID: "iyer-family", Name: "Rohan Iyer", Age: 24, Status: "under-review", Risk: "low", LastSeenAt: parseTime("2026-08-07T23:30:00+05:30"), LastSeen: models.GeoPoint{Lat: 28.5244, Lng: 77.1855, Label: "Saket, New Delhi"}, Clothing: "Black T-shirt, khaki trousers", Height: "178 cm", Identifiers: []string{"Canvas messenger bag"}, ImageTone: "slate"},
		"MP-2026-04761": {ID: "MP-2026-04761", OwnerUserID: "khan-family", Name: "Zoya Khan", Age: 14, Status: "verified", Risk: "high", LastSeenAt: parseTime("2026-08-07T19:05:00+05:30"), LastSeen: models.GeoPoint{Lat: 28.6519, Lng: 77.2315, Label: "Kashmere Gate, New Delhi"}, Clothing: "School uniform, maroon sweater", Height: "152 cm", Identifiers: []string{"Red water bottle"}, ImageTone: "rose"},
	}

	s.consents = map[string]models.ConsentRecord{
		"MP-2026-04831": {CaseID: "MP-2026-04831", PublicProfile: true, FacialMatching: true, LocalAlerts: true, PartnerSharing: true, UpdatedAt: now},
		"MP-2026-04812": {CaseID: "MP-2026-04812", PublicProfile: true, FacialMatching: true, LocalAlerts: true, PartnerSharing: false, UpdatedAt: now},
	}

	s.sightings = map[string]models.Sighting{
		"S-1042": {ID: "S-1042", CaseID: ptr("MP-2026-04831"), CreatedAt: now.Add(-2 * time.Minute), Location: models.GeoPoint{Lat: 28.635, Lng: 77.221, Label: "Barakhamba Road"}, State: "unverified", Direction: "East toward Mandi House", Notes: "Seen near metro exit", ImageQuality: 92, PreciseRestricted: true, AssetID: "demo-sighting-1042"},
		"S-1041": {ID: "S-1041", CaseID: ptr("MP-2026-04831"), CreatedAt: now.Add(-11 * time.Minute), Location: models.GeoPoint{Lat: 28.628, Lng: 77.219, Label: "Janpath"}, State: "plausible", ImageQuality: 81, PreciseRestricted: true},
		"S-1039": {ID: "S-1039", CaseID: ptr("MP-2026-04798"), CreatedAt: now.Add(-18 * time.Minute), Location: models.GeoPoint{Lat: 28.57, Lng: 77.12, Label: "Munirka"}, State: "verified", ImageQuality: 88, PreciseRestricted: true},
	}
	labels := []string{"Rajiv Chowk", "Patel Chowk", "Mandi House", "Karol Bagh"}
	for i := 0; i < 7; i++ {
		id := "S-" + itoa(1038-i)
		state := "unverified"
		if i%3 == 0 {
			state = "rejected"
		}
		sighting := models.Sighting{ID: id, CreatedAt: now.Add(-time.Duration(24+i*7) * time.Minute), Location: models.GeoPoint{Lat: 28.61 + float64(i)*.003, Lng: 77.20 - float64(i)*.002, Label: labels[i%len(labels)]}, State: state, ImageQuality: 70 + i*2, PreciseRestricted: true}
		// Two synthetic records demonstrate duplicate suppression in analytics without
		// attaching duplicate sightings to any candidate match.
		if id == "S-1037" {
			sighting.State = "duplicate"
			sighting.DuplicateOf = ptr("S-1041")
		}
		if id == "S-1035" {
			sighting.State = "duplicate"
			sighting.DuplicateOf = ptr("S-1039")
		}
		s.sightings[id] = sighting
	}

	s.matches = map[string]models.MatchCandidate{
		"M-2201": {ID: "M-2201", SightingID: "S-1042", CaseID: "MP-2026-04831", Similarity: 87, ImageQuality: 92, TimeRelevance: "High", DistancePlausibility: "Strong", DuplicateRisk: "Low", LeadScore: 84, State: "unverified", Reasons: []models.MatchReason{{Label: "Strong visual similarity", Score: 42}, {Label: "Recent sighting", Score: 14}, {Label: "Plausible travel radius", Score: 11}, {Label: "High-quality image", Score: 9}, {Label: "No duplicate detected", Score: 8}}},
		"M-2197": {ID: "M-2197", SightingID: "S-1041", CaseID: "MP-2026-04831", Similarity: 79, ImageQuality: 81, TimeRelevance: "High", DistancePlausibility: "Strong", DuplicateRisk: "Low", LeadScore: 76, State: "plausible", Reasons: []models.MatchReason{{Label: "Visual similarity", Score: 35}, {Label: "Recent sighting", Score: 14}, {Label: "Plausible travel radius", Score: 12}, {Label: "Usable image", Score: 8}, {Label: "No duplicate detected", Score: 7}}},
		"M-2188": {ID: "M-2188", SightingID: "S-1039", CaseID: "MP-2026-04798", Similarity: 74, ImageQuality: 88, TimeRelevance: "Medium", DistancePlausibility: "Moderate", DuplicateRisk: "Low", LeadScore: 69, State: "unverified", Reasons: []models.MatchReason{{Label: "Visual similarity", Score: 33}, {Label: "Image quality", Score: 10}, {Label: "Time relevance", Score: 9}, {Label: "Geographic plausibility", Score: 9}, {Label: "No duplicate", Score: 8}}},
		"M-2182": {ID: "M-2182", SightingID: "S-1036", CaseID: "MP-2026-04812", Similarity: 72, ImageQuality: 76, TimeRelevance: "Medium", DistancePlausibility: "Strong", DuplicateRisk: "Medium", LeadScore: 65, State: "unverified", Reasons: []models.MatchReason{{Label: "Visual similarity", Score: 31}, {Label: "Geographic plausibility", Score: 12}, {Label: "Time relevance", Score: 8}, {Label: "Image quality", Score: 7}, {Label: "Duplicate penalty", Score: 7}}},
		"M-2175": {ID: "M-2175", SightingID: "S-1034", CaseID: "MP-2026-04761", Similarity: 68, ImageQuality: 80, TimeRelevance: "Low", DistancePlausibility: "Weak", DuplicateRisk: "Low", LeadScore: 55, State: "rejected", Reasons: []models.MatchReason{{Label: "Visual similarity", Score: 30}, {Label: "Image quality", Score: 8}, {Label: "Time relevance", Score: 6}, {Label: "Geographic plausibility", Score: 4}, {Label: "No duplicate", Score: 7}}},
	}

	s.organizations = map[string]models.Organization{
		"O-01": {ID: "O-01", Name: "Central District Police", Type: "Police", Region: "New Delhi", Verified: true, Cases: 18, LastSync: "Just now"},
		"O-02": {ID: "O-02", Name: "Sahaay Civic Response", Type: "NGO", Region: "Delhi NCR", Verified: true, Cases: 7, LastSync: "3 min ago"},
		"O-03": {ID: "O-03", Name: "Lok Nayak Hospital", Type: "Hospital", Region: "Central Delhi", Verified: true, Cases: 2, LastSync: "12 min ago"},
		"O-04": {ID: "O-04", Name: "Seva Night Shelter", Type: "Shelter", Region: "Paharganj", Verified: true, Cases: 4, LastSync: "21 min ago"},
		"O-05": {ID: "O-05", Name: "Child Care Network", Type: "CCI", Region: "Delhi NCR", Verified: true, Cases: 5, LastSync: "34 min ago"},
	}

	s.volunteers = map[string]models.VolunteerTask{
		"V-01": {ID: "V-01", Sector: "A1", Team: "Team Yamuna", Status: "completed", Instruction: "Walk designated public route and report observations only."},
		"V-02": {ID: "V-02", Sector: "A2", Team: "Team Lotus", Status: "active", Instruction: "Cover public entrances around the metro corridor."},
		"V-03": {ID: "V-03", Sector: "A3", Team: "Unassigned", Status: "unassigned", Instruction: "Await coordinator assignment."},
		"V-04": {ID: "V-04", Sector: "B1", Team: "Responder-only", Status: "restricted", Instruction: "Restricted operational sector."},
	}
	teams := []string{"Asha", "Dilli", "Hope", "Nayi", "Sahara", "Udaan"}
	for i, team := range teams {
		status := "active"
		if i < 3 {
			status = "completed"
		}
		id := "V-" + two(i+5)
		s.volunteers[id] = models.VolunteerTask{ID: id, Sector: "C" + itoa(i+1), Team: "Team " + team, Status: status, Instruction: "Walk designated public route. Do not approach or follow anyone."}
	}

	s.activities = []models.ActivityEvent{
		{ID: "E-1", Type: "AI", Title: "Possible match generated", Detail: "Sighting S-1042 · Ananya Mehra · 87% visual similarity", Time: "Just now", Priority: "important"},
		{ID: "E-2", Type: "Sighting", Title: "Citizen sighting", Detail: "Barakhamba Road · exact location protected", Time: "2 min ago", Priority: "important"},
		{ID: "E-3", Type: "Verification", Title: "Verifier action", Detail: "Officer Rao marked S-1041 as plausible", Time: "6 min ago", Priority: "information"},
		{ID: "E-4", Type: "Volunteer", Title: "Sector coverage complete", Detail: "Team Yamuna · Sector A1", Time: "9 min ago", Priority: "information"},
		{ID: "E-5", Type: "Alert", Title: "Search radius updated", Detail: "Verified lead changed operational search area", Time: "12 min ago", Priority: "critical"},
	}
	for i := 0; i < 15; i++ {
		types := []string{"Case", "Sighting", "AI", "Organization"}
		titles := []string{"Case note added", "Sighting quality passed", "Candidate ranking refreshed", "Partner acknowledged alert"}
		details := []string{"Investigator timeline updated", "Image quality sufficient for review", "Uncertainty factors recalculated", "Coordination channel active"}
		s.activities = append(s.activities, models.ActivityEvent{ID: "E-" + itoa(i+6), Type: types[i%4], Title: titles[i%4], Detail: details[i%4], Time: itoa(18+i*4) + " min ago", Priority: "information"})
	}

	s.notifications = []models.Notification{
		{ID: "N-1", Priority: "critical", Title: "New sighting inside active search zone", Detail: "S-1042 · Barakhamba Road area · exact location restricted", Kind: "sighting", Read: false, Created: now.Add(-2 * time.Minute)},
		{ID: "N-2", Priority: "important", Title: "Possible match ready for review", Detail: "Candidate ranking complete · human review required", Kind: "match", Read: false, Created: now.Add(-3 * time.Minute)},
		{ID: "N-3", Priority: "important", Title: "Volunteer sector completed", Detail: "Team Yamuna completed public-route coverage in A1", Kind: "volunteer", Read: false, Created: now.Add(-10 * time.Minute)},
		{ID: "N-4", Priority: "information", Title: "Organization response received", Detail: "Lok Nayak Hospital acknowledged the active coordination request", Kind: "organization", Read: true, Created: now.Add(-15 * time.Minute)},
		{ID: "N-5", Priority: "information", Title: "Case visibility updated", Detail: "Public alert now uses approximate search area only", Kind: "privacy", Read: true, Created: now.Add(-20 * time.Minute)},
	}

	s.familyUpdates = []models.FamilyUpdate{
		{ID: "FU-4", CaseID: "MP-2026-04831", Title: "Search area adjusted", Detail: "Search area adjusted following a verified lead.", CreatedAt: parseTime("2026-08-08T20:42:00+05:30")},
		{ID: "FU-3", CaseID: "MP-2026-04831", Title: "Lead under review", Detail: "A new lead is being reviewed by the investigation team.", CreatedAt: parseTime("2026-08-08T20:19:00+05:30")},
		{ID: "FU-2", CaseID: "MP-2026-04831", Title: "Search team deployed", Detail: "A search team began coordinated coverage in Central Delhi.", CreatedAt: parseTime("2026-08-08T19:52:00+05:30")},
		{ID: "FU-1", CaseID: "MP-2026-04831", Title: "Local alert active", Detail: "Verified local alert activated.", CreatedAt: parseTime("2026-08-08T19:14:00+05:30")},
	}

	s.timeline = []models.TimelineEvent{
		{ID: "T-1", CaseID: "MP-2026-04831", Title: "Last confirmed sighting", Detail: "Connaught Place · confirmed by family", CreatedAt: parseTime("2026-08-08T18:42:00+05:30"), Visibility: "family"},
		{ID: "T-2", CaseID: "MP-2026-04831", Title: "Case registered", Detail: "Reference images and consent received", CreatedAt: parseTime("2026-08-08T19:04:00+05:30"), Visibility: "family"},
		{ID: "T-3", CaseID: "MP-2026-04831", Title: "Police verification completed", Detail: "Case approved for active search", CreatedAt: parseTime("2026-08-08T19:12:00+05:30"), Visibility: "family"},
		{ID: "T-4", CaseID: "MP-2026-04831", Title: "Local alert activated", Detail: "Targeted alert radius enabled", CreatedAt: parseTime("2026-08-08T19:14:00+05:30"), Visibility: "family"},
		{ID: "T-5", CaseID: "MP-2026-04831", Title: "First citizen sighting submitted", Detail: "Exact coordinates restricted", CreatedAt: parseTime("2026-08-08T19:38:00+05:30"), Visibility: "responder"},
		{ID: "T-6", CaseID: "MP-2026-04831", Title: "AI candidate generated", Detail: "Possible match · 87% visual similarity", CreatedAt: parseTime("2026-08-08T19:39:00+05:30"), Visibility: "responder"},
		{ID: "T-7", CaseID: "MP-2026-04831", Title: "Lead escalated for human review", Detail: "Awaiting authorized decision", CreatedAt: parseTime("2026-08-08T19:41:00+05:30"), Visibility: "responder"},
	}

	s.audit = []models.AuditEvent{
		{ID: "A-1", ActorID: "officer-rao", ActorRole: "Police", Action: "case.verify", Entity: "case", EntityID: "MP-2026-04831", Detail: "Verification completed before alert activation", CreatedAt: parseTime("2026-08-08T19:12:00+05:30")},
		{ID: "A-2", ActorID: "officer-rao", ActorRole: "Police", Action: "alert.activate", Entity: "case", EntityID: "MP-2026-04831", Detail: "Targeted local alert activated", CreatedAt: parseTime("2026-08-08T19:14:00+05:30")},
	}
	s.demo = models.DemoState{Step: 0, Running: false, UpdatedAt: now, Message: "Ready for the prepared Ananya scenario"}
}

func ptr(v string) *string { return &v }
func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	b := make([]byte, 0, 12)
	for v > 0 {
		b = append([]byte{byte('0' + v%10)}, b...)
		v /= 10
	}
	if neg {
		b = append([]byte{'-'}, b...)
	}
	return string(b)
}
func two(v int) string {
	if v < 10 {
		return "0" + itoa(v)
	}
	return itoa(v)
}

func (s *MemoryStore) ListCases(ctx context.Context) ([]models.Case, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]models.Case, 0, len(s.cases))
	for _, v := range s.cases {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID > out[j].ID })
	return out, nil
}
func (s *MemoryStore) GetCase(ctx context.Context, id string) (models.Case, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.cases[id]
	if !ok {
		return models.Case{}, ErrNotFound
	}
	return v, nil
}
func (s *MemoryStore) CreateCase(ctx context.Context, c models.Case) (models.Case, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cases[c.ID] = c
	return c, nil
}
func (s *MemoryStore) UpdateCaseStatus(ctx context.Context, id, status string) (models.Case, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.cases[id]
	if !ok {
		return models.Case{}, ErrNotFound
	}
	v.Status = status
	s.cases[id] = v
	return v, nil
}

func (s *MemoryStore) GetConsent(ctx context.Context, caseID string) (models.ConsentRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.consents[caseID]
	if !ok {
		return models.ConsentRecord{}, ErrNotFound
	}
	return v, nil
}
func (s *MemoryStore) UpsertConsent(ctx context.Context, record models.ConsentRecord) (models.ConsentRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.cases[record.CaseID]; !ok {
		return models.ConsentRecord{}, ErrNotFound
	}
	record.UpdatedAt = time.Now()
	s.consents[record.CaseID] = record
	return record, nil
}

func (s *MemoryStore) ListSightings(ctx context.Context, caseID string) ([]models.Sighting, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []models.Sighting{}
	for _, v := range s.sightings {
		if caseID == "" || (v.CaseID != nil && *v.CaseID == caseID) {
			out = append(out, v)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}
func (s *MemoryStore) GetSighting(ctx context.Context, id string) (models.Sighting, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.sightings[id]
	if !ok {
		return models.Sighting{}, ErrNotFound
	}
	return v, nil
}
func (s *MemoryStore) CreateSighting(ctx context.Context, v models.Sighting) (models.Sighting, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sightings[v.ID] = v
	return v, nil
}
func (s *MemoryStore) UpdateSightingState(ctx context.Context, id, state string) (models.Sighting, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.sightings[id]
	if !ok {
		return models.Sighting{}, ErrNotFound
	}
	v.State = state
	s.sightings[id] = v
	return v, nil
}

func (s *MemoryStore) ListMatches(ctx context.Context) ([]models.MatchCandidate, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]models.MatchCandidate, 0, len(s.matches))
	for _, v := range s.matches {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].LeadScore > out[j].LeadScore })
	return out, nil
}
func (s *MemoryStore) GetMatch(ctx context.Context, id string) (models.MatchCandidate, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.matches[id]
	if !ok {
		return models.MatchCandidate{}, ErrNotFound
	}
	return v, nil
}
func (s *MemoryStore) CreateMatch(ctx context.Context, v models.MatchCandidate) (models.MatchCandidate, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.matches[v.ID] = v
	return v, nil
}
func (s *MemoryStore) ReviewMatch(ctx context.Context, id, state, reviewer string) (models.MatchCandidate, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.matches[id]
	if !ok {
		return models.MatchCandidate{}, ErrNotFound
	}
	now := time.Now()
	v.State = state
	v.HumanReviewerID = &reviewer
	v.ReviewedAt = &now
	s.matches[id] = v
	return v, nil
}

func (s *MemoryStore) ReviewMatchAndSetSightingState(ctx context.Context, id, state, reviewer, sightingState string) (models.MatchCandidate, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.matches[id]
	if !ok {
		return models.MatchCandidate{}, ErrNotFound
	}
	if v.State != "unverified" {
		return models.MatchCandidate{}, ErrConflict
	}
	now := time.Now()
	v.State = state
	v.HumanReviewerID = &reviewer
	v.ReviewedAt = &now
	if sightingState != "" {
		sighting, ok := s.sightings[v.SightingID]
		if !ok {
			return models.MatchCandidate{}, ErrNotFound
		}
		sighting.State = sightingState
		s.sightings[v.SightingID] = sighting
	}
	s.matches[id] = v
	return v, nil
}

func (s *MemoryStore) RemoveMatchesForCase(ctx context.Context, caseID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, v := range s.matches {
		if v.CaseID == caseID {
			delete(s.matches, id)
		}
	}
	return nil
}

func (s *MemoryStore) ListOrganizations(ctx context.Context) ([]models.Organization, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]models.Organization, 0, len(s.organizations))
	for _, v := range s.organizations {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}
func (s *MemoryStore) ListVolunteerTasks(ctx context.Context) ([]models.VolunteerTask, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]models.VolunteerTask, 0, len(s.volunteers))
	for _, v := range s.volunteers {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Sector < out[j].Sector })
	return out, nil
}
func (s *MemoryStore) UpdateVolunteerTask(ctx context.Context, id, status, team string) (models.VolunteerTask, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.volunteers[id]
	if !ok {
		return models.VolunteerTask{}, ErrNotFound
	}
	if status != "" {
		v.Status = status
	}
	if team != "" {
		v.Team = team
	}
	s.volunteers[id] = v
	return v, nil
}
func (s *MemoryStore) ListActivities(ctx context.Context, limit int) ([]models.ActivityEvent, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if limit <= 0 || limit > len(s.activities) {
		limit = len(s.activities)
	}
	out := make([]models.ActivityEvent, limit)
	copy(out, s.activities[:limit])
	return out, nil
}
func (s *MemoryStore) CreateActivity(ctx context.Context, e models.ActivityEvent) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.activities = append([]models.ActivityEvent{e}, s.activities...)
	return nil
}
func (s *MemoryStore) ListNotifications(ctx context.Context, limit int) ([]models.Notification, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if limit <= 0 || limit > len(s.notifications) {
		limit = len(s.notifications)
	}
	out := make([]models.Notification, limit)
	copy(out, s.notifications[:limit])
	return out, nil
}
func (s *MemoryStore) CreateNotification(ctx context.Context, n models.Notification) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.notifications = append([]models.Notification{n}, s.notifications...)
	return nil
}
func (s *MemoryStore) MarkAllNotificationsRead(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.notifications {
		s.notifications[i].Read = true
	}
	return nil
}
func (s *MemoryStore) ListFamilyUpdates(ctx context.Context, caseID string) ([]models.FamilyUpdate, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []models.FamilyUpdate{}
	for _, v := range s.familyUpdates {
		if caseID == "" || v.CaseID == caseID {
			out = append(out, v)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}
func (s *MemoryStore) CreateFamilyUpdate(ctx context.Context, u models.FamilyUpdate) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.familyUpdates = append([]models.FamilyUpdate{u}, s.familyUpdates...)
	return nil
}
func (s *MemoryStore) ListTimeline(ctx context.Context, caseID string) ([]models.TimelineEvent, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []models.TimelineEvent{}
	for _, v := range s.timeline {
		if v.CaseID == caseID {
			out = append(out, v)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out, nil
}
func (s *MemoryStore) CreateTimelineEvent(ctx context.Context, e models.TimelineEvent) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.timeline = append(s.timeline, e)
	return nil
}
func (s *MemoryStore) ListAudit(ctx context.Context, limit int) ([]models.AuditEvent, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := append([]models.AuditEvent(nil), s.audit...)
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	if limit > 0 && limit < len(out) {
		out = out[:limit]
	}
	return out, nil
}
func (s *MemoryStore) CreateAudit(ctx context.Context, e models.AuditEvent) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.audit = append(s.audit, e)
	return nil
}

func (s *MemoryStore) DashboardSummary(ctx context.Context) (models.DashboardSummary, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	active := 0
	for _, c := range s.cases {
		if c.Status == "active-search" {
			active++
		}
	}
	newSightings := 0
	for _, v := range s.sightings {
		if time.Since(v.CreatedAt) <= time.Hour {
			newSightings++
		}
	}
	awaiting := 0
	for _, m := range s.matches {
		if m.State == "unverified" {
			awaiting++
		}
	}
	activeVol := 0
	for _, v := range s.volunteers {
		if v.Status == "active" || v.Status == "completed" {
			activeVol += 18
		}
	}
	return models.DashboardSummary{ActiveCases: active, NewSightings: newSightings, MatchesAwaiting: awaiting, ActiveVolunteers: activeVol, AverageTriageTime: "4m 18s", BackendMode: "memory", DatabaseConnected: true}, nil
}
func (s *MemoryStore) AnalyticsSummary(ctx context.Context) (models.AnalyticsSummary, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	verified, duplicates, qualityPassed := 0, 0, 0
	for _, v := range s.sightings {
		if v.State == "verified" {
			verified++
		}
		if v.State == "duplicate" {
			duplicates++
		}
		if v.State != "duplicate" && v.ImageQuality >= 55 {
			qualityPassed++
		}
	}
	active, resolved := 0, 0
	for _, v := range s.cases {
		if v.Status == "active-search" {
			active++
		}
		if v.Status == "resolved" {
			resolved++
		}
	}
	humanReviewed := 0
	for _, m := range s.matches {
		if m.State != "unverified" {
			humanReviewed++
		}
	}
	return models.AnalyticsSummary{ActiveCases: active, SightingsSubmitted: len(s.sightings), SightingsVerified: verified, DuplicatesSuppressed: duplicates, MedianReviewMinutes: 4, CasesResolved: resolved, AlertReach: 18420, VolunteerCoverageKM: 18.4, LeadFunnel: map[string]int{"submitted": len(s.sightings), "qualityPassed": qualityPassed, "candidateMatch": len(s.matches), "humanReviewed": humanReviewed, "verifiedLead": verified}, LeadSources: map[string]int{"citizen": 64, "hospital": 8, "shelter": 7, "police": 14, "ngo": 7}}, nil
}
func (s *MemoryStore) GetDemoState(ctx context.Context) (models.DemoState, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.demo, nil
}
func (s *MemoryStore) SetDemoState(ctx context.Context, v models.DemoState) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.demo = v
	return nil
}
func (s *MemoryStore) ResetDemo(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seedUnsafe()
	return nil
}
func (s *MemoryStore) seedUnsafe() {
	// seed expects to own the state. Rebuild using a temporary store to avoid recursive locking.
	t := &MemoryStore{}
	t.seed()
	s.cases = t.cases
	s.consents = t.consents
	s.sightings = t.sightings
	s.matches = t.matches
	s.organizations = t.organizations
	s.volunteers = t.volunteers
	s.activities = t.activities
	s.notifications = t.notifications
	s.familyUpdates = t.familyUpdates
	s.timeline = t.timeline
	s.audit = t.audit
	s.demo = t.demo
}
