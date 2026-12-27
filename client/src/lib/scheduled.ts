// scheduled.ts — scheduled tables on the site (ADR 0215 slice 3, #3321):
// the wire types, the calls, the time-zone arithmetic the form needs,
// and the words each page says.
//
// Mirrors server/internal/lobby/scheduled_http.go (docs/lobby.md,
// "Scheduled tables"). Hand-maintained, like pods.ts; update both sides
// in lockstep. Times are Unix milliseconds, UTC.

import { L } from "./labels";
import { LobbyApiError, authFetch } from "./session";

/** The form's page. */
export const SCHEDULE_NEW_HASH = "#/scheduled/new";

/** A plan's own page: the Discord event's link (ADR 0215 §4). */
export function scheduledHash(id: string): string {
  return `#/scheduled/${encodeURIComponent(id)}`;
}

/** The page's full URL, for Copy link. */
export function scheduledURL(id: string, origin = location.origin, path = location.pathname) {
  return `${origin}${path}${scheduledHash(id)}`;
}

export type PlanStatus = "scheduled" | "open" | "settled" | "cancelled" | "missed";
export type RSVPState = "seat" | "waiting" | "held" | "seated" | "lapsed" | "removed";

export interface PlanOptions {
  voice_room?: boolean;
  lfg?: boolean;
  results?: boolean;
  planechase?: boolean;
  vanguard?: boolean;
  ranks?: boolean;
  casual?: boolean;
  setup?: string;
  fill_bots?: boolean;
}

/** One row of a plan's list: for the host and the people on it (§11). */
export interface PlanPerson {
  display_name: string;
  state: RSVPState;
  host?: boolean;
  you?: boolean;
  held_until?: number;
  /** The host's only: Remove takes it. */
  discord_id?: string;
  /** "discord" when the latest action was Interested on the Discord event. */
  source?: "discord";
}

/** personName is a row's name; a member with no account has none on the site. */
export function personName(r: Pick<PlanPerson, "display_name">): string {
  return r.display_name.trim() || "A Discord member";
}

/** discordSignInURL starts a Discord sign-in from a plan's page (ADR 0215 Q5). */
export function discordSignInURL(id: string): string {
  return "/auth/discord/start?scheduled=" + encodeURIComponent(id);
}

/**
 * The caller's own row; `position` counts within the seats or the
 * waitlist. "saved" is a seat the host saved for you that you have not
 * answered yet (slice 9): not a row on the list.
 */
export interface PlanYou {
  state: RSVPState | "saved";
  position?: number;
  held_until?: number;
}

/** A plan's Discord Scheduled Event, as its host sees it. */
export type DiscordEventStatus = "pending" | "posted" | "unavailable";

export interface Plan {
  id: string;
  name: string;
  host: string;
  host_zone: string;
  starts_at: number;
  ends_at: number;
  doors_open_at: number;
  held_until: number;
  length_minutes: number;
  players: number;
  status: PlanStatus;
  open_seats: number;
  waitlist: number;
  options: PlanOptions;
  /**
   * The start before the last move, until the doors open: only when you
   * reserved, or were saved a seat, before that move (#8877).
   */
  moved_from?: number;
  is_host?: boolean;
  moves_left?: number;
  /** The host's only, where the Discord event mirror is on (ADR 0215 §4). */
  discord_event?: DiscordEventStatus;
  game_id?: string;
  you?: PlanYou;
  series?: PlanSeries;
  list?: PlanPerson[];
  /** The host's only: seats saved for friends who haven't answered (slice 9). */
  saved?: PlanSaved[];
}

/** A seat the host saved for a friend (ADR 0215 slice 9). */
export interface PlanSaved {
  user_id: string;
  display_name: string;
  since: number;
}

export interface PlanList {
  plans: Plan[];
  max_upcoming_per_host: number;
}

