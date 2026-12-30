<script lang="ts">
  // CommandStrip — another seat's command zone, beside that seat's hand
  // (#2349). Your own commanders sit in the castable strip beside your
  // hand (ExileStrip, #2202), where you cast or drag them; this is the
  // same place on everyone else's board, so every player's commander is
  // where their hand is. It replaced the command zone tile in the pile
  // rail, the only place an opponent's commander was face up.
  //
  // View only. Each card is the seat's command-zone card, face up, with
  // the hover zoom every Card has and a "+N" commander tax badge (CR
  // 903.8) read off the server's commander_casts. A click opens the
  // command zone browser, as the tile's did. The group carries the
  // tile's accessible name, `<name> command zone, N card(s)`, which the
  // e2e suite and the tutorial's resolver read. Renders nothing for an
  // empty command zone.
  import type { PlayerView } from "../../protocol";
  import { commandTaxBadge } from "../../castStrip";
  import { openZoneBrowser } from "../../zoneBrowser";
  import { L } from "../../labels";
  import { pairCommandCards, signatureOathbreakerName } from "../../signaturePairing";
  import Card from "./Card.svelte";

  interface Props {
    seat: Pick<PlayerView, "id" | "name" | "command" | "commander_casts">;
    // A SeatSummary's row: smaller cards, no hand beside them.
    compact?: boolean;
    // ADR 0120 as amended 2026-10-18 (call 10): a group of the expanded
    // overlay's back row, labelled like the zones beside it and drawn at
    // the size the panel gives it (--strip-h, set by PlayerPanel).
    row?: boolean;
  }

  const { seat, compact = false, row = false }: Props = $props();

  // #10199: a partner deck's signature spell sits beside its own
  // Oathbreaker, and says whose it is.
  const cards = $derived(pairCommandCards(seat.command?.cards ?? []));

  function browse(): void {
    openZoneBrowser({ zoneKind: "command", ownerID: seat.id, ownerName: seat.name });
  }
</script>

{#if cards.length > 0}
  <div
    class="command-strip"
    class:compact
    class:row
    style:--strip-cards={cards.length}
    role="group"
    aria-label={L.commandZone(seat.name, seat.command?.count ?? cards.length)}
  >
    {#if row}
      <span class="row-label" aria-hidden="true" data-dice-avoid>
        <span class="row-name">Command</span><span class="row-count">{cards.length}</span>
      </span>
    {/if}
    {#each cards as card (card.instance_id)}
      {@const tax = commandTaxBadge(card, seat.commander_casts?.[card.instance_id])}
      {@const sigFor = signatureOathbreakerName(card, cards)}
      <!-- S10-03: a commander kept secret until its first cast (Command
           From the Shadows) reaches other seats as a nameless back. -->
      <div
        class="slot"
        title={card.known_by_you === false
          ? "Secret commander · command zone"
          : card.is_signature_spell
            ? `${card.name} · ${sigFor ? L.signatureSpellFor(sigFor) : L.signatureSpellBadge} · command zone`
            : `${card.name} · command zone`}
        data-signature-for={sigFor}
      >
        <Card {card} signatureFor={sigFor} onClick={browse} />
        {#if tax}
          <span class="tax-badge" title={tax.title}>{tax.text}</span>
        {/if}
      </div>
    {/each}
  </div>
{/if}

<style>
  /* Beside a face-down hand that peeks a third of a card, a commander
     at that size is a sliver, so it is drawn whole at 42% of a creature
     card, and the hover zoom does the rest. PlayerPanel's opponent
     sizing counts that height (H = 1.92h + ~64px), so the creatures
     above still fit. The size is read off the panel's --card-h into
     --strip-h here and handed to the Card one element down: a custom
     property that names itself is invalid. */
  .command-strip {
    --strip-h: calc(var(--card-h, 130px) * 0.42);
    flex: none;
    display: flex;
    gap: 4px;
    align-self: flex-end;
    padding: 0 2px 2px;
  }
  .command-strip.compact {
    --strip-h: 56px;
    align-self: center;
    padding: 0;
  }
  /* A back-row group in the expanded overlay: the zone rows' padding
     and label (BattlefieldRow's .row and .row-label), so it reads as one
     of them. */
  .command-strip.row {
    position: relative;
    align-self: flex-start;
    gap: 8px;
    padding: 18px 6px 6px;
    /* As much as a zone other than the lands asks for (PlayerPanel's
       #4087 min-width), so its label shows. */
    min-width: 72px;
    box-sizing: border-box;
  }
  /* #4122: never wider than the group. With small cards (a short
     overlay) "Command 1" is wider than one commander, and an absolute
     label past the group's edge was scroll overflow in the back row,
     which then scrolled sideways. A long label ends in "…", as the
     zones' labels do (BattlefieldRow). */
  .row-label {
    position: absolute;
    top: 1px;
    left: 6px;
    display: inline-flex;
    align-items: baseline;
    gap: 6px;
    max-width: calc(100% - 12px);
    font-family: var(--font-ui);
    font-size: 11px;
    letter-spacing: 0.01em;
    color: var(--fg-muted);
    font-weight: 600;
    white-space: nowrap;
    pointer-events: none;
  }
  .row-name {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .row-count {
    flex: none;
    font-family: var(--font-mono);
    font-size: 10px;
    font-weight: 600;
    color: var(--fg-muted);
    background: var(--overlay);
    border-radius: 999px;
    padding: 0 6px;
    line-height: 16px;
  }
  .slot {
    --card-h: var(--strip-h);
    --card-w: calc(var(--strip-h) * 5 / 7);
    position: relative;
    width: var(--card-w);
    height: var(--card-h);
    border-radius: 6px;
    box-shadow: 0 0 0 1px var(--accent-line);
  }
  .tax-badge {
    position: absolute;
    top: 3px;
    right: 3px;
    background: rgba(8, 7, 6, 0.9);
    color: var(--accent-strong);
    font-family: var(--font-mono);
    font-size: 9px;
    font-weight: 700;
    padding: 1px 5px;
    border-radius: 999px;
    border: 1px solid var(--accent-line);
    pointer-events: none;
  }
</style>
