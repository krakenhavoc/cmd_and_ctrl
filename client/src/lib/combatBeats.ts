// combatBeats turns the public game log into the two visible moments
// of combat damage — the first-strike step and the regular step — so
// the board can cue them one after the other instead of in a single
// jump cut (#187, ADR 0053).
//
// The server already says which step dealt each combat damage entry:
// `LogEvent.combat_step`, set only when that combat had a first-strike
// step (ADR 0053 Decision 1). Nothing here derives it from keywords.
// READ IT, DON'T DERIVE IT.
//
// The rules, all from ADR 0053 "Beats across frames":
//
//   - an entry is handled once, keyed by `seq`. The first frame a
//     client sees PRIMES: everything already on the wire is marked
//     handled and nothing is cued (the S22 reveals.ts pattern). The
//     shell also asks for a re-prime after a reconnect or a replay
//     toggle, when the board stays mounted but the frames in between
//     were never watched live.
//   - a frame whose highest `seq` is lower than the highest seen is a
//     rewind (undo): the handled watermark drops to it and the frame
//     cues nothing, so the replayed entries are cued when they return.
//   - a combat's damage beats are keyed by the `seq` of the FIRST
//     damage `step` entry of that combat. Since #717 the rules' two
//     combat damage steps are two real steps on the wire
//     (`first_strike_damage` then `combat_damage`, CR 510.4), and both
//     beats key on the first of them so the pair stays a pair — one
//     text cue per combat, and the pause below still pairs. A beat is
//     that combat's tagged damage entries for one tag, plus the
//     non-damage entries that follow the nearest tagged damage entry
//     among the same frame's new entries (deaths, lifelink). A step
//     that dealt no damage for a tag has no beat (Decision 3).
//   - ADR 0134 §1: a combat with no first-strike step tags nothing, and
//     its damage forms an UNLABELLED regular beat: no text cue, no
//     pulse, only the strike layer's lunges, and only with combat
//     motion on. With it off the beat is dropped.
//   - beat 2 waits beatPauseMs × animations.speed only when beat 1's
//     entries came before it in the SAME frame. Across frames the time
//     between frames is the pause. A beat already cued in an earlier
//     frame continues with no pause and no repeated label.
//   - nothing a later frame carries cancels a scheduled cue: leaving
//     the step mid-sequence finishes the cues (BeatSequencer never
//     clears a timer except on dispose).
//
// Plain functions over plain data, plus one small timer class, so all
// of it is unit-testable without mounting a component (#689).
// CombatArrows.svelte is the thin shell that measures, draws and
// renders the text cue.

import type { LogEvent } from "./protocol";
import { STRIKE_MS } from "./animations";

// S8-17: "last_strike" is the step after regular damage (last and triple strike).
export type BeatTag = "first_strike" | "regular" | "last_strike";

// "full" pulses and ghosts arrows; "still" shows only the text cue.
export type BeatMode = "full" | "still";

// BEAT_PAUSE_MS is the gap between beat 1 and beat 2 when both land in
// one frame, before the animations.speed multiplier (owner, ADR 0053
// Decision 2 "Timing"), with combat motion off.
export const BEAT_PAUSE_MS = 400;

// BEAT_STRIKE_PAUSE_MS is that gap with combat motion on (ADR 0134 §1):
// one whole strike plus 60 ms, so beat 2's attackers never leave before
// beat 1's are back.
export const BEAT_STRIKE_PAUSE_MS = STRIKE_MS + 60;

// beatPauseMs is the same-frame gap between beat 1 and beat 2, speed
// scaled: 400 ms with combat motion off, 560 ms with it on (ADR 0134 §1).
export function beatPauseMs(combatMotion: boolean, speed: number): number {
  return scaledMs(combatMotion ? BEAT_STRIKE_PAUSE_MS : BEAT_PAUSE_MS, speed);
}

// BEAT_EFFECT_MS is one arrow pulse or ghost fade, in and out, before
// the speed multiplier. It must stay shorter than BEAT_PAUSE_MS, so a
// beat's arrow effect is over before the next beat's starts; the clamp
// makes raising it past the pause a no-op rather than an overlap (and
// a unit test pins the margin).
export const BEAT_EFFECT_MS = Math.min(360, BEAT_PAUSE_MS - 40);

// BEAT_CUE_HOLD_MS is how long the text cue stays up after the last
// beat of a frame has been cued. Not speed-scaled on purpose: it is
// text to read, not motion, and speed 0.5 must not make it unreadable.
export const BEAT_CUE_HOLD_MS = 1800;

export const BEAT_LABELS: Record<BeatTag, string> = {
  first_strike: "First strike",
  regular: "Regular damage",
  last_strike: "Last strike",
};

// The number of combat_damage steps whose cued beats are remembered.
// Only the current step can gain entries in practice; a few are kept
// so an extra combat never forgets the one before it mid-sequence.
const CUED_STEPS_KEPT = 8;

// beatMode is "full" only when every setting allows motion: the
// animations master switch, the damagePopups per-effect toggle that
// beats reuse, and accessibility.reduceMotion, which the settings
// bridge never pushes into animations.ts — so the shell passes all
// three from the settings store (ADR 0053 Decision 2).
export function beatMode(
  animationsEnabled: boolean,
  damagePopups: boolean,
  reduceMotion: boolean,
): BeatMode {
  return animationsEnabled && damagePopups && !reduceMotion ? "full" : "still";
}

// scaledMs applies animations.speed (2 = twice as slow, 0.5 = twice as
// fast). Deliberately not animations.ts gatedDuration, which snaps to
// 1 ms when animations or the per-effect flag are off and would erase
// the "still" mode hold.
export function scaledMs(baseMs: number, speed: number): number {
  const s = Number.isFinite(speed) && speed > 0 ? speed : 1;
  return baseMs * s;
}

// ---- The prime key: when the board must not play what it missed ----

