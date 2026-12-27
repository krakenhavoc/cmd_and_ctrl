// draftSocket.ts — the draft socket, /draft/{id}/ws (ADR 0222 §5, #5438;
// docs/protocol.md "The draft socket").
//
// A small sibling of ws.ts's GameClient, not a fork of it: a draft has
// one frame in (`draft`, the whole per-seat view) and one out
// (`draft_pick`). What it shares with the game socket is the reconnect
// convention, imported from ws.ts so the two cannot drift:
//
//   - the backoff ladder (reconnectDelayMs), retried for as long as the
//     page is open, and cut short when the tab is shown or the network
//     comes back (#8827);
//   - close 1000 is terminal (isTerminalClose): the server sends it with
//     when the draft closed or this seat's place in it ended, with a
//     reason that says which (lib/draftEnding.ts), and redialling would
//     be dialling for something that is not there;
//   - a browser cannot read a refused upgrade (401, 403 and 404 all
//     surface as 1006), so after a few failed dials the socket asks over
//     HTTP whether the draft and the seat are still there, and stops for
//     good on a definite no;
//   - an application heartbeat, so a half-open connection is noticed in
//     seconds. It matters more here than at a table: a seat with no
//     socket is picked for ten seconds into a pick.
//
// It holds no Svelte store. The route owns the state and is told through
// the handlers, which keeps this file testable with a fake socket and
// fake timers.

import type { DraftView } from "./draft";
import { ErrorCode, PROTOCOL_VERSION, uuid, type DraftSelectPayload, type Kind } from "./protocol";
import {
  DEAD_SESSION_CHECK_AFTER_FAILURES,
  DIAL_GRACE_MS,
  isTerminalClose,
  onWake,
  reconnectDelayMs,
} from "./ws";

/**
 * connecting: the first dial. connected: frames are flowing.
 * reconnecting: the socket dropped and the ladder is redialling.
 * closed: the server closed the socket for good; no redial. gone: the draft or
 * this seat is no longer there; no redial, and the seat token is dead.
 */
export type DraftSocketStatus = "connecting" | "connected" | "reconnecting" | "closed" | "gone";

/** The refusal of a `draft_pick`. */
export const DRAFT_PICK_REFUSED = ErrorCode.DraftPickRefused;
/** The code of a deck the draft would not take (#5440). */
export const DRAFT_DECK_REFUSED = ErrorCode.DraftDeckRefused;

// The same cadence as the game socket's heartbeat (ws.ts, #3047). The
// timeout is counted in beats, not read off the clock: a browser runs a
// hidden tab's timers late (Chrome once a minute, a phone not at all), so
// a long silence only means a dead server if beats went unanswered in it
// (#7657).
export const DRAFT_HEARTBEAT_INTERVAL_MS = 5_000;
const QUIET_BEATS = 2;
export const DRAFT_HEARTBEAT_TIMEOUT_MS = DRAFT_HEARTBEAT_INTERVAL_MS * QUIET_BEATS;
const CLOSE_HEARTBEAT_TIMEOUT = 4002;

export interface DraftFrame<P = unknown> {
  v: number;
  kind: string;
  id: string;
  payload?: P;
}

export interface DraftError {
  /** The id of the frame it answers, when it answers one. */
  id: string;
  code: string;
  message: string;
}

/** The reason given with "gone" when a server restart ended the draft (#9238). */
export const DRAFT_RESTARTED = "restarted";

/**
 * What a failed dial learns over HTTP: is the draft, and the seat, still
 * there? "restarted" is gone, and the server says a restart took it.
 */
export type DraftGoneCheck = () => Promise<"here" | "gone" | typeof DRAFT_RESTARTED | "unknown">;

interface SocketLike {
  readyState: number;
  send(data: string): void;
  close(code?: number, reason?: string): void;
  addEventListener(type: string, fn: (ev: never) => void): void;
  removeEventListener(type: string, fn: (ev: never) => void): void;
}

export interface DraftSocketOptions {
  url: string;
  onView: (view: DraftView) => void;
  /**
   * `reason` is the server's close reason with "closed", DRAFT_RESTARTED
   * with a "gone" the check put down to a restart, else "".
   */
  onStatus: (status: DraftSocketStatus, reason: string) => void;
  onError: (err: DraftError) => void;
  /** Asked after failed dials; "gone" and "restarted" stop the socket for good. */
  check?: DraftGoneCheck;
  /** For tests: the socket constructor and the jitter source. */
  socket?: new (url: string) => SocketLike;
  rand?: () => number;
}

const CONNECTING = 0;
const OPEN = 1;

