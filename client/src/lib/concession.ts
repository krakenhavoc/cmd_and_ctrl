// concession.ts: whether a concession can be taken back (#9505).
//
// The server lets the player who conceded undo it while it is still the
// newest action and they have an undo left (ADR 0060). A concession that
// ends the game is final for every player (ADR 0057 decision 5), one in a
// match is too (ADR 0222 §3), and one during the opening roll leaves nothing
// to undo (ADR 0121 §3). server/internal/ws/concession_undo_test.go holds
// the server to it.

import type { GameView, PlayerView } from "./protocol";

type Seat = Pick<PlayerView, "id" | "eliminated" | "team" | "emperor" | "star_enemies">;
type View = Pick<GameView, "teams" | "match" | "opening_roll"> & {
  state?: string;
  seats: (Seat & Pick<PlayerView, "undos_remaining">)[];
};

// goesOnWithout is the server's gameGoesOnWithoutLocked (team.go), asked
// before the player goes: more than one side is left without them. A side is
// a team, or a player without one. A Two-Headed Giant team and an emperor's
// team leave together (CR 810.8b, 809.5b), and at a Star table a player with
// both enemies out has won.
function goesOnWithout(view: View, me: Seat): boolean {
  const together = me.team !== undefined && (me.emperor === true || (view.teams?.length ?? 0) > 0);
  const left = view.seats.filter(
    (s) => !s.eliminated && s.id !== me.id && !(together && s.team === me.team),
  );
  const inGame = new Set(left.map((s) => s.id));
  if (left.some((s) => s.star_enemies?.length && !s.star_enemies.some((id) => inGame.has(id)))) {
    return false;
  }
  return new Set(left.map((s) => s.team ?? s.id)).size > 1;
}

/** Whether the viewer could undo conceding now, until somebody else acts. */
export function concessionUndoable(view: View, viewerID: string | null): boolean {
  const me = view.seats.find((s) => s.id === viewerID);
  if (!me || me.eliminated || view.state !== "active" || view.match || view.opening_roll) {
    return false;
  }
  return (me.undos_remaining ?? 0) !== 0 && goesOnWithout(view, me);
}
