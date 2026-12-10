package enrich_test

import (
	"context"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"
	"github.com/rohithgilla12/openmind/api/internal/ai"
	"github.com/rohithgilla12/openmind/api/internal/enrich"
	"github.com/rohithgilla12/openmind/api/internal/store/db"
)

// countingAI wraps the fake provider and counts every per-item AI call.
type countingAI struct {
	*ai.Fake
	calls atomic.Int64
}

func (c *countingAI) Summarise(ctx context.Context, title, body string) (string, error) {
	c.calls.Add(1)
	return c.Fake.Summarise(ctx, title, body)
}

func (c *countingAI) Tag(ctx context.Context, title, body string) ([]string, error) {
	c.calls.Add(1)
	return c.Fake.Tag(ctx, title, body)
}

func (c *countingAI) Embed(ctx context.Context, text string) ([]float32, error) {
	c.calls.Add(1)
	return c.Fake.Embed(ctx, text)
}

type fixedGate struct{ allow bool }

func (g *fixedGate) AllowAI(context.Context, uuid.UUID, uuid.UUID) (bool, error) {
	return g.allow, nil
}

func TestGateHoldsWithoutAICalls(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	userID := uuid.New()
	if err := s.Queries.EnsureUser(ctx, userID); err != nil {
		t.Fatalf("ensure user: %v", err)
	}
	srv := serveFixture(t, "testdata/article.html")
	item, err := s.Queries.CreateItem(ctx, db.CreateItemParams{UserID: userID, Url: srv.URL})
	if err != nil {
		t.Fatalf("create item: %v", err)
	}
	provider := &countingAI{Fake: ai.NewFake()}
	gate := &fixedGate{allow: false}
	p := &enrich.Pipeline{Store: s, AI: provider, Extractor: enrich.NewTrafilatura(srv.Client()), Gate: gate}

	if err := p.Run(ctx, userID, item.ID); err != nil {
		t.Fatalf("held run: %v", err)
	}
	held, _ := s.Queries.GetItem(ctx, db.GetItemParams{UserID: userID, ID: item.ID})
	if held.Status != "held" {
		t.Fatalf("status = %q, want held", held.Status)
	}
	if held.Title == "" {
		t.Error("held item lost its extracted title")
	}
	if held.Summary != "" || len(held.Tags) != 0 {
		t.Errorf("held item has AI output: summary=%q tags=%v", held.Summary, held.Tags)
	}
	if n := provider.calls.Load(); n != 0 {
		t.Errorf("AI calls while held = %d, want 0", n)
	}

	gate.allow = true
	if err := p.Run(ctx, userID, item.ID); err != nil {
		t.Fatalf("released run: %v", err)
	}
	released, _ := s.Queries.GetItem(ctx, db.GetItemParams{UserID: userID, ID: item.ID})
	if released.Status != "enriched" || released.Summary == "" {
		t.Errorf("after release: status=%q summary=%q, want enriched with a summary", released.Status, released.Summary)
	}
}
