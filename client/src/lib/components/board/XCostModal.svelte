<script lang="ts">
  // XCostModal — S20 sub-PR 3: announce X for a spell with {X} in its
  // cost (Blaze, Exsanguinate, Stroke of Genius). Opens before the
  // targeting step / cast; the chosen X rides the cast_spell payload
  // as x_value and the S15 cost gate charges {X}·generic for it.
  //
  // Live validation: every change to X re-asks the server's read-only
  // auto-tap preview (pool + untapped sources) whether the full cost
  // is payable at that X, so the player sees "affordable / missing
  // {R}{C}" as they type rather than after a rejected cast. The
  // preview is advisory — the gameplay.strictMana setting decides
  // whether an unaffordable X is blocked or merely warned about at
  // cast time — so Confirm is allowed on a red preview too.
  //
  // It also serves a CR 602 activated ability whose cost carries {X}
  // (Helm of Obedience, Treasure Vault, Soothsaying). Same question,
  // same moment in the announcement, same answer shape — so it is
  // the same picker, told which ability to price via `abilityIndex`
  // and which floor to respect via `minX`. A second modal would be a
  // second place for the two to drift apart.
  //
  // ADR 0111 PR 6: a sheet in the action dock. The confirm and Cancel
  // are the dock's action bar (Enter / Escape through its one key
  // handler); Enter in the X field confirms too.

  import { fetchAutoTapPreview, type AutoTapPreview } from "../../api";
  import type { AutoTapCastParams } from "../../castPreview";
  import { xPickerCostNotes } from "../../costNotes";
  import type { CardView } from "../../protocol";
  import { cancelAction, confirmAction } from "../../dock";
  import DockSheet from "./DockSheet.svelte";
  import { L } from "../../labels";

  interface Props {
    gameID: string;
    card: CardView | null;
    // Highest X worth suggesting — the caller passes the size of the
    // viewer's mana pool + untapped sources as a hint. Not a limit.
    suggestedMax?: number;
    // Set when the X belongs to an activated ability rather than a
    // cast: `abilityIndex` prices that ability's own cost in the
    // preview, `costLabel` is what the heading shows, and `minX` is
    // the printed floor ("X can't be 0" passes 1). The server
    // rejects an announcement below the floor, so the input does too.
    abilityIndex?: number;
    costLabel?: string;
    minX?: number;
    // ADR 0129 §8: the largest X the activator can pay for, set for a
    // "Pay X {E}" ability (Sphinx of the Revelation) to the seat's
    // energy. The server refuses more (CR 118.3), so the input does
    // too. Undefined is no ceiling.
    maxX?: number;
    // #1944: what maxX counts. "loyalty" for a −X loyalty cost (Chandra,
    // Awakened Inferno), whose ceiling is the planeswalker's loyalty
    // (CR 606.6); "energy" otherwise. #5249: "mana" for a special
    // action's {X} (Aurelia's Vindicator's turn face up {X}{3}{W}), whose
    // ceiling is the server's own `x_max`: every X up to it is payable, so
    // there is no preview to ask for (the preview prices a cast or an
    // ability, never a special action). #8887: "life" for "pay X life"
    // (Toxic Deluge, Krumar Initiate), whose ceiling the server counts.
    maxXUnit?: "energy" | "loyalty" | "mana" | "life";
    // The viewer's life total, shown beside an X paid in life.
    life?: number;
    // #2581: a spell's printed "X can't be greater than <count>" —
    // the card's `x_max`, read for the viewer. The server refuses more
    // (CR 601.2b), so the input does too. The live preview reports the
    // same count as `x_max` and, once it has answered, its number wins:
    // it is the fresher read. Undefined is no ceiling.
    xCeiling?: number;
    // #696: the rest of the announcement the preview prices against —
    // source zone, alternative cost, optional costs, face. All of them
    // are chosen before X, so the affordable / missing readout can be
    // about the cast the player is actually making: an overloaded
    // Cyclonic Rift, a flashed-back Deep Analysis. Ignored on the
    // ability branch, which prices the ability's own cost.
    castParams?: AutoTapCastParams;
    // #5458 (S82, CR 107.3c): an X the text defines as one opponent's
    // count (Bargaining Table, Spoils of War). The server sends the legal
    // values (`x_values`); the picker offers those and nothing else, and
    // an empty list (no opponent left) offers nothing to confirm.
    xValues?: number[];
    confirmVerb?: string;
    onConfirm: (x: number) => void;
    onCancel: () => void;
  }

  const {
    gameID,
    card,
    suggestedMax = 0,
    abilityIndex = undefined,
    costLabel = undefined,
    minX = 0,
    maxX = undefined,
    maxXUnit = "energy",
    life = 0,
    xCeiling = undefined,
    xValues = undefined,
    castParams = {},
    confirmVerb = "Cast",
    onConfirm,
    onCancel,
  }: Props = $props();

  const floor = $derived(Math.max(0, minX));
  // #746: a spell whose price depends on its targets (Fireball) is
  // priced here at one target, because targets come after X. Quote
  // the printed clause rather than show a surcharge nobody knows yet.
  const costNotes = $derived(xPickerCostNotes(card, abilityIndex));

  let x = $state(0);
  let preview = $state<AutoTapPreview | null>(null);
  let loading = $state(false);
  // #7578: the largest X the auto-tapper can pay for, asked of the
  // server once per prompt (`x_best`). Until the player edits X the
  // field opens at it: `suggestedMax` is only the caller's rough count
  // of untapped sources, which knows nothing of the cost's pips, its
  // {X} slots or a source that makes two mana.
  let bestX = $state<number | undefined>(undefined);
  let bestAskedFor: string | null = null;
  let touched = false;

  // The printed ceiling, from the preview once it has answered and from
  // the card's stamp until then.
  const printedCeiling = $derived(preview?.x_max ?? xCeiling);
  // The one ceiling the field holds X under: the smaller of the energy
  // ceiling and the printed one. Undefined is no ceiling.
  const ceiling = $derived(
    maxX === undefined
      ? printedCeiling
      : printedCeiling === undefined
        ? maxX
        : Math.min(maxX, printedCeiling),
  );

  // Reset when a different card — or a different ability on the same
  // card — opens the prompt.
  let lastKey: string | null = null;
  $effect(() => {
    const key = card ? `${card.instance_id}:${abilityIndex ?? "cast"}` : null;
    if (key !== lastKey) {
      lastKey = key;
      // #8887: an X paid in life opens at the least the player may pay. The
      // mana says nothing about how much life they want to spend, and Enter
      // is one key away.
      x = xValues
        ? snapToValues(suggestedMax)
        : maxXUnit === "life"
          ? floor
          : capX(Math.max(floor, suggestedMax));
      preview = null;
      bestX = undefined;
      bestAskedFor = null;
      touched = false;
    }
  });

  // Re-fetch the preview on every X change; the latest request wins.
  let fetchSeq = 0;
  $effect(() => {
    const reqID = ++fetchSeq;
    const id = card?.instance_id;
    const value = x;
    const ability = abilityIndex;
    const cast = castParams;
    if (!id || maxXUnit === "mana") return;
    loading = true;
    // #7578: the first request for this prompt also asks for x_best.
    const key = lastKey;
    const askBest = !xValues && bestAskedFor !== key;
    if (askBest) bestAskedFor = key;
    fetchAutoTapPreview(gameID, id, { xValue: value, abilityIndex: ability, cast, xBest: askBest })
      .then((p) => {
        // Read even when a later request has superseded this one: it is
        // the only one that asked.
        if (askBest && key === lastKey) openAtBest(p.x_best);
        if (reqID === fetchSeq) preview = p;
      })
      .catch(() => {
        if (reqID === fetchSeq) preview = null;
      })
      .finally(() => {
        if (reqID === fetchSeq) loading = false;
      });
  });

  // A ceiling that falls under the X already in the field (the preview
  // read a smaller count than the card's stamp) pulls X down to it.
  $effect(() => {
    if (ceiling !== undefined && x > ceiling) x = capX(x);
  });

  // capX holds X under the ceiling, when there is one.
  // snapToValues is the largest listed value at or under n, else the
  // smallest listed value (#5458).
  function snapToValues(n: number): number {
    const vals = xValues ?? [];
    let best: number | undefined;
    for (const v of vals) if (v <= n && (best === undefined || v > best)) best = v;
    return best ?? vals[0] ?? 0;
  }

  function capX(n: number): number {
    return ceiling !== undefined && n > ceiling ? Math.max(floor, ceiling) : n;
  }

  // openAtBest moves the field to the server's largest payable X, unless
  // the player has already typed one. No answer leaves the field alone, and
  // so does an X paid in life (#8887): the mana it could pay is no advice.
  function openAtBest(best: number | undefined): void {
    bestX = best;
    if (best === undefined || touched || maxXUnit === "life") return;
    x = capX(Math.max(floor, best));
  }

  function clampX(raw: string): void {
    touched = true;
    const n = Math.floor(Number(raw));
    x = capX(Number.isFinite(n) && n >= floor ? n : floor);
  }

  function confirm(): void {
    if (!card) return;
    if (xValues && !xValues.includes(x)) return;
    onConfirm(x);
  }

  // ADR 0111 PR 6: a sheet in the action dock. Enter confirms and
  // Escape cancels through the dock's one key handler. The X field has
  // focus when the sheet opens and the handler stands down in a text
  // field, so the field answers both keys itself, as the modal's
  // document listener did.
  function onFieldKey(e: KeyboardEvent): void {
    if (e.shiftKey || e.ctrlKey || e.altKey || e.metaKey) return;
    if (e.key === "Enter") {
      e.preventDefault();
      confirm();
    } else if (e.key === "Escape") {
      e.preventDefault();
      onCancel();
    }
  }
