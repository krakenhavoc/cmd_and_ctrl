<script lang="ts">
  import ManaCost from "./ManaCost.svelte";
  // DiscardCostModal — S21 sub-PR 5: pick the cards that pay a
  // spell's additional cost ("As an additional cost to cast this
  // spell, discard a card").
  //
  // Opens first in the cast flow, before X / modes / targeting.
  // Not because the rules pay costs first — CR 601.2h comes after
  // targets at 601.2c — but because the whole cast rides one
  // cast_spell message, so collection order is a UI choice, and
  // this is the choice most likely to make a player back out.
  //
  // A cost is not a target: it can't be responded to, and nothing
  // can make a card in your own hand an illegal choice. So this is
  // a plain list rather than the board-click targeting flow, and
  // the same shape as SacrificeCostModal.
  //
  // ADR 0111 PR 6: a sheet in the action dock; the confirm and Cancel
  // are the dock's action bar (Enter / Escape through its one key
  // handler).
  import type { CardView } from "../../protocol";
  import { cancelAction, confirmAction } from "../../dock";
  import { zoomKey } from "../../touchInspect";
  import DockSheet from "./DockSheet.svelte";
  import PickDropNote from "./PickDropNote.svelte";
  import {
    exileCostManaValueTotal,
    exileCostSameGraveyard,
    exileCostSymbolTotal,
  } from "../../exileCost";
  import {
    canPickDifferentNames,
    discardNameRepeats,
    discardNamesDiffer,
    discardNamesShared,
    canPickSameName,
    discardNameJoins,
  } from "../../discardNames";

  interface Props {
    // The spell being cast; null closes the modal.
    card: CardView | null;
    // Cards in the caster's hand that can pay — everything except
    // the spell itself (CR 601.2a puts it on the stack first).
    options: CardView[];
    onConfirm: (instanceIDs: string[]) => void;
    onCancel: () => void;
    // #660: how many cards and what the clause says, for a payment
    // whose count does not live on `additional_cost`. An activated
    // ability's "Discard a creature card" (Fauna Shaman) is the same
    // question one cost site over, so it opens this modal with the
    // count and label from `discard_cost_n` / `discard_cost_label`
    // rather than growing a second picker.
    need?: number;
    label?: string;
    // #1283: the same picker for "Exile a card from your hand"
    // (Cadaverous Bloom). The verb is the button and the note is the
    // header's small print; both default to the discard wording.
    verb?: string;
    note?: string;
    // #1297: where the cards have to be, for the shortfall message —
    // "in your graveyard" for Grim Lavamancer's "Exile two cards from
    // your graveyard". Defaults to the hand, which is every discard.
    where?: string;
    // #2527: "Discard X cards" (Gix, Yawgmoth Praetor): the count is
    // the X being announced, so there is no number to reach. Any
    // number of the offered cards, none included, is a legal answer,
    // and the confirm names how many.
    variable?: boolean;
    // "Exile any number of … with N or more <colour> mana symbols among
    // their mana costs" (Baron Helmut Zemo's boast): a variable pick that
    // is enough once the picked cards' printed costs hold `symbolMin`
    // symbols of the colour letter `symbolColor`. The confirm waits for the
    // floor and the header shows the running total; the server checks it
    // again.
    symbolColor?: string;
    symbolMin?: number;
    // #5193: collect evidence N — a variable pick that is enough once the
    // picked cards' total mana value reaches `manaValueMin`. The confirm
    // waits for it and the header shows the running total; the server
    // checks it again.
    manaValueMin?: number;
    // #4896: "Discard three cards with different names" (Ormos, Archive
    // Keeper): a card whose name is already picked is greyed, the confirm
    // waits for a set whose names differ, and a hand without enough names
    // is short however many cards it holds.
    differentNames?: boolean;
    // #6264: "Discard two nonland cards with the same name" (Sphinx of
    // the Chimes): a card that shares no name with those already picked is
    // greyed, the confirm waits for a set that shares one, and a hand with
    // no name held often enough is short.
    sameName?: boolean;
    // S82 #5458: "Exile two creature cards from a single graveyard" (Night
    // Soil): the options span every graveyard; a card from a graveyard other
    // than the first pick's is greyed, and `ownerName` labels each card
    // with whose graveyard it is in.
    sameGraveyard?: boolean;
    ownerName?: (owner: string) => string;
  }

  const {
    card,
    options,
    onConfirm,
    onCancel,
    need: needOverride,
    label: labelOverride,
    verb = "Discard",
    note = "additional cost · CR 601.2f",
    where = "in hand",
    variable = false,
    symbolColor,
    symbolMin,
    manaValueMin,
    differentNames = false,
    sameName = false,
    sameGraveyard = false,
    ownerName,
  }: Props = $props();

  const need = $derived(needOverride ?? card?.additional_cost?.discard_cards ?? 0);
  const label = $derived(labelOverride ?? card?.additional_cost?.label ?? "Discard a card");

  let chosen = $state<string[]>([]);

  // Reset when a different cast opens the prompt.
  let lastCardID: string | null = null;
  $effect(() => {
    const id = card?.instance_id ?? null;
    if (id !== lastCardID) {
      lastCardID = id;
      chosen = [];
    }
  });

  const symbolTotal = $derived(
    symbolColor ? exileCostSymbolTotal(options, chosen, symbolColor) : 0,
  );
  const manaValueTotal = $derived(manaValueMin ? exileCostManaValueTotal(options, chosen) : 0);
  const floorMet = $derived(
    (!symbolColor || !symbolMin || symbolTotal >= symbolMin) &&
      (!manaValueMin || manaValueTotal >= manaValueMin),
  );
  const ready = $derived(
    variable
      ? floorMet
      : need > 0 &&
          chosen.length === need &&
          (!differentNames || discardNamesDiffer(options, chosen)) &&
          (!sameName || discardNamesShared(options, chosen)) &&
          (!sameGraveyard || chosen.every((id) => exileCostSameGraveyard(options, chosen, id))),
  );
  const short = $derived(
    !variable &&
      (options.length < need ||
        (differentNames && !canPickDifferentNames(options, need)) ||
        (sameName && !canPickSameName(options, need))),
  );

  function toggle(id: string): void {
    if (chosen.includes(id)) {
      chosen = chosen.filter((c) => c !== id);
      return;
    }
    if (!variable && chosen.length >= need) return;
    if (differentNames && discardNameRepeats(options, chosen, id)) return;
    if (sameName && !discardNameJoins(options, chosen, id)) return;
    if (sameGraveyard && !exileCostSameGraveyard(options, chosen, id)) return;
    chosen = [...chosen, id];
  }

  function confirm(): void {
    if (!ready) return;
    onConfirm(chosen);
  }
