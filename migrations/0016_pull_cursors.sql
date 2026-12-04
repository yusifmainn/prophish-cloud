-- High-watermark cursors for outbound pull integrations (e.g. the VPS form
-- server). Persisted in the DB so a restart never re-ingests old events.
CREATE TABLE IF NOT EXISTS pull_cursors (
    name    TEXT PRIMARY KEY,
    cursor  BIGINT NOT NULL DEFAULT 0
);
