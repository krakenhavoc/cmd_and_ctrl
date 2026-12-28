import { get, type Writable } from "svelte/store";
import { recordClientError } from "./clientErrors";
import {
  OFFLINE_ERROR_CODE,
  offlineSendMessage,
  REWIND_NOTICE,
  UNANSWERED_ERROR_CODE,
  UNANSWERED_MESSAGE,
} from "./connectionBanner";
import { describeThrown, guardedWritable } from "./guardedStore";
import { redactSecrets, redactURL } from "./redact";
import {
  checkSessionAlive,
  currentSession,
  REMOVED_NOTICE,
  removedNotice,
  SEAT_REMOVED_MESSAGE,
  TABLE_ERROR_MESSAGE,
  TABLE_ERROR_NOTICE,
} from "./session";
import {
  CHAT_BOT_NOTICE,
  PROTOCOL_VERSION,
  uuid,
  type ActionType,
  type Frame,
  type PingPayload,
  type SeatUsePayload,
  type VisibilityPayload,
  type PongPayload,
  type ErrorPayload,
  type PaperPaymentPrompt,
  type SnapshotPayload,
  type AckPayload,
  type ChatPayload,
  type ChatKind,
  type GameView,
} from "./protocol";
import { SERVER_FULL_CODE, serverFull } from "./serverFull";
import { shareUnchanged } from "./shareUnchanged";

// "reconnecting" is the automatic-retry state after a non-deliberate
// close (network blip, server restart). Deliberate teardown via
// disconnect() lands on "disconnected" and never retries.
//
// "session_ended" is the other terminal state (#1475, per the
// owner's 2026-09-24 decision 5 on #515): the backoff ladder gave up
// asking "is the server just restarting?" and asked the server
// directly instead — GET /me came back 401, so the credential this
// socket is dialling with is gone, not merely unreachable. Nothing
// redials from here; the player has to sign in again.
//
// "table_closed" is the third (#5082, ADR 0211 §4): the table was
// archived, by an admin or the idle sweep, and refuses this socket. The
// refused upgrade reaches the browser as a bare 1006, so the client
// learns it by asking (setRefusalCheck) after a failed dial, or
// after the 1000 that closes the sockets of a table being archived.
// Nothing redials from here either.
//
// The rest of StoppedByServer is learned the same way (#8860), from
// tableRefusal.ts:
//   - "table_missing": the server has no such table. It may have been
//     deleted, or left on disk by the last boot and yet to come back.
//   - "no_seat": the table is open and this person has no seat there.
//   - "seat_lost": this tab held a seat, but the browser's shared session
//     is now somebody else's: a guest's at another table, usually.
//   - "seat_elsewhere": the person's seat is still theirs, but another
//     tab took the shared session again after this one took it back.
//   - "watch_lost", "admin_lost" (#9242): "no_seat" for someone who was
//     watching, or viewing as an admin, and never had one.
// retryNow still dials from any of them.
//
// "removed" (#9243) needs no question: the server's close says the host
// removed this seat or watcher, and no dial will be accepted again.
export type StoppedByServer =
  | "table_closed"
  | "table_missing"
  | "no_seat"
  | "seat_lost"
  | "seat_elsewhere"
  | "watch_lost"
  | "admin_lost";

export type ConnectionStatus =
  | "connecting"
  | "connected"
  | "reconnecting"
  | "disconnected"
  | "session_ended"
  | "removed"
  | StoppedByServer;

export type LogDirection = "sent" | "received" | "error" | "info";

export interface LogEntry {
  id: string;
  at: Date;
  direction: LogDirection;
  text: string;
}

// ChatMessage is the local view of a server-stamped chat frame. The
// frame `id` doubles as the message id so de-duped renders are easy;
// `at` is parsed once on receipt so the UI can format without
// re-parsing on every reactive tick.
export interface ChatMessage {
  id: string;
  authorID: string;
  authorName: string;
  text: string;
  at: Date;
  // kind / reason carry the S31 bot lines. "say" for everything a
  // human typed. See botChat.ts for what the UI does with them.
  kind: ChatKind;
  reason: string;
}

// CHAT_LOG_LIMIT caps the number of messages retained client-side. Old
// entries fall off the front of the log; chat history is ephemeral
// and not part of crash recovery.
const CHAT_LOG_LIMIT = 200;

// WS_LOG_LIMIT caps the protocol log ring buffer. This buffer is what
// an in-app bug report attaches (ADR 0017 §7), so it is sized to match
// the report's own cap — a smaller window here would silently truncate
// reports, and a larger one would be trimmed server-side anyway.
export const WS_LOG_LIMIT = 200;

// connectLogLine is the "connected" entry in the protocol log. The
// socket URL carries the session token as ?token= (browsers can't set
// headers on a WebSocket upgrade), and this log is inlined into
// GitHub issues by the bug-report button — so the URL is redacted
// here, at the source, rather than trusted to a later filter (#721).
// Host, path, game and player survive: they are what triage needs.
export function connectLogLine(url: string): string {
  return `connected to ${redactURL(url)}`;
}

// FRAME_LOG_LIMIT caps the dev frame inspector's ring buffer. A busy
// four-player turn is a few dozen frames, so 500 covers "what just
// happened" without letting a long game grow the heap unbounded.
export const FRAME_LOG_LIMIT = 500;

// FrameRecord is one raw WebSocket frame captured for the dev frame
// inspector (docs/decisions/0023-develop-environment.md). Recording is
// off unless a dev deployment turns it on via setFrameRecording, so
// production pays one boolean check per frame and nothing else.
export interface FrameRecord {
  // "in" is server -> client, "out" is client -> server.
  dir: "in" | "out";
  at: number;
  kind: string;
  // Frame id, for correlating an outbound action with the snapshot or
  // error it produced.
  id: string;
  // Snapshot sequence number, when the frame carries one.
  seq?: number;
  // Serialised size, so an unexpectedly fat snapshot is visible.
  bytes: number;
  // The parsed frame, for the detail pane.
  frame: unknown;
}

// ERROR_TOAST_TTL_MS is how long a server error sticks in the
// lastError store before auto-clearing. Long enough to read, short
// enough that an unread error doesn't stay on screen indefinitely.
const ERROR_TOAST_TTL_MS = 5000;

// Automatic-reconnect backoff bounds: first retry after ~500ms,
// doubling per consecutive failure, capped at 30s, retried forever.
export const RECONNECT_BASE_MS = 500;
export const RECONNECT_CAP_MS = 30_000;

// reconnectDelayMs computes the delay before reconnect attempt
// `attempt` (0-based): exponential in the attempt count, capped at
// RECONNECT_CAP_MS, with half-jitter — the result lands uniformly in
// [nominal/2, nominal] so four clients dropped by the same server
// restart don't stampede back in lockstep, while still honouring a
// meaningful minimum wait. `rand` is injectable for tests.
export function reconnectDelayMs(attempt: number, rand: () => number = Math.random): number {
  const nominal = Math.min(RECONNECT_CAP_MS, RECONNECT_BASE_MS * 2 ** attempt);
  return Math.floor(nominal / 2 + rand() * (nominal / 2));
}

// DEAD_SESSION_CHECK_AFTER_FAILURES is how many consecutive failed
// dials the ladder serves before it stops guessing and asks the
// server directly whether this session is still good (#1475, per the
// owner's 2026-09-24 decision 5 on #515). Small enough to catch a
// revoked or expired session quickly; large enough that one ordinary
// drop — the close that opens every reconnect, deploy included —
// never fires a network call nobody asked for.
export const DEAD_SESSION_CHECK_AFTER_FAILURES = 3;

// Close codes the server sends on purpose. They used to share one
// terminal branch, which is the whole of #518: hub.Shutdown writes
// CLOSE_GOING_AWAY on every `systemctl restart`, the game outlives the
// process (ADR 0041), and the client hung up on it for good.
export const CLOSE_NORMAL = 1000;
export const CLOSE_GOING_AWAY = 1001;

