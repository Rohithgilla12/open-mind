package billing_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/rohithgilla12/openmind/api/internal/billing"
)

func rcServer(t *testing.T, status int, body string) *billing.RevenueCatClient {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer sk_test" {
			t.Errorf("Authorization = %q, want Bearer sk_test", got)
		}
		if r.URL.Path != "/subscribers/user-1" {
			t.Errorf("path = %q, want /subscribers/user-1", r.URL.Path)
		}
		w.WriteHeader(status)
		w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	c := billing.NewRevenueCatClient("sk_test", srv.Client())
	c.BaseURL = srv.URL
	c.Now = func() time.Time { return now }
	return c
}

func TestGetSubscriber(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantEnt    bool
		wantExpiry string // RFC 3339, or "" for none
		wantStore  string
	}{
		{
			name:       "active monthly",
			body:       `{"subscriber":{"entitlements":{"pro":{"expires_date":"2027-01-10T12:00:00Z","grace_period_expires_date":null,"product_identifier":"openmind_pro_monthly"}},"subscriptions":{"openmind_pro_monthly":{"store":"app_store"}},"non_subscriptions":{}}}`,
			wantEnt:    true,
			wantExpiry: "2027-01-10T12:00:00Z",
			wantStore:  "app_store",
		},
		{
			name:       "expired",
			body:       `{"subscriber":{"entitlements":{"pro":{"expires_date":"2026-11-10T12:00:00Z","grace_period_expires_date":null,"product_identifier":"openmind_pro_monthly"}},"subscriptions":{"openmind_pro_monthly":{"store":"play_store"}}}}`,
			wantEnt:    false,
			wantExpiry: "2026-11-10T12:00:00Z",
			wantStore:  "play_store",
		},
		{
			name:       "in billing grace period",
			body:       `{"subscriber":{"entitlements":{"pro":{"expires_date":"2026-12-09T12:00:00Z","grace_period_expires_date":"2026-12-25T12:00:00Z","product_identifier":"openmind_pro_annual"}},"subscriptions":{"openmind_pro_annual":{"store":"rc_billing"}}}}`,
			wantEnt:    true,
			wantExpiry: "2026-12-25T12:00:00Z",
			wantStore:  "rc_billing",
		},
		{
			name:      "lifetime",
			body:      `{"subscriber":{"entitlements":{"pro":{"expires_date":null,"product_identifier":"openmind_lifetime"}},"subscriptions":{},"non_subscriptions":{"openmind_lifetime":[{"store":"app_store"}]}}}`,
			wantEnt:   true,
			wantStore: "app_store",
		},
		{
			name:    "no pro entitlement",
			body:    `{"subscriber":{"entitlements":{},"subscriptions":{}}}`,
			wantEnt: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := rcServer(t, http.StatusOK, tt.body)
			got, err := c.GetSubscriber(context.Background(), "user-1")
			if err != nil {
				t.Fatalf("GetSubscriber: %v", err)
			}
			if got.Entitled != tt.wantEnt {
				t.Errorf("Entitled = %v, want %v", got.Entitled, tt.wantEnt)
			}
			if got.Store != tt.wantStore {
				t.Errorf("Store = %q, want %q", got.Store, tt.wantStore)
			}
			switch {
			case tt.wantExpiry == "" && got.ExpiresAt != nil:
				t.Errorf("ExpiresAt = %v, want nil", got.ExpiresAt)
			case tt.wantExpiry != "":
				want, _ := time.Parse(time.RFC3339, tt.wantExpiry)
				if got.ExpiresAt == nil || !got.ExpiresAt.Equal(want) {
					t.Errorf("ExpiresAt = %v, want %v", got.ExpiresAt, want)
				}
			}
		})
	}
}

func TestGetSubscriberServerError(t *testing.T) {
	c := rcServer(t, http.StatusInternalServerError, `{"message":"down"}`)
	if _, err := c.GetSubscriber(context.Background(), "user-1"); err == nil {
		t.Fatal("GetSubscriber on a 500 = nil error, want an error so River retries")
	}
}
