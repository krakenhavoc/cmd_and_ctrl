<script lang="ts">
  import { onMount, untrack } from "svelte";
  import {
    discordAuthEnabled,
    joinGame,
    previewGame,
    spectateGame,
    type GamePreview,
    type SeatInfo,
  } from "../lib/api";
  import { navigate } from "../lib/router";
  import { LobbyApiError, session } from "../lib/session";
  import { lobbyErrorMessage, SERVER_FULL_MESSAGE } from "../lib/serverFull";
  import { canJoinByCode, signedInUserID } from "../lib/myGames";
  import { GUEST_RETURN_ADVICE, SIGNED_IN_RETURN_LINK } from "../lib/joinRecovery";
  import {
    ALREADY_SEATED,
    isAlreadySeated,
    lookUpSeat,
    seatSituation,
    type SeatLookup,
  } from "../lib/heldSeat";
  import { L } from "../lib/labels";
  import { exactPlayers } from "../lib/tablesPage";
  import { roleOfTableSeat, teamOfTableSeat } from "../lib/teams";
  import { loadGuestName, NAME_TAKEN_MESSAGE, rememberGuestName } from "../lib/guestName";
  import { seatColor } from "../lib/colors";
  import DeckPowerBadge from "../lib/components/DeckPowerBadge.svelte";
  import Icon from "../lib/components/Icon.svelte";
  import AgentChip from "../lib/components/AgentChip.svelte";
  import AskAdminLink from "../lib/components/AskAdminLink.svelte";
  import HeldSeatCard from "../lib/components/HeldSeatCard.svelte";
  import Page from "../lib/components/Page.svelte";

  const DEAD_INVITE_REASON =
    "The host may have replaced it, the table may be gone, or part of the link may be missing.";

  // Props carried from the route parser (lib/router.ts). The
  // `spectator` flag flips the page from a player join (claims a
  // seat, posts /join) to a spectator join (read-only watch, posts
  // /spectate). Both flows share this route so the invite-URL
  // distinction is purely the `?spectator=1` query param.
  interface Props {
    gameID: string;
    inviteToken: string;
    spectator: boolean;
    // The Discord callback bounced the browser back here because the
    // server is at its connection cap (ADR 0148, #3103). The page opens
    // with the one "server is full" sentence instead of a blank failure.
    serverFull?: boolean;
    // The same callback seats a visitor without an account as a guest, and
    // somebody at the table already has their Discord name (#8845).
    nameTaken?: boolean;
  }
  const { gameID, inviteToken, spectator, serverFull = false, nameTaken = false }: Props = $props();

  // A guest's last typed name, pre-filled (ADR 0110 §5 item 6, owner
  // answer 8). A signed-in person is never asked: their seat takes the
  // Discord name, so the field is not shown to them at all.
  let name = $state(loadGuestName());
  let busy = $state(false);
  // svelte-ignore state_referenced_locally
  let error = $state(serverFull ? SERVER_FULL_MESSAGE : nameTaken ? NAME_TAKEN_MESSAGE : "");

  // discordEnabled gates the "Sign in with Discord" button. Probed
  // once on mount from /auth/discord/config — a deploy without the
  // three CMDCTRL_DISCORD_* env vars hides the button so the user
  // isn't offered a flow that would 503. Spectator joins stay
  // manual-name-only for now; the Discord flow claims a seat and
  // spectators don't need one.
  let discordEnabled = $state(false);
  onMount(() => {
    void loadPreview();
    if (spectator) return; // not surfaced for spectator flow
    void discordAuthEnabled().then((on) => {
      discordEnabled = on;
    });
  });

  // The table behind the invite — name, state, who's seated — shown
  // before asking for anything. GET /games/{id}/preview?t=<invite>
  // accepts either invite; a bad one leaves the page on the bare
  // form with the server's reason.
  let preview = $state<GamePreview | null>(null);
  let previewError = $state("");
  let previewLoading = $state(false);
  // deadLink: the server looked and this link opens nothing: a rotated or
  // mistyped invite (401: this read needs no session, so it is about the
  // invite), or a table that is not there (404). Joining
  // would be refused the same way, so the page says so and offers no form
  // (#8861). Any other failure is not an answer about the link, and the
  // form stays.
  let deadLink = $state(false);
  async function loadPreview(): Promise<void> {
    if (!inviteToken) return;
    previewLoading = true;
    previewError = "";
    deadLink = false;
    try {
      preview = await previewGame(gameID, inviteToken);
    } catch (err) {
      preview = null;
      deadLink = err instanceof LobbyApiError && (err.status === 401 || err.status === 404);
      previewError =
        err instanceof LobbyApiError
          ? lobbyErrorMessage(err, "").replace(/^lobby: /, "")
          : "couldn't reach the server";
    } finally {
      previewLoading = false;
    }
  }

  // The seat this browser already holds (#8869, #8870; lib/heldSeat.ts).
  // Asked again whenever the session or the link changes; an answer about
  // an earlier one is dropped.
  let found = $state<SeatLookup | null>(null);
  let givenUp = $state(false);
  let asked = 0;
  async function findSeat(): Promise<void> {
    const n = ++asked;
    const answer = await lookUpSeat($session, gameID);
    if (n === asked) found = answer;
  }
  const seatKey = $derived(`${gameID} ${$session?.token ?? ""}`);
  $effect(() => {
    void seatKey;
    found = null;
    givenUp = false;
    void untrack(findSeat);
  });
  const situation = $derived(seatSituation($session, gameID, found));
  const seatedHere = $derived(situation.kind === "here" || situation.kind === "rejoin");

  // The server's refusal of a second seat: look again, since the page may
  // have been open since before the seat was taken. The same goes for a
  // table that filled up, started or closed since, or a link the host has
  // replaced: the page reads the table again, and where it then says why
  // nobody can join, the server's own words for it aren't needed.
  async function joinFailed(err: unknown): Promise<void> {
    if (!isAlreadySeated(err)) {
      if (err instanceof LobbyApiError && [401, 404, 409].includes(err.status)) {
        await loadPreview();
        if (deadLink || tableClosed || tableStarted || tableFull) return;
      }
      error = lobbyErrorMessage(err, "join failed");
      return;
    }
    await findSeat();
    if (!seatedHere) error = ALREADY_SEATED;
  }

  const seated = $derived(preview ? [...preview.game.players].sort((a, b) => a.seat - b.seat) : []);
  const maxSeats = $derived(preview?.max_seats ?? 4);
  const openSeats = $derived(Math.max(0, maxSeats - seated.length));
  // The open places, first to fill first. At a team table one can come
  // before a taken seat: the others keep theirs when a player is removed.
  const openPlaces = $derived(
    Array.from({ length: maxSeats }, (_, i) => i)
      .filter((i) => !seated.some((p) => p.seat === i))
      .slice(0, openSeats),
  );
  const places = $derived(
    [
      ...seated.map((p) => ({ seat: p.seat, p })),
      ...openPlaces.map((seat) => ({ seat, p: null })),
    ].sort((a, b) => a.seat - b.seat),
  );
  const tableFull = $derived(preview !== null && !spectator && openSeats === 0);
  const tableStarted = $derived(preview !== null && !spectator && preview.game.state !== "lobby");
  // An archived table refuses every way in (#5082).
  const tableClosed = $derived(Boolean(preview?.game.archived_at));
  // Whether the first open seat is this visitor's to take right now.
  const offersSeat = $derived(
    !spectator &&
      !tableStarted &&
      !tableClosed &&
      (situation.kind === "none" || givenUp) &&
      !seatedHere,
  );
  // #9355: an option that seats the table its own way, and the team each
  // seat is on. Joining takes the first open seat.
  const option = $derived(preview ? exactPlayers(preview.game) : null);
  const teamLine = (seat: number): string => {
    const team = preview ? teamOfTableSeat(preview.game, seat) : undefined;
    if (team === undefined || !preview) return "";
    return [L.teamName(team), roleOfTableSeat(preview.game, seat)].filter(Boolean).join(" · ");
  };
  const joinTeam = $derived.by(() => {
    if (!preview || !offersSeat || openSeats === 0) return "";
    const team = teamOfTableSeat(preview.game, openPlaces[0]);
    if (team === undefined) return "";
    const game = preview.game;
    const mates = seated.filter((p) => teamOfTableSeat(game, p.seat) === team).map(seatName);
    const withMates = mates.length > 0 ? ` with ${mates.join(" and ")}` : "";
    return `Joining now puts you on ${L.teamName(team)}${withMates}. The host can swap seats until the game starts.`;
  });
  const seatName = (p: SeatInfo): string => p.display_name || p.name;
  const initials = (p: SeatInfo): string => seatName(p).trim().slice(0, 1).toUpperCase() || "?";

  // discordHref is a plain link into /auth/discord/start rather
  // than a fetch — the server issues a 302 to Discord, which the
  // browser must follow at the top level (not inside an XHR) so
  // the user actually lands on the Discord consent screen.
  const discordHref = $derived(
    `/auth/discord/start?game=${encodeURIComponent(gameID)}&t=${encodeURIComponent(inviteToken)}`,
  );

  // A person already signed in with Discord joins as themselves: the
  // server takes the seat's name, avatar and user from the session and
  // ignores a typed name (ADR 0051 sub-PR 4), so the page does not ask
  // for one. Spectator invites too since ADR 0110 §1 item 2: a signed-in
  // spectator keeps their user and is labelled with their Discord name,
  // so a typed chat label would be ignored.
  const signedInAs = $derived.by(() => {
    const s = $session;
    if (!s || !canJoinByCode(s)) return null;
    return s.principal.name || "your Discord account";
  });

  // signedInReturning is who the tableStarted notice below points a
  // player at (#1475, ADR 0044 decision 4): a signed-in identity (or
  // a player session minted from one) can rejoin through My games in
  // one click, so it gets that link instead of the guest's "ask a
  // site admin" advice.
  const signedInReturning = $derived(signedInUserID($session) !== null);

  async function joinSignedIn(): Promise<void> {
    busy = true;
    error = "";
    try {
      if (spectator) {
        await spectateGame(gameID, inviteToken, "");
        navigate(`#/games/${gameID}`);
      } else {
        await joinGame(gameID, inviteToken, "");
        navigate("#/lobby");
      }
    } catch (err) {
      await joinFailed(err);
    } finally {
      busy = false;
    }
  }

  async function submit(e: SubmitEvent): Promise<void> {
    e.preventDefault();
    if (!name.trim()) return;
    busy = true;
    error = "";
    try {
      if (spectator) {
        await spectateGame(gameID, inviteToken, name.trim());
        rememberGuestName(name);
        // Spectators bypass the lobby (no deck to import, no seat
        // to manage) and land directly on the game route.
        navigate(`#/games/${gameID}`);
      } else {
        await joinGame(gameID, inviteToken, name.trim());
        rememberGuestName(name);
        // Player flow: lobby first so they can import a deck and
        // see other seats' status before entering the game route.
        navigate("#/lobby");
      }
    } catch (err) {
      await joinFailed(err);
    } finally {
      busy = false;
    }
  }
