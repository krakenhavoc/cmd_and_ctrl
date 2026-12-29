import { describe, it, expect, beforeEach } from "vitest";
import { get } from "svelte/store";

import type { GameView, StackItemView } from "./protocol";
import {
  EMPTY_CHAIN,
  REPEAT_PASS_FROM,
  noteChain,
  opponentActedSince,
  pruneStops,
  repeatOnTop,
  stopHereOn,
  topTargetsViewer,
  triggerKey,
  type StackChain,
} from "./stackRun";
import {
  clearStackRun,
  resolveAllRun,
  stackStops,
  syncStackRun,
  toggleResolveAll,
  toggleStackStop,
} from "./stackRunState";

const ME = "p-me";
const BOB = "p-bob";

let n = 0;
function item(over: Partial<StackItemView> = {}): StackItemView {
  n += 1;
  return {
    id: `it-${n}`,
    kind: "triggered",
    controller: BOB,
    owner: BOB,
    source_card_id: "blood-artist",
    label: "Blood Artist",
    ability_text: "Whenever Blood Artist or another creature dies, target player loses 1 life.",
    ...over,
  };
}

// Plays frames of a stack into a chain: each array is one frame, bottom first.
function play(frames: StackItemView[][]): StackChain {
  return frames.reduce(noteChain, EMPTY_CHAIN);
}

describe("triggerKey", () => {
  it("is the source and the ability, and a spell or activation has none", () => {
    const a = item();
    const b = item();
    expect(triggerKey(a)).toBe(triggerKey(b));
    expect(triggerKey(item({ source_card_id: "other-artist" }))).not.toBe(triggerKey(a));
    expect(triggerKey(item({ label: "Blood Artist: other" }))).not.toBe(triggerKey(a));
    expect(triggerKey(item({ kind: "spell" }))).toBeNull();
    expect(triggerKey(item({ kind: "activated" }))).toBeNull();
  });
});

describe("repeatOnTop — the 3rd repeat on in one chain (#10138 §3)", () => {
  it("passes from the 3rd item of one trigger, not before", () => {
    const pile: StackItemView[] = [];
    let chain = EMPTY_CHAIN;
    const seen: boolean[] = [];
    for (let i = 0; i < 6; i++) {
      pile.push(item());
      chain = noteChain(chain, pile);
      seen.push(repeatOnTop(chain, pile));
    }
    expect(REPEAT_PASS_FROM).toBe(3);
    expect(seen).toEqual([false, false, true, true, true, true]);
  });

  it("counts a batch that arrived at once in stack order", () => {
    const pile = [item(), item(), item(), item()];
    const chain = noteChain(EMPTY_CHAIN, pile);
    expect(repeatOnTop(chain, pile)).toBe(true);
    // As they resolve, the top is still a repeat until the 2nd is on top.
    expect(repeatOnTop(chain, pile.slice(0, 3))).toBe(true);
    expect(repeatOnTop(chain, pile.slice(0, 2))).toBe(false);
  });

  it("starts again once the stack has emptied", () => {
    const first = [item(), item(), item()];
    let chain = noteChain(EMPTY_CHAIN, first);
    expect(repeatOnTop(chain, first)).toBe(true);
    chain = noteChain(chain, []);
    expect(chain).toBe(EMPTY_CHAIN);
    const again = [item()];
    chain = noteChain(chain, again);
    expect(repeatOnTop(chain, again)).toBe(false);
  });

  it("stops when a new card joins the chain", () => {
    const a = [item(), item(), item()];
    let chain = noteChain(EMPTY_CHAIN, a);
    expect(repeatOnTop(chain, a)).toBe(true);
    // A new creature's own death trigger arrives below the next artist trigger.
    const joined = [...a, item({ source_card_id: "zulaport", label: "Zulaport" }), item()];
    chain = noteChain(chain, joined);
    expect(repeatOnTop(chain, joined)).toBe(false);
    // So does an opponent's spell.
    const spell = [...a, item({ kind: "spell", source_card_id: "bolt", label: "Bolt" }), item()];
    const chain2 = noteChain(noteChain(EMPTY_CHAIN, a), spell);
    expect(repeatOnTop(chain2, spell)).toBe(false);
  });

  it("is never true for a spell or an activated ability on top", () => {
    const pile = [item(), item(), item(), item({ kind: "activated" })];
    expect(repeatOnTop(play([pile]), pile)).toBe(false);
  });

  // A randomized check (seeded, so it is the same run every time): whatever
  // the frames, a repeat on top has at least REPEAT_PASS_FROM - 1 earlier
  // items of its trigger in the chain, and every item on the stack comes
  // from a source the chain had seen when that trigger began.
  it("never passes a trigger with fewer than two before it (randomized)", () => {
    const sources = ["a", "b", "c"];
    let seed = 1;
    const rnd = (k: number): number => {
      seed = (seed * 1103515245 + 12345) % 2147483648;
      return seed % k;
    };
    for (let game = 0; game < 200; game++) {
      let pile: StackItemView[] = [];
      let chain = EMPTY_CHAIN;
      for (let frame = 0; frame < 30; frame++) {
        const op = rnd(4);
        if (op === 0 && pile.length > 0) pile = pile.slice(0, -1);
        else {
          const src = sources[rnd(sources.length)]!;
          pile = [
            ...pile,
            item({ source_card_id: src, label: src, kind: rnd(5) ? "triggered" : "spell" }),
          ];
        }
        chain = noteChain(chain, pile);
        const top = pile[pile.length - 1];
        if (top && repeatOnTop(chain, pile)) {
          expect(triggerKey(top)).not.toBeNull();
          expect(chain.ordinal.get(top.id)!).toBeGreaterThanOrEqual(REPEAT_PASS_FROM);
          const since = chain.keyFirstBatch.get(triggerKey(top)!)!;
          for (const it of pile) {
            expect(chain.sourceFirstBatch.get(it.source_card_id)!).toBeLessThanOrEqual(since);
          }
        }
      }
    }
  });
});

