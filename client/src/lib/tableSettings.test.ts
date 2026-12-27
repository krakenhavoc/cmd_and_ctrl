import { describe, expect, it } from "vitest";
import type { PlayerView } from "./protocol";
import {
  DEFAULT_TABLE_SETTINGS,
  UNDO_UNLIMITED,
  canManageTable,
  formatUndoCount,
  hasUndoBudget,
  isUnlimitedUndo,
  settingsPatchError,
  settingsSummary,
  undoBlockedReason,
} from "./tableSettings";

// ADR 0212 §5: the table card's settings summary always names the
// starting life and the undos, then what else differs.
describe("settingsSummary", () => {
  it("says standard rules after life and undos for the defaults", () => {
    expect(settingsSummary(DEFAULT_TABLE_SETTINGS)).toBe("40 life · 1 undo · standard rules");
    expect(settingsSummary({ ...DEFAULT_TABLE_SETTINGS, free_mulligans: undefined })).toBe(
      "40 life · 1 undo · standard rules",
    );
  });

  it("always prints the first two parts, then each other change in a fixed order", () => {
    expect(
      settingsSummary({
        ...DEFAULT_TABLE_SETTINGS,
        allow_spawn: true,
        undo_limit: 0,
        starting_life: 30,
        bot_pace: "slow",
      }),
    ).toBe("30 life · no undos · slow pace · spawning on");
    expect(settingsSummary({ ...DEFAULT_TABLE_SETTINGS, starting_life: 20 })).toBe(
      "20 life · 1 undo · standard rules",
    );
  });

  it("words the undo budget and mulligans", () => {
    const s = DEFAULT_TABLE_SETTINGS;
    const rest = (t: string) => `40 life · 1 undo · ${t}`;
    expect(settingsSummary({ ...s, undo_limit: UNDO_UNLIMITED })).toBe(
      "40 life · unlimited undos · standard rules",
    );
    expect(settingsSummary({ ...s, undo_limit: 3 })).toBe("40 life · 3 undos · standard rules");
    expect(settingsSummary({ ...s, undo_scope: "host_any" })).toBe(rest("host can undo anyone"));
    expect(settingsSummary({ ...s, free_mulligans: 1 })).toBe(rest("1 free mulligan"));
    expect(settingsSummary({ ...s, free_mulligans: -1 })).toBe(rest("every mulligan free"));
    expect(settingsSummary({ ...s, commander_damage: 15 })).toBe(rest("15 commander damage"));
  });
});

// ADR 0075 §2.2/§2.3. Two properties, and the first one is the bug
// this module exists to prevent: under an unlimited budget the server
// reports -1 remaining on every seat, so every naive `remaining <= 0`
// check greys the Undo button on the table with the most undos.

function seat(over: Partial<PlayerView> = {}): PlayerView {
  return { id: "p1", name: "Alice", ...over } as PlayerView;
}

describe("isUnlimitedUndo", () => {
  it("is true for -1 and below, false for a real budget", () => {
    expect(isUnlimitedUndo(UNDO_UNLIMITED)).toBe(true);
    expect(isUnlimitedUndo(-2)).toBe(true);
    expect(isUnlimitedUndo(0)).toBe(false);
    expect(isUnlimitedUndo(3)).toBe(false);
  });

  it("is false for a missing value — absent is not unlimited", () => {
    expect(isUnlimitedUndo(undefined)).toBe(false);
    expect(isUnlimitedUndo(null)).toBe(false);
  });
});

describe("formatUndoCount", () => {
  it("renders an unlimited budget as ∞ and anything else as its number", () => {
    expect(formatUndoCount(UNDO_UNLIMITED)).toBe("∞");
    expect(formatUndoCount(0)).toBe("0");
    expect(formatUndoCount(3)).toBe("3");
    expect(formatUndoCount(undefined)).toBe("0");
  });
});

describe("hasUndoBudget", () => {
  it("lets an unlimited table undo although it reports -1 remaining", () => {
    expect(hasUndoBudget(seat({ undos_remaining: UNDO_UNLIMITED }), false)).toBe(true);
  });

  it("refuses an exhausted seat and allows one with budget", () => {
    expect(hasUndoBudget(seat({ undos_remaining: 0 }), false)).toBe(false);
    expect(hasUndoBudget(seat({ undos_remaining: 1 }), false)).toBe(true);
  });

  it("lets the admin through regardless — they bypass the budget", () => {
    expect(hasUndoBudget(seat({ undos_remaining: 0 }), true)).toBe(true);
    expect(hasUndoBudget(null, true)).toBe(true);
  });

  it("refuses a viewer with no seat", () => {
    expect(hasUndoBudget(null, false)).toBe(false);
  });
});