// replayJumpEpoch counts the dev replay scrubber's jumps (ADR 0134 §6,
// question 10). The scrubber plays combat strikes, beats, dice and the
// stack linger only when it steps EXACTLY one frame forward: that frame
// is what the table saw next. Any other move (a jump ahead, a step back,
// the same frame again, entering or leaving the replay) re-primes, so
// scrubbing past three combats does not fire them all at once. Returns
// the epoch unchanged for a one-frame step forward and one more for
// anything else. Indexes are the scrubber's frame indexes; null is live.
export function replayJumpEpoch(
  epoch: number,
  prevIndex: number | null,
  nextIndex: number | null,
): number {
  const stepForward = prevIndex !== null && nextIndex !== null && nextIndex === prevIndex + 1;
  return stepForward ? epoch : epoch + 1;
}

// beatsPrimeKey is the key the board's frame layers re-prime on when it
// changes (Game.svelte): the connection (a reconnect), whether the
// board shows a replay frame (a toggle), and the replay jump epoch.
export function beatsPrimeKey(connected: boolean, replaying: boolean, epoch: number): string {
  return `${connected ? "live" : "offline"}:${replaying}:${epoch}`;
}

// ---- Tracking: which entries are new ----

export interface BeatTracker {
  primed: boolean;
  // Highest log seq handled. Log entries are appended in seq order, so
  // a watermark is the same as a seen set here, and a rewind is just
  // lowering it.
  maxSeq: number;
  // Per combat_damage step (keyed by its step entry's seq): each beat
  // already cued, and the seq of the damage entry that first cued it.
  cued: Map<number, Map<BeatTag, number>>;
}

export function emptyBeatTracker(): BeatTracker {
  return { primed: false, maxSeq: 0, cued: new Map() };
}

export interface TrackResult {
  tracker: BeatTracker;
  // The frame's entries this client has not handled, in log order.
  fresh: LogEvent[];
  // True when this frame primed (first frame, or a requested re-prime).
  primed: boolean;
  // True when this frame was a rewind (undo).
  rewound: boolean;
}

function highestSeq(log: readonly LogEvent[] | undefined): number {
  let top = 0;
  for (const e of log ?? []) if (e.seq > top) top = e.seq;
  return top;
}

// track folds one frame's log into the tracker. Returns a new tracker;
// the input is not mutated.
export function track(
  prev: BeatTracker,
  log: readonly LogEvent[] | undefined,
  reprime = false,
): TrackResult {
  const top = highestSeq(log);
  if (!prev.primed || reprime) {
    return {
      tracker: { primed: true, maxSeq: top, cued: new Map() },
      fresh: [],
      primed: true,
      rewound: false,
    };
  }
  if (top < prev.maxSeq) {
    // Undo restored the engine's event counter. Forget everything above
    // the frame's highest seq, including a beat whose first cued entry
    // is gone, so the replay is cued as new.
    const cued = new Map<number, Map<BeatTag, number>>();
    for (const [stepSeq, beats] of prev.cued) {
      if (stepSeq > top) continue;
      const kept = new Map([...beats].filter(([, first]) => first <= top));
      if (kept.size > 0) cued.set(stepSeq, kept);
    }
    return {
      tracker: { primed: true, maxSeq: top, cued },
      fresh: [],
      primed: false,
      rewound: true,
    };
  }
  const fresh = (log ?? []).filter((e) => e.seq > prev.maxSeq);
  return {
    tracker: { primed: true, maxSeq: top, cued: prev.cued },
    fresh,
    primed: false,
    rewound: false,
  };
}

// ---- Beats: grouping new entries ----

export interface Beat {
  // False for ordinary combat's beat: a combat with no first-strike step
  // tags nothing, so its damage joins a "regular" beat that carries no
  // text cue and no arrow pulse, only strikes (ADR 0134 §1).
  labelled: boolean;
  // seq of the step entry that keys this beat's combat — the
  // first-strike damage step's when there was one, else the regular
  // combat damage step's.
  stepSeq: number;
  tag: BeatTag;
  // Every member, in log order: the tagged damage entries and the
  // entries that followed them in this frame.
  entries: LogEvent[];
  // The tagged combat damage entries only.
  damage: LogEvent[];
  // The combat arrows the damage names (arrowRefsFor), and their IDs.
  arrows: ArrowRef[];
  arrowIDs: string[];
  // This beat was already cued in an earlier frame of its step: no
  // label, no pause.
  continuation: boolean;
  // Beat 2 whose beat-1 entries came before it in this same frame.
  pauseBefore: boolean;
}

function combatTagOf(e: LogEvent): BeatTag | null {
  if (e.kind !== "damage" || !e.combat) return null;
  return e.combat_step === "first_strike" ||
    e.combat_step === "regular" ||
    e.combat_step === "last_strike"
    ? e.combat_step
    : null;
}

// combatBeatOf is the beat a combat damage entry joins: its tag when
// the combat had a first-strike step, else an unlabelled "regular"
// beat (ADR 0134 §1). Null for anything that is not combat damage.
function combatBeatOf(e: LogEvent): { tag: BeatTag; labelled: boolean } | null {
  if (e.kind !== "damage" || !e.combat) return null;
  const tag = combatTagOf(e);
  return tag === null ? { tag: "regular", labelled: false } : { tag, labelled: true };
}

