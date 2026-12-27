// @vitest-environment jsdom
//
// ADR 0216 §10: the face-up plane beside the table, a tab with its name
// (#8799) that opens to the plane, the deck's count under its contract
// label and the planar controller. Nothing at a table that does not play
// Planechase.

import { afterEach, describe, expect, it, vi } from "vitest";

import PlanarZone from "./components/board/PlanarZone.svelte";
import { L } from "./labels";
import type { GameView } from "./protocol";
import { flushSync } from "svelte";
import { cleanup, render } from "./test/render.svelte";

afterEach(cleanup);

function view(planechase?: GameView["planechase"]): GameView {
  return {
    id: "g",
    state: "active",
    seats: [
      { id: "alice", seat: 0, name: "Alice" },
      { id: "bob", seat: 1, name: "Bob" },
    ],
    turn: { active_seat: 1, priority_holder: 1, step: "precombat_main", number: 2 },
    battlefield: { count: 0, cards: [] },
    stack: { count: 0, cards: [] },
    exile: { count: 0, cards: [] },
    planechase,
  } as unknown as GameView;
}

const PLANE = {
  instance_id: "p1",
  name: "Fixture Plane",
  owner: "bob",
  controller: "bob",
  type_line: "Plane — Fixtureworld",
  layout: "planar",
};

function tabOf(container: Element): HTMLButtonElement {
  return container.querySelector<HTMLButtonElement>(`[aria-label^="${L.planarTab.any.stem}"]`)!;
}

function openTab(container: Element): void {
  flushSync(() => tabOf(container).click());
}

const ONE_PLANE = {
  planar_controller: "bob",
  deck_count: 73,
  face_up: [PLANE as never],
  die_rolls: 0,
  die_cost: "{0}",
};

