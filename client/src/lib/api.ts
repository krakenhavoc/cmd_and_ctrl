import type { GameCards } from "./gameCards";
import type { MyStats } from "./myStats";
import {
  authFetch,
  clearSavedIdentity,
  currentSession,
  dropDeadSession,
  sessionSettled,
  setSession,
  LobbyApiError,
  type ApiViolation,
  type Session,
} from "./session";
import {
  redactBugContext,
  type BugLogEntry,
  type BugReportContext,
  type BugReportKind,
  type ReportSettings,
} from "./bugReport";
import { loyaltyPaymentsWire, splicePaymentsWire } from "./targeting";
import { redactSecrets } from "./redact";
import type { PrebuiltDecksResponse } from "./prebuiltDecks";
import type { MyGame } from "./myGames";
import type { MyDeckCommander, MyDeckInfo, MyDecksResponse } from "./myDecks";
import type { CoverageReport, DeckCheckRequest } from "./deckcheck";
import type { SaveDeckResponse } from "./decksPage";
import type { DeckUpdateConfirm, DeckUpdateInput, DeckUpdatePreview } from "./deckUpdate";
import type { InviteDMResponse, Tablemate } from "./tablemates";
import type { MySetupResponse, SetupResult } from "./tableSetup";
import type { LastDeck } from "./lastDeck";
import type { AutoTapCastParams } from "./castPreview";
import type { TableSettingsPatch, SpawnZone } from "./tableSettings";
import type { StackPositionView, TableSettingsView, TargetRefView } from "./protocol";
import {
  accountsQuery,
  gamesQuery,
  type AccountsFilter,
  type AdminAccountResponse,
  type AdminAccountsResponse,
  type AdminGameResponse,
  type AdminGamesResponse,
  type AdminReportsResponse,
  type AdminStatsResponse,
  type GamesFilter,
  type LiveNowResponse,
} from "./adminViews";

// Re-export the violation shape so consumers of api.ts don't also
// have to import from session.ts. ApiViolation is the canonical
// name; DeckViolation is kept as an alias for existing callers.
export type DeckViolation = ApiViolation;
export type { ApiViolation };

// GameMeta mirrors lobby.GameMeta in server/internal/lobby/lobby.go.
export interface GameMeta {
  id: string;
  name: string;
  created_at: string;
  invite_token?: string;
  // Per-game spectator invite. Distinct from invite_token — sharing
  // the player invite with a spectator would let them claim a seat.
  // Only emitted to the admin and seated players; stripped from list
  // responses + spectator-session responses. Added in S11.
  spectator_invite?: string;
  players: SeatInfo[];
  state: "lobby" | "active" | "ended";
  // The table's format (ADR 0222 §1): "standard", or absent for
  // Commander, the default. Read it through formatOf (formats.ts).
  format?: string;
  // #8521 (ADR 0248): a Two-Headed Giant table, whose seats pair into
  // teams (lib/teams.ts). Absent at a free-for-all table.
  two_headed_giant?: boolean;
  // #8523 (ADR 0250): an Emperor table, six seats in two teams of three
  // with the emperor in the middle (lib/teams.ts). Absent elsewhere.
  emperor?: boolean;
  // #8524 (ADR 0252): a Star table, five seats, each player's enemies
  // the two not beside them. Absent elsewhere.
  star?: boolean;
  // How many seats the table's format has; absent at a four-seat table.
  // Read it through tableSeats (formats.ts).
  max_seats?: number;
  // A scheduled table's seats held for the people who reserved them (ADR
  // 0215 §3), and when the last hold runs out (Unix ms). Absent with none.
  held_seats?: number;
  held_until?: number;
  // The length of the table's match (ADR 0222 §3): 3, or absent for a
  // best-of-one and for a table with no match. Once a best-of-three has
  // started the list also gives match_game, the number of the game it
  // is on, and each seat's match_wins.
  best_of?: number;
  match_game?: number;
  // The draft this table is a match of (ADR 0222 §6); absent elsewhere.
  draft_id?: string;
  // Set when an admin has archived the table: it drops out of the
  // default listing (GET /games) and appears under GET
  // /games?archived=1 instead. Nothing is deleted — unarchiving puts
  // it back, replay and all.
  archived_at?: string;
  // Table host (ADR 0075 §2.1): the seat that may manage the table
  // alongside the admin. The zero UUID when nobody hosts. Mirrored per
  // seat by SeatInfo.is_host.
  host_player_id?: string;
  // True when the signed-in caller viewing this response is the one
  // who created the table (games.created_by — ADR 0051 decision 2,
  // #1098). Computed per-viewer server-side; the raw creator identity
  // is never sent, so this is the only way the client learns "is this
  // my table" and it can never learn who created someone else's.
  // Distinct from is_host (SeatInfo) and host_player_id above — the
  // creator need not be seated, and a seated host need not be the
  // creator. Lets the creator rotate their own table's invites, same
  // as the admin.
  is_creator?: boolean;
  // ADR 0159 §1: the host asked for a Discord voice room.
  voice_room?: boolean;
  // ADR 0161 §1: the host posted the table to the CMD & CTRL Discord's
  // #lfg board, and what the post is doing (lib/lfgPost.ts). Both
  // absent when the table is not posted.
  lfg?: boolean;
  lfg_status?: "pending" | "posted" | "unavailable";
  // ADR 0174 §1: the host opted the table in to a results post in the
  // Discord's #game-results channel when its game ends
  // (lib/resultsPost.ts). Absent when the table is not opted in.
  results?: boolean;
  // ADR 0213 §8 (slice 5): the host's "Friends of the players can join"
  // and "can watch". Absent when off.
  friends_join?: boolean;
  friends_watch?: boolean;
  // The tutorial's practice table (ADR 0076 §2.2): one seat, one
  // `random` bot, never listed and never persisted. Mirrors
  // lobby.GameMeta.Practice.
  practice?: boolean;
  // The turn number of a game in play (ADR 0158 §1 item 4): the game
  // view's turn.number. GET /games only, only while active, and absent
  // during the opening roll.
  turn?: number;
}

export interface SeatInfo {
  player_id: string;
  name: string;
  seat: number;
  deck_name?: string;
  // The seated saved deck's estimated power level (#3671): the Commander
  // Bracket scale, 1 to 5 in half steps (3.5 is a strong 3). Absent when
  // unrated or not a saved deck.
  deck_power?: number;
  deck_uploaded: boolean;
  // Discord OAuth seats (S12.5): the client builds the cached avatar
  // URL from discord_id + discord_avatar_hash; display_name carries
  // the friendly global_name. All empty for name-form joins.
  discord_id?: string;
  discord_avatar_hash?: string;
  display_name?: string;
  // Bot seats (S31). is_bot marks a seat driven by a server-side
  // policy runner; bot_tier is its difficulty tier and bot_deck the
  // curated deck ID it was seated with.
  is_bot?: boolean;
  bot_tier?: string;
  bot_deck?: string;
  // bot_own_key marks a bot running on the model key of the player who
  // added it (ADR 0182). Whose key is not sent.
  bot_own_key?: boolean;
  // AI agent seat (ADR 0122 §7), same two fields as PlayerView. Never
  // set together with is_bot, never on a seat with a user.
  is_agent?: boolean;
  agent_client?: string;
  // True on the table host's seat (ADR 0075 §2.1). Never on a bot.
  is_host?: boolean;
  // The seat's life total while the game is in play (ADR 0158 §1 item
  // 4). GET /games only; absent in the lobby and once the game ends.
  life?: number;
  // The seat's games won in the table's best-of-three (ADR 0222 §3).
  // GET /games only, once the match has started; absent at every other
  // table.
  match_wins?: number;
  // The seated deck's commanders (ADR 0212 phase B2), in the shape a
  // saved deck's are (GET /me/decks), resolved by the same server code:
  // a printing to draw through /cards/{id}/image, never an image URL,
  // and each one's identity; color_identity is their union. Sent only to
  // the table's own people (its seats, spectators, creator and the
  // admin; owner decision 3), so a table someone else is at, the invite
  // preview and an older server have neither, and the tile says the
  // deck's name over the seat's wash.
  commander_cards?: MyDeckCommander[];
  color_identity?: string[];
}

// BotTierInfo mirrors aiseat.TierInfo. Every declared tier is listed,
// including the ones this server cannot play — `available` is false
// for those and the picker greys them out rather than pretending the
// difficulty slider has a single notch.
//
// Availability is a property of the SERVER, not of the build: the
// model-backed tiers need a model endpoint configured, and `reason`
// is the one-line explanation of what is missing when they are off.
export interface BotTierInfo {
  tier: string;
  label: string;
  description: string;
  available: boolean;
  // reason is present only on an unavailable tier. Safe to render
  // verbatim next to the greyed-out option.
  reason?: string;
}

// BotDeckInfo mirrors lobby.botDeckOption — one curated bot deck:
// aiseat.DeckInfo plus its commander resolved against the card index.
export interface BotDeckInfo {
  id: string;
  name: string;
  description?: string;
  colors?: string[];
  commander?: string;
  // The format the deck is built for (ADR 0222 §2): "standard", or
  // absent for Commander.
  format?: string;
  // The commander's printing to draw and its identity (ADR 0212 phase
  // B1), as GET /decks gives a pre-built deck's. Absent when the server
  // has no card index, and an older server never sends it.
  commander_cards?: MyDeckCommander[];
}

// BotOptions is GET /bot/options: what the Add-bot picker renders.
// `enabled` is false on a server with no bot host at all, in which
// case the lobby hides the control instead of offering a button that
// 503s.
export interface BotOptions {
  tiers: BotTierInfo[];
  decks: BotDeckInfo[];
  enabled: boolean;
  // own_key is present when this person can run a model bot on their
  // own model key (ADR 0182, Settings › AI opponents).
  own_key?: OwnKeyOption;
}

// OwnKeyOption mirrors lobby.ownKeyOption.
export interface OwnKeyOption {
  provider_label: string;
  model: string;
  // games_left is false once the key's games-a-day limit is used up.
  games_left: boolean;
}

// AddBotResponse mirrors lobby.addBotResponse.
export interface AddBotResponse {
  game: GameMeta;
  player_id: string;
  deck_name: string;
  warnings?: ApiViolation[];
  // Same meaning as on UploadDeckResponse: cards in the seated deck
  // whose printed rules the engine will not carry out. Always empty
  // for a curated deck (their coverage is build-tested), so this only
  // ever fills on the raw-decklist path.
  unimplemented?: string[];
}

// UploadDeckResponse mirrors lobby.uploadDeckResponse.
export interface UploadDeckResponse {
  game: GameMeta;
  deck_name: string;
  card_count: number;
  // The pre-built deck that was installed; absent for an uploaded
  // list. Lets the picker confirm the seat is holding the deck the
  // player pressed, rather than inferring it from the name.
  deck_id?: string;
  commanders: string[];
  // ADR 0172 §3: the deck's companion, which seats outside the game
  // rather than in the library. Absent for none.
  companion?: string;
  // ADR 0191 §3: how many sideboard cards the deck seats outside the
  // game (not part of card_count). Absent for none.
  sideboard?: number;
  warnings?: ApiViolation[];
  // Distinct names of the accepted deck's cards that print rules the
  // engine will not carry out. Not an error and not a warning — the
  // deck is legal and the game will run; those cards behave as
  // manual sandbox cards. Told here because deck upload is the best
  // moment there is to say it: once, before the game, instead of
  // once per surprise mid-combat.
  unimplemented?: string[];
  // Set when the deck was seated but not saved to the library: today
  // only the 200-deck cap (ADR 0110 section 6). A player sentence.
  library_note?: string;
}

