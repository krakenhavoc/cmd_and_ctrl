// @vitest-environment jsdom
//
// #2947 (CR 707.12, CR 608.2g): casting a copy of a card while the
// effect that made it is still resolving. The chooser is shown the
// copies and the server's ways of casting them (the legal moves naming
// the prompt), each sent exactly as the server wrote it, and "Don't
// cast" is always there.

import { describe, it, expect, afterEach } from "vitest";

import ChoiceDockHarness from "./test/ChoiceDockHarness.svelte";
import type { ActionType, CardView, GameView, LegalMoveView } from "./protocol";
import { barPrimary, nameOf } from "./test/dockView";
import { render, click, cleanup } from "./test/render.svelte";

afterEach(cleanup);

const ritualCopy = {
  instance_id: "copy-1",
  name: "Dark Ritual",
  owner: "me",
  controller: "me",
  type_line: "Instant",
  known_by_you: true,
} as CardView;

const castMove = (label: string): LegalMoveView =>
  ({
    type: "cast_spell",
    player: "me",
    kind: "cast",
    label: `Kaervek, the Punisher: ${label}`,
    source: "copy-1",
    params: { instance_id: "copy-1", from_zone: "exile", resolution_cast: "rc-1" },
    resolution_cast: "rc-1",
  }) as LegalMoveView;

const declineMove = {
  type: "resolve_choice",
  player: "me",
  kind: "choice",
  label: "Kaervek, the Punisher: don't cast",
  params: { choice_id: "rc-1", card_ids: [] },
  always_legal: true,
  resolution_cast: "rc-1",
} as LegalMoveView;

interface CascadeOffer {
  keyword: string;
  reason: string;
  decline: string;
}

const snapWith = (moves: LegalMoveView[], chooser = "me", offer?: CascadeOffer): GameView =>
  ({
    id: "g",
    state: "active",
    seats: [
      { id: "me", name: "Me" },
      { id: "them", name: "Bob" },
    ],
    battlefield: { kind: "battlefield", count: 0, cards: [] },
    stack: { kind: "stack", count: 0, cards: [] },
    exile: { kind: "exile", count: 1, cards: [ritualCopy] },
    turn: { number: 3, active_seat: 0, priority_holder: -1, phase: "main1", step: "main" },
    mulligans_open: false,
    pending_choices: [
      {
        id: "rc-1",
        kind: "resolution_cast",
        chooser,
        count: 1,
        reason: offer?.reason ?? "Kaervek, the Punisher",
        options: [ritualCopy],
        eligible: ["copy-1"],
        ...(offer
          ? {
              may_cast_keyword: offer.keyword,
              accept_label: "Cast it free",
              decline_label: offer.decline,
            }
          : {}),
      },
    ],
    legal_moves: moves,
  }) as unknown as GameView;

interface Sent {
  type: ActionType;
  params?: unknown;
  player?: string;
}

function mount(moves: LegalMoveView[], chooser = "me", offer?: CascadeOffer): { sent: Sent[] } {
  const sent: Sent[] = [];
  render(
    ChoiceDockHarness as never,
    {
      snap: snapWith(moves, chooser, offer),
      viewerID: "me",
      sendAction: (type: ActionType, params?: unknown, player?: string) =>
        sent.push({ type, params, player }),
      lastError: null,
    } as never,
  );
  return { sent };
}

const dialog = (): Element | null =>
  document.querySelector('[role="dialog"][aria-label^="Kaervek, the Punisher"]');

describe("ResolutionCastSheet — cast a copy during the resolution (#2947)", () => {
  it("names the source and the copy", () => {
    mount([castMove("Cast Dark Ritual"), declineMove]);
    expect(dialog()).not.toBeNull();
    expect(nameOf(dialog()!)).toBe("Kaervek, the Punisher: you may cast the copy of Dark Ritual");
  });

  it("makes a lone cast the primary, sent exactly as the server wrote it", () => {
    const { sent } = mount([castMove("Cast Dark Ritual"), declineMove]);
    const primary = barPrimary();
    expect(primary && nameOf(primary)).toBe("Cast Dark Ritual");
    click(primary!);
    expect(sent).toEqual([
      {
        type: "cast_spell",
        player: "me",
        params: { instance_id: "copy-1", from_zone: "exile", resolution_cast: "rc-1" },
      },
    ]);
  });

  it('offers "Don\'t cast" beside the casts, and alone when none is possible', () => {
    const { sent } = mount([declineMove]);
    const primary = barPrimary();
    expect(primary && nameOf(primary)).toBe("Don't cast");
    click(primary!);
    expect(sent).toEqual([
      { type: "resolve_choice", player: "me", params: { choice_id: "rc-1", card_ids: [] } },
    ]);
  });

  it("lists several ways to cast, and sends the one clicked", () => {
    const { sent } = mount([
      castMove("Cast Dark Ritual"),
      castMove("Cast Dark Ritual (again)"),
      declineMove,
    ]);
    const rows = [...document.querySelectorAll<HTMLButtonElement>("ul.casts button")];
    expect(rows.map((b) => nameOf(b))).toEqual(["Cast Dark Ritual", "Cast Dark Ritual (again)"]);
    click(rows[1]);
    expect(sent).toHaveLength(1);
    expect(sent[0].type).toBe("cast_spell");
  });

  it("is not shown to another seat", () => {
    mount([], "them");
    expect(dialog()).toBeNull();
  });
});

