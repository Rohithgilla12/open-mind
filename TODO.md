# TODO

> Lightweight maintainer notes. The real backlog lives in
> [GitHub Issues](../../issues) — file bugs and feature requests there.

## Now
- **`gilla.fun` is served from Singapore, not India — this is the single biggest
  latency cost and it is a billing change, not an engineering one.** Measured
  2026-08-11 from the Hyderabad box and from an Indian client at the same
  moment: `openmind.gilla.fun` and `gilla.fun` both resolve to `colo=SIN`, while
  `shopify.com` gets `HYD`/`MAA` and `cloudflare.com` gets `MAA`/`NAG` — i.e.
  paid zones get Indian colos, this free zone does not. Consequence: every
  request detours India → Singapore → India. Same page, measured three ways:
  **6–16 ms** rendered inside the box, **90–137 ms** from a client over an SSH
  forward (bypassing Cloudflare), **310 ms warm / 880 ms cold-connection /
  1465 ms worst** through the tunnel. Client is 20 ms from its nearest CF edge
  and the box is **1.3 ms** from cloudflared's edge IPs, so the tunnel leg is
  already optimal and **tuning/restarting `cloudflared` cannot help** — don't
  bother, it only interrupts every other service on that tunnel. Real options:
  (a) put the zone on a paid plan → expect ~310 ms to fall to ~60–90 ms;
  (b) unproxied DNS + TLS on the box (Caddy/LE) → the measured ~90–137 ms, but
  exposes the box IP and drops the WAF/DDoS layer; (c) leave it — the web app no
  longer *waits* on this latency (see Done, 2026-08-11).
  Backend is emphatically not the problem: Postgres 0.2 ms on the `/items` list
  (index scan on `items_user_created_id_idx`, 1510 rows), Go API <1 ms, box idle
  at 0.29/4 CPUs with 19 GB free.
- **Tunnel token sits in plaintext in `docker inspect cloudflared`** — it's an
  inline `--token eyJ...` run arg, so anyone with docker access on the box reads
  it. Move to a credentials file or a docker secret and rotate.
- **Pre-scrub history still reachable on the now-public repo.** `refs/pull/1..6/head`
  remain fetchable anonymously; unshallowed they expose 247 of the 298 pre-scrub
  commits, so the squash is largely undone for anyone who fetches them. Verified
  2026-07-31: **no credentials leaked** (gitleaks over all 247 commits found only
  the documented `sk_test_placeholder` false positive; no key material ever
  committed). Residual exposure is low-severity — deploy-box IP + default
  username, and a personal e-mail in the old `/privacy` + `/terms` pages. Chase
  the GitHub Support ticket filed 2026-07-15; no credential rotation needed.
  Details in `.superpowers/launch-checklist.md` (local-only).
