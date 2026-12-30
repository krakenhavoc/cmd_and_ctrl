// tableSettings.ts — the client's half of ADR 0075 §2.2/§2.3: who may
// change a table's settings, and how an unlimited undo budget reads.
//
// Both answers are one-liners, and both are here rather than inline in
// Game.svelte for the same reason: they are asked in several places
// (the menu row, the Undo button's disabled state, the keyboard
// shortcut's gate) and a copy that disagrees with the others is a
// control that lies about what the server will accept.
//
// The full settings panel is ADR 0075 sub-PR 5. This file carries only
// what the in-game menu needs today.

import type { Readable } from "svelte/store";
import { formatOf } from "./formats";
import { L } from "./labels";
import { guardedWritable } from "./guardedStore";
import type { GameView, PlayerView, TableSettingsView } from "./protocol";

// The roles a session can carry (session.ts `Session.principal.role`).
type PrincipalRole = "player" | "admin" | "spectator" | "identified";

// UNDO_UNLIMITED mirrors game.UndoUnlimited. It is a real value, not a
// sentinel for "unset": a table can deliberately run with no budget,
// and the server never rewrites it.
export const UNDO_UNLIMITED = -1;

/**
 * True when the budget is unlimited — the server debits nothing and
 * refuses nothing.
 *
 * The negative test matters more than it looks. Under an unlimited
 * budget every seat's `undos_remaining` is -1, so any check shaped
 * `remaining <= 0` greys the Undo button on precisely the table that
 * has the most undos. Ask this first.
 */
export function isUnlimitedUndo(n: number | undefined | null): boolean {
  return n !== undefined && n !== null && n <= UNDO_UNLIMITED;
}

/** Renders an undo count for a human: "∞" for unlimited, else the number. */
export function formatUndoCount(n: number | undefined | null): string {
  if (isUnlimitedUndo(n)) return "∞";
  return String(n ?? 0);
}

/**
 * True when the viewer may spend an undo right now: an admin (who
 * bypasses the budget entirely), an unlimited table, or a seat with
 * budget left.
 */
export function hasUndoBudget(seat: PlayerView | null, isAdmin: boolean): boolean {
  if (isAdmin) return true;
  const n = seat?.undos_remaining ?? 0;
  return isUnlimitedUndo(n) || n > 0;
}

/**
 * Why the dock's Undo is unavailable to this viewer, as a short phrase,
 * or null when an undo is allowed (#2963). Mirrors the server's undo
 * gates: the stack reason the room stamps on the seat
 * (`undo_blocked`), then the per-turn budget. An admin bypasses both,
 * except a barrier (ADR 0194): a bot's move, or one past the last
 * eight, which nobody can take back. A frame with no `undo_blocked`
 * (older server, replay) is read as "the stack allows it".
 */
export function undoBlockedReason(seat: PlayerView | null, isAdmin: boolean): string | null {
  switch (seat?.undo_blocked) {
    case "past_bot":
      return "a bot has acted since — a bot's move can't be taken back";
    case "too_deep":
      return "undo only goes back 8 actions";
  }
  if (isAdmin) return null;
  switch (seat?.undo_blocked) {
    case "nothing":
      return "nothing to undo yet";
    case "not_yours":
      return "the last action was not yours — you can only undo your own most recent action";
    case "game_over":
      return "the game is over — only the admin can undo past its end";
    case "secret_vote":
      return "the last action revealed a secret vote — it can't be taken back";
  }
  if (!hasUndoBudget(seat, false)) {
    return "no undos remaining this turn (refreshes on your next untap)";
  }
  return null;
}

/**
 * True when the viewer may change the table's settings — the table
 * host, or an admin (ADR 0075 §2.1, `lobby.CanManageTable`). `admin` is
 * lib/admin.ts's isAdmin(session): the shared token, or a signed-in
 * person on the server's allowlist, seated or not (ADR 0110 §3).
 *
 * This is a mirror of a server-side gate, not the gate itself: the
 * server refuses a non-manager whatever the client renders. It exists
 * so the control is greyed rather than offering a click that comes
 * back as an error frame.
 */
