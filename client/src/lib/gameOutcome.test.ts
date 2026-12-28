import { describe, it, expect } from "vitest";

import { endCueFor, gameOverText, winnerOf, winnersOf } from "./gameOutcome";
import { endGateBadges, playerKeywordBadges } from "./playerKeywordBadges";
import type { GameView, OutcomeView, PlayerView } from "./protocol";

// gameOutcome.test.ts — ADR 0057 (#749), test plan item 20: the winner
// and the sounds come from GameView.outcome, an ended view with no
// outcome falls back to the survivors, and the banner's cause text and
// the seat badge's labels are pure helpers.

function seat(i: number, name: string, extra: Partial<PlayerView> = {}): PlayerView {
  return {
    id: `p${i}`,
    name,
    seat: i,
    life: 40,
    library: { kind: "library", count: 60, cards: [] },
    hand: { kind: "hand", count: 7, cards: [] },
    graveyard: { kind: "graveyard", count: 0, cards: [] },
    command: { kind: "command", count: 0, cards: [] },
    commander_damage: {},
    life_history: [],
    ...extra,
  } as PlayerView;
}

function view(state: string, seats: PlayerView[], outcome?: OutcomeView): GameView {
  return { state, seats, outcome } as unknown as GameView;
}

const alice = seat(0, "Alice");
const bob = seat(1, "Bob");
const carol = seat(2, "Carol");

describe("winnerOf", () => {
  it("reads an effect win from the outcome while every seat is still standing", () => {
    const v = view("ended", [alice, bob, carol], {
      kind: "win",
      winner: "p1",
      winner_seat: 1,
      cause: "effect",
      source_name: "Felidar Sovereign",
    });
    expect(winnerOf(v)?.name).toBe("Bob");
  });

  it("has no winner for a draw, even with nobody standing", () => {
    const v = view(
      "ended",
      [seat(0, "A", { eliminated: true }), seat(1, "B", { eliminated: true })],
      {
        kind: "draw",
        cause: "all_lost",
      },
    );
    expect(winnerOf(v)).toBeNull();
  });

  it("falls back to the one seat left standing when an ended view has no outcome", () => {
    const v = view("ended", [seat(0, "A", { eliminated: true }), bob]);
    expect(winnerOf(v)?.name).toBe("Bob");
  });

  it("names nobody while the game is active", () => {
    expect(winnerOf(view("active", [alice]))).toBeNull();
  });
});

describe("gameOverText", () => {
  it("names the source of an effect win", () => {
    const v = view("ended", [alice, bob], {
      kind: "win",
      winner: "p0",
      cause: "effect",
      source_name: "Felidar Sovereign",
    });
    expect(gameOverText(v)).toEqual({ winner: alice, text: "wins the game — Felidar Sovereign" });
  });

  it("is plain for the last player standing", () => {
    const v = view("ended", [alice, seat(1, "Bob", { eliminated: true })], {
      kind: "win",
      winner: "p0",
      cause: "last_standing",
    });
    expect(gameOverText(v).text).toBe("wins the game.");
  });

  it("says a draw is a draw", () => {
    const v = view("ended", [alice, bob], { kind: "draw", cause: "all_lost" });
    expect(gameOverText(v)).toEqual({ winner: null, text: "The game is a draw." });
  });

  it("names the loop in a mandatory loop's draw (CR 732.4)", () => {
    const v = view("ended", [alice, bob], {
      kind: "draw",
      cause: "mandatory_loop",
      source_name: "Flow Engine",
    });
    expect(gameOverText(v)).toEqual({
      winner: null,
      text: "The game is a draw — Flow Engine's loop can't be stopped.",
    });
    const unnamed = view("ended", [alice, bob], { kind: "draw", cause: "mandatory_loop" });
    expect(gameOverText(unnamed).text).toBe("The game is a draw — a loop can't be stopped.");
  });

  it("names the card in an effect's draw (CR 104.4c)", () => {
    const v = view("ended", [alice, bob], {
      kind: "draw",
      cause: "draw_effect",
      source_name: "Divine Intervention",
    });
    expect(gameOverText(v)).toEqual({
      winner: null,
      text: "The game is a draw — Divine Intervention.",
    });
    const unnamed = view("ended", [alice, bob], { kind: "draw", cause: "draw_effect" });
    expect(gameOverText(unnamed).text).toBe("The game is a draw.");
  });

  it("keeps the old sentence for an ended view with nobody to name", () => {
    const v = view("ended", [alice, bob]);
    expect(gameOverText(v)).toEqual({ winner: null, text: "Game ended — no survivors." });
  });
});