// splitBeats groups a frame's fresh entries into beats, per
// combat_damage step, and records the beats it cues on the tracker.
// `log` is the whole frame log: a fresh entry's step entry can be
// older than the entry.
export function splitBeats(
  prev: BeatTracker,
  log: readonly LogEvent[] | undefined,
  fresh: readonly LogEvent[],
): { tracker: BeatTracker; beats: Beat[] } {
  if (fresh.length === 0) return { tracker: prev, beats: [] };
  const freshSeqs = new Set(fresh.map((e) => e.seq));
  const beats: Beat[] = [];
  const byKey = new Map<string, Beat>();
  // The seq that keys this combat's beats: the first-strike damage
  // step's when the combat had one, otherwise the regular step's. Null
  // between combats and for entries whose step entry fell out of the
  // 200-entry window.
  let damageStepSeq: number | null = null;
  let current: Beat | null = null;

  for (const e of log ?? []) {
    if (e.kind === "step") {
      const name = e.step ?? "";
      if (name === "first_strike_damage") {
        damageStepSeq = e.seq;
      } else if (name === "combat_damage" || name === "last_strike_damage") {
        // Keep the first-strike step's seq when it preceded this one:
        // the two steps of one combat are one pair of beats.
        damageStepSeq ??= e.seq;
      } else {
        damageStepSeq = null;
      }
      current = null;
      continue;
    }
    if (!freshSeqs.has(e.seq)) continue;
    // Entries outside a combat damage step belong to no beat.
    if (damageStepSeq === null) continue;
    const joins = combatBeatOf(e);
    if (joins === null) {
      current?.entries.push(e);
      continue;
    }
    const tag = joins.tag;
    const key = `${damageStepSeq}:${tag}`;
    let beat = byKey.get(key);
    if (!beat) {
      beat = {
        labelled: joins.labelled,
        stepSeq: damageStepSeq,
        tag,
        entries: [],
        damage: [],
        arrows: [],
        arrowIDs: [],
        continuation: prev.cued.get(damageStepSeq)?.has(tag) ?? false,
        pauseBefore: false,
      };
      byKey.set(key, beat);
      beats.push(beat);
    }
    beat.entries.push(e);
    beat.damage.push(e);
    current = beat;
  }

  if (beats.length === 0) return { tracker: prev, beats };

  const cued = new Map<number, Map<BeatTag, number>>();
  for (const [stepSeq, m] of prev.cued) cued.set(stepSeq, new Map(m));
  for (const beat of beats) {
    beat.arrows = arrowRefsFor(beat.damage, log);
    beat.arrowIDs = beat.arrows.map((a) => a.id);
    if (beat.tag === "regular" && !beat.continuation) {
      const first = byKey.get(`${beat.stepSeq}:first_strike`);
      // Only beat 1 THEN beat 2 in this frame earns the pause. A
      // first-strike entry after regular damage started (#702's order
      // today) is shown at once, not reordered.
      beat.pauseBefore = first !== undefined && first.damage[0].seq < beat.damage[0].seq;
    }
    if (!beat.continuation) {
      let m = cued.get(beat.stepSeq);
      if (!m) cued.set(beat.stepSeq, (m = new Map()));
      m.set(beat.tag, beat.damage[0].seq);
    }
  }
  while (cued.size > CUED_STEPS_KEPT) {
    cued.delete(Math.min(...cued.keys()));
  }
  return { tracker: { ...prev, cued }, beats };
}

// ArrowRef is one combat arrow a damage entry travelled along, with
// the endpoints CombatArrows draws it between: an attack runs from the
// attacker to the defending seat's header, a block from the blocker to
// the attacker. Everything here comes from the log, so it is known even
// when the arrow was never drawn.
export interface ArrowRef {
  id: string;
  kind: "attack" | "block";
  fromCardID: string;
  // Card endpoint of a block arrow.
  toCardID?: string;
  // Seat index of an attack arrow's defending player.
  toSeat?: number;
}

// The steps of a combat phase, as the log's `step` entries name them.
const COMBAT_PHASE_STEPS = new Set([
  "begin_combat",
  "declare_attackers",
  "declare_blockers",
  "first_strike_damage",
  "combat_damage",
  "last_strike_damage",
  "end_combat",
]);

// combatKeyer returns a function naming the COMBAT a log entry happened
// in (ADR 0059 Decision 11): the seq of the `step` entry that opened
// that combat phase. A turn can have several combats (Relentless
// Assault, Aurelia), so the turn alone does not say which blocks a
// damage entry belongs to. A combat opens at `begin_combat`, and at any
// other combat step whose previous step entry was not a combat step of
// the same turn, or was `end_combat` (a combat whose beginning step was
// skipped).
//
// An entry with no combat-opening step before it in the window — the
// step entry fell out of the log, or the entry is outside combat —
// falls back to its turn, which is what the grouping was before a turn
// could have two combats.
export function combatKeyer(log: readonly LogEvent[] | undefined): (e: LogEvent) => string {
  const opens: { seq: number; key: number }[] = [];
  let current = 0;
  let prev: LogEvent | undefined;
  for (const e of log ?? []) {
    if (e.kind !== "step") continue;
    const step = e.step ?? "";
    if (!COMBAT_PHASE_STEPS.has(step)) {
      current = 0;
    } else if (
      step === "begin_combat" ||
      prev === undefined ||
      (prev.turn ?? 0) !== (e.turn ?? 0) ||
      !COMBAT_PHASE_STEPS.has(prev.step ?? "") ||
      prev.step === "end_combat"
    ) {
      current = e.seq;
    }
    opens.push({ seq: e.seq, key: current });
    prev = e;
  }
  return (e: LogEvent): string => {
    for (let i = opens.length - 1; i >= 0; i--) {
      if (opens[i].seq < e.seq) {
        if (opens[i].key !== 0) return `c${opens[i].key}`;
        break;
      }
    }
    return `t${e.turn ?? 0}`;
  };
}

// arrowRefsFor names the CombatArrows arrow each damage entry travelled
// along, from the log alone (ADR 0053 Decision 4). Roles come from
// the same combat's `block` entries, the latest per blocker — never from
// live battlefield state, which has already lost the creatures that
// died. "The same combat" is combatKeyer's: two combats in one turn
// never pair a block from the first with damage from the second. An
// entry that names no arrow (an attack on a planeswalker or battle, or
// a block entry that fell out of the log window) adds nothing; the
// text cue still carries it.
export function arrowRefsFor(
  damage: readonly LogEvent[],
  log: readonly LogEvent[] | undefined,
): ArrowRef[] {
  const out: ArrowRef[] = [];
  const add = (ref: ArrowRef) => {
    if (!out.some((r) => r.id === ref.id)) out.push(ref);
  };
  const combatOf = combatKeyer(log);
  const blocksByCombat = new Map<string, Map<string, string>>();
  const blocksOn = (combat: string): Map<string, string> => {
    let m = blocksByCombat.get(combat);
    if (m) return m;
    m = new Map();
    for (const e of log ?? []) {
      if (e.kind === "block" && combatOf(e) === combat && e.card_id && e.target) {
        m.set(e.card_id, e.target); // blocker → attacker; later wins
      }
    }
    blocksByCombat.set(combat, m);
    return m;
  };

  for (const d of damage) {
    const source = d.card_id;
    if (!source) continue;
    if (d.target_seat !== undefined && d.target_seat !== null) {
      add({ id: `atk-${source}`, kind: "attack", fromCardID: source, toSeat: d.target_seat });
      continue;
    }
    const target = d.target;
    if (!target) continue;
    const blocks = blocksOn(combatOf(d));
    if (blocks.get(target) === source) {
      add({ id: `blk-${target}`, kind: "block", fromCardID: target, toCardID: source });
    } else if (blocks.get(source) === target) {
      add({ id: `blk-${source}`, kind: "block", fromCardID: source, toCardID: target });
    }
  }
  return out;
}

