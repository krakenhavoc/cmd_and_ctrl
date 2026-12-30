// tableNews: what just happened to you, in words, for a screen reader (#9270).
//
// The game log says all of this, but its panel is mounted only while it is
// open, and the cues for it on the table (TableEffects, EliminationFx) are
// aria-hidden. So one quiet announcer (TableNews.svelte) reads out the few
// things a player has to know at once, and nothing else:
//
//   - who attacks you, a planeswalker you control or a battle you
//     protect, and with what;
//   - creatures that enter already attacking one of those (#9508). They
//     were never declared, so nothing says they attacked (CR 508.4), and
//     the server logs no attack for them: they are the attackers the
//     previous frame's battlefield did not have;
//   - your own permanents leaving the battlefield;
//   - a player going out of the game, and why;
//   - a new monarch.
//
// Life totals, turns, questions and the stack have announcers of their own.
// What you gave up yourself to pay a cost (a Treasure, a fetch land) is not
// news either.
//
// It reads the log's structured entries, never its English, and handles
// each once by the seq watermark of combatBeats.ts `track` (the lifePopup.ts
// rules): the first frame, a reconnect and a replay jump prime and say
// nothing, and an undo lowers the watermark and says nothing. All a frame
// brought is one text, so the lines never cut each other off, and many of
// one kind are counted.
//
// A token is gone from the view once it leaves, and a card's controller with
// it, so the tracker keeps the previous frame's battlefield.

import { emptyBeatTracker, track, type BeatTracker } from "./combatBeats";
import { countedName } from "./combatDock";
import { POISON_LETHAL } from "./counterTypes";
import { formatLife } from "./elimination";
import { L } from "./labels";
import { visibleCardName } from "./lifeCause";
import type { CardView, GameView, LogEvent, PlayerView } from "./protocol";
import { joinPhrases } from "./stackLane";

export interface NewsTracker {
  log: BeatTracker;
  /** The previous frame's battlefield. */
  field: readonly CardView[];
}

export function emptyNewsTracker(): NewsTracker {
  return { log: emptyBeatTracker(), field: [] };
}

/** How long a line stays for someone reading the page before it is out of date. */
export const NEWS_HOLD_MS = 8000;

/** Attackers of more different names than this are only counted. */
const NAMES_MAX = 3;

/** One frame's news as one text, "" for none. The input tracker is not mutated. */
export function trackNews(
  prev: NewsTracker,
  view: GameView,
  viewerID: string | null,
  reprime = false,
): { tracker: NewsTracker; text: string } {
  const logged = track(prev.log, view.log, reprime);
  const field = view.battlefield?.cards ?? [];
  const tracker = { log: logged.tracker, field };
  if (logged.fresh.length === 0) return { tracker, text: "" };

  const you = view.seats.find((s) => s.id === viewerID);
  const lines = [
    ...(you && !you.eliminated
      ? [
          ...lossLines(logged.fresh, prev.field, field, you),
          ...attackLines(logged.fresh, prev.field, view, you),
          ...entryLines(logged.fresh, prev.field, view, you),
        ]
      : []),
    ...outLines(logged.fresh, view, you),
    ...monarchLines(logged.fresh, view, you),
  ];
  return { tracker, text: lines.map((l) => `${l}.`).join(" ") };
}

function seatName(view: GameView, seat: number): string {
  const s = view.seats.find((x) => x.seat === seat);
  return s ? s.game_name || s.display_name || s.name : "A player";
}

const isType = (c: CardView, type: string): boolean =>
  new RegExp(`\\b${type}\\b`).test(c.type_line ?? "");

// ---- attacks ----

const FACE_DOWN = "face-down creature";

function counted(names: readonly string[]): string {
  const byName = new Map<string, number>();
  for (const n of names) byName.set(n, (byName.get(n) ?? 0) + 1);
  if (byName.size > NAMES_MAX) return `${names.length} creatures`;
  return joinPhrases(
    [...byName].map(([name, n]) =>
      n === 1 && name === FACE_DOWN ? `a ${name}` : countedName(name, n),
    ),
  );
}

/** What an attack aimed at `target` is on, when it is yours to defend; else "". */
function yours(target: CardView | undefined, you: PlayerView): string {
  if (!target) return "";
  if (target.protector_player === you.id) return `${target.name}, which you protect,`;
  return target.controller === you.id && isType(target, "Planeswalker")
    ? `your ${target.name}`
    : "";
}

function attackLines(
  fresh: readonly LogEvent[],
  before: readonly CardView[],
  view: GameView,
  you: PlayerView,
): string[] {
  const card = (id: string | undefined): CardView | undefined =>
    view.battlefield?.cards.find((c) => c.instance_id === id) ??
    before.find((c) => c.instance_id === id);
  const groups = new Map<string, { seat: number; whom: string; names: string[] }>();
  for (const e of fresh) {
    if (e.kind !== "attack" || e.seat === you.seat) continue;
    let whom = "";
    if (e.target_seat === you.seat) whom = "you";
    else whom = yours(card(e.target), you);
    if (!whom) continue;
    const key = `${e.seat}:${e.target ?? ""}`;
    const g = groups.get(key) ?? { seat: e.seat, whom, names: [] };
    groups.set(key, g);
    g.names.push(card(e.card_id)?.name || FACE_DOWN);
  }
  return [...groups.values()].map(
    (g) => `${seatName(view, g.seat)} attacks ${g.whom} with ${counted(g.names)}`,
  );
}

