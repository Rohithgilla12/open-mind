# Monetisation Phase 1 (server, shipped dark) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** The Go API can hold AI enrichment for free accounts past their allowance, learn entitlements from RevenueCat, and release held items on purchase, with zero behaviour change while the RevenueCat env vars are unset.

**Architecture:** A `billing` package owns plan rules and the `AllowAI` gate. The enrichment pipeline asks the gate before any AI call and parks refused items as `held`. River jobs sync entitlements from RevenueCat's v1 subscriber API and release held items in chunks on a dedicated queue. Thin HTTP endpoints (webhook, sync, account) and two Next.js pass-through routes expose it.

**Tech Stack:** Go 1.26, chi, River, sqlc (pgx/v5), oapi-codegen v2.4.1, Postgres 17, Next.js route handlers.

**Spec:** `docs/superpowers/specs/20261210-monetisation-revenuecat-design.md`

## Global Constraints

- Free allowance: **200** counted items. Counted = `status = 'enriched'` (revised after review).
- Unkept feed items get no AI on free (always `held`). Quote cards count like any save (revised after review).
- Entitled = `plan = 'comp'`, or `plan = 'pro'` and (`plan_expires_at IS NULL OR plan_expires_at > now()`).
- Billing is on only when `REVENUECAT_SECRET_KEY` and `REVENUECAT_WEBHOOK_AUTH` are both set and `AUTH_MODE=clerk`. Off means `AllowAI` always returns true.
- RevenueCat entitlement identifier: `pro`. `app_user_id` = `users.id` as a UUID string.
- Release chunk size **100**; `release` queue `MaxWorkers: 1`; released enrich jobs use River priority **4** (lowest).
- Nothing comps users in code or migrations; comping is a switch-on runbook SQL statement.
- Project rules (`CLAUDE.md`): all SQL via sqlc in `internal/store`; every query scoped by `user_id` unless justified; never hand-edit generated code; regenerate with `task generate`; errors wrapped `fmt.Errorf("doing x: %w", err)`; tests against real Postgres (`docker compose up -d db`, port 5433); run Go tests with `go test -p 1 ./...` from `apps/api`.
- No banner comment blocks (`// ====`).

## Review Focus

1. **Re-enriching an already-enriched item for a free user at the cap** must still enrich (no regression for "Retry" on old items). Test in Task 3.
2. **A user deleted between webhook and sync job**: the sync job finishes without error and retries nothing. Test in Task 5.
3. **RevenueCat returns 5xx or times out**: sync job returns an error (River retries), the user's plan is unchanged. Test in Task 5.
4. **Webhook body that isn't JSON, or has no `app_user_id`**: still 200 after auth (don't make RevenueCat retry forever), nothing enqueued. Test in Task 6.
5. **Expired `pro` with held items**: sweep and sync must not release. Test in Task 5.

---

### Task 1: Migration 0028 and store queries

**Files:**
- Create: `apps/api/internal/store/migrations/0028_billing.sql`
- Create: `apps/api/internal/store/queries/billing.sql`
- Modify: `apps/api/internal/store/queries/items.sql:124` (staleness probe)
- Regenerate: `apps/api/internal/store/db/*`
- Test: `apps/api/internal/store/billing_test.go`

**Interfaces:**
- Produces (sqlc, package `db`):
  - `GetUserPlan(ctx, id uuid.UUID) (GetUserPlanRow{Plan string; PlanExpiresAt pgtype.Timestamptz}, error)`
  - `SetUserPlan(ctx, SetUserPlanParams{ID uuid.UUID; Plan string; PlanExpiresAt pgtype.Timestamptz; PlanStore string}) (int64, error)` (`:execrows`, sets `plan_synced_at = now()`)
  - `CountAllowanceItems(ctx, userID uuid.UUID) (int64, error)`
  - `CountHeldItems(ctx, userID uuid.UUID) (int64, error)` (held library items only, same feed predicate)
  - `ReleaseHeldItems(ctx, ReleaseHeldItemsParams{UserID uuid.UUID; Limit int32}) ([]uuid.UUID, error)` — `UPDATE items SET status='pending', updated_at=now() WHERE id IN (SELECT id FROM items WHERE user_id=$1 AND status='held' ORDER BY created_at LIMIT $2) RETURNING id`
  - `ListUsersWithHeldItems(ctx) ([]uuid.UUID, error)` — distinct `user_id` with held items; justified unscoped (sweep).
  - `UserExists(ctx, id uuid.UUID) (bool, error)`
