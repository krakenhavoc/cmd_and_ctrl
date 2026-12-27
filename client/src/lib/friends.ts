// friends.ts — friends, requests, blocks and the two social settings
// (ADR 0213 §2, §3 and §9, slice 3 of #3313): the wire types, the calls,
// and the words each row and button says.
//
// Mirrors server/internal/lobby/friends_http.go. Hand-maintained, like
// tablemates.ts; update both sides in lockstep.
//
// Pure where it can be, like playedWith.ts: the decisions ("which button
// does this row get", "what does this answer say") are worth a test, and a
// `.svelte` file is the awkward place to write one.

import { L } from "./labels";
import { authFetch, LobbyApiError } from "./session";
import type { Tablemate } from "./tablemates";

/** The hash route of the page that manages requests sent, blocks and the settings. */
export const FRIENDS_HASH = "#/friends";

/** Where someone is on CMD & CTRL (ADR 0213 §4, slice 4). The first that applies wins. */
export type PresenceState =
  | "in_game"
  | "away"
  | "watching"
  | "practice"
  | "on_site"
  | "idle"
  | "offline";

/** The table a presence names: what the Tables page already shows of it. */
export interface PresenceTable {
  name: string;
  state: "lobby" | "active";
  /** The turn of a game in play; absent before turn 1. */
  turn?: number;
  seated: number;
  seats: number;
}

/** A presence, as GET /me/friends gives it (lobby/presence.go, PresenceView). */
export interface Presence {
  state: PresenceState;
  /** in_game, away and watching only. */
  table?: PresenceTable;
  /**
   * You may join that table from here: a lobby table posted to #lfg with
   * an empty seat, or, for a friend, one whose host lets friends of the
   * players join (slice 5).
   */
  join?: boolean;
  /** A friend may watch that table from here: its host lets friends of the players watch. */
  watch?: boolean;
  /** A friend may ask to join (a lobby table with an empty seat `join` does not open). */
  ask_join?: boolean;
  /** A friend may ask to watch (a table `watch` does not open). */
  ask_watch?: boolean;
  /** Their Discord status, a second line (slice 6): only where they turned it on. */
  discord?: DiscordLine;
}

/** A Discord status as a presence carries it: never offline. */
export interface DiscordLine {
  status: "online" | "idle" | "dnd";
  /** The name of a game they are Playing on Discord. */
  playing?: string;
}

/** discordLine is the chip's second line: "Playing Balatro", or "On Discord · idle". */
export function discordLine(d: DiscordLine): string {
  if (d.playing) return `Playing ${d.playing}`;
  switch (d.status) {
    case "online":
      return "On Discord";
    case "idle":
      return "On Discord · idle";
    case "dnd":
      return "On Discord · do not disturb";
  }
}

/** What an in-app invite or an ask is for (ADR 0213 §8, slice 5). */
export type GrantKind = "seat" | "watch";

/** An in-app invite you hold: GET /me/friends `invites`. Times are Unix ms. */
export interface FriendInvite {
  game_id: string;
  kind: GrantKind;
  from: FriendEntry;
  table: PresenceTable;
  since: number;
  expires: number;
}

/** A friend asking to join or watch you: GET /me/friends `asks`. */
export interface FriendAsk {
  user_id: string;
  display_name: string;
  avatar_url?: string;
  kind: GrantKind;
  table: PresenceTable;
  since: number;
}

/**
 * A seat a friend saved for you on a scheduled table: GET /me/friends
 * `scheduled_invites` (ADR 0215 slice 9). Take it with PUT
 * /scheduled/{id}/rsvp, decline it with DELETE.
 */
export interface ScheduledInvite {
  schedule_id: string;
  name: string;
  starts_at: number;
  host_zone: string;
  players: number;
  from: FriendEntry;
}

/** One person in GET /me/friends or GET /me/blocks. `since` is Unix milliseconds. */
export interface FriendEntry {
  user_id: string;
  display_name: string;
  avatar_url?: string;
  since: number;
  /** A friend's presence (slice 4): "offline" when their setting hides it from you. */
  presence?: Presence;
}