interface SessionResponse {
  token: string;
  expires_at: string;
  principal: Session["principal"];
  game?: GameMeta;
  player_id?: string;
}

// adminLogin exchanges the shared admin token for a session and
// stores it. Throws LobbyApiError on wrong token.
export async function adminLogin(token: string): Promise<Session> {
  const res = await authFetch("/admin/login", {
    method: "POST",
    body: JSON.stringify({ token }),
  });
  const body = (await res.json()) as SessionResponse;
  const s: Session = {
    token: body.token,
    expiresAt: body.expires_at,
    principal: body.principal,
  };
  setSession(s);
  return s;
}

// listGames returns the active tables. Pass { archived: true } for
// the retired ones — a separate view, not a mixed list, so the
// default lobby never grows without bound as old games pile up.
export async function listGames(opts: { archived?: boolean } = {}): Promise<GameMeta[]> {
  const res = await authFetch(opts.archived ? "/games?archived=1" : "/games", { method: "GET" });
  const body = (await res.json()) as { games: GameMeta[] };
  // Defensive normalisation: a buggy server may emit `players: null`
  // for seat-less games (see lobby.copyMeta regression). Iterating
  // `g.players` then throws mid-render and Svelte silently bails on
  // the subtree — "no games yet" keeps showing. Coercing to [] here
  // means the UI degrades to a visible empty-seats row instead of a
  // vanished list.
  return body.games.map((g) => ({ ...g, players: g.players ?? [] }));
}

// GamePreview mirrors lobby.previewResponse: what an invite holder
// may see before joining. Seats come back scrubbed (no player IDs,
// no Discord identity) and both invite tokens are stripped.
export interface GamePreview {
  game: GameMeta;
  invite: "player" | "spectator";
  max_seats: number;
}

// previewGame is unauthenticated — the invite token is the
// credential — so it uses plain fetch: authFetch would read the
// 401 for a bad invite as an expired session and clear it.
export async function previewGame(id: string, inviteToken: string): Promise<GamePreview> {
  const res = await fetch(`/games/${id}/preview?t=${encodeURIComponent(inviteToken)}`, {
    headers: { Accept: "application/json" },
    credentials: "same-origin",
  });
  if (!res.ok) {
    let message = `${res.status} ${res.statusText}`;
    try {
      const body = (await res.json()) as { error?: string };
      if (body.error) message = body.error;
    } catch {
      // not JSON — keep the status line
    }
    throw new LobbyApiError(res.status, message);
  }
  return (await res.json()) as GamePreview;
}

export async function getGame(id: string): Promise<GameMeta> {
  const res = await authFetch(`/games/${id}`, { method: "GET" });
  return (await res.json()) as GameMeta;
}

// fetchSeatTable reads the table this browser's seat is at, for the
// pages around it (lib/guestSeat.ts): its meta, null when the server has
// no such table, and undefined when it can't say. Plain fetch for the
// reason tableRefusal.ts gives: a 401 here must not sign the tab out.
export async function fetchSeatTable(gameID: string): Promise<GameMeta | null | undefined> {
  const token = currentSession()?.token;
  try {
    const res = await fetch(`/games/${encodeURIComponent(gameID)}`, {
      method: "GET",
      headers: token ? { Authorization: `Bearer ${token}` } : {},
      credentials: "same-origin",
    });
    if (res.status === 404) return null;
    if (!res.ok) return undefined;
    const meta = (await res.json()) as GameMeta;
    return { ...meta, players: meta.players ?? [] };
  } catch {
    return undefined;
  }
}

// CreateGameResponse mirrors lobby.createGameResponse: the new table's
// meta, flattened, and what applying the last setup did when it was
// asked for (ADR 0110 §5 item 2).
export interface CreateGameResponse extends GameMeta {
  setup?: SetupResult;
  // The creator's own seat (#3494): the server sits a signed-in creator
  // down at once, and this is that seat's session. createGame installs it.
  seat?: SessionResponse;
}

// createGame creates a table (POST /games). Any signed-in person may
// (ADR 0110 §5 item 4, owner answer 2): a 409 names their open tables
// when they already have three, and a 429 says they are creating too
// quickly. `setup: "last"` applies their remembered setup to it,
// `voiceRoom` asks for a Discord voice room (ADR 0159 §1), and `lfg`
// posts it to the Discord's #lfg board (ADR 0161 §1), and `results` opts
// it in to a results post when its game ends (ADR 0174 §1), and
// `planechase` makes it a Planechase table (ADR 0216 §1), and `vanguard`
// and `ranks` deal each player a vanguard and a Rank card (ADR 0232), and `casual`
// turns on "Casual: any card" (seam S7-32, #8042), and `format` picks the table's format
// (ADR 0222 §1; Commander is the default and is not sent).
export async function createGame(
  name: string,
  opts: {
    setup?: "last";
    voiceRoom?: boolean;
    lfg?: boolean;
    results?: boolean;
    planechase?: boolean;
    vanguard?: boolean;
    ranks?: boolean;
    // #8521 (ADR 0248): a Two-Headed Giant table, where the server offers it.
    twoHeadedGiant?: boolean;
    // #8523 (ADR 0250): an Emperor table, where the server offers it.
    emperor?: boolean;
    // #8524 (ADR 0252): a Star table, where the server offers it.
    star?: boolean;
    casual?: boolean;
    format?: string;
    // ADR 0222 §3: 3 for a best-of-three, at a format that plays matches.
    bestOf?: number;
  } = {},
): Promise<CreateGameResponse> {
  const body: {
    name: string;
    setup?: string;
    voice_room?: boolean;
    lfg?: boolean;
    results?: boolean;
    planechase?: boolean;
    vanguard?: boolean;
    ranks?: boolean;
    two_headed_giant?: boolean;
    emperor?: boolean;
    star?: boolean;
    casual?: boolean;
    format?: string;
    best_of?: number;
  } = { name };
  if (opts.setup) body.setup = opts.setup;
  if (opts.voiceRoom) body.voice_room = true;
  if (opts.lfg) body.lfg = true;
  if (opts.results) body.results = true;
  if (opts.planechase) body.planechase = true;
  if (opts.vanguard) body.vanguard = true;
  if (opts.ranks) body.ranks = true;
  if (opts.twoHeadedGiant) body.two_headed_giant = true;
  if (opts.emperor) body.emperor = true;
  if (opts.star) body.star = true;
  if (opts.casual) body.casual = true;
  if (opts.format && opts.format !== "commander") body.format = opts.format;
  if (opts.bestOf === 3) body.best_of = 3;
  const res = await authFetch("/games", {
    method: "POST",
    body: JSON.stringify(body),
  });
  const out = (await res.json()) as CreateGameResponse;
  if (out.seat) setSession(sessionFrom(out.seat));
  return out;
}

// fetchNameSuggestion asks for a generated table name (GET
// /games/name-suggestion, #2630), personalised when signed in. The
// create form's dice fills the name box with it.
export async function fetchNameSuggestion(): Promise<string> {
  const res = await authFetch("/games/name-suggestion", { method: "GET" });
  return ((await res.json()) as { name: string }).name;
}

// fetchMySetup reads the caller's remembered table setup (GET
// /me/setup, ADR 0110 §5 item 1). Signed-in only: gate on
// myGames.signedInUserID first, as for the other /me/* reads.
export async function fetchMySetup(): Promise<MySetupResponse> {
  const res = await authFetch("/me/setup");
  return (await res.json()) as MySetupResponse;
}

// applyLastSetup applies the caller's last setup to a lobby table
// (POST /games/{id}/setup): its host, its creator or an admin.
export async function applyLastSetup(gameID: string): Promise<SetupResult & { game: GameMeta }> {
  const res = await authFetch(`/games/${encodeURIComponent(gameID)}/setup`, {
    method: "POST",
    body: JSON.stringify({ from: "last" }),
  });
  return (await res.json()) as SetupResult & { game: GameMeta };
}

// fetchLastDeck reads the deck the signed-in caller last seated (GET
// /me/last-deck, ADR 0110 §5 item 5), or null.
export async function fetchLastDeck(): Promise<LastDeck | null> {
  const res = await authFetch("/me/last-deck");
  const body = (await res.json()) as { last_deck?: LastDeck | null };
  return body.last_deck ?? null;
}

// joinGame is the public invite-link flow: call with the invite
// token and a display name, receive a fresh RolePlayer session bound
// to (gameID, playerID). The session is installed in the session
// store on success so subsequent API calls use it.
export async function joinGame(
  gameID: string,
  inviteToken: string,
  name: string,
): Promise<Session> {
  const res = await authFetch(`/games/${gameID}/join`, {
    method: "POST",
    body: JSON.stringify({ invite_token: inviteToken, name }),
  });
  const s = sessionFrom((await res.json()) as SessionResponse);
  setSession(s);
  return s;
}

// joinByFriendInvite takes a seat by an in-app invite (ADR 0213 §8,
// slice 5): `via: "friend"` in place of an invite token, so a signed-in
// person only. Installed like joinGame's session.
export async function joinByFriendInvite(gameID: string): Promise<Session> {
  const res = await authFetch(`/games/${encodeURIComponent(gameID)}/join`, {
    method: "POST",
    body: JSON.stringify({ via: "friend" }),
  });
  const s = sessionFrom((await res.json()) as SessionResponse);
  setSession(s);
  return s;
}

// watchByFriendInvite is the same for watching: a spectator grant.
export async function watchByFriendInvite(gameID: string): Promise<Session> {
  const res = await authFetch(`/games/${encodeURIComponent(gameID)}/spectate`, {
    method: "POST",
    body: JSON.stringify({ via: "friend" }),
  });
  const s = sessionFrom((await res.json()) as SessionResponse);
  setSession(s);
  return s;
}

// claimScheduledSeat takes a held seat at a scheduled table (POST
// /scheduled/{id}/claim, ADR 0215 §3): the hold is the credential, so
// no invite token. The answer is a seat session, as joinGame's is, and
// it is installed the same way.
export async function claimScheduledSeat(planID: string): Promise<Session> {
  const res = await authFetch(`/scheduled/${encodeURIComponent(planID)}/claim`, {
    method: "POST",
  });
  const s = sessionFrom((await res.json()) as SessionResponse);
  setSession(s);
  return s;
}

// sessionFrom is the Session a SessionResponse describes.
function sessionFrom(body: SessionResponse): Session {
  return {
    token: body.token,
    expiresAt: body.expires_at,
    principal: body.principal,
    playerID: body.player_id,
    gameID: body.game?.id,
  };
}

// createPracticeTable opens the tutorial's practice table (POST
// /games/practice, ADR 0076 §2.2) and returns its seat's session.
// Unlike joinGame it does NOT install the session: lib/practiceTable.ts
// does, after it has recorded the session and settings to put back.
//
// `guest` is a visitor with no session (ADR 0156 §2): POST
// /games/practice/guest mints a guest seat and opens the same table in
// one step, and answers exactly as POST /games/practice does.
export async function createPracticeTable(opts: { guest?: boolean } = {}): Promise<Session> {
  const path = opts.guest ? "/games/practice/guest" : "/games/practice";
  const res = await authFetch(path, { method: "POST" });
  const body = (await res.json()) as SessionResponse;
  return {
    token: body.token,
    expiresAt: body.expires_at,
    principal: body.principal,
    playerID: body.player_id,
    gameID: body.game?.id,
  };
}

