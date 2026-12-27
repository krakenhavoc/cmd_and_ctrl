// Connection-state copy and input gating for the board (#519, ADR 0044).
//
// The whole of the connection UI used to be a nine-character pill in
// the command bar: a coloured dot and one word. Meanwhile the board
// stayed fully rendered and fully clickable, because the stale
// snapshot deliberately survives a reconnect — blanking the table on
// every network blip would be worse than showing a state that is a few
// seconds old. That trade is right. What was missing is the other half
// of it: the board has to ADMIT it is stale.
//
// So this module owns two things and no DOM:
//
//   1. Every sentence the client says about a dropped connection, in
//      one place, so it can be read end to end and tested as prose.
//   2. The predicates the UI gates on — is the board stale, are
//      actions live — so a route, a banner and a card back cannot
//      drift into three different answers.
//
// The `ConnectionStatus` import is type-only and therefore erased at
// build time. That matters: ws.ts imports OFFLINE_ERROR_CODE and
// offlineSendMessage from HERE, so turning this into a value import
// would close a genuine runtime cycle. It stays `import type`.
import { GUEST_RETURN_ADVICE, SIGNED_IN_RETURN_LINK } from "./joinRecovery";
import { L } from "./labels";
import { SERVER_FULL_MESSAGE } from "./serverFull";
import { REMOVED_NOTICE } from "./session";
import { ORDINARY_TABLE, type TablePlace } from "./tablePlace";
import type { ConnectionStatus } from "./ws";

// OFFLINE_ERROR_CODE is the `code` on the lastError entry raised when
// something is sent at a socket that is not open. No server sends it —
// it is minted client-side — but it travels the same store and renders
// in the same toast as a server rejection, which is the point: the
// player should not have to know which half of the system said no.
export const OFFLINE_ERROR_CODE = "not_connected";

// STALE_BOARD_SENTENCE is the one claim every disconnected surface
// makes, and the reason this module exists. It names what the player
// is looking at rather than asking them to infer it from a dot.
export const STALE_BOARD_SENTENCE =
  "The board below is the last state the server sent, not live play.";

// UNANSWERED_ERROR_CODE is minted client-side too: an action left on a
// socket that dropped before the server answered it. It may or may not have
// landed, so the sentence claims neither. Shown once the board is live again.
export const UNANSWERED_ERROR_CODE = "unanswered";
export const UNANSWERED_MESSAGE =
  "The connection dropped before the table answered your last action. Check the board: you may need to do it again.";

// REWIND_NOTICE is the one sentence ws.ts shows when a restore
// generation change actually moved the table backwards (#523, ADR
// 0044 decision 5, the 2026-09-24 owner decision on #515). It is
// shown ONLY when the rewind is real — a generation change alone
// (the common case: most restores land at or after what a connected
// client already had) says nothing. Exact copy is the owner's; do
// not paraphrase it.
export const REWIND_NOTICE = "The table was restored to an earlier point after a server restart";

// FREEZE_WORDS is the vocabulary that belongs to #266 — the real
// board-freeze bug, where the client throws mid-render and the table
// stops updating with the socket perfectly healthy.
//
// Nothing in this module may use those words. The two failures look
// identical to a player and have nothing in common underneath, so if
// the disconnect banner says "frozen" then every genuine freeze gets
// reported as a network problem and stops being findable. Enforced by
// connectionBanner.test.ts rather than by reviewer memory.
export const FREEZE_WORDS = [
  "freeze",
  "froze",
  "frozen",
  "stuck",
  "hung",
  "crash",
  "not responding",
] as const;

// usesFreezeVocabulary reports whether `text` reaches for #266's
// words. Case-insensitive; substring rather than word-boundary
// matching, so "crashed" and "freezes" are caught too.
export function usesFreezeVocabulary(text: string): boolean {
  const lower = text.toLowerCase();
  return FREEZE_WORDS.some((word) => lower.includes(word));
}

// offlineSendMessage is the toast text for a frame that could not be
// sent because the socket is down. `what` names the frame in the
// player's terms, never by its wire name (#9136): `last action`,
// `chat message`, `ping`.
//
// It says three things in order, all of which were previously
// unsaid: the connection is the problem, the specific thing you just
// did did not happen, and what you are still looking at.
export function offlineSendMessage(what: string): string {
  return `Not connected — your ${what} was not sent. ${STALE_BOARD_SENTENCE}`;
}

