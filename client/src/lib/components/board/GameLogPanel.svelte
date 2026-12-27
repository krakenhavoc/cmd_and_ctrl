<script lang="ts">
  // GameLogPanel — the public game log (S31 sub-PR 0, ADR 0033 §4).
  //
  // A right-side drawer over the table. Reads GameView.log, which the
  // server has already rendered and already redacted for this viewer:
  // an entry that says "a card" is one this seat is not entitled to
  // see named, and this component deliberately does NOT try to
  // recover the name from the board. Rendering is grouping, colour,
  // and scroll position — nothing else.
  //
  // Newest at the bottom, the way a table log reads. The drawer
  // auto-follows the tail unless the reader has scrolled up, which is
  // the one piece of state worth keeping: a player scrolling back to
  // check what happened last turn must not be yanked forward by the
  // next frame.

  import type { GameView } from "../../protocol";
  import { filterBySeat, groupLog, logCountText, logIcon, logTone, seatName } from "../../gameLog";
  import { currentDockRequest, dockKeyFor } from "../../dock";
  import { foreignModalOpen } from "../../modalLayers";
  import { pinnedZoom } from "../../touchInspect";
  import { seatColor } from "../../colors";
  import Icon from "../Icon.svelte";

  interface Props {
    view: GameView;
    viewerID: string | null;
    // #2374: the opening hand's stage is up. The drawer draws above it
    // (it still ends above the dock, so it never covers Keep hand).
    overStage?: boolean;
    // The action dock's height: the drawer ends above it, so it changes
    // the drawer's height too.
    dockHeight?: number;
    onClose: () => void;
  }

  const { view, viewerID, overStage = false, dockHeight = 0, onClose }: Props = $props();

  const viewerSeat = $derived(view.seats.findIndex((s) => s.id === viewerID));
  let mineOnly = $state(false);
  const filterSeat = $derived(mineOnly && viewerSeat >= 0 ? viewerSeat : null);
  const shown = $derived(filterBySeat(view.log ?? [], filterSeat));
  // Turn headers survive the filter, so a filtered log can be headers
  // and nothing else: then it says so instead.
  const noneOfMine = $derived(filterSeat !== null && !shown.some((e) => e.kind !== "step"));
  const groups = $derived(noneOfMine ? [] : groupLog(shown));
  const total = $derived(view.log?.length ?? 0);
  const count = $derived(logCountText(view.log ?? [], filterSeat));

  // Tail-following. `atBottom` is recomputed on every scroll; the
  // effect below only scrolls when it is true, so a reader parked
  // mid-history stays parked.
  let body = $state<HTMLDivElement | null>(null);
  let atBottom = $state(true);

  function onScroll(): void {
    if (!body) return;
    atBottom = body.scrollHeight - body.scrollTop - body.clientHeight < 24;
  }

  $effect(() => {
    // Touch the entry count so this reruns on every new frame.
    void total;
    void groups.length;
    followTail();
  });

  // The drawer ends above the action dock, which grows and shrinks with
  // what it has to say. A line and a taller dock usually arrive on the
  // same frame, and the dock's new height is measured after the effect
  // above has run, so follow the tail again when the height changes.
  function followTail(): void {
    if (body && atBottom) body.scrollTop = body.scrollHeight;
  }
  $effect(() => {
    void dockHeight;
    void overStage;
    followTail();
  });

  // Escape closes the log last: not a key something already took, and not
  // one a dialog, a popup or the open request was there for. That is read
  // before anyone acts on the key, because what it closes is gone after.
  let taken = false;
  function onKeyCapture(e: KeyboardEvent): void {
    if (e.key !== "Escape") return;
    taken =
      $foreignModalOpen ||
      $pinnedZoom !== null ||
      !!document.querySelector("[data-escape-owner]") ||
      !!dockKeyFor(e, currentDockRequest(), { modalOpen: false });
  }
  function onKey(e: KeyboardEvent): void {
    if (e.key !== "Escape" || taken || e.defaultPrevented || e.isComposing) return;
    e.preventDefault();
    onClose();
  }
</script>

<svelte:window onresize={followTail} onkeydowncapture={onKeyCapture} onkeydown={onKey} />

