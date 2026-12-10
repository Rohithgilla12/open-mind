// Public landing served at "/" for anonymous visitors (middleware rewrite).
// Exists so the homepage explains the product without requiring sign-in —
// needed by humans and by Google's OAuth branding verification alike.
//
// Audience: people who might use the hosted service, not people who want to
// run a server. Self-hosting is one pricing column, one FAQ answer, and a
// footer link; the pitch is the product.
//
// Deliberately a static server component: no client JS, no interactivity
// beyond links and <details>, so an anonymous first paint stays cheap.
// Layout-only styles that need media queries live in globals.css under the
// `.lp-` prefix.
//
// Every claim here is meant to describe shipped behaviour on the hosted
// instance. Features that depend on server config we can't promise (Send to
// Kindle needs SMTP) are left off. Pricing reads "early access" until
// BILLING_LIVE is flipped, which happens at billing switch-on (when the API has
// REVENUECAT_* set): don't show numbers before there's a way to pay them.
import { tokens } from "@openmind/ui";

// Flip to true at billing switch-on. The hero note, pricing, FAQ, and final
// call to action all follow. Prices match the store and web checkout products.
const BILLING_LIVE: boolean = false;
const FREE_ALLOWANCE = 200;
const PRO_MONTHLY = "$4.99";
const PRO_ANNUAL = "$39.99";
const FREE_LINE = BILLING_LIVE
  ? `Free for your first ${FREE_ALLOWANCE} saves`
  : "Free during early access";

export const metadata = {
  title: "Openmind — save anything, find it by a fragment",
  description: `A commonplace book for everything you notice. Save links, notes, quotes, and photos in a second; Openmind summarises, tags, and organises them so you can find anything again by a word, a colour, or a vibe. ${FREE_LINE}.`,
};

const REPO = "https://github.com/Rohithgilla12/open-mind";
const SELF_HOST_GUIDE = `${REPO}#quickstart`;

// Flip these to the store URLs when each listing goes live; the capture
// panels, hero note and FAQ all follow.
const IOS_APP_URL: string | null = null;
const EXTENSION_URL: string | null = null;

function Mark({ size = 30 }: { size?: number }) {
  return (
    <img
      src="/marketing/mark.svg"
      width={size}
      height={size}
      alt=""
      style={{ display: "block", borderRadius: size * 0.235 }}
    />
  );
}

function SectionHead({
  id,
  label,
  title,
  lede,
}: {
  id?: string;
  label: string;
  title: string;
  lede?: string;
}) {
  return (
    <div id={id} className="lp-act">
      <p className="meta">{label}</p>
      <h2 className="serif lp-h2">{title}</h2>
      {lede ? <p style={{ ...prose, maxWidth: "60ch", margin: "12px 0 0" }}>{lede}</p> : null}
    </div>
  );
}

function Feature({
  eyebrow,
  title,
  body,
  shot,
  alt,
  flip = false,
}: {
  eyebrow: string;
  title: string;
  body: React.ReactNode;
  shot: string;
  alt: string;
  flip?: boolean;
}) {
  return (
    <section className={`lp-feature${flip ? " lp-feature-flip" : ""}`}>
      <div className="lp-feature-copy">
        <p className="meta" style={{ marginBottom: 10 }}>
          {eyebrow}
        </p>
        <h3 className="serif lp-h3">{title}</h3>
        <div style={prose}>{body}</div>
      </div>
      <img className="lp-shot" src={shot} alt={alt} loading="lazy" />
    </section>
  );
}

function Panel({
  label,
  title,
  status,
  children,
}: {
  label: string;
  title: string;
  status?: { text: string; live: boolean };
  children: React.ReactNode;
}) {
  return (
    <div className="lp-panel">
      <div style={{ display: "flex", alignItems: "center", gap: 8, marginBottom: 8 }}>
        <p className="meta" style={{ margin: 0 }}>
          {label}
        </p>
        {status ? (
          <span className={`lp-status${status.live ? " lp-status-live" : ""}`}>{status.text}</span>
        ) : null}
      </div>
      <h4 className="lp-h4">{title}</h4>
      <div style={{ ...prose, fontSize: 14 }}>{children}</div>
    </div>
  );
}

function Step({ n, title, children }: { n: number; title: string; children: React.ReactNode }) {
  return (
    <div className="lp-step">
      <span className="lp-step-n" aria-hidden="true">
        {n}
      </span>
      <h4 className="lp-h4">{title}</h4>
      <p style={{ ...prose, fontSize: 14.5, margin: 0 }}>{children}</p>
    </div>
  );
}

