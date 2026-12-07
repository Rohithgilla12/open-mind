# App Store submission: Openmind for iPhone

Copy for the App Store Connect record, plus the reasoning behind each
privacy and review answer. Field names match App Store Connect as of
2026-12; confirm against the live form, Apple reshuffles it.

Build: `apps/mobile`, version `1.0.0`, bundle ID `fun.gilla.openmind`,
team `7D2V3RM56T`, iPhone only. Build numbers are EAS-remote
(`appVersionSource: remote`), so `eas build -p ios --profile production`
picks the next one.

---

## Store listing

**Name** (30 char limit)

```
Openmind: Commonplace Book
```

26 characters. The qualifier is deliberate for the same reason as the
Chrome listing: the name sweep (`docs/20260715-openmind-name-sweep.md`)
found a robotics "OpenMind" with a pending USPTO application. App Store
names are also unique across the store, so the bare word may simply be
taken. The home-screen label stays "Openmind" (`expo.name`).

**Subtitle** (30 char limit)

```
Save anything. Find it again.
```

**Promotional text** (170 char limit, editable without a new build)

```
Save links, notes, photos, and quotes from any app with the share sheet. Openmind tags and summarises them so you can find them later by a word, a colour, or a vibe.
```

**Description**

```
Openmind is a commonplace book for everything you come across. Save an
article, a quote, a recipe, a photo, or a passing thought, and Openmind
organises it for you: a summary, tags, and the colours in it. Later you
find it by a fragment you remember, a keyword, a colour, or a
half-remembered vibe.

SAVE FROM ANYWHERE
• Share a link, text, or image from Safari or any other app straight to
  Openmind. It saves in place, with no app switch.
• Paste a link, jot a note, or take or choose a photo in Capture.
• No signal? Saves made in the app queue up and sync when you are back
  online.

FIND IT AGAIN
• Search your whole library in plain language, or filter by colour.
• Pin the things you are working with to your Desk.
• Follow feeds and keep the items worth keeping.
• See the places mentioned in your saves on a map.

YOURS, NOT OURS
Openmind is open source (AGPL-3.0). Use the hosted service, or run your
own instance with Postgres and a single binary, and point the app at it.
There is no advertising, no tracking, and no selling of data. Delete any
item, or your whole account, from inside the app.

Sign in with Apple, Google, or an email code. Push notifications for
Lens digests and feed activity are off until you turn them on.

Source code and self-hosting guide:
https://github.com/Rohithgilla12/open-mind
```

**Keywords** (100 char limit, comma-separated, no spaces after commas)

```
bookmark,read later,notes,quotes,save links,second brain,self-hosted,library,ai,tags,search,archive
```

99 characters. Words already in the name and subtitle ("Openmind",
"commonplace", "book", "save") are indexed from there and not repeated,
except "save links", which ranks as a phrase. No competitor names.

**Category**

- Primary: Productivity
- Secondary: Reference

**Support URL:** `https://github.com/Rohithgilla12/open-mind/issues`

There is no support or contact page in `apps/web/app` (only `/privacy`
and `/terms`), so the support URL matches the Chrome listing.

**Marketing URL** (optional): `https://openmind.gilla.fun`

**Privacy Policy URL:** `https://openmind.gilla.fun/privacy`

**Copyright:** `2026 Rohith Gilla`

---

## Age rating

Answer every questionnaire item "None" or "No". Expected result: 4+.

| Question | Answer | Why |
|---|---|---|
| Parental controls, age assurance | No | Not offered |
| Unrestricted web access | No | The app has no browser with an address bar. "Open original" shows a saved link in `SFSafariViewController` (`expo-web-browser`), the same as tapping a link in any reader app. |
| User-generated content | No | Saves are private to the account that made them. Nothing is shared with or shown to other users. |
| Messaging and chat | No | |
| Advertising | No | |
| Violence, sexual content, profanity, horror, drugs, gambling, medical, mature themes | None | The app ships no content of its own |
| Contests, loot boxes, simulated gambling | No | |

If a reviewer reads "Open original" as unrestricted web access, the
honest fallback is to answer Yes and accept the higher rating rather
than argue.

---

## App Privacy (nutrition label)

Must match `ios.privacyManifests` in `apps/mobile/app.json` and
`apps/mobile/targets/share/PrivacyInfo.xcprivacy`.

**Do you or your third-party partners collect data from this app?** Yes.

Declare these types. For every one: used for **App Functionality** only,
**linked** to the user's identity, **not** used for tracking.

| Data type (App Store Connect name) | What it is in Openmind |
|---|---|
| Contact Info → Email Address | The sign-in identity, held by Clerk and stored by the server |
| Contact Info → Name | Apple and Google pass the user's name to Clerk on first sign-in |
| User Content → Photos or Videos | Images the user uploads from Capture or the share sheet |
| User Content → Other User Content | Saved links, notes, quotes, and tags |
| Identifiers → User ID | The account ID the server assigns |
| Identifiers → Device ID | The Expo push token, sent only after the user turns notifications on |

