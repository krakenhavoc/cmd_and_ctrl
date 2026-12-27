// pageTitle.ts — what the browser tab says on each page (#8782): the
// page first, then the site, so tabs, history entries and bookmarks can
// be told apart. The Record is exhaustive: a new route without a name
// here fails `npm run check`.
//
// The "● Your turn" prefix is lib/turnSignal.ts's, on top of this.

import { L } from "./labels";
import type { Route } from "./router";

export const SITE_TITLE = "CMD & CTRL";

// null: the front page, and stops on the way to another page.
const NAMES: Record<Route["name"], string | null> = {
  login: null,
  home: null,
  oauthComplete: null,
  adminLogin: "Admin sign-in",
  adminViews: "Admin",
  requestAccess: "Ask for an account",
  linkedRole: "Discord linked role",
  roadmap: "Roadmap",
  draftSets: "Sets you can draft",
  draftNew: "New draft",
  myCubes: L.myCubes,
  myDrafts: L.myDrafts,
  draft: "Draft",
  privacy: "Privacy",
  terms: "Terms of service",
  funding: "Funding",
  about: "About",
  guide: "Getting started",
  decks: "Decks",
  lobby: "Tables",
  stats: "Stats",
  statsShared: "Shared stats",
  statsDeck: "Deck stats",
  statsSharedDeck: "Shared deck stats",
  friends: "Friends",
  friendAdd: "Add a friend",
  pods: "Pods",
  pod: "Pod",
  podStats: "Pod stats",
  podJoin: "Join a pod",
  scheduleNew: L.scheduleTable,
  scheduled: "Scheduled table",
  practice: "Practice game",
  join: "Join a table",
  reclaim: "Back to your seat",
  game: "Table",
  catalog: "Catalog",
  myGames: "Tables",
};

export function pageTitle(name: Route["name"]): string {
  const page = NAMES[name];
  return page ? `${page} · ${SITE_TITLE}` : SITE_TITLE;
}
