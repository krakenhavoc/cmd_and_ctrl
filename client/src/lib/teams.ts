// Two-Headed Giant teams (#8521, ADR 0248).
//
// A team is two adjacent seats: the first two seats are team 1 and the
// last two team 2, as the server pairs them. The board reads the team
// from PlayerView.team; the lobby, which has no game view, derives it
// from the seat here.

import type { GameMeta, SeatInfo } from "./api";
import type { PlayerView, TableSettingsView, TeamView } from "./protocol";
import { seatColor } from "./colors";
import { formatOf } from "./formats";
import { L } from "./labels";
import type { SeatRemovalViewer } from "./seatRemoval";
import { seatName } from "./tablesPage";

/** What a team starts at unless the host sets another number (CR 103.4a, 810.4). */
export const TWO_HEADED_GIANT_LIFE = 30;

// The options that seat the table their own way. The server allows one at a
// time, in a format that seats at least four (#9355).
const TEAM_OPTIONS = [
  { key: "two_headed_giant", name: L.twoHeadedGiantSetting },
  { key: "emperor", name: L.emperorSetting },
  { key: "star", name: L.starSetting },
] as const;

export type TeamOption = (typeof TEAM_OPTIONS)[number]["key"];

/** Whether a format seats enough players for a team option. */
export function formatSeatsTeams(format: string | undefined): boolean {
  return formatOf(format).seats >= 4;
}

/**
 * Why `key` can't be turned on at a table with these settings, or null
 * when it can. One that is on can always be turned off.
 */
export function teamOptionBlocked(
  s: Pick<TableSettingsView, TeamOption | "format">,
  key: TeamOption,
): string | null {
  if (s[key]) return null;
  if (!formatSeatsTeams(s.format)) return `${formatOf(s.format).name} is for two players.`;
  const other = TEAM_OPTIONS.find((o) => o.key !== key && s[o.key]);
  return other ? `Turn off ${other.name} first.` : null;
}

/** The team of a 0-based seat at a Two-Headed Giant table. */
export function teamOfSeat(seat: number): 1 | 2 {
  return seat < 2 ? 1 : 2;
}

// Emperor teams (#8523, ADR 0250 §2): three adjacent seats, seats 1–3
// and 4–6, the middle one of each its emperor and the other two its
// generals, as the server seats them.

/** The team of a 0-based seat at an Emperor table. */
export function emperorTeamOfSeat(seat: number): 1 | 2 {
  return seat < 3 ? 1 : 2;
}

/** Whether a 0-based seat is an emperor's at an Emperor table. */
export function isEmperorSeat(seat: number): boolean {
  return seat % 3 === 1;
}

/** The team of a 0-based seat at a team table, or undefined at any other. */
export function teamOfTableSeat(
  g: { two_headed_giant?: boolean; emperor?: boolean },
  seat: number,
): number | undefined {
  if (g.emperor) return emperorTeamOfSeat(seat);
  if (g.two_headed_giant) return teamOfSeat(seat);
  return undefined;
}

/** The role label of a 0-based seat at an Emperor table, or undefined. */
export function roleOfTableSeat(g: { emperor?: boolean }, seat: number): string | undefined {
  if (!g.emperor) return undefined;
  return isEmperorSeat(seat) ? L.emperorRole : L.generalRole;
}

/**
 * Whether the viewer may swap seats at this table: POST
 * /games/{id}/seats/swap's rule, the host, the creator or an admin, at
 * an unstarted table whose seats decide who plays with or against whom:
 * Two-Headed Giant and Emperor (the teams), and Star (each seat's two
 * enemies, fixed by the seats the game starts with, ADR 0252 §2, #10195).
 */
export function canArrangeTeams(g: GameMeta, viewer: SeatRemovalViewer): boolean {
  if (g.state !== "lobby") return false;
  if (g.two_headed_giant !== true && g.emperor !== true && g.star !== true) return false;
  return viewer.isAdmin || viewer.mySeat?.is_host === true || g.is_creator === true;
}

/**
 * The seats `p` may swap with, in seat order, each named by seat, team
 * (at a team table) and who sits there. A Star table has no teams, so
 * its options are the seat and the name (#10195).
 */
