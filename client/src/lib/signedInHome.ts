import { isAdmin, isAdminAllowed } from "./admin";
import { LIVE_HASH } from "./adminViews";
import type { GameMeta } from "./api";
import { isReturnRoute } from "./decksPage";
import { canJoinByCode, signedInUserID } from "./myGames";
import type { Route } from "./router";
import type { Session } from "./session";
import { HISTORY_HASH } from "./tablesPage";

// signedInHome.ts is the pure half of ADR 0112 §1, "the signed-in
// home": which routes a signed-out visitor may open, where a session
// on #/login or #/admin goes, where the Discord round trip lands, which
// join box the Lobby offers, and which tables it lists. No DOM and no
// fetch, so the whole decision table is unit-tested
// (signedInHome.test.ts); App.svelte and Lobby.svelte only render the
// answers.

// The routes a signed-out visitor may open.
const PUBLIC_ROUTES: ReadonlySet<Route["name"]> = new Set<Route["name"]>([
  // The front page (ADR 0156 §4), at #/ and its alias #/login.
  "login",
  "adminLogin",
  // The gate page (ADR 0156 §5): the Discord callback sends a refused
  // sign-in here, and a refused sign-in leaves no session behind.
  "requestAccess",
  // Discord Linked Roles' page (ADR 0163 §3): the server's verification
  // URL lands here without a session.
  "linkedRole",
  // The practice table's door (ADR 0076 §2.2). Signed out it opens a
  // guest practice game (ADR 0156 §2, POST /games/practice/guest).
  "practice",
  // An invite or spectator link is how a new player arrives.
  "join",
  // The whole point of a reclaim link is that the holder has no session
  // yet: gating it behind one would bounce them to the login page they
  // cannot get past.
  "reclaim",
  "oauthComplete",
  // The public roadmap (#1386): no card art, nothing session-gated.
  "roadmap",
  // Which sets can be drafted (ADR 0222 §4, #5437): set and card names,
  // card data that never sits behind a sign-in (PLAN.md §3).
  "draftSets",
  // A booster draft (ADR 0222 §5, #5438): its create form and the draft
  // itself. The server's routes are public, so a visitor drafts against
  // bots with no sign-in, as they play a practice game.
  "draftNew",
  "draft",
  // The card catalogue (ADR 0042), public like its server route: with
  // sign-up gated on a Discord role (ADR 0156), a gate here would put
  // Scryfall data behind a chat server (S70, #2985).
  "catalog",
  // The privacy notice (#2983): readable before signing in, linked from
  // the sign-in screen.
  "privacy",
  // The terms of service (#3358): readable before signing in, as the
  // privacy notice is.
  "terms",
  // The funding page (#3558): readable before signing in, as the terms are.
  "funding",
  // The About page (#2981): the first thing a stranger from a post reads.
  "about",
  // The getting-started guide: written for someone not signed in yet.
  "guide",
  // The one decks page (ADR 0112 §3 item 1), and its #/deck-check
  // alias: a signed-out visitor can check a deck, for the same reason
  // the roadmap is public, and the Discord bot links straight here.
  // The library on it shows only to a signed-in person.
  "decks",
  // A shared stats link (ADR 0217 §6): made to be opened without signing
  // in, the way it is posted in Discord. It shows only what its owner
  // chose to share.
  "statsShared",
  "statsSharedDeck",
  // A pod's invite link (ADR 0220 §3b): a signed-out visitor sees one
  // sign-in line and nothing about the pod.
  "podJoin",
  // A friend link (ADR 0213 slice 7): the same, for a person's link.
  "friendAdd",
  // A scheduled table's page (ADR 0215 §11): the Discord event's link,
  // public by id. A signed-out visitor sees the counts, never the names,
  // and one Sign in line.
  "scheduled",
]);

// isPublicRoute reports whether a signed-out visitor may open r.
export function isPublicRoute(r: Route): boolean {
  return PUBLIC_ROUTES.has(r.name);
}

// returnRouteFor is the hash to store before the router sends a
// signed-out visitor on r to #/login, so the sign-in brings them back:
// the admin views (ADR 0124 §7), and a table (#8933), whose address is
// rebuilt from its id. Everything else is null. left says the visitor has
// just signed out here or been removed from the table (sessionLeft): they
// are done with it, and the next sign-in may be another person's. A
// session that ran out is not that, and comes back.
export function returnRouteFor(
  r: Route,
  s: Session | null,
  hash: string,
  left = false,
): string | null {
  if (s) return null;
  if (r.name === "game") {
    return left ? null : `#/games/${encodeURIComponent(r.gameID)}`;
  }
  if (r.name !== "adminViews") return null;
  return hash.startsWith("#/admin/") ? hash : null;
}

