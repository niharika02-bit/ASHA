CREATE TABLE IF NOT EXISTS cases (
  id TEXT PRIMARY KEY,
  owner_user_id TEXT NOT NULL DEFAULT '',
  name TEXT NOT NULL,
  age INTEGER NOT NULL CHECK (age >= 0),
  status TEXT NOT NULL,
  risk TEXT NOT NULL,
  last_seen_at TIMESTAMPTZ NOT NULL,
  last_seen_lat DOUBLE PRECISION NOT NULL,
  last_seen_lng DOUBLE PRECISION NOT NULL,
  last_seen_label TEXT NOT NULL,
  clothing TEXT NOT NULL,
  height TEXT NOT NULL,
  medical TEXT NOT NULL DEFAULT '',
  identifiers JSONB NOT NULL DEFAULT '[]'::jsonb,
  reference_asset_ids JSONB NOT NULL DEFAULT '[]'::jsonb,
  image_tone TEXT NOT NULL DEFAULT 'slate',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE cases ADD COLUMN IF NOT EXISTS owner_user_id TEXT NOT NULL DEFAULT '';
ALTER TABLE cases ADD COLUMN IF NOT EXISTS reference_asset_ids JSONB NOT NULL DEFAULT '[]'::jsonb;
CREATE INDEX IF NOT EXISTS idx_cases_owner_user_id ON cases(owner_user_id) WHERE owner_user_id <> '';

UPDATE cases SET owner_user_id = CASE id
  WHEN 'MP-2026-04831' THEN 'mehra-family'
  WHEN 'MP-2026-04812' THEN 'sethi-family'
  WHEN 'MP-2026-04798' THEN 'das-family'
  WHEN 'MP-2026-04772' THEN 'iyer-family'
  WHEN 'MP-2026-04761' THEN 'khan-family'
  ELSE owner_user_id
END
WHERE owner_user_id = '' AND id IN ('MP-2026-04831','MP-2026-04812','MP-2026-04798','MP-2026-04772','MP-2026-04761');


CREATE TABLE IF NOT EXISTS consent_records (
  case_id TEXT PRIMARY KEY REFERENCES cases(id) ON DELETE CASCADE,
  public_profile BOOLEAN NOT NULL DEFAULT FALSE,
  facial_matching BOOLEAN NOT NULL DEFAULT FALSE,
  local_alerts BOOLEAN NOT NULL DEFAULT FALSE,
  partner_sharing BOOLEAN NOT NULL DEFAULT FALSE,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS sightings (
  id TEXT PRIMARY KEY,
  case_id TEXT REFERENCES cases(id) ON DELETE SET NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  lat DOUBLE PRECISION NOT NULL,
  lng DOUBLE PRECISION NOT NULL,
  location_label TEXT NOT NULL,
  state TEXT NOT NULL,
  direction TEXT NOT NULL DEFAULT '',
  notes TEXT NOT NULL DEFAULT '',
  image_quality INTEGER NOT NULL DEFAULT 0 CHECK (image_quality BETWEEN 0 AND 100),
  precise_restricted BOOLEAN NOT NULL DEFAULT TRUE,
  asset_id TEXT NOT NULL DEFAULT '',
  duplicate_of TEXT REFERENCES sightings(id) ON DELETE SET NULL
);
CREATE INDEX IF NOT EXISTS idx_sightings_case_created ON sightings(case_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_sightings_state ON sightings(state);
ALTER TABLE sightings ADD COLUMN IF NOT EXISTS duplicate_of TEXT REFERENCES sightings(id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS idx_sightings_duplicate_of ON sightings(duplicate_of) WHERE duplicate_of IS NOT NULL;

CREATE TABLE IF NOT EXISTS match_candidates (
  id TEXT PRIMARY KEY,
  sighting_id TEXT NOT NULL REFERENCES sightings(id) ON DELETE CASCADE,
  case_id TEXT NOT NULL REFERENCES cases(id) ON DELETE CASCADE,
  similarity DOUBLE PRECISION NOT NULL CHECK (similarity BETWEEN 0 AND 100),
  image_quality INTEGER NOT NULL CHECK (image_quality BETWEEN 0 AND 100),
  time_relevance TEXT NOT NULL,
  distance_plausibility TEXT NOT NULL,
  duplicate_risk TEXT NOT NULL,
  lead_score INTEGER NOT NULL CHECK (lead_score BETWEEN 0 AND 100),
  state TEXT NOT NULL,
  reasons JSONB NOT NULL DEFAULT '[]'::jsonb,
  human_reviewer_id TEXT,
  reviewed_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_matches_state_score ON match_candidates(state, lead_score DESC);

CREATE TABLE IF NOT EXISTS organizations (
  id TEXT PRIMARY KEY,
  owner_user_id TEXT NOT NULL DEFAULT '',
  name TEXT NOT NULL,
  type TEXT NOT NULL,
  region TEXT NOT NULL,
  verified BOOLEAN NOT NULL DEFAULT FALSE,
  cases INTEGER NOT NULL DEFAULT 0,
  last_sync TEXT NOT NULL DEFAULT 'Unknown'
);

CREATE TABLE IF NOT EXISTS volunteer_tasks (
  id TEXT PRIMARY KEY,
  sector TEXT NOT NULL,
  team TEXT NOT NULL,
  status TEXT NOT NULL,
  instruction TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS activity_events (
  id TEXT PRIMARY KEY,
  type TEXT NOT NULL,
  title TEXT NOT NULL,
  detail TEXT NOT NULL,
  display_time TEXT NOT NULL,
  priority TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS notifications (
  id TEXT PRIMARY KEY,
  priority TEXT NOT NULL,
  title TEXT NOT NULL,
  detail TEXT NOT NULL,
  kind TEXT NOT NULL,
  is_read BOOLEAN NOT NULL DEFAULT FALSE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_notifications_created ON notifications(created_at DESC);

CREATE TABLE IF NOT EXISTS family_updates (
  id TEXT PRIMARY KEY,
  case_id TEXT NOT NULL REFERENCES cases(id) ON DELETE CASCADE,
  title TEXT NOT NULL,
  detail TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS timeline_events (
  id TEXT PRIMARY KEY,
  case_id TEXT NOT NULL REFERENCES cases(id) ON DELETE CASCADE,
  title TEXT NOT NULL,
  detail TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL,
  visibility TEXT NOT NULL DEFAULT 'responder'
);

CREATE TABLE IF NOT EXISTS audit_events (
  id TEXT PRIMARY KEY,
  actor_id TEXT NOT NULL,
  actor_role TEXT NOT NULL,
  action TEXT NOT NULL,
  entity TEXT NOT NULL,
  entity_id TEXT NOT NULL,
  detail TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_audit_entity ON audit_events(entity, entity_id, created_at DESC);

CREATE TABLE IF NOT EXISTS demo_state (
  singleton BOOLEAN PRIMARY KEY DEFAULT TRUE CHECK (singleton),
  step INTEGER NOT NULL DEFAULT 0,
  running BOOLEAN NOT NULL DEFAULT FALSE,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  message TEXT NOT NULL DEFAULT 'Ready for the prepared Ananya scenario'
);
INSERT INTO demo_state(singleton) VALUES(TRUE) ON CONFLICT(singleton) DO NOTHING;