/** GET /me/friends. Friends in name order, requests newest first. */
export interface FriendsResponse {
  friends: FriendEntry[];
  incoming: FriendEntry[];
  outgoing: FriendEntry[];
  /** Played with, with a presence where that person shows it to people they played with. */
  played_with?: Tablemate[];
  /** How many friends are not offline: the header button's count. */
  online?: number;
  max_friends?: number;
  max_outgoing?: number;
  /** In-app invites you hold, newest first (slice 5). */
  invites?: FriendInvite[];
  /** Friends asking to join or watch you (slice 5). */
  asks?: FriendAsk[];
  /** Seats friends saved for you on scheduled tables, by start (ADR 0215 slice 9). */
  scheduled_invites?: ScheduledInvite[];
}

/** The poll (§6): every 20 s while the tab is visible, every 2 minutes while hidden. */
export const FRIENDS_POLL_VISIBLE_MS = 20_000;
export const FRIENDS_POLL_HIDDEN_MS = 120_000;

/** What POST /me/friends/requests did. */
export type FriendOutcome = "sent" | "pending" | "friends" | "already_friends";

export interface FriendRequestResponse {
  outcome: FriendOutcome;
  user_id?: string;
  display_name?: string;
}

/** "Who can see what I'm doing on CMD & CTRL" (§5). Read by slice 4. */
export type PresenceSetting = "friends" | "played_with" | "nobody";
/** "Who can send me friend requests" (§2). */
export type RequestsSetting = "played_with" | "nobody";

export interface SocialSettings {
  presence: PresenceSetting;
  requests: RequestsSetting;
  /** "Show my Discord status" (slice 6), off by default. */
  discord_status?: boolean;
}

/** The two settings' choices, in the order the page shows them, default first. */
export const PRESENCE_CHOICES: ReadonlyArray<{ id: PresenceSetting; label: string }> = [
  { id: "friends", label: "My friends" },
  { id: "played_with", label: "My friends and people I’ve played with" },
  { id: "nobody", label: "Nobody" },
];
export const REQUESTS_CHOICES: ReadonlyArray<{ id: RequestsSetting; label: string }> = [
  { id: "played_with", label: "People I’ve played with" },
  { id: "nobody", label: "Nobody" },
];

// --- calls -------------------------------------------------------------

const enc = encodeURIComponent;

/**
 * GET /me/friends. With `visible` it is also this tab's heartbeat (§6):
 * true while the tab is visible, false while it is hidden. Without it
 * nothing is recorded.
 */
export async function fetchFriends(visible?: boolean): Promise<FriendsResponse> {
  const q = visible === undefined ? "" : `?visible=${visible ? 1 : 0}`;
  const res = await authFetch(`/me/friends${q}`);
  const body = (await res.json()) as Partial<FriendsResponse>;
  return {
    friends: body.friends ?? [],
    incoming: body.incoming ?? [],
    outgoing: body.outgoing ?? [],
    played_with: body.played_with,
    online: body.online,
    max_friends: body.max_friends,
    max_outgoing: body.max_outgoing,
    invites: body.invites ?? [],
    asks: body.asks ?? [],
    scheduled_invites: body.scheduled_invites ?? [],
  };
}

/**
 * POST /me/friends/{user_id}/join: the link to the #lfg table a friend is
 * at (`invite_token`), or, where its host lets friends of the players in,
 * a seat to take with `via: "friend"` (slice 5).
 */
export interface PresenceJoin {
  game_id: string;
  invite_token?: string;
  via?: "friend";
}

export async function joinFromPresence(userID: string): Promise<PresenceJoin> {
  const res = await authFetch(`/me/friends/${encodeURIComponent(userID)}/join`, {
    method: "POST",
  });
  return (await res.json()) as PresenceJoin;
}

/** POST /me/friends/{user_id}/watch: a friend's table to watch with `via: "friend"`. */
export async function watchFromPresence(userID: string): Promise<PresenceJoin> {
  const res = await authFetch(`/me/friends/${enc(userID)}/watch`, { method: "POST" });
  return (await res.json()) as PresenceJoin;
}

