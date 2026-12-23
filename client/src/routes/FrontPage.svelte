<script lang="ts">
  // FrontPage — what a signed-out visitor sees at #/ and its alias
  // #/login (ADR 0156 §4, mockup A). A session never sees it: the router
  // sends every session here on to the Lobby (ADR 0112 §1).
  //
  // The hero picture is a real table, mid-combat: a screenshot of the
  // board with card art in it, the one place a front-door page shows any
  // (ADR 0092 decision 1, as amended). tests-e2e/front-shot retakes it;
  // do that whenever the board's look changes.
  //
  //   - The hero: the pitch, Sign in with Discord and Join our Discord
  //     side by side, then the two ways to play with no account; under
  //     them, the table. With no Discord sign-in and no invite the
  //     practice game is the primary, so there is always one.
  //   - The steps to an account, as a band under the hero. With the gate
  //     on (GET /community's `gate`) those are join the CMD & CTRL Discord,
  //     request access, sign in; with it off, only the last, and a line
  //     inviting people to the server.
  //   - Below: Have an invite?, then Check a deck, Roadmap and New here?
  //     as plain links.
  //
  // Every Discord placement hides when the server names no invite. The
  // sign-in button shows only once /auth/discord/config says Discord
  // sign-in is configured, so a server without it never offers a 503.
  import { onMount } from "svelte";
  import SiteHeader from "../lib/components/SiteHeader.svelte";
  import InviteBox from "../lib/components/InviteBox.svelte";
  import Icon from "../lib/components/Icon.svelte";
  import { discordAuthEnabled, discordLoginHref } from "../lib/api";
  import { expiryNotice } from "../lib/session";
  import { community } from "../lib/community";
  import { PRIVACY_HASH } from "../lib/privacy";
  import { ABOUT_HASH, GUIDE_HASH } from "../lib/about";
  import { L } from "../lib/labels";
  import table800 from "../assets/front-table-800.webp";
  import table1440 from "../assets/front-table-1440.webp";
  import table2400 from "../assets/front-table-2400.webp";

  let discordEnabled = $state(false);

  onMount(() => {
    void discordAuthEnabled().then((on) => {
      discordEnabled = on;
    });
  });

  const invite = $derived($community.invite_url);
  const gate = $derived($community.gate);
  const hasAccountWay = $derived(discordEnabled || invite !== null);
</script>

<SiteHeader />

