import { replayURL } from "./api";
import { currentSession, sessionSettled } from "./session";

// replayDownload.ts: a Replay link that can say why nothing came (#9027).
// A replay can be tens of megabytes, so the browser downloads it itself and
// the page never holds it; but a download the server refuses is then a
// failed file with no word on the page. So the click first asks for the
// headers alone (HEAD: the same answer, no body, the file not read), and
// only starts the download if it would work.

const NO_REPLAY = "The server has no replay of this game.";
const REFUSED =
  "This replay can’t be downloaded. A replay is for the people who were at the table, once the game has finished.";
const SIGNED_OUT = "You’re no longer signed in. Reload the page, sign in and try again.";
const SERVER_ERROR = "The server couldn’t send this replay. Try again in a minute.";
const OFFLINE = "Couldn’t reach the server. Check your connection and try again.";

function refusal(status: number): string | null {
  // 204: the table is there, and no replay was ever written for it.
  if (status === 204 || status === 404) return NO_REPLAY;
  if (status === 401) return SIGNED_OUT;
  if (status === 403) return REFUSED;
  return status >= 200 && status < 300 ? null : SERVER_ERROR;
}

/** Starts the download of a game's replay, or returns why it can't. */
export async function downloadReplay(gameID: string): Promise<string | null> {
  await sessionSettled();
  const href = replayURL(gameID);
  if (!href) return SIGNED_OUT;
  let status: number;
  try {
    // Not authFetch: a 401 there reads the body to tell a removed seat from
    // a dead session, and a HEAD has none.
    const res = await fetch(href.split("?")[0], {
      method: "HEAD",
      headers: { Authorization: `Bearer ${currentSession()?.token ?? ""}` },
      credentials: "same-origin",
    });
    status = res.status;
  } catch {
    return OFFLINE;
  }
  const why = refusal(status);
  if (why) return why;
  const a = document.createElement("a");
  a.href = href;
  a.download = `${gameID}.jsonl`;
  document.body.append(a);
  a.click();
  a.remove();
  return null;
}

/**
 * The click handler of a Replay link. A click that opens a new tab or saves
 * the link stays the browser's. `show` gets null when the click starts and
 * again when the download does, or the reason it won't.
 */
export function onReplayClick(
  e: MouseEvent,
  gameID: string,
  show: (message: string | null) => void,
): void {
  if (e.ctrlKey || e.metaKey || e.shiftKey || e.altKey) return;
  e.preventDefault();
  show(null);
  void downloadReplay(gameID).then(show);
}
