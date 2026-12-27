<script lang="ts">
  // FriendAdd — #/friends/add/<token> (ADR 0213 slice 7): a person's
  // friend link. Anyone they gave it to can send them a friend request
  // without having shared a table.
  //
  // Signed out, the page says one thing: sign in with Discord, and shows
  // nothing about whose link it is. Signed in, it shows the person and
  // Send a friend request (or where you already stand with them). Every
  // dead link (unknown, replaced, turned off, or a block either way) gets
  // the same line.
  import { onMount } from "svelte";
  import Page from "../lib/components/Page.svelte";
  import {
    addByFriendLink,
    friendErrorLine,
    outcomeLine,
    previewFriendLink,
    FRIENDS_HASH,
    type FriendLinkPreview,
  } from "../lib/friends";
  import { rememberInviteReturn } from "../lib/decksPage";
  import { L } from "../lib/labels";
  import { signedInUserID } from "../lib/myGames";
  import { LobbyApiError, session } from "../lib/session";

  interface Props {
    token: string;
  }
  const { token }: Props = $props();

  const DEAD = "This friend link doesn’t work any more. Ask for a new one.";

  const isPerson = $derived(
    signedInUserID($session) !== null && $session?.principal.role !== "admin",
  );

  let preview = $state<FriendLinkPreview | null>(null);
  let loading = $state(true);
  let dead = $state(false);
  let own = $state(false);
  let error = $state("");
  let done = $state("");
  let busy = $state(false);

  onMount(async () => {
    if (!isPerson) {
      loading = false;
      return;
    }
    try {
      preview = await previewFriendLink(token);
    } catch (err) {
      if (err instanceof LobbyApiError && err.status === 400) own = true;
      else if (err instanceof LobbyApiError && err.status === 404) dead = true;
      else error = friendErrorLine(err);
    } finally {
      loading = false;
    }
  });

  async function add(): Promise<void> {
    if (busy || !preview) return;
    busy = true;
    error = "";
    try {
      const res = await addByFriendLink(token);
      done = outcomeLine(res.outcome, preview.display_name);
    } catch (err) {
      if (err instanceof LobbyApiError && err.status === 404) dead = true;
      else error = friendErrorLine(err);
    } finally {
      busy = false;
    }
  }
</script>

<Page title="Add a friend" width="prose">
  {#if !isPerson}
    <div class="card note">
      <p>Sign in with Discord to add a friend.</p>
      <a
        class="btn primary"
        href="#/login"
        onclick={() => rememberInviteReturn(window.location.hash)}>Sign in with Discord</a
      >
    </div>
  {:else if loading}
    <p class="card note" role="status">Loading…</p>
  {:else if own}
    <div class="card note">
      <p>This is your own friend link. Give it to someone you want to add.</p>
      <a class="btn" href={FRIENDS_HASH}>Your friends</a>
    </div>
  {:else if dead}
    <div class="card note" role="alert">
      <p>{DEAD}</p>
      <a class="btn" href={FRIENDS_HASH}>Your friends</a>
    </div>
  {:else if preview}
    <div class="card note">
      <div class="who">
        {#if preview.avatar_url}
          <img class="avatar" src={preview.avatar_url} alt="" width="40" height="40" />
        {/if}
        <h2>{preview.display_name}</h2>
      </div>
      {#if done}
        <p role="status">{done}</p>
        <a class="btn" href={FRIENDS_HASH}>Your friends</a>
      {:else if preview.state === "friend"}
        <p>You’re already friends.</p>
        <a class="btn" href={FRIENDS_HASH}>Your friends</a>
      {:else if preview.state === "outgoing"}
        <p>Your friend request is waiting for an answer.</p>
        <a class="btn" href={FRIENDS_HASH}>Your friends</a>
      {:else}
        <p>
          {preview.state === "incoming"
            ? `${preview.display_name} already asked you. Saying yes makes you friends.`
            : `Send ${preview.display_name} a friend request. They choose whether to accept.`}
        </p>
        {#if error}<p class="bad" role="alert">{error}</p>{/if}
        <div class="acts">
          <button type="button" class="btn primary" disabled={busy} onclick={() => void add()}
            >{L.addByFriendLink}</button
          >
          <a class="btn ghost" href={FRIENDS_HASH}>Not now</a>
        </div>
      {/if}
    </div>
  {:else if error}
    <p class="card note" role="alert">{error}</p>
  {/if}
</Page>

<style>
  .who {
    display: flex;
    align-items: center;
    gap: 12px;
    margin-bottom: 8px;
  }
  .avatar {
    border-radius: 50%;
    object-fit: cover;
  }
  h2 {
    margin: 0;
    font-family: var(--font-display);
    font-size: 1.25rem;
  }
  .note p {
    margin: 0 0 12px;
  }
  .acts {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }
  .bad {
    color: var(--fg);
  }
</style>