// arrowIDsFor is arrowRefsFor's IDs.
export function arrowIDsFor(
  damage: readonly LogEvent[],
  log: readonly LogEvent[] | undefined,
): string[] {
  return arrowRefsFor(damage, log).map((r) => r.id);
}

// ---- Schedule ----

export interface ScheduledCue {
  // When to cue, in ms after the frame arrived.
  atMs: number;
  // When the frame that carried this cue arrived (Date.now()), so a
  // strike that would start late can be dropped (ADR 0134 §4).
  frameAt: number;
  // The frame's whole log: a strike reads the step and block entries
  // that say which side each source was on (ADR 0134 §3).
  log: readonly LogEvent[];
  stepSeq: number;
  tag: BeatTag;
  // "First strike" / "Regular damage", or null for a continuation of a
  // beat whose label was already shown.
  label: string | null;
  entries: LogEvent[];
  arrows: ArrowRef[];
  arrowIDs: string[];
  // True only in "full" mode: pulse live arrows, draw ghosts. A "still"
  // schedule has no motion at all, only the text cue.
  motion: boolean;
  // Duration of one pulse or ghost fade, speed-scaled.
  effectMs: number;
  // True when combat motion was on as the frame arrived: the strike
  // layer lunges this beat's attackers (ADR 0134 §2). An unlabelled
  // beat exists only for this.
  strikes: boolean;
  // False for ordinary combat's unlabelled beat (Beat.labelled).
  labelled: boolean;
  // When this frame's text cue for the step comes down, in ms after
  // the frame arrived. The same for every cue of one step in a frame,
  // so beat 1's label is still up when beat 2's joins it.
  hideAtMs: number;
}

// schedule places a frame's beats in time. Beat 2 after beat 1 in the
// same frame waits one scaled pause, in both modes: "still" holds beat
// 1's text cue alone for the pause instead of collapsing the two.
//
// ADR 0134 §1: an unlabelled beat (ordinary combat) is cued with no
// label and no arrow pulse, and only when combat motion is on. With it
// off the beat is dropped, so ADR 0053's AC6 holds unchanged.
export function schedule(
  beats: readonly Beat[],
  mode: BeatMode,
  speed: number,
  combatMotion = false,
  frame: { frameAt?: number; log?: readonly LogEvent[] } = {},
): ScheduledCue[] {
  const pause = beatPauseMs(combatMotion, speed);
  const effectMs = scaledMs(BEAT_EFFECT_MS, speed);
  const frameAt = frame.frameAt ?? Date.now();
  const log = frame.log ?? [];
  const cues: ScheduledCue[] = beats
    .filter((b) => b.labelled || combatMotion)
    .map((b) => ({
      atMs: b.pauseBefore ? pause : 0,
      frameAt,
      log,
      stepSeq: b.stepSeq,
      tag: b.tag,
      label: b.continuation || !b.labelled ? null : BEAT_LABELS[b.tag],
      entries: b.entries,
      arrows: b.arrows,
      arrowIDs: b.arrowIDs,
      motion: b.labelled && mode === "full",
      effectMs,
      strikes: combatMotion,
      labelled: b.labelled,
      hideAtMs: 0,
    }));
  const lastAt = new Map<number, number>();
  for (const c of cues) lastAt.set(c.stepSeq, Math.max(lastAt.get(c.stepSeq) ?? 0, c.atMs));
  for (const c of cues) c.hideAtMs = (lastAt.get(c.stepSeq) ?? 0) + BEAT_CUE_HOLD_MS;
  return cues;
}

export interface FramePlan {
  tracker: BeatTracker;
  cues: ScheduledCue[];
  primed: boolean;
}

// planFrame is the whole per-frame pipeline: track, split, schedule.
export interface FrameOptions {
  mode: BeatMode;
  speed: number;
  reprime?: boolean;
  // ADR 0134 §5: combatMotion(...) as the frame arrived. Off (the
  // default) is ADR 0053's behaviour exactly.
  combatMotion?: boolean;
  // When the frame arrived; defaults to Date.now().
  now?: number;
}

export function planFrame(
  prev: BeatTracker,
  log: readonly LogEvent[] | undefined,
  opts: FrameOptions,
): FramePlan {
  const t = track(prev, log, opts.reprime ?? false);
  const split = splitBeats(t.tracker, log, t.fresh);
  return {
    tracker: split.tracker,
    cues: schedule(split.beats, opts.mode, opts.speed, opts.combatMotion ?? false, {
      frameAt: opts.now,
      log: log ?? [],
    }),
    primed: t.primed,
  };
}

// cueSummary is the short count a screen reader hears after a cue's
// label ("First strike, 2 hits"). Deliberately not the log lines: the
// cue region announces on every beat of every combat, and the log panel
// already carries the full sentences.
export function cueSummary(cue: Pick<ScheduledCue, "entries" | "tag">): string {
  const n = cue.entries.filter((e) => combatBeatOf(e)?.tag === cue.tag).length;
  return n === 1 ? "1 hit" : `${n} hits`;
}

// ---- Arrows: live, ghost or nothing ----

export type ArrowRender = "live" | "ghost" | "none";

// arrowRender picks how a beat shows one arrow: pulse it if both its
// endpoints are mounted, draw a ghost from cached geometry if not,
// and nothing if there is no geometry either.
export function arrowRender(
  arrowID: string,
  liveIDs: { has(id: string): boolean },
  cachedIDs: { has(id: string): boolean },
): ArrowRender {
  if (liveIDs.has(arrowID)) return "live";
  if (cachedIDs.has(arrowID)) return "ghost";
  return "none";
}

