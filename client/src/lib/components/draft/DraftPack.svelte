<script lang="ts">
  // DraftPack — the pack the viewer holds, and the pick (ADR 0222 §5).
  //
  // Each card is a real toggle button named for the card. A click
  // chooses it; the bar's primary sends the pick once exactly `take`
  // cards are chosen. With one card to take, a double-click picks at
  // once, and Enter on the chosen card confirms it.
  //
  // A card can also be dragged (pointer events: a mouse, a pen, or a
  // finger held for a moment, #5848) onto Main or the Sideboard of the
  // picks beside the pack. A drop puts the card there with no confirm
  // step (#5921); a player who changes their mind moves it back in the
  // picks. With one card to take the drop picks it at once. With two the
  // server takes the pair in one pick, so the first card dropped waits,
  // chosen for its pile, and the drop that completes the pair sends both.
  // What is chosen belongs to the page (`selected`, `aside`), so Deck view
  // and back keeps it. `onselect` hears every change: the server takes the
  // chosen card if the timer runs out (#8792).
  //
  // Which pile is the page's business: `onaside` is told, just before
  // `onpick`, which of the picked cards go to the Sideboard.
  //
  // The component reads `pack` and nothing else about cards: there is
  // nothing else on the wire (CR 905.1c).
  import type { Snippet } from "svelte";
  import { untrack } from "svelte";

  import {
    canConfirm,
    pickCount,
    pruneSelection,
    toggleSelection,
    type DraftCard,
  } from "../../draft";
  import { draftCard } from "../../draftCardPointer";
  import { ratedCardName } from "../../draftRatings.svelte";
  import { sortPack } from "../../draftOrder";
  import type { Zone } from "../../draftSplit";
  import { L } from "../../labels";
  import Icon from "../Icon.svelte";
  import DraftCardArt from "./DraftCardArt.svelte";
  import DraftPreview from "./DraftPreview.svelte";
  import DraftRatingBadge from "./DraftRatingBadge.svelte";

  interface Props {
    pack: DraftCard[];
    /** How many cards to take: 1 or 2. */
    take: number;
    /** A pick is on its way, or the socket is down. */
    busy?: boolean;
    /** Why the primary cannot be pressed right now, shown in the bar. */
    blocked?: string;
    /** The chosen cards, in the order chosen. */
    selected?: string[];
    /** The chosen cards dragged to the Sideboard rather than clicked (two to take). */
    aside?: string[];
    /** Called with the chosen cards each time they change. */
    onselect?: (cards: string[]) => void;
    /** The pick bar's height, read back by the page (#8884). */
    barHeight?: number;
    onpick: (cards: string[]) => void;
    /** Called just before `onpick` with the picked cards that go to the Sideboard. */
    onaside?: (cards: string[]) => void;
    /** The pick timer, drawn at the start of the bar. */
    timer?: Snippet;
    /** Drawn under each card's large preview (the reasons for its rating). */
    previewExtra?: Snippet<[DraftCard]>;
  }
  let {
    pack: dealt,
    take,
    busy = false,
    blocked = "",
    selected = $bindable([]),
    aside = $bindable([]),
    onselect,
    barHeight = $bindable(0),
    onpick,
    onaside,
    timer,
    previewExtra,
  }: Props = $props();

  // Shown mythic, rare, uncommon, common, then basic land, and by colour
  // and name inside a rarity (#5701). The order follows the cards, not
  // their places in the pack, so it holds as the pack thins.
  const pack = $derived(sortPack(dealt));

  function choose(next: string[]): void {
    selected = next;
    onselect?.([...next]);
  }
  // Said once per drop, for a screen reader (DESIGN.md §8).
  let said = $state("");

  // A new pack, or a smaller `take`, drops whatever no longer applies.
  $effect(() => {
    const kept = pruneSelection(
      untrack(() => selected),
      pack,
      take,
    );
    if (kept.length !== untrack(() => selected.length)) untrack(() => choose(kept));
  });
  // A card that is no longer chosen is no longer headed anywhere.
  $effect(() => {
    const keep = aside.filter((id) => selected.includes(id));
    if (keep.length !== untrack(() => aside.length)) aside = keep;
  });

  const ready = $derived(canConfirm(selected, pack, take));
  const chosen = $derived(
    selected
      .map((id) => {
        const name = pack.find((c) => c.id === id)?.name ?? "";
        return name && aside.includes(id) ? `${name} to ${L.draftSideboardZone}` : name;
      })
      .filter(Boolean),
  );
  const prompt = $derived.by(() => {
    if (blocked) return blocked;
    if (ready) return chosen.join(" and ");
    const more = take - selected.length;
    if (selected.length === 0) {
      return take === 1 ? "Choose a card." : `Choose ${take} cards.`;
    }
    return `${chosen.join(" and ")}. Choose ${more} more.`;
  });

  function toggle(id: string): void {
    if (busy) return;
    choose(toggleSelection(selected, id, take));
  }

  function confirm(): void {
    if (busy || !ready) return;
    const away = selected.filter((id) => aside.includes(id));
    if (away.length > 0) onaside?.(away);
    onpick([...selected]);
  }

  // A card dragged onto a pile is picked into it with no confirm (#5921).
  // The pick goes as soon as the drop completes it: at once with one card
  // to take, on the second card with two (a card chosen by a click counts).
  function drop(card: DraftCard, to: Zone): void {
    if (busy) return;
    const pile = (id: string): string =>
      aside.includes(id) ? L.draftSideboardZone : L.draftDeckZone;
    if (!selected.includes(card.id)) choose(toggleSelection(selected, card.id, take));
    aside =
      to === "side"
        ? [...aside.filter((id) => id !== card.id && selected.includes(id)), card.id]
        : aside.filter((id) => id !== card.id && selected.includes(id));
    if (canConfirm(selected, pack, take)) {
      said = `Picked ${selected
        .map((id) => `${pack.find((c) => c.id === id)?.name ?? ""} into ${pile(id)}`)
        .join(" and ")}.`;
      confirm();
      return;
    }
    said = `Chose ${card.name} for ${pile(card.id)}. Drag or choose ${take - selected.length} more.`;
  }

  // With one card to take: a double-click picks it outright.
  function pickNow(id: string): void {
    if (busy || take !== 1) return;
    choose([id]);
    onpick([id]);
  }

  // Enter on the card already chosen confirms it. Enter on any other
  // card is the button's own click, which chooses it.
  function onKey(e: KeyboardEvent, id: string): void {
    if (e.key !== "Enter" || take !== 1 || busy) return;
    if (selected.length === 1 && selected[0] === id) {
      e.preventDefault();
      confirm();
    }
  }
