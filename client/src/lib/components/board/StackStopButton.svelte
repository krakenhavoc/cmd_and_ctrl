<script lang="ts">
  // StackStopButton — Stop here on one stack item (#10138 §2). Every stack
  // surface (the docked card and the four lane styles) draws it beside the
  // item's Counter, so the affordance and its look live in one place.
  //
  // Pressed, it is the item's marker: auto-pass resolves everything above
  // the item and stops the viewer when it is on top, before it resolves
  // (autopassDecision.ts rules 3b and 4c). Pressed again, the mark goes; it
  // goes by itself when the item leaves the stack (stackRunState.ts).
  //
  // A mark is the viewer's own and sends nothing, so it works whoever holds
  // priority. A pending trigger is not on the stack yet and gets no button.
  import type { StackLaneItem } from "../../stackLane";
  import { L } from "../../labels";

  interface Props {
    item: Pick<StackLaneItem, "id" | "name" | "kind">;
    /** The mark stands on this item. */
    marked: boolean;
    /** Undefined: no marks here (a spectator), so no button. */
    onToggle?: (id: string) => void;
    /** A slim row or strip: the marker glyph alone, the name in aria. */
    compact?: boolean;
  }

  const { item, marked, onToggle, compact = false }: Props = $props();
</script>

{#if onToggle && item.kind !== "pending"}
  <button
    type="button"
    class="act stop-here"
    class:compact
    class:marked
    aria-pressed={marked}
    aria-label={L.stopHere(item.name)}
    title={marked
      ? "Stop here is set: auto-pass stops you when this is on top. Click to clear it."
      : "Stop here: resolve everything above this without asking, then stop before it resolves"}
    data-stack-stop={item.id}
    onclick={(e) => {
      e.stopPropagation();
      onToggle(item.id);
    }}
  >
    <span class="glyph" aria-hidden="true">⏹</span>{#if !compact}<span class="word"
        >{marked ? "Stop set" : "Stop here"}</span
      >{/if}
  </button>
{/if}

<style>
  .stop-here {
    position: relative;
    z-index: 3;
    display: inline-flex;
    flex: 0 0 auto;
    gap: 4px;
    align-items: center;
    height: 22px;
    padding: 0 7px;
    font-size: 10.5px;
    white-space: nowrap;
    border-radius: 6px;
    color: var(--fg-muted);
    background: transparent;
    border: 1px solid var(--border);
  }
  .stop-here.compact {
    justify-content: center;
    min-width: 24px;
    padding: 0 5px;
  }
  .stop-here:hover {
    border-color: var(--accent);
    color: var(--fg);
  }
  /* Pressed, it is the row's marker: the accent, solid, so a mark reads at
     a glance down a tall stack. */
  .stop-here.marked {
    color: var(--accent-fg);
    background: var(--accent);
    border-color: var(--accent);
    font-weight: 600;
  }
  .glyph {
    font-size: 10px;
    line-height: 1;
  }
  @media (prefers-reduced-motion: no-preference) {
    .stop-here {
      transition:
        background-color 120ms ease,
        border-color 120ms ease;
    }
  }
</style>
