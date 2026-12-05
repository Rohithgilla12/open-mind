package jobs_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/riverqueue/river"

	"github.com/rohithgilla12/openmind/api/internal/jobs"
)

func TestDeleteClerkUserWorker(t *testing.T) {
	cases := []struct {
		name    string
		status  int
		wantErr bool
	}{
		{"deleted", http.StatusOK, false},
		{"already gone", http.StatusNotFound, false},
		{"rate limited", http.StatusTooManyRequests, true},
		{"clerk outage", http.StatusBadGateway, true},
		{"bad secret", http.StatusUnauthorized, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var gotMethod, gotPath, gotAuth string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotMethod, gotPath, gotAuth = r.Method, r.URL.Path, r.Header.Get("Authorization")
				w.WriteHeader(tc.status)
			}))
			t.Cleanup(srv.Close)

			w := &jobs.DeleteClerkUserWorker{SecretKey: "sk_test_123", BaseURL: srv.URL}
			err := w.Work(context.Background(), &river.Job[jobs.DeleteClerkUserArgs]{Args: jobs.DeleteClerkUserArgs{ClerkUserID: "user_abc"}})
			if (err != nil) != tc.wantErr {
				t.Fatalf("Work error = %v, wantErr %v", err, tc.wantErr)
			}
			if gotMethod != http.MethodDelete || gotPath != "/v1/users/user_abc" || gotAuth != "Bearer sk_test_123" {
				t.Errorf("request = %s %s auth %q, want DELETE /v1/users/user_abc with the secret as bearer", gotMethod, gotPath, gotAuth)
			}
		})
	}
}

func TestDeleteClerkUserWorkerWithoutSecretRetries(t *testing.T) {
	called := false
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true }))
	t.Cleanup(srv.Close)

	w := &jobs.DeleteClerkUserWorker{BaseURL: srv.URL}
	if err := w.Work(context.Background(), &river.Job[jobs.DeleteClerkUserArgs]{Args: jobs.DeleteClerkUserArgs{ClerkUserID: "user_abc"}}); err == nil {
		t.Fatal("Work with no secret returned nil; the identity would be silently kept")
	}
	if called {
		t.Error("Work called Clerk without a secret")
	}
}
