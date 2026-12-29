<script lang="ts">
  // StackLaneHost — the floating stack lane (#1467).
  //
  // When a player picks a stack style other than "compact", the stack
  // leaves the docked card in the attention strip and floats across
  // the middle of the table while anything is on it. It FLOATS: it is
  // absolutely positioned over the board, so the grid never reflows
  // when a spell is cast or the stack empties — a panel jumping under
  // the cursor mid-click is the one thing it must not cause.
  //
  // This component owns everything the three designs share, so a
  // design is presentation only:
  //
  //   - the model (lib/stackLane.ts), including the oracle text the
  //     effect summary may read, fetched through the /cards cache;
  //   - where the lane sits (see `measure` below);
  //   - the header: count, whose priority it is, split second (hold
  //     and Pass are the action dock's, ADR 0111 §7);
  //   - the controls handed to the design: counter, target a stack
  //     item, and the #322 hover preview (lib/stackHover.ts);
  //   - an aria-live region that reads out the top item's line, once.
  //
  // The design itself is STYLE_BODIES[style]: StackLanePile,
  // StackLaneFan, StackLaneSpotlight or StackLaneRibbon.
  //
  // ADR 0119 §1: the pile, the default, is placed differently from the
  // other three. They centre across the table; the pile anchors 12px
  // from the board's left edge (#3380, the ADR 0176 amendment: only on a
  // table whose top row has one seat; with two or more it is centred on
  // the seam between them, lib/stackPile.ts pileLeft), centred
  // vertically on the same seam but kept below
  // the attention strip's content and above a bottom-left fixture (the
  // tutorial's coach card, the dev dock), with its card sized to the
  // room it has and its cascade of lower cards as deep as fits, stepping
  // toward the board's centre (lib/stackPile.ts pileFit, cascadeInward;
  // the ADR 0119 amendment §A). It also gets a collapse button on
  // the header, and shrinks while the viewer chooses a target.
  //
  // #3429, ADR 0176: movable. The header is a drag handle for every
  // style, and a seat's saved spot (the same one the docked card uses,
  // so it follows the style) is the lane's top-left corner as a fraction
  // of the board, clamped on screen at the lane's size now without
  // rewriting the saved value. Each style's natural anchor maps onto it
  // by being a top-left too: the pile's is (12px, its computed top), the
  // other three's is the centred box's top-left. With a spot saved the
  // lane leaves its anchor for it (the three centred styles shrink to
  // 640px wide, since a full-width lane would have nowhere to move to);
  // with none, placement is untouched. The drag, save and reset are
  // lib/stackPlacement.svelte.ts, shared with the docked card.

  import { prioritySeatID } from "../../turnSeats";
  import type { Component } from "svelte";
  import { untrack } from "svelte";
  import type { CardView, GameView, StackItemView, StackPositionView } from "../../protocol";
  import {
    buildStackLane,
    type StackLaneControls,
    type StackLaneItem,
    type StackLaneStyle,
    type StackLaneStyleProps,
    type StackPileSizing,
  } from "../../stackLane";
  import { tableWaitLine, tableWaitShort } from "../../tableWait";
  import {
    PILE_INSET,
    bottomLeftFixtureTop,
    cascadeInward,
    pileBounds,
    pileColumn,
    pileFit,
    pileLeft,
    pileTop,
    seatAvatarClamps,
    seatSlots,
    stripContentBottom,
    sameSpan,
    tableSeams,
    type DockSpan,
  } from "../../stackPile";
  import { laneSpot } from "../../stackPosition";
  import { createStackPlacement } from "../../stackPlacement.svelte";
  import { createStackHover } from "../../stackHover";
  import { previewableCard } from "../../stackPreview";
  import { hoveredCard } from "../../cardTypes";
  import { settings } from "../../settings";
  import { targeting, isLegalCardTarget } from "../../targeting";
  import { metaFor } from "../../cardMetaCache";
  import { L } from "../../labels";
  import {
    RESOLVE_ALL_MIN,
    resolveAllRun,
    stackStops,
    toggleResolveAll,
    toggleStackStop,
  } from "../../stackRunState";
  import Icon from "../Icon.svelte";
  import StackLanePile from "./StackLanePile.svelte";
  import StackLaneFan from "./StackLaneFan.svelte";
  import StackLaneSpotlight from "./StackLaneSpotlight.svelte";
  import StackLaneRibbon from "./StackLaneRibbon.svelte";

  interface Props {
    view: GameView;
    viewerID: string | null;
    /** The .board element the lane is positioned against. */
    boardEl: HTMLElement | null;
    style: StackLaneStyle;
    /** #1307: Board's "the holder is considering a response" read. */
    considering?: boolean;
    /** Absent for a spectator, whose stack has no Counter (#8825). */
    onCounter?: (item: StackItemView) => void;
    onTargetStackItem?: (item: StackItemView) => void;
    // #1865: announce an ability of a spell on the stack (Lightning
    // Storm), through Board's chain. Undefined for a spectator.
    onActivateAbility?: (card: CardView, abilityIndex: number) => void;
    // #3429: the seat's saved spot and what a drop and a reset do about
    // it; a spectator passes no onSave / onReset.
    position?: StackPositionView | null;
    onSave?: (pos: StackPositionView) => void | Promise<void>;
    onReset?: () => void | Promise<void>;
    // #10138: Resolve all and Stop here. False for a spectator, who has no
    // priority to pass.
    runControls?: boolean;
  }

  const {
    view,
    viewerID,
    boardEl,
    style,
    considering = false,
    onCounter,
    onTargetStackItem,
    onActivateAbility,
    position = null,
    onSave,
    onReset,
    runControls = false,
  }: Props = $props();

  // A design is a component taking StackLaneStyleProps; adding one is
  // an entry here and nothing else.
  type StyleBody = Component<StackLaneStyleProps & { styleName: StackLaneStyle }>;
  const STYLE_BODIES: Record<StackLaneStyle, StyleBody> = {
    pile: StackLanePile,
    fan: StackLaneFan,
    spotlight: StackLaneSpotlight,
    ribbon: StackLaneRibbon,
  };
  const Body = $derived(STYLE_BODIES[style]);

  // ---- oracle text for the effect summary --------------------------
  // The stack's own spell cards, and (ADR 0119 §1, for the pile's image
  // alt) every ability's source the viewer may see — only ones the
  // viewer may read. The key is a string so the effect below
  // re-subscribes when the set of printings changes, not on every
  // snapshot.
  let oracle = $state<Record<string, string>>({});

  function abilitySourcePrintings(v: GameView): string[] {
    const sources = new Set(
      [...(v.stack_items ?? []), ...(v.pending_triggers ?? [])]
        .filter((it) => it.kind !== "spell")
        .map((it) => it.source_card_id),
    );
    if (sources.size === 0) return [];
    const zones = [
      v.battlefield?.cards ?? [],
      v.exile?.cards ?? [],
      ...v.seats.map((s) => s.graveyard?.cards ?? []),
      ...v.seats.map((s) => s.command?.cards ?? []),
    ];
    const out: string[] = [];
    for (const cards of zones) {
      for (const c of cards) {
        if (!sources.has(c.instance_id)) continue;
        const id = previewableCard(c)?.scryfall_id;
        if (id) out.push(id);
      }
    }
    return out;
  }

  const printingKey = $derived(
    [
      ...new Set([
        ...view.stack.cards
          .filter((c) => c.known_by_you === true && c.scryfall_id)
          .map((c) => c.scryfall_id as string),
        ...abilitySourcePrintings(view),
      ]),
    ]
      .sort()
      .join(","),
  );

  // #740: metaFor is called from an effect, never a derived, and the
  // subscriber only writes this component's own $state.
  $effect(() => {
    const ids = printingKey === "" ? [] : printingKey.split(",");
    const unsubs = ids.map((id) =>
      metaFor(id).subscribe((meta) => {
        const text = meta?.oracle_text;
        if (!text) return;
        untrack(() => {
          if (oracle[id] !== text) oracle = { ...oracle, [id]: text };
        });
      }),
    );
    return () => unsubs.forEach((u) => u());
  });

  function oracleTextFor(card: CardView): string | undefined {
    return card.scryfall_id ? oracle[card.scryfall_id] : undefined;
  }

  const priorityHolder = $derived(prioritySeatID(view));
  const waitingFor = $derived(tableWaitShort(view, viewerID));

  const model = $derived(
    buildStackLane({
      stack: view.stack,
      stackItems: view.stack_items,
      pendingTriggers: view.pending_triggers,
      // #3817: the triggers still asking for a target count as waiting.
      pendingChoices: view.pending_choices,
      seats: view.seats,
      battlefield: view.battlefield,
      exile: view.exile,
      planes: view.planechase?.face_up,
      viewerID,
      priorityHolder,
      splitSecondActive: view.split_second_active === true,
      considering,
      oracleTextFor,
    }),
  );

  // ---- controls ------------------------------------------------------
  const hover = createStackHover(hoveredCard);

  $effect(() => {
    hover.sync(model.items.map((it) => it.id));
  });
  $effect(() => {
    return () => hover.destroy();
  });

  const controls: StackLaneControls = $derived({
    counter: onCounter ? (item: StackLaneItem) => onCounter(item.raw) : undefined,
    // Only a stack item can be a target; a pending trigger is not on
    // the stack yet.
    targetable: (item: StackLaneItem) =>
      item.kind !== "pending" && $targeting !== null && isLegalCardTarget($targeting, item.id),
    target: (item: StackLaneItem) => onTargetStackItem?.(item.raw),
    hoverEnter: (item: StackLaneItem) =>
      hover.enter(item.id, item.previewCard, $settings.display.hoverDelayMs),
    hoverLeave: (item: StackLaneItem) => hover.leave(item.id),
    // #1865: the row is on the spell's own stack card, which is what
    // Board's chain reads the ability and its cost options from.
    activate: onActivateAbility
      ? (item: StackLaneItem, abilityIndex: number) => {
          const card = view.stack.cards.find((c) => c.instance_id === item.id);
          if (card) onActivateAbility(card, abilityIndex);
        }
      : undefined,
    // #10138: the viewer's own marks; nothing is sent.
    stopHere: runControls
      ? (id: string) => void toggleStackStop(id, view.stack_items ?? [])
      : undefined,
    stopMarked: (id: string) => $stackStops.ids.has(id),
  });

  // ---- position --------------------------------------------------------
  // The lane centres on the seam between the opponents' row and the
  // viewer's row. Every seated layout — 2, 3 or 4 players, quadrant or
  // row — puts the viewer's panel in the bottom grid row and every
  // opponent above it, so the seam is the top edge of the "self" slot
  // whatever the seat count, and measuring it means no per-layout
  // table to keep in step with Board's grid templates. With no seam
  // (a spectator's uniform grid, a table of one) it sits at the middle.
  //
  // Re-measured when the board or the self slot resizes, which covers
  // a window resize, a table-layout switch and an opponent expanding;
  // and clamped so a tall lane never hangs off the board's edge.
  let laneEl: HTMLElement | null = $state(null);
  let seamY = $state<number | null>(null);
  // #3380: the seam between two top-row seats, where the pile docks.
  let seamX = $state<number | null>(null);
  // #4065: the full boards' span when the row holds a reflow avatar card.
  let dock = $state<DockSpan | null>(null);
  let boardH = $state(0);
  let boardW = $state(0);
  let laneH = $state(0);
  let laneW = $state(0);
  // ADR 0119 §1, the pile's clamps: the attention strip's content
  // bottom and a bottom-left fixture's top, in board pixels.
  let stripBottom = $state<number | null>(null);
  let fixtureTop = $state<number | null>(null);

  const maxOf = (a: number | null, b: number | null): number | null =>
    a === null ? b : b === null ? a : Math.max(a, b);
  const minOf = (a: number | null, b: number | null): number | null =>
    a === null ? b : b === null ? a : Math.min(a, b);

  function measure(): void {
    if (!boardEl) return;
    const b = boardEl.getBoundingClientRect();
    boardH = b.height;
    boardW = b.width;
    // Half the grid's 8px gap above the self slot is the row seam.
    const seams = tableSeams(b.width, seatSlots(boardEl));
    seamY = seams.seamY;
    seamX = seams.seamX;
    // A span is a new object on every measure, and this runs inside an
    // effect: store it only when it moved, or the effect re-runs itself.
    if (!sameSpan(dock, seams.dock)) dock = seams.dock;
    laneH = laneEl?.offsetHeight ?? 0;
    laneW = laneEl?.offsetWidth ?? 0;
    if (style === "pile") {
      const left =
        pileLeft({ boardW: b.width, pileW: laneW, seamX: seams.seamX, dock: seams.dock }) ??
        PILE_INSET;
      // ADR 0204 §4: the default spot keeps clear of the seats' avatars
      // too, above and below; a pile the viewer has moved is where they
      // put it, avatar or not.
      const column = pileColumn(b.width, b.height, seams.seamX, seams.dock);
      const avatars = move.placed
        ? { above: null, below: null }
        : seatAvatarClamps(boardEl, seams.seamY, column.left, column.right);
      stripBottom = maxOf(stripContentBottom(boardEl), avatars.above);
      fixtureTop = minOf(bottomLeftFixtureTop(boardEl, left + laneW, left), avatars.below);
    } else {
      stripBottom = null;
      fixtureTop = null;
    }
  }

  $effect(() => {
    if (!boardEl) return;
    // Re-measure on every snapshot too: a seat expanding or collapsing
    // (ADR 0077) moves the seam without resizing the board.
    void view;
    void style;
    void collapsed;
    void model.items.length;
    // ADR 0204 §4: moving the pile, or resetting it, changes whether
    // the avatars clamp it.
    void move.placed;
    measure();
    if (typeof ResizeObserver === "undefined") return;
    const ro = new ResizeObserver(() => measure());
    ro.observe(boardEl);
    const self = boardEl.querySelector<HTMLElement>(':scope > .slot[data-pos="self"]');
    if (self) ro.observe(self);
    if (laneEl) ro.observe(laneEl);
    // The pile moves when the strip's content (a toast, a reveal)
    // grows or shrinks.
    const strip = boardEl.querySelector<HTMLElement>(
      `:scope > [role="region"][aria-label="${L.attention}"]`,
    );
    if (strip && style === "pile") ro.observe(strip);
    return () => ro.disconnect();
  });

  // In pixels from the board's top edge, or null for the CSS fallback.
  const laneTop = $derived.by((): number | null => {
    if (boardH <= 0) return null;
    if (style === "pile") {
      return pileTop({ boardH, seamY, pileH: laneH, stripBottom, fixtureTop });
    }
    const anchor = seamY ?? boardH / 2;
    const margin = 8;
    const top = anchor - laneH / 2;
    return Math.max(margin, Math.min(top, boardH - laneH - margin));
  });

  // In pixels from the board's left edge, or null for the CSS fallback
  // (the centred styles, and the pile on a table with one top-row seat).
  const laneLeft = $derived(
    style === "pile" ? pileLeft({ boardW, pileW: laneW, seamX, dock }) : null,
  );

  // ---- #3429 movable ---------------------------------------------------
  const move = createStackPlacement({
    position: () => position,
    onSave: () => onSave,
    onReset: () => onReset,
    panel: () => laneEl,
    board: () => boardEl,
    before: () => measure(),
  });
  // The lane's drawn top-left in board pixels: the saved spot when there
  // is one (and the board is measured), else its style's anchor.
  const spot = $derived(
    laneSpot(
      move.placed,
      { width: boardW, height: boardH },
      { width: laneW, height: laneH },
      { left: laneLeft, top: laneTop },
    ),
  );

  const stackCount = $derived(model.stackItems.length);

  // #9269: the top item's line is read once. A spell's effect comes from the
  // /cards cache a moment after the spell, so the announcer waits for it,
  // and an item it has read is not read again when its effect turns up
  // later still.
  const SPOKEN_WAIT_MS = 300;
  const line = $derived(model.spoken);
  const lineKey = $derived(model.spokenKey);
  let spoken = $state("");
  let spokenKey = "";
  $effect(() => {
    const [text, key] = [line, lineKey];
    if (!text) spoken = spokenKey = "";
    if (key === spokenKey) return;
    const timer = setTimeout(() => {
      spoken = text;
      spokenKey = key;
    }, SPOKEN_WAIT_MS);
    return () => clearTimeout(timer);
  });

  // ---- the pile's size, collapse and shrink (ADR 0119 §1) -------------
  // Folded to a tab for the rest of the stack's life; a new item on an
  // empty stack starts expanded.
  let collapsed = $state(false);
  $effect(() => {
    if (stackCount === 0) collapsed = false;
  });

  // While the viewer chooses a target the pile drops to its top card,
  // so the board under it can be reached — unless a stack item is a
  // legal target, when the lower items are what has to be clicked.
  const pileShrunk = $derived.by((): boolean => {
    const t = $targeting;
    if (style !== "pile" || t === null) return false;
    return !model.stackItems.some((it) => isLegalCardTarget(t, it.id));
  });

  // The ADR 0119 amendment §A: the cascade steps toward the board's
  // centre, so a pile dragged onto the right half (ADR 0176) steps left.
  // Read off where the pile is drawn; its width does not depend on the
  // side, so this cannot feed back into itself.
  const pileInward = $derived(
    cascadeInward({ left: spot.left ?? PILE_INSET, width: laneW, boardW }),
  );

  const pileSizing = $derived.by((): StackPileSizing | undefined => {
    if (style !== "pile") return undefined;
    if (boardH <= 0 || boardW <= 0) {
      return { cardWidth: 240, shrunk: pileShrunk, inward: pileInward };
    }
    const { room } = pileBounds({ boardH, stripBottom, fixtureTop });
    const fit = pileFit({
      boardW,
      boardH,
      room,
      lower: Math.max(0, stackCount - 1),
      pendingCount: model.pendingTriggers.length,
    });
    return {
      cardWidth: fit.cardWidth,
      lowerShown: fit.shown,
      inward: pileInward,
      shrunk: pileShrunk,
    };
  });
