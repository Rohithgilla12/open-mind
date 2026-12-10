package store_test

import (
	"context"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pgvector/pgvector-go"
	"github.com/rohithgilla12/openmind/api/internal/store"
	"github.com/rohithgilla12/openmind/api/internal/store/db"
)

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
	pool.Exec(ctx, `TRUNCATE items, item_embeddings, jev_decisions CASCADE`)
	return store.New(pool)
}

func TestItemLifecycle(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	userID := uuid.New()
	if err := s.Queries.EnsureUser(ctx, userID); err != nil {
		t.Fatalf("ensure user: %v", err)
	}
	item, err := s.Queries.CreateItem(ctx, db.CreateItemParams{UserID: userID, Url: "https://example.com", Body: ""})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if item.Status != "pending" {
		t.Errorf("status = %q, want pending", item.Status)
	}
	vec := make([]float32, 768)
	vec[0] = 1
	if err := s.Queries.UpsertEmbedding(ctx, db.UpsertEmbeddingParams{ItemID: item.ID, UserID: userID, Embedding: pgvector.NewVector(vec)}); err != nil {
		t.Fatalf("upsert embedding: %v", err)
	}
	otherUser := uuid.New()
	s.Queries.EnsureUser(ctx, otherUser)
	if _, err := s.Queries.GetItem(ctx, db.GetItemParams{UserID: otherUser, ID: item.ID}); err == nil {
		t.Error("cross-tenant read succeeded; want no rows")
	}
}

func TestOldestPendingItemAgeSeconds(t *testing.T) {
	type seed struct {
		status string
		age    string
	}
	tests := []struct {
		name  string
		seeds []seed
		want  int64
	}{
		{"no items", nil, 0},
		{"only settled items", []seed{{"enriched", "48 hours"}, {"failed", "48 hours"}}, 0},
		{"oldest pending wins", []seed{{"pending", "10 minutes"}, {"pending", "2 hours"}}, 7200},
		{"old settled items ignored", []seed{{"enriched", "48 hours"}, {"failed", "72 hours"}, {"pending", "1 hour"}}, 3600},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := testStore(t)
			ctx := context.Background()
			userID := uuid.New()
			if err := s.Queries.EnsureUser(ctx, userID); err != nil {
				t.Fatalf("ensure user: %v", err)
			}
			for _, sd := range tt.seeds {
				item, err := s.Queries.CreateItem(ctx, db.CreateItemParams{UserID: userID, Body: "note"})
				if err != nil {
					t.Fatalf("create: %v", err)
				}
				if _, err := s.Pool.Exec(ctx, `UPDATE items SET status = $2, created_at = now() - $3::interval, queued_at = now() - $3::interval WHERE id = $1`, item.ID, sd.status, sd.age); err != nil {
					t.Fatalf("backdating: %v", err)
				}
			}
			got, err := s.Queries.OldestPendingItemAgeSeconds(ctx)
			if err != nil {
				t.Fatalf("query: %v", err)
			}
			if got < tt.want || got > tt.want+2 {
				t.Errorf("age = %ds, want %ds", got, tt.want)
			}
		})
	}
}
