// ransom.ts — the seat's ransom buttons (S9-12; Frogkin Kidnapper's
// "Ransom that card. (Exile it. Its owner may pay {3} at any time to
// return it to their hand.)").
//
// The server decides everything: `seat.ransoms` lists, for the viewer's
// own seat only, each card they own sitting in exile with a ransom on it,
// and the button is live exactly when the viewer's own legal_moves carry
// the `special_action` move of kind `ransom` for that card. Pressing it
// sends that move's params. NOTHING HERE IS A RULE: the title says why a
// button is greyed, and the server refuses whatever the title says.

import type { GameView, LegalMoveView, RansomView } from "./protocol";

export const RANSOM_KIND = "ransom";

/** The viewer's ransom move for this card, or null. */
export function ransomMove(
  view: GameView | null | undefined,
  viewerID: string | null | undefined,
  id: string,
): LegalMoveView | null {
  if (!view || !viewerID) return null;
  return (
    (view.legal_moves ?? []).find(
      (m) =>
        m.type === "special_action" &&
        m.params?.kind === RANSOM_KIND &&
        m.params?.card_id === id &&
        (m.player === undefined || m.player === "" || m.player === viewerID),
    ) ?? null
  );
}

/** One ransom button: what it shows and what pressing it sends. */
export interface RansomButton {
  id: string;
  /** The button's text, "Ransom {3}: Lightning Bolt". */
  text: string;
  /** The card's name, for the accessible name. */
  name: string;
  enabled: boolean;
  title: string;
  /** The `special_action` params to send, when enabled. */
  params: Record<string, unknown> | null;
}

/** The viewer's ransom buttons, one per ransomed card. */
export function ransomButtons(
  view: GameView | null | undefined,
  viewerID: string | null | undefined,
  rows: RansomView[] | undefined,
): RansomButton[] {
  if (!view || !viewerID || !rows) return [];
  return rows.map((row) => {
    const move = ransomMove(view, viewerID, row.id);
    const what = `Pay ${row.cost} to return ${row.name} from exile to your hand`;
    return {
      id: row.id,
      text: `Ransom ${row.cost}: ${row.name}`,
      name: row.name,
      enabled: move !== null,
      title: move ? what : `${what}. Pay it when you have priority and the mana`,
      params: move ? (move.params ?? null) : null,
    };
  });
}
