"use client";

import { usePathname, useRouter, useSearchParams } from "next/navigation";
import { useEffect, useRef } from "react";

/**
 * Runs once when RevenueCat's checkout redirects back with ?upgraded=1: asks
 * the API to re-read the plan from RevenueCat (so the page doesn't wait on the
 * webhook), drops the query flag, and re-renders the server-side Plan card.
 */
export function BillingReturn() {
  const params = useSearchParams();
  const router = useRouter();
  const pathname = usePathname();
  const done = useRef(false);

  useEffect(() => {
    if (done.current || params.get("upgraded") !== "1") return;
    done.current = true;
    fetch("/api/billing/sync", { method: "POST" })
      .catch(() => undefined)
      .finally(() => {
        router.replace(pathname);
        router.refresh();
      });
  }, [params, router, pathname]);

  return null;
}