- Chrome Web Store submission — **parked by choice; everything in code is
  done** (PR #54, merged + deployed 2026-07-31). Blank default instance,
  optional per-origin host permissions, manifest description, v1.0.0, real
  icons, six 1280×800 store screenshots, and brand fonts bundled rather than
  falling back to system-ui. `CONTACT_EMAIL` is now set in production and
  `/privacy` + `/terms` serve a working mailto.
  **Remaining, all human-only:** register the developer account (US$5), and
  walk the first-run permission prompt by hand — the capture harness bypasses
  it, so no automated run has exercised that flow. Step-by-step playbook lives
  in Notion ("Openmind — Chrome Web Store submission & update playbook");
  listing copy and permission justifications in
  `docs/20260731-chrome-web-store-listing.md`.
- **Production enrichment runs on the `agy` shim; Gemini credits are still
  exhausted.** Since 2026-11-14 Gemini answers every call with `402 Your
  prepayment credits are depleted`. On 2026-12-07 the box went back to
  `AI_PROVIDERS=openai` against `~/agy-shim/agy-shim.py`, an OpenAI-compatible
  shim over the owner's `agy` (Antigravity) sign-in. The backlog of 123
  pending saves cleared the same day; the shim runs with `AGY_CONCURRENCY=5`
  to match River's five default-queue workers, so no call waits past the
  api's 30 s client timeout.
  - **Limits.** Text only: the shim serves no embeddings, so items enriched
    this way are missing from vector search, and images are described from the
    filename. It stops at 15% weekly or 10% five-hour quota left and answers
    503, which River retries. It is a `nohup` process, so a reboot stops it.
  - **The shim needs a firewall rule.** ufw drops container-to-host traffic by
    default, and the api then reports `Client.Timeout exceeded while awaiting
    headers` with nothing in `shim.log`. The rule is
    `ufw allow from 172.21.0.0/16 to 172.21.0.1 port 8799 proto tcp`.
  - **To go back to Gemini:** top up the project in AI Studio, delete the four
    `AI_PROVIDERS`/`OPENAI_*` lines at the end of the box `.env`
    (`.env.bak-20261207-pre-agy` is the state before), recreate the api with
    `docker compose up -d --no-deps api`, stop the shim, delete the ufw rule,
    and re-enrich the items that have no embedding.
  - **Keep one embedding model.** `item_embeddings.embedding` has no record of
    which model wrote a row, so a second embedding provider would make
    `SearchVector` rank across two vector spaces. Tag vectors by model, filter
    on it, and backfill before adding one.
  - **Corrected 2026-12-07:** the chain already fails over on a 402. `runChain`
    moves to the next provider on any error. The outage lasted because one
    provider was configured and nothing alerted.
  - **Alerting.** #78 adds `status: degraded` to `/healthz` when the oldest
    pending item is older than `ENRICH_STALE_AFTER`. After it deploys, add a
    Gatus check on `http://127.0.0.1:8787/healthz` that reads the body.
    `NOTIFY_CHANNELS` is unset on the box, so no notification is delivered
    today.
- **Merged 2026-12-07, not deployed:** #77 (Clerk JIT provisioning upsert, and
  the order-dependent `TestListPushDevicesSkipsFailed`) and #78 (`/healthz`
  enrichment staleness, migration 0027). Both are api-only, so the next deploy
  rebuilds `api` alone.
