// teamView: a four-seat table on the first seat's turn, as a Two-Headed
// Giant, an Emperor or a free-for-all table sends it. Two-Headed Giant
// alone sends `turn.active_team` (ADR 0248 §8).

import type { GameView, PlayerView, TurnView } from "../protocol";
import { dockTestView } from "./dockView";

export function teamView(
  kind: "2hg" | "emperor" | "ffa",
  turn: Partial<TurnView> = {},
  over: Partial<GameView> = {},
): GameView {
  const base = dockTestView();
  const seats = ["Ann", "Ben", "Cy", "Dee"].map(
    (name, seat): PlayerView => ({
      ...base.seats[0],
      id: name.toLowerCase(),
      name,
      seat,
      ...(kind === "ffa" ? {} : { team: seat < 2 ? 1 : 2 }),
    }),
  );
  return {
    ...base,
    seats,
    turn: { ...base.turn, ...(kind === "2hg" ? { active_team: 1 } : {}), ...turn },
    ...over,
  };
}
