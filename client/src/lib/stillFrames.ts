// stillFrames.ts: keep an overlay on the cards while the table settles.
//
// Turning a tablet gives the board its new size in one frame, but each
// battlefield row then refits its cards over the next several (rowFit.ts:
// shrink, wrap, scroll, and a padding transition). An overlay that
// measured once on the resize drew its lines to where the cards had been,
// and kept them there until the next snapshot.

/** How far a point may drift and still count as still: a flyer sways. */
const STILL_PX = 2;
/** Frames in a row without a move before the overlay stops measuring. */
const STILL_FRAMES = 15;
/**
 * The same wait on the clock, for a page too busy to draw 60 frames a
 * second: fifteen slow frames of measuring a wide combat are over a
 * second of work, and the next update starts the wait again. A refit still
 * gets STILL_MIN_FRAMES to begin.
 */
const STILL_MS = 250;
const STILL_MIN_FRAMES = 5;
/** The most frames one follow measures, whatever keeps moving. */
const MAX_FRAMES = 240;

function same(a: readonly number[], b: readonly number[]): boolean {
  return a.length === b.length && a.every((v, i) => Math.abs(v - b[i]!) <= STILL_PX);
}

/**
 * followUntilStill calls `measure` on the next animation frame and on
 * every one after it until the coordinates it returns have stopped
 * moving. A measure that returns none (nothing is drawn) ends it at once.
 * Returns the cancel.
 */
export function followUntilStill(measure: () => readonly number[]): () => void {
  let raf = 0;
  let at: readonly number[] | null = null;
  let still = 0;
  let frames = 0;
  let since = 0;
  const step = () => {
    const now = measure();
    if (at !== null && same(now, at)) still++;
    else {
      at = now;
      still = 0;
      since = performance.now();
    }
    const settled =
      still >= STILL_FRAMES || (still >= STILL_MIN_FRAMES && performance.now() - since >= STILL_MS);
    if (now.length === 0 || settled || ++frames >= MAX_FRAMES) return;
    raf = requestAnimationFrame(step);
  };
  raf = requestAnimationFrame(step);
  return () => cancelAnimationFrame(raf);
}