export interface Point {
  x: number;
  y: number;
}

export interface BoardSize {
  w: number;
  h: number;
}

// ArrowGeometry is a quadratic bezier: from (x1,y1) to (x2,y2) with
// control point (cx,cy). Board-relative pixels.
export interface ArrowGeometry {
  x1: number;
  y1: number;
  x2: number;
  y2: number;
  cx: number;
  cy: number;
}

// CachedArrow is an attack or block arrow's last measured geometry,
// with the endpoints it was measured from and the board size at the
// time.
export interface CachedArrow {
  kind: "attack" | "block";
  fromCardID: string;
  toSeatID?: string;
  toCardID?: string;
  geo: ArrowGeometry;
  board: BoardSize;
}

// midpointOffset is the arc's control point: bowed perpendicular to
// the chord by ~18% of its length, always toward the top of the board
// so attack arcs don't dive through the hand fan.
export function midpointOffset(
  x1: number,
  y1: number,
  x2: number,
  y2: number,
): { cx: number; cy: number } {
  const mx = (x1 + x2) / 2;
  const my = (y1 + y2) / 2;
  const dx = x2 - x1;
  const dy = y2 - y1;
  const len = Math.hypot(dx, dy) || 1;
  const nx = -dy / len;
  const ny = dx / len;
  const bow = len * 0.18;
  const candA = { cx: mx + nx * bow, cy: my + ny * bow };
  const candB = { cx: mx - nx * bow, cy: my - ny * bow };
  return candA.cy < candB.cy ? candA : candB;
}

export function arrowGeometry(from: Point, to: Point): ArrowGeometry {
  const ctrl = midpointOffset(from.x, from.y, to.x, to.y);
  return { x1: from.x, y1: from.y, x2: to.x, y2: to.y, cx: ctrl.cx, cy: ctrl.cy };
}

// ---- Intercept arcs (#4728, mockup A) ----
//
// Each attack is one quadratic arc from the EDGE of the attacker to the
// avatar ring of the player, or the edge of the planeswalker or battle,
// it attacks, so the art and the life total stay clear. A block is drawn
// ON the attack: the arc stops at a node beside the blockers, on the
// attacker's side of them, each blocker runs a short line into that
// node, and the rest of the way is a faint dotted run. All of it is
// plain geometry over board-relative rectangles, measured by
// CombatArrows.svelte, so it is unit-tested here.

// Rect is a measured element, board-relative: top-left corner and size.
export interface Rect {
  x: number;
  y: number;
  w: number;
  h: number;
}

export function rectCentre(r: Rect): Point {
  return { x: r.x + r.w / 2, y: r.y + r.h / 2 };
}

// Gaps and sizes, in board pixels.
export const ARC_START_PAD = 4; // attacker's edge to the line's start
export const ARC_END_PAD = 5; // line's tip to a card target's edge
export const ARC_RING_PAD = 6; // line's tip to an avatar ring
export const ARC_BOW = 0.16; // the bow, as a fraction of the chord
export const INTERCEPT_GAP = 24; // the node's distance from the blockers' row
export const NODE_RADIUS = 13;
export const HEAD_SIZE = 12;
export const CAP_HALF = 7; // half the width of a block line's flat cap
export const SEAT_CAP_RADIUS = 4.5;

// edgePoint is where the ray from r's centre towards `toward` leaves r,
// moved `pad` further along the ray. A round anchor (an avatar ring) is
// the circle inscribed in r.
export function edgePoint(r: Rect, toward: Point, pad: number, round = false): Point {
  const c = rectCentre(r);
  const dx = toward.x - c.x;
  const dy = toward.y - c.y;
  const len = Math.hypot(dx, dy);
  if (len === 0) return c;
  const ux = dx / len;
  const uy = dy / len;
  if (round) {
    const rad = Math.min(r.w, r.h) / 2 + pad;
    return { x: c.x + ux * rad, y: c.y + uy * rad };
  }
  const sx = dx === 0 ? Infinity : r.w / 2 / Math.abs(dx);
  const sy = dy === 0 ? Infinity : r.h / 2 / Math.abs(dy);
  const s = Math.min(sx, sy);
  return { x: c.x + dx * s + ux * pad, y: c.y + dy * s + uy * pad };
}

// bowControl is the control point of an arc from a to b: bowed sideways
// by ARC_BOW of the chord, towards the board's vertical centre line, so
// lines from one row fan inwards instead of crossing. A chord with no
// sideways choice (one through the centre line, or a level one) bows
// towards the top of the board, away from the hand.
export function bowControl(a: Point, b: Point, midX: number, bow = ARC_BOW): Point {
  const mx = (a.x + b.x) / 2;
  const my = (a.y + b.y) / 2;
  const dx = b.x - a.x;
  const dy = b.y - a.y;
  const len = Math.hypot(dx, dy) || 1;
  let nx = -dy / len;
  let ny = dx / len;
  const side = (midX - mx) * nx;
  if (Math.abs(side) > 1e-6 && Math.abs(midX - mx) > 1) {
    if (side < 0) {
      nx = -nx;
      ny = -ny;
    }
  } else if (ny > 0) {
    nx = -nx;
    ny = -ny;
  }
  const k = len * bow;
  return { x: mx + nx * k, y: my + ny * k };
}

// qPoint is the arc at t.
export function qPoint(g: ArrowGeometry, t: number): Point {
  const u = 1 - t;
  return {
    x: u * u * g.x1 + 2 * u * t * g.cx + t * t * g.x2,
    y: u * u * g.y1 + 2 * u * t * g.cy + t * t * g.y2,
  };
}