</script>

{#if card}
  <DockSheet
    label={card.name}
    src={note}
    width={560}
    sheetKey={`discardcost:${card.instance_id}:${verb}:${label ?? ""}`}
    count={variable
      ? symbolColor && symbolMin
        ? `${chosen.length} picked · ${symbolTotal} / ${symbolMin} ${symbolColor} symbols`
        : manaValueMin
          ? `${chosen.length} picked · mana value ${manaValueTotal} / ${manaValueMin}`
          : `${chosen.length} picked`
      : need > 1
        ? `${chosen.length} / ${need} picked`
        : undefined}
    primary={confirmAction(variable ? `${verb} ${chosen.length}` : verb, confirm, {
      disabled: !ready,
    })}
    secondary={[cancelAction(onCancel)]}
  >
    <p class="prompt-hint">{variable ? `Pick any number — ${label}` : label}</p>
    <PickDropNote bind:chosen {options} />
    {#if differentNames}
      <p class="prompt-hint">The ones you pick must have different names.</p>
    {/if}
    {#if sameName}
      <p class="prompt-hint">The ones you pick must have the same name.</p>
    {/if}
    {#if sameGraveyard}
      <p class="prompt-hint">The ones you pick must all be in the same graveyard.</p>
    {/if}
    {#if short}
      <p class="prompt-hint error">
        {#if differentNames && options.length >= need}
          You don't have {need} cards with different names {where}.
        {:else if sameName && options.length >= need}
          You don't have {need} cards with the same name {where}.
        {:else}
          You need {need} card{need === 1 ? "" : "s"}
          {where} to pay this cost.
        {/if}
      </p>
    {:else}
      <ul class="prompt-options">
        {#each options as c (c.instance_id)}
          <li>
            <button
              type="button"
              class="prompt-opt"
              use:zoomKey={c}
              class:on={chosen.includes(c.instance_id)}
              aria-pressed={chosen.includes(c.instance_id)}
              disabled={(differentNames && discardNameRepeats(options, chosen, c.instance_id)) ||
                (sameName && !discardNameJoins(options, chosen, c.instance_id)) ||
                (sameGraveyard && !exileCostSameGraveyard(options, chosen, c.instance_id))}
              onclick={() => toggle(c.instance_id)}
            >
              <span class="prompt-radio" aria-hidden="true"></span>
              <span class="name">{c.name}</span>
              {#if sameGraveyard && ownerName && c.owner}
                <span class="note">{ownerName(c.owner)}'s graveyard</span>
              {/if}
              {#if c.mana_cost}
                <span class="note cost"><ManaCost cost={c.mana_cost} size={14} /></span>
              {/if}
            </button>
          </li>
        {/each}
      </ul>
    {/if}
  </DockSheet>
{/if}

<style>
  .name {
    flex: 1 1 auto;
  }
  .cost {
    font-family: var(--font-mono);
  }
</style>
