// Settings → Openmind Pro. Shows the server's plan and the two store actions.
// No prices here: the RevenueCat paywall shows the store's own. No mention of
// buying on the web either (App Store and Play rules).
import { openBrowserAsync } from "expo-web-browser";
import { ActivityIndicator, Linking, Platform, Pressable, StyleSheet, Text, View } from "react-native";
import { PressScale } from "@/components/PressScale";
import { usePlanActions } from "@/lib/account";
import type { AccountPlan } from "@/lib/api";
import {
  allowanceLine,
  canUpgrade,
  heldLabel,
  manageSubscriptionUrl,
  renewalLine,
} from "@/lib/plan";
import { storeKey } from "@/lib/purchases";
import { colors, fonts, radius, spacing } from "@/lib/theme";

export function PlanCard({ plan, instanceUrl }: { plan: AccountPlan; instanceUrl: string }) {
  const { upgrade, restorePurchases, busy, message } = usePlanActions();
  const os = Platform.OS === "android" ? "android" : "ios";
  const hasStoreKey = storeKey() !== null;
  const purchasable = plan.tier === "free" || plan.tier === "pro";

  return (
    <View style={styles.wrap}>
      <Text style={styles.heading}>Openmind Pro</Text>
      {plan.tier === "free" ? <FreeBody plan={plan} /> : null}
      {plan.tier === "pro" ? <ProBody plan={plan} os={os} /> : null}
      {plan.tier === "comp" ? (
        <Text style={styles.hint}>Openmind Pro, on the house. Thank you for being here early.</Text>
      ) : null}

      {canUpgrade(plan, hasStoreKey) ? (
        <PressScale onPress={() => void upgrade()} disabled={busy !== null}>
          <View style={styles.primaryButton}>
            {busy === "upgrade" ? (
              <ActivityIndicator color={colors.paper} />
            ) : (
              <Text style={styles.primaryButtonText}>Upgrade to Pro</Text>
            )}
          </View>
        </PressScale>
      ) : plan.tier === "free" ? (
        <Text style={styles.hint}>Upgrading isn&apos;t available in this build.</Text>
      ) : null}

      {message ? <Text style={styles.message}>{message}</Text> : null}

      {purchasable && hasStoreKey ? (
        <View style={styles.linkRow}>
          <Pressable onPress={() => void restorePurchases()} disabled={busy !== null} hitSlop={8}>
            {busy === "restore" ? (
              <ActivityIndicator color={colors.cobalt} />
            ) : (
              <Text style={styles.link}>Restore purchases</Text>
            )}
          </Pressable>
          <Text style={styles.linkSep}>·</Text>
          <Pressable onPress={() => void openBrowserAsync(`${instanceUrl}/terms`)} hitSlop={8}>
            <Text style={styles.link}>Terms</Text>
          </Pressable>
          <Text style={styles.linkSep}>·</Text>
          <Pressable onPress={() => void openBrowserAsync(`${instanceUrl}/privacy`)} hitSlop={8}>
            <Text style={styles.link}>Privacy</Text>
          </Pressable>
        </View>
      ) : null}
    </View>
  );
}

function FreeBody({ plan }: { plan: AccountPlan }) {
  const line = allowanceLine(plan);
  const held = heldLabel(plan.held);
  const fraction =
    plan.aiAllowance && plan.aiAllowance > 0 ? Math.min(plan.aiUsed / plan.aiAllowance, 1) : 0;
  return (
    <>
      <Text style={styles.hint}>
        Free plan. Every save is kept; the first {plan.aiAllowance ?? 0} get summaries, tags, and
        search. Pro gives every save the full treatment.
      </Text>
      {line ? (
        <View style={styles.meterBlock}>
          <View style={styles.meterTrack}>
            <View style={[styles.meterFill, { width: `${fraction * 100}%` }]} />
          </View>
          <Text style={styles.meterLabel}>{line}</Text>
        </View>
      ) : null}
      {held ? <Text style={styles.held}>{held}</Text> : null}
    </>
  );
}

function ProBody({ plan, os }: { plan: AccountPlan; os: "ios" | "android" }) {
  const renewal = renewalLine(plan);
  const manageUrl = manageSubscriptionUrl(plan.store, os);
  return (
    <>
      {renewal ? <Text style={styles.hint}>{renewal}</Text> : null}
      {manageUrl ? (
        <Pressable onPress={() => void Linking.openURL(manageUrl)} hitSlop={8}>
          <Text style={[styles.link, styles.manage]}>Manage subscription</Text>
        </Pressable>
      ) : plan.store === "rc_billing" ? (
        <Text style={styles.hint}>Manage it from the link in your receipt email.</Text>
      ) : null}
    </>
  );
}

const styles = StyleSheet.create({
  wrap: { marginBottom: spacing.lg },
  heading: { fontFamily: fonts.sansSemiBold, fontSize: 15, color: colors.ink, marginBottom: spacing.xs },
  hint: {
    fontFamily: fonts.sans,
    fontSize: 13,
    color: colors.inkMuted,
    lineHeight: 18,
    marginBottom: spacing.md,
  },
  meterBlock: { marginBottom: spacing.sm },
  meterTrack: {
    height: 6,
    borderRadius: 3,
    backgroundColor: colors.hairline,
    overflow: "hidden",
  },
  meterFill: { height: 6, backgroundColor: colors.cobalt },
  meterLabel: {
    fontFamily: fonts.mono,
    fontSize: 11,
    color: colors.inkFaint,
    marginTop: spacing.xs,
  },
  held: { fontFamily: fonts.sansMedium, fontSize: 13, color: colors.ink, marginBottom: spacing.md },
  primaryButton: {
    backgroundColor: colors.cobalt,
    borderRadius: radius.button,
    paddingVertical: spacing.md,
    alignItems: "center",
    marginTop: spacing.xs,
  },
  primaryButtonText: { color: colors.paper, fontFamily: fonts.sansSemiBold, fontSize: 15 },
  message: { fontFamily: fonts.sans, fontSize: 13, color: colors.cobalt, marginTop: spacing.md },
  linkRow: { flexDirection: "row", alignItems: "center", marginTop: spacing.md },
  link: { fontFamily: fonts.sansMedium, fontSize: 13, color: colors.cobalt },
  linkSep: { fontFamily: fonts.sans, fontSize: 13, color: colors.inkFaint, marginHorizontal: spacing.sm },
  manage: { marginBottom: spacing.md },
});
