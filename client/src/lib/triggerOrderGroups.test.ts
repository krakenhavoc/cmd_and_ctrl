// triggerOrderGroups.test.ts — #8084: a wipe's trigger batch reads as a
// few grouped rows with counts, and a row or one trigger moves to the
// front in one click. The order sent still names every trigger once.

import { describe, expect, it } from "vitest";

import type { ReplacementOptionView } from "./protocol";
import {
  GROUP_MIN_TRIGGERS,
  isAtFront,
  moveToFront,
  runPosition,
  shouldGroup,
  toggleRun,
  triggerRuns,
} from "./triggerOrderGroups";

const SOURCES: Record<string, string> = {};
const opt = (id: string, label: string, source: string, row?: number): ReplacementOptionView => {
  SOURCES[id] = source;
  return { id, label, source_card_id: `card-${id}`, row };
};
const sourceOf = (o: ReplacementOptionView): string => SOURCES[o.id] ?? "";

// Four Blood Artists, a Grave Pact and two Zulaport Cutthroats.
const artists = ["a1", "a2", "a3", "a4"].map((id) => opt(id, "Drain 1", "Blood Artist"));
const pact = opt("gp", "Each other player sacrifices a creature", "Grave Pact");
const zulas = ["z1", "z2"].map((id) => opt(id, "Drain 1", "Zulaport Cutthroat"));
const batch = [...artists, pact, ...zulas];
const allIDs = batch.map((o) => o.id);

describe("shouldGroup", () => {
  it("groups a long batch with a repeat", () => {
    expect(batch.length).toBeGreaterThanOrEqual(GROUP_MIN_TRIGGERS);
    expect(shouldGroup(batch, sourceOf)).toBe(true);
  });

  it("keeps a short batch as it is", () => {
    expect(shouldGroup(batch.slice(0, GROUP_MIN_TRIGGERS - 1), sourceOf)).toBe(false);
  });

  it("keeps a long batch with no repeat as it is", () => {
    const distinct = Array.from({ length: 8 }, (_, i) => opt(`d${i}`, `Effect ${i}`, `Card ${i}`));
    expect(shouldGroup(distinct, sourceOf)).toBe(false);
  });

  it("the same text from different cards is not a repeat", () => {
    const mixed = [
      artists[0],
      zulas[0],
      ...Array.from({ length: 5 }, (_, i) => opt(`m${i}`, "x", `C${i}`)),
    ];
    expect(shouldGroup(mixed, sourceOf)).toBe(false);
  });
});

