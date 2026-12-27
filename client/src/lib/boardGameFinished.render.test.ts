// @vitest-environment jsdom
//
// #8974: once a game is finished (the table ended, or its match is
// between games) nobody has priority, though the view keeps the last
// holder. A bot or an agent that held it stops reading "thinking…".

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

vi.mock("./sounds", () => ({ play: vi.fn() }));

import Board from "./components/board/Board.svelte";
import type { GameView, PlayerView } from "./protocol";
import { resetSettings } from "./settings";
import { dockTestView } from "./test/dockView";
import { cleanup, render } from "./test/render.svelte";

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

// The opponent (seat 1) holds priority on its own turn.
function held(opp: Partial<PlayerView>, over: Partial<GameView> = {}): GameView {
  const v = dockTestView(over);
  v.seats[1] = { ...v.seats[1], ...opp };
  v.turn = { ...v.turn, active_seat: 1, priority_holder: 1 };
  return v;
}

const BETWEEN: Partial<GameView> = {
  match: {
    best_of: 3,
    game: 1,
    wins: [0, 1],
    sideboarding: {
      deadline: "2026-11-11T00:03:00Z",
      seconds_left: 125,
      ready: [1],
      chooser_seat: 0,
      deck_min: 60,
      sideboard_max: 15,
    },
  },
};

function mount(view: GameView) {
  return render(
    Board as never,
    {
      view,
      viewerID: "me",
      isAdmin: false,
      sendAction: () => {},
      combatMode: "idle",
      selectedCombatCardID: null,
      onSelectCombatCard: () => {},
      onDeclareAttack: () => {},
      onDeclareBlock: () => {},
    } as never,
  );
}

describe("a finished game's board", () => {
  for (const [who, opp] of [
    ["bot", { is_bot: true, bot_tier: "heuristic" }],
    ["agent", { is_agent: true, agent_client: "claude-code" }],
  ] as const) {
    it(`says the ${who} is thinking during the game only`, () => {
      const { container, setProps } = mount(held(opp));
      expect(container.textContent).toContain("thinking…");
      setProps({ view: held(opp, { state: "ended" }) } as never);
      expect(container.textContent).not.toContain("thinking…");
      // An undo of the end puts the holder back.
      setProps({ view: held(opp) } as never);
      expect(container.textContent).toContain("thinking…");
      setProps({ view: held(opp, BETWEEN) } as never);
      expect(container.textContent).not.toContain("thinking…");
    });
  }
});