</script>

{#if model.live}
  <div
    class="lane-host"
    class:measured={laneTop !== null}
    class:placed={spot.placed}
    class:dragging={move.dragging}
    style:top={spot.top !== null ? `${spot.top}px` : null}
    style:left={spot.left !== null ? `${spot.left}px` : null}
    data-stack-style={style}
  >
    {#if style === "pile" && collapsed}
      <section class="stack-lane collapsed" bind:this={laneEl} aria-label={L.stackPile(stackCount)}>
        <!-- #3429: the folded tab is a handle too. A press that moves is a
             drag; one that does not is the click that unfolds it. -->
        <button
          type="button"
          class="stack-tab"
          class:movable={boardEl !== null}
          data-stack-handle
          aria-label="show the stack"
          onpointerdown={move.onPointerDown}
          onpointermove={move.onPointerMove}
          onpointerup={move.onPointerUp}
          onpointercancel={move.onPointerCancel}
          onclick={() => {
            if (!move.consumeDrag()) collapsed = false;
          }}
        >
          Stack · {stackCount}
        </button>
      </section>
    {:else}
      <section class="stack-lane" bind:this={laneEl} aria-label={L.stackPile(stackCount)}>
        <!-- #3429: the header is the drag handle; double-click resets. The
             keyboard route is the reset button, so the pointer handlers
             need no role. -->
        <!-- svelte-ignore a11y_no_static_element_interactions -->
        <header
          class="head"
          class:movable={boardEl !== null}
          data-stack-handle
          title={boardEl ? "drag to move the stack · double-click to reset" : undefined}
          onpointerdown={move.onPointerDown}
          onpointermove={move.onPointerMove}
          onpointerup={move.onPointerUp}
          onpointercancel={move.onPointerCancel}
          ondblclick={boardEl ? move.reset : undefined}
        >
          <span class="label">the stack <b class="count">{stackCount}</b></span>
          {#if model.splitSecond}
            <span class="status split-second" title="no responses allowed (split second is active)">
              <Icon name="bolt" size={11} /> split second — no responses
            </span>
          {:else if waitingFor}
            <!-- #8786: nobody can pass while a prompt holds the table, so
                 who has priority is not the news. -->
            <span class="status" title={tableWaitLine(view)}>{waitingFor}</span>
          {:else if model.priority.viewerHolds}
            <span class="status mine">you hold priority</span>
          {:else if model.priority.holderName}
            <span class="status">
              {#if model.priority.considering}
                {model.priority.holderName} is considering a response…
              {:else}
                {model.priority.holderName} holds priority
              {/if}
            </span>
          {/if}
          <!-- #10138 §1: Resolve all, from 2 items. It passes for the viewer,
               so it is the one pass control on the lane (an owner request
               that amends ADR 0111 §7 for tall stacks, ADR 0143 §4.2). -->
          {#if runControls && (stackCount >= RESOLVE_ALL_MIN || $resolveAllRun)}
            <button
              type="button"
              class="resolve-all"
              class:on={$resolveAllRun !== null}
              aria-pressed={$resolveAllRun !== null}
              title={$resolveAllRun
                ? "Resolving the stack for you. Click to stop."
                : "Pass on everything on the stack, and whatever triggers as it resolves, until it is empty"}
              onpointerdown={(e) => e.stopPropagation()}
              onclick={() => toggleResolveAll(view.stack_items ?? [])}
            >
              {L.resolveAll}
            </button>
          {/if}
          <!-- ADR 0111 §7: no hold or Pass on the lane. Both live in the
             action dock (bottom right), and its `next` is the one pass
             button. -->
          {#if move.placed}
            <button
              type="button"
              class="reset-pos"
              title="Reset position"
              aria-label="Reset stack position"
              onclick={move.reset}
            >
              <Icon name="undo" size={12} />
            </button>
          {/if}
          {#if style === "pile"}
            <button
              type="button"
              class="collapse"
              aria-label="hide the stack"
              title="fold the stack to a tab until it empties"
              onclick={() => (collapsed = true)}
            >
              <Icon name="chevron-up" size={14} />
            </button>
          {/if}
        </header>
        {#if model.summary}
          <!-- #3830: the line keeps the label's short effect; the top
               item's printed text is on its card below, and here on
               hover. -->
          <p
            class="summary"
            class:batches={!model.top && model.waitingLine !== ""}
            title={model.top
              ? model.top.text !== model.top.name
                ? model.top.text
                : undefined
              : model.waitingLine || undefined}
          >
            {model.summary}
          </p>
        {/if}
        <!-- #3817: a batch of the same trigger waiting to go on the stack,
             counted, so a player answering the third of forty target
             prompts can see that there are forty. With nothing on the
             stack it is the summary itself. -->
        {#if model.top && model.waitingLine}
          <p class="waiting" title={model.waitingLine} data-stack-waiting>{model.waitingLine}</p>
        {/if}
        <Body {model} {controls} styleName={style} pile={pileSizing} />
      </section>
    {/if}
  </div>
{/if}
<!-- Outside the {#if}: a live region has to exist before its text
     changes for a screen reader to announce the change, so it stays
     mounted for as long as a floating style is chosen. -->
<p class="sr-only" aria-live="polite" data-stack-lane-announcer>{spoken}</p>

<style>
  /* The host spans the lane's width and nothing else, and takes no
     pointer events itself: only the lane's own content does, so the
     table beside and under it stays clickable. z-index sits above the
     combat / target arrows (35–36) and below the attention strip (40),
     so a prompt is never covered by the stack. */
  .lane-host {
    position: absolute;
    left: 50%;
    top: 40%;
    transform: translate(-50%, -50%);
    width: min(1040px, calc(100% - 32px));
    z-index: 38;
    pointer-events: none;
    display: flex;
    justify-content: center;
  }
  .lane-host.measured {
    transform: translateX(-50%);
  }
  .stack-lane {
    pointer-events: auto;
    width: 100%;
    max-height: min(420px, 48vh);
    display: flex;
    flex-direction: column;
    gap: 8px;
    padding: 10px 14px 12px;
    box-sizing: border-box;
    background: color-mix(in srgb, var(--surface) 94%, transparent);
    backdrop-filter: blur(12px);
    -webkit-backdrop-filter: blur(12px);
    border: 1px solid color-mix(in srgb, var(--accent) 35%, transparent);
    border-radius: var(--radius-xl);
    box-shadow:
      0 0 0 1px color-mix(in srgb, var(--accent) 18%, transparent),
      var(--shadow-lg);
    color: var(--fg);
    font-size: 12px;
  }
  /* ADR 0119 §1: the pile anchors 12px from the board's left edge (the
     attention strip's inset) and is as wide as its card. The host sets
     `top` from lib/stackPile.ts; the CSS fallback is the same 40%. */
  .lane-host[data-stack-style="pile"] {
    left: 12px;
    transform: translateY(-50%);
    width: auto;
    justify-content: flex-start;
  }
  .lane-host[data-stack-style="pile"].measured {
    transform: none;
  }
  .lane-host[data-stack-style="pile"] .stack-lane {
    width: auto;
    max-height: none;
    padding: 8px 10px 10px;
    gap: 6px;
  }
  .lane-host[data-stack-style="pile"] .summary,
  .lane-host[data-stack-style="pile"] .waiting,
  .lane-host[data-stack-style="pile"] .head {
    /* As wide as the card under them, never wider. */
    width: 0;
    min-width: 100%;
  }
  .lane-host[data-stack-style="pile"] .summary {
    font-size: 12.5px;
  }
  /* The waiting line has a clause per batch, so a big board's could be
     taller than the card. The pending rows list every trigger, and the
     title has the whole line. */
  .lane-host[data-stack-style="pile"] .summary.batches,
  .lane-host[data-stack-style="pile"] .waiting {
    display: -webkit-box;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 6;
    line-clamp: 6;
    overflow: hidden;
    flex: 0 0 auto;
  }
  /* #3429: a placed lane leaves its anchor for the saved spot, which the
     script sets as left and top. The centred styles come in to a width
     that leaves room to move; the pile is already as wide as its card. */
  .lane-host[data-stack-style].placed {
    transform: none;
  }
  .lane-host.placed:not([data-stack-style="pile"]) {
    width: min(640px, calc(100% - 32px));
  }
  .lane-host.dragging .stack-lane {
    box-shadow: var(--shadow-lg), var(--ring);
    user-select: none;
  }
  .head.movable,
  .stack-tab.movable {
    cursor: grab;
    touch-action: none;
  }
  .lane-host.dragging .head.movable,
  .lane-host.dragging .stack-tab.movable {
    cursor: grabbing;
  }
  .reset-pos {
    flex: 0 0 auto;
    margin-left: auto;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 24px;
    height: 24px;
    padding: 0;
    border-radius: 6px;
    border: 1px solid var(--border);
    background: var(--surface-raised);
    color: var(--fg-muted);
    cursor: pointer;
  }
  .reset-pos:hover,
  .reset-pos:focus-visible {
    color: var(--fg);
    border-color: var(--border-strong);
  }
  .reset-pos + .collapse {
    margin-left: 0;
  }
  /* #10138: Resolve all leads the header's buttons. */
  .resolve-all {
    flex: 0 0 auto;
    margin-left: auto;
    height: 24px;
    padding: 0 10px;
    font-size: 11.5px;
    font-weight: 600;
    white-space: nowrap;
    border-radius: 6px;
    border: 1px solid var(--accent-line, var(--border));
    background: var(--surface-raised);
    color: var(--fg);
    cursor: pointer;
  }
  .resolve-all:hover,
  .resolve-all:focus-visible {
    border-color: var(--accent);
  }
  .resolve-all.on {
    background: var(--accent-soft);
    border-color: var(--accent);
  }
  .resolve-all + .reset-pos,
  .resolve-all + .collapse {
    margin-left: 0;
  }
  .collapse {
    margin-left: auto;
    flex: 0 0 auto;
    width: 24px;
    height: 24px;
    padding: 0;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    border-radius: 6px;
  }
  .stack-lane.collapsed {
    padding: 0;
    border-radius: var(--radius-lg);
  }
  .stack-tab {
    height: 32px;
    padding: 0 14px;
    border: 0;
    background: transparent;
    font-family: var(--font-mono);
    font-size: 11px;
    font-weight: 700;
    letter-spacing: 0.12em;
    text-transform: uppercase;
    color: var(--accent);
    border-radius: var(--radius-lg);
  }
  .head {
    display: flex;
    align-items: center;
    gap: 10px;
    min-width: 0;
  }
  .label {
    font-family: var(--font-mono);
    font-size: 11px;
    text-transform: uppercase;
    letter-spacing: 0.14em;
    color: var(--accent);
    font-weight: 700;
    flex: 0 0 auto;
    display: inline-flex;
    align-items: center;
    gap: 6px;
  }
  .count {
    color: var(--fg);
    font-variant-numeric: tabular-nums;
  }
  .status {
    font-size: 12px;
    color: var(--fg-muted);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    min-width: 0;
  }
  .status.mine {
    color: var(--fg);
  }
  .status :global(svg) {
    vertical-align: -2px;
    margin-right: 4px;
  }
  .status.split-second {
    color: var(--danger);
    font-family: var(--font-mono);
    font-size: 10px;
    letter-spacing: 0.1em;
    text-transform: uppercase;
    font-weight: 700;
  }
  .summary {
    margin: 0;
    font-size: 13.5px;
    line-height: 1.35;
    color: var(--fg);
  }
  .waiting {
    margin: 0;
    font-size: 12px;
    line-height: 1.35;
    color: var(--accent);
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
