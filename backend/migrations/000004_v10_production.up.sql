ALTER TABLE outbox_events ADD COLUMN IF NOT EXISTS last_error text NOT NULL DEFAULT '';
ALTER TABLE outbox_events ADD COLUMN IF NOT EXISTS next_retry_at timestamptz NULL;
CREATE INDEX IF NOT EXISTS idx_outbox_retry_v10 ON outbox_events(status, next_retry_at, id);

CREATE TABLE IF NOT EXISTS webhook_endpoints (
  id bigserial PRIMARY KEY,
  name text NOT NULL,
  url text NOT NULL,
  secret text NOT NULL DEFAULT '',
  is_active boolean NOT NULL DEFAULT true,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS webhook_deliveries (
  id bigserial PRIMARY KEY,
  endpoint_id bigint NOT NULL REFERENCES webhook_endpoints(id),
  event_type text NOT NULL,
  payload jsonb NOT NULL,
  status text NOT NULL DEFAULT 'PENDING',
  attempts integer NOT NULL DEFAULT 0,
  last_error text NOT NULL DEFAULT '',
  response_code integer NOT NULL DEFAULT 0,
  delivered_at timestamptz NULL,
  next_retry_at timestamptz NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_webhook_deliveries_pending_v10 ON webhook_deliveries(status, next_retry_at, id);
CREATE INDEX IF NOT EXISTS idx_webhook_deliveries_endpoint_v10 ON webhook_deliveries(endpoint_id, created_at DESC);