describe("ResolutionCastSheet — cascade and discover (#4243)", () => {
  const cascadeOffer = { keyword: "cascade", reason: "Cascade", decline: "Put it on the bottom" };
  const discoverOffer = {
    keyword: "discover",
    reason: "Discover 4",
    decline: "Put it into your hand",
  };
  const hitDialog = (reason: string): Element | null =>
    document.querySelector(`[role="dialog"][aria-label^="${reason}"]`);

  it("names the exiled card and what the decline does", () => {
    mount([castMove("Cast Dark Ritual"), declineMove], "me", cascadeOffer);
    expect(nameOf(hitDialog("Cascade")!)).toBe(
      "Cascade: you may cast Dark Ritual without paying its mana cost",
    );
    expect(document.body.textContent).toContain("it goes to the bottom of your library");
    const buttons = [...document.querySelectorAll("button")].map((b) => nameOf(b));
    expect(buttons).toContain("Put it on the bottom");
    expect(buttons).not.toContain("Don't cast");
  });

  it("words discover's decline as the hand, and sends the decline as written", () => {
    const { sent } = mount([declineMove], "me", discoverOffer);
    expect(nameOf(hitDialog("Discover 4")!)).toBe(
      "Discover 4: you may cast Dark Ritual without paying its mana cost",
    );
    expect(document.body.textContent).toContain("it goes into your hand");
    const primary = barPrimary();
    expect(primary && nameOf(primary)).toBe("Put it into your hand");
    click(primary!);
    expect(sent).toEqual([
      { type: "resolve_choice", player: "me", params: { choice_id: "rc-1", card_ids: [] } },
    ]);
  });
});

describe("ResolutionCastSheet — rebound, madness and the other keyword casts (#4250)", () => {
  const hitDialog = (reason: string): Element | null =>
    document.querySelector(`[role="dialog"][aria-label^="${reason}"]`);

  it("words madness's price and its graveyard decline", () => {
    mount([castMove("Cast Dark Ritual"), declineMove], "me", {
      keyword: "madness",
      reason: "Madness",
      decline: "Put it into your graveyard",
    });
    expect(nameOf(hitDialog("Madness")!)).toBe(
      "Madness: you may cast Dark Ritual for its madness cost",
    );
    expect(document.body.textContent).toContain("it goes into your graveyard");
    const buttons = [...document.querySelectorAll("button")].map((b) => nameOf(b));
    expect(buttons).toContain("Put it into your graveyard");
  });

  it("words rebound's decline as staying in exile", () => {
    mount([declineMove], "me", {
      keyword: "rebound",
      reason: "Rebound",
      decline: "Leave it in exile",
    });
    expect(nameOf(hitDialog("Rebound")!)).toBe(
      "Rebound: you may cast Dark Ritual without paying its mana cost",
    );
    expect(document.body.textContent).toContain("it stays in exile");
    const primary = barPrimary();
    expect(primary && nameOf(primary)).toBe("Leave it in exile");
  });

  it("words the paid cast of Chandra, Torch of Defiance as paying its cost", () => {
    mount([castMove("Cast Dark Ritual"), declineMove], "me", {
      keyword: "paid_or_else",
      reason: "Chandra, Torch of Defiance",
      decline: "Don't cast it (2 damage to each opponent)",
    });
    expect(nameOf(hitDialog("Chandra, Torch of Defiance")!)).toBe(
      "Chandra, Torch of Defiance: you may cast Dark Ritual paying its mana cost",
    );
  });
});

