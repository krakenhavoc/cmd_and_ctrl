<script lang="ts">
  // DivideKeywordsModal — S82 GAP12, CR 601.2d: "Distribute the
  // sacrificed creature's keyword abilities among any number of other
  // target creatures" (Some Disassembly Required). Opens when such an
  // ability's targets are picked and there are two or more: one row per
  // keyword ability of the creature being sacrificed, each with a choice
  // of target, seeded round robin. Confirm is enabled only when every
  // ability goes to one target and every target has at least one — the
  // rules the engine's activation gate enforces (keywordDivisionProblem).
  //
  // One target needs no question (it takes them all). The answer rides
  // the SAME activate_ability as the targets, as `keyword_division`.
  // Back returns to the target picker with the picks intact.
  //
  // A sheet in the action dock, like DivideDamageModal: Enter confirms,
  // Escape goes Back.

  import {
    keywordDivisionProblem,
    roundRobinKeywords,
    type KeywordDivision,
  } from "../../keywordDivision";
  import type { KeywordAbilityView } from "../../protocol";
  import { cancelAction, confirmAction } from "../../dock";
  import { L } from "../../labels";
  import DockSheet from "./DockSheet.svelte";

  interface Props {
    // The ability's source, for the title. Null closes the modal.
    sourceName: string | null;
    // The sacrificed creature's keyword abilities.
    abilities: KeywordAbilityView[];
    // The picks, in the order they were picked, with a display name.
    targets: { id: string; name: string }[];
    // #8885: a trigger's targets are a `choice` in the dock, which outranks
    // a `flow`. The sheet that follows them has to rank with them, or it
    // opens and is never drawn.
    rank?: "choice" | "flow";
    onConfirm: (division: KeywordDivision) => void;
    onCancel: () => void;
  }

  const { sourceName, abilities, targets, rank = "flow", onConfirm, onCancel }: Props = $props();

  let division = $state<KeywordDivision>({});

  // Reseed whenever a different set of picks or abilities opens it.
  let lastKey: string | null = null;
  $effect(() => {
    const key =
      sourceName === null
        ? null
        : `${abilities.map((k) => k.id).join(",")}|${targets.map((t) => t.id).join(",")}`;
    if (key !== lastKey) {
      lastKey = key;
      division =
        key === null
          ? {}
          : roundRobinKeywords(
              abilities,
              targets.map((t) => t.id),
            );
    }
  });

  const ids = $derived(targets.map((t) => t.id));
  const problem = $derived(keywordDivisionProblem(abilities, ids, division));

  function give(ability: string, target: string): void {
    division = { ...division, [ability]: target };
  }

  function confirm(): void {
    if (sourceName === null || problem !== null) return;
    onConfirm({ ...division });
  }
</script>

{#if sourceName !== null}
  <DockSheet
    {rank}
    label={L.divideKeywordsOf(sourceName)}
    width={480}
    sheetKey={`divide-keywords:${abilities.map((k) => k.id).join(",")}:${ids.join(",")}`}
    primary={confirmAction("Confirm", confirm, { disabled: problem !== null })}
    secondary={[cancelAction(onCancel, "Back")]}
  >
    <p class="prompt-hint">
      Give each keyword ability to one target. Each target gets at least one.
    </p>
    <ul class="rows">
      {#each abilities as k (k.id)}
        <li class="row">
          <span class="name">{k.label}</span>
          <select
            class="pick"
            aria-label={`target for ${k.label}`}
            value={division[k.id] ?? ""}
            onchange={(e) => give(k.id, (e.currentTarget as HTMLSelectElement).value)}
          >
            {#each targets as t (t.id)}
              <option value={t.id}>{t.name}</option>
            {/each}
          </select>
        </li>
      {/each}
    </ul>
    <p class="status" class:bad={problem !== null} aria-live="polite">
      {problem ?? `${abilities.length} divided among ${targets.length}`}
    </p>
  </DockSheet>
{/if}

<style>
  .rows {
    list-style: none;
    margin: 0;
    padding: 0;
    display: flex;
    flex-direction: column;
    gap: 6px;
  }
  .row {
    display: flex;
    align-items: center;
    gap: 10px;
    font-size: 14px;
  }
  .name {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    color: var(--fg);
  }
  .pick {
    flex: 1;
    min-width: 0;
    font-size: 14px;
  }
  .status {
    font-size: 12px;
    color: var(--mint);
    margin: 8px 0 0;
  }
  .status.bad {
    color: var(--danger);
  }
</style>