// A banner's tone. "retrying" is the client still working the backoff
// ladder; "lost" is a connection that will not come back on its own
// but might, later, with no action from the player; "ended" (#1475)
// is the banner that will NEVER clear itself — the session is gone
// and only signing in again fixes it, or the server would not have this
// tab at this table (#5082, #8860).
export type BannerTone = "retrying" | "lost" | "ended";

export interface ConnectionBannerState {
  tone: BannerTone;
  /** Short enough to read at a glance from across the table. */
  headline: string;
  /** What is on screen and what is not happening. */
  detail: string;
  /** Label for the manual retry control. Empty when retrying cannot help. */
  retryLabel: string;
  /**
   * Where to send the player (the "ended" tone only). A dead session
   * cannot be fixed by dialling harder (#1475), so there this replaces
   * the retry button with a real navigation.
   */
  link?: BannerLink;
  /** A second way out, beside `link`. */
  also?: BannerLink;
}

type EndedStatus = Exclude<
  ConnectionStatus,
  "connecting" | "connected" | "reconnecting" | "disconnected"
>;

export interface BannerLink {
  readonly href: string;
  readonly label: string;
  /** Takes this page's place in the history, so Back can't lead to it. */
  readonly replace?: boolean;
}

// boardIsStale reports whether what is rendered may be out of date —
// the condition the banner and any "stale" board treatment gate on.
//
// "connecting" is deliberately NOT stale: it is the first dial of a
// fresh mount, there is no snapshot yet, and the route already renders
// its own "waiting for snapshot…" state for that. Marking it stale
// would put a scary banner on every normal page load.
export function boardIsStale(status: ConnectionStatus): boolean {
  return status === "reconnecting" || status === "disconnected" || dialingStopped(status);
}

// dialingStopped reports a status only the player can leave: the client
// has an answer and is not dialling.
export function dialingStopped(status: ConnectionStatus): status is EndedStatus {
  switch (status) {
    case "session_ended":
    case "table_closed":
    case "table_missing":
    case "no_seat":
    case "seat_lost":
    case "seat_elsewhere":
    case "watch_lost":
    case "admin_lost":
    case "removed":
      return true;
    default:
      return false;
  }
}

// actionsDisabled reports whether action affordances should be shown
// as unavailable. Broader than boardIsStale on purpose: during the
// first "connecting" dial there is genuinely no socket to send on
// either, so a control that looks live would lie.
//
// This is the predicate the board's own input gating should read
// (#519's remaining task — see the PR body); sendAction refuses on its
// own regardless, so a click that slips through is surfaced rather
// than swallowed.
export function actionsDisabled(status: ConnectionStatus): boolean {
  return status !== "connected";
}

// attemptPhrase renders the reconnect attempt count #518 exposes.
// Defensive about the input because it is read straight off a store:
// a zero, a negative or a NaN means "we have not counted a retry yet"
// and simply drops the parenthetical rather than rendering "attempt
// NaN" at a player mid-game.
function attemptPhrase(attempt: number): string {
  if (!Number.isFinite(attempt) || attempt < 1) return "Retrying automatically.";
  return `Retrying automatically (attempt ${Math.floor(attempt)}).`;
}

interface Ended {
  headline: string;
  detail: string;
  retryLabel?: string;
  /** Left out, it is the table's way out: Tables, or the match's draft. */
  link?: BannerLink;
  also?: BannerLink;
}

const SIGN_IN_LINK: BannerLink = { href: "#/login", label: "Sign in" };

const ANOTHER_PRACTICE_GAME: Pick<Ended, "link" | "also"> = {
  link: { href: "#/practice", label: L.anotherPracticeGame, replace: true },
  also: SIGNED_IN_RETURN_LINK,
};

// The draft page is where a match's seat comes back from. Whether the
// match is still being played is for it to say.
const SEAT_IN_DRAFT =
  "This browser still has your seat in the draft. If your match is still on, you can go back to it from there.";

// ended is what the banner says once the client has stopped dialling.
function ended(status: EndedStatus, signedIn: boolean, place: TablePlace): Ended {
  return (
    (place.kind === "practice" && practiceEnded(status, signedIn)) ||
    (place.kind === "match" && matchEnded(status, signedIn, place)) ||
    tableEnded(status, signedIn)
  );
}

