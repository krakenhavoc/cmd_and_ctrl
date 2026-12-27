<script lang="ts">
  // RevealBanner renders the S22 broadcast reveal window (CR 701.20)
  // into the board's attention strip.
  //
  // A reveal is the one thing on GameView that every seat receives
  // identically, and it is the only way an opponent ever learns what
  // came off the top of somebody's library — the zone itself is
  // wholesale-hidden on their wire, and the cards usually go straight
  // back into a hidden zone afterwards. So this surface is not
  // decoration: without it the frame is invisible and Dark Confidant,
  // Hermit Druid and every tutor's "reveal it" are silent again.
  //
  // It is deliberately NOT a modal. The scry family gets a modal
  // because it asks the controller a question and blocks on the
  // answer; a reveal asks nobody anything, arrives at three seats who
  // did not act, and must never take the board away from a player who
  // is mid-decision. Same strip as the bot feed and the toasts, same
  // aria-live="polite".
  //
  // Cards are drawn from printed identity alone. There are no instance
  // IDs on a reveal entry, on purpose — see protocol/reveal_frame.go —
  // so this cannot and does not link a banner to a board object.
  import { untrack } from "svelte";
  import { scryfallImageURL } from "../../cardImage";
  import { cardArt } from "../../cardArt";
  import { seatColor } from "../../colors";
  import type { GameView, RevealView } from "../../protocol";
  import {
    dismissReveal,
    dismissRandomEvent,
    emptyRandomState,
    emptyRevealState,
    hiddenRevealCount,
    isRandomLog,
    primeRandomEvents,
    primeRevealState,
    revealHeadline,
    revealVerb,
    trackRandomEvents,
    trackReveals,
    type RandomState,
    type RevealState,
  } from "../../reveals";
  import Icon from "../Icon.svelte";
  import { useDiceQueue, type DiceQueue } from "../../diceQueue.svelte";

  interface Props {
    snap: GameView | null;
    // ADR 0121 §7: the game screen's dice schedule. A roll's cue waits
    // for its die to settle, so the text never gives the number away
    // mid-tumble. Defaults to the one Game.svelte provides; with none
    // (mounted alone) a cue shows at once, as before.
    dice?: DiceQueue | null;
  }
  const { snap, dice: given }: Props = $props();
  const provided = useDiceQueue();
  const dice = $derived(given === undefined ? provided : given);

  let cueState = $state<RevealState>(emptyRevealState());
  let primed = false;
  let randomState = $state<RandomState>(emptyRandomState());
  let randomPrimed = false;

  // The fold reads cueState to produce the next one, so the read is
  // untracked: tracking it would make this effect depend on its own
  // write and loop. The dependency that matters is `snap`, read first
  // and on every pass.
  $effect(() => {
    const reveals = snap?.reveals;
    untrack(() => {
      if (!primed) {
        // The first frame this client has seen. Whatever is already in
        // the window happened before we were looking, so swallow it
        // rather than announcing old news as if it were live.
        primed = true;
        cueState = primeRevealState(reveals);
        return;
      }
      cueState = trackReveals(cueState, reveals, Date.now());
    });
  });

  // Roll and flip log entries are a stream rather than a window, but
  // the public log is replayed on reconnect too. Prime that first
  // frame, then admit each batch sequence once into the same strip.
  //
  // With a dice queue, an entry is admitted only once the queue releases
  // it: when its die settles, at once with motion off, at once for one
  // the queue dropped. Reading the queue's tick wakes this at that
  // instant. Priming still reads the whole window.
  $effect(() => {
    if (!snap) return;
    const logs = snap.log;
    const queue = dice;
    void queue?.tick;
    untrack(() => {
      if (!randomPrimed) {
        randomPrimed = true;
        randomState = primeRandomEvents(logs);
        return;
      }
      const now = Date.now();
      const ready = queue
        ? logs?.filter((log) => !isRandomLog(log) || queue.released(log.seq, now))
        : logs;
      randomState = trackRandomEvents(randomState, ready, now);
    });
  });

  // Cues age out on a timer of their own. A table can sit on one frame
  // for a long time while somebody thinks, and a banner that only
  // expires when the next snapshot arrives would still be up.
  $effect(() => {
    const t = setInterval(() => {
      untrack(() => {
        if (cueState.cues.length > 0) {
          cueState = trackReveals(cueState, undefined, Date.now());
        }
        if (randomState.cues.length > 0) {
          randomState = trackRandomEvents(randomState, undefined, Date.now());
        }
      });
    }, 500);
    return () => clearInterval(t);
  });

  function nameOfSeat(seat: number): string {
    const p = snap?.seats?.[seat];
    return p ? p.name : "";
  }

  function dismiss(r: RevealView) {
    cueState = dismissReveal(cueState, r.seq);
  }

  function dismissRandom(seq: number) {
    randomState = dismissRandomEvent(randomState, seq);
  }
</script>