// leavePracticeTable abandons a practice table and has the server put
// the session cookie back to `restoreToken` (or clear it when that is
// empty): POST /games/{id}/practice/leave. Both tokens ride the body,
// so it works whatever the cookie holds at the time.
//
// Plain fetch, not authFetch: authFetch would attach whichever session
// is live, and read a 401 as "sign this tab out". `keepalive` lets the
// request outlive the page, which is how a closed tab still leaves.
// Never throws — leaving is best-effort, and the server reaps a table
// nobody left.
export async function leavePracticeTable(
  gameID: string,
  practiceToken: string,
  restoreToken: string,
  opts: { keepalive?: boolean } = {},
): Promise<void> {
  try {
    await fetch(`/games/${encodeURIComponent(gameID)}/practice/leave`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      credentials: "same-origin",
      keepalive: opts.keepalive === true,
      body: JSON.stringify({ practice_token: practiceToken, restore_token: restoreToken }),
    });
  } catch {
    // Best-effort; see above.
  }
}

// joinByCode is the login-page flow: the caller holds an invite code
// but no game id, so the server resolves the table from the code
// itself (POST /join). When a Discord identity session is installed,
// authFetch attaches it and the seat takes its name and avatar from
// Discord; `name` is only needed on the manual path, where there is
// no identity to read them from.
export async function joinByCode(inviteToken: string, name = ""): Promise<Session> {
  const res = await authFetch("/join", {
    method: "POST",
    body: JSON.stringify({ invite_token: inviteToken, name }),
  });
  const body = (await res.json()) as SessionResponse;
  const s: Session = {
    token: body.token,
    expiresAt: body.expires_at,
    principal: body.principal,
    playerID: body.player_id,
    gameID: body.game?.id,
  };
  setSession(s);
  return s;
}

// spectateGame is the read-only counterpart to joinGame: posts the
// per-game spectator invite, receives a RoleSpectator session bound
// to the game (no player_id). The session is installed in the
// session store; the Game route uses session.principal.role to hide
// action affordances. Added in S11.
export async function spectateGame(
  gameID: string,
  inviteToken: string,
  name: string,
): Promise<Session> {
  const res = await authFetch(`/games/${gameID}/spectate`, {
    method: "POST",
    body: JSON.stringify({ invite_token: inviteToken, name }),
  });
  const body = (await res.json()) as SessionResponse;
  const s: Session = {
    token: body.token,
    expiresAt: body.expires_at,
    principal: body.principal,
    playerID: body.player_id,
    gameID: body.game?.id,
  };
  setSession(s);
  return s;
}

// archiveGame retires a table (admin only): it leaves the lobby
// listing, its bots stop, and anyone still connected is dropped —
// but nothing on disk is removed and unarchiveGame is the undo.
export async function archiveGame(id: string): Promise<GameMeta> {
  const res = await authFetch(`/games/${id}/archive`, { method: "POST" });
  return (await res.json()) as GameMeta;
}

// unarchiveGame returns a retired table to the listing, restarting
// its bot runners if it was mid-game.
export async function unarchiveGame(id: string): Promise<GameMeta> {
  const res = await authFetch(`/games/${id}/archive`, { method: "DELETE" });
  return (await res.json()) as GameMeta;
}

// deleteGame destroys a table (admin only) — the lobby entry, the
// engine snapshot, the restore point AND the replay JSONL. There is
// no undo; archiveGame is the reversible one. 204, no body.
export async function deleteGame(id: string): Promise<void> {
  await authFetch(`/games/${id}`, { method: "DELETE" });
}

// ReclaimTicket mirrors lobby.reclaimTicketResponse. `ticket` is a
// bearer credential for one player's seat: anyone holding it can
// play as that player until it is redeemed or expires. Show the
// expiry next to the link so whoever hands it out knows exactly what
// they just gave away.
export interface ReclaimTicket {
  ticket: string;
  game_id: string;
  player_id: string;
  seat: number;
  player_name: string;
  expires_at: string;
  ttl_seconds: number;
  single_use: boolean;
}

// mintSeatReclaim asks the server for a one-shot link that puts a
// disconnected player back in their own seat. Admin only — the
// server enforces it; this just fails loudly if called otherwise.
export async function mintSeatReclaim(gameID: string, playerID: string): Promise<ReclaimTicket> {
  const res = await authFetch(`/games/${gameID}/seats/${playerID}/reclaim`, { method: "POST" });
  return (await res.json()) as ReclaimTicket;
}

// redeemSeatReclaim is the public half, called by the Reclaim route
// when a player follows the link. Plain fetch rather than authFetch
// for the same reason previewGame uses one: the caller has no
// session (that is the whole problem), and a 401 here means "bad
// ticket", not "your session expired".
export async function redeemSeatReclaim(gameID: string, ticket: string): Promise<Session> {
  // Sets the cookie: wait out a renewal in flight (session.ts).
  await sessionSettled();
  const res = await fetch(`/games/${gameID}/reclaim`, {
    method: "POST",
    headers: { "Content-Type": "application/json", Accept: "application/json" },
    credentials: "same-origin",
    body: JSON.stringify({ ticket }),
  });
  if (!res.ok) {
    let message = `${res.status} ${res.statusText}`;
    try {
      const body = (await res.json()) as { error?: string };
      if (body.error) message = body.error;
    } catch {
      // not JSON — keep the status line
    }
    throw new LobbyApiError(res.status, message);
  }
  const body = (await res.json()) as SessionResponse;
  const s: Session = {
    token: body.token,
    expiresAt: body.expires_at,
    principal: body.principal,
    playerID: body.player_id,
    gameID: body.game?.id,
  };
  setSession(s);
  return s;
}

// RotateInviteResponse mirrors lobby.rotateInviteResponse. `token` is
// the new plaintext, handed back once — the same rule `createGame`
// and `mintSeatReclaim` follow. There is no way to see the OLD token
// again; it stops working the moment this call returns.
export interface RotateInviteResponse {
  kind: "player" | "spectator";
  token: string;
}

// rotateInvite (the game's creator or the admin — #1098) revokes a
// game's current invite of one kind and mints its replacement. Use
// when the link that was already shared is lost — most often because the
// process that could still show it in plaintext has restarted (ADR
// 0051 decision 4) — or when it should simply stop working. The old
// link of that kind is dead as soon as this resolves.
export async function rotateInvite(
  gameID: string,
  kind: "player" | "spectator",
): Promise<RotateInviteResponse> {
  const res = await authFetch(`/games/${gameID}/invites/rotate`, {
    method: "POST",
    body: JSON.stringify({ kind }),
  });
  return (await res.json()) as RotateInviteResponse;
}

export async function startGame(id: string): Promise<GameMeta> {
  const res = await authFetch(`/games/${id}/start`, { method: "POST" });
  return (await res.json()) as GameMeta;
}

// fetchBotOptions reads the tier + curated-deck catalog for the
// Add-bot picker. Game-independent: the same answer for every table,
// so the lobby fetches it once on mount. Added in S31.
export async function fetchBotOptions(): Promise<BotOptions> {
  const res = await authFetch("/bot/options");
  return (await res.json()) as BotOptions;
}

// addBotSeat seats a bot at an unstarted table. Allowed for any
// player already seated there, and for admin — bots take real seats,
// so a seated human can add at most three. Added in S31.
export async function addBotSeat(
  gameID: string,
  body: {
    tier: string;
    deck?: string;
    name?: string;
    format?: string;
    source?: string;
    // ADR 0182: run the seat on the caller's own model key, asking for
    // `model` (empty: the key's own).
    own_key?: boolean;
    model?: string;
  },
): Promise<AddBotResponse> {
  const res = await authFetch(`/games/${gameID}/seats/bot`, {
    method: "POST",
    body: JSON.stringify(body),
  });
  return (await res.json()) as AddBotResponse;
}

// removeBotSeat unseats a bot while the table is still in the lobby.
// Only bot seats can be removed this way. Added in S31.
export async function removeBotSeat(gameID: string, playerID: string): Promise<GameMeta> {
  const res = await authFetch(`/games/${gameID}/seats/bot/${playerID}`, { method: "DELETE" });
  return (await res.json()) as GameMeta;
}

// swapSeats exchanges two seats of an unstarted table (POST
// /games/{id}/seats/swap, #8521). The host, the creator or an admin may.
// A Two-Headed Giant table's teams are the first two seats and the last
// two (ADR 0248), so this is how a player, or a bot, changes team.
export async function swapSeats(gameID: string, a: string, b: string): Promise<GameMeta> {
  const res = await authFetch(`/games/${gameID}/seats/swap`, {
    method: "POST",
    body: JSON.stringify({ a, b }),
  });
  return (await res.json()) as GameMeta;
}

// removeSeat takes a human or agent seat off a table (#2785, #3093).
// On an unstarted table the server lets the table host, the game's
// creator or an admin do it. On a started game only an admin may, and
// it concedes the seat out of the game (CR 800.4a); the host and the
// creator are answered 409. An ended game (409), a bot (422), and the
// host's seat when someone else asks (422) are refused. The seat's
// session stops working and its sockets close; the invite is untouched.
// Any seat may remove itself on an unstarted table, the host's included
// (#3494, #9528); the answer then carries a signed-in person's next session.
//
// With `block: true` (#2984) the same call also blocks the removed seat
// from taking a seat at THIS table again: the account, for a signed-in
// person; the folded name, for a guest. A guest who types another name
// gets past it, so the control says to mint a new invite too.
export async function removeSeat(
  gameID: string,
  playerID: string,
  opts: { block?: boolean } = {},
): Promise<GameMeta> {
  const before = currentSession();
  const q = opts.block ? "?block=true" : "";
  const res = await authFetch(`/games/${gameID}/seats/${playerID}${q}`, { method: "DELETE" });
  const out = (await res.json()) as GameMeta & { session?: SessionResponse };
  // Leaving your own seat (#3494): its session ends with it, and a
  // signed-in person gets their sign-in back to carry on with.
  if (out.session) setSession(sessionFrom(out.session));
  // A guest has none to carry on with. They left, so the next request must
  // not find the dead seat and say they were removed.
  else if (isOwnSeatSession(before, gameID, playerID)) dropDeadSession(before);
  return out;
}

function isOwnSeatSession(s: Session | null, gameID: string, playerID: string): boolean {
  return s?.gameID === gameID && s.playerID === playerID;
}

// ADR 0177: the table moves on without a player who has been offline
// for its away time. The host (or, while the host is gone too, any
// present player; the admin always) answers for the seat: a bot plays
// it, it is conceded for them, or the table keeps waiting. A seat that
// is no longer movable (it came back, or someone answered first) is a
// 409. Returns the table as it now stands.
export async function answerAwaySeat(
  gameID: string,
  playerID: string,
  action: "stand_in" | "concede" | "wait",
): Promise<GameMeta> {
  const res = await authFetch(
    `/games/${encodeURIComponent(gameID)}/seats/${encodeURIComponent(playerID)}/away`,
    { method: "POST", body: JSON.stringify({ action }) },
  );
  return (await res.json()) as GameMeta;
}

// takeBackSeat gives the caller's own seat back from the bot that has
// been playing it while they were away (ADR 0177 §6).
export async function takeBackSeat(gameID: string): Promise<GameMeta> {
  const res = await authFetch(`/games/${encodeURIComponent(gameID)}/seats/me/take-back`, {
    method: "POST",
  });
  return (await res.json()) as GameMeta;
}

// reportPlayer files a report against another seat at the table (#2984),
// or, with kind "spectator", against a spectator watching it (#3113: the
// id is the one GET /games/{id}/spectators gave). A seat at that table
// only; one report per five minutes, burst of three (429 past it).
// Nobody is told who reported. Returns the report id.
export async function reportPlayer(
  gameID: string,
  targetID: string,
  reason: string,
  kind: "seat" | "spectator" = "seat",
): Promise<{ id: string }> {
  const target = kind === "spectator" ? { spectator_id: targetID } : { player_id: targetID };
  const res = await authFetch(`/games/${gameID}/reports`, {
    method: "POST",
    body: JSON.stringify({ ...target, reason }),
  });
  return (await res.json()) as { id: string };
}

