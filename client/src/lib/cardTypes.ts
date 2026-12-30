// Card type predicates and battlefield bucketing for the per-type
// player panel layout. The server sends one Battlefield zone per
// game with every permanent in a single Cards[] slice; the client
// splits that visually into one group per permanent type (#4087):
// CREATURES, LANDS, PLANESWALKERS, BATTLES, ARTIFACTS and ENCHANTMENTS,
// plus an OTHER group for a card whose type line names none of them.
//
// Predicates match Scryfall's printed type-line text. They're case-
// insensitive and use word boundaries so "Saga — Enchantment" doesn't
// false-match on "Sage" and "Forestland" doesn't false-match the bare
// /\bland\b/. Cards without a type_line (placeholder / unresolved
// demo cards) fall through every predicate as false.

import { type Writable } from "svelte/store";
import { guardedWritable } from "./guardedStore";
import type { CardView, PlayerView } from "./protocol";

export function isCreature(c: CardView): boolean {
  return !!c.type_line && /\bcreature\b/i.test(c.type_line);
}

export function isLand(c: CardView): boolean {
  return !!c.type_line && /\bland\b/i.test(c.type_line);
}

export function isArtifact(c: CardView): boolean {
  return !!c.type_line && /\bartifact\b/i.test(c.type_line);
}

export function isEnchantment(c: CardView): boolean {
  return !!c.type_line && /\benchantment\b/i.test(c.type_line);
}

export function isPlaneswalker(c: CardView): boolean {
  return !!c.type_line && /\bplaneswalker\b/i.test(c.type_line);
}

export function isBattle(c: CardView): boolean {
  return !!c.type_line && /\bbattle\b/i.test(c.type_line);
}

// BattlefieldBucket names the per-player visual group a card lands in.
// "other" holds a permanent whose type line names none of the six (a
// card with no type line at all, a placeholder), so it is still drawn
// somewhere rather than dropped.
export type BattlefieldBucket =
  | "creature"
  | "land"
  | "planeswalker"
  | "battle"
  | "artifact"
  | "enchantment"
  | "other";

// bucketForBattlefield maps a card to its visual group. A permanent
// lands in EXACTLY ONE group, the first that applies, because real
// Magic cards mix types and drawing one in two groups would double it:
//
//   creature > planeswalker > battle > land > artifact > enchantment
//
//   - Creature first: an Artifact Creature (Solemn Simulacrum), an
//     Enchantment Creature (Eidolon of Blood) and a Land Creature (Dryad
//     Arbor, an animated Mutavault) are tracked in combat, which is
//     where players look for creatures. A planeswalker that is also a
//     creature (a Gideon until end of turn) goes there too, and still
//     shows its loyalty pip.
//   - Planeswalker and battle before land / artifact / enchantment: they
//     are the permanents an attacker picks as a target and that carry a
//     counter to track, so they must never be lost among the rest.
//   - Land before artifact and enchantment: an Artifact Land (Seat of the
//     Synod) taps for mana beside the basics and piles with them.
//   - Artifact before enchantment: an Enchantment Artifact (Bident of
//     Thassa) sits with the artifacts.
export function bucketForBattlefield(c: CardView): BattlefieldBucket {
  if (isCreature(c)) return "creature";
  if (isPlaneswalker(c)) return "planeswalker";
  if (isBattle(c)) return "battle";
  if (isLand(c)) return "land";
  if (isArtifact(c)) return "artifact";
  if (isEnchantment(c)) return "enchantment";
  return "other";
}

// SeatPosition is one seat's place on the table. At four seats or
// fewer they are four quadrants:
//   - self          : bottom-right, upright (the viewer)
//   - next          : bottom-left, upright (sits next to self)
//   - across        : top-left, rotated 180° (two seats on, diagonal from self)
//   - across_next   : top-right, rotated 180° (three seats on, directly across)
// and at five and six seats (Emperor, #8605, ADR 0250 §7) two more:
//   - far           : four seats on
//   - far_next      : five seats on
// The names are slots in turn order, not geometry: with five opponents
// "across" sits in the bottom row of the quadrant layout (see
// Board.svelte's grid templates and seatIsFlipped below).
//
// Quadrants — not rotated 90° edges — because a 3- or 4-player game
// reads better when every panel is either upright (the bottom row) or
// flipped (the top row, "across the table"). Card art on a side-
// rotated panel was unreadable. Across-the-table flipping is the only
// rotation we apply.
export type SeatPosition = "self" | "next" | "across" | "across_next" | "far" | "far_next";

/** The opponents' slots, in turn order after the viewer. */
export const OPPONENT_POSITIONS: readonly SeatPosition[] = [
  "next",
  "across",
  "across_next",
  "far",
  "far_next",
];

// SeatPlacements tells Board.svelte which seat goes where. Empty
// quadrants stay null so the layout can collapse gracefully in 2- /
// 3-player games rather than reserving empty space.
export type SeatPlacements = Record<SeatPosition, PlayerView | null>;

