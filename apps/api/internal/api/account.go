package api

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/rohithgilla12/openmind/api/internal/jobs"
)

// GetAccount returns read-only facts about the calling account — its identity
// and how much it holds — for the web app's sidebar.
//
// Deliberately separate from GET /settings: that endpoint is mutable
// preferences with a PATCH counterpart, whereas nothing here is settable.
//
// Email is omitted rather than faked when the account has none. Token mode has
// no identity provider, so the single auto-provisioned user's email is empty;
// clients must render a neutral label in that case. Returning a placeholder
// here would put a fabricated identity in every self-hoster's UI, which is the
// bug this endpoint exists to remove.
func (s *Server) GetAccount(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	row, err := s.store.Queries.GetAccount(ctx, userID(ctx))
	if err != nil {
		slog.Error("fetching account", "err", err)
		writeError(w, http.StatusInternalServerError, "could not fetch account")
		return
	}
	plan, err := s.accountPlan(ctx, userID(ctx))
	if err != nil {
		slog.Error("fetching account plan", "err", err)
		writeError(w, http.StatusInternalServerError, "could not fetch account")
		return
	}
	out := Account{
		Id:         userID(ctx),
		ItemCount:  row.ItemCount,
		AssetBytes: row.AssetBytes,
		Plan:       plan,
	}
	if row.Email != "" {
		email := row.Email
		out.Email = &email
	}
	writeJSON(w, http.StatusOK, out)
}

// singleUserDeleteMessage is returned verbatim to clients, which show it as-is.
const singleUserDeleteMessage = "This is a single-user instance; account deletion isn't available. Remove data on the server instead."

// DeleteAccount permanently deletes the caller's account and everything it
// owns. Token mode refuses: its one auto-provisioned user is the whole
// instance, and deleting it would leave nothing to sign in as.
//
// The rows go in one transaction, so a failure leaves the account intact.
// Asset files are unlinked only after commit and only best-effort: an orphaned
// file is unreachable by anyone, while failing the request over a committed
// deletion would tell the user their account still exists.
func (s *Server) DeleteAccount(w http.ResponseWriter, r *http.Request) {
	if s.auth.Mode != AuthModeClerk {
		writeError(w, http.StatusConflict, singleUserDeleteMessage)
		return
	}
	ctx := r.Context()
	uid := userID(ctx)
	assetIDs, err := s.deleteAccountRows(ctx, uid)
	if err != nil {
		slog.Error("deleting account", "user_id", uid, "err", err)
		writeError(w, http.StatusInternalServerError, "could not delete account")
		return
	}
	for _, id := range assetIDs {
		if err := s.assetStore.Delete(id); err != nil {
			slog.Warn("deleting account: removing asset file", "user_id", uid, "asset_id", id, "err", err)
		}
	}
	slog.Info("account deleted", "user_id", uid, "assets", len(assetIDs))
	w.WriteHeader(http.StatusNoContent)
}

// deleteAccountRows removes every row uid owns, and the users row itself, in
// one transaction, returning the IDs of the asset files left to unlink. A user
// row that is already gone (a concurrent delete won) is success.
func (s *Server) deleteAccountRows(ctx context.Context, uid uuid.UUID) ([]uuid.UUID, error) {
	tx, err := s.store.Pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("beginning tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.store.Queries.WithTx(tx)

	clerkID, err := q.LockUserForDeletion(ctx, uid)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("locking user: %w", err)
	}
	assetIDs, err := q.ListAssetIDsForUser(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("listing assets: %w", err)
	}
	// Every table whose user_id does not cascade; the rest go with DeleteUser.
	steps := []struct {
		table string
		run   func(context.Context, uuid.UUID) error
	}{
		{"jev_decisions", q.DeleteJevDecisionsForUser},
		{"highlights", q.DeleteHighlightsForUser},
		{"links", q.DeleteLinksForUser},
		{"item_places", q.DeleteItemPlacesForUser},
		{"item_embeddings", q.DeleteItemEmbeddingsForUser},
		{"assets", q.DeleteAssetsForUser},
		{"items", q.DeleteItemsForUser},
		{"feeds", q.DeleteFeedsForUser},
		{"lenses", q.DeleteLensesForUser},
		{"user_settings", q.DeleteUserSettingsForUser},
	}
	for _, step := range steps {
		if err := step.run(ctx, uid); err != nil {
			return nil, fmt.Errorf("deleting %s: %w", step.table, err)
		}
	}
	if _, err := q.DeleteUser(ctx, uid); err != nil {
		return nil, fmt.Errorf("deleting user: %w", err)
	}
	// Enqueued inside the transaction so the identity is removed if and only
	// if the data delete commits.
	if clerkID.Valid && s.auth.ClerkSecretKey != "" {
		if _, err := s.riverClient.InsertTx(ctx, tx, jobs.DeleteClerkUserArgs{ClerkUserID: clerkID.String}, nil); err != nil {
			return nil, fmt.Errorf("enqueueing clerk identity deletion: %w", err)
		}
	}
	// Removes our record at RevenueCat. It can't cancel a store subscription;
	// the clients tell the user to cancel it in their store settings.
	if s.auth.Billing.Enabled() {
		if _, err := s.riverClient.InsertTx(ctx, tx, jobs.DeleteRevenueCatSubscriberArgs{AppUserID: uid.String()}, nil); err != nil {
			return nil, fmt.Errorf("enqueueing revenuecat customer deletion: %w", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("committing: %w", err)
	}
	return assetIDs, nil
}
