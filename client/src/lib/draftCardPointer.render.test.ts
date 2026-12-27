// @vitest-environment jsdom
//
// #8794: Chromium fires focusout as a focused card leaves with its pack,
// which is inside Svelte's own update. State written there throws
// state_unsafe_mutation, so the preview is hidden once the update is over.

import { afterEach, expect, it } from "vitest";

import type { DraftCard } from "./draft";
import { draftCard } from "./draftCardPointer";
import { hidePreview, preview, previewNow } from "./draftPreview.svelte";

const card = (id: string): DraftCard => ({ id, name: id, type_line: "Creature" }) as DraftCard;

afterEach(() => {
  hidePreview();
  document.body.innerHTML = "";
});

it("hides the preview after focusout, not during it, and only its own card's", async () => {
  const node = document.body.appendChild(document.createElement("button"));
  const action = draftCard(node, { card: card("a"), scope: "pack" }) as { destroy(): void };
  previewNow(card("a"), node, "pack");
  node.dispatchEvent(new FocusEvent("focusout"));
  expect(preview.card?.id).toBe("a");
  await Promise.resolve();
  expect(preview.card).toBeNull();

  // Focus moved on to another card, whose preview is up by then.
  previewNow(card("a"), node, "pack");
  node.dispatchEvent(new FocusEvent("focusout"));
  previewNow(card("b"), node, "pack");
  await Promise.resolve();
  expect(preview.card?.id).toBe("b");
  action.destroy();
});
