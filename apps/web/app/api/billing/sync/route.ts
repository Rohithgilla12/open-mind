import { NextResponse } from "next/server";
import { apiFetch } from "../../../../lib/api";

// Refreshes the caller's plan from RevenueCat. Mobile calls it right after a
// purchase or restore; the web settings page calls it on return from checkout.
export async function POST(req: Request) {
  try {
    const res = await apiFetch("/billing/sync", { method: "POST" }, req);
    return new NextResponse(await res.text(), {
      status: res.status,
      headers: { "content-type": "application/json" },
    });
  } catch (err) {
    console.error("billing sync proxy failed", { err });
    return NextResponse.json({ error: "could not reach API" }, { status: 502 });
  }
}
