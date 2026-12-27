// seatNotch — the room a seated avatar keeps clear (ADR 0204).
//
// Every seat's identity sits at the middle of its hand's edge, in front
// of the fan (PlayerPanel.svelte). Two things must never end up under it:
//
//   - a permanent: the battlefield row next to the hand keeps a clear
//     band as deep as the identity reaches into it (§2, §3, call 3);
//   - one of the viewer's own hand cards: a card under the avatar dips
//     below it, so the fan's arc dips at its centre (§3, call 4).
//
// PlayerPanel measures the boxes and hands them here; these functions
// are the decisions, pinned by seatNotch.test.ts.

import { BACK_GAP } from "./backRow";

/** A vertical span in panel pixels. */
export interface VSpan {
  top: number;
  bottom: number;
}

/** A horizontal span in any one coordinate space. */
export interface HSpan {
  left: number;
  right: number;
}

/** The clear space kept between the identity and a row or a card. */
export const SEAT_CLEARANCE = 4;

export interface OverhangInput {
  /** The identity's drawn box: its top, and its lowest part (the life chip, badges). */
  identity: VSpan;
  /** The hand's row (the grid's bottom row, at the top edge on a top-row panel). */
  handRow: VSpan;
  /** The gap between grid rows. */
  rowGap: number;
  /** True when the hand is on the top edge (a top-row opponent). */
  handOnTop: boolean;
}

/**
 * seatOverhang is how far the identity reaches past its hand's row into
 * the battlefield next to it, plus the clearance: the depth of the band
 * that row keeps clear. Zero when the identity stays inside the hand's row.
 */
export function seatOverhang({ identity, handRow, rowGap, handOnTop }: OverhangInput): number {
  const reach = handOnTop
    ? identity.bottom + SEAT_CLEARANCE - (handRow.bottom + rowGap)
    : handRow.top - rowGap - (identity.top - SEAT_CLEARANCE);
  return Math.max(0, Math.round(reach));
}

/** Where the viewer's avatar sits over their fan, in the hand strip's x and y. */
export interface HandNotch {
  /** The avatar's horizontal extent (the portrait or its life chip, whichever is wider). */
  left: number;
  right: number;
  /** How far a card under it dips, in px. */
  depth: number;
}

export interface HandNotchInput {
  /** The portrait and the life chip, horizontally, in viewport px. */
  avatar: HSpan;
  /** The lowest drawn point of the identity, in viewport px. */
  avatarBottom: number;
  /** The top of the hand's strip, where a card at rest shows from, in viewport px. */
  handTop: number;
  /** The hand strip's left edge, in viewport px. */
  handLeft: number;
}

/**
 * handNotch converts the measured avatar into the hand strip's own x and
 * says how far a card under it must dip so its top shows below the
 * avatar's lowest point. Null when the avatar does not reach the hand.
 */
export function handNotch({
  avatar,
  avatarBottom,
  handTop,
  handLeft,
}: HandNotchInput): HandNotch | null {
  const depth = Math.round(avatarBottom + SEAT_CLEARANCE - handTop);
  if (depth <= 0 || avatar.right <= avatar.left) return null;
  return {
    left: Math.round(avatar.left - handLeft - SEAT_CLEARANCE),
    right: Math.round(avatar.right - handLeft + SEAT_CLEARANCE),
    depth,
  };
}

/** The gap the back row keeps from the viewer's avatar and its steppers. */
export const SEAT_BACK_GAP = 16;

/** The viewer's back row parted around their avatar: its grid columns and right padding, in px. */
export interface BackRowSplit {
  /** The left part's width, from the back row's left edge to the notch. */
  left: number;
  /** The clear notch under the avatar and its steppers. */
  notch: number;
  /** The right part's width, from the notch to the dock. */
  zones: number;
  /** The back row's right padding: the right part ends at the dock. */
  right: number;
}

export interface BackRowSplitInput {
  panelW: number;
  /** Where the back row's columns start, in panel x (the panel's padding, and the coach card's). */
  start: number;
  /** The avatar with its satellites (mana pool, steppers), in panel x. */
  avatar: HSpan;
  /** The dock's left edge, in panel x. */
  dockLeft: number;
}

