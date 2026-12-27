import { describe, expect, it } from "vitest";
import { shareUnchanged } from "./shareUnchanged";

const copy = <T>(v: T): T => JSON.parse(JSON.stringify(v)) as T;

const view = () => ({
  id: "g",
  turn: { number: 3, step: "upkeep" },
  battlefield: {
    cards: [
      { instance_id: "a", name: "Forest", tapped: false, counters: { charge: 1 } },
      { instance_id: "b", name: "Bear", tapped: false },
      { instance_id: "c", name: "Elf", tapped: false },
    ] as Record<string, unknown>[],
  },
  log: [
    { seq: 1, text: "one" },
    { seq: 2, text: "two" },
  ],
});

describe("shareUnchanged", () => {
  it("keeps every card but the one that changed", () => {
    const prev = view();
    const next = copy(prev);
    next.battlefield.cards[1].tapped = true;
    const want = copy(next);
    const out = shareUnchanged(prev, next);
    expect(out).toEqual(want);
    expect(out.battlefield).not.toBe(prev.battlefield);
    expect(out.battlefield.cards[0]).toBe(prev.battlefield.cards[0]);
    expect(out.battlefield.cards[1]).not.toBe(prev.battlefield.cards[1]);
    expect(out.battlefield.cards[2]).toBe(prev.battlefield.cards[2]);
    expect(out.turn).toBe(prev.turn);
    expect(out.log).toBe(prev.log);
  });

  it("always returns the new view itself, so a store still announces it", () => {
    const prev = view();
    const next = copy(prev);
    const out = shareUnchanged(prev, next);
    expect(out).toBe(next);
    expect(out).not.toBe(prev);
    expect(out.battlefield).toBe(prev.battlefield);
  });

  it("follows a card or log line that moved, by its id", () => {
    const prev = view();
    const next = copy(prev);
    next.battlefield.cards.shift();
    next.log = [next.log[1], { seq: 3, text: "three" }];
    const want = copy(next);
    const out = shareUnchanged(prev, next);
    expect(out).toEqual(want);
    expect(out.battlefield.cards[0]).toBe(prev.battlefield.cards[1]);
    expect(out.battlefield.cards[1]).toBe(prev.battlefield.cards[2]);
    expect(out.log[0]).toBe(prev.log[1]);
  });

  it("does not hide a reorder, a removed field, an added one or an emptied list", () => {
    const prev = view();
    const reorder = copy(prev);
    reorder.battlefield.cards.reverse();
    const field = copy(prev);
    delete field.battlefield.cards[0].counters;
    const swap = copy(prev);
    delete swap.battlefield.cards[1].tapped;
    swap.battlefield.cards[1].attacking = true;
    const empty = copy(prev);
    empty.battlefield.cards = [];
    for (const next of [reorder, field, swap, empty]) {
      const want = copy(next);
      const out = shareUnchanged(prev, next);
      expect(out).toEqual(want);
      expect(out.battlefield.cards).not.toBe(prev.battlefield.cards);
    }
  });

  it("never writes to the previous view", () => {
    const prev = view();
    const before = copy(prev);
    const next = copy(prev);
    next.battlefield.cards[0].counters = { charge: 2 };
    next.battlefield.cards.push({ instance_id: "d", name: "Token" });
    shareUnchanged(prev, next);
    expect(prev).toEqual(before);
  });

  it("hands a running clock over as new, even at the same time left", () => {
    const seat = {
      id: "s",
      hand: { count: 7 },
      timers: [{ id: "t", length_ms: 60000, remaining_ms: 60000, running: true }],
    };
    const prev = { seats: [seat], sideboarding: { deadline: "d", seconds_left: 90 } };
    const next = copy(prev);
    const out = shareUnchanged(prev, next);
    expect(out.seats[0].timers).not.toBe(seat.timers);
    expect(out.seats[0].hand).toBe(seat.hand);
    expect(out.sideboarding).not.toBe(prev.sideboarding);
  });

  it("copes with a change of type, null, and no previous view", () => {
    expect(shareUnchanged(null, { a: 1 })).toEqual({ a: 1 });
    const prev: Record<string, unknown> = { a: [1, 2], b: { c: 1 }, d: null, e: { f: 1 } };
    const next: Record<string, unknown> = { a: { 0: 1 }, b: [1], d: { x: 1 }, e: null };
    const want = copy(next);
    expect(shareUnchanged(prev, next)).toEqual(want);
  });
});
