ALTER TABLE stock_request_items
  ADD COLUMN IF NOT EXISTS batch_id BIGINT NOT NULL DEFAULT 0;

CREATE INDEX IF NOT EXISTS idx_stock_request_items_batch
ON stock_request_items(batch_id);
