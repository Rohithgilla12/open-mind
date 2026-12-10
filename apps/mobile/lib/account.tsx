// The signed-in account and its plan, plus the two store actions. The plan
// always comes from the server: a purchase is only "done" once
// /billing/sync says so.
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useCallback, useEffect, useState } from "react";
import { ApiError, getAccount, syncBilling, type Account } from "./api";
import { billingVisible } from "./plan";
import { identify, restore, showPaywall } from "./purchases";
import { queryKeys } from "./query";
import { useSettingsContext } from "./settings-context";

export function useAccount() {
  const { settings } = useSettingsContext();
  return useQuery({
    queryKey: queryKeys.account(settings?.instanceUrl ?? "", settings?.token ?? ""),
    // refetch() runs even while disabled, so never fall back to whatever
    // settings are stored: only the ones this key names.
    queryFn: () => (settings ? getAccount(settings) : Promise.reject(new ApiError(0))),
    enabled: !!settings,
  });
}

/**
 * Identifies this install to RevenueCat as the signed-in account once its
 * plan shows billing is on. Never runs on self-hosted (unlimited) instances.
 */
export function PurchasesGate() {
  const { data } = useAccount();
  const id = data && billingVisible(data.plan) ? data.id : null;
  useEffect(() => {
    if (id) void identify(id);
  }, [id]);
  return null;
}

type Busy = "upgrade" | "restore" | null;

export function usePlanActions() {
  const queryClient = useQueryClient();
  const { settings } = useSettingsContext();
  const [busy, setBusy] = useState<Busy>(null);
  const [message, setMessage] = useState<string | null>(null);

  // After the store says yes, ask the server. If it can't confirm yet, the
  // purchase still happened: say so, so nobody buys twice. The webhook
  // catches up within a minute.
  const confirmWithServer = useCallback(
    async (done: string) => {
      const res = await syncBilling(settings ?? undefined);
      if (!res.ok || res.plan.tier === "free") {
        setMessage("Purchase complete. Your plan will update in a minute.");
        void queryClient.invalidateQueries({ queryKey: ["account"] });
        return;
      }
      if (settings) {
        queryClient.setQueryData<Account>(
          queryKeys.account(settings.instanceUrl, settings.token),
          (prev) => (prev ? { ...prev, plan: res.plan } : prev),
        );
      }
      // Held saves are being released into the enrichment queue.
      void queryClient.invalidateQueries({ predicate: (q) => q.queryKey[0] !== "account" });
      setMessage(done);
    },
    [queryClient, settings],
  );

  const upgrade = useCallback(async () => {
    setMessage(null);
    setBusy("upgrade");
    try {
      const outcome = await showPaywall();
      switch (outcome) {
        case "purchased":
        case "restored":
          await confirmWithServer("You're on Openmind Pro. Waiting saves are on their way.");
          return;
        case "unavailable":
          setMessage("Purchases aren't available on this build.");
          return;
        case "failed":
          setMessage("Couldn't open the store. Try again in a moment.");
          return;
        case "cancelled":
          return;
      }
    } finally {
      setBusy(null);
    }
  }, [confirmWithServer]);

  const restorePurchases = useCallback(async () => {
    setMessage(null);
    setBusy("restore");
    try {
      const outcome = await restore();
      switch (outcome) {
        case "restored":
          await confirmWithServer("Purchases restored. You're on Openmind Pro.");
          return;
        case "nothing":
          setMessage("No Openmind Pro purchase found for this store account.");
          return;
        case "unavailable":
          setMessage("Purchases aren't available on this build.");
          return;
        case "failed":
          setMessage("Couldn't reach the store. Try again in a moment.");
          return;
      }
    } finally {
      setBusy(null);
    }
  }, [confirmWithServer]);

  return { upgrade, restorePurchases, busy, message };
}