// One line of a table's block list (#3113). The label is an account's
// display name or a guest's folded name; the server never sends a
// Discord id.
export interface BlockEntry {
  id: string;
  label: string;
  /** "account" holds against the account; "guest" holds against the name only. */
  kind: "account" | "guest";
  /** Unix milliseconds */
  created_at: number;
}

// fetchBlocks lists who a table has blocked: the host, the creator and an
// admin on a table that has not started, an admin alone on any other
// (403 otherwise, 409 for the host on a started table).
export async function fetchBlocks(gameID: string): Promise<BlockEntry[]> {
  const res = await authFetch(`/games/${gameID}/blocks`, { method: "GET" });
  return ((await res.json()) as { blocks: BlockEntry[] }).blocks;
}

// unblock lifts one block, with the same authority as the list. Returns
// the list as it now stands.
export async function unblock(gameID: string, blockID: string): Promise<BlockEntry[]> {
  const res = await authFetch(`/games/${gameID}/blocks/${encodeURIComponent(blockID)}`, {
    method: "DELETE",
  });
  return ((await res.json()) as { blocks: BlockEntry[] }).blocks;
}

// A spectator with a socket open at the table (#3113). The id is the
// session's, random, and good only for the report and remove routes.
export interface SpectatorLine {
  id: string;
  name: string;
  signed_in?: boolean;
  /** Unix milliseconds */
  since: number;
}

// fetchSpectators lists who is watching the table, for a seat there or
// anyone who manages it.
export async function fetchSpectators(gameID: string): Promise<SpectatorLine[]> {
  const res = await authFetch(`/games/${gameID}/spectators`, { method: "GET" });
  return ((await res.json()) as { spectators: SpectatorLine[] }).spectators;
}

// removeSpectator takes a spectator off the table: their session stops
// working and their socket closes. The host, the creator or an admin, in
// ANY game state (a spectator is not in the game). With `block: true` it
// also blocks them from the table; `blocked` in the answer is false for a
// guest who gave no name, who has nothing a block can hold.
export async function removeSpectator(
  gameID: string,
  spectatorID: string,
  opts: { block?: boolean } = {},
): Promise<{ blocked: boolean; spectators: SpectatorLine[] }> {
  const q = opts.block ? "?block=true" : "";
  const res = await authFetch(`/games/${gameID}/spectators/${spectatorID}${q}`, {
    method: "DELETE",
  });
  return (await res.json()) as { blocked: boolean; spectators: SpectatorLine[] };
}

// fetchAdminReports lists the player reports, newest first. Admin only.
export async function fetchAdminReports(): Promise<AdminReportsResponse> {
  const res = await authFetch("/admin/reports", { method: "GET" });
  return (await res.json()) as AdminReportsResponse;
}

// fetchAdminStats reads the game statistics overview (ADR 0165 §8). Admin only.
export async function fetchAdminStats(): Promise<AdminStatsResponse> {
  const res = await authFetch("/admin/stats", { method: "GET" });
  return (await res.json()) as AdminStatsResponse;
}

// dismissAdminReport removes one report. Admin only.
export async function dismissAdminReport(id: string): Promise<void> {
  await authFetch(`/admin/reports/${encodeURIComponent(id)}`, { method: "DELETE" });
}

// replayURL returns an authenticated download URL for a game's
// replay JSONL. Ships the session token as ?token= because browser
// downloads can't set Authorization headers. Consumed by the lobby
// "download replay" link via a plain <a href>. Added in S11.
export function replayURL(gameID: string): string | null {
  const s = currentSession();
  if (!s?.token) return null;
  return `/games/${gameID}/replay?token=${encodeURIComponent(s.token)}`;
}

// uploadDeck ships a decklist (plain text or Moxfield JSON) to the
// server for parse + validate + install. Format can be omitted — the
// server auto-detects by checking the first non-whitespace byte for
// '{' (Moxfield) vs anything else (text).
//
// On validation failure (422), authFetch throws a LobbyApiError whose
// `.violations` carries the full structured list (one per offending
// card) and `.warnings` carries non-fatal advisories (e.g. sideboard
// ignored). Callers that want to highlight individual rows should
// read `.violations`; the plain `.message` is the human-readable
// summary.
export async function uploadDeck(
  gameID: string,
  playerID: string,
  source: string,
  format?: "text" | "moxfield",
): Promise<UploadDeckResponse> {
  const res = await authFetch(`/games/${gameID}/decks`, {
    method: "POST",
    body: JSON.stringify({ player_id: playerID, source, format }),
  });
  return (await res.json()) as UploadDeckResponse;
}

// fetchPrebuiltDecks reads the pre-built deck catalog and each deck's
// engine-coverage profile (GET /decks). Game-independent — the same
// answer for every table — so callers fetch it once on mount.
//
// authFetch, not plain fetch: the route is session-gated, unlike the
// public /catalog. A logged-out caller gets a 401 and the picker
// simply does not render, which is correct — there is no seat to
// install a deck into.
export async function fetchPrebuiltDecks(): Promise<PrebuiltDecksResponse> {
  const res = await authFetch("/decks");
  return (await res.json()) as PrebuiltDecksResponse;
}

// installPrebuiltDeck seats the caller with one of the pre-built
// decks. Same route, same response and the same 422-with-violations
// failure shape as uploadDeck, because it IS uploadDeck — the server
// expands the deck ID to that deck's decklist text and runs the one
// parse -> resolve -> validate -> install pipeline. There is
// deliberately no second install path.
export async function installPrebuiltDeck(
  gameID: string,
  playerID: string,
  deckID: string,
): Promise<UploadDeckResponse> {
  const res = await authFetch(`/games/${gameID}/decks`, {
    method: "POST",
    body: JSON.stringify({ player_id: playerID, deck: deckID }),
  });
  return (await res.json()) as UploadDeckResponse;
}

// fetchMyDecks reads the signed-in caller's deck library (ADR 0051
// decision 7, S34 sub-PR 5, GET /me/decks). 401s for anyone without a
// user_id (a guest, an admin, or — on a deployment with no database —
// everyone); callers should gate on myDecks.isSignedIn(principal.
// user_id) before calling this rather than relying on the 401 alone,
// since a picker that flashes and then disappears reads as broken.
export async function fetchMyDecks(): Promise<MyDecksResponse> {
  const res = await authFetch("/me/decks");
  return (await res.json()) as MyDecksResponse;
}

export interface CardPrinting {
  id: string;
  name: string;
  flavor_name?: string;
  set: string;
  collector_number: string;
}

export interface DeckPrintingRow {
  entry: number;
  name: string;
  count: number;
  board: string;
  printing_id: string;
  set: string;
  collector_number: string;
}

export interface DeckPrintings {
  revision: string;
  cards: DeckPrintingRow[];
}

export async function fetchDeckPrintings(id: string): Promise<DeckPrintings> {
  return (await authFetch(`/me/decks/${encodeURIComponent(id)}/printings`)).json();
}

export async function fetchCardPrintings(id: string): Promise<CardPrinting[]> {
  const res = await authFetch(`/cards/${encodeURIComponent(id)}/printings`);
  return (await res.json()).printings;
}

export async function saveDeckPrintings(
  id: string,
  revision: string,
  choices: { entry: number; printing_id: string }[],
): Promise<MyDeckInfo> {
  const res = await authFetch(`/me/decks/${encodeURIComponent(id)}/printings`, {
    method: "PUT",
    body: JSON.stringify({ revision, choices }),
  });
  return res.json();
}

// fetchMyStats reads the signed-in caller's own game statistics (ADR
// 0165 §7, GET /me/stats). A guest or an admin gets a 403 whose message
// the page shows.
export async function fetchMyStats(): Promise<MyStats> {
  const res = await authFetch("/me/stats");
  return (await res.json()) as MyStats;
}

// fetchGameCards reads the commanders and cards a finished game's
// opponents cast (GET /me/games/{id}/cards, ADR 0179 §7). A game that is
// still running is a 409 and a game the caller did not sit at a 403.
export async function fetchGameCards(gameID: string): Promise<GameCards> {
  const res = await authFetch(`/me/games/${encodeURIComponent(gameID)}/cards`);
  return (await res.json()) as GameCards;
}

// renameMyDeck renames a saved deck (PATCH /me/decks/{id}). A name the
// caller already uses is a 409 whose message the page shows as is.
export async function renameMyDeck(id: string, name: string): Promise<MyDeckInfo> {
  const res = await authFetch(`/me/decks/${encodeURIComponent(id)}`, {
    method: "PATCH",
    body: JSON.stringify({ name }),
  });
  return (await res.json()) as MyDeckInfo;
}

// deleteMyDeck removes a saved deck (DELETE /me/decks/{id}); seats that
// pointed at it lose the link and keep their deck name.
export async function deleteMyDeck(id: string): Promise<void> {
  await authFetch(`/me/decks/${encodeURIComponent(id)}`, { method: "DELETE" });
}

// saveMyDeck saves a checked deck to the caller's library (POST
// /me/decks, ADR 0112 §3 item 4): the same `{url}` or `{text}` the
// check was made with, and the name from the page's field. 201 is a new
// deck and 200 a replaced one; the body says which. A refusal throws a
// LobbyApiError whose message the page shows as is: the 409 when the
// library is full (code "library_full"), the 429 when the fetch limit
// is spent, a fetch failure with its Moxfield `paste_list` hint.
//
// The check itself never calls this (owner answer 2): saving is always
// the explicit button.
export async function saveMyDeck(req: DeckCheckRequest, name: string): Promise<SaveDeckResponse> {
  const n = name.trim();
  const res = await authFetch("/me/decks", {
    method: "POST",
    body: JSON.stringify(n ? { ...req, name: n } : req),
  });
  return (await res.json()) as SaveDeckResponse;
}

// previewDeckUpdate asks what updating a saved deck would change (POST
// /me/decks/{id}/update, #2036): from its own link, a new link or a pasted
// list. It writes nothing; the answer carries the diff, the new coverage
// and the preview_id confirmDeckUpdate commits. A refusal throws a
// LobbyApiError whose message the sheet shows as is; its `body.hint` is
// "paste_list" for a Moxfield link the server cannot fetch.
export async function previewDeckUpdate(
  id: string,
  input: DeckUpdateInput,
): Promise<DeckUpdatePreview> {
  const res = await authFetch(`/me/decks/${encodeURIComponent(id)}/update`, {
    method: "POST",
    body: JSON.stringify(input),
  });
  return (await res.json()) as DeckUpdatePreview;
}

// confirmDeckUpdate commits a previewed update (POST
// /me/decks/{id}/update/confirm). requestMissing also files or extends the
// deck request for the cards the deck's earlier request did not list; the
// request's outcome rides the answer and never undoes the update. A 410
// means the preview expired or was used: preview again.
export async function confirmDeckUpdate(
  id: string,
  previewId: string,
  requestMissing: boolean,
): Promise<DeckUpdateConfirm> {
  const res = await authFetch(`/me/decks/${encodeURIComponent(id)}/update/confirm`, {
    method: "POST",
    body: JSON.stringify({ preview_id: previewId, request_missing: requestMissing }),
  });
  return (await res.json()) as DeckUpdateConfirm;
}

// fetchMyDeckCoverage reads one saved deck's full ADR 0095 report.
export async function fetchMyDeckCoverage(id: string): Promise<CoverageReport> {
  const res = await authFetch(`/me/decks/${encodeURIComponent(id)}/coverage`);
  return (await res.json()) as CoverageReport;
}

