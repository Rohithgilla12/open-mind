// The only module that talks to the RevenueCat SDK. It buys and restores;
// it never decides what the user has. After a purchase the caller asks the
// server (/billing/sync), whose AccountPlan is the source of truth.
//
// The SDK is configured lazily with the server's user id as the app user ID,
// so RevenueCat never creates an anonymous customer for this app. Every
// function here swallows SDK errors: a store hiccup must never break sign-in,
// sign-out, or the settings screen.
import { Platform } from "react-native";
import Purchases from "react-native-purchases";
import RevenueCatUI, { PAYWALL_RESULT } from "react-native-purchases-ui";

const ENTITLEMENT = "pro";

export type PaywallOutcome = "purchased" | "restored" | "cancelled" | "failed" | "unavailable";
export type RestoreOutcome = "restored" | "nothing" | "failed" | "unavailable";

type StoreKeys = { ios?: string; android?: string };

// Read statically so Expo inlines them at build time. Public keys by design.
const BUILD_KEYS: StoreKeys = {
  ios: process.env.EXPO_PUBLIC_REVENUECAT_IOS_KEY,
  android: process.env.EXPO_PUBLIC_REVENUECAT_ANDROID_KEY,
};

/** This build's public RevenueCat key for the platform, or null when none was baked in. */
export function storeKey(os: string = Platform.OS, keys: StoreKeys = BUILD_KEYS): string | null {
  const key = os === "ios" ? keys.ios : os === "android" ? keys.android : undefined;
  return key ? key : null;
}

/** Point the SDK at this account. True when purchases are usable afterwards. */
export async function identify(
  appUserID: string,
  apiKey: string | null = storeKey(),
): Promise<boolean> {
  if (!apiKey) return false;
  try {
    if (!(await Purchases.isConfigured())) {
      Purchases.configure({ apiKey, appUserID });
    } else if ((await Purchases.getAppUserID()) !== appUserID) {
      await Purchases.logIn(appUserID);
    }
    return true;
  } catch (err) {
    console.error("RevenueCat identify failed", err);
    return false;
  }
}

/** Detach the SDK from the outgoing account on sign-out, switch, or deletion. */
export async function forget(): Promise<void> {
  try {
    if (!(await Purchases.isConfigured())) return;
    if (await Purchases.isAnonymous()) return;
    await Purchases.logOut();
  } catch (err) {
    console.error("RevenueCat logOut failed", err);
  }
}

/** Present the current offering's RevenueCat paywall. */
export async function showPaywall(): Promise<PaywallOutcome> {
  try {
    if (!(await Purchases.isConfigured())) return "unavailable";
    switch (await RevenueCatUI.presentPaywall()) {
      case PAYWALL_RESULT.PURCHASED:
        return "purchased";
      case PAYWALL_RESULT.RESTORED:
        return "restored";
      case PAYWALL_RESULT.CANCELLED:
        return "cancelled";
      default:
        return "failed";
    }
  } catch (err) {
    console.error("RevenueCat paywall failed", err);
    return "failed";
  }
}

/** Restore store purchases onto the current account (Apple requires the button). */
export async function restore(): Promise<RestoreOutcome> {
  try {
    if (!(await Purchases.isConfigured())) return "unavailable";
    const info = await Purchases.restorePurchases();
    return info.entitlements.active[ENTITLEMENT] ? "restored" : "nothing";
  } catch (err) {
    console.error("RevenueCat restore failed", err);
    return "failed";
  }
}
