<script lang="ts">
  import { onMount } from "svelte";
  import { fetchTablemates, sendInviteDM } from "../api";
  import { community } from "../community";
  import {
    fetchFriends,
    friendErrorLine,
    inviteInApp,
    inviteSentLine,
    onlineFirst,
    presenceOf,
    type FriendsResponse,
    type Presence,
  } from "../friends";
  import { friendsPoll } from "../friendsPoll";
  import { L } from "../labels";
  import { LobbyApiError } from "../session";
  import { inviteSentMessage, tablemateSubtitle, type Tablemate } from "../tablemates";
  import { orderTablemates } from "../tableSetup";
  import Icon from "./Icon.svelte";
  import PresenceChip from "./PresenceChip.svelte";

  // TablematePicker is the Now card's Invite a friend (ADR 0213 §8,
  // slice 5; it was ADR 0051 decision 8's Invite by DM, S34 sub-PR 6):
  // your friends, online first, each with where they are, then the
  // people you have played with, and two deliveries:
  //
  //   - Invite in the app (POST /games/{id}/invites/friend): the person
  //     sees it in their friends drawer and joins with one click. It
  //     needs no bot, so it works on every server with a database.
  //   - Send a Discord DM (POST /games/{id}/invites/dm): the table's link
  //     by DM, where the server has a bot token (production only).
  //
  // Same shape as YourDecksPicker on purpose — radio list, one primary
  // button, inline result. It renders nothing when there is nobody to
  // offer: copying the invite link is always the working fallback.
  //
  // The caller decides whether to mount this at all
  // (tablemates.canInviteTablemates); this component does not
  // re-derive the rule.

  interface Props {
    gameID: string;
    /**
     * User ids of the people at the creator's last table (ADR 0110 §5
     * item 3): offered first among Played with and marked "at your last table".
     */
    lastTable?: string[];
    /** Optional hook for the page to note that an invite went out. */
    onSent?: (mate: Person) => void;
  }

  /** One row: a friend or someone you played with. */
  interface Person {
    user_id: string;
    display_name: string;
    avatar_url?: string;
    presence?: Presence;
    friend: boolean;
    sub: string;
    atLastTable: boolean;
  }

  const { gameID, lastTable = [], onSent }: Props = $props();

  let mates = $state<Tablemate[]>([]);
  let social = $state<FriendsResponse | null>(null);
  let loaded = $state(false);
  let selected = $state<string>("");
  let busy = $state(false);
  let errorMessage = $state("");
  let sent = $state("");

  const dm = $derived($community.dm_invites === true);

  // Friends first (online first, with the poll's newer presence), then
  // everyone else you have played with, last table first.
  const people = $derived.by((): Person[] => {
    const friends = onlineFirst(
      (social?.friends ?? []).map((f) => ({
        ...f,
        presence: presenceOf($friendsPoll, f.user_id) ?? f.presence,
      })),
    ).map(
      (f): Person => ({
        user_id: f.user_id,
        display_name: f.display_name,
        avatar_url: f.avatar_url,
        presence: f.presence,
        friend: true,
        sub: "friend",
        atLastTable: false,
      }),
    );
    const isFriend = new Set(friends.map((f) => f.user_id));
    const rest = orderTablemates(
      mates.filter((m) => !isFriend.has(m.user_id)),
      lastTable,
    ).map(
      ({ mate, atLastTable }): Person => ({
        user_id: mate.user_id,
        display_name: mate.display_name,
        avatar_url: mate.avatar_url,
        presence: mate.presence,
        friend: false,
        sub: tablemateSubtitle(mate),
        atLastTable,
      }),
    );
    return [...friends, ...rest];
  });
  const current = $derived(people.find((m) => m.user_id === selected));

  // One shot on mount. A server with no friends store answers 503 to
  // GET /me/friends: the list is then Played with, and the DM alone.
  onMount(() => {
    void Promise.all([
      fetchTablemates().catch(() => [] as Tablemate[]),
      fetchFriends().catch(() => null),
    ])
      .then(([list, f]) => {
        mates = list;
        social = f;
        if (!selected && people[0]) selected = people[0].user_id;
      })
      .finally(() => {
        loaded = true;
      });
  });

  async function invite(how: "app" | "dm"): Promise<void> {
    if (!selected || busy) return;
    const who = current;
    busy = true;
    errorMessage = "";
    sent = "";
    try {
      if (how === "app") {
        const res = await inviteInApp(gameID, selected, "seat");
        sent = inviteSentLine(res.display_name || who?.display_name || "them", "this table");
      } else {
        const res = await sendInviteDM(gameID, selected);
        sent = inviteSentMessage(res, who?.display_name ?? "");
      }
      if (who) onSent?.(who);
    } catch (err) {
      errorMessage =
        how === "app"
          ? friendErrorLine(err)
          : err instanceof LobbyApiError
            ? err.message
            : "could not send that invite";
    } finally {
      busy = false;
    }
  }
