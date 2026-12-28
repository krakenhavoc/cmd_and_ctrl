// hoverTapPreview.ts — #9765. Which sources a CLICKED cast will spend,
// shown before the click.
//
// With strict mana on (ADR 0118 §1) a click on a castable hand card
// casts it with `auto_tap: true` at once, so the player never saw which
// lands, rocks or creatures would pay until they were tapped. A drag
// (#1508) already asks `/auto-tap-preview` and rings the planned
// sources (`autoTapHighlight`, Card.svelte's `.autotap-planned`). This
// does the same for hovering or focusing the card: the same question,
// the same ring.
//
// The rules, kept here so the hand only reports pointer and focus:
//   - one fetch per card per snapshot, after HOVER_TAP_DELAY_MS, so
//     sweeping the pointer across the fan does not ask for every card;
//   - a response for a card no longer hovered, or for an older
//     snapshot, is dropped;
//   - the controller clears only a ring it set itself, so a drag's ring
//     (which the drag owns) is never wiped by a hover ending under it;
//   - a drag starting, or a snapshot changing, cancels the hover.

import type { AutoTapPreview } from "./api";
import { previewSourceIDs } from "./dragCast";

export const HOVER_TAP_DELAY_MS = 150;

export interface HoverTapDeps {
  fetchPreview: (cardID: string) => Promise<AutoTapPreview>;
  setHighlight: (ids: ReadonlySet<string>) => void;
  clearHighlight: () => void;
  schedule?: (fn: () => void, ms: number) => unknown;
  cancelScheduled?: (handle: unknown) => void;
}

export interface HoverTapController {
  // enter: the pointer or focus is on `cardID`. `snapKey` names the
  // board the answer is for; a different key drops any cached answer.
  enter(cardID: string, snapKey: unknown): void;
  // leave: the pointer or focus left `cardID`. Ignored for any other
  // card, so a late leave from the previous card does not clear this one.
  leave(cardID: string): void;
  // cancel: stop whatever the hover is doing and clear its ring, if it
  // set one (a drag starting, the hand unmounting).
  cancel(): void;
  // snapshot: the board changed. A ring for the old board is stale, so
  // it is cleared, and the card that was hovered is returned for the
  // caller to report again if it is still in the hand and still wanted.
  snapshot(snapKey: unknown): string | null;
  // owning: whether the ring on the board right now is the hover's.
  owning(): boolean;
}

export function createHoverTapController(deps: HoverTapDeps): HoverTapController {
  const schedule = deps.schedule ?? ((fn, ms) => setTimeout(fn, ms));
  const cancelScheduled =
    deps.cancelScheduled ?? ((h) => clearTimeout(h as ReturnType<typeof setTimeout>));

  let current: string | null = null;
  let currentKey: unknown = undefined;
  let timer: unknown = null;
  let token = 0;
  let owns = false;
  const cache = new Map<string, AutoTapPreview>();
  let cacheKey: unknown = undefined;

  function stopTimer(): void {
    if (timer !== null) {
      cancelScheduled(timer);
      timer = null;
    }
  }

  function release(): void {
    if (owns) {
      owns = false;
      deps.clearHighlight();
    }
  }

  function show(p: AutoTapPreview): void {
    const ids = previewSourceIDs(p);
    if (ids.length === 0) {
      release();
      return;
    }
    owns = true;
    deps.setHighlight(new Set(ids));
  }

  function resetCache(snapKey: unknown): void {
    if (snapKey !== cacheKey) {
      cache.clear();
      cacheKey = snapKey;
    }
  }

  return {
    enter(cardID, snapKey) {
      resetCache(snapKey);
      if (current === cardID && currentKey === snapKey) return;
      stopTimer();
      release();
      current = cardID;
      currentKey = snapKey;
      const reqID = ++token;
      const cached = cache.get(cardID);
      if (cached) {
        show(cached);
        return;
      }
      timer = schedule(() => {
        timer = null;
        if (reqID !== token) return;
        deps
          .fetchPreview(cardID)
          .then((p) => {
            if (snapKey === cacheKey) cache.set(cardID, p);
            if (reqID !== token || current !== cardID) return;
            show(p);
          })
          .catch(() => {
            // No preview, no ring: the click still casts, and the
            // server is the real answer.
          });
      }, HOVER_TAP_DELAY_MS);
    },
    leave(cardID) {
      if (current !== cardID) return;
      current = null;
      currentKey = undefined;
      token++;
      stopTimer();
      release();
    },
    cancel() {
      current = null;
      currentKey = undefined;
      token++;
      stopTimer();
      release();
    },
    snapshot(snapKey) {
      if (snapKey === cacheKey) return null;
      resetCache(snapKey);
      const card = current;
      current = null;
      currentKey = undefined;
      token++;
      stopTimer();
      release();
      return card;
    },
    owning() {
      return owns;
    },
  };
}

// hoverTapWanted is the gate the hand applies before reporting a hover:
// only a castable, non-land card of the viewer's own hand, only while a
// click would auto-tap (strict mana), and never while plays are held.
export function hoverTapWanted(opts: {
  isSelf: boolean;
  strictMana: boolean;
  playsHeld: boolean;
  legal: boolean;
  isLand: boolean;
  dragging: boolean;
}): boolean {
  return (
    opts.isSelf &&
    opts.strictMana &&
    !opts.playsHeld &&
    opts.legal &&
    !opts.isLand &&
    !opts.dragging
  );
}
