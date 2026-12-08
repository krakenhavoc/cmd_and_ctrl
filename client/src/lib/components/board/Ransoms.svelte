<script lang="ts">
  // Ransoms — S9-12: "Its owner may pay {3} at any time to return it to
  // their hand" (Frogkin Kidnapper) on your own panel. One button per card
  // you own sitting ransomed in exile, live while you have priority and
  // the mana; pressing it sends the server's own move (ransom.ts). Renders
  // nothing when nothing is ransomed, which is almost always.
  import type { ActionPayload, ActionType, GameView, RansomView } from "../../protocol";
  import { ransomButtons } from "../../ransom";
  import { L } from "../../labels";

  type ActionSender = (type: ActionType, params?: ActionPayload["params"], player?: string) => void;

  interface Props {
    seatID: string;
    rows: RansomView[] | undefined;
    view: GameView;
    sendAction: ActionSender;
  }

  const { seatID, rows, view, sendAction }: Props = $props();

  const buttons = $derived(ransomButtons(view, seatID, rows));
</script>

{#if buttons.length > 0}
  <div class="ransoms" role="group" aria-label="Ransoms you may pay">
    {#each buttons as b (b.id)}
      <button
        type="button"
        class="pay"
        title={b.title}
        aria-label={L.payRansom(b.name)}
        disabled={!b.enabled}
        onclick={() => b.params && sendAction("special_action", b.params, seatID)}
      >
        {b.text}
      </button>
    {/each}
  </div>
{/if}

<style>
  .ransoms {
    flex: none;
    display: flex;
    flex-direction: column;
    gap: 3px;
    align-self: flex-end;
    padding: 0 2px 2px;
  }
  .pay {
    font-family: var(--font-mono);
    font-size: 10px;
    padding: 2px 8px;
    border-radius: 999px;
    border: 1px solid var(--accent-strong);
    background: rgba(8, 7, 6, 0.85);
    color: var(--accent-strong);
    cursor: pointer;
    white-space: nowrap;
  }
  .pay:disabled {
    opacity: 0.5;
    cursor: default;
  }
  .pay:hover:not(:disabled),
  .pay:focus-visible {
    box-shadow: 0 0 0 1px var(--accent-strong);
  }
</style>
