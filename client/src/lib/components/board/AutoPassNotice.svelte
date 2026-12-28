<script lang="ts">
  // AutoPassNotice — the dock's short chip after the client passed
  // priority for the viewer (#3343): "Passed for you: nothing to respond
  // with", with a one-tap Undo while the existing undo would take the
  // pass back. A status, not a question: a `step` request, so it takes
  // no keys and blocks nothing, and any other request outranks it. It
  // stays about six seconds.
  //
  // Game.svelte hands it each automatic pass as a new `notice` object;
  // the rules for the wording and for when Undo is offered live in
  // lib/passReason.ts. Undo is the ordinary `undo` action: same budget,
  // same stack gates, nothing new on the server.
  //
  // #9320: when auto-pass stops the viewer, that line goes at once and this
  // one says why, "Stopped: your End step pin", for as long as they are
  // stopped. Another step's row (the attack buttons) is never covered by it.
  import { onDestroy, untrack } from "svelte";

  import DockRequest from "./DockRequest.svelte";
  import { activeDockRequest, dockRequests } from "../../dock";
  import { L } from "../../labels";
  import {
    PASS_NOTICE_MS,
    passNoticeRequest,
    passNoticeUndoable,
    stopNoticeRequest,
    type PassNotice,
    type PassNoticeFacts,
  } from "../../passReason";

  interface Props {
    // The newest automatic pass, or null. A new object replaces the chip;
    // null after one takes it down (that pass was undone, #8909).
    notice: PassNotice | null;
    // autopassStopLine: why the viewer is stopped, "" for a stop that needs
    // no line, null when they are not stopped.
    stop?: string | null;
    // What passNoticeUndoable reads, as the frame on screen shows it.
    facts: PassNoticeFacts;
    // The frame id of an action the server refused (lastError.replyTo):
    // a refused pass was not made, so its chip goes away.
    refusedFrame: string | null;
    // False while a replay frame is on screen: a replay never notifies.
    live: boolean;
    onUndo: () => void;
  }
  let { notice, stop = null, facts, refusedFrame, live, onUndo }: Props = $props();

  let current = $state<PassNotice | null>(null);
  // The pass last shown, by its frame.
  let seen: string | null = null;
  let timer: ReturnType<typeof setTimeout> | null = null;

  function clearTimer(): void {
    if (timer) clearTimeout(timer);
    timer = null;
  }
  function dismiss(): void {
    current = null;
    clearTimer();
  }

  const stopped = $derived(stop !== null);
  $effect(() => {
    const n = notice;
    if (stopped) {
      seen = n?.frame ?? null;
      dismiss();
      return;
    }
    if ((n?.frame ?? null) === seen) return;
    seen = n?.frame ?? null;
    if (!n) {
      dismiss();
      return;
    }
    current = n;
    clearTimer();
    timer = setTimeout(dismiss, PASS_NOTICE_MS);
  });
  onDestroy(clearTimer);

  // A stop is read out once: the first line it shows. Once that line has
  // been covered (a pick, a prompt) or has changed (a pin set on this very
  // step), the rest of the stop is quiet. An action by the viewer starts a
  // new one.
  let spoken = $state<{ line: string; actionsSent: number; over: boolean } | null>(null);
  const showing = $derived(!!stop && $activeDockRequest?.label === L.autoPassNotice);
  $effect(() => {
    const sent = facts.actionsSent;
    const s = untrack(() => spoken);
    if (stop === null || (s && s.actionsSent !== sent)) spoken = null;
    else if (s === null) {
      if (showing) spoken = { line: stop, actionsSent: sent, over: false };
    } else if (!s.over && (!showing || stop !== s.line)) spoken = { ...s, over: true };
  });

  const otherRow = $derived(
    $dockRequests.some((r) => r.rank === "step" && r.label !== L.autoPassNotice),
  );
  const request = $derived.by(() => {
    if (live && stop !== null) {
      if (stop === "" || otherRow) return null;
      return stopNoticeRequest(stop, !spoken || (!spoken.over && spoken.line === stop));
    }
    if (!live || !current || refusedFrame === current.frame) return null;
    return passNoticeRequest(current, passNoticeUndoable(current, facts), () => {
      dismiss();
      onUndo();
    });
  });
</script>

{#if request}
  <DockRequest {request} />
{/if}