describe("endCueFor", () => {
  const won = view("ended", [alice, bob, carol], { kind: "win", winner: "p2", cause: "effect" });
  it("plays the win for the winner and the loss for everyone else", () => {
    expect(endCueFor(won, "p2")).toBe("win");
    expect(endCueFor(won, "p0")).toBe("loss");
  });
  it("is silent for a spectator", () => {
    expect(endCueFor(won, null)).toBeNull();
  });
  it("is a loss for everyone in a draw", () => {
    expect(endCueFor(view("ended", [alice, bob], { kind: "draw", cause: "all_lost" }), "p0")).toBe(
      "loss",
    );
  });
});

describe("endGateBadges", () => {
  it("labels a fully gated seat and names the source", () => {
    const badges = endGateBadges({
      cant_lose: ["life", "empty_draw", "poison", "commander_damage", "effect"],
      end_gates: [
        {
          source_name: "Platinum Angel",
          cant_lose: ["life", "empty_draw", "poison", "commander_damage", "effect"],
        },
      ],
    });
    expect(badges.map((b) => b.short)).toEqual(["CAN'T LOSE"]);
    expect(badges[0].title).toBe("Can't lose the game — Platinum Angel. Conceding still loses.");
  });

  it("says which causes a partial gate stops", () => {
    const [b] = endGateBadges({
      cant_lose: ["life"],
      end_gates: [{ source_name: "Phyrexian Unlife", cant_lose: ["life"] }],
    });
    expect(b.title).toBe(
      "Can't lose the game to 0 or less life — Phyrexian Unlife. Conceding still loses.",
    );
  });

  it("labels a seat that can't win, marking a this-turn grant", () => {
    const badges = endGateBadges({
      cant_win: true,
      end_gates: [{ source_name: "Angel's Grace", cant_win: true, this_turn: true }],
    });
    expect(badges.map((b) => b.short)).toEqual(["CAN'T WIN"]);
    expect(badges[0].title).toBe("Can't win the game — Angel's Grace (this turn)");
  });

  it("is empty for an ungated seat, and rides after the keyword badges", () => {
    expect(endGateBadges({})).toEqual([]);
    const all = playerKeywordBadges(["hexproof"], true, { cant_win: true });
    expect(all.map((b) => b.key)).toEqual(["hexproof", "life-total-locked", "cant-win"]);
  });

  // ADR 0107 §5 (CR 119.7): "can't gain life" is a badge of its own,
  // and a locked life total, which already forbids a gain, swallows it.
  it("shows can't-gain-life, unless the total is locked", () => {
    expect(playerKeywordBadges([], false, { cant_gain_life: true }).map((b) => b.key)).toEqual([
      "cant-gain-life",
    ]);
    expect(playerKeywordBadges([], true, { cant_gain_life: true }).map((b) => b.key)).toEqual([
      "life-total-locked",
    ]);
    expect(playerKeywordBadges([], false, {}).map((b) => b.key)).toEqual([]);
  });

  // ADR 0109 §4 (CR 101.2): "can't play lands" is a badge whose tooltip
  // is the refusing clause.
  it("shows can't-play-lands with the clause as its tooltip", () => {
    const badges = playerKeywordBadges([], false, {
      cant_play_lands: "Players can't play lands. — Territorial Dispute",
    });
    expect(badges.map((b) => b.key)).toEqual(["cant-play-lands"]);
    expect(badges[0].title).toBe("Players can't play lands. — Territorial Dispute");
    expect(playerKeywordBadges([], false, { cant_play_lands: "" })).toEqual([]);
  });

  // #2559: a hand ban is one NO HAND badge, standing in for the NO LANDS
  // badge that carries the same clause; a different land ban still shows.
  it("shows can't-play-from-hand once, in place of the same land ban", () => {
    const clause = "You can't play cards from your hand — Memory Vessel";
    const badges = playerKeywordBadges([], false, {
      cant_play_from_hand: clause,
      cant_play_lands: clause,
    });
    expect(badges.map((b) => b.key)).toEqual(["cant-play-from-hand"]);
    expect(badges[0].short).toBe("NO HAND");
    expect(badges[0].title).toBe(clause);
    const both = playerKeywordBadges([], false, {
      cant_play_from_hand: clause,
      cant_play_lands: "Players can't play lands. — Territorial Dispute",
    });
    expect(both.map((b) => b.key)).toEqual(["cant-play-from-hand", "cant-play-lands"]);
  });
});

