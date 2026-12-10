"use client";

import { useClerk } from "@clerk/nextjs";
import { tokens } from "@openmind/ui";
import { useState, type CSSProperties, type FormEvent } from "react";
import { authMode } from "../lib/auth-mode";
import type { ApiError } from "../lib/types";

const { color, font } = tokens;

const CONFIRM_WORD = "delete";

/**
 * The danger zone at the foot of Settings. Clerk mode gets the real form; token
 * mode only explains, because the API refuses to delete the single user that
 * the whole instance runs as.
 */
export function DeleteAccount({ paidStore = null }: { paidStore?: string | null }) {
  return authMode === "clerk" ? <ClerkDeleteAccount paidStore={paidStore} /> : <SingleUserNote />;
}

// Split out so useClerk only runs under the ClerkProvider that token mode skips.
function ClerkDeleteAccount({ paidStore }: { paidStore: string | null }) {
  const { signOut } = useClerk();
  async function afterDelete() {
    try {
      await signOut({ redirectUrl: "/" });
    } catch {
      // The session can already be revoked by the time we get here; the
      // account is gone either way, so leave for the landing page.
      window.location.assign("/");
    }
  }
  return <DeleteAccountForm afterDelete={afterDelete} paidStore={paidStore} />;
}

function DeleteAccountForm({
  afterDelete,
  paidStore,
}: {
  afterDelete: () => Promise<void>;
  paidStore: string | null;
}) {
  const [typed, setTyped] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const confirmed = typed.trim().toLowerCase() === CONFIRM_WORD;

  async function handleDelete(e: FormEvent) {
    e.preventDefault();
    if (!confirmed || busy) return;
    setBusy(true);
    setError(null);
    try {
      const res = await fetch("/api/account", { method: "DELETE" });
      if (res.status === 204) {
        await afterDelete();
        return;
      }
      const body = (await res.json().catch(() => null)) as ApiError | null;
      setError(body?.error ?? "Could not delete your account. Try again in a moment.");
    } catch {
      setError("Could not reach Openmind. Check your connection and try again.");
    }
    setBusy(false);
  }

  return (
    <section style={card} aria-labelledby="delete-account-title">
      <h2 id="delete-account-title" style={title}>
        Delete account
      </h2>
      <p style={body}>
        This immediately and permanently deletes every save, upload, highlight, Lens, and feed in
        your Mind, along with your settings, API keys, and connected devices. Your sign-in is
        removed shortly after. This cannot be undone.
      </p>
      {paidStore !== null && <SubscriptionWarning store={paidStore} />}
      <p style={body}>
        Want a copy first?{" "}
        <a href="/api/export" style={{ color: color.cobalt }}>
          Export your library
        </a>{" "}
        before you continue.
      </p>
      <form onSubmit={handleDelete} style={{ display: "flex", flexWrap: "wrap", gap: 10, alignItems: "flex-end", marginTop: 14 }}>
        <label style={{ flex: "1 1 220px", minWidth: 200 }}>
          <span style={fieldLabel}>
            Type <strong style={{ fontFamily: font.mono }}>{CONFIRM_WORD}</strong> to confirm
          </span>
          <input
            value={typed}
            onChange={(e) => setTyped(e.target.value)}
            autoComplete="off"
            autoCapitalize="off"
            spellCheck={false}
            disabled={busy}
            style={input}
          />
        </label>
        <button
          type="submit"
          disabled={!confirmed || busy}
          style={{
            ...dangerButton,
            opacity: !confirmed || busy ? 0.45 : 1,
            cursor: !confirmed || busy ? "not-allowed" : "pointer",
          }}
        >
          {busy ? "Deleting…" : "Delete my account"}
        </button>
      </form>
      {error && (
        <p role="alert" style={errorText}>
          {error}
        </p>
      )}
    </section>
  );
}

/**
 * Deleting the account can't cancel a store subscription: Apple, Google, and
 * RevenueCat keep billing until the user cancels where they bought it.
 */
function SubscriptionWarning({ store }: { store: string }) {
  const where =
    store === "app_store" ? (
      <a href="https://apps.apple.com/account/subscriptions" target="_blank" rel="noreferrer" style={{ color: color.cobalt }}>
        in the App Store
      </a>
    ) : store === "play_store" ? (
      <a href="https://play.google.com/store/account/subscriptions" target="_blank" rel="noreferrer" style={{ color: color.cobalt }}>
        in Google Play
      </a>
    ) : store === "rc_billing" ? (
      "from the customer portal link in any receipt email"
    ) : (
      "where you bought it"
    );
  return (
    <p style={{ ...body, color: color.ink, fontWeight: 600 }}>
      Deleting your account doesn&rsquo;t cancel your Openmind Pro subscription. Cancel it {where} first,
      or you&rsquo;ll keep being charged.
    </p>
  );
}

function SingleUserNote() {
  return (
    <section style={card} aria-labelledby="delete-account-title">
      <h2 id="delete-account-title" style={title}>
        Delete account
      </h2>
      <p style={body}>
        This is a single-user instance, so there is no separate account to delete. To remove your
        data, delete it on the server that hosts this instance.
      </p>
    </section>
  );
}

const card: CSSProperties = {
  background: color.cardSurface,
  border: `1px solid ${color.hairline}`,
  borderTop: `2px solid ${color.terracotta}`,
  borderRadius: 12,
  padding: "20px 22px",
  marginTop: 24,
  maxWidth: 720,
  boxSizing: "border-box",
};

const title: CSSProperties = {
  fontFamily: font.sans,
  fontSize: 13,
  fontWeight: 600,
  color: color.terracotta,
  margin: 0,
};

const body: CSSProperties = {
  fontFamily: font.sans,
  fontSize: 13.5,
  lineHeight: 1.55,
  color: color.inkMuted,
  margin: "8px 0 0",
};

const fieldLabel: CSSProperties = {
  display: "block",
  fontFamily: font.sans,
  fontSize: 12.5,
  color: color.inkMuted,
  marginBottom: 6,
};

const input: CSSProperties = {
  width: "100%",
  boxSizing: "border-box",
  fontFamily: font.mono,
  fontSize: 13,
  color: color.ink,
  background: color.paper,
  border: `1px solid ${color.hairline}`,
  borderRadius: 10,
  padding: "10px 12px",
};

const dangerButton: CSSProperties = {
  border: "none",
  background: color.terracotta,
  color: color.paper,
  fontFamily: font.sans,
  fontSize: 13,
  fontWeight: 600,
  padding: "11px 16px",
  borderRadius: 10,
};

const errorText: CSSProperties = {
  fontFamily: font.mono,
  fontSize: 12,
  color: color.terracotta,
  margin: "10px 0 0",
};
