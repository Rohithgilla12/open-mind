import { useQueryClient } from "@tanstack/react-query";
import { useRouter } from "expo-router";
import { useEffect, useState } from "react";
import {
  ActivityIndicator,
  Alert,
  KeyboardAvoidingView,
  Platform,
  ScrollView,
  StyleSheet,
  Switch,
  Text,
  TextInput,
  View,
} from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import { PlanCard } from "@/components/PlanCard";
import { PressScale } from "@/components/PressScale";
import { useAccount } from "@/lib/account";
import { checkToken, claimDeviceCode, registerPushDevice, unregisterPushDevice } from "@/lib/api";
import { defaultInstanceUrl } from "@/lib/clerk";
import { getStoredPushToken, registerForPushAsync, setStoredPushToken } from "@/lib/notifications";
import { billingVisible, deleteWarning } from "@/lib/plan";
import { useSettingsContext } from "@/lib/settings-context";
import { colors, fonts, radius, spacing } from "@/lib/theme";
import { useSoftFocusRefetch } from "@/lib/use-soft-focus-refetch";

type Status =
  | { kind: "idle" }
  | { kind: "checking" }
  | { kind: "valid" }
  | { kind: "invalid" }
  | { kind: "saved_unconfirmed"; reason: "unreachable" | "server"; code?: number }
  | { kind: "save_failed" }
  | { kind: "incomplete" };

// Separate from `Status` above (which drives the manual token form and must
// stay untouched) — this only tracks the connect-with-code attempt itself.
// On success it hands off to the shared `status`/StatusMessage so a claimed
// code produces the exact same confirmation as a successful Validate & save.
type ClaimStatus = { kind: "idle" } | { kind: "claiming" } | { kind: "error"; message: string };

// The Notifications toggle's own status line — separate from the two above
// so a permission denial or a registration failure never bleeds into the
// connection-status messaging they drive.
type NotifyStatus =
  | { kind: "idle" }
  | { kind: "denied" }
  | { kind: "unsupported" }
  | { kind: "error" }
  | { kind: "disableError" };

