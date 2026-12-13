<script lang="ts">
  // The host's two friends settings (ADR 0213 §8, slice 5), as a section
  // of the lobby's table settings: "Friends of the players can join" and
  // "Friends of the players can watch". Both are off by default, so a
  // table is invite-only unless its host opens it. Everyone who can see
  // the settings sees what they are; the host (or an admin) also gets
  // the boxes. The server enforces it all (PUT /games/{id}/friends).

  import type { GameMeta } from "../api";
  import { L } from "../labels";

  interface Props {
    game: GameMeta;
    // Host or admin (canManageTableFor).
    canManage: boolean;
    ontoggle: (change: { join?: boolean; watch?: boolean }) => void;
    busy?: boolean;
    error?: string | null;
  }

  const { game, canManage, ontoggle, busy = false, error = null }: Props = $props();

  const closed = $derived(game.state === "ended" || !!game.archived_at);
  const status = $derived(
    game.friends_join && game.friends_watch
      ? "Friends of the players can join an empty seat and watch, from their friends list."
      : game.friends_join
        ? "Friends of the players can join an empty seat from their friends list."
        : game.friends_watch
          ? "Friends of the players can watch from their friends list."
          : "Friends of the players can ask to join or watch; a seated player answers.",
  );
</script>

<section class="friends-access" aria-labelledby={`friends-access-${game.id}`}>
  <h3 id={`friends-access-${game.id}`}>Friends</h3>
  <p class="fa-status" data-testid="friends-access-status">{status}</p>

  {#if canManage}
    <label class="fa-toggle">
      <input
        type="checkbox"
        checked={game.friends_join === true}
        disabled={busy || (closed && !game.friends_join) || game.state !== "lobby"}
        onchange={(e) => ontoggle({ join: (e.currentTarget as HTMLInputElement).checked })}
      />
      <span>
        {L.friendsCanJoin}
        <span class="fa-sum"
          >A friend of anyone seated here takes an empty seat in one click, while the table is in
          the lobby.</span
        >
      </span>
    </label>
    <label class="fa-toggle">
      <input
        type="checkbox"
        checked={game.friends_watch === true}
        disabled={busy || (closed && !game.friends_watch)}
        onchange={(e) => ontoggle({ watch: (e.currentTarget as HTMLInputElement).checked })}
      />
      <span>
        {L.friendsCanWatch}
        <span class="fa-sum">They see only what any spectator sees.</span>
      </span>
    </label>
  {/if}
  {#if error}
    <p class="error" role="alert">{error}</p>
  {/if}
</section>

<style>
  .friends-access {
    margin-top: 1rem;
    padding-top: 0.75rem;
    border-top: 1px solid var(--border, rgba(127, 127, 127, 0.3));
  }
  h3 {
    margin: 0 0 0.35rem;
    font-size: 0.95rem;
  }
  .fa-status {
    margin: 0.25rem 0;
  }
  .fa-toggle {
    display: flex;
    align-items: flex-start;
    gap: 0.5rem;
    margin-top: 0.5rem;
  }
  .fa-sum {
    display: block;
    opacity: 0.75;
    font-size: 0.85em;
  }
</style>
