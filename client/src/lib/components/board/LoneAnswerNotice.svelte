<script lang="ts">
  // LoneAnswerNotice — the dock's short notice after a prompt with one
  // answer was answered for the viewer (#9902): "Necrogoyf: Llanowar
  // Elves, your only choice". A status, not a question: a `step`
  // request, so it takes no keys and blocks nothing, and any other
  // request outranks it. It stays about six seconds. There is no Undo:
  // the answer was the only legal one.
  import { onDestroy } from "svelte";

  import DockRequest from "./DockRequest.svelte";
  import {
    LONE_CARD_SET_NOTICE_MS,
    loneCardSetNotice,
    loneCardSetNoticeRequest,
  } from "../../loneCardSet";

  let timer: ReturnType<typeof setTimeout> | null = null;
  function clearTimer(): void {
    if (timer) clearTimeout(timer);
    timer = null;
  }

  $effect(() => {
    if (!$loneCardSetNotice) return;
    clearTimer();
    timer = setTimeout(() => {
      loneCardSetNotice.set(null);
      timer = null;
    }, LONE_CARD_SET_NOTICE_MS);
  });
  onDestroy(() => {
    clearTimer();
    loneCardSetNotice.set(null);
  });

  const request = $derived(
    $loneCardSetNotice ? loneCardSetNoticeRequest($loneCardSetNotice.text) : null,
  );
</script>

{#if request}
  <DockRequest {request} />
{/if}