</script>

<Page eyebrow={spectator ? "You have a spectator link" : "You're invited to a table"} width="prose">
  {#snippet title()}
    {#if preview}
      <span class="table-name">{preview.game.name}</span>
      <span class="sr-only">— {spectator ? "spectate game" : "join game"}</span>
    {:else}
      {spectator ? "Spectate game" : "Join game"}
    {/if}
  {/snippet}
  {#snippet meta()}
    <div class="chips">
      {#if preview?.game.state === "active" && !tableClosed}
        <span class="chip live"><i class="dot"></i> in progress</span>
      {:else if preview?.game.state === "ended"}
        <span class="chip">ended</span>
      {:else if !deadLink && !tableClosed}
        <span class="chip">lobby</span>
      {/if}
      {#if option}
        <span class="chip">{option.option}</span>
      {/if}
      {#if spectator}
        <span class="chip ro"><Icon name="exile" size={11} /> read-only</span>
      {/if}
      {#if preview}
        <span class="meta">
          {seated.length} of {maxSeats} seats{preview.game.state === "lobby" && !tableClosed
            ? option
              ? ` · starts with ${option.players} players, when everyone's deck is in`
              : " · starts when everyone's deck is in"
            : ""}
        </span>
      {:else}
        <span class="meta">game <code>{gameID.slice(0, 8)}</code></span>
      {/if}
    </div>
  {/snippet}
  <div class="stack">
    {#if preview}
      <ul class="seats" aria-label="seats at this table">
        {#each places as { seat, p } (seat)}
          {#if p}
            <li class="seat">
              <span class="sav" style:border-color={seatColor(p.seat)}>
                <i style:background={seatColor(p.seat)}>{initials(p)}</i>
              </span>
              <div class="sinfo">
                <div class="sname">{seatName(p)}</div>
                {#if teamLine(p.seat)}<div class="steam">{teamLine(p.seat)}</div>{/if}
                {#if p.is_agent}<div class="sagent"><AgentChip seat={p} /></div>{/if}
                <div class="sstat">
                  {#if p.deck_uploaded}<DeckPowerBadge power={p.deck_power ?? 0} />
                    {p.deck_name || "deck ready"}{:else}deck pending{/if}
                </div>
              </div>
            </li>
          {:else}
            <li class="seat open" class:yours={offersSeat && seat === openPlaces[0]}>
              <span class="sav open"></span>
              <div class="sinfo">
                <div class="sname dim">Open seat</div>
                {#if teamLine(seat)}<div class="steam">
                    {teamLine(seat)}
                  </div>{/if}
                <div class="sstat you">
                  {offersSeat && seat === openPlaces[0] ? "This one's yours" : "—"}
                </div>
              </div>
            </li>
          {/if}
        {/each}
      </ul>
      {#if joinTeam}<p class="help">{joinTeam}</p>{/if}
    {/if}

    <div class="card">
      {#if situation.kind === "here" || situation.kind === "rejoin"}
        <HeldSeatCard {situation} action={spectator ? "watch" : "join"} />
      {:else if !inviteToken}
        <p class="notice err" role="alert">
          <Icon name="x" size={14} />
          <span>invite token missing from URL — ask your host to resend the link.</span>
        </p>
      {:else if deadLink}
        <p class="notice err" role="alert">
          <Icon name="x" size={14} />
          <span><strong>This link doesn't work.</strong> {DEAD_INVITE_REASON}</span>
        </p>
        <p class="help">Ask your host for a new one.</p>
      {:else if tableClosed}
        <p class="notice err" role="alert">
          <Icon name="x" size={14} />
          <span><strong>{L.gameClosed}</strong> Nobody can join it or watch it any more.</span>
        </p>
        <p class="help">Ask your host for a link to another table.</p>
      {:else if tableStarted}
        <!--
          #1475 (ADR 0044 decision 4): a table that has already
          started is unreachable through JoinWithIdentity whether or
          not it's also full (lobby.ErrGameStarted refuses either
          way), so this branch is checked ahead of tableFull and
          covers both. The player most likely to hit this is the one
          who cleared their storage or switched devices and reopened
          their OWN old invite link — #520 shipped two real ways back
          for them, and neither is "ask your host for a spectator
          link".
        -->
        <p class="notice err" role="alert">
          <Icon name="x" size={14} />
          <span
            ><strong>This table has already started.</strong> Seats can't be claimed once the game is
            underway.</span
          >
        </p>
        {#if signedInReturning}
          <p class="help">
            Already had a seat here? Head to
            <a href={SIGNED_IN_RETURN_LINK.href}>{SIGNED_IN_RETURN_LINK.label}</a> — rejoining is one
            click.
          </p>
        {:else}
          <p class="help">{GUEST_RETURN_ADVICE} <AskAdminLink /></p>
        {/if}
      {:else if tableFull}
        <p class="notice err" role="alert">
          <Icon name="x" size={14} />
          <span
            ><strong>This table is full.</strong> All {maxSeats} seats were claimed before you got here.</span
          >
        </p>
        <p class="help">
          If a seat frees up, this same link will let you in — check again in a bit. To watch
          instead, ask your host for a spectator link.
        </p>
        <div class="frow">
          <button type="button" class="lg" onclick={loadPreview} disabled={previewLoading}>
            <Icon name="untap" size={14} /> Check again
          </button>
        </div>
      {:else if situation.kind === "checking"}
        <p class="help" role="status">Checking for a seat you already hold…</p>
      {:else if situation.kind === "elsewhere" && !givenUp}
        <HeldSeatCard
          {situation}
          action={spectator ? "watch" : "join"}
          onGiveUp={() => (givenUp = true)}
        />
      {:else}
        {#if situation.kind === "elsewhere"}
          <p class="help">
            {spectator ? "Watching" : "Joining"} here gives up your seat at {situation.table ??
              "the other table"}. <a href={situation.href}>{L.backToSeat}</a>
          </p>
        {/if}
        {#if signedInAs}
          <button type="button" class="primary lg" disabled={busy} onclick={joinSignedIn}>
            {busy ? "…" : `${spectator ? "Watch" : "Join"} as ${signedInAs}`}
            <Icon name="chevronRight" size={14} />
          </button>
        {:else}
          {#if discordEnabled}
            <a class="primary discord-btn" href={discordHref}>
              Continue with Discord <Icon name="chevronRight" size={14} />
            </a>
            <p class="help centered">
              Your Discord name and avatar become your seat, and the bot can ping you when it's your
              turn.
            </p>
            <div class="divider" aria-hidden="true"><span>or</span></div>
          {/if}
          <form class="frow" onsubmit={submit}>
            <input
              type="text"
              placeholder={spectator ? "your name (chat label)" : "your name"}
              bind:value={name}
              required
            />
            <button
              type="submit"
              class="lg"
              class:primary={spectator || !discordEnabled}
              disabled={busy || !name.trim()}
            >
              {#if busy}
                …
              {:else if spectator}
                watch <Icon name="chevronRight" size={14} />
              {:else if discordEnabled}
                join with a name
              {:else}
                join <Icon name="chevronRight" size={14} />
              {/if}
            </button>
          </form>
        {/if}
        {#if spectator}
          <p class="help">
            You'll see the table from a non-seated viewpoint. Opponent hands and libraries stay
            hidden, the same way they do for any other player. You can't send actions.
          </p>
        {:else}
          <p class="help">
            Joining claims an open seat. You'll add your deck in the lobby — an Archidekt link or a
            pasted list is enough.
          </p>
        {/if}
      {/if}

      {#if previewError && !error && !deadLink}
        <p class="help dim">
          Couldn't load the table ({previewError}) — you can still try to join.
        </p>
      {/if}
      {#if error}
        <p class="error" role="alert">{error}</p>
        {#if /full/i.test(error)}
          <p class="help">
            If a seat frees up, this same link will let you in — check again in a bit. To watch
            instead, ask your host for a spectator link.
          </p>
        {/if}
      {/if}
    </div>
  </div>
</Page>

<style>
  .stack {
    display: flex;
    flex-direction: column;
    gap: 22px;
  }
  .card {
    width: min(600px, 100%);
    box-sizing: border-box;
    margin-top: 6px;
  }
  .table-name {
    overflow-wrap: anywhere;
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
  .seats {
    list-style: none;
    margin: 0;
    padding: 0;
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: 8px;
  }
  @media (max-width: 760px) {
    .seats {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }
  }
  .seat {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 8px 12px;
    border-radius: 10px;
    background: var(--surface);
    border: 1px solid var(--border);
    min-width: 0;
  }
  .seat.open {
    border: 1px dashed var(--border-strong);
    background: transparent;
  }
  .seat.open.yours {
    border-color: var(--accent-line);
    background: var(--accent-soft);
  }
  .sav {
    width: 32px;
    height: 32px;
    border-radius: 50%;
    border: 2px solid var(--border-strong);
    padding: 2px;
    box-sizing: border-box;
    background: var(--surface-raised);
    flex: 0 0 auto;
    overflow: hidden;
  }
  .sav i {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 100%;
    height: 100%;
    border-radius: 50%;
    font-style: normal;
    font-family: var(--font-display);
    font-weight: 800;
    font-size: 12px;
    color: #1c1503;
  }
  .sav.open {
    border: 2px dashed var(--border-strong);
    background: transparent;
  }
  .seat.open.yours .sav.open {
    border-color: color-mix(in srgb, var(--accent) 60%, transparent);
  }
  .sinfo {
    min-width: 0;
  }
  .sname {
    font-size: 12px;
    font-weight: 700;
    color: var(--fg);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .sagent {
    margin: 2px 0;
    min-width: 0;
  }
  .sname.dim {
    color: var(--fg-muted);
    font-weight: 500;
  }
  .seat.open.yours .sname.dim {
    color: var(--accent-strong);
    font-weight: 700;
  }
  .steam {
    font-size: 11px;
    color: var(--fg-muted);
  }
  .sstat {
    font-size: 10.5px;
    color: var(--fg-muted);
    line-height: 1.25;
    display: -webkit-box;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }
  .sstat.you {
    color: var(--fg-muted);
  }
  .seat.open.yours .sstat.you {
    color: var(--accent-strong);
  }
  .chip.live {
    color: var(--accent-strong);
    border-color: var(--accent-line);
    background: var(--accent-soft);
  }
  .dot {
    display: inline-block;
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: var(--accent);
  }
  .help.dim {
    color: var(--fg-muted);
  }
  .chips {
    display: flex;
    align-items: center;
    gap: 10px;
    margin-top: 12px;
  }
  .chip {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    height: 20px;
    padding: 0 8px;
    border-radius: 999px;
    border: 1px solid var(--border-strong);
    font-family: var(--font-mono);
    font-size: 10px;
    letter-spacing: 0.08em;
    text-transform: uppercase;
    color: var(--fg-muted);
    font-weight: 600;
  }
  .meta {
    font-family: var(--font-mono);
    font-size: 11px;
    color: var(--fg-muted);
    letter-spacing: 0.04em;
  }
  .meta code {
    color: var(--fg-muted);
  }
  .card {
    background: var(--surface);
    border: 1px solid var(--border-strong);
    border-radius: 16px;
    padding: 22px 24px 24px;
    display: flex;
    flex-direction: column;
    gap: 14px;
    box-shadow: var(--shadow-lg);
  }
  .discord-btn {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 6px;
    width: 100%;
    height: 40px;
    box-sizing: border-box;
    border-radius: var(--radius);
    background: var(--accent);
    border: 1px solid var(--accent-strong);
    color: var(--accent-fg);
    font-size: 13.5px;
    font-weight: 600;
    text-decoration: none;
  }
  .discord-btn:hover {
    background: var(--accent-strong);
    color: var(--accent-fg);
  }
  .divider {
    display: flex;
    align-items: center;
    gap: 10px;
    font-family: var(--font-mono);
    font-size: 10px;
    letter-spacing: 0.14em;
    text-transform: uppercase;
    color: var(--fg-muted);
  }
  .divider::before,
  .divider::after {
    content: "";
    flex: 1;
    height: 1px;
    background: var(--border);
  }
  .frow {
    display: flex;
    gap: 8px;
  }
  .frow input {
    flex: 1;
    min-width: 0;
    margin: 0;
    height: 40px;
    padding: 0 12px;
    box-sizing: border-box;
    font-size: 13.5px;
  }
  .lg {
    height: 40px;
    padding: 0 16px;
    font-size: 13.5px;
    flex: 0 0 auto;
  }
  .help {
    margin: 0;
    font-size: 12px;
    color: var(--fg-muted);
    line-height: 1.5;
  }
  .help.centered {
    text-align: center;
    margin-top: -4px;
  }
  .notice {
    margin: 0;
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 10px 14px;
    border-radius: 10px;
    font-size: 12.5px;
  }
  .notice.err {
    background: color-mix(in srgb, var(--danger) 8%, transparent);
    border: 1px solid color-mix(in srgb, var(--danger) 35%, transparent);
    color: var(--fg);
  }
  .error {
    margin: 0;
    color: var(--danger);
    font-size: 12.5px;
  }
</style>