export class DraftSocket {
  private socket: SocketLike | null = null;
  private status: DraftSocketStatus = "connecting";
  private stopped = false;
  // Consecutive dials that ended without a `draft` frame.
  private failures = 0;
  private everHadView = false;
  private gotViewThisDial = false;
  private lastSeq = -1;
  /** Heartbeats on this dial since its last frame. */
  private quietBeats = 0;
  private retry: ReturnType<typeof setTimeout> | null = null;
  private beat: ReturnType<typeof setInterval> | null = null;
  private checking = false;
  private detach: (() => void) | null = null;
  private stopWake: (() => void) | null = null;
  private dialedAt = 0;

  constructor(private readonly opts: DraftSocketOptions) {}

  /** Dial. Safe to call once; disconnect() ends it. */
  connect(): void {
    if (this.stopped || this.socket) return;
    this.stopWake ??= onWake(() => this.wake());
    this.dial();
  }

  /** Hang up for good, from this side: no redial, no status change. */
  disconnect(): void {
    this.stop();
    this.dropSocket(1000, "leaving");
  }

  /** True when a frame sent now would reach the server. */
  isOpen(): boolean {
    return this.socket?.readyState === OPEN;
  }

  /**
   * Send a pick. Returns the frame's id, which a refusal echoes, or
   * null when the socket is not open and nothing was sent.
   */
  pick(
    cards: readonly string[],
    use: readonly string[] = [],
    opts: { add_pack?: boolean; random?: boolean; guess?: string } = {},
  ): string | null {
    const payload: Record<string, unknown> = { cards: [...cards] };
    if (use.length > 0) payload.use = [...use];
    if (opts.add_pack) payload.add_pack = true;
    if (opts.random) payload.random = true;
    if (opts.guess) payload.guess = opts.guess;
    return this.send("draft_pick", payload);
  }

  /**
   * Tells the server what is chosen for the pick at `round` and `pick` and
   * not confirmed (#8792), so that is what the viewer gets if the timer runs
   * out. No cards clears it. The server never answers.
   */
  select(round: number, pick: number, cards: readonly string[]): string | null {
    const payload: DraftSelectPayload = { round, pick, cards: [...cards] };
    return this.send("draft_select", payload);
  }

  /**
   * Turns a face-up card face down to look (#6102): a seat for Illusionary
   * Informant, a pack target for Whispergear Sneak.
   */
  look(card: string, target: { seat?: number; pack?: string }): string | null {
    return this.send("draft_action", { card, ...target });
  }

  /**
   * Answers Deal Broker's trade (#6102): a card of the viewer's pool (the
   * reveal or an offer), the seat whose offer is accepted, or decline.
   */
  trade(trade: number, answer: { card?: string; seat?: number; decline?: boolean }): string | null {
    return this.send("draft_trade", { trade, ...answer });
  }

  /** Answers a colour prompt (#6102). Returns the frame's id or null. */
  chooseColor(prompt: number, color: string): string | null {
    return this.send("draft_choice", { prompt, color });
  }

  /**
   * Sends the viewer's deck for the rounds (#5440). Returns the frame's
   * id, or null when the socket is not open and nothing was sent.
   */
  deck(main: readonly string[], basics: Readonly<Record<string, number>>): string | null {
    return this.send("draft_deck", { main: [...main], basics: { ...basics } });
  }

  private send(kind: Kind, payload: unknown): string | null {
    const socket = this.socket;
    if (!socket || socket.readyState !== OPEN) return null;
    const frame: DraftFrame = { v: PROTOCOL_VERSION, kind, id: uuid(), payload };
    try {
      socket.send(JSON.stringify(frame));
    } catch {
      return null;
    }
    return frame.id;
  }

  private setStatus(next: DraftSocketStatus, reason = ""): void {
    if (this.status === next) return;
    this.status = next;
    this.opts.onStatus(next, reason);
  }

  private dial(): void {
    const Ctor = this.opts.socket ?? (WebSocket as unknown as new (url: string) => SocketLike);
    let socket: SocketLike;
    try {
      socket = new Ctor(this.opts.url);
    } catch {
      this.dropped();
      return;
    }
    this.socket = socket;
    this.dialedAt = Date.now();
    this.gotViewThisDial = false;
    this.quietBeats = 0;

    const onMessage = (ev: { data: unknown }): void => this.message(socket, ev.data);
    const onClose = (ev: { code?: number; reason?: string }): void => {
      if (this.socket !== socket) return;
      this.release();
      if (isTerminalClose(ev.code ?? 0)) {
        // 1000: the draft, or this seat's place in it, ended. Do not redial.
        this.stop();
        this.setStatus("closed", ev.reason ?? "");
        return;
      }
      this.dropped();
    };
    socket.addEventListener("message", onMessage as (ev: never) => void);
    socket.addEventListener("close", onClose as (ev: never) => void);
    this.detach = () => {
      socket.removeEventListener("message", onMessage as (ev: never) => void);
      socket.removeEventListener("close", onClose as (ev: never) => void);
    };

    this.beat = setInterval(() => this.heartbeat(socket), DRAFT_HEARTBEAT_INTERVAL_MS);
  }

