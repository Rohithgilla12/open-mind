package store_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/rohithgilla12/openmind/api/internal/store"
	"github.com/rohithgilla12/openmind/api/internal/store/db"
)

func newBillingUser(t *testing.T, s *store.Store) uuid.UUID {
	t.Helper()
	uid := uuid.New()
	if err := s.Queries.EnsureUser(context.Background(), uid); err != nil {
		t.Fatalf("ensure user: %v", err)
	}
	return uid
}

// seedItem inserts an item for uid and forces its status, card type, and feed
// membership, so counting rules can be exercised without running enrichment.
func seedItem(t *testing.T, s *store.Store, uid uuid.UUID, status, cardType string, feed, kept bool) uuid.UUID {
	t.Helper()
	ctx := context.Background()
	var feedID pgtype.UUID
	if feed {
		f, err := s.Queries.CreateFeed(ctx, db.CreateFeedParams{UserID: uid, Url: "https://example.com/feed/" + uuid.NewString()})
		if err != nil {
			t.Fatalf("create feed: %v", err)
		}
		feedID = pgtype.UUID{Bytes: f.ID, Valid: true}
	}
	item, err := s.Queries.CreateItem(ctx, db.CreateItemParams{UserID: uid, Url: "https://example.com/" + uuid.NewString()})
	if err != nil {
		t.Fatalf("create item: %v", err)
	}
	if _, err := s.Pool.Exec(ctx,
		`UPDATE items SET status = $2, card_type = $3, feed_id = $4, kept_at = CASE WHEN $5 THEN now() END WHERE id = $1`,
		item.ID, status, cardType, feedID, kept); err != nil {
		t.Fatalf("shaping item: %v", err)
	}
	return item.ID
}

func TestCountAllowanceItems(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	uid := newBillingUser(t, s)
	seedItem(t, s, uid, "enriched", "article", false, false)
	seedItem(t, s, uid, "enriched", "quote", false, false)  // highlights carry any text
	seedItem(t, s, uid, "enriched", "article", true, false) // kept, enriched, then unkept
	seedItem(t, s, uid, "enriched", "article", true, true)
	seedItem(t, s, uid, "pending", "article", false, false)
	seedItem(t, s, uid, "held", "article", false, false)
	seedItem(t, s, uid, "failed", "article", false, false)

	got, err := s.Queries.CountAllowanceItems(ctx, uid)
	if err != nil {
		t.Fatalf("count: %v", err)
	}
	if got != 4 {
		t.Errorf("CountAllowanceItems = %d, want 4 (every enriched item)", got)
	}

	other := newBillingUser(t, s)
	if n, _ := s.Queries.CountAllowanceItems(ctx, other); n != 0 {
		t.Errorf("another user's count = %d, want 0", n)
	}
}

func TestCountHeldItemsIgnoresUnkeptFeedItems(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	uid := newBillingUser(t, s)
	seedItem(t, s, uid, "held", "article", false, false)
	seedItem(t, s, uid, "held", "article", true, true)
	seedItem(t, s, uid, "held", "article", true, false)

	got, err := s.Queries.CountHeldItems(ctx, uid)
	if err != nil {
		t.Fatalf("count: %v", err)
	}
	if got != 2 {
		t.Errorf("CountHeldItems = %d, want 2", got)
	}
}

func TestReleaseHeldItemsChunks(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	uid := newBillingUser(t, s)
	for range 250 {
		seedItem(t, s, uid, "held", "article", false, false)
	}

	for i, want := range []int{100, 100, 50, 0} {
		ids, err := s.Queries.ReleaseHeldItems(ctx, db.ReleaseHeldItemsParams{UserID: uid, ReleaseLimit: 100})
		if err != nil {
			t.Fatalf("release %d: %v", i, err)
		}
		if len(ids) != want {
			t.Fatalf("release %d returned %d ids, want %d", i, len(ids), want)
		}
	}
	var pending int
	if err := s.Pool.QueryRow(ctx, `SELECT count(*) FROM items WHERE user_id = $1 AND status = 'pending'`, uid).Scan(&pending); err != nil {
		t.Fatalf("counting: %v", err)
	}
	if pending != 250 {
		t.Errorf("pending after release = %d, want 250", pending)
	}
}

func TestListUsersWithHeldItems(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	a, b := newBillingUser(t, s), newBillingUser(t, s)
	seedItem(t, s, a, "held", "article", false, false)
	seedItem(t, s, a, "held", "article", false, false)
	seedItem(t, s, b, "enriched", "article", false, false)

	got, err := s.Queries.ListUsersWithHeldItems(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(got) != 1 || got[0] != a {
		t.Errorf("ListUsersWithHeldItems = %v, want [%s]", got, a)
	}
}

func TestUserPlanRoundTrip(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	uid := newBillingUser(t, s)

	row, err := s.Queries.GetUserPlan(ctx, uid)
	if err != nil {
		t.Fatalf("get plan: %v", err)
	}
	if row.Plan != "free" || row.PlanExpiresAt.Valid {
		t.Fatalf("new user plan = %+v, want free with no expiry", row)
	}

	n, err := s.Queries.SetUserPlan(ctx, db.SetUserPlanParams{ID: uid, Plan: "pro", PlanStore: "app_store"})
	if err != nil || n != 1 {
		t.Fatalf("set plan: rows=%d err=%v", n, err)
	}
	row, _ = s.Queries.GetUserPlan(ctx, uid)
	if row.Plan != "pro" {
		t.Errorf("plan = %q, want pro", row.Plan)
	}

	exists, err := s.Queries.UserExists(ctx, uuid.New())
	if err != nil || exists {
		t.Errorf("UserExists(random) = %v, %v; want false, nil", exists, err)
	}
}

func TestOldestPendingAgeUsesQueuedAt(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	uid := newBillingUser(t, s)
	id := seedItem(t, s, uid, "held", "article", false, false)
	if _, err := s.Pool.Exec(ctx, `UPDATE items SET created_at = now() - interval '2 days', queued_at = now() - interval '2 days' WHERE id = $1`, id); err != nil {
		t.Fatalf("backdating: %v", err)
	}
	if _, err := s.Queries.ReleaseHeldItems(ctx, db.ReleaseHeldItemsParams{UserID: uid, ReleaseLimit: 100}); err != nil {
		t.Fatalf("release: %v", err)
	}
	age, err := s.Queries.OldestPendingItemAgeSeconds(ctx)
	if err != nil {
		t.Fatalf("age: %v", err)
	}
	if age > 60 {
		t.Errorf("oldest pending age = %ds, want a just-released item to count as fresh", age)
	}
}

// A retry bumps updated_at on every attempt; the probe must still see how
// long the item has been waiting, or a stuck queue would look healthy.
func TestOldestPendingAgeIgnoresRetryUpdates(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	uid := newBillingUser(t, s)
	id := seedItem(t, s, uid, "pending", "article", false, false)
	if _, err := s.Pool.Exec(ctx, `UPDATE items SET queued_at = now() - interval '7 hours', updated_at = now() WHERE id = $1`, id); err != nil {
		t.Fatalf("aging: %v", err)
	}
	age, err := s.Queries.OldestPendingItemAgeSeconds(ctx)
	if err != nil {
		t.Fatalf("age: %v", err)
	}
	if age < 7*3600-60 {
		t.Errorf("oldest pending age = %ds, want about 7h despite a fresh updated_at", age)
	}
}
