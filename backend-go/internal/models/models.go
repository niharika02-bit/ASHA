package models

import "time"

type GeoPoint struct {
	Lat   float64 `json:"lat"`
	Lng   float64 `json:"lng"`
	Label string  `json:"label"`
}

type Case struct {
	ID                string    `json:"id"`
	OwnerUserID       string    `json:"-"`
	Name              string    `json:"name"`
	Age               int       `json:"age"`
	Status            string    `json:"status"`
	Risk              string    `json:"risk"`
	LastSeenAt        time.Time `json:"lastSeenAt"`
	LastSeen          GeoPoint  `json:"lastSeen"`
	Clothing          string    `json:"clothing"`
	Height            string    `json:"height"`
	Medical           string    `json:"medical,omitempty"`
	Identifiers       []string  `json:"identifiers"`
	ReferenceAssetIDs []string  `json:"referenceAssetIds,omitempty"`
	ImageTone         string    `json:"imageTone"`
}

type CreateCaseRequest struct {
	Name              string   `json:"name" binding:"required,min=2,max=120"`
	Age               int      `json:"age" binding:"required,min=0,max=120"`
	Risk              string   `json:"risk" binding:"required,oneof=critical high medium low"`
	LastSeenAt        string   `json:"lastSeenAt" binding:"required"`
	LastSeen          GeoPoint `json:"lastSeen" binding:"required"`
	Clothing          string   `json:"clothing" binding:"required,max=500"`
	Height            string   `json:"height" binding:"required,max=80"`
	Medical           string   `json:"medical,omitempty" binding:"max=500"`
	Identifiers       []string `json:"identifiers"`
	ReferenceAssetIDs []string `json:"referenceAssetIds,omitempty" binding:"max=8"`
	ImageTone         string   `json:"imageTone,omitempty"`
}

type ConsentRecord struct {
	CaseID         string    `json:"caseId"`
	PublicProfile  bool      `json:"publicProfile"`
	FacialMatching bool      `json:"facialMatching"`
	LocalAlerts    bool      `json:"localAlerts"`
	PartnerSharing bool      `json:"partnerSharing"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

type Sighting struct {
	ID                string    `json:"id"`
	CaseID            *string   `json:"caseId,omitempty"`
	CreatedAt         time.Time `json:"createdAt"`
	Location          GeoPoint  `json:"location"`
	State             string    `json:"state"`
	Direction         string    `json:"direction,omitempty"`
	Notes             string    `json:"notes,omitempty"`
	ImageQuality      int       `json:"imageQuality"`
	PreciseRestricted bool      `json:"preciseRestricted"`
	AssetID           string    `json:"assetId,omitempty"`
	DuplicateOf       *string   `json:"duplicateOf,omitempty"`
}

type CreateSightingRequest struct {
	CaseID       *string  `json:"caseId,omitempty"`
	Location     GeoPoint `json:"location" binding:"required"`
	Direction    string   `json:"direction,omitempty" binding:"max=200"`
	Notes        string   `json:"notes,omitempty" binding:"max=1200"`
	ImageQuality int      `json:"imageQuality,omitempty" binding:"omitempty,min=0,max=100"`
	AssetID      string   `json:"assetId,omitempty" binding:"max=200"`
}

type MatchReason struct {
	Label string `json:"label"`
	Score int    `json:"score"`
}

type MatchCandidate struct {
	ID                   string        `json:"id"`
	SightingID           string        `json:"sightingId"`
	CaseID               string        `json:"caseId"`
	Similarity           float64       `json:"similarity"`
	ImageQuality         int           `json:"imageQuality"`
	TimeRelevance        string        `json:"timeRelevance"`
	DistancePlausibility string        `json:"distancePlausibility"`
	DuplicateRisk        string        `json:"duplicateRisk"`
	LeadScore            int           `json:"leadScore"`
	State                string        `json:"state"`
	Reasons              []MatchReason `json:"reasons"`
	HumanReviewerID      *string       `json:"humanReviewerId,omitempty"`
	ReviewedAt           *time.Time    `json:"reviewedAt,omitempty"`
}

type ReviewDecision struct {
	State string `json:"state" binding:"required,oneof=plausible rejected"`
	Note  string `json:"note,omitempty" binding:"max=800"`
}

type Organization struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Region   string `json:"region"`
	Verified bool   `json:"verified"`
	Cases    int    `json:"cases"`
	LastSync string `json:"lastSync"`
}

type VolunteerTask struct {
	ID          string `json:"id"`
	Sector      string `json:"sector"`
	Team        string `json:"team"`
	Status      string `json:"status"`
	Instruction string `json:"instruction"`
}

type ActivityEvent struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Title    string `json:"title"`
	Detail   string `json:"detail"`
	Time     string `json:"time"`
	Priority string `json:"priority"`
}

type Notification struct {
	ID       string    `json:"id"`
	Priority string    `json:"priority"`
	Title    string    `json:"title"`
	Detail   string    `json:"detail"`
	Kind     string    `json:"kind"`
	Read     bool      `json:"read"`
	Created  time.Time `json:"createdAt"`
}

type FamilyUpdate struct {
	ID        string    `json:"id"`
	CaseID    string    `json:"caseId"`
	Title     string    `json:"title"`
	Detail    string    `json:"detail"`
	CreatedAt time.Time `json:"createdAt"`
}

type TimelineEvent struct {
	ID         string    `json:"id"`
	CaseID     string    `json:"caseId"`
	Title      string    `json:"title"`
	Detail     string    `json:"detail"`
	CreatedAt  time.Time `json:"createdAt"`
	Visibility string    `json:"visibility"`
}

type AuditEvent struct {
	ID        string    `json:"id"`
	ActorID   string    `json:"actorId"`
	ActorRole string    `json:"actorRole"`
	Action    string    `json:"action"`
	Entity    string    `json:"entity"`
	EntityID  string    `json:"entityId"`
	Detail    string    `json:"detail"`
	CreatedAt time.Time `json:"createdAt"`
}

type DashboardSummary struct {
	ActiveCases        int    `json:"activeCases"`
	NewSightings       int    `json:"newSightings"`
	MatchesAwaiting    int    `json:"matchesAwaitingReview"`
	ActiveVolunteers   int    `json:"activeVolunteers"`
	AverageTriageTime  string `json:"averageLeadTriageTime"`
	BackendMode        string `json:"backendMode"`
	DatabaseConnected  bool   `json:"databaseConnected"`
	AIServiceConnected bool   `json:"aiServiceConnected"`
}

type AnalyticsSummary struct {
	ActiveCases          int            `json:"activeCases"`
	SightingsSubmitted   int            `json:"sightingsSubmitted"`
	SightingsVerified    int            `json:"sightingsVerified"`
	DuplicatesSuppressed int            `json:"duplicatesSuppressed"`
	MedianReviewMinutes  int            `json:"medianReviewMinutes"`
	CasesResolved        int            `json:"casesResolved"`
	AlertReach           int            `json:"alertReach"`
	VolunteerCoverageKM  float64        `json:"volunteerCoverageKm2"`
	LeadFunnel           map[string]int `json:"leadFunnel"`
	LeadSources          map[string]int `json:"leadSources"`
}

type DemoState struct {
	Step      int       `json:"step"`
	Running   bool      `json:"running"`
	UpdatedAt time.Time `json:"updatedAt"`
	Message   string    `json:"message"`
}

type HealthStatus struct {
	Status    string `json:"status"`
	Service   string `json:"service"`
	Mode      string `json:"mode"`
	Database  string `json:"database"`
	AIService string `json:"aiService"`
	Version   string `json:"version"`
}
