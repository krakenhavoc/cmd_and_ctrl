<script lang="ts">
  // FriendLinkCard — "Your friend link" on #/friends (ADR 0213 slice 7):
  // a link anyone can use to send you a friend request without having
  // shared a table with you. Copy my friend link makes one the first time
  // and copies it; the server keeps only a fingerprint, so this browser
  // remembers the last one it made (lib/friends.ts rememberedLink) and
  // copies it again while it is live. A live link this browser can't copy
  // was made somewhere else: Copy says so and never replaces it (#9171).
  // Make a new link replaces it, and the old one stops working at once;
  // Turn off ends it.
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
  // The link made since the page opened, for a browser that stores nothing.
  let made: FriendLink | null = null;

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

  /** The live link's token, where this browser has it. */
  function tokenFor(l: FriendLink | null): string | null {
    if (!l?.link || !l.created_at) return null;
    if (made?.token && made.created_at === l.created_at) return made.token;
    return rememberedLink(l.created_at);
  }

  function say(token: string, copied: boolean): void {
    note = copied
      ? { ok: true, text: "Copied. Anyone with it can send you a friend request." }
      : { ok: false, text: "Couldn’t copy. Copy it by hand:", url: friendLinkURL(token) };
  }

  async function makeAndCopy(): Promise<void> {
    made = await makeFriendLink();
    if (!made.token) throw new Error("no link");
    link = { link: true, created_at: made.created_at };
    rememberLink(made.token, made.created_at);
    say(made.token, await copyText(friendLinkURL(made.token)));
  }

  async function copyLive(): Promise<void> {
    // Copied before asking the server, because Safari only lets a page
    // write to the clipboard straight after the press.
    const token = tokenFor(link);
    const copied = token !== null && (await copyText(friendLinkURL(token)));
    // The card may be out of date: the link could have been made, replaced
    // or turned off on another device since it was read.
    try {
      link = await fetchFriendLink();
    } catch (err) {
      if (!token) throw err;
    }
    const live = tokenFor(link);
    if (live) {
      say(live, live === token ? copied : await copyText(friendLinkURL(live)));
    } else if (!link?.link) {
      await makeAndCopy();
    } else if (token) {
      note = {
        ok: false,
        text: `The link you made here has stopped working, because a newer one was made on another device. ${L.makeNewShareLink} gives you a fresh one and stops that one.`,
      };
    } else {
      note = {
        ok: false,
        text: `Your friend link was made on another device, so it can’t be shown again here. ${L.makeNewShareLink} gives you a fresh one and stops the old one.`,
      };
    }
  }

  async function share(fresh: boolean): Promise<void> {
    if (busy) return;
    busy = true;
    note = null;
    try {
      await (fresh ? makeAndCopy() : copyLive());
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
          >{L.makeNewShareLink}</button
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
