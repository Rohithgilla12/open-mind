# Google Play submission: Openmind for Android

Copy for the Play Console store listing, plus the Data safety and content
rating answers. Field limits are Play Console's as of 2026-12; confirm
against the live form. The iOS counterpart is
`docs/20261205-app-store-listing.md`; keep the two in step.

Build: `apps/mobile`, version `1.0.0`, package `fun.gilla.openmind`.
Play needs an Android App Bundle, not the sideload APK the `preview`
profile makes: `eas build -p android --profile production`.

---

## Store listing

**App name** (30 char limit)

```
Openmind: Commonplace Book
```

Same as the App Store name, for the same trademark reason.

**Short description** (80 char limit)

```
Save links, notes, photos, and quotes. Find them later by a word or a colour.
```

77 characters.

**Full description** (4,000 char limit)

```
Openmind is a commonplace book for everything you come across. Save an article, a quote, a recipe, a photo, or a passing thought, and Openmind organises it for you: a summary, tags, and the colours in it. Later you find it by a fragment you remember, a keyword, a colour, or a half-remembered vibe.

SAVE FROM ANYWHERE
• Share a link, text, or image from Chrome or any other app straight to Openmind.
• Paste a link, jot a note, or take or choose a photo in Capture.
• No signal? Saves made in the app queue up and sync when you are back online.

FIND IT AGAIN
• Search your whole library in plain language, or filter by colour.
• Pin the things you are working with to your Desk.
• Follow feeds and keep the items worth keeping.
• See the places mentioned in your saves on a map.

YOURS, NOT OURS
Openmind is open source (AGPL-3.0). Use the hosted service, or run your own instance with Postgres and a single binary, and point the app at it. There is no advertising, no tracking, and no selling of data. Delete any item, or your whole account, from inside the app.

Sign in with Google or an email code. Notifications for Lens digests and feed activity are off until you turn them on.

Source code and self-hosting guide: https://github.com/Rohithgilla12/open-mind
```

The App Store copy mentions Sign in with Apple and Safari; this one says
Google and Chrome instead.

**Category:** Productivity. **Tags:** Note taking, Bookmarks (pick the
closest Play offers).

**Contact details**

- Website: `https://openmind.gilla.fun`
- Email: the production `CONTACT_EMAIL` address (Play requires one and
  shows it publicly)
- Privacy policy: `https://openmind.gilla.fun/privacy`

---

## Graphics

| Asset | Size | Source |
|---|---|---|
| App icon | 512 × 512 PNG, 32-bit | Downscale `apps/mobile/assets/icon.png` (1024) |
| Feature graphic | 1024 × 500 PNG or JPEG, required | `play-feature-graphic.png` in the screenshot set |
| Phone screenshots | 2 to 8; each side 320 to 3,840 px; long side at most twice the short side | `play/` folder of the screenshot set, 1080 × 1920 |

Raw phone captures are about 9:20, which breaks the 2:1 rule, so Play
gets the framed 9:16 set rather than the raw captures.

---

## Data safety

Must agree with the App Store privacy label and `/privacy`.

**Does your app collect or share any of the required user data types?**
Yes.

**Is all of the user data collected by your app encrypted in transit?**
Yes. The hosted service at `https://openmind.gilla.fun` accepts HTTPS
only. Someone who points the app at a server they host themselves picks
that server's transport, and that data goes to their infrastructure, not
to us.

**Do you provide a way for users to request that their data is deleted?**
Yes. In-app: Settings → Delete account. Web: sign in at
`https://openmind.gilla.fun/settings/devices` → Delete account. Play
also asks for a **delete-account URL** that works without the app; use
`https://openmind.gilla.fun/settings/devices` (the privacy policy at
`/privacy` describes the same path).

Declare as **collected**, not shared. Transfers to service providers
acting for the app (Clerk for sign-in, the AI provider for summaries) are
not "sharing" in Play's definition.

| Category → type | Collected | Required or optional | Purpose |
|---|---|---|---|
| Personal info → Email address | Yes | Required | Account management |
| Personal info → Name | Yes | Optional (Google sign-in passes it) | Account management |
| Personal info → User IDs | Yes | Required (the sign-in provider's user ID, stored with the account) | Account management |
| Files and docs → Files and docs | Yes | Optional (PDFs and documents shared into the app are stored) | App functionality |
| Photos and videos → Photos | Yes | Optional | App functionality |
| App activity → Other user-generated content | Yes | Required | App functionality |
| Device or other IDs → Device or other IDs | Yes | Optional (push token, after the user turns notifications on) | App functionality |

Not collected: location (it only recentres the map on the device),
contacts, financial info, health, messages, audio,
calendar, web browsing history, app info and performance, search
history (same real-time reasoning as the App Store label).

**Is data processed ephemerally?** No for the types above; they are
stored.

---

## Content rating (IARC questionnaire)

Category: **Utility, productivity, communication, or other**. Answer No
to every content question (violence, sexuality, language, controlled
substances, gambling, user-to-user interaction, sharing location with
other users, digital purchases). Saves are private to the account, so
there is no user interaction. Expected: Everyone / PEGI 3 / USK 0.

---

## App access (for Play's reviewers)

Choose **All or some functionality is restricted** and add one set of
instructions. Fill the key in Play Console only; never commit it.

```
Sign in with the demo account, which is seeded with sample saves:
1. On the sign-in screen, tap "Connect a different instance or enter a code".
2. Instance URL: https://openmind.gilla.fun
3. API token: <OMK_DEMO_KEY_PLACEHOLDER>
4. Tap "Validate & save", then open the Library tab.
```

Username field: `api-key`. Password field: the same key.

---

## Other declarations

- **Ads:** No.
- **Target audience:** 18 and over (avoids the Families policy; the app
  is not aimed at children).
- **News app:** No.
- **Government app:** No.
- **Financial features:** None.
- **Health:** None.

---

## Before submitting (human-only)

- [ ] Create the Play Console app (default language English (United
      Kingdom), app, free).
- [ ] Build an AAB: `eas build -p android --profile production`. Check
      `eas.json` has an Android `production` profile building
      `app-bundle`.
- [ ] Enrichment works in production. Gemini credits ran out on
      2026-11-14 and production runs `noop` until they are topped up, so
      new saves get no summary or tags, which the listing promises. Same
      blocker as the App Store checklist; see `TODO.md`.
- [x] `GOOGLE_MAPS_ANDROID_API_KEY` is in the EAS **production**
      environment as well as preview (added 2026-12-05); without it
      `app.config.js` omits the key and the map is blank.
- [ ] Enrol in Play App Signing and add its SHA-1 to the Google Maps
      Android key restriction, or the places map renders blank for Play
      installs (the EAS upload key's SHA-1 alone is not enough).
- [ ] Review the merged Android permissions in the built AAB. If
      `READ_MEDIA_IMAGES` is present, either remove it (the system photo
      picker needs no permission) or fill Play's photo and video
      permissions declaration.
- [ ] New personal developer accounts must run a closed test with at
      least 12 testers for 14 days before production access. Plan the
      internal and closed tracks first.
- [ ] Fill the store listing, Data safety, content rating, app access,
      and ads sections as above, then upload the AAB.
