<script lang="ts">
  // Scheduled — #/scheduled/<id>, one scheduled table's page (ADR 0215
  // §3, §11; slice 3 of #3321). It is the Discord event's link, so it is
  // public by id: anyone sees the name, the host, the time in their own
  // zone (and the host's when it differs), the players and the counts.
  //
  // A signed-in person can Reserve a seat (or join the waitlist), Leave,
  // and, once the doors open, Take your seat with no invite token: the
  // hold is the credential. The host and the people on the list see the
  // names in order, seats then the waitlist; nobody else does. The host
  // can Remove a reservation and Cancel the table before the doors open.
  // A signed-out visitor gets one Sign in line, and the sign-in comes
  // back here.
  //
  // Before the doors open the host can also change the table (#8810).
  //
  // Slice 9: the host saves a seat for a friend while one is free, and
  // can take it back; the friend sees "saved you a seat" here and takes
  // or declines it.
  import { onMount, tick } from "svelte";
  import ChangePlan from "../lib/components/ChangePlan.svelte";
  import Page from "../lib/components/Page.svelte";
  import { claimScheduledSeat } from "../lib/api";
  import { rememberScheduledReturn } from "../lib/decksPage";
  import { fetchFriends, type FriendEntry } from "../lib/friends";
  import { L } from "../lib/labels";
  import { signedInUserID } from "../lib/myGames";
  import { navigate } from "../lib/router";
  import {
    cancelPlan,
    changePlan,
    clockText,
    discordEventLine,
    endSeries,
    repeatText,
    setRegular,
    discordSignInURL,
    fetchPlan,
    isOff,
    lengthText,
    personName,
    leavePlan,
    movedLine,
    planActions,
    removable,
    removeReservation,
    reservedText,
    reserveLabel,
    reserveSeat,
    saveSeatFor,
    scheduledHash,
    scheduledURL,
    scheduleErrorLine,
    seatsLine,
    startLine,
    stateText,
    statusText,
    takeBackSavedSeat,
    youLine,
    type Plan,
    type PlanChanges,
    type PlanPerson,
    type PlanSaved,
  } from "../lib/scheduled";
  import { LobbyApiError, session } from "../lib/session";
  import {
    dismissScheduledNudge,
    loadNotifications,
    notificationPrefs,
    setNotification,
    shouldNudgeScheduled,
  } from "../lib/notifications";
  import { settings } from "../lib/settings";

  interface Props {
    id: string;
  }
  const { id }: Props = $props();

  const isPerson = $derived(
    signedInUserID($session) !== null && $session?.principal.role !== "admin",
  );

  let plan = $state<Plan | null>(null);
  let loading = $state(true);
  let gone = $state(false);
  let error = $state("");
  let busy = $state(false);
  let note = $state<{ ok: boolean; text: string } | null>(null);
  let leaving = $state(false);
  let cancelling = $state(false);
  let removing = $state<PlanPerson | null>(null);
  let copied = $state(false);
  // ADR 0215 §9: after a reservation, a one-line offer of the Scheduled
  // games DM, once, where the server sends DMs at all.
  let offerDM = $state(false);
  // Slice 9: the host's friends, for Save a seat for a friend.
  let friends = $state<FriendEntry[] | null>(null);
  let saveFor = $state("");
  const saveChoices = $derived(
    (friends ?? []).filter((f) => !(plan?.saved ?? []).some((s) => s.user_id === f.user_id)),
  );
  $effect(() => {
    if (plan?.is_host && plan.status === "scheduled" && friends === null) {
      friends = [];
      void fetchFriends()
        .then((r) => (friends = r.friends))
        .catch(() => (friends = []));
    }
  });

  const can = $derived(plan ? planActions(plan, isPerson) : null);
  const seats = $derived(
    (plan?.list ?? []).filter(
      (r) => r.state === "seat" || r.state === "held" || r.state === "seated",
    ),
  );
  const waiting = $derived((plan?.list ?? []).filter((r) => r.state === "waiting"));
  const others = $derived(
    (plan?.list ?? []).filter((r) => r.state === "lapsed" || r.state === "removed"),
  );

  async function load(spinner = true): Promise<void> {
    if (spinner) loading = true;
    error = "";
    try {
      plan = await fetchPlan(id);
    } catch (err) {
      if (err instanceof LobbyApiError && err.status === 404) gone = true;
      else if (spinner || !plan) error = scheduleErrorLine(err);
    } finally {
      loading = false;
    }
  }

  // While the doors are about to open or a hold is running, the page
  // reads the plan again each minute, so Take your seat appears without
  // a reload. A plan days away is read again when you come back to the
  // tab: people reserve and leave while it is open (#8809).
  onMount(() => {
    void load();
    const t = setInterval(() => {
      if (!plan || busy) return;
      const soon = plan.doors_open_at - Date.now() < 30 * 60_000;
      if ((plan.status === "scheduled" && soon) || plan.status === "open") void load(false);
    }, 60_000);
    const back = () => {
      if (document.visibilityState === "visible" && plan && !isOff(plan) && !busy) void load(false);
    };
    document.addEventListener("visibilitychange", back);
    return () => {
      clearInterval(t);
      document.removeEventListener("visibilitychange", back);
    };
  });

  async function act(fn: () => Promise<Plan>, done: string | ((p: Plan) => string)): Promise<void> {
    if (busy) return;
    busy = true;
    note = null;
    try {
      const now = await fn();
      plan = now;
      note = { ok: true, text: typeof done === "string" ? done : done(now) };
    } catch (err) {
      note = { ok: false, text: scheduleErrorLine(err) };
      await load(false);
    } finally {
      busy = false;
      leaving = false;
      cancelling = false;
      removing = null;
    }
  }

  const doReserve = async () => {
    await act(() => reserveSeat(id), reservedText);
    if (note?.ok) {
      const prefs = await loadNotifications();
      offerDM = shouldNudgeScheduled(prefs, $settings.help.seen);
    }
  };
  async function turnOnDM(): Promise<void> {
    offerDM = false;
    dismissScheduledNudge();
    try {
      await setNotification("scheduled", true);
      note = { ok: true, text: "You'll get a Discord message when your seat changes." };
    } catch {
      note = { ok: false, text: "Couldn't turn it on. Try Settings, Notifications." };
    }
  }
  function declineDM(): void {
    offerDM = false;
    dismissScheduledNudge();
  }
  let endingSeries = $state(false);
  const doRegular = (on: boolean) =>
    act(
      () => setRegular(id, on),
      on
        ? "You're a regular: you're on every new one first, until you stop or miss two in a row."
        : "You're no longer a regular. Your place on this one is kept.",
    );
  async function doEndSeries(): Promise<void> {
    await act(() => endSeries(id), "Series ended. This one is cancelled.");
    endingSeries = false;
  }
  const doLeave = () =>
    act(() => leavePlan(id), "You've left. Your place went to the next person.");
  const doTakeSaved = () => act(() => reserveSeat(id), reservedText);
  const doDeclineSaved = () =>
    act(() => leavePlan(id), "Declined. The seat went to the next person.");
  async function doSave(): Promise<void> {
    const who = saveChoices.find((f) => f.user_id === saveFor);
    if (!who) return;
    await act(
      () => saveSeatFor(id, who.user_id),
      `Saved a seat for ${who.display_name}. They can take it from their friends list.`,
    );
    saveFor = "";
  }
  const doTakeBack = (s: PlanSaved) =>
    act(() => takeBackSavedSeat(id, s.user_id), `Took back ${s.display_name}'s seat.`);
  const doCancel = () =>
    act(
      () => cancelPlan(id),
      plan?.series
        ? "Cancelled. The next one in the series is on Tables."
        : "Cancelled. The people on the list can see it.",
    );
  let changing = $state(false);
  let changeBtn = $state<HTMLButtonElement | null>(null);
  function stopChanging(): void {
    changing = false;
    void tick().then(() => changeBtn?.focus());
  }
  async function doChange(changes: PlanChanges): Promise<void> {
    await act(() => changePlan(id, changes), "Changed. People on the list can see it here.");
    if (note?.ok) stopChanging();
  }
  const doRemove = (r: PlanPerson) =>
    act(
      () => removeReservation(id, r.discord_id ?? ""),
      `Removed ${r.display_name}. They can't reserve this table again.`,
    );

  async function doClaim(): Promise<void> {
    if (busy) return;
    busy = true;
    note = null;
    try {
      const s = await claimScheduledSeat(id);
      navigate(`#/games/${s.gameID ?? plan?.game_id ?? ""}`);
    } catch (err) {
      note = { ok: false, text: scheduleErrorLine(err) };
      busy = false;
      await load(false);
    }
  }

  async function copyLink(): Promise<void> {
    try {
      await navigator.clipboard.writeText(scheduledURL(id));
      copied = true;
      setTimeout(() => (copied = false), 2000);
    } catch {
      note = { ok: false, text: "Couldn’t copy. Copy the address from the browser’s bar." };
    }
  }

  function rowSub(r: PlanPerson): string {
    if (r.state === "held" && r.held_until) return `held until ${clockText(r.held_until)}`;
    return "";
  }
