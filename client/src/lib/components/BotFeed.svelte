<script lang="ts">
  // BotFeed renders what the bot seats have said — improvisation
  // disclosures always, per-move reasoning behind the "show bot
  // reasoning" setting. S31 sub-PR 8 / ADR 0033 §8.
  //
  // Why this exists as its own surface rather than in a chat panel:
  // S08.5 removed the chat UI (players coordinate on Discord), so the
  // transport is live but nothing renders it. An announcement nobody
  // can see is not an announcement, and the improvisation feature
  // rests on the table not being deceived — so the disclosure gets a
  // minimal read-only feed of its own in the board's attention strip.
  // #427 owns the rest of the bot-seat client surface (BOT chips on
  // PlayerHeader, the lobby picker); when a full chat panel returns,
  // this collapses into it.
  import { SvelteSet } from "svelte/reactivity";
  import { visibleBotLines, dismissable, LINE_LIFE_MS, type BotLine } from "../botChat";
  import type { ChatMessage } from "../ws";
  import { settings } from "../settings";
  import { agentLines, type AgentFields } from "../agentSeat";
  import AgentChip from "./AgentChip.svelte";
  import Icon from "./Icon.svelte";

  interface Props {
    chat: readonly ChatMessage[];
    // The table's seats, so a chat line can be matched to an AI agent
    // seat (ADR 0122 §7: the chip shows on the chat author line).
    seats?: readonly (AgentFields & { id: string })[];
    // The opening hand's stage is over the board, and so over these lines.
    covered?: boolean;
  }
  const { chat, seats = [], covered = false }: Props = $props();

  // Lines the viewer has closed, or whose time is up. Only reasoning is closable — an
  // improvisation ages out on the feed's cap instead, because a
  // disclosure you can click away before reading is half a
  // disclosure.
  const dismissed = new SvelteSet<string>();

  const lines = $derived(
    visibleBotLines(chat, $settings.gameplay.showBotReasoning).filter((l) => !dismissed.has(l.id)),
  );

  // Plain lines typed by an agent seat. Nothing else renders a "say"
  // line, and an agent says what a card should have done in chat.
  const agentFeed = $derived(agentLines(chat, seats).filter((l) => !dismissed.has(l.id)));

  function dismiss(line: BotLine) {
    if (!dismissable(line)) return;
    dismissId(line.id);
  }
  function dismissId(id: string) {
    dismissed.add(id);
  }

  // fade takes an ordinary line off the board after LINE_LIFE_MS. The time
  // starts again when the pointer or the focus leaves the line, when what
  // covered it is gone, and in a hidden tab, where nobody can have read it.
  interface Fading {
    id: string;
    fades: boolean;
    covered: boolean;
  }
  function fade(node: HTMLElement, line: Fading) {
    if (!line.fades) return;
    let under = line.covered;
    let timer: ReturnType<typeof setTimeout> | undefined;
    let over = false;
    let focused = false;
    const start = (): void => {
      clearTimeout(timer);
      if (over || focused || under) return;
      timer = setTimeout(() => (document.hidden ? start() : dismissId(line.id)), LINE_LIFE_MS);
    };
    const on = (type: string, set: () => void): void =>
      node.addEventListener(type, () => {
        set();
        start();
      });
    on("pointerenter", () => (over = true));
    on("pointerleave", () => (over = false));
    on("focusin", () => (focused = true));
    on("focusout", () => (focused = false));
    start();
    return {
      update(next: Fading) {
        if (next.covered === under) return;
        under = next.covered;
        start();
      },
      destroy: () => clearTimeout(timer),
    };
  }
</script>

{#each lines as line (line.id)}
  <div
    class="bot-line"
    use:fade={{ id: line.id, fades: line.fades, covered }}
    class:improvised={line.improvised}
    role={line.improvised ? "alert" : "status"}
    aria-live="polite"
  >
    <span class="label" class:gold={line.improvised}>
      <Icon name={line.improvised ? "spark" : "dot"} size={12} />
      {line.improvised ? "improvised" : "bot"}
    </span>
    <span class="text">
      <strong>{line.authorName}</strong>
      {line.text}
      {#if line.reason}
        <span class="muted">· {line.reason}</span>
      {/if}
    </span>
    {#if line.improvised}
      <span class="muted undo-hint">
        <Icon name="undo" size={12} /> any player can undo this
      </span>
    {:else}
      <button type="button" class="ghost close" onclick={() => dismiss(line)} aria-label="dismiss">
        <Icon name="x" size={12} />
      </button>
    {/if}
  </div>
{/each}

{#each agentFeed as line (line.id)}
  <div
    class="bot-line agent-line"
    use:fade={{ id: line.id, fades: true, covered }}
    role="status"
    aria-live="polite"
  >
    <AgentChip seat={line.seat} />
    <span class="text">
      <strong>{line.authorName}</strong>
      {line.text}
    </span>
    <button
      type="button"
      class="ghost close"
      onclick={() => dismissId(line.id)}
      aria-label="dismiss"
    >
      <Icon name="x" size={12} />
    </button>
  </div>
{/each}

<style>
  /* Styled to match Game.svelte's attention strip (.att) without
     borrowing its class — Svelte scopes styles per component, so a
     shared class name would render unstyled here. Same tokens, same
     shape; if the strip is ever extracted into a component of its
     own, this collapses into it. */
  .bot-line {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 4px 10px;
    padding: 9px 10px 9px 14px;
    background: color-mix(in srgb, var(--surface) 94%, transparent);
    backdrop-filter: blur(12px);
    -webkit-backdrop-filter: blur(12px);
    border: 1px solid var(--border-strong);
    border-radius: var(--radius-lg);
    box-shadow: var(--shadow-lg);
    color: var(--fg-muted);
    font-size: 13px;
    line-height: 1.35;
    box-sizing: border-box;
  }
  .bot-line.improvised {
    border-color: color-mix(in srgb, var(--accent) 45%, transparent);
  }
  .label {
    font-family: var(--font-mono);
    font-size: 10px;
    letter-spacing: 0.14em;
    text-transform: uppercase;
    font-weight: 700;
    color: var(--fg-muted);
    display: inline-flex;
    align-items: center;
    gap: 6px;
    flex: 0 0 auto;
    white-space: nowrap;
  }
  .label.gold {
    color: var(--accent-strong);
  }
  /* A line can be 1000 characters with no space in it. It wraps, and past
     four rows it scrolls, so a few of them don't cover the board. */
  .text {
    flex: 1 1 140px;
    min-width: 0;
    max-height: 5.4em;
    overflow-y: auto;
    overflow-wrap: anywhere;
  }
  .text strong {
    color: var(--fg);
    font-weight: 700;
  }
  .muted {
    color: var(--fg-muted);
  }
  .undo-hint {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    flex: 0 0 auto;
    white-space: nowrap;
    font-size: 11px;
  }
  .close {
    flex: 0 0 auto;
    width: 26px;
    height: 26px;
    padding: 0;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    border-radius: 7px;
  }
</style>
