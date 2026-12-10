package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/rohithgilla12/openmind/api/internal/ai"
	"github.com/rohithgilla12/openmind/api/internal/api"
	"github.com/rohithgilla12/openmind/api/internal/assets"
	"github.com/rohithgilla12/openmind/api/internal/feeds"
	"github.com/rohithgilla12/openmind/api/internal/store"
	"github.com/rohithgilla12/openmind/api/internal/store/db"
)

// seededAccount is one user with a row in every table that holds user data,
// reachable through apiKey.
type seededAccount struct {
	id       uuid.UUID
	apiKey   string
	assetIDs []uuid.UUID
}

func newAccountSrv(t *testing.T, s *store.Store, rc *river.Client[pgx.Tx], cfg api.AuthConfig) (*httptest.Server, *assets.FSStore) {
	t.Helper()
	as, err := assets.NewFSStore(t.TempDir())
	if err != nil {
		t.Fatalf("asset store: %v", err)
	}
	feedSvc := feeds.NewService(s)
	feedSvc.River = rc
	srv := httptest.NewServer(api.NewServer(s, rc, ai.NewNoop(), cfg, as, 10<<20, feedSvc, api.KindleConfig{}, nil, nil, 0))
	t.Cleanup(srv.Close)
	return srv, as
}

func seedAccount(t *testing.T, s *store.Store, as *assets.FSStore, uid uuid.UUID) seededAccount {
	t.Helper()
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := s.Pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("seeding %q: %v", sql, err)
		}
	}
	item := func(url string) uuid.UUID {
		t.Helper()
		it, err := s.Queries.CreateItem(ctx, db.CreateItemParams{UserID: uid, Url: url})
		if err != nil {
			t.Fatalf("create item: %v", err)
		}
		return it.ID
	}

	feed, err := s.Queries.CreateFeed(ctx, db.CreateFeedParams{UserID: uid, Url: "https://feed.example.com/" + uid.String()})
	if err != nil {
		t.Fatalf("create feed: %v", err)
	}
	source := item("https://a.example.com/" + uid.String())
	quote := item("")
	feedItem := item("https://b.example.com/" + uid.String())
	exec(`UPDATE items SET feed_id = $1 WHERE id = $2`, feed.ID, feedItem)
	exec(`INSERT INTO item_embeddings (item_id, user_id, embedding) VALUES ($1, $2, array_fill(0.1, ARRAY[768])::vector)`, source, uid)

	a, b := source, quote
	if bytes.Compare(a[:], b[:]) > 0 {
		a, b = b, a
	}
	exec(`INSERT INTO links (user_id, a_item, b_item) VALUES ($1, $2, $3)`, uid, a, b)
	exec(`INSERT INTO highlights (user_id, source_item_id, quote_item_id, exact) VALUES ($1, $2, $3, 'quote')`, uid, source, quote)
	exec(`INSERT INTO item_places (user_id, item_id, name) VALUES ($1, $2, 'Somewhere')`, uid, source)
	exec(`INSERT INTO lenses (user_id, name) VALUES ($1, 'Lens')`, uid)
	exec(`INSERT INTO user_settings (user_id, key, value) VALUES ($1, 'kindle_email', 'me@kindle.com')`, uid)
	exec(`INSERT INTO jev_decisions (user_id, item_id, surface, model, questions_v, answers, action) VALUES ($1, $2, 'capture', 'm', 'v1', '{}', 'shadow')`, uid, source)
	exec(`INSERT INTO device_links (code_hash, user_id, expires_at) VALUES ($1, $2, now() + interval '1 hour')`, uid[:], uid)

	var assetIDs []uuid.UUID
	for _, itemID := range []pgtype.UUID{{Bytes: source, Valid: true}, {}} {
		asset, err := s.Queries.CreateAsset(ctx, db.CreateAssetParams{UserID: uid, ItemID: itemID, ContentType: "image/png", ByteSize: 3})
		if err != nil {
			t.Fatalf("create asset: %v", err)
		}
		if _, err := as.Put(asset.ID, bytes.NewReader([]byte("png")), 1<<10); err != nil {
			t.Fatalf("put asset file: %v", err)
		}
		assetIDs = append(assetIDs, asset.ID)
	}

	key := mintAPIKey(t, s, uid, "phone")
	exec(`INSERT INTO push_devices (user_id, api_key_id, token, platform) SELECT user_id, id, $2, 'ios' FROM api_keys WHERE user_id = $1`, uid, "ExponentPushToken["+uid.String()+"]")
	exec(`INSERT INTO notifications (user_id, category, dedupe_key, title, body) VALUES ($1, 'digest', $2, 't', 'b')`, uid, uuid.NewString())
	exec(`INSERT INTO notification_deliveries (user_id, notification_id, channel, ok) SELECT user_id, id, 'push', true FROM notifications WHERE user_id = $1`, uid)

	return seededAccount{id: uid, apiKey: key, assetIDs: assetIDs}
}

