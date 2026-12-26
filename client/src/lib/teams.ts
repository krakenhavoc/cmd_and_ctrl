// Two-Headed Giant teams (#8521, ADR 0248).
//
// A team is two adjacent seats: the first two seats are team 1 and the
// last two team 2, as the server pairs them. The board reads the team
// from PlayerView.team; the lobby, which has no game view, derives it
// from the seat here.

import type { GameMeta, SeatInfo } from "./api";
import type { PlayerView, TeamView } from "./protocol";
import { L } from "./labels";
import type { SeatRemovalViewer } from "./seatRemoval";
import { seatName } from "./tablesPage";

/** The team of a 0-based seat at a Two-Headed Giant table. */
export function teamOfSeat(seat: number): 1 | 2 {
  return seat < 2 ? 1 : 2;
}

/**
 * Whether the viewer may swap seats at this table: POST
 * /games/{id}/seats/swap's rule, the host, the creator or an admin, at
 * an unstarted Two-Headed Giant table.
 */
export function canArrangeTeams(g: GameMeta, viewer: SeatRemovalViewer): boolean {
  if (g.state !== "lobby" || g.two_headed_giant !== true) return false;
  return viewer.isAdmin || viewer.mySeat?.is_host === true || g.is_creator === true;
}

/** The seats `p` may swap with, in seat order, each named by seat, team and who sits there. */
export function swapOptions(g: GameMeta, p: SeatInfo): { id: string; label: string }[] {
  return [...g.players]
    .filter((o) => o.player_id !== p.player_id)
    .sort((a, b) => a.seat - b.seat)
    .map((o) => ({
      id: o.player_id,
      label: `Seat ${o.seat + 1} · ${L.teamName(teamOfSeat(o.seat))} · ${seatName(o)}`,
    }));
}

/** One team's entry in the command bar's shared-life readout. */
export interface TeamReadout {
  team: number;
  // The members' names in seat order, the primary player first (CR 805.2).
  names: string[];
  life: number;
  poison: number;
  lost: boolean;
  // The team whose shared turn it is (CR 805.4a).
  active: boolean;
}

/**
 * The shared life readout, once per team (CR 810.4, 810.10), from
 * GameView.teams. Empty at a table without teams.
 */
export function teamReadouts(
  teams: readonly TeamView[] | undefined,
  seats: readonly PlayerView[],
  activeTeam: number | undefined,
): TeamReadout[] {
  if (!teams?.length) return [];
  const nameOf = new Map(seats.map((s) => [s.id, s.name]));
  return [...teams]
    .sort((a, b) => a.team - b.team)
    .map((t) => ({
      team: t.team,
      names: t.players.map((id) => nameOf.get(id) ?? id.slice(0, 8)),
      life: t.life,
      poison: t.poison ?? 0,
      lost: t.lost === true,
      active: activeTeam !== undefined && t.team === activeTeam,
    }));
}

/**
 * The seats of the active team, in seat order, under shared team turns
 * (CR 805.4a: both teammates are active players). Empty when the turn
 * names no team.
 */
export function activeTeamSeats(
  activeTeam: number | undefined,
  seats: readonly PlayerView[],
): PlayerView[] {
  if (!activeTeam) return [];
  return seats.filter((s) => s.team === activeTeam).sort((a, b) => a.seat - b.seat);
}
