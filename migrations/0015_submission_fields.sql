-- Captured landing-form fields ("evidence"): which non-secret values a target
-- submitted. Password/secret-bearing fields are dropped BEFORE storage in the
-- public listener; everything stored here is encrypted at rest with the
-- deployment credential key (HKDF-derived from PROPHISH_SESSION_KEY).

CREATE TABLE IF NOT EXISTS submission_fields (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    campaign_id UUID NOT NULL REFERENCES campaigns(id) ON DELETE CASCADE,
    result_id   UUID NOT NULL REFERENCES campaign_results(id) ON DELETE CASCADE,
    field       TEXT NOT NULL,
    value_enc   BYTEA NOT NULL,             -- AES-GCM, see auth.Encrypt
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_submission_fields_campaign ON submission_fields(campaign_id, created_at DESC);
