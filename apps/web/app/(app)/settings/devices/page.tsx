import Link from "next/link";
import { Suspense } from "react";
import { tokens } from "@openmind/ui";
import { getAccount } from "../../../../lib/account";
import { DeleteAccount } from "../../../../components/DeleteAccount";
import { DevicesKeys } from "../../../../components/DevicesKeys";
import { PlanSection } from "../../../../components/PlanSection";

const { color } = tokens;

export default async function DevicesPage() {
  const account = await getAccount();
  return (
    <>
      <div
        style={{
          height: 2,
          background: `linear-gradient(90deg,${color.terracotta},${color.terracotta} 40%,transparent)`,
        }}
      />
      <div style={{ padding: "24px 28px", borderBottom: `1px solid ${color.hairline}`, background: color.header }}>
        <Link
          href="/"
          className="meta"
          style={{ textTransform: "none", letterSpacing: ".02em", color: color.cobalt, textDecoration: "none" }}
        >
          ← The Mind
        </Link>
        <h1
          className="serif"
          style={{ fontSize: 27, fontWeight: 600, letterSpacing: "-.02em", margin: "10px 0 4px", color: color.ink }}
        >
          Settings
        </h1>
        <p className="meta" style={{ textTransform: "none", letterSpacing: ".02em", color: color.inkFaintAlt }}>
          Your plan, linked devices, API keys, notifications, and Send to Kindle, or delete your account.
        </p>
      </div>
      <div style={{ padding: "26px 28px 40px" }}>
        <Suspense fallback={null}>
          <PlanSection account={account} />
        </Suspense>
        <DevicesKeys />
        <DeleteAccount paidStore={account?.plan.tier === "pro" ? (account.plan.store ?? "") : null} />
      </div>
    </>
  );
}