export interface NewPlan {
  name: string;
  starts_at: number;
  zone: string;
  players: number;
  length_minutes: number;
  voice_room?: boolean;
  lfg?: boolean;
  results?: boolean;
  planechase?: boolean;
  vanguard?: boolean;
  ranks?: boolean;
  casual?: boolean;
  setup?: "last";
  fill_bots?: boolean;
  /** 1 weekly, 2 every other week; absent for a one-off (slice 8). */
  every_weeks?: 1 | 2;
  /** Friends to save a seat for, at most players − 1 (slice 9). */
  friends?: string[];
}

/** A plan's series (ADR 0215 §10). */
export interface PlanSeries {
  every_weeks: number;
  /** The caller has a standing reservation. */
  regular?: boolean;
  /** The host's only. */
  regulars?: number;
}

/** repeatText names a series' cadence. */
export function repeatText(everyWeeks: number): string {
  return everyWeeks === 2 ? "Every other week" : "Every week";
}

/** The lengths the server takes (§1), in minutes. */
export const PLAN_LENGTHS = [120, 180, 240] as const;
export const PLAN_PLAYERS = [2, 3, 4] as const;
/** How far ahead a plan may be (§12). */
export const MIN_AHEAD_MS = 30 * 60_000;
export const MAX_AHEAD_MS = 30 * 86_400_000;

const enc = encodeURIComponent;

export async function fetchScheduled(): Promise<PlanList> {
  const res = await authFetch("/scheduled");
  const b = (await res.json()) as Partial<PlanList>;
  return { plans: b.plans ?? [], max_upcoming_per_host: b.max_upcoming_per_host ?? 3 };
}

/** GET /scheduled/{id} is public by id; a session, if any, says who asks. */
export async function fetchPlan(id: string): Promise<Plan> {
  const res = await authFetch(`/scheduled/${enc(id)}`);
  return (await res.json()) as Plan;
}

export async function createPlan(body: NewPlan): Promise<Plan> {
  const res = await authFetch("/scheduled", { method: "POST", body: JSON.stringify(body) });
  return (await res.json()) as Plan;
}

/** setRegular is Every week on a series (on also reserves this one), or its withdrawal. */
export async function setRegular(id: string, on: boolean): Promise<Plan> {
  const res = await authFetch(`/scheduled/${enc(id)}/regular`, { method: on ? "PUT" : "DELETE" });
  return (await res.json()) as Plan;
}

/** endSeries ends the series, cancelling its upcoming occurrence. */
export async function endSeries(id: string): Promise<Plan> {
  const res = await authFetch(`/scheduled/${enc(id)}/series`, { method: "DELETE" });
  return (await res.json()) as Plan;
}

export async function cancelPlan(id: string): Promise<Plan> {
  const res = await authFetch(`/scheduled/${enc(id)}`, { method: "DELETE" });
  return (await res.json()) as Plan;
}

/** What the host may change before the doors open; only the fields sent change. */
export type PlanChanges = Partial<
  Pick<NewPlan, "name" | "starts_at" | "zone" | "players" | "length_minutes">
>;

/** changePlan is PATCH /scheduled/{id}; a new start is one of the plan's moves. */
export async function changePlan(id: string, changes: PlanChanges): Promise<Plan> {
  const res = await authFetch(`/scheduled/${enc(id)}`, {
    method: "PATCH",
    body: JSON.stringify(changes),
  });
  return (await res.json()) as Plan;
}

/**
 * planChanges is what the form differs from the plan in. The form works
 * in whole minutes, so a start in the plan's own minute is not a move.
 */
export function planChanges(
  p: Pick<Plan, "name" | "starts_at" | "host_zone" | "players" | "length_minutes">,
  form: {
    name: string;
    starts_at: number | null;
    zone: string;
    players: number;
    length_minutes: number;
  },
): PlanChanges {
  const out: PlanChanges = {};
  const minute = (ms: number) => Math.floor(ms / 60_000);
  if (form.name.trim() !== p.name) out.name = form.name.trim();
  if (form.starts_at !== null && minute(form.starts_at) !== minute(p.starts_at))
    out.starts_at = form.starts_at;
  if (form.zone !== p.host_zone) out.zone = form.zone;
  if (form.players !== p.players) out.players = form.players;
  if (form.length_minutes !== p.length_minutes) out.length_minutes = form.length_minutes;
  return out;
}

