import { describe, expect, it } from "vitest";

import type { DockRank, DockRequest } from "./dock";
import { notePick, pickOpen, pickWaitMs, PICK_RESUME_MS, type PickFrame } from "./pickOpen";

describe("pickOpen (#9315)", () => {
  const req = (rank: DockRank): DockRequest => ({ rank, label: rank });

  it("is true for a flow the player opened, and for no other dock request", () => {
    expect(pickOpen([])).toBe(false);
    for (const rank of ["choice", "blocks", "gameOver", "step"] as const) {
      expect(pickOpen([req(rank)]), rank).toBe(false);
    }
    // Under a stronger request too.
    expect(pickOpen([req("choice"), req("flow")])).toBe(true);
  });

  it("is true while a card's own menu is open", () => {
    expect(pickOpen([], null, null)).toBe(false);
    expect(pickOpen([], null, { cardID: "c" })).toBe(true);
  });
});

describe("notePick and pickWaitMs (#9315)", () => {
  const f = (over: Partial<PickFrame> = {}): PickFrame => ({
    open: false,
    seq: 5,
    sent: 3,
    now: 1000,
    held: false,
    ...over,
  });
  const open = notePick(null, f({ open: true }));

  it("adds no wait when there was no pick", () => {
    expect(notePick(null, f())).toBeNull();
    expect(pickWaitMs(null, f())).toBe(0);
  });

  it("gives a whole countdown from the moment the pick is cancelled", () => {
    const closed = notePick(open, f());
    expect(pickWaitMs(closed, f())).toBe(PICK_RESUME_MS);
    // An unrelated frame neither restarts it nor skips it.
    const later = f({ seq: 6, now: 1500 });
    expect(pickWaitMs(notePick(closed, later), later)).toBe(PICK_RESUME_MS - 500);
    const over = f({ now: 1000 + PICK_RESUME_MS });
    expect(notePick(closed, over)).toBeNull();
  });

  it("never passes on the frame a pick was sent from, and adds nothing to the next", () => {
    const sent = f({ sent: 4 });
    expect(pickWaitMs(notePick(open, sent), sent)).toBe(Infinity);
    expect(notePick(open, f({ sent: 4, seq: 6 }))).toBeNull();
  });

  it("waits for as long as hold is on", () => {
    const closed = notePick(open, f());
    const held = f({ held: true, now: 60_000 });
    expect(pickWaitMs(notePick(closed, held), held)).toBe(Infinity);
  });
});