// practiceEnded is a practice game's own copy (#9241), null where the
// ordinary table's is true of it too. The game is never saved, and its
// table is dropped when its player leaves it or opens another.
function practiceEnded(status: EndedStatus, signedIn: boolean): Ended | null {
  switch (status) {
    case "table_closed":
    case "table_missing":
      return {
        headline: L.practiceEnded,
        detail: "Practice games aren't saved, so this one can't be opened again.",
        ...ANOTHER_PRACTICE_GAME,
      };
    case "seat_lost":
      return {
        headline: L.seatLost,
        detail:
          "Another tab joined a different table or changed who is signed in, so this practice game can't go on.",
        ...ANOTHER_PRACTICE_GAME,
      };
    case "no_seat":
      return {
        headline: L.notAtTable,
        detail: "A practice game is for one player, so nobody else can join or watch it.",
      };
    case "session_ended":
      if (signedIn) return null;
      return {
        headline: "Your session ended",
        detail: "This practice game can't go on without it.",
        ...ANOTHER_PRACTICE_GAME,
      };
    default:
      return null;
  }
}

// matchEnded is a draft match's (#9240). Its table has no invite and no
// Tables entry, and once closed it never comes back.
function matchEnded(status: EndedStatus, signedIn: boolean, place: TablePlace): Ended | null {
  switch (status) {
    case "table_closed":
    case "table_missing":
      return {
        headline: L.matchTableClosed,
        detail: `The match may be over, nobody may have played for a while, or the server may have restarted.${
          place.draftHref ? " The draft's page shows where things stand." : ""
        }`,
      };
    case "no_seat":
      return {
        headline: L.notAtTable,
        detail: place.draftSeat
          ? SEAT_IN_DRAFT
          : "Only the players in a draft match can open its table.",
      };
    case "seat_lost":
      if (!place.draftSeat && signedIn) return null;
      return {
        headline: L.seatLost,
        detail: `Another tab joined a different table or changed who is signed in. ${
          place.draftSeat ? SEAT_IN_DRAFT : "This browser no longer has your seat in the draft."
        }`,
      };
    case "session_ended":
      if (!signedIn && place.draftSeat) {
        return { headline: "Your session ended", detail: SEAT_IN_DRAFT };
      }
      return {
        headline: "Your session ended — sign in again",
        detail: "Nothing you do will reach the game until you sign in again.",
        link: place.draftHref ? undefined : SIGN_IN_LINK,
        also: place.draftHref ? SIGN_IN_LINK : undefined,
      };
    default:
      return null;
  }
}

function tableEnded(status: EndedStatus, signedIn: boolean): Ended {
  switch (status) {
    // #5082, ADR 0211 §4: the table was archived and refuses this socket.
    // Dialling again cannot help, so the banner sends the player back to
    // Tables, which is where every way on from here starts.
    case "table_closed":
      return { headline: L.gameClosed, detail: "Head to Tables to find another game." };
    // #8860. Not "deleted": a table the last boot left on disk answers the
    // same and can come back, so this one keeps a way to try again.
    case "table_missing":
      return {
        headline: L.tableMissing,
        detail: "It may have been deleted. If you expected it to be here, try again later.",
        retryLabel: "Try again",
      };
    case "no_seat":
      return {
        headline: L.notAtTable,
        detail: signedIn
          ? "To play or watch, open an invite link for it."
          : `To play or watch, open an invite link for it. ${GUEST_RETURN_ADVICE}`,
      };
    // #9242: neither had a seat, so neither reads how one comes back.
    case "watch_lost":
      return {
        headline: L.watchLost,
        detail:
          "The browser has since moved to a different table or signed in, here or in another tab. To watch again, open this table's spectator link, which its host can send you.",
      };
    case "admin_lost":
      return {
        headline: L.adminViewLost,
        detail:
          "Admin mode was turned off, or this browser signed in or joined a table without it, here or in another tab. Turn admin mode on or sign in as an admin to open this table again.",
      };
    case "seat_lost":
      return {
        headline: L.seatLost,
        detail: signedIn
          ? "Another tab changed who is signed in. Sign in as yourself again to get back to your seat."
          : `Another tab joined a different table or signed in, and a browser keeps only one guest seat. ${GUEST_RETURN_ADVICE}`,
      };
    case "seat_elsewhere":
      return {
        headline: L.seatElsewhere,
        detail: "Your seat here is still yours.",
        retryLabel: L.backToSeat,
      };
    // #9243: the notice said so already, and may have been dismissed.
    case "removed":
      return { headline: REMOVED_NOTICE, detail: "" };
    case "session_ended":
      return {
        headline: "Your session ended — sign in again",
        detail: signedIn
          ? "Head to Tables to get back to an open table."
          : "Nothing you do will reach the game until you sign in again.",
        link: signedIn ? undefined : SIGN_IN_LINK,
      };
  }
}

