<script lang="ts">
  // Hand renders the bottom-center hand strip for one player.
  //
  //   - Self: cards are face-up, click → cast_spell. Layout is a
  //     centered fan, each card rotated proportional to its offset
  //     from the centre, like the old Pixi version.
  //   - Opponents: cards are face-down. The server's FilterViewFor
  //     zeroes out the contents and the count is the only signal
  //     of how many they hold; we render `count` placeholder
  //     face-down cards in a tighter fan so the player count is
  //     visible at a glance without leaking content.
  //   - #1524: the viewer's own hand shows in THEIR order — dragged
  //     sideways or sorted from the hand menu, saved in this browser
  //     (lib/handOrder.ts). Opponents' hands keep the server's order.

  import type { Action } from "svelte/action";
  import type { CardView, GameView, ZoneView } from "../../protocol";
  import Card from "./Card.svelte";
  import { dealIn, dealOut } from "../../animations";
  import { fanAngle, fanLift, fitFan, handOverlap } from "../../handFan";
  import { play } from "../../sounds";
  import { settings } from "../../settings";
  import { emit as tutorialEmit } from "../../tutorialBus";
  import { openAbilityPopover, popoverSurface } from "../../abilityPopover";
  import {
    canCastFromHand,
    castAnywayBlocked,
    castAnywayOffered,
    type Legality,
  } from "../../timing";
  import { requestCastAnyway } from "../../castAnyway";
  import { grantedLifeOffered, requestPayLife } from "../../payLifeForMana";
  import {
    NO_LEGAL_ACTIONS,
    NO_PIPS,
    handHasAction,
    hasPips,
    idleReadyHint,
    readyPips,
    type LegalActions,
  } from "../../legalActions";
  import type { MenuAction } from "../../contextMenu.logic";
  import { fetchAutoTapPreview, type AutoTapPreview } from "../../api";
  import { cardImageURL } from "../../cardImage";
  import { PLAYS_HELD_REASON, playsHeld } from "../../dock";
  import { L } from "../../labels";
  import { isLegalCardTarget, targeting } from "../../targeting";
  import { slotDips, type HandNotch } from "../../seatNotch";
  import { untrack } from "svelte";
  import { get } from "svelte/store";
  import {
    applyHandOrder,
    handOrderKey,
    handSortRequest,
    idsOf,
    loadHandOrder,
    moveCard,
    saveHandOrder,
    sameOrder,
    sortHand,
  } from "../../handOrder";
  import {
    CAST_ZONE_MARGIN_PX,
    IDLE,
    innerLift,
    SNAP_REASON_MS,
    autoTapHighlight,
    clearAutoTapHighlight,
    dragVerdict,
    previewSourceIDs,
    step as stepDrag,
    wantsPreview,
    type DragInput,
    type DragOutcome,
    type DragState,
  } from "../../dragCast";
  import { createHoverTapController, hoverTapWanted } from "../../hoverTapPreview";
  import { isLand } from "../../cardTypes";

  interface Props {
    hand: ZoneView;
    isSelf: boolean;
    // #9354: a teammate's hand, which the viewer may look at (CR 809.7,
    // 810.5). Only its label differs from an opponent's.
    isTeammate?: boolean;
    // #5922: on an opponent's hand, called only for a card the server
    // marks `castable_here` for this viewer (a rule over that hand).
    onPlayCard?: (card: CardView) => void;
    // #1508: drag a card out of the hand onto the table to cast it.
    // Called once the card is released past the line while castable;
    // the parent runs the same cast chain a click does, with the drag
    // flag (strict + auto-tap). Undefined turns the gesture off, which
    // it is for every hand but the viewer's own.
    onDragCast?: (card: CardView) => void;
    // #660: a card in hand can have activated abilities that function
    // THERE — cycling, typecycling (CR 702.29a/e). They ride
    // `zone_abilities` on the wire and open the same popover a
    // permanent's abilities do. Self hands only: an opponent's hand
    // cards carry no abilities on the wire in the first place.
    onActivateAbility?: (card: CardView, abilityIndex: number) => void;
    // #1228: and the MANA abilities that function from a hand —
    // "Exile this card from your hand: Add {R}" (CR 113.6). They ride
    // `zone_mana_abilities` and open the same popover, but they fire
    // `activate_mana_ability` rather than `activate_ability`, which is
    // why this is a second callback rather than a second index on the
    // first.
    onActivateManaAbility?: (card: CardView, abilityIndex: number) => void;
    // S9-04: a card in your own hand as a TARGET ("Enchant card in your
    // hand", Don't Worry About It). While a targeting prompt whose legal
    // set holds the card is live, a click picks it instead of casting it.
    // Self hands only; the server offers no other seat's hand card.
    onTargetCard?: (card: CardView) => boolean;
    // Why the CR 307.1 sorcery-speed window is shut, or "" when it is
    // open. Passed through to the popover exactly as the battlefield
    // rows pass it; no cycling ability is sorcery-speed today, but a
    // hand ability that is would grey correctly.
    sorcerySpeedBlocked?: string;
    // S13.3 — when present, each hand card is checked for legality
    // and rendered greyed-out with a reason tooltip if illegal.
    // Self hands only; opponent hands always render face-down with
    // no per-card legality (we don't know what they are).
    snap?: GameView | null;
    viewerID?: string | null;
    // ADR 0105 (#1789): the frame's legal-action lookup, already
    // narrowed to "nothing" when highlights are off or smart autopass
    // is about to pass this frame (Game.svelte). Drives the ready ring
    // only: the .timing-disabled gate above never reads it. Also the
    // ability popover's ready accent (sub-PR 3).
    legal?: LegalActions;
    // ADR 0105 sub-PR 3: the frame's full lookup, for the ability
    // popover's gate on a sorcery-speed row. The setting never
    // touches it. Sub-PR 4: also what keeps a card with a special
    // action or a hand ability out of the .timing-disabled dim.
    legalGate?: LegalActions;
    // ADR 0105 sub-PR 4: foretell, suspend and plot (CR 116.2), as rows
    // in the card's ability popover. Self hands only; the server
    // strips `special_actions` from every other seat's hand anyway.
    onSpecialAction?: (action: MenuAction) => void;
    // ADR 0204 §3 (call 4): where the viewer's avatar sits over this fan,
    // in this strip's x (seatNotch.ts). A card under it dips by the
    // notch's depth, so the fan's arc dips at its centre and no card is
    // ever behind the avatar. Null (every other hand) leaves the fan as
    // it was.
    notch?: HandNotch | null;
  }

  const {
    hand,
    isSelf,
    isTeammate = false,
    onPlayCard,
    onDragCast,
    onActivateAbility,
    onActivateManaAbility,
    onTargetCard,
    sorcerySpeedBlocked = "",
    snap = null,
    viewerID = null,
    legal = NO_LEGAL_ACTIONS,
    legalGate = NO_LEGAL_ACTIONS,
    onSpecialAction,
    notch = null,
  }: Props = $props();

  // ADR 0118 §2: with strict payment on, every card in the viewer's own
  // hand with a castable face offers "Cast anyway (pay on paper)" in its
  // popover, payable or not; a card that can only be played as a land
  // does not. The row opens the dock's confirmation (castAnyway.ts).
  function castAnywayHere(c: CardView): boolean {
    return isSelf && $settings.gameplay.strictMana && castAnywayOffered(c, "hand");
  }

  // ---- #1524: the viewer's own order --------------------------------
  //
  // What is saved is read once per (game, viewer); a reorder or a sort
  // made on this page overrides it for the same key. Everything else —
  // the reconcile, the sorts, the storage and its failures — is
  // handOrder.ts.
  const gameID = $derived(snap?.id ?? null);
  // ADR 0199: while the viewer plays with their hand revealed every card
  // is known to every seat, and the seat's HAND OPEN badge says so once;
  // a count on each card would only repeat it.
  const ownHandRevealed = $derived(
    isSelf && (snap?.seats.find((s) => s.id === viewerID)?.hand_revealed?.length ?? 0) > 0,
  );

  // #671: seat IDs on a hand card's known_by_seats, as names.
  function knownByNames(ids: string[]): string {
    return ids.map((id) => snap?.seats.find((s) => s.id === id)?.name ?? "a player").join(", ");
  }
  const orderKey = $derived(gameID && viewerID ? handOrderKey(gameID, viewerID) : "");
  const storedOrder = $derived(isSelf ? loadHandOrder(gameID, viewerID) : null);
  let orderOverride = $state<{ key: string; ids: string[] } | null>(null);
  const savedOrder = $derived(
    orderOverride && orderOverride.key === orderKey ? orderOverride.ids : storedOrder,
  );

  function setOrder(ids: string[]): void {
    orderOverride = { key: orderKey, ids };
    saveHandOrder(gameID, viewerID, ids);
  }

  // Opponent hand composition:
  //   - hand.cards contains any cards the server has revealed to the
  //     viewer (Thoughtseize-style reveals, sticky per S13.5). Those
  //     render face-up.
  //   - The remaining (hand.count - revealed) cards render as face-
  //     down placeholders synthesized here.
  //   - settings.display.showOpponentHandCount collapses the full
  //     fan to a single face-down stand-in when the viewer prefers a
  //     compact opponent hand; revealed cards still render in full
  //     so a Thoughtseize peek isn't obscured by the setting.
  const cards = $derived.by((): CardView[] => {
    if (isSelf) return applyHandOrder(hand.cards, savedOrder);
    const revealed = hand.cards;
    const hidden = Math.max(0, hand.count - revealed.length);
    const showCount = $settings.display.showOpponentHandCount;
    // Cap the back-count when compact-opponent-hand mode is on, but
    // only if we also have no revealed cards; mixing a revealed card
    // with a single back stand-in reads cleaner than hiding the
    // revealed card entirely.
    const hiddenToShow = showCount ? hidden : Math.min(hidden, revealed.length > 0 ? hidden : 1);
    const out: CardView[] = [...revealed];
    for (let i = 0; i < hiddenToShow; i++) {
      out.push({
        instance_id: `opp-hand-${i}`,
        name: "",
        owner: "",
        controller: "",
      });
    }
    return out;
  });
  const layout = $derived($settings.display.handLayout);

  // #956 — the resting overlap for this layout, tightened for large
  // hands so the fan cannot outgrow its panel and get clipped. The
  // three resting values are the ones the CSS used to hard-code per
  // layout; handOverlap only ever tightens them.
  const overlapBase = $derived(layout === "stacked" ? 0.85 : isSelf ? 0.5 : 0.62);

  // #2395 — and fitted to the row the viewer's own hand sits in. The
  // row is narrower than the resting fan wherever something shares it
  // (the tutorial's coach card at its left, the commander strip at its
  // right), and the fan's end cards ran out of it, under those, where
  // the pointer could not reach them. fitFan tightens and flattens the
  // fan until it fits, or asks for a scroll (handFan.ts). Measured from
  // the strip and one card; until then, and for opponents' face-down
  // fans, the resting overlap stands. #9962: a Two-Headed Giant
  // teammate's face-up hand is fitted too. Since #9950 seats the
  // teammate beside you, its expanded board is narrower, and at 820px
  // the resting fan ran five of seven cards out of the strip.
  const fitsRow = $derived(isSelf || isTeammate);
  let handEl = $state<HTMLElement | null>(null);
  let room = $state({ w: 0, cardW: 0, cardH: 0 });
  function measureRoom(): void {
    const el = handEl;
    if (!el) return;
    const cs = getComputedStyle(el);
    const w =
      el.clientWidth - (parseFloat(cs.paddingLeft) || 0) - (parseFloat(cs.paddingRight) || 0);
    const slot = el.querySelector<HTMLElement>(".hand-slot");
    const cardW = slot?.offsetWidth ?? 0;
    const cardH = slot?.offsetHeight ?? 0;
    if (w !== room.w || cardW !== room.cardW || cardH !== room.cardH) room = { w, cardW, cardH };
  }
  $effect(() => {
    const el = handEl;
    if (!el || !fitsRow || typeof ResizeObserver === "undefined") return;
    // The strip's own box changes with the row's width and, through its
    // peek height, with the card size; a card coming or going does not
    // resize it, so the count is read below as well.
    const ro = new ResizeObserver(() => measureRoom());
    ro.observe(el);
    return () => ro.disconnect();
  });
  $effect(() => {
    void cards.length;
    void layout;
    if (fitsRow) measureRoom();
  });
  const fit = $derived(
    fitsRow
      ? fitFan(cards.length, overlapBase, room.w, room.cardW, room.cardH, layout !== "stacked")
      : { overlap: handOverlap(cards.length, overlapBase), tilt: 1, scroll: false },
  );
  const overlap = $derived(fit.overlap);

  // ADR 0204 §3: each card's dip under the viewer's avatar, from where
  // its slot is laid out (offsetLeft is before the fan's tilt and the
  // lift), re-read when the notch, the cards or the strip change.
  let dips = $state<number[]>([]);
  function measureDips(): void {
    const el = handEl;
    if (!el || !notch) {
      if (dips.length) dips = [];
      return;
    }
    const spans = [...el.querySelectorAll<HTMLElement>(":scope > .hand-slot")].map((s) => ({
      left: s.offsetLeft - el.scrollLeft,
      right: s.offsetLeft - el.scrollLeft + s.offsetWidth,
    }));
    const next = slotDips(spans, notch);
    if (next.length !== dips.length || next.some((d, i) => d !== dips[i])) dips = next;
  }
  $effect(() => {
    void notch;
    void cards.length;
    void overlap;
    void room;
    void layout;
    untrack(measureDips);
  });

  // Once an order is saved, keep it in step with the hand: a card that
  // left drops out and a new one is recorded at the right end, so a
  // card that comes BACK later (a bounce, an undo) is appended like any
  // other new card rather than returning to a stale slot. Quiet: no
  // write at all while the two already agree, and nothing is saved for
  // a hand that was never rearranged.
  $effect(() => {
    if (!isSelf || !savedOrder) return;
    const ids = idsOf(cards);
    if (!sameOrder(ids, savedOrder)) setOrder(ids);
  });

  // The one-time sorts (owner decision 3). #3028: they are asked for
  // from the ⋯ menu and the sortHand shortcut (handOrder.ts
  // handSortRequest), not from a button on the hand. A request made
  // before this hand was drawn is not replayed.
  let sortSeqSeen = get(handSortRequest)?.seq ?? 0;
  $effect(() => {
    const req = $handSortRequest;
    if (!req || req.seq <= sortSeqSeen) return;
    sortSeqSeen = req.seq;
    untrack(() => {
      if (isSelf && hand.cards.length > 1) setOrder(sortHand(cards, req.key));
    });
  });

  // S9-04: whether a live targeting prompt may pick this hand card.
  function handTargetable(card: CardView): boolean {
    const t = $targeting;
    return isSelf && !!onTargetCard && t !== null && isLegalCardTarget(t, card.instance_id);
  }

  function handleCardClick(card: CardView): void {
    if (!isSelf) return;
    onPlayCard?.(card);
  }

  // #5922: a card in ANOTHER seat's hand that this viewer may play or
  // cast from there (Sen Triplets: "you may play lands and cast spells
  // from that player's hand this turn"). The server stamps
  // `castable_here` on the holder's copy alone, already judged for
  // timing, the land drop and the cost; the click runs the same cast
  // chain a card in the viewer's own hand does, and the server finds
  // the card in the hand it is in.
  function foreignCastable(card: CardView): boolean {
    return (
      !isSelf &&
      !$playsHeld &&
      card.known_by_you === true &&
      card.castable_here === true &&
      !!onPlayCard
    );
  }

  // #3280: a card that cannot be played or cast right now but has
  // something else to do from the hand (cycling on a land once the land
  // drop is spent, a foretell, a Spirit Guide's mana) opens its ability
  // popover on a left-click, the one route into those rows a plain click
  // can reach. Before this, such a card was lit (its pip, its ring) and
  // not dimmed, yet a click did nothing and the only words anywhere were
  // the tooltip's "No land plays left this turn". A card that CAN be
  // played keeps its click as the play: the popover is the right-click and
  // the pip, as it is for a creature with cycling.
  const surface = popoverSurface();
  function handCanOpenMenu(card: CardView): boolean {
    return (
      isSelf &&
      !$playsHeld &&
      ((card.zone_abilities?.length ?? 0) > 0 ||
        (card.zone_mana_abilities?.length ?? 0) > 0 ||
        (card.special_actions?.length ?? 0) > 0) &&
      handHasAction(legalGate, card.instance_id)
    );
  }
  function openHandMenu(card: CardView): void {
    openAbilityPopover(card.instance_id, surface);
  }
  // The tooltip on a card that is not playable: the reason, and the
  // pointer to what it can do instead.
  function slotTitle(card: CardView, reason: string): string {
    if (!handCanOpenMenu(card)) return reason;
    return reason ? `${reason}. Click for its other abilities.` : "Click for its other abilities.";
  }

  // legalityFor computes the cast-from-hand legality for a single
  // card. Cheap enough to call on every render: since S31 the
  // verdict is a scan of the server's own `legal_moves` list rather
  // than a derivation. Returns a "spectator" Legality for opponent
  // hands so the .timing-disabled class stays off (we never grey
  // opponent hands — face-down already says "not yours", and the
  // wire ships no move list for anyone but the viewer anyway).
  function legalityFor(c: CardView): Legality {
    if (!isSelf) return { legal: true };
    // #8886: not while a cost sheet is open. The click, Enter, the drag and
    // the ring all follow from this.
    if ($playsHeld) return { legal: false, reason: PLAYS_HELD_REASON };
    return canCastFromHand(c, snap, viewerID);
  }

  // dealIn / dealOut are Svelte transitions (no mount/destroy callback
  // surface), so this action piggy-backs on the same element's
  // lifecycle: mount = "card entered hand" (draw), destroy = "card
  // left hand" (play). Mass events (opening-hand 7-card deal,
  // mulligan 7-card replacement) collapse to a single sound via the
  // 40ms same-name rate limit in sounds.ts — exactly what we want.
  const handLifecycle: Action<HTMLElement> = () => {
    play("draw");
    return {
      destroy() {
        play("play");
      },
    };
  };

  // ---- #1508: drag to cast, #1524: drag to reorder ---------------
  //
  // dragCast.ts owns every decision (the activation distance, the
  // line, the reorder band and its insertion index, the gold / red
  // verdict, reorder vs cast vs snap back); this block owns the DOM:
  // pointer listeners, the ghost that follows the pointer, the gap in
  // the fan, the drop zone over the table, the auto-tap preview fetch
  // and the board highlight it drives.
  //
  // Clicking and the keyboard are untouched. A press that never
  // travels DRAG_ACTIVATION_PX is a click and the Card's own handler
  // casts it; only a real drag swallows the click that follows it.

  let drag = $state<DragState>(IDLE);
  // The card being dragged. The verdict re-reads the LIVE card from
  // the hand, so a snapshot that lands mid-drag (priority moving on, a
  // spell resolving) re-colours the ghost.
  let dragCardID = $state<string | null>(null);
  let preview = $state<AutoTapPreview | null>(null);
  let previewToken = 0;
  // The ghost: the card, where it is, its size, and the hand slot it
  // snaps back to.
  let ghost = $state<{
    card: CardView;
    x: number;
    y: number;
    w: number;
    h: number;
    originX: number;
    originY: number;
    snapping: boolean;
  } | null>(null);
  // Where inside the card the pointer grabbed it.
  let grabX = 0;
  let grabY = 0;
  let snapReason = $state<{ text: string; x: number; y: number } | null>(null);
  let snapReasonTimer: ReturnType<typeof setTimeout> | null = null;
  let snapTimer: ReturnType<typeof setTimeout> | null = null;
  let dragSlot: HTMLElement | null = null;
  let dragPointerID: number | null = null;
  // The auto-tap preview is asked for once per drag, and only once the
  // card leaves the hand's band: a sideways reorder never fetches one.
  let previewRequested = false;
  // A drag that ended (cast, snapped back or cancelled) swallows the
  // one click the browser may still deliver for the same press.
  let swallowClick = false;

  const dragEnabled = $derived(isSelf && !!onDragCast);
  const dragging = $derived(drag.phase === "dragging");
  const reordering = $derived(dragging && drag.mode === "reorder");
  // gapShift: in reorder mode, the other cards slide apart around the
  // insertion point — those left of it one way, the rest the other.
  // The dragged card keeps its (dimmed) slot. 0 when not reordering.
  function gapShift(i: number, c: CardView): number {
    if (!reordering || c.instance_id === dragCardID) return 0;
    const from = cards.findIndex((x) => x.instance_id === dragCardID);
    const j = from >= 0 && i > from ? i - 1 : i;
    return j < drag.insertAt ? -1 : 1;
  }
  const liveDragCard = $derived(
    dragCardID ? (cards.find((c) => c.instance_id === dragCardID) ?? null) : null,
  );
  const verdict = $derived(
    liveDragCard
      ? dragVerdict(liveDragCard, legalityFor(liveDragCard), preview)
      : { castable: false, reason: "That card left your hand" },
  );

  // The ghost, the drop zone and the reason are position: fixed, and a
  // transformed ancestor (the fan's rotated slot, the hand's hover
  // lift) would make "fixed" mean "fixed to that ancestor". So they
  // are moved to <body>.
  function portal(node: HTMLElement): { destroy(): void } {
    document.body.appendChild(node);
    return {
      destroy() {
        node.remove();
      },
    };
  }

  function listen(): void {
    window.addEventListener("pointermove", onWindowMove);
    window.addEventListener("pointerup", onWindowUp);
    window.addEventListener("pointercancel", onWindowCancel);
    window.addEventListener("keydown", onWindowKey, true);
  }

  function unlisten(): void {
    window.removeEventListener("pointermove", onWindowMove);
    window.removeEventListener("pointerup", onWindowUp);
    window.removeEventListener("pointercancel", onWindowCancel);
    window.removeEventListener("keydown", onWindowKey, true);
  }

  function samePointer(ev: PointerEvent): boolean {
    return dragPointerID === null || ev.pointerId === undefined || ev.pointerId === dragPointerID;
  }

  function onSlotPointerDown(ev: PointerEvent, c: CardView, index: number): void {
    swallowClick = false;
    if (!dragEnabled || drag.phase !== "idle") return;
    if (ev.button !== 0 || ev.isPrimary === false) return;
    // A press inside the card's ability popover belongs to the popover,
    // and a press on a ready pip opens it (ADR 0105 §7): neither is a drag.
    if ((ev.target as Element | null)?.closest?.('[role="menu"], [data-pip]')) return;
    const slot = ev.currentTarget as HTMLElement;
    const handEl = slot.closest(".hand") as HTMLElement | null;
    const handRect = (handEl ?? slot).getBoundingClientRect();
    // #2396: the strip stays put and its cards rise inside their slots,
    // so the band is the strip's box raised to where the cards are.
    const lift = innerLift(slot);
    const handTop = handRect.top - lift;
    // #1524: the reorder band is the hand itself, and the insertion
    // points are the other cards' centres, both as they are now — the
    // gap that opens later must not move the targets under the pointer.
    const slotCenters: number[] = [];
    for (const el of handEl?.querySelectorAll<HTMLElement>(".hand-slot") ?? []) {
      if (el === slot) continue;
      const sr = el.getBoundingClientRect();
      slotCenters.push(sr.left + sr.width / 2);
    }
    const cardEl = (slot.querySelector(".card") as HTMLElement | null) ?? slot;
    const r = cardEl.getBoundingClientRect();
    grabX = ev.clientX - r.left;
    grabY = ev.clientY - r.top;
    dragSlot = slot;
    dragPointerID = ev.pointerId ?? null;
    dragCardID = c.instance_id;
    ghost = {
      card: c,
      x: r.left,
      y: r.top,
      w: cardEl.offsetWidth || r.width,
      h: cardEl.offsetHeight || r.height,
      originX: r.left,
      originY: r.top,
      snapping: false,
    };
    apply({
      type: "down",
      cardID: c.instance_id,
      x: ev.clientX,
      y: ev.clientY,
      handTop,
      handBottom: handEl ? handRect.bottom - lift : undefined,
      slotCenters,
      fromIndex: index,
    });
    listen();
  }

  function onWindowMove(ev: PointerEvent): void {
    if (!samePointer(ev)) return;
    const was = drag.phase;
    const wasMode = drag.mode;
    apply({ type: "move", x: ev.clientX, y: ev.clientY });
    if (drag.phase !== "dragging") return;
    ev.preventDefault();
    if (was === "pressed") startDrag();
    if (was === "pressed" || wasMode !== drag.mode) syncCastFeedback();
    if (ghost) ghost = { ...ghost, x: ev.clientX - grabX, y: ev.clientY - grabY };
  }

  function onWindowUp(ev: PointerEvent): void {
    if (!samePointer(ev)) return;
    const card = liveDragCard;
    const out = apply({ type: "up", x: ev.clientX, y: ev.clientY, verdict });
    finish(out, card, ev.clientX, ev.clientY);
  }

  function onWindowCancel(): void {
    finish(apply({ type: "cancel" }), null, 0, 0);
  }

  function onWindowKey(ev: KeyboardEvent): void {
    if (ev.key !== "Escape") return;
    if (drag.phase === "dragging") {
      // The Escape belongs to the drag, not to whatever else on the
      // page listens for it (a modal, the targeting banner).
      ev.preventDefault();
      ev.stopPropagation();
    }
    onWindowCancel();
  }

  function apply(input: DragInput): DragOutcome {
    const res = stepDrag(drag, input);
    drag = res.state;
    return res.outcome;
  }

  // #9765: hovering or focusing a castable card rings the sources a
  // click would auto-tap, as a drag does. hoverTapPreview.ts owns the
  // debounce, the stale answers and whose ring is on the board; this
  // block only reports the pointer and the focus.
  const hoverTap = createHoverTapController({
    fetchPreview: (cardID) => fetchAutoTapPreview(snap?.id ?? "", cardID),
    setHighlight: (ids) => autoTapHighlight.set(ids),
    clearHighlight: clearAutoTapHighlight,
  });

  function hoverTapOn(c: CardView): void {
    if (!snap?.id) return;
    const wanted = hoverTapWanted({
      isSelf,
      strictMana: $settings.gameplay.strictMana,
      playsHeld: $playsHeld,
      legal: legalityFor(c).legal,
      isLand: isLand(c),
      dragging: drag.phase !== "idle",
    });
    if (!wanted) {
      hoverTap.cancel();
      return;
    }
    hoverTap.enter(c.instance_id, snap);
  }

  // A new board: a ring drawn for the old one may be wrong now.
  // Still under the pointer and still in the hand: ask again about the
  // new board. A card the click just cast has left the hand.
  $effect(() => {
    const s = snap;
    untrack(() => {
      const was = hoverTap.snapshot(s);
      if (was === null) return;
      const c = cards.find((x) => x.instance_id === was);
      if (c) hoverTapOn(c);
    });
  });

  // startDrag runs once, as a press becomes a drag: capture the pointer
  // so the gesture keeps its events wherever it goes.
  function startDrag(): void {
    hoverTap.cancel();
    if (dragSlot && dragPointerID !== null) {
      try {
        dragSlot.setPointerCapture?.(dragPointerID);
      } catch {
        // A pointer that is already gone cannot be captured; the
        // window listeners still see its events.
      }
    }
  }

  // syncCastFeedback runs when the drag starts and whenever it changes
  // band. Inside the hand's band it is a reorder, and the board shows
  // no auto-tap highlight; out of it, the auto-tapper is asked which
  // sources it would spend — once per drag, never per move — and its
  // answer drives the highlight.
  function syncCastFeedback(): void {
    if (drag.mode === "reorder") {
      clearAutoTapHighlight();
      return;
    }
    if (preview) {
      autoTapHighlight.set(new Set(previewSourceIDs(preview)));
      return;
    }
    if (previewRequested) return;
    previewRequested = true;
    const card = liveDragCard;
    if (!card || !snap?.id || !wantsPreview(card, legalityFor(card))) return;
    const token = ++previewToken;
    fetchAutoTapPreview(snap.id, card.instance_id)
      .then((p) => {
        if (token !== previewToken || drag.phase !== "dragging") return;
        preview = p;
        if (drag.mode !== "reorder") autoTapHighlight.set(new Set(previewSourceIDs(p)));
      })
      .catch(() => {
        // No preview, no highlight: the drag works without one, and the
        // server is the real answer on release.
      });
  }

  function finish(out: DragOutcome, card: CardView | null, x: number, y: number): void {
    unlisten();
    if (dragSlot && dragPointerID !== null) {
      try {
        dragSlot.releasePointerCapture?.(dragPointerID);
      } catch {
        // Already released.
      }
    }
    dragSlot = null;
    dragPointerID = null;
    dragCardID = null;
    previewToken++;
    previewRequested = false;
    preview = null;
    clearAutoTapHighlight();

    if (out.kind === "click" || out.kind === "none") {
      ghost = null;
      return;
    }
    swallowClick = true;
    if (out.kind === "cast") {
      ghost = null;
      if (card) onDragCast?.(card);
      return;
    }
    if (out.kind === "reorder") {
      ghost = null;
      // Re-find the card in the live hand: a snapshot may have landed
      // mid-drag. A card that left the hand has nothing to move.
      const ids = idsOf(cards);
      const from = ids.indexOf(out.cardID);
      if (from >= 0) setOrder(moveCard(ids, from, out.to));
      return;
    }
    if (out.reason) showSnapReason(out.reason, x, y);
    snapBack();
  }

  // snapBack returns the ghost to the card's place in the hand, or just
  // removes it under reduced motion.
  function snapBack(): void {
    const g = ghost;
    if (!g || $settings.accessibility.reduceMotion) {
      ghost = null;
      return;
    }
    ghost = { ...g, snapping: true, x: g.originX, y: g.originY };
    if (snapTimer !== null) clearTimeout(snapTimer);
    snapTimer = setTimeout(() => {
      snapTimer = null;
      ghost = null;
    }, 180);
  }

  function showSnapReason(text: string, x: number, y: number): void {
    snapReason = { text, x, y };
    if (snapReasonTimer !== null) clearTimeout(snapReasonTimer);
    snapReasonTimer = setTimeout(() => {
      snapReasonTimer = null;
      snapReason = null;
    }, SNAP_REASON_MS);
  }

  function onSlotClickCapture(ev: MouseEvent): void {
    if (!swallowClick) return;
    swallowClick = false;
    ev.preventDefault();
    ev.stopPropagation();
  }

  // Unmounted mid-drag (leaving the table): drop the listeners and the
  // board highlight so neither outlives the hand.
  $effect(() => {
    return () => {
      unlisten();
      hoverTap.cancel();
      clearAutoTapHighlight();
      if (snapTimer !== null) clearTimeout(snapTimer);
      if (snapReasonTimer !== null) clearTimeout(snapReasonTimer);
    };
  });
