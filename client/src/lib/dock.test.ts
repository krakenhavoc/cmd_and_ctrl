// dock.test.ts — the action dock's request store (ADR 0111 Delivery
// PR 3, #1958). Requests are pushed and closed like modal layers; the
// dock draws the strongest by rank, newest first on a tie.

import { describe, it, expect, beforeEach } from "vitest";
import { get } from "svelte/store";

import {
  _resetForTests,
  activeDockRequest,
  currentDockRequest,
  DOCK_RANKS,
  dockRequests,
  flowOpen,
  pushDockRequest,
  SHEET_HAND_WIDTH,
  SHEET_MAX_WIDTH,
  sheetMaxHeight,
  sheetPlacement,
  sheetWidth,
  takesBar,
  type DockRank,
  type DockRequest,
} from "./dock";

beforeEach(_resetForTests);

const req = (rank: DockRank, label: string): DockRequest => ({ rank, label });
const labels = () => get(dockRequests).map((r) => r.label);

describe("flowOpen (#9266)", () => {
  const cancel = { id: "cancel", label: "Cancel", keyShortcuts: "Escape", onPress: () => {} };

  it("is true for a flow the player can back out of, also under a stronger request", () => {
    expect(get(flowOpen)).toBe(false);
    const h = pushDockRequest({ ...req("flow", "Select target"), secondary: [cancel] });
    expect(get(flowOpen)).toBe(true);
    pushDockRequest(req("choice", "a may trigger"));
    expect(get(flowOpen)).toBe(true);
    h.close();
    expect(get(flowOpen)).toBe(false);
  });

  it("is false for the game's questions, the attack row and a controlled turn's notice", () => {
    for (const rank of DOCK_RANKS) pushDockRequest(req(rank, rank));
    pushDockRequest({ ...req("blocks", "declare blockers"), secondary: [cancel] });
    expect(get(flowOpen)).toBe(false);
  });

  it("follows holdsPlays for a sheet", () => {
    const sheet = (holdsPlays: boolean): DockRequest => ({
      ...req("flow", "sheet"),
      secondary: [cancel],
      sheet: { holdsPlays },
    });
    const h = pushDockRequest(sheet(false));
    expect(get(flowOpen)).toBe(false);
    h.update(sheet(true));
    expect(get(flowOpen)).toBe(true);
  });
});

describe("the dock request store", () => {
  it("is empty until something asks", () => {
    expect(get(activeDockRequest)).toBeNull();
    expect(currentDockRequest()).toBeNull();
  });

  it("push opens a request and close removes it, once", () => {
    const h = pushDockRequest(req("blocks", "declare blockers"));
    expect(get(activeDockRequest)?.label).toBe("declare blockers");
    h.close();
    expect(get(activeDockRequest)).toBeNull();
    // A second close (Svelte can run a cleanup twice) is harmless and
    // does not touch a request opened since.
    const other = pushDockRequest(req("step", "declare attackers"));
    h.close();
    expect(labels()).toEqual(["declare attackers"]);
    other.close();
  });

  it("orders by rank, strongest first, whatever order they were pushed in", () => {
    pushDockRequest(req("step", "attack row"));
    pushDockRequest(req("gameOver", "game over"));
    pushDockRequest(req("choice", "a may trigger"));
    pushDockRequest(req("blocks", "declare blockers"));
    pushDockRequest(req("flow", "a selection"));
    expect(labels()).toEqual([
      "a may trigger",
      "a selection",
      "declare blockers",
      "game over",
      "attack row",
    ]);
    expect(DOCK_RANKS).toEqual(["choice", "flow", "blocks", "gameOver", "step"]);
    expect(get(activeDockRequest)?.label).toBe("a may trigger");
  });

  it("breaks a tie by the newest, like a stack, and falls back when it closes", () => {
    const first = pushDockRequest(req("flow", "first"));
    const second = pushDockRequest(req("flow", "second"));
    expect(get(activeDockRequest)?.label).toBe("second");
    second.close();
    expect(get(activeDockRequest)?.label).toBe("first");
    first.close();
  });

  it("update replaces the content and keeps the request's place", () => {
    const older = pushDockRequest(req("flow", "older"));
    pushDockRequest(req("flow", "newer"));
    // A live count changing on the older one must not lift it above
    // the newer one.
    older.update({ ...req("flow", "older"), question: "2 declared" });
    expect(labels()).toEqual(["newer", "older"]);
    expect(get(dockRequests)[1]?.question).toBe("2 declared");
    // An update after close does not resurrect it.
    older.close();
    older.update(req("flow", "older"));
    expect(labels()).toEqual(["newer"]);
  });

  it("lets only a step row leave next and Pass turn in the bar", () => {
    expect(takesBar(null)).toBe(false);
    expect(takesBar(req("step", "attack row"))).toBe(false);
    for (const r of ["choice", "flow", "blocks", "gameOver"] as const) {
      expect(takesBar(req(r, r))).toBe(true);
    }
  });
});

describe("sheetWidth", () => {
  const sheet = (width?: number): DockRequest => ({
    rank: "flow",
    label: "x",
    sheet: { title: "x", width },
  });
  it("caps an ordinary picker at 720px", () => {
    expect(sheetWidth(sheet(2000))).toBe(SHEET_MAX_WIDTH);
    expect(sheetWidth(sheet(400))).toBe(400);
    expect(sheetWidth(sheet())).toBe(560);
  });
  it("lets the opening hand ask for the wide sheet (#2200)", () => {
    expect(sheetWidth(sheet(SHEET_HAND_WIDTH))).toBe(SHEET_HAND_WIDTH);
  });
});

// #9796: a short screen held landscape opens a sheet beside the dock.
describe("sheetPlacement", () => {
  it("keeps a sheet above the dock where there is room (tablet, desktop)", () => {
    // 1024x768: a 723px play area over a 225px dock leaves 474px.
    expect(sheetPlacement(723, 225, 629, false)).toEqual({
      beside: false,
      maxH: sheetMaxHeight(723, 225, false),
      maxW: 0,
    });
    expect(sheetPlacement(1135, 225, 425, false).beside).toBe(false);
  });

  it("opens beside the dock when the room above is short and the left is wide", () => {
    // 1024x600: 555px over a 225px dock leaves 306 - 24 = 282px above.
    expect(sheetPlacement(555, 249, 629, false)).toEqual({ beside: true, maxH: 531, maxW: 609 });
    // 844x390: 345px over a 225px dock; the old ceiling was the 120px floor.
    expect(sheetMaxHeight(345, 225, false)).toBe(120);
    expect(sheetPlacement(345, 225, 529, false)).toEqual({ beside: true, maxH: 321, maxW: 509 });
  });

  it("stays above when the dock leaves no room to its left", () => {
    expect(sheetPlacement(345, 225, 300, false).beside).toBe(false);
  });

  it("never moves a phone's bottom sheet, nor an unmeasured one", () => {
    expect(sheetPlacement(345, 225, 6, true).beside).toBe(false);
    expect(sheetPlacement(0, 0, 0, false)).toEqual({ beside: false, maxH: 0, maxW: 0 });
  });
});