</script>

<div class="pack-wrap">
  <ul class="pack" role="group" aria-label={L.draftPack}>
    {#each pack as card (card.id)}
      {@const on = selected.includes(card.id)}
      <li>
        <button
          type="button"
          class="pick-card"
          class:on
          aria-pressed={on}
          aria-label={ratedCardName(card)}
          disabled={busy}
          onclick={() => toggle(card.id)}
          ondblclick={() => pickNow(card.id)}
          onkeydown={(e) => onKey(e, card.id)}
          use:draftCard={{
            card,
            scope: "pack",
            drag: { from: "pack", ondrop: (to) => drop(card, to) },
          }}
        >
          <DraftCardArt {card} />
          <DraftRatingBadge rating={card.rating} cardSet={card.set} overlay />
          {#if on}
            <span class="mark" aria-hidden="true"><Icon name="check" size={14} /></span>
          {/if}
        </button>
      </li>
    {/each}
  </ul>

  <!-- Sticks to the foot of the window while the pack scrolls, so the
       timer and the pick are always in reach. z 5: above the cards,
       under the site header (30) and everything that floats. -->
  <div class="bar" bind:offsetHeight={barHeight}>
    {@render timer?.()}
    <p class="prompt" class:warn={blocked !== ""}>{prompt}</p>
    <button type="button" class="btn primary" disabled={busy || !ready} onclick={confirm}>
      {pickCount(take)}
    </button>
  </div>
  {#if take === 1}
    <p class="tip">
      Double-click a card to pick it, or drag it to {L.draftDeckZone} or {L.draftSideboardZone}.
    </p>
  {:else}
    <p class="tip">
      Drag two cards to {L.draftDeckZone} or {L.draftSideboardZone} to pick them, or choose two and press
      {pickCount(take)}.
    </p>
  {/if}
  <p class="sr-only" role="status" data-testid="draft-pack-said">{said}</p>
  <DraftPreview scope="pack" children={previewExtra} />
</div>

<style>
  .pack-wrap {
    min-width: 0;
  }
  .pack {
    list-style: none;
    margin: 0;
    padding: 0;
    display: grid;
    /* Big enough to read a card: five across at 1200px, three at 820px, and more
       on a larger screen, where the draft room fills the width (#5921). */
    grid-template-columns: repeat(auto-fill, minmax(var(--pack-tile, 190px), 1fr));
    gap: 14px;
  }
  .pick-card {
    position: relative;
    display: block;
    width: 100%;
    height: auto;
    padding: 0;
    border: 0;
    border-radius: 4.75% / 3.5%;
    background: none;
    cursor: pointer;
    transition:
      transform 120ms var(--ease),
      box-shadow 120ms var(--ease);
  }
  @media (hover: hover) {
    .pick-card:hover:not(:disabled) {
      transform: translateY(-3px);
      box-shadow: 0 14px 28px -14px var(--shadow-ink);
    }
  }
  .pick-card:focus-visible {
    outline: 2px solid var(--accent-strong);
    outline-offset: 3px;
  }
  /* Chosen: the pick signal as a ring, and a check in the corner, so it
     is never colour alone. The ring is inset from the focus outline. */
  .pick-card.on {
    box-shadow: 0 0 0 3px var(--pick);
    transform: translateY(-3px);
  }
  .pick-card:disabled {
    cursor: default;
    opacity: 0.6;
  }
  .mark {
    position: absolute;
    top: 8px;
    left: 8px;
    display: grid;
    place-items: center;
    width: 24px;
    height: 24px;
    border-radius: 999px;
    background: var(--pick);
    color: var(--bg);
    box-shadow: var(--shadow-sm);
  }
  .bar {
    position: sticky;
    bottom: 12px;
    z-index: 5;
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 10px 16px;
    margin-top: 16px;
    padding: 12px 16px;
    border-radius: var(--radius-lg);
    background: var(--surface-raised);
    border: 1px solid var(--border-strong);
    box-shadow: var(--shadow);
  }
  .prompt {
    flex: 1 1 20ch;
    min-width: 0;
    margin: 0;
    font-size: 0.875rem;
    color: var(--fg);
    overflow-wrap: anywhere;
  }
  .prompt.warn {
    color: var(--fg-muted);
  }
  .sr-only {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip-path: inset(50%);
    white-space: nowrap;
  }
  .tip {
    margin: 10px 0 0;
    font-size: 0.8125rem;
    color: var(--fg-muted);
  }
</style>
