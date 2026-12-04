-- v7 incremental migration: indexes for hot paths introduced in production workloads.
CREATE INDEX IF NOT EXISTS idx_inventory_stocks_location_product_batch
ON inventory_stocks(location_type, location_id, product_id, batch_id);

CREATE INDEX IF NOT EXISTS idx_inventory_movements_reference
ON inventory_movements(reference_type, reference_id);

CREATE INDEX IF NOT EXISTS idx_approval_requests_entity_status
ON approval_requests(entity_type, entity_id, status);

CREATE INDEX IF NOT EXISTS idx_notifications_user_read_created
ON notifications(user_id, read_at, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_notifications_role_read_created
ON notifications(role, read_at, created_at DESC);
