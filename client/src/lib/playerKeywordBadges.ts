// playerKeywordBadges.ts — #1201, the client half of #1197's player
// protection and hexproof, and since #1200 of the life-total lock
// that rides the same seat tile.
//
// PlayerView.keywords (docs/protocol.md, server/internal/protocol/
// view.go) carries the bare engine tokens a seat has right now:
// "hexproof", or a general "protection from <quality>" (CR 702.16i /
// CR 702.11d). Unlike CardView.protection, the wire does not parse
// the quality into a structured ProtectionView for a seat — there is
// exactly one production quality today ("everything", from Teferi's
// Protection, The One Ring, Leyline of Sanctity and Aegis of the
// Gods), so a second structured field for one value wasn't worth
// shipping. This title-cases the parsed quality instead of switching
// on the two spellings a catalogued card produces today, so a future
// card granting a player "protection from red" or "protection from
// Demons" reaches a badge without a wire change.
//
// The visual language is #979's card protection badge
// (KeywordBadgeRow.svelte): the same shield abbreviations (ALL for
// everything, PLR for the chosen player, else the first three
// letters of the quality) and the same hexproof icon
// (keywordIcons.ts), reused here rather than re-derived — a second
// copy of either would be free to drift from the card badge's.

import { KEYWORD_ICONS } from "./keywordIcons";
import type { CounterShieldView, DrawLimitView, GameEndGateView } from "./protocol";

export interface PlayerKeywordBadge {
  // The raw wire token — also the {#each} key, since two Leylines
  // both granting "hexproof" collapse to one badge (see dedupe
  // below), same posture as KeywordBadgeRow's protection dedupe
  // (CR 702.16m, two Swords of Fire and Ice on one creature).
  key: string;
  // The badge face when there's no icon for this token.
  short: string;
  // Tooltip / aria-label text.
  title: string;
  // Present only for a token KEYWORD_ICONS recognizes (hexproof
  // today); the badge renders this instead of `short`.
  icon?: string;
  // Which of KeywordBadgeRow's badge shells this is — "protection"
  // gets the blue shield tint, "plain" the neutral dark one (an icon
  // badge like hexproof is plain, same as a card's non-protection
  // keyword icons). "warning" is for a count closing in on a loss
  // (commanderDamageMark.ts).
  kind: "plain" | "protection" | "warning";
}

const PROTECTION_PREFIX = "protection from ";

// CR 702.16j / CR 702.16k: the two qualities the server's closed
// grammar (server/internal/game/protection.go) treats as words rather
// than abbreviating by their first three letters — the same two
// KeywordBadgeRow's protectionShort special-cases for a card.
const EVERYTHING = "everything";
const CHOSEN_PLAYER = "the chosen player";

function titleCase(s: string): string {
  return s.replace(/\S+/g, (word) => word[0].toUpperCase() + word.slice(1).toLowerCase());
}

function protectionShort(quality: string): string {
  if (quality === EVERYTHING) return "ALL";
  if (quality === CHOSEN_PLAYER) return "PLR";
  return quality.slice(0, 3).toUpperCase();
}

// #1200 (CR 119.7, CR 119.8): "your life total can't change". Not a
// token in PlayerView.keywords — that list is engine ABILITY tokens
// and this is not an ability the player has (ADR 0085 Decision 7) —
// so it arrives as its own bool and gets its own badge here, in the
// same visual language, rather than a second badge row.
//
// Last in the list, because the keyword tokens are the ones a reader
// is scanning for when they are wondering why their spell found no
// target, and this one answers a different question.
const LIFE_LOCK_BADGE: PlayerKeywordBadge = {
  key: "life-total-locked",
  short: "LIFE",
  title: "Life total can't change — no gain, no loss, and no paying life",
  kind: "protection",
};

// ADR 0057 (#749, CR 104.3): "can't lose the game" / "can't win the
// game" on a seat, decided on 2026-09-17 (option (b)): a small badge,
// with the sources in its tooltip. A player at -8 life who is still in
// the game is confusing unless the seat says why.
//
// The gates arrive as PlayerView.cant_lose (the causes that can't make
// this seat lose), cant_win, and end_gates (the sources). Like the
// life-total lock they are not ability tokens, so they get their own
// badges here in the same visual language, after everything else.
export interface SeatEndGates {
  cant_lose?: string[];
  cant_win?: boolean;
  end_gates?: GameEndGateView[];
}

const LOSS_CAUSE_TEXT: Record<string, string> = {
  life: "0 or less life",
  empty_draw: "drawing from an empty library",
  poison: "poison",
  commander_damage: "commander damage",
  effect: "an effect",
};

// sourcesText names the gates' sources for a tooltip, marking a
// until-end-of-turn grant: "Platinum Angel, Angel's Grace (this turn)".
function sourcesText(gates: GameEndGateView[], pick: (g: GameEndGateView) => boolean): string {
  const names: string[] = [];
  for (const g of gates) {
    if (!pick(g)) continue;
    const name = g.this_turn ? `${g.source_name} (this turn)` : g.source_name;
    if (!names.includes(name)) names.push(name);
  }
  return names.join(", ");
}

