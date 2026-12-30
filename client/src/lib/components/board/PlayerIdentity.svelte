<script lang="ts">
  // PlayerIdentity is the circular, identity-first rebuild of PlayerHeader.
  // It replaces the horizontal pill in the panel with an avatar disc as
  // the visual anchor: name above, life over the circle, markers +
  // ±-controls arranged around it. Same behaviors as the old header —
  // click-to-attack, click-to-cast-target, life/poison/energy steppers,
  // monarch/initiative toggles, damage floaters, mana pool pips.
  //
  // The avatar wrapper carries data-seat-id so CombatArrows can anchor
  // attack arrows on it (see CombatArrows.svelte:161). The tutorial's
  // step 10 spotlights the bot's portrait by it too (tutorialSteps.ts,
  // ADR 0076 §2.4), so keep it on the element a player clicks to attack.

  import { untrack } from "svelte";
  import { get } from "svelte/store";
  import type { ActionPayload, ActionType, CardView, PlayerView } from "../../protocol";
  import { seatColor } from "../../colors";
  import { floatUp, fadeOut } from "../../animations";
  import { play } from "../../sounds";
  import { avatarURL } from "../../api";
  import { scryfallImageURL } from "../../cardImage";
  import { targeting, isLegalPlayerTarget, isPicked } from "../../targeting";
  import { targetText } from "../../cardState";
  import { joinNames, stackTargets } from "../../stackTargetMarks";
  import { reducedMotion, settings } from "../../settings";
  import {
    LIFE_POPUP_MAX_LINES,
    emptyLifeTracker,
    lifePopupView,
    trackLife,
    type LifePopupView,
  } from "../../lifePopup";
  import { combatHitLookup, extortDrainLookup, lifeCauseLookup } from "../../lifeCause";
  import { popupSound } from "../../faceHit";
  import { combatMotion, strikesScheduled } from "../../combatStrikes";
  import { botDeckNames, botDeckLabel, ensureBotDeckNamesLoaded } from "../../botDeckNames";
  import { playerKeywordBadges, type PlayerKeywordBadge } from "../../playerKeywordBadges";
  import { isLevelledEmblem } from "../../ringEmblem";
  import { speedTitle } from "../../speed";
  import { draftNotesText } from "../../draftNotes";
  import { coolnessTitle, FULLY_COOL } from "../../coolness";
  import { turnSkipChip } from "../../turn";
  import { formatTimerLeft, timerLeftNow, timerTitle } from "../../wallTimers";
  import { avatarExpand } from "../../boardExpand";
  import EmblemLevelChip from "./EmblemLevelChip.svelte";
  import { emblemAbilityBlocked, emblemAbilityCost, emblemAsCard } from "../../emblemAbilities";
  import DungeonChip from "./DungeonChip.svelte";
  import ManaPoolPips from "./ManaPoolPips.svelte";
  import Icon from "../Icon.svelte";
  import AgentChip from "../AgentChip.svelte";
  import { isAgentSeat } from "../../agentSeat";
  import { presenceChip, standInSinceText } from "../../away";
  import { voiceSeatBadge, voiceSeats } from "../../voiceRoom";
  import { L } from "../../labels";
  import { formatLife } from "../../elimination";
  import { seatTeamColor, type InfluenceMark, type StarEnemy, type StarMark } from "../../teams";
  import { freeStickerCount, sheetsTitle, ticketCostText } from "../../stickers";

  type ActionSender = (type: ActionType, params?: ActionPayload["params"], player?: string) => void;

  interface Props {
    seat: PlayerView;
    isSelf: boolean;
    isActive: boolean;
    hasPriority: boolean;
    attackTargetable: boolean;
    isMonarch: boolean;
    isInitiative: boolean;
    sendAction: ActionSender;
    onDeclareAttack?: (targetPlayerID: string) => void;
    onTargetPlayer?: (targetPlayerID: string) => void;
    // #5868: an emblem's activated ability (CR 114.4), handed to Board's
    // announce chain with the emblem standing in for a card. Undefined
    // where nobody may announce (an opponent's seat, a spectator).
    onActivateAbility?: (card: CardView, abilityIndex: number) => void;
    // Scryfall id of the seat's commander (command zone or
    // battlefield), for the art-crop avatar when the seat has no
    // Discord avatar. Precedence: Discord → commander art → seat disc.
    commanderScryfallID?: string | null;
    // #1307: true while this (human, non-viewer, non-eliminated) seat
    // is holding priority in a public response window for longer than
    // an automatic pass would take. Board.svelte owns the timer and
    // the threshold; this component only renders the chip. Bots keep
    // their own botThinking chip regardless of this prop.
    considering?: boolean;
    // ADR 0204 §1: the identity sits at the middle of its seat's hand
    // edge, over the fan (PlayerPanel), rather than in a rail. The same
    // pieces are drawn; from 600px up the satellites (the mana pool on
    // the left, the markers and steppers on the right) sit beside the
    // portrait instead of under it, and the name shares its line with
    // the tags, so the identity is as short as it can be over the
    // battlefield. Unset (SeatSummary, a phone's rail) it is unchanged.
    seated?: boolean;
    // ADR 0120 as amended 2026-10-18 (#4122): the identity is the
    // expanded overlay's header, one line across its top: a small
    // portrait (life on its rim, as ever), then the name and tags, then
    // the satellites. The same pieces and handlers as anywhere else.
    header?: boolean;
    // ADR 0204 §2 (call 2): the face-down fan behind an opponent's avatar
    // hides its centre, so the count rides beside the portrait. Null
    // shows nothing (the viewer's own seat, or the count setting off).
    handCount?: number | null;
    // #8605 (ADR 0250 §7): at an Emperor table, how this opponent stands
    // to the viewer (teams.ts influenceMark), and the names of the
    // players within this seat's own range of influence (CR 801.2).
    influence?: InfluenceMark | null;
    rangeNames?: readonly string[];
    // The commander-damage badge (commanderDamageMark.ts), which needs
    // the table's limit and the commanders' names, so the caller, who has
    // the view, passes it.
    damageMark?: readonly PlayerKeywordBadge[];
    // #8524 (ADR 0252 §5): at a Star table, whether this opponent is one
    // of the viewer's enemies or an ally (teams.ts starMark), and the
    // names of this seat's own two enemies.
    star?: StarMark | null;
    starEnemies?: readonly string[];
    // #10193: on the viewer's own seat at a Star table, their two enemies
    // and which are out (teams.ts starEnemies). Drawn only when isSelf.
    ownStarEnemies?: readonly StarEnemy[];
    // #9950: at a team table, whether this seat is on the viewer's team
    // (their own or a teammate's): its tag reads "Your team".
    myTeam?: boolean;
    // #9950: the seat's life and poison are its team's and the board says
    // them once, on the team's plate (CR 810.4, 810.10), so the seat does
    // not show them again. Your own steppers stay on the plate.
    sharedLife?: boolean;
  }

  const {
    seat,
    isSelf,
    isActive,
    hasPriority,
    attackTargetable,
    isMonarch,
    isInitiative,
    sendAction,
    onDeclareAttack,
    onTargetPlayer,
    onActivateAbility,
    commanderScryfallID = null,
    considering = false,
    seated = false,
    header = false,
    handCount = null,
    influence = null,
    rangeNames = [],
    damageMark = [],
    star = null,
    starEnemies = [],
    ownStarEnemies = [],
    myTeam = false,
    sharedLife = false,
  }: Props = $props();

  // The steppers and marker toggles are for a seat still in the game
  // (#8853). Once out, yours reads as everyone else's does.
  const canAdjust = $derived(isSelf && !seat.eliminated);

  const targetableByCast = $derived.by(() => {
    const t = $targeting;
    if (!t) return false;
    if (!isLegalPlayerTarget(t, seat.id)) return false;
    return !seat.eliminated;
  });
  // #6530: while the viewer chooses a target, the stack items (and the
  // triggers waiting to go on it) that already target this player.
  const stackTargetedBy = $derived.by(() => {
    if ($targeting === null) return null;
    const names = $stackTargets.get(seat.id);
    return names && names.length > 0 ? joinNames(names) : null;
  });
  // S20 sub-PR 5: already in a multi-target pick list.
  const pickedByCast = $derived.by(() => {
    const t = $targeting;
    return t !== null && isPicked(t, seat.id);
  });

  // ADR 0120 §1: the board this avatar sits on, for the expanded
  // overlay. Hover opens a peek of this seat's board, a press uses the
  // hover up, and a click the two intercepts below did not take pins it.
  // Absent when no Board is above (a unit test), and then nothing expands.
  const expand = avatarExpand();

  // The intercepts run first and in this order, always: picking the
  // player as a target, then attacking them. Only a click neither takes
  // reaches the overlay, so an open overlay never steals a target pick
  // (ADR 0120 §1, owner answer 1). The keyboard reaches this only while
  // an intercept applies; the overlay's keyboard route is its own button.
  function handleAvatarClick(): void {
    if (targetableByCast) {
      onTargetPlayer?.(seat.id);
      return;
    }
    if (!attackTargetable) {
      expand?.click(seat.id);
      return;
    }
    onDeclareAttack?.(seat.id);
  }

  const discordAvatar = $derived(avatarURL(seat.discord_id, seat.discord_avatar_hash));
  // The commander's art crop is always the FRONT face's — a
  // double-faced commander is identified by the side it is cast as,
  // and the seat header is an identity badge, not a board state.
  const commanderArt = $derived(
    commanderScryfallID ? scryfallImageURL(commanderScryfallID, "art_crop") : null,
  );
  // Discord avatar first, the commander's art crop when there is
  // none, the seat-colour disc when neither loads.
  let failedAvatarURL = $state<string | null>(null);
  const avatar = $derived.by(() => {
    if (discordAvatar && failedAvatarURL !== discordAvatar) return discordAvatar;
    if (commanderArt && failedAvatarURL !== commanderArt) return commanderArt;
    return null;
  });
  // S10-20: a name an effect changed this turn (game_name) is the one the
  // game reads, so it is the one shown; the seat's own name stays in the
  // tooltip.
  const ownLabel = $derived(seat.display_name ?? seat.name);
  const displayLabel = $derived(seat.game_name || ownLabel);

  // #1201: hexproof / protection-on-a-player badges (CR 702.11d, CR
  // 702.16i), and since #1200 the life-total lock (CR 119.7, CR
  // 119.8) that arrives as its own bool rather than as a token. See
  // playerKeywordBadges.ts for the mapping; this component only
  // renders what it returns.
  // ADR 0057 (#749): and the "can't lose" / "can't win" badges, whose
  // tooltip names the sources. ADR 0113 §3 (#2074): and a maximum hand
  // size other than seven.
  // The commander-damage mark leads: it is the one about losing.
  const keywordBadges = $derived([
    ...damageMark,
    ...playerKeywordBadges(seat.keywords, seat.life_total_locked, seat),
  ]);

  // --- bot seats (S31, ADR 0033) ---------------------------------
  //
  // A bot seat gets three marks: a BOT chip under the name, a robot
  // glyph in place of the avatar (a bot has no Discord portrait and
  // showing its commander's art would read as a human who picked
  // that commander), and a pulse while it is the seat we are waiting
  // on.
  const isBot = $derived(seat.is_bot === true);
  const botLabel = $derived(seat.bot_tier ? `bot · ${seat.bot_tier}` : "bot");
  // #688: PlayerView only carries the curated deck's ID (e.g.
  // "esper-control"); the display name comes from GET /bot/options,
  // resolved and cached client-side by botDeckNames.ts. An ID the
  // catalog doesn't recognize (a pasted custom decklist, or a deck
  // retired since the seat was made) falls back to the raw ID rather
  // than rendering nothing.
  $effect(() => {
    if (isBot) void ensureBotDeckNamesLoaded();
  });
  const botTitle = $derived(
    [
      seat.bot_tier ? `${seat.bot_tier} tier` : null,
      seat.bot_deck ? `deck: ${botDeckLabel(seat.bot_deck, $botDeckNames)}` : null,
    ]
      .filter(Boolean)
      .join(" — ") || "a bot plays this seat",
  );
  // "Thinking" is the honest signal we have without a new frame: the
  // bot holds priority, so the table is waiting on its runner. It
  // clears the moment priority moves.
  const botThinking = $derived(isBot && hasPriority && !seat.eliminated);
  // ADR 0122 §7: an agent seat reads "thinking…" the same way, from the
  // priority holder every viewer already has. No presence signal.
  const isAgent = $derived(!isBot && isAgentSeat(seat));
  const agentThinking = $derived(isAgent && hasPriority && !seat.eliminated);
  // S11.5: the pulse is an animation, so it obeys the animations
  // toggle and the reduce-motion preference. With either off the chip
  // still says "thinking" — the information survives, the motion does
  // not.
  const animateThinking = $derived(
    $settings.animations.enabled && !$settings.accessibility.reduceMotion,
  );

  function changeLife(delta: number): void {
    sendAction("change_life", { delta }, seat.id);
  }
  function changePoison(delta: number): void {
    sendAction("add_player_counter", { name: "poison", delta }, seat.id);
  }
  function changeEnergy(delta: number): void {
    sendAction("add_player_counter", { name: "energy", delta }, seat.id);
  }
  function toggleMonarch(): void {
    sendAction("set_monarch", undefined, isMonarch ? "" : seat.id);
  }
  function toggleInitiative(): void {
    sendAction("set_initiative", undefined, isInitiative ? "" : seat.id);
  }

  // --- the life-change popup (#703) ----------------------------
  //
  // All the deciding lives in lifePopup.ts, over the seq the server
  // stamps on each life_history entry. This component only holds the
  // watermark and the hold timer. It deliberately does NOT diff the
  // log's length: a frame can carry several changes (double strike
  // lands both combat damage steps at once), and the log stops
  // growing at its server-side cap.
  let tracker = emptyLifeTracker();
  let popup = $state<{ key: number; view: LifePopupView } | null>(null);
  let popupTimer: ReturnType<typeof setTimeout> | null = null;
  // #3379: names the card behind each delta. Absent with no Board
  // above (a unit test), and then the popup is bare numbers.
  const causesFor = lifeCauseLookup();
  const combatHitFor = combatHitLookup();
  const extortFor = extortDrainLookup();
  $effect(() => {
    const frame = trackLife(tracker, seat.life_history);
    tracker = frame.tracker;
    if (!frame.popup) return;
    const causes = untrack(() => causesFor?.(seat.id, frame.popup!.deltas) ?? []);
    const view = lifePopupView(
      frame.popup,
      LIFE_POPUP_MAX_LINES,
      causes,
      isSelf ? "You" : untrack(() => displayLabel),
    );
    popup = { key: frame.popup.key, view };
    // #4432, #4543: a combat hit to this seat is a face_hit tier, played by the strike
    // layer at contact (or here, when no strike plays), never damage too.
    const st = get(settings);
    const sound = popupSound(
      view.sound,
      untrack(() => combatHitFor?.(seat.id, frame.popup!.deltas) ?? 0),
      strikesScheduled(
        combatMotion({
          enabled: st.animations.enabled,
          combat: st.animations.combat,
          reduceMotion: reducedMotion(st),
        }),
        typeof document === "undefined" ? undefined : document.visibilityState,
      ),
    );
    // #4544: an extort drain is sounded once, by the Scales of Souls cue.
    const extort = untrack(() => extortFor?.(seat.id, frame.popup!.deltas) ?? false);
    if (sound && !extort) play(sound);
    if (popupTimer) clearTimeout(popupTimer);
    popupTimer = setTimeout(() => {
      popup = null;
      popupTimer = null;
    }, view.holdMs);
  });
  // Separate, dependency-free effect so the teardown runs on destroy
  // only — putting it on the effect above would clear the timer on
  // every frame.
  $effect(() => {
    return () => {
      if (popupTimer) clearTimeout(popupTimer);
      popupTimer = null;
    };
  });

  const interactive = $derived(attackTargetable || targetableByCast);

  // ADR 0177 §1: who is gone, and for how long. The minutes count up
  // on a local clock between frames; the clock runs only while the seat
  // has a presence to show.
  let presenceNow = $state(Date.now());
  $effect(() => {
    if (!seat.presence) return;
    presenceNow = Date.now();
    const t = setInterval(() => (presenceNow = Date.now()), 15000);
    return () => clearInterval(t);
  });
  const presence = $derived(presenceChip(seat, presenceNow));
  // #3311: in the table's Discord voice room.
  const voiceBadge = $derived(voiceSeatBadge($voiceSeats[seat.id]));
  // A seat holding priority while offline reads "offline", never
  // "considering…": nobody is considering anything.
  const showConsidering = $derived(considering && presence?.kind !== "offline");
  // ADR 0177 §4: a bot plays this person's seat while they are away.
  const standIn = $derived(!isBot && Boolean(seat.stand_in));
  // ADR 0188 Decision 9 (#3559): the "Skips next turn" chip.
  const skipChip = $derived(turnSkipChip(seat.turn_skips));
  // S8-20: a card's real-time timer counts down between frames from what
  // the frame said was left, ticking once a second while one runs.
  let timersAt = $state(Date.now());
  let timersNow = $state(Date.now());
  $effect(() => {
    void seat.timers;
    const at = Date.now();
    timersAt = at;
    timersNow = at;
  });
  $effect(() => {
    if (!seat.timers?.some((t) => t.running)) return;
    const tick = setInterval(() => (timersNow = Date.now()), 1000);
    return () => clearInterval(tick);
  });
  // ADR 0208: the seat's tickets and its three sticker sheets.
  const tickets = $derived(seat.counters?.ticket ?? 0);
  const stickerSheets = $derived(seat.sticker_sheets ?? []);
  const ticketTitle = (n: number) => ticketCostText(n);
