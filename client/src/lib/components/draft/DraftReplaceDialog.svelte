<script lang="ts">
  // DraftReplaceDialog — asked before a new draft ends one that other
  // people are in (#9237). The server refuses such a create and names the
  // draft (`draft_running`), so this shows its word, not the page's guess.
  import { dialogFocus } from "../../dialogFocus";
  import type { DraftRunning } from "../../draft";
  import { L } from "../../labels";
  import ModalLayer from "../ModalLayer.svelte";

  interface Props {
    running: DraftRunning;
    onreplace: () => void;
    onclose: () => void;
  }
  const { running, onreplace, onclose }: Props = $props();

  function onKey(e: KeyboardEvent): void {
    if (e.key === "Escape") {
      e.preventDefault();
      onclose();
    }
  }
</script>

<svelte:window onkeydown={onKey} />

<ModalLayer />

<div
  class="prompt-backdrop"
  role="presentation"
  onclick={(e) => e.target === e.currentTarget && onclose()}
>
  <div
    class="prompt-modal"
    role="dialog"
    aria-modal="true"
    aria-label={L.draftReplaceDialog}
    use:dialogFocus={"button.ghost"}
  >
    <h2 class="prompt-title">End “{running.name}”?</h2>
    <p class="what">
      You created that draft, and {running.others === 1
        ? "1 other person is"
        : `${running.others} other people are`} in it. You can have one draft going at a time, so creating
      this one ends that one for everyone.
    </p>
    <div class="prompt-foot">
      <button type="button" class="ghost" onclick={onclose}>{L.draftReplaceKeep}</button>
      <button type="button" class="danger" onclick={onreplace}>{L.draftReplaceConfirm}</button>
    </div>
  </div>
</div>

<style>
  .prompt-modal {
    width: min(480px, calc(100vw - 32px));
  }
  .prompt-title {
    overflow-wrap: anywhere;
  }
  .what {
    margin: 0;
    font-size: 13.5px;
    line-height: 1.5;
  }
  .prompt-foot {
    flex-wrap: wrap;
  }
</style>
