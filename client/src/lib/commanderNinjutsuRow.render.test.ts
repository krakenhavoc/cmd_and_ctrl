// @vitest-environment jsdom
//
// #1278: commander ninjutsu (CR 702.49c) is an activated ability that
// functions FROM THE COMMAND ZONE. The server ships its row on
// `zone_abilities`, owner-only, exactly as a hand card's (#1221), so the
// wire needed nothing. What the client needed is to show it where the
// command zone's actions live. #2349: that is the castable strip beside
// your hand, since the command zone tile is gone: the strip hands the
// rows to the commander's Card, whose popover (right-click, as on a
// hand card) offers them with #1227's shortfall greying.

import { describe, it, expect, afterEach } from "vitest";

import ExileStrip from "./components/board/ExileStrip.svelte";
import { legalActionsOf } from "./legalActions";
import { closeAbilityPopover } from "./abilityPopover";
import { PLAYS_HELD_REASON, _resetForTests as resetDock, pushDockRequest } from "./dock";
import type { CardView, GameView } from "./protocol";
import { render, click, cleanup, flushSync } from "./test/render.svelte";

afterEach(() => {
  closeAbilityPopover();
  cleanup();
  resetDock();
});

const yuriko = (returnCards: string[], withRows = true): CardView =>
  ({
    instance_id: "yuriko",
    name: "Yuriko, the Tiger's Shadow",
    owner: "me",
    controller: "me",
    is_commander: true,
    type_line: "Legendary Creature — Human Ninja",
    zone_abilities: withRows
      ? [
          {
            index: 0,
            label:
              "Commander ninjutsu {U}{B} ({U}{B}, Return an unblocked attacker you control to hand: " +
              "Put this card onto the battlefield from your hand or the command zone tapped and attacking.)",
            mana_cost: "{U}{B}",
            return_label: "an unblocked attacker you control",
            return_options: { cards: returnCards, min: 1, max: 1 },
          },
        ]
      : undefined,
  }) as unknown as CardView;

function snap(card: CardView): GameView {
  return {
    id: "g",
    state: "active",
    seats: [
      {
        id: "me",
        name: "Me",
        hand: { kind: "hand", count: 0, cards: [] },
        command: { kind: "command", count: 1, cards: [card] },
      },
    ],
    battlefield: { kind: "battlefield", count: 0, cards: [] },
    stack: { kind: "stack", count: 0, cards: [] },
    exile: { kind: "exile", count: 0, cards: [] },
    turn: {
      seq: 4,
      number: 4,
      active_seat: 0,
      priority_holder: 0,
      phase: "combat",
      step: "declare_blockers",
    },
  } as unknown as GameView;
}

function mountStrip(card: CardView, withHandler = true) {
  const fired: Array<[string, number]> = [];
  const cast: string[] = [];
  const r = render(
    ExileStrip as never,
    {
      view: snap(card),
      viewerID: "me",
      onCastCard: (c: CardView) => cast.push(c.instance_id),
      ...(withHandler
        ? {
            onActivateAbility: (c: CardView, index: number) => fired.push([c.instance_id, index]),
          }
        : {}),
    } as never,
  );
  return { container: r.container, fired, cast };
}

function openPopover(container: HTMLElement): NodeListOf<HTMLButtonElement> {
  const el = container.querySelector<HTMLElement>(".card[aria-label^='Yuriko']")!;
  const r = el.getBoundingClientRect();
  el.dispatchEvent(
    new MouseEvent("contextmenu", {
      bubbles: true,
      cancelable: true,
      clientX: r.left + r.width / 2,
      clientY: r.top + r.height / 2,
    }),
  );
  flushSync();
  return container.querySelectorAll<HTMLButtonElement>('[role="menuitem"]');
}

const ninjutsuRow = (rows: NodeListOf<HTMLButtonElement>) =>
  Array.from(rows).find((r) => r.textContent?.includes("Commander ninjutsu {U}{B}"));

describe("commander ninjutsu in the strip beside the hand", () => {
  it("offers the row in the commander's popover and fires it, without casting", () => {
    const strip = mountStrip(yuriko(["rat"]));
    const row = ninjutsuRow(openPopover(strip.container));
    expect(row).toBeDefined();
    expect(row!.disabled).toBe(false);
    click(row!);
    flushSync();
    expect(strip.fired).toEqual([["yuriko", 0]]);
    expect(strip.cast).toEqual([]);
  });

  it("greys the row while no unblocked attacker can pay", () => {
    const strip = mountStrip(yuriko([]));
    const row = ninjutsuRow(openPopover(strip.container));
    expect(row).toBeDefined();
    expect(row!.disabled).toBe(true);
    click(row!);
    flushSync();
    expect(strip.fired).toEqual([]);
  });

  it("offers nothing on a commander with no command-zone ability", () => {
    const strip = mountStrip(yuriko([], false));
    expect(ninjutsuRow(openPopover(strip.container))).toBeUndefined();
  });

  it("offers nothing without an ability handler", () => {
    const strip = mountStrip(yuriko(["rat"]), false);
    expect(ninjutsuRow(openPopover(strip.container))).toBeUndefined();
  });
});

