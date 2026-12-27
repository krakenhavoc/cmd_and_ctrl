// gameLog.ts — presentation logic for the public game log (S31
// sub-PR 0). Pure functions, unit-tested; GameLogPanel.svelte is the
// thin rendering shell over them.
//
// The server hands the client an already-rendered, already-redacted
// `text` per entry (protocol/log.go). Nothing here reconstructs a
// sentence or looks up a card name — an entry that reads "a card" is
// one this viewer is not entitled to see named, and dressing it up
// from the board state would walk straight around the visibility
// filter the log went through.

import type { IconName } from "./icons";
import type { GameView, LogEvent, LogKind, PlayerView } from "./protocol";

// LogGroup is one turn/step block: the `step` entry's text as a
// header, and everything the engine emitted inside that step.
export interface LogGroup {
  // Stable key for the keyed each — the seq of the step entry, or 0
  // for the pre-history block.
  key: number;
  // Header line ("Turn 13 (round 7) — Aang · precombat main"), or null for
  // entries that arrived before the first step announcement in the
  // window the ring happens to hold.
  header: string | null;
  // Seat index the header's turn belongs to, for the accent colour.
  seat: number;
  entries: LogEvent[];
}

// groupLog folds a flat log into turn/step blocks, oldest first.
//
// A ring buffer can start mid-turn, so the first block may have no
// header at all; that is normal, not an error, and it renders as a
// plain "earlier" block rather than being dropped.
export function groupLog(entries: readonly LogEvent[] | undefined): LogGroup[] {
  if (!entries || entries.length === 0) return [];
  const out: LogGroup[] = [];
  let current: LogGroup | null = null;
  for (const e of entries) {
    if (e.kind === "step") {
      current = { key: e.seq, header: e.text, seat: e.seat, entries: [] };
      out.push(current);
      continue;
    }
    if (!current) {
      current = { key: 0, header: null, seat: -1, entries: [] };
      out.push(current);
    }
    current.entries.push(e);
  }
  // A step that announced and produced nothing is noise in a panel —
  // a four-player turn is twelve steps and most of them are empty.
  // The most recent block survives even when empty, because it is
  // what says where the game currently is.
  return out.filter((g, i) => g.entries.length > 0 || i === out.length - 1);
}