</script>

{#if loaded && people.length > 0 && (social || dm)}
  <div class="tablemates">
    <p class="lede">
      {#if social && dm}
        Invite a friend or someone you have played with. They see it in their friends list, or you
        can send this table's link by Discord DM.
      {:else if social}
        Invite a friend or someone you have played with. They see it in their friends list and join
        with one click.
      {:else}
        Invite someone you have played with — they get this table's link by DM.
      {/if}
    </p>

    <ul class="mates">
      {#each people as mate (mate.user_id)}
        <li>
          <label class="mate" class:sel={selected === mate.user_id}>
            <input
              type="radio"
              name="tablemate-{gameID}"
              value={mate.user_id}
              bind:group={selected}
            />
            {#if mate.avatar_url}
              <img class="avatar" src={mate.avatar_url} alt="" width="22" height="22" />
            {/if}
            <span class="body">
              <span class="name"
                >{mate.display_name}
                {#if mate.atLastTable}<b class="last">at your last table</b>{/if}</span
              >
              {#if mate.presence}
                <PresenceChip presence={mate.presence} />
              {:else}
                <span class="sub">{mate.sub}</span>
              {/if}
            </span>
          </label>
        </li>
      {/each}
    </ul>

    <div class="row-actions">
      {#if sent}
        <p class="success"><Icon name="check" size={13} /> {sent}</p>
      {/if}
      {#if social && dm}
        <button onclick={() => void invite("dm")} disabled={busy || !selected}>
          send invite DM
        </button>
      {/if}
      {#if social}
        <button class="primary" onclick={() => void invite("app")} disabled={busy || !selected}>
          {busy ? "sending…" : L.inviteInApp}
        </button>
      {:else}
        <button class="primary" onclick={() => void invite("dm")} disabled={busy || !selected}>
          {busy ? "sending…" : "send invite DM"}
        </button>
      {/if}
    </div>

    {#if errorMessage}
      <pre class="invite-error">{errorMessage}</pre>
    {/if}
  </div>
{/if}

<style>
  .last {
    margin-left: 6px;
    font-size: 10.5px;
    font-weight: 600;
    color: var(--fg-muted);
  }
  /* Deliberately the same weight as YourDecksPicker: a short list of
     people, one button, no chrome. */
  .tablemates {
    margin-top: 10px;
  }
  .lede {
    margin: 0 0 10px;
    font-size: 12.5px;
    line-height: 1.5;
    color: var(--fg-muted);
  }
  .mates {
    list-style: none;
    margin: 0;
    padding: 0;
    display: grid;
    gap: 8px;
  }
  .mate {
    display: flex;
    gap: 10px;
    align-items: center;
    padding: 8px 12px;
    border-radius: 8px;
    border: 1px solid var(--border);
    background: var(--surface-sunken);
    cursor: pointer;
  }
  .mate.sel {
    border-color: var(--accent);
    background: var(--accent-soft);
  }
  .mate input {
    flex: 0 0 auto;
  }
  .avatar {
    flex: 0 0 auto;
    border-radius: 50%;
    object-fit: cover;
  }
  .body {
    display: flex;
    flex-direction: column;
    gap: 2px;
    min-width: 0;
  }
  .name {
    font-weight: 600;
    font-size: 13.5px;
    color: var(--fg);
  }
  .sub {
    font-size: 11.5px;
    color: var(--fg-muted);
  }
  .row-actions {
    display: flex;
    gap: 12px;
    align-items: center;
    justify-content: flex-end;
    margin-top: 10px;
  }
  .success {
    margin: 0;
    margin-right: auto;
    display: inline-flex;
    align-items: center;
    gap: 6px;
    color: var(--mint);
    font-size: 12.5px;
  }
  .invite-error {
    white-space: pre-wrap;
    margin: 10px 0 0;
    padding: 8px 10px;
    border-radius: 8px;
    background: color-mix(in srgb, var(--danger) 8%, transparent);
    border: 1px solid color-mix(in srgb, var(--danger) 30%, transparent);
    color: var(--fg);
    font-family: var(--font-ui);
    font-size: 12.5px;
  }
</style>
