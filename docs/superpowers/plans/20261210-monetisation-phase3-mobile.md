# Openmind Pro, phase 3 (mobile) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** The Expo app can show the plan, sell Openmind Pro through the App Store and Play, restore it, and show held saves, while staying invisible on self-hosted instances.

**Architecture:** The server's `/account.plan` stays the only source of truth for what the user has. The RevenueCat SDK is used only to buy and restore. After either, the app calls `POST /api/billing/sync` and writes the returned plan into the `["account"]` query. The SDK is configured lazily with `appUserID = account.id`, never anonymously.

**Tech Stack:** Expo SDK 57, React Native 0.86.3, `react-native-purchases` and `react-native-purchases-ui` 11.1.1 (12.x needs RN 0.88), TanStack Query 5, Jest with jest-expo.

**Spec:** `docs/superpowers/specs/20261210-monetisation-revenuecat-design.md` (Clients → Mobile)

## Global Constraints

- RevenueCat public keys come from `EXPO_PUBLIC_REVENUECAT_IOS_KEY` and `EXPO_PUBLIC_REVENUECAT_ANDROID_KEY`, read statically so Expo inlines them. Unset means no purchase UI.
- Plan tier `unlimited` (billing off, self-hosted) shows no billing UI anywhere and never configures the SDK.
- No link or mention of web checkout anywhere in the mobile app (App Store and Play anti-steering rules).
- Paywall surfaces carry a Restore Purchases action and links to `/terms` and `/privacy` on the instance.
- Prices are never hard-coded in the app. The RevenueCat paywall shows store prices.
- Allowance is 200 AI saves on free (from `plan.aiAllowance`, not a constant).

## Review Focus

1. Purchase succeeds but `/billing/sync` fails (offline or 502): the user must see that the purchase went through and the plan will update, not an error that invites a second purchase.
2. Account switch on one install (save() with new credentials, or sign-out then sign-in as someone else): RevenueCat must be re-identified, or a purchase lands on the previous account.
3. Comp users must never see Upgrade, and Pro users must never see the paywall from the held banner.
4. A build without RevenueCat keys pointed at a billing-on instance: shows the plan read-only, with no Upgrade button that would crash.
5. The SDK's `logOut()` throws for an anonymous user; sign-out must never fail because of it.

---

### Task 1: account API and web proxy

**Files:** Modify `apps/mobile/lib/api.ts`, `apps/web/app/api/account/route.ts`. Test `apps/mobile/lib/__tests__/api-account.test.ts`.

**Produces:** `type AccountPlan`, `type Account = { id: string; plan: AccountPlan }`, `getAccount(override?): Promise<Account>` (throws `ApiError`, status 0 offline), `syncBilling(override?): Promise<{ ok: true; plan: AccountPlan } | { ok: false; status: number }>`. Web gains `GET /api/account`, a pass-through like DELETE.

- [ ] Tests: GET to `/api/account` with Bearer; 200 parses `{id, plan}`; 401 throws ApiError(401); network failure throws ApiError(0). `syncBilling` POSTs `/api/billing/sync`; 200 returns plan; 502 returns `{ok:false,status:502}`; offline returns status 0.
- [ ] Implement, run `npx jest lib/__tests__/api-account.test.ts`.

### Task 2: plan view logic

**Files:** Create `apps/mobile/lib/plan.ts`, test `apps/mobile/lib/__tests__/plan.test.ts`.

**Produces:** `billingVisible(plan?)`, `canUpgrade(plan, hasStoreKey)` (free only), `heldLabel(n)` ("1 save waiting for Pro", "N saves waiting for Pro"), `allowanceLine(plan)` ("120 of 200 AI saves used"), `manageSubscriptionUrl(store, os)` (app_store → `https://apps.apple.com/account/subscriptions`, play_store → `https://play.google.com/store/account/subscriptions?package=fun.gilla.openmind`, otherwise null), `deleteWarning(plan, os)` (Pro only: deleting doesn't cancel the subscription).

- [ ] Table tests for each function across tiers free/pro/comp/unlimited, held 0/1/n, every store value.

### Task 3: purchases wrapper

**Files:** Create `apps/mobile/lib/purchases.ts`, test `apps/mobile/lib/__tests__/purchases.test.ts` (mocks both SDK modules). Add dependencies.

**Produces:** `storeKey(os?)`, `identify(appUserID): Promise<boolean>` (configure once with the id; `logIn` when the id differs; false when no key), `forget(): Promise<void>` (logOut only when configured and not anonymous; never throws), `showPaywall(): Promise<"purchased"|"restored"|"cancelled"|"failed"|"unavailable">`, `restore(): Promise<"restored"|"nothing"|"failed"|"unavailable">` (restored means the `pro` entitlement is active afterwards).

- [ ] Tests: first identify configures with appUserID; second with same id is a no-op; different id calls logIn; no key returns false without configure; forget skips anonymous and swallows errors; paywall result mapping; restore maps entitlement presence.

### Task 4: wiring

**Files:** `lib/query.tsx` (`queryKeys.account`), create `lib/account.tsx` (`useAccount()`, `usePlanActions()`), `lib/settings-context.tsx` (call `forget()` on sign-out, account switch, and delete), `app/_layout.tsx` (`<PurchasesGate />` identifies once the account loads with a billable tier), `app.json` (privacy manifest: PurchaseHistory).

`usePlanActions()` returns `{ upgrade, restorePurchases, busy, message }`. After `purchased`/`restored` it calls `syncBilling`; on success writes the plan into the account query and invalidates items; on failure sets the message "Purchase complete. Your plan will update in a minute."

### Task 5: UI

**Files:** create `components/PlanCard.tsx`; modify `app/(tabs)/settings.tsx` (Plan section above Notifications, delete-alert warning), `app/(tabs)/index.tsx` (held banner under the subtitle, opens paywall only when `canUpgrade`), `components/ItemCard.tsx` (`WAITING FOR PRO` label for `held`), `app/item/[id].tsx` (held message).

- [ ] `npm run typecheck`, `npm test`, web `pnpm test` and `tsc`.

### Task 6: docs

`TODO.md` (phase 3 done in code; store setup and builds remain), `docs/self-hosting.md` and `.env.example` (mobile keys), `apps/web/lib/architecture.ts` if it lists mobile dependencies.
