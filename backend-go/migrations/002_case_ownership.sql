-- Hackathon hardening: family access is scoped to the account that registered the case.
ALTER TABLE cases ADD COLUMN IF NOT EXISTS owner_user_id TEXT NOT NULL DEFAULT '';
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