function entryLines(
  fresh: readonly LogEvent[],
  before: readonly CardView[],
  view: GameView,
  you: PlayerView,
): string[] {
  const cards = view.battlefield?.cards ?? [];
  const known = new Set(before.map((c) => c.instance_id));
  // One that entered and was declared in one frame has its attack line.
  const declared = new Set(fresh.filter((e) => e.kind === "attack").map((e) => e.card_id));
  const groups = new Map<string, { by: string; whom: string; names: string[] }>();
  for (const c of cards) {
    if (!c.attacking_target || c.controller === you.id) continue;
    if (known.has(c.instance_id) || declared.has(c.instance_id)) continue;
    const whom =
      c.attacking_target === you.id
        ? "you"
        : yours(
            cards.find((x) => x.instance_id === c.attacking_target),
            you,
          );
    if (!whom) continue;
    const key = `${c.controller}:${c.attacking_target}`;
    const g = groups.get(key) ?? { by: c.controller, whom, names: [] };
    groups.set(key, g);
    g.names.push(c.name || FACE_DOWN);
  }
  return [...groups.values()].map(({ by, whom, names }) => {
    const seat = view.seats.find((s) => s.id === by);
    const who = seat ? seatName(view, seat.seat) : "another player";
    const enter = names.length === 1 ? "enters" : "enter";
    return `${counted(names)} ${enter} attacking ${whom.replace(/,$/, "")}, controlled by ${who}`;
  });
}

// ---- your permanents leaving ----

/** What became of it, said of one and of several. */
function fateOf(e: LogEvent, card: CardView, you: PlayerView): [one: string, many: string] {
  const both = (s: string): [string, string] => [s, s];
  if (e.kind === "sacrifice") return ["was sacrificed", "were sacrificed"];
  switch (e.new_zone) {
    case "graveyard":
      if (isType(card, "Creature")) return both("died");
      if (e.cause === "destroy") return ["was destroyed", "were destroyed"];
      return both("went to the graveyard");
    case "exile":
      return ["was exiled", "were exiled"];
    case "hand":
      if (card.owner === you.id) return both("returned to your hand");
      return ["returned to its owner's hand", "returned to their owners' hands"];
    case "library":
      return both("went to the library");
    case "command":
      return both("went to the command zone");
    default:
      return both("left the battlefield");
  }
}

function lossLines(
  fresh: readonly LogEvent[],
  before: readonly CardView[],
  now: readonly CardView[],
  you: PlayerView,
): string[] {
  const groups = new Map<string, { names: string[]; kind: string; fate: [string, string] }>();
  const told = new Set<string>();
  for (const e of fresh) {
    const left = e.kind === "zone" && e.old_zone === "battlefield";
    if ((!left && e.kind !== "sacrifice") || !e.card_id || told.has(e.card_id)) continue;
    // A sacrifice that ends in exile has a `zone` entry of its own.
    told.add(e.card_id);
    if (e.kind === "sacrifice" && e.cause === "cost") continue;
    const card = before.find((c) => c.instance_id === e.card_id);
    if (!card || card.controller !== you.id) continue;
    // Blinked: it is back already.
    if (now.some((c) => c.instance_id === e.card_id)) continue;
    const fate = fateOf(e, card, you);
    const kind = isType(card, "Creature")
      ? "creatures"
      : isType(card, "Land")
        ? "lands"
        : "permanents";
    const key = `${fate[0]}:${kind}`;
    const g = groups.get(key) ?? { names: [], kind, fate };
    groups.set(key, g);
    g.names.push(card.name || "face-down card");
  }
  return [...groups.values()].map(({ names, kind, fate }) => {
    const n = names.length;
    if (n === 1) return `Your ${names[0]} ${fate[0]}`;
    if (n === 2 && names[0] !== names[1]) return `Your ${names[0]} and ${names[1]} ${fate[1]}`;
    return `${n} of your ${kind} ${fate[1]}`;
  });
}

// ---- players leaving, and the crown ----

function outLines(
  fresh: readonly LogEvent[],
  view: GameView,
  you: PlayerView | undefined,
): string[] {
  return fresh
    .filter((e) => e.kind === "eliminated")
    .map((e) => {
      const yours = you?.seat === e.seat;
      const who = yours ? "You" : seatName(view, e.seat);
      const are = yours ? "are" : "is";
      if (e.cause === "concede") return `${who} conceded and ${are} out of the game`;
      // #10220: CR 810.8a, out because a teammate lost or conceded.
      if (e.cause === "team") return L.newsOutWithTeam(who, yours);
      const why = whyOut(e, view);
      return `${who} ${are} out of the game${why && `: ${why}`}`;
    });
}

/** The server's own words for each cause (renderEliminatedText). */
function whyOut(e: LogEvent, view: GameView): string {
  switch (e.cause) {
    case "life":
      // #10167: the life they ended on, when the entry says it.
      return typeof e.final_life === "number"
        ? `ended at ${formatLife(e.final_life)} life`
        : "0 or less life";
    case "empty_draw":
      return "drew from an empty library";
    case "poison":
      // #10220: the count that applied, when the entry says it was not
      // ten: a Two-Headed Giant team's fifteen (CR 704.6b), or a poison
      // tolerance. The server sends it as the entry's amount.
      return `${typeof e.amount === "number" && e.amount > 0 ? e.amount : POISON_LETHAL} poison counters`;
    case "commander_damage":
      return "commander damage";
    case "effect":
      return (e.card_id && visibleCardName(view, e.card_id)) || "an effect";
    case "draw":
      return "a draw";
    default:
      return "";
  }
}

function monarchLines(
  fresh: readonly LogEvent[],
  view: GameView,
  you: PlayerView | undefined,
): string[] {
  const last = fresh.filter((e) => e.kind === "monarch").pop();
  if (!last) return [];
  return [
    last.seat === you?.seat ? "You are the monarch" : `${seatName(view, last.seat)} is the monarch`,
  ];
}