</script>

{#snippet person(r: PlanPerson, n: number)}
  <li class:you={r.you}>
    <span class="pos" aria-hidden="true">{n}</span>
    <span class="text">
      <span class="name">{personName(r)}{r.you ? " (you)" : ""}</span>
      {#if rowSub(r)}<span class="sub">{rowSub(r)}</span>{/if}
    </span>
    <span class="acts">
      {#if r.host}<span class="tag">Host</span>{/if}
      {#if r.source === "discord"}<span class="tag">{L.reservedInDiscord}</span>{/if}
      <span class="tag" class:on={r.state === "seated" || r.state === "held"}
        >{stateText(r.state)}</span
      >
      {#if plan?.is_host && removable(r) && removing?.discord_id !== r.discord_id}
        <button type="button" class="btn sm ghost" disabled={busy} onclick={() => (removing = r)}
          >{L.removeReservation}</button
        >
      {/if}
    </span>
    {#if removing && removing.discord_id === r.discord_id}
      <span class="confirm" role="group" aria-label="confirm">
        <span class="ask">Remove {personName(r)}? They can’t reserve this table again.</span>
        <span class="acts">
          <button
            type="button"
            class="btn sm danger"
            disabled={busy}
            onclick={() => void doRemove(r)}>{L.removeReservation}</button
          >
          <button
            type="button"
            class="btn sm ghost"
            disabled={busy}
            onclick={() => (removing = null)}>Keep</button
          >
        </span>
      </span>
    {/if}
  </li>
{/snippet}

<Page eyebrow="Scheduled table" title={plan?.name ?? "Scheduled table"} width="wide">
  {#snippet lede()}
    {#if plan}
      {startLine(plan)}
    {:else}
      A table booked for later.
    {/if}
  {/snippet}
  {#snippet meta()}
    {#if plan}
      <p class="meta">
        <span class="tag" class:on={plan.status === "open"}>{statusText(plan.status)}</span>
        <span>Hosted by {plan.host}</span>
        {#if plan.series}
          <span aria-hidden="true">·</span>
          <span>{repeatText(plan.series.every_weeks)}</span>
        {/if}
        <span aria-hidden="true">·</span>
        <span>{plan.players} players</span>
        <span aria-hidden="true">·</span>
        <span>about {lengthText(plan.length_minutes)}</span>
      </p>
    {/if}
  {/snippet}
  {#snippet actions()}
    {#if plan}
      <button type="button" class="btn ghost" onclick={() => void copyLink()}
        >{copied ? "Copied" : L.copyScheduledLink}</button
      >
    {/if}
  {/snippet}

  {#if loading}
    <p class="card note" role="status">Loading…</p>
  {:else if gone}
    <div class="card note" role="alert">
      <p>That scheduled table isn’t there. It may have ended a while ago, or been cancelled.</p>
      <a class="btn" href="#/lobby">Tables</a>
    </div>
  {:else if error}
    <div class="card note" role="alert">
      <p>{error}</p>
      <button type="button" class="btn sm" onclick={() => void load()}>Try again</button>
    </div>
  {:else if plan && can}
    {#if note}
      <p class="flash" class:bad={!note.ok} role={note.ok ? "status" : "alert"}>{note.text}</p>
    {/if}
    {#if offerDM && $notificationPrefs.available}
      <p class="flash" role="status">
        Get a Discord message when your seat changes?
        <button type="button" class="btn sm" onclick={() => void turnOnDM()}
          >{L.scheduledDMOn}</button
        >
        <button type="button" class="btn sm ghost" onclick={declineDM}>No thanks</button>
      </p>
    {/if}
    {#if movedLine(plan)}
      <p class="card note moved" role="status">{movedLine(plan)}</p>
    {/if}

    <div class="grid">
      <section class="card" aria-labelledby="sc-seat">
        <h2 id="sc-seat">Your seat</h2>
        {#if !isOff(plan)}<p class="counts">{seatsLine(plan)}</p>{/if}

        {#if plan.status === "cancelled"}
          <p class="line">The host cancelled this table.</p>
        {:else if plan.status === "missed"}
          <p class="line">This table couldn’t open, so it didn’t happen.</p>
        {:else if plan.status === "settled"}
          <p class="line">The seat holds are over. Free seats go by the table’s invite link.</p>
        {:else if plan.status === "open"}
          <p class="line">The doors are open. Seats are held until {clockText(plan.held_until)}.</p>
        {:else}
          <p class="line">
            Doors open at {clockText(plan.doors_open_at)}. Seats are held until {clockText(
              plan.held_until,
            )}, then go down the waitlist.
          </p>
        {/if}

        {#if isPerson && youLine(plan)}
          <p class="you-line">{youLine(plan)}</p>
        {/if}
        {#if plan.is_host && discordEventLine(plan.discord_event)}
          <p class="hint" data-testid="discord-event">{discordEventLine(plan.discord_event)}</p>
        {/if}

        {#if leaving}
          <p class="ask">Leave {plan.name}? Your place goes to the next person.</p>
          <div class="acts">
            <button
              type="button"
              class="btn sm danger"
              disabled={busy}
              onclick={() => void doLeave()}>{L.leaveScheduled}</button
            >
            <button
              type="button"
              class="btn sm ghost"
              disabled={busy}
              onclick={() => (leaving = false)}>Stay</button
            >
          </div>
        {:else}
          <div class="acts">
            {#if can.claim}
              <button
                type="button"
                class="btn primary"
                disabled={busy}
                onclick={() => void doClaim()}>{L.takeYourSeat}</button
              >
            {/if}
            {#if can.toTable}
              <a class="btn primary" href="#/lobby">{L.scheduledToTables}</a>
            {/if}
            {#if can.answerSaved}
              <button
                type="button"
                class="btn primary"
                disabled={busy}
                onclick={() => void doTakeSaved()}>{L.takeSavedSeat}</button
              >
              <button
                type="button"
                class="btn ghost"
                disabled={busy}
                onclick={() => void doDeclineSaved()}>{L.declineSavedSeat}</button
              >
            {/if}
            {#if can.reserve}
              <button
                type="button"
                class="btn primary"
                disabled={busy}
                onclick={() => void doReserve()}>{reserveLabel(plan)}</button
              >
            {/if}
            {#if can.leave}
              <button
                type="button"
                class="btn ghost"
                disabled={busy}
                onclick={() => (leaving = true)}>{L.leaveScheduled}</button
              >
            {/if}
            {#if plan.series && isPerson && !plan.is_host && (plan.status === "scheduled" || plan.status === "open")}
              {#if plan.series.regular}
                <button
                  type="button"
                  class="btn ghost"
                  disabled={busy}
                  onclick={() => void doRegular(false)}>{L.stopEveryWeek}</button
                >
              {:else}
                <button
                  type="button"
                  class="btn ghost"
                  disabled={busy}
                  onclick={() => void doRegular(true)}>{L.everyWeek}</button
                >
              {/if}
            {/if}
            {#if can.signIn}
              <a
                class="btn primary"
                href="#/login"
                onclick={() => rememberScheduledReturn(scheduledHash(id))}>{L.scheduledSignIn}</a
              >
            {/if}
          </div>
          {#if can.signIn}
            <p class="hint">
              Reserving needs a CMD & CTRL account. You come back here after signing in.
            </p>
          {/if}
          {#if can.signIn && plan.status === "open"}
            <p class="hint">
              Reserved with Interested in Discord?
              <a href={discordSignInURL(id)}>{L.takeSeatWithDiscord}</a>. Without an account you sit
              as a guest.
            </p>
          {/if}
        {/if}
      </section>

      {#if plan.list}
        <section class="card" aria-labelledby="sc-list">
          <h2 id="sc-list">
            Who’s coming <span class="count">{seats.length}/{plan.players}</span>
          </h2>
          <ol class="rows" aria-label={L.scheduledPeople}>
            {#each seats as r, i (r.discord_id ?? `${r.display_name}-${i}`)}
              {@render person(r, i + 1)}
            {/each}
          </ol>
          {#if waiting.length > 0}
            <h3>Waitlist</h3>
            <ol class="rows">
              {#each waiting as r, i (r.discord_id ?? `${r.display_name}-w${i}`)}
                {@render person(r, i + 1)}
              {/each}
            </ol>
          {/if}
          {#if plan.saved && plan.saved.length > 0}
            <h3>Saved for friends</h3>
            <ul class="rows" data-testid="saved-seats">
              {#each plan.saved as s (s.user_id)}
                <li>
                  <span class="pos" aria-hidden="true">·</span>
                  <span class="text">
                    <span class="name">{s.display_name}</span>
                    <span class="sub">hasn’t answered yet</span>
                  </span>
                  <span class="acts">
                    <span class="tag">Saved</span>
                    <button
                      type="button"
                      class="btn sm ghost"
                      disabled={busy}
                      onclick={() => void doTakeBack(s)}>{L.takeBackSavedSeat}</button
                    >
                  </span>
                </li>
              {/each}
            </ul>
          {/if}
          {#if can.saveSeat && saveChoices.length > 0}
            <div class="save-row">
              <label class="visually-hidden" for="sc-save-for">Friend</label>
              <select id="sc-save-for" bind:value={saveFor} disabled={busy}>
                <option value="">Pick a friend…</option>
                {#each saveChoices as f (f.user_id)}
                  <option value={f.user_id}>{f.display_name}</option>
                {/each}
              </select>
              <button
                type="button"
                class="btn sm"
                disabled={busy || !saveFor}
                onclick={() => void doSave()}>{L.saveSeatForFriend}</button
              >
            </div>
          {/if}
          {#if others.length > 0}
            <h3>No longer on the list</h3>
            <ul class="rows">
              {#each others as r, i (r.discord_id ?? `${r.display_name}-o${i}`)}
                {@render person(r, i + 1)}
              {/each}
            </ul>
          {/if}
          <p class="hint">Only the host and the people on the list see these names.</p>
        </section>
      {:else}
        <section class="card" aria-labelledby="sc-how">
          <h2 id="sc-how">How it works</h2>
          <ul class="how">
            <li>The first {plan.players} people to reserve get seats, the host included.</li>
            <li>Everyone after that joins the waitlist, in order.</li>
            <li>If someone leaves or doesn’t turn up, the next person moves up.</li>
          </ul>
        </section>
      {/if}
    </div>

    {#if can.cancel}
      <section class="card manage" aria-labelledby="sc-manage">
        <h2 id="sc-manage">Manage</h2>
        {#if changing}
          <ChangePlan
            {plan}
            {busy}
            onsave={(changes) => void doChange(changes)}
            oncancel={stopChanging}
          />
        {:else}
          <button
            type="button"
            class="btn sm"
            disabled={busy}
            bind:this={changeBtn}
            onclick={() => {
              cancelling = false;
              endingSeries = false;
              changing = true;
            }}>{L.changeScheduled}</button
          >
        {/if}
        {#if cancelling}
          <p class="ask">
            Cancel {plan.name}? Everyone on the list loses their place.{#if plan.series}{" "}
              Only this one is cancelled: the next in the series is scheduled straight away.{/if}
          </p>
          <div class="acts">
            <button
              type="button"
              class="btn sm danger"
              disabled={busy}
              onclick={() => void doCancel()}>{L.cancelScheduled}</button
            >
            <button
              type="button"
              class="btn sm ghost"
              disabled={busy}
              onclick={() => (cancelling = false)}>Keep it</button
            >
          </div>
        {:else}
          <button type="button" class="btn sm ghost" onclick={() => (cancelling = true)}
            >{L.cancelScheduled}</button
          >
          <p class="hint">
            After the doors open it’s a table, closed with the table’s own controls.
          </p>
        {/if}
        {#if plan.series}
          {#if endingSeries}
            <p class="ask">End the series? This one is cancelled, and no more are scheduled.</p>
            <div class="acts">
              <button
                type="button"
                class="btn sm danger"
                disabled={busy}
                onclick={() => void doEndSeries()}>{L.endSeries}</button
              >
              <button
                type="button"
                class="btn sm ghost"
                disabled={busy}
                onclick={() => (endingSeries = false)}>Keep it</button
              >
            </div>
          {:else}
            <button type="button" class="btn sm ghost" onclick={() => (endingSeries = true)}
              >{L.endSeries}</button
            >
            <p class="hint">
              {repeatText(plan.series.every_weeks)}{plan.series.regulars
                ? ` · ${plan.series.regulars} regular${plan.series.regulars === 1 ? "" : "s"}`
                : ""}. The next one is scheduled when this one opens.
            </p>
          {/if}
        {/if}
      </section>
    {/if}
  {/if}
</Page>

<style>
  .grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 18px;
    align-items: start;
  }
  @media (max-width: 819px) {
    .grid {
      grid-template-columns: minmax(0, 1fr);
    }
  }
  .manage {
    margin-top: 18px;
  }
  .save-row {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    margin-top: 14px;
  }
  .save-row select {
    flex: 1 1 180px;
    min-width: 0;
    height: 36px;
  }
  .visually-hidden {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip: rect(0 0 0 0);
    white-space: nowrap;
  }
  h2 {
    display: flex;
    align-items: center;
    gap: 8px;
    margin: 0 0 12px;
  }
  h3 {
    margin: 16px 0 8px;
    font-size: 0.85rem;
    font-weight: 600;
    letter-spacing: 0;
    color: var(--fg-muted);
  }
  .meta {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 6px 8px;
    margin: 0;
    font-size: 0.85rem;
    color: var(--fg-muted);
  }
  .count {
    font-family: var(--font-mono);
    font-size: 0.72rem;
    font-weight: 500;
    padding: 1px 8px;
    border-radius: 999px;
    background: var(--surface-raised);
    color: var(--fg-muted);
    font-variant-numeric: tabular-nums;
  }
  .counts {
    margin: 0 0 8px;
    font-family: var(--font-mono);
    font-size: 0.82rem;
    font-variant-numeric: tabular-nums;
  }
  .line,
  .you-line {
    margin: 0 0 12px;
    font-size: 0.9rem;
    line-height: 1.5;
  }
  .line {
    color: var(--fg-muted);
  }
  .you-line {
    font-weight: 600;
  }
  .hint {
    margin: 12px 0 0;
    font-size: 0.82rem;
    line-height: 1.5;
    color: var(--fg-muted);
  }
  .rows {
    list-style: none;
    margin: 0;
    padding: 0;
  }
  .rows li {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px 12px;
    padding: 8px 0;
    border-top: 1px solid var(--border);
  }
  .rows li:first-child {
    border-top: 0;
  }
  .rows li.you .name {
    color: var(--accent-strong);
  }
  .pos {
    flex: 0 0 auto;
    width: 24px;
    font-family: var(--font-mono);
    font-size: 0.75rem;
    color: var(--fg-muted);
    font-variant-numeric: tabular-nums;
    text-align: right;
  }
  .text {
    display: flex;
    flex-direction: column;
    flex: 1 1 140px;
    min-width: 0;
  }
  .name {
    font-weight: 600;
    font-size: 0.92rem;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .sub {
    font-size: 0.75rem;
    color: var(--fg-muted);
  }
  .acts {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
  }
  .tag {
    font-family: var(--font-mono);
    font-size: 0.66rem;
    font-weight: 700;
    letter-spacing: 0.08em;
    text-transform: uppercase;
    padding: 2px 8px;
    border-radius: 999px;
    background: var(--surface-raised);
    color: var(--fg-muted);
  }
  .tag.on {
    color: var(--mint);
  }
  .confirm {
    display: flex;
    flex-direction: column;
    gap: 8px;
    flex: 1 1 100%;
  }
  .ask {
    margin: 0 0 8px;
    font-size: 0.88rem;
    line-height: 1.45;
  }
  .confirm .ask {
    margin: 0;
  }
  .how {
    margin: 0;
    padding-left: 1.1em;
    display: grid;
    gap: 6px;
    font-size: 0.9rem;
    line-height: 1.5;
    color: var(--fg-muted);
  }
  .flash {
    margin: 0 0 14px;
    font-size: 0.88rem;
    color: var(--mint);
  }
  .flash.bad {
    color: var(--fg);
  }
  .moved {
    margin: 0 0 18px;
    font-size: 0.9rem;
    font-weight: 600;
  }
  .note p {
    margin: 0 0 10px;
  }
  .btn.danger {
    border-color: var(--danger-line);
    background: var(--danger-soft);
    color: var(--fg);
  }
  .btn.danger:hover:not(:disabled) {
    border-color: var(--danger);
  }
</style>
