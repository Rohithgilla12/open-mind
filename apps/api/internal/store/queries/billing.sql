-- name: GetUserPlan :one
SELECT plan, plan_expires_at, plan_store FROM users WHERE id = $1;

-- name: SetUserPlan :execrows
UPDATE users SET plan = $2, plan_expires_at = $3, plan_store = $4, plan_synced_at = now() WHERE id = $1 AND plan <> 'comp';

-- name: UserExists :one
SELECT EXISTS (SELECT 1 FROM users WHERE id = $1);

-- Items that used up free AI: every enriched item, wherever it came from.
-- Feed items only reach 'enriched' on the free plan once kept, and they keep
-- counting if later unkept, so keep-then-unkeep can't recycle a slot.
-- Quote cards count too: a highlight can carry any text. Deleting an item
-- frees its slot.
-- name: CountAllowanceItems :one
SELECT count(*) FROM items WHERE user_id = $1 AND status = 'enriched';

-- Library saves waiting for AI. Held unkept feed items are left out: they're
-- feed reading, not saves the user is waiting on.
-- name: CountHeldItems :one
SELECT count(*) FROM items
WHERE user_id = $1 AND status = 'held' AND (feed_id IS NULL OR kept_at IS NOT NULL);

-- Releases the oldest held items (library and feed alike) back to 'pending'
-- in one atomic statement, so a duplicate release can't double-queue an item.
-- name: ReleaseHeldItems :many
UPDATE items SET status = 'pending', queued_at = now(), updated_at = now()
WHERE id IN (
  SELECT i.id FROM items i
  WHERE i.user_id = sqlc.arg(user_id) AND i.status = 'held'
  ORDER BY i.created_at
  LIMIT sqlc.arg(release_limit)
)
RETURNING id;

-- name: ListUsersWithHeldItems :many
-- Cross-tenant by design: the hourly sweep finds whose held items to release.
SELECT DISTINCT user_id FROM items WHERE status = 'held';

-- Any held item at all, feed items included: an upgrade releases those too.
-- name: HasHeldItems :one
SELECT EXISTS (SELECT 1 FROM items WHERE user_id = $1 AND status = 'held');

-- Pro users whose stored expiry passed in the last 30 days. The hourly sweep
-- re-syncs them, so a lost renewal webhook doesn't leave a payer on free.
-- name: ListLapsedProUsers :many
-- Cross-tenant by design: billing sweep.
SELECT id FROM users
WHERE plan = 'pro' AND plan_expires_at < now() AND plan_expires_at > now() - interval '30 days';
