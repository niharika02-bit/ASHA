package repository

import (
	"context"
	"github.com/project-asha/api/internal/models"
)

var (
	ErrNotFound = errString("not found")
	ErrConflict = errString("conflict")
)

type errString string

func (e errString) Error() string { return string(e) }

type Store interface {
	Mode() string
	Ping(ctx context.Context) error
	Close()

	ListCases(ctx context.Context) ([]models.Case, error)
	GetCase(ctx context.Context, id string) (models.Case, error)
	CreateCase(ctx context.Context, c models.Case) (models.Case, error)
	UpdateCaseStatus(ctx context.Context, id, status string) (models.Case, error)
	GetConsent(ctx context.Context, caseID string) (models.ConsentRecord, error)
	UpsertConsent(ctx context.Context, record models.ConsentRecord) (models.ConsentRecord, error)

	ListSightings(ctx context.Context, caseID string) ([]models.Sighting, error)
	GetSighting(ctx context.Context, id string) (models.Sighting, error)
	CreateSighting(ctx context.Context, s models.Sighting) (models.Sighting, error)
	UpdateSightingState(ctx context.Context, id, state string) (models.Sighting, error)

	ListMatches(ctx context.Context) ([]models.MatchCandidate, error)
	GetMatch(ctx context.Context, id string) (models.MatchCandidate, error)
	CreateMatch(ctx context.Context, m models.MatchCandidate) (models.MatchCandidate, error)
	ReviewMatch(ctx context.Context, id, state, reviewer string) (models.MatchCandidate, error)
	ReviewMatchAndSetSightingState(ctx context.Context, id, state, reviewer, sightingState string) (models.MatchCandidate, error)
	RemoveMatchesForCase(ctx context.Context, caseID string) error

	ListOrganizations(ctx context.Context) ([]models.Organization, error)
	ListVolunteerTasks(ctx context.Context) ([]models.VolunteerTask, error)
	UpdateVolunteerTask(ctx context.Context, id, status, team string) (models.VolunteerTask, error)
	ListActivities(ctx context.Context, limit int) ([]models.ActivityEvent, error)
	CreateActivity(ctx context.Context, e models.ActivityEvent) error
	ListNotifications(ctx context.Context, limit int) ([]models.Notification, error)
	CreateNotification(ctx context.Context, n models.Notification) error
	MarkAllNotificationsRead(ctx context.Context) error
	ListFamilyUpdates(ctx context.Context, caseID string) ([]models.FamilyUpdate, error)
	CreateFamilyUpdate(ctx context.Context, u models.FamilyUpdate) error
	ListTimeline(ctx context.Context, caseID string) ([]models.TimelineEvent, error)
	CreateTimelineEvent(ctx context.Context, e models.TimelineEvent) error
	ListAudit(ctx context.Context, limit int) ([]models.AuditEvent, error)
	CreateAudit(ctx context.Context, e models.AuditEvent) error

	DashboardSummary(ctx context.Context) (models.DashboardSummary, error)
	AnalyticsSummary(ctx context.Context) (models.AnalyticsSummary, error)

	GetDemoState(ctx context.Context) (models.DemoState, error)
	SetDemoState(ctx context.Context, state models.DemoState) error
	ResetDemo(ctx context.Context) error
}
