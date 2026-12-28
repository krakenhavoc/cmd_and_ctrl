<script lang="ts">
  // The table settings panel (ADR 0075 §2.5).
  //
  // One component, two hosts: the lobby page, which PATCHes over
  // HTTP, and the in-game menu, which sends `set_table_settings` over
  // the socket. Neither transport is in here — the parent passes
  // `onpatch` and owns the round trip — because the two differ in
  // every respect except the patch body, and the panel's job is to
  // produce that body.
  //
  // Three things it is deliberately not:
  //
  // - It is NOT a form with a Save button. Every field is independent
  //   and the server takes a partial, so a change commits on the spot
  //   and is narrated in the game log. A Save button would collect
  //   five changes into one log line that names none of them.
  // - It is NOT hidden from the people who cannot change it. The
  //   settings are public on purpose (§2.2): how many take-backs this
  //   table allows, and whether the host can conjure a Treasure, are
  //   not the host's private business. A non-manager sees the same
  //   panel with the controls disabled.
  // - It does NOT enforce anything. The server refuses a non-manager
  //   whatever this renders. Disabling the control is so the click
  //   never happens, not so the rule holds.

  import { untrack } from "svelte";
  import {
    BOT_PACE_CHOICES,
    MAX_COMMANDER_DAMAGE,
    MAX_STARTING_LIFE,
    MAX_UNDO_LIMIT,
    MIN_COMMANDER_DAMAGE,
    MIN_STARTING_LIFE,
    UNDO_SCOPE_CHOICES,
    UNDO_UNLIMITED,
    describeUndoLimit,
    isUnlimitedUndo,
    describeFreeMulligans,
    FREE_MULLIGANS_UNLIMITED,
    MAX_FREE_MULLIGANS,
    MAX_AWAY_AFTER_MINUTES,
    settingsDiff,
    settingsPatchError,
    startingLifeLocked,
    type TableSettingsPatch,
  } from "../tableSettings";
  import { bestOfSetting } from "../match";
  import { MATCH_LENGTHS, playsMatches } from "../matchLength";
  import type { TableSettingsView } from "../protocol";
  import { DEFAULT_AWAY_AFTER, describeAwayAfter } from "../away";
  import { formatOf } from "../formats";
  import { L } from "../labels";
  import { emperorLayoutOffered, emperorOffered, starOffered, twoHeadedGiantOffered } from "../env";
  import {
    EMPEROR_DEFAULT_TEAM_SIZE,
    EMPEROR_DEFAULT_TEAMS,
    EMPEROR_TEAM_COUNTS,
    EMPEROR_TEAM_SIZES,
    emperorLayoutFits,
    emperorLayoutSummary,
    fitEmperorTeams,
  } from "../emperorLayout";

  interface Props {
    settings: TableSettingsView;
    // Whether this viewer may change anything — canManageTable, which
    // is the host or the server admin.
    canManage: boolean;
    // The game's lifecycle state: "lobby" | "active" | "ended". Only
    // starting life and free mulligans read it, and only to lock
    // themselves. Named
    // `gameState` rather than `state` because a local binding called
    // `state` turns every `$state(...)` rune in this file into a
    // store subscription.
    gameState: string;
    // Applies a partial. The parent decides how it travels and
    // reports the outcome back through `busy` / `error`.
    onpatch: (patch: TableSettingsPatch) => void;
    busy?: boolean;
    // The server's own message for the last failed patch, rendered
    // verbatim — "this table has spawning switched off" is advice,
    // and paraphrasing it loses the advice.
    error?: string | null;
    // Whether the table has commanders (ADR 0222 slice 1): false at a
    // table of a format with none, or in a game where no seat brought
    // one, and the commander damage setting is then left out. Absent
    // is true, which is every Commander table.
    commanders?: boolean;
  }

  const {
    settings,
    canManage,
    gameState,
    onpatch,
    busy = false,
    error = null,
    commanders = true,
  }: Props = $props();

  const format = $derived(formatOf(settings.format));

  // Numbers are edited, not chosen, so they need somewhere to live
  // between keystrokes. The draft follows the authoritative settings
  // whenever those change underneath us (another manager's patch
  // arriving on the socket), and is only read back on commit.
  // untrack at the initialiser: reading a prop there is a one-time
  // read by definition, and saying so is what keeps the compiler from
  // warning that the draft will not follow the prop. The $effect
  // below is what makes it follow.
  let lifeDraft = $state(untrack(() => settings.starting_life));
  let cmdDraft = $state(untrack(() => settings.commander_damage));
  let undoDraft = $state(untrack(() => settings.undo_limit));
  let freeDraft = $state(untrack(() => settings.free_mulligans ?? 0));
  $effect(() => void (lifeDraft = settings.starting_life));
  $effect(() => void (cmdDraft = settings.commander_damage));
  $effect(() => void (undoDraft = settings.undo_limit));
  $effect(() => void (freeDraft = settings.free_mulligans ?? 0));
  let awayDraft = $state(untrack(() => settings.away_after ?? DEFAULT_AWAY_AFTER));
  $effect(() => void (awayDraft = settings.away_after ?? DEFAULT_AWAY_AFTER));

  // A locally-caught range problem, shown under the field that
  // produced it instead of travelling to the server and coming back
  // as a 400.
  let localError = $state<string | null>(null);

  const lifeLocked = $derived(startingLifeLocked(gameState));
  // #9491 (ADR 0250 §12): an Emperor table's layout. Absent on the wire is
  // two teams of three. The control is drawn on a Casual table only (the
  // owner's decision of 2026-12-27), or wherever a larger layout is
  // already set, so it can be read and put back.
  const emperorTeamSize = $derived(settings.emperor_team_size ?? EMPEROR_DEFAULT_TEAM_SIZE);
  const emperorTeams = $derived(settings.emperor_teams ?? EMPEROR_DEFAULT_TEAMS);
  const emperorLayoutShown = $derived(
    settings.emperor === true &&
      (($emperorLayoutOffered && settings.casual === true) ||
        settings.emperor_team_size !== undefined ||
        settings.emperor_teams !== undefined),
  );
  const disabled = $derived(!canManage || busy);
  const shownError = $derived(localError ?? error);

  function apply(patch: TableSettingsPatch): void {
    // The disabled attribute is the affordance, not the guard. A
    // browser suppresses a click on a disabled control; a keyboard
    // handler, a test, or a future wrapper that forgets to pass
    // `disabled` down does not, and a read-only panel that emits a
    // patch is a control that lied.
    if (disabled) return;
    localError = null;
    const changed = settingsDiff(settings, patch);
    if (Object.keys(changed).length === 0) return;
    const problem = settingsPatchError(changed, gameState);
    if (problem) {
      localError = problem;
      return;
    }
    onpatch(changed);
  }

  // Number inputs commit on change (blur / Enter), never per
  // keystroke: "4" on the way to "40" is a legal starting life, and
  // sending it would deal every seat 4 life and write a log line
  // about it.
  function commitNumber(value: number, key: keyof TableSettingsView): void {
    if (!Number.isFinite(value)) return;
    apply({ [key]: Math.trunc(value) } as TableSettingsPatch);
  }

  // Lowering the commander-damage threshold is read at the next
  // state-based action check, so it can end somebody's game a beat
  // later (§2.3). Said out loud only when it can actually happen.
  const commanderWarning = $derived(
    gameState === "active" && cmdDraft < settings.commander_damage
      ? "Lowering this takes effect at the next check — a player already over the new number loses then."
      : null,
  );