// AccountSettings mirrors lobby.settingsResponse: the signed-in
// person's account copy of their per-person settings (ADR 0110 §4).
// revision 0 means there is no copy yet, and then nothing else is set.
export interface AccountSettings {
  version?: number;
  revision: number;
  settings?: Record<string, unknown>;
  updated_at?: number;
}

// fetchAccountSettings is GET /me/settings. A 403 (a guest, the admin
// token, a server with no database) means "keep settings in this
// browser"; settingsSync.ts reads it that way.
export async function fetchAccountSettings(): Promise<AccountSettings> {
  const res = await authFetch("/me/settings", { cache: "no-store" });
  return (await res.json()) as AccountSettings;
}

// putAccountSettings is PUT /me/settings with If-Match: revision. A
// 412 or 409 rejects with a LobbyApiError whose `body` is the account's
// current copy. `keepalive` lets a pagehide flush outlive the page.
export async function putAccountSettings(
  revision: number,
  version: number,
  body: Record<string, unknown>,
  opts: { keepalive?: boolean } = {},
): Promise<AccountSettings> {
  const res = await authFetch("/me/settings", {
    method: "PUT",
    headers: { "If-Match": String(revision) },
    body: JSON.stringify({ version, settings: body }),
    keepalive: opts.keepalive === true,
  });
  return (await res.json()) as AccountSettings;
}

// The saved-playmats wire (ADR 0128 §11), mirroring lobby.playmatResponse.
// A person keeps up to three playmats in slots 1 to 3 and shows at most
// one; "none" is allowed. Each image is a same-origin /playmats/<uuid>
// path: load it through playmatSrc().

/** A rectangle in a stored image's own pixels. */
export interface PlaymatCrop {
  x: number;
  y: number;
  width: number;
  height: number;
}

/**
 * What "fit to best size" would do to a stored image: keep `crop`
 * (centred by default) and scale it down to target_width x target_height.
 * The server never enlarges, so `smaller` is true when the image is too
 * small to reach the ideal size and the result may look soft.
 */
export interface PlaymatSuggestion {
  target_width: number;
  target_height: number;
  crop: PlaymatCrop;
  smaller: boolean;
}

export interface PlaymatSlot {
  slot: number;
  url: string;
  width: number;
  height: number;
  /** True when the image needs no fitting (the right shape and big enough). */
  fits: boolean;
  /** Present only when a fit would change something (the shape is off). */
  suggestion?: PlaymatSuggestion;
}

export interface MyPlaymats {
  /** False when the server has nowhere to store one; the section is hidden. */
  enabled: boolean;
  max_slots?: number;
  /** The size the server fits to, for the prompt's text. */
  ideal_width?: number;
  ideal_height?: number;
  /** The occupied slots, in slot order. Absent for none. */
  slots?: PlaymatSlot[];
  /** The slot the table shows. Absent when none is. */
  active?: number;
  /** The slot an upload, link or fit just wrote. */
  slot?: number;
  /** The owner-set darkness over every one of their mats, in percent. */
  wash?: number;
}

// The wash's range and default, the server's (internal/playmat).
export const PLAYMAT_MIN_WASH = 30;
export const PLAYMAT_MAX_WASH = 90;
export const PLAYMAT_DEFAULT_WASH = 58;

/** How many playmats an account keeps when the server does not say. */
export const PLAYMAT_SLOTS = 3;

// setMyPlaymatWash is PATCH /me/playmats: the owner-set wash, one per
// account, which every player at the table sees. It may be set before
// any image is saved.
export async function setMyPlaymatWash(wash: number): Promise<MyPlaymats> {
  const res = await authFetch("/me/playmats", { method: "PATCH", body: JSON.stringify({ wash }) });
  return (await res.json()) as MyPlaymats;
}

// fetchMyPlaymats is GET /me/playmats. A 403 (a guest, the admin token, a
// server with no database) rejects with a LobbyApiError(403), which the
// Settings section reads as "no playmats for you" and hides itself.
export async function fetchMyPlaymats(): Promise<MyPlaymats> {
  const res = await authFetch("/me/playmats", { cache: "no-store" });
  return (await res.json()) as MyPlaymats;
}

// uploadMyPlaymat is PUT /me/playmats/{slot}, a multipart upload. The
// server decodes the bytes and stores its own re-encoded JPEG; the file's
// type and name are not what it goes by. A refusal rejects with the
// server's message (not an image, too large, too many pixels) for the
// form to show.
export async function uploadMyPlaymat(slot: number, file: Blob): Promise<MyPlaymats> {
  const body = new FormData();
  body.append("file", file);
  const res = await authFetch(`/me/playmats/${slot}`, { method: "PUT", body });
  return (await res.json()) as MyPlaymats;
}

// linkMyPlaymat is POST /me/playmats/{slot}/link: the SERVER fetches the
// https URL once and stores the image like an upload. The link is never
// kept and never reaches another player's browser.
export async function linkMyPlaymat(slot: number, url: string): Promise<MyPlaymats> {
  const res = await authFetch(`/me/playmats/${slot}/link`, {
    method: "POST",
    body: JSON.stringify({ url }),
  });
  return (await res.json()) as MyPlaymats;
}

// fitMyPlaymat is POST /me/playmats/{slot}/fit: crop the stored image to
// the ideal shape with its top-left corner at (x, y) of the image, and
// scale it down to the ideal size. The server validates the rectangle.
export async function fitMyPlaymat(slot: number, x: number, y: number): Promise<MyPlaymats> {
  const res = await authFetch(`/me/playmats/${slot}/fit`, {
    method: "POST",
    body: JSON.stringify({ x, y }),
  });
  return (await res.json()) as MyPlaymats;
}

// removeMyPlaymat is DELETE /me/playmats/{slot}. Removing an empty slot
// succeeds. Removing the active one leaves none showing.
export async function removeMyPlaymat(slot: number): Promise<MyPlaymats> {
  const res = await authFetch(`/me/playmats/${slot}`, { method: "DELETE" });
  return (await res.json()) as MyPlaymats;
}

// activateMyPlaymat is PUT /me/playmats/active: which saved playmat the
// table shows, or null to show none. It never touches an image.
export async function activateMyPlaymat(slot: number | null): Promise<MyPlaymats> {
  const res = await authFetch("/me/playmats/active", {
    method: "PUT",
    body: JSON.stringify({ slot }),
  });
  return (await res.json()) as MyPlaymats;
}

// removeUserPlaymat is the admin's removal of one saved playmat (ADR
// 0128 §11, ADR 0124 amendment): DELETE /admin/users/{id}/playmats/{slot}.
// Removing an empty slot succeeds, so a second click is harmless.
export async function removeUserPlaymat(id: string, slot: number): Promise<void> {
  await authFetch(`/admin/users/${encodeURIComponent(id)}/playmats/${slot}`, { method: "DELETE" });
}

// seatLibraryDeck installs a deck already in the caller's library
// (POST /games/{id}/decks/{deck_id}) without re-pasting it. No body:
// unlike uploadDeck/installPrebuiltDeck, a player session already
// names exactly one seat, so there is no player_id to send. Same
// response shape and the same 422-with-violations failure shape as
// uploadDeck — the stored decklist is re-parsed and re-validated
// against the current catalog at seat time, so a card that stopped
// resolving since it was saved surfaces exactly like an upload would.
export async function seatLibraryDeck(gameID: string, deckID: string): Promise<UploadDeckResponse> {
  const res = await authFetch(`/games/${gameID}/decks/${encodeURIComponent(deckID)}`, {
    method: "POST",
  });
  return (await res.json()) as UploadDeckResponse;
}

// avatarURL builds the cached-Discord-avatar URL for a (discord_id,
// avatar_hash) pair. Returns null when either value is missing so
// callers can use it as a render gate:
//   const url = avatarURL(seat.discord_id, seat.discord_avatar_hash);
//   {#if url}<img src={url}>{/if}
// The endpoint is session-gated and <img> tags can't set an
// Authorization header, so the token rides as ?token= (same pattern
// as replayURL) — the session cookie alone isn't reliable (Secure-
// flag mismatches, cleared cookies with a live localStorage session).
// The /avatars handler 503s when the disk cache is unconfigured;
// callers that care should treat a 503 as "fall back to initials".
export function avatarURL(discordID?: string, avatarHash?: string): string | null {
  if (!discordID || !avatarHash) return null;
  const base = `/avatars/${encodeURIComponent(discordID)}/${encodeURIComponent(avatarHash)}.png`;
  const token = currentSession()?.token;
  return token ? `${base}?token=${encodeURIComponent(token)}` : base;
}

// discordAuthEnabled probes /auth/discord/config and reports whether
// the server has the Discord OAuth three-tuple configured. Used by
// Join.svelte to decide whether to render the "Sign in with Discord"
// button. A 503 / network failure → false; the manual-name fallback
// is always safe, so a down probe shouldn't block the join flow.
export async function discordAuthEnabled(): Promise<boolean> {
  try {
    const res = await fetch("/auth/discord/config", {
      method: "GET",
      credentials: "same-origin",
    });
    if (!res.ok) return false;
    const body = (await res.json()) as { enabled?: boolean };
    return body.enabled === true;
  } catch {
    return false;
  }
}

// discordLoginHref is the login-page entry into the OAuth flow. No
// game, no invite: the server mints an identity-only session and
// bounces back to #/oauth-complete with no game in the fragment.
//
// A plain href rather than a fetch, for the same reason as the Join
// page's variant — the server answers with a 302 to Discord, and
// only a real navigation lands the user on the consent screen.
//
// The server sends Discord prompt=none (ADR 0110 §2), so a repeat
// sign-in skips Discord's screen and silently uses whichever Discord
// account the browser is signed in to. `consent` asks for the screen
// instead: "Sign in with a different Discord account", since Discord's
// consent screen has its own account switcher.
export function discordLoginHref(opts: { consent?: boolean } = {}): string {
  return opts.consent ? "/auth/discord/start?prompt=consent" : "/auth/discord/start";
}

// discordLinkHref starts the link round-trip for a seated player (GET
// /auth/discord/link, S34 sub-PR 4): Discord's consent screen (always:
// the server sends prompt=consent for a link, ADR 0110 §2), then back
// to the same seat, now carrying the account. A navigation, like the
// other two, and it relies on the session COOKIE — the server binds the
// round-trip to the browser whose cookie holds the seat. `game` is the
// table this page is showing; the server refuses the link if the
// cookie's seat is at a different one.
export function discordLinkHref(gameID: string): string {
  return `/auth/discord/link?game=${encodeURIComponent(gameID)}`;
}

// fetchMyGames is GET /me/games: every seat the signed-in person holds,
// newest first. A 401 (a guest or admin session) clears the session via
// authFetch, which is right: the page is only linked for signed-in
// users, so reaching it otherwise means the session went stale.
export async function fetchMyGames(): Promise<MyGame[]> {
  const res = await authFetch("/me/games");
  const body = (await res.json()) as { games?: MyGame[] };
  return body.games ?? [];
}

// rejoinMyGame trades the signed-in session for a player session on the
// caller's own seat at an open table (POST /me/games/{id}/session, ADR
// 0051 decision 3) and installs it. `path` is the game's `rejoin` field
// from GET /me/games; the server's route is authoritative, so the client
// follows it rather than rebuilding it.
export async function rejoinMyGame(path: string): Promise<Session> {
  const res = await authFetch(path, { method: "POST" });
  const body = (await res.json()) as SessionResponse;
  const s: Session = {
    token: body.token,
    expiresAt: body.expires_at,
    principal: body.principal,
    playerID: body.player_id,
    gameID: body.game?.id,
  };
  setSession(s);
  return s;
}

