// @vitest-environment jsdom
//
// castFromBattlefield.render.test.ts — S11-09 (spellmorph), on the REAL
// Board. A face-down permanent the viewer controls whose card the server
// says they may cast from the battlefield (`castable_here`, stamped for its
// controller alone) offers a "Cast <card>" row in its menu, and the row
// starts the cast with `from_zone: "battlefield"`. A face-down permanent
// without the stamp offers no such row.

import { describe, it, expect, afterEach, beforeEach, vi } from "vitest";

vi.mock("./sounds", () => ({ play: () => {} }));
vi.mock("./api", async (orig) => {
  const actual = (await orig()) as Record<string, unknown>;
  return {
    ...actual,
    fetchAutoTapPreview: () => Promise.resolve({ ok: true, cost: "{B}", plan: [] }),
  };
});

import Board from "./components/board/Board.svelte";
import { _resetForTests as resetDock } from "./dock";
import { resetSettings } from "./settings";
import { closeAbilityPopover } from "./abilityPopover";
import { closeCardMenu } from "./contextMenu";
import { L } from "./labels";
import type { ActionType, CardView, GameView, PlayerView } from "./protocol";
import { render, cleanup, flushSync } from "./test/render.svelte";

class FakeObserver {
  observe(): void {}
  unobserve(): void {}
  disconnect(): void {}
}

beforeEach(() => {
  const g = globalThis as Record<string, unknown>;
  g.ResizeObserver ??= FakeObserver;
  g.IntersectionObserver ??= FakeObserver;
});

afterEach(() => {
  cleanup();
  resetDock();
  closeAbilityPopover();
  closeCardMenu();
  resetSettings();
});

const ME = "me";
const THEM = "them";

const zone = (kind: string, owner: string | undefined, cards: CardView[] = []) => ({
  kind,
  owner,
  count: cards.length,
  cards,
});

const faceDown = (castable: boolean): CardView =>
  ({
    instance_id: "fd",
    name: "Spellmorph Raise Dead",
    owner: ME,
    controller: ME,
    known_by_you: true,
    face_visible: true,
    face_down: true,
    face_down_kind: "morphed",
    type_line: "Instant",
    mana_cost: "{B}",
    power: 2,
    toughness: 2,
    castable_here: castable,
    alternative_costs: castable
      ? [{ key: "spellmorph", label: "Spellmorph — cast it {B}", mana_cost: "{B}" }]
      : undefined,
  }) as unknown as CardView;

const seat = (id: string, idx: number): PlayerView =>
  ({
    id,
    name: id === ME ? "Me" : "Them",
    seat: idx,
    life: 40,
    library: zone("library", id),
    hand: zone("hand", id),
    graveyard: zone("graveyard", id),
    command: zone("command", id),
    commander_damage: {},
    life_history: [],
    mana_pool: [],
  }) as unknown as PlayerView;

function gameView(card: CardView): GameView {
  return {
    id: "g1",
    state: "active",
    seats: [seat(ME, 0), seat(THEM, 1)],
    battlefield: zone("battlefield", undefined, [card]),
    stack: zone("stack", undefined),
    exile: zone("exile", undefined),
    stack_items: [],
    pending_triggers: [],
    pending_choices: [],
    turn: { number: 3, active_seat: 0, priority_holder: 0, phase: "main1", step: "main" },
    mulligans_open: false,
  } as unknown as GameView;
}

function mountBoard(card: CardView) {
  const sent: { type: ActionType; params?: unknown }[] = [];
  const r = render(
    Board as never,
    {
      view: gameView(card),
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
  return { ...r, sent };
}

function openMenu(container: HTMLElement): void {
  const el = container.querySelector<HTMLElement>(
    ".battlefield-row .card, .card[data-instance-id='fd']",
  );
  const card =
    el ??
    Array.from(container.querySelectorAll<HTMLElement>(".card")).find(
      (c) => c.closest(".hand") === null,
    );
  expect(card, "the face-down permanent is on the board").toBeTruthy();
  card!.dispatchEvent(new MouseEvent("contextmenu", { bubbles: true, cancelable: true }));
  flushSync();
}

const castRow = (c: HTMLElement) =>
  c.querySelector<HTMLButtonElement>("[data-cast-from-battlefield]");

describe("the face-down permanent's Cast row", () => {
  it("is offered while the server stamps castable_here, under its label", () => {
    const b = mountBoard(faceDown(true));
    openMenu(b.container);
    const row = castRow(b.container);
    expect(row, "the controller's menu offers the cast").toBeTruthy();
    expect(row!.textContent?.trim()).toBe(L.castFromBattlefield("Spellmorph Raise Dead"));
  });

  it("starts the cast from the battlefield", async () => {
    const b = mountBoard(faceDown(true));
    openMenu(b.container);
    castRow(b.container)!.click();
    for (let i = 0; i < 5; i++) {
      await new Promise((r) => setTimeout(r, 0));
      flushSync();
    }
    const cast = b.sent.find((s) => s.type === "cast_spell");
    const dialog = document.body.textContent ?? "";
    expect(
      (cast?.params as { from_zone?: string } | undefined)?.from_zone === "battlefield" ||
        dialog.includes("Spellmorph — cast it {B}"),
      `sent ${JSON.stringify(b.sent)}`,
    ).toBe(true);
  });

  it("is not offered without the stamp", () => {
    const b = mountBoard(faceDown(false));
    openMenu(b.container);
    expect(castRow(b.container)).toBeNull();
  });
});