<aside class="log-panel" class:over-stage={overStage} aria-label="game log">
  <header class="log-head">
    <span class="log-title"><Icon name="scroll" size={14} /> game log</span>
    <span class="muted log-count">{count}</span>
    {#if viewerSeat >= 0}
      <label class="log-filter" title="show only entries involving your seat">
        <input type="checkbox" bind:checked={mineOnly} />
        mine
      </label>
    {/if}
    <button type="button" class="log-close" onclick={onClose} aria-label="close game log">
      <Icon name="x" size={14} />
    </button>
  </header>

  <div class="log-body" bind:this={body} onscroll={onScroll}>
    {#if groups.length === 0}
      <p class="muted log-empty">
        {noneOfMine && total > 0 ? "Nothing involving you yet." : "Nothing has happened yet."}
      </p>
    {/if}
    {#each groups as group (group.key)}
      <section class="log-group">
        {#if group.header}
          <h4
            class="log-header"
            style="--seat:{group.seat >= 0 ? seatColor(group.seat) : 'var(--fg-dim)'}"
          >
            {group.header}
          </h4>
        {:else}
          <h4 class="log-header earlier" style="--seat:var(--fg-dim)">earlier</h4>
        {/if}
        <ol class="log-entries">
          {#each group.entries as entry (entry.seq)}
            {@const icon = logIcon(entry.kind)}
            <li class="log-entry {logTone(entry.kind)}">
              <span
                class="log-dot"
                style="background:{entry.seat >= 0 ? seatColor(entry.seat) : 'transparent'}"
                aria-hidden="true"
              ></span>
              {#if icon}
                <span class="log-icon" aria-hidden="true"><Icon name={icon} size={12} /></span>
              {/if}
              <span class="log-text">{entry.text}</span>
              {#if entry.target_seat !== undefined && seatName(view, entry.target_seat)}
                <span
                  class="log-target"
                  style="color:{seatColor(entry.target_seat)}"
                  aria-hidden="true"
                >
                  ●
                </span>
              {/if}
            </li>
          {/each}
        </ol>
      </section>
    {/each}
  </div>
</aside>

<style>
  /* Sits UNDER the top bar (z-index 40, 44px + 1px border tall) rather
     than over it: the button that opens the drawer lives up there, and
     covering it would hide the control you just used. */
  .log-panel {
    position: fixed;
    top: 45px;
    right: 0;
    /* ADR 0111 §4: ends above the action dock, so the log and the dock
       are both usable (Game.svelte sets --dock-log-clear). */
    bottom: var(--dock-log-clear, 0px);
    z-index: 30;
    display: flex;
    flex-direction: column;
    width: min(380px, 92vw);
    background: var(--bg-1);
    border-left: 1px solid var(--border);
    box-shadow: var(--shadow-lg);
  }
  /* #2374: over the opening hand's stage, which is part of the action
     dock (z-index 55) and dims everything under it. Opened there, the
     drawer would be drawn under the dim. It still stops above the dock
     (--dock-log-clear), so lifting it covers none of the dock. */
  /* #2403: and it starts below the stage's View table, which sits in
     the stage's top-right corner, under the drawer's top: 16px below
     the stage's top (the bar's 45px) and 34px tall (ActionDock's
     .view-table). So the stage can still be folded away with the log
     open, and the log keeps the rest of its height. */
  .log-panel.over-stage {
    z-index: 56;
    top: calc(45px + 16px + 34px + 8px);
  }

  .log-head {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    padding: 0.55rem 0.7rem;
    border-bottom: 1px solid var(--border);
    font-family: var(--font-ui);
    font-size: 13px;
    color: var(--fg);
  }

  .log-title {
    display: inline-flex;
    align-items: center;
    gap: 0.35rem;
    font-weight: 600;
    letter-spacing: 0.02em;
  }

  .log-count {
    margin-left: auto;
    font-size: 11px;
  }

  .log-filter {
    display: inline-flex;
    align-items: center;
    gap: 0.25rem;
    font-size: 11px;
    color: var(--fg-muted);
    cursor: pointer;
  }

  .log-close {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    padding: 0.2rem;
    background: none;
    border: none;
    color: var(--fg-muted);
    cursor: pointer;
  }

  .log-close:hover {
    color: var(--fg);
  }

  .log-body {
    flex: 1;
    overflow-y: auto;
    padding: 0.2rem 0.6rem 1.2rem;
    font-family: var(--font-ui);
  }

  .log-empty {
    padding: 1rem 0.2rem;
    font-size: 12px;
  }

  .log-header {
    position: sticky;
    /* Up over the body's top padding, where the lines would show, and
       over the entries' dots, which are drawn above a plain header. */
    top: -0.2rem;
    z-index: 1;
    margin: 0.6rem 0 0.2rem;
    padding: 0.25rem 0.4rem;
    background: var(--bg-1);
    border-left: 3px solid var(--seat);
    font-family: var(--font-ui);
    font-size: 11px;
    font-weight: 600;
    letter-spacing: 0.02em;
    text-transform: lowercase;
    overflow-wrap: anywhere;
    color: var(--fg);
  }

  .log-header.earlier {
    color: var(--fg-muted);
    font-style: italic;
  }

  .log-entries {
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .log-entry {
    display: flex;
    align-items: baseline;
    gap: 0.4rem;
    padding: 0.1rem 0.4rem;
    font-size: 12px;
    line-height: 1.4;
    color: var(--fg-muted);
  }

  .log-entry:hover {
    background: var(--surface-hover);
  }

  .log-dot {
    flex: none;
    width: 5px;
    height: 5px;
    border-radius: 50%;
    transform: translateY(-1px);
  }

  /* ADR 0119 §5: the trigger / activate marks (logIcon in gameLog.ts).
     Centred on the line and dimmed, so the sentence leads. */
  .log-icon {
    flex: none;
    display: inline-flex;
    align-self: center;
    color: var(--fg-dim);
  }

  .log-text {
    flex: 1;
    min-width: 0;
    overflow-wrap: anywhere; /* a player's name can be one long word */
  }

  .log-target {
    flex: none;
    font-size: 8px;
  }

  .muted {
    color: var(--fg-muted);
  }

  /* Tone accents — one per LOG_TONE value in gameLog.ts. */
  .tone-step,
  .tone-zone {
    color: var(--fg-muted);
  }

  .tone-cast,
  .tone-resolve {
    color: var(--fg);
  }

  .tone-quiet {
    color: var(--fg-muted);
  }

  .tone-life {
    color: var(--mint);
  }

  .tone-damage {
    color: var(--rose);
  }

  .tone-combat {
    color: var(--accent);
  }

  .tone-bad {
    color: var(--magenta);
  }
</style>
