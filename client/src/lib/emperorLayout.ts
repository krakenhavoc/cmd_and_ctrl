// emperorLayout.ts: an Emperor table's layout (CR 809.6, ADR 0250 §12,
// #9491). Two teams of three is the variant as printed (CR 809.1) and the
// only layout a standard table may have. A Casual table may pick larger
// teams or a third team, up to ten seats in all, which is what the
// server builds (game.EmperorMaxSeats) and what the board draws.

/** The players on each team the server builds: a team needs a middle seat and a general on each side. */
export const EMPEROR_TEAM_SIZES: readonly number[] = [3, 4, 5];
/** The number of teams the server builds. */
export const EMPEROR_TEAM_COUNTS: readonly number[] = [2, 3];
/** The default layout, CR 809.1's two teams of three. */
export const EMPEROR_DEFAULT_TEAM_SIZE = 3;
export const EMPEROR_DEFAULT_TEAMS = 2;
/** The most seats an Emperor table has (game.EmperorMaxSeats). */
export const EMPEROR_MAX_SEATS = 10;

/** emperorLayoutFits is whether the server builds teams of `size`, `teams` of them. */
export function emperorLayoutFits(size: number, teams: number): boolean {
  return (
    EMPEROR_TEAM_SIZES.includes(size) &&
    EMPEROR_TEAM_COUNTS.includes(teams) &&
    size * teams <= EMPEROR_MAX_SEATS
  );
}

/** isDefaultEmperorLayout is whether a layout is two teams of three. */
export function isDefaultEmperorLayout(size: number, teams: number): boolean {
  return size === EMPEROR_DEFAULT_TEAM_SIZE && teams === EMPEROR_DEFAULT_TEAMS;
}

/**
 * fitEmperorTeams is the team count kept when the team size changes: the
 * one asked for if it still fits, otherwise the most that does.
 */
export function fitEmperorTeams(size: number, teams: number): number {
  if (emperorLayoutFits(size, teams)) return teams;
  const fits = EMPEROR_TEAM_COUNTS.filter((n) => emperorLayoutFits(size, n));
  return fits.length > 0 ? fits[fits.length - 1] : EMPEROR_DEFAULT_TEAMS;
}

const WORDS = ["", "one", "two", "three", "four", "five"];

/** emperorLayoutSummary reads a layout out: "eight seats, two teams of four". */
export function emperorLayoutSummary(size: number, teams: number): string {
  const seats = size * teams;
  const seatWord = seats === 10 ? "ten" : seats === 9 ? "nine" : seats === 8 ? "eight" : "six";
  return `${seatWord} seats, ${WORDS[teams] ?? teams} teams of ${WORDS[size] ?? size}`;
}
