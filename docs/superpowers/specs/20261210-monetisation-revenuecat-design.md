# Monetisation — Openmind Pro via RevenueCat, AI held past the free allowance

Date: 2026-12-10
Scope: `apps/api`, `apps/web`, `apps/mobile`, `openapi.yaml`. Extension and dock
get read-only changes (a "waiting" count). TripDeck reuses the pattern later and
is out of scope here.

## Why

Openmind is live on the App Store (2026-12-09) and heading to Google Play. The
hosted instance runs on one VPS, and AI enrichment has already exhausted one
set of Gemini credits. The goal is modest and concrete: **cover server and AI
costs plus about $100 a month**, starting from zero paying users.

PRD §13.2 already sketched the shape: Free with 200 items, Pro at about
$4–5 a month or $40 a year. This doc turns that sketch into a design that fits
the code as it is today.

## Decisions taken before design

Settled with the maintainer on 2026-12-10:

1. **Prices:** Pro is **$4.99/month** or **$39.99/year**, on every platform.
2. **RevenueCat is the hub.** It fronts App Store in-app purchase, Google Play
   Billing, and the web (RevenueCat Web Billing, which runs on Stripe). The Go
   API stays the only place that decides what a user may do.
3. **The free limit holds AI back; it never refuses a save** (option B below).
   *Capture is sacred* stays true on every plan.

Calls made by the author, **maintainer-overridable**:

4. **The allowance counts every item with AI processing done**
   (`status = 'enriched'`). Deleting an item frees a slot. Imports count,
   which is the point: a 2,000-bookmark Raindrop import processes 200 and
   shows "1,800 saves waiting". *Revised after code review:* quote cards and
   unkept feed items count too. A highlight can carry any text, and
   keep-then-unkeep would otherwise recycle a slot forever.
5. **RSS feed items get no AI on the free plan** (maintainer, 2026-12-10). They
   don't count towards the 200. On free they always end `held`, showing the
   title and image the extraction found, so feeds stay readable at zero AI
   cost. Keeping a held feed item makes it a library item, which re-enqueues
   enrichment and is counted from then on. There is no feed-count limit.
6. **Every account created before billing is switched on gets Pro for free**
   (`plan = 'comp'`). The comp runs at switch-on (Rollout step 4), not in the
   migration, so people who sign up from the App Store during the dark period
   are covered too.
7. **Billing is switched on by configuration only.** With no RevenueCat keys
   set, every account is unlimited. Self-hosted and token-mode installs stay
   unlimited with zero code paths changed for them.

## Approaches considered

### Where the money flows (from the 2026-12-10 planning session)

| | A. RevenueCat hub | B. Stripe web only | C. DIY native (StoreKit + Play Billing + Stripe) |
|---|---|---|---|
| Score | **8.30 (chosen)** | 6.25 | 5.55 |
| In-app purchase | Yes, both stores | No; app can't sell in-app outside the US | Yes |
| Receipt validation | RevenueCat | n/a | Ours, two stores, plus renewals and refunds |
| Cross-platform entitlement | One `app_user_id` | Web only | Ours to build |
| Cost | Free below $2,500 monthly tracked revenue, then 1% | Stripe fees | Engineering time |

B was rejected because most installs come from the stores, and Apple's US
external-link rules are still moving (Ninth Circuit remand). An iPhone user who
can't buy in the app mostly won't buy. C was rejected because store receipt
validation and renewal handling is weeks of work that RevenueCat gives away at
our scale.

### What the free limit does (decided with the maintainer)

| | A. Hard stop at 200 | **B. Save lands, AI held** | C. Save lands, item locked |
|---|---|---|---|
| Capture is sacred | Broken: share sheet and offline queue fail silently | **Kept** | Kept, but data feels held hostage |
| Limits our real cost | Indirectly | **Directly: AI is the cost** | No |
| Upgrade pull | Strongest | Strong and honest: "12 saves waiting" | Strong, but resented |

## Design, built up step by step

### Step 1: today

Every save route (REST create, MCP `save_item`, import, upload, quote cards,
feed poll) inserts an item as `pending` and enqueues one River job,
`enrich_item`. The pipeline does cheap extraction first, then the AI tail.