/** movesText is how often the start can still change (§12). */
export function movesText(left: number): string {
  if (left <= 0) return "This table has moved 3 times, so its start can’t change again.";
  return left === 1
    ? "The start can change once more."
    : `The start can change ${left} more times.`;
}

export async function reserveSeat(id: string): Promise<Plan> {
  const res = await authFetch(`/scheduled/${enc(id)}/rsvp`, { method: "PUT" });
  return (await res.json()) as Plan;
}

export async function leavePlan(id: string): Promise<Plan> {
  const res = await authFetch(`/scheduled/${enc(id)}/rsvp`, { method: "DELETE" });
  return (await res.json()) as Plan;
}

/** saveSeatFor is the host saving a seat for a friend (slice 9). */
export async function saveSeatFor(id: string, userID: string): Promise<Plan> {
  const res = await authFetch(`/scheduled/${enc(id)}/saved`, {
    method: "POST",
    body: JSON.stringify({ user_id: userID }),
  });
  return (await res.json()) as Plan;
}

/** takeBackSavedSeat is the host taking a saved seat back; the friend isn't told. */
export async function takeBackSavedSeat(id: string, userID: string): Promise<Plan> {
  const res = await authFetch(`/scheduled/${enc(id)}/saved/${enc(userID)}`, { method: "DELETE" });
  return (await res.json()) as Plan;
}

/** The most friends a plan of `players` can save seats for: the host holds one. */
export function maxSaved(players: number): number {
  return Math.max(0, players - 1);
}

/** The host removes a reservation; that person can't reserve this one again. */
export async function removeReservation(id: string, discordID: string): Promise<Plan> {
  const res = await authFetch(`/scheduled/${enc(id)}/rsvps/${enc(discordID)}`, {
    method: "DELETE",
  });
  return (await res.json()) as Plan;
}

// --- time zones (§8) ------------------------------------------------------

/** The browser's own IANA zone. */
export function browserZone(): string {
  try {
    return Intl.DateTimeFormat().resolvedOptions().timeZone || "UTC";
  } catch {
    return "UTC";
  }
}

/** Every zone the browser knows, with `keep` (the browser's own) in it. */
export function zoneChoices(keep: string): string[] {
  let zones: string[] = [];
  try {
    const f = (Intl as unknown as { supportedValuesOf?: (k: string) => string[] })
      .supportedValuesOf;
    zones = f ? f("timeZone") : [];
  } catch {
    zones = [];
  }
  const set = new Set(zones);
  set.add(keep);
  set.add("UTC");
  return [...set].sort();
}

/** zoneCity is the last part of an IANA name, readable: "Los Angeles". */
export function zoneCity(zone: string): string {
  return (zone.split("/").pop() ?? zone).replace(/_/g, " ");
}

interface Wall {
  y: number;
  mo: number;
  d: number;
  h: number;
  mi: number;
}

function wallIn(ms: number, zone: string): Wall {
  const parts = new Intl.DateTimeFormat("en-US", {
    timeZone: zone,
    hourCycle: "h23",
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
  }).formatToParts(new Date(ms));
  const get = (t: string) => Number(parts.find((p) => p.type === t)?.value ?? "0");
  return {
    y: get("year"),
    mo: get("month"),
    d: get("day"),
    h: get("hour") % 24,
    mi: get("minute"),
  };
}

/** offsetMs is how far `zone`'s wall clock is ahead of UTC at the instant `ms`. */
export function offsetMs(ms: number, zone: string): number {
  const w = wallIn(ms, zone);
  const floored = Math.floor(ms / 60_000) * 60_000;
  return Date.UTC(w.y, w.mo - 1, w.d, w.h, w.mi) - floored;
}