Do **not** declare:

- **Location.** `app/places.tsx` reads the device position only to
  recentre the map, and it never leaves the device. The places on the
  map come from the content of saves, not from the user's location.
- **Diagnostics, usage data, crash data.** No analytics or crash
  reporting SDK is bundled.
- **Search history.** A judgment call. Queries go to the server, and to
  the AI provider for query parsing and re-ranking, only to answer that
  search. The server stores no query text (`jev_decisions` keeps the
  re-rank answers, not the query). Apple exempts data processed only in
  real time, so this stays undeclared. If the configured AI provider
  keeps prompts, declare Search History (App Functionality, linked).

Third-party partners count as collection. Clerk holds the email and
name. Saved text goes to the instance's configured AI provider for
summaries and tags without the user's identity; that is still "Other
User Content, App Functionality".

**Tracking:** No. `NSPrivacyTracking` is false and there are no tracking
domains.

---

## Export compliance

`ITSAppUsesNonExemptEncryption` is already `false` in `app.json`. The app
uses only HTTPS through the system networking stack, which is exempt.
App Store Connect will not ask on each build.

---

## Screenshots

iPhone only, so no iPad set is needed (`ios.supportsTablet` is false). Sizes are from
Apple's [screenshot specifications](https://developer.apple.com/help/app-store-connect/reference/app-information/screenshot-specifications/)
(checked 2026-12-07). iPhone Duo screenshots become required from April 2027
for builds on the iOS 27.1 SDK or later.

| Display | Size (portrait) | Required |
|---|---|---|
| 6.3" (Dynamic Island, medium) | 1206 × 2622 or 1179 × 2556 | Yes, minimum one, up to ten |
| 6.9" (Dynamic Island, large) | 1320 × 2868 (1290 × 2796 also accepted) | Optional; upload it so Pro Max phones get full resolution |

Captured from the iPhone 18 Pro Max simulator (exactly 1320 × 2868)
against the seeded demo account, never a real library, then framed with
one caption at 1320 × 2868. The demo content is public domain, so the
screenshots carry no third-party rights.

