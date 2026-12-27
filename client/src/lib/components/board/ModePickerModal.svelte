<script lang="ts">
  // ModePickerModal — S20 sub-PR 4: choose the mode(s) of a modal
  // spell ("Choose one —", "Choose two —") before targeting / cast.
  // Radio buttons for choose-one, checkboxes for choose-N. An option
  // that targets and has no legal target right now is disabled with
  // a "no legal target" note; the Confirm button enables once the
  // count is within min..max.
  //
  // Confirm hands the chosen indexes back to Board, which walks every
  // chosen bullet's target clauses and then fires cast_spell.
  //
  // #764 changed three things here, and each was a rule the picker
  // was getting wrong:
  //
  //   - It refused a SECOND targeted option. Kolaghan's Command
  //     ("choose two", every bullet targets) could not be cast at
  //     all, because the server could not carry two target groups.
  //   - It SORTED the chosen indexes ascending, which threw away the
  //     order the modes resolve in (CR 608.2c).
  //   - It had no notion of choosing the same bullet twice
  //     (CR 700.2d, Mystic Confluence), which is a count per option
  //     rather than a toggle.
  //
  // ADR 0111 PR 6: a sheet in the action dock; the confirm and Cancel
  // are the dock's action bar (Enter / Escape through its one key
  // handler).
  //
  // #4786, CR 700.2i: a pawprint spell ("Choose up to five {P} worth of
  // modes") is bounded by the {P} its chosen modes spend, not by how
  // many there are. Each bullet shows its {P}, the count reads in {P},
  // and a bullet that would overspend the budget can't be added.
  //
  // S9-12: "Choose any number of modes that total exactly 4" (Pick Your
  // Poison, `exact_total`) is the same sum with a floor: each bullet
  // shows its printed weight in brackets, and Confirm waits until the
  // weights reach the total.

  import type { CardView, ModeOptionView } from "../../protocol";
  import { modeOptionCastable } from "../../targeting";
  import { cancelAction, confirmAction } from "../../dock";
  import DockSheet from "./DockSheet.svelte";

  interface Props {
    card: CardView | null;
    onConfirm: (modes: number[]) => void;
    onCancel: () => void;
  }

  const { card, onConfirm, onCancel }: Props = $props();

  const spec = $derived(card?.modes ?? null);
  const single = $derived((spec?.max ?? 1) === 1 && !(spec?.repeatable ?? false));
  const repeatable = $derived(spec?.repeatable ?? false);

  // chosen is the multiset of option indexes IN THE ORDER CHOSEN —
  // which is the order they resolve in (CR 608.2c) and the order
  // their targets are asked for.
  let chosen = $state<number[]>([]);

  // Reset when a different card opens the prompt.
  let lastCardID: string | null = null;
  $effect(() => {
    const id = card?.instance_id ?? null;
    if (id !== lastCardID) {
      lastCardID = id;
      chosen = allModesForced(card?.modes ?? null);
    }
  });

  // allModesForced is the opening selection when the cost the caster
  // just ticked leaves no choice: an entwined spell (CR 702.42a, #3866)
  // must take every bullet, so the picker opens with them all chosen, in
  // printed order (the order CR 702.42b resolves them in). Only for a
  // count the optional cost raised (`if_optional_paid`, which
  // modesUnderChoices has switched to): a printed "choose two" of two
  // still opens empty. Empty when any bullet cannot be taken: the cast
  // is not possible then, and the disabled bullet says why.
  function allModesForced(s: CardView["modes"] | null): number[] {
    if (!s || s.repeatable || s.options.length === 0) return [];
    const raised = s.if_optional_paid;
    if (!raised || s.min !== raised.min || s.min !== s.options.length) return [];
    if (!s.options.every((o) => modeOptionCastable(o))) return [];
    return s.options.map((_, i) => i);
  }

  const count = $derived(chosen.length);
  // The pawprint budget (CR 700.2i) and what the selection spends of
  // it; 0 for a modal card without pawprints.
  const budget = $derived(spec?.pawprints ?? 0);
  const exact = $derived(spec?.exact_total ?? false);
  const spent = $derived(chosen.reduce((n, i) => n + (spec?.options[i]?.pawprints ?? 0), 0));
  const canConfirm = $derived(
    spec !== null &&
      count >= spec.min &&
      count <= (spec.max > 0 || spec.count_is_x ? spec.max : count) &&
      (budget === 0 || (exact ? spent === budget : spent <= budget)),
  );

  // fitsAnother is whether one more occurrence of option i stays
  // within the pawprint budget. Always true without one.
  function fitsAnother(i: number): boolean {
    return budget === 0 || spent + (spec?.options[i]?.pawprints ?? 0) <= budget;
  }

  // Spree (CR 702.172a, ADR 0065's 2026-09-23 amendment): the chosen
  // modes' own costs, in announce order, for the "what am I paying"
  // summary beside Confirm. Plain concatenation — the server prices
  // the actual sum (#544); this is a preview, not a computation.
  const extraCosts = $derived(
    chosen.map((i) => spec?.options[i]?.cost).filter((c): c is string => !!c),
  );

  // Escalate (CR 702.120a, #2126): the cost owed for each mode beyond
  // the first, for the summary beside Confirm. The server prices it.
  const escalateNote = $derived(
    spec?.escalate && count > 1 ? `${spec.escalate.label} ×${count - 1}` : "",
  );

  function targetedCount(indexes: number[]): number {
    if (!spec) return 0;
    return indexes.filter((i) => spec.options[i]?.legal_targets !== undefined).length;
  }

  // countOf is how many times an option has been chosen — 0 or 1 for
  // an ordinary modal card, more only under CR 700.2d.
  function countOf(i: number): number {
    return chosen.filter((x) => x === i).length;
  }

  function toggle(i: number, option: ModeOptionView): void {
    if (!spec || !modeOptionCastable(option)) return;
    if (single) {
      chosen = [i];
      return;
    }
    if (!repeatable && chosen.includes(i)) {
      chosen = chosen.filter((x) => x !== i);
      return;
    }
    // #6125: "Choose X" caps at the X announced, zero included.
    if ((spec.max > 0 || spec.count_is_x) && chosen.length >= spec.max) return;
    if (!fitsAnother(i)) return;
    // Appended, never sorted: the order the player clicks in is the
    // order CR 608.2c resolves in and the order the targets are
    // asked for (#764).
    chosen = [...chosen, i];
  }

  // remove takes one occurrence of a repeated bullet back off.
  function remove(i: number): void {
    const at = chosen.lastIndexOf(i);
    if (at < 0) return;
    chosen = [...chosen.slice(0, at), ...chosen.slice(at + 1)];
  }

  function confirm(): void {
    if (!card || !canConfirm) return;
    onConfirm(chosen);
  }