/** POST /me/friends/{user_id}/ask: ask a friend to let you join or watch. */
export async function askToJoin(
  userID: string,
  kind: GrantKind,
): Promise<{ outcome: "sent" | "pending" }> {
  const res = await authFetch(`/me/friends/${enc(userID)}/ask`, {
    method: "POST",
    body: JSON.stringify({ kind }),
  });
  return (await res.json()) as { outcome: "sent" | "pending" };
}

/** POST /me/friends/asks/{user_id}/accept: answer an ask with an in-app invite. */
export async function acceptAsk(userID: string): Promise<void> {
  await authFetch(`/me/friends/asks/${enc(userID)}/accept`, { method: "POST" });
}

/** POST /me/friends/asks/{user_id}/ignore: silently. */
export async function ignoreAsk(userID: string): Promise<void> {
  await authFetch(`/me/friends/asks/${enc(userID)}/ignore`, { method: "POST" });
}

/** DELETE /me/friends/invites/{game_id}: Not now. Whoever invited you is not told. */
export async function declineInvite(gameID: string): Promise<void> {
  await authFetch(`/me/friends/invites/${enc(gameID)}`, { method: "DELETE" });
}

/** POST /games/{id}/invites/friend: an in-app invite to a seat, or to watch. */
export async function inviteInApp(
  gameID: string,
  userID: string,
  kind: GrantKind = "seat",
): Promise<{ sent: boolean; user_id: string; display_name?: string; kind: GrantKind }> {
  const res = await authFetch(`/games/${enc(gameID)}/invites/friend`, {
    method: "POST",
    body: JSON.stringify({ user_id: userID, kind }),
  });
  return (await res.json()) as {
    sent: boolean;
    user_id: string;
    display_name?: string;
    kind: GrantKind;
  };
}

/** PUT /games/{id}/friends: the host's "Friends of the players can join / watch". */
export async function setFriendsAccess(
  gameID: string,
  change: { join?: boolean; watch?: boolean },
): Promise<void> {
  await authFetch(`/games/${enc(gameID)}/friends`, {
    method: "PUT",
    body: JSON.stringify(change),
  });
}

/** Ask by account id: a Played with row, or a request to answer by asking back. */
export async function askFriend(userID: string): Promise<FriendRequestResponse> {
  const res = await authFetch("/me/friends/requests", {
    method: "POST",
    body: JSON.stringify({ user_id: userID }),
  });
  return (await res.json()) as FriendRequestResponse;
}

/** Ask from a seat at a table you sit at: the server resolves the account. */
export async function askFriendAtSeat(
  gameID: string,
  playerID: string,
): Promise<FriendRequestResponse> {
  const res = await authFetch("/me/friends/requests", {
    method: "POST",
    body: JSON.stringify({ game_id: gameID, player_id: playerID }),
  });
  return (await res.json()) as FriendRequestResponse;
}

export async function acceptFriend(userID: string): Promise<FriendRequestResponse> {
  const res = await authFetch(`/me/friends/requests/${enc(userID)}/accept`, { method: "POST" });
  return (await res.json()) as FriendRequestResponse;
}

export async function ignoreFriend(userID: string): Promise<void> {
  await authFetch(`/me/friends/requests/${enc(userID)}/ignore`, { method: "POST" });
}

export async function cancelFriendRequest(userID: string): Promise<void> {
  await authFetch(`/me/friends/requests/${enc(userID)}`, { method: "DELETE" });
}

export async function removeFriend(userID: string): Promise<void> {
  await authFetch(`/me/friends/${enc(userID)}`, { method: "DELETE" });
}

export async function fetchBlocks(): Promise<FriendEntry[]> {
  const res = await authFetch("/me/blocks");
  const body = (await res.json()) as { blocks?: FriendEntry[] };
  return body.blocks ?? [];
}

