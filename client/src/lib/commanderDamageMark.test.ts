// @vitest-environment jsdom
//
// #8947: a seat says when one commander is halfway to killing its player.
import { afterEach, describe, expect, it } from "vitest";

import { commanderDamageBadges } from "./commanderDamageMark";
import PlayerIdentity from "./components/board/PlayerIdentity.svelte";
import type { GameView, PlayerView } from "./protocol";
import { cleanup, render } from "./test/render.svelte";

afterEach(cleanup);

const zone = (cards: unknown[] = []) => ({ cards, count: cards.length });
const view = (limit = 21) =>
  ({
    battlefield: zone([{ instance_id: "isa", name: "Isamaru, Hound of Konda" }]),
    stack: zone(),
    exile: zone(),
    seats: [{ command: zone([{ instance_id: "ken", name: "Kenrith, the Returned King" }]) }],
    settings: { commander_damage: limit },
  }) as unknown as GameView;
const seat = (commander_damage: Record<string, number>, eliminated = false) =>
  ({ commander_damage, eliminated }) as unknown as PlayerView;

describe("commanderDamageBadges", () => {
  it("starts at half the limit, rounded up", () => {
    expect(commanderDamageBadges(seat({ isa: 10 }), view())).toEqual([]);
    expect(commanderDamageBadges(seat({ isa: 11 }), view())[0]).toMatchObject({
      short: "CMD 11/21",
      title:
        "Commander damage: 11 from Isamaru, Hound of Konda. 21 from one commander loses the game.",
    });
  });

  it("follows the table's own limit", () => {
    expect(commanderDamageBadges(seat({ isa: 7 }), view(15))).toEqual([]);
    expect(commanderDamageBadges(seat({ isa: 8 }), view(15))[0].short).toBe("CMD 8/15");
  });

  it("never adds two commanders together, and shows the worst one", () => {
    expect(commanderDamageBadges(seat({ isa: 9, ken: 9 }), view())).toEqual([]);
    const [badge] = commanderDamageBadges(seat({ isa: 12, ken: 17 }), view());
    expect(badge.short).toBe("CMD 17/21");
    expect(badge.title).toContain(
      "17 from Kenrith, the Returned King, 12 from Isamaru, Hound of Konda",
    );
  });

  it("doesn't name a commander the viewer can't see", () => {
    expect(commanderDamageBadges(seat({ gone: 15 }), view())[0].title).toContain(
      "15 from a commander",
    );
  });

  it("says nothing about a player who is out", () => {
    expect(commanderDamageBadges(seat({ isa: 21 }, true), view())).toEqual([]);
  });
});

it("draws the mark on the seat, in words", () => {
  const { container } = render(
    PlayerIdentity as never,
    {
      seat: {
        id: "me",
        name: "Me",
        seat: 0,
        life: 30,
        library: zone(),
        hand: zone(),
        graveyard: zone(),
        command: zone(),
        commander_damage: { isa: 13 },
        life_history: [],
      },
      isSelf: true,
      isActive: false,
      hasPriority: false,
      attackTargetable: false,
      isMonarch: false,
      isInitiative: false,
      sendAction: () => {},
      damageMark: commanderDamageBadges(seat({ isa: 13 }), view()),
    } as never,
  );
  const badge = container.querySelector(".kw-warning");
  expect(badge?.textContent?.trim()).toBe("CMD 13/21");
  expect(badge?.getAttribute("aria-label")).toContain("Isamaru");
});