// splitArc cuts an arc at t (de Casteljau) into two arcs that draw it
// exactly.
export function splitArc(
  g: ArrowGeometry,
  t: number,
): { first: ArrowGeometry; second: ArrowGeometry } {
  const p1 = { x: g.x1 + (g.cx - g.x1) * t, y: g.y1 + (g.cy - g.y1) * t };
  const p2 = { x: g.cx + (g.x2 - g.cx) * t, y: g.cy + (g.y2 - g.cy) * t };
  const m = { x: p1.x + (p2.x - p1.x) * t, y: p1.y + (p2.y - p1.y) * t };
  return {
    first: { x1: g.x1, y1: g.y1, cx: p1.x, cy: p1.y, x2: m.x, y2: m.y },
    second: { x1: m.x, y1: m.y, cx: p2.x, cy: p2.y, x2: g.x2, y2: g.y2 },
  };
}

// arcEndDirection is the unit direction the arc is travelling in at its
// end, which is where an arrowhead or a cap points.
export function arcEndDirection(g: ArrowGeometry): Point {
  let dx = g.x2 - g.cx;
  let dy = g.y2 - g.cy;
  if (Math.hypot(dx, dy) < 1e-6) {
    dx = g.x2 - g.x1;
    dy = g.y2 - g.y1;
  }
  const len = Math.hypot(dx, dy) || 1;
  return { x: dx / len, y: dy / len };
}

// attackArc is the arc from an attacker to what it attacks: from the
// attacker's edge to the target's ring (round) or edge, bowed by
// bowControl. Each end is measured towards the control point, so the
// line leaves and arrives along its own curve.
export function attackArc(
  from: Rect,
  to: Rect,
  opts: { round: boolean; midX: number },
): ArrowGeometry {
  const fc = rectCentre(from);
  const tc = rectCentre(to);
  const endPad = opts.round ? ARC_RING_PAD : ARC_END_PAD;
  let a = edgePoint(from, tc, ARC_START_PAD);
  let b = edgePoint(to, fc, endPad, opts.round);
  const c = bowControl(a, b, opts.midX);
  a = edgePoint(from, c, ARC_START_PAD);
  b = edgePoint(to, c, endPad, opts.round);
  return { x1: a.x, y1: a.y, cx: c.x, cy: c.y, x2: b.x, y2: b.y };
}

// arcFromPoints is attackArc's shape between two points already on the
// edges: the shape a ghost redraws from cached or fresh endpoints.
export function arcFromPoints(a: Point, b: Point, midX: number): ArrowGeometry {
  const c = bowControl(a, b, midX);
  return { x1: a.x, y1: a.y, cx: c.x, cy: c.y, x2: b.x, y2: b.y };
}

// unionRect is the smallest rect holding every rect given.
export function unionRect(rs: readonly Rect[]): Rect {
  const x = Math.min(...rs.map((r) => r.x));
  const y = Math.min(...rs.map((r) => r.y));
  const right = Math.max(...rs.map((r) => r.x + r.w));
  const bottom = Math.max(...rs.map((r) => r.y + r.h));
  return { x, y, w: right - x, h: bottom - y };
}

// interceptT is where on an attack arc its block node goes: the point
// that crosses a line INTERCEPT_GAP outside the blockers' row, on the
// side the attacker comes from, so the node never covers a blocker and
// the block lines stay short. Attacker below the blockers: under their
// row; above: over it; level with them: beside them. When the attacker
// is nearer than two gaps, the line is halfway between the two, so the
// node covers neither. Kept to 0.05..0.9 of the arc, off both ends.
export function interceptT(
  arc: ArrowGeometry,
  attacker: Rect,
  blockers: readonly Rect[],
  gap = INTERCEPT_GAP,
): number {
  const u = unionRect(blockers);
  const a = rectCentre(attacker);
  let axis: "x" | "y" = "y";
  let line: number;
  if (a.y > u.y + u.h) {
    const room = attacker.y - (u.y + u.h);
    line = u.y + u.h + (room > 0 && room < 2 * gap ? room / 2 : gap);
  } else if (a.y < u.y) {
    const room = u.y - (attacker.y + attacker.h);
    line = u.y - (room > 0 && room < 2 * gap ? room / 2 : gap);
  } else {
    axis = "x";
    if (a.x > u.x + u.w) {
      const room = attacker.x - (u.x + u.w);
      line = u.x + u.w + (room > 0 && room < 2 * gap ? room / 2 : gap);
    } else {
      const room = u.x - (attacker.x + attacker.w);
      line = u.x - (room > 0 && room < 2 * gap ? room / 2 : gap);
    }
  }
  let best = 0.7;
  let bestD = Infinity;
  for (let i = 0; i <= 170; i++) {
    const t = 0.05 + (0.85 * i) / 170;
    const d = Math.abs(qPoint(arc, t)[axis] - line);
    if (d < bestD) {
      bestD = d;
      best = t;
    }
  }
  return best;
}

// blockEnds is where a block line runs: from the side of the blocker
// that faces the node to just outside the node's disc.
export function blockEnds(
  blocker: Rect,
  node: Point,
  nodeR = NODE_RADIUS,
): { start: Point; end: Point } {
  const c = rectCentre(blocker);
  let start: Point;
  if (node.y > blocker.y + blocker.h) start = { x: c.x, y: blocker.y + blocker.h + 3 };
  else if (node.y < blocker.y) start = { x: c.x, y: blocker.y - 3 };
  else if (node.x > blocker.x + blocker.w) start = { x: blocker.x + blocker.w + 3, y: c.y };
  else start = { x: blocker.x - 3, y: c.y };
  return { start, end: nodeEntry(start, node, nodeR) };
}

// nodeEntry is where a line from `start` meets a node: just outside its
// disc, so the flat cap sits against the rim.
export function nodeEntry(start: Point, node: Point, nodeR = NODE_RADIUS): Point {
  const dx = node.x - start.x;
  const dy = node.y - start.y;
  const len = Math.hypot(dx, dy);
  const back = nodeR + 3;
  if (len <= back) return { ...start };
  return { x: node.x - (dx / len) * back, y: node.y - (dy / len) * back };
}

// blockLine is a block line's shape: it leaves the blocker square to
// the edge it starts on, then turns into the node.
export function blockLine(start: Point, end: Point): ArrowGeometry {
  const vertical = Math.abs(end.y - start.y) >= Math.abs(end.x - start.x);
  const c = vertical ? { x: start.x, y: end.y } : { x: end.x, y: start.y };
  return { x1: start.x, y1: start.y, cx: c.x, cy: c.y, x2: end.x, y2: end.y };
}

