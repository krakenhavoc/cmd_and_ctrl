<script lang="ts">
  // Board is the table-level view. Lays out player panels in
  // quadrants — bottom row upright (self + the player next to you),
  // top row rotated 180° (the player across from you, and optionally
  // the one next to them in a 4-player game). Mounts the floating
  // hover-zoom and stack overlays. Replaces the entire PixiJS table
  // renderer (client/src/lib/table.ts).
  //
  // Quadrant assignment lives in cardTypes.ts:seatPlacements. The
  // grid layout here switches template by opponent count so 2- and
  // 3-player games get full-width panels in the unused rows rather
  // than empty quadrants.
  //
  // Battlefield cards arrive as one unified ZoneView from the server.
  // Board groups them by controller before handing each PlayerPanel
  // its own slice; the panel then sub-buckets by card type for the
  // creatures / lands / right-column rows. Likewise, the shared exile
  // zone is filtered by owner so each panel's EXILE pile shows only
  // the cards that player owns.

  import type { Snippet } from "svelte";
  import type {
    ActionPayload,
    ActionType,
    ActivatedAbilityView,
    KeywordAbilityView,
    AdditionalCostView,
    AltCostPriceView,
    AlternativeCostView,
    AltCostTapPriceView,
    BeholdTypeOption,
    CardView,
    GameView,
    LegalTargetsView,
    ManaAbilityView,
    PlayerView,
    SpliceOfferView,
    StackItemView,
    ZoneView,
  } from "../../protocol";
  import { answeredOnBoard, listFallback } from "../../boardAnsweredChoice";
  import { manaPoolTotal } from "../../manaPool";
  import { boardChoicePick, isBoardPickable, pickOnBoard } from "../../boardChoicePick";
  import {
    OPPONENT_POSITIONS,
    isTeamTable,
    seatIsFlipped,
    seatPlacements,
    type SeatPosition,
  } from "../../cardTypes";
  import { seatTeamColor, teamPlates } from "../../teams";
  import TeamPlate from "./TeamPlate.svelte";
  import { gameFinished } from "../../match";
  import { consideringDelayMs, isResponseWindowFor, responseWindowKey } from "../../considering";
  import { activeSeatIDs, prioritySeatID as prioritySeatOf } from "../../turnSeats";
  import { tableWaitShort } from "../../tableWait";
  import PlayerPanel from "./PlayerPanel.svelte";
  import SeatSummary from "./SeatSummary.svelte";
  import {
    decideReflow,
    decideSeatRendering,
    expansionSettingsFor,
    interactionReason,
    legalDefenderIDs,
    reflowAvatarOrder,
    reflowGrid,
    seatControlsLegalTarget,
    seatHasAttackersOn,
    stackTargetSeatIDs,
    type SeatDecision,
    type SeatSignals,
  } from "../../expansion";
  import { stackTargetMarks, stackTargets } from "../../stackTargetMarks";
  import { createSettleGate } from "../../settleGate";
  import { settings } from "../../settings";
  import { opponentsInARow } from "../../tableLayout";
  import HoverZoomOverlay from "./HoverZoomOverlay.svelte";
  import Icon from "../Icon.svelte";
  // CommanderDamageTooltip was folded into HoverZoomOverlay — the
  // damage readout now lives inside the card preview panel instead
  // of the lower-right corner.
  import StackOverlay from "./StackOverlay.svelte";
  import StackLaneHost from "./StackLaneHost.svelte";
  import StackLinger from "./StackLinger.svelte";
  import TableNews from "./TableNews.svelte";
  import FieldMotion from "./FieldMotion.svelte";
  import CastFlight from "./CastFlight.svelte";
  import StackArrival from "./StackArrival.svelte";
  import { provideLifeCauses } from "../../lifeCause";
  import {
    DEFAULT_STACK_STYLE,
    isStackStyle,
    stackLaneLive,
    type StackLaneStyle,
  } from "../../stackLane";
  import { attentionStrip, pileFallsBack, stripContentBottom } from "../../stackPile";
  import CombatArrows from "./CombatArrows.svelte";
  import CombatStrikes from "./CombatStrikes.svelte";
  import TableEffects from "./TableEffects.svelte";
  import EliminationFx from "./EliminationFx.svelte";
  import ExtortScales from "./ExtortScales.svelte";
  import DiceLayer from "./DiceLayer.svelte";
  import PlanarZone from "./PlanarZone.svelte";
  import StackTargetRings from "./StackTargetRings.svelte";
  import TargetingArrows from "./TargetingArrows.svelte";
  import VotingPanel from "./VotingPanel.svelte";
  import ZoneBrowserModal from "./ZoneBrowserModal.svelte";
  import FinalBoardModal from "./FinalBoardModal.svelte";
  import { closeFinalBoard, finalBoardViewer, hasFinalBoard } from "../../finalBoard";
  import { finalLife } from "../../elimination";
  import { zoneBrowser, closeZoneBrowser, openZoneBrowser } from "../../zoneBrowser";
  import {
    freeCastRequest,
    freeCastLocation,
    mayCastOfferOpen,
    handFreeCastRequest,
    handFreeCastTarget,
    isFreeCastPick,
    outsideCastRequest,
    outsideCastReady,
  } from "../../freeCastRequest";
  import { phasedOutCards } from "../../phasedOut";
  import { canActivateSorcerySpeedAbility } from "../../timing";
  import CardContextMenu from "./CardContextMenu.svelte";
  import { cardMenu, closeCardMenu } from "../../contextMenu";
  import ManaSourcePicker from "./ManaSourcePicker.svelte";
  import { manaSourcePicker, closeManaSourcePicker } from "../../manaSourcePicker";
  import { abilityPopover, closeAbilityPopover } from "../../abilityPopover";
  import {
    bumpBoardExpandLayout,
    initialExpandState,
    liveExpanded,
    parsePx,
    peekOpenDelay,
    placeOverlay,
    reduceExpand,
    setAvatarExpand,
    type ExpandEvent,
    type Span,
  } from "../../boardExpand";
  import { seatSelector } from "../../boardAnchor";
  import { currentDockRequest, dockKeyFor, playsHeld } from "../../dock";
  import {
    judge,
    PLACE_OF,
    placeOf,
    withoutLeftPlayers,
    type Announcement,
    type Places,
  } from "../../pendingAnnouncement";
  import { foreignModalOpen } from "../../modalLayers";
  import { onDestroy, setContext, tick, untrack } from "svelte";
  import { get } from "svelte/store";
  import { provideCombatCues } from "../../combatCues.svelte";
  import { manaColorParams } from "../../manaSource";
  import { activatedAbilityRef, manaAbilityRef } from "../../abilityRef";
  import {
    blightCostLabel,
    findCard,
    locateCard,
    type MenuActivate,
  } from "../../contextMenu.logic";
  import DockRequest from "./DockRequest.svelte";
  import { castAnywayConfirmRequest } from "../../targetingDock";
  import { castAnywayPending, clearCastAnyway } from "../../castAnyway";
  import { payLifeRequest } from "../../payLifeForMana";
  import { clearStackPosition, fetchAutoTapPreview, saveStackPosition } from "../../api";
  import { savedStackPosition } from "../../stackPosition";
  import {
    targeting,
    begin as beginTargeting,
    cancel as cancelTargeting,
    beginChoice as beginTargetingChoice,
    followChoice,
    beginForAbility as beginTargetingForAbility,
    beginForModes as beginTargetingForModes,
    beginSpliceOnly,
    spliceOffersOf,
    spliceCostStepsOf,
    withSplicePick,
    advance,
    allPicks,
    choiceAnswer,
    hasXCost,
    castLocksXAtZero,
    isModal,
    discardCostOf,
    castDiscardCost,
    discardXCount,
    castAdditionalCost,
    assistOf,
    costBranchesOf,
    castSacrificeCosts,
    optionalCostsOf,
    kicksOf,
    optionalCostXFloor,
    castTeamworkOffer,
    castBlightOffer,
    castRevealCost,
    castExilePermanentCost,
    castReturnCost,
    castTapCost,
    castConspireCost,
    castHandExileCost,
    altCostCounterX,
    altCostCountersDefineX,
    altCostPayDefinesX,
    altCostPayX,
    castExileCardsCost,
    exileCostForTargets,
    exileXChoice,
    tapCostFor,
    tapCostLimit,
    tapCostXSlots,
    alternativeCostsOf,
    alternativeCostByKey,
    payLifeXMax,
    xCeilingFor,
    castTargetOverride,
    modesUnderChoices,
    altCostPayCards,
    altCostPayOptions,
    altCostSacrificeClause,
    altCostTapClause,
    applyCastChoices,
    withCastCreatureType,
    castChoicesBase,
    isLegalCardTarget,
    isLegalPlayerTarget,
    isMultiPick,
    lonePick,
    shareTargetScope,
    sharedAfterAnswer,
    sharedPick,
    sharedStillWanted,
    sharedTarget,
    opensTargetPicker,
    togglePick,
    canConfirm,
    setConfirmHandler,
    setPlayerPickHandler,
    needsDivision,
    withDivision,
    distributionOf,
    type CastChoices,
    type CastSourceZone,
    type SpliceCostStep,
    type TargetingState,
    type TargetRef,
  } from "../../targeting";
  import { abilityMaxX, suggestedAbilityX as suggestedAbilityXFor } from "../../abilityX";
  import {
    abilityCostBranches,
    costBranchModeSpec,
    reductionColorModeSpec,
    payableCostBranches,
    withCostBranch,
  } from "../../costBranch";
  import { castPreviewParams } from "../../castPreview";
  import {
    altCostTapRange,
    altCostTapsNothingToAsk,
    castSacrificeRange,
    exilePermanentAutoPick,
    exilePermanentOptions,
    orderSacrificeOptions,
    sacrificeRange,
    sacrificesAll,
  } from "../../sacrificeCost";
  import XCostModal from "./XCostModal.svelte";
  import ManaChosenPlayerModal from "./ManaChosenPlayerModal.svelte";
  import DivideDamageModal from "./DivideDamageModal.svelte";
  import { divideText } from "../../divideUnit";
  import DivideKeywordsModal from "./DivideKeywordsModal.svelte";
  import SacrificeCostModal from "./SacrificeCostModal.svelte";
  import CrewCostModal from "./CrewCostModal.svelte";
  import CounterCostModal from "./CounterCostModal.svelte";
  import { chargedCost } from "../../castStrip";
  import {
    autoCounterChoice,
    counterChoices,
    counterCostNeedsPrompt,
    additionalCostAsksCounters,
    counterPaymentParams,
    hasCounterCost,
    type CounterChoice,
    type CounterPayment,
  } from "../../counterCost";
  import AltCostPaymentModal from "./AltCostPaymentModal.svelte";
  import ModePickerModal from "./ModePickerModal.svelte";
  import DiscardCostModal from "./DiscardCostModal.svelte";
  import CostConfirmModal from "./CostConfirmModal.svelte";
  import {
    manaAbilityNeedsPrompt,
    chosenPlayerOptions,
    manaChosenPlayerPayment,
    manaColorsForChosenPlayer,
    manaXPayment,
    manaTapNeedsPicker,
    manaCostBranchPayment,
    manaExilePermanentPayment,
    manaTapPayment,
  } from "../../manaAbilityCost";
  import {
    exileCostNote,
    exileCostOptionCards,
    exileCostVerb,
    exileCostWhere,
  } from "../../exileCost";
  import { discardedManaValue } from "../../discardCostX";
  import { exiledTotalManaValue } from "../../exileTotalX";
  import {
    costConfirmLines,
    costConfirmNote,
    needsCostConfirm,
    randomDiscardPool,
    topCostNote,
  } from "../../libraryCost";
  import AlternativeCostModal from "./AlternativeCostModal.svelte";
  import FacePickerModal from "./FacePickerModal.svelte";
  import PermissionTypeModal from "./PermissionTypeModal.svelte";
  import BeholdTypeModal from "./BeholdTypeModal.svelte";
  import { needsPermissionTypePicker } from "../../permissionTypes";
  import { cardAsFace, cardAsFused, faceOptions, needsFacePicker } from "../../faces";
  import { unlockParams, unlockRequest } from "../../roomDoors";
  import { specialActionNeedsX, withX, type SpecialActionXRow } from "../../specialActionX";
  import {
    revealOptionCards,
    specialActionNeedsReveal,
    withReveal,
    type SpecialActionRevealRow,
  } from "../../specialActionReveal";
  import {
    attachOptionIDs,
    pickCards,
    specialActionNeedsAttach,
    specialActionNeedsSacrifice,
    type SpecialActionMorphRow,
    withAttach,
    withSacrifice,
  } from "../../specialActionSacrificeAttach";
  import {
    handCards,
    specialActionNeedsCopy,
    specialActionNeedsDiscard,
    specialActionNeedsReturn,
    type SpecialActionCostRow,
    withCopy,
    withDiscard,
    withReturn,
  } from "../../specialActionMorphCosts";
  import TapCostModal from "./TapCostModal.svelte";
  import DelveCostModal from "./DelveCostModal.svelte";
  import { delveOptionIDs, hasDelveChoice } from "../../delve";
  import LoyaltyPayModal from "./LoyaltyPayModal.svelte";
  import { hasLoyaltyChoice, loyaltyWalkers } from "../../loyaltyPay";
  import type { LoyaltyPaymentChoice } from "../../targeting";
  import { shouldAskAbilityWaterbend, waterbendLimit } from "../../waterbend";
  import PhyrexianCostModal from "./PhyrexianCostModal.svelte";
  import { NO_LEGAL_ACTIONS, type LegalActions } from "../../legalActions";
  import { L } from "../../labels";
  import {
    onlyGrantedSymbols,
    phyrexianGrantedForAbility,
    phyrexianGrantedForCast,
    phyrexianSymbolsForAbility,
    phyrexianSymbolsForCast,
    shouldAskPhyrexianLife,
    suggestPhyrexianLife,
  } from "../../phyrexianLife";

  type ActionSender = (type: ActionType, params?: ActionPayload["params"], player?: string) => void;

  interface Props {
    view: GameView;
    viewerID: string | null;
    isAdmin: boolean;
    sendAction: ActionSender;
    combatMode: "idle" | "attack" | "block";
    selectedCombatCardID: string | null;
    // #3266: the attackers the viewer has staged, drawn as attacking.
    stagedAttackers?: ReadonlySet<string>;
    // #4327: the same staged attackers with their targets, for the
    // dashed lines CombatArrows draws before the declaration.
    stagedAttacks?: readonly { attacker: string; target: string }[];
    onSelectCombatCard: (cardID: string) => void;
    onDeclareAttack: (targetPlayerID: string) => void;
    onDeclareBlock: (attackerCardID: string) => void;
    // #1724: a token group's "Attack <seat> with N" — forwarded to the
    // viewer's own PlayerPanel. See PlayerPanel's prop of the same name.
    onDeclareAttackers?: (attackerIDs: string[], defenderSeatID: string) => void;
    // #4423: a group's picked members taken back out of the staged attack.
    onUnstageAttackers?: (attackerIDs: string[]) => void;
    // #519: connectionBanner.ts's actionsDisabled(status), computed by
    // Game.svelte and handed down rather than recomputed here — Board
    // has no socket of its own to ask. Dims the table and turns every
    // card affordance into a no-op instead of a click that silently
    // goes nowhere while the connection is down.
    disabled?: boolean;
    // #9498: called when the player finishes something while `disabled`, to
    // say that it was not sent. What they had open stays open.
    onNotSent?: () => void;
    // ADR 0111 §4: Game.svelte has mounted the action dock over the
    // board's bottom-right corner, so the viewer's own panel keeps that
    // corner clear. See PlayerPanel's prop of the same name.
    docked?: boolean;
    // ADR 0076 §2.3 (amended 2026-10-02): the tutorial's coach card sits
    // over the board's bottom-left corner, so the viewer's own panel keeps
    // that corner clear too. See PlayerPanel's prop of the same name.
    coached?: boolean;
    // Game.svelte's live prompts (targeting, combat hint, mulligan
    // roll-call, toasts, game end) render inside the attention strip
    // under the stack card so every "look here" surface shares one
    // anchor over the table.
    attention?: Snippet;
    // #187 / ADR 0053: changes whenever the combat damage beats should
    // prime again instead of cueing what they missed (reconnect, replay
    // toggle). Primes the board's combat damage clock (ADR 0134 §1), and
    // is passed straight to the dice layer and the linger.
    beatsPrimeKey?: string;
    // ADR 0105 (#1789): the frame's legal-action lookup, built once in
    // Game.svelte and already "nothing" while highlights are off or
    // smart autopass is about to pass this frame. Handed to the
    // viewer's own panel and the zone browser for their ready rings,
    // and to the card menu for its ready rows.
    legal?: LegalActions;
    // ADR 0105 sub-PR 3: the frame's FULL lookup, which neither the
    // highlight setting nor autopass touches. Only the ability
    // popover's sorcery-speed gate reads it.
    legalGate?: LegalActions;
  }

  const NO_STAGED: ReadonlySet<string> = new Set();
  const NO_STAGED_ATTACKS: readonly { attacker: string; target: string }[] = [];

  const {
    view,
    viewerID,
    isAdmin,
    sendAction,
    combatMode,
    selectedCombatCardID,
    stagedAttackers = NO_STAGED,
    stagedAttacks = NO_STAGED_ATTACKS,
    onSelectCombatCard,
    onDeclareAttack,
    onDeclareBlock,
    onDeclareAttackers,
    onUnstageAttackers,
    disabled = false,
    onNotSent,
    docked = false,
    coached = false,
    attention,
    beatsPrimeKey,
    legal = NO_LEGAL_ACTIONS,
    legalGate = NO_LEGAL_ACTIONS,
  }: Props = $props();

  // #9498: every confirm in the chains below asks this before it closes its
  // prompt. While the table is not live the prompt stays, picks and all, with
  // the usual "not sent" message, and the player presses again once it is.
  function tableNotLive(): boolean {
    if (disabled) onNotSent?.();
    return disabled;
  }

  // #519: every action this component initiates funnels through here
  // rather than through `sendAction` directly, so a card, an ability
  // row or a context-menu entry stops being clickable the instant the
  // socket goes down — instead of dispatching into a queue nothing is
  // reading. The refusal is said, not swallowed (#9498).
  const guardedSendAction: ActionSender = (type, params, player) => {
    if (tableNotLive()) return;
    // #5249 (CR 107.3d): a special action whose cost has an {X} asks
    // for X first, whichever menu sent it; the picker's confirm sends
    // the payload with x_value.
    if (type === "special_action") {
      // Not the cast or activation this card's place was last noted for.
      announced = null;
      const needsX = specialActionNeedsX(view, params);
      if (needsX) {
        xSpecialPrompt = { ...needsX, params, player };
        return;
      }
      // #6249 (CR 702.37e): a morph cost of "reveal a <colour> card in
      // your hand" names the card revealed. The only card is taken; two
      // or more ask.
      const needsReveal = specialActionNeedsReveal(view, params);
      if (needsReveal) {
        const opts = needsReveal.row.reveal_options ?? [];
        if (opts.length === 1) {
          sendAction(type, withReveal(params, opts[0]), player);
          return;
        }
        revealSpecialPrompt = { ...needsReveal, params, player };
        return;
      }
      // S82 (Gift of Doom): a morph cost of "sacrifice another creature"
      // names the creature (CR 702.37e), then "you may attach it to a
      // creature" names the host or none (CR 708.11).
      const needsSacrifice = specialActionNeedsSacrifice(view, params);
      if (needsSacrifice) {
        morphSpecialPrompt = { ...needsSacrifice, params, player, stage: "sacrifice" };
        return;
      }
      const needsAttach = specialActionNeedsAttach(view, params);
      if (needsAttach) {
        morphSpecialPrompt = { ...needsAttach, params, player, stage: "attach" };
        return;
      }
      // S82: Gathan Raiders' "Morph—Discard a card" names the card, Fathom
      // Seer's "Morph—Return two Islands" names the Islands (CR 702.37e),
      // and Vesuvan Shapeshifter's "you may choose another creature" names
      // the creature it copies or none (CR 708.11).
      const needsDiscard = specialActionNeedsDiscard(view, params);
      if (needsDiscard) {
        morphCostPrompt = { ...needsDiscard, params, player, stage: "discard" };
        return;
      }
      const needsReturn = specialActionNeedsReturn(view, params);
      if (needsReturn) {
        morphCostPrompt = { ...needsReturn, params, player, stage: "return" };
        return;
      }
      const needsCopy = specialActionNeedsCopy(view, params);
      if (needsCopy) {
        morphCostPrompt = { ...needsCopy, params, player, stage: "copy" };
        return;
      }
    }
    sendAction(type, params, player);
  };

  // S82: a turn face up waiting on its discard, its returned Islands, or the
  // creature it becomes a copy of.
  let morphCostPrompt = $state<
    | (SpecialActionCostRow & {
        params: ActionPayload["params"];
        player?: string;
        stage: "discard" | "return" | "copy";
      })
    | null
  >(null);
  // #5594: the cards an activation's counter cost can name — the
  // battlefield, and the exile zone for Rift Elemental's "or suspended
  // card you own" — so the picker names an option by its card.
  const counterCostBoard = $derived([...view.battlefield.cards, ...(view.exile?.cards ?? [])]);
  const morphCostOptions = $derived(
    morphCostPrompt?.stage === "return"
      ? pickCards(view, morphCostPrompt.row.return_options ?? [])
      : morphCostPrompt?.stage === "copy"
        ? pickCards(view, morphCostPrompt.row.copy_options ?? [])
        : [],
  );
  const morphDiscardOptions = $derived(
    morphCostPrompt?.stage === "discard"
      ? handCards(view, viewerID, morphCostPrompt.row.discard_options ?? [])
      : [],
  );
  function confirmMorphCost(ids: string[]): void {
    if (tableNotLive()) return;
    const p = morphCostPrompt;
    morphCostPrompt = null;
    if (!p) return;
    if (p.stage === "discard") {
      if (ids.length !== 1) return;
      guardedSendAction("special_action", withDiscard(p.params, ids[0]), p.player);
      return;
    }
    if (p.stage === "return") {
      if (ids.length !== (p.row.return_count ?? 0)) return;
      guardedSendAction("special_action", withReturn(p.params, ids), p.player);
      return;
    }
    guardedSendAction("special_action", withCopy(p.params, ids[0] ?? null), p.player);
  }

  // S82: Gift of Doom's turn face up, waiting on its sacrifice, then on
  // where it is attached.
  let morphSpecialPrompt = $state<
    | (SpecialActionMorphRow & {
        params: ActionPayload["params"];
        player?: string;
        stage: "sacrifice" | "attach";
      })
    | null
  >(null);
  const morphSpecialOptions = $derived(
    morphSpecialPrompt
      ? pickCards(
          view,
          morphSpecialPrompt.stage === "sacrifice"
            ? (morphSpecialPrompt.row.sacrifice_options ?? [])
            : attachOptionIDs(morphSpecialPrompt.row, morphSpecialPrompt.params),
        )
      : [],
  );
  function confirmSpecialMorph(ids: string[]): void {
    if (tableNotLive()) return;
    const p = morphSpecialPrompt;
    morphSpecialPrompt = null;
    if (!p) return;
    if (p.stage === "sacrifice") {
      if (ids.length !== 1) return;
      guardedSendAction("special_action", withSacrifice(p.params, ids[0]), p.player);
      return;
    }
    sendAction("special_action", withAttach(p.params, ids[0] ?? null), p.player);
  }

  // #6249: the turn-face-up waiting on the card it reveals.
  let revealSpecialPrompt = $state<
    (SpecialActionRevealRow & { params: ActionPayload["params"]; player?: string }) | null
  >(null);
  const revealSpecialOptions = $derived(
    revealSpecialPrompt ? revealOptionCards(view, viewerID, revealSpecialPrompt.row) : [],
  );
  function confirmSpecialReveal(ids: string[]): void {
    if (tableNotLive()) return;
    const p = revealSpecialPrompt;
    revealSpecialPrompt = null;
    if (!p || ids.length !== 1) return;
    sendAction("special_action", withReveal(p.params, ids[0]), p.player);
  }

  // #5249: the special action waiting on its X, and what it will send.
  let xSpecialPrompt = $state<
    (SpecialActionXRow & { params: ActionPayload["params"]; player?: string }) | null
  >(null);
  function confirmSpecialX(x: number): void {
    if (tableNotLive()) return;
    const p = xSpecialPrompt;
    xSpecialPrompt = null;
    if (!p) return;
    sendAction("special_action", withX(p.params, x), p.player);
  }

  // ADR 0134 §1: one combat damage clock for the whole board. The arrows'
  // beat cues and the strike layer's lunges both listen to it, and every
  // Card reads its striking set (through the context) to hide while its
  // copy flies. A prime-key change (reconnect, replay toggle) primes the
  // next frame; declared before the frame effect so a key and a view
  // that change together prime that same frame.
  const combatCues = provideCombatCues();
  onDestroy(() => combatCues.dispose());

  // #3379: each avatar's life popup names what moved the total, from
  // this frame's log and the cards this viewer can see.
  provideLifeCauses(() => view);
  // #4912: the final board viewer closes when its seat no longer has a
  // final board (an undo of the elimination), and when the page leaves
  // the table, so it never reopens on its own.
  $effect(() => {
    const open = $finalBoardViewer;
    if (open && !hasFinalBoard(view.seats.find((s) => s.id === open.seatID))) closeFinalBoard();
  });
  onDestroy(closeFinalBoard);
  $effect(() => {
    void beatsPrimeKey;
    untrack(() => combatCues.requestReprime());
  });
  $effect(() => {
    const log = view.log;
    untrack(() => combatCues.frame(log, get(settings)));
  });

  // Spectators have no perspective — there's no "self" seat to anchor
  // the around-the-table rotation. Use a uniform grid for them with
  // every panel upright and equally sized; quadrant placements only
  // apply when there's a viewer at the table.
  const isSpectator = $derived(viewerID === null);

  const placements = $derived(isSpectator ? null : seatPlacements(view.seats, viewerID));
  const opponentCount = $derived(
    placements ? OPPONENT_POSITIONS.filter((p) => placements[p]).length : 0,
  );
  // #9950: a team sits together (CR 810.3). At a team table the board
  // keeps the quadrant arrangement whatever the layout setting says: your
  // teammates in the bottom row beside you, the opposing team across the
  // top (seatPlacements), each team under its plate.
  const teamTable = $derived(!isSpectator && isTeamTable(view.seats, viewerID));
  const plates = $derived(
    teamTable ? teamPlates(view.seats, view.teams, viewerID, view.turn.active_team) : [],
  );
  // Whether a slot's panel is drawn across the table. A team table is
  // always on the quadrant templates, so its top row is the one flipped.
  function flippedAt(pos: SeatPosition): boolean {
    return seatIsFlipped(
      pos,
      opponentCount,
      !teamTable && opponentsInARow($settings.display.tableLayout),
    );
  }

  // Group battlefield cards by controller so each panel only sees
  // its own slice. Done once per snapshot.
  const cardsByController = $derived.by(() => {
    const out = new Map<string, CardView[]>();
    for (const c of view.battlefield.cards) {
      const list = out.get(c.controller);
      if (list) list.push(c);
      else out.set(c.controller, [c]);
    }
    // #1199 / CR 702.26, ADR 0084. A phased-out permanent arrives in
    // its own zone and is absent from `battlefield`, which is what
    // makes every rules question the client asks the board come out
    // right. This is the ONE place that puts it back, at the END of
    // its controller's row: the player has to be able to see that
    // their four permanents are coming back rather than gone, and no
    // other surface says so. Card.svelte dims it, badges it PHASED
    // and withholds the click.
    for (const c of phasedOutCards(view)) {
      const list = out.get(c.controller);
      if (list) list.push(c);
      else out.set(c.controller, [c]);
    }
    return out;
  });

  function exileForOwner(ownerID: string): ZoneView {
    const cards = view.exile.cards.filter((c) => c.owner === ownerID);
    return { kind: "exile", owner: ownerID, count: cards.length, cards };
  }

  // The cost the X and Phyrexian sheets quote in their heading for a cast:
  // the server's price where it sent one, so a commander's tax is in it
  // (CR 903.8), and otherwise the claimed alternative cost or the printed
  // one.
  function castCostLabel(card: CardView | null | undefined, altCost?: string): string | undefined {
    if (!card) return undefined;
    return chargedCost(
      card,
      altCost,
      alternativeCostByKey(card, altCost)?.mana_cost ?? card.mana_cost,
    );
  }

  // S20 sub-PR 3: a starting suggestion for the X prompt — floating
  // mana plus untapped permanents the viewer controls that produce
  // mana (basic lands + anything with a mana ability), minus one. Rough
  // by design, and shown only until the preview answers: #7578, the
  // picker then opens at the server's `x_best`, which reads the cost.
  const suggestedX = $derived.by(() => {
    if (!viewerID) return 0;
    const me = view.seats.find((s) => s.id === viewerID);
    const floating = manaPoolTotal(me?.mana_pool);
    let sources = 0;
    for (const c of view.battlefield.cards) {
      if (c.controller !== viewerID || c.tapped) continue;
      const t = (c.type_line ?? "").toLowerCase();
      if (t.includes("land") || (c.mana_abilities?.length ?? 0) > 0) sources++;
    }
    return Math.max(0, floating + sources - 1);
  });

  // #8887: the cast the X picker is open for, as the frame has it now. A
  // life payment while it is open (Mana Confluence tapped for the spell)
  // lowers what "pay X life" may ask for, and the server restamps that on
  // the live card, not on the one the click handed over.
  const xPromptLifeMax = $derived.by(() => {
    if (!xPromptCard) return undefined;
    const live = findCard(view, xPromptCard.instance_id);
    const face = xPromptChoices.face;
    const now = live && face !== undefined ? cardAsFace(live, face) : live;
    return payLifeXMax(now ?? xPromptCard);
  });

  // The ability picker's opening guess. Same mana estimate, divided
  // by the number of {X} slots — Treasure Vault's "{X}{X}" buys half
  // the X the same mana buys a one-slot cost — and never below the
  // printed floor, which the modal also enforces.
  const suggestedAbilityX = $derived.by(() =>
    xAbilityPrompt
      ? suggestedAbilityXFor(xAbilityPrompt.ability, suggestedX, viewerEnergy, xAbilityLoyalty)
      : 0,
  );

  // #1944: the loyalty on the permanent whose −X the prompt is for, the
  // ceiling on that X (CR 606.6). Read off the live battlefield so a
  // counter that moves while the prompt is open moves the ceiling.
  const xAbilityLoyalty = $derived.by(() => {
    const id = xAbilityPrompt?.card.instance_id;
    const live = id ? view.battlefield.cards.find((c) => c.instance_id === id) : undefined;
    return live?.counters?.loyalty ?? xAbilityPrompt?.card.counters?.loyalty ?? 0;
  });

  // ADR 0129 §8: the viewer's energy, the ceiling on a "Pay X {E}"
  // ability's X (CR 118.3).
  const viewerEnergy = $derived(view.seats.find((s) => s.id === viewerID)?.counters?.energy ?? 0);

  // #916: the viewer's life total, which is CR 119.4's cap on a
  // Phyrexian life payment. Read off the live snapshot so a life loss
  // while a prompt is open shrinks its ceiling.
  const viewerLife = $derived(view.seats.find((s) => s.id === viewerID)?.life ?? 0);

  // The seats taking the turn: both teammates on a shared team turn (#9322).
  const turnSeatIDs = $derived(activeSeatIDs(view));
  // #8974: nobody has priority once the game is finished, though the view
  // keeps its last holder; a bot would read "thinking…" for good.
  const prioritySeatID = $derived(gameFinished(view) ? null : prioritySeatOf(view));
  const monarchID = $derived(view.monarch ?? null);
  const initiativeID = $derived(view.initiative ?? null);

  // ---- "considering a response…" chip (#1307) -----------------------
  //
  // See considering.ts's header for the rationale: the chip has to be
  // derived from public state and elapsed time ALONE, so a real hold,
  // a timed bluff, a manual bluff and someone away from the keyboard
  // all read the same way to every other seat. Board owns the timer
  // because it's the one place that sees every seat and mounts every
  // panel; the pure predicate stays in considering.ts so it's testable
  // without a component.
  //
  // The delay is consideringDelayMs: 800 ms, which an automatic pass
  // always beats, or in a stack window the largest stack hold plus
  // 800 ms, because an automatic pass there now waits for the holder's
  // hold (ADR 0119 §2).
  let consideringSeatID = $state<string | null>(null);
  let consideringTimer: ReturnType<typeof setTimeout> | null = null;
  // Plain (non-reactive) watermark: `view` is a brand-new object on
  // every snapshot, so an effect that merely reads it re-runs on every
  // broadcast — a life total changing included. Comparing against the
  // last key this effect actually acted on is what turns that into
  // "only when the response window itself changed".
  let lastConsideringKey = "";

  $effect(() => {
    const key = responseWindowKey(view);
    if (key === lastConsideringKey) return;
    lastConsideringKey = key;

    consideringSeatID = null;
    if (consideringTimer !== null) {
      clearTimeout(consideringTimer);
      consideringTimer = null;
    }

    const holderIdx = view.turn?.priority_holder ?? -1;
    const holder = holderIdx >= 0 ? (view.seats[holderIdx] ?? null) : null;
    // Never the viewer's own seat (nothing to signal to yourself),
    // never a bot (which already has its own thinking chip), never an
    // eliminated seat.
    if (!holder || holder.id === viewerID || holder.is_bot === true || holder.eliminated) {
      return;
    }

    const delay = consideringDelayMs(view);
    consideringTimer = setTimeout(() => {
      consideringTimer = null;
      // Re-read fresh rather than trust the closure: the window this
      // timer was scheduled for might have already moved on to the
      // next one (which would have reset lastConsideringKey and
      // cleared this very timer) — this check is the belt to that
      // brace for a timer that somehow still fires anyway.
      if (responseWindowKey(view) !== key) return;
      if (!isResponseWindowFor(view, holderIdx)) return;
      consideringSeatID = holder.id;
    }, delay);
  });

  // Teardown-only: clears an in-flight timer on unmount (leaving the
  // game, switching tables). Kept dependency-free so it doesn't fire
  // on every snapshot the way the effect above deliberately does.
  $effect(() => {
    return () => {
      if (consideringTimer !== null) clearTimeout(consideringTimer);
    };
  });

  // #1438: the mana picker's store is module-scoped, and since ADR 0117
  // so is the open ability popover, so leaving the table must not leave
  // either waiting for the next one.
  $effect(() => {
    return () => {
      closeManaSourcePicker();
      closeAbilityPopover();
    };
  });

  function handleTapToggle(card: CardView): void {
    guardedSendAction(card.tapped ? "untap" : "tap", { instance_id: card.instance_id });
  }

  // The cast flow is a chain of announce-time prompts, each handing
  // the accumulated CastChoices to the next: alternative cost →
  // discard cost → sacrifice cost → X → modes → targeting → fire.
  // Every stage stashes the choices alongside its own prompt card,
  // because a Svelte modal's confirm arrives on a later tick.
  //
  // Ordering note (S22): the alternative cost goes FIRST, and unlike
  // the rest of the order that is not a UI preference. Overload and
  // cleave rewrite the target clause, so the choice decides what the
  // targeting prompt is even allowed to offer — asking afterwards
  // would mean re-opening it.

  // S20 sub-PR 3: an {X} spell asks for X. The modal's confirm
  // continues into targeting / cast with the chosen value.
  let xPromptCard = $state<CardView | null>(null);
  // $state because the X picker's cost preview reads it: the
  // announcement so far (source zone, alternative cost, optional
  // costs, face) is what the preview prices against (#696), so the
  // template has to see it change when the prompt opens.
  let xPromptChoices = $state<CastChoices>({});
  function confirmX(x: number): void {
    if (tableNotLive()) return;
    const card = xPromptCard;
    const choices = xPromptChoices;
    xPromptCard = null;
    xPromptChoices = {};
    if (!card) return;
    afterXCost(card, { ...choices, xValue: x });
  }

  // S22: a card that offers a cost paid INSTEAD of its mana cost
  // ("Overload {6}{U}", "Evoke {3}{U}", "Cleave {1}{U}{U}") asks
  // which one before anything else. Declining is a first-class
  // answer — the picker always offers the printed cost — and is what
  // the vast majority of casts of these cards will be.
  let altCostPromptCard = $state<CardView | null>(null);
  let altCostPromptChoices = $state.raw<CastChoices>({});
  // ADR 0150 §5: a forced cast pays no mana, so the modal offers no
  // Assist row for one.
  let altCostPromptForceCast = $state(false);
  // #3270: the offer the picker opens on, set when a free cast the player
  // just picked has a question of its own before the cost.
  let altCostPromptPrefer = $state<string | undefined>(undefined);
  function confirmAltCost(
    key: string | undefined,
    optional: number[],
    giftOpponent?: string,
    costBranch?: number,
    assistPlayer?: string,
    splices?: string[],
    spliceOpponents?: Record<string, string>,
    // #6256: the opponent an "have an opponent gain N life" offer gives
    // the life to, last so the arguments before it keep their places.
    altCostOpponent?: string,
  ): void {
    if (tableNotLive()) return;
    const card = altCostPromptCard;
    const choices = altCostPromptChoices;
    altCostPromptCard = null;
    altCostPromptChoices = {};
    altCostPromptPrefer = undefined;
    if (!card) return;
    // ADR 0073 (#664): one prompt answers both halves of CR 601.2b —
    // the cost paid INSTEAD of the mana cost, and the costs paid ON
    // TOP of whichever that turns out to be. They compose, so neither
    // branch of `key` drops the other.
    let next: CastChoices = key === undefined ? choices : { ...choices, altCost: key };
    if (optional.length > 0)
      next = { ...next, optionalCosts: optional, kicks: kicksOf(card, optional) };
    // #1267: the gift's opponent is part of the same announcement; the
    // modal only hands one back when the gift toggle is on.
    if (giftOpponent !== undefined) next = { ...next, giftOpponent };
    // #6256: the opponent an "have an opponent gain N life" offer gives
    // the life to, part of the same announcement (CR 601.2b).
    if (altCostOpponent !== undefined) next = { ...next, altCostOpponent };
    // ADR 0100: the either/or branch is announced in the same step
    // (CR 601.2b); the branch's own picker opens next in the chain.
    if (costBranch !== undefined) next = { ...next, costBranch };
    // ADR 0150 §5: the helper asked, if any; the cast rides it as
    // `assist_player` and waits for their answer.
    if (assistPlayer !== undefined) next = { ...next, assistPlayer };
    // ADR 0202: the cards spliced onto it, in the order ticked; their
    // clauses join the target walk after the spell's own.
    if (splices !== undefined && splices.length > 0) {
      next = {
        ...next,
        splices,
        // #4055: the opponent a ticked "An opponent gains N life" cost
        // gives its life to is named in the same step; the object picks
        // of the other costs are asked one at a time next.
        splicePayments: splices.map((id) =>
          spliceOpponents?.[id] !== undefined ? { opponent: spliceOpponents[id] } : {},
        ),
      };
    }
    askSplicePayments(card, next, 0);
  }

  // #4055 (ADR 0202's 2026-10-19 amendment, CR 702.47a): a ticked splice
  // card whose cost is not mana asks which objects pay it, one pick at a
  // time and one card at a time, in the order the cards were ticked — the
  // order `splice_payments` is read in. The pickers are the ones the
  // additional costs open (sacrifice, tap, return, graveyard exile) over
  // the options the server filtered; the chain then continues into the
  // alternative cost's own picks.
  let splicePrompt = $state<{
    card: CardView;
    choices: CastChoices;
    index: number;
    offer: SpliceOfferView;
    step: SpliceCostStep;
  } | null>(null);
  const splicePickOptions = $derived.by(() => {
    const p = splicePrompt;
    if (!p) return [];
    if (p.step.kind === "exile") {
      const me = view.seats.find((s) => s.id === viewerID);
      const ids = new Set(p.step.options);
      return (me?.graveyard.cards ?? []).filter((c) => ids.has(c.instance_id));
    }
    return orderSacrificeOptions(view.battlefield.cards, p.step.options);
  });

  function askSplicePayments(card: CardView, choices: CastChoices, from: number): void {
    const splices = choices.splices ?? [];
    const offers = spliceOffersOf(card);
    for (let k = from; k < splices.length; k++) {
      const offer = offers.find((o) => o.card_id === splices[k]);
      if (!offer) continue;
      const pay = choices.splicePayments?.[k] ?? {};
      const answered = (kind: SpliceCostStep["kind"]): boolean =>
        (kind === "sacrifice" && pay.sacrificeIDs !== undefined) ||
        (kind === "exile" && pay.exileIDs !== undefined) ||
        (kind === "tap" && pay.tapIDs !== undefined) ||
        (kind === "return" && pay.returnIDs !== undefined);
      const step = spliceCostStepsOf(offer).find((s) => !answered(s.kind));
      if (!step) continue;
      // Exactly the cards the clause demands: nothing to ask, as for an
      // exile-cards additional cost.
      if (step.kind === "exile" && step.options.length === step.count) {
        askSplicePayments(
          card,
          {
            ...choices,
            splicePayments: withSplicePick(choices.splicePayments, k, step.kind, step.options),
          },
          k,
        );
        return;
      }
      splicePrompt = { card, choices, index: k, offer, step };
      return;
    }
    afterAltCost(card, choices);
  }

  function confirmSplicePick(ids: string[]): void {
    if (tableNotLive()) return;
    const p = splicePrompt;
    splicePrompt = null;
    if (!p) return;
    askSplicePayments(
      p.card,
      {
        ...p.choices,
        splicePayments: withSplicePick(p.choices.splicePayments, p.index, p.step.kind, ids),
      },
      p.index,
    );
  }

  // S21 sub-PR 5: a spell with an additional cost ("As an
  // additional cost to cast this spell, discard a card") asks for
  // the payment first. The picked IDs thread through the rest of
  // the cast flow the way xValue does and ride cast_spell as
  // discard_ids; the server validates them at announce and pays
  // them once the spell is on the stack.
  let discardPromptCard = $state<CardView | null>(null);
  let discardPromptChoices: CastChoices = {};
  // ADR 0100: the additional cost this cast pays, settled when the
  // prompt opens — the chosen either/or branch, or the card's own.
  let discardPromptCost = $state<AdditionalCostView | undefined>(undefined);
  // #6145: "discard X cards" — the count is the X announced before the
  // picker opened, and the picker hands back to afterXCost.
  let discardPromptNeed = $state<number | undefined>(undefined);
  let discardPromptAfterX = false;

  // Everything in the caster's hand except the spell itself — CR
  // 601.2a puts it on the stack before costs are paid, so it can't
  // pay for itself.
  const discardCostOptions = $derived.by(() => {
    const card = discardPromptCard;
    if (!card || !viewerID) return [];
    const me = view.seats.find((s) => s.id === viewerID);
    // #5457: a narrowed clause ("discard a land card") offers only the
    // cards the server listed for it.
    const only = discardPromptCost?.discard_options?.cards;
    return (me?.hand.cards ?? []).filter(
      (c) => c.instance_id !== card.instance_id && (!only || only.includes(c.instance_id)),
    );
  });

  function confirmDiscardCost(ids: string[]): void {
    if (tableNotLive()) return;
    const card = discardPromptCard;
    const choices = discardPromptChoices;
    discardPromptCard = null;
    discardPromptChoices = {};
    if (!card) return;
    // #6145: a "discard X cards" picker opens after the X prompt, so its
    // answer goes back to the step after X.
    if (discardPromptAfterX) {
      discardPromptAfterX = false;
      afterXCost(card, { ...choices, discardIDs: ids });
      return;
    }
    afterDiscardCost(card, { ...choices, discardIDs: ids });
  }

  // S21 sub-PR 6: the sacrifice half of an additional cost ("As an
  // additional cost to cast this spell, sacrifice a creature").
  // Reuses SacrificeCostModal, the same picker the CR 602 activated
  // abilities open. No printed card charges both a discard and a
  // sacrifice, but the two prompts chain rather than exclude each
  // other, so one that did would work.
  let sacrificePromptCard = $state<CardView | null>(null);
  let sacrificePromptChoices: CastChoices = {};

  // #747: in the server's payment order, not board order, so the
  // picker's "Choose for me" takes the top of the list.
  // ADR 0073: WHICH clause this cast is paying is settled when the
  // prompt opens, not re-derived while it is open. The announcement
  // cannot change underneath an open picker — the optional costs were
  // claimed two prompts ago — and stashing it keeps the derived option
  // list depending only on the board, which is the thing that CAN
  // change while the player is choosing.
  let sacrificePromptClause = $state<LegalTargetsView | undefined>(undefined);
  let sacrificePromptLabel = $state("a permanent");
  // Which of the cast's sacrifices the picker is asking for.
  let sacrificePromptStep = $state(0);
  const castSacrificeOptions = $derived.by(() => {
    if (!sacrificePromptCard) return [];
    // A permanent already named for this cast's first sacrifice cannot pay
    // the second. The step is what makes this run again for the same card.
    const named = sacrificePromptStep > 0 ? (sacrificePromptChoices.sacrificeIDs ?? []) : [];
    return orderSacrificeOptions(view.battlefield.cards, sacrificePromptClause?.cards).filter(
      (c) => !named.includes(c.instance_id),
    );
  });
  // ADR 0100 §3: the bounds the cast's picker enforces. A fixed clause is
  // N..N as before; "sacrifice any number of creatures" and "sacrifice X
  // lands" run from zero with no ceiling but the board.
  const castSacrificeBounds = $derived(castSacrificeRange(sacrificePromptClause));

  function confirmSacrificeCost(instanceIDs: string[]): void {
    if (tableNotLive()) return;
    const card = sacrificePromptCard;
    const choices = sacrificePromptChoices;
    const clause = sacrificePromptClause;
    sacrificePromptCard = null;
    sacrificePromptChoices = {};
    if (!card) return;
    askSacrificeCost(
      card,
      withCastSacrifice(choices, clause, instanceIDs),
      sacrificePromptStep + 1,
    );
  }

  // withCastSacrifice records the permanents a cast's sacrifice clause
  // names. ADR 0100 §3: for "sacrifice X …" the number picked IS the
  // announced X (CR 107.3i), so it rides as the x_value and the X prompt
  // never opens — the tap-X rule (ADR 0073 Decision 10).
  function withCastSacrifice(
    choices: CastChoices,
    clause: LegalTargetsView | undefined,
    ids: string[],
  ): CastChoices {
    // #2097: "sacrifice all" sends nothing; the server takes every
    // permanent the clause matches as the spell is cast, so the board
    // as it is then is what goes, not the list the sheet showed.
    // An earlier sacrifice of the same cast keeps its place in the list.
    const out: CastChoices = {
      ...choices,
      sacrificeIDs: [...(choices.sacrificeIDs ?? []), ...(sacrificesAll(clause) ? [] : ids)],
    };
    if (clause?.count_from_x) out.xValue = ids.length;
    return out;
  }

  // #1703: a claimed teamwork offer asks which creatures to tap — the
  // crew picker, since CR 702.194a is crew's sentence on a spell — and
  // a claimed blight asks which one creature takes the counters. Both
  // after the sacrifice step and before X, in the order the server
  // validates the announcement.
  let teamworkPrompt = $state<{ card: CardView; n: number; choices: CastChoices } | null>(null);
  let teamworkPromptOptionIDs = $state<string[]>([]);
  const teamworkOptions = $derived.by(() => {
    const ids = new Set(teamworkPromptOptionIDs);
    return view.battlefield.cards.filter((c) => ids.has(c.instance_id));
  });
  let blightPrompt = $state<{
    card: CardView;
    label: string;
    choices: CastChoices;
  } | null>(null);
  let blightPromptOptionIDs = $state<string[]>([]);
  const blightOptions = $derived.by(() =>
    orderSacrificeOptions(view.battlefield.cards, blightPromptOptionIDs),
  );

  // ADR 0100 amendment 2026-10-07: a chosen reveal / behold branch asks
  // which one card to show — a card in your hand or, to behold, a
  // permanent you control. The same single-pick sheet the blight
  // creature uses, over the server's `reveal_options` (hand first, then
  // permanents), resolved against both zones.
  // #4687: `exile` is the Champions' "behold a Kithkin and exile it", whose
  // pick is exiled, so the sheet's verb is "Exile".
  // #5406: `count` is a behold N's N ("behold two creatures of that type").
  let revealPrompt = $state<{
    card: CardView;
    label: string;
    exile: boolean;
    count: number;
    choices: CastChoices;
  } | null>(null);
  // #5406: a behold that chooses its creature type asks the type first,
  // then the reveal sheet asks for that type's creatures.
  // #6245: the creature type a spell that names one as it is cast
  // chooses, asked before its targets.
  let castTypePrompt = $state<{ card: CardView; choices: CastChoices } | null>(null);
  let beholdTypePrompt = $state<{
    card: CardView;
    types: BeholdTypeOption[];
    count: number;
    choices: CastChoices;
  } | null>(null);
  let revealPromptOptionIDs = $state<string[]>([]);
  const revealOptions = $derived.by(() => {
    const me = view.seats.find((s) => s.id === viewerID);
    return orderSacrificeOptions(
      [...(me?.hand.cards ?? []), ...view.battlefield.cards],
      revealPromptOptionIDs,
    );
  });

  // #3402: "exile a creature you control" as a spell's additional cost
  // (Soul Exchange) — the sacrifice picker with the verb "Exile", over the
  // server's `exile_permanent_options`, the answer sent as
  // `exile_permanent_ids`.
  let exilePrompt = $state<{
    card: CardView;
    label: string;
    count: number;
    choices: CastChoices;
  } | null>(null);
  let exilePromptOptionIDs = $state<string[]>([]);
  const exilePromptOptions = $derived.by(() =>
    orderSacrificeOptions(view.battlefield.cards, exilePromptOptionIDs),
  );

  function confirmExilePermanent(ids: string[]): void {
    if (tableNotLive()) return;
    const p = exilePrompt;
    exilePrompt = null;
    if (!p) return;
    afterSacrificeCost(p.card, { ...p.choices, exilePermanentIDs: ids });
  }

  // #5247: "return a permanent you control to its owner's hand" as a
  // spell's additional cost (Fear of Isolation) — the exile picker one
  // destination over, over the server's `return_options`, the answer sent
  // as `return_ids`.
  let returnPrompt = $state<{
    card: CardView;
    label: string;
    count: number;
    choices: CastChoices;
    // #6122: "return X …" — the number picked is the x_value.
    countFromX?: boolean;
  } | null>(null);
  let returnPromptOptionIDs = $state<string[]>([]);
  const returnPromptOptions = $derived.by(() =>
    orderSacrificeOptions(view.battlefield.cards, returnPromptOptionIDs),
  );

  function confirmReturnPermanent(ids: string[]): void {
    if (tableNotLive()) return;
    const p = returnPrompt;
    returnPrompt = null;
    if (!p) return;
    const next: CastChoices = { ...p.choices, returnIDs: ids };
    if (p.countFromX) next.xValue = ids.length;
    afterSacrificeCost(p.card, next);
  }

  // #3868: "tap an untapped Vampire you control" as a spell's additional
  // cost (New Blood) — the sacrifice picker with the verb "Tap", over the
  // server's `tap_others_options`, the answer sent as `teamwork_ids`.
  // #3961: "tap any number of untapped creatures" (Burn at the Stake) is
  // the same picker with `min` 0 and every option as the ceiling.
  // #5688: conspire's two creatures use it too, answered as
  // `conspire_ids` (`list`), after the spell's own taps so the options
  // leave those out.
  let addTapPrompt = $state<{
    card: CardView;
    label: string;
    count: number;
    min: number;
    choices: CastChoices;
    list: "teamworkIDs" | "conspireIDs";
  } | null>(null);
  let addTapPromptOptionIDs = $state<string[]>([]);
  const addTapPromptOptions = $derived.by(() =>
    orderSacrificeOptions(view.battlefield.cards, addTapPromptOptionIDs),
  );

  function confirmAddTap(ids: string[]): void {
    if (tableNotLive()) return;
    const p = addTapPrompt;
    addTapPrompt = null;
    if (!p) return;
    afterSacrificeCost(p.card, { ...p.choices, [p.list]: ids });
  }

  // #3175: "you may exile any number of blue cards from your hand" (March
  // of Swirling Mist) — the same picker with the verb "Exile", over the
  // server's `exile_from_hand_options`, any number including none. The
  // answer rides as `exile_from_hand_ids`; it comes before the X prompt, so
  // the X picker's price preview already carries the discount.
  let handExilePrompt = $state<{
    card: CardView;
    label: string;
    choices: CastChoices;
  } | null>(null);
  let handExilePromptOptionIDs = $state<string[]>([]);
  const handExilePromptOptions = $derived.by(() => {
    const me = view.seats.find((s) => s.id === viewerID);
    return orderSacrificeOptions(me?.hand.cards ?? [], handExilePromptOptionIDs);
  });

  function confirmHandExile(ids: string[]): void {
    if (tableNotLive()) return;
    const p = handExilePrompt;
    handExilePrompt = null;
    if (!p) return;
    afterSacrificeCost(p.card, { ...p.choices, exileFromHandIDs: ids });
  }

  // #3536: "exile six cards from your graveyard" as a spell's additional
  // cost (Abhorrent Oculus) — the discard picker with the verb "Exile",
  // over the server's `exile_cost_options` resolved out of the graveyard,
  // the answer sent as `exile_ids`. Skipped when the graveyard holds
  // exactly what the clause demands.
  let exileCardsPrompt = $state<{
    card: CardView;
    cost: AdditionalCostView;
    label: string;
    count: number;
    choices: CastChoices;
    // #1948: the X form, asked after the X prompt, continues there.
    afterX?: boolean;
    // #5193: collect evidence N — any number, enough at this mana value.
    manaValueMin?: number;
    // #5240: collect evidence sized by the targets, asked after them; the
    // confirm sends the cast with these picks.
    afterTargets?: { state: TargetingState; targets: TargetRef[] };
  } | null>(null);
  const exileCardsOptions = $derived.by(() => {
    const p = exileCardsPrompt;
    if (!p || !viewerID) return [];
    return exileCostOptionCards(
      view.seats.find((s) => s.id === viewerID),
      p.cost,
    );
  });

  function confirmExileCards(ids: string[]): void {
    if (tableNotLive()) return;
    const p = exileCardsPrompt;
    exileCardsPrompt = null;
    if (!p) return;
    if (p.afterX) {
      afterXCost(p.card, { ...p.choices, exileIDs: ids });
      return;
    }
    if (p.afterTargets) {
      const { state, targets } = p.afterTargets;
      fireTargets({ ...state, choices: { ...p.choices, exileIDs: ids } }, targets);
      return;
    }
    afterSacrificeCost(p.card, { ...p.choices, exileIDs: ids });
  }

  // S9-12: the colour a chosen-colour reduction takes off, asked through
  // the mode picker (one option per colour of the cost).
  let reductionColorPrompt = $state<{ card: CardView; choices: CastChoices } | null>(null);
  const reductionColorCard = $derived(
    reductionColorPrompt
      ? {
          ...reductionColorPrompt.card,
          modes: reductionColorModeSpec(reductionColorPrompt.card.reduction_colors ?? []),
        }
      : null,
  );

  function confirmReductionColor(picked: number[]): void {
    if (tableNotLive()) return;
    const p = reductionColorPrompt;
    reductionColorPrompt = null;
    if (!p) return;
    const color = (p.card.reduction_colors ?? [])[picked[0] ?? -1];
    if (color === undefined) return;
    continueCast(p.card, { ...p.choices, reductionColor: color });
  }

  function confirmCastType(type: string): void {
    if (tableNotLive()) return;
    const p = castTypePrompt;
    castTypePrompt = null;
    if (!p) return;
    continueCast(p.card, { ...p.choices, chosenCreatureType: type });
  }

  function confirmBeholdType(type: string): void {
    if (tableNotLive()) return;
    const p = beholdTypePrompt;
    beholdTypePrompt = null;
    if (!p) return;
    afterSacrificeCost(p.card, { ...p.choices, beholdType: type });
  }

  function confirmReveal(ids: string[]): void {
    if (tableNotLive()) return;
    const p = revealPrompt;
    revealPrompt = null;
    if (!p) return;
    afterSacrificeCost(p.card, { ...p.choices, revealIDs: ids });
  }

  function afterSacrificeCost(card: CardView, choices: CastChoices): void {
    const tw = castTeamworkOffer(card, choices);
    if (tw && choices.teamworkIDs === undefined) {
      teamworkPromptOptionIDs = tw.options;
      teamworkPrompt = { card, n: tw.n, choices };
      return;
    }
    const bl = castBlightOffer(card, choices);
    if (bl && choices.blightIDs === undefined) {
      blightPromptOptionIDs = bl.options;
      blightPrompt = {
        card,
        label:
          bl.n === 0
            ? `a creature you control for ${bl.offer.label ?? "Blight X"} (it gets X -1/-1 counters)`
            : `a creature you control for ${bl.offer.label ?? `Blight ${bl.n}`} (it gets ${bl.n} -1/-1 counter${bl.n === 1 ? "" : "s"})`,
        choices,
      };
      return;
    }
    const rv = castRevealCost(card, choices);
    // #5406: the creature type first, without asking when there is one.
    if (rv?.types && rv.types.length > 0 && choices.beholdType === undefined) {
      if (rv.types.length === 1) {
        afterSacrificeCost(card, { ...choices, beholdType: rv.types[0].type });
        return;
      }
      beholdTypePrompt = { card, types: rv.types, count: rv.count, choices };
      return;
    }
    if (rv && choices.revealIDs === undefined) {
      revealPromptOptionIDs = rv.options;
      revealPrompt = {
        card,
        label: rv.exile
          ? `${rv.label} (one you control or one in your hand)`
          : choices.beholdType !== undefined
            ? `${rv.count} ${choices.beholdType} creatures (choose or reveal)`
            : rv.behold
              ? `${rv.label} (choose or reveal)`
              : rv.label,
        exile: rv.exile,
        count: rv.count,
        choices,
      };
      return;
    }
    const ex = castExilePermanentCost(card, choices);
    if (ex && choices.exilePermanentIDs === undefined) {
      exilePromptOptionIDs = ex.options;
      exilePrompt = { card, label: ex.label, count: ex.count, choices };
      return;
    }
    // #5247: the return pick, after the exile pick. Skipped when the board
    // offers exactly the permanents the clause demands, as the activated
    // return pick is: a modal with one possible answer is worse than none.
    const rt = castReturnCost(card, choices);
    if (rt && choices.returnIDs === undefined && rt.countFromX) {
      // #6122: "return X Swamps you control" — how many is the question,
      // so it asks whenever there is anything to return; with nothing,
      // X is 0.
      if (rt.options.length === 0) {
        afterSacrificeCost(card, { ...choices, returnIDs: [], xValue: 0 });
        return;
      }
      returnPromptOptionIDs = rt.options;
      returnPrompt = { card, label: rt.label, count: 0, choices, countFromX: true };
      return;
    }
    if (rt && choices.returnIDs === undefined) {
      if (rt.options.length <= rt.count) {
        afterSacrificeCost(card, { ...choices, returnIDs: rt.options });
        return;
      }
      returnPromptOptionIDs = rt.options;
      returnPrompt = { card, label: rt.label, count: rt.count, choices };
      return;
    }
    const tc = castTapCost(card, choices);
    if (tc && choices.teamworkIDs === undefined) {
      // #3961: none is the only answer to "any number" with nothing to tap.
      if (tc.min === 0 && tc.options.length === 0) {
        afterSacrificeCost(card, { ...choices, teamworkIDs: [] });
        return;
      }
      addTapPromptOptionIDs = tc.options;
      addTapPrompt = {
        card,
        label: tc.label,
        count: tc.count,
        min: tc.min,
        choices,
        list: "teamworkIDs",
      };
      return;
    }
    // #5688: conspire's creatures, on their own list, after the spell's
    // own taps so one creature is never offered to both.
    const cc = castConspireCost(card, choices);
    if (cc && choices.conspireIDs === undefined) {
      addTapPromptOptionIDs = cc.options;
      addTapPrompt = {
        card,
        label: cc.label,
        count: cc.count,
        min: cc.min,
        choices,
        list: "conspireIDs",
      };
      return;
    }
    const he = castHandExileCost(card, choices);
    if (he && choices.exileFromHandIDs === undefined) {
      // None is the only answer when the hand holds nothing that pays.
      if (he.options.length === 0) {
        afterSacrificeCost(card, { ...choices, exileFromHandIDs: [] });
        return;
      }
      handExilePromptOptionIDs = he.options;
      handExilePrompt = { card, label: he.label, choices };
      return;
    }
    const ec = castExileCardsCost(card, choices);
    // #1948: "exile X cards" is asked after the X prompt (afterXCost),
    // because its count is the X. #5240: a collect evidence X sized by the
    // targets is asked after targeting (fireTargets), because X is theirs.
    if (ec && !ec.fromX && !ec.fromTargets && choices.exileIDs === undefined) {
      if (ec.options.length > ec.count) {
        exileCardsPrompt = {
          card,
          cost: ec.cost,
          label: ec.label,
          count: ec.count,
          choices,
          manaValueMin: ec.manaValueMin,
        };
        return;
      }
      // Exactly what the clause demands: nothing to ask. Re-enter the chain
      // with `exileIDs` set, which falls through to afterCastCosts.
      afterSacrificeCost(card, { ...choices, exileIDs: ec.options });
      return;
    }
    afterCastCosts(card, choices);
  }

  function confirmTeamwork(ids: string[]): void {
    if (tableNotLive()) return;
    const p = teamworkPrompt;
    teamworkPrompt = null;
    if (!p) return;
    afterSacrificeCost(p.card, { ...p.choices, teamworkIDs: ids });
  }

  function confirmBlight(ids: string[]): void {
    if (tableNotLive()) return;
    const p = blightPrompt;
    blightPrompt = null;
    if (!p) return;
    afterSacrificeCost(p.card, { ...p.choices, blightIDs: ids });
  }

  // S22: convoke / waterbend — "you may tap your own untapped
  // permanents to help pay for this". Opens after the X prompt,
  // because a waterbend {X} cost has no size until X is announced,
  // and before targeting, because paying is what makes the spell
  // castable at all. Tapping nothing is always a legal answer.
  let tapPromptCard = $state<CardView | null>(null);
  let tapPromptChoices = $state<CastChoices>({});

  const tapCostOptions = $derived.by(() => {
    const card = tapPromptCard;
    if (!card) return [];
    const ids = new Set(tapCostFor(card, tapPromptChoices)?.options?.cards ?? []);
    // #5688: a creature tapped for conspire can't also be tapped to help pay.
    for (const id of tapPromptChoices.conspireIDs ?? []) ids.delete(id);
    return view.battlefield.cards.filter((c) => ids.has(c.instance_id));
  });

  const tapCostCap = $derived.by(() => {
    const tc = tapPromptCard ? tapCostFor(tapPromptCard, tapPromptChoices) : undefined;
    if (!tc) return 0;
    return tapCostLimit(
      tc,
      tapPromptChoices.xValue,
      tapPromptCard ? tapCostXSlots(tapPromptCard, tapPromptChoices) : 0,
    );
  });

  function confirmTapCost(ids: string[]): void {
    if (tableNotLive()) return;
    const card = tapPromptCard;
    const choices = tapPromptChoices;
    tapPromptCard = null;
    tapPromptChoices = {};
    if (!card) return;
    afterTapCost(card, { ...choices, tapIDs: ids });
  }

  // ADR 0100: delve — "you may exile cards from your graveyard to pay
  // generic mana" (CR 702.66a). Opens after the convoke picker, because
  // the taps change how much generic is left to delve, and before
  // targeting, like the taps. Exiling nothing is always legal. The
  // modal asks the server for the cap; the options are the server's.
  let delvePromptCard = $state<CardView | null>(null);
  let delvePromptChoices = $state<CastChoices>({});

  const delveCostOptions = $derived.by(() => {
    const card = delvePromptCard;
    if (!card || !viewerID) return [];
    const me = view.seats.find((s) => s.id === viewerID);
    const pile = me?.graveyard.cards ?? [];
    const byID = new Map(pile.map((c) => [c.instance_id, c]));
    return delveOptionIDs(card)
      .map((id) => byID.get(id))
      .filter((c): c is CardView => c !== undefined);
  });

  function afterTapCost(card: CardView, choices: CastChoices): void {
    if (hasDelveChoice(card)) {
      delvePromptChoices = choices;
      delvePromptCard = card;
      return;
    }
    afterDelve(card, choices);
  }

  function confirmDelve(ids: string[]): void {
    if (tableNotLive()) return;
    const card = delvePromptCard;
    const choices = delvePromptChoices;
    delvePromptCard = null;
    delvePromptChoices = {};
    if (!card) return;
    afterDelve(card, ids.length > 0 ? { ...choices, delveIDs: ids } : choices);
  }

  // S82 GAP12 (#6479): loyalty spent as mana of any colour (Ashiok,
  // Genderfear). Opens after delve, because loyalty pays whatever the
  // taps and delve leave, and before targeting. Spending none is always
  // legal. The modal asks the server for the cap; the walkers are the
  // server's.
  let loyaltyPromptCard = $state<CardView | null>(null);
  let loyaltyPromptChoices = $state<CastChoices>({});

  function afterDelve(card: CardView, choices: CastChoices): void {
    if (hasLoyaltyChoice(card)) {
      loyaltyPromptChoices = choices;
      loyaltyPromptCard = card;
      return;
    }
    continueCast(card, choices);
  }

  function confirmLoyalty(payments: LoyaltyPaymentChoice[]): void {
    if (tableNotLive()) return;
    const card = loyaltyPromptCard;
    const choices = loyaltyPromptChoices;
    loyaltyPromptCard = null;
    loyaltyPromptChoices = {};
    if (!card) return;
    continueCast(card, payments.length > 0 ? { ...choices, loyaltyPayments: payments } : choices);
  }

  // S28: the non-mana half of a chosen alternative cost — Force of
  // Will's "exile a blue card from your hand", Daze's "return an
  // Island you control", Solitude's evoke pitch. Opens immediately
  // after the alternative-cost picker, because it pays the cost that
  // picker just chose; every other cost prompt comes after it.
  //
  // The options can live in any of three zones — hand for a pitch,
  // battlefield for a bounce, graveyard for S29's escape exiles — so
  // the lookup searches all of them rather than assuming one. The
  // server has already narrowed the ID set; this only has to find
  // the CardView behind each ID.
  let altPayPromptCard = $state<CardView | null>(null);
  let altPayPromptChoices: CastChoices = {};

  const altPayOffer = $derived(
    altPayPromptCard
      ? alternativeCostByKey(altPayPromptCard, altPayPromptChoices.altCost)
      : undefined,
  );

  const altPayOptions = $derived.by(() => {
    if (!altPayPromptCard || !viewerID) return [];
    const me = view.seats.find((s) => s.id === viewerID);
    // #9889: in the server's order, which for escape's graveyard exile
    // is the engine's payment order (cards with a graveyard use last).
    return altCostPayCards(altPayOffer, [
      ...(me?.hand.cards ?? []),
      ...(me?.graveyard.cards ?? []),
      ...view.battlefield.cards,
    ]);
  });

  function confirmAltPay(instanceIDs: string[]): void {
    if (tableNotLive()) return;
    const card = altPayPromptCard;
    const choices = altPayPromptChoices;
    // #3175: a pitch bound to X (Shining Shoal's "a white card with mana
    // value X") announces the picked card's mana value as X, read before
    // the prompt state is cleared.
    const x = altCostPayX(altPayOffer, instanceIDs);
    altPayPromptCard = null;
    altPayPromptChoices = {};
    if (!card) return;
    afterAltCostPayment(card, {
      ...choices,
      altCostIDs: instanceIDs,
      ...(x !== undefined ? { xValue: x } : {}),
    });
  }

  // #1727: an offer whose card half is a SACRIFICE (Dread Return's
  // flashback, Fireblast) opens the one sacrifice picker every other
  // sacrifice cost uses — payment order, "Choose for me" — instead of
  // AltCostPaymentModal. The clause is stashed when the prompt opens,
  // as the cast's own sacrifice prompt does; the picks pay THIS offer,
  // so they ride alt_cost_ids, not sacrifice_ids.
  let altSacPromptCard = $state<CardView | null>(null);
  let altSacPromptChoices: CastChoices = {};
  let altSacPromptClause = $state<LegalTargetsView | undefined>(undefined);
  let altSacPromptLabel = $state("a permanent");
  // ADR 0135 §4: an emerge offer's price per candidate, shown in the picker.
  let altSacPromptPrices = $state<Record<string, AltCostPriceView> | undefined>(undefined);
  const altSacOptions = $derived.by(() => {
    if (!altSacPromptCard) return [];
    return orderSacrificeOptions(view.battlefield.cards, altSacPromptClause?.cards);
  });
  const altSacBounds = $derived(castSacrificeRange(altSacPromptClause));

  function confirmAltSacrifice(instanceIDs: string[]): void {
    if (tableNotLive()) return;
    const card = altSacPromptCard;
    const choices = altSacPromptChoices;
    const clause = altSacPromptClause;
    altSacPromptCard = null;
    altSacPromptChoices = {};
    altSacPromptClause = undefined;
    altSacPromptPrices = undefined;
    if (!card) return;
    // #5458 (S82): "Flashback—{R}{R}, Sacrifice X Mountains" — the
    // number picked IS the announced X (CR 107.3a), so the X prompt
    // never opens.
    const xValue = clause?.count_from_x ? instanceIDs.length : choices.xValue;
    afterAltCostPayment(card, { ...choices, altCostIDs: instanceIDs, xValue });
  }

  // ADR 0135 §1: an offer whose card half TAPS permanents (Orim's Cure,
  // Battle Screech's flashback) opens the tap picker an ability's "tap an
  // untapped creature you control" uses, the sacrifice picker with the
  // verb "Tap". It is shown even when the board offers exactly the count:
  // tapping a blocker is a choice the player should see. The picks pay
  // the offer, on alt_cost_ids.
  let altTapPromptCard = $state<CardView | null>(null);
  let altTapPromptChoices: CastChoices = {};
  let altTapPromptClause = $state<LegalTargetsView | undefined>(undefined);
  let altTapPromptLabel = $state("an untapped creature you control");
  // #3931: a harmonize offer's price per creature, shown in the picker.
  let altTapPromptPrices = $state<Record<string, AltCostTapPriceView> | undefined>(undefined);
  const altTapOptions = $derived.by(() => {
    if (!altTapPromptCard) return [];
    return orderSacrificeOptions(view.battlefield.cards, altTapPromptClause?.cards);
  });
  // #3931: harmonize's "up to one" is min 0 — tapping none pays it.
  const altTapBounds = $derived(altCostTapRange(altTapPromptClause));

  function confirmAltTap(instanceIDs: string[]): void {
    if (tableNotLive()) return;
    const card = altTapPromptCard;
    const choices = altTapPromptChoices;
    altTapPromptCard = null;
    altTapPromptChoices = {};
    altTapPromptClause = undefined;
    altTapPromptPrices = undefined;
    if (!card) return;
    afterAltCostPayment(card, { ...choices, altCostIDs: instanceIDs });
  }

  // #5390: an offer that removes counters (Quilled Greatwurm's "removing
  // six counters from among creatures you control") opens the counter
  // picker an ability's counter cost uses — the offer carries the same
  // counter block — and the payment rides the cast as counter_source_ids
  // / counter_counts / counter_kind(s). Always asked: which creatures
  // shrink is the player's choice even when only one split exists.
  // #6121: a cast's ADDITIONAL cost that removes counters (Hierophant
  // Bio-Titan) opens the same picker, marked `additional`; its count is
  // never the spell's X, and the chain goes on to the other costs.
  let castCounterPrompt = $state<{
    card: CardView;
    offer: AlternativeCostView;
    choices: CastChoices;
    additional?: boolean;
  } | null>(null);

  function confirmCastCounterCost(picks: CounterChoice[]): void {
    if (tableNotLive()) return;
    const p = castCounterPrompt;
    castCounterPrompt = null;
    if (!p) return;
    const counter = counterPaymentParams(p.offer, picks);
    if (p.additional) {
      afterAltCostPayment(p.card, { ...p.choices, counter });
      return;
    }
    // #5679: "Remove X loyalty counters" — the counters removed are the
    // spell's X, so the total is announced with them and the X prompt is
    // skipped (afterCastCosts).
    const x = altCostCounterX(p.offer, counter);
    afterAltCostPayment(p.card, {
      ...p.choices,
      counter,
      ...(x !== undefined ? { xValue: x } : {}),
    });
  }

  // afterAltCost / afterDiscardCost / afterCastCosts are the seams
  // between the cost prompts and the rest of the cast flow, so adding
  // a cost kind doesn't mean editing every earlier prompt's confirm.
  //
  // An alternative cost REPLACES the mana cost but not the additional
  // costs (CR 601.2f is evaluated independently), so the chain
  // continues through the discard / sacrifice prompts rather than
  // short-circuiting past them.
  function afterAltCost(card: CardView, choices: CastChoices): void {
    // The chosen offer may charge a card as well as — or instead of —
    // mana. Ask for it before anything else, matching the order the
    // server validates the cast in.
    const offer = alternativeCostByKey(card, choices.altCost);
    if (offer && hasCounterCost(offer)) {
      castCounterPrompt = { card, offer, choices };
      return;
    }
    const sacClause = altCostSacrificeClause(offer);
    if (sacClause !== undefined) {
      altSacPromptClause = sacClause;
      altSacPromptLabel = offer?.pay_label ?? offer?.label ?? "a permanent";
      altSacPromptPrices = offer?.reduces_by_mana_value ? offer.sacrifice_prices : undefined;
      altSacPromptChoices = choices;
      altSacPromptCard = card;
      return;
    }
    const tapClause = altCostTapClause(offer);
    // #3931: "up to one" with nothing to tap has one answer — none.
    if (altCostTapsNothingToAsk(tapClause)) {
      afterAltCostPayment(card, { ...choices, altCostIDs: [] });
      return;
    }
    if (tapClause !== undefined) {
      altTapPromptClause = tapClause;
      altTapPromptLabel = offer?.pay_label ?? "an untapped creature you control";
      altTapPromptPrices = offer?.reduces_by_power ? offer.tap_prices : undefined;
      altTapPromptChoices = choices;
      altTapPromptCard = card;
      return;
    }
    if (altCostPayOptions(offer) !== undefined) {
      altPayPromptChoices = choices;
      altPayPromptCard = card;
      return;
    }
    afterAltCostPayment(card, choices);
  }

  function afterAltCostPayment(card: CardView, choices: CastChoices): void {
    // #6121: the additional cost's "remove any number of counters" is
    // asked first, before the card costs, the order the server pays them.
    const addCounters = card.additional_cost;
    if (choices.counter === undefined && addCounters && additionalCostAsksCounters(addCounters)) {
      // The counter block has the offer's wire names; the picker reads only those.
      castCounterPrompt = {
        card,
        offer: addCounters as unknown as AlternativeCostView,
        choices,
        additional: true,
      };
      return;
    }
    // ADR 0100: an either/or cost's discard is the chosen branch's.
    if (discardCostOf(card, choices) > 0) {
      discardPromptCost = castDiscardCost(card, choices);
      discardPromptNeed = undefined;
      discardPromptAfterX = false;
      discardPromptChoices = choices;
      discardPromptCard = card;
      return;
    }
    afterDiscardCost(card, choices);
  }

  function afterDiscardCost(card: CardView, choices: CastChoices): void {
    // ADR 0073: a NON-MANA optional cost (Constant Mists'
    // "Buyback—Sacrifice a land") is paid through the same picker the
    // mandatory clause opens. castSacrificeCosts lists the clauses this
    // cast is actually paying, so the modal's options, count and label
    // all come from one place.
    askSacrificeCost(card, { ...choices, sacrificeIDs: undefined }, 0);
  }

  // askSacrificeCost opens the picker for the cast's sacrifice number
  // `step`: a cast that owes two (a mandatory one and a granted casualty)
  // asks for them one after the other.
  function askSacrificeCost(card: CardView, choices: CastChoices, step: number): void {
    const owed = castSacrificeCosts(card, choices)[step];
    const clause = owed?.clause;
    // ADR 0100 §3: a count that may be zero, with nothing on the board
    // to pay it, has one answer — none — so there is nothing to ask.
    if (
      clause !== undefined &&
      castSacrificeRange(clause).min === 0 &&
      (clause.cards ?? []).length === 0
    ) {
      askSacrificeCost(card, withCastSacrifice(choices, clause, []), step + 1);
      return;
    }
    if (clause !== undefined) {
      sacrificePromptStep = step;
      sacrificePromptClause = clause;
      sacrificePromptLabel = owed.label;
      sacrificePromptChoices = choices;
      sacrificePromptCard = card;
      return;
    }
    afterSacrificeCost(card, choices);
  }

  function afterCastCosts(card: CardView, choices: CastChoices): void {
    // CR 107.3b (#831): a free cast of an {X} spell has one legal X
    // and it is 0, so the picker is skipped and nothing is sent. The
    // server refuses a non-zero X on such a cast, which is what makes
    // this a prompt decision rather than a rule the client enforces.
    // #3175: a pitch bound to X has already announced it — the pitched
    // card's mana value — so the X picker would only offer a wrong answer.
    // #5679: likewise an offer that removes X counters.
    const xFromPitch =
      choices.xValue !== undefined &&
      altCostPayDefinesX(alternativeCostByKey(card, choices.altCost));
    if (
      !xFromPitch &&
      hasXCost(card, choices.altCost, choices.optionalCosts) &&
      !castLocksXAtZero(card, choices.altCost)
    ) {
      xPromptChoices = choices;
      xPromptCard = card;
      return;
    }
    afterXCost(card, choices);
  }

  // afterXCost is the seam between the X prompt and the rest of the
  // announcement, and the reason the tap picker isn't in
  // afterCastCosts with the others: a waterbend {X} cost can't size
  // its picker until X is known, so this step has to come after the X
  // prompt rather than before it.
  function afterXCost(card: CardView, choices: CastChoices): void {
    // #6145: "discard X cards" — the picker's count is the X just
    // announced. X = 0 discards nothing, so there is nothing to ask.
    const dx = castAdditionalCost(card, choices);
    if (dx?.discard_x && choices.discardIDs === undefined) {
      const need = discardXCount(card, choices);
      if (need === 0) {
        afterXCost(card, { ...choices, discardIDs: [] });
        return;
      }
      discardPromptCost = dx;
      discardPromptNeed = need;
      discardPromptAfterX = true;
      discardPromptChoices = choices;
      discardPromptCard = card;
      return;
    }
    // #1948: "exile X cards from your graveyard" — the picker's count is
    // the X just announced. X = 0 names nothing; a graveyard holding
    // exactly X matching cards has nothing to ask.
    const xc = castExileCardsCost(card, choices);
    if (xc?.fromX && choices.exileIDs === undefined) {
      const next = exileXChoice(xc, choices);
      if (next) {
        afterXCost(card, next);
        return;
      }
      exileCardsPrompt = {
        card,
        cost: xc.cost,
        label: xc.label,
        count: xc.count,
        choices,
        afterX: true,
      };
      return;
    }
    // CR 107.4f (#916): "{U/P} can be paid with either {U} or 2
    // life", and CR 601.2b makes which one part of announcing the
    // spell. Asked after X for the same reason the tap picker is:
    // the stepper's live readout prices the mana half, and an {X}
    // cost has no size until X is announced. Skipped when the cost
    // prints no Phyrexian symbol, and when CR 119.4 leaves the
    // caster unable to buy even one — a prompt whose only answer is
    // 0 is a click, not a choice.
    //
    // ADR 0131 (owner decision 4): when EVERY symbol is one a grant
    // (K'rrik) lets life pay, the stepper would open on nearly every
    // black spell, so it opens only when the mana falls short — asked of
    // the auto-tap preview with nothing claimed — or when the player
    // chose "Pay life for {B}…" from the card's menu. A printed
    // Phyrexian symbol still always asks.
    const symbols = phyrexianSymbolsForCast(card, choices.altCost);
    const granted = phyrexianGrantedForCast(card, choices.altCost);
    const asked = choices.askPhyrexianLife === true;
    if (onlyGrantedSymbols(symbols, granted) && !asked) {
      // A confirmed Cast anyway pays no mana, so mana is never short;
      // with strict payment off the engine charges none either.
      if (choices.forceCast || !$settings.gameplay.strictMana) {
        afterPhyrexianLife(card, choices);
        return;
      }
      fetchAutoTapPreview(view.id, card.instance_id, {
        xValue: choices.xValue,
        cast: castPreviewParams(choices),
      })
        .then((p) => {
          if (shouldAskPhyrexianLife(symbols, viewerLife, granted, !p.ok)) {
            phyrexianPrompt = { card, symbols, granted, suggest: true, choices };
          } else {
            afterPhyrexianLife(card, choices);
          }
        })
        // A preview that failed says nothing: cast on, and the server,
        // the only real answer, refuses a short strict cast.
        .catch(() => afterPhyrexianLife(card, choices));
      return;
    }
    if (shouldAskPhyrexianLife(symbols, viewerLife, granted, true, asked)) {
      // #7796: a printed symbol opens at the smallest count that pays,
      // as a granted one does when mana falls short.
      phyrexianPrompt = {
        card,
        symbols,
        granted,
        suggest: suggestPhyrexianLife($settings.gameplay.strictMana, choices.forceCast === true),
        choices,
      };
      return;
    }
    afterPhyrexianLife(card, choices);
  }

  function afterPhyrexianLife(card: CardView, choices: CastChoices): void {
    // #3999: or a chosen "you may waterbend {N}" offer's picker.
    if (tapCostFor(card, choices)) {
      tapPromptChoices = choices;
      tapPromptCard = card;
      return;
    }
    afterTapCost(card, choices);
  }

  // #916: the cast's Phyrexian stepper. One reactive object rather
  // than the card / choices pair the older stages use, because the
  // modal reads the stashed choices (the announced X, the symbol
  // count the chosen cost prints) as well as the card — the same
  // shape xAbilityPrompt has, for the same reason.
  let phyrexianPrompt = $state<{
    card: CardView;
    symbols: number;
    // ADR 0131: how many of `symbols` are a grant's, not printed.
    granted: number;
    // Open at the smallest count that makes the mana half payable.
    suggest: boolean;
    choices: CastChoices;
  } | null>(null);

  function confirmPhyrexianLife(n: number): void {
    if (tableNotLive()) return;
    const p = phyrexianPrompt;
    phyrexianPrompt = null;
    if (!p) return;
    afterPhyrexianLife(p.card, n > 0 ? { ...p.choices, phyrexianLife: n } : p.choices);
  }

  // ADR 0034: a modal double-faced card asks which HALF first —
  // ahead of even the alternative cost, and for a stronger reason
  // than the one that put the alternative cost ahead of targeting.
  // An overload rewrites a spell's target clause; a face choice
  // decides what the card IS. Sea Gate Restoration is a seven-mana
  // sorcery and Sea Gate, Reborn is a land, and every prompt after
  // this one — costs, modes, targets, even whether the card touches
  // the stack at all — depends on which of them the player meant.
  let facePromptCard = $state<CardView | null>(null);
  // #1508: the choices the cast started with — its zone and whether it
  // was dragged — so the face picker's confirm carries both on.
  let facePromptBase: CastChoices = {};
  // ADR 0103: the zone of the cast the picker is open for, as state so
  // the picker re-reads it — which halves it offers depends on it.
  let facePromptZone = $state<CastSourceZone | undefined>(undefined);
  function confirmFace(face: number, fused = false): void {
    if (tableNotLive()) return;
    const card = facePromptCard;
    const base = facePromptBase;
    facePromptCard = null;
    facePromptBase = {};
    if (!card) return;
    // ADR 0103, CR 702.102: the FUSED cast of a split card with fuse —
    // both halves, the server's fused announce block, and `fuse: true`
    // on the cast.
    if (fused) {
      afterFace(cardAsFused(card), { ...base, fuse: true });
      return;
    }
    // Run the rest of the chain against the CHOSEN face, so the
    // prompts and the cast-timing checks see its type line, its cost
    // and — since #992 — its own announce data: the cost picker, the
    // mode picker and the TARGET picker all read the block the server
    // published for this half. Casting Stomp opens a target picker
    // here; before #992 cardAsFace cleared the front's answers and
    // put nothing back, so the chain fell through to an announce the
    // server refused.
    //
    // Face 0 goes through it too. cardAsFace swaps rather than clears
    // now, and face 0's block is the same answer the card's top-level
    // block carries, so the special case the old code needed is gone
    // — and one path is one path.
    afterFace(cardAsFace(card, face), { ...base, face });
  }

  // #2167: a cast through a permission that opens one of each card type
  // (Muldrotha, the Gravetide; Aminatou's Augury) asks which type the
  // chosen face uses when it has two or more left — "choose one as you
  // play it". Asked here, after the face and before the costs, because
  // it is a question about what the chosen face is being cast as.
  let permissionTypePromptCard = $state<CardView | null>(null);
  let permissionTypePromptChoices: CastChoices = {};
  function confirmPermissionType(permissionType: string): void {
    if (tableNotLive()) return;
    const card = permissionTypePromptCard;
    const choices = permissionTypePromptChoices;
    permissionTypePromptCard = null;
    permissionTypePromptChoices = {};
    if (!card) return;
    afterFace(card, { ...choices, permissionType });
  }

  function afterFace(card: CardView, choices: CastChoices): void {
    if (choices.permissionType === undefined && needsPermissionTypePicker(card)) {
      permissionTypePromptChoices = choices;
      permissionTypePromptCard = card;
      return;
    }
    // ADR 0073: a card with kicker and no alternative cost opens the
    // same picker with only the add-ons showing — one prompt for one
    // question (CR 601.2b), rather than a second modal asking the
    // other half of it.
    //
    // ADR 0100: and an either/or additional cost's branch radio, the
    // same "what am I paying for this?" question.
    //
    // ADR 0150 §5: and assist's "ask a player to help pay", which sits
    // where the gift's opponent picker does.
    if (
      alternativeCostsOf(card).length > 0 ||
      optionalCostsOf(card).length > 0 ||
      spliceOffersOf(card).length > 0 ||
      costBranchesOf(card).length > 0 ||
      assistOf(card, choices.forceCast === true) !== undefined
    ) {
      altCostPromptChoices = choices;
      altCostPromptForceCast = choices.forceCast === true;
      altCostPromptCard = card;
      return;
    }
    afterAltCost(card, choices);
  }

  // handlePlayCard is the head of the chain — the ONE entry point for
  // casting a card, whichever surface the click came from. `fromZone`
  // is undefined for the hand, which is every cast the board's own
  // surfaces fire; S29's zone browser passes "graveyard" so a
  // flashback cast walks the identical prompt chain, and #874 adds
  // "exile", so an impulse cast does too.
  //
  // `face` is a face the CALLER already knows, which is only ever an
  // exile grant naming one — a defeated Siege's back face, or the
  // creature half of an adventure card exiled by its own Adventure
  // (CR 715.4). It is not a default for the picker: a grant that names
  // a face offers no choice, so asking would be asking a question with
  // one answer, and the server ignores the request and uses the
  // grant's face anyway (game/face.go, faceForCastLocked). What
  // passing it buys is that the REST of the chain — the X picker, the
  // targets, the modes — reads the half being cast rather than the
  // half sitting face-up in exile.
  //
  // Which is why the gate is "defined", not "greater than zero". A
  // CR 715.4 grant names face 0, and a `face > 0` test read that as
  // "no face given" and re-opened the picker on a cast with exactly
  // one legal half. Face 0 goes through cardAsFace like any other
  // since #992: the function swaps a face's announce block in rather
  // than clearing the card's, and face 0's block is the same answer
  // the card already carries.
  //
  // The face picker's confirm re-enters at afterFace with its own
  // choices object, so the zone has to be seeded here rather than at
  // the end — otherwise a modal DFC cast out of the graveyard would
  // lose it.
  //
  // #1508: `viaDrag` is set only by the hand's drag-to-cast gesture. It
  // rides CastChoices through every prompt and applyCastChoices turns
  // it into `strict: true, auto_tap: true` on whichever cast_spell the
  // chain finally sends.
  //
  // ADR 0118 §2: `forceCast` is set only by a confirmed "Cast anyway
  // (don't pay)". It rides the chain the same way, and applyCastChoices
  // turns it into `strict: true, force_cast: true`.
  function handlePlayCard(
    card: CardView,
    fromZone?: CastSourceZone,
    face?: number,
    viaDrag = false,
    forceCast = false,
    askPhyrexianLife = false,
  ): void {
    startedFrom(card.instance_id);
    const base = castChoicesBase(fromZone, viaDrag, forceCast, askPhyrexianLife);
    if (face !== undefined) {
      afterFace(cardAsFace(card, face), { ...base, face });
      return;
    }
    if (needsFacePicker(card)) {
      // ADR 0103: a split card may have only one half this zone allows
      // (an aftermath card in hand) — then there is nothing to ask.
      const options = faceOptions(card, fromZone);
      if (options.length === 1) {
        const only = options[0];
        afterFace(only.view, only.fused ? { ...base, fuse: true } : { ...base, face: only.face });
        return;
      }
      facePromptBase = base;
      facePromptZone = base.fromZone;
      facePromptCard = card;
      return;
    }
    afterFace(card, base);
  }

  // startPlay is handlePlayCard for a card the player clicked, dragged or
  // pressed on the table, in a pile or in the zone browser. #8886: it does
  // nothing while a cost sheet is open. The sheet is not modal, so a click
  // on a card in hand meant for "Discard a card" used to play it.
  function startPlay(...args: Parameters<typeof handlePlayCard>): void {
    if ($playsHeld) return;
    handlePlayCard(...args);
  }

  // ADR 0103: a door button on a Room (Card.svelte's door strip) asks
  // for an unlock through the roomDoors store; the Board is the one
  // place that sends it, as the context menu's rows are.
  $effect(() => {
    const req = $unlockRequest;
    if (!req) return;
    unlockRequest.set(null);
    guardedSendAction("special_action", unlockParams(req.cardID, req.door), viewerID ?? undefined);
  });

  // ADR 0118 §2 (owner decision 6): "Cast anyway (pay on paper)" asks
  // first. The row (Hand, the strip, the command zone panel, the admin
  // menu) only sets castAnywayPending; while it is set the dock asks
  // "Cast <card> and pay the rest on paper?". Cast starts the ordinary
  // cast chain with `forceCast`; Cancel and Escape send nothing. The
  // question goes away, also sending nothing, once the card has left the
  // zone it was asked about.
  const castAnywayRequest = $derived.by(() => {
    const p = $castAnywayPending;
    if (!p) return null;
    return castAnywayConfirmRequest(p.card.name, {
      onCast: () => {
        clearCastAnyway();
        // The card as the frame has it now, so the chain reads today's
        // targets, modes and costs rather than the right-click's.
        const live = findCard(view, p.card.instance_id) ?? p.card;
        handlePlayCard(live, p.zone === "hand" ? undefined : p.zone, p.face, false, true);
      },
      onCancel: clearCastAnyway,
    });
  });
  $effect(() => {
    const p = $castAnywayPending;
    if (!p) return;
    // #8886: nor is it asked while a cost sheet is open.
    if ($playsHeld || locateCard(view, p.card.instance_id)?.zone !== p.zone) clearCastAnyway();
  });

  // ADR 0131 §4: the card menu's "Pay life for {B}…" row only sets
  // payLifeRequest; the Board starts the ordinary cast chain with the
  // Phyrexian stepper forced open, so a player whose mana is there can
  // still choose to pay life.
  $effect(() => {
    const card = $payLifeRequest;
    if (!card) return;
    payLifeRequest.set(null);
    const live = findCard(view, card.instance_id) ?? card;
    handlePlayCard(live, undefined, undefined, false, false, true);
  });

  // ADR 0099 §7: "Cast it free" on a discover or cascade prompt starts
  // the cast chain for the exiled card as soon as the snapshot carrying
  // its grant arrives. Cancelling the chain leaves the card in exile
  // with its ordinary cast button; passing puts it where the keyword
  // sends it.
  $effect(() => {
    const id = $freeCastRequest;
    if (!id) return;
    const me = view.seats.find((s) => s.id === viewerID);
    // #3490: wait out the frame the answer was given on.
    const offerOpen = mayCastOfferOpen(view.pending_choices, id, viewerID);
    const target = freeCastLocation(view.exile?.cards, me?.library.cards, id, offerOpen);
    if (target === undefined) return;
    freeCastRequest.set(null);
    if (target) handlePlayCard(target.card, target.zone);
  });

  // #3270 (CR 608.2g): "you may cast a spell from your hand without paying
  // its mana cost". Picking the card in the choose_cards prompt left its
  // id in handFreeCastRequest; once the snapshot carrying the grant shows
  // the free offer on that hand card, the cast chain (targets, modes, X)
  // starts at once, with the free offer already chosen. Cancelling the
  // chain leaves the card in hand; the window closes on the next pass.
  $effect(() => {
    const id = $handFreeCastRequest;
    if (!id) return;
    const me = view.seats.find((s) => s.id === viewerID);
    const pickOpen = (view.pending_choices ?? []).some(
      (c) => isFreeCastPick(c) && c.chooser === viewerID,
    );
    const target = handFreeCastTarget(me?.hand.cards, id, pickOpen);
    if (target === undefined) return;
    handFreeCastRequest.set(null);
    if (target) startHandFreeCast(target.card, target.key);
  });

  // #3955: "you may play a card you own from outside the game this turn"
  // (Wish). Answering the pick left a permission on the chosen card in the
  // viewer's sideboard; once the frame carrying them arrives, the sideboard tab
  // opens, where each granted card has its cast button (which hands off to
  // the ordinary cast chain). Nothing granted, nothing opens.
  $effect(() => {
    if (!$outsideCastRequest) return;
    const me = view.seats.find((s) => s.id === viewerID);
    const ready = outsideCastReady(view.pending_choices, me?.sideboard, viewerID);
    if (ready === undefined) return;
    outsideCastRequest.set(false);
    if (!ready || !me) return;
    // One card granted (a Wish naming, a single Eldrazi): go straight into
    // its cast or land play. Several: the tab, where each has its button.
    const castable = (me.sideboard ?? []).filter((c) => c.castable_here === true);
    if (castable.length === 1) handlePlayCard(castable[0], "outside");
    else openZoneBrowser({ zoneKind: "sideboard", ownerID: me.id, ownerName: me.name });
  });

  // startHandFreeCast opens the cast of a hand card for its granted free
  // offer. A card whose chain has a question of its own before the cost
  // (a face, a permission type, a kicker, an either/or cost, assist) goes
  // through the ordinary chain with the free offer preselected, so no
  // choice is skipped; every other card goes straight to targets.
  function startHandFreeCast(card: CardView, key: string): void {
    startedFrom(card.instance_id);
    const base = castChoicesBase(undefined, false, false, false);
    const asks =
      needsFacePicker(card) ||
      needsPermissionTypePicker(card) ||
      optionalCostsOf(card).length > 0 ||
      spliceOffersOf(card).length > 0 ||
      costBranchesOf(card).length > 0 ||
      assistOf(card, false) !== undefined;
    if (asks) {
      altCostPromptPrefer = key;
      handlePlayCard(card);
      return;
    }
    afterAltCost(card, { ...base, altCost: key });
  }

  // S20 sub-PR 4: a modal spell asks for its mode(s) after X and
  // before targeting. The picker's confirm continues with the
  // chosen indexes; a targeted option enters targeting with that
  // option's legal set, otherwise the cast fires straight away.
  let modePromptCard = $state<CardView | null>(null);
  let modePromptChoices: CastChoices = {};
  // #764: EVERY chosen bullet contributes its clauses to the walk,
  // in the order they were chosen (CR 608.2c), and a repeated bullet
  // (CR 700.2d) contributes them once per occurrence. The old shape
  // took the FIRST targeted option and dropped the rest, which is
  // why Kolaghan's Command could not be cast.
  function confirmModes(modes: number[]): void {
    if (tableNotLive()) return;
    const card = modePromptCard;
    const choices = modePromptChoices;
    modePromptCard = null;
    modePromptChoices = {};
    if (!card) return;
    // #2126, CR 702.120a: escalate's cards or creatures are named once
    // the mode count is known, before the targets.
    const owed = escalateOwed(card, modes);
    if (owed) {
      escalatePrompt = { card, modes, choices, stage: owed };
      return;
    }
    finishModes(card, modes, choices);
  }

  function finishModes(card: CardView, modes: number[], choices: CastChoices): void {
    if (beginTargetingForModes(card, modes, choices)) return;
    const params: Record<string, unknown> = { instance_id: card.instance_id, modes };
    applyCastChoices(params, choices);
    guardedSendAction("cast_spell", params, viewerID ?? undefined);
  }

  // Escalate (CR 702.120a, #2126): one discard prompt, then one tap
  // prompt, each for (modes - 1) times the per-mode count. Both reuse
  // DiscardCostModal as an exact-count card picker; the answers ride
  // discard_ids and teamwork_ids.
  let escalatePrompt = $state<{
    card: CardView;
    modes: number[];
    choices: CastChoices;
    stage: "discard" | "tap";
  } | null>(null);

  function escalateOwed(
    card: CardView,
    modes: number[],
    after?: "discard",
  ): "discard" | "tap" | null {
    const esc = card.modes?.escalate;
    if (!esc || modes.length < 2) return null;
    if (after !== "discard" && (esc.discard_cards ?? 0) > 0) return "discard";
    if ((esc.tap_creatures ?? 0) > 0) return "tap";
    return null;
  }

  const escalateNeed = $derived.by(() => {
    const p = escalatePrompt;
    const esc = p?.card.modes?.escalate;
    if (!p || !esc) return 0;
    const per = p.stage === "discard" ? (esc.discard_cards ?? 0) : (esc.tap_creatures ?? 0);
    return per * (p.modes.length - 1);
  });

  const escalateOptions = $derived.by(() => {
    const p = escalatePrompt;
    if (!p) return [];
    if (p.stage === "discard") {
      const me = view.seats.find((s) => s.id === viewerID);
      return (me?.hand.cards ?? []).filter((c) => c.instance_id !== p.card.instance_id);
    }
    const ids = new Set(p.card.modes?.escalate?.tap_options ?? []);
    // #5688: nor can it pay escalate's taps.
    for (const id of p.choices.conspireIDs ?? []) ids.delete(id);
    return view.battlefield.cards.filter((c) => ids.has(c.instance_id));
  });

  function confirmEscalate(ids: string[]): void {
    if (tableNotLive()) return;
    const p = escalatePrompt;
    escalatePrompt = null;
    if (!p) return;
    if (p.stage === "discard") {
      const choices: CastChoices = { ...p.choices, discardIDs: ids };
      const next = escalateOwed(p.card, p.modes, "discard");
      if (next) {
        escalatePrompt = { card: p.card, modes: p.modes, choices, stage: next };
        return;
      }
      finishModes(p.card, p.modes, choices);
      return;
    }
    finishModes(p.card, p.modes, { ...p.choices, teamworkIDs: ids });
  }

  // continueCast is the post-cost half of the cast flow: pick modes
  // for a modal card, enter targeting for a targeted card, or fire
  // cast_spell straight away.
  //
  // S22: the target clause is whichever one the chosen cost leaves
  // the spell with, and the server has already resolved that — an
  // overloaded Cyclonic Rift's offer carries no target_mode at all,
  // so this falls through to the immediate cast without the client
  // needing to know what "overload" does.
  function continueCast(card: CardView, choices: CastChoices): void {
    // S9-12, CR 601.2f: a chosen-colour cost reduction (Lona) asks which
    // colour of a two-colour cost comes off, before anything else.
    const reductionColors = card.reduction_colors ?? [];
    if (reductionColors.length > 1 && choices.reductionColor === undefined) {
      reductionColorPrompt = { card, choices };
      return;
    }
    // #6245, CR 601.2c: a spell that names a creature type as it is cast
    // asks for the type first, and its targets are that type's cards.
    // With one type on offer it is taken without asking.
    const castTypes = card.cast_creature_types ?? [];
    if (castTypes.length > 0 && choices.chosenCreatureType === undefined) {
      if (castTypes.length === 1) {
        choices = { ...choices, chosenCreatureType: castTypes[0].type };
      } else {
        castTypePrompt = { card, choices };
        return;
      }
    }
    card = withCastCreatureType(card, choices.chosenCreatureType);
    if (isModal(card)) {
      modePromptChoices = choices;
      // #1655: a ticked kicker can change how many bullets it may take.
      modePromptCard = modesUnderChoices(card, choices);
      return;
    }
    // S14: if the card declares a target_mode (catalog cards with
    // a target slot — Lightning Bolt, Counterspell), enter the
    // targeting flow and wait for a second click on a legal target.
    // Otherwise fire cast_spell immediately (lands, sorceries with
    // no targets, vanilla permanents).
    //
    // #1267: an alternative cost's clause replaces the card's, and so
    // does a claimed optional cost's that carries one — a promised
    // gift. That includes a card that prints no target at all but
    // gains one with the gift, which is why this reads the override
    // rather than the card first.
    const alt = castTargetOverride(card, choices);
    const mode = alt ? alt.target_mode : card.target_mode;
    // #1211: the allowlist moved into targeting.ts as
    // opensTargetPicker. It was written out here as a chain of `===`
    // and a mode missing from it does not fall back to a picker — it
    // falls THROUGH to an immediate cast_spell with no targets, which
    // the server then refuses, with nothing on screen to say why. One
    // list, next to the type that declares the vocabulary, and a unit
    // test over it.
    // #2055: a spell whose every target is an opponent's choice
    // (Evangelize) has no walk; it is cast at once and the server asks.
    if (opensTargetPicker(mode) && beginTargeting(card, mode, choices, alt)) {
      return;
    }
    // ADR 0202: a spell with no target of its own still asks for the
    // targets of the text spliced onto it (Glacial Ray onto Kodama's
    // Reach).
    if (beginSpliceOnly(card, choices)) return;
    const params: Record<string, unknown> = { instance_id: card.instance_id };
    applyCastChoices(params, choices);
    guardedSendAction("cast_spell", params, viewerID ?? undefined);
  }

  // completeTargetedCast fires cast_spell with the resolved target
  // and clears the targeting store. Called by targetable surfaces
  // (player portraits, battlefield creatures, stack items) when the
  // viewer clicks them while a targeting prompt is active.
  function completeTargetedCast(kind: "player" | "card", targetID: string): void {
    const state = $targeting;
    if (!state) return;
    const ref: TargetRef = { kind, id: targetID };
    // S20 sub-PR 5: a multi-target clause accumulates clicks; the
    // banner's Done (confirmTargets) fires the action.
    if (isMultiPick(state)) {
      targeting.set(togglePick(state, ref));
      return;
    }
    if (tableNotLive()) return;
    stepOrFire({ ...state, picked: [ref] });
  }

  function confirmTargets(): void {
    if (tableNotLive()) return;
    const state = $targeting;
    if (!state || !canConfirm(state)) return;
    stepOrFire(state);
  }

  // stepOrFire is the two-step picker's hinge (#764): a walk with
  // another clause to ask about opens the next prompt; a finished
  // walk fires the one action carrying every pick, each stamped with
  // the clause it answered.
  //
  // #1563: a divided step with two or more picks asks for the shares
  // first (CR 601.2d — the division is announced with the targets),
  // and the walk carries on from confirmDivision.
  //
  // #9286: `prev` is the step Back returns to from the next one: this
  // step, or for a step answered for the player the one before it.
  function stepOrFire(state: TargetingState, prev: TargetingState | null = state): void {
    if (needsDivision(state)) {
      dividePrompt = state;
      return;
    }
    continueWalk(state, prev);
  }

  // dividePrompt is the walk paused on a divided step's shares; the
  // targeting store stays live underneath so Back returns to the picks.
  let dividePrompt = $state<TargetingState | null>(null);
  const divideTargets = $derived.by(() => {
    const p = dividePrompt;
    if (!p) return [];
    const names = new Map<string, string>();
    for (const c of view.battlefield.cards) names.set(c.instance_id, c.name);
    for (const seat of view.seats) names.set(seat.id, seat.name);
    return p.picked.map((ref) => ({ id: ref.id, name: names.get(ref.id) ?? ref.id.slice(0, 8) }));
  });
  // A walk that ends underneath the prompt — cancelled, or a trigger's
  // pick_target answered elsewhere — takes the prompt with it.
  $effect(() => {
    if (!$targeting && dividePrompt) dividePrompt = null;
  });
  function confirmDivision(dist: Record<string, number>): void {
    if (tableNotLive()) return;
    const state = dividePrompt;
    dividePrompt = null;
    if (!state) return;
    continueWalk(withDivision(state, dist), state);
  }

  // S82 GAP12: the walk paused on dividing a sacrificed creature's
  // keyword abilities among the picked targets (Some Disassembly
  // Required). The targeting store stays live underneath, so Back
  // returns to the picks.
  let keywordDividePrompt = $state<{
    state: TargetingState;
    targets: TargetRef[];
    abilities: KeywordAbilityView[];
  } | null>(null);
  let abilityKeywordDivision: Record<string, string> | undefined = undefined;
  const keywordDivideTargets = $derived.by(() => {
    const p = keywordDividePrompt;
    if (!p) return [];
    const names = new Map<string, string>();
    for (const c of view.battlefield.cards) names.set(c.instance_id, c.name);
    return p.targets.map((ref) => ({ id: ref.id, name: names.get(ref.id) ?? ref.id.slice(0, 8) }));
  });
  $effect(() => {
    if (!$targeting && keywordDividePrompt) keywordDividePrompt = null;
  });
  // keywordDivisionOffer is the sacrificed creature's keyword abilities
  // when the activation must announce their division: the row divides
  // them and two or more targets are picked.
  function keywordDivisionOffer(
    state: TargetingState,
    targets: TargetRef[],
  ): KeywordAbilityView[] | null {
    if (!state.ability || targets.length < 2) return null;
    const index = state.ability.index;
    const row = abilitiesOf(state.card).find((a) => a.index === index);
    const sacrificed = state.ability.sacrificeIDs[0];
    if (!row?.divide_keywords || sacrificed === undefined) return null;
    return row.divide_keywords[sacrificed] ?? [];
  }
  function confirmKeywordDivision(division: Record<string, string>): void {
    if (tableNotLive()) return;
    const p = keywordDividePrompt;
    keywordDividePrompt = null;
    if (!p) return;
    abilityKeywordDivision = division;
    fireTargets(p.state, p.targets);
  }

  function continueWalk(state: TargetingState, prev: TargetingState | null): void {
    const next = advance(state, prev);
    if (next) {
      targeting.set(next);
      return;
    }
    fireTargets(state, allPicks(state));
  }
  $effect(() => {
    setConfirmHandler(confirmTargets);
    return () => setConfirmHandler(null);
  });
  // #4435: the dock's row of legal players picks through the same path
  // as a click on an avatar, and refuses a player who is not legal.
  $effect(() => {
    setPlayerPickHandler(handleTargetPlayer);
    return () => setPlayerPickHandler(null);
  });

  // #3264: a step with one legal target is answered for the player, as
  // the click would answer it (lonePick says which prompts qualify). A
  // walk whose next step is also lone carries on the same way.
  // #3265: so is a repeated trigger's instance when the player chose one
  // target for all of them, and that target is still legal for it.
  //
  // A pending choice is answered this way once. Until the server's next
  // snapshot drops it, the effect below re-opens its prompt; answering
  // that again would loop on the main thread. If the server refuses the
  // answer, the re-opened prompt waits for the player's click.
  let autoPicked: TargetingState | null = null;
  const autoAnswered = new Set<string>();
  $effect(() => {
    const t = $targeting;
    if (!t || t === autoPicked || dividePrompt) return;
    // #9498: nothing is answered for the player while the table is not live,
    // and an ability they start then is not sent for them once it is.
    if (disabled) {
      if (t.ability) autoPicked = t;
      return;
    }
    if (t.choiceID && autoAnswered.has(t.choiceID)) return;
    // #7492: undoing the server's automatic pick asks by hand.
    if (t.undone) return;
    const ref = lonePick(t) ?? sharedPick(t, $sharedTarget);
    if (!ref) return;
    autoPicked = t;
    if (t.choiceID) autoAnswered.add(t.choiceID);
    stepOrFire({ ...t, picked: [ref] }, t.prev ?? null);
  });
  // The kept target is forgotten once no prompt could use it.
  $effect(() => {
    if ($sharedTarget && !sharedStillWanted($sharedTarget, view)) sharedTarget.set(null);
  });

  function fireTargets(state: TargetingState, targets: TargetRef[]): void {
    if (state.choiceID) {
      // S20 sub-PR 2: answering a triggered ability's pick_target
      // prompt. The store clears when the next snapshot no longer
      // carries the choice (see the effect below).
      // #1563: a divided trigger's shares ride the same answer.
      // #2394: a card-set pick answered on the board sends the
      // modal's {choice_id, card_ids} instead (choiceAnswer).
      const answer = choiceAnswer(state, targets);
      const dist = distributionOf(state);
      if (dist) answer.distribution = dist;
      // #3265: one target for every instance of a repeated trigger;
      // #3817: or for every copy of the card's, as the dock says.
      const kept = sharedAfterAnswer(state, targets, $shareTargetScope, view);
      if (kept) sharedTarget.set(kept);
      // Answered: its re-opened prompt is not answered for the player
      // again, by the kept target or any other.
      autoAnswered.add(state.choiceID);
      guardedSendAction("resolve_choice", answer, viewerID ?? undefined);
      targeting.set(null);
      return;
    }
    // S21 sub-PR 2: the prompt belongs to an activated ability, not
    // a cast — its cost was already paid at announce.
    if (state.ability) {
      // S82 GAP12, CR 601.2d: an ability that distributes the sacrificed
      // creature's keyword abilities asks for the division once two or
      // more targets are picked (one target takes them all), and fires
      // from confirmKeywordDivision.
      const keywordOffer = keywordDivisionOffer(state, targets);
      if (keywordOffer && abilityKeywordDivision === undefined) {
        keywordDividePrompt = { state, targets, abilities: keywordOffer };
        return;
      }
      const params: Record<string, unknown> = {
        source_card_id: state.card.instance_id,
        ability_index: state.ability.index,
        // ADR 0093: the row the activation meant, so a stale one is refused.
        ...activatedAbilityRef(state.card, state.ability.index),
        sacrifice_ids: state.ability.sacrificeIDs,
        crew_ids: state.ability.crewIDs,
        // #660: the discard picks were made at announce, before the
        // targeting step, and ride the one activate_ability with the
        // rest of the cost.
        discard_ids: abilityDiscardIDs,
        // #1213: same announcement, same message.
        return_ids: abilityReturnIDs,
        // #759: and the station creature.
        tap_ids: abilityTapIDs,
        ...state.ability.counter,
        targets,
      };
      // #1600: the exile-a-permanent picks (Altar of Bhaal), omitted
      // when the cost has no such component.
      if (abilityExilePermanentIDs.length > 0) {
        params.exile_permanent_ids = abilityExilePermanentIDs;
      }
      // #4799: the Equipment unattached to pay (Captain America), which
      // the division above was sized from.
      if (abilityUnattachIDs.length > 0) params.unattach_ids = abilityUnattachIDs;
      // #4684: the creature blighted to pay (Gristle Glutton).
      if (abilityBlightIDs.length > 0) params.blight_ids = abilityBlightIDs;
      // #1297: the exile-N-cards picks, made at announce with the
      // discard picks. Their own field — an exiled card is not
      // discarded — and omitted when the cost has no such component.
      if (abilityExileIDs.length > 0) params.exile_ids = abilityExileIDs;
      // ADR 0109 §7: the card put on top of the library, likewise.
      if (abilityTopIDs.length > 0) params.top_ids = abilityTopIDs;
      // #2598: the cards revealed to pay "Reveal X black cards".
      if (abilityRevealIDs.length > 0) params.reveal_ids = abilityRevealIDs;
      // #4566: the branch of an either/or cost, chosen before the picks.
      if (abilityCostBranch !== undefined) params.cost_branch = abilityCostBranch;
      if (state.ability.xValue !== undefined) params.x_value = state.ability.xValue;
      // #916, CR 107.4f: announced with the rest of the cost, before
      // these targets, and sent in the same message.
      if (state.ability.phyrexianLife) params.phyrexian_life = state.ability.phyrexianLife;
      if (state.modes !== undefined) params.modes = state.modes;
      // #1563: the division, announced with the targets (CR 602.2b).
      const abilityDist = distributionOf(state);
      if (abilityDist) params.distribution = abilityDist;
      // S82 GAP12: and the keyword division, likewise.
      if (abilityKeywordDivision) params.keyword_division = abilityKeywordDivision;
      abilityKeywordDivision = undefined;
      // #1310: the waterbend taps chosen before the targeting step.
      if (abilityWaterbendIDs && abilityWaterbendIDs.length > 0) {
        params.waterbend_ids = abilityWaterbendIDs;
      }
      abilityWaterbendIDs = undefined;
      abilityRevealIDs = [];
      abilityRevealX = undefined;
      abilityDiscardIDs = [];
      abilityExileIDs = [];
      abilityTopIDs = [];
      abilityReturnIDs = [];
      abilityExilePermanentIDs = [];
      abilityUnattachIDs = [];
      abilityBlightIDs = [];
      abilityTapIDs = [];
      abilitySacrificeX = undefined;
      abilityDiscardX = undefined;
      abilityExileX = undefined;
      abilityExileCardX = undefined;
      abilityTapX = undefined;
      abilityCostBranch = undefined;
      guardedSendAction("activate_ability", params, viewerID ?? undefined);
      targeting.set(null);
      return;
    }
    // #5240: "collect evidence X, where X is the total mana value of the
    // permanents this spell targets" (Urgent Necropsy). The targets are
    // chosen before the total cost is determined (CR 601.2c, 601.2f), so
    // the graveyard picker opens now, with the floor these targets fix. X =
    // 0 has nothing to ask.
    const castChoices = state.choices ?? {};
    const evidence = castExileCardsCost(state.card, castChoices);
    if (evidence?.fromTargets && castChoices.exileIDs === undefined) {
      const sized = exileCostForTargets(evidence, targets);
      if (sized.exileIDs) {
        fireTargets({ ...state, choices: { ...castChoices, exileIDs: sized.exileIDs } }, targets);
        return;
      }
      exileCardsPrompt = {
        card: state.card,
        cost: sized.cost.cost,
        label: sized.cost.label,
        count: 0,
        choices: castChoices,
        manaValueMin: sized.cost.manaValueMin,
        afterTargets: { state, targets },
      };
      cancelTargeting();
      return;
    }
    const params: Record<string, unknown> = { instance_id: state.card.instance_id, targets };
    if (state.modes !== undefined) params.modes = state.modes;
    // #1563: the division, announced with the targets (CR 601.2d).
    const castDist = distributionOf(state);
    if (castDist) params.distribution = castDist;
    // #764: a modal activated ability sends its modes beside its
    // targets (CR 602.2b) — handled in the ability branch above.
    applyCastChoices(params, state.choices);
    guardedSendAction("cast_spell", params, viewerID ?? undefined);
    cancelTargeting();
  }

  // --- S21 sub-PR 2: activated abilities ------------------------
  //
  // Order of operations mirrors CR 601.2 / 602.2: choose the mode
  // (n/a today), pay the costs, then choose targets. So a sacrifice
  // cost is picked BEFORE targeting, and both are sent together in
  // one activate_ability — the server pays and announces atomically.
  //
  // The same modal serves both ability kinds: a CR 602 activated
  // ability (which may go on to target) and a CR 605 mana ability
  // whose cost sacrifices another permanent (Ashnod's Altar). The
  // prompt is tagged so confirm knows which action to send — mana
  // abilities never target, so they fire immediately.
  type SacrificePrompt =
    | { kind: "ability"; card: CardView; ability: ActivatedAbilityView }
    | { kind: "mana"; card: CardView; ability: ManaAbilityView };

  let sacrificePrompt = $state<SacrificePrompt | null>(null);

  const sacrificeOptions = $derived.by(() => {
    const p = sacrificePrompt;
    if (!p) return [];
    return orderSacrificeOptions(view.battlefield.cards, p.ability.sacrifice_options?.cards);
  });

  // #1213: the bounds the picker enforces. A fixed clause is N..N and
  // behaves exactly as it did; an open count ("sacrifice one or more
  // artifacts") is a floor with no ceiling, and a clause whose count
  // is the announced X has no printed bounds at all — the number
  // picked becomes the x_value.
  const sacrificeBounds = $derived(sacrificeRange(sacrificePrompt?.ability.sacrifice_options));

  // #1213: "Return a permanent you control to its owner's hand" as a
  // COST (Quirion Ranger, Master Transmuter, Meloku). The same picker
  // the sacrifice cost uses, one verb over, so there is one component
  // and one "Choose for me" rather than two. Carried on the side like
  // the discard picks, because the announce chain already takes eight
  // arguments.
  let abilityReturnPrompt = $state<{
    card: CardView;
    ability: ActivatedAbilityView;
  } | null>(null);
  let abilityReturnIDs: string[] = [];

  const abilityReturnOptions = $derived.by(() => {
    const p = abilityReturnPrompt;
    if (!p) return [];
    return orderSacrificeOptions(view.battlefield.cards, p.ability.return_options?.cards);
  });

  // #1600: "Exile a creature you control" as a cost (The Soul Stone's
  // harness, Altar of Bhaal, City of Shadows) — the return pick one
  // destination over, asked right after it, through the same picker
  // with the verb "Exile". Its own field on the wire,
  // `exile_permanent_ids`, because `exile_ids` names cards in a pile.
  let abilityExilePermanentPrompt = $state<{
    card: CardView;
    ability: ActivatedAbilityView;
  } | null>(null);
  let abilityExilePermanentIDs: string[] = [];
  // #5401: the X a "with total mana value X" exile announces — the
  // picked permanents' total mana value.
  let abilityExileX: number | undefined;
  // #5458 (S82): the X "Exile an artifact card with mana value X from your
  // graveyard" announces — the picked card's mana value (Osgir).
  let abilityExileCardX: number | undefined;

  const abilityExilePermanentOptions = $derived.by(() => {
    const p = abilityExilePermanentPrompt;
    if (!p) return [];
    // ADR 0137: craft's materials may be cards in your graveyard too.
    const me = view.seats.find((s) => s.id === viewerID);
    return exilePermanentOptions(
      view.battlefield.cards,
      me?.graveyard.cards,
      p.ability.exile_permanent_options?.cards,
    );
  });

  // #4799: "Unattach an Equipment from <this>" as a cost (Captain
  // America, First Avenger), asked after the exile pick through the same
  // picker with the verb "Unattach". A division may be sized from the
  // pick (divide.by_unattach), so it is made before the targets.
  let abilityUnattachPrompt = $state<{
    card: CardView;
    ability: ActivatedAbilityView;
  } | null>(null);
  let abilityUnattachIDs: string[] = [];

  const abilityUnattachOptions = $derived.by(() => {
    const p = abilityUnattachPrompt;
    if (!p) return [];
    return orderSacrificeOptions(view.battlefield.cards, p.ability.unattach_options?.cards);
  });

  // #4684: "Blight N" as a cost (Gristle Glutton), asked after the
  // unattach pick through the same picker with the verb "Blight". The
  // answer rides activate_ability as blight_ids.
  let abilityBlightPrompt = $state<{
    card: CardView;
    ability: ActivatedAbilityView;
  } | null>(null);
  let abilityBlightIDs: string[] = [];

  const abilityBlightOptions = $derived.by(() => {
    const p = abilityBlightPrompt;
    if (!p) return [];
    return orderSacrificeOptions(view.battlefield.cards, p.ability.blight_options?.cards);
  });

  // #1600: the same component on a MANA ability (Food Chain).
  let manaExilePermanentPrompt = $state<{
    card: CardView;
    ability: ManaAbilityView;
  } | null>(null);
  let manaExilePermanentIDs: string[] = [];

  const manaExilePermanentOptions = $derived.by(() => {
    const p = manaExilePermanentPrompt;
    if (!p) return [];
    return orderSacrificeOptions(view.battlefield.cards, p.ability.exile_permanent_options?.cards);
  });

  // #759: "Tap another untapped creature you control" as a cost — the
  // station ability (CR 702.184a). The same picker again with the verb
  // "Tap", asked right after the return pick and for the same reason:
  // it names permanents at announce (CR 602.2b). Skipped when the board
  // offers exactly the creatures the clause needs.
  let abilityTapPrompt = $state<{
    card: CardView;
    ability: ActivatedAbilityView;
  } | null>(null);
  let abilityTapIDs: string[] = [];

  const abilityTapOptions = $derived.by(() => {
    const p = abilityTapPrompt;
    if (!p) return [];
    return orderSacrificeOptions(view.battlefield.cards, p.ability.tap_others_options?.cards);
  });

  const abilityTapBounds = $derived(sacrificeRange(abilityTapPrompt?.ability.tap_others_options));

  // #758: the same fixed-count TapOthers component on a MANA
  // ability (Springleaf Drum). Kept beside the activated prompt but
  // with its own state because the two actions finish through
  // different payload builders.
  let manaTapPrompt = $state<{
    card: CardView;
    ability: ManaAbilityView;
  } | null>(null);
  let manaTapIDs: string[] = [];

  const manaTapOptions = $derived.by(() => {
    const p = manaTapPrompt;
    if (!p) return [];
    return orderSacrificeOptions(view.battlefield.cards, p.ability.tap_others_options?.cards);
  });

  // #1213: the X a "Sacrifice X Treasures" clause announces. It is
  // the SIZE of the payment rather than a number the player types, so
  // the X stepper is skipped for such an ability — asking twice could
  // only produce an announcement the server refuses.
  let abilitySacrificeX: number | undefined;
  // #2527: and the count picked for "Discard X cards" (Gix), the same
  // way: the number of cards the player discards IS the announcement.
  let abilityDiscardX: number | undefined;
  // #1421: the count picked for "Tap X" is the announcement, just
  // as the sacrifice picker supplies X for "Sacrifice X".
  let abilityTapX: number | undefined;

  // S27: a Vehicle's crew cost. Its own prompt rather than a reuse of
  // the sacrifice picker because crew is a many-pick with a POWER
  // floor, not a single pick — see CrewCostModal.
  let crewPrompt = $state<{ card: CardView; ability: ActivatedAbilityView } | null>(null);

  const crewOptions = $derived.by(() => {
    const p = crewPrompt;
    if (!p) return [];
    const ids = new Set(p.ability.crew_options?.cards ?? []);
    return view.battlefield.cards.filter((c) => ids.has(c.instance_id));
  });

  // The X picker for an ability whose cost carries {X} (CR 602.2b).
  // It sits in the same place in the ability's announcement that it
  // sits in a cast's: after the cost picks that name cards, before
  // targeting, and locked once sent.
  let xAbilityPrompt = $state<{
    card: CardView;
    ability: ActivatedAbilityView;
    sacrificeIDs: string[];
    crewIDs: string[];
    counter?: CounterPayment;
  } | null>(null);

  // #625: a "remove N counters" cost. Asked after the sacrifice / crew
  // picks and before X and targeting — all of them announce-time cost
  // choices (CR 602.2b) — and skipped outright when the server offers
  // exactly one permanent with exactly one kind, which is Dragon's
  // Hoard, Mikaeus, and Heart of Kiran with a single planeswalker.
  let counterPrompt = $state<{
    card: CardView;
    ability: ActivatedAbilityView;
    sacrificeIDs: string[];
    crewIDs: string[];
  } | null>(null);

  // #789: the same question for a MANA ability — Mage-Ring Network's
  // "any number of storage counters", a Vivid land whose kind or
  // permanent is ambiguous. One modal and one payload builder; only
  // the action it ends in differs, because a mana ability has no
  // targeting or X step after the cost.
  let manaCounterPrompt = $state<{
    card: CardView;
    ability: ManaAbilityView;
    sacrificeIDs?: string[];
  } | null>(null);

  // #660: the "Discard a creature card" component of an activated
  // ability's cost (CR 602.2b), and cycling's "Discard this card",
  // which needs no picker at all. Carried on the side rather than
  // threaded through every hop of the announce chain, which already
  // takes five arguments.
  let abilityDiscardPrompt = $state<{
    card: CardView;
    ability: ActivatedAbilityView;
  } | null>(null);
  let abilityDiscardIDs: string[] = [];

  // #4566: the branch of an either/or cost ("Sacrifice an artifact or
  // discard a nonland card"), asked before anything else and carried on
  // the side like the discard picks until the one activate_ability goes
  // out as `cost_branch`. undefined means the row has no branches.
  let abilityBranchPrompt = $state<{
    card: CardView;
    ability: ActivatedAbilityView;
  } | null>(null);
  let abilityCostBranch: number | undefined = undefined;
  const abilityBranchCard = $derived(
    abilityBranchPrompt
      ? ({
          ...abilityBranchPrompt.card,
          modes: costBranchModeSpec(abilityBranchPrompt.ability),
        } as CardView)
      : null,
  );
  function confirmAbilityBranch(modes: number[]): void {
    if (tableNotLive()) return;
    const p = abilityBranchPrompt;
    abilityBranchPrompt = null;
    if (!p || modes.length !== 1) return;
    afterAbilityBranch(p.card, p.ability, modes[0]);
  }
  // afterAbilityBranch folds the chosen branch into the row and runs the
  // ordinary announce chain on it.
  function afterAbilityBranch(card: CardView, ability: ActivatedAbilityView, k: number): void {
    abilityCostBranch = k;
    startAbilityCosts(card, withCostBranch(ability, k));
  }

  // #2598: the "Reveal X black cards from your hand" component of an
  // activated ability's cost (Martyr of Bones), asked first — before the
  // discard pick — because revealing is the cost nothing else depends on.
  // The cards picked are the announced X for the X form. Carried on the
  // side for the reason the discard picks are.
  let abilityRevealPrompt = $state<{
    card: CardView;
    ability: ActivatedAbilityView;
  } | null>(null);
  let abilityRevealIDs: string[] = [];
  let abilityRevealX: number | undefined;

  const abilityRevealOptions = $derived.by(() => {
    const p = abilityRevealPrompt;
    if (!p || !viewerID) return [];
    const ids = new Set(p.ability.reveal_cost_options ?? []);
    const me = view.seats.find((s) => s.id === viewerID);
    return (me?.hand.cards ?? []).filter((c) => ids.has(c.instance_id));
  });

  // The cards the clause admits, resolved out of the seat's hand. The
  // server already filtered them — a cost does not target, so nothing
  // narrows them further here.
  const abilityDiscardOptions = $derived.by(() => {
    const p = abilityDiscardPrompt;
    if (!p || !viewerID) return [];
    const ids = new Set(p.ability.discard_cost_options ?? []);
    const me = view.seats.find((s) => s.id === viewerID);
    return (me?.hand.cards ?? []).filter((c) => ids.has(c.instance_id));
  });

  // #1297: the "Exile N cards from your graveyard / hand" component of
  // an activated ability's cost (Grim Lavamancer, Holistic Wisdom),
  // asked right after the discard — the order the engine validates in.
  // Carried on the side for the reason the discard picks are.
  let abilityExilePrompt = $state<{
    card: CardView;
    ability: ActivatedAbilityView;
  } | null>(null);
  let abilityExileIDs: string[] = [];

  // The cards the clause admits, resolved out of whichever pile the
  // server says they are in.
  const abilityExileOptions = $derived.by(() => {
    const p = abilityExilePrompt;
    if (!p || !viewerID) return [];
    return exileCostOptionCards(
      view.seats.find((s) => s.id === viewerID),
      p.ability,
      view.exile,
      view.stack,
      view.seats,
    );
  });

  // ADR 0109 §7 (#1902): "Put a card from your hand on top of your
  // library" (Penance, Leashling), asked after the exile pick — the
  // order the engine validates in — with the discard picker. Carried on
  // the side for the reason the discard picks are.
  let abilityTopPrompt = $state<{
    card: CardView;
    ability: ActivatedAbilityView;
  } | null>(null);
  let abilityTopIDs: string[] = [];

  const abilityTopOptions = $derived.by(() => {
    const p = abilityTopPrompt;
    if (!p || !viewerID) return [];
    const ids = new Set(p.ability.top_cost_options ?? []);
    const me = view.seats.find((s) => s.id === viewerID);
    return (me?.hand.cards ?? []).filter((c) => ids.has(c.instance_id));
  });

  // ADR 0109 §7 and owner decision 3: the costs with nothing to pick —
  // "Discard a card at random" and "Exile the top N cards of your
  // library" — are confirmed once the card picks are made, so the
  // confirm can count the hand those picks leave.
  let abilityCostConfirmPrompt = $state<{
    card: CardView;
    ability: ActivatedAbilityView;
  } | null>(null);

  const abilityCostConfirmLines = $derived.by(() => {
    const p = abilityCostConfirmPrompt;
    if (!p || !viewerID) return [];
    const me = view.seats.find((s) => s.id === viewerID);
    const hand = randomDiscardPool(me, p.card.instance_id, [
      ...abilityDiscardIDs,
      ...abilityExileIDs,
      ...abilityTopIDs,
    ]);
    return costConfirmLines(p.ability, hand, me?.library.count ?? 0);
  });

  // #660: a card in hand projects its abilities on `zone_abilities`
  // and a permanent on `activated_abilities` — never both, because
  // the server filters by the zone the card is in (CR 113.6). One
  // lookup reads whichever is there; `index` means the same thing on
  // the wire either way.
  function abilitiesOf(card: CardView): ActivatedAbilityView[] {
    return card.activated_abilities ?? card.zone_abilities ?? [];
  }

  // #1221: the CR 307.1 window, for the zone browser's ability rows.
  // Every keyword that functions from a graveyard prints "only as a
  // sorcery", so without this a browsed unearth row would be
  // clickable during an opponent's combat and come back refused —
  // the failure mode ADR 0033 §1 cites. PlayerPanel derives the same
  // string for the battlefield and the hand; the browser is a
  // top-level modal with no panel above it, so Board derives it here.
  const browsedZoneSorcerySpeedBlocked = $derived(
    canActivateSorcerySpeedAbility(view, viewerID).reason ?? "",
  );

  function handleActivateAbility(card: CardView, index: number): void {
    const ability = abilitiesOf(card).find((a) => a.index === index);
    if (!ability) return;
    // #1310: a fresh announcement asks its own waterbend question; a
    // pick left over from one the player backed out of must not ride
    // along with this one.
    startedFrom(card.instance_id);
    resetAbilityPicks();
    // #4566: an either/or cost asks which branch first. One payable
    // branch is the answer, so it is taken without a question; none means
    // the row can't be paid (CR 118.3) and nothing is sent.
    if (abilityCostBranches(ability).length > 0) {
      const payable = payableCostBranches(ability);
      if (payable.length === 0) return;
      if (payable.length === 1) {
        afterAbilityBranch(card, ability, payable[0]);
        return;
      }
      abilityBranchPrompt = { card, ability };
      return;
    }
    startAbilityCosts(card, ability);
  }

  // The picks of an activation, carried on the side until it is sent.
  function resetAbilityPicks(): void {
    abilityWaterbendIDs = undefined;
    abilitySacrificeX = undefined;
    abilityDiscardX = undefined;
    abilityExileX = undefined;
    abilityExileCardX = undefined;
    abilityTapX = undefined;
    abilityRevealIDs = [];
    abilityRevealX = undefined;
    abilityDiscardIDs = [];
    abilityExileIDs = [];
    abilityTopIDs = [];
    abilityReturnIDs = [];
    abilityExilePermanentIDs = [];
    abilityUnattachIDs = [];
    abilityBlightIDs = [];
    abilityTapIDs = [];
    abilityCostBranch = undefined;
    abilityKeywordDivision = undefined;
  }

  // startAbilityCosts is the head of the announce chain once any
  // either/or branch is folded in (#4566).
  function startAbilityCosts(card: CardView, ability: ActivatedAbilityView): void {
    // #2598: "Reveal X black cards from your hand" is asked before the
    // rest. The X form always asks — how many is the question — and an
    // empty set of matching cards pays it at X=0 with nothing to pick; a
    // fixed count skips the picker when the hand holds exactly that many.
    if (ability.reveal_cost_count_from_x) {
      const options = ability.reveal_cost_options ?? [];
      if (options.length > 0) {
        abilityRevealPrompt = { card, ability };
        return;
      }
      afterAbilityRevealCost(card, ability, []);
      return;
    }
    if (ability.reveal_cost_n) {
      const options = ability.reveal_cost_options ?? [];
      if (options.length > ability.reveal_cost_n) {
        abilityRevealPrompt = { card, ability };
        return;
      }
      afterAbilityRevealCost(card, ability, options);
      return;
    }
    askAbilityDiscardCost(card, ability);
  }

  function confirmAbilityRevealCost(ids: string[]): void {
    if (tableNotLive()) return;
    const p = abilityRevealPrompt;
    abilityRevealPrompt = null;
    if (!p) return;
    afterAbilityRevealCost(p.card, p.ability, ids);
  }

  // afterAbilityRevealCost records the reveal picks and goes on to the
  // discard question. For the X form the number revealed IS the
  // announced X, so the X stepper has nothing left to ask.
  function afterAbilityRevealCost(
    card: CardView,
    ability: ActivatedAbilityView,
    revealIDs: string[],
  ): void {
    abilityRevealIDs = revealIDs;
    abilityRevealX = ability.reveal_cost_count_from_x ? revealIDs.length : undefined;
    askAbilityDiscardCost(card, ability);
  }

  // askAbilityDiscardCost is the head of the card-cost chain.
  function askAbilityDiscardCost(card: CardView, ability: ActivatedAbilityView): void {
    // #660: the discard payment is asked FIRST, as the cast flow asks
    // its own — it is the cost most likely to make a player back out.
    // Skipped when the hand holds exactly the cards the clause
    // demands: a modal with one possible answer is a worse version of
    // no modal.
    // ADR 0109 §7: a random discard names nothing — it is confirmed
    // below, with the library exile, rather than picked here.
    // #2527: "Discard X cards" always asks — how many is the question,
    // so there is no hand size at which the answer is forced. An empty
    // hand pays it at X=0 with nothing to pick.
    if (ability.discard_cost_count_from_x) {
      const options = ability.discard_cost_options ?? [];
      if (options.length > 0) {
        abilityDiscardPrompt = { card, ability };
        return;
      }
      afterAbilityDiscardCost(card, ability, []);
      return;
    }
    if (ability.discard_cost_n && !ability.discard_cost_random) {
      const options = ability.discard_cost_options ?? [];
      // #4896: "with different names" asks even at exactly N options:
      // they may share a name, and the picker says so.
      if (
        options.length > ability.discard_cost_n ||
        ability.discard_cost_different_names ||
        ability.discard_cost_same_name
      ) {
        abilityDiscardPrompt = { card, ability };
        return;
      }
      afterAbilityDiscardCost(card, ability, options);
      return;
    }
    afterAbilityDiscardCost(card, ability, []);
  }

  // afterAbilityDiscardCost is the rest of the announce chain with the
  // discard picks in hand: the sacrifice picker, the crew picker, the
  // counter cost, then X and targeting.
  function afterAbilityDiscardCost(
    card: CardView,
    ability: ActivatedAbilityView,
    discardIDs: string[],
  ): void {
    abilityDiscardIDs = discardIDs;
    // #2527: the cards picked for "Discard X cards" are the announced
    // X, so the X stepper has nothing left to ask.
    abilityDiscardX = ability.discard_cost_count_from_x ? discardIDs.length : undefined;
    // #2190: and the card picked for "Discard a card with mana value X"
    // IS the announcement: its mana value is X, for the target clause
    // that follows as much as for the engine.
    if (ability.discard_cost_mana_value_x) {
      abilityDiscardX = discardedManaValue(
        view.seats.find((s) => s.id === viewerID)?.hand.cards,
        discardIDs,
      );
    }
    // #1297: the exile pick next — the same card-shaped question one
    // component over, skipped the same way when the pile holds exactly
    // what the clause demands.
    if (ability.exile_cost_any_number) {
      // "Exile any number of … with N or more <colour> mana symbols":
      // always a choice, so the picker opens and names the running total.
      abilityExilePrompt = { card, ability };
      return;
    }
    if (ability.exile_cost_n) {
      const options = ability.exile_cost_options ?? [];
      if (options.length > ability.exile_cost_n) {
        abilityExilePrompt = { card, ability };
        return;
      }
      afterAbilityExileCost(card, ability, options);
      return;
    }
    afterAbilityExileCost(card, ability, []);
  }

  function confirmAbilityExileCost(ids: string[]): void {
    if (tableNotLive()) return;
    const p = abilityExilePrompt;
    abilityExilePrompt = null;
    if (!p) return;
    afterAbilityExileCost(p.card, p.ability, ids);
  }

  // afterAbilityExileCost is the rest of the announce chain once the
  // exile pick is made: the put-on-top pick, the confirm for the costs
  // with nothing to pick (ADR 0109 §7), then afterAbilityCardCosts.
  function afterAbilityExileCost(
    card: CardView,
    ability: ActivatedAbilityView,
    exileIDs: string[],
  ): void {
    abilityExileIDs = exileIDs;
    // #5458 (S82): the card picked for "with mana value X" IS the
    // announcement: its mana value is X.
    abilityExileCardX = ability.exile_cost_mana_value_x
      ? discardedManaValue(view.seats.find((s) => s.id === viewerID)?.graveyard.cards, exileIDs)
      : undefined;
    // ADR 0109 §7: the card put on top of the library, skipped the same
    // way when the hand holds exactly what the clause demands.
    if (ability.top_cost_n) {
      const options = ability.top_cost_options ?? [];
      if (options.length > ability.top_cost_n) {
        abilityTopPrompt = { card, ability };
        return;
      }
      afterAbilityTopCost(card, ability, options);
      return;
    }
    afterAbilityTopCost(card, ability, []);
  }

  function confirmAbilityTopCost(ids: string[]): void {
    if (tableNotLive()) return;
    const p = abilityTopPrompt;
    abilityTopPrompt = null;
    if (!p) return;
    afterAbilityTopCost(p.card, p.ability, ids);
  }

  // afterAbilityTopCost confirms the costs with nothing to pick, then
  // goes on to the permanent-naming picks.
  function afterAbilityTopCost(
    card: CardView,
    ability: ActivatedAbilityView,
    topIDs: string[],
  ): void {
    abilityTopIDs = topIDs;
    if (needsCostConfirm(ability)) {
      abilityCostConfirmPrompt = { card, ability };
      return;
    }
    afterAbilityCardCosts(card, ability);
  }

  function confirmAbilityCostConfirm(): void {
    if (tableNotLive()) return;
    const p = abilityCostConfirmPrompt;
    abilityCostConfirmPrompt = null;
    if (!p) return;
    afterAbilityCardCosts(p.card, p.ability);
  }

  // afterAbilityCardCosts is the rest of the announce chain once every
  // card-shaped cost is answered: the return, tap, sacrifice and crew
  // pickers, the counter cost, then X and targeting.
  function afterAbilityCardCosts(card: CardView, ability: ActivatedAbilityView): void {
    // #1213: the return-to-hand pick, in the same place the sacrifice
    // pick sits — both are announce-time cost choices (CR 602.2b) and
    // both name permanents. Skipped when the board offers exactly the
    // permanents the clause demands, for the reason the discard
    // picker is: a modal with one possible answer is a worse version
    // of no modal.
    if (ability.return_options) {
      const options = ability.return_options.cards ?? [];
      const need = ability.return_options.max ?? ability.return_options.min ?? 1;
      if (options.length > need) {
        abilityReturnPrompt = { card, ability };
        return;
      }
      abilityReturnIDs = options;
    } else {
      abilityReturnIDs = [];
    }
    askAbilityExilePermanentCost(card, ability);
  }

  // #1600: the exile-a-permanent pick, after the return pick and for
  // the same reason, skipped the same way when the board offers exactly
  // the permanents the clause demands.
  // ADR 0137's amendment: craft's "one or more" and set rules ask
  // whenever there is a choice to make (exilePermanentAutoPick).
  function askAbilityExilePermanentCost(card: CardView, ability: ActivatedAbilityView): void {
    const auto = exilePermanentAutoPick(ability.exile_permanent_options);
    if (auto === null) {
      abilityExilePermanentPrompt = { card, ability };
      return;
    }
    abilityExilePermanentIDs = auto;
    abilityExileX = exileTotalX(ability, auto);
    askAbilityUnattachCost(card, ability);
  }

  // exileTotalX is the X a "with total mana value X" exile cost (#5401,
  // Fabrication Foundry) announces with these picks, or undefined for
  // any other exile cost.
  function exileTotalX(ability: ActivatedAbilityView, ids: string[]): number | undefined {
    if (!ability.exile_permanent_total_mana_value_x) return undefined;
    return exiledTotalManaValue(view.battlefield.cards, ids);
  }

  function confirmAbilityExilePermanentCost(ids: string[]): void {
    if (tableNotLive()) return;
    const p = abilityExilePermanentPrompt;
    abilityExilePermanentPrompt = null;
    if (!p) return;
    abilityExilePermanentIDs = ids;
    abilityExileX = exileTotalX(p.ability, ids);
    askAbilityUnattachCost(p.card, p.ability);
  }

  // #4799: the unattach pick, after the exile pick, skipped when exactly
  // the Equipment the cost demands is attached.
  function askAbilityUnattachCost(card: CardView, ability: ActivatedAbilityView): void {
    const opts = ability.unattach_options;
    if (opts) {
      const options = opts.cards ?? [];
      const need = opts.max ?? opts.min ?? 1;
      if (options.length > need) {
        abilityUnattachPrompt = { card, ability };
        return;
      }
      abilityUnattachIDs = options;
    } else {
      abilityUnattachIDs = [];
    }
    askAbilityBlightCost(card, ability);
  }

  function confirmAbilityUnattachCost(ids: string[]): void {
    if (tableNotLive()) return;
    const p = abilityUnattachPrompt;
    abilityUnattachPrompt = null;
    if (!p) return;
    abilityUnattachIDs = ids;
    askAbilityBlightCost(p.card, p.ability);
  }

  // #4684: the blight pick ("{T}, Blight 1:", Gristle Glutton), after
  // the unattach pick: which creature you control takes the -1/-1
  // counters. Skipped when you control exactly one that could.
  function askAbilityBlightCost(card: CardView, ability: ActivatedAbilityView): void {
    // S9-12: "Blight X" asks for its creature here too, before X; at
    // X = 0 the server accepts the pick and puts nothing on it.
    const options = ability.blight || ability.blight_x ? (ability.blight_options?.cards ?? []) : [];
    if (options.length > 1) {
      abilityBlightPrompt = { card, ability };
      return;
    }
    abilityBlightIDs = options;
    askAbilityTapCost(card, ability);
  }

  function confirmAbilityBlightCost(ids: string[]): void {
    if (tableNotLive()) return;
    const p = abilityBlightPrompt;
    abilityBlightPrompt = null;
    if (!p) return;
    abilityBlightIDs = ids;
    askAbilityTapCost(p.card, p.ability);
  }

  // #759: the tap-another pick, then the rest of the chain.
  function askAbilityTapCost(card: CardView, ability: ActivatedAbilityView): void {
    if (ability.tap_others_options) {
      const options = ability.tap_others_options.cards ?? [];
      const need = ability.tap_others_options.max ?? ability.tap_others_options.min ?? 1;
      // #5669: a tapped source that pays its own untap clause has to be
      // the one named, or its {T} can't be paid (CR 601.2h).
      if (ability.tap_others_frees_source && need === 1) {
        abilityTapIDs = [card.instance_id];
        afterAbilityPermanentPicks(card, ability);
        return;
      }
      if (ability.tap_others_options.count_from_x || options.length > need) {
        abilityTapPrompt = { card, ability };
        return;
      }
      abilityTapIDs = options;
    } else {
      abilityTapIDs = [];
    }
    afterAbilityPermanentPicks(card, ability);
  }

  // The chain once the permanent-naming picks (return, tap) are made:
  // the sacrifice picker, the crew picker, the counter cost.
  function afterAbilityPermanentPicks(card: CardView, ability: ActivatedAbilityView): void {
    if (ability.sacrifice_options) {
      sacrificePrompt = { kind: "ability", card, ability };
      return;
    }
    if (ability.crew_cost) {
      crewPrompt = { card, ability };
      return;
    }
    askCounterCost(card, ability, [], []);
  }

  function confirmAbilityTapCost(ids: string[]): void {
    if (tableNotLive()) return;
    const p = abilityTapPrompt;
    abilityTapPrompt = null;
    if (!p) return;
    abilityTapIDs = ids;
    abilityTapX = p.ability.tap_others_options?.count_from_x ? ids.length : undefined;
    afterAbilityPermanentPicks(p.card, p.ability);
  }

  function confirmAbilityDiscardCost(ids: string[]): void {
    if (tableNotLive()) return;
    const p = abilityDiscardPrompt;
    abilityDiscardPrompt = null;
    if (!p) return;
    afterAbilityDiscardCost(p.card, p.ability, ids);
  }

  // #1213: the return pick answered. The discard picks are already on
  // the side, so the chain resumes at the sacrifice picker.
  function confirmAbilityReturnCost(ids: string[]): void {
    if (tableNotLive()) return;
    const p = abilityReturnPrompt;
    abilityReturnPrompt = null;
    if (!p) return;
    abilityReturnIDs = ids;
    askAbilityExilePermanentCost(p.card, p.ability);
  }

  function askCounterCost(
    card: CardView,
    ability: ActivatedAbilityView,
    sacrificeIDs: string[],
    crewIDs: string[],
  ): void {
    if (!hasCounterCost(ability)) {
      continueActivation(card, ability, sacrificeIDs, crewIDs);
      return;
    }
    const auto = autoCounterChoice(ability);
    if (auto) {
      continueActivation(
        card,
        ability,
        sacrificeIDs,
        crewIDs,
        undefined,
        counterPaymentParams(ability, auto),
      );
      return;
    }
    counterPrompt = { card, ability, sacrificeIDs, crewIDs };
  }

  function confirmCounterCost(choices: CounterChoice[]): void {
    if (tableNotLive()) return;
    const p = counterPrompt;
    const m = manaCounterPrompt;
    counterPrompt = null;
    manaCounterPrompt = null;
    // #789: the same prompt serves a mana ability's counter cost —
    // one component, one picker — so the confirm routes to whichever
    // activation opened it.
    if (m) {
      sendManaAbility(m.card, m.ability, counterPaymentParams(m.ability, choices), m.sacrificeIDs);
      return;
    }
    if (!p) return;
    continueActivation(
      p.card,
      p.ability,
      p.sacrificeIDs,
      p.crewIDs,
      undefined,
      counterPaymentParams(p.ability, choices),
    );
  }

  function confirmCrew(instanceIDs: string[]): void {
    if (tableNotLive()) return;
    const p = crewPrompt;
    crewPrompt = null;
    if (!p) return;
    askCounterCost(p.card, p.ability, [], instanceIDs);
  }

  function confirmAbilityX(x: number): void {
    if (tableNotLive()) return;
    const p = xAbilityPrompt;
    xAbilityPrompt = null;
    if (!p) return;
    continueActivation(p.card, p.ability, p.sacrificeIDs, p.crewIDs, x, p.counter);
  }

  // S21, widened in #789: a mana ability whose cost still needs an
  // answer, handed up by PlayerPanel because the pickers are
  // board-wide. Sacrifice first, then counters — the order the engine
  // validates and pays them in.
  function handleManaAbilityCost(
    card: CardView,
    ability: ManaAbilityView,
    colors: string[] = [],
  ): void {
    // #1443: the colour the anchored picker already has, held for the
    // one action at the end of the chain. Set at the chain's start, so
    // a chain that was cancelled cannot leak its colour into the next.
    startedFrom(card.instance_id);
    resetManaCostPayment();
    manaColors = colors;
    // #5397: an either/or cost (forage, Thornvault Forager) asks which
    // way to pay first, through the branch picker the CR 602 chain uses.
    // One payable branch is the answer and is taken without a question;
    // none means the row can't be paid (CR 118.3) and nothing is sent.
    if (abilityCostBranches(ability).length > 0) {
      const payable = payableCostBranches(ability);
      if (payable.length === 0) return;
      if (payable.length === 1) {
        afterManaBranch(card, ability, payable[0]);
        return;
      }
      manaBranchPrompt = { card, ability };
      return;
    }
    startManaCardCosts(card, ability);
  }

  // #6125: the X of a mana ability with {X} in its cost, carried on the
  // side like the discard picks until the one activate_mana_ability goes
  // out as `x_value`.
  let manaXPrompt = $state<{ card: CardView; ability: ManaAbilityView } | null>(null);
  let manaXValue: number | undefined = undefined;
  function confirmManaX(x: number): void {
    if (tableNotLive()) return;
    const p = manaXPrompt;
    manaXPrompt = null;
    if (!p) return;
    manaXValue = x;
    startManaCardCosts(p.card, p.ability);
  }

  // #5397: the branch of a mana ability's either/or cost, carried on the
  // side like the discard picks until the one activate_mana_ability goes
  // out as `cost_branch`. undefined means the row has no branches.
  let manaBranchPrompt = $state<{
    card: CardView;
    ability: ManaAbilityView;
  } | null>(null);
  let manaCostBranch: number | undefined = undefined;
  const manaBranchCard = $derived(
    manaBranchPrompt
      ? ({
          ...manaBranchPrompt.card,
          modes: costBranchModeSpec(manaBranchPrompt.ability),
        } as CardView)
      : null,
  );
  function confirmManaBranch(modes: number[]): void {
    if (tableNotLive()) return;
    const p = manaBranchPrompt;
    manaBranchPrompt = null;
    if (!p || modes.length !== 1) return;
    afterManaBranch(p.card, p.ability, modes[0]);
  }
  // afterManaBranch folds the chosen branch into the row and runs the
  // ordinary mana cost chain on it: the graveyard branch's exile picker or
  // the Food branch's sacrifice picker.
  function afterManaBranch(card: CardView, ability: ManaAbilityView, k: number): void {
    manaCostBranch = k;
    startManaCardCosts(card, withCostBranch(ability, k));
  }

  // startManaCardCosts is the head of the mana cost chain once any
  // either/or branch is folded in (#5397).
  function startManaCardCosts(card: CardView, ability: ManaAbilityView): void {
    // #6101: "Choose a player. That player adds …" (Spectral Searchlight)
    // asks which player first; the rest of the chain follows the answer.
    if (ability.chosen_player && manaChosenPlayer === undefined) {
      manaPlayerPrompt = { card, ability };
      return;
    }
    // #6125: an {X} in the mana ability's own cost (Wizard's Rockets) is
    // asked first. A "Sacrifice X Goats" clause needs no prompt: the
    // permanents picked are the X (confirmSacrifice).
    if (ability.demands_x && !ability.sacrifice_options?.count_from_x && manaXValue === undefined) {
      manaXPrompt = { card, ability };
      return;
    }
    // #6085: "Reveal any number of …" (Rosheen, Roaring Prophet) first —
    // how many to show is the question, so it always asks while the hand
    // holds a matching card, and an empty set is a legal answer.
    if (ability.reveal_cost_any_number && (ability.reveal_cost_options?.length ?? 0) > 0) {
      manaRevealPrompt = { card, ability };
      return;
    }
    manaRevealIDs = [];
    askManaDiscardCost(card, ability);
  }

  // #6101: the player a "Choose a player" row names, carried on the side
  // until the one activate_mana_ability goes out as `chosen_player`.
  let manaPlayerPrompt = $state<{ card: CardView; ability: ManaAbilityView } | null>(null);
  let manaChosenPlayer: string | undefined = undefined;
  const manaPlayerOptions = $derived(chosenPlayerOptions(view.seats, viewerID ?? undefined));
  function confirmManaChosenPlayer(id: string): void {
    if (tableNotLive()) return;
    const p = manaPlayerPrompt;
    manaPlayerPrompt = null;
    if (!p) return;
    manaChosenPlayer = id;
    startManaCardCosts(p.card, p.ability);
  }

  // #6085: the reveal picks, carried on the side like the discard picks
  // until the one activate_mana_ability goes out as `reveal_ids`.
  let manaRevealPrompt = $state<{
    card: CardView;
    ability: ManaAbilityView;
  } | null>(null);
  let manaRevealIDs: string[] = [];

  const manaRevealOptions = $derived.by(() => {
    const p = manaRevealPrompt;
    if (!p || !viewerID) return [];
    const ids = new Set(p.ability.reveal_cost_options ?? []);
    const me = view.seats.find((s) => s.id === viewerID);
    return (me?.hand.cards ?? []).filter((c) => ids.has(c.instance_id));
  });

  function confirmManaRevealCost(ids: string[]): void {
    if (tableNotLive()) return;
    const p = manaRevealPrompt;
    manaRevealPrompt = null;
    if (!p) return;
    manaRevealIDs = ids;
    askManaDiscardCost(p.card, p.ability);
  }

  function askManaDiscardCost(card: CardView, ability: ManaAbilityView): void {
    // #1213: the discard pick first, as the CR 602 chain asks its own
    // — it is the cost most likely to make a player back out — and
    // skipped when the hand holds exactly what the clause demands.
    if (ability.discard_cost_n) {
      const options = ability.discard_cost_options ?? [];
      if (options.length > ability.discard_cost_n) {
        manaDiscardPrompt = { card, ability };
        return;
      }
      manaDiscardIDs = options;
    } else {
      manaDiscardIDs = [];
    }
    askManaExileCost(card, ability);
  }

  // #1283: the exile-a-card pick (Cadaverous Bloom), after the discard
  // and before the sacrifice — the order the engine validates in —
  // and skipped the same way when the hand holds exactly what the
  // clause demands. The same modal as the discard, with the verb
  // changed, because the question is the same one; the answer rides
  // its own field, `exile_ids`, because the component is not.
  function askManaExileCost(card: CardView, ability: ManaAbilityView): void {
    // Collect evidence N (Cryptex): always a choice, so the picker opens
    // and names the running mana value total, as the CR 602 row's does.
    if (ability.exile_cost_any_number) {
      manaExilePrompt = { card, ability };
      return;
    }
    if (ability.exile_cost_n) {
      const options = ability.exile_cost_options ?? [];
      if (options.length > ability.exile_cost_n) {
        manaExilePrompt = { card, ability };
        return;
      }
      manaExileIDs = options;
    } else {
      manaExileIDs = [];
    }
    afterManaCardCosts(card, ability);
  }

  // The rest of the mana-ability chain once the card-shaped costs are
  // answered: exile-a-permanent, tap-another, sacrifice, then the
  // counter cost.
  function afterManaCardCosts(card: CardView, ability: ManaAbilityView): void {
    // #1600: Food Chain's "Exile a creature you control", skipped when
    // the board offers exactly the permanents the clause demands.
    if (ability.exile_permanent_options) {
      const options = ability.exile_permanent_options.cards ?? [];
      const need = ability.exile_permanent_options.max ?? ability.exile_permanent_options.min ?? 1;
      if (options.length > need) {
        manaExilePermanentPrompt = { card, ability };
        return;
      }
      manaExilePermanentIDs = options;
    } else {
      manaExilePermanentIDs = [];
    }
    askManaTapCost(card, ability);
  }

  function confirmManaExilePermanentCost(ids: string[]): void {
    if (tableNotLive()) return;
    const p = manaExilePermanentPrompt;
    manaExilePermanentPrompt = null;
    if (!p) return;
    manaExilePermanentIDs = ids;
    askManaTapCost(p.card, p.ability);
  }

  function askManaTapCost(card: CardView, ability: ManaAbilityView): void {
    if (ability.tap_others_options) {
      const options = ability.tap_others_options.cards ?? [];
      if (manaTapNeedsPicker(ability.tap_others_options)) {
        manaTapPrompt = { card, ability };
        return;
      }
      manaTapIDs = options;
    } else {
      manaTapIDs = [];
    }
    afterManaTapCost(card, ability);
  }

  function confirmManaTapCost(ids: string[]): void {
    if (tableNotLive()) return;
    const p = manaTapPrompt;
    manaTapPrompt = null;
    if (!p) return;
    manaTapIDs = ids;
    afterManaTapCost(p.card, p.ability);
  }

  function afterManaTapCost(card: CardView, ability: ManaAbilityView): void {
    if (ability.sacrifice_options) {
      sacrificePrompt = { kind: "mana", card, ability };
      return;
    }
    askManaCounterCost(card, ability);
  }

  let manaExilePrompt = $state<{
    card: CardView;
    ability: ManaAbilityView;
  } | null>(null);
  let manaExileIDs: string[] = [];

  const manaExileOptions = $derived.by(() => {
    const p = manaExilePrompt;
    if (!p || !viewerID) return [];
    // #1297: out of whichever pile the clause reads, as the CR 602
    // owner's picker does.
    return exileCostOptionCards(
      view.seats.find((s) => s.id === viewerID),
      p.ability,
    );
  });

  function confirmManaExileCost(ids: string[]): void {
    if (tableNotLive()) return;
    const p = manaExilePrompt;
    manaExilePrompt = null;
    if (!p) return;
    manaExileIDs = ids;
    afterManaCardCosts(p.card, p.ability);
  }

  // #1213: the mana-ability half of #660's discard picker. The same
  // modal, the same wire field, a different action to end in —
  // Skirge Familiar's "Discard a card: Add {B}".
  let manaDiscardPrompt = $state<{
    card: CardView;
    ability: ManaAbilityView;
  } | null>(null);
  let manaDiscardIDs: string[] = [];
  // #1443: the colours named at the card for the mana ability whose
  // cost chain is open (see handleManaAbilityCost).
  let manaColors: string[] = [];

  const manaDiscardOptions = $derived.by(() => {
    const p = manaDiscardPrompt;
    if (!p || !viewerID) return [];
    const ids = new Set(p.ability.discard_cost_options ?? []);
    const me = view.seats.find((s) => s.id === viewerID);
    return (me?.hand.cards ?? []).filter((c) => ids.has(c.instance_id));
  });

  function confirmManaDiscardCost(ids: string[]): void {
    if (tableNotLive()) return;
    const p = manaDiscardPrompt;
    manaDiscardPrompt = null;
    if (!p) return;
    manaDiscardIDs = ids;
    askManaExileCost(p.card, p.ability);
  }

  // askManaCounterCost is askCounterCost's mana-ability twin: the same
  // component, the same picker, the same auto-skip when there is only
  // one way to pay (every Vivid land, Ramos). It exists separately
  // only because a mana ability has no targeting or X step after the
  // cost — the action goes straight out.
  function askManaCounterCost(card: CardView, ability: ManaAbilityView): void {
    if (!hasCounterCost(ability)) {
      sendManaAbility(card, ability, {});
      return;
    }
    const auto = autoCounterChoice(ability);
    if (auto) {
      sendManaAbility(card, ability, counterPaymentParams(ability, auto));
      return;
    }
    manaCounterPrompt = { card, ability };
  }

  function sendManaAbility(
    card: CardView,
    ability: ManaAbilityView,
    counter: CounterPayment,
    sacrificeIDs?: string[],
  ): void {
    guardedSendAction(
      "activate_mana_ability",
      {
        card_id: card.instance_id,
        ability_index: ability.index,
        // ADR 0093: the row this click meant, so a stale one is refused.
        ...manaAbilityRef(card, ability.index),
        ...(sacrificeIDs && sacrificeIDs.length > 0 ? { sacrifice_ids: sacrificeIDs } : {}),
        // #758: absent on ordinary mana abilities, as every optional
        // cost-payment field is.
        ...manaTapPayment(manaTapIDs),
        // #1213: omitted when empty, so every payload a client sent
        // before this field existed is byte-for-byte unchanged.
        ...(manaDiscardIDs.length > 0 ? { discard_ids: manaDiscardIDs } : {}),
        // #1283: the same posture — absent unless the ability exiles.
        ...(manaExileIDs.length > 0 ? { exile_ids: manaExileIDs } : {}),
        // #1600: and the permanents an exile-a-permanent cost names.
        ...manaExilePermanentPayment(manaExilePermanentIDs),
        // #6085: absent unless Rosheen's reveal named a card.
        ...(manaRevealIDs.length > 0 ? { reveal_ids: manaRevealIDs } : {}),
        ...counter,
        // #1443: absent unless the picker named a colour. #6101: and
        // never beside another chosen player, who names their own.
        ...manaColorParams(
          manaColorsForChosenPlayer(manaColors, manaChosenPlayer, viewerID ?? undefined),
        ),
        // #6101: absent unless the row asked "Choose a player".
        ...manaChosenPlayerPayment(manaChosenPlayer),
        // #5397: absent unless the row's cost is an either/or (forage).
        ...manaCostBranchPayment(manaCostBranch),
        // #6125: the X — asked for an {X}, or the number a "Sacrifice X"
        // clause sacrificed. Absent for every other row.
        ...manaXPayment(ability, manaXValue, sacrificeIDs),
      },
      viewerID ?? undefined,
    );
    resetManaCostPayment();
  }

  function resetManaCostPayment(): void {
    manaXValue = undefined;
    manaRevealIDs = [];
    manaDiscardIDs = [];
    manaExileIDs = [];
    manaExilePermanentIDs = [];
    manaTapIDs = [];
    manaColors = [];
    manaCostBranch = undefined;
    manaChosenPlayer = undefined;
  }

  // #170: an ability row picked from the admin context menu. Same two
  // destinations PlayerPanel routes to — the sacrifice picker when the
  // cost needs one, otherwise straight to the action / targeting flow.
  function handleMenuActivate(card: CardView, activate: MenuActivate): void {
    if (activate.kind === "ability") {
      handleActivateAbility(card, activate.index);
      return;
    }
    // #5896: a graveyard card's rows ride `zone_mana_abilities`.
    const ability = (card.mana_abilities ?? card.zone_mana_abilities ?? []).find(
      (a) => a.index === activate.index,
    );
    if (ability && manaAbilityNeedsPrompt(ability)) {
      handleManaAbilityCost(card, ability, activate.colors);
      return;
    }
    // #1443: the anchored picker's colour rides the activation.
    const params = {
      card_id: card.instance_id,
      ability_index: activate.index,
      ...manaAbilityRef(card, activate.index),
      ...manaColorParams(activate.colors),
    };
    // #1864: an "Any player may activate this ability" row on another
    // player's permanent (Mana Cache) is the viewer's activation, and the
    // mana goes to the viewer's pool (CR 602.1a, CR 106.4).
    // Off the battlefield the owner is the activator (CR 108.4).
    const activator =
      ability?.any_player && viewerID && card.controller !== viewerID
        ? viewerID
        : card.controller || card.owner;
    guardedSendAction("activate_mana_ability", params, activator);
  }

  function confirmSacrifice(instanceIDs: string[]): void {
    if (tableNotLive()) return;
    const p = sacrificePrompt;
    sacrificePrompt = null;
    if (!p) return;
    if (p.kind === "mana") {
      // #789: a mana ability could in principle carry both halves, so
      // the counter question is asked after the sacrifice one — the
      // order the engine validates them in.
      if (counterCostNeedsPrompt(p.ability)) {
        manaCounterPrompt = { card: p.card, ability: p.ability, sacrificeIDs: instanceIDs };
        return;
      }
      const auto = autoCounterChoice(p.ability);
      sendManaAbility(
        p.card,
        p.ability,
        counterPaymentParams(p.ability, auto ?? undefined),
        instanceIDs,
      );
      return;
    }
    // #1213: "Sacrifice X Treasures" announces its count AS the X
    // (CR 602.2b), so the payment the player just made is the
    // announcement and the X stepper has nothing left to ask.
    abilitySacrificeX = p.ability.sacrifice_options?.count_from_x ? instanceIDs.length : undefined;
    askCounterCost(p.card, p.ability, instanceIDs, []);
  }

  // continueActivation is the post-cost half: enter targeting for an
  // ability that targets, or fire straight away.
  function continueActivation(
    card: CardView,
    ability: ActivatedAbilityView,
    sacrificeIDs: string[],
    crewIDs: string[] = [],
    xValue?: number,
    counter?: CounterPayment,
    modes?: number[],
    phyrexianLife?: number,
  ): void {
    // CR 602.2b: X is announced with the other choices and before
    // any cost is paid, so the picker opens after the cost picks
    // that name cards and before the targeting step — the same
    // position it holds in a cast's prompt chain.
    if (ability.demands_x && xValue === undefined) {
      // #1213: unless the sacrifice payment already answered it.
      if (abilitySacrificeX !== undefined) {
        xValue = abilitySacrificeX;
      } else if (abilityTapX !== undefined) {
        xValue = abilityTapX;
      } else if (abilityDiscardX !== undefined) {
        xValue = abilityDiscardX;
      } else if (abilityRevealX !== undefined) {
        xValue = abilityRevealX;
      } else if (abilityExileCardX !== undefined) {
        xValue = abilityExileCardX;
      } else if (abilityExileX !== undefined) {
        // #5401: and the artifacts picked for "with total mana value X".
        xValue = abilityExileX;
      } else {
        xAbilityPrompt = { card, ability, sacrificeIDs, crewIDs, counter };
        return;
      }
    }
    // CR 107.4f / CR 602.2b (#917, #916): the ability's Phyrexian
    // symbols. Same question the cast chain asks, in the same place —
    // after X, before the modes and the targets — and the same
    // stepper asks it, told to price the ABILITY's cost.
    //
    // ADR 0131: the same rule as the cast's. A printed Phyrexian symbol
    // always asks; when every symbol is a granted one (K'rrik's {B}) it
    // asks only if the preview, with nothing claimed, says mana is short.
    if (phyrexianLife === undefined) {
      const symbols = phyrexianSymbolsForAbility(ability);
      const granted = phyrexianGrantedForAbility(ability);
      if (onlyGrantedSymbols(symbols, granted)) {
        if (
          !$settings.gameplay.strictMana ||
          !shouldAskPhyrexianLife(symbols, viewerLife, granted, true)
        ) {
          // Nothing to ask: strict payment is off, or CR 119.4 leaves no
          // symbol to buy. Continue claiming nothing.
          continueActivation(card, ability, sacrificeIDs, crewIDs, xValue, counter, modes, 0);
          return;
        }
        fetchAutoTapPreview(view.id, card.instance_id, { xValue, abilityIndex: ability.index })
          .then((p) => {
            if (p.ok) {
              continueActivation(card, ability, sacrificeIDs, crewIDs, xValue, counter, modes, 0);
            } else {
              phyrexianAbilityPrompt = {
                card,
                ability,
                sacrificeIDs,
                crewIDs,
                xValue,
                counter,
                modes,
                suggest: true,
              };
            }
          })
          .catch(() =>
            continueActivation(card, ability, sacrificeIDs, crewIDs, xValue, counter, modes, 0),
          );
        return;
      }
      if (shouldAskPhyrexianLife(symbols, viewerLife, granted, true)) {
        phyrexianAbilityPrompt = {
          card,
          ability,
          sacrificeIDs,
          crewIDs,
          xValue,
          counter,
          modes,
          // #7796: the cast's rule, for an ability's printed symbol.
          suggest: suggestPhyrexianLife($settings.gameplay.strictMana),
        };
        return;
      }
    }
    // #1310, CR 701.67a: "Waterbend {N}:" — which untapped artifacts
    // and creatures pay part of it. After X, because a Waterbend {X}
    // has no size until X is announced; before the modes and targets,
    // because it is a cost and the cast chain asks its own convoke /
    // waterbend taps in the same place. Skipped when nothing could
    // help: tapping none pays the whole cost with mana.
    if (abilityWaterbendIDs === undefined && shouldAskAbilityWaterbend(ability, xValue)) {
      abilityWaterbendPrompt = {
        card,
        ability,
        sacrificeIDs,
        crewIDs,
        xValue,
        counter,
        phyrexianLife,
      };
      return;
    }
    // #764, CR 602.2b: a modal activated ability chooses its modes
    // with its targets, in the one announcement — so the mode picker
    // sits exactly where a modal cast's does, between the costs and
    // the targeting walk.
    if (ability.modes && modes === undefined) {
      abilityModePrompt = { card, ability, sacrificeIDs, crewIDs, xValue, counter, phyrexianLife };
      return;
    }
    if (ability.legal_targets || ability.clauses?.length || (modes && modes.length > 0)) {
      beginTargetingForAbility(
        card,
        ability,
        sacrificeIDs,
        crewIDs,
        xValue,
        counter,
        modes,
        phyrexianLife,
        // #4799: the division may be sized from the unattach pick.
        abilityUnattachIDs,
      );
      const t = $targeting;
      if (t && t.steps.length > 0 && (t.legal || t.steps.length > 1)) return;
      // A modal ability whose chosen bullets take no target falls
      // through to the immediate activation below.
      cancelTargeting();
    }
    const params: Record<string, unknown> = {
      source_card_id: card.instance_id,
      ability_index: ability.index,
      // ADR 0093: the row the activation meant, so a stale one is refused.
      ...activatedAbilityRef(card, ability.index),
      sacrifice_ids: sacrificeIDs,
      crew_ids: crewIDs,
      discard_ids: abilityDiscardIDs,
      // #1213: the return-to-hand picks, made at announce with the
      // rest of the cost and sent in the one activate_ability.
      return_ids: abilityReturnIDs,
      // #759: the station creature, the same way.
      tap_ids: abilityTapIDs,
      ...counter,
    };
    if (xValue !== undefined) params.x_value = xValue;
    // #916: omitted at 0, which is the server default.
    if (phyrexianLife) params.phyrexian_life = phyrexianLife;
    if (modes !== undefined) params.modes = modes;
    // #1310: the waterbend taps, omitted when there are none.
    if (abilityWaterbendIDs && abilityWaterbendIDs.length > 0) {
      params.waterbend_ids = abilityWaterbendIDs;
    }
    // #1297: the exile picks, on their own field, omitted when none.
    if (abilityExileIDs.length > 0) params.exile_ids = abilityExileIDs;
    // #1600: the exiled permanents, likewise.
    if (abilityExilePermanentIDs.length > 0) {
      params.exile_permanent_ids = abilityExilePermanentIDs;
    }
    // #4799: the Equipment unattached to pay, likewise.
    if (abilityUnattachIDs.length > 0) params.unattach_ids = abilityUnattachIDs;
    // #4684: the creature blighted to pay, likewise.
    if (abilityBlightIDs.length > 0) params.blight_ids = abilityBlightIDs;
    // ADR 0109 §7: the card put on top of the library, likewise.
    if (abilityTopIDs.length > 0) params.top_ids = abilityTopIDs;
    // #2598: the cards revealed to pay "Reveal X black cards".
    if (abilityRevealIDs.length > 0) params.reveal_ids = abilityRevealIDs;
    // #4566: the branch of an either/or cost, chosen before the picks.
    if (abilityCostBranch !== undefined) params.cost_branch = abilityCostBranch;
    abilityWaterbendIDs = undefined;
    abilityRevealIDs = [];
    abilityRevealX = undefined;
    abilityDiscardIDs = [];
    abilityExileIDs = [];
    abilityTopIDs = [];
    abilityReturnIDs = [];
    abilityExilePermanentIDs = [];
    abilityUnattachIDs = [];
    abilityBlightIDs = [];
    abilityTapIDs = [];
    abilitySacrificeX = undefined;
    abilityDiscardX = undefined;
    abilityExileX = undefined;
    abilityExileCardX = undefined;
    abilityTapX = undefined;
    abilityCostBranch = undefined;
    guardedSendAction("activate_ability", params, viewerID ?? undefined);
  }

  // #916: the activation's Phyrexian stepper — the same modal the
  // cast chain opens, priced against the ability's own mana cost.
  let phyrexianAbilityPrompt = $state<{
    card: CardView;
    ability: ActivatedAbilityView;
    sacrificeIDs: string[];
    crewIDs: string[];
    xValue?: number;
    counter?: CounterPayment;
    modes?: number[];
    // ADR 0131: open at the smallest count that makes the mana payable.
    suggest: boolean;
  } | null>(null);

  function confirmAbilityPhyrexianLife(n: number): void {
    if (tableNotLive()) return;
    const p = phyrexianAbilityPrompt;
    phyrexianAbilityPrompt = null;
    if (!p) return;
    continueActivation(
      p.card,
      p.ability,
      p.sacrificeIDs,
      p.crewIDs,
      p.xValue,
      p.counter,
      p.modes,
      n,
    );
  }

  // #1310: the waterbend picker for an activated ability — the same
  // TapCostModal a spell's convoke / waterbend opens, fed the
  // ability's `waterbend` clause. The answer is held on the side
  // (like the discard and return picks) until the one
  // activate_ability goes out; undefined means "not asked yet".
  let abilityWaterbendPrompt = $state<{
    card: CardView;
    ability: ActivatedAbilityView;
    sacrificeIDs: string[];
    crewIDs: string[];
    xValue?: number;
    counter?: CounterPayment;
    phyrexianLife?: number;
  } | null>(null);
  let abilityWaterbendIDs: string[] | undefined = undefined;

  const abilityWaterbendOptions = $derived.by(() => {
    const p = abilityWaterbendPrompt;
    if (!p?.ability.waterbend) return [];
    const ids = new Set(p.ability.waterbend.options?.cards ?? []);
    return view.battlefield.cards.filter((c) => ids.has(c.instance_id));
  });

  function confirmAbilityWaterbend(ids: string[]): void {
    if (tableNotLive()) return;
    const p = abilityWaterbendPrompt;
    abilityWaterbendPrompt = null;
    if (!p) return;
    abilityWaterbendIDs = ids;
    continueActivation(
      p.card,
      p.ability,
      p.sacrificeIDs,
      p.crewIDs,
      p.xValue,
      p.counter,
      undefined,
      p.phyrexianLife,
    );
  }

  // #764: the mode picker for a modal ACTIVATED ability. It reuses
  // ModePickerModal by handing it a synthetic card view carrying the
  // ability's ModeSpec — one picker, three owners, the same way the
  // engine has one ModeSpec for three owners.
  let abilityModePrompt = $state<{
    card: CardView;
    ability: ActivatedAbilityView;
    sacrificeIDs: string[];
    crewIDs: string[];
    xValue?: number;
    counter?: CounterPayment;
    // #916: already answered by the time the modes are picked, so it
    // rides through rather than being asked for again.
    phyrexianLife?: number;
  } | null>(null);
  const abilityModeCard = $derived(
    abilityModePrompt
      ? ({ ...abilityModePrompt.card, modes: abilityModePrompt.ability.modes } as CardView)
      : null,
  );
  function confirmAbilityModes(modes: number[]): void {
    if (tableNotLive()) return;
    const p = abilityModePrompt;
    abilityModePrompt = null;
    if (!p) return;
    continueActivation(
      p.card,
      p.ability,
      p.sacrificeIDs,
      p.crewIDs,
      p.xValue,
      p.counter,
      modes,
      p.phyrexianLife,
    );
  }

  // S20 sub-PR 2: a pick_target pending choice addressed to the
  // viewer drives the same targeting UI a cast does. Enter it when
  // one appears; leave it when it's gone (answered, or resolved
  // elsewhere). A cast prompt already in flight is replaced — the
  // trigger's target is owed first.
  $effect(() => {
    // S27: the legend rule and choose_protector are both answered
    // through this flow — all three are the same question shape (pick
    // one from a server-computed set) and the banner's confirm sends
    // the same payload. The server routes by the choice's kind, so
    // the client needs no second component and no second code path.
    // #1196: the CR 115.7 retarget is the fourth — same question
    // shape, same picker, and the server routes the answer on the
    // kind.
    const mine = (view.pending_choices ?? []).find(
      (c) => answeredOnBoard(c, view, $listFallback) && c.chooser === viewerID,
    );
    const cur = $targeting;
    if (mine) {
      if (cur?.choiceID === mine.id) return;
      const source = findCardAnywhere(mine.source) ?? {
        instance_id: mine.source ?? "",
        name:
          mine.kind === "legend_rule"
            ? "Legend rule"
            : mine.kind === "choose_protector"
              ? "Battle"
              : mine.kind === "retarget"
                ? "Retarget"
                : mine.kind === "aura_host"
                  ? "Aura"
                  : mine.kind === "untap_choice"
                    ? "Untap step"
                    : mine.kind === "choose_cards"
                      ? "Choose"
                      : "Triggered ability",
        owner: viewerID ?? "",
        controller: viewerID ?? "",
      };
      beginTargetingChoice(mine, source);
    } else if (cur?.choiceID) {
      targeting.set(null);
    }
  });

  // ---- Is what the player has open still good? (#9500, #9503) --------
  //
  // Every prompt above holds a copy of its card and picks. Each new frame is
  // held up to them (lib/pendingAnnouncement.ts): the prompts close when the
  // card has left the place it was announced from, or when something already
  // chosen to pay is gone; a target that is gone drops out of the targets and
  // the rest stay. A new prompt goes in this list, or it is not watched
  // (pendingAnnouncement.test.ts reads it).

  // openPrompt is the prompt on screen: its card, the answers so far, and the
  // cards it offers from a list the server sent with the card.
  function openPrompt(): (Announcement & { name: string }) | null {
    const of = (
      card: CardView | undefined | null,
      answers: unknown,
      rest?: Partial<Announcement>,
    ) => (card ? { source: card.instance_id, name: card.name, answers, ...rest } : null);

    const cast = [
      [facePromptCard, null],
      [permissionTypePromptCard, permissionTypePromptChoices],
      [altCostPromptCard, altCostPromptChoices],
      [altPayPromptCard, altPayPromptChoices],
      [altSacPromptCard, altSacPromptChoices],
      [altTapPromptCard, altTapPromptChoices],
      [discardPromptCard, discardPromptChoices],
      [sacrificePromptCard, sacrificePromptChoices],
      [xPromptCard, xPromptChoices],
      [tapPromptCard, tapPromptChoices],
      [delvePromptCard, delvePromptChoices],
      [modePromptCard, modePromptChoices],
    ] as const;
    for (const [card, choices] of cast) if (card) return of(card, choices);
    if (loyaltyPromptCard) {
      return of(loyaltyPromptCard, loyaltyPromptChoices, {
        offered: loyaltyWalkers(loyaltyPromptCard).map((w) => w.id),
      });
    }
    if (exileCardsPrompt?.afterTargets) {
      const p = exileCardsPrompt;
      return of(p.card, p.choices, { targeting: exileCardsPrompt.afterTargets.state });
    }
    const casting =
      splicePrompt ??
      teamworkPrompt ??
      blightPrompt ??
      castTypePrompt ??
      beholdTypePrompt ??
      revealPrompt ??
      exilePrompt ??
      returnPrompt ??
      addTapPrompt ??
      handExilePrompt ??
      exileCardsPrompt ??
      reductionColorPrompt ??
      phyrexianPrompt ??
      escalatePrompt;
    if (casting) return of(casting.card, casting.choices);
    if (castCounterPrompt) {
      const p = castCounterPrompt;
      return of(p.card, p.choices, { offered: counterChoices(p.offer).map((c) => c.cardID) });
    }

    const mana =
      manaXPrompt ??
      manaBranchPrompt ??
      manaPlayerPrompt ??
      manaRevealPrompt ??
      manaDiscardPrompt ??
      manaExilePrompt ??
      manaExilePermanentPrompt ??
      manaTapPrompt ??
      manaCounterPrompt ??
      (sacrificePrompt?.kind === "mana" ? sacrificePrompt : null);
    if (mana) {
      const picks = [
        manaChosenPlayer,
        manaRevealIDs,
        manaDiscardIDs,
        manaExileIDs,
        manaExilePermanentIDs,
        manaTapIDs,
        manaCounterPrompt?.sacrificeIDs,
      ];
      return of(mana.card, picks, {
        offered: manaCounterPrompt
          ? counterChoices(manaCounterPrompt.ability).map((c) => c.cardID)
          : [],
      });
    }

    const special = xSpecialPrompt ?? morphCostPrompt ?? morphSpecialPrompt ?? revealSpecialPrompt;
    if (special) return of(special.card, special.params);

    // A pending choice's own prompt closes with the choice; only its picks
    // are looked at. The stack or battlefield object asking may be long gone.
    const t = $targeting;
    if (t?.choiceID) return { source: "", name: t.card.name, answers: null, targeting: t };
    if (t && !t.ability) return of(t.card, t.choices, { targeting: t });

    const late =
      xAbilityPrompt ??
      counterPrompt ??
      phyrexianAbilityPrompt ??
      abilityWaterbendPrompt ??
      abilityModePrompt;
    const early =
      abilityBranchPrompt ??
      abilityRevealPrompt ??
      abilityDiscardPrompt ??
      abilityExilePrompt ??
      abilityTopPrompt ??
      abilityCostConfirmPrompt ??
      abilityReturnPrompt ??
      abilityExilePermanentPrompt ??
      abilityUnattachPrompt ??
      abilityBlightPrompt ??
      abilityTapPrompt ??
      crewPrompt ??
      sacrificePrompt;
    const activation = late ?? early ?? t;
    if (!activation) return null;
    const held = late ?? t?.ability;
    const picks = [
      abilityRevealIDs,
      abilityDiscardIDs,
      abilityExileIDs,
      abilityTopIDs,
      abilityReturnIDs,
      abilityExilePermanentIDs,
      abilityUnattachIDs,
      abilityBlightIDs,
      abilityTapIDs,
      abilityWaterbendIDs,
      held?.sacrificeIDs,
      held?.crewIDs,
      held && "counter" in held ? held.counter : undefined,
    ];
    return of(activation.card, picks, {
      targeting: t ?? undefined,
      offered: counterPrompt ? counterChoices(counterPrompt.ability).map((c) => c.cardID) : [],
    });
  }

  function closePrompts(): void {
    facePromptCard = null;
    permissionTypePromptCard = null;
    altCostPromptCard = null;
    altCostPromptPrefer = undefined;
    altPayPromptCard = null;
    altSacPromptCard = null;
    altTapPromptCard = null;
    discardPromptCard = null;
    discardPromptAfterX = false;
    sacrificePromptCard = null;
    xPromptCard = null;
    tapPromptCard = null;
    delvePromptCard = null;
    modePromptCard = null;
    loyaltyPromptCard = null;
    splicePrompt = null;
    teamworkPrompt = null;
    blightPrompt = null;
    castTypePrompt = null;
    beholdTypePrompt = null;
    revealPrompt = null;
    exilePrompt = null;
    returnPrompt = null;
    addTapPrompt = null;
    handExilePrompt = null;
    exileCardsPrompt = null;
    reductionColorPrompt = null;
    phyrexianPrompt = null;
    escalatePrompt = null;
    castCounterPrompt = null;
    manaXPrompt = null;
    manaBranchPrompt = null;
    manaPlayerPrompt = null;
    manaRevealPrompt = null;
    manaDiscardPrompt = null;
    manaExilePrompt = null;
    manaExilePermanentPrompt = null;
    manaTapPrompt = null;
    manaCounterPrompt = null;
    sacrificePrompt = null;
    xSpecialPrompt = null;
    morphCostPrompt = null;
    morphSpecialPrompt = null;
    revealSpecialPrompt = null;
    xAbilityPrompt = null;
    counterPrompt = null;
    phyrexianAbilityPrompt = null;
    abilityWaterbendPrompt = null;
    abilityModePrompt = null;
    abilityBranchPrompt = null;
    abilityRevealPrompt = null;
    abilityDiscardPrompt = null;
    abilityExilePrompt = null;
    abilityTopPrompt = null;
    abilityCostConfirmPrompt = null;
    abilityReturnPrompt = null;
    abilityExilePermanentPrompt = null;
    abilityUnattachPrompt = null;
    abilityBlightPrompt = null;
    abilityTapPrompt = null;
    crewPrompt = null;
    dividePrompt = null;
    keywordDividePrompt = null;
    cancelTargeting();
    resetManaCostPayment();
    resetAbilityPicks();
  }

  setContext(PLACE_OF, (id: string) => placeOf(view, id));

  // Where the card was when its announcement started: between two prompts the
  // chain can wait on the server, and the card can move meanwhile.
  let announced: { id: string; at: ReturnType<typeof placeOf> } | null = null;
  function startedFrom(id: string): void {
    announced = { id, at: placeOf(view, id) };
  }
  let seen: Places = new Map();
  let seenFor: string | null = null;
  // What the open prompt offers that is gone.
  let goneOffers = $state.raw<ReadonlySet<string>>(new Set());
  let closedNotice = $state<string | null>(null);
  let closedTimer: ReturnType<typeof setTimeout> | null = null;
  $effect(() => {
    const open = openPrompt();
    const key = open && (open.source || (open.targeting?.choiceID ?? ""));
    if (key !== seenFor) {
      seenFor = key;
      seen = new Map();
      goneOffers = new Set();
      if (open && announced?.id === open.source && announced.at)
        seen.set(open.source, announced.at);
    }
    if (!open) return;
    const verdict = judge(open, seen, view);
    switch (verdict.kind) {
      case "keep":
        if (verdict.gone.size !== untrack(() => goneOffers).size) goneOffers = verdict.gone;
        return;
      case "targetsGone":
        // The prompt that asked something about the picks goes back to them.
        if (verdict.names.length > 0) {
          dividePrompt = null;
          keywordDividePrompt = null;
          exileCardsPrompt = null;
        }
        // One legal target left after a loss is still the player's to pick.
        autoPicked = verdict.state;
        if (!exileCardsPrompt) targeting.set(verdict.state);
        return;
      case "moved":
        closePrompts();
        sayClosed(
          verdict.from.zone === "stack" ? L.stackAbilityGone(open.name) : L.pendingMoved(open.name),
        );
        return;
      case "pickGone":
        closePrompts();
        sayClosed(L.pendingPickGone(verdict.name, open.name));
    }
  });
  // A choice the server trimmed asks for less than when it opened. After the
  // effect above, which says what has gone.
  $effect(() => {
    const t = $targeting;
    if (!t?.choiceID || dividePrompt) return;
    const choice = (view.pending_choices ?? []).find((c) => c.id === t.choiceID);
    const next = choice && followChoice(t, choice);
    if (!next) return;
    autoPicked = next;
    targeting.set(next);
  });
  function sayClosed(text: string): void {
    closedNotice = text.charAt(0).toUpperCase() + text.slice(1);
    if (closedTimer) clearTimeout(closedTimer);
    closedTimer = setTimeout(() => (closedNotice = null), 5000);
  }
  onDestroy(() => {
    if (closedTimer) clearTimeout(closedTimer);
  });

  function findCardAnywhere(id: string | undefined): CardView | undefined {
    if (!id) return undefined;
    for (const c of view.battlefield.cards) if (c.instance_id === id) return c;
    // #1196: a retarget prompt's source is the spell that is
    // resolving — still on the stack when the prompt opens.
    for (const c of view.stack.cards ?? []) if (c.instance_id === id) return c;
    for (const c of view.exile?.cards ?? []) if (c.instance_id === id) return c;
    for (const s of view.seats) {
      for (const c of s.graveyard?.cards ?? []) if (c.instance_id === id) return c;
      for (const c of s.hand?.cards ?? []) if (c.instance_id === id) return c;
      // An eminence trigger's source is a commander still in its
      // command zone (Arahbo's "target Cat").
      for (const c of s.command?.cards ?? []) if (c.instance_id === id) return c;
    }
    return undefined;
  }

  function handleDrawCard(): void {
    if (!viewerID) return;
    guardedSendAction("draw_card", undefined, viewerID);
  }

  function handleTargetPlayer(targetPlayerID: string): void {
    const state = $targeting;
    if (!state || !isLegalPlayerTarget(state, targetPlayerID)) return;
    completeTargetedCast("player", targetPlayerID);
  }

  // handleTargetCard is the card-click intercept. Returns true only
  // when a cast-targeting prompt is waiting AND this card is a
  // legal target for that prompt; the caller stops default
  // processing (tap-toggle) in that case.
  function handleTargetCard(card: CardView): boolean {
    // #2880: a pending choice whose permanents are picked on the board.
    // A click toggles an offered permanent in the sheet's selection, and
    // a click on any other permanent is swallowed while the game waits.
    // A card in a zone browser (a graveyard) is not a permanent.
    const onBattlefield = view.battlefield.cards.some((c) => c.instance_id === card.instance_id);
    if (onBattlefield && pickOnBoard(card.instance_id)) return true;
    const state = $targeting;
    if (!state) return false;
    // S20: with a server legal set, membership decides; free-form
    // cards fall back to the mode heuristic (the caller only routes
    // battlefield / stack / graveyard clicks here).
    if (!isLegalCardTarget(state, card.instance_id)) return false;
    completeTargetedCast("card", card.instance_id);
    // A pick that completed the prompt (single target — the store is
    // cleared once the action fires) closes the zone browser so the
    // table is back in view. Multi-pick keeps it open for more picks.
    if ($targeting === null) closeZoneBrowser();
    return true;
  }

  // ---- Opponent summaries (ADR 0077) --------------------------------
  //
  // Which opponents render as SeatSummary read-outs and which as full
  // PlayerPanels. The decision itself lives in lib/expansion.ts and is
  // unit-tested; Board's job is only to gather the per-seat facts.
  // ADR 0077's in-place pin is gone (ADR 0120 §6): a viewer who wants a
  // seat's board opens it in the expanded overlay below, which does not
  // move the table at all.

  // Seats the viewer may declare an attack against. Computed once per
  // snapshot rather than per seat, because it reads the whole turn.
  const defenderIDs = $derived(legalDefenderIDs(view, viewerID));

  function signalsFor(seat: PlayerView, pos: SeatPosition | null): SeatSignals {
    const controlled = cardsByController.get(seat.id) ?? [];
    return {
      isSelf: pos === "self",
      // On the viewer's own turn no other seat grows, a teammate included.
      isActiveSeat: turnSeatIDs.has(seat.id) && !turnSeatIDs.has(viewerID ?? ""),
      controlsLegalTarget:
        seatControlsLegalTarget($targeting, seat.id, controlled) ||
        controlled.some((c) => isBoardPickable($boardChoicePick, c.instance_id)),
      hasAttackersOnViewer: seatHasAttackersOn(viewerID, controlled),
      isLegalDefender: defenderIDs.has(seat.id),
    };
  }

  function renderingFor(seat: PlayerView, pos: SeatPosition | null): SeatDecision {
    return decideSeatRendering(
      signalsFor(seat, pos),
      { spectator: isSpectator, combatMode },
      expansionSettingsFor($settings.display),
    );
  }

  // ---- Reflow (ADR 0077 §6, amended 2026-10-16, #4065) ----------------
  //
  // With "Expand style: Reflow", on an opponent's turn the active
  // opponent's board takes most of the opponents' row and the others
  // shrink to an avatar card; their avatar peeks and pins the expanded
  // overlay below like any other. The decision is lib/expansion.ts's
  // decideReflow; Board gathers the seats in column order and sets the
  // row's columns. It follows the active seat, so it changes on a turn
  // boundary, and a seat an open prompt needs is never an avatar card.
  const opponentColumns: readonly SeatPosition[] = OPPONENT_POSITIONS;
  // ADR 0077 as amended 2026-10-18 (#4115): a seat a stack item targets
  // is a full board beside the active one, so the target can be seen.
  // It is a table event, so it goes through the settle gate: the row
  // changes only once no pointer button is down and the pointer is still.
  // #6530: what the stack and the waiting triggers already target, for
  // the Targeted chip a card or an avatar wears while a target is chosen.
  $effect(() => {
    stackTargets.set(stackTargetMarks(view));
  });
  const stackTargetKey = $derived([...stackTargetSeatIDs(view)].sort().join(" "));
  let shownTargetKey = $state("");
  const targetGate = createSettleGate<string>((k) => (shownTargetKey = k));
  onDestroy(() => targetGate.destroy());
  $effect(() => targetGate.request(stackTargetKey));
  const shownTargetSeats = $derived(new Set(shownTargetKey.split(" ").filter(Boolean)));
  const reflow = $derived.by(() => {
    if (!placements) return null;
    const table = { spectator: isSpectator, combatMode };
    const opponents = [];
    for (const pos of opponentColumns) {
      const seat = placements[pos];
      if (!seat) continue;
      const sig = signalsFor(seat, pos);
      opponents.push({
        id: seat.id,
        isActiveSeat: sig.isActiveSeat,
        needsBoard: interactionReason(sig, table) !== null,
        targeted: shownTargetSeats.has(seat.id),
      });
    }
    return decideReflow(opponents, {
      style: $settings.display.expandStyle,
      expandActivePlayer: expansionSettingsFor($settings.display).expandActivePlayer,
      // A team table keeps its teams apart, so its opponents share no row
      // with your teammate and the reflow stands down (#9950).
      opponentsShareRow:
        !teamTable && (opponentsInARow($settings.display.tableLayout) || opponentCount === 2),
      spectator: isSpectator,
    });
  });
  // ADR 0077 as amended 2026-10-17 (#4102): the avatar cards stack in one
  // column at the row's left end, in the order the seats play after the
  // active one, each with a chip naming who plays right before it. Both
  // are expansion.ts's: reflowAvatarOrder sorts, reflowGrid lays out.
  const reflowOrder = $derived.by(() => {
    if (!reflow) return [];
    return reflowAvatarOrder(view.seats, reflow.focusSeatID, viewerID, reflow.avatarSeatIDs);
  });
  const reflowChips = $derived(new Map(reflowOrder.map((o) => [o.id, o.chip])));
  const reflowLayout = $derived.by(() => {
    if (!reflow || !placements) return null;
    const p = placements;
    const cells = opponentColumns.flatMap((pos) => (p[pos] ? [{ id: p[pos].id, area: pos }] : []));
    // The quadrant layout keeps its shorter top row (0.7 / 1.3); the
    // row layout splits the table evenly (#4066).
    const split: [number, number] =
      $settings.display.tableLayout === "quadrant" ? [0.7, 1.3] : [1, 1];
    return reflowGrid(
      cells,
      reflowOrder.map((o) => o.id),
      reflow,
      split,
    );
  });
  // DOM order is visual order under a reflow (the amendment): the avatar
  // cards top to bottom, then the full boards left to right, then yours,
  // so a screen reader meets the cards in the order they play.
  const slotPositions = $derived.by((): SeatPosition[] => {
    if (!reflow || !placements) return positions;
    const p = placements;
    const posOf = new Map<string, SeatPosition>();
    for (const pos of opponentColumns) if (p[pos]) posOf.set(p[pos].id, pos);
    const avatars = reflowOrder.flatMap((o) => {
      const pos = posOf.get(o.id);
      return pos ? [pos] : [];
    });
    const boards = opponentColumns.filter((pos) => p[pos] && !reflow.avatarSeatIDs.has(p[pos].id));
    return [...avatars, ...boards, "self"];
  });

  // ---- The expanded board (ADR 0120) ----------------------------------
  //
  // One seat's board drawn again, larger, over the table. Hovering its
  // avatar peeks; clicking the avatar, its expand button or the pin pins.
  // Every transition is boardExpand.ts's reducer; Board owns the state,
  // runs the one timer the state asks for, and places the overlay.
  //
  // Per table and never persisted, like ADR 0077's pin before it: a board
  // expanded in one game is not expanded when the next one mounts.
  // `$state.raw` so `expandTimer` below keeps its identity across events
  // that do not touch it, and the timer is not restarted by them.
  let expandState = $state.raw(initialExpandState());
  function dispatchExpand(ev: ExpandEvent): void {
    expandState = reduceExpand(expandState, ev);
  }
  const expandTimer = $derived(expandState.timer);
  $effect(() => {
    const t = expandTimer;
    if (!t) return;
    const h = setTimeout(() => dispatchExpand({ type: "elapsed", seq: t.seq }), t.ms);
    return () => clearTimeout(h);
  });

  // A seat that left the table takes its overlay with it: a derivation,
  // not an effect (ADR 0120 §1), so the state never names a missing seat
  // for even one frame.
  const expanded = $derived(
    liveExpanded(
      expandState.expanded,
      view.seats.map((s) => s.id),
    ),
  );
  const expandedSeat = $derived(
    expanded ? (view.seats.find((s) => s.id === expanded.seatID) ?? null) : null,
  );

  // Phones (under 600px, the dock's own breakpoint) get the pin only, and
  // the overlay fills the board there (ADR 0120 §5).
  function onPhone(): boolean {
    return typeof matchMedia === "function" && matchMedia("(max-width: 599px)").matches;
  }
  // A desktop at 200% zoom: no room beside or under an avatar, so an
  // expanded board takes the board's full height, left of the dock. It lies
  // over the avatars there, so a hover never opens it: it would land under
  // the pointer of someone about to click that player.
  function onShortWindow(): boolean {
    return typeof matchMedia === "function" && matchMedia("(max-height: 620px)").matches;
  }
  // Without a hover-capable pointer nothing peeks (ADR 0120 §1). jsdom
  // has no matchMedia; that counts as a mouse, so a test can hover.
  function canPeek(): boolean {
    if (typeof matchMedia !== "function") return true;
    return matchMedia("(hover: hover)").matches && !onPhone() && !onShortWindow();
  }

  // The avatar's reports (PlayerIdentity.svelte), through context so the
  // table's panels, the summaries and the overlay's own panel all reach
  // it without a prop on each.
  setAvatarExpand({
    enter(seatID, ev) {
      // A touch, a held button (a card dragged from the hand across the
      // avatars) or a pointer that cannot hover opens nothing.
      if (ev.pointerType === "touch" || ev.buttons !== 0 || !canPeek()) return;
      dispatchExpand({
        type: "avatar-enter",
        seatID,
        openDelayMs: peekOpenDelay($settings.display.hoverDelayMs),
      });
    },
    leave(seatID) {
      dispatchExpand({ type: "avatar-leave", seatID });
    },
    press(seatID) {
      dispatchExpand({ type: "avatar-press", seatID });
    },
    click(seatID) {
      returnFocusTo = null;
      dispatchExpand({ type: "avatar-click", seatID });
    },
  });

  // The expand buttons (a full panel's, a summary's ⤢ and its pip click)
  // open the overlay pinned and move focus into it; closing it puts focus
  // back on the button that opened it (ADR 0120 §4).
  let overlayEl = $state<HTMLElement | null>(null);
  let pinButtonEl = $state<HTMLButtonElement | null>(null);
  let returnFocusTo: HTMLElement | null = null;
  async function openExpanded(seatID: string, from: EventTarget | null): Promise<void> {
    returnFocusTo = from instanceof HTMLElement ? from : null;
    dispatchExpand({ type: "expand", seatID });
    await tick();
    pinButtonEl?.focus();
  }
  function restoreFocus(): void {
    const el = returnFocusTo;
    returnFocusTo = null;
    if (el && el.isConnected) el.focus();
  }
  function togglePin(): void {
    const wasPinned = expanded?.pinned === true;
    dispatchExpand({ type: "pin-toggle" });
    if (wasPinned) restoreFocus();
  }

  // Escape closes the overlay only when nothing else owns it (ADR 0120 §4,
  // ADR 0047): not a key something already took, not under a modal, not
  // while a card's popover, the mana picker or a card menu is open, not
  // while a target is being picked, and not when the dock's one key
  // handler would press something with it. That keeps cancelling a pick
  // and closing a menu ahead of closing the board.
  function onExpandKey(e: KeyboardEvent): void {
    if (e.key !== "Escape" || !expanded) return;
    if (e.defaultPrevented || e.isComposing) return;
    if ($foreignModalOpen) return;
    if ($abilityPopover || $manaSourcePicker || $cardMenu || $targeting) return;
    // A popup on the board that closes on its own Escape (the pile's
    // "+N more" list) says so with `data-escape-owner`.
    if (boardEl?.querySelector("[data-escape-owner]")) return;
    if (dockKeyFor(e, currentDockRequest(), { modalOpen: $foreignModalOpen })) return;
    e.preventDefault();
    dispatchExpand({ type: "escape" });
    restoreFocus();
  }

  // Where the overlay sits (ADR 0120 §2): the wider span beside the
  // avatar it belongs to, on the table. Null fills the board, which is
  // the phone layout and the fallback when the avatar cannot be measured.
  let overlaySpan = $state<Span | null>(null);
  function tableAvatar(seatID: string): HTMLElement | null {
    if (!boardEl) return null;
    for (const slot of boardEl.querySelectorAll<HTMLElement>(":scope > .slot")) {
      const el = slot.querySelector<HTMLElement>(seatSelector(seatID));
      if (el) return el;
    }
    return null;
  }
  // The box the overlay keeps clear of: the disc beside it, or, below a
  // top-row avatar, everything the seated identity draws under it.
  function avatarClearBox(
    av: HTMLElement,
    below: boolean,
  ): { left: number; top: number; width: number; height: number } {
    const disc = av.getBoundingClientRect();
    const id = below ? av.closest<HTMLElement>("[data-seat-identity]") : null;
    if (!id) return disc;
    let bottom = Math.max(disc.bottom, id.getBoundingClientRect().bottom);
    for (const el of id.querySelectorAll<HTMLElement>(".life-row, .seat-keywords")) {
      bottom = Math.max(bottom, el.getBoundingClientRect().bottom);
    }
    return { left: disc.left, top: disc.top, width: disc.width, height: bottom - disc.top };
  }
  function measureOverlay(): void {
    const e = expanded;
    if (!e || !boardEl || onPhone() || onShortWindow()) {
      overlaySpan = null;
      return;
    }
    const av = tableAvatar(e.seatID);
    const b = boardEl.getBoundingClientRect();
    // ADR 0204 §4: a top-row seat's avatar is at the top of its panel,
    // so its board opens below it; the box kept clear is the whole
    // identity (its name, life chip and badges), not just the disc.
    const below = av?.closest(".panel")?.classList.contains("flipped") ?? false;
    // ADR 0077 as amended 2026-10-17 (call 8): a reflow avatar card is
    // kept clear whole, its chip and read-out with the disc, so its
    // board opens to the card's right and never covers it.
    const card = av?.closest<HTMLElement>("[data-seat-stand-in]");
    const r = card ? card.getBoundingClientRect() : av ? avatarClearBox(av, below) : undefined;
    if (!r || (r.width === 0 && r.height === 0) || b.width === 0) {
      overlaySpan = null;
      return;
    }
    const next = placeOverlay(
      { left: r.left - b.left, top: r.top - b.top, width: r.width, height: r.height },
      {
        boardWidth: b.width,
        // ADR 0119's pile publishes its width here; unset is 0.
        leftClear: parsePx(getComputedStyle(boardEl).getPropertyValue("--stack-pile-clear")),
        edge: 6,
        below,
      },
    );
    const cur = overlaySpan;
    if (
      !cur ||
      cur.left !== next.left ||
      cur.width !== next.width ||
      cur.side !== next.side ||
      cur.top !== next.top
    ) {
      overlaySpan = next;
    }
  }
  $effect(() => {
    const seatID = expanded?.seatID;
    const board = boardEl;
    if (!seatID || !board) {
      overlaySpan = null;
      return;
    }
    untrack(measureOverlay);
    if (typeof ResizeObserver === "undefined") return;
    const ro = new ResizeObserver(() => measureOverlay());
    ro.observe(board);
    return () => ro.disconnect();
  });

  // The arrows and the fan lane re-measure when the overlay opens,
  // closes, changes seat, moves or resizes (ADR 0120 §3): its copy of a
  // card is the anchor while it is open, and none of that is a snapshot.
  //
  // The tick is written on the next frame, never inside an observer
  // callback (#4069): the arrows' effect depends on it and re-creates its
  // board observer, and a new observer's first notification at the same
  // depth goes undelivered ("ResizeObserver loop completed with
  // undelivered notifications", once per overlay open).
  let layoutRaf = 0;
  function bumpLayoutNextFrame(): void {
    if (typeof requestAnimationFrame === "undefined") {
      bumpBoardExpandLayout();
      return;
    }
    cancelAnimationFrame(layoutRaf);
    layoutRaf = requestAnimationFrame(() => {
      layoutRaf = 0;
      bumpBoardExpandLayout();
    });
  }
  $effect(() => {
    void expanded?.seatID;
    void overlaySpan;
    untrack(bumpLayoutNextFrame);
  });
  $effect(() => {
    const el = overlayEl;
    if (!el || typeof ResizeObserver === "undefined") return;
    const ro = new ResizeObserver(() => bumpLayoutNextFrame());
    ro.observe(el);
    return () => ro.disconnect();
  });
  $effect(() => () => cancelAnimationFrame(layoutRaf));

  // The overlay fades in when animations are on and motion is not
  // reduced; otherwise it appears at once. It always leaves at once, so
  // the anchors never prefer a copy that is on its way out. A CSS
  // animation on mount (`.animate`) rather than a Svelte transition, so
  // closing is never delayed by one.
  const overlayMotion = $derived(
    $settings.animations.enabled && !$settings.accessibility.reduceMotion,
  );

  // The overlay's name, and the expand and pin buttons' (ADR 0120 §3, §4).
  // A label contract: none of them contains "<name> board" or
  // "your board", which the e2e suite matches as substrings.
  function expandedRegionName(seat: PlayerView): string {
    return seat.id === viewerID ? "your own board, expanded" : `${seat.name}'s board, expanded`;
  }
  function expandButtonName(seat: PlayerView): string {
    return L.expandBoard(seat.id === viewerID ? null : seat.name);
  }
  function pinButtonName(seat: PlayerView): string {
    return seat.id === viewerID
      ? "Pin your own expanded board"
      : `Pin ${seat.name}'s expanded board`;
  }

  // Every slot, up to six seats (#8605). Iteration order doesn't matter
  // for CSS Grid (each panel sets its own grid-area), but kept stable
  // here so Svelte's keyed each-block reuses DOM across snapshots.
  const positions: SeatPosition[] = [...[...OPPONENT_POSITIONS].reverse(), "self"];

  // boardEl is the anchor for absolute-positioned overlays (hover
  // zoom, stack, combat arrows). Bound here so children that need
  // board-relative coordinates (CombatArrows reads source/target
  // bounding rects against it) get the same node.
  let boardEl: HTMLDivElement | null = $state(null);

  // ---- The stack's display style (#1467) -----------------------------
  //
  // `compact` is the docked card in the attention strip. Anything else
  // mounts StackLaneHost, which floats over the middle of the table
  // while the stack or pending triggers are live (the host keeps its
  // aria-live announcer mounted in between). While the lane is showing
  // the stack, the docked card is not rendered.
  //
  // ADR 0119 §1: `pile`, the default, falls back to the docked card on
  // a phone and on a board too short for a 200px top card plus one
  // cascade step between the strip and the bottom (lib/stackPile.ts,
  // the ADR 0119 amendment §A). The stored setting is not
  // touched, so the pile comes back when the window grows.
  let pileFallback = $state(false);
  $effect(() => {
    const board = boardEl;
    if (!board) return;
    const mq = typeof matchMedia === "function" ? matchMedia("(max-width: 599px)") : null;
    const read = (): void => {
      pileFallback = pileFallsBack({
        phone: mq?.matches ?? false,
        boardH: board.getBoundingClientRect().height,
        stripBottom: stripContentBottom(board),
      });
    };
    read();
    mq?.addEventListener?.("change", read);
    const ro = typeof ResizeObserver === "undefined" ? null : new ResizeObserver(read);
    ro?.observe(board);
    const strip = attentionStrip(board);
    if (strip) ro?.observe(strip);
    return () => {
      mq?.removeEventListener?.("change", read);
      ro?.disconnect();
    };
  });
  const floatingStackStyle = $derived.by((): StackLaneStyle | null => {
    const stored = $settings.display.stackStyle;
    const s = isStackStyle(stored) ? stored : DEFAULT_STACK_STYLE;
    if (s === "compact") return null;
    if (s === "pile" && pileFallback) return null;
    return s;
  });
  const laneShowsStack = $derived(
    floatingStackStyle !== null && stackLaneLive(view.stack_items, view.pending_triggers),
  );

  // Countering a stack item, from either surface. #9267: not while a target
  // is being chosen, where Counter sat beside "Target <spell>" and countered
  // it for nothing. A spectator has none (#8825).
  function counterStackItem(item: StackItemView): void {
    const verb = item.kind === "spell" ? "counter_spell" : "counter_ability";
    guardedSendAction(verb, { instance_id: item.id });
  }
  const onCounterItem = $derived(isSpectator || $targeting ? undefined : counterStackItem);
