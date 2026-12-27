<script lang="ts">
  // ScheduleTable — #/scheduled/new, the Schedule a table form (ADR 0215
  // §2, slice 3 of #3321).
  //
  // A date and a time read in a zone (the browser's own by default, with
  // a picker), the players (2 to 4, the host included), the length, and
  // the create options New table offers: voice room, #lfg, the results
  // post, Planechase, and the last setup. The plan opens
  // as an ordinary table 15 minutes before the start, and the people who
  // reserved hold their seats until 10 minutes after it (§1, §3). On
  // success the plan's own page opens, with its link to share.
  //
  // Slice 9: the host can save seats for friends, at most one fewer than
  // the players. Each friend takes or declines theirs from the friends
  // drawer or the plan's page; until then it counts as taken.
  import { onMount } from "svelte";
  import Page from "../lib/components/Page.svelte";
  import { fetchMySetup } from "../lib/api";
  import { community } from "../lib/community";
  import { fetchFriends, type FriendEntry } from "../lib/friends";
  import { L } from "../lib/labels";
  import { signedInUserID } from "../lib/myGames";
  import { navigate } from "../lib/router";
  import {
    browserZone,
    createPlan,
    defaultStart,
    lengthText,
    maxSaved,
    PLAN_LENGTHS,
    PLAN_PLAYERS,
    scheduledHash,
    scheduleErrorLine,
    previewLine,
    startProblem,
    utcToZoned,
    zoneChoices,
    zonedToUTC,
    MAX_AHEAD_MS,
  } from "../lib/scheduled";
  import { session } from "../lib/session";

  const now = (): number => Date.now();

  const isPerson = $derived(
    signedInUserID($session) !== null && $session?.principal.role !== "admin",
  );

  const here = browserZone();
  const zones = zoneChoices(here);
  const first = defaultStart(now(), here);

  let name = $state("");
  let date = $state(first.date);
  let time = $state(first.time);
  let zone = $state(here);
  let players = $state(4);
  let length = $state(180);
  let repeat = $state<0 | 1 | 2>(0);
  let voiceRoom = $state(false);
  let lfg = $state(false);
  let results = $state(false);
  let planechase = $state(false);
  let vanguard = $state(false);
  let ranks = $state(false);
  let casual = $state(false);
  let useLastSetup = $state(false);
  let fillBots = $state(false);
  let hasSetup = $state(false);
  let busy = $state(false);
  let error = $state("");
  let touched = $state(false);
  // Slice 9: the host's friends, and the ones a seat is saved for.
  let friends = $state<FriendEntry[]>([]);
  let saveFor = $state<string[]>([]);
  const savedCap = $derived(maxSaved(players));
  // A smaller table keeps the friends ticked first.
  $effect(() => {
    if (saveFor.length > savedCap) saveFor = saveFor.slice(0, savedCap);
  });

  const minDate = utcToZoned(now(), here).date;
  const maxDate = utcToZoned(now() + MAX_AHEAD_MS, here).date;

  const at = $derived(zonedToUTC(date, time, zone));
  const problem = $derived(startProblem(at, now()));
  // The start as the viewer will see it everywhere else: in their own
  // zone, with the zone they picked named when it differs (§8).
  const preview = $derived(at === null ? "" : previewLine(at, zone, here));

  onMount(() => {
    if (!isPerson) return;
    void fetchMySetup()
      .then((r) => {
        const s = r.setup;
        // A scheduled table is a Commander table; another format's setup
        // doesn't fit it.
        hasSetup = !!s && (!s.settings?.format || s.settings.format === "commander");
      })
      .catch(() => (hasSetup = false));
    void fetchFriends()
      .then((r) => (friends = r.friends))
      .catch(() => (friends = []));
  });

  function toggleFriend(id: string, on: boolean): void {
    saveFor = on ? [...saveFor.filter((f) => f !== id), id] : saveFor.filter((f) => f !== id);
  }

  async function submit(e: SubmitEvent): Promise<void> {
    e.preventDefault();
    touched = true;
    if (busy || problem || at === null) return;
    busy = true;
    error = "";
    try {
      const plan = await createPlan({
        name: name.trim(),
        starts_at: at,
        zone,
        players,
        length_minutes: length,
        ...(voiceRoom && $community.voice ? { voice_room: true } : {}),
        ...(lfg && $community.lfg ? { lfg: true } : {}),
        ...(results && $community.results ? { results: true } : {}),
        ...(planechase ? { planechase: true } : {}),
        ...(vanguard ? { vanguard: true } : {}),
        ...(ranks ? { ranks: true } : {}),
        ...(casual ? { casual: true } : {}),
        ...(useLastSetup && hasSetup ? { setup: "last" as const } : {}),
        ...(fillBots ? { fill_bots: true } : {}),
        ...(repeat ? { every_weeks: repeat } : {}),
        ...(saveFor.length > 0 ? { friends: saveFor.slice(0, savedCap) } : {}),
      });
      navigate(scheduledHash(plan.id));
    } catch (err) {
      error = scheduleErrorLine(err);
      busy = false;
    }
  }