function Plan({
  name,
  price,
  note,
  features,
  cta,
  featured = false,
}: {
  name: string;
  price: string;
  note: string;
  features: string[];
  cta?: { href: string; label: string };
  featured?: boolean;
}) {
  return (
    <div className={`lp-plan${featured ? " lp-plan-featured" : ""}`}>
      <p className="meta" style={{ margin: 0 }}>
        {name}
      </p>
      <p className="serif lp-price">{price}</p>
      <p style={{ ...prose, fontSize: 14, margin: "0 0 18px" }}>{note}</p>
      <ul className="lp-ticks">
        {features.map((f) => (
          <li key={f}>{f}</li>
        ))}
      </ul>
      {cta ? (
        <a href={cta.href} className={featured ? "lp-cta lp-cta-block" : "lp-cta-ghost lp-cta-block"}>
          {cta.label}
        </a>
      ) : null}
    </div>
  );
}

function Faq({ q, children }: { q: string; children: React.ReactNode }) {
  return (
    <details className="lp-faq">
      <summary>{q}</summary>
      <div style={{ ...prose, padding: "0 0 18px" }}>{children}</div>
    </details>
  );
}

function storeStatus(url: string | null) {
  return url ? { text: "Available", live: true } : { text: "Coming soon", live: false };
}

