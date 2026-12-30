// @vitest-environment jsdom
//
// #10244: an Emperor seat's line carried its team and its role ("Team 2 ·
// General") and the range tag beside the name, and on the board that ran
// over the seat's command card. Seated on the board the tag is the role
// alone; the team is its colour, the seat's band and the team's plate, and
// the tag's hover still names it. In the expanded board's header and the
// seat summary, which have the room, it is unchanged.

import { afterEach, describe, expect, it } from "vitest";

import PlayerIdentity from "./components/board/PlayerIdentity.svelte";
import { L } from "./labels";
import type { PlayerView } from "./protocol";
import { cleanup, render } from "./test/render.svelte";

afterEach(() => cleanup());

const seat = (over: Partial<PlayerView>): PlayerView =>
  ({
    id: "dee",
    name: "Dee",
    seat: 3,
    life: 40,
    library: { kind: "library", count: 0, cards: [] },
    hand: { kind: "hand", count: 0, cards: [] },
    graveyard: { kind: "graveyard", count: 0, cards: [] },
    command: { kind: "command", count: 0, cards: [] },
    commander_damage: {},
    life_history: [],
    team: 2,
    range_of_influence: 1,
    ...over,
  }) as unknown as PlayerView;

function teamTag(s: PlayerView, over: Record<string, unknown> = {}): HTMLElement {
  const { container } = render(
    PlayerIdentity as never,
    {
      seat: s,
      isSelf: false,
      isActive: false,
      hasPriority: false,
      attackTargetable: false,
      isMonarch: false,
      isInitiative: false,
      sendAction: () => {},
      ...over,
    } as never,
  );
  const tag = container.querySelector<HTMLElement>(".tag.team");
  if (!tag) throw new Error("no team tag");
  return tag;
}

describe("an Emperor seat's team tag (#10244)", () => {
  it("is the role alone when seated, and its hover names the team", () => {
    const general = teamTag(seat({}), { seated: true });
    expect(general.textContent?.trim()).toBe(L.generalRole);
    expect(general.title.startsWith(`${L.teamName(2)}: `)).toBe(true);
    cleanup();
    const emperor = teamTag(seat({ emperor: true, range_of_influence: 2 }), {
      seated: true,
      myTeam: true,
    });
    expect(emperor.textContent?.trim()).toBe(L.emperorRole);
    expect(emperor.title.startsWith(`${L.yourTeam}: `)).toBe(true);
  });

  it("still says the team and the role off the board", () => {
    const tag = teamTag(seat({}));
    expect(tag.textContent?.replace(/\s+/g, " ").trim()).toBe(
      `${L.teamName(2)} · ${L.generalRole}`,
    );
  });

  it("marks the identity as ranged, which the board narrows on a top-row seat", () => {
    const { container } = render(
      PlayerIdentity as never,
      {
        seat: seat({}),
        isSelf: false,
        isActive: false,
        hasPriority: false,
        attackTargetable: false,
        isMonarch: false,
        isInitiative: false,
        sendAction: () => {},
        seated: true,
      } as never,
    );
    expect(container.querySelector(".identity.ranged")).not.toBeNull();
    cleanup();
    const plain = render(
      PlayerIdentity as never,
      {
        seat: seat({ range_of_influence: undefined, team: 1 }),
        isSelf: false,
        isActive: false,
        hasPriority: false,
        attackTargetable: false,
        isMonarch: false,
        isInitiative: false,
        sendAction: () => {},
        seated: true,
      } as never,
    );
    expect(plain.container.querySelector(".identity.ranged")).toBeNull();
  });
});
