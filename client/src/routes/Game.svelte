<script lang="ts">
  import { refusalText } from "../lib/refusalText";
  import { countsCommanderDamage } from "../lib/formats";
  import Wordmark from "../lib/components/Wordmark.svelte";
  import { onDestroy, onMount, tick, untrack } from "svelte";
  import { get } from "svelte/store";
  import { GameClient } from "../lib/ws";
  import { endCueFor, gameOverText } from "../lib/gameOutcome";
  import GameEndFanfare from "../lib/components/GameEndFanfare.svelte";
  import { fanfareFor } from "../lib/gameEndFanfare";
  import { beatsPrimeKey as beatsPrimeKeyOf, replayJumpEpoch } from "../lib/combatBeats";
  import { recordClientError } from "../lib/clientErrors";
  import { describeThrown } from "../lib/guardedStore";
  import { navigate } from "../lib/router";
  import { HISTORY_HASH } from "../lib/tablesPage";
  import { draftHash, draftOfMatch, rememberDraftMatch, storedDraftSeat } from "../lib/draft";
  import { isPracticeGame, practiceTable, replayPractice } from "../lib/practiceTable";
  import { REMOVED_NOTICE, removedNotice, session, type Session } from "../lib/session";
  import { serverFull } from "../lib/serverFull";
  import {
    adminChipFor,
    adminNotice,
    afterAdminModeChanged,
    isAdmin as isAdminSession,
    PLAYER_MODE_NOT_YOURS,
    switchAdminMode,
  } from "../lib/admin";
  import { seatColor } from "../lib/colors";
  import DeckPicker from "../lib/components/DeckPicker.svelte";
  import BugReportModal from "../lib/components/BugReportModal.svelte";
  import BugReportDraftPill from "../lib/components/BugReportDraftPill.svelte";
  import { currentBugDraft } from "../lib/bugReportDraft.svelte";
  import { bugReportConfig } from "../lib/bugReportConfig";
  import {
    discordAuthEnabled,
    discordLinkHref,
    getGame,
    reportPlayer,
    fetchSpectators,
    removeSpectator,
    offerRematch,
    acceptRematch,
    leaveRematch,
    watchRematch,
    answerAwaySeat,
    takeBackSeat,
    rejoinTable,
  } from "../lib/api";
  import {
    awayConcedeConfirmRequest,
    awayOfferFor,
    awayOfferRequest,
    standInSelf,
    type AwayAction,
  } from "../lib/away";
  import { goesOutWith, playerNames } from "../lib/teams";
  import StandInBanner from "../lib/components/board/StandInBanner.svelte";
  import { notStartedText, rematchHash, rematchPlan } from "../lib/rematch";
  import { reportTargets } from "../lib/moderation";
  import { canLinkDiscord, linkDiscordLabel, signedInUserID } from "../lib/myGames";
  import { needsOwnSeat } from "../lib/signedInHome";
  import { castPreviewParamsFromPayload } from "../lib/castPreview";
  import { stampManaEnforcement } from "../lib/manaEnforcement";
  import { isStaleAbilityRefError } from "../lib/abilityRef";
  import {
    CANT_EXERT_SENTENCE,
    declareAttackerParams,
    isCantExertError,
    selectAttackerFor,
    type AttackerSelection,
  } from "../lib/exert";
  import {
    groupPickerSeed,
    isStaged,
    keptBesidePick,
    pruneStage,
    stillAttackable,
    soleTarget,
    stageAt,
    stageMany,
    stagedParams,
    unstage,
    unstageMany,
    type StagedAttack,
  } from "../lib/attackStage";
  import {
    attackPicked,
    dropFromSelection,
    joinsSelection,
    selectionName,
    stageSelectionAt,
  } from "../lib/attackSelect";
  import { cardMenu, closeCardMenu } from "../lib/contextMenu";
  import { closeManaSourcePicker, manaSourcePicker } from "../lib/manaSourcePicker";
  import { abilityPopover, closeAbilityPopover } from "../lib/abilityPopover";
  import {
    canManageTable,
    canSpawn,
    undoBlockedReason,
    isUnlimitedUndo,
    spawningVisible,
    setCurrentTablePace,
    tableSettingsOf,
    type TableSettingsPatch,
  } from "../lib/tableSettings";
  import TableSettingsPanel from "../lib/components/TableSettingsPanel.svelte";
  import { planarDieButton } from "../lib/planarDie";
  import VoiceRoom from "../lib/components/VoiceRoom.svelte";
  import NotificationsNudge from "../lib/components/NotificationsNudge.svelte";
  import {
    refreshVoiceRoom,
    setVoiceRoom,
    voiceChip,
    voiceOpen,
    voiceSeats,
  } from "../lib/voiceRoom";
  import { community, loadCommunity } from "../lib/community";
  import CardSpawner from "../lib/components/CardSpawner.svelte";
  import { cardImageURL } from "../lib/cardImage";
  import { cardArt } from "../lib/cardArt";
  import Board from "../lib/components/board/Board.svelte";
  import ConnectionBanner from "../lib/components/ConnectionBanner.svelte";
  import RemovedNotice from "../lib/components/RemovedNotice.svelte";
  import { actionsDisabled, dialingStopped, UNANSWERED_ERROR_CODE } from "../lib/connectionBanner";
  import DiscardPromptModal from "../lib/components/board/DiscardPromptModal.svelte";
  import ChoicePromptModal from "../lib/components/board/ChoicePromptModal.svelte";
  import LoopProposeSheet from "../lib/components/board/LoopProposeSheet.svelte";
  import LoopProposalSheet from "../lib/components/board/LoopProposalSheet.svelte";
  import {
    acceptParams,
    loopControl,
    loopProposalFor,
    recordLoopEntry,
    shortenParams,
    type LoopDockProps,
  } from "../lib/loopShortcut";
  import { outsideDock } from "../lib/outsideRight";
  import { openZoneBrowser } from "../lib/zoneBrowser";
  import ControlledPlaySheet from "../lib/components/board/ControlledPlaySheet.svelte";
  import ResolutionCastSheet from "../lib/components/board/ResolutionCastSheet.svelte";
  import DamageAutoAssign from "../lib/components/board/DamageAutoAssign.svelte";
  import AutoAnswerNotice from "../lib/components/board/AutoAnswerNotice.svelte";
  import LoneAnswerNotice from "../lib/components/board/LoneAnswerNotice.svelte";
  import AutoPassNotice from "../lib/components/board/AutoPassNotice.svelte";
  import {
    ATTACK_PASS_REASON,
    END_TURN_PASS_REASON,
    NO_ATTACKS_PASS_REASON,
    MANUAL_PASS_REASON,
    NO_BLOCKS_PASS_REASON,
    autopassReason,
    autopassStopLine,
    responseCards,
    timedPassReason,
    type PassNotice,
  } from "../lib/passReason";
  import AutoTapPreviewModal from "../lib/components/board/AutoTapPreviewModal.svelte";
  import PaperPaymentModal from "../lib/components/board/PaperPaymentModal.svelte";
  import { withPaperPayment, type PaperPayment } from "../lib/paperPayment";
  import { ErrorCode, type PaperPaymentPrompt } from "../lib/protocol";
  import AttackDeclarationModal from "../lib/components/board/AttackDeclarationModal.svelte";
  import AttackLifeModal from "../lib/components/board/AttackLifeModal.svelte";
  import CombatCostModal from "../lib/components/board/CombatCostModal.svelte";
  import GameLogPanel from "../lib/components/board/GameLogPanel.svelte";
  import { keepFocus } from "../lib/keepFocus";
  import ActionDock from "../lib/components/board/ActionDock.svelte";
  import PhaseDisplay from "../lib/components/board/PhaseDisplay.svelte";
  import TutorialCoach from "../lib/components/tutorial/TutorialCoach.svelte";
  import DockRequest from "../lib/components/board/DockRequest.svelte";
  import GameMenu from "../lib/components/board/GameMenu.svelte";
  import { TABLE_ROLL_COOLDOWN_MS, type GameMenuOptions, type TableDie } from "../lib/gameMenu";
  import { requestHandSort, requestNextHandSort } from "../lib/handOrder";
  import DockSheet from "../lib/components/board/DockSheet.svelte";
  import { combatMotion, stepChangePlaysCombatSound } from "../lib/combatStrikes";
  import { playStepWarCry } from "../lib/faceHit";
  import {
    attackPlaces,
    attackRowRequest,
    blockGroupRequest,
    blockRequest,
    blockSelectionRequest,
    combatSelectionRequest,
    incomingAttackLine,
    type EnlistChoice,
  } from "../lib/combatDock";
  import {
    CANT_ENLIST_SENTENCE,
    enlistCandidates,
    enlistOptions,
    enlistTaken,
    isCantEnlistError,
    withEnlistQuestion,
  } from "../lib/enlist";
  import {
    NO_BLOCK_PICK,
    blockBoard,
    blockTargets,
    fannedPiles,
    groupTargets,
    liveBlockPick,
    reduceBlockPick,
    type BlockContext,
    type BlockEvent,
    type BlockPickState,
  } from "../lib/blockPick";
  import BlockListSheet from "../lib/components/board/BlockListSheet.svelte";
  import { findCardView } from "../lib/commanderReturn";
  import {
    GAME_OVER_GRACE_MS,
    anyPlayerOfferRequest,
    assistRequest,
    councilVoteRequest,
    gameOverRequest,
    inlineRefusal,
    voteRequest,
    mayEndVote,
  } from "../lib/choiceDock";
  import { insufficientManaRequest, targetingRequest } from "../lib/targetingDock";
  import { showChoiceAsList } from "../lib/boardAnsweredChoice";
  import {
    SHEET_HAND_WIDTH,
    confirmAction,
    dockRequests,
    flowOpen,
    PLAYS_HELD_REASON,
    type DockRequest as DockRequestModel,
    activeDockRequest,
    undoBacksOut,
  } from "../lib/dock";
  import { modalOpen } from "../lib/modalLayers";
  import {
    publishTableMoment,
    stackTopController,
    type TableState,
  } from "../lib/hints/tableMoment";
  import RevealBanner from "../lib/components/board/RevealBanner.svelte";
  import OpeningRollBanner from "../lib/components/board/OpeningRollBanner.svelte";
  import OpeningRollDock from "../lib/components/board/OpeningRollDock.svelte";
  import MatchClock from "../lib/components/board/MatchClock.svelte";
  import MatchScore from "../lib/components/board/MatchScore.svelte";
  import TeamLife from "../lib/components/board/TeamLife.svelte";
  import SideboardingSheet from "../lib/components/board/SideboardingSheet.svelte";
  import { lastGameText, matchOf, poolOf, scoreLine, sideboardingOf } from "../lib/match";
  import { PlayFirstPick } from "../lib/playFirstPick.svelte";
  import BotFeed from "../lib/components/BotFeed.svelte";
  import Icon from "../lib/components/Icon.svelte";
  import { zoomKey } from "../lib/touchInspect";
  import { goToArea } from "../lib/tableAreas";
  import { divideText, fetchDivideTexts } from "../lib/divideUnit";
  import {
    back as backTargeting,
    cancel as cancelTargeting,
    confirm as confirmTargeting,
    pickPlayer as pickTargetPlayer,
    cardRepeats,
    repeatsOf,
    shareTargetScope,
    targeting,
  } from "../lib/targeting";
  import type { ActionType, GameView, PlayerView } from "../lib/protocol";
  import { attackersDefendedBy } from "../lib/attackTargets";
  import type { StepID } from "../lib/turn";
  import { armAudioOnFirstGesture, play } from "../lib/sounds";
  import { createCueTracker, turnBeginCue } from "../lib/interfaceCues";
  import { createVoiceCueTracker } from "../lib/fx/voiceCues";
  import { speakCue } from "../lib/fx/voiceWiring";
  import { openSettings, reducedMotion, settings, toggleMutedSetting } from "../lib/settings";
  import {
    autopassSuspended,
    blockDeclarationPending,
    holdCombatWindow,
    loopNoticeText,
    loopCycleRunning,
    loopCycleText,
    owesBlockDecision,
    owesAttackRequirement,
    owesChosenDeclaration,
    owesFreeCast,
    owesMiracleCast,
  } from "../lib/priority";
  import { attackHandoffRequest, confirmAttacksParams } from "../lib/attackHandoff";
  import {
    attackLifeAsks,
    attackLifePrompt,
    attackLifeSymbols,
    clampAttackLife,
    type AttackLifePrompt,
  } from "../lib/attackLife";
  // #6190: a non-mana cost to attack or block asks which permanents pay
  // it before the declaration goes out (CR 508.1h, 509.1d).
  import {
    attackCostAsks,
    blockCostAsks,
    combatCostPrompt,
    type CombatCostParams,
    type CombatCostPrompt,
  } from "../lib/combatCost";
  import {
    hasMatchedResponse,
    hasPlay,
    hasResponse,
    hasUnmatchedAnswer,
    keyWindow,
    type ResponseCategories,
  } from "../lib/responseWindow";
  import { engineMayMissMana } from "../lib/engineMayMissMana";
  import {
    attackAllParams,
    attackLimitOn,
    blockedSummary,
    bulkAttackRefusal,
    eligibleAt,
    exertChoiceAt,
    enlistChoiceAt,
    planAttackAll,
    type AttackAllParams,
    type BulkAttackAttempt,
  } from "../lib/attackAll";
  import { hasPassMove, stackEmpty } from "../lib/timing";
  import { passHint } from "../lib/dockHint";
  import { tableHeld, tableWaitLine } from "../lib/tableWait";
  import { consumeManualStop, manualStops, noteGameForStops } from "../lib/priorityStops";
  import { notePick, pickOpen, pickWaitMs, type PickMark } from "../lib/pickOpen";
  import { highestSeq } from "../lib/stackArrival";
  import { onUse } from "../lib/seatUse";
  import { inMarkedTurn, markTurn, type TurnMark } from "../lib/turnMark";
  import { blockTaxFor, blockTaxNote, finishBlocksParams } from "../lib/blockTax";
  import { attackDefaultStep, attackStepKey } from "../lib/attackDefault";
  import { isActivePlayer } from "../lib/turnSeats";
  import { shouldSignal, showTurnSignal } from "../lib/turnSignal";
  import {
    autopassDecision,
    isBluff,
    passesWithoutWait,
    stepStopFor,
    type AutopassGates,
  } from "../lib/autopassDecision";
  import {
    EMPTY_CHAIN,
    noteChain,
    opponentActedSince,
    repeatOnTop,
    stopHereOn,
    topTargetsViewer,
    type StackChain,
  } from "../lib/stackRun";
  import {
    clearStackRun,
    resolveAllRun,
    stackStops,
    syncStackRun,
    toggleResolveAll,
  } from "../lib/stackRunState";
  import {
    actionableCount,
    attackTargetOpen,
    highlightsLive,
    legalActionsOf,
    visibleHighlights,
  } from "../lib/legalActions";
  import {
    NOT_PLAYING_AS,
    actingSeatID,
    actsForSeat,
    controlledByViewer,
    controllerOfViewer,
    endTurnClosed,
    handoffChip,
    nextPlayingAs,
    playingAsBanner,
    togglePlayingAs,
    viewForSeat,
    type PlayingAsState,
  } from "../lib/playingAs";
  import PlayingAsBanner from "../lib/components/board/PlayingAsBanner.svelte";
  import {
    bluffArmed,
    bluffDelayMs,
    initBluffArmed,
    pressBluff,
    setBluffStatus,
  } from "../lib/bluff";
  import {
    combinedPassDelayMs,
    noteStackSeen,
    setStackHoldStatus,
    stackHoldMsForPace,
    stackHoldRemainingMs,
  } from "../lib/stackHold";
  import {
    newTriggerOrderPrefState,
    resetTriggerOrderPrefState,
    triggerOrderPrefRefused,
    triggerOrderPrefSent,
    triggerOrderPrefToSend,
  } from "../lib/triggerOrderPref";
  import {
    autoAnswersToSend,
    newAutoAnswersPrefState,
    resetAutoAnswersPrefState,
  } from "../lib/autoAnswerPref";
  import {
    holdPriority,
    noteStackForHold,
    ownsEveryStackItem,
    topIsOwnTrigger,
    stackIsLive,
    toggleHoldPriority,
  } from "../lib/holdPriority";
  import {
    openShortcutsHelp,
    registerShortcutHandlers,
    setShortcutContext,
  } from "../lib/shortcutRuntime";
  import { HINTS } from "../lib/hints";
  import { isInsideTip, replayTips } from "../lib/hints/runtime";
  import { effectiveBindings, formatChord, isMacLike } from "../lib/shortcuts";
  import ModalLayer from "../lib/components/ModalLayer.svelte";
  import { devFeature } from "../lib/env";
  import { gameWSURL } from "../lib/gameURL";
  import { RefusedDial, type UnlistedTable } from "../lib/tableRefusal";
  import { noteViewing, wasPracticeGame, type TablePlace } from "../lib/tablePlace";
  import { firstTurnHeadline, openingRollText, openingRollWinner } from "../lib/startingPlayer";
  import {
    freeMulliganCount,
    keepCostText,
    mulliganCostText,
    knownLibraryTopNames,
    mulliganExileHandMove,
    mulliganRevealLookMove,
    mulliganWaitingText,
  } from "../lib/mulliganTurn";
  import DevDock from "../lib/components/dev/DevDock.svelte";
  import type { ReplayFrame } from "../lib/replay";
  import { L } from "../lib/labels";
  import { provideDiceQueue } from "../lib/diceQueue.svelte";
  import { BOARD_ACTION_SELECTOR, sheetCoversBoardAction, type Box } from "../lib/sheetCover";
  import { coveredPlayerTargets } from "../lib/targetReach";

  interface Props {
    gameID: string;
  }
  const { gameID }: Props = $props();

  // The draft this table is a match of, when the draft page sent the
  // player here (lib/draft.ts rememberDraftMatch); null at any other
  // table. The page is keyed on the game, so its id never changes here.
  // svelte-ignore state_referenced_locally
  let matchDraft = $state(draftOfMatch(gameID));

  // ADR 0121 §7: one dice schedule for the screen. The board's dice
  // layer fills it and draws from it; the strip's roll cue waits on it.
  const diceQueue = provideDiceQueue();
  onDestroy(() => diceQueue.dispose());

  // Build the WS URL from the stored session + route. Query string
  // carries the session token (browsers can't send Authorization on
  // WS upgrade) and identifies which seat to render. If the session
  // has a player_id bound to this game, we pin it; admin sessions
  // may omit ?player= and fall through to the spectator view.
  const baseURL = (location.protocol === "https:" ? "wss://" : "ws://") + location.host + "/ws";
  // A rematch installs the new table's session while this board is still
  // mounted: the hash change that takes it down comes a task later.
  // Following that session here would redial this table with the other
  // table's token and clear the snapshot the board is drawing, so the
  // session this table was opened with is held until the page is left.
  let heldSession = $state.raw<Session | null>(null);
  const sess = $derived(heldSession ?? $session);
  // lastKnownSignedIn remembers whether the last live session held a
  // signed-in identity (#1475). It has to be remembered rather than
  // read live: by the time the connection banner reaches
  // "session_ended", authFetch's own 401 handling has already cleared
  // the (now-dead) session, so `sess` itself can no longer answer
  // "was this a My games kind of session, or a guest one?".
  let lastKnownSignedIn = $state(false);
  $effect(() => {
    if (sess) lastKnownSignedIn = signedInUserID(sess) !== null;
  });
  // Dev seat swap (ADR 0023): the seat an admin has chosen to view
  // and act as, or null for the spectator view. Always null outside a
  // dev deployment — nothing sets it, because DevDock only renders
  // the control when the seat_swap feature is live.
  let devSeat = $state<string | null>(null);
  const wsURL = $derived(gameWSURL({ baseURL, gameID, session: sess, seatOverride: devSeat }));

  // One GameClient per component instance. Start with an empty URL
  // — the $effect below installs the real URL on first run and
  // reconnects whenever wsURL changes. This preserves the store
  // subscribers across reactive reruns (vs. replacing the client
  // instance, which would strand subscriptions on the old object).
  const client = new GameClient("");
  // The player-to-player chat UI is still gone (removed in S08.5
  // wave 1 in favour of out-of-band Discord coordination), but the
  // chat store is read again as of S31 sub-PR 8: bot seats announce
  // their improvisations over it, and an announcement nobody can see
  // is not an announcement. BotFeed renders those lines and nothing
  // else. A full chat panel, when it returns, subsumes it.
  const {
    status,
    snapshot,
    lastSeq,
    lastError,
    lastAck,
    actionCount,
    droppedFrames,
    log,
    chat,
    reconnectAttempt,
    rewindNotice,
    usedElsewhere,
  } = client;

  // ADR 0162 §3: a DM's link opens the table by its address, often in a
  // browser that is signed in but not seated here (a phone). Take the
  // person's own seat first; the socket would be refused without it. No
  // seat, or no answer, dials with the session there is.
  let takingSeat = $state(untrack(() => needsOwnSeat(get(session), gameID)));
  onMount(() => {
    if (!takingSeat) return;
    void rejoinTable(gameID)
      .catch(() => {})
      .finally(() => (takingSeat = false));
  });

  // #9243: the removal this page learned of, by the socket or by a request.
  // It outlives the notice, which can be dismissed. A notice already up
  // when the page opened is about another table.
  let removedHere = $state(false);
  const noticeBefore = get(removedNotice) !== "";
  $effect(() => {
    if ($removedNotice !== REMOVED_NOTICE || noticeBefore) return;
    removedHere = true;
    noteViewing(gameID, null);
  });

  $effect(() => {
    // A removed person's session is swapped for their sign-in, which has
    // no way in here.
    if (takingSeat || untrack(() => removedHere)) return;
    client.disconnect();
    client.setURL(wsURL);
    client.connect();
    return () => client.disconnect();
  });

  // A 4001 "admin mode changed" close (ADR 0112 §2 item 5): ask /me
  // first, then reconnect with the binding this session may now hold,
  // or go to the Lobby when the one it held needs admin mode (another
  // seat, the seatless view, a table that isn't yours). Never a blind
  // redial, which the server would refuse forever (lib/ws.ts).
  client.setAdminModeHandler(async () => {
    const verdict = await afterAdminModeChanged(gameID);
    if (verdict === "leave") {
      adminNotice.set(PLAYER_MODE_NOT_YOURS);
      navigate("#/lobby");
    }
    return verdict;
  });

  // #5082, #8860: the browser reports a refused socket as a bare 1006.
  // After a failed dial (or the 1000 that closes a table's sockets) the
  // client asks the server why, and stops on a definite answer. A seat of
  // this person's own is taken back instead, once per drop.
  let unlisted = $state.raw<UnlistedTable | null>(null);
  const refusedDial = new RefusedDial(
    untrack(() => gameID),
    (t) => {
      unlisted = t;
      // This browser drafted here, though not from this tab.
      if (!matchDraft && t.draftID && storedDraftSeat(t.draftID)) {
        rememberDraftMatch(gameID, t.draftID);
        matchDraft = t.draftID;
      }
    },
  );
  client.setRefusalCheck((refused) => refusedDial.why(refused));
  $effect(() => {
    if ($status === "connected") refusedDial.arm();
  });
  // #9242: whoever is here without a seat is noted, for when this
  // browser's session has moved on and no longer says so.
  $effect(() => {
    if ($status !== "connected" || !sess || removedHere) return;
    const here = (sess.gameID ?? sess.principal.game_id) === gameID;
    if (here) noteViewing(gameID, sess.principal.role === "spectator" ? "watch" : null);
    else if (isAdminSession(sess)) noteViewing(gameID, "admin");
  });
  // What the connection banner says of a practice game or a draft match.
  const shownStatus = $derived(removedHere ? "removed" : $status);
  const place = $derived.by<TablePlace>(() => {
    if ($practiceTable?.gameID === gameID || unlisted?.practice || wasPracticeGame(gameID)) {
      return { kind: "practice" };
    }
    if (matchDraft) {
      return {
        kind: "match",
        draftHref: draftHash(matchDraft),
        // Read again at each change: another tab may have left the draft.
        draftSeat: dialingStopped(shownStatus) && storedDraftSeat(matchDraft) !== null,
      };
    }
    return { kind: unlisted?.draftID ? "match" : "table" };
  });
  onDestroy(() => refusedDial.leave());
  function retryConnection(): void {
    refusedDial.arm();
    client.retryNow();
  }

  // Dev tools (ADR 0023). Every tool is gated inside DevDock on its
  // own feature flag; this route only needs to know whether ANY of
  // them is live so it can decide to mount the dock at all.
  //
  // Frame recording is wired here rather than in the inspector so
  // capture survives opening and closing the panel — the frames you
  // want are usually the ones from just before you thought to look.
  // On a production build it resolves false once and never allocates
  // a FrameRecord.
  const showFrameInspector = devFeature("frame_inspector");
  const showCardSpawner = devFeature("card_spawn");
  const showSeatSwap = devFeature("seat_swap");
  const showReplayScrubber = devFeature("replay_scrubber");
  const showDevDock = $derived(
    $showFrameInspector || $showCardSpawner || $showSeatSwap || $showReplayScrubber,
  );

  // Dev replay scrubber (ADR 0023). When a frame is selected the board
  // renders that past state instead of the live snapshot, and the bar's
  // action controls are withheld — those buttons would mutate the LIVE
  // game while you are looking at history, which is the one way a
  // read-only inspection tool could do damage.
  let replayFrame = $state<ReplayFrame | null>(null);
  let replayIndex = $state<number | null>(null);
  // ADR 0134 §6: bumped by every replay move but a one-frame step
  // forward, so the board primes on what it skipped instead of playing it.
  let replayEpoch = $state(0);
  const replaying = $derived(replayFrame !== null);
  $effect(() => {
    client.setFrameRecording($showFrameInspector);
  });

  // Autoplay-policy unlock. The first pointerdown / keydown anywhere in
  // the window preloads + decodes every sound variant; sounds.ts no-ops
  // after the first call so reruns (new wsURL) are harmless.
  $effect(() => {
    armAudioOnFirstGesture();
  });

  // Report-a-bug affordance (ADR 0017). Probed once per mount: the
  // server says whether it can file GitHub issues; when it can't
  // (CMDCTRL_GITHUB_TOKEN unset) the button never renders — same
  // hide-don't-503 posture as the Discord sign-in button.
  let bugReportAvailable = $state(false);
  // Attachment support is probed alongside the feature flag: a server
  // with a GitHub token but no data dir files text reports fine and
  // can't host screenshots, so the modal hides its picker rather than
  // offering an upload that 503s.
  let bugReportAttachments = $state(false);
  let bugReportOpen = $state(false);
  // Minimize (#4029): the draft stays in lib/bugReportDraft.svelte.ts and
  // the command bar shows a pill that opens it again. Focus goes to the
  // pill, which replaces the form on screen.
  let bugDraftPill = $state<BugReportDraftPill | null>(null);
  function minimizeBugReport(): void {
    bugReportOpen = false;
    void tick().then(() => bugDraftPill?.focus());
  }

  // #720 / #266: the <svelte:boundary> around <Board> below. A throw
  // while rendering the table, or in one of its `$effect`s, used to
  // surface as an uncaught error and leave the board frozen on its
  // last good frame — no message, nothing to press, and a bug report
  // that arrived saying "it froze".
  //
  // The boundary turns that into a recoverable, reported state. Note
  // what it does NOT catch: an event handler, a promise rejection, or
  // anything outside this subtree. Those are still clientErrors.ts's
  // window-level capture, which is why onerror records through the
  // same ring buffer rather than keeping a channel of its own.
  let boardErrorText = $state("");

  function handleBoardError(err: unknown): void {
    boardErrorText = describeThrown(err);
    recordClientError(`board render failed: ${boardErrorText}`);
  }

  function retryBoard(reset: () => void): void {
    boardErrorText = "";
    reset();
  }
  onMount(() => {
    void bugReportConfig().then((cfg) => {
      bugReportAvailable = cfg.enabled;
      bugReportAttachments = cfg.attachments;
    });
  });

  // "Link Discord" (S34 sub-PR 4, from S12.5 #59): a seated player can
  // attach a Discord account to the seat they hold, mid-game included —
  // a guest who signs in becomes that seat's user, and the table sees
  // the new name and avatar at once. Offered only when the server has
  // Discord configured, probed once like the bug-report config.
  let discordEnabled = $state(false);
  onMount(() => {
    void discordAuthEnabled().then((on) => {
      discordEnabled = on;
    });
  });

  // settings.gameplay.confirmExit also covers the browser-level
  // close-tab / hard-refresh case via beforeunload. Returning a
  // string from the handler triggers the browser's native confirm
  // dialog (text is browser-controlled — the string we return is
  // ignored in modern browsers but the non-empty return value still
  // arms the prompt). Only installed while the gate is on AND the
  // game is live, so an idle lobby tab doesn't ask "really leave?".
  onMount(() => {
    const handler = (e: BeforeUnloadEvent) => {
      if (
        $settings.gameplay.confirmExit &&
        view?.state === "active" &&
        !viewerEliminated &&
        !gameEnded
      ) {
        e.preventDefault();
        return "Leave this game?";
      }
      return undefined;
    };
    window.addEventListener("beforeunload", handler);
    return () => window.removeEventListener("beforeunload", handler);
  });

  // settings.gameplay.passMode + settings.gameplay.stepStops
  // (S13): when the viewer holds priority on an empty stack, auto-
  // pass unless the current step is one they opted to stop on. The
  // pre-S13 behaviour was "auto-pass through opponents' turns only";
  // S13 generalises that to "auto-pass through every step the user
  // hasn't pinned." Active-turn stops default-on for the main phases
  // and combat declarations, so the active player still gets stopped
  // for their plays even in Smart mode.
  // S13.6: autopass mode is a session-scoped toggle, called Skip to
  // my turn since ADR 0143 §4.2 ("pass for me until my turn"). It
  // stays on until the viewer clicks it again or their own precombat
  // main comes round, whichever is first. When on, it overrides
  // settings.passMode and the stepStops grid and passes every window,
  // response or not (#3316); only a choice the viewer owes stops it
  // (rule 1). It does NOT override a
  // manual one-time pin (#526) — see autopassDecision.ts for the
  // full precedence and why. The effect still requires the viewer to
  // actually hold priority (so we don't spam the server with "you do
  // not hold priority" rejections on opponents' turns — the toggle
  // is ambient intent, not a manual pass loop).
  //
  // The gate chain itself lives in lib/autopassDecision.ts: it is
  // priority logic a player relies on mid-game, it had a precedence
  // bug in it for four sprints (#526), and it was untestable while
  // it sat inline in this effect. This effect now does the reactive
  // reads and owns the two side effects (send the pass, disarm the
  // toggle); the module decides.
  let autopassEnabled = $state(false);
  // #10109: No interaction, rule 4b. On until the player presses it again:
  // no turn ends it, only a new game or another device taking over.
  let noInteraction = $state(false);
  // #10138: the resolution chain so far, for rule 6's repeated triggers.
  // Folded from every frame's stack before the gates are read ($effect.pre
  // below); raw, since it is replaced whole and never mutated.
  let stackChain = $state.raw<StackChain>(EMPTY_CHAIN);
  // #9321: the first main phase Skip to my turn was pressed in, if it was.
  // In the viewer's own, rule 2 must not switch it straight back off.
  let skipPressedIn = $state<TurnMark | null>(null);
  // #9316, ADR 0143 §2.5 rule 4: End turn, running for `player` for the
  // rest of the turn it was pressed in. Like the toggle above it is the
  // client's own passing, because only the client knows what stops it: the
  // viewer's pins, their hold, and what they count as a response. Session
  // state, as those are: a reload ends it, with the pins it would obey.
  let endTurnRun = $state<{ turn: TurnMark; player: string } | null>(null);
  let lastAutoPassedSeq = $state(-1);

  // #1307 timed bluff, and ADR 0119 §2's stack hold: both are an
  // automatic pass that waits. Plain (non-reactive) on purpose: the
  // timer is a side effect of the decision, not an input to it. `seq`
  // is the frame the wait was armed on, so a re-run on the same frame
  // keeps the same delay; `sent` is the client's action count at that
  // moment, so any action the viewer sends in the meantime calls the
  // pass off; `kind` says which line the action dock shows.
  type PassWait = "bluff" | "hold";
  let pendingPass: {
    seq: number;
    sent: number;
    kind: PassWait;
    timer: ReturnType<typeof setTimeout>;
  } | null = null;
  let latestGates: AutopassGates | null = null;

  // ADR 0119 §2: when this client first saw each item on the stack.
  // Plain, like pendingPass; refreshed on every frame by the autopass
  // effect below, which prunes the items that have left.
  let stackSeen = new Map<string, number>();
  // #9315: the pick auto-pass last waited for. Plain, like stackSeen.
  let pickMark: PickMark | null = null;

  // holdLeft is the rest of the stack hold for the current frame.
  function holdLeft(now: number): number {
    return stackHoldRemainingMs({
      view,
      viewerID: autopassSeatID,
      firstSeen: stackSeen,
      // ADR 0143 §2.6: the table's pace sets the hold for everyone.
      holdMs: stackHoldMsForPace(tableSettingsOf(view).bot_pace),
      now,
    });
  }

  function cancelPassTimer(): void {
    if (pendingPass) clearTimeout(pendingPass.timer);
    pendingPass = null;
  }
  function setPassStatus(kind: PassWait | null, passesAt = 0): void {
    setBluffStatus(kind === "bluff" ? { manual: false, passesAt } : null);
    setStackHoldStatus(kind === "hold" ? { passesAt } : null);
  }
  function cancelPendingPass(): void {
    cancelPassTimer();
    setPassStatus(null);
  }

  // #3343: the ONE place the client sends pass_priority. Every pass goes
  // through here with a reason, which lands in the client log line a bug
  // report attaches. `notice` is true for a pass the client decided on
  // its own (autopass, a timed bluff, a stack hold): it also raises the
  // dock chip "Passed for you: <reason>" with its Undo. A pass that is
  // the second half of the player's own click (Attack with N, No blocks)
  // or a click on Next logs its reason and raises no chip.
  let passNotice = $state<PassNotice | null>(null);
  // The frames the client passed with by itself. The server refuses one when
  // the table moved first, say a trigger asked for a choice. The player did
  // nothing, so there is nothing to tell them: the prompt is on screen, and
  // the next snapshot decides again. Read only when an error arrives.
  const autoPassFrames = new Set<string>();
  // Only a pass the client made by itself is refused with these two codes.
  const autoPassRefused = $derived(
    $lastError?.code === ErrorCode.UsedElsewhere ||
      $lastError?.code === ErrorCode.StaleSeq ||
      (!!$lastError?.replyTo && autoPassFrames.has($lastError.replyTo)),
  );
  // The last pass sent, whoever decided it. Plain: read only on a press.
  let passFrame: string | null = null;
  // #8909: `automatic` marks a pass the player did not press for itself, so
  // their Undo takes it back with the move it followed (ADR 0009).
  // `unasked` is true for a pass no click asked for, chip or not.
  function sendPass(
    player: string | undefined,
    reason: string,
    notice: boolean,
    automatic = notice,
    unasked = notice,
  ): string | null {
    // #8774: a pass the client decided on names the snapshot it decided
    // on, so with the seat open on two devices the slower one's pass is
    // refused instead of passing whatever window has opened since. The
    // server also refuses it if another device is in use (#9317).
    const ifSeq = unasked ? $lastSeq : undefined;
    const frame = client.sendAction(
      "pass_priority",
      player,
      automatic ? { automatic: true } : undefined,
      reason,
      ifSeq,
    );
    if (frame) passFrame = frame;
    if (notice && frame) {
      autoPassFrames.add(frame);
      passNotice = { frame, reason, actionsSent: client.actionsSent };
    }
    return frame;
  }

  // After a reconnect, an automatic pass the old socket lost is decided
  // again, even on the frame it was first decided on: that frame is what
  // the table is still waiting on. One that did land moved the seq, and its
  // ifSeq keeps a second from passing a later window. The chip saying it
  // passed goes with it.
  $effect(() => {
    const dropped = $droppedFrames;
    if (!dropped) return;
    lastAutoPassedSeq = -1;
    untrack(() => {
      if (passNotice && dropped.has(passNotice.frame)) passNotice = null;
    });
  });

  // #9317: of a seat's several tabs or devices, only the one a person used
  // last passes. When this one stops being it, Skip to my turn and End turn
  // go off: they must not start up again under a later click. When it is
  // the one again, the frame it left to the other is decided afresh.
  $effect(() => {
    if ($usedElsewhere) {
      untrack(() => {
        autopassEnabled = false;
        noInteraction = false;
        endTurnRun = null;
        clearStackRun();
      });
    } else {
      lastAutoPassedSeq = -1;
    }
  });
  // Taken over by a click or a key while the viewer has priority: the other
  // device was holding it, or about to pass, and what it held for is not
  // known here. So it is the player's until they act, as after an undo.
  onMount(() =>
    onUse(window, () => {
      if (!client.noteUse() || !autopassHasPriority) return;
      undoneAt = { frame: "", sent: client.actionsSent, seq: $lastSeq };
    }),
  );

  // armTimedPass starts the countdown for this frame, once per kind.
  function armTimedPass(kind: PassWait, delayFor: () => number): void {
    const seq = $lastSeq;
    if (seq === lastAutoPassedSeq) return;
    if (pendingPass?.seq === seq && pendingPass.kind === kind) return;
    cancelPassTimer();
    const delay = delayFor();
    pendingPass = {
      seq,
      sent: client.actionsSent,
      kind,
      timer: setTimeout(firePendingPass, delay),
    };
    setPassStatus(kind, Date.now() + delay);
  }

  // firePendingPass is the end of a timed bluff or a stack hold. It
  // passes only if nothing moved while it waited: the same frame, no
  // pass already sent for it, no action from the viewer, and the
  // decision still says pass (or a timed bluff). Anything else and the
  // window belongs to the player.
  function firePendingPass(): void {
    const p = pendingPass;
    pendingPass = null;
    setPassStatus(null);
    if (!p) return;
    const seq = $lastSeq;
    if (seq !== p.seq || seq === lastAutoPassedSeq) return;
    if (client.actionsSent !== p.sent) return;
    // Nothing can be sent now; the reconnect decides again.
    if (actionsDisabled($status)) return;
    if (!latestGates) return;
    const v = autopassDecision(latestGates);
    if (!(v === "pass" || (isBluff(v) && !v.manual))) return;
    // A timer that fired a moment early waits out the rest of the hold.
    const left = holdLeft(Date.now());
    if (left > 0) {
      pendingPass = { ...p, timer: setTimeout(firePendingPass, left) };
      setPassStatus(p.kind, Date.now() + left);
      return;
    }
    lastAutoPassedSeq = seq;
    sendPass(autopassPlayer, timedPassReason(p.kind, v, latestGates), true);
  }

  onMount(() => {
    // The in-game bluff switch starts from the settings each game.
    initBluffArmed($settings.gameplay);
    setPassStatus(null);
  });
  onDestroy(cancelPendingPass);

  // #9315: the viewer is choosing something for a move they have not sent,
  // or has attackers staged. Its own derived, so the dock's every update
  // does not rebuild the gates.
  const viewerPicking = $derived.by(
    () =>
      pickOpen($dockRequests, $abilityPopover, $manaSourcePicker, $cardMenu) ||
      attackStage.length > 0,
  );

  // #1307: what counts as a response, per the "Stop for" settings.
  const responseCats = $derived.by((): ResponseCategories => {
    const gp = $settings.gameplay;
    return {
      counter: gp.respondCounterspells,
      instant: gp.respondInstants,
      // #2877: a value instant on an opponent's stack item.
      valueInstant: gp.respondValueInstants,
      ability: gp.respondAbilities,
      untargeted: gp.respondUntargetedAbilities,
      // #2861: turning a creature face up, and the other special actions.
      faceUp: gp.respondTurnFaceUp,
      special: gp.respondOtherSpecialActions,
    };
  });

  // The gates and the verdict are derived, not computed inside the
  // effect below, because ADR 0105 §3 reads the verdict too: a frame
  // smart autopass is about to pass shows no highlights.
  //
  // ADR 0167 §9: while the viewer plays another seat's turn, autopass
  // runs for whichever of their two seats holds priority, as "me", with
  // the viewer's own stops (`autopassSeatID`, `autopassView`). A
  // controlled viewer passes nothing: the turn is not theirs to play.
  const autopassGates = $derived.by((): AutopassGates => {
    const view = autopassView;
    const viewerID = autopassSeatID;
    const viewerHasPriority = autopassHasPriority;
    const viewerIsActive = autopassIsActive;
    const realViewerID = sessionSeatID;
    const step = view?.turn?.step;
    const gp = $settings.gameplay;
    const cats = responseCats;
    const kw = keyWindow(view, viewerID);
    const respond = hasResponse(view, viewerID, cats);
    return {
      viewerHasPriority,
      // ADR 0177 §6: a bot playing the viewer's seat passes for it, and
      // the server refuses the viewer's own pass until they take it back.
      tableBusy:
        mulligansOpen || gameEnded || viewerEliminated || !!controlledBy || !!viewerSeat?.stand_in,
      // Never auto-pass while the viewer has an open choice to make
      // (e.g. an optional trigger's yes/no prompt). The choice
      // persists server-side regardless, but auto-passing here would
      // race the modal and let priority slip away before the player
      // answers. ADR 0167: for either of their two seats.
      // #8786: nor while the table waits for anyone else's answer. The
      // server refuses that pass; the next frame decides again.
      hasPendingChoice:
        tableHeld(view) ||
        !!view?.pending_choices?.some((c) => c.chooser === viewerID || c.chooser === realViewerID),
      // #328: never auto-pass a declare-blockers window the viewer
      // can actually block in. Declining to block is legal — an
      // explicit pass is how you decline — but a human has to be the
      // one who does it, and a skipped block cannot be undone.
      owesBlockDecision: owesBlockDecision(view, viewerID),
      // #1571: nor a declare-attackers window with a creature the
      // server marks must_attack — the pass would be refused. #4154:
      // nor a declaration another player is choosing for this seat, or
      // whose attackers they chose: a pass there finishes or declines
      // that declaration, which a person decides.
      owesAttackRequirement:
        owesAttackRequirement(view, viewerID) || owesChosenDeclaration(view, viewerID),
      // #3490: nor a pass-closed free cast the viewer can make now.
      owesFreeCast: owesFreeCast(view, viewerID),
      // #6859: nor a revealed miracle's cast, which the next pass ends.
      owesMiracleCast: owesMiracleCast(view, viewerID),
      // #628 (CR 732): the server has spotted a trigger loop and
      // suspended AUTOMATIC passing for the whole table. The "next"
      // button still passes by hand.
      loopSuspended,
      // ADR 0193 (#4736): the viewer is demonstrating a loop by hand —
      // armed, recording, or ready and needing priority to propose.
      loopDemo:
        !!view?.loop_recording &&
        view.loop_recording.recorder === realViewerID &&
        view.loop_recording.status !== "proposed",
      // ADR 0253 (#10139): a mandatory loop the server runs to its end.
      loopRunning: loopCycleRunning(view),
      undoneHere:
        undoneAt !== null &&
        $actionCount === undoneAt.sent &&
        $lastError?.replyTo !== undoneAt.frame,
      tookOver: undoneAt?.frame === "",
      // #9315: nor under a pick for a move they have not sent.
      picking: viewerPicking,
      step,
      autopassToggle: autopassEnabled,
      noInteraction,
      // #10138: Stop here (rule 3b), Resolve all and the pile above a
      // Stop here mark (rule 4c), and repeated triggers (rule 6).
      ...stackRunGates(view, viewerID),
      skipPressedHere: inMarkedTurn(skipPressedIn, view),
      endingTurn: endTurnLive && endTurnRun?.player === viewerID,
      viewerIsActive,
      // Read via the $manualStops subscription (not the non-reactive
      // hasManualStop helper) so unpinning while holding priority
      // re-runs this effect and resumes auto-pass immediately rather
      // than on the next snapshot.
      manualStop: !!step && $manualStops.has(step as StepID),
      passMode: gp.passMode,
      stackEmpty: stackEmpty(view),
      holdPriority: $holdPriority,
      autoPassOwnStack: $settings.gameplay.autoPassOwnStack,
      ownsEveryStackItem: ownsEveryStackItem(view, viewerID),
      // #6523: the viewer's own trigger on top holds #323's carve-out
      // when matchedResponse says they can answer it.
      topIsOwnTrigger: topIsOwnTrigger(view, viewerID),
      // The two combat damage steps share one stop (turn.ts
      // `stopKeyFor`): a stop on combat damage stops on the
      // first-strike step too, which is the window a player who asked
      // to see damage most wants.
      // ADR 0143 §2.3: the column for whoever is active.
      stepStop: stepStopFor(gp, step, viewerIsActive),
      stepStopsOnlyWhenCanAct: gp.stepStopsOnlyWhenCanAct,
      hasResponse: respond,
      hasPlay: hasPlay(view, viewerID, cats),
      // #4734: rule 7's new clause. A move the server marked
      // answers_now: true in an enabled category holds any empty-stack
      // window, not only the key windows.
      matchedResponse: hasMatchedResponse(view, viewerID, cats),
      // #2877: only for the pass chip's wording, never the verdict.
      heldValueInstant:
        !respond &&
        !cats.valueInstant &&
        !stackEmpty(view) &&
        hasResponse(view, viewerID, { ...cats, valueInstant: true }),
      // #4734: likewise, a held answer the server says fits nothing here.
      heldUnmatchedAnswer: !respond && hasUnmatchedAnswer(view, viewerID, cats),
      // ADR 0118 owner decision 8: stop if the engine may be wrong.
      engineMayMissMana: engineMayMissMana(view, viewerID),
      combatWindow: kw.combat,
      oppEndWindow: kw.oppEnd,
      // #1307: a bluff needs the setting AND the in-game switch.
      bluffCounter: gp.bluffCounterspell && $bluffArmed,
      bluffInstant: gp.bluffInstant && $bluffArmed,
      bluffManual: gp.bluffMode === "manual",
    };
  });
  const autopassVerdict = $derived(autopassDecision(autopassGates));

  // #10138: the gates the tall-stack controls add. A pass-through stops
  // for an opponent's new spell or ability (stackRun.ts opponentActedSince):
  // Resolve all turns off for it (syncStackRun), and the pile above a Stop
  // here mark waits until it has resolved.
  function stackRunGates(
    v: GameView | null | undefined,
    viewerID: string | null,
  ): Pick<
    AutopassGates,
    "stackStopOnTop" | "resolvingThrough" | "resolveAll" | "repeatTrigger" | "topTargetsViewer"
  > {
    const items = v?.stack_items ?? [];
    const marks = stopHereOn($stackStops.ids, items);
    const run = $resolveAllRun;
    const resolveAll = !!run && !opponentActedSince(run.baseline, items, viewerID);
    const toStop = marks.below && !opponentActedSince($stackStops.baseline, items, viewerID);
    return {
      stackStopOnTop: marks.onTop,
      resolvingThrough: resolveAll || toStop,
      resolveAll,
      repeatTrigger: repeatOnTop(stackChain, items),
      topTargetsViewer: topTargetsViewer(v, viewerID),
    };
  }

  // The client passes this window with no press: at once, or when a timed
  // bluff or a stack hold ends. The background-tab signal stays off for it.
  const willPassItself = $derived(
    autopassVerdict === "pass" || (isBluff(autopassVerdict) && !autopassVerdict.manual),
  );
  // #9320: why it stopped, for the dock. Opening a pick is not a new stop,
  // as for the cues below (#9315).
  // #9317: where another device auto-passes, nothing here was stopped; "" takes
  // down the line about the last pass.
  const stopLine = $derived(
    $usedElsewhere
      ? ""
      : autopassStopLine({ ...autopassGates, picking: false }, (matchedOnly) =>
          responseCards(autopassView, autopassSeatID, responseCats, matchedOnly),
        ),
  );

  // #2853: the hold toggle holds one stack. Once the stack it was on
  // for has emptied, it turns itself off. The hold only matters on a
  // non-empty stack, so clearing it on the empty frame changes no
  // verdict on that frame.
  // #9319: it, the pins, Skip to my turn and End turn end with the game
  // they were set in. The next game of a match keeps this page open, and
  // its id, and counts its turns from the start.
  $effect(() => {
    if ($snapshot && noteGameForStops(`${gameID}/${$snapshot.match?.game ?? 1}`)) {
      autopassEnabled = false;
      noInteraction = false;
      endTurnRun = null;
      clearStackRun();
      stackChain = EMPTY_CHAIN;
    }
    if (noteStackForHold(stackIsLive(view), highestSeq(view?.log))) sayToggle("Hold off");
  });

  $effect(() => {
    const gates = autopassGates;
    const gp = $settings.gameplay;
    latestGates = gates;
    const verdict = autopassVerdict;
    void $droppedFrames; // a reconnect decides again
    const elsewhere = $usedElsewhere;

    // ADR 0119 §2: note the frame's stack before anything decides, so
    // an item's hold is measured from the first frame that showed it,
    // whoever held priority then.
    const now = Date.now();
    stackSeen = noteStackSeen(stackSeen, view, now);
    const hold = holdLeft(now);
    // #9315: a cancelled pick starts the wait afresh, Skip to my turn's too,
    // so the pass it stopped does not go off the moment it closes.
    const pick = {
      open: !!gates.picking,
      seq: $lastSeq,
      sent: client.actionsSent,
      now,
      held: gates.holdPriority,
    };
    pickMark = gates.viewerHasPriority ? notePick(pickMark, pick) : null;
    if (elsewhere) {
      // #9317: the other device decides, a wait already running here too.
      cancelPendingPass();
      return;
    }
    const pickWait = pickWaitMs(pickMark, pick);
    // #10109: No interaction does not wait either: the wait is when hold
    // can still be pressed, and the player asked to be passed through.
    // #10138: nor do Resolve all and a repeated trigger.
    const skips = passesWithoutWait(gates);
    const wait = Math.max(skips ? 0 : hold, pickWait);
    if (pickWait === Infinity && (verdict === "pass" || (isBluff(verdict) && !verdict.manual))) {
      cancelPendingPass();
      return;
    }

    if (isBluff(verdict)) {
      if (verdict.manual) {
        // A manual bluff is a hold the action dock labels; next is
        // the pass.
        cancelPassTimer();
        setStackHoldStatus(null);
        setBluffStatus({ manual: true });
      } else {
        // A timed bluff and the stack hold end in the same pass: the
        // longer of the two waits, not their sum.
        armTimedPass("bluff", () =>
          combinedPassDelayMs(bluffDelayMs(gp.bluffDelayMinMs, gp.bluffDelayMaxMs), wait),
        );
      }
      return;
    }
    if (verdict === "pass" && wait > 0) {
      // ADR 0119 §2: someone else's item has not been up for the hold
      // yet. Wait out the rest; `next` still passes at once. Skip to
      // my turn does not wait (#3316): it resolves everything it can.
      // End turn does, as Smart: the wait is when hold can still be pressed.
      armTimedPass("hold", () => wait);
      return;
    }
    cancelPendingPass();

    if (verdict === "hold") return;
    if (verdict === "clear-toggle") {
      // S13.6 safety belt, built in since ADR 0143 §4.2: Skip to my
      // turn clears itself the
      // first time the cursor enters the viewer's own precombat_main
      // — so a forgotten toggle never skips your turn. There is no
      // setting that keeps it on (autopassPersistThroughTurns went at
      // settings v27). The
      // clear happens INSTEAD of a pass, so the toggle going off
      // means the cursor holds for the viewer's turn.
      autopassEnabled = false;
      return;
    }

    // Dedupe by snapshot seq so we don't fire twice on the same
    // priority window if the effect re-runs for an unrelated reason
    // before the next snapshot lands.
    const seq = $lastSeq;
    if (seq === lastAutoPassedSeq) return;
    lastAutoPassedSeq = seq;
    sendPass(autopassPlayer, autopassReason(gates), true);
  });

  // #8909: the viewer's last undo, until they act again: how many actions
  // had been sent by then, and the frame it was sent on. While it stands,
  // auto-pass leaves the priority it gave back alone. Before, the client
  // passed again on the undo's own frame, so taking back an automatic pass
  // changed nothing and spent the turn's undo.
  let undoneAt = $state<{ frame: string; sent: number; seq: number } | null>(null);
  // It ends with that priority: once a later frame shows the viewer
  // without it, the next window is a new one.
  $effect(() => {
    const seq = $lastSeq;
    if (undoneAt && seq !== undoneAt.seq && !autopassHasPriority) undoneAt = null;
  });

  function toggleAutopass(): void {
    // Skip to my turn is the player asking for passes again.
    undoneAt = null;
    pickMark = null;
    autopassEnabled = !autopassEnabled;
    skipPressedIn = view?.turn?.step === "precombat_main" ? markTurn(view) : null;
    // The later press wins: Skip to my turn passes what End turn stops for.
    if (autopassEnabled) endTurnRun = null;
  }

  // #10138: Resolve all, from its key; the stack panel presses the store
  // itself (stackRunState.ts).
  function pressResolveAll(): boolean {
    return toggleResolveAll(autopassView?.stack_items ?? []);
  }
  // Like Skip to my turn, turning it on is the player asking for passes,
  // from the key or the panel.
  let resolveAllWasOn = false;
  $effect(() => {
    const on = $resolveAllRun !== null;
    if (on && !resolveAllWasOn) {
      untrack(() => {
        undoneAt = null;
        pickMark = null;
      });
    }
    resolveAllWasOn = on;
  });

  function toggleNoInteraction(): boolean {
    // Like Skip to my turn, pressing it is the player asking for passes.
    undoneAt = null;
    pickMark = null;
    noInteraction = !noInteraction;
    return noInteraction;
  }

  // S13.6: consume manual one-time stops. When the snapshot step
  // advances away from a pinned step, clear the pin — the whole
  // point of "one-time" is that the next cycle of that step isn't
  // held unless re-pinned. No-op for any step that wasn't pinned.
  let lastStep = $state<string | null>(null);
  $effect(() => {
    const step = view?.turn?.step ?? null;
    if (step === lastStep) return;
    if (lastStep) consumeManualStop(lastStep);
    lastStep = step;
  });

  // sendAction is a thin shim over GameClient.sendAction that the
  // Board passes to its child components for interactive mutations.
  // Bound at module scope so session changes (logout + re-login) pick
  // up the new viewer ID via the closure on `client`.
  //
  // S15: cast_spell actions get the viewer's gameplay.strictMana
  // preference auto-stamped onto the params unless the caller has
  // already set `strict` (e.g. the override toast injects
  // force_cast=true and we want to skip the auto-stamp on that
  // path). #1296: a catalog activate_ability is stamped from the same
  // setting (strict + auto_tap), so an equip is charged like a cast;
  // see manaEnforcement.ts. Other action types pass through unchanged.
  // lastCastByCardID stashes the most recent cast_spell payload per
  // instance_id so retry dispatchers (castAnyway after insufficient_mana,
  // confirmAutoTap) can replay the ORIGINAL payload with added flags.
  // Fixes a bug where re-firing a cast with force_cast=true dropped the
  // user's already-picked target[s] / modes / x_value / distribution,
  // leaving the spell to resolve as a silent no-op.
  const lastCastByCardID = new Map<string, Record<string, unknown>>();
  // #3855: the last cast_spell or activate_ability per card (the spell,
  // or the ability's source), so a paper_payment_required refusal can be
  // answered by re-sending that same action with `paper_payment`.
  const lastPayableByCardID = new Map<
    string,
    { type: "cast_spell" | "activate_ability"; params: Record<string, unknown> }
  >();

  const sendAction = (type: ActionType, params?: unknown, player?: string): void => {
    // ADR 0167 §9: while another player plays the viewer's turn, the
    // board is the viewer's to watch, not to act on (CR 723.5): the
    // server would refuse everything but a concession.
    if (controlledBy && type !== "concede") return;
    // Acting ends a bluff or a stack hold: the viewer has taken the
    // window.
    cancelPendingPass();
    // #1296: activate_ability is stamped too — see manaEnforcement.ts.
    if (type === "cast_spell" || type === "activate_ability" || type === "activate_mana_ability") {
      params = stampManaEnforcement(
        type,
        (params ?? {}) as Record<string, unknown>,
        $settings.gameplay.strictMana,
      );
    }
    if (type === "cast_spell") {
      // Stash by instance_id so retry paths can replay targets etc.
      const stash = params as Record<string, unknown>;
      const instanceID = stash.instance_id;
      if (typeof instanceID === "string") {
        lastCastByCardID.set(instanceID, { ...stash });
        lastPayableByCardID.set(instanceID, { type, params: { ...stash } });
      }
    }
    if (type === "activate_ability") {
      const stash = (params ?? {}) as Record<string, unknown>;
      const sourceID = stash.source_card_id;
      if (typeof sourceID === "string") {
        lastPayableByCardID.set(sourceID, { type, params: { ...stash } });
      }
    }
    // #672: pulling a creature out of combat must not let smart
    // auto-pass close the window the correction was made in.
    if (type === "remove_from_combat") holdCombatWindow(view);
    // ADR 0167 §9: a rules action from a board playing as another seat
    // is that seat's, unless the caller named a player.
    if (player === undefined && actingPlayer && actsForSeat(type)) player = actingPlayer;
    client.sendAction(type, player, params);
  };

  // S15: insufficient-mana override prompt (a request in the action
  // dock since ADR 0111 PR 4; it was a strip toast). Subscribes to the
  // GameClient's lastError store; when an `insufficient_mana` frame
  // lands, we capture the missing list + card_id so the override
  // banner can surface "Cast anyway" — clicking re-fires the cast
  // with `force_cast: true` (which the server treats as a permissive
  // proceed without touching the pool). Cleared when the next
  // snapshot or non-mana error arrives. lastError is already
  // destructured at the top of this script from the GameClient.
  //
  // ADR 0118 §1: `autoTapped` is read from the refused payload, not
  // from the setting. A cast that already had auto_tap (every clicked
  // cast under strict) found no plan, so the request drops "Auto-tap &
  // cast" and Cancel becomes its primary.
  let manaOverride = $state<{ cardID: string; missing: string[]; autoTapped: boolean } | null>(
    null,
  );
  $effect(() => {
    const err = $lastError;
    if (!err) {
      manaOverride = null;
      return;
    }
    if (err.code !== "insufficient_mana" || !err.cardID) {
      manaOverride = null;
      return;
    }
    manaOverride = {
      cardID: err.cardID,
      missing: err.missing ?? [],
      autoTapped: lastCastByCardID.get(err.cardID)?.auto_tap === true,
    };
  });
  // ADR 0093 Decision 5: a stale ability ref. The row the player
  // clicked moved because a granted ability appeared or vanished since
  // the snapshot they clicked on — the board has already changed and
  // the newer snapshot is the one on screen. Close whatever surface was
  // built from the old one (the anchored mana picker, the card menu) so
  // the next click is made against the current rows, and say so plainly
  // in the rejected toast (staleAbilityRefToast below).
  const staleAbilityRef = $derived(isStaleAbilityRefError($lastError?.message));
  $effect(() => {
    if (!staleAbilityRef) return;
    closeManaSourcePicker();
    closeAbilityPopover();
    closeCardMenu();
  });
  function castAnyway(): void {
    if (!manaOverride) return;
    const cardID = manaOverride.cardID;
    manaOverride = null;
    // Replay the original cast payload so targets / modes / X /
    // distribution survive the retry. Fallback to a bare payload
    // if the stash is missing (shouldn't happen — cast_spell
    // always stashes before the error round-trip).
    const prev = lastCastByCardID.get(cardID) ?? { instance_id: cardID };
    sendAction("cast_spell", { ...prev, strict: true, force_cast: true }, actingID ?? undefined);
  }
  function dismissManaOverride(): void {
    manaOverride = null;
    client.lastError.set(null);
  }

  // #3855 (ADR 0068 amendment 2026-10-15): a waived payment something on
  // the table reads comes back as paper_payment_required. The picker
  // stays up until it is answered or cancelled — it is not cleared with
  // the error toast's timer, because nothing was cast yet.
  let paperPrompt = $state<{
    cardID: string;
    type: "cast_spell" | "activate_ability";
    prompt: PaperPaymentPrompt;
  } | null>(null);
  $effect(() => {
    const err = $lastError;
    if (!err || err.code !== "paper_payment_required" || !err.cardID || !err.paperPayment) return;
    const prev = lastPayableByCardID.get(err.cardID);
    if (!prev) return;
    paperPrompt = { cardID: err.cardID, type: prev.type, prompt: err.paperPayment };
  });
  function answerPaperPayment(payment: PaperPayment): void {
    if (!paperPrompt) return;
    const prev = lastPayableByCardID.get(paperPrompt.cardID);
    paperPrompt = null;
    client.lastError.set(null);
    if (!prev) return;
    sendAction(prev.type, withPaperPayment(prev.params, payment), actingID ?? undefined);
  }
  function cancelPaperPayment(): void {
    paperPrompt = null;
    client.lastError.set(null);
  }

  // S15 sub-PR 5 auto-tap-and-cast modal driver. autoTapCardID
  // doubles as the open / closed state — when null, the modal is
  // closed; when set, AutoTapPreviewModal mounts and fetches the
  // preview for that card. The "Auto-tap & cast" button on the
  // insufficient-mana dock request is the canonical entry point; the
  // dismiss button (and ESC inside the modal) closes it.
  let autoTapCardID = $state<string | null>(null);
  // #696: the preview has to price the cast the confirm button will
  // replay, not the card's printed cost — so the stashed payload's
  // source zone, alternative cost, optional costs, convoke taps and
  // face are read back out of the same stash confirmAutoTap replays.
  const autoTapCastParams = $derived(
    castPreviewParamsFromPayload(autoTapCardID ? lastCastByCardID.get(autoTapCardID) : undefined),
  );
  function openAutoTap(): void {
    if (!manaOverride) return;
    autoTapCardID = manaOverride.cardID;
    manaOverride = null;
  }
  function confirmAutoTap(lockedSources: string[]): void {
    if (!autoTapCardID) return;
    const cardID = autoTapCardID;
    autoTapCardID = null;
    // Same replay-original-payload pattern as castAnyway — the
    // auto-tap retry path also dropped targets until this fix.
    const prev = lastCastByCardID.get(cardID) ?? { instance_id: cardID };
    sendAction(
      "cast_spell",
      { ...prev, strict: true, auto_tap: true, locked_sources: lockedSources },
      actingID ?? undefined,
    );
  }
  function cancelAutoTap(): void {
    autoTapCardID = null;
  }

  function back(): void {
    // settings.gameplay.confirmExit: guard the manual back-to-lobby
    // button so a misclick doesn't drop a live game. The browser
    // close-tab case is handled separately via beforeunload below.
    // We only prompt while a game is in flight — during the lobby
    // phase (state === "lobby") there's nothing to lose.
    if (
      $settings.gameplay.confirmExit &&
      view?.state === "active" &&
      !viewerEliminated &&
      !gameEnded
    ) {
      // A practice table has no seat to come back to (ADR 0076 §2.2):
      // leaving ends it, and lib/practiceTable.ts puts the player's own
      // settings and session back as the route changes.
      const question = isPracticeGame(gameID)
        ? "Leave the practice game? It ends when you leave."
        : matchDraft
          ? "Leave this match? Your seat stays active: you can come back to it from the draft."
          : "Leave this game? Your seat stays active — you can rejoin from the lobby.";
      if (!confirm(question)) {
        return;
      }
    }
    // A draft's match goes back to its draft, where the next round is
    // (ADR 0222 §6, #5440).
    navigate(matchDraft ? draftHash(matchDraft) : "#/lobby");
  }

  // ---- Turn / priority / quick actions ----

  const view = $derived(replayFrame?.game ?? $snapshot);
  // #187 / ADR 0053: the combat damage beats prime (mark the log seen
  // without cueing it) on their first frame. The board stays mounted
  // across an automatic reconnect and a replay toggle, so this key
  // changes there too: the frames missed or scrubbed past were never
  // watched live and must not replay as live beats. ADR 0134 §6: in the
  // replay scrubber, only a one-frame step forward plays; every other
  // jump bumps replayEpoch and primes (combatBeats.ts replayJumpEpoch),
  // which covers the beats, the strikes, the dice and the linger.
  const beatsPrimeKey = $derived(beatsPrimeKeyOf($status === "connected", replaying, replayEpoch));
  const seats = $derived<PlayerView[]>(view?.seats ?? []);
  const turn = $derived(view?.turn);
  const prioritySeat = $derived(turn?.priority_holder ?? 0);
  const priorityPlayer = $derived(seats[prioritySeat]);
  // Spectators never have a viewerID, regardless of what the session
  // happens to carry. The server's /spectate handler doesn't set
  // player_id, but stale localStorage state, legacy player sessions
  // demoted to spectator, and future code paths that surface a
  // spectator-scoped id all get collapsed here to null so every
  // downstream viewer-action gate (`{#if viewerID}`, `?? undefined`
  // casts, targeting logic) uniformly denies spectators. Cheaper and
  // safer than threading `!isSpectator` through every call site.
  //
  // A session bound to a DIFFERENT table has no seat here either: an
  // admin (ADR 0110 §3) may open any table's socket from their own seat
  // session, and their seat at the other table means nothing at this one.
  const viewerID = $derived(
    sess?.principal.role === "spectator" || (sess?.gameID && sess.gameID !== gameID)
      ? null
      : (sess?.playerID ?? null),
  );
  const viewerSeat = $derived(seats.find((s) => s.id === viewerID) ?? null);
  // #9288: fetched before the cast, so its prompt is read out once, whole.
  $effect(() => fetchDivideTexts(viewerSeat?.hand.cards ?? []));

  // #3342: in a background tab, a table waiting on the viewer shows in the
  // tab title and the favicon; both are put back when it stops holding.
  let docHidden = $state(typeof document !== "undefined" && document.hidden);
  onMount(() => {
    const sync = () => (docHidden = document.hidden);
    document.addEventListener("visibilitychange", sync);
    window.addEventListener("focus", sync);
    return () => {
      document.removeEventListener("visibilitychange", sync);
      window.removeEventListener("focus", sync);
    };
  });
  $effect(() => {
    if (replaying || !shouldSignal(view, viewerID, docHidden, willPassItself)) return;
    return showTurnSignal(document);
  });
  const viewerHasPriority = $derived(viewerID !== null && priorityPlayer?.id === viewerID);
  // The same id under a name the autopass gates can read while they
  // shadow `viewerID` with the seat they pass for.
  const sessionSeatID = $derived(viewerID);

  // ---- Playing as another seat (ADR 0167 §9) ----
  // `viewerID` is who the viewer IS; `actingID` is whom the board acts
  // for. They differ only while the viewer plays another seat's whole
  // turn (Emrakul, the Promised End) and is on that seat's board. Every
  // new call site chooses one: rules actions, the bottom seat, the dock,
  // combat and the legal-action lookup read `actingID`; settings, undo,
  // the menu, concede, fanfare, table management and Discord read
  // `viewerID`. lib/playingAs.ts decides; this only wires it.
  let playingAs = $state<PlayingAsState>(NOT_PLAYING_AS);
  $effect(() => {
    const next = nextPlayingAs(
      untrack(() => playingAs),
      replaying ? null : view,
      viewerID,
    );
    if (next !== untrack(() => playingAs)) playingAs = next;
  });
  // The turn the viewer plays for another seat, and the one another
  // player plays for the viewer (who then decides nothing but to
  // concede, CR 723.6).
  const controlledByMe = $derived(controlledByViewer(view, viewerID));
  const controlledBy = $derived(controllerOfViewer(view, viewerID));
  const actingID = $derived(actingSeatID(view, viewerID, playingAs.pref));
  const actingAsOther = $derived(actingID !== null && actingID !== viewerID);
  // The `player` a rules action from this board carries: the
  // controlled seat while playing as it, nothing (the session's seat)
  // otherwise.
  const actingPlayer = $derived(actingAsOther ? (actingID ?? undefined) : undefined);
  // The frame as the acting seat sees its own moves (lib/playingAs.ts).
  const actingView = $derived(view ? viewForSeat(view, actingID, viewerID) : view);
  const actingHasPriority = $derived(
    actingID !== null && !controlledBy && priorityPlayer?.id === actingID,
  );
  const actingIsActive = $derived(!controlledBy && isActivePlayer(view, actingID));
  // #3999: End turn is closed while the board plays another seat's
  // combat phase: it would walk that seat's turn on past the control.
  const canEndTurn = $derived(actingIsActive && !endTurnClosed(view, viewerID, actingID));
  // #9316: End turn is running, and for the seat this board acts for.
  const endTurnLive = $derived(inMarkedTurn(endTurnRun?.turn, view));
  const endingTurn = $derived(endTurnLive && endTurnRun?.player === actingID);
  // Autopass passes for whichever of the viewer's two seats holds
  // priority, with the viewer's stops (§9 "Auto-pass").
  const autopassSeatID = $derived(
    controlledByMe && priorityPlayer?.id === controlledByMe.controlled
      ? controlledByMe.controlled
      : viewerID,
  );
  const autopassPlayer = $derived(
    autopassSeatID !== null && autopassSeatID !== viewerID ? autopassSeatID : undefined,
  );
  const autopassView = $derived(view ? viewForSeat(view, autopassSeatID, viewerID) : view);

  // #10138: fold this frame's stack into the chain, and keep Resolve all
  // and the Stop here marks in step with it. A pre effect, so it runs before
  // the auto-pass effect (above) reads the gates on the same frame.
  $effect.pre(() => {
    const items = autopassView?.stack_items ?? [];
    const viewerID = autopassSeatID;
    untrack(() => {
      stackChain = noteChain(stackChain, items);
      if (syncStackRun(items, viewerID) === "opponent") {
        sayToggle(`${L.resolveAll} off: an opponent acted`);
      }
    });
  });

  const autopassHasPriority = $derived(
    autopassSeatID !== null && !controlledBy && priorityPlayer?.id === autopassSeatID,
  );
  const autopassIsActive = $derived(!controlledBy && isActivePlayer(view, autopassSeatID));
  // ADR 0167 §4: the sandbox is closed to both players of a controlled
  // turn, so its tools are not offered to either.
  const sandboxClosed = $derived(!!controlledByMe || !!controlledBy);
  const actingSeat = $derived(seats.find((s) => s.id === actingID) ?? null);
  const playingAsLine = $derived(playingAsBanner(view, viewerID, actingID));
  function togglePlayingAsBoard(): void {
    playingAs = togglePlayingAs(playingAs);
  }
  // #4434: the board never switches by itself after the controlled turn
  // begins. When the next decision is owed on the board not shown, the
  // dock offers the jump.
  const handoffOffer = $derived.by(() => {
    const chip = handoffChip(view, viewerID, actingID);
    return chip ? { whose: chip.whose, onJump: togglePlayingAsBoard } : null;
  });

  // #1530, #1968: keep the server's copy of the trigger-order setting in
  // step with Settings. The effect reads the live snapshot, never a
  // replay frame, and sends only when the viewer's own seat disagrees
  // (a change here, a reconnect, a restart). A refused send is forgotten, so the
  // next frame tries again. See triggerOrderPref.ts.
  const triggerOrderPrefState = newTriggerOrderPrefState();
  const autoAnswersPrefState = newAutoAnswersPrefState();
  // #8775: each connection reconciles these two settings afresh, which is
  // what covers a server restored from an older snapshot.
  $effect(() => {
    if ($status !== "connected") return;
    resetTriggerOrderPrefState(triggerOrderPrefState);
    resetAutoAnswersPrefState(autoAnswersPrefState);
  });
  $effect(() => {
    // ADR 0167 §9: a controlled player sends nothing automatically; the
    // server would refuse it (CR 723.5), and the next frame after the
    // turn tries again.
    if (replaying || controlledBy) return;
    const want = triggerOrderPrefToSend(
      triggerOrderPrefState,
      $snapshot,
      viewerID,
      $settings.gameplay.triggerOrder,
    );
    if (want !== null && viewerID) {
      triggerOrderPrefSent(
        triggerOrderPrefState,
        client.sendAction("set_trigger_order_preference", viewerID, { trigger_order: want }),
      );
    }
  });
  $effect(() => {
    triggerOrderPrefRefused(triggerOrderPrefState, $lastError);
  });

  // ADR 0127 §3: the same for the standing answers. The server answers
  // with its copy of the seat's rules (so it works with this tab
  // closed); this sends the synced setting whenever the seat's view
  // disagrees after a change in Settings or on a prompt, or on a new
  // connection. A change another device makes is left alone (#8775).
  $effect(() => {
    if (replaying || controlledBy) return;
    const rules = autoAnswersToSend(
      autoAnswersPrefState,
      $snapshot,
      viewerID,
      $settings.gameplay.autoAnswers,
    );
    if (rules !== null && viewerID) {
      client.sendAction("set_auto_answers", viewerID, { rules });
    }
  });

  // ADR 0105 (#1789): the frame's legal-action lookup, built once per
  // snapshot so every card reads it in O(1), and what the board is
  // allowed to draw from it. Highlights are live while the player has
  // them on and smart autopass is not about to pass this frame (§3);
  // otherwise the board gets the lookup that knows nothing. The gates
  // (greying, disabled buttons) never read this. The one gate that
  // reads the lookup at all, the ability popover's sorcery-speed row
  // gate (sub-PR 3), gets the full `legalActions` as `legalGate`. So do
  // the combat gates (sub-PR 5): attack-with-all's eligible set and
  // which defenders a selected attacker may be pointed at.
  // ADR 0167 §9: the acting seat's moves (the controlled seat's while
  // playing as it).
  const legalActions = $derived(legalActionsOf(view, actingID));
  const legalHighlights = $derived(
    visibleHighlights(
      legalActions,
      highlightsLive($settings.gameplay.highlightLegalActions, autopassVerdict),
    ),
  );
  const viewerIsActive = $derived(isActivePlayer(view, viewerID));
  const viewerEliminated = $derived(viewerSeat?.eliminated === true);
  // #8856: the notice lies over the opponent across the table, so it can
  // be put away. Back in the game (an undo, the next game of a match), it
  // is ready for the next time.
  let eliminatedNoticeClosed = $state(false);
  $effect(() => {
    if (!viewerEliminated) eliminatedNoticeClosed = false;
  });

  // Game-end state. The server names the result on GameView.outcome
  // (ADR 0057): an effect win ends the game with the other seats still
  // seated, so the winner comes from there, and "the one seat left
  // standing" is only the fallback for a view with no outcome.
  const gameEnded = $derived(view?.state === "ended");
  // #628 (CR 732): the server's loop notice. While it stands, nothing
  // on this table passes priority automatically — see the autopass
  // effect above and the banner PhaseDisplay renders under the
  // toggle.
  const loopSuspended = $derived(autopassSuspended(view));
  const loopNotice = $derived(loopNoticeText(view));
  // ADR 0253 (#10139): the loop the server noticed, for the dock's line.
  const loopCycleLine = $derived(loopCycleText(view, viewerID));
  // ADR 0193 (CR 732.2): demonstrate a loop. The dock's control, the
  // recorder's propose sheet (opened once when the loop closes), and the
  // answer to another player's proposal. Only for the viewer's own seat,
  // never while playing another seat's turn.
  const loopState = $derived(
    view ? loopControl(view, viewerID, actingHasPriority && actingID === viewerID) : null,
  );
  // The sheet opens once each time the loop is ready AND the viewer may
  // propose (CR 732.2a: the player with priority), so a ready loop whose
  // recorder lacks priority opens it when they next hold priority.
  let loopProposeOpen = $state(false);
  let loopWasProposable = false;
  $effect(() => {
    const proposable = loopState?.mode === "ready" && loopState.canPropose;
    if (proposable && !loopWasProposable) loopProposeOpen = true;
    if (!proposable) loopProposeOpen = false;
    loopWasProposable = proposable;
  });
  const loopDock = $derived<LoopDockProps | undefined>(
    loopState && viewerID
      ? {
          state: loopState,
          onStop: () => sendAction("loop_record_stop", undefined, viewerID ?? undefined),
          onCancel: () => sendAction("loop_record_cancel", undefined, viewerID ?? undefined),
          onPropose: () => (loopProposeOpen = true),
        }
      : undefined,
  );
  // ADR 0191 (amended 2026-10-19, #3833, #4054): a live right over the cards
  // you own outside the game puts a shortcut in the dock. The sideboard is
  // no pile on the table (its tab is in the zone browser); Wish's "name a
  // card to play" lives here.
  // ADR 0216 §10: the planar die button, at a Planechase table only. The
  // press sends the server's own move (lib/planarDie.ts).
  const planarDie = $derived.by(() => {
    const button = planarDieButton(view, viewerID);
    if (!button) return null;
    return {
      button,
      onPress: () => {
        if (button.params) sendAction("special_action", button.params, viewerID ?? undefined);
      },
    };
  });
  const outsideDockProps = $derived(
    outsideDock(view, viewerID, {
      name: () => sendAction("outside_play", undefined, viewerID ?? undefined),
      // S82 GAP12: name the cards an outside-the-game cost exiles.
      cost: (cardID: string) =>
        sendAction("outside_cost_name", { card_id: cardID }, viewerID ?? undefined),
      open: () => {
        if (!viewerSeat) return;
        openZoneBrowser({
          zoneKind: "sideboard",
          ownerID: viewerSeat.id,
          ownerName: viewerSeat.name,
        });
      },
    }),
  );
  const loopProposal = $derived(view ? loopProposalFor(view, viewerID) : null);
  const loopProposer = $derived(
    seats.find((s) => s.id === loopProposal?.loop_proposal.proposer)?.name ?? "A player",
  );
  const gameOver = $derived(gameOverText(view));
  const winner = $derived(gameOver.winner);
  // #2920: the game-end overlay, until the viewer keeps looking at the board.
  let fanfareDismissed = $state(false);
  const fanfare = $derived(fanfareFor(view, viewerID));

  // Mulligan window: open between Start and the moment everyone has
  // KeptHand. The dialog blocks the viewer's normal toolbar until
  // they commit. The viewer can still see the table, chat, etc.
  const mulligansOpen = $derived(view?.mulligans_open === true);
  // ADR 0121 §1: the opening roll comes first. While it is open the
  // mulligan window is open too (the turn is parked the same way), but
  // no hand has been dealt, so the mulligan sheet and its roll call wait.
  const openingRollOpen = $derived(!!view?.opening_roll);
  // ADR 0222 §3: a best-of-three's score, and the window between two of
  // its games. Both are null at a Commander table and a best-of-one.
  const match = $derived(matchOf(view));
  const sideboarding = $derived(sideboardingOf(view));
  const sideboardPool = $derived(poolOf(sideboarding, viewerID));
  // "Look at the board" sets the sideboarding screen aside; the strip's
  // banner brings it back. Each new window opens on the screen.
  let sideboardingHidden = $state(false);
  $effect(() => {
    if (!sideboarding) sideboardingHidden = false;
  });
  // The play-or-draw choice, held through a lost connection (#9374). It is
  // kept here because the screen can be set aside while it waits. A socket
  // is open before the table's next frame arrives, and until then the
  // board is the one from before the drop.
  let staleSnapshot = $state.raw<typeof $snapshot>(null);
  $effect(() => {
    if ($status !== "connected") staleSnapshot = untrack(() => $snapshot);
  });
  const playFirstPick = new PlayFirstPick(
    () => ({
      match,
      seat: viewerSeat?.seat ?? null,
      live: $status === "connected" && $snapshot !== staleSnapshot,
    }),
    choosePlayFirst,
  );
  // The dock's primary while the screen is set aside: there is no turn to
  // act on until the next game (#8769).
  const sideboardDockRequest = $derived<DockRequestModel | null>(
    sideboardPool && sideboardingHidden && !gameEnded
      ? {
          rank: "choice",
          label: L.sideboardingBanner,
          primary: {
            id: "sideboard",
            label: L.sideboardOpen,
            onPress: () => (sideboardingHidden = false),
          },
        }
      : null,
  );
  // A tab that did not come from the draft page (a second one, a reopened
  // browser) has no note of the draft, so a limited table asks for it.
  const limitedTable = $derived(view?.settings?.format === "limited");
  $effect(() => {
    if (matchDraft || !limitedTable) return;
    let gone = false;
    getGame(gameID).then(
      (meta) => {
        if (gone || !meta.draft_id) return;
        rememberDraftMatch(gameID, meta.draft_id);
        matchDraft = meta.draft_id;
      },
      () => {}, // the way out stays the lobby
    );
    return () => {
      gone = true;
    };
  });
  const openingRoll = $derived(openingRollWinner(view));
  // CR 103.5: only the seat whose turn it is may keep or mulligan; the
  // others see the sheet and who they are waiting for.
  const viewerMulliganTurn = $derived(viewerSeat?.mulligan_turn === true);
  // #6126: Serum Powder's move, when the server offers it to this seat.
  const exileHandMove = $derived(mulliganExileHandMove(view?.legal_moves));
  // S9-13: No-Regrets Egret's look, and what the viewer has seen of the
  // top of its own library (top first).
  const revealLookMove = $derived(mulliganRevealLookMove(view?.legal_moves));
  const seenLibraryTop = $derived(knownLibraryTopNames(viewerSeat?.library?.cards));
  const mulliganWaiting = $derived(mulliganWaitingText(seats, viewerMulliganTurn));
  // Lines the opening-hand screen has beyond who starts and what a
  // mulligan does. On a short screen the fan gives them the height.
  const handExtraLines = $derived(
    (mulliganWaiting ? 1 : 0) +
      (seenLibraryTop.length > 0 ? 1 : 0) +
      (keepCostText(viewerSeat?.mulligan_bottom ?? 0) ? 1 : 0),
  );
  const viewerNeedsToDecide = $derived(
    mulligansOpen &&
      !openingRollOpen &&
      !!viewerSeat &&
      !viewerSeat.eliminated &&
      !viewerSeat.hand_kept,
  );

  // Pre-game deck-import modal (S08.5 wave 1). A player who accepted
  // an invite lands directly in Game.svelte without ever visiting
  // Lobby, so they have no affordance to upload a deck unless we
  // surface one here. Fires when the game is still in lobby state,
  // the viewer is seated, and they haven't yet imported a real deck.
  // The check uses the deck_imported flag (server-stamped) rather
  // than a card-count test because Lobby.Join hands out a 1-card
  // placeholder commander at seat-creation time — so library / command
  // counts are non-zero even before import. `deckImportDismissed`
  // lets the modal hide after a successful upload (SetDeck currently
  // doesn't trigger a snapshot rebroadcast, so the local flag is
  // what dismisses for the uploader; the next snapshot is
  // authoritative for everyone else).
  let deckImportDismissed = $state(false);
  const viewerNeedsDeck = $derived.by(() => {
    if (!view || view.state !== "lobby") return false;
    if (!viewerSeat) return false;
    return !viewerSeat.deck_imported;
  });

  // The deck picker is for a seat the viewer still has. Once they have been
  // removed it would cover the notice that says so (#8859), and it stays
  // away after that is dismissed.
  let seatGone = $state(false);
  $effect(() => {
    if ($removedNotice) seatGone = true;
  });

  // Step-transition sound cues. Snapshot-driven, so we track the last
  // seen step and only fire on a real change; the initial snapshot (or
  // a reconnect rebuild) sets the baseline silently.
  let prevStep: string | null = null;
  let prevTurnSeq: number | null = null;
  const warCryTimers = new Set<ReturnType<typeof setTimeout>>();
  onDestroy(() => {
    for (const t of warCryTimers) clearTimeout(t);
    warCryTimers.clear();
  });
  // Whether the step change plays combat_resolve itself, or leaves it to
  // the strike layer: the same gate the cue clock plans the frame with.
  function combatSoundOnStepChange(): boolean {
    const st = $settings;
    return stepChangePlaysCombatSound(
      combatMotion({
        enabled: st.animations.enabled,
        combat: st.animations.combat,
        reduceMotion: reducedMotion(st),
      }),
      typeof document === "undefined" ? undefined : document.visibilityState,
    );
  }
  $effect(() => {
    if (!turn) return;
    const step = turn.step;
    // ADR 0209 §2: your own turn has its own cue; every other turn plays
    // turn_change. Told by the turn's number, because the untap step itself
    // never reaches the client.
    const begin = turnBeginCue(prevTurnSeq, turn.seq, viewerIsActive);
    prevTurnSeq = turn.seq;
    if (begin) {
      play(begin);
      play("untap_all");
    }
    if (prevStep !== null && step !== prevStep) {
      if (
        step === "first_strike_damage" ||
        step === "combat_damage" ||
        step === "last_strike_damage"
      ) {
        // Both combat damage steps get the cue (CR 510.4): a combat
        // with first strike in it is heard twice, which is what it is.
        // With combat motion on, the strike layer plays it at the first
        // contact of each beat instead (ADR 0134 §7). Only when no
        // strike is scheduled (motion off, reduced motion, a hidden
        // tab) does it stay on the step change.
        // #4560: when the step hit a player, the popup plays the face hit
        // now, so the war cry follows it, quieter.
        if (combatSoundOnStepChange()) {
          const t = playStepWarCry(view?.log, play, (fired) => warCryTimers.delete(fired));
          if (t) warCryTimers.add(t);
        }
      }
    }
    prevStep = step;
  });

  // ADR 0209 §2 interface cues: "you have priority" when the table is
  // really stopped on the viewer (never on an auto-pass or a timed bluff),
  // and "a prompt is waiting" for each new choice. The first frame is the
  // baseline, so reloading into a waiting game is silent.
  const cueTracker = createCueTracker();
  $effect(() => {
    const gates = autopassGates;
    const mine = new Set([autopassSeatID, sessionSeatID]);
    for (const cue of cueTracker.observe({
      playing: !!view && view.state === "active" && !gameEnded,
      hasPriority: gates.viewerHasPriority,
      tableBusy: gates.tableBusy,
      hasPendingChoice: gates.hasPendingChoice,
      // #9315: opening a pick is not the table stopping on the viewer.
      verdict: autopassDecision({ ...gates, picking: false }),
      promptIDs: (view?.pending_choices ?? []).filter((c) => mine.has(c.chooser)).map((c) => c.id),
    })) {
      play(cue);
    }
  });

  // ADR 0209 §5 planeswalker voice lines, read off the game log. The
  // manifest ships empty, so this is a no-op until lines are added.
  const voiceTracker = createVoiceCueTracker();
  $effect(() => {
    for (const cue of voiceTracker.observe(view)) void speakCue(cue);
  });

  // Win / loss cue on the state→ended transition. Spectators (no
  // viewerID) hear neither — the outcome isn't theirs. The first frame is the
  // baseline: opening a finished game is not its end.
  let prevEnded: boolean | null = null;
  $effect(() => {
    if (!view) return;
    const ended = gameEnded;
    const cue = endCueFor(view, viewerID);
    if (ended && prevEnded === false && cue) {
      play(cue);
    }
    prevEnded = ended;
  });

  // The speaker button and M flip the setting that Settings → Audio shows,
  // so they silence the music too and the choice outlives a reload.
  const muted = $derived($settings.audio.muted);

  // A pass the viewer asked for. `reason` is only for the client log; the
  // two declaration follow-ups below name theirs, a click names none.
  // A press while the last pass is unanswered is dropped: the player is
  // looking at a window already passed, and the press would land in the next
  // one, unseen. On a slow connection a second press skipped combat.
  function passPriority(reason: string = MANUAL_PASS_REASON, automatic = false): void {
    if (reason === MANUAL_PASS_REASON && passFrame && client.awaitingAnswer(passFrame)) return;
    cancelPendingPass();
    sendPass(actingPlayer, reason, false, automatic);
  }

  // #2881, #9316, ADR 0143 §4.2: the dock's End turn passes for the player
  // who pressed it (each teammate ends a shared turn for themselves, #9322)
  // for the rest of the turn, one ordinary pass at a time
  // (autopassDecision.ts rule 4), so every step begins, its triggers fire
  // and the cleanup discard happens. Pressed again, it stops. The press is
  // itself the pass for the window it was made in, whatever is pinned or on
  // the stack there: the player has seen it. That pass is not `automatic`,
  // so Undo takes End turn back and not the move before it (#8909).
  // `pass_turn` is the sandbox jump that skips the steps; it lives in the ⋯
  // menu as the sandbox fallback (sandboxPassTurn below).
  function passTurn(): void {
    // ADR 0167 §9: End turn works for the controlled seat as the active
    // player, except during a controlled combat phase (#3999).
    if (!canEndTurn || !actingID) return;
    if (endingTurn) {
      endTurnRun = null;
      return;
    }
    const turn = markTurn(view);
    if (!turn) return;
    undoneAt = null;
    endTurnRun = { turn, player: actingID };
    if (!actingHasPriority || autopassGates.hasPendingChoice) return;
    lastAutoPassedSeq = $lastSeq;
    passPriority(END_TURN_PASS_REASON);
  }

  function draw(): void {
    if (!viewerID) return;
    client.sendAction("draw_card", viewerID);
  }
  function untapAll(): void {
    if (!viewerID) return;
    client.sendAction("untap_all", viewerID);
  }
  function shuffle(): void {
    if (!viewerID) return;
    client.sendAction("shuffle_library", viewerID);
    play("shuffle");
  }
  let showLifeHistory = $state(false);
  // S31 sub-PR 0: the public game log drawer. Local to the tab —
  // whether you have the log open is not table state.
  let showGameLog = $state(false);
  let gameLogButton: HTMLButtonElement | undefined = $state();
  // Closing takes the drawer's own controls off the page. A keyboard focus
  // in it goes to the bar's button; dropped to the page, the same Space
  // would be Next.
  function toggleGameLog(): void {
    if (showGameLog) keepFocus(() => gameLogButton);
    showGameLog = !showGameLog;
  }
  // ADR 0121 §5: the ⋯ menu's "Roll a d6", "Roll a d20" and "Flip a
  // coin". Not a game action, so it is sent straight to the client: it
  // ends no bluff and no stack hold. The items wait 2 s after the
  // viewer's own roll, as the server does; the die tumbles at this seat
  // when the frame with its result arrives (DiceLayer).
  let tableRollCooling = $state(false);
  let tableRollTimer: ReturnType<typeof setTimeout> | null = null;
  // #3016: forget a remembered trigger order (key) or all of them ("").
  function forgetTriggerOrder(key: string): void {
    if (!viewerID) return;
    client.sendAction("forget_trigger_order", viewerID, key ? { key } : {});
  }

  function rollAtTable(die: TableDie): void {
    if (!viewerID || tableRollCooling) return;
    client.sendAction("roll_table_die", viewerID, { die });
    tableRollCooling = true;
    if (tableRollTimer !== null) clearTimeout(tableRollTimer);
    tableRollTimer = setTimeout(() => {
      tableRollTimer = null;
      tableRollCooling = false;
    }, TABLE_ROLL_COOLDOWN_MS);
  }
  onDestroy(() => {
    if (tableRollTimer !== null) clearTimeout(tableRollTimer);
  });
  // The ⋯ menu's "Mulligan to N" (lib/gameMenu.ts clamps N).
  function mulligan(n: number): void {
    if (!viewerID) return;
    client.sendAction("mulligan", viewerID, { hand_size: n });
    play("shuffle");
  }
  // ---- Combat ----
  // Two-click flow: click an attacker (or blocker) row to "select"
  // it, click a target row to commit. Selection state is local to
  // the viewer's tab; nothing on the wire until the second click
  // dispatches the action.

  // ADR 0130 §7: `exert` is the selected attacker's exert answer. It is
  // absent for a creature that can't be exerted as it attacks, null for
  // one that can and whose player hasn't answered yet (the dock asks
  // "Attack" or "Attack and exert"; no seat click commits before then),
  // and true or false once answered. A creature already declared is
  // re-pointed with no exert question: the server keeps a staged exert
  // across a re-point and never exerts one later in combat.
  type CombatSelection =
    | { kind: "attacker"; cardID: string; exert?: boolean | null; enlist?: string | null }
    | { kind: "blocker"; cardID: string }
    | null;
  let combatSelection = $state<CombatSelection>(null);
  // #3898: the blocker selected on the board, or the group being
  // collected for a menace attacker (lib/blockPick.ts). See
  // "Blocking on the board" below.
  // Raw: it is replaced, never mutated, and compared by identity.
  let blockPick = $state.raw<BlockPickState>(NO_BLOCK_PICK);
  // "Show as list" in the block request: the same declaration as a list.
  let blockListOpen = $state(false);
  // The last refused attacker click's reason, shown in the dock.
  let blockNote = $state("");

  // Creatures on the battlefield the viewer is defending against —
  // attacking them, a planeswalker they control or a battle they
  // protect (CR 802.4a, #1339), or the same of their teammate where teams
  // share turns (CR 805.10d, #9340) — used to gate the block-mode flag
  // below so the canvas doesn't enter block mode when there's nothing
  // to block.
  const incomingAttackers = $derived.by(() => {
    if (!actingID || !view) return [];
    return attackersDefendedBy(view, actingID);
  });

  // Step-based gating mirrors the server's MTG-rules check. Attackers
  // can only be declared during declare_attackers, only by the active
  // player, and only while they hold priority: their pass ends the
  // declaration (#1571), and the server offers no attack after it
  // (#2462). Blockers only during declare_blockers and only when the
  // viewer is being attacked.
  const canDeclareAttackers = $derived(
    !!turn && turn.step === "declare_attackers" && actingIsActive && actingHasPriority,
  );
  const canDeclareBlockers = $derived(
    !!turn && turn.step === "declare_blockers" && incomingAttackers.length > 0,
  );

  // combatMode tells the Board how to interpret battlefield / seat
  // clicks. Derived directly from the step gates so the panel UX
  // tracks the priority/step state without separate state.
  const combatMode = $derived<"idle" | "attack" | "block">(
    canDeclareAttackers && !tableHeld(view) ? "attack" : canDeclareBlockers ? "block" : "idle",
  );

  // The shared token, or a signed-in person on the server's admin
  // allowlist — seated at this table or not (ADR 0110 §3, lib/admin.ts).
  // It drives the admin context menu, the table-manager controls and
  // the dev tools. A seated admin still plays as their seat: the undo
  // budget below is waived only for an admin with no seat here, which
  // is what the server waives it for.
  const isAdmin = $derived(isAdminSession(sess));
  const adminUnseated = $derived(isAdmin && viewerID === null);
  // ADR 0075 §2.1: the table's settings belong to its host and to the
  // server admin. The server enforces it; this is what greys the
  // control rather than offering a click that returns an error frame.
  const canManage = $derived(canManageTable(sess?.principal.role, viewerSeat, isAdmin));
  // The table's undo budget, and whether it is unlimited. Read off
  // GameView.undo_limit, which mirrors settings.undo_limit.
  const undoLimit = $derived(view?.undo_limit ?? 1);
  const undoUnlimited = $derived(isUnlimitedUndo(undoLimit));
  // Whether THIS viewer may press undo now. Not the same question as
  // the limit: an admin bypasses the budget, and an unlimited table
  // reports -1 remaining on every seat.
  // Why Undo is unavailable (null when it is allowed): the budget
  // above plus the undo stack's own gates, which the server stamps on
  // the seat (#2963). The dock and the shortcut read it, so neither
  // offers an undo the server would refuse.
  const undoBlocked = $derived(undoBlockedReason(viewerSeat, adminUnseated));
  // The table's house rules (ADR 0075 §2.2). Public — every viewer,
  // spectators included, gets the same object — so this is read
  // without any permission check. `canManage` decides who may TURN a
  // knob, never who may see one.
  const tableSettings = $derived(tableSettingsOf(view));
  // ADR 0143 §2.6: Settings → Gameplay → Reading time names this
  // table's pace while a game is on screen.
  $effect(() => {
    setCurrentTablePace(tableSettings.bot_pace);
  });
  onDestroy(() => setCurrentTablePace(null));
  // Both gates the spawn route checks. Offering the entry on only one
  // of them produces a button whose 403 explains a rule we could have
  // shown instead.
  const spawnAvailable = $derived(
    canSpawn(sess?.principal.role, viewerSeat, tableSettings, isAdmin),
  );
  // The badge, on the other hand, is for the OPPONENTS: a Treasure
  // that came from nowhere is indistinguishable from a real one, and
  // the table's answer is that everyone can see the switch is on.
  const spawningOn = $derived(spawningVisible(tableSettings));
  let tableSettingsOpen = $state(false);
  let spawnerOpen = $state(false);
  // In game the patch rides the socket, not HTTP. A refusal comes
  // back as an error frame and lands in the "rejected" toast every
  // other rejected action uses, so the panel is not given an error of
  // its own to render — two places saying the same thing is how they
  // end up saying different things.
  function patchTableSettingsOverSocket(patch: TableSettingsPatch): void {
    client.sendAction("set_table_settings", undefined, patch);
  }

  // ---- The table's Discord voice room (ADR 0159 §6) ----
  // Its state rides the game view; the two calls here only ask, and the
  // answer arrives on the next snapshot. The invite is for a player who
  // is not in the community server yet.
  void loadCommunity();
  const voice = $derived(view?.voice);
  const voiceBarChip = $derived(voiceChip(voice));
  $effect(() => {
    voiceSeats.set(voice?.connected ?? {});
    return () => voiceSeats.set({});
  });
  let voiceBusy = $state(false);
  let voiceError = $state<string | null>(null);
  async function voiceCall(fn: () => Promise<void>): Promise<void> {
    voiceBusy = true;
    voiceError = null;
    try {
      await fn();
    } catch (err) {
      voiceError = err instanceof Error ? err.message : "the voice room request failed";
    } finally {
      voiceBusy = false;
    }
  }
  const toggleVoice = (enabled: boolean) => voiceCall(() => setVoiceRoom(gameID, enabled));
  const refreshVoice = () => voiceCall(() => refreshVoiceRoom(gameID));
  // Spectator sessions (S11) are read-only — the server rejects every
  // action frame with bad_request, so the toolbar / mulligan / deck-
  // import / quick-action surfaces all hide here too. Bound by role,
  // not by playerID-being-Nil, so admin spectators (no ?player=)
  // still keep their moderator affordances.
  const isSpectator = $derived(sess?.principal.role === "spectator");

  // ---- The action dock (ADR 0111) ----
  // Every button a seated player presses to move the game on, in the
  // screen's bottom-right corner. Never for a spectator, never while the
  // dev replay scrubber shows a past frame (every control in it acts on
  // the LIVE game), never before the first snapshot.
  const dockShown = $derived(!!view && viewerID !== null && !isSpectator && !replaying);
  // #9134: the dock's "waiting for Dev to declare blockers", for someone
  // watching, who has no dock to read it in.
  const tableWait = $derived(isSpectator && !replaying ? passHint(view, false) : "");
  // Its live size, published as --dock-w / --dock-h on the route's root
  // so the self panel (its empty dock cell), the hover zoom and the log
  // drawer can all keep that rectangle clear (§4).
  let dockSize = $state({ w: 0, h: 0 });
  function onDockSize(w: number, h: number): void {
    if (w !== dockSize.w || h !== dockSize.h) dockSize = { w, h };
  }
  // ---- The tutorial's coach card (ADR 0076 §2.3, #1079) ----
  // Mounted on this tab's practice table only, beside the dock (it needs
  // the dock's live size on a phone, where it stacks on the dock bar).
  // Its live size goes out as --coach-w / --coach-h. On a desktop the
  // viewer's own panel turns the width into an empty cell at the left
  // of its bottom row, so the hand never sits under the card; the cell
  // takes no height, so the battlefield rows keep theirs (#1081
  // follow-up). On a phone the height pads the play area. While it is hidden
  // (Skip tutorial, Finish) or on any other table its size is 0 and the
  // layout is exactly what it is without a tutorial.
  const coachMounted = $derived(dockShown && $practiceTable?.gameID === gameID);
  let coachSize = $state({ w: 0, h: 0 });
  function onCoachSize(w: number, h: number): void {
    if (w !== coachSize.w || h !== coachSize.h) coachSize = { w, h };
  }
  const coachShown = $derived(coachMounted && coachSize.w > 0);

  // ---- First-use hints: the table's quiet moment (ADR 0125 §3.5) ----
  // The hint layer is mounted at the app shell, so the table tells it
  // what it needs to know: is a decision open (a dock request or a
  // dialog), is the viewer mid-gesture (targeting, a held pointer for a
  // drag, an open card menu or popover), does an opponent's item sit on
  // top of the stack while the viewer holds priority, and is the coach
  // up. lib/hints/tableMoment.ts decides; nothing here gates a hint.
  // Only a seated viewer's table publishes one: no table hint is for a
  // spectator.
  const tableOnScreenSince = Date.now();
  let pointerHeld = $state(false);
  $effect(() => {
    // A press on the tip card is not a gesture. Counting it made the
    // card step aside before its own button's click landed, and come
    // straight back on release (#2422, #2372).
    const down = (e: PointerEvent) => {
      if (!isInsideTip(e.target)) pointerHeld = true;
    };
    const up = () => (pointerHeld = false);
    window.addEventListener("pointerdown", down, true);
    window.addEventListener("pointerup", up, true);
    window.addEventListener("pointercancel", up, true);
    window.addEventListener("blur", up);
    return () => {
      window.removeEventListener("pointerdown", down, true);
      window.removeEventListener("pointerup", up, true);
      window.removeEventListener("pointercancel", up, true);
      window.removeEventListener("blur", up);
    };
  });
  const hintTable = $derived<TableState | null>(
    dockShown && view
      ? {
          moment: {
            since: tableOnScreenSince,
            dockRequest: $dockRequests.length > 0,
            dialog: $modalOpen,
            gesture:
              !!$targeting ||
              pointerHeld ||
              !!$cardMenu ||
              !!$abilityPopover ||
              !!$manaSourcePicker ||
              combatSelection !== null ||
              blockPick !== NO_BLOCK_PICK,
            viewerHasPriority,
            stackTopController: stackTopController(view),
            viewerID,
            coachVisible: coachShown,
          },
          view,
          viewerID,
        }
      : null,
  );
  let hintPublisher: ReturnType<typeof publishTableMoment> | null = null;
  $effect(() => {
    const t = hintTable;
    if (!t) {
      hintPublisher?.close();
      hintPublisher = null;
    } else if (!hintPublisher) {
      hintPublisher = publishTableMoment(t);
    } else {
      hintPublisher.update(t);
    }
  });
  onDestroy(() => hintPublisher?.close());
  // PR 6: an open sheet's width (0 when none), published as --sheet-w
  // with `.sheet-open`, so the hover zoom moves left of the sheet (§4).
  let sheetW = $state(0);
  function onDockSheet(w: number): void {
    if (w !== sheetW) sheetW = w;
  }
  // #2374: the opening hand's stage is up (and not folded away by View
  // table). The log drawer, opened over it, draws above it.
  let stageUp = $state(false);
  function onDockStage(up: boolean): void {
    if (up !== stageUp) stageUp = up;
  }

  // #2959 / #3095: whether the open sheet covers something on the board
  // the player can act on (a target, a choice's permanent, a damage
  // stepper). The dock folds such a sheet down once (its
  // `sheetCoversBoard`); lib/sheetCover.ts says why. Measured at most
  // once a frame, only while a sheet is open, and never on a phone,
  // whose sheet is a full-width bar with its own layout (§8).
  let sectionEl: HTMLElement | null = $state(null);
  let sheetCovers = $state(false);
  $effect(() => {
    const root = sectionEl;
    if (!root || !dockShown || sheetW <= 0 || stageUp) {
      sheetCovers = false;
      return;
    }
    const phone = typeof matchMedia === "function" ? matchMedia("(max-width: 599px)") : null;
    const box = (el: Element): Box => el.getBoundingClientRect();
    let frame = 0;
    const check = (): void => {
      frame = 0;
      const sheet = root.querySelector(".dock-sheet:not([hidden]):not(.stage)");
      const board = root.querySelector(".board");
      sheetCovers =
        !(phone?.matches ?? false) &&
        sheetCoversBoardAction(
          sheet ? box(sheet) : null,
          board ? [...board.querySelectorAll(BOARD_ACTION_SELECTOR)].map(box) : [],
        );
    };
    const schedule = (): void => {
      if (!frame) frame = requestAnimationFrame(check);
    };
    schedule();
    const mo = new MutationObserver(schedule);
    mo.observe(root, {
      subtree: true,
      childList: true,
      attributes: true,
      attributeFilter: ["class"],
    });
    return () => {
      mo.disconnect();
      if (frame) cancelAnimationFrame(frame);
    };
  });
  // #4435: whether a legal player is under something. The targeting
  // request lists the legal players as buttons once any avatar a prompt
  // may take is covered at its centre (lib/targetReach.ts says why it is
  // not always there), by the dock, a sheet, the hand or a popover.
  // Latched for the prompt: the row makes the dock taller, which moves
  // what is covered, and a row that came and went would flicker. Measured
  // at most once a frame, only while a prompt is open.
  let playerRowOn = $state(false);
  $effect(() => {
    const root = sectionEl;
    if (!root || !$targeting) {
      playerRowOn = false;
      return;
    }
    if (untrack(() => playerRowOn)) return;
    let frame = 0;
    const check = (): void => {
      frame = 0;
      if (typeof document.elementFromPoint !== "function") return;
      const hit = (x: number, y: number) => document.elementFromPoint(x, y);
      if (coveredPlayerTargets(root, hit).length === 0) return;
      playerRowOn = true;
      stop();
    };
    const schedule = (): void => {
      if (!frame) frame = requestAnimationFrame(check);
    };
    const mo = new MutationObserver(schedule);
    function stop(): void {
      mo.disconnect();
      window.removeEventListener("resize", schedule);
      if (frame) cancelAnimationFrame(frame);
      frame = 0;
    }
    mo.observe(root, {
      subtree: true,
      childList: true,
      attributes: true,
      attributeFilter: ["class", "style"],
    });
    window.addEventListener("resize", schedule);
    schedule();
    return stop;
  });
  // ADR 0105 §7: how many of the viewer's cards wear a highlight, for
  // the dock header's "N actions available".
  const readyActions = $derived(actingID ? actionableCount(legalHighlights, view, actingID) : 0);
  const selectedCombatCardID = $derived(combatSelection?.cardID ?? blockPick.selected ?? null);
  function handleSelectCombatCard(cardID: string): void {
    if (combatMode === "attack") selectAttacker(cardID);
    else if (combatMode === "block") selectBlocker(cardID);
  }

  // #3266: attackers are staged by clicking them (lib/attackStage.ts) and
  // sent together by the dock's primary, "Attack with N".
  let attackStage = $state<StagedAttack[]>([]);
  const stagedAttackerIDs = $derived(new Set(attackStage.map((s) => s.attacker)));

  // #4326: the selected attackers other than `combatSelection`, oldest
  // first (lib/attackSelect.ts). One target click stages them all.
  let attackPickMore = $state<string[]>([]);

  function selectAttacker(cardID: string): void {
    // A staged creature's second click takes it back out.
    if (isStaged(attackStage, cardID)) {
      attackStage = unstage(attackStage, cardID);
      combatSelection = null;
      return;
    }
    // #4326: a selected creature's second click takes it out of the
    // selection, and only it.
    const current = combatSelection?.kind === "attacker" ? combatSelection : null;
    if (current && (current.cardID === cardID || attackPickMore.includes(cardID))) {
      const left = dropFromSelection(current, attackPickMore, cardID);
      attackPickMore = left.more;
      combatSelection = left.primary;
      return;
    }
    // #5658: a creature with someone to enlist opens that question.
    const sel = withEnlistQuestion(
      selectAttackerFor(cardID, legalActions),
      legalActions,
      enlistTaken(attackStage),
    );
    if (stageAtSoleTarget(sel)) return;
    // #4326: a second creature joins the selection instead of replacing it.
    if (joinsSelection(current, sel, isAttacking)) {
      attackPickMore = [...attackPickMore, current!.cardID];
    } else {
      attackPickMore = [];
    }
    combatSelection = sel;
  }
  // stageAtSoleTarget stages a creature with one legal attack target
  // there at once (every duel without a planeswalker or battle). Not
  // one already declared: re-pointing it is still declare_attacker's.
  // #4326: the selection is cleared only when it was this creature, so
  // staging one at its sole target keeps the others selected.
  function stageAtSoleTarget(sel: AttackerSelection): boolean {
    if (isAttacking(sel.cardID)) return false;
    const only = soleTarget(legalActions.attackTargets(sel.cardID));
    const next = only ? stageAt(attackStage, sel, only) : null;
    if (!next) return false;
    attackStage = next;
    if (combatSelection?.cardID === sel.cardID) combatSelection = null;
    return true;
  }
  function isAttacking(cardID: string): boolean {
    return !!view?.battlefield.cards.find((c) => c.instance_id === cardID)?.attacking_target;
  }
  // ADR 0130 §7: the dock's "Attack" / "Attack and exert" answer.
  function chooseExert(exert: boolean): void {
    if (combatSelection?.kind !== "attacker") return;
    combatSelection = { ...combatSelection, exert };
    stageAtSoleTarget(combatSelection);
  }
  // #5658: the dock's "Attack" / "Enlist <creature>" answer ("" is none).
  function chooseEnlist(enlist: string): void {
    if (combatSelection?.kind !== "attacker") return;
    combatSelection = { ...combatSelection, enlist };
    stageAtSoleTarget(combatSelection);
  }
  // #3898: blockers are declared on the board (lib/blockPick.ts): click
  // your creature, then the attacker. The state machine is pure; this
  // holds its state, sends what it says to send, and publishes what the
  // board draws (blockBoard).
  function selectBlocker(cardID: string): void {
    dispatchBlock({ kind: "own", id: cardID });
  }
  function declareAttackTarget(targetPlayerID: string): void {
    if (!actingID || combatSelection?.kind !== "attacker") return;
    // #3266: a creature not yet attacking is staged at the clicked
    // player, planeswalker or battle; the primary sends the lot. ADR
    // 0130 §7: nothing is staged while the exert question is open.
    // #4326: every selected creature that may attack it is staged there;
    // the rest stay selected.
    if (!isAttacking(combatSelection.cardID)) {
      const r = stageSelectionAt(
        attackStage,
        combatSelection,
        attackPickMore,
        targetPlayerID,
        (id, target) =>
          attackTargetOpen(
            legalActions,
            view?.battlefield.cards.find((c) => c.instance_id === id),
            id,
            target,
            view,
          ),
      );
      if (!r) return;
      attackStage = r.stage;
      const last = r.left.at(-1);
      attackPickMore = r.left.slice(0, -1);
      combatSelection = last ? { kind: "attacker", cardID: last } : null;
      return;
    }
    // Re-pointing a declared attacker is declare_attacker's, as before.
    // The params carry auto_tap (ADR 0080) and, when chosen, exert.
    const params = declareAttackerParams(combatSelection, targetPlayerID);
    if (!params) return;
    combatSelection = null;
    // #4198: a Phyrexian tax asks mana or life first.
    const sendOne = (life: number, cost: CombatCostParams = {}): void => {
      client.sendAction("declare_attacker", actingPlayer, {
        ...params,
        ...(life > 0 ? { phyrexian_life: life } : {}),
        ...cost,
      });
      play("attack");
    };
    // #6190: the permanents a non-mana cost takes are named first; the
    // Phyrexian question, when there is one, follows with them in hand.
    const attacker = params.attacker;
    const withCost = (cost: CombatCostParams): void => {
      if (askAttackLife([targetPlayerID], "Re-declare attacker", (life) => sendOne(life, cost)))
        return;
      sendOne(0, cost);
    };
    if (askCombatCost([attacker], "Re-declare attacker", withCost)) return;
    withCost({});
  }

  // #4198: a Phyrexian attack tax (Norn's Annex's {W/P}) asks, before the
  // declaration goes out, how many of its symbols are paid with 2 life
  // (CR 107.4f). `targets` is one entry per attacker. Returns true when
  // the question is open (the caller sends nothing now); the sheet's
  // answer calls `send` with the count.
  const actingLife = $derived(view?.seats.find((s) => s.id === actingID)?.life ?? 0);
  let attackLifeAsk = $state<{ prompt: AttackLifePrompt; send: (life: number) => void } | null>(
    null,
  );
  function askAttackLife(targets: string[], verb: string, send: (life: number) => void): boolean {
    if (!attackLifeAsks(view, targets, actingLife)) return false;
    attackLifeAsk = { prompt: attackLifePrompt(view, targets, verb), send };
    return true;
  }
  function answerAttackLife(n: number): void {
    const ask = attackLifeAsk;
    attackLifeAsk = null;
    ask?.send(n);
  }

  // #6190: a NON-MANA cost to attack or block (CR 508.1h, 509.1d) —
  // Exalted Dragon's land, Hollow Warrior's tapped creature, Floodtide
  // Serpent's returned enchantment. The permanents are named on the
  // declaration itself, so the sheet opens before it is sent and its
  // answer rides it. Returns true when the question is open (the caller
  // sends nothing now); cancelling sends nothing at all, which is the
  // rule that a player is never required to pay (CR 508.1d, 509.1c).
  let combatCostAsk = $state<{
    prompt: CombatCostPrompt;
    send: (params: CombatCostParams) => void;
  } | null>(null);
  function askCombatCost(
    attackers: string[],
    verb: string,
    send: (params: CombatCostParams) => void,
  ): boolean {
    const prompt = combatCostPrompt(attackCostAsks(view, attackers), verb);
    if (!prompt) return false;
    combatCostAsk = { prompt, send };
    return true;
  }
  function askBlockCost(verb: string, send: (params: CombatCostParams) => void): boolean {
    const prompt = combatCostPrompt(blockCostAsks(view, actingID), verb);
    if (!prompt) return false;
    combatCostAsk = { prompt, send };
    return true;
  }
  function answerCombatCost(params: CombatCostParams): void {
    const ask = combatCostAsk;
    combatCostAsk = null;
    ask?.send(params);
  }

  // #3266: the primary's "Attack with N". One declare_attackers carries
  // every staged attacker and its target; once the server has taken it
  // the primary's pass follows, as pressing next after declaring did. A
  // refusal (an attack tax the lands can't pay, say) passes nothing and
  // keeps the stage, so the player can change it and try again.
  let attackCommit = $state<{ frame: string; seq: number; ids: string[] } | null>(null);
  function commitAttack(): void {
    if (attackCommit) return;
    if (!stagedParams(attackStage)) return;
    const verb = `Attack with ${attackStage.length}`;
    // #6190: a non-mana cost to attack asks which permanents pay it
    // first, then #4198's Phyrexian question with those picks in hand.
    const withCost = (cost: CombatCostParams): void => {
      if (
        askAttackLife(
          attackStage.map((s) => s.target),
          verb,
          (life) => sendStagedAttack(life, cost),
        )
      ) {
        return;
      }
      sendStagedAttack(0, cost);
    };
    if (
      askCombatCost(
        attackStage.map((s) => s.attacker),
        verb,
        withCost,
      )
    ) {
      return;
    }
    withCost({});
  }
  function sendStagedAttack(life: number, cost: CombatCostParams = {}): void {
    if (attackCommit) return;
    const targets = attackStage.map((s) => s.target);
    const symbols = attackLifeSymbols(view, targets).total;
    const staged = stagedParams(attackStage, clampAttackLife(life, symbols, actingLife));
    if (!staged) return;
    const params = { ...staged, ...cost };
    combatSelection = null;
    const frame = client.sendAction("declare_attackers", actingPlayer, params);
    if (frame) attackCommit = { frame, seq: $lastSeq, ids: attackStage.map((s) => s.attacker) };
    play("attack");
  }
  $effect(() => {
    const p = attackCommit;
    if (!p) return;
    if ($lastError?.replyTo === p.frame && $lastError.code !== UNANSWERED_ERROR_CODE) {
      attackCommit = null;
      return;
    }
    if (view?.turn?.step !== "declare_attackers") {
      attackCommit = null;
      attackStage = [];
      return;
    }
    const seq = $lastSeq;
    // Not answered yet: wait for a frame that shows the attack. If the
    // socket dropped with it and the board shows no attack, it was lost:
    // the stage stays, and the button works again.
    if (seq <= p.seq || !p.ids.some(isAttacking)) {
      if ($droppedFrames?.has(p.frame)) attackCommit = null;
      return;
    }
    attackCommit = null;
    attackStage = [];
    if (!actingHasPriority) return;
    if (view.pending_choices?.some((c) => c.chooser === viewerID)) return;
    if (seq === lastAutoPassedSeq) return;
    lastAutoPassedSeq = seq;
    passPriority(ATTACK_PASS_REASON, true);
  });
  // #4326: the others go with the selection, and the board is told
  // which they are.
  $effect(() => {
    if (combatSelection?.kind !== "attacker" && untrack(() => attackPickMore).length > 0) {
      attackPickMore = [];
    }
  });
  $effect(() => {
    attackPicked.set(new Set(attackPickMore));
  });
  onDestroy(() => attackPicked.set(new Set()));
  // A selected creature that can no longer attack leaves the selection.
  $effect(() => {
    const more = attackPickMore;
    if (more.length === 0) return;
    const live = more.filter((id) => legalActions.canAttack(id) && !isAttacking(id));
    if (live.length !== more.length) attackPickMore = live;
  });
  // The stage lives for one declaration: it empties when the step ends,
  // and a creature that can no longer attack, or whose target can no longer
  // be attacked (#9499), drops out of it.
  $effect(() => {
    if (attackCommit) return;
    if (!canDeclareAttackers) {
      if (attackStage.length > 0) attackStage = [];
      return;
    }
    const pruned = pruneStage(
      attackStage,
      (id) => legalActions.canAttack(id),
      (target) => stillAttackable(view, target),
    );
    if (pruned !== attackStage) attackStage = pruned;
  });
  // pressPrimary is the dock's primary and its key: Attack with N with
  // attackers staged, a pass otherwise.
  function pressPrimary(): void {
    if (canDeclareAttackers && attackStage.length > 0) commitAttack();
    else passPriority();
  }
  // ---- Attack with all (#318) ----
  // Declaring a wide board one creature at a time is the loudest
  // ergonomics complaint from live play. The action dock's attack row
  // (ADR 0111 PR 3) is there for the whole declare-attackers step and
  // offers one button per attackable opponent.
  //
  // "Attack all" is ambiguous at a Commander table, so this never
  // guesses: it does NOT spread creatures across opponents. Every
  // eligible creature goes at ONE named seat, and the seat's name is
  // on the button the player presses. Splitting an attack is a
  // strategic choice with no defensible default, so it stays on the
  // two-click flow and the per-card context menu.
  //
  // The whole set goes out as a single `declare_attackers` action.
  // Looping the per-creature verb would push one undo entry and one
  // broadcast per creature — a twelve-creature alpha strike would
  // need twelve undo presses against a per-turn budget of one. One
  // action means one snapshot and one exact inverse.
  // ADR 0105 sub-PR 5: which creatures are eligible is the server's
  // answer (the frame's FULL lookup, which the highlight setting never
  // touches); the row fields only name why the rest are not.
  const attackPlan = $derived(planAttackAll(view, actingID, legalActions));
  const attackAllReady = $derived(
    canDeclareAttackers && attackPlan.eligible.length > 0 && attackPlan.defenders.length > 0,
  );
  const attackBlockedHint = $derived(blockedSummary(attackPlan.blocked));

  // #1162: the last seat an "attack with all" click aimed at, so a
  // refusal can be correlated back to which target's declaration it
  // was — attack_tax_unpaid carries no card_id (ADR 0080: the refusal
  // is about the whole declaration, not one creature) and no target
  // either, so this is the same optimistic-stash shape
  // lastCastByCardID uses for a cast retry, sized down to "the one
  // bulk attack that can be in flight at a time."
  //
  // #1533: with the action frame's id beside it, so only the server's
  // answer to THAT frame opens a picker (bulkAttackRefusal). Under
  // Silent Arbiter the common refusal is a single click-declared
  // attacker, and it must stay the plain toast.
  let lastAttackAllAttempt = $state<BulkAttackAttempt | null>(null);

  function sendBulkAttack(defenderSeatID: string, params: AttackAllParams): void {
    combatSelection = null;
    // #3266: Attack all declares at once and replaces the staged set.
    attackStage = [];
    const frameID = client.sendAction("declare_attackers", actingPlayer, params);
    lastAttackAllAttempt = frameID ? { defenderSeatID, frameID } : null;
    play("attack");
  }

  function attackAllAt(defenderSeatID: string): void {
    // ADR 0130 §7 (owner decision 1): with a creature that may be
    // exerted among the attackers, "Attack with all" opens the picker
    // so the player sees its Exert toggles, rather than sending a
    // declaration that answers "no" for them.
    if (exertChoiceAt(attackPlan, defenderSeatID) || enlistChoiceAt(attackPlan, defenderSeatID)) {
      openAttackPicker(defenderSeatID);
      return;
    }
    // #4198: a Phyrexian tax is a question (mana or life per symbol),
    // which the picker asks beside the rows.
    if (
      attackLifeAsks(
        view,
        eligibleAt(attackPlan, defenderSeatID).map(() => defenderSeatID),
        actingLife,
      )
    ) {
      openAttackPicker(defenderSeatID);
      return;
    }
    const params = attackAllParams(attackPlan, defenderSeatID);
    if (!params) return;
    sendBulkAttack(defenderSeatID, params);
  }

  // #1162: the attack-tax subset + lock-a-land picker
  // (AttackDeclarationModal.svelte). `attackPickerDefenderID` doubles
  // as open/closed, matching autoTapCardID's own convention.
  //
  // Opens two ways: reactively, when an "attack with all" click comes
  // back `attack_tax_unpaid` (a swing the seat can only partly
  // afford), and proactively, from the "choose attackers…" link
  // beside a taxed target — a seat that already knows it can't afford
  // everything shouldn't have to click the full button and wait for
  // the rejection first.
  let attackPickerDefenderID = $state<string | null>(null);

  // #3586: what the declare-attackers step starts with, once per step.
  // `attackDefaultKey` latches the first frame of this step on which the
  // viewer could declare (turn sequence and number, see attackStepKey),
  // whatever was done then, so a player who un-stages is not re-staged
  // and an empty declaration the server refuses is not sent again. It
  // resets when the step ends, so an extra combat gets its own.
  let attackDefaultKey: string | null = null;
  // The empty declaration it sent: one the server never took is decided
  // again on the next frame.
  let attackDefaultFrame: string | null = null;
  $effect(() => {
    // #9317: no click asked for it, so only the device in use sends it.
    if ($usedElsewhere) {
      attackDefaultKey = null;
      return;
    }
    if (
      attackDefaultFrame !== null &&
      $lastSeq !== lastAutoPassedSeq &&
      ($droppedFrames?.has(attackDefaultFrame) ||
        ($lastError?.replyTo === attackDefaultFrame && $lastError.code === ErrorCode.StaleSeq))
    ) {
      attackDefaultFrame = null;
      attackDefaultKey = null;
    }
    const key = attackStepKey(view?.turn);
    if (key !== null && (attackDefaultKey === key || attackCommit)) return;
    const step = attackDefaultStep(attackDefaultKey, key, {
      mode: $settings.gameplay.attackDefault,
      canDeclare: canDeclareAttackers,
      plan: attackPlan,
      // The stops grid's declare attackers box (our own turn's column)
      // or a manual pin; the same two the autopass decision reads.
      stopped:
        stepStopFor($settings.gameplay, "declare_attackers", true) === true ||
        $manualStops.has("declare_attackers"),
      holding: $holdPriority || !!autopassGates.undoneHere,
      promptOpen:
        !!view?.pending_choices?.some((c) => c.chooser === viewerID) ||
        owesAttackRequirement(view, viewerID) ||
        owesChosenDeclaration(view, actingID) ||
        combatSelection !== null ||
        attackPickerDefenderID !== null,
    });
    attackDefaultKey = step.latch;
    const act = step.action;
    if (!act) return;
    if (act.kind === "stage") {
      attackStage = act.stage;
    } else {
      // The "No attacks" primary: a plain pass, which the server takes
      // as declaring no attackers.
      const seq = $lastSeq;
      if (seq === lastAutoPassedSeq) return;
      lastAutoPassedSeq = seq;
      cancelPendingPass();
      attackDefaultFrame = sendPass(actingPlayer, NO_ATTACKS_PASS_REASON, false, false, true);
    }
  });

  // #1533: the server's sentence for the limit refusal the picker was
  // opened from, shown at its top. Null for any other opening.
  let attackPickerLimitReason = $state<string | null>(null);

  // bulkRefusal is non-null exactly when $lastError is the server's
  // answer to the LAST "attack with all" frame and is one the picker
  // can answer: an unpaid tax (#1162) or a count limit (#1533). A
  // derived read rather than an effect that writes its own dependency,
  // so there is nothing here to loop.
  const bulkRefusal = $derived(bulkAttackRefusal($lastError, lastAttackAllAttempt));
  const attackLimitRefusalDefenderID = $derived(
    bulkRefusal?.kind === "limit" ? bulkRefusal.defenderSeatID : null,
  );
  // A used-up limit (room 0) leaves nothing to pick; the refusal then
  // explains and offers no picker. An unpublished room (null) still
  // offers it: the server refuses an over-full pick again and says so.
  const attackLimitRefusalRoom = $derived(
    attackLimitRefusalDefenderID ? attackLimitOn(view, attackLimitRefusalDefenderID) : null,
  );

  // #4423: set when the picker was opened by a token group's attack,
  // whose confirm adds to the creatures already staged by clicking
  // rather than replacing them. "Attack with all" leaves it null: it is
  // the action that asks for the reset. #4430: it is the group's
  // members, so the picker opens with only them (and what is already
  // staged at that seat) checked.
  let attackPickerGroup = $state<string[] | null>(null);
  function openAttackPicker(defenderSeatID: string, groupIDs: string[] | null = null): void {
    attackPickerLimitReason = null;
    attackPickerGroup = groupIDs;
    attackPickerDefenderID = defenderSeatID;
  }
  function openAttackPickerFromRefusal(): void {
    if (!bulkRefusal) return;
    attackPickerLimitReason = bulkRefusal.kind === "limit" ? ($lastError?.message ?? null) : null;
    attackPickerGroup = null;
    attackPickerDefenderID = bulkRefusal.defenderSeatID;
    client.lastError.set(null);
  }
  function dismissAttackTaxRefusal(): void {
    client.lastError.set(null);
  }
  function confirmAttackPicker(
    attackerIDs: string[],
    lockedSources: string[],
    exertIDs: string[] = [],
    phyrexianLife = 0,
    enlist: Record<string, string> = {},
    band: string[] = [],
  ): void {
    const defenderSeatID = attackPickerDefenderID;
    const keepsStage = attackPickerGroup !== null;
    attackPickerDefenderID = null;
    attackPickerGroup = null;
    if (!defenderSeatID) return;
    attackPickerLimitReason = null;
    const params = attackAllParams(attackPlan, defenderSeatID, {
      only: attackerIDs,
      lockedSources,
      // ADR 0130 §7: the rows whose Exert toggle the player turned on.
      exert: exertIDs,
      // #5658: the creature each row enlists.
      enlist,
      // #4198: the Phyrexian symbols of the tax paid with life.
      phyrexianLife,
      // ADR 0224: the rows the player toggled into one band.
      band,
    });
    if (!params) return;
    if (keepsStage) {
      // #4423: one declaration carries the picker's choice and the rest
      // of the staged set. A creature staged at this seat is a row the
      // player could uncheck; one staged at another seat stays aimed
      // there unless they checked it here (#4430). The picker sized the
      // Phyrexian payment over the same set.
      const shown = new Set(eligibleAt(attackPlan, defenderSeatID).map((c) => c.instance_id));
      const chosen = params.attackers.map((a) => a.attacker);
      params.attackers = [
        ...params.attackers,
        ...keptBesidePick(attackStage, defenderSeatID, shown, chosen),
      ];
    }
    sendBulkAttack(defenderSeatID, params);
  }
  // #1724: "Attack <seat> with N" from a token group's list. The same
  // bulk declaration the picker above confirms — one action, one undo —
  // so an attack tax or a count limit is refused and offered back
  // exactly as it is for "attack with all".
  function declareGroupAttackers(attackerIDs: string[], defenderSeatID: string): void {
    if (!canDeclareAttackers) return;
    // ADR 0130 §7: a group with a member that may be exerted is asked
    // about in the picker, like "Attack with all".
    if (
      attackerIDs.some((id) => attackPlan.exertable.includes(id) || id in attackPlan.enlistable)
    ) {
      openAttackPicker(defenderSeatID, attackerIDs);
      return;
    }
    // #4198: the picker asks mana or life for a Phyrexian tax.
    if (
      attackLifeAsks(
        view,
        attackerIDs.map(() => defenderSeatID),
        actingLife,
      )
    ) {
      openAttackPicker(defenderSeatID, attackerIDs);
      return;
    }
    const params = attackAllParams(attackPlan, defenderSeatID, { only: attackerIDs });
    if (!params) return;
    // #4423: a group's attack is staged, like a click on one creature,
    // and joins whatever else is staged. Sending it here as its own
    // declaration emptied the stage, dropping the creatures the player
    // had already chosen, and left no way to change the count.
    combatSelection = null;
    attackStage = stageMany(attackStage, params.attackers);
  }
  // #4423: take a group's picked members back out of the staged set.
  function unstageGroupAttackers(attackerIDs: string[]): void {
    attackStage = unstageMany(attackStage, attackerIDs);
  }
  function cancelAttackPicker(): void {
    attackPickerDefenderID = null;
    attackPickerGroup = null;
    attackPickerLimitReason = null;
  }

  // The inverse of a wide declaration is undo, not a bulk "unattack":
  // nothing in the engine records which creatures the declaration
  // tapped, so clearing declarations afterwards would strand them
  // tapped and not attacking — strictly worse than never having
  // clicked. Because the bulk declare is one room.Apply, a single
  // undo restores tap state and declarations together. That undo is
  // the action dock's one Undo, in its toggles row, a click away for
  // the whole step (ADR 0111 PR 3).
  // `pastAutomatic` takes back the move under a pass the client made by
  // itself, too: one move to the player, one undo (#8909).
  function undo(pastAutomatic = false): void {
    const takesBackPass = passNotice?.actionsSent === client.actionsSent;
    const frame = client.sendAction(
      "undo",
      undefined,
      pastAutomatic ? { past_automatic: true } : undefined,
    );
    if (!frame) return;
    undoneAt = { frame, sent: client.actionsSent, seq: $lastSeq };
    // The player is back in their turn: End turn goes with the passes it
    // made, and so does a Skip to my turn pressed this turn (#9316, #9321).
    endTurnRun = null;
    if (inMarkedTurn(skipPressedIn, view)) autopassEnabled = false;
    // The dock must not go on saying "Passed for you" about that pass.
    if (takesBackPass) passNotice = null;
  }

  // The dock's Undo and its key. #8909: while the player is choosing
  // targets, modes, X or a cost, Undo backs out of that. The pass line's
  // Undo names the pass it takes back, so it stays `undo`.
  function undoOrBackOut(): void {
    const back = undoBacksOut($activeDockRequest);
    if (back) back.onPress();
    else undo(true);
  }

  // #1279: the viewer is a defender whose block declaration is still
  // open. Since #1501 nobody holds priority while a defender declares
  // (CR 509.1), so this is how they say "done". Whatever they have
  // staged is the declaration; nothing staged is "no blocks".
  // ADR 0167 §9: the acting seat's. A controlled seat is the active
  // player and never blocks, so this is the viewer's own declaration,
  // offered while they are on their own board.
  const viewerBlocksPending = $derived(blockDeclarationPending(view, actingID));
  // #5375 (ADR 0221): the CR 509.1d block tax on the acting seat's
  // blocks, server-priced.
  const viewerBlockTax = $derived(blockTaxFor(view, actingID));
  const viewerStagedBlocks = $derived(
    actingID && view
      ? view.battlefield.cards.filter((c) => c.controller === actingID && !!c.blocking_target)
          .length
      : 0,
  );
  // Owner decision 2026-10-02 (ADR 0111 PR 4): when the dock's primary
  // is No blocks and the defender holds priority in this window, one
  // click declares no blocks AND passes priority, as one click on
  // `next` did before PR 3 put No blocks in its place. Done blocking,
  // after blockers are staged, is a separate confirm and does not pass.
  // #1501: priority is parked while a defender declares, so the pass
  // half only fires for a defender who holds priority anyway (a table
  // restored from before #1501 mid-step).
  //
  // The two actions are sent in order, never together: finish_blocks
  // first, and pass_priority only once a snapshot shows the server
  // accepted it (the viewer's declaration is no longer pending). Then
  // only if the viewer still holds priority: completing the LAST
  // pending declaration hands priority to the active player (CR 509.2,
  // 117.3a, block_completion.go), and a pass sent blind would be
  // refused ("you do not hold priority") or, worse, pass a later window.
  // The pass is deduped against autopass by the frame's seq
  // (lastAutoPassedSeq), so the window is passed once. An error frame
  // answering the finish_blocks calls it off.
  let noBlocksPass = $state<{ frame: string; seq: number } | null>(null);
  function finishBlocks(): void {
    if (!actingID) return;
    combatSelection = null;
    blockPick = NO_BLOCK_PICK;
    blockListOpen = false;
    const declining = viewerStagedBlocks === 0;
    const holding = actingHasPriority;
    const send = (cost: CombatCostParams = {}): void => {
      if (!actingID) return;
      // #5375 (ADR 0221): staged blocks under a block tax pay it as the
      // declaration completes; auto_tap lets the server tap for it.
      // #6190: a non-mana cost rides the same action, from the sheet.
      const payload = { ...(finishBlocksParams(viewerBlockTax) ?? {}), ...cost };
      const frame = client.sendAction(
        "finish_blocks",
        actingID,
        Object.keys(payload).length > 0 ? payload : undefined,
      );
      noBlocksPass = declining && holding && frame ? { frame, seq: $lastSeq } : null;
    };
    // #6190: what the staged blocks owe in permanents is named before
    // the declaration completes (CR 509.1d).
    if (!declining && askBlockCost("Done blocking", send)) return;
    send();
  }
  $effect(() => {
    const p = noBlocksPass;
    if (!p) return;
    const err = $lastError;
    if (err?.replyTo === p.frame && err.code !== UNANSWERED_ERROR_CODE) {
      noBlocksPass = null;
      return;
    }
    const seq = $lastSeq;
    if (view?.turn?.step !== "declare_blockers") {
      noBlocksPass = null;
      return;
    }
    // Not answered yet: no newer frame, or a newer one that still has
    // the declaration open (someone else's action landed first).
    if (seq <= p.seq || viewerBlocksPending) {
      if ($droppedFrames?.has(p.frame)) noBlocksPass = null;
      return;
    }
    noBlocksPass = null;
    if (!actingHasPriority) return;
    if (view.pending_choices?.some((c) => c.chooser === viewerID)) return;
    if (seq === lastAutoPassedSeq) return;
    lastAutoPassedSeq = seq;
    passPriority(NO_BLOCKS_PASS_REASON, true);
  });

  function declareBlockTarget(attackerCardID: string): void {
    dispatchBlock({ kind: "attacker", id: attackerCardID });
  }

  // ---- Blocking on the board (#3898) ----
  // Live while the acting seat is a defender still declaring.
  const blockCtx = $derived<BlockContext | null>(
    actingID && view && combatMode === "block" && viewerBlocksPending && !gameEnded
      ? { view: actingView ?? view, viewerID: actingID, legal: legalActions }
      : null,
  );
  function dispatchBlock(ev: BlockEvent): void {
    if (!blockCtx) return;
    const r = reduceBlockPick(blockPick, ev, blockCtx);
    blockPick = r.state;
    // A click on an attacker the creature can't block: the dock says
    // why, for a touch screen with no tooltip to read.
    blockNote = r.refused ?? "";
    for (const s of r.send) client.sendAction(s.type, actingPlayer, s.params);
    if (r.send.some((s) => s.type !== "remove_from_combat")) play("block");
  }
  // The list's button for one creature on one attacker: the board's two
  // clicks, or the click that joins a group being collected.
  function pairFromList(blocker: string, attacker: string): void {
    if (blockPick.group?.attacker === attacker) {
      dispatchBlock({ kind: "own", id: blocker });
      return;
    }
    blockPick = { selected: blocker, group: null };
    dispatchBlock({ kind: "attacker", id: attacker });
  }
  function clearFromList(blocker: string): void {
    blockPick = { selected: blocker, group: null };
    dispatchBlock({ kind: "remove" });
  }
  // A new frame drops what it made stale; the end of the declaration
  // drops everything.
  $effect(() => {
    const ctx = blockCtx;
    if (!ctx) {
      if (untrack(() => blockPick) !== NO_BLOCK_PICK) blockPick = NO_BLOCK_PICK;
      blockListOpen = false;
      return;
    }
    const cur = untrack(() => blockPick);
    const live = liveBlockPick(cur, ctx);
    if (live !== cur) blockPick = live;
  });
  // What the board draws: rings, greyed attackers with their reasons,
  // the group's dashed lines, and the piles fanned out.
  $effect(() => {
    const ctx = blockCtx;
    if (!ctx) {
      if (get(blockBoard) !== null) blockBoard.set(null);
      if (get(fannedPiles).size > 0) fannedPiles.set(new Set());
      return;
    }
    const { selected, group } = blockPick;
    blockBoard.set({
      viewerID: ctx.viewerID,
      incoming: new Set(incomingAttackers.map((c) => c.instance_id)),
      selected,
      group,
      targets: group
        ? groupTargets(ctx, group)
        : selected
          ? blockTargets(ctx, selected)
          : new Map(),
    });
  });
  onDestroy(() => {
    blockBoard.set(null);
    fannedPiles.set(new Set());
  });
  // Look up a card's name + controller-name by instance ID. Used to
  // label the combat-hint banner during selection.
  function cardLabel(cardID: string): { name: string; controller: string } {
    if (!view) return { name: "?", controller: "?" };
    const c = view.battlefield.cards.find((x) => x.instance_id === cardID);
    if (!c) return { name: "?", controller: "?" };
    const ctrl = seats.find((s) => s.id === c.controller);
    return { name: c.name, controller: ctrl?.name ?? "?" };
  }

  function keepHand(): void {
    if (!viewerID) return;
    client.sendAction("keep_hand", viewerID);
  }

  // ADR 0121 §3: the opening roll's three verbs. The host's button is
  // not player-scoped (the server records whoever pressed it).
  function rollOpening(): void {
    if (!viewerID) return;
    client.sendAction("roll_opening", viewerID);
  }
  function hostRollRemaining(): void {
    client.sendAction("host_roll_remaining");
  }
  function chooseStartingPlayer(seat: number): void {
    if (!viewerID) return;
    client.sendAction("choose_starting_player", viewerID, { seat });
  }

  function mulliganDecide(): void {
    if (!viewerID) return;
    // The London mulligan (ADR 0168): the server draws seven inside the
    // window whatever hand_size says, and asks for the cards to bottom
    // when this seat keeps.
    client.sendAction("mulligan", viewerID, { hand_size: 7 });
    play("shuffle");
  }

  // #6126: Serum Powder. The server exiles the hand and deals as many
  // cards; this seat then decides again.
  function mulliganExileHand(): void {
    if (!viewerID || !exileHandMove) return;
    client.sendAction("mulligan_exile_hand", viewerID, exileHandMove.params ?? {});
  }

  // S9-13: No-Regrets Egret. The server reveals the card and shows this
  // seat the top of its library; it then decides again.
  function mulliganRevealLook(): void {
    if (!viewerID || !revealLookMove) return;
    client.sendAction("mulligan_reveal_look", viewerID, revealLookMove.params ?? {});
  }

  // Concede ends the player's game: the ⋯ menu asks first, in a confirm that
  // opens where the menu was (GameMenu.svelte). This runs once it is
  // accepted.
  function concede(): void {
    if (!viewerID || viewerEliminated || gameEnded) return;
    client.sendAction("concede", viewerID);
  }

  // ADR 0222 §3: the match's own verbs. Conceding the match is as final
  // as conceding a game, and both of its doors ask first.
  function concedeMatch(): void {
    if (!viewerID || gameEnded) return;
    client.sendAction("concede_match", viewerID);
  }
  function setMatchDeck(main: string[]): void {
    if (!viewerID) return;
    client.lastError.set(null);
    client.sendAction("set_match_deck", viewerID, { main });
  }
  function choosePlayFirst(playFirst: boolean): void {
    if (!viewerID) return;
    client.sendAction("choose_play_first", viewerID, { play_first: playFirst });
  }
  function sideboardReady(ready: boolean): void {
    if (!viewerID) return;
    client.sendAction("sideboard_ready", viewerID, { ready });
  }

  // #9509: what a toggle key just did, for a screen reader. The count makes
  // the same words said twice two announcements.
  let toggleNews = $state.raw({ n: 0, text: "" });
  function sayToggle(text: string): void {
    toggleNews = { n: untrack(() => toggleNews.n) + 1, text };
  }

  // ---- Keyboard shortcuts (ADR 0047) ----
  //
  // The single global listener lives at the app shell; this route
  // publishes what its keys DO and what the seat's situation IS, and
  // takes both back down on destroy. Nothing about key matching,
  // typing detection or modal precedence is decided here — see
  // lib/shortcuts.ts, which is where all of it is unit-tested.
  //
  // Every handler is an existing function, not a parallel
  // implementation: the key and the button fire the same code, so a
  // fix to one is a fix to both.
  onMount(() =>
    registerShortcutHandlers({
      // #3266: the key presses the primary, so it commits a staged attack.
      passPriority: pressPrimary,
      passTurn,
      undo: undoOrBackOut,
      // Availability guarantees exactly one defender here — the
      // enablement rule refuses to guess between opponents.
      attackAll: () => {
        const only = attackPlan.defenders[0];
        if (only) attackAllAt(only.id);
      },
      // #9509: a key says what it did. The dock's buttons say it themselves
      // (aria-pressed), so only the keys and the hold's own end speak here.
      holdPriority: () => {
        sayToggle(toggleHoldPriority() ? "Hold on" : "Hold off");
      },
      toggleAutopass,
      toggleNoInteraction: () => {
        sayToggle(toggleNoInteraction() ? `${L.noInteraction} on` : `${L.noInteraction} off`);
      },
      // #10138: the stack panel's Resolve all.
      resolveAll: () => {
        const wasOn = $resolveAllRun !== null;
        const on = pressResolveAll();
        sayToggle(
          on || wasOn ? `${L.resolveAll} ${on ? "on" : "off"}` : "Nothing to resolve all of",
        );
      },
      toggleBluff: () => {
        const on = pressBluff();
        if ($settings.gameplay.passMode !== "smart") {
          sayToggle("Bluffing needs Smart auto-pass");
        } else sayToggle(on ? "Bluff on" : "Bluff off");
      },
      nextArea: () => goToArea(1),
      previousArea: () => goToArea(-1),
      toggleGameLog,
      drawCard: draw,
      sortHand: () => {
        requestNextHandSort();
      },
    }),
  );

  // Publish the seat's situation on every frame. Each field is a read
  // of something the server stamped or of local UI state; the
  // enable / disable decision itself is shortcuts.shortcutAvailability.
  $effect(() => {
    setShortcutContext({
      // A spectator has no seat, and the log's key is still theirs.
      atTable: !!view && (!!viewerID || isSpectator),
      spectator: isSpectator,
      replaying,
      gameOver: gameEnded,
      eliminated: viewerEliminated,
      activePlayer: actingIsActive,
      // The server's own answer (GameView.legal_moves, ADR 0033 §1).
      // undefined on a frame that carried no list, which the
      // availability rule treats as "no information" and stays
      // permissive about. ADR 0167: the acting seat's moves.
      passLegal: hasPassMove(actingView),
      tableWait: tableWaitLine(actingView),
      openChoice: $flowOpen ? PLAYS_HELD_REASON : "",
      attackToSend:
        canDeclareAttackers && (attackStage.length > 0 || owesAttackRequirement(view, actingID)),
      // Admin undo bypasses the caller / budget gates, as the server
      // does (the dock's Undo reads the same canSpendUndo).
      // null means "no budget gate": an admin bypasses it, and so
      // does an unlimited table, whose seats report -1 remaining —
      // a number the shortcut's `<= 0` test would read as exhausted.
      undosRemaining:
        undoBlocked !== null
          ? 0
          : adminUnseated || undoUnlimited
            ? null
            : (viewerSeat?.undos_remaining ?? 0),
      attackAllEligible: canDeclareAttackers && !tableHeld(view) ? attackPlan.eligible.length : 0,
      attackAllDefenders: canDeclareAttackers ? attackPlan.defenders.length : 0,
    });
  });

  // Key hints for the on-screen controls. Rendered from the SAME
  // binding map the dispatcher uses, so a rebound key updates the
  // tooltip too and a hint can never advertise a key that does
  // nothing.
  const mac = isMacLike();
  const keys = $derived(effectiveBindings($settings.shortcuts.bindings));
  function keyHint(chord: string): string {
    if (!$settings.shortcuts.enabled || !chord) return "";
    return ` (${formatChord(chord, mac)})`;
  }

  // ---- Combat in the action dock (ADR 0111 PR 3) ----
  // Each is a request (lib/dock.ts) mounted beside the dock while it
  // applies; lib/combatDock.ts builds what the dock draws.
  //
  // The attack row, for the whole declare-attackers step, so the count
  // stays live as creatures are declared one by one. It stays after
  // the last one is declared ("N declared"), and while a refusal of the
  // last attack-with-all waits for an answer.
  // #8786: not while the table waits for a prompt: an attack is no more on
  // offer then than a pass.
  const attackRowShown = $derived(
    canDeclareAttackers &&
      !tableHeld(view) &&
      !mulligansOpen &&
      !gameEnded &&
      (attackAllReady || attackPlan.declared.length > 0 || bulkRefusal !== null),
  );
  const attackDockRequest = $derived(
    attackRowShown && view
      ? attackRowRequest({
          view,
          plan: attackPlan,
          ready: attackAllReady,
          blockedHint: attackBlockedHint,
          staged: attackStage.length,
          attackAllChord: keys.attackAll,
          seatColor,
          onAttackAll: attackAllAt,
          onChooseAttackers: openAttackPicker,
          refusal:
            bulkRefusal && $lastError
              ? {
                  kind: bulkRefusal.kind,
                  message: $lastError.message,
                  reason: $lastError.reason,
                  missing: $lastError.missing,
                  limitRoom: attackLimitRefusalRoom,
                  onChoose: openAttackPickerFromRefusal,
                  onDismiss: dismissAttackTaxRefusal,
                }
              : null,
        })
      : null,
  );
  // #1279: a defender still declaring blockers finishes from the dock's
  // primary, for the whole of their open declaration.
  const blockDockRequest = $derived(
    viewerBlocksPending && !mulligansOpen && !gameEnded && !blockListOpen
      ? blockRequest(
          viewerStagedBlocks,
          finishBlocks,
          blockCtx ? () => (blockListOpen = true) : undefined,
          blockTaxNote(viewerBlockTax),
          view && actingID ? incomingAttackLine(view, actingID) : "",
        )
      : null,
  );
  // #3898: the selected blocker, or the group being collected for a
  // menace attacker. Not while the list is open: the list says it.
  const blockPickDockRequest = $derived.by(() => {
    if (!blockCtx || mulligansOpen || blockListOpen) return null;
    const { selected, group } = blockPick;
    if (group) {
      return blockGroupRequest(
        cardLabel(group.attacker).name,
        group.blockers.length,
        group.need,
        () => dispatchBlock({ kind: "cancel" }),
      );
    }
    if (!selected) return null;
    const card = blockCtx.view.battlefield.cards.find((c) => c.instance_id === selected);
    return blockSelectionRequest(
      cardLabel(selected).name,
      !!card?.blocking_target,
      () => dispatchBlock({ kind: "cancel" }),
      () => dispatchBlock({ kind: "remove" }),
      blockNote,
    );
  });
  // #5658: the selected attacker's enlist question, or null.
  const combatSelectionEnlist = $derived.by((): EnlistChoice | null => {
    const sel = combatSelection;
    if (sel?.kind !== "attacker" || sel.enlist === undefined) return null;
    const candidates = enlistCandidates(sel.cardID, legalActions, enlistTaken(attackStage));
    return {
      chosen: sel.enlist,
      options: enlistOptions(candidates, view?.battlefield.cards),
      onChoose: chooseEnlist,
    };
  });
  // The two-click combat flow's hint, with Cancel (and Escape).
  const selectionDockRequest = $derived(
    combatSelection && !mulligansOpen
      ? combatSelectionRequest(
          combatSelection.kind,
          // #4326: "Wolf and 2 more" while several are selected.
          selectionName(cardLabel(combatSelection.cardID).name, attackPickMore.length),
          () => (combatSelection = null),
          // ADR 0130 §7: "Attack" / "Attack and exert" for a creature
          // that may be exerted as it attacks.
          combatSelection.kind === "attacker" && combatSelection.exert !== undefined
            ? { chosen: combatSelection.exert, onChoose: chooseExert }
            : null,
          // #4326: an undeclared attacker with no question is one more
          // can join.
          combatSelection.kind === "attacker" &&
            combatSelection.exert === undefined &&
            combatSelection.enlist === undefined &&
            !isAttacking(combatSelection.cardID),
          // #5658: "Attack" / "Enlist <creature>" for a creature with
          // someone to enlist as it attacks.
          combatSelectionEnlist,
          attackPlaces(
            [combatSelection.cardID, ...attackPickMore].flatMap((id) => [
              ...legalActions.attackTargets(id),
            ]),
            view,
          ),
        )
      : null,
  );

  // ADR 0167 §9: a controlled player's dock waits with no actions while
  // another player plays their turn. It takes the action bar, so next
  // and End turn give way; the ⋯ menu keeps Concede (CR 723.6).
  const controlledDockRequest = $derived.by((): DockRequestModel | null => {
    if (!controlledBy || !view || gameEnded) return null;
    const alice = seats.find((s) => s.id === controlledBy.controller)?.name || "Another player";
    // #4154: only this declaration is theirs (Master Warcraft).
    if (controlledBy.until === "declarations") {
      const blocks = view.turn?.step === "declare_blockers";
      return {
        rank: "flow",
        label: "chosen declaration",
        tag: blocks ? "block" : "attack",
        tone: "gold",
        question: `${alice} is choosing your ${blocks ? "blockers" : "attackers"}`,
        detail: controlledBy.source_name,
        hint: blocks
          ? "They decide which of your creatures block and what each blocks."
          : "They decide which of your creatures attack; you then choose what each attacks.",
        primary: null,
        secondary: [],
      };
    }
    return {
      rank: "flow",
      label: "controlled turn",
      tag: "controlled",
      tone: "gold",
      question: `${alice} controls you this turn`,
      detail: controlledBy.source_name,
      hint: playingAsLine?.note ?? "You can still concede from the ⋯ menu.",
      primary: null,
      secondary: [],
    };
  });

  // #4154: the active player's half of an attack declaration another
  // player chose (Master Warcraft). Confirm sends every chosen attacker
  // at its target, paying the costs; Decline passes, which declines
  // them. lib/attackHandoff.ts builds it.
  const attackHandoffDockRequest = $derived(
    gameEnded || controlledBy
      ? null
      : attackHandoffRequest(
          view,
          actingID,
          (attacks) => {
            const send = (life: number): void => {
              client.sendAction(
                "declare_attackers",
                actingPlayer,
                confirmAttacksParams(attacks, life),
              );
              play("attack");
            };
            // #4198: a Phyrexian tax asks mana or life before it is paid.
            if (
              askAttackLife(
                attacks.map((a) => a.target),
                `Confirm attacks`,
                send,
              )
            ) {
              return;
            }
            send(0);
          },
          () => sendPass(actingPlayer, "declined the costs of the chosen attackers", false),
        ),
  );

  // The "Playing as" line for the dock. Left out while the dock's request
  // already says it: a controlled player's, and "Cat chose 2 attackers".
  const dockPlayingAs = $derived(
    playingAsLine && !controlledDockRequest && !attackHandoffDockRequest
      ? { line: playingAsLine, onToggle: togglePlayingAsBoard }
      : null,
  );

  // ---- Targeting and payment in the action dock (ADR 0111 PR 4) ----
  // The targeting walk's prompt (Done / Cancel), and the insufficient-
  // mana prompt (Auto-tap & cast / Cast anyway). lib/targetingDock.ts
  // builds what the dock draws.
  const targetingDockRequest = $derived(
    $targeting
      ? targetingRequest($targeting, view, {
          divideText: $divideText,
          onDone: confirmTargeting,
          onCancel: cancelTargeting,
          onBack: () => {
            // #9286: the first step has no Back. The focus goes to Done.
            keepFocus(() => document.querySelector<HTMLElement>(".action-dock .request-primary"));
            backTargeting();
          },
          // #4435: the legal players as buttons, for a player the board
          // hides behind a dialog or the hand.
          onPlayer: playerRowOn ? pickTargetPlayer : undefined,
          // #2394: the board pick's list fallback. Board leaves the
          // targeting flow once the choice is no longer board-answered,
          // and ChoicePromptModal opens it.
          onShowList: showChoiceAsList,
          // #3265: one target for every instance of a repeated trigger;
          // #3817: or for every copy of the card's, a second choice.
          share: {
            scope: $shareTargetScope,
            count: repeatsOf($targeting, view),
            card: cardRepeats($targeting, view),
            onScope: (s) => shareTargetScope.set(s),
          },
        })
      : null,
  );
  const manaDockRequest = $derived(
    manaOverride
      ? insufficientManaRequest(
          manaOverride.missing,
          cardNameAnywhere(manaOverride.cardID),
          {
            onAutoTap: openAutoTap,
            onCastAnyway: castAnyway,
            onCancel: dismissManaOverride,
          },
          { autoTapped: manaOverride.autoTapped },
        )
      : null,
  );
  // ---- Inline choices in the action dock (ADR 0111 PR 5) ----
  // The pending choices themselves are ChoicePromptModal's (it opens
  // their requests). These two are the table's: an open vote (a `step`
  // request: it never stops the game, so `next` stays), and, once the
  // game has ended, Back to lobby as the primary. The game-over banner
  // stays in the strip.
  const voteDockRequest = $derived(
    view?.vote && viewerID
      ? voteRequest({
          vote: view.vote,
          viewerID,
          seats: view.seats,
          onCast: (option) => sendAction("cast_vote", { option }, viewerID ?? undefined),
          // #4131: only the player who called the vote may end it.
          onEnd: mayEndVote(view.vote, viewerID, view.seats)
            ? () => sendAction("end_vote")
            : undefined,
        })
      : null,
  );
  // ADR 0146: a rules vote (Council's Judgment), read-only for every
  // seat but the one voting now, whose own ballot is an option_pick.
  const councilVoteDockRequest = $derived(
    view && viewerID
      ? councilVoteRequest(
          view.pending_choices?.find((c) => c.council_vote) ?? null,
          viewerID,
          view.seats,
          view.battlefield?.cards,
        )
      : null,
  );
  // ADR 0150 §5: an "unless any player pays" offer, read-only for every
  // seat but the one asked now, whose own prompt is a pay_unless (or, for
  // a per-land offer, ADR 0187, a choose_cards).
  const anyPlayerOfferDockRequest = $derived.by(() => {
    if (!view || !viewerID) return null;
    const link = view.pending_choices?.find((c) => c.any_player_offer) ?? null;
    if (!link) return null;
    const name = findCardView(view, link.source)?.name || "a card";
    return anyPlayerOfferRequest(link, viewerID, view.seats, name, view.battlefield?.cards);
  });
  // ADR 0177 §2: the table may move on without a player who is gone.
  // Offered only to the seats that decide (§3); the server checks again.
  // A minute clock keeps the sheet's "offline for N minutes" current.
  let awayNow = $state(Date.now());
  let awayBusy = $state(false);
  let awayError = $state<string | null>(null);
  const awaySeat = $derived(awayOfferFor(view, viewerID, isAdmin));
  $effect(() => {
    if (!awaySeat) return;
    awayNow = Date.now();
    const t = setInterval(() => (awayNow = Date.now()), 15000);
    return () => clearInterval(t);
  });
  // #9352: "Concede for" a player whose team goes out with them asks first.
  let awayConfirming = $state(false);
  // A new seat, or the same seat gone again, starts with no error.
  // By id: the seat itself is a new object in every frame.
  const awaySeatID = $derived(awaySeat?.id ?? null);
  $effect(() => {
    void awaySeatID;
    awayError = null;
    awayConfirming = false;
  });
  async function answerAway(seatID: string, action: AwayAction): Promise<void> {
    awayBusy = true;
    awayError = null;
    try {
      await answerAwaySeat(gameID, seatID, action);
    } catch (e) {
      awayError = e instanceof Error ? e.message : String(e);
    } finally {
      awayBusy = false;
      awayConfirming = false;
    }
  }
  const awayDockRequest = $derived.by(() => {
    const s = awaySeat;
    if (!s || gameEnded) return null;
    const out = goesOutWith(view?.seats ?? [], s);
    if (awayConfirming && out.length > 0) {
      return awayConcedeConfirmRequest({
        seat: s,
        out,
        viewerID,
        busy: awayBusy,
        onConcede: () => void answerAway(s.id, "concede"),
        onCancel: () => (awayConfirming = false),
      });
    }
    return awayOfferRequest({
      seat: s,
      now: awayNow,
      busy: awayBusy,
      error: awayError,
      onAnswer: (action) => {
        if (action === "concede" && out.length > 0) awayConfirming = true;
        else void answerAway(s.id, action);
      },
    });
  });
  // ADR 0177 §6: the viewer's own seat, while a bot plays it.
  const standInSeat = $derived(gameEnded ? null : standInSelf(view, viewerID));
  let takeBackBusy = $state(false);
  let takeBackError = $state<string | null>(null);
  async function takeBack(): Promise<void> {
    takeBackBusy = true;
    takeBackError = null;
    try {
      await takeBackSeat(gameID);
    } catch (e) {
      takeBackError = e instanceof Error ? e.message : String(e);
    } finally {
      takeBackBusy = false;
    }
  }

  // ADR 0150 §5: a cast parked on an assist helper. The caster's line
  // carries Cancel request (owner decision 5); every other seat but the
  // helper, whose own prompt is the pay_amount, reads it.
  const assistDockRequest = $derived.by(() => {
    if (!view || !viewerID) return null;
    const ask = view.pending_choices?.find((c) => c.assist) ?? null;
    if (!ask) return null;
    return assistRequest(ask, viewerID, view.seats, () =>
      client.sendAction("cancel_assist", viewerID ?? undefined, { choice_id: ask.id }),
    );
  });
  // #2919: Back to lobby is held for a moment after the game ends, so a
  // click meant for `next`, whose corner it takes, cannot leave the table.
  let gameOverArmed = $state(false);
  $effect(() => {
    gameOverArmed = false;
    if (!gameEnded) return;
    const t = setTimeout(() => (gameOverArmed = true), GAME_OVER_GRACE_MS);
    return () => clearTimeout(t);
  });
  // #3285, ADR 0164: the host's Rematch, and the others' Join / No thanks.
  // Offering and accepting swap this tab to a seat at the new table: the
  // host lands in the lobby to start it, the others on its board.
  const rematch = $derived(rematchPlan(view, viewerID, isPracticeGame(gameID)));
  let rematchBusy = $state(false);
  async function runRematch(
    go: () => Promise<{ gameID?: string } | void>,
    role: "host" | "guest" = "guest",
  ): Promise<void> {
    if (rematchBusy) return;
    rematchBusy = true;
    heldSession = $session;
    let leaving = false;
    try {
      const s = await go();
      if (s && s.gameID) {
        leaving = true;
        navigate(rematchHash(role, s.gameID));
      }
    } catch (err) {
      lastError.set({
        code: "rematch",
        message: err instanceof Error ? err.message : "could not set up the rematch",
        at: new Date(),
      });
    } finally {
      rematchBusy = false;
      if (!leaving) heldSession = null;
    }
  }
  const rematchActions = {
    onOffer: () => void runRematch(() => offerRematch(gameID), "host"),
    onOpen: (id: string) => navigate(rematchHash("host", id)),
    onAccept: () => void runRematch(() => acceptRematch(gameID)),
    onLeave: () => void runRematch(() => leaveRematch(gameID)),
  };
  // A draft's match has no rematch (its draft pairs the next round), and
  // its way out is the draft.
  const gameOverDockRequest = $derived(
    !gameEnded
      ? null
      : matchDraft
        ? gameOverRequest(back, gameOverArmed, undefined, L.draftBackToDraft)
        : gameOverRequest(back, gameOverArmed, {
            plan: rematch,
            busy: rematchBusy,
            ...rematchActions,
          }),
  );

  // ---- The ⋯ menu (ADR 0111 PR 7, owner decision 3) ----
  // The sandbox tools, life history, the table, spawn, the vote
  // launcher, navigation and Concede. A seated player's is the last chip
  // on the action dock's toggles row and opens upward. A viewer with no
  // dock (a spectator, an admin with no seat here) keeps a smaller one
  // on the command bar: life history, the table and navigation, nothing
  // that acts on a seat. Neither is drawn while the dev replay scrubber
  // shows a past frame: `view` is history then, and every entry acts on
  // the LIVE game.
  // The admin switch (ADR 0112 §2 item 9). The table has no header, so
  // an allowlisted person switches here. The server then closes this
  // socket with 4001 and the handler above brings it back with the
  // binding the new mode allows. A refusal shows the server's message.
  const adminChip = $derived(adminChipFor(sess));
  async function toggleAdminMode(): Promise<void> {
    if (adminChip?.kind !== "switch") return;
    try {
      await switchAdminMode(!adminChip.on);
    } catch (err) {
      lastError.set({
        code: "admin_mode",
        message: err instanceof Error ? err.message : "could not switch admin mode",
        at: new Date(),
      });
    }
  }

  // ADR 0193's 2026-10-30 amendment (#4736): the ⋯ menu's "Record loop",
  // drawn for every viewer, enabled for a seat in an active game with no
  // loop standing (a prompt partway through a resolution included).
  const recordLoop = $derived(
    recordLoopEntry(view, viewerID, {
      seated: dockShown,
      eliminated: viewerEliminated,
      controlled: !!controlledBy,
      viewerHasPriority: actingHasPriority && actingID === viewerID,
    }),
  );
  const menuOptions = $derived<GameMenuOptions>({
    seated: dockShown,
    eliminated: viewerEliminated,
    gameEnded,
    // #10219: the tooltip's commander damage, absent at an Oathbreaker table.
    commanders: !view?.no_commanders && countsCommanderDamage(view?.settings?.format),
    drawKey: keyHint(keys.drawCard) ? formatChord(keys.drawCard, mac) : "",
    drawTitle: `draw a card${keyHint(keys.drawCard)}`,
    canManage,
    spawnAvailable,
    discordLink: canLinkDiscord({
      role: sess?.principal.role,
      discordEnabled,
      isBotSeat: Boolean(viewerSeat?.is_bot),
      practice: $practiceTable?.gameID === gameID,
    })
      ? { href: discordLinkHref(gameID), label: linkDiscordLabel(Boolean(viewerSeat?.discord_id)) }
      : null,
    myGames: signedInUserID(sess) !== null,
    // #2984: report another human seat to the server's admins. The
    // practice table's only other seat is a bot, so it offers none.
    reportTargets: dockShown ? reportTargets(seats, viewerID) : [],
    onReport: async (targetID, reason, kind) => {
      await reportPlayer(gameID, targetID, reason, kind === "spectator" ? "spectator" : "seat");
    },
    // #3113: who is watching, to report one, and (host or admin) to
    // remove or block one in any game state. A practice table has none.
    loadSpectators:
      dockShown && $practiceTable?.gameID !== gameID ? () => fetchSpectators(gameID) : undefined,
    canRemoveSpectators: canManage && $practiceTable?.gameID !== gameID,
    onRemoveSpectator: (spectatorID, block) => removeSpectator(gameID, spectatorID, { block }),
    adminMode: adminChip?.kind === "switch" ? { on: adminChip.on } : null,
    onAdminMode: () => void toggleAdminMode(),
    voteOpen: !!view?.vote,
    tableRoll:
      dockShown && !viewerEliminated && view?.state === "active" && !controlledBy
        ? { ready: !tableRollCooling }
        : null,
    // ADR 0167 §4: no sandbox for either player of a controlled turn.
    sandbox: !sandboxClosed,
    onTableRoll: rollAtTable,
    // ADR 0193 §9: start a loop recording, from the menu (#4736: never
    // hidden; disabled with its reason where nobody could).
    recordLoop,
    onRecordLoop: () => {
      if (recordLoop.enabled && viewerID) sendAction("loop_record_start", undefined, viewerID);
    },
    // #3016: forget every trigger order this seat asked to reuse.
    forgetTriggerOrders:
      dockShown && view?.state === "active" ? (viewerSeat?.trigger_order_memory_count ?? 0) : 0,
    onForgetTriggerOrders: () => forgetTriggerOrder(""),
    // #3028: the one-time hand sorts, for a seat holding more than one
    // card. The hand itself has no sort button.
    sortHand: dockShown && (viewerSeat?.hand.cards.length ?? 0) > 1,
    sortKey: keyHint(keys.sortHand) ? formatChord(keys.sortHand, mac) : "",
    onSortHand: requestHandSort,
    // ADR 0125 §6: the Help group. The tutorial is replayed on this
    // tab's practice table only, as the coach's Replay does.
    practice: $practiceTable?.gameID === gameID,
    onTableTips: () => replayTips("table", HINTS),
    onShortcuts: openShortcutsHelp,
    onReplayTutorial: replayPractice,
    // ADR 0143 §4.2: the sandbox jump, for the active seat only.
    sandboxPassTurn: viewerIsActive && view?.state === "active" && !mulligansOpen && !sandboxClosed,
    onSandboxPassTurn: () => client.sendAction("pass_turn"),
    onDraw: draw,
    onUntapAll: untapAll,
    onShuffle: shuffle,
    onMulligan: mulligan,
    onLifeHistory: () => (showLifeHistory = true),
    onTableSettings: () => (tableSettingsOpen = true),
    onSpawn: () => (spawnerOpen = true),
    onMyGames: () => navigate(HISTORY_HASH),
    backLabel: matchDraft ? L.draftBackToDraft : undefined,
    onBack: back,
    goesOutToo: viewerSeat && view ? playerNames(goesOutWith(view.seats, viewerSeat)) : "",
    onConcede: concede,
    onConcedeMatch: match && !match.over ? concedeMatch : undefined,
    onStartVote: (topic, options) =>
      sendAction("start_vote", { topic, options }, viewerID ?? undefined),
  });
  const barMenuShown = $derived(!!view && !dockShown && !replaying);

  // The refused card's name, wherever it is (a hand, the command zone,
  // a graveyard or exile it is cast from).
  function cardNameAnywhere(cardID: string): string | undefined {
    if (!view) return undefined;
    const zones = [
      view.battlefield,
      view.exile,
      ...view.seats.flatMap((s) => [s.hand, s.command, s.graveyard, s.library]),
    ];
    for (const z of zones) {
      const c = z?.cards?.find((x) => x.instance_id === cardID);
      if (c) return c.name;
    }
    return undefined;
  }

  function fmtTime(d: Date): string {
    if (Number.isNaN(d.getTime())) return "";
    const hh = String(d.getHours()).padStart(2, "0");
    const mm = String(d.getMinutes()).padStart(2, "0");
    return `${hh}:${mm}`;
  }
