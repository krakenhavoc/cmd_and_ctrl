// refusalText words a refused action for the attention strip's "rejected"
// notice. Most of the server's messages already read as sentences; this
// covers the ones that carry engine vocabulary.

const CHOICE_PENDING = "waiting on an unanswered prompt";
const PENDING_KIND = / \([a-z][a-z0-9_]*\)$/;
const PENDING_ID = / \[[0-9a-f-]{36}\]$/i;

/**
 * refusalText is what the notice says for a server message. The choice gate's
 * (game.ChoicePendingError) names the prompt it is waiting for, then that
 * prompt's kind and id, which mean nothing to a player. A prompt with no text
 * of its own sends its bare kind, so that is left out too.
 */
export function refusalText(message: string): string {
  if (!message.startsWith(CHOICE_PENDING)) return message;
  const label = message.slice(CHOICE_PENDING.length).replace(/^ — /, "").replace(PENDING_ID, "");
  const reason = PENDING_KIND.test(label) ? label.replace(PENDING_KIND, "") : "";
  return reason
    ? `The table is waiting on a choice first: ${reason}`
    : "The table is waiting on a choice first.";
}
