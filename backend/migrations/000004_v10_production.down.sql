DROP TABLE IF EXISTS webhook_deliveries;
DROP TABLE IF EXISTS webhook_endpoints;
DROP INDEX IF EXISTS idx_outbox_retry_v10;
ALTER TABLE outbox_events DROP COLUMN IF EXISTS next_retry_at;
ALTER TABLE outbox_events DROP COLUMN IF EXISTS last_error;
