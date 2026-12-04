CREATE TABLE IF NOT EXISTS webhook_subscriptions (
  id BIGSERIAL PRIMARY KEY,
  endpoint_id BIGINT NOT NULL,
  event_type VARCHAR(120) NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT ux_webhook_subscription UNIQUE(endpoint_id,event_type)
);
CREATE INDEX IF NOT EXISTS idx_webhook_subscriptions_event_type ON webhook_subscriptions(event_type);

CREATE TABLE IF NOT EXISTS inventory_snapshots (
  id BIGSERIAL PRIMARY KEY,
  snapshot_date VARCHAR(10) NOT NULL,
  location_type VARCHAR(40) NOT NULL,
  location_id BIGINT NOT NULL,
  product_id BIGINT NOT NULL,
  batch_id BIGINT NOT NULL,
  quantity BIGINT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT ux_inventory_snapshot UNIQUE(snapshot_date,location_type,location_id,product_id,batch_id)
);
CREATE INDEX IF NOT EXISTS idx_inventory_snapshots_date ON inventory_snapshots(snapshot_date);

CREATE TABLE IF NOT EXISTS reconciliation_runs (
  id BIGSERIAL PRIMARY KEY,
  run_type VARCHAR(80) NOT NULL,
  status VARCHAR(30) NOT NULL,
  checked_rows BIGINT NOT NULL DEFAULT 0,
  discrepancy_rows BIGINT NOT NULL DEFAULT 0,
  started_at TIMESTAMPTZ NOT NULL,
  finished_at TIMESTAMPTZ NULL,
  error_message TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_reconciliation_runs_status ON reconciliation_runs(status);

CREATE TABLE IF NOT EXISTS reconciliation_issues (
  id BIGSERIAL PRIMARY KEY,
  run_id BIGINT NOT NULL,
  location_type VARCHAR(40) NOT NULL,
  location_id BIGINT NOT NULL,
  product_id BIGINT NOT NULL,
  batch_id BIGINT NOT NULL,
  current_stock BIGINT NOT NULL,
  ledger_expected BIGINT NOT NULL,
  difference BIGINT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_reconciliation_issues_run_id ON reconciliation_issues(run_id);

CREATE TABLE IF NOT EXISTS audit_integrity_runs (
  id BIGSERIAL PRIMARY KEY,
  status VARCHAR(30) NOT NULL,
  checked_rows BIGINT NOT NULL DEFAULT 0,
  invalid_rows BIGINT NOT NULL DEFAULT 0,
  started_at TIMESTAMPTZ NOT NULL,
  finished_at TIMESTAMPTZ NULL,
  error_message TEXT NOT NULL DEFAULT ''
);
ALTER TABLE audit_logs ADD COLUMN IF NOT EXISTS prev_hash VARCHAR(64) NOT NULL DEFAULT '';
ALTER TABLE audit_logs ADD COLUMN IF NOT EXISTS hash VARCHAR(64) NOT NULL DEFAULT '';
CREATE INDEX IF NOT EXISTS idx_audit_logs_prev_hash_v11 ON audit_logs(prev_hash);
CREATE UNIQUE INDEX IF NOT EXISTS ux_audit_logs_hash_v11 ON audit_logs(hash) WHERE hash <> '';
ALTER TABLE webhook_deliveries ADD COLUMN IF NOT EXISTS outbox_id BIGINT NOT NULL DEFAULT 0;
CREATE INDEX IF NOT EXISTS idx_webhook_deliveries_outbox_v11 ON webhook_deliveries(outbox_id);
CREATE UNIQUE INDEX IF NOT EXISTS ux_webhook_delivery_outbox_endpoint_v11 ON webhook_deliveries(endpoint_id,outbox_id) WHERE outbox_id > 0;
