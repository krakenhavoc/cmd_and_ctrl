<script lang="ts">
  import ManaCost from "./ManaCost.svelte";
  // AltCostPaymentModal — S28: pick the card(s) that pay the
  // non-mana half of a chosen alternative cost. Force of Will's
  // "exile a blue card from your hand", Daze's "return an Island you
  // control", Solitude's evoke pitch — and, since S29, escape's
  // "exile five other cards from your graveyard".
  //
  // SacrificeCostModal's plain option list, for the same reason: a
  // cost is not a target, so this is a list of your own cards rather
  // than the board-click targeting flow. It opens immediately after
  // the alternative-cost picker and before every other cost prompt,
  // matching the order the server validates them in.
  //
  // S29 made the count a variable rather than a constant one. The
  // number comes off `pay_options.min` and nothing here knows which
  // keyword is being paid: at one the list behaves as it always did,
  // and above one it becomes a checklist that will not confirm until
  // exactly that many are ticked. "Exactly" is the server's rule too
  // — an escape cost that took four cards for a five-card price
  // would be a cheaper card than the one printed.
  //
  // The life half of the same cost (Force of Will's 1) has no picker
  // — there is nothing to choose — so it is shown as a line of copy
  // and charged server-side.
  //
  // ADR 0111 PR 6: a sheet in the action dock; the confirm and Cancel
  // are the dock's action bar (Enter / Escape through its one key
  // handler).
  //
  // ADR 0135 §2: a discard offer (`discards`) is worded "Discard", and
  // one with a set rule (Foil's "an Island card and another card",
  // `pay_options.each_of`) holds its confirm until the picks fill every
  // part one-to-one, through the sacrifice picker's own matching.
  //
  // #4689: a behold offer (`behold`, Kindle the Inner Flame's "Behold three
  // Elementals") is worded "Behold": its options are cards in your hand and
  // permanents you control, the hand cards are revealed and nothing is
  // spent.
  //
  // A collect evidence offer (`collect_evidence`, Conspiracy Unraveler's
  // "collect evidence 10 rather than pay the mana cost") is worded
  // "Exile": any number of graveyard cards, ready once their total mana
  // value reaches the N, with the running total shown.
  //
  // #6084: a card-type floor (`card_types_at_least`, Nethergoyf's "Exile
  // any number of other cards from your graveyard with four or more card
  // types among them") is the same any-number pick, ready once the card
  // types among the picks (`pay_card_types`, the server's count) reach the
  // N, with the running count and each card's types shown.
  //
  // #9889: an offer whose options come in the engine's payment order
  // (`pay_ordered`, escape's graveyard exile) is listed in that order,
  // cards with a graveyard use last, and has "Choose for me".
  //
  // #9954: collect evidence and the card-type floor list theirs in that
  // order too, and their "Choose for me" fills in the server's sufficient
  // set (`pay_default`).
  import type { AlternativeCostView, CardView } from "../../protocol";
  import { altCostChooseForMe, altCostPayCount, altCostPayCountIsX } from "../../targeting";
  import { canFillEachOf, fillsEachOf } from "../../sacrificeCost";
  import { cardTypesAmong, exileCostManaValueTotal } from "../../exileCost";
  import { cancelAction, confirmAction } from "../../dock";
  import { zoomKey } from "../../touchInspect";
  import DockSheet from "./DockSheet.svelte";
  import PickDropNote from "./PickDropNote.svelte";

  interface Props {
    // The spell being cast; null closes the modal.
    card: CardView | null;
    // The offer being paid, for its label, its life component and
    // how many cards it demands.
    offer: AlternativeCostView | null;
    // The cards that can pay, already filtered by the server.
    options: CardView[];
    onConfirm: (instanceIDs: string[]) => void;
    onCancel: () => void;
  }

  const { card, offer, options, onConfirm, onCancel }: Props = $props();

  const need = $derived(altCostPayCount(offer ?? undefined));
  // #6122: "Exile X cards from your graveyard" — any number, none
  // included; the number picked is the spell's X.
  const countIsX = $derived(altCostPayCountIsX(offer ?? undefined));
  const evidence = $derived(offer?.collect_evidence ?? 0);
  const typesFloor = $derived(offer?.card_types_at_least ?? 0);
  // Any number of cards up to a floor, rather than a printed count.
  const anyNumber = $derived(evidence > 0 || typesFloor > 0);
  const verb = $derived(
    offer?.behold ? "Behold" : offer?.discards ? "Discard" : anyNumber ? "Exile" : "Pay",
  );
  const purpose = $derived(offer?.behold ? " to behold" : offer?.discards ? " to discard" : "");
  const eachOf = $derived(offer?.pay_options?.each_of);

  let chosen = $state<string[]>([]);
  const evidenceTotal = $derived(evidence > 0 ? exileCostManaValueTotal(options, chosen) : 0);
  const optionsTotal = $derived(
    evidence > 0
      ? exileCostManaValueTotal(
          options,
          options.map((c) => c.instance_id),
        )
      : 0,
  );
  const typesChosen = $derived(typesFloor > 0 ? cardTypesAmong(offer?.pay_card_types, chosen) : 0);
  const typesAvailable = $derived(
    typesFloor > 0
      ? cardTypesAmong(
          offer?.pay_card_types,
          options.map((c) => c.instance_id),
        )
      : 0,
  );
  const ready = $derived(
    countIsX
      ? true
      : evidence > 0
        ? chosen.length > 0 && evidenceTotal >= evidence
        : typesFloor > 0
          ? chosen.length > 0 && typesChosen >= typesFloor
          : chosen.length === need && fillsEachOf(chosen, eachOf),
  );
  const shortfall = $derived(
    countIsX
      ? false
      : evidence > 0
        ? optionsTotal < evidence
        : typesFloor > 0
          ? typesAvailable < typesFloor
          : options.length < need || !canFillEachOf(eachOf),
  );

  // Reset when a different cast opens the prompt.
  let lastCardID: string | null = null;
  $effect(() => {
    const id = card?.instance_id ?? null;
    if (id !== lastCardID) {
      lastCardID = id;
      chosen = [];
    }
  });

  // At a count of one the list stays a radio group — picking a
  // second card replaces the first rather than erroring, which is
  // what every single-card cost did before S29.
  function toggle(instanceID: string): void {
    if (anyNumber || countIsX) {
      chosen = chosen.includes(instanceID)
        ? chosen.filter((id) => id !== instanceID)
        : [...chosen, instanceID];
      return;
    }
    if (need === 1) {
      chosen = chosen[0] === instanceID ? [] : [instanceID];
      return;
    }
    if (chosen.includes(instanceID)) {
      chosen = chosen.filter((id) => id !== instanceID);
      return;
    }
    if (chosen.length >= need) return;
    chosen = [...chosen, instanceID];
  }

  // #9889: escape's "exile N other cards from your graveyard" lists its
  // options in the engine's payment order (`pay_ordered`), so "Choose for
  // me" fills in the first N, as delve's picker does. It never confirms.
  // #9954: an any-number floor fills in `pay_default` instead.
  const forMe = $derived(
    altCostChooseForMe(
      offer ?? undefined,
      options.map((c) => c.instance_id),
    ),
  );

  function confirm(): void {
    if (!ready) return;
    onConfirm(chosen);
  }
