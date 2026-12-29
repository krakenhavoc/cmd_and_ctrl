<script lang="ts">
  // ActionDock — ADR 0111 (S56 PR 2). Every button a player presses to
  // move the game on, in one place: the screen's bottom-right corner
  // (owner decision 1). Game.svelte mounts it beside the Board, inside
  // `.play-area`, for a seated viewer on the live game only: never for a
  // spectator, never while the dev replay scrubber shows a past frame,
  // never before the first snapshot.
  //
  // Top to bottom:
  //   1. Header — PhaseDisplay: turn, phase track and pins, step label.
  //   2. Status line — the running bluff, the CR 732 loop notice, or
  //      what `next` will do. Always one row tall, so the dock does not
  //      change height (and move the self panel) on every priority pass.
  //   3. Toggles row — hold, autopass, bluff, the one Undo with its
  //      count, and the ⋯ menu (`group "priority controls"`). PR 7
  //      (owner decision 3): the ⋯ menu moved here from the command bar
  //      and opens upward (GameMenu.svelte).
  //   4. Prompt area — the open request (lib/dock.ts, PR 3), if any:
  //      its question line, its row of options and a refusal it can
  //      answer, all inside one non-modal `role="dialog"` named as the
  //      control it replaced was.
  //   5. Action bar — the secondary on the left, ONE primary on the
  //      right. Pass turn and `next`, unless a request that takes the
  //      bar is open (a block declaration, a combat selection): then its
  //      buttons, inside its dialog, until it closes.
  //
  // `next` and Pass turn are rendered disabled, never hidden, when the
  // viewer cannot press them: the e2e suite reads `isEnabled()` on both
  // and the tutorial anchors to them.
  //
  // Keys (ADR 0111 §1, ADR 0047): Space is still "pass priority" through
  // the shortcut layer and still defers to a focused button. Enter on a
  // focused action-bar button presses that button and nothing else (it
  // is stopped here, so the window handler below does not also fire).
  //
  // PR 4: this is the table's ONE Enter / Escape handler for prompts.
  // Enter presses the open request's primary and Escape its cancel, as
  // lib/dock.ts's dockKeyFor decides: only a button that advertises the
  // key, never while a modal layer or a text field has the keyboard,
  // never Enter on a control focused from the keyboard (#8787: one a
  // mouse click left focused gives it up). It replaced Game.svelte's
  // window-level targeting Enter / Escape and its combat-selection
  // Escape. Enter with focus on the board never presses `next`, and
  // Escape never touches it: `next` is not a request's button. Focus
  // does not move on an ordinary priority frame: that would steal it on
  // every pass.
  //
  // PR 6: a request may be a SHEET (owner decision 2): its body is drawn
  // in a panel that grows up out of the dock, inside the same dialog as
  // its bar buttons, with a minimise control on its top edge. The rest
  // of the board stays visible and clickable (no backdrop); focus goes
  // into the sheet when it opens; minimised, the request stays open and
  // a restore chip takes the prompt area. The sheet's own modal layer
  // ("sheet") stands the global shortcuts down but not this handler.

  import { sideboardingOf } from "../../match";
  import type { GameView } from "../../protocol";
  import PhaseDisplay from "./PhaseDisplay.svelte";
  import BluffChip from "./BluffChip.svelte";
  import GameMenu from "./GameMenu.svelte";
  import type { GameMenuOptions } from "../../gameMenu";
  import { concessionUndoable } from "../../concession";
  import Icon from "../Icon.svelte";
  import {
    activeDockRequest,
    dockKeyFor,
    dockTakesEnter,
    requestKey,
    undoBacksOut,
    isTypingTarget,
    sheetKey,
    SHEET_BESIDE_GAP,
    sheetPlacement,
    sheetWidth,
    takesBar,
    type DockAction,
    flowOpen,
  } from "../../dock";
  import { foreignModalOpen } from "../../modalLayers";
  import { tick, untrack } from "svelte";
  import { formatUndoCount, isUnlimitedUndo } from "../../tableSettings";
  import { keyboardFocus } from "../../keepFocus";
  import { holdPriority, setHoldPriority, toggleHoldPriority } from "../../holdPriority";
  import { bluffStatus, bluffStatusText } from "../../bluff";
  import { stackHoldStatus, stackHoldStatusText } from "../../stackHold";
  import { PASSES_ELSEWHERE_TEXT, PASSES_ELSEWHERE_TITLE } from "../../seatUse";
  import { settings } from "../../settings";
  import { ariaKeyshortcuts, effectiveBindings, formatChord, isMacLike } from "../../shortcuts";
  import type { PlayingAsBannerModel } from "../../playingAs";
  import {
    passHint,
    poolLossNote,
    primaryKind,
    primaryTitle,
    type PrimaryKind,
  } from "../../dockHint";
  import { tableHeld, tableWaitLine } from "../../tableWait";
  import { L } from "../../labels";
  import LoopControl from "./LoopControl.svelte";
  import HandoffChip from "./HandoffChip.svelte";
  import PlayingAsBanner from "./PlayingAsBanner.svelte";
  import IdleCloseNotice from "./IdleCloseNotice.svelte";
  import type { LoopDockProps } from "../../loopShortcut";
  import type { OutsideDock } from "../../outsideRight";
  import type { PlanarDieButton } from "../../planarDie";
  import ManaCost from "./ManaCost.svelte";

  interface Props {
    view: GameView;
    viewerHasPriority: boolean;
    viewerIsActive: boolean;
    autopassEnabled: boolean;
    // #9316: End turn is running; pressing it again stops it.
    endingTurn?: boolean;
    // #9317: another tab or device of this seat is the one auto-passing.
    passesElsewhere?: boolean;
    // #628 (CR 732): the loop-breaker line, or "" when the table is
    // quiet. While it is non-empty NOTHING passes automatically — the
    // autopass toggle is suspended rather than switched off.
    loopNotice?: string;
    // ADR 0253 (#10139): the line for a loop the server noticed by itself
    // (loopCycleText), or "".
    loopCycleLine?: string;
    // ADR 0105 §7: the header's "N actions available" count.
    readyActions?: number;
    // How many of the viewer's creatures could attack right now: 0
    // unless the viewer is declaring attackers (#3267's "No attacks").
    attackersReady?: number;
    // How many attackers the viewer has staged (#3266's "Attack with N").
    attackersStaged?: number;
    onPassPriority: () => void;
    onPassTurn: () => void;
    onToggleAutopass: () => void;
    // #10109: the No interaction toggle (rule 4b of autopassDecision.ts),
    // on until it is pressed again. Omitted, it shows off and does nothing.
    noInteraction?: boolean;
    onToggleNoInteraction?: () => void;
    // The one Undo (ADR 0111 §1, PR 3). `undosLeft` is the seat's
    // undos_remaining (-1 on a table with no limit); `canUndo` is the
    // server's budget rule as Game.svelte reads it (hasUndoBudget).
    undosLeft?: number;
    canUndo?: boolean;
    // Why Undo is unavailable, shown as its title and standing in for
    // the count (#2963). Null/absent when it is allowed.
    undoBlockedReason?: string | null;
    onUndo?: () => void;
    // The dock's live size, for --dock-w / --dock-h (ADR 0111 §4).
    onSize?: (width: number, height: number) => void;
    // PR 6: the open sheet's width (0 when none is open, or it is
    // minimised), so the hover zoom can move left of it (§4).
    onSheet?: (width: number) => void;
    // #2374: whether a stage sheet (the opening hand) is up and not
    // folded away, so the log drawer, opened over it, draws above it.
    onStage?: (up: boolean) => void;
    // #9509: what a toggle key just did, read out ("Hold on").
    toggleNews?: { n: number; text: string };
    // #2959 / #3095: the open sheet lies over something the player can
    // act on, on the board (Game.svelte measures it; lib/sheetCover.ts).
    // The sheet folds to its question line, once per sheet.
    sheetCoversBoard?: boolean;
    // PR 7 (owner decision 3): the ⋯ menu, last on the toggles row.
    // Game.svelte builds it; omitted, the row has no ⋯.
    menu?: GameMenuOptions;
    // ADR 0193 §9 (CR 732.2): the loop control. Game.svelte builds it;
    // omitted, the dock has none.
    loop?: LoopDockProps;
    // ADR 0191 (amended 2026-10-19, #3833, #4054): the shortcuts for a live
    // right over the cards you own outside the game (Wish's "name a card
    // to play", the cards a granted cast opens in the sideboard tab). The
    // sideboard is no pile on the table. Game.svelte builds it; omitted or
    // empty, none.
    outside?: OutsideDock;
    // ADR 0206 (#4211): the seat looking, so the attack-direction line can
    // name who it may attack. Null or absent for a spectator.
    viewerID?: string | null;
    // #4434: the next decision is owed on the other board of a turn the
    // viewer plays for another seat. Drawn as a small chip over the dock's
    // top edge; absent or null, none. Game.svelte builds it.
    handoff?: { whose: string; onJump: () => void } | null;
    // ADR 0167 §9: "Playing as Bob" and its toggle, or who controls or
    // chooses for whom. Here and not over the board, where it covered an
    // opponent (#9633). Game.svelte builds it; absent or null, none.
    playingAs?: { line: PlayingAsBannerModel; onToggle: () => void } | null;
    // ADR 0216 §10: the planar die at a Planechase table, CR 901.9's
    // special action with its cost. Game.svelte builds it from the
    // server's legal move (lib/planarDie.ts); absent or null at any
    // other table. Disabled, not hidden, outside its window.
    planarDie?: { button: PlanarDieButton; onPress: () => void } | null;
  }

  const {
    view,
    viewerHasPriority,
    viewerIsActive,
    autopassEnabled,
    endingTurn = false,
    passesElsewhere = false,
    loopNotice = "",
    loopCycleLine = "",
    readyActions = 0,
    attackersReady = 0,
    attackersStaged = 0,
    onPassPriority,
    onPassTurn,
    onToggleAutopass,
    noInteraction = false,
    onToggleNoInteraction = () => {},
    undosLeft = 0,
    canUndo = false,
    undoBlockedReason = null,
    onUndo = () => {},
    onSize,
    onSheet,
    onStage,
    toggleNews = { n: 0, text: "" },
    sheetCoversBoard = false,
    menu,
    loop,
    outside,
    viewerID = null,
    handoff = null,
    playingAs = null,
    planarDie = null,
  }: Props = $props();

  // ADR 0121 §6: while the opening roll is open there is no turn yet.
  // `next`, Pass turn and the toggles are disabled (never hidden: the
  // e2e suite and the tutorial read them). The ⋯ menu stays.
  const preGame = $derived(!!view.opening_roll);
  // #8769: nor is there one between two games of a match (ADR 0222 §3).
  // Undo stays: it can take back the concession that ended the game.
  // #8853: nor for a player who is out of the game.
  const viewerOut = $derived(
    viewerID != null && !!view.seats.find((s) => s.id === viewerID)?.eliminated,
  );
  const skipping = $derived(autopassEnabled && !viewerOut);
  const quiet = $derived(noInteraction && !viewerOut);
  const noTurn = $derived(preGame || viewerOut || sideboardingOf(view) !== null);
  // #8786: nor while the table waits for a prompt. The server refuses
  // every pass until it is answered, and End turn with it.
  const held = $derived(tableHeld(view));
  const canPass = $derived(viewerHasPriority && !noTurn && !held);
  // #9316: a running End turn can be stopped whatever the table waits for.
  const canPassTurn = $derived(viewerIsActive && !noTurn && (!held || endingTurn));

  // #3267: the primary says what pressing it does — Pass with something
  // on the stack, No attacks when creatures could attack and none has,
  // Next otherwise. Its accessible name is its visible text.
  // #3266: Attack with N while creatures are staged.
  const PRIMARY_LABELS: Record<Exclude<PrimaryKind, "attack">, string> = {
    pass: L.pass,
    next: L.next,
    endsTurn: L.nextEndsTurn,
    yourTurnNext: L.nextYourTurn,
    noAttacks: L.noAttacks,
  };
  const primary = $derived(primaryKind(view, attackersReady, attackersStaged));
  const primaryLabel = $derived(
    primary === "attack" ? L.attackWith(attackersStaged) : PRIMARY_LABELS[primary],
  );

  // ---- keys --------------------------------------------------------
  // Read from the same binding map the dispatcher uses, so a rebound
  // key updates the tooltip, the cap and aria-keyshortcuts together,
  // and none of them can advertise a dead key.
  const mac = isMacLike();
  const keys = $derived(effectiveBindings($settings.shortcuts.bindings));
  const keysOn = $derived($settings.shortcuts.enabled);
  function keyHint(chord: string): string {
    if (!keysOn || !chord) return "";
    return ` (${formatChord(chord, mac)})`;
  }
  function ariaKeys(chord: string): string | undefined {
    if (!keysOn || !chord) return undefined;
    return ariaKeyshortcuts(chord) || undefined;
  }
  const nextCap = $derived(keysOn && keys.passPriority ? formatChord(keys.passPriority, mac) : "");

  // Enter on a focused action-bar button presses it, once, and the
  // keypress ends there. A disabled button never gets focus, but the
  // guard costs nothing.
  function enterPresses(e: KeyboardEvent, enabled: boolean, press: () => void): void {
    if (e.key !== "Enter" || e.shiftKey || e.ctrlKey || e.altKey || e.metaKey) return;
    e.preventDefault();
    e.stopPropagation();
    if (enabled) press();
  }

  // ---- the open request (lib/dock.ts) -----------------------------------
  const req = $derived($activeDockRequest);
  const reqTakesBar = $derived(takesBar(req));
  // A key from the binding map (gated by the shortcut switch), or one
  // the prompt always owns (Escape).
  function actionKeys(a: DockAction): string | undefined {
    return a.keyShortcuts ?? ariaKeys(a.chord ?? "");
  }
  function actionTitle(a: DockAction): string | undefined {
    if (a.title === undefined) return undefined;
    return a.title + (a.chord ? keyHint(a.chord) : "");
  }

  // The one Enter / Escape handler (PR 4). The dock's own buttons stop
  // Enter before it gets here.
  // PR 6: a sheet's own modal layer is not "a modal over the dock", so
  // the handler reads foreignModalOpen, not modalOpen.
  // #8787: where the last mouse click or tap left the focus. `detail` is 0
  // for the click a key makes, and Tab moves the focus elsewhere.
  let pointerFocus: Element | null = null;
  function onWindowClick(e: MouseEvent): void {
    if (e.detail > 0) pointerFocus = document.activeElement;
  }
  // Captured, because a board card answers Enter itself: once Enter is
  // the dock's, the card must not see it.
  function onWindowKeyCapture(e: KeyboardEvent): void {
    if (e.key === "Tab") pointerFocus = null;
    // The dock's own buttons press themselves.
    if ((e.target as Element | null)?.closest?.(".dock-bar")) return;
    const ctx = { modalOpen: $foreignModalOpen, pointerFocus };
    if (e.defaultPrevented || !dockTakesEnter(e, req, ctx)) return;
    const a = dockKeyFor(e as KeyboardEvent, req, ctx);
    e.preventDefault();
    e.stopPropagation();
    if (!e.repeat) a?.onPress();
  }
  function onWindowKey(e: KeyboardEvent): void {
    const a = dockKeyFor(e, req, { modalOpen: $foreignModalOpen });
    if (!a) return;
    e.preventDefault();
    a.onPress();
  }

  // ---- sheets (ADR 0111 §3, Delivery PR 6) ------------------------------
  // A request with `sheet` draws its body in a panel that grows up out
  // of the dock. It can be minimised to its question line; the request
  // stays open, its buttons stay in the bar, and a restore chip takes
  // the prompt area. A new question (a new sheet key) comes back up.
  const sheetOpen = $derived(!!req?.sheet && (!!req.sheet.attach || !!req.body));

  // The sheet's body is the picker's own DOM (DockSheet renders it in
  // the picker's component tree), moved into the panel while this
  // request is the one drawn, and moved back out when it is not.
  // `attachedFor` says whose body is in the panel now, so focus waits
  // for it.
  let attachedFor: string | null = $state(null);
  function hostSheet(host: HTMLElement, attach: ((h: HTMLElement) => () => void) | undefined) {
    let current = attach;
    let undo = current ? current(host) : () => {};
    attachedFor = currentSheetKey;
    return {
      update(next: ((h: HTMLElement) => () => void) | undefined): void {
        if (next !== current) {
          undo();
          current = next;
          undo = current ? current(host) : () => {};
        }
        attachedFor = currentSheetKey;
      },
      destroy(): void {
        undo();
        attachedFor = null;
      },
    };
  }
  const currentSheetKey = $derived(sheetKey(req));
  let minimisedKey: string | null = $state(null);
  const minimised = $derived(
    sheetOpen && minimisedKey !== null && minimisedKey === currentSheetKey,
  );
  const sheetTitle = $derived(req?.sheet?.title ?? req?.label ?? "");
  // #2346: a stage sheet (the opening hand) covers the table, and the
  // dock moves to the bottom centre under it while it is up. Minimised,
  // both go back to normal: the sheet is the restore chip in the corner.
  const staged = $derived(sheetOpen && !minimised && !!req?.sheet?.stage);
  // The parent's callback is untracked: whatever state it reads (Game's
  // own `stageUp`, to skip a no-op write) must not become this effect's
  // dependency. Svelte 5.57 tracks reads inside a called function, and
  // tracked, the write re-ran this effect, whose cleanup wrote it back:
  // an effect_update_depth_exceeded loop on the opening hand.
  $effect(() => {
    if (!onStage) return;
    const up = staged;
    untrack(() => onStage(up));
    return () => {
      if (up) untrack(() => onStage(false));
    };
  });
  let sheetEl: HTMLElement | null = $state(null);
  let restoreEl: HTMLButtonElement | null = $state(null);

  async function minimise(): Promise<void> {
    minimisedKey = currentSheetKey;
    await tick();
    restoreEl?.focus();
  }
  async function restore(): Promise<void> {
    minimisedKey = null;
    await tick();
    focusIntoSheet();
  }

  // #2959 / #3095: a sheet that opens over something the player has to
  // click on the board folds down to its question line, so the board is
  // reachable. Once per sheet: a player who brings it back keeps it up.
  // Not a stage, which covers the table on purpose.
  let autoFoldedKey: string | null = null;
  $effect(() => {
    const key = currentSheetKey;
    if (!sheetCoversBoard || !sheetOpen || minimised || req?.sheet?.stage || !key) return;
    if (autoFoldedKey === key) return;
    autoFoldedKey = key;
    void minimise();
  });

  // Focus goes into the sheet when it opens (ADR 0111 PR 6): to the
  // field or control the body marks `data-sheet-focus` (the creature-
  // type filter), else to the sheet itself, which is not a control, so
  // Enter there presses the sheet's confirm through the handler above.
  function focusIntoSheet(): void {
    const el = sheetEl;
    if (!el) return;
    const target = el.querySelector<HTMLElement>("[data-sheet-focus]") ?? el;
    target.focus();
  }
  let sheetFocusedFor: string | null = null;
  // #9511: a flow the player opened from the table (X, a cost, targets) gives
  // the focus back to what it was opened from, the card in hand, when it is
  // over. The card can't be played while the flow is open, so by the time the
  // flow is here the browser has already dropped its focus: the last one the
  // player could see (keepFocus.ts) is noted as it moves, until a click.
  let seenFocus: HTMLElement | null = null;
  let openedFrom: HTMLElement | null = null;
  function noteFocus(): void {
    if (!root?.contains(document.activeElement)) seenFocus = keyboardFocus();
  }
  $effect(() => {
    if ($flowOpen) {
      openedFrom = seenFocus;
      return;
    }
    const to = openedFrom;
    openedFrom = null;
    // A new question of the game's has the focus §1 gives it.
    if (!to || untrack(() => asking)) return;
    void tick().then(() => {
      const at = document.activeElement;
      if (to.isConnected && (!at || at === document.body)) to.focus();
    });
  });
  $effect(() => {
    const key = currentSheetKey;
    const el = sheetEl;
    if (!key || !el) {
      if (!key) sheetFocusedFor = null;
      return;
    }
    // Wait for the body to be in the panel, so a field it marks
    // `data-sheet-focus` is there to take focus.
    if (req?.sheet?.attach && attachedFor !== key) return;
    if (sheetFocusedFor === key) return;
    sheetFocusedFor = key;
    // Never out of a text field the player is typing in elsewhere.
    const active = document.activeElement;
    if (active && active !== document.body && !el.contains(active) && isTypingTarget(active)) {
      return;
    }
    focusIntoSheet();
  });

  // The play area's height, for the sheet's ceiling (60% of it on a
  // desktop, 70% on a phone, and never past the room above the dock).
  let playH = $state(0);
  let dockH = $state(0);
  // #9796: the dock's left edge in the play area, for a sheet beside it.
  let dockLeft = $state(0);
  let phone = $state(false);
  $effect(() => {
    const el = root;
    if (!el) return;
    const parent = el.offsetParent as HTMLElement | null;
    const mq = typeof matchMedia === "function" ? matchMedia("(max-width: 599px)") : null;
    const read = (): void => {
      playH = parent?.clientHeight ?? 0;
      dockH = el.offsetHeight;
      dockLeft = el.offsetLeft;
      phone = mq?.matches ?? false;
    };
    read();
    mq?.addEventListener?.("change", read);
    if (typeof ResizeObserver === "undefined") {
      return () => mq?.removeEventListener?.("change", read);
    }
    const ro = new ResizeObserver(read);
    if (parent) ro.observe(parent);
    ro.observe(el);
    return () => {
      ro.disconnect();
      mq?.removeEventListener?.("change", read);
    };
  });
  const placement = $derived(sheetPlacement(playH, dockH, dockLeft, phone));
  const sheetMaxH = $derived(placement.maxH);
  // #9796: a sheet beside the dock is not over it, so the hover zoom
  // must clear the dock as well as the sheet: report how far left of
  // the dock's right edge the sheet reaches.
  const sheetBeside = $derived(placement.beside && !req?.sheet?.stage);

  // The open sheet's width, for the hover zoom (§4: it moves left of
  // an open sheet, so hovering a card in a scry shows it beside it).
  // The callback is untracked for the same reason as onStage's above.
  $effect(() => {
    const el = sheetEl;
    if (!onSheet) return;
    if (!el || !sheetOpen || minimised) {
      untrack(() => onSheet(0));
      return;
    }
    const beside = sheetBeside;
    const report = (): void =>
      untrack(() =>
        onSheet(
          beside ? el.offsetWidth + SHEET_BESIDE_GAP + (root?.offsetWidth ?? 0) : el.offsetWidth,
        ),
      );
    report();
    if (typeof ResizeObserver === "undefined") return () => onSheet(0);
    const ro = new ResizeObserver(report);
    ro.observe(el);
    return () => {
      ro.disconnect();
      onSheet(0);
    };
  });

  // ADR 0111 §1, keyboard focus: when a request the game waits on opens
  // (a choice, a block declaration) and focus is on the body, its
  // primary takes focus, so a keyboard player answers it at once and a
  // screen reader lands on it. Once per request, and never on an
  // ordinary priority frame: that would steal focus every pass.
  //
  // PR 5: a request may ask for its dialog to take focus instead
  // (`focus: "dialog"`): a yes/no question, whose "Yes" must not be one
  // stray Enter away, or a block declaration, whose "No blocks" must not
  // be (#8912). The dialog is focusable for that and is not a control, so
  // Enter on it presses nothing. Its tabindex never depends on the request:
  // this effect can run before a changed attribute is on the page, and the
  // focus was then refused (#9268).
  //
  // #9285: two questions in a row share the dock's buttons, so the focused
  // "Done" of one became the "Shuffle" of the next. A new question under a
  // focused button moves the focus to the dialog, whatever `focus` says.
  //
  // A question that did not get the focus from here is read out instead,
  // once each time one opens. A sheet takes the focus itself (above).
  let primaryEl: HTMLButtonElement | null = $state(null);
  let dialogEl: HTMLElement | null = $state(null);
  let focusedFor: string | null = null;
  let askedFor: string | null = null;
  let asks = 0;
  let ask = $state.raw({ n: 0, text: "" });
  // What is read out: the question, where the dialog's name isn't it
  // ("declare blockers", #9268). A `live` question reads itself out.
  const asking = $derived(
    req && !req.sheet && (req.rank === "choice" || req.rank === "blocks") ? req : null,
  );
  const describes = $derived(
    !!asking?.question && !asking.live && !asking.label.includes(asking.question),
  );
  $effect(() => {
    const r = asking;
    const dialog = dialogEl;
    const el = r?.focus === "dialog" ? dialog : primaryEl;
    if (!req) focusedFor = null;
    if (!r) {
      askedFor = null;
      ask = { n: asks, text: "" };
      return;
    }
    if (!dialog) return;
    const key = requestKey(r);
    const opens = askedFor !== key;
    const active = document.activeElement;
    let landed = false;
    if (opens && active !== dialog && dialog.contains(active)) {
      focusedFor = key;
      dialog.focus();
    } else if (el && focusedFor !== key) {
      focusedFor = key;
      // The dialog has it from the last question, or from a click on its text.
      if (!active || active === document.body || active === dialog) {
        landed = active !== el;
        el.focus();
      }
    }
    if (!opens) return;
    askedFor = key;
    ask = {
      n: ++asks,
      text: landed ? "" : `Waiting for you: ${describes ? r.question : r.label}`,
    };
  });

  // An icon-only option (a player's "…", choose attackers) belongs to the
  // one before it: the two wrap together, or Bo's "…" lands on the next
  // line, beside the next player's name.
  function rowPairs(row: readonly DockAction[]): DockAction[][] {
    const out: DockAction[][] = [];
    for (const a of row) {
      if (a.icon && !a.label && out.length > 0) out.at(-1)!.push(a);
      else out.push([a]);
    }
    return out;
  }

  // ---- the one Undo ------------------------------------------------------
  const undoUnlimited = $derived(isUnlimitedUndo(undosLeft));
  const undoCount = $derived(formatUndoCount(undosLeft));
  // #8909: part-way through a cast, Undo only backs out of it.
  const undoStepsBack = $derived(undoBacksOut(req) !== null);
  const undoTitle = $derived(
    (undoStepsBack && canUndo
      ? "back out of what you are choosing — costs no undo"
      : undoBlockedReason
        ? `can't undo: ${undoBlockedReason}`
        : undoUnlimited
          ? "undo your most recent action — this table has no undo limit"
          : !canUndo
            ? "no undos remaining this turn (refreshes on your next untap)"
            : `undo your most recent action — ${undoCount} left this turn`) + keyHint(keys.undo),
  );

  // ---- status line ---------------------------------------------------
  const autopassPaused = $derived(loopNotice !== "");

  // #1307: the running bluff's line. The countdown ticks twice a
  // second while a timed bluff runs.
  let now = $state(Date.now());
  $effect(() => {
    const s = $bluffStatus;
    if (!s || s.manual) return;
    now = Date.now();
    const id = setInterval(() => (now = Date.now()), 500);
    return () => clearInterval(id);
  });
  const bluffLine = $derived(bluffStatusText($bluffStatus, now));
  // ADR 0119 §2: the stack hold's countdown, in tenths, so the table
  // does not look stalled and the player knows `next` still works.
  $effect(() => {
    const s = $stackHoldStatus;
    if (!s) return;
    now = Date.now();
    const id = setInterval(() => (now = Date.now()), 100);
    return () => clearInterval(id);
  });
  const holdLine = $derived(stackHoldStatusText($stackHoldStatus, now));
  const hint = $derived(passHint(view, viewerHasPriority, attackersStaged));
  // #8786: the news on the line, so not in its dim colour.
  const waiting = $derived(hint !== "" && hint === tableWaitLine(view));

  // ---- phone header ----------------------------------------------------
  // ADR 0111 §8: below 600px the header is one line and ▴ opens the
  // phase track (and its pins). Above it the toggle is not drawn.
  let trackOpen = $state(false);

  // ---- size ------------------------------------------------------------
  let root: HTMLElement | null = $state(null);
  // #4065: the callback is untracked, as onStage's and onSheet's are.
  // Game's onDockSize reads the size it last stored, so a tracked call
  // made this effect depend on it: every resize re-ran the effect from
  // inside the observer's own callback, and the new observer's first
  // notification, at the same depth, went undelivered. That was the
  // "ResizeObserver loop completed with undelivered notifications"
  // error the client log showed after nearly every snapshot.
  $effect(() => {
    const el = root;
    if (!el || !onSize) return;
    const report = (): void => untrack(() => onSize(el.offsetWidth, el.offsetHeight));
    report();
    if (typeof ResizeObserver === "undefined") return;
    const ro = new ResizeObserver(report);
    ro.observe(el);
    return () => ro.disconnect();
  });
