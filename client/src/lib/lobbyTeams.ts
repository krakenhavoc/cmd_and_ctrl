// The lobby's team seating (#10197): how a team table's seat tiles show
// and group their teams before the game starts. The board reads its teams
// from the game view (teams.ts); the lobby has none, so it derives them
// from the seat, as the server will pair them.

import type { GameMeta, SeatInfo } from "./api";
import { L } from "./labels";
import { seatName } from "./tablesPage";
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

// A Star table's lobby (#10195, ADR 0252 §2): the seats the game starts
// with fix each player's two enemies for the whole game, seat `s`'s being
// seats s+2 and s+3 around five (the server's StarEnemySeats). The lobby
// says so before the start, while the host can still swap seats.

/** The seats at a Star table. */
export const STAR_SEATS = 5;

/** The two 0-based seats whose players will be `seat`'s enemies at a Star table. */
export function starEnemySeatsOf(seat: number): [number, number] {
  return [(seat + 2) % STAR_SEATS, (seat + 3) % STAR_SEATS];
}

/** What a Star table's lobby tile says about enemies. */
export interface LobbyStarSeat {
  // How the seat stands to the viewer once the game starts; undefined for
  // the viewer's own seat and for a viewer with no seat.
  mark?: "enemy" | "ally";
  // The line under the name: on the viewer's own tile "Your enemies: …",
  // and on every tile for a viewer with no seat (an admin or the creator
  // arranging the table), "Enemies: …".
  enemies?: string;
}

/**
 * lobbyStarSeat is what tile `seat` of a Star lobby says about enemies:
 * each enemy named by who sits there, or by seat while it is open.
 * Undefined at any other table.
 */
export function lobbyStarSeat(
  g: Pick<GameMeta, "star">,
  slots: readonly (SeatInfo | null)[],
  seat: number,
  mySeat: number | null | undefined,
): LobbyStarSeat | undefined {
  if (g.star !== true || seat < 0 || seat >= STAR_SEATS) return undefined;
  const name = (s: number) => {
    const p = slots[s];
    return p ? seatName(p) : `seat ${s + 1}`;
  };
  const names = starEnemySeatsOf(seat).map(name).join(" and ");
  const seated = mySeat !== null && mySeat !== undefined && mySeat >= 0 && mySeat < STAR_SEATS;
  if (!seated) return { enemies: L.starSeatEnemies(names) };
  if (seat === mySeat) return { enemies: L.yourStarEnemies(names) };
  return { mark: starEnemySeatsOf(mySeat).includes(seat) ? "enemy" : "ally" };
}
