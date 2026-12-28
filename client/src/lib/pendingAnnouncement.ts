// pendingAnnouncement.ts: does what the player is part-way through still
// stand? (#9500, #9503)
//
// A cast or activation is announced in the client, over several prompts, and
// the board holds a copy of the card and of every pick until the last one
// sends it. The table goes on meanwhile: the card can be cast from another
// tab, a picked target can die, its player can concede. `judge` compares what
// is held with each new frame, for every kind of prompt at once.
//
// It only ever says "gone" of something it saw in one place that is now
// plainly somewhere else. What it can't be sure of it keeps, and the server
// judges: a card it never saw, one missing from a pile the viewer can't see
// all of, a permanent that phased out or changed controller.

import { phasedOutCards } from "./phasedOut";
import type { CardView, GameView, PlayerView, ZoneView } from "./protocol";
import { withoutGone, type TargetingState } from "./targeting";

/** Where an object was seen, and what it was called. */
export interface Place {
  zone: string;
  /** The seat whose hand, graveyard, library or command zone it is. */
  seat?: string;
  name: string;
}
export type Places = Map<string, Place>;

/** What the board holds open. */
export interface Announcement {
  /** The card being cast, or the object whose ability or action it is. */
  source: string;
  /** The answers so far (choices, cost picks), in whatever shape. Every
   *  string in them that is a card's or a seat's id is a pick. */
  answers: unknown;
  targeting?: TargetingState;
  /** Cards an open prompt offers from a list of its own. */
  offered?: readonly string[];
}

export type Verdict =
  /** Still good. `gone` is what `offered` no longer has. */
  | { kind: "keep"; gone: ReadonlySet<string> }
  /** The source has left the place it was announced from. */
  | { kind: "moved"; from: Place }
  /** A cost pick or a chosen player is gone, so this can't be paid. */
  | { kind: "pickGone"; name: string }
  /** Some targets are gone; `state` is the prompt without them. */
  | { kind: "targetsGone"; state: TargetingState; names: string[] };

const UNNAMED = "a card";
const STACK_NAMES = { spell: "that spell", activated: "that ability", triggered: "that ability" };

interface Pile {
  zone: string;
  seat?: string;
  cards: readonly CardView[];
  /** The viewer sees every card in it, so a missing one has left. */
  whole: boolean;
}

function piles(view: GameView): Pile[] {
  const pile = (zone: string, z: ZoneView | undefined, seat?: string): Pile => {
    const cards = z?.cards ?? [];
    return { zone, seat, cards, whole: !!z && cards.length >= (z.count ?? 0) };
  };
  return [
    // Phasing is not a move (CR 702.26d).
    {
      ...pile("battlefield", view.battlefield),
      cards: [...(view.battlefield?.cards ?? []), ...phasedOutCards(view)],
    },
    pile("stack", view.stack),
    pile("exile", view.exile),
    ...view.seats.flatMap((s) => [
      pile("hand", s.hand, s.id),
      pile("graveyard", s.graveyard, s.id),
      pile("command", s.command, s.id),
      pile("library", s.library, s.id),
      { zone: "outside", seat: s.id, cards: s.sideboard ?? [], whole: false },
    ]),
  ];
}

interface Index {
  places: Places;
  whole: Set<string>;
}

const pileKey = (p: { zone: string; seat?: string }): string => `${p.zone}:${p.seat ?? ""}`;

function indexOf(view: GameView): Index {
  const places: Places = new Map();
  const whole = new Set<string>();
  for (const p of piles(view)) {
    if (p.whole) whole.add(pileKey(p));
    for (const c of p.cards) {
      places.set(c.instance_id, { zone: p.zone, seat: p.seat, name: c.name || UNNAMED });
    }
  }
  // An ability or a copied spell on the stack is no card, but it can be a target.
  for (const item of view.stack_items ?? []) {
    if (!places.has(item.id)) places.set(item.id, { zone: "stack", name: STACK_NAMES[item.kind] });
  }
  return { places, whole };
}

