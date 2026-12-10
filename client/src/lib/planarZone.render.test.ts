// @vitest-environment jsdom
//
// ADR 0216 §10: the face-up plane beside the table. It draws the plane
// with its name, the deck's count under its contract label and the
// planar controller, and nothing at a table that does not play
// Planechase.

import { afterEach, describe, expect, it, vi } from "vitest";

import PlanarZone from "./components/board/PlanarZone.svelte";
import { L } from "./labels";
import type { GameView } from "./protocol";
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

describe("PlanarZone", () => {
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
    const button = container.querySelector<HTMLButtonElement>(
      `[aria-label="${L.planeAbility("Fixture Plane", "{5}")}"]`,
    );
    expect(button).not.toBeNull();
    expect(button!.disabled).toBe(false);
    button!.click();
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
    const buttons = container.querySelectorAll<HTMLButtonElement>("button.plane-ability");
    expect(buttons.length).toBe(1);
    expect(buttons[0].disabled).toBe(true);
  });

  it("says when the first plane is still to come", () => {
    const { container } = render(
      PlanarZone as never,
      { view: view({ deck_count: 74, face_up: [], die_rolls: 0, die_cost: "{0}" }) } as never,
    );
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
