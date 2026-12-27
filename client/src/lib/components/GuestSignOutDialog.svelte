<script lang="ts">
  // GuestSignOutDialog — asked before a guest seat signs out (#8942): the
  // seat lives in this browser's session only, so signing out loses it
  // and its game. Where the seat can be linked, it offers that first.
  import ModalLayer from "./ModalLayer.svelte";
  import Icon from "./Icon.svelte";
  import { dialogFocus } from "../dialogFocus";
  import { L } from "../labels";

  interface Props {
    /** The Link Discord address, or null where the seat can't be linked. */
    linkHref: string | null;
    onsignout: () => void;
    onclose: () => void;
  }
  const { linkHref, onsignout, onclose }: Props = $props();

  function onKey(e: KeyboardEvent): void {
    if (e.key === "Escape") {
      e.preventDefault();
      onclose();
    }
  }
</script>

<svelte:window onkeydown={onKey} />

<ModalLayer />

<div
  class="prompt-backdrop"
  role="presentation"
  onclick={(e) => e.target === e.currentTarget && onclose()}
>
  <div
    class="prompt-modal"
    role="dialog"
    aria-modal="true"
    aria-label={L.guestSignOutDialog}
    use:dialogFocus={"button.ghost"}
  >
    <h2 class="prompt-title">Sign out and lose your seat?</h2>
    <p class="what">
      You're playing as a guest. Once you sign out, this browser can't get your seat or its game
      back.
      {#if linkHref}Link Discord first to keep them on your account.{/if}
    </p>
    <div class="prompt-foot">
      <button type="button" class="ghost" onclick={onclose}>Cancel</button>
      <button type="button" class="danger" onclick={onsignout}>{L.signOutAnyway}</button>
      {#if linkHref}
        <a class="btn discord sm" href={linkHref}
          ><Icon name="discord" size={15} /> {L.linkDiscord}</a
        >
      {/if}
    </div>
  </div>
</div>

<style>
  .prompt-modal {
    width: min(480px, calc(100vw - 32px));
  }
  .what {
    margin: 0;
    font-size: 13.5px;
    line-height: 1.5;
  }
  .prompt-foot {
    flex-wrap: wrap;
  }
</style>
