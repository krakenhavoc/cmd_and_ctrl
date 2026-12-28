// ADR 0107 §6 (#1860): the caption under each candidate of a
// "choose_source" prompt — "a source of your choice" (CR 609.7a).
//
// The candidates come from several zones at once: permanents, spells on
// the stack, face-up objects in a command zone (an emblem and the cards
// kept beside it included), and cards in a graveyard or exile that
// something on the stack (or a waiting effect) still refers to. A token
// that has ceased to exist is one too, and is in no zone (#9707). The card
// face alone does not say which, nor whose it is, and both decide the
// choice: a Lightning Bolt on the stack is about to deal its damage, a
// creature in a graveyard is the source of the trigger that
// will. So each card gets "<controller>'s · <where>".

import type { CardView, GameView } from "./protocol";

function inZone(cards: CardView[] | undefined, id: string): boolean {
  return (cards ?? []).some((c) => c.instance_id === id);
}

// besideCommandZone finds the command-zone objects that are in no
// ZoneView: the seats' emblems, conspiracies, vanguards and ranks, the
// archenemy's schemes and the face-up planes.
function besideCommandZone(snap: GameView, id: string): boolean {
  return (
    inZone(snap.archenemy?.schemes, id) ||
    inZone(snap.planechase?.face_up, id) ||
    (snap.seats ?? []).some(
      (seat) =>
        (seat.emblems ?? []).some((e) => e.instance_id === id) ||
        inZone(seat.conspiracies, id) ||
        seat.vanguard?.card.instance_id === id ||
        seat.rank?.instance_id === id,
    )
  );
}

// damageSourceWhere names the zone the card is in, as a phrase.
export function damageSourceWhere(snap: GameView, id: string): string {
  if (inZone(snap.battlefield?.cards, id)) return "on the battlefield";
  if (inZone(snap.stack?.cards, id)) return "on the stack";
  if (inZone(snap.exile?.cards, id)) return "in exile";
  for (const seat of snap.seats ?? []) {
    if (inZone(seat.command?.cards, id)) return "in the command zone";
    if (inZone(seat.graveyard?.cards, id)) return "in a graveyard";
  }
  if (besideCommandZone(snap, id)) return "in the command zone";
  return "";
}

// damageSourceCaption is the full caption: whose, and where. The viewer's
// own sources say "Yours", so a seat can see at a glance which candidates
// are threats.
export function damageSourceCaption(
  snap: GameView,
  card: CardView,
  viewerID: string | null,
): string {
  let whose = "";
  if (card.controller) {
    if (viewerID && card.controller === viewerID) {
      whose = "Yours";
    } else {
      const seat = (snap.seats ?? []).find((s) => s.id === card.controller);
      whose = seat ? `${seat.name}'s` : "";
    }
  }
  // A candidate in no zone was a permanent that has gone.
  const where = damageSourceWhere(snap, card.instance_id) || "no longer on the battlefield";
  return [whose, where].filter(Boolean).join(" · ");
}

// permanentWhoseCaption is the short "whose is this?" line under a
// battlefield candidate in a card-set pick that spans several seats —
// Peregrine Drake's "untap up to five lands" lists every tapped land at
// the table, and a grid of identical Forests does not say which are the
// viewer's (#1960). Empty for a card that is not on the battlefield, so
// a hand or graveyard pick keeps its plain face.
export function permanentWhoseCaption(
  snap: GameView,
  card: CardView,
  viewerID: string | null,
): string {
  if (!inZone(snap.battlefield?.cards, card.instance_id) || !card.controller) return "";
  if (viewerID && card.controller === viewerID) return "Yours";
  const seat = (snap.seats ?? []).find((s) => s.id === card.controller);
  return seat ? `${seat.name}'s` : "";
}