</script>

<div
  class="identity"
  class:self={isSelf}
  class:active={isActive}
  class:priority={hasPriority}
  class:targetable={attackTargetable}
  class:cast-targetable={targetableByCast}
  class:cast-picked={pickedByCast}
  class:eliminated={seat.eliminated}
  class:seated
  class:ranged={!!(seat.team && seat.range_of_influence)}
  class:header
  class:bot={isBot}
  data-seat-identity={seated ? seat.id : undefined}
  class:thinking={(botThinking || agentThinking || considering) && animateThinking}
  style:--seat-color={seatColor(seat.seat)}
>
  <!-- ADR 0204: the name and its tags. `display: contents` in a rail,
       so each is its own line as before; one wrapping line when seated. -->
  <div class="name-line">
    <span class="name" data-dice-avoid title={ownLabel}>{displayLabel}</span>
    <!-- #8521 (ADR 0248): the seat's Two-Headed Giant team. Teammates
         share their life and poison, so both show the team's totals. -->
    {#if star}
      <!-- #8524 (ADR 0252): a Star table. Your enemies are the two players
           not beside you; you win once both are out. -->
      <span
        class="tag star"
        class:enemy={star === "enemy"}
        data-dice-avoid
        data-star={star}
        title={(star === "enemy"
          ? "one of your two enemies: you win once both are out"
          : "sits beside you: still an opponent, but their departure doesn't win you the game") +
          (starEnemies.length > 0 ? `. Their enemies: ${starEnemies.join(" and ")}` : "")}
        >{star === "enemy" ? L.starEnemy : L.starAlly}</span
      >
    {/if}
    {#if isSelf && ownStarEnemies.length > 0}
      <!-- #10193 (ADR 0252 §2): your own goal at a Star table, the two
           enemies you must knock out, each struck through once out. -->
      <span
        class="tag star-enemies"
        data-dice-avoid
        data-star-enemies
        title={`your two enemies, the players not beside you: you win once both are out (${ownStarEnemies.filter((e) => e.out).length} of ${ownStarEnemies.length} out)`}
        >{L.starEnemiesLead}:
        <!-- #10241: one inline run, so the tag's flex gap (app.css .tag)
             falls after the colon and never before a comma. -->
        <span class="foes"
          >{#each ownStarEnemies as enemy, i (i)}{i > 0 ? ", " : ""}<span
              class="foe"
              class:out={enemy.out}
              data-out={enemy.out ? "" : undefined}>{enemy.name}</span
            >{/each}</span
        ></span
      >
    {/if}
    {#if seat.team && seat.range_of_influence}
      <!-- #8523 (ADR 0250): an Emperor table's team and role. Nothing is
           shared; the team loses when its emperor does (CR 809.5b).
           #10244: seated on the board, the role alone. The team is the
           tag's colour, the seat's band and its team's plate, and the
           hover names it; the line then fits beside a commander. -->
      <span
        class="tag team"
        data-dice-avoid
        title={`${myTeam ? L.yourTeam : L.teamName(seat.team)}: ` +
          (seat.emperor
            ? `reaches ${seat.range_of_influence} seats each way; the team loses if this player loses`
            : `reaches ${seat.range_of_influence} seat each way; guards the team's emperor`) +
          (rangeNames.length > 0 ? `. In range: ${rangeNames.join(", ")}` : "")}
        style:--team-color={seatTeamColor(seat)}
        data-team={seat.team}
        >{seated ? "" : `${myTeam ? L.yourTeam : L.teamName(seat.team)} · `}{seat.emperor
          ? L.emperorRole
          : L.generalRole}</span
      >
      {#if influence}
        <!-- #8605: whether your spells and attacks reach this opponent
             (CR 801.4, 809.3c). -->
        <span
          class="tag range"
          class:attackable={influence === "attackable"}
          class:out={influence === "out-of-range"}
          data-dice-avoid
          data-influence={influence}
          title={influence === "attackable"
            ? "sits next to you: you may attack them, and target them and what they control"
            : influence === "in-range"
              ? "within your range of influence: you may target them and what they control, but not attack them"
              : "outside your range of influence: you can't target or attack them or what they control"}
          >{influence === "attackable"
            ? L.rangeAttackable
            : influence === "in-range"
              ? L.rangeIn
              : L.rangeOut}</span
        >
      {/if}
    {:else if seat.team}
      <span
        class="tag team"
        data-dice-avoid
        data-team={seat.team}
        style:--team-color={seatTeamColor(seat)}
        title={`${L.teamName(seat.team)}: shares its life total and poison counters with its teammate`}
        >{myTeam ? L.yourTeam : L.teamName(seat.team)}</span
      >
    {/if}
    <!-- ADR 0075 §2.1: the table's host, visible to everyone. It is a
       seat ROLE — who may change the house rules and spawn — and is
       unrelated to the monarch, whose crown sits in the marker column
       on the avatar row. Hence a chip next to the name, where the BOT
       chip lives, rather than a second crown: two crowns on one seat
       meaning two different things is exactly the confusion to avoid,
       and the glyph is kept small and paired with the word. -->
    {#if seat.is_host}
      <span
        class="tag host"
        title="Table host — sets this table's house rules, alongside the server admin"
      >
        <Icon name="crown" size={9} /> host
      </span>
    {/if}
    {#if isBot}
      <span class="tag bot" data-dice-avoid title={botTitle}
        >{botThinking ? "thinking…" : botLabel}</span
      >
    {:else if isAgent}
      <!-- ADR 0122 §7: an outside AI agent plays this seat. Same slot as
         the bot chip, so a seat is a bot, an agent or neither, never
         two; its own look, so it never reads as the server's bot. -->
      <AgentChip {seat} thinking={agentThinking} />
    {:else if showConsidering}
      <!-- #1307: same slot the bot chip sits in, on a human seat that
         has been holding priority in a public response window longer
         than an automatic pass would take. Derived from public timing
         alone, so a real hold, a bluff and someone away from the
         keyboard all show exactly this. -->
      <span class="tag considering" title="holding priority">considering…</span>
    {/if}
    {#if standIn}
      <span
        class="tag bot stand-in"
        data-dice-avoid
        title={`A bot has been playing this seat since ${standInSinceText(seat.stand_in?.since)}`}
        >(bot)</span
      >
    {/if}
    {#if voiceBadge}
      <span class="tag voice-seat" data-dice-avoid title={voiceBadge.title}>{voiceBadge.glyph}</span
      >
    {/if}
    {#if presence}
      <span class="tag presence {presence.kind}" data-dice-avoid title={presence.title}
        >{presence.text}</span
      >
    {/if}
    {#if stackTargetedBy}
      <span
        class="tag stack-targeted"
        data-dice-avoid
        title={`Already targeted by ${stackTargetedBy}`}
        aria-label={L.stackTargetedBy(stackTargetedBy)}>{L.stackTargetedChip}</span
      >
    {/if}
  </div>

  <div class="core-row">
    <!-- Left: mana pool floats alongside the avatar instead of stacking
         below it. Empty when no mana is pooled, so the column
         collapses and the avatar stays visually centred. -->
    <div class="side left" aria-hidden={!seat.mana_pool || seat.mana_pool.length === 0}>
      <ManaPoolPips pool={seat.mana_pool} />
    </div>

    <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
    <div
      class="avatar-wrap"
      class:has-keywords={keywordBadges.length > 0}
      data-seat-id={seat.id}
      role={interactive ? "button" : "group"}
      tabindex={interactive ? 0 : undefined}
      onclick={handleAvatarClick}
      onkeydown={(e) => {
        if (interactive && (e.key === "Enter" || e.key === " ")) {
          e.preventDefault();
          handleAvatarClick();
        }
      }}
      onpointerenter={(e) => expand?.enter(seat.id, e)}
      onpointerleave={() => expand?.leave(seat.id)}
      onpointerdown={() => expand?.press(seat.id)}
      aria-label={attackTargetable
        ? `attack ${displayLabel}`
        : seat.team && seat.range_of_influence
          ? `${displayLabel}, ${L.teamName(seat.team)}, ${seat.emperor ? L.emperorRole : L.generalRole}, ${seat.life} life`
          : seat.team
            ? `${displayLabel}, ${L.teamName(seat.team)}, ${seat.life} shared life`
            : `${displayLabel}, ${seat.life} life`}
      aria-description={targetText({ picked: pickedByCast, targetable: targetableByCast })}
    >
      {#if isBot}
        <span class="avatar bot-mark" aria-hidden="true">
          <Icon name="robot" size={30} />
        </span>
      {:else if avatar}
        {#key avatar}
          <img
            class="avatar"
            src={avatar}
            alt=""
            aria-hidden="true"
            onerror={() => (failedAvatarURL = avatar)}
          />
        {/key}
      {:else}
        <span class="avatar seat-dot-fallback" aria-hidden="true"></span>
      {/if}

      <!-- Life overlay sits on the bottom arc of the avatar circle. On
           self we expose ± chips flanking the number; on opponents it
           reads as a static chip. The keyword badges (#1201) sit
           beside it in the same row, rather than overlaying the
           avatar a second time. -->
      <div class="life-row">
        {#if sharedLife}
          <!-- #9950: the team's plate says the shared life once. -->
        {:else if canAdjust}
          <span class="life-chip">
            <button
              type="button"
              class="life-btn dec"
              title="-1 life"
              aria-label="lose 1 life"
              onclick={(e) => {
                e.stopPropagation();
                changeLife(-1);
              }}>−</button
            >
            <span class="life">{seat.life}</span>
            <button
              type="button"
              class="life-btn inc"
              title="+1 life"
              aria-label="gain 1 life"
              onclick={(e) => {
                e.stopPropagation();
                changeLife(1);
              }}>+</button
            >
          </span>
        {:else if seat.eliminated}
          <!-- #10167: the life they ended on, negative included, set apart
               as final. -->
          <span
            class="life-chip readonly final"
            class:below={seat.life < 0}
            title={L.finalLife(formatLife(seat.life))}
            data-final-life={seat.life}
          >
            <span class="life">{formatLife(seat.life)}</span>
          </span>
        {:else}
          <span class="life-chip readonly">
            <span class="life">{seat.life}</span>
          </span>
        {/if}
        {#if keywordBadges.length > 0}
          <div class="seat-keywords" role="group" aria-label="keywords">
            {#each keywordBadges as badge (badge.key)}
              <span
                class="kw-badge"
                role="img"
                class:kw-icon={!!badge.icon}
                class:kw-text={!badge.icon}
                class:kw-protection={badge.kind === "protection"}
                class:kw-warning={badge.kind === "warning"}
                title={badge.title}
                aria-label={badge.title}
              >
                {#if badge.icon}
                  <!-- eslint-disable-next-line svelte/no-at-html-tags -->
                  {@html badge.icon}
                {:else}
                  {badge.short}
                {/if}
              </span>
            {/each}
          </div>
        {/if}
      </div>

      <!-- Every life change the frame brought, oldest at the top, so
           two combat damage steps read as two numbers. Collapses to
           the net total past LIFE_POPUP_MAX_LINES; the life chip below
           always carries the resulting total either way. Visually
           hidden from the a11y tree — the live region below announces
           the whole group as one sentence, and it is always mounted so
           the announcement is reliable (the CombatArrows pattern). -->
      <!-- #9950: a shared life change shows once, on the team's plate. -->
      {#if popup && !sharedLife}
        {#key popup.key}
          <span
            class="dmg-popup"
            class:stacked={popup.view.lines.length > 1}
            in:floatUp
            out:fadeOut
            aria-hidden="true"
          >
            {#each popup.view.lines as line, i (i)}
              <span class="dmg-line {line.tone}"
                >{line.text}{#if line.cause}<span class="dmg-cause">{line.cause}</span>{/if}</span
              >
            {/each}
            {#if popup.view.collapsed}
              <span class="dmg-note">×{popup.view.count}</span>
            {/if}
            {#if popup.view.gap}
              <span class="dmg-note" title="older changes are no longer in the log">…</span>
            {/if}
          </span>
        {/key}
      {/if}
    </div>

    <!-- #9271: a marker is an icon and a number, so each is an image named
         in full ("9 poison"): a name on a plain span is one a screen reader
         may skip. -->
    <!-- Right: monarch/initiative toggles + poison/energy steppers +
         any ad-hoc player counters. Stacked vertically so they don't
         push the panel taller; each row is the same height as a
         single chip. -->
    {#if handCount !== null}
      <!-- ADR 0204 §2 (call 2): the fan's centre is behind the portrait,
           so the count rides on the portrait's lower edge, on the side
           away from the piles (PlayerPanel), where it is never covered. -->
      <span
        class="marker hand-count"
        data-hand-count={handCount}
        title={`${handCount} ${handCount === 1 ? "card" : "cards"} in hand`}
        role="img"
        aria-label={`${handCount} ${handCount === 1 ? "card" : "cards"} in hand`}
        ><Icon name="hand" size={11} />{handCount}</span
      >
    {/if}

    <div class="side right">
      <!-- The city's blessing (CR 702.131c, #2696): a designation ascend
           gives and nothing takes away, so there is no toggle. Shown on
           every seat, self and opponent alike. -->
      {#if skipChip}
        <span class="marker turn-skips" title="This player skips their next turn(s)"
          >{skipChip}</span
        >
      {/if}
      {#each seat.timers ?? [] as timer (timer.id)}
        {@const left = timerLeftNow(timer, timersAt, timersNow)}
        <span
          class="marker wall-timer"
          class:ended={left <= 0}
          class:paused={!timer.running && left > 0}
          data-wall-timer={timer.id}
          title={timerTitle(timer, left)}
          role="img"
          aria-label={timerTitle(timer, left)}
          ><Icon name="clock" size={11} />{formatTimerLeft(left)}</span
        >
      {/each}
      {#if seat.citys_blessing}
        <span
          class="marker citys-blessing active"
          title="the city's blessing"
          role="img"
          aria-label="the city's blessing"><Icon name="flag" size={12} /></span
        >
      {/if}
      <!-- An enduring story (CR 702.195b, #4475): storied's designation,
           kept for the rest of the game like the blessing, so read-only
           and on every seat. -->
      {#if seat.enduring_story}
        <span
          class="marker enduring-story active"
          title={L.enduringStory}
          role="img"
          aria-label={L.enduringStory}><Icon name="book" size={12} /></span
        >
      {/if}
      <!-- Draft notes (CR 905.2b, #6102): what this seat noted while
           drafting, which its Conspiracy cards read. Public, read-only. -->
      {#if seat.draft_notes?.length}
        <span
          class="marker draft-notes active"
          title={`${L.draftNotes}: ${draftNotesText(seat.draft_notes)}`}
          role="img"
          aria-label={L.draftNotes}><Icon name="book" size={12} /></span
        >
      {/if}
      {#if canAdjust}
        <div class="crown-row">
          <button
            type="button"
            class="marker monarch"
            class:active={isMonarch}
            title={isMonarch ? "release the monarch" : "claim the monarch"}
            aria-label="toggle monarch"
            aria-pressed={isMonarch}
            onclick={(e) => {
              e.stopPropagation();
              toggleMonarch();
            }}><Icon name="crown" size={13} /></button
          >
          <button
            type="button"
            class="marker initiative"
            class:active={isInitiative}
            title={isInitiative ? "release the initiative" : "claim the initiative"}
            aria-label="toggle initiative"
            aria-pressed={isInitiative}
            onclick={(e) => {
              e.stopPropagation();
              toggleInitiative();
            }}><Icon name="sword" size={13} /></button
          >
        </div>
        <span class="counter-inline poison" title="poison counters">
          <span class="counter-icon" aria-hidden="true"><Icon name="drop" size={11} /></span>
          <button
            type="button"
            class="counter-btn"
            aria-label="lose 1 poison"
            onclick={(e) => {
              e.stopPropagation();
              changePoison(-1);
            }}>−</button
          >
          <span class="counter-val">{seat.poison ?? 0} <span class="sr-only">poison</span></span>
          <button
            type="button"
            class="counter-btn"
            aria-label="gain 1 poison"
            onclick={(e) => {
              e.stopPropagation();
              changePoison(1);
            }}>+</button
          >
        </span>
        <span class="counter-inline energy" title="energy counters">
          <span class="counter-icon" aria-hidden="true"><Icon name="bolt" size={11} /></span>
          <button
            type="button"
            class="counter-btn"
            aria-label="lose 1 energy"
            onclick={(e) => {
              e.stopPropagation();
              changeEnergy(-1);
            }}>−</button
          >
          <span class="counter-val">{seat.energy ?? 0} <span class="sr-only">energy</span></span>
          <button
            type="button"
            class="counter-btn"
            aria-label="gain 1 energy"
            onclick={(e) => {
              e.stopPropagation();
              changeEnergy(1);
            }}>+</button
          >
        </span>
        <!-- ADR 0208: tickets ({TK}) are a player counter only the rules
             give and spend (a sticker's ticket cost), so a count, not a
             stepper. -->
        {#if tickets > 0}
          <span
            class="marker counter ticket"
            title={ticketTitle(tickets)}
            role="img"
            aria-label={L.tickets(tickets)}
          >
            <Icon name="ticket" size={11} />{tickets}
          </span>
        {/if}
      {:else}
        {#if isMonarch}
          <span class="marker monarch active" title="monarch" role="img" aria-label="monarch"
            ><Icon name="crown" size={12} /></span
          >
        {/if}
        {#if isInitiative}
          <span
            class="marker initiative active"
            title="initiative"
            role="img"
            aria-label="initiative"><Icon name="sword" size={12} /></span
          >
        {/if}
        {#if (seat.poison ?? 0) > 0 && !sharedLife}
          <span
            class="marker poison"
            title={`${seat.poison} poison`}
            role="img"
            aria-label={`${seat.poison} poison`}
          >
            <Icon name="drop" size={11} />{seat.poison}
          </span>
        {/if}
        {#if (seat.psychic_damage ?? 0) > 0}
          <span
            class="marker psychic"
            title={L.psychicDamage(seat.psychic_damage ?? 0)}
            role="img"
            aria-label={L.psychicDamage(seat.psychic_damage ?? 0)}
          >
            <Icon name="spark" size={11} />{seat.psychic_damage}
          </span>
        {/if}
        {#if (seat.energy ?? 0) > 0}
          <span
            class="marker energy"
            title={`${seat.energy} energy`}
            role="img"
            aria-label={`${seat.energy} energy`}
          >
            <Icon name="bolt" size={11} />{seat.energy}
          </span>
        {/if}
        {#if seat.counters}
          {#each Object.entries(seat.counters) as [name, count] (name)}
            {#if count > 0 && name === "ticket"}
              <span
                class="marker counter ticket"
                title={ticketTitle(count)}
                role="img"
                aria-label={L.tickets(count)}
              >
                <Icon name="ticket" size={11} />{count}
              </span>
            {:else if count > 0 && name !== "poison" && name !== "energy"}
              <span
                class="marker counter"
                title={`${count} ${name}`}
                role="img"
                aria-label={`${count} ${name}`}
              >
                {#if name === "experience"}<Icon
                    name="star"
                    size={11}
                  />{:else if name === "rad"}<Icon name="rad" size={11} />{:else}<Icon
                    name="dot"
                    size={11}
                  />{/if}{count}
              </span>
            {/if}
          {/each}
        {/if}
      {/if}
      <!-- ADR 0138: speed (CR 702.179) is public, so every seat shows
           it, its own included. A display, not a stepper: no rule
           lowers a speed, and the engine is its only writer. -->
      {#if (seat.speed ?? 0) > 0}
        <span
          class="marker speed"
          class:max={(seat.speed ?? 0) >= 4}
          title={speedTitle(seat.speed ?? 0)}
          role="img"
          aria-label={`speed ${seat.speed}`}
        >
          <Icon name="gauge" size={11} />{seat.speed}
        </span>
      {/if}
      <!-- S82 seam S9-06: the head chef is public and moved only by the
           engine, so every seat shows it read-only, beside the crown's
           column. -->
      {#if seat.head_chef}
        <span class="marker head-chef active" title={L.headChef} role="img" aria-label={L.headChef}>
          <Icon name="chef" size={12} />
        </span>
      {/if}
      <!-- S82 #5458: coolness (Rainbow Dash) is public, a percentage
           shown on every seat while it is above 0%. Not a counter, and
           not a stepper: the engine is its only writer. -->
      {#if (seat.coolness ?? 0) > 0}
        <span
          class="marker coolness"
          class:max={(seat.coolness ?? 0) >= FULLY_COOL}
          title={coolnessTitle(seat.coolness ?? 0)}
          role="img"
          aria-label={L.coolness(seat.coolness ?? 0)}
        >
          <Icon name="spark" size={11} />{seat.coolness}%
        </span>
      {/if}
      <!-- ADR 0208: the three sticker sheets this seat plays with are
           public (CR 123.2c); the count is the stickers still free to put
           on something, and the hover lists them. -->
      {#if stickerSheets.length > 0}
        <span
          class="marker counter sticker-sheets"
          title={sheetsTitle(stickerSheets)}
          role="img"
          aria-label={L.stickerSheets(freeStickerCount(stickerSheets))}
        >
          <Icon name="sticker" size={11} />{freeStickerCount(stickerSheets)}
        </span>
      {/if}
    </div>
  </div>

  <!-- Emblems (CR 114, #623). They sit under the core row rather
       than in the marker column because an emblem is a sentence, not
       a count: the label is what identifies it and the printed
       ability is the hover. Shown on every seat, self and opponent
       alike — emblems are public. -->
  {#if seat.emblems && seat.emblems.length > 0}
    <div class="emblems" aria-label="emblems">
      {#each seat.emblems as emblem (emblem.instance_id)}
        {#if isLevelledEmblem(emblem)}
          <!-- ADR 0114 owner decision 1: the Ring, with its level and
               every line it has and has yet to gain. -->
          <EmblemLevelChip {emblem} />
        {:else}
          <span class="emblem" title={`${emblem.label} — ${emblem.text}`}>
            <Icon name="star" size={11} />{emblem.label}
          </span>
        {/if}
        {#if onActivateAbility}
          <!-- #5868: the emblem's activated abilities, on its owner's
               frame only (the server sends no rows to anyone else). -->
          {#each emblem.zone_abilities ?? [] as row (row.index)}
            {@const why = emblemAbilityBlocked(row, hasPriority)}
            <button
              type="button"
              class="emblem emblem-ability"
              disabled={why !== ""}
              aria-label={L.emblemAbility(emblem.label, emblemAbilityCost(row))}
              title={why === "" ? (row.label ?? "") : `${row.label ?? ""} (${why})`}
              onclick={(e) => {
                e.stopPropagation();
                onActivateAbility(emblemAsCard(emblem, seat.id), row.index);
              }}
            >
              <Icon name="bolt" size={11} />{emblemAbilityCost(row)}
            </button>
          {/each}
        {/if}
      {/each}
    </div>
  {/if}

  <!-- The dungeon (ADR 0203, CR 309): the card in the command zone and
       the room the venture marker is in, or the dungeons completed. A
       dungeon card is face up, so it is shown on every seat. -->
  {#if seat.dungeon || (seat.completed_dungeons?.length ?? 0) > 0}
    <div class="emblems" aria-label="dungeon">
      <DungeonChip dungeon={seat.dungeon} completed={seat.completed_dungeons ?? []} />
    </div>
  {/if}

  {#if seat.eliminated}
    <span class="tag elim">eliminated</span>
  {/if}

  <!-- The life change as words. Always mounted and empty between
       changes, so a screen reader announces each group as it lands
       rather than missing a region that appeared with its text
       already in it. S11.5: this is text, not motion — it says the
       same thing with animations off and reduce-motion on. -->
  <span class="sr-only" role="status" aria-live="polite" aria-atomic="true"
    >{popup ? popup.view.label : ""}</span
  >
</div>

<style>
  .identity {
    --avatar-size: calc(var(--avatar-size-base, 88px) * var(--card-scale, 1));
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 4px;
    color: var(--fg);
    font-size: 12px;
    position: relative;
    min-width: 0;
    max-width: 100%;
  }
  .name {
    font-weight: 600;
    letter-spacing: 0.01em;
    max-width: 100%;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    color: var(--fg);
    text-shadow: 0 1px 0 rgba(0, 0, 0, 0.4);
  }
  .avatar-wrap {
    position: relative;
    width: var(--avatar-size);
    height: var(--avatar-size);
    border-radius: 50%;
    display: grid;
    place-items: center;
    padding: 3px;
    background: var(--surface-raised);
    border: 2.5px solid color-mix(in srgb, var(--seat-color, #888) 55%, var(--surface));
    box-shadow: 0 8px 20px rgba(0, 0, 0, 0.5);
    transition:
      box-shadow 160ms var(--ease),
      border-color 160ms var(--ease);
    box-sizing: border-box;
    /* ADR 0134 §2: the disc shakes when a combat hit lands on this
       player. No fallback on purpose: with --impact-x unset (every
       moment but a shake) this is `none`, so the disc is not a
       stacking context and the damage popup layers as before. */
    translate: var(--impact-x);
  }
  /* ADR 0134 §2: the flash with the shake, a white wash at
     --impact-glow (0 at rest: fully transparent). */
  .avatar-wrap::after {
    content: "";
    position: absolute;
    inset: 0;
    border-radius: 50%;
    pointer-events: none;
    /* Red when the hit eliminates this player (ADR 0134 PR 2). */
    background: var(--impact-wash, #fff);
    opacity: calc(var(--impact-glow, 0) * 0.5);
  }
  .avatar {
    width: 100%;
    height: 100%;
    border-radius: 50%;
    object-fit: cover;
    display: block;
  }
  .seat-dot-fallback {
    background: var(--seat-color, #888);
  }
  /* Bot seats get a glyph rather than a portrait: a bot has no
     Discord avatar, and falling through to its commander's art crop
     would read as a human who happens to play that commander. */
  .bot-mark {
    display: grid;
    place-items: center;
    background: color-mix(in srgb, var(--seat-color, #888) 22%, var(--surface-raised));
    color: color-mix(in srgb, var(--seat-color, #888) 70%, var(--fg));
  }
  .identity.bot .avatar-wrap {
    border-style: dashed;
  }
  /* The thinking pulse. Only ever applied when the animations setting
     and the reduce-motion preference both allow it (see
     animateThinking) — the chip's "thinking…" text carries the
     information on its own. The @media guard is the belt to that's
     braces for a browser-level preference set after load. */
  .identity.thinking .avatar-wrap::before {
    content: "";
    position: absolute;
    /* Out to the border's outer edge, so the ring sits where the
       avatar's own does. */
    inset: -2.5px;
    border-radius: 50%;
    pointer-events: none;
    box-shadow:
      0 0 0 3px var(--priority),
      0 0 30px rgba(255, 208, 122, 0.8);
    /* Fade a drawn ring in and out; never animate the box-shadow itself.
       A bot is thinking for most of a bot game, and animating the shadow
       repainted on every screen refresh for as long as it did, half of
       the main thread's time on a late board (#8835). The browser
       can run an opacity fade without the page. */
    animation: bot-think 1.4s ease-in-out infinite;
  }
  @keyframes bot-think {
    0%,
    100% {
      opacity: 0;
    }
    50% {
      opacity: 1;
    }
  }
  @media (prefers-reduced-motion: reduce) {
    .identity.thinking .avatar-wrap::before {
      content: none;
    }
  }

  /* State rings translate the old pill shadows into circle-shaped ones.
     Active = whose turn it is → seat-coloured ring.
     Priority = holds priority right now → gold ring (overrides active). */
  .identity.active .avatar-wrap {
    border-color: var(--seat-color, #5fb0ff);
    box-shadow:
      0 0 0 1px var(--seat-color, #5fb0ff),
      0 0 22px color-mix(in srgb, var(--seat-color, #5fb0ff) 45%, transparent),
      inset 0 1px 0 color-mix(in srgb, var(--overlay-ink) 8%, transparent);
  }
  .identity.priority .avatar-wrap {
    border-color: var(--priority);
    box-shadow:
      0 0 0 2px var(--priority),
      0 0 26px rgba(255, 208, 122, 0.65),
      inset 0 1px 0 color-mix(in srgb, var(--overlay-ink) 8%, transparent);
  }
  /* The low point of the thinking pulse; its ::before is the high one. */
  @media (prefers-reduced-motion: no-preference) {
    .identity.thinking .avatar-wrap {
      box-shadow:
        0 0 0 2px var(--priority),
        0 0 12px rgba(255, 208, 122, 0.35);
    }
  }
  .identity.targetable .avatar-wrap {
    cursor: pointer;
    border-color: var(--danger);
    box-shadow:
      0 0 0 2px var(--danger),
      0 0 22px color-mix(in srgb, var(--attack) 55%, transparent);
  }
  .identity.targetable .avatar-wrap:hover {
    box-shadow:
      0 0 0 3px var(--danger),
      0 0 28px color-mix(in srgb, var(--attack) 75%, transparent);
  }
  .identity.cast-targetable .avatar-wrap {
    cursor: pointer;
    border-color: var(--accent);
    box-shadow:
      0 0 0 2px var(--accent),
      0 0 22px color-mix(in srgb, var(--pick) 55%, transparent);
  }
  .identity.cast-targetable .avatar-wrap:hover {
    box-shadow:
      0 0 0 3px var(--accent),
      0 0 28px color-mix(in srgb, var(--pick) 75%, transparent);
  }
  .identity.cast-picked .avatar-wrap {
    border-color: #ffe69a;
    box-shadow:
      0 0 0 3px #ffe69a,
      0 0 28px rgba(255, 230, 154, 0.8);
  }
  /* Forced colours drop the rings above and paint every border alike. */
  @media (forced-colors: active) {
    .identity.active .avatar-wrap {
      outline: 2px solid CanvasText;
      outline-offset: 2px;
    }
    .identity.priority .avatar-wrap {
      outline: 6px double CanvasText;
      outline-offset: 1px;
    }
    .identity:is(.targetable, .cast-targetable) .avatar-wrap {
      outline: 3px dashed Highlight;
      outline-offset: 2px;
    }
    .identity.cast-picked .avatar-wrap {
      outline: 5px solid Highlight;
      outline-offset: 1px;
    }
  }
  .identity.eliminated {
    opacity: 0.5;
    filter: grayscale(0.6);
  }

  /* Life row overlays the bottom third of the avatar circle: the life
     chip itself, centred on the avatar whatever else is shown. Any
     keyword badges (#1201) hang on their own wrapping line under the
     chip (#3262): beside it, two text badges ("NO GAIN", "NO HAND
     MAX") widened the centred row until the life total slid out of
     the panel. */
  .life-row {
    position: absolute;
    left: 50%;
    bottom: -6px;
    transform: translateX(-50%);
    display: flex;
    align-items: center;
  }
  /* Room under the circle for the badge line, so it pushes what is
     below down instead of covering it. */
  .core-row:has(> .avatar-wrap.has-keywords) {
    --badge-room: 18px;
  }
  .avatar-wrap.has-keywords {
    margin-bottom: var(--badge-room);
  }
  /* Ellipse backdrop sits flush with the circle's lower arc so the
     number reads as part of the identity disc rather than a floating
     badge. */
  .life-chip {
    display: inline-flex;
    align-items: center;
    gap: 2px;
    padding: 2px 6px;
    border-radius: 999px;
    background:
      linear-gradient(180deg, rgba(255, 255, 255, 0.08) 0%, rgba(255, 255, 255, 0) 60%),
      rgba(6, 10, 22, 0.92);
    border: 1px solid rgba(255, 255, 255, 0.1);
    box-shadow: 0 3px 10px rgba(0, 0, 0, 0.5);
  }
  /* #10167: an eliminated seat's life is the number it ended on: dimmed
     as no longer live, below zero in the damage red. */
  .life-chip.final {
    opacity: 0.85;
  }
  .life-chip.final .life {
    color: var(--fg-muted);
  }
  .life-chip.final.below .life {
    color: var(--danger);
  }
  .life-chip.readonly {
    padding: 2px 10px;
  }
  /* #1201: a seat's hexproof / protection badges, in the same visual
     language as the card protection badge (#979,
     KeywordBadgeRow.svelte) — same shell, same icon for hexproof,
     same shield tint for protection. Not a shared component: the
     card row is absolutely positioned across a card's bottom edge,
     which has nothing to do with sitting beside a life chip, so only
     the class names and their declarations are reused here. */
  .seat-keywords {
    position: absolute;
    top: calc(100% + 3px);
    left: 50%;
    transform: translateX(-50%);
    display: flex;
    flex-wrap: wrap;
    justify-content: center;
    align-items: center;
    gap: 2px;
    width: max-content;
    max-width: calc(var(--avatar-size) * 1.8);
  }
  .kw-badge {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    color: #fff;
    background: rgba(0, 0, 0, 0.72);
    border: 1px solid rgba(255, 255, 255, 0.25);
    border-radius: 3px;
    backdrop-filter: blur(6px);
    -webkit-backdrop-filter: blur(6px);
    line-height: 1;
  }
  .kw-badge.kw-icon {
    width: 14px;
    height: 14px;
    padding: 1px;
  }
  .kw-badge.kw-icon :global(svg) {
    width: 100%;
    height: 100%;
    display: block;
  }
  .kw-badge.kw-text {
    padding: 1px 3px;
    font-size: 9px;
    font-weight: 700;
    letter-spacing: 0.04em;
    text-shadow: 0 1px 0 rgba(0, 0, 0, 0.6);
    min-width: 14px;
    text-align: center;
    /* ADR 0057's "CAN'T LOSE" / "CAN'T WIN" are two words. */
    white-space: nowrap;
  }
  /* Protection is a shield rather than an ability the seat uses, so
     it reads as a different thing — same tint KeywordBadgeRow gives
     a card's protection badge. */
  .kw-badge.kw-protection {
    background: rgba(24, 48, 92, 0.85);
    border-color: rgba(160, 200, 255, 0.45);
  }
  .kw-badge.kw-warning {
    border-color: var(--danger);
    font-variant-numeric: tabular-nums;
  }
  .life {
    font-weight: 800;
    font-size: 15px;
    min-width: 22px;
    text-align: center;
    font-variant-numeric: tabular-nums;
    color: var(--fg);
    letter-spacing: -0.02em;
    text-shadow: 0 1px 0 rgba(0, 0, 0, 0.5);
  }
  .life-btn {
    width: 18px;
    height: 18px;
    padding: 0;
    border-radius: 50%;
    border: 1px solid rgba(255, 255, 255, 0.1);
    background: rgba(0, 0, 0, 0.3);
    color: var(--fg);
    font-size: 13px;
    line-height: 1;
    cursor: pointer;
    font-family: inherit;
    box-shadow: none;
    transition:
      border-color 120ms var(--ease),
      background 120ms var(--ease),
      color 120ms var(--ease);
  }
  .life-btn.dec:hover {
    background: rgba(255, 122, 122, 0.18);
    border-color: rgba(255, 122, 122, 0.5);
    color: var(--danger);
  }
  .life-btn.inc:hover {
    background: rgba(122, 255, 154, 0.18);
    border-color: rgba(122, 255, 154, 0.5);
    color: var(--mint);
  }

  /* Damage popup floats up over the circle's top arc; heal/gain
     intentionally also floats up (same pattern as the old header).
     A column, because one frame can bring several changes (#703):
     oldest at the top, newest nearest the life chip it just moved.
     The stack grows upward from a fixed bottom edge so the newest
     number never jumps. */
  .dmg-popup {
    position: absolute;
    left: 50%;
    /* Anchored where the old single-number popup sat (top: -14px on a
       ~29px line), so one change looks exactly as it did. */
    bottom: calc(100% - 15px);
    transform: translateX(-50%);
    display: flex;
    flex-direction: column;
    align-items: center;
    line-height: 1.05;
    font-size: 24px;
    font-weight: 800;
    pointer-events: none;
    z-index: 20;
    text-shadow:
      0 1px 0 rgba(0, 0, 0, 0.85),
      0 0 8px rgba(0, 0, 0, 0.6);
  }
  /* A stack steps down one size — four 24px numbers are taller than
     the avatar they sit over — and stays one size within itself: no
     delta in the group is more important than the others. */
  .dmg-popup.stacked .dmg-line {
    font-size: 19px;
  }
  .dmg-line.loss {
    color: #ff7a7a;
  }
  .dmg-line.gain {
    color: #7aff9a;
  }
  /* #3379: what caused the change, under its number. Small and plain
     so the number stays the headline. Under, not beside: the rail
     clips sideways, so a line wider than it lost its number. */
  .dmg-line {
    display: flex;
    flex-direction: column;
    align-items: center;
    white-space: nowrap;
  }
  .dmg-cause {
    max-width: 104px;
    margin-top: -1px;
    overflow: hidden;
    text-overflow: ellipsis;
    font-size: 11px;
    font-weight: 700;
    letter-spacing: 0.01em;
    color: var(--fg);
  }
  /* The "×7" on a collapsed run, and the "…" that says older changes
     have rolled off the server's log. */
  .dmg-note {
    font-size: 11px;
    font-weight: 700;
    letter-spacing: 0.04em;
    color: var(--fg-muted);
  }
  .sr-only {
    position: absolute;
    width: 1px;
    height: 1px;
    padding: 0;
    margin: -1px;
    overflow: hidden;
    clip: rect(0, 0, 0, 0);
    white-space: nowrap;
    border: 0;
  }

  /* Horizontal arrangement: mana (left column) — avatar (center) —
     counters (right column). The side columns stack vertically so a
     full marker set (crown + sword + poison + energy) is roughly the
     same height as the avatar, keeping the panel compact. */
  .core-row {
    /* In the rail everything stacks: avatar, then the floating mana
       pool, then the marker chips as a wrapping row. */
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 6px;
    max-width: 100%;
  }
  .side {
    display: flex;
    flex-direction: row;
    flex-wrap: wrap;
    justify-content: center;
    gap: 4px;
    flex: 0 0 auto;
    min-width: 0;
    max-width: 100%;
  }
  .side.left {
    order: 1;
  }
  .side.left[aria-hidden="true"] {
    display: none;
  }
  .side.right {
    order: 2;
    margin-top: 6px;
  }
  /* Crown + sword sit on a single row so monarch/initiative read as
     peer toggles rather than a tall stack. */
  .crown-row {
    display: flex;
    gap: 4px;
  }
  .marker {
    font-size: 12px;
    line-height: 1;
    display: inline-flex;
    align-items: center;
    gap: 2px;
    padding: 2px 6px;
    border-radius: 999px;
    background: rgba(0, 0, 0, 0.3);
    color: #c8c8c8;
    border: 1px solid color-mix(in srgb, var(--overlay-ink) 5%, transparent);
    cursor: default;
    backdrop-filter: blur(4px);
  }
  button.marker {
    font-family: inherit;
    cursor: pointer;
    box-shadow: none;
    transition:
      transform 120ms var(--ease),
      border-color 120ms var(--ease),
      background 120ms var(--ease);
  }
  button.marker:hover {
    border-color: color-mix(in srgb, var(--overlay-ink) 20%, transparent);
    background: rgba(0, 0, 0, 0.55);
  }
  button.marker:active {
    transform: scale(0.95);
  }
  .marker.active.monarch {
    color: var(--priority);
    border-color: rgba(255, 208, 122, 0.7);
    background: var(--priority-soft);
    box-shadow: 0 0 10px rgba(255, 208, 122, 0.35);
  }
  .marker.active.initiative {
    color: var(--magenta);
    border-color: color-mix(in srgb, var(--magenta) 70%, transparent);
    background: color-mix(in srgb, var(--magenta) 18%, transparent);
    box-shadow: 0 0 10px color-mix(in srgb, var(--magenta) 35%, transparent);
  }
  /* S9-06: the head chef, the crown's Food-making twin; the warm
     ink of the crown at half the glow, so the two read as siblings. */
  .marker.active.head-chef {
    color: var(--priority);
    border-color: color-mix(in srgb, var(--priority) 50%, transparent);
  }
  .marker.turn-skips {
    color: var(--accent);
    white-space: nowrap;
  }
  .marker.wall-timer {
    color: var(--accent);
    white-space: nowrap;
    font-variant-numeric: tabular-nums;
  }
  .marker.wall-timer.paused {
    opacity: 0.7;
  }
  .marker.wall-timer.ended {
    color: var(--danger);
  }
  .marker.active.citys-blessing {
    color: var(--accent);
    border-color: color-mix(in srgb, var(--accent) 70%, transparent);
    background: color-mix(in srgb, var(--accent) 18%, transparent);
    box-shadow: 0 0 10px color-mix(in srgb, var(--accent) 35%, transparent);
  }
  .marker.active.enduring-story {
    color: var(--mint);
    border-color: color-mix(in srgb, var(--mint) 70%, transparent);
    background: color-mix(in srgb, var(--mint) 18%, transparent);
    box-shadow: 0 0 10px color-mix(in srgb, var(--mint) 35%, transparent);
  }
  .marker.poison {
    color: var(--mint);
  }
  .marker.energy {
    color: var(--accent);
  }
  .marker.psychic {
    color: var(--magenta);
  }
  .marker.speed {
    color: var(--magenta);
  }
  .marker.speed.max {
    border-color: color-mix(in srgb, var(--magenta) 70%, transparent);
    background: color-mix(in srgb, var(--magenta) 18%, transparent);
  }
  .marker.coolness {
    color: var(--accent);
  }
  .marker.coolness.max {
    border-color: color-mix(in srgb, var(--accent) 70%, transparent);
    background: color-mix(in srgb, var(--accent) 18%, transparent);
  }
  .marker.counter {
    color: #b8c8e8;
  }
  .counter-inline {
    display: inline-flex;
    align-items: center;
    gap: 2px;
    padding: 2px 6px;
    border-radius: 999px;
    background: rgba(0, 0, 0, 0.3);
    border: 1px solid var(--overlay);
  }
  .counter-icon {
    font-size: 11px;
    line-height: 1;
    margin-right: 2px;
  }
  .counter-val {
    min-width: 14px;
    text-align: center;
    font-weight: 700;
    font-variant-numeric: tabular-nums;
    color: var(--fg);
  }
  .counter-inline.poison .counter-val {
    color: var(--mint);
  }
  .counter-inline.energy .counter-val {
    color: var(--accent);
  }
  .counter-btn {
    width: 14px;
    height: 14px;
    padding: 0;
    border: 0;
    background: transparent;
    color: var(--fg-muted);
    font-size: 11px;
    line-height: 1;
    cursor: pointer;
    font-family: inherit;
    border-radius: 50%;
    box-shadow: none;
    transition:
      background 100ms var(--ease),
      color 100ms var(--ease);
  }
  /* A finger gets a 24px target round each stepper; it looks the same
     (#8767). The rows and the pairs are 24px and more apart, so no two
     targets overlap. */
  @media (pointer: coarse) {
    .life-btn,
    .counter-btn {
      position: relative;
    }
    .life-btn::after,
    .counter-btn::after {
      content: "";
      position: absolute;
      inset: -5px;
    }
    .life-btn::after {
      /* From inside its 1px border. */
      inset: -4px;
    }
  }
  .counter-btn:hover {
    background: color-mix(in srgb, var(--overlay-ink) 8%, transparent);
    color: var(--fg);
  }

  /* Emblem chips (#623). A wrapping row so several fit at any panel
     width, each truncated to the panel rather than widening it — the
     full text is the title attribute. */
  .emblems {
    display: flex;
    flex-wrap: wrap;
    justify-content: center;
    gap: 4px;
    margin-top: 6px;
    max-width: 100%;
  }
  .emblem {
    font-size: 11px;
    line-height: 1;
    display: inline-flex;
    align-items: center;
    gap: 3px;
    padding: 3px 7px;
    border-radius: 999px;
    background: var(--accent-soft);
    border: 1px solid rgba(255, 208, 122, 0.45);
    color: var(--accent);
    max-width: 100%;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    cursor: default;
  }
  /* #5868: an emblem's activated ability — the chip's shape, as a
     button the owner can press. */
  .emblem-ability {
    font: inherit;
    font-size: 11px;
    cursor: pointer;
  }
  .emblem-ability:hover:not(:disabled) {
    border-color: var(--accent);
  }
  .emblem-ability:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: 1px;
  }
  .emblem-ability:disabled {
    cursor: not-allowed;
    opacity: 0.55;
  }

  .tag {
    font-size: 9px;
    text-transform: uppercase;
    letter-spacing: 0.1em;
    padding: 2px 7px;
    border-radius: 999px;
    background: rgba(0, 0, 0, 0.35);
    border: 1px solid var(--overlay);
    font-weight: 700;
    margin-top: 6px;
  }
  .tag.elim {
    color: var(--danger);
    border-color: rgba(255, 122, 122, 0.4);
  }
  .tag.team {
    margin-top: 0;
    margin-bottom: 2px;
  }
  /* #9950: the team's colour, the same as its band and plate. */
  .tag.team[data-team] {
    color: var(--team-color);
    border-color: color-mix(in srgb, var(--team-color) 55%, transparent);
    background: color-mix(in srgb, var(--team-color) 12%, transparent);
  }
  .tag.range {
    margin-top: 0;
    margin-bottom: 2px;
    color: var(--fg-muted);
  }
  .tag.range.attackable {
    color: var(--danger);
    border-color: rgba(255, 122, 122, 0.4);
  }
  .tag.range.out {
    opacity: 0.7;
  }
  .tag.star {
    margin-top: 0;
    margin-bottom: 2px;
    color: var(--fg-muted);
  }
  .tag.star.enemy {
    color: var(--danger);
    border-color: rgba(255, 122, 122, 0.4);
  }
  .tag.star-enemies {
    margin-top: 0;
    margin-bottom: 2px;
    color: var(--fg-muted);
  }
  .tag.star-enemies .foe {
    color: var(--danger);
  }
  .tag.star-enemies .foe.out {
    color: var(--fg-muted);
    text-decoration: line-through;
  }
  .tag.host {
    display: inline-flex;
    align-items: center;
    gap: 3px;
    margin-top: 0;
    margin-bottom: 2px;
    color: var(--accent-strong);
    border-color: rgba(255, 208, 122, 0.4);
    background: rgba(255, 208, 122, 0.12);
  }
  .tag.bot {
    margin-top: 0;
    margin-bottom: 2px;
    color: color-mix(in srgb, var(--seat-color, #888) 60%, var(--fg));
    border-color: color-mix(in srgb, var(--seat-color, #888) 45%, transparent);
    background: rgba(0, 0, 0, 0.28);
  }
  /* #1307: same shell as .tag.bot, gold like the priority ring rather
     than seat-tinted — this chip is about the response window, not
     about whose seat it is. */
  /* ADR 0177 §1: muted, because being away is a fact about the seat,
     not a call to act. Offline is a shade warmer than a hidden tab. */
  .tag.voice-seat {
    margin-top: 0;
    margin-bottom: 2px;
    border-color: rgba(255, 255, 255, 0.18);
    background: rgba(0, 0, 0, 0.28);
  }
  .tag.presence {
    margin-top: 0;
    margin-bottom: 2px;
    color: var(--fg-muted, #aaa);
    border-color: rgba(255, 255, 255, 0.18);
    background: rgba(0, 0, 0, 0.28);
  }
  .tag.presence.offline {
    color: color-mix(in srgb, var(--danger, #e66) 70%, var(--fg));
    border-color: color-mix(in srgb, var(--danger, #e66) 40%, transparent);
  }
  /* #6530: the stack already targets this player; shown only while the
     viewer chooses a target, in the target colour. */
  .tag.stack-targeted {
    margin-top: 0;
    margin-bottom: 2px;
    color: var(--target);
    border-color: color-mix(in srgb, var(--target) 60%, transparent);
    background: color-mix(in srgb, var(--target) 12%, transparent);
  }
  .tag.considering {
    margin-top: 0;
    margin-bottom: 2px;
    color: var(--priority);
    border-color: rgba(255, 208, 122, 0.4);
    background: rgba(255, 208, 122, 0.12);
  }
  /* ADR 0204: the name and its tags are each a line of the column in a
     rail, as they always were. */
  .name-line {
    display: contents;
  }
  /* ADR 0204 §2: an opponent's hand count, beside the portrait, since
     the face-down fan's centre is behind it. Only where the identity is
     seated over its fan, which is from 600px up (PlayerPanel). */
  .marker.hand-count {
    display: none;
    color: var(--fg);
    background: color-mix(in srgb, var(--bg) 82%, transparent);
    border-color: var(--border);
    font-variant-numeric: tabular-nums;
  }

  /* ADR 0204 §1: seated at the middle of the hand's edge (PlayerPanel),
     over the fan and the battlefield's edge, not in a rail. The pieces
     are the rail's; only where they sit changes. The name shares a line
     with its tags, and the satellites of the portrait (the mana pool on
     the left, the markers and steppers on the right) hang beside it from
     its top edge, out of the layout box, so the box is the name and the
     portrait and is centred on the portrait. Hanging from the top, the
     viewer's steppers end above the hand they sit over (§3). */
  @media (min-width: 600px) {
    /* The box is the name line and the portrait; only what is drawn
       takes the pointer, so the box's empty corners never cover the
       commander or the fan beside it. */
    .identity.seated {
      gap: 2px;
      width: max-content;
      max-width: min(240px, 100%);
      pointer-events: none;
    }
    .identity.seated > *,
    .identity.seated .name-line > * {
      pointer-events: auto;
    }
    .identity.seated .name-line {
      display: flex;
      flex-wrap: wrap;
      justify-content: center;
      align-items: center;
      gap: 2px 4px;
      max-width: 100%;
      pointer-events: none;
    }
    .identity.seated .name-line > .tag {
      margin-top: 0;
      margin-bottom: 0;
    }
    .identity.seated .name {
      max-width: 140px;
    }
    .identity.seated > .core-row {
      position: relative;
      flex-direction: row;
      justify-content: center;
      align-items: flex-start;
      pointer-events: none;
    }
    .identity.seated > .core-row > * {
      pointer-events: auto;
    }
    .identity.seated .side {
      position: absolute;
      top: 0;
      flex-direction: column;
      flex-wrap: wrap;
      max-height: var(--avatar-size);
      max-width: none;
      width: max-content;
      gap: 3px;
      margin-top: 0;
    }
    .identity.seated .side.left {
      right: calc(50% + var(--avatar-size) / 2 + 5px);
      align-items: flex-end;
      align-content: flex-end;
    }
    .identity.seated .side.right {
      left: calc(50% + var(--avatar-size) / 2 + 5px);
      align-items: flex-start;
    }
    /* On the portrait's lower edge, overlapping its rim, on the left by
       default; PlayerPanel moves it to the right where the piles are on
       the left. */
    .identity.seated .marker.hand-count {
      display: inline-flex;
      position: absolute;
      bottom: 0;
      right: calc(50% + 24px);
      z-index: 1;
      /* The badge line's room, so the count keeps its place on the
         portrait instead of dropping onto the life total (#8947). */
      margin-bottom: var(--badge-room, 0px);
    }
  }

  /* ADR 0120 as amended 2026-10-18 (#4122): the expanded overlay's
     header. One row: the portrait first (44px, its life on the rim as
     everywhere), then the name and its tags, then the mana pool and the
     markers and steppers beside them. Every width, since the overlay
     has its own layout on a phone too (ADR 0120 §5). */
  .identity.header {
    --avatar-size: calc(44px * var(--card-scale, 1));
    flex-direction: row;
    align-items: center;
    gap: 10px;
    /* The life chip hangs 6px under the rim. */
    padding-bottom: 6px;
  }
  /* The core row's pieces join the header's one line, so the name sits
     between the portrait and its satellites. */
  .identity.header > .core-row {
    display: contents;
  }
  .identity.header .avatar-wrap {
    order: -2;
    flex: none;
  }
  .identity.header .name-line {
    order: -1;
  }
  .identity.header .side {
    flex-wrap: nowrap;
    align-items: center;
  }
  .identity.header .name-line {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 2px 6px;
    min-width: 0;
  }
  .identity.header .name-line > .tag {
    margin-top: 0;
    margin-bottom: 0;
  }
  .identity.header .name {
    font-size: 0.875rem;
    max-width: 220px;
  }
</style>