// rejoinTable is rejoinMyGame for a table known only by its id.
export function rejoinTable(gameID: string): Promise<Session> {
  return rejoinMyGame(`/me/games/${encodeURIComponent(gameID)}/session`);
}

// Rematch (#3285, ADR 0164). The caller is a seat at the finished table.
// Offering (the host) and accepting (anyone else) answer with a session
// for the caller's seat at the NEW table, installed here as a join's is;
// the caller then goes to `gameID`. Leaving answers 204.
async function rematchSession(path: string): Promise<Session> {
  const res = await authFetch(path, { method: "POST" });
  const body = (await res.json()) as SessionResponse;
  const s: Session = {
    token: body.token,
    expiresAt: body.expires_at,
    principal: body.principal,
    playerID: body.player_id,
    gameID: body.game?.id,
  };
  setSession(s);
  return s;
}

export function offerRematch(gameID: string): Promise<Session> {
  return rematchSession(`/games/${encodeURIComponent(gameID)}/rematch`);
}

export function acceptRematch(gameID: string): Promise<Session> {
  return rematchSession(`/games/${encodeURIComponent(gameID)}/rematch/accept`);
}

/** A spectator of the finished table goes to watch the new one (#8963). */
export function watchRematch(gameID: string): Promise<Session> {
  return rematchSession(`/games/${encodeURIComponent(gameID)}/rematch/watch`);
}

export async function leaveRematch(gameID: string): Promise<void> {
  await authFetch(`/games/${encodeURIComponent(gameID)}/rematch/leave`, { method: "POST" });
}

// The stack panel's placement (#3429, ADR 0176). The caller is the seat;
// the server keeps the spot for the rest of the game and sends it back on
// that seat's own view (GameView.stack_positions). Both answer 204.
export async function saveStackPosition(gameID: string, pos: StackPositionView): Promise<void> {
  await authFetch(`/games/${encodeURIComponent(gameID)}/stack-position`, {
    method: "PUT",
    body: JSON.stringify({ x: pos.x, y: pos.y }),
  });
}

export async function clearStackPosition(gameID: string): Promise<void> {
  await authFetch(`/games/${encodeURIComponent(gameID)}/stack-position`, { method: "DELETE" });
}

// fetchTablemates reads the people the signed-in caller has shared a
// table with (ADR 0051 decision 8, S34 sub-PR 6, GET /me/tablemates),
// most recently shared table first. 401s for anyone without a user_id,
// exactly as GET /me/decks does; callers should gate on
// tablemates.canInviteTablemates first rather than rely on the 401,
// since a picker that flashes and disappears reads as broken.
export async function fetchTablemates(): Promise<Tablemate[]> {
  const res = await authFetch("/me/tablemates");
  const body = (await res.json()) as { tablemates?: Tablemate[] };
  return body.tablemates ?? [];
}

// sendInviteDM asks the server to DM one person the game's EXISTING
// player invite link (POST /games/{id}/invites/dm, ADR 0051 decision
// 5). Nothing new is minted, so a link already shared in a channel
// keeps working. The target is named by OUR user id — the one
// fetchTablemates returns — and the server resolves the Discord
// account; the client never handles a snowflake.
//
// The failures worth showing the player, all as LobbyApiError.message:
// 403 (not seated at this table), 422 (the target shares no Discord
// server with the bot, or has DMs closed), 429 (too many invites, from
// us or from Discord), 503 (this deployment has no bot token) and 409
// (this server no longer holds the table's link — rotate it first).
export async function sendInviteDM(gameID: string, userID: string): Promise<InviteDMResponse> {
  const res = await authFetch(`/games/${encodeURIComponent(gameID)}/invites/dm`, {
    method: "POST",
    body: JSON.stringify({ user_id: userID }),
  });
  return (await res.json()) as InviteDMResponse;
}

// BugReportConfig mirrors the JSON from GET /bugreport/config.
//
// `attachments` is separate from `enabled` because the two halves fail
// independently: a server with a GitHub token but no data dir (or no
// public base URL) files text reports perfectly well and simply can't
// host screenshots. The modal hides its file picker in that case rather
// than offering an upload that would 503.
export interface BugReportConfig {
  enabled: boolean;
  attachments: boolean;
  maxImages: number;
  maxBytes: number;
}

const BUG_REPORT_DISABLED: BugReportConfig = {
  enabled: false,
  attachments: false,
  maxImages: 0,
  maxBytes: 0,
};

// fetchBugReportConfig probes whether the server can file GitHub issues
// and whether it can store attachments. Used by Game.svelte to decide
// whether to render the report-a-bug button at all. Same posture as
// discordAuthEnabled: any failure → disabled, the button simply
// doesn't render.
export async function fetchBugReportConfig(): Promise<BugReportConfig> {
  try {
    const res = await fetch("/bugreport/config", {
      method: "GET",
      credentials: "same-origin",
    });
    if (!res.ok) return BUG_REPORT_DISABLED;
    const body = (await res.json()) as {
      enabled?: boolean;
      attachments?: boolean;
      max_images?: number;
      max_bytes?: number;
    };
    return {
      enabled: body.enabled === true,
      attachments: body.attachments === true,
      maxImages: body.max_images ?? 0,
      maxBytes: body.max_bytes ?? 0,
    };
  } catch {
    return BUG_REPORT_DISABLED;
  }
}

// BugReportResult mirrors the 201 body of POST /bugreport: the
// created issue's URL + number, so the modal can link straight to it.
// `reportID` is present only when the report stored artifacts — it is
// the key the operator uses to pull the pinned replay.
export interface BugReportResult {
  // "filed": a new issue. "commented": a recent report already opened
  // one, so this became a +1 on it. "queued": the server is over a
  // limit or paused, so the report is kept for the admin and NOT filed
  // (no url/number).
  status: "filed" | "commented" | "queued";
  url?: string;
  number?: number;
  // The server's own sentence for commented/queued; shown verbatim.
  note?: string;
  reportID?: string;
  // The label the issue actually landed with. Absent when the label
  // was rejected upstream and the server re-filed unlabelled — so the
  // modal says "filed as enhancement" only when that is true.
  label?: string;
}

// BugReportDraft is everything a report can carry.
export interface BugReportDraft {
  title: string;
  // kind picks the GitHub label and what the report attaches. Omitted
  // → the server files a bug, which is what clients predating the
  // picker send.
  kind?: BugReportKind;
  description: string;
  context?: BugReportContext;
  log?: BugLogEntry[];
  // settings is an idea's copy of the reporter's settings (#4103),
  // already scrubbed by settingsForReport. The server scrubs it again.
  settings?: ReportSettings;
  images?: File[];
}

// submitBugReport files an in-app bug report. The server renders the
// issue body and talks to GitHub; the browser never sees a token.
//
// Two encodings, chosen by whether there are images: multipart when
// there are (files can't ride in JSON without base64 inflating them by
// a third), plain JSON when there aren't. The JSON shape is the
// documented one and the one a curl-wielding operator will reach for,
// so it stays the default rather than becoming a legacy path.
//
// Throws LobbyApiError on 400 (validation), 413 (too large), 429 (rate
// limit), 424 (GitHub upstream failure), 503 (feature disabled).
//
// Every text field is redacted before it leaves the browser (#721): a
// reporter who pastes their invite link into the description, or a log
// line that slipped past the buffers, must not publish a credential in
// the issue. The server redacts again, for clients older than this.
export async function submitBugReport(draft: BugReportDraft): Promise<BugReportResult> {
  const report = {
    title: redactSecrets(draft.title),
    kind: draft.kind,
    description: redactSecrets(draft.description),
    context: redactBugContext(draft.context),
    log:
      draft.log && draft.log.length > 0
        ? draft.log.map((e) => ({ ...e, text: redactSecrets(e.text) }))
        : undefined,
    settings: draft.settings,
  };
  let body: BodyInit;
  if (draft.images && draft.images.length > 0) {
    const form = new FormData();
    form.append("report", JSON.stringify(report));
    for (const f of draft.images) {
      form.append("image", f, f.name);
    }
    body = form;
  } else {
    body = JSON.stringify(report);
  }
  const res = await authFetch("/bugreport", { method: "POST", body });
  const parsed = (await res.json()) as {
    status?: BugReportResult["status"];
    url?: string;
    number?: number;
    note?: string;
    report_id?: string;
    label?: string;
  };
  return {
    // A server older than the throttle sends no status; it only ever filed.
    status: parsed.status ?? "filed",
    url: parsed.url,
    number: parsed.number,
    note: parsed.note,
    reportID: parsed.report_id,
    label: parsed.label,
  };
}

// AutoTapPreview mirrors the JSON returned by
// `GET /games/:id/auto-tap-preview` (server/internal/lobby/http.go).
// `ok=false` means the auto-tapper couldn't satisfy the cost; the
// caller should keep showing the missing list and disable the
// "Auto-tap & cast" submit affordance. `plan` is the ordered list
// of permanent UUIDs the server proposes to tap; the modal renders
// them in the order returned (colored requirements first, generic
// recruits second). Added in S15 sub-PR 5.
export interface AutoTapPreview {
  ok: boolean;
  plan?: string[];
  // #1285: `plan`, described, in the same order. A planned source is
  // no longer always an untapped permanent: a Spirit Guide is a card
  // in HAND that the payment exiles (#1228), and a Gold or an Eldrazi
  // Spawn is sacrificed without being tapped (#1242). Absent from a
  // server that predates it, in which case the plan IDs are all there
  // is.
  sources?: AutoTapPreviewSource[];
  missing?: string[];
  cost: string;
  // ADR 0100: how many graveyard cards the announcement may exile to
  // delve. Absent for a card with no delve.
  delve_budget?: number;
  // S82 GAP12: the most loyalty the announcement may spend as mana of
  // any colour (Ashiok, Genderfear). Absent for every other cast.
  loyalty_budget?: number;
  // #9403: the life the announcement pays besides its mana and its
  // Phyrexian symbols. Absent at zero.
  life_owed?: number;
  // #9407: what the permanents tapped for convoke or improvise may pay
  // of this announcement. Absent for every other cast.
  taps?: CastTapShape;
  // #2581: the spell's printed X ceiling, read now for the caster —
  // the largest X the cast may announce. Absent for a card with no
  // ceiling and on the ability branch.
  x_max?: number;
  // #7578: the largest X the auto-tapper can pay for from the pool and
  // the untapped sources, under `x_max`: the X picker's opening
  // number. Sent only when the request asks (`xBest`), and absent when
  // even X = 0 cannot be paid.
  x_best?: number;
  // #7760: for each optional cost (ADR 0073) with a mana part, the
  // largest number of payments of it the auto-tapper can fund with the
  // other announced choices held. Sent only when the request asks
  // (`optionalBest`); a cost is left out when the cast can't be funded
  // even without it.
  optional_best?: { index: number; best: number }[];
}

// CastTapShape is what a convoke or improvise cast's taps may pay: at
// most `max` permanents, of which `generic` may pay generic mana whatever
// they are (a {2/B} counts two), and each other pays one of `symbols`, a
// coloured symbol given as the colours that pay it (convoke alone).
export interface CastTapShape {
  max: number;
  generic: number;
  symbols?: string[][];
}