// SESSION_REVOKED_REASON is the server's reason on the 1000 it closes a
// person's sockets with when they sign out everywhere or an admin revokes
// their sessions (ws.SessionRevokedReason).
export const SESSION_REVOKED_REASON = "session revoked";

// isTerminalClose reports whether a server-initiated close means "stop
// dialling" (ADR 0044 decision 2).
//
// Only 1000 does. hub.EvictGame sends it when the game is deleted, and
// a session revocation sends it when the credential the socket
// authenticated with is gone — redialling either one is dialling for
// something that is not there any more.
//
// 1001 "server shutting down" is a deploy, and a deploy is exactly the
// case the backoff ladder below was written for: the process goes away
// for 15-60s and the table comes back with it. Everything else — a
// network blip, a crash, a rejected upgrade that surfaces as 1006 —
// keeps retrying as it always did.
//
// Deliberate teardown from THIS side does not reach here at all:
// disconnect() nulls the socket first, so its close event is ignored.
export function isTerminalClose(code: number): boolean {
  return code === CLOSE_NORMAL;
}

// RESENT_ACTIONS are sent again by the client once it is back: a setting on
// every connection, a sideboarding deck by its sheet (#9130), the play-or-draw choice by
// PlayFirstPick (#9374). So a lost one is no news to the player.
const RESENT_ACTIONS: ReadonlySet<ActionType> = new Set<ActionType>([
  "set_auto_answers",
  "set_trigger_order_preference",
  "set_match_deck",
  "choose_play_first",
]);

// CLOSE_ADMIN_MODE_CHANGED is the server's close when a person's admin
// mode was switched (or lapsed) and this socket's admin bit is now wrong
// (ADR 0112 §2 item 5, hub.RebindUserSessions). It is not terminal, but
// it is not an ordinary drop either: redialling the same binding blind
// can ask for one only an admin may hold (another seat, the seatless
// unfiltered view), the server refuses that upgrade, the browser sees
// only a 1006, and the ladder retries it forever. So the client asks
// GET /me first, through the handler setAdminModeHandler installs, and
// then reconnects, or leaves for the Lobby when its binding was
// admin-only.
export const CLOSE_ADMIN_MODE_CHANGED = 4001;

// Application heartbeats detect a half-open TCP connection faster than
// the operating system's retransmission timeout (#3047). The custom close
// code keeps a local timeout on the ordinary retry path; 1000 is terminal.
const HEARTBEAT_INTERVAL_MS = 5_000;
const HEARTBEAT_TIMEOUT_MS = HEARTBEAT_INTERVAL_MS * 2;
const HEARTBEAT_LATE_MS = 1_000;
const CLOSE_HEARTBEAT_TIMEOUT = 4002;

// DIAL_TIMEOUT_MS is how long one dial may go without opening before it
// counts as failed (#8776). A browser waits minutes on a network that
// drops packets silently, and the ladder only moves when a socket closes.
export const DIAL_TIMEOUT_MS = 10_000;

// DIAL_GRACE_MS is how old a dial must be before "Try now", or coming
// back to the tab, replaces it. A younger one is an ordinary dial in
// progress, and replacing it on every press would never let it open.
export const DIAL_GRACE_MS = 2_000;

/**
 * Calls fn when the network comes back or the tab is shown: the moments a
 * player is looking at a dropped connection (#8777, #8827). Returns the
 * undo. Shared with the draft socket.
 */
export function onWake(fn: () => void): () => void {
  const handler = (): void => {
    if (typeof document === "undefined" || !document.hidden) fn();
  };
  const doc = typeof document === "undefined" ? null : document;
  const win = typeof window === "undefined" ? null : window;
  doc?.addEventListener("visibilitychange", handler);
  win?.addEventListener?.("online", handler);
  return () => {
    doc?.removeEventListener("visibilitychange", handler);
    win?.removeEventListener?.("online", handler);
  };
}

// AdminModeHandler is that handler: "reconnect" dials now, "leave"
// stops for good, and "retry" (GET /me did not answer) waits a rung of
// the backoff ladder and asks again, never dialling in between.
export type AdminModeHandler = () => Promise<"reconnect" | "leave" | "retry">;

// RefusalCheck asks the server why it would not have this client (#5082,
// #8860): a status to stop on for a definite answer, "unknown" otherwise.
// `refused` is true after a dial that never opened, false after a 1000.
// The Game route installs tableRefusal.ts's for its game.
export type RefusalCheck = (refused: boolean) => Promise<StoppedByServer | "unknown">;

// SESSION_TOKEN_PARAM is the query parameter that carries the session
// token on a WS upgrade — browsers cannot set headers on a WebSocket
// handshake, so gameURL.ts bakes it into the URL.
export const SESSION_TOKEN_PARAM = "token";

// withSessionToken returns `url` with the session token parameter set
// to `token`, which is how a dial picks up a session that changed
// after the URL was built (#518).
//
// A missing token leaves the URL untouched: the captured string is
// still the best guess available, and a spectator dial legitimately
// carries no credential. So does a URL the platform will not parse —
// dialling a stale token 401s and retries, while dialling a mangled
// URL fails forever.
export function withSessionToken(url: string, token: string | null | undefined): string {
  if (!token) return url;
  try {
    const parsed = new URL(url);
    // The common case: the captured URL already carries this exact
    // token. Returned verbatim rather than re-serialised, so a dial
    // that changes nothing cannot change the string either.
    if (parsed.searchParams.get(SESSION_TOKEN_PARAM) === token) return url;
    parsed.searchParams.set(SESSION_TOKEN_PARAM, token);
    return parsed.toString();
  } catch {
    return url;
  }
}

// guardedWritable / describeThrown moved to guardedStore.ts (#720).
// svelte/store's `subscriber_queue` is module-GLOBAL, so guarding only
// GameClient's stores — which is all #284 did — protects nothing: a
// throw from a subscriber on `settings`, `targeting` or any other
// store stalls these guarded stores just as thoroughly. The guard
// belongs to every store in the app, so it lives in one place now.