func newClerkUser(t *testing.T, s *store.Store) uuid.UUID {
	t.Helper()
	u, err := s.Queries.CreateUserFromClerk(context.Background(), db.CreateUserFromClerkParams{
		ClerkUserID: pgtype.Text{String: "user_" + uuid.NewString(), Valid: true},
		Email:       "someone@example.com",
	})
	if err != nil {
		t.Fatalf("create clerk user: %v", err)
	}
	return u.ID
}

// userRowCounts counts uid's rows in every public table with a user_id column,
// discovered from the catalogue so a table added later is covered without
// editing this test.
func userRowCounts(t *testing.T, s *store.Store, uid uuid.UUID) map[string]int64 {
	t.Helper()
	ctx := context.Background()
	rows, err := s.Pool.Query(ctx, `
		SELECT table_name FROM information_schema.columns
		WHERE table_schema = 'public' AND column_name = 'user_id'`)
	if err != nil {
		t.Fatalf("listing tables: %v", err)
	}
	tables, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatalf("collecting tables: %v", err)
	}
	counts := map[string]int64{}
	for _, table := range tables {
		var n int64
		if err := s.Pool.QueryRow(ctx, `SELECT count(*) FROM `+pgx.Identifier{table}.Sanitize()+` WHERE user_id = $1`, uid).Scan(&n); err != nil {
			t.Fatalf("counting %s: %v", table, err)
		}
		counts[table] = n
	}
	var n int64
	if err := s.Pool.QueryRow(ctx, `SELECT count(*) FROM users WHERE id = $1`, uid).Scan(&n); err != nil {
		t.Fatalf("counting users: %v", err)
	}
	counts["users"] = n
	return counts
}

func deleteAccount(t *testing.T, url, bearer string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodDelete, url+"/account", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("delete account: %v", err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	return resp
}

func TestDeleteAccountRemovesOnlyCallersData(t *testing.T) {
	s, rc, _ := testDeps(t)
	srv, as := newAccountSrv(t, s, rc, api.AuthConfig{Mode: api.AuthModeClerk})
	victim := seedAccount(t, s, as, newClerkUser(t, s))
	bystander := seedAccount(t, s, as, newClerkUser(t, s))

	for table, n := range userRowCounts(t, s, victim.id) {
		if n == 0 {
			t.Fatalf("seed left %s empty for the victim; the test would not prove it gets deleted", table)
		}
	}
	bystanderBefore := userRowCounts(t, s, bystander.id)

	if resp := deleteAccount(t, srv.URL, victim.apiKey); resp.StatusCode != http.StatusNoContent {
		t.Fatalf("delete status = %d, want 204", resp.StatusCode)
	}

	for table, n := range userRowCounts(t, s, victim.id) {
		if n != 0 {
			t.Errorf("victim still has %d rows in %s", n, table)
		}
	}
	for _, id := range victim.assetIDs {
		if as.Exists(id) {
			t.Errorf("victim asset file %s still on disk", id)
		}
	}
	if got := userRowCounts(t, s, bystander.id); !maps.Equal(got, bystanderBefore) {
		t.Errorf("bystander rows changed: before %v, after %v", bystanderBefore, got)
	}
	for _, id := range bystander.assetIDs {
		if !as.Exists(id) {
			t.Errorf("bystander asset file %s was removed", id)
		}
	}
	if resp := getWithBearer(t, srv.URL+"/items", bystander.apiKey); resp.StatusCode != http.StatusOK {
		t.Errorf("bystander key status = %d, want 200", resp.StatusCode)
	}
}

func TestDeleteAccountRevokesAPIKeyAndRepeatIs401(t *testing.T) {
	s, rc, _ := testDeps(t)
	srv, as := newAccountSrv(t, s, rc, api.AuthConfig{Mode: api.AuthModeClerk})
	victim := seedAccount(t, s, as, newClerkUser(t, s))

	if resp := deleteAccount(t, srv.URL, victim.apiKey); resp.StatusCode != http.StatusNoContent {
		t.Fatalf("first delete status = %d, want 204", resp.StatusCode)
	}
	if resp := getWithBearer(t, srv.URL+"/items", victim.apiKey); resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("deleted account's key on /items = %d, want 401", resp.StatusCode)
	}
	if resp := deleteAccount(t, srv.URL, victim.apiKey); resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("second delete status = %d, want 401", resp.StatusCode)
	}
}