// The commander can't be cast in the declare blockers step, but the
// ability the server lists for it is live: the card is lit and not dimmed,
// and a plain click opens the popover, as a hand card's does (#3280).
describe("a commander with a live command-zone ability", () => {
  const pass = { type: "pass_priority", player: "me", kind: "pass", label: "pass" };
  const cast = {
    type: "cast_spell",
    player: "me",
    kind: "cast",
    label: "Cast",
    source: "yuriko",
    params: { instance_id: "yuriko", from_zone: "command" },
  };
  function mount(opts: { live: boolean; castable?: boolean }) {
    const view = {
      ...snap(yuriko(["rat"])),
      legal_moves: opts.castable ? [pass, cast] : [pass],
      legal_actions: {
        pass: true,
        sources: {
          ...(opts.live || opts.castable
            ? {
                yuriko: {
                  kinds: [...(opts.live ? ["activate"] : []), ...(opts.castable ? ["cast"] : [])],
                  zones: ["command"],
                  moves: 1,
                  ...(opts.live ? { abilities: ["own:0"] } : {}),
                },
              }
            : {}),
        },
      },
    } as unknown as GameView;
    view.seats[0].command.cards![0].zone_abilities![0].ref = "own:0";
    const fired: Array<[string, number]> = [];
    const casts: string[] = [];
    const legal = legalActionsOf(view);
    const { container } = render(
      ExileStrip as never,
      {
        view,
        viewerID: "me",
        legal,
        legalGate: legal,
        onCastCard: (c: CardView) => casts.push(c.instance_id),
        onActivateAbility: (c: CardView, index: number) => fired.push([c.instance_id, index]),
      } as never,
    );
    const card = container.querySelector<HTMLElement>(".card[aria-label^='Yuriko']")!;
    return { container, card, slot: card.closest<HTMLElement>(".strip-slot")!, fired, casts };
  }

  it("is lit, and a click opens the popover that activates it", () => {
    const m = mount({ live: true });
    expect(m.slot.classList.contains("blocked")).toBe(false);
    expect(m.slot.title).toContain("Click for its other abilities.");
    expect(m.card.querySelector(".ready-pips")).not.toBeNull();
    click(m.card);
    flushSync();
    const row = ninjutsuRow(m.container.ownerDocument.querySelectorAll('[role="menuitem"]'));
    expect(row).toBeDefined();
    click(row!);
    flushSync();
    expect(m.fired).toEqual([["yuriko", 0]]);
    expect(m.casts).toEqual([]);
  });

  it("stays dimmed and inert while the server lists no move for it", () => {
    const m = mount({ live: false });
    expect(m.slot.classList.contains("blocked")).toBe(true);
    expect(m.slot.title).not.toContain("Click for");
    expect(m.card.querySelector(".ready-pips")).toBeNull();
    click(m.card);
    flushSync();
    expect(m.container.ownerDocument.querySelector('[role="menuitem"]')).toBeNull();
  });

  // #8886: a click meant for the sheet starts nothing here.
  it("is dimmed and inert while a cost sheet is open, and comes back after", () => {
    const m = mount({ live: true });
    const sheet = pushDockRequest({
      rank: "flow",
      label: "Discard a card",
      sheet: { key: "sheet", attach: () => () => {}, holdsPlays: true },
    } as never);
    flushSync();
    expect(m.slot.classList.contains("blocked")).toBe(true);
    expect(m.slot.title).toBe(PLAYS_HELD_REASON);
    expect(m.card.querySelector(".ready-pips")).toBeNull();
    click(m.card);
    flushSync();
    expect(m.container.ownerDocument.querySelector('[role="menuitem"]')).toBeNull();

    sheet.close();
    flushSync();
    click(m.card);
    flushSync();
    expect(m.container.ownerDocument.querySelector('[role="menuitem"]')).not.toBeNull();
  });

  it("keeps the click as the cast while it can be cast", () => {
    const m = mount({ live: true, castable: true });
    expect(m.card.querySelector(".ready-pips")).not.toBeNull();
    click(m.card);
    flushSync();
    expect(m.casts).toEqual(["yuriko"]);
  });
});