/**
 * The "can't lose" / "can't win" badges for one seat, in that order,
 * or none. A seat whose gate stops only some causes (Phyrexian Unlife's
 * "0 or less life") gets a tooltip that says which.
 */
export function endGateBadges(gates?: SeatEndGates): PlayerKeywordBadge[] {
  if (!gates) return [];
  const all = gates.end_gates ?? [];
  const badges: PlayerKeywordBadge[] = [];
  const causes = gates.cant_lose ?? [];
  if (causes.length > 0) {
    const whole = Object.keys(LOSS_CAUSE_TEXT).every((c) => causes.includes(c));
    const what = whole
      ? "Can't lose the game"
      : `Can't lose the game to ${causes.map((c) => LOSS_CAUSE_TEXT[c] ?? c).join(", ")}`;
    const from = sourcesText(all, (g) => (g.cant_lose?.length ?? 0) > 0);
    const title = from
      ? `${what} — ${from}. Conceding still loses.`
      : `${what}. Conceding still loses.`;
    badges.push({ key: "cant-lose", short: "CAN'T LOSE", title, kind: "protection" });
  }
  if (gates.cant_win) {
    const from = sourcesText(all, (g) => g.cant_win === true);
    const title = from ? `Can't win the game — ${from}` : "Can't win the game";
    badges.push({ key: "cant-win", short: "CAN'T WIN", title, kind: "plain" });
  }
  return badges;
}

// ADR 0106 §4 decision 6 (#1806): a seat's live "can't be countered"
// grants and unspent promises (Veil of Summer, an unused Insist). Not
// ability tokens either, so one badge of its own, after the gates, with
// each line and its source in the tooltip.
export interface SeatCounterShields {
  counter_shields?: CounterShieldView[];
}

/**
 * The "can't be countered" badge for one seat, or none.
 */
export function counterShieldBadges(seat?: SeatCounterShields): PlayerKeywordBadge[] {
  const shields = seat?.counter_shields ?? [];
  if (shields.length === 0) return [];
  const lines = shields.map((s) => `${s.text} — ${s.source_name}`);
  return [
    { key: "counter-shields", short: "NO COUNTER", title: lines.join("\n"), kind: "protection" },
  ];
}

// ADR 0107 §5 (CR 119.7): "can't gain life" on a seat. A lifelinker
// that gains nothing, or a Soul Warden that does nothing, is confusing
// unless the seat says why.
export interface SeatCantGainLife {
  cant_gain_life?: boolean;
}

// ADR 0109 §4 (CR 101.2): "can't play lands" on a seat. The clause is the
// tooltip, so the table can see which card says no.
export interface SeatCantPlayLands {
  cant_play_lands?: string;
}

// #2559 (CR 101.2): "can't play cards from your hand" on a seat (Memory
// Vessel). One NO HAND badge, with the clause as its tooltip; it stands
// in for NO LANDS when both carry the same clause, since a hand ban
// refuses every land out of the hand as well.
export interface SeatCantPlayFromHand {
  cant_play_from_hand?: string;
}

// ADR 0199 (#3953, CR 701.20a): a seat that plays with its hand revealed
// (Telepathy, Revelation, Stromgald Spy). One badge, with the sources as
// its tooltip, so the table knows why that hand is face up.
export interface SeatHandRevealed {
  hand_revealed?: string[];
}

/** The revealed-hand badge for one seat, or none. */
export function handRevealedBadges(seat?: SeatHandRevealed): PlayerKeywordBadge[] {
  const sources = seat?.hand_revealed ?? [];
  if (sources.length === 0) return [];
  return [
    {
      key: "hand-revealed",
      short: "HAND OPEN",
      title: `Plays with their hand revealed — ${sources.join(", ")}`,
      kind: "plain",
    },
  ];
}

// ADR 0113 §3, owner decision 1 (#2074, CR 402.2): a seat whose maximum
// hand size is not seven gets a badge, read from the existing
// PlayerView.max_hand_size (the EFFECTIVE maximum: -1 for none, else 0
// or more). A seat at seven, or a view without the field, gets none.
export interface SeatMaxHandSize {
  max_hand_size?: number;
}

const DEFAULT_MAX_HAND_SIZE = 7;
const NO_MAX_HAND_SIZE = -1;

/**
 * The maximum-hand-size badge for one seat, or none: "NO HAND MAX" for
 * no maximum, "HAND MAX n" for any other number than seven.
 */
export function maxHandSizeBadges(seat?: SeatMaxHandSize): PlayerKeywordBadge[] {
  const max = seat?.max_hand_size;
  if (max === undefined || max === DEFAULT_MAX_HAND_SIZE) return [];
  if (max === NO_MAX_HAND_SIZE) {
    return [
      {
        key: "max-hand-size",
        short: "NO HAND MAX",
        title: "No maximum hand size — no discard down at cleanup",
        kind: "plain",
      },
    ];
  }
  return [
    {
      key: "max-hand-size",
      short: `HAND MAX ${max}`,
      title: `Maximum hand size ${max} — discards down to ${max} at their cleanup step`,
      kind: "plain",
    },
  ];
}