export function canManageTable(
  role: PrincipalRole | undefined,
  seat: PlayerView | null,
  admin: boolean = role === "admin",
): boolean {
  if (admin) return true;
  // The role check is not redundant with the seat check. A spectator
  // never matches a seat of its own today, so `viewerSeat` is null
  // for one — but that is a property of how the caller finds the
  // seat, not a rule, and the server's predicate names the role
  // explicitly (auth.RolePlayer). Mirror it.
  return role === "player" && Boolean(seat?.is_host);
}

// --- the settings panel (ADR 0075 §2.5) -----------------------------
//
// Everything below is what the panel needs to render and what it is
// allowed to send. It lives here rather than in the component because
// the panel has two hosts — the lobby page, which PATCHes over HTTP,
// and the in-game menu, which sends the `set_table_settings` action
// over the socket — and both must agree about ranges, labels and
// which control is locked. A rule written twice is a rule that will
// eventually be written differently.

// A partial update. The wire body IS this object: only the fields
// present are applied, which is the difference between turning
// spawning on and resetting the undo limit as a side effect.
export type TableSettingsPatch = Partial<TableSettingsView>;

// The server's ranges (game/settings.go). Mirrored so a control can
// refuse a value before it becomes a 400 the player has to read.
export const MIN_STARTING_LIFE = 1;
export const MAX_STARTING_LIFE = 999;
export const MIN_COMMANDER_DAMAGE = 1;
export const MAX_COMMANDER_DAMAGE = 99;
// The engine accepts any budget from UNDO_UNLIMITED up. The upper
// bound is the client's own: past a couple of dozen take-backs per
// turn the number has stopped meaning anything and "unlimited" is the
// honest setting.
export const MAX_UNDO_LIMIT = 20;

// DEFAULT_TABLE_SETTINGS mirrors game.DefaultTableSettings. Used when
// a snapshot carries no `settings` at all — an older server, or a
// frame captured before S35 — so the panel renders the truth about
// what that table is doing rather than a row of blanks.
export const DEFAULT_TABLE_SETTINGS: TableSettingsView = {
  undo_limit: 1,
  undo_scope: "own",
  starting_life: 40,
  commander_damage: 21,
  bot_pace: "normal",
  allow_spawn: false,
  free_mulligans: 0,
  away_after: 3,
};

// ADR 0177 §7: the away time, in minutes, 0 for never; the engine's
// game.MaxAwayAfter.
export const MAX_AWAY_AFTER_MINUTES = 30;

// Free mulligans (#3387): -1 is unlimited, otherwise 0..7, the
// engine's game.MaxFreeMulligans.
export const FREE_MULLIGANS_UNLIMITED = -1;
export const MAX_FREE_MULLIGANS = 7;

/** The free-mulligans setting in words, for the panel's hint. */
export function describeFreeMulligans(n: number | undefined): string {
  if (n === FREE_MULLIGANS_UNLIMITED) return "Every mulligan is free: nothing goes to the bottom.";
  if (!n) {
    return "The rules: one free mulligan in a game of three or more, none at two players.";
  }
  const which = n === 1 ? "The first mulligan is" : `The first ${n} mulligans are`;
  return `${which} free at any table size, then each one costs a card.`;
}

// ADR 0143 §2.6: the pace of the table on screen, for Settings →
// Gameplay → Reading time. Game.svelte sets it from every frame and
// clears it on the way out, so it is null outside a game.
const tablePace = guardedWritable<TableSettingsView["bot_pace"] | null>(null, "currentTablePace");
export const currentTablePace: Readable<TableSettingsView["bot_pace"] | null> = {
  subscribe: tablePace.subscribe,
};
export function setCurrentTablePace(p: TableSettingsView["bot_pace"] | null): void {
  tablePace.set(p);
}