<main id="main" class="site-page wide front">
  {#if $expiryNotice}
    <p class="notice" role="status"><Icon name="undo" size={14} /> {$expiryNotice}</p>
  {/if}

  <section class="hero" aria-labelledby="front-title">
    <div class="pitch">
      <h1 id="front-title" class="title">Your Commander pod’s table, over the wire.</h1>
    </div>
    <div class="start">
      <p class="lede">
        Four seats, a rules engine that resolves thousands of cards for you, and bots to fill an
        empty chair. Free and unofficial.
      </p>

      {#if hasAccountWay}
        <div class="ctas">
          {#if discordEnabled}
            <a class="btn discord lg" href={discordLoginHref()}>
              <Icon name="discord" size={18} />
              {L.signInWithDiscord}
            </a>
          {/if}
          {#if invite}
            <a class="btn ghost lg" href={invite} target="_blank" rel="noopener noreferrer"
              >{L.joinDiscordServer}</a
            >
          {/if}
        </div>
      {/if}

      <!-- The two ways in with no account: the practice game, and a booster
           draft against bots (ADR 0222 §5, #5438), public like it. -->
      <div class="guest">
        <div class="guest-row">
          <a class="btn {hasAccountWay ? 'ghost' : 'primary lg'}" href="#/practice"
            ><Icon name="robot" size={15} /> {L.tryPracticeGame}</a
          >
          <a class="btn ghost" class:lg={!hasAccountWay} href="#/draft"
            ><Icon name="library" size={15} /> {L.draftAgainstBots}</a
          >
        </div>
        <p>
          No account needed for either. The practice game takes 5&nbsp;minutes and shows you where
          everything is.
        </p>
      </div>

      <p class="fine">
        {#if discordEnabled}
          Your Discord name and avatar become your seat, and your tables, games and decks follow you
          to any device.
        {/if}
        <a href={PRIVACY_HASH}>What we store, and how to delete it.</a>
      </p>
    </div>

    <figure class="shot">
      <img
        src={table1440}
        srcset="{table800} 800w, {table1440} 1440w, {table2400} 2400w"
        sizes="(max-width: 1256px) 100vw, 1200px"
        width="1440"
        height="854"
        alt="A four-player game on the C2 table. Rowan is choosing attackers: three opponents' boards across the top, Rowan's dragons, lands and hand below, and the attack controls in the corner."
        fetchpriority="high"
      />
    </figure>
  </section>

  {#if gate || hasAccountWay}
    <aside class="steps-panel" aria-label="how to get an account">
      {#if gate}
        <ol class="steps">
          <li class="step-item">
            <h2>Join the CMD & CTRL Discord</h2>
            <p>That’s where pods form, bugs get reported and new cards are announced.</p>
          </li>
          <li class="step-item">
            <h2>Request account access</h2>
            <p>
              Answer yes to “request account access” in the server’s onboarding, then say hi in
              <span class="nowrap">#account-requests</span>. A mod gives you the Elder Dragon
              Highlander role.
            </p>
          </li>
          <li class="step-item last">
            <h2>Sign in and sit down</h2>
            <p>Create a table, invite your pod, or start a practice game against a bot.</p>
          </li>
        </ol>
      {:else}
        <div class="solo">
          <div>
            <h2>Sign in and sit down</h2>
            <p>Create a table, invite your pod, or start a practice game against a bot.</p>
          </div>
          {#if invite}
            <p class="invite-line">
              <Icon name="discord" size={18} />
              <span
                >Looking for a pod? <a href={invite} target="_blank" rel="noopener noreferrer"
                  >Come and say hello on the CMD & CTRL Discord.</a
                ></span
              >
            </p>
          {/if}
        </div>
      {/if}
    </aside>
  {/if}

  <section class="cards" aria-label="more ways in">
    <div class="invite-band">
      <div>
        <h2>Have an invite?</h2>
        <p>A host’s link or code seats you as a guest. No account needed.</p>
      </div>
      <InviteBox />
    </div>
    <div class="ways">
      <div class="way">
        <h2>Check a deck</h2>
        <p>Paste a list and see how much of it plays as printed.</p>
        <a class="link-arrow" href="#/decks">Decks</a>
      </div>
      <div class="way">
        <h2>Roadmap</h2>
        <p>What the engine does today, what’s partial, and what’s next.</p>
        <a class="link-arrow" href="#/roadmap">Roadmap</a>
      </div>
      <div class="way">
        <h2>New here?</h2>
        <p>How to get in, find a pod and play your first game; and what this project is.</p>
        <p class="links">
          <a class="link-arrow" href={GUIDE_HASH}>Getting started</a>
          <a class="link-arrow" href={ABOUT_HASH}>About</a>
        </p>
      </div>
    </div>
  </section>
</main>

<style>
  .front {
    flex: 1 0 auto;
    width: 100%;
    max-width: calc(1200px + 2 * var(--page-gutter));
    margin: 0 auto;
    padding: 56px var(--page-gutter) 80px;
    box-sizing: border-box;
    min-width: 0;
  }
  .notice {
    margin: 0 0 24px;
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 12px 16px;
    border-radius: var(--radius);
    background: var(--accent-soft);
    color: var(--accent-strong);
    font-size: 15px;
  }

  /* The hero: the pitch and the ways in side by side, the table under
     them at the page's full width, so the cards can be read. */
  .hero {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
    gap: 48px 64px;
    align-items: start;
  }
  .title {
    margin: 0;
    font-family: var(--font-display);
    font-size: clamp(38px, 4.9vw, 68px);
    font-weight: 700;
    line-height: 1;
    letter-spacing: -0.035em;
    text-wrap: balance;
    color: var(--fg);
  }
  .lede {
    margin: 0;
    max-width: 46ch;
    font-size: 1.125rem;
    line-height: 1.55;
    color: var(--fg-muted);
  }
  .ctas,
  .guest-row {
    display: flex;
    flex-wrap: wrap;
    gap: 10px;
  }
  .ctas {
    margin-top: 24px;
  }
  .btn.lg {
    height: 48px;
    padding: 0 22px;
    font-size: 15px;
  }
  .guest {
    margin-top: 24px;
  }
  .ctas + .guest {
    margin-top: 24px;
    padding-top: 24px;
    border-top: 1px solid var(--border);
  }
  .guest p,
  .fine {
    margin: 12px 0 0;
    max-width: 52ch;
    font-size: 0.875rem;
    line-height: 1.55;
    color: var(--fg-muted);
  }
  .fine a {
    color: var(--fg);
  }

  .shot {
    grid-column: 1 / -1;
    margin: 0;
  }
  .shot img {
    display: block;
    width: 100%;
    height: auto;
    border: 1px solid var(--border-strong);
    border-radius: var(--radius-xl);
    box-sizing: border-box;
  }

  /* How to get an account, then the other ways in: ruled rows on the
     page, not panels. */
  .steps-panel,
  .cards {
    margin-top: 64px;
    padding-top: 32px;
    border-top: 1px solid var(--border);
  }
  .steps {
    list-style: none;
    counter-reset: step;
    margin: 0;
    padding: 0;
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 32px;
  }
  .step-item {
    counter-increment: step;
  }
  .step-item::before {
    content: counter(step);
    display: block;
    margin-bottom: 10px;
    font-family: var(--font-display);
    font-size: 28px;
    font-weight: 700;
    line-height: 1;
    color: var(--accent-strong);
  }
  .front h2 {
    margin: 0;
  }
  .nowrap {
    white-space: nowrap;
  }
  .steps-panel p,
  .cards p {
    margin: 6px 0 0;
    max-width: 52ch;
    font-size: 0.9375rem;
    line-height: 1.55;
    color: var(--fg-muted);
  }
  .solo {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 16px 48px;
  }
  .steps-panel .invite-line {
    display: flex;
    align-items: center;
    gap: 10px;
    margin: 0;
  }
  .invite-line :global(svg) {
    flex: none;
  }

  .invite-band {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
    gap: 20px 64px;
    align-items: center;
    padding: 24px;
    border: 1px solid var(--border);
    border-radius: var(--radius-lg);
    background: var(--surface);
  }
  .ways {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 32px;
    margin-top: 40px;
  }
  .way .link-arrow {
    margin-top: 10px;
    font-size: 0.9375rem;
  }
  .way .links {
    margin: 10px 0 0;
    display: flex;
    flex-wrap: wrap;
    gap: 6px 20px;
  }
  .way .links .link-arrow {
    margin-top: 0;
  }

  /* Below the tablet design target the hero and the rows stack. */
  @media (max-width: 819px) {
    .hero,
    .steps,
    .invite-band,
    .ways {
      grid-template-columns: minmax(0, 1fr);
    }
    .hero {
      gap: 24px;
    }
  }

  /* Phone width. The table itself stays tablet-minimum, but this page is
     what a link tapped in Discord opens, so it gets a layout of its own:
     the actions go full width and the gaps tighten. */
  @media (max-width: 599px) {
    .front {
      padding-top: 32px;
      padding-bottom: 48px;
    }
    .lede {
      font-size: 1.0625rem;
    }
    .ctas .btn,
    .guest .btn {
      width: 100%;
    }
    /* Your own half of the table, large enough to make out. */
    .shot img {
      aspect-ratio: 1;
      object-fit: cover;
      object-position: 58% 100%;
      border-radius: var(--radius-lg);
    }
    .steps-panel,
    .cards {
      margin-top: 40px;
      padding-top: 28px;
    }
    .invite-band {
      padding: 20px 16px;
    }
  }
</style>
