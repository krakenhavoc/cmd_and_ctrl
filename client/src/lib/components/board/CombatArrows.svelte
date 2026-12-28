<script lang="ts">
  // CombatArrows is the full-board SVG overlay that draws a curved
  // line from each declared attacker to its target — opponent header
  // for an attack, attacker card for a block. Anchored to the .board
  // container with `position: absolute; pointer-events: none;` so it
  // never intercepts clicks.
  //
  // Source/target positions are read from the live DOM via
  // `getBoundingClientRect()` on `[data-instance-id="…"]` (cards) and
  // `[data-seat-id="…"]` (player headers), then translated into
  // board-relative coordinates. Every lookup goes through boardAnchor,
  // so while a seat's board is expanded over the table (ADR 0120 §3) an
  // arrow ends on the overlay's copy of a card or avatar. Re-measured
  // on every snapshot tick and on board resize, since opponent
  // rotation, the hand fan, and the auto-sized rows can all reflow card
  // positions independently of the combat state itself.
  //
  // The arrows themselves use a quadratic bezier curve with a control
  // point pulled toward the table centre, which reads as "an arc
  // across the table" rather than a straight gunfire line. Attacks
  // get a warm red; blocks get a cool blue. A small triangle marker
  // is placed at the target end so the direction is unambiguous.
  //
  // #187 / ADR 0053: combat damage beats. When a combat had a
  // first-strike step, the log tags each combat damage entry with the
  // step that dealt it, and this overlay cues the two steps one after
  // the other: a pulse on each live arrow the beat's damage travelled
  // along, a fading ghost arrow from cached geometry where an endpoint
  // has already left the battlefield, and a text cue ("First strike",
  // "Regular damage") that is real text in a live region. All the
  // rules — which entries are new, beat membership, the pause, live vs
  // ghost — live in lib/combatBeats.ts and are unit-tested there; this
  // file only measures, draws and renders. Cues are overlays: the board
  // already shows the frame's end state and input stays live under
  // them (pointer-events: none throughout).
  //
  // ADR 0134 §1: the beat clock is shared with CombatStrikes (the
  // lunges), so it lives in lib/combatCues.svelte.ts, owned by Board.
  // This overlay subscribes to it and ignores ordinary combat's
  // unlabelled beats, which are the strike layer's alone.
  //
  // #4327: an attacker the viewer has staged (#3266) but not yet sent is
  // drawn too, dashed in the attack colour, the way #3898 draws a blocker
  // still being collected for a group, so each staged creature shows
  // where it will go before the declaration. Staging is the viewer's
  // own, so only the viewer sees these.
  //
  // #4728 (owner pick: mockup A, "intercept arcs"): every combat line is
  // anchored at EDGES, not centres: an attack runs from the attacker's
  // edge to the defender's avatar ring or the planeswalker's or battle's
  // edge, cased (a dark --casing under the colour) so it reads over any
  // art, with a sharp arrowhead. A block is drawn ON the attack: the arc
  // stops at a shield node beside the blockers, on the attacker's side,
  // with a count when there are two or more; each blocker runs a short
  // blue line with a flat cap into the node, and the rest of the way is
  // a faint dotted run. Attack and block differ by shape (arrowhead
  // against flat cap and shield), not by colour alone. Pointing at any
  // end of a pairing (the attacker, what it attacks, a blocker) brings
  // that pairing forward and dims the others. The geometry is pure and
  // lives in lib/combatBeats.ts ("Intercept arcs"), unit-tested there.
  //
  // #4327 (owner pick (a)): the line stays --attack, a game signal that
  // never changes meaning, and a small cap in the attacking player's
  // seat colour (seatColor) sits where it leaves the creature, so at a
  // four-player table whose attacks are whose reads at a glance.

  import { onDestroy, untrack } from "svelte";
  import { get } from "svelte/store";
  import type { CardView, GameView } from "../../protocol";
  import { blockedAttackersOf } from "../../attackTargets";
  import { gameFinished } from "../../match";
  import { blockBoard } from "../../blockPick";
  import { EASE, cancelAnimations, canAnimate, run } from "../../motion";
  import { settings } from "../../settings";
  import { seatColor } from "../../colors";
  import {
    cardAnchors,
    cardSelector,
    findAnchor,
    findStandIn,
    seatSelector,
  } from "../../boardAnchor";
  import { boardExpandLayout } from "../../boardExpand";
  import type { CombatCues } from "../../combatCues.svelte";
  import {
    ARC_END_PAD,
    ARC_RING_PAD,
    ARC_START_PAD,
    HEAD_SIZE,
    NODE_RADIUS,
    SEAT_CAP_RADIUS,
    arcFromPoints,
    arcPathD,
    attackArc,
    beatMode,
    blockEnds,
    blockLine,
    capPath,
    cueAnchor,
    cueSummary,
    edgePoint,
    headPath,
    interceptT,
    keepArrowCache,
    midpointOffset,
    nodeEntry,
    pruneCardCache,
    qPoint,
    rectCentre,
    resolveArrow,
    splitArc,
    trimEnd,
    type ArrowGeometry,
    type ArrowShape,
    type BeatTag,
    type CachedArrow,
    type CachedPoint,
    type Point,
    type Rect,
    type ScheduledCue,
  } from "../../combatBeats";
  import { followUntilStill } from "../../stillFrames";

  interface Props {
    view: GameView;
    boardEl: HTMLElement | null;
    // ADR 0134 §1: the board's shared beat clock. Board.svelte owns it,
    // folds each frame into it (and primes it across a reconnect or a
    // replay toggle), and this overlay only listens.
    cues: CombatCues;
    // #1467: false while the fan stack lane is up. It draws its own
    // target arrows from its tiles, and two sets of arrows from one
    // stack item would read as two spells.
    stackTargets?: boolean;
    // #4327: the viewer's staged attackers and their targets.
    staged?: readonly { attacker: string; target: string }[];
  }

  const NO_STAGED: readonly { attacker: string; target: string }[] = [];
  const {
    view,
    boardEl,
    cues: givenCues,
    stackTargets = true,
    staged = NO_STAGED,
  }: Props = $props();
  // Fixed for the life of the overlay: the clock is never swapped.
  const cues = untrack(() => givenCues);

  type Pair =
    | { kind: "attack"; id: string; fromCardID: string; toSeatID: string }
    | { kind: "block"; id: string; fromCardID: string; toCardID: string }
    // #3898: a creature in the group being collected for a menace
    // attacker, not sent yet: dashed until the group is complete.
    | { kind: "block-pending"; id: string; fromCardID: string; toCardID: string }
    // #4327: a staged attacker, not declared yet: dashed until it is.
    | { kind: "attack-pending"; id: string; fromCardID: string; toTargetID: string }
    | { kind: "stack-target-player"; id: string; fromStackID: string; toSeatID: string }
    | { kind: "stack-target-card"; id: string; fromStackID: string; toCardID: string };

  const pairs = $derived.by((): Pair[] => {
    const out: Pair[] = [];
    // #8974: a finished game keeps its last combat on the wire, but
    // nothing is attacking. The last beat still plays, as a ghost.
    if (!gameFinished(view)) addCombatPairs(out);
    addStackPairs(out);
    return out;
  });

  function addCombatPairs(out: Pair[]): void {
    const byID = new Map<string, CardView>();
    for (const c of view.battlefield.cards) byID.set(c.instance_id, c);
    // #8789: a creature whose planeswalker or battle has left is still
    // attacking, but it attacks nothing (CR 506.4c). Its old target can be
    // the top card of a graveyard, which is on screen too, so the arrow is
    // drawn only to a seat or a permanent.
    const attackable = (id: string) => byID.has(id) || view.seats.some((s) => s.id === id);
    for (const c of view.battlefield.cards) {
      if (c.attacking_target && attackable(c.attacking_target)) {
        out.push({
          kind: "attack",
          id: `atk-${c.instance_id}`,
          fromCardID: c.instance_id,
          toSeatID: c.attacking_target,
        });
      }
      // #1706: one arrow per attacker a multi-blocker blocks.
      for (const target of blockedAttackersOf(c)) {
        if (!byID.has(target)) continue;
        out.push({
          kind: "block",
          id:
            target === c.blocking_target
              ? `blk-${c.instance_id}`
              : `blk-${c.instance_id}-${target}`,
          fromCardID: c.instance_id,
          toCardID: target,
        });
      }
    }
    const group = $blockBoard?.group;
    if (group && byID.has(group.attacker)) {
      for (const b of group.blockers) {
        out.push({
          kind: "block-pending",
          id: `pend-${b}-${group.attacker}`,
          fromCardID: b,
          toCardID: group.attacker,
        });
      }
    }
    for (const s of staged) {
      const c = byID.get(s.attacker);
      if (!c || c.attacking_target) continue;
      out.push({
        kind: "attack-pending",
        id: `stg-${s.attacker}`,
        fromCardID: s.attacker,
        toTargetID: s.target,
      });
    }
  }

  function addStackPairs(out: Pair[]): void {
    // S14: stack-item target arrows. Each StackItem carries its
    // announce-time targets[]; draw one arrow per player / card slot
    // so the board shows who each spell is aimed at. Self / none
    // slots don't produce arrows (no visual referent).
    for (const item of stackTargets ? (view.stack_items ?? []) : []) {
      for (let i = 0; i < (item.targets?.length ?? 0); i++) {
        const t = item.targets![i];
        if (t.kind === "player" && t.id) {
          out.push({
            kind: "stack-target-player",
            id: `stk-${item.id}-p-${i}`,
            fromStackID: item.id,
            toSeatID: t.id,
          });
        } else if (t.kind === "card" && t.id) {
          out.push({
            kind: "stack-target-card",
            id: `stk-${item.id}-c-${i}`,
            fromStackID: item.id,
            toCardID: t.id,
          });
        }
      }
    }
  }

  type ArrowKind =
    | "attack"
    | "attack-pending"
    | "block"
    | "block-pending"
    | "stack-target-player"
    | "stack-target-card";

  interface ArrowGeo extends ArrowGeometry {
    id: string;
    kind: ArrowKind;
    // #4728: the attacker whose pairing this line belongs to, for the
    // hover focus. Unset on stack-target arrows.
    pair?: string;
    // #4728: a blocked attack line stops at its node; `cut` is where on
    // the arc (0..1). The arc itself (x1..x2) is the whole line, which
    // a damage pulse still travels (trample).
    cut?: number;
    // #4327 (a): the attacking player's seat colour, for the cap.
    seatColor?: string;
  }

  // #4728: one shield node per blocked attacker, on its arc.
  interface NodeGeo {
    attacker: string;
    x: number;
    y: number;
    count: number;
    // Every line into it is a block still being collected (#3898).
    pending: boolean;
  }

  // Raw: both are replaced whole, and an entry that did not move keeps its
  // object (keepStill), so only the lines that did are drawn again.
  let arrows = $state.raw<ArrowGeo[]>([]);
  let nodes = $state.raw<NodeGeo[]>([]);

  // How far a line's end may drift from where it is drawn before it is
  // drawn again. A flyer sways by about a pixel for as long as it stands,
  // and with a few of them in a wide attack every frame of every follow
  // rewrote every line, which paints and composites the board again.
  const REDRAW_PX = 0.5;
  const REDRAW_CUT = 0.001;

  function isStill(a: Record<string, unknown>, b: Record<string, unknown>): boolean {
    const keys = Object.keys(a);
    if (keys.length !== Object.keys(b).length) return false;
    return keys.every((k) => {
      const [x, y] = [a[k], b[k]];
      if (typeof x !== "number" || typeof y !== "number") return x === y;
      if (k === "count") return x === y;
      return Math.abs(x - y) <= (k === "cut" ? REDRAW_CUT : REDRAW_PX);
    });
  }

  // `next` with each entry that is still where it is drawn swapped for the
  // drawn one, or `drawn` itself when that is all of them.
  function keepStill<T extends object>(drawn: T[], next: T[], idOf: (t: T) => string): T[] {
    const was = new Map(drawn.map((t) => [idOf(t), t]));
    const out = next.map((t) => {
      const old = was.get(idOf(t));
      return old && isStill(old as Record<string, unknown>, t as Record<string, unknown>) ? old : t;
    });
    return out.length === drawn.length && out.every((t, i) => t === drawn[i]) ? drawn : out;
  }

  function isAttack(kind: ArrowKind): boolean {
    return kind === "attack" || kind === "attack-pending";
  }
  function isBlock(kind: ArrowKind): boolean {
    return kind === "block" || kind === "block-pending";
  }

  // What one recomputeArrows has already found, so a wide attack does
  // not search the whole board again for each end of each line. Null
  // outside it: the DOM can have changed since.
  let found: { tiles: Map<string, HTMLElement>; other: Map<string, HTMLElement | null> } | null =
    null;

  // elRect is an element's board-relative box, found through boardAnchor.
  function elRect(boardRect: DOMRect, sel: string): Rect | null {
    if (!boardEl) return null;
    let el = found?.other.get(sel);
    if (el === undefined) {
      el = findAnchor(boardEl, sel);
      found?.other.set(sel, el);
    }
    return el ? toRect(boardRect, el) : null;
  }

  function tileRect(boardRect: DOMRect, cardID: string): Rect | null {
    if (!found) return elRect(boardRect, cardSelector(cardID));
    const el = found.tiles.get(cardID);
    return el ? toRect(boardRect, el) : null;
  }

  function toRect(boardRect: DOMRect, el: Element): Rect {
    const r = el.getBoundingClientRect();
    return { x: r.left - boardRect.left, y: r.top - boardRect.top, w: r.width, h: r.height };
  }

  function rectIn(boardRect: DOMRect, sel: string): Point | null {
    const r = elRect(boardRect, sel);
    return r ? rectCentre(r) : null;
  }

  // cardRect is a battlefield card's board-relative box: its tile, or,
  // when its controller's board is drawn as the reflow's avatar card
  // (ADR 0077 §6 as amended, #4065), that card. A blocker on a seat
  // shrunk to its avatar still draws its line, from that player.
  function cardRect(boardRect: DOMRect, cardID: string): Rect | null {
    const tile = tileRect(boardRect, cardID);
    if (tile || !boardEl) return tile;
    const controller = view.battlefield.cards.find((c) => c.instance_id === cardID)?.controller;
    const el = controller ? findStandIn(boardEl, controller) : null;
    return el ? toRect(boardRect, el) : null;
  }

  function cardIn(boardRect: DOMRect, cardID: string): Point | null {
    const r = cardRect(boardRect, cardID);
    return r ? rectCentre(r) : null;
  }

  // targetRect is what an attack is aimed at: a player's avatar (drawn
  // as a ring), or a planeswalker or battle on the battlefield.
  function targetRect(boardRect: DOMRect, id: string): { rect: Rect; round: boolean } | null {
    const seat = elRect(boardRect, seatSelector(id));
    if (seat) return { rect: seat, round: true };
    const card = cardRect(boardRect, id);
    return card ? { rect: card, round: false } : null;
  }

  // attackerColor is the attacking player's seat colour (#4327 (a)).
  function attackerColor(cardID: string): string {
    const controller = view.battlefield.cards.find((c) => c.instance_id === cardID)?.controller;
    const seat = view.seats.find((p) => p.id === controller)?.seat ?? -1;
    return seatColor(seat);
  }

  function recomputeArrows(): void {
    if (!boardEl) {
      arrows = [];
      nodes = [];
      return;
    }
    found = { tiles: cardAnchors(boardEl), other: new Map() };
    try {
      measureArrows(boardEl, found.tiles);
    } finally {
      found = null;
    }
  }

  function measureArrows(boardEl: HTMLElement, tiles: Map<string, HTMLElement>): void {
    const boardRect = boardEl.getBoundingClientRect();
    const board = { w: boardRect.width, h: boardRect.height };
    const midX = boardRect.width / 2;
    const next: ArrowGeo[] = [];
    const nextNodes: NodeGeo[] = [];

    // Attack lines, declared and staged: edge to ring or edge.
    const attacks = new Map<string, { geo: ArrowGeo; from: Rect }>();
    for (const p of pairs) {
      if (p.kind !== "attack" && p.kind !== "attack-pending") continue;
      const from = cardRect(boardRect, p.fromCardID);
      const to = targetRect(boardRect, p.kind === "attack" ? p.toSeatID : p.toTargetID);
      if (!from || !to) continue;
      const geo: ArrowGeo = {
        id: p.id,
        kind: p.kind,
        pair: p.fromCardID,
        seatColor: attackerColor(p.fromCardID),
        ...attackArc(from, to.rect, { round: to.round, midX }),
      };
      attacks.set(p.fromCardID, { geo, from });
      next.push(geo);
      if (p.kind === "attack") cacheArrow(p.id, "attack", p.fromCardID, geo, board, p.toSeatID);
    }

    // Blocks, grouped by the attacker they block: one node on its arc.
    type BlockPair = Extract<Pair, { kind: "block" | "block-pending" }>;
    const blocks = new Map<string, { p: BlockPair; rect: Rect }[]>();
    for (const p of pairs) {
      if (p.kind !== "block" && p.kind !== "block-pending") continue;
      const rect = cardRect(boardRect, p.fromCardID);
      if (!rect) continue;
      const list = blocks.get(p.toCardID) ?? [];
      list.push({ p, rect });
      blocks.set(p.toCardID, list);
    }
    for (const [attacker, list] of blocks) {
      const atk = attacks.get(attacker);
      let node: Point | null = null;
      if (atk) {
        const t = interceptT(
          atk.geo,
          atk.from,
          list.map((b) => b.rect),
        );
        atk.geo.cut = t;
        node = qPoint(atk.geo, t);
        nextNodes.push({
          attacker,
          x: node.x,
          y: node.y,
          count: list.length,
          pending: list.every((b) => b.p.kind === "block-pending"),
        });
      }
      for (const { p, rect } of list) {
        let g: ArrowGeometry;
        if (node) {
          const e = blockEnds(rect, node);
          g = blockLine(e.start, e.end);
        } else {
          // The attack line is not drawn (its target is not on the
          // table): the block runs to the attacker's edge instead.
          const ar = cardRect(boardRect, attacker);
          if (!ar) continue;
          const a = edgePoint(rect, rectCentre(ar), ARC_START_PAD);
          const b = edgePoint(ar, rectCentre(rect), ARC_END_PAD);
          g = arcFromPoints(a, b, midX);
        }
        const geo: ArrowGeo = { id: p.id, kind: p.kind, pair: attacker, ...g };
        next.push(geo);
        if (p.kind === "block") {
          cacheArrow(p.id, "block", p.fromCardID, geo, board, undefined, p.toCardID);
        }
      }
    }

    // S14 stack-target arrows: centre to centre, as before.
    for (const p of pairs) {
      if (p.kind !== "stack-target-player" && p.kind !== "stack-target-card") continue;
      const from = rectIn(boardRect, `[data-stack-item-id="${cssEscape(p.fromStackID)}"]`);
      if (!from) continue;
      // Card targets can live in two places: the battlefield (via
      // data-instance-id on Card.svelte) or the stack (via
      // data-stack-item-id on StackOverlay's item div). For spell
      // stack items, id and instance_id are the same UUID (see
      // server/internal/game/stack.go StackItem.ID doc) so either
      // attribute resolves. Try the battlefield first; fall back
      // to the stack to cover Counterspell-style stack-on-stack
      // targeting.
      const to =
        p.kind === "stack-target-player"
          ? rectIn(boardRect, seatSelector(p.toSeatID))
          : (cardIn(boardRect, p.toCardID) ??
            rectIn(boardRect, `[data-stack-item-id="${cssEscape(p.toCardID)}"]`));
      if (!to) continue;
      const ctrl = midpointOffset(from.x, from.y, to.x, to.y);
      next.push({
        id: p.id,
        kind: p.kind,
        x1: from.x,
        y1: from.y,
        x2: to.x,
        y2: to.y,
        cx: ctrl.cx,
        cy: ctrl.cy,
      });
    }
    arrows = keepStill(arrows, next, (a) => a.id);
    nodes = keepStill(nodes, nextNodes, (n) => n.attacker);
    measureTiles(boardRect, tiles);
  }

  // ADR 0053: keep the last measured geometry of every combat arrow, so
  // a beat can still draw it after an endpoint has left.
  function cacheArrow(
    id: string,
    kind: "attack" | "block",
    fromCardID: string,
    g: ArrowGeometry,
    board: { w: number; h: number },
    toSeatID?: string,
    toCardID?: string,
  ): void {
    geoCache.set(id, {
      kind,
      fromCardID,
      toSeatID,
      toCardID,
      geo: { x1: g.x1, y1: g.y1, x2: g.x2, y2: g.y2, cx: g.cx, cy: g.cy },
      board,
    });
  }

  // ---- Combat damage beats (#187, ADR 0053) ----

  // geoCache is each attack / block arrow's last measured geometry,
  // keyed by arrow ID. Deliberately not reactive: nothing renders from
  // it directly. Kept through combat and until the last scheduled cue
  // has played (keepArrowCache), cleared on prime.
  const geoCache = new Map<string, CachedArrow>();

  // cardCache is every battlefield tile's last measured centre, keyed
  // by instance ID. It exists because arrows are measured in a
  // requestAnimationFrame: when the declare-blockers frame and the
  // combat damage frame land inside one animation frame (a bot, a fast
  // network), the block arrow is never measured and geoCache has
  // nothing for it. The tiles were measured on every earlier frame they
  // were on the board, so resolveArrow can still build the ghost from
  // them. Same lifetime rules as geoCache for cards that have left.
  const cardCache = new Map<string, CachedPoint>();

  function measureTiles(boardRect: DOMRect, tiles: Map<string, HTMLElement>): void {
    const onBattlefield = new Set(view.battlefield.cards.map((c) => c.instance_id));
    const board = { w: boardRect.width, h: boardRect.height };
    // One element per ID, the one rectIn's findAnchor picks.
    for (const [id, el] of tiles) {
      if (!onBattlefield.has(id)) continue;
      const r = el.getBoundingClientRect();
      cardCache.set(id, {
        at: { x: r.left + r.width / 2 - boardRect.left, y: r.top + r.height / 2 - boardRect.top },
        board,
      });
    }
    pruneCardCache(cardCache, onBattlefield, keepArrowCache(view.turn?.step, cues.pending));
  }

  // One pulse (on a live arrow) or ghost (from cached geometry). Each
  // removes itself when its tween completes.
  interface BeatEffect {
    key: string;
    style: "pulse" | "ghost";
    kind: "attack" | "block";
    geo: ArrowGeometry;
    durationMs: number;
  }
  let effects = $state<BeatEffect[]>([]);
  let effectCounter = 0;

  // One text cue per combat_damage step, positioned next to the
  // damage it describes. Lines join as beats are cued.
  interface CueBox {
    stepSeq: number;
    x: number;
    y: number;
    lines: { tag: BeatTag; label: string; summary: string }[];
  }
  let cueBoxes = $state<CueBox[]>([]);

  // The shared clock cancels every pending cue when a frame primes, and
  // onReset clears what those cues had put on screen. Each frame it has
  // folded in, the geometry caches are dropped if nothing needs them.
  const unsubscribe = cues.subscribe({
    onCue: playCue,
    onHide: (stepSeq) => {
      cueBoxes = cueBoxes.filter((b) => b.stepSeq !== stepSeq);
    },
    onReset: () => {
      cueBoxes = [];
      effects = [];
      geoCache.clear();
      cardCache.clear();
    },
    onFrame: () => dropCacheIfDone(),
  });
  onDestroy(unsubscribe);

  function dropCacheIfDone(): void {
    const keep = keepArrowCache(view.turn?.step, cues.pending);
    if (!keep) geoCache.clear();
    pruneCardCache(cardCache, new Set(view.battlefield.cards.map((c) => c.instance_id)), keep);
  }

  function onBattlefield(cardID: string | undefined): boolean {
    return !!cardID && view.battlefield.cards.some((c) => c.instance_id === cardID);
  }

  // ghostEnds is where a beat's ghost runs now (#4728): the endpoints
  // of the intercept-arc shape for the parts still on the board, and
  // null for a part that has gone (its cached point is used). A card
  // counts only while it is on the battlefield: a dead creature's
  // instance can still be drawn in a graveyard pile, and a ghost must
  // not point there.
  function ghostEnds(
    boardRect: DOMRect,
    ref: ScheduledCue["arrows"][number],
    seatID: string | undefined,
  ): { fromNow: Point | null; toNow: Point | null; shape: ArrowShape } {
    const midX = boardRect.width / 2;
    const cached = geoCache.get(ref.id);
    const from = onBattlefield(ref.fromCardID) ? cardRect(boardRect, ref.fromCardID) : null;
    if (ref.kind === "attack") {
      const shape: ArrowShape = (a, b) => arcFromPoints(a, b, midX);
      const to = seatID ? targetRect(boardRect, seatID) : null;
      if (from && to) {
        const g = attackArc(from, to.rect, { round: to.round, midX });
        return { fromNow: { x: g.x1, y: g.y1 }, toNow: { x: g.x2, y: g.y2 }, shape };
      }
      // The attacker has gone: the cached line as it was, or, never
      // drawn, a line from its last tile to the avatar's ring.
      if (cached || !to) return { fromNow: null, toNow: null, shape };
      const last = cardCache.get(ref.fromCardID)?.at ?? rectCentre(to.rect);
      return {
        fromNow: null,
        toNow: edgePoint(to.rect, last, to.round ? ARC_RING_PAD : ARC_END_PAD, to.round),
        shape,
      };
    }
    // A block: from the blocker's facing side to its attacker's node,
    // when that attack line is still drawn.
    const nd = nodes.find((n) => n.attacker === ref.toCardID);
    const node = nd ? { x: nd.x, y: nd.y } : null;
    if (from && node) {
      const e = blockEnds(from, node);
      return { fromNow: e.start, toNow: e.end, shape: blockLine };
    }
    if (from) {
      const end = cached ? { x: cached.geo.x2, y: cached.geo.y2 } : null;
      const toward = end ?? cardCache.get(ref.toCardID ?? "")?.at ?? null;
      return {
        fromNow: toward ? blockEnds(from, toward).start : rectCentre(from),
        toNow: null,
        shape: blockLine,
      };
    }
    if (node) {
      const start = cached
        ? { x: cached.geo.x1, y: cached.geo.y1 }
        : (cardCache.get(ref.fromCardID)?.at ?? null);
      return { fromNow: null, toNow: start ? nodeEntry(start, node) : node, shape: blockLine };
    }
    return { fromNow: null, toNow: null, shape: blockLine };
  }

  function playCue(cue: ScheduledCue): void {
    if (!boardEl) return;
    // ADR 0134 §1: ordinary combat's unlabelled beat carries no pulse
    // and no text: it is the strike layer's alone.
    if (!cue.labelled) return;
    // Measure now: the frame that carried the beat has rendered, so
    // the live set is the end state's, not the previous frame's. This
    // also refreshes the tiles still on the board.
    recomputeArrows();
    const boardRect = boardEl.getBoundingClientRect();
    const board = { w: boardRect.width, h: boardRect.height };
    const live = new Map(arrows.map((a) => [a.id, a]));

    const drawn: {
      id: string;
      style: "pulse" | "ghost";
      kind: "attack" | "block";
      geo: ArrowGeometry;
    }[] = [];
    for (const ref of cue.arrows) {
      const seatID = ref.toSeat !== undefined ? view.seats[ref.toSeat]?.id : undefined;
      if (ref.kind === "attack" && !seatID) continue;
      const { render, geo } = resolveArrow(ref, {
        live,
        arrowCache: geoCache,
        cardCache,
        board,
        ...ghostEnds(boardRect, ref, seatID),
      });
      // "none": no geometry, or only geometry from a board of another
      // size. The text cue carries the beat.
      if (render === "none" || !geo) continue;
      drawn.push({ id: ref.id, style: render === "live" ? "pulse" : "ghost", kind: ref.kind, geo });
    }

    // Motion is decided again at cue time, so turning reduce-motion on
    // mid-sequence starts no further tween.
    const s = get(settings);
    const motion =
      cue.motion &&
      beatMode(s.animations.enabled, s.animations.damagePopups, s.accessibility.reduceMotion) ===
        "full";
    if (motion && drawn.length > 0) {
      effects = [
        ...effects,
        ...drawn.map((d) => ({
          key: `${cue.stepSeq}-${cue.tag}-${d.id}-${effectCounter++}`,
          style: d.style,
          kind: d.kind,
          geo: d.geo,
          durationMs: cue.effectMs,
        })),
      ];
    }

    if (cue.label !== null) {
      const line = { tag: cue.tag, label: cue.label, summary: cueSummary(cue) };
      const existing = cueBoxes.find((b) => b.stepSeq === cue.stepSeq);
      if (existing) {
        cueBoxes = cueBoxes.map((b) =>
          b.stepSeq === cue.stepSeq
            ? { ...b, lines: [...b.lines.filter((l) => l.tag !== cue.tag), line] }
            : b,
        );
      } else {
        const at = cueAnchor(
          drawn.map((d) => d.geo),
          board,
        );
        cueBoxes = [...cueBoxes, { stepSeq: cue.stepSeq, x: at.x, y: at.y, lines: [line] }];
      }
    }
    // This cue still counts as pending until playCue returns, so drop
    // the caches only after it has: the microtask runs once the
    // sequencer has released it.
    queueMicrotask(dropCacheIfDone);
  }

  // beatEffect runs one pulse or ghost: in and out within its beat,
  // then removes itself. Only ever mounted in "full" mode.
  function beatEffect(node: SVGPathElement, effect: BeatEffect) {
    const peak = effect.style === "pulse" ? 0.85 : 0.5;
    // In to the peak and back out within the beat, each half eased.
    const anim = run(
      node,
      [
        { opacity: 0, offset: 0, easing: EASE.sineInOut },
        { opacity: peak, offset: 0.5, easing: EASE.sineInOut },
        { opacity: 0, offset: 1 },
      ],
      { duration: effect.durationMs },
    );
    // A cancelled one (the node went first) does not clear the effect:
    // the teardown that cancelled it owns that.
    void anim.done.then((finished) => {
      if (finished) effects = effects.filter((e) => e.key !== effect.key);
    });
    return {
      destroy() {
        anim.cancel();
      },
    };
  }

  // CSS.escape is the spec-correct selector escape but isn't typed on
  // every TS lib target; this thin wrapper keeps the call sites short
  // and falls back to identity on the (vanishingly unlikely) chance
  // it's missing.
  function cssEscape(s: string): string {
    return typeof CSS !== "undefined" && typeof CSS.escape === "function" ? CSS.escape(s) : s;
  }

  // Recompute on snapshot change (pairs change → DOM positions may
  // have shifted because the new card just mounted) AND on board
  // resize. requestAnimationFrame the first measurement so newly-
  // mounted DOM nodes have laid out before we read their rects, and
  // measure on until the rows have finished refitting (a turned tablet).
  // ADR 0120 §3: and when the expanded board opens, closes, changes
  // seat or resizes, because its copy of a card is the anchor then.
  $effect(() => {
    void pairs;
    void view;
    void $boardExpandLayout;
    if (!boardEl) return;
    let stop = followUntilStill(measureEnds);
    const obs = new ResizeObserver(() => {
      stop();
      stop = followUntilStill(measureEnds);
    });
    obs.observe(boardEl);
    return () => {
      stop();
      obs.disconnect();
    };
  });

  function measureEnds(): number[] {
    recomputeArrows();
    return arrows.flatMap((a) => [a.x1, a.y1, a.x2, a.y2]);
  }

  // ---- Hover focus (#4728) ----

  // The pairings to bring forward: those whose attacker, target or
  // blocker the pointer (or keyboard focus) is on. Null when none.
  let focus = $state<ReadonlySet<string> | null>(null);

  function pairingsAt(target: EventTarget | null): ReadonlySet<string> | null {
    if (!(target instanceof Element)) return null;
    const hit = target.closest<HTMLElement>("[data-instance-id], [data-seat-id]");
    const id = hit?.dataset.instanceId ?? hit?.dataset.seatId;
    if (!id) return null;
    const out = new Set<string>();
    for (const p of pairs) {
      if (p.kind === "attack" && (p.fromCardID === id || p.toSeatID === id)) out.add(p.fromCardID);
      if (p.kind === "attack-pending" && (p.fromCardID === id || p.toTargetID === id)) {
        out.add(p.fromCardID);
      }
      if (
        (p.kind === "block" || p.kind === "block-pending") &&
        (p.fromCardID === id || p.toCardID === id)
      ) {
        out.add(p.toCardID);
      }
    }
    return out.size > 0 ? out : null;
  }

  $effect(() => {
    const el = boardEl;
    if (!el) return;
    const over = (e: Event) => {
      const next = pairingsAt(e.target);
      const same =
        next === focus ||
        (next !== null &&
          focus !== null &&
          next.size === focus.size &&
          [...next].every((id) => focus!.has(id)));
      if (!same) focus = next;
    };
    const leave = () => {
      focus = null;
    };
    // #8772: a focused button that Svelte takes off the board fires
    // focusout in the middle of Svelte's own update, where writing state
    // throws. The write waits for the update to end; a focusin that came
    // first (focus moving from one card to the next) keeps its pairing.
    let blurs = 0;
    const focusIn = (e: Event) => {
      blurs++;
      over(e);
    };
    const focusOut = () => {
      const mine = ++blurs;
      queueMicrotask(() => {
        if (mine === blurs) leave();
      });
    };
    el.addEventListener("pointerover", over);
    el.addEventListener("pointerleave", leave);
    el.addEventListener("focusin", focusIn);
    el.addEventListener("focusout", focusOut);
    return () => {
      el.removeEventListener("pointerover", over);
      el.removeEventListener("pointerleave", leave);
      el.removeEventListener("focusin", focusIn);
      el.removeEventListener("focusout", focusOut);
      blurs++;
    };
  });

  function focused(pair: string | undefined): boolean {
    return pair !== undefined && focus !== null && focus.has(pair);
  }

  // ---- Drawing ----

  // An attack line's solid run: to its node when blocked, else to just
  // short of the arrowhead's tip. `rest` is the dotted run past a node.
  function solidRun(a: ArrowGeo): ArrowGeometry {
    return a.cut !== undefined ? splitArc(a, a.cut).first : trimEnd(a, HEAD_SIZE * 0.6);
  }
  function restRun(a: ArrowGeo): ArrowGeometry | null {
    return a.cut !== undefined ? splitArc(a, a.cut).second : null;
  }

  // A line for something not sent yet: dashed, and not drawn on.
  function pending(kind: ArrowKind): boolean {
    return kind === "block-pending" || kind === "attack-pending";
  }

  // Motion off by any of the three signals (DESIGN.md §4): the setting,
  // the animations switch, or the OS preference before settings load.
  function motionAllowed(): boolean {
    const s = get(settings);
    if (s.accessibility.reduceMotion || !s.animations.enabled) return false;
    if (typeof window !== "undefined" && typeof window.matchMedia === "function") {
      if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) return false;
    }
    return true;
  }

  // Animate each new line in by tweening its stroke-dashoffset from
  // pathLength → 0, so arrows "draw on" rather than popping in. Keyed
  // by ARROW id so re-mounts (a card replays its attack declaration)
  // re-fire the draw. The parameter is the path's `d`, or "" for a
  // staged or collecting line, which is never drawn on: the dash is the
  // point. With reduced motion the line is simply there.
  function drawOn(node: SVGPathElement, d: string) {
    if (!d || !canAnimate(node) || !motionAllowed()) return {};
    let drawn = d;
    const len = node.getTotalLength();
    // Replace a draw still running on this node, then leave it fully
    // drawn: the animation only walks the dash offset from len to 0.
    cancelAnimations(node);
    node.style.strokeDasharray = String(len);
    node.style.strokeDashoffset = "0";
    let running = true;
    // Once drawn, the line is a plain line again, so a later change of
    // its length (a block cuts it at a node, the board reflows) never
    // shows the draw's dash as a gap.
    const clear = () => {
      running = false;
      node.style.strokeDasharray = "";
      node.style.strokeDashoffset = "";
    };
    const anim = run(node, [{ strokeDashoffset: len }, { strokeDashoffset: 0 }], {
      duration: 340,
      easing: EASE.power2Out,
    });
    void anim.done.then((finished) => {
      if (finished) clear();
    });
    return {
      update(next: string) {
        if (next === drawn) return;
        drawn = next;
        if (running) {
          cancelAnimations(node);
          clear();
        }
      },
      destroy: () => cancelAnimations(node),
    };
  }
