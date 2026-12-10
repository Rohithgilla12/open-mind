-- Openmind Pro billing. plan is the server's copy of the RevenueCat "pro"
-- entitlement; 'comp' is a free Pro grant that sync never overwrites. Nothing
-- here comps existing users: that's a one-off statement run at switch-on, so
-- accounts created while billing ships dark are covered too.

-- Fail fast instead of queueing every items query behind a lock wait if an
-- old process still holds a long-running transaction during the deploy.
SET LOCAL lock_timeout = '5s';

ALTER TABLE users
  ADD COLUMN plan text NOT NULL DEFAULT 'free' CHECK (plan IN ('free', 'pro', 'comp')),
  ADD COLUMN plan_expires_at timestamptz,
  ADD COLUMN plan_store text NOT NULL DEFAULT '',
  ADD COLUMN plan_synced_at timestamptz;

-- queued_at is when an item last entered 'pending': its insert, or a release
-- from 'held'. The /healthz staleness probe measures from it. created_at would
-- make a released item look days old, and updated_at moves on every retry,
-- which would hide a stuck queue.
ALTER TABLE items ADD COLUMN queued_at timestamptz NOT NULL DEFAULT now();

-- Counting the free allowance and finding held items stay index lookups.
CREATE INDEX IF NOT EXISTS items_user_status_idx ON items (user_id, status);

DROP INDEX IF EXISTS items_pending_created_idx;
CREATE INDEX IF NOT EXISTS items_pending_queued_idx ON items (queued_at) WHERE status = 'pending';
