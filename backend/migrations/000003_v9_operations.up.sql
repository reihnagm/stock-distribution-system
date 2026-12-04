ALTER TABLE idempotency_records
  ADD COLUMN IF NOT EXISTS request_hash varchar(64) NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_idempotency_expires_at
  ON idempotency_records(expires_at);

CREATE INDEX IF NOT EXISTS idx_outbox_pending_created
  ON outbox_events(status, created_at)
  WHERE status = 'PENDING';
