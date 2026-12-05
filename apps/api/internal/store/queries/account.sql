-- Account deletion. The handler runs every statement below in one transaction,
-- in file order. Only the tables whose user_id has no ON DELETE CASCADE need a
-- statement; api_keys, device_links, push_devices, notifications, and
-- notification_deliveries go with the users row.

-- FOR UPDATE conflicts with the FOR KEY SHARE lock every insert referencing
-- users takes, so a save racing the deletion waits and then fails its FK check
-- instead of slipping a row in after the item delete and failing DeleteUser.
-- name: LockUserForDeletion :one
SELECT clerk_user_id FROM users WHERE id = $1 FOR UPDATE;

-- name: ListAssetIDsForUser :many
SELECT id FROM assets WHERE user_id = $1;

-- jev_decisions.item_id is ON DELETE SET NULL, so these rows would outlive
-- their items and then block DeleteUser.
-- name: DeleteJevDecisionsForUser :exec
DELETE FROM jev_decisions WHERE user_id = $1;

-- name: DeleteHighlightsForUser :exec
DELETE FROM highlights WHERE user_id = $1;

-- name: DeleteLinksForUser :exec
DELETE FROM links WHERE user_id = $1;

-- name: DeleteItemPlacesForUser :exec
DELETE FROM item_places WHERE user_id = $1;

-- name: DeleteItemEmbeddingsForUser :exec
DELETE FROM item_embeddings WHERE user_id = $1;

-- Includes standalone uploads whose item_id is NULL, which no item cascade
-- would reach.
-- name: DeleteAssetsForUser :exec
DELETE FROM assets WHERE user_id = $1;

-- name: DeleteItemsForUser :exec
DELETE FROM items WHERE user_id = $1;

-- name: DeleteFeedsForUser :exec
DELETE FROM feeds WHERE user_id = $1;

-- name: DeleteLensesForUser :exec
DELETE FROM lenses WHERE user_id = $1;

-- name: DeleteUserSettingsForUser :exec
DELETE FROM user_settings WHERE user_id = $1;

-- name: DeleteUser :execrows
DELETE FROM users WHERE id = $1;
