import { ApiError, deleteAccount, getAccount, syncBilling } from "../api";

const settings = { instanceUrl: "https://openmind.test", token: "omk_test" };

function respond(status: number, body?: unknown) {
  return jest.spyOn(global, "fetch" as never).mockResolvedValue({
    ok: status >= 200 && status < 300,
    status,
    json: async () => {
      if (body === undefined) throw new SyntaxError("Unexpected end of JSON input");
      return body;
    },
  } as never);
}

afterEach(() => {
  jest.restoreAllMocks();
});

describe("deleteAccount", () => {
  it("sends an authenticated DELETE to /api/account", async () => {
    const fetchMock = respond(204);

    await deleteAccount(settings);

    const [url, init] = fetchMock.mock.calls[0] as unknown as [string, RequestInit];
    expect(url).toBe("https://openmind.test/api/account");
    expect(init.method).toBe("DELETE");
    expect(init.headers).toEqual({ Authorization: "Bearer omk_test" });
  });

  it.each([
    [204, undefined, { kind: "deleted" }],
    [401, { error: "unauthorized" }, { kind: "unauthorized" }],
    [
      409,
      { error: "account deletion is unavailable on a single-user instance" },
      { kind: "unavailable", message: "account deletion is unavailable on a single-user instance" },
    ],
    [409, undefined, { kind: "unavailable", message: "This instance doesn't support deleting accounts." }],
    [500, { error: "boom" }, { kind: "failed", status: 500 }],
  ])("maps HTTP %i to its result", async (status, body, expected) => {
    respond(status, body);
    await expect(deleteAccount(settings)).resolves.toEqual(expected);
  });

  it("reports offline when the request never completes", async () => {
    jest
      .spyOn(global, "fetch" as never)
      .mockRejectedValue(new TypeError("Network request failed") as never);
    await expect(deleteAccount(settings)).resolves.toEqual({ kind: "offline" });
  });
});

const freePlan = { tier: "free", aiAllowance: 200, aiUsed: 120, held: 3, store: "" };

describe("getAccount", () => {
  it("sends an authenticated GET to /api/account and returns id and plan", async () => {
    const fetchMock = respond(200, { id: "u-1", email: "a@b.c", plan: freePlan });

    await expect(getAccount(settings)).resolves.toEqual({ id: "u-1", plan: freePlan });

    const [url, init] = fetchMock.mock.calls[0] as unknown as [string, RequestInit];
    expect(url).toBe("https://openmind.test/api/account");
    expect(init.method).toBe("GET");
    expect(init.headers).toEqual({ Authorization: "Bearer omk_test" });
  });

  it("throws an ApiError carrying the HTTP status", async () => {
    respond(401, { error: "unauthorized" });
    await expect(getAccount(settings)).rejects.toEqual(new ApiError(401));
  });

  it("throws ApiError(0) when the request never completes", async () => {
    jest
      .spyOn(global, "fetch" as never)
      .mockRejectedValue(new TypeError("Network request failed") as never);
    const err = await getAccount(settings).catch((e: unknown) => e);
    expect(err).toBeInstanceOf(ApiError);
    expect((err as ApiError).status).toBe(0);
  });
});

describe("syncBilling", () => {
  it("POSTs /api/billing/sync and returns the refreshed plan", async () => {
    const proPlan = { tier: "pro", aiUsed: 120, held: 0, store: "app_store", expiresAt: "2027-01-10T00:00:00Z" };
    const fetchMock = respond(200, proPlan);

    await expect(syncBilling(settings)).resolves.toEqual({ ok: true, plan: proPlan });

    const [url, init] = fetchMock.mock.calls[0] as unknown as [string, RequestInit];
    expect(url).toBe("https://openmind.test/api/billing/sync");
    expect(init.method).toBe("POST");
    expect(init.headers).toEqual({ Authorization: "Bearer omk_test" });
  });

  it("reports the status when RevenueCat is unreachable", async () => {
    respond(502, { error: "billing provider unavailable" });
    await expect(syncBilling(settings)).resolves.toEqual({ ok: false, status: 502 });
  });

  it("reports status 0 offline", async () => {
    jest
      .spyOn(global, "fetch" as never)
      .mockRejectedValue(new TypeError("Network request failed") as never);
    await expect(syncBilling(settings)).resolves.toEqual({ ok: false, status: 0 });
  });
});