describe("ResolutionCastSheet — an effect's own cast (#4250, part 2)", () => {
  const hitDialog = (reason: string): Element | null =>
    document.querySelector(`[role="dialog"][aria-label^="${reason}"]`);

  it("words a free cast from the hand and its decline", () => {
    mount([castMove("Cast Dark Ritual"), declineMove], "me", {
      keyword: "hand_cast",
      reason: "Buster Sword",
      decline: "Keep it in your hand",
    });
    expect(nameOf(hitDialog("Buster Sword")!)).toBe(
      "Buster Sword: you may cast Dark Ritual without paying its mana cost",
    );
    expect(document.body.textContent).toContain("it stays in your hand");
    const buttons = [...document.querySelectorAll("button")].map((b) => nameOf(b));
    expect(buttons).toContain("Keep it in your hand");
  });

  it("names several cards on offer as a spell from among them", () => {
    const snap = snapWith([declineMove], "me", {
      keyword: "free_cast",
      reason: "Etali, Primal Conqueror",
      decline: "Leave it in exile",
    });
    const second = { ...ritualCopy, instance_id: "copy-2", name: "Opt" } as CardView;
    (snap.pending_choices![0] as { options: CardView[] }).options = [ritualCopy, second];
    render(
      ChoiceDockHarness as never,
      { snap, viewerID: "me", sendAction: () => {}, lastError: null } as never,
    );
    expect(nameOf(hitDialog("Etali, Primal Conqueror")!)).toBe(
      "Etali, Primal Conqueror: you may cast a spell from among them without paying its mana cost",
    );
  });

  it("words a paid cast from a graveyard", () => {
    mount([declineMove], "me", {
      keyword: "paid_cast",
      reason: "Conduit of Worlds",
      decline: "Leave it in the graveyard",
    });
    expect(nameOf(hitDialog("Conduit of Worlds")!)).toBe(
      "Conduit of Worlds: you may cast Dark Ritual paying its cost",
    );
    expect(document.body.textContent).toContain("it stays in the graveyard");
    const primary = barPrimary();
    expect(primary && nameOf(primary)).toBe("Leave it in the graveyard");
  });
});

describe("ResolutionCastSheet — same-named targets (#4709)", () => {
  const bears = (id: string, controller: string, token = false): CardView =>
    ({
      instance_id: id,
      name: "Grizzly Bears",
      owner: controller,
      controller,
      type_line: "Creature — Bear",
      ...(token ? { is_token: true } : {}),
    }) as CardView;
  const targeting = (id: string): LegalMoveView => {
    const m = castMove("Cast Dark Ritual targeting Grizzly Bears");
    return { ...m, params: { ...m.params, targets: [{ kind: "card", id }] } } as LegalMoveView;
  };

  it("says which line is the token and whose each Bears is", () => {
    const snap = snapWith([
      targeting("bears"),
      targeting("bears-copy"),
      targeting("bob-bears"),
      declineMove,
    ]);
    snap.battlefield = {
      kind: "battlefield",
      count: 3,
      cards: [bears("bears", "me"), bears("bears-copy", "me", true), bears("bob-bears", "them")],
    } as GameView["battlefield"];
    render(
      ChoiceDockHarness as never,
      { snap, viewerID: "me", sendAction: () => {}, lastError: null } as never,
    );
    const rows = [...document.querySelectorAll<HTMLButtonElement>("ul.casts button")].map((b) =>
      b.textContent!.trim(),
    );
    expect(rows).toEqual([
      "Cast Dark Ritual targeting Grizzly Bears",
      "Cast Dark Ritual targeting Grizzly Bears (token)",
      "Cast Dark Ritual targeting Grizzly Bears (Bob's)",
    ]);
  });
});