// AutoTapPreviewSource is one planned source: where it is and what
// paying with it costs. `tap` / `sacrifice` / `exile` each say one
// component — a Treasure is tap + sacrifice, a Spirit Guide exile.
export interface AutoTapPreviewSource {
  card_id: string;
  name?: string;
  zone?: string;
  tap?: boolean;
  sacrifice?: boolean;
  exile?: boolean;
  // #1621: a costless "once each turn" ability (Vivi Ornitier's {0}) —
  // nothing tapped, sacrificed or exiled; this turn's one use is spent.
  once_per_turn?: boolean;
  // #2392: life the payment pays as part of the cost (Mana Confluence's
  // "Pay 1 life"), and damage its rider deals you after the mana (a
  // painland's coloured half, Ancient Tomb).
  life?: number;
  damage?: number;
  // ADR 0129 §5: energy the payment pays as part of the cost (Aether
  // Hub's "Pay {E}").
  energy?: number;
}

// fetchAutoTapPreview asks the server which permanents the auto-
// tapper would tap to cast `cardID` right now. Read-only — calling
// it does not mutate game state. `excluded` lets the caller pass
// the lock-tap UI's reservation list. `xValue` is the announced
// X for spells with {X} in their cost (defaults to 0), and
// `phyrexianLife` the announced Phyrexian-symbol count (#916).
export async function fetchAutoTapPreview(
  gameID: string,
  cardID: string,
  opts: {
    xValue?: number;
    excluded?: string[];
    abilityIndex?: number;
    // #1405: the targets an activation has announced, when the caller
    // has them. Read only with `abilityIndex`: a price that reads the
    // target (Dragonfire Blade's "{1} less for each color of the
    // creature it targets") is previewed at that target's price.
    // Omitted, the server prices the no-target activation — which is
    // what the X and Phyrexian pickers want, since they open before
    // targeting.
    targets?: TargetRefView[];
    phyrexianLife?: number;
    // #696: the announce-time half of the cast being previewed, as
    // castPreviewParams builds it. Every field changes the PRICE, so
    // a preview that omits them answers about a different cast than
    // the one the confirm button will send — a flashback cast priced
    // at the printed cost, an airbent permanent priced at {5}{R}{R}
    // instead of the grant's {2}.
    cast?: AutoTapCastParams;
    // #7578: also ask for `x_best`, the largest X the auto-tapper can
    // pay for. The X picker asks once, for its opening number.
    xBest?: boolean;
    // #7760: also ask for `optional_best`, how many times each optional
    // cost can be paid. The cost picker asks while it is open.
    optionalBest?: boolean;
  } = {},
): Promise<AutoTapPreview> {
  const params = new URLSearchParams({ card: cardID });
  if (opts.xValue && opts.xValue > 0) {
    params.set("x", String(opts.xValue));
  }
  if (opts.xBest) params.set("x_best", "1");
  if (opts.optionalBest) params.set("optional_best", "1");
  const cast = opts.cast;
  if (cast) {
    if (cast.fromZone) params.set("from_zone", cast.fromZone);
    if (cast.alternativeCost) params.set("alternative_cost", cast.alternativeCost);
    if (cast.optionalCosts && cast.optionalCosts.length > 0) {
      params.set("optional_costs", cast.optionalCosts.join(","));
    }
    // ADR 0202: the spliced cards, whose splice costs join the total.
    if (cast.splices && cast.splices.length > 0) params.set("splices", cast.splices.join(","));
    // #4159: and what their costs spend, which the plan must leave alone.
    if (cast.splicePayments && cast.splicePayments.length > 0) {
      params.set("splice_payments", JSON.stringify(splicePaymentsWire(cast.splicePayments)));
    }
    if (cast.tapIDs && cast.tapIDs.length > 0) {
      params.set("tap_ids", cast.tapIDs.join(","));
    }
    // ADR 0100: each delved card pays {1}, so the plan covers the rest.
    if (cast.delveIDs && cast.delveIDs.length > 0) {
      params.set("delve_ids", cast.delveIDs.join(","));
    }
    // S82 GAP12: each loyalty point pays one mana, so the plan covers the rest.
    if (cast.loyaltyPayments) {
      const wire = loyaltyPaymentsWire(cast.loyaltyPayments);
      if (wire.length > 0) params.set("loyalty_payments", JSON.stringify(wire));
    }
    if (cast.face) params.set("face", String(cast.face));
    if (cast.fuse) params.set("fuse", "1");
    // ADR 0100 §2: the either/or branch, whose mana joins the total.
    if (cast.costBranch !== undefined) params.set("cost_branch", String(cast.costBranch));
    // tap50 (#8213): the retry's modes and targets. Escalate, Spree and
    // strive charge per mode or per target.
    if (cast.modes && cast.modes.length > 0) params.set("modes", cast.modes.join(","));
    if (cast.targets && cast.targets.length > 0 && opts.abilityIndex === undefined) {
      params.set("targets", cast.targets.map((t) => `${t.kind}:${t.id}`).join(","));
    }
    // #1242: named payments the plan must not also spend on mana.
    if (cast.sacrificeIDs && cast.sacrificeIDs.length > 0) {
      params.set("sacrifice_ids", cast.sacrificeIDs.join(","));
    }
    if (cast.discardIDs && cast.discardIDs.length > 0) {
      params.set("discard_ids", cast.discardIDs.join(","));
    }
    // #1703: a creature tapped for teamwork cannot also tap for mana.
    if (cast.teamworkIDs && cast.teamworkIDs.length > 0) {
      params.set("teamwork_ids", cast.teamworkIDs.join(","));
    }
    // #5688: nor can one tapped for conspire.
    if (cast.conspireIDs && cast.conspireIDs.length > 0) {
      params.set("conspire_ids", cast.conspireIDs.join(","));
    }
    if (cast.blightIDs && cast.blightIDs.length > 0) {
      params.set("blight_ids", cast.blightIDs.join(","));
    }
    // #3402: a creature exiled to pay a spell's cost cannot also tap for mana.
    if (cast.exilePermanentIDs && cast.exilePermanentIDs.length > 0) {
      params.set("exile_permanent_ids", cast.exilePermanentIDs.join(","));
    }
    // S9-12: the colour a chosen-colour reduction takes off (Lona).
    if (cast.reductionColor) params.set("reduction_color", cast.reductionColor);
    // #5247: a land returned to pay a spell's cost may still tap for mana.
    if (cast.returnIDs && cast.returnIDs.length > 0) {
      params.set("return_ids", cast.returnIDs.join(","));
    }
    // #3175: each hand card a March exiles takes {2} off the price.
    if (cast.exileFromHandIDs && cast.exileFromHandIDs.length > 0) {
      params.set("exile_from_hand_ids", cast.exileFromHandIDs.join(","));
    }
    // ADR 0135 §4: an emerge creature lowers the price by its mana value.
    if (cast.altCostIDs && cast.altCostIDs.length > 0) {
      params.set("alt_cost_ids", cast.altCostIDs.join(","));
    }
  }
  // `abilityIndex` prices a CR 602 activated ability's own mana
  // component instead of the card's printed cast cost. Without it
  // the X picker an ability opens would report on the {4} in Helm of
  // Obedience's corner rather than on the {X} being announced.
  if (opts.abilityIndex !== undefined) {
    params.set("ability", String(opts.abilityIndex));
    // #1405: `<kind>:<uuid>` per target. Only card and player refs
    // name something a cost can read; self / none carry no ID.
    const targets = (opts.targets ?? [])
      .filter((t) => (t.kind === "card" || t.kind === "player") && t.id)
      .map((t) => `${t.kind}:${t.id}`);
    if (targets.length > 0) params.set("targets", targets.join(","));
  }
  // #916: the Phyrexian symbols the announcement will pay with 2 life
  // each. The server strikes them before planning, so the preview
  // reports on the MANA the cast or activation still owes rather than
  // tapping a land for a pip the player just said they would buy.
  if (opts.phyrexianLife && opts.phyrexianLife > 0) {
    params.set("phyrexian", String(opts.phyrexianLife));
  }
  if (opts.excluded && opts.excluded.length > 0) {
    params.set("exclude", opts.excluded.join(","));
  }
  const res = await authFetch(`/games/${gameID}/auto-tap-preview?${params.toString()}`, {
    method: "GET",
  });
  return (await res.json()) as AutoTapPreview;
}

// logout revokes the current session server-side and clears local
// state. Best-effort: a network failure still clears the store so
// the user isn't stranded in a half-logged-out UI. We bypass
// authFetch because its 401 handler would double-clear the session
// and throw — /logout accepts stale credentials and always returns
// 204, so there's nothing to interpret from the body.
export async function logout(): Promise<void> {
  // A renewal answering after the sign-out would set the cookie again.
  await sessionSettled();
  const s = currentSession();
  try {
    await fetch("/logout", {
      method: "POST",
      headers: s?.token ? { Authorization: `Bearer ${s.token}` } : {},
      credentials: "same-origin",
    });
  } catch {
    // Swallow network errors — we still want to drop the local
    // session so the UI recovers.
  }
  // Signing out signs the person out, not just the session on top: the
  // signed-in session kept aside behind an admin or ticket session goes
  // too (ADR 0110 §1 item 6).
  clearSavedIdentity();
  setSession(null);
}

// logoutEverywhere withdraws every session the signed-in user holds,
// in every browser, and then drops this one (POST /logout/everywhere,
// ADR 0051 decision 6). Only meaningful when canSignOutEverywhere is
// true: the server refuses a session with no user.
//
// Unlike logout, a failure is reported: the user asked for their
// OTHER browsers to be signed out, and clearing the local session
// quietly would tell them that happened when it may not have. The
// local session is still dropped on success and on a 401, since a 401
// means this session is already dead (revoked from another browser,
// or expired). It bypasses authFetch for the same reason logout does:
// a 401 here is an answer, not a reason to throw "session expired".
export async function logoutEverywhere(): Promise<void> {
  await sessionSettled();
  const s = currentSession();
  const res = await fetch("/logout/everywhere", {
    method: "POST",
    headers: s?.token ? { Authorization: `Bearer ${s.token}` } : {},
    credentials: "same-origin",
  });
  if (res.ok || res.status === 401) {
    clearSavedIdentity();
    setSession(null);
    return;
  }
  let message = `${res.status} ${res.statusText}`;
  try {
    const body = (await res.json()) as { error?: string };
    if (body.error) message = body.error;
  } catch {
    // not JSON — keep the status line
  }
  throw new LobbyApiError(res.status, message);
}

// deleteMyAccount deletes the signed-in person's own account (DELETE
// /me/account, ADR 0149, #2983). `confirm` is the typed phrase; the
// server checks it again. On success the account, its sessions and this
// browser's saved sign-in are gone, so the local session is dropped.
//
// It bypasses authFetch like logout does, because a 401 here is an
// answer ("you are already signed out"), not a reason to throw "session
// expired" from underneath a dialog that is mid-confirmation. A refusal
// (the person still holds a seat at a live table: 409) keeps the
// session and surfaces the server's sentence, which names the table.
export async function deleteMyAccount(confirm: string): Promise<void> {
  await sessionSettled();
  const s = currentSession();
  const headers: Record<string, string> = { "Content-Type": "application/json" };
  if (s?.token) headers.Authorization = `Bearer ${s.token}`;
  const res = await fetch("/me/account", {
    method: "DELETE",
    headers,
    body: JSON.stringify({ confirm }),
    credentials: "same-origin",
  });
  if (res.ok) {
    clearSavedIdentity();
    setSession(null);
    return;
  }
  let message = `${res.status} ${res.statusText}`;
  try {
    const body = (await res.json()) as { error?: string };
    if (body.error) message = body.error;
  } catch {
    // not JSON — keep the status line
  }
  throw new LobbyApiError(res.status, message);
}

