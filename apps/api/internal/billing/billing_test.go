package billing_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rohithgilla12/openmind/api/internal/billing"
	"github.com/rohithgilla12/openmind/api/internal/store"
	"github.com/rohithgilla12/openmind/api/internal/store/db"
)

var now = time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)

func ts(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }

func TestEntitled(t *testing.T) {
	tests := []struct {
		name    string
		plan    string
		expires pgtype.Timestamptz
		want    bool
	}{
		{"comp never expires", "comp", ts(now.Add(-time.Hour)), true},
		{"pro without expiry is lifetime", "pro", pgtype.Timestamptz{}, true},
		{"pro before expiry", "pro", ts(now.Add(time.Hour)), true},
		{"pro after expiry", "pro", ts(now.Add(-time.Second)), false},
		{"free", "free", pgtype.Timestamptz{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := billing.Entitled(tt.plan, tt.expires, now); got != tt.want {
				t.Errorf("Entitled(%q) = %v, want %v", tt.plan, got, tt.want)
			}
		})
	}
}

func testStore(t *testing.T) *store.Store {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		url = "postgres://openmind:openmind@localhost:5433/openmind_test"
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatalf("connecting: %v", err)
	}
	t.Cleanup(pool.Close)
	if err := store.Migrate(ctx, pool); err != nil {
		t.Fatalf("migrating: %v", err)
	}
	return store.New(pool)
}

type itemShape struct {
	status, cardType string
	feed, kept       bool
}

func seed(t *testing.T, s *store.Store, uid uuid.UUID, shape itemShape) uuid.UUID {
	t.Helper()
	ctx := context.Background()
	var feedID pgtype.UUID
	if shape.feed {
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
		item.ID, shape.status, shape.cardType, feedID, shape.kept); err != nil {
		t.Fatalf("shaping item: %v", err)
	}
	return item.ID
}

// fillAllowance gives uid n counted (enriched library) items in one statement.
func fillAllowance(t *testing.T, s *store.Store, uid uuid.UUID, n int) {
	t.Helper()
	if _, err := s.Pool.Exec(context.Background(),
		`INSERT INTO items (user_id, url, status) SELECT $1, 'https://example.com/fill/' || g, 'enriched' FROM generate_series(1, $2) g`,
		uid, n); err != nil {
		t.Fatalf("filling allowance: %v", err)
	}
}

func TestGateAllowAI(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	pending := itemShape{status: "pending", cardType: "article"}
	future, past := ts(now.Add(24*time.Hour)), ts(now.Add(-24*time.Hour))

	tests := []struct {
		name    string
		enabled bool
		plan    string
		expires pgtype.Timestamptz
		counted int
		item    itemShape
		want    bool
	}{
		{"billing off allows everything", false, "free", pgtype.Timestamptz{}, 500, itemShape{status: "pending", cardType: "article", feed: true}, true},
		{"free under the allowance", true, "free", pgtype.Timestamptz{}, billing.FreeAllowance - 1, pending, true},
		{"free at the allowance", true, "free", pgtype.Timestamptz{}, billing.FreeAllowance, pending, false},
		{"re-enriching an enriched item at the allowance", true, "free", pgtype.Timestamptz{}, billing.FreeAllowance, itemShape{status: "enriched", cardType: "article"}, true},
		{"quote card at the allowance", true, "free", pgtype.Timestamptz{}, billing.FreeAllowance, itemShape{status: "pending", cardType: "quote"}, false},
		{"comp at the allowance", true, "comp", pgtype.Timestamptz{}, billing.FreeAllowance, pending, true},
		{"pro at the allowance", true, "pro", future, billing.FreeAllowance, pending, true},
		{"expired pro at the allowance", true, "pro", past, billing.FreeAllowance, pending, false},
		{"free unkept feed item with nothing saved", true, "free", pgtype.Timestamptz{}, 0, itemShape{status: "pending", cardType: "article", feed: true}, false},
		{"free kept feed item under the allowance", true, "free", pgtype.Timestamptz{}, 0, itemShape{status: "held", cardType: "article", feed: true, kept: true}, true},
		{"pro unkept feed item", true, "pro", future, 0, itemShape{status: "pending", cardType: "article", feed: true}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uid := uuid.New()
			if err := s.Queries.EnsureUser(ctx, uid); err != nil {
				t.Fatalf("ensure user: %v", err)
			}
			if _, err := s.Queries.SetUserPlan(ctx, db.SetUserPlanParams{ID: uid, Plan: tt.plan, PlanExpiresAt: tt.expires}); err != nil {
				t.Fatalf("set plan: %v", err)
			}
			fillAllowance(t, s, uid, tt.counted)
			itemID := seed(t, s, uid, tt.item)

			g := &billing.Gate{Store: s, Enabled: tt.enabled, Now: func() time.Time { return now }}
			got, err := g.AllowAI(ctx, uid, itemID)
			if err != nil {
				t.Fatalf("AllowAI: %v", err)
			}
			if got != tt.want {
				t.Errorf("AllowAI = %v, want %v", got, tt.want)
			}
		})
	}
}