export async function blockPerson(userID: string): Promise<void> {
  await authFetch(`/me/blocks/${enc(userID)}`, { method: "PUT" });
}

export async function unblockPerson(userID: string): Promise<void> {
  await authFetch(`/me/blocks/${enc(userID)}`, { method: "DELETE" });
}

export async function fetchSocialSettings(): Promise<SocialSettings> {
  const res = await authFetch("/me/social");
  return (await res.json()) as SocialSettings;
}

export async function putSocialSettings(change: Partial<SocialSettings>): Promise<SocialSettings> {
  const res = await authFetch("/me/social", { method: "PUT", body: JSON.stringify(change) });
  return (await res.json()) as SocialSettings;
}

// --- the friend link (slice 7) ----------------------------------------

/** GET /me/friends/link, and POST's answer, which alone carries the token. */
export interface FriendLink {
  link: boolean;
  created_at?: number;
  token?: string;
  /** The client route, to put after the origin: "/#/friends/add/<token>". */
  path?: string;
}

/** GET /friends/add/{token}: whose link it is, and where you stand with them. */
export interface FriendLinkPreview {
  user_id: string;
  display_name: string;
  avatar_url?: string;
  state: "none" | "outgoing" | "incoming" | "friend";
}

export async function fetchFriendLink(): Promise<FriendLink> {
  const res = await authFetch("/me/friends/link");
  return (await res.json()) as FriendLink;
}

/** makeFriendLink makes a new link; the old one stops working. */
export async function makeFriendLink(): Promise<FriendLink> {
  const res = await authFetch("/me/friends/link", { method: "POST" });
  return (await res.json()) as FriendLink;
}

export async function clearFriendLink(): Promise<void> {
  await authFetch("/me/friends/link", { method: "DELETE" });
}

export async function previewFriendLink(token: string): Promise<FriendLinkPreview> {
  const res = await authFetch(`/friends/add/${enc(token)}`);
  return (await res.json()) as FriendLinkPreview;
}

export async function addByFriendLink(token: string): Promise<FriendRequestResponse> {
  const res = await authFetch(`/friends/add/${enc(token)}`, { method: "POST" });
  return (await res.json()) as FriendRequestResponse;
}

/** friendLinkURL is a link's full address on this origin. */
export function friendLinkURL(token: string, origin: string = window.location.origin): string {
  return `${origin.replace(/\/$/, "")}/#/friends/add/${token}`;
}

// The last link this browser made, so Copy does not have to make a new
// one each time: a per-viewer convenience only (the server keeps a hash
// and never the token). It is used only while the server says a link
// made at that same moment is live.
const LINK_KEY = "c2.friendLink";

export function rememberedLink(createdAt: number | undefined): string | null {
  if (!createdAt) return null;
  try {
    const raw = localStorage.getItem(LINK_KEY);
    if (!raw) return null;
    const got = JSON.parse(raw) as { token?: string; created_at?: number };
    return got.created_at === createdAt && got.token ? got.token : null;
  } catch {
    return null;
  }
}

export function rememberLink(token: string | null, createdAt?: number): void {
  try {
    if (token && createdAt)
      localStorage.setItem(LINK_KEY, JSON.stringify({ token, created_at: createdAt }));
    else localStorage.removeItem(LINK_KEY);
  } catch {
    // Private mode or blocked storage: Copy can't show this link on a later visit.
  }
}

// --- words -------------------------------------------------------------

/** isOnline: anything but offline. */
export function isOnline(p: Presence | undefined): boolean {
  return !!p && p.state !== "offline";
}

/**
 * presenceLine is the chip's words (§4): "At «FNM» · lobby 2/4", "In a
 * game · «FNM» · turn 7", "Watching «FNM»", "On CMD & CTRL · idle"…
 */
