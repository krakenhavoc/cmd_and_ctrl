// gameMenu.ts — ADR 0111 Delivery PR 7 (S56, #1958), owner decision 3.
//
// The ⋯ menu holds what a player may do that does not move the turn
// on: the sandbox tools (draw, untap all, shuffle, mulligan to N), life
// history, table settings, spawn, the vote launcher, the way back to the
// lobby, and Concede with its confirm. For a seated player it is the
// last chip on the action dock's toggles row and opens upward. A viewer
// with no dock (a spectator, an admin with no seat here) keeps a smaller
// one on the command bar, opening downward: what they can read and where
// they can go, and nothing that acts on a seat.
//
// GameMenu.svelte draws it; this file is what Game.svelte hands it and
// the two small rules it applies.

import type { HandSort } from "./handOrder";
import type { RecordLoopEntry } from "./loopShortcut";
import { L } from "./labels";
import type { SpectatorLine } from "./api";
import type { ReportTarget } from "./moderation";

export interface GameMenuOptions {
  // A seat of the viewer's own at this table: the sandbox tools, the
  // vote launcher and Concede. False for a spectator or an unseated
  // admin, whose menu is life history, the table and navigation only.
  seated: boolean;
  // Concede is drawn disabled, not hidden, once it means nothing. The
  // sandbox tools and the vote launcher are hidden (#9501).
  eliminated?: boolean;
  // False where no seat has a commander (ADR 0222 slice 1): the Table
  // settings tooltip then leaves commander damage out. Absent is true.
  commanders?: boolean;
  // ADR 0167 §4: false while the viewer plays another seat's turn or
  // has theirs played for them. The server refuses every sandbox verb
  // to both players then, so the sandbox tools and the vote launcher
  // are not offered. Absent means true.
  sandbox?: boolean;
  gameEnded?: boolean;
  // The draw key, formatted for the item's key cap ("D"), or "".
  drawKey?: string;
  // "draw a card (D)" — the tooltip, from the dock's key-hint helper.
  drawTitle?: string;
  // ADR 0075 §2.1: the host or the admin. Everyone else may still OPEN
  // table settings, read-only.
  canManage: boolean;
  // Both of the spawn route's gates. The entry is absent, not
  // disabled, without them (ADR 0075 §2.5).
  spawnAvailable: boolean;
  // "Link Discord" (a navigation), or null when this viewer has no seat
  // of their own to link (lib/myGames.ts canLinkDiscord).
  discordLink?: { href: string; label: string } | null;
  // A signed-in identity: "My games".
  myGames: boolean;
  // ADR 0112 §2 item 9: an allowlisted person's admin switch, which
  // the table has no header to hold. `on` is whether admin mode is on
  // now; null for everyone else (the token included: it has no mode).
  adminMode?: { on: boolean } | null;
  onAdminMode?: () => void;
  // An open vote is the dock's request (ADR 0111 PR 5), so the launcher
  // stands down while one is open.
  voteOpen: boolean;
  // ADR 0121 §5 and §8: "Roll a d6", "Roll a d20" and "Flip a coin", for
  // a seat of the viewer's own still in an active game (the opening roll
  // and the mulligan included); null or absent otherwise. `ready` is
  // false for TABLE_ROLL_COOLDOWN_MS after the viewer's own table roll,
  // matching the server's rate, and the items are disabled until then.
  tableRoll?: { ready: boolean } | null;
  onTableRoll?: (die: TableDie) => void;
  // ADR 0193 §9 (first amendment): "Record loop", in the Table group.
  // Since the 2026-10-30 amendment (#4736) it is drawn for every viewer,
  // a spectator included: enabled for a seat still in an active game
  // with no loop standing (a prompt partway through a resolution
  // included), else disabled with its one-line reason
  // (loopShortcut.ts recordLoopEntry). Absent hides it.
  recordLoop?: RecordLoopEntry | null;
  onRecordLoop?: () => void;
  // #3016 (ADR 0018's eighth amendment): how many trigger orders the
  // viewer's seat asked to reuse this game. Above zero, the Table group
  // offers "Forget remembered trigger orders (N)", which forgets them
  // all (forget_trigger_order with no key). Zero or absent hides it.
  forgetTriggerOrders?: number;
  onForgetTriggerOrders?: () => void;
  // #3028: the Sort hand group, the one-time sorts (handOrder.ts), for
  // a seat of the viewer's own holding more than one card. The hand
  // has no button of its own. `sortKey` is the sortHand shortcut's
  // key cap, or "".
  sortHand?: boolean;
  sortKey?: string;
  onSortHand?: (key: HandSort) => void;
  // ADR 0125 §6: the Help group, after Table. "Tips for the table" and
  // "Keyboard shortcuts" for everyone; "Replay the tutorial" only on
  // this tab's practice table (`practice`). A real table offers no
  // "Practice game": it would take the player out of their seat.
  practice?: boolean;
  onTableTips?: () => void;
  onShortcuts?: () => void;
  onReplayTutorial?: () => void;
  // ADR 0143 §4.2: the sandbox jump to the next turn (`pass_turn`),
  // moved here from the dock, whose End turn walks every step instead.
  // Offered to the active seat only, the one the server lets send it.
  sandboxPassTurn?: boolean;
  onSandboxPassTurn?: () => void;
  onDraw: () => void;
  onUntapAll: () => void;
  onShuffle: () => void;
  onMulligan: (handSize: number) => void;
  onLifeHistory: () => void;
  onTableSettings: () => void;
  onSpawn: () => void;
  onMyGames: () => void;
  // What the way out is called; absent is "Back to lobby". A draft's
  // match goes back to its draft.
  backLabel?: string;
  onBack: () => void;
  // #2984: "Report a player...". The people the viewer can report (every
  // other human seat; lib/moderation.ts reportTargets). Empty or absent
  // hides the entry, so a table of one human and some bots offers none.
  reportTargets?: ReportTarget[];
  // Sends the report; rejects with the server's refusal, which the form
  // shows (lib/moderation.ts reportErrorMessage).
  // A report against a spectator passes "spectator" as the third
  // argument (#3113); a seat's report passes two.
  onReport?: (targetID: string, reason: string, kind?: "spectator") => Promise<void>;
  // #3113: who is watching. Reads GET /games/{id}/spectators when the
  // report form or the Spectators panel opens. Absent hides both the
  // spectators in the report form and the panel.
  loadSpectators?: () => Promise<SpectatorLine[]>;
  // The panel's remove buttons: the table host and admins (the server
  // lets the creator too, but only a seated viewer has this menu). Any
  // game state; a spectator is not in the game.
  canRemoveSpectators?: boolean;
  onRemoveSpectator?: (
    spectatorID: string,
    block: boolean,
  ) => Promise<{ blocked: boolean; spectators: SpectatorLine[] }>;
  // The teammates who go out with the viewer (teams.ts goesOutWith), as
  // the confirm names them: "Bo", "Bo and Di". Empty or absent when the
  // viewer leaves alone, as at every table without teams.
  goesOutToo?: string;
  // #9505: the concede confirmation says the player can take it back until
  // somebody else acts (concession.ts). Absent or false: it can't be undone.
  concessionUndoable?: boolean;
  // Called once the confirm is accepted.
  onConcede: () => void;
  // ADR 0222 §3: set at a table playing a best-of-three, whose concede
  // confirmation offers both: Concede concedes the game in play and the
  // match goes on; this concedes the whole match.
  onConcedeMatch?: () => void;
  onStartVote: (topic: string, options: string[]) => void;
}

