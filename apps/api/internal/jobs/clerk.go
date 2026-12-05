package jobs

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/riverqueue/river"
)

const clerkAPIBase = "https://api.clerk.com"

// DeleteClerkUserArgs removes a deleted account's sign-in identity from Clerk.
// The users row is already gone when this runs, so the Clerk ID is the whole
// payload.
type DeleteClerkUserArgs struct {
	ClerkUserID string `json:"clerk_user_id"`
}

// Kind identifies the job type in River.
func (DeleteClerkUserArgs) Kind() string { return "delete_clerk_user" }

// DeleteClerkUserWorker calls Clerk's Backend API to delete a user.
type DeleteClerkUserWorker struct {
	river.WorkerDefaults[DeleteClerkUserArgs]
	// SecretKey is CLERK_SECRET_KEY. Empty fails every attempt, so a worker
	// process missing the key retries until it is configured rather than
	// silently leaving the identity behind.
	SecretKey string
	// BaseURL overrides the Clerk API origin; tests point it at httptest.
	BaseURL    string
	HTTPClient *http.Client
}

// Work deletes the Clerk user. A 404 is success: the identity is already gone,
// whether from an earlier attempt that lost its response or a manual removal.
// Anything else non-2xx is returned for River to retry.
func (w *DeleteClerkUserWorker) Work(ctx context.Context, job *river.Job[DeleteClerkUserArgs]) error {
	if w.SecretKey == "" {
		return errors.New("delete_clerk_user: CLERK_SECRET_KEY is not set")
	}
	if job.Args.ClerkUserID == "" {
		return river.JobCancel(errors.New("delete_clerk_user: missing clerk_user_id"))
	}
	base := w.BaseURL
	if base == "" {
		base = clerkAPIBase
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, base+"/v1/users/"+url.PathEscape(job.Args.ClerkUserID), nil)
	if err != nil {
		return fmt.Errorf("delete_clerk_user: building request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+w.SecretKey)
	client := w.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("delete_clerk_user: calling clerk: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 == 2 || resp.StatusCode == http.StatusNotFound {
		return nil
	}
	return fmt.Errorf("delete_clerk_user: clerk returned %s", resp.Status)
}
