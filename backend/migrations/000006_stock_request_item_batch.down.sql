DROP INDEX IF EXISTS idx_stock_request_items_batch;

ALTER TABLE stock_request_items
  DROP COLUMN IF EXISTS batch_id;
