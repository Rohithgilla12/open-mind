package api

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/rohithgilla12/openmind/api/internal/billing"
	"github.com/rohithgilla12/openmind/api/internal/jobs"
)

// BillingConfig switches Openmind Pro on. It lives on AuthConfig because the
// webhook secret is a credential checked before user auth. The zero value is
// billing off: every account is unlimited and the billing endpoints say so.
type BillingConfig struct {
	// WebhookAuth is the exact Authorization value set in the RevenueCat
	// dashboard (REVENUECAT_WEBHOOK_AUTH).
	WebhookAuth string
	// RC reads and deletes RevenueCat customers (REVENUECAT_SECRET_KEY).
	RC billing.RevenueCat
}

// Enabled reports whether billing is configured. cmd/openmind additionally
// refuses to configure it outside clerk mode.
func (c BillingConfig) Enabled() bool { return c.RC != nil && c.WebhookAuth != "" }

// webhookMaxBytes caps a RevenueCat webhook body; real events are a few KiB.
const webhookMaxBytes = 256 << 10

// accountPlan builds the caller's plan for /account and /billing/sync.
func (s *Server) accountPlan(ctx context.Context, uid uuid.UUID) (AccountPlan, error) {
	q := s.store.Queries
	used, err := q.CountAllowanceItems(ctx, uid)
	if err != nil {
		return AccountPlan{}, fmt.Errorf("counting allowance: %w", err)
	}
	if !s.auth.Billing.Enabled() {
		return AccountPlan{Tier: Unlimited, AiUsed: int(used)}, nil
	}
	held, err := q.CountHeldItems(ctx, uid)
	if err != nil {
		return AccountPlan{}, fmt.Errorf("counting held items: %w", err)
	}
	row, err := q.GetUserPlan(ctx, uid)
	if err != nil {
		return AccountPlan{}, fmt.Errorf("loading plan: %w", err)
	}
	out := AccountPlan{AiUsed: int(used), Held: int(held)}
	switch {
	case row.Plan == billing.PlanComp:
		out.Tier = Comp
	case billing.Entitled(row.Plan, row.PlanExpiresAt, time.Now()):
		out.Tier = Pro
		if row.PlanExpiresAt.Valid {
			t := row.PlanExpiresAt.Time
			out.ExpiresAt = &t
		}
		if row.PlanStore != "" {
			st := row.PlanStore
			out.Store = &st
		}
	default:
		out.Tier = Free
		allowance := billing.FreeAllowance
		out.AiAllowance = &allowance
	}
	return out, nil
}

// SyncBilling refreshes the caller's plan from RevenueCat and starts a
// release if they are now entitled. A failed release enqueue is only logged:
// the hourly sweep picks it up, and the plan itself is already saved.
func (s *Server) SyncBilling(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	uid := userID(ctx)
	if s.auth.Billing.Enabled() {
		entitled, err := billing.Sync(ctx, s.store, s.auth.Billing.RC, uid, time.Now())
		if err != nil {
			slog.Warn("billing sync", "user_id", uid, "err", err)
			writeError(w, http.StatusBadGateway, "could not reach the billing provider")
			return
		}
		if entitled {
			if err := jobs.EnqueueReleaseIfHeld(ctx, s.store, s.riverClient, uid); err != nil {
				slog.Error("billing sync: enqueueing release", "user_id", uid, "err", err)
			}
		}
	}
	plan, err := s.accountPlan(ctx, uid)
	if err != nil {
		slog.Error("billing sync: building plan", "user_id", uid, "err", err)
		writeError(w, http.StatusInternalServerError, "could not load plan")
		return
	}
	writeJSON(w, http.StatusOK, plan)
}

// revenueCatEvent is the part of a webhook body used to find who to re-sync.
// Everything else is ignored: the plan is always re-read from RevenueCat.
type revenueCatEvent struct {
	Event struct {
		AppUserID       string   `json:"app_user_id"`
		TransferredFrom []string `json:"transferred_from"`
		TransferredTo   []string `json:"transferred_to"`
	} `json:"event"`
}

// RevenueCatWebhook queues a sync_entitlement job for every server user the
// event names. RevenueCat sends TRANSFER only to the destination user, with
// both sides listed, so both are synced and the old account loses Pro. IDs
// that aren't server UUIDs (RevenueCat anonymous IDs) are skipped. Any
// authenticated delivery gets 200, even one it can't use, so RevenueCat
// doesn't retry it forever; only a failed enqueue returns 500, to be retried.
func (s *Server) RevenueCatWebhook(w http.ResponseWriter, r *http.Request) {
	cfg := s.auth.Billing
	if !cfg.Enabled() {
		writeError(w, http.StatusNotFound, "billing is not enabled")
		return
	}
	if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte(cfg.WebhookAuth)) != 1 {
		unauthorized(w)
		return
	}
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, webhookMaxBytes))
	var body revenueCatEvent
	if err != nil || json.Unmarshal(raw, &body) != nil {
		slog.Warn("revenuecat webhook: unreadable body", "err", err)
		writeJSON(w, http.StatusOK, map[string]string{})
		return
	}
	seen := map[uuid.UUID]bool{}
	candidates := append([]string{body.Event.AppUserID}, body.Event.TransferredFrom...)
	candidates = append(candidates, body.Event.TransferredTo...)
	for _, c := range candidates {
		id, err := uuid.Parse(c)
		if err != nil || seen[id] {
			continue
		}
		seen[id] = true
		if _, err := s.riverClient.Insert(r.Context(), jobs.SyncEntitlementArgs{UserID: id}, nil); err != nil {
			slog.Error("revenuecat webhook: enqueueing sync", "user_id", id, "err", err)
			writeError(w, http.StatusInternalServerError, "could not queue sync")
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]string{})
}