</script>

<svelte:window onkeydown={onExpandKey} />

<!-- One seat's PlayerPanel, on the table or (ADR 0120 §3) a second time
     in the expanded overlay, with exactly the same props and handlers, so
     a click in the overlay goes where the same click on the table goes.
     `pos` is null for a spectator's grid. -->
{#snippet seatPanel(seat: PlayerView, pos: SeatPosition | null, expanded: boolean)}
  {#if pos === null}
    <PlayerPanel
      {seat}
      isSelf={false}
      spectator={true}
      {expanded}
      turnChip={expanded ? (reflowChips.get(seat.id) ?? null) : null}
      isActive={turnSeatIDs.has(seat.id)}
      hasPriority={seat.id === prioritySeatID}
      {viewerID}
      {isAdmin}
      sendAction={guardedSendAction}
      isMonarch={seat.id === monarchID}
      isInitiative={seat.id === initiativeID}
      {view}
      controlledCards={cardsByController.get(seat.id) ?? []}
      exile={exileForOwner(seat.id)}
      {combatMode}
      {selectedCombatCardID}
      {stagedAttackers}
      {onSelectCombatCard}
      {onDeclareAttack}
      {onDeclareBlock}
      onTapToggle={handleTapToggle}
      onPlayCard={startPlay}
      onDrawCard={handleDrawCard}
      onTargetPlayer={handleTargetPlayer}
      onTargetCard={handleTargetCard}
      considering={seat.id === consideringSeatID}
    />
  {:else}
    <PlayerPanel
      {seat}
      isSelf={pos === "self"}
      flipped={flippedAt(pos)}
      {expanded}
      turnChip={expanded ? (reflowChips.get(seat.id) ?? null) : null}
      isActive={turnSeatIDs.has(seat.id)}
      hasPriority={seat.id === prioritySeatID}
      {viewerID}
      {isAdmin}
      sendAction={guardedSendAction}
      isMonarch={seat.id === monarchID}
      isInitiative={seat.id === initiativeID}
      {view}
      controlledCards={cardsByController.get(seat.id) ?? []}
      exile={exileForOwner(seat.id)}
      {combatMode}
      {selectedCombatCardID}
      {stagedAttackers}
      {onSelectCombatCard}
      {onDeclareAttack}
      {onDeclareBlock}
      onTapToggle={handleTapToggle}
      onPlayCard={startPlay}
      onDrawCard={handleDrawCard}
      onTargetPlayer={handleTargetPlayer}
      onTargetCard={handleTargetCard}
      docked={docked && pos === "self"}
      coached={coached && pos === "self"}
      onActivateAbility={handleActivateAbility}
      onManaAbilityCost={handleManaAbilityCost}
      considering={seat.id === consideringSeatID}
      onDeclareAttackers={pos === "self" && !disabled ? onDeclareAttackers : undefined}
      onUnstageAttackers={pos === "self" && !disabled ? onUnstageAttackers : undefined}
      {legal}
      {legalGate}
    />
  {/if}
{/snippet}

<!-- ADR 0120 §4: the keyboard route to the overlay, and on a touch screen
     the only one. Shown on the slot's hover and on focus. -->
{#snippet expandButton(seat: PlayerView)}
  <button
    class="expand-board"
    type="button"
    aria-label={expandButtonName(seat)}
    title={expandButtonName(seat)}
    onclick={(e) => openExpanded(seat.id, e.currentTarget)}
  >
    ⤢
  </button>
{/snippet}

<div
  class="board"
  class:spectator={isSpectator}
  class:board-disabled={disabled}
  aria-disabled={disabled}
  data-opp-count={opponentCount}
  data-seat-count={view.seats.length}
  data-team-table={teamTable ? "" : undefined}
  data-reflow={reflow ? "" : undefined}
  style:grid-template-columns={reflowLayout?.columns}
  style:grid-template-rows={reflowLayout?.rows}
  style:grid-template-areas={reflowLayout?.areas}
  bind:this={boardEl}
>
  {#if placements}
    {#each slotPositions as pos (pos)}
      {@const seat = placements[pos]}
      {#if seat}
        {@const decision = renderingFor(seat, pos)}
        {@const avatarCard = reflow?.avatarSeatIDs.has(seat.id) ?? false}
        <!-- The fade restarts on every turn (the amendment: the cards
             reorder at once and fade in over 160ms, no glide): the two
             keyframes are the same, and switching between them by the
             turn's parity starts the animation again. -->
        <div
          class="slot"
          class:reflow-avatar={avatarCard}
          class:reflow-focus={reflow?.focusSeatID === seat.id}
          class:reflow-targeted={reflow !== null && !avatarCard && shownTargetSeats.has(seat.id)}
          class:reflow-animate={reflow !== null && overlayMotion}
          class:reflow-odd={view.turn.number % 2 === 1}
          data-pos={pos}
          style:grid-area={pos}
          data-team={teamTable ? seat.team : undefined}
          data-team-edge={teamTable ? (flippedAt(pos) ? "bottom" : "top") : undefined}
          style:--team-color={teamTable ? seatTeamColor(seat) : undefined}
        >
          {#if avatarCard || decision.rendering === "summary"}
            <SeatSummary
              {seat}
              {view}
              {viewerID}
              controlledCards={cardsByController.get(seat.id) ?? []}
              isActive={turnSeatIDs.has(seat.id)}
              hasPriority={seat.id === prioritySeatID}
              isMonarch={seat.id === monarchID}
              isInitiative={seat.id === initiativeID}
              sendAction={guardedSendAction}
              {combatMode}
              {selectedCombatCardID}
              {onDeclareAttack}
              {onDeclareBlock}
              onTargetPlayer={handleTargetPlayer}
              onTargetCard={handleTargetCard}
              onExpand={(from) => openExpanded(seat.id, from)}
              considering={seat.id === consideringSeatID}
              {legalGate}
              {avatarCard}
              turnChip={avatarCard ? (reflowChips.get(seat.id) ?? null) : null}
            />
          {:else}
            {@render expandButton(seat)}
            {@render seatPanel(seat, pos, false)}
          {/if}
        </div>
      {/if}
    {/each}
    {#each plates as plate (plate.team)}
      <!-- #9950: each team's plate where its players meet, yours at the
           top edge of the bottom row and the other team's at the foot of
           the top row, so both sit by the table's middle. -->
      <div class="team-plate-cell" class:mine={plate.mine}>
        <TeamPlate
          {plate}
          onChangeLife={plate.mine && plate.life !== undefined && viewerID && !disabled
            ? (delta) => guardedSendAction("change_life", { delta }, viewerID)
            : undefined}
        />
      </div>
    {/each}
  {:else}
    <!-- Spectator path: uniform grid, all upright, equal real estate. -->
    {#each view.seats as seat (seat.id)}
      <div class="slot spectator-slot">
        {@render expandButton(seat)}
        {@render seatPanel(seat, null, false)}
      </div>
    {/each}
  {/if}

  {#if expanded && expandedSeat}
    <!-- ADR 0120 §2–§3: the expanded board. Over the table at z 32, beside
         the avatar it belongs to, above the dock's clearance, no scrim.
         Its panel is a second PlayerPanel for the seat, so the table's
         handlers serve its clicks; it is the region, and the panel inside
         is an unnamed group, so "<name> board" stays unique. -->
    <div
      class="board-expanded"
      class:fill={overlaySpan === null}
      class:pinned={expanded.pinned}
      data-board-expanded
      data-seat-id-expanded={expandedSeat.id}
      role="region"
      aria-label={expandedRegionName(expandedSeat)}
      style:left={overlaySpan ? `${overlaySpan.left}px` : null}
      style:top={overlaySpan?.top !== undefined ? `${overlaySpan.top}px` : null}
      style:width={overlaySpan ? `${overlaySpan.width}px` : null}
      bind:this={overlayEl}
      onpointerenter={() => dispatchExpand({ type: "overlay-enter" })}
      onpointerleave={() => dispatchExpand({ type: "overlay-leave" })}
      class:animate={overlayMotion}
    >
      <button
        class="pin-board"
        type="button"
        aria-label={pinButtonName(expandedSeat)}
        aria-pressed={expanded.pinned}
        title={expanded.pinned ? "Unpin and close" : "Pin open"}
        bind:this={pinButtonEl}
        onclick={togglePin}
      >
        <Icon name="pin" size={13} />
      </button>
      {#key expandedSeat.id}
        {@render seatPanel(
          expandedSeat,
          isSpectator ? null : expandedSeat.id === viewerID ? "self" : "across",
          true,
        )}
      {/key}
    </div>
  {/if}

  <!-- #1467: the fan lane draws its own stack-target arrows, and so
       does the pile (ADR 0119 §1). -->
  <CombatArrows
    {view}
    {boardEl}
    cues={combatCues}
    staged={stagedAttacks}
    stackTargets={!(
      laneShowsStack &&
      (floatingStackStyle === "fan" || floatingStackStyle === "pile")
    )}
  />
  <!-- ADR 0134: attackers lunge and hits land. Art-only copies at z 37,
       aria-hidden, no pointer events, on the same beat clock. -->
  <CombatStrikes {view} {boardEl} cues={combatCues} />
  <!-- ADR 0209 §3: the generic effect cues (destroy, exile, sacrifice,
       bounce, counterspell, planeswalker, board wipe) over the table.
       z 57, aria-hidden, no pointer events; a click or Escape skips what
       is playing, for this player only. -->
  <TableEffects {view} {boardEl} {beatsPrimeKey} />
  <!-- #4449: a player leaves the game: their avatar shatters and the
       player_eliminated sound plays, once; the tombstone that follows is on
       their panel (Tombstone.svelte). z 57, aria-hidden, no pointer events. -->
  <EliminationFx {view} {boardEl} {beatsPrimeKey} />
  <!-- #4544: an extort drain plays the Scales of Souls, small, at the middle
       of the table. z 57 after TableEffects, aria-hidden, no pointer events;
       a click or Escape skips it, for this player only. -->
  <ExtortScales {view} {boardEl} {beatsPrimeKey} {viewerID} />
  <!-- ADR 0121 §7: every die a card rolls and every coin it flips
       tumbles at the roller's seat, z 41, aria-hidden, no pointer
       events. -->
  <DiceLayer {view} {boardEl} {beatsPrimeKey} />
  {#if view.planechase}
    <!-- ADR 0216 §10: the face-up plane's tab, at the table's edge on the
         line between the opponents' row and your board, where no permanent
         is drawn (#8799; z 35: under the stack pile, 38, and the strip,
         40; the dock, 55, is never under it). -->
    <div class="planar-anchor">
      <PlanarZone
        {view}
        hasPriority={viewerID !== null && viewerID === prioritySeatID}
        onActivateAbility={isSpectator ? undefined : handleActivateAbility}
        onActivateManaAbility={isSpectator
          ? undefined
          : (card, index) => handleMenuActivate(card, { kind: "mana", index })}
      />
    </div>
  {/if}
  <!-- ADR 0119 §4: what the stack targets is ringed in every style,
       compact included; and while the viewer chooses targets, the
       source glows and an arrow runs to each pick and to the pointer. -->
  <StackTargetRings {view} {viewerID} {boardEl} />
  <TargetingArrows {view} {boardEl} />
  <HoverZoomOverlay {view} />
  <!-- ADR 0119 amendment 2026-10-16 §D: a new stack item's trace runs
       from its source to where the stack draws it, in the caster's seat
       colour. Before the stack host, so the arrows' hold is on the board
       before the host's arrows mount. z 39, aria-hidden, no pointer
       events. -->
  <StackArrival {view} {boardEl} {beatsPrimeKey} />
  <!-- Attention strip: one column over the table (the middle
       opponent's hand row in the row layout, the top-left seat's
       hand row otherwise) that stacks every live prompt — the stack
       card first, then whatever Game.svelte renders in `attention`. -->
  <!-- #1467: a floating stack style replaces the docked card while
       it has something to show. The docked card is not rendered at
       all then (rather than hidden), so the stack is never on screen
       twice and nothing in the strip is focusable behind the lane.
       `compact`, the pile's phone and short-board fallback (ADR 0119
       §1) and the rare frame with a stack card but no stack item
       record all keep the docked card. -->
  {#if floatingStackStyle}
    <StackLaneHost
      {view}
      {viewerID}
      {boardEl}
      style={floatingStackStyle}
      considering={consideringSeatID !== null && consideringSeatID === prioritySeatID}
      onCounter={onCounterItem}
      onTargetStackItem={(item) => completeTargetedCast("card", item.id)}
      onActivateAbility={isSpectator ? undefined : handleActivateAbility}
      position={savedStackPosition(view, viewerID)}
      onSave={isSpectator ? undefined : (pos) => saveStackPosition(view.id, pos)}
      onReset={isSpectator ? undefined : () => clearStackPosition(view.id)}
      runControls={!isSpectator}
    />
  {/if}
  <!-- ADR 0111 §4 / §10 (PR 4): the attention strip is `region
       "attention"`, the tutorial's step-9 anchor (ADR 0076 §2.4) and an
       e2e contract. It keeps what asks nothing: the stack card, the bot
       feed, reveals, the roll-call and the toasts. -->
  <div class="strip" role="region" aria-label={L.attention}>
    {#if !laneShowsStack}
      <StackOverlay
        stack={view.stack}
        battlefield={view.battlefield}
        exile={view.exile}
        planes={view.planechase?.face_up}
        stackItems={view.stack_items ?? []}
        pendingTriggers={view.pending_triggers ?? []}
        seats={view.seats}
        viewerHasPriority={viewerID !== null && prioritySeatID === viewerID}
        priorityHolderName={view.seats.find((s) => s.id === prioritySeatID)?.name ?? null}
        priorityHolderConsidering={consideringSeatID !== null &&
          consideringSeatID === prioritySeatID}
        waitingFor={tableWaitShort(view, viewerID)}
        splitSecondActive={view.split_second_active === true}
        onCounter={onCounterItem}
        onTargetStackItem={(item) => completeTargetedCast("card", item.id)}
        onActivateAbility={isSpectator ? undefined : handleActivateAbility}
        {boardEl}
        position={savedStackPosition(view, viewerID)}
        onSave={isSpectator ? undefined : (pos) => saveStackPosition(view.id, pos)}
        onReset={isSpectator ? undefined : () => clearStackPosition(view.id)}
        runControls={!isSpectator}
      />
    {/if}
    {@render attention?.()}
  </div>
  <!-- ADR 0119 §3: a card leaving the stack lingers where it was drawn,
       badged resolved / countered / fizzled, then flies to where it
       went. One overlay for every style, aria-hidden and outside the
       labelled regions above. -->
  <StackLinger {view} {viewerID} {boardEl} {beatsPrimeKey} />
  <!-- #9270: an attack on you, your permanents leaving, a player leaving and
       a new monarch, read out. Drawn nowhere. -->
  <TableNews {view} {viewerID} {beatsPrimeKey} />
  <!-- A permanent leaving the battlefield flies to where it went, and
       one new on someone else's board is ringed (fieldMotion.ts). -->
  <FieldMotion {view} {viewerID} {boardEl} {beatsPrimeKey} />
  <!-- A spell cast flies onto the stack from where it came from: the
       caster's hand, a pile, or their seat (castFlight.ts). -->
  <CastFlight {view} {boardEl} {beatsPrimeKey} />
  <VotingPanel {view} {viewerID} sendAction={guardedSendAction} {docked} />
  <SacrificeCostModal
    source={sacrificePrompt?.card ?? null}
    label={sacrificePrompt?.ability.sacrifice_label ?? "a permanent"}
    options={sacrificeOptions}
    count={sacrificeBounds.max}
    min={sacrificeBounds.min}
    eachOf={sacrificePrompt?.ability.sacrifice_options?.each_of}
    different={sacrificePrompt?.ability.sacrifice_options?.different}
    all={sacrificesAll(sacrificePrompt?.ability.sacrifice_options)}
    onConfirm={confirmSacrifice}
    onCancel={() => {
      if (sacrificePrompt?.kind === "mana") resetManaCostPayment();
      sacrificePrompt = null;
    }}
  />
  <CrewCostModal
    card={crewPrompt?.card ?? null}
    ability={crewPrompt?.ability ?? null}
    options={crewOptions}
    onConfirm={confirmCrew}
    onCancel={() => (crewPrompt = null)}
  />
  <!-- #1703: teamwork (CR 702.194a) is crew's picker on a spell. -->
  <CrewCostModal
    card={teamworkPrompt?.card ?? null}
    ability={null}
    threshold={teamworkPrompt?.n}
    keyword="Teamwork"
    rule="CR 702.194"
    options={teamworkOptions}
    onConfirm={confirmTeamwork}
    onCancel={() => (teamworkPrompt = null)}
  />
  <!-- #1703: blight N (CR 701.68a) — one creature you control. -->
  <SacrificeCostModal
    source={blightPrompt?.card ?? null}
    label={blightPrompt?.label ?? "a creature you control"}
    options={blightOptions}
    count={1}
    verb="Choose"
    castName={blightPrompt?.card.name}
    additional
    onConfirm={confirmBlight}
    onCancel={() => (blightPrompt = null)}
  />
  <!-- ADR 0100 amendment: reveal a card from hand / behold — one pick. -->
  <SacrificeCostModal
    source={revealPrompt?.card ?? null}
    label={revealPrompt?.label ?? "a card to show"}
    options={revealOptions}
    count={revealPrompt?.count ?? 1}
    verb={revealPrompt?.exile ? "Exile" : "Choose"}
    castName={revealPrompt?.card.name}
    additional
    onConfirm={confirmReveal}
    onCancel={() => (revealPrompt = null)}
  />
  <!-- #5406: the creature type a behold that prints none is paid with. -->
  <BeholdTypeModal
    card={castTypePrompt?.card ?? null}
    types={castTypePrompt?.card.cast_creature_types ?? []}
    count={0}
    purpose={castTypePrompt?.card.target_mode ? "target" : "named"}
    onConfirm={confirmCastType}
    onCancel={() => (castTypePrompt = null)}
  />
  <BeholdTypeModal
    card={beholdTypePrompt?.card ?? null}
    types={beholdTypePrompt?.types ?? []}
    count={beholdTypePrompt?.count ?? 2}
    onConfirm={confirmBeholdType}
    onCancel={() => (beholdTypePrompt = null)}
  />
  <!-- #3536: exile six cards from your graveyard, as a spell's additional
       cost — the discard picker with the verb "Exile", over the graveyard. -->
  <DiscardCostModal
    card={exileCardsPrompt?.card ?? null}
    options={exileCardsOptions}
    need={exileCardsPrompt?.count}
    label={exileCardsPrompt?.label}
    variable={!!exileCardsPrompt?.manaValueMin}
    manaValueMin={exileCardsPrompt?.manaValueMin}
    verb="Exile"
    note={exileCardsPrompt ? exileCostNote(exileCardsPrompt.cost) : undefined}
    where={exileCardsPrompt ? exileCostWhere(exileCardsPrompt.cost) : undefined}
    onConfirm={confirmExileCards}
    onCancel={() => (exileCardsPrompt = null)}
  />
  <!-- #3402: exile a creature you control, as a spell's additional cost. -->
  <SacrificeCostModal
    source={exilePrompt?.card ?? null}
    label={exilePrompt?.label ?? "a permanent you control"}
    options={exilePromptOptions}
    count={exilePrompt?.count ?? 1}
    verb="Exile"
    castName={exilePrompt?.card.name}
    additional
    onConfirm={confirmExilePermanent}
    onCancel={() => (exilePrompt = null)}
  />
  <!-- #5247: return a permanent you control to its owner's hand, as a
       spell's additional cost. The picks ride cast_spell's return_ids. -->
  <SacrificeCostModal
    source={returnPrompt?.card ?? null}
    label={returnPrompt?.label ?? "a permanent you control"}
    options={returnPromptOptions}
    count={returnPrompt?.count ?? 1}
    min={returnPrompt?.countFromX ? 0 : undefined}
    countIsX={returnPrompt?.countFromX === true}
    verb="Return"
    castName={returnPrompt?.card.name}
    additional
    onConfirm={confirmReturnPermanent}
    onCancel={() => (returnPrompt = null)}
  />
  <!-- #3868: tap an untapped Vampire you control, as a spell's additional
       cost. The picks ride cast_spell's teamwork_ids. -->
  <SacrificeCostModal
    source={addTapPrompt?.card ?? null}
    label={addTapPrompt?.label ?? "an untapped permanent you control"}
    options={addTapPromptOptions}
    count={addTapPrompt?.count ?? 1}
    min={addTapPrompt?.min}
    verb="Tap"
    castName={addTapPrompt?.card.name}
    additional
    onConfirm={confirmAddTap}
    onCancel={() => (addTapPrompt = null)}
  />
  <!-- #4055 (ADR 0202, CR 702.47a): the objects a spliced card's cost that
       is not mana spends — the sacrifice picker (Torrent of Stone), the
       return picker (Veil of Secrecy) or the tap picker (Hundred-Talon
       Strike) over the board, the exile picker (Horobi's Whisper) over the
       graveyard. -->
  <SacrificeCostModal
    source={splicePrompt && splicePrompt.step.kind !== "exile" ? splicePrompt.card : null}
    label={splicePrompt?.step.label ?? "a permanent you control"}
    options={splicePickOptions}
    count={splicePrompt?.step.count ?? 1}
    verb={splicePrompt?.step.verb ?? "Sacrifice"}
    castName={splicePrompt
      ? `${splicePrompt.card.name}, splicing ${splicePrompt.offer.name}`
      : undefined}
    additional
    onConfirm={confirmSplicePick}
    onCancel={() => (splicePrompt = null)}
  />
  <DiscardCostModal
    card={splicePrompt && splicePrompt.step.kind === "exile" ? splicePrompt.card : null}
    options={splicePickOptions}
    need={splicePrompt?.step.count}
    label={splicePrompt?.step.label}
    verb="Exile"
    note="exiled from your graveyard · not a discard"
    where="in your graveyard"
    onConfirm={confirmSplicePick}
    onCancel={() => (splicePrompt = null)}
  />
  <!-- #3175: exile any number of blue cards from your hand (a March). -->
  <SacrificeCostModal
    source={handExilePrompt?.card ?? null}
    label={handExilePrompt?.label ?? "any number of cards from your hand"}
    options={handExilePromptOptions}
    count={handExilePromptOptions.length}
    min={0}
    verb="Exile"
    castName={handExilePrompt?.card.name}
    additional
    onConfirm={confirmHandExile}
    onCancel={() => (handExilePrompt = null)}
  />
  <CounterCostModal
    gone={goneOffers}
    card={counterPrompt?.card ?? manaCounterPrompt?.card ?? null}
    ability={counterPrompt?.ability ?? manaCounterPrompt?.ability ?? null}
    board={counterCostBoard}
    onConfirm={confirmCounterCost}
    onCancel={() => {
      if (manaCounterPrompt) resetManaCostPayment();
      counterPrompt = null;
      manaCounterPrompt = null;
    }}
  />
  <FacePickerModal
    card={facePromptCard}
    zone={facePromptZone}
    onConfirm={confirmFace}
    onCancel={() => (facePromptCard = null)}
  />
  <PermissionTypeModal
    card={permissionTypePromptCard}
    onConfirm={confirmPermissionType}
    onCancel={() => {
      permissionTypePromptCard = null;
      permissionTypePromptChoices = {};
    }}
  />
  <AlternativeCostModal
    card={altCostPromptCard && withoutLeftPlayers(altCostPromptCard, view.seats)}
    gameID={view.id}
    castChoices={altCostPromptChoices}
    seats={view.seats}
    forceCast={altCostPromptForceCast}
    preferKey={altCostPromptPrefer}
    onConfirm={confirmAltCost}
    onCancel={() => {
      altCostPromptCard = null;
      altCostPromptChoices = {};
      altCostPromptPrefer = undefined;
    }}
  />
  <AltCostPaymentModal
    card={altPayPromptCard}
    offer={altPayOffer ?? null}
    options={altPayOptions}
    onConfirm={confirmAltPay}
    onCancel={() => {
      altPayPromptCard = null;
      altPayPromptChoices = {};
    }}
  />
  <!-- #1727: an alternative cost's sacrifice ("Flashback—Sacrifice
       three creatures") is the sacrifice picker; the picks pay the
       offer, on alt_cost_ids. -->
  <SacrificeCostModal
    source={altSacPromptCard}
    label={altSacPromptLabel}
    options={altSacOptions}
    count={altSacBounds.max}
    min={altSacBounds.min}
    eachOf={altSacPromptClause?.each_of}
    countIsX={altSacPromptClause?.count_from_x === true}
    prices={altSacPromptPrices}
    castName={altSacPromptCard?.name}
    onConfirm={confirmAltSacrifice}
    onCancel={() => {
      altSacPromptCard = null;
      altSacPromptChoices = {};
      altSacPromptClause = undefined;
      altSacPromptPrices = undefined;
    }}
  />
  <!-- #5390: an alternative cost's "remove N counters from among
       creatures you control" is the ability's counter picker; the
       payment rides cast_spell's counter fields. -->
  <CounterCostModal
    gone={goneOffers}
    card={castCounterPrompt?.card ?? null}
    ability={castCounterPrompt ? { ...castCounterPrompt.offer, index: -1 } : null}
    board={view.battlefield.cards}
    payFor={!castCounterPrompt?.additional && altCostCountersDefineX(castCounterPrompt?.offer)
      ? "cast this spell. The number you remove is X"
      : "cast this spell"}
    onConfirm={confirmCastCounterCost}
    onCancel={() => (castCounterPrompt = null)}
  />
  <!-- ADR 0135 §1: an alternative cost's tap ("tap an untapped creature
       you control rather than pay this spell's mana cost") is the tap
       picker; the picks pay the offer, on alt_cost_ids. -->
  <SacrificeCostModal
    source={altTapPromptCard}
    label={altTapPromptLabel}
    options={altTapOptions}
    count={altTapBounds.max}
    min={altTapBounds.min}
    verb="Tap"
    castName={altTapPromptCard?.name}
    tapPrices={altTapPromptPrices}
    onConfirm={confirmAltTap}
    onCancel={() => {
      altTapPromptCard = null;
      altTapPromptChoices = {};
      altTapPromptClause = undefined;
      altTapPromptPrices = undefined;
    }}
  />
  <!-- ADR 0100: the count and the label are the cost THIS cast pays —
       the chosen branch of an either/or cost, or the card's own. -->
  <DiscardCostModal
    card={discardPromptCard}
    options={discardCostOptions}
    need={discardPromptNeed ?? discardPromptCost?.discard_cards}
    label={discardPromptNeed !== undefined
      ? (discardPromptCost?.label ?? "Discard X cards").replace(/\bX\b/, String(discardPromptNeed))
      : discardPromptCost?.label}
    onConfirm={confirmDiscardCost}
    onCancel={() => {
      discardPromptCard = null;
      discardPromptChoices = {};
      discardPromptAfterX = false;
    }}
  />
  <!-- #2598: "Reveal X black cards from your hand" (Martyr of Bones),
       the same picker with the verb changed. Revealing moves nothing, so
       the confirm names how many are shown; the number IS the X. -->
  <DiscardCostModal
    card={abilityRevealPrompt?.card ?? null}
    options={abilityRevealOptions}
    need={abilityRevealPrompt?.ability.reveal_cost_n}
    label={abilityRevealPrompt?.ability.reveal_cost_label}
    variable={abilityRevealPrompt?.ability.reveal_cost_count_from_x}
    verb="Reveal"
    note="cost · CR 602.2b"
    onConfirm={confirmAbilityRevealCost}
    onCancel={() => {
      abilityRevealPrompt = null;
      abilityRevealIDs = [];
      abilityRevealX = undefined;
    }}
  />
  {#if closedNotice}
    <p class="closed-notice" role="status">{closedNotice}</p>
  {/if}
  <!-- #660: the same picker, one cost site over — an activated
       ability's "Discard a creature card" (CR 602.2b). -->
  <DiscardCostModal
    card={abilityDiscardPrompt?.card ?? null}
    options={abilityDiscardOptions}
    need={abilityDiscardPrompt?.ability.discard_cost_n}
    label={abilityDiscardPrompt?.ability.discard_cost_label}
    variable={abilityDiscardPrompt?.ability.discard_cost_count_from_x}
    differentNames={abilityDiscardPrompt?.ability.discard_cost_different_names}
    sameName={abilityDiscardPrompt?.ability.discard_cost_same_name}
    onConfirm={confirmAbilityDiscardCost}
    onCancel={() => {
      abilityDiscardPrompt = null;
      abilityDiscardIDs = [];
    }}
  />
  <!-- #1297: "Exile two cards from your graveyard" (Grim Lavamancer),
       "Exile a card from your hand" (Holistic Wisdom). The discard
       picker with the verb changed and the pile named; the answer
       rides exile_ids, never discard_ids. -->
  <DiscardCostModal
    card={abilityExilePrompt?.card ?? null}
    options={abilityExileOptions}
    need={abilityExilePrompt?.ability.exile_cost_n}
    label={abilityExilePrompt?.ability.exile_cost_label}
    variable={abilityExilePrompt?.ability.exile_cost_any_number}
    symbolColor={abilityExilePrompt?.ability.exile_cost_symbol_color}
    symbolMin={abilityExilePrompt?.ability.exile_cost_symbol_min}
    manaValueMin={abilityExilePrompt?.ability.exile_cost_mana_value_min}
    verb={abilityExilePrompt ? exileCostVerb(abilityExilePrompt.ability) : "Exile"}
    note={abilityExilePrompt ? exileCostNote(abilityExilePrompt.ability) : undefined}
    where={abilityExilePrompt ? exileCostWhere(abilityExilePrompt.ability) : undefined}
    sameGraveyard={abilityExilePrompt?.ability.exile_cost_single_graveyard}
    ownerName={(id) => view.seats.find((s) => s.id === id)?.name ?? "A player"}
    onConfirm={confirmAbilityExileCost}
    onCancel={() => {
      abilityExilePrompt = null;
      abilityExileIDs = [];
      abilityDiscardIDs = [];
    }}
  />
  <!-- ADR 0109 §7 (#1902): "Put a card from your hand on top of your
       library" (Penance, Leashling). The discard picker with its own
       verb and small print; the answer rides top_ids. -->
  <DiscardCostModal
    card={abilityTopPrompt?.card ?? null}
    options={abilityTopOptions}
    need={abilityTopPrompt?.ability.top_cost_n}
    label={abilityTopPrompt?.ability.top_cost_label}
    verb="Put on top"
    note={topCostNote}
    onConfirm={confirmAbilityTopCost}
    onCancel={() => {
      abilityTopPrompt = null;
      abilityTopIDs = [];
      abilityExileIDs = [];
      abilityDiscardIDs = [];
    }}
  />
  <!-- ADR 0109 §7 and owner decision 3: "Discard a card at random" and
       "Exile the top N cards of your library" have nothing to pick, so
       they are confirmed rather than picked. -->
  <CostConfirmModal
    card={abilityCostConfirmPrompt?.card ?? null}
    lines={abilityCostConfirmLines}
    note={abilityCostConfirmPrompt ? costConfirmNote(abilityCostConfirmPrompt.ability) : undefined}
    onConfirm={confirmAbilityCostConfirm}
    onCancel={() => {
      abilityCostConfirmPrompt = null;
      abilityTopIDs = [];
      abilityExileIDs = [];
      abilityDiscardIDs = [];
    }}
  />
  <!-- #6125: X in a mana ability's own cost (Wizard's Rockets' "{X},
       {T}, Sacrifice this artifact"). The X rides activate_mana_ability
       as x_value. -->
  <!-- #6101: "Choose a player. That player adds one mana of any color
       they choose." (Spectral Searchlight). The player rides
       activate_mana_ability as chosen_player. -->
  <ManaChosenPlayerModal
    card={manaPlayerPrompt?.card ?? null}
    players={manaPlayerOptions}
    onConfirm={confirmManaChosenPlayer}
    onCancel={() => {
      manaPlayerPrompt = null;
      resetManaCostPayment();
    }}
  />
  <XCostModal
    gameID={view.id}
    card={manaXPrompt?.card ?? null}
    suggestedMax={suggestedX}
    costLabel={manaXPrompt?.ability.mana_cost}
    onConfirm={confirmManaX}
    onCancel={() => {
      manaXPrompt = null;
      resetManaCostPayment();
    }}
  />
  <!-- #6085: "Reveal any number of cards with {X} in their mana cost"
       (Rosheen, Roaring Prophet). The discard picker with the verb
       changed and any number, none included; the answer rides
       reveal_ids. Revealing moves nothing (CR 701.20b). -->
  <DiscardCostModal
    card={manaRevealPrompt?.card ?? null}
    options={manaRevealOptions}
    label={manaRevealPrompt?.ability.reveal_cost_label}
    variable={true}
    verb="Reveal"
    note="mana ability · CR 605.3b"
    onConfirm={confirmManaRevealCost}
    onCancel={() => {
      manaRevealPrompt = null;
      manaRevealIDs = [];
    }}
  />
  <!-- #1213: the mana-ability half of the discard picker (Skirge
       Familiar). Same modal, same wire field, a different action. -->
  <DiscardCostModal
    card={manaDiscardPrompt?.card ?? null}
    options={manaDiscardOptions}
    need={manaDiscardPrompt?.ability.discard_cost_n}
    label={manaDiscardPrompt?.ability.discard_cost_label}
    onConfirm={confirmManaDiscardCost}
    onCancel={() => {
      manaDiscardPrompt = null;
      manaDiscardIDs = [];
    }}
  />
  <!-- #1283: "Exile a card from your hand" (Cadaverous Bloom). The
       discard picker with the verb changed; the answer rides
       exile_ids, never discard_ids. -->
  <DiscardCostModal
    card={manaExilePrompt?.card ?? null}
    options={manaExileOptions}
    need={manaExilePrompt?.ability.exile_cost_n}
    label={manaExilePrompt?.ability.exile_cost_label}
    variable={manaExilePrompt?.ability.exile_cost_any_number}
    manaValueMin={manaExilePrompt?.ability.exile_cost_mana_value_min}
    verb="Exile"
    note={manaExilePrompt ? exileCostNote(manaExilePrompt.ability) : undefined}
    where={manaExilePrompt ? exileCostWhere(manaExilePrompt.ability) : undefined}
    onConfirm={confirmManaExileCost}
    onCancel={() => {
      manaExilePrompt = null;
      manaExileIDs = [];
      manaDiscardIDs = [];
    }}
  />
  <!-- #1213: "Return a permanent you control to its owner's hand" as
       a cost. The sacrifice picker with a different verb. -->
  <SacrificeCostModal
    source={abilityReturnPrompt?.card ?? null}
    label={abilityReturnPrompt?.ability.return_label ?? "a permanent you control"}
    options={abilityReturnOptions}
    count={abilityReturnPrompt?.ability.return_options?.max ?? 1}
    verb="Return"
    onConfirm={confirmAbilityReturnCost}
    onCancel={() => {
      abilityReturnPrompt = null;
      abilityReturnIDs = [];
    }}
  />
  <!-- #1600: "Exile a creature you control" as a cost (The Soul Stone,
       Altar of Bhaal, City of Shadows). The sacrifice picker with the
       verb "Exile"; the answer rides exile_permanent_ids. -->
  <SacrificeCostModal
    source={abilityExilePermanentPrompt?.card ?? null}
    label={abilityExilePermanentPrompt?.ability.exile_permanent_label ?? "a creature you control"}
    options={abilityExilePermanentOptions}
    count={abilityExilePermanentPrompt?.ability.exile_permanent_options?.max ?? 1}
    min={abilityExilePermanentPrompt?.ability.exile_permanent_options?.min}
    eachOf={abilityExilePermanentPrompt?.ability.exile_permanent_options?.each_of}
    shares={abilityExilePermanentPrompt?.ability.exile_permanent_options?.shares}
    verb="Exile"
    onConfirm={confirmAbilityExilePermanentCost}
    onCancel={() => {
      abilityExilePermanentPrompt = null;
      abilityExilePermanentIDs = [];
      abilityReturnIDs = [];
    }}
  />
  <!-- #4799: "Unattach an Equipment from <this>" as a cost (Captain
       America, First Avenger). The sacrifice picker with the verb
       "Unattach"; the answer rides unattach_ids. -->
  <SacrificeCostModal
    source={abilityUnattachPrompt?.card ?? null}
    label={abilityUnattachPrompt?.ability.unattach_label ?? "an Equipment"}
    options={abilityUnattachOptions}
    count={abilityUnattachPrompt?.ability.unattach_options?.max ?? 1}
    verb="Unattach"
    onConfirm={confirmAbilityUnattachCost}
    onCancel={() => {
      abilityUnattachPrompt = null;
      abilityUnattachIDs = [];
      abilityExilePermanentIDs = [];
      abilityReturnIDs = [];
    }}
  />
  <!-- #4684: "Blight N" as a cost (Gristle Glutton). The sacrifice
       picker with the verb "Blight"; the answer rides blight_ids. -->
  <SacrificeCostModal
    source={abilityBlightPrompt?.card ?? null}
    label={blightCostLabel(abilityBlightPrompt?.ability.blight)}
    options={abilityBlightOptions}
    count={1}
    verb="Blight"
    onConfirm={confirmAbilityBlightCost}
    onCancel={() => {
      abilityBlightPrompt = null;
      abilityBlightIDs = [];
      abilityUnattachIDs = [];
      abilityExilePermanentIDs = [];
      abilityReturnIDs = [];
    }}
  />
  <!-- #1600: the same picker for Food Chain's mana ability. -->
  <SacrificeCostModal
    source={manaExilePermanentPrompt?.card ?? null}
    label={manaExilePermanentPrompt?.ability.exile_permanent_label ?? "a creature you control"}
    options={manaExilePermanentOptions}
    count={manaExilePermanentPrompt?.ability.exile_permanent_options?.max ?? 1}
    verb="Exile"
    onConfirm={confirmManaExilePermanentCost}
    onCancel={() => {
      manaExilePermanentPrompt = null;
      resetManaCostPayment();
    }}
  />
  <!-- #759: station's "Tap another untapped creature you control".
       The sacrifice picker once more, with the verb "Tap". #5669: and
       "Untap" for Halo Fountain's "Untap a tapped creature you control". -->
  <SacrificeCostModal
    source={abilityTapPrompt?.card ?? null}
    label={abilityTapPrompt?.ability.tap_others_label ?? "another untapped creature you control"}
    options={abilityTapOptions}
    count={abilityTapPrompt?.ability.tap_others_options?.max ?? 1}
    min={abilityTapBounds.min}
    verb={abilityTapPrompt?.ability.tap_others_untap ? "Untap" : "Tap"}
    onConfirm={confirmAbilityTapCost}
    onCancel={() => {
      abilityTapPrompt = null;
      abilityTapIDs = [];
      abilityTapX = undefined;
      abilityReturnIDs = [];
    }}
  />
  <!-- #758: Springleaf Drum's mana-ability spelling of the same
       TapOthers component. -->
  <SacrificeCostModal
    source={manaTapPrompt?.card ?? null}
    label={manaTapPrompt?.ability.tap_others_label ?? "an untapped creature you control"}
    options={manaTapOptions}
    count={manaTapPrompt?.ability.tap_others_options?.max ?? 1}
    min={manaTapPrompt?.ability.tap_others_options?.min}
    verb={manaTapPrompt?.ability.tap_others_untap ? "Untap" : "Tap"}
    onConfirm={confirmManaTapCost}
    onCancel={() => {
      manaTapPrompt = null;
      resetManaCostPayment();
    }}
  />
  <!-- Keyed on the step: a second sacrifice of one cast starts unpicked. -->
  {#key sacrificePromptStep}
    <SacrificeCostModal
      source={sacrificePromptCard}
      label={sacrificePromptLabel}
      options={castSacrificeOptions}
      count={castSacrificeBounds.max}
      min={castSacrificeBounds.min}
      countIsX={sacrificePromptClause?.count_from_x === true}
      eachOf={sacrificePromptClause?.each_of}
      all={sacrificesAll(sacrificePromptClause)}
      castName={sacrificePromptCard?.name}
      additional
      onConfirm={confirmSacrificeCost}
      onCancel={() => {
        sacrificePromptCard = null;
        sacrificePromptChoices = {};
      }}
    />
  {/key}
  <!-- #1563, CR 601.2d: the shares of a divided step, asked once its
       two or more targets are picked. -->
  <DivideDamageModal
    sourceName={dividePrompt ? dividePrompt.card.name : null}
    targets={divideTargets}
    total={dividePrompt?.divide ?? 0}
    text={$divideText}
    upTo={dividePrompt?.divideUpTo === true}
    rank={dividePrompt?.choiceID ? "choice" : "flow"}
    onConfirm={confirmDivision}
    onCancel={() => (dividePrompt = null)}
  />
  <!-- S82 GAP12, CR 601.2d: the sacrificed creature's keyword abilities,
       divided among two or more picked targets. -->
  <DivideKeywordsModal
    sourceName={keywordDividePrompt ? keywordDividePrompt.state.card.name : null}
    abilities={keywordDividePrompt?.abilities ?? []}
    rank={keywordDividePrompt?.state.choiceID ? "choice" : "flow"}
    targets={keywordDivideTargets}
    onConfirm={confirmKeywordDivision}
    onCancel={() => (keywordDividePrompt = null)}
  />
  <XCostModal
    gameID={view.id}
    card={xPromptCard}
    suggestedMax={xPromptCard?.additional_cost?.blight_x
      ? Math.min(suggestedX, xPromptCard.additional_cost.blight_x_max ?? 0)
      : suggestedX}
    maxX={xPromptLifeMax}
    maxXUnit={xPromptLifeMax !== undefined ? "life" : undefined}
    life={viewerLife}
    xCeiling={xPromptCard ? xCeilingFor(xPromptCard, xPromptChoices.altCost) : undefined}
    xValues={xPromptCard?.x_values}
    minX={xPromptCard ? optionalCostXFloor(xPromptCard, xPromptChoices.optionalCosts) : 0}
    costLabel={castCostLabel(xPromptCard, xPromptChoices.altCost)}
    castParams={castPreviewParams(xPromptChoices)}
    onConfirm={confirmX}
    onCancel={() => {
      xPromptCard = null;
      xPromptChoices = {};
    }}
  />
  <!-- The same picker for an activated ability's {X} (CR 602.2b),
       priced against the ABILITY's cost rather than the card's. -->
  <XCostModal
    gameID={view.id}
    card={xAbilityPrompt?.card ?? null}
    suggestedMax={suggestedAbilityX}
    abilityIndex={xAbilityPrompt?.ability.index}
    costLabel={xAbilityPrompt?.ability.mana_cost ??
      (xAbilityPrompt?.ability.loyalty_cost_x ? "{X}" : undefined)}
    minX={xAbilityPrompt?.ability.min_x ?? 0}
    maxX={xAbilityPrompt
      ? abilityMaxX(xAbilityPrompt.ability, viewerEnergy, xAbilityLoyalty)
      : undefined}
    maxXUnit={xAbilityPrompt?.ability.life_cost_x
      ? "life"
      : xAbilityPrompt?.ability.loyalty_cost_x
        ? "loyalty"
        : "energy"}
    life={viewerLife}
    xValues={xAbilityPrompt?.ability.x_values}
    confirmVerb="Activate"
    onConfirm={confirmAbilityX}
    onCancel={() => (xAbilityPrompt = null)}
  />
  <!-- #5249: and for a special action's {X} (CR 107.3d), held under the
       server's own ceiling for the row. -->
  <XCostModal
    gameID={view.id}
    card={xSpecialPrompt?.card ?? null}
    suggestedMax={xSpecialPrompt?.row.x_max ?? 0}
    costLabel={xSpecialPrompt?.row.cost}
    maxX={xSpecialPrompt?.row.x_max ?? 0}
    minX={xSpecialPrompt?.row.x_min ?? 0}
    maxXUnit="mana"
    confirmVerb={xSpecialPrompt?.row.kind === "suspend" ? L.xPickerSuspend : L.xPickerTurnFaceUp}
    onConfirm={confirmSpecialX}
    onCancel={() => (xSpecialPrompt = null)}
  />
  <!-- S82: Gift of Doom's morph cost (sacrifice another creature) and its
       "you may attach it to a creature" as it turns face up. -->
  <SacrificeCostModal
    source={morphSpecialPrompt?.card ?? null}
    label={morphSpecialPrompt?.stage === "attach" ? "a creature" : "another creature"}
    options={morphSpecialOptions}
    count={1}
    min={morphSpecialPrompt?.stage === "attach" ? 0 : 1}
    verb={morphSpecialPrompt?.stage === "attach" ? "Attach" : "Sacrifice"}
    onConfirm={confirmSpecialMorph}
    onCancel={() => (morphSpecialPrompt = null)}
  />
  <!-- S82: Fathom Seer's returned Islands (CR 702.37e) and Vesuvan
       Shapeshifter's "you may choose another creature" (CR 708.11). -->
  <SacrificeCostModal
    source={morphCostPrompt && morphCostPrompt.stage !== "discard" ? morphCostPrompt.card : null}
    label={morphCostPrompt?.stage === "copy"
      ? "another creature"
      : morphCostPrompt?.row.return_sacrifices
        ? "permanents you control"
        : "Islands you control"}
    options={morphCostOptions}
    count={morphCostPrompt?.stage === "return" ? (morphCostPrompt.row.return_count ?? 1) : 1}
    min={morphCostPrompt?.stage === "copy" ? 0 : undefined}
    verb={morphCostPrompt?.stage === "copy"
      ? "Copy"
      : morphCostPrompt?.row.return_sacrifices
        ? "Sacrifice"
        : "Return"}
    onConfirm={confirmMorphCost}
    onCancel={() => (morphCostPrompt = null)}
  />
  <!-- S82: and Gathan Raiders' discard, the one-card hand picker. -->
  <DiscardCostModal
    card={morphCostPrompt?.stage === "discard" ? morphCostPrompt.card : null}
    options={morphDiscardOptions}
    need={1}
    label={morphCostPrompt?.row.label}
    verb="Discard"
    note="morph cost · CR 702.37e"
    onConfirm={confirmMorphCost}
    onCancel={() => (morphCostPrompt = null)}
  />
  <!-- #6249: and for a morph cost that is a reveal (CR 702.37e), the
       one card picker the reveal costs use, asking for one card. -->
  <DiscardCostModal
    card={revealSpecialPrompt?.card ?? null}
    options={revealSpecialOptions}
    need={1}
    label={revealSpecialPrompt?.row.label}
    verb="Reveal"
    note="morph cost · CR 702.37e"
    onConfirm={confirmSpecialReveal}
    onCancel={() => (revealSpecialPrompt = null)}
  />
  <!-- CR 107.4f (#916): how many Phyrexian symbols the CAST pays
       with 2 life each. Between the X picker and the convoke picker,
       because it is announced with them and priced after X. -->
  <PhyrexianCostModal
    gameID={view.id}
    card={phyrexianPrompt?.card ?? null}
    symbols={phyrexianPrompt?.symbols ?? 0}
    granted={phyrexianPrompt?.granted ?? 0}
    suggest={phyrexianPrompt?.suggest ?? false}
    life={viewerLife}
    xValue={phyrexianPrompt?.choices.xValue}
    castParams={castPreviewParams(phyrexianPrompt?.choices)}
    costLabel={castCostLabel(phyrexianPrompt?.card, phyrexianPrompt?.choices.altCost)}
    onConfirm={confirmPhyrexianLife}
    onCancel={() => (phyrexianPrompt = null)}
  />
  <!-- The same stepper for an activated ability's mana component
       (CR 602.2b), priced against the ABILITY's cost. -->
  <PhyrexianCostModal
    gameID={view.id}
    card={phyrexianAbilityPrompt?.card ?? null}
    symbols={phyrexianAbilityPrompt ? (phyrexianAbilityPrompt.ability.phyrexian_symbols ?? 0) : 0}
    granted={phyrexianAbilityPrompt
      ? phyrexianGrantedForAbility(phyrexianAbilityPrompt.ability)
      : 0}
    suggest={phyrexianAbilityPrompt?.suggest ?? false}
    life={viewerLife}
    xValue={phyrexianAbilityPrompt?.xValue}
    abilityIndex={phyrexianAbilityPrompt?.ability.index}
    costLabel={phyrexianAbilityPrompt?.ability.mana_cost}
    confirmVerb="Activate"
    onConfirm={confirmAbilityPhyrexianLife}
    onCancel={() => (phyrexianAbilityPrompt = null)}
  />
  <TapCostModal
    card={tapPromptCard}
    cost={tapPromptCard ? (tapCostFor(tapPromptCard, tapPromptChoices) ?? null) : null}
    options={tapCostOptions}
    limit={tapCostCap}
    gameID={view.id}
    xValue={tapPromptChoices.xValue}
    castParams={castPreviewParams(tapPromptChoices)}
    onConfirm={confirmTapCost}
    onCancel={() => {
      tapPromptCard = null;
      tapPromptChoices = {};
    }}
  />
  <!-- ADR 0100: delve's graveyard picker, capped by the server's
       delve_budget for the announcement so far. -->
  <DelveCostModal
    gameID={view.id}
    card={delvePromptCard}
    options={delveCostOptions}
    xValue={delvePromptChoices.xValue ?? 0}
    phyrexianLife={delvePromptChoices.phyrexianLife ?? 0}
    castParams={castPreviewParams(delvePromptChoices)}
    onConfirm={confirmDelve}
    onCancel={() => {
      delvePromptCard = null;
      delvePromptChoices = {};
    }}
  />
  <!-- S82 GAP12: loyalty spent as mana of any colour, capped by the
       server's loyalty_budget for the announcement so far. -->
  <LoyaltyPayModal
    gone={goneOffers}
    gameID={view.id}
    card={loyaltyPromptCard}
    permanents={view.battlefield.cards}
    xValue={loyaltyPromptChoices.xValue ?? 0}
    phyrexianLife={loyaltyPromptChoices.phyrexianLife ?? 0}
    castParams={castPreviewParams(loyaltyPromptChoices)}
    onConfirm={confirmLoyalty}
    onCancel={() => {
      loyaltyPromptCard = null;
      loyaltyPromptChoices = {};
    }}
  />
  <!-- #1310: the same picker for an activated ability's "Waterbend
       {N}:" cost, fed the ability's own clause. -->
  <TapCostModal
    card={abilityWaterbendPrompt?.card ?? null}
    cost={abilityWaterbendPrompt?.ability.waterbend ?? null}
    options={abilityWaterbendOptions}
    limit={abilityWaterbendPrompt?.ability.waterbend
      ? waterbendLimit(abilityWaterbendPrompt.ability.waterbend, abilityWaterbendPrompt.xValue)
      : 0}
    onConfirm={confirmAbilityWaterbend}
    onCancel={() => {
      abilityWaterbendPrompt = null;
      abilityWaterbendIDs = undefined;
    }}
  />
  <!-- S9-12: which colour a chosen-colour cost reduction (Lona) takes off. -->
  <ModePickerModal
    card={reductionColorCard}
    onConfirm={confirmReductionColor}
    onCancel={() => {
      reductionColorPrompt = null;
    }}
  />
  <ModePickerModal
    card={modePromptCard}
    onConfirm={confirmModes}
    onCancel={() => {
      modePromptCard = null;
      modePromptChoices = {};
    }}
  />
  <!-- #2126, CR 702.120a: escalate's cards or creatures, named after the
       modes are chosen. The exact-count card picker, in two verbs. -->
  <DiscardCostModal
    card={escalatePrompt?.card ?? null}
    options={escalateOptions}
    need={escalateNeed}
    label={escalatePrompt?.card.modes?.escalate?.label}
    verb={escalatePrompt?.stage === "tap" ? "Tap" : "Discard"}
    note="escalate · CR 702.120a"
    where={escalatePrompt?.stage === "tap" ? "untapped under your control" : "in hand"}
    onConfirm={confirmEscalate}
    onCancel={() => {
      escalatePrompt = null;
    }}
  />
  <ModePickerModal
    card={abilityModeCard}
    onConfirm={confirmAbilityModes}
    onCancel={() => {
      abilityModePrompt = null;
    }}
  />
  <!-- #4566: which branch of an either/or cost pays this activation
       ("Sacrifice an artifact or discard a nonland card"). A branch the
       player can't pay is disabled. -->
  <ModePickerModal
    card={abilityBranchCard}
    onConfirm={confirmAbilityBranch}
    onCancel={() => {
      abilityBranchPrompt = null;
      abilityCostBranch = undefined;
    }}
  />
  <!-- #5397: the same question for a mana ability whose cost forages
       (Thornvault Forager): exile three cards from your graveyard, or
       sacrifice a Food. -->
  <ModePickerModal
    card={manaBranchCard}
    onConfirm={confirmManaBranch}
    onCancel={() => {
      manaBranchPrompt = null;
      manaCostBranch = undefined;
    }}
  />
  {#if $zoneBrowser}
    <ZoneBrowserModal
      {view}
      {viewerID}
      zoneKind={$zoneBrowser.zoneKind}
      ownerSeat={{ id: $zoneBrowser.ownerID, name: $zoneBrowser.ownerName }}
      sendAction={guardedSendAction}
      onClose={closeZoneBrowser}
      onTargetCard={handleTargetCard}
      onCastCard={$playsHeld ? undefined : startPlay}
      onActivateAbility={handleActivateAbility}
      onActivateManaAbility={(card, index) => handleMenuActivate(card, { kind: "mana", index })}
      sorcerySpeedBlocked={browsedZoneSorcerySpeedBlocked}
      {legal}
      {legalGate}
    />
  {/if}
  {#if $finalBoardViewer}
    <!-- #4912: an eliminated player's final board, opened from their
         tombstone. Read only. -->
    {@const finalSeat = view.seats.find((s) => s.id === $finalBoardViewer?.seatID)}
    {#if finalSeat && hasFinalBoard(finalSeat)}
      <FinalBoardModal
        seat={finalSeat}
        finalLife={finalLife(view, finalSeat)}
        onClose={closeFinalBoard}
      />
    {/if}
  {/if}
  <!-- #2960: where a card's ability menu is moved to (menuPlacement.ts):
       out of the card's transform and the lands row's scroll, so it is
       placed against the viewport like the picker below. -->
  <div data-popover-host style="display: contents"></div>
  {#if $manaSourcePicker}
    <!-- #1438: the anchored "which mana?" picker a left-click on a
         source with several mana abilities opens. Its pick routes
         exactly as the right-click menu's mana row does. -->
    <ManaSourcePicker
      {view}
      open={$manaSourcePicker}
      onPick={(card, index, colors) => handleMenuActivate(card, { kind: "mana", index, colors })}
      onClose={closeManaSourcePicker}
    />
  {/if}
  {#if castAnywayRequest}
    <DockRequest request={castAnywayRequest} />
  {/if}
  {#if $cardMenu}
    <CardContextMenu
      {view}
      {viewerID}
      {isAdmin}
      open={$cardMenu}
      sendAction={guardedSendAction}
      onActivate={handleMenuActivate}
      onClose={closeCardMenu}
      {legal}
      {legalGate}
    />
  {/if}
</div>

<style>
  .board {
    position: relative;
    width: 100%;
    height: 100%;
    display: grid;
    gap: 8px;
    padding: 6px;
    box-sizing: border-box;
    overflow: hidden;
    /* Table-like depth: a vignette from centre to edges on top of a
       radial "spotlight" in the middle, over a deep navy base. The
       spotlight anchors the eye at the stack/centre area without
       drawing attention from the panels themselves. */
    background:
      radial-gradient(
        60% 55% at 50% 50%,
        color-mix(in srgb, var(--accent) 5%, transparent) 0%,
        rgba(0, 0, 0, 0) 60%
      ),
      radial-gradient(120% 100% at 50% 100%, rgba(0, 0, 0, 0) 0%, rgba(0, 0, 0, 0.45) 80%),
      var(--bg-1);
  }
  /* ADR 0216 §10: the face-up plane's tab sits at the table's left edge on
     the line between the opponents' row and your board, where it covers no
     permanent (#8799), avatar or pile; the stack pile opens right of it, and the dock
     and the hover zoom are on the right. The row and focus layouts split
     the table evenly, the quadrant layout 0.7 / 1.3. */
  .planar-anchor {
    position: absolute;
    left: 8px;
    top: 50%;
    z-index: 35;
    transform: translateY(-50%);
    pointer-events: none;
  }
  :global(:root[data-table-layout="quadrant"]) .board[data-opp-count="2"] .planar-anchor,
  :global(:root[data-table-layout="quadrant"]) .board[data-opp-count="3"] .planar-anchor,
  :global(:root[data-table-layout="quadrant"]) .board[data-opp-count="4"] .planar-anchor,
  :global(:root[data-table-layout="quadrant"]) .board[data-opp-count="5"] .planar-anchor {
    top: 35%;
  }
  .board::before {
    /* Very subtle tiling noise to break up the flat gradients — makes
       the "table" feel material rather than plastic. SVG-data-URI keeps
       it zero-cost on the network. */
    content: "";
    position: absolute;
    inset: 0;
    pointer-events: none;
    background-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='140' height='140'%3E%3Cfilter id='n'%3E%3CfeTurbulence type='fractalNoise' baseFrequency='0.9' numOctaves='2' stitchTiles='stitch'/%3E%3CfeColorMatrix values='0 0 0 0 1 0 0 0 0 1 0 0 0 0 1 0 0 0 0.035 0'/%3E%3C/filter%3E%3Crect width='100%25' height='100%25' filter='url(%23n)'/%3E%3C/svg%3E");
    mix-blend-mode: overlay;
    opacity: 0.5;
  }
  /* #519: the board stays rendered and stays the last-known state
     (see ConnectionBanner.svelte's non-goals) — this only says so.
     Dimming + grayscale is a look, not the guard; guardedSendAction
     above is what actually stops a card action from going anywhere
     while the socket is down. Cards, panels and the stack all dim
     together rather than one at a time, so nothing looks selectively
     broken. */
  .board-disabled {
    filter: grayscale(0.45) brightness(0.82);
    cursor: not-allowed;
  }
  .board-disabled .slot,
  .board-disabled .board-expanded > :global(.panel) {
    pointer-events: none;
  }
  .slot {
    min-height: 0;
    min-width: 0;
    /* Anchors .expand-board. */
    position: relative;
  }

  /* ADR 0077 §6 as amended (#4065): the reflow's two new shapes come in
     with a short fade when the turn moves to an opponent and animations
     are on and motion is not reduced (Board adds .reflow-animate only
     then). The columns themselves change at once: animating
     grid-template-columns would resize every panel on the row each
     frame, and every row fit with it. */
  .slot.reflow-animate.reflow-avatar,
  .slot.reflow-animate.reflow-focus {
    animation: reflow-in 160ms var(--ease);
  }
  /* #4102: the same fade under a second name, swapped in on odd turns,
     so a turn change restarts it on cards that stay avatar cards and
     only move in the column. */
  .slot.reflow-animate.reflow-odd.reflow-avatar,
  .slot.reflow-animate.reflow-odd.reflow-focus {
    animation-name: reflow-in-odd;
  }
  /* #4115: a targeted seat's board comes in with the same fade, under
     its own name so it starts when the seat leaves the avatar column. */
  .slot.reflow-animate.reflow-targeted {
    animation: reflow-target-in 160ms var(--ease);
  }
  @keyframes reflow-target-in {
    from {
      opacity: 0.4;
    }
    to {
      opacity: 1;
    }
  }
  @keyframes reflow-in {
    from {
      opacity: 0.4;
    }
    to {
      opacity: 1;
    }
  }
  @keyframes reflow-in-odd {
    from {
      opacity: 0.4;
    }
    to {
      opacity: 1;
    }
  }
  @media (prefers-reduced-motion: reduce) {
    .slot.reflow-animate.reflow-avatar,
    .slot.reflow-animate.reflow-focus,
    .slot.reflow-animate.reflow-odd.reflow-avatar,
    .slot.reflow-animate.reflow-odd.reflow-focus,
    .slot.reflow-animate.reflow-targeted {
      animation: none;
    }
  }

  /* ADR 0120 §4: the expand button, at the slot's top-right corner
     where ADR 0077's collapse button was. Above the panel's own chrome
     (PlayerPanel's rail is z-index 3) and under the attention strip (40)
     and the hover zoom, because a prompt covering this button is strictly
     better than this button covering a prompt. It shows on the slot's
     hover and on focus; without a hovering pointer it always shows,
     because there it is the only way in. */
  .expand-board {
    position: absolute;
    top: 6px;
    right: 6px;
    z-index: 10;
    padding: 3px 6px;
    border-radius: 6px;
    border: 1px solid var(--border);
    background: var(--surface);
    color: var(--fg-muted);
    font-size: 12px;
    line-height: 1;
    cursor: pointer;
    opacity: 0;
    transition: opacity 120ms ease;
  }
  /* A short window (200% zoom): the dock is as tall as your half, so your
     own button stands left of it. */
  @media (min-width: 600px) and (max-height: 620px) {
    .slot[data-pos="self"] > .expand-board {
      right: calc(var(--dock-w, 0px) + 16px);
    }
  }
  .slot:hover > .expand-board,
  .expand-board:focus-visible {
    opacity: 1;
  }
  .expand-board:hover {
    color: var(--fg);
    border-color: var(--border-strong);
  }
  @media (hover: none) {
    .expand-board {
      opacity: 1;
    }
  }

  /* ADR 0120 §2: the expanded board. z 32: above every panel's chrome
     (≤ 10), below the arrows (35–36), the floating stack (38), the
     attention strip (40), the dock (55), card-local menus (60+), modals
     (200) and the hover zoom (300). Full height, stopping above the dock
     by the zoom's own clearance, so nothing in it is ever under the dock.
     Board.svelte sets `left` and `width` inline to the span beside the
     avatar; `.fill` (no span: a phone, or an avatar with no box) takes
     the whole board. No scrim: the table around it stays clickable. */
  .board-expanded {
    position: absolute;
    top: 10px;
    bottom: calc(10px + var(--dock-zoom-clear, 0px));
    z-index: 32;
    display: flex;
    min-width: 0;
    border-radius: 14px;
    background: var(--surface);
    box-shadow: var(--shadow-lg);
    transform-origin: center;
  }
  .board-expanded.fill {
    left: 6px;
    right: 6px;
  }
  /* A short window (200% zoom): above the dock there is room for little
     more than the header, so it stands left of the dock instead. */
  @media (min-width: 600px) and (max-height: 620px) {
    .board-expanded {
      bottom: 10px;
    }
    .board-expanded.fill {
      right: calc(var(--dock-w, 0px) + 25px);
    }
  }
  /* §4: a 120 ms fade in, from 0.98, only with animations on and motion
     not reduced. */
  .board-expanded.animate {
    animation: board-expand-in 120ms ease-out;
  }
  @keyframes board-expand-in {
    from {
      opacity: 0;
      transform: scale(0.98);
    }
    to {
      opacity: 1;
      transform: none;
    }
  }
  .board-expanded > :global(.panel) {
    flex: 1 1 auto;
    min-width: 0;
    border-color: var(--border-strong);
  }
  .board-expanded.pinned > :global(.panel) {
    border-color: var(--accent, var(--border-strong));
  }
  /* §5: a phone gets the board's whole area. */
  @media (max-width: 599px) {
    .board-expanded,
    .board-expanded.fill {
      inset: 0;
      width: auto;
    }
  }

  /* §4: the pin toggle, at the right end of the overlay panel's header
     (ADR 0120 as amended 2026-10-18): centred on its 52px, inside the
     panel's 8px padding, where the header keeps its right end clear. */
  .pin-board {
    position: absolute;
    top: 22px;
    right: 16px;
    z-index: 20;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    padding: 3px 5px;
    border-radius: 6px;
    border: 1px solid var(--border);
    background: var(--surface);
    color: var(--fg-muted);
    line-height: 1;
    cursor: pointer;
  }
  .pin-board:hover {
    color: var(--fg);
    border-color: var(--border-strong);
  }
  .pin-board[aria-pressed="true"] {
    color: var(--accent, var(--fg));
    border-color: var(--accent, var(--border-strong));
  }

  /* The attention strip. Fixed-width column, grows downward, capped
     to one panel's width minus its rail (104px + gaps) so it only
     ever covers an opponent's face-down hand row — never a rail.
     pointer-events pass through the gaps so the cards under it stay
     clickable. */
  .strip {
    position: absolute;
    top: 10px;
    /* #2995: clear of the opponent's commander, which sits at the top
       left of their panel (CommandStrip, 42% of a card tall). */
    left: 196px;
    /* ADR 0204 §4: and short of the middle of the board, where an
       opponent across the table now sits. #4537: short of their name
       line, not just their avatar and its hand count (62px left of
       centre): the seated identity is up to 240px wide and centred
       (PlayerIdentity, .identity.seated), so its left edge can be 120px
       left of centre, and the strip ends 8px before that. At 196px +
       74px it covered the first letters of "Practice Bot".
       #8824: never under 240px, though. A tablet's board left it 86px,
       one word a line; there a readable notice wins over the name. */
    width: max(240px, min(512px, calc(50% - 324px)));
    max-height: calc(100% - 20px);
    display: flex;
    flex-direction: column;
    gap: 6px;
    z-index: 40;
    pointer-events: none;
  }
  .strip > :global(*) {
    pointer-events: auto;
    flex: 0 1 auto;
    min-height: 0;
  }
  :global(:root[data-table-layout="row"]) .board[data-opp-count="3"] .strip,
  :global(:root[data-table-layout="focus"]) .board[data-opp-count="3"] .strip {
    /* The second length keeps a message (280px, Game.svelte's .att) on a
       board too narrow for the first, such as a phone on its side. */
    left: min(calc(33.333% + 190px), calc(100% - 288px));
    /* #8824: never under 240px here either; a tablet left it 15px, and
       the opening roll's chips stood outside their panel. */
    width: max(240px, min(512px, calc(33.333% - 252px)));
  }
  /* #4150: a phone has no spare column (the offsets above go to zero or
     negative width under 540px, which hid the docked stack card and left
     its buttons covered by the seats). The strip spans the board between
     two gutters, over the seat panels like a tablet's strip does. */
  @media (max-width: 599px) {
    .strip,
    :global(:root[data-table-layout="row"]) .board[data-opp-count="3"] .strip,
    :global(:root[data-table-layout="focus"]) .board[data-opp-count="3"] .strip {
      left: 8px;
      right: 8px;
      width: auto;
    }
  }

  /* Quadrant templates per opponent count. The bottom row (next +
     self) always gets more vertical real estate than the top row
     because the self panel lives there and needs space for the full-
     size hand fan. */
  .board[data-opp-count="0"] {
    grid-template-columns: 1fr;
    grid-template-rows: 1fr;
    grid-template-areas: "self";
  }
  /* #3028: one opponent sits across the table, and the table is split
     evenly: their board is yours turned 180° and the same size. */
  .board[data-opp-count="1"] {
    grid-template-columns: 1fr;
    grid-template-rows: minmax(0, 1fr) minmax(0, 1fr);
    grid-template-areas:
      "across"
      "self";
  }
  .board[data-opp-count="2"] {
    grid-template-columns: 1fr 1fr;
    grid-template-rows: minmax(0, 0.7fr) minmax(0, 1.3fr);
    /* #956 — with two opponents there is no fourth quadrant to fill,
       so the old "across on top, next beside self" split spent half
       the bottom row on an opponent. A half-width self panel clips
       the hand fan horizontally (--card-h floors at 168px, so the
       cards do not shrink to fit), which is what the reporter hit.
       Both opponents now share the top row and self spans the full
       width below. The quadrant and row layouts seat three players
       the same way, which is intended (the row layout's rows are split
       evenly since #4066; this one keeps the shorter top row). `next` is in the top row so it
       renders flipped — see the markup above. */
    grid-template-areas:
      "next   across"
      "self   self";
  }
  .board[data-opp-count="3"] {
    grid-template-columns: 1fr 1fr;
    grid-template-rows: minmax(0, 0.7fr) minmax(0, 1.3fr);
    /* Turn order runs clockwise around the screen: self (bottom-
       right) → next (bottom-left) → across (top-LEFT, diagonal)
       → across_next (top-right, directly above self). Putting
       "across" top-right instead made the order zig-zag. */
    grid-template-areas:
      "across across_next"
      "next   self";
  }
  /* #8605 (ADR 0250 §7): five and six seats. Your panel keeps half the
     bottom row, as at four seats (#956: a narrower one clips the hand
     fan), so the grid is cut finer than the panels: six columns at five
     seats, twelve at six. The order still runs clockwise round the
     screen from self (bottom-right): at five seats next is bottom-left
     and across … far run along the top; at six (Emperor) across and next
     share the bottom row's left half and across_next … far_next run
     along the top, far_next above you. seatIsFlipped (cardTypes.ts)
     flips the top row. */
  .board[data-opp-count="4"] {
    grid-template-columns: repeat(6, minmax(0, 1fr));
    grid-template-rows: minmax(0, 0.7fr) minmax(0, 1.3fr);
    grid-template-areas:
      "across across across_next across_next far  far"
      "next   next   next        self        self self";
  }
  .board[data-opp-count="5"] {
    grid-template-columns: repeat(12, minmax(0, 1fr));
    grid-template-rows: minmax(0, 0.7fr) minmax(0, 1.3fr);
    grid-template-areas:
      "across_next across_next across_next across_next far  far  far  far  far_next far_next far_next far_next"
      "across      across      across      next        next next self self self     self     self     self";
  }

  /* Row layout (settings.display.tableLayout = "row", the default):
     every opponent sits in the top row in turn order, left to right,
     and the self panel takes the full width below. All opponents
     are `flipped` (hand at the top edge).

     #4066: the table is split evenly, your board the bottom half and
     the opponents the top half, as the one-opponent table (#3032) and
     the focus layout (#2336) already are. It was 0.7fr / 1.3fr, which
     left three opponents a thin strip each; the self panel's hand fan
     and battlefield still fit a half-height row, because --card-h is a
     share of the panel's height with a 168px floor. */
  /* grid-template-rows is restated in both rules rather than
     inherited from the quadrant rules above: they match the same
     element, so editing one silently changed the other. The quadrant
     layout keeps its 0.7 / 1.3 split: its bottom row also holds an
     opponent. */
  :global(:root[data-table-layout="row"]) .board[data-opp-count="2"] {
    grid-template-columns: 1fr 1fr;
    grid-template-rows: minmax(0, 1fr) minmax(0, 1fr);
    grid-template-areas:
      "next across"
      "self self";
  }
  :global(:root[data-table-layout="row"]) .board[data-opp-count="3"] {
    grid-template-columns: 1fr 1fr 1fr;
    grid-template-rows: minmax(0, 1fr) minmax(0, 1fr);
    grid-template-areas:
      "next across across_next"
      "self self   self";
  }
  /* #8605: five and six seats keep one row of opponents in turn order. */
  :global(:root[data-table-layout="row"]) .board[data-opp-count="4"],
  :global(:root[data-table-layout="focus"]) .board[data-opp-count="4"] {
    grid-template-columns: repeat(4, minmax(0, 1fr));
    grid-template-rows: minmax(0, 1fr) minmax(0, 1fr);
    grid-template-areas:
      "next across across_next far"
      "self self   self        self";
  }
  :global(:root[data-table-layout="row"]) .board[data-opp-count="5"],
  :global(:root[data-table-layout="focus"]) .board[data-opp-count="5"] {
    grid-template-columns: repeat(5, minmax(0, 1fr));
    grid-template-rows: minmax(0, 1fr) minmax(0, 1fr);
    grid-template-areas:
      "next across across_next far  far_next"
      "self self   self        self self";
  }

  /* Focus layout (#2336): an even split. Your board is the bottom
     half and the opponents share the top half, each a summary
     (expansionSettingsFor in expansion.ts); you hover or click an
     avatar to see a whole board in the expanded overlay. */
  :global(:root[data-table-layout="focus"]) .board[data-opp-count="1"] {
    grid-template-columns: 1fr;
    grid-template-rows: minmax(0, 1fr) minmax(0, 1fr);
    grid-template-areas:
      "across"
      "self";
  }
  :global(:root[data-table-layout="focus"]) .board[data-opp-count="2"] {
    grid-template-columns: 1fr 1fr;
    grid-template-rows: minmax(0, 1fr) minmax(0, 1fr);
    grid-template-areas:
      "next across"
      "self self";
  }
  :global(:root[data-table-layout="focus"]) .board[data-opp-count="3"] {
    grid-template-columns: 1fr 1fr 1fr;
    grid-template-rows: minmax(0, 1fr) minmax(0, 1fr);
    grid-template-areas:
      "next across across_next"
      "self self   self";
  }

  /* #9950: a team table seats each team together (CR 810.3) in every
     layout: your teammates in the bottom row beside you, the opposing
     team across the top, as the quadrant templates above do. These rules
     outrank the row and focus layouts' (one more attribute). */
  :global(:root[data-table-layout]) .board[data-team-table][data-opp-count="3"] {
    grid-template-columns: 1fr 1fr;
    grid-template-rows: minmax(0, 0.7fr) minmax(0, 1.3fr);
    grid-template-areas:
      "across across_next"
      "next   self";
  }
  :global(:root[data-table-layout]) .board[data-team-table][data-opp-count="5"] {
    grid-template-columns: repeat(12, minmax(0, 1fr));
    grid-template-rows: minmax(0, 0.7fr) minmax(0, 1.3fr);
    grid-template-areas:
      "across_next across_next across_next across_next far  far  far  far  far_next far_next far_next far_next"
      "across      across      across      next        next next self self self     self     self     self";
  }
  /* The team band: a line in the team's colour along the edge each seat
     turns to the table's middle, so a team's seats read as one side. */
  .slot[data-team]::after {
    content: "";
    position: absolute;
    left: 8px;
    right: 8px;
    height: 2px;
    border-radius: 1px;
    background: color-mix(in srgb, var(--team-color) 70%, transparent);
    pointer-events: none;
    z-index: 1;
  }
  .slot[data-team-edge="top"]::after {
    top: 0;
  }
  .slot[data-team-edge="bottom"]::after {
    bottom: 0;
  }
  /* The team plates sit by the table's middle, one each side of it, over
     the seam between each team's seats: the other team's at the foot of
     the top row, yours at the head of the bottom row. */
  .team-plate-cell {
    grid-row: 1;
    grid-column: 1 / -1;
    align-self: end;
    justify-self: center;
    z-index: 3;
    margin-bottom: 3px;
    pointer-events: none;
  }
  .team-plate-cell.mine {
    grid-row: 2;
    align-self: start;
    margin: 3px 0 0;
  }
  .team-plate-cell > :global(*) {
    pointer-events: auto;
  }
  /* #10244: on a phone, your team's plate spans the head of the bottom
     row, where each seat's name starts its rail: the rails start under
     it. */
  @media (max-width: 599px) {
    .board[data-team-table]:not(.spectator) .slot[data-team-edge="top"] :global(.panel > .rail) {
      padding-top: 28px;
    }
    /* A teammate's column on a six-seat table (a quarter of the width) is
       narrower than an opponent's rail and portrait, which ran past its
       edge under the next seat. The rail is no wider than the panel (less
       the column gap), its battlefield column is empty so it needs no
       inset from it, and the portrait fits. */
    .board[data-team-table][data-opp-count="5"]
      .slot[data-team-edge="top"]
      :global(.panel.opponent) {
      --rail-w: min(104px, 100% - 6px);
      --avatar-size-base: 56px;
    }
    .board[data-team-table][data-opp-count="5"]
      .slot[data-team-edge="top"]
      :global(.panel.opponent > .rail) {
      padding-left: 2px;
    }
    /* #10262: a teammate's commander card (CommandStrip, 42% of a card
       tall, at the foot of their narrow battlefield column) hangs over
       their rail's foot: on a six-seat table always, at Two-Headed Giant
       from 360px. The piles end above it rather than under it. */
    .board[data-team-table] .slot[data-team-edge="top"] :global(.panel.opponent > .rail) {
      padding-bottom: calc(var(--card-h) * 0.42 + 8px);
    }
    /* #10262: and two pile tiles across that rail are too narrow for
       their labels, which ran together ("LibraryGrave"). The labels go,
       as they do on a flipped rail and beside the avatar from 600px up;
       each tile's title and aria-label still name it. */
    .board[data-team-table][data-opp-count="5"]
      .slot[data-team-edge="top"]
      :global(.panel.opponent > .rail .pile .label) {
      display: none;
    }
    /* #10261: the top row's rails are short on a phone (about 255px at
       390×844) and the other team's plate is drawn over their foot, where
       the piles are: an opponent's graveyard was under the plate and the
       exile pile below the rail's fold. Here the rail ends above the
       plate, the portrait is smaller, and the three piles are one row of
       small thumbs, as they are beside the avatar from 600px up (their
       labels are already gone on a flipped rail; each tile's title and
       aria-label still name it). */
    .board[data-team-table] .slot[data-team-edge="bottom"] :global(.panel.opponent) {
      --avatar-size-base: 56px;
    }
    .board[data-team-table] .slot[data-team-edge="bottom"] :global(.panel.opponent > .rail) {
      gap: 4px;
      padding-bottom: 22px;
    }
    /* An Emperor seat's line is three lines in that width (the name, the
       role and your range to it), so its portrait is smaller still. */
    .board[data-team-table][data-opp-count="5"]
      .slot[data-team-edge="bottom"]
      :global(.panel.opponent) {
      --avatar-size-base: 48px;
    }
    .board[data-team-table]
      .slot[data-team-edge="bottom"]
      :global(.panel.opponent > .rail > .pile-bar) {
      --thumb-w: 26px;
      --thumb-h: 36px;
      grid-template-columns: repeat(3, minmax(0, 1fr));
      gap: 2px;
    }
  }

  /* Top-row opponents are laid out flipped (hand at the top edge,
     creatures toward the centre) by PlayerPanel's `flipped` prop —
     the same "across the table" reading the old 180° rotation gave,
     with upright text and art. */

  /* Spectator layout: no "around the table" perspective, so every
     seat renders upright and gets equal screen real estate. The grid
     dimensions are chosen by total seat count (set on the .board
     itself via data-seat-count) — 1 = single panel, 2 = stacked, 3-4
     = 2x2. No 180° rotation: the spectator isn't sitting at any one
     seat, so flipping anybody upside-down would just be confusing.

     `grid-template-areas: none` is load-bearing: the quadrant rules
     above key on `.board[data-opp-count="N"]` and set named grid
     areas ("self", "across", …). For spectators, `opponentCount`
     derives to 0, so `[data-opp-count="0"]` matches and drops its
     `grid-template-areas: "self"` onto the same element. Without an
     explicit clear here, the named "self" area leaks in alongside
     the column/row overrides and auto-placement of the spectator
     panels produces a diagonal/quadrant layout instead of a stack. */
  .board.spectator {
    grid-template-columns: 1fr;
    grid-template-rows: 1fr;
    grid-template-areas: none;
  }
  .board.spectator[data-seat-count="2"] {
    grid-template-columns: 1fr;
    grid-template-rows: 1fr 1fr;
  }
  .board.spectator[data-seat-count="3"] {
    grid-template-columns: 1fr 1fr;
    grid-template-rows: 1fr 1fr;
  }
  .board.spectator[data-seat-count="4"] {
    grid-template-columns: 1fr 1fr;
    grid-template-rows: 1fr 1fr;
  }
  .board.spectator[data-seat-count="5"],
  .board.spectator[data-seat-count="6"] {
    grid-template-columns: 1fr 1fr 1fr;
    grid-template-rows: 1fr 1fr;
  }
  /* The short notice after an open choice closes because its card moved, or a
     pick already made for it is gone (#4043, #9500, #9503). Beside the dock,
     and above it where the two would not fit side by side. */
  .closed-notice {
    --beside-dock: calc(100vw - var(--dock-w, 0px) - 2 * var(--dock-inset, 0px));
    position: fixed;
    left: calc(var(--beside-dock) / 2);
    bottom: calc(max(1rem, env(safe-area-inset-bottom)) + 4.25rem);
    transform: translateX(-50%);
    z-index: 900;
    margin: 0;
    width: max-content;
    max-width: min(28rem, calc(var(--beside-dock) - 2rem));
    padding: 0.5rem 0.85rem;
    font-size: 0.8rem;
    color: var(--fg);
    background: var(--surface-raised);
    border: 1px solid var(--border-strong);
    border-radius: var(--radius-lg);
    box-shadow: var(--shadow-lg);
  }
  @media (max-width: 1023px) {
    .closed-notice {
      left: 50%;
      bottom: calc(var(--dock-h, 0px) + var(--dock-inset, 0px) + 0.75rem);
      max-width: min(28rem, calc(100vw - 2rem));
    }
  }
</style>