Rules from Apple's
[App Store asset best practices](https://developer.apple.com/app-store/asset-best-practices/)
that shape the set:

- **Show the real app, current UI.** Shoot only after enrichment runs, so
  cards show AI titles, tags, and summaries, never "ENRICHING…".
- **Lead with the best features.** The first three appear in search
  results, so they carry the pitch: Library, share sheet, colour filter.
- **One short caption that adds to the picture**, not a sentence that
  describes it. No second line.
- **No URLs, pricing, copyright symbols, or other platforms' logos or
  names.** So: no "Send to Kindle" pill (it shows only on items with a
  URL, so the detail shot uses a note); no Wikipedia, GitHub, or
  Gutenberg cards in view, not even a domain on a card edge; share from
  Photos rather than a third-party web page in Safari.
- **4+ content**, a clear focal point kept away from the edges.
- **Check in App Store Connect's preview** before submitting.

| # | Screen | Caption |
|---|---|---|
| 1 | Library | A home for everything you notice. |
| 2 | Share sheet over Photos, Openmind selected | Save it without leaving. |
| 3 | Library filtered by a palette colour | Remember the blue one? |
| 4 | Search for "landscape" finding two paintings by meaning | Find it by a fragment. |
| 5 | Note detail: AI title, summary, tags | Every save, kept whole. |
| 6 | Desk with Earthrise, the wave, and two notes | Keep this week close. |
| 7 | Capture with a typed note, keyboard hidden | Catch it before it goes. |

There is no places shot: place extraction runs only on social-video saves,
and the demo account has none.

The framed set (2026-12-05) lives outside the repo: `app-store-6.9/`
(1320 × 2868), `app-store-6.3/` (1206 × 2622, scaled
from the 6.9" frames), `play/` (1080 × 1920), `play-feature-graphic.png`
(1024 × 500), the raw captures in `raw/`, and `make-frames.py`, which
re-renders the frames from the raw captures with headless Chrome. Retake
the raws, not the frames, when the UI changes.

Not done yet: an app preview video (optional, up to three) and a layered
Liquid Glass icon from Icon Composer (recommended, not required; the
current icon is a flat 1024 PNG).

---

## App Review notes

Paste into **App Review Information → Notes**. Fill the placeholder in
App Store Connect only; never commit a real key.

```
Thank you for reviewing Openmind.

SIGNING IN
The email option sends a one-time code, which you cannot receive. Please
use the demo account instead, which is seeded with sample saves:

1. On the sign-in screen, tap "Connect a different instance or enter a
   code" at the bottom.
2. Leave Instance URL as https://openmind.gilla.fun (it is filled in).
3. Paste this key into the API TOKEN field:
   <OMK_DEMO_KEY_PLACEHOLDER>
4. Tap "Validate & save", then open the Library tab.

Sign in with Apple also works and creates a fresh, empty account.

ACCOUNT DELETION (5.1.1(v))
Settings tab, bottom of the screen: "Delete account". It asks twice and
then permanently deletes the account and all of its data on the server.
Please try it with an account you created through Sign in with Apple, so
the seeded demo account stays available for any follow-up review.

SHARE EXTENSION
Openmind saves from other apps without opening itself:
1. Sign in to the app first (the extension uses the app's connection).
2. In Safari, open any web page and tap Share.
3. Choose Openmind (if it is not listed, tap More and enable it).
4. A "Saved to Openmind" card appears over Safari. The page shows up at
   the top of the Library tab within a few seconds.
Text and single images can be shared the same way, for example from
Photos.

PERMISSIONS
- Photos and camera: only when you tap Choose photo or Take photo in
  Capture.
- Location (when in use): only when you tap the locate button on the
  places map (Library, "Map" at the top right). It recentres the map and
  is never sent to our server.
- Notifications: only when you turn on the switch in Settings.

Openmind is open source: https://github.com/Rohithgilla12/open-mind
```

Also fill **Sign-in required: Yes** with username `api-key` and the same
key as the password; the notes above explain how to use it.

---

## EAS submit configuration

`eas.json` keeps `submit.production` empty so nothing fake is committed.
Once the App Store Connect API key exists, fill it like this (the `.p8`
file lives outside the repo, for example in 1Password, and is read from
disk at submit time):

```jsonc
// eas.json
"submit": {
  "production": {
    "ios": {
      "ascAppId": "<numeric Apple ID from App Store Connect → App Information>",
      "ascApiKeyPath": "<absolute path to AuthKey_XXXXXXXXXX.p8, never inside the repo>",
      "ascApiKeyIssuerId": "<issuer UUID from Users and Access → Integrations>",
      "ascApiKeyId": "<10-character key ID>"
    }
  }
}
```

With those set, `eas submit -p ios --profile production` runs without an
Apple ID prompt. Interactive Apple ID automation once locked the account,
so submissions go through the API key only.

---

## Before submitting (human-only)

- [ ] Create the App Store Connect app record: name above, bundle ID
      `fun.gilla.openmind`, SKU of your choice, primary language
      English (UK).
- [x] Clerk production: the Native API is on, and the iOS app
      (`7D2V3RM56T` / `fun.gilla.openmind`) and Android app are registered
      under Native applications. The Apple connection carries `bundle_id`.
- [ ] Clerk production: turn the **Apple** connection on. It is off on
      purpose. With no Apple Services ID, enabling it puts an Apple button
      on the web sign-in and on the hosted sign-up page that ends at
      Apple's "Invalid OAuth Client Request" (checked 2026-12-05). In the
      Apple Developer portal, create a Services ID (return URL
      `https://clerk.openmind.gilla.fun/v1/oauth_callback`) and a Sign in
      with Apple key (.p8, into 1Password). Then run
      `clerk config patch --instance prod` with `connection_oauth_apple`
      set to `enabled: true`, `client_id`, `client_secret` (the .p8
      contents), `key_id`, and `team_id` `7D2V3RM56T`. Do this before the
      iOS build goes to review, or the app's Apple button fails at the
      token exchange.
- [x] `CLERK_SECRET_KEY` reaches the api container in production
      (deployed 2026-12-05), so `DELETE /api/account` removes the Clerk
      user as well as the data.
- [x] Demo account `appreview@gilla.fun` exists in production, seeded
      with 20 public-domain saves: paintings from The Met's Open Access
      collection, NASA's Earthrise, quotes from Seneca, Marcus Aurelius,
      Montaigne, and Emerson, notes, and Project Gutenberg links. Its
      `omk_` key is named "App Review" in web Settings. The key goes into
      App Store Connect only; it is not in this repo. The account was
      made through Clerk's backend API, so sign in as it with the key,
      not an email code.
- [x] `/privacy` covers in-app deletion and Apple/Google names
      (deployed 2026-12-05).
- [ ] Enrichment works in production. Since 2026-11-14 every
      `enrich_item` job fails with Gemini `402 prepayment credits
      depleted`. The demo account was enriched on 2026-12-05 through a
      temporary stopgap (see `TODO.md`), so the reviewer sees finished
      cards, but production is back on `noop`: anything the reviewer
      saves stays without a summary or tags until Gemini is topped up.
- [ ] Upload `app-store-6.3/` to the required 6.3" slot and `app-store-6.9/`
      to the 6.9" slot.
- [ ] Fill the App Privacy questionnaire exactly as above, and the age
      rating questionnaire.
- [ ] Create an App Store Connect API key (Users and Access →
      Integrations → App Store Connect API, role App Manager), store the
      `.p8` in 1Password, and fill `submit.production` in `eas.json` as
      shown above.
- [ ] Upload with `eas build -p ios --profile production` then
      `eas submit -p ios --profile production`. Watch the processing
      email for ITMS-90683 (missing purpose string). The build drops the
      always-location and motion strings because the app never requests
      them; if Apple's binary scan still asks for them, restore them in
      `app.json` with honest text rather than leaving the upload blocked.
