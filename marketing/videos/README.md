# Openmind videos

Launch and feature videos, written as HTML and rendered to MP4 with
[HyperFrames](https://hyperframes.heygen.com) (Apache-2.0). Rendering runs
locally and is free; nothing here needs a HeyGen account.

This folder is not part of the pnpm workspace or Turborepo, so CI never builds
it. Rendered files land in `renders/` and are not committed.

## Requirements

- Node.js 22.19 or later
- FFmpeg (`brew install ffmpeg`, or `apt-get install ffmpeg`)
- The first render downloads a pinned Chrome into HyperFrames' cache. If it
  says `~/.cache` "can be changed by another user account", point it at a
  private folder: `export HYPERFRAMES_CACHE_DIR=~/.hyperframes-cache` (create it
  with `chmod 700`).

## Layout

Each video is its own HyperFrames project folder, because `check`, `snapshot`
and `preview` work on one project's `index.html`.

| Path | What it is |
| --- | --- |
| `launch-teaser/` | The launch teaser: hook, save, find, Drift, end card. 22 s, 1920×1080. |
| `brand.css` | Palette, fonts, and shared pieces (`.meta`, `.headline`, `.shot`, `.dots`). Mirrors `packages/ui/src/tokens.ts`; that file wins if they differ. |
| `_template.html` | The one-scene starting point `new-video.sh` copies. |
| `new-video.sh` | Creates a new video folder. |
| `CLAUDE.md` / `AGENTS.md` | Rules for agents editing compositions. |

Every video folder links `brand.css` from here and `assets/marketing` to
`apps/web/public/marketing`, so videos use the same screenshots as the landing
page. Retake those and every video picks them up.

## Commands

Run these from this folder; the video's folder name comes after `--`.

```bash
npm run new -- feature-lenses            # 1920x1080; add "portrait" or "square"
npm run dev -- launch-teaser             # live preview in HyperFrames Studio
npm run check -- launch-teaser           # lint, runtime, layout, contrast, motion
npm run snapshot -- launch-teaser --at 0,5,10   # PNG frames to look at first
npm run render -- launch-teaser -o renders/launch-teaser.mp4
npm run render -- launch-teaser --format gif --fps 15 -o renders/launch-teaser.gif
```

The scripts set `HYPERFRAMES_NO_TELEMETRY=1`. `npm run share` uploads a render
to HeyGen for review, so it stays an explicit choice.

## Making a feature video

1. `npm run new -- feature-<name>` (add `portrait` for Reels, Shorts and
   TikTok). Portrait text sits in the upper third, inside the area those apps
   leave clear of their buttons.
2. Edit `feature-<name>/index.html`. Scenes are `.clip` sections with
   `data-start` and `data-duration`, animated on the one paused GSAP timeline
   using absolute times. `launch-teaser/index.html` shows a five-scene film.
3. `npm run check -- feature-<name>`, then look at a few frames with
   `npm run snapshot`, then render.

## Working with an AI agent

HyperFrames publishes agent skills that know its render contract, a block
catalogue, and audio mixing. Install them yourself; agents are told not to:

```bash
npx hyperframes skills update      # core skills, installed globally
# or, in Claude Code:
claude plugin marketplace add heygen-com/hyperframes
claude plugin install hyperframes@hyperframes
```

Then ask, for example: "Using /hyperframes, turn feature-lenses into a
15-second video about Lenses, reusing brand.css."

## Known gaps

- The teaser is silent. `check` warns about it; add a music bed or a voiceover
  as an `<audio>` clip (see `npx hyperframes docs data-attributes`).
- The product screenshots still show "Self-hosted · Single-user mode" in the
  sidebar footer. Retake them signed in to the hosted instance.
- `check` suggests moving each scene into its own sub-composition file. That
  only matters for editing in Studio's timeline; renders are unaffected.
