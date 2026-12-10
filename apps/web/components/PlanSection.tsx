import { tokens } from "@openmind/ui";
import type { CSSProperties } from "react";
import type { Account } from "../lib/types";
import { BillingReturn } from "./BillingReturn";

const { color, font } = tokens;

type Plan = Account["plan"];

/** Where each store lets a subscriber change or cancel. */
const MANAGE_URL: Record<string, string> = {
  app_store: "https://apps.apple.com/account/subscriptions",
  play_store: "https://play.google.com/store/account/subscriptions",
};

/**
 * The Plan card at the top of Settings. Renders nothing when billing is off on
 * this server (self-hosted, or the hosted instance before switch-on), because
 * the API then reports every account as "unlimited".
 *
 * Upgrading on the web goes through a RevenueCat Web Purchase Link
 * (RC_WEB_PURCHASE_URL) with the account id appended, so the purchase lands on
 * this account. Its success redirect should point back at
 * /settings/devices?upgraded=1, which BillingReturn uses to sync the plan.
 */
export function PlanSection({ account }: { account: Account | null }) {
  if (!account || account.plan.tier === "unlimited") return null;
  const purchaseURL = webPurchaseURL(account.id);
  return (
    <section style={card} aria-labelledby="plan-title">
      <BillingReturn />
      <h2 id="plan-title" style={title}>
        {account.plan.tier === "free" ? "Free plan" : "Openmind Pro"}
      </h2>
      <PlanBody plan={account.plan} purchaseURL={purchaseURL} />
    </section>
  );
}

function PlanBody({ plan, purchaseURL }: { plan: Plan; purchaseURL: string | null }) {
  if (plan.tier === "comp") {
    return <p style={body}>Pro is on the house for early accounts. Thank you for being here first.</p>;
  }
  if (plan.tier === "pro") {
    const manage = plan.store ? MANAGE_URL[plan.store] : undefined;
    return (
      <>
        <p style={body}>
          AI on every save, with no limit.
          {plan.expiresAt ? ` Renews or ends on ${formatDate(plan.expiresAt)}.` : " Yours for life."}
        </p>
        {plan.store === "rc_billing" ? (
          <p style={body}>To change or cancel, use the customer portal link in any receipt email.</p>
        ) : manage ? (
          <a href={manage} target="_blank" rel="noreferrer" style={{ ...linkButton, marginTop: 14 }}>
            Manage subscription ↗
          </a>
        ) : null}
      </>
    );
  }

  const allowance = plan.aiAllowance ?? 0;
  const used = Math.min(plan.aiUsed, allowance);
  const pct = allowance > 0 ? Math.round((used / allowance) * 100) : 0;
  return (
    <>
      <p style={body}>
        AI summaries, tags, and search by meaning on your first {allowance} saves. Past that, saves
        are still kept, and wait for Pro.
      </p>
      <div
        role="meter"
        aria-label="AI allowance used"
        aria-valuemin={0}
        aria-valuemax={allowance}
        aria-valuenow={used}
        style={meterTrack}
      >
        <div style={{ ...meterFill, width: `${pct}%` }} />
      </div>
      <p style={meta}>
        {used} of {allowance} used
        {plan.held > 0 ? ` · ${plan.held} ${plan.held === 1 ? "save" : "saves"} waiting for Pro` : ""}
      </p>
      {purchaseURL ? (
        <a href={purchaseURL} style={{ ...primaryButton, marginTop: 16 }}>
          Upgrade to Pro · $4.99/month or $39.99/year
        </a>
      ) : (
        <p style={body}>Upgrading from the web opens soon.</p>
      )}
    </>
  );
}

function webPurchaseURL(accountID: string): string | null {
  const base = process.env.RC_WEB_PURCHASE_URL;
  if (!base) return null;
  return `${base.replace(/\/+$/, "")}/${encodeURIComponent(accountID)}`;
}

function formatDate(iso: string): string {
  return new Date(iso).toLocaleDateString("en-GB", { day: "numeric", month: "long", year: "numeric" });
}

const card: CSSProperties = {
  background: color.cardSurface,
  border: `1px solid ${color.hairline}`,
  borderTop: `2px solid ${color.cobalt}`,
  borderRadius: 12,
  padding: "20px 22px",
  marginBottom: 24,
  maxWidth: 720,
  boxSizing: "border-box",
};

const title: CSSProperties = {
  fontFamily: font.sans,
  fontSize: 13,
  fontWeight: 600,
  color: color.cobalt,
  margin: 0,
};

const body: CSSProperties = {
  fontFamily: font.sans,
  fontSize: 13.5,
  lineHeight: 1.55,
  color: color.inkMuted,
  margin: "8px 0 0",
};

const meta: CSSProperties = {
  fontFamily: font.mono,
  fontSize: 12,
  color: color.inkFaintAlt,
  margin: "8px 0 0",
};

const meterTrack: CSSProperties = {
  height: 6,
  borderRadius: 3,
  background: color.hairline,
  marginTop: 14,
  overflow: "hidden",
};

const meterFill: CSSProperties = {
  height: "100%",
  borderRadius: 3,
  background: color.cobalt,
};

const primaryButton: CSSProperties = {
  display: "inline-block",
  background: color.cobalt,
  color: color.paper,
  fontFamily: font.sans,
  fontSize: 13,
  fontWeight: 600,
  padding: "11px 16px",
  borderRadius: 10,
  textDecoration: "none",
};

const linkButton: CSSProperties = {
  display: "inline-block",
  color: color.cobalt,
  fontFamily: font.sans,
  fontSize: 13,
  fontWeight: 600,
  textDecoration: "none",
};