// GameClient wraps a WebSocket with the v0 protocol and exposes reactive
// Svelte stores for UI binding. As of S03 it understands `ping`/`pong`,
// `error`, and `snapshot` frames. `action` frames (client → server) are
// sent by the caller via sendAction; they are not yet exposed via a
// typed helper surface because the S05+ play UI hasn't landed.
export class GameClient {
  readonly status: Writable<ConnectionStatus> = guardedWritable("disconnected", "status");
  readonly log: Writable<LogEntry[]> = guardedWritable([], "log");
  // snapshot is the latest GameView received from the server, or null
  // before the initial snapshot arrives. Updated on every snapshot
  // frame; UI components subscribe to it for the authoritative game
  // state. The snapshot sequence number is tracked separately so
  // consumers that care about ordering don't have to derive it.
  readonly snapshot: Writable<GameView | null> = guardedWritable(null, "snapshot");
  readonly lastSeq: Writable<number> = guardedWritable(0, "lastSeq");
  // lastAck is the newest `ack` the server sent (ADR 0122 §6.4): the id
  // of an action frame this client sent and the seq of the state it
  // produced. The ack follows that state's snapshot, so a reader that
  // sees an ack for its frame knows the snapshot at `seq` or later is
  // on screen. #3343 reads it to tell when an automatic pass has
  // actually landed (the chip's Undo must not point at an earlier
  // action).
  readonly lastAck: Writable<{ id: string; seq: number } | null> = guardedWritable(null, "lastAck");
  // frames is the dev frame inspector's ring buffer. Empty and never
  // written unless setFrameRecording(true) has been called, which
  // only happens on a dev deployment with the frame_inspector feature
  // enabled — see lib/env.ts.
  readonly frames: Writable<FrameRecord[]> = guardedWritable([], "frames");
  // chat is the rolling list of server-stamped chat messages received
  // on this connection. Capped to CHAT_LOG_LIMIT entries; older
  // messages drop off the front. Chat is ephemeral — a fresh connect
  // always starts with an empty log.
  readonly chat: Writable<ChatMessage[]> = guardedWritable([], "chat");
  // lastError holds the most recent error frame received from the
  // server. Routes subscribe to render a toast / banner so users
  // can see why an action was rejected (the v0 protocol replies
  // with error frames addressed only to the originating client).
  // Auto-cleared after ERROR_TOAST_TTL_MS so a stale error doesn't
  // sit forever; a new error replaces the old one immediately.
  readonly lastError: Writable<{
    code: string;
    message: string;
    at: Date;
    missing?: string[];
    cardID?: string;
    // #1063: the attack-tax refusal's whole price as a cost string
    // ("{2}{2}"), or a block refusal's stable reason token — whichever
    // the error frame's `reason` field carries for this code. See
    // ErrorPayload.reason (protocol.ts).
    reason?: string;
    // #3855: a paper_payment_required frame's shortfall.
    paperPayment?: PaperPaymentPrompt;
    // #1533: the id of the action frame this error answers — the
    // server echoes the refused frame's id on its error frame, and
    // sendAction returns it. Lets a caller claim the refusal of ITS
    // action rather than whatever was refused last (the attack-with-all
    // pickers). Absent for a client-side error (offline).
    replyTo?: string;
  } | null> = guardedWritable(null, "lastError");
  // droppedFrames is published with the first snapshot after a reconnect:
  // the ids of the action frames the old socket died without an answer to
  // (no ack, no error). Each may or may not have reached the table. A new
  // set every time, empty when nothing was in flight, and null before the
  // first reconnect.
  readonly droppedFrames: Writable<ReadonlySet<string> | null> = guardedWritable(
    null,
    "droppedFrames",
  );
  // reconnectAttempt is how many automatic reconnects have been
  // scheduled since the last successful open, and 0 whenever the
  // socket is up or the client was torn down deliberately. The ladder
  // used to count privately and retry forever in silence; this is the
  // number a "reconnecting (attempt 3)" banner reads (#518, rendered
  // by #519).
  readonly reconnectAttempt: Writable<number> = guardedWritable(0, "reconnectAttempt");
  // rewindNotice publishes the "the table rewound" toast (#523, ADR
  // 0044 decision 5): set only when a snapshot's restore generation
  // changed AND its seq is lower than the highest seq this client had
  // already rendered — a real rewind, never an ordinary generation
  // bump that landed at or after what was already shown. Auto-clears
  // on its own timer, same shape as lastError, so it never lingers.
  readonly rewindNotice: Writable<{ message: string; at: Date } | null> = guardedWritable(
    null,
    "rewindNotice",
  );
  // usedElsewhere is true while another tab or device of this seat is the
  // one a person used last, so this one passes nothing by itself (#9317,
  // seatUse.ts). False until the server says so.
  readonly usedElsewhere: Writable<boolean> = guardedWritable(false, "usedElsewhere");
  // tab names this page to the server, across its reconnects. It is kept
  // nowhere else: a reload is a new name.
  private readonly tab = uuid();
  private usedAt: number | null = null;
  // freshSocket is true from an open until its first snapshot.
  private freshSocket = false;
  private errorClearTimer: ReturnType<typeof setTimeout> | null = null;
  private rewindNoticeClearTimer: ReturnType<typeof setTimeout> | null = null;

  private socket: WebSocket | null = null;
  private heartbeatTimer: ReturnType<typeof setInterval> | null = null;
  private visibilityChangeHandler: (() => void) | null = null;
  // dialTimer fails a dial that never opens, and dialedAt is when the
  // current one began (#8776).
  private dialTimer: ReturnType<typeof setTimeout> | null = null;
  private dialedAt = 0;
  // stopWake undoes onWake; set from connect() until the client stops
  // for good (#8777).
  private stopWake: (() => void) | null = null;
  private lastInboundAt = 0;
  // pingUnanswered is whether a heartbeat ping went out with nothing back
  // since, and lastBeatAt is when the heartbeat last ran.
  private pingUnanswered = false;
  private lastBeatAt = 0;
  // highestSeq tracks the largest `seq` seen so far, WITHIN the
  // current restore generation (#523, ADR 0044 decision 5). The
  // protocol guarantees seq is monotonically non-decreasing only
  // within one generation; a duplicate is possible during a
  // join-while-action race and is treated as a no-op state refresh
  // (same state, same seq). Reset on setURL / connect (a deliberate
  // switch to a different game or a fresh mount) and, within
  // dispatchFrame, explicitly whenever a snapshot's `generation`
  // differs from `this.generation` — NOT reset on every socket open
  // any more. See `generation` below for why.
  private highestSeq = 0;
  // generation is the restore generation of the last snapshot this
  // client rendered, or null before the first one. It persists across
  // a reconnect to the SAME game (unlike highestSeq's old behaviour)
  // so that when the first post-reconnect snapshot arrives, dispatchFrame
  // can tell a genuine rewind (generation changed, seq went backwards)
  // apart from an ordinary resumed connection (generation unchanged).
  // Reset only by resetSnapshotTracking, i.e. a deliberate setURL/connect.
  private generation: number | null = null;
  // reconnectTimer is the pending automatic-reconnect timeout, or
  // null when none is scheduled. Non-null doubles as the "we are in
  // a retry loop" flag; deliberate disconnect()/connect() cancel it.
  private reconnectTimer: ReturnType<typeof setTimeout> | null = null;
  // reconnectAttempts counts consecutive failed opens since the last
  // successful one — the exponent for the backoff ladder.
  private reconnectAttempts = 0;
  // reconnectGeneration increments every time the backoff ladder is
  // reset for real — a successful open, or a deliberate connect() /
  // disconnect() — never on a mere failed dial. A dead-session check
  // captures it before making its network call; if it no longer
  // matches when the check resolves, the world has moved on (the
  // socket came back, or the client was torn down) and the stale
  // verdict is discarded rather than acted on.
  private reconnectGeneration = 0;
  // sessionCheckDone / sessionCheckInFlight bound the dead-session
  // probe to one ANSWER per failure streak: done once the server has
  // said alive or dead (#8778: "unknown" is a server still down, so the
  // next failed dial asks again, at the ladder's pace), and in-flight
  // while its fetch is still out (so two probes never race). Both are
  // cleared alongside reconnectAttempts on the next successful open,
  // so a fresh run of failures after a healthy stretch gets a fresh
  // probe.
  private sessionCheckDone = false;
  private sessionCheckInFlight = false;
  // adminModeHandler is consulted after a 4001 close, and adminRecheck
  // is set from that close until the next successful open: while it is
  // set, every rung of the ladder asks the handler before it dials.
  private adminModeHandler: AdminModeHandler | null = null;
  private adminRecheck = false;
  // refusalCheck is asked after a dial that never opened and after a
  // terminal 1000 (#5082); refusalCheckInFlight keeps it to one question
  // at a time. Cleared, like the dead-session probe's, on every reset of
  // the ladder.
  private refusalCheck: RefusalCheck | null = null;
  private refusalCheckInFlight = false;
  // unanswered holds the action frames sent on this socket that the server
  // has neither acked nor refused, and whether losing one is worth telling
  // the player. dropped is the last socket's, from the reconnect until its
  // first snapshot.
  private unanswered = new Map<string, { tell: boolean }>();
  private dropped: Map<string, { tell: boolean }> | null = null;
  // actionsSent counts action frames that left the socket. A timed
  // bluff (#1307) reads it to tell whether the viewer did anything
  // while it was waiting, whichever of the many send paths they used.
  private sentActions = 0;
  // actionCount is actionsSent as a store, for a reader that must re-run
  // when the viewer acts (#3343: the auto-pass chip drops its Undo the
  // moment anything else is sent).
  readonly actionCount: Writable<number> = guardedWritable(0, "actionCount");
  get actionsSent(): number {
    return this.sentActions;
  }
  // recordFrames gates every capture. Kept as a plain boolean rather
  // than reading a store per frame so the disabled path is a single
  // branch on the hot receive loop.
  private recordFrames = false;