</script>

<Page
  title={L.scheduleTable}
  lede="Book a table for later. It opens 15 minutes before the start, and the people who reserved keep their seats until 10 minutes after it."
  width="prose"
>
  {#snippet actions()}
    <a class="btn ghost" href="#/lobby">Back to Tables</a>
  {/snippet}

  {#if !isPerson}
    <p class="card note" role="status">
      Scheduling a table needs an account. Sign in with Discord to schedule one.
    </p>
  {:else}
    <form class="card form" aria-label={L.scheduleTableForm} onsubmit={submit} novalidate>
      <div class="field">
        <label for="st-name">Name</label>
        <input
          id="st-name"
          type="text"
          maxlength="80"
          placeholder="blank = surprise me"
          autocomplete="off"
          bind:value={name}
        />
      </div>

      <div class="when">
        <div class="field">
          <label for="st-date">{L.scheduleDate}</label>
          <input
            id="st-date"
            type="date"
            min={minDate}
            max={maxDate}
            required
            bind:value={date}
            onblur={() => (touched = true)}
          />
        </div>
        <div class="field">
          <label for="st-time">{L.scheduleTime}</label>
          <input
            id="st-time"
            type="time"
            step="300"
            required
            bind:value={time}
            onblur={() => (touched = true)}
          />
        </div>
        <div class="field zone">
          <label for="st-zone">{L.scheduleZone}</label>
          <select id="st-zone" bind:value={zone}>
            {#each zones as z (z)}
              <option value={z}>{z.replace(/_/g, " ")}</option>
            {/each}
          </select>
        </div>
      </div>
      <p class="hint" aria-live="polite">
        {#if touched && problem}
          <span class="bad">{problem}</span>
        {:else if preview}
          Starts {preview}.
        {/if}
      </p>

      <fieldset class="field">
        <legend>{L.schedulePlayers}</legend>
        <div class="seg" role="radiogroup" aria-label={L.schedulePlayers}>
          {#each PLAN_PLAYERS as n (n)}
            <label class="seg-opt">
              <input type="radio" name="st-players" value={n} bind:group={players} />
              <span>{n}</span>
            </label>
          {/each}
        </div>
        <p class="sub">You hold one of the seats.</p>
      </fieldset>

      {#if friends.length > 0}
        <fieldset class="field opts" aria-label={L.saveSeatsForFriends}>
          <legend>Save seats for friends</legend>
          <div class="friends">
            {#each friends as f (f.user_id)}
              {@const on = saveFor.includes(f.user_id)}
              <label class="opt">
                <input
                  type="checkbox"
                  checked={on}
                  disabled={!on && saveFor.length >= savedCap}
                  onchange={(e) => toggleFriend(f.user_id, e.currentTarget.checked)}
                />
                <span>{f.display_name}</span>
              </label>
            {/each}
          </div>
          <p class="sub">
            Up to {savedCap}. Each friend gets an invite to take or decline the seat; until they
            answer, nobody else gets it. Unanswered seats go to the list when the doors open.
          </p>
        </fieldset>
      {/if}

      <fieldset class="field">
        <legend>{L.scheduleLength}</legend>
        <div class="seg" role="radiogroup" aria-label={L.scheduleLength}>
          {#each PLAN_LENGTHS as m (m)}
            <label class="seg-opt">
              <input type="radio" name="st-length" value={m} bind:group={length} />
              <span>{lengthText(m)}</span>
            </label>
          {/each}
        </div>
      </fieldset>

      <fieldset class="field">
        <legend>{L.scheduleRepeat}</legend>
        <div class="seg" role="radiogroup" aria-label={L.scheduleRepeat}>
          {#each [[0, "No"], [1, "Every week"], [2, "Every other week"]] as const as [v, text] (v)}
            <label class="seg-opt">
              <input type="radio" name="st-repeat" value={v} bind:group={repeat} />
              <span>{text}</span>
            </label>
          {/each}
        </div>
        <p class="sub">The next one is scheduled when this one opens.</p>
      </fieldset>

      <fieldset class="field opts">
        <legend>Options</legend>
        {#if $community.voice}
          <label class="opt">
            <input type="checkbox" bind:checked={voiceRoom} />
            <span>
              Create a voice room
              <span class="sub">made when the first person takes their seat</span>
            </span>
          </label>
        {/if}
        {#if $community.lfg}
          <label class="opt">
            <input type="checkbox" bind:checked={lfg} />
            <span>
              Post open seats to #looking-for-game
              <span class="sub">when the doors open, for any seat nobody reserved</span>
            </span>
          </label>
        {/if}
        {#if $community.results}
          <label class="opt">
            <input type="checkbox" bind:checked={results} />
            <span>
              Post the result to the CMD & CTRL Discord
              <span class="sub">when the game ends</span>
            </span>
          </label>
        {/if}
        <label class="opt">
          <input type="checkbox" bind:checked={planechase} />
          <span>
            {L.planechaseSetting}
            <span class="sub">a shared deck of planes and the planar die</span>
          </span>
        </label>
        <label class="opt">
          <input type="checkbox" bind:checked={vanguard} />
          <span>
            {L.vanguardSetting}
            <span class="sub">{L.vanguardSettingSummary}</span>
          </span>
        </label>
        <label class="opt">
          <input type="checkbox" bind:checked={ranks} />
          <span>
            {L.ranksSetting}
            <span class="sub">{L.ranksSettingSummary}</span>
          </span>
        </label>
        <label class="opt">
          <input type="checkbox" bind:checked={casual} />
          <span>
            {L.casualSetting}
            <span class="sub">{L.casualSettingSummary}</span>
          </span>
        </label>
        {#if hasSetup}
          <label class="opt">
            <input type="checkbox" bind:checked={useLastSetup} />
            <span>
              Use my last setup
              <span class="sub">its table settings; its bots only fill seats nobody took</span>
            </span>
          </label>
        {/if}
        <label class="opt">
          <input type="checkbox" bind:checked={fillBots} />
          <span>
            {L.scheduleFillBots}
            <span class="sub">10 minutes after the start, once the waitlist has had its turn</span>
          </span>
        </label>
      </fieldset>

      {#if error}
        <p class="error" role="alert">{error}</p>
      {/if}

      <div class="foot">
        <button type="submit" class="btn primary" disabled={busy}>
          {busy ? "Scheduling…" : L.scheduleSubmit}
        </button>
        <span class="sub">You can have 3 upcoming scheduled tables.</span>
      </div>
    </form>
  {/if}
</Page>

<style>
  .form {
    display: grid;
    gap: 18px;
  }
  .field {
    display: grid;
    gap: 6px;
    min-width: 0;
    margin: 0;
    padding: 0;
    border: 0;
  }
  label[for],
  legend {
    padding: 0;
    margin-bottom: 6px;
    font-size: 0.8rem;
    font-weight: 600;
  }
  input[type="text"],
  input[type="date"],
  input[type="time"],
  select {
    box-sizing: border-box;
    width: 100%;
    min-width: 0;
    height: 40px;
    margin: 0;
  }
  .when {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 1fr) minmax(0, 1.6fr);
    gap: 12px;
  }
  @media (max-width: 819px) {
    .when {
      grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
    }
    .when .zone {
      grid-column: 1 / -1;
    }
  }
  .hint {
    margin: -8px 0 0;
    min-height: 1.4em;
    font-size: 0.85rem;
    color: var(--fg-muted);
  }
  .bad {
    color: var(--danger);
  }
  .seg {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
  }
  .seg-opt {
    position: relative;
    cursor: pointer;
  }
  .seg-opt input {
    position: absolute;
    opacity: 0;
    inset: 0;
    margin: 0;
    cursor: pointer;
  }
  .seg-opt span {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    min-width: 44px;
    min-height: 36px;
    padding: 0 14px;
    border: 1px solid var(--border-strong);
    border-radius: var(--radius);
    background: var(--surface-sunken);
    font-family: var(--font-mono);
    font-size: 0.85rem;
    font-variant-numeric: tabular-nums;
    transition:
      background-color 120ms var(--ease),
      border-color 120ms var(--ease);
  }
  .seg-opt input:checked + span {
    border-color: var(--accent);
    background: var(--accent-soft);
    color: var(--fg);
  }
  .seg-opt input:focus-visible + span {
    outline: 2px solid var(--accent-strong);
    outline-offset: 2px;
  }
  .opts {
    gap: 10px;
  }
  .friends {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(160px, 1fr));
    gap: 8px 16px;
  }
  .opt {
    display: flex;
    align-items: flex-start;
    gap: 10px;
    font-size: 0.9rem;
    cursor: pointer;
  }
  .opt input {
    margin-top: 3px;
  }
  .opt > span {
    display: flex;
    flex-direction: column;
    gap: 2px;
  }
  .sub {
    font-size: 0.78rem;
    color: var(--fg-muted);
  }
  .error {
    margin: 0;
    color: var(--danger);
    font-size: 0.88rem;
  }
  .foot {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 12px;
  }
</style>
