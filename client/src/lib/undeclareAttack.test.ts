// S82 S11-07: the card menu's "Take back attack" row, offered on a staged
// attacker the server lists an `undeclare_attack` move for (an odd
// declaration under "You can't attack with an odd number of creatures").
import { describe, expect, it } from "vitest";
import { buildMenuSections, type MenuItem } from "./contextMenu.logic";
import { L } from "./labels";
import { NO_LEGAL_ACTIONS, legalActionsOf } from "./legalActions";
import type { CardView, GameView, PlayerView, ZoneView } from "./protocol";

function zone(kind: string, owner: string | undefined, cards: CardView[]): ZoneView {
  return { kind, owner, count: cards.length, cards };
}

function seat(id: string, name: string, n: number): PlayerView {
  return {
    id,
    name,
    seat: n,
    life: 40,
    library: zone("library", id, []),
    hand: zone("hand", id, []),
    graveyard: zone("graveyard", id, []),
    command: zone("command", id, []),
    commander_damage: {},
    life_history: [],
  };
}

const attacker = (id: string): CardView => ({
  instance_id: id,
  name: id,
  owner: "me",
  controller: "me",
  type_line: "Creature — Bear",
  attacking_target: "bob",
  tapped: true,
});

function snap(offered: boolean): GameView {
  return {
    id: "g1",
    state: "active",
    seats: [seat("me", "Me", 0), seat("bob", "Bob", 1)],
    battlefield: zone("battlefield", undefined, [attacker("a"), attacker("b"), attacker("c")]),
    stack: zone("stack", undefined, []),
    exile: zone("exile", undefined, []),
    turn: {
      seq: 1,
      number: 3,
      active_seat: 0,
      priority_holder: 0,
      phase: "combat",
      step: "declare_attackers",
    },
    mulligans_open: false,
    legal_actions: {
      pass: !offered,
      sources: offered
        ? {
            a: { kinds: ["undeclare_attack" as const], moves: 1 },
            b: { kinds: ["undeclare_attack" as const], moves: 1 },
            c: { kinds: ["undeclare_attack" as const], moves: 1 },
          }
        : {},
    },
  };
}

const combat = (v: GameView, id: string): MenuItem[] => {
  const gate = legalActionsOf(v);
  const card = v.battlefield.cards.find((c) => c.instance_id === id)!;
  return (
    buildMenuSections(v, card, "me", false, gate, gate).find((s) => s.id === "combat")?.items ?? []
  );
};

describe("Take back attack", () => {
  it("reads the undeclare_attack move off the digest", () => {
    expect(legalActionsOf(snap(true)).canUndeclareAttack("c")).toBe(true);
    expect(legalActionsOf(snap(false)).canUndeclareAttack("c")).toBe(false);
    expect(NO_LEGAL_ACTIONS.canUndeclareAttack("c")).toBe(false);
  });

  it("is the card menu's row on an offered staged attacker, sending undeclare_attacker", () => {
    const row = combat(snap(true), "c").find((i) => i.id === "combat-undeclare");
    expect(row?.label).toBe(L.takeBackAttack);
    expect(row?.action).toEqual({ type: "undeclare_attacker", params: { attacker: "c" } });
  });

  it("is absent when the server offers none", () => {
    expect(combat(snap(false), "c").some((i) => i.id === "combat-undeclare")).toBe(false);
  });
});