/**
 * zonedToUTC is the instant a wall-clock date ("2026-12-18") and time
 * ("19:30") name in `zone`, or null for a value that isn't one. A time
 * skipped by a daylight-saving change lands on the later side.
 */
export function zonedToUTC(date: string, time: string, zone: string): number | null {
  const dm = /^(\d{4})-(\d{2})-(\d{2})$/.exec(date);
  const tm = /^(\d{2}):(\d{2})$/.exec(time);
  if (!dm || !tm) return null;
  const guess = Date.UTC(+dm[1], +dm[2] - 1, +dm[3], +tm[1], +tm[2]);
  if (Number.isNaN(guess)) return null;
  try {
    const first = guess - offsetMs(guess, zone);
    const second = guess - offsetMs(first, zone);
    // In the hour a clock change skips, neither reads back as asked.
    return second + offsetMs(second, zone) === guess ? second : Math.max(first, second);
  } catch {
    return null;
  }
}

const pad = (n: number) => String(n).padStart(2, "0");

/** utcToZoned is the date and time fields' values for the instant `ms` in `zone`. */
export function utcToZoned(ms: number, zone: string): { date: string; time: string } {
  const w = wallIn(ms, zone);
  return { date: `${w.y}-${pad(w.mo)}-${pad(w.d)}`, time: `${pad(w.h)}:${pad(w.mi)}` };
}

/** defaultStart is the form's first guess: tomorrow at 19:30 in `zone`. */
export function defaultStart(now: number, zone: string): { date: string; time: string } {
  const tomorrow = utcToZoned(now + 86_400_000, zone);
  return { date: tomorrow.date, time: "19:30" };
}

/** startProblem is why the server would refuse this start, or "" (§12). */
export function startProblem(at: number | null, now: number): string {
  if (at === null) return "Pick a date and a time.";
  if (at < now + MIN_AHEAD_MS) return "Pick a time at least 30 minutes from now.";
  if (at > now + MAX_AHEAD_MS) return "Pick a time within the next 30 days.";
  return "";
}

// --- words ----------------------------------------------------------------

/** whenText is a start in the viewer's zone and locale: "Fri, Dec 18, 7:30 PM". */
export function whenText(ms: number, zone?: string, locale?: string): string {
  return new Intl.DateTimeFormat(locale, {
    timeZone: zone,
    weekday: "short",
    month: "short",
    day: "numeric",
    hour: "numeric",
    minute: "2-digit",
  }).format(new Date(ms));
}

/** clockText is a time of day in the viewer's zone: "7:40 PM". */
export function clockText(ms: number, zone?: string, locale?: string): string {
  return new Intl.DateTimeFormat(locale, {
    timeZone: zone,
    hour: "numeric",
    minute: "2-digit",
  }).format(new Date(ms));
}

/**
 * startLine is the start in the viewer's zone, and the host's time when
 * their clock differs (§8): "Fri, Dec 18, 7:30 PM · 4:30 PM for the host,
 * Los Angeles".
 */
export function startLine(
  p: Pick<Plan, "starts_at" | "host_zone">,
  viewerZone: string = browserZone(),
  locale?: string,
): string {
  const mine = whenText(p.starts_at, viewerZone, locale);
  let differs = false;
  try {
    differs = offsetMs(p.starts_at, viewerZone) !== offsetMs(p.starts_at, p.host_zone);
  } catch {
    differs = false;
  }
  if (!differs) return mine;
  return `${mine} · ${clockText(p.starts_at, p.host_zone, locale)} for the host, ${zoneCity(p.host_zone)}`;
}

/**
 * movedLine tells someone who said yes to the old time that it changed,
 * in their own zone: "Time changed. It was Fri, Dec 18, 7:30 PM." It is ""
 * for everyone else, and once the doors open.
 */
