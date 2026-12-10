<script lang="ts">
  // LibraryAbilitySlot — your library cards that have an activated ability
  // working from the library (S82 GAP12, #6479): _____'s "{1}: This card's
  // name becomes the card name of your choice. Activate anywhere, anytime."
  // wherever it is in the library, and under Stroopwafel Cafe the top card's
  // Food ability ("{2}, {T}, Sacrifice this artifact: You gain 3 life.",
  // read as owner answer Q34 reads it).
  //
  // The server sends the cards on `library_abilities`, to their owner alone
  // and in no library order, each with its rows on `zone_abilities`; the
  // library pile itself shows nothing more than it did. A click hands
  // Board's announce chain the card and the row's index, as ConspiracySlot
  // does, so the costs and targets are the ordinary ones. An `any_time` row
  // is live whoever holds priority (emblemAbilityBlocked); the engine judges
  // the rest.
  import type { CardView, PlayerView } from "../../protocol";
  import { L } from "../../labels";
  import { emblemAbilityBlocked, emblemAbilityCost } from "../../emblemAbilities";
  import Card from "./Card.svelte";

  interface Props {
    seat: Pick<PlayerView, "id" | "name" | "library_abilities">;
    onActivateAbility?: (card: CardView, abilityIndex: number) => void;
    hasPriority?: boolean;
  }

  const { seat, onActivateAbility, hasPriority = false }: Props = $props();

  const cards: CardView[] = $derived(seat.library_abilities ?? []);
</script>

{#if cards.length > 0}
  <div class="library-slot" role="group" aria-label={L.libraryAbilities(seat.name, cards.length)}>
    {#each cards as card (card.instance_id)}
      <div class="entry">
        <div class="slot" title={card.name ? `${card.name} · in your library` : "In your library"}>
          <Card {card} />
          <span class="caption">Library</span>
        </div>
        {#if onActivateAbility}
          {#each card.zone_abilities ?? [] as row (row.index)}
            {@const why = emblemAbilityBlocked(row, hasPriority)}
            <button
              type="button"
              class="activate"
              disabled={why !== ""}
              title={why === "" ? (row.label ?? "") : `${row.label ?? ""} (${why})`}
              aria-label={L.libraryAbility(card.name ?? "", emblemAbilityCost(row))}
              onclick={() => onActivateAbility?.(card, row.index)}
            >
              {emblemAbilityCost(row)}
            </button>
          {/each}
        {/if}
      </div>
    {/each}
  </div>
{/if}

<style>
  /* Sized like ConspiracySlot: 42% of a creature card beside a hand. */
  .library-slot {
    --strip-h: calc(var(--card-h, 130px) * 0.42);
    flex: none;
    display: flex;
    gap: 4px;
    align-self: flex-end;
    padding: 0 2px 2px;
  }
  .entry {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 3px;
  }
  .slot {
    --card-h: var(--strip-h);
    --card-w: calc(var(--strip-h) * 5 / 7);
    position: relative;
    width: var(--card-w);
    height: var(--card-h);
    border-radius: 6px;
    box-shadow: 0 0 0 1px var(--accent-line);
  }
  .caption {
    position: absolute;
    left: 50%;
    bottom: 3px;
    transform: translateX(-50%);
    background: rgba(8, 7, 6, 0.9);
    color: var(--accent-strong);
    font-family: var(--font-mono);
    font-size: 8px;
    font-weight: 700;
    letter-spacing: 0.04em;
    text-transform: uppercase;
    padding: 1px 5px;
    border-radius: 999px;
    border: 1px solid var(--accent-line);
    pointer-events: none;
    white-space: nowrap;
  }
  .activate {
    font-family: var(--font-mono);
    font-size: 10px;
    padding: 2px 8px;
    border-radius: 999px;
    border: 1px solid var(--accent-line);
    background: rgba(8, 7, 6, 0.85);
    color: var(--accent-strong);
    cursor: pointer;
    white-space: nowrap;
  }
  .activate:disabled {
    opacity: 0.45;
    cursor: default;
  }
  .activate:focus-visible {
    outline: 2px solid var(--accent-strong);
    outline-offset: 2px;
  }
</style>