- Migration: columns from the spec's Data model section, `items_user_status_idx`, and swap `items_pending_created_idx` for `items_pending_updated_idx ON items (updated_at) WHERE status = 'pending'`.
- `OldestPendingItemAgeSeconds` measures `min(updated_at)`.

- [ ] **Step 1: Write failing tests** in `store/billing_test.go`: `TestCountAllowanceItems` (enriched article 1, enriched quote 0, enriched unkept feed 0, enriched kept feed 1, pending 0, held 0 → total 2); `TestReleaseHeldItemsChunks` (250 held → first call returns 100 ids, all now `pending`; third call returns 50; fourth returns 0); `TestOldestPendingAgeUsesUpdatedAt` (item with `created_at = now() - 2 days` released now → age < 60s).
- [ ] **Step 2: Run** `cd apps/api && go test -p 1 ./internal/store/ -run 'Allowance|ReleaseHeld|OldestPending'` → FAIL (undefined).
- [ ] **Step 3: Write migration + queries, run `task generate:sqlc`.**
- [ ] **Step 4: Run tests** → PASS. Run `go test -p 1 ./internal/api/ -run Healthz` → PASS.
- [ ] **Step 5: Commit** `feat(api): billing columns, allowance and held-item queries`

### Task 2: Quote cards keep their card type

**Files:**
- Modify: `apps/api/internal/enrich/pipeline.go:160-170` (`runNote`)
- Test: `apps/api/internal/enrich/pipeline_test.go`

- [ ] **Step 1: Failing test** `TestPipelineQuoteKeepsCardType`: `CreateQuoteItem` → `Run` → `card_type == "quote"`, `status == "enriched"`, title from body's first line.
- [ ] **Step 2: Run** → FAIL (`card_type == "note"`).
- [ ] **Step 3:** `runNote` passes `item.CardType` through when it is `"quote"`, else `"note"`.
- [ ] **Step 4: Run** enrich package tests → PASS.
- [ ] **Step 5: Commit** `fix(enrich): quote cards no longer become notes on enrichment`

### Task 3: `billing` package and the pipeline gate

**Files:**
- Create: `apps/api/internal/billing/billing.go`, `apps/api/internal/billing/gate.go`
- Modify: `apps/api/internal/enrich/pipeline.go` (`Pipeline.Gate`, first statement of `enrichText`)
- Test: `apps/api/internal/billing/billing_test.go`, `apps/api/internal/enrich/gate_test.go`

**Interfaces:**
- Produces (package `billing`):
  - `const FreeAllowance = 200`, `const EntitlementID = "pro"`
  - `func Entitled(plan string, expiresAt pgtype.Timestamptz, now time.Time) bool`
  - `type Gate struct { Store *store.Store; Enabled bool; Now func() time.Time }`
  - `func (g *Gate) AllowAI(ctx context.Context, userID, itemID uuid.UUID) (bool, error)` — rules in spec Step 2 order.
- Produces (package `enrich`): `type AIGate interface { AllowAI(ctx context.Context, userID, itemID uuid.UUID) (bool, error) }`; `Pipeline.Gate AIGate` (nil = allow). When refused, `enrichText` sets status `held` and returns nil. A gate error returns the error (River retries).

- [ ] **Step 1: Failing tests.** `TestEntitled` table: comp/any → true; pro/null → true; pro/future → true; pro/past → false; free → false. `TestGateAllowAI` (real DB) table: billing off → true; already enriched at cap → true; quote at cap → true; comp at cap → true; free with 199 counted → true; free with 200 counted → false; free, unkept feed item, 0 counted → false; pro, unkept feed item → true; expired pro at cap → false.
- [ ] **Step 2: Failing pipeline tests** in `enrich/gate_test.go` with a counting fake provider wrapping `ai.NewFake()`: `TestGateHoldsWithoutAICalls` (refusing gate → `status == "held"`, title set, zero Summarise/Tag/Embed calls, no jev decision row); `TestHeldThenReleasedEnriches` (refuse then allow → `enriched`).
- [ ] **Step 3: Run** → FAIL.
- [ ] **Step 4: Implement** `billing` and the gate hook.
- [ ] **Step 5: Run** `go test -p 1 ./internal/billing/ ./internal/enrich/` → PASS.
- [ ] **Step 6: Commit** `feat(billing): AllowAI gate holds AI past the free allowance`

