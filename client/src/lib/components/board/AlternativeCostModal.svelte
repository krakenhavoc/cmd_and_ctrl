<script lang="ts">
  import ManaCost from "./ManaCost.svelte";
  // AlternativeCostModal — S22: choose the cost a spell is cast for
  // when the card offers one paid INSTEAD of its mana cost. Overload,
  // evoke, cleave.
  //
  // The shape is DiscardCostModal's plain option list rather than the
  // board-click targeting flow, for the same reason: a cost is not a
  // target. What differs is that this prompt is optional. An
  // additional cost is a demand — a card that says "discard a card"
  // gives you no way out — whereas "you MAY cast this spell for its
  // overload cost" leaves the printed cost available, so it is listed
  // first as an ordinary option and is the default the keyboard
  // confirms.
  //
  // #1012: "leaves the printed cost available" is not true of every
  // cast, and the modal used to assume it was. A flashback cast out
  // of the graveyard may not be announced at the cost in the card's
  // corner (CR 702.34a, rule 3 of validateCastPathLocked), so "Its
  // mana cost" was a preselected default the server would refuse with
  // ErrCastCostRequired. The server now says so —
  // `alternative_cost_required` — and the row is dropped rather than
  // disabled: an option that cannot ever be taken for this cast is
  // not a choice the player declined, it is one the card does not
  // offer here.
  //
  // It opens before every other cast prompt, and that is not a UI
  // preference the way DiscardCostModal's position is: overload and
  // cleave rewrite the target clause, so the answer here decides what
  // the targeting prompt after it is even allowed to offer.
  //
  // ADR 0073 (#664) puts the OPTIONAL ADDITIONAL costs in the same
  // prompt rather than in a modal of their own — kicker, multikicker,
  // buyback. They are the same question asked at the same moment
  // ("what am I paying for this?"), CR 601.2b announces them
  // together, and a second modal would be one more click for no extra
  // decision. They also COMPOSE with the radio list above them: an
  // alternative cost REPLACES the mana cost and an optional one ADDS
  // to whichever cost is being paid, so the toggles stay live
  // whichever radio is selected.
  //
  // A card with optional costs and no alternative costs opens this
  // same modal with only the add-ons showing, which is why the
  // heading and the hint are written for both.
  //
  // #1267 (CR 702.174a): a gift offer is one more toggle, with one
  // more question under it — WHICH opponent the gift is promised to.
  // The radio list of opponents appears only while the toggle is on,
  // and Cast stays disabled until one is picked, because the server
  // refuses a gift announced with nobody to receive it.
  //
  // ADR 0111 PR 6: a sheet in the action dock; the confirm and Cancel
  // are the dock's action bar (Enter / Escape through its one key
  // handler).
  import type { CardView, PlayerView } from "../../protocol";
  //
  // ADR 0100 §5: an either/or additional cost ("sacrifice an artifact
  // or discard a card") is one more radio group here — the same
  // "what am I paying for this?" question, which CR 601.2b announces
  // with the others. It is NOT optional: one branch must be chosen, it
  // starts on the first branch the server says is payable, and an
  // unpayable branch is shown disabled. The chosen branch's own picker
  // (discard, sacrifice, blight) opens next in the chain.
  //
  // ADR 0202 (CR 702.47a): an Arcane spell offers the splice cards in the
  // caster's hand as one more group of toggles — revealing one and paying
  // its splice cost is the same CR 601.2b "what am I paying for this?"
  // question. The order they are ticked is the order their text happens
  // (CR 702.47b), and each ticked row says so.
  //
  // ADR 0150 §5 (CR 702.132a): a spell with assist adds an Assist row —
  // "Ask a player to help pay (up to {3})" — with nobody picked by
  // default. The pick rides the cast as `assist_player`, and the cast
  // waits for that player's answer. A bot always answers 0, and its row
  // says so (owner decision 8).
  //
  // #5363 (CR 601.3c): an optional cost marked `opens_flash` ("you may
  // cast this spell as though it had flash if you pay {2} more") is the
  // only way some claims can be cast right now — the server says which
  // (`opens_flash_required`, on the card for the printed cost and on each
  // offer). Choosing such a claim ticks that cost, its row says it is
  // needed now, and while it is unticked a sentence says why and Cast
  // waits, because the server would refuse the cast for timing.
  import { L } from "../../labels";
  import { fetchAutoTapPreview } from "../../api";
  import { castPreviewParams } from "../../castPreview";
  import { chargedCost } from "../../castStrip";
  import type { CastChoices } from "../../targeting";
  import {
    assistOf,
    assistPlayerLabel,
    castableAlternativeCostsOf,
    castsFaceName,
    costBranchesOf,
    firstPayableBranch,
    optionalCostLifeShort,
    optionalCostMaxTimes,
    altCostOpponentOptions,
    optionalCostOpponentOptions,
    optionalCostPayOptions,
    optionalCostSelection,
    optionalCostsOf,
    withoutGroupMates,
    opensFlashCostToPreselect,
    opensFlashRequired,
    printedCostCastableNow,
    spliceOffersOf,
  } from "../../targeting";
  import { cancelAction, confirmAction } from "../../dock";
  import DockSheet from "./DockSheet.svelte";

  interface Props {
    // The spell being cast; null closes the modal.
    card: CardView | null;
    // Fires with the chosen cost's key (or undefined for "pay the
    // printed mana cost") and the optional costs being paid, as
    // repeated indices. #1267: plus the opponent a gift is promised
    // to, present exactly when a gift offer is being paid.
    // ADR 0100: and the either/or branch, present exactly when the card
    // has branches.
    // ADR 0150 §5: and the player asked to help pay, when one was picked.
    // ADR 0202: and the cards spliced onto it, in the order ticked.
    // #4055: and the opponent each ticked splice card's "An opponent gains
    // N life" cost gives its life to, by splice card.
    onConfirm: (
      key: string | undefined,
      optional: number[],
      giftOpponent?: string,
      costBranch?: number,
      assistPlayer?: string,
      splices?: string[],
      spliceOpponents?: Record<string, string>,
      // #6256: the opponent an alternative cost's "have an opponent
      // gain N life" gives the life to, present exactly when the
      // claimed offer charges it. Last, so the arguments before it keep
      // their places.
      altCostOpponent?: string,
    ) => void;
    onCancel: () => void;
    // #1267: the table, so a gift's opponent picker can name players
    // rather than print their IDs.
    seats?: PlayerView[];
    // ADR 0150 §5: a forced cast pays no mana, so it offers no Assist row.
    forceCast?: boolean;
    // #3270: the offer to start on when the card has it, so a free cast
    // the player just picked (Buster Sword) opens on its free offer
    // rather than on the printed cost.
    preferKey?: string;
    // #7760: the table and the choices announced before this prompt
    // (zone, face), so the picker can ask the auto-tap preview how many
    // times each optional cost's mana can be paid. Without a gameID it
    // asks nothing and shows no mana hint.
    gameID?: string;
    castChoices?: CastChoices;
  }

  const {
    card,
    onConfirm,
    onCancel,
    seats = [],
    forceCast = false,
    preferKey = undefined,
    gameID = undefined,
    castChoices = undefined,
  }: Props = $props();

  // ADR 0150 §5: the Assist row's offer, and the player picked (none by
  // default: casting alone is the ordinary answer).
  const assist = $derived(card ? assistOf(card, forceCast) : undefined);
  let assistTo = $state<string | undefined>(undefined);
  const assistPlayer = $derived(
    assist && assistTo !== undefined && assist.players.includes(assistTo) ? assistTo : undefined,
  );

  function playerName(id: string): string {
    return seats.find((s) => s.id === id)?.name ?? "Opponent";
  }

  // #1686: castableAlternativeCostsOf drops an offer the engine would
  // refuse RIGHT NOW for timing (a live miracle grant's claim has its
  // own clock, instant-speed, independent of the printed cost's) —
  // alternativeCostsOf alone would still show it, exactly as it did
  // before this fix, next to a printed cost the server would then
  // reject with a sorcery-speed error.
  const offers = $derived(card ? castableAlternativeCostsOf(card) : []);
  const addOns = $derived(card ? optionalCostsOf(card) : []);
  // ADR 0202: the splice cards, and the ones ticked, in the order ticked.
  const spliceOffers = $derived(card ? spliceOffersOf(card) : []);
  let splicing = $state<string[]>([]);
  function toggleSplice(id: string): void {
    if (splicing.includes(id)) {
      splicing = splicing.filter((s) => s !== id);
      const { [id]: _dropped, ...rest } = spliceOppTo;
      spliceOppTo = rest;
      return;
    }
    splicing = [...splicing, id];
  }
  // #4055: a ticked splice card whose cost is "An opponent gains N life"
  // asks which opponent, as gift does. A drop of the toggle forgets the
  // pick, and a pick that is no longer offered is not sent.
  let spliceOppTo = $state<Record<string, string>>({});
  const spliceOpponents = $derived.by(() => {
    const out: Record<string, string> = {};
    for (const id of splicing) {
      const offer = spliceOffers.find((o) => o.card_id === id);
      const pick = spliceOppTo[id];
      if (
        offer?.chooses_opponent &&
        pick !== undefined &&
        (offer.opponent_options ?? []).includes(pick)
      ) {
        out[id] = pick;
      }
    }
    return out;
  });
  const spliceOpponentsMissing = $derived(
    splicing.some((id) => {
      const offer = spliceOffers.find((o) => o.card_id === id);
      return offer?.chooses_opponent === true && spliceOpponents[id] === undefined;
    }),
  );
  // #1012 / #1686: whether "Its mana cost" is a row at all — on the
  // zone-and-payability question AND on timing.
  const printedOK = $derived(card ? printedCostCastableNow(card) : true);

  // How many times each optional cost is being paid, by index. A Map
  // rather than an array so the wire shape is built in exactly one
  // place (optionalCostSelection) and the picker never has to think
  // about repeated indices.
  let paying = $state(new Map<number, number>());

  // An offer whose sacrifice list is present-and-empty cannot be
  // taken right now — a Constant Mists with no land. Disabled rather
  // than hidden: the card prints the cost, and hiding it would look
  // like a bug.
  function unpayable(index: number): boolean {
    const offer = addOns[index];
    if (!offer) return true;
    // ADR 0129 §5: an energy cost the viewer cannot pay even once.
    if (offer.energy_short === true) return true;
    // #5782: a fixed life payment the viewer can't make (CR 119.4).
    if (optionalCostLifeShort(offer) !== undefined) return true;
    const options = optionalCostPayOptions(offer);
    if (options !== undefined && options.length === 0) return true;
    // #1267: a gift with nobody left to promise it to.
    const opponents = optionalCostOpponentOptions(offer);
    return opponents !== undefined && opponents.length === 0;
  }

  // #1267: the opponent the gift is promised to. Only read while the
  // gift offer is being paid.
  let giftTo = $state<string | undefined>(undefined);

  // #6256: the opponent the chosen alternative cost gives its life to
  // ("have an opponent gain 3 life"), and the pick, dropped when the
  // offer changes or the opponent is no longer offered.
  let altCostTo = $state<string | undefined>(undefined);
  const altCostGainers = $derived(altCostOpponentOptions(offers.find((o) => o.key === chosen)));
  const altCostOpponent = $derived(
    altCostGainers !== undefined && altCostTo !== undefined && altCostGainers.includes(altCostTo)
      ? altCostTo
      : undefined,
  );

  // The gift offer being paid, if any. At most one per card.
  const giftOffer = $derived(
    addOns.find((o) => o.chooses_opponent === true && timesPaid(o.index) > 0),
  );
  // A drop of the toggle forgets the pick, and a pick that is no
  // longer offered is not sent.
  const giftOpponent = $derived(
    giftOffer && giftTo !== undefined && (giftOffer.opponent_options ?? []).includes(giftTo)
      ? giftTo
      : undefined,
  );
  // ADR 0100: the either/or branches, and the one being paid. Required
  // when the card has any, so Cast waits for a payable one.
  const branches = $derived(card ? costBranchesOf(card) : []);
  let branch = $state<number | undefined>(undefined);
  const branchOK = $derived(
    branches.length === 0 || (branch !== undefined && branches[branch]?.payable === true),
  );
  // undefined = the printed mana cost; see the reset below.
  let chosen = $state<string | undefined>(undefined);
  // #5363: the chosen claim is castable now only with an `opens_flash`
  // cost, and none is being paid.
  const flashNeeded = $derived(card ? opensFlashRequired(card, chosen) : false);
  const flashCosts = $derived(addOns.filter((o) => o.opens_flash === true));
  const flashMissing = $derived(flashNeeded && !flashCosts.some((o) => timesPaid(o.index) > 0));
  const flashSentence = $derived.by(() => {
    const names = flashCosts.map((o) => `“${o.label ?? o.key}”`);
    const which = names.length === 1 ? names[0] : `one of ${names.join(" or ")}`;
    return `You can cast this now only by also paying ${which}. Without it, wait until you could cast a sorcery.`;
  });
  const canConfirm = $derived(
    (altCostGainers === undefined || altCostOpponent !== undefined) &&
      (giftOffer === undefined || giftOpponent !== undefined) &&
      branchOK &&
      !spliceOpponentsMissing &&
      !flashMissing,
  );

  // ordinal names a spliced text's place in the order: "first".
  function ordinal(n: number): string {
    return ["first", "second", "third", "fourth", "fifth"][n - 1] ?? `${n}th`;
  }

  // energyCost spells n energy as pips for ManaCost: "{E}{E}".
  function energyCost(n: number): string {
    return "{E}".repeat(n);
  }

  function timesPaid(index: number): number {
    return paying.get(index) ?? 0;
  }

  function setTimes(index: number, n: number): void {
    const offer = addOns[index];
    if (!offer) return;
    const capped = Math.max(0, Math.min(n, optionalCostMaxTimes(offer)));
    const next = new Map(paying);
    if (capped === 0) next.delete(index);
    else next.set(index, capped);
    paying = withoutGroupMates(addOns, next, index);
  }

  function toggle(index: number): void {
    setTimes(index, timesPaid(index) > 0 ? 0 : 1);
  }

  // #5363: tick the `opens_flash` cost the chosen claim needs right now,
  // unless one is already being paid or none can be.
  function preselectFlashCost(key: string | undefined): void {
    if (!card) return;
    const index = opensFlashCostToPreselect(card, key, paying, (o) => !unpayable(o.index));
    if (index !== undefined) setTimes(index, 1);
  }

  // choose selects a claim, and ticks the cost it needs to be cast now.
  function choose(key: string | undefined): void {
    chosen = key;
    preselectFlashCost(key);
  }

  // undefined = the printed mana cost. Reset whenever a different
  // cast opens the prompt, so last turn's overload isn't preselected.
  //
  // #1012: when the printed cost is not claimable from this zone the
  // default is the FIRST offer instead, because `undefined` there is
  // an announcement the server refuses and the confirm button must
  // never start on one.
  let lastCardID: string | null = null;
  $effect(() => {
    const id = card?.instance_id ?? null;
    if (id !== lastCardID) {
      lastCardID = id;
      chosen =
        preferKey !== undefined && offers.some((o) => o.key === preferKey)
          ? preferKey
          : printedOK
            ? undefined
            : offers[0]?.key;
      paying = new Map();
      preselectFlashCost(chosen);
      giftTo = undefined;
      assistTo = undefined;
      splicing = [];
      spliceOppTo = {};
      branch = card ? firstPayableBranch(card) : undefined;
    }
  });

  // #7760: how many times the auto-tapper can pay each optional cost's
  // mana, with the other choices in this prompt held: the preview's
  // `optional_best`, asked again whenever a choice changes (the latest
  // request wins). It is a hint and blocks nothing: manual payment and
  // paper payment stay available, and the server prices the cast.
  let optionalBest = $state<Map<number, number> | null>(null);
  let bestSeq = 0;
  $effect(() => {
    const seq = ++bestSeq;
    const id = card?.instance_id;
    const hasMana = addOns.some((o) => !!o.mana_cost);
    const cast = castPreviewParams({
      ...(castChoices ?? {}),
      altCost: chosen,
      optionalCosts: optionalCostSelection(paying),
      costBranch: branches.length > 0 ? branch : undefined,
    });
    if (!gameID || !id || !hasMana || forceCast) {
      optionalBest = null;
      return;
    }
    fetchAutoTapPreview(gameID, id, { cast, optionalBest: true })
      .then((p) => {
        if (seq !== bestSeq) return;
        optionalBest = new Map((p.optional_best ?? []).map((e) => [e.index, e.best]));
      })
      .catch(() => {
        if (seq === bestSeq) optionalBest = null;
      });
  });

  // manaHint is the line under an optional cost the preview has
  // answered for: a kicker it can't pay, or how many times a stepper's
  // mana can be paid. Nothing for a cost with no mana part, or when the
  // cast can't be paid even without it (the cast's own refusal says so).
  function manaHint(offer: (typeof addOns)[number]): string | undefined {
    if (!offer.mana_cost || !optionalBest) return undefined;
    const best = optionalBest.get(offer.index);
    if (best === undefined) return undefined;
    if (optionalCostMaxTimes(offer) > 1) return L.optionalCostManaCeiling(best);
    return best === 0 ? L.optionalCostManaShort : undefined;
  }

  function confirm(): void {
    if (!canConfirm) return;
    onConfirm(
      chosen,
      optionalCostSelection(paying),
      giftOpponent,
      branches.length > 0 ? branch : undefined,
      assistPlayer,
      splicing.filter((id) => spliceOffers.some((o) => o.card_id === id)),
      spliceOpponents,
      altCostOpponent,
    );
  }
