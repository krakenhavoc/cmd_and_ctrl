// wallTimers.ts — S8-20 (owner answer Q11 (a)): a card's real-time timer
// on the table clock, as a player's marker shows it. The server sends how
// much was left as the frame was made and whether it is counting down; the
// marker counts down from that locally between frames. Pure, so the
// countdown and its wording are unit-tested.

import type { WallTimerView } from "./protocol";

function pad(n: number): string {
  return n < 10 ? `0${n}` : `${n}`;
}

/** "29:41", or "1:02:03" for an hour or more; whole seconds, rounded up. */
export function formatTimerLeft(ms: number): string {
  const s = Math.max(0, Math.ceil(ms / 1000));
  const h = Math.floor(s / 3600);
  const m = Math.floor((s % 3600) / 60);
  const sec = s % 60;
  return h > 0 ? `${h}:${pad(m)}:${pad(sec)}` : `${m}:${pad(sec)}`;
}

/** What is left now: counted down from the frame while the timer runs. */
export function timerLeftNow(t: WallTimerView, receivedAt: number, now: number): number {
  if (!t.running) return Math.max(0, t.remaining_ms);
  return Math.max(0, t.remaining_ms - Math.max(0, now - receivedAt));
}

/** The marker's title: whose timer, and how it stands. */
export function timerTitle(t: WallTimerView, leftMs: number): string {
  const whose = t.source_name ? `${t.source_name}'s timer` : "A card's timer";
  if (leftMs <= 0) return `${whose} has run out`;
  if (!t.running) return `${whose}: ${formatTimerLeft(leftMs)} left (paused while a seat is away)`;
  return `${whose}: ${formatTimerLeft(leftMs)} left`;
}
