<script lang="ts">
  // VanguardSlot — a seat's vanguard and Rank card in the command zone
  // (CR 313, CR 902, ADR 0232 and its Rank cards amendment), by that
  // seat's commander. Both are public and face up from the start, with the
  // hover zoom every Card has. PlayerPanel places and sizes the slot
  // (.vanguard-room, --vanguard-h), where it covers no permanent.
  //
  // The vanguard's printed hand and life modifiers stand beside it in
  // words: they are why this seat's life and hand size are not the
  // table's (CR 902.4, 902.5). A Rank card is printed sideways, like a
  // plane, so it is drawn landscape, as PlanarZone draws one.
  //
  // The activated abilities are the server's rows on each card's
  // `zone_abilities`, which it sends to nobody but a player who may
  // activate them: the owner, and for another seat's rank whoever First
  // Officer allows this turn. So a row that is here is a button, on any
  // seat, and it hands Board's announce chain the card.
  import type { ActivatedAbilityView, CardView, PlayerView } from "../../protocol";
  import { L } from "../../labels";
  import { emblemAbilityBlocked, emblemAbilityCost } from "../../emblemAbilities";
  import Card from "./Card.svelte";

  interface Props {
    seat: Pick<PlayerView, "id" | "name" | "vanguard" | "rank">;
    // Too small for captions: another seat's on the table (the title and
    // the group's name still say which card it is).
    mini?: boolean;
    // A SeatSummary's row: smaller cards, no buttons.
    compact?: boolean;
    // Undefined where nobody may announce (a spectator).
    onActivateAbility?: (card: CardView, abilityIndex: number) => void;
    // Whether the VIEWER holds priority, whoever's seat this is.
    hasPriority?: boolean;
  }

  const {
    seat,
    mini = false,
    compact = false,
    onActivateAbility,
    hasPriority = false,
  }: Props = $props();

  const vanguard = $derived(seat.vanguard ?? null);
  const rank = $derived(seat.rank ?? null);

  // The cost to show on the button: "{4}" of a Rank card's "Command Codes
  // — {4}: …", whose ability word the title keeps.
  function costOf(row: ActivatedAbilityView): string {
    const cost = emblemAbilityCost(row);
    const dash = cost.indexOf(" — ");
    return dash < 0 ? cost : cost.slice(dash + 3);
  }

  // "+2", "−5", "0": a real minus sign, as the ability card's costs use.
  function signed(n: number): string {
    return n > 0 ? `+${n}` : n < 0 ? `−${-n}` : "0";
  }
</script>

{#snippet abilities(card: CardView)}
  {#if onActivateAbility && !compact}
    {#each card.zone_abilities ?? [] as row (row.index)}
      {@const why = emblemAbilityBlocked(row, hasPriority)}
      <button
        type="button"
        class="activate"
        disabled={why !== ""}
        title={why === "" ? (row.label ?? "") : `${row.label ?? ""} (${why})`}
        aria-label={L.vanguardAbility(card.name, costOf(row))}
        onclick={() => onActivateAbility?.(card, row.index)}
      >
        <span class="cost">{costOf(row)}</span>
      </button>
    {/each}
  {/if}
{/snippet}

{#if vanguard || rank}
  <div class="vanguard-slot" class:compact class:mini={mini || compact}>
    {#if vanguard}
      {@const card = vanguard.card}
      <div class="entry" role="group" aria-label={L.vanguard(seat.name, card.name)}>
        <div class="slot" title={`${card.name} · vanguard`}>
          <Card {card} />
        </div>
        <div class="side">
          <span
            class="mods"
            title={`${card.name}: ${signed(vanguard.hand_modifier)} to starting and maximum hand size, ${signed(vanguard.life_modifier)} to starting life`}
          >
            <span class="mod"><b>{signed(vanguard.hand_modifier)}</b> hand</span>
            <span class="mod"><b>{signed(vanguard.life_modifier)}</b> life</span>
          </span>
          {@render abilities(card)}
        </div>
      </div>
    {/if}
    {#if rank}
      <div class="entry" role="group" aria-label={L.rank(seat.name, rank.name)}>
        <div class="slot sideways" title={`${rank.name} · rank`}>
          <div class="turn"><Card card={rank} /></div>
          <span class="caption">Rank</span>
        </div>
        <div class="side">{@render abilities(rank)}</div>
      </div>
    {/if}
  </div>
{/if}

<style>
  /* Sized like ConspiracySlot unless the panel says otherwise: 42% of a
     creature card, less in a seat summary. */
  .vanguard-slot {
    --strip-h: var(--vanguard-h, calc(var(--card-h, 130px) * 0.42));
    display: flex;
    flex: none;
    flex-wrap: wrap;
    align-items: center;
    gap: 3px 8px;
  }
  /* The room the summary's row has left, on two lines where that is not
     enough for one, so the seat's identity keeps its width. */
  .vanguard-slot.compact {
    --strip-h: 48px;
    flex: 1 1 0;
    min-width: min-content;
    align-self: center;
  }
  .entry,
  .side {
    display: flex;
    gap: 4px;
  }
  .entry {
    align-items: center;
  }
  .side {
    flex-direction: column;
    align-items: flex-start;
  }
  .side:empty {
    display: none;
  }
  .slot {
    --card-h: var(--strip-h);
    --card-w: calc(var(--strip-h) * 5 / 7);
    position: relative;
    flex: none;
    width: var(--card-w);
    height: var(--card-h);
    border-radius: 6px;
    box-shadow: 0 0 0 1px var(--accent-line);
  }
  /* A Rank card: the same card on its side. The scan is portrait and is
     turned a quarter clockwise so it reads (PlanarZone's .turn). */
  .slot.sideways {
    width: var(--strip-h);
    height: calc(var(--strip-h) * 5 / 7);
  }
  .turn {
    position: absolute;
    left: 50%;
    top: 50%;
    width: var(--card-w);
    height: var(--card-h);
    transform: translate(-50%, -50%) rotate(90deg);
  }
  /* Every card dealt here is one the engine runs (ADR 0232 §2), so AUTO
     says nothing, and at this size it hides the card. */
  .slot :global(.badge.auto) {
    display: none;
  }
  .mini .caption {
    display: none;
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
  .mods {
    display: flex;
    flex-direction: column;
  }
  .mod {
    font-family: var(--font-mono);
    font-size: 10px;
    line-height: 1.2;
    font-variant-numeric: tabular-nums;
    color: var(--fg-muted);
    white-space: nowrap;
  }
  .mod b {
    color: var(--fg);
    font-weight: 700;
  }
  .activate {
    min-height: 24px;
    max-width: 64px;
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
  /* "{2}, Sacrifice a creature" keeps its start; the title has it all. */
  .cost {
    display: block;
    overflow: hidden;
    text-overflow: ellipsis;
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