// routeRedirect is the router's auth gate: where to send a visitor on
// route r holding session s, or null to stay.
//
//   - #/home is retired (ADR 0156 §4): a visitor goes to #/, the front
//     page, and a session to the Lobby, the signed-in home.
//   - A signed-out visitor on a gated route goes to #/login.
//   - Every session on #/login goes to the Lobby (ADR 0112 §1 item 1):
//     Login is for signed-out visitors only. The Lobby has the header
//     and the join box now, so nobody is stranded one step short of a
//     table. An expired session is cleared before this runs, so that
//     visitor stays on #/login and sees the expiry notice.
//   - #/admin is the shared token's page (§2 item 8, as ADR 0124 §7
//     amends it). A session that is an admin now (the token's own, or
//     an allowlisted person in admin mode) has no use for the form and
//     goes to the admin views' Live now. An allowlisted person in
//     player mode goes to the Lobby, once /me has said so
//     (`admin_allowed`): their switch is the Admin chip in the header.
//     Every other session sees the token form, which says it replaces
//     this browser's session.
//
// The admin views themselves are gated like any other page: signed
// out goes to #/login (App.svelte stores the view to come back to,
// rememberReturnRoute), and a session that is not an admin stays and
// sees the page's message, never data.
//
// Invite, spectator and reclaim links and both shapes of the Discord
// round trip are public and never redirected, whatever the browser
// holds (§1 item 2).
export function routeRedirect(r: Route, s: Session | null): string | null {
  if (r.name === "home") return s ? "#/lobby" : "#/";
  if (!s) return isPublicRoute(r) ? null : "#/login";
  if (r.name === "login") return "#/lobby";
  // My games is Tables' History now (ADR 0158 §1 item 5).
  if (r.name === "myGames") return HISTORY_HASH;
  if (r.name === "adminLogin") {
    if (isAdmin(s)) return LIVE_HASH;
    if (isAdminAllowed(s)) return "#/lobby";
  }
  return null;
}

// oauthCompleteTarget is where a session installed from the Discord
// callback goes: the invite flow (a claimed seat) to its table, and the
// login-page flow (an identity-only session) to the Lobby, the
// signed-in home, or back to the decks page when that is where the
// sign-in started (ADR 0112 §3 item 7), or back to the admin view a
// signed-out visitor opened (ADR 0124 §7). `afterSignIn` is the stored
// route (decksPage.takeAfterSignIn), and it is followed only if it
// parses as the decks page or an admin view (isReturnRoute).
export function oauthCompleteTarget(s: Session, afterSignIn?: string | null): string {
  if (s.principal.role === "player" && s.gameID) return `#/games/${s.gameID}`;
  if (isReturnRoute(afterSignIn)) return afterSignIn;
  return "#/lobby";
}

// needsOwnSeat reports whether a table opened by its address alone, as a
// Discord DM's link opens it (ADR 0162 §3), must first ask for the
// person's own seat there (rejoinMyGame): a signed-in person whose
// session is bound to no table, or to another one. An admin's session
// opens any table as it is.
export function needsOwnSeat(s: Session | null | undefined, gameID: string): boolean {
  return signedInUserID(s) !== null && s?.gameID !== gameID && !isAdmin(s);
}

// JoinBox is the Lobby's "Join a table" card for a session (§1 item 3):
//
//   - "code": a signed-in person pastes a code or a link. A code posts
//     POST /join, which seats them as their Discord identity.
//   - "link": a guest seat or guest spectator pastes a link only. The
//     server refuses a guest's code (409), so the box says so first.
//   - "none": the admin token is not a person and cannot take a seat
//     by code, and a signed-out visitor is not on the Lobby at all.
export type JoinBox = "code" | "link" | "none";

export function joinBoxFor(s: Session | null | undefined): JoinBox {
  if (!s) return "none";
  if (canJoinByCode(s)) return "code";
  if (s.principal.role === "player" || s.principal.role === "spectator") return "link";
  return "none";
}

// GUEST_CODE_MESSAGE is what a guest's box says to a bare code, before
// anything is sent.
export const GUEST_CODE_MESSAGE =
  "This browser is seated as a guest. Open the invite link instead, or link Discord from your table's menu.";

// inviteHash pulls the #/games/…/join?t=… fragment out of a pasted
// invite URL. Returns "" for a bare code, which is the signal to ask
// the server which table the code belongs to instead.
export function inviteHash(raw: string): string {
  if (raw.startsWith("#")) return raw;
  if (!/^https?:\/\//i.test(raw)) return "";
  try {
    return new URL(raw).hash;
  } catch {
    return "";
  }
}

// myTables is what the Lobby lists (§1 item 6, owner answer 3).
//
//   - An admin (the token, or an allowlisted person in admin mode)
//     sees every table, as before.
//   - A signed-in person sees THEIR tables only: the session's own
//     table, every table they created (`is_creator`), and every open
//     table where they hold a seat through another session (`rejoinable`,
//     the GET /me/games entries with a `rejoin` path). Nothing else, and
//     no fallback to the room: an empty list is the empty state.
//   - A guest, seated or watching, sees the table they are at and no
//     other (#8943). A practice table or a draft match is never listed,
//     so for them the list is empty (unlistedTable says where they are).
//
// For a guest the server sends no other table either. For a signed-in
// person this is presentation only: GET /games still sends them the room,
// its invites redacted per caller (redactMetaFor).
export function myTables(
  games: GameMeta[],
  s: Session | null | undefined,
  opts: { admin: boolean; rejoinable: ReadonlySet<string> },
): GameMeta[] {
  if (opts.admin) return games;
  if (canJoinByCode(s)) {
    return games.filter(
      (g) => g.id === s?.gameID || g.is_creator === true || opts.rejoinable.has(g.id),
    );
  }
  return games.filter((g) => g.id === s?.gameID);
}

// unlistedTable is the game a guest is seated at that the list leaves out:
// a practice table or a draft match. Null when it is listed, or for anyone
// who is not a seated guest.
export function unlistedTable(games: GameMeta[], s: Session | null | undefined): string | null {
  if (!s?.gameID || s.principal.role !== "player" || canJoinByCode(s)) return null;
  return games.some((g) => g.id === s.gameID) ? null : s.gameID;
}