</script>

<div class="tsp" class:readonly={!canManage}>
  <p class="tsp-lede">
    {#if canManage}
      House rules for this table. Everyone at the table can see them, and every change you make is
      written into the game log.
    {:else}
      House rules for this table. Only the host and the server admin can change them — they are
      shown here so everybody knows what this table is playing.
    {/if}
  </p>

  <section class="tsp-field" data-field="undo_limit">
    <div class="tsp-row">
      <label class="tsp-label" for="tsp-undo">Take-backs</label>
      <span class="tsp-control">
        <input
          id="tsp-undo"
          type="number"
          min={UNDO_UNLIMITED}
          max={MAX_UNDO_LIMIT}
          {disabled}
          bind:value={undoDraft}
          onchange={() => commitNumber(undoDraft, "undo_limit")}
        />
        <button
          type="button"
          class="tsp-chip"
          class:on={isUnlimitedUndo(settings.undo_limit)}
          {disabled}
          aria-label="unlimited take-backs"
          aria-pressed={isUnlimitedUndo(settings.undo_limit)}
          title="no undo budget at all — nothing is ever refused"
          onclick={() => apply({ undo_limit: UNDO_UNLIMITED })}>∞</button
        >
      </span>
    </div>
    <p class="tsp-hint">{describeUndoLimit(settings.undo_limit)}</p>
  </section>

  <section class="tsp-field" data-field="undo_scope">
    <div class="tsp-row">
      <span class="tsp-label" id="tsp-scope-label">Who can take a move back</span>
      <span class="tsp-control" role="group" aria-labelledby="tsp-scope-label">
        {#each UNDO_SCOPE_CHOICES as choice (choice.value)}
          <button
            type="button"
            class="tsp-seg"
            class:on={settings.undo_scope === choice.value}
            aria-pressed={settings.undo_scope === choice.value}
            {disabled}
            onclick={() => apply({ undo_scope: choice.value })}>{choice.label}</button
          >
        {/each}
      </span>
    </div>
    <p class="tsp-hint">
      {UNDO_SCOPE_CHOICES.find((c) => c.value === settings.undo_scope)?.hint}
    </p>
  </section>

  <section class="tsp-field" data-field="starting_life" class:locked={lifeLocked}>
    <div class="tsp-row">
      <label class="tsp-label" for="tsp-life">Starting life</label>
      <span class="tsp-control">
        <input
          id="tsp-life"
          type="number"
          min={MIN_STARTING_LIFE}
          max={MAX_STARTING_LIFE}
          disabled={disabled || lifeLocked}
          bind:value={lifeDraft}
          onchange={() => commitNumber(lifeDraft, "starting_life")}
        />
      </span>
    </div>
    <p class="tsp-hint">
      {#if lifeLocked}
        Fixed — the life totals have already been dealt. Use the ± controls on a seat to change
        somebody's life now.
      {:else}
        What each seat starts on. {format.name} is {format.startingLife}.
      {/if}
    </p>
  </section>

  {#if commanders}
    <section class="tsp-field" data-field="commander_damage">
      <div class="tsp-row">
        <label class="tsp-label" for="tsp-cmd">Commander damage</label>
        <span class="tsp-control">
          <input
            id="tsp-cmd"
            type="number"
            min={MIN_COMMANDER_DAMAGE}
            max={MAX_COMMANDER_DAMAGE}
            {disabled}
            bind:value={cmdDraft}
            onchange={() => commitNumber(cmdDraft, "commander_damage")}
          />
        </span>
      </div>
      <p class="tsp-hint">Damage from one commander that knocks a player out. Commander is 21.</p>
      {#if commanderWarning}
        <p class="tsp-warn" role="status">{commanderWarning}</p>
      {/if}
    </section>
  {/if}

  <section class="tsp-field" data-field="bot_pace">
    <div class="tsp-row">
      <span class="tsp-label" id="tsp-pace-label">Table pace</span>
      <span class="tsp-control" role="group" aria-labelledby="tsp-pace-label">
        {#each BOT_PACE_CHOICES as choice (choice.value)}
          <button
            type="button"
            class="tsp-seg"
            class:on={settings.bot_pace === choice.value}
            aria-pressed={settings.bot_pace === choice.value}
            {disabled}
            onclick={() => apply({ bot_pace: choice.value })}>{choice.label}</button
          >
        {/each}
      </span>
    </div>
    <p class="tsp-hint">{BOT_PACE_CHOICES.find((c) => c.value === settings.bot_pace)?.hint}</p>
  </section>

  <section class="tsp-field" data-field="allow_spawn">
    <div class="tsp-row">
      <label class="tsp-label" for="tsp-spawn">Spawning</label>
      <span class="tsp-control">
        <input
          id="tsp-spawn"
          type="checkbox"
          {disabled}
          checked={settings.allow_spawn}
          onchange={(e) => apply({ allow_spawn: e.currentTarget.checked })}
        />
      </span>
    </div>
    <p class="tsp-hint">
      Lets the host put cards and tokens straight onto the table — for the cards the engine can't
      make yet, and for fixing a misplay. While it is on, everyone at the table sees a badge saying
      so, and every spawn is named in the game log.
    </p>
  </section>

  <section class="tsp-field" data-field="free_mulligans" class:locked={lifeLocked}>
    <div class="tsp-row">
      <label class="tsp-label" for="tsp-free-mull">Free mulligans</label>
      <span class="tsp-control">
        <input
          id="tsp-free-mull"
          type="number"
          min={FREE_MULLIGANS_UNLIMITED}
          max={MAX_FREE_MULLIGANS}
          disabled={disabled || lifeLocked}
          bind:value={freeDraft}
          onchange={() => commitNumber(freeDraft, "free_mulligans")}
        />
        <button
          type="button"
          class="tsp-chip"
          class:on={settings.free_mulligans === FREE_MULLIGANS_UNLIMITED}
          disabled={disabled || lifeLocked}
          aria-label="unlimited free mulligans"
          aria-pressed={settings.free_mulligans === FREE_MULLIGANS_UNLIMITED}
          title="every mulligan is free"
          onclick={() => apply({ free_mulligans: FREE_MULLIGANS_UNLIMITED })}>∞</button
        >
      </span>
    </div>
    <p class="tsp-hint">
      {#if lifeLocked}
        Fixed — the opening hands have already been dealt. {describeFreeMulligans(
          settings.free_mulligans,
        )}
      {:else}
        {describeFreeMulligans(settings.free_mulligans)}
      {/if}
    </p>
  </section>

  {#if playsMatches(settings.format)}
    <!-- ADR 0222 §3: the match length, chosen in the lobby and fixed
         once the first game starts. Not offered where the format plays
         no matches, which is every Commander table. -->
    <section class="tsp-field" data-field="best_of" class:locked={lifeLocked}>
      <div class="tsp-row">
        <span class="tsp-label" id="tsp-best-of-label">Match length</span>
        <span class="tsp-control" role="radiogroup" aria-labelledby="tsp-best-of-label">
          {#each MATCH_LENGTHS as m (m.bestOf)}
            <label class="tsp-radio">
              <input
                type="radio"
                name="tsp-best-of"
                disabled={disabled || lifeLocked}
                checked={bestOfSetting(settings.best_of) === m.bestOf}
                onchange={() => apply({ best_of: m.bestOf })}
              />
              {m.name}
            </label>
          {/each}
        </span>
      </div>
      <p class="tsp-hint">
        {#if lifeLocked}
          Fixed — the match began with its first game.
        {:else if bestOfSetting(settings.best_of) === 3}
          First to two games. Between games each player may swap sideboard cards in, and the loser
          chooses who plays first.
        {:else}
          One game decides it.
        {/if}
      </p>
    </section>
  {/if}

  <!-- #8521 (ADR 0248): Two-Headed Giant, in any format (§1), drawn
       where the server offers it (or a table already has it on), fixed
       once the game starts. -->
  {#if $twoHeadedGiantOffered || settings.two_headed_giant === true}
    <section class="tsp-field" data-field="two_headed_giant" class:locked={lifeLocked}>
      <div class="tsp-row">
        <label class="tsp-label" for="tsp-two-headed-giant">{L.twoHeadedGiantSetting}</label>
        <span class="tsp-control">
          <input
            id="tsp-two-headed-giant"
            type="checkbox"
            disabled={disabled || lifeLocked}
            checked={settings.two_headed_giant === true}
            onchange={(e) => apply({ two_headed_giant: e.currentTarget.checked })}
          />
        </span>
      </div>
      <p class="tsp-hint">
        {#if lifeLocked}
          Fixed once the game has started.
        {:else}
          Two teams of two: the first two seats and the last two, each with a shared life total.
        {/if}
      </p>
    </section>
  {/if}

  <!-- #8523 (ADR 0250): Emperor, in a multiplayer format, drawn where
       the server offers it (or a table already has it on), fixed once
       the game starts. -->
  {#if $emperorOffered || settings.emperor === true}
    <section class="tsp-field" data-field="emperor" class:locked={lifeLocked}>
      <div class="tsp-row">
        <label class="tsp-label" for="tsp-emperor">{L.emperorSetting}</label>
        <span class="tsp-control">
          <input
            id="tsp-emperor"
            type="checkbox"
            disabled={disabled || lifeLocked}
            checked={settings.emperor === true}
            onchange={(e) => apply({ emperor: e.currentTarget.checked })}
          />
        </span>
      </div>
      <p class="tsp-hint">
        {#if lifeLocked}
          Fixed once the game has started.
        {:else if emperorLayoutShown}
          {emperorLayoutSummary(emperorTeamSize, emperorTeams)}, each team a run of seats with its
          emperor in the middle.
        {:else}
          Six seats in two teams of three: seats 1–3 and 4–6, each with its emperor in the middle.
        {/if}
      </p>
    </section>
  {/if}
  {#if emperorLayoutShown}
    <section class="tsp-field" data-field="emperor-layout" class:locked={lifeLocked}>
      <div class="tsp-row">
        <label class="tsp-label" for="tsp-emperor-team-size">{L.emperorTeamSize}</label>
        <span class="tsp-control">
          <select
            id="tsp-emperor-team-size"
            disabled={disabled || lifeLocked}
            value={emperorTeamSize}
            onchange={(e) => {
              const size = Number(e.currentTarget.value);
              apply({
                emperor_team_size: size,
                emperor_teams: fitEmperorTeams(size, emperorTeams),
              });
            }}
          >
            {#each EMPEROR_TEAM_SIZES as n (n)}
              <option value={n}>{n}</option>
            {/each}
          </select>
        </span>
      </div>
      <div class="tsp-row">
        <label class="tsp-label" for="tsp-emperor-teams">{L.emperorTeams}</label>
        <span class="tsp-control">
          <select
            id="tsp-emperor-teams"
            disabled={disabled || lifeLocked}
            value={emperorTeams}
            onchange={(e) => apply({ emperor_teams: Number(e.currentTarget.value) })}
          >
            {#each EMPEROR_TEAM_COUNTS as n (n)}
              <option value={n} disabled={!emperorLayoutFits(emperorTeamSize, n)}>{n}</option>
            {/each}
          </select>
        </span>
      </div>
      <p class="tsp-hint">
        {#if lifeLocked}
          Fixed once the game has started.
        {:else}
          Larger teams, or a third team, on a Casual table only. Up to ten seats.
        {/if}
      </p>
    </section>
  {/if}

  <!-- #8524 (ADR 0252): Star, in a multiplayer format, drawn where the
       server offers it (or a table already has it on), fixed once the
       game starts. -->
  {#if $starOffered || settings.star === true}
    <section class="tsp-field" data-field="star" class:locked={lifeLocked}>
      <div class="tsp-row">
        <label class="tsp-label" for="tsp-star">{L.starSetting}</label>
        <span class="tsp-control">
          <input
            id="tsp-star"
            type="checkbox"
            disabled={disabled || lifeLocked}
            checked={settings.star === true}
            onchange={(e) => apply({ star: e.currentTarget.checked })}
          />
        </span>
      </div>
      <p class="tsp-hint">
        {#if lifeLocked}
          Fixed once the game has started.
        {:else}
          Five seats. Each player's enemies are the two players not beside them, and a player wins
          once both are out.
        {/if}
      </p>
    </section>
  {/if}

  <!-- ADR 0216 §1: chosen in the lobby, fixed once the game starts, as
       free mulligans are. Offered on every deployment (owner answer 3,
       amended 2026-12-24). -->
  <section class="tsp-field" data-field="planechase" class:locked={lifeLocked}>
    <div class="tsp-row">
      <label class="tsp-label" for="tsp-planechase">{L.planechaseSetting}</label>
      <span class="tsp-control">
        <input
          id="tsp-planechase"
          type="checkbox"
          disabled={disabled || lifeLocked}
          checked={settings.planechase === true}
          onchange={(e) => apply({ planechase: e.currentTarget.checked })}
        />
      </span>
    </div>
    <p class="tsp-hint">
      {#if lifeLocked}
        Fixed — the planar deck was built when the game started.
      {:else}
        A shared deck of planes and the planar die.
      {/if}
    </p>
  </section>

  <!-- ADR 0232 and its Rank cards amendment: chosen in the lobby, dealt at
       Start and fixed from then on, as Planechase is. -->
  <section class="tsp-field" data-field="vanguard" class:locked={lifeLocked}>
    <div class="tsp-row">
      <label class="tsp-label" for="tsp-vanguard">{L.vanguardSetting}</label>
      <span class="tsp-control">
        <input
          id="tsp-vanguard"
          type="checkbox"
          disabled={disabled || lifeLocked}
          checked={settings.vanguard === true}
          onchange={(e) => apply({ vanguard: e.currentTarget.checked })}
        />
      </span>
    </div>
    <p class="tsp-hint">
      {#if lifeLocked}
        Fixed — the vanguards were dealt when the game started.
      {:else}
        {L.vanguardSettingSummary}
      {/if}
    </p>
  </section>

  <section class="tsp-field" data-field="ranks" class:locked={lifeLocked}>
    <div class="tsp-row">
      <label class="tsp-label" for="tsp-ranks">{L.ranksSetting}</label>
      <span class="tsp-control">
        <input
          id="tsp-ranks"
          type="checkbox"
          disabled={disabled || lifeLocked}
          checked={settings.ranks === true}
          onchange={(e) => apply({ ranks: e.currentTarget.checked })}
        />
      </span>
    </div>
    <p class="tsp-hint">
      {#if lifeLocked}
        Fixed — the Rank cards were dealt when the game started.
      {:else}
        {L.ranksSettingSummary}
      {/if}
    </p>
  </section>

  <!-- Seam S7-32: chosen in the lobby, fixed once the game starts. -->
  <section class="tsp-field" data-field="casual" class:locked={lifeLocked}>
    <div class="tsp-row">
      <label class="tsp-label" for="tsp-casual">{L.casualSetting}</label>
      <span class="tsp-control">
        <input
          id="tsp-casual"
          type="checkbox"
          disabled={disabled || lifeLocked}
          checked={settings.casual === true}
          onchange={(e) => apply({ casual: e.currentTarget.checked })}
        />
      </span>
    </div>
    <p class="tsp-hint">
      {#if lifeLocked}
        Fixed — the decks were checked when the game started.
      {:else}
        {L.casualSettingSummary}
      {/if}
    </p>
  </section>

  <!-- ADR 0177 §7: changeable at any time, and it applies to the clocks
       already running. -->
  <section class="tsp-field" data-field="away_after">
    <div class="tsp-row">
      <label class="tsp-label" for="tsp-away-after">Move on after (minutes)</label>
      <span class="tsp-control">
        <input
          id="tsp-away-after"
          type="number"
          min={0}
          max={MAX_AWAY_AFTER_MINUTES}
          {disabled}
          bind:value={awayDraft}
          onchange={() => commitNumber(awayDraft, "away_after")}
        />
      </span>
    </div>
    <p class="tsp-hint">{describeAwayAfter(settings.away_after)}</p>
  </section>

  {#if shownError}
    <p class="tsp-error" role="alert">{shownError}</p>
  {/if}
</div>

<style>
  .tsp {
    display: flex;
    flex-direction: column;
    gap: 0.05rem;
    color: var(--fg, #e6ecff);
  }
  .tsp-lede {
    margin: 0 0 0.5rem;
    color: var(--fg-muted, #9aa5cd);
    font-size: 0.82em;
    line-height: 1.45;
  }
  .tsp-field {
    padding: 0.45rem 0;
    border-top: 1px solid var(--border, #273049);
  }
  .tsp-field:first-of-type {
    border-top: none;
  }
  .tsp-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 0.75rem;
  }
  .tsp-label {
    font-weight: 600;
  }
  .tsp-radio {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    margin-inline-start: 12px;
    font-size: 13px;
  }
  .tsp-control {
    display: inline-flex;
    align-items: center;
    gap: 0.3rem;
  }
  .tsp-control input[type="number"] {
    width: 4.5rem;
    padding: 0.2rem 0.35rem;
    border: 1px solid var(--border, #273049);
    border-radius: var(--radius-sm, 4px);
    background: var(--surface-sunken, #0a1122);
    color: inherit;
    font: inherit;
    text-align: right;
  }
  .tsp-control input[type="checkbox"] {
    width: 1.05rem;
    height: 1.05rem;
    accent-color: var(--accent, #ffd07a);
  }
  .tsp-seg,
  .tsp-chip {
    padding: 0.2rem 0.6rem;
    border: 1px solid var(--border, #273049);
    border-radius: var(--radius-sm, 4px);
    background: var(--surface, #111a2e);
    color: var(--fg-muted, #9aa5cd);
    font: inherit;
    font-size: 0.85em;
    cursor: pointer;
  }
  .tsp-seg.on,
  .tsp-chip.on {
    border-color: var(--accent, #ffd07a);
    background: var(--accent-soft, rgba(255, 208, 122, 0.18));
    color: var(--accent, #ffd07a);
  }
  .tsp-seg:disabled,
  .tsp-chip:disabled,
  .tsp-control input:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }
  .tsp-hint {
    margin: 0.2rem 0 0;
    color: var(--fg-muted, #8fa3ba);
    font-size: 0.78em;
    line-height: 1.45;
    max-width: 44ch;
  }
  .tsp-warn {
    margin: 0.25rem 0 0;
    color: var(--accent, #ffd07a);
    font-size: 0.78em;
  }
  .tsp-error {
    margin: 0.5rem 0 0;
    color: var(--danger, #ff7a7a);
    font-size: 0.82em;
  }
</style>