export function swapOptions(g: GameMeta, p: SeatInfo): { id: string; label: string }[] {
  return [...g.players]
    .filter((o) => o.player_id !== p.player_id)
    .sort((a, b) => a.seat - b.seat)
    .map((o) => {
      const team = teamOfTableSeat(g, o.seat);
      const role = roleOfTableSeat(g, o.seat);
      const parts = [
        `Seat ${o.seat + 1}`,
        ...(team !== undefined ? [L.teamName(team)] : []),
        ...(role ? [role] : []),
        seatName(o),
      ];
      return { id: o.player_id, label: parts.join(" · ") };
    });
}

/**
 * The teammates still in the game who go out with `seat` when it loses or
 * concedes, in seat order: its teammate at a Two-Headed Giant table (CR
 * 810.8b), and an emperor's generals (CR 809.5b). A general leaves alone,
 * and so does everyone at a table without teams.
 */
export function goesOutWith(seats: readonly PlayerView[], seat: PlayerView): PlayerView[] {
  // Only an Emperor table has both teams and ranges of influence.
  if (!seat.team || (seat.range_of_influence && !seat.emperor)) return [];
  return seats
    .filter((s) => s.id !== seat.id && s.team === seat.team && !s.eliminated)
    .sort((a, b) => a.seat - b.seat);
}

/** "Bo", "Bo and Di": players in a sentence, by the names the board shows. */
export function playerNames(seats: readonly PlayerView[]): string {
  return seats.map((s) => s.display_name ?? s.name).join(" and ");
}