export function movedLine(
  p: Pick<Plan, "status" | "moved_from">,
  viewerZone: string = browserZone(),
  locale?: string,
): string {
  if (p.status !== "scheduled" || !p.moved_from) return "";
  return `Time changed. It was ${whenText(p.moved_from, viewerZone, locale)}.`;
}

/** movedShort is movedLine for a row on Tables: "Time changed from Fri, Dec 18, 7:30 PM". */
export function movedShort(
  p: Pick<Plan, "status" | "moved_from">,
  viewerZone: string = browserZone(),
  locale?: string,
): string {
  if (p.status !== "scheduled" || !p.moved_from) return "";
  return `Time changed from ${whenText(p.moved_from, viewerZone, locale)}`;
}

/**
 * previewLine is the form's read-back of the start, said to the host:
 * "Fri, Dec 18, 7:30 PM", or with the picked zone's own clock when it
 * differs from the browser's, "Fri, Dec 18, 7:30 PM in New York, which
 * is Sat, Dec 19, 12:30 AM your time".
 */
export function previewLine(at: number, zone: string, here: string, locale?: string): string {
  const mine = whenText(at, here, locale);
  let differs = false;
  try {
    differs = offsetMs(at, here) !== offsetMs(at, zone);
  } catch {
    differs = false;
  }
  if (!differs) return mine;
  return `${whenText(at, zone, locale)} in ${zoneCity(zone)}, which is ${mine} your time`;
}

export function lengthText(minutes: number): string {
  const h = minutes / 60;
  return Number.isInteger(h) ? `${h} hours` : `${minutes} minutes`;
}

/** A plan that will not happen: its counts and places mean nothing now. */
export function isOff(p: Pick<Plan, "status">): boolean {
  return p.status === "cancelled" || p.status === "missed";
}

/** reservedText is what reserving did, from the answer: the last seat may have just gone. */
export function reservedText(p: Pick<Plan, "you">): string {
  return p.you?.state === "waiting" ? "You’re on the waitlist." : "You have a seat.";
}

/** seatsLine is the counts everyone sees (§11): "1 of 4 seats open · 2 on the waitlist". */
export function seatsLine(p: Pick<Plan, "open_seats" | "players" | "waitlist">): string {
  const open =
    p.open_seats === 0
      ? `All ${p.players} seats taken`
      : `${p.open_seats} of ${p.players} seats open`;
  return p.waitlist > 0 ? `${open} · ${p.waitlist} on the waitlist` : open;
}

/**
 * discordEventLine tells the host where the plan's Discord event stands
 * (ADR 0215 §4), "" when there is none to tell.
 */
export function discordEventLine(s: DiscordEventStatus | undefined): string {
  switch (s) {
    case "posted":
      return "It’s in the Discord server’s events, and it follows your changes here.";
    case "pending":
      return "It’s being added to the Discord server’s events.";
    case "unavailable":
      return "It couldn’t be added to the Discord server’s events. Reserving here still works.";
  }
  return "";
}

/** statusText is a plan's status as a tag. */
export function statusText(s: PlanStatus): string {
  switch (s) {
    case "scheduled":
      return "Scheduled";
    case "open":
      return "Doors open";
    case "settled":
      return "Started";
    case "cancelled":
      return "Cancelled";
    case "missed":
      return "Missed";
  }
}

/** stateText is a person's state as a tag on the list. */
export function stateText(s: RSVPState): string {
  switch (s) {
    case "seat":
      return "Seat";
    case "waiting":
      return "Waitlist";
    case "held":
      return "Held";
    case "seated":
      return "Seated";
    case "lapsed":
      return "Missed the hold";
    case "removed":
      return "Removed";
  }
}

/** youChip is the short tag a row of the Scheduled section carries for you. */
export function youChip(p: Pick<Plan, "is_host" | "you"> & { status?: PlanStatus }): string {
  if (p.status === "cancelled" || p.status === "missed") return "";
  if (p.is_host) return "Host";
  const y = p.you;
  if (!y) return "";
  if (y.state === "waiting") return `Waitlist ${y.position ?? ""}`.trim();
  if (y.state === "seat" || y.state === "held") return "Reserved";
  if (y.state === "seated") return "Seated";
  if (y.state === "saved") return "Seat saved for you";
  return "";
}

