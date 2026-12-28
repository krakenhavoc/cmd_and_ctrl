// tableSetup.ts — creating a table as a player, and the last setup
// (ADR 0110 §5 items 1–4, Delivery PR 7).
//
// Mirrors server/internal/lobby/setups.go (GET /me/setup, POST
// /games/{id}/setup, POST /games's `setup`) and player_tables.go.
// Hand-maintained, like myDecks.ts — update both sides in lockstep.
//
// The decisions live here rather than in Lobby.svelte for the reason
// myDecks.ts gives: "who sees the create form", "what does the last
// setup say" and "in what order are tablemates offered" are worth a
// test, and a `.svelte` file is the awkward place to write one.

import { isAdmin } from "./admin";
import { formatOf } from "./formats";
import { L } from "./labels";
import { matchLengthChip } from "./matchLength";
import { signedInUserID } from "./myGames";
import type { TableSettingsView } from "./protocol";
import type { Session } from "./session";
import type { Tablemate } from "./tablemates";
import { TWO_HEADED_GIANT_LIFE } from "./teams";

/** One bot seat in a setup, mirroring tablesetups.Bot. */
export interface SetupBot {
  tier: string;
  /** The curated deck id; empty for a bot that played a pasted list. */
  deck_id: string;
  name: string;
}

/**
 * The settings a setup carries: a complete PATCH /games/{id}/settings
 * body. A setup saved before a setting existed leaves it out: one with no
 * `format` is a Commander setup (ADR 0222 §1).
 */
export type SetupSettings = Partial<TableSettingsView> & {
  /**
   * The host set starting_life at a Two-Headed Giant table, whose teams
   * otherwise start at 30 (#9355).
   */
  starting_life_chosen?: boolean;
  /**
   * An Emperor table's layout (CR 809.6, ADR 0250 §12). The server saves
   * it in every setup but the lobby offers only two teams of three, so a
   * table's view does not carry it.
   */
  emperor_team_size?: number;
  emperor_teams?: number;
};

/** A remembered setup, as GET /me/setup serves it. */
export interface TableSetup {
  settings: SetupSettings;
  bots: SetupBot[];
  /** User ids of the other signed-in people who sat at that table. */
  tablemates: string[];
}

/** GET /me/setup. `setup` is null when the caller has none yet. */
export interface MySetupResponse {
  setup: TableSetup | null;
  game_id?: string;
  /** Unix milliseconds. */
  updated_at?: number;
}

/** One part of a setup that was not applied. */
export interface SetupSkip {
  name: string;
  reason: string;
}

/** What applying a setup did (POST /games's `setup`, POST /games/{id}/setup). */
export interface SetupResult {
  settings: boolean;
  bots_added: number;
  skipped: SetupSkip[];
}

/** The most open lobby tables one person may have (owner answer 2). */
export const MAX_OPEN_TABLES = 3;

/**
 * canCreateTables reports whether the lobby offers this session the
 * create form: any signed-in person (owner answer 2), or an admin. The
 * server decides (POST /games refuses a guest with 403); this only
 * keeps a guest from being offered a form that always fails.
 */
export function canCreateTables(s: Session | null | undefined): boolean {
  return isAdmin(s) || signedInUserID(s) !== null;
}

/** The defaults a new table starts with (game.DefaultTableSettings). */
const DEFAULTS = {
  commander_damage: 21,
  bot_pace: "normal",
};

/**
 * What each setting adds to setupSummary's line, "" for nothing (#8975).
 * Every setting has a row, so a new one cannot come back with a setup
 * unmentioned: the type refuses a missing row, and tableSetup.test.ts
 * reads the server's list. "options" are said before the bots, "rules"
 * after them, each in the order given here. A "quiet" one is deliberately
 * not said: undos and the away time change no rule of the game.
 */
type SettingLine = "quiet" | { group: "options" | "rules"; say: (s: SetupSettings) => string };

const option = (say: (s: SetupSettings) => string): SettingLine => ({ group: "options", say });
const rule = (say: (s: SetupSettings) => string): SettingLine => ({ group: "rules", say });

