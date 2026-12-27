// @vitest-environment jsdom
//
// #8844: a spectator reads an open vote and has no ballot to press.

import { mount, unmount } from "svelte";
import { expect, it } from "vitest";

import VotingPanel from "./components/board/VotingPanel.svelte";
import type { GameView } from "./protocol";

const view = {
  seats: [{ id: "a", name: "Ana" }],
  vote: { id: "v", topic: "Draw?", options: ["yes", "no"], initiator: "a", ballots: { a: 0 } },
} as unknown as GameView;

it("shows the count to a spectator with no live buttons, and lets a seat vote", () => {
  for (const viewerID of [null, "a"]) {
    const sent: unknown[] = [];
    const c = mount(VotingPanel, {
      target: document.body,
      props: { view, viewerID, sendAction: (...a: unknown[]) => void sent.push(a) },
    });
    const options = [...document.querySelectorAll<HTMLButtonElement>(".option")];
    expect(options.map((o) => o.querySelector(".option-tally")!.textContent)).toEqual(["1", "0"]);
    expect(options.every((o) => o.disabled)).toBe(viewerID === null);
    options[1].click();
    expect(sent).toHaveLength(viewerID ? 1 : 0);
    unmount(c);
  }
});
