import { describe, expect, it } from "vitest";

import {
  ALL_LOG_KINDS,
  entrySeats,
  filterBySeat,
  groupLog,
  logCountText,
  logIcon,
  logTone,
  PUBLIC_LOG_MAX,
  seatName,
} from "./gameLog";
import { ICONS } from "./icons";
import type { GameView, LogEvent, LogKind } from "./protocol";

let seq = 0;
function entry(kind: LogKind, text: string, extra: Partial<LogEvent> = {}): LogEvent {
  seq += 1;
  return { seq, kind, seat: 0, text, ...extra };
}

function step(turn: number, seat: number, name: string): LogEvent {
  return entry("step", `Turn ${turn} — P${seat + 1} · ${name}`, { seat, turn, step: name });
}

describe("groupLog", () => {
  it("folds entries into the step they happened in", () => {
    const groups = groupLog([
      step(1, 0, "precombat main"),
      entry("cast", "P1 cast Llanowar Elves"),
      entry("resolve", "Llanowar Elves resolved"),
      step(1, 0, "declare attackers"),
      entry("attack", "Grizzly Bears attacks P2", { target_seat: 1 }),
    ]);
    expect(groups).toHaveLength(2);
    expect(groups[0].header).toContain("precombat main");
    expect(groups[0].entries.map((e) => e.kind)).toEqual(["cast", "resolve"]);
    expect(groups[1].entries.map((e) => e.kind)).toEqual(["attack"]);
  });

  it("keeps entries that precede the first step in an unheaded block", () => {
    // The log is a ring, so the oldest entries it holds routinely have
    // no step announcement in front of them.
    const groups = groupLog([
      entry("draw", "P1 drew 7 cards", { amount: 7 }),
      step(2, 1, "upkeep"),
      entry("life", "P2 lost 1 life", { seat: 1, amount: -1 }),
    ]);
    expect(groups[0].header).toBeNull();
    expect(groups[0].seat).toBe(-1);
    expect(groups[0].entries).toHaveLength(1);
    expect(groups[1].header).toContain("upkeep");
  });

  it("drops empty step blocks but keeps the most recent one", () => {
    const groups = groupLog([
      step(3, 0, "upkeep"),
      step(3, 0, "draw"),
      entry("draw", "P1 drew a card", { amount: 1 }),
      step(3, 0, "precombat main"),
    ]);
    expect(groups.map((g) => g.header)).toEqual([
      expect.stringContaining("draw"),
      expect.stringContaining("precombat main"),
    ]);
  });

  it("returns nothing for an absent or empty log", () => {
    expect(groupLog(undefined)).toEqual([]);
    expect(groupLog([])).toEqual([]);
  });
});

describe("filterBySeat", () => {
  const log = [
    step(4, 0, "precombat main"),
    entry("cast", "P1 cast Bolt", { seat: 0 }),
    entry("damage", "Bolt dealt 3 damage to P2", { seat: 0, target_seat: 1 }),
    entry("draw", "P3 drew a card", { seat: 2 }),
  ];

  it("keeps entries that involve the seat, as actor or as target", () => {
    const mine = filterBySeat(log, 1);
    expect(mine.map((e) => e.kind)).toEqual(["step", "damage"]);
  });

  it("always keeps step entries, which are the only timestamps", () => {
    expect(filterBySeat(log, 3).map((e) => e.kind)).toEqual(["step"]);
  });

  it("passes everything through when no seat is selected", () => {
    expect(filterBySeat(log, null)).toHaveLength(log.length);
  });
});

describe("entrySeats", () => {
  it("lists actor and target without duplicating a self-targeting entry", () => {
    expect(entrySeats(entry("damage", "x", { seat: 2, target_seat: 2 }))).toEqual([2]);
    expect(entrySeats(entry("damage", "x", { seat: 2, target_seat: 0 }))).toEqual([2, 0]);
    expect(entrySeats(entry("resolve", "x", { seat: -1 }))).toEqual([]);
  });
});

describe("logTone", () => {
  it("has a tone for every kind the server can send", () => {
    const kinds: LogKind[] = [
      "step",
      "cast",
      "resolve",
      "fizzle",
      "counter",
      "zone",
      "draw",
      "life",
      "damage",
      "attack",
      "block",
      "no_blocks",
      "token",
      "sacrifice",
      "eliminated",
      "reveal",
      "roll",
      "flip",
      "choose_color",
      "choose_type",
      "choose_player",
    ];
    for (const k of kinds) expect(logTone(k)).toMatch(/^tone-/);
  });

  // ADR 0121 §3: an opening-roll line reads like the dice beside it;
  // who takes the first turn starts the turn structure, like a step.
  it("tones the opening roll like a roll and the starting player like a step", () => {
    expect(logTone("opening_roll")).toBe(logTone("roll"));
    expect(logTone("starting_player")).toBe("tone-step");
  });

  // ADR 0119 §5: the two stack-arrival kinds read like a cast.
  it("tones a trigger and an activation like a cast", () => {
    expect(logTone("trigger")).toBe("tone-cast");
    expect(logTone("activate")).toBe("tone-cast");
  });
});

describe("logIcon", () => {
  it("marks a trigger, an activation and a table roll, and nothing else", () => {
    expect(logIcon("trigger")).toBe("spark");
    expect(logIcon("activate")).toBe("bolt");
    expect(logIcon("activate_across")).toBe("bolt");
    expect(logIcon("table_roll")).toBe("die");
    for (const k of ALL_LOG_KINDS) {
      if (k === "trigger" || k === "activate" || k === "activate_across" || k === "table_roll")
        continue;
      expect(logIcon(k), k).toBeNull();
    }
  });

  it("names only icons the shared set has", () => {
    for (const k of ALL_LOG_KINDS) {
      const icon = logIcon(k);
      if (icon) expect(ICONS[icon], icon).toBeDefined();
    }
  });
});

describe("seatName", () => {
  const view = {
    seats: [
      { id: "a", name: "Aang" },
      { id: "b", name: "Katara" },
    ],
  } as unknown as GameView;

  it("resolves a seat index, and refuses the no-seat sentinel", () => {
    expect(seatName(view, 1)).toBe("Katara");
    expect(seatName(view, -1)).toBeNull();
    expect(seatName(view, 9)).toBeNull();
    expect(seatName(null, 0)).toBeNull();
  });
});

describe("logCountText", () => {
  const step = entry("step", "Turn 1");
  const mine = entry("cast", "Aang cast Opt");
  const theirs = entry("cast", "Katara cast Opt", { seat: 1 });

  it("counts the lines, not the turn headers", () => {
    expect(logCountText([], null)).toBe("0 entries");
    expect(logCountText([step, mine], null)).toBe("1 entry");
    expect(logCountText([step, mine, theirs], null)).toBe("2 entries");
  });

  it("says how many of them the filter shows", () => {
    expect(logCountText([step, mine, theirs, theirs], 0)).toBe("1 of 3");
  });

  it("says when older ones have gone", () => {
    const full = [step, mine, ...Array.from({ length: PUBLIC_LOG_MAX - 2 }, () => theirs)];
    expect(logCountText(full, null)).toBe("last 200");
    expect(logCountText(full, 0)).toBe("1 of last 200");
  });
});