</script>

<section
  class:has-dock={dockShown}
  style:--dock-w={dockShown ? `${dockSize.w}px` : undefined}
  style:--dock-h={dockShown ? `${dockSize.h}px` : undefined}
  class:has-coach={coachShown}
  style:--coach-w={coachShown ? `${coachSize.w}px` : undefined}
  style:--coach-h={coachShown ? `${coachSize.h}px` : undefined}
  class:sheet-open={dockShown && sheetW > 0}
  style:--sheet-w={dockShown && sheetW > 0 ? `${sheetW}px` : undefined}
  style:--stage-log-w={showGameLog ? "min(380px, 92vw)" : undefined}
  class:playing-as={actingAsOther}
  style:--playing-as-color={actingAsOther && actingSeat ? seatColor(actingSeat.seat) : undefined}
  bind:this={sectionEl}
>
  <header
    class="bar"
    class:menu-in-bar={barMenuShown}
    class:spectating={isSpectator}
    class:with-teams={!!view?.teams?.length}
  >
    <button class="ghost bar-nav" onclick={back}
      ><Icon name="chevronLeft" size={14} />
      {matchDraft ? L.draftBackToDraft : "Lobby"}</button
    >
    <span class="bar-sep" aria-hidden="true"></span>
    <span class="wordmark" aria-hidden="true"><Wordmark size="bar" /></span>
    <h1 class="crumb"><b>/</b><span class="mono">{gameID.slice(0, 8)}</span></h1>
    <!-- #3378: a spectator has no action dock, so nothing else says
         whose turn it is or which step. The dock's own header, read
         only, laid out on one line. -->
    {#if isSpectator && view && view.state !== "lobby" && !dockShown}
      <div class="bar-phase">
        <PhaseDisplay
          readOnly
          inline
          turn={view.turn}
          seats={view.seats}
          mulligansOpen={view.mulligans_open === true}
          damageCantBePrevented={view.damage_cant_be_prevented ?? []}
          exileIfCreaturesDie={view.exile_if_creatures_die ?? []}
          damageShields={view.damage_shields ?? []}
          damageMultipliers={view.damage_multipliers ?? []}
          damageRedirections={view.damage_redirections ?? []}
          dayNight={view.day_night}
          attackDirections={view.attack_directions ?? []}
        />
      </div>
    {/if}
    {#if match && view}
      <MatchScore {match} seats={view.seats} />
    {/if}
    <!-- #8521 (ADR 0248 §6): a Two-Headed Giant table's shared life, once
         per team, with the team whose shared turn it is marked. -->
    {#if view?.teams?.length}
      <TeamLife
        teams={view.teams}
        seats={view.seats}
        activeTeam={view.turn.active_team}
        viewerID={actingID}
      />
    {/if}
    <span class="bar-spacer"></span>
    {#if isSpectator}
      <span
        class="tag tag-spectator"
        title="read-only — your action frames are rejected by the server">spectating</span
      >
    {/if}
    <!-- ADR 0075 §2.5: shown to EVERY viewer while the switch is on,
         which is the whole point of it. A spawned Treasure is
         indistinguishable from a drawn one; what the table gets
         instead is this, plus a named line in the game log for every
         use. -->
    <!-- ADR 0159 §6: the voice room, for a seated player. A link straight
         into Discord once they are let in; otherwise it opens the panel
         that says what to do. -->
    {#if voiceBarChip}
      {#if voiceBarChip.href}
        <a
          class="tag tag-voice"
          href={voiceBarChip.href}
          target="_blank"
          rel="noopener noreferrer"
          title={voiceBarChip.title}
          onclick={(e) => {
            // Try the desktop app first; voiceOpen falls back to the link.
            e.preventDefault();
            voiceOpen(voiceBarChip.href!);
          }}>{voiceBarChip.label}</a
        >
      {:else}
        <button
          type="button"
          class="tag tag-voice"
          title={voiceBarChip.title}
          onclick={() => (tableSettingsOpen = true)}>{voiceBarChip.label}</button
        >
      {/if}
    {/if}
    {#if spawningOn}
      <span
        class="tag tag-spawn"
        title="the host can put cards and tokens on this table — every spawn is named in the game log"
        >spawning on</span
      >
    {/if}
    <span class={`status status-${shownStatus}`} title={`seq ${$lastSeq}`}>
      <i class="dot" aria-hidden="true"></i><span
        class="status-word"
        class:sr-only={shownStatus === "connected"}>{shownStatus.replace("_", " ")}</span
      >
    </span>
    <!-- Pass turn moved to the action dock's action bar (ADR 0111 §7). -->
    <div class="bar-icons">
      <button
        type="button"
        class="ibtn"
        onclick={toggleMutedSetting}
        aria-pressed={muted}
        aria-label={L.muteAllSounds}
        title={(muted ? "sounds muted — click to unmute" : "sounds on — click to mute") +
          keyHint(keys.toggleMute)}
      >
        {#if muted}<Icon name="volumeOff" size={17} />{:else}<Icon name="volume" size={17} />{/if}
      </button>
      <button
        type="button"
        class="ibtn"
        class:on={showGameLog}
        aria-label={showGameLog ? "close game log" : "open game log"}
        title={`game log — what has happened at the table${keyHint(keys.toggleGameLog)}`}
        bind:this={gameLogButton}
        onclick={toggleGameLog}><Icon name="scroll" size={17} /></button
      >
      <button
        class="ibtn"
        title={`settings${keyHint(keys.openSettings)}`}
        aria-label="open settings"
        onclick={() => openSettings()}><Icon name="gear" size={17} /></button
      >
      <!-- The bug/idea form is also reachable from here, not only the
           three-dot menu (#1952): the report that asked for it came from
           somebody who did not look in the menu. Same gate as before. -->
      {#if bugReportAvailable}
        {#if currentBugDraft() && !bugReportOpen}
          <BugReportDraftPill bind:this={bugDraftPill} onrestore={() => (bugReportOpen = true)} />
        {/if}
        <button
          class="ibtn"
          title={L.reportABug}
          aria-label={L.reportABug}
          onclick={() => (bugReportOpen = true)}><Icon name="bug" size={17} /></button
        >
      {/if}
      <!-- ADR 0111 PR 7 (owner decision 3): a seated player's ⋯ menu is
           the action dock's, on its toggles row. A viewer with no dock
           keeps this one: life history, the table and navigation. -->
      {#if barMenuShown}
        <GameMenu {...menuOptions} placement="down" />
      {/if}
    </div>
    {#if showLifeHistory}
      <ModalLayer />
      <div class="life-history-popover" id="life-history-popover" role="dialog">
        <header class="life-history-header">
          <span>life history — all seats</span>
          <button
            type="button"
            class="life-history-close"
            onclick={() => (showLifeHistory = false)}
            aria-label="close life history"
          >
            <Icon name="x" size={14} />
          </button>
        </header>
        <div class="life-history-body">
          {#each seats as seat (seat.id)}
            <section class="life-history-seat">
              <h4 class="life-history-seat-name">
                <span class="seat-dot" style="background:{seatColor(seat.seat)}"></span>
                {seat.name}
                <span class="muted">· now {seat.life}</span>
              </h4>
              {#if (seat.life_history?.length ?? 0) === 0}
                <p class="muted life-history-empty">no changes yet</p>
              {:else}
                <ol class="life-history-entries">
                  {#each seat.life_history.slice().reverse() as entry, idx (idx)}
                    <li>
                      <span
                        class="life-delta"
                        class:gain={entry.delta > 0}
                        class:loss={entry.delta < 0}
                      >
                        {entry.delta > 0 ? "+" : ""}{entry.delta}
                      </span>
                      <span class="life-newtotal">→ {entry.new_total}</span>
                      <span class="life-time muted">{fmtTime(new Date(entry.at))}</span>
                    </li>
                  {/each}
                </ol>
              {/if}
            </section>
          {/each}
        </div>
      </div>
    {/if}
  </header>

  {#if viewerNeedsDeck && !deckImportDismissed && viewerID && !seatGone}
    <ModalLayer />
    <div
      class="prompt-backdrop deck-import-modal-backdrop"
      role="dialog"
      aria-modal="true"
      aria-labelledby="deck-import-title"
    >
      <div class="prompt-modal deck-import-modal">
        <h2 id="deck-import-title">
          Choose your deck
          <span class="prompt-src" aria-hidden="true">before the game starts</span>
        </h2>
        <!-- The lobby card's deck picker (ADR 0212 §3), with its own
             Sit down button: there is no card footer here. -->
        <DeckPicker
          {gameID}
          playerID={viewerID}
          format={tableSettings.format}
          onSuccess={() => (deckImportDismissed = true)}
        />
        <p class="prompt-hint import-hint">
          You can also manage decks (and other seats) from the
          <button class="linkish" onclick={back}>lobby</button>.
        </p>
      </div>
    </div>
  {/if}

  <!--
    Chat UI removed in S08.5 wave 1 — players coordinate on Discord
    during play. The wire protocol (KindChat, ChatPayload),
    GameClient.chat store, GameClient.sendChat method, and the
    server-side handleChat/broadcastChat path all stay live so a
    future sprint can re-mount a panel here without touching the
    transport layer.
  -->
  {#if showGameLog && view}
    <GameLogPanel
      {view}
      {viewerID}
      overStage={dockShown && stageUp}
      dockHeight={dockShown ? dockSize.h : 0}
      onClose={toggleGameLog}
    />
  {/if}

  <!-- #2785: a removed seat's socket closes for good, and the plain
       "Disconnected — Reconnect" banner would offer a redial that is
       refused. The notice says what happened instead. -->
  {#if $removedNotice}
    <RemovedNotice withLink />
  {:else}
    <ConnectionBanner
      status={shownStatus}
      attempt={$reconnectAttempt}
      onRetry={retryConnection}
      signedIn={lastKnownSignedIn}
      full={$serverFull}
      hasBoard={!!view}
      onLeave={back}
      leaveLabel={matchDraft ? L.draftBackToDraft : undefined}
      {place}
    />
  {/if}
  {#if standInSeat}
    <StandInBanner
      since={standInSeat.stand_in?.since}
      busy={takeBackBusy}
      error={takeBackError}
      onTakeBack={() => void takeBack()}
    />
  {/if}

  <div class="play-area">
    {#if view}
      <!-- #720 / #266: Svelte 5's error boundary around the table.
           Everything that draws the game lives in here, and a throw in
           any of it used to mean an uncaught error and a board stuck on
           its last frame. Now it is a panel the player can act on, and
           a recorded error the next bug report carries.

           Deliberately NOT around the whole route: the header, the
           lobby controls, the bug-report button and "back to lobby"
           have to keep working when the table does not, or the
           fallback's own advice is unreachable. -->
      <svelte:boundary onerror={handleBoardError}>
        <Board
          view={actingView ?? view}
          viewerID={actingID}
          {isAdmin}
          {sendAction}
          disabled={actionsDisabled($status)}
          onNotSent={() => client.notSent()}
          {combatMode}
          {selectedCombatCardID}
          stagedAttackers={stagedAttackerIDs}
          stagedAttacks={attackStage}
          onSelectCombatCard={handleSelectCombatCard}
          onDeclareAttack={declareAttackTarget}
          onDeclareBlock={declareBlockTarget}
          onDeclareAttackers={declareGroupAttackers}
          onUnstageAttackers={unstageGroupAttackers}
          docked={dockShown}
          coached={coachShown}
          {beatsPrimeKey}
          legal={legalHighlights}
          legalGate={legalActions}
        >
          <!-- Everything that asks for the viewer's attention shares the
               board's strip (under the stack card): targeting prompt,
               combat hint, opening-hand roll-call, toasts, game end.
               Nothing here pushes the table around. -->
          {#snippet attention()}
            <!-- ADR 0111 PR 4: the targeting prompt's sentence, Done and
                 Cancel are the action dock's request; the board still
                 answers it (highlights, rings, the click that picks). -->

            <!-- Bot disclosures. Improvisation announcements always
                 show; per-move reasoning only with the S11.5 "show bot
                 reasoning" setting on. S31 sub-PR 8 / ADR 0033 §8. -->
            <BotFeed chat={$chat} {seats} covered={dockShown && stageUp} />

            <!-- ADR 0167 §9: who controls or chooses for whom, for someone
                 watching. A seated player reads it in the dock, which
                 covers no opponent (#9633). -->
            {#if playingAsLine && !dockShown}
              <PlayingAsBanner line={playingAsLine} {seats} />
            {/if}

            <!-- S22 broadcast reveals (CR 701.20). The strip rather than
                 a modal on purpose: a reveal asks nobody a question, and
                 three of the four seats receiving it did not act. It
                 must not take the board away from a player who is
                 mid-decision the way the scry prompt legitimately
                 does. -->
            <RevealBanner snap={view} />

            <!-- ADR 0111 PR 3: the attack row, the block declaration and
                 the combat-selection hint are the action dock's
                 requests now (lib/combatDock.ts), not the strip's. -->

            {#if openingRollOpen && !gameEnded}
              <!-- ADR 0121 §6: the opening roll, before any hand is
                   dealt. Everyone sees it, spectators included. -->
              <OpeningRollBanner {view} />
            {:else if match && sideboarding && view && !gameEnded}
              <!-- ADR 0222 §3: between two games of a match. Everyone
                   sees it; a player also gets the way back to the
                   sideboarding screen. -->
              <div class="att match-banner" role="group" aria-label={L.sideboardingBanner}>
                <span class="att-label">Between games</span>
                <span class="att-text">
                  <strong>{lastGameText(match, view.seats)}</strong>
                  <span class="mono">{scoreLine(match, view.seats)}</span>
                </span>
                {#each seats as seat (seat.id)}
                  <span
                    class="mull"
                    class:waiting={!sideboarding.ready.includes(seat.seat)}
                    class:kept={sideboarding.ready.includes(seat.seat)}
                    style="--seat-color: {seatColor(seat.seat)}"
                  >
                    <span class="seat-dot" style="background:{seatColor(seat.seat)}"></span>
                    <b>{seat.name}</b>
                    {#if sideboarding.ready.includes(seat.seat)}
                      ready <Icon name="check" size={11} />
                    {:else}
                      sideboarding…
                    {/if}
                  </span>
                {/each}
                <MatchClock {sideboarding} label="time until the next game" />
                {#if sideboardDockRequest && !dockShown}
                  <button type="button" onclick={() => (sideboardingHidden = false)}>
                    {L.sideboardOpen}
                  </button>
                {/if}
              </div>
            {:else if view.state === "lobby"}
              <!-- #8797: a table that has not started looks like an empty
                   board, and only the lobby can start it. -->
              <div class="att below-names" role="status">
                <span class="att-label">Not started</span>
                <span class="att-text">
                  {notStartedText(view, viewerID)}
                  {seats.length === 1 ? "1 player is" : `${seats.length || "No"} players are`} seated.
                </span>
              </div>
            {:else if mulligansOpen && !gameEnded}
              <div class="att mulligan-banner below-names" aria-label={L.openingHandDecisions}>
                <span class="att-label">Opening hands</span>
                {#if openingRoll}
                  <span class="opening-roll" style="--seat-color: {seatColor(openingRoll.seat)}">
                    <span class="seat-dot" style="background:{seatColor(openingRoll.seat)}"></span>
                    <strong>{openingRollText(openingRoll)}</strong>
                  </span>
                {/if}
                {#each seats as seat (seat.id)}
                  <span
                    class="mull"
                    class:waiting={!seat.hand_kept && !seat.eliminated}
                    class:kept={seat.hand_kept && !seat.eliminated}
                    style="--seat-color: {seatColor(seat.seat)}"
                  >
                    <span class="seat-dot" style="background:{seatColor(seat.seat)}"></span>
                    <b>{seat.name}</b>
                    {#if seat.eliminated}
                      <span class="muted">eliminated</span>
                    {:else if seat.hand_kept}
                      kept <Icon name="check" size={11} />
                    {:else if seat.mulligan_turn}
                      deciding…
                    {:else}
                      waiting
                    {/if}
                    {#if (seat.mulligans_taken ?? 0) > 0}
                      <span class="muted mull-count">×{seat.mulligans_taken}</span>
                    {/if}
                  </span>
                {/each}
              </div>
            {:else if tableWait && !gameEnded}
              <!-- #9134: the dock says this to a player. Someone
                   watching has no dock, and reads it here. -->
              <div class="att table-wait" role="status">
                <span class="att-text">{tableWait}</span>
              </div>
            {/if}

            {#if $rewindNotice}
              <!-- #523: the table rewound (a restore-generation change
                   whose seq went backwards from what this client had
                   already rendered) rather than merely reconnected.
                   A generation change with no rewind shows nothing —
                   see ws.ts's dispatchFrame. -->
              <div class="att toast rewind-notice" role="status" aria-live="polite">
                <span class="att-label gold">
                  <Icon name="undo" size={12} />
                  restored
                </span>
                <span class="att-text">{$rewindNotice.message}</span>
                <button
                  type="button"
                  class="ghost att-close"
                  onclick={() => rewindNotice.set(null)}
                  aria-label="dismiss"
                >
                  <Icon name="x" size={12} />
                </button>
              </div>
            {/if}

            <!-- ADR 0111 PR 4: the insufficient-mana prompt (Auto-tap &
                 cast / Cast anyway) is a request in the action dock
                 (lib/targetingDock.ts), not a strip toast. -->
            {#if $lastError && !autoPassRefused && !(manaOverride && dockShown) && !(paperPrompt && $lastError.code === "paper_payment_required") && !(bulkRefusal && attackRowShown) && $lastError !== $inlineRefusal}
              <!-- A refusal of the last attack-with-all is answered in
                   the dock's attack row (ADR 0111 PR 3) while the row is
                   there; otherwise it is an ordinary rejection. A
                   refusal of an inline choice's answer is shown in the
                   dock as "Not accepted" (PR 5), not here as well. -->
              <div class="att toast error" role="alert" aria-live="polite">
                <span class="att-label danger"
                  >{$lastError.code === UNANSWERED_ERROR_CODE ? "connection" : "rejected"}</span
                >
                <span class="att-text" title={$lastError.code}>
                  {#if staleAbilityRef}
                    That ability moved — the board changed. Nothing was paid; try again from the
                    updated card.
                  {:else if isCantExertError($lastError.message)}
                    <!-- ADR 0130: the server's ErrCantExert, said plainly. -->
                    {CANT_EXERT_SENTENCE}
                  {:else if isCantEnlistError($lastError.message)}
                    <!-- #5658: the server's ErrCantEnlist, said plainly. -->
                    {CANT_ENLIST_SENTENCE}
                  {:else}
                    {refusalText($lastError.message)}
                  {/if}
                </span>
                <button
                  type="button"
                  class="ghost att-close"
                  onclick={() => lastError.set(null)}
                  aria-label="dismiss"
                >
                  <Icon name="x" size={12} />
                </button>
              </div>
            {/if}

            {#if gameEnded}
              <div class="att game-end" role="alert">
                <span class="att-label gold"><Icon name="crown" size={12} /> game over</span>
                <span class="att-text">
                  {#if winner}
                    <span class="seat-dot" style="background:{seatColor(winner.seat)}"></span>
                    <strong>{winner.name}</strong>
                    {gameOver.text}
                  {:else}
                    {gameOver.text}
                  {/if}
                </span>
                {#if !dockShown}
                  <!-- ADR 0111 PR 5: with the dock on screen, Back to
                       lobby is its primary; the banner stays here. -->
                  {#if rematch.kind === "watch" && !matchDraft}
                    <button
                      type="button"
                      class="att-btn"
                      disabled={rematchBusy}
                      onclick={() => void runRematch(() => watchRematch(gameID))}
                    >
                      {L.watchRematch}
                    </button>
                  {/if}
                  <button type="button" class="primary att-btn" onclick={back}>
                    {matchDraft ? L.draftBackToDraft : "Back to lobby"}
                  </button>
                {/if}
              </div>
            {:else if viewerEliminated && !sideboarding && !eliminatedNoticeClosed}
              <div class="att eliminated" role="status">
                <span class="att-label danger">eliminated</span>
                <span class="att-text">You have been eliminated. Spectating.</span>
                <button
                  type="button"
                  class="ghost att-close"
                  onclick={() => (eliminatedNoticeClosed = true)}
                  aria-label="dismiss"
                >
                  <Icon name="x" size={12} />
                </button>
              </div>
            {/if}
          {/snippet}
        </Board>

        {#snippet failed(_error, reset)}
          <!-- Wording is deliberately about DRAWING, not about the
               connection: #519's stale-connection banner is the other
               half of #266's symptom, and telling a player to check
               their network when their socket is fine sends them
               chasing the wrong thing. -->
          <div class="board-failed" role="alert">
            <h2>The board stopped drawing</h2>
            <p>
              Something in the table view threw while rendering it. Your seat and the game itself
              are untouched — the server still has both, and nothing you did has been lost.
              Redrawing usually brings the board back.
            </p>
            {#if boardErrorText}
              <p class="board-failed-detail">{boardErrorText}</p>
            {/if}
            <div class="board-failed-actions">
              <button type="button" class="primary" onclick={() => retryBoard(reset)}>
                Redraw the board
              </button>
              <button type="button" onclick={() => location.reload()}>Reload the page</button>
              <button type="button" onclick={back}>Back to lobby</button>
            </div>
            <p class="board-failed-hint">
              {#if bugReportAvailable}
                <button class="linkish" onclick={() => (bugReportOpen = true)}>
                  Report this
                </button>
                — the error above is already in the log the report attaches.
              {:else}
                The error above is in the log a bug report attaches, so it does not need copying out
                by hand.
              {/if}
            </p>
          </div>
        {/snippet}
      </svelte:boundary>
      <!-- ADR 0111: the action dock, a sibling of the board in the
           play area's bottom-right corner. Outside the boundary on
           purpose: `next` keeps working when the table fails to draw. -->
      <!-- ADR 0162 §1: the one-time Discord DM suggestion, for a seated
           player at a real table. It decides the rest itself. -->
      {#if dockShown && !gameEnded && $practiceTable?.gameID !== gameID && !isPracticeGame(gameID)}
        <NotificationsNudge />
      {/if}
      {#if dockShown}
        <!-- The dock's requests (lib/dock.ts). Each is open for as long
             as its block is mounted; the dock draws the strongest. -->
        {#if openingRollOpen && !gameEnded}
          <OpeningRollDock
            {view}
            viewerSeat={viewerSeat && !viewerSeat.eliminated ? viewerSeat.seat : null}
            isHost={canManage}
            onRoll={rollOpening}
            onRollForEveryone={hostRollRemaining}
            onChoose={chooseStartingPlayer}
          />
        {/if}
        {#if sideboardDockRequest}
          <DockRequest request={sideboardDockRequest} />
        {/if}
        {#if attackDockRequest}
          <DockRequest request={attackDockRequest} />
        {/if}
        {#if blockDockRequest}
          <DockRequest request={blockDockRequest} />
        {/if}
        {#if blockPickDockRequest}
          <DockRequest request={blockPickDockRequest} />
        {/if}
        {#if blockListOpen && blockCtx}
          <BlockListSheet
            ctx={blockCtx}
            pick={blockPick}
            staged={viewerStagedBlocks}
            taxNote={blockTaxNote(viewerBlockTax)}
            onPair={pairFromList}
            onClear={clearFromList}
            onFinish={finishBlocks}
            onClose={() => (blockListOpen = false)}
          />
        {/if}
        {#if selectionDockRequest}
          <DockRequest request={selectionDockRequest} />
        {/if}
        {#if targetingDockRequest}
          <DockRequest request={targetingDockRequest} />
        {/if}
        {#if manaDockRequest}
          <DockRequest request={manaDockRequest} />
        {/if}
        {#if voteDockRequest}
          <DockRequest request={voteDockRequest} />
        {/if}
        {#if councilVoteDockRequest}
          <DockRequest request={councilVoteDockRequest} />
        {/if}
        {#if anyPlayerOfferDockRequest}
          <DockRequest request={anyPlayerOfferDockRequest} />
        {/if}
        {#if awayDockRequest}
          <DockRequest request={awayDockRequest} />
        {/if}
        {#if assistDockRequest}
          <DockRequest request={assistDockRequest} />
        {/if}
        {#if fanfare && !fanfareDismissed}
          <GameEndFanfare
            {fanfare}
            motion={$settings.animations.enabled && !$settings.accessibility.reduceMotion}
            armed={gameOverArmed}
            rematch={matchDraft
              ? undefined
              : { plan: rematch, busy: rematchBusy, ...rematchActions }}
            backLabel={matchDraft ? L.draftBackToDraft : undefined}
            onback={back}
            ondismiss={() => (fanfareDismissed = true)}
          />
        {/if}
        {#if gameOverDockRequest}
          <DockRequest request={gameOverDockRequest} />
        {/if}
        {#if controlledDockRequest}
          <DockRequest request={controlledDockRequest} />
        {/if}
        {#if attackHandoffDockRequest}
          <DockRequest request={attackHandoffDockRequest} />
        {/if}
        <ActionDock
          view={actingView ?? view}
          viewerHasPriority={actingHasPriority}
          viewerIsActive={canEndTurn}
          {autopassEnabled}
          {endingTurn}
          passesElsewhere={$usedElsewhere && $settings.gameplay.passMode !== "manual"}
          {loopNotice}
          {loopCycleLine}
          {toggleNews}
          {readyActions}
          attackersReady={attackAllReady ? attackPlan.eligible.length : 0}
          attackersStaged={canDeclareAttackers ? attackStage.length : 0}
          onPassPriority={pressPrimary}
          onPassTurn={passTurn}
          onToggleAutopass={toggleAutopass}
          {noInteraction}
          onToggleNoInteraction={toggleNoInteraction}
          undosLeft={viewerSeat?.undos_remaining ?? 0}
          canUndo={undoBlocked === null}
          undoBlockedReason={undoBlocked}
          onUndo={undoOrBackOut}
          onSize={onDockSize}
          onSheet={onDockSheet}
          sheetCoversBoard={sheetCovers}
          onStage={onDockStage}
          menu={menuOptions}
          loop={loopDock}
          outside={outsideDockProps}
          {viewerID}
          handoff={handoffOffer}
          playingAs={dockPlayingAs}
          {planarDie}
        />
        {#if coachMounted}
          <TutorialCoach {view} {viewerID} onSize={onCoachSize} autopass={autopassEnabled} />
        {/if}
      {/if}
      {#if viewerNeedsToDecide && dockShown && !standInSeat}
        <!-- ADR 0111 PR 6 (decision 2): the opening hand is a sheet of the
             dock, with Keep hand (Enter) and Mulligan in its action bar.
             The dialog keeps its name, "keep or mulligan your hand", and
             the hand its list. #2346: it is drawn as a stage, as Arena
             does: a dimmed table, who goes first as the headline, the
             hand as a large fan, and the dock centred under it. "View
             table" folds it away; the roll call is in the strip. -->
        <DockSheet
          rank="choice"
          label={L.mulligan}
          title="Your opening hand"
          width={SHEET_HAND_WIDTH}
          stage
          sheetKey={`mulligan:${viewerSeat?.mulligans_taken ?? 0}`}
          primary={confirmAction(L.keepHand, keepHand, {
            id: "keep",
            disabled: !viewerMulliganTurn,
          })}
          secondary={[
            {
              id: "mulligan",
              label: "Mulligan",
              onPress: mulliganDecide,
              disabled: !viewerMulliganTurn,
            },
            ...(exileHandMove
              ? [
                  {
                    id: "exile-hand",
                    label: L.mulliganExileHand,
                    title: exileHandMove.label,
                    onPress: mulliganExileHand,
                    disabled: !viewerMulliganTurn,
                  },
                ]
              : []),
            ...(revealLookMove
              ? [
                  {
                    id: "reveal-look",
                    label: L.mulliganRevealLook,
                    title: revealLookMove.label,
                    onPress: mulliganRevealLook,
                    disabled: !viewerMulliganTurn,
                  },
                ]
              : []),
          ]}
        >
          <div class="mulligan-copy">
            {#if mulliganWaiting}
              <p class="mulligan-waiting" role="status">{mulliganWaiting}</p>
            {/if}
            {#if seenLibraryTop.length > 0}
              <p class="mulligan-seen-top" role="status">
                {L.libraryTopSeen}: {seenLibraryTop.join(", ")}
              </p>
            {/if}
            {#if openingRoll}
              <p class="first-turn">{firstTurnHeadline(openingRoll, viewerSeat?.seat)}</p>
              <p class="opening-roll-copy">
                <span class="seat-dot" style="background:{seatColor(openingRoll.seat)}"></span>
                {openingRollText(openingRoll)}.
              </p>
            {/if}
          </div>
          {#if (viewerSeat?.hand.cards.length ?? 0) > 0}
            {@const n = viewerSeat?.hand.cards.length ?? 0}
            <div
              class="mulligan-cards"
              role="list"
              aria-label="your opening hand"
              style:--n={n}
              style:--extra={handExtraLines}
            >
              {#each viewerSeat?.hand.cards ?? [] as card, i (card.instance_id)}
                {@const art = cardImageURL(card, "normal")}
                <!-- #9286: a tab stop, so Z can read the card before the
                     hand is kept. Enter on a card is not Keep. -->
                <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
                <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
                <div
                  class="mulligan-card"
                  role="listitem"
                  tabindex="0"
                  aria-keyshortcuts="z"
                  use:zoomKey={card}
                  onkeydown={(e) => {
                    if (e.key === "Enter") e.stopPropagation();
                  }}
                  title={card.name}
                  style:--i={i}
                  style:--off={i - (n - 1) / 2}
                >
                  <!-- #2396: the face lifts on hover; the item stays
                       in the arc and keeps the pointer. -->
                  <div class="mulligan-face">
                    {#if art}
                      <img src={art} alt={card.name} loading="lazy" use:cardArt={art} />
                    {:else}
                      <span class="mulligan-card-fallback">{card.name}</span>
                    {/if}
                  </div>
                </div>
              {/each}
            </div>
          {/if}
          <!-- What each button does, under the fan, as Arena writes the
               mulligan's cost under its button. -->
          <div class="mulligan-copy mulligan-cost">
            <!-- ADR 0168: the London mulligan. A keep bottoms
                 mulligan_bottom cards; the dock asks which, and in what
                 order, once the seat has kept. -->
            {#if keepCostText(viewerSeat?.mulligan_bottom ?? 0)}
              <p class="keep-cost">{keepCostText(viewerSeat?.mulligan_bottom ?? 0)}</p>
            {/if}
            <p>
              {mulliganCostText(
                viewerSeat?.mulligans_taken ?? 0,
                viewerSeat?.mulligan_bottom ?? 0,
                // CR 103.5c, or the table's house rule (#3387).
                freeMulliganCount(seats.length, tableSettings.free_mulligans),
              )}
            </p>
          </div>
        </DockSheet>
      {/if}
      <!-- ADR 0167 §9: a controlled player's cleanup discard is their
           controller's to make, on the controller's board. -->
      <DiscardPromptModal
        snap={actingView ?? view}
        viewerID={controlledBy ? null : actingID}
        {sendAction}
      />
      <ControlledPlaySheet snap={view} {viewerID} {sendAction} />
      <!-- #2947: casting a copy during the resolution that made it. -->
      <ResolutionCastSheet snap={view} {viewerID} {sendAction} />
      <!-- lastError too: this modal's backdrop covers the board's
           rejection toast, so it shows a refusal of its own answer. -->
      <!-- ADR 0193 §9: the recorder's propose sheet and the other seats'
           answer to a proposal. -->
      <LoopProposeSheet
        recording={loopProposeOpen && loopState?.mode === "ready" && loopState.canPropose
          ? (view.loop_recording ?? null)
          : null}
        onPropose={(count) => {
          loopProposeOpen = false;
          sendAction("loop_propose", { count }, viewerID ?? undefined);
        }}
        onDiscard={() => sendAction("loop_record_cancel", undefined, viewerID ?? undefined)}
        onClose={() => (loopProposeOpen = false)}
      />
      <LoopProposalSheet
        choice={loopProposal}
        proposerName={loopProposer}
        onAccept={(id) =>
          sendAction("resolve_loop_proposal", acceptParams(id), viewerID ?? undefined)}
        onShorten={(id, at) =>
          sendAction("resolve_loop_proposal", shortenParams(id, at), viewerID ?? undefined)}
      />
      <ChoicePromptModal
        snap={actingView ?? view}
        viewerID={actingID}
        {sendAction}
        lastError={$lastError}
        live={!actionsDisabled($status)}
        docked={dockShown}
      />
      <LoneAnswerNotice />
      <AutoAnswerNotice
        view={$snapshot}
        {viewerID}
        live={!replaying}
        onUndo={() => undo()}
        onForgetTriggerOrder={forgetTriggerOrder}
      />
      <AutoPassNotice
        notice={passNotice}
        stop={stopLine}
        facts={{
          ack: $lastAck,
          lastSeq: $lastSeq,
          actionsSent: $actionCount,
          seat: viewerSeat,
          undoBlocked,
        }}
        refusedFrame={$lastError?.replyTo ?? null}
        live={!replaying}
        onUndo={() => undo()}
      />
      <DamageAutoAssign
        view={$snapshot}
        {viewerID}
        live={!replaying && !$usedElsewhere}
        {sendAction}
        canUndo={undoBlocked === null}
        onUndo={() => undo()}
      />
      <AutoTapPreviewModal
        {gameID}
        snap={view}
        cardID={autoTapCardID}
        castParams={autoTapCastParams}
        onConfirm={confirmAutoTap}
        onCancel={cancelAutoTap}
      />
      <PaperPaymentModal
        cardName={paperPrompt ? (cardNameAnywhere(paperPrompt.cardID) ?? "this card") : null}
        prompt={paperPrompt?.prompt ?? null}
        verb={paperPrompt?.type === "activate_ability" ? "Activate" : "Cast"}
        onConfirm={answerPaperPayment}
        onCancel={cancelPaperPayment}
      />
      <AttackDeclarationModal
        view={actingView ?? view}
        viewerID={actingID}
        defenderSeatID={attackPickerDefenderID}
        limitReason={attackPickerLimitReason}
        legalGate={legalActions}
        life={actingLife}
        seed={attackPickerGroup && attackPickerDefenderID
          ? groupPickerSeed(attackStage, attackPickerDefenderID, attackPickerGroup)
          : null}
        keptStage={attackPickerGroup ? attackStage : null}
        onConfirm={confirmAttackPicker}
        onCancel={cancelAttackPicker}
      />
      <AttackLifeModal
        prompt={attackLifeAsk?.prompt ?? null}
        life={actingLife}
        onConfirm={answerAttackLife}
        onCancel={() => (attackLifeAsk = null)}
      />
      <CombatCostModal
        prompt={combatCostAsk?.prompt ?? null}
        onConfirm={answerCombatCost}
        onCancel={() => (combatCostAsk = null)}
      />
    {/if}
  </div>

  {#if !view && !dialingStopped($status)}
    <p class="muted centered">waiting for snapshot…</p>
  {/if}

  {#if match && sideboarding && sideboardPool && view && viewerSeat && !sideboardingHidden}
    <SideboardingSheet
      {match}
      {sideboarding}
      pool={sideboardPool}
      seats={view.seats}
      viewerSeat={viewerSeat.seat}
      error={autoPassRefused ? "" : ($lastError?.message ?? "")}
      connected={$status === "connected"}
      onSetDeck={setMatchDeck}
      playFirst={playFirstPick.playFirst}
      playFirstUnsent={playFirstPick.unsent}
      onChoosePlayFirst={(first) => playFirstPick.choose(first)}
      onReady={sideboardReady}
      onConcedeMatch={concedeMatch}
      onHide={() => (sideboardingHidden = true)}
    />
  {/if}

  {#if tableSettingsOpen}
    <ModalLayer />
    <div
      class="prompt-backdrop"
      role="dialog"
      aria-modal="true"
      aria-labelledby="table-settings-title"
    >
      <div class="prompt-modal table-settings-modal">
        <h2 id="table-settings-title">
          Table settings
          <span class="prompt-src" aria-hidden="true">house rules for this table</span>
        </h2>
        <TableSettingsPanel
          settings={tableSettings}
          {canManage}
          gameState={gameEnded ? "ended" : "active"}
          commanders={!view?.no_commanders}
          onpatch={patchTableSettingsOverSocket}
        />
        {#if voice}
          <VoiceRoom
            {voice}
            {canManage}
            ended={gameEnded}
            inviteURL={$community.invite_url}
            ontoggle={toggleVoice}
            onrefresh={refreshVoice}
            busy={voiceBusy}
            error={voiceError}
          />
        {/if}
        <div class="confirm-actions">
          <button onclick={() => (tableSettingsOpen = false)}>Done</button>
        </div>
      </div>
    </div>
  {/if}

  {#if spawnerOpen}
    <ModalLayer />
    <div class="prompt-backdrop" role="dialog" aria-modal="true" aria-labelledby="spawner-title">
      <div class="prompt-modal spawner-modal">
        <h2 id="spawner-title">
          Spawn
          <span class="prompt-src" aria-hidden="true">announced in the game log</span>
        </h2>
        <div class="spawner-host">
          <CardSpawner {gameID} snapshot={view} managed />
        </div>
        <div class="confirm-actions">
          <button onclick={() => (spawnerOpen = false)}>Done</button>
        </div>
      </div>
    </div>
  {/if}

  {#if bugReportOpen}
    <BugReportModal
      {gameID}
      {view}
      seq={$lastSeq}
      connection={$status}
      wsLog={$log}
      attachments={bugReportAttachments}
      captureTarget={() => sectionEl}
      onclose={() => (bugReportOpen = false)}
      onminimize={minimizeBugReport}
    />
  {/if}
</section>

<svelte:window
  onkeydown={(ev: KeyboardEvent) => {
    if (ev.key === "Escape") {
      // The ⋯ menu and Concede's confirm close themselves
      // (GameMenu.svelte).
      tableSettingsOpen = false;
      spawnerOpen = false;
      // ADR 0111 PR 4: cancelling the targeting walk or a combat
      // selection on Escape, and confirming a pick list on Enter, are
      // the action dock's one Enter / Escape handler now
      // (ActionDock.svelte, lib/dock.ts dockKeyFor). It keeps #1659's
      // rule: it stands down while a modal layer is open.
    }
  }}
/>

<!-- Dev tool dock. Renders nothing unless the server reports env=dev
     with at least one dev feature enabled; see lib/env.ts and
     docs/decisions/0023-develop-environment.md. -->
{#if showDevDock}
  <DevDock
    {client}
    {gameID}
    snapshot={$snapshot}
    seat={devSeat}
    onseatchange={(s) => (devSeat = s)}
    {replayIndex}
    onreplayselect={(f, i) => {
      replayEpoch = replayJumpEpoch(replayEpoch, replayIndex, i);
      replayFrame = f;
      replayIndex = i;
    }}
  />
{/if}

<style>
  /* The Game route needs the whole viewport, not the 800px column
     #app imposes on the lobby / login screens. Pinning the section
     with position: fixed + inset: 0 sidesteps #app entirely — no
     global override, no CSS load-order fight, and it's scoped to
     this component so the cap is restored automatically on navigate
     away. overflow: hidden keeps the outer scrollbar off when
     child layout is tight. */
  section {
    position: fixed;
    inset: 0;
    padding: 0.45rem 0.6rem 0.6rem;
    box-sizing: border-box;
    display: flex;
    flex-direction: column;
    gap: 0.35rem;
    overflow: hidden;
  }
  /* ADR 0167 §9: while the viewer plays as another seat, the bottom
     seat (that seat's panel) is outlined in its colour, so whose cards
     are being spent is never in doubt. */
  section.playing-as :global(.seat-panel.seat-self) {
    outline: 2px solid var(--playing-as-color, var(--accent-strong));
    outline-offset: -2px;
  }
  /* Command bar: lobby · wordmark · game · status · icons.
     Sandbox utilities and table actions live behind the ⋯ menu. */
  .bar {
    display: flex;
    align-items: center;
    gap: 12px;
    height: 44px;
    margin: -0.45rem -0.6rem 0;
    padding: 0 14px;
    background: var(--bg-1);
    border-bottom: 1px solid var(--border);
    position: relative;
    z-index: 40;
  }
  .bar-nav {
    margin-left: -6px;
  }
  .bar-sep {
    width: 1px;
    height: 18px;
    background: var(--border-strong);
  }
  .wordmark {
    display: inline-flex;
    align-items: center;
  }
  .bar :global(h1.crumb) {
    margin: 0;
    font-family: var(--font-ui);
    font-size: 13px;
    font-weight: 500;
    letter-spacing: 0;
    color: var(--fg-muted);
    display: inline-flex;
    align-items: center;
    gap: 8px;
  }
  .crumb b {
    color: var(--fg-muted);
    font-weight: 400;
  }
  .mono {
    font-family: var(--font-mono);
  }
  .bar-spacer {
    flex: 1;
  }
  .bar-phase {
    min-width: 0;
    margin-left: 18px;
    padding-left: 18px;
    border-left: 1px solid var(--border);
    font-size: 13px;
  }
  .status {
    display: inline-flex;
    align-items: center;
    gap: 7px;
    font-family: var(--font-mono);
    font-size: 11px;
    letter-spacing: 0.04em;
    color: var(--fg-muted);
  }
  /* While the connection is good the dot says it; the word is for a
     screen reader. Any other state spells itself out. */
  .status-word.sr-only {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip-path: inset(50%);
    white-space: nowrap;
  }
  .status .dot {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: var(--fg-dim);
  }
  .status-connected .dot {
    background: var(--mint);
    box-shadow: 0 0 8px var(--mint);
  }
  .status-connecting .dot,
  .status-reconnecting .dot {
    background: var(--accent);
    box-shadow: 0 0 8px var(--accent);
  }
  .status-reconnecting .dot {
    animation: status-pulse 1.2s var(--ease) infinite;
  }
  @keyframes status-pulse {
    50% {
      opacity: 0.45;
    }
  }
  .status-disconnected .dot,
  .status-session_ended .dot,
  .status-table_closed .dot,
  .status-table_missing .dot,
  .status-no_seat .dot,
  .status-seat_lost .dot,
  .status-seat_elsewhere .dot,
  .status-watch_lost .dot,
  .status-admin_lost .dot,
  .status-removed .dot {
    background: var(--danger);
    box-shadow: 0 0 8px var(--danger);
  }
  /* The table-settings and spawner dialogs reuse .prompt-modal, so
     they only need their own width and, for the spawner, a body that
     can scroll: the card list is long and the modal must not push the
     Done button off the bottom of a laptop screen. */
  .table-settings-modal {
    width: min(34rem, 92vw);
    text-align: left;
  }
  .spawner-modal {
    width: min(46rem, 94vw);
    text-align: left;
  }
  .spawner-host {
    height: min(24rem, 55vh);
    min-height: 0;
    border: 1px solid var(--border, #273049);
    border-radius: var(--radius, 8px);
    overflow: hidden;
  }
  /* ADR 0159 §6: the voice room, in Discord's blurple. */
  .tag-voice {
    background: rgba(88, 101, 242, 0.16);
    color: #a5b0ff;
    border: 1px solid rgba(88, 101, 242, 0.6);
    font-size: 0.75em;
    font-weight: 600;
    padding: 0.15rem 0.6rem;
    border-radius: 999px;
    text-decoration: none;
    cursor: pointer;
    white-space: nowrap;
  }
  .tag-voice:hover,
  .tag-voice:focus-visible {
    background: rgba(88, 101, 242, 0.3);
  }
  .tag-spawn {
    background: rgba(255, 208, 122, 0.14);
    color: var(--accent, #ffd07a);
    border: 1px solid rgba(255, 208, 122, 0.5);
    text-transform: uppercase;
    letter-spacing: 0.1em;
    font-size: 0.7em;
    font-weight: 700;
    padding: 0.15rem 0.5rem;
    border-radius: 999px;
    font-family: var(--font-mono);
  }
  .tag-spectator {
    background: color-mix(in srgb, var(--magenta) 15%, transparent);
    color: var(--magenta);
    border: 1px solid color-mix(in srgb, var(--magenta) 50%, transparent);
    text-transform: uppercase;
    letter-spacing: 0.1em;
    font-size: 0.7em;
    font-weight: 700;
    padding: 0.15rem 0.5rem;
    border-radius: 999px;
    font-family: var(--font-mono);
  }
  .bar-icons {
    display: flex;
    gap: 2px;
    align-items: center;
  }
  /* The bar has one more icon since "Report a bug or idea" moved onto
     it (#1952). On a phone the wordmark gives way,
     so the icons keep their room. (Pass turn moved to the
     action dock, ADR 0111.) */
  @media (max-width: 599px) {
    .bar {
      gap: 8px;
      padding: 0 10px;
    }
    .wordmark,
    .bar-sep {
      display: none;
    }
    /* ADR 0111 PR 7: a viewer with no dock (a spectator) keeps the ⋯
       menu here, and has the "spectating" tag too, so the bar has two
       more things to fit than a seated player's. The game id and the
       status word give way for them; the word stays for a screen
       reader, and the dot keeps its colour. */
    .bar.menu-in-bar :global(h1.crumb) {
      display: none;
    }
    .bar.menu-in-bar .status-word {
      position: absolute;
      width: 1px;
      height: 1px;
      overflow: hidden;
      clip: rect(0 0 0 0);
      white-space: nowrap;
    }
  }
  /* #8823: a spectator's bar also holds the turn and the tag, which do
     not fit beside the rest below this width. They take a second row. */
  @media (max-width: 1099px) {
    .bar.spectating {
      flex-wrap: wrap;
      height: auto;
      min-height: 44px;
      row-gap: 4px;
      padding-top: 6px;
      padding-bottom: 6px;
    }
    .bar.spectating .bar-phase {
      order: 1;
      flex: 1 1 calc(100% - 140px);
      margin-left: 0;
      padding-left: 0;
      border-left: 0;
    }
    .bar.spectating .tag-spectator {
      order: 2;
    }
    /* #9354: the team life readout leaves no room for the voice link and
       the rest at 820px. The game id gives way first; what still does not
       fit takes a second row, its icons at the right end as ever. */
    .bar.with-teams {
      flex-wrap: wrap;
      height: auto;
      min-height: 44px;
      row-gap: 4px;
    }
    .bar.with-teams :global(h1.crumb) {
      display: none;
    }
    .bar.with-teams .bar-icons {
      margin-left: auto;
    }
  }
  .ibtn {
    width: 32px;
    height: 32px;
    padding: 0;
    border-radius: 8px;
    border: 1px solid transparent;
    background: transparent;
    color: var(--fg-muted);
  }
  .ibtn:hover,
  .ibtn.on {
    color: var(--fg);
    background: var(--overlay);
    border-color: var(--border);
  }
  /* The ⋯ menu and Concede's confirm are GameMenu.svelte's (ADR 0111
     PR 7). The table-settings and spawner dialogs keep this row. */
  .confirm-actions {
    display: flex;
    justify-content: flex-end;
    gap: 6px;
    margin-top: 4px;
  }
  /* ADR 0111 §4: what keeps clear of the action dock. The dock
     publishes its live size (--dock-w / --dock-h, set inline on this
     element) and sits --dock-inset in from the play area's bottom-right
     corner, which lines it up with the self panel's content box (board
     padding 6px + panel border 1px + panel padding 8px). The hover zoom
     stops above it (--dock-zoom-clear) and so does the log drawer, which
     is fixed to the viewport and so also counts this element's 0.6rem
     bottom padding (--dock-log-clear). */
  section.has-dock {
    --dock-inset: 15px;
    --dock-zoom-clear: calc(var(--dock-h, 0px) + var(--dock-inset));
    --dock-log-clear: calc(0.6rem + var(--dock-inset) + var(--dock-h, 0px) + 6px);
  }
  /* PR 6, §4: while a sheet is open the hover zoom moves left of it, so
     hovering a card in a scry shows its text beside the sheet; it no
     longer needs to stop above the dock. */
  section.has-dock.sheet-open {
    --dock-zoom-clear: 0px;
    /* A wide sheet (the opening hand) must not push the zoom off screen. */
    --zoom-right: min(
      calc(var(--sheet-w, 0px) + var(--dock-inset) + 10px),
      calc(100vw - 28px - var(--zoom-w, 332px))
    );
  }
  /* §8: on a phone the dock is a full-width bar on the bottom of the
     play area, and the board ends above it rather than under it. */
  @media (max-width: 599px) {
    section.has-dock {
      --dock-inset: 0px;
      --dock-zoom-clear: 0px;
    }
    /* A phone's sheet is full width: the zoom stays where it is. */
    section.has-dock.sheet-open {
      --zoom-right: 10px;
    }
    section.has-dock .play-area {
      padding-bottom: calc(var(--dock-h, 0px) + 6px);
    }
    /* ADR 0076 §2.3 (amended 2026-10-02): the tutorial's coach strip
       stacks on the dock bar, so the board ends above both. */
    section.has-dock.has-coach .play-area {
      padding-bottom: calc(var(--dock-h, 0px) + var(--coach-h, 0px) + 12px);
    }
  }
  .play-area {
    /* Single-column layout since S08.5 removed the chat sidebar.
       The 1fr row + min-height: 0 combo lets the Board sit at the
       full available height without collapsing to fit-content. */
    display: grid;
    grid-template-columns: 1fr;
    grid-template-rows: 1fr;
    align-items: stretch;
    flex: 1;
    min-height: 0;
    min-width: 0;
    /* position: relative anchors the Board's absolutely-positioned
       overlays (HoverZoomOverlay, StackOverlay) to this container
       rather than to the viewport. */
    position: relative;
  }

  /* #720: the <svelte:boundary> fallback. Centred in the space the
     board would have filled, so it is plainly the table that failed and
     not the whole page. Every line here is readable at the smallest
     board size — a fallback that overflows its own panel is no better
     than a blank one. */
  .board-failed {
    place-self: center;
    max-width: 44rem;
    padding: 20px 24px;
    border: 1px solid color-mix(in srgb, var(--danger) 45%, transparent);
    border-radius: 12px;
    background: var(--bg-raised, var(--bg));
    text-align: left;
  }
  .board-failed h2 {
    margin: 0 0 8px;
    font-size: 1.1rem;
  }
  .board-failed p {
    margin: 0 0 10px;
    color: var(--fg-muted);
    line-height: 1.45;
  }
  .board-failed-detail {
    font-family: var(--mono, ui-monospace, monospace);
    font-size: 0.8rem;
    /* A minified stack frame is one long unbreakable token; without
       this it pushes the panel wider than the board. */
    overflow-wrap: anywhere;
    padding: 8px 10px;
    border-radius: 8px;
    background: color-mix(in srgb, var(--danger) 12%, transparent);
  }
  .board-failed-actions {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    margin: 14px 0 10px;
  }
  .board-failed-hint {
    margin: 0;
    font-size: 0.85rem;
  }
  .muted {
    color: var(--fg-muted);
  }
  .centered {
    text-align: center;
    margin-top: 1rem;
  }

  /* ---- Attention strip rows (rendered inside Board's .strip) ----
     One flat card per live prompt: mono label on the left, text in
     the middle, actions on the right. Same shell as StackOverlay (the
     stack card) so the column reads as one instrument. */
  /* With three opponents the strip is about 170px wide at 1280px and 26px at
     820px, so a message has a least width of its own. 144px is what lies
     between two opponents' names at 820px: these messages stay up, so they
     may not cover a name (#4537). Their text wraps below the label. */
  .att {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 4px 10px;
    width: max(100%, 144px);
    padding: 9px 10px 9px 14px;
    background: color-mix(in srgb, var(--surface) 94%, transparent);
    backdrop-filter: blur(12px);
    -webkit-backdrop-filter: blur(12px);
    border: 1px solid var(--border-strong);
    border-radius: var(--radius-lg);
    box-shadow: var(--shadow-lg);
    color: var(--fg-muted);
    font-size: 13px;
    line-height: 1.35;
    box-sizing: border-box;
    animation: att-in 200ms var(--ease);
  }
  @keyframes att-in {
    from {
      opacity: 0;
      transform: translateY(-6px);
    }
    to {
      opacity: 1;
      transform: translateY(0);
    }
  }
  .att-label {
    font-family: var(--font-mono);
    font-size: 10px;
    letter-spacing: 0.14em;
    text-transform: uppercase;
    font-weight: 700;
    color: var(--fg-muted);
    display: inline-flex;
    align-items: center;
    gap: 6px;
    flex: 0 0 auto;
    white-space: nowrap;
  }
  .att-label.gold {
    color: var(--accent-strong);
  }
  .att-label.danger {
    color: var(--danger);
  }
  .att-text {
    flex: 1 1 140px;
    min-width: 0;
    overflow-wrap: anywhere;
  }
  .att-text strong {
    color: var(--fg);
    font-weight: 700;
  }
  .att-text .mono {
    font-family: var(--font-mono);
    font-size: 11px;
  }
  .att-btn {
    flex: 0 0 auto;
    height: 28px;
    padding: 0 10px;
    font-size: 11.5px;
    border-radius: 7px;
    display: inline-flex;
    align-items: center;
    gap: 6px;
  }
  .att-close {
    flex: 0 0 auto;
    width: 26px;
    height: 26px;
    padding: 0;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    border-radius: 7px;
  }
  .att .seat-dot {
    display: inline-block;
    width: 7px;
    height: 7px;
    border-radius: 50%;
    vertical-align: middle;
    margin-right: 4px;
  }
  .rewind-notice,
  .game-end {
    border-color: color-mix(in srgb, var(--accent) 45%, transparent);
  }

  /* A message you can dismiss clears by itself, so it may be wider and cover
     a neighbour for a moment. Its text is on a line of its own, rather than in
     a column between the label and the close button. */
  .toast {
    width: max(100%, 280px);
    position: relative;
    padding-right: 14px;
  }
  .toast .att-text {
    flex: 1 1 100%;
  }
  .toast .att-close {
    position: absolute;
    top: 5px;
    right: 8px;
  }
  .toast.error,
  .eliminated {
    border-color: var(--danger-line);
  }

  /* Who the table waits for (#9134). It comes in late, so an answer given
     at once, a bot's above all, does not flash it. */
  .table-wait {
    animation-delay: 700ms;
    animation-fill-mode: both;
  }
  .table-wait .att-text::first-letter {
    text-transform: uppercase;
  }

  /* Opening-hand roll-call: one pill per seat. */
  .mulligan-banner {
    gap: 8px;
  }
  /* The roll-call and "Not started" (#9084) stay up, so they cover nobody's
     name (#4537): they hang below the opponents' names and avatars, where
     no card is down yet. */
  .below-names {
    margin-top: 110px;
  }
  /* Beside a lone opponent's name there is room for it at the top. */
  @media (min-width: 1160px) {
    :global(.board[data-opp-count="1"]) .below-names {
      margin-top: 0;
    }
  }
  /* A phone's strip lies over the seats whatever its height. */
  @media (max-width: 599px) {
    .below-names {
      margin-top: 0;
    }
  }
  .opening-roll {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 4px 9px;
    border: 1px solid color-mix(in srgb, var(--seat-color) 58%, var(--border));
    border-radius: 999px;
    color: var(--fg);
    background: color-mix(in srgb, var(--seat-color) 12%, transparent);
    font-size: 12px;
  }
  .mull {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    font-size: 12px;
    color: var(--fg-muted);
    padding: 3px 8px;
    border-radius: 999px;
    border: 1px solid var(--border);
  }
  .mull b {
    color: var(--fg);
    font-weight: 600;
  }
  .mull.kept {
    color: var(--mint);
  }
  .mull.waiting {
    border-color: color-mix(in srgb, var(--priority) 50%, transparent);
    color: var(--priority-strong);
  }
  .mull-count {
    font-family: var(--font-mono);
    font-size: 10px;
  }

  /* ADR 0111 PR 6: the opening hand is a dock sheet (DockSheet), so
     only its body is styled here. #2346: the sheet is a stage over the
     whole table, as Arena draws it: who goes first as the headline, the
     hand as a large arc of cards, and what a mulligan does under it,
     above the dock's centred buttons. It still asks for
     SHEET_HAND_WIDTH (#2200), which a phone, where there is no stage,
     uses for its bottom sheet. */
  .mulligan-copy {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 6px;
    text-align: center;
  }
  .mulligan-copy p {
    margin: 0;
    font-size: 14px;
  }
  .mulligan-copy .first-turn {
    font-family: var(--font-display);
    font-size: clamp(30px, 4.2vw, 56px);
    font-weight: 800;
    line-height: 1.05;
    letter-spacing: -0.02em;
    color: var(--fg);
  }
  /* The cost lines sit over the board's art, so they get a frosted
     panel and full-strength text: a dim line on a busy background was
     hard to read, and the cost is the one thing a player must not
     miss. The keep cost is what applies now, so it leads. */
  /* Whose decision it is, when it is not yours: a status line, not a
     second headline over "You go first". */
  .mulligan-copy .mulligan-waiting {
    font-size: 18px;
    font-weight: 700;
    color: var(--fg);
  }
  /* S9-13: what the seat saw of its library's top, on the same frosted
     panel as the cost lines, so it reads over the board's art. */
  .mulligan-copy .mulligan-seen-top {
    padding: 6px 14px;
    border-radius: 10px;
    background: color-mix(in srgb, var(--surface) 88%, transparent);
    color: var(--fg);
  }
  .mulligan-cost {
    padding: 6px 14px;
    border-radius: 10px;
    background: color-mix(in srgb, var(--surface) 88%, transparent);
    backdrop-filter: blur(12px);
    -webkit-backdrop-filter: blur(12px);
    border: 1px solid var(--border);
    color: var(--fg);
    max-width: min(640px, 92vw);
    margin-inline: auto;
  }
  .mulligan-cost p {
    font-size: 15px;
    line-height: 1.35;
  }
  /* A laptop screen (#2959's 1280×720): two cost lines under the fan
     have to clear the dock, so the headline gives up some height. */
  @media (max-height: 800px) {
    .mulligan-copy .first-turn {
      font-size: clamp(26px, 3.2vw, 40px);
    }
  }
  .mulligan-cost .keep-cost {
    font-weight: 700;
  }
  .mulligan-copy .opening-roll-copy {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    color: var(--priority-strong);
    font-weight: 600;
  }
  /* The arc. Each card is --fan-w wide, overlapping its neighbour by
     12%, turned by its offset from the middle (--off) and dropped by
     its square, so the row bows like a held hand. --fan-w is the
     widest that fits the arc, turned, across the screen, and 40% of its
     height. */
  .mulligan-cards {
    --fan-w: min(calc((100vw - 160px) / (var(--n, 7) * 0.95)), 220px, calc(40vh * 5 / 7));
    display: flex;
    justify-content: center;
    align-items: flex-start;
    min-height: 0;
    padding: 28px 0 48px;
  }
  /* Short screens: a smaller fan, so the headline above it and the cost
     panel below it both fit inside the sheet. */
  @media (max-height: 800px) {
    .mulligan-cards {
      /* #9133: and 28px smaller again for each line on screen that a
         first hand of your own to decide does not have. */
      --fan-w: min(
        calc((100vw - 160px) / (var(--n, 7) * 0.95)),
        220px,
        calc((32vh - var(--extra, 0) * 28px) * 5 / 7)
      );
      padding: 16px 0 32px;
    }
  }
  /* 200% browser zoom: smaller again (ActionDock's short stage). */
  @media (min-width: 600px) and (max-height: 620px) {
    .mulligan-cards {
      --fan-w: min(calc((100vw - 160px) / (var(--n, 7) * 0.95)), calc(27vh * 5 / 7));
      padding: 8px 0 28px;
    }
  }
  .mulligan-card {
    position: relative;
    flex: none;
    width: var(--fan-w);
    margin-left: calc(var(--fan-w) * -0.12);
    aspect-ratio: 5 / 7;
    transform-origin: 50% 130%;
    transform: rotate(calc(var(--off, 0) * 3.5deg))
      translateY(calc(var(--off, 0) * var(--off, 0) * 5px));
  }
  .mulligan-card:first-child {
    margin-left: 0;
  }
  .mulligan-face {
    /* positioned for the failed-art pip (#33) */
    position: relative;
    width: 100%;
    height: 100%;
    border-radius: calc(var(--fan-w) * 0.05);
    box-sizing: border-box;
    overflow: hidden;
    background: var(--surface-sunken);
    border: 1px solid var(--border);
    box-shadow:
      0 18px 40px rgba(0, 0, 0, 0.55),
      0 0 0 1px rgba(0, 0, 0, 0.4);
    transform-origin: 50% 130%;
    transition: transform 160ms var(--ease);
  }
  /* Hovering a card lifts it out of the arc to be read, as Arena does:
     upright, 22px up and 12% larger.

     #2396: the face lifts, not the card. The card stays in the arc and
     keeps the pointer, so a pointer resting near its bottom edge, where
     the lifted card no longer is, still holds the hover. Lifting the
     card itself moved it out from under that pointer, and it dropped
     back and lifted again. The face undoes the card's own turn and
     drop first (the same origin, so the two compose to exactly the old
     lift). */
  .mulligan-card:hover,
  .mulligan-card:focus-visible {
    z-index: 2;
  }
  .mulligan-card:hover > .mulligan-face,
  .mulligan-card:focus-visible > .mulligan-face {
    transform: translateY(calc(var(--off, 0) * var(--off, 0) * -5px))
      rotate(calc(var(--off, 0) * -3.5deg)) translateY(-22px) scale(1.12);
  }
  /* The ring goes round the lifted face, not the place it left. */
  .mulligan-card:focus-visible {
    outline: none;
  }
  .mulligan-card:focus-visible > .mulligan-face {
    outline: 2px solid var(--fg);
    outline-offset: 2px;
  }
  @media (prefers-reduced-motion: reduce) {
    .mulligan-face {
      transition: none;
    }
  }
  .mulligan-card img {
    display: block;
    width: 100%;
    height: 100%;
    object-fit: contain;
  }
  .mulligan-card-fallback {
    display: flex;
    width: 100%;
    height: 100%;
    align-items: center;
    justify-content: center;
    padding: 12px;
    text-align: center;
    font-size: 16px;
    color: var(--fg-muted);
    box-sizing: border-box;
  }
  /* A phone has no room for an arc: the cards wrap, flat, three or
     four to a row. */
  @media (max-width: 599px) {
    .mulligan-cards {
      --fan-w: calc((100vw - 64px) / 3.4);
      flex-wrap: wrap;
      gap: 8px;
      padding: 12px 0 16px;
    }
    .mulligan-card,
    .mulligan-card:first-child {
      margin-left: 0;
      transform: none;
    }
    /* No arc to undo. */
    .mulligan-card:hover > .mulligan-face,
    .mulligan-card:focus-visible > .mulligan-face {
      transform: translateY(-22px) scale(1.12);
    }
  }

  .life-history-popover {
    position: absolute;
    top: calc(100% + 6px);
    right: 14px;
    z-index: 60;
    width: min(320px, calc(100vw - 2rem));
    max-height: 360px;
    background: var(--surface);
    border: 1px solid var(--border-strong);
    border-radius: var(--radius-lg);
    color: var(--fg-muted);
    font-size: 0.85em;
    display: flex;
    flex-direction: column;
    box-shadow:
      0 12px 32px rgba(0, 0, 0, 0.55),
      inset 0 1px 0 color-mix(in srgb, var(--overlay-ink) 5%, transparent);
  }
  .life-history-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 0.5rem 0.75rem;
    border-bottom: 1px solid var(--overlay);
    text-transform: uppercase;
    letter-spacing: 0.12em;
    font-size: 0.75em;
    color: var(--fg-muted);
    font-weight: 700;
  }
  .life-history-close {
    background: transparent;
    border: none;
    color: var(--fg-muted);
    line-height: 1;
    cursor: pointer;
    padding: 0 0.25rem;
  }
  .life-history-body {
    overflow-y: auto;
    padding: 0.4rem 0.6rem;
    display: flex;
    flex-direction: column;
    gap: 0.6rem;
  }
  /* A <section> inside the route's own: not the full-screen one. */
  .life-history-seat {
    position: static;
    flex: none;
    padding: 0;
    gap: 0;
  }
  .life-history-seat-name {
    display: flex;
    align-items: center;
    gap: 0.4rem;
    margin: 0 0 0.25rem 0;
    font-size: 0.95em;
    font-weight: 600;
    color: var(--fg);
  }
  .life-history-empty {
    margin: 0 0 0 1.1rem;
    font-size: 0.85em;
  }
  .life-history-entries {
    list-style: none;
    margin: 0;
    padding: 0 0 0 1.1rem;
    display: flex;
    flex-direction: column;
    gap: 0.15rem;
  }
  .life-history-entries li {
    display: grid;
    grid-template-columns: 3rem 4rem 1fr;
    align-items: baseline;
    column-gap: 0.4rem;
  }
  .life-delta {
    font-variant-numeric: tabular-nums;
    font-weight: 600;
    text-align: right;
  }
  .life-delta.gain {
    color: var(--mint);
  }
  .life-delta.loss {
    color: var(--danger);
  }
  .life-newtotal {
    color: var(--fg-muted);
    font-variant-numeric: tabular-nums;
  }
  .life-time {
    font-size: 0.85em;
  }

  /* Pre-game deck import modal (S08.5 wave 1) — the shared prompt
     shell, at its full-screen layer (z 200, DESIGN.md §4): over the
     action dock, which covered its main button on a tablet (#8763).
     Settings and the bug report come later in the page, so they still
     open over it. */
  .deck-import-modal-backdrop {
    padding: 1rem;
  }
  /* Wide enough for four of the picker's tiles; its tab bar runs to the
     dialog's edges. */
  .deck-import-modal {
    --picker-pad: 22px;
    width: min(760px, 100%);
  }
  .import-hint {
    margin-top: 4px;
  }
  .linkish {
    background: none;
    border: none;
    color: var(--accent-strong);
    text-decoration: underline;
    cursor: pointer;
    padding: 0;
    font: inherit;
    box-shadow: none;
  }
  .linkish:hover {
    color: var(--accent);
    background: transparent;
    box-shadow: none;
  }
</style>
