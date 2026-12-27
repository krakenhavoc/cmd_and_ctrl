// draftEnding.ts — why a draft ended for this page, and what the page
// says about it (#9237, #9238).
//
// The server closes a draft's sockets with code 1000 and a reason that
// names the ending (docs/protocol.md, "The draft socket", Closing). Each
// sentence is true on every path that sends its reason: the creator's
// other tab, a guest's page and a seat that is only watching its match
// all read the same one.

import { L } from "./labels";

/**
 * replaced: the draft's creator made another, which ends the first.
 * left: this seat left, in another tab or on another device. signed_out:
 * the sign-in the seat was taken with was withdrawn, and the draft goes
 * on. idle: the server closed a draft nobody was doing anything in.
 * restarted: the server restarted, and a draft lives in its memory only.
 * unknown: no reason this page knows; a server from before #9237 sends
 * one reason for every ending.
 */
export type DraftEnding = "replaced" | "left" | "signed_out" | "idle" | "restarted" | "unknown";

const ENDINGS: Readonly<Record<string, DraftEnding>> = {
  "draft replaced": "replaced",
  "draft left": "left",
  "session revoked": "signed_out",
  "draft idle": "idle",
};

/** The ending a close reason names. */
export function draftEndingOf(reason: string): DraftEnding {
  return ENDINGS[reason] ?? "unknown";
}

/** The page's title for an ending, when the draft itself is off the page. */
export function draftEndingTitle(ending: DraftEnding): string {
  switch (ending) {
    case "left":
      return L.draftLeftTitle;
    case "signed_out":
      return L.draftSignedOutTitle;
    default:
      return L.draftGone;
  }
}

/** What happened, for the person whose page it is; `name` is the draft's, when known. */
export function draftEndingText(ending: DraftEnding, name = ""): string {
  switch (ending) {
    case "replaced":
      return "The person who created this draft has created another one, and that ended this one for everyone in it.";
    case "left":
      return "You left this draft in another tab or on another device, so it has ended on this page too.";
    case "signed_out":
      return "You were signed out, so this page lost your seat in the draft. The draft itself was not closed: while it runs, its invite link takes you back to your seat once you sign in to the same account again.";
    case "idle":
      return "This draft was closed because nobody had done anything in it for a while.";
    case "restarted":
      return `The server has restarted since you were last in ${name ? `“${name}”` : "this draft"}, and a draft can’t be kept through a restart.`;
    default:
      return "This draft has closed, or your seat in it has ended.";
  }
}
