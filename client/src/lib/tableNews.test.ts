// tableNews.test.ts: which frames the table's announcer speaks on, and what
// it says (#9270).

import { describe, expect, it } from "vitest";

import { L } from "./labels";
import type { CardView, GameView, LogEvent } from "./protocol";
import { emptyNewsTracker, trackNews } from "./tableNews";

const ME = "me";
const NAMES = ["Me", "Mara", "Theo", "Dev"];
const IDS = [ME, "mara", "theo", "dev"];

const card = (id: string, name: string, controller: string, type = "Creature"): CardView =>
  ({ instance_id: id, name, controller, owner: controller, type_line: type }) as CardView;

const FIELD = [
  card("bears", "Grizzly Bears", ME),
  card("giant", "Hill Giant", ME),
  card("elf", "Llanowar Elves", ME),
  card("ring", "Sol Ring", ME, "Artifact"),
  card("jace", "Jace Beleren", ME, "Legendary Planeswalker — Jace"),
  card("g1", "Raging Goblin", "mara"),
  card("g2", "Raging Goblin", "mara"),
  card("ogre", "Gray Ogre", "mara"),
];

function view(log: LogEvent[], field: CardView[] = FIELD, out: number[] = []): GameView {
  return {
    seats: IDS.map((id, n) => ({ id, name: NAMES[n], seat: n, eliminated: out.includes(n) })),
    battlefield: { kind: "battlefield", count: field.length, cards: field },
    log,
  } as unknown as GameView;
}
const without = (...ids: string[]) => FIELD.filter((c) => !ids.includes(c.instance_id));

let seq = 1;
const entry = (kind: LogEvent["kind"], extra: Partial<LogEvent> = {}): LogEvent => ({
  seq: ++seq,
  kind,
  seat: 1,
  text: "",
  ...extra,
});
const leaves = (id: string, to = "graveyard", extra: Partial<LogEvent> = {}) =>
  entry("zone", { card_id: id, old_zone: "battlefield", new_zone: to, ...extra });
const attack = (id: string, extra: Partial<LogEvent> = { target_seat: 0 }) =>
  entry("attack", { card_id: id, ...extra });

/** What is said when `after` follows a primed, empty frame. */
function said(after: GameView, viewer: string | null = ME): string {
  const primed = trackNews(emptyNewsTracker(), view([]), viewer);
  return trackNews(primed.tracker, after, viewer).text;
}

