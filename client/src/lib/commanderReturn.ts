import { nameList } from "./openingRoll";
import type { CardView, GameView } from "./protocol";

// commanderReturn.ts — ADR 0115 PR 5: the two small facts the
// commander_return prompt needs from a view. The card the question is
// about, wherever it sits (a graveyard or exile for CR 903.9a, the
// battlefield or the stack for a CR 903.9b replacement), and the line
// the seats that are NOT deciding read while it is open.

type Zones = Pick<GameView, "battlefield" | "exile" | "seats" | "stack_items">;

/**
 * findCardView looks a card up across the public zones a commander can
 * be asked about. A card the viewer may not see arrives with an empty
 * name; the caller decides what to do with that.
 */
export function findCardView(view: Partial<Zones>, id: string | undefined): CardView | null {
  if (!id) return null;
  const seek = (cards: CardView[] | undefined): CardView | null =>
    cards?.find((c) => c.instance_id === id) ?? null;
  const found = seek(view.battlefield?.cards) ?? seek(view.exile?.cards);
  if (found) return found;
  for (const s of view.seats ?? []) {
    const hit = seek(s.graveyard?.cards) ?? seek(s.command?.cards) ?? seek(s.hand?.cards);
    if (hit) return hit;
  }
  return null;
}

/**
 * commanderReturnWaiting is the line the table reads while an owner
 * decides whether a card goes to the command zone (CR 903.9a): "Alice is
 * deciding about Will Kenrith", or "" when no commander_return prompt is
 * open. It names the card, which is public where it waits (a graveyard or
 * exile), so the line fits a Commander, an Oathbreaker and a signature
 * spell alike (#10243); a card the viewer can't find reads "a card going
 * to the command zone". Owners are named as the board names them. Public
 * state only: the chooser of each open prompt is on every seat's view.
 * The deciding seat reads the prompt itself in the dock, which hides this
 * line.
 */
export function commanderReturnWaiting(
  view: (Pick<GameView, "pending_choices" | "seats"> & Partial<Zones>) | null | undefined,
): string {
  const names: string[] = [];
  const cards: string[] = [];
  let asked = 0;
  let unseen = false;
  for (const c of view?.pending_choices ?? []) {
    if (c.kind !== "commander_return") continue;
    const seat = view?.seats?.find((s) => s.id === c.chooser);
    const name = seat ? (seat.display_name ?? seat.name) : undefined;
    if (!name) continue;
    if (!names.includes(name)) names.push(name);
    asked++;
    const card = findCardView(view ?? {}, c.source)?.name;
    if (!card) unseen = true;
    else if (!cards.includes(card)) cards.push(card);
  }
  if (names.length === 0) return "";
  const about = !unseen
    ? nameList(cards)
    : asked > 1
      ? "cards going to the command zone"
      : "a card going to the command zone";
  return `${nameList(names)} ${names.length === 1 ? "is" : "are"} deciding about ${about}`;
}
