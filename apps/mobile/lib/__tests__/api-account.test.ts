import { deleteAccount } from "../api";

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
