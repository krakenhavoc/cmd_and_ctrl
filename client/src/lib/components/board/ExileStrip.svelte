<script lang="ts">
  // ExileStrip — the castable-from-exile strip beside the viewer's hand
  // (#1389). Every exiled card the viewer holds a permission over sits
  // here like a second hand: same card size, the same peek-and-lift,
  // the same hover zoom (Card writes the shared hover store), and a
  // click hands the card to the Board's one cast chain exactly as the
  // zone browser's exile button does (#874) — X, modes, targets, costs.
  //
  // What goes in, in what state, and what the corner badge says are
  // all decided in exileStrip.ts from server answers; this file only
  // lays them out.
  //
  //   - castable now: lit, clickable.
  //   - waiting on its window (a plotted card outside its main phase,
  //     a sorcery in an end step): greyed like an uncastable hand card.
  //   - waiting on a later turn (warp, plot, foretell on the turn they
  //     were set up): dimmed, with a "next turn" caption.
  //
  // The badge is a price tag on the top-right corner, where the card
  // prints its own cost, and it only appears when the price is NOT the
  // printed cost: 0 for a plotted card, 2 for airbend, the foretell
  // cost. Hovering it lists the printed cost and any other price.
  //
  // #1622: a card may also be DRAGGED onto the table to cast it, the
  // hand's gesture (#1508) with the same thresholds, ghost, gold / red
  // verdict and auto-tap preview; every decision is dragCast.ts's. The
  // drop hands the card to the same cast chain a click does, with the
  // exile zone, the grant's face and the drag flag (strict + auto-tap).
  // The strip has no reorder band. Every card here is one the viewer
  // holds a permission over; a card they do not hold is not in the
  // strip at all, so it cannot be picked up.
  //
  // On a narrow panel the strip collapses to a count chip that opens
  // the cards in a popover, so a phone keeps its hand width.
  //
  // #2202: the strip is the "castable from other zones" strip now. The
  // viewer's commanders sit in it too, first, nearest the hand: lit
  // when castable, greyed when not, with a price tag once the commander
  // tax (or a cost modifier) moves the price off the printed cost. A
  // click or a drag hands the commander to the same cast chain with
  // the command zone as its zone. castStrip.ts decides which cards and
  // what tag.
  //
  // #2349: the command zone tile in the pile rail is gone, so this is
  // where your commander lives on the board. Its group carries the
  // tile's name (`<name> command zone, N card(s)`), and a commander with
  // an ability that works from the command zone (commander ninjutsu)
  // offers it in its popover. Other seats' commanders sit beside their
  // hands in CommandStrip.svelte.

  import type { CardView, GameView } from "../../protocol";
  import Card from "./Card.svelte";
  import { signatureOathbreakerName } from "../../signaturePairing";
  import ManaSymbol from "./ManaSymbol.svelte";
  import { pipRun } from "../../manaSymbol";
  import { dealIn, dealOut } from "../../animations";
  import { handOverlap } from "../../handFan";
  import { settings } from "../../settings";
  import { fetchAutoTapPreview, type AutoTapPreview } from "../../api";
  import { cardImageURL } from "../../cardImage";
  import { PLAYS_HELD_REASON, playsHeld } from "../../dock";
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
  import { untrack } from "svelte";
  import {
    castStripBadge,
    castStripCastAnywayBlocked,
    castStripEntries,
    castStripLegality,
    castStripOffersCastAnyway,
    commandTaxBadge,
    type CastStripEntry,
    type CastStripZone,
  } from "../../castStrip";
  import { requestCastAnyway } from "../../castAnyway";
  import type { CastSourceZone } from "../../targeting";
  import type { Legality } from "../../timing";
  import {
    handHasAction,
    hasPips,
    NO_LEGAL_ACTIONS,
    NO_PIPS,
    readyPips,
    type LegalActions,
  } from "../../legalActions";
  import { openAbilityPopover, popoverSurface } from "../../abilityPopover";
  import { L } from "../../labels";

  interface Props {
    view: GameView;
    viewerID: string | null;
    onCastCard?: (card: CardView, fromZone: CastSourceZone, face?: number) => void;
    // #1622: drag a card onto the table to cast it. Called once the
    // card is released past the line while castable; the parent runs
    // the same cast chain a click does, with the drag flag. Undefined
    // turns the gesture off.
    onDragCast?: (card: CardView, fromZone: CastSourceZone, face?: number) => void;
    // ADR 0105 (#1789): the frame's legal-action lookup, "nothing"
    // while highlights are off or autopass is about to pass. Drives
    // the ready ring and the chip's ready count; the click gate
    // (legalityFor) never reads it.
    legal?: LegalActions;
    // #2349: the command zone tile is gone, so what it did for your own
    // commander happens here. #1278: a commander can print an ability
    // that works FROM the command zone (commander ninjutsu, CR 702.49c);
    // the server ships it on `zone_abilities`, owner-only, and the Card's
    // own popover offers it, with the hand's greying, through Board's
    // announce chain. Undefined suppresses it.
    onActivateAbility?: (card: CardView, abilityIndex: number) => void;
    // Why the CR 307.1 sorcery-speed window is shut, or "" when open —
    // passed through to the popover as the hand passes it.
    sorcerySpeedBlocked?: string;
    // ADR 0105 sub-PR 3: the frame's full lookup, for the popover's
    // sorcery-speed gate. The highlight setting never touches it.
    legalGate?: LegalActions;
  }

  const {
    view,
    viewerID,
    onCastCard,
    onDragCast,
    legal = NO_LEGAL_ACTIONS,
    onActivateAbility,
    sorcerySpeedBlocked = "",
    legalGate = NO_LEGAL_ACTIONS,
  }: Props = $props();

  const entries = $derived(castStripEntries(view, viewerID));
  const commandEntries = $derived(entries.filter((e) => e.zone === "command"));
  const exileEntries = $derived(entries.filter((e) => e.zone !== "command"));
  // #10222: an Oathbreaker deck's signature spell waits in the command zone
  // beside its Oathbreaker, but it is not a commander (#8972), so the chip
  // and the tag count it apart.
  const signatureCount = $derived(commandEntries.filter((e) => e.card.is_signature_spell).length);
  const commandCount = $derived(commandEntries.length);
  const oathbreakerTable = $derived(view.settings?.format === "oathbreaker");
  const exileCount = $derived(entries.length - commandCount);
  // #2349: the commanders are this seat's command zone on the board now,
  // so their group carries the tile's name, `<name> command zone, N
  // card(s)` (labels.ts commandZone).
  const viewerSeat = $derived(view.seats.find((s) => s.id === viewerID));
  // A commander's abilities that work from the command zone, wired to
  // Board's announce chain, or undefined when it has none, and while a cost
  // sheet is open (#8886).
  function activateFor(e: CastStripEntry): ((abilityIndex: number) => void) | undefined {
    if ($playsHeld || e.zone !== "command" || !onActivateAbility) return undefined;
    if ((e.card.zone_abilities ?? []).length === 0) return undefined;
    return (abilityIndex: number) => onActivateAbility(e.card, abilityIndex);
  }
  // The hand's rule (#3280, ADR 0105 §2) for a commander: one that cannot
  // be cast right now but has an ability the server would take from the
  // command zone (Derevi, commander ninjutsu) is not dimmed, and a plain
  // click opens its popover. One that CAN be cast keeps its click as the
  // cast; the pip and the right-click lead to the ability.
  const surface = popoverSurface();
  function canOpenMenu(e: CastStripEntry): boolean {
    return activateFor(e) !== undefined && handHasAction(legalGate, e.card.instance_id);
  }
  function slotTitle(e: CastStripEntry, reason: string | undefined): string | undefined {
    if (!canOpenMenu(e)) return reason;
    return reason ? `${reason}. Click for its other abilities.` : "Click for its other abilities.";
  }
  // ADR 0105: what the server's move list says the viewer can cast
  // from exile this instant, mana included. The chip's cyan count, and
  // (sub-PR 6, §7) the count its accessible name says. It used to say
  // how many cards castable_here opened a window for, which counts a
  // card the viewer cannot pay for. With no digest (highlights off,
  // autopass passing, or no decision owed) the label says no count at
  // all rather than one the board is not drawing.
  //
  // #2202: plus the commanders the move list can cast from the command
  // zone. With no commander in the strip the label reads exactly as it
  // did; with one it names both (labels are a contract: added, never
  // renamed).
  const readyCount = $derived(
    legal.readyCount("exile") +
      entries.filter(
        (e) => e.zone === "command" && legal.castableFrom(e.card.instance_id, "command"),
      ).length,
  );
  const chipLabel = $derived(
    L.castStripCount(commandCount - signatureCount, signatureCount, exileCount, oathbreakerTable) +
      (legal.known ? `, ${readyCount} ready` : ""),
  );
  // The strip's own name and the chip's word: unchanged while it holds
  // only exile cards.
  const stripLabel = $derived(
    commandCount === 0 ? "castable from exile" : "castable from other zones",
  );
  const chipWord = $derived(commandCount === 0 ? "exile" : exileCount === 0 ? "cmd" : "cast");
  const tagText = $derived(
    commandCount === 0
      ? "from exile"
      : exileCount > 0
        ? "other zones"
        : signatureCount > 0
          ? "command zone"
          : "commander",
  );
  // Two cards sit side by side; from three on they overlap like the
  // hand, tightening with handOverlap so a long strip cannot outgrow
  // the panel (#956's rule).
  const overlap = $derived(entries.length <= 2 ? -0.05 : handOverlap(entries.length, 0.4));

  // Collapsed-mode popover. Irrelevant on a wide panel, where the CSS
  // shows the cards inline whatever this says.
  let open = $state(false);
  $effect(() => {
    if (entries.length === 0) open = false;
  });

  // #1406: extracted to exileStrip.ts as exileEntryLegality, shared
  // with the zone browser's exile button so the two surfaces read the
  // same verdict rather than deriving it a second way.
  // #2202: castStripLegality, which asks a commander the command zone
  // panel's own gate.
  function legalityFor(e: CastStripEntry): Legality {
    // #8886: nothing here is cast while a cost sheet is open, as in the hand.
    if ($playsHeld) return { legal: false, reason: PLAYS_HELD_REASON };
    return castStripLegality(e, view, viewerID);
  }

  function cast(e: CastStripEntry): void {
    if (!onCastCard) return;
    open = false;
    onCastCard(e.card, e.zone, e.face);
  }

  // ADR 0118 §2: with strict payment on, a commander and an exile entry
  // whose verb is "cast" offer "Cast anyway (pay on paper)" in their
  // popover, payable or not. The row opens the dock's confirmation
  // (castAnyway.ts), which starts the same cast chain a click does.
  function castAnywayHere(e: CastStripEntry): boolean {
    return !!onCastCard && $settings.gameplay.strictMana && castStripOffersCastAnyway(e);
  }
  function castAnyway(e: CastStripEntry): void {
    open = false;
    requestCastAnyway(e.card, e.zone, e.face);
  }
  // ---- #1622: drag to cast -------------------------------------------
  let drag = $state<DragState>(IDLE);
  let dragCardID = $state<string | null>(null);
  let dragZone = $state<CastStripZone>("exile");
  let preview = $state<AutoTapPreview | null>(null);
  let previewToken = 0;
  let previewRequested = false;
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
  let grabX = 0;
  let grabY = 0;
  let snapReason = $state<{ text: string; x: number; y: number } | null>(null);
  let snapReasonTimer: ReturnType<typeof setTimeout> | null = null;
  let snapTimer: ReturnType<typeof setTimeout> | null = null;
  let dragSlot: HTMLElement | null = null;
  let dragPointerID: number | null = null;
  // A drag that ended swallows the one click the browser may still
  // deliver for the same press.
  let swallowClick = false;

  const dragEnabled = $derived(!!onDragCast);
  const dragging = $derived(drag.phase === "dragging");
  const liveEntry = $derived(
    dragCardID ? (entries.find((e) => e.card.instance_id === dragCardID) ?? null) : null,
  );
  const verdict = $derived(
    liveEntry
      ? dragVerdict(liveEntry.card, legalityFor(liveEntry), preview)
      : {
          castable: false,
          reason:
            dragZone === "command" ? "That card left the command zone" : "That card left exile",
        },
  );

  // The ghost, the drop zone and the reason are position: fixed, and a
  // transformed ancestor (the strip's hover lift) would make "fixed"
  // mean "fixed to that ancestor", so they are moved to <body>.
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

  function apply(input: DragInput): DragOutcome {
    const res = stepDrag(drag, input);
    drag = res.state;
    return res.outcome;
  }

  function onSlotPointerDown(ev: PointerEvent, e: CastStripEntry): void {
    swallowClick = false;
    if (!dragEnabled || drag.phase !== "idle") return;
    if (ev.button !== 0 || ev.isPrimary === false) return;
    const slot = ev.currentTarget as HTMLElement;
    const row = (slot.closest(".strip-cards") as HTMLElement | null) ?? slot;
    const cardEl = (slot.querySelector(".card") as HTMLElement | null) ?? slot;
    const r = cardEl.getBoundingClientRect();
    grabX = ev.clientX - r.left;
    grabY = ev.clientY - r.top;
    dragSlot = slot;
    dragPointerID = ev.pointerId ?? null;
    dragCardID = e.card.instance_id;
    dragZone = e.zone;
    ghost = {
      card: e.card,
      x: r.left,
      y: r.top,
      w: cardEl.offsetWidth || r.width,
      h: cardEl.offsetHeight || r.height,
      originX: r.left,
      originY: r.top,
      snapping: false,
    };
    // No handBottom: the strip has no reorder band, so the only
    // outcomes are cast and snap back.
    apply({
      type: "down",
      cardID: e.card.instance_id,
      x: ev.clientX,
      y: ev.clientY,
      // #2396: the row stays put and its cards rise inside their slots.
      handTop: row.getBoundingClientRect().top - innerLift(slot),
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
    const entry = liveEntry;
    const out = apply({ type: "up", x: ev.clientX, y: ev.clientY, verdict });
    finish(out, entry, ev.clientX, ev.clientY);
  }

  function onWindowCancel(): void {
    finish(apply({ type: "cancel" }), null, 0, 0);
  }

  function onWindowKey(ev: KeyboardEvent): void {
    if (ev.key !== "Escape") return;
    if (drag.phase === "dragging") {
      ev.preventDefault();
      ev.stopPropagation();
    }
    onWindowCancel();
  }

  // #9765: hovering or focusing a castable entry rings the sources a
  // click would auto-tap, priced for the zone it is cast from (a
  // commander's tax), as the drag's preview is. hoverTapPreview.ts owns
  // the debounce, the stale answers and whose ring is on the board.
  const hoverTap = createHoverTapController({
    fetchPreview: (cardID) => {
      const e = entries.find((x) => x.card.instance_id === cardID);
      return fetchAutoTapPreview(view.id, cardID, {
        cast: { fromZone: e?.zone, face: e?.face },
      });
    },
    setHighlight: (ids) => autoTapHighlight.set(ids),
    clearHighlight: clearAutoTapHighlight,
  });

  function hoverTapOn(e: CastStripEntry): void {
    if (!view.id || !onCastCard) return;
    const wanted = hoverTapWanted({
      isSelf: true,
      strictMana: $settings.gameplay.strictMana,
      playsHeld: $playsHeld,
      legal: legalityFor(e).legal,
      isLand: isLand(e.card),
      dragging: drag.phase !== "idle",
    });
    if (!wanted) {
      hoverTap.cancel();
      return;
    }
    hoverTap.enter(e.card.instance_id, view);
  }

  // A new board: a ring drawn for the old one may be wrong now. Ask
  // again for an entry still under the pointer and still on the strip.
  $effect(() => {
    const v = view;
    untrack(() => {
      const was = hoverTap.snapshot(v);
      if (was === null) return;
      const e = entries.find((x) => x.card.instance_id === was);
      if (e) hoverTapOn(e);
    });
  });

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

  // The auto-tapper is asked which sources it would spend once per
  // drag, once the card is past the line, and its answer drives the
  // board highlight.
  function syncCastFeedback(): void {
    if (drag.mode !== "cast") {
      clearAutoTapHighlight();
      return;
    }
    if (preview) {
      autoTapHighlight.set(new Set(previewSourceIDs(preview)));
      return;
    }
    if (previewRequested) return;
    previewRequested = true;
    const entry = liveEntry;
    if (!entry || !view.id || !wantsPreview(entry.card, legalityFor(entry))) return;
    const token = ++previewToken;
    // #2202: priced for the zone the card is cast from — a commander
    // carries its tax only when the preview is told it comes out of
    // the command zone, and an exile grant's face and price likewise.
    fetchAutoTapPreview(view.id, entry.card.instance_id, {
      cast: { fromZone: entry.zone, face: entry.face },
    })
      .then((p) => {
        if (token !== previewToken || drag.phase !== "dragging") return;
        preview = p;
        if (drag.mode === "cast") autoTapHighlight.set(new Set(previewSourceIDs(p)));
      })
      .catch(() => {
        // No preview, no highlight: the server is the real answer.
      });
  }

  function finish(out: DragOutcome, entry: CastStripEntry | null, x: number, y: number): void {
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
      if (entry) {
        open = false;
        onDragCast?.(entry.card, entry.zone, entry.face);
      }
      return;
    }
    if (out.kind === "snapBack" && out.reason) showSnapReason(out.reason, x, y);
    snapBack();
  }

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

  // Unmounted mid-drag: drop the listeners and the board highlight.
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

{#if entries.length > 0}
  <div class="exile-strip" class:open aria-label={stripLabel}>
    <button
      type="button"
      class="strip-toggle"
      aria-expanded={open}
      aria-label={chipLabel}
      onclick={() => (open = !open)}
    >
      <span class="toggle-label">{chipWord}</span>
      <span class="toggle-count">{entries.length}</span>
      {#if readyCount > 0}
        <span class="toggle-count ready" aria-hidden="true">{readyCount} ready</span>
      {/if}
    </button>
    <div class="strip-body" style:--strip-overlap={overlap}>
      <span class="strip-tag" aria-hidden="true">{tagText}</span>
      <div class="strip-cards">
        {#if commandEntries.length > 0}
          <!-- #2349: this seat's command zone, named as the tile was. -->
          <div
            class="cmd-group"
            role="group"
            aria-label={L.commandZone(
              viewerSeat?.name ?? "your",
              viewerSeat?.command?.count ?? commandEntries.length,
            )}
          >
            {#each commandEntries as e (e.card.instance_id)}
              {@render slot(e)}
            {/each}
          </div>
        {/if}
        {#each exileEntries as e (e.card.instance_id)}
          {@render slot(e)}
        {/each}
      </div>
    </div>
  </div>
{/if}

{#snippet slot(e: CastStripEntry)}
  {@const leg = legalityFor(e)}
  {@const badge = castStripBadge(e)}
  {@const acts = !leg.legal && canOpenMenu(e)}
  {@const pips = activateFor(e) ? readyPips(legal, e.card, "command") : NO_PIPS}
  <!-- #8522: a signature spell's own tax, beside it (ADR 0249 rule 5).
       The price tag is the total; this chip is the part of it that is
       the spell's tax, which the Oathbreaker's does not share. -->
  {@const sigTax =
    e.zone === "command" && e.card.is_signature_spell ? commandTaxBadge(e.card, e.casts) : null}
  <!-- #1622: the pointer handler is the drag-to-cast gesture, a
               pointer-only enhancement. The Card inside is the button;
               click and Enter cast exactly as before. -->
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div
    class="strip-slot"
    class:draggable={dragEnabled}
    class:drag-source={dragging && dragCardID === e.card.instance_id}
    onpointerdown={dragEnabled ? (ev) => onSlotPointerDown(ev, e) : undefined}
    onclickcapture={dragEnabled ? onSlotClickCapture : undefined}
    onpointerenter={() => hoverTapOn(e)}
    onpointerleave={() => hoverTap.leave(e.card.instance_id)}
    onfocusin={() => hoverTapOn(e)}
    onfocusout={() => hoverTap.leave(e.card.instance_id)}
    class:blocked={!leg.legal && !acts}
    class:later={e.state === "later"}
    class:castable={leg.legal}
    title={leg.legal ? undefined : slotTitle(e, leg.reason)}
  >
    <!-- #2396: .rise lifts the card on hover; the slot stays put. -->
    <div class="rise">
      <div class="deal-wrap" in:dealIn out:dealOut>
        <Card
          card={e.card}
          showManaCost={badge === null}
          {pips}
          ready={!$playsHeld && (legal.castableFrom(e.card.instance_id, e.zone) || hasPips(pips))}
          readyZone={e.zone}
          {legal}
          onClick={leg.legal && onCastCard
            ? () => cast(e)
            : acts
              ? () => openAbilityPopover(e.card.instance_id, surface)
              : undefined}
          onCastAnyway={castAnywayHere(e) ? () => castAnyway(e) : undefined}
          castAnywayBlocked={castAnywayHere(e)
            ? $playsHeld
              ? PLAYS_HELD_REASON
              : castStripCastAnywayBlocked(e, view, viewerID)
            : ""}
          onActivateAbility={activateFor(e)}
          {sorcerySpeedBlocked}
          {legalGate}
          signatureFor={e.zone === "command"
            ? signatureOathbreakerName(
                e.card,
                view.seats.find((s) => s.id === viewerID)?.command?.cards,
                view.battlefield?.cards,
              )
            : undefined}
        />
        {#if badge}
          <span class="cost-tag" title={badge.title} aria-label={badge.label}>
            {#each pipRun(badge.symbols) as p, i (i)}
              <ManaSymbol symbol={p.symbol} size={15} />
            {/each}
            {#if badge.life}
              <span class="life">+{badge.life}♥</span>
            {/if}
          </span>
        {/if}
        {#if sigTax}
          <span class="tax-chip" title={sigTax.title} aria-label={sigTax.title}>{sigTax.text}</span>
        {/if}
        {#if e.hint}
          <span class="hint">{e.hint}</span>
        {:else if e.verb === "play" && leg.legal}
          <span class="hint verb">play</span>
        {/if}
      </div>
    </div>
  </div>
{/snippet}

{#if dragging && drag.mode === "cast"}
  <!-- #1622: the faint "release to cast" zone over the table. -->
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
    class:castable={dragging && verdict.castable}
    class:blocked={dragging && !verdict.castable}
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
    {#if dragging && !verdict.castable && verdict.reason}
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
  .exile-strip {
    position: relative;
    flex: 0 1 auto;
    min-width: 0;
    align-self: flex-end;
    display: flex;
    align-items: flex-end;
    /* Same resting footprint as the self hand beside it (PlayerPanel's
       .hand-zone): 62% of a card, so the two rows line up. */
    height: calc(var(--card-h, 168px) * var(--hand-peek, 0.62));
  }

  /* ---- inline (wide panel) ------------------------------------ */

  .strip-toggle {
    display: none;
  }
  .strip-body {
    position: relative;
    display: flex;
    align-items: flex-end;
    height: 100%;
    /* A gold hairline to the left: this is a second hand, and it
       should read as one — the same cards, set apart. */
    padding: 0 6px 0 12px;
    border-left: 1px dashed color-mix(in srgb, var(--accent) 45%, transparent);
  }
  .strip-tag {
    position: absolute;
    left: 3px;
    bottom: 4px;
    writing-mode: vertical-rl;
    transform: rotate(180deg);
    font-family: var(--font-mono);
    font-size: 8.5px;
    font-weight: 700;
    letter-spacing: 0.16em;
    text-transform: uppercase;
    color: var(--accent-strong);
    pointer-events: none;
  }
  .strip-cards {
    display: flex;
    flex-direction: row;
    align-items: flex-start;
    /* Room above the cards for the price tag, which sits on the
       corner rather than inside the art. */
    padding: 7px 7px 0 4px;
    max-height: 100%;
    max-width: 100%;
    /* #3278 (after #3274): clip, not hidden. A hidden box is still a
       scroll container, so focusing a card here (or a test driver's
       scroll-into-view) could scroll the row, and the offset would drop
       the cards out from under the pointer on hover. A clipped box
       cannot be scrolled at all. */
    overflow: clip;
    position: relative;
    z-index: 1;
    transition: max-height 220ms var(--ease);
    /* How far a card rises on hover: the hand's rise (Hand.svelte). */
    --strip-rise: calc(var(--card-h, 168px) * (var(--hand-peek, 0.62) - 1) + 6px);
  }
  /* The hand's lift, exactly: overflow goes visible and every card
     rises by the hidden share, less 6px, so whole cards show over the
     board.

     #2396: as in the hand, the cards rise, not the row or their slots.
     Each slot stays where it rests and keeps the pointer, and the card
     inside it (.rise, with its price tag and caption) rises. When
     the whole row rose, a lifted card's bottom edge landed exactly on
     the bottom of what showed at rest, and a castable card rose 6px
     more, so a pointer resting near the bottom of your commander was
     no longer on it: the row dropped back under the pointer and rose
     again, over and over. The row keeps its resting height too: the
     strip aligns it to its bottom edge, so a row grown to a whole card
     rose with its slots. */
  .strip-cards:hover {
    overflow: visible;
    z-index: 20;
  }
  .strip-cards:hover .rise {
    transform: translateY(var(--strip-rise));
  }
  /* #2349: the command zone's cards, a row inside the row. The slot
     after it overlaps it as any next slot does. */
  .cmd-group {
    display: flex;
    flex-direction: row;
    align-items: flex-start;
  }
  .strip-slot {
    position: relative;
    margin-left: calc(var(--card-w, 80px) * -1 * var(--strip-overlap, 0.42));
  }
  .strip-slot:first-child {
    margin-left: 0;
  }
  .strip-slot:last-child .cost-tag {
    right: -5px;
  }
  /* A castable card rises 6px more under the pointer; the slot stays. */
  .strip-slot.castable:hover {
    z-index: 2;
  }
  .strip-slot.castable:hover .rise {
    transform: translateY(-6px);
  }
  .strip-cards:hover .strip-slot.castable:hover .rise {
    transform: translateY(calc(var(--strip-rise) - 6px));
  }
  .rise {
    transition: transform 220ms var(--ease);
  }
  .deal-wrap {
    position: relative;
  }
  /* ADR 0105: the faint gold glow a castable card used to wear is the
     board-wide cyan ready ring now (Card's `ready`), drawn from the
     server's move list — mana included — and only while highlights
     are live. */
  /* Dimmed with a filter rather than opacity: the cards overlap, and a
     translucent card lets the one beneath it — its badges included —
     show through, which reads as two cards smeared together. */
  /* On the card alone, so the caption and the tag stay legible. */
  .strip-slot.blocked .deal-wrap :global(.card) {
    filter: grayscale(0.5) brightness(0.6);
  }
  .strip-slot.later .deal-wrap :global(.card) {
    filter: grayscale(0.85) brightness(0.45);
  }

  /* ---- the price tag ------------------------------------------ */

  /* #8522: a signature spell's tax, top-left, styled like the opponents'
     command-zone "+N" (CommandStrip's .tax-badge), so the two read as
     one thing. The price tag keeps the top-right. */
  .tax-chip {
    position: absolute;
    top: -6px;
    left: -4px;
    z-index: 6;
    background: rgba(8, 7, 6, 0.9);
    color: var(--accent-strong);
    font-family: var(--font-mono);
    font-size: 10px;
    font-weight: 700;
    padding: 1px 5px;
    border-radius: 999px;
    border: 1px solid var(--accent-line);
    pointer-events: none;
  }
  .cost-tag {
    position: absolute;
    top: -6px;
    /* The top-right of the part of the card you can SEE: the next card
       in the row covers this one's right-hand share, and a tag on the
       true corner would sit on top of its neighbour and read as the
       neighbour's price. The last card has no neighbour. */
    right: calc(var(--card-w, 80px) * max(var(--strip-overlap, 0), 0) - 5px);
    z-index: 6;
    display: inline-flex;
    align-items: center;
    gap: 1px;
    padding: 2px 3px;
    border-radius: 999px;
    /* The table's one accent (app.css): the tag is the thing on the
       card to read, and gold is how this board says so. */
    background: #1c1503;
    border: 1.5px solid var(--accent-strong);
    box-shadow:
      0 2px 8px rgba(0, 0, 0, 0.55),
      0 0 0 1px rgba(0, 0, 0, 0.4);
    cursor: help;
  }
  .life {
    margin-left: 2px;
    font-size: 9px;
    font-weight: 700;
    color: #ffb3b3;
  }

  /* ---- captions ----------------------------------------------- */

  .hint {
    position: absolute;
    left: 50%;
    /* Inside the visible 62% peek, so it reads at rest. */
    top: calc(var(--card-h, 168px) * var(--hand-peek, 0.62) - 28px);
    transform: translateX(-50%);
    z-index: 5;
    padding: 2px 7px;
    border-radius: 999px;
    white-space: nowrap;
    font-family: var(--font-mono);
    font-size: 8.5px;
    font-weight: 700;
    letter-spacing: 0.12em;
    text-transform: uppercase;
    color: #b9d8ff;
    background: rgba(12, 22, 44, 0.92);
    border: 1px solid rgba(145, 195, 255, 0.55);
    pointer-events: none;
  }
  .hint.verb {
    color: var(--accent-strong);
    background: rgba(40, 30, 6, 0.92);
    border-color: color-mix(in srgb, var(--accent) 60%, transparent);
  }

  /* ---- collapsed (narrow panel) -------------------------------
     .panel is a size container (PlayerPanel.svelte), so this asks
     how wide the viewer's own panel is, not the window. Below 640px
     the strip gives its width back to the hand and becomes a chip;
     the cards open in a popover above it that scrolls sideways inside
     itself, never the page. */
  @container (max-width: 640px) {
    .exile-strip {
      /* Static, so the popover below positions against .panel (which
         is position: relative) and can span the panel's width rather
         than hang off a chip near its right edge. */
      position: static;
      height: auto;
      align-self: flex-end;
    }
    .strip-toggle {
      display: inline-flex;
      align-items: center;
      gap: 6px;
      height: 30px;
      padding: 0 8px 0 10px;
      border-radius: 999px;
      border: 1px solid color-mix(in srgb, var(--accent) 55%, transparent);
      background: var(--surface-raised);
      color: var(--accent-strong);
      font-family: var(--font-mono);
      font-size: 10px;
      font-weight: 700;
      letter-spacing: 0.12em;
      text-transform: uppercase;
    }
    .toggle-count {
      display: inline-grid;
      place-items: center;
      min-width: 18px;
      height: 18px;
      border-radius: 999px;
      background: var(--surface-sunken, rgba(0, 0, 0, 0.35));
      color: var(--fg-muted);
      letter-spacing: 0;
    }
    .toggle-count.ready {
      padding: 0 6px;
      background: var(--ready);
      color: var(--ready-ink);
      letter-spacing: 0.04em;
    }
    .strip-body {
      display: none;
      position: absolute;
      left: 8px;
      right: 8px;
      bottom: calc(var(--card-h, 168px) * 0.62 + 16px);
      z-index: 40;
      height: auto;
      padding: 10px 10px 8px;
      border: 1px solid var(--border-strong);
      border-radius: 12px;
      background: var(--surface);
      box-shadow: 0 10px 30px rgba(0, 0, 0, 0.5);
      /* Sideways scroll INSIDE the popover, never the page. */
      overflow-x: auto;
      overflow-y: hidden;
    }
    /* A phone-sized card: the panel's --card-h is sized for the board
       and would leave the popover room for one card. Set on the row
       rather than the popover so the popover's own offset above still
       reads the panel's value. */
    .strip-cards {
      --card-h: 154px;
      --card-w: 110px;
    }
    .exile-strip.open .strip-body {
      display: block;
    }
    .strip-tag {
      display: none;
    }
    .strip-cards,
    .strip-cards:hover {
      width: max-content;
      max-height: none;
      overflow: visible;
      transform: none;
    }
    /* Whole cards already: nothing rises but a castable card's 6px. */
    .strip-cards:hover .rise {
      transform: none;
    }
    .strip-cards:hover .strip-slot.castable:hover .rise {
      transform: translateY(-6px);
    }
    .strip-slot {
      margin-left: 6px;
    }
    /* Side by side here, so the true corner is the visible one. */
    .cost-tag {
      right: -5px;
    }
    .hint {
      top: auto;
      bottom: 6px;
    }
  }
  .strip-slot.draggable {
    touch-action: none;
  }
  .strip-slot.drag-source {
    opacity: 0.3;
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