// LOG_TONE maps a kind onto the panel's accent classes. Kept as data
// so the stylesheet and the logic can't drift apart silently.
const LOG_TONE: Record<LogKind, string> = {
  step: "tone-step",
  cast: "tone-cast",
  resolve: "tone-resolve",
  fizzle: "tone-bad",
  counter: "tone-bad",
  zone: "tone-zone",
  draw: "tone-quiet",
  life: "tone-life",
  damage: "tone-damage",
  attack: "tone-damage",
  block: "tone-combat",
  // #1279 / #1500: the completion of a block declaration with nothing
  // to show for it. Toned like the blocks it sits beside rather than
  // like a whisper — a defender choosing to take a hit is a beat of
  // combat, not bookkeeping.
  no_blocks: "tone-combat",
  token: "tone-zone",
  // #4444: an equip or an Aura landing moves a card onto another, like
  // the token and zone lines beside it.
  attach: "tone-zone",
  sacrifice: "tone-bad",
  // ADR 0130: an exert is part of an attack declaration.
  exert: "tone-combat",
  // #5658: so is an enlist.
  enlist: "tone-combat",
  // #5271: and so is the attack tax it paid.
  attack_tax: "tone-combat",
  eliminated: "tone-bad",
  // ADR 0057: the end of the game is the spine of the log, not a
  // whisper; a prevented win is a swing that didn't happen.
  game_over: "tone-step",
  win_prevented: "tone-bad",
  reveal: "tone-cast",
  // A mill moves cards out of a library into a graveyard: a zone change.
  mill: "tone-zone",
  // #4445: a discard moves a card to the graveyard, like a mill.
  discard: "tone-zone",
  // A search or shuffle is bookkeeping, like a draw.
  search: "tone-quiet",
  roll: "tone-cast",
  flip: "tone-cast",
  // ADR 0121 §3. A tie or a winner of the opening roll reads like the
  // dice beside it; who takes the first turn is the start of the turn
  // structure the step spine narrates, so it is toned like a step.
  opening_roll: "tone-cast",
  starting_player: "tone-step",
  // ADR 0121 §5: a table roll is not part of the game: quiet.
  table_roll: "tone-quiet",
  // #984: an answer given out loud (CR 105.4, CR 614.12). Quiet —
  // it is a fact about one permanent, not a swing in the game — but
  // present, because the card's later abilities read it back and the
  // prompt that asked closed ten turns ago.
  choose_color: "tone-quiet",
  choose_type: "tone-quiet",
  choose_player: "tone-quiet",
  choose_controller: "tone-quiet",
  choose_name: "tone-quiet",
  choose_option: "tone-quiet",
  // #1214: a resolution-time pick over cards or permanents. Quiet for
  // the same reason — the choice itself moves nothing, and whatever
  // the card then does to what was chosen has its own line.
  choose_cards: "tone-quiet",
  // ADR 0114 §9: the Ring tempting a player is a play the table watches,
  // toned like the cast that caused it.
  ring_tempted: "tone-cast",
  // ADR 0146: a vote is a play the table watches as it is cast.
  vote: "tone-cast",
  // #5424: where a clashing player put their card is a quiet fact; who
  // won the clash is the play the table watches.
  clash: "tone-quiet",
  clash_won: "tone-cast",
  // ADR 0180: a secret ballot says only that someone voted, so it is
  // quiet; the reveal is the play the table watches.
  vote_secret: "tone-quiet",
  votes_revealed: "tone-cast",
  // ADR 0150 §5: who stopped an "unless any player pays" effect is a
  // play the table watches; each decline is quieter.
  any_player_paid: "tone-cast",
  any_player_declined: "tone-quiet",
  // #1021. A control change is a swing in the game and reads like a
  // removal spell; the rest are beats of a turn a player narrates
  // without raising their voice.
  control: "tone-bad",
  special_action: "tone-cast",
  planeswalk: "tone-cast",
  chaos_ensues: "tone-cast",
  encounter: "tone-cast",
  set_in_motion: "tone-cast",
  abandon_scheme: "tone-cast",
  specialize: "tone-cast",
  unspecialize: "tone-cast",
  planar_reveal: "tone-cast",
  companion_revealed: "tone-cast",
  // ADR 0106 §1: reaching across the table to activate another
  // player's permanent is a play, toned like the special action.
  activate_across: "tone-cast",
  // ADR 0119 §5. A trigger going on the stack and an activation are the
  // stack's other arrivals beside a cast, and read like one.
  trigger: "tone-cast",
  activate: "tone-cast",
  cycle: "tone-zone",
  // ADR 0127 §6: a prompt the server answered with its chooser's
  // standing answer. A decision, so toned like a cast.
  auto_answer: "tone-cast",
  // #6697: the game ordered a batch of triggers itself; a shortcut the
  // table is told about, quieter than a decision.
  triggers_ordered: "tone-quiet",
  // ADR 0193: the loop conversation and a replay's one line.
  loop: "tone-cast",
  counters: "tone-quiet",
  // #3040. A ceiling biting is a rule of the table speaking up, not a
  // whisper, so it reads like the step spine rather than a counter line.
  count_capped: "tone-step",
  scry: "tone-quiet",
  surveil: "tone-quiet",
  discover: "tone-zone",
  manifest_dread: "tone-zone",
  saga_chapter: "tone-resolve",
  class_level: "tone-resolve",
  // ADR 0103. A door opening is a Room switching its text on, which
  // reads like a Class levelling; locking one is the reverse.
  door_unlocked: "tone-resolve",
  door_locked: "tone-quiet",
  room_fully_unlocked: "tone-resolve",
  // ADR 0075 §2.3. Not a beat of the game but a change to the rules
  // it is being played under, which is why it is toned like a step —
  // the spine of the log, not a whisper in it.
  settings: "tone-step",
  away_seat: "tone-step",
  table_vote: "tone-quiet",
  // ADR 0211: the table closing for want of players ends the spine.
  idle_close: "tone-step",
  // ADR 0059 (#753). An extra turn changes who plays next, which is
  // the turn structure the step spine narrates — toned like it.
  extra_turn: "tone-step",
  // #2529. A skipped extra turn is the same structure changing back.
  extra_turn_skipped: "tone-step",
  // ADR 0188 (#3559). A skipped turn is the turn structure changing too.
  turn_skip: "tone-step",
  turn_skipped: "tone-step",
  // Added phases change the turn's structure too — another combat is
  // coming — so they are toned like the step spine as well.
  extra_phase: "tone-step",
  // #2165. An effect ending the turn is the turn structure changing
  // under the table — the cursor jumps to cleanup — so it reads as
  // part of the step spine too.
  turn_ended: "tone-step",
  // #3856. A restart is the biggest change to the turn structure there
  // is: the game begins again, so it heads the step spine.
  game_restarted: "tone-step",
  match_game: "tone-step",
  // ADR 0167. Who plays a turn is the turn's structure too.
  player_control_scheduled: "tone-step",
  player_control_began: "tone-step",
  player_control_ended: "tone-step",
  // ADR 0208: a sticker put on an object, and its ticket cost.
  sticker_placed: "tone-quiet",
  // A spawn is not a play. It reads like one on the board, which is
  // exactly why the line has to stand out from the turn around it.
  spawn: "tone-cast",
  // #5948: a conjured card arrives as part of the ability that made it.
  conjure: "tone-quiet",
  // S7-11: a token card arrives as part of the ability that made it.
  token_card: "tone-quiet",
  // ADR 0086 (#1238). A storm count is the announcement that N copies
  // of the spell above it are on their way, so it is toned like the
  // cast it belongs to rather than like a whisper: the copies each
  // get their own resolve line and this is the one that explains
  // them.
  storm: "tone-cast",
  // A permanent turning over, phasing, or being turned face down is a
  // board-state change a player announces out loud rather than a
  // whisper (#1256) — louder than the quiet choose_* / scry-family
  // tones, toned like the other permanent motions (token, cycle).
  transform: "tone-zone",
  // ADR 0151: a flip card turning upside down, toned like a turn-over.
  flip_permanent: "tone-zone",
  // ADR 0145: two cards becoming one permanent, toned like a turn-over.
  meld: "tone-zone",
  // ADR 0223: a card merging into a creature (mutate), toned the same.
  mutate: "tone-zone",
  phase_out: "tone-zone",
  phase_in: "tone-zone",
  // The game becoming day or night turns permanents over with no card
  // behind it, so it is toned like the turn-over it causes.
  day_night: "tone-zone",
  // The blessing is a designation earned off the board, toned with the
  // other board-state lines.
  citys_blessing: "tone-zone",
  // An enduring story is the same kind of designation (#4475).
  enduring_story: "tone-zone",
  // ADR 0203: a venture marker moving and a dungeon completed are facts
  // about a player's command zone, toned with the other board-state lines.
  venture: "tone-zone",
  dungeon_completed: "tone-zone",
  // The crown and the initiative are designations, toned like the others (#4450).
  monarch: "tone-zone",
  initiative: "tone-zone",
  // S9-06: the head chef, the crown's twin.
  head_chef: "tone-zone",
  // A player's speed changed (ADR 0138): a fact about a player, like
  // the turn line, not about a card.
  speed: "tone-zone",
  turn_face_down: "tone-zone",
  turn_face_up: "tone-zone",
};

