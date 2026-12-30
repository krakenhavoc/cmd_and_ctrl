// The lobby's team seating (#10197): how a team table's seat tiles show
// and group their teams before the game starts. The board reads its teams
// from the game view (teams.ts); the lobby has none, so it derives them
// from the seat, as the server will pair them.

import type { GameMeta } from "./api";
import { teamOfTableSeat } from "./teams";

/** How a team table's tiles are laid out: two teams of two, or of three. */
export type LobbyTeamLayout = "pairs" | "trios";

/** The grid a table's seat tiles use: one team per half, or per row. Undefined without teams. */
export function lobbyTeamLayout(g: {
  two_headed_giant?: boolean;
  emperor?: boolean;
}): LobbyTeamLayout | undefined {
  if (g.emperor) return "trios";
  if (g.two_headed_giant) return "pairs";
  return undefined;
}

/**
 * Whether 0-based `seat` is the viewer's team's at a team table: the
 * viewer's own seat and their teammates'. False for a spectator and at
 * any table without teams.
 */
export function onMyLobbyTeam(
  g: Pick<GameMeta, "two_headed_giant" | "emperor">,
  seat: number,
  mySeat: number | null | undefined,
): boolean {
  if (mySeat === null || mySeat === undefined || mySeat < 0) return false;
  const team = teamOfTableSeat(g, seat);
  return team !== undefined && team === teamOfTableSeat(g, mySeat);
}

/** Whether 0-based `seat` is the first of its team, after another team's seats. */
export function startsLobbyTeam(
  g: Pick<GameMeta, "two_headed_giant" | "emperor">,
  seat: number,
): boolean {
  if (seat <= 0) return false;
  const team = teamOfTableSeat(g, seat);
  return team !== undefined && team !== teamOfTableSeat(g, seat - 1);
}
