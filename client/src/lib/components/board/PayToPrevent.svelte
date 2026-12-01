<script lang="ts">
  // PayToPrevent — Guardian Angel's "pay {1}: prevent the next 1 damage" on
  // your own panel (S82, #5458). One button per recipient you may shield
  // until end of turn, live while you could cast an instant and have the
  // mana; pressing it sends the server's own move (payToPrevent.ts), any
  // number of times. Renders nothing when you hold none, which is almost always.
  import type { ActionPayload, ActionType, GameView, PayToPreventView } from "../../protocol";
  import { payToPreventButtons } from "../../payToPrevent";
  import { L } from "../../labels";

  type ActionSender = (type: ActionType, params?: ActionPayload["params"], player?: string) => void;

  interface Props {
    seatID: string;
    rows: PayToPreventView[] | undefined;
    view: GameView;
    sendAction: ActionSender;
  }

  const { seatID, rows, view, sendAction }: Props = $props();

  const buttons = $derived(payToPreventButtons(view, seatID, rows));
</script>

{#if buttons.length > 0}
  <div class="pay-to-prevent" role="group" aria-label="Damage you may pay to prevent">
    {#each buttons as b (b.target)}
      <button
        type="button"
        class="pay"
        title={b.title}
        aria-label={L.payToPrevent(b.what)}
        disabled={!b.enabled}
        onclick={() => b.params && sendAction("special_action", b.params, seatID)}
      >
        {b.text}
      </button>
    {/each}
  </div>
{/if}

<style>
  .pay-to-prevent {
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