</script>

{#if arrows.length > 0 || effects.length > 0}
  <svg class="arrows" class:focusing={focus !== null} aria-hidden="true">
    <defs>
      <marker
        id="arrowhead-target"
        viewBox="0 0 10 10"
        refX="8"
        refY="5"
        markerWidth="6"
        markerHeight="6"
        orient="auto-start-reverse"
      >
        <path d="M 0 0 L 10 5 L 0 10 z" fill="#ffd07a" />
      </marker>
    </defs>
    {#each arrows as a (a.id)}
      {#if isAttack(a.kind)}
        {@const solid = arcPathD(solidRun(a))}
        {@const rest = restRun(a)}
        <!-- #4728: an attack. Cased line, arrowhead on the ring or edge,
             or stopped at its block node with a dotted rest. #4327 (a):
             the seat-colour cap where it leaves the creature. -->
        <g class="line attack-line" class:pending={pending(a.kind)} class:on={focused(a.pair)}>
          {#if rest}
            <path class="rest" d={arcPathD(rest)} />
          {/if}
          <path class="casing" d={solid} use:drawOn={pending(a.kind) ? "" : solid} />
          <path class={a.kind} d={solid} use:drawOn={pending(a.kind) ? "" : solid} />
          {#if a.cut === undefined}
            <path class="head-casing" d={headPath(a)} />
            <path class="head" d={headPath(a)} />
          {/if}
          <circle
            class="seat-cap"
            cx={a.x1}
            cy={a.y1}
            r={SEAT_CAP_RADIUS}
            style:fill={a.seatColor}
          />
        </g>
      {:else if isBlock(a.kind)}
        {@const d = arcPathD(a)}
        <!-- #4728: a block. Short, from the blocker into the node, with a
             flat cap: "stopped here". -->
        <g class="line block-line" class:pending={pending(a.kind)} class:on={focused(a.pair)}>
          <path class="casing" {d} use:drawOn={pending(a.kind) ? "" : d} />
          <path class={a.kind} {d} use:drawOn={pending(a.kind) ? "" : d} />
          <path class="cap-casing" d={capPath(a)} />
          <path class="cap" d={capPath(a)} />
        </g>
      {:else}
        <path d={arcPathD(a)} class={a.kind} marker-end="url(#arrowhead-target)" />
      {/if}
    {/each}
    <!-- #4728: the shield node on each blocked attack, with the number
         of blockers when there are two or more. -->
    {#each nodes as n (n.attacker)}
      <g
        class="node"
        class:pending={n.pending}
        class:on={focused(n.attacker)}
        transform="translate({n.x} {n.y})"
      >
        <circle class="node-disc" r={NODE_RADIUS} />
        <path
          class="node-shield"
          d="M12 3l7 3v5c0 4.6-3 8-7 10-4-2-7-5.4-7-10V6z"
          transform="translate(-7 -7) scale(0.5833)"
        />
        {#if n.count > 1}
          <rect
            class="count-bg"
            x={NODE_RADIUS + 1}
            y={-NODE_RADIUS - 7}
            width="22"
            height="14"
            rx="7"
          />
          <text class="count" x={NODE_RADIUS + 12} y={-NODE_RADIUS + 3.5} text-anchor="middle"
            >×{n.count}</text
          >
        {/if}
      </g>
    {/each}
    <!-- ADR 0053 beat effects. A pulse is a wide soft stroke over a
         live arrow. A ghost is its own style — thin, dashed, no glow,
         no arrowhead — so it never reads as a live arrow, and it fades
         out within its beat. -->
    {#each effects as e (e.key)}
      <path
        d={arcPathD(e.geo)}
        class="beat-{e.style} {e.kind}"
        style="opacity: 0"
        use:beatEffect={e}
      />
    {/each}
  </svg>
{/if}

<!-- The combat damage beat cue: real text, so it is in the
     accessibility tree (the SVG above is aria-hidden). The live region
     is always mounted, empty between beats, so a screen reader
     announces each cue as it joins. Shown in both modes; only the
     arrow effects are motion. -->
<div class="beat-cues" role="status" aria-live="polite">
  {#each cueBoxes as box (box.stepSeq)}
    <div class="beat-cue" style:left="{box.x}px" style:top="{box.y}px">
      {#each box.lines as line (line.tag)}
        <span class="beat-line {line.tag}"
          >{line.label}<span class="sr-only">, {line.summary}</span></span
        >
      {/each}
    </div>
  {/each}
</div>

<style>
  .arrows {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    pointer-events: none;
    z-index: 35;
    overflow: visible;
  }
  path {
    fill: none;
    stroke-width: 3;
    stroke-linecap: round;
    stroke-linejoin: round;
  }
  /* #4728: a combat line is drawn over a dark casing so it reads on any
     art, in place of the old blurred drop-shadow. */
  path.casing,
  path.cap-casing {
    stroke: var(--casing);
    stroke-width: 6.5;
  }
  path.cap-casing {
    stroke-width: 7;
  }
  path.attack,
  path.attack-pending {
    stroke: var(--attack);
    stroke-width: 3;
  }
  path.block,
  path.block-pending {
    stroke: var(--block);
    stroke-width: 2.6;
  }
  path.cap {
    stroke: var(--block);
    stroke-width: 3.2;
  }
  path.head-casing {
    fill: var(--casing);
    stroke: var(--casing);
    stroke-width: 3;
  }
  path.head {
    fill: var(--attack);
    stroke: none;
  }
  /* Past a block node: where the attack would have gone. */
  path.rest {
    stroke: var(--attack);
    stroke-width: 1.6;
    stroke-dasharray: 2 6;
    opacity: 0.55;
  }
  /* #4327 (a): whose attack this is, in the attacking seat's colour. */
  .seat-cap {
    stroke: var(--casing);
    stroke-width: 2;
  }
  /* #3898, #4327: not sent yet, so dashed, casing and colour together. */
  .line.pending path.casing,
  .line.pending path.attack-pending,
  .line.pending path.block-pending {
    stroke-dasharray: 5 5;
    stroke-linecap: butt;
  }
  .node-disc {
    fill: var(--surface);
    stroke: var(--block);
    stroke-width: 2.5;
  }
  .node.pending .node-disc {
    stroke-dasharray: 3 3;
  }
  .node-shield {
    fill: color-mix(in srgb, var(--block) 30%, transparent);
    stroke: var(--block);
    stroke-width: 2.4;
  }
  .count-bg {
    fill: var(--block);
  }
  .count {
    fill: var(--bg);
    font-family: var(--font-mono);
    font-size: 10px;
    font-weight: 700;
  }
  /* #4728: pointing at any end of a pairing brings it forward. */
  .line,
  .node {
    opacity: 0.92;
    transition: opacity 120ms var(--ease);
  }
  .arrows.focusing .line,
  .arrows.focusing .node {
    opacity: 0.18;
  }
  .arrows.focusing .line.on,
  .arrows.focusing .node.on {
    opacity: 1;
  }
  @media (prefers-reduced-motion: reduce) {
    .line,
    .node {
      transition: none;
    }
  }
  /* S14: stack-target arrows use the same gold palette as the
     AUTO badge + targeting banner — reads as "a catalog spell is
     pointing at this thing." Dashed to distinguish from combat's
     solid red/blue when both are drawn simultaneously. */
  path.stack-target-player,
  path.stack-target-card {
    stroke: var(--pick);
    stroke-dasharray: 6 4;
    /* Slight glow so the arrow reads against busy battlefield art. */
    filter: drop-shadow(0 0 4px rgba(0, 0, 0, 0.55));
  }
  /* ADR 0053 beat effects. Opacity is driven by the tween. */
  path.beat-pulse {
    stroke-width: 9;
    filter: blur(2px);
  }
  path.beat-ghost {
    stroke-width: 2;
    stroke-dasharray: 3 7;
    filter: none;
  }
  .beat-cues {
    position: absolute;
    inset: 0;
    pointer-events: none;
    z-index: 36;
    overflow: hidden;
  }
  .beat-cue {
    position: absolute;
    transform: translate(-50%, -50%);
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 4px;
  }
  .beat-line {
    font-family: var(--font-mono);
    font-size: 11px;
    letter-spacing: 0.12em;
    text-transform: uppercase;
    font-weight: 700;
    white-space: nowrap;
    padding: 4px 9px;
    border-radius: 999px;
    background: color-mix(in srgb, var(--surface) 92%, transparent);
    box-shadow: var(--shadow-lg);
    color: var(--fg);
    border: 1px solid color-mix(in srgb, var(--overlay-ink) 18%, transparent);
  }
  .beat-line.first_strike {
    border-color: color-mix(in srgb, var(--accent) 70%, transparent);
    color: var(--accent-strong);
  }
  .beat-line.regular {
    border-color: color-mix(in srgb, var(--attack) 60%, transparent);
  }
  .sr-only {
    position: absolute;
    width: 1px;
    height: 1px;
    padding: 0;
    margin: -1px;
    overflow: hidden;
    clip: rect(0, 0, 0, 0);
    white-space: nowrap;
    border: 0;
  }
</style>