```
 save route ──► items (status=pending) ──► River: enrich_item
                                              │
                                              ▼
                                   extraction (no AI)
                                   title, body, lead image,
                                   card type, palette
                                              │
                                              ▼
                                   enrichText (AI tail)
                                   Summarise · Tag · Embed
                                              │
                                              ▼
                                   status=enriched
```

`enrichText` (`internal/enrich/pipeline.go:249`) is where the per-item AI calls
happen, and every pipeline branch reaches it: article, note, image URL,
uploaded image, social video, PDF, and document. That makes it the one choke
point for the free limit. The only other per-item AI call is the chained
`extract_places` job (social video), handled below. Search makes one embedding
call per query, not per item, and Drift sees only enriched items.

### Step 2: the gate

```
                                   extraction (no AI)        ◄── always runs
                                              │
                                              ▼
                                   ┌──────────────────────┐
                                   │ AllowAI(user, item)? │
                                   └──────────┬───────────┘
                                   yes │              │ no
                                       ▼              ▼
                              Summarise·Tag·Embed   status=held
                              status=enriched       (card shows title,
                                                     image, colours)
```

`AllowAI` returns yes when any of these holds, cheapest check first:

1. Billing is off (no RevenueCat config), or the server is in token mode.
2. The item is already `enriched` (re-enrich never gets held).
3. The user is entitled: `plan = 'comp'`, or `plan = 'pro'` and
   `plan_expires_at` is null or in the future.
4. The item isn't an unkept feed item (decision 5: those stop here on free),
   and the user's counted items (decision 4) number fewer than 200.

The gate is the **first statement of `enrichText`**, before `liveCapture`
(`pipeline.go:251`). `liveCapture` is the TypeSafe call, and it can apply tags
and change `card_type`, so it's AI too.

**Pre-existing bug this depends on:** quote cards are inserted with
`card_type = 'quote'` and an empty URL (`items.sql:146`), so `Run` routes them
to `runNote`, which overwrites the card type with `"note"`
(`pipeline.go:165`). Quotes would then count against the allowance, and the
web quote reader loses them too. Fix: `runNote` keeps `quote` when the item
already has it.

Why a new `held` status rather than leaving the item `pending`: the `/healthz`
staleness probe reads the oldest `pending` item (`items.sql:124`). Hundreds of
deliberately parked items would trip it. And `enriched` is wrong because Drift
and digests select only `enriched`, and the release job needs a selector.

The follow-up `extract_places` job (AI, social video only) is enqueued whenever
`Run` returns nil (`jobs/enrich.go:67-76`), which includes the held case. The
worker gets an explicit check: no `extract_places` unless the item ended
`enriched`. It then runs naturally when the item is released and re-enriched.

**Race, accepted:** two workers can both see 199 and both enrich, which ends at
201. The cap is a cost control, not a security boundary, so being off by the
worker count is fine. A lock would cost more than it saves.

**Old clients:** the App Store build checks `status === "pending"` only
(`ItemCard.tsx:118` on mobile, `ItemCard.tsx:208` on web). An unknown `held`
value renders as a plain card with no summary. It degrades without breaking.

### Step 3: where "entitled" comes from

```
  iPhone / Android                 Web (settings)
  react-native-purchases           Web Purchase Link + ?app_user_id
        │  buy                          │  buy (Stripe)
        ▼                               ▼
  ┌────────────────────────────────────────────┐
  │               RevenueCat                   │
  │ entitlement "pro", app_user_id = users.id  │
  └───────┬─────────────────────────▲──────────┘
          │ webhook                 │ GET /v1/subscribers/{id}
          ▼                         │
  POST /api/billing/webhook ──► River: sync_entitlement ──► users.plan,
  (Authorization header,                                    plan_expires_at
   constant-time compare)              ▲
                                       │
  POST /api/billing/sync ──────────────┘  (app calls right after a purchase,
                                           and on foreground)
```

- **`app_user_id` is `users.id`**, the server UUID. It's stable across Clerk
  and every client, and it isn't personal data. `/account` starts returning it.
- **The webhook doesn't trust its body.** Following RevenueCat's own
  recommendation, any webhook only triggers a fetch of the subscriber, and we
  store what the fetch says. One code path handles every event type
  (purchase, renewal, cancellation, expiry, refund, transfer).