</script>

<!-- ADR 0076 §2.5: a pointer-only hover signal for the tutorial; not a control. -->
<div
  bind:this={handEl}
  class="hand"
  class:opponent={!isSelf}
  class:stacked={layout === "stacked"}
  class:reordering
  class:scroll={fit.scroll}
  style:--hand-overlap={overlap}
  role={isSelf ? "region" : undefined}
  aria-label={isSelf ? L.yourHand : isTeammate ? L.teammateHand : "opponent hand"}
  data-area={isSelf ? "" : undefined}
  onpointerenter={isSelf ? () => tutorialEmit("hand-hovered") : undefined}
>
  <!-- ADR 0105 §2 (sub-PR 4): a hand card's pips (a star for
       foretell / plot / suspend, a bolt for cycling, a drop for a
       Spirit Guide's mana) and its ring are read off the highlight
       lookup. The dim reads the FULL lookup instead: a card with
       something to do is not dead, whatever the highlight setting. -->
  {#each cards as c, i (c.instance_id)}
    {@const leg = legalityFor(c)}
    {@const cPips = isSelf && !$playsHeld ? readyPips(legal, c, "hand") : NO_PIPS}
    {@const dim = isSelf && !leg.legal && ($playsHeld || !handHasAction(legalGate, c.instance_id))}
    {@const shift = gapShift(i, c)}
    {@const gapX = shift === 0 ? "" : `translateX(calc(var(--card-w, 80px) * ${shift * 0.3})) `}
    <!-- #9271: seven cards that say only "face-down card" are the hand
         count over again, so with the count shown they are for the eye. -->
    <!-- #1508: the pointer handler is the drag-to-cast gesture, a
         pointer-only enhancement. The Card inside is the button, and
         clicking or pressing Enter on it casts exactly as before. -->
    <div
      class="hand-slot"
      aria-hidden={!isSelf && c.known_by_you !== true && $settings.display.showOpponentHandCount
        ? "true"
        : undefined}
      class:timing-disabled={dim}
      class:draggable={dragEnabled}
      class:drag-source={dragging && dragCardID === c.instance_id}
      class:gap-left={shift < 0}
      class:gap-right={shift > 0}
      title={isSelf && !leg.legal ? slotTitle(c, leg.reason ?? "") : undefined}
      onpointerdown={dragEnabled ? (ev) => onSlotPointerDown(ev, c, i) : undefined}
      onclickcapture={dragEnabled ? onSlotClickCapture : undefined}
      onpointerenter={isSelf ? () => hoverTapOn(c) : undefined}
      onpointerleave={isSelf ? () => hoverTap.leave(c.instance_id) : undefined}
      onfocusin={isSelf ? () => hoverTapOn(c) : undefined}
      onfocusout={isSelf ? () => hoverTap.leave(c.instance_id) : undefined}
      style:--dip={dips[i] ? `${dips[i]}px` : undefined}
      style:transform={layout === "stacked"
        ? dips[i] || gapX
          ? `${gapX}translateY(var(--dip-now, 0px))`
          : "none"
        : `${gapX}rotate(${fanAngle(i, cards.length) * fit.tilt}deg) translateY(calc(${fanLift(i, cards.length) * fit.tilt}px + var(--dip-now, 0px)))`}
      style:--slot-rot="{layout === 'stacked' ? 0 : fanAngle(i, cards.length) * fit.tilt}deg"
    >
      <!-- #2396: .rise lifts the card on hover while the slot stays put
           and keeps the pointer. Inner wrapper (.deal-wrap) carries the
           deal-in / deal-out transforms (inline) so they
           don't fight the .hand-slot's fan-layout transform or the
           lift. -->
      <div class="rise">
        <div class="deal-wrap" in:dealIn out:dealOut use:handLifecycle>
          <Card
            card={c}
            faceDown={!isSelf && c.known_by_you !== true}
            showManaCost={isSelf || foreignCastable(c)}
            artOnly={isSelf && $settings.display.handArt}
            priority={isSelf}
            onActivateAbility={isSelf && !$playsHeld && (c.zone_abilities?.length ?? 0) > 0
              ? (idx) => onActivateAbility?.(c, idx)
              : undefined}
            onActivateManaAbility={isSelf && (c.zone_mana_abilities?.length ?? 0) > 0
              ? (idx) => onActivateManaAbility?.(c, idx)
              : undefined}
            {sorcerySpeedBlocked}
            onSpecialAction={isSelf && !$playsHeld && (c.special_actions?.length ?? 0) > 0
              ? onSpecialAction
              : undefined}
            onCastAnyway={castAnywayHere(c) ? () => requestCastAnyway(c, "hand") : undefined}
            onPayLife={isSelf && !$playsHeld && grantedLifeOffered(c)
              ? () => requestPayLife(c)
              : undefined}
            castAnywayBlocked={castAnywayHere(c)
              ? $playsHeld
                ? PLAYS_HELD_REASON
                : castAnywayBlocked(c, snap, viewerID, "hand")
              : ""}
            legal={isSelf ? legal : undefined}
            legalGate={isSelf ? legalGate : undefined}
            pips={cPips}
            readyZone="hand"
            ready={isSelf
              ? !$playsHeld && (legal.castableFrom(c.instance_id, "hand") || hasPips(cPips))
              : foreignCastable(c)}
            idleHint={isSelf ? idleReadyHint(legal, c.instance_id, "hand") : undefined}
            onClick={handTargetable(c)
              ? () => void onTargetCard?.(c)
              : isSelf && leg.legal
                ? () => handleCardClick(c)
                : foreignCastable(c)
                  ? () => onPlayCard?.(c)
                  : handCanOpenMenu(c)
                    ? () => openHandMenu(c)
                    : undefined}
          />
        </div>
        {#if isSelf && !ownHandRevealed && (c.known_by_seats?.length ?? 0) > 0}
          <!-- #671: which other seats currently know this card. -->
          <span class="known-by" title="Known by {knownByNames(c.known_by_seats ?? [])}">
            {c.known_by_seats?.length}
          </span>
        {/if}
      </div>
    </div>
  {/each}
  {#if !isSelf && hand.count === 0}
    <span class="empty">empty</span>
  {/if}
</div>

{#if dragging && drag.mode === "cast"}
  <!-- #1508: the faint "release to cast" zone over the table, shown
       once the dragged card has crossed the line. -->
  <div
    class="drag-cast-zone"
    class:castable={verdict.castable}
    class:blocked={!verdict.castable}
    style:height="{Math.max(0, drag.handTop - CAST_ZONE_MARGIN_PX - 12)}px"
    use:portal
    aria-hidden="true"
  >
    <span class="drag-cast-label">
      {verdict.castable ? "Release to cast" : verdict.reason}
    </span>
  </div>
{/if}
{#if ghost && (dragging || ghost.snapping)}
  {@const art = cardImageURL(ghost.card, "small")}
  <div
    class="drag-ghost"
    class:castable={dragging && !reordering && verdict.castable}
    class:blocked={dragging && !reordering && !verdict.castable}
    class:reordering
    class:snapping={ghost.snapping}
    style:left="{ghost.x}px"
    style:top="{ghost.y}px"
    style:width="{ghost.w}px"
    style:height="{ghost.h}px"
    use:portal
    aria-hidden="true"
  >
    {#if art}
      <img src={art} alt="" draggable="false" />
    {:else}
      <span class="drag-ghost-name">{ghost.card.name}</span>
    {/if}
    {#if dragging && !reordering && !verdict.castable && verdict.reason}
      <span class="drag-ghost-reason">{verdict.reason}</span>
    {/if}
  </div>
{/if}
{#if snapReason}
  <div
    class="drag-snap-reason"
    role="status"
    style:left="{snapReason.x}px"
    style:top="{snapReason.y}px"
    use:portal
  >
    {snapReason.text}
  </div>
{/if}

<style>
  .hand {
    display: flex;
    flex-direction: row;
    align-items: flex-start;
    justify-content: center;
    min-height: 0;
    padding: 4px;
    /* Default "peek" state: clip to the top 62% of a card so the hand
       takes up well under its full vertical footprint while exposing
       the name, mana cost, art, and type line and hiding P/T +
       flavour / rules text. Hover lifts the whole fan up and over the
       board (see .hand:hover) to reveal full cards without pushing
       layout. PlayerPanel's .hand-zone reserves the same share, and
       sets --hand-peek lower in the focus layout (#2336), where the
       hand sits further below the edge as in Arena. */
    max-height: calc(var(--card-h, 168px) * var(--hand-peek, 0.62));
    /* #956 — never wider than the zone that holds it. The fan's own
       width is bounded by --hand-overlap below; this is the backstop
       for the case where it is not. */
    max-width: 100%;
    /* #3241: clip, not hidden. A hidden box is still a scroll container,
       so anything that scrolls a card into view (keyboard focus on a
       card, a test driver's scroll-into-view) scrolled the strip and
       left it scrolled: the resting cards sat up to the hidden share
       higher than they should, and dropped by that much the moment a
       hover set overflow: visible, out from under the pointer that
       hovered them. A clipped box cannot be scrolled at all. */
    overflow: clip;
    position: relative;
    z-index: 1;
    transition:
      max-height 220ms var(--ease),
      transform 220ms var(--ease);
  }
  /* Self hand expands on hover: overflow goes visible, every card rises
     by the hidden share so full cards poke over the battlefield, and
     z-index jumps so nothing on the board occludes the revealed cards.

     #2396: the cards rise, not the strip or their slots. Each slot
     stays where it rests and keeps the pointer (a pointer on the slot
     is on the hand), and the card inside it, its .rise, rises
     straight up: the rotate pair turns the rise out of the slot's
     tilt, so it is screen-vertical as the strip's was. Lifting the
     whole strip moved the cards out from under a resting pointer: the
     bottom 4px of each card (the strip's padding), and on a tilted end
     card a band along its outer edge as wide as the rise times the
     tilt's tangent (57px at 1920×1080). The hand dropped, came back
     under the pointer and lifted again. The rise is 6px short of the
     hidden share, so a lifted card still covers every point of it that
     showed at rest; the 6px it keeps below is under the panel's edge.
     A scrolling hand (fitFan's last resort) still lifts as a strip:
     its overflow-y would clip a card rising out of it, and it is flat,
     so there is no tilt to undo. */
  .hand {
    --hand-rise: calc(var(--card-h, 168px) * (var(--hand-peek, 0.62) - 1) + 6px);
  }
  /* #3028: the peek is a cut along the bottom only. The fan arcs and its
     cards tilt, so their tops reach above the strip, and the strip's
     overflow: hidden sliced them off flat along the back row's foot.
     The strip reaches up by --hand-headroom (padding, taken back by a
     negative margin), so the cards stay where they were and their tops
     show whole, held over the table (z-index 1). Only the slots take
     the pointer, so the headroom never covers the back row's clicks. */
  .hand:not(.opponent):not(.scroll) {
    --hand-headroom: calc(var(--card-h, 168px) * 0.3);
    padding-top: calc(4px + var(--hand-headroom));
    margin-top: calc(-1 * var(--hand-headroom));
  }
  .hand:not(.opponent):hover {
    max-height: none;
    overflow: visible;
    z-index: 20;
  }
  .rise {
    position: relative;
    transition: transform 220ms var(--ease);
  }
  /* #671: the count of other seats that know this hand card; the
     tooltip names them. Purely informational, so it takes no clicks. */
  .known-by {
    position: absolute;
    top: 2px;
    right: 2px;
    min-width: 1.2em;
    padding: 0 0.35em;
    border-radius: 999px;
    background: rgba(0, 0, 0, 0.7);
    color: #fff;
    font-size: 0.7rem;
    line-height: 1.4;
    text-align: center;
    pointer-events: none;
  }
  .hand:not(.opponent):not(.scroll):hover > .hand-slot > .rise {
    transform: rotate(calc(-1 * var(--slot-rot, 0deg))) translateY(var(--hand-rise))
      rotate(var(--slot-rot, 0deg));
  }
  .hand.scroll:hover {
    transform: translateY(var(--hand-rise));
  }
  /* #2374: only the cards take the pointer, not the strip. The strip
     is as wide as the whole bottom row, and lifted it is a card tall,
     so its empty ends covered whatever sits beside the fan: since
     #2336 the library, graveyard and exile in the corner above the
     hand's left end. A pointer left over the fan (Keep hand, centred
     under the opening-hand stage, is right above it) kept the strip
     lifted, and a click on the library landed on the strip. Now the
     hand lifts only while a card is under the pointer (:hover still
     applies to the strip through its slot), and its empty ends never
     take a click. */
  .hand:not(.opponent) {
    pointer-events: none;
  }
  .hand:not(.opponent) > .hand-slot {
    pointer-events: auto;
  }
  /* #2395: a hand too long for its row even flat, at fitFan's thinnest
     sliver, scrolls sideways rather than run under what is beside it.
     It scrolls lifted too: the lift's max-height: none still shows the
     whole card, since a flat fan has no corner reaching past it. The
     fan fills the row, so the strip has no empty ends to keep clear,
     and it takes the pointer for its scrollbar. */
  .hand.scroll,
  .hand.scroll:hover {
    justify-content: flex-start;
    overflow-x: auto;
    overflow-y: hidden;
    scrollbar-width: thin;
    pointer-events: auto;
  }
  /* Opponent hands stay compact — they're face-down anyway and the
     peek/reveal interaction would feel wrong on someone else's hand. */
  .hand.opponent {
    max-height: calc(var(--card-h, 168px) * var(--hand-peek, 0.55));
    overflow: clip;
  }
  /* #9962: a teammate's hand is fitted as yours is, and one too long
     for its row even flat scrolls sideways rather than clip its end. */
  .hand.opponent.scroll {
    overflow-x: auto;
    overflow-y: hidden;
  }
  /* #956 — the overlap is handOverlap()'s answer, published by the
     markup as --hand-overlap, rather than three hard-coded per-layout
     values. A constant let the fan's width grow linearly with the
     card count (1 + (n-1)/2 card-widths for the self hand: 4 wide at
     seven cards, 7.5 at fourteen) until .panel's overflow: hidden cut
     it off — and --card-h's 168px floor means the cards do not shrink
     to fit. The resting values are unchanged: 0.5 self, 0.62 for an
     opponent's face-down fan, 0.85 stacked; only large hands tighten.
     The fallback matches the self hand's resting value.

     The overlap is sized relative to the card width (--card-w, which
     cascades from the card-size setting) rather than the container,
     because a % margin-left in flexbox resolves against the flex
     container, pushing cards off-screen. */
  /* ADR 0204 §3: a card under the viewer's avatar rests lower by its
     --dip; while the hand is lifted every card rises whole, so the dip
     goes and the lifted card shows over the avatar (the hand is z 20). */
  .hand-slot {
    --dip-now: var(--dip, 0px);
  }
  .hand:not(.opponent):hover > .hand-slot {
    --dip-now: 0px;
  }
  .hand-slot {
    margin-left: calc(var(--card-w, 80px) * -1 * var(--hand-overlap, 0.5));
    transform-origin: bottom center;
    transition: transform 80ms ease;
  }
  .hand-slot:first-child {
    margin-left: 0;
  }
  /* Stacked layout needs left alignment — justify-content: center
     with near-zero total width collapses every slot onto the same
     point, which hides every card but the last. flex-start anchors
     the stack to the left edge so the strip grows visibly. */
  .hand.stacked {
    justify-content: flex-start;
    padding-left: 12px;
  }
  /* Opponent hand sizes are inherited from the parent
     .panel.opponent via --card-w/--card-h, so no explicit override
     here. Their resting fan is tighter than the self hand's (0.62 vs
     0.5, see overlapBase in the script) because face-down stacks read
     better tightly packed. */
  .empty {
    font-size: 11px;
    color: var(--fg-muted);
    align-self: center;
    text-transform: uppercase;
    letter-spacing: 0.14em;
    font-weight: 600;
  }
  /* S13.3 — illegal-cast greying. Hover/zoom still works; only the
     click affordance is muted via the conditional onClick on Card. */
  .hand-slot.timing-disabled {
    opacity: 0.5;
    filter: grayscale(0.5) brightness(0.85);
  }

  /* #1508: drag to cast. A self hand card takes the whole gesture —
     nothing in the hand scrolls, and a vertical drag handed to the
     browser as a pan would cancel the pointer mid-drag. Taps still
     click. */
  .hand-slot.draggable {
    touch-action: none;
  }
  /* The card being dragged keeps its place, dimmed, so the fan does
     not reflow under the pointer and the snap-back has somewhere to
     land. */
  .hand-slot.drag-source {
    opacity: 0.3;
  }
  /* #1524: while reordering, the other cards slide apart to show where
     the dragged one will land (gapShift in the script). A slightly
     longer ease than the resting 80ms so the gap reads as opening. */
  .hand.reordering .hand-slot {
    transition: transform 140ms var(--ease, ease);
  }
  /* A reordering ghost is neither gold nor red: nothing is being cast. */
  .drag-ghost.reordering {
    transform: scale(1.04);
    box-shadow:
      0 0 0 2px color-mix(in srgb, var(--overlay-ink) 35%, transparent),
      0 14px 30px rgba(0, 0, 0, 0.55);
  }
  /* The ghost, the zone and the reason are portalled to <body>. Scoped
     rules still reach them: the scoping class is on the element, and
     moving it does not take it off. */
  .drag-ghost {
    position: fixed;
    z-index: 1000;
    pointer-events: none;
    border-radius: 8px;
    transform: rotate(-3deg) scale(1.04);
    box-shadow: 0 14px 30px rgba(0, 0, 0, 0.55);
  }
  .drag-ghost img {
    display: block;
    width: 100%;
    height: 100%;
    border-radius: 8px;
    object-fit: cover;
  }
  .drag-ghost-name {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 100%;
    height: 100%;
    padding: 6px;
    box-sizing: border-box;
    border-radius: 8px;
    background: var(--surface-2, #222);
    color: var(--fg, #eee);
    font-size: 12px;
    text-align: center;
  }
  .drag-ghost.castable {
    box-shadow:
      0 0 0 2px var(--accent),
      0 0 26px color-mix(in srgb, var(--pick) 75%, transparent),
      0 14px 30px rgba(0, 0, 0, 0.55);
  }
  .drag-ghost.blocked {
    box-shadow:
      0 0 0 2px var(--danger),
      0 0 22px color-mix(in srgb, var(--danger) 60%, transparent),
      0 14px 30px rgba(0, 0, 0, 0.55);
  }
  .drag-ghost.blocked img {
    filter: grayscale(0.5) brightness(0.65);
  }
  .drag-ghost-reason {
    position: absolute;
    left: 50%;
    bottom: -8px;
    transform: translate(-50%, 100%);
    white-space: nowrap;
    padding: 3px 8px;
    border-radius: 6px;
    background: rgba(40, 10, 10, 0.92);
    color: #ffd6d6;
    font-size: 12px;
    font-weight: 600;
  }
  .drag-ghost.snapping {
    transition:
      left 180ms var(--ease, ease),
      top 180ms var(--ease, ease),
      opacity 180ms var(--ease, ease);
    opacity: 0.4;
  }
  .drag-cast-zone {
    position: fixed;
    left: 12px;
    right: 12px;
    top: 12px;
    z-index: 999;
    pointer-events: none;
    display: flex;
    align-items: flex-end;
    justify-content: center;
    padding-bottom: 14px;
    box-sizing: border-box;
    border: 2px dashed color-mix(in srgb, var(--accent) 35%, transparent);
    border-radius: 14px;
    background: color-mix(in srgb, var(--accent) 5%, transparent);
  }
  .drag-cast-zone.blocked {
    border-color: color-mix(in srgb, var(--danger) 35%, transparent);
    background: color-mix(in srgb, var(--danger) 5%, transparent);
  }
  .drag-cast-label {
    font-size: 12px;
    font-weight: 600;
    letter-spacing: 0.14em;
    text-transform: uppercase;
    color: var(--accent-strong);
  }
  .drag-cast-zone.blocked .drag-cast-label {
    color: #ffb3b3;
  }
  .drag-snap-reason {
    position: fixed;
    z-index: 1001;
    pointer-events: none;
    transform: translate(-50%, -140%);
    padding: 4px 10px;
    border-radius: 6px;
    background: rgba(40, 10, 10, 0.94);
    color: #ffd6d6;
    font-size: 12px;
    font-weight: 600;
    white-space: nowrap;
  }
  @media (prefers-reduced-motion: reduce) {
    .hand.reordering .hand-slot,
    .rise {
      transition: none;
    }
    .drag-ghost,
    .drag-ghost.snapping {
      transition: none;
      transform: none;
    }
  }
</style>
