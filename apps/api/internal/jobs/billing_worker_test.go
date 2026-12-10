package jobs_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/rohithgilla12/openmind/api/internal/ai"
	"github.com/rohithgilla12/openmind/api/internal/enrich"
	"github.com/rohithgilla12/openmind/api/internal/jobs"
	"github.com/rohithgilla12/openmind/api/internal/reelmedia"
	"github.com/rohithgilla12/openmind/api/internal/store/db"
)

type refuseAll struct{}

func (refuseAll) AllowAI(context.Context, uuid.UUID, uuid.UUID) (bool, error) { return false, nil }

// offline fails every request at once, so social-video tests never reach the network.
type offline struct{}

func (offline) RoundTrip(*http.Request) (*http.Response, error) { return nil, errors.New("offline") }

func TestEnrichHeldSkipsExtractPlaces(t *testing.T) {
	s := newEnrichLifecycleTestStore(t)
	ctx := context.Background()
	if _, err := s.Pool.Exec(ctx, `TRUNCATE river_job`); err != nil {
		t.Fatalf("truncate river_job: %v", err)
	}
	rc, err := jobs.NewRiverClient(s.Pool, &enrich.Pipeline{Store: s}, nil, jobs.KindleDeps{}, jobs.NotifyDeps{}, nil, reelmedia.ModeThumbnail, nil, false, "", nil)
	if err != nil {
		t.Fatalf("river: %v", err)
	}
	item, err := s.Queries.CreateItem(ctx, db.CreateItemParams{UserID: enrichLifecycleTestUser, Url: "https://www.instagram.com/reel/abc123/"})
	if err != nil {
		t.Fatalf("create item: %v", err)
	}
	pipeline := &enrich.Pipeline{Store: s, AI: ai.NewFake(), Gate: refuseAll{}, HTTPClient: &http.Client{Transport: offline{}}}
	w := &jobs.EnrichWorker{Pipeline: pipeline, River: rc}
	if err := w.Work(ctx, &river.Job[jobs.EnrichArgs]{
		JobRow: &rivertype.JobRow{Attempt: 1, MaxAttempts: 3},
		Args:   jobs.EnrichArgs{UserID: enrichLifecycleTestUser, ItemID: item.ID},
	}); err != nil {
		t.Fatalf("work: %v", err)
	}

	got, _ := s.Queries.GetItem(ctx, db.GetItemParams{UserID: enrichLifecycleTestUser, ID: item.ID})
	if got.Status != "held" {
		t.Fatalf("status = %q, want held", got.Status)
	}
	var n int
	if err := s.Pool.QueryRow(ctx, `SELECT count(*) FROM river_job WHERE kind = $1`, jobs.ExtractPlacesArgs{}.Kind()).Scan(&n); err != nil {
		t.Fatalf("count: %v", err)
	}
	if n != 0 {
		t.Errorf("extract_places jobs for a held item = %d, want 0", n)
	}
}

func TestReleasedFailureSendsNoNotice(t *testing.T) {
	s := newEnrichLifecycleTestStore(t)
	ctx := context.Background()
	pipeline := &enrich.Pipeline{Store: s, AI: failingSummariser{ai.NewNoop()}}
	itemID := newLifecycleNote(t, s)

	err := (&jobs.EnrichWorker{Pipeline: pipeline}).Work(ctx, &river.Job[jobs.EnrichArgs]{
		JobRow: &rivertype.JobRow{Attempt: 3, MaxAttempts: 3},
		Args:   jobs.EnrichArgs{UserID: enrichLifecycleTestUser, ItemID: itemID, Released: true},
	})
	if err == nil {
		t.Fatal("Work err = nil, want the pipeline error so River records the failure")
	}
	due, err := s.Queries.ListDueNotifications(ctx, enrichLifecycleTestUser)
	if err != nil {
		t.Fatalf("list due: %v", err)
	}
	if len(due) != 0 {
		t.Errorf("notifications for a released item's failure = %d, want 0", len(due))
	}
}