  constructor(private url: string) {}

  // setAdminModeHandler installs what a 4001 close asks before the
  // client dials again (CLOSE_ADMIN_MODE_CHANGED). With none, a 4001 is
  // an ordinary drop, as it was before ADR 0112.
  setAdminModeHandler(fn: AdminModeHandler | null): void {
    this.adminModeHandler = fn;
  }

  // setRefusalCheck installs what the client asks when a dial fails
  // or the server closes the socket with 1000 (#5082). With none, both
  // behave as they did before ADR 0211: a failed dial climbs the ladder
  // and a 1000 lands on "disconnected".
  setRefusalCheck(fn: RefusalCheck | null): void {
    this.refusalCheck = fn;
  }

  // setFrameRecording turns raw frame capture on or off. Callers are
  // responsible for only enabling it when the server reports the
  // frame_inspector dev feature; this method itself is unprivileged
  // (it reveals nothing the client did not already send or receive).
  // Turning it off clears the buffer so a captured game state does not
  // linger in memory after the drawer is closed.
  setFrameRecording(on: boolean): void {
    this.recordFrames = on;
    if (!on) {
      this.frames.set([]);
    }
  }

  // clearFrames empties the ring buffer without changing the
  // recording state — the inspector's "clear" button.
  clearFrames(): void {
    this.frames.set([]);
  }

  private recordFrame(dir: FrameRecord["dir"], frame: Frame, serialised: string): void {
    if (!this.recordFrames) return;
    const seq = (frame.payload as { seq?: unknown } | undefined)?.seq;
    const rec: FrameRecord = {
      dir,
      at: Date.now(),
      kind: String(frame.kind ?? "?"),
      id: String(frame.id ?? ""),
      seq: typeof seq === "number" ? seq : undefined,
      bytes: serialised.length,
      frame,
    };
    this.frames.update((prev) => {
      const next = [...prev, rec];
      return next.length > FRAME_LOG_LIMIT ? next.slice(-FRAME_LOG_LIMIT) : next;
    });
  }

  // setURL swaps the target URL. Does not affect an already-open
  // socket — callers who want the new URL to take effect should
  // disconnect() + connect() after setting. Exposed so route
  // components can rebuild the WS URL on session change without
  // throwing away the GameClient instance and its subscribers.
  //
  // Retargeting (game A → game B) invalidates the seq watermark and
  // the rendered snapshot: game B starts its own seq numbering, and
  // without the reset every one of its snapshots would be dropped as
  // "out of order" while the board kept showing game A's state under
  // a green "connected" tag. (App.svelte's {#key gameID} remount is
  // the second belt for the same failure mode.)
  setURL(url: string): void {
    this.url = url;
    this.resetSnapshotTracking();
  }

  connect(): void {
    if (this.socket) {
      return;
    }
    // A deliberate connect supersedes any scheduled auto-reconnect
    // and restarts the backoff ladder and seq watermark fresh.
    this.cancelReconnect();
    this.resetReconnectAttempts();
    this.resetSnapshotTracking();
    this.status.set("connecting");
    this.watchForWake();
    this.open();
  }

  // open dials the socket and installs listeners. Shared by the
  // deliberate connect() path and the automatic-reconnect timer;
  // status is set by the caller ("connecting" vs "reconnecting").
  private open(): void {
    // Resolved per dial, not per mount. `this.url` was built when the
    // route mounted and gameURL.ts baked the session token of that
    // moment into it; the reconnect ladder can easily outlive that
    // token. Re-reading the session store here is what lets a retry
    // after a deploy present the credential the new process will
    // actually accept, and picks up a session refreshed in another
    // tab (#518). The URL is captured in this closure so the log line
    // and the socket can never disagree about what was dialled.
    const url = this.dialURL();
    const socket = new WebSocket(url);
    this.socket = socket;
    this.armDialTimeout(socket);

    // Each listener captures `socket` in its closure and ignores events
    // from any socket other than the currently active one. Without this
    // guard, a previous socket's async close event can fire after a new
    // socket has already been assigned during reconnect, silently
    // nulling out the live socket.
    const isCurrent = (): boolean => this.socket === socket;
    // opened tells a dial the server refused (a bare 1006 before any
    // open, which is how a browser reports a refused upgrade) from a
    // connection that dropped after it was up (#5082).
    let opened = false;

    socket.addEventListener("open", () => {
      if (!isCurrent()) return;
      opened = true;
      this.freshSocket = true;
      this.clearDialTimeout();
      this.status.set("connected");
      this.clearOfflineError();
      this.resetReconnectAttempts();
      this.startHeartbeat(socket);
      if (this.generation !== null) {
        this.dropped = new Map([...(this.dropped ?? []), ...this.unanswered]);
        this.unanswered.clear();
      }
      // ADR 0162 §2: once on connect, so the server knows from the
      // start whether this tab is in front.
      this.sendVisibility(socket);
      // #523: this used to unconditionally zero highestSeq here, on
      // every open including automatic reconnects to the same URL —
      // because a server restart restarts seq from an earlier value,
      // and without SOME reset a rewound snapshot would look like a
      // dropped frame and get ignored. That masking worked, but only
      // by accident: it also meant the guard below was toothless for
      // one whole connection after every reconnect, and "fixing" that
      // by making the watermark durable would have permanently wedged
      // every rewound game against a stale board (see docs/protocol.md
      // and ADR 0044 decision 5).
      //
      // The real fix is explicit: dispatchFrame now tracks `generation`
      // (persists across a reconnect, unlike the old highestSeq reset)
      // and treats a generation CHANGE as the signal to discard and
      // re-render, regardless of highestSeq. That is a correct trigger
      // even when highestSeq is left exactly as it was — a genuine
      // rewind always shows up as a generation change, and within an
      // UNCHANGED generation seq is guaranteed non-decreasing, so there
      // is nothing left for a blind reset here to protect against.
      // Deliberately not resetting highestSeq on open any more.
      this.append("info", connectLogLine(url));
    });

    socket.addEventListener("message", (ev: MessageEvent<unknown>) => {
      if (!isCurrent()) return;
      // Any inbound frame proves the connection is alive, even if its
      // contents are malformed or not a frame this client understands.
      this.lastInboundAt = Date.now();
      this.pingUnanswered = false;
      this.handleMessage(ev.data);
    });

    socket.addEventListener("close", (ev: CloseEvent) => {
      if (!isCurrent()) return;
      this.clearDialTimeout();
      this.stopHeartbeat();
      // Deliberate teardown (disconnect()) nulls this.socket before
      // closing, so a close event that reaches this point was not
      // requested by this client. Of the server's own deliberate
      // closes only 1000 is terminal — see isTerminalClose. 1001 is a
      // deploy, and ADR 0041 persists and restores the game across
      // one, so it takes the retry ladder like any other drop.
      this.socket = null;
      if (isTerminalClose(ev.code)) {
        this.append(
          "info",
          `socket closed by server (${ev.code}${ev.reason ? `: ${ev.reason}` : ""})`,
        );
        switch (ev.reason) {
          // #2785, #9243: the host removed this seat or this watcher.
          case SEAT_REMOVED_MESSAGE:
            removedNotice.set(REMOVED_NOTICE);
            this.stopOn("removed");
            return;
          // ADR 0244: the server closed this table after an error on it,
          // and answers for it as for any table it doesn't have loaded.
          case TABLE_ERROR_MESSAGE:
            removedNotice.set(TABLE_ERROR_NOTICE);
            this.stopOn("table_missing");
            return;
          case SESSION_REVOKED_REASON:
            this.stopOn("session_ended");
            return;
        }
        this.status.set("disconnected");
        // #5082: archiving a table closes its sockets with this same
        // 1000 as deleting one does. Ask which it was, so a closed table
        // says so instead of offering a Reconnect that would be refused.
        this.checkRefusal(false);
        return;
      }
      this.append("info", `socket closed (${ev.code}${ev.reason ? `: ${ev.reason}` : ""})`);
      if (ev.code === CLOSE_ADMIN_MODE_CHANGED && this.adminModeHandler) {
        this.adminRecheck = true;
        this.status.set("reconnecting");
        this.recheckAdminMode();
        return;
      }
      this.scheduleReconnect();
      // #5082, #8860: a dial that never opened may be the server's
      // refusal. Asked alongside the ladder, as the dead-session probe is.
      if (!opened) this.checkRefusal(true);
    });

    socket.addEventListener("error", () => {
      if (!isCurrent()) return;
      this.append("error", "socket error");
    });
  }

