// @vitest-environment jsdom
//
// #9340, CR 805.10d: the block declaration as a list offers an attacker
// aimed at the viewer's teammate where teams share turns, and only there.

import { afterEach, expect, it, vi } from "vitest";

import BlockListSheet from "./components/board/BlockListSheet.svelte";
import { NO_BLOCK_PICK } from "./blockPick";
import { legalActionsOf } from "./legalActions";
import type { CardView, GameView } from "./protocol";
import { cleanup, click, render } from "./test/render.svelte";
import { teamView } from "./test/teamView";

afterEach(cleanup);

function sheet(kind: "2hg" | "emperor") {
  const card = (over: Partial<CardView>) =>
    ({ type_line: "Creature — Giant", ...over }) as CardView;
  const view = teamView(kind, { step: "declare_blockers", priority_holder: -1 }, {
    legal_actions: { sources: { giant: { kinds: ["block"], moves: 1, blocks: ["bear"] } } },
  } as unknown as Partial<GameView>);
  view.battlefield.cards = [
    card({ instance_id: "giant", name: "Hill Giant", owner: "dee", controller: "dee" }),
    card({
      instance_id: "bear",
      name: "Grizzly Bears",
      owner: "ann",
      controller: "ann",
      attacking_target: "cy",
      defending_player: "cy",
    }),
  ];
  const onPair = vi.fn();
  render(
    BlockListSheet as never,
    {
      ctx: { view, viewerID: "dee", legal: legalActionsOf(view) },
      pick: NO_BLOCK_PICK,
      staged: 0,
      onPair,
      onClear: () => {},
      onFinish: () => {},
      onClose: () => {},
    } as never,
  );
  return { onPair, choice: document.querySelector<HTMLButtonElement>("button.choice") };
}

it("offers the attacker aimed at a teammate", () => {
  const { onPair, choice } = sheet("2hg");
  expect(choice?.textContent).toContain("Grizzly Bears");
  click(choice!);
  expect(onPair).toHaveBeenCalledWith("giant", "bear");
});

it("says when a press took another creature's block out (#9652)", () => {
  const view = teamView("2hg", { step: "declare_blockers", priority_holder: -1 });
  view.battlefield.cards = [];
  render(
    BlockListSheet as never,
    {
      ctx: { view, viewerID: "dee", legal: legalActionsOf(view) },
      pick: NO_BLOCK_PICK,
      staged: 1,
      releasedNote: "Wolf no longer blocks Boggart Brute, which needs 2 blockers",
      onPair: () => {},
      onClear: () => {},
      onFinish: () => {},
      onClose: () => {},
    } as never,
  );
  expect(document.querySelector('[role="alert"]')?.textContent).toBe(
    "Wolf no longer blocks Boggart Brute, which needs 2 blockers.",
  );
});

it("does not at an Emperor table", () => {
  expect(sheet("emperor").choice).toBeNull();
});
