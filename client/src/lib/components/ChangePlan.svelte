<script lang="ts">
  // ChangePlan — the host changes a scheduled table before its doors open
  // (#8810; ADR 0215 §10, owner decision 12): its name, start and zone,
  // players and length. Reservations are kept. A new start is a move, and
  // a table has three; with none left the start is fixed and the rest can
  // still change. Only what changed is sent (planChanges), so saving a
  // new name never counts as a move.
  import { onMount } from "svelte";
  import { L } from "../labels";
  import {
    browserZone,
    lengthText,
    MAX_AHEAD_MS,
    movesText,
    planChanges,
    PLAN_LENGTHS,
    PLAN_PLAYERS,
    previewLine,
    startProblem,
    utcToZoned,
    zoneChoices,
    zonedToUTC,
    type Plan,
    type PlanChanges,
  } from "../scheduled";

  interface Props {
    plan: Plan;
    busy: boolean;
    onsave: (changes: PlanChanges) => void;
    oncancel: () => void;
  }
  const { plan, busy, onsave, oncancel }: Props = $props();

  const here = browserZone();
  // The form starts from the plan as it was when it opened: the page may
  // read the plan again underneath it.
  // svelte-ignore state_referenced_locally
  const was = plan;
  const start = utcToZoned(was.starts_at, was.host_zone);
  const zones = [...new Set([...zoneChoices(here), was.host_zone])].sort();
  const minDate = utcToZoned(Date.now(), was.host_zone).date;
  const maxDate = utcToZoned(Date.now() + MAX_AHEAD_MS, was.host_zone).date;

  let name = $state(was.name);
  let date = $state(start.date);
  let time = $state(start.time);
  let zone = $state(was.host_zone);
  let players = $state(was.players);
  let length = $state(was.length_minutes);
  let nameEl = $state<HTMLInputElement | null>(null);

  const fixed = (was.moves_left ?? 0) <= 0;
  const at = $derived(zonedToUTC(date, time, zone));
  const changes = $derived(
    planChanges(was, { name, starts_at: at, zone, players, length_minutes: length }),
  );
  const moves = $derived(at === null || changes.starts_at !== undefined);
  const problem = $derived(moves ? startProblem(at, Date.now()) : "");
  const nothing = $derived(Object.keys(changes).length === 0);

  onMount(() => nameEl?.focus());

  function submit(e: SubmitEvent): void {
    e.preventDefault();
    if (busy || problem || nothing || name.trim() === "") return;
    onsave(changes);
  }
</script>

<form class="change" aria-label={L.changeScheduled} onsubmit={submit} novalidate>
  <div class="field">
    <label for="cp-name">Name</label>
    <input
      id="cp-name"
      type="text"
      maxlength="80"
      autocomplete="off"
      bind:this={nameEl}
      bind:value={name}
    />
  </div>
  <div class="when">
    <div class="field">
      <label for="cp-date">{L.scheduleDate}</label>
      <input
        id="cp-date"
        type="date"
        min={minDate}
        max={maxDate}
        disabled={fixed}
        bind:value={date}
      />
    </div>
    <div class="field">
      <label for="cp-time">{L.scheduleTime}</label>
      <input id="cp-time" type="time" step="300" disabled={fixed} bind:value={time} />
    </div>
    <div class="field zone">
      <label for="cp-zone">{L.scheduleZone}</label>
      <select id="cp-zone" disabled={fixed} bind:value={zone}>
        {#each zones as z (z)}
          <option value={z}>{z.replace(/_/g, " ")}</option>
        {/each}
      </select>
    </div>
  </div>
  <p class="hint" aria-live="polite">
    {#if problem}
      <span class="bad">{problem}</span>
    {:else if at !== null}
      Starts {previewLine(at, zone, here)}.
    {/if}
    {movesText(was.moves_left ?? 0)}
    {#if was.series && !fixed}Only this one moves. The next keeps the usual day and time.{/if}
  </p>
  <div class="pair">
    <div class="field">
      <label for="cp-players">{L.schedulePlayers}</label>
      <select id="cp-players" bind:value={players}>
        {#each PLAN_PLAYERS as n (n)}<option value={n}>{n}</option>{/each}
      </select>
    </div>
    <div class="field">
      <label for="cp-length">{L.scheduleLength}</label>
      <select id="cp-length" bind:value={length}>
        {#each PLAN_LENGTHS as m (m)}<option value={m}>{lengthText(m)}</option>{/each}
      </select>
    </div>
  </div>
  <p class="hint">
    {#if players < was.players}
      People past the last seat move to the front of the waitlist.
    {:else}
      Everyone on the list keeps their place. Anyone who can’t make it can leave.
    {/if}
  </p>
  <div class="acts">
    <button
      type="submit"
      class="btn sm primary"
      disabled={busy || nothing || problem !== "" || name.trim() === ""}
      >{L.saveScheduledChanges}</button
    >
    <button type="button" class="btn sm ghost" disabled={busy} onclick={oncancel}
      >Keep it as it is</button
    >
  </div>
</form>

<style>
  .change {
    display: grid;
    gap: 14px;
    margin-bottom: 18px;
  }
  .field {
    min-width: 0;
  }
  label {
    display: block;
    margin-bottom: 6px;
    font-size: 0.8rem;
    font-weight: 600;
  }
  input,
  select {
    box-sizing: border-box;
    width: 100%;
    min-width: 0;
    height: 40px;
    margin: 0;
  }
  .when {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 1fr) minmax(0, 1.6fr);
    gap: 12px;
  }
  .pair {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 12px;
  }
  @media (max-width: 819px) {
    .when {
      grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
    }
    .when .zone {
      grid-column: 1 / -1;
    }
  }
  .hint {
    margin: 0;
    font-size: 0.85rem;
    color: var(--fg-muted);
  }
  .bad {
    color: var(--danger);
  }
  .acts {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }
</style>