describe("ResolutionCastSheet — play a land or cast a spell from the top (#4697)", () => {
  // Ziatora's Envoy over a Town: a land play of the land face and the free
  // cast of the Adventure, each a move naming the prompt, and the decline.
  const town = {
    instance_id: "town-1",
    name: "Fixture Town",
    owner: "me",
    controller: "me",
    type_line: "Land — Town",
    known_by_you: true,
  } as CardView;
  const envoyMove = (kind: string, label: string, face: number): LegalMoveView =>
    ({
      type: "cast_spell",
      player: "me",
      kind,
      label: `Ziatora's Envoy: ${label}`,
      source: "town-1",
      params: { instance_id: "town-1", from_zone: "library", face, resolution_cast: "rc-1" },
      resolution_cast: "rc-1",
    }) as LegalMoveView;
  const envoyDecline = {
    ...declineMove,
    label: "Ziatora's Envoy: don't cast",
  } as LegalMoveView;

  function mountTown(
    moves: LegalMoveView[],
    offer: CascadeOffer = {
      keyword: "play_or_free_or_hand",
      reason: "Ziatora's Envoy",
      decline: "Put it into your hand",
    },
  ): { sent: Sent[] } {
    const sent: Sent[] = [];
    const snap = snapWith(moves, "me", offer);
    (snap.pending_choices![0] as { options: CardView[] }).options = [town];
    render(
      ChoiceDockHarness as never,
      {
        snap,
        viewerID: "me",
        sendAction: (type: ActionType, params?: unknown, player?: string) =>
          sent.push({ type, params, player }),
        lastError: null,
      } as never,
    );
    return { sent };
  }

  it("says play or cast, lists the land play beside the cast, and sends the one clicked", () => {
    const { sent } = mountTown([
      envoyMove("land", "Play Fixture Town", 0),
      envoyMove("cast", "Cast Fixture Overture", 1),
      envoyDecline,
    ]);
    const sheet = document.querySelector('[role="dialog"][aria-label^="Ziatora\'s Envoy"]');
    expect(nameOf(sheet!)).toBe(
      "Ziatora's Envoy: you may play or cast Fixture Town from the top of your library",
    );
    expect(document.body.textContent).toContain("Play or cast Fixture Town now, or don't.");
    expect(document.body.textContent).toContain("it goes into your hand");
    const rows = [...document.querySelectorAll<HTMLButtonElement>("ul.casts button")];
    expect(rows.map((b) => nameOf(b))).toEqual(["Play Fixture Town", "Cast Fixture Overture"]);
    const buttons = [...document.querySelectorAll("button")].map((b) => nameOf(b));
    expect(buttons).toContain("Put it into your hand");
    click(rows[0]);
    expect(sent).toEqual([
      {
        type: "cast_spell",
        player: "me",
        params: { instance_id: "town-1", from_zone: "library", face: 0, resolution_cast: "rc-1" },
      },
    ]);
  });

  it("makes a lone land play the primary", () => {
    mountTown([envoyMove("land", "Play Fixture Town", 0), envoyDecline]);
    const primary = barPrimary();
    expect(primary && nameOf(primary)).toBe("Play Fixture Town");
  });

  // #6091: Djinn of Wishes' "If you don't, exile it." is the same sheet
  // under play_or_free_or_exile, and says the card is exiled, not kept.
  it("says a declined card is exiled under play_or_free_or_exile", () => {
    mountTown(
      [
        envoyMove("land", "Play Fixture Town", 0),
        envoyMove("cast", "Cast Fixture Overture", 1),
        envoyDecline,
      ],
      { keyword: "play_or_free_or_exile", reason: "Djinn of Wishes", decline: "Exile it" },
    );
    const sheet = document.querySelector('[role="dialog"][aria-label^="Djinn of Wishes"]');
    expect(nameOf(sheet!)).toBe(
      "Djinn of Wishes: you may play or cast Fixture Town from the top of your library",
    );
    expect(document.body.textContent).toContain("If you don't, it is exiled.");
    expect(document.body.textContent).not.toContain("into your hand");
    const buttons = [...document.querySelectorAll("button")].map((b) => nameOf(b));
    expect(buttons).toContain("Exile it");
  });

  it("says a declined spell is exiled under free_or_exile", () => {
    mountTown([envoyMove("cast", "Cast Fixture Overture", 1), envoyDecline], {
      keyword: "free_or_exile",
      reason: "Djinn of Wishes",
      decline: "Exile it",
    });
    const sheet = document.querySelector('[role="dialog"][aria-label^="Djinn of Wishes"]');
    expect(nameOf(sheet!)).toBe(
      "Djinn of Wishes: you may cast Fixture Town without paying its mana cost",
    );
    expect(document.body.textContent).toContain("If you don't, it is exiled.");
  });
});

describe("ResolutionCastSheet — a cast it must make if able (S82 #5458)", () => {
  const omen = { keyword: "free_cast", reason: "Omen Machine", decline: "Leave it in exile" };
  const omenDialog = (): Element | null =>
    document.querySelector('[role="dialog"][aria-label^="Omen Machine"]');

  function mountMust(moves: LegalMoveView[]): { sent: Sent[] } {
    const sent: Sent[] = [];
    const snap = snapWith(moves, "me", omen) as unknown as {
      pending_choices: { must_cast?: boolean }[];
    };
    snap.pending_choices[0].must_cast = true;
    render(
      ChoiceDockHarness as never,
      {
        snap,
        viewerID: "me",
        sendAction: (type: ActionType, params?: unknown, player?: string) =>
          sent.push({ type, params, player }),
        lastError: null,
      } as never,
    );
    return { sent };
  }

  it("offers the cast and no decline while a cast exists", () => {
    mountMust([castMove("Cast Dark Ritual")]);
    expect(nameOf(omenDialog()!)).toBe(
      "Omen Machine: you cast Dark Ritual without paying its mana cost if able",
    );
    const primary = barPrimary();
    expect(primary && nameOf(primary)).toContain("Cast Dark Ritual");
    const buttons = [...document.querySelectorAll("button")].map((b) => nameOf(b));
    expect(buttons).not.toContain("Leave it in exile");
  });

  it("lets the card stay when there is no way to cast it", () => {
    const { sent } = mountMust([declineMove]);
    const primary = barPrimary();
    expect(primary && nameOf(primary)).toBe("Leave it in exile");
    click(primary!);
    expect(sent).toEqual([
      { type: "resolve_choice", player: "me", params: { choice_id: "rc-1", card_ids: [] } },
    ]);
  });
});
