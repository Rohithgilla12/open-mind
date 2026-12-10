package jobs_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/rohithgilla12/openmind/api/internal/billing"
	"github.com/rohithgilla12/openmind/api/internal/enrich"
	"github.com/rohithgilla12/openmind/api/internal/jobs"
	"github.com/rohithgilla12/openmind/api/internal/reelmedia"
	"github.com/rohithgilla12/openmind/api/internal/store"
	"github.com/rohithgilla12/openmind/api/internal/store/db"
)

type stubRC struct{ sub billing.Subscriber }

func (r stubRC) GetSubscriber(context.Context, string) (billing.Subscriber, error) { return r.sub, nil }
func (stubRC) DeleteSubscriber(context.Context, string) error                      { return nil }

func billingFixture(t *testing.T) (*store.Store, *river.Client[pgx.Tx]) {
	t.Helper()
	s := newEnrichLifecycleTestStore(t)
	if _, err := s.Pool.Exec(context.Background(), `TRUNCATE river_job`); err != nil {
		t.Fatalf("truncate river_job: %v", err)
	}
	rc, err := jobs.NewRiverClient(s.Pool, &enrich.Pipeline{Store: s}, nil, jobs.KindleDeps{}, jobs.NotifyDeps{}, nil, reelmedia.ModeThumbnail, nil, false, "", nil)
	if err != nil {
		t.Fatalf("river: %v", err)
	}
	return s, rc
}

func billingUser(t *testing.T, s *store.Store, plan string, expires pgtype.Timestamptz, held int) uuid.UUID {
	t.Helper()
	ctx := context.Background()
	uid := uuid.New()
	if err := s.Queries.EnsureUser(ctx, uid); err != nil {
		t.Fatalf("ensure user: %v", err)
	}
	if _, err := s.Queries.SetUserPlan(ctx, db.SetUserPlanParams{ID: uid, Plan: plan, PlanExpiresAt: expires}); err != nil {
		t.Fatalf("set plan: %v", err)
	}
	if held > 0 {
		if _, err := s.Pool.Exec(ctx,
			`INSERT INTO items (user_id, url, status) SELECT $1, 'https://example.com/held/' || g, 'held' FROM generate_series(1, $2) g`,
			uid, held); err != nil {
			t.Fatalf("seeding held items: %v", err)
		}
	}
	return uid
}

func jobCount(t *testing.T, s *store.Store, kind string) int {
	t.Helper()
	var n int
	if err := s.Pool.QueryRow(context.Background(), `SELECT count(*) FROM river_job WHERE kind = $1`, kind).Scan(&n); err != nil {
		t.Fatalf("counting %s: %v", kind, err)
	}
	return n
}

func TestSyncEntitlementEnqueuesRelease(t *testing.T) {
	s, rc := billingFixture(t)
	ctx := context.Background()
	uid := billingUser(t, s, "free", pgtype.Timestamptz{}, 3)
	future := time.Now().Add(30 * 24 * time.Hour)

	w := &jobs.SyncEntitlementWorker{Store: s, RC: stubRC{billing.Subscriber{Entitled: true, ExpiresAt: &future, Store: "app_store"}}, River: rc}
	if err := w.Work(ctx, &river.Job[jobs.SyncEntitlementArgs]{Args: jobs.SyncEntitlementArgs{UserID: uid}}); err != nil {
		t.Fatalf("work: %v", err)
	}
	if n := jobCount(t, s, jobs.ReleaseHeldItemsArgs{}.Kind()); n != 1 {
		t.Errorf("release jobs = %d, want 1", n)
	}
}

func TestSyncEntitlementNotEntitledReleasesNothing(t *testing.T) {
	s, rc := billingFixture(t)
	uid := billingUser(t, s, "free", pgtype.Timestamptz{}, 3)
	w := &jobs.SyncEntitlementWorker{Store: s, RC: stubRC{}, River: rc}
	if err := w.Work(context.Background(), &river.Job[jobs.SyncEntitlementArgs]{Args: jobs.SyncEntitlementArgs{UserID: uid}}); err != nil {
		t.Fatalf("work: %v", err)
	}
	if n := jobCount(t, s, jobs.ReleaseHeldItemsArgs{}.Kind()); n != 0 {
		t.Errorf("release jobs = %d, want 0", n)
	}
}

