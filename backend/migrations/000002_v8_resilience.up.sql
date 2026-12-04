CREATE TABLE IF NOT EXISTS idempotency_records (
  id bigserial PRIMARY KEY,
  user_id bigint NOT NULL DEFAULT 0,
  idempotency_key varchar(255) NOT NULL,
  method varchar(16) NOT NULL,
  path text NOT NULL,
  status_code integer NOT NULL,
  content_type text NOT NULL DEFAULT 'application/json',
  response_body text NOT NULL,
  expires_at timestamptz NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE(user_id, idempotency_key)
);
CREATE INDEX IF NOT EXISTS idx_idempotency_expires_at ON idempotency_records(expires_at);
CREATE TABLE IF NOT EXISTS outbox_events (
  id bigserial PRIMARY KEY,
  topic varchar(120) NOT NULL,
  payload jsonb NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'PENDING',
  attempts integer NOT NULL DEFAULT 0,
  published_at timestamptz NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_outbox_status_created ON outbox_events(status, created_at);
