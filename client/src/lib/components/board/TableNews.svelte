<script lang="ts">
  // TableNews: reads out attackers coming at you, your permanents leaving, a
  // player leaving and a new monarch (#9270). What is said, and when, is
  // lib/tableNews.ts; this holds the tracker and the live region.

  import { onDestroy, untrack } from "svelte";
  import type { GameView } from "../../protocol";
  import { NEWS_HOLD_MS, emptyNewsTracker, trackNews } from "../../tableNews";

  interface Props {
    view: GameView;
    viewerID: string | null;
    // Changing this primes the tracker on the next frame, as on a first
    // frame (Game.svelte's beatsPrimeKey: a reconnect, a replay toggle).
    beatsPrimeKey?: string;
  }
  const { view, viewerID, beatsPrimeKey = "" }: Props = $props();

  let tracker = emptyNewsTracker();
  let reprimeNext = false;
  let timer: ReturnType<typeof setTimeout> | undefined;
  let news = $state({ key: 0, text: "" });

  // Declared before the frame effect, so a key and a view that change
  // together prime that frame.
  $effect(() => {
    void beatsPrimeKey;
    reprimeNext = true;
  });

  $effect(() => {
    const res = trackNews(
      tracker,
      view,
      untrack(() => viewerID),
      reprimeNext,
    );
    reprimeNext = false;
    tracker = res.tracker;
    if (!res.text) return;
    news = { key: untrack(() => news.key) + 1, text: res.text };
    clearTimeout(timer);
    timer = setTimeout(() => (news.text = ""), NEWS_HOLD_MS);
  });

  onDestroy(() => clearTimeout(timer));
</script>

<!-- Always mounted, so a screen reader is already listening. Keyed, so the
     same attack two turns running is read twice. -->
<p class="sr-only" role="status" aria-live="polite" aria-atomic="true" data-table-news>
  {#key news.key}<span>{news.text}</span>{/key}
</p>

<style>
  .sr-only {
    position: absolute;
    width: 1px;
    height: 1px;
    padding: 0;
    margin: -1px;
    overflow: hidden;
    clip: rect(0, 0, 0, 0);
    white-space: nowrap;
    border: 0;
  }
</style>