  // armDialTimeout gives up on `socket` if it has not opened in
  // DIAL_TIMEOUT_MS and takes the ordinary failed-dial path (#8776).
  private armDialTimeout(socket: WebSocket): void {
    this.clearDialTimeout();
    this.dialedAt = Date.now();
    this.dialTimer = setTimeout(() => {
      this.dialTimer = null;
      if (this.socket !== socket || socket.readyState !== WebSocket.CONNECTING) return;
      this.append("info", "dial timed out");
      this.abandonDial(socket);
      this.scheduleReconnect();
      this.checkRefusal(true);
    }, DIAL_TIMEOUT_MS);
  }

  private clearDialTimeout(): void {
    if (this.dialTimer === null) return;
    clearTimeout(this.dialTimer);
    this.dialTimer = null;
  }

  // abandonDial drops a socket that has not opened. The field is nulled
  // first, so its close event is ignored.
  private abandonDial(socket: WebSocket): void {
    this.clearDialTimeout();
    this.socket = null;
    socket.close();
  }

  // dropStaleDial abandons a dial older than DIAL_GRACE_MS that still has
  // not opened, and reports whether no socket is left in the way.
  private dropStaleDial(): boolean {
    const socket = this.socket;
    if (!socket) return true;
    if (socket.readyState !== WebSocket.CONNECTING) return false;
    if (Date.now() - this.dialedAt < DIAL_GRACE_MS) return false;
    this.abandonDial(socket);
    return true;
  }

  // watchForWake retries at once when the network comes back or the tab
  // is shown again (#8777), instead of serving out a wait of up to
  // RECONNECT_CAP_MS while the player looks at the banner. It acts only
  // while the client is reconnecting: an open socket has its heartbeat.
  private watchForWake(): void {
    this.stopWake ??= onWake(() => {
      const waiting = this.reconnectTimer !== null;
      if (!waiting && !(this.socket && this.dropStaleDial())) return;
      this.cancelReconnect();
      this.status.set("reconnecting");
      this.append("info", "back in front or online: reconnecting now");
      this.redial();
    });
  }

  private stopWatchingForWake(): void {
    this.stopWake?.();
    this.stopWake = null;
  }

  private startHeartbeat(socket: WebSocket): void {
    this.stopHeartbeat();
    this.lastInboundAt = Date.now();
    this.pingUnanswered = false;

    if (typeof document !== "undefined") {
      this.visibilityChangeHandler = () => {
        if (this.socket !== socket) return;
        this.sendVisibility(socket);
        if (document.hidden) {
          this.clearHeartbeatTimer();
          return;
        }
        // Hidden tabs may miss the whole timer window while idle. Treat
        // visibility as a fresh liveness window and send a ping if needed;
        // the ordinary timeout still detects a dead socket after it returns.
        this.lastInboundAt = Math.max(this.lastInboundAt, Date.now() - HEARTBEAT_INTERVAL_MS);
        this.checkHeartbeat(socket);
        this.scheduleHeartbeat(socket);
      };
      document.addEventListener("visibilitychange", this.visibilityChangeHandler);
    }

    this.scheduleHeartbeat(socket);
  }

  private clearHeartbeatTimer(): void {
    if (this.heartbeatTimer === null) return;
    clearInterval(this.heartbeatTimer);
    this.heartbeatTimer = null;
  }

  private stopHeartbeat(): void {
    this.clearHeartbeatTimer();
    if (this.visibilityChangeHandler !== null && typeof document !== "undefined") {
      document.removeEventListener("visibilitychange", this.visibilityChangeHandler);
    }
    this.visibilityChangeHandler = null;
  }

  private scheduleHeartbeat(socket: WebSocket): void {
    this.clearHeartbeatTimer();
    if (
      this.socket !== socket ||
      socket.readyState !== WebSocket.OPEN ||
      (typeof document !== "undefined" && document.hidden)
    ) {
      return;
    }
    this.lastBeatAt = Date.now();
    this.heartbeatTimer = setInterval(() => this.checkHeartbeat(socket), HEARTBEAT_INTERVAL_MS);
  }

  private checkHeartbeat(socket: WebSocket): void {
    if (this.socket !== socket) return;
    if (socket.readyState !== WebSocket.OPEN) {
      this.clearHeartbeatTimer();
      return;
    }
    if (typeof document !== "undefined" && document.hidden) {
      this.clearHeartbeatTimer();
      return;
    }

    const now = Date.now();
    // A beat that ran late was held up by a busy page, and a pong may be
    // waiting behind it, so it gives the ping one more beat.
    const late = now - this.lastBeatAt > HEARTBEAT_INTERVAL_MS + HEARTBEAT_LATE_MS;
    this.lastBeatAt = now;
    const silenceMs = now - this.lastInboundAt;
    // Silence alone proves nothing: a pong that lands just after a beat
    // leaves the next one under the interval, with no ping sent, and the
    // one after that at the timeout. Only an unanswered ping is a dead
    // server.
    if (silenceMs >= HEARTBEAT_TIMEOUT_MS && this.pingUnanswered && !late) {
      this.stopHeartbeat();
      this.socket = null;
      socket.close(CLOSE_HEARTBEAT_TIMEOUT, "heartbeat timeout");
      this.append("info", "socket heartbeat timed out");
      this.scheduleReconnect();
      return;
    }
    if (silenceMs >= HEARTBEAT_INTERVAL_MS) {
      this.pingUnanswered = true;
      this.sendPing("heartbeat");
    }
  }

  private scheduleReconnect(): void {
    if (this.reconnectTimer !== null) return;
    this.status.set("reconnecting");
    const delay = reconnectDelayMs(this.reconnectAttempts);
    this.reconnectAttempts += 1;
    this.reconnectAttempt.set(this.reconnectAttempts);
    this.append("info", `reconnecting in ${delay}ms (attempt ${this.reconnectAttempts})`);
    this.maybeCheckDeadSession();
    this.reconnectTimer = setTimeout(() => {
      this.reconnectTimer = null;
      // A deliberate connect() may have raced the timer; don't stack
      // a second socket on top of it.
      if (this.socket) return;
      this.redial();
    }, delay);
  }

  // redial is one rung of the ladder: ask the 4001 handler first when one
  // is pending, otherwise dial.
  private redial(): void {
    if (this.adminRecheck) {
      this.recheckAdminMode();
      return;
    }
    this.open();
  }

  // recheckAdminMode asks the 4001 handler, then acts on its verdict
  // (CLOSE_ADMIN_MODE_CHANGED). A verdict that comes back after the
  // world moved on (a deliberate connect() or disconnect(), or a socket
  // already open) is dropped, as the dead-session probe's is.
  private recheckAdminMode(): void {
    const handler = this.adminModeHandler;
    if (!handler) {
      this.adminRecheck = false;
      this.open();
      return;
    }
    const generation = this.reconnectGeneration;
    void handler()
      .catch(() => "retry" as const)
      .then((verdict) => {
        if (generation !== this.reconnectGeneration || this.socket || !this.adminRecheck) return;
        if (verdict === "leave") {
          this.adminRecheck = false;
          this.cancelReconnect();
          this.append(
            "info",
            "admin mode changed: this connection needs admin mode; not reconnecting",
          );
          this.status.set("disconnected");
          return;
        }
        if (verdict === "retry") {
          this.append("info", "admin mode changed: could not ask the server yet");
          this.scheduleReconnect();
          return;
        }
        this.append("info", "admin mode changed: reconnecting");
        this.open();
      });
  }

