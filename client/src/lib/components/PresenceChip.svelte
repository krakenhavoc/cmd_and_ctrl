<script lang="ts">
  // PresenceChip — where a friend is now (ADR 0213 §4, slice 4): a dot
  // and a line, "At «FNM» · lobby 2/4", "On CMD & CTRL · idle",
  // "Offline". Mono and small, like the Tables page's chips (DESIGN.md);
  // the dot is mint at a table, accent on the site, dim when away or
  // idle, and hollow when offline. The words carry the meaning; the dot
  // never does on its own.
  import { discordLine, presenceLine, presenceTone, type Presence } from "../friends";

  interface Props {
    presence: Presence;
  }
  const { presence }: Props = $props();
  const tone = $derived(presenceTone(presence));
</script>

<span class="presence {tone}" data-presence={presence.state}>
  <span class="dot" aria-hidden="true"></span>
  <span class="text">{presenceLine(presence)}</span>
</span>
{#if presence.discord}
  <!-- Slice 6: the Discord status, a second line beside any C2 state. -->
  <span class="presence discord" data-discord={presence.discord.status}>
    <span class="dot" aria-hidden="true"></span>
    <span class="text">{discordLine(presence.discord)}</span>
  </span>
{/if}

<style>
  .presence {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    min-width: 0;
    font-family: var(--font-mono);
    font-size: 11px;
    color: var(--fg-muted);
  }
  .text {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .dot {
    flex: none;
    width: 8px;
    height: 8px;
    border-radius: 999px;
    background: var(--fg-dim);
  }
  .table .dot {
    background: var(--mint);
  }
  .table {
    color: var(--fg);
  }
  .site .dot {
    background: var(--accent);
  }
  .quiet .dot {
    background: var(--fg-dim);
  }
  .off .dot {
    background: transparent;
    box-shadow: inset 0 0 0 1.5px var(--fg-dim);
  }
  /* Discord's line: a ring, never filled, so it never reads as being on
     CMD & CTRL. The words carry the status. */
  .discord .dot {
    background: transparent;
    box-shadow: inset 0 0 0 1.5px var(--accent);
  }
</style>
