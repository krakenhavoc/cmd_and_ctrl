<script lang="ts">
  // ChoicePromptModal opens when the wire's pending_choices queue
  // has an entry addressed to the viewer.
  //
  // ADR 0111 Delivery PR 5: the small kinds are not a modal any more.
  // The yes/no family, pay_unless without picks, coin_call,
  // loop_shortcut, mana_pick, choose_color and a short option_pick /
  // entry_controller are answered INLINE in the action dock
  // (lib/choiceDock.ts): this component still owns the prompt, its
  // state, its answer and its refusal, and opens a dock request for it
  // instead of a backdrop.
  //
  // ADR 0111 Delivery PR 6: and no kind is a modal any more. Every
  // other kind (the scry family, the card grids and search, the order
  // kinds, mode_pick, the type and name pickers, pay_unless with card
  // or tap picks, a long option_pick, damage assignment) is a SHEET that
  // grows up out of the dock (DockSheet), with its confirm in the dock's
  // action bar. This component still owns the state, the answer and the
  // refusal of every kind. Generic counterpart to
  // DiscardPromptModal: that one handles the S13.4 cleanup-specific
  // map where chooser == owner; this one handles the S14+ queue
  // where chooser can differ from the pool owner (Thoughtseize:
  // caster picks from target's revealed hand).
  //
  // The options[] slice on each entry is pre-filtered by the
  // server's per-viewer KnownBy projection — cards the viewer
  // is legally allowed to see arrive face-up; the rest arrive
  // redacted (backs). So this modal just renders options[] as-is.

  import type {
    ActionType,
    CardView,
    DamageAssignmentView,
    DivideShieldEntryView,
    DivideShieldView,
    GameView,
    PendingChoiceView,
    PickOptionView,
    ReplacementOptionView,
  } from "../../protocol";
  import Card from "./Card.svelte";
  import PickName from "./PickName.svelte";
  import ManaCost from "./ManaCost.svelte";
  import { findCardView } from "../../commanderReturn";
  import { answeredOnBoard, listFallback } from "../../boardAnsweredChoice";
  import ModalLayer from "../ModalLayer.svelte";
  import DockRequest from "./DockRequest.svelte";
  import { zoomKey } from "../../touchInspect";
  import DockSheet from "./DockSheet.svelte";
  import { confirmAction, type DockAction } from "../../dock";
  import { onDestroy, untrack } from "svelte";
  import {
    assignedTotal,
    autoAssignHolds,
    autoAssignRecords,
    boardDamageAssign,
    canDealDamage,
    initialShares,
    lethalOf,
    publishBoardDamage,
    sameShares,
    setBlocker,
    setTrample,
    stepBlocker,
    stepTrample,
    toAnswer,
    trampleShort,
    unblockedMixed,
    oneCreatureSplit,
    usualMixed,
    assignAllToPlayer,
    type DamageShares,
  } from "../../damageAssignment";
  import {
    boardChoicePick,
    boardPickEligible,
    publishBoardPick,
    sameSelection,
    selectionLegal,
  } from "../../boardChoicePick";
  import {
    anyPlayerEachBadge,
    anyPlayerEachHeader,
    anyPlayerEachPayers,
    anyPlayerEachPrice,
    anyPlayerEachWarning,
    anyPlayerOfferLine,
    anyPlayerWhose,
    isAnyPlayerEachLeg,
    ballotNote,
    optionOwnerNote,
    choiceRequest,
    inlineRefusal,
    isInlineChoice,
  } from "../../choiceDock";
  import { get } from "svelte/store";
  import { settings, updateSettings } from "../../settings";
  import { rememberedRule, ruleRefusalText, withRule } from "../../autoAnswerPref";
  import {
    REUSE_ORDER_HINT,
    SPLIT_ORDER_HINT,
    canRememberTriggerOrder,
    keepsRowsTogether,
    triggerOrderAnswer,
  } from "../../triggerOrderMemory";
  import {
    isAtFront,
    moveToFront,
    runPosition,
    shouldGroup,
    toggleRun,
    triggerRuns,
    type TriggerRun,
  } from "../../triggerOrderGroups";
  import { withAboutPlayer } from "../../triggerAbout";
  import { doubledRunLabel } from "../../triggerDoubling";
  import {
    rejectionForPrompt,
    rejectionIsOver,
    type ChoiceRejection,
    type ChoiceSubmission,
    type ServerErrorLike,
  } from "../../choiceRejection";
  import { colorButtons, colorPromptAnswerable } from "../../manaPick";
  import { colorPickOptions } from "../../manaSource";
  import ManaSymbolPicker from "./ManaSymbolPicker.svelte";
  import ManaSymbol from "./ManaSymbol.svelte";
  import { payUnlessAnswer, waterbendLimit } from "../../waterbend";
  import {
    branchLabel,
    branchNamesCards,
    branchPicker,
    branchReady,
    branchWhyNot,
    defaultPickerBranch,
  } from "../../payEither";
  import {
    energyShortBy,
    payAmountAnswerable,
    payAmountCanSubmit,
    payAmountClamp,
    payAmountFloor,
    payAmountResource,
    payAmountStart,
  } from "../../payEnergy";
  import { keepListFocus, keepStepFocus } from "../../keepFocus";
  import { L } from "../../labels";
  import {
    searchCreatureNames,
    searchOutsideCards,
    searchWordOptions,
    type DevCardResult,
  } from "../../api";
  import { WORD_MIN_QUERY, wordProblem, wordRule } from "../../wordPrompt";
  import {
    CARD_FACTS_MAX_GENERIC,
    CARD_FACTS_SYMBOLS,
    cardFactsManaCost,
    cardFactsProblem,
    cardFactsSymbolName,
    cardFactsWord,
    type CardFacts,
  } from "../../cardFacts";
  import {
    CREATURE_NAME_MIN_QUERY,
    creatureNameAnswer,
    creatureNameRows,
    plainNameAnswer,
  } from "../../creatureCardName";
  import { searchQuery, searchText } from "../../searchText";
  import {
    COLLECTION_MIN_QUERY,
    canTakeCollection,
    collectionRows,
    allowsRepeatedNames,
    nameAlreadyPicked,
    pickedCount,
    takeCollectionLabel,
    toggleCollectionPick,
    unpickOneCollection,
  } from "../../outsideCollection";
  import {
    canPayCards,
    isPlayerPicks,
    payCardPicksOf,
    payCardsFull,
    payCardsOptions,
    payCardsProgress,
    payCardsReady,
    payCardsVerb,
    togglePayCard,
  } from "../../payCards";
  import { damageSourceCaption, permanentWhoseCaption } from "../../damageSource";
  import {
    freeCastRequest,
    handFreeCastRequest,
    isFreeCastPick,
    isLibraryFreeCastPick,
    isOutsideCastPick,
    outsideCastRequest,
  } from "../../freeCastRequest";
  import { promptTimer, promptTimerText, timerLeftNow } from "../../wallTimers";
  import Icon from "../Icon.svelte";
  import { loneMode } from "../../loneMode";
  import { loneCardSet, loneCardSetNotice, loneCardSetText } from "../../loneCardSet";

  interface Props {
    snap: GameView;
    viewerID: string | null;
    sendAction: (type: ActionType, params?: unknown, player?: string) => void;
    // GameClient.lastError. The board's toast for it sits under this
    // modal's backdrop, so a refusal of this prompt's answer is shown
    // here instead (#624). Optional so a caller with no error feed
    // still mounts the modal.
    lastError?: ServerErrorLike | null;
    // Whether answers reach the table. A "not connected" refusal goes once
    // they do again (#9504).
    live?: boolean;
    // ADR 0111 PR 5: the action dock is on screen (Game.svelte's
    // dockShown). An inline kind is drawn there, so without a dock (the
    // dev replay scrubber's past frame) it is not drawn at all.
    docked?: boolean;
  }

  const {
    snap,
    viewerID,
    sendAction,
    lastError = null,
    live = true,
    docked = true,
  }: Props = $props();

  // First choice addressed to the viewer. Queue ordering: front of
  // list is "what the chooser sees next." One modal at a time; when
  // they resolve this one, the next pops automatically on the
  // snapshot after the server drains the entry.
  const active = $derived.by((): PendingChoiceView | null => {
    if (!viewerID || !snap.pending_choices) return null;
    for (const c of snap.pending_choices) {
      // S20 sub-PR 2: pick_target is answered by clicking the board
      // (Board.svelte drives the targeting store), not by a modal.
      // #1196: the CR 115.7 retarget prompt is answered the same way
      // — click the new target on the board — so it is not a modal
      // either.
      // #1623: the legend rule and choose_protector are board-answered
      // too (Board.svelte drives them through the targeting banner);
      // the one shared list says so, for both sides.
      // #2394: so is a card-set pick over permanents on the battlefield
      // ("untap up to five lands"), unless the player asked for the list.
      if (answeredOnBoard(c, snap, $listFallback)) continue;
      // ADR 0193: a loop proposal is answered in its own dock sheet
      // (LoopProposalSheet), with resolve_loop_proposal.
      if (c.kind === "loop_proposal") continue;
      // #844, CR 903.4f: a colour prompt with no colours on offer is
      // not a choice anybody can answer, and an empty picker modal
      // would block the board. The server stopped queueing one when a
      // "commander's color identity" source has no identity; this is
      // the floor under that.
      if (!colorPromptAnswerable(c)) continue;
      // #2956: a damage assignment that covers lethal for every
      // blocker is assigned for the viewer (DamageAutoAssign.svelte)
      // while "Auto-assign combat damage" is on. The sheet holds back
      // until that answer lands, or asks if it does not.
      if (
        autoAssignHolds(c, viewerID, $settings.gameplay.autoAssignCombatDamage, $autoAssignRecords)
      ) {
        continue;
      }
      // ADR 0166: Word of Command's forced play has its own sheet
      // (ControlledPlaySheet.svelte).
      if (c.kind === "controlled_play") continue;
      // #2947: so has a copy cast during a resolution
      // (ResolutionCastSheet.svelte).
      if (c.kind === "resolution_cast") continue;
      if (c.chooser === viewerID) return c;
    }
    return null;
  });

  const open = $derived(active !== null);
  // S9-09: a timed prompt ("you have ten seconds to search your
  // library") is bounded by a timer on the chooser's seat, which names
  // it. The sheet counts the same seconds down between frames.
  const activeTimer = $derived(
    active && viewerID ? promptTimer(snap.seats, active.chooser, active.id) : null,
  );
  let promptTimerAt = $state(Date.now());
  let promptTimerNow = $state(Date.now());
  $effect(() => {
    void activeTimer;
    const at = Date.now();
    promptTimerAt = at;
    promptTimerNow = at;
  });
  $effect(() => {
    if (!activeTimer?.running) return;
    const tick = setInterval(() => (promptTimerNow = Date.now()), 250);
    return () => clearInterval(tick);
  });
  const promptTimerLeft = $derived(
    activeTimer ? timerLeftNow(activeTimer, promptTimerAt, promptTimerNow) : 0,
  );
  // ADR 0111 PR 5: answered in the action dock, not in this modal.
  const inline = $derived(isInlineChoice(active));

  // Source player (whose hand the picks come from). Used for the
  // modal header copy.
  const fromName = $derived.by(() => {
    if (!active) return "";
    const seat = snap.seats.find((s) => s.id === active.from_player);
    return seat?.name ?? "opponent";
  });

  const isSelfSource = $derived(active && viewerID && active.from_player === viewerID);

  let selected = $state<Set<string>>(new Set());
  // S17 replacement_order: array of effect IDs in the order the
  // chooser has picked. Click a row to append; click again to
  // remove (and subsequent positions compact down). Submit when
  // the array covers every candidate.
  let ordered = $state<string[]>([]);

  // #624: the last answer this modal sent, and the server's refusal of
  // it if one came back. See the effect below the reset.
  let submission: ChoiceSubmission | null = null;
  let rejection = $state<ChoiceRejection | null>(null);
  // ADR 0127 §6: "Remember this answer" — off each time a prompt
  // appears. `rememberRefusal` is the message when the rule cannot be
  // added (a 101st, or the account's settings are full); the answer is
  // then not sent, so the player can untick and answer.
  let remember = $state(false);
  let rememberRefusal = $state<string | null>(null);
  // #3016 (ADR 0018's eighth amendment): "Use this order again" on a
  // keyed trigger_order prompt. Off by default, and on when the batch
  // already has a remembered order (a prompt asked by hand).
  let rememberOrder = $state(false);
  // Reset selection whenever the modal opens fresh (active changes
  // from null → non-null, or the choice ID changes).
  let lastChoiceID: string | null = null;
  $effect(() => {
    // #4134: an undecided search is the same prompt id as the search it
    // becomes once the searcher says yes, but it is a fresh question to
    // the selection: the candidates only arrive then.
    // #4519: and so is the zone question of an and/or search, before the
    // zones are chosen and the candidates of the chosen zones arrive.
    const nextID = active
      ? active.id + (active.search_undecided ? "?" : "") + (active.search_zones_pending ? "#" : "")
      : null;
    if (nextID !== lastChoiceID) {
      // #826: an untap prompt whose ceiling is "all of them" is a board
      // of nothing but "you may choose NOT to untap" permanents, and
      // the default there is to untap — so the player's click should be
      // the deselection. Where a cap binds there is no such default and
      // the picker starts empty rather than pre-filled with a set the
      // player would have to undo.
      const options = active?.options ?? [];
      const preselect =
        active?.kind === "untap_choice" &&
        options.length > 0 &&
        (active.choose_max ?? 0) >= options.length;
      // #3053: a search whose every match fits under the ceiling is the
      // one the engine used to take without asking. It now asks (CR
      // 701.23b — the searcher may find nothing), and the answer nearly
      // every player gives is "take it", so it opens with the matches
      // already taken: Enter takes them, "Find nothing" declines. With
      // more matches than room there is a real choice to make and the
      // picker starts empty.
      const searchPreselect =
        active?.kind === "search_library" &&
        options.length > 0 &&
        options.length <= (active.search_max ?? 1);
      // #2525: a proliferate opens on the engine's suggested pick — the
      // answer a player takes nearly every time — and the player's click
      // is the deviation.
      // ADR 0187 §8: a per-land any-player offer opens the same way, on
      // the chooser's own lands no earlier player chose.
      selected =
        active?.kind === "proliferate" ||
        active?.kind === "entry_choose_permanents" ||
        isAnyPlayerEachLeg(active)
          ? new Set(active?.choose_suggested ?? [])
          : preselect || searchPreselect
            ? new Set(options.map((c) => c.instance_id))
            : new Set();
      // #6689, #7556: an order prompt opens on the game's suggested
      // order, so one click accepts it; the player's clicks are the
      // deviation.
      ordered = suggestedOrder(active);
      rejection = null;
      remember = false;
      rememberRefusal = null;
      rememberOrder = active?.kind === "trigger_order" && active.trigger_order_remembered === true;
      submission = null;
      lastChoiceID = nextID;
      inlineRefusal.set(null);
    }
  });

  // #624: a refused answer leaves the prompt open for another try, and
  // the reason has to be readable while it is open. `submission` is a
  // plain variable, like lastChoiceID, so sending an answer does not
  // re-run the effect below; a new error frame or a new prompt does.
  //
  // The shown rejection is latched rather than derived: lastError
  // clears itself after a few seconds, and a player reading the card's
  // text again should not lose the reason halfway. It clears when they
  // send another answer or the prompt changes, and a "not connected" one
  // when the table is live again.
  $effect(() => {
    const hit = rejectionForPrompt(submission, active?.id ?? null, lastError);
    if (rejectionIsOver(hit ?? rejection, live)) {
      rejection = null;
      inlineRefusal.set(null);
    } else if (hit) {
      rejection = hit;
      // ADR 0111 PR 5 / PR 6: an inline prompt or a sheet shows the
      // refusal in the dock, beside the board, so the strip's toast
      // stands down for it.
      if (docked) inlineRefusal.set(lastError);
    }
  });
  onDestroy(() => inlineRefusal.set(null));

  // answer sends a resolve_choice for the open prompt. Every kind's
  // submit goes through here so a refusal of any of them is shown.
  // A new mode_pick prompt must not arrive holding the last one's
  // picks — two Gala Greeters triggers in a turn are two questions.
  let lastModeID: string | null = null;
  $effect(() => {
    const id = isModePick ? (active?.id ?? null) : null;
    if (id !== lastModeID) {
      lastModeID = id;
      modePicks = [];
    }
  });

  function answer(params: Record<string, unknown>): void {
    if (!active || !viewerID) return;
    submission = { choiceID: active.id, sentAt: Date.now() };
    rejection = null;
    sendAction("resolve_choice", { choice_id: active.id, ...params }, viewerID);
  }

  // S22 search_library — "search your library for ..." (CR 701.23).
  // Shares the card grid and the {choice_id, card_ids} payload with
  // discard / sacrifice; what differs is the floor. Every other
  // card-grid kind demands exactly `count` picks, but a search for a
  // card with a stated quality may find FEWER than it looked for,
  // including none at all (CR 701.23b "you may fail to find"), so
  // search_max is a ceiling and zero is a legal answer — and a
  // separate "Find nothing" button says so (#3053). An unconditional
  // search ("a card", CR 701.23d) must find that many: the server sends
  // search_min then, and there is no such button.
  const isSearch = $derived(active?.kind === "search_library");
  // #6216, CR 608.2g: cast a card from the library during this search
  // (Panglacial Wurm). The prompt stays open; the server takes the card off
  // its candidates.
  function castWhileSearching(instanceID: string) {
    if (!active || !viewerID) return;
    sendAction(
      "cast_spell",
      { instance_id: instanceID, from_zone: "library", search_cast: active.id, auto_tap: true },
      viewerID,
    );
  }
  // S10-17: activate a library card's "Activate only while searching your
  // library" ability (library ninjutsu) during this search, paying its
  // return/shuffle cost with `returnID`. The prompt stays open.
  function activateWhileSearching(cardID: string, abilityIndex: number, returnID: string) {
    if (!active || !viewerID) return;
    sendAction(
      "activate_ability",
      {
        source_card_id: cardID,
        ability_index: abilityIndex,
        search_activate: active.id,
        return_ids: [returnID],
        auto_tap: true,
      },
      viewerID,
    );
  }
  // #4134: "you may search" has an answer beside "Find nothing": not
  // searching at all, which skips the shuffle and the search event. It is
  // only on the table BEFORE the search begins (looking at the list is
  // searching, CR 701.23a), so the server sends search_optional only on the
  // undecided prompt.
  const searchOptional = $derived(isSearch && active?.search_optional === true);
  // #4134: an optional search asks first, with no candidate list.
  const searchUndecided = $derived(isSearch && active?.search_undecided === true);

  // #3998: a search another player owes (Opposition Agent controls them
  // while they search, CR 723.2) is answered here by the controller.
  // Its banner is the searcher's ("Search your library"), so say whose
  // library it is.
  function searchingFor(c: PendingChoiceView, label: string): string {
    if (!c.on_behalf_of || c.on_behalf_of === viewerID) return label;
    const who = snap.seats.find((s) => s.id === c.on_behalf_of)?.name;
    return who ? `${label} (choosing for ${who})` : label;
  }

  // S16.5 copy_target — "you may have this creature enter as a copy
  // of ...". Shares the card grid and the {choice_id, card_ids}
  // payload; like search, its floor is zero, because every printed
  // card in the class says "you may" and declining is a real answer
  // (the permanent enters as its own printed self instead).
  //
  // Nothing on the board changes while this is open: the permanent
  // is still on the stack, and the answer decides what it enters AS.
  const isCopyTarget = $derived(active?.kind === "copy_target");

  // #74 choose_cards — the chained-choice card-set pick: "choose N of
  // these cards", with the card deciding what being chosen means
  // (Sylvan Library: the two you then pay 4 life each to keep).
  // Shares the card grid and the {choice_id, card_ids} payload; what
  // it does NOT share is a fixed count, because its floor and ceiling
  // are sent separately and can differ.
  const isChooseCards = $derived(active?.kind === "choose_cards");
  // ADR 0189: Kozilek, the Broken Reality and Scroll of Fate ask which of
  // your hand cards to manifest. The pick is a choose_cards that says so.
  const isManifestPick = $derived(isChooseCards && active?.choose_destination === "manifest");

  // ADR 0175: a later seat making a simultaneous choice can see what
  // earlier seats chose. This is viewer-filtered protocol data; only
  // resolve IDs against the current public battlefield snapshot, and
  // let Card render any face-down permanent as its redacted back.
  // ADR 0187 §8: one player's leg of a per-land any-player offer. The
  // earlier players' picks ride as badges on the lands, so the faces
  // section below is for the other choose_cards shapes.
  const isEachLeg = $derived(isAnyPlayerEachLeg(active));
  // The viewer's pick, priced: how many are chosen, and how many of those
  // an earlier player already pays for.
  const eachAlreadyPaid = $derived.by(() => {
    if (!isEachLeg || !active) return 0;
    let n = 0;
    for (const id of selected) if (anyPlayerEachPayers(active, id).length > 0) n++;
    return n;
  });
  const earlierChoices = $derived.by(() => {
    if (!isChooseCards || !active || isEachLeg) return [];
    const choices = active.earlier_choices ?? [];
    return choices.map((choice, index) => ({
      key: `${choice.player_id}-${index}`,
      player: snap.seats.find((seat) => seat.id === choice.player_id)?.name ?? "A player",
      cards: choice.card_ids.map(
        (id) => snap.battlefield.cards.find((card) => card.instance_id === id) ?? null,
      ),
    }));
  });

  // #826 untap_choice — CR 502.3's "the active player determines which
  // permanents they control will untap", asked when a cap ("players
  // can't untap more than one land") or an opt-out ("you may choose
  // not to untap this") makes it a real decision. Same payload, same
  // bounds and the same picker as choose_cards; what differs is the
  // sentence, and that the candidates are public permanents rather
  // than somebody's hand.
  const isUntapChoice = $derived(active?.kind === "untap_choice");

  // #1198 entry_reveal_from_hand — CR 614.1c's "as this land enters,
  // you may reveal an Island or Swamp card from your hand. If you
  // don't, it enters tapped." Same payload, same bounds and the same
  // picker; what differs is that the land is NOT on the battlefield
  // yet (the answer decides how it enters) and that revealing costs
  // nothing — the card stays in hand, so the floor of zero is a real
  // bluff rather than a formality.
  const isEntryReveal = $derived(active?.kind === "entry_reveal_from_hand");

  // ADR 0098 — the same entry pause with a card that is SPENT. Mox
  // Diamond's "you may discard a land card instead" (floor zero: showing
  // nothing puts the Mox into its owner's graveyard, so the decline
  // button says so) and Heart of Yavimaya's "sacrifice a Forest instead"
  // (floor = ceiling: not a "may").
  const isEntryDiscard = $derived(active?.kind === "entry_discard_from_hand");
  const isEntrySacrifice = $derived(active?.kind === "entry_sacrifice");
  // ADR 0170 — the same entry pause with permanents that are only NAMED:
  // Phylactery Lich's artifact, Sin's any number of countered permanents.
  // The card's suggested pick is pre-selected.
  const isEntryChoose = $derived(active?.kind === "entry_choose_permanents");
  // ADR 0170 amendment 2026-11-30 — the same entry pause over cards in
  // exile: Ulamog's Despoiler's "you may put two cards your opponents own
  // from exile into their owners' graveyards". None, or exactly two.
  const isEntryExileToGraveyard = $derived(active?.kind === "entry_exile_to_graveyard");
  // ADR 0170 amendment 2026-12-01 — the same entry pause over the chooser's
  // own graveyard: Frankenstein's Monster's "exile X creature cards from
  // your graveyard". Not a "may": exactly X (floor = ceiling).
  const isEntryExileFromGraveyard = $derived(active?.kind === "entry_exile_from_graveyard");
  // S82 GAP12 — the same entry pause over the chooser's own graveyard and
  // hand: Werewhat's "you may exile a creature card from your graveyard or
  // hand". A "may": none or one.
  const isEntryExileFromGraveyardOrHand = $derived(
    active?.kind === "entry_exile_from_graveyard_or_hand",
  );

  // #1214 — the three resolution-time picks (CR 608.2). Same
  // {choice_id, card_ids} payload and the same choose_min / choose_max
  // bounds as choose_cards, so they render through the same grid;
  // what differs is the sentence, because the three questions are not
  // the same question.
  //
  //   reveal_pick       an opponent picks from a set you revealed —
  //                     the cards are not theirs, and the reveal is
  //                     what lets them look at all.
  //   their_permanents  a pick over somebody ELSE's battlefield.
  //                     `from_player` names whose.
  //   own_permanents    "choose N of your own permanents", untargeted
  //                     and made on resolution.
  const isRevealPick = $derived(active?.kind === "reveal_pick");
  const isTheirPermanents = $derived(active?.kind === "their_permanents");
  const isOwnPermanents = $derived(active?.kind === "own_permanents");
  const isPermanentPick = $derived(isTheirPermanents || isOwnPermanents);
  // ADR 0107 §6, CR 609.7a: "a source of your choice". One card, from
  // several zones, so each candidate is captioned with whose it is and
  // where it is (damageSource.ts).
  const isChooseSource = $derived(active?.kind === "choose_source");
  // ADR 0114 §4, CR 701.54a: "choose your Ring-bearer" — one of the
  // chooser's own creatures, untargeted.
  const isRingBearer = $derived(active?.kind === "ring_bearer");
  // #2525, CR 701.34a: "choose any number of permanents and/or players
  // with counters on them". The grid shows the permanents, the seats on
  // offer are chips beside it, and both are picked into the one
  // `selected` set (a seat by its player ID) and sent as card_ids. The
  // engine's suggested pick is pre-selected.
  const isProliferate = $derived(active?.kind === "proliferate");
  const proliferateSeats = $derived.by<{ id: string; name: string }[]>(() => {
    if (!isProliferate || !active) return [];
    return (active.choose_players ?? []).map((id) => ({
      id,
      name: snap.seats.find((s) => s.id === id)?.name ?? "a player",
    }));
  });
  // #2115: the revealed-hand pick with a variant. The same revealed
  // hand and the same `eligible` list as discard_from_hand, plus a
  // floor (`choose_min` 0 is "you may choose": an empty answer is a
  // real one), a destination (exiling is not discarding), and — for
  // Agonizing Remorse — the revealing player's graveyard after the hand.
  const isRevealedVariant = $derived(active?.kind === "revealed_hand_pick");
  const isExilePick = $derived(isRevealedVariant && active?.pick_destination === "exile");
  // ADR 0166: Word of Command looks at the hand (only you see it) and
  // the chosen card stays there, to be played.
  const isKeepPick = $derived(isRevealedVariant && active?.pick_destination === "keep");
  // Which options are the graveyard's, for their caption.
  const graveyardIDs = $derived.by<Set<string>>(() => {
    if (!isRevealedVariant || !active?.pick_from_graveyard) return new Set();
    const seat = snap.seats.find((s) => s.id === active.from_player);
    return new Set((seat?.graveyard?.cards ?? []).map((c) => c.instance_id));
  });
  // The kinds that share the bounded card-set grid.
  const isCardSetPick = $derived(
    isChooseCards ||
      isUntapChoice ||
      isEntryReveal ||
      isEntryDiscard ||
      isEntrySacrifice ||
      isEntryChoose ||
      isEntryExileToGraveyard ||
      isEntryExileFromGraveyard ||
      isEntryExileFromGraveyardOrHand ||
      isRevealPick ||
      isPermanentPick ||
      isChooseSource ||
      isRingBearer ||
      isProliferate,
  );

  // How many cards this prompt accepts, and how few it will settle
  // for. Search and copy are the two that move the floor off the
  // ceiling.
  const pickMax = $derived(
    isSearch
      ? (active?.search_max ?? 1)
      : isCardSetPick || isRevealedVariant
        ? (active?.choose_max ?? active?.count ?? 0)
        : (active?.count ?? 0),
  );
  const pickMin = $derived(
    isSearch
      ? (active?.search_min ?? 0)
      : isCopyTarget
        ? 0
        : isCardSetPick || isRevealedVariant
          ? (active?.choose_min ?? 0)
          : (active?.count ?? 0),
  );
  const canSubmit = $derived(
    selectionLegal(selected.size, pickMin, pickMax) &&
      // "You may put two": a partial answer is refused by the server.
      (!isEntryExileToGraveyard || selected.size === 0 || selected.size === pickMax),
  );

  // #2880: the grid's permanents are picked on the board too. While the
  // sheet is up and some of its options are permanents on the
  // battlefield, the board highlights them and a click there toggles the
  // same `selected` set this grid reads (lib/boardChoicePick.ts). The
  // count and the dock's confirm follow it, and the answer is the one
  // `submit` sends.
  const boardEligible = $derived(
    open && docked && !inline ? boardPickEligible(active, snap) : null,
  );
  // This component's selection, out to the board.
  $effect(() => {
    const c = active;
    const eligible = boardEligible;
    if (!c || !eligible) {
      publishBoardPick(null);
      return;
    }
    publishBoardPick({
      choiceID: c.id,
      eligible,
      selected: new Set(selected),
      min: pickMin,
      max: pickMax,
    });
  });
  // A pick made on the board, back into this selection. `selected` is
  // read untracked: only a change in the store runs this, so a click in
  // the grid is never undone by a store that has not caught up yet.
  $effect(() => {
    const s = $boardChoicePick;
    if (!s || !active || s.choiceID !== active.id) return;
    const mine = untrack(() => selected);
    if (!sameSelection(s.selected, mine)) selected = new Set(s.selected);
  });
  onDestroy(() => publishBoardPick(null));

  // ADR 0116: a revealed-hand pick shows the whole hand, but only the
  // cards the card lets you choose ("a nonland card") can be picked.
  // `eligible` absent means every option. The server refuses any other
  // pick, so this is the courtesy, not the rule.
  const eligibleSet = $derived<Set<string> | null>(
    (active?.kind === "discard_from_hand" || isRevealedVariant) && active?.eligible
      ? new Set(active.eligible)
      : null,
  );
  // #4962: a sideboard pick "with different names" (Turtles Forever's
  // outside half) offers each name once: a second card with a name
  // already picked can't be picked until the first is taken back.
  const distinctCardNames = $derived(isChooseCards && active?.distinct_names === true);
  function isEligible(id: string): boolean {
    if (distinctCardNames && nameAlreadyPicked(optionCards, selected, id)) return false;
    return eligibleSet === null || eligibleSet.has(id);
  }
  // The hint's object: "a nonland card", "2 cards".
  const pickWhat = $derived.by(() => {
    const n = active?.count ?? 0;
    const label = active?.eligible_label;
    if (!label) return `${n} card${n === 1 ? "" : "s"}`;
    if (n === 1) return `${/^[aeiou]/i.test(label) ? "an" : "a"} ${label}`;
    return `${n} of these, each a ${label}`;
  });

  function toggle(id: string): void {
    if (!active) return;
    if (!isEligible(id)) return;
    const next = new Set(selected);
    if (next.has(id)) next.delete(id);
    else if (next.size < pickMax) next.add(id);
    selected = next;
  }

  function submit(): void {
    if (!active || !viewerID) return;
    if (!canSubmit) return;
    // #3270 (CR 608.2g): picking the card for "cast a spell from your hand
    // without paying its mana cost" is the start of the cast. Board opens
    // the cast chain (targets, modes, X) once the snapshot carrying the
    // grant arrives; picking none clears any earlier request.
    if (isFreeCastPick(active)) {
      handFreeCastRequest.set(selected.size > 0 ? (Array.from(selected)[0] ?? null) : null);
    }
    // #2110: the same for a card looked at on top of the library
    // (Aetherworks Marvel). The pick stays in the library with a grant on
    // it, so Board finds it there through freeCastRequest.
    if (isLibraryFreeCastPick(active) && selected.size > 0) {
      freeCastRequest.set(Array.from(selected)[0] ?? null);
    }
    // #3955: the same for a card owned outside the game (Wish's play):
    // Board opens the sideboard tab, where it carries its cast button.
    if (isOutsideCastPick(active) && selected.size > 0) outsideCastRequest.set(true);
    answer({ card_ids: Array.from(selected) });
  }

  // #3053 (CR 701.23b): a search for a card with a stated quality may
  // find nothing even with the match in front of you. Always an empty
  // answer, whatever the grid currently has selected.
  // #4134: "I don't search" — apply:false, which the server does not
  // confuse with the empty card list above.
  function declineSearch(): void {
    if (!active || !viewerID || !searchOptional) return;
    answer({ apply: false });
  }

  // #4134: "I search", on the question an Opposition Agent's table asks
  // before the search starts.
  function beginSearch(): void {
    if (!active || !viewerID || !searchUndecided) return;
    answer({ apply: true });
  }

  // #4519 (CR 701.23): "search your library and/or graveyard" and "search
  // your hand and/or library" ask which zones are searched BEFORE any card
  // is shown, because looking through the library is searching it (CR
  // 701.23a): the library's cards appear, and it is shuffled afterwards,
  // only if the library is chosen. The server withholds the list until
  // then (search_zones_pending).
  const searchZonesPending = $derived(isSearch && active?.search_zones_pending === true);
  const searchOtherZone = $derived(active?.search_other_zone === "hand" ? "hand" : "graveyard");
  // #5408: "search your graveyard, hand, and/or library" offers both other
  // zones, each answered on its own.
  const searchThreeZones = $derived(isSearch && active?.search_other_zone === "graveyard_and_hand");
  // The zones beside the library, as the sheet's prose names them.
  const searchOtherZoneText = $derived(searchThreeZones ? "graveyard or hand" : searchOtherZone);
  // An and/or search whose library is not searched: nothing of it is
  // shown, it is not shuffled, and no search is announced.
  const searchLibrarySkipped = $derived(isSearch && active?.search_library_skipped === true);
  // Any and/or search, asked or answered.
  const searchAsksZones = $derived(isSearch && !!active?.search_other_zone);

  function chooseZones(zones: string[]): void {
    if (!active || !viewerID || !searchZonesPending) return;
    answer({ search_zones: zones });
  }

  function findNothing(): void {
    if (!active || !viewerID || !isSearch || pickMin > 0) return;
    answer({ card_ids: [] });
  }

  // Options come redacted for non-knowers; filter to cards the
  // viewer can identify so we don't render a grid of anonymous
  // backs the viewer can't meaningfully pick from. Unknown
  // options here would mean the server misrouted — the chooser
  // should always be a knower of the revealed cards.
  const optionCards = $derived<CardView[]>(active?.options ?? []);

  // #2964: a search's identical copies (Mountain ×23) are one tile. A
  // pick on the tile takes one copy; the selection still holds each
  // copy's instance_id, so the answer and the count are unchanged.
  // A card with no name stays on its own tile.
  // #3217: the graveyard half of an "and/or graveyard" search. A
  // Command Tower in the library and one in the graveyard are two
  // different tiles — they are not the same pick.
  const searchGraveyardIDs = $derived(new Set(active?.search_graveyard ?? []));
  // #3988: and the hand half of "search that player's graveyard, hand,
  // and library" (Kotose, the Silent Spider).
  const searchHandIDs = $derived(new Set(active?.search_hand ?? []));
  function searchZoneKey(id: string): string {
    if (searchGraveyardIDs.has(id)) return "gy:";
    if (searchHandIDs.has(id)) return "hand:";
    return "lib:";
  }
  function searchZoneCaption(id: string): string {
    if (searchGraveyardIDs.has(id)) return "Graveyard · ";
    if (searchHandIDs.has(id)) return "Hand · ";
    return "";
  }
  const searchGroups = $derived.by<CardView[][]>(() => {
    if (!isSearch) return [];
    const groups = new Map<string, CardView[]>();
    for (const c of optionCards) {
      const zone = searchZoneKey(c.instance_id);
      const key = zone + (c.name || c.instance_id);
      const g = groups.get(key);
      if (g) g.push(c);
      else groups.set(key, [c]);
    }
    return [...groups.values()];
  });
  function groupPicked(group: CardView[]): number {
    return group.filter((c) => selected.has(c.instance_id)).length;
  }
  // Take one more copy of the group while there is room; when full,
  // release one copy of the group instead.
  function toggleGroup(group: CardView[]): void {
    if (!active) return;
    const next = new Set(selected);
    const free = group.find((c) => !next.has(c.instance_id));
    if (free && next.size < pickMax) {
      next.add(free.instance_id);
    } else {
      const taken = group.find((c) => next.has(c.instance_id));
      if (taken) next.delete(taken.instance_id);
    }
    selected = next;
  }

  // S15 mana_pick branch — a color-pick choice from Arcane Signet /
  // Birds of Paradise. `active.color_options` is the server's legal
  // button list, already ordered commander identity first; it renders
  // in that order. Submits via resolve_choice with `{choice_id,
  // color}` (card_ids absent).
  // #6101: a mana_pick_for_player (another seat's Spectral Searchlight
  // chose the viewer) is the same buttons and the same answer.
  const isManaPick = $derived(
    active?.kind === "mana_pick" || active?.kind === "mana_pick_for_player",
  );
  // #742: "N mana of any one color" (Gilded Lotus) is one pick that
  // adds several tokens of the picked colour; the amount can differ
  // per colour (Nyx Lotus's devotion). A colour missing from the map
  // adds one. colorButtons keeps the server's order.
  const colorAmounts = $derived<Record<string, number>>(active?.color_amounts ?? {});
  const buttons = $derived(colorButtons(active?.color_options, colorAmounts));

  // #742 choose_color branch — "choose a color" (CR 105.4), either as
  // a permanent enters (Coldsteel Heart; the answer is remembered) or
  // while a spell resolves (Wash Out). Same buttons and the same
  // `{choice_id, color}` answer as a mana pick; the server routes the
  // two by kind.
  const isColorChoice = $derived(active?.kind === "choose_color");
  // #986: the card declares what it will DO with the colour
  // (`color_purpose`), and the picker says it back. Five identical
  // buttons cannot tell a player whether they are naming the colour
  // their Coldsteel Heart will produce or the colour their Wash Out is
  // about to bounce, and those are opposite answers. The button ORDER
  // is the server's — it ranks the options by the same purpose — so
  // nothing here sorts. The words are lib/choiceDock.ts's now (PR 5).

  function pickColor(color: string): void {
    if (!active || !viewerID) return;
    answer({ color });
  }

  // #6146: "the color or colors of your choice" (color_multi). A press
  // toggles a colour; the dock's Choose sends the set, in the server's
  // WUBRG letters, and is disabled while the set is empty.
  const isColorMulti = $derived(isColorChoice && !!active?.color_multi);
  let colorPicks = $state<string[]>([]);
  let colorPicksFor = $state<string | null>(null);
  $effect(() => {
    const id = active?.id ?? null;
    if (id !== colorPicksFor) {
      colorPicksFor = id;
      colorPicks = [];
    }
  });
  function toggleColor(color: string): void {
    colorPicks = colorPicks.includes(color)
      ? colorPicks.filter((c) => c !== color)
      : [...colorPicks, color];
  }
  function submitColors(): void {
    if (!active || !viewerID || colorPicks.length === 0) return;
    answer({ color: colorPicks.join("") });
  }

  // S26 choose_creature_type branch — "as this permanent enters,
  // choose a creature type" (CR 614.12). The legal set is the whole
  // CR 205.3m vocabulary, so this is a filter box over a scrolling
  // list rather than a button row like the colours: nobody scans 345
  // buttons, and everybody already knows the word they want.
  const isCreatureTypePick = $derived(active?.kind === "choose_creature_type");
  const typeOptions = $derived<string[]>(active?.type_options ?? []);
  let typeFilter = $state("");
  const filteredTypes = $derived.by(() => {
    const q = typeFilter.trim().toLowerCase();
    if (!q) return typeOptions;
    // Prefix matches first — typing "el" should offer Elf before
    // Shapeshifter, even though both contain the letters.
    const starts = typeOptions.filter((t) => t.toLowerCase().startsWith(q));
    const contains = typeOptions.filter(
      (t) => !t.toLowerCase().startsWith(q) && t.toLowerCase().includes(q),
    );
    return [...starts, ...contains];
  });

  function pickCreatureType(creatureType: string): void {
    if (!active || !viewerID) return;
    typeFilter = "";
    answer({ creature_type: creatureType });
  }

  // Enter submits the single best match, so a player who knows their
  // deck can type "sliv" and hit return without reaching for the
  // mouse. Deliberately requires an unambiguous top hit rather than
  // guessing among several: naming the wrong tribe is unrecoverable,
  // since the choice is made once as the permanent enters.
  function onTypeFilterKey(e: KeyboardEvent): void {
    if (e.key !== "Enter" || filteredTypes.length === 0) return;
    e.preventDefault();
    pickCreatureType(filteredTypes[0]);
  }

  // #1210 choose_card_name branch — "as this permanent enters, choose
  // a card name" (CR 614.12): Pithing Needle, Phyrexian Revoker,
  // Sorcerous Spyglass.
  //
  // The one prompt in the engine with NO legal set. CR 201.2 lets a
  // player name any card name at all, so `name_options` is a
  // SUGGESTION list — the names visible in public zones — and the
  // text box is the real answer. That is why this is not a second
  // copy of the creature-type picker despite looking like one: there,
  // typing filters a closed vocabulary and Enter takes the top match;
  // here, Enter submits WHAT WAS TYPED, because a name the list does
  // not have is an ordinary answer and guessing over the player would
  // be the bug.
  const isCardNamePick = $derived(active?.kind === "choose_card_name");
  const nameOptions = $derived<string[]>(active?.name_options ?? []);
  let nameFilter = $state("");
  // #6097: a prompt that asks for a creature card name (Psychic Paper)
  // HAS a vocabulary — the server refuses anything that is not a creature
  // card's name — so it is the other way round from the plain prompt:
  // typing searches the card database (debounced, like the outside-the-
  // game search) and the answer is always a listed name
  // (creatureCardName.ts), never raw text.
  const isCreatureNamePick = $derived(isCardNamePick && active?.creature_card_name === true);
  let creatureNameResults = $state<string[]>([]);
  const filteredNames = $derived.by(() => {
    if (isCreatureNamePick) return creatureNameRows(nameOptions, creatureNameResults, nameFilter);
    const q = searchQuery(nameFilter);
    if (!q) return nameOptions;
    const starts = nameOptions.filter((n) => searchText(n).startsWith(q));
    const contains = nameOptions.filter(
      (n) => !searchText(n).startsWith(q) && searchText(n).includes(q),
    );
    return [...starts, ...contains];
  });
  // What Enter and the dock's button send for the typed text: the text
  // itself on a plain prompt, the listed name it spells on a creature one.
  const typedCardName = $derived(
    isCreatureNamePick
      ? (creatureNameAnswer(nameFilter, filteredNames) ?? "")
      : plainNameAnswer(nameFilter, nameOptions),
  );
  let creatureNameTimer: ReturnType<typeof setTimeout> | null = null;
  let creatureNameInflight: AbortController | null = null;
  $effect(() => {
    const q = nameFilter.trim();
    const choiceID = isCreatureNamePick ? (active?.id ?? "") : "";
    if (creatureNameTimer) clearTimeout(creatureNameTimer);
    if (!choiceID || q.length < CREATURE_NAME_MIN_QUERY) {
      creatureNameResults = [];
      return;
    }
    const gameID = snap.id;
    creatureNameTimer = setTimeout(() => {
      creatureNameInflight?.abort();
      const ctrl = new AbortController();
      creatureNameInflight = ctrl;
      searchCreatureNames(gameID, choiceID, q, ctrl.signal).then((names) => {
        if (!ctrl.signal.aborted) creatureNameResults = names;
      });
    }, 200);
    return () => {
      if (creatureNameTimer) clearTimeout(creatureNameTimer);
    };
  });

  function pickCardName(name: string): void {
    const trimmed = name.trim();
    if (!active || !viewerID || !trimmed) return;
    nameFilter = "";
    answer({ card_name: trimmed });
  }

  function onNameFilterKey(e: KeyboardEvent): void {
    if (e.key !== "Enter") return;
    e.preventDefault();
    pickCardName(typedCardName);
  }

  // S8-35 choose_word branch (#6479) — "choose an artist" (Drawn
  // Together, Aesthetic Consultation) and "choose a word" (Meddling
  // Kids, Tainted Monkey). An artist is a closed vocabulary the server
  // checks, so that picker works like the creature-name one: suggestions,
  // a debounced search, and only listed names are sent. A word is free
  // letters within the card's bounds, checked here before it is sent.
  const isWordPick = $derived(active?.kind === "choose_word");
  // S11-04: "the symbol of your choice" (Greater Morphling) is a set, a
  // closed list searched like the artists.
  const isSetPick = $derived(isWordPick && active?.word_vocabulary === "set");
  const isArtistPick = $derived(isWordPick && (active?.word_vocabulary === "artist" || isSetPick));
  const isCardFactsPick = $derived(isWordPick && active?.word_vocabulary === "card_facts");
  let wordTyped = $state("");
  let artistResults = $state<string[]>([]);
  let lastWordID: string | null = null;
  $effect(() => {
    const id = isWordPick ? (active?.id ?? null) : null;
    if (id !== lastWordID) {
      lastWordID = id;
      wordTyped = "";
      artistResults = [];
    }
  });
  const artistRows = $derived(
    isArtistPick ? creatureNameRows(active?.word_options ?? [], artistResults, wordTyped) : [],
  );
  const wordIssue = $derived(
    isWordPick && !isArtistPick && !isCardFactsPick
      ? wordProblem(wordTyped, active?.word_min, active?.word_max, active?.word_exclude ?? [])
      : undefined,
  );
  // What Enter and the dock's button send: the listed artist the typing
  // spells (or the only one listed), or the typed word once it passes.
  const typedWord = $derived(
    isArtistPick
      ? (creatureNameAnswer(wordTyped, artistRows) ?? "")
      : wordIssue === undefined
        ? wordTyped.trim()
        : "",
  );
  let artistTimer: ReturnType<typeof setTimeout> | null = null;
  let artistInflight: AbortController | null = null;
  $effect(() => {
    const q = wordTyped.trim();
    const choiceID = isArtistPick ? (active?.id ?? "") : "";
    if (artistTimer) clearTimeout(artistTimer);
    if (!choiceID || q.length < WORD_MIN_QUERY) {
      artistResults = [];
      return;
    }
    const gameID = snap.id;
    artistTimer = setTimeout(() => {
      artistInflight?.abort();
      const ctrl = new AbortController();
      artistInflight = ctrl;
      searchWordOptions(gameID, choiceID, q, ctrl.signal).then((options) => {
        if (!ctrl.signal.aborted) artistResults = options;
      });
    }, 200);
    return () => {
      if (artistTimer) clearTimeout(artistTimer);
    };
  });

  function pickWord(word: string): void {
    const trimmed = word.trim();
    if (!active || !viewerID || !trimmed) return;
    wordTyped = "";
    answer({ word: trimmed });
  }

  // S11-15 (#6479, owner answer Q32 (a)): The Fact Checker's "They tell
  // you its mana cost, type line, power, and toughness." A closed answer:
  // mana symbols, a type line from the server's type-line search (the
  // word-options route), and two numbers or none (lib/cardFacts.ts).
  let factsSymbols = $state<string[]>([]);
  let factsGeneric = $state(1);
  let factsTyped = $state("");
  let factsTypeLine = $state("");
  let factsResults = $state<string[]>([]);
  let factsPower = $state("");
  let factsToughness = $state("");
  let factsNoPT = $state(false);
  let lastFactsID: string | null = null;
  $effect(() => {
    const id = isCardFactsPick ? (active?.id ?? null) : null;
    if (id !== lastFactsID) {
      lastFactsID = id;
      factsSymbols = [];
      factsGeneric = 1;
      factsTyped = "";
      factsTypeLine = "";
      factsResults = [];
      factsPower = "";
      factsToughness = "";
      factsNoPT = false;
    }
  });
  function factsNumber(typed: string): number | null {
    const t = String(typed ?? "").trim();
    return t === "" ? null : Number(t);
  }
  const facts = $derived<CardFacts>({
    symbols: factsSymbols,
    typeLine: factsTypeLine,
    power: factsNoPT ? null : factsNumber(factsPower),
    toughness: factsNoPT ? null : factsNumber(factsToughness),
  });
  const factsIssue = $derived.by(() => {
    if (!isCardFactsPick) return undefined;
    if (
      !factsNoPT &&
      (factsNumber(factsPower) === null) !== (factsNumber(factsToughness) === null)
    ) {
      return "Give both a power and a toughness, or tick none.";
    }
    return cardFactsProblem(facts);
  });
  function addFactsGeneric(): void {
    const n = Math.trunc(Number(factsGeneric));
    if (!Number.isFinite(n) || n < 0 || n > CARD_FACTS_MAX_GENERIC) return;
    factsSymbols = [...factsSymbols, String(n)];
  }
  function pickFactsTypeLine(line: string): void {
    factsTypeLine = line;
    factsTyped = "";
    factsResults = [];
  }
  function tellFacts(): void {
    if (!active || !viewerID || factsIssue !== undefined) return;
    answer({ word: cardFactsWord(facts) });
  }
  let factsTimer: ReturnType<typeof setTimeout> | null = null;
  let factsInflight: AbortController | null = null;
  $effect(() => {
    const q = factsTyped.trim();
    const choiceID = isCardFactsPick ? (active?.id ?? "") : "";
    if (factsTimer) clearTimeout(factsTimer);
    if (!choiceID || q.length < WORD_MIN_QUERY) {
      factsResults = [];
      return;
    }
    const gameID = snap.id;
    factsTimer = setTimeout(() => {
      factsInflight?.abort();
      const ctrl = new AbortController();
      factsInflight = ctrl;
      searchWordOptions(gameID, choiceID, q, ctrl.signal).then((options) => {
        if (!ctrl.signal.aborted) factsResults = options;
      });
    }, 200);
    return () => {
      if (factsTimer) clearTimeout(factsTimer);
    };
  });

  function onWordKey(e: KeyboardEvent): void {
    if (e.key !== "Enter") return;
    e.preventDefault();
    pickWord(typedWord);
  }

  // ADR 0198 outside_collection branch — "a card you own from outside
  // the game" for a seat whose deck has no sideboard: any card in the
  // card database the effect accepts. The prompt's suggestions show
  // first; typing searches the database through the server, which
  // filters by the effect, so every row is a legal pick. The answer is
  // the picked cards' names (outsideCollection.ts holds the logic).
  const isCollectionPick = $derived(active?.kind === "outside_collection");
  let collectionQuery = $state("");
  let collectionResults = $state<DevCardResult[]>([]);
  let collectionPicked = $state<string[]>([]);
  let lastCollectionID: string | null = null;
  $effect(() => {
    const id = isCollectionPick ? (active?.id ?? null) : null;
    if (id !== lastCollectionID) {
      lastCollectionID = id;
      collectionQuery = "";
      collectionResults = [];
      collectionPicked = [];
    }
  });
  const collectionMax = $derived(Math.max(active?.choose_max ?? 1, 1));
  const collectionMin = $derived(active?.choose_min ?? 0);
  // #3955: a pick of several cards takes the same name more than once;
  // #4947: one "with different names" takes each name once (a toggle).
  const collectionDistinct = $derived(active?.distinct_names === true);
  const collectionRepeats = $derived(allowsRepeatedNames(collectionMax, collectionDistinct));
  const collectionList = $derived(
    collectionRows(active?.collection_options ?? [], collectionResults, collectionQuery),
  );
  // Debounced, and the in-flight request is aborted by the next one, so
  // a slow early query cannot overwrite a later one's rows (the card
  // spawner's search, for the same reason).
  let collectionTimer: ReturnType<typeof setTimeout> | null = null;
  let collectionInflight: AbortController | null = null;
  $effect(() => {
    const q = collectionQuery.trim();
    const choiceID = isCollectionPick ? (active?.id ?? "") : "";
    if (collectionTimer) clearTimeout(collectionTimer);
    if (!choiceID || q.length < COLLECTION_MIN_QUERY) {
      collectionResults = [];
      return;
    }
    const gameID = snap.id;
    collectionTimer = setTimeout(() => {
      collectionInflight?.abort();
      const ctrl = new AbortController();
      collectionInflight = ctrl;
      searchOutsideCards(gameID, choiceID, q, ctrl.signal).then((rows) => {
        if (!ctrl.signal.aborted) collectionResults = rows;
      });
    }, 200);
    return () => {
      if (collectionTimer) clearTimeout(collectionTimer);
    };
  });

  function toggleCollection(name: string): void {
    collectionPicked = toggleCollectionPick(
      collectionPicked,
      name,
      collectionMax,
      collectionDistinct,
    );
  }

  function takeCollection(): void {
    if (!canTakeCollection(collectionPicked, collectionMin, collectionMax)) return;
    // #3955: a pick that plays what it names (see submit).
    if (isOutsideCastPick(active)) outsideCastRequest.set(true);
    answer({ card_names: collectionPicked });
  }

  // S17 replacement_order branch — CR 616 affected-player-chooses-
  // order prompt. Click a row to append it to the `ordered` array;
  // click a row already in the array to remove it (later rows
  // compact down). Submit with { choice_id, order: [...] }.
  const isReplacementOrder = $derived(active?.kind === "replacement_order");
  // S19 sub-PR 8 trigger_order — CR 603.3b: the same reorder list,
  // fed from trigger_options. Submitted order = resolution order
  // (top of the list resolves first); the server stacks in reverse.
  const isTriggerOrder = $derived(active?.kind === "trigger_order");
  const replacementOptions = $derived<ReplacementOptionView[]>(
    active?.kind === "trigger_order"
      ? // #9448: a team step's triggers share a label; say who each is for.
        (active?.trigger_options ?? []).map((o) =>
          o.about_player
            ? {
                ...o,
                label: withAboutPlayer(o.label || "Triggered ability", o.about_player, snap.seats),
              }
            : o,
        )
      : (active?.replacement_options ?? []),
  );

  function toggleReplacement(id: string): void {
    const idx = ordered.indexOf(id);
    if (idx >= 0) {
      ordered = [...ordered.slice(0, idx), ...ordered.slice(idx + 1)];
    } else {
      ordered = [...ordered, id];
    }
  }

  function submitReplacementOrder(): void {
    if (!active || !viewerID) return;
    if (ordered.length !== replacementOptions.length) return;
    if (isTriggerOrder) {
      answer(triggerOrderAnswer(active, ordered, rememberOrder));
      return;
    }
    answer({ order: ordered });
  }

  // #3016: the toggle shows on a keyed trigger_order, and takes only an
  // order that keeps each card's triggers together.
  const showRememberOrder = $derived(canRememberTriggerOrder(active));
  const orderSplitsRows = $derived(
    showRememberOrder && !keepsRowsTogether(ordered, replacementOptions),
  );

  // Use suggested order (was Auto-order): the game's suggested order (#6689), or, from a server
  // that sends none, the order the server uses for a batch it does not
  // ask about. A skipped batch goes on the stack in the order it was
  // collected, which is the order trigger_options lists, so the first
  // resolves last; the answer is resolution order, so send it reversed.
  // For a batch the engine could not tell was order-independent, the
  // player gets out without placing every row.
  function autoOrderTriggers(): void {
    if (!active || !viewerID) return;
    const suggested = suggestedOrder(active);
    answer({
      order: suggested.length > 0 ? suggested : replacementOptions.map((o) => o.id).reverse(),
    });
  }

  // #7556: the same button on a replacement_order prompt sends the
  // suggestion. It is offered only when there is one: the listed order
  // is nobody's choice there.
  const hasSuggestedReplacementOrder = $derived(
    isReplacementOrder && suggestedOrder(active).length > 0,
  );
  function autoOrderReplacements(): void {
    if (!active || !viewerID || !hasSuggestedReplacementOrder) return;
    answer({ order: suggestedOrder(active) });
  }

  // #6689, #7556: the prompt's suggested order when it names every
  // option once, else nothing (the list then starts empty, as before).
  function suggestedOrder(c: PendingChoiceView | null | undefined): string[] {
    const [options, sug] =
      c?.kind === "trigger_order"
        ? [c.trigger_options ?? [], c.trigger_order_suggested ?? []]
        : c?.kind === "replacement_order"
          ? [c.replacement_options ?? [], c.replacement_order_suggested ?? []]
          : [[], []];
    const ids = options.map((o) => o.id);
    if (sug.length !== ids.length || new Set(sug).size !== sug.length) return [];
    return sug.every((id) => ids.includes(id)) ? [...sug] : [];
  }

  function positionFor(id: string): number {
    return ordered.indexOf(id) + 1; // 1-indexed; 0 = unselected
  }

  // #8084: a long trigger batch with repeats (a wipe under Blood
  // Artists) shows each run of identical triggers as one row with a
  // count, and each row has To front (the whole row) and, on a grouped
  // row, 1 to front. The answer still names every trigger once.
  const groupedTriggers = $derived(
    isTriggerOrder && shouldGroup(replacementOptions, sourceCardName, triggerOwner),
  );
  const triggerRunList = $derived<TriggerRun[]>(
    groupedTriggers ? triggerRuns(ordered, replacementOptions, sourceCardName, triggerOwner) : [],
  );
  // #9447: at a Two-Headed Giant table a team's batch holds both
  // teammates' triggers, ordered together (CR 805.7). Each of the
  // teammate's says so, and the hint says the abilities are the team's.
  const teamTriggerBatch = $derived(
    isTriggerOrder && replacementOptions.some((o) => triggerOwner(o) !== ""),
  );
  // Read against the chooser, not the viewer: a player controlling
  // another (CR 723) answers that player's prompt.
  function triggerOwner(opt: ReplacementOptionView): string {
    const chooser = active?.chooser || viewerID;
    if (!chooser) return "";
    const t = snap.pending_triggers?.find((p) => p.id === opt.id);
    if (!t?.controller || t.controller === chooser) return "";
    return snap.seats.find((p) => p.id === t.controller)?.name || "your teammate";
  }
  function runName(run: TriggerRun): string {
    const label = run.label || "triggered ability";
    return run.source ? `${run.source}: ${label}` : label;
  }

  function sourceCardName(opt: ReplacementOptionView): string {
    if (!opt.source_card_id || !snap.battlefield) return "";
    for (const c of snap.battlefield.cards) {
      if (c.instance_id === opt.source_card_id) return c.name ?? "";
    }
    // S19 dies-triggers: the source has already left for a
    // graveyard / exile by the time an ordering prompt shows.
    const elsewhere = triggerSourceName(opt.source_card_id);
    return elsewhere === "Triggered ability" ? "" : elsewhere;
  }

  // S17 sub-PR 6 optional-replacement branch — "may"
  // prompt. Used by CR 903.9 commander-zone replacement today:
  // commander's owner picks yes (route to command zone) or no
  // (let the event proceed to graveyard/exile/hand/library).
  const isOptionalReplacement = $derived(active?.kind === "optional_replacement");
  // ADR 0115 (CR 903.9a): the commander's owner decides whether it goes
  // from its graveyard or exile to the command zone. Same {apply}
  // payload; answered in the dock (choiceDock.ts).
  const isCommanderReturn = $derived(active?.kind === "commander_return");
  // ADR 0115 PR 5: the commander the question is about, shown in the
  // prompt so the owner sees which card they are deciding on. For the
  // CR 903.9a question it is always shown; for a CR 903.9b replacement
  // (`optional_replacement`, whose Source the server now sets for the
  // battlefield exit) only when the card is a commander, since the same
  // kind also asks about unleash and dredge.
  const commanderCard = $derived.by((): CardView | null => {
    if (!active || !(isCommanderReturn || isOptionalReplacement)) return null;
    const card = findCardView(snap, active.source);
    if (!card || !card.name) return null;
    return isCommanderReturn || card.is_commander === true ? card : null;
  });

  // S19 sub-PR 2 trigger-prompt branch — CR 603.5 "you may" prompt
  // for an optional triggered ability. Same {choice_id, apply}
  // payload as optional-replacement; the server routes to
  // ResolveTriggerPrompt vs ResolveOptionalReplacement by inspecting
  // the choice's kind.
  const isTriggerPrompt = $derived(active?.kind === "trigger_prompt");
  // #4877: the one card a trigger_prompt is about (the server sends it
  // only while it is face up in a public zone), so several prompts from
  // the same source can be told apart.
  const triggerSubject = $derived(isTriggerPrompt && active?.subject?.name ? active.subject : null);

  // S19 sub-PR 6 pay-unless branch — CR 118.12 "unless that player
  // pays {N}" (Rhystic Study, Smothering Tithe, Esper Sentinel).
  // The chooser is the player being taxed, not the card's
  // controller. Same {choice_id, apply} payload; the server routes
  // to ResolvePayUnless by kind. "Pay" spends from the pool and
  // auto-taps untapped sources if the pool is short; a "Pay" the
  // player can't cover degrades to a decline server-side.
  const isPayUnless = $derived(active?.kind === "pay_unless");

  // #1311: a pay-unless whose payment is a WATERBEND cost ("Ward—
  // Waterbend {4}", The Unagi of Kyoshi Island) ships tap_cost: the
  // chooser may tap untapped artifacts and creatures they control,
  // each paying {1} of the generic (CR 701.67a), and pays the rest
  // with mana. The picks ride the "Pay" answer as tap_ids. Optional —
  // tapping none pays it all with mana, as an ordinary ward would.
  let payTaps = $state<string[]>([]);
  let payTapsFor: string | null = null;
  $effect(() => {
    const id = active?.id ?? null;
    if (id !== payTapsFor) {
      payTapsFor = id;
      payTaps = [];
      payCardPicks = [];
      eitherOpen = null;
    }
  });
  // ADR 0108 §5: a pay-unless whose payment discards or sacrifices
  // ("Echo—Discard a card", "Cumulative upkeep—Sacrifice a land")
  // ships pay_cards; the "Pay" answer names exactly `count` of them.
  let payCardPicks = $state<string[]>([]);
  // ADR 0187 §5: an either payment ("sacrifice two lands or take 5
  // damage") draws one button per way to pay. A branch that names cards
  // shows the same picker a plain card payment does, for the one branch
  // that is open: the player's last click, else the first they can pay.
  const payEither = $derived(isPayUnless ? (active?.pay_either ?? null) : null);
  let eitherOpen = $state<number | null>(null);
  const eitherPicker = $derived.by((): number => {
    if (!payEither) return -1;
    const open = eitherOpen !== null ? payEither[eitherOpen] : undefined;
    if (open && branchNamesCards(open)) return eitherOpen as number;
    return defaultPickerBranch(payEither);
  });
  const payCards = $derived(
    isPayUnless
      ? (active?.pay_cards ??
          (payEither && eitherPicker >= 0 ? branchPicker(payEither[eitherPicker]) : null))
      : null,
  );
  const payCardOptions = $derived.by((): CardView[] => {
    if (!payCards) return [];
    return payCardsOptions(
      payCards,
      snap.battlefield?.cards,
      snap.seats?.find((s) => s.id === viewerID),
      snap.seats,
    );
  });
  // #6189: a payment whose picks are players lists the seats it names
  // (an opponent to gain the life, an opponent to create the token).
  const payPlayerOptions = $derived.by((): { id: string; name: string }[] => {
    if (!payCards || !isPlayerPicks(payCards)) return [];
    return payCards.options.map((id) => ({
      id,
      name: snap.seats?.find((s) => s.id === id)?.name ?? "A player",
    }));
  });
  // ADR 0129 §3: the viewer's energy, for an energy payment's Pay (and
  // the pay_amount stepper's ceiling, which the server sends as max).
  const viewerEnergy = $derived(snap.seats?.find((s) => s.id === viewerID)?.energy ?? 0);
  const viewerLife = $derived(snap.seats?.find((s) => s.id === viewerID)?.life ?? 0);
  const payBlocked = $derived(
    // An either payment is answered by a branch's own button, never by
    // a bare "Pay" (answerEither).
    payEither !== null ||
      (payCards !== null && !payCardsReady(payCards, payCardPicks, snap.seats)) ||
      (isPayUnless && energyShortBy(active, viewerEnergy) > 0) ||
      (isPayUnless &&
        ((active?.life_cost ?? 0) > viewerLife || active?.life_cost_unpayable === true)) ||
      // #6189: a payment that names nothing and is not mana says
      // whether it can be made at all (CR 118.3).
      (isPayUnless && active?.pay_state?.payable === false),
  );
  const payTapCost = $derived(isPayUnless ? (active?.tap_cost ?? null) : null);
  const payTapLimit = $derived(payTapCost ? waterbendLimit(payTapCost, undefined) : 0);
  const payTapOptions = $derived.by((): CardView[] => {
    if (!payTapCost) return [];
    const ids = new Set(payTapCost.options?.cards ?? []);
    return snap.battlefield.cards.filter((c) => ids.has(c.instance_id));
  });
  function togglePayTap(id: string): void {
    if (payTaps.includes(id)) {
      payTaps = payTaps.filter((c) => c !== id);
    } else if (payTaps.length < payTapLimit) {
      payTaps = [...payTaps, id];
    }
  }

  // S28 cascade branch — "you may cast it without paying its mana
  // cost". Same {choice_id, apply} payload; the server routes to
  // ResolveMayCast by kind. "Yes" stamps a free-cast permission on
  // the exiled card, which then casts out of exile like any other
  // impulse grant; "No" puts it on the bottom of the library with
  // the rest of the cards cascade turned over.
  //
  // ADR 0099 §7: the server names the rule (may_cast_keyword) and the
  // branches; mayCastCopy words them. Since #4250 the keyword casts ask a
  // resolution_cast instead (ResolutionCastSheet), so what reaches this
  // prompt is the land play of play_or_hand and card-text offers. The
  // offered card is found by may_cast_card.
  const isMayCast = $derived(active?.kind === "may_cast");
  const mayCastCard = $derived(
    active?.may_cast_card
      ? (snap.exile?.cards?.find((c) => c.instance_id === active.may_cast_card) ??
          // #3801: a looked-at top card of the viewer's own library.
          snap.seats
            ?.find((s) => s.id === viewerID)
            ?.library?.cards?.find((c) => c.instance_id === active.may_cast_card))
      : active?.options?.[0],
  );

  // Shockland entry branch — "as this land enters, you may pay 2
  // life. If you don't, it enters tapped." Same {choice_id, apply}
  // payload; the server routes by kind. The permanent is still in
  // hand while this is open, which is the point: the answer decides
  // how it ENTERS, so there is no tapped land on the board to look
  // at yet and the prompt has to say the card's name itself.
  const isEntryPayLife = $derived(active?.kind === "entry_pay_life");

  // ADR 0109 §10 riot — "a +1/+1 counter, or haste?", asked before the
  // permanent enters. The same {choice_id, apply} payload: apply takes
  // the counter. Answered from the keyboard with C and H rather than Y
  // and N, because neither answer is a "no".
  const isEntryRiot = $derived(active?.kind === "entry_riot");

  // ADR 0188 Decision 12 — "which skip takes this extra turn?", CR
  // 616.1. The same {choice_id, apply} payload: apply uses the viewer's
  // own skip (answer 0, recommended). Answered from the keyboard with U
  // and L, the answers' initials; Enter takes the focused first button.
  const isTurnSkipOrder = $derived(active?.kind === "turn_skip_order");

  // #74 confirm — the chained-choice two-way prompt, "do A, or do B."
  // Same {choice_id, apply} payload as the other yes/no kinds; the
  // server routes to ResolveConfirm by kind, and the card supplies
  // the two button labels because "Pay 4 life" / "Put it on top" is
  // the actual question and "Yes" / "No" is not.
  //
  // This is also the prompt that arrives AFTER another prompt —
  // Ponder's "you may shuffle", Sylvan Library's per-card payment —
  // so it is routinely the second modal a player sees without having
  // done anything in between. Nothing extra is needed for that: the
  // queue drains in order and the modal reopens on the next frame.
  const isConfirm = $derived(active?.kind === "confirm");

  // #568 option_pick — "choose one of the following", CR 608.2. The
  // prompt an OPPONENT is asked while somebody else's spell resolves:
  // Torment of Hailfire's three-way question, and the pile a Fact or
  // Fiction chooser takes.
  //
  // A button per branch, answered with the INDEX. Not the card grid
  // below: the answer is which consequence, not which cards, and an
  // option's cards are context rather than the thing being picked.
  // An option whose cards this seat may not see arrives with its
  // label and no cards, which is the redaction pass working and not a
  // missing render — so the button is still live.
  const isOptionPick = $derived(active?.kind === "option_pick");
  const pickOptions = $derived<PickOptionView[]>(active?.pick_options ?? []);
  function answerOptionPick(index: number): void {
    if (!active || !viewerID) return;
    answer({ option_index: index });
  }

  // ADR 0102 entry_controller — "enters under the control of an
  // opponent of your choice" (CR 614.12a). The same seat buttons and
  // the same {option_index} answer as option_pick; what differs is the
  // sentence. The permanent is not on the battlefield yet, and nothing
  // can happen until an opponent is named.
  const isEntryController = $derived(active?.kind === "entry_controller");
  // #2123 entry_read_ahead — read ahead's starting chapter (CR
  // 702.155b). The chapter buttons and the {option_index} answer of
  // option_pick. Answered inline in the dock; this is its sheet.
  const isEntryReadAhead = $derived(active?.kind === "entry_read_ahead");
  // CR 508.4 entry_attack_target — what a creature entering tapped and
  // attacking attacks (Kira Nerys, Firebrand). The defender buttons and
  // the {option_index} answer of option_pick. Answered inline in the
  // dock when the labels are short; this is its sheet.
  const isEntryAttackTarget = $derived(active?.kind === "entry_attack_target");
  // ADR 0170 amendment 2026-12-01 entry_counter_kind — the counter one card
  // exiled by Frankenstein's Monster buys, asked once per card. The option
  // buttons and the {option_index} answer of option_pick; `count` is how
  // many are left, this one included.
  const isEntryCounterKind = $derived(active?.kind === "entry_counter_kind");
  const entryControllerHint = $derived(
    active?.control_purpose === "tribute"
      ? "The opponent you choose decides whether to pay its tribute."
      : active?.control_purpose === "benefit"
        ? "Whoever you choose will control it and get what it does."
        : "Whoever you choose will control it and live with what it does.",
  );

  // #764 mode_pick — CR 603.3c. A modal TRIGGERED ability's bullet,
  // chosen as the ability is put on the stack. A spell and an
  // activated ability need no prompt (the player who announces is
  // the player who chooses); a trigger has nobody to ask, because
  // the engine is what puts it on the stack.
  //
  // Only the bullets that can actually be taken are on the wire —
  // one whose clause has no legal target was dropped server-side —
  // so `mode_indexes` says which ModeSpec index each label is, and
  // that is what the answer sends back.
  const isModePick = $derived(active?.kind === "mode_pick");
  const modeLabels = $derived(active?.mode_options ?? []);
  const modeIndexes = $derived(active?.mode_indexes ?? []);
  // The wire omits a zero `mode_min` (omitempty), so an absent one is a
  // "choose up to" prompt that may be answered with no bullet (#4617,
  // CR 700.2b), not a choose-one.
  const modeMin = $derived(active?.mode_min ?? 0);
  const modeMax = $derived(active?.mode_max ?? 1);
  const modeRepeatable = $derived(active?.mode_repeatable ?? false);
  // #5771, CR 700.2e: an "An opponent chooses one" spell another player
  // is casting. The mode is this viewer's to choose; the spell and its
  // targets stay the caster's. The card is still in the caster's hand,
  // so its name rides the prompt.
  const modeCaster = $derived(
    active?.mode_chosen_for
      ? ((snap.seats ?? []).find((s) => s.id === active?.mode_chosen_for)?.name ?? "An opponent")
      : null,
  );
  const modeSpell = $derived(active?.mode_spell_name || "their spell");
  // ADR 0097 (#1749): every bullet in printed order, the ones this
  // object's ability has already chosen marked used. The used ones
  // ride beside the offer (`mode_used_*`), so they are merged in here
  // by index and rendered disabled — never sent.
  const modeRows = $derived.by(() => {
    const rows: { idx: number; label: string; used: boolean }[] = modeLabels.map((label, i) => ({
      idx: modeIndexes[i] ?? i,
      label,
      used: false,
    }));
    const usedLabels = active?.mode_used_options ?? [];
    (active?.mode_used_indexes ?? []).forEach((idx, i) => {
      rows.push({ idx, label: usedLabels[i] ?? "", used: true });
    });
    return rows.sort((a, b) => a.idx - b.idx);
  });
  const modeUsedNote = $derived(
    active?.mode_not_chosen === "this_turn" ? "already chosen this turn" : "already chosen",
  );
  // The chosen bullets IN THE ORDER CHOSEN — CR 608.2c resolves them
  // in that order, and CR 700.2d lets the same one appear twice.
  let modePicks = $state<number[]>([]);
  const modeSingle = $derived(modeMax === 1 && !modeRepeatable);
  const canConfirmModes = $derived(
    modePicks.length >= modeMin && (modeMax <= 0 || modePicks.length <= modeMax),
  );
  function toggleMode(idx: number): void {
    if (modeSingle) {
      // "Choose up to one": a second click takes the bullet back, so
      // choosing none stays reachable after a pick.
      modePicks = modeMin === 0 && modePicks[0] === idx ? [] : [idx];
      return;
    }
    if (!modeRepeatable && modePicks.includes(idx)) {
      modePicks = modePicks.filter((x) => x !== idx);
      return;
    }
    if (modeMax > 0 && modePicks.length >= modeMax) return;
    modePicks = [...modePicks, idx];
  }
  function modeTimes(idx: number): number {
    return modePicks.filter((x) => x === idx).length;
  }
  function answerModes(): void {
    if (!canConfirmModes) return;
    answer({ modes: modePicks });
  }
  // #6805: a choose-one trigger with one bullet it can take has one
  // answer (CR 700.2), sent as the click would send it (loneMode). Once
  // per prompt: if the server refuses it, the re-opened prompt waits for
  // the player.
  const autoModeAnswered = new Set<string>();
  $effect(() => {
    const idx = loneMode(active);
    if (idx === null || !active || autoModeAnswered.has(active.id)) return;
    autoModeAnswered.add(active.id);
    answer({ modes: [idx] });
  });
  // #9902: a discard, sacrifice or "choose a permanent" with one legal
  // set (the only card in hand, an edict with one creature) is answered
  // with it, as the click would answer it (loneCardSet), and the dock
  // names what went. Once per prompt, and only while answers reach the
  // table: if the server refuses it, the re-opened prompt waits for the
  // player.
  const autoSetAnswered = new Set<string>();
  $effect(() => {
    if (!live || !active || autoSetAnswered.has(active.id)) return;
    const ids = loneCardSet(active, snap, viewerID);
    if (!ids) return;
    autoSetAnswered.add(active.id);
    loneCardSetNotice.set({ id: active.id, text: loneCardSetText(active, ids) });
    answer({ card_ids: ids });
  });

  // #804 loop_shortcut — CR 732. The loop breaker has fired and this
  // viewer controls the ability that is repeating, so they get the
  // question paper asks: how many more times? A number, not a yes/no,
  // because that is what CR 732 lets a player propose — and 0 is a
  // real answer ("stop here"), which leaves the table paused exactly
  // where the breaker put it, banner and all.
  const isLoopShortcut = $derived(active?.kind === "loop_shortcut");
  const loopMax = $derived(active?.loop_max_iterations ?? 1000);
  let loopIterations = $state(10);
  // Re-seed the field whenever a shortcut prompt opens, so a second
  // ask does not arrive holding the first ask's number.
  let lastLoopID: string | null = null;
  $effect(() => {
    if (!isLoopShortcut || !active) {
      lastLoopID = null;
      return;
    }
    if (active.id === lastLoopID) return;
    lastLoopID = active.id;
    loopIterations = 10;
  });
  const loopAnswerable = $derived(
    Number.isFinite(loopIterations) && loopIterations >= 0 && loopIterations <= loopMax,
  );

  // ADR 0129 §3 pay_amount (owner decision 3): "you may pay any amount
  // of {E}". A stepper from the smallest payment to the seat's energy,
  // opening on the card's own threshold; Pay sends it and the decline
  // sends 0.
  const isPayAmount = $derived(active?.kind === "pay_amount");
  const payAmountView = $derived(isPayAmount ? (active?.pay_amount ?? null) : null);
  let payAmountValue = $state(0);
  let lastPayAmountID: string | null = null;
  $effect(() => {
    if (!isPayAmount || !active || !payAmountView) {
      lastPayAmountID = null;
      return;
    }
    if (active.id === lastPayAmountID) return;
    lastPayAmountID = active.id;
    payAmountValue = payAmountStart(payAmountView);
  });
  const payAmountOK = $derived(
    payAmountView !== null && payAmountAnswerable(payAmountView, payAmountValue),
  );
  // #1941: what the stepper counts — energy, life, or a number that is
  // not paid — for its labels.
  const payAmountUnit = $derived(payAmountView ? payAmountResource(payAmountView) : "energy");
  const payAmountLess = $derived(
    payAmountUnit === "none" ? "One less" : `One less ${payAmountUnit}`,
  );
  const payAmountMore = $derived(
    payAmountUnit === "none" ? "One more" : `One more ${payAmountUnit}`,
  );
  const payAmountField = $derived(
    payAmountUnit === "none" ? "Number" : `Amount of ${payAmountUnit}`,
  );
  function stepPayAmount(delta: number): void {
    if (!payAmountView) return;
    payAmountValue = payAmountClamp(payAmountView, payAmountValue + delta);
  }
  function submitPayAmount(amount: number): void {
    if (!active || !viewerID || !payAmountView) return;
    if (!payAmountAnswerable(payAmountView, amount)) return;
    answer({ amount });
  }

  function submitLoopShortcut(iterations: number): void {
    if (!active || !viewerID) return;
    if (iterations < 0 || iterations > loopMax) return;
    answer({ iterations });
  }

  // #744 coin_call — one heads/tails answer covers the number of coins
  // in this instruction. A stop button is shown only for effects such
  // as Fiery Gambit that explicitly allow ending a winning chain.
  const isCoinCall = $derived(active?.kind === "coin_call");
  const coinAllowStop = $derived(active?.allow_stop === true);

  function answerCoin(call: "heads" | "tails" | "stop"): void {
    answer({ call });
  }

  // S21 sacrifice_choice branch — "each player sacrifices a creature
  // of their choice" (Grave Pact, Fleshbag Marauder). Reuses the
  // generic card grid and its {choice_id, card_ids} payload; only the
  // copy differs, because the default grid describes a discard from a
  // hand and this is a sacrifice from the battlefield.
  //
  // There is no cancel. A sacrifice cost of this kind isn't optional,
  // and the server has already filtered the options to permanents the
  // chooser controls — a player with none was never prompted.
  const isSacrifice = $derived(active?.kind === "sacrifice_choice");

  // S21 scry branch — CR 701.22. Every looked-at card goes somewhere:
  // back on top (in an order the player controls) or to the bottom.
  // Default is "keep everything, in the order shown", so the common
  // case — bottom the one bad card, or accept the top — is one click
  // or none.
  //
  // Answered with {bottom, top_order}; top_order is TOP-FIRST, so its
  // first entry is the next card drawn.
  const isScry = $derived(active?.kind === "scry");

  // S22 surveil branch — CR 701.25. Structurally identical to scry:
  // same prompt, same two lanes, same ordering control. The only
  // difference is where the cards that leave the top go, so this
  // shares every line of the scry branch and swaps the destination
  // in the copy and in the submitted payload key.
  //
  // The distinction is worth the copy: a card put on the bottom of a
  // library is gone, and a card put in a graveyard is a resource. A
  // dialog that said "to bottom" on a surveil would be offering the
  // wrong move.
  const isSurveil = $derived(active?.kind === "surveil");

  // S22 "look at the top N cards of your library, then put them back
  // in any order" — Ponder, Sensei's Divining Top. The family's third
  // member and the one with NO away lane: every card goes back on
  // top, so the away column and its buttons are hidden entirely and
  // the answer is a pure reorder.
  // #996 / ADR 0088: "put these cards on top of / on the bottom of
  // the library in any order". The family's fourth member, and the
  // one whose lanes come off the prompt: `placement` says whether the
  // answer is a reorder on top (Brainstorm's put-back), a reorder of a
  // pile going UNDER the library ("the rest on the bottom in any
  // order"), or scry's two lanes without the keyword (Aetherspouts'
  // "top or bottom").
  const isPutInLibrary = $derived(active?.kind === "put_in_library");
  const placement = $derived(isPutInLibrary ? (active?.placement ?? "top") : null);

  // #5458: "then reorder your graveyard as you choose" (Fossil Find).
  // The same reorder-only dialog over the chooser's graveyard, which is
  // public: the topmost card listed first is the top of the pile.
  const isGraveyardOrder = $derived(active?.kind === "graveyard_order");

  // #5537: "redistribute any number of players' life totals" (Reverse the
  // Sands). One row per player in seat order; each picks whose life total
  // that player gets. The picks always stay a permutation: giving a row a
  // total another row holds hands that row this one's old pick, so the
  // answer can never name a total twice. It starts with everyone keeping
  // their own, which is the same as choosing nobody.
  const isRedistributeLife = $derived(active?.kind === "redistribute_life");
  const redistPlayers = $derived(isRedistributeLife ? (active?.choose_players ?? []) : []);
  let redistFrom = $state<string[]>([]);
  let redistFor: string | null = null;
  $effect(() => {
    const id = isRedistributeLife ? (active?.id ?? null) : null;
    if (id !== redistFor) {
      redistFor = id;
      redistFrom = [...redistPlayers];
    }
  });
  function redistSeat(id: string): { name: string; life: number } {
    const seat = snap.seats.find((s) => s.id === id);
    return { name: seat?.name ?? "a player", life: seat?.life ?? 0 };
  }
  function redistPick(row: number, from: string): void {
    const next = [...redistFrom];
    const other = next.indexOf(from);
    if (other < 0 || other === row) return;
    next[other] = next[row];
    next[row] = from;
    redistFrom = next;
  }
  // #9982: the suggestion's tooltip names whose total it takes. The
  // server picks the highest total an OPPONENT holds (never a teammate's
  // at an Emperor table, CR 809.7), so the tooltip says so.
  const redistSuggestTitle = $derived.by((): string | undefined => {
    const s = active?.choose_suggested ?? [];
    const row = redistPlayers.findIndex((id, i) => id === viewerID && s[i] && s[i] !== id);
    if (row < 0) return undefined;
    const from = redistSeat(s[row]);
    return `Take ${from.name}'s ${from.life}, the highest total an opponent has`;
  });
  function redistSuggest(): void {
    const s = active?.choose_suggested ?? [];
    if (s.length === redistPlayers.length) redistFrom = [...s];
  }
  function submitRedistribute(): void {
    if (redistFrom.length !== redistPlayers.length) return;
    answer({ life_from: redistFrom });
  }

  const isReorderOnly = $derived(
    active?.kind === "look_at_top" || isGraveyardOrder || (isPutInLibrary && placement === "top"),
  );

  // Everything goes under the library: the top lane is hidden and the
  // bottom lane is the whole answer.
  const isBottomOnly = $derived(isPutInLibrary && placement === "bottom");

  // The shared branch. Everything below keys off this; the flags
  // above only pick the wording, the lanes and the payload.
  const isLookAtTop = $derived(isScry || isSurveil || isReorderOnly || isPutInLibrary);

  // The lane the cards leaving the top go to, as the card prints it.
  // Unused when there is no away lane.
  const awayLabel = $derived(isSurveil ? "graveyard" : "bottom");

  // #1298: the put_in_library top lane's refinements. `topCount` is
  // EXACTLY how many cards stay on top (Cream of the Crop: one), and
  // Done waits for it; `topDepth` is where that lane lands (Temporal
  // Cleansing: second from the top), which only changes its name.
  const topCount = $derived(isPutInLibrary ? (active?.top_count ?? 0) : 0);
  const topDepth = $derived(isPutInLibrary ? (active?.top_depth ?? 0) : 0);
  const topLaneLabel = $derived(topDepth > 1 ? `${ordinal(topDepth)} from the top` : "On top");

  // Whose library the cards go back to, for the hint's wording: Jace's
  // +2 and Portent order ANOTHER player's library, so "your next draw"
  // would be wrong there.
  const ownLibrary = $derived(
    (active?.options ?? []).every((c) => !c.owner || !viewerID || c.owner === viewerID),
  );
  const nextDraw = $derived(ownLibrary ? "your next draw" : "that player's next draw");

  function ordinal(n: number): string {
    const words = ["", "", "Second", "Third", "Fourth", "Fifth", "Sixth", "Seventh"];
    return words[n] ?? `#${n}`;
  }

  let scryTop = $state<string[]>([]);
  let scryBottom = $state<string[]>([]);

  // An exact top count holds Done until the top lane has that many.
  const canSubmitLookAtTop = $derived(topCount === 0 || scryTop.length === topCount);

  // Seed the default whenever a scry / surveil prompt opens:
  // everything stays on top, in the order the server listed it (which
  // is current library order) — or, with an exact top count, the first
  // that many stay and the rest start on the bottom, so the seed is
  // already an answer the server accepts.
  let lastScryID: string | null = null;
  $effect(() => {
    if (!isLookAtTop || !active) {
      lastScryID = null;
      return;
    }
    if (active.id === lastScryID) return;
    lastScryID = active.id;
    const all = (active.options ?? []).map((c) => c.instance_id);
    const keep = isBottomOnly ? 0 : topCount > 0 ? topCount : all.length;
    scryTop = all.slice(0, keep);
    scryBottom = all.slice(keep);
  });
  // S9-13: a card cast while scrying (scrycast) leaves the same prompt's
  // options; drop it from both lanes, keeping the player's placements.
  $effect(() => {
    if (!isLookAtTop || !active) return;
    const live = new Set((active.options ?? []).map((c) => c.instance_id));
    if (scryTop.some((id) => !live.has(id))) scryTop = scryTop.filter((id) => live.has(id));
    if (scryBottom.some((id) => !live.has(id)))
      scryBottom = scryBottom.filter((id) => live.has(id));
  });
  // S9-13, CR 608.2g: cast a card the player sees while scrying for its
  // scrycast cost (Biting Remark). The prompt stays open without it.
  function castWhileScrying(instanceID: string) {
    if (!active || !viewerID) return;
    sendAction(
      "cast_spell",
      { instance_id: instanceID, from_zone: "library", scry_cast: active.id, auto_tap: true },
      viewerID,
    );
  }

  function scryToBottom(id: string): void {
    scryTop = scryTop.filter((x) => x !== id);
    if (!scryBottom.includes(id)) scryBottom = [...scryBottom, id];
  }

  function scryToTop(id: string): void {
    scryBottom = scryBottom.filter((x) => x !== id);
    if (!scryTop.includes(id)) scryTop = [...scryTop, id];
  }

  // Move a kept card one place closer to the top. The only ordering
  // control needed: scry N is 1 or 2 on every printed card, so "swap
  // these two" is the whole requirement, and this generalises to 3.
  function scryMoveUp(id: string): void {
    const i = scryTop.indexOf(id);
    if (i <= 0) return;
    const next = [...scryTop];
    [next[i - 1], next[i]] = [next[i], next[i - 1]];
    scryTop = next;
  }

  // The same control on the bottom lane. CR 701.22a puts a scry's
  // bottom cards there "in any order" too, and ADR 0088's "the rest on
  // the bottom in any order" is nothing BUT this lane. The list is
  // top-first: the last entry is the bottom card of the library.
  function scryBottomMoveUp(id: string): void {
    const i = scryBottom.indexOf(id);
    if (i <= 0) return;
    const next = [...scryBottom];
    [next[i - 1], next[i]] = [next[i], next[i - 1]];
    scryBottom = next;
  }

  function optionCard(id: string): CardView | undefined {
    return (active?.options ?? []).find((o) => o.instance_id === id);
  }
  function scryCardName(id: string): string {
    return optionCard(id)?.name || "card";
  }

  // Each member of the family answers on its own destination key.
  // The server routes on the prompt's kind rather than on the keys,
  // so a wrong key is a rejection rather than a silent miscarriage —
  // but send the right one anyway: it is what the resolver reads.
  function submitScry(): void {
    if (!active || !viewerID) return;
    const total = (active.options ?? []).length;
    if (scryTop.length + scryBottom.length !== total) return;
    if (!canSubmitLookAtTop) return;
    // put_in_library sends both lanes whatever its placement; the one
    // the placement does not open is empty, which the server accepts.
    const away = isPutInLibrary
      ? { bottom: scryBottom }
      : isReorderOnly
        ? {}
        : isSurveil
          ? { graveyard: scryBottom }
          : { bottom: scryBottom };
    answer({ ...away, top_order: scryTop });
  }

  // S19 follow-up: the server flags optional triggers whose effect
  // has no legal target (Reclamation Sage with no opponent artifact,
  // Eternal Witness with an empty graveyard). Until the S20 target
  // picker lands, the auto-targeter silently no-ops in that case —
  // which reads as a bug. Warn the chooser and relabel "Yes". (The
  // warning and a doubled trigger's note are lib/choiceDock.ts's now.)

  // Y / N answer the yes-no prompts (optional replacement, may-
  // trigger, pay-unless) from the keyboard; each dock button shows its
  // key in a cap (the sheet's footer, for pay_unless with picks).
  // Ignored while typing in a field.
  const isYesNo = $derived(
    isOptionalReplacement ||
      isCommanderReturn ||
      isTriggerPrompt ||
      isPayUnless ||
      isEntryPayLife ||
      isMayCast ||
      isConfirm,
  );
  function handleKey(e: KeyboardEvent): void {
    if (!open) return;
    const t = e.target as HTMLElement | null;
    if (t && (t.tagName === "INPUT" || t.tagName === "TEXTAREA" || t.isContentEditable)) return;
    if (isCoinCall) {
      if (e.key === "h" || e.key === "H") {
        e.preventDefault();
        answerCoin("heads");
      } else if (e.key === "t" || e.key === "T") {
        e.preventDefault();
        answerCoin("tails");
      } else if (coinAllowStop && (e.key === "s" || e.key === "S")) {
        e.preventDefault();
        answerCoin("stop");
      }
      return;
    }
    if (isEntryRiot) {
      if (e.key === "c" || e.key === "C") {
        e.preventDefault();
        answerOptional(true);
      } else if (e.key === "h" || e.key === "H") {
        e.preventDefault();
        answerOptional(false);
      }
      return;
    }
    if (isTurnSkipOrder) {
      if (e.key === "u" || e.key === "U") {
        e.preventDefault();
        answerOptional(true);
      } else if (e.key === "l" || e.key === "L") {
        e.preventDefault();
        answerOptional(false);
      }
      return;
    }
    if (!isYesNo) return;
    if (e.key === "y" || e.key === "Y") {
      e.preventDefault();
      answerOptional(true);
    } else if (e.key === "n" || e.key === "N") {
      e.preventDefault();
      answerOptional(false);
    }
  }

  // rememberAnswer sets the standing answer the pressed button implies
  // (ADR 0127 §6): Yes / Pay is Always, No / Don't pay is Never. A
  // "Pay with life" answer sets none: an automatic answer pays mana
  // only. Returns false when the rule was refused, and says why.
  function rememberAnswer(apply: boolean, phyrexianLife: number): boolean {
    if (!remember || !active || phyrexianLife > 0) return true;
    const rule = rememberedRule(active, apply);
    if (!rule) return true;
    const current = get(settings);
    const next = withRule(current.gameplay.autoAnswers, rule, current);
    if (typeof next === "string") {
      rememberRefusal = ruleRefusalText(next);
      return false;
    }
    updateSettings("gameplay", "autoAnswers", next);
    return true;
  }

  // answerEither presses one branch of an either payment (ADR 0187 §5).
  // A branch that names cards first opens its picker; once the picks add
  // up, pressing it again answers { apply: true, pay_option, card_ids },
  // and a branch that names nothing answers { apply: true, pay_option }
  // at once.
  function answerEither(option: number): void {
    if (!active || !viewerID || !payEither) return;
    const b = payEither[option];
    if (!b) return;
    if (branchNamesCards(b) && eitherPicker !== option) {
      eitherOpen = option;
      payCardPicks = [];
      return;
    }
    if (!branchReady(b, payCardPicks)) return;
    answer(payUnlessAnswer(active, true, [], branchNamesCards(b) ? payCardPicks : [], 0, option));
  }

  function answerOptional(apply: boolean, phyrexianLife = 0): void {
    if (!active || !viewerID) return;
    if (!rememberAnswer(apply, phyrexianLife)) return;
    // #1311: a waterbend pay-unless names its taps beside the apply.
    if (isPayUnless) {
      // ADR 0108 §5: a discard or sacrifice payment is not a "Pay"
      // until the picks add up to the count.
      if (apply && payBlocked) return;
      // ADR 0131 §2: and the symbols paid with 2 life each, when the
      // player chose "Pay with N life".
      answer(payUnlessAnswer(active, apply, payTaps, payCardPicks, phyrexianLife));
      return;
    }
    // No may_cast opens a cast any more: every keyword cast is a
    // resolution_cast, cast from its own sheet inside the resolution
    // (#4243, #4250). What is left is a land play and card-text offers.
    answer({ apply });
  }

  // ADR 0111 PR 5: the open prompt as a dock request, when it is one of
  // the inline kinds. The dock draws it; this component keeps the
  // answer and its refusal.
  const inlineBaseBody = $derived(
    isManaPick
      ? manaBody
      : isColorChoice
        ? colorBody
        : isLoopShortcut
          ? loopBody
          : isPayAmount
            ? payAmountBody
            : commanderCard
              ? commanderBody
              : triggerSubject
                ? subjectBody
                : undefined,
  );
  const inlineRequest = $derived(
    active && inline
      ? choiceRequest(
          active,
          {
            sourceName: triggerSourceName(active.source),
            mayCastCardName: mayCastCard?.name || undefined,
            loopIterations,
            loopAnswerable,
            energy: viewerEnergy,
            payAmount: payAmountValue,
            payAmountAnswerable: payAmountOK,
            colorPicks,
            life: snap.seats?.find((s) => s.id === viewerID)?.life,
            seats: snap.seats,
            // S11-15: a guess shown to a chooser who chooses the outcome
            // sits above the prompt's own body.
            body: active.guess_shown ? guessBody : inlineBaseBody,
            rejection: rememberRefusal ?? rejection?.message ?? null,
            remember: {
              on: remember,
              onToggle: () => {
                remember = !remember;
                rememberRefusal = null;
              },
            },
          },
          {
            onAnswer: answerOptional,
            onCoin: answerCoin,
            onOption: answerOptionPick,
            onLoop: submitLoopShortcut,
            onAmount: submitPayAmount,
            onColors: submitColors,
          },
        )
      : null,
  );

  // sourceCardName resolves the source-card display name for a
  // trigger prompt. Walks battlefield + every seated player's
  // graveyard + the shared exile zone — LTB triggers prompt after
  // the source has already moved off the battlefield, so the
  // lookup has to span destination zones. Falls back to a generic
  // string when the card isn't visible to the viewer (redacted
  // CardView entries arrive with empty names).
  // ADR 0098: the name of the card whose entry an entry prompt is
  // pausing. It is not on the battlefield yet — it is on the stack (a
  // spell resolving), in a hand, a library, a graveyard or exile — so
  // triggerSourceName's search does not reach it. Falls back to "it".
  function enteringCardName(sourceID?: string): string {
    if (!sourceID) return "it";
    const seek = (cards: CardView[] | undefined) =>
      cards?.find((c) => c.instance_id === sourceID && c.name)?.name;
    const zones: (CardView[] | undefined)[] = [
      snap.stack?.cards,
      snap.battlefield?.cards,
      snap.exile?.cards,
    ];
    for (const p of snap.seats ?? []) {
      zones.push(p.hand?.cards, p.graveyard?.cards);
    }
    for (const z of zones) {
      const name = seek(z);
      if (name) return name;
    }
    return "it";
  }

  function triggerSourceName(sourceID?: string): string {
    if (!sourceID) return "Triggered ability";
    const seek = (cards: CardView[] | undefined) => {
      if (!cards) return undefined;
      for (const c of cards) {
        if (c.instance_id === sourceID && c.name) return c.name;
      }
      return undefined;
    };
    const fromBF = seek(snap.battlefield?.cards);
    if (fromBF) return fromBF;
    // #8889: a spell asking as it resolves (Expel the Interlopers).
    const fromStack = seek(snap.stack?.cards);
    if (fromStack) return fromStack;
    const fromExile = seek(snap.exile?.cards);
    if (fromExile) return fromExile;
    for (const p of snap.seats ?? []) {
      const fromGY = seek(p.graveyard?.cards);
      if (fromGY) return fromGY;
      // Eminence and Oloro trigger from the command zone.
      const fromCommand = seek(p.command?.cards);
      if (fromCommand) return fromCommand;
    }
    return "Triggered ability";
  }

  // S18 damage_assignment branch — CR 510.1c multi-blocker combat
  // damage prompt. The attacker's controller assigns damage per
  // blocker (the up/down buttons only arrange the rows). Server
  // validates total = attacker_power, and trample overflow only if
  // AllowTrample and every blocker has lethal (CR 702.19b). Since
  // #2692 any other split is legal: CR 510.1c has no order.
  const isDamageAssignment = $derived(active?.kind === "damage_assignment");
  const damageFrame = $derived<DamageAssignmentView | null>(active?.damage_assignment ?? null);

  // #2956 (ADR 0147): the split in progress, opened on the server's
  // suggested split (lethal to each blocker, trample's leftover on the
  // player). The board's steppers (DamageStepper on each blocker) and
  // this sheet share it through lib/damageAssignment.ts's store.
  let damageShares = $state<DamageShares>({ amounts: {}, trample: 0 });

  // Reset assignment state when the prompt's identity changes — the
  // same untracked last-id pattern as the selected/ordered reset above.
  let lastDamageChoiceID: string | null = null;
  $effect(() => {
    const nextID = active?.id ?? null;
    if (nextID === lastDamageChoiceID) return;
    lastDamageChoiceID = nextID;
    if (!damageFrame) return;
    damageShares = initialShares(damageFrame);
  });

  const assignedDamage = $derived(assignedTotal(damageShares));
  const damageShortOfLethal = $derived(damageFrame ? trampleShort(damageFrame, damageShares) : []);
  const canSubmitAssignment = $derived(
    damageFrame !== null && canDealDamage(damageFrame, damageShares),
  );

  // This sheet's split, out to the board, while the sheet is up.
  $effect(() => {
    const c = active;
    const frame = damageFrame;
    if (!c || !frame || !open || !docked || inline) {
      publishBoardDamage(null);
      return;
    }
    const lethal: Record<string, number> = {};
    for (const id of frame.blocker_card_ids) {
      const n = lethalOf(frame, id);
      if (n !== null) lethal[id] = n;
    }
    publishBoardDamage({
      choiceID: c.id,
      attackerID: frame.attacker_card_id,
      power: frame.attacker_power,
      allowTrample:
        (!!frame.allow_trample || !!frame.as_though_unblocked) && !frame.blocker_divides,
      blockerDivides: !!frame.blocker_divides,
      lethal,
      shares: damageShares,
    });
  });
  // A tick made on the board, back into this sheet. `damageShares` is
  // read untracked, as the board pick's selection is.
  $effect(() => {
    const s = $boardDamageAssign;
    if (!s || !active || s.choiceID !== active.id) return;
    const mine = untrack(() => damageShares);
    if (!sameShares(s.shares, mine)) damageShares = s.shares;
  });
  onDestroy(() => publishBoardDamage(null));

  function assignAllToDefender(): void {
    if (!damageFrame) return;
    damageShares = assignAllToPlayer(damageFrame);
  }

  function setDamageAmount(id: string, raw: string): void {
    damageShares = setBlocker(damageShares, id, Number(raw));
  }

  function setTrampleAmount(raw: string): void {
    damageShares = setTrample(damageShares, Number(raw));
  }

  function stepDamage(id: string, delta: 1 | -1): void {
    if (!damageFrame) return;
    damageShares = stepBlocker(damageShares, id, delta, damageFrame.attacker_power);
  }

  function stepTrampleDamage(delta: 1 | -1): void {
    if (!damageFrame) return;
    damageShares = stepTrample(damageShares, delta, damageFrame.attacker_power);
  }

  function blockerName(id: string): string {
    if (!snap.battlefield) return id.slice(0, 8);
    const card = snap.battlefield.cards.find((c) => c.instance_id === id);
    return card?.name ?? id.slice(0, 8);
  }

  function attackerName(id: string): string {
    if (!snap.battlefield) return id.slice(0, 8);
    const card = snap.battlefield.cards.find((c) => c.instance_id === id);
    return card?.name ?? id.slice(0, 8);
  }

  function submitDamageAssignment(): void {
    if (!active || !viewerID || !damageFrame) return;
    if (!canSubmitAssignment) return;
    answer({ ...toAnswer(damageFrame, damageShares) });
  }

  // #9286: Enter in a damage field deals the damage, as it does elsewhere
  // in the sheet, once "Deal damage" is enabled.
  function onDamageFieldKey(e: KeyboardEvent): void {
    if (e.key !== "Enter" || !canSubmitAssignment) return;
    e.preventDefault();
    submitDamageAssignment();
  }

  // ADR 0108 §7 divide_shield — CR 615.7: a charged shield ("prevent
  // the next 3 damage") meets more damage at once than it can cover,
  // and the protected player chooses which of it the shield prevents.
  // One number per damage event, 0..its amount, adding up to the charge.
  const isDivideShield = $derived(active?.kind === "divide_shield");
  const divideFrame = $derived<DivideShieldView | null>(active?.divide_shield ?? null);
  let divideShares = $state<Record<string, number>>({});

  // Reset on a new prompt, the damage-assignment branch's last-id
  // pattern.
  let lastDivideChoiceID: string | null = null;
  $effect(() => {
    const nextID = active?.id ?? null;
    if (nextID === lastDivideChoiceID) return;
    lastDivideChoiceID = nextID;
    if (!divideFrame) return;
    const next: Record<string, number> = {};
    for (const e of divideFrame.entries) next[e.id] = 0;
    divideShares = next;
  });

  const dividedTotal = $derived(
    divideFrame ? divideFrame.entries.reduce((acc, e) => acc + (divideShares[e.id] ?? 0), 0) : 0,
  );
  const canSubmitDivide = $derived(divideFrame !== null && dividedTotal === divideFrame.charge);

  function setDivideShare(id: string, raw: string, max: number): void {
    const n = Math.min(max, Math.max(0, Math.floor(Number(raw) || 0)));
    divideShares = { ...divideShares, [id]: n };
  }

  function divideTargetName(e: DivideShieldEntryView): string {
    if (e.target_id === viewerID) return "you";
    return e.target_name || e.target_id.slice(0, 8);
  }

  function submitDivideShield(): void {
    if (!active || !viewerID || !divideFrame || !canSubmitDivide) return;
    const distribution: Record<string, number> = {};
    for (const e of divideFrame.entries) distribution[e.id] = divideShares[e.id] ?? 0;
    answer({ distribution });
  }

  // ADR 0111 PR 6: every kind that is not inline is a sheet in the
  // action dock. This is its dialog name (the modal's heading, without
  // its aria-hidden source tag), the tag, the running count, and the
  // action bar's buttons. The body is the template's.
  //
  // Keys (ADR 0111 §1): Enter presses a confirm that commits what the
  // player picked (Done, Take, Choose, Deal damage, an order). It never
  // presses a decline — an empty pick where nothing is a legal answer
  // ("Find nothing", "Enter as itself", "Reveal nothing", "Don't
  // discard …") — nor a payment ("Pay {2}", which keeps Y / N, as the
  // inline pay_unless does). A pending choice has no Escape: the game is
  // waiting on an answer, not on a way out.
  interface SheetSpec {
    label: string;
    src?: string;
    count?: string;
    width: number;
    primary: DockAction | null;
    secondary: DockAction[];
  }
  const sheet = $derived.by((): SheetSpec | null => {
    const c = active;
    if (!c || inline) return null;
    const s = (n: number | undefined) => (n === 1 ? "" : "s");
    if (isRedistributeLife) {
      const changed = redistFrom.filter((id, i) => id !== redistPlayers[i]).length;
      return {
        label: c.reason || "Redistribute life totals",
        src: "CR 119.5",
        count: changed === 0 ? "nobody changes" : `${changed} player${s(changed)} change`,
        width: 560,
        primary: confirmAction("Done", submitRedistribute),
        secondary:
          (c.choose_suggested ?? []).length === redistPlayers.length
            ? [
                {
                  id: "suggest",
                  label: "Take the highest total",
                  title: redistSuggestTitle,
                  onPress: redistSuggest,
                },
              ]
            : [],
      };
    }
    if (isLookAtTop) {
      return {
        label:
          c.reason ||
          (isPutInLibrary
            ? "Put them in your library"
            : isGraveyardOrder
              ? "Reorder your graveyard"
              : isSurveil
                ? "Surveil"
                : isReorderOnly
                  ? "Look at the top"
                  : "Scry"),
        src: isPutInLibrary
          ? "CR 401.4"
          : isGraveyardOrder
            ? "CR 404.2"
            : isReorderOnly
              ? undefined
              : isSurveil
                ? "CR 701.25"
                : "CR 701.22",
        count: isBottomOnly
          ? `${scryBottom.length} on the bottom`
          : isGraveyardOrder
            ? `${scryTop.length} in your graveyard`
            : isReorderOnly
              ? `${scryTop.length} ${isPutInLibrary ? "on top" : "back on top"}`
              : `${scryTop.length}${topCount > 0 ? ` of ${topCount}` : ""} ${
                  topDepth > 1 ? topLaneLabel.toLowerCase() : "on top"
                } · ${scryBottom.length} ${isSurveil ? "in the graveyard" : "on the bottom"}`,
        width: 720,
        primary: confirmAction("Done", submitScry, {
          disabled: !canSubmitLookAtTop,
          title: canSubmitLookAtTop ? undefined : `Keep exactly ${topCount} on top`,
        }),
        secondary: [],
      };
    }
    if (isCreatureTypePick) {
      // A click on a type is the answer (and Enter in the filter takes
      // the one best match): no bar.
      // #8889: a permanent asks this as it enters, and a sorcery or an
      // ability as it resolves, so the heading says what is chosen.
      return {
        label: c.reason || "Choose a creature type",
        src: "creature type · CR 205.3m",
        width: 560,
        primary: null,
        secondary: [],
      };
    }
    if (isCollectionPick) {
      return {
        label: c.reason || "Choose a card from outside the game",
        src: "outside the game · CR 400.11",
        width: 560,
        primary: confirmAction(takeCollectionLabel(collectionPicked), takeCollection, {
          disabled: !canTakeCollection(collectionPicked, collectionMin, collectionMax),
        }),
        secondary:
          collectionMin === 0
            ? [
                {
                  id: "none",
                  label: "Take nothing",
                  keyShortcuts: "N",
                  cap: "N",
                  onPress: () => answer({ card_names: [] }),
                },
              ]
            : [],
      };
    }
    if (isCardNamePick) {
      const typed = typedCardName;
      return {
        label: c.reason || "Choose a card name",
        src: "card name · CR 201.2",
        width: 560,
        primary: confirmAction(`Name “${typed || "…"}”`, () => pickCardName(typed), {
          disabled: typed === "",
        }),
        secondary: [],
      };
    }
    if (isCardFactsPick) {
      return {
        label: c.reason || "Tell its mana cost, type line, power and toughness",
        src: "tell the card's facts",
        width: 640,
        primary: confirmAction("Tell them", tellFacts, {
          disabled: factsIssue !== undefined,
        }),
        secondary: [],
      };
    }
    if (isWordPick) {
      const typed = typedWord;
      return {
        label:
          c.reason ||
          (isSetPick ? "Choose a set" : isArtistPick ? "Choose an artist" : "Choose a word"),
        src: isSetPick
          ? "choose an expansion symbol"
          : isArtistPick
            ? "choose an artist"
            : `choose a word · ${wordRule(c.word_min, c.word_max)}`,
        width: 560,
        primary: confirmAction(`Choose “${typed || "…"}”`, () => pickWord(typed), {
          disabled: typed === "",
        }),
        secondary: [],
      };
    }
    if (isOptionPick) {
      return {
        label: c.reason || "Choose one",
        src: "choose one · CR 608.2",
        width: 560,
        primary: null,
        secondary: [],
      };
    }
    if (isEntryController) {
      return {
        label: c.reason || "Choose an opponent",
        src: "choose an opponent · CR 614.12a",
        width: 560,
        primary: null,
        secondary: [],
      };
    }
    if (isEntryAttackTarget) {
      return {
        label: c.reason || "Choose what it attacks",
        src: "enters attacking · CR 508.4",
        width: 560,
        primary: null,
        secondary: [],
      };
    }
    if (isEntryCounterKind) {
      return {
        label: c.reason || "Choose a counter",
        src: "as it enters · CR 614",
        width: 560,
        primary: null,
        secondary: [],
      };
    }
    if (isEntryReadAhead) {
      return {
        label: c.reason || "Read ahead — choose the starting chapter",
        src: "read ahead · CR 702.155b",
        width: 560,
        primary: null,
        secondary: [],
      };
    }
    if (isModePick) {
      // An empty answer is a real one on an up-to prompt (#4617): say
      // so, rather than offer "Choose" with nothing chosen.
      const verb = modeMin === 0 && modePicks.length === 0 ? "Choose none" : "Choose";
      return {
        label: modeCaster ? `${modeCaster}'s ${modeSpell}` : triggerSourceName(c.source),
        src: c.reason || "choose one",
        count: `${modePicks.length} / ${modeMax > 0 ? modeMax : "any"}`,
        width: 560,
        primary: confirmAction(verb, answerModes, { disabled: !canConfirmModes }),
        secondary: [],
      };
    }
    if (isPayUnless && payEither) {
      // ADR 0187 §5: one button for each way to pay, then "Don't pay".
      // No Y: with several ways to pay, "yes" names none of them.
      const ways: DockAction[] = payEither.map((b, k) => ({
        id: `pay-option-${k}`,
        label: branchLabel(b),
        title: branchWhyNot(b),
        disabled:
          !b.payable ||
          (branchNamesCards(b) && eitherPicker === k && !branchReady(b, payCardPicks)),
        onPress: () => answerEither(k),
      }));
      return {
        label: c.reason || `${triggerSourceName(c.source)} — ${c.pay_cost ?? "pay"}?`,
        src: "pay unless",
        width: 560,
        primary: ways[0],
        secondary: [
          ...ways.slice(1),
          {
            id: "no",
            label: "Don't pay",
            keyShortcuts: "N",
            cap: "N",
            onPress: () => answerOptional(false),
          },
        ],
      };
    }
    if (isPayUnless) {
      // Y / N, as the inline pay_unless: a payment is not one stray
      // Enter away.
      return {
        label: c.reason || `${triggerSourceName(c.source)} — pay ${c.pay_cost ?? ""}?`,
        src: "pay unless",
        width: 560,
        primary: {
          id: "yes",
          label:
            `Pay ${c.pay_cost ?? ""}${(c.life_cost ?? 0) > 0 ? ` and ${c.life_cost} life` : ""}`.trim(),
          disabled: payBlocked,
          keyShortcuts: "Y",
          cap: "Y",
          onPress: () => answerOptional(true),
        },
        secondary: [
          {
            id: "no",
            label: "Don't pay",
            keyShortcuts: "N",
            cap: "N",
            onPress: () => answerOptional(false),
          },
        ],
      };
    }
    if (isDamageAssignment && damageFrame) {
      return {
        label: c.reason || "Assign combat damage",
        src: "CR 510.1c",
        count: `${assignedDamage} / ${damageFrame.attacker_power} assigned`,
        width: 560,
        primary: confirmAction("Deal damage", submitDamageAssignment, {
          disabled: !canSubmitAssignment,
          title:
            damageShortOfLethal.length > 0
              ? "Trample damage goes over only once every blocker has lethal damage"
              : assignedDamage !== damageFrame.attacker_power
                ? `Assign exactly ${damageFrame.attacker_power}`
                : undefined,
        }),
        secondary:
          damageFrame.as_though_unblocked || damageFrame.among_defender
            ? [
                {
                  id: "all-to-player",
                  label: "All to the defending player",
                  onPress: assignAllToDefender,
                },
              ]
            : [],
      };
    }
    if (isDivideShield && divideFrame) {
      return {
        label: c.reason || `Divide ${divideFrame.label ?? "the shield"}`,
        src: "CR 615.7",
        count: `${dividedTotal} / ${divideFrame.charge} prevented`,
        width: 560,
        primary: confirmAction("Prevent", submitDivideShield, {
          disabled: !canSubmitDivide,
          title: canSubmitDivide ? undefined : `Prevent exactly ${divideFrame.charge}`,
        }),
        secondary: [],
      };
    }
    if (isReplacementOrder || isTriggerOrder) {
      return {
        label: c.reason || (isTriggerOrder ? "Order your triggers" : "Order replacement effects"),
        src: isTriggerOrder ? "CR 603.3b" : "CR 616",
        count: `${ordered.length} / ${replacementOptions.length} ordered`,
        width: 560,
        primary: confirmAction(
          isTriggerOrder ? L.resolveInThisOrder : L.applyInThisOrder,
          submitReplacementOrder,
          { disabled: ordered.length !== replacementOptions.length },
        ),
        secondary:
          isTriggerOrder || hasSuggestedReplacementOrder
            ? [
                {
                  id: "auto-order",
                  label: L.autoOrder,
                  onPress: isTriggerOrder ? autoOrderTriggers : autoOrderReplacements,
                },
                ...(ordered.length > 0
                  ? [
                      {
                        id: "clear-order",
                        label: L.clearTriggerOrder,
                        onPress: () => (ordered = []),
                      },
                    ]
                  : []),
              ]
            : [],
      };
    }
    // The card grid.
    const none = selected.size === 0;
    const [label, src] = isSacrifice
      ? [c.reason || "Sacrifice a permanent", "sacrifice"]
      : isSearch
        ? [searchingFor(c, c.reason || "Search your library"), "search · CR 701.23"]
        : isCopyTarget
          ? c.exchanges_text
            ? [c.reason || "Exchange text boxes with…", "text box · CR 612.5"]
            : c.copy_use === "tokens"
              ? [c.reason || "Create copies of…", "copy · CR 707"]
              : c.copy_use === "exile_other"
                ? [`${c.reason || "Exile two cards"} — the other card`, "copy · CR 707"]
                : c.copy_use === "exile_copied"
                  ? [`${c.reason || "Exile two cards"} — the card to copy`, "copy · CR 707"]
                  : [c.reason || "Enter as a copy of…", "copy · CR 707"]
          : isUntapChoice
            ? [c.reason || "Untap step — choose which permanents untap", "untap · CR 502.3"]
            : isEntryReveal
              ? [c.reason || "Reveal a card from your hand?", "reveal · CR 614"]
              : isEntryDiscard
                ? [c.reason || "Discard a card so it enters?", "discard · CR 614"]
                : isEntrySacrifice
                  ? [c.reason || "Sacrifice so it enters", "sacrifice · CR 614"]
                  : isEntryChoose
                    ? [c.reason || "Choose permanents as it enters", "as it enters · CR 614"]
                    : isEntryExileToGraveyard
                      ? [
                          c.reason || "Put cards from exile into graveyards?",
                          "as it enters · CR 614",
                        ]
                      : isEntryExileFromGraveyard
                        ? [
                            c.reason || "Exile cards from your graveyard so it enters",
                            "as it enters · CR 614",
                          ]
                        : isEntryExileFromGraveyardOrHand
                          ? [
                              c.reason || "Exile a card from your graveyard or hand?",
                              "as it enters · CR 614",
                            ]
                          : isManifestPick
                            ? [c.reason || "Choose cards to manifest", "manifest · CR 701.40"]
                            : isChooseCards
                              ? [c.reason || "Choose cards", "choose"]
                              : isRevealPick
                                ? [
                                    c.reason || "Choose from the revealed cards",
                                    "reveal · CR 701.20",
                                  ]
                                : isPermanentPick
                                  ? [c.reason || "Choose permanents", "choose · CR 608.2"]
                                  : isChooseSource
                                    ? [
                                        c.reason || "Choose a source of damage",
                                        "source · CR 609.7a",
                                      ]
                                    : isRingBearer
                                      ? [
                                          c.reason || "choose your Ring-bearer",
                                          "the Ring · CR 701.54",
                                        ]
                                      : isProliferate
                                        ? [c.reason || "Proliferate", "proliferate · CR 701.34"]
                                        : [
                                            `${c.reason || "Choose"} — pick ${c.count} card${s(c.count)}`,
                                            isExilePick
                                              ? "exile"
                                              : isSelfSource
                                                ? "discard"
                                                : "reveal",
                                          ];
    // #3664: an "each player sacrifices" edict is a choose_cards tagged
    // "sacrifice"; its confirm keeps the verb the old sacrifice_choice had.
    const verb =
      isSacrifice || (isChooseCards && c.choose_destination === "sacrifice")
        ? L.sacrifice
        : isEachLeg
          ? none
            ? "Pay for none"
            : `Pay ${(c.any_player_offer?.each_life ?? 0) * selected.size} life`
          : isSearch
            ? "Take"
            : isCopyTarget
              ? none
                ? c.exchanges_text
                  ? "Keep its own text"
                  : c.copy_use === "tokens"
                    ? "Create the tokens as they are"
                    : "Enter as itself"
                : c.exchanges_text
                  ? "Exchange text boxes"
                  : c.copy_use === "tokens"
                    ? "Create copies"
                    : c.copy_use === "exile_copied"
                      ? "Copy this card"
                      : c.copy_use === "exile_other"
                        ? "Exile both"
                        : "Enter as a copy"
              : isUntapChoice
                ? "Untap"
                : isEntryReveal
                  ? none
                    ? "Reveal nothing"
                    : "Reveal"
                  : isEntryDiscard
                    ? none
                      ? `Don't discard — put ${enteringCardName(c.source)} into its owner's graveyard`
                      : "Discard"
                    : isEntrySacrifice
                      ? L.sacrifice
                      : isEntryChoose
                        ? none
                          ? "Choose nothing"
                          : "Choose"
                        : isEntryExileToGraveyard
                          ? none
                            ? "Leave them in exile"
                            : "Put into graveyards"
                          : isEntryExileFromGraveyard
                            ? "Exile"
                            : isEntryExileFromGraveyardOrHand
                              ? none
                                ? "Exile nothing"
                                : "Exile"
                              : isChooseSource
                                ? "Choose this source"
                                : isProliferate
                                  ? none
                                    ? "Proliferate nothing"
                                    : "Proliferate"
                                  : isManifestPick
                                    ? "Manifest"
                                    : isChooseCards ||
                                        isRevealPick ||
                                        isPermanentPick ||
                                        isRingBearer
                                      ? L.chooseCards
                                      : isRevealedVariant && none && pickMin === 0
                                        ? "Choose nothing"
                                        : "Confirm";
    const clearable =
      (isSearch && !searchZonesPending) ||
      isCopyTarget ||
      ((isCardSetPick || isRevealedVariant) && pickMin === 0);
    return {
      label,
      src,
      count: `${selected.size} / ${pickMax} selected`,
      // #2880: with the permanents pickable on the board, a narrower
      // sheet leaves more of the board in view.
      width: boardEligible ? 520 : 720,
      // An empty pick where empty is legal is a decline: no Enter. #2964:
      // a search with nothing picked has no primary at all; "Find
      // nothing" is a secondary, so Enter can never fail a search by
      // habit. #3053: it stays on the bar while a card is taken too, so
      // declining is one click either way and never a deselect-then-
      // find-the-button hunt; it is absent when the rules make the
      // searcher find (search_min).
      // #4519: an and/or search's zone question is the sheet's primary:
      // Enter searches every zone on offer (the default, and what nearly
      // every player means); the single zones are secondaries.
      primary: searchUndecided
        ? confirmAction("Search", beginSearch, { enter: true })
        : searchZonesPending && searchThreeZones
          ? confirmAction(L.searchEveryZone, () => chooseZones(["library", "graveyard", "hand"]), {
              enter: true,
            })
          : searchZonesPending
            ? confirmAction(
                searchOtherZone === "hand" ? L.searchLibraryAndHand : L.searchLibraryAndGraveyard,
                () => chooseZones(["library", searchOtherZone]),
                { enter: true },
              )
            : isSearch && none && pickMin === 0
              ? null
              : confirmAction(verb, submit, {
                  disabled: !canSubmit,
                  enter: !(none && pickMin === 0),
                }),
      secondary: [
        ...(searchZonesPending && searchThreeZones
          ? [
              {
                id: "zones-library",
                label: L.searchLibraryOnly,
                onPress: () => chooseZones(["library"]),
              },
              {
                id: "zones-graveyard-hand",
                label: L.searchGraveyardAndHand,
                onPress: () => chooseZones(["graveyard", "hand"]),
              },
              {
                id: "zones-graveyard",
                label: L.searchGraveyardOnly,
                onPress: () => chooseZones(["graveyard"]),
              },
              {
                id: "zones-hand",
                label: L.searchHandOnly,
                onPress: () => chooseZones(["hand"]),
              },
            ]
          : searchZonesPending
            ? [
                {
                  id: "zones-library",
                  label: L.searchLibraryOnly,
                  onPress: () => chooseZones(["library"]),
                },
                {
                  id: "zones-other",
                  label: searchOtherZone === "hand" ? L.searchHandOnly : L.searchGraveyardOnly,
                  onPress: () => chooseZones([searchOtherZone]),
                },
              ]
            : []),
        ...(isSearch && pickMin === 0 && !searchUndecided && !searchZonesPending
          ? [{ id: "fail", label: "Find nothing", onPress: findNothing }]
          : []),
        ...(searchOptional
          ? [{ id: "decline", label: "Don't search", onPress: declineSearch }]
          : []),
        ...(clearable
          ? [
              {
                id: "clear",
                label: "Clear",
                disabled: none,
                onPress: () => (selected = new Set()),
              },
            ]
          : []),
      ],
    };
  });