export default function WelcomePage() {
  return (
    <>
      <header className="lp-header">
        <div className="lp-wrap lp-header-row">
          <a
            href="/"
            aria-label="Openmind home"
            style={{ display: "flex", alignItems: "center", gap: 10, color: "inherit", textDecoration: "none" }}
          >
            <Mark />
            <span className="serif lp-wordmark">Openmind</span>
          </a>
          <span style={{ flex: 1 }} />
          <nav className="lp-nav" aria-label="Page sections">
            <a href="#how">How it works</a>
            <a href="#features">Features</a>
            <a href="#pricing">Pricing</a>
            <a href="#faq">FAQ</a>
          </nav>
          <a href="/login" className="lp-signin">
            Sign in
          </a>
          <a href="/login" className="lp-cta lp-cta-sm">
            Get started
          </a>
        </div>
      </header>

      <main>
        {/* ---------------------------------------------------------- hero */}
        <div className="lp-wrap lp-hero">
          <p className="meta">A commonplace book for everything you notice</p>
          <h1 className="serif lp-hero-title" style={{ marginTop: 14 }}>
            A home for everything
            <br />
            worth keeping.
          </h1>
          <p className="lp-lede">
            Save a link, a note, a quote, or a photo in a second. Openmind reads
            each one, sums it up, tags it, and notes its colours, so later you
            can find it by whatever you remember: a word, a colour, a
            half-remembered idea.
          </p>
          <div style={{ display: "flex", gap: 12, flexWrap: "wrap" }}>
            <a href="/login" className="lp-cta">
              Get started free
            </a>
            <a href="#how" className="lp-cta-ghost">
              See how it works
            </a>
          </div>
          <p className="lp-reassure">
            {FREE_LINE} · No card needed ·{" "}
            {IOS_APP_URL ? (
              <a href={IOS_APP_URL} style={link}>
                Get the iPhone app
              </a>
            ) : (
              "iPhone app coming soon"
            )}
          </p>
          <img
            className="lp-shot"
            src="/marketing/the-mind.jpg"
            alt="Openmind's library: a masonry grid of saved articles, quotes, books and images, each card showing the colours extracted from it"
          />
        </div>

        {/* -------------------------------------------------- how it works */}
        <div className="lp-wrap">
          <SectionHead id="how" label="How it works" title="You save it. Openmind does the filing." />
          <div className="lp-grid3" style={{ marginTop: 28 }}>
            <Step n={1} title="Save it">
              One click in your browser, the share sheet on your phone, or a
              quick note. Saving is instant; nothing waits on the AI.
            </Step>
            <Step n={2} title="It sorts itself">
              In the background, each save gets a summary, tags, and its colours,
              and every article is kept as a clean copy. No folders to look after.
            </Step>
            <Step n={3} title="Find it by a fragment">
              Search the way you remember: a phrase, a topic, a colour. Or let
              Drift bring back something you had forgotten.
            </Step>
          </div>
        </div>

        {/* ------------------------------------------------------ features */}
        <div className="lp-wrap">
          <SectionHead id="features" label="Features" title="Built for finding things again" />

          <Feature
            eyebrow="Search"
            title="Remember the blue one?"
            body={
              <>
                <p style={p}>
                  You rarely remember the title. You remember it was blue, or
                  about sleep, or something a friend sent in March. Search
                  matches what you meant as well as what you typed, so a
                  half-remembered phrase still finds it.
                </p>
                <p style={p}>
                  Every save keeps its colours. Tap a swatch to see everything
                  that looks like it.
                </p>
              </>
            }
            shot="/marketing/search-colour.jpg"
            alt="Colour search: a cobalt swatch is selected and the library has filtered to items whose palette contains that blue"
          />

          <Feature
            eyebrow="Reader"
            title="Read without the clutter"
            body={
              <>
                <p style={p}>
                  Openmind keeps a clean copy of every article you save. It opens
                  without banners, pop-ups, or cookie walls, and it stays readable
                  even if the original page disappears.
                </p>
                <p style={p}>
                  Highlight a line and it becomes its own quote card, linked back
                  to where it came from.
                </p>
              </>
            }
            shot="/marketing/reader.jpg"
            alt="The reader view showing an article with its summary, tags, highlighted passages and related items"
            flip
          />

          <Feature
            eyebrow="Drift"
            title="The opposite of a reading backlog"
            body={
              <>
                <p style={p}>
                  Most read-later apps turn saving into a to-do list. Drift
                  brings back a few forgotten saves each day, one at a time.
                  Keep one on your Desk, or let it go.
                </p>
                <p style={p}>No streaks, no unread counts, no badges asking for attention.</p>
              </>
            }
            shot="/marketing/drift.jpg"
            alt="Drift: a single resurfaced card on a dark backdrop, with Let go and Keep on my desk actions"
          />

          <Feature
            eyebrow="Desk"
            title="Keep this week close"
            body={
              <p style={p}>
                A small board for what's on your mind right now. Pin from
                anywhere, from the library, the reader, or Drift, and unpin when
                you're done. It stays small on purpose.
              </p>
            }
            shot="/marketing/desk.jpg"
            alt="The Desk: a board of pinned cards including a quote, a note, an article and a colour study"
            flip
          />

          <Feature
            eyebrow="Lenses"
            title="Collections that fill themselves"
            body={
              <p style={p}>
                A Lens is a saved search, not a folder. Set one up for a topic, a
                colour, or a kind of thing, and new saves land in it on their own.
                Nothing to file, nothing to maintain.
              </p>
            }
            shot="/marketing/lens.jpg"
            alt="A Lens named Typography showing the items its saved search currently matches"
          />

          <Feature
            eyebrow="Import"
            title="Bring your library with you"
            body={
              <>
                <p style={p}>
                  Moving from Pocket, Raindrop, Instapaper, Pinboard, or
                  Omnivore? Upload your export, or your browser bookmarks, and
                  everything is sorted in the background. Raindrop can connect
                  directly, with no export file.
                </p>
                <p style={p}>
                  Links you already have are skipped, so importing twice is safe.
                </p>
              </>
            }
            shot="/marketing/import.jpg"
            alt="The import screen listing supported formats including browser bookmarks, Pocket, Raindrop and Omnivore"
            flip
          />

          <p className="meta" style={{ margin: "36px 0 14px" }}>
            And also
          </p>
          <div className="lp-grid3">
            <Panel label="Places" title="Saved somewhere, put on a map">
              Save a reel about a café and the places named in it are pinned on a
              map you can come back to.
            </Panel>
            <Panel label="Feeds" title="Follow sites without an inbox">
              New posts from the sites you follow flow past. Keep the ones worth
              keeping; there's no unread count to clear.
            </Panel>
            <Panel label="AI assistants" title="Ask Claude about your library">
              Connect Claude, or any app that supports MCP, and it can search,
              save, and pin for you.
            </Panel>
          </div>
        </div>

        {/* ------------------------------------------------------- capture */}
        <div className="lp-wrap">
          <SectionHead
            id="apps"
            label="Everywhere you are"
            title="Save it the moment you see it"
          />
          <div className="lp-grid3" style={{ marginTop: 24 }}>
            <Panel label="Web" title="Your whole library" status={{ text: "Available", live: true }}>
              Search, read, Drift, Desk, and Lenses, in any browser on any
              computer.
            </Panel>
            <Panel label="iPhone" title="Share from any app" status={storeStatus(IOS_APP_URL)}>
              Share from Safari, Photos, or anywhere else and it saves in place.
              Photos added offline upload when you're back.
              {IOS_APP_URL ? (
                <>
                  {" "}
                  <a href={IOS_APP_URL} style={link}>
                    Get it on the App Store
                  </a>
                </>
              ) : null}
            </Panel>
            <Panel label="Browser extension" title="One click, any page" status={storeStatus(EXTENSION_URL)}>
              Save the page you're on, or right-click a passage or an image.
              Chrome, Edge, Brave, and Firefox.
              {EXTENSION_URL ? (
                <>
                  {" "}
                  <a href={EXTENSION_URL} style={link}>
                    Add to your browser
                  </a>
                </>
              ) : null}
            </Panel>
          </div>
        </div>

        {/* --------------------------------------------------------- trust */}
        <div className="lp-wrap">
          <SectionHead id="trust" label="Yours, not ours" title="Private by default. Yours to take with you." />
          <div className="lp-grid4" style={{ marginTop: 24 }}>
            <Panel label="Privacy" title="No ads, no trackers">
              No advertising, no analytics trackers, and your data is never sold.
            </Panel>
            <Panel label="Visibility" title="Only you can see it">
              Your saves belong to your account alone. Nothing is shared or made
              public.
            </Panel>
            <Panel label="Portability" title="Leave whenever you like">
              Export your whole library as JSON, article text included. Delete
              your account from Settings and it's gone.
            </Panel>
            <Panel label="Open source" title="Nothing hidden">
              Every line of Openmind is public on{" "}
              <a href={REPO} style={link}>
                GitHub
              </a>
              .
            </Panel>
          </div>
        </div>

        {/* ------------------------------------------------------- pricing */}
        <div className="lp-wrap">
          {BILLING_LIVE ? (
            <>
              <SectionHead
                id="pricing"
                label="Pricing"
                title="Start free. Upgrade when your Mind outgrows it."
                lede="Every save is kept on every plan. Pro is for when you want the AI on all of them, and your library is always yours to export."
              />
              <div className="lp-plans">
                <Plan
                  name="Free"
                  price="$0"
                  note={`AI on your first ${FREE_ALLOWANCE} saves.`}
                  features={[
                    `Summaries, tags, and search by meaning on ${FREE_ALLOWANCE} saves`,
                    `Keep saving past ${FREE_ALLOWANCE}: new saves wait for Pro, nothing is lost`,
                    "Reader, highlights, Drift, Desk, and Lenses",
                    "Import from Pocket, Raindrop, and more",
                    "No card needed",
                  ]}
                  cta={{ href: "/login", label: "Get started free" }}
                />
                <Plan
                  featured
                  name="Pro"
                  price={`${PRO_MONTHLY}/month`}
                  note={`or ${PRO_ANNUAL} a year, a third off.`}
                  features={[
                    "AI on every save, with no limit",
                    "RSS feeds summarised and tagged",
                    "Saves waiting from the free plan are processed straight away",
                    "One subscription across web, iPhone, and Android",
                    "Export your library at any time",
                  ]}
                  cta={{ href: "/login", label: "Start free, upgrade any time" }}
                />
                <Plan
                  name="Self-hosted"
                  price="Free"
                  note="Prefer to run it yourself? Openmind is open source."
                  features={[
                    "Your server, your database",
                    "Bring your own AI provider, or none",
                    "AGPL-3.0 licence",
                  ]}
                  cta={{ href: SELF_HOST_GUIDE, label: "Self-hosting guide" }}
                />
              </div>
            </>
          ) : (
            <>
              <SectionHead
                id="pricing"
                label="Pricing"
                title="Free while we're in early access"
                lede="Use everything in Openmind at no cost while we build it out. Paid plans are on the way, and your library is always yours to export."
              />
              <div className="lp-plans">
                <Plan
                  featured
                  name="Early access"
                  price="Free"
                  note="Everything in Openmind, hosted for you."
                  features={[
                    "AI summaries, tags, and colours on every save",
                    "Search by meaning, keyword, or colour",
                    "Reader, highlights, Drift, Desk, and Lenses",
                    "Import from Pocket, Raindrop, and more",
                    "No card needed",
                  ]}
                  cta={{ href: "/login", label: "Get started free" }}
                />
                <Plan
                  name="Pro"
                  price="Coming soon"
                  note="Paid plans arrive after early access."
                  features={[
                    "Everything in early access",
                    "Export your library at any time, on any plan",
                  ]}
                />
                <Plan
                  name="Self-hosted"
                  price="Free"
                  note="Prefer to run it yourself? Openmind is open source."
                  features={[
                    "Your server, your database",
                    "Bring your own AI provider, or none",
                    "AGPL-3.0 licence",
                  ]}
                  cta={{ href: SELF_HOST_GUIDE, label: "Self-hosting guide" }}
                />
              </div>
            </>
          )}
        </div>

        {/* ----------------------------------------------------------- FAQ */}
        <div className="lp-wrap">
          <SectionHead id="faq" label="FAQ" title="Questions" />
          <div className="lp-faqs">
            <Faq q="Is Openmind free?">
              {BILLING_LIVE ? (
                <>
                  You can start free, with no card. Your first {FREE_ALLOWANCE} saves
                  get AI summaries, tags, and search by meaning. Past that, saves
                  still land and wait for Pro, at {PRO_MONTHLY} a month or{" "}
                  {PRO_ANNUAL} a year. You can export your whole library at any
                  time, on any plan.
                </>
              ) : (
                <>
                  Yes, while we're in early access, and no card is needed. Paid
                  plans are coming. Whatever happens, you can export your whole
                  library at any time.
                </>
              )}
            </Faq>
            <Faq q="Is there an iPhone app?">
              {IOS_APP_URL ? (
                <>
                  Yes.{" "}
                  <a href={IOS_APP_URL} style={link}>
                    Get it on the App Store
                  </a>
                  . Share from any app and it saves in place.
                </>
              ) : (
                <>
                  It's on its way to the App Store. Until then, the web app works
                  in any browser, including on your phone.
                </>
              )}
            </Faq>
            <Faq q="What does the AI do with my saves?">
              It reads each save to write a short summary, suggest tags, and pick
              out colours and places. That happens after you save, so saving is
              always instant. The AI provider receives the content it needs, not
              who you are. More in the{" "}
              <a href="/privacy" style={link}>
                privacy policy
              </a>
              .
            </Faq>
            <Faq q="Can I bring my bookmarks from somewhere else?">
              Yes: Pocket, Raindrop, Instapaper, Pinboard, Omnivore, browser
              bookmarks, a CSV, or a plain list of links. Links you already have
              are skipped.
            </Faq>
            <Faq q="Who can see what I save?">
              Only you. There are no public profiles and no sharing, and nothing
              you save is shown to anyone else.
            </Faq>
            <Faq q="Can I run Openmind on my own server?">
              Yes. Openmind is open source under AGPL-3.0, and the{" "}
              <a href={SELF_HOST_GUIDE} style={link}>
                self-hosting guide
              </a>{" "}
              covers running it with Docker and your own AI provider.
            </Faq>
          </div>
        </div>

        {/* ----------------------------------------------------- final CTA */}
        <div className="lp-wrap">
          <div className="lp-band">
            <h2 className="serif lp-h2" style={{ color: tokens.color.paper, margin: 0 }}>
              Start keeping what you notice.
            </h2>
            <p style={{ ...prose, color: "rgba(244,240,230,.72)", margin: "12px 0 26px" }}>
              {FREE_LINE}. No card needed.
            </p>
            <a href="/login" className="lp-cta lp-cta-light">
              Get started free
            </a>
          </div>
        </div>

        <footer className="lp-footer">
          <div className="lp-wrap" style={{ display: "flex", gap: 18, flexWrap: "wrap", alignItems: "center" }}>
            <Mark size={22} />
            <a href="/privacy" className="meta" style={{ color: "inherit" }}>
              Privacy
            </a>
            <a href="/terms" className="meta" style={{ color: "inherit" }}>
              Terms
            </a>
            <a href="/architecture" className="meta" style={{ color: "inherit" }}>
              Architecture
            </a>
            <a href={SELF_HOST_GUIDE} className="meta" style={{ color: "inherit" }}>
              Self-host
            </a>
            <a href={REPO} className="meta" style={{ color: "inherit" }}>
              GitHub
            </a>
            <span style={{ flex: 1 }} />
            <span className="meta">Open source · AGPL-3.0</span>
          </div>
        </footer>
      </main>
    </>
  );
}

const prose = {
  fontSize: 15.5,
  lineHeight: 1.65,
  color: tokens.color.inkMuted,
} as const;

const p = { margin: "0 0 12px" } as const;

const link = { color: tokens.color.cobalt, textDecoration: "underline" } as const;
