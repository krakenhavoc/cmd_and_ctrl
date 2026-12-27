// incomingAttack.test.ts: what the block question says about the attack
// (#9268), and what the attack prompt says to click (#9286).

import { describe, expect, it } from "vitest";

import {
  attackPlaces,
  blockRequest,
  combatSelectionRequest,
  incomingAttackLine,
} from "./combatDock";
import type { CardView, GameView } from "./protocol";

const seats = ["Rowan", "Mara", "Theo", "Dev"].map((name, seat) => ({ id: name, name, seat }));
let n = 0;
const card = (name: string, controller: string, over: Partial<CardView> = {}): CardView =>
  ({ instance_id: `c${n++}`, name, controller, ...over }) as CardView;
const attacks = (name: string, target: string, over: Partial<CardView> = {}): CardView =>
  card(name, "Mara", {
    attacking_target: target,
    attacking_target_kind: "player",
    defending_player: target,
    ...over,
  });
const line = (cards: CardView[], teams = false): string =>
  incomingAttackLine(
    {
      seats: teams ? seats.map((s) => ({ ...s, team: s.seat < 2 ? 1 : 2 })) : seats,
      battlefield: { cards },
      turn: { active_seat: 1, step: "declare_blockers", ...(teams ? { active_team: 1 } : {}) },
    } as unknown as GameView,
    teams ? "Theo" : "Rowan",
  );

describe("incomingAttackLine", () => {
  it("names the attacker and counts creatures of one name", () => {
    const goblins = [attacks("Raging Goblin", "Rowan"), attacks("Raging Goblin", "Rowan")];
    expect(line(goblins)).toBe("Mara attacks you with 2 Raging Goblins");
    expect(line([...goblins, attacks("Hill Giant", "Rowan")])).toBe(
      "Mara attacks you with 2 Raging Goblins and Hill Giant",
    );
  });

  it("says nothing of attacks on somebody else, and is empty with none on you", () => {
    expect(line([attacks("Hill Giant", "Dev")])).toBe("");
    expect(line([attacks("Hill Giant", "Dev"), attacks("Ornithopter", "Rowan")])).toBe(
      "Mara attacks you with Ornithopter",
    );
  });

  it("caps a long list", () => {
    const names = ["A", "B", "C", "D", "E", "E"];
    expect(line(names.map((x) => attacks(x, "Rowan")))).toBe(
      "Mara attacks you with A, B, C and 3 more",
    );
  });

  it("does not make up plurals", () => {
    const two = (name: string) =>
      line([attacks(name, "Rowan"), attacks(name, "Rowan")]).replace("Mara attacks you with ", "");
    expect(two("Llanowar Elf")).toBe("2 Llanowar Elves");
    expect(two("Snapping Harpy")).toBe("2 Snapping Harpies");
    expect(two("Grizzly Bears")).toBe("2 Grizzly Bears");
    expect(two("Knight of Grace")).toBe("2 Knight of Grace");
    expect(two("Shaman")).toBe("2 Shamans");
    expect(two("")).toBe("2 face-down creatures");
  });

  it("names a planeswalker and a battle attacked, and drops the names from three targets on", () => {
    const jace = card("Jace Beleren", "Rowan");
    const siege = card("Invasion of Zendikar", "Dev");
    const atJace = attacks("Goblin Guide", jace.instance_id, {
      attacking_target_kind: "planeswalker",
      defending_player: "Rowan",
    });
    const atSiege = attacks("Hill Giant", siege.instance_id, {
      attacking_target_kind: "battle",
      defending_player: "Rowan",
    });
    expect(line([jace, atJace])).toBe("Mara attacks your Jace Beleren with Goblin Guide");
    expect(line([jace, atJace, attacks("Ornithopter", "Rowan")])).toBe(
      "Mara attacks you with Ornithopter, and your Jace Beleren with Goblin Guide",
    );
    expect(line([jace, siege, atJace, atSiege, attacks("Ornithopter", "Rowan")])).toBe(
      "Mara attacks you, your Jace Beleren and Invasion of Zendikar with 3 creatures",
    );
  });

  it("does not call a planeswalker that left combat a player", () => {
    const gone = attacks("Hill Giant", "gone", {
      attacking_target_kind: undefined,
      defending_player: "Rowan",
    });
    expect(line([gone])).toBe("Mara attacks a permanent that has left combat with Hill Giant");
  });

  it("covers the whole team in Two-Headed Giant, and both attackers", () => {
    const both = [
      attacks("Hill Giant", "Theo"),
      attacks("Ornithopter", "Dev", { controller: "Rowan" }),
    ];
    expect(line(both, true)).toBe(
      "Rowan and Mara attack your team with Hill Giant and Ornithopter",
    );
    expect(line([both[0]!], true)).toBe("Mara attacks you with Hill Giant");
    expect(line([both[1]!], true)).toBe("Rowan attacks Dev with Ornithopter");
  });

  it("opens the block question, until a blocker is staged", () => {
    const ask = (staged: number, attack?: string) =>
      blockRequest(staged, () => {}, undefined, "", attack).question;
    expect(ask(0, "Mara attacks you with Hill Giant")).toBe(
      "Mara attacks you with Hill Giant. Declare blockers",
    );
    expect(ask(0)).toBe("Choose blockers, or declare none");
    expect(ask(1, "Mara attacks you with Hill Giant")).toBe("1 blocker declared");
  });
});

describe("the attack prompt's places (#9286)", () => {
  const view = {
    turn: {
      attack_targets: [
        { kind: "player", id: "Dev" },
        { kind: "planeswalker", id: "jace" },
        { kind: "battle", id: "siege" },
      ],
    },
  } as unknown as GameView;

  it("mentions a planeswalker or battle only when the creature may attack one", () => {
    expect(attackPlaces(["Dev"], view)).toBe("an opponent's seat");
    expect(attackPlaces(["Dev", "jace"], view)).toBe("an opponent's seat or planeswalker");
    expect(attackPlaces(["Dev", "siege"], view)).toBe("an opponent's seat or a battle");
    expect(attackPlaces(["Dev", "jace", "siege"], view)).toBe(
      "an opponent's seat or planeswalker, or a battle",
    );
  });

  it("says so in the question", () => {
    const places = attackPlaces(["Dev", "jace"], view);
    for (const adds of [false, true]) {
      expect(
        combatSelectionRequest("attacker", "Bear", () => {}, null, adds, null, places).question,
      ).toContain("click an opponent's seat or planeswalker to commit");
    }
  });
});
