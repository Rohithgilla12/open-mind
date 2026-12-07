-- Keeps the /healthz staleness probe (oldest pending item) an index lookup.
-- Partial, so it stays small: almost every row leaves 'pending' within seconds.
--
-- CONCURRENTLY is deliberately absent: migrate.go runs each file inside a
-- transaction, and CREATE INDEX CONCURRENTLY cannot run in one.
CREATE INDEX IF NOT EXISTS items_pending_created_idx ON items (created_at) WHERE status = 'pending';