/**
 * The table card's one-line summary of its rules (ADR 0212 §5, which
 * replaced #3499's differences-only line): the starting life and the
 * undos always, then what else differs from the defaults in the order a
 * player cares about, or "standard rules" when nothing else does:
 * "40 life · 1 undo · standard rules".
 */
export function settingsSummary(s: TableSettingsView): string {
  const d = DEFAULT_TABLE_SETTINGS;
  const format = formatOf(s.format);
  const undos = isUnlimitedUndo(s.undo_limit)
    ? "unlimited undos"
    : s.undo_limit === 0
      ? "no undos"
      : `${s.undo_limit} undo${s.undo_limit === 1 ? "" : "s"}`;
  const rest: string[] = [];
  if (format.commanderDamage && s.commander_damage !== d.commander_damage) {
    rest.push(`${s.commander_damage} commander damage`);
  }
  if (s.undo_scope === "host_any") rest.push("host can undo anyone");
  const free = s.free_mulligans ?? 0;
  if (free === FREE_MULLIGANS_UNLIMITED) rest.push("every mulligan free");
  else if (free > 0) rest.push(`${free} free mulligan${free === 1 ? "" : "s"}`);
  if (s.bot_pace !== d.bot_pace) rest.push(`${s.bot_pace} pace`);
  if (s.allow_spawn) rest.push("spawning on");
  // ADR 0248, 0250, 0252: how the table is seated.
  if (s.two_headed_giant) rest.push(L.twoHeadedGiantSetting);
  if (s.emperor) rest.push(L.emperorSetting);
  if (s.star) rest.push(L.starSetting);
  if (s.planechase) rest.push("Planechase");
  // ADR 0232 and its Rank cards amendment.
  if (s.vanguard) rest.push("Vanguard");
  if (s.ranks) rest.push("Rank cards");
  // Seam S7-32.
  if (s.casual) rest.push("casual: any card");
  // ADR 0222 §3.
  if (s.best_of === 3) rest.push("best of three");
  // ADR 0222 §1: another format leads with its name, and has no
  // "standard rules" filler, which would read as the format's name.
  if (format.id !== "commander") {
    return [format.name, `${s.starting_life} life`, undos, ...rest].join(" · ");
  }
  return [`${s.starting_life} life`, undos, ...(rest.length > 0 ? rest : ["standard rules"])].join(
    " · ",
  );
}

/**
 * What the table settings cover, for a control's tooltip: "undos,
 * starting life, commander damage, table pace, spawning". Commander
 * damage is left out where no seat has a commander (ADR 0222 slice 1),
 * and in a format that doesn't count it, Oathbreaker (#10219).
 */
export function settingsTopics(commanders: boolean, life = "starting life"): string {
  return [
    "undos",
    life,
    ...(commanders ? ["commander damage"] : []),
    "table pace",
    "spawning",
  ].join(", ");
}

/** The table's settings, or the defaults when the frame has none. */
export function tableSettingsOf(view: GameView | null | undefined): TableSettingsView {
  return view?.settings ?? DEFAULT_TABLE_SETTINGS;
}

// A choice a segmented control or a select offers: the wire value,
// the words on the control, and the sentence under it. The hint is
// written for a player, not for an engineer — "the host can take back
// anyone's move", never "UndoScopeHostAny".
export interface SettingChoice<T extends string> {
  value: T;
  label: string;
  hint: string;
}

export const UNDO_SCOPE_CHOICES: SettingChoice<TableSettingsView["undo_scope"]>[] = [
  {
    value: "own",
    label: "Their own",
    hint: "Each player can only take back their own moves.",
  },
  {
    value: "host_any",
    label: "Host can undo anyone",
    hint: "The host can also take back somebody else's move — useful when one seat has wandered off.",
  },
];

