<script lang="ts">
  // DraftRoom — one draft, for a browser that holds a seat in it (ADR
  // 0222 §5, #5438): the lobby, the picks, and what follows them
  // (#5440): the deck built from the pool, and the rounds it is played
  // in.
  //
  // It owns the draft socket. Every `draft` frame is the whole view for
  // this seat and replaces the last one; the page keeps no state of its
  // own beyond what is chosen and what is in flight. The view holds this
  // seat's `pack`, `picks` and `pool` and, of every other seat, a name,
  // a status and a count (CR 905.1c).
  import { onMount, tick } from "svelte";

  import {
    autoPickToast,
    DRAFT_LOST_IN_RESTART_CODE,
    DRAFT_NEW_HASH,
    DraftApiError,
    draftErrorMessage,
    draftInviteURL,
    draftSocketURL,
    forgetDraftSeat,
    isDraftGone,
    isHost,
    isUrgent,
    clockText,
    leaveDraft,
    newPicksForViewer,
    passTarget,
    pickModeName,
    previewDraft,
    progressLine,
    rememberDraftMatch,
    seatDraftMatch,
    secondsLeft,
    SERVER_FULL_CODE,
    startDraft,
    storedDraftIDs,
    takeOf,
    takeWith,
    timerAnnouncement,
    viewAnnouncement,
    waitingLine,
    type DraftCard,
    type DraftView,
  } from "../../draft";
  import { loadArchetypesOpen } from "../../draftArchetypes";
  import { buildSecondsLeft } from "../../draftBuild";
  import {
    draftEndingOf,
    draftEndingText,
    draftEndingTitle,
    type DraftEnding,
  } from "../../draftEnding";
  import {
    forgetSplit,
    loadSplit,
    moveTo,
    pruneSide,
    pruneSplits,
    saveSplit,
    type Zone,
  } from "../../draftSplit";
  import { matchLengthName, roundsAnnouncement } from "../../draftRounds";
  import { boosterName, PACKS_ARE_APPROXIMATIONS } from "../../draftSets";
  import {
    DRAFT_DECK_REFUSED,
    DRAFT_RESTARTED,
    DraftSocket,
    type DraftError,
    type DraftSocketStatus,
  } from "../../draftSocket";
  import { L } from "../../labels";
  import { navigate } from "../../router";
  import { signedInUserID } from "../../myGames";
  import { session, setSession } from "../../session";
  import { stickColumn } from "../../stickColumn";
  import Icon from "../Icon.svelte";
  import Page from "../Page.svelte";
  import DraftArchetypesPanel from "./DraftArchetypesPanel.svelte";
  import DraftBuild from "./DraftBuild.svelte";
  import DraftCornerButtons from "./DraftCornerButtons.svelte";
  import DraftFuse from "./DraftFuse.svelte";
  import DraftPack from "./DraftPack.svelte";
  import DraftRounds from "./DraftRounds.svelte";
  import DraftPool from "./DraftPool.svelte";
  import DraftRatingsBar from "./DraftRatingsBar.svelte";
  import DraftSeats from "./DraftSeats.svelte";
  import DraftSplit from "./DraftSplit.svelte";
  import DraftReasons from "./DraftReasons.svelte";
  import DraftStatsOverlay from "./DraftStatsOverlay.svelte";
  import DraftStatsStrip from "./DraftStatsStrip.svelte";

  interface Props {
    id: string;
    /** The seat token this browser holds for the draft. */
    token: string;
    /** The draft, or this seat, is no longer there, and nobody can say why. */
    ongone: () => void;
  }
  const { id, token, ongone }: Props = $props();

  let view = $state<DraftView | null>(null);
  let status = $state<DraftSocketStatus>("connecting");
  // This page's draft ended, and why (#9237, #9238).
  let ending = $state<DraftEnding | null>(null);
  const closed = $derived(ending !== null);

  // The pick timer counts from the server's clock: `deadline - now` when
  // the frame was built, less the time passed here since it arrived.
  let frameAt = $state(0);
  let clock = $state(0);
  // The build timer (#5440) counts the same way, from `build`.
  const building = $derived(view?.state === "done" && view.phase === "building");
  // The set's colour pairs and the ratings beside its cards (#5703). A
  // cube has no set to show pairs of.
  const pairsSet = $derived(
    view && !view.cube && view.set && (view.state === "picking" || building) ? view.set : "",
  );
  const ratedCards = $derived(
    view ? [...(view.pack ?? []), ...(view.picks ?? []), ...(view.pool ?? [])] : [],
  );
  const seconds = $derived(
    !view || closed
      ? null
      : view.state === "picking"
        ? secondsLeft(view, clock - frameAt)
        : building
          ? buildSecondsLeft(view.build, clock - frameAt)
          : null,
  );

  let pendingPick = $state<string | null>(null);
  // What is chosen in the pack and not confirmed, and which of it was
  // dragged to the Sideboard. The server is told of each change, and takes
  // these if the timer runs out (#8792).
  let chosen = $state<string[]>([]);
  let chosenAside = $state<string[]>([]);
  // The socket has just opened: the server may not have what is chosen here.
  let resend = false;
  // The face-up cards ticked to use on this pick (CR 905.2c, #6102).
  let uses = $state<string[]>([]);
  const colorWords: Record<string, string> = {
    W: "White",
    U: "Blue",
    B: "Black",
    R: "Red",
    G: "Green",
  };
  const colorWord = (c: string): string => colorWords[c] ?? c;
  // The card chosen for Deal Broker's trade (#6102).
  let tradeCard = $state("");
  // Spire Phantasm's guess, and the targets of the looks (#6102).
  let guess = $state("");
  let lookSeat = $state<Record<string, number>>({});
  let lookPack = $state<Record<string, string>>({});
  // Lore Seeker's added pack, ticked (#6102).
  let addPack = $state(false);
  let pickError = $state("");
  // A deck on its way to the server, and the server's sentence for one
  // it refused (#5440).
  let pendingDeck = $state<string | null>(null);
  let deckError = $state("");
  // A finished draft is kept for a signed-in person (ADR 0222 §9).
  const kept = $derived(signedInUserID($session) !== null);
  let serverNote = $state("");
  let announce = $state("");

  let busy = $state(false);
  let actionError = $state("");
  let confirmLeave = $state(false);
  let leaving = false;
  let copied = $state(false);
  let copyFailed = $state(false);

  let inviteEl = $state<HTMLInputElement | null>(null);
  let waitingEl = $state<HTMLElement | null>(null);

  let sock: DraftSocket | null = null;

  // The picks split into Main and the Sideboard (#5699) is this browser's
  // own state, kept under the draft's id so a reload or a reconnect
  // finds it again. It holds the Sideboard; every other pick is in Main.
  // svelte-ignore state_referenced_locally
  let side = $state<string[]>(loadSplit(id));
  const picks = $derived(view?.picks ?? []);
  const sideIDs = $derived(pruneSide(picks, side));
  // Main and the Sideboard, for the stats (#5848 §6).
  const mainPicks = $derived(picks.filter((c) => !sideIDs.includes(c.id)));
  const sidePicks = $derived(picks.filter((c) => sideIDs.includes(c.id)));

  function setSide(next: string[]): void {
    side = next;
    saveSplit(id, next);
  }
  function moveCard(card: string, to: Zone): void {
    setSide(moveTo(sideIDs, card, to));
  }
  // Deck view (#5848 §5) swaps the pack for the picks laid out as a deck,
  // while the pick clock runs. It is this page's own and not remembered:
  // a reload opens on the pack, where the pick is.
  let deckView = $state(false);
  // The full stats overlay (#5848 §6): closed on every page load, never remembered.
  let statsOpen = $state(false);
  let statsButton = $state<HTMLButtonElement | null>(null);
  // The colour-pair panel is open or shut (#5848 §4); the room sizes its
  // column from it. It opens as the viewer left it.
  let pairsOpen = $state(loadArchetypesOpen());
  // The pick bar sticks to the foot of the window; on a phone the corner
  // buttons stay above it (#8884). 0 with no pack in hand.
  let barHeight = $state(0);
  // What the clock did for the viewer.
  let toast = $state("");
  let toastTimer: ReturnType<typeof setTimeout> | undefined;
  function say(message: string): void {
    toast = message;
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => (toast = ""), 6000);
  }
  onMount(() => () => clearTimeout(toastTimer));
  // Deck view is a part of picking: it ends when the picks do.
  $effect(() => {
    if (view && view.state !== "picking") {
      deckView = false;
      statsOpen = false;
    }
  });
  // The splits of drafts this browser no longer holds a seat in go.
  onMount(() => pruneSplits([...storedDraftIDs(), id]));
  // A draft that is over has no use for its split.
  $effect(() => {
    if (view?.state === "done" && view.phase && view.phase !== "building") forgetSplit(id);
  });

  const take = $derived(view ? takeOf(view) : 0);
  const barShown = $derived(
    !deckView && view?.state === "picking" && !view.random && !!view.pack?.length && take > 0,
  );
  // With the face-up cards ticked (#6102): more cards, or the whole pack.
  const pickTake = $derived(view ? takeWith(view, uses) : 0);
  const wholePack = $derived(
    (view?.actions ?? []).some((a) => a.whole_pack && uses.includes(a.card)),
  );
  // The pack, the picks, the build and the pool fill a large screen,
  // gutters kept (#5921); the lobby's form and the notices stay at the
  // site's 1200px column.
  const roomWidth = $derived(view && view.state !== "lobby" ? "full" : "wide");
  const host = $derived(view ? isHost(view) : false);
  const hostName = $derived(view?.players.find((p) => p.host)?.name ?? "the host");
  const inviteLink = $derived(
    view && view.state === "lobby" && !view.solo && view.invite
      ? draftInviteURL(view.id, view.invite)
      : "",
  );
  const target = $derived(view ? passTarget(view) : undefined);
  const live = $derived(status === "connected");

  function onView(next: DraftView): void {
    const prev = view;
    view = next;
    frameAt = performance.now();
    clock = frameAt;
    serverNote = "";
    // Say which cards the clock took, on the pack and in Deck view alike:
    // the pack they came from is gone from the screen (#8792).
    if (next.state === "picking") {
      const took = autoPickToast(newPicksForViewer(prev, next));
      if (took) say(took);
    }
    // A frame that leaves the same pack in hand is someone else's news
    // (a seat picked, a socket came or went): a pick of ours that is on
    // its way, or was just refused, still stands.
    const samePack =
      prev !== null &&
      next.state === "picking" &&
      (next.pack?.length ?? 0) > 0 &&
      prev.round === next.round &&
      prev.pick === next.pick;
    if (samePack) {
      // Back on a new socket with the pack still in hand: what is chosen on
      // this page stands, also when that is nothing.
      if (resend) select(chosen);
    } else {
      // A card chosen for the Sideboard goes there when the clock takes it.
      const landed = chosenAside.filter((cid) => next.picked_for?.includes(cid));
      if (landed.length > 0) setSide([...new Set([...side, ...landed])]);
      // The server's copy, which a reload finds again.
      chosen = next.selected ?? [];
      chosenAside = [];
      pendingPick = null;
      pickError = "";
      uses = [];
      addPack = false;
      guess = "";
    }
    resend = false;
    // A deck that landed, or a build that ended, is no longer on its way.
    if (pendingDeck !== null && (next.phase !== "building" || next.build?.submitted)) {
      pendingDeck = null;
      deckError = "";
    }
    // After the picks the news is the build's and the rounds'.
    const said = next.phase ? roundsAnnouncement(prev, next) : viewAnnouncement(prev, next);
    if (said) announce = said;
    // The pick landed: the pack and its buttons are gone, so focus goes
    // to the line that says what happens next instead of to nowhere.
    if (prev?.pack && !next.pack && next.state === "picking") {
      void tick().then(() => waitingEl?.focus());
    }
    // The build is over: the rounds take its place, and what to do next is
    // at the top of the page, which may be scrolled deep into the deck.
    if (prev?.phase === "building" && next.phase === "rounds") {
      void tick().then(() => window.scrollTo({ top: 0 }));
    }
  }

  function onStatus(next: DraftSocketStatus, reason: string): void {
    status = next;
    if (next === "connected") {
      resend = true;
    } else {
      pendingPick = null;
      pendingDeck = null;
    }
    if (next === "gone") {
      forgetDraftSeat(id);
      if (reason === DRAFT_RESTARTED) ending = "restarted";
      // What was drafted stays on the page of someone who has a pool.
      else if (view?.state === "done") ending = "unknown";
      else ongone();
    } else if (next === "closed") {
      forgetDraftSeat(id);
      // Leaving from this page closes its socket too, just before the
      // page moves on: that is no news.
      if (!leaving) ending = draftEndingOf(reason);
    }
  }

  // A card dragged to the Sideboard is queued there before the server has
  // taken the pick. If the pick is refused the card is still in the pack,
  // so it must not carry the queue into a later pick: drop every queued
  // id that is still in the pack.
  function dropQueuedAside(): void {
    const inPack = new Set((view?.pack ?? []).map((c) => c.id));
    if (!side.some((sid) => inPack.has(sid))) return;
    setSide(side.filter((sid) => !inPack.has(sid)));
  }

  function onError(err: DraftError): void {
    if (err.code === SERVER_FULL_CODE) {
      serverNote =
        err.message || "The server is full right now. Please try again in a few minutes.";
      return;
    }
    if (err.code === DRAFT_DECK_REFUSED || (pendingDeck !== null && err.id === pendingDeck)) {
      pendingDeck = null;
      deckError = err.message || "That deck was refused. Check it and submit again.";
      return;
    }
    pendingPick = null;
    dropQueuedAside();
    pickError = err.message || "That pick was refused. Choose again.";
  }

  onMount(() => {
    const s = new DraftSocket({
      url: draftSocketURL(id, token),
      onView,
      onStatus,
      onError,
      // A browser cannot read a refused upgrade, so a failed dial asks
      // over HTTP whether the draft and the seat are still there.
      check: async () => {
        try {
          await previewDraft(id, { token });
          return "here";
        } catch (err) {
          if (err instanceof DraftApiError && err.code === DRAFT_LOST_IN_RESTART_CODE) {
            return DRAFT_RESTARTED;
          }
          return isDraftGone(err) ? "gone" : "unknown";
        }
      },
    });
    sock = s;
    s.connect();
    return () => s.disconnect();
  });

  // The countdown's tick, only while a timer is running.
  $effect(() => {
    const ticking =
      view?.state === "picking" ? !!view.deadline : building && !!view?.build?.deadline;
    if (!ticking) return;
    const t = setInterval(() => (clock = performance.now()), 250);
    return () => clearInterval(t);
  });

  // The timer speaks twice, at 30 and 10 seconds, and only to someone
  // who still has a card to take.
  let lastSeconds: number | null = null;
  $effect(() => {
    const s = seconds;
    const said = take > 0 ? timerAnnouncement(lastSeconds, s) : "";
    lastSeconds = s;
    if (said) announce = said;
  });

  function select(cards: string[]): void {
    if (view) sock?.select(view.round ?? 0, view.pick ?? 0, cards);
  }

  function pick(cards: string[], random = false): void {
    pickError = "";
    const usable = new Set((view?.actions ?? []).map((a) => a.card));
    const sent =
      sock?.pick(
        cards,
        uses.filter((u) => usable.has(u)),
        { add_pack: addPack && !!view?.add_pack, random, guess: view?.guess ? guess : "" },
      ) ?? null;
    if (!sent) {
      pickError = "Not connected. Pick again once the connection is back.";
      return;
    }
    pendingPick = sent;
  }

  function submitDeck(main: string[], basics: Record<string, number>): void {
    deckError = "";
    const sent = sock?.deck(main, basics) ?? null;
    if (!sent) {
      deckError = "Not connected. Submit again once the connection is back.";
      return;
    }
    pendingDeck = sent;
  }

  // Sits the viewer at their match's table and goes there. The server
  // sets the table seat's session as the cookie the game page reads;
  // the draft seat token stays in this browser, so the way back is this
  // page.
  async function playMatch(): Promise<void> {
    if (busy) return;
    busy = true;
    actionError = "";
    try {
      const seat = await seatDraftMatch(id, token);
      if (!seat.gameID) throw new Error("no table");
      rememberDraftMatch(seat.gameID, id);
      setSession(seat);
      sock?.disconnect();
      navigate(`#/games/${seat.gameID}`);
    } catch (err) {
      actionError = draftErrorMessage(
        err,
        "Couldn’t take your seat at the match. Try again in a moment.",
      );
      busy = false;
    }
  }

  async function start(): Promise<void> {
    if (busy) return;
    busy = true;
    actionError = "";
    try {
      const next = await startDraft(id, token);
      // The socket's frame may have landed first; `seq` only rises.
      if (!view || next.seq >= view.seq) onView(next);
    } catch (err) {
      actionError = draftErrorMessage(err, "Couldn’t start the draft. Try again in a moment.");
    } finally {
      busy = false;
    }
  }

  async function leave(): Promise<void> {
    if (busy) return;
    busy = true;
    leaving = true;
    actionError = "";
    try {
      await leaveDraft(id, token);
    } catch (err) {
      // A seat that is already gone has left, and so has one whose socket
      // the server closed meanwhile: carry on out.
      if (!isDraftGone(err) && status !== "closed") {
        leaving = false;
        actionError = draftErrorMessage(err, "Couldn’t leave the draft. Try again in a moment.");
        busy = false;
        return;
      }
    }
    sock?.disconnect();
    forgetDraftSeat(id);
    navigate(DRAFT_NEW_HASH);
  }

  function askLeave(): void {
    // In the lobby leaving only frees the seat, and a finished draft
    // has nothing left to lose. In between a bot takes the seat for the
    // rest of the draft, so that asks first.
    if (view?.state === "picking" || (view?.state === "done" && view.phase !== "finished")) {
      confirmLeave = true;
    } else void leave();
  }

  async function copyInvite(): Promise<void> {
    copyFailed = false;
    try {
      await navigator.clipboard.writeText(inviteLink);
      copied = true;
      setTimeout(() => (copied = false), 2000);
    } catch {
      // No clipboard here: select the link so it can be copied by hand.
      copyFailed = true;
      inviteEl?.focus();
      inviteEl?.select();
    }
  }
