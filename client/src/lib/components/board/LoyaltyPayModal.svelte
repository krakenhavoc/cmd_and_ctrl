<script lang="ts">
  // LoyaltyPayModal — S82 GAP12 (#6479): choose how much loyalty to spend
  // from each planeswalker you control as though it were mana of any
  // color (Ashiok, Genderfear). Each point pays one mana of any colour,
  // never {C}; the counters come off as the spell is cast, and a
  // planeswalker left with none is put into its owner's graveyard.
  //
  // Opens after the delve picker, because loyalty pays whatever the taps
  // and delve leave. The cap is not worked out here: the modal asks the
  // server's auto-tap preview for `loyalty_budget`, priced for the
  // announcement as it stands.
  //
  // Optional like DelveCostModal: spending no loyalty is always a legal
  // cast, and Confirm is always enabled. ADR 0111: a sheet in the action
  // dock; the confirm and Cancel are the dock's action bar.

  import { fetchAutoTapPreview, type AutoTapPreview } from "../../api";
  import type { AutoTapCastParams } from "../../castPreview";
  import {
    loyaltyChoices,
    loyaltyLimit,
    loyaltyTotal,
    loyaltyWalkers,
    stepLoyalty,
  } from "../../loyaltyPay";
  import type { CardView } from "../../protocol";
  import type { LoyaltyPaymentChoice } from "../../targeting";
  import { cancelAction, confirmAction } from "../../dock";
  import DockSheet from "./DockSheet.svelte";

  interface Props {
    gameID: string;
    // The spell being cast; null closes the modal.
    card: CardView | null;
    // The battlefield cards behind the walker IDs, for their names.
    permanents: CardView[];
    // The announcement so far, so the preview prices the right cast.
    xValue?: number;
    phyrexianLife?: number;
    castParams?: AutoTapCastParams;
    // #9500: planeswalkers that have gone since the list was sent.
    gone?: ReadonlySet<string>;
    onConfirm: (payments: LoyaltyPaymentChoice[]) => void;
    onCancel: () => void;
  }

  const {
    gameID,
    card,
    permanents,
    xValue = 0,
    phyrexianLife = 0,
    castParams = {},
    gone = new Set(),
    onConfirm,
    onCancel,
  }: Props = $props();

  let amounts = $state<Record<string, number>>({});
  let preview = $state<AutoTapPreview | null>(null);

  // Reset when a different cast opens the prompt.
  let lastCardID: string | null = null;
  $effect(() => {
    const id = card?.instance_id ?? null;
    if (id !== lastCardID) {
      lastCardID = id;
      amounts = {};
      preview = null;
    }
  });

  // The budget, from the server. The latest request wins.
  let fetchSeq = 0;
  $effect(() => {
    const reqID = ++fetchSeq;
    const id = card?.instance_id;
    if (!id) return;
    fetchAutoTapPreview(gameID, id, { xValue, phyrexianLife, cast: castParams })
      .then((p) => {
        if (reqID === fetchSeq) preview = p;
      })
      .catch(() => {
        if (reqID === fetchSeq) preview = null;
      });
  });

  const walkers = $derived(loyaltyWalkers(card).filter((w) => !gone.has(w.id)));
  const limit = $derived(loyaltyLimit(preview, card));
  const total = $derived(
    loyaltyTotal(Object.fromEntries(walkers.map((w) => [w.id, amounts[w.id] ?? 0]))),
  );
  const names = $derived(new Map(permanents.map((c) => [c.instance_id, c.name])));

  function nameOf(id: string): string {
    return names.get(id) ?? "Planeswalker";
  }

  function confirm(): void {
    onConfirm(loyaltyChoices(walkers, amounts));
  }
</script>

{#if card}
  <DockSheet
    label={card.name}
    src="loyalty as mana"
    width={560}
    sheetKey={`loyalty:${card.instance_id}`}
    count={`${total} / ${limit} loyalty`}
    primary={confirmAction(total === 0 ? "Spend no loyalty" : "Spend loyalty", confirm)}
    secondary={[cancelAction(onCancel)]}
  >
    <p class="prompt-hint">Spend loyalty</p>
    <p class="prompt-hint sub">
      Each loyalty you remove pays for one mana of any color. Mana pays the rest.
    </p>
    {#if limit === 0}
      <p class="prompt-hint error">Nothing left that loyalty can pay — spend none and continue.</p>
    {:else}
      <ul class="prompt-options">
        {#each walkers as w (w.id)}
          <li>
            <div class="prompt-opt stepper" class:on={(amounts[w.id] ?? 0) > 0}>
              <span class="name">{nameOf(w.id)}</span>
              <span class="note">{w.loyalty} loyalty</span>
              <button
                type="button"
                class="step"
                aria-label={`Spend one less loyalty from ${nameOf(w.id)}`}
                disabled={(amounts[w.id] ?? 0) === 0}
                onclick={() => (amounts = stepLoyalty(amounts, w, -1, limit))}>-</button
              >
              <span class="times" aria-live="polite">{amounts[w.id] ?? 0}</span>
              <button
                type="button"
                class="step"
                aria-label={`Spend one more loyalty from ${nameOf(w.id)}`}
                disabled={total >= limit || (amounts[w.id] ?? 0) >= w.loyalty}
                onclick={() => (amounts = stepLoyalty(amounts, w, 1, limit))}>+</button
              >
            </div>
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
  .note {
    font-size: 12px;
    color: var(--fg-muted);
  }
  .sub {
    font-size: 12px;
    color: var(--fg-muted);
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