export const SETUP_LINES: Record<keyof Required<SetupSettings>, SettingLine> = {
  // ADR 0222 §1: a setup of another format says so first, and its
  // starting life is compared with that format's.
  format: option((s) => {
    const format = formatOf(s.format);
    return format.id === "commander" ? "" : format.name;
  }),
  best_of: option((s) => matchLengthChip(s.best_of)),
  two_headed_giant: option((s) => (s.two_headed_giant ? L.twoHeadedGiantSetting : "")),
  emperor: option((s) => (s.emperor ? L.emperorSetting : "")),
  star: option((s) => (s.star ? L.starSetting : "")),
  planechase: option((s) => (s.planechase ? L.planechaseSetting : "")),
  archenemy: option((s) => (s.archenemy ? L.archenemySetting : "")),
  vanguard: option((s) => (s.vanguard ? L.vanguardSetting : "")),
  ranks: option((s) => (s.ranks ? L.ranksSetting : "")),
  casual: option((s) => (s.casual ? L.casualSetting : "")),
  starting_life: rule((s) => {
    const life = s.starting_life;
    const format = formatOf(s.format).startingLife;
    if (life === undefined) return "";
    if (s.two_headed_giant) {
      // The format's own number was not chosen unless the setup says so.
      if (life === TWO_HEADED_GIANT_LIFE) return "";
      if (life === format && !s.starting_life_chosen) return "";
    } else if (life === format) return "";
    return `starting life ${life}`;
  }),
  // Said with starting_life.
  starting_life_chosen: "quiet",
  commander_damage: rule((s) =>
    formatOf(s.format).hasCommander &&
    s.commander_damage !== undefined &&
    s.commander_damage !== DEFAULTS.commander_damage
      ? `commander damage ${s.commander_damage}`
      : "",
  ),
  bot_pace: rule((s) =>
    s.bot_pace !== undefined && s.bot_pace !== DEFAULTS.bot_pace ? `${s.bot_pace} table pace` : "",
  ),
  allow_spawn: rule((s) => (s.allow_spawn === true ? "spawning on" : "")),
  free_mulligans: rule((s) => {
    if (s.free_mulligans === -1) return "unlimited free mulligans";
    const n = s.free_mulligans ?? 0;
    return n > 0 ? `${n} free mulligan${n === 1 ? "" : "s"}` : "";
  }),
  // ADR 0250 §12: larger Emperor teams aren't offered yet, so a setup
  // holds only the default layout, which says nothing.
  emperor_team_size: "quiet",
  emperor_teams: "quiet",
  undo_limit: "quiet",
  undo_scope: "quiet",
  away_after: "quiet",
};

function settingLines(s: SetupSettings, group: "options" | "rules"): string[] {
  return Object.values(SETUP_LINES)
    .map((line) => (line !== "quiet" && line.group === group ? line.say(s) : ""))
    .filter(Boolean);
}

/**
 * setupSummary is the one line the create form shows beside "Use my
 * last setup": the format and every table option it has on, the bots,
 * then any other setting that differs from a new table's default
 * (SETUP_LINES). `deckName` turns a curated deck id into its name.
 */
export function setupSummary(
  setup: TableSetup,
  deckName: (id: string) => string = (id) => id,
): string {
  const s = setup.settings ?? {};
  const parts = settingLines(s, "options");
  const bots = setup.bots ?? [];
  if (bots.length === 0) {
    parts.push("no bots");
  } else {
    const names = bots.map((b) => {
      const deck = b.deck_id ? deckName(b.deck_id) : "";
      return deck ? `${b.name} (${b.tier}, ${deck})` : `${b.name} (${b.tier})`;
    });
    parts.push(`${bots.length} bot${bots.length === 1 ? "" : "s"}: ${names.join(", ")}`);
  }
  parts.push(...settingLines(s, "rules"));
  return parts.join(" · ");
}

/**
 * setupResultMessage says what applying a setup did, in one line, with
 * every skipped part and its reason. Empty when there is nothing to say.
 */
export function setupResultMessage(res: SetupResult | null | undefined): string {
  if (!res) return "";
  const done: string[] = [];
  if (res.settings) done.push("table settings applied");
  if (res.bots_added > 0)
    done.push(`${res.bots_added} bot${res.bots_added === 1 ? "" : "s"} added`);
  const skipped = (res.skipped ?? []).map((s) => `${s.name}: ${s.reason}`);
  const out: string[] = [];
  if (done.length > 0) out.push(`Last setup: ${done.join(", ")}.`);
  if (skipped.length > 0) out.push(`Skipped ${skipped.join("; ")}.`);
  return out.join(" ");
}

/** One row of the create flow's tablemate list. */
export interface OrderedTablemate {
  mate: Tablemate;
  /** They sat at the table the last setup came from. */
  atLastTable: boolean;
}

/**
 * orderTablemates puts the people from the last setup first, marked
 * "at your last table", then everyone else in the server's order
 * (newest shared table first). Each group keeps the server's order.
 */
export function orderTablemates(
  mates: Tablemate[],
  lastTable: readonly string[] | null | undefined,
): OrderedTablemate[] {
  const first = new Set(lastTable ?? []);
  const top: OrderedTablemate[] = [];
  const rest: OrderedTablemate[] = [];
  for (const mate of mates) {
    if (first.has(mate.user_id)) top.push({ mate, atLastTable: true });
    else rest.push({ mate, atLastTable: false });
  }
  return [...top, ...rest];
}