</script>

<!-- ADR 0111 PR 5: the inline kinds' bodies, drawn inside the dock's
     prompt area. -->
{#snippet guessNote()}
  {#if active?.guess_shown}
    <!-- S11-15 (#6479): The Fact Checker's "choose the outcome you want".
         The server sends this to the chooser alone. -->
    <p class="prompt-hint guess-shown" role="note" aria-label={L.guessShown} data-guess-shown>
      {active.guess_shown}
    </p>
  {/if}
{/snippet}
{#snippet guessBody()}
  {@render guessNote()}
  {#if inlineBaseBody}
    {@render inlineBaseBody()}
  {/if}
{/snippet}
{#snippet manaBody()}
  <!-- #1438: the same symbol picker a click on a multi-ability source
       opens. No onCancel: the source is already tapped when the server
       asks. Keys 1-9 pick. -->
  <div class="dock-mana">
    <ManaSymbolPicker
      options={colorPickOptions(buttons, "add")}
      onPick={(o) => o.color && pickColor(o.color)}
      label="mana colors"
    />
  </div>
{/snippet}
{#snippet colorBody()}
  <div class="dock-mana">
    {#if isColorMulti}
      <ManaSymbolPicker
        options={colorPickOptions(buttons, "choose").map((o) => ({
          ...o,
          pressed: !!o.color && colorPicks.includes(o.color),
        }))}
        onPick={(o) => o.color && toggleColor(o.color)}
        label="colors"
      />
    {:else}
      <ManaSymbolPicker
        options={colorPickOptions(buttons, "choose")}
        onPick={(o) => o.color && pickColor(o.color)}
        label="colors"
      />
    {/if}
  </div>
{/snippet}
{#snippet commanderBody()}
  {#if commanderCard}
    <!-- ADR 0115 PR 5: the commander this question is about. -->
    <div class="dock-commander">
      <Card card={commanderCard} size="normal" />
    </div>
  {/if}
{/snippet}
{#snippet subjectBody()}
  {#if triggerSubject}
    <!-- #4877: the card this "you may" is about. -->
    <figure class="dock-subject">
      <Card card={triggerSubject} size="normal" />
      <figcaption>{triggerSubject.name}</figcaption>
    </figure>
  {/if}
{/snippet}
{#snippet loopBody()}
  <label class="loop-iterations">
    <span>More times</span>
    <input
      type="number"
      min="0"
      max={loopMax}
      step="1"
      bind:value={loopIterations}
      aria-label="How many more times to resolve it"
      onkeydown={(e) => {
        // The number typed is the answer: Enter in the field sends it.
        // (The dock's own Enter stands down while a field has focus.)
        if (e.key !== "Enter" || !loopAnswerable) return;
        e.preventDefault();
        submitLoopShortcut(loopIterations);
      }}
    />
  </label>
{/snippet}

{#snippet payAmountBody()}
  {#if payAmountView}
    <!-- #1941: the same stepper asks for life, or for a number that is
         not paid (Volcano Hellion's damage), which may have no ceiling. -->
    <div
      class="pay-amount"
      role="group"
      aria-label={payAmountUnit === "energy"
        ? L.energyToPay
        : payAmountUnit === "life"
          ? L.lifeToPay
          : payAmountUnit === "mana"
            ? "mana to pay"
            : L.numberToChoose}
    >
      <button
        type="button"
        class="pay-amount-step"
        aria-label={payAmountLess}
        disabled={payAmountValue <= payAmountFloor(payAmountView)}
        onclick={(e) => {
          keepStepFocus(e);
          stepPayAmount(-1);
        }}>−</button
      >
      <input
        type="number"
        min={payAmountFloor(payAmountView)}
        max={payAmountView.no_max ? undefined : payAmountView.max}
        step="1"
        bind:value={payAmountValue}
        aria-label={payAmountField}
        onkeydown={(e) => {
          // The number typed is the answer: Enter in the field answers it.
          if (e.key !== "Enter" || !payAmountCanSubmit(payAmountView, payAmountValue)) return;
          e.preventDefault();
          submitPayAmount(payAmountValue);
        }}
      />
      <button
        type="button"
        class="pay-amount-step"
        aria-label={payAmountMore}
        disabled={payAmountValue >= payAmountView.max}
        onclick={(e) => {
          keepStepFocus(e);
          stepPayAmount(1);
        }}>+</button
      >
      {#if payAmountUnit === "energy"}
        <span class="pay-amount-of">of {viewerEnergy} {"{E}"}</span>
      {:else if payAmountUnit === "life"}
        <span class="pay-amount-of">of {payAmountView.max} life</span>
      {:else if payAmountUnit === "mana"}
        <!-- ADR 0150 §5: an assist helper's generic mana, up to what
             their pool and untapped sources can make. -->
        <span class="pay-amount-of">up to {"{"}{payAmountView.max}{"}"} generic</span>
      {:else if !payAmountView.no_max}
        <span class="pay-amount-of">up to {payAmountView.max}</span>
      {/if}
    </div>
  {/if}
{/snippet}

{#if open && active && inline}
  {#if docked && inlineRequest}
    <!-- Not a modal: it blurs and blocks nothing. The layer is for the
         keys it owns (Y / N, H / T / S, 1-9), so the global shortcuts
         stand down while it is open, as they did (ADR 0111 §2). -->
    <ModalLayer />
    <DockRequest request={inlineRequest} />
  {/if}
{:else if open && active && docked && sheet}
  <!-- ADR 0111 PR 6: every other kind is a sheet that grows up out of
       the action dock. Its confirm and any secondary are the dock's
       action bar (sheet.primary / sheet.secondary); its body is here. -->
  <DockSheet
    rank="choice"
    label={sheet.label}
    src={sheet.src}
    count={sheet.count}
    width={sheet.width}
    sheetKey={active.id}
    primary={sheet.primary}
    secondary={sheet.secondary}
    refusal={rejection
      ? { tag: "Not accepted", text: rejection.message, actions: [], tone: "danger" }
      : null}
  >
    {#if activeTimer}
      <p
        class="prompt-hint prompt-timer"
        class:warn={promptTimerLeft <= 3000}
        role="timer"
        data-prompt-timer={activeTimer.id}
      >
        <Icon name="clock" size={12} />
        {promptTimerText(activeTimer, promptTimerLeft)}
      </p>
    {/if}
    {@render guessNote()}
    {#if isRedistributeLife}
      <p class="prompt-hint">
        Give each player one of the table's life totals. A player who keeps their own total is not
        chosen.
      </p>
      <ol class="scry-list">
        {#each redistPlayers as id, i (id)}
          {@const who = redistSeat(id)}
          <li>
            <span class="scry-name">{who.name} ({who.life})</span>
            <select
              aria-label={`Life total for ${who.name}`}
              value={redistFrom[i]}
              onchange={(e) => redistPick(i, (e.currentTarget as HTMLSelectElement).value)}
            >
              {#each redistPlayers as src (src)}
                {@const from = redistSeat(src)}
                <option value={src}>{from.life}{src === id ? " (own)" : ` (${from.name}'s)`}</option
                >
              {/each}
            </select>
          </li>
        {/each}
      </ol>
    {:else if isLookAtTop}
      <p class="prompt-hint">
        {#if isBottomOnly}
          Put them on the bottom of the library in any order — the last one listed is the very
          bottom card.
        {:else if isGraveyardOrder}
          Put your graveyard in any order — the first one listed is its top card.
        {:else if isReorderOnly && topDepth > 1}
          Put them in any order, the first {topLaneLabel.toLowerCase()}.
        {:else if isReorderOnly}
          Put them {isPutInLibrary ? "on top" : "back"} in any order — the topmost is {nextDraw}.
        {:else if topCount > 0}
          Keep exactly {topCount} on top — the topmost is {nextDraw} — and put the rest on the bottom
          in any order.
        {:else if scryTop.length + scryBottom.length === 1 && topDepth > 1}
          Put it {topLaneLabel.toLowerCase()}, or on the bottom of {ownLibrary
            ? "your library"
            : "its owner's library"}.
        {:else if scryTop.length + scryBottom.length === 1}
          Keep it on top, or put it {isSurveil
            ? "into your graveyard"
            : ownLibrary
              ? "on the bottom of your library"
              : "on the bottom of its owner's library"}.
        {:else}
          Keep any of these on top — the topmost is {nextDraw} — and put the rest {isSurveil
            ? "into your graveyard"
            : "on the bottom"}.
        {/if}
        {isGraveyardOrder
          ? "Everyone can see your graveyard."
          : isPutInLibrary
            ? "Nobody else learns the order."
            : "Only you can see them."}
      </p>
      {#if isScry && (active?.scry_castable?.length ?? 0) > 0}
        <!-- S9-13, CR 608.2g: scrycast. A card the player sees while
             scrying may be revealed and cast for its scrycast cost; it
             goes on the stack and the scry carries on without it. -->
        <section class="search-cast" aria-label="Cast while scrying">
          <p class="prompt-hint">
            You may reveal {active?.scry_castable?.length === 1 ? "this card" : "these cards"} and cast
            it for its scrycast cost. The scry carries on afterwards.
          </p>
          {#each active?.scry_castable ?? [] as card (card.instance_id)}
            <button
              type="button"
              class="search-cast-button"
              use:zoomKey={card}
              onclick={() => castWhileScrying(card.instance_id)}
            >
              {L.castWhileScrying(card.name)}
            </button>
          {/each}
        </section>
      {/if}
      {#if !isBottomOnly}
        <div class="scry-lane">
          <h3 class="lane-label">
            {topLaneLabel} ({scryTop.length}{topCount > 0 ? ` of ${topCount}` : ""})
          </h3>
          {#if scryTop.length === 0}
            <p class="lane-empty">
              {ownLibrary ? "Nothing — your next draw comes from under these." : "Nothing."}
            </p>
          {:else}
            <ol class="scry-list">
              {#each scryTop as id, i (id)}
                <li data-row={id} use:zoomKey={optionCard(id)}>
                  <span class="prompt-num">{i + 1}</span>
                  <span class="scry-name">{scryCardName(id)}</span>
                  <button
                    type="button"
                    class="lane-btn"
                    disabled={i === 0}
                    title="move closer to the top"
                    aria-label={`move ${scryCardName(id)} up`}
                    onclick={(e) => {
                      keepListFocus(e);
                      scryMoveUp(id);
                    }}>↑</button
                  >
                  {#if !isReorderOnly}
                    <button
                      type="button"
                      class="lane-btn"
                      onclick={(e) => {
                        keepListFocus(e);
                        scryToBottom(id);
                      }}
                      aria-label={`put ${scryCardName(id)} ${
                        isSurveil ? "into your graveyard" : "on the bottom"
                      }`}>To {awayLabel}</button
                    >
                  {/if}
                </li>
              {/each}
            </ol>
          {/if}
        </div>
      {/if}
      {#if !isReorderOnly}
        <div class="scry-lane">
          <h3 class="lane-label">
            {isSurveil ? "Into your graveyard" : "On the bottom"} ({scryBottom.length})
          </h3>
          {#if scryBottom.length === 0}
            <p class="lane-empty">None.</p>
          {:else}
            <ol class="scry-list">
              {#each scryBottom as id, i (id)}
                <li data-row={id} use:zoomKey={optionCard(id)}>
                  {#if !isSurveil}
                    <span class="prompt-num">{i + 1}</span>
                  {/if}
                  <span class="scry-name">{scryCardName(id)}</span>
                  {#if !isSurveil}
                    <button
                      type="button"
                      class="lane-btn"
                      disabled={i === 0}
                      title="move closer to the top of the pile"
                      aria-label={`move ${scryCardName(id)} up in the bottom pile`}
                      onclick={(e) => {
                        keepListFocus(e);
                        scryBottomMoveUp(id);
                      }}>↑</button
                    >
                  {/if}
                  {#if !isBottomOnly}
                    <button
                      type="button"
                      class="lane-btn"
                      onclick={(e) => {
                        keepListFocus(e);
                        scryToTop(id);
                      }}
                      aria-label={`keep ${scryCardName(id)} on top`}
                      >{topDepth > 1 ? topLaneLabel : "Keep on top"}</button
                    >
                  {/if}
                </li>
              {/each}
            </ol>
          {/if}
        </div>
      {/if}
      <div class="card-grid">
        {#each optionCards as c (c.instance_id)}
          <div class="card-pick" class:bottomed={scryBottom.includes(c.instance_id)}>
            <Card card={c} />
            <PickName card={c} />
          </div>
        {/each}
      </div>
    {:else if isCreatureTypePick}
      <input
        class="type-filter"
        type="text"
        data-sheet-focus
        placeholder="Filter creature types…"
        aria-label="Filter creature types"
        bind:value={typeFilter}
        onkeydown={onTypeFilterKey}
      />
      <div class="type-list">
        {#each filteredTypes as t (t)}
          <button type="button" class="type-pick" onclick={() => pickCreatureType(t)}>{t}</button>
        {:else}
          <p class="prompt-hint warn">No creature type matches “{typeFilter}”.</p>
        {/each}
      </div>
    {:else if isCollectionPick}
      <p class="prompt-hint">
        Your deck has no sideboard, so any card that fits can come from your collection. Search for
        one, or take a suggestion.
      </p>
      <input
        class="type-filter"
        type="search"
        data-sheet-focus
        placeholder="Search for a card…"
        aria-label="Search for a card"
        bind:value={collectionQuery}
      />
      {#if collectionPicked.length > 0}
        <p class="prompt-hint collection-picked">Chosen: {collectionPicked.join(", ")}</p>
      {/if}
      <div class="type-list">
        {#each collectionList as row (row.name)}
          {@const copies = pickedCount(collectionPicked, row.name)}
          <div class="collection-item">
            <button
              type="button"
              class="type-pick collection-row"
              class:picked={copies > 0}
              aria-pressed={copies > 0}
              onclick={() => toggleCollection(row.name)}
            >
              <span class="collection-name">{row.name}</span>
              {#if collectionRepeats && copies > 0}
                <span class="collection-copies" aria-label={`${copies} chosen`}>×{copies}</span>
              {/if}
              {#if row.manaCost}
                <span class="pick-cost"><ManaCost cost={row.manaCost} size={14} /></span>
              {/if}
              <span class="collection-type">{row.typeLine}</span>
            </button>
            {#if collectionRepeats && copies > 0}
              <!-- An "any number" pick takes a name as often as it is
                   clicked; this takes one copy back. -->
              <button
                type="button"
                class="type-pick collection-less"
                aria-label={`take one ${row.name} back`}
                onclick={() => (collectionPicked = unpickOneCollection(collectionPicked, row.name))}
              >
                −
              </button>
            {/if}
          </div>
        {:else}
          <p class="prompt-hint">
            {collectionQuery.trim().length >= COLLECTION_MIN_QUERY
              ? `No card that fits matches “${collectionQuery.trim()}”.`
              : "Type at least two letters to search."}
          </p>
        {/each}
      </div>
    {:else if isCreatureNamePick}
      <p class="prompt-hint">
        Choose a creature card's name. The suggestions are the creature cards everyone can currently
        see; type to search every creature card.
      </p>
      <input
        class="type-filter"
        type="text"
        data-sheet-focus
        placeholder="Search creature cards…"
        aria-label="Search creature card names"
        bind:value={nameFilter}
        onkeydown={onNameFilterKey}
      />
      <div class="type-list">
        {#each filteredNames as n (n)}
          <button type="button" class="type-pick" onclick={() => pickCardName(n)}>{n}</button>
        {:else}
          <p class="prompt-hint">
            {nameFilter.trim().length >= CREATURE_NAME_MIN_QUERY
              ? `No creature card matches “${nameFilter.trim()}”.`
              : "Type at least two letters to search."}
          </p>
        {/each}
      </div>
    {:else if isCardNamePick}
      <p class="prompt-hint">
        Any card name is legal — type one. The suggestions are the cards everyone can currently see.
      </p>
      <input
        class="type-filter"
        type="text"
        data-sheet-focus
        placeholder="Name a card…"
        aria-label="Name a card"
        bind:value={nameFilter}
        onkeydown={onNameFilterKey}
      />
      <div class="type-list">
        {#each filteredNames as n (n)}
          <button type="button" class="type-pick" onclick={() => pickCardName(n)}>{n}</button>
        {:else}
          <p class="prompt-hint">No visible card matches — press Enter to name it anyway.</p>
        {/each}
      </div>
    {:else if isSetPick}
      <p class="prompt-hint">
        Choose a Magic set by its expansion symbol. The suggestions are the sets of the cards
        everyone can currently see; type to search every set.
      </p>
      <input
        class="type-filter"
        type="text"
        data-sheet-focus
        placeholder="Search sets…"
        aria-label={L.wordSetSearch}
        autocomplete="off"
        spellcheck="false"
        bind:value={wordTyped}
        onkeydown={onWordKey}
      />
      <div class="type-list">
        {#each artistRows as a (a)}
          <button type="button" class="type-pick" onclick={() => pickWord(a)}>{a}</button>
        {:else}
          <p class="prompt-hint">
            {wordTyped.trim().length >= WORD_MIN_QUERY
              ? `No set matches “${wordTyped.trim()}”.`
              : "Type at least two letters to search."}
          </p>
        {/each}
      </div>
    {:else if isArtistPick}
      {#if active?.covered_card}
        {@const cc = active.covered_card}
        <!-- S82 gap11 k015 (Q32 (a)): the revealed card as text only, its artist credit covered. -->
        <div class="covered-card" role="group" aria-label={L.coveredCard}>
          <div class="covered-head">
            <span class="covered-name">{cc.name}</span>
            {#if cc.mana_cost}<ManaCost cost={cc.mana_cost} size={14} />{/if}
          </div>
          {#if cc.type_line}<p class="covered-type">{cc.type_line}</p>{/if}
          {#if cc.oracle_text}<p class="covered-text">{cc.oracle_text}</p>{/if}
          <div class="covered-foot">
            <span class="covered-credit">Artist covered</span>
            {#if cc.pt}<span class="covered-pt">{cc.pt}</span>{/if}
          </div>
        </div>
        <p class="prompt-hint">
          Guess who drew this card. Type to search every artist credited on a card.
        </p>
      {:else}
        <p class="prompt-hint">
          Choose an artist. The suggestions are the artists of the cards everyone can currently see;
          type to search every artist credited on a card.
        </p>
      {/if}
      <input
        class="type-filter"
        type="text"
        data-sheet-focus
        placeholder="Search artists…"
        aria-label={L.wordArtistSearch}
        autocomplete="off"
        spellcheck="false"
        bind:value={wordTyped}
        onkeydown={onWordKey}
      />
      <div class="type-list">
        {#each artistRows as a (a)}
          <button type="button" class="type-pick" onclick={() => pickWord(a)}>{a}</button>
        {:else}
          <p class="prompt-hint">
            {wordTyped.trim().length >= WORD_MIN_QUERY
              ? `No artist matches “${wordTyped.trim()}”.`
              : "Type at least two letters to search."}
          </p>
        {/each}
      </div>
    {:else if isCardFactsPick}
      <div class="card-facts">
        <section class="facts-part" aria-labelledby="facts-cost-head">
          <h4 id="facts-cost-head" class="facts-head">
            Mana cost
            <span class="facts-value" data-facts-cost
              >{#if factsSymbols.length === 0}none{:else}{#each factsSymbols as sym, i (i)}<ManaSymbol
                    symbol={sym}
                    size={18}
                    label={cardFactsSymbolName(sym)}
                  />{/each}{/if}</span
            >
          </h4>
          <div class="facts-symbols" role="group" aria-label={L.cardFactsManaSymbols}>
            {#each CARD_FACTS_SYMBOLS as sym (sym)}
              <button
                type="button"
                class="facts-symbol"
                title={`Add ${cardFactsManaCost([sym])}`}
                aria-label={`Add ${cardFactsSymbolName(sym)}`}
                onclick={() => (factsSymbols = [...factsSymbols, sym])}
              >
                <ManaSymbol symbol={sym} size={22} />
              </button>
            {/each}
          </div>
          <div class="facts-row">
            <input
              type="number"
              min="0"
              max={CARD_FACTS_MAX_GENERIC}
              step="1"
              class="facts-number"
              aria-label={L.cardFactsGeneric}
              bind:value={factsGeneric}
            />
            <button type="button" class="facts-button" onclick={addFactsGeneric}
              >{L.cardFactsAddGeneric}</button
            >
            <button
              type="button"
              class="facts-button"
              disabled={factsSymbols.length === 0}
              onclick={() => (factsSymbols = [])}>{L.cardFactsClearCost}</button
            >
          </div>
        </section>
        <section class="facts-part" aria-labelledby="facts-type-head">
          <h4 id="facts-type-head" class="facts-head">
            Type line <span class="facts-value" data-facts-type>{factsTypeLine || "—"}</span>
          </h4>
          <input
            class="type-filter"
            type="text"
            placeholder="Search type lines…"
            aria-label={L.cardFactsTypeLineSearch}
            autocomplete="off"
            spellcheck="false"
            bind:value={factsTyped}
          />
          <div class="type-list">
            {#each factsResults as line (line)}
              <button type="button" class="type-pick" onclick={() => pickFactsTypeLine(line)}
                >{line}</button
              >
            {:else}
              <p class="prompt-hint">
                {factsTyped.trim().length >= WORD_MIN_QUERY
                  ? `No type line matches “${factsTyped.trim()}”.`
                  : "Type at least two letters to search every type line a card prints."}
              </p>
            {/each}
          </div>
        </section>
        <section class="facts-part facts-row" aria-label="Power and toughness">
          <input
            type="number"
            step="1"
            class="facts-number"
            aria-label={L.cardFactsPower}
            placeholder="Power"
            disabled={factsNoPT}
            bind:value={factsPower}
          />
          <span aria-hidden="true">/</span>
          <input
            type="number"
            step="1"
            class="facts-number"
            aria-label={L.cardFactsToughness}
            placeholder="Toughness"
            disabled={factsNoPT}
            bind:value={factsToughness}
          />
          <label class="facts-none">
            <input type="checkbox" bind:checked={factsNoPT} />
            {L.cardFactsNoPowerToughness}
          </label>
        </section>
        <p class="prompt-hint" aria-live="polite">{factsIssue ?? cardFactsWord(facts)}</p>
      </div>
    {:else if isWordPick}
      <p class="prompt-hint">
        Type a word: {wordRule(active?.word_min, active?.word_max)}. It is matched against cards'
        rules text, ignoring capitals.
      </p>
      <input
        class="type-filter"
        type="text"
        data-sheet-focus
        placeholder="Type a word…"
        aria-label={L.wordLettersInput}
        aria-invalid={wordTyped.trim() !== "" && wordIssue !== undefined}
        aria-describedby="word-issue"
        autocomplete="off"
        spellcheck="false"
        bind:value={wordTyped}
        onkeydown={onWordKey}
      />
      <p class="prompt-hint" id="word-issue" aria-live="polite">
        {wordTyped.trim() !== "" && wordIssue !== undefined ? wordIssue : ""}
      </p>
    {:else if isOptionPick}
      <p class="prompt-hint">
        Every option listed is one you can take. The game waits until you pick one.
      </p>
      <ul class="pick-options">
        {#each pickOptions as opt, i (i)}
          {@const whose = active
            ? optionOwnerNote(active, i, viewerID, snap.seats, snap.battlefield?.cards)
            : undefined}
          <li>
            <button
              type="button"
              class="pick-option"
              use:zoomKey={opt.cards?.length === 1 ? opt.cards[0] : undefined}
              onclick={() => answerOptionPick(i)}
            >
              <span class="pick-label">{opt.label}{whose ? ` (${whose})` : ""}</span>
              {#if active && ballotNote(active, i) !== undefined}
                <!-- ADR 0146: a ballot shows each option's votes so far. -->
                <span class="pick-votes">{ballotNote(active, i)} votes</span>
              {/if}
              {#if opt.mana_cost}
                <!-- #2854: the mana this option costs; the server pays it when chosen. -->
                <span class="pick-cost"><ManaCost cost={opt.mana_cost} size={14} /></span>
              {/if}
              {#if opt.cards && opt.cards.length > 0}
                <span class="pick-cards">
                  {#each opt.cards as c (c.instance_id)}
                    <Card card={c} />
                  {/each}
                </span>
              {/if}
            </button>
          </li>
        {/each}
      </ul>
    {:else if isEntryAttackTarget}
      <p class="prompt-hint">
        It hasn't entered yet: it enters tapped and attacking the player, planeswalker or battle you
        choose.
      </p>
      <ul class="pick-options">
        {#each pickOptions as opt, i (i)}
          <li>
            <button type="button" class="pick-option" onclick={() => answerOptionPick(i)}>
              <span class="pick-label">{opt.label}</span>
            </button>
          </li>
        {/each}
      </ul>
    {:else if isEntryCounterKind}
      <p class="prompt-hint">
        It hasn't entered yet: choose the counter one exiled card buys{(active?.count ?? 1) > 1
          ? ` (${active?.count} left to choose)`
          : ""}.
      </p>
      <ul class="pick-options">
        {#each pickOptions as opt, i (i)}
          <li>
            <button type="button" class="pick-option" onclick={() => answerOptionPick(i)}>
              <span class="pick-label">{opt.label} counter</span>
            </button>
          </li>
        {/each}
      </ul>
    {:else if isEntryReadAhead}
      <p class="prompt-hint">
        It hasn't entered yet: it enters with that many lore counters, and the chapters before it
        never happen.
      </p>
      <ul class="pick-options">
        {#each pickOptions as opt, i (i)}
          <li>
            <button type="button" class="pick-option" onclick={() => answerOptionPick(i)}>
              <span class="pick-label">{opt.label}</span>
            </button>
          </li>
        {/each}
      </ul>
    {:else if isEntryController}
      <p class="prompt-hint">
        {#if active?.control_purpose !== "tribute"}
          It hasn't entered yet: it enters under the control of the opponent you choose.
        {:else}
          It hasn't entered yet.
        {/if}
        {entryControllerHint}
      </p>
      <ul class="pick-options">
        {#each pickOptions as opt, i (i)}
          <li>
            <button type="button" class="pick-option" onclick={() => answerOptionPick(i)}>
              <span class="pick-label">{opt.label}</span>
            </button>
          </li>
        {/each}
      </ul>
    {:else if isModePick}
      <p class="prompt-hint">
        {#if modeCaster}
          {modeCaster} is casting {modeSpell}, and you choose its mode (CR 700.2e). {modeCaster} chooses
          any targets after, and "that player" in it is you.
        {:else}
          The ability is not on the stack until you answer — its mode is chosen as it goes there (CR
          603.3c), and any targets it asks for come after.
        {/if}
        {#if modeRepeatable}
          You may choose the same mode more than once.
        {/if}
        {#if modeMin === 0}
          You may choose up to {modeMax > 0 ? modeMax : "any number"}, or none; with none, the
          ability does nothing.
        {/if}
      </p>
      <ul
        class="prompt-options"
        role={modeSingle ? "radiogroup" : "group"}
        aria-label={modeCaster ? L.opponentModeChoice(modeCaster, modeSpell) : undefined}
      >
        {#each modeRows as row (row.idx)}
          {@const idx = row.idx}
          {@const times = modeTimes(idx)}
          <li>
            <button
              type="button"
              class="prompt-opt"
              class:on={times > 0}
              role={modeSingle ? "radio" : "checkbox"}
              aria-checked={times > 0}
              aria-disabled={row.used}
              disabled={row.used}
              onclick={() => {
                if (!row.used) toggleMode(idx);
              }}
            >
              <span class="prompt-radio" aria-hidden="true"></span>
              <span class="mode-label">{row.label}</span>
              {#if row.used}
                <span class="note">{modeUsedNote}</span>
              {/if}
              {#if modeRepeatable && times > 0}
                <span class="mode-times">&times;{times}</span>
              {/if}
            </button>
          </li>
        {/each}
      </ul>
    {:else if isPayUnless}
      {#if payCards}
        {#if active.any_player_offer}
          <!-- ADR 0150 §5: a sacrifice or discard offered to the table
               says whose effect it is and who else is asked. -->
          <p class="prompt-hint">
            {anyPlayerWhose(active, snap.seats ?? [], triggerSourceName(active.source))}. {anyPlayerOfferLine(
              active,
              snap.seats ?? [],
            )}
          </p>
        {/if}
        <p class="prompt-hint">
          {payEither ? "Choose how to pay" : "Pay"} — {active.pay_cost ?? "the cost"} — or don't and let
          {triggerSourceName(active.source)} do its thing.
        </p>
        {#if !canPayCards(payCards, snap.seats)}
          <p class="prompt-hint">You don't have enough to pay this.</p>
        {:else if isPlayerPicks(payCards)}
          <!-- #6189: the payment names players, not cards. -->
          <p class="prompt-hint sub">{payCardsVerb(payCards)}</p>
          <ul class="prompt-options">
            {#each payPlayerOptions as seat (seat.id)}
              <li>
                <button
                  type="button"
                  class="prompt-opt"
                  class:on={payCardPicks.includes(seat.id)}
                  disabled={payCardsFull(payCards, payCardPicks) && !payCardPicks.includes(seat.id)}
                  aria-pressed={payCardPicks.includes(seat.id)}
                  onclick={() => (payCardPicks = togglePayCard(payCards, payCardPicks, seat.id))}
                >
                  <span class="prompt-radio" aria-hidden="true"></span>
                  <span class="name">{seat.name}</span>
                  {#if payCardPicksOf(payCardPicks, seat.id) > 1}
                    <span class="sub">×{payCardPicksOf(payCardPicks, seat.id)}</span>
                  {/if}
                </button>
              </li>
            {/each}
          </ul>
          <p class="prompt-hint sub">{payCardsProgress(payCards, payCardPicks)}</p>
        {:else}
          <p class="prompt-hint sub">{payCardsVerb(payCards)}</p>
          <ul class="prompt-options">
            {#each payCardOptions as c (c.instance_id)}
              <li>
                <button
                  type="button"
                  class="prompt-opt"
                  use:zoomKey={c}
                  class:on={payCardPicks.includes(c.instance_id)}
                  disabled={payCardsFull(payCards, payCardPicks) &&
                    !payCardPicks.includes(c.instance_id)}
                  aria-pressed={payCardPicks.includes(c.instance_id)}
                  onclick={() =>
                    (payCardPicks = togglePayCard(payCards, payCardPicks, c.instance_id))}
                >
                  <span class="prompt-radio" aria-hidden="true"></span>
                  <span class="name">{c.name}</span>
                  {#if payCardPicksOf(payCardPicks, c.instance_id) > 1}
                    <span class="sub">×{payCardPicksOf(payCardPicks, c.instance_id)}</span>
                  {/if}
                </button>
              </li>
            {/each}
          </ul>
          <p class="prompt-hint sub">{payCardsProgress(payCards, payCardPicks)}</p>
        {/if}
      {:else if payEither}
        <!-- ADR 0187 §5: an either payment with no card branch open
             (every way to pay names nothing, or none that names cards
             can be paid): the buttons say what each does. -->
        {#if active.any_player_offer}
          <p class="prompt-hint">
            {anyPlayerWhose(active, snap.seats ?? [], triggerSourceName(active.source))}. {anyPlayerOfferLine(
              active,
              snap.seats ?? [],
            )}
          </p>
        {/if}
        <p class="prompt-hint">
          Choose how to pay — {active.pay_cost ?? "the cost"} — or don't and let {triggerSourceName(
            active.source,
          )} do its thing.
        </p>
      {:else if active.pay_state}
        <!-- #6189: a payment that names nothing and is not mana. -->
        <p class="prompt-hint">
          {active.pay_cost ?? "Pay the cost"} — or don't and let {triggerSourceName(active.source)} do
          its thing.
        </p>
        {#if !active.pay_state.payable}
          <p class="prompt-hint">You can't pay this.</p>
        {/if}
      {:else}
        <!-- A waterbend tap list without card picks (#1311). -->
        <p class="prompt-hint">
          Pay {active.pay_cost ?? "the cost"} from your pool (untapped sources auto-tap if it's short)
          {#if (active.life_cost ?? 0) > 0}
            and {active.life_cost} life
          {/if}, or don't and let {triggerSourceName(active.source)} do its thing.
        </p>
      {/if}
      {#if payTapCost}
        <p class="prompt-hint sub">
          {payTapCost.label ?? "Waterbend"}: tap your untapped artifacts and creatures to help —
          each pays for {"{1}"}. Mana pays the rest.
        </p>
        {#if payTapOptions.length === 0}
          <p class="prompt-hint">You control nothing untapped that can help.</p>
        {:else}
          <ul class="prompt-options">
            {#each payTapOptions as c (c.instance_id)}
              <li>
                <button
                  type="button"
                  class="prompt-opt"
                  use:zoomKey={c}
                  class:on={payTaps.includes(c.instance_id)}
                  disabled={payTaps.length >= payTapLimit && !payTaps.includes(c.instance_id)}
                  aria-pressed={payTaps.includes(c.instance_id)}
                  onclick={() => togglePayTap(c.instance_id)}
                >
                  <span class="prompt-radio" aria-hidden="true"></span>
                  <span class="name">{c.name}</span>
                </button>
              </li>
            {/each}
          </ul>
          <p class="prompt-hint sub">{payTaps.length} / {payTapLimit} tapped</p>
        {/if}
      {/if}
    {:else if isDamageAssignment && damageFrame}
      {#if damageFrame.banding && damageFrame.defender_assigns_by}
        <!-- #6192: Defensive Formation hands the division of a creature
               attacking you to you, as banding would. -->
        <p class="prompt-hint">
          <span class="band-tag">{damageFrame.defender_assigns_by}</span>
          <strong>{attackerName(damageFrame.attacker_card_id)}</strong>
          is blocked by {damageFrame.blocker_card_ids.length} of your creatures, and you assign its damage:
          divide its {damageFrame.attacker_power} damage among them however you like. None of it tramples
          over.
        </p>
      {:else if damageFrame.banding}
        <!-- ADR 0224, CR 702.22j-k: banding hands the division to the
               other side, so the creatures taking the damage are yours. -->
        <p class="prompt-hint">
          <span class="band-tag">banding</span>
          {#if damageFrame.blocker_divides}
            <strong>{attackerName(damageFrame.attacker_card_id)}</strong>
            is blocking {damageFrame.blocker_card_ids.length} of your creatures, and one of them has banding,
            so you divide its {damageFrame.attacker_power} damage among them however you like.
          {:else}
            <strong>{attackerName(damageFrame.attacker_card_id)}</strong>
            is blocked by {damageFrame.blocker_card_ids.length} of your creatures, and one of them has
            banding, so you divide its {damageFrame.attacker_power} damage among them however you like.
            None of it tramples over.
          {/if}
        </p>
      {:else if damageFrame.blocker_divides}
        <!-- #1706, CR 510.1d: a blocker dividing its damage among the
               attackers it blocks — any split that adds up. -->
        <p class="prompt-hint">
          <strong>{attackerName(damageFrame.attacker_card_id)}</strong>
          is blocking {damageFrame.blocker_card_ids.length} creatures. Divide its
          {damageFrame.attacker_power} damage among them however you like.
        </p>
      {:else if damageFrame.among_defender}
        <!-- S10-19, Butcher Orgg: any division among the defending player
               and their creatures, blocked or not; the usual assignment is
               still an answer. -->
        <p class="prompt-hint">
          <strong>{attackerName(damageFrame.attacker_card_id)}</strong>
          may divide its {damageFrame.attacker_power} damage however you like among the defending player
          and any of their creatures, blocking or not. No creature needs lethal damage first.
          {#if damageFrame.usual_target_card_id}
            Or assign it as usual to {blockerName(damageFrame.usual_target_card_id)}, with nothing
            on the defending player.
          {/if}
          {#if damageFrame.has_deathtouch}
            Deathtouch makes 1 damage lethal.
          {/if}
        </p>
      {:else if damageFrame.one_creature}
        <!-- #6192, Cunning Giant: unblocked, it may assign all of its
               damage to one creature the defending player controls. -->
        <p class="prompt-hint">
          <strong>{attackerName(damageFrame.attacker_card_id)}</strong>
          is unblocked. Assign all of its {damageFrame.attacker_power} damage to one creature the defending
          player controls, or all of it to the defending player as usual.
        </p>
      {:else if damageFrame.as_though_unblocked}
        <!-- CR 510.1c, Wolverine, Claws Out: divide the damage among the
               blockers as usual, or assign all of it as though unblocked. -->
        <p class="prompt-hint">
          <strong>{attackerName(damageFrame.attacker_card_id)}</strong>
          {damageFrame.blocker_card_ids.length === 0
            ? "is blocked, but nothing is blocking it now."
            : `is blocked by ${damageFrame.blocker_card_ids.length} creature${damageFrame.blocker_card_ids.length === 1 ? "" : "s"}.`}
          Divide its {damageFrame.attacker_power} damage among
          {damageFrame.blocker_card_ids.length === 0 ? "no one" : "them"}, or assign all of it to
          the defending player as though it weren't blocked.
          {#if damageFrame.has_deathtouch}
            Deathtouch makes 1 damage lethal.
          {/if}
        </p>
      {:else}
        <p class="prompt-hint">
          <strong>{attackerName(damageFrame.attacker_card_id)}</strong>
          is blocked by {damageFrame.blocker_card_ids.length} creatures. Divide its
          {damageFrame.attacker_power} damage among them as you like, here or with − and + on the blockers
          themselves.
          {#if damageFrame.allow_trample}
            Trample sends damage on to the defending player once every blocker has lethal damage.
          {/if}
          {#if damageFrame.has_deathtouch}
            Deathtouch makes 1 damage lethal.
          {/if}
        </p>
      {/if}
      <ul class="assign-list">
        {#each damageFrame.blocker_card_ids as id (id)}
          {@const lethal = lethalOf(damageFrame, id)}
          {@const amount = damageShares.amounts[id] ?? 0}
          <li class="assign-row" class:lethal={lethal !== null && amount >= lethal}>
            <span class="assign-name">
              {blockerName(id)}
              {#if damageFrame.among_defender && id === damageFrame.usual_target_card_id}
                <small class="assign-lethal">as usual</small>
              {/if}
              {#if lethal !== null}
                <small class="assign-lethal">lethal {lethal}</small>
              {/if}
            </span>
            <span class="assign-step">
              <button
                type="button"
                class="step-btn"
                aria-label={L.removeDamage(blockerName(id))}
                disabled={amount <= 0}
                onclick={(e) => {
                  keepStepFocus(e);
                  stepDamage(id, -1);
                }}>−</button
              >
              <label class="assign-input">
                <span class="sr-only">damage to {blockerName(id)}</span>
                <input
                  type="number"
                  min="0"
                  max={damageFrame.attacker_power}
                  value={amount}
                  oninput={(e) => setDamageAmount(id, (e.currentTarget as HTMLInputElement).value)}
                  onkeydown={onDamageFieldKey}
                />
              </label>
              <button
                type="button"
                class="step-btn"
                aria-label={L.addDamage(blockerName(id))}
                disabled={assignedDamage >= damageFrame.attacker_power && damageShares.trample <= 0}
                onclick={(e) => {
                  keepStepFocus(e);
                  stepDamage(id, 1);
                }}>+</button
              >
            </span>
          </li>
        {/each}
        {#if (damageFrame.allow_trample || damageFrame.as_though_unblocked || damageFrame.among_defender) && !damageFrame.blocker_divides}
          <li class="assign-row trample">
            <span class="assign-name"
              >Defending player ({damageFrame.among_defender
                ? "divided"
                : damageFrame.allow_trample
                  ? "trample"
                  : damageFrame.one_creature
                    ? "as usual"
                    : "as though unblocked"})</span
            >
            <span class="assign-step">
              <button
                type="button"
                class="step-btn"
                aria-label={L.removeDamage("the defending player")}
                disabled={damageShares.trample <= 0}
                onclick={(e) => {
                  keepStepFocus(e);
                  stepTrampleDamage(-1);
                }}>−</button
              >
              <label class="assign-input">
                <span class="sr-only">trample damage to defending player</span>
                <input
                  type="number"
                  min="0"
                  max={damageFrame.attacker_power}
                  value={damageShares.trample}
                  oninput={(e) => setTrampleAmount((e.currentTarget as HTMLInputElement).value)}
                  onkeydown={onDamageFieldKey}
                />
              </label>
              <button
                type="button"
                class="step-btn"
                aria-label={L.addDamage("the defending player")}
                disabled={assignedDamage >= damageFrame.attacker_power}
                onclick={(e) => {
                  keepStepFocus(e);
                  stepTrampleDamage(1);
                }}>+</button
              >
            </span>
          </li>
        {/if}
      </ul>
      {#if usualMixed(damageFrame, damageShares)}
        <p class="prompt-hint sub warn">
          Damage on {blockerName(damageFrame.usual_target_card_id ?? "")} is the usual assignment: none
          of it can go to the defending player as well.
        </p>
      {:else if oneCreatureSplit(damageFrame, damageShares)}
        <p class="prompt-hint sub warn">
          All of the damage goes to one creature, or all of it to the defending player.
        </p>
      {:else if unblockedMixed(damageFrame, damageShares)}
        <p class="prompt-hint sub warn">
          Either divide the damage among the blockers or assign all of it to the defending player,
          not both.
        </p>
      {:else if damageShortOfLethal.length > 0}
        <p class="prompt-hint sub warn">
          Trample damage goes over only once every blocker has lethal damage. Short:
          {damageShortOfLethal.map(blockerName).join(", ")}.
        </p>
      {:else if assignedDamage !== damageFrame.attacker_power}
        <p class="prompt-hint sub">
          {damageFrame.attacker_power - assignedDamage > 0
            ? `${damageFrame.attacker_power - assignedDamage} left to assign`
            : `${assignedDamage - damageFrame.attacker_power} too many`}
        </p>
      {/if}
    {:else if isDivideShield && divideFrame}
      <!-- ADR 0108 §7, CR 615.7: which of this damage the shield
           prevents. Each row is one damage event; the shares add up to
           the shield's charge. -->
      <p class="prompt-hint">
        {divideFrame.label ?? "The shield"} can prevent {divideFrame.charge} of this damage, all dealt
        at the same time. Choose how much of each to prevent.
      </p>
      <ul class="assign-list">
        {#each divideFrame.entries as e (e.id)}
          <li class="assign-row">
            <span class="assign-name">
              {e.source_name || "A source"} → {divideTargetName(e)}: {e.amount}{e.combat
                ? " combat"
                : ""} damage
            </span>
            <label class="assign-input">
              <span class="sr-only">damage to prevent of {e.amount} to {divideTargetName(e)}</span>
              <input
                type="number"
                min="0"
                max={e.amount}
                value={divideShares[e.id] ?? 0}
                oninput={(ev) =>
                  setDivideShare(e.id, (ev.currentTarget as HTMLInputElement).value, e.amount)}
              />
            </label>
          </li>
        {/each}
      </ul>
    {:else if isReplacementOrder || isTriggerOrder}
      {#if isTriggerOrder && active.trigger_order_why}
        <!-- #3015: why the game asked instead of ordering the batch itself. -->
        <p class="prompt-hint prompt-why">
          {active.trigger_order_why}
        </p>
      {/if}
      <p class="prompt-hint">
        {#if isTriggerOrder}
          <!-- #9925: say what the number means and how to change it, in a new player's words. -->
          Two or more of {teamTriggerBatch ? "your team's" : "your"} abilities triggered at the same time,
          so you choose the order they resolve in. Number 1 resolves first.
          {#if active.trigger_order_suggested?.length}
            They start in the order the game suggests{active.trigger_order_suggested_why
              ? ` (${active.trigger_order_suggested_why})`
              : ""}. To change it, select a trigger to take its number away, then select it again to
            put it at the end.
          {:else}
            Select them one at a time: the first you select resolves first.
          {/if}
          {#if groupedTriggers}
            Copies of the same trigger share a row. To front makes the whole row resolve first; 1 to
            front does that for one copy.
          {/if}
        {:else}
          <!-- #9928: the replacement order (CR 616.1) in the trigger prompt's words (#9925). -->
          Two or more effects change the same event, so you choose the order they apply in. Number 1 applies
          first.
          {#if hasSuggestedReplacementOrder}
            They start in the order the game suggests{active.replacement_order_suggested_why
              ? ` (${active.replacement_order_suggested_why})`
              : ""}. To change it, select an effect to take its number away, then select it again to
            put it at the end.
          {:else}
            Select them one at a time: the first you select applies first. Different orders can give
            different results.
          {/if}
        {/if}
      </p>
      {#if groupedTriggers}
        <ul class="prompt-options trigger-runs">
          {#each triggerRunList as run (`${run.placed ? "p" : "w"}${run.ids[0]}`)}
            {@const name = runName(run)}
            {@const front = isAtFront(run)}
            {@const doubled = doubledRunLabel(
              replacementOptions.filter((o) => run.ids.includes(o.id)),
            )}
            <li class="trigger-run">
              <button
                type="button"
                class="prompt-opt order-opt"
                class:on={run.placed}
                onclick={(e) => {
                  keepListFocus(e);
                  ordered = toggleRun(ordered, run);
                }}
                aria-pressed={run.placed}
                aria-label={`${run.placed ? "deselect" : "select"} ${run.ids.length > 1 ? `all ${run.ids.length} ` : ""}${name}${run.owner ? `, controlled by ${run.owner}` : ""}${doubled ? `, ${doubled}` : ""}`}
              >
                <span class="prompt-num run-num">{runPosition(run)}</span>
                <span class="order-label">
                  <strong
                    >{run.label || "Triggered ability"}{#if run.ids.length > 1}<span
                        class="order-count">&nbsp;×{run.ids.length}</span
                      >{/if}</strong
                  >
                  {#if run.source}<span class="order-src">{run.source}</span>{/if}
                  {#if run.owner}<span class="order-src order-owner">controlled by {run.owner}</span
                    >{/if}
                  {#if doubled}<span class="order-doubled" class:several={run.ids.length > 1}
                      >{doubled}</span
                    >{/if}
                </span>
              </button>
              <div class="run-moves">
                <button
                  type="button"
                  class="run-move"
                  disabled={front}
                  aria-label={L.moveTriggersToFront(name, run.ids.length)}
                  title={run.ids.length > 1 ? "Resolve all of these first" : "Resolve this first"}
                  onclick={(e) => {
                    keepListFocus(e);
                    ordered = moveToFront(ordered, run.ids);
                  }}>To front</button
                >
                {#if run.ids.length > 1}
                  <button
                    type="button"
                    class="run-move"
                    disabled={front}
                    aria-label={L.moveOneTriggerToFront(name)}
                    title="Resolve one of these first"
                    onclick={(e) => {
                      keepListFocus(e);
                      ordered = moveToFront(ordered, run.ids.slice(0, 1));
                    }}>1 to front</button
                  >
                {/if}
              </div>
            </li>
          {/each}
        </ul>
      {:else}
        <ul class="prompt-options">
          {#each replacementOptions as opt (opt.id)}
            {@const pos = positionFor(opt.id)}
            {@const src = sourceCardName(opt)}
            {@const doubled = doubledRunLabel([opt])}
            {@const owner = isTriggerOrder ? triggerOwner(opt) : ""}
            <li>
              <button
                type="button"
                class="prompt-opt order-opt"
                class:on={pos > 0}
                onclick={() => toggleReplacement(opt.id)}
                aria-pressed={pos > 0}
                aria-label={`${pos > 0 ? "deselect" : "select"} ${opt.label || "effect"}${owner ? `, controlled by ${owner}` : ""}${doubled ? `, ${doubled}` : ""}`}
              >
                <span class="prompt-num">{pos > 0 ? pos : "·"}</span>
                <span class="order-label">
                  <strong>{opt.label || "Replacement effect"}</strong>
                  {#if src}<span class="order-src">{src}</span>{/if}
                  {#if owner}<span class="order-src order-owner">controlled by {owner}</span>{/if}
                  {#if doubled}<span class="order-doubled">{doubled}</span>{/if}
                </span>
              </button>
            </li>
          {/each}
        </ul>
      {/if}
      {#if showRememberOrder}
        <!-- #3016: reuse this order for the same abilities, this game. -->
        <div class="remember-order">
          <button
            type="button"
            class="remember-toggle"
            class:on={rememberOrder && !orderSplitsRows}
            aria-pressed={rememberOrder && !orderSplitsRows}
            disabled={orderSplitsRows}
            title={orderSplitsRows ? SPLIT_ORDER_HINT : REUSE_ORDER_HINT}
            onclick={() => (rememberOrder = !rememberOrder)}
          >
            <span class="remember-box" aria-hidden="true"
              >{rememberOrder && !orderSplitsRows ? "✓" : ""}</span
            >
            {L.useThisOrderAgain}
          </button>
          {#if orderSplitsRows}
            <p class="prompt-hint warn">{SPLIT_ORDER_HINT}</p>
          {/if}
        </div>
      {/if}
    {:else}
      <p class="prompt-hint">
        {#if isSacrifice}
          Choose {active.count === 1 ? "a permanent" : `${active.count} permanents`} you control to sacrifice.
          This isn't optional — {triggerSourceName(active.source)} is making you.
        {:else if searchUndecided}
          You may search your library. Looking through it is searching: choose Search and you'll see
          the matches and your library is shuffled afterwards; choose Don't search and it isn't
          looked at or shuffled.
        {:else if searchZonesPending}
          Where do you search? Looking through your library is searching it: choose the library and
          you'll see its matches, and it is shuffled afterwards whatever you take. Choose only your {searchOtherZoneText}
          and your library isn't looked at or shuffled.
        {:else if isSearch && optionCards.length === 0 && searchLibrarySkipped}
          Nothing {searchThreeZones ? "you searched" : `in your ${searchOtherZone}`} matches. Find nothing
          to carry on; your library wasn't searched, so it isn't shuffled.
        {:else if isSearch && optionCards.length === 0 && searchAsksZones}
          Nothing you searched matches. Find nothing to carry on: you searched your library, so it
          is shuffled all the same.
        {:else if isSearch && optionCards.length === 0}
          Nothing in the library matches. Find nothing to carry on: your library is shuffled all the
          same.
        {:else if isSearch}
          {#if pickMin > 0}
            Take {pickMin === pickMax ? pickMax : `at least ${pickMin} and up to ${pickMax}`} of these
            — this search has to find {pickMin === 1 ? "a card" : "cards"}.
          {:else if pickMax === 1}
            Take one of these, or find nothing — you may always come up empty.
          {:else}
            Take up to {pickMax} of these, or find nothing — you may always come up short.
          {/if}
          {#if active?.search_all_zones}
            You're searching their graveyard, hand and library. Cards marked Graveyard or Hand are
            there, the rest are in the library, and the library is shuffled either way.
          {:else if searchLibrarySkipped}
            You're searching only your {searchOtherZoneText}: your library isn't shown, and it isn't
            shuffled.
          {:else if searchAsksZones}
            You chose to search your library, so it is shuffled afterwards, whatever you take. Only
            you can see its cards; the ones marked {searchThreeZones
              ? "Graveyard or Hand"
              : searchOtherZone === "hand"
                ? "Hand"
                : "Graveyard"}
            come from your {searchOtherZoneText}.
          {:else}
            Only you can see them, and your library is shuffled either way.
          {/if}
        {:else if isCopyTarget && active?.exchanges_text}
          Pick a creature to exchange text boxes with — each takes the other's rules text and keeps
          its own name, types and power and toughness. Or pick nothing and keep its own text.
        {:else if isCopyTarget && active?.copy_use === "tokens"}
          Pick a creature and the tokens you are about to create are copies of it instead — they
          copy the printed card, so counters, damage and other effects don't come across. Or pick
          nothing and create the tokens as they are.
        {:else if isCopyTarget && active?.copy_use === "exile_copied"}
          Pick the card it enters as a copy of. You then pick a second card; both are exiled, and it
          enters with +1/+1 counters equal to the second card's power. Or pick nothing: nothing is
          exiled and it enters as itself.
        {:else if isCopyTarget && active?.copy_use === "exile_other"}
          Pick the other card. Both cards are exiled, and it enters as a copy of the first with
          +1/+1 counters equal to this card's power. Or pick nothing: nothing is exiled and it
          enters as itself.
        {:else if isCopyTarget}
          Pick what it enters as a copy of — it copies the printed card, so counters, damage and
          other effects don't come across. Or copy nothing and let it enter as itself.
        {:else if isUntapChoice}
          {#if pickMin === 0}
            These don't have to untap. Leave any of them tapped, or untap them all.
          {:else if pickMin === pickMax}
            Only {pickMax} of these can untap this turn.
          {:else}
            Between {pickMin} and {pickMax} of these can untap this turn; the rest stay tapped.
          {/if}
          Nothing else on your board is affected — everything that could untap without a decision already
          has.
        {:else if isEntryReveal}
          Show {pickMax === 1 ? "one of these" : `up to ${pickMax} of these`} to the table and it enters
          untapped. Revealing costs nothing — the card stays in your hand — but everyone gets to see it,
          and you may show nothing instead.
        {:else if isEntryDiscard}
          Discard one of these and {enteringCardName(active.source)} enters the battlefield. Discard nothing
          and it goes to its owner's graveyard instead — it never enters.
        {:else if isEntrySacrifice}
          Sacrifice {pickMax === 1 ? "one of these" : `${pickMax} of these`} and {enteringCardName(
            active.source,
          )} enters the battlefield. This isn't optional.
        {:else if isEntryChoose}
          {enteringCardName(active.source)} is entering the battlefield, and what it does to
          {pickMin === pickMax
            ? pickMax === 1
              ? "the permanent you pick"
              : `the ${pickMax} permanents you pick`
            : pickMin === 0
              ? "the permanents you pick (any number, or none)"
              : `the permanents you pick (${pickMin} to ${pickMax})`} happens before it arrives. The card
          says what that is above.
        {:else if isEntryExileToGraveyard}
          {enteringCardName(active.source)} is entering the battlefield. Pick exactly {pickMax} of these
          exiled cards to put into their owners' graveyards and it gets what the card says above, or pick
          none and it enters as it is.
        {:else if isEntryExileFromGraveyard}
          {enteringCardName(active.source)} is entering the battlefield. Pick exactly {pickMax} of these
          cards in your graveyard to exile, and it gets what the card says above for each one.
        {:else if isEntryExileFromGraveyardOrHand}
          {enteringCardName(active.source)} is entering the battlefield. Pick one of these cards from
          your graveyard or hand to exile and it gets what the card says above, or pick none and it enters
          as it is.
        {:else if isChooseCards}
          {#if pickMin === pickMax}
            Pick {pickMax} of these.
          {:else if pickMin === 0}
            Pick up to {pickMax} of these, or none.
          {:else}
            Pick between {pickMin} and {pickMax} of these.
          {/if}
          {#if isFreeCastPick(active)}
            The card you pick is cast right now without paying its mana cost, whatever its timing,
            and you choose its targets next. If you don't cast it now you can't later. Pick none to
            cast nothing.
          {:else if isLibraryFreeCastPick(active)}
            <!-- #2110: Aetherworks Marvel. -->
            The card you pick is cast right now without paying its mana cost, whatever its timing, and
            you choose its targets next. The rest go on the bottom of your library in a random order,
            and so does this one if you don't cast it now. Pick none to cast nothing.
          {:else if isManifestPick}
            <!-- ADR 0189: Kozilek, the Broken Reality; Scroll of Fate. -->
            The cards you pick are put onto the battlefield face down as 2/2 creatures under your control.
            Only you can look at them.
          {:else if active.choose_destination === "library_bottom"}
            <!-- ADR 0168: the London mulligan's cost. -->
            The cards you pick go on the bottom of your library{pickMax > 1
              ? ", and you choose their order next"
              : ""}. The rest are your opening hand.
          {:else if active.choose_destination === "sacrifice"}
            <!-- #3664: an "each player sacrifices" edict (CR 101.4); #7551: also one
                 player's "sacrifices a … of their choice". -->
            The permanents you pick are sacrificed. If other players are choosing too, everyone's go at
            the same time, once every player has chosen.
          {:else if active.choose_destination === "cast_free_outside"}
            <!-- #3955: Spawnsire of Ulamog's {20}. -->
            These are the cards you own outside the game: your sideboard. You cast the ones you pick next,
            one at a time, without paying their mana costs. A card you don't cast then stays outside the
            game.
          {:else if active.choose_destination === "play_outside"}
            <!-- #3955: Wish. -->
            These are the cards you own outside the game: your sideboard. The one you pick can be played
            from your sideboard until the end of this turn, for its own cost; if you don't play it, it
            stays outside the game.
          {:else if active.choose_destination === "outside"}
            <!-- ADR 0191: a pick over the cards your deck owns outside the game. -->
            These are the cards you own outside the game: your sideboard. Only you can see them, and the
            card says what the table is shown. Choosing costs nothing on its own.
          {:else if isEachLeg}
            <!-- ADR 0187 §8: a per-land any-player offer. -->
            You pay {active.any_player_offer?.each_life} life for each one you pick, once everyone has
            chosen.
          {/if}
          <!-- #8889: no sentence for the rest. The pick may be the whole
               payment (a discard), and the question above says what it is. -->
        {:else if isRevealPick}
          {#if pickMin === pickMax}
            Pick {pickMax} of these.
          {:else if pickMin === 0}
            Pick any of these, or none.
          {:else}
            Pick between {pickMin} and {pickMax} of these.
          {/if}
          <strong>{fromName}</strong> revealed them, so the whole table can see them — and what happens
          to the ones you leave is the card's business.
        {:else if isTheirPermanents}
          {#if pickMin === pickMax}
            Pick {pickMax} of <strong>{fromName}</strong>'s permanents.
          {:else if pickMin === 0}
            Pick any of <strong>{fromName}</strong>'s permanents, or none.
          {:else}
            Pick between {pickMin} and {pickMax} of <strong>{fromName}</strong>'s permanents.
          {/if}
          Nothing here is targeted, so hexproof and shroud don't protect anything from being chosen.
        {:else if isOwnPermanents}
          {#if pickMin === pickMax}
            Pick {pickMax} of your permanents.
          {:else if pickMin === 0}
            Pick any number of your permanents, or none.
          {:else}
            Pick between {pickMin} and {pickMax} of your permanents.
          {/if}
          Nothing here is targeted — the choice is being made now, as the card resolves.
        {:else if isProliferate}
          Each permanent and player you pick gets another counter of every kind it already has. The
          engine's suggestion is selected: what a counter helps on your side and hurts on theirs.
          Pick any number, or none.
        {:else if isRingBearer}
          The Ring tempts you. Pick one of your creatures to be your Ring-bearer. It isn't targeted,
          so anything listed can be chosen.
        {:else if isChooseSource}
          Pick the source whose next damage this prevents. It isn't targeted, so anything listed can
          be chosen — a permanent, a spell on the stack, an emblem, or something an ability on the
          stack still refers to, even if it has left the battlefield. If the card names a kind of
          source, that is checked again when the damage would be dealt.
        {:else if isKeepPick}
          Pick a card from <strong>{fromName}</strong>'s hand. Only you can see it. They keep the
          card, and then they play it with you making their choices.
        {:else if isRevealedVariant}
          {#if isSelfSource}
            Pick {pickWhat} from your revealed hand{active.pick_from_graveyard
              ? ", or any card from your graveyard"
              : ""}.
          {:else}
            Pick {pickWhat} from
            <strong>{fromName}</strong>'s revealed hand{active.pick_from_graveyard
              ? ", or any card from their graveyard"
              : ""}.
          {/if}
          {#if isExilePick}
            Your pick is exiled. That isn't a discard, so nothing that cares about discarding sees
            it.
          {:else if isSelfSource}
            You will discard your pick{active.count === 1 ? "" : "s"}.
          {:else}
            <strong>{fromName}</strong> will discard your pick{active.count === 1 ? "" : "s"}.
          {/if}
          {#if pickMin === 0}
            You may choose nothing; the card says what happens then.
          {/if}
        {:else if isSelfSource}
          Pick {pickWhat} from your hand to discard.
        {:else}
          Pick {pickWhat} from
          <strong>{fromName}</strong>'s revealed hand.
          <strong>{fromName}</strong> will discard your pick{active.count === 1 ? "" : "s"}.
        {/if}
        {#if eligibleSet && active.eligible_label}
          {active.pick_from_graveyard ? "Cards in the hand" : "Cards"} that aren't {pickWhat.replace(
            /^\d+ of these, each /,
            "",
          )} are greyed out.
        {/if}
        {#if boardEligible}
          Pick here, or click the highlighted permanents on the board — fold this sheet down to see
          them all.
        {/if}
      </p>
      {#if isSearch && (active?.search_castable?.length ?? 0) > 0}
        <!-- #6216, CR 608.2g: a card its owner may cast while searching
             their library. The cast pays its cost (auto-tapping) and goes
             on the stack; this search then carries on. -->
        <section class="search-cast" aria-label="Cast while searching">
          <p class="prompt-hint">
            While you're searching your library you may cast {active?.search_castable?.length === 1
              ? "this card"
              : "these cards"} from it. The search carries on afterwards.
          </p>
          {#each active?.search_castable ?? [] as card (card.instance_id)}
            <button
              type="button"
              class="search-cast-button"
              use:zoomKey={card}
              onclick={() => castWhileSearching(card.instance_id)}
            >
              {L.castWhileSearching(card.name)}
            </button>
          {/each}
        </section>
      {/if}
      {#if isSearch && (active?.search_activatable?.length ?? 0) > 0}
        <!-- S10-17: an ability its owner may activate only while searching
             their library (library ninjutsu). One button per permanent its
             cost may shuffle; the mana auto-taps, the ability goes on the
             stack, and this search carries on. -->
        <section class="search-cast" aria-label="Activate while searching">
          {#each active?.search_activatable ?? [] as row (row.card.instance_id + ":" + row.ability_index)}
            <p class="prompt-hint">{row.label}</p>
            {#if (row.return_options?.length ?? 0) === 0}
              <p class="prompt-hint">You control no unblocked attacker to pay this with.</p>
            {/if}
            {#each row.return_options ?? [] as id (id)}
              <button
                type="button"
                class="search-cast-button"
                onclick={() => activateWhileSearching(row.card.instance_id, row.ability_index, id)}
              >
                {L.activateWhileSearching(row.card.name, attackerName(id))}
              </button>
            {/each}
          {/each}
        </section>
      {/if}
      {#if isEachLeg}
        <!-- ADR 0187 §8: whose effect, the rule, who is next, what the
             earlier players chose (CR 101.4b), and the running price. -->
        <p class="prompt-hint">
          {anyPlayerEachHeader(
            active,
            snap.seats ?? [],
            triggerSourceName(active.source),
            snap.battlefield?.cards,
          )}
        </p>
        <p class="each-price" aria-live="polite">
          {anyPlayerEachPrice(active, selected.size, eachAlreadyPaid, snap.battlefield?.cards)}
        </p>
      {/if}
      {#if isChooseCards && earlierChoices.length > 0}
        <section class="earlier-choices" aria-label="Earlier choices">
          <h3>Earlier choices</h3>
          {#each earlierChoices as choice (choice.key)}
            <div class="earlier-choice">
              <strong>{choice.player}</strong>
              <div class="earlier-choice-cards">
                {#if choice.cards.length === 0}
                  <span>Chose nothing</span>
                {:else}
                  {#each choice.cards as card, i (`${choice.key}-${i}`)}
                    {#if card}
                      <div class="earlier-choice-card">
                        <Card {card} size="small" faceDown={card.face_down === true} />
                        {#if card.face_down}
                          <span>Face-down permanent</span>
                        {:else}
                          <PickName {card} />
                        {/if}
                      </div>
                    {:else}
                      <span>Selected permanent</span>
                    {/if}
                  {/each}
                {/if}
              </div>
            </div>
          {/each}
        </section>
      {/if}
      <div class="card-grid">
        {#if isSearch}
          {#each searchGroups as group (searchZoneKey(group[0].instance_id) + (group[0].name || group[0].instance_id))}
            {@const picked = groupPicked(group)}
            <button
              type="button"
              class="card-pick"
              use:zoomKey={group[0]}
              class:selected={picked > 0}
              disabled={picked === 0 && selected.size >= pickMax}
              onclick={() => toggleGroup(group)}
              aria-pressed={picked > 0}
              aria-label={`select ${group[0].name || "card"}`}
            >
              <Card card={group[0]} />
              <PickName card={group[0]} />
              <span class="source-caption">
                {searchZoneCaption(group[0].instance_id)}{group.length > 1
                  ? `×${group.length}`
                  : ""}{picked > 0 ? `${group.length > 1 ? " · " : ""}${picked} taken` : ""}
              </span>
            </button>
          {/each}
        {:else}
          {#each optionCards as c (c.instance_id)}
            <button
              type="button"
              class="card-pick"
              use:zoomKey={c}
              class:selected={selected.has(c.instance_id)}
              disabled={!isEligible(c.instance_id) ||
                (!selected.has(c.instance_id) && selected.size >= pickMax)}
              onclick={() => toggle(c.instance_id)}
              aria-pressed={selected.has(c.instance_id)}
              aria-label={`select ${c.name || "card"}`}
            >
              <Card card={c} />
              <PickName card={c} />
              {#if isChooseSource}
                <span class="source-caption">{damageSourceCaption(snap, c, viewerID)}</span>
              {:else if isChooseCards || isUntapChoice || isProliferate}
                <span class="source-caption">{permanentWhoseCaption(snap, c, viewerID)}</span>
                {#if isEachLeg}
                  {@const payers = anyPlayerEachPayers(active, c.instance_id)}
                  {#if payers.length > 0}
                    <span class="pay-badge">{anyPlayerEachBadge(payers, snap.seats ?? [])}</span>
                    {#if selected.has(c.instance_id)}
                      <span class="pay-warn">
                        {anyPlayerEachWarning(active, payers, snap.seats ?? [])}
                      </span>
                    {/if}
                  {/if}
                {/if}
              {:else if graveyardIDs.has(c.instance_id)}
                <span class="source-caption">in graveyard</span>
              {/if}
            </button>
          {/each}
        {/if}
      </div>
      {#if proliferateSeats.length > 0}
        <div class="seat-picks" role="group" aria-label="Players with counters">
          {#each proliferateSeats as seat (seat.id)}
            <button
              type="button"
              class="seat-pick"
              class:selected={selected.has(seat.id)}
              disabled={!selected.has(seat.id) && selected.size >= pickMax}
              onclick={() => toggle(seat.id)}
              aria-pressed={selected.has(seat.id)}
              aria-label={`select ${seat.name}`}
            >
              {seat.name}
            </button>
          {/each}
        </div>
      {/if}
    {/if}
  </DockSheet>
{/if}

<svelte:window onkeydown={handleKey} />

<style>
  /* ADR 0224: the banding prompt's tag, the attack picker's limit-tag
     shape. */
  .band-tag {
    font-family: var(--font-mono);
    font-size: 10px;
    letter-spacing: 0.14em;
    text-transform: uppercase;
    color: var(--accent);
    font-weight: 700;
    margin-right: 4px;
  }
  /* ADR 0111 PR 5: the mana symbols in the dock's prompt area. Five
     colours fit one row of the 300-380px dock; a sixth wraps. */
  .dock-commander {
    display: flex;
    justify-content: center;
    padding: 4px 0;
    --card-w: 120px;
  }
  .dock-subject {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 4px;
    margin: 0;
    padding: 4px 0;
    --card-w: 120px;
  }
  .covered-card {
    display: flex;
    flex-direction: column;
    gap: 6px;
    margin: 0 0 8px;
    padding: 10px 12px;
    border: 1px solid var(--border);
    border-radius: var(--radius);
    background: var(--surface-sunken);
  }
  .covered-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
  }
  .covered-name {
    font-weight: 700;
    color: var(--fg);
  }
  .covered-type {
    margin: 0;
    font-size: 0.8125rem;
    color: var(--fg-muted);
  }
  .covered-text {
    margin: 0;
    font-size: 0.8125rem;
    white-space: pre-line;
    color: var(--fg);
  }
  .covered-foot {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
  }
  .covered-credit {
    font-family: var(--font-mono);
    font-size: 10.5px;
    letter-spacing: 0.08em;
    text-transform: uppercase;
    color: var(--fg-muted);
  }
  .covered-pt {
    font-family: var(--font-mono);
    font-variant-numeric: tabular-nums;
    font-weight: 700;
    color: var(--fg);
  }
  .dock-subject figcaption {
    font-size: 0.8125rem;
    color: var(--fg-muted);
    text-align: center;
  }
  .dock-mana :global(.mana-picker) {
    gap: 5px;
  }
  .dock-mana :global(.mana-option) {
    flex: 1 1 0;
    min-width: 50px;
    max-width: 72px;
    min-height: 64px;
    padding: 8px 2px 6px;
  }
  .scry-lane {
    margin: 2px 0;
  }
  .lane-label {
    margin: 0 0 6px;
    font-family: var(--font-mono);
    font-size: 10px;
    letter-spacing: 0.12em;
    text-transform: uppercase;
    color: var(--fg-muted);
    font-weight: 600;
  }
  .lane-empty {
    margin: 0;
    font-size: 12px;
    color: var(--fg-muted);
  }
  .scry-list {
    list-style: none;
    margin: 0;
    padding: 0;
    display: flex;
    flex-direction: column;
    gap: 6px;
  }
  .scry-list li {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 6px 10px;
    border-radius: 8px;
    background: var(--surface-sunken);
    border: 1px solid var(--border);
    font-size: 13px;
  }
  .scry-name {
    flex: 1;
    font-weight: 600;
    color: var(--fg);
  }
  .lane-btn {
    height: 22px;
    padding: 0 8px;
    border-radius: 6px;
    font-size: 10.5px;
  }
  .card-pick.bottomed {
    opacity: 0.45;
  }
  .pick-options {
    list-style: none;
    margin: 0;
    padding: 0;
    display: flex;
    flex-direction: column;
    gap: 8px;
  }
  .pick-option {
    width: 100%;
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: 8px;
    text-align: left;
  }
  .pick-label {
    font-weight: 600;
  }
  .pick-cost {
    display: inline-flex;
    align-items: center;
  }
  .pick-votes {
    color: var(--fg-muted);
    font-size: 0.85em;
  }
  .pick-cards {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(88px, 1fr));
    gap: 6px;
    width: 100%;
  }
  .card-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(96px, 1fr));
    gap: 8px;
  }
  /* #2525: the seats a proliferate may pick, beside the permanents. */
  .seat-picks {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    margin-top: 10px;
  }
  .seat-pick {
    padding: 6px 12px;
    border: 2px solid var(--border);
    border-radius: var(--radius);
    background: transparent;
    cursor: pointer;
  }
  .seat-pick:hover:not(:disabled) {
    border-color: var(--border-strong);
  }
  .seat-pick.selected {
    border-color: var(--accent);
    box-shadow: 0 0 12px color-mix(in srgb, var(--accent) 35%, transparent);
  }
  .seat-pick:disabled {
    opacity: 0.4;
    cursor: not-allowed;
  }
  /* A column: the name goes under the card, not in the sliver beside it
     that the shared button's row leaves (#8764). */
  .card-pick {
    flex-direction: column;
    min-width: 0;
    background: transparent;
    border: 2px solid transparent;
    border-radius: var(--radius);
    padding: 3px;
    cursor: pointer;
    box-shadow: none;
    transition:
      border-color 120ms var(--ease),
      transform 120ms var(--ease),
      box-shadow 120ms var(--ease);
  }
  .card-pick:hover:not(:disabled) {
    border-color: var(--border-strong);
    background: transparent;
    transform: translateY(-2px);
  }
  .card-pick.selected {
    border-color: var(--accent);
    box-shadow: 0 0 16px color-mix(in srgb, var(--accent) 35%, transparent);
  }
  .card-pick:disabled {
    opacity: 0.4;
    cursor: not-allowed;
  }
  /* ADR 0107 §6: whose a candidate source is, and where. */
  .source-caption {
    display: block;
    margin-top: 4px;
    font-size: 11px;
    line-height: 1.3;
    color: var(--fg-muted);
    text-align: center;
  }
  /* ADR 0187 §8: a per-land any-player offer. The badge names who already
     pays for a land; the warning replaces it in colour once the viewer
     selects that land, since paying twice saves nothing extra. */
  .each-price {
    margin: 0 0 12px;
    font-weight: 600;
  }
  .pay-badge,
  .pay-warn {
    display: block;
    margin-top: 2px;
    font-size: 11px;
    line-height: 1.3;
    text-align: center;
  }
  .pay-badge {
    color: var(--accent);
  }
  .pay-warn {
    color: var(--danger);
    font-weight: 600;
  }
  /* S26 creature-type picker. The list is the whole CR 205.3m
     vocabulary, so it scrolls inside a fixed box rather than growing
     the modal past the viewport, and the filter box takes focus on
     open because typing is how anyone finds a word in 345. */
  .type-filter {
    width: 100%;
    padding: 10px 12px;
    border-radius: 8px;
    border: 1px solid var(--line, rgba(255, 255, 255, 0.18));
    background: rgba(0, 0, 0, 0.22);
    color: inherit;
    font-size: 14px;
  }
  .type-list {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    max-height: 46vh;
    overflow-y: auto;
    padding: 4px 2px;
  }
  /* #804 CR 732 shortcut. One number, sitting in the button row with
     the two answers it feeds, because the question is "how many" and
     everything else about the prompt is already said above it. */
  .loop-iterations {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-right: auto;
    font-size: 13px;
    opacity: 0.85;
  }
  .pay-amount {
    display: flex;
    align-items: center;
    gap: 0.4rem;
  }
  .pay-amount input {
    width: 4.5rem;
    text-align: center;
  }
  .pay-amount-step {
    min-width: 2rem;
  }
  .pay-amount-of {
    color: var(--fg-muted);
    font-size: 13px;
  }
  .loop-iterations input {
    width: 88px;
    padding: 6px 8px;
    border-radius: 8px;
    border: 1px solid var(--line, rgba(255, 255, 255, 0.18));
    background: rgba(0, 0, 0, 0.22);
    color: inherit;
    font-size: 14px;
  }
  .type-pick {
    padding: 6px 12px;
    border-radius: 999px;
    border: 1px solid var(--line, rgba(255, 255, 255, 0.18));
    background: var(--overlay);
    color: inherit;
    font-size: 13px;
    cursor: pointer;
  }
  .type-pick:hover,
  .type-pick:focus-visible {
    background: color-mix(in srgb, var(--overlay-ink) 16%, transparent);
  }
  /* ADR 0198: a row of the outside-the-game picker is a card, so it is a
     full-width row with its cost and type line, not a pill. */
  .collection-item {
    display: flex;
    gap: 6px;
    align-items: stretch;
  }
  .collection-row {
    display: flex;
    align-items: center;
    gap: 8px;
    width: 100%;
    border-radius: 8px;
    text-align: left;
  }
  .collection-copies {
    color: var(--accent-strong);
    font-family: var(--font-mono);
    font-weight: 700;
  }
  .collection-less {
    flex: 0 0 auto;
    border-radius: 8px;
    padding: 0 12px;
  }
  .collection-row.picked {
    border-color: var(--accent);
    background: color-mix(in srgb, var(--accent) 18%, transparent);
  }
  .collection-name {
    font-weight: 600;
  }
  .collection-type {
    margin-left: auto;
    color: var(--fg-muted);
    font-size: 12px;
  }
  .collection-picked {
    margin: 6px 0 0;
  }
  /* #9798: an order row reads left to right, badge then name, and the
     badges make one column down the list. Without this the row took
     the global button's centring, and each badge sat beside its own
     name, wherever that put it. */
  .order-opt {
    justify-content: flex-start;
  }
  .order-opt .prompt-num {
    flex: none;
  }
  .order-label {
    flex: 1 1 auto;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 2px;
    line-height: 1.3;
    text-align: left;
  }
  .order-label strong {
    font-weight: 600;
    font-size: 13px;
  }
  .order-src {
    color: var(--fg-muted);
    font-size: 11.5px;
  }
  /* #9103: which doubler made this trigger, as the stack's flag chip
     (StackOverlay.svelte) says it. A row of several can name several
     doublers and wrap, so its note is a plain line, not a pill. */
  .order-doubled {
    align-self: flex-start;
    color: var(--accent-strong);
    font-size: 11.5px;
  }
  .order-doubled:not(.several) {
    border: 1px solid color-mix(in srgb, var(--accent) 45%, transparent);
    border-radius: 999px;
    padding: 1px 8px;
    font-family: var(--font-mono);
    font-size: 10px;
    letter-spacing: 0.06em;
    text-transform: uppercase;
  }
  /* #8084: a grouped trigger row — the row's toggle, then its moves,
     in fixed columns so every row's toggle is the same width. */
  .trigger-run {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    gap: 6px;
    align-items: stretch;
  }
  .run-num {
    width: auto;
    min-width: 22px;
    padding: 0 5px;
    white-space: nowrap;
    font-variant-numeric: tabular-nums;
  }
  .order-count {
    font-family: var(--font-mono);
    font-variant-numeric: tabular-nums;
    font-weight: 700;
  }
  .run-moves {
    display: grid;
    grid-template-columns: 5.6em 6.6em;
    gap: 4px;
    align-items: center;
  }
  .run-move {
    font: inherit;
    font-size: 12px;
    padding: 4px 8px;
    border-radius: var(--radius-sm);
    border: 1px solid var(--border-strong);
    background: var(--surface-raised);
    color: var(--fg);
    cursor: pointer;
    white-space: nowrap;
  }
  .run-move:hover:not(:disabled) {
    border-color: var(--accent);
    background: var(--surface-hover);
  }
  .run-move:disabled {
    color: var(--fg-dim);
    cursor: default;
  }
  .run-move:focus-visible {
    outline: 2px solid var(--accent-strong);
    outline-offset: 2px;
  }
  .assign-list {
    list-style: none;
    padding: 0;
    margin: 0;
    display: flex;
    flex-direction: column;
    gap: 6px;
    min-width: min(440px, calc(100vw - 80px));
  }
  .assign-row {
    display: grid;
    grid-template-columns: 1fr auto;
    align-items: center;
    gap: 12px;
    padding: 8px 12px;
    background: var(--surface-sunken);
    border: 1px solid var(--border);
    border-radius: 10px;
  }
  .assign-row.trample {
    border-color: color-mix(in srgb, var(--danger) 35%, transparent);
  }
  .assign-row.lethal {
    border-color: color-mix(in srgb, var(--target) 45%, transparent);
  }
  .assign-name {
    font-weight: 600;
    font-size: 13px;
  }
  .assign-lethal {
    margin-left: 6px;
    font-weight: 400;
    font-size: 11px;
    color: var(--fg-muted);
  }
  .assign-row.lethal .assign-lethal {
    color: var(--target);
  }
  .assign-step {
    display: inline-flex;
    align-items: center;
    gap: 6px;
  }
  .step-btn {
    width: 28px;
    height: 28px;
    padding: 0;
    border-radius: 50%;
    font-size: 15px;
    line-height: 1;
  }
  .prompt-hint.warn {
    color: var(--danger);
  }
  .prompt-timer {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    font-variant-numeric: tabular-nums;
  }
  .prompt-why {
    color: var(--fg);
    font-weight: 500;
  }
  .remember-order {
    margin-top: 8px;
  }
  .remember-toggle {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    padding: 4px 8px;
    border: 1px solid var(--line, rgba(255, 255, 255, 0.18));
    border-radius: 6px;
    background: transparent;
    color: inherit;
    font: inherit;
    cursor: pointer;
  }
  /* #9797: a finger gets a 44px-tall target on the grouped rows' moves
     and the reuse toggle, as #8767 gives the steppers. The rows are 56px
     and more tall, so a move button never reaches its neighbour's. */
  @media (pointer: coarse) {
    .run-move,
    .remember-toggle {
      min-height: 44px;
    }
  }
  .remember-toggle:disabled {
    opacity: 0.55;
    cursor: not-allowed;
  }
  .remember-box {
    display: inline-grid;
    place-items: center;
    width: 14px;
    height: 14px;
    border: 1px solid currentColor;
    border-radius: 3px;
    font-size: 11px;
    line-height: 1;
  }
  .assign-input input {
    width: 70px;
    padding: 5px 10px;
    text-align: right;
    font-family: var(--font-mono);
    font-size: 13px;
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
  .earlier-choices {
    margin: 0 0 14px;
    padding: 10px 12px;
    border: 1px solid var(--border);
    border-radius: 10px;
    background: var(--surface-sunken);
  }
  .earlier-choices h3 {
    margin: 0 0 8px;
    font-size: 13px;
  }
  .earlier-choice + .earlier-choice {
    margin-top: 8px;
  }
  .earlier-choice-cards {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    margin-top: 5px;
  }
  .earlier-choice-card {
    width: 72px;
    text-align: center;
    font-size: 10px;
    color: var(--fg-muted);
  }
  /* S11-15: The Fact Checker's card-facts answer and a shown guess. */
  .guess-shown {
    border-left: 3px solid var(--accent, currentColor);
    padding-left: 8px;
  }
  .card-facts {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }
  .facts-part {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }
  .facts-head {
    margin: 0;
    font-size: 0.85rem;
    display: flex;
    align-items: center;
    gap: 8px;
  }
  .facts-value {
    display: inline-flex;
    gap: 2px;
    font-weight: normal;
  }
  .facts-symbols {
    display: flex;
    flex-wrap: wrap;
    gap: 4px;
  }
  .facts-symbol {
    padding: 2px;
    min-width: 32px;
    min-height: 32px;
    border-radius: 50%;
  }
  .facts-row {
    display: flex;
    flex-direction: row;
    align-items: center;
    flex-wrap: wrap;
    gap: 8px;
  }
  .facts-number {
    width: 6em;
  }
  .facts-none {
    display: inline-flex;
    align-items: center;
    gap: 4px;
  }
</style>