// connectionBanner returns what the banner should say, or null when
// there is nothing to say. Pure — the component renders this and holds
// no copy of its own.
//
// `signedIn` only matters for the "session_ended" status (#1475): by
// the time that status lands, the dead session itself has usually
// already been cleared (authFetch's own 401 handling), so the caller
// passes what it last knew about who was signed in rather than this
// module reading a session store that may already be empty. "seat_lost"
// reads it too: a guest's seat needs a new link, a person's a sign-in.
//
// `place` is what kind of table this is (#9240, #9241): a draft match goes
// back to its draft, and neither it nor a practice game has an invite.
//
// `hasBoard` is false when no snapshot ever came, so nothing here may
// talk about a board that is not on screen (#8860).
export function connectionBanner(
  status: ConnectionStatus,
  attempt: number,
  signedIn = false,
  full = false,
  hasBoard = true,
  place: TablePlace = ORDINARY_TABLE,
): ConnectionBannerState | null {
  if (!boardIsStale(status)) return null;
  const wayOut: BannerLink = place.draftHref
    ? { href: place.draftHref, label: L.draftBackToDraft }
    : SIGNED_IN_RETURN_LINK;
  const about = (detail: string): string =>
    (hasBoard ? `${STALE_BOARD_SENTENCE} ${detail}` : detail).trim();
  // Turned away at the server's connection cap (ADR 0148): not a
  // dropped link, so the banner says what is true instead.
  if (full && status === "reconnecting") {
    return {
      tone: "retrying",
      headline: SERVER_FULL_MESSAGE,
      detail: attemptPhrase(attempt),
      retryLabel: "Try now",
    };
  }
  if (status === "reconnecting") {
    return {
      tone: "retrying",
      headline: "Connection lost — reconnecting",
      detail: about(attemptPhrase(attempt)),
      retryLabel: "Try now",
    };
  }
  if (dialingStopped(status)) {
    const {
      headline,
      detail,
      retryLabel = "",
      link = wayOut,
      also,
    } = ended(status, signedIn, place);
    return { tone: "ended", headline, detail: about(detail), retryLabel, link, also };
  }
  return {
    tone: "lost",
    headline: "Disconnected from the table",
    detail: about("Nothing you do will reach the game until the connection is back."),
    retryLabel: "Reconnect",
  };
}

// connectionAnnouncement is the line read into the aria-live region on
// a status change. Separate from the banner copy because it covers all
// states, not just the ones that render a banner: a screen-reader
// user needs to be told the table came BACK at least as much as they
// need to be told it went away, and the banner says that by vanishing
// silently.
export function connectionAnnouncement(
  status: ConnectionStatus,
  attempt: number,
  signedIn = false,
  place: TablePlace = ORDINARY_TABLE,
): string {
  const onward = place.draftHref ? "Go back to the draft." : "Go to Tables to find another game.";
  if (place.kind !== "table" && dialingStopped(status) && status !== "seat_elsewhere") {
    const b = connectionBanner(status, attempt, signedIn, false, false, place);
    const next = b?.link?.replace ? "You can start another one." : onward;
    if (b) return `${b.headline.replace(/[^.]$/, "$&.")} ${next}`;
  }
  switch (status) {
    case "connected":
      return "Reconnected. The board is live again.";
    case "connecting":
      return "Connecting to the table.";
    case "reconnecting":
      return `Connection lost. ${attemptPhrase(attempt)} The board is not live.`;
    case "disconnected":
      return "Disconnected from the table. The board is not live.";
    case "session_ended":
      return "Your session ended. Sign in again to get back to the table.";
    case "table_closed":
      return `${L.gameClosed} The board is not live.`;
    case "table_missing":
      return `${L.tableMissing} You can try again, or go to Tables.`;
    case "no_seat":
      return `${L.notAtTable} ${onward}`;
    case "watch_lost":
      return `${L.watchLost} ${onward}`;
    case "admin_lost":
      return `${L.adminViewLost} ${onward}`;
    case "removed":
      return `${REMOVED_NOTICE} ${onward}`;
    case "seat_lost":
      return `${L.seatLost} ${onward}`;
    case "seat_elsewhere":
      return `${L.seatElsewhere} Your seat here is still yours.`;
  }
}
