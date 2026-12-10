import type { AccountPlan } from "../api";
import {
  allowanceLine,
  billingVisible,
  canUpgrade,
  deleteWarning,
  heldLabel,
  manageSubscriptionUrl,
  renewalLine,
} from "../plan";

const free: AccountPlan = { tier: "free", aiAllowance: 200, aiUsed: 120, held: 0, store: "" };
const pro: AccountPlan = { tier: "pro", aiUsed: 340, held: 0, store: "app_store", expiresAt: "2027-01-10T00:00:00Z" };
const comp: AccountPlan = { tier: "comp", aiUsed: 500, held: 0, store: "" };
const unlimited: AccountPlan = { tier: "unlimited", aiUsed: 0, held: 0 };

describe("billingVisible", () => {
  it.each([
    [free, true],
    [pro, true],
    [comp, true],
    [unlimited, false],
    [undefined, false],
  ])("%j → %s", (plan, expected) => {
    expect(billingVisible(plan)).toBe(expected);
  });
});

describe("canUpgrade", () => {
  it("is true only on free with a store key", () => {
    expect(canUpgrade(free, true)).toBe(true);
    expect(canUpgrade(free, false)).toBe(false);
    expect(canUpgrade(pro, true)).toBe(false);
    expect(canUpgrade(comp, true)).toBe(false);
    expect(canUpgrade(unlimited, true)).toBe(false);
    expect(canUpgrade(undefined, true)).toBe(false);
  });
});

describe("heldLabel", () => {
  it.each([
    [0, null],
    [1, "1 save waiting for Pro"],
    [12, "12 saves waiting for Pro"],
  ])("%i → %s", (n, expected) => {
    expect(heldLabel(n)).toBe(expected);
  });
});

describe("allowanceLine", () => {
  it("counts used against the allowance on free", () => {
    expect(allowanceLine(free)).toBe("120 of 200 AI saves used");
  });

  it("caps the used figure at the allowance", () => {
    expect(allowanceLine({ ...free, aiUsed: 230 })).toBe("200 of 200 AI saves used");
  });

  it("is empty on plans without an allowance", () => {
    expect(allowanceLine(pro)).toBeNull();
    expect(allowanceLine(comp)).toBeNull();
  });
});

describe("manageSubscriptionUrl", () => {
  it.each([
    ["app_store", "ios", "https://apps.apple.com/account/subscriptions"],
    ["app_store", "android", "https://apps.apple.com/account/subscriptions"],
    ["play_store", "android", "https://play.google.com/store/account/subscriptions?package=fun.gilla.openmind"],
    ["rc_billing", "ios", null],
    ["", "ios", null],
    [undefined, "android", null],
  ] as const)("%s on %s → %s", (store, os, expected) => {
    expect(manageSubscriptionUrl(store, os)).toBe(expected);
  });
});

describe("deleteWarning", () => {
  it("warns Pro subscribers that deleting doesn't cancel the store subscription", () => {
    expect(deleteWarning(pro)).toMatch(/doesn't cancel/);
    expect(deleteWarning({ ...pro, store: "play_store" })).toMatch(/Google Play/);
    expect(deleteWarning(pro)).toMatch(/App Store/);
  });

  it("says nothing for everyone else", () => {
    expect(deleteWarning(free)).toBeNull();
    expect(deleteWarning(comp)).toBeNull();
    expect(deleteWarning(unlimited)).toBeNull();
    expect(deleteWarning(undefined)).toBeNull();
  });
});

describe("renewalLine", () => {
  it("names the date Pro renews or ends", () => {
    expect(renewalLine(pro)).toBe("Renews or ends on 10 January 2027.");
  });

  it("says Pro is for good when there is no expiry", () => {
    expect(renewalLine({ ...pro, expiresAt: null })).toBe("Yours for good.");
  });

  it("is empty for plans that don't renew", () => {
    expect(renewalLine(free)).toBeNull();
    expect(renewalLine(comp)).toBeNull();
  });
});
