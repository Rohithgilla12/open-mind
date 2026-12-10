// Force expo's lazily-installed global `fetch` getter (installed by
// jest-expo's own preset setup, before this file runs) to resolve now, during
// this file's own setup phase. Left lazy, whichever test file first happens
// to touch `fetch` triggers a synchronous-looking chain into
// expo-modules-core (jest-expo's setup.js has its own
// "TODO: this is an invalid dependency chain" admission for this) that ends
// up logging asynchronously — late enough, once enough test files are in the
// run, to land after some other file's environment has already torn down.
// Jest then reports "Cannot log after tests are done" and fails the whole
// run even though every individual test passed. Resolving it here, up front,
// for every file, removes the race instead of chasing which file "won" it.
void globalThis.fetch;

// Global AsyncStorage mock for every test.
jest.mock("@react-native-async-storage/async-storage", () =>
  require("@react-native-async-storage/async-storage/jest/async-storage-mock"),
);

// The RevenueCat SDKs need their native modules. lib/purchases.ts is the only
// importer; its own test overrides these with richer mocks.
jest.mock("react-native-purchases", () => ({
  __esModule: true,
  default: {
    isConfigured: jest.fn(async () => false),
    configure: jest.fn(),
    getAppUserID: jest.fn(),
    logIn: jest.fn(),
    logOut: jest.fn(),
    isAnonymous: jest.fn(async () => true),
    restorePurchases: jest.fn(),
  },
}));
jest.mock("react-native-purchases-ui", () => ({
  __esModule: true,
  default: { presentPaywall: jest.fn() },
  PAYWALL_RESULT: {},
}));