export default function SettingsScreen() {
  const router = useRouter();
  const queryClient = useQueryClient();
  const { settings, save, signOut, deleteAccount } = useSettingsContext();
  const [instanceUrl, setInstanceUrl] = useState(defaultInstanceUrl);
  const [token, setToken] = useState("");
  const [status, setStatus] = useState<Status>({ kind: "idle" });
  const [code, setCode] = useState("");
  const [claimStatus, setClaimStatus] = useState<ClaimStatus>({ kind: "idle" });
  const [focusedField, setFocusedField] = useState<"instance" | "code" | "token" | null>(null);
  // Off by default: this only reflects a token this device has actually
  // registered, so a fresh install (or one that was never enabled) starts
  // false rather than assuming anything about OS-level permission.
  const [notifyEnabled, setNotifyEnabled] = useState(false);
  const [notifyBusy, setNotifyBusy] = useState(false);
  const [notifyStatus, setNotifyStatus] = useState<NotifyStatus>({ kind: "idle" });
  const [deleting, setDeleting] = useState(false);
  const [deleteError, setDeleteError] = useState<string | null>(null);
  const accountQuery = useAccount();
  useSoftFocusRefetch(accountQuery);
  const plan = accountQuery.data?.plan;

  useEffect(() => {
    if (settings) {
      setInstanceUrl(settings.instanceUrl);
      setToken(settings.token);
    }
  }, [settings]);

  useEffect(() => {
    void getStoredPushToken().then((stored) => setNotifyEnabled(!!stored));
  }, []);

  async function onToggleNotifications(next: boolean) {
    setNotifyStatus({ kind: "idle" });
    setNotifyBusy(true);
    try {
      if (!next) {
        // Turning off never fires the OS prompt — just tell the server to
        // stop delivering to this device's token. If that call fails (offline,
        // instance down, 500), the server still thinks this device is
        // subscribed, so the toggle must snap back to on and say so — showing
        // "off" here would tell the user their opt-out worked when it didn't,
        // and they'd keep getting pushes with no idea why.
        const stored = await getStoredPushToken();
        if (stored) {
          const res = await unregisterPushDevice(stored);
          if (!res.ok) {
            setNotifyEnabled(true);
            setNotifyStatus({ kind: "disableError" });
            return;
          }
        }
        await setStoredPushToken(null);
        setNotifyEnabled(false);
        return;
      }

      // This is the one place in the app allowed to trigger the system
      // permission prompt — it only ever runs from this explicit toggle.
      const result = await registerForPushAsync();
      if (!result.ok) {
        setNotifyEnabled(false);
        setNotifyStatus({ kind: result.reason });
        return;
      }

      const platform = Platform.OS === "android" ? "android" : "ios";
      const res = await registerPushDevice(result.token, platform);
      if (!res.ok) {
        setNotifyEnabled(false);
        setNotifyStatus({ kind: "error" });
        return;
      }
      await setStoredPushToken(result.token);
      setNotifyEnabled(true);
    } finally {
      setNotifyBusy(false);
    }
  }

  async function onValidateAndSave() {
    const url = instanceUrl.trim().replace(/\/+$/, "");
    const tok = token.trim();
    if (!url || !tok) {
      setStatus({ kind: "incomplete" });
      return;
    }
    setStatus({ kind: "checking" });
    const code = await checkToken({ instanceUrl: url, token: tok });
    // 401 is the only definitive "wrong token" — never persist it.
    if (code === 401) {
      setStatus({ kind: "invalid" });
      return;
    }
    // Every other result (200 confirmed; 0 unreachable; 429/5xx busy) still
    // persists the settings. An indeterminate result means the instance is
    // momentarily down or rate-limited, not that the token is bad — so we save
    // it anyway so it survives a relaunch and the user never has to re-enter it
    // once the instance recovers.
    try {
      await save({ instanceUrl: url, token: tok });
    } catch {
      setStatus({ kind: "save_failed" });
      return;
    }
    if (code === 200) {
      setStatus({ kind: "valid" });
    } else if (code === 0) {
      setStatus({ kind: "saved_unconfirmed", reason: "unreachable" });
    } else {
      setStatus({ kind: "saved_unconfirmed", reason: "server", code });
    }
  }

  async function onConnect() {
    const url = instanceUrl.trim().replace(/\/+$/, "");
    const codeInput = code.trim();
    if (!url || !codeInput) {
      setClaimStatus({ kind: "error", message: "Enter both an instance URL and a code." });
      return;
    }
    setClaimStatus({ kind: "claiming" });
    const res = await claimDeviceCode(url, codeInput, "Mobile");
    if (res.ok && res.key) {
      try {
        await save({ instanceUrl: url, token: res.key });
      } catch {
        setClaimStatus({ kind: "error", message: "Couldn't save to secure storage — try again." });
        return;
      }
      setCode("");
      setClaimStatus({ kind: "idle" });
      // Same confirmation a successful Validate & save would show.
      setStatus({ kind: "valid" });
      return;
    }
    if (res.status === 404) {
      setClaimStatus({ kind: "error", message: "Invalid, expired, or already-used code." });
    } else if (res.status === 429) {
      setClaimStatus({ kind: "error", message: "Too many attempts — wait a moment and try again." });
    } else if (res.status === 0) {
      setClaimStatus({ kind: "error", message: "Couldn't reach that instance — check the URL." });
    } else {
      setClaimStatus({ kind: "error", message: "Couldn't connect — try again." });
    }
  }

  async function onSignOut() {
    await signOut();
    setInstanceUrl("");
    setToken("");
    setStatus({ kind: "idle" });
  }

  function onDeleteAccount() {
    setDeleteError(null);
    Alert.alert(
      "Delete your account?",
      [
        "This permanently deletes your Openmind account and everything in it: every save, photo, Lens, and feed, plus the sign-in itself. It can't be undone.",
        deleteWarning(plan),
      ]
        .filter(Boolean)
        .join("\n\n"),
      [
        { text: "Cancel", style: "cancel" },
        {
          text: "Continue",
          style: "destructive",
          onPress: () =>
            Alert.alert(
              "Delete everything?",
              "Your library will be erased from the server and you'll be signed out on this device.",
              [
                { text: "Keep my account", style: "cancel" },
                { text: "Delete account", style: "destructive", onPress: () => void confirmDelete() },
              ],
            ),
        },
      ],
    );
  }

  async function confirmDelete() {
    setDeleting(true);
    const result = await deleteAccount();
    setDeleting(false);
    switch (result.kind) {
      case "deleted":
      case "unauthorized":
        // The cached library belongs to the account that's gone; the next
        // sign-in must not paint it.
        queryClient.clear();
        setInstanceUrl("");
        setToken("");
        setStatus({ kind: "idle" });
        setNotifyEnabled(false);
        router.replace("/sign-in");
        Alert.alert(
          result.kind === "deleted" ? "Account deleted" : "Already signed out",
          result.kind === "deleted"
            ? "Your account and all of its data have been deleted."
            : "This device's sign-in had already been revoked, so the account wasn't deleted. Sign in again to delete it.",
        );
        return;
      case "offline":
        setDeleteError("Couldn't reach your instance. Nothing was deleted. Check your connection and try again.");
        return;
      case "unavailable":
        setDeleteError(result.message);
        return;
      case "failed":
        setDeleteError(`Couldn't delete your account (${result.status}). Nothing was deleted. Try again.`);
        return;
    }
  }

  const checking = status.kind === "checking";
  const claiming = claimStatus.kind === "claiming";

  return (
    <SafeAreaView style={styles.safe} edges={["top", "left", "right"]}>
      <KeyboardAvoidingView
        style={styles.flex}
        behavior={Platform.OS === "ios" ? "padding" : undefined}
      >
        <ScrollView contentContainerStyle={styles.container} keyboardShouldPersistTaps="handled">
          <Text style={styles.title}>Settings</Text>
          <Text style={styles.subtitle}>Connect to your Openmind instance</Text>

          {settings && plan && billingVisible(plan) ? (
            <PlanCard plan={plan} instanceUrl={settings.instanceUrl} />
          ) : null}

          <View style={styles.field}>
            <Text style={styles.label}>INSTANCE URL</Text>
            <View style={styles.inputCard}>
              <TextInput
                style={[styles.input, focusedField === "instance" && styles.inputFocused]}
                value={instanceUrl}
                onChangeText={setInstanceUrl}
                onFocus={() => setFocusedField("instance")}
                onBlur={() => setFocusedField(null)}
                placeholder="https://openmind.example.com"
                placeholderTextColor={colors.inkFaint}
                autoCapitalize="none"
                autoCorrect={false}
                keyboardType="url"
                inputMode="url"
              />
            </View>
          </View>

          <Text style={styles.sectionHeading}>Connect with code</Text>
          <Text style={styles.sectionHint}>
            Scan the QR code on your Openmind web app, or type the code it shows.
          </Text>

          <View style={styles.field}>
            <Text style={styles.label}>DEVICE-CONNECT CODE</Text>
            <View style={styles.inputCard}>
              <TextInput
                style={[styles.input, focusedField === "code" && styles.inputFocused]}
                value={code}
                onChangeText={(next) => {
                  setCode(next);
                  if (claimStatus.kind === "error") setClaimStatus({ kind: "idle" });
                }}
                onFocus={() => setFocusedField("code")}
                onBlur={() => setFocusedField(null)}
                placeholder="ABCD-EFGH"
                placeholderTextColor={colors.inkFaint}
                autoCapitalize="characters"
                autoCorrect={false}
              />
            </View>
          </View>

          <ClaimStatusMessage status={claimStatus} />

          <PressScale onPress={onConnect} disabled={claiming}>
            <View style={styles.connectButton}>
              {claiming ? (
                <ActivityIndicator color={colors.cobalt} />
              ) : (
                <Text style={styles.connectButtonText}>Connect</Text>
              )}
            </View>
          </PressScale>

          <Text style={styles.divider}>OR CONNECT MANUALLY</Text>

          <View style={styles.field}>
            <Text style={styles.label}>API TOKEN</Text>
            <View style={styles.inputCard}>
              <TextInput
                style={[styles.input, focusedField === "token" && styles.inputFocused]}
                value={token}
                onChangeText={setToken}
                onFocus={() => setFocusedField("token")}
                onBlur={() => setFocusedField(null)}
                placeholder="Paste your API token"
                placeholderTextColor={colors.inkFaint}
                autoCapitalize="none"
                autoCorrect={false}
                secureTextEntry
              />
            </View>
          </View>

          <StatusMessage status={status} />

          <PressScale onPress={onValidateAndSave} disabled={checking}>
            <View style={styles.primaryButton}>
              {checking ? (
                <ActivityIndicator color={colors.paper} />
              ) : (
                <Text style={styles.primaryButtonText}>Validate & save</Text>
              )}
            </View>
          </PressScale>

          {settings ? (
            <>
              <Text style={styles.sectionHeading}>Notifications</Text>
              <Text style={styles.sectionHint}>
                Lens digests, feed activity, and item processing failures. Off by default — turning
                this on will ask for the system notification permission once.
              </Text>
              <View style={styles.notifyRow}>
                <Text style={styles.notifyRowLabel}>Push notifications</Text>
                {notifyBusy ? (
                  <ActivityIndicator color={colors.cobalt} />
                ) : (
                  <Switch
                    value={notifyEnabled}
                    onValueChange={onToggleNotifications}
                    trackColor={{ false: colors.hairline, true: colors.cobalt }}
                    thumbColor={colors.cardSurface}
                  />
                )}
              </View>
              <NotifyStatusMessage status={notifyStatus} />
            </>
          ) : null}

          {settings ? (
            <>
              <PressScale onPress={onSignOut} disabled={deleting}>
                <View style={styles.secondaryButton}>
                  <Text style={styles.secondaryButtonText}>Sign out</Text>
                </View>
              </PressScale>

              <Text style={[styles.sectionHeading, styles.dangerHeading]}>Delete account</Text>
              <Text style={styles.sectionHint}>
                Permanently erase your account and everything saved in it.
              </Text>
              {deleteError ? (
                <Text style={[styles.status, { color: colors.danger }]}>{deleteError}</Text>
              ) : null}
              <PressScale onPress={onDeleteAccount} disabled={deleting}>
                <View style={styles.dangerButton}>
                  {deleting ? (
                    <ActivityIndicator color={colors.paper} />
                  ) : (
                    <Text style={styles.dangerButtonText}>Delete account</Text>
                  )}
                </View>
              </PressScale>
            </>
          ) : null}
        </ScrollView>
      </KeyboardAvoidingView>
    </SafeAreaView>
  );
}