- iOS App Store submission (v1.0.0). Code merged (PR #75) and deployed
  2026-12-05. The app crashed at launch on iOS 27 when built with Xcode 27
  (no UIScene lifecycle); `expo-build-properties` `ios.enableSceneSupport` fixes
  it. Ship no build without that fix, or every iOS 27 reviewer sees a crash. The demo account is seeded and its key minted. Remaining
  human-only steps are at the end of `docs/20261205-app-store-listing.md`:
  fix enrichment (above), the Clerk Apple connection and native app, the ASC
  record, uploading the screenshots, the nutrition label, and an ASC API key
  for `eas submit`.
- Google Play submission (v1.0.0). Listing copy, Data safety, and content
  rating answers are in `docs/20261205-play-store-listing.md`; its checklist
  covers the AAB build, Play App Signing SHA-1 for Maps, the photo permission
  check, and the closed-testing requirement for new accounts.

## Decided — don't re-raise
- **Mobile and dock keep hard-defaulting to the hosted instance**
  (`apps/mobile/lib/clerk.ts`, `apps/dock/src/lib/settings.ts`). The extension
  was changed to blank + opt-in because a public store distributes it to
  strangers; mobile and dock deliberately keep the convenience default. This is
  a considered maintainer decision as of 2026-07-31, not an oversight — leave it
  alone unless the maintainer reopens it.

## Next
- **Openmind Pro, store setup and switch-on** (spec:
  `docs/superpowers/specs/20261210-monetisation-revenuecat-design.md`). The
  server, web, and mobile code shipped dark on 2026-12-10 (phases 1 to 3). Still
  to do, all outside the code: products `openmind_pro_monthly` and
  `openmind_pro_annual` in App Store Connect, Play Console, and RevenueCat Web
  Billing on one `pro` entitlement and one offering with a paywall; set
  `EXPO_PUBLIC_REVENUECAT_IOS_KEY` and `EXPO_PUBLIC_REVENUECAT_ANDROID_KEY` as EAS
  env vars; ship a TestFlight build and start the Play closed test (12 testers,
  14 days). Then switch on: run
  `UPDATE users SET plan = 'comp' WHERE created_at < <switch-on time>;`, set
  `REVENUECAT_SECRET_KEY` and `REVENUECAT_WEBHOOK_AUTH` on the api and
  `RC_WEB_PURCHASE_URL` on the web, point the Web Purchase Link's success
  redirect at `/settings/devices?upgraded=1`, flip `BILLING_LIVE` in
  `apps/web/app/welcome/page.tsx`, and make a sandbox purchase on each platform.
  App Store privacy label gains Purchases (the manifest already declares it).
- (see Issues)
- Landing page follow-ups (hosted-first rewrite, `feat/landing-hosted-first`):
  - When the App Store listing is live, set `IOS_APP_URL` in
    `apps/web/app/welcome/page.tsx`; the hero note, iPhone panel, and FAQ
    switch to "Available" with a link. Same for `EXTENSION_URL` once the
    browser-store listing is live.
  - Every `public/marketing/*.jpg` shows "Self-hosted · Single-user mode" in
    the sidebar footer. Retake them signed in to the hosted instance.
  - Send to Kindle is left off the page because nobody has confirmed
    production has SMTP. Add it back once it works on the hosted instance.
  - Pricing shows "early access, free" until `BILLING_LIVE` is flipped at
    Openmind Pro switch-on (see Next).
  - No Open Graph image yet; needs `metadataBase` in the root layout.

## Later
- On the Expo SDK 58 upgrade, drop `ios.enableSceneSupport` from
  `apps/mobile/app.json`; the SDK 58 template adopts the scene lifecycle itself.
- App Store follow-ups (from the 2026-12-05 readiness work):
  - The share extension still declares `TARGETED_DEVICE_FAMILY = "1,2"`.
    `@bacons/apple-targets` hard-codes it for share targets. If App Store
    validation rejects that inside an iPhone-only app, add a small config
    plugin that forces it to `1`.
  - expo-location still links code for always-location and motion. If the
    upload sends an ITMS-90683 email asking for those purpose strings, restore
    them with honest wording.
  - Plain sign-out keeps the capture queue, so offline saves can upload into
    whichever account signs in next. Delete account already clears the queue.
  - An asset upload racing an account delete can leave a file on disk with no
    row. The upload path inserts the row before writing the file.
  - Re-signing in with the same Clerk identity before the `delete_clerk_user`
    job runs creates a fresh, empty account. That account survives after the
    job deletes the identity.
- Jev phase 5 (write-up). Phase 4 Drift scoring + Phase 3 Lens re-rank are on
  main; thresholds stay provisional.
- Instant-search follow-up: Enter still navigates, so committing a live query
  pays the `(app)/loading.tsx` skeleton even though the results are already on
  screen. Keeping the overlay alive across that navigation means hoisting it out
  of the page's Suspense boundary, or shallow `history.pushState` with
  hand-rolled back/forward semantics — neither is worth it until the skeleton
  actually annoys someone.
- Mobile offline photo queue follow-ups (PR #44): verify iOS Part B end-to-end
  on a fresh dev build (extension→app manifest round-trip; foreground drain
  lands the image in Library); add direct unit tests for `queueFileExists`
  catch path + `asset-store` `deleteQueueFile` negative path; RN component test
  for `capture.tsx` offline status branch
- Reel places Phase 3 leftover: MCP `item_places` tool
- Mobile overdrive follow-ups (PR #46): on-device pass — confirm the floating
  Liquid Glass tab bar doesn't obscure the last Library/Feed/Desk row (add
  bottom content inset if react-native-screens doesn't auto-adjust); verify
  Android tab icons + reduce-motion morph skip; consider a true image-hero morph
  (fly the lead image + match the 4:3 detail hero height, vs today's gradient
  cross-fade)
- Mobile notification rollout checks (need a fresh dev build — `expo-notifications`
  is a native module): confirm iOS system prompt fires exactly once and denial
  behaves as expected; verify Android channel produces a non-silent notification;
  confirm `getExpoPushTokenAsync` returns a live token against the real EAS project;
  verify a real push tap routes correctly in foreground, background, and killed
  states including the cold-start path; confirm the offline-drain local notification
  actually displays.
- Mobile push-device error messaging: 409 from `POST /push-devices` (device
  already registered to another account) collapses to generic "check your
  connection" error in `apps/mobile/app/(tabs)/settings.tsx` — needs explicit
  conflict messaging.
- Mobile sign-out device handover: unregister-on-sign-out is best-effort; offline
  sign-out, unreachable instance, or crash mid-flight leaves the push-device row
  owned by the previous account, causing next account's registration to 409 with
  no self-service recovery — needs server-side reaper or explicit "claim this
  device" flow.
- Place removal follow-ups: no removal affordance on the aggregate `/places`
  map page (web or mobile) — only item detail. A removed place is a plain row
  delete, so a future re-enrich/re-extract trigger may re-derive it (extraction
  is non-deterministic, so not reliably the same row) — would need a per-item
  suppression list the job filters against. Neither client's optimistic-removal
  path is unit-tested: `apps/web` vitest is node-only over `lib/`, and mobile
  jest only matches `.ts`, so component tests would need a new stack
  (jsdom + testing-library) — maintainer call, not a defect
- Places map follow-ups: note OSM tile runtime dep in self-hosting docs;
  clustering polish — keyboard-accessible web cluster markers (currently
  pointer-only), and (optional) truer mobile zoom mapping using viewport width
  instead of `longitudeDelta` alone
- Android follow-ups: Play Console internal-testing track (auto-updates vs
  the current sideloaded APK), Android adaptive icon, add Play App Signing
  SHA-1 to the Maps key restriction if we ship via Play
- Notifications follow-ups: per-item reminders (`remind me about this save`) —
  deliberately scoped out, needs a spec/table/item-detail UI; `notifyDailyCap` has
  no empty-string escape hatch (integer field), no clear-to-default path;
  notification-substrate polish: `Expo.Receipts` doc promises partial success
  (failed chunk still returns earlier chunks) but caller (`check_receipts`)
  discards the map on error; separately, `ListRecentTickets` `LIMIT 5000`
  without `ORDER BY` makes reconciliation arbitrary above 5000 tickets/hour —
  add `ORDER BY sent_at`.
- Dock follow-ups: Win/Linux tab grab (no AppleScript equivalent — would need
  per-browser platform work or a bridge through the extension); unify the two
  HTTP paths to `POST /api/items` (Rust reqwest at 15s, TS plugin-http at 12s)
  behind one Rust `save_item` command so the queue cannot be bypassed — that
  unification is also the natural place to add the duplicate-recovery guard
  mobile already has (`apps/mobile/app/(tabs)/capture.tsx` checks, after a
  status-0 failure, whether that exact URL was created since the attempt
  began before enqueueing; the dock enqueues unconditionally, and the API
  doesn't dedupe on create, so a POST that times out after the server
  committed produces a duplicate when the queue retries — needs an extra GET
  plus a decision about note saves, so not done here); verify the remaining
  seven newly-added browser bundle ids against real installs (Safari
  Technology Preview, Orion, Vivaldi, Opera, Chrome Beta/Dev/Canary — the
  original five have been in production use since the first dock release;
  Chromium's bundle id was additionally confirmed by direct lookup)
- **Dock: three pre-existing bugs found by running the app on 2026-08-13, all
  shipped in 0.3.0 and none from the offline-queue work.** Recorded because the
  shape of them recurs:
  - **`core:default` grants no mutating window command.** `core:window`'s default
    permission set is 28 read-only commands, so `start_dragging`, `hide`, `show`,
    and `set_focus` each needed granting by name. Consequence: the panel could
    never be dragged (broken since the initial public release) and never hid
    itself — `hide` has five call sites, including Esc, and none worked. These
    fail with **no Rust-side trace at all**: the ACL rejection goes to the webview
    console, so the only symptom is "the button does nothing". A test in `lib.rs`
    now asserts all four by name. **Any new `getCurrentWindow().<verb>()` call
    needs a matching permission — check before assuming it works.**
  - **keyring 3.x cannot persist on macOS 26.** `set_password` returns `Ok` and
    nothing lands in any keychain API. Fixed by bumping to keyring 4 (the `v1`
    feature keeps the API identical). Worth re-testing persistence after any
    future macOS major upgrade.
- Dock queue polish, all deliberately deferred from the 2026-08-12 pass and none
  urgent — a whole-branch review found and triaged each:
  - **`lib.rs`'s `open_item` logs a `tauri_plugin_opener::Error` whose `Display`
    interpolates the URL** (`ForbiddenUrl { url, .. }`), i.e. `{instance_url}/item/{id}`.
    Harmless while it was debug-only, but that pass turned release logging **on**,
    so a self-hosted instance hostname can now reach a user's log file. No token
    or body, so not a constraint breach — still worth making content-free.
  - A revoked token now sets `lastError` on the stalled entry, but `PendingStrip`
    only renders `lastError` when the strip is **expanded**, and `attempts` is
    deliberately not bumped (so `stuck` stays false). A user who never clicks the
    chevron sees a plain gold "N saves waiting to sync" indefinitely. Surfacing
    it on the collapsed row would finish the job.
  - At the 100-entry cap, `enqueue_and_notify` reports "N pending" while cap
    eviction has just silently dropped the oldest capture. Mirrors mobile by
    design, but it is the last capture-loss path on the Rust side.
  - `build_menu` calls `settings_get()` on every tray rebuild purely to test a
    boolean, materialising and discarding the keychain token each time — and the
    rebuild now runs on every panel focus. A `settings_configured()` that reads
    only the URL entry would be faster and better secret hygiene.
  - `insert()` hardcodes `persisted: true` and is correct only because `enqueue`
    overwrites it; a pessimistic `false` default would fail safe, at the cost of
    flipping four test assertions.
  - `spawn_persister` has no force-flush on quit, so quitting within 500 ms of a
    move loses that geometry (reverts to the previously saved position).
    `write_saved` also uses a bare `let _ = fs::write`, so disk errors are silent
    — unlike `queue.rs`, which logs and writes atomically.
  - `subscribeQueue`'s effect can run its cleanup before the listen promise
    resolves, leaving the listener attached. It matches three pre-existing
    effects in `Panel.tsx`; harden all four together or none.
  - Pre-existing: `lib.rs`'s `shortcuts.json` parse warning interpolates `{e}`
    (no secret in that file), and a keyring error string is surfaced raw in a
    user-facing notification.
- `repo` card type: the reserved-first-segment denylist in
  `apps/api/internal/enrich/classify.go` (and its SQL twin in migration 0021)
  is not exhaustive by construction. When a forge adds a reserved route, URLs
  under it misclassify as repos until someone notices. Revisit if it bites more
  than once; the alternative (repo-root-only matching) was rejected in
  `docs/superpowers/specs/20260801-repo-card-type-design.md` because it splits
  one project's saves across two card types.
- Mobile card kinds are still hand-written: `apps/mobile/lib/theme.ts` declares
  its own `CardKind` union rather than deriving it from the contract, so it can
  drift from `openapi.yaml` the way web's chips could. Complete as of
  2026-08-03 (all ten kinds present in `lib/cards.ts` labels + `KNOWN_KINDS`);
  worth the same treatment web just got if it ever bites.
- Pagination follow-ups: search + Lens results are still capped at 50 fused RRF
  matches and would need a cursor over a materialised fused ranking; `/desk` has
  no limit or cursor at all; `ItemPage` carries no `total`, so the Mind's
  masthead says "50+ gatherings" and mobile's grouped headers drop their counts
  while more pages remain — a true total needs a `COUNT(*)` per request or a
  count endpoint. Revisit the Mind's masonry (JS-distributed fixed columns, no
  seam) only if the per-page seam proves annoying against a real 50-card page.

## Done (recent)
- **Launch and feature videos (2026-12-08).** `marketing/videos/` is a
  HyperFrames project (CLI pinned to 0.10.22), outside the pnpm workspace and
  CI. One folder per video; `npm run new -- <name> [portrait|square]` scaffolds
  one. `launch-teaser/` is a silent 22 s 1920×1080 cut. Still to do: a music
  bed, and a re-render once `apps/web/public/marketing/*.jpg` are retaken.
- **Deployed to prod 2026-12-05 — App Store readiness (PR #75) and Jev Phases
  2 to 4 (PRs #72 to #74).** api rebuilt first (migrations 0024 to 0026 ran on
  boot), then web, then `cloudflared` restarted. The first web build failed
  and an identical rerun passed, so it was transient (likely the build-time
  Google Fonts fetch). Verified: public routes 200, app routes 307, `/privacy`
  shows the deletion section, the api binary contains `delete_clerk_user`
  (negative control 0), and the api container sees `CLERK_SECRET_KEY`.
  Startup logged a `users_clerk_user_id_key` duplicate on a new user's first
  two parallel requests; fixed by PR #77.
- **Jev Phase 0 client (2026-09-22, PR #70).** Hand-rolled
  `apps/api/internal/jev`: `POST /v1/systemone`, question set and provisional
  thresholds in `questions.go`. Not wired into ingest, search, or Drift. Saves
  still return before any model call.
- Older entries were pruned on 2026-12-07; read them with
  `git log -p -- TODO.md`.
