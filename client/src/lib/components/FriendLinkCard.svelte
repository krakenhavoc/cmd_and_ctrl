<script lang="ts">
  // FriendLinkCard — "Your friend link" on #/friends (ADR 0213 slice 7):
  // a link anyone can use to send you a friend request without having
  // shared a table with you. Copy my friend link makes one the first time
  // and copies it; the server keeps only a fingerprint, so this browser
  // remembers the last one it made (lib/friends.ts rememberedLink) and
  // copies it again while it is live. Make a new link replaces it, and the
  // old one stops working at once; Turn off ends it.
  import { onMount } from "svelte";
  import {
    clearFriendLink,
    fetchFriendLink,
    friendErrorLine,
    friendLinkURL,
    makeFriendLink,
    rememberLink,
    rememberedLink,
    type FriendLink,
  } from "../friends";
  import { L } from "../labels";

  let link = $state<FriendLink | null>(null);
  let busy = $state(false);
  let note = $state<{ ok: boolean; text: string; url?: string } | null>(null);

  onMount(async () => {
    try {
      link = await fetchFriendLink();
    } catch {
      link = null;
    }
  });

  async function copyText(url: string): Promise<boolean> {
    try {
      await navigator.clipboard.writeText(url);
      return true;
    } catch {
      return false;
    }
  }

  async function share(fresh: boolean): Promise<void> {
    if (busy) return;
    busy = true;
    note = null;
    try {
      let token = fresh ? null : rememberedLink(link?.link ? link.created_at : undefined);
      if (!token) {
        const made = await makeFriendLink();
        token = made.token ?? null;
        link = { link: true, created_at: made.created_at };
        rememberLink(token, made.created_at);
      }
      if (!token) throw new Error("no link");
      const url = friendLinkURL(token);
      note = (await copyText(url))
        ? { ok: true, text: "Copied. Anyone with it can send you a friend request." }
        : { ok: false, text: "Couldn’t copy. Copy it by hand:", url };
    } catch (err) {
      note = { ok: false, text: friendErrorLine(err) };
    } finally {
      busy = false;
    }
  }

  async function turnOff(): Promise<void> {
    if (busy) return;
    busy = true;
    note = null;
    try {
      await clearFriendLink();
      rememberLink(null);
      link = { link: false };
      note = { ok: true, text: "Your friend link is off. Nobody can use it any more." };
    } catch (err) {
      note = { ok: false, text: friendErrorLine(err) };
    } finally {
      busy = false;
    }
  }
</script>

{#if link}
  <section class="card" aria-labelledby="f-link">
    <h2 id="f-link">Your friend link</h2>
    <p class="hint">
      Give it to someone you haven’t played with yet, and they can send you a friend request. You
      still choose whether to accept. In the CMD & CTRL Discord, <code>/c2-friend</code> does the same.
    </p>
    <div class="acts">
      <button type="button" class="primary" disabled={busy} onclick={() => void share(false)}
        >{L.copyFriendLink}</button
      >
      {#if link.link}
        <button type="button" disabled={busy} onclick={() => void share(true)}
          >Make a new link</button
        >
        <button type="button" class="ghost" disabled={busy} onclick={() => void turnOff()}
          >Turn off</button
        >
      {/if}
    </div>
    {#if link.link}
      <p class="hint">A new link stops the old one working at once.</p>
    {/if}
    {#if note}
      <p class="note" class:bad={!note.ok} role={note.ok ? "status" : "alert"}>{note.text}</p>
      {#if note.url}
        <input class="link" type="text" readonly value={note.url} aria-label="Friend link" />
      {/if}
    {/if}
  </section>
{/if}

<style>
  .acts {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    margin: 8px 0;
  }
  .hint {
    color: var(--fg-muted);
    font-size: 0.88rem;
  }
  .note {
    margin: 6px 0 0;
    font-size: 0.9rem;
  }
  .bad {
    color: var(--fg);
  }
  .link {
    width: 100%;
    margin-top: 6px;
    font-family: var(--font-mono);
    font-size: 12px;
  }
</style>