function StatusMessage({ status }: { status: Status }) {
  switch (status.kind) {
    case "valid":
      return <Text style={[styles.status, { color: colors.cobalt }]}>Saved ✓ Token valid.</Text>;
    case "invalid":
      return <Text style={[styles.status, { color: colors.danger }]}>Invalid token (401).</Text>;
    case "saved_unconfirmed":
      return (
        <Text style={[styles.status, { color: colors.gold }]}>
          {status.reason === "unreachable"
            ? "Saved — but couldn't reach the instance to confirm. Check the URL; your library will load once it's reachable."
            : `Saved — but the instance was busy${status.code ? ` (${status.code})` : ""}, so the token isn't confirmed yet. It'll work once the instance recovers.`}
        </Text>
      );
    case "save_failed":
      return (
        <Text style={[styles.status, { color: colors.danger }]}>
          Couldn't save to secure storage — try again.
        </Text>
      );
    case "incomplete":
      return (
        <Text style={[styles.status, { color: colors.danger }]}>
          Enter both an instance URL and a token.
        </Text>
      );
    default:
      return null;
  }
}

function ClaimStatusMessage({ status }: { status: ClaimStatus }) {
  if (status.kind !== "error") return null;
  return <Text style={[styles.status, { color: colors.danger }]}>{status.message}</Text>;
}