export const BOT_PACE_CHOICES: SettingChoice<TableSettingsView["bot_pace"]>[] = [
  // ADR 0143 §2.6: the table pace (the wire still calls it bot_pace)
  // sets how long another player's spell stays on the stack before
  // auto-pass lets it resolve, for people and bots alike
  // (stackHold.ts STACK_HOLD_BY_PACE, aiseat's botPacePresets: fast 0,
  // normal 2 s, slow 3 s), and how long bots think.
  {
    value: "fast",
    label: "Fast",
    hint: "Spells resolve as soon as everyone has passed, and bots answer almost immediately. Good for testing.",
  },
  {
    value: "normal",
    label: "Normal",
    hint: "Other players' spells stay on the stack for 2 s before auto-pass lets them resolve, for people and bots alike. Bots think for about a second.",
  },
  {
    value: "slow",
    label: "Slow",
    hint: "Other players' spells stay on the stack for 3 s, and bots take their time, so the table can follow along.",
  },
];

/**
 * The undo budget in words, for the line under the control. The
 * numbers do not read as sentences on their own: -1 is not "minus one
 * take-back" and 0 is not "no limit".
 */
export function describeUndoLimit(n: number): string {
  if (isUnlimitedUndo(n)) return "Unlimited take-backs. Nothing is ever refused.";
  if (n === 0) return "Undo is off. Nobody can take a move back.";
  if (n === 1) return "One take-back per player, per turn.";
  return `${n} take-backs per player, per turn.`;
}

/**
 * True once starting life is fixed (ADR 0075 §2.3). The value has
 * already been dealt out, and rewriting life totals mid-game would be
 * a different, sneakier feature — the server answers 422, so the
 * control is disabled rather than offering the click.
 *
 * Anything that is not the lobby counts, an ended game included: a
 * finished table has nothing to deal.
 */
export function startingLifeLocked(state: string | undefined | null): boolean {
  return state !== "lobby";
}

/**
 * The reason a patch cannot be sent, or null when it can. Mirrors
 * game.SettingsPatch.Validate plus the one state rule the engine adds
 * on top; the server is still the authority, and this exists so an
 * out-of-range number is caught under the control that produced it.
 */
export function settingsPatchError(
  patch: TableSettingsPatch,
  state?: string | null,
): string | null {
  if (patch.undo_limit !== undefined) {
    const n = patch.undo_limit;
    if (!Number.isInteger(n) || n < UNDO_UNLIMITED) {
      return `An undo limit is ${UNDO_UNLIMITED} for unlimited, or 0 and up.`;
    }
  }
  if (patch.starting_life !== undefined) {
    const n = patch.starting_life;
    if (!Number.isInteger(n) || n < MIN_STARTING_LIFE || n > MAX_STARTING_LIFE) {
      return `Starting life is ${MIN_STARTING_LIFE}–${MAX_STARTING_LIFE}.`;
    }
    if (startingLifeLocked(state)) {
      return "The game has already started, so starting life is fixed. Use the life controls on each seat.";
    }
  }
  // #3387: the mulligan window opens at Start, so free mulligans are
  // fixed from then on, like starting life.
  if (patch.free_mulligans !== undefined) {
    const n = patch.free_mulligans;
    if (!Number.isInteger(n) || n < FREE_MULLIGANS_UNLIMITED || n > MAX_FREE_MULLIGANS) {
      return `Free mulligans are ${FREE_MULLIGANS_UNLIMITED} for unlimited, or 0–${MAX_FREE_MULLIGANS}.`;
    }
    if (startingLifeLocked(state)) {
      return "The game has already started, so free mulligans are fixed.";
    }
  }
  // ADR 0216 §1: the planar deck is built at Start, so Planechase is
  // fixed from then on, like free mulligans.
  if (patch.planechase !== undefined && startingLifeLocked(state)) {
    return "The game has already started, so Planechase is fixed.";
  }
  // ADR 0232 §1: both are dealt at Start.
  if (patch.vanguard !== undefined && startingLifeLocked(state)) {
    return "The game has already started, so Vanguard is fixed.";
  }
  if (patch.ranks !== undefined && startingLifeLocked(state)) {
    return "The game has already started, so Rank cards are fixed.";
  }
  // Seam S7-32: the decks were checked against it at Start.
  if (patch.casual !== undefined && startingLifeLocked(state)) {
    return "The game has already started, so Casual is fixed.";
  }
  // ADR 0222 §3: the match length is fixed once its first game starts.
  if (patch.best_of !== undefined) {
    if (patch.best_of !== 1 && patch.best_of !== 3)
      return "A match is best of one or best of three.";
    if (startingLifeLocked(state)) {
      return "The game has already started, so the match length is fixed.";
    }
  }
  // ADR 0222 §1: the format is chosen when the table is made.
  if (patch.format !== undefined && startingLifeLocked(state)) {
    return "The game has already started, so the format is fixed.";
  }
  if (patch.away_after !== undefined) {
    const n = patch.away_after;
    if (!Number.isInteger(n) || n < 0 || n > MAX_AWAY_AFTER_MINUTES) {
      return `The away time is 0 for never, or 1–${MAX_AWAY_AFTER_MINUTES} minutes.`;
    }
  }
  if (patch.commander_damage !== undefined) {
    const n = patch.commander_damage;
    if (!Number.isInteger(n) || n < MIN_COMMANDER_DAMAGE || n > MAX_COMMANDER_DAMAGE) {
      return `Commander damage is ${MIN_COMMANDER_DAMAGE}–${MAX_COMMANDER_DAMAGE}.`;
    }
  }
  return null;
}