export function logTone(kind: LogKind): string {
  return LOG_TONE[kind] ?? "tone-quiet";
}

// LOG_ICON marks the entries that put an ability on the stack (ADR 0119
// §5), so a reader scanning the log can tell "it triggered" and "they
// activated it" from the resolve line that comes later, and a die or a
// coin rolled at the table for fun (ADR 0121 §8). Decorative: the text
// already says which. Every other kind has no icon.
const LOG_ICON: Partial<Record<LogKind, IconName>> = {
  trigger: "spark",
  activate: "bolt",
  activate_across: "bolt",
  table_roll: "die",
};

export function logIcon(kind: LogKind): IconName | null {
  return LOG_ICON[kind] ?? null;
}

// ALL_LOG_KINDS is the client's runtime enumeration of every LogKind
// value, derived from LOG_TONE's keys rather than re-listed by hand:
// TypeScript already refuses to compile `Record<LogKind, string>`
// unless every union member has an entry, so LOG_TONE's key set IS
// the union at runtime. logKind.test.ts diffs this against the
// server's own const block in protocol/log.go so the client union
// can't silently fall behind again the way #1256 found it (missing
// `transform`, `phase_out`, `phase_in`, `choose_name` and
// `turn_face_down`, with no build error to catch it).
export const ALL_LOG_KINDS: LogKind[] = Object.keys(LOG_TONE) as LogKind[];

// seatName resolves a seat index to a display name, or null when the
// index names nobody (the -1 "no actor" sentinel, or a seat the view
// no longer carries).
export function seatName(view: GameView | null, seat: number | undefined): string | null {
  if (!view || seat === undefined || seat < 0) return null;
  const p: PlayerView | undefined = view.seats[seat];
  return p ? p.name : null;
}

// entrySeats lists the seat indices an entry involves, for the
// "only show my seat" filter and for accent colouring.
export function entrySeats(e: LogEvent): number[] {
  const seats: number[] = [];
  if (e.seat >= 0) seats.push(e.seat);
  if (e.target_seat !== undefined && e.target_seat >= 0 && !seats.includes(e.target_seat)) {
    seats.push(e.target_seat);
  }
  return seats;
}

// filterBySeat narrows a log to the entries that involve `seat`.
// Step entries always survive — without them the remaining lines lose
// the only thing that says when they happened.
export function filterBySeat(entries: readonly LogEvent[], seat: number | null): LogEvent[] {
  if (seat === null || seat < 0) return [...entries];
  return entries.filter((e) => e.kind === "step" || entrySeats(e).includes(seat));
}

// PUBLIC_LOG_MAX is the most entries the server keeps. Keep in step with
// protocol.PublicLogMax (Go).
export const PUBLIC_LOG_MAX = 200;

// logCountText is the drawer's count: "71 entries", "2 of 71" with the
// filter on, and "last 200" once older entries have gone. Turn headers
// are not entries.
export function logCountText(entries: readonly LogEvent[], seat: number | null): string {
  const lines = (es: readonly LogEvent[]): number => es.filter((e) => e.kind !== "step").length;
  const full = entries.length >= PUBLIC_LOG_MAX;
  const total = lines(entries);
  if (seat !== null) {
    return `${lines(filterBySeat(entries, seat))} of ${full ? `last ${PUBLIC_LOG_MAX}` : total}`;
  }
  if (full) return `last ${PUBLIC_LOG_MAX}`;
  return total === 1 ? "1 entry" : `${total} entries`;
}
