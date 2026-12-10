package billing_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/rohithgilla12/openmind/api/internal/billing"
	"github.com/rohithgilla12/openmind/api/internal/store/db"
)

type fakeRC struct {
	sub   billing.Subscriber
	err   error
	calls int
}

func (f *fakeRC) GetSubscriber(context.Context, string) (billing.Subscriber, error) {
	f.calls++
	return f.sub, f.err
}

func (f *fakeRC) DeleteSubscriber(context.Context, string) error { return nil }

func TestSync(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	expiry := now.Add(30 * 24 * time.Hour)

	newUser := func(plan string) uuid.UUID {
		uid := uuid.New()
		if err := s.Queries.EnsureUser(ctx, uid); err != nil {
			t.Fatalf("ensure user: %v", err)
		}
		if _, err := s.Queries.SetUserPlan(ctx, db.SetUserPlanParams{ID: uid, Plan: plan}); err != nil {
			t.Fatalf("set plan: %v", err)
		}
		return uid
	}

	t.Run("free to pro", func(t *testing.T) {
		uid := newUser("free")
		rc := &fakeRC{sub: billing.Subscriber{Entitled: true, ExpiresAt: &expiry, Store: "app_store"}}
		entitled, err := billing.Sync(ctx, s, rc, uid, now)
		if err != nil || !entitled {
			t.Fatalf("Sync = %v, %v; want true, nil", entitled, err)
		}
		row, _ := s.Queries.GetUserPlan(ctx, uid)
		if row.Plan != "pro" || !row.PlanExpiresAt.Time.Equal(expiry) {
			t.Errorf("plan = %+v, want pro until %v", row, expiry)
		}
	})

	t.Run("pro to free", func(t *testing.T) {
		uid := newUser("pro")
		entitled, err := billing.Sync(ctx, s, &fakeRC{}, uid, now)
		if err != nil || entitled {
			t.Fatalf("Sync = %v, %v; want false, nil", entitled, err)
		}
		if row, _ := s.Queries.GetUserPlan(ctx, uid); row.Plan != "free" {
			t.Errorf("plan = %q, want free", row.Plan)
		}
	})

	t.Run("comp is never overwritten", func(t *testing.T) {
		uid := newUser("comp")
		rc := &fakeRC{}
		entitled, err := billing.Sync(ctx, s, rc, uid, now)
		if err != nil || !entitled {
			t.Fatalf("Sync = %v, %v; want true, nil", entitled, err)
		}
		if row, _ := s.Queries.GetUserPlan(ctx, uid); row.Plan != "comp" {
			t.Errorf("plan = %q, want comp", row.Plan)
		}
		if rc.calls != 0 {
			t.Errorf("RevenueCat calls for a comp user = %d, want 0", rc.calls)
		}
	})

	t.Run("deleted user is done", func(t *testing.T) {
		rc := &fakeRC{}
		entitled, err := billing.Sync(ctx, s, rc, uuid.New(), now)
		if err != nil || entitled {
			t.Fatalf("Sync = %v, %v; want false, nil", entitled, err)
		}
		if rc.calls != 0 {
			t.Errorf("RevenueCat calls for a missing user = %d, want 0", rc.calls)
		}
	})

	t.Run("RevenueCat error leaves the plan alone", func(t *testing.T) {
		uid := newUser("pro")
		if _, err := billing.Sync(ctx, s, &fakeRC{err: errors.New("503")}, uid, now); err == nil {
			t.Fatal("Sync = nil error, want the RevenueCat error")
		}
		if row, _ := s.Queries.GetUserPlan(ctx, uid); row.Plan != "pro" {
			t.Errorf("plan = %q, want pro unchanged", row.Plan)
		}
	})
}
