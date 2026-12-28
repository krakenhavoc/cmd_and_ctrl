// @vitest-environment jsdom
//
// #9322: the "taking the turn" bar is on both teammates' boards during a
// shared team turn (CR 805.4a), and on the active seat's alone at any
// other table.

import { afterEach, beforeEach, expect, it, vi } from "vitest";

vi.mock("./sounds", () => ({ play: vi.fn() }));

import Board from "./components/board/Board.svelte";
import { resetSettings } from "./settings";
import { cleanup, render } from "./test/render.svelte";
import { teamView } from "./test/teamView";

class FakeObserver {
  observe(): void {}
  unobserve(): void {}
  disconnect(): void {}
}

beforeEach(() => {
  vi.stubGlobal("ResizeObserver", FakeObserver);
  vi.stubGlobal("fetch", async () => ({ ok: true, status: 200, json: async () => ({}) }));
  resetSettings();
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  resetSettings();
});

function marked(kind: "2hg" | "emperor" | "ffa", viewerID: string | null, activeTeam = 1) {
  const turn = kind === "2hg" ? { active_team: activeTeam, active_seat: activeTeam * 2 - 2 } : {};
  const { container } = render(
    Board as never,
    {
      view: teamView(kind, turn),
      viewerID,
      isAdmin: false,
      sendAction: () => {},
      combatMode: "idle",
      selectedCombatCardID: null,
      onSelectCombatCard: () => {},
      onDeclareAttack: () => {},
      onDeclareBlock: () => {},
    } as never,
  );
  return container.querySelectorAll(".seat-turn").length;
}

for (const viewer of ["ann", "ben", "cy", null]) {
  it(`marks both teammates for ${viewer ?? "a spectator"}`, () => {
    expect(marked("2hg", viewer)).toBe(2);
    cleanup();
    expect(marked("2hg", viewer, 2)).toBe(2);
    cleanup();
    expect(marked("emperor", viewer)).toBe(1);
    cleanup();
    expect(marked("ffa", viewer)).toBe(1);
  });
}