func TestReleaseHeldItemsChunks(t *testing.T) {
	s, rc := billingFixture(t)
	ctx := context.Background()
	uid := billingUser(t, s, "comp", pgtype.Timestamptz{}, 250)
	w := &jobs.ReleaseHeldItemsWorker{Store: s, River: rc}

	for range 3 {
		if err := w.Work(ctx, &river.Job[jobs.ReleaseHeldItemsArgs]{Args: jobs.ReleaseHeldItemsArgs{UserID: uid}}); err != nil {
			t.Fatalf("work: %v", err)
		}
	}
	if n := jobCount(t, s, jobs.EnrichArgs{}.Kind()); n != 250 {
		t.Errorf("enrich jobs = %d, want 250", n)
	}
	// Chunks 1 and 2 were full, so each queued a follow-up; chunk 3 (50) didn't.
	if n := jobCount(t, s, jobs.ReleaseHeldItemsArgs{}.Kind()); n != 2 {
		t.Errorf("follow-up release jobs = %d, want 2", n)
	}
	var lowPriority int
	if err := s.Pool.QueryRow(ctx,
		`SELECT count(*) FROM river_job WHERE kind = $1 AND priority = 4 AND (args->>'released')::boolean`,
		jobs.EnrichArgs{}.Kind()).Scan(&lowPriority); err != nil {
		t.Fatalf("counting: %v", err)
	}
	if lowPriority != 250 {
		t.Errorf("released enrich jobs at priority 4 = %d, want 250", lowPriority)
	}
	if held, _ := s.Queries.HasHeldItems(ctx, uid); held {
		t.Error("items still held after the release finished")
	}
}

func TestReleaseSkipsExpiredPro(t *testing.T) {
	s, rc := billingFixture(t)
	ctx := context.Background()
	past := pgtype.Timestamptz{Time: time.Now().Add(-time.Hour), Valid: true}
	uid := billingUser(t, s, "pro", past, 5)
	w := &jobs.ReleaseHeldItemsWorker{Store: s, River: rc}
	if err := w.Work(ctx, &river.Job[jobs.ReleaseHeldItemsArgs]{Args: jobs.ReleaseHeldItemsArgs{UserID: uid}}); err != nil {
		t.Fatalf("work: %v", err)
	}
	if n := jobCount(t, s, jobs.EnrichArgs{}.Kind()); n != 0 {
		t.Errorf("enrich jobs for an expired user = %d, want 0", n)
	}
}

func TestSweepReleasesOnlyEntitledUsers(t *testing.T) {
	s, rc := billingFixture(t)
	ctx := context.Background()
	past := pgtype.Timestamptz{Time: time.Now().Add(-time.Hour), Valid: true}
	billingUser(t, s, "comp", pgtype.Timestamptz{}, 2)
	lapsed := billingUser(t, s, "pro", past, 2)
	billingUser(t, s, "free", pgtype.Timestamptz{}, 2)

	w := &jobs.SweepHeldItemsWorker{Store: s, River: rc}
	if err := w.Work(ctx, &river.Job[jobs.SweepHeldItemsArgs]{}); err != nil {
		t.Fatalf("work: %v", err)
	}
	if n := jobCount(t, s, jobs.ReleaseHeldItemsArgs{}.Kind()); n != 1 {
		t.Errorf("release jobs = %d, want 1 (the comp user only)", n)
	}
	// The pro user lapsed an hour ago: re-sync in case a renewal webhook was lost.
	var n int
	if err := s.Pool.QueryRow(ctx, `SELECT count(*) FROM river_job WHERE kind = $1 AND args->>'user_id' = $2`,
		jobs.SyncEntitlementArgs{}.Kind(), lapsed.String()).Scan(&n); err != nil {
		t.Fatalf("counting sync jobs: %v", err)
	}
	if n != 1 {
		t.Errorf("sync jobs for the lapsed pro user = %d, want 1", n)
	}
}
