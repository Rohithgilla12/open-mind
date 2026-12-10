package billing

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/rohithgilla12/openmind/api/internal/store"
	"github.com/rohithgilla12/openmind/api/internal/store/db"
)

// Sync copies the user's RevenueCat entitlement into users.plan and reports
// whether the user is entitled afterwards. It never trusts a webhook body:
// every caller (webhook job, the app's post-purchase sync) lands here and
// stores what RevenueCat says now. A comp account is left alone without
// asking RevenueCat, and a user that no longer exists is done, not an error.
func Sync(ctx context.Context, s *store.Store, rc RevenueCat, userID uuid.UUID, now time.Time) (bool, error) {
	q := s.Queries
	exists, err := q.UserExists(ctx, userID)
	if err != nil {
		return false, fmt.Errorf("checking user: %w", err)
	}
	if !exists {
		return false, nil
	}
	current, err := q.GetUserPlan(ctx, userID)
	if err != nil {
		return false, fmt.Errorf("loading plan: %w", err)
	}
	if current.Plan == PlanComp {
		return true, nil
	}
	sub, err := rc.GetSubscriber(ctx, userID.String())
	if err != nil {
		return false, fmt.Errorf("fetching subscriber: %w", err)
	}
	params := db.SetUserPlanParams{ID: userID, Plan: PlanFree}
	if sub.Entitled {
		params.Plan = PlanPro
		params.PlanStore = sub.Store
		if sub.ExpiresAt != nil {
			params.PlanExpiresAt = pgtype.Timestamptz{Time: *sub.ExpiresAt, Valid: true}
		}
	}
	rows, err := q.SetUserPlan(ctx, params)
	if err != nil {
		return false, fmt.Errorf("saving plan: %w", err)
	}
	if rows == 0 {
		// The update is guarded against overwriting comp, so the plan changed
		// under us (a comp grant, or the user was deleted). Report what's stored.
		stored, err := q.GetUserPlan(ctx, userID)
		if err != nil {
			return false, nil
		}
		return Entitled(stored.Plan, stored.PlanExpiresAt, now), nil
	}
	return Entitled(params.Plan, params.PlanExpiresAt, now), nil
}
