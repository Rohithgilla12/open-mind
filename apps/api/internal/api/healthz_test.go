package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rohithgilla12/openmind/api/internal/ai"
	"github.com/rohithgilla12/openmind/api/internal/api"
	"github.com/rohithgilla12/openmind/api/internal/store"
	"github.com/rohithgilla12/openmind/api/internal/store/db"
)

func healthzServer(s *store.Store, staleAfter time.Duration) *httptest.Server {
	return httptest.NewServer(api.NewServer(s, nil, ai.NewNoop(), api.AuthConfig{Mode: api.AuthModeToken, LegacyToken: "sekret"}, nil, 0, nil, api.KindleConfig{}, nil, nil, staleAfter))
}

func getHealthz(t *testing.T, srv *httptest.Server) (int, map[string]json.RawMessage) {
	t.Helper()
	resp, err := http.Get(srv.URL + "/healthz")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer resp.Body.Close()
	var body map[string]json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return resp.StatusCode, body
}

func TestHealthzEnrichmentStaleness(t *testing.T) {
	type seed struct {
		status string
		age    string
	}
	tests := []struct {
		name       string
		seeds      []seed
		wantStatus api.HealthStatus
		wantStale  bool
		wantAge    int64
	}{
		{"no pending items", nil, api.Ok, false, 0},
		{"pending newer than threshold", []seed{{"pending", "1 hour"}}, api.Ok, false, 3600},
		{"pending older than threshold", []seed{{"pending", "7 hours"}}, api.Degraded, true, 25200},
		{"old settled items ignored", []seed{{"enriched", "7 hours"}, {"failed", "7 hours"}}, api.Ok, false, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _, _ := testDeps(t)
			ctx := context.Background()
			for _, sd := range tt.seeds {
				item, err := s.Queries.CreateItem(ctx, db.CreateItemParams{UserID: api.DevUserID, Body: "note"})
				if err != nil {
					t.Fatalf("create: %v", err)
				}
				if _, err := s.Pool.Exec(ctx, `UPDATE items SET status = $2, created_at = now() - $3::interval, queued_at = now() - $3::interval WHERE id = $1`, item.ID, sd.status, sd.age); err != nil {
					t.Fatalf("backdating: %v", err)
				}
			}
			srv := healthzServer(s, 6*time.Hour)
			t.Cleanup(srv.Close)

			code, raw := getHealthz(t, srv)
			if code != http.StatusOK {
				t.Fatalf("http status = %d, want 200 even when degraded", code)
			}
			var status api.HealthStatus
			if err := json.Unmarshal(raw["status"], &status); err != nil {
				t.Fatalf("status: %v", err)
			}
			if status != tt.wantStatus {
				t.Errorf("status = %q, want %q", status, tt.wantStatus)
			}
			if raw["enrichment"] == nil {
				t.Fatal("enrichment missing")
			}
			var e api.EnrichmentHealth
			if err := json.Unmarshal(raw["enrichment"], &e); err != nil {
				t.Fatalf("enrichment: %v", err)
			}
			if e.Stale != tt.wantStale {
				t.Errorf("stale = %v, want %v", e.Stale, tt.wantStale)
			}
			if e.OldestPendingSeconds < tt.wantAge || e.OldestPendingSeconds > tt.wantAge+2 {
				t.Errorf("oldestPendingSeconds = %d, want %d", e.OldestPendingSeconds, tt.wantAge)
			}
			if len(raw) != 2 {
				t.Errorf("body keys = %d, want only status and enrichment", len(raw))
			}
		})
	}
}

func TestHealthzStaysLiveWhenProbeFails(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		url = "postgres://openmind:openmind@localhost:5433/openmind_test"
	}
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	pool.Close()
	srv := healthzServer(store.New(pool), 6*time.Hour)
	t.Cleanup(srv.Close)

	code, raw := getHealthz(t, srv)
	if code != http.StatusOK {
		t.Fatalf("http status = %d, want 200", code)
	}
	if string(raw["status"]) != `"ok"` {
		t.Errorf("status = %s, want \"ok\"", raw["status"])
	}
	if _, ok := raw["enrichment"]; ok {
		t.Errorf("enrichment = %s, want omitted when the probe fails", raw["enrichment"])
	}
}