</script>

{#if card && spec}
  <DockSheet
    label={card.name}
    src={exact
      ? `total exactly ${budget}`
      : budget > 0
        ? `choose up to ${budget} {P}`
        : single
          ? "choose one"
          : spec.min === spec.max
            ? `choose ${spec.max}`
            : `choose up to ${spec.max}`}
    width={560}
    sheetKey={`modes:${card.instance_id}`}
    count={exact
      ? `${spent} / ${budget}`
      : budget > 0
        ? `${spent} / ${budget} {P}`
        : single
          ? undefined
          : `${count} / ${spec.max} modes`}
    primary={confirmAction(targetedCount(chosen) > 0 ? "Choose targets" : "Cast", confirm, {
      disabled: !canConfirm,
    })}
    secondary={[cancelAction(onCancel)]}
  >
    <p class="prompt-hint">
      {spec.prompt}{#if (repeatable || targetedCount(chosen) > 0) && !/[.:!?]$/.test(spec.prompt ?? "")}.{/if}
      {#if repeatable}
        You may choose the same mode more than once.
      {/if}
      {#if targetedCount(chosen) > 0}
        Each chosen mode with a target is picked next, in this order.
      {/if}
    </p>
    <ul class="prompt-options" role={single ? "radiogroup" : "group"}>
      {#each spec.options as option, i (i)}
        {@const castable = modeOptionCastable(option)}
        {@const times = countOf(i)}
        {@const selected = times > 0}
        {@const overBudget = !fitsAnother(i) && !(selected && !repeatable)}
        <li>
          <button
            type="button"
            class="prompt-opt"
            class:on={selected}
            class:off={!castable || overBudget}
            role={single ? "radio" : "checkbox"}
            aria-checked={selected}
            aria-disabled={!castable || overBudget}
            onclick={() => toggle(i, option)}
          >
            <span class="prompt-radio" aria-hidden="true"></span>
            {#if option.pawprints && exact}
              <span class="cost paws" title={`counts ${option.pawprints} toward the total`}
                >[{option.pawprints}]</span
              >
            {:else if option.pawprints}
              <span
                class="cost paws"
                title={`${option.pawprints} pawprint${option.pawprints === 1 ? "" : "s"}`}
                >{"{P}".repeat(option.pawprints)}</span
              >
            {/if}
            <span class="label">{option.label}</span>
            {#if option.cost}
              <span class="cost" title={`additional cost ${option.cost}`}>+{option.cost}</span>
            {/if}
            {#if repeatable && times > 0}
              <span class="times">&times;{times}</span>
            {/if}
            {#if option.used}
              <span class="note"
                >{spec.not_chosen === "this_turn"
                  ? "already chosen this turn"
                  : "already chosen"}</span
              >
            {:else if !castable}
              <span class="note">no legal target</span>
            {/if}
          </button>
          {#if repeatable && times > 0}
            <button
              type="button"
              class="ghost minus"
              aria-label={`Take back one ${option.label}`}
              onclick={() => remove(i)}>&minus;</button
            >
          {/if}
        </li>
      {/each}
    </ul>
    {#if escalateNote}
      <p class="mode-summary">
        <span class="cost extra-cost" title="escalate: paid for each mode beyond the first"
          >{escalateNote}</span
        >
      </p>
    {/if}
    {#if extraCosts.length > 0}
      <!-- Spree (CR 702.172a): the chosen bullets' own costs, in the
           order chosen. -->
      <p class="mode-summary">
        <span class="cost extra-cost" title="additional cost of the chosen modes"
          >+{extraCosts.join(" ")}</span
        >
      </p>
    {/if}
  </DockSheet>
{/if}

<style>
  .off {
    opacity: 0.45;
    cursor: not-allowed;
  }
  .label {
    flex: 1 1 auto;
  }
  .times {
    font-variant-numeric: tabular-nums;
    opacity: 0.8;
  }
  .minus {
    padding: 0 0.5rem;
  }
  .cost {
    font-family: var(--font-mono);
    font-size: 12px;
    color: var(--fg-muted);
    white-space: nowrap;
  }
  .mode-summary {
    margin: 0;
  }
</style>
