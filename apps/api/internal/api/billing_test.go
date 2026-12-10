package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/rohithgilla12/openmind/api/internal/api"
	"github.com/rohithgilla12/openmind/api/internal/billing"
	"github.com/rohithgilla12/openmind/api/internal/jobs"
	"github.com/rohithgilla12/openmind/api/internal/store"
	"github.com/rohithgilla12/openmind/api/internal/store/db"
)

const webhookAuth = "Bearer whsec_test"

type apiFakeRC struct{ sub billing.Subscriber }

func (f apiFakeRC) GetSubscriber(context.Context, string) (billing.Subscriber, error) {
	return f.sub, nil
}
func (apiFakeRC) DeleteSubscriber(context.Context, string) error { return nil }

func billingSrv(t *testing.T, s *store.Store, rc *river.Client[pgx.Tx], on bool) *httptest.Server {
	t.Helper()
	cfg := api.AuthConfig{Mode: api.AuthModeToken}
	if on {
		cfg.Billing = api.BillingConfig{WebhookAuth: webhookAuth, RC: apiFakeRC{}}
	}
	srv := httptest.NewServer(newSrvWithAuthConfig(t, s, rc, cfg))
	t.Cleanup(srv.Close)
	return srv
}

func countJobs(t *testing.T, s *store.Store, kind string) int {
	t.Helper()
	var n int
	if err := s.Pool.QueryRow(context.Background(), `SELECT count(*) FROM river_job WHERE kind = $1`, kind).Scan(&n); err != nil {
		t.Fatalf("counting jobs: %v", err)
	}
	return n
}

func postWebhook(t *testing.T, url, auth, body string) int {
	t.Helper()
	req, _ := http.NewRequest(http.MethodPost, url+"/billing/webhook", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	resp.Body.Close()
	return resp.StatusCode
}

func TestRevenueCatWebhook(t *testing.T) {
	a, b := "5f0c6a3e-1d2b-4c5d-8e9f-0a1b2c3d4e5f", "6a1d7b4f-2e3c-4d6e-9f0a-1b2c3d4e5f60"
	tests := []struct {
		name     string
		on       bool
		auth     string
		body     string
		wantCode int
		wantJobs int
	}{
		{"billing off", false, webhookAuth, `{"event":{"type":"INITIAL_PURCHASE","app_user_id":"` + a + `"}}`, http.StatusNotFound, 0},
		{"wrong authorization", true, "Bearer nope", `{"event":{"type":"INITIAL_PURCHASE","app_user_id":"` + a + `"}}`, http.StatusUnauthorized, 0},
		{"missing authorization", true, "", `{"event":{"type":"INITIAL_PURCHASE","app_user_id":"` + a + `"}}`, http.StatusUnauthorized, 0},
		{"purchase", true, webhookAuth, `{"event":{"type":"INITIAL_PURCHASE","app_user_id":"` + a + `"}}`, http.StatusOK, 1},
		{"transfer syncs both sides", true, webhookAuth, `{"event":{"type":"TRANSFER","transferred_from":["` + a + `"],"transferred_to":["` + b + `"]}}`, http.StatusOK, 2},
		{"anonymous ids are skipped", true, webhookAuth, `{"event":{"type":"TRANSFER","transferred_from":["$RCAnonymousID:abc"],"transferred_to":["` + b + `"]}}`, http.StatusOK, 1},
		{"garbage body", true, webhookAuth, `not json`, http.StatusOK, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, rc, _ := testDeps(t)
			srv := billingSrv(t, s, rc, tt.on)
			if got := postWebhook(t, srv.URL, tt.auth, tt.body); got != tt.wantCode {
				t.Errorf("status = %d, want %d", got, tt.wantCode)
			}
			if n := countJobs(t, s, jobs.SyncEntitlementArgs{}.Kind()); n != tt.wantJobs {
				t.Errorf("sync jobs = %d, want %d", n, tt.wantJobs)
			}
		})
	}
}

func fetchAccount(t *testing.T, url string) api.Account {
	t.Helper()
	resp, err := http.Get(url + "/account")
	if err != nil {
		t.Fatalf("get account: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	var acct api.Account
	if err := json.NewDecoder(resp.Body).Decode(&acct); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return acct
}

func TestAccountPlanBillingOff(t *testing.T) {
	s, rc, _ := testDeps(t)
	srv := billingSrv(t, s, rc, false)
	acct := fetchAccount(t, srv.URL)
	if acct.Id != api.DevUserID {
		t.Errorf("id = %s, want the dev user", acct.Id)
	}
	if acct.Plan.Tier != api.Unlimited || acct.Plan.AiAllowance != nil {
		t.Errorf("plan = %+v, want unlimited with no allowance", acct.Plan)
	}
}

func TestAccountPlanFreeAtAllowance(t *testing.T) {
	s, rc, _ := testDeps(t)
	ctx := context.Background()
	if _, err := s.Pool.Exec(ctx, `UPDATE users SET plan = 'free', plan_expires_at = NULL WHERE id = $1`, api.DevUserID); err != nil {
		t.Fatalf("reset plan: %v", err)
	}
	if _, err := s.Pool.Exec(ctx,
		`INSERT INTO items (user_id, url, status) SELECT $1, 'https://example.com/e/' || g, 'enriched' FROM generate_series(1, 200) g`, api.DevUserID); err != nil {
		t.Fatalf("seed enriched: %v", err)
	}
	if _, err := s.Pool.Exec(ctx,
		`INSERT INTO items (user_id, url, status) SELECT $1, 'https://example.com/h/' || g, 'held' FROM generate_series(1, 3) g`, api.DevUserID); err != nil {
		t.Fatalf("seed held: %v", err)
	}
	srv := billingSrv(t, s, rc, true)
	plan := fetchAccount(t, srv.URL).Plan
	if plan.Tier != api.Free || plan.AiAllowance == nil || *plan.AiAllowance != 200 || plan.AiUsed != 200 || plan.Held != 3 {
		t.Errorf("plan = %+v, want free 200/200 with 3 held", plan)
	}
}

func TestKeepingHeldFeedItemEnqueuesEnrichment(t *testing.T) {
	s, rc, _ := testDeps(t)
	ctx := context.Background()
	feed, err := s.Queries.CreateFeed(ctx, db.CreateFeedParams{UserID: api.DevUserID, Url: "https://example.com/feed.xml"})
	if err != nil {
		t.Fatalf("create feed: %v", err)
	}
	item, err := s.Queries.CreateFeedItem(ctx, db.CreateFeedItemParams{UserID: api.DevUserID, Url: "https://example.com/post", FeedID: pgtype.UUID{Bytes: feed.ID, Valid: true}})
	if err != nil {
		t.Fatalf("create feed item: %v", err)
	}
	if _, err := s.Pool.Exec(ctx, `UPDATE items SET status = 'held' WHERE id = $1`, item.ID); err != nil {
		t.Fatalf("hold: %v", err)
	}
	srv := billingSrv(t, s, rc, true)
	resp := postJSON(t, srv.URL+"/items", `{"url":"https://example.com/post"}`)
	resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("save status = %d, want 201", resp.StatusCode)
	}
	if n := countJobs(t, s, jobs.EnrichArgs{}.Kind()); n != 1 {
		t.Errorf("enrich jobs after keeping a held feed item = %d, want 1", n)
	}
}
