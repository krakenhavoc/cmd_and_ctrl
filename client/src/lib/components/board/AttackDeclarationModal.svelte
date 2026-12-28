<script lang="ts">
  // AttackDeclarationModal — #1162, ADR 0080 §7's deferred client
  // half.
  //
  // Opens when "attack with all" is refused for want of the CR 508.1h
  // attack tax (Propaganda, Ghostly Prison, Sphere of Safety), or when
  // the player chooses "pick attackers…" beside a taxed target
  // proactively. Either way, the problem is the same: the seat can pay
  // for SOME of a wide swing but not all of it, and the bulk verb is
  // all-or-nothing (ADR 0080 §3) — nothing about which attacks to drop
  // is the engine's to decide. This is the subset picker over the
  // eligible set that lets the player make that choice once, instead
  // of working out a smaller number by hand and declaring one attacker
  // at a time.
  //
  // The SECOND half is the lock-a-land toggle: declare_attacker and
  // declare_attackers both accept `locked_sources` (ADR 0080 §4) but
  // nothing sent it before this. The candidate rows are the viewer's
  // own currently-untapped mana-producing permanents — the same
  // "usable right now" read seatSummary.ts's opponent-panel mana count
  // already computes — locking one reserves it for a later cast.
  //
  // What this is NOT: a tap-plan preview like AutoTapPreviewModal's.
  // That modal fetches `/games/:id/auto-tap-preview`, which is
  // card-shaped (`?card=<uuid>`, priced through g.PriceCast) and has
  // no declaration-shaped sibling — extending it to preview a set of
  // attackers is server work ADR 0080 §7 explicitly deferred, and this
  // PR does not add it (see the PR body). So there is no fetched
  // `plan` here and no "which permanents WILL tap" readout — only the
  // price (server-priced, read off `attack_targets[].tax`, never
  // derived) and a manual lock affordance, same interaction shape as
  // that modal's per-row lock toggle, sourced locally instead of from
  // a preview response.
  //
  // #1533 adds the THIRD reason to open it: a CR 508.1c count limit
  // (Silent Arbiter, Crawlspace, ADR 0045 Decisions 44-46). The bulk
  // verb refuses an over-full swing whole, exactly as it refuses an
  // unaffordable one, so the answer is the same subset picker, capped
  // at `attack_targets[].attack_limit`, the room the server publishes
  // for the defender. Rows past the cap are disabled, the selection
  // opens at the first N, and the reason is at the top: the server's
  // own sentence when the picker opens from the refusal, a sentence
  // built from the published number otherwise. Tax and limit can apply
  // together, and the picker then shows both.
  //
  // ADR 0111 PR 6: a sheet in the action dock (the attack row's "Choose
  // attackers…" opens it), not a modal. "Attack with N" is the bar's
  // primary and Cancel its secondary; Escape cancels, as it did, and
  // Enter now confirms the picked set (ADR 0111 §1: Enter commits what
  // the player picked), through the dock's one key handler.
  //
  // #4198: a tax with Phyrexian symbols (Norn's Annex's {W/P}) adds the
  // "Pay with life" stepper below the rows: how many of the checked
  // attackers' symbols are paid with 2 life each (CR 107.4f), sent as
  // `phyrexian_life`. Its ceiling follows the checked set and the life
  // total (CR 119.4).
  //
  // #4430: opened by a token group's "Attack Bob with N", the picker
  // checks only the group's members and what is already staged at Bob
  // (`seed`), and its confirm joins the staged set (`keptStage`). The
  // creatures that ride along from it are part of the one declaration,
  // so the Phyrexian stepper counts their symbols too.
  //
  // ADR 0224 (#5723): when a creature here has banding, every row gets a
  // Band toggle, and the checked rows toggled on attack as one band
  // (CR 702.22c): any number with banding and up to one without. A band
  // the server would refuse says why under the rows and holds the
  // confirm. One band per defender per declaration is this picker's
  // limit, not the rule's; the server takes any number.

  import type { CardView, GameView } from "../../protocol";
  import {
    attackLimitOn,
    attackLimitSentence,
    attackPriceText,
    attackTaxLabelForCount,
    attackTaxLifeOn,
    attackTaxOn,
    planAttackAll,
    eligibleAt,
    seedAttackSelection,
    toggleAttackSelection,
  } from "../../attackAll";
  import { attackLifeSymbols, clampAttackLife } from "../../attackLife";
  import { keptBesidePick, type StagedAttack } from "../../attackStage";
  import { NO_LEGAL_ACTIONS, type LegalActions } from "../../legalActions";
  import { usableManaAbilities } from "../../seatSummary";
  import { cancelAction, confirmAction } from "../../dock";
  import { EXERT_NOTE } from "../../combatDock";
  import {
    ENLIST_NOTE,
    enlistCandidates,
    enlistOptionLabel,
    enlistOptions,
    enlistTaken,
    type EnlistOption,
  } from "../../enlist";
  import { L } from "../../labels";
  import { bandProblem, hasBanding } from "../../banding";
  import { zoomKey } from "../../touchInspect";
  import DockSheet from "./DockSheet.svelte";
  import AttackLifeStepper from "./AttackLifeStepper.svelte";

  interface Props {
    view: GameView;
    viewerID: string | null;
    // Doubles as open/closed, like AutoTapPreviewModal's `cardID` —
    // null means the modal is unmounted.
    defenderSeatID: string | null;
    // #1533: the server's sentence for the limit refusal that opened the
    // picker ("No more than one creature can attack each combat (Silent
    // Arbiter)."). Null when the picker opened some other way.
    limitReason?: string | null;
    // ADR 0105 sub-PR 5: the frame's FULL legal-action lookup, so the
    // picker lists the creatures the server would declare, the same set
    // the "attack with all" button counts. Absent means no information:
    // the row fields decide, as they did before.
    legalGate?: LegalActions;
    // #4198: the viewer's life total, for the CR 119.4 cap on paying a
    // Phyrexian attack tax with life.
    life?: number;
    // #4430: the creatures the picker opens checked. Null (the default)
    // checks every eligible creature, as "Attack with all" asks.
    seed?: readonly string[] | null;
    // #4430: the staged set the confirm joins, when a token group opened
    // the picker; null when the confirm replaces it.
    keptStage?: readonly StagedAttack[] | null;
    // ADR 0130 §7: `exertIDs` are the checked attackers whose Exert
    // toggle is on.
    // #4198: `phyrexianLife` is how many Phyrexian symbols of the tax
    // are paid with life; 0 pays them all with mana.
    // #5658: `enlist` maps a checked attacker to the creature it enlists.
    // ADR 0224: `band` is the checked attackers whose Band toggle is on.
    onConfirm: (
      attackerIDs: string[],
      lockedSources: string[],
      exertIDs: string[],
      phyrexianLife: number,
      enlist: Record<string, string>,
      band: string[],
    ) => void;
    onCancel: () => void;
  }

  const {
    view,
    viewerID,
    defenderSeatID,
    limitReason = null,
    legalGate = NO_LEGAL_ACTIONS,
    life = 0,
    seed = null,
    keptStage = null,
    onConfirm,
    onCancel,
  }: Props = $props();

  const plan = $derived(planAttackAll(view, viewerID, legalGate));
  // ADR 0106 §2: only the creatures the server lets attack THIS seat —
  // a creature that can't attack its owner is not offered at the owner.
  const eligible = $derived(defenderSeatID ? eligibleAt(plan, defenderSeatID) : plan.eligible);
  const defender = $derived(plan.defenders.find((s) => s.id === defenderSeatID) ?? null);
  const defenderName = $derived(
    defender ? defender.game_name || defender.display_name || defender.name : "",
  );
  const each = $derived(defenderSeatID ? attackTaxOn(view, defenderSeatID) : "");
  // #5869: the life one creature pays (Sivitri, Dragon Master's +1).
  const eachLife = $derived(defenderSeatID ? attackTaxLifeOn(view, defenderSeatID) : 0);
  const eachText = $derived(attackPriceText(each, eachLife));
  // #1533: the most creatures this declaration may add at the defender
  // under a count limit. null means no limit applies, or the server
  // does not publish one; the server still refuses an over-full pick
  // then, and its refusal says why.
  const cap = $derived(defenderSeatID ? attackLimitOn(view, defenderSeatID) : null);

  let selected = $state<string[]>([]);
  let lockedSources = $state<string[]>([]);
  // ADR 0130 §7 (owner decision 1): the attackers the player chose to
  // exert as they attack. Off by default on every row: nothing exerts a
  // creature the player didn't ask to (CR 508.1g).
  let exerted = $state<string[]>([]);
  // #5658: attacker id to the creature it enlists as it attacks. Empty
  // on every row until the player picks one (CR 508.1g).
  let enlisted = $state<Record<string, string>>({});
  // #4198: the Phyrexian symbols the player pays with life.
  let lifeSymbols = $state(0);
  // ADR 0224: the attackers the player put in the band. Off on every
  // row: nothing is banded the player didn't ask to (CR 508.1e).
  let banded = $state<string[]>([]);

  // Seed the selection with every eligible attacker when the modal
  // OPENS for a defender — not on every later snapshot, which would
  // silently discard a player's in-progress deselection. Mirrors
  // ModePickerModal's lastCardID reset.
  let lastDefenderSeatID: string | null = null;
  $effect(() => {
    if (defenderSeatID !== lastDefenderSeatID) {
      lastDefenderSeatID = defenderSeatID;
      selected = seedAttackSelection(
        seed ? eligible.filter((c) => seed.includes(c.instance_id)) : eligible,
        cap,
      );
      lockedSources = [];
      exerted = [];
      enlisted = {};
      lifeSymbols = 0;
      banded = [];
    }
  });

  // ADR 0224: the band, read on the live selection like everything else.
  const anyBanding = $derived(eligible.some((c) => hasBanding(c)));
  const liveBanded = $derived(banded.filter((id) => liveSelected.includes(id)));
  const bandError = $derived(
    bandProblem(eligible.filter((c) => liveBanded.includes(c.instance_id))),
  );
  function toggleBand(id: string): void {
    banded = banded.includes(id) ? banded.filter((x) => x !== id) : [...banded, id];
  }

  // #5658: a row's enlist choice. Only a checked attacker's choice is
  // sent, and never a creature that is itself checked to attack or that
  // another checked row already enlists: one creature is tapped once
  // (CR 702.154a). keptStage's creatures are taken too.
  const liveEnlisted = $derived.by(() => {
    const taken = enlistTaken(keptStage ?? []);
    for (const id of liveSelected) taken.add(id);
    const out: Record<string, string> = {};
    for (const id of liveSelected) {
      const pick = enlisted[id];
      if (!pick || taken.has(pick) || !plan.enlistable[id]?.includes(pick)) continue;
      taken.add(pick);
      out[id] = pick;
    }
    return out;
  });
  // The creatures row `id` may still pick: its candidates, less the
  // checked attackers and what the other rows have taken.
  function enlistChoices(id: string): EnlistOption[] {
    const taken = enlistTaken(keptStage ?? []);
    for (const a of liveSelected) taken.add(a);
    for (const [a, pick] of Object.entries(liveEnlisted)) if (a !== id) taken.add(pick);
    return enlistOptions(enlistCandidates(id, legalGate, taken), view?.battlefield?.cards);
  }
  function setEnlist(id: string, pick: string): void {
    const next = { ...enlisted };
    if (pick) next[id] = pick;
    else delete next[id];
    enlisted = next;
  }
  const anyEnlistable = $derived(eligible.some((c) => c.instance_id in plan.enlistable));

  function toggleExert(id: string): void {
    exerted = exerted.includes(id) ? exerted.filter((x) => x !== id) : [...exerted, id];
  }
  // Only a checked attacker the server still lists as exertable is sent
  // with exert: an unchecked row's toggle sends nothing.
  const liveExerted = $derived(
    exerted.filter((id) => liveSelected.includes(id) && plan.exertable.includes(id)),
  );
  const anyExertable = $derived(eligible.some((c) => plan.exertable.includes(c.instance_id)));

  // A selected ID can go stale between the modal opening and the
  // confirm click — a creature dies to a response, a snapshot lands
  // mid-pick. Filtering against the live plan on every read (rather
  // than only at confirm time) keeps the checked count and the price
  // label honest with what will actually be declared.
  const liveSelected = $derived.by(() => {
    const eligibleIDs = new Set(eligible.map((c) => c.instance_id));
    return selected.filter((id) => eligibleIDs.has(id));
  });
  // #4430: the staged creatures that go out with the checked ones.
  const kept = $derived(
    keptStage && defenderSeatID
      ? keptBesidePick(
          keptStage,
          defenderSeatID,
          new Set(eligible.map((c) => c.instance_id)),
          liveSelected,
        )
      : [],
  );
  // #4198: the symbols of the declaration's tax, and the count the
  // player may pay with life (never more than the declaration prints or
  // the life total buys). #4430: the whole declaration, kept creatures
  // included, since `phyrexian_life` is counted over all of it.
  const taxSymbols = $derived(
    attackLifeSymbols(view, [
      ...(defenderSeatID ? liveSelected.map(() => defenderSeatID) : []),
      ...kept.map((s) => s.target),
    ]).total,
  );
  const liveLife = $derived(clampAttackLife(lifeSymbols, taxSymbols, life));
  const atCap = $derived(cap !== null && liveSelected.length >= cap);
  const overCap = $derived(cap !== null && liveSelected.length > cap);

  const lockCandidates = $derived.by((): CardView[] => {
    if (!viewerID) return [];
    return (view.battlefield?.cards ?? []).filter(
      (c) => c.controller === viewerID && usableManaAbilities(c).length > 0,
    );
  });

  function toggleAttacker(id: string): void {
    // Judged on the LIVE selection, so a stale id cannot hold a slot.
    selected = selected.includes(id)
      ? selected.filter((x) => x !== id)
      : toggleAttackSelection(liveSelected, id, cap);
  }

  function toggleLock(id: string): void {
    lockedSources = lockedSources.includes(id)
      ? lockedSources.filter((x) => x !== id)
      : [...lockedSources, id];
  }

  function selectAll(): void {
    selected = seedAttackSelection(eligible, cap);
  }
  function selectNone(): void {
    selected = [];
  }

  function confirm(): void {
    if (liveSelected.length === 0 || overCap || bandError) return;
    onConfirm(
      liveSelected.slice(),
      lockedSources.slice(),
      liveExerted.slice(),
      liveLife,
      { ...liveEnlisted },
      liveBanded.length >= 2 ? liveBanded.slice() : [],
    );
  }