- **The handler returns 200 at once and enqueues `sync_entitlement`.** River
  retries give us durability for free. If RevenueCat is down, the job retries.
  If the webhook is lost, the client's `/billing/sync` call after purchase
  covers it.
- **Expiry needs no event.** `plan_expires_at` is stored, and `AllowAI` compares
  it to `now()`. A missed `EXPIRATION` webhook still downgrades on time. The
  reverse case, a lost *renewal* webhook, is caught by the hourly sweep: it
  re-syncs Pro users whose stored expiry passed in the last 30 days.
- **Getting the webhook to Go takes three changes.** The web app has no
  catch-all `/api/*` rewrite. Every proxied route is a hand-written file under
  `apps/web/app/api/`, and `apiFetch` (`apps/web/lib/api.ts:27-30`) replaces a
  non-Bearer `Authorization` with the session token, so RevenueCat's header
  would be lost.
  1. A new `apps/web/app/api/billing/webhook/route.ts`, modelled on
     `api/device-links/claim/route.ts`, that forwards the body,
     `Authorization`, and `X-Forwarded-For` untouched.
  2. Add `POST /billing/webhook` to the hard-coded exemption in `authenticate`
     (`internal/api/auth.go:65`), next to `/healthz` and the device-link claim.
  3. Give it its own rate bucket in `ratelimit.go`. `guarded()` won't cover it
     by default.

  `/billing/sync` needs a proxy route too (`api/billing/sync/route.ts`),
  because mobile only calls `/api/*`. Clerk middleware still runs on the
  webhook path (`proxy.ts` `isSelfAuthedPath`) with a non-JWT header. It should
  pass through, but check it in staging.
- **Transfers:** when a restore moves a purchase between app user IDs,
  RevenueCat sends one `TRANSFER` webhook, for the destination user only, with
  `transferred_from` and `transferred_to` arrays. `sync_entitlement` syncs
  every ID in both arrays, so the old row loses Pro. This happens, for
  example, when a deleted and recreated Clerk user gets a new `users.id`
  (`auth.go:129`). A sync for a user ID that no longer exists finishes as done.

### Step 4: releasing held items

```
  sync_entitlement: user entitled AND held > 0      hourly sweep: same check
          │                                            │
          └──────────────────┬─────────────────────────┘
                             ▼
  River queue "release" (1 worker): release_held_items(user)
          │  UPDATE items SET status='pending', updated_at=now()
          │  WHERE id IN (SELECT id … status='held' LIMIT 100)
          │  RETURNING id
          ▼
  enrich_item × ≤100, Released=true, low priority
          │
          └─► more held? release_held_items re-enqueues itself
```

The release is shaped by four constraints:

- **Release on every sync while entitled and holding items, not only on the
  free-to-paid transition.** Otherwise a race leaves items held for good: an
  enrich job reads `plan = 'free'`, the sync flips the user to Pro and releases,
  and only then does the job write `held`. The hourly sweep (added to the
  existing periodic jobs) catches anything that slips through.
- **Don't flood the shared queue.** The default queue has 5 workers
  (`jobs/enrich.go:146-149`), shared by every user's saves, feed polls,
  digests, Kindle, and Drift. Releasing 1,800 items in one go would starve new
  saves for hours. Chunks of 100, a dedicated one-worker `release` queue for
  the release job, and low River priority on released enrich jobs keep fresh
  saves first.
- **No notification storm.** A released enrich job that exhausts its attempts
  (for example, Gemini returning 429) would each send "We couldn't finish
  processing a save" (`jobs/enrich.go:57-63`). `EnrichArgs` gains
  `Released bool`, and released jobs skip that per-item notice.
- **Health stays honest.** The staleness probe measured from `created_at`
  (`items.sql:124`), so a days-old item set back to `pending` would trip the
  6-hour threshold at once. `updated_at` doesn't work either: every retry
  bumps it, which would hide a stuck queue for about a day. A new
  `items.queued_at` (set on insert and by the release) is what the probe and
  the rebuilt partial index use.