</script>

<svelte:window
  onkeydown={onWindowKey}
  onkeydowncapture={onWindowKeyCapture}
  onclickcapture={onWindowClick}
  onfocusincapture={noteFocus}
  onpointerdowncapture={() => (seenFocus = null)}
/>

<section class="action-dock" class:staged aria-label={L.actions} data-area bind:this={root}>
  <h2 class="visually-hidden">{L.actions}</h2>
  <div class="dock-head">
    <PhaseDisplay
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
      viewerId={viewerID}
      {readyActions}
      {trackOpen}
    />
    <button
      type="button"
      class="track-toggle"
      aria-expanded={trackOpen}
      aria-controls="dock-phase-track"
      aria-label={trackOpen ? "hide the phase track" : "show the phase track"}
      title={trackOpen ? "hide the phase track" : "show the phase track and its stops"}
      onclick={() => (trackOpen = !trackOpen)}
    >
      {trackOpen ? "▾" : "▴"}
    </button>
  </div>

  {#if playingAs}
    <PlayingAsBanner
      line={playingAs.line}
      seats={view.seats}
      onToggle={playingAs.onToggle}
      docked
    />
  {/if}

  <!-- One row, always present, so a hint coming and going does not
       resize the dock and reflow the self panel under the pointer. -->
  <div class="dock-status">
    {#if autopassPaused}
      <!-- #628 (CR 732): the loop breaker. "Why has autopass stopped
           working" is the only question it answers, so it sits right
           above the toggle it is talking about. -->
      <div class="loop-notice" role="status" aria-live="polite">
        <span class="loop-label">{L.loopDetected}</span>
        <span class="loop-text">{loopCycleLine || loopNotice} Autopass paused.</span>
      </div>
    {:else if loop && loop.state.mode !== "none"}
      <!-- ADR 0193 §9: a loop being recorded or proposed, for every seat. -->
      <LoopControl {...loop} />
    {:else if loopCycleLine}
      <!-- ADR 0253 (#10139): a loop the server noticed by itself: one it
           runs to its end, or an optional one being repeated. -->
      <div class="loop-notice" role="status" aria-live="polite">
        <span class="loop-label">{L.loopDetected}</span>
        <span class="loop-text">{loopCycleLine}</span>
      </div>
    {:else if bluffLine}
      <!-- Only the viewer sees this line. -->
      <span class="bluff-status" role="status">{bluffLine}</span>
    {:else if holdLine}
      <!-- ADR 0119 §2. Only the viewer sees this line. A timer, not a
           status: a countdown read aloud ten times a second is noise. -->
      <span class="hold-line">
        <span class="hold-status" role="timer">{holdLine}</span>
        <!-- #2853: the one-click "let me respond" for a stack item auto-pass
             is about to let resolve. It arms the hold, which keeps this
             stack and clears itself once the stack empties; `h` does the
             same from the keyboard. -->
        <button
          type="button"
          class="wait-respond"
          aria-label={L.waitToRespond}
          title={"keep priority on this stack so you can respond" + keyHint(keys.holdPriority)}
          onclick={() => setHoldPriority(true)}>wait</button
        >
      </span>
    {:else if passesElsewhere && !waiting}
      <!-- #9317: this seat's auto-pass runs in another tab or device. -->
      <span class="pass-hint" role="status" title={PASSES_ELSEWHERE_TITLE}
        >{PASSES_ELSEWHERE_TEXT}</span
      >
    {:else if hint && !reqTakesBar}
      <!-- What `next` will do — not while a request has taken the bar
           and `next` is not on it. -->
      <span class="pass-hint" class:waiting>{hint}</span>
    {/if}
  </div>

  <div class="dock-toggles" role="group" aria-label={L.priorityControls}>
    <!-- #323: the escape hatch for "I DO want to respond to my own
         spell". It has to be clickable BEFORE the cast — once the spell
         is announced the client auto-passes on the following snapshot.
         #2853: it holds every stack item, an opponent's too, and turns
         itself off once the stack it held has emptied. -->
    <button
      type="button"
      class="action hold"
      class:on={$holdPriority}
      aria-pressed={$holdPriority}
      aria-keyshortcuts={ariaKeys(keys.holdPriority)}
      disabled={noTurn}
      onclick={toggleHoldPriority}
      title={($holdPriority
        ? "hold ON — you keep priority on every stack item, yours and opponents', until the stack empties; click to release"
        : "hold OFF — click to keep priority on every stack item, yours and opponents', until the stack empties. Click before you cast to respond to your own spell") +
        keyHint(keys.holdPriority)}
    >
      {$holdPriority ? "hold ✓" : "hold"}
    </button>
    <!-- ADR 0143 §4.2: Skip to my turn, the old autopass toggle with its
         safety belt built in. The label is fixed and the state is
         aria-pressed: it is the tutorial's let-the-bot-play anchor (ADR
         0076 §2.4), so it must not change with the ✓ and ⏸ the visible
         text carries. -->
    <button
      type="button"
      class="action skip-to-my-turn"
      class:on={skipping && !autopassPaused}
      class:paused={autopassPaused}
      aria-label={L.skipToMyTurn}
      aria-pressed={skipping}
      aria-keyshortcuts={ariaKeys(keys.toggleAutopass)}
      disabled={noTurn}
      onclick={onToggleAutopass}
      title={(autopassPaused
        ? "Skip to my turn PAUSED — a loop is resolving (CR 732). Use next to step through it; passing resumes on the next real play"
        : skipping
          ? "Skip to my turn ON — passes and resolves everything until your next main phase, stopping only for a choice you have to make; click to turn off"
          : "Skip to my turn — pass and resolve everything until your next main phase. It stops only for a choice you have to make, or a pinned phase icon") +
        keyHint(keys.toggleAutopass)}
    >
      {autopassPaused ? "skip to my turn ⏸" : skipping ? "skip to my turn ✓" : "skip to my turn"}
    </button>
    <!-- #10109: No interaction, beside Skip to my turn. It passes what
         opponents do until pressed again, and leaves the viewer's own turn
         alone. As with Skip, the name is fixed and the state is
         aria-pressed plus the ✓ (or ⏸ under a CR 732 loop). -->
    <button
      type="button"
      class="action no-interaction"
      class:on={quiet && !autopassPaused}
      class:paused={quiet && autopassPaused}
      aria-label={L.noInteraction}
      aria-pressed={quiet}
      aria-keyshortcuts={ariaKeys(keys.toggleNoInteraction)}
      disabled={noTurn}
      onclick={onToggleNoInteraction}
      title={(quiet && autopassPaused
        ? "No interaction PAUSED — a loop is resolving (CR 732). Passing resumes on the next real play"
        : quiet
          ? "No interaction ON — passes everything opponents do, answers in hand or not, until you click again. Your own turn, your choices, a pinned phase and hold still stop it; click to turn off"
          : "No interaction — pass everything opponents do, answers in hand or not, until you click again. Your own turn plays as usual, and you are still asked for blockers and other choices") +
        keyHint(keys.toggleNoInteraction)}
    >
      {quiet && autopassPaused ? "no interaction ⏸" : quiet ? "no interaction ✓" : "no interaction"}
    </button>
    <!-- ADR 0111 §5: always shown, set up or not. -->
    <BluffChip
      keyHint={keyHint(keys.toggleBluff)}
      keyShortcuts={ariaKeys(keys.toggleBluff)}
      locked={noTurn}
    />
    {#each outside?.chips ?? [] as chip (chip.kind + (chip.cardID ?? ""))}
      <!-- The cards you own outside the game are reached only through an
           effect, so this is here only while one gives you the right. -->
      <button
        type="button"
        class="action hold outside"
        data-testid={chip.kind === "name"
          ? "name-outside-card"
          : chip.kind === "cost"
            ? "name-outside-cost-cards"
            : "open-outside-cards"}
        title={chip.title}
        onclick={() => outside?.onPress(chip.kind, chip.cardID)}
      >
        {chip.label}
      </button>
    {/each}
    {#if planarDie}
      <!-- ADR 0216 §10: CR 901.9's planar die. The name is the visible
           text; the cost is drawn as a pip and read out as the button's
           description, so the name stays the contract label. -->
      <button
        type="button"
        class="action hold planar-die"
        data-testid="roll-planar-die"
        disabled={!planarDie.button.enabled || noTurn}
        title={planarDie.button.title}
        aria-describedby="planar-die-cost"
        onclick={() => planarDie?.onPress()}
        >{L.rollPlanarDie}<span class="die-cost" aria-hidden="true"
          ><ManaCost cost={planarDie.button.cost} size={13} /></span
        ></button
      >
      <span id="planar-die-cost" class="visually-hidden">costs {planarDie.button.cost}</span>
    {/if}
    <!-- Undo and ⋯ travel together: when the row has to wrap they drop
         to the second row side by side, not one chip alone (#3894). -->
    <div class="dock-tail">
      <!-- ADR 0111 PR 3: the one Undo, out of the ⋯ menu and the attack
         row. Disabled, not hidden, when the budget is spent; the server
         keeps the rules, this only reads them. -->
      <button
        type="button"
        class="action undo"
        disabled={!canUndo || preGame}
        aria-label={undoBlockedReason
          ? `Undo (unavailable: ${undoBlockedReason})`
          : undoUnlimited
            ? "Undo (no limit)"
            : `Undo (${undoCount} left)`}
        aria-keyshortcuts={ariaKeys(keys.undo)}
        onclick={onUndo}
        title={undoTitle}
      >
        <Icon name="undo" size={13} />{#if !undoBlockedReason}<span class="undo-count"
            >{undoCount}</span
          >{/if}
      </button>
      <!-- ADR 0111 PR 7 (owner decision 3): the ⋯ menu, out of the command
         bar. Last on the row, opening upward. -->
      {#if menu}
        <GameMenu
          {...menu}
          placement="up"
          concessionUndoable={concessionUndoable(view, viewerID)}
        />
      {/if}
    </div>
  </div>

  {#snippet actionButton(a: DockAction, cls: string)}
    <button
      type="button"
      class={cls}
      class:emphasis={a.emphasis}
      class:align-end={a.alignEnd}
      class:clip={a.clip}
      disabled={a.disabled}
      aria-pressed={a.pressed}
      aria-label={a.ariaLabel}
      aria-keyshortcuts={actionKeys(a)}
      title={actionTitle(a)}
      onclick={a.onPress}
      onkeydown={(e) => enterPresses(e, !a.disabled, a.onPress)}
    >
      {#if a.icon}<Icon name={a.icon} size={12} />{/if}
      {#if a.seatColor}<span class="seat-dot" style="background:{a.seatColor}"></span>{/if}
      {#if a.clip}<span class="clip-text">{a.label}</span>{:else}{a.label}{/if}
      {#if a.note}<span class="note">{a.note}</span>{/if}
      {#if a.cap}<kbd class="cap" aria-hidden="true">{a.cap}</kbd>{/if}
    </button>
  {/snippet}

  <!-- Always mounted, so a screen reader is already listening to it. Keyed,
       so the same words asked again are read again. -->
  <span class="visually-hidden" role="status" aria-live="polite" data-ask-announcer
    >{#key ask.n}<span>{ask.text}</span>{/key}</span
  >
  <span class="visually-hidden" role="status" aria-live="polite" data-toggle-announcer
    >{#key toggleNews.n}<span>{toggleNews.text}</span>{/key}</span
  >

  <!-- The open request (lib/dock.ts): one non-modal dialog holding its
       question, its options and, when it takes the bar, its buttons. -->
  {#if req}
    <div
      class="dock-request"
      role="dialog"
      aria-label={req.label}
      data-rank={req.rank}
      aria-describedby={describes ? "dock-question-text" : undefined}
      tabindex="-1"
      bind:this={dialogEl}
    >
      {#if sheetOpen}
        <!-- ADR 0111 §3: the sheet grows up out of the dock, right-
             aligned with it. It is inside the request's dialog, so its
             body and the bar's buttons share one dialog (and one name).
             Minimised, it stays mounted (the picker keeps its scroll
             and its fields) and is hidden; the restore chip below
             brings it back. The body is the picker's own DOM, moved in
             (hostSheet); a request without `attach` draws `body`. -->
        <div
          class="dock-sheet"
          class:minimised
          class:stage={!!req.sheet?.stage}
          class:beside={sheetBeside}
          hidden={minimised}
          tabindex="-1"
          bind:this={sheetEl}
          style:--sheet-want="{sheetWidth(req)}px"
          style:max-height={sheetMaxH > 0 && !req.sheet?.stage ? `${sheetMaxH}px` : undefined}
          style:--sheet-beside-w={sheetBeside ? `${placement.maxW}px` : undefined}
        >
          <header class="sheet-head">
            <h2 class="sheet-title">
              {sheetTitle}{#if req.sheet?.src}<span class="prompt-src" aria-hidden="true"
                  >{req.sheet.src}</span
                >{/if}
            </h2>
            {#if req.sheet?.stage}
              <!-- A stage covers the table, so its minimise says what it
                   is for, as Arena's "View Battlefield" does. -->
              <button
                type="button"
                class="sheet-min view-table"
                aria-expanded="true"
                title="fold this away to look at the table; it stays open"
                onclick={minimise}><Icon name="chevron-down" size={14} />View table</button
              >
            {:else}
              <button
                type="button"
                class="sheet-min"
                aria-label="minimise"
                aria-expanded="true"
                title="minimise — fold this down to look at the board; it stays open"
                onclick={minimise}><Icon name="chevron-down" size={14} /></button
              >
            {/if}
          </header>
          {#if req.sheet?.attach}
            <div class="sheet-body" use:hostSheet={req.sheet.attach}></div>
          {:else if req.body}
            <div class="sheet-body">
              {@render req.body()}
            </div>
          {/if}
          {#if req.sheet?.count}
            <div class="sheet-foot">
              <span class="prompt-count">{req.sheet.count}</span>
            </div>
          {/if}
        </div>
      {/if}
      <div class="dock-prompt" role={req.group ? "group" : undefined} aria-label={req.group}>
        {#if sheetOpen && minimised}
          <!-- The minimised sheet's question line: one click (or Enter
               on it) brings the sheet back. -->
          <button
            type="button"
            class="sheet-restore"
            aria-label={`restore: ${sheetTitle}`}
            aria-expanded="false"
            title="bring the sheet back up"
            bind:this={restoreEl}
            onclick={restore}
          >
            <Icon name="chevron-up" size={13} />
            <span class="restore-title">{sheetTitle}</span>
            {#if req.sheet?.count}<span class="q-detail">{req.sheet.count}</span>{/if}
          </button>
        {/if}
        {#if req.question}
          <div
            class="dock-question"
            role={req.live ? "status" : undefined}
            aria-live={req.live ? "polite" : undefined}
          >
            {#if req.tag}<span class="q-tag tone-{req.tone ?? 'plain'}">{req.tag}</span>{/if}
            <span class="q-text"
              ><span id="dock-question-text">{req.question}</span>{#if req.detail}<span
                  class="q-detail">{` · ${req.detail}`}</span
                >{/if}</span
            >
          </div>
        {/if}
        {#if req.hint}
          <p class="dock-hint" class:warn={req.hintWarn}>{req.hint}</p>
        {/if}
        {#if req.body && !req.sheet}
          {@render req.body()}
        {/if}
        {#if req.row && req.row.length > 0}
          <div class="dock-row" class:stack={req.rowLayout === "stack"}>
            {#if req.rowLead}<span class="row-lead">{req.rowLead}</span>{/if}
            {#each rowPairs(req.row) as pair (pair[0].id)}
              {#if pair[0].groupLead}<span class="row-lead group-lead" data-group-lead
                  >{pair[0].groupLead}</span
                >{/if}
              {#if pair.length > 1}
                <span class="row-pair">
                  {#each pair as a (a.id)}{@render actionButton(a, "dock-btn row-btn")}{/each}
                </span>
              {:else}
                {@render actionButton(pair[0], "dock-btn row-btn")}
              {/if}
            {/each}
          </div>
        {/if}
        {#if req.refusal}
          <div class="dock-refusal" class:danger={req.refusal.tone === "danger"} role="alert">
            <span class="q-tag tone-{req.refusal.tone ?? 'gold'}">{req.refusal.tag}</span>
            <span class="q-text"
              ><strong>{req.refusal.text}</strong>{#if req.refusal.detail}<span class="q-detail"
                  >{` · ${req.refusal.detail}`}</span
                >{/if}</span
            >
            <span class="refusal-actions">
              {#each req.refusal.actions as a (a.id)}
                {@render actionButton({ ...a, emphasis: true }, "dock-btn row-btn")}
              {/each}
              {#if req.refusal.onDismiss}
                <button
                  type="button"
                  class="refusal-close"
                  aria-label="dismiss"
                  onclick={req.refusal.onDismiss}><Icon name="x" size={12} /></button
                >
              {/if}
            </span>
          </div>
        {/if}
      </div>
      {#if reqTakesBar && (req.primary || (req.secondary?.length ?? 0) > 0)}
        <!-- The request's own bar: its secondaries left, its one primary
             in the corner. `next` and Pass turn give way until it closes. -->
        <div class="dock-bar">
          {#each req.secondary ?? [] as a (a.id)}
            {@render actionButton(a, "dock-btn secondary")}
          {/each}
          {#if req.primary}
            {@const p = req.primary}
            <button
              type="button"
              class="dock-btn primary request-primary"
              bind:this={primaryEl}
              disabled={p.disabled}
              aria-label={p.ariaLabel}
              aria-keyshortcuts={actionKeys(p)}
              title={actionTitle(p)}
              onclick={p.onPress}
              onkeydown={(e) => enterPresses(e, !p.disabled, p.onPress)}
            >
              {p.label}{#if p.note}{" "}<span class="note">{p.note}</span>{/if}{#if p.cap}<kbd
                  class="cap"
                  aria-hidden="true">{p.cap}</kbd
                >{/if}
            </button>
          {/if}
        </div>
      {/if}
    </div>
  {/if}

  <!-- The action bar. Its slots never move: secondary on the left, the
       one primary in the very corner, so the pointer's resting place is
       always the button that moves the game on. -->
  {#if !reqTakesBar}
    <div class="dock-bar">
      <!-- ADR 0143 §4.2: End turn is the active player's alone, so it is
           drawn only on your own turn. next keeps the corner either way
           (its margin-left: auto). -->
      {#if viewerIsActive && !noTurn}
        <button
          type="button"
          class="dock-btn secondary end-turn"
          class:on={endingTurn}
          aria-pressed={endingTurn}
          disabled={!canPassTurn}
          aria-keyshortcuts={ariaKeys(keys.passTurn)}
          onclick={onPassTurn}
          onkeydown={(e) => enterPresses(e, canPassTurn, onPassTurn)}
          title={(endingTurn
            ? "End turn ON — passes for you until your turn ends, stopping when you can answer an opponent's spell or ability; click to stop it"
            : "pass for you through every step of the rest of your turn; triggers still happen, and it stops for anything you must decide, a pinned phase icon, or an opponent's spell or ability you can answer") +
            keyHint(keys.passTurn)}
        >
          {L.endTurn}{#if endingTurn}<span aria-hidden="true">✓</span>{/if}
        </button>
      {/if}
      <button
        type="button"
        class="dock-btn primary next"
        class:viewer-priority={canPass}
        class:ends-turn={primary === "endsTurn"}
        class:your-turn-next={primary === "yourTurnNext"}
        aria-label={primaryLabel}
        disabled={!canPass}
        aria-keyshortcuts={ariaKeys(keys.passPriority)}
        onclick={onPassPriority}
        onkeydown={(e) => enterPresses(e, canPass, onPassPriority)}
        title={canPass
          ? `${primaryTitle(primary, view)}${poolLossNote(primary, view, viewerID)}${keyHint(keys.passPriority)}`
          : held
            ? tableWaitLine(view)
            : "you don't hold priority"}
      >
        {primaryLabel}{#if nextCap}<kbd class="cap" aria-hidden="true">{nextCap}</kbd>{/if}
      </button>
    </div>
  {/if}
  <!-- #4434: not over an open sheet, which grows up from the same edge. -->
  {#if handoff && !(sheetOpen && !minimised)}
    <HandoffChip whose={handoff.whose} onJump={handoff.onJump} />
  {/if}
  <!-- ADR 0211 §6: the game closes soon unless someone moves. Above the
       handoff chip when both show; never over an open sheet. -->
  {#if view.idle_close_at && !(sheetOpen && !minimised)}
    <IdleCloseNotice idleCloseAt={view.idle_close_at} raised={!!handoff} />
  {/if}
</section>

<style>
  /* ADR 0111 §1 and §4: the screen's bottom-right corner. Anchored to
     .play-area (Game.svelte), inset by --dock-inset so its edges line up
     with the self panel's content box: the panel keeps an empty cell
     exactly this size under its rail (PlayerPanel's .dock-spacer).
     z 55: above the log drawer (30), the strip and the command bar
     (40) and the vote panel (50); below the card-local menus (60+),
     the full-screen modals (200) and the hover zoom (300). */
  .action-dock {
    position: absolute;
    right: var(--dock-inset, 15px);
    bottom: var(--dock-inset, 15px);
    z-index: 55;
    width: clamp(300px, 26vw, 380px);
    box-sizing: border-box;
    display: flex;
    flex-direction: column;
    gap: 5px;
    padding: 8px 12px;
    background:
      linear-gradient(180deg, var(--overlay-faint) 0%, rgba(0, 0, 0, 0.2) 100%), var(--surface);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    box-shadow: var(--shadow-sm);
    color: var(--fg-muted);
    font-size: 0.95em;
  }
  .dock-head {
    display: flex;
    align-items: flex-start;
    gap: 6px;
    min-width: 0;
  }
  .dock-head > :global(.phase-display) {
    flex: 1 1 auto;
  }
  /* Phone only (below). */
  .track-toggle {
    display: none;
  }

  .dock-status {
    min-height: 1.25em;
    font-size: 0.72rem;
    line-height: 1.25;
    min-width: 0;
  }
  .pass-hint,
  .bluff-status,
  .hold-status {
    display: block;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .pass-hint {
    color: var(--fg-muted);
  }
  .pass-hint.waiting {
    color: var(--fg);
  }
  .bluff-status {
    color: var(--magenta);
    opacity: 0.85;
  }
  .hold-status {
    color: var(--fg-muted);
    font-variant-numeric: tabular-nums;
  }
  .hold-line {
    display: flex;
    align-items: center;
    gap: 6px;
    min-width: 0;
  }
  .wait-respond {
    flex: none;
    font: inherit;
    font-size: 0.72rem;
    line-height: 1.2;
    padding: 1px 8px;
    border-radius: 4px;
    border: 1px solid color-mix(in srgb, var(--accent) 55%, transparent);
    background: var(--accent-soft);
    color: var(--accent-strong);
    cursor: pointer;
  }
  .wait-respond:hover {
    background: color-mix(in srgb, var(--accent) 24%, transparent);
  }
  .loop-notice {
    display: flex;
    align-items: flex-start;
    gap: 6px;
    padding: 6px 8px;
    border: 1px solid color-mix(in srgb, var(--danger) 45%, transparent);
    border-radius: 6px;
    background: var(--danger-soft);
    line-height: 1.35;
  }
  .loop-label {
    flex: none;
    font-size: 0.66rem;
    letter-spacing: 0.08em;
    text-transform: uppercase;
    font-weight: 700;
    color: var(--danger);
  }
  .loop-text {
    opacity: 0.9;
  }

  /* Toggles: small and quiet, always in the same order. One row while
     they fit: Undo is an icon chip with its count (its name is its
     aria-label) and "Record loop" lives in the ⋯ menu, so hold, Skip to
     my turn ✓, bluff ✓, Undo and ⋯ share a desktop dock's row. When the
     dock is narrower, or a state widens a label (bluff ✓ counter, Skip to
     my turn ⏸), the last toggles wrap to a second row: a label is never
     cut off mid-word, because a flex line breaks before any item shrinks
     (#3894). */
  .dock-toggles {
    display: flex;
    flex-wrap: wrap;
    gap: 5px 6px;
    min-width: 0;
  }
  .dock-tail {
    display: flex;
    flex: 0 0 auto;
    gap: 6px;
    margin-left: auto;
  }
  .action {
    flex: 1 1 auto;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    padding: 4px 8px;
    border-radius: 6px;
    border: 1px solid var(--border);
    background: var(--overlay-faint);
    color: var(--fg);
    font-size: 0.85em;
    font-weight: 600;
    letter-spacing: 0.02em;
    cursor: pointer;
    transition:
      background 140ms var(--ease),
      border-color 140ms var(--ease),
      opacity 140ms var(--ease);
  }
  .action.planar-die {
    display: inline-flex;
    align-items: center;
    gap: 5px;
  }
  .die-cost {
    display: inline-flex;
    flex: 0 0 auto;
  }
  .visually-hidden {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip-path: inset(50%);
    white-space: nowrap;
  }
  .action:hover:not(:disabled) {
    background: color-mix(in srgb, var(--overlay-ink) 8%, transparent);
    border-color: color-mix(in srgb, var(--border) 60%, var(--overlay-ink) 40%);
  }
  .action:disabled {
    opacity: 0.45;
    cursor: not-allowed;
  }
  /* Hold engaged reads in the "user override" colour rather than
     gold — gold is priority everywhere on the table and hold isn't
     priority, it's a standing instruction about it. */
  .action.hold.on {
    background: color-mix(in srgb, var(--magenta) 18%, transparent);
    color: var(--magenta);
    font-weight: 700;
    border-color: color-mix(in srgb, var(--magenta) 55%, transparent);
  }
  .action.hold.on:hover:not(:disabled) {
    background: color-mix(in srgb, var(--magenta) 28%, transparent);
    border-color: var(--magenta);
  }
  .action.skip-to-my-turn.on,
  .action.no-interaction.on,
  .dock-btn.end-turn.on {
    background: var(--accent-soft);
    color: var(--accent-strong);
    font-weight: 700;
    border-color: color-mix(in srgb, var(--accent) 55%, transparent);
  }
  .action.skip-to-my-turn.on:hover:not(:disabled),
  .action.no-interaction.on:hover:not(:disabled),
  .dock-btn.end-turn.on:hover:not(:disabled) {
    background: color-mix(in srgb, var(--accent) 24%, transparent);
    border-color: var(--accent);
  }
  /* #628: suspended, not switched off — a distinct look from both
     `on` (gold) and `off` (flat). */
  .action.skip-to-my-turn.paused,
  .action.no-interaction.paused {
    background: color-mix(in srgb, var(--danger) 14%, transparent);
    border-color: color-mix(in srgb, var(--danger) 50%, transparent);
    color: var(--danger);
    font-weight: 700;
  }

  /* The action bar: secondary left, primary right. The primary is the
     one gold button on the table (gold = priority everywhere). */
  .dock-bar {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    padding-top: 5px;
    border-top: 1px solid var(--border);
  }
  .dock-btn {
    min-height: 32px;
    padding: 0 12px;
    border-radius: 7px;
    border: 1px solid var(--border);
    background: var(--overlay-faint);
    color: var(--fg);
    font-size: 0.9em;
    font-weight: 600;
    white-space: nowrap;
    cursor: pointer;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 8px;
  }
  .dock-btn.secondary {
    flex: 0 1 auto;
  }
  .dock-btn.primary {
    flex: 1 1 auto;
    margin-left: auto;
    max-width: 60%;
    letter-spacing: 0.04em;
  }
  /* A sheet's verb can be a sentence ("Don't discard — put Mox Diamond
     into its owner's graveyard"): it wraps rather than clips. */
  .dock-btn.request-primary,
  .dock-bar .dock-btn.secondary {
    white-space: normal;
    line-height: 1.2;
    padding-block: 4px;
    text-align: center;
  }
  .dock-btn:hover:not(:disabled) {
    background: color-mix(in srgb, var(--overlay-ink) 8%, transparent);
  }
  .dock-btn:disabled {
    opacity: 0.45;
    cursor: not-allowed;
  }
  .dock-btn:focus-visible,
  .action:focus-visible,
  .track-toggle:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }
  .dock-btn.next.viewer-priority {
    background: var(--accent);
    color: var(--accent-fg);
    font-weight: 700;
    border-color: var(--accent-strong);
  }
  .dock-btn.next.viewer-priority:hover:not(:disabled) {
    background: var(--accent-strong);
    border-color: var(--accent-strong);
  }
  /* #3826: the two passes that are not routine. The text says which;
     the ring is the second cue, so neither reads like a plain Next. */
  .dock-btn.next.ends-turn,
  .dock-btn.next.your-turn-next {
    white-space: normal;
    line-height: 1.2;
    padding-block: 4px;
    text-align: center;
  }
  .dock-btn.next.viewer-priority.ends-turn {
    box-shadow: 0 0 0 2px var(--danger);
  }
  .dock-btn.next.viewer-priority.your-turn-next {
    box-shadow: 0 0 0 2px var(--priority);
  }
  .cap {
    font-family: var(--font-mono);
    font-size: 0.7em;
    font-weight: 600;
    padding: 1px 5px;
    border-radius: 4px;
    border: 1px solid currentColor;
    letter-spacing: 0;
  }

  /* The one Undo: an icon, the word, and the count left. */
  .action.undo {
    flex: 0 1 auto;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 4px;
  }
  .undo-count {
    font-variant-numeric: tabular-nums;
    opacity: 0.8;
  }

  /* The open request (lib/dock.ts). Non-modal: it sits in the dock and
     blocks nothing on the board. */
  .dock-request {
    display: flex;
    flex-direction: column;
    gap: 5px;
    min-width: 0;
  }
  .dock-prompt {
    display: flex;
    flex-direction: column;
    gap: 5px;
    min-width: 0;
  }
  .dock-question {
    display: flex;
    align-items: baseline;
    gap: 6px;
    font-size: 0.8rem;
    line-height: 1.35;
    color: var(--fg);
    min-width: 0;
  }
  .q-tag {
    flex: none;
    display: inline-flex;
    align-items: center;
    gap: 4px;
    font-size: 0.64rem;
    letter-spacing: 0.08em;
    text-transform: uppercase;
    font-weight: 700;
    color: var(--fg-muted);
  }
  .q-tag.tone-danger {
    color: var(--danger);
  }
  .q-tag.tone-gold {
    color: var(--accent-strong);
  }
  .q-text {
    min-width: 0;
    overflow-wrap: anywhere; /* a vote is text a player typed (#8841) */
  }
  .q-detail {
    color: var(--fg-muted);
  }
  .dock-row {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 6px;
  }
  .row-pair {
    display: inline-flex;
    gap: 2px;
    max-width: 100%;
  }
  .row-lead {
    font-size: 0.75rem;
    color: var(--fg-muted);
  }
  /* #9950: a team's lead opens its players' group; it reads as a label,
     not a button, so it carries no border. */
  .row-lead.group-lead {
    font-family: var(--font-mono);
    font-variant-numeric: tabular-nums;
    white-space: nowrap;
  }
  .dock-btn.row-btn {
    min-height: 28px;
    padding: 0 10px;
    font-size: 0.82em;
    white-space: normal;
    overflow-wrap: anywhere;
    text-align: left;
  }
  /* The row's emphasised option (Attack … with all). Accent outline,
     not gold fill: gold is the action bar's one primary. */
  .dock-btn.emphasis {
    border-color: color-mix(in srgb, var(--accent) 60%, transparent);
    color: var(--accent-strong);
    background: var(--accent-soft);
  }
  .dock-btn.emphasis:hover:not(:disabled) {
    background: color-mix(in srgb, var(--accent) 24%, transparent);
  }
  .note {
    color: var(--fg-muted);
    font-weight: 500;
  }
  .seat-dot {
    flex: none;
    width: 8px;
    height: 8px;
    border-radius: 50%;
  }
  /* An inline choice's hint (PR 5): what the answer does. */
  .dock-hint {
    margin: 0;
    font-size: 0.72rem;
    line-height: 1.35;
    color: var(--fg-muted);
  }
  .dock-hint.warn {
    color: var(--danger);
  }
  .dock-request:focus {
    outline: none;
  }
  .dock-request:focus-visible {
    outline: 1px solid color-mix(in srgb, var(--accent) 70%, transparent);
    outline-offset: 2px;
    border-radius: 4px;
  }
  /* option_pick: one option per line, full width. */
  .dock-row.stack {
    flex-direction: column;
    align-items: stretch;
  }
  .dock-row.stack .dock-btn.row-btn {
    justify-content: flex-start;
    min-height: 30px;
    padding: 4px 10px;
  }
  .dock-btn.align-end {
    margin-left: auto;
  }
  /* #4435: a player's name is clipped, not wrapped, so four legal players
     take two short lines of the targeting request, not four tall ones. */
  .dock-btn.clip {
    min-width: 0;
    max-width: 8.5rem;
  }
  .dock-btn.clip .clip-text {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .dock-btn[aria-pressed="true"] {
    border-color: var(--accent);
  }
  .dock-refusal.danger {
    border-color: color-mix(in srgb, var(--danger) 45%, transparent);
    background: color-mix(in srgb, var(--danger) 10%, transparent);
  }
  .dock-refusal {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: 6px;
    padding: 6px 8px;
    border: 1px solid color-mix(in srgb, var(--accent) 45%, transparent);
    border-radius: 6px;
    background: color-mix(in srgb, var(--accent) 8%, transparent);
    font-size: 0.78rem;
    line-height: 1.35;
    color: var(--fg);
  }
  .refusal-actions {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    margin-left: auto;
  }
  .refusal-close {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 24px;
    height: 24px;
    padding: 0;
    border: none;
    border-radius: 5px;
    background: transparent;
    color: var(--fg-muted);
    cursor: pointer;
  }
  .refusal-close:hover {
    background: color-mix(in srgb, var(--overlay-ink) 8%, transparent);
  }
  .refusal-close:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }
  /* A request's primary (No blocks, Done blocking) is the gold button
     in the corner, as `next` is with priority. */
  .dock-btn.request-primary:not(:disabled) {
    background: var(--accent);
    color: var(--accent-fg);
    font-weight: 700;
    border-color: var(--accent-strong);
  }
  .dock-btn.request-primary:hover:not(:disabled) {
    background: var(--accent-strong);
  }
  /* The recommended tag on a request's primary (the which-skip
     question): the muted note colour would sit on the gold fill. */
  .dock-btn.request-primary .note {
    color: inherit;
    font-weight: 500;
  }

  /* ADR 0111 §3 (PR 6): a sheet grows up out of the dock, right-aligned
     with it: as wide as its body asks (--sheet-want, capped at 720px
     and at the screen less 24px, never narrower than the dock) and as
     tall as it needs up to 60% of the play area (max-height, set inline
     from the measured play area; 60vh until it is measured), scrolling
     inside. A dim edge, not a backdrop: the rest of the board stays
     visible, unblurred and clickable. It is inside the dock (z 55), so
     card-local menus, the full-screen modals and the hover zoom stay
     above it. */
  .dock-sheet {
    position: absolute;
    right: -1px;
    bottom: calc(100% + 6px);
    box-sizing: border-box;
    width: min(var(--sheet-want, 560px), calc(100vw - 24px));
    min-width: calc(100% + 2px);
    max-height: 60vh;
    display: flex;
    flex-direction: column;
    background: var(--surface);
    border: 1px solid var(--border-strong);
    border-radius: var(--radius-lg, 12px);
    box-shadow:
      0 0 0 1px rgba(0, 0, 0, 0.35),
      -18px -6px 40px rgba(0, 0, 0, 0.45),
      var(--shadow-lg);
    color: var(--fg);
    animation: sheet-up 180ms var(--ease);
  }
  .dock-sheet[hidden] {
    display: none;
  }
  /* #9796 (ADR 0111 §3 amendment): too little room above the dock (a
     short screen held landscape), so the sheet opens to its left,
     bottom-aligned with it, as tall as the play area allows (inline
     max-height) and no wider than the room left of the dock. */
  .dock-sheet.beside {
    right: calc(100% + 8px);
    bottom: -1px;
    width: min(var(--sheet-want, 560px), var(--sheet-beside-w, calc(100vw - 24px)));
    min-width: 0;
  }
  .dock-sheet:focus {
    outline: none;
  }
  .dock-sheet:focus-visible {
    outline: 1px solid color-mix(in srgb, var(--accent) 45%, transparent);
    outline-offset: 2px;
  }
  /* #2346: the stage, as Arena draws its opening hand. The sheet fills
     the screen and dims the table under it; the body is centred, and
     the dock (moved to the bottom centre, .staged below) is the stage's
     button row. z-index -1 inside the dock's own stacking context puts
     it under the dock's box and over the table. No backdrop-filter: it
     would make the stage a containing block for the fixed hover zoom. */
  /* #2374: the stage dims the table, not the game's top bar. It starts
     under the bar (44px and its 1px border, as the log drawer does), so
     Lobby, the game log, sound and settings stay usable while the hand
     is up; covering them hid the log a d20 rolled in the mulligan is
     written to. The top padding gives back the bar's height, so the fan
     sits where it did. */
  .dock-sheet.stage {
    position: fixed;
    inset: 45px 0 0;
    z-index: -1;
    width: auto;
    min-width: 0;
    max-height: none;
    /* #2409: with the game log open the stage's fan narrows to the room
       the drawer leaves (Game.svelte sets --stage-log-w to its width). */
    padding: max(12px, calc(6vh - 45px)) calc(24px + var(--stage-log-w, 0px)) 220px 24px;
    align-items: center;
    border: none;
    border-radius: 0;
    background: radial-gradient(
      ellipse at 50% 42%,
      color-mix(in srgb, var(--bg) 74%, transparent) 0%,
      color-mix(in srgb, var(--bg) 95%, transparent) 75%
    );
    box-shadow: none;
    animation: stage-in 240ms var(--ease);
  }
  .dock-sheet.stage:focus-visible {
    outline-offset: -4px;
  }
  .dock-sheet.stage .sheet-head {
    width: 100%;
    justify-content: center;
    padding: 0;
  }
  .dock-sheet.stage .sheet-title {
    flex: 0 1 auto;
    justify-content: center;
    font-size: 15px;
    font-weight: 600;
    color: var(--fg-muted);
  }
  /* #2403: the game log drawer, opened over the stage, starts below
     this button (GameLogPanel's .over-stage reads its top and height),
     so a move here moves that too. */
  .dock-sheet.stage .sheet-min.view-table {
    position: absolute;
    top: 16px;
    right: 20px;
    width: auto;
    height: 34px;
    gap: 6px;
    padding: 0 14px;
    border-radius: 999px;
    border-color: var(--border-strong);
    background: color-mix(in srgb, var(--surface) 85%, transparent);
    color: var(--fg);
    font-size: 13px;
    font-weight: 600;
  }
  .dock-sheet.stage .sheet-body {
    flex: 1 1 auto;
    width: 100%;
    overflow: visible;
    padding: 0;
    justify-content: center;
  }
  /* The dock under the stage: centred, its buttons as large as the
     stage's other type. */
  @media (min-width: 600px) {
    .action-dock.staged {
      right: auto;
      left: calc(50% - clamp(300px, 26vw, 380px) / 2);
    }
  }
  .action-dock.staged .dock-btn {
    min-height: 46px;
    font-size: 16px;
  }
  /* A short window (a laptop at 150% or 200% zoom): the hand, its cost
     and the whole dock don't fit one above the other, and were drawn over
     each other. The stage's dock is its buttons alone, and View table
     brings the rest back; what still doesn't fit scrolls. */
  @media (min-width: 600px) and (max-height: 620px) {
    .action-dock.staged > :is(.dock-head, .dock-status, .dock-toggles) {
      display: none;
    }
    .dock-sheet.stage {
      padding-bottom: 96px;
    }
    .dock-sheet.stage .sheet-body {
      overflow-y: auto;
      justify-content: safe center;
      gap: 6px;
    }
  }
  @keyframes stage-in {
    from {
      opacity: 0;
    }
    to {
      opacity: 1;
    }
  }
  @keyframes sheet-up {
    from {
      opacity: 0;
      transform: translateY(10px);
    }
    to {
      opacity: 1;
      transform: translateY(0);
    }
  }
  .sheet-head {
    flex: none;
    display: flex;
    align-items: flex-start;
    gap: 8px;
    padding: 12px 10px 6px 16px;
  }
  .sheet-title {
    flex: 1 1 auto;
    min-width: 0;
    margin: 0;
    font-family: var(--font-display);
    font-size: 16px;
    font-weight: 700;
    letter-spacing: -0.01em;
    text-transform: none;
    line-height: 1.25;
    color: var(--fg);
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: 4px 10px;
  }
  .sheet-min {
    flex: none;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 28px;
    height: 26px;
    padding: 0;
    border-radius: 6px;
    border: 1px solid var(--border);
    background: transparent;
    color: var(--fg-muted);
    cursor: pointer;
    box-shadow: none;
  }
  .sheet-min:hover {
    background: color-mix(in srgb, var(--overlay-ink) 8%, transparent);
    color: var(--fg);
  }
  .sheet-body {
    flex: 1 1 auto;
    min-height: 0;
    overflow-y: auto;
    overflow-x: hidden;
    padding: 2px 16px 12px;
    display: flex;
    flex-direction: column;
    gap: 12px;
  }
  .sheet-foot {
    flex: none;
    padding: 6px 16px 10px;
    border-top: 1px solid var(--border);
  }
  .sheet-restore {
    display: flex;
    align-items: center;
    gap: 6px;
    width: 100%;
    min-height: 30px;
    padding: 4px 10px;
    border-radius: 7px;
    border: 1px dashed color-mix(in srgb, var(--accent) 55%, transparent);
    background: var(--accent-soft);
    color: var(--accent-strong);
    font-size: 0.8rem;
    font-weight: 600;
    text-align: left;
    cursor: pointer;
    box-shadow: none;
  }
  .restore-title {
    flex: 1 1 auto;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .sheet-min:focus-visible,
  .sheet-restore:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }

  /* ADR 0111 §8: a phone gets a full-width bar on the bottom of the
     play area, inside the 16px gutter (the section's padding plus 6px).
     .play-area pads its bottom by --dock-h, so the board ends above the
     bar instead of under it. */
  @media (max-width: 599px) {
    .action-dock {
      left: 6px;
      right: 6px;
      bottom: 0;
      width: auto;
      gap: 6px;
      padding: 8px 10px;
    }
    .track-toggle {
      display: inline-flex;
      align-items: center;
      justify-content: center;
      flex: 0 0 auto;
      width: 28px;
      height: 24px;
      padding: 0;
      border-radius: 6px;
      border: 1px solid var(--border);
      background: transparent;
      color: var(--fg-muted);
      cursor: pointer;
    }
    /* One row: the secondaries share the left half, the primary the
       right (§8). */
    .dock-bar {
      flex-wrap: nowrap;
      gap: 6px;
    }
    .dock-btn {
      min-height: 44px;
    }
    .dock-btn.row-btn {
      min-height: 36px;
    }
    /* A phone has no Space bar to advertise. */
    .cap {
      display: none;
    }
    .dock-btn.secondary,
    .dock-btn.primary {
      flex: 1 1 50%;
      max-width: none;
      margin-left: 0;
    }
    /* §8: three or more secondaries move into a row of their own above
       the primary, which then takes the full width below them. */
    .dock-bar:has(.dock-btn.secondary + .dock-btn.secondary + .dock-btn.secondary) {
      flex-wrap: wrap;
    }
    .dock-bar:has(.dock-btn.secondary + .dock-btn.secondary + .dock-btn.secondary)
      .dock-btn.primary {
      flex-basis: 100%;
    }
    /* §8: a bottom sheet, the dock's full width, up to 70% of the play
       area (set inline), above the bar. */
    .dock-sheet {
      left: -1px;
      right: -1px;
      width: auto;
      min-width: 0;
      max-height: 70vh;
      border-radius: 12px 12px 8px 8px;
    }
    .sheet-head {
      padding: 10px 8px 4px 12px;
    }
    .sheet-body {
      padding: 2px 12px 10px;
    }
    .sheet-foot {
      padding: 6px 12px 8px;
    }
  }
</style>
