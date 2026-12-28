<script lang="ts">
  // The sideboarding screen with the held choice wired as Game.svelte does.
  import SideboardingSheet from "../components/board/SideboardingSheet.svelte";
  import { PlayFirstPick } from "../playFirstPick.svelte";
  import type { MatchPoolView, MatchView, PlayerView } from "../protocol";

  const {
    match,
    pool,
    seats,
    live,
    send,
  }: {
    match: MatchView;
    pool: MatchPoolView;
    seats: PlayerView[];
    live: boolean;
    send: (playFirst: boolean) => void;
  } = $props();

  const pick = new PlayFirstPick(
    () => ({ match, seat: 1, live }),
    (first) => send(first),
  );
</script>

<SideboardingSheet
  {match}
  sideboarding={match.sideboarding!}
  {pool}
  {seats}
  viewerSeat={1}
  connected={live}
  playFirst={pick.playFirst}
  playFirstUnsent={pick.unsent}
  onSetDeck={() => {}}
  onChoosePlayFirst={(first) => pick.choose(first)}
  onReady={() => {}}
  onConcedeMatch={() => {}}
  onHide={() => {}}
/>