function NotifyStatusMessage({ status }: { status: NotifyStatus }) {
  switch (status.kind) {
    case "denied":
      return (
        <Text style={[styles.status, { color: colors.danger }]}>
          Notifications are turned off in system Settings. Re-enable them there, then try the toggle
          again.
        </Text>
      );
    case "unsupported":
      return (
        <Text style={[styles.status, { color: colors.danger }]}>
          Push notifications aren't available on this build.
        </Text>
      );
    case "error":
      return (
        <Text style={[styles.status, { color: colors.danger }]}>
          Couldn't enable notifications — check your connection and try again.
        </Text>
      );
    case "disableError":
      return (
        <Text style={[styles.status, { color: colors.danger }]}>
          Couldn't reach your instance to turn notifications off — still on. Check your connection
          and try again.
        </Text>
      );
    default:
      return null;
  }
}

const styles = StyleSheet.create({
  safe: { flex: 1, backgroundColor: colors.canvas },
  flex: { flex: 1 },
  container: { paddingHorizontal: spacing.xl, paddingTop: spacing.lg, paddingBottom: spacing.xxl },
  title: { fontFamily: fonts.serifBold, fontSize: 27, color: colors.ink },
  subtitle: {
    fontFamily: fonts.mono,
    fontSize: 12,
    color: colors.inkFaint,
    marginTop: spacing.xs,
    marginBottom: spacing.xl,
  },
  sectionHeading: { fontFamily: fonts.sansSemiBold, fontSize: 15, color: colors.ink, marginBottom: spacing.xs },
  sectionHint: {
    fontFamily: fonts.sans,
    fontSize: 13,
    color: colors.inkMuted,
    lineHeight: 18,
    marginBottom: spacing.md,
  },
  divider: {
    fontFamily: fonts.mono,
    fontSize: 10,
    letterSpacing: 0.5,
    color: colors.inkFaint,
    textAlign: "center",
    marginTop: spacing.xl,
    marginBottom: spacing.lg,
  },
  notifyRow: {
    flexDirection: "row",
    alignItems: "center",
    justifyContent: "space-between",
    marginBottom: spacing.md,
  },
  notifyRowLabel: { fontFamily: fonts.sans, fontSize: 15, color: colors.ink },
  field: { marginBottom: spacing.lg },
  label: {
    fontFamily: fonts.monoMedium,
    fontSize: 10,
    letterSpacing: 0.8,
    textTransform: "uppercase",
    color: colors.inkMuted,
    marginBottom: spacing.sm,
  },
  inputCard: {
    backgroundColor: colors.paper,
    borderRadius: radius.card,
    padding: 3,
  },
  input: {
    borderWidth: 1,
    borderColor: colors.hairline,
    borderRadius: radius.button,
    backgroundColor: colors.cardSurface,
    paddingHorizontal: spacing.md,
    paddingVertical: spacing.md,
    fontFamily: fonts.sans,
    fontSize: 15,
    color: colors.ink,
  },
  inputFocused: { borderColor: colors.cobalt, borderWidth: 1.5 },
  status: { fontFamily: fonts.sans, fontSize: 13, marginBottom: spacing.md },
  primaryButton: {
    backgroundColor: colors.cobalt,
    borderRadius: radius.button,
    paddingVertical: spacing.md,
    alignItems: "center",
    marginTop: spacing.sm,
  },
  primaryButtonText: { color: colors.paper, fontFamily: fonts.sansSemiBold, fontSize: 15 },
  secondaryButton: {
    borderRadius: radius.button,
    borderWidth: 1,
    borderColor: colors.hairline,
    paddingVertical: spacing.md,
    alignItems: "center",
    marginTop: spacing.md,
  },
  secondaryButtonText: { color: colors.danger, fontFamily: fonts.sansSemiBold, fontSize: 15 },
  dangerHeading: { marginTop: spacing.xxl },
  dangerButton: {
    backgroundColor: colors.danger,
    borderRadius: radius.button,
    paddingVertical: spacing.md,
    alignItems: "center",
  },
  dangerButtonText: { color: colors.paper, fontFamily: fonts.sansSemiBold, fontSize: 15 },
  connectButton: {
    borderRadius: radius.button,
    borderWidth: 1,
    borderColor: colors.cobalt,
    paddingVertical: spacing.md,
    alignItems: "center",
  },
  connectButtonText: { color: colors.cobalt, fontFamily: fonts.sansSemiBold, fontSize: 15 },
  buttonPressed: { opacity: 0.7 },
});