  private heartbeat(socket: SocketLike): void {
    if (this.socket !== socket) return;
    if (this.quietBeats >= QUIET_BEATS) {
      // Half-open: nothing has come back for two beats. Treat it as a
      // drop without waiting for a close event that may never come.
      this.dropSocket(CLOSE_HEARTBEAT_TIMEOUT, "heartbeat timeout");
      this.dropped();
      return;
    }
    // Counted even when the ping cannot go out, so a dial that never
    // opens is given up on too.
    this.quietBeats += 1;
    this.send("ping", { msg: "heartbeat" });
  }

  private message(socket: SocketLike, data: unknown): void {
    if (this.socket !== socket || typeof data !== "string") return;
    let frame: DraftFrame;
    try {
      frame = JSON.parse(data) as DraftFrame;
    } catch {
      return;
    }
    if (!frame || typeof frame.kind !== "string") return;
    this.quietBeats = 0;
    switch (frame.kind) {
      case "draft": {
        const view = frame.payload as DraftView | undefined;
        if (!view || typeof view.seq !== "number") return;
        this.gotViewThisDial = true;
        this.everHadView = true;
        this.failures = 0;
        this.setStatus("connected");
        // `seq` only rises. A second tab's echo or a late frame from
        // before a reconnect never rolls the page back.
        if (view.seq < this.lastSeq) return;
        this.lastSeq = view.seq;
        this.opts.onView(view);
        return;
      }
      case "error": {
        const p = frame.payload as { code?: unknown; message?: unknown } | undefined;
        this.opts.onError({
          id: frame.id ?? "",
          code: typeof p?.code === "string" ? p.code : "",
          message: typeof p?.message === "string" ? p.message : "",
        });
        return;
      }
      default:
        // pong, and anything a newer server adds: nothing to do.
        return;
    }
  }

  // release forgets the current socket without closing it.
  private release(): void {
    this.detach?.();
    this.detach = null;
    this.socket = null;
    if (this.beat) clearInterval(this.beat);
    this.beat = null;
  }

  private dropSocket(code: number, reason: string): void {
    const socket = this.socket;
    this.release();
    try {
      socket?.close(code, reason);
    } catch {
      // already closed
    }
  }

  /** No redial from here on. */
  private stop(): void {
    this.stopped = true;
    this.clearTimers();
    this.stopWake?.();
    this.stopWake = null;
  }

  // wake dials now instead of serving out the ladder's wait (#8827): the
  // server picks for a seat with no socket ten seconds into each pick. A
  // dial that has hung since before the wake is replaced; an open socket
  // is left to its heartbeat.
  private wake(): void {
    if (this.stopped) return;
    if (this.socket) {
      if (this.socket.readyState !== CONNECTING) return;
      if (Date.now() - this.dialedAt < DIAL_GRACE_MS) return;
      this.dropSocket(1000, "redialling");
    }
    if (this.retry) clearTimeout(this.retry);
    this.retry = null;
    this.dial();
  }

  private clearTimers(): void {
    if (this.retry) clearTimeout(this.retry);
    this.retry = null;
    if (this.beat) clearInterval(this.beat);
    this.beat = null;
  }

  // dropped: the socket went away without the server saying the draft
  // closed. Redial on the ladder, and ask whether there is still
  // something to dial for.
  private dropped(): void {
    if (this.stopped) return;
    if (!this.gotViewThisDial) this.failures += 1;
    this.setStatus(this.everHadView ? "reconnecting" : "connecting");
    // A seat that has never been let in is asked about at once: the
    // usual cause is a dead token. One that was connected gets the same
    // patience as the game socket, so a deploy costs no extra request.
    const askAfter = this.everHadView ? DEAD_SESSION_CHECK_AFTER_FAILURES : 1;
    if (this.failures >= askAfter) this.ask();
    const delay = reconnectDelayMs(Math.max(0, this.failures - 1), this.opts.rand);
    this.retry = setTimeout(() => {
      this.retry = null;
      if (!this.stopped && !this.socket) this.dial();
    }, delay);
  }

  private ask(): void {
    const check = this.opts.check;
    if (!check || this.checking) return;
    this.checking = true;
    void check()
      .catch((): "unknown" => "unknown")
      .then((answer) => {
        this.checking = false;
        if ((answer !== "gone" && answer !== DRAFT_RESTARTED) || this.stopped) return;
        this.stop();
        this.dropSocket(1000, "gone");
        this.setStatus("gone", answer === DRAFT_RESTARTED ? answer : "");
      });
  }
}