</script>

{#if card}
  <DockSheet
    label={card.name}
    src={offers.length > 0
      ? "alternative cost · CR 118.9"
      : addOns.length > 0 || branches.length > 0 || spliceOffers.length > 0
        ? "additional cost · CR 118.8"
        : "assist · CR 702.132a"}
    width={560}
    sheetKey={`alt:${card.instance_id}`}
    primary={confirmAction("Cast", confirm, {
      disabled: !canConfirm,
      title: canConfirm
        ? undefined
        : !branchOK
          ? "Choose an additional cost you can pay"
          : flashMissing
            ? flashSentence
            : spliceOpponentsMissing && (giftOffer === undefined || giftOpponent !== undefined)
              ? "Choose which opponent gains the life"
              : "Choose an opponent to promise the gift to",
    })}
    secondary={[cancelAction(onCancel)]}
  >
    <p class="prompt-hint">
      {offers.length === 0 &&
      addOns.length === 0 &&
      branches.length === 0 &&
      spliceOffers.length === 0 &&
      assist
        ? "Ask another player to help pay?"
        : offers.length === 0 && addOns.length === 0 && spliceOffers.length === 0
          ? "Pay which additional cost?"
          : offers.length === 0
            ? "Pay any additional costs?"
            : printedOK
              ? "Cast this for which cost?"
              : "Cast this for which cost? Its mana cost can't be paid from here."}
    </p>
    {#if offers.length > 0}
      <ul class="prompt-options">
        {#if printedOK}
          {@const printedPrice = chargedCost(card, undefined, card.mana_cost)}
          <li>
            <button
              type="button"
              class="prompt-opt"
              class:on={chosen === undefined}
              aria-pressed={chosen === undefined}
              onclick={() => choose(undefined)}
            >
              <span class="prompt-radio" aria-hidden="true"></span>
              <span class="name">Its mana cost</span>
              {#if printedPrice}
                <span class="note cost"><ManaCost cost={printedPrice} size={14} /></span>
              {/if}
            </button>
          </li>
        {/if}
        {#each offers as offer (offer.key)}
          {@const offerPrice = chargedCost(card, offer.key, offer.mana_cost)}
          <li>
            <button
              type="button"
              class="prompt-opt"
              class:on={chosen === offer.key}
              aria-pressed={chosen === offer.key}
              onclick={() => choose(offer.key)}
            >
              <span class="prompt-radio" aria-hidden="true"></span>
              <span class="name"
                >{offer.label ?? offer.key}{#if castsFaceName(card, offer)}
                  <span class="casts-face">casts {castsFaceName(card, offer)}</span>{/if}</span
              >
              {#if offerPrice}
                <span class="note cost"><ManaCost cost={offerPrice} size={14} /></span>
              {/if}
              {#if offer.energy}
                <span class="note cost"><ManaCost cost={energyCost(offer.energy)} size={14} /></span
                >
              {/if}
            </button>
            {#if chosen === offer.key && altCostGainers !== undefined}
              <!-- #6256, CR 118.9: "have an opponent gain N life" — which
                   opponent is part of paying the cost. -->
              <div class="gift-picker" role="radiogroup" aria-label="Which opponent gains the life">
                <p class="prompt-hint gift-hint">
                  Which opponent gains the life: <span class="prompt-src" aria-hidden="true"
                    >CR 118.9</span
                  >
                </p>
                {#if altCostGainers.length === 0}
                  <p class="prompt-hint">No opponent can gain life, so this cost can't be paid.</p>
                {:else}
                  <ul class="prompt-options">
                    {#each altCostGainers as pid (pid)}
                      <li>
                        <button
                          type="button"
                          class="prompt-opt"
                          role="radio"
                          class:on={altCostOpponent === pid}
                          aria-checked={altCostOpponent === pid}
                          onclick={() => (altCostTo = pid)}
                        >
                          <span class="prompt-radio" aria-hidden="true"></span>
                          <span class="name">{playerName(pid)}</span>
                        </button>
                      </li>
                    {/each}
                  </ul>
                {/if}
              </div>
            {/if}
          </li>
        {/each}
      </ul>
    {/if}
    {#if branches.length > 0}
      <p class="prompt-hint add-on-hint">
        {card.additional_cost?.label ?? "Additional cost"}
        <span class="prompt-src" aria-hidden="true">CR 601.2b</span>
      </p>
      <ul class="prompt-options" role="radiogroup" aria-label="Additional cost">
        {#each branches as b, i (i)}
          <li>
            <button
              type="button"
              class="prompt-opt"
              role="radio"
              class:on={branch === i}
              aria-checked={branch === i}
              disabled={b.payable !== true}
              title={b.payable === true ? undefined : "You can't pay this right now"}
              onclick={() => (branch = i)}
            >
              <span class="prompt-radio" aria-hidden="true"></span>
              <span class="name">{b.label ?? b.key}</span>
              {#if b.mana_cost}
                <span class="note cost"><ManaCost cost={b.mana_cost} size={14} /></span>
              {/if}
            </button>
          </li>
        {/each}
      </ul>
    {/if}
    {#if addOns.length > 0}
      <p class="prompt-hint add-on-hint">
        Additional costs <span class="prompt-src" aria-hidden="true">CR 601.2b</span>
      </p>
      <ul class="prompt-options">
        {#each addOns as offer (offer.index)}
          <li>
            {#if optionalCostMaxTimes(offer) > 1}
              <div class="prompt-opt stepper" class:on={timesPaid(offer.index) > 0}>
                <span class="name">{offer.label ?? offer.key}</span>
                {#if offer.mana_cost}
                  <span class="note cost"><ManaCost cost={offer.mana_cost} size={14} /></span>
                {/if}
                {#if offer.energy}
                  <span class="note cost"
                    ><ManaCost cost={energyCost(offer.energy)} size={14} /></span
                  >
                {/if}
                <button
                  type="button"
                  class="step"
                  aria-label={`Pay ${offer.label ?? offer.key} one fewer time`}
                  disabled={timesPaid(offer.index) === 0}
                  onclick={() => setTimes(offer.index, timesPaid(offer.index) - 1)}>-</button
                >
                <span class="times" aria-live="polite">x{timesPaid(offer.index)}</span>
                <button
                  type="button"
                  class="step"
                  aria-label={`Pay ${offer.label ?? offer.key} one more time`}
                  disabled={unpayable(offer.index) ||
                    timesPaid(offer.index) >= optionalCostMaxTimes(offer)}
                  onclick={() => setTimes(offer.index, timesPaid(offer.index) + 1)}>+</button
                >
              </div>
              {#if manaHint(offer)}
                <p class="prompt-hint mana-hint">{manaHint(offer)}</p>
              {/if}
            {:else}
              <button
                type="button"
                class="prompt-opt"
                class:on={timesPaid(offer.index) > 0}
                aria-pressed={timesPaid(offer.index) > 0}
                disabled={unpayable(offer.index)}
                title={optionalCostLifeShort(offer)}
                onclick={() => toggle(offer.index)}
              >
                <span class="prompt-radio" aria-hidden="true"></span>
                <span class="name"
                  >{offer.label ?? offer.key}{#if flashNeeded && offer.opens_flash}
                    <span class="casts-face">{L.opensFlashNeededNow}</span>{/if}</span
                >
                {#if offer.mana_cost}
                  <span class="note cost"><ManaCost cost={offer.mana_cost} size={14} /></span>
                {/if}
              </button>
              {#if manaHint(offer)}
                <p class="prompt-hint mana-hint">{manaHint(offer)}</p>
              {/if}
              {#if offer.chooses_opponent && timesPaid(offer.index) > 0}
                <div class="gift-picker" role="radiogroup" aria-label="Promise the gift to">
                  <p class="prompt-hint gift-hint">
                    Promise the gift to: <span class="prompt-src" aria-hidden="true"
                      >CR 702.174a</span
                    >
                  </p>
                  <ul class="prompt-options">
                    {#each optionalCostOpponentOptions(offer) ?? [] as pid (pid)}
                      <li>
                        <button
                          type="button"
                          class="prompt-opt"
                          role="radio"
                          class:on={giftOpponent === pid}
                          aria-checked={giftOpponent === pid}
                          onclick={() => (giftTo = pid)}
                        >
                          <span class="prompt-radio" aria-hidden="true"></span>
                          <span class="name">{playerName(pid)}</span>
                        </button>
                      </li>
                    {/each}
                  </ul>
                </div>
              {/if}
            {/if}
          </li>
        {/each}
      </ul>
    {/if}
    {#if flashMissing}
      <p class="prompt-hint flash-hint" role="status">
        {flashSentence} <span class="prompt-src" aria-hidden="true">CR 601.3c</span>
      </p>
    {/if}
    {#if spliceOffers.length > 0}
      <p class="prompt-hint add-on-hint">
        Splice from your hand <span class="prompt-src" aria-hidden="true">CR 702.47</span>
      </p>
      <ul class="prompt-options" aria-label="Splice onto this spell">
        {#each spliceOffers as offer (offer.card_id)}
          <li>
            <button
              type="button"
              class="prompt-opt"
              class:on={splicing.includes(offer.card_id)}
              aria-pressed={splicing.includes(offer.card_id)}
              onclick={() => toggleSplice(offer.card_id)}
            >
              <span class="prompt-radio" aria-hidden="true"></span>
              <span class="name"
                >{offer.name}{#if splicing.includes(offer.card_id) && splicing.length > 1}
                  <span class="casts-face"
                    >happens {ordinal(splicing.indexOf(offer.card_id) + 1)}, after the spell</span
                  >{/if}</span
              >
              {#if offer.mana_cost}
                <span class="note cost"><ManaCost cost={offer.mana_cost} size={14} /></span>
              {:else if offer.cost_label}
                <span class="note">{offer.cost_label}</span>
              {/if}
            </button>
            {#if offer.chooses_opponent && splicing.includes(offer.card_id)}
              <div class="gift-picker" role="radiogroup" aria-label="Give the life to">
                <p class="prompt-hint gift-hint">
                  Which opponent gains the life: <span class="prompt-src" aria-hidden="true"
                    >CR 702.47a</span
                  >
                </p>
                <ul class="prompt-options">
                  {#each offer.opponent_options ?? [] as pid (pid)}
                    <li>
                      <button
                        type="button"
                        class="prompt-opt"
                        role="radio"
                        class:on={spliceOpponents[offer.card_id] === pid}
                        aria-checked={spliceOpponents[offer.card_id] === pid}
                        onclick={() => (spliceOppTo = { ...spliceOppTo, [offer.card_id]: pid })}
                      >
                        <span class="prompt-radio" aria-hidden="true"></span>
                        <span class="name">{playerName(pid)}</span>
                      </button>
                    </li>
                  {/each}
                </ul>
              </div>
            {/if}
          </li>
        {/each}
      </ul>
    {/if}
    {#if assist}
      <p class="prompt-hint add-on-hint">
        Ask a player to help pay (up to <ManaCost cost={`{${assist.max}}`} size={14} />)
        <span class="prompt-src" aria-hidden="true">CR 702.132a</span>
      </p>
      <ul class="prompt-options" role="radiogroup" aria-label="Ask a player to help pay">
        <li>
          <button
            type="button"
            class="prompt-opt"
            role="radio"
            class:on={assistPlayer === undefined}
            aria-checked={assistPlayer === undefined}
            onclick={() => (assistTo = undefined)}
          >
            <span class="prompt-radio" aria-hidden="true"></span>
            <span class="name">Nobody — pay it all yourself</span>
          </button>
        </li>
        {#each assist.players as pid (pid)}
          <li>
            <button
              type="button"
              class="prompt-opt"
              role="radio"
              class:on={assistPlayer === pid}
              aria-checked={assistPlayer === pid}
              onclick={() => (assistTo = pid)}
            >
              <span class="prompt-radio" aria-hidden="true"></span>
              <span class="name">{assistPlayerLabel(seats.find((s) => s.id === pid))}</span>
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
  .casts-face {
    display: block;
    font-size: 0.85em;
    opacity: 0.75;
  }
  .add-on-hint {
    margin-top: 12px;
  }
  .flash-hint {
    margin-top: 8px;
    color: var(--fg);
  }
  .gift-picker {
    margin: 6px 0 0 24px;
  }
  .gift-hint {
    margin: 0 0 4px;
  }
  .mana-hint {
    margin: 4px 0 0 24px;
  }
  .stepper {
    display: flex;
    align-items: center;
    gap: 8px;
    width: 100%;
  }
  .step {
    min-width: 28px;
  }
  .times {
    font-family: var(--font-mono);
    min-width: 2.5em;
    text-align: center;
  }
</style>
