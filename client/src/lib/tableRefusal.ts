// tableRefusal.ts: why a table refused this tab's socket (#5082, #8860).
//
// A browser reports every refused WebSocket upgrade as a bare 1006, the
// same as a dead network, so the socket alone never says which it was.
// After a failed dial ws.ts asks here, and only an HTTP answer from the
// server counts: with none, or one that does not settle it, the verdict
// is "unknown" and the reconnect ladder carries on. While the server is
// down that costs one request per failed dial, which fails.
//
// The server reads the session cookie before the token in the socket's
// URL (auth.CredentialFromRequest), and every tab shares the cookie. So
// the seat that counts is the one GET /me names, not the one this tab
// holds: another tab may have joined a different table since.

import { isAdmin } from "./admin";
import { fetchMyGames, rejoinMyGame, rejoinTable } from "./api";
import { isGameClosedBody } from "./gameClosed";
import { signedInUserID } from "./myGames";
import { currentSession, LobbyApiError, type Session } from "./session";
import { notedViewing, type Viewing } from "./tablePlace";
import type { StoppedByServer } from "./ws";

export type Refusal = StoppedByServer | "unknown";

interface Answer {
  ok: boolean;
  status: number;
  body: Record<string, unknown>;
}

// ask is a GET as this tab. Plain fetch, not authFetch: a 401 here must
// not sign the tab out, which is the dead-session probe's call to make
// (session.ts checkSessionAlive). Null when nothing usable came back; a
// proxy's own error page is not JSON, so it is never read as the server's.
async function ask(path: string): Promise<Answer | null> {
  const headers = new Headers({ Accept: "application/json" });
  const token = currentSession()?.token;
  if (token) headers.set("Authorization", `Bearer ${token}`);
  try {
    const res = await fetch(path, { method: "GET", headers, credentials: "same-origin" });
    const body = (await res.json()) as Record<string, unknown> | null;
    if (typeof body !== "object" || body === null) return null;
    return { ok: res.ok, status: res.status, body };
  } catch {
    return null;
  }
}

/** What an open table's answer says it is, where it is not an ordinary one. */
export interface UnlistedTable {
  practice: boolean;
  /** The draft the table is a match of. */
  draftID: string | null;
}

/** askTable is what GET /games/{id} says about the table itself. */
export async function askTable(
  gameID: string,
  onUnlisted?: (t: UnlistedTable) => void,
): Promise<"open" | "table_closed" | "table_missing" | "unknown"> {
  const a = await ask(`/games/${encodeURIComponent(gameID)}`);
  if (!a) return "unknown";
  if (a.ok) {
    const draftID = typeof a.body.draft_id === "string" && a.body.draft_id ? a.body.draft_id : null;
    if (a.body.practice === true || draftID) {
      onUnlisted?.({ practice: a.body.practice === true, draftID });
    }
    const archived = a.body.archived_at;
    return typeof archived === "string" && archived !== "" ? "table_closed" : "open";
  }
  if (a.status === 409 && isGameClosedBody(a.body)) return "table_closed";
  // 400 is an address whose id is not one.
  const answered = typeof a.body.error === "string";
  return answered && (a.status === 404 || a.status === 400) ? "table_missing" : "unknown";
}

/** Holder is whom the server takes this browser for: GET /me's body. */
export type Holder = Session["principal"] & { admin?: boolean };

/**
 * standingAt decides what a refused dial at an open table means, from the
 * session this tab holds and the one the server read. "ask_seat": the
 * same signed-in person, who may hold a seat there through another
 * session. "unknown": the server would let this session in, so something
 * else failed.
 */
export function standingAt(
  gameID: string,
  tab: Session | null,
  holder: Holder,
): "unknown" | "no_seat" | "seat_lost" | "ask_seat" {
  if (holder.admin === true || holder.role === "admin") return "unknown";
  if (holder.game_id === gameID) return "unknown";
  const tabUser = signedInUserID(tab);
  const user = signedInUserID({ token: "", expiresAt: "", principal: holder });
  if (user !== null && user === tabUser) return "ask_seat";
  const seatedHere = tab?.principal.role === "player" && tab.gameID === gameID;
  return seatedHere ? "seat_lost" : "no_seat";
}

/**
 * viewingHere is how the person this tab belongs to was looking at the
 * table with no seat at it: from the session the tab still holds, or from
 * the tab's note once that has moved on too (#9242).
 */
function viewingHere(gameID: string, tab: Session | null): Viewing | null {
  const at = tab?.gameID ?? tab?.principal.game_id;
  if (at === gameID) return tab?.principal.role === "spectator" ? "watch" : null;
  return isAdmin(tab) ? "admin" : notedViewing(gameID);
}

const NO_SEAT_FOR = { watch: "watch_lost", admin: "admin_lost" } as const;

/**
 * RefusedDial answers ws.ts for one table, and takes a signed-in person's
 * own seat back when only their session had moved on (a rematch, or a
 * join in another tab).
 *
 * Taking it back moves the shared cookie, so two tabs at two tables could
 * take it from each other for ever. One attempt is made on its own; the
 * next needs arm(), called when the socket has been up again (a new drop)
 * or the player asks.
 */
export class RefusedDial {
  private tried = false;
  private left = false;
  // Practice games and draft matches are not in GET /me/games (#9239).
  private unlisted = false;

  constructor(
    private readonly gameID: string,
    private readonly onUnlisted?: (t: UnlistedTable) => void,
  ) {}

  arm(): void {
    this.tried = false;
  }

  /** leave: the player left the page, so their session stays as it is. */
  leave(): void {
    this.left = true;
  }

  /**
   * why asks the server. `refused` is false after the server closed a
   * live socket on purpose, when only the table itself is in question.
   */
  async why(refused: boolean): Promise<Refusal> {
    const table = await askTable(this.gameID, (t) => {
      this.unlisted = true;
      this.onUnlisted?.(t);
    });
    if (table !== "open") return table;
    if (!refused) return "unknown";
    const me = await ask("/me");
    if (!me?.ok) return "unknown";
    const tab = currentSession();
    const viewing = viewingHere(this.gameID, tab);
    let standing: Refusal | "ask_seat" = standingAt(this.gameID, tab, me.body as unknown as Holder);
    if (standing === "ask_seat") {
      standing = this.tried ? "seat_elsewhere" : await this.takeSeatBack();
    }
    return standing === "no_seat" && viewing ? NO_SEAT_FOR[viewing] : standing;
  }

  // On success the new session changes the socket's URL, and the Game
  // route redials with it; there is nothing left for the ladder to do.
  private async takeSeatBack(): Promise<Refusal> {
    try {
      if (this.unlisted) {
        // The server gives only the caller's own seat, and refuses anyone
        // who has none (lobby.ReclaimByUser).
        if (this.left) return "unknown";
        this.tried = true;
        await rejoinTable(this.gameID);
        return "unknown";
      }
      const mine = await fetchMyGames();
      const path = mine.find((g) => g.id === this.gameID)?.rejoin;
      if (!path) return "no_seat";
      if (this.left) return "unknown";
      this.tried = true;
      await rejoinMyGame(path);
      return "unknown";
    } catch (err) {
      this.tried = false;
      const refused = err instanceof LobbyApiError && [403, 404, 409].includes(err.status);
      return refused ? "no_seat" : "unknown";
    }
  }
}