{#each cueState.cues as cue (cue.reveal.seq)}
  {@const r = cue.reveal}
  {@const more = hiddenRevealCount(r)}
  <div class="reveal-line" role="status" aria-live="polite">
    <span class="label gold">
      <Icon name="spark" size={12} />
      {revealVerb(r)}
    </span>
    <span class="text">
      {#if r.seat >= 0}
        <span class="seat-dot" style="background:{seatColor(r.seat)}"></span>
      {/if}
      <strong>{revealHeadline(r, nameOfSeat(r.seat))}</strong>
      {#if r.reason}
        <span class="muted">· {r.reason}</span>
      {/if}
    </span>

    <span class="reveal-cards" aria-label="revealed cards">
      {#each r.cards as c, i (i)}
        <span class="reveal-card" title={c.name}>
          {#if c.scryfall_id}
            {@const src = scryfallImageURL(c.scryfall_id, "small")}
            <img {src} alt={c.name} loading="lazy" use:cardArt={src} />
          {:else}
            <span class="reveal-fallback">{c.name}</span>
          {/if}
          <span class="sr-only">{c.name}{c.mana_cost ? ` ${c.mana_cost}` : ""}</span>
        </span>
      {/each}
      {#if more > 0}
        <span class="reveal-more" title="{more} more cards were revealed">+{more}</span>
      {/if}
    </span>

    <button type="button" class="ghost close" onclick={() => dismiss(r)} aria-label="dismiss">
      <Icon name="x" size={12} />
    </button>
  </div>
{/each}

<!-- With a dice queue the dice layer's always-mounted announcer reads
     each roll once as it settles, so the line here is not a second
     live region. -->
{#each randomState.cues as cue (cue.log.seq)}
  <div
    class="reveal-line random-line"
    role={dice ? undefined : "status"}
    aria-live={dice ? undefined : "polite"}
  >
    <span class="label gold">
      <Icon name="spark" size={12} />
      {cue.log.kind === "roll"
        ? "rolled"
        : cue.log.kind === "votes_revealed"
          ? cue.log.cause === "secret_choice"
            ? "choices revealed"
            : "votes revealed"
          : "flipped"}
    </span>
    <span class="text"><strong>{cue.log.text}</strong></span>
    <button
      type="button"
      class="ghost close"
      onclick={() => dismissRandom(cue.log.seq)}
      aria-label="dismiss"
    >
      <Icon name="x" size={12} />
    </button>
  </div>
{/each}

<style>
  /* Styled to match Game.svelte's attention strip (.att) without
     borrowing its class — Svelte scopes styles per component, so a
     shared class name renders unstyled here. Same tokens, same shape,
     the same trade BotFeed makes for the same reason; if the strip is
     ever extracted into a component of its own, both collapse into
     it.

     #8950: the strip is about 135px wide at 1180px with three opponents,
     so the line has the strip's dismissible messages' least width (.toast)
     and wraps like them: the text, then the cards, take a row of their own
     when the row has no room. The close button keeps the corner. */
  .reveal-line {
    position: relative;
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 4px 10px;
    width: max(100%, 280px);
    padding: 9px 40px 9px 14px;
    background: color-mix(in srgb, var(--surface) 94%, transparent);
    backdrop-filter: blur(12px);
    -webkit-backdrop-filter: blur(12px);
    border: 1px solid color-mix(in srgb, var(--accent) 45%, transparent);
    border-radius: var(--radius-lg);
    box-shadow: var(--shadow-lg);
    color: var(--fg-muted);
    font-size: 13px;
    line-height: 1.35;
    box-sizing: border-box;
  }
  .label {
    font-family: var(--font-mono);
    font-size: 10px;
    letter-spacing: 0.14em;
    text-transform: uppercase;
    font-weight: 700;
    color: var(--fg-muted);
    display: inline-flex;
    align-items: center;
    gap: 6px;
    flex: 0 0 auto;
    white-space: nowrap;
  }
  .label.gold {
    color: var(--accent-strong);
  }
  .text {
    flex: 1 1 140px;
    min-width: 0;
    overflow-wrap: anywhere;
  }
  .text strong {
    color: var(--fg);
    font-weight: 700;
  }
  .muted {
    color: var(--fg-muted);
  }
  .seat-dot {
    display: inline-block;
    width: 7px;
    height: 7px;
    border-radius: 50%;
    vertical-align: middle;
    margin-right: 4px;
  }
  .close {
    position: absolute;
    top: 5px;
    right: 8px;
    width: 26px;
    height: 26px;
    padding: 0;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    border-radius: 7px;
  }
  .reveal-cards {
    display: flex;
    align-items: center;
    gap: 4px;
    flex-wrap: wrap;
    min-width: 0;
  }
  .reveal-card {
    position: relative;
    --art-error-top: 2px;
    --art-error-right: 2px;
    display: block;
    width: 34px;
    height: 48px;
    border-radius: 3px;
    overflow: hidden;
    background: color-mix(in srgb, var(--overlay-ink) 5%, transparent);
    box-shadow: 0 1px 4px rgba(0, 0, 0, 0.45);
  }
  .reveal-card img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    display: block;
  }
  .reveal-fallback {
    display: block;
    padding: 3px;
    font-size: 7px;
    line-height: 1.15;
    overflow: hidden;
    color: var(--text-dim, #b9b3a7);
  }
  .reveal-more {
    font-size: 11px;
    font-variant-numeric: tabular-nums;
    padding: 2px 6px;
    border-radius: 999px;
    background: color-mix(in srgb, var(--overlay-ink) 8%, transparent);
    color: var(--text-dim, #b9b3a7);
  }
  .sr-only {
    position: absolute;
    width: 1px;
    height: 1px;
    padding: 0;
    margin: -1px;
    overflow: hidden;
    clip: rect(0, 0, 0, 0);
    white-space: nowrap;
    border: 0;
  }
</style>
