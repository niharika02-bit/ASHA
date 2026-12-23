-- Exact-asset retry/duplicate suppression support.
ALTER TABLE sightings ADD COLUMN IF NOT EXISTS duplicate_of TEXT REFERENCES sightings(id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS idx_sightings_duplicate_of ON sightings(duplicate_of) WHERE duplicate_of IS NOT NULL;