func TestDeleteAccountRefusedInTokenMode(t *testing.T) {
	s, rc, _ := testDeps(t)
	srv, as := newAccountSrv(t, s, rc, api.AuthConfig{Mode: api.AuthModeToken})
	owner := seedAccount(t, s, as, api.DevUserID)
	before := userRowCounts(t, s, owner.id)

	resp := deleteAccount(t, srv.URL, "")
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("status = %d, want 409", resp.StatusCode)
	}
	var body struct {
		Error string `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Error == "" {
		t.Error("409 body has no error message")
	}
	if got := userRowCounts(t, s, owner.id); !maps.Equal(got, before) {
		t.Errorf("token-mode refusal changed rows: before %v, after %v", before, got)
	}
	for _, id := range owner.assetIDs {
		if !as.Exists(id) {
			t.Errorf("asset file %s removed by a refused delete", id)
		}
	}
}

// TestDeleteAccountCoversEveryNonCascadingFK fails when a migration adds a
// table whose user_id references users without ON DELETE CASCADE: such rows
// would make DeleteUser fail for any account that has them, so the table needs
// its own statement in queries/account.sql and in deleteAccountRows.
func TestDeleteAccountCoversEveryNonCascadingFK(t *testing.T) {
	s, _, _ := testDeps(t)
	rows, err := s.Pool.Query(context.Background(), `
		SELECT DISTINCT conrelid::regclass::text FROM pg_constraint
		WHERE contype = 'f' AND confrelid = 'users'::regclass AND confdeltype <> 'c'
		ORDER BY 1`)
	if err != nil {
		t.Fatalf("listing foreign keys: %v", err)
	}
	got, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatalf("collecting foreign keys: %v", err)
	}
	want := []string{"assets", "feeds", "highlights", "item_embeddings", "item_places", "items", "jev_decisions", "lenses", "links", "user_settings"}
	if !slices.Equal(got, want) {
		t.Errorf("non-cascading FKs to users = %v, want %v", got, want)
	}
}

func TestDeleteAccountEnqueuesClerkDeletion(t *testing.T) {
	cases := []struct {
		name      string
		secret    string
		withClerk bool
		wantJob   bool
	}{
		{"clerk identity and secret", "sk_test", true, true},
		{"no secret configured", "", true, false},
		{"account without a clerk identity", "sk_test", false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, rc, _ := testDeps(t)
			srv, as := newAccountSrv(t, s, rc, api.AuthConfig{Mode: api.AuthModeClerk, ClerkSecretKey: tc.secret})
			ctx := context.Background()
			uid := uuid.New()
			clerkID := "user_" + uuid.NewString()
			if tc.withClerk {
				u, err := s.Queries.CreateUserFromClerk(ctx, db.CreateUserFromClerkParams{ClerkUserID: pgtype.Text{String: clerkID, Valid: true}})
				if err != nil {
					t.Fatalf("create clerk user: %v", err)
				}
				uid = u.ID
			} else if err := s.Queries.EnsureUser(ctx, uid); err != nil {
				t.Fatalf("ensure user: %v", err)
			}
			acct := seedAccount(t, s, as, uid)

			if resp := deleteAccount(t, srv.URL, acct.apiKey); resp.StatusCode != http.StatusNoContent {
				t.Fatalf("delete status = %d, want 204", resp.StatusCode)
			}

			rows, err := s.Pool.Query(ctx, `SELECT args->>'clerk_user_id' FROM river_job WHERE kind = 'delete_clerk_user'`)
			if err != nil {
				t.Fatalf("listing jobs: %v", err)
			}
			got, err := pgx.CollectRows(rows, pgx.RowTo[string])
			if err != nil {
				t.Fatalf("collecting jobs: %v", err)
			}
			var want []string
			if tc.wantJob {
				want = []string{clerkID}
			}
			if !slices.Equal(got, want) {
				t.Errorf("delete_clerk_user jobs = %v, want %v", got, want)
			}
		})
	}
}

func TestDeleteAccountEnqueuesRevenueCatDeletion(t *testing.T) {
	for _, billingOn := range []bool{true, false} {
		t.Run(fmt.Sprintf("billing on=%v", billingOn), func(t *testing.T) {
			s, rc, _ := testDeps(t)
			cfg := api.AuthConfig{Mode: api.AuthModeClerk}
			if billingOn {
				cfg.Billing = api.BillingConfig{WebhookAuth: "Bearer x", RC: apiFakeRC{}}
			}
			srv, as := newAccountSrv(t, s, rc, cfg)
			ctx := context.Background()
			uid := uuid.New()
			if err := s.Queries.EnsureUser(ctx, uid); err != nil {
				t.Fatalf("ensure user: %v", err)
			}
			acct := seedAccount(t, s, as, uid)
			if resp := deleteAccount(t, srv.URL, acct.apiKey); resp.StatusCode != http.StatusNoContent {
				t.Fatalf("delete status = %d, want 204", resp.StatusCode)
			}
			var got []string
			rows, err := s.Pool.Query(ctx, `SELECT args->>'app_user_id' FROM river_job WHERE kind = 'delete_revenuecat_subscriber'`)
			if err != nil {
				t.Fatalf("listing jobs: %v", err)
			}
			if got, err = pgx.CollectRows(rows, pgx.RowTo[string]); err != nil {
				t.Fatalf("collecting jobs: %v", err)
			}
			var want []string
			if billingOn {
				want = []string{uid.String()}
			}
			if !slices.Equal(got, want) {
				t.Errorf("revenuecat deletion jobs = %v, want %v", got, want)
			}
		})
	}
}