describe("what is said", () => {
  it("says who attacks you and with what, alike ones counted", () => {
    expect(said(view([attack("ogre")]))).toBe("Mara attacks you with Gray Ogre.");
    expect(said(view([attack("g1"), attack("g2"), attack("ogre")]))).toBe(
      "Mara attacks you with 2 Raging Goblins and Gray Ogre.",
    );
  });

  it("counts a crowd of different attackers, and never names a face-down one", () => {
    const crowd = ["A", "B", "C", "D"].map((n) => card(n, n, "mara"));
    expect(
      said(
        view(
          crowd.map((c) => attack(c.instance_id)),
          crowd,
        ),
      ),
    ).toBe("Mara attacks you with 4 creatures.");
    const morph = { ...card("m", "", "mara"), face_down: true };
    expect(said(view([attack("m")], [morph]))).toBe("Mara attacks you with a face-down creature.");
  });

  it("says when your planeswalker is attacked, and not when another player is", () => {
    expect(said(view([attack("g1", { target: "jace" }), attack("g2")]))).toBe(
      "Mara attacks your Jace Beleren with Raging Goblin. Mara attacks you with Raging Goblin.",
    );
    expect(said(view([attack("g1", { target_seat: 2 })]))).toBe("");
  });

  it("says when a battle you protect is attacked, and not another player's", () => {
    const siege = { ...card("siege", "Invasion of Belenon", "mara", "Battle — Siege") };
    const hit = (protector_player: string) =>
      said(view([attack("ogre", { target: "siege" })], [...FIELD, { ...siege, protector_player }]));
    expect(hit(ME)).toBe("Mara attacks Invasion of Belenon, which you protect, with Gray Ogre.");
    expect(hit("theo")).toBe("");
  });

  // #9508, CR 508.4: they enter attacking and never attacked, so the server
  // logs no attack for them.
  it("says when creatures enter attacking you, and never that they attacked", () => {
    const token = (id: string, attacking_target: string) => ({
      ...card(id, "Soldier", "mara"),
      attacking_target,
    });
    const made = [entry("token", { card_id: "s1" }), entry("token", { card_id: "s2" })];
    const now = (...cards: CardView[]) => said(view(made, [...FIELD, ...cards]));
    expect(now(token("s1", ME), token("s2", ME))).toBe(
      "2 Soldiers enter attacking you, controlled by Mara.",
    );
    expect(now(token("s1", "jace"))).toBe(
      "Soldier enters attacking your Jace Beleren, controlled by Mara.",
    );
    expect(now(token("s1", "theo"))).toBe("");
    const siege = { ...card("siege", "Siege", "mara", "Battle — Siege"), protector_player: ME };
    expect(now(siege, token("s1", "siege"))).toBe(
      "Soldier enters attacking Siege, which you protect, controlled by Mara.",
    );
  });

  it("does not repeat a declared attacker as one that entered", () => {
    const late = { ...card("late", "Goblin Guide", "mara"), attacking_target: ME };
    expect(said(view([attack("late")], [...FIELD, late]))).toBe(
      "Mara attacks you with Goblin Guide.",
    );
    const there = FIELD.map((c) => (c.instance_id === "ogre" ? { ...c, attacking_target: ME } : c));
    expect(said(view([entry("token", { card_id: "x" })], there))).toBe("");
  });

  it("says what became of your permanents", () => {
    expect(said(view([leaves("bears")], without("bears")))).toBe("Your Grizzly Bears died.");
    expect(said(view([leaves("ring", "graveyard", { cause: "destroy" })], without("ring")))).toBe(
      "Your Sol Ring was destroyed.",
    );
    expect(said(view([leaves("giant", "exile")], without("giant")))).toBe(
      "Your Hill Giant was exiled.",
    );
    expect(said(view([leaves("giant", "hand")], without("giant")))).toBe(
      "Your Hill Giant returned to your hand.",
    );
    expect(said(view([entry("sacrifice", { card_id: "elf" })], without("elf")))).toBe(
      "Your Llanowar Elves was sacrificed.",
    );
  });

  it("counts a sweep, one sentence for each fate", () => {
    const gone = ["bears", "giant", "elf", "ring"];
    const log = gone.map((id) => leaves(id, "graveyard", { cause: "destroy" }));
    expect(said(view(log, without(...gone)))).toBe(
      "3 of your creatures died. Your Sol Ring was destroyed.",
    );
    expect(said(view([leaves("bears"), leaves("giant")], without("bears", "giant")))).toBe(
      "Your Grizzly Bears and Hill Giant died.",
    );
  });

  it("is quiet about other players' losses, what you paid, and what came back", () => {
    expect(said(view([leaves("g1")], without("g1")))).toBe("");
    const paid = [entry("sacrifice", { card_id: "ring", cause: "cost" }), leaves("ring", "exile")];
    expect(said(view(paid, without("ring")))).toBe("");
    expect(said(view([leaves("bears", "exile")]))).toBe("");
    expect(said(view([entry("token", { card_id: "g1" }), entry("draw")]))).toBe("");
  });

  it("says who is out and why", () => {
    const out = (cause: string, seat = 3) =>
      said(view([entry("eliminated", { seat, cause })], FIELD, [seat]));
    expect(out("concede")).toBe("Dev conceded and is out of the game.");
    expect(out("life")).toBe("Dev is out of the game: 0 or less life.");
    expect(out("poison", 0)).toBe("You are out of the game: 10 poison counters.");
  });

  it("#10220: a Two-Headed Giant team's poison loss says fifteen", () => {
    const at = (amount?: number) =>
      said(view([entry("eliminated", { seat: 3, cause: "poison", amount })], FIELD, [3]));
    expect(at(15)).toBe("Dev is out of the game: 15 poison counters.");
    expect(at(undefined)).toBe("Dev is out of the game: 10 poison counters.");
  });

  it("#10220: a player out with their team says so", () => {
    const at = (seat: number) =>
      said(
        view([entry("eliminated", { seat, cause: "team", target_seat: seat ^ 1 })], FIELD, [seat]),
      );
    expect(at(3)).toBe(`${L.newsOutWithTeam("Dev", false)}.`);
    expect(at(3)).toBe("Dev is out of the game with their team.");
    expect(at(0)).toBe("You are out of the game with your team.");
  });

  it("#10167: says the life they ended on, negative included", () => {
    const out = (final_life: number) =>
      said(view([entry("eliminated", { seat: 3, cause: "life", final_life })], FIELD, [3]));
    expect(out(-7)).toBe("Dev is out of the game: ended at \u22127 life.");
    expect(out(0)).toBe("Dev is out of the game: ended at 0 life.");
  });

  it("says who is the monarch, the last of a frame", () => {
    expect(said(view([entry("monarch", { seat: 2 }), entry("monarch")]))).toBe(
      "Mara is the monarch.",
    );
    expect(said(view([entry("monarch", { seat: 0 })]))).toBe("You are the monarch.");
  });

  it("has no you for a spectator", () => {
    const log = [attack("g1"), leaves("bears"), entry("monarch", { seat: 0 })];
    expect(said(view(log, without("bears")), null)).toBe("Me is the monarch.");
  });
});

describe("when it is said", () => {
  it("says nothing on the first frame, and each entry once", () => {
    const old = view([attack("g1")]);
    const first = trackNews(emptyNewsTracker(), old, ME);
    expect(first.text).toBe("");
    const next = view([...old.log!, attack("g2")]);
    const second = trackNews(first.tracker, next, ME);
    expect(second.text).toBe("Mara attacks you with Raging Goblin.");
    expect(trackNews(second.tracker, next, ME).text).toBe("");
  });

  it("says nothing on a re-prime or an undo, and the replayed entry when it returns", () => {
    const one = entry("monarch");
    const dies = leaves("bears");
    const { tracker } = trackNews(emptyNewsTracker(), view([one]), ME);
    const after = view([one, dies], without("bears"));
    expect(trackNews(tracker, after, ME, true).text).toBe("");
    const told = trackNews(tracker, after, ME);
    expect(told.text).toBe("Your Grizzly Bears died.");
    const undone = trackNews(told.tracker, view([one]), ME);
    expect(undone.text).toBe("");
    expect(trackNews(undone.tracker, after, ME).text).toBe("Your Grizzly Bears died.");
  });
});
