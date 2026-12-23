package repository

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/project-asha/api/internal/models"
)

//go:embed schema.sql
var schemaSQL string

type PostgresStore struct{ pool *pgxpool.Pool }

func NewPostgresStore(ctx context.Context, databaseURL string) (*PostgresStore, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("create postgres pool: %w", err)
	}
	s := &PostgresStore{pool: pool}
	ctxPing, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	if err := pool.Ping(ctxPing); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}
	if _, err := pool.Exec(ctx, schemaSQL); err != nil {
		pool.Close()
		return nil, fmt.Errorf("apply schema: %w", err)
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM cases`).Scan(&count); err != nil {
		pool.Close()
		return nil, err
	}
	if count == 0 {
		if err := s.seedFromMemory(ctx); err != nil {
			pool.Close()
			return nil, fmt.Errorf("seed postgres: %w", err)
		}
	}
	return s, nil
}

func (s *PostgresStore) Mode() string                   { return "postgres" }
func (s *PostgresStore) Ping(ctx context.Context) error { return s.pool.Ping(ctx) }
func (s *PostgresStore) Close()                         { s.pool.Close() }

func scanCase(row pgx.Row) (models.Case, error) {
	var c models.Case
	var identifiers []byte
	var referenceAssetIDs []byte
	err := row.Scan(&c.ID, &c.OwnerUserID, &c.Name, &c.Age, &c.Status, &c.Risk, &c.LastSeenAt, &c.LastSeen.Lat, &c.LastSeen.Lng, &c.LastSeen.Label, &c.Clothing, &c.Height, &c.Medical, &identifiers, &referenceAssetIDs, &c.ImageTone)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return c, ErrNotFound
		}
		return c, err
	}
	_ = json.Unmarshal(identifiers, &c.Identifiers)
	_ = json.Unmarshal(referenceAssetIDs, &c.ReferenceAssetIDs)
	if c.Identifiers == nil {
		c.Identifiers = []string{}
	}
	if c.ReferenceAssetIDs == nil {
		c.ReferenceAssetIDs = []string{}
	}
	return c, nil
}

const caseColumns = `id,owner_user_id,name,age,status,risk,last_seen_at,last_seen_lat,last_seen_lng,last_seen_label,clothing,height,medical,identifiers,reference_asset_ids,image_tone`

func (s *PostgresStore) ListCases(ctx context.Context) ([]models.Case, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+caseColumns+` FROM cases ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.Case{}
	for rows.Next() {
		c, err := scanCase(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
func (s *PostgresStore) GetCase(ctx context.Context, id string) (models.Case, error) {
	return scanCase(s.pool.QueryRow(ctx, `SELECT `+caseColumns+` FROM cases WHERE id=$1`, id))
}
func (s *PostgresStore) CreateCase(ctx context.Context, c models.Case) (models.Case, error) {
	ids, _ := json.Marshal(c.Identifiers)
	assets, _ := json.Marshal(c.ReferenceAssetIDs)
	_, err := s.pool.Exec(ctx, `INSERT INTO cases(id,owner_user_id,name,age,status,risk,last_seen_at,last_seen_lat,last_seen_lng,last_seen_label,clothing,height,medical,identifiers,reference_asset_ids,image_tone) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)`, c.ID, c.OwnerUserID, c.Name, c.Age, c.Status, c.Risk, c.LastSeenAt, c.LastSeen.Lat, c.LastSeen.Lng, c.LastSeen.Label, c.Clothing, c.Height, c.Medical, ids, assets, c.ImageTone)
	return c, err
}
func (s *PostgresStore) UpdateCaseStatus(ctx context.Context, id, status string) (models.Case, error) {
	_, err := s.pool.Exec(ctx, `UPDATE cases SET status=$2,updated_at=now() WHERE id=$1`, id, status)
	if err != nil {
		return models.Case{}, err
	}
	return s.GetCase(ctx, id)
}

func (s *PostgresStore) GetConsent(ctx context.Context, caseID string) (models.ConsentRecord, error) {
	var v models.ConsentRecord
	err := s.pool.QueryRow(ctx, `SELECT case_id,public_profile,facial_matching,local_alerts,partner_sharing,updated_at FROM consent_records WHERE case_id=$1`, caseID).Scan(&v.CaseID, &v.PublicProfile, &v.FacialMatching, &v.LocalAlerts, &v.PartnerSharing, &v.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return v, ErrNotFound
	}
	return v, err
}
func (s *PostgresStore) UpsertConsent(ctx context.Context, v models.ConsentRecord) (models.ConsentRecord, error) {
	v.UpdatedAt = time.Now()
	_, err := s.pool.Exec(ctx, `INSERT INTO consent_records(case_id,public_profile,facial_matching,local_alerts,partner_sharing,updated_at) VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT(case_id) DO UPDATE SET public_profile=EXCLUDED.public_profile,facial_matching=EXCLUDED.facial_matching,local_alerts=EXCLUDED.local_alerts,partner_sharing=EXCLUDED.partner_sharing,updated_at=EXCLUDED.updated_at`, v.CaseID, v.PublicProfile, v.FacialMatching, v.LocalAlerts, v.PartnerSharing, v.UpdatedAt)
	return v, err
}

func scanSighting(row pgx.Row) (models.Sighting, error) {
	var v models.Sighting
	err := row.Scan(&v.ID, &v.CaseID, &v.CreatedAt, &v.Location.Lat, &v.Location.Lng, &v.Location.Label, &v.State, &v.Direction, &v.Notes, &v.ImageQuality, &v.PreciseRestricted, &v.AssetID, &v.DuplicateOf)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return v, ErrNotFound
		}
		return v, err
	}
	return v, nil
}

const sightingColumns = `id,case_id,created_at,lat,lng,location_label,state,direction,notes,image_quality,precise_restricted,asset_id,duplicate_of`

func (s *PostgresStore) ListSightings(ctx context.Context, caseID string) ([]models.Sighting, error) {
	q := `SELECT ` + sightingColumns + ` FROM sightings`
	args := []any{}
	if caseID != "" {
		q += ` WHERE case_id=$1`
		args = append(args, caseID)
	}
	q += ` ORDER BY created_at DESC`
	rows, err := s.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.Sighting{}
	for rows.Next() {
		v, err := scanSighting(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func (s *PostgresStore) GetSighting(ctx context.Context, id string) (models.Sighting, error) {
	return scanSighting(s.pool.QueryRow(ctx, `SELECT `+sightingColumns+` FROM sightings WHERE id=$1`, id))
}
func (s *PostgresStore) CreateSighting(ctx context.Context, v models.Sighting) (models.Sighting, error) {
	_, err := s.pool.Exec(ctx, `INSERT INTO sightings(id,case_id,created_at,lat,lng,location_label,state,direction,notes,image_quality,precise_restricted,asset_id,duplicate_of) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)`, v.ID, v.CaseID, v.CreatedAt, v.Location.Lat, v.Location.Lng, v.Location.Label, v.State, v.Direction, v.Notes, v.ImageQuality, v.PreciseRestricted, v.AssetID, v.DuplicateOf)
	return v, err
}
func (s *PostgresStore) UpdateSightingState(ctx context.Context, id, state string) (models.Sighting, error) {
	tag, err := s.pool.Exec(ctx, `UPDATE sightings SET state=$2 WHERE id=$1`, id, state)
	if err != nil {
		return models.Sighting{}, err
	}
	if tag.RowsAffected() == 0 {
		return models.Sighting{}, ErrNotFound
	}
	return s.GetSighting(ctx, id)
}

func scanMatch(row pgx.Row) (models.MatchCandidate, error) {
	var v models.MatchCandidate
	var reasons []byte
	err := row.Scan(&v.ID, &v.SightingID, &v.CaseID, &v.Similarity, &v.ImageQuality, &v.TimeRelevance, &v.DistancePlausibility, &v.DuplicateRisk, &v.LeadScore, &v.State, &reasons, &v.HumanReviewerID, &v.ReviewedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return v, ErrNotFound
		}
		return v, err
	}
	_ = json.Unmarshal(reasons, &v.Reasons)
	if v.Reasons == nil {
		v.Reasons = []models.MatchReason{}
	}
	return v, nil
}

const matchColumns = `id,sighting_id,case_id,similarity,image_quality,time_relevance,distance_plausibility,duplicate_risk,lead_score,state,reasons,human_reviewer_id,reviewed_at`

func (s *PostgresStore) ListMatches(ctx context.Context) ([]models.MatchCandidate, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+matchColumns+` FROM match_candidates ORDER BY lead_score DESC, created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.MatchCandidate{}
	for rows.Next() {
		v, err := scanMatch(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func (s *PostgresStore) GetMatch(ctx context.Context, id string) (models.MatchCandidate, error) {
	return scanMatch(s.pool.QueryRow(ctx, `SELECT `+matchColumns+` FROM match_candidates WHERE id=$1`, id))
}
func (s *PostgresStore) CreateMatch(ctx context.Context, v models.MatchCandidate) (models.MatchCandidate, error) {
	reasons, _ := json.Marshal(v.Reasons)
	_, err := s.pool.Exec(ctx, `INSERT INTO match_candidates(id,sighting_id,case_id,similarity,image_quality,time_relevance,distance_plausibility,duplicate_risk,lead_score,state,reasons,human_reviewer_id,reviewed_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13) ON CONFLICT(id) DO UPDATE SET lead_score=EXCLUDED.lead_score,state=EXCLUDED.state,reasons=EXCLUDED.reasons`, v.ID, v.SightingID, v.CaseID, v.Similarity, v.ImageQuality, v.TimeRelevance, v.DistancePlausibility, v.DuplicateRisk, v.LeadScore, v.State, reasons, v.HumanReviewerID, v.ReviewedAt)
	return v, err
}
func (s *PostgresStore) ReviewMatch(ctx context.Context, id, state, reviewer string) (models.MatchCandidate, error) {
	tag, err := s.pool.Exec(ctx, `UPDATE match_candidates SET state=$2,human_reviewer_id=$3,reviewed_at=now() WHERE id=$1`, id, state, reviewer)
	if err != nil {
		return models.MatchCandidate{}, err
	}
	if tag.RowsAffected() == 0 {
		return models.MatchCandidate{}, ErrNotFound
	}
	return s.GetMatch(ctx, id)
}

func (s *PostgresStore) ReviewMatchAndSetSightingState(ctx context.Context, id, state, reviewer, sightingState string) (models.MatchCandidate, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return models.MatchCandidate{}, err
	}
	defer tx.Rollback(ctx)

	now := time.Now()
	tag, err := tx.Exec(ctx, `UPDATE match_candidates SET state=$2,human_reviewer_id=$3,reviewed_at=$4 WHERE id=$1 AND state='unverified'`, id, state, reviewer, now)
	if err != nil {
		return models.MatchCandidate{}, err
	}
	if tag.RowsAffected() == 0 {
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM match_candidates WHERE id=$1)`, id).Scan(&exists); err != nil {
			return models.MatchCandidate{}, err
		}
		if exists {
			return models.MatchCandidate{}, ErrConflict
		}
		return models.MatchCandidate{}, ErrNotFound
	}

	if sightingState != "" {
		var sightingID string
		if err := tx.QueryRow(ctx, `SELECT sighting_id FROM match_candidates WHERE id=$1`, id).Scan(&sightingID); err != nil {
			return models.MatchCandidate{}, err
		}
		tag, err = tx.Exec(ctx, `UPDATE sightings SET state=$2 WHERE id=$1`, sightingID, sightingState)
		if err != nil {
			return models.MatchCandidate{}, err
		}
		if tag.RowsAffected() == 0 {
			return models.MatchCandidate{}, ErrNotFound
		}
	}

	m, err := scanMatch(tx.QueryRow(ctx, `SELECT `+matchColumns+` FROM match_candidates WHERE id=$1`, id))
	if err != nil {
		return models.MatchCandidate{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return models.MatchCandidate{}, err
	}
	return m, nil
}

func (s *PostgresStore) RemoveMatchesForCase(ctx context.Context, caseID string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM match_candidates WHERE case_id=$1`, caseID)
	return err
}

func (s *PostgresStore) ListOrganizations(ctx context.Context) ([]models.Organization, error) {
	rows, err := s.pool.Query(ctx, `SELECT id,name,type,region,verified,cases,last_sync FROM organizations ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.Organization{}
	for rows.Next() {
		var v models.Organization
		if err := rows.Scan(&v.ID, &v.Name, &v.Type, &v.Region, &v.Verified, &v.Cases, &v.LastSync); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func (s *PostgresStore) ListVolunteerTasks(ctx context.Context) ([]models.VolunteerTask, error) {
	rows, err := s.pool.Query(ctx, `SELECT id,sector,team,status,instruction FROM volunteer_tasks ORDER BY sector`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.VolunteerTask{}
	for rows.Next() {
		var v models.VolunteerTask
		if err := rows.Scan(&v.ID, &v.Sector, &v.Team, &v.Status, &v.Instruction); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func (s *PostgresStore) UpdateVolunteerTask(ctx context.Context, id, status, team string) (models.VolunteerTask, error) {
	tag, err := s.pool.Exec(ctx, `UPDATE volunteer_tasks SET status=COALESCE(NULLIF($2,''),status),team=COALESCE(NULLIF($3,''),team) WHERE id=$1`, id, status, team)
	if err != nil {
		return models.VolunteerTask{}, err
	}
	if tag.RowsAffected() == 0 {
		return models.VolunteerTask{}, ErrNotFound
	}
	var v models.VolunteerTask
	err = s.pool.QueryRow(ctx, `SELECT id,sector,team,status,instruction FROM volunteer_tasks WHERE id=$1`, id).Scan(&v.ID, &v.Sector, &v.Team, &v.Status, &v.Instruction)
	return v, err
}

func (s *PostgresStore) ListActivities(ctx context.Context, limit int) ([]models.ActivityEvent, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := s.pool.Query(ctx, `SELECT id,type,title,detail,display_time,priority FROM activity_events ORDER BY created_at DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.ActivityEvent{}
	for rows.Next() {
		var v models.ActivityEvent
		if err := rows.Scan(&v.ID, &v.Type, &v.Title, &v.Detail, &v.Time, &v.Priority); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func (s *PostgresStore) CreateActivity(ctx context.Context, e models.ActivityEvent) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO activity_events(id,type,title,detail,display_time,priority) VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT(id) DO UPDATE SET title=EXCLUDED.title,detail=EXCLUDED.detail,display_time=EXCLUDED.display_time,priority=EXCLUDED.priority,created_at=now()`, e.ID, e.Type, e.Title, e.Detail, e.Time, e.Priority)
	return err
}
func (s *PostgresStore) ListNotifications(ctx context.Context, limit int) ([]models.Notification, error) {
	if limit <= 0 {
		limit = 30
	}
	rows, err := s.pool.Query(ctx, `SELECT id,priority,title,detail,kind,is_read,created_at FROM notifications ORDER BY created_at DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.Notification{}
	for rows.Next() {
		var v models.Notification
		if err := rows.Scan(&v.ID, &v.Priority, &v.Title, &v.Detail, &v.Kind, &v.Read, &v.Created); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func (s *PostgresStore) CreateNotification(ctx context.Context, n models.Notification) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO notifications(id,priority,title,detail,kind,is_read,created_at) VALUES($1,$2,$3,$4,$5,$6,$7) ON CONFLICT(id) DO UPDATE SET title=EXCLUDED.title,detail=EXCLUDED.detail,is_read=EXCLUDED.is_read,created_at=EXCLUDED.created_at`, n.ID, n.Priority, n.Title, n.Detail, n.Kind, n.Read, n.Created)
	return err
}
func (s *PostgresStore) MarkAllNotificationsRead(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `UPDATE notifications SET is_read=TRUE WHERE is_read=FALSE`)
	return err
}
func (s *PostgresStore) ListFamilyUpdates(ctx context.Context, caseID string) ([]models.FamilyUpdate, error) {
	rows, err := s.pool.Query(ctx, `SELECT id,case_id,title,detail,created_at FROM family_updates WHERE case_id=$1 ORDER BY created_at DESC`, caseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.FamilyUpdate{}
	for rows.Next() {
		var v models.FamilyUpdate
		if err := rows.Scan(&v.ID, &v.CaseID, &v.Title, &v.Detail, &v.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func (s *PostgresStore) CreateFamilyUpdate(ctx context.Context, u models.FamilyUpdate) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO family_updates(id,case_id,title,detail,created_at) VALUES($1,$2,$3,$4,$5) ON CONFLICT(id) DO UPDATE SET title=EXCLUDED.title,detail=EXCLUDED.detail,created_at=EXCLUDED.created_at`, u.ID, u.CaseID, u.Title, u.Detail, u.CreatedAt)
	return err
}
func (s *PostgresStore) ListTimeline(ctx context.Context, caseID string) ([]models.TimelineEvent, error) {
	rows, err := s.pool.Query(ctx, `SELECT id,case_id,title,detail,created_at,visibility FROM timeline_events WHERE case_id=$1 ORDER BY created_at`, caseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.TimelineEvent{}
	for rows.Next() {
		var v models.TimelineEvent
		if err := rows.Scan(&v.ID, &v.CaseID, &v.Title, &v.Detail, &v.CreatedAt, &v.Visibility); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func (s *PostgresStore) CreateTimelineEvent(ctx context.Context, e models.TimelineEvent) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO timeline_events(id,case_id,title,detail,created_at,visibility) VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT(id) DO UPDATE SET title=EXCLUDED.title,detail=EXCLUDED.detail,visibility=EXCLUDED.visibility`, e.ID, e.CaseID, e.Title, e.Detail, e.CreatedAt, e.Visibility)
	return err
}
func (s *PostgresStore) ListAudit(ctx context.Context, limit int) ([]models.AuditEvent, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := s.pool.Query(ctx, `SELECT id,actor_id,actor_role,action,entity,entity_id,detail,created_at FROM audit_events ORDER BY created_at DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.AuditEvent{}
	for rows.Next() {
		var v models.AuditEvent
		if err := rows.Scan(&v.ID, &v.ActorID, &v.ActorRole, &v.Action, &v.Entity, &v.EntityID, &v.Detail, &v.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func (s *PostgresStore) CreateAudit(ctx context.Context, e models.AuditEvent) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO audit_events(id,actor_id,actor_role,action,entity,entity_id,detail,created_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8)`, e.ID, e.ActorID, e.ActorRole, e.Action, e.Entity, e.EntityID, e.Detail, e.CreatedAt)
	return err
}

func (s *PostgresStore) DashboardSummary(ctx context.Context) (models.DashboardSummary, error) {
	var v models.DashboardSummary
	v.BackendMode = "postgres"
	v.DatabaseConnected = true
	err := s.pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM cases WHERE status='active-search'),(SELECT count(*) FROM sightings WHERE created_at > now()-interval '1 hour'),(SELECT count(*) FROM match_candidates WHERE state='unverified'),(SELECT count(*)*18 FROM volunteer_tasks WHERE status IN ('active','completed'))`).Scan(&v.ActiveCases, &v.NewSightings, &v.MatchesAwaiting, &v.ActiveVolunteers)
	v.AverageTriageTime = "4m 18s"
	return v, err
}
func (s *PostgresStore) AnalyticsSummary(ctx context.Context) (models.AnalyticsSummary, error) {
	var a models.AnalyticsSummary
	var qualityPassed, candidateMatch, humanReviewed int
	err := s.pool.QueryRow(ctx, `SELECT
		(SELECT count(*) FROM cases WHERE status='active-search'),
		(SELECT count(*) FROM sightings),
		(SELECT count(*) FROM sightings WHERE state='verified'),
		(SELECT count(*) FROM cases WHERE status='resolved'),
		(SELECT count(*) FROM sightings WHERE state='duplicate'),
		(SELECT count(*) FROM sightings WHERE state<>'duplicate' AND image_quality>=55),
		(SELECT count(*) FROM match_candidates),
		(SELECT count(*) FROM match_candidates WHERE state<>'unverified')`).Scan(
		&a.ActiveCases, &a.SightingsSubmitted, &a.SightingsVerified, &a.CasesResolved,
		&a.DuplicatesSuppressed, &qualityPassed, &candidateMatch, &humanReviewed,
	)
	a.MedianReviewMinutes = 4
	a.AlertReach = 18420
	a.VolunteerCoverageKM = 18.4
	a.LeadFunnel = map[string]int{"submitted": a.SightingsSubmitted, "qualityPassed": qualityPassed, "candidateMatch": candidateMatch, "humanReviewed": humanReviewed, "verifiedLead": a.SightingsVerified}
	// Reach, volunteer coverage and lead-source percentages remain synthetic
	// hackathon metrics until notification delivery and field telemetry exist.
	a.LeadSources = map[string]int{"citizen": 64, "hospital": 8, "shelter": 7, "police": 14, "ngo": 7}
	return a, err
}
func (s *PostgresStore) GetDemoState(ctx context.Context) (models.DemoState, error) {
	var v models.DemoState
	err := s.pool.QueryRow(ctx, `SELECT step,running,updated_at,message FROM demo_state WHERE singleton=TRUE`).Scan(&v.Step, &v.Running, &v.UpdatedAt, &v.Message)
	if errors.Is(err, pgx.ErrNoRows) {
		return v, ErrNotFound
	}
	return v, err
}
func (s *PostgresStore) SetDemoState(ctx context.Context, v models.DemoState) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO demo_state(singleton,step,running,updated_at,message) VALUES(TRUE,$1,$2,$3,$4) ON CONFLICT(singleton) DO UPDATE SET step=EXCLUDED.step,running=EXCLUDED.running,updated_at=EXCLUDED.updated_at,message=EXCLUDED.message`, v.Step, v.Running, v.UpdatedAt, v.Message)
	return err
}

func (s *PostgresStore) ResetDemo(ctx context.Context) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx, `TRUNCATE match_candidates,sightings,consent_records,family_updates,timeline_events,audit_events,activity_events,notifications,volunteer_tasks,organizations,cases,demo_state CASCADE`)
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	return s.seedFromMemory(ctx)
}

func (s *PostgresStore) seedFromMemory(ctx context.Context) error {
	m := NewMemoryStore()
	for _, c := range m.cases {
		ids, _ := json.Marshal(c.Identifiers)
		assets, _ := json.Marshal(c.ReferenceAssetIDs)
		_, err := s.pool.Exec(ctx, `INSERT INTO cases(id,owner_user_id,name,age,status,risk,last_seen_at,last_seen_lat,last_seen_lng,last_seen_label,clothing,height,medical,identifiers,reference_asset_ids,image_tone) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16) ON CONFLICT(id) DO NOTHING`, c.ID, c.OwnerUserID, c.Name, c.Age, c.Status, c.Risk, c.LastSeenAt, c.LastSeen.Lat, c.LastSeen.Lng, c.LastSeen.Label, c.Clothing, c.Height, c.Medical, ids, assets, c.ImageTone)
		if err != nil {
			return err
		}
	}
	for _, v := range m.consents {
		if _, err := s.UpsertConsent(ctx, v); err != nil {
			return err
		}
	}
	for _, v := range m.sightings {
		_, err := s.pool.Exec(ctx, `INSERT INTO sightings(id,case_id,created_at,lat,lng,location_label,state,direction,notes,image_quality,precise_restricted,asset_id,duplicate_of) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13) ON CONFLICT(id) DO NOTHING`, v.ID, v.CaseID, v.CreatedAt, v.Location.Lat, v.Location.Lng, v.Location.Label, v.State, v.Direction, v.Notes, v.ImageQuality, v.PreciseRestricted, v.AssetID, v.DuplicateOf)
		if err != nil {
			return err
		}
	}
	for _, v := range m.matches {
		reasons, _ := json.Marshal(v.Reasons)
		_, err := s.pool.Exec(ctx, `INSERT INTO match_candidates(id,sighting_id,case_id,similarity,image_quality,time_relevance,distance_plausibility,duplicate_risk,lead_score,state,reasons,human_reviewer_id,reviewed_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13) ON CONFLICT(id) DO NOTHING`, v.ID, v.SightingID, v.CaseID, v.Similarity, v.ImageQuality, v.TimeRelevance, v.DistancePlausibility, v.DuplicateRisk, v.LeadScore, v.State, reasons, v.HumanReviewerID, v.ReviewedAt)
		if err != nil {
			return err
		}
	}
	for _, v := range m.organizations {
		_, err := s.pool.Exec(ctx, `INSERT INTO organizations(id,name,type,region,verified,cases,last_sync) VALUES($1,$2,$3,$4,$5,$6,$7) ON CONFLICT(id) DO NOTHING`, v.ID, v.Name, v.Type, v.Region, v.Verified, v.Cases, v.LastSync)
		if err != nil {
			return err
		}
	}
	for _, v := range m.volunteers {
		_, err := s.pool.Exec(ctx, `INSERT INTO volunteer_tasks(id,sector,team,status,instruction) VALUES($1,$2,$3,$4,$5) ON CONFLICT(id) DO NOTHING`, v.ID, v.Sector, v.Team, v.Status, v.Instruction)
		if err != nil {
			return err
		}
	}
	for i, v := range m.activities {
		_, err := s.pool.Exec(ctx, `INSERT INTO activity_events(id,type,title,detail,display_time,priority,created_at) VALUES($1,$2,$3,$4,$5,$6,$7) ON CONFLICT(id) DO NOTHING`, v.ID, v.Type, v.Title, v.Detail, v.Time, v.Priority, time.Now().Add(-time.Duration(i)*time.Minute))
		if err != nil {
			return err
		}
	}
	for _, v := range m.notifications {
		if err := s.CreateNotification(ctx, v); err != nil {
			return err
		}
	}
	for _, v := range m.familyUpdates {
		if err := s.CreateFamilyUpdate(ctx, v); err != nil {
			return err
		}
	}
	for _, v := range m.timeline {
		if err := s.CreateTimelineEvent(ctx, v); err != nil {
			return err
		}
	}
	for _, v := range m.audit {
		if err := s.CreateAudit(ctx, v); err != nil {
			return err
		}
	}
	return s.SetDemoState(ctx, m.demo)
}
