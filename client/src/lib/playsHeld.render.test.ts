// @vitest-environment jsdom
//
// playsHeld.render.test.ts — #8886, on the REAL Board. A cost sheet is not
// modal: the hand stays in reach under it. A click on a card in hand while
// "Discard a card" was open played that card, land drop included. While a
// sheet the player opened is asking about a cost, nothing else starts a
// play: not a click, Enter, or a drag on a hand card, and not the commander
// beside the hand. The cards go dim, as they do for the cleanup discard,
// and come back when the sheet closes.

import { describe, it, expect, afterEach, beforeEach, vi } from "vitest";
import { get } from "svelte/store";

vi.mock("./api", async (orig) => ({
  ...(await orig<typeof import("./api")>()),
  fetchAutoTapPreview: () => Promise.resolve({ ok: true, cost: "{B}", plan: [] }),
}));
vi.mock("./sounds", () => ({ play: () => {} }));

import Board from "./components/board/Board.svelte";
import {
  PLAYS_HELD_REASON,
  _resetForTests as resetDock,
  activeDockRequest,
  playsHeld,
  pushDockRequest,
} from "./dock";
import type { ActionType, CardView, GameView } from "./protocol";
import { render, click, cleanup, flushSync } from "./test/render.svelte";

class FakeObserver {
  observe(): void {}
  unobserve(): void {}
  disconnect(): void {}
}

beforeEach(() => {
  const g = globalThis as Record<string, unknown>;
  g.ResizeObserver ??= FakeObserver;
  g.IntersectionObserver ??= FakeObserver;
  resetDock();
});
afterEach(() => {
  cleanup();
  resetDock();
});

const ME = "me";

const zone = (kind: string, owner: string | undefined, cards: CardView[] = []) => ({
  kind,
  owner,
  count: cards.length,
  cards,
});

const card = (id: string, name: string, type: string, extra: Partial<CardView> = {}): CardView =>
  ({
    instance_id: id,
    name,
    owner: ME,
    controller: ME,
    known_by_you: true,
    type_line: type,
    ...extra,
  }) as CardView;

const swamp = card("swamp", "Swamp", "Basic Land — Swamp");
const bolt = card("bolt", "Bolt", "Instant", { mana_cost: "{R}" });
const kenrith = card("kenrith", "Kenrith", "Legendary Creature — Human Noble", {
  mana_cost: "{4}{W}",
  is_commander: true,
});

const view: GameView = {
  id: "g1",
  state: "active",
  seats: [
    {
      id: ME,
      name: "Me",
      seat: 0,
      life: 40,
      library: zone("library", ME),
      hand: zone("hand", ME, [swamp, bolt]),
      graveyard: zone("graveyard", ME),
      command: zone("command", ME, [kenrith]),
      commander_damage: {},
      life_history: [],
      mana_pool: [],
    },
  ],
  battlefield: zone("battlefield", undefined),
  stack: zone("stack", undefined),
  exile: zone("exile", undefined),
  stack_items: [],
  pending_triggers: [],
  pending_choices: [],
  turn: { number: 3, active_seat: 0, priority_holder: 0, phase: "main1", step: "main" },
  mulligans_open: false,
} as unknown as GameView;

function mountBoard() {
  const sent: { type: ActionType; params?: unknown }[] = [];
  const r = render(
    Board as never,
    {
      view,
      viewerID: ME,
      isAdmin: false,
      sendAction: (type: ActionType, params?: unknown) => sent.push({ type, params }),
      combatMode: "idle",
      selectedCombatCardID: null,
      onSelectCombatCard: () => {},
      onDeclareAttack: () => {},
      onDeclareBlock: () => {},
    } as never,
  );
  const cardEl = (name: string) =>
    r.container.querySelector<HTMLElement>(`.card[aria-label^='${name}']`)!;
  return { ...r, sent, cardEl };
}

// What a DockSheet registers, without one: the sheet's own content is not
// what is under test.
function openSheet(holdsPlays: boolean): () => void {
  const handle = pushDockRequest({
    rank: "flow",
    label: "Discard a card",
    sheet: { key: "sheet", attach: () => () => {}, holdsPlays },
  } as never);
  flushSync();
  return () => {
    handle.close();
    flushSync();
  };
}

describe("a hand card while a cost sheet is open — #8886", () => {
  it("plays nothing on a click, and plays again once the sheet closes", () => {
    const b = mountBoard();
    const close = openSheet(true);
    for (const name of ["Swamp", "Bolt", "Kenrith"]) click(b.cardEl(name));
    expect(b.sent).toEqual([]);

    close();
    click(b.cardEl("Swamp"));
    expect(b.sent.map((s) => (s.params as { instance_id: string }).instance_id)).toEqual(["swamp"]);
  });

  it("plays nothing on Enter", () => {
    const b = mountBoard();
    openSheet(true);
    for (const name of ["Swamp", "Kenrith"]) {
      b.cardEl(name).dispatchEvent(
        new KeyboardEvent("keydown", { key: "Enter", bubbles: true, cancelable: true }),
      );
      flushSync();
    }
    expect(b.sent).toEqual([]);
  });

  it("dims the hand and says why", () => {
    const b = mountBoard();
    expect(b.container.querySelectorAll(".timing-disabled").length).toBe(0);
    openSheet(true);
    expect(b.container.querySelectorAll(".timing-disabled").length).toBeGreaterThan(0);
    expect(b.container.innerHTML).toContain(PLAYS_HELD_REASON);
  });

  it("leaves the hand alone under a sheet that asks nothing about a cost", () => {
    const b = mountBoard();
    openSheet(false);
    click(b.cardEl("Swamp"));
    expect(b.sent.length).toBe(1);
  });
});

describe("playsHeld", () => {
  it("is set by the X picker a cast opened, and cleared by its Cancel", () => {
    const x = card("fireball", "Fireball", "Sorcery", { mana_cost: "{X}{R}" });
    const seats = [{ ...view.seats[0], hand: zone("hand", ME, [x, swamp]) }];
    const sent: unknown[] = [];
    const r = render(
      Board as never,
      {
        view: { ...view, seats },
        viewerID: ME,
        isAdmin: false,
        sendAction: (type: ActionType) => sent.push(type),
        combatMode: "idle",
        selectedCombatCardID: null,
        onSelectCombatCard: () => {},
        onDeclareAttack: () => {},
        onDeclareBlock: () => {},
      } as never,
    );
    click(r.container.querySelector<HTMLElement>(".card[aria-label^='Fireball']")!);
    expect(get(activeDockRequest)?.label).toBe("Choose X for Fireball");
    expect(get(playsHeld)).toBe(true);
    click(r.container.querySelector<HTMLElement>(".card[aria-label^='Swamp']")!);
    expect(sent).toEqual([]);
    expect(get(activeDockRequest)?.label).toBe("Choose X for Fireball");
    const cancel = get(activeDockRequest)?.secondary?.[0];
    cancel?.onPress();
    flushSync();
    expect(get(playsHeld)).toBe(false);
  });
});