/** placeOf is where an object is on this frame, or null when it isn't seen. */
export function placeOf(view: GameView, id: string): Place | null {
  return indexOf(view).places.get(id) ?? null;
}

/** Asks the board where an object is now. A cost sheet's PickDropNote uses it
 *  to tell a pick that has gone from a list that is about something else. */
export const PLACE_OF = Symbol("placeOf");
export type PlaceOf = (id: string) => Place | null;

export function samePlace(a: Place | null | undefined, b: Place | null | undefined): boolean {
  return !!a && !!b && pileKey(a) === pileKey(b);
}

/** withoutLeftPlayers is the card with nobody who has left the game among the
 *  players its costs offer: an opponent to gift to, a player to assist. */
export function withoutLeftPlayers(card: CardView, seats: readonly PlayerView[]): CardView {
  const left = new Set(seats.filter((s) => s.eliminated === true).map((s) => s.id));
  if (left.size === 0) return card;
  const stay = (ids: string[]): string[] => ids.filter((id) => !left.has(id));
  const offers = <T extends { opponent_options?: string[] }>(list: T[] | undefined) =>
    list?.map((o) =>
      o.opponent_options ? { ...o, opponent_options: stay(o.opponent_options) } : o,
    );
  return {
    ...card,
    alternative_costs: offers(card.alternative_costs),
    optional_costs: offers(card.optional_costs),
    splice_offers: offers(card.splice_offers),
    assist: card.assist && { ...card.assist, players: stay(card.assist.players) },
  };
}

function hasLeft(now: Index, id: string, from: Place | undefined): boolean {
  if (!from) return false;
  const at = now.places.get(id);
  return at ? pileKey(at) !== pileKey(from) : now.whole.has(pileKey(from));
}

function stringsIn(value: unknown, out: Set<string> = new Set()): Set<string> {
  if (typeof value === "string") out.add(value);
  else if (value && typeof value === "object") {
    for (const v of Object.values(value)) stringsIn(v, out);
  }
  return out;
}

function targetIDs(t: TargetingState | undefined): string[] {
  if (!t) return [];
  return [
    ...t.steps.flatMap((s) => [...(s.legal?.cards ?? [])]),
    ...[...t.done, ...t.picked].filter((p) => p.kind === "card").map((p) => p.id),
  ];
}

/**
 * judge holds an announcement up to the frame. `seen` is where each object in
 * it was when it was first part of it; judge adds what is new to it, so the
 * caller keeps one map for as long as the announcement is open.
 */
export function judge(a: Announcement, seen: Places, view: GameView): Verdict {
  const now = indexOf(view);
  const cardGone = (id: string): boolean => hasLeft(now, id, seen.get(id));
  const left = new Map(view.seats.filter((s) => s.eliminated === true).map((s) => [s.id, s]));
  const gone = (id: string): boolean => left.has(id) || cardGone(id);
  const nameOf = (id: string): string => {
    const seat = left.get(id);
    return seat ? seat.display_name || seat.name : (seen.get(id)?.name ?? UNNAMED);
  };

  if (cardGone(a.source)) return { kind: "moved", from: seen.get(a.source)! };
  const answers = [...stringsIn(a.answers)];
  const lost = answers.find(gone);
  if (lost !== undefined) return { kind: "pickGone", name: nameOf(lost) };

  const offered = a.offered ?? [];
  const pruned = a.targeting ? withoutGone(a.targeting, gone) : null;
  for (const id of [a.source, ...answers, ...offered, ...targetIDs(a.targeting)]) {
    const at = now.places.get(id);
    if (at && !seen.has(id)) seen.set(id, at);
  }
  if (!pruned) return { kind: "keep", gone: new Set(offered.filter(cardGone)) };
  const names = [...new Set(pruned.lost.map((p) => nameOf(p.id)))];
  const state = names.length > 0 ? { ...pruned.state, dropped: names } : pruned.state;
  return { kind: "targetsGone", state, names };
}
