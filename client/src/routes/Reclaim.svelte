<script lang="ts">
  import { onMount } from "svelte";
  import { redeemSeatReclaim } from "../lib/api";
  import { navigate } from "../lib/router";
  import { LobbyApiError, session } from "../lib/session";
  import { lookUpSeat, seatSituation, type SeatSituation } from "../lib/heldSeat";
  import AskAdminLink from "../lib/components/AskAdminLink.svelte";
  import HeldSeatCard from "../lib/components/HeldSeatCard.svelte";
  import Icon from "../lib/components/Icon.svelte";
  import Page from "../lib/components/Page.svelte";

  // Reclaim is the landing page for an admin-minted seat-reclaim
  // link (#/games/:id/reclaim?t=<ticket>). A site admin generates one
  // from Tables when a player has lost their session mid-game —
  // closed tab, cleared storage, new device — and the invite link
  // can no longer help them, because seats cannot be claimed once
  // the table is underway.
  //
  // There is nothing to fill in: the ticket names the seat, so the
  // page redeems on mount and sends the player straight to the
  // board. That is deliberate. A confirmation step here would buy
  // nothing (the holder already decided to click) and would cost
  // the person who is trying to get back into a game in progress.
  // The one exception is a guest this browser has seated at ANOTHER
  // table: redeeming replaces that seat's session, so they are asked
  // first (#8869, lib/heldSeat.ts).
  //
  // The ticket is single use, so this runs exactly once — a refresh
  // after a successful redeem lands on "already used", which is the
  // honest answer rather than a retry loop.
  interface Props {
    gameID: string;
    ticket: string;
  }
  const { gameID, ticket }: Props = $props();

  let error = $state("");
  let done = $state(false);
  let losing = $state<Extract<SeatSituation, { kind: "elsewhere" }> | null>(null);

  onMount(() => {
    void start();
  });

  async function start(): Promise<void> {
    const s = $session;
    const now = seatSituation(s, gameID, ticket ? await lookUpSeat(s, gameID) : null);
    if (now.kind === "elsewhere") losing = now;
    else await redeem();
  }

  let ran = false;
  async function redeem(): Promise<void> {
    if (ran) return;
    ran = true;
    if (!ticket) {
      error = "This link is missing its ticket. Ask a site admin for a fresh one.";
      return;
    }
    try {
      await redeemSeatReclaim(gameID, ticket);
      done = true;
      navigate(`#/games/${gameID}`);
    } catch (err) {
      error =
        err instanceof LobbyApiError
          ? err.message.replace(/^(lobby: )?i/, "I")
          : "Couldn’t return you to your seat. Ask a site admin for a fresh link.";
    }
  }
</script>

<Page
  title={losing ? "You already have a seat" : "Welcome back"}
  lede={losing
    ? "This link puts you in a seat at a different table."
    : "Returning you to your seat."}
  width="prose"
>
  <div class="stack">
    <div class="card">
      {#if error}
        <p class="notice err" role="alert">
          <Icon name="x" size={14} />
          <span>{error}</span>
        </p>
        <p class="help">
          Reclaim links are single use and expire quickly, on purpose — they let whoever holds one
          play as you. A site admin can make you another. <AskAdminLink />
        </p>
        <div class="frow">
          <a class="btn-link" href="#/login">Go to sign in</a>
        </div>
      {:else if losing}
        <div class="held">
          <HeldSeatCard
            situation={losing}
            action="reclaim"
            onGiveUp={() => {
              losing = null;
              void redeem();
            }}
          />
        </div>
      {:else if done}
        <p class="help" aria-live="polite">You're in. Taking you to the table…</p>
      {:else}
        <p class="help" aria-live="polite">Checking your link…</p>
      {/if}
    </div>
  </div>
</Page>

<style>
  /* Same shell as Join.svelte — this is the other page a player can
     land on without a session, and the two should not look like
     different products. */
  .stack {
    display: flex;
    flex-direction: column;
    gap: 22px;
  }
  .card {
    width: min(600px, 100%);
    box-sizing: border-box;
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: 14px;
    padding: 20px 22px;
  }
  .notice {
    display: flex;
    align-items: flex-start;
    gap: 8px;
    margin: 0;
    font-size: 13.5px;
    color: var(--fg);
  }
  .notice.err {
    color: var(--danger);
  }
  .help {
    font-size: 12.5px;
    color: var(--fg-muted);
    line-height: 1.5;
    margin: 10px 0 0;
  }
  .held {
    display: flex;
    flex-direction: column;
    gap: 14px;
  }
  .frow {
    display: flex;
    gap: 8px;
    margin-top: 14px;
  }
  .btn-link {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    height: 34px;
    padding: 0 14px;
    border-radius: var(--radius);
    border: 1px solid var(--border-strong);
    background: var(--surface-raised);
    color: var(--fg);
    font-size: 12.5px;
    font-weight: 600;
    text-decoration: none;
    box-sizing: border-box;
  }
  .btn-link:hover {
    background: var(--surface-hover);
  }
</style>
