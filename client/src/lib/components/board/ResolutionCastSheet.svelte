<script lang="ts">
  // ResolutionCastSheet is "copy it. You may cast the copy" (#2947,
  // CR 707.12, CR 608.2g): an effect made copies of cards and you may
  // cast any of them while it is still resolving. Nobody gets priority
  // until you are done, so the sheet stays up until you have cast the
  // ones you want, or said you cast no more.
  //
  // The server lists every way of casting each copy as this seat's legal
  // moves, each naming the prompt (`resolution_cast`): the copy with each
  // legal set of targets, modes and X, at its offer's price. The sheet
  // shows the copies and those moves, and sends the one picked exactly as
  // the server wrote it. "Don't cast" is always there and always legal.
  //
  // #4243: cascade's and discover's cast is the same prompt over the one
  // card they exiled (CR 702.85a, CR 701.57a), not a copy, and since #4250
  // so are rebound's, suspend's and madness's, the exile-until shape's, the
  // paid "if you don't" cast's (Chandra, Torch of Defiance) and the
  // free-or-hand offers' (Ziatora's Envoy, Beseech the Mirror). The server
  // names the keyword (`may_cast_keyword`) and the words of the decline
  // (`decline_label`: "Put it on the bottom", "Leave it in exile", ...),
  // and the sheet speaks in those terms (keywordCastWords).
  //
  // #4250, part 2: an effect's own "you may cast it" is the same sheet,
  // under `hand_cast`, `free_cast` or `paid_cast`, often over several real
  // cards at once (Etali's exiled cards, a hand for Buster Sword). With more
  // than one on offer the heading names "a spell from among them" rather
  // than the first card.
  //
  // #4697: Ziatora's Envoy's offer over a card with more than one answer
  // (`play_or_free_or_hand`: a Town, a modal DFC with a spell face and a
  // land face, a pathway) is this sheet too. Its moves are a land play of
  // each face that can be played and the free cast of each spell face that
  // fits, so the sheet says "play or cast" and lists them.

  import type { ActionType, GameView, LegalMoveView } from "../../protocol";
  import Card from "./Card.svelte";
  import { confirmAction } from "../../dock";
  import { keywordCastWords } from "../../mayCast";
  import { distinctCastLabels } from "../../castLineLabels";
  import DockSheet from "./DockSheet.svelte";

  interface Props {
    snap: GameView;
    viewerID: string | null;
    sendAction: (type: ActionType, params?: unknown, player?: string) => void;
  }

  const { snap, viewerID, sendAction }: Props = $props();

  const active = $derived(
    viewerID
      ? (snap.pending_choices?.find(
          (c) => c.kind === "resolution_cast" && c.chooser === viewerID,
        ) ?? null)
      : null,
  );
  const copies = $derived(active?.options ?? []);
  const source = $derived(active?.reason || "The effect");
  // A keyword's offer is one real card, not a copy of one.
  const declineLabel = $derived(active?.decline_label || "Don't cast");
  const words = $derived(keywordCastWords(active?.may_cast_keyword, active?.decline_label));

  // The moves for this prompt, the server's labels without the prompt's
  // own name in front of each.
  const moves = $derived(
    active ? (snap.legal_moves ?? []).filter((m) => m.resolution_cast === active.id) : [],
  );
  const casts = $derived(moves.filter((m) => m.type !== "resolve_choice"));
  const decline = $derived(moves.find((m) => m.type === "resolve_choice") ?? null);
  // S82 #5458: "casts it … if able" — while a cast exists the server
  // offers no decline, and the sheet shows none.
  const must = $derived(!!active?.must_cast);
  const canDecline = $derived(!must || casts.length === 0);

  function moveLabel(m: LegalMoveView): string {
    const prefix = `${source}: `;
    return m.label.startsWith(prefix) ? m.label.slice(prefix.length) : m.label;
  }

  // #4709: two lines whose targets share a name (a creature and its token
  // copy) would read the same; their labels say which is which.
  const castLabels = $derived(distinctCastLabels(casts, moveLabel, snap, viewerID));

  function send(m: LegalMoveView): void {
    sendAction(m.type as ActionType, m.params, m.player);
  }

  function sendDecline(): void {
    // The always-legal answer, written here when the server's move has
    // not arrived yet: the prompt's id and no cards.
    if (decline) send(decline);
    else if (active) sendAction("resolve_choice", { choice_id: active.id, card_ids: [] });
  }

  const primary = $derived(
    casts.length === 1
      ? confirmAction(moveLabel(casts[0]), () => send(casts[0]))
      : casts.length === 0
        ? confirmAction(declineLabel, sendDecline, { enter: false })
        : null,
  );
  const secondary = $derived(
    casts.length > 0 && canDecline
      ? [{ id: "decline", label: declineLabel, onPress: sendDecline }]
      : [],
  );
  // What the heading and the hint call the card on offer: its name, or
  // the keyword's word for several.
  const subject = $derived(
    copies.length > 1 && words?.many ? words.many : (copies[0]?.name ?? "it"),
  );
  // #4697: "play or cast" for an offer that also takes a land play.
  const verb = $derived(words?.verb ?? "cast");
  const hintLead = $derived(
    must
      ? `You must ${verb} ${subject} now if you can.`
      : `${verb.charAt(0).toUpperCase()}${verb.slice(1)} ${subject} now, or don't.`,
  );
  const heading = $derived(
    words
      ? `${source}: you ${must ? "" : "may "}${verb} ${subject} ${words.how}${must ? " if able" : ""}`
      : `${source}: you may cast ${copies.length === 1 ? `the copy of ${copies[0].name}` : "the copies"}`,
  );
</script>

{#if active}
  <DockSheet
    rank="choice"
    label={heading}
    src={words?.src ?? "CR 707.12"}
    width={560}
    sheetKey={`resolution-cast:${active.id}:${copies.length}`}
    {primary}
    {secondary}
  >
    <p class="prompt-hint">
      {#if words}
        {source} is still resolving. {hintLead} If you {must ? "can't" : "don't"}, {words.ifNot}.
      {:else}
        {source} is still resolving. Cast {copies.length === 1 ? "the copy" : "any of the copies"} now,
        or don't. A copy you don't cast stops existing.
      {/if}
    </p>
    <div class="body">
      {#if copies.length > 0}
        <div class="cards">
          {#each copies as card (card.instance_id)}
            <div class="card"><Card {card} /></div>
          {/each}
        </div>
      {/if}
      {#if casts.length > 1}
        <ul class="casts" aria-label="Ways to cast them">
          {#each casts as m, i (i)}
            <li>
              <button type="button" class="cast" onclick={() => send(m)}>
                {castLabels[i]}
              </button>
            </li>
          {/each}
        </ul>
      {:else if casts.length === 0 && decline}
        <p class="prompt-hint">
          There is no way to {verb + (copies.length === 1 ? " it" : " them")} now.
        </p>
      {/if}
    </div>
  </DockSheet>
{/if}

<style>
  .body {
    display: flex;
    gap: 12px;
    align-items: flex-start;
  }
  .cards {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    flex: 0 0 auto;
    max-width: 50%;
  }
  .card {
    width: 120px;
  }
  .casts {
    display: flex;
    flex-direction: column;
    gap: 6px;
    flex: 1;
    max-height: 320px;
    overflow-y: auto;
    list-style: none;
    margin: 0;
    padding: 0;
  }
  .cast {
    width: 100%;
    text-align: left;
  }
</style>