  // maybeCheckDeadSession fires the #1475 probe once a streak of
  // failed dials reaches DEAD_SESSION_CHECK_AFTER_FAILURES, and runs
  // ALONGSIDE the backoff ladder rather than instead of it — a server
  // that is only restarting must keep being retried at full speed
  // while the probe is in flight, so this never delays or cancels the
  // reconnect timer scheduleReconnect just set. Only a definite "dead"
  // verdict changes anything, from inside the probe's own resolution.
  private maybeCheckDeadSession(): void {
    if (this.sessionCheckDone || this.sessionCheckInFlight) return;
    if (this.reconnectAttempts < DEAD_SESSION_CHECK_AFTER_FAILURES) return;
    this.sessionCheckInFlight = true;
    const generation = this.reconnectGeneration;
    void checkSessionAlive().then((result) => {
      // Stale: a successful open or a deliberate connect()/disconnect()
      // happened while the fetch was out. Whatever it found no longer
      // describes the world this client is in.
      if (generation !== this.reconnectGeneration) return;
      this.sessionCheckInFlight = false;
      this.sessionCheckDone = result !== "unknown";
      if (result === "dead") {
        this.append("info", "session check: server says 401 — the session is gone");
        this.stopOn("session_ended");
        return;
      }
      this.append("info", `session check: ${result} — keeping the reconnect ladder`);
    });
  }

  // checkRefusal asks the installed RefusalCheck why the server would not
  // have this client (#5082, #8860) and, on a definite answer, stops on
  // it. It runs alongside the reconnect ladder, never in place of it:
  // "unknown" and a failed question change nothing. A verdict that comes
  // back after the ladder was reset (a successful open, a deliberate
  // connect() or disconnect()) is dropped, as the dead-session probe's is.
  private checkRefusal(refused: boolean): void {
    const check = this.refusalCheck;
    if (!check || this.refusalCheckInFlight) return;
    this.refusalCheckInFlight = true;
    const generation = this.reconnectGeneration;
    void check(refused)
      .catch(() => "unknown" as const)
      .then((why) => {
        if (generation !== this.reconnectGeneration) return;
        this.refusalCheckInFlight = false;
        if (why === "unknown") return;
        this.append("info", `table check: ${why}, not reconnecting`);
        this.stopOn(why);
      });
  }

  // stopOn ends the ladder on a status only the player can leave. It
  // closes any live socket the same way disconnect() does, so a close
  // event that socket still delivers is ignored (isCurrent() is keyed off
  // `this.socket`) rather than scheduling one more reconnect.
  private stopOn(status: StoppedByServer | "session_ended" | "removed"): void {
    this.cancelReconnect();
    this.clearDialTimeout();
    this.stopWatchingForWake();
    this.stopHeartbeat();
    const socket = this.socket;
    this.socket = null;
    this.status.set(status);
    socket?.close();
  }

  // resetReconnectAttempts zeroes the backoff exponent and the store
  // the UI reads off it, and — since #1475 — the dead-session probe's
  // own bookkeeping and generation counter. The three must move
  // together: a stale attempt count on a healthy connection is a
  // banner that lies, and a probe left "in flight" or "done" from a
  // previous failure streak would either never fire again or fire on
  // top of a connection that has since recovered.
  private resetReconnectAttempts(): void {
    this.reconnectAttempts = 0;
    this.reconnectAttempt.set(0);
    this.sessionCheckDone = false;
    this.sessionCheckInFlight = false;
    this.refusalCheckInFlight = false;
    this.adminRecheck = false;
    this.reconnectGeneration += 1;
  }

  // dialURL is the URL to dial right now: the target this client was
  // pointed at, carrying the session token as the store holds it at
  // this instant.
  private dialURL(): string {
    return withSessionToken(this.url, currentSession()?.token);
  }

  private cancelReconnect(): void {
    if (this.reconnectTimer !== null) {
      clearTimeout(this.reconnectTimer);
      this.reconnectTimer = null;
    }
  }

  // retryNow dials immediately instead of waiting out the rung of the
  // backoff ladder currently being served — the connection banner's
  // "Try now" button (#519).
  //
  // Deliberately NOT connect(). connect() calls resetSnapshotTracking,
  // which blanks the board; the stale board staying rendered under the
  // banner is the design (ADR 0044 / #519), and the fix for a dropped
  // socket is admitting the board is stale, not erasing it. So this
  // short-circuits the wait and changes nothing else.
  //
  // The attempt counter is left alone too: if this dial fails, the
  // close handler schedules the next rung from where the ladder
  // already was, so a player leaning on the button cannot reset the
  // backoff into a tight dial loop against a server that is still down.
  //
  // A no-op while a socket is open or freshly dialling: stacking a
  // second on top of it is the bug the isCurrent() guard in open()
  // exists to survive. A dial that has hung past DIAL_GRACE_MS is
  // replaced (#8776); leaving it there made this button do nothing.
  retryNow(): void {
    if (!this.dropStaleDial()) return;
    this.cancelReconnect();
    this.watchForWake();
    this.status.set("reconnecting");
    this.append("info", "manual reconnect requested");
    this.open();
  }

  // resetSnapshotTracking clears the seq watermark, the tracked
  // generation, and the rendered snapshot — used on deliberate
  // retarget (setURL) / connect so a new game's frames are never
  // compared against an old game's seqs or generation. NOT used on
  // automatic reconnect: the stale board stays rendered under the
  // "reconnecting" tag until the fresh snapshot lands, and a rewind on
  // an automatic reconnect is handled explicitly by dispatchFrame's
  // generation check instead (#523).
  private resetSnapshotTracking(): void {
    this.highestSeq = 0;
    this.generation = null;
    this.snapshot.set(null);
    this.lastSeq.set(0);
    this.lastAck.set(null);
    this.unanswered.clear();
    this.dropped = null;
    this.droppedFrames.set(null);
  }

  // awaitingAnswer reports whether the server has yet to answer this action
  // frame. False once it is acked or refused, or given up as dropped.
  awaitingAnswer(id: string): boolean {
    return this.unanswered.has(id) || (this.dropped?.has(id) ?? false);
  }

  // settleDropped runs once the first snapshot after a reconnect is on
  // screen. The board now shows which of the dropped actions landed.
  private settleDropped(): void {
    const dropped = this.dropped;
    if (!dropped) return;
    this.dropped = null;
    this.droppedFrames.set(new Set(dropped.keys()));
    const told = [...dropped].filter(([, d]) => d.tell).at(-1);
    if (!told) return;
    this.append("error", `${dropped.size} action(s) unanswered when the socket dropped`);
    this.raiseError(UNANSWERED_ERROR_CODE, UNANSWERED_MESSAGE, { replyTo: told[0] });
  }

  disconnect(): void {
    this.cancelReconnect();
    this.clearDialTimeout();
    this.stopWatchingForWake();
    this.stopHeartbeat();
    this.resetReconnectAttempts();
    const socket = this.socket;
    this.socket = null;
    // Explicitly flip status before closing: the close listener on the
    // captured socket will short-circuit (isCurrent() is now false), so
    // without this line the status store would stay stuck at whatever
    // it was, misrepresenting a deliberate disconnect in the UI. This
    // is also what makes the close deliberate — the nulled socket means
    // no reconnect gets scheduled.
    this.status.set("disconnected");
    socket?.close();
  }

  // failSend is what every send path does when the socket is not open.
  //
  // It used to be one `append("error", "not connected")` per method,
  // and the `log` store that line lands in is read by exactly one
  // thing in the whole app: the bug-report modal. So an action
  // attempted during a deploy produced a line nobody would ever see
  // and a silent no-op — indistinguishable from the board freezing,
  // and duly reported as one (#519). Routing it through lastError as
  // well puts it in the same toast every server rejection already
  // uses. The log line stays: it is what triage reads afterwards.
  //
  // `what` is in the player's words; `wire` is the frame's own name, for
  // the log line only (#9136).
  private failSend(what: string, wire = what): void {
    this.append("error", `not connected: ${wire} not sent`);
    this.raiseError(OFFLINE_ERROR_CODE, offlineSendMessage(what));
  }

