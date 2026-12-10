import Purchases from "react-native-purchases";
import RevenueCatUI from "react-native-purchases-ui";
import { forget, identify, restore, showPaywall, storeKey } from "../purchases";

jest.mock("react-native-purchases", () => ({
  __esModule: true,
  default: {
    isConfigured: jest.fn(),
    configure: jest.fn(),
    getAppUserID: jest.fn(),
    logIn: jest.fn(),
    logOut: jest.fn(),
    isAnonymous: jest.fn(),
    restorePurchases: jest.fn(),
  },
}));

jest.mock("react-native-purchases-ui", () => ({
  __esModule: true,
  default: { presentPaywall: jest.fn() },
  PAYWALL_RESULT: {
    NOT_PRESENTED: "NOT_PRESENTED",
    ERROR: "ERROR",
    CANCELLED: "CANCELLED",
    PURCHASED: "PURCHASED",
    RESTORED: "RESTORED",
  },
}));

const sdk = Purchases as unknown as Record<string, jest.Mock>;
const ui = RevenueCatUI as unknown as Record<string, jest.Mock>;

const keys = { ios: "appl_test", android: "goog_test" };

beforeEach(() => {
  jest.resetAllMocks();
  jest.spyOn(console, "error").mockImplementation(() => {});
});

afterEach(() => {
  jest.restoreAllMocks();
});

describe("storeKey", () => {
  it("picks the key for the platform", () => {
    expect(storeKey("ios", keys)).toBe("appl_test");
    expect(storeKey("android", keys)).toBe("goog_test");
    expect(storeKey("web", keys)).toBeNull();
  });

  it("is null when the build has no key", () => {
    expect(storeKey("ios", { ios: "", android: "goog_test" })).toBeNull();
    expect(storeKey("android", {})).toBeNull();
  });
});

describe("identify", () => {
  it("configures the SDK with the account id the first time", async () => {
    sdk.isConfigured.mockResolvedValue(false);

    await expect(identify("u-1", "appl_test")).resolves.toBe(true);

    expect(sdk.configure).toHaveBeenCalledWith({ apiKey: "appl_test", appUserID: "u-1" });
    expect(sdk.logIn).not.toHaveBeenCalled();
  });

  it("does nothing when already identified as that account", async () => {
    sdk.isConfigured.mockResolvedValue(true);
    sdk.getAppUserID.mockResolvedValue("u-1");

    await expect(identify("u-1", "appl_test")).resolves.toBe(true);

    expect(sdk.configure).not.toHaveBeenCalled();
    expect(sdk.logIn).not.toHaveBeenCalled();
  });

  it("logs in as the new account after an account switch", async () => {
    sdk.isConfigured.mockResolvedValue(true);
    sdk.getAppUserID.mockResolvedValue("u-1");
    sdk.logIn.mockResolvedValue({ created: false });

    await expect(identify("u-2", "appl_test")).resolves.toBe(true);

    expect(sdk.logIn).toHaveBeenCalledWith("u-2");
    expect(sdk.configure).not.toHaveBeenCalled();
  });

  it("returns false without touching the SDK when the build has no key", async () => {
    await expect(identify("u-1", null)).resolves.toBe(false);

    expect(sdk.isConfigured).not.toHaveBeenCalled();
    expect(sdk.configure).not.toHaveBeenCalled();
  });

  it("returns false when the SDK throws", async () => {
    sdk.isConfigured.mockResolvedValue(true);
    sdk.getAppUserID.mockResolvedValue("u-1");
    sdk.logIn.mockRejectedValue(new Error("network"));

    await expect(identify("u-2", "appl_test")).resolves.toBe(false);
  });
});

describe("forget", () => {
  it("logs out an identified user", async () => {
    sdk.isConfigured.mockResolvedValue(true);
    sdk.isAnonymous.mockResolvedValue(false);

    await forget();

    expect(sdk.logOut).toHaveBeenCalled();
  });

  it("skips logOut for an anonymous user, which the SDK would reject", async () => {
    sdk.isConfigured.mockResolvedValue(true);
    sdk.isAnonymous.mockResolvedValue(true);

    await forget();

    expect(sdk.logOut).not.toHaveBeenCalled();
  });

  it("skips everything when the SDK was never configured", async () => {
    sdk.isConfigured.mockResolvedValue(false);

    await forget();

    expect(sdk.isAnonymous).not.toHaveBeenCalled();
    expect(sdk.logOut).not.toHaveBeenCalled();
  });

  it("never throws, so sign-out can't fail because of it", async () => {
    sdk.isConfigured.mockResolvedValue(true);
    sdk.isAnonymous.mockResolvedValue(false);
    sdk.logOut.mockRejectedValue(new Error("boom"));

    await expect(forget()).resolves.toBeUndefined();
  });
});

describe("showPaywall", () => {
  it.each([
    ["PURCHASED", "purchased"],
    ["RESTORED", "restored"],
    ["CANCELLED", "cancelled"],
    ["ERROR", "failed"],
    ["NOT_PRESENTED", "failed"],
  ])("maps %s to %s", async (result, expected) => {
    sdk.isConfigured.mockResolvedValue(true);
    ui.presentPaywall.mockResolvedValue(result);

    await expect(showPaywall()).resolves.toBe(expected);
  });

  it("is unavailable before the SDK is configured", async () => {
    sdk.isConfigured.mockResolvedValue(false);

    await expect(showPaywall()).resolves.toBe("unavailable");

    expect(ui.presentPaywall).not.toHaveBeenCalled();
  });

  it("reports failed when presenting throws", async () => {
    sdk.isConfigured.mockResolvedValue(true);
    ui.presentPaywall.mockRejectedValue(new Error("no offering"));

    await expect(showPaywall()).resolves.toBe("failed");
  });
});

describe("restore", () => {
  it("is restored when the pro entitlement comes back active", async () => {
    sdk.isConfigured.mockResolvedValue(true);
    sdk.restorePurchases.mockResolvedValue({ entitlements: { active: { pro: {} } } });

    await expect(restore()).resolves.toBe("restored");
  });

  it("is nothing when there was nothing to restore", async () => {
    sdk.isConfigured.mockResolvedValue(true);
    sdk.restorePurchases.mockResolvedValue({ entitlements: { active: {} } });

    await expect(restore()).resolves.toBe("nothing");
  });

  it("is failed when the store call throws", async () => {
    sdk.isConfigured.mockResolvedValue(true);
    sdk.restorePurchases.mockRejectedValue(new Error("store down"));

    await expect(restore()).resolves.toBe("failed");
  });

  it("is unavailable before the SDK is configured", async () => {
    sdk.isConfigured.mockResolvedValue(false);

    await expect(restore()).resolves.toBe("unavailable");
  });
});
