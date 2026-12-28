<script lang="ts">
  // ZoneBrowserModal is the S18.5 follow-up to the S06 promise ("clickable
  // modal browser" for graveyard / exile / command). Clicking a pile in
  // the bottom-left chip row (PileBar) pops this up for the selected
  // zone so every seated player can inspect the cards — graveyard and
  // exile are public, command is public, and the stack is public too.
  //
  // Owner affordances: when the viewer owns the zone (owner ==
  // controller of every card in it per MTG zone semantics), each card
  // gets a small action button cluster (hand / battlefield / library).
  // Non-owners see a view-only grid. All moves go through the existing
  // `move_card` action — the server gates on controller match, so we
  // don't need a new action kind.
  //
  // Hover-zoom works inside the modal because Card.svelte already
  // writes to the shared hoveredCard store on mouseenter; the existing
  // HoverZoomOverlay mounted by Board.svelte picks it up unchanged.

  import type { ActionPayload, ActionType, CardView, GameView } from "../../protocol";
  import Card from "./Card.svelte";
  import type { MenuAction } from "../../contextMenu.logic";
  import { openZoneBrowser, type BrowsableZone } from "../../zoneBrowser";
  import Icon from "../Icon.svelte";
  import {
    buildMovePayload,
    canManageZone,
    cardsForZone,
    castableFromZone,
    grantedFace,
    grantedFaceIndex,
    impulseActionLabel,
    impulseGrantFor,
    outsideCastLabel,
    zoneTargetBans,
  } from "../../zoneBrowser.logic";
  import { printedCostClaimable, targeting, type CastSourceZone } from "../../targeting";
  import ModalLayer from "../ModalLayer.svelte";
  import { dialogFocus } from "../../dialogFocus";
  // #1406: the exile button's enabled state and price tag read the
  // same verdict the castable-from-exile strip does — `castable_here`
  // across every castable face, then the server's own move list —
  // rather than a second, client-side timing guess. Reusing these
  // rather than duplicating them is the point: both surfaces read the
  // same server bits and must not drift into different opinions about
  // the same card.
  import { exileCostBadge, exileEntryFor, exileEntryLegality } from "../../exileStrip";
  import ManaSymbol from "./ManaSymbol.svelte";
  import { grantHolderLine, grantWindowText } from "../../exileGrants";
  import { exiledWithName } from "../../exiledWith";
  import { L } from "../../labels";
  import { seatLabel } from "../../attackAll";
  import { canCastFromHand, type Legality } from "../../timing";
  import { NO_LEGAL_ACTIONS, withAvailable, type LegalActions } from "../../legalActions";
  import { searchQuery, searchText } from "../../searchText";

  type ActionSender = (type: ActionType, params?: ActionPayload["params"], player?: string) => void;

  interface Props {
    view: GameView;
    viewerID: string | null;
    zoneKind: BrowsableZone;
    ownerSeat: { id: string; name: string };
    sendAction: ActionSender;
    onClose: () => void;
    // S20: while a targeting prompt is live, clicking a browsed card
    // (a graveyard card for Eternal Witness) offers it as the
    // target. Returns true when the click was consumed.
    onTargetCard?: (card: CardView) => boolean;
    // S29: a flashback / escape card in the viewer's own graveyard
    // casts through the Board's ordinary prompt chain — cost picker,
    // additional cost, X, modes, targeting — rather than firing a
    // bare payload. The modal hands the card up with the zone it came
    // out of and closes; everything after that is the same code path
    // a hand cast takes.
    //
    // #874: the exile impulse button goes through it too, and passes
    // `face` when the grant names one. It used to dispatch cast_spell
    // itself, which meant an {X} spell granted for its PRINTED cost
    // could only ever be cast for X = 0 and a targeted one got no
    // targets — the server was being asked to validate an
    // announcement the player was never given the chance to make.
    onCastCard?: (card: CardView, fromZone: CastSourceZone, face?: number) => void;
    // #1221: a card in a browsed pile may print a CR 602 activated
    // ability that functions from THAT zone — unearth and scavenge
    // out of a graveyard, an exile activation. The server ships
    // those rows on `zone_abilities`, scoped to the one seat that may
    // fire them, so the modal offers the same right-click menu the
    // battlefield and the hand already use and hands the choice up.
    //
    // Like onCastCard it closes the browser first: an activation can
    // open a target picker, an X prompt or a mode picker, and those
    // are Board's chain, not this modal's.
    onActivateAbility?: (card: CardView, abilityIndex: number) => void;
    // #5896: the CR 605 twin. A card in a browsed pile may print a MANA
    // ability that functions from that zone (Jack-o'-Lantern's "{1},
    // Exile this card from your graveyard: Add one mana of any color").
    // The server ships those rows on `zone_mana_abilities`, to the owner
    // alone, and the card's menu offers them as the hand's Spirit Guide
    // does. The browser stays open: a mana ability resolves at once
    // (CR 605.3b) and opens none of Board's prompts.
    onActivateManaAbility?: (card: CardView, abilityIndex: number) => void;
    // The viewer's CR 307.1 window, or "" when it is open. Passed
    // through to Card so a sorcery-speed row (every keyword on this
    // surface prints "only as a sorcery") greys with the same reason
    // the battlefield's does, rather than being clickable and
    // refused.
    sorcerySpeedBlocked?: string;
    // ADR 0105 (#1789): the frame's legal-action lookup, "nothing"
    // while highlights are off or autopass is about to pass. A browsed
    // card with a legal move gets the ready ring, and a cast button
    // whose card the server would accept takes the ready accent.
    // Gates nothing: the buttons' disabled states read the frame. The
    // ability popover's ready-row accent reads it too.
    legal?: LegalActions;
    // ADR 0105 sub-PR 3: the frame's full lookup, for the popover's
    // sorcery-speed gate (unearth, embalm, scavenge). The highlight
    // setting never touches it.
    legalGate?: LegalActions;
  }

  const {
    view,
    viewerID,
    zoneKind,
    ownerSeat,
    sendAction,
    onClose,
    onTargetCard,
    onCastCard,
    onActivateAbility,
    onActivateManaAbility,
    sorcerySpeedBlocked = "",
    legal = NO_LEGAL_ACTIONS,
    legalGate = NO_LEGAL_ACTIONS,
  }: Props = $props();

  // #1221: the activation callback for ONE browsed card, or undefined
  // when there is nothing to offer. Undefined suppresses Card's
  // pop-over entirely, which is what every non-owner gets: the server
  // stamps `zone_abilities` only on the frame of the seat whose card
  // it is, so a bystander's copy carries no rows and this is nothing
  // to decide.
  function activateHandlerFor(card: CardView): ((abilityIndex: number) => void) | undefined {
    if (!onActivateAbility || (card.zone_abilities?.length ?? 0) === 0) return undefined;
    return (abilityIndex: number) => {
      onClose();
      onActivateAbility(card, abilityIndex);
    };
  }

  // S8-15: a card in the viewer's own command zone may declare a CR 116.2
  // special action there (Commander Suspend). The command zone is public,
  // so every frame carries the row; only the owner gets the menu (the
  // server refuses anyone else). Closes first, as an activation does.
  function specialHandlerFor(card: CardView): ((action: MenuAction) => void) | undefined {
    if (zoneKind !== "command" || !viewerID || card.owner !== viewerID) return undefined;
    if ((card.special_actions?.length ?? 0) === 0) return undefined;
    return (action: MenuAction) => {
      onClose();
      sendAction(action.type, action.params as ActionPayload["params"], action.player ?? viewerID);
    };
  }

  // #5896: the mana-row callback for ONE browsed card, undefined when
  // the server stamped no `zone_mana_abilities` on it (every card but
  // the owner's own graveyard mana source).
  function manaHandlerFor(card: CardView): ((abilityIndex: number) => void) | undefined {
    if (!onActivateManaAbility || (card.zone_mana_abilities?.length ?? 0) === 0) return undefined;
    return (abilityIndex: number) => onActivateManaAbility(card, abilityIndex);
  }

  // Source zone lookup — server broadcasts exile + stack as shared
  // top-level zones with per-card owner/controller, while graveyard
  // and command live on the PlayerView. The modal filters the shared
  // zones down to the chosen owner so the viewer sees the same slice
  // they clicked on. The filter lives in zoneBrowser.logic.ts so
  // vitest can exercise it without rendering the component.
  const zoneCards = $derived<CardView[]>(cardsForZone(view, zoneKind, ownerSeat.id));
  // ADR 0109 §6: "Cards in graveyards can't be the targets of spells or
  // abilities — Ground Seal". Explains why nothing here lights up as a
  // target; the server's legal sets already leave the cards out.
  const targetBans = $derived<string[]>(zoneTargetBans(view, zoneKind));

  // zoneLabel and zoneDescription drive the header copy.
  const zoneLabel = $derived.by(() => {
    switch (zoneKind) {
      case "graveyard":
        return "graveyard";
      case "exile":
        return "exile";
      case "command":
        return "command zone";
      case "stack":
        return "stack";
      case "sideboard":
        return "sideboard";
      case "junkyard":
        return "junkyard";
    }
  });

  // canManage is true when the viewer is the owner of the zone;
  // stack is always false. Drives whether the per-card action
  // cluster renders. Kept as a $derived so the modal reacts if the
  // viewer's identity ever changes mid-modal (defence in depth;
  // unlikely in practice).
  const canManage = $derived(canManageZone(zoneKind, viewerID, ownerSeat.id));

  // S21 sub-PR 6: impulse exile. The button is keyed on the grant
  // rather than on zone ownership — the stolen card sits in the
  // victim's exile slice, and the thief is the one who may play it.
  // Both derivations live in zoneBrowser.logic.ts so vitest can
  // exercise them without a renderer.
  //
  // S29 warp added a floor to the window: a warped creature's grant
  // is stamped the moment the end step exiles it and stays dark
  // until the next turn, so the turn sequence rides both derivations.
  const grantFor = (card: CardView) => impulseGrantFor(card, zoneKind, viewerID, view.turn.seq);
  // #874: the impulse button is gated on `onCastCard` for the reason
  // the graveyard one is — the click is a hand-off to the Board's cast
  // chain now, not a dispatch of its own, so without a handler there
  // is nothing behind the button.
  const labelFor = (card: CardView) =>
    onCastCard === undefined ? null : impulseActionLabel(card, zoneKind, viewerID, view.turn.seq);
  // S32: the name of the half the grant actually casts. Same as the
  // card's own name for every grant that names no face.
  const grantedName = (card: CardView) => grantedFace(card, grantFor(card)).name ?? "card";

  // #1406: the impulse button's enabled state and tooltip. Only
  // called for a card `labelFor` already showed a button for, which
  // means `impulseGrantFor` already found a grant naming this viewer
  // with an open not-before-turn floor — so `viewerID` is guaranteed
  // non-null here, and `exileEntryFor` re-deriving "now / waiting /
  // later" from the same `card.exile_play` agrees with it. A null
  // entry (the grant's floor hasn't opened, or a cast-only land) reads
  // as "not castable" rather than throwing — belt and braces, since
  // `labelFor` already keeps those off the button entirely.
  const exileLegalityFor = (card: CardView): Legality => {
    const entry = exileEntryFor(card, viewerID ?? "", view.turn.seq);
    if (!entry) return { legal: false, reason: "Not castable from exile right now" };
    return exileEntryLegality(entry, view, viewerID);
  };

  // The price tag beside the button — the same badge the exile strip
  // shows, null when the cheapest price IS the printed cost (the
  // common case: an ordinary impulse-exiled card costs what it
  // prints).
  const exileBadgeFor = (card: CardView) => exileCostBadge(card);

  // #2559: Memory Vessel and Rocco, Street Chef give every player a
  // grant over their own exiled cards, so a pile can hold cards SOMEONE
  // ELSE may play. They get a plain line ("Ana may play it until Bo's
  // next turn") where the viewer's own grant gets a button, and the
  // button's tooltip names its real window instead of "end of turn".
  const nameOf = (id: string) => {
    const s = view.seats.find((p) => p.id === id);
    return s ? seatLabel(s) : undefined;
  };
  const holderLineFor = (card: CardView) =>
    zoneKind === "exile" ? grantHolderLine(card, nameOf, viewerID) : null;
  // #7670: the permanent an exiled card belongs to, so two piles can be
  // told apart.
  const exiledWithFor = (card: CardView) =>
    zoneKind === "exile" ? exiledWithName(card, view) : null;
  const windowFor = (card: CardView) => grantWindowText(grantFor(card), nameOf, viewerID);

  // S29: "cast from here" for the zones whose permission is printed
  // on the card rather than granted to an instance. Only the
  // graveyard today; the gate lives in zoneBrowser.logic.ts so
  // vitest can exercise it without a renderer.
  const castableFor = (card: CardView) =>
    castableFromZone(card, zoneKind) && onCastCard !== undefined;

  // ADR 0105 (#1789): `castable_here` says the graveyard permission's
  // window is open; it deliberately does not say the viewer can pay
  // (CR 601.2g, #695). The move list does. So the button is SHOWN on
  // `castable_here`, as before, and DISABLED when the list has no cast
  // for the card — "you cannot afford it" is visible, with a reason,
  // instead of a click the server refuses. The same verdict greys an
  // uncastable hand card, and it stays permissive on a frame with no
  // list.
  const graveLegalityFor = (card: CardView): Legality => canCastFromHand(card, view, viewerID);

  // #1440: the VERB for the graveyard button and its labels — "play"
  // for a land (CR 305.1, CR 116.2a — a land is played, not cast) and
  // "cast" for everything else. Kept separate from castLabelFor below,
  // which may show a printed cost STRING in the button's own text
  // ("Flashback {2}{R}"); the aria-label and title stay on the verb so
  // they read as a sentence rather than repeating a mana cost.
  const castVerbFor = (card: CardView) =>
    (card.type_line ?? "").toLowerCase().includes("land") ? "play" : "cast";

  // The label is the printed clause when the card offers exactly one
  // way in ("Flashback {2}{R}"), so the button reads like the card.
  // Two or more ways in, or none, fall back to the verb — the Board's
  // picker is about to ask anyway.
  //
  // #1012: "one way in" counts the PRINTED cost too. A Gravecrawler
  // under an Underworld Breach has one offer and the printed cost
  // beside it, and labelling that button "Escape" would name a price
  // the player has not chosen yet.
  //
  // #1440: a LAND is played, not cast — checked first, because a land
  // opened by a Crucible-shaped permission carries no alternative
  // cost at all and would otherwise fall straight through to the
  // "cast" default.
  const castLabelFor = (card: CardView) => {
    if ((card.type_line ?? "").toLowerCase().includes("land")) return "play";
    return card.alternative_costs?.length === 1 && !printedCostClaimable(card)
      ? card.alternative_costs[0].label || "cast"
      : "cast";
  };

  function castFromZone(card: CardView): void {
    if (!onCastCard || (zoneKind !== "graveyard" && zoneKind !== "sideboard")) return;
    if (!graveLegalityFor(card).legal) return;
    // #3955: the sideboard is the viewer's cards OUTSIDE the game; a cast
    // out of it names that source zone and nothing else.
    onCastCard(card, zoneKind === "sideboard" ? "outside" : "graveyard");
    onClose();
  }

  // The verb pair for the button's labels: the sideboard's own, or the
  // graveyard's.
  const castSourceWord = $derived(zoneKind === "sideboard" ? "outside the game" : "graveyard");

  // playFromExile hands an impulse cast to the Board's one cast entry
  // point, exactly as the graveyard button does (#874). It used to
  // dispatch `cast_spell` here, which skipped every announce-time
  // prompt: a grant that lets you cast for the PRINTED cost was
  // therefore always announced with X = 0, and a spell with targets
  // or modes with none at all.
  //
  // The grant's face rides along. `grantedFace` is not used for the
  // hand-off, because the chain wants the raw card plus the index —
  // `cardAsFace` is applied once, by the Board, for the face picker
  // and for this on the same line.
  function playFromExile(card: CardView): void {
    const grant = grantFor(card);
    if (!onCastCard || !grant) return;
    // #1406: belt and braces — the button is `disabled` when this is
    // false, but a disabled native <button> already swallows the
    // click, so this only matters if that attribute is ever dropped.
    if (!exileLegalityFor(card).legal) return;
    onCastCard(card, "exile", grantedFaceIndex(grant));
    onClose();
  }

  // #9272: Enter or a click on the card itself. While a target is being
  // chosen it is that target or nothing; otherwise a card this viewer may
  // cast or play from here is cast, as in the hand, by the button beside
  // it. The command tab has no button (the strip beside the hand casts a
  // commander), so the card asks the strip's own gate.
  function pressCard(card: CardView): void {
    if (onTargetCard?.(card) || $targeting) return;
    if (labelFor(card)) playFromExile(card);
    else if (castableFor(card)) castFromZone(card);
    else if (zoneKind === "command" && canManage && onCastCard) {
      if (!graveLegalityFor(card).legal) return;
      onCastCard(card, "command");
      onClose();
    }
  }

  // move fires move_card from the source zone to the chosen
  // destination. buildMovePayload returns null when the client-side
  // guard rejects the action (non-owner, stack, controller mismatch);
  // the server gates independently, so the check here is for UX
  // cleanliness (no speculative action frames).
  function move(card: CardView, dest: "hand" | "battlefield" | "library"): void {
    if (!viewerID) return;
    const payload = buildMovePayload(zoneKind, ownerSeat.id, viewerID, card, dest);
    if (!payload) return;
    sendAction("move_card", payload, viewerID);
  }

  // Tabs switch zones for the same owner without closing (the stack
  // is a shared zone with no owner, so it stays a single view).
  // ADR 0191 (restored 2026-10-19, #3833): the viewer's own sideboard is a
  // fourth tab, offered only on their own seat and only while it holds
  // cards or a Wish can name one. It is read only: it exists to check what
  // a Wish can fetch, and a card in it moves only through a live permission
  // (the cast button below), never by a drag or a menu.
  const tabs = $derived.by<{ kind: BrowsableZone; label: string }[]>(() => {
    const base: { kind: BrowsableZone; label: string }[] = [
      { kind: "graveyard", label: "graveyard" },
      { kind: "exile", label: "exile" },
      { kind: "command", label: "command" },
    ];
    const own = view.seats.find((s) => s.id === ownerSeat.id);
    if (
      viewerID &&
      viewerID === ownerSeat.id &&
      ((own?.sideboard?.length ?? 0) > 0 || own?.outside_play?.can_name)
    ) {
      base.push({ kind: "sideboard", label: "sideboard" });
    }
    // ADR 0207: the junkyard is public, so it is a tab for every viewer
    // while the seat has one.
    if ((own?.junkyard?.length ?? 0) > 0) {
      base.push({ kind: "junkyard", label: "junkyard" });
    }
    return base;
  });
  const showTabs = $derived(zoneKind !== "stack");
  function switchZone(kind: BrowsableZone): void {
    if (kind === zoneKind) return;
    openZoneBrowser({ zoneKind: kind, ownerID: ownerSeat.id, ownerName: ownerSeat.name });
  }

  let query = $state("");
  const shown = $derived.by(() => {
    const q = searchQuery(query);
    if (!q) return zoneCards;
    return zoneCards.filter((c) => searchText(c.name ?? "").includes(q));
  });

  function backdropClick(ev: MouseEvent): void {
    if (ev.target === ev.currentTarget) onClose();
  }

  function onKey(ev: KeyboardEvent): void {
    if (ev.key === "Escape") {
      ev.stopPropagation();
      onClose();
    }
  }