  // notSent says "your last action was not sent" for one the board stopped
  // before it reached sendAction, because the table is not live (#9498).
  notSent(): void {
    this.failSend("last action");
  }

  // raiseError publishes to the toast store and (re)starts the
  // auto-clear timer. Shared by the server `error` frame handler and
  // the client-side offline path above so both age out identically —
  // a fresh error always gets its full TTL, replacing whatever was
  // still on screen.
  private raiseError(
    code: string,
    message: string,
    extra: {
      missing?: string[];
      cardID?: string;
      reason?: string;
      paperPayment?: PaperPaymentPrompt;
      replyTo?: string;
    } = {},
  ): void {
    this.lastError.set({ code, message, at: new Date(), ...extra });
    if (this.errorClearTimer !== null) {
      clearTimeout(this.errorClearTimer);
    }
    this.errorClearTimer = setTimeout(() => {
      this.lastError.set(null);
      this.errorClearTimer = null;
    }, ERROR_TOAST_TTL_MS);
  }

  // clearOfflineError takes the "not connected" message down once it is no
  // longer true: it says the board is not live, and now it is (#9136).
  private clearOfflineError(): void {
    if (get(this.lastError)?.code !== OFFLINE_ERROR_CODE) return;
    if (this.errorClearTimer !== null) clearTimeout(this.errorClearTimer);
    this.errorClearTimer = null;
    this.lastError.set(null);
  }

  // raiseRewindNotice publishes the "the table rewound" toast (#523)
  // and (re)starts its own auto-clear timer. Deliberately its own
  // store and its own timer rather than reusing lastError: a rewind
  // is not a rejection of anything the player did, and a real error
  // arriving moments later must not be starved of the toast slot by
  // a rewind notice that is still counting down.
  private raiseRewindNotice(): void {
    this.rewindNotice.set({ message: REWIND_NOTICE, at: new Date() });
    if (this.rewindNoticeClearTimer !== null) {
      clearTimeout(this.rewindNoticeClearTimer);
    }
    this.rewindNoticeClearTimer = setTimeout(() => {
      this.rewindNotice.set(null);
      this.rewindNoticeClearTimer = null;
    }, ERROR_TOAST_TTL_MS);
  }

  // sendVisibility tells the server whether this tab is in front (ADR
  // 0162 §2): a seat whose every tab is hidden counts as away for
  // Discord DM notifications. Quiet: it is not logged, and a closed
  // socket simply skips it, since the next open sends it again.
  private sendVisibility(socket: WebSocket): void {
    if (this.socket !== socket || socket.readyState !== WebSocket.OPEN) return;
    if (typeof document === "undefined") return;
    const frame: Frame<VisibilityPayload> = {
      v: PROTOCOL_VERSION,
      kind: "visibility",
      id: uuid(),
      payload: {
        visible: !document.hidden,
        tab: this.tab,
        idle_ms: this.usedAt === null ? undefined : Math.max(0, Date.now() - this.usedAt),
      },
    };
    const wire = JSON.stringify(frame);
    socket.send(wire);
    this.recordFrame("out", frame, wire);
  }

  // noteUse records that a person did something on this page (#9317). On a
  // page that was not the one in use it tells the server and takes over at
  // once, and returns true. The frame goes out ahead of whatever the click
  // or key sends, on the same socket.
  noteUse(): boolean {
    this.usedAt = Date.now();
    if (!get(this.usedElsewhere)) return false;
    // Offline, the use is told with the next open.
    if (!this.socket || this.socket.readyState !== WebSocket.OPEN) return false;
    this.usedElsewhere.set(false);
    this.sendVisibility(this.socket);
    return true;
  }

  sendPing(msg: string): void {
    if (!this.socket || this.socket.readyState !== WebSocket.OPEN) {
      this.failSend("ping");
      return;
    }
    const frame: Frame<PingPayload> = {
      v: PROTOCOL_VERSION,
      kind: "ping",
      id: uuid(),
      payload: { msg },
    };
    const wire = JSON.stringify(frame);
    this.socket.send(wire);
    this.recordFrame("out", frame, wire);
    if (msg !== "heartbeat") {
      this.append("sent", `ping id=${frame.id.slice(0, 8)} msg=${JSON.stringify(msg)}`);
    }
  }

  // sendChat submits a chat frame to the server. The server stamps
  // author_id, author_name, and timestamp from the connection's
  // principal — only the text is honoured from this side. Returns the
  // generated frame id, or null if the socket isn't open.
  sendChat(text: string): string | null {
    const trimmed = text.trim();
    if (!trimmed) {
      return null;
    }
    if (!this.socket || this.socket.readyState !== WebSocket.OPEN) {
      this.failSend("chat message");
      return null;
    }
    const id = uuid();
    const frame: Frame<ChatPayload> = {
      v: PROTOCOL_VERSION,
      kind: "chat",
      id,
      payload: { author_name: "", text: trimmed, timestamp: "" },
    };
    const wire = JSON.stringify(frame);
    this.socket.send(wire);
    this.recordFrame("out", frame, wire);
    this.append("sent", `chat id=${id.slice(0, 8)} text=${JSON.stringify(trimmed)}`);
    return id;
  }

  // sendAction submits an action frame to the server. Returns the
  // generated frame id for correlation with subsequent snapshot/error
  // frames. The caller is responsible for typing the params shape
  // against the docs/protocol.md action catalog; this method does not
  // validate params. The `type` union (protocol.ts ActionType) keeps
  // action names typo-proof against the server registry.
  //
  // `reason` is for a send the client made on the player's behalf
  // (#3343: an automatic pass). It never goes on the wire; it is written
  // into the log line a bug report attaches, so the report says why.
  //
  // `ifSeq` is for an automatic pass (#8774): the seq of the snapshot it
  // was decided on. The server refuses the pass if the table has moved
  // since, so one meant for an earlier window never passes a later one.
  sendAction(
    type: ActionType,
    player?: string,
    params?: unknown,
    reason?: string,
    ifSeq?: number,
  ): string | null {
    if (!this.socket || this.socket.readyState !== WebSocket.OPEN) {
      // Every card click, every priority pass, every mana tap funnels
      // through here. This branch is the one a player meets during a
      // deploy, so it is the one that has to speak (#519).
      this.failSend("last action", `action "${type}"`);
      return null;
    }
    const id = uuid();
    const frame: Frame = {
      v: PROTOCOL_VERSION,
      kind: "action",
      id,
      payload: { type, player, params, if_seq: ifSeq },
    };
    const wire = JSON.stringify(frame);
    this.socket.send(wire);
    // An automatic pass (ifSeq) is decided again after a reconnect.
    this.unanswered.set(id, { tell: ifSeq === undefined && !RESENT_ACTIONS.has(type) });
    this.sentActions++;
    this.actionCount.set(this.sentActions);
    this.recordFrame("out", frame, wire);
    this.append(
      "sent",
      `action ${type} id=${id.slice(0, 8)}${reason ? ` reason=${JSON.stringify(reason)}` : ""}`,
    );
    return id;
  }