// #4016 (CR 121.2b, CR 121.3): a per-turn draw limit on a seat (Narset,
// Parter of Veils; Spirit of the Labyrinth; Maralen of the Mornsong as a
// limit of zero). A draw that does nothing, or a "you may draw" that is
// never asked, is confusing unless the seat says why. The sources and
// the draws left this turn are the tooltip.
export interface SeatDrawLimit {
  draw_limit?: DrawLimitView;
}

/** The draw-limit badge for one seat, or none. */
export function drawLimitBadges(seat?: SeatDrawLimit): PlayerKeywordBadge[] {
  const limit = seat?.draw_limit;
  if (!limit) return [];
  const sources = limit.sources ?? [];
  const from = sources.length > 0 ? ` — ${sources.join(", ")}` : "";
  if (limit.max <= 0) {
    return [
      { key: "draw-limit", short: "NO DRAW", title: `Can't draw cards${from}`, kind: "protection" },
    ];
  }
  const each = limit.max === 1 ? "one card" : `${limit.max} cards`;
  const left =
    limit.left <= 0
      ? "No draws left this turn"
      : limit.left === 1
        ? "1 draw left this turn"
        : `${limit.left} draws left this turn`;
  return [
    {
      key: "draw-limit",
      short: `DRAW MAX ${limit.max}`,
      title: `Can't draw more than ${each} each turn${from}. ${left}.`,
      kind: "protection",
    },
  ];
}

const CANT_GAIN_LIFE_BADGE: PlayerKeywordBadge = {
  key: "cant-gain-life",
  short: "NO GAIN",
  title: "Can't gain life — lifelink and life gain do nothing for this player",
  kind: "protection",
};

/**
 * Turns PlayerView.keywords (and #1200's life_total_locked) into the
 * badges the seat tile renders, one per distinct token, in wire order
 * (derived grants first, then durationed ones — see
 * PlayerView.keywords in protocol.ts).
 */
export function playerKeywordBadges(
  keywords?: string[],
  lifeTotalLocked?: boolean,
  endGates?: SeatEndGates &
    SeatCounterShields &
    SeatCantGainLife &
    SeatCantPlayLands &
    SeatCantPlayFromHand &
    SeatMaxHandSize &
    SeatHandRevealed &
    SeatDrawLimit,
): PlayerKeywordBadge[] {
  const seen = new Set<string>();
  const badges: PlayerKeywordBadge[] = [];
  for (const token of keywords ?? []) {
    if (seen.has(token)) continue;
    seen.add(token);

    if (token === "hexproof") {
      badges.push({
        key: token,
        short: "HEX",
        title: "Hexproof",
        icon: KEYWORD_ICONS.hexproof,
        kind: "plain",
      });
      continue;
    }

    // #5842 (CR 702.18a): shroud on a seat (Gilded Light). Stops every
    // spell and ability, the seat's own included, so the tooltip says
    // so: that is the half a player would not expect from hexproof.
    if (token === "shroud") {
      badges.push({
        key: token,
        short: "SHR",
        title: "Shroud — can't be the target of spells or abilities, including their own",
        icon: KEYWORD_ICONS.shroud,
        kind: "plain",
      });
      continue;
    }

    if (token.startsWith(PROTECTION_PREFIX)) {
      const quality = token.slice(PROTECTION_PREFIX.length);
      badges.push({
        key: token,
        short: protectionShort(quality),
        title: `Protection from ${titleCase(quality)}`,
        kind: "protection",
      });
      continue;
    }

    // A token this module doesn't recognize yet — shown rather than
    // silently dropped, the same posture KeywordBadgeRow takes for an
    // ability token with no icon registered.
    badges.push({
      key: token,
      short: token.slice(0, 3).toUpperCase(),
      title: titleCase(token),
      kind: "plain",
    });
  }
  if (lifeTotalLocked) badges.push(LIFE_LOCK_BADGE);
  // A locked total already says "no gain"; a second badge would only
  // repeat it.
  else if (endGates?.cant_gain_life) badges.push(CANT_GAIN_LIFE_BADGE);
  const handBan = endGates?.cant_play_from_hand;
  if (handBan) {
    badges.push({
      key: "cant-play-from-hand",
      short: "NO HAND",
      title: handBan,
      kind: "protection",
    });
  }
  if (endGates?.cant_play_lands && endGates.cant_play_lands !== handBan) {
    badges.push({
      key: "cant-play-lands",
      short: "NO LANDS",
      title: endGates.cant_play_lands,
      kind: "protection",
    });
  }
  badges.push(...endGateBadges(endGates));
  badges.push(...counterShieldBadges(endGates));
  badges.push(...maxHandSizeBadges(endGates));
  badges.push(...handRevealedBadges(endGates));
  badges.push(...drawLimitBadges(endGates));
  return badges;
}
