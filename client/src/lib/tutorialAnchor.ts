// tutorialAnchor.ts — resolving a tutorial step's anchor to the rect the
// scrim's hole covers (ADR 0076 §2.4, #1079).
//
// An anchor is a contract label from the registry (labels.ts, ADR 0125
// §2), a card's instance id (Card.svelte's data-instance-id), or a seat's
// portrait (PlayerIdentity's data-seat-id, which CombatArrows already
// reads; the portrait's own label changes with the life total, so it
// cannot be the anchor). A registered name is matched exactly; a dynamic
// entry's stem by prefix, suffix or substring (`^=`, `$=`, `*=`). The
// components render the same registry values, so a rename moves the
// anchor with it, and labels.test.ts fails on a label nobody renders.
//
// A card or a seat is looked up through boardAnchor (ADR 0120 §3), so
// while a seat's board is expanded over the table the spotlight goes
// round the overlay's copy, the one the player can see.
//
// "Missing" means no element, or only elements with no area: an empty
// list collapses to height 0, and a hole round nothing is exactly the
// "spotlighting empty space" §2.4 rules out. The caller advances the step.

import type { Anchor } from "./tutorial";
import { findCardAnchor, findSeatAnchor, hasSize } from "./boardAnchor";
import { isStem, type LabelRef, type StemMatch } from "./labels";

export interface AnchorRect {
  left: number;
  top: number;
  width: number;
  height: number;
}

