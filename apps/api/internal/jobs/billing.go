package jobs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"github.com/rohithgilla12/openmind/api/internal/billing"
	"github.com/rohithgilla12/openmind/api/internal/store"
	"github.com/rohithgilla12/openmind/api/internal/store/db"
)

// releaseQueue runs release_held_items one at a time, so a large release
// can't crowd fresh saves out of the default queue.
const releaseQueue = "release"

// releaseChunk is how many held items one release_held_items job requeues.
const releaseChunk = 100

// releasedPriority is River's lowest priority: released backlog yields to
// every fresh save in the default queue.
const releasedPriority = 4

// sweepInterval is how often sweep_held_items looks for entitled users whose
// items are still held, catching a release that raced an in-flight enrich.
const sweepInterval = time.Hour

// SyncEntitlementArgs asks for a user's plan to be refreshed from RevenueCat.
type SyncEntitlementArgs struct {
	UserID uuid.UUID `json:"user_id"`
}

func (SyncEntitlementArgs) Kind() string { return "sync_entitlement" }

// SyncEntitlementWorker stores what RevenueCat says about the user, then
// starts a release if the user is entitled and has held items. It releases on
// every such sync, not only on the free-to-paid transition: an enrich job that
// read the free plan just before the upgrade can still mark an item held
// after the first release ran.
type SyncEntitlementWorker struct {
	river.WorkerDefaults[SyncEntitlementArgs]
	Store *store.Store
	RC    billing.RevenueCat
	River *river.Client[pgx.Tx]
}

func (w *SyncEntitlementWorker) Work(ctx context.Context, job *river.Job[SyncEntitlementArgs]) error {
	entitled, err := billing.Sync(ctx, w.Store, w.RC, job.Args.UserID, time.Now())
	if err != nil {
		return err
	}
	if !entitled {
		return nil
	}
	return EnqueueReleaseIfHeld(ctx, w.Store, w.River, job.Args.UserID)
}

// EnqueueReleaseIfHeld inserts a release_held_items job when the user has any
// held item. Shared by the sync job, the sync endpoint, and the sweep.
func EnqueueReleaseIfHeld(ctx context.Context, s *store.Store, rc *river.Client[pgx.Tx], userID uuid.UUID) error {
	held, err := s.Queries.HasHeldItems(ctx, userID)
	if err != nil {
		return fmt.Errorf("checking held items: %w", err)
	}
	if !held {
		return nil
	}
	if _, err := rc.Insert(ctx, ReleaseHeldItemsArgs{UserID: userID}, nil); err != nil {
		return fmt.Errorf("enqueueing release: %w", err)
	}
	return nil
}

// ReleaseHeldItemsArgs requeues one chunk of a user's held items for
// enrichment, then itself again until none are left.
type ReleaseHeldItemsArgs struct {
	UserID uuid.UUID `json:"user_id"`
}

func (ReleaseHeldItemsArgs) Kind() string { return "release_held_items" }

func (ReleaseHeldItemsArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: releaseQueue}
}

// ReleaseHeldItemsWorker flips up to releaseChunk held items back to pending
// and inserts their enrich jobs in the same transaction, so an item is never
// left pending without a job. A duplicate release finds nothing to flip.
type ReleaseHeldItemsWorker struct {
	river.WorkerDefaults[ReleaseHeldItemsArgs]
	Store *store.Store
	River *river.Client[pgx.Tx]
}

func (w *ReleaseHeldItemsWorker) Work(ctx context.Context, job *river.Job[ReleaseHeldItemsArgs]) error {
	uid := job.Args.UserID
	plan, err := w.Store.Queries.GetUserPlan(ctx, uid)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("loading plan: %w", err)
	}
	if !billing.Entitled(plan.Plan, plan.PlanExpiresAt, time.Now()) {
		return nil
	}

	tx, err := w.Store.Pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("beginning tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	ids, err := w.Store.Queries.WithTx(tx).ReleaseHeldItems(ctx, db.ReleaseHeldItemsParams{UserID: uid, ReleaseLimit: releaseChunk})
	if err != nil {
		return fmt.Errorf("releasing held items: %w", err)
	}
	if len(ids) == 0 {
		return nil
	}
	params := make([]river.InsertManyParams, len(ids))
	for i, id := range ids {
		params[i] = river.InsertManyParams{
			Args:       EnrichArgs{UserID: uid, ItemID: id, Released: true},
			InsertOpts: &river.InsertOpts{Priority: releasedPriority},
		}
	}
	if _, err := w.River.InsertManyTx(ctx, tx, params); err != nil {
		return fmt.Errorf("enqueueing released items: %w", err)
	}
	if len(ids) == releaseChunk {
		if _, err := w.River.InsertTx(ctx, tx, ReleaseHeldItemsArgs{UserID: uid}, nil); err != nil {
			return fmt.Errorf("enqueueing next release chunk: %w", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("committing release: %w", err)
	}
	slog.Info("released held items", "user_id", uid, "count", len(ids))
	return nil
}

// SweepHeldItemsArgs is the hourly safety net: it releases held items of
// entitled users, and re-syncs Pro users whose stored expiry just passed in
// case their renewal webhook was lost.
type SweepHeldItemsArgs struct{}

func (SweepHeldItemsArgs) Kind() string { return "sweep_held_items" }

type SweepHeldItemsWorker struct {
	river.WorkerDefaults[SweepHeldItemsArgs]
	Store *store.Store
	River *river.Client[pgx.Tx]
}

func (w *SweepHeldItemsWorker) Work(ctx context.Context, _ *river.Job[SweepHeldItemsArgs]) error {
	lapsed, err := w.Store.Queries.ListLapsedProUsers(ctx)
	if err != nil {
		return fmt.Errorf("listing lapsed pro users: %w", err)
	}
	for _, uid := range lapsed {
		if _, err := w.River.Insert(ctx, SyncEntitlementArgs{UserID: uid}, nil); err != nil {
			slog.Warn("sweep: enqueueing sync", "user_id", uid, "err", err)
		}
	}
	users, err := w.Store.Queries.ListUsersWithHeldItems(ctx)
	if err != nil {
		return fmt.Errorf("listing users with held items: %w", err)
	}
	now := time.Now()
	for _, uid := range users {
		plan, err := w.Store.Queries.GetUserPlan(ctx, uid)
		if err != nil || !billing.Entitled(plan.Plan, plan.PlanExpiresAt, now) {
			continue
		}
		if _, err := w.River.Insert(ctx, ReleaseHeldItemsArgs{UserID: uid}, nil); err != nil {
			slog.Warn("sweep: enqueueing release", "user_id", uid, "err", err)
		}
	}
	return nil
}

// DeleteRevenueCatSubscriberArgs removes a deleted account's customer record
// at RevenueCat. It doesn't cancel a store subscription; only the user can.
type DeleteRevenueCatSubscriberArgs struct {
	AppUserID string `json:"app_user_id"`
}

func (DeleteRevenueCatSubscriberArgs) Kind() string { return "delete_revenuecat_subscriber" }

type DeleteRevenueCatSubscriberWorker struct {
	river.WorkerDefaults[DeleteRevenueCatSubscriberArgs]
	RC billing.RevenueCat
}

func (w *DeleteRevenueCatSubscriberWorker) Work(ctx context.Context, job *river.Job[DeleteRevenueCatSubscriberArgs]) error {
	return w.RC.DeleteSubscriber(ctx, job.Args.AppUserID)
}