// seatPlacements assigns every seat to a slot. The viewer always
// lands at "self"; remaining seats fill clockwise from the viewer:
//
//   1 opponent  → across                                  (2-player)
//   2 opponents → next + across                           (3-player)
//   3 opponents → next + across + across_next             (4-player)
//   4 opponents → next … far                              (5-player)
//   5 opponents → next … far_next                         (6-player, Emperor)
//
// "Clockwise from self" matches the prior table-renderer ordering and
// the way real Commander tables seat people: the next player to your
// left takes the next turn. With three opponents, that's
// bottom-left → top-left → top-right, which maps to next → across →
// across_next in the quadrant scheme (Board.svelte places them so the
// order really does run clockwise on screen).
//
// Spectators (no viewerID) fall back to original seat order across
// self → next → across → … so the board still renders something
// coherent.
export function seatPlacements(seats: PlayerView[], viewerID: string | null): SeatPlacements {
  const out: SeatPlacements = {
    self: null,
    next: null,
    across: null,
    across_next: null,
    far: null,
    far_next: null,
  };
  const selfIdx = viewerID ? seats.findIndex((s) => s.id === viewerID) : -1;
  if (selfIdx >= 0) {
    out.self = seats[selfIdx];
    const me = seats[selfIdx];
    const rotation = [...seats.slice(selfIdx + 1), ...seats.slice(0, selfIdx)];
    // #9950: a team sits together (CR 810.3, 809.1). At a team table the
    // viewer's teammates take the bottom-row slots beside them (next,
    // then across at six seats), the nearest first, and the opposing
    // team the top row in turn order, except that at six seats each of
    // the viewer's team faces the opponent beside them (faceNeighbours).
    // Board.svelte seats a team table on the quadrant templates whatever
    // the layout setting says.
    const others = me.team
      ? [
          ...rotation
            .filter((s) => s.team === me.team)
            .sort((a, b) => seatDistance(seats, me, a) - seatDistance(seats, me, b)),
          ...rotation.filter((s) => s.team !== me.team),
        ]
      : rotation;
    const spots: readonly SeatPosition[] =
      others.length === 1
        ? ["across"]
        : others.length === 2
          ? ["next", "across"]
          : OPPONENT_POSITIONS;
    others.slice(0, spots.length).forEach((s, i) => {
      out[spots[i]] = s;
    });
    if (me.team && others.length === 5) faceNeighbours(seats, out);
    return out;
  }
  const fallback: SeatPosition[] = ["self", ...OPPONENT_POSITIONS];
  seats.slice(0, fallback.length).forEach((s, i) => {
    out[fallback[i]] = s;
  });
  return out;
}

// The six-seat grid's columns: each bottom-row slot and the top-row slot
// drawn above it (Board.svelte, data-opp-count="5").
const SIX_SEAT_COLUMNS: readonly (readonly [SeatPosition, SeatPosition])[] = [
  ["across", "across_next"],
  ["next", "far"],
  ["self", "far_next"],
];

// faceNeighbours reorders the opposing team in the top row of a six-seat
// team table (Emperor, #10192) so each player of the viewer's team has
// the opponent who sits next to them round the table, the one a general
// may attack (CR 809.3c), drawn in the column above them. The rest of the
// opposing team fills the columns left over in turn order. Seen from a
// general the screen then runs round the table in seat order.
function faceNeighbours(seats: PlayerView[], out: SeatPlacements): void {
  const n = seats.length;
  const opponents = SIX_SEAT_COLUMNS.map(([, top]) => out[top]).filter(
    (s): s is PlayerView => s !== null,
  );
  const left = [...opponents];
  const tops: (PlayerView | null)[] = SIX_SEAT_COLUMNS.map(([bottom]) => {
    const b = out[bottom];
    if (!b) return null;
    const i = seats.indexOf(b);
    const beside = left.find((o) => {
      const j = seats.indexOf(o);
      return (j - i + n) % n === 1 || (i - j + n) % n === 1;
    });
    if (beside) left.splice(left.indexOf(beside), 1);
    return beside ?? null;
  });
  SIX_SEAT_COLUMNS.forEach(([, top], c) => {
    out[top] = tops[c] ?? left.shift() ?? null;
  });
}

// seatDistance is how many seats apart two players sit round the table,
// the shorter way; a tie goes to the one after `me` in turn order.
function seatDistance(seats: PlayerView[], me: PlayerView, other: PlayerView): number {
  const n = seats.length;
  const cw = (seats.indexOf(other) - seats.indexOf(me) + n) % n;
  return Math.min(cw, n - cw) * 2 + (cw <= n - cw ? 0 : 1);
}

/**
 * isTeamTable reports whether the viewer sits at a table of teams (a
 * Two-Headed Giant or Emperor table: every seat has PlayerView.team), so
 * the board seats each team together (#9950).
 */
export function isTeamTable(seats: readonly PlayerView[], viewerID: string | null): boolean {
  return !!viewerID && seats.some((s) => s.id === viewerID && !!s.team);
}

/**
 * seatIsFlipped is whether an opponent's panel is drawn "across the
 * table" (hand at the top edge): every opponent when they share one row
 * (the row and focus layouts, or two opponents), otherwise the quadrant
 * layout's top row. That row is across + across_next at four seats,
 * across … far at five, and across_next … far_next at six, where across
 * moves down beside next so the order runs clockwise round the screen.
 */
export function seatIsFlipped(
  pos: SeatPosition,
  opponents: number,
  opponentsInARow: boolean,
): boolean {
  if (pos === "self") return false;
  if (opponentsInARow || opponents <= 2) return true;
  if (opponents >= 5) return pos === "across_next" || pos === "far" || pos === "far_next";
  return pos !== "next";
}

// hoveredCard is the global "what is the cursor over right now"
// store. Card.svelte writes to it on pointerenter / clears it on
// pointerleave; HoverZoomOverlay subscribes to render the big
// preview. Lifted to module scope (rather than threaded through
// props) because every Card writes to it and only one overlay
// reads, so prop-drilling would be noisy and the global state is
// genuinely scene-wide.
export const hoveredCard: Writable<CardView | null> = guardedWritable(null, "hoveredCard");
