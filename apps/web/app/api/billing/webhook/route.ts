import { NextResponse } from "next/server";

const API_URL = process.env.API_URL ?? "http://localhost:8080";

// Public pass-through for RevenueCat's webhook (the API is never exposed
// directly). The Authorization header is RevenueCat's shared secret, not a
// user session, so it is forwarded untouched rather than through apiFetch,
// which would swap it for the session token. The caller's IP is forwarded so
// the API's webhook rate bucket sees RevenueCat, not the web container.
export async function POST(req: Request) {
  const headers = new Headers({ "content-type": "application/json" });
  const authorization = req.headers.get("authorization");
  if (authorization) headers.set("authorization", authorization);
  const xff = req.headers.get("x-forwarded-for");
  if (xff) headers.set("x-forwarded-for", xff);
  try {
    const res = await fetch(`${API_URL}/billing/webhook`, {
      method: "POST",
      headers,
      body: await req.text(),
      cache: "no-store",
    });
    return new NextResponse(await res.text(), {
      status: res.status,
      headers: { "content-type": "application/json" },
    });
  } catch (err) {
    console.error("billing webhook proxy failed", { err });
    return NextResponse.json({ error: "could not reach API" }, { status: 502 });
  }
}
