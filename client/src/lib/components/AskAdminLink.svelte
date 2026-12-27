<script lang="ts">
  // AskAdminLink — where a player reaches a site admin (#8872): the C2
  // Discord. Nothing at all when the server names no invite, like every
  // other Discord placement (lib/community.ts).
  import { community } from "../community";
</script>

{#if $community.invite_url}
  <a href={$community.invite_url} target="_blank" rel="noopener noreferrer"
    >Ask on the CMD & CTRL Discord</a
  >.
{/if}
