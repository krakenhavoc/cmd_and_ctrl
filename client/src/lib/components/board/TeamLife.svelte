<script lang="ts">
  // TeamLife — a Two-Headed Giant table's shared life totals in the
  // command bar, once per team (#8521, ADR 0248 §6; CR 810.4, 810.10).
  // Public: every seat and spectator sees it. The team whose shared turn
  // it is (CR 805.4a) is marked. Nothing is drawn at a table without
  // teams, which sends no GameView.teams. The viewer's team reads "Your
  // team" and comes first, and each team wears its colour, as on the
  // board's team plates (#10194).
  import { L } from "../../labels";
  import { formatLife } from "../../elimination";
  import type { PlayerView, TeamView } from "../../protocol";
  import { teamColor, teamReadouts } from "../../teams";

  const {
    teams,
    seats,
    activeTeam,
    viewerID = null,
  }: {
    teams: TeamView[];
    seats: PlayerView[];
    activeTeam?: number;
    viewerID?: string | null;
  } = $props();

  const rows = $derived(teamReadouts(teams, seats, activeTeam, viewerID));
</script>

<span class="team-life" role="group" aria-label={L.teamLife} data-testid="team-life">
  {#each rows as t (t.team)}
    <span
      class="team"
      class:active={t.active}
      class:lost={t.lost}
      class:mine={t.mine}
      data-team={t.team}
      data-mine={t.mine ? "" : undefined}
      aria-current={t.active ? "true" : undefined}
      title={`${t.mine ? `${L.teamName(t.team)}, your team` : L.teamName(t.team)}: ${t.names.join(" & ")}${t.active ? " — their turn" : ""}`}
      style:--team-color={teamColor(t.team)}
    >
      <span class="dot" aria-hidden="true"></span>
      <span class="name">{t.mine ? L.yourTeam : L.teamName(t.team)}</span>
      {#if t.lost}
        <span class="value">{L.teamLost}</span>
        <!-- #10167: the shared total the team ended on, negative included. -->
        <span class="final-life" class:below={t.life < 0} data-final-life={t.life}
          >{formatLife(t.life)}</span
        >
      {:else}
        <span class="value" aria-label={`${t.life} shared life`}>{t.life}</span>
        {#if t.poison > 0}
          <span class="poison" aria-label={`${t.poison} poison`}
            ><span aria-hidden="true">☠</span>{t.poison}</span
          >
        {/if}
      {/if}
    </span>
  {/each}
</span>

<style>
  .final-life {
    color: var(--fg-muted);
    font-variant-numeric: tabular-nums;
  }
  .final-life.below {
    color: var(--danger);
  }
  .team-life {
    display: inline-flex;
    align-items: baseline;
    gap: 4px;
    padding: 3px 4px;
    border: 1px solid var(--border-strong);
    border-radius: 999px;
    background: var(--surface-raised, var(--surface));
    font-family: var(--font-mono);
    font-size: 12px;
    font-variant-numeric: tabular-nums;
    white-space: nowrap;
  }
  .team {
    display: inline-flex;
    align-items: baseline;
    gap: 6px;
    padding: 0 6px;
    border-radius: 999px;
  }
  .team.active {
    box-shadow: inset 0 0 0 1px var(--accent);
  }
  .dot {
    align-self: center;
    width: 7px;
    height: 7px;
    border-radius: 50%;
    background: var(--team-color);
  }
  .name {
    color: var(--fg-muted);
    text-transform: uppercase;
    letter-spacing: 0.04em;
  }
  .team.mine .name {
    color: var(--fg);
  }
  .value {
    color: var(--fg);
  }
  .poison {
    color: var(--fg-muted);
  }
  .team.lost .value {
    color: var(--fg-muted);
    text-decoration: line-through;
  }
</style>
