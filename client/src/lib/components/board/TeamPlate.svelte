<script lang="ts">
  // TeamPlate — one team's plate on the board at a team table (#9950).
  // It sits where the team's players meet, in the team's colour, so the
  // table reads as two teams: "Your team" beside you, the other across
  // (CR 810.3). At a Two-Headed Giant table it says the team's shared life
  // and poison once (CR 810.4, 810.9, 810.10), which the seats no longer
  // repeat; on your own team's plate the life steppers are the sandbox's
  // manual life change, as on your seat at any other table. An Emperor
  // table's players keep their own totals (CR 809.4): its plate names the
  // team's emperor and their life, since the team loses when its emperor
  // does (CR 809.5b), and fades each general who is out (#10198).
  import { onDestroy, untrack } from "svelte";
  import { L } from "../../labels";
  import { formatLife } from "../../elimination";
  import type { TeamPlate } from "../../teams";

  const {
    plate,
    onChangeLife,
  }: {
    plate: TeamPlate;
    // Your own team's life stepper: a manual change to your life, which
    // is the team's (CR 810.9a). Absent for the other team.
    onChangeLife?: (delta: number) => void;
  } = $props();

  // The last change to the shared life, shown beside it for a moment, so
  // a hit reads once for the team rather than once on each player.
  let change = $state<{ key: number; delta: number } | null>(null);
  let lastLife: number | undefined = undefined;
  let changeTimer: ReturnType<typeof setTimeout> | null = null;
  $effect(() => {
    const life = plate.life;
    const prev = untrack(() => lastLife);
    lastLife = life;
    if (life === undefined || prev === undefined || life === prev) return;
    change = { key: (untrack(() => change?.key) ?? 0) + 1, delta: life - prev };
    if (changeTimer) clearTimeout(changeTimer);
    changeTimer = setTimeout(() => {
      change = null;
      changeTimer = null;
    }, 2400);
  });
  onDestroy(() => {
    if (changeTimer) clearTimeout(changeTimer);
  });

  const name = $derived(plate.mine ? L.yourTeam : L.teamName(plate.team));
  const title = $derived(
    `${plate.mine ? `${L.teamName(plate.team)}, your team` : L.teamName(plate.team)}: ${plate.names.join(" & ")}` +
      (plate.life !== undefined ? " · one shared life total and poison count" : "") +
      (plate.emperor
        ? ` · emperor ${plate.emperor.name} on ${plate.emperor.life} life; the team loses if they lose`
        : "") +
      (plate.generalsOut?.length ? ` · out: ${plate.generalsOut.join(", ")}` : "") +
      (plate.active ? " · their turn" : ""),
  );
</script>

<div
  class="team-plate"
  class:mine={plate.mine}
  class:active={plate.active}
  class:lost={plate.lost}
  role="group"
  aria-label={L.teamPlate(plate.team)}
  aria-current={plate.active ? "true" : undefined}
  data-team={plate.team}
  data-mine={plate.mine ? "" : undefined}
  data-testid="team-plate"
  data-dice-avoid
  {title}
  style:--team-color={plate.color}
>
  <span class="name">{name}</span>
  {#if plate.emperor && !plate.lost}
    <span class="emperor" data-emperor>{L.emperorOnPlate(plate.emperor.name)}</span>
    <span
      class="value life"
      class:below={plate.emperor.life <= 0}
      aria-label={`emperor's life ${plate.emperor.life}`}>{formatLife(plate.emperor.life)}</span
    >
    {#each plate.generalsOut ?? [] as general (general)}
      <span class="general-out" data-general-out title={`${general} is out`}>{general}</span>
    {/each}
  {/if}
  {#if plate.lost}
    <span class="value">{L.teamLost}</span>
    {#if plate.life !== undefined}
      <!-- #10167: the shared total the team ended on, negative included. -->
      <span class="final-life" class:below={plate.life < 0} data-final-life={plate.life}
        >{formatLife(plate.life)}</span
      >
    {/if}
  {:else if plate.life !== undefined}
    {#if onChangeLife}
      <button
        type="button"
        class="step"
        title="-1 life for your team"
        aria-label="lose 1 life"
        onclick={() => onChangeLife(-1)}>−</button
      >
    {/if}
    <span class="value life" aria-label={`${plate.life} shared life`}>{plate.life}</span>
    {#if onChangeLife}
      <button
        type="button"
        class="step"
        title="+1 life for your team"
        aria-label="gain 1 life"
        onclick={() => onChangeLife(1)}>+</button
      >
    {/if}
    {#if change}
      {#key change.key}
        <span class="change" class:gain={change.delta > 0} aria-hidden="true" data-life-change
          >{change.delta > 0 ? `+${change.delta}` : `−${-change.delta}`}</span
        >
      {/key}
    {/if}
    {#if (plate.poison ?? 0) > 0}
      <span class="poison" aria-label={`${plate.poison} shared poison`}
        ><span aria-hidden="true">☠</span>{plate.poison}</span
      >
    {/if}
  {/if}
</div>

<style>
  .final-life {
    color: var(--fg-muted);
    font-variant-numeric: tabular-nums;
  }
  .final-life.below {
    color: var(--danger);
  }
  .team-plate {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 2px 10px;
    border: 1px solid color-mix(in srgb, var(--team-color) 55%, transparent);
    border-radius: 999px;
    background: color-mix(in srgb, var(--team-color) 14%, var(--surface-raised, var(--surface)));
    color: var(--fg);
    font-family: var(--font-mono);
    font-size: 12px;
    font-variant-numeric: tabular-nums;
    white-space: nowrap;
    box-shadow: 0 1px 4px rgba(0, 0, 0, 0.35);
  }
  .team-plate.active {
    /* Gold marks whose turn it is (DESIGN.md §1). */
    box-shadow:
      0 0 0 1px var(--priority, var(--accent)),
      0 1px 4px rgba(0, 0, 0, 0.35);
  }
  .name {
    color: var(--team-color);
    text-transform: uppercase;
    letter-spacing: 0.04em;
    font-weight: 600;
  }
  .value.life {
    font-size: 14px;
    font-weight: 600;
  }
  .poison {
    color: var(--fg-muted);
  }
  .emperor {
    color: var(--fg-muted);
  }
  .value.life.below {
    color: var(--danger);
  }
  .general-out {
    color: var(--fg-muted);
    text-decoration: line-through;
  }
  .change {
    color: var(--danger);
    font-weight: 600;
  }
  .change.gain {
    /* The seat popup's heal green (PlayerIdentity .dmg-popup). */
    color: #7aff9a;
  }
  .team-plate.lost .value {
    color: var(--fg-muted);
    text-decoration: line-through;
  }
  .step {
    min-width: 20px;
    height: 20px;
    padding: 0;
    border: 1px solid var(--border-strong);
    border-radius: 999px;
    background: transparent;
    color: var(--fg-muted);
    font: inherit;
    line-height: 1;
    cursor: pointer;
  }
  .step:hover {
    color: var(--fg);
    background: var(--surface-hover);
  }
  .step:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: 1px;
  }
</style>
