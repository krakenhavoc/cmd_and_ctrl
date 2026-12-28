<script lang="ts">
  // TapCostModal — S22: pick the untapped permanents you tap to help
  // pay for a spell. Convoke ("your creatures can help cast this
  // spell") and waterbend ("you can tap your artifacts and creatures
  // to help") are the same prompt under two names, so they share one
  // picker; the label and the colour hint come off the wire.
  //
  // Opens after the X prompt and before targeting. After X because a
  // waterbend {X} cost has no size until X is announced — there is
  // nothing to cap the picker at before then. Before targeting
  // because paying is the decision that makes the spell castable at
  // all, and a player who finds they can't afford it should back out
  // before picking victims.
  //
  // A cost is not a target: it can't be responded to and hexproof
  // doesn't apply, so this is a plain list of your own permanents
  // rather than the board-click targeting flow — the same shape as
  // DiscardCostModal and SacrificeCostModal.
  //
  // Unlike those two this prompt is OPTIONAL in both directions: you
  // may tap none (and pay the whole cost with mana), and Confirm is
  // always enabled. There is no count to satisfy.
  //
  // ADR 0111 PR 6: a sheet in the action dock; the confirm and Cancel
  // are the dock's action bar (Enter / Escape through its one key
  // handler).

  import { fetchAutoTapPreview, type CastTapShape } from "../../api";
  import type { AutoTapCastParams } from "../../castPreview";
  import type { CardView, TapCostView } from "../../protocol";
  import { tapsAllPay } from "../../tapShape";
  import { cancelAction, confirmAction } from "../../dock";
  import { zoomKey } from "../../touchInspect";
  import DockSheet from "./DockSheet.svelte";
  import PickDropNote from "./PickDropNote.svelte";

  interface Props {
    // The spell being cast; null closes the modal.
    card: CardView | null;
    // The clause, off the card's tap_cost.
    cost: TapCostView | null;
    // The caster's untapped permanents that may pay it.
    options: CardView[];
    // How many may be tapped. 0 means the cost can't take any — a
    // waterbend {0} — and the picker says so rather than offering
    // buttons that do nothing.
    limit: number;
    // Set for a cast: the announcement so far, so the server's preview can
    // say what its convoke or improvise taps may pay (#9407). Until it
    // answers, and for a waterbend, `limit` is the cap.
    gameID?: string;
    xValue?: number;
    castParams?: AutoTapCastParams;
    onConfirm: (instanceIDs: string[]) => void;
    onCancel: () => void;
  }

  const {
    card,
    cost,
    options,
    limit: snapshotLimit,
    gameID = undefined,
    xValue = undefined,
    castParams = undefined,
    onConfirm,
    onCancel,
  }: Props = $props();

  let chosen = $state<string[]>([]);
  let shape = $state<CastTapShape | null>(null);

  // Reset when a different cast opens the prompt.
  let lastCardID: string | null = null;
  $effect(() => {
    const id = card?.instance_id ?? null;
    if (id !== lastCardID) {
      lastCardID = id;
      chosen = [];
      shape = null;
    }
  });

  // The latest request wins.
  let fetchSeq = 0;
  $effect(() => {
    const reqID = ++fetchSeq;
    const id = card?.instance_id;
    if (!id || !gameID) return;
    fetchAutoTapPreview(gameID, id, { xValue, cast: castParams })
      .then((p) => {
        if (reqID === fetchSeq) shape = p.taps ?? null;
      })
      .catch(() => {
        if (reqID === fetchSeq) shape = null;
      });
  });

  const limit = $derived(shape?.max ?? snapshotLimit);

  const label = $derived(cost?.label ?? "Tap permanents to help pay");
  const hint = $derived(
    cost?.untaps
      ? "Each tapped creature you untap pays for {1} or one mana of that creature's colour."
      : cost?.color_clause
        ? "Each creature you tap pays for {1} or one mana of that creature's colour."
        : "Each permanent you tap pays for {1}.",
  );
  const full = $derived(chosen.length >= limit);

  // blocked is true for a permanent that would pay for nothing beside the
  // ones already chosen: the cap is reached, or no symbol left is its colour.
  function blocked(id: string): boolean {
    if (chosen.includes(id)) return false;
    if (full || !shape) return full;
    const picks = [...chosen, id];
    return !tapsAllPay(
      shape,
      options.filter((c) => picks.includes(c.instance_id)),
    );
  }

  function toggle(id: string): void {
    if (chosen.includes(id)) {
      chosen = chosen.filter((c) => c !== id);
      return;
    }
    if (blocked(id)) return;
    chosen = [...chosen, id];
  }

  function confirm(): void {
    onConfirm(chosen);
  }
</script>

{#if card && cost}
  <DockSheet
    label={card.name}
    src={`${cost.key} · CR 601.2h`}
    width={560}
    sheetKey={`tapcost:${card.instance_id}:${cost.key}`}
    count={`${chosen.length} / ${limit} tapped`}
    primary={confirmAction(chosen.length === 0 ? "Tap nothing" : "Tap", confirm)}
    secondary={[cancelAction(onCancel)]}
  >
    <p class="prompt-hint">{label}</p>
    <p class="prompt-hint sub">{hint}</p>
    <PickDropNote bind:chosen {options} />
    {#if limit === 0}
      <p class="prompt-hint error">This cost has nothing to pay — tap nothing and continue.</p>
    {:else if options.length === 0}
      <p class="prompt-hint error">
        You control no untapped permanents that can help. Pay the cost with mana instead.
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
              disabled={blocked(c.instance_id)}
              aria-pressed={chosen.includes(c.instance_id)}
              onclick={() => toggle(c.instance_id)}
            >
              <span class="prompt-radio" aria-hidden="true"></span>
              <span class="name">{c.name}</span>
              {#if c.power !== undefined && c.toughness !== undefined}
                <span class="note pt">{c.power}/{c.toughness}</span>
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
  .pt {
    font-family: var(--font-mono);
    font-size: 12px;
    color: var(--fg-muted);
  }
  .sub {
    font-size: 12px;
    color: var(--fg-muted);
  }
</style>