</script>

{#snippet reasons(card: DraftCard)}
  <DraftReasons {card} setAvg={view?.set_avg_win_rate} />
{/snippet}

{#snippet timer()}
  {#if seconds !== null}
    <span
      class="timer"
      class:urgent={isUrgent(seconds)}
      role="timer"
      aria-label={building ? L.draftBuildTimer : L.draftTimer}
      data-seconds={seconds}
    >
      {#if isUrgent(seconds)}<Icon name="warn" size={14} />{/if}
      <span class="t-num">{clockText(seconds)}</span>
      <span class="t-word"
        >{!isUrgent(seconds) ? "left" : building ? "left, submit now" : "left, pick now"}</span
      >
    </span>
  {/if}
{/snippet}

{#snippet meta()}
  {#if view}
    <div class="chips">
      <span class="chip">{view.set_name ?? view.set.toUpperCase()}</span>
      {#if boosterName(view.booster)}<span class="chip">{boosterName(view.booster)}</span>{/if}
      {#if view.cube}<span class="chip">cube</span>{/if}
      <span class="chip">{pickModeName(view.mode)}</span>
      <span class="chip">{view.seats} seats</span>
      {#if view.state === "done"}<span class="chip">{matchLengthName(view.best_of)}</span>{/if}
      {#if view.solo}<span class="chip">solo, against bots</span>{/if}
      {#if !closed}
        {#if live}
          <span class="tag tag-connected">live</span>
        {:else}
          <span class="tag tag-connecting">reconnecting</span>
        {/if}
      {/if}
    </div>
  {/if}
{/snippet}

{#snippet actions()}
  {#if view && !closed}
    <button type="button" class="btn ghost" disabled={busy} onclick={askLeave}>
      {L.draftLeave}
    </button>
  {/if}
{/snippet}

<Page
  eyebrow="Draft"
  title={ending && view?.state !== "done" ? draftEndingTitle(ending) : (view?.name ?? "Draft")}
  {meta}
  {actions}
  width={roomWidth}
>
  <!-- Said once per change, never per second (DESIGN.md §8). -->
  <p class="sr-only" aria-live="polite" data-testid="draft-announce">{ending ? "" : announce}</p>

  <!-- The pick clock as a fuse (#5848 §7): only while a pick is being made,
       pinned under the site header as the page scrolls. The text clock
       stays beside the pack, and in Deck view in its note. -->
  {#if view?.state === "picking" && seconds !== null}
    <DraftFuse clock={view} {frameAt} totalSeconds={view.pick_seconds ?? 60} />
  {/if}

  <div class="stack">
    {#if serverNote}
      <p class="notice warn" role="status">
        <Icon name="warn" size={14} />
        <span>{serverNote}</span>
      </p>
    {/if}

    {#if ending && view?.state !== "done"}
      <div class="card" data-testid="draft-ended">
        <p class="help" role="status">{draftEndingText(ending, view?.name)}</p>
        <a class="link-arrow" href={DRAFT_NEW_HASH}>{L.draftNewDraft}</a>
      </div>
    {:else if !view}
      <p class="help" role="status">
        {status === "reconnecting" ? "Connection lost. Reconnecting…" : "Connecting to the draft…"}
      </p>
    {:else}
      {#if ending}
        <p class="notice warn" role="status" data-testid="draft-ended">
          <Icon name="warn" size={14} />
          <span>{draftEndingText(ending, view?.name)}</span>
        </p>
      {:else if !live && status !== "closed"}
        <p class="notice warn" role="status" data-testid="draft-reconnecting">
          <Icon name="warn" size={14} />
          <span>
            Connection lost. Reconnecting… Your seat and your picks last only as long as the draft
            does, and a server restart ends it.
            {#if view.state === "picking"}
              While the draft runs without you, a card is picked for you after 10 seconds.
            {/if}
          </span>
        </p>
      {/if}

      {#if confirmLeave && !closed}
        <div class="card ask" role="group" aria-label="leave this draft?">
          <p class="help strong">Leave this draft?</p>
          <p class="help">
            {#if view.state === "done"}
              A bot takes your seat and plays on with your deck, and you can’t come back to it. If
              you are in the middle of a match, you concede it.
            {:else}
              A bot takes your seat for the rest of the draft, and you can’t come back to it.
            {/if}
          </p>
          <div class="frow">
            <button type="button" class="btn" disabled={busy} onclick={() => void leave()}>
              {L.draftLeaveConfirm}
            </button>
            <button
              type="button"
              class="btn ghost"
              disabled={busy}
              onclick={() => (confirmLeave = false)}
            >
              {L.draftStay}
            </button>
          </div>
        </div>
      {/if}

      {#if actionError}
        <p class="notice err" role="alert">
          <Icon name="x" size={14} />
          <span>{actionError}</span>
        </p>
      {/if}

      {#if view.state !== "lobby"}
        <DraftRatingsBar cards={ratedCards} />
      {/if}

      {#if view.state === "lobby"}
        <div class="cols">
          <section class="card" aria-labelledby="draft-seats-h">
            <h2 id="draft-seats-h">
              Seats <span class="n">{view.players.length}/{view.seats}</span>
            </h2>
            <DraftSeats {view} />
            <p class="help foot">
              Every seat nobody takes is filled by a bot when the draft starts.
            </p>
          </section>

          <section class="card side" aria-labelledby="draft-start-h">
            <h2 id="draft-start-h">{host ? "Ready when you are" : "Waiting to start"}</h2>
            {#if inviteLink}
              <div class="invite">
                <p class="help">Send this link to the people you want at the draft.</p>
                <div class="invite-row">
                  <input
                    type="text"
                    readonly
                    value={inviteLink}
                    aria-label={L.draftInviteLink}
                    bind:this={inviteEl}
                    onfocus={(e) => e.currentTarget.select()}
                  />
                  <button type="button" class="btn" onclick={() => void copyInvite()}>
                    <Icon name="link" size={14} />
                    {L.draftCopyInvite}
                  </button>
                </div>
                <p class="help" role="status">
                  {#if copied}Copied.{:else if copyFailed}Couldn’t reach the clipboard. The link is
                    selected: copy it from the field.{/if}
                </p>
              </div>
            {:else if view.solo}
              <p class="help">
                This is a solo draft: every other seat is a bot. Sign in to draft with people.
              </p>
            {/if}

            {#if host}
              <p class="help">
                {view.mode === "pick_two"
                  ? "Three packs each, two cards from every pack."
                  : "Three packs each, one card from every pack."}
                Each pick has {view.pick_seconds ?? 60} seconds. Then everyone builds a 40-card deck and
                plays three rounds, {matchLengthName(view.best_of).toLowerCase()}.
              </p>
              <div class="frow">
                <button
                  type="button"
                  class="btn primary"
                  disabled={busy || !live}
                  onclick={() => void start()}
                >
                  {busy ? "Starting…" : L.draftStart}
                </button>
              </div>
            {:else}
              <p class="help">{hostName} starts the draft. This page moves on by itself.</p>
            {/if}
            {#if view.cube}
              <p class="approx" data-testid="packs-cube">
                The packs are cut from {view.set_name ?? "the host’s cube"}, a list of cards the
                host saved: it is shuffled and dealt, with no rarity slots, and no card is dealt
                twice.
              </p>
            {:else}
              <p class="approx" data-testid="packs-approximate">{PACKS_ARE_APPROXIMATIONS}</p>
            {/if}
          </section>
        </div>
      {:else}
        <!-- Pick, build and the rounds share one frame: on a wide screen the
             set's colour pairs (#5703) take a column on the left and the
             stage the rest; on a narrow one the pairs come last. -->
        <div
          class="roomgrid"
          style:--lift="{barShown ? barHeight : 0}px"
          class:withpairs={pairsSet !== ""}
          class:pairs-closed={!pairsOpen}
          class:corner={view.state === "picking"}
        >
          <div class="stage">
            {#if view.state === "picking" && deckView}
              <!-- Deck view (#5848 §5): the picks so far as a deck. -->
              <DraftBuild
                {view}
                {live}
                pending={false}
                error=""
                onsubmit={submitDeck}
                side={sideIDs}
                onside={setSide}
                {timer}
                peek
              />
            {:else if view.state === "picking"}
              <!-- The pack, and the picks beside it when there is room (#5699). -->
              <div class="pickgrid">
                <section class="packarea" aria-labelledby="draft-pick-h">
                  <h2 class="progress" id="draft-pick-h" data-testid="draft-progress">
                    {progressLine(view)}{#if target}{" "}<span class="to">to {target.name}</span
                      >{/if}
                  </h2>

                  {#if pickError}
                    <p class="notice err" role="alert">
                      <Icon name="x" size={14} />
                      <span>{pickError}</span>
                    </p>
                  {/if}

                  {#if view.guess && view.pack && take > 0}
                    <label class="action guess">
                      <span>{L.draftGuess}:</span>
                      <select bind:value={guess}>
                        <option value="">(the rarest card left)</option>
                        {#each view.pack as c (c.id)}
                          <option value={c.id}>{c.name}</option>
                        {/each}
                      </select>
                    </label>
                  {/if}
                  {#each view.look_actions ?? [] as a (a.card)}
                    <section class="card prompt" data-testid="draft-look">
                      <p class="help"><strong>{a.name}</strong>: {a.text}</p>
                      {#if a.name === "Whispergear Sneak"}
                        <select bind:value={lookPack[a.card]}>
                          {#each view.pack_targets ?? [] as pt (pt.id)}
                            <option value={pt.id}>{pt.label}</option>
                          {/each}
                        </select>
                      {:else}
                        <select bind:value={lookSeat[a.card]}>
                          {#each view.players as p (p.seat)}
                            <option value={p.seat}>{p.name}</option>
                          {/each}
                        </select>
                      {/if}
                      <button
                        type="button"
                        class="btn"
                        disabled={!live}
                        onclick={() =>
                          sock?.look(
                            a.card,
                            a.name === "Whispergear Sneak"
                              ? { pack: lookPack[a.card] ?? view?.pack_targets?.[0]?.id }
                              : { seat: lookSeat[a.card] ?? 0 },
                          )}>{L.draftLook}</button
                      >
                    </section>
                  {/each}
                  {#if view.seen?.length}
                    <section class="card prompt" data-testid="draft-seen">
                      <h3>{L.draftSeen}</h3>
                      <ul class="help">
                        {#each view.seen as s, i (i)}
                          <li>
                            {s.why}: {#if s.card}{s.card.name}{:else}{(s.cards ?? [])
                                .map((c) => c.name)
                                .join(", ")}{/if}
                          </li>
                        {/each}
                      </ul>
                    </section>
                  {/if}
                  {#each view.prompts ?? [] as pr (pr.id)}
                    <section class="card prompt" data-testid="draft-color-prompt">
                      <h3>{L.draftColorPrompt}</h3>
                      <p class="help">
                        For {pr.card}, drafted by {view.players.find((p) => p.seat === pr.for)
                          ?.name ?? `seat ${pr.for + 1}`}{#if pr.chosen?.length}; chosen so far: {pr.chosen.join(
                            " ",
                          )}{/if}.
                      </p>
                      <div class="colors">
                        {#each pr.options as col (col)}
                          <button
                            type="button"
                            class="btn"
                            disabled={!live}
                            onclick={() => sock?.chooseColor(pr.id, col)}>{colorWord(col)}</button
                          >
                        {/each}
                      </div>
                    </section>
                  {/each}
                  {#if view.looking?.length}
                    <section class="card looking" data-testid="draft-looking">
                      <h3>{L.draftLooking}</h3>
                      <p class="help">{view.looking.map((c) => c.name).join(", ")}</p>
                    </section>
                  {/if}
                  {#if view.add_pack && (take > 0 || view.random)}
                    <label class="action addpack">
                      <input type="checkbox" bind:checked={addPack} />
                      <span>{L.draftAddPack}</span>
                    </label>
                  {/if}
                  {#if view.random && (view.take ?? 0) > 0}
                    <div class="card random" data-testid="draft-random">
                      <p class="help">
                        You must draft at random from a pack of {view.pack_size ?? 0} cards.
                      </p>
                      <button
                        type="button"
                        class="btn primary"
                        disabled={pendingPick !== null || !live}
                        onclick={() => pick([], true)}>{L.draftRandomPick}</button
                      >
                      {@render timer()}
                    </div>
                  {/if}
                  {#if view.pack && view.pack.length > 0 && take > 0 && view.actions?.length}
                    <fieldset class="card actions" data-testid="draft-actions">
                      <legend>{L.draftPickActions}</legend>
                      {#each view.actions as a (a.card)}
                        <label class="action">
                          <input
                            type="checkbox"
                            checked={uses.includes(a.card)}
                            onchange={(e) =>
                              (uses = e.currentTarget.checked
                                ? [...uses, a.card]
                                : uses.filter((u) => u !== a.card))}
                          />
                          <span><strong>{a.name}</strong>: {a.text}</span>
                        </label>
                      {/each}
                    </fieldset>
                  {/if}
                  {#if wholePack && view.pack && take > 0}
                    <button
                      type="button"
                      class="btn primary wholepack"
                      disabled={pendingPick !== null || !live}
                      onclick={() => pick((view?.pack ?? []).map((c) => c.id))}
                      >{L.draftWholePack}</button
                    >
                  {/if}
                  {#if view.random && (view.take ?? 0) > 0}
                    <!-- The pick is the random button above. -->
                  {:else if view.pack && view.pack.length > 0 && take > 0}
                    <DraftPack
                      pack={view.pack}
                      take={pickTake}
                      busy={pendingPick !== null || !live}
                      blocked={!live
                        ? "Reconnecting…"
                        : pendingPick !== null
                          ? "Sending your pick…"
                          : ""}
                      bind:selected={chosen}
                      bind:aside={chosenAside}
                      onselect={select}
                      bind:barHeight
                      onpick={pick}
                      onaside={(ids) => setSide([...new Set([...side, ...ids])])}
                      {timer}
                      previewExtra={reasons}
                    />
                  {:else}
                    <div class="card waiting" data-testid="draft-waiting">
                      <h3 tabindex="-1" bind:this={waitingEl}>{L.draftWaiting}</h3>
                      <p class="help">{waitingLine(view)}</p>
                      {@render timer()}
                    </div>
                  {/if}
                </section>

                <aside class="picksarea" aria-labelledby="draft-picks-h" use:stickColumn>
                  <h2 id="draft-picks-h">
                    {L.draftYourPicks} <span class="n">{picks.length}</span>
                  </h2>
                  <DraftSplit
                    cards={picks}
                    side={sideIDs}
                    onmove={moveCard}
                    ids={{ main: "draft-picks-main", side: "draft-picks-side" }}
                    emptyMain="No picks yet."
                    emptySide="Drag a card here, or click it, to set it aside."
                    previewExtra={reasons}
                  />
                </aside>

                <div class="statsarea">
                  <DraftStatsStrip main={mainPicks} />
                </div>

                <section class="card side seatsarea" aria-labelledby="draft-seats-h">
                  <h2 id="draft-seats-h">Seats</h2>
                  <DraftSeats {view} />
                </section>
              </div>
            {:else if building}
              {#if view.trade && !closed}
                {@const tr = view.trade}
                <section class="card prompt" data-testid="draft-trade">
                  <h3>{L.draftTrade}</h3>
                  <p class="help">
                    {view.players.find((p) => p.seat === tr.broker)?.name ?? "A seat"}
                    {tr.stage === "reveal"
                      ? "may reveal a card of their pool."
                      : tr.stage === "offers"
                        ? `revealed ${tr.revealed?.name ?? "a card"}; each other player may offer one card for it.`
                        : "is choosing an offer."}
                  </p>
                  {#each tr.offers ?? [] as o (o.seat)}
                    <p class="help">
                      {view.players.find((p) => p.seat === o.seat)?.name}: {o.card.name}
                      {#if tr.act && tr.stage === "accept"}
                        <button
                          type="button"
                          class="btn"
                          onclick={() => sock?.trade(tr.id, { seat: o.seat })}
                          >{L.draftTradeAccept}</button
                        >
                      {/if}
                    </p>
                  {/each}
                  {#if tr.act && tr.stage !== "accept"}
                    <select bind:value={tradeCard}>
                      {#each view.pool ?? [] as c (c.id)}
                        <option value={c.id}>{c.name}</option>
                      {/each}
                    </select>
                    <button
                      type="button"
                      class="btn"
                      disabled={!tradeCard}
                      onclick={() => sock?.trade(tr.id, { card: tradeCard })}
                      >{tr.stage === "reveal" ? L.draftTradeReveal : L.draftTradeOffer}</button
                    >
                  {/if}
                  {#if tr.act}
                    <button
                      type="button"
                      class="btn"
                      onclick={() => sock?.trade(tr.id, { decline: true })}
                      >{L.draftTradeDecline}</button
                    >
                  {/if}
                </section>
              {/if}
              <DraftBuild
                {view}
                {live}
                {closed}
                pending={pendingDeck !== null}
                error={deckError}
                onsubmit={submitDeck}
                side={sideIDs}
                onside={setSide}
                {timer}
              />
            {:else}
              <DraftRounds
                {view}
                {live}
                {busy}
                error=""
                {closed}
                {kept}
                onplay={() => void playMatch()}
              />

              <section aria-labelledby="draft-pool-h">
                <h2 id="draft-pool-h">
                  {L.draftYourPool} <span class="n">{(view.pool ?? view.picks ?? []).length}</span>
                </h2>
                <DraftPool cards={view.pool ?? view.picks ?? []} images />
              </section>
            {/if}
          </div>

          <!-- After the stage in the page, so the pick comes first by
               keyboard; the grid puts it on the left on a wide screen. -->
          {#if pairsSet}
            <aside class="pairs-aside" data-testid="draft-pairs" use:stickColumn>
              <DraftArchetypesPanel
                set={pairsSet}
                setName={view.set_name}
                bind:open={pairsOpen}
                main={picks.filter((c) => !sideIDs.includes(c.id))}
              />
            </aside>
          {/if}
        </div>
      {/if}
    {/if}
  </div>

  {#if view?.state === "picking" && !closed}
    <DraftCornerButtons
      picks={picks.length}
      {deckView}
      ondeck={() => (deckView = !deckView)}
      lift={barShown ? barHeight : 0}
    >
      <button
        type="button"
        class="fab alt"
        bind:this={statsButton}
        aria-keyshortcuts="S"
        aria-pressed={statsOpen}
        data-testid="draft-stats-button"
        onclick={() => (statsOpen = !statsOpen)}
      >
        <Icon name="chart" size={14} />
        {L.draftFullStats}
        <kbd>S</kbd>
      </button>
    </DraftCornerButtons>
    <DraftStatsOverlay
      open={statsOpen}
      main={mainPicks}
      side={sidePicks}
      onopen={() => (statsOpen = true)}
      onclose={() => (statsOpen = false)}
      returnTo={statsButton}
      {timer}
    />
  {/if}

  {#if toast}
    <p class="toast" role="status" data-testid="draft-toast">{toast}</p>
  {/if}
</Page>

<style>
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
  .stack {
    display: flex;
    flex-direction: column;
    gap: 22px;
    min-width: 0;
  }
  /* The room's frame (#5703). Wide (1100px and up) with the set's colour
     pairs: pairs on the left, the stage (pack, stats and seats in the
     middle, picks on the right; or the build) taking the rest. Under
     1100px the pairs go below the stage, and under 820px the stage
     itself is one column (.pickgrid, DraftBuild). */
  .roomgrid {
    display: flex;
    flex-direction: column;
    gap: 22px;
    min-width: 0;
  }
  .stage {
    display: flex;
    flex-direction: column;
    gap: 22px;
    min-width: 0;
  }
  .pairs-aside {
    min-width: 0;
  }
  @media (min-width: 1100px) {
    .roomgrid.withpairs {
      display: grid;
      grid-template-columns: minmax(210px, 240px) minmax(0, 1fr);
      grid-template-areas: "pairs stage";
      align-items: start;
      /* Three columns share the page, so a pack card is a step narrower:
         three across at 1440px, two at 1100px. */
      --pack-tile: 170px;
    }
    .roomgrid.withpairs > .stage {
      grid-area: stage;
    }
    /* Collapsed, the panel is a 44px strip and the pack takes the rest
       (#5848 §4). */
    .roomgrid.withpairs.pairs-closed {
      grid-template-columns: 44px minmax(0, 1fr);
    }
    .roomgrid.withpairs > .pairs-aside {
      grid-area: pairs;
      /* One scroll bar (#5848 §8): the panel never scrolls on its own.
         A panel shorter than the window sticks under the site header and
         the fuse; a taller one scrolls with the page until its end shows,
         then sticks there. --stick is set from its height
         (lib/stickColumn.ts). */
      position: sticky;
      top: var(--stick, 72px);
    }
  }
  /* The corner buttons float over the foot of the page; this room is
     padded so its last row can scroll clear of them (#5848 §8). */
  .roomgrid.corner {
    padding-bottom: 96px;
  }
  @media (max-width: 819px) {
    .roomgrid.corner {
      padding-bottom: calc(96px + var(--lift));
    }
  }
  .cols {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(280px, 380px);
    gap: 22px;
    align-items: start;
  }
  @media (max-width: 819px) {
    .cols {
      grid-template-columns: minmax(0, 1fr);
    }
  }
  h2 {
    margin: 0 0 12px;
    font-family: var(--font-display);
    font-size: 19px;
    font-weight: 800;
    letter-spacing: -0.005em;
    text-transform: none;
    color: var(--fg);
  }
  h2 .n {
    margin-left: 6px;
    font-family: var(--font-mono);
    font-size: 13px;
    font-weight: 600;
    font-variant-numeric: tabular-nums;
    color: var(--fg-muted);
  }
  /* The pick's place in the draft: mono, as counts are. */
  h2.progress {
    font-family: var(--font-mono);
    font-size: 13px;
    font-weight: 700;
    letter-spacing: 0.04em;
    font-variant-numeric: tabular-nums;
    color: var(--fg);
  }
  .progress .to {
    color: var(--fg-muted);
  }
  h3 {
    margin: 0 0 6px;
    font-family: var(--font-display);
    font-size: 17px;
    font-weight: 700;
    color: var(--fg);
  }
  h3:focus-visible {
    outline: 2px solid var(--accent-strong);
    outline-offset: 4px;
    border-radius: var(--radius-sm);
  }
  .help {
    margin: 0;
    font-size: 0.875rem;
    line-height: 1.6;
    color: var(--fg-muted);
  }
  .help.strong {
    font-weight: 700;
    color: var(--fg);
  }
  .help.foot {
    margin-top: 12px;
  }
  .side {
    display: flex;
    flex-direction: column;
    gap: 14px;
  }
  .side h2 {
    margin-bottom: 0;
  }
  .approx {
    margin: 0;
    padding-top: 14px;
    border-top: 1px solid var(--border);
    font-size: 0.75rem;
    line-height: 1.6;
    color: var(--fg-muted);
  }
  .chips {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 6px 8px;
    margin-top: 12px;
  }
  .chip {
    display: inline-flex;
    align-items: center;
    padding: 3px 10px;
    border-radius: 999px;
    border: 1px solid var(--border-strong);
    font-family: var(--font-mono);
    font-size: 11px;
    font-weight: 600;
    letter-spacing: 0.04em;
    color: var(--fg-muted);
  }
  .frow {
    display: flex;
    flex-wrap: wrap;
    gap: 10px;
  }
  .invite {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }
  .invite-row {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }
  .invite-row input {
    flex: 1 1 18ch;
    min-width: 0;
    margin: 0;
    font-family: var(--font-mono);
    font-size: 12px;
  }
  .ask,
  .waiting {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: 10px;
  }
  /* The pick screen (#5699): the pack, with the picks to its right on a
     wide screen and below it on a narrow one. Named areas keep the
     reading order: pack, picks, stats, seats. */
  .pickgrid {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(260px, 340px);
    grid-template-areas:
      "pack picks"
      "stats picks"
      "seats picks";
    grid-template-rows: auto auto minmax(0, 1fr);
    gap: 22px;
    align-items: start;
  }
  .packarea {
    grid-area: pack;
    min-width: 0;
  }
  .statsarea {
    grid-area: stats;
    min-width: 0;
  }
  .seatsarea {
    grid-area: seats;
    min-width: 0;
  }
  .picksarea {
    grid-area: picks;
    min-width: 0;
    /* Stays beside the pack while it scrolls, and never scrolls on its
       own (#5848 §8): shorter than the window it sticks under the site
       header and the fuse; taller, it scrolls with the page until its end
       shows, then sticks there. --stick is set from its height
       (lib/stickColumn.ts). */
    position: sticky;
    top: var(--stick, 72px);
  }
  .picksarea h2 {
    margin: 0 0 12px;
  }
  @media (max-width: 819px) {
    .pickgrid {
      grid-template-columns: minmax(0, 1fr);
      grid-template-areas:
        "pack"
        "picks"
        "stats"
        "seats";
      grid-template-rows: none;
    }
    .picksarea {
      position: static;
    }
  }
  /* What the clock did for the viewer. Above the corner
     buttons, at the foot of the window. */
  .toast {
    position: fixed;
    right: 16px;
    bottom: 76px;
    z-index: 41;
    box-sizing: border-box;
    max-width: min(420px, calc(100vw - 32px));
    margin: 0;
    padding: 10px 14px;
    border-radius: var(--radius);
    border: 1px solid var(--border-strong);
    background: var(--surface-raised);
    box-shadow: 0 8px 22px rgba(0, 0, 0, 0.35);
    font-size: 0.875rem;
    line-height: 1.5;
    color: var(--fg);
  }
  /* On a phone the foot of the screen is the pick bar's: the notice goes
     under the site header, clear of the timer (#8792). */
  @media (max-width: 819px) {
    .toast {
      top: 80px;
      bottom: auto;
    }
  }
  .notice {
    display: flex;
    align-items: center;
    gap: 10px;
    margin: 0;
    padding: 10px 14px;
    border-radius: var(--radius);
    font-size: 0.8125rem;
    line-height: 1.5;
    color: var(--fg);
  }
  section > .notice {
    margin-bottom: 12px;
  }
  .notice.err {
    background: color-mix(in srgb, var(--danger) 8%, transparent);
    border: 1px solid color-mix(in srgb, var(--danger) 35%, transparent);
  }
  .notice.warn {
    background: var(--surface-sunken);
    border: 1px solid var(--border-strong);
  }

  /* The pick timer. Urgent in the last ten seconds: the danger ink, a
     heavier weight, a warning glyph and the words "pick now", so it is
     never colour alone. No motion. */
  .timer {
    display: inline-flex;
    align-items: baseline;
    gap: 6px;
    padding: 4px 10px;
    border-radius: var(--radius);
    border: 1px solid var(--border-strong);
    background: var(--surface-sunken);
    color: var(--fg);
  }
  .timer :global(svg) {
    align-self: center;
  }
  .t-num {
    font-family: var(--font-mono);
    font-size: 1.125rem;
    font-weight: 700;
    font-variant-numeric: tabular-nums;
  }
  .t-word {
    font-size: 0.75rem;
    color: var(--fg-muted);
  }
  .timer.urgent {
    border-color: var(--danger-line);
    background: var(--danger-soft);
    color: var(--danger);
  }
  .timer.urgent .t-word {
    font-weight: 700;
    color: var(--fg);
  }
  .actions {
    margin: 0 0 12px;
    padding: 10px 12px;
    border: 1px solid var(--border);
  }
  .actions legend {
    padding: 0 4px;
    font-size: 0.8125rem;
    font-weight: 600;
  }
  .looking,
  .random {
    margin: 0 0 12px;
  }
  .prompt {
    margin: 0 0 12px;
  }
  .colors {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }
  .wholepack {
    margin: 0 0 12px;
  }
  .action {
    display: flex;
    gap: 8px;
    align-items: baseline;
    font-size: 0.8125rem;
    line-height: 1.5;
  }
</style>