  private handleMessage(raw: unknown): void {
    if (typeof raw !== "string") {
      this.append("error", "non-text frame received");
      return;
    }
    let frame: Frame;
    try {
      frame = JSON.parse(raw) as Frame;
    } catch {
      this.append("error", "malformed JSON from server");
      return;
    }
    // Recorded before the version gate so a v-mismatch — the exact
    // thing you would open the inspector to diagnose — is visible.
    this.recordFrame("in", frame, raw);
    if (frame.v !== PROTOCOL_VERSION) {
      this.append("error", `server spoke v${frame.v}, expected v${PROTOCOL_VERSION}`);
      return;
    }
    // #266: belt to guardedWritable's braces. Nothing below is allowed
    // to escape into the socket's message listener — an uncaught throw
    // there is invisible (no console in this app) and leaves the
    // connection alive but the client mid-update. Record it instead so
    // it reaches the next bug report, and keep serving later frames:
    // snapshots are full states, so the frame after a bad one heals
    // the board on its own.
    try {
      this.dispatchFrame(frame);
    } catch (err) {
      this.append("error", `frame handling failed: ${describeThrown(err)}`);
      recordClientError(`ws frame handling failed: ${describeThrown(err)}`);
    }
  }

  private dispatchFrame(frame: Frame): void {
    switch (frame.kind) {
      case "pong": {
        const p = frame.payload as PongPayload | undefined;
        if (p?.msg !== "heartbeat") {
          this.append(
            "received",
            `pong id=${frame.id.slice(0, 8)} msg=${JSON.stringify(p?.msg ?? "")} at=${p?.server_time ?? "?"}`,
          );
        }
        break;
      }
      case "snapshot": {
        const p = frame.payload as SnapshotPayload | undefined;
        if (!p) {
          this.append("error", "snapshot frame had no payload");
          break;
        }
        // Admitted: whatever the connection cap said a moment ago is
        // over (ADR 0148).
        serverFull.set(false);
        // #523 / ADR 0044 decision 5: seq is monotonically
        // non-decreasing only WITHIN one restore generation. A
        // generation this client has not seen before means the
        // server rebuilt the room from an earlier restore point on
        // purpose (a restart), and the frame must be accepted
        // regardless of its seq — that is a deliberate rewind, not a
        // dropped or out-of-order frame. `this.generation === null`
        // is "no snapshot rendered yet on this connection lifetime"
        // (a fresh connect/setURL), which is never itself a change.
        const generationChanged = this.generation !== null && p.generation !== this.generation;

        // Duplicate seqs can legitimately occur during a join-while-
        // action race (same state captured twice); only an older seq
        // under the SAME generation indicates a real out-of-order
        // delivery. Skip the guard entirely on a generation change —
        // that is exactly the case it must not catch.
        if (!generationChanged && p.seq < this.highestSeq) {
          this.append(
            "error",
            `snapshot seq=${p.seq} older than highest=${this.highestSeq}; ignored`,
          );
          break;
        }

        // The rewind toast fires only when the generation change
        // actually moved the table backwards from what this client
        // had already rendered — not on every restart, since most
        // restore points land at or after the last thing a connected
        // client saw. `highestSeq` here is still the PRE-this-frame
        // watermark (it is not reset on open any more, see the "open"
        // listener above), so it is exactly "the highest seq this
        // client held" the owner decision asks for. It is compared with
        // where the table came back, not where it is now: whoever
        // reconnected first may have played on past it already.
        if (generationChanged && (p.restored_seq ?? p.seq) < this.highestSeq) {
          this.raiseRewindNotice();
        }
        this.generation = p.generation;
        // #9317: a new connection is the one in use until it is told
        // otherwise, which follows this frame if it comes at all.
        if (this.freshSocket) {
          this.freshSocket = false;
          this.usedElsewhere.set(false);
        }

        // Log the frame BEFORE applying it. #266: with the log line
        // last, a frame whose application throws is never logged, so
        // the attached log ends at the last frame that worked and the
        // culprit is invisible. Logging on receipt means the final
        // line in a freeze report names the frame that broke it.
        // Optional-chained because a malformed `turn` must not take
        // out the log line that would have named the malformed frame.
        this.append(
          "received",
          `snapshot seq=${p.seq} generation=${p.generation} turn=${p.game?.turn?.number} seat=${p.game?.turn?.active_seat} step=${p.game?.turn?.step}`,
        );
        this.highestSeq = p.seq;
        // The next game of a match is at the same table. What was said
        // about the last one, "any player can undo this" included, is over.
        // A notice is about the seat, is sent once and still holds.
        const played = get(this.snapshot)?.match?.game;
        if (played && played !== p.game?.match?.game) {
          this.chat.update((lines) => lines.filter((m) => m.kind === CHAT_BOT_NOTICE));
        }
        // Unchanged cards, seats and log lines keep their identity, so only
        // what changed re-renders.
        this.snapshot.set(p.game ? shareUnchanged(get(this.snapshot), p.game) : p.game);
        this.lastSeq.set(p.seq);
        this.settleDropped();
        break;
      }
      case "chat": {
        const p = frame.payload as ChatPayload | undefined;
        if (!p) {
          this.append("error", "chat frame had no payload");
          break;
        }
        const msg: ChatMessage = {
          // The feed is a keyed each, and the id is the sender's own: none
          // (#3619), or one it has used before, must not stop the board.
          id: frame.id && !get(this.chat).some((m) => m.id === frame.id) ? frame.id : uuid(),
          authorID: p.author_id ?? "",
          authorName: p.author_name,
          text: p.text,
          at: new Date(p.timestamp),
          kind: p.kind ?? "say",
          reason: p.reason ?? "",
        };
        this.chat.update((entries) => {
          const next = [...entries, msg];
          return next.length > CHAT_LOG_LIMIT ? next.slice(-CHAT_LOG_LIMIT) : next;
        });
        this.append("received", `chat from=${msg.authorName} text=${JSON.stringify(msg.text)}`);
        break;
      }
      case "ack": {
        // ADR 0122 §6.4: the server applied this client's action and
        // names the state it produced. It always follows that state's
        // snapshot, so there is nothing to apply; the browser only
        // records it, so it is not an unknown kind.
        const p = frame.payload as AckPayload | undefined;
        this.unanswered.delete(frame.id);
        if (p && typeof p.seq === "number" && frame.id) {
          this.lastAck.set({ id: frame.id, seq: p.seq });
        }
        this.append(
          "info",
          `ack id=${frame.id.slice(0, 8)} seq=${p?.seq ?? "?"} generation=${p?.generation ?? "?"}`,
        );
        break;
      }
      case "seat_use": {
        const here = (frame.payload as SeatUsePayload | undefined)?.here;
        if (typeof here !== "boolean") break;
        this.append("info", here ? "auto-pass runs here" : "auto-pass runs on another device");
        this.usedElsewhere.set(!here);
        break;
      }
      case "error": {
        const p = frame.payload as ErrorPayload | undefined;
        // An error with no id (a contained server panic) names no frame, so
        // nothing sent before it can be waited for.
        if (frame.id) this.unanswered.delete(frame.id);
        else this.unanswered.clear();
        const code = p?.code ?? "?";
        const message = p?.message ?? "?";
        // A newcomer turned away at the connection cap (ADR 0148): the
        // banner words itself from this, and the close that follows
        // takes the ordinary retry ladder.
        if (code === SERVER_FULL_CODE) serverFull.set(true);
        this.append("error", `server error code=${code} message=${message}`);
        // Surface visibly so the user sees why an action was
        // rejected. raiseError resets the auto-clear timer so a fresh
        // error gets its full TTL even if a previous one is still
        // showing.
        this.raiseError(code, message, {
          missing: p?.missing,
          cardID: p?.card_id,
          reason: p?.reason,
          paperPayment: p?.paper_payment,
          replyTo: frame.id || undefined,
        });
        break;
      }
      default:
        this.append("error", `unknown kind from server: ${frame.kind}`);
    }
  }

  // append records one protocol-log entry. Every entry is redacted on
  // the way in (#721): this buffer is what a bug report attaches, and
  // some of what lands here is not ours to vouch for — chat text other
  // players typed, server error messages, a URL someone logs next year.
  private append(direction: LogEntry["direction"], text: string): void {
    const entry: LogEntry = {
      id: uuid(),
      at: new Date(),
      direction,
      text: redactSecrets(text),
    };
    this.log.update((entries) => [...entries.slice(-(WS_LOG_LIMIT - 1)), entry]);
  }
}