// ADR 0121 §5: what roll_table_die rolls.
export type TableDie = "d6" | "d20" | "coin";

// The server takes one table roll per seat per 2 s and refuses the next
// with "wait for your last roll to land"; the menu waits the same 2 s.
export const TABLE_ROLL_COOLDOWN_MS = 2000;

// The ⋯ menu's table-roll items, in order. Their names are a contract
// (ADR 0121 §8, AGENTS.md "Labels are a contract").
export const TABLE_ROLL_ITEMS: readonly { die: TableDie; label: string }[] = [
  { die: "d6", label: L.rollD6 },
  { die: "d20", label: L.rollD20 },
  { die: "coin", label: L.flipCoin },
];

// A table-roll item's tooltip.
export function tableRollTitle(ready: boolean): string {
  return ready
    ? "for fun, at the table — everyone sees it land, and nothing in the game can trigger on it"
    : "wait for your last roll to land";
}

// The mulligan-to field's value, as the server takes it: a whole number
// of cards between 0 and 20.
export function clampMulligan(n: number): number {
  if (!Number.isFinite(n)) return 7;
  return Math.max(0, Math.min(20, Math.floor(n)));
}

// The vote launcher's "options, comma-separated" field. A vote needs a
// topic and at least two options; null means "not yet".
// The limits of a vote. Keep in step with server/internal/game/politics.go.
export const VOTE_TOPIC_MAX = 120;
export const VOTE_OPTION_MAX = 40;
export const VOTE_OPTIONS_MAX = 10;

/** Why a filled-in vote can't be sent as it is, or null. The question's length is the input's own maxlength. */
export function voteOptionsProblem(optionsText: string): string | null {
  const options = optionsText
    .split(",")
    .map((s) => s.trim())
    .filter(Boolean);
  if (options.length > VOTE_OPTIONS_MAX) return `Up to ${VOTE_OPTIONS_MAX} options.`;
  if (options.some((o) => [...o].length > VOTE_OPTION_MAX))
    return `Up to ${VOTE_OPTION_MAX} characters in each option.`;
  return null;
}

export function parseVote(
  topic: string,
  optionsText: string,
): { topic: string; options: string[] } | null {
  const t = topic.trim();
  const options = optionsText
    .split(",")
    .map((s) => s.trim())
    .filter(Boolean);
  if (!t || options.length < 2 || voteOptionsProblem(optionsText)) return null;
  return { topic: t, options };
}

// Why Concede is disabled, or its ordinary tooltip.
export function concedeTitle(o: Pick<GameMenuOptions, "eliminated" | "gameEnded">): string {
  if (o.eliminated) return "you are already eliminated";
  if (o.gameEnded) return "the game has ended";
  return "concede the game";
}
