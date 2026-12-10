package billing

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/rohithgilla12/openmind/api/internal/store"
	"github.com/rohithgilla12/openmind/api/internal/store/db"
)

// Gate decides whether an item may use AI enrichment. When Enabled is false
// (no RevenueCat configuration, or a self-hosted token-mode server) every item
// is allowed, so instances without billing behave exactly as before.
type Gate struct {
	Store   *store.Store
	Enabled bool
	// Now defaults to time.Now; tests pin it.
	Now func() time.Time
}

// AllowAI applies the rules in order, cheapest first: billing off; an item
// already enriched (re-enriching never gets held); an entitled user; then, on
// the free plan, unkept feed items are refused and every other item is allowed
// while the account is under FreeAllowance. A missing item or user is
// allowed: the pipeline reports the missing item itself.
func (g *Gate) AllowAI(ctx context.Context, userID, itemID uuid.UUID) (bool, error) {
	if !g.Enabled {
		return true, nil
	}
	q := g.Store.Queries
	item, err := q.GetItem(ctx, db.GetItemParams{UserID: userID, ID: itemID})
	if errors.Is(err, pgx.ErrNoRows) {
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("loading item: %w", err)
	}
	if item.Status == "enriched" {
		return true, nil
	}
	plan, err := q.GetUserPlan(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("loading plan: %w", err)
	}
	if Entitled(plan.Plan, plan.PlanExpiresAt, g.now()) {
		return true, nil
	}
	if item.FeedID.Valid && !item.KeptAt.Valid {
		return false, nil
	}
	used, err := q.CountAllowanceItems(ctx, userID)
	if err != nil {
		return false, fmt.Errorf("counting allowance: %w", err)
	}
	return used < FreeAllowance, nil
}

func (g *Gate) now() time.Time {
	if g.Now != nil {
		return g.Now()
	}
	return time.Now()
}