The `UPDATE … RETURNING` is atomic, and re-running enrichment is already
idempotent (`Pipeline.Run`'s contract), so a duplicate release does no harm.
**Downgrades never touch existing items.** Everything already enriched stays
enriched. Only new saves past the allowance are held.

## Data model — migration `0028_billing.sql`

```sql
ALTER TABLE users
  ADD COLUMN plan text NOT NULL DEFAULT 'free'
    CHECK (plan IN ('free', 'pro', 'comp')),
  ADD COLUMN plan_expires_at timestamptz,
  ADD COLUMN plan_store text NOT NULL DEFAULT '',   -- app_store | play_store | rc_billing
  ADD COLUMN plan_synced_at timestamptz;

-- Counting the allowance and finding held items stay index lookups.
CREATE INDEX IF NOT EXISTS items_user_status_idx ON items (user_id, status);

-- When an item last entered 'pending'; the /healthz probe measures from it.
ALTER TABLE items ADD COLUMN queued_at timestamptz NOT NULL DEFAULT now();
DROP INDEX IF EXISTS items_pending_created_idx;
CREATE INDEX IF NOT EXISTS items_pending_queued_idx ON items (queued_at) WHERE status = 'pending';
```

The comp (decision 6) is deliberately not in the migration. It's a one-off
statement in the switch-on runbook:
`UPDATE users SET plan = 'comp' WHERE created_at < <switch-on time>;`

No `CONCURRENTLY` on the index: `migrate.go` runs each file in a transaction
(the same constraint noted in 0027). `items` has about 2,500 rows in
production, so the lock is brief.

## API contract (`openapi.yaml`)

- `Item.status` and `ItemDetail.status` enums gain `held`. Regenerate `gen.go`
  and `packages/api-client/src/schema.d.ts`.
- `Account` gains `id` (uuid) and `plan`:
  ```yaml
  plan:
    tier: free | pro | comp | unlimited   # unlimited = billing off
    expiresAt: date-time, nullable
    store: string                          # where to manage it
    aiAllowance: integer, nullable         # 200 on free, null otherwise
    aiUsed: integer
    held: integer                          # library saves waiting for AI
  ```
- `POST /billing/sync` (authenticated): runs the sync inline and returns the
  updated `Account.plan`. Rate limited per user.
- `POST /billing/webhook` (RevenueCat shared secret): enqueues and returns 200.
- Keeping a `held` feed item (re-saving it, `server.go:124`) enqueues
  `enrich_item`, so the gate re-decides it as a library item.

Configuration, both optional, both stored in 1Password and injected at deploy:

| Env var | Meaning |
|---|---|
| `REVENUECAT_SECRET_KEY` | v1 secret key, for `GET /v1/subscribers` |
| `REVENUECAT_WEBHOOK_AUTH` | the Authorization value set in the RevenueCat dashboard |

Billing is **on** only when both are set and `AUTH_MODE=clerk`.

## Clients

**Mobile (Expo, `react-native-purchases` and `react-native-purchases-ui`)**

- After sign-in, `Purchases.configure({ apiKey, appUserID: account.id })`. On
  sign-out, `Purchases.logOut()`.
- Paywall from Settings ("Openmind Pro" row) and from a "12 saves waiting"
  banner on the home tab. Uses RevenueCat's paywall UI, so it can be edited
  without an app release.
- After a purchase or restore, call `POST /billing/sync`, then refetch `/account`.
- `held` cards show a small "Waiting for Pro" chip instead of the summary.
- Apple requirements for subscriptions: a Restore Purchases button, and links
  to Terms and Privacy on the paywall. No link to web checkout from the iOS app.
- Real purchases need a development build. Expo Go only runs RevenueCat's
  preview mode.

**Web**

- Settings gains a **Plan** section: tier, allowance meter, held count, and
  either an Upgrade button (Web Purchase Link with `app_user_id` appended) or a
  "Manage" link to wherever the subscription was bought.
- `held` cards get the same chip. The landing page's pricing section drops
  "Free while we're in early access" and shows the real prices.

**Extension, dock, MCP:** no purchase flow. The extension options page and the
dock show "N saves waiting for Pro → manage on the web" when `held > 0`. MCP
`save_item` is unchanged; its saves are gated in the worker like every other
save.

## Account deletion

`DeleteAccount` (`api/account.go:57`) gains a `delete_revenuecat_subscriber`
River job beside the existing `delete_clerk_user`. That removes our record at
RevenueCat, but **deleting the account doesn't cancel a store subscription**.
Apple and Google bill the user until the user cancels in their store settings.
The delete-account confirmation on web and mobile says so when the plan is
`pro`, with a link to the store's subscription page.

## Store setup (maintainer, outside the code)

- Products `openmind_pro_monthly` ($4.99) and `openmind_pro_annual` ($39.99) in
  App Store Connect, Play Console, and RevenueCat Web Billing, all attached to
  one entitlement, `pro`, in one offering.
- Apple: Paid Apps Agreement, banking and tax, Small Business Program (15%).
- Google: payments profile. A new personal developer account needs a closed
  test with 12 testers opted in for 14 days before production. That clock sets
  the Android launch date.
- RevenueCat: project with the iOS, Android, and Web Billing apps, webhook URL
  `https://openmind.gilla.fun/api/billing/webhook` with an Authorization value.

## Rollout

1. **Server, shipped dark.** Migration, gate, sync and release jobs, endpoints,
   `/account` fields. With the env vars unset nothing changes in production.
2. **Web.** Plan section, held chip, landing pricing.
3. **Mobile.** SDK, paywall, held UI. To TestFlight and the Play closed test,
   which starts the 14-day clock.
4. **Switch on.** Run the comp statement, set the two env vars in production,
   make a sandbox purchase on each platform end to end, then submit the mobile
   builds for review.

## Testing

- `AllowAI` as a table-driven test over every rule in Step 2, including expiry
  in the past and future, and billing off.
- Pipeline test (real Postgres, as the existing store tests do): the 201st
  counted save ends `held` with extraction fields filled and no AI calls on
  the fake provider. A feed item on free ends `held` even at zero saves, and
  enriches on Pro.
- `sync_entitlement` against a fake RevenueCat client: active, expired,
  refunded, and unknown subscriber. The free→entitled transition enqueues
  `release_held_items` exactly once.
- Release is idempotent: running it twice enqueues no extra work for items no
  longer `held`. A release of 250 items runs as three chunks on the `release`
  queue, and released jobs that fail send no notification.
- The race: an item that turns `held` after its user became entitled is
  released by the next sync or the sweep.
- A quote card keeps `card_type = 'quote'` after enrichment.
- A held social-video item enqueues no `extract_places`.
- Webhook: wrong or missing Authorization is 401 and enqueues nothing, and the
  web proxy route forwards the header untouched. A `TRANSFER` body syncs both
  the from and to users.
- Health: `held` items don't move the `/healthz` staleness age, and a just
  released item counts as fresh, not days old.

## Money check (estimates, not verified quotes)

| Channel | Price | Fee | Net per month |
|---|---|---|---|
| App Store or Play, monthly | $4.99 | 15% | ≈ $4.24 |
| App Store or Play, annual | $39.99 | 15% | ≈ $2.83 |
| Web, monthly | $4.99 | Stripe ≈ 3% + $0.30 | ≈ $4.54 |

RevenueCat is free until $2,500 monthly tracked revenue. At a mix of about
$3.50 net per subscriber per month, **about 30 paying subscribers covers
$100 a month on top of costs**, assuming costs stay under about $5 a month.
The real server and AI bill isn't measured yet. Metering it is follow-up work.

## Out of scope

- Founder lifetime deal (PRD §13.2, about $79, first 200). Open question below.
- Storage caps, gating digests, Send to Kindle, or Drift. Those also call the
  AI provider. Watch their cost after launch rather than gating them now.
- Free trials and intro offers. RevenueCat can add them later without code.
- TripDeck. It reuses this shape (RevenueCat, webhook to sync job, server
  gate) once Openmind's version has run for a month.

## Open questions for the maintainer

1. **Founder lifetime deal:** offer it at launch (a non-consumable in each store
   plus Web Billing, mapped to the same `pro` entitlement with no expiry), or
   leave it out?
2. **Play developer account: personal or organisation?** Personal means the
   12-tester, 14-day closed test. Organisation is exempt but needs a D-U-N-S
   number.