function esc(s: string): string {
  return typeof CSS !== "undefined" && typeof CSS.escape === "function"
    ? CSS.escape(s)
    : s.replace(/["\\]/g, "\\$&");
}

const OPERATOR: Record<StemMatch, string> = { prefix: "^=", suffix: "$=", contains: "*=" };

/** labelSelector is the attribute selector a label anchor matches. */
export function labelSelector(ref: LabelRef): string {
  if (isStem(ref)) return `[aria-label${OPERATOR[ref.match]}"${esc(ref.stem)}"]`;
  return `[aria-label="${esc(ref)}"]`;
}

/** resolveAnchor finds the element an anchor names, or null. */
export function resolveAnchor(a: Anchor, root: ParentNode = document): Element | null {
  if ("cardID" in a) {
    return findCardAnchor(root, a.cardID, { accept: hasSize }) ?? findCardAnchor(root, a.cardID);
  }
  if ("seatID" in a) {
    // A seat's avatar is drawn in the board panel and again in the
    // collapsed seat summary, which can sit first in the DOM with no
    // area; the first copy with room is the one the hole goes round.
    return findSeatAnchor(root, a.seatID, { accept: hasSize }) ?? findSeatAnchor(root, a.seatID);
  }
  let scope: ParentNode = root;
  if (a.within !== undefined) {
    const within = root.querySelector(labelSelector(a.within));
    if (!within) return null;
    scope = within;
  }
  return scope.querySelector(labelSelector(a.label));
}

/**
 * anchorRect is the union of the anchors' viewport rects, or null when
 * none of them is on the page with any area. One missing anchor out of
 * several (step 10's creature row plus the opponent's medallion) still
 * spotlights the others.
 */
export function anchorRect(anchors: Anchor[], root: ParentNode = document): AnchorRect | null {
  let l = Infinity;
  let t = Infinity;
  let r = -Infinity;
  let b = -Infinity;
  for (const a of anchors) {
    const el = resolveAnchor(a, root);
    if (!el) continue;
    const box = litBox(el);
    if (!box) continue;
    l = Math.min(l, box.left);
    t = Math.min(t, box.top);
    r = Math.max(r, box.right);
    b = Math.max(b, box.bottom);
  }
  if (l === Infinity) return null;
  return { left: l, top: t, width: r - l, height: b - t };
}

/** Anchors closer than this (px) share one hole rather than cutting two. */
const MERGE_GAP = 24;

function near(a: AnchorRect, b: AnchorRect): boolean {
  return (
    a.left - MERGE_GAP <= b.left + b.width &&
    b.left - MERGE_GAP <= a.left + a.width &&
    a.top - MERGE_GAP <= b.top + b.height &&
    b.top - MERGE_GAP <= a.top + a.height
  );
}

function join(a: AnchorRect, b: AnchorRect): AnchorRect {
  const left = Math.min(a.left, b.left);
  const top = Math.min(a.top, b.top);
  return {
    left,
    top,
    width: Math.max(a.left + a.width, b.left + b.width) - left,
    height: Math.max(a.top + a.height, b.top + b.height) - top,
  };
}

/**
 * anchorRects is one hole per cluster of anchors: each anchor's own rect,
 * with rects that touch or sit within MERGE_GAP of each other joined.
 * Step 8 asks for the stack pile on the left and the dock's Pass on the
 * right, and one union box round both would light the whole table;
 * separate holes light only the two. A
 * missing anchor is left out, so an empty list means none is on the page.
 */
export function anchorRects(anchors: Anchor[], root: ParentNode = document): AnchorRect[] {
  const out: AnchorRect[] = [];
  for (const a of anchors) {
    const el = resolveAnchor(a, root);
    if (!el) continue;
    const box = litBox(el);
    if (!box) continue;
    out.push({
      left: box.left,
      top: box.top,
      width: box.right - box.left,
      height: box.bottom - box.top,
    });
  }
  for (let merged = true; merged; ) {
    merged = false;
    for (let i = 0; i < out.length && !merged; i++) {
      for (let j = i + 1; j < out.length; j++) {
        if (near(out[i], out[j])) {
          out[i] = join(out[i], out[j]);
          out.splice(j, 1);
          merged = true;
          break;
        }
      }
    }
  }
  return out;
}

/** sameRects compares two hole lists, to skip no-op updates. */
export function sameRects(a: AnchorRect[], b: AnchorRect[]): boolean {
  return a.length === b.length && a.every((r, i) => sameRect(r, b[i]));
}

type Box = { left: number; top: number; right: number; bottom: number };

/**
 * An open dock sheet (ActionDock.svelte), but not one that is folded
 * away, nor a stage, which covers the whole table: a hole round a stage
 * would light everything.
 */
const OPEN_SHEET = ".dock-sheet:not([hidden]):not(.stage)";

/**
 * litBox is what the hole covers for one element: the part of it that
 * shows, and with it the sheet it has open. A sheet grows up out of the
 * dock, outside the box of the dock and of its own dialog, so the
 * element's rect alone leaves the sheet and its buttons dimmed (#8919).
 */
function litBox(el: Element): Box | null {
  const box = visibleBox(el);
  const sheet = el.querySelector(OPEN_SHEET);
  const open = sheet && visibleBox(sheet);
  if (!box || !open) return box ?? open;
  return {
    left: Math.min(box.left, open.left),
    top: Math.min(box.top, open.top),
    right: Math.max(box.right, open.right),
    bottom: Math.max(box.bottom, open.bottom),
  };
}

const CLIPS = new Set(["hidden", "clip", "auto", "scroll"]);

/**
 * visibleBox is the part of an element its scrolling or clipping
 * ancestors let show, or null when none of it shows. A creature card
 * is taller than the creature row on a short panel, and the row
 * scrolls; the hole goes round the part of the card a player can see
 * and click, not the part scrolled out under the lands.
 */
function visibleBox(el: Element): Box | null {
  const box = el.getBoundingClientRect();
  let { left, top, right, bottom } = box;
  if (box.width <= 0 || box.height <= 0) return null;
  for (let p = el.parentElement; p; p = p.parentElement) {
    const cs = getComputedStyle(p);
    // A display: contents ancestor (the seat's rail) has no box of its own
    // and a 0 x 0 rect: it clips nothing, and reading it as a clip would
    // hide everything inside it.
    if (cs.display === "contents") continue;
    // The longhands, or the shorthand where an engine leaves them empty.
    const [ox, oy = ox] = (cs.overflow || "").split(/\s+/);
    const cx = CLIPS.has(cs.overflowX || ox);
    const cy = CLIPS.has(cs.overflowY || oy);
    if (!cx && !cy) continue;
    const pb = p.getBoundingClientRect();
    if (cx) {
      left = Math.max(left, pb.left);
      right = Math.min(right, pb.right);
    }
    if (cy) {
      top = Math.max(top, pb.top);
      bottom = Math.min(bottom, pb.bottom);
    }
  }
  if (right <= left || bottom <= top) return null;
  return { left, top, right, bottom };
}

/** sameRect compares two rects to the half pixel, to skip no-op updates. */
export function sameRect(a: AnchorRect | null, b: AnchorRect | null): boolean {
  if (a === null || b === null) return a === b;
  return (
    Math.abs(a.left - b.left) < 0.5 &&
    Math.abs(a.top - b.top) < 0.5 &&
    Math.abs(a.width - b.width) < 0.5 &&
    Math.abs(a.height - b.height) < 0.5
  );
}
