<script lang="ts">
  // FrontPage — what a signed-out visitor sees at #/ and its alias
  // #/login (ADR 0156 §4, mockup A). A session never sees it: the router
  // sends every session here on to the Lobby (ADR 0112 §1).
  //
  // The hero picture is the brand's mark at table size: four seats around
  // a diamond, each with the corner nearest the middle cut away. It is
  // drawn in HTML from the table's own vocabulary (seat colours, life
  // totals, tapped cards, the turn ring) and shows no card art, which
  // ADR 0092 keeps away from signed-out visitors.
  //
  //   - The hero: the pitch, Sign in with Discord and Join our Discord
  //     side by side, then the two ways to play with no account; beside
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
  import { seatColor } from "../lib/colors";

  let discordEnabled = $state(false);

  // The table in the hero. The bot's attacker hits you for 3, then the
  // turn goes round to you, so the picture plays a moment of a real game
  // and lands on your turn. Under five seconds, played once, never on a
  // loop, and not at all under reduced motion (it starts on your turn).
  // In turn order, clockwise from you at the bottom left.
  const seats = [
    { name: "You", life: 40, hand: 7, library: 88, cards: 5, tapped: [3, 4] },
    { name: "Mara", life: 33, hand: 6, library: 85, cards: 6, tapped: [0, 1, 2] },
    { name: "Bot", life: 28, hand: 5, library: 82, cards: 5, tapped: [4] },
    { name: "Dev", life: 40, hand: 4, library: 79, cards: 4, tapped: [] },
  ];
  let lives = $state(seats.map((s) => s.life));
  let turn = $state(0);
  let step = $state("Main phase");
  let hit = $state(-1);

  onMount(() => {
    void discordAuthEnabled().then((on) => {
      discordEnabled = on;
    });
    const still = window.matchMedia?.("(prefers-reduced-motion: reduce)").matches ?? true;
    if (still) return;
    turn = 2;
    step = "Combat";
    const beats: [number, () => void][] = [
      [
        1300,
        () => {
          hit = 0;
          lives[0] = 37;
        },
      ],
      [
        2300,
        () => {
          hit = -1;
          turn = 3;
          step = "Main phase";
        },
      ],
      [
        3500,
        () => {
          turn = 0;
          step = "Untap, upkeep, draw";
        },
      ],
      [4300, () => (step = "Main phase")],
    ];
    const timers = beats.map(([ms, fn]) => setTimeout(fn, ms));
    return () => timers.forEach(clearTimeout);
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

    <div
      class="table"
      data-ui
      role="img"
      aria-label="A four-seat table in progress: you, two friends and a bot in the empty chair"
    >
      {#each seats as seat, i (seat.name)}
        <div
          class="seat s{i}"
          class:turn={turn === i}
          class:hit={hit === i}
          style="--seat: {seatColor(i)}"
        >
          <div class="mat">
            <span class="who">{seat.name}</span>
            <span class="life">{lives[i]}</span>
            <span class="zones">Hand {seat.hand} · Library {seat.library}</span>
            <span class="cards-out">
              {#each { length: seat.cards } as _, c (c)}
                <i class:tapped={seat.tapped.includes(c)}></i>
              {/each}
            </span>
          </div>
        </div>
      {/each}
      <div class="commander"></div>
      <div class="centre">
        <span class="step">{step}</span>
        <span class="whose"
          >{seats[turn].name === "You" ? "Your" : `${seats[turn].name}’s`} turn</span
        >
      </div>
    </div>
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

  /* The hero: the pitch on the left, the table as its picture. */
  .hero {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
    gap: 48px 64px;
    align-items: center;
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
    margin: 22px 0 0;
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
    margin-top: 32px;
  }
  .btn.lg {
    height: 48px;
    padding: 0 22px;
    font-size: 15px;
  }
  .guest {
    margin-top: 32px;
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

  /* The table: the mark's four Cs and its diamond, as four seats around
     the middle. Sizes are in cqw, so the picture scales as one piece. */
  .table {
    --cut: 23cqw;
    --gap: 1.8cqw;
    container-type: inline-size;
    position: relative;
    display: grid;
    grid-template: 1fr 1fr / 1fr 1fr;
    width: 100%;
    max-width: 560px;
    aspect-ratio: 1;
    margin: 0 auto;
  }
  /* A seat is two layers with the same cut: the edge, then the mat inside
     it, because a clipped corner has no border of its own. */
  .seat {
    --edge: color-mix(in srgb, var(--seat) 55%, var(--bg));
    --w: 1.5px;
    margin: calc(var(--gap) / 2);
    border-radius: 5cqw;
    background: var(--edge);
    padding: var(--w);
    transition: background 300ms var(--ease);
  }
  .mat {
    height: 100%;
    box-sizing: border-box;
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    padding: 4.4cqw;
    border-radius: calc(5cqw - var(--w));
    background: color-mix(in srgb, var(--seat) 15%, var(--bg));
    transition: background 300ms var(--ease);
  }
  .seat,
  .mat {
    clip-path: var(--shape);
  }
  .s0 {
    grid-area: 2 / 1;
    --shape: polygon(0 0, calc(100% - var(--cut)) 0, 100% var(--cut), 100% 100%, 0 100%);
  }
  .s1 {
    grid-area: 1 / 1;
    --shape: polygon(
      0 0,
      100% 0,
      100% calc(100% - var(--cut)),
      calc(100% - var(--cut)) 100%,
      0 100%
    );
  }
  .s2 {
    grid-area: 1 / 2;
    --shape: polygon(0 0, 100% 0, 100% 100%, var(--cut) 100%, 0 calc(100% - var(--cut)));
  }
  .s3 {
    grid-area: 2 / 2;
    --shape: polygon(var(--cut) 0, 100% 0, 100% 100%, 0 100%, 0 var(--cut));
  }
  /* Each player reads from their own outer corner. */
  .s2 .mat,
  .s3 .mat {
    align-items: flex-end;
  }
  .s0 .mat,
  .s3 .mat {
    justify-content: flex-end;
  }
  .s0 .cards-out,
  .s3 .cards-out {
    order: -1;
    margin: 0 0 3cqw;
  }
  .seat.turn {
    --edge: var(--priority);
    --w: 2.5px;
  }
  .seat.turn .mat {
    background: color-mix(in srgb, var(--seat) 30%, var(--bg));
  }
  .who {
    font-size: max(13px, 2.9cqw);
    font-weight: 600;
    color: var(--fg);
  }
  .life {
    margin: 1cqw 0 1.4cqw;
    font-family: var(--font-display);
    font-size: 12cqw;
    font-weight: 700;
    line-height: 0.95;
    letter-spacing: -0.04em;
    font-variant-numeric: tabular-nums;
    color: var(--fg);
  }
  .seat.hit .life {
    color: var(--attack);
    animation: knock 420ms var(--ease);
  }
  .zones {
    font-size: max(11.5px, 2.3cqw);
    color: color-mix(in srgb, var(--fg) 78%, transparent);
    font-variant-numeric: tabular-nums;
    white-space: nowrap;
  }
  /* The permanents: blank cards, and a tapped one lies on its side. */
  .cards-out {
    display: flex;
    align-items: center;
    gap: 1cqw;
    height: 5.6cqw;
    margin-top: 3cqw;
  }
  .cards-out i {
    width: 3.7cqw;
    height: 5.2cqw;
    box-sizing: border-box;
    border: 1px solid color-mix(in srgb, var(--seat) 75%, transparent);
    border-radius: 0.7cqw;
    background: color-mix(in srgb, var(--seat) 26%, var(--bg));
  }
  .cards-out .tapped {
    margin: 0 0.75cqw;
    transform: rotate(90deg);
  }
  .commander {
    position: absolute;
    top: 50%;
    left: 50%;
    width: 30cqw;
    height: 30cqw;
    border-radius: 2.4cqw;
    background: var(--fg);
    transform: translate(-50%, -50%) rotate(45deg);
  }
  .centre {
    position: absolute;
    top: 50%;
    left: 50%;
    width: 30cqw;
    transform: translate(-50%, -50%);
    display: grid;
    gap: 2px;
    justify-items: center;
    text-align: center;
    color: var(--bg);
  }
  .step {
    font-family: var(--font-display);
    font-size: max(13px, 3.4cqw);
    font-weight: 700;
    line-height: 1.1;
    letter-spacing: -0.02em;
    text-wrap: balance;
  }
  .whose {
    font-size: max(11.5px, 2.4cqw);
    font-weight: 600;
    opacity: 0.8;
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

  @keyframes knock {
    30% {
      transform: translateX(-6px);
    }
    60% {
      transform: translateX(4px);
    }
  }

  /* Below the tablet design target the hero and the rows stack. */
  @media (max-width: 819px) {
    .hero,
    .steps,
    .invite-band,
    .ways {
      grid-template-columns: minmax(0, 1fr);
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
