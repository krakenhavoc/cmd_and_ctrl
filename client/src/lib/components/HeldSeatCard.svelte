<script lang="ts">
  // HeldSeatCard — what a link's page says in place of its own action when
  // this browser already holds a seat (#8869, #8870; lib/heldSeat.ts).
  // "here" and "rejoin" offer that seat and nothing else. "elsewhere" is a
  // guest about to lose one: they are told, and must say so to go on.
  import { rejoinMyGame } from "../api";
  import type { SeatSituation } from "../heldSeat";
  import { L } from "../labels";
  import { navigate } from "../router";
  import { LobbyApiError } from "../session";
  import Icon from "./Icon.svelte";

  interface Props {
    situation: Extract<SeatSituation, { kind: "here" | "rejoin" | "elsewhere" }>;
    /** What the link does. */
    action: "join" | "watch" | "reclaim";
    /** The guest chose to give the seat up. */
    onGiveUp?: () => void;
  }
  const { situation, action, onGiveUp }: Props = $props();

  let busy = $state(false);
  let error = $state("");

  const DOING = { join: "join here", watch: "watch here", reclaim: "use this link" };

  async function rejoin(path: string, href: string): Promise<void> {
    busy = true;
    error = "";
    try {
      await rejoinMyGame(path);
      navigate(href);
    } catch (err) {
      error = err instanceof LobbyApiError ? err.message : "Couldn’t open your seat. Try again.";
      busy = false;
    }
  }
</script>

<div class="held" role="status">
  {#if situation.kind === "elsewhere"}
    <p class="lead">
      You’re seated{situation.name ? ` as ${situation.name}` : ""} at {situation.table ??
        "another table"}.
    </p>
    <p class="why">
      A guest can hold one seat at a time. If you {DOING[action]}, you give that seat up, and you
      can’t get back to it by yourself.
    </p>
  {:else}
    <p class="lead">
      You already have a seat at this table{situation.name ? `, as ${situation.name}` : ""}.
    </p>
  {/if}
</div>
<div class="acts">
  {#if situation.kind === "rejoin"}
    <button
      type="button"
      class="btn primary"
      disabled={busy}
      aria-busy={busy}
      onclick={() => void rejoin(situation.path, situation.href)}
    >
      {L.backToSeat}
      <Icon name="chevronRight" size={14} />
    </button>
  {:else}
    <a class="btn primary" href={situation.href}>
      {L.backToSeat}
      <Icon name="chevronRight" size={14} />
    </a>
  {/if}
  {#if situation.kind === "elsewhere"}
    <button type="button" class="btn ghost" onclick={() => onGiveUp?.()}
      >{L.giveUpSeat(action)}</button
    >
  {/if}
</div>
{#if error}<p class="bad" role="alert">{error}</p>{/if}

<style>
  .held p {
    margin: 0;
    overflow-wrap: anywhere;
  }
  .lead {
    font-size: 0.9375rem;
    font-weight: 600;
    line-height: 1.4;
    color: var(--fg);
  }
  .held .why {
    margin-top: 6px;
    font-size: 0.8125rem;
    line-height: 1.5;
    color: var(--fg-muted);
  }
  .acts {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }
  .bad {
    margin: 0;
    font-size: 0.8125rem;
    color: var(--danger);
  }
</style>