### Task 4: Worker changes for held and released items

**Files:**
- Modify: `apps/api/internal/jobs/enrich.go` (`EnrichArgs.Released bool` json `released,omitempty`; skip failure notice when `Released`; enqueue `extract_places` only when the item's status is `enriched`; add `release` queue `MaxWorkers: 1`)
- Test: `apps/api/internal/jobs/enrich_lifecycle_test.go`

- [ ] **Step 1: Failing tests:** `TestEnrichHeldSkipsExtractPlaces` (social video URL, refusing gate → no `extract_places` job inserted); `TestReleasedFailureSendsNoNotice` (final attempt failure with `Released: true` → no notification row).
- [ ] **Step 2: Run** → FAIL. **Step 3: Implement.** **Step 4: Run** jobs tests → PASS.
- [ ] **Step 5: Commit** `feat(jobs): held items skip follow-ups; released failures stay quiet`

### Task 5: RevenueCat client, sync, release, sweep, and subscriber deletion jobs

**Files:**
- Create: `apps/api/internal/billing/revenuecat.go`, `apps/api/internal/jobs/billing.go`
- Test: `apps/api/internal/billing/revenuecat_test.go` (httptest), `apps/api/internal/jobs/billing_test.go`

**Interfaces:**
- Produces (package `billing`):
  - `type Subscriber struct { Entitled bool; ExpiresAt *time.Time; Store string }`
  - `type RevenueCat interface { GetSubscriber(ctx context.Context, appUserID string) (Subscriber, error); DeleteSubscriber(ctx context.Context, appUserID string) error }`
  - `func NewRevenueCatClient(secretKey string, hc *http.Client) RevenueCat` — base `https://api.revenuecat.com/v1`, `Authorization: Bearer <key>`. Reads `subscriber.entitlements.pro`: absent → not entitled; `expires_date` null → lifetime; else expiry = later of `expires_date` and `grace_period_expires_date`, entitled if after now. `Store` from `subscriptions[product_identifier].store`, falling back to `non_subscriptions[product_identifier][0].store`. Non-2xx → error.
  - `func Sync(ctx context.Context, s *store.Store, rc RevenueCat, userID uuid.UUID, now time.Time) (entitled bool, err error)` — missing user → `(false, nil)`; writes `pro`+expiry or `free` (never overwrites `comp`).
- Produces (package `jobs`):
  - `SyncEntitlementArgs{UserID uuid.UUID}` kind `sync_entitlement`; after `Sync`, if entitled and `CountHeldItems > 0`, inserts `ReleaseHeldItemsArgs` (unique by user while available).
  - `ReleaseHeldItemsArgs{UserID uuid.UUID}` kind `release_held_items`, queue `release`; releases one chunk of 100, `InsertMany` `EnrichArgs{Released: true}` at priority 4, re-enqueues itself if the chunk was full. Stops if the user is no longer entitled.
  - `SweepHeldItemsArgs{}` kind `sweep_held_items`, periodic hourly: for each `ListUsersWithHeldItems` user who is entitled, insert `ReleaseHeldItemsArgs`.
  - `DeleteRevenueCatSubscriberArgs{AppUserID string}` kind `delete_revenuecat_subscriber`.
  - `NewRiverClient` gains a `rc billing.RevenueCat` parameter (nil when billing is off: those workers are not registered).

- [ ] **Step 1: Failing client tests** (httptest server with fixture JSON): active monthly → entitled, store `app_store`; expired → not entitled; in grace period → entitled; lifetime (`expires_date: null`) → entitled, `ExpiresAt == nil`; no `pro` key → not entitled; 500 → error.
- [ ] **Step 2: Failing job tests** with a fake `RevenueCat`: sync free→pro with held items enqueues one release; sync of a deleted user returns nil; RevenueCat error leaves plan unchanged and returns error; comp user stays comp when RevenueCat says not entitled; release of 250 runs three chunks and inserts 250 enrich jobs at priority 4; release for expired pro releases nothing; sweep skips expired users.
- [ ] **Step 3: Run** → FAIL. **Step 4: Implement.** **Step 5: Run** → PASS.
- [ ] **Step 6: Commit** `feat(billing): RevenueCat sync, chunked release, hourly sweep`

### Task 6: API contract and handlers

**Files:**
- Modify: `openapi.yaml` (status enums gain `held`; `Account.id`, `Account.plan` per spec; `POST /billing/sync` → `AccountPlan`; `POST /billing/webhook` → 200, security none)
- Regenerate: `apps/api/internal/api/gen.go`, `packages/api-client/src/schema.d.ts` (`task generate`)
- Create: `apps/api/internal/api/billing.go`
- Modify: `apps/api/internal/api/auth.go:65` (exempt `POST /billing/webhook`), `apps/api/internal/api/ratelimit.go` (webhook bucket 60/min per IP; `POST /billing/sync` 6/min via a dedicated bucket), `apps/api/internal/api/account.go` (plan fields; enqueue `DeleteRevenueCatSubscriberArgs` inside the delete tx when billing is on), `apps/api/internal/api/server.go` (`AuthConfig`/`Server` gain `Billing BillingConfig{Enabled bool; WebhookAuth string; RC billing.RevenueCat}`; keep paths enqueue `EnrichArgs` when the kept item is `held`), every other keep call site found by `grep -rn "SetItemKept\|KeepFeedItems" internal/api`
- Test: `apps/api/internal/api/billing_test.go`

**Interfaces:**
- Webhook handler: constant-time compare of `Authorization` to `WebhookAuth` (401 on mismatch, nothing enqueued). Parse `event.app_user_id`, `event.transferred_from`, `event.transferred_to`; for every value that parses as a UUID, insert `SyncEntitlementArgs`. Always 200 after auth, even on unparseable bodies. Billing off → 404.
- Sync handler: runs `billing.Sync` inline for the caller, enqueues release if needed, returns the `AccountPlan`. Billing off → returns `tier: unlimited`.
- `AccountPlan.tier`: `unlimited` when billing is off, else the plan (`pro` past expiry reads `free`). `aiAllowance` 200 only on effective free.

- [ ] **Step 1: Failing tests:** webhook wrong auth → 401, no job; good auth + `INITIAL_PURCHASE` → 200, one sync job; `TRANSFER` with from+to → two jobs; garbage body → 200, no job; billing off → 404. `GET /account` billing off → `tier: unlimited`, `id` present; free at 200 with 3 held → `aiUsed: 200, held: 3`. Delete account with billing on → `delete_revenuecat_subscriber` job. Keeping a held feed item → enrich job enqueued.
- [ ] **Step 2: Run** → FAIL. **Step 3: Implement.** **Step 4: Run** `go test -p 1 ./internal/api/` → PASS.
- [ ] **Step 5: Commit** `feat(api): billing webhook, sync, and account plan`

### Task 7: Wiring, web pass-through routes, and docs

**Files:**
- Modify: `apps/api/cmd/openmind/main.go` (read both env vars; billing on only with both set and clerk mode, else log once that billing is off; construct `billing.Gate` into `Pipeline.Gate`, the RevenueCat client into `NewRiverClient` and `NewServer`)
- Create: `apps/web/app/api/billing/webhook/route.ts` (forward body, `authorization`, `x-forwarded-for` to `${API_URL}/billing/webhook`; pattern of `api/device-links/claim/route.ts`), `apps/web/app/api/billing/sync/route.ts` (authenticated pattern of `api/account/route.ts`)
- Modify: `.env.example`, `docs/self-hosting.md` (both env vars, "leave unset when self-hosting"), `apps/web/app/architecture/page.tsx` (billing node + `LAST_UPDATED`), `TODO.md`

- [ ] **Step 1:** Implement wiring. Run `cd apps/api && go build ./... && go vet ./...` → no output.
- [ ] **Step 2:** Full suite `go test -p 1 ./...` → PASS; `pnpm --filter web exec tsc --noEmit` → no errors.
- [ ] **Step 3:** Dark check: start the API with neither env var, `POST /items` then wait for enrichment → item `enriched`; `GET /account` → `tier: unlimited`.
- [ ] **Step 4: Commit** `feat: wire billing behind REVENUECAT_* env vars`
