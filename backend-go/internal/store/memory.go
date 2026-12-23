package store

import (
	"errors"
	"github.com/project-asha/api/internal/models"
	"sync"
	"time"
)

type MemoryStore struct {
	mu      sync.RWMutex
	Cases   map[string]models.Case
	Matches map[string]models.MatchCandidate
}

func NewMemoryStore() *MemoryStore {
	lastSeen, _ := time.Parse(time.RFC3339, "2026-08-08T18:42:00+05:30")
	return &MemoryStore{Cases: map[string]models.Case{
		"MP-2026-04831": {ID: "MP-2026-04831", Name: "Ananya Mehra", Age: 19, Status: "active-search", Risk: "high", LastSeenAt: lastSeen, LastSeen: models.GeoPoint{Lat: 28.6315, Lng: 77.2167, Label: "Connaught Place, New Delhi"}, Clothing: "Cream kurta, navy jeans, white sneakers", Medical: "Carries an inhaler", Identifiers: []string{"Small crescent birthmark near left wrist", "Silver thread bracelet"}},
	}, Matches: map[string]models.MatchCandidate{
		"M-2201": {ID: "M-2201", SightingID: "S-1042", CaseID: "MP-2026-04831", Similarity: 87, LeadScore: 84, State: "unverified"},
	}}
}
func (s *MemoryStore) ListCases() []models.Case {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]models.Case, 0, len(s.Cases))
	for _, c := range s.Cases {
		out = append(out, c)
	}
	return out
}
func (s *MemoryStore) GetCase(id string) (models.Case, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.Cases[id]
	if !ok {
		return models.Case{}, errors.New("not found")
	}
	return c, nil
}
func (s *MemoryStore) ListMatches() []models.MatchCandidate {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]models.MatchCandidate, 0, len(s.Matches))
	for _, m := range s.Matches {
		out = append(out, m)
	}
	return out
}
func (s *MemoryStore) ReviewMatch(id, state, reviewer string) (models.MatchCandidate, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, ok := s.Matches[id]
	if !ok {
		return models.MatchCandidate{}, errors.New("not found")
	}
	m.State = state
	m.HumanReviewerID = &reviewer
	s.Matches[id] = m
	return m, nil
}
