<script lang="ts">
  // PickDropNote: the picks a cost sheet holds, kept to what is still there
  // (#9500). A picked card that has gone is unpicked, and the sheet says which
  // one; the other picks stay. The note goes with the next pick. A pick that
  // is still on the board but not in this list is unpicked without a word: the
  // sheet moved on to another cost.
  import { getContext } from "svelte";
  import { L } from "../../labels";
  import { PLACE_OF, samePlace, type Place, type PlaceOf } from "../../pendingAnnouncement";
  import type { CardView } from "../../protocol";
  import { keepAvailablePicks } from "../../sacrificeCost";

  interface Props {
    chosen: string[];
    options: readonly CardView[];
  }

  let { chosen = $bindable(), options }: Props = $props();

  const placeOf = getContext<PlaceOf | undefined>(PLACE_OF);
  const places = new Map<string, Place | null>();
  let note = $state<string | null>(null);
  let noteFor = "";
  $effect(() => {
    const kept = keepAvailablePicks(
      chosen,
      options.map((c) => c.instance_id),
    );
    for (const id of kept) if (placeOf && !places.has(id)) places.set(id, placeOf(id));
    if (kept !== chosen) {
      const gone = chosen.filter(
        (id) => !kept.includes(id) && places.get(id) && !samePlace(places.get(id), placeOf?.(id)),
      );
      if (gone.length > 0) note = L.picksGone(...gone.map((id) => places.get(id)!.name));
      noteFor = kept.join();
      chosen = kept;
    } else if (chosen.join() !== noteFor) {
      note = null;
    }
  });
</script>

<p class="prompt-hint" role="status">{note ?? ""}</p>

<style>
  p {
    margin: 0 0 10px;
  }

  p:empty {
    margin: 0;
  }
</style>
