// commanderPortrait.ts — whose art stands in for a seat with no Discord
// picture: one of the seat's own commanders (#8855). PlayerPanel and
// SeatSummary both draw it.
import type { CardView, GameView, PlayerView } from "./protocol";

type PortraitView = Pick<GameView, "battlefield" | "stack" | "exile">;
type PortraitSeat = Pick<PlayerView, "id" | "command" | "graveyard">;

const isBackground = (c: CardView): boolean => /\bBackground\b/.test(c.type_line ?? "");

/**
 * The Scryfall id of the commander a seat is drawn as, or null when none
 * of its commanders can be seen. Only a commander the seat OWNS counts: a
 * stolen one is still its owner's face. A seat with two keeps the same one
 * wherever they are: a creature before its Background, then by instance
 * id, never by zone order, which changes as they are cast and come back.
 * An Oathbreaker deck's signature spell is flagged a commander too, and is
 * nobody's face (#8972).
 */
export function commanderPortraitID(seat: PortraitSeat, view: PortraitView): string | null {
  const zones = [seat.command, view.battlefield, view.stack, view.exile, seat.graveyard];
  const own = zones
    .flatMap((z) => z?.cards ?? [])
    .filter((c) => c.is_commander && !c.is_signature_spell && c.owner === seat.id && c.scryfall_id);
  own.sort(
    (a, b) =>
      Number(isBackground(a)) - Number(isBackground(b)) ||
      (a.instance_id < b.instance_id ? -1 : a.instance_id > b.instance_id ? 1 : 0),
  );
  return own[0]?.scryfall_id ?? null;
}
