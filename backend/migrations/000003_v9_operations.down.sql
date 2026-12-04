DROP INDEX IF EXISTS idx_outbox_pending_created;
DROP INDEX IF EXISTS idx_idempotency_expires_at;
ALTER TABLE idempotency_records DROP COLUMN IF EXISTS request_hash;
