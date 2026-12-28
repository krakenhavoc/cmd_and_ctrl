// Presentation helpers for CR 603.2d trigger doubling attribution.
// The server decides whether the attribution is public and sends the
// already safe name; the client only chooses the compact chip text.

export function doubledTriggerLabel(doubledBy?: string, doubledByName?: string): string | null {
  if (!doubledBy && !doubledByName) return null;
  return doubledByName ? `additional (${doubledByName})` : "additional trigger";
}

/** What a row of the trigger-order list needs to say which doubler made it. */
interface MaybeDoubled {
  doubled_by?: string;
  doubled_by_name?: string;
}

/**
 * doubledRunLabel is the chip of one row of the trigger-order list (#9103):
 * the stack's own words for a row of one trigger, and for a row of several
 * how many of them are additional and what made them ("2 additional:
 * Panharmonicon; Yarok, the Desecrated", since a card name can hold a
 * comma). Null when none is.
 */
export function doubledRunLabel(options: readonly MaybeDoubled[]): string | null {
  if (options.length === 1) {
    return doubledTriggerLabel(options[0].doubled_by, options[0].doubled_by_name);
  }
  const doubled = options.filter((o) => o.doubled_by || o.doubled_by_name);
  if (doubled.length === 0) return null;
  const names = [...new Set(doubled.flatMap((o) => o.doubled_by_name || []))];
  const count = `${doubled.length} additional`;
  return names.length > 0 ? `${count}: ${names.join("; ")}` : count;
}