</script>

<svelte:window on:keydown={onKey} />

<ModalLayer />

<div
  class="prompt-backdrop"
  role="dialog"
  aria-modal="true"
  aria-labelledby="zone-browser-title"
  tabindex="-1"
  use:dialogFocus
  onclick={backdropClick}
  onkeydown={onKey}
>
  <div class="prompt-modal zb-modal">
    <header class="zb-head">
      <h2 id="zone-browser-title">
        {ownerSeat.name}<span class="sep">·</span><span class="zone">{zoneLabel}</span>
        <span class="count">({zoneCards.length})</span>
        {#if !canManage && zoneKind !== "stack"}
          <span class="prompt-src" aria-hidden="true">read only</span>
        {/if}
      </h2>
      <button type="button" class="ghost close" onclick={onClose} aria-label="close">
        <Icon name="x" size={14} />
      </button>
    </header>
    <div class="zb-tools">
      {#if showTabs}
        <div class="tabs" role="tablist" aria-label="zone">
          {#each tabs as t (t.kind)}
            <button
              type="button"
              class="tab"
              class:on={t.kind === zoneKind}
              role="tab"
              aria-selected={t.kind === zoneKind}
              onclick={() => switchZone(t.kind)}
            >
              {t.label}
            </button>
          {/each}
        </div>
      {/if}
      <input
        class="search"
        type="text"
        placeholder="search this zone"
        aria-label="search cards"
        bind:value={query}
      />
    </div>
    {#each targetBans as ban (ban)}
      <p class="zb-ban" role="note">{ban}</p>
    {/each}
    {#if zoneKind === "junkyard"}
      <p class="zb-ban" role="note">
        Attraction cards the rules put into the command zone instead of a graveyard, hand or
        library. Face up for the whole table, and read only: nothing takes a card out of here.
      </p>
    {/if}
    {#if zoneKind === "sideboard"}
      <p class="zb-ban" role="note">
        Cards you own outside the game, for you alone: opponents see a count. Only an effect can
        reach them. One that lets you cast or play a card from here (Spawnsire of Ulamog, Wish) puts
        a button on that card; a Wish that names any card has its button in the action dock.
      </p>
    {/if}
    {#if zoneCards.length === 0}
      <p class="empty">No cards in this zone.</p>
    {:else if shown.length === 0}
      <p class="empty">Nothing matches “{query}”.</p>
    {:else}
      <ul class="grid">
        {#each shown as card (card.instance_id)}
          <li class="cell">
            <Card
              {card}
              ready={legal.isReady(card.instance_id)}
              readyZone={zoneKind === "stack" || zoneKind === "junkyard"
                ? undefined
                : zoneKind === "sideboard"
                  ? "outside"
                  : zoneKind}
              onClick={onTargetCard || onCastCard ? () => pressCard(card) : undefined}
              onActivateAbility={activateHandlerFor(card)}
              onActivateManaAbility={manaHandlerFor(card)}
              onSpecialAction={specialHandlerFor(card)}
              {sorcerySpeedBlocked}
              {legal}
              {legalGate}
            />
            {#if labelFor(card)}
              {@const leg = exileLegalityFor(card)}
              {@const badge = exileBadgeFor(card)}
              <!-- The impulse grant is the one action that shouldn't wait
                   for a hover: the thief needs to see that the card is
                   theirs to play. #1406: enabled state and tooltip read
                   the same castable_here + legal-move verdict the exile
                   strip does, so a shut timing window (a sorcery in an
                   end step, a plotted card outside its main phase, a
                   cant_cast clause) greys the button instead of
                   dispatching a cast the server would refuse. -->
              {#if badge}
                <span class="cost-tag" title={badge.title} aria-label={badge.label}>
                  {#each badge.symbols as s, i (i)}
                    <ManaSymbol symbol={s} size={15} />
                  {/each}
                  {#if badge.life}
                    <span class="life">+{badge.life}♥</span>
                  {/if}
                </span>
              {/if}
              <div class="actions always" aria-label="play from exile">
                <button
                  type="button"
                  class="act impulse"
                  class:ready={legal.castableFrom(card.instance_id, "exile")}
                  disabled={!leg.legal}
                  title={leg.legal
                    ? grantFor(card)?.any_type
                      ? "spend mana as though it were mana of any type"
                      : grantFor(card)?.any_color
                        ? "spend mana as though it were any colour"
                        : `playable ${windowFor(card)}`
                    : (leg.reason ?? "Not castable from exile right now")}
                  aria-label={withAvailable(
                    `${labelFor(card)} ${grantedName(card)} from exile`,
                    legal.castableFrom(card.instance_id, "exile"),
                  )}
                  onclick={() => playFromExile(card)}
                >
                  {labelFor(card)}
                  {#if grantedName(card) !== card.name}
                    <!-- S32: a defeated Siege sits in exile showing
                         the battle, and the grant casts its back
                         face. Naming it on the button is the only
                         place a player learns which card the click
                         actually produces. -->
                    <span class="granted-face">{grantedName(card)}</span>
                  {/if}
                </button>
              </div>
            {/if}
            {#if exiledWithFor(card)}
              <p class="grant-holder">{L.exiledWith(exiledWithFor(card) ?? "")}</p>
            {/if}
            {#if holderLineFor(card)}
              <p class="grant-holder">{holderLineFor(card)}</p>
            {/if}
            {#if castableFor(card)}
              <!-- S29: same always-visible treatment as the impulse
                   button, and for the same reason — a flashback card
                   in the graveyard is a resource, and a player who
                   has to hover to discover that will not discover
                   it. -->
              {@const graveLeg = graveLegalityFor(card)}
              <div
                class="actions always"
                aria-label={`${castVerbFor(card)} from ${castSourceWord}`}
              >
                <button
                  type="button"
                  class="act impulse"
                  class:ready={legal.castableFrom(
                    card.instance_id,
                    zoneKind === "sideboard" ? "outside" : "graveyard",
                  )}
                  disabled={!graveLeg.legal}
                  title={graveLeg.legal
                    ? zoneKind === "sideboard"
                      ? `${castVerbFor(card)} from outside the game, ${card.exile_play?.cost_override === "{0}" ? "without paying its mana cost" : "at its own cost"}`
                      : `${castVerbFor(card)} from your graveyard`
                    : (graveLeg.reason ??
                      (zoneKind === "sideboard"
                        ? "Not castable from outside the game right now"
                        : "Not castable from your graveyard right now"))}
                  aria-label={withAvailable(
                    `${castVerbFor(card)} ${card.name || "card"} from ${castSourceWord}`,
                    legal.castableFrom(
                      card.instance_id,
                      zoneKind === "sideboard" ? "outside" : "graveyard",
                    ),
                  )}
                  onclick={() => castFromZone(card)}
                >
                  {zoneKind === "sideboard" ? outsideCastLabel(card) : castLabelFor(card)}
                </button>
              </div>
            {/if}
            {#if canManage}
              <div class="actions" aria-label="move card">
                <button
                  type="button"
                  class="act"
                  title="to hand"
                  aria-label={`move ${card.name || "card"} to hand`}
                  onclick={() => move(card, "hand")}
                >
                  hand
                </button>
                <button
                  type="button"
                  class="act"
                  title="to battlefield"
                  aria-label={`move ${card.name || "card"} to battlefield`}
                  onclick={() => move(card, "battlefield")}
                >
                  field
                </button>
                <button
                  type="button"
                  class="act"
                  title="to top of library"
                  aria-label={`move ${card.name || "card"} to library`}
                  onclick={() => move(card, "library")}
                >
                  lib
                </button>
              </div>
            {/if}
          </li>
        {/each}
      </ul>
    {/if}
  </div>
</div>

<style>
  .zb-modal {
    min-width: min(560px, calc(100vw - 32px));
    max-width: min(920px, calc(100vw - 32px));
    overflow: hidden;
    gap: 10px;
  }
  .zb-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
  }
  .sep {
    color: var(--fg-dim);
    font-weight: 400;
  }
  .zone {
    color: var(--accent-strong);
    text-transform: uppercase;
    letter-spacing: 0.12em;
    font-family: var(--font-mono);
    font-size: 11px;
    font-weight: 700;
  }
  .count {
    color: var(--fg-muted);
    font-family: var(--font-mono);
    font-weight: 500;
    font-size: 12px;
  }
  .close {
    width: 28px;
    height: 28px;
    padding: 0;
    border-radius: 50%;
    flex: 0 0 auto;
  }
  .zb-tools {
    display: flex;
    align-items: center;
    gap: 10px;
    flex-wrap: wrap;
  }
  .tabs {
    display: inline-flex;
    gap: 2px;
    padding: 3px;
    border-radius: 9px;
    background: var(--surface-sunken);
    border: 1px solid var(--border);
  }
  .tab {
    height: 26px;
    padding: 0 12px;
    border: 1px solid transparent;
    border-radius: 7px;
    background: transparent;
    color: var(--fg-muted);
    font-family: var(--font-mono);
    font-size: 10.5px;
    letter-spacing: 0.1em;
    text-transform: uppercase;
    font-weight: 700;
  }
  .tab:hover {
    background: var(--surface-raised);
    color: var(--fg);
  }
  .tab.on {
    background: var(--surface-raised);
    border-color: var(--border-strong);
    color: var(--accent-strong);
  }
  .search {
    flex: 1 1 160px;
    min-width: 140px;
    margin: 0;
    padding: 5px 10px;
    font-size: 12.5px;
  }
  .empty {
    color: var(--fg-muted);
    font-size: 13px;
    margin: 4px 0 0;
  }
  .zb-ban {
    color: var(--fg-muted);
    font-size: 12px;
    margin: 0;
    padding: 4px 8px;
    border-left: 2px solid var(--fg-dim);
  }
  .grid {
    list-style: none;
    padding: 4px 4px 8px;
    margin: 0;
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(120px, 1fr));
    gap: 12px 10px;
    overflow: auto;
    /* The Card inside uses --card-w/--card-h; we bump them up from
       the pile thumb size so the modal grid feels like a browsable
       catalogue rather than a list of chips. */
    --card-w: 110px;
    --card-h: 154px;
  }
  .cell {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 6px;
    position: relative;
  }
  /* #2559: another player's grant over this card — a label, not a
     control. */
  .grant-holder {
    margin: 4px 0 0;
    font-size: 0.72rem;
    line-height: 1.25;
    color: var(--fg-muted);
    text-align: center;
  }
  .act.impulse {
    border-color: color-mix(in srgb, var(--accent) 60%, transparent);
    color: var(--accent-strong);
  }
  /* #1406: a shut timing window (end step, wrong phase, a cant_cast
     clause) greys the button instead of hiding it, so the reason is
     still readable on hover. */
  /* ADR 0105: the server's move list says this one goes through right
     now, mana included. */
  .act.impulse.ready:not(:disabled) {
    border-color: var(--ready);
    color: var(--ready);
    background: var(--ready-soft);
  }
  .act:disabled {
    opacity: 0.45;
    cursor: not-allowed;
    filter: grayscale(0.4);
  }
  /* The price tag, same shape as ExileStrip's — top-right corner of
     the cell, which is already position: relative. */
  .cost-tag {
    position: absolute;
    top: -4px;
    right: 4px;
    z-index: 2;
    display: inline-flex;
    align-items: center;
    gap: 1px;
    padding: 2px 3px;
    border-radius: 999px;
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
  /* The back-face name on a "cast it transformed" grant. Rendered
     inside the pill rather than under it so the button stays one
     hit target, and truncated rather than wrapped so a long name
     cannot reflow the grid. */
  .granted-face {
    margin-left: 4px;
    text-transform: none;
    letter-spacing: 0;
    font-weight: 500;
    opacity: 0.85;
    max-width: 10ch;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    display: inline-block;
    vertical-align: bottom;
  }
  /* Moves ride under the hovered / focused card; other cells keep a
     spacer so the grid doesn't reflow. */
  .actions {
    display: flex;
    gap: 4px;
    justify-content: center;
    opacity: 0;
    transition: opacity 120ms var(--ease);
  }
  .cell:hover .actions,
  .cell:focus-within .actions,
  .actions.always {
    opacity: 1;
  }
  .act {
    height: 22px;
    padding: 0 8px;
    border-radius: 999px;
    font-family: var(--font-mono);
    font-size: 9.5px;
    text-transform: uppercase;
    letter-spacing: 0.1em;
    font-weight: 600;
  }
  .act:hover:not(:disabled) {
    color: var(--accent-strong);
    border-color: color-mix(in srgb, var(--accent) 50%, transparent);
  }
</style>
