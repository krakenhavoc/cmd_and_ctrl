// @vitest-environment jsdom
//
// #9269: a life change read out says whose life it is. Every seat has its own
// announcer, and lifelink sets two of them off at once.

import { afterEach, describe, expect, it, vi } from "vitest";

vi.mock("./sounds", () => ({ play: () => {} }));

import PlayerIdentity from "./components/board/PlayerIdentity.svelte";
import type { PlayerView } from "./protocol";
import { cleanup, render } from "./test/render.svelte";

afterEach(cleanup);

const zone = (kind: string) => ({ kind, count: 0, cards: [] });
const seat = (over: Partial<PlayerView> = {}): PlayerView =>
  ({
    id: "mara",
    name: "Mara",
    seat: 1,
    life: 40,
    library: zone("library"),
    hand: zone("hand"),
    graveyard: zone("graveyard"),
    command: zone("command"),
    commander_damage: {},
    life_history: [],
    ...over,
  }) as unknown as PlayerView;

/** What is read out when the seat loses 3 life after the panel is up. */
function said(isSelf: boolean): string | null | undefined {
  const r = render(
    PlayerIdentity as never,
    {
      seat: seat(),
      isSelf,
      isActive: false,
      hasPriority: false,
      attackTargetable: false,
      isMonarch: false,
      isInitiative: false,
      sendAction: () => {},
    } as never,
  );
  const life_history = [{ seq: 1, delta: -3, new_total: 37 }];
  r.setProps({ seat: seat({ life: 37, life_history } as never) } as never);
  return r.container.querySelector("[role=status]")?.textContent;
}

describe("a life change, read out", () => {
  it("names another player", () => {
    expect(said(false)).toBe("Mara lost 3 life, now 37");
  });

  it("says You for your own", () => {
    expect(said(true)).toBe("You lost 3 life, now 37");
  });
});