/** One team's entry in the command bar's shared-life readout. */
export interface TeamReadout {
  team: number;
  // The viewer's own team (#10194): it reads "Your team" and comes first,
  // as on the board's team plates. Always false for a spectator.
  mine: boolean;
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
 * GameView.teams, the viewer's team first and the rest in team order
 * (#10194, as teamPlates orders the board's plates). A spectator, or a
 * caller that names no viewer, keeps team order. Names are the ones the
 * board shows. Empty at a table without teams.
 */
export function teamReadouts(
  teams: readonly TeamView[] | undefined,
  seats: readonly PlayerView[],
  activeTeam: number | undefined,
  viewerID: string | null = null,
): TeamReadout[] {
  if (!teams?.length) return [];
  const nameOf = new Map(seats.map((s) => [s.id, s.display_name ?? s.name]));
  const myTeam = viewerID ? seats.find((s) => s.id === viewerID)?.team : undefined;
  return [...teams]
    .map((t) => ({
      team: t.team,
      mine: myTeam !== undefined && t.team === myTeam,
      names: t.players.map((id) => nameOf.get(id) ?? id.slice(0, 8)),
      life: t.life,
      poison: t.poison ?? 0,
      lost: t.lost === true,
      active: activeTeam !== undefined && t.team === activeTeam,
    }))
    .sort((a, b) => Number(b.mine) - Number(a.mine) || a.team - b.team);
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

/** Whether `seat` is the viewer's teammate: false for themselves and a spectator. */
export function isTeammate(
  seats: readonly PlayerView[],
  viewerID: string | null,
  seat: PlayerView,
): boolean {
  if (!viewerID || seat.id === viewerID || !seat.team) return false;
  return seats.find((s) => s.id === viewerID)?.team === seat.team;
}

// Range of influence on the board (#8605, ADR 0250 §7). The server sends
// each player's range as the other players within it (`in_range`, CR
// 801.2c) and the opponents they may attack (`attack_neighbours`, CR
// 809.3c); the board marks each opponent against the viewer's lists.

/** How an opponent stands to the viewer at an Emperor table. */
export type InfluenceMark = "attackable" | "in-range" | "out-of-range";

/**
 * influenceMark is the viewer's relation to `seat`: one they may attack,
 * one within their range, or one outside it. Null for the viewer's own
 * seat, a spectator, a teammate, and any table without limited ranges.
 */
export function influenceMark(
  seats: readonly PlayerView[],
  viewerID: string | null,
  seat: PlayerView,
): InfluenceMark | null {
  if (!viewerID || seat.id === viewerID || seat.eliminated) return null;
  const me = seats.find((s) => s.id === viewerID);
  if (!me?.range_of_influence) return null;
  if (me.team !== undefined && me.team === seat.team) return null;
  if (me.attack_neighbours?.includes(seat.id)) return "attackable";
  return me.in_range?.includes(seat.id) ? "in-range" : "out-of-range";
}

// Star (#8524, ADR 0252 §2): each player's enemies are the two players
// not beside them, sent as PlayerView.star_enemies; the two beside them
// are allies, who are still opponents.

/** How an opponent stands to the viewer at a Star table. */
export type StarMark = "enemy" | "ally";

/**
 * starMark is `seat`'s relation to the viewer at a Star table: one of
 * the viewer's two enemies, or an ally. An enemy who is out keeps the
 * mark, since crossing one off is progress (#10193). Null for the
 * viewer's own seat, a spectator, an ally who has left, and any other
 * table.
 */
export function starMark(
  seats: readonly PlayerView[],
  viewerID: string | null,
  seat: PlayerView,
): StarMark | null {
  if (!viewerID || seat.id === viewerID) return null;
  const me = seats.find((s) => s.id === viewerID);
  if (!me?.star_enemies?.length) return null;
  if (me.star_enemies.includes(seat.id)) return "enemy";
  return seat.eliminated ? null : "ally";
}

/**
 * The names of `seat`'s two enemies at a Star table, in seat order, by
 * the names the board shows (#10242).
 */
export function starEnemyNames(seats: readonly PlayerView[], seat: PlayerView): string[] {
  const ids = new Set(seat.star_enemies ?? []);
  return seats.filter((s) => ids.has(s.id)).map((s) => s.display_name ?? s.name);
}

/** One of a seat's two enemies at a Star table, and whether they are out. */
export interface StarEnemy {
  name: string;
  out: boolean;
}

/**
 * starEnemies is `seat`'s two enemies at a Star table, in seat order, by
 * the names the board shows, each marked once they are out: the line on
 * the viewer's own seat that says whom they must knock out (#10193, ADR
 * 0252 §2). Empty at any other table.
 */
export function starEnemies(seats: readonly PlayerView[], seat: PlayerView): StarEnemy[] {
  const ids = new Set(seat.star_enemies ?? []);
  return seats
    .filter((s) => ids.has(s.id))
    .sort((a, b) => a.seat - b.seat)
    .map((s) => ({ name: s.display_name ?? s.name, out: !!s.eliminated }));
}

/**
 * The names of the players within `seat`'s range, in seat order, by the
 * names the board shows (#10242).
 */
export function inRangeNames(seats: readonly PlayerView[], seat: PlayerView): string[] {
  const ids = new Set(seat.in_range ?? []);
  return seats.filter((s) => ids.has(s.id)).map((s) => s.display_name ?? s.name);
}

// The board's team plates (#9950): each team shown together, once, with a
// marker in the team's colour, and at a Two-Headed Giant table its shared
// life and poison (CR 810.4, 810.9, 810.10) said once for the team rather
// than once per player.

/**
 * teamColor is a team's marker colour: the seat colour of the seat that
 * leads the team, so a team's colour is always one of its own players'
 * and never the other team's (#10191). At a Two-Headed Giant table that is
 * the team's first seat (blue for team 1, orange for team 2); at an
 * Emperor table it is the team's emperor (seats 2 and 5, purple and
 * yellow), since seat 3, orange, is a team 1 general there. Never a
 * hand-picked hue (DESIGN.md, Seat colours).
 */
export function teamColor(team: number, emperorTable = false): string {
  if (emperorTable) return seatColor(team === 1 ? 1 : 4);
  return seatColor(team === 1 ? 0 : 2);
}

/**
 * seatTeamColor is the colour of `seat`'s team, read from the seat: an
 * Emperor table is the only one whose teams have ranges of influence
 * (ADR 0250). Undefined for a seat without a team.
 */
export function seatTeamColor(seat: PlayerView): string | undefined {
  return seat.team ? teamColor(seat.team, !!seat.range_of_influence) : undefined;
}

/** One team's plate on the board. */
export interface TeamPlate {
  team: number;
  // The viewer's own team: the plate reads "Your team" and sits in the
  // bottom row, beside the viewer.
  mine: boolean;
  // The team's marker colour (teamColor, #10191).
  color: string;
  // The members' names in seat order, the primary player first (CR 805.2).
  names: string[];
  // The shared totals, only where the team shares them (CR 810.4, 810.10):
  // undefined at an Emperor table, whose players keep their own (CR 809.4).
  life?: number;
  poison?: number;
  // At an Emperor table, the team's emperor and their own life: the team
  // loses when its emperor does (CR 809.5b), so that is the number that
  // decides the game (#10198).
  emperor?: { name: string; life: number };
  // At an Emperor table, the generals who are out, in seat order, faded on
  // the plate while their emperor plays on.
  generalsOut?: string[];
  lost: boolean;
  // The team whose shared turn it is (CR 805.4a).
  active: boolean;
}

/**
 * teamPlates is the board's team plates, the viewer's team first; empty
 * for a spectator and at a table without teams. A Two-Headed Giant
 * table's totals come from GameView.teams; an Emperor table, which sends
 * none, gets a plate per team from PlayerView.team, without shared totals
 * but with its emperor's life and the generals who are out (#10198).
 */
export function teamPlates(
  seats: readonly PlayerView[],
  teams: readonly TeamView[] | undefined,
  viewerID: string | null,
  activeTeam: number | undefined,
): TeamPlate[] {
  const me = viewerID ? seats.find((s) => s.id === viewerID) : undefined;
  if (!me?.team) return [];
  const shared = new Map((teams ?? []).map((t) => [t.team, t]));
  const ids = [...new Set(seats.flatMap((s) => (s.team ? [s.team] : [])))];
  return ids
    .map((team): TeamPlate => {
      const members = seats.filter((s) => s.team === team).sort((a, b) => a.seat - b.seat);
      const t = shared.get(team);
      const emperor = members.find((s) => s.emperor);
      const nameOf = (s: PlayerView) => s.display_name ?? s.name;
      return {
        team,
        mine: team === me.team,
        color: teamColor(
          team,
          members.some((s) => !!s.range_of_influence),
        ),
        names: members.map(nameOf),
        ...(t ? { life: t.life, poison: t.poison ?? 0 } : {}),
        ...(emperor
          ? {
              emperor: { name: nameOf(emperor), life: emperor.life },
              generalsOut: members.filter((s) => !s.emperor && s.eliminated).map(nameOf),
            }
          : {}),
        // An Emperor team loses when its emperor does (CR 809.5b).
        lost: t ? t.lost === true : !!emperor?.eliminated || members.every((s) => s.eliminated),
        active: activeTeam !== undefined && team === activeTeam,
      };
    })
    .sort((a, b) => Number(b.mine) - Number(a.mine) || a.team - b.team);
}

/**
 * sharesTeamLife reports whether `seat`'s life and poison are its team's
 * (a Two-Headed Giant table, CR 810.9a, 810.10a), so the board says them
 * once on the team's plate and not on the seat.
 */
export function sharesTeamLife(teams: readonly TeamView[] | undefined, seat: PlayerView): boolean {
  return !!seat.team && !!teams?.some((t) => t.team === seat.team);
}

/**
 * teamGroupLead is the lead before a team's first player in a picker row
 * (an attack or a target), so the two read as one team: "Team 2 · 24
 * life" where the team shares its life (CR 810.9: either one's loss comes
 * off that total), "Team 2" at an Emperor table. Undefined for a player
 * with no team.
 */
export function teamGroupLead(
  teams: readonly TeamView[] | undefined,
  seat: PlayerView,
): string | undefined {
  if (!seat.team) return undefined;
  const t = teams?.find((x) => x.team === seat.team);
  return t ? L.teamLifeLead(seat.team, t.life) : L.teamName(seat.team);
}

/**
 * groupByTeam orders players so each team's members sit together, in
 * team order and seat order within the team; players without a team come
 * first, in seat order. At a table without teams the order is unchanged.
 */
export function groupByTeam<T extends PlayerView>(seats: readonly T[]): readonly T[] {
  if (!seats.some((s) => s.team)) return seats;
  return [...seats].sort((a, b) => (a.team ?? 0) - (b.team ?? 0) || a.seat - b.seat);
}

/** Whether `seat` is on the viewer's team: the viewer's own seat or a teammate's (#9950). */
export function onViewersTeam(
  seats: readonly PlayerView[],
  viewerID: string | null,
  seat: PlayerView,
): boolean {
  return seat.id === viewerID ? !!seat.team : isTeammate(seats, viewerID, seat);
}

/**
 * lifeOnTeamPlate reports whether the board says `seat`'s life and poison
 * on its team's plate instead of on the seat (#9950): a Two-Headed Giant
 * table, seen by one of its players. A spectator's board draws no plates,
 * so every seat keeps its own readout there.
 */
export function lifeOnTeamPlate(
  seats: readonly PlayerView[],
  teams: readonly TeamView[] | undefined,
  viewerID: string | null,
  seat: PlayerView,
): boolean {
  const viewerOnTeam = !!viewerID && seats.some((s) => s.id === viewerID && !!s.team);
  return viewerOnTeam && sharesTeamLife(teams, seat);
}