</script>

{#if defenderSeatID && defender}
  <DockSheet
    label="Choose attackers"
    src={defenderName}
    width={560}
    sheetKey={`attack:${defenderSeatID}`}
    holdsPlays={false}
    count={cap !== null
      ? `${liveSelected.length} / ${cap} allowed`
      : `${liveSelected.length} / ${eligible.length} attacking`}
    primary={confirmAction(`Attack with ${liveSelected.length}`, confirm, {
      disabled: liveSelected.length === 0 || overCap || !!bandError,
    })}
    secondary={[cancelAction(onCancel)]}
  >
    {#if cap !== null}
      <!-- #1533: why the picker is capped, in the server's words when
           it opened from the refusal. -->
      <p class="limit-reason" role="note">
        <span class="limit-tag">attack limit</span>
        <span>{limitReason || attackLimitSentence(cap, defenderName)}</span>
        {#if limitReason}
          <span class="limit-cap">Choose up to {cap}.</span>
        {/if}
      </p>
    {/if}
    <p class="prompt-hint">
      {#if eachText}
        Attacking {defenderName} costs {eachText} per creature. Pick which ones to send.
        {#if attackTaxLabelForCount(each, liveSelected.length, eachLife)}
          <strong>{attackTaxLabelForCount(each, liveSelected.length, eachLife)}</strong> for the
          {liveSelected.length} checked below.
        {/if}
      {:else}
        Pick which creatures to send at {defenderName}.
      {/if}
    </p>
    <ul class="prompt-options" role="group" aria-label="attackers">
      {#each eligible as c (c.instance_id)}
        {@const on = selected.includes(c.instance_id)}
        <li>
          <button
            type="button"
            class="prompt-opt"
            use:zoomKey={c}
            class:on
            role="checkbox"
            aria-checked={on}
            disabled={!on && atCap}
            onclick={() => toggleAttacker(c.instance_id)}
          >
            <span class="prompt-radio" aria-hidden="true"></span>
            <span class="label">{c.name || "unknown creature"}</span>
          </button>
          {#if plan.exertable.includes(c.instance_id)}
            {@const ex = exerted.includes(c.instance_id)}
            <!-- ADR 0130 §7: the Exert toggle, off by default. -->
            <button
              type="button"
              class="ghost exert-btn"
              class:on={ex}
              role="switch"
              aria-checked={ex}
              aria-label={L.exertAttacker(c.name || "unknown creature")}
              disabled={!on}
              title={ex
                ? "exerting — it won't untap during your next untap step"
                : "exert it as it attacks — it won't untap during your next untap step"}
              onclick={() => toggleExert(c.instance_id)}
            >
              {ex ? "Exerting" : "Exert"}
            </button>
          {/if}
          {#if anyBanding}
            {@const inBand = banded.includes(c.instance_id)}
            <!-- ADR 0224: the Band toggle, off by default. -->
            <button
              type="button"
              class="ghost exert-btn"
              class:on={inBand}
              role="switch"
              aria-checked={inBand}
              aria-label={L.bandAttacker(c.name || "unknown creature")}
              disabled={!on}
              title={hasBanding(c)
                ? "attack in the band — creatures in a band are blocked together"
                : "attack in the band as its one creature without banding"}
              onclick={() => toggleBand(c.instance_id)}
            >
              {inBand ? "In band" : "Band"}
            </button>
          {/if}
          {#if c.instance_id in plan.enlistable}
            {@const choices = enlistChoices(c.instance_id)}
            <!-- #5658: the creature this attacker enlists; none by default. -->
            <select
              class="enlist-pick"
              aria-label={L.enlistFor(c.name || "unknown creature")}
              disabled={!on || choices.length === 0}
              title="tap a creature that isn't attacking to add its power to this one's until end of turn"
              value={liveEnlisted[c.instance_id] ?? ""}
              onchange={(e) => setEnlist(c.instance_id, e.currentTarget.value)}
            >
              <option value="">No enlist</option>
              {#each choices as o (o.id)}
                <option value={o.id}>Enlist {enlistOptionLabel(o)}</option>
              {/each}
            </select>
          {/if}
        </li>
      {/each}
    </ul>
    {#if anyExertable}
      <p class="prompt-hint" role="note">
        Exert is off unless you turn it on. {EXERT_NOTE}
      </p>
    {/if}
    {#if anyBanding}
      <p class="prompt-hint" role="note">
        Creatures toggled to Band attack {defenderName} as one band: blocking one of them blocks them
        all, and whoever controls a creature with banding divides the damage dealt to their creatures.
        A band has any number of creatures with banding and at most one without.
      </p>
      {#if bandError}
        <p class="limit-reason" role="alert">
          <span class="limit-tag">band</span>
          <span>{bandError}</span>
        </p>
      {/if}
    {/if}
    {#if anyEnlistable}
      <p class="prompt-hint" role="note">
        Nothing is enlisted unless you choose it. {ENLIST_NOTE} A creature you send to attack can't be
        enlisted.
      </p>
    {/if}
    <div class="pick-bulk">
      <button type="button" class="ghost" onclick={selectAll}
        >{cap !== null && cap < eligible.length ? "First " + cap : "All"}</button
      >
      <button type="button" class="ghost" onclick={selectNone}>None</button>
    </div>
    {#if taxSymbols > 0}
      <!-- #4198: a Phyrexian tax: each symbol is its mana or 2 life. -->
      <AttackLifeStepper
        symbols={taxSymbols}
        {life}
        {each}
        value={liveLife}
        onChange={(n) => (lifeSymbols = clampAttackLife(n, taxSymbols, life))}
      />
    {/if}
    <!-- The lock-a-land toggle only matters when a tax is paid from
         lands; a picker opened for a limit alone has nothing to pay. -->
    {#if each && lockCandidates.length > 0}
      <p class="prompt-hint locked-label">
        lock a land — reserved sources the auto-tapper won't reach for
      </p>
      <ul class="prompt-options plan">
        {#each lockCandidates as c (c.instance_id)}
          {@const locked = lockedSources.includes(c.instance_id)}
          <li class="prompt-opt src-row" class:on={locked}>
            <span class="card-name">{c.name || "unknown permanent"}</span>
            <button
              type="button"
              class="ghost lock-btn"
              onclick={() => toggleLock(c.instance_id)}
              title={locked
                ? "release this source back to the auto-tapper"
                : "reserve this source for a later cast"}
            >
              {locked ? "unlock" : "lock"}
            </button>
          </li>
        {/each}
      </ul>
    {/if}
  </DockSheet>
{/if}

<style>
  li:has(.exert-btn),
  li:has(.enlist-pick) {
    display: flex;
    align-items: center;
    gap: 6px;
  }
  li:has(.exert-btn) > .prompt-opt,
  li:has(.enlist-pick) > .prompt-opt {
    flex: 1;
    min-width: 0;
  }
  .enlist-pick {
    flex: none;
    max-width: 45%;
    height: 28px;
    font-size: 12px;
  }
  .exert-btn {
    flex: none;
    height: 28px;
    padding: 0 10px;
    font-size: 11px;
    font-family: var(--font-mono);
    text-transform: uppercase;
    letter-spacing: 0.08em;
  }
  .exert-btn.on {
    border-color: var(--accent);
    color: var(--accent);
    background: var(--accent-soft);
  }
  .pick-bulk {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
  }
  .limit-reason {
    margin: 0;
    padding: 8px 10px;
    border: 1px solid color-mix(in srgb, var(--accent) 45%, transparent);
    border-radius: 10px;
    background: var(--accent-soft);
    color: var(--fg);
    font-size: 13px;
    line-height: 1.4;
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: 4px 8px;
    /* A long sentence wraps at phone width instead of widening the
       modal past the viewport. */
    overflow-wrap: anywhere;
  }
  .limit-cap {
    color: var(--fg-muted);
  }
  .limit-tag {
    font-family: var(--font-mono);
    font-size: 10px;
    letter-spacing: 0.14em;
    text-transform: uppercase;
    color: var(--accent);
    font-weight: 700;
  }
  .src-row {
    justify-content: space-between;
    padding: 6px 6px 6px 12px;
    cursor: default;
  }
  .card-name {
    font-size: 13px;
    font-weight: 500;
  }
  .lock-btn {
    height: 26px;
    padding: 0 10px;
    font-size: 11px;
    font-family: var(--font-mono);
    text-transform: uppercase;
    letter-spacing: 0.08em;
  }
  .locked-label {
    margin: 2px 0 -6px;
    font-family: var(--font-mono);
    font-size: 10px;
    letter-spacing: 0.14em;
    text-transform: uppercase;
    color: var(--fg-muted);
    font-weight: 700;
  }
</style>