// --- develop-environment card spawner (ADR 0023) ---------------------
//
// These call routes that exist only on a dev deployment. In
// production they 404, which is the intended answer: the UI that
// reaches them is gated on the card_spawn feature from /config, so
// nothing should be calling them there in the first place.

export interface DevCardResult {
  id: string;
  name: string;
  type_line: string;
  mana_cost: string;
  set: string;
}

export type DevSpawnZone = "battlefield" | "hand" | "graveyard" | "exile" | "library" | "command";

// searchDevCards queries the Scryfall index by name.
//
// Swallows every failure into an empty list: this runs on a debounce
// as the user types, so a 404 (wrong environment), a 503 (index not
// loaded yet), or an aborted in-flight request are all "nothing to
// show right now" rather than something to interrupt typing with.
// The spawn call is where a real error gets surfaced.
export async function searchDevCards(q: string, signal?: AbortSignal): Promise<DevCardResult[]> {
  try {
    const res = await authFetch(`/dev/cards?q=${encodeURIComponent(q)}`, {
      method: "GET",
      signal,
    });
    const body = (await res.json()) as { cards?: DevCardResult[] };
    return body.cards ?? [];
  } catch {
    return [];
  }
}

// searchOutsideCards is the search behind an "outside_collection" prompt
// (ADR 0198): the cards in the database whose name matches `q` and that
// the open pick `choiceID` would accept. The server answers only the seat
// that owes the pick. Same row shape and the same "nothing to show right
// now" posture on any failure as searchDevCards, for the same reason:
// it runs on a debounce while the player types.
export async function searchOutsideCards(
  gameID: string,
  choiceID: string,
  q: string,
  signal?: AbortSignal,
): Promise<DevCardResult[]> {
  try {
    const res = await authFetch(
      `/games/${encodeURIComponent(gameID)}/outside/cards?choice=${encodeURIComponent(choiceID)}&q=${encodeURIComponent(q)}`,
      { method: "GET", signal },
    );
    const body = (await res.json()) as { cards?: DevCardResult[] };
    return body.cards ?? [];
  } catch {
    return [];
  }
}

// searchCreatureNames is the search behind a "choose a creature card
// name" prompt (#6097, Psychic Paper): the creature card names in the
// database that contain `q`. The server answers only the seat that owes
// the open prompt `choiceID`. Empty on any failure, like
// searchOutsideCards, since it runs on a debounce while the player types.
export async function searchCreatureNames(
  gameID: string,
  choiceID: string,
  q: string,
  signal?: AbortSignal,
): Promise<string[]> {
  try {
    const res = await authFetch(
      `/games/${encodeURIComponent(gameID)}/creature-names?choice=${encodeURIComponent(choiceID)}&q=${encodeURIComponent(q)}`,
      { method: "GET", signal },
    );
    const body = (await res.json()) as { names?: string[] };
    return body.names ?? [];
  } catch {
    return [];
  }
}

// searchWordOptions is the search behind a "choose an artist" prompt (S82
// seam S8-35, #6479): the artists the card database credits whose name
// contains `q`. The server answers only the seat that owes the open prompt
// `choiceID`. Empty on any failure, like searchCreatureNames.
export async function searchWordOptions(
  gameID: string,
  choiceID: string,
  q: string,
  signal?: AbortSignal,
): Promise<string[]> {
  try {
    const res = await authFetch(
      `/games/${encodeURIComponent(gameID)}/word-options?choice=${encodeURIComponent(choiceID)}&q=${encodeURIComponent(q)}`,
      { method: "GET", signal },
    );
    const body = (await res.json()) as { options?: string[] };
    return body.options ?? [];
  } catch {
    return [];
  }
}

export interface DevSpawnRequest {
  scryfallID?: string;
  name?: string;
  playerID: string;
  zone: DevSpawnZone;
  count?: number;
  commander?: boolean;
}

export interface DevSpawnResult {
  spawned: string[];
  name: string;
  zone: string;
  count: number;
}

// spawnDevCard puts cards into a zone. Lets authFetch's LobbyApiError
// propagate so the panel can render the server's own message —
// "card index not loaded", "game must be active to spawn cards" and
// "spawn count must be between 1 and 20" are all things the user
// needs to read verbatim rather than as a generic failure.
export async function spawnDevCard(gameID: string, req: DevSpawnRequest): Promise<DevSpawnResult> {
  const res = await authFetch(`/games/${encodeURIComponent(gameID)}/dev/spawn`, {
    method: "POST",
    body: JSON.stringify({
      scryfall_id: req.scryfallID,
      name: req.name,
      player_id: req.playerID,
      zone: req.zone,
      count: req.count,
      commander: req.commander,
    }),
  });
  return (await res.json()) as DevSpawnResult;
}

// fetchReplay downloads the per-game replay log (JSONL, one snapshot
// per line — see lib/replay.ts). The route is not dev-only: it has
// existed since S11 and is admin-gated for a game still in progress,
// player-accessible once the game has ended. The dev scrubber is just
// its first interactive consumer.
//
// A 204 means the route is there but the game has produced no Apply
// yet; returns an empty string so the caller renders "no frames"
// rather than an error.
export async function fetchReplay(gameID: string): Promise<string> {
  const res = await authFetch(`/games/${encodeURIComponent(gameID)}/replay`, { method: "GET" });
  if (res.status === 204) return "";
  return await res.text();
}

// --- table settings + the production spawner (ADR 0075) --------------
//
// These are NOT the dev routes above. They exist in production, they
// are gated on being the table's host (or the admin) rather than on
// the deployment, and the spawn half additionally needs the table to
// have switched `allow_spawn` on. A refusal from either gate is a 403
// carrying a sentence the panel shows verbatim — "you are not the
// host" and "this table has spawning switched off" are different
// problems with different fixes, and flattening them into "forbidden"
// would send a host to ask the admin for a permission they already
// have.

interface TableSettingsResponse {
  settings: TableSettingsView;
}

// patchTableSettings applies a PARTIAL update and returns the whole
// settings object as it stands afterwards, including the fields the
// patch left alone. Host or admin only (403 otherwise); 400 for a
// value out of range, 422 for a starting-life change after the game
// started.
export async function patchTableSettings(
  gameID: string,
  patch: TableSettingsPatch,
): Promise<TableSettingsView> {
  const res = await authFetch(`/games/${encodeURIComponent(gameID)}/settings`, {
    method: "PATCH",
    body: JSON.stringify(patch),
  });
  return ((await res.json()) as TableSettingsResponse).settings;
}

// fetchTableSettings reads a table's settings from the LOBBY page,
// where there is no socket to carry them.
//
// GET /games/{id}/settings (#3499) answers anyone at the table (a seat
// or a spectator), its creator and the admin, so the table card shows
// every one of them the rules summary. It used to be an empty PATCH,
// which inherited the write's host-only gate and was a commit, so it
// could not run on every refresh.
export async function fetchTableSettings(gameID: string): Promise<TableSettingsView> {
  const res = await authFetch(`/games/${encodeURIComponent(gameID)}/settings`);
  return ((await res.json()) as TableSettingsResponse).settings;
}

export interface SpawnRequest {
  // Exactly one of these three names what to make, checked in this
  // order by the server: token wins over scryfallID wins over name.
  token?: string;
  scryfallID?: string;
  name?: string;
  playerID: string;
  zone: SpawnZone;
  count?: number;
  commander?: boolean;
}

export interface SpawnResult {
  spawned: string[];
  name: string;
  zone: string;
  count: number;
  scryfall_id?: string;
  // True when a token template was made. The client needs it to read
  // an absent scryfall_id as "a token has no printing" rather than as
  // a failure.
  token?: boolean;
}

// spawnOnTable puts cards or tokens onto a live table. Errors
// propagate as LobbyApiError so the panel renders the server's own
// message.
export async function spawnOnTable(gameID: string, req: SpawnRequest): Promise<SpawnResult> {
  const res = await authFetch(`/games/${encodeURIComponent(gameID)}/spawn`, {
    method: "POST",
    body: JSON.stringify({
      token: req.token,
      scryfall_id: req.scryfallID,
      name: req.name,
      player_id: req.playerID,
      zone: req.zone,
      count: req.count,
      commander: req.commander,
    }),
  });
  return (await res.json()) as SpawnResult;
}

// searchSpawnCards is searchDevCards for the production spawner: the
// same Scryfall index read, through a route that exists outside a dev
// deployment. Same swallow-everything posture, and for the same
// reason — it runs on a debounce as someone types.
export async function searchSpawnCards(
  gameID: string,
  q: string,
  signal?: AbortSignal,
): Promise<DevCardResult[]> {
  try {
    const res = await authFetch(
      `/games/${encodeURIComponent(gameID)}/spawn/cards?q=${encodeURIComponent(q)}`,
      { method: "GET", signal },
    );
    const body = (await res.json()) as { cards?: DevCardResult[] };
    return body.cards ?? [];
  } catch {
    return [];
  }
}

// fetchSpawnTokens lists the token template keys the spawn route
// accepts ("Treasure", "1/1 white Soldier"). Swallows failure into an
// empty list: the Tokens tab then renders its empty state, which is
// the honest answer for a server built without token templates (503)
// as much as for a network blip.
export async function fetchSpawnTokens(gameID: string): Promise<string[]> {
  try {
    const res = await authFetch(`/games/${encodeURIComponent(gameID)}/spawn/tokens`, {
      method: "GET",
    });
    const body = (await res.json()) as { tokens?: string[] };
    return body.tokens ?? [];
  } catch {
    return [];
  }
}

// --- the admin views (ADR 0124) ---------------------------------------
//
// Five read-only routes, all behind requireAdmin: 401 without a session
// (authFetch clears it), 403 `admin only` for anyone else, an
// allowlisted person in player mode included. The pages ask only when
// isAdmin(session) holds, and treat a 403 as a stale answer (§7). The
// URLs are built by lib/adminViews.ts, which drops any filter value the
// server does not know, so none is ever sent.

export async function fetchAdminLive(): Promise<LiveNowResponse> {
  const res = await authFetch("/admin/live", { method: "GET" });
  return (await res.json()) as LiveNowResponse;
}

export async function fetchAdminGames(f: GamesFilter): Promise<AdminGamesResponse> {
  const res = await authFetch(gamesQuery(f), { method: "GET" });
  return (await res.json()) as AdminGamesResponse;
}

export async function fetchAdminGame(id: string): Promise<AdminGameResponse> {
  const res = await authFetch(`/admin/games/${encodeURIComponent(id)}`, { method: "GET" });
  return (await res.json()) as AdminGameResponse;
}

export async function fetchAdminAccounts(f: AccountsFilter): Promise<AdminAccountsResponse> {
  const res = await authFetch(accountsQuery(f), { method: "GET" });
  return (await res.json()) as AdminAccountsResponse;
}

export async function fetchAdminAccount(id: string): Promise<AdminAccountResponse> {
  const res = await authFetch(`/admin/users/${encodeURIComponent(id)}`, { method: "GET" });
  return (await res.json()) as AdminAccountResponse;
}

/** RevokeSessionsResponse is POST /admin/users/{id}/revoke-sessions's answer. */
export interface RevokeSessionsResponse {
  user_id: string;
  sessions_invalid_before: string;
  sockets_closed: number;
}

// revokeUserSessions is ADR 0051's "admin remove-user", the existing
// route the account view links (ADR 0124 §7): the same revocation as
// "Sign out everywhere", for that person. Every row stays.
export async function revokeUserSessions(id: string): Promise<RevokeSessionsResponse> {
  const res = await authFetch(`/admin/users/${encodeURIComponent(id)}/revoke-sessions`, {
    method: "POST",
  });
  return (await res.json()) as RevokeSessionsResponse;
}
