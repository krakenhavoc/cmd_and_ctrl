// exiledWith.ts — which permanent an exiled card is "exiled with" (#7670).

import type { CardView, GameView } from "./protocol";

/**
 * exiledWithName is the name of the permanent `card` is exiled with, read
 * off the viewer's own frame: the server sends `exiled_with` only for a card
 * this viewer may look at, and a face-down permanent has no name unless they
 * may look at that too. Null when there is no link or the permanent is not
 * on the battlefield.
 */
export function exiledWithName(card: CardView, view: GameView): string | null {
  if (!card.exiled_with) return null;
  const source = view.battlefield.cards?.find((c) => c.instance_id === card.exiled_with);
  if (!source) return null;
  return source.name || "a face-down permanent";
}
