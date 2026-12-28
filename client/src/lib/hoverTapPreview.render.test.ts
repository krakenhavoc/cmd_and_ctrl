// @vitest-environment jsdom
//
// hoverTapPreview.render.test.ts — #9765. hoverTapPreview.test.ts pins
// the controller; this pins the hand's wiring: hovering or focusing a
// castable card in the viewer's own hand rings the sources a click
// would auto-tap, leaving clears the ring, and a land, an opponent's
// hand and strict mana off ask nothing.

import { describe, it, expect, afterEach, vi, beforeEach } from "vitest";
import { get } from "svelte/store";

const preview = vi.hoisted(() => ({
  next: { ok: true, cost: "{U}{U}", plan: ["volcanic", "island"] } as unknown,
  asked: [] as string[],
  opts: [] as unknown[],
}));

vi.mock("./api", async (orig) => {
  const actual = (await orig()) as Record<string, unknown>;
  return {
    ...actual,
    fetchAutoTapPreview: (_game: string, card: string, opts?: unknown) => {
      preview.asked.push(card);
      preview.opts.push(opts);
      return Promise.resolve(preview.next);
    },
  };
});

vi.mock("./sounds", () => ({ play: () => {} }));

import Hand from "./components/board/Hand.svelte";
import ExileStrip from "./components/board/ExileStrip.svelte";
import type { CardView, GameView, LegalMoveView } from "./protocol";
import { autoTapHighlight, clearAutoTapHighlight } from "./dragCast";
import { HOVER_TAP_DELAY_MS } from "./hoverTapPreview";
import { settings } from "./settings";
import { render, cleanup, flushSync } from "./test/render.svelte";

const ME = "me";

beforeEach(() => {
  preview.next = { ok: true, cost: "{U}{U}", plan: ["volcanic", "island"] };
  preview.asked = [];
  preview.opts = [];
  clearAutoTapHighlight();
  settings.update((s) => ({ ...s, gameplay: { ...s.gameplay, strictMana: true } }));
});
afterEach(() => {
  cleanup();
  settings.update((s) => ({ ...s, gameplay: { ...s.gameplay, strictMana: true } }));
});

const counterspell: CardView = {
  instance_id: "counterspell",
  name: "Counterspell",
  owner: ME,
  controller: ME,
  type_line: "Instant",
  mana_cost: "{U}{U}",
};
const island: CardView = {
  instance_id: "hand-island",
  name: "Island",
  owner: ME,
  controller: ME,
  type_line: "Basic Land — Island",
};

function snap(moves: LegalMoveView[]): GameView {
  return {
    id: "g",
    state: "active",
    seats: [
      { id: ME, name: "Me", hand: { kind: "hand", count: 0, cards: [] } },
      { id: "them", name: "Them", hand: { kind: "hand", count: 0, cards: [] } },
    ],
    battlefield: { kind: "battlefield", count: 0, cards: [] },
    stack: { kind: "stack", count: 0, cards: [] },
    exile: { kind: "exile", count: 0, cards: [] },
    turn: { seq: 4, number: 4, active_seat: 0, priority_holder: 0, phase: "main1", step: "main" },
    legal_moves: moves,
  } as unknown as GameView;
}

const move = (source: string, kind: "cast" | "land" = "cast"): LegalMoveView => ({
  type: "cast_spell",
  player: ME,
  kind,
  label: "Cast",
  source,
});

function mount(cards: CardView[], view: GameView, isSelf = true) {
  return render(
    Hand as never,
    {
      hand: { kind: "hand", owner: ME, count: cards.length, cards },
      isSelf,
      onPlayCard: () => {},
      onDragCast: isSelf ? () => {} : undefined,
      snap: view,
      viewerID: ME,
    } as never,
  ).container;
}

const slotOf = (c: HTMLElement, name: string): HTMLElement =>
  c.querySelector<HTMLElement>(`.card[aria-label='${name}']`)!.closest<HTMLElement>(".hand-slot")!;

function fire(type: string, target: EventTarget): void {
  target.dispatchEvent(new Event(type, { bubbles: type === "focusin" || type === "focusout" }));
  flushSync();
}

const settle = () => new Promise((r) => setTimeout(r, HOVER_TAP_DELAY_MS + 30));

describe("Hand — #9765 hovering a castable card rings what a click will tap", () => {
  it("hover rings the planned sources; leaving clears them", async () => {
    const c = mount([counterspell], snap([move("counterspell")]));
    fire("pointerenter", slotOf(c, "Counterspell"));
    await settle();
    expect([...get(autoTapHighlight)]).toEqual(["volcanic", "island"]);
    fire("pointerleave", slotOf(c, "Counterspell"));
    expect(get(autoTapHighlight).size).toBe(0);
  });

  it("keyboard focus does the same", async () => {
    const c = mount([counterspell], snap([move("counterspell")]));
    fire("focusin", slotOf(c, "Counterspell").querySelector(".card")!);
    await settle();
    expect(preview.asked).toEqual(["counterspell"]);
    expect(get(autoTapHighlight).size).toBe(2);
  });

  it("asks nothing for a land", async () => {
    const c = mount([island], snap([move("hand-island", "land")]));
    fire("pointerenter", slotOf(c, "Island"));
    await settle();
    expect(preview.asked).toEqual([]);
  });

  it("asks nothing when strict mana is off: a click taps nothing then", async () => {
    settings.update((s) => ({ ...s, gameplay: { ...s.gameplay, strictMana: false } }));
    const c = mount([counterspell], snap([move("counterspell")]));
    fire("pointerenter", slotOf(c, "Counterspell"));
    await settle();
    expect(preview.asked).toEqual([]);
  });

  it("asks nothing for a card the legality check refuses", async () => {
    const c = mount([counterspell], snap([]));
    fire("pointerenter", slotOf(c, "Counterspell"));
    await settle();
    expect(preview.asked).toEqual([]);
    expect(get(autoTapHighlight).size).toBe(0);
  });
});

describe("ExileStrip — #9765 hovering a castable commander rings what a click will tap", () => {
  const kenrith: CardView = {
    instance_id: "kenrith",
    name: "Kenrith",
    owner: ME,
    controller: ME,
    is_commander: true,
    type_line: "Legendary Creature — Human Noble",
    mana_cost: "{4}{W}",
    cast_prices: [{ cost: "{6}{W}" }],
  } as CardView;

  function stripView(): GameView {
    const v = snap([move("kenrith")]) as unknown as { seats: Record<string, unknown>[] };
    v.seats[0].command = { kind: "command", count: 1, cards: [kenrith] };
    return v as unknown as GameView;
  }

  it("asks for the cast out of the command zone, so the tax is in the plan", async () => {
    const c = render(
      ExileStrip as never,
      { view: stripView(), viewerID: ME, onCastCard: () => {}, onDragCast: () => {} } as never,
    ).container;
    const slot = c
      .querySelector<HTMLElement>(".card[aria-label='Kenrith']")!
      .closest<HTMLElement>(".strip-slot")!;
    fire("pointerenter", slot);
    await settle();
    expect(preview.asked).toEqual(["kenrith"]);
    expect(preview.opts[0]).toEqual({ cast: { fromZone: "command", face: undefined } });
    expect(get(autoTapHighlight).size).toBe(2);
    fire("pointerleave", slot);
    expect(get(autoTapHighlight).size).toBe(0);
  });
});