describe("PlanarZone", () => {
  // #8799: the plane drawn in full covered the creatures beside it.
  it("is a closed tab with the plane's name until it is opened", () => {
    const { container } = render(PlanarZone as never, { view: view(ONE_PLANE) } as never);
    const tab = tabOf(container);
    expect(tab.textContent).toContain("Fixture Plane");
    expect(tab.getAttribute("aria-expanded")).toBe("false");
    expect(container.querySelector(".panel")).toBeNull();
    // Closed, the name is where an arrow from the plane starts.
    expect(tab.querySelector('[data-instance-id="p1"]')?.textContent).toBe("Fixture Plane");

    openTab(container);
    expect(tab.getAttribute("aria-expanded")).toBe("true");
    expect(container.querySelector(".panel")).not.toBeNull();
    openTab(container);
    expect(container.querySelector(".panel")).toBeNull();
  });

  it("opens while a mouse is over it, not for a finger, which taps", () => {
    const { container } = render(PlanarZone as never, { view: view(ONE_PLANE) } as never);
    const zone = container.querySelector(`[aria-label="${L.planarZone}"]`)!;
    const over = (type: string, pointerType: string) =>
      flushSync(() =>
        zone.dispatchEvent(Object.assign(new Event(type), { pointerType }) as PointerEvent),
      );
    over("pointerenter", "touch");
    expect(container.querySelector(".panel")).toBeNull();
    over("pointerenter", "mouse");
    expect(container.querySelector(".panel")).not.toBeNull();
    over("pointerleave", "mouse");
    expect(container.querySelector(".panel")).toBeNull();
  });

  it("closes on Escape and on a press elsewhere", () => {
    const { container } = render(PlanarZone as never, { view: view(ONE_PLANE) } as never);
    openTab(container);
    flushSync(() =>
      tabOf(container).dispatchEvent(
        new KeyboardEvent("keydown", { key: "Escape", bubbles: true }),
      ),
    );
    expect(container.querySelector(".panel")).toBeNull();
    openTab(container);
    flushSync(() => document.body.dispatchEvent(new Event("pointerdown", { bubbles: true })));
    expect(container.querySelector(".panel")).toBeNull();
  });

  it("marks the closed tab while one of the plane's abilities is usable", () => {
    const row = { index: 0, label: "{5}: Fight." };
    const planes = { ...ONE_PLANE, face_up: [{ ...PLANE, zone_abilities: [row] } as never] };
    const props = (hasPriority: boolean) =>
      ({ view: view(planes), hasPriority, onActivateAbility: () => {} }) as never;
    const usable = render(PlanarZone as never, props(true)).container;
    expect(tabOf(usable).classList.contains("usable")).toBe(true);
    const waiting = render(PlanarZone as never, props(false)).container;
    expect(tabOf(waiting).classList.contains("usable")).toBe(false);
  });

  it("draws nothing at a table without Planechase", () => {
    const { container } = render(PlanarZone as never, { view: view() } as never);
    expect(container.querySelector('[role="group"]')).toBeNull();
  });

  it("draws the face-up plane, the deck count and the planar controller", () => {
    const { container } = render(
      PlanarZone as never,
      {
        view: view({
          planar_controller: "bob",
          deck_count: 73,
          face_up: [PLANE as never],
          die_rolls: 0,
          die_cost: "{0}",
        }),
      } as never,
    );
    openTab(container);
    const zone = container.querySelector(`[aria-label="${L.planarZone}"]`);
    expect(zone).not.toBeNull();
    expect(zone!.textContent).toContain("Fixture Plane");
    expect(zone!.textContent).toContain("Bob");
    const deck = container.querySelector(`[aria-label="${L.planarDeck(73)}"]`);
    expect(deck?.textContent).toContain("73 planes");
  });

  // S9-02 (CR 311.4): a plane's activated ability is a button under it,
  // on the frame the server sent the rows to (the planar controller's).
  it("offers the plane's activated ability and hands it to the announce chain", () => {
    const onActivateAbility = vi.fn();
    const row = {
      index: 0,
      label: "{5}: Target creature you control fights target creature an opponent controls.",
    };
    const { container } = render(
      PlanarZone as never,
      {
        view: view({
          planar_controller: "bob",
          deck_count: 73,
          face_up: [{ ...PLANE, zone_abilities: [row] } as never],
          die_rolls: 0,
          die_cost: "{0}",
        }),
        hasPriority: true,
        onActivateAbility,
      } as never,
    );
    openTab(container);
    const button = container.querySelector<HTMLButtonElement>(
      `[aria-label="${L.planeAbility("Fixture Plane", "{5}")}"]`,
    );
    expect(button).not.toBeNull();
    expect(button!.disabled).toBe(false);
    flushSync(() => button!.click());
    // Out of the way of the choices the ability asks for.
    expect(container.querySelector(".panel")).toBeNull();
    expect(onActivateAbility).toHaveBeenCalledOnce();
    expect(onActivateAbility.mock.calls[0][0].instance_id).toBe("p1");
    expect(onActivateAbility.mock.calls[0][1]).toBe(0);
  });

  it("disables the plane's ability without priority and draws none without rows", () => {
    const row = { index: 0, label: "{5}: Fight." };
    const { container } = render(
      PlanarZone as never,
      {
        view: view({
          planar_controller: "bob",
          deck_count: 73,
          face_up: [
            { ...PLANE, zone_abilities: [row] } as never,
            { ...PLANE, instance_id: "p2", name: "Other Plane" } as never,
          ],
          die_rolls: 0,
          die_cost: "{0}",
        }),
        hasPriority: false,
        onActivateAbility: () => {},
      } as never,
    );
    openTab(container);
    const buttons = container.querySelectorAll<HTMLButtonElement>("button.plane-ability");
    expect(buttons.length).toBe(1);
    expect(buttons[0].disabled).toBe(true);
  });

  it("says when the first plane is still to come", () => {
    const { container } = render(
      PlanarZone as never,
      { view: view({ deck_count: 74, face_up: [], die_rolls: 0, die_cost: "{0}" }) } as never,
    );
    openTab(container);
    expect(container.textContent).toContain("after the mulligans");
  });

  // S10-06 (CR 605.1a): a plane's mana ability is a button too, handed to
  // the mana chain, and needs no priority (CR 605.3a).
  it("offers the plane's mana ability without priority", () => {
    const onActivateManaAbility = vi.fn();
    const row = {
      index: 0,
      label: "Sacrifice three Foods: Add {W}{U}{B}{R}{G}.",
      produced: "{W}{U}{B}{R}{G}",
    };
    const { container } = render(
      PlanarZone as never,
      {
        view: view({
          planar_controller: "bob",
          deck_count: 73,
          face_up: [{ ...PLANE, zone_mana_abilities: [row] } as never],
          die_rolls: 0,
          die_cost: "{0}",
        }),
        hasPriority: false,
        onActivateManaAbility,
      } as never,
    );
    openTab(container);
    const button = container.querySelector<HTMLButtonElement>(
      `[aria-label="${L.planeAbility("Fixture Plane", "Sacrifice three Foods")}"]`,
    );
    expect(button).not.toBeNull();
    expect(button!.disabled).toBe(false);
    button!.click();
    expect(onActivateManaAbility).toHaveBeenCalledOnce();
    expect(onActivateManaAbility.mock.calls[0][0].instance_id).toBe("p1");
  });
});
