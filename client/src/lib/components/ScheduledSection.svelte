<script lang="ts">
  // ScheduledSection — Tables' Scheduled section, above Now (ADR 0215 §2,
  // slice 3 of #3321). GET /scheduled lists the upcoming plans with their
  // counts, your own plans and reservations first. Each row is a link to
  // the plan's page, with its time in your zone, the host, the seat
  // counts and your place. With nothing to list, or no scheduled tables
  // on this server, the section draws nothing: Schedule a table in the
  // page's head is the way in.
  import { onMount } from "svelte";
  import { L } from "../labels";
  import {
    fetchScheduled,
    isOff,
    movedShort,
    scheduledHash,
    seatsLine,
    startLine,
    statusText,
    youChip,
    type Plan,
  } from "../scheduled";

  interface Props {
    /** Injected so a test needs no network. */
    load?: () => Promise<{ plans: Plan[] }>;
  }
  const { load = fetchScheduled }: Props = $props();

  let plans = $state<Plan[]>([]);

  onMount(() => {
    load()
      .then((r) => (plans = r.plans))
      .catch(() => (plans = []));
  });
</script>

{#if plans.length > 0}
  <section class="scheduled" aria-labelledby="scheduled-h">
    <h2 class="sec-h" id="scheduled-h">
      {L.scheduledHeading} <span class="count">{plans.length}</span>
    </h2>
    <ul class="plans" aria-label={L.scheduledList}>
      {#each plans as p (p.id)}
        {@const chip = youChip(p)}
        {@const moved = movedShort(p)}
        <li>
          <a class="plan" href={scheduledHash(p.id)}>
            <span class="top">
              <span class="pname">{p.name}</span>
              {#if chip}<span class="tag mine">{chip}</span>{/if}
              {#if p.status !== "scheduled"}
                <span class="tag" class:on={p.status === "open"}>{statusText(p.status)}</span>
              {/if}
            </span>
            <span class="when">{startLine(p)}</span>
            {#if moved}<span class="moved">{moved}</span>{/if}
            <span class="sub">Hosted by {p.host}</span>
            {#if !isOff(p)}<span class="sub mono">{seatsLine(p)}</span>{/if}
          </a>
        </li>
      {/each}
    </ul>
  </section>
{/if}

<style>
  /* The heading matches Tables' Now and History (Lobby.svelte). */
  .scheduled {
    display: flex;
    flex-direction: column;
    gap: 14px;
  }
  .sec-h {
    margin: 0;
    font-family: var(--font-display);
    font-size: 21px;
    font-weight: 700;
    color: var(--fg);
    text-transform: none;
    letter-spacing: -0.01em;
    display: flex;
    align-items: baseline;
    gap: 10px;
  }
  .count {
    font-family: var(--font-mono);
    font-size: 12px;
    font-weight: 500;
    color: var(--fg-muted);
  }
  .plans {
    list-style: none;
    margin: 0;
    padding: 0;
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(100%, 320px), 1fr));
    gap: 12px;
  }
  .plans li {
    display: flex;
    min-width: 0;
  }
  .plan {
    flex: 1 1 auto;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 4px;
    padding: 14px 16px;
    border: 1px solid var(--border);
    border-radius: var(--radius-lg);
    background: var(--surface);
    color: var(--fg);
    text-decoration: none;
    transition:
      border-color 120ms var(--ease),
      background-color 120ms var(--ease);
  }
  .plan:hover {
    border-color: var(--border-strong);
    background: var(--surface-hover);
  }
  .plan:focus-visible {
    outline: 2px solid var(--accent-strong);
    outline-offset: 2px;
  }
  .top {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 6px 8px;
  }
  .pname {
    font-family: var(--font-display);
    font-weight: 600;
    font-size: 1rem;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .when {
    font-size: 0.88rem;
  }
  .moved {
    font-size: 0.78rem;
    font-weight: 600;
  }
  .sub {
    font-size: 0.78rem;
    color: var(--fg-muted);
  }
  .mono {
    font-family: var(--font-mono);
    font-variant-numeric: tabular-nums;
  }
  .tag {
    font-family: var(--font-mono);
    font-size: 0.64rem;
    font-weight: 700;
    letter-spacing: 0.08em;
    text-transform: uppercase;
    padding: 2px 8px;
    border-radius: 999px;
    background: var(--surface-raised);
    color: var(--fg-muted);
  }
  .tag.mine {
    color: var(--accent-strong);
  }
  .tag.on {
    color: var(--mint);
  }
</style>
