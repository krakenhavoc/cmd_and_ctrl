// @vitest-environment jsdom
//
// #9354: a Two-Headed Giant teammate's hand is labelled as theirs (they may
// look at each other's hands, CR 810.5), and every other hand as before.

import { afterEach, expect, it, vi } from "vitest";

vi.mock("./sounds", () => ({ play: () => {} }));

import PlayerPanel from "./components/board/PlayerPanel.svelte";
import { L } from "./labels";
import type { GameView, PlayerView } from "./protocol";
import { cleanup, render } from "./test/render.svelte";

afterEach(() => cleanup());

const zone = (kind: string, owner?: string) => ({ kind, owner, count: 0, cards: [] });

const seats = (teams: boolean): PlayerView[] =>
  ["me", "mate", "foe", "foe2"].map(
    (id, n) =>
      ({
        id,
        name: id,
        seat: n,
        life: 30,
        ...(teams ? { team: n < 2 ? 1 : 2 } : {}),
        library: zone("library", id),
        hand: zone("hand", id),
        graveyard: zone("graveyard", id),
        command: zone("command", id),
        commander_damage: {},
        life_history: [],
        mana_pool: [],
      }) as unknown as PlayerView,
  );

function handLabel(owner: number, viewerID: string | null, teams: boolean): string | null {
  const view = {
    id: "g1",
    state: "active",
    seats: seats(teams),
    battlefield: zone("battlefield"),
    stack: zone("stack"),
    exile: zone("exile"),
    stack_items: [],
    pending_triggers: [],
    pending_choices: [],
    turn: { number: 1, active_seat: 0, priority_holder: 0, phase: "main1", step: "precombat_main" },
    mulligans_open: false,
  } as unknown as GameView;
  const seat = view.seats[owner];
  const { container } = render(
    PlayerPanel as never,
    {
      seat,
      isSelf: seat.id === viewerID,
      isActive: false,
      hasPriority: false,
      viewerID,
      isAdmin: false,
      sendAction: () => {},
      isMonarch: false,
      isInitiative: false,
      view,
      controlledCards: [],
      exile: zone("exile"),
      combatMode: "idle",
      selectedCombatCardID: null,
      onSelectCombatCard: () => {},
      onDeclareAttack: () => {},
      onDeclareBlock: () => {},
      onTapToggle: () => {},
      onPlayCard: () => {},
      onDrawCard: () => {},
      onActivateAbility: () => {},
      onManaAbilityCost: () => {},
    } as never,
  );
  return container.querySelector("[data-hand-owner] .hand")!.getAttribute("aria-label");
}

it.each([
  ["your own, with teams", 0, "me", true, L.yourHand],
  ["your teammate's", 1, "me", true, L.teammateHand],
  ["an opposing team's", 2, "me", true, "opponent hand"],
  ["a spectator's view of a team", 1, null, true, "opponent hand"],
  ["another player's in a free-for-all", 1, "me", false, "opponent hand"],
])("%s", (_what, owner, viewer, teams, label) => {
  expect(handLabel(owner, viewer, teams)).toBe(label);
});
