-- 'external' campaign kind: the public face is the operator's own VPS (its
-- domain is in vps_pull_url and is also used as the campaign public base URL).
-- ProPhish PULLS opens/clicks/submissions from the VPS API over outbound HTTPS
-- (no tunnel, no inbound connectivity). The VPS API Bearer token is stored
-- encrypted with the deployment credential key, like SMTP/IMAP secrets.
ALTER TABLE campaigns ADD COLUMN IF NOT EXISTS vps_pull_url TEXT NOT NULL DEFAULT '';
ALTER TABLE campaigns ADD COLUMN IF NOT EXISTS vps_pull_token_enc BYTEA;

-- Extend the destination integrity guard with the external branch.
ALTER TABLE campaigns DROP CONSTRAINT IF EXISTS campaigns_kind_destination_chk;
ALTER TABLE campaigns ADD CONSTRAINT campaigns_kind_destination_chk CHECK (
  (kind = 'local'  AND landing_page_id IS NOT NULL) OR
  (kind = 'public' AND redirect_url <> '') OR
  (kind = 'external' AND vps_pull_url <> '')
);