// trimEnd shortens an arc so a mark of `by` px at its end sits on the
// tip instead of over the line's round cap.
export function trimEnd(g: ArrowGeometry, by: number): ArrowGeometry {
  const len = Math.hypot(g.x2 - g.cx, g.y2 - g.cy) + Math.hypot(g.cx - g.x1, g.cy - g.y1);
  if (len <= by * 2) return g;
  return splitArc(g, 1 - by / len).first;
}

// headPath is a sharp arrowhead with its tip on the arc's end.
export function headPath(g: ArrowGeometry, size = HEAD_SIZE): string {
  const u = arcEndDirection(g);
  const px = -u.y;
  const py = u.x;
  const bx = g.x2 - u.x * size;
  const by = g.y2 - u.y * size;
  const w = size * 0.45;
  return `M ${g.x2} ${g.y2} L ${bx + px * w} ${by + py * w} L ${bx - px * w} ${by - py * w} Z`;
}

// capPath is a block line's flat cap: a bar across the line's end,
// "stopped here".
export function capPath(g: ArrowGeometry, half = CAP_HALF): string {
  const u = arcEndDirection(g);
  const px = -u.y * half;
  const py = u.x * half;
  return `M ${g.x2 + px} ${g.y2 + py} L ${g.x2 - px} ${g.y2 - py}`;
}

export function arcPathD(g: ArrowGeometry): string {
  return `M ${g.x1} ${g.y1} Q ${g.cx} ${g.cy} ${g.x2} ${g.y2}`;
}

// BOARD_RESIZE_TOLERANCE_PX absorbs sub-pixel layout noise.
const BOARD_RESIZE_TOLERANCE_PX = 1;

// ghostGeometry is where a ghost arrow is drawn: cached coordinates
// only for an endpoint that is gone, a fresh measurement for one still
// on the board. Null when the board has changed size since the cache
// was written — a cached point would then be a guess, so the ghost is
// dropped and the text cue carries the beat.
//
// `shape` builds the line between the two endpoints. The default is the
// original centre-to-centre arc; CombatArrows passes the intercept-arc
// shapes (#4728): arcFromPoints for an attack, blockLine for a block,
// with endpoints on the edges and the node. With neither endpoint fresh
// the cached line is drawn exactly as it was.
export type ArrowShape = (from: Point, to: Point) => ArrowGeometry;

export function ghostGeometry(
  cached: CachedArrow,
  boardNow: BoardSize,
  fromNow: Point | null,
  toNow: Point | null,
  shape: ArrowShape = arrowGeometry,
): ArrowGeometry | null {
  if (!sameBoard(boardNow, cached.board)) return null;
  if (!fromNow && !toNow) return cached.geo;
  const from = fromNow ?? { x: cached.geo.x1, y: cached.geo.y1 };
  const to = toNow ?? { x: cached.geo.x2, y: cached.geo.y2 };
  return shape(from, to);
}

// CachedPoint is one card tile's last measured board-relative centre,
// with the board size at the time.
export interface CachedPoint {
  at: Point;
  board: BoardSize;
}

function sameBoard(a: BoardSize, b: BoardSize): boolean {
  return (
    Math.abs(a.w - b.w) <= BOARD_RESIZE_TOLERANCE_PX &&
    Math.abs(a.h - b.h) <= BOARD_RESIZE_TOLERANCE_PX
  );
}

export interface ArrowInputs {
  // Arrows drawn right now, by ID: both endpoints mounted.
  live: { get(id: string): ArrowGeometry | undefined };
  // Last measured arrow geometry, by arrow ID.
  arrowCache: { get(id: string): CachedArrow | undefined };
  // Last measured card tile centres, by instance ID. Tiles are measured
  // on every frame they are on the board, long before combat, so this
  // knows both endpoints of an arrow that was never drawn.
  cardCache: { get(id: string): CachedPoint | undefined };
  board: BoardSize;
  // Fresh measurements of the ref's endpoints, or null for one that is
  // not on the board now.
  fromNow: Point | null;
  toNow: Point | null;
  // The line's shape between two endpoints (ghostGeometry). Defaults to
  // the centre-to-centre arc.
  shape?: ArrowShape;
}

// resolveArrow decides how a beat shows one arrow, and where:
//
//   1. live — the arrow is drawn right now: pulse it.
//   2. ghost from the arrow cache — it was drawn earlier (ghostGeometry).
//   3. ghost from card tiles — no usable arrow geometry. Typically the
//      arrow was never drawn, because the frame
//      that declared it and the frame that dealt the damage landed
//      inside one animation frame (a bot, or a fast network), but both
//      creatures' tiles were measured earlier. Each endpoint is a fresh
//      measurement if it is still on the board, else its cached centre.
//   4. none — the text cue carries the beat.
//
// A cached point measured on a board of another size is never used
// (the reflow rule): the ghost is dropped instead.
export function resolveArrow(
  ref: ArrowRef,
  inputs: ArrowInputs,
): { render: ArrowRender; geo: ArrowGeometry | null } {
  const liveGeo = inputs.live.get(ref.id);
  const cachedArrow = inputs.arrowCache.get(ref.id);
  const cachedIDs = { has: () => cachedArrow !== undefined };
  const render = arrowRender(ref.id, { has: () => liveGeo !== undefined }, cachedIDs);
  if (render === "live") return { render, geo: liveGeo! };
  if (render === "ghost") {
    const geo = ghostGeometry(
      cachedArrow!,
      inputs.board,
      inputs.fromNow,
      inputs.toNow,
      inputs.shape,
    );
    if (geo) return { render, geo };
    // The board changed size since the arrow was measured. A tile
    // re-measured after the resize can still place it.
  }
  const cachedPoint = (id: string | undefined): Point | null => {
    if (!id) return null;
    const c = inputs.cardCache.get(id);
    return c && sameBoard(c.board, inputs.board) ? c.at : null;
  };
  const from = inputs.fromNow ?? cachedPoint(ref.fromCardID);
  // A seat header is never cached: it is always mounted, so toNow is it.
  const to = inputs.toNow ?? (ref.kind === "block" ? cachedPoint(ref.toCardID) : null);
  if (!from || !to) return { render: "none", geo: null };
  return { render: "ghost", geo: (inputs.shape ?? arrowGeometry)(from, to) };
}