/** youLine is the sentence the page says about your place, or "". */
export function youLine(p: Plan, viewerZone?: string): string {
  const y = p.you;
  if (isOff(p)) return "";
  if (!y) return p.is_host ? "You're the host: you hold seat 1." : "";
  switch (y.state) {
    case "seat":
      return p.is_host
        ? "You're the host: you hold seat 1."
        : `You have a seat (${y.position ?? 1} of ${p.players}).`;
    case "waiting":
      return `You're number ${y.position ?? 1} on the waitlist. If a seat frees up, it's yours.`;
    case "held":
      return `Your seat is held until ${clockText(y.held_until || p.held_until, viewerZone)}.`;
    case "seated":
      return "You're sitting at this table.";
    case "lapsed":
      return "Your hold ran out. Reserve again to join the back of the waitlist.";
    case "removed":
      return "This table can't take your reservation.";
    case "saved":
      return `${p.host} saved you a seat. Take it, or decline it so it goes to the next person.`;
  }
}

/** What the viewer can do on the page, given the plan and whether they are a signed-in person. */
export interface PlanActions {
  reserve: boolean;
  leave: boolean;
  claim: boolean;
  toTable: boolean;
  cancel: boolean;
  signIn: boolean;
  /** Take or decline a seat the host saved for you (slice 9). */
  answerSaved: boolean;
  /** The host can save a seat for a friend: before the doors, with a seat free. */
  saveSeat: boolean;
}

const LIVE: ReadonlySet<PlanStatus> = new Set(["scheduled", "open"]);

export function planActions(p: Plan, person: boolean): PlanActions {
  const live = LIVE.has(p.status);
  const st = p.you?.state;
  const onList = st === "seat" || st === "waiting" || st === "held";
  return {
    signIn: !person && live,
    reserve: person && live && !p.is_host && (st === undefined || st === "lapsed"),
    leave: person && live && !p.is_host && onList,
    claim: person && p.status === "open" && st === "held",
    toTable: person && st === "seated",
    cancel: person && p.is_host === true && p.status === "scheduled",
    answerSaved: person && p.status === "scheduled" && st === "saved",
    saveSeat: person && p.is_host === true && p.status === "scheduled" && p.open_seats > 0,
  };
}

/** The name the Remove confirm asks about, for the host's list. */
export function removable(row: PlanPerson): boolean {
  return !row.host && !!row.discord_id && row.state !== "removed" && row.state !== "seated";
}

// The server's 404s about one person's place, said for a page: the table
// itself is still there (#8809).
const NOT_FOUND: Record<string, string> = {
  "not on this table's list": "That place isn’t on the list any more.",
  "no seat is saved for that person": "That seat isn’t saved any more.",
  "no such friend; you can save a seat for someone on your friends list":
    "They aren’t on your friends list any more.",
};

/** scheduleErrorLine is what a page says when a call failed. */
export function scheduleErrorLine(err: unknown): string {
  if (err instanceof LobbyApiError) {
    if (err.status === 503) return "Scheduled tables aren’t available on this server.";
    if (err.status === 404)
      return NOT_FOUND[err.message.trim()] ?? "That scheduled table isn’t there any more.";
    if (err.status === 401) return "Your sign-in ran out. Sign in again.";
    const m = err.message.trim();
    if (m) return m.charAt(0).toUpperCase() + m.slice(1) + (/[.!?]$/.test(m) ? "" : ".");
  }
  return "That didn’t work. Try again.";
}

/** The button text for the page's main action. */
export function reserveLabel(p: Plan): string {
  return p.open_seats > 0 ? L.reserveSeat : L.joinWaitlist;
}
