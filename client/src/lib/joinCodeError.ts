import { lobbyErrorMessage } from "./serverFull";
import { LobbyApiError } from "./session";

const BAD_CODE = "That code doesn’t work. Check it, or ask the host for a new one.";
const NOT_REACHED =
  "Couldn’t join with that code. Check it and try again, or ask the host for a fresh invite.";

// The server's sentences for a table that takes nobody (server/internal/lobby/lobby.go).
const REFUSALS: Record<string, string> = {
  "lobby: game is full": "That table is full. Ask the host if a seat opens up.",
  "lobby: game already started": "That game has already started, so nobody can join it now.",
};

/**
 * joinCodeError is what a join-by-code box shows for a refused code, on
 * the front page and on Tables (#8908). A 401 here is about the code, not
 * the session: POST /join needs none.
 */
export function joinCodeError(err: unknown): string {
  if (err instanceof LobbyApiError) {
    if (err.status === 401) return BAD_CODE;
    const refusal = REFUSALS[err.message];
    if (refusal) return refusal;
  }
  return lobbyErrorMessage(err, NOT_REACHED);
}