/**
 * backRowSplit (ADR 0204 §3, call 3) parts the viewer's back row around
 * their avatar on a short narrow board, where the back row already spills
 * into the dock's row the avatar stands in, so no band above the avatar
 * can clear it (everywhere else the back row keeps a band clear and is
 * laid out as before). The lands go left of the avatar, the other
 * permanents right of it up to the dock, and the notch between stays
 * clear, so no permanent is under the avatar.
 */
export function backRowSplit({ panelW, start, avatar, dockLeft }: BackRowSplitInput): BackRowSplit {
  const notchLeft = avatar.left - SEAT_BACK_GAP;
  const notchRight = avatar.right + SEAT_BACK_GAP;
  return {
    left: Math.max(0, Math.round(notchLeft - start)),
    notch: Math.max(0, Math.round(notchRight - Math.max(start, notchLeft))),
    zones: Math.max(0, Math.round(dockLeft - PANEL_PAD - notchRight)),
    right: Math.max(0, Math.round(panelW - dockLeft)),
  };
}

/** The panel's padding: where the back row's area ends short of the dock's edge. */
export const PANEL_PAD = 8;

/** Which of the back row's zones go left of the notch, and which right. */
export interface BackRowParts<Z extends string> {
  left: Z[];
  right: Z[];
}

/**
 * partBackRow shares the parted back row's groups between its two parts
 * by the room each part has (backRow.ts weights: lands one per pile, a
 * walker or battle pile two). The lands always go left, and the groups
 * keep their order: the first ones go left while the left part's share
 * of the weight stays within its share of the width, the rest right, so
 * each part shrink-fits a fair load and none has to scroll.
 *
 * A group shrinks only so far, though, and the left part spills off the
 * board's edge, where nothing can scroll to it (#8765). So a group whose
 * least width (`min`) no longer fits left goes right if the rest fit
 * there, whatever the weights say.
 */
export function partBackRow<Z extends string>(
  landWeight: number,
  zones: readonly { zone: Z; weight: number; min?: number }[],
  leftWidth: number,
  rightWidth: number,
  landMin = 0,
): BackRowParts<Z> {
  const total = Math.max(0, landWeight) + zones.reduce((a, z) => a + Math.max(0, z.weight), 0);
  const room = leftWidth + rightWidth;
  const leftShare = room > 0 ? leftWidth / room : 0.5;
  const left: Z[] = [];
  const right: Z[] = [];
  let weight = Math.max(0, landWeight);
  // The least width of what is left so far, and of zones i.. on the right.
  let used = landMin;
  const leastFrom = (i: number) =>
    zones.slice(i).reduce((a, z, k) => a + (z.min ?? 0) + (k > 0 ? BACK_GAP : 0), 0);
  for (const [i, z] of zones.entries()) {
    const next = weight + Math.max(0, z.weight);
    const nextUsed = used + (used > 0 ? BACK_GAP : 0) + (z.min ?? 0);
    const mustGoRight = nextUsed > leftWidth && leastFrom(i) <= rightWidth;
    // Take the group left if that leaves the left part nearer its share
    // than leaving it out would.
    if (
      right.length === 0 &&
      !mustGoRight &&
      total > 0 &&
      Math.abs(next / total - leftShare) <= Math.abs(weight / total - leftShare)
    ) {
      left.push(z.zone);
      weight = next;
      used = nextUsed;
    } else {
      right.push(z.zone);
    }
  }
  return { left, right };
}

/**
 * slotDips is each hand card's dip: the notch's depth for a card whose
 * slot reaches under the avatar, else 0. `slots` are the slots' laid-out
 * spans in the strip's x (offsetLeft, before the fan's tilt), so a
 * tilted card's corner is allowed for by `tilt`.
 */
export function slotDips(slots: readonly HSpan[], notch: HandNotch | null, tilt = 6): number[] {
  return slots.map((s) =>
    notch && s.right + tilt > notch.left && s.left - tilt < notch.right ? notch.depth : 0,
  );
}
