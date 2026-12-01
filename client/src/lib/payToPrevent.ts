// payToPrevent.ts — the seat's Guardian Angel buttons (S82, #5458): "until
// end of turn, you may pay {1} any time you could cast an instant. If you
// do, prevent the next 1 damage that would be dealt to that permanent or
// player this turn."
//
// The server decides everything: `seat.pay_to_prevent` lists, for the
// viewer's own seat only, each recipient they may pay to shield, and the
// button is live exactly when the viewer's own legal_moves carry the
// `special_action` move of kind `pay_to_prevent` for that recipient.
// Pressing it sends that move's params (strict and auto_tap, as the
// enumerator wrote them). NOTHING HERE IS A RULE: the title says why a
// button is greyed, and the server refuses whatever the title says.

import type { GameView, LegalMoveView, PayToPreventView } from "./protocol";

export const PAY_TO_PREVENT_KIND = "pay_to_prevent";

/** The viewer's pay_to_prevent move for this recipient, or null. */
export function payToPreventMove(
  view: GameView | null | undefined,
  viewerID: string | null | undefined,
  target: string,
): LegalMoveView | null {
  if (!view || !viewerID) return null;
  return (
    (view.legal_moves ?? []).find(
      (m) =>
        m.type === "special_action" &&
        m.params?.kind === PAY_TO_PREVENT_KIND &&
        m.params?.card_id === target &&
        (m.player === undefined || m.player === "" || m.player === viewerID),
    ) ?? null
  );
}

/** One payment button: what it shows and what pressing it sends. */
export interface PayToPreventButton {
  target: string;
  /** The button's text, "Pay {1}: prevent 1 to Grizzly Bears". */
  text: string;
  /** Its accessible name's argument, "Grizzly Bears ({1}, Guardian Angel)". */
  what: string;
  enabled: boolean;
  /** What a payment does, and why it is greyed when it is. */
  title: string;
  /** The `special_action` params to send, when enabled. */
  params: Record<string, unknown> | null;
}

/** The viewer's payment buttons, one per recipient. */
export function payToPreventButtons(
  view: GameView | null | undefined,
  viewerID: string | null | undefined,
  rows: PayToPreventView[] | undefined,
): PayToPreventButton[] {
  if (!view || !viewerID || !rows) return [];
  return rows.map((row) => {
    const from = row.source_name ? `, ${row.source_name}` : "";
    const what = `${row.target_name} (${row.cost}${from})`;
    const does = `Pay ${row.cost} to prevent the next ${row.amount} damage that would be dealt to ${row.target_name} this turn`;
    const move = payToPreventMove(view, viewerID, row.target);
    return {
      target: row.target,
      text: `Pay ${row.cost}: prevent ${row.amount} to ${row.target_name}`,
      what,
      enabled: move !== null,
      title: move ? does : `${does}. Pay it when you could cast an instant and have the mana`,
      params: move ? (move.params ?? null) : null,
    };
  });
}