describe("triggerRuns", () => {
  it("merges consecutive identical triggers into one row with a count", () => {
    const runs = triggerRuns(allIDs, batch, sourceOf);
    expect(runs.map((r) => [r.source, r.ids.length, runPosition(r)])).toEqual([
      ["Blood Artist", 4, "1–4"],
      ["Grave Pact", 1, "5"],
      ["Zulaport Cutthroat", 2, "6–7"],
    ]);
  });

  it("an order that splits a kind shows it as two rows, truthfully", () => {
    const runs = triggerRuns(["a1", "a2", "gp", "a3", "a4", "z1", "z2"], batch, sourceOf);
    expect(runs.map((r) => [r.source, r.ids])).toEqual([
      ["Blood Artist", ["a1", "a2"]],
      ["Grave Pact", ["gp"]],
      ["Blood Artist", ["a3", "a4"]],
      ["Zulaport Cutthroat", ["z1", "z2"]],
    ]);
  });

  it("triggers not placed yet are one row per kind, after the placed ones", () => {
    const runs = triggerRuns(["gp", "a2"], batch, sourceOf);
    expect(runs.map((r) => [r.source, r.ids, r.placed, runPosition(r)])).toEqual([
      ["Grave Pact", ["gp"], true, "1"],
      ["Blood Artist", ["a2"], true, "2"],
      ["Blood Artist", ["a1", "a3", "a4"], false, "·"],
      ["Zulaport Cutthroat", ["z1", "z2"], false, "·"],
    ]);
  });

  it("different remembered-order rows are not merged", () => {
    const rowed = [
      opt("r1", "Drain 1", "Blood Artist", 1),
      opt("r2", "Drain 1", "Blood Artist", 2),
    ];
    expect(triggerRuns(["r1", "r2"], rowed, sourceOf)).toHaveLength(2);
  });

  // #9447: a Two-Headed Giant team's batch holds both teammates'
  // triggers (CR 805.7). Your Zulaport and your teammate's are two rows.
  it("two players' copies of one trigger are not merged, and the teammate's names its owner", () => {
    const owners: Record<string, string> = { z2: "Ana", a3: "Ana", a4: "Ana" };
    const ownerOf = (o: ReplacementOptionView): string => owners[o.id] ?? "";
    expect(shouldGroup(batch, sourceOf, ownerOf)).toBe(true);
    const runs = triggerRuns(allIDs, batch, sourceOf, ownerOf);
    expect(runs.map((r) => [r.source, r.ids, r.owner])).toEqual([
      ["Blood Artist", ["a1", "a2"], ""],
      ["Blood Artist", ["a3", "a4"], "Ana"],
      ["Grave Pact", ["gp"], ""],
      ["Zulaport Cutthroat", ["z1"], ""],
      ["Zulaport Cutthroat", ["z2"], "Ana"],
    ]);
    const waiting = triggerRuns([], batch, sourceOf, ownerOf);
    expect(waiting.map((r) => [r.source, r.ids.length, r.owner])).toEqual([
      ["Blood Artist", 2, ""],
      ["Blood Artist", 2, "Ana"],
      ["Grave Pact", 1, ""],
      ["Zulaport Cutthroat", 1, ""],
      ["Zulaport Cutthroat", 1, "Ana"],
    ]);
  });

  it("without an owner reader every run is the viewer's", () => {
    expect(triggerRuns(allIDs, batch, sourceOf).every((r) => r.owner === "")).toBe(true);
  });
});

describe("move to front", () => {
  it("moves a whole group to the front in one action, keeping every trigger once", () => {
    const [, gp, zs] = triggerRuns(allIDs, batch, sourceOf);
    expect(moveToFront(allIDs, gp.ids)).toEqual(["gp", "a1", "a2", "a3", "a4", "z1", "z2"]);
    const next = moveToFront(allIDs, zs.ids);
    expect(next).toEqual(["z1", "z2", "a1", "a2", "a3", "a4", "gp"]);
    expect([...next].sort()).toEqual([...allIDs].sort());
  });

  it("moves one trigger of a group to the front", () => {
    const [, , zs] = triggerRuns(allIDs, batch, sourceOf);
    const next = moveToFront(allIDs, zs.ids.slice(0, 1));
    expect(next).toEqual(["z1", "a1", "a2", "a3", "a4", "gp", "z2"]);
    const runs = triggerRuns(next, batch, sourceOf);
    expect(runs.map((r) => [r.source, r.ids.length])).toEqual([
      ["Zulaport Cutthroat", 1],
      ["Blood Artist", 4],
      ["Grave Pact", 1],
      ["Zulaport Cutthroat", 1],
    ]);
  });

  it("places a row that was not placed yet", () => {
    const waiting = triggerRuns([], batch, sourceOf).find((r) => r.source === "Grave Pact")!;
    expect(moveToFront(["a1"], waiting.ids)).toEqual(["gp", "a1"]);
  });

  it("knows the row already at the front", () => {
    const runs = triggerRuns(allIDs, batch, sourceOf);
    expect(runs.map(isAtFront)).toEqual([true, false, false]);
    expect(triggerRuns([], batch, sourceOf).some(isAtFront)).toBe(false);
  });
});

describe("toggleRun", () => {
  it("a placed row comes out; clicked again, it goes last", () => {
    const [artistsRun] = triggerRuns(allIDs, batch, sourceOf);
    const out = toggleRun(allIDs, artistsRun);
    expect(out).toEqual(["gp", "z1", "z2"]);
    const waiting = triggerRuns(out, batch, sourceOf).find((r) => !r.placed)!;
    expect(toggleRun(out, waiting)).toEqual(["gp", "z1", "z2", "a1", "a2", "a3", "a4"]);
  });
});