// pruneCardCache drops the tiles of cards no longer on the battlefield,
// unless combat or a pending cue may still need them (keepArrowCache).
// Cards still on the battlefield are kept: they are re-measured anyway.
export function pruneCardCache(
  cache: Map<string, CachedPoint>,
  onBattlefield: { has(id: string): boolean },
  keep: boolean,
): void {
  if (keep) return;
  for (const id of [...cache.keys()]) {
    if (!onBattlefield.has(id)) cache.delete(id);
  }
}

// The text cue keeps this far from the board's edges.
const CUE_EDGE_MARGIN_PX = 48;

// cueAnchor is where a step's text cue sits: the average of its
// arrows' curve midpoints, so the label is next to the damage it
// describes, or the middle of the board when no arrow could be drawn.
export function cueAnchor(geos: readonly ArrowGeometry[], board: BoardSize): Point {
  let x = board.w / 2;
  let y = board.h / 2;
  if (geos.length > 0) {
    x = 0;
    y = 0;
    for (const g of geos) {
      // Quadratic bezier at t = 0.5.
      x += 0.25 * g.x1 + 0.5 * g.cx + 0.25 * g.x2;
      y += 0.25 * g.y1 + 0.5 * g.cy + 0.25 * g.y2;
    }
    x /= geos.length;
    y /= geos.length;
  }
  const clamp = (v: number, max: number) =>
    max <= 2 * CUE_EDGE_MARGIN_PX
      ? max / 2
      : Math.min(max - CUE_EDGE_MARGIN_PX, Math.max(CUE_EDGE_MARGIN_PX, v));
  return { x: clamp(x, board.w), y: clamp(y, board.h) };
}

// The steps during which attack and block arrows exist, so their
// geometry is worth keeping.
const COMBAT_ARROW_STEPS = new Set([
  "declare_attackers",
  "declare_blockers",
  "first_strike_damage",
  "combat_damage",
  "last_strike_damage",
]);

// keepArrowCache: the geometry cache lives through combat and until
// the last scheduled cue has played, even after the game has moved on
// to end_combat. Outside that it is dropped.
export function keepArrowCache(step: string | undefined, pendingCues: number): boolean {
  return pendingCues > 0 || COMBAT_ARROW_STEPS.has(step ?? "");
}

// ---- Runtime: timers ----

export interface BeatHandlers {
  onCue(cue: ScheduledCue): void;
  // The text cue for this step comes down.
  onHide(stepSeq: number): void;
}

// BeatSequencer plays schedules on real timers. A later frame only
// ever ADDS cues: nothing but dispose() cancels one, so a frame that
// leaves combat_damage mid-sequence does not cut the remaining cues
// (ADR 0053, owner 2026-09-16). A later labelled cue for the same step
// pushes that step's hide time out; an earlier one never pulls it in.
export class BeatSequencer {
  private readonly cueTimers = new Set<ReturnType<typeof setTimeout>>();
  private readonly hideTimers = new Map<
    number,
    { handle: ReturnType<typeof setTimeout>; at: number }
  >();

  constructor(private readonly handlers: BeatHandlers) {}

  play(cues: readonly ScheduledCue[]): void {
    const start = Date.now();
    for (const cue of cues) {
      const handle = setTimeout(() => {
        // The cue counts as pending until onCue has RETURNED. The shell
        // prunes its geometry caches on `pending === 0` outside combat,
        // and it measures (and so prunes) inside onCue: deleting the
        // timer first let the last cue of a sequence that finished after
        // the step left combat prune away the very tiles it was about to
        // draw its ghost from.
        try {
          this.handlers.onCue(cue);
        } finally {
          this.cueTimers.delete(handle);
        }
      }, cue.atMs);
      this.cueTimers.add(handle);

      if (cue.label === null) continue;
      const at = start + cue.hideAtMs;
      const prev = this.hideTimers.get(cue.stepSeq);
      if (prev && prev.at >= at) continue;
      if (prev) clearTimeout(prev.handle);
      const hide = setTimeout(() => {
        this.hideTimers.delete(cue.stepSeq);
        this.handlers.onHide(cue.stepSeq);
      }, cue.hideAtMs);
      this.hideTimers.set(cue.stepSeq, { handle: hide, at });
    }
  }

  // pending is the number of cues scheduled or playing right now: a cue
  // stops counting only once its onCue has returned.
  get pending(): number {
    return this.cueTimers.size;
  }

  dispose(): void {
    for (const h of this.cueTimers) clearTimeout(h);
    for (const { handle } of this.hideTimers.values()) clearTimeout(handle);
    this.cueTimers.clear();
    this.hideTimers.clear();
  }
}

// BeatDirector is the per-component beat runtime: it folds each frame
// into the tracker and plays the frame's cues. A normal frame only ever
// adds cues. A frame that PRIMES (a re-prime after a reconnect or a
// replay scrubber jump) cancels every pending cue and hide first, by
// swapping in a fresh sequencer, and tells the shell to clear what is on
// screen: those cues belong to frames this client is no longer showing,
// and firing them against the new frame would flash a stale label.
export class BeatDirector {
  private tracker = emptyBeatTracker();
  private sequencer: BeatSequencer;

  constructor(private readonly handlers: BeatHandlers & { onReset(): void }) {
    this.sequencer = new BeatSequencer(handlers);
  }

  frame(log: readonly LogEvent[] | undefined, opts: FrameOptions): FramePlan {
    const plan = planFrame(this.tracker, log, opts);
    this.tracker = plan.tracker;
    if (plan.primed) {
      this.sequencer.dispose();
      this.sequencer = new BeatSequencer(this.handlers);
      this.handlers.onReset();
    }
    this.sequencer.play(plan.cues);
    return plan;
  }

  get pending(): number {
    return this.sequencer.pending;
  }

  dispose(): void {
    this.sequencer.dispose();
  }
}