export function presenceLine(p: Presence): string {
  const t = p.table;
  switch (p.state) {
    case "in_game":
      if (!t) return "In a game";
      if (t.state === "lobby") return `At «${t.name}» · lobby ${t.seated}/${t.seats}`;
      return t.turn ? `In a game · «${t.name}» · turn ${t.turn}` : `In a game · «${t.name}»`;
    case "away":
      return t ? `At «${t.name}» · away` : "At a table · away";
    case "watching":
      return t ? `Watching «${t.name}»` : "Watching a game";
    case "practice":
      return "Playing a practice game";
    case "on_site":
      return "On CMD & CTRL";
    case "idle":
      return "On CMD & CTRL · idle";
    case "offline":
      return "Offline";
  }
}

/** presenceTone picks the chip's dot: at a table, on the site, quiet, or gone. */
export function presenceTone(p: Presence): "table" | "site" | "quiet" | "off" {
  switch (p.state) {
    case "in_game":
    case "watching":
    case "practice":
      return "table";
    case "on_site":
      return "site";
    case "away":
    case "idle":
      return "quiet";
    case "offline":
      return "off";
  }
}

const PRESENCE_RANK: Record<PresenceState, number> = {
  in_game: 0,
  watching: 1,
  practice: 2,
  on_site: 3,
  away: 4,
  idle: 5,
  offline: 6,
};

/** onlineFirst orders friends as the drawer lists them (§9): online first, then by name. */
export function onlineFirst<T extends { display_name: string; presence?: Presence }>(
  list: readonly T[],
): T[] {
  const rank = (x: T) => PRESENCE_RANK[x.presence?.state ?? "offline"];
  return [...list].sort(
    (a, b) =>
      rank(a) - rank(b) ||
      a.display_name.localeCompare(b.display_name, undefined, { sensitivity: "base" }),
  );
}

/** presenceOf finds a person's presence in the latest poll, by account. */
export function presenceOf(
  poll: FriendsResponse | null | undefined,
  userID: string,
): Presence | undefined {
  if (!poll) return undefined;
  return (
    poll.friends.find((f) => f.user_id === userID)?.presence ??
    poll.played_with?.find((m) => m.user_id === userID)?.presence
  );
}

/** pendingCount is the header badge's number: invites you hold and asks to answer. */
export function pendingCount(poll: FriendsResponse | null | undefined): number {
  if (!poll) return 0;
  return (
    (poll.invites?.length ?? 0) +
    (poll.asks?.length ?? 0) +
    (poll.scheduled_invites?.length ?? 0) +
    poll.incoming.length
  );
}

/** savedSeatLine is a saved seat's words: "Bob saved you a seat at «FNM»". */
export function savedSeatLine(inv: ScheduledInvite): string {
  return `${inv.from.display_name} saved you a seat at «${inv.name}»`;
}

/** inviteLine is an invite's words: "Bob invited you to a seat at «FNM»". */
export function inviteLine(inv: FriendInvite): string {
  const what = inv.kind === "watch" ? "to watch" : "to a seat at";
  return `${inv.from.display_name} invited you ${what} «${inv.table.name}»`;
}

/** askLine is an ask's words: "Ana asks to join you at «FNM»". */
export function askLine(a: FriendAsk): string {
  const what = a.kind === "watch" ? "to watch you" : "to join you";
  return `${a.display_name} asks ${what} at «${a.table.name}»`;
}

/** inviteSentLine is what a row says once an in-app invite went out. */
export function inviteSentLine(name: string, table: string, kind: GrantKind = "seat"): string {
  return kind === "watch"
    ? `${name} can watch ${table} for the next 30 minutes`
    : `Invited ${name} to ${table}: they’ll see it in their friends list`;
}

/** askSentLine is what a friend row says once an ask went out. */
export function askSentLine(name: string, kind: GrantKind, outcome: "sent" | "pending"): string {
  if (outcome === "pending") return `Your ask is still waiting on ${name}`;
  return kind === "watch" ? `Asked ${name} if you can watch` : `Asked ${name} if you can join`;
}

/** pollDelay is how long the header waits before its next poll (§6). */
export function pollDelay(visible: boolean): number {
  return visible ? FRIENDS_POLL_VISIBLE_MS : FRIENDS_POLL_HIDDEN_MS;
}

