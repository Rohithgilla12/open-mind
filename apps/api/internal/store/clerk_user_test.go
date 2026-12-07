package store_test

import (
	"context"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/rohithgilla12/openmind/api/internal/store/db"
)

func TestCreateUserFromClerkIsSafeUnderConcurrentFirstRequests(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	params := db.CreateUserFromClerkParams{
		ClerkUserID: pgtype.Text{String: "user_" + uuid.NewString(), Valid: true},
		Email:       "first@example.com",
	}

	const callers = 8
	ids := make([]uuid.UUID, callers)
	errs := make([]error, callers)
	var wg sync.WaitGroup
	for i := range callers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			u, err := s.Queries.CreateUserFromClerk(ctx, params)
			ids[i], errs[i] = u.ID, err
		}()
	}
	wg.Wait()

	for i := range callers {
		if errs[i] != nil {
			t.Fatalf("caller %d: %v", i, errs[i])
		}
		if ids[i] != ids[0] {
			t.Fatalf("caller %d got user %s, caller 0 got %s", i, ids[i], ids[0])
		}
	}

	later := params
	later.Email = "second@example.com"
	u, err := s.Queries.CreateUserFromClerk(ctx, later)
	if err != nil {
		t.Fatalf("repeat provisioning: %v", err)
	}
	if u.ID != ids[0] || u.Email != "first@example.com" {
		t.Fatalf("repeat provisioning returned id=%s email=%q, want the original row", u.ID, u.Email)
	}
}