describe("opponentActedSince — Resolve all's pile (#10138 §1)", () => {
  it("is an opponent's new spell or activation, not a trigger or the viewer's own", () => {
    const base = [item({ kind: "spell" }), item()];
    const baseline = new Set(base.map((i) => i.id));
    expect(opponentActedSince(baseline, base, ME)).toBe(false);
    expect(opponentActedSince(baseline, [...base, item()], ME)).toBe(false);
    expect(
      opponentActedSince(baseline, [...base, item({ kind: "spell", controller: ME })], ME),
    ).toBe(false);
    expect(opponentActedSince(baseline, [...base, item({ kind: "spell" })], ME)).toBe(true);
    expect(opponentActedSince(baseline, [...base, item({ kind: "activated" })], ME)).toBe(true);
  });
});

describe("stopHereOn and pruneStops (#10138 §2)", () => {
  it("says whether a mark is on top or below it", () => {
    const pile = [item(), item(), item()];
    const mark = (i: number) => new Set([pile[i]!.id]);
    expect(stopHereOn(mark(2), pile)).toEqual({ onTop: true, below: false });
    expect(stopHereOn(mark(0), pile)).toEqual({ onTop: false, below: true });
    expect(stopHereOn(new Set(), pile)).toEqual({ onTop: false, below: false });
  });

  it("drops marks whose item has gone, and keeps the same set otherwise", () => {
    const pile = [item(), item()];
    const stops = new Set([pile[0]!.id, pile[1]!.id]);
    expect(pruneStops(stops, pile)).toBe(stops);
    expect([...pruneStops(stops, pile.slice(0, 1))]).toEqual([pile[0]!.id]);
  });
});

describe("topTargetsViewer", () => {
  const view = (targets: StackItemView["targets"]): GameView =>
    ({
      stack_items: [item({ targets })],
      battlefield: {
        cards: [
          { instance_id: "mine", controller: ME, owner: ME },
          { instance_id: "bobs", controller: BOB, owner: BOB },
        ],
      },
    }) as unknown as GameView;

  it("is the viewer or a permanent they control", () => {
    expect(topTargetsViewer(view([{ kind: "player", id: ME }]), ME)).toBe(true);
    expect(topTargetsViewer(view([{ kind: "player", id: BOB }]), ME)).toBe(false);
    expect(topTargetsViewer(view([{ kind: "card", id: "mine" }]), ME)).toBe(true);
    expect(topTargetsViewer(view([{ kind: "card", id: "bobs" }]), ME)).toBe(false);
    expect(topTargetsViewer(view(undefined), ME)).toBe(false);
  });
});

describe("stackRunState — Resolve all and the marks", () => {
  beforeEach(clearStackRun);

  it("Resolve all needs 2 items, toggles, and ends on an empty stack", () => {
    expect(toggleResolveAll([item()])).toBe(false);
    const pile = [item(), item()];
    expect(toggleResolveAll(pile)).toBe(true);
    expect(syncStackRun(pile, ME)).toBeNull();
    expect(syncStackRun([...pile, item()], ME)).toBeNull();
    expect(syncStackRun([], ME)).toBe("empty");
    expect(get(resolveAllRun)).toBeNull();
    expect(toggleResolveAll(pile)).toBe(true);
    expect(toggleResolveAll(pile)).toBe(false);
  });

  it("Resolve all ends when an opponent casts something", () => {
    const pile = [item(), item()];
    toggleResolveAll(pile);
    expect(syncStackRun([...pile, item({ kind: "spell" })], ME)).toBe("opponent");
    expect(get(resolveAllRun)).toBeNull();
  });

  it("a mark goes when its item leaves the stack", () => {
    const pile = [item(), item(), item()];
    expect(toggleStackStop(pile[0]!.id, pile)).toBe(true);
    expect(get(stackStops).ids.has(pile[0]!.id)).toBe(true);
    expect(get(stackStops).baseline.size).toBe(3);
    syncStackRun(pile.slice(1), ME);
    expect(get(stackStops).ids.size).toBe(0);
    expect(toggleStackStop(pile[1]!.id, pile)).toBe(true);
    expect(toggleStackStop(pile[1]!.id, pile)).toBe(false);
    expect(get(stackStops).ids.size).toBe(0);
  });
});
