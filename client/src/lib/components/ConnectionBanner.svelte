<script lang="ts">
  // The board admitting it is stale (#519, ADR 0044).
  //
  // Before this, a dropped socket looked exactly like the engine
  // freezing: the pre-disconnect snapshot stayed rendered and
  // interactive, clicks went nowhere, and the only tell was a coloured
  // dot in the command bar. Players read that as the board freezing
  // and reported it as one, which is the single most expensive kind of
  // bug report — a real defect filed against the wrong subsystem.
  //
  // Two deliberate non-goals:
  //
  //   * It does not blank the board. The stale snapshot surviving a
  //     reconnect is the design (ws.ts resetSnapshotTracking is NOT
  //     called on the retry path), because a board that is ten seconds
  //     old is far more useful mid-game than an empty one. The fix is
  //     admitting it is stale, not erasing it.
  //
  //   * It does not claim the engine is broken. The copy lives in
  //     connectionBanner.ts and is tested against #266's vocabulary,
  //     so a genuine freeze is still reportable as a freeze.
  //
  // Positioned `fixed` rather than in flow: this has to be unmissable
  // from wherever it is mounted, and a banner that scrolls off the top
  // of a long board is a banner that is not doing its job.
  //
  // Except when there is no board (#8860): a table that would not have
  // this tab gets a card in the middle of the page, not a strip over it.
  import {
    connectionAnnouncement,
    connectionBanner,
    dialingStopped,
    type BannerLink,
  } from "../connectionBanner";
  import { SIGNED_IN_RETURN_LINK } from "../joinRecovery";
  import { navigate } from "../router";
  import { settings } from "../settings";
  import { ORDINARY_TABLE, type TablePlace } from "../tablePlace";
  import type { ConnectionStatus } from "../ws";

  interface Props {
    /** The GameClient `status` store's current value. */
    status: ConnectionStatus;
    /** The GameClient `reconnectAttempt` store's current value (#518). */
    attempt?: number;
    /** Dial now instead of waiting out the backoff — GameClient.retryNow. */
    onRetry?: () => void;
    /**
     * Whether the last session this tab held belonged to a signed-in
     * identity (#1475) — steers the "session_ended" banner's link
     * between My games and Login. Ignored by every other status.
     */
    signedIn?: boolean;
    /** The socket was refused at the server's connection cap (ADR 0148). */
    full?: boolean;
    /** Whether a snapshot is on screen behind the banner. */
    hasBoard?: boolean;
    /**
     * The table's own way out. The strip covers the command bar's, so it
     * carries one itself while the client is still trying (#8860).
     */
    onLeave?: () => void;
    /** What that way out is called, where it is not Tables. */
    leaveLabel?: string;
    /** What kind of table this is, where it is not an ordinary one. */
    place?: TablePlace;
  }

  let {
    status,
    attempt = 0,
    onRetry,
    signedIn = false,
    full = false,
    hasBoard = true,
    onLeave,
    leaveLabel = SIGNED_IN_RETURN_LINK.label,
    place = ORDINARY_TABLE,
  }: Props = $props();

  const banner = $derived(connectionBanner(status, attempt, signedIn, full, hasBoard, place));
  const asCard = $derived(!hasBoard && dialingStopped(status));
  // The card's one filled button. Trying again rarely finds a missing
  // table, so only a seat to go back to outranks the way out.
  const retryLeads = $derived(status === "seat_elsewhere");
  // #2995: "Reconnected" is only true after a drop. A fresh table goes
  // connecting to connected and has nothing to be reconnected from, so
  // the connected line stays silent until the status has been stale.
  //
  // GameClient.status starts as "disconnected" before connect() dials,
  // and the route mounts this component in that state. That pristine
  // "disconnected" is not a drop, so it only counts once the client has
  // left it (dialled at least once).
  let dialed = false;
  let dropped = $state(false);
  $effect.pre(() => {
    if (status !== "disconnected") dialed = true;
    if (
      status === "reconnecting" ||
      dialingStopped(status) ||
      (status === "disconnected" && dialed)
    ) {
      dropped = true;
    }
  });
  const announcement = $derived(
    status === "connected" && !dropped
      ? ""
      : connectionAnnouncement(status, attempt, signedIn, place),
  );

  function follow(e: MouseEvent, link: BannerLink): void {
    if (!link.replace || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
    e.preventDefault();
    navigate(link.href, { replace: true });
  }

  // S11.5 animations toggle, same gate the rest of the board uses: the
  // master switch AND the accessibility preference. When either is off
  // the dot still renders in its "attention" colour — the information
  // survives, the motion does not. The @media rule below is the belt
  // for a browser-level preference set after load.
  const animate = $derived($settings.animations.enabled && !$settings.accessibility.reduceMotion);
</script>

<!--
  The live region is mounted unconditionally, outside the {#if}. A
  region that appears at the same moment its content does may not be
  announced at all, and — more importantly — recovery has to be
  announced too. The banner tells a sighted player the table is back by
  vanishing; vanishing is silent, so this is the only thing that says
  it. The banner itself carries no live role, so nothing is read twice.
-->
<div class="sr-only" role="status" aria-live="polite" aria-atomic="true">{announcement}</div>

{#if banner}
  <!-- Tone as `class:` directives rather than an interpolated class
       name, so Svelte can see both rules are reachable and does not
       prune them as unused CSS. -->
  <div
    class="connection-banner"
    class:tone-retrying={banner.tone === "retrying"}
    class:tone-lost={banner.tone === "lost"}
    class:tone-ended={banner.tone === "ended"}
    class:as-card={asCard}
  >
    <span class="dot" class:animate aria-hidden="true"></span>
    <div class="copy">
      <strong class="headline">{banner.headline}</strong>
      {#if banner.detail}<span class="detail">{banner.detail}</span>{/if}
    </div>
    <div class="actions">
      {#if banner.retryLabel && onRetry}
        <button type="button" class="act retry" class:lead={retryLeads} onclick={() => onRetry?.()}
          >{banner.retryLabel}</button
        >
      {/if}
      {#if banner.link}
        {@const link = banner.link}
        {#if banner.also}
          <a class="act also" href={banner.also.href}>{banner.also.label}</a>
        {/if}
        <a
          class="act leave"
          class:lead={!retryLeads}
          href={link.href}
          onclick={(e) => follow(e, link)}>{link.label}</a
        >
      {:else if onLeave}
        <button type="button" class="act leave" onclick={() => onLeave?.()}>{leaveLabel}</button>
      {/if}
    </div>
  </div>
{/if}

<style>
  .sr-only {
    position: absolute;
    width: 1px;
    height: 1px;
    margin: -1px;
    padding: 0;
    overflow: hidden;
    clip: rect(0, 0, 0, 0);
    white-space: nowrap;
    border: 0;
  }

  .connection-banner {
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    /* Above the board and its overlays, below the DEV badge (9999) —
       knowing you are on dev still outranks everything. */
    z-index: 900;
    display: flex;
    align-items: center;
    gap: 0.75rem;
    padding: 0.55rem 1rem;
    background: var(--bg-1, #0b1220);
    color: var(--fg, #e8eef9);
    border-bottom: 2px solid var(--tone-color);
    box-shadow: var(--shadow-sm, 0 2px 8px rgba(0, 0, 0, 0.45));
    font-size: 0.86rem;
    line-height: 1.3;
  }

  .tone-retrying {
    --tone-color: var(--accent, #ffd07a);
  }

  .tone-lost {
    --tone-color: var(--danger, #ff6b6b);
  }

  .tone-ended {
    --tone-color: var(--danger, #ff6b6b);
  }

  .dot {
    flex: none;
    width: 0.6rem;
    height: 0.6rem;
    border-radius: 50%;
    background: var(--tone-color);
  }

  /* Gated in markup by the S11.5 animations toggle, as the command-bar
     pill is. The class is only applied when motion is allowed. */
  .dot.animate {
    animation: connection-pulse 1.2s var(--ease, ease-in-out) infinite;
  }

  @keyframes connection-pulse {
    0%,
    100% {
      opacity: 1;
    }
    50% {
      opacity: 0.25;
    }
  }

  .copy {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: 0.15rem 0.5rem;
    min-width: 0;
  }

  .headline {
    color: var(--tone-color);
    font-weight: 700;
  }

  .detail {
    opacity: 0.9;
  }

  .actions {
    flex: none;
    display: flex;
    gap: 0.5rem;
    margin-left: auto;
  }

  .act {
    box-sizing: border-box;
    padding: 0.3rem 0.8rem;
    border: 1px solid var(--tone-color);
    border-radius: var(--radius, 8px);
    background: transparent;
    color: var(--tone-color);
    font: inherit;
    font-weight: 600;
    cursor: pointer;
    text-decoration: none;
    display: inline-flex;
    align-items: center;
    justify-content: center;
  }

  .act:hover,
  .act:focus-visible {
    background: color-mix(in srgb, var(--tone-color) 18%, transparent);
  }

  .as-card {
    top: 50%;
    left: 50%;
    right: auto;
    transform: translate(-50%, -50%);
    box-sizing: border-box;
    width: min(26rem, calc(100vw - 2rem));
    flex-direction: column;
    align-items: stretch;
    gap: 1rem;
    padding: 1.4rem;
    background: var(--surface);
    border: 1px solid var(--border-strong);
    border-radius: var(--radius-lg);
    font-size: 0.94rem;
    line-height: 1.45;
  }
  .as-card .dot {
    display: none;
  }
  .as-card .copy {
    flex-direction: column;
    gap: 0.4rem;
  }
  .as-card .headline {
    color: var(--fg);
    font-size: 1.15rem;
  }
  .as-card .actions {
    margin-left: 0;
  }
  .as-card .act {
    min-height: 40px;
    border-color: var(--border-strong);
    color: var(--fg);
  }
  .as-card .lead {
    background: var(--accent);
    border-color: var(--accent);
    color: var(--accent-fg);
  }

  @media (max-width: 640px) {
    .connection-banner {
      flex-wrap: wrap;
    }
    .copy {
      flex: 1 1 0;
    }
    .connection-banner:not(.as-card) .actions {
      flex-basis: 100%;
      justify-content: flex-end;
    }
    .act {
      min-height: 40px;
    }
  }

  /* Belt to the settings toggle's braces, for a preference the browser
     learns about after this component mounted. */
  @media (prefers-reduced-motion: reduce) {
    .dot.animate {
      animation: none;
    }
  }
</style>
