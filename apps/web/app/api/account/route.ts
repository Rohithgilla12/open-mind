import { NextResponse } from "next/server";
import { apiFetch } from "../../../lib/api";

export async function DELETE(req: Request) {
  try {
    const res = await apiFetch("/account", { method: "DELETE" }, req);
    if (res.status === 204) return new NextResponse(null, { status: 204 });
    return new NextResponse(await res.text(), {
      status: res.status,
      headers: { "content-type": "application/json" },
    });
  } catch (err) {
    console.error("account DELETE proxy failed", { err });
    return NextResponse.json({ error: "could not reach API" }, { status: 502 });
  }
}
