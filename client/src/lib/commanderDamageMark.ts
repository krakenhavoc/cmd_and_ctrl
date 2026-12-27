// commanderDamageMark.ts — the seat badge that says one commander is
// halfway to killing a player (CR 903.10a). The full count was only in the
// commander's hover panel, so a player could reach 21 unnoticed.
import { findCard } from "./contextMenu.logic";
import type { PlayerKeywordBadge } from "./playerKeywordBadges";
import type { GameView, PlayerView } from "./protocol";

type MarkSeat = Pick<PlayerView, "commander_damage" | "eliminated">;

const DEFAULT_LIMIT = 21;

/**
 * The commander-damage badge for one seat, or none. It appears once a
 * single commander has dealt at least half of the table's limit (11 of
 * 21), and shows the worst one: damage from different commanders never
 * adds up. The tooltip names every commander past the mark.
 */
export function commanderDamageBadges(seat: MarkSeat, view: GameView): PlayerKeywordBadge[] {
  if (seat.eliminated) return [];
  const limit = view.settings?.commander_damage ?? DEFAULT_LIMIT;
  const past = Object.entries(seat.commander_damage ?? {})
    .filter(([, n]) => n > 0 && n * 2 >= limit)
    .sort(([a, x], [b, y]) => y - x || (a < b ? -1 : 1));
  if (past.length === 0) return [];
  // A commander in a hidden zone has no name to show this viewer.
  const lines = past.map(([id, n]) => `${n} from ${findCard(view, id)?.name || "a commander"}`);
  return [
    {
      key: "commander-damage",
      short: `CMD ${past[0][1]}/${limit}`,
      title: `Commander damage: ${lines.join(", ")}. ${limit} from one commander loses the game.`,
      kind: "warning",
    },
  ];
}
