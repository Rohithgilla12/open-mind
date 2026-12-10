// What the app shows for a plan. The server's AccountPlan is the only source
// of truth; nothing here reads RevenueCat. Kept free of React and native
// modules so it's tested under plain Jest.
import type { AccountPlan } from "./api";

const ANDROID_PACKAGE = "fun.gilla.openmind";

/** False on self-hosted instances (billing off) and before the plan loads. */
export function billingVisible(plan: AccountPlan | undefined): boolean {
  return !!plan && plan.tier !== "unlimited";
}

/** Upgrade needs a free plan and a RevenueCat key baked into this build. */
export function canUpgrade(plan: AccountPlan | undefined, hasStoreKey: boolean): boolean {
  return hasStoreKey && plan?.tier === "free";
}

export function heldLabel(held: number): string | null {
  if (held <= 0) return null;
  return `${held} ${held === 1 ? "save" : "saves"} waiting for Pro`;
}

export function allowanceLine(plan: AccountPlan): string | null {
  if (plan.tier !== "free" || plan.aiAllowance == null) return null;
  const used = Math.min(plan.aiUsed, plan.aiAllowance);
  return `${used} of ${plan.aiAllowance} AI saves used`;
}

export function renewalLine(plan: AccountPlan): string | null {
  if (plan.tier !== "pro") return null;
  if (!plan.expiresAt) return "Yours for good.";
  const date = new Date(plan.expiresAt).toLocaleDateString("en-GB", {
    day: "numeric",
    month: "long",
    year: "numeric",
    timeZone: "UTC",
  });
  return `Renews or ends on ${date}.`;
}

/** Where to cancel or change a store subscription; null when the app can't link to it. */
export function manageSubscriptionUrl(
  store: string | undefined,
  os: "ios" | "android",
): string | null {
  switch (store) {
    case "app_store":
      return "https://apps.apple.com/account/subscriptions";
    case "play_store":
      return os === "android"
        ? `https://play.google.com/store/account/subscriptions?package=${ANDROID_PACKAGE}`
        : null;
    default:
      return null;
  }
}

/** Extra text for the delete-account confirmation. Only Pro is billed by a store. */
export function deleteWarning(plan: AccountPlan | undefined): string | null {
  if (plan?.tier !== "pro") return null;
  const where =
    plan.store === "app_store"
      ? " Cancel it in the App Store first."
      : plan.store === "play_store"
        ? " Cancel it in Google Play first."
        : plan.store === "rc_billing"
          ? " Cancel it from the link in your receipt email first."
          : "";
  return `Deleting your account doesn't cancel your Openmind Pro subscription.${where}`;
}