describe("canManageTable", () => {
  it("is the host or the admin, and nobody else", () => {
    expect(canManageTable("player", seat({ is_host: true }))).toBe(true);
    expect(canManageTable("admin", null)).toBe(true);
    expect(canManageTable("player", seat({ is_host: false }))).toBe(false);
    expect(canManageTable("player", seat())).toBe(false);
    expect(canManageTable("spectator", seat({ is_host: true }))).toBe(false);
    expect(canManageTable("identified", null)).toBe(false);
    expect(canManageTable(undefined, null)).toBe(false);
  });
});

// #2963: the dock offered "Undo 1" while the server refused the undo
// because the most recent action was not the viewer's.
describe("undoBlockedReason", () => {
  it("is null when the stack allows it and budget is left", () => {
    expect(undoBlockedReason(seat({ undos_remaining: 1 }), false)).toBeNull();
    expect(undoBlockedReason(seat({ undos_remaining: UNDO_UNLIMITED }), false)).toBeNull();
  });

  it("names the stack's reason even with budget left", () => {
    const nothing = undoBlockedReason(seat({ undos_remaining: 1, undo_blocked: "nothing" }), false);
    expect(nothing).toContain("nothing to undo");
    const theirs = undoBlockedReason(
      seat({ undos_remaining: 1, undo_blocked: "not_yours" }),
      false,
    );
    expect(theirs).toContain("only undo your own most recent action");
    const over = undoBlockedReason(seat({ undos_remaining: 1, undo_blocked: "game_over" }), false);
    expect(over).toContain("game is over");
  });

  it("names the spent budget when the stack allows it", () => {
    expect(undoBlockedReason(seat({ undos_remaining: 0 }), false)).toContain("no undos remaining");
  });

  it("never blocks an unseated admin", () => {
    expect(undoBlockedReason(null, true)).toBeNull();
    expect(undoBlockedReason(seat({ undo_blocked: "not_yours" }), true)).toBeNull();
  });

  // ADR 0194: a bot's move, and anything older than the last eight
  // actions, is refused for everyone, the admin included.
  it("names a barrier for everyone, admin included", () => {
    for (const admin of [false, true]) {
      expect(
        undoBlockedReason(seat({ undos_remaining: 1, undo_blocked: "past_bot" }), admin),
      ).toContain("a bot has acted since");
      expect(
        undoBlockedReason(seat({ undos_remaining: 1, undo_blocked: "too_deep" }), admin),
      ).toContain("only goes back 8 actions");
    }
  });
});

// ADR 0216 §1: Planechase is chosen in the lobby and fixed at Start.
describe("Planechase setting", () => {
  it("is refused once the game has started, and allowed in the lobby", () => {
    expect(settingsPatchError({ planechase: true }, "lobby")).toBeNull();
    expect(settingsPatchError({ planechase: false }, "active")).toMatch(/Planechase is fixed/);
  });

  it("joins the settings summary when on", () => {
    expect(settingsSummary({ ...DEFAULT_TABLE_SETTINGS, planechase: true })).toContain(
      "Planechase",
    );
    expect(settingsSummary(DEFAULT_TABLE_SETTINGS)).not.toContain("Planechase");
  });
});

// Seam S7-32: Casual is chosen in the lobby and fixed at Start.
describe("Casual setting", () => {
  it("is refused once the game has started, and allowed in the lobby", () => {
    expect(settingsPatchError({ casual: true }, "lobby")).toBeNull();
    expect(settingsPatchError({ casual: false }, "active")).toMatch(/Casual is fixed/);
  });

  it("joins the settings summary when on", () => {
    expect(settingsSummary({ ...DEFAULT_TABLE_SETTINGS, casual: true })).toContain(
      "casual: any card",
    );
    expect(settingsSummary(DEFAULT_TABLE_SETTINGS)).not.toContain("casual");
  });
});

// ADR 0232 §1 (#8970): both options are chosen in the lobby and dealt at Start.
describe("Vanguard and Rank cards settings", () => {
  it("are fixed once the game starts", () => {
    expect(settingsPatchError({ vanguard: true, ranks: true }, "lobby")).toBeNull();
    expect(settingsPatchError({ vanguard: false }, "active")).toMatch(/Vanguard is fixed/);
    expect(settingsPatchError({ ranks: false }, "active")).toMatch(/Rank cards are fixed/);
  });

  it("are named in the settings line only when on", () => {
    const on = settingsSummary({ ...DEFAULT_TABLE_SETTINGS, vanguard: true, ranks: true });
    expect(on).toContain("Vanguard · Rank cards");
    expect(on).not.toContain("standard rules");
    expect(settingsSummary(DEFAULT_TABLE_SETTINGS)).toContain("standard rules");
  });
});