</script>

{#if card && offer}
  <DockSheet
    label={card.name}
    src="alternative cost · CR 118.9"
    width={560}
    sheetKey={`altpay:${card.instance_id}:${offer.key}`}
    primary={confirmAction(verb, confirm, { disabled: !ready })}
    secondary={[
      ...(forMe.length > 0
        ? [{ id: "choose-for-me", label: "Choose for me", onPress: () => (chosen = [...forMe]) }]
        : []),
      cancelAction(onCancel),
    ]}
  >
    <p class="prompt-hint">
      {offer.label ?? offer.key}. Choose {offer.pay_label ?? "a card"}{purpose}.
      {#if offer.behold}
        Cards from your hand are revealed; nothing leaves its zone.
      {/if}
      {#if countIsX}
        <span class="tally">X = {chosen.length}</span>
      {:else if evidence > 0}
        <span class="tally">mana value {evidenceTotal} of {evidence}</span>
      {:else if typesFloor > 0}
        <span class="tally">card types {typesChosen} of {typesFloor}</span>
      {:else if need > 1}
        <span class="tally">{chosen.length} of {need}</span>
      {/if}
      {#if offer.life}
        You also pay {offer.life} life.
      {/if}
    </p>
    <PickDropNote bind:chosen {options} />
    {#if eachOf && eachOf.length > 0}
      <p class="prompt-hint">
        One card for each part: {eachOf.map((g) => g.label).join(", ")}.
      </p>
    {/if}
    {#if shortfall}
      <p class="prompt-hint error">You have nothing that can pay this cost.</p>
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
              onclick={() => toggle(c.instance_id)}
            >
              <span class="prompt-radio" aria-hidden="true"></span>
              <span class="name">{c.name}</span>
              {#if typesFloor > 0 && offer.pay_card_types?.[c.instance_id]?.length}
                <span class="note types">{offer.pay_card_types[c.instance_id].join(" ")}</span>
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
  .types {
    opacity: 0.8;
  }
  .tally {
    font-family: var(--font-mono);
    opacity: 0.8;
  }
</style>