/**
 * The fields of `next` that differ from `current`. The panel applies
 * a field at a time, so this is mostly a guard against sending a
 * patch for a control the user opened and closed again: a no-op patch
 * is accepted by the server but still commits a frame and wakes every
 * connected client.
 */
export function settingsDiff(
  current: TableSettingsView,
  next: TableSettingsPatch,
): TableSettingsPatch {
  const out: TableSettingsPatch = {};
  for (const key of Object.keys(next) as (keyof TableSettingsView)[]) {
    const v = next[key];
    if (v !== undefined && v !== current[key]) {
      // The cast is the price of iterating a union of six field
      // types; every value came out of `next` under the same key.
      (out as Record<string, unknown>)[key] = v;
    }
  }
  return out;
}

/**
 * True when the viewer may open the spawner: BOTH gates the server
 * checks (ADR 0075 §2.4). Offering it on one of them produces a
 * button whose 403 explains a rule the player could have been shown
 * instead.
 */
export function canSpawn(
  role: PrincipalRole | undefined,
  seat: PlayerView | null,
  settings: TableSettingsView,
  admin: boolean = role === "admin",
): boolean {
  return canManageTable(role, seat, admin) && settings.allow_spawn;
}

/**
 * True while the table should be wearing the "spawning on" badge.
 *
 * Deliberately not gated on who is looking. The badge exists FOR the
 * opponents: a Treasure that came from nowhere is indistinguishable
 * from a real one, and the table's answer to that is that everybody
 * can see the switch is on and every use is in the log.
 */
export function spawningVisible(settings: TableSettingsView): boolean {
  return settings.allow_spawn;
}

// --- the spawner (ADR 0075 §2.4) ------------------------------------

export type SpawnZone = "battlefield" | "hand" | "graveyard" | "exile" | "library" | "command";

export const SPAWN_ZONES: SpawnZone[] = [
  "battlefield",
  "hand",
  "graveyard",
  "exile",
  "library",
  "command",
];

/**
 * The zones a spawn of this kind may target.
 *
 * A token may only go to the battlefield: CR 704.5d removes it from
 * every other zone at the next state-based action check, so spawning
 * one into a hand appears to work and then silently undoes itself.
 * The server refuses it (400); this keeps the option off the menu.
 */
export function spawnZonesFor(kind: "card" | "token"): SpawnZone[] {
  return kind === "token" ? ["battlefield"] : SPAWN_ZONES;
}
