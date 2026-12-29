<script lang="ts">
  // ManaPoolPips renders a horizontal row of WUBRGC pips showing
  // how much of each color is currently floating in a player's
  // mana pool. Driven by PlayerView.mana_pool (S15). Zero-count
  // colors are hidden so an empty pool collapses to zero DOM;
  // any non-empty pool fans out one pill per represented color
  // with a count badge when multiples stack.
  //
  // Mana pools empty at every step boundary (CR 106.4, CR 500.5), so
  // this bar is usually empty, populated only during an active cast
  // flow. Not always: #9866 draws mana the step's end doesn't take
  // (Birgi's, a colour Upwelling or Leyline Tyrant keeps; the server's
  // `keeps`) with a gold ring, and restricted mana (Powerstone's, Food
  // Chain's) with a dashed one, each as its own pip, so a player can tell
  // what a pass will cost and why a {C} won't pay for an instant.
  //
  // #1438: each pip draws the same ManaSymbol the click-for-mana
  // picker does, so the {G} a player just picked is the {G} that
  // lands here.
  import { L } from "../../labels";
  import { manaSymbolMeta } from "../../manaSymbol";
  import type { ManaPoolRun } from "../../protocol";
  import { manaPoolGroups } from "../../manaPool";
  import ManaSymbol from "./ManaSymbol.svelte";

  interface Props {
    pool: ManaPoolRun[] | undefined;
  }

  const { pool }: Props = $props();

  const groups = $derived(manaPoolGroups(pool));
</script>

{#if groups.length > 0}
  <div class="mana-pool" aria-label="mana pool">
    {#each groups as g (`${g.color}|${g.restricted}|${g.keeps}`)}
      {@const name = L.manaPoolPip(
        g.count,
        manaSymbolMeta(g.color).name.toLowerCase(),
        g.restricted,
        g.keeps,
      )}
      <span
        class="pip"
        class:restricted={g.restricted}
        class:keeps={g.keeps}
        data-color={g.color}
        role="img"
        title={name}
        aria-label={name}
      >
        <ManaSymbol symbol={g.color} size={16} />
        {#if g.count > 1}
          <span class="count">×{g.count}</span>
        {/if}
      </span>
    {/each}
  </div>
{/if}

<style>
  .mana-pool {
    display: inline-flex;
    flex-wrap: nowrap;
    gap: 4px;
    align-items: center;
    font-size: 11px;
    font-weight: 700;
    line-height: 1;
  }
  .pip {
    display: inline-flex;
    align-items: center;
    gap: 2px;
    padding: 1px;
    background: rgba(10, 14, 26, 0.85);
    color: #e8ecf6;
    border: 1px solid rgba(255, 255, 255, 0.18);
    border-radius: 999px;
    box-shadow: 0 2px 4px rgba(0, 0, 0, 0.35);
  }
  .pip.restricted {
    border-style: dashed;
  }
  .pip.keeps {
    border-color: var(--gold);
  }
  .count {
    padding-right: 5px;
    font-size: 10px;
    font-weight: 800;
    letter-spacing: 0;
  }
</style>