</script>

{#if card}
  <DockSheet
    label={`Choose X for ${card.name}`}
    src={costLabel ?? card.mana_cost ?? "{X}"}
    width={440}
    sheetKey={`x:${card.instance_id}:${abilityIndex ?? "cast"}`}
    primary={confirmAction(`${confirmVerb} with X = ${x}`, confirm, {
      disabled: xValues !== undefined && !xValues.includes(x),
    })}
    secondary={[cancelAction(onCancel)]}
  >
    {#if xValues}
      <!-- #5458: X is one opponent's count (CR 107.3c); the server
           refuses any other. -->
      <p class="prompt-hint">
        {xValues.length > 0
          ? "X is one opponent's count. Pick the count for the opponent you choose."
          : "No opponent is left to count."}
      </p>
    {:else if floor > 0}
      <!-- "X can't be 0" is a printed floor, not advice: the
           server refuses an announcement under it outright. -->
      <p class="prompt-hint">
        Pick a value for X — X can't be less than {floor}. The check below reads your untapped
        sources and says whether auto-tap can pay for it.
      </p>
    {:else if maxXUnit === "loyalty"}
      <!-- #1944: a −X loyalty cost spends no mana, so there is no
           auto-tap check to describe. -->
      <p class="prompt-hint">Pick a value for X.</p>
    {:else if maxXUnit === "mana"}
      <!-- #5249: the server priced every X up to maxX already. -->
      <p class="prompt-hint">{L.xPickerManaCeiling(maxX ?? 0)}</p>
    {:else if maxXUnit === "life"}
      <!-- S23: Toxic Deluge's X is paid in LIFE, not mana, so the
           auto-tap line below is about the flat printed cost and
           says nothing about whether the X itself is affordable.
           Name the real price instead of letting a green
           "affordable" imply it covers both. #8887: and the life there
           is to pay it from. -->
      <p class="prompt-hint">{L.xPickerLife(x, life, maxX ?? 0)}</p>
    {:else if card.additional_cost?.demands_x}
      <!-- The other costs that count X (discard, exile, blight X): paid
           in neither mana nor life. -->
      <p class="prompt-hint">{card.additional_cost.label ?? "Choose X"} as an additional cost.</p>
    {:else}
      <p class="prompt-hint">
        Pick a value for X. The check below reads your untapped sources and says whether auto-tap
        can pay for it.
      </p>
    {/if}
    {#if bestX !== undefined && maxXUnit === "life"}
      <!-- #8887: {X} in the mana cost beside "pay X life" (Bond of Agony):
           X is bounded by both. -->
      <p class="prompt-hint">{L.xPickerManaCeiling(Math.min(bestX, maxX ?? 0))}</p>
    {:else if bestX !== undefined && maxXUnit !== "mana" && !card.additional_cost?.demands_x}
      <!-- #7578: the server's largest payable X, where the field opened. -->
      <p class="prompt-hint">{L.xPickerManaCeiling(bestX)}</p>
    {/if}
    {#if maxX !== undefined && maxXUnit === "loyalty"}
      <!-- #1944: a −X loyalty cost — X loyalty counters, at most what
           the planeswalker has (CR 606.6). All of them is legal, and it
           dies to the state-based action. -->
      <p class="prompt-hint">
        You'll remove {x} loyalty (it has {maxX}){x === maxX && maxX > 0
          ? " — that's all of it, and the planeswalker will die"
          : ""}.
      </p>
    {:else if maxX !== undefined && maxXUnit === "energy"}
      <!-- ADR 0129 §8: "Pay X {E}" — X energy, at most what the seat has. -->
      <p class="prompt-hint">You'll pay {x} energy (you can pay up to {maxX}).</p>
    {/if}
    {#if printedCeiling !== undefined}
      <!-- #2581: a printed ceiling, counted now. The server refuses
           more, so this is a rule rather than advice. -->
      <p class="prompt-hint">This spell's X can't be greater than {printedCeiling} right now.</p>
    {/if}
    {#if xValues}
      <div class="x-row" role="radiogroup" aria-label="X value">
        <span class="x-label">X =</span>
        {#each xValues as v (v)}
          <button
            type="button"
            class="x-choice"
            role="radio"
            aria-checked={x === v}
            onclick={() => (x = v)}>{v}</button
          >
        {/each}
      </div>
    {:else}
      <label class="x-row">
        <span class="x-label">X =</span>
        <input
          type="number"
          min={floor}
          max={ceiling}
          step="1"
          value={x}
          oninput={(e) => clampX((e.currentTarget as HTMLInputElement).value)}
          onkeydown={onFieldKey}
          aria-label="X value"
          data-sheet-focus
        />
        <span class="status" class:ok={preview?.ok === true} class:bad={preview?.ok === false}>
          {#if loading && !preview}
            checking…
          {:else if preview?.ok}
            affordable — auto-tap would use {preview.plan?.length ?? 0} source{(preview.plan
              ?.length ?? 0) === 1
              ? ""
              : "s"}
          {:else if preview}
            not affordable
            {#if preview.missing && preview.missing.length > 0}
              — missing {preview.missing.join(" ")}
            {/if}
          {:else}
            &nbsp;
          {/if}
        </span>
      </label>
    {/if}
    {#if costNotes.length > 0}
      <p class="prompt-hint cost-note">
        Checked at one target.
        {#each costNotes as note (note)}
          <span class="cost-clause">{note}</span>
        {/each}
      </p>
    {/if}
  </DockSheet>
{/if}

<style>
  .x-row {
    display: flex;
    align-items: center;
    gap: 10px;
    font-size: 14px;
  }
  .x-label {
    font-family: var(--font-mono);
    font-weight: 700;
    color: var(--fg);
  }
  .x-row input {
    width: 5rem;
    font-family: var(--font-mono);
    font-size: 15px;
    padding: 6px 10px;
    text-align: center;
  }
  .x-choice {
    min-width: 2.5rem;
    font-family: var(--font-mono);
    font-size: 15px;
    padding: 6px 10px;
  }
  .x-choice[aria-checked="true"] {
    outline: 2px solid var(--accent);
  }
  .status {
    flex: 1;
    min-width: 0;
    font-size: 12px;
    color: var(--fg-muted);
    line-height: 1.35;
  }
  .status.ok {
    color: var(--mint);
  }
  .status.bad {
    color: var(--danger);
  }
  .cost-note {
    margin-top: 8px;
    font-size: 12px;
  }
  .cost-clause {
    display: block;
    font-style: italic;
  }
</style>