/**
 * FriendState is where a Played with row (or a seat) stands with you,
 * which picks its friend control: Add friend, Accept (they asked you),
 * Request sent, or Friends.
 */
export type FriendState = "none" | "incoming" | "outgoing" | "friend";

export function friendStateOf(m: Pick<Tablemate, "friend" | "request">): FriendState {
  if (m.friend) return "friend";
  if (m.request === "incoming") return "incoming";
  if (m.request === "outgoing") return "outgoing";
  return "none";
}

/** The state after an answer from POST /me/friends/requests. */
export function stateAfter(outcome: FriendOutcome): FriendState {
  return outcome === "friends" || outcome === "already_friends" ? "friend" : "outgoing";
}

/** outcomeLine is what a row says once asking is done. */
export function outcomeLine(outcome: FriendOutcome, name: string): string {
  switch (outcome) {
    case "sent":
      return `Friend request sent to ${name}`;
    case "pending":
      return `Your request to ${name} is still waiting`;
    case "friends":
      return `You and ${name} are friends now`;
    case "already_friends":
      return `You and ${name} are already friends`;
  }
}

/** friendErrorLine is what a row says when a call failed. */
export function friendErrorLine(err: unknown): string {
  if (err instanceof LobbyApiError) {
    if (err.status === 503) return "Friends aren’t available on this server.";
    const m = err.message.trim();
    if (m) return m.charAt(0).toUpperCase() + m.slice(1) + (/[.!?]$/.test(m) ? "" : ".");
  }
  return "That didn’t work. Try again.";
}

/**
 * friendControlText is the visible word on a row's friend control, by
 * state. Add friend is the contract label (L.addFriend); the others are
 * a status, not an action, except Accept.
 */
export function friendControlText(state: FriendState): string {
  switch (state) {
    case "none":
      return L.addFriend;
    case "incoming":
      return L.acceptFriend;
    case "outgoing":
      return "Request sent";
    case "friend":
      return "Friends";
  }
}

/** sinceLine is the line under a name in the drawer and on the page. */
export function sinceLine(
  kind: "friend" | "incoming" | "outgoing" | "blocked",
  at: number,
  now: number = Date.now(),
): string {
  const ago = agoText(at, now);
  switch (kind) {
    case "friend":
      return ago ? `friends since ${ago}` : "friends";
    case "incoming":
      return ago ? `asked you ${ago}` : "asked you";
    case "outgoing":
      return ago ? `you asked ${ago}` : "you asked";
    case "blocked":
      return ago ? `blocked ${ago}` : "blocked";
  }
}

function agoText(at: number, now: number): string {
  if (!at || at <= 0) return "";
  const days = Math.floor((now - at) / 86_400_000);
  if (days <= 0) return "today";
  if (days === 1) return "yesterday";
  if (days < 30) return `${days} days ago`;
  const months = Math.floor(days / 30);
  if (months < 12) return months === 1 ? "a month ago" : `${months} months ago`;
  const years = Math.floor(days / 365);
  return years <= 1 ? "a year ago" : `${years} years ago`;
}

/**
 * playedWithRest is the Played with section once friends are listed above
 * it: the people who are not your friends yet. A friend shows once, under
 * Friends.
 */
export function playedWithRest(mates: Tablemate[]): Tablemate[] {
  return mates.filter((m) => !m.friend);
}

/**
 * canBefriendSeat reports whether a seat on your own table offers Add
 * friend (ADR 0213 §2): you sit at the table (`mySeatNo`, through this
 * session or another, as the server checks by account), and the seat is
 * another signed-in person (a Discord identity), not a bot, an agent or a guest.
 */
export function canBefriendSeat(
  seat: { seat: number; discord_id?: string; is_bot?: boolean; is_agent?: boolean },
  mySeatNo: number | null | undefined,
): boolean {
  if (mySeatNo === null || mySeatNo === undefined || seat.seat === mySeatNo) return false;
  if (seat.is_bot || seat.is_agent) return false;
  return !!seat.discord_id;
}