// ADR 0222 §3: a finished best-of-three is a match won, and its winner
// need not have won its last game.
describe("a finished match", () => {
  const match = { best_of: 3, game: 3, wins: [2, 1], over: true, winner_seat: 0 };

  it("names the match's winner and its score", () => {
    const v = {
      ...view("ended", [alice, { ...bob, eliminated: true }], {
        kind: "win",
        winner: alice.id,
        cause: "last_standing",
      } as OutcomeView),
      match,
    } as GameView;
    expect(winnerOf(v)?.name).toBe("Alice");
    expect(gameOverText(v)).toEqual({ winner: v.seats[0], text: "wins the match 2–1." });
  });

  it("reads the winner from the match when the last game was a draw", () => {
    const v = {
      ...view("ended", [alice, bob], { kind: "draw", cause: "all_lost" } as OutcomeView),
      match: { ...match, wins: [1, 0] },
    } as GameView;
    expect(winnerOf(v)?.name).toBe("Alice");
    expect(gameOverText(v).text).toBe("wins the match 1–0.");
    expect(endCueFor(v, alice.id)).toBe("win");
    expect(endCueFor(v, bob.id)).toBe("loss");
  });

  it("says a drawn match is a draw", () => {
    const v = {
      ...view("ended", [alice, bob], { kind: "draw", cause: "all_lost" } as OutcomeView),
      match: { best_of: 3, game: 3, wins: [1, 1], over: true },
    } as GameView;
    expect(winnerOf(v)).toBeNull();
    expect(gameOverText(v)).toEqual({ winner: null, text: "The match is a draw, 1–1." });
  });

  it("leaves a best-of-one and a Commander table as they were", () => {
    const outcome = { kind: "win", winner: alice.id, cause: "last_standing" } as OutcomeView;
    const plain = view("ended", [alice, { ...bob, eliminated: true }], outcome);
    const one = {
      ...plain,
      match: { best_of: 1, game: 1, wins: [1, 0], over: true, winner_seat: 0 },
    } as GameView;
    expect(gameOverText(plain).text).toBe("wins the game.");
    expect(gameOverText(one).text).toBe("wins the game.");
  });
});

describe("several winners (S8-16)", () => {
  const v = view("ended", [alice, bob, carol], {
    kind: "win",
    winners: ["p0", "p2"],
    winner_seats: [0, 2],
    cause: "effect",
    source: "c1",
    source_name: "Team-Up!",
  });

  it("names every winner and no single winner", () => {
    expect(winnersOf(v).map((s) => s.name)).toEqual(["Alice", "Carol"]);
    expect(winnerOf(v)).toBeNull();
    expect(gameOverText(v)).toEqual({
      winner: null,
      text: "Alice and Carol win the game — Team-Up!",
    });
  });

  it("plays the win cue for each winner and the loss cue for the others", () => {
    expect(endCueFor(v, "p0")).toBe("win");
    expect(endCueFor(v, "p2")).toBe("win");
    expect(endCueFor(v, "p1")).toBe("loss");
  });
});

// ADR 0252 §3: a Star win names its cause, alone or shared.
describe("a Star win (#8524)", () => {
  it("says both enemies are out", () => {
    const v = view("ended", [alice, bob], { kind: "win", winner: "p0", cause: "star_enemies_out" });
    expect(gameOverText(v)).toEqual({
      winner: alice,
      text: "wins the game — both of their enemies are out.",
    });
  });

  it("names both winners of a shared Star win", () => {
    const v = view("ended", [alice, bob, carol], {
      kind: "win",
      winners: ["p0", "p1"],
      winner_seats: [0, 1],
      cause: "star_enemies_out",
    });
    expect(gameOverText(v)).toEqual({
      winner: null,
      text: "Alice and Bob win the game — both of their enemies are out.",
    });
  });
});
