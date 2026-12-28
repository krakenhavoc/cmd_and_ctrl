// @vitest-environment jsdom
//
// #9355: an invite to a team table says what the table plays and whose
// team the visitor would join.

import { afterEach, describe, expect, it, vi } from "vitest";
import { tick } from "svelte";

import Join from "../routes/Join.svelte";
import { L } from "./labels";
import { cleanup, render } from "./test/render.svelte";

const GAME = "11111111-2222-4333-8444-555555555555";
const seats = (n: number) =>
  ["Alice", "Bob", "Carol", "Dave"].slice(0, n).map((name, seat) => ({
    player_id: "00000000-0000-0000-0000-000000000000",
    name,
    seat,
    deck_uploaded: true,
  }));

async function open(
  game: Record<string, unknown>,
  { spectator = false, max = 4 } = {},
): Promise<string> {
  vi.stubGlobal(
    "fetch",
    vi.fn(async (url: string) =>
      String(url).includes("/preview")
        ? new Response(
            JSON.stringify({
              game: { id: GAME, name: "FNM", state: "lobby", ...game },
              invite: spectator ? "spectator" : "player",
              max_seats: max,
            }),
            { status: 200 },
          )
        : new Response("{}", { status: 200 }),
    ),
  );
  const { container } = render(Join as never, { gameID: GAME, inviteToken: "abc", spectator });
  for (let i = 0; i < 10; i++) {
    await new Promise((r) => setTimeout(r, 0));
    await tick();
  }
  return (container.textContent ?? "").replace(/\s+/g, " ");
}

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("the join page of a team table", () => {
  it.each([
    [1, "Team 1 with Alice"],
    [2, "Team 2"],
    [3, "Team 2 with Carol"],
  ])("with %i seated, joining puts you on %s", async (n, where) => {
    const text = await open({ two_headed_giant: true, players: seats(n) });
    expect(text).toContain(L.twoHeadedGiantSetting);
    expect(text).toContain("starts with 4 players");
    expect(text).toContain(`Joining now puts you on ${where}.`);
    expect(text).toContain("The host can swap seats until the game starts.");
  });

  it("fills the place a removed player left, on their team", async () => {
    const players = seats(4).filter((p) => p.seat !== 1 && p.seat !== 3);
    const text = await open({ two_headed_giant: true, players });
    expect(text).toContain("Joining now puts you on Team 1 with Alice.");
    // In seat order, and only the first open one is theirs.
    expect(text).toMatch(
      /Alice Team 1 .*Open seat Team 1 This one's yours.*Carol Team 2 .*Open seat Team 2 —/,
    );
  });

  it("names the role at an Emperor table", async () => {
    const text = await open({ emperor: true, players: seats(1) }, { max: 6 });
    expect(text).toContain(L.emperorSetting);
    expect(text).toContain(`${L.teamName(1)} · ${L.emperorRole}`);
  });

  it("offers no team where no seat is offered", async () => {
    for (const text of [
      await open({ two_headed_giant: true, players: seats(4) }),
      await open({ two_headed_giant: true, players: seats(3), state: "active" }),
      await open({ two_headed_giant: true, players: seats(3) }, { spectator: true }),
    ]) {
      expect(text).toContain(L.twoHeadedGiantSetting);
      expect(text).not.toContain("Joining now");
      cleanup();
    }
  });

  it("a free-for-all table says nothing about teams", async () => {
    const text = await open({ players: seats(2) });
    expect(text).toContain("starts when everyone's deck is in");
    expect(text).not.toContain("Team");
    expect(text).not.toContain("Joining now");
  });
});
