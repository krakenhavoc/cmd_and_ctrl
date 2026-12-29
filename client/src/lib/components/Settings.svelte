<script lang="ts">
  import { onMount } from "svelte";
  import { get } from "svelte/store";
  import {
    settings,
    settingsOpen,
    settingsTab,
    closeSettings,
    resetSettings,
    updateSettings,
    exportSettings,
    importSettings,
    fingerprintSettings,
    type PassMode,
    type AttackDefaultMode,
    type TriggerOrderMode,
  } from "../settings";
  import { STEP_IDS, STEP_LABELS, hasOwnStop, type StepID } from "../turn";
  import { BLUFF_MAX_MS, BLUFF_MIN_MS } from "../bluff";
  import { stackHoldMsForPace, type TablePace } from "../stackHold";
  import { currentTablePace } from "../tableSettings";
  import type { StackStyle } from "../stackLane";
  import type { TableLayout } from "../tableLayout";
  import type { OpponentCardFacing } from "../opponentCardFacing";
  import type { EffectsMode } from "../tableEffects";
  import { PICKER_SKINS, SKINS, normalizeAccent, type Skin } from "../skins";
  import {
    SHORTCUTS,
    GROUP_ORDER,
    GROUP_LABELS,
    bindingConflicts,
    chordFrom,
    defaultBindings,
    effectiveBindings,
    evaluateBinding,
    formatChord,
    isMacLike,
    elementOf,
    isTypingTarget,
    shortcutDef,
    type ShortcutGroup,
    type ShortcutID,
  } from "../shortcuts";
  import { openShortcutsHelp } from "../shortcutRuntime";
  import { dialogFocus } from "../dialogFocus";
  import ModalLayer from "./ModalLayer.svelte";
  import PlaymatSettings from "./PlaymatSettings.svelte";
  import NotificationSettings from "./NotificationSettings.svelte";
  import { loadNotifications, notificationPrefs } from "../notifications";
  import { loadStatsPrefs, statsPrefs } from "../statsPrefs";
  import StatsSettings from "./StatsSettings.svelte";
  import ModelKeySettings from "./ModelKeySettings.svelte";
  import { loadModelKey, modelKeyState } from "../modelKey";
  import AutoAnswersSettings from "./AutoAnswersSettings.svelte";
  import HintSlot from "./hints/HintSlot.svelte";
  import { showAllTipsAgain } from "../hints/runtime";
  import { L } from "../labels";
  import { replayPractice } from "../practiceTable";
  import { configuredShops } from "../shopLinksStore";
  import { SHOP_DISCLOSURE } from "../shopLinks";

  // ADR 0143 §3.2: the table pace's names, for the Reading time line.
  const PACE_NAMES: Record<TablePace, string> = {
    fast: "Fast",
    normal: "Normal",
    slow: "Slow",
  };

  // ADR 0143 §2.1 and §3.2: the one Auto-pass choice, and its copy.
  const PASS_MODE_CHOICES: readonly { mode: PassMode; label: string }[] = [
    { mode: "smart", label: "Smart" },
    { mode: "careful", label: "Careful" },
    { mode: "manual", label: "Off" },
  ];
  const PASS_MODE_HELP: Record<PassMode, string> = {
    smart:
      "Stops where you can do something, and whenever you can respond to an opponent. Passes everything else.",
    careful:
      "Smart, and also stops at every opponent spell and ability, even when you can't respond. Slower, but you see everything, and a pause never gives anything away.",
    manual: "Off: never passes for you. Click Pass or Next every time you get priority.",
  };

  // Steps that grant priority — the only ones the per-step stops UI
  // surfaces. Untap and Cleanup are filtered out since the server
  // sentinel (priority_holder = -1) makes them un-stoppable anyway.
  const STOPPABLE_STEPS: readonly StepID[] = STEP_IDS.filter((id) => hasOwnStop(id));

  // ADR 0143 §2.3: the two columns of the stops grid. stepStops is
  // My turn, stepStopsOpponents is Opponents' turns.
  type StopColumn = "stepStops" | "stepStopsOpponents";
  const STOP_COLUMNS: readonly { key: StopColumn; label: string }[] = [
    { key: "stepStops", label: "My turn" },
    { key: "stepStopsOpponents", label: "Opponents' turns" },
  ];

  // toggleStepStop flips one entry in one column's map and flashes
  // the saved indicator next to the box. Path uses the column and the
  // step ID as the leaf so each box's flash is independent.
  function toggleStepStop(column: StopColumn, step: StepID, value: boolean): void {
    updateSettings("gameplay", column, {
      ...$settings.gameplay[column],
      [step]: value,
    });
    flashSaved(`gameplay.${column}.${step}`);
  }

  // ADR 0143 §3.1: the Gameplay tab's Advanced section is a <details>,
  // closed by default. Whether it is open is remembered per device in
  // localStorage: a convenience, not a setting, so it is not synced and
  // a browser that refuses storage just starts closed.
  const ADVANCED_OPEN_KEY = "cmdctrl.settings.gameplayAdvancedOpen";
  function readAdvancedOpen(): boolean {
    try {
      return localStorage.getItem(ADVANCED_OPEN_KEY) === "1";
    } catch {
      return false;
    }
  }
  let advancedOpen = $state(readAdvancedOpen());
  function onAdvancedToggle(e: Event): void {
    advancedOpen = (e.currentTarget as HTMLDetailsElement).open;
    try {
      if (advancedOpen) localStorage.setItem(ADVANCED_OPEN_KEY, "1");
      else localStorage.removeItem(ADVANCED_OPEN_KEY);
    } catch {
      // Storage unavailable: the section just starts closed next time.
    }
  }

  // Active sidebar tab. Reset to "audio" every time the modal
  // re-opens so the user doesn't land on a deep tab they forgot
  // about.
  type Tab =
    | "audio"
    | "animations"
    | "display"
    | "playmat"
    | "notifications"
    | "stats"
    | "ai"
    | "gameplay"
    | "shortcuts"
    | "accessibility"
    | "advanced";
  let activeTab = $state<Tab>("audio");

  // Transient "saved ✓" indicator keyed by field path. Surfaces
  // next to a changed control for 900ms, just long enough to
  // confirm the write landed. Keyed so rapid changes on different
  // controls don't stomp each other's fade-out.
  let savedFlash = $state<Record<string, number>>({});
  const SAVED_FLASH_MS = 900;
  function flashSaved(path: string): void {
    savedFlash = { ...savedFlash, [path]: Date.now() };
    setTimeout(() => {
      // Only clear if no newer write came in for this path.
      if (savedFlash[path] && Date.now() - savedFlash[path] >= SAVED_FLASH_MS) {
        const next = { ...savedFlash };
        delete next[path];
        savedFlash = next;
      }
    }, SAVED_FLASH_MS + 50);
  }
  function isFresh(path: string): boolean {
    const t = savedFlash[path];
    return t !== undefined && Date.now() - t < SAVED_FLASH_MS;
  }

  // Each control calls this with its path so the flash appears. The
  // second arg is the new value; we forward to updateSettings so the
  // tab handlers stay one-liners.
  function change<G extends keyof Omit<typeof $settings, "__version">>(
    group: G,
    key: keyof (typeof $settings)[G],
    value: (typeof $settings)[G][keyof (typeof $settings)[G]],
  ): void {
    updateSettings(group, key, value);
    flashSaved(`${String(group)}.${String(key)}`);
  }

  // Land on the tab the opener asked for — "audio" unless someone
  // deep-linked (the shortcuts overlay's "Customise…" does). Read
  // non-reactively so the pin-back-to-audio effect below can write
  // the same store without looping.
  $effect(() => {
    if ($settingsOpen) activeTab = get(settingsTab);
  });
  // ADR 0162: whether this server sends Discord notifications to this
  // person is the server's answer, asked each time the panel opens. The
  // tab is left out until it says yes.
  $effect(() => {
    if ($settingsOpen) void loadNotifications();
  });
  // ADR 0217 §2: the advanced-stats switch, for a signed-in person on a
  // server that keeps it. The Stats tab is left out until it says so.
  $effect(() => {
    if ($settingsOpen) void loadStatsPrefs();
  });
  // ADR 0182: the same for your own model key. The AI opponents tab is
  // left out until the server says it can keep a key here.
  $effect(() => {
    if ($settingsOpen) void loadModelKey();
  });
  // …and forget the deep link on close, so the next plain open is
  // back on the first tab the way it always was.
  $effect(() => {
    if (!$settingsOpen) settingsTab.set("audio");
  });

  // ---- Shortcuts tab ------------------------------------------------
  //
  // #2336: the focus layout always draws opponents as summaries and
  // never grows the active player's board (expansionSettingsFor), so
  // those two controls are disabled while it is on.
  const focusLayout = $derived($settings.display.tableLayout === "focus");

  // The rebinding UI. All of the thinking is in lib/shortcuts.ts —
  // this is capture, show, write.
  const mac = isMacLike();
  const liveBindings = $derived(effectiveBindings($settings.shortcuts.bindings));
  const liveConflicts = $derived(bindingConflicts(liveBindings));
  const shortcutGroups = $derived(
    GROUP_ORDER.map((group: ShortcutGroup) => ({
      group,
      label: GROUP_LABELS[group],
      rows: SHORTCUTS.filter((s) => s.group === group),
    })).filter((g) => g.rows.length > 0),
  );

  // Which row is listening for a keypress, and the last refusal to
  // show under it.
  let capturing = $state<ShortcutID | null>(null);
  let captureNote = $state<string | null>(null);

  // writeBindings persists the override map. Only rows that differ
  // from today's default are stored — see the schema comment on
  // Settings["shortcuts"]["bindings"].
  function writeBindings(next: Record<string, string>): void {
    updateSettings("shortcuts", "bindings", next);
    flashSaved("shortcuts.bindings");
  }

  function assignBinding(id: ShortcutID, chord: string): void {
    const def = shortcutDef(id);
    const next = { ...$settings.shortcuts.bindings };
    if (def && chord === def.defaultBinding) delete next[id];
    else next[id] = chord;
    writeBindings(next);
  }

  // Unbind is an explicit act and has to survive a default change, so
  // it is stored as "" rather than by deleting the row.
  function unbindShortcut(id: ShortcutID): void {
    assignBinding(id, "");
    capturing = null;
    captureNote = null;
  }

  function resetBinding(id: ShortcutID): void {
    const next = { ...$settings.shortcuts.bindings };
    delete next[id];
    writeBindings(next);
    capturing = null;
    captureNote = null;
  }

  function resetAllBindings(): void {
    writeBindings({});
    capturing = null;
    captureNote = null;
  }

  function startCapture(id: ShortcutID): void {
    capturing = capturing === id ? null : id;
    captureNote = null;
  }

  // onCapture turns the next keypress into a binding. Tab is let
  // through so a keyboard user can always leave the control; Escape
  // cancels; a bare modifier keeps the row listening rather than
  // assigning a chord that can never be typed.
  function onCapture(id: ShortcutID, ev: KeyboardEvent): void {
    if (ev.key === "Tab") {
      capturing = null;
      return;
    }
    ev.preventDefault();
    ev.stopPropagation();
    if (ev.key === "Escape") {
      capturing = null;
      captureNote = null;
      return;
    }
    const candidate = evaluateBinding(liveBindings, id, ev);
    if (candidate.problem === "invalid") return; // still holding a modifier
    if (candidate.problem === "reserved") {
      captureNote = `${formatChord(candidate.chord, mac)} belongs to the dialog on screen — Esc closes, Enter confirms, Tab navigates. Pick another key.`;
      return;
    }
    assignBinding(id, candidate.chord);
    capturing = null;
    // Conflicts are allowed through on purpose: the user is usually
    // mid-swap and about to fix the other row. Both rows light up in
    // the list until they do.
    captureNote =
      candidate.conflicts.length > 0
        ? `${formatChord(candidate.chord, mac)} is now on two actions — the one higher in this list wins until you change the other.`
        : null;
  }

  function isConflicted(id: ShortcutID): boolean {
    const chord = liveBindings[id];
    if (!chord) return false;
    return (liveConflicts.get(chord)?.length ?? 0) > 1;
  }

  function conflictPartners(id: ShortcutID): string {
    const chord = liveBindings[id];
    const ids = liveConflicts.get(chord) ?? [];
    return ids
      .filter((other) => other !== id)
      .map((other) => shortcutDef(other)?.label ?? other)
      .join(", ");
  }

  function isCustomised(id: ShortcutID): boolean {
    return Object.prototype.hasOwnProperty.call($settings.shortcuts.bindings, id);
  }

  const anyCustomised = $derived(Object.keys($settings.shortcuts.bindings).length > 0);
  const DEFAULTS = defaultBindings();

  $effect(() => {
    if (!$settingsOpen) {
      capturing = null;
      captureNote = null;
    }
  });

  // This panel's own keys. Local on purpose: the global layer stands
  // down entirely while a modal is up (this one registers a
  // ModalLayer), so a modal that wants a key has to handle it itself.
  //
  // Escape closes — every modal in the game does, and the global layer
  // is forbidden from binding it (shortcuts.RESERVED_CHORDS).
  //
  // The settings key TOGGLES, which is what it has done since S11.5.
  // Opening is the global layer's job now (ADR 0047); closing has to
  // be handled here, because by the time the panel is up the global
  // layer no longer fires. Read from the effective binding map rather
  // than hard-coding "," so a rebound key still closes the panel.
  onMount(() => {
    const handler = (e: KeyboardEvent) => {
      if (!$settingsOpen) return;
      if (e.key === "Escape") {
        e.preventDefault();
        closeSettings();
        return;
      }
      if (e.defaultPrevented) return;
      if (!$settings.shortcuts.enabled) return;
      if (isTypingTarget(elementOf(e.target))) return;
      const chord = chordFrom(e);
      if (chord && chord === effectiveBindings($settings.shortcuts.bindings).openSettings) {
        e.preventDefault();
        closeSettings();
      }
    };
    window.addEventListener("keydown", handler);
    return () => window.removeEventListener("keydown", handler);
  });

  function onBackdropClick(e: MouseEvent): void {
    if (e.target === e.currentTarget) closeSettings();
  }

  function onConfirmReset(): void {
    if (confirm("Reset every setting to its default?")) resetSettings();
  }

  // Advanced tab state — all scoped to the modal lifecycle so
  // stale text doesn't linger between open/close.
  let importText = $state("");
  let importStatus = $state<{ kind: "ok" | "err"; message: string } | null>(null);
  let copyStatus = $state<"idle" | "copied">("idle");
  // Re-derive the fingerprint whenever settings change so the
  // "my settings hash" line always reflects what's live.
  const fp = $derived($settings ? fingerprintSettings() : "");

  async function onCopyExport(): Promise<void> {
    try {
      await navigator.clipboard.writeText(exportSettings());
      copyStatus = "copied";
      setTimeout(() => (copyStatus = "idle"), 1500);
    } catch {
      // Some browsers (Firefox non-focused tab, HTTP contexts)
      // reject writeText. Fall back to no-op; the user can still
      // read/copy from a revealed <textarea> if we add one later.
      importStatus = { kind: "err", message: "clipboard write failed" };
    }
  }

  function onApplyImport(): void {
    const res = importSettings(importText);
    if (!res.ok) {
      importStatus = { kind: "err", message: res.error ?? "invalid JSON" };
      return;
    }
    importStatus = {
      kind: "ok",
      message: res.changed ? "settings imported" : "no changes — already matched",
    };
    importText = "";
  }

  // Tips and the tutorial (ADR 0125 §6). Show all tips again forgets
  // every dismissed tip and switches tips back on; Replay the tutorial
  // opens a practice table: a guest one for a signed-out visitor (ADR
  // 0156 §2), as Help's "Practice game" does.
  let tipsReset = $state(false);
  function onShowAllTipsAgain(): void {
    showAllTipsAgain();
    tipsReset = true;
  }
  function onReplayTutorial(): void {
    closeSettings();
    replayPractice();
  }

  $effect(() => {
    if (!$settingsOpen) {
      importText = "";
      importStatus = null;
      copyStatus = "idle";
      tipsReset = false;
    }
  });
</script>

{#if $settingsOpen}
  <!-- Registers a modal layer for as long as the panel is up, so the
       global keymap stands down and `d` does not draw a card while
       you are reading the shortcuts list. See lib/modalLayers.ts. -->
  <ModalLayer />
  <!-- Backdrop is role-less; click-outside delegates to
       onBackdropClick (which ignores clicks on the inner panel).
       role="dialog" lives on the panel itself so screen readers
       and focus rings target the right element. Keyboard users get
       Esc via the global handler in onMount; no role or onkeydown
       needed on the backdrop itself. -->
  <!-- svelte-ignore a11y_click_events_have_key_events -->
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="settings-backdrop" onclick={onBackdropClick}>
    <div
      class="settings-panel"
      role="dialog"
      aria-modal="true"
      aria-labelledby="settings-title"
      tabindex="-1"
      use:dialogFocus={"nav button[aria-current]"}
    >
      <header>
        <h2 id="settings-title">settings</h2>
        <button class="close" aria-label="close settings" onclick={closeSettings}>×</button>
      </header>

      <div class="body">
        <nav aria-label={L.settingsSections}>
          <button
            class:active={activeTab === "audio"}
            aria-current={activeTab === "audio" ? "page" : undefined}
            onclick={() => (activeTab = "audio")}>Audio</button
          >
          <button
            class:active={activeTab === "animations"}
            aria-current={activeTab === "animations" ? "page" : undefined}
            onclick={() => (activeTab = "animations")}>Animations</button
          >
          <button
            class:active={activeTab === "display"}
            aria-current={activeTab === "display" ? "page" : undefined}
            onclick={() => (activeTab = "display")}>Display</button
          >
          <button
            class:active={activeTab === "playmat"}
            aria-current={activeTab === "playmat" ? "page" : undefined}
            onclick={() => (activeTab = "playmat")}>Playmat</button
          >
          {#if $notificationPrefs.available}
            <button
              class:active={activeTab === "notifications"}
              aria-current={activeTab === "notifications" ? "page" : undefined}
              onclick={() => (activeTab = "notifications")}>Notifications</button
            >
          {/if}
          {#if $statsPrefs.available}
            <button
              class:active={activeTab === "stats"}
              aria-current={activeTab === "stats" ? "page" : undefined}
              onclick={() => (activeTab = "stats")}>Stats</button
            >
          {/if}
          {#if $modelKeyState.available}
            <button
              class:active={activeTab === "ai"}
              aria-current={activeTab === "ai" ? "page" : undefined}
              onclick={() => (activeTab = "ai")}>AI opponents</button
            >
          {/if}
          <button
            class:active={activeTab === "gameplay"}
            aria-current={activeTab === "gameplay" ? "page" : undefined}
            onclick={() => (activeTab = "gameplay")}>Gameplay</button
          >
          <button
            class:active={activeTab === "shortcuts"}
            aria-current={activeTab === "shortcuts" ? "page" : undefined}
            onclick={() => (activeTab = "shortcuts")}>Shortcuts</button
          >
          <button
            class:active={activeTab === "accessibility"}
            aria-current={activeTab === "accessibility" ? "page" : undefined}
            onclick={() => (activeTab = "accessibility")}>Accessibility</button
          >
          <button
            class:active={activeTab === "advanced"}
            aria-current={activeTab === "advanced" ? "page" : undefined}
            onclick={() => (activeTab = "advanced")}>Advanced</button
          >
        </nav>

        <section>
          {#if activeTab === "audio"}
            <h3>Audio</h3>
            <label>
              <input
                type="checkbox"
                checked={$settings.audio.muted}
                onchange={(e) => change("audio", "muted", e.currentTarget.checked)}
              />
              {L.muteAllSounds}
              {#if isFresh("audio.muted")}<span class="saved">✓ saved</span>{/if}
            </label>
            <p class="help">Toggle with <kbd>M</kbd> from anywhere in the game.</p>

            <label class="slider-row">
              <span>{L.volumeMaster}</span>
              <input
                type="range"
                min="0"
                max="100"
                value={$settings.audio.masterVolume}
                oninput={(e) => change("audio", "masterVolume", Number(e.currentTarget.value))}
              />
              <span class="value">{$settings.audio.masterVolume}</span>
              {#if isFresh("audio.masterVolume")}<span class="saved">✓</span>{/if}
            </label>

            <label class="slider-row">
              <span>{L.volumeInterface}</span>
              <input
                type="range"
                min="0"
                max="100"
                value={$settings.audio.interfaceVolume}
                oninput={(e) => change("audio", "interfaceVolume", Number(e.currentTarget.value))}
              />
              <span class="value">{$settings.audio.interfaceVolume}</span>
              {#if isFresh("audio.interfaceVolume")}<span class="saved">✓</span>{/if}
            </label>

            <label class="slider-row">
              <span>{L.volumeCards}</span>
              <input
                type="range"
                min="0"
                max="100"
                value={$settings.audio.cardsVolume}
                oninput={(e) => change("audio", "cardsVolume", Number(e.currentTarget.value))}
              />
              <span class="value">{$settings.audio.cardsVolume}</span>
              {#if isFresh("audio.cardsVolume")}<span class="saved">✓</span>{/if}
            </label>

            <label class="slider-row">
              <span>{L.volumeCombat}</span>
              <input
                type="range"
                min="0"
                max="100"
                value={$settings.audio.combatVolume}
                oninput={(e) => change("audio", "combatVolume", Number(e.currentTarget.value))}
              />
              <span class="value">{$settings.audio.combatVolume}</span>
              {#if isFresh("audio.combatVolume")}<span class="saved">✓</span>{/if}
            </label>

            <label class="slider-row">
              <span>{L.volumeEffects}</span>
              <input
                type="range"
                min="0"
                max="100"
                value={$settings.audio.effectsVolume}
                oninput={(e) => change("audio", "effectsVolume", Number(e.currentTarget.value))}
              />
              <span class="value">{$settings.audio.effectsVolume}</span>
              {#if isFresh("audio.effectsVolume")}<span class="saved">✓</span>{/if}
            </label>

            <label class="slider-row" title="No voice lines ship yet">
              <span>{L.volumeVoice}</span>
              <input
                type="range"
                min="0"
                max="100"
                value={$settings.audio.voiceVolume}
                oninput={(e) => change("audio", "voiceVolume", Number(e.currentTarget.value))}
              />
              <span class="value">{$settings.audio.voiceVolume}</span>
              {#if isFresh("audio.voiceVolume")}<span class="saved">✓</span>{/if}
            </label>

            <label class="slider-row">
              <span>{L.volumeMusic}</span>
              <input
                type="range"
                min="0"
                max="100"
                value={$settings.audio.musicVolume}
                oninput={(e) => change("audio", "musicVolume", Number(e.currentTarget.value))}
              />
              <span class="value">{$settings.audio.musicVolume}</span>
              {#if isFresh("audio.musicVolume")}<span class="saved">✓</span>{/if}
            </label>

            <p class="help">
              Master sits over every slider. An interface cue (your turn, priority, a prompt) turns
              the rest down a little while it plays.
            </p>
          {:else if activeTab === "animations"}
            <h3>Animations</h3>
            <label>
              <input
                type="checkbox"
                checked={$settings.animations.enabled}
                onchange={(e) => change("animations", "enabled", e.currentTarget.checked)}
              />
              Enable animations
              {#if isFresh("animations.enabled")}<span class="saved">✓ saved</span>{/if}
            </label>
            <p class="help">
              Defaults to off when your OS reports <em>prefers-reduced-motion: reduce</em>.
            </p>

            <label class="slider-row">
              <span>Animation speed</span>
              <select
                value={$settings.animations.speed}
                onchange={(e) =>
                  change("animations", "speed", Number(e.currentTarget.value) as 0.5 | 1 | 1.5 | 2)}
              >
                <option value={0.5}>0.5×</option>
                <option value={1}>1× (default)</option>
                <option value={1.5}>1.5×</option>
                <option value={2}>2×</option>
              </select>
              {#if isFresh("animations.speed")}<span class="saved">✓</span>{/if}
            </label>

            <!-- ADR 0209 §1. Off, the cues draw no motion: a badge says what
                 happened. The sound plays in every mode. -->
            <label class="slider-row">
              <span>{L.effectsSetting}</span>
              <select
                disabled={!$settings.animations.enabled}
                value={$settings.animations.effects}
                onchange={(e) =>
                  change("animations", "effects", e.currentTarget.value as EffectsMode)}
              >
                <option value="full">Full (default)</option>
                <option value="short">Short</option>
                <option value="off">Off</option>
              </select>
              {#if isFresh("animations.effects")}<span class="saved">✓</span>{/if}
            </label>
            <p class="help">
              Destroy, exile, sacrifice, bounce, counterspell, planeswalker and board-wipe cues.
              Short cuts each to under a second. Off shows a small label instead of motion. A click
              or Escape skips one that is playing.
            </p>

            <fieldset disabled={!$settings.animations.enabled}>
              <legend>Per-effect toggles</legend>
              {#each ["cardDraw", "cardPlay", "cardTap", "cardUntap", "cardFlip", "particlesEtb", "damagePopups"] as k (k)}
                <label class="inline">
                  <input
                    type="checkbox"
                    checked={$settings.animations[
                      k as keyof typeof $settings.animations
                    ] as boolean}
                    onchange={(e) =>
                      change(
                        "animations",
                        k as keyof typeof $settings.animations,
                        e.currentTarget.checked as never,
                      )}
                  />
                  {k.replace(/([A-Z])/g, " $1").toLowerCase()}
                </label>
              {/each}
              <!-- ADR 0121 §7. Off, a roll's result still shows, settled;
                   only the tumble and the spin go. -->
              <label class="inline">
                <input
                  type="checkbox"
                  checked={$settings.animations.dice}
                  onchange={(e) => change("animations", "dice", e.currentTarget.checked)}
                />
                Dice and coins: animate rolls and flips
              </label>
              <!-- ADR 0134 §5. Off, combat damage shows as it did before
                   (badges, the life popup, the log); only the motion goes. -->
              <label class="inline">
                <input
                  type="checkbox"
                  checked={$settings.animations.combat}
                  onchange={(e) => change("animations", "combat", e.currentTarget.checked)}
                />
                Combat: attackers lunge and hits land
              </label>
              <!-- ADR 0119 amendment 2026-10-16 §D. Off, the card still
                   appears on the stack and its arrows still draw; only the
                   trace from its source goes. -->
              <label class="inline">
                <input
                  type="checkbox"
                  checked={$settings.animations.stackArrival}
                  onchange={(e) => change("animations", "stackArrival", e.currentTarget.checked)}
                />
                {L.stackArrivalToggle}
              </label>
            </fieldset>
          {:else if activeTab === "display"}
            <h3>Display</h3>

            <fieldset class="skins">
              <legend>
                Skin
                {#if isFresh("display.theme")}<span class="saved">✓ saved</span>{/if}
              </legend>
              <div class="skin-grid">
                {#each PICKER_SKINS as skin (skin.id)}
                  <label class="skin" class:on={$settings.display.theme === skin.id}>
                    <input
                      type="radio"
                      name="skin"
                      value={skin.id}
                      checked={$settings.display.theme === skin.id}
                      onchange={() => change("display", "theme", skin.id as Skin)}
                    />
                    <span class="skin-swatch" aria-hidden="true">
                      {#each skin.swatches as c, i (i)}<span style:background={c}></span>{/each}
                    </span>
                    <span class="skin-name">{skin.name}</span>
                    <span class="skin-blurb">{skin.blurb}</span>
                  </label>
                {/each}
              </div>
            </fieldset>

            <div class="accent-row">
              <label for="accent-colour">Accent colour</label>
              <input
                id="accent-colour"
                type="color"
                value={$settings.display.accent ||
                  SKINS.find((k) => k.id === $settings.display.theme)?.swatches[3]}
                oninput={(e) => change("display", "accent", normalizeAccent(e.currentTarget.value))}
              />
              {#if $settings.display.accent}
                <button type="button" class="ghost" onclick={() => change("display", "accent", "")}
                  >Use the skin's accent</button
                >
              {/if}
              {#if isFresh("display.accent")}<span class="saved">✓</span>{/if}
            </div>
            <p class="help">
              Buttons, selections and highlights take this colour. The gold priority ring and the
              combat colours stay the same in every skin, so they always mean the same thing.
            </p>

            <!-- #956 / ADR 0077. First row in the tab on purpose: this
                 is the one a player goes looking for after an upgrade
                 changed what their opponents look like. -->
            <label class="slider-row">
              <span>Opponent boards</span>
              <select
                value={$settings.display.opponentDetail}
                disabled={focusLayout}
                onchange={(e) =>
                  change("display", "opponentDetail", e.currentTarget.value as "summary" | "full")}
              >
                <option value="summary">Summary</option>
                <option value="full">Full boards (default)</option>
              </select>
              {#if isFresh("display.opponentDetail")}<span class="saved">✓</span>{/if}
            </label>
            <p class="help">
              Summary draws each opponent as a read-out — life, the mana they could still tap by
              colour, one pip per creature with its power and toughness — and expands that player to
              a full board when you need to click a card there: targeting a spell, declaring
              blockers, or clicking their avatar to pin them open. Full boards draws every opponent
              as cards all the time, which is how the table used to work; at four players that means
              90px cards, which is where this started.
              {#if focusLayout}The Focus table layout always uses summaries.{/if}
            </p>

            <label>
              <input
                type="checkbox"
                checked={$settings.display.expandActivePlayer}
                disabled={focusLayout}
                onchange={(e) => change("display", "expandActivePlayer", e.currentTarget.checked)}
              />
              Expand the active player's board on their turn
              {#if isFresh("display.expandActivePlayer")}<span class="saved">✓ saved</span>{/if}
            </label>
            <p class="help">
              With summaries, the active player's summary becomes a full board on their turn. With
              the Reflow expand style below, it also makes room for them on full boards. Off means a
              board expands only from something you did — a targeting prompt, or block or attack
              mode. It changes on a turn boundary either way, so it can't move the table under a
              click you have already started.
              {#if focusLayout}Off in the Focus table layout: hover an avatar instead.{/if}
            </p>

            <label class="slider-row">
              <span>Expand style <span class="experimental">experimental</span></span>
              <select
                value={$settings.display.expandStyle}
                onchange={(e) =>
                  change("display", "expandStyle", e.currentTarget.value as "reflow" | "overlay")}
              >
                <option value="reflow">Reflow</option>
                <option value="overlay">Overlay (default)</option>
              </select>
              {#if isFresh("display.expandStyle")}<span class="saved">✓</span>{/if}
            </label>
            <p class="help">
              How the active player's board makes room on an opponent's turn. Reflow gives their
              board most of the opponents' row and shrinks the other opponents to their avatar, name
              and life; hover or click an avatar to see that board. Overlay keeps the opponents'
              boards equal, as they are on your own turn. Reflow needs every opponent in one row
              (the Row layout, or three players) and "Expand the active player" on. Both are here to
              be compared in a real game — <strong>one of them will be removed</strong>, along with
              this setting, once it is clear which feels better.
              {#if focusLayout}No effect in the Focus table layout.{/if}
            </p>

            <label class="slider-row">
              <span>Card size on battlefield</span>
              <select
                value={$settings.display.cardSize}
                onchange={(e) =>
                  change(
                    "display",
                    "cardSize",
                    e.currentTarget.value as "small" | "medium" | "large",
                  )}
              >
                <option value="small">Small</option>
                <option value="medium">Medium (default)</option>
                <option value="large">Large</option>
              </select>
              {#if isFresh("display.cardSize")}<span class="saved">✓</span>{/if}
            </label>

            <label class="slider-row">
              <span>Table layout</span>
              <select
                value={$settings.display.tableLayout}
                onchange={(e) =>
                  change("display", "tableLayout", e.currentTarget.value as TableLayout)}
              >
                <option value="quadrant">Quadrant</option>
                <option value="row">Row (default)</option>
                <option value="focus">Focus</option>
              </select>
              {#if isFresh("display.tableLayout")}<span class="saved">✓</span>{/if}
            </label>
            <p class="help">
              Quadrant keeps the around-the-table seating. Row seats the opponents in turn order
              across the top half and gives your board the full width of the bottom half. At three
              players both seat the opponents in one row, and Row splits the table evenly. Focus
              gives your board the bottom half and splits the top half between the opponents, each
              drawn as a summary; hover their avatar to see their whole board, or click it to keep
              it open.
            </p>

            <!-- #4555 -->
            <label class="slider-row">
              <span>{L.opponentCardFacing}</span>
              <select
                value={$settings.display.opponentCardFacing}
                onchange={(e) =>
                  change(
                    "display",
                    "opponentCardFacing",
                    e.currentTarget.value as OpponentCardFacing,
                  )}
              >
                <option value="them">Facing them, as at a real table (default)</option>
                <option value="me">Facing me</option>
              </select>
              {#if isFresh("display.opponentCardFacing")}<span class="saved">✓</span>{/if}
            </label>
            <p class="help">
              The cards on the opponents seated across the top are drawn upside down by default,
              facing their owner. Facing me draws them upright so the art, text, power and
              toughness, and counters read the way yours do. The board itself does not move.
            </p>

            <label class="slider-row">
              <span>Hand layout</span>
              <select
                value={$settings.display.handLayout}
                onchange={(e) =>
                  change("display", "handLayout", e.currentTarget.value as "fan" | "stacked")}
              >
                <option value="fan">Fan (default)</option>
                <option value="stacked">Stacked</option>
              </select>
              {#if isFresh("display.handLayout")}<span class="saved">✓</span>{/if}
            </label>

            <!-- #1467, ADR 0119 §1: the pile is the default and is not
                 experimental; the other four still are. -->
            <label class="slider-row">
              <span>Stack</span>
              <select
                value={$settings.display.stackStyle}
                onchange={(e) =>
                  change("display", "stackStyle", e.currentTarget.value as StackStyle)}
              >
                <option value="pile">Pile (default): large cards on the left</option>
                <optgroup label="Experimental">
                  <option value="compact">Compact</option>
                  <option value="fan">Fan</option>
                  <option value="spotlight">Spotlight</option>
                  <option value="ribbon">Ribbon</option>
                </optgroup>
              </select>
              {#if isFresh("display.stackStyle")}<span class="saved">✓</span>{/if}
            </label>
            <p class="help">
              Pile shows the stack as large, readable cards on the left of the table, the next to
              resolve in front, with arrows to what they target; on a phone or a short window it
              shows Compact instead. The others are <span class="experimental">experimental</span>.
              Compact keeps the stack in the small card at the top left. Fan, Spotlight and Ribbon
              show it across the middle of the table: Fan lays the cards out with arrows to what
              they target, Spotlight shows the next spell large with the rest queued beside it, and
              Ribbon is a numbered row. The table itself never moves to make room.
            </p>

            <label class="slider-row">
              <span>Hover preview delay (ms)</span>
              <input
                type="range"
                min="0"
                max="1000"
                step="50"
                value={$settings.display.hoverDelayMs}
                oninput={(e) => change("display", "hoverDelayMs", Number(e.currentTarget.value))}
              />
              <span class="value">{$settings.display.hoverDelayMs}</span>
              {#if isFresh("display.hoverDelayMs")}<span class="saved">✓</span>{/if}
            </label>

            <label>
              <input
                type="checkbox"
                checked={$settings.display.showOpponentHandCount}
                onchange={(e) =>
                  change("display", "showOpponentHandCount", e.currentTarget.checked)}
              />
              Show opponent hand count
              {#if isFresh("display.showOpponentHandCount")}<span class="saved">✓ saved</span>{/if}
            </label>

            <label>
              <input
                type="checkbox"
                checked={$settings.display.battlefieldArt}
                onchange={(e) => change("display", "battlefieldArt", e.currentTarget.checked)}
              />
              Show card art on the battlefield (hover for the full card)
              {#if isFresh("display.battlefieldArt")}<span class="saved">✓ saved</span>{/if}
            </label>

            <label>
              <input
                type="checkbox"
                checked={$settings.display.handArt}
                onchange={(e) => change("display", "handArt", e.currentTarget.checked)}
              />
              Show card art in your hand (hover for the full card)
              {#if isFresh("display.handArt")}<span class="saved">✓ saved</span>{/if}
            </label>

            <!-- #4556: motion stops under reduced motion or with animations off
                 whatever this says; the still cues follow it. -->
            <label>
              <input
                type="checkbox"
                checked={$settings.display.keywordFlourishes}
                onchange={(e) => change("display", "keywordFlourishes", e.currentTarget.checked)}
              />
              {L.keywordFlourishesToggle}
              {#if isFresh("display.keywordFlourishes")}<span class="saved">✓ saved</span>{/if}
            </label>

            <!-- ADR 0179: only where the operator configured a shop. -->
            {#if $configuredShops.length > 0}
              <label>
                <input
                  type="checkbox"
                  checked={$settings.display.shopLinks}
                  onchange={(e) => change("display", "shopLinks", e.currentTarget.checked)}
                />
                Show shop links on the Decks, Catalog, Tables and Stats pages. {SHOP_DISCLOSURE}
                {#if isFresh("display.shopLinks")}<span class="saved">✓ saved</span>{/if}
              </label>
            {/if}
          {:else if activeTab === "playmat"}
            <PlaymatSettings />
          {:else if activeTab === "notifications" && $notificationPrefs.available}
            <NotificationSettings />
          {:else if activeTab === "stats" && $statsPrefs.available}
            <StatsSettings />
          {:else if activeTab === "ai" && $modelKeyState.available}
            <ModelKeySettings />
          {:else if activeTab === "gameplay"}
            <h3>Gameplay</h3>

            <!-- ADR 0143 §3: five short sections, then a collapsed Advanced. -->
            <section class="gp-section" aria-labelledby="gp-passing">
              <h4 id="gp-passing" class="gp-heading">Passing priority</h4>
              <fieldset class="pass-mode">
                <legend>
                  Auto-pass
                  {#if isFresh("gameplay.passMode")}<span class="saved">✓ saved</span>{/if}
                </legend>
                <div class="pass-mode-choices">
                  {#each PASS_MODE_CHOICES as choice (choice.mode)}
                    <label>
                      <input
                        type="radio"
                        name="pass-mode"
                        value={choice.mode}
                        checked={$settings.gameplay.passMode === choice.mode}
                        onchange={() => change("gameplay", "passMode", choice.mode)}
                      />
                      {choice.label}
                    </label>
                  {/each}
                </div>
                <p class="help">{PASS_MODE_HELP[$settings.gameplay.passMode]}</p>
              </fieldset>
              <!-- #10109: the table's one-tap override lives in the dock, not
                   here, but this is where a player looks for it. -->
              <p class="help no-interaction-note">
                At the table, <strong>{L.noInteraction}</strong> in the action dock{#if liveBindings.toggleNoInteraction}
                  (<kbd>{formatChord(liveBindings.toggleNoInteraction, mac)}</kbd>){/if} passes everything
                opponents do, answers in hand or not, until you press it again, whatever is chosen above.
                Your own turn plays as set here, and you are still asked for blockers and other choices.
              </p>

              <fieldset class="step-stops">
                <legend>Stop at these steps</legend>
                <table class="step-stops-table">
                  <thead>
                    <tr>
                      <th scope="col"><span class="visually-hidden">Step</span></th>
                      {#each STOP_COLUMNS as col (col.key)}
                        <th scope="col">{col.label}</th>
                      {/each}
                    </tr>
                  </thead>
                  <tbody>
                    {#each STOPPABLE_STEPS as step (step)}
                      <tr>
                        <th scope="row">{STEP_LABELS[step]}</th>
                        {#each STOP_COLUMNS as col (col.key)}
                          <td>
                            <input
                              type="checkbox"
                              aria-label={`${STEP_LABELS[step]}, ${col.label}`}
                              checked={$settings.gameplay[col.key][step] === true}
                              onchange={(e) =>
                                toggleStepStop(col.key, step, e.currentTarget.checked)}
                            />
                            {#if isFresh(`gameplay.${col.key}.${step}`)}<span class="saved">✓</span
                              >{/if}
                          </td>
                        {/each}
                      </tr>
                    {/each}
                  </tbody>
                </table>
                <p class="help">
                  {#if $settings.gameplay.passMode === "manual"}
                    With auto-pass off every step stops, so these do nothing.
                  {:else}
                    A ticked step is skipped when you have nothing to do there. You always get a
                    chance to respond to an opponent's spell, an attack, and an opponent's end step,
                    ticked or not.
                  {/if}
                </p>
              </fieldset>
            </section>

            <section class="gp-section" aria-labelledby="gp-reading">
              <h4 id="gp-reading" class="gp-heading">Reading time</h4>
              <!-- ADR 0143 §2.6 and §3.2: the hold is the table's pace,
                   which the host sets. Outside a game there is no table
                   to name, so the line gives all three. -->
              <p class="help reading-time">
                {#if $currentTablePace}
                  This table's pace is {PACE_NAMES[$currentTablePace]}: other players' spells stay
                  on the stack for {stackHoldMsForPace($currentTablePace) / 1000} s before they resolve.
                {:else}
                  Each table's pace sets this: other players' spells stay on the stack for 0 s
                  (Fast), 2 s (Normal) or 3 s (Slow) before they resolve.
                {/if}
                The host sets it in Table settings. Click <strong>wait</strong> on the countdown to keep
                priority and respond.
              </p>
            </section>

            <section class="gp-section" aria-labelledby="gp-prompts">
              <h4 id="gp-prompts" class="gp-heading">Prompts</h4>
              <label class="slider-row">
                <span>When you declare attackers</span>
                <select
                  value={$settings.gameplay.attackDefault}
                  onchange={(e) =>
                    change("gameplay", "attackDefault", e.currentTarget.value as AttackDefaultMode)}
                >
                  <option value="ask">Choose each time (default)</option>
                  <option value="all">Attack with everything</option>
                  <option value="none">No attacks</option>
                </select>
                {#if isFresh("gameplay.attackDefault")}<span class="saved">✓</span>{/if}
              </label>
              <p class="help">
                What the declare attackers step starts with. Attack with everything stages every
                creature that can attack, only when exactly one opponent can be attacked; with two
                or more the step starts empty, because the game never guesses who you attack.
                Nothing is sent until you press &lsquo;Attack with N&rsquo;, and you can click
                creatures to take them out. No attacks declares no attackers for you when the step
                starts, unless you have a stop on declare attackers, are holding priority, or have a
                combat question open (exert, an attack tax or a creature that must attack).
              </p>

              <label class="slider-row">
                <span>Order my triggers</span>
                <select
                  value={$settings.gameplay.triggerOrder}
                  onchange={(e) =>
                    change("gameplay", "triggerOrder", e.currentTarget.value as TriggerOrderMode)}
                >
                  <option value="when_it_matters">Ask only when the order matters (default)</option>
                  <option value="always">Always ask</option>
                  <option value="never">Never ask: order them for me</option>
                </select>
                {#if isFresh("gameplay.triggerOrder")}<span class="saved">✓</span>{/if}
              </label>
              <p class="help">
                When several of your triggers go on the stack together, you choose which resolves
                first. By default you are asked only when the order can change what happens.
              </p>

              <label>
                <input
                  type="checkbox"
                  checked={$settings.gameplay.autoAssignCombatDamage}
                  onchange={(e) =>
                    change("gameplay", "autoAssignCombatDamage", e.currentTarget.checked)}
                />
                Auto-assign combat damage
                {#if isFresh("gameplay.autoAssignCombatDamage")}<span class="saved">✓ saved</span
                  >{/if}
              </label>
              <p class="help">
                When your attacker has enough damage to kill every creature blocking it, assign it
                for you: lethal damage to each blocker, and the rest to the player with trample, or
                to the last blocker without. Otherwise you are asked, with that split filled in.
              </p>

              <AutoAnswersSettings />
            </section>

            <section class="gp-section" aria-labelledby="gp-mana">
              <h4 id="gp-mana" class="gp-heading">Mana</h4>
              <label>
                <input
                  type="checkbox"
                  checked={$settings.gameplay.strictMana}
                  onchange={(e) => change("gameplay", "strictMana", e.currentTarget.checked)}
                />
                Charge mana costs
                {#if isFresh("gameplay.strictMana")}<span class="saved">✓ saved</span>{/if}
              </label>
              <p class="help">
                On: a spell or ability costs what it says, and clicking a card taps your lands for
                it. A card you can't pay for is dimmed; right-click it for &lsquo;Cast anyway (don't
                pay)&rsquo;, which the log shows to the table. Off: the sandbox, where mana is
                tracked on paper.
              </p>
            </section>

            <section class="gp-section" aria-labelledby="gp-table">
              <h4 id="gp-table" class="gp-heading">Table</h4>
              <label>
                <input
                  type="checkbox"
                  checked={$settings.gameplay.highlightLegalActions}
                  onchange={(e) =>
                    change("gameplay", "highlightLegalActions", e.currentTarget.checked)}
                />
                Highlight what you can do right now
                {#if isFresh("gameplay.highlightLegalActions")}<span class="saved">✓ saved</span
                  >{/if}
              </label>
              <p class="help">
                While you owe a decision, cards you can play get a ring and permanents with
                abilities get a small pip. A card you can't play is still greyed out with this off.
              </p>

              <label>
                <input
                  type="checkbox"
                  checked={$settings.gameplay.confirmExit}
                  onchange={(e) => change("gameplay", "confirmExit", e.currentTarget.checked)}
                />
                Ask before leaving a game in progress
                {#if isFresh("gameplay.confirmExit")}<span class="saved">✓ saved</span>{/if}
              </label>
            </section>

            <details class="gp-advanced" open={advancedOpen} ontoggle={onAdvancedToggle}>
              <summary class="gp-heading">Advanced</summary>

              <label>
                <input
                  type="checkbox"
                  checked={$settings.gameplay.stepStopsOnlyWhenCanAct}
                  onchange={(e) =>
                    change("gameplay", "stepStopsOnlyWhenCanAct", e.currentTarget.checked)}
                />
                Skip a ticked step when I have nothing to do there
                {#if isFresh("gameplay.stepStopsOnlyWhenCanAct")}<span class="saved">✓</span>{/if}
              </label>
              <p class="help">
                On your own main phase anything you can play counts, a land included. Anywhere else
                it takes a response from the list below. Off: every ticked step stops.
              </p>

              <fieldset class="step-stops">
                <legend>What counts as a response</legend>
                <label>
                  <input
                    type="checkbox"
                    checked={$settings.gameplay.respondCounterspells}
                    onchange={(e) =>
                      change("gameplay", "respondCounterspells", e.currentTarget.checked)}
                  />
                  Counterspells
                  {#if isFresh("gameplay.respondCounterspells")}<span class="saved">✓</span>{/if}
                </label>
                <label>
                  <input
                    type="checkbox"
                    checked={$settings.gameplay.respondInstants}
                    onchange={(e) => change("gameplay", "respondInstants", e.currentTarget.checked)}
                  />
                  Instants and flash
                  {#if isFresh("gameplay.respondInstants")}<span class="saved">✓</span>{/if}
                </label>
                <!-- #2877: a narrowing of the instants above, so it does
                     nothing (and is disabled) while they are off. -->
                <label class="response-sub">
                  <input
                    type="checkbox"
                    checked={$settings.gameplay.respondValueInstants}
                    disabled={!$settings.gameplay.respondInstants}
                    onchange={(e) =>
                      change("gameplay", "respondValueInstants", e.currentTarget.checked)}
                  />
                  {L.respondValueInstantsToggle}
                  {#if isFresh("gameplay.respondValueInstants")}<span class="saved">✓</span>{/if}
                </label>
                <label>
                  <input
                    type="checkbox"
                    checked={$settings.gameplay.respondAbilities}
                    onchange={(e) =>
                      change("gameplay", "respondAbilities", e.currentTarget.checked)}
                  />
                  Targeted and protective abilities
                  {#if isFresh("gameplay.respondAbilities")}<span class="saved">✓</span>{/if}
                </label>
                <label>
                  <input
                    type="checkbox"
                    checked={$settings.gameplay.respondUntargetedAbilities}
                    onchange={(e) =>
                      change("gameplay", "respondUntargetedAbilities", e.currentTarget.checked)}
                  />
                  Value abilities (Mind Stone, fetch lands, cycling)
                  {#if isFresh("gameplay.respondUntargetedAbilities")}<span class="saved">✓</span
                    >{/if}
                </label>
                <!-- #2861: the special actions, split. Turning a creature
                     face up can answer a spell; the rest answer nothing. -->
                <label>
                  <input
                    type="checkbox"
                    checked={$settings.gameplay.respondTurnFaceUp}
                    onchange={(e) =>
                      change("gameplay", "respondTurnFaceUp", e.currentTarget.checked)}
                  />
                  {L.respondTurnFaceUpToggle}
                  {#if isFresh("gameplay.respondTurnFaceUp")}<span class="saved">✓</span>{/if}
                </label>
                <label>
                  <input
                    type="checkbox"
                    checked={$settings.gameplay.respondOtherSpecialActions}
                    onchange={(e) =>
                      change("gameplay", "respondOtherSpecialActions", e.currentTarget.checked)}
                  />
                  {L.respondOtherSpecialActionsToggle}
                  {#if isFresh("gameplay.respondOtherSpecialActions")}<span class="saved">✓</span
                    >{/if}
                </label>
                <p class="help">
                  Auto-pass stops for an opponent's spell, an attack or an opponent's end step only
                  when you have one of these. Mana abilities and land drops never count. In combat,
                  crewing, animating a land or granting a keyword counts as a targeted ability. A
                  value instant, like Opt or Brainstorm, counts in an opponent's combat and end
                  step, and on an opponent's spell only when you tick it above. In your own combat
                  it can wait for your next main phase. A card that answers only certain things,
                  like Ranger-Captain of Eos, counts only when one of them is happening: a threat to
                  you or your permanents, a combat you are in, or an opponent's spell. A card the
                  game knows nothing about always counts. An untargeted ability that only taps its
                  permanent, like Thermo-Alchemist's, counts at the end step just before your turn.
                </p>
              </fieldset>

              <label>
                <input
                  type="checkbox"
                  checked={$settings.gameplay.autoPassOwnStack}
                  onchange={(e) => change("gameplay", "autoPassOwnStack", e.currentTarget.checked)}
                />
                Pass my own spells and triggers straight away
                {#if isFresh("gameplay.autoPassOwnStack")}<span class="saved">✓ saved</span>{/if}
              </label>
              <p class="help">
                Casting is already the decision. To respond to your own spell, click
                <strong>hold</strong> before you cast. Your own trigger still stops when you can answer
                it, like copying it with Strionic Resonator. An opponent's spell under your trigger stops
                you once your trigger has resolved.
              </p>

              <fieldset class="step-stops" disabled={$settings.gameplay.passMode !== "smart"}>
                <legend>Bluffing</legend>
                <label>
                  <input
                    type="checkbox"
                    checked={$settings.gameplay.bluffCounterspell}
                    onchange={(e) =>
                      change("gameplay", "bluffCounterspell", e.currentTarget.checked)}
                  />
                  Represent a counterspell
                  {#if isFresh("gameplay.bluffCounterspell")}<span class="saved">✓</span>{/if}
                </label>
                <label>
                  <input
                    type="checkbox"
                    checked={$settings.gameplay.bluffInstant}
                    onchange={(e) => change("gameplay", "bluffInstant", e.currentTarget.checked)}
                  />
                  Represent an instant
                  {#if isFresh("gameplay.bluffInstant")}<span class="saved">✓</span>{/if}
                </label>
                <label class="slider-row">
                  <span>Style</span>
                  <select
                    value={$settings.gameplay.bluffMode}
                    onchange={(e) =>
                      change("gameplay", "bluffMode", e.currentTarget.value as "timed" | "manual")}
                  >
                    <option value="timed">Timed</option>
                    <option value="manual">Manual</option>
                  </select>
                  {#if isFresh("gameplay.bluffMode")}<span class="saved">✓</span>{/if}
                </label>
                <label class="slider-row">
                  <span>Shortest pause (ms)</span>
                  <input
                    type="range"
                    min={BLUFF_MIN_MS}
                    max={BLUFF_MAX_MS}
                    step="250"
                    value={$settings.gameplay.bluffDelayMinMs}
                    oninput={(e) =>
                      change("gameplay", "bluffDelayMinMs", Number(e.currentTarget.value))}
                  />
                  <span class="value">{$settings.gameplay.bluffDelayMinMs}</span>
                  {#if isFresh("gameplay.bluffDelayMinMs")}<span class="saved">✓</span>{/if}
                </label>
                <label class="slider-row">
                  <span>Longest pause (ms)</span>
                  <input
                    type="range"
                    min={BLUFF_MIN_MS}
                    max={BLUFF_MAX_MS}
                    step="250"
                    value={$settings.gameplay.bluffDelayMaxMs}
                    oninput={(e) =>
                      change("gameplay", "bluffDelayMaxMs", Number(e.currentTarget.value))}
                  />
                  <span class="value">{$settings.gameplay.bluffDelayMaxMs}</span>
                  {#if isFresh("gameplay.bluffDelayMaxMs")}<span class="saved">✓</span>{/if}
                </label>
                <p class="help">
                  Auto-pass passes the moment you have no answer, so a pause tells the table you
                  have one. A bluff pauses anyway. Arm it during a game with the bluff button (<kbd
                    >B</kbd
                  >).
                  {#if $settings.gameplay.passMode !== "smart"}
                    Bluffing needs Smart auto-pass: {$settings.gameplay.passMode === "manual"
                      ? "with auto-pass off"
                      : "on Careful"} you stop anyway.
                  {/if}
                </p>
              </fieldset>

              <label>
                <input
                  type="checkbox"
                  checked={$settings.gameplay.adminOverrides}
                  onchange={(e) => change("gameplay", "adminOverrides", e.currentTarget.checked)}
                />
                Manual card controls on right-click
                {#if isFresh("gameplay.adminOverrides")}<span class="saved">✓ saved</span>{/if}
              </label>
              <p class="help">
                Right-click a card you control to move it, change its counters or damage, or declare
                it in combat by hand: the fallback when the engine gets a card wrong. Off:
                right-click shows the card's abilities.
              </p>

              <label>
                <input
                  type="checkbox"
                  checked={$settings.gameplay.showBotReasoning}
                  onchange={(e) => change("gameplay", "showBotReasoning", e.currentTarget.checked)}
                />
                Show bot reasoning
                {#if isFresh("gameplay.showBotReasoning")}<span class="saved">✓ saved</span>{/if}
              </label>
              <p class="help">
                Bots explain each move in the table feed. It can mention cards in the bot's hand.
                Improvised plays are always announced, whatever this says.
              </p>
            </details>
          {:else if activeTab === "shortcuts"}
            <h3>Keyboard shortcuts</h3>
            <label>
              <input
                type="checkbox"
                checked={$settings.shortcuts.enabled}
                onchange={(e) => change("shortcuts", "enabled", e.currentTarget.checked)}
              />
              Enable keyboard shortcuts
              {#if isFresh("shortcuts.enabled")}<span class="saved">✓ saved</span>{/if}
            </label>
            <p class="help">
              Shortcuts never fire while you're typing in a text field, and they stand down entirely
              while a dialog is open — the dialog owns the keyboard. <kbd>Esc</kbd>,
              <kbd>Enter</kbd> and <kbd>Tab</kbd> are reserved and can't be rebound: they close,
              confirm and navigate whatever is on screen. Press
              <kbd>{formatChord(liveBindings.toggleHelp, mac)}</kbd> anywhere for the cheat sheet,
              or
              <button class="linkish" onclick={openShortcutsHelp}>open it now</button>.
            </p>

            <div class="sc-actions">
              <button onclick={resetAllBindings} disabled={!anyCustomised}>
                Reset every binding
              </button>
              {#if isFresh("shortcuts.bindings")}<span class="saved">✓ saved</span>{/if}
            </div>

            {#if captureNote}
              <p class="sc-note" role="status">{captureNote}</p>
            {/if}

            {#each shortcutGroups as g (g.group)}
              <fieldset class="sc-group">
                <legend>{g.label}</legend>
                {#each g.rows as def (def.id)}
                  <div class="sc-row" class:conflict={isConflicted(def.id)}>
                    <span class="sc-label">
                      <span class="sc-name">{def.label}</span>
                      <span class="sc-desc">{def.hint}</span>
                      {#if isConflicted(def.id)}
                        <span class="sc-conflict"
                          >also bound to {conflictPartners(def.id)} — the one higher in this list wins</span
                        >
                      {/if}
                    </span>
                    <span class="sc-controls">
                      <button
                        class="sc-capture"
                        class:listening={capturing === def.id}
                        aria-label={capturing === def.id
                          ? `press a key for ${def.label}`
                          : `change the key for ${def.label}`}
                        onclick={() => startCapture(def.id)}
                        onkeydown={(e) => {
                          if (capturing === def.id) onCapture(def.id, e);
                        }}
                        onblur={() => {
                          if (capturing === def.id) capturing = null;
                        }}
                      >
                        {#if capturing === def.id}
                          press a key…
                        {:else if liveBindings[def.id] === ""}
                          unbound
                        {:else}
                          {formatChord(liveBindings[def.id], mac)}
                        {/if}
                      </button>
                      <button
                        class="sc-mini"
                        onclick={() => unbindShortcut(def.id)}
                        disabled={liveBindings[def.id] === ""}
                        title="turn this shortcut off">off</button
                      >
                      <button
                        class="sc-mini"
                        onclick={() => resetBinding(def.id)}
                        disabled={!isCustomised(def.id)}
                        title={`restore the default (${DEFAULTS[def.id] === "" ? "unbound" : formatChord(DEFAULTS[def.id], mac)})`}
                        >reset</button
                      >
                    </span>
                  </div>
                {/each}
              </fieldset>
            {/each}

            <p class="help">
              Bindings are matched on the character your layout produces, not on the physical key
              position, so <kbd>L</kbd> is the key printed L on your keyboard whatever layout you use.
              Only the rows you actually change are saved — everything else follows the shipped default,
              so if we retune one later you'll get the better key.
            </p>
          {:else if activeTab === "accessibility"}
            <h3>Accessibility</h3>
            <label>
              <input
                type="checkbox"
                checked={$settings.accessibility.reduceMotion}
                onchange={(e) => change("accessibility", "reduceMotion", e.currentTarget.checked)}
              />
              Reduce motion
              {#if isFresh("accessibility.reduceMotion")}<span class="saved">✓ saved</span>{/if}
            </label>
            <p class="help">
              Motion is always reduced when your device asks for it. Turn this on to reduce it on
              this site only.
            </p>

            <label class="slider-row">
              <span>Text size</span>
              <select
                value={$settings.accessibility.textScale}
                onchange={(e) =>
                  change(
                    "accessibility",
                    "textScale",
                    Number(e.currentTarget.value) as 0.9 | 1.0 | 1.2 | 1.5,
                  )}
              >
                <option value={0.9}>0.9× (compact)</option>
                <option value={1.0}>1.0× (default)</option>
                <option value={1.2}>1.2×</option>
                <option value={1.5}>1.5× (large)</option>
              </select>
              {#if isFresh("accessibility.textScale")}<span class="saved">✓</span>{/if}
            </label>

            <label>
              <input
                type="checkbox"
                checked={$settings.accessibility.colorblindPalette}
                onchange={(e) =>
                  change("accessibility", "colorblindPalette", e.currentTarget.checked)}
              />
              Use colour-blind-friendly seat palette
              {#if isFresh("accessibility.colorblindPalette")}<span class="saved">✓ saved</span
                >{/if}
            </label>
            <p class="help">
              Today this changes the ring on cards you can play from cyan to white, so it no longer
              looks like the blue blocking ring. The seat colours themselves do not change yet.
            </p>

            <label>
              <input
                type="checkbox"
                checked={$settings.accessibility.alwaysShowFocus}
                onchange={(e) =>
                  change("accessibility", "alwaysShowFocus", e.currentTarget.checked)}
              />
              Always show focus outlines
              {#if isFresh("accessibility.alwaysShowFocus")}<span class="saved">✓ saved</span>{/if}
            </label>
          {:else if activeTab === "advanced"}
            <h3>Advanced</h3>

            <!-- ADR 0125 §6 (ADR 0076's "Replay lives in Settings →
                 Advanced"): the first-use tips, and the tutorial. -->
            <div class="adv-section">
              <h4>Tips and the tutorial</h4>
              <label>
                <input
                  type="checkbox"
                  checked={!$settings.help.tipsOff}
                  onchange={(e) => change("help", "tipsOff", !e.currentTarget.checked)}
                />
                {L.showTips}
                {#if isFresh("help.tipsOff")}<span class="saved">✓ saved</span>{/if}
              </label>
              <p class="help">
                A short tip shows the first time you meet a page or a part of the table. Help, in
                the header and in the ⋯ menu at a table, shows a page's tips again.
              </p>
              <div class="adv-row">
                <button onclick={onShowAllTipsAgain}>{L.showAllTipsAgain}</button>
                <button onclick={onReplayTutorial}>
                  {L.replayTutorial}
                </button>
                {#if tipsReset}<span class="saved">✓ every tip will show again</span>{/if}
              </div>
            </div>

            <div class="adv-section">
              <h4>Export</h4>
              <p class="help">
                Copies your current settings as JSON. Paste into the Import box below on another
                device to carry your prefs across without a server sync.
              </p>
              <button onclick={onCopyExport}>
                {copyStatus === "copied" ? "✓ copied to clipboard" : "Copy settings to clipboard"}
              </button>
            </div>

            <div class="adv-section">
              <h4>Import</h4>
              <p class="help">
                Paste a settings JSON blob. Unknown fields are dropped, missing fields fall back to
                defaults — safe to paste an older export.
              </p>
              <textarea
                rows="6"
                placeholder="paste a settings JSON blob here"
                bind:value={importText}
                spellcheck="false"
              ></textarea>
              <div class="adv-row">
                <button onclick={onApplyImport} disabled={!importText.trim()}>Apply import</button>
                {#if importStatus}
                  <span class={`import-status ${importStatus.kind}`}>{importStatus.message}</span>
                {/if}
              </div>
            </div>

            <div class="adv-section">
              <h4>Settings fingerprint</h4>
              <p class="help">
                Short hash (FNV-1a, non-cryptographic) of your current settings. Useful to quote in
                a bug report so another user can tell whether they're running the same config.
              </p>
              <code class="fingerprint">{fp}</code>
            </div>

            <div class="adv-section">
              <h4>Reset</h4>
              <p class="help">
                Storage key: <code>localStorage["cmdctrl.settings.v1"]</code>. Reset scraps every
                value and restores defaults (including OS-pref sensing for reduced motion).
              </p>
              <button class="danger" onclick={onConfirmReset}>Reset all settings</button>
            </div>
          {/if}
        </section>
      </div>
      <!-- ADR 0125 §3.6: a hint for this dialog is drawn here, inside its
           focus trap. Renders nothing until a settings hint is up. -->
      <HintSlot />
    </div>
  </div>
{/if}

<style>
  /* Sept 2026 redesign: the settings shell shares the prompt-modal
     vocabulary (dimmed blur backdrop, flat raised panel), a left
     nav of quiet rows, and one grid row per setting — label and help
     on the left, the control on the right. Checkboxes render as
     switches, ranges get the gold accent. Markup is unchanged. */
  .settings-backdrop {
    position: fixed;
    inset: 0;
    background: var(--scrim);
    backdrop-filter: blur(6px);
    -webkit-backdrop-filter: blur(6px);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 200;
  }
  .settings-panel {
    background: var(--surface);
    color: var(--fg);
    border: 1px solid var(--border-strong);
    border-radius: 16px;
    width: min(780px, 92vw);
    max-height: min(88vh, 640px);
    display: flex;
    flex-direction: column;
    box-shadow: var(--shadow-lg);
    overflow: hidden;
  }
  header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 14px 18px 14px 22px;
    border-bottom: 1px solid var(--border);
  }
  header h2 {
    margin: 0;
    font-family: var(--font-display);
    font-size: 17px;
    font-weight: 700;
    letter-spacing: -0.01em;
    text-transform: none;
    color: var(--fg);
  }
  .close {
    width: 30px;
    height: 30px;
    padding: 0;
    border-radius: 8px;
    background: transparent;
    border: 1px solid transparent;
    color: var(--fg-muted);
    font-size: 20px;
    line-height: 1;
  }
  .close:hover {
    color: var(--fg);
    background: var(--overlay);
    border-color: var(--border);
  }
  .body {
    display: flex;
    flex: 1;
    min-height: 0;
  }
  nav {
    display: flex;
    flex-direction: column;
    gap: 2px;
    width: 180px;
    border-right: 1px solid var(--border);
    padding: 10px;
    flex-shrink: 0;
  }
  nav button {
    display: flex;
    align-items: center;
    height: 34px;
    padding: 0 10px;
    border-radius: 8px;
    border: 1px solid transparent;
    background: transparent;
    color: var(--fg-muted);
    text-align: left;
    font-size: 13px;
    font-weight: 500;
    justify-content: flex-start;
  }
  nav button:hover {
    background: var(--overlay-faint);
    color: var(--fg);
  }
  nav button.active {
    background: var(--surface-raised);
    color: var(--fg);
    font-weight: 600;
    border-color: var(--border);
  }
  section {
    flex: 1;
    padding: 18px 26px 22px;
    overflow-y: auto;
    min-width: 0;
  }
  section h3 {
    margin: 0 0 6px;
    font-family: var(--font-mono);
    font-size: 10.5px;
    letter-spacing: 0.14em;
    text-transform: uppercase;
    color: var(--fg-muted);
    font-weight: 600;
  }
  section h3:not(:first-child) {
    margin-top: 18px;
  }
  /* One row per setting. Switches (checkbox inputs) go to the right
     via flex order; the text nodes stay on the left. */
  label {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 9px 0;
    cursor: pointer;
    font-size: 13px;
    font-weight: 600;
    color: var(--fg);
    border-bottom: 1px solid var(--border);
  }
  label > input[type="checkbox"] {
    order: 2;
    margin-left: auto;
  }
  label .saved {
    order: 1;
    margin-left: auto;
  }
  label > input[type="checkbox"] ~ .saved,
  label.slider-row .saved {
    margin-left: 0;
  }
  label.inline {
    display: inline-flex;
    border-bottom: none;
    padding: 4px 0;
    margin-right: 14px;
    font-weight: 500;
  }
  label.inline > input[type="checkbox"] {
    order: 0;
    margin-left: 0;
  }
  label.slider-row > span:first-child {
    min-width: 11rem;
    flex: 1;
  }
  label.slider-row .value {
    min-width: 2.5rem;
    text-align: right;
    font-family: var(--font-mono);
    font-size: 12px;
    color: var(--fg-muted);
  }
  /* Switch: the native checkbox with appearance:none. */
  input[type="checkbox"] {
    appearance: none;
    -webkit-appearance: none;
    width: 38px;
    height: 22px;
    border-radius: 999px;
    background: var(--surface-hover);
    border: 1px solid var(--border-strong);
    position: relative;
    cursor: pointer;
    flex: 0 0 auto;
    margin: 0;
    transition:
      background 140ms var(--ease),
      border-color 140ms var(--ease);
  }
  input[type="checkbox"]::after {
    content: "";
    position: absolute;
    top: 2px;
    left: 2px;
    width: 16px;
    height: 16px;
    border-radius: 50%;
    background: var(--fg-muted);
    transition:
      left 140ms var(--ease),
      background 140ms var(--ease);
  }
  input[type="checkbox"]:checked {
    background: var(--accent);
    border-color: var(--accent-strong);
  }
  input[type="checkbox"]:checked::after {
    left: 18px;
    background: var(--accent-fg);
  }
  input[type="checkbox"]:focus-visible {
    outline: 2px solid var(--accent-strong);
    outline-offset: 2px;
  }
  /* Forced colours drop the track's and the knob's fill: name system ones. */
  @media (forced-colors: active) {
    input[type="checkbox"]::after {
      background: ButtonText;
    }
    input[type="checkbox"]:checked {
      background: Highlight;
    }
    input[type="checkbox"]:checked::after {
      background: HighlightText;
    }
  }
  input[type="range"] {
    flex: 0 0 180px;
    accent-color: var(--accent);
    margin: 0;
  }
  /* Shrinks: a long option must not push the panel sideways. */
  select {
    flex: 0 1 auto;
    min-width: 160px;
    padding: 6px 10px;
    font-size: 12.5px;
    margin: 0;
  }
  fieldset {
    border: 1px solid var(--border);
    border-radius: 10px;
    padding: 8px 14px 12px;
    margin: 12px 0;
    background: var(--surface-sunken);
  }
  fieldset[disabled] {
    opacity: 0.45;
  }
  legend {
    color: var(--fg-muted);
    font-size: 12px;
    font-weight: 600;
    padding: 0 6px;
  }
  .skins {
    border: 0;
    padding: 0;
    margin: 0 0 12px;
    background: none;
  }
  .skins legend {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 0;
    margin-bottom: 8px;
    font-size: 13px;
    color: var(--fg);
  }
  .skin-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(150px, 1fr));
    gap: 8px;
  }
  .skin {
    position: relative;
    display: flex;
    flex-direction: column;
    align-items: stretch;
    gap: 4px;
    padding: 10px;
    border-radius: var(--radius);
    border: 1px solid var(--border-strong);
    background: var(--surface-sunken);
    cursor: pointer;
  }
  .skin:hover {
    border-color: var(--accent-line);
  }
  .skin.on {
    border-color: var(--accent);
    box-shadow: 0 0 0 1px var(--accent);
  }
  .skin input {
    position: absolute;
    opacity: 0;
    pointer-events: none;
  }
  .skin:has(input:focus-visible) {
    outline: 2px solid var(--accent-strong);
    outline-offset: 2px;
  }
  .skin-swatch {
    display: flex;
    height: 22px;
    border-radius: 6px;
    overflow: hidden;
    border: 1px solid var(--border);
    margin-bottom: 4px;
  }
  .skin-swatch span {
    flex: 1;
  }
  .skin-swatch span:last-child {
    flex: 1.6;
  }
  .skin-name {
    font-weight: 600;
    font-size: 0.9rem;
  }
  .skin-blurb {
    font-size: 0.75rem;
    color: var(--fg-muted);
    line-height: 1.35;
  }
  .accent-row {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 9px 0;
    border-bottom: 1px solid var(--border);
  }
  .accent-row label {
    padding: 0;
    border-bottom: 0;
    margin-right: auto;
  }
  .accent-row input[type="color"] {
    width: 44px;
    height: 30px;
    padding: 2px;
    border: 1px solid var(--border-strong);
    border-radius: var(--radius-sm);
    background: var(--surface-sunken);
    cursor: pointer;
  }
  .help {
    color: var(--fg-muted);
    font-size: 11.5px;
    line-height: 1.45;
    margin: 4px 0 8px;
  }
  /* An option that exists only to be compared against another one.
     Flagged in the UI as well as in the code, because a setting that
     is going to disappear should not look permanent. */
  .experimental {
    margin-left: 6px;
    padding: 1px 5px;
    border-radius: 4px;
    border: 1px solid var(--accent);
    background: var(--accent-soft);
    color: var(--accent-strong);
    font-family: var(--font-mono);
    font-size: 9px;
    letter-spacing: 0.08em;
    text-transform: uppercase;
    font-weight: 600;
    vertical-align: middle;
  }
  .saved {
    color: var(--mint);
    font-family: var(--font-mono);
    font-size: 10px;
    letter-spacing: 0.08em;
    text-transform: uppercase;
  }
  kbd {
    background: var(--surface-raised);
    border: 1px solid var(--border);
    padding: 0 5px;
    border-radius: 4px;
    font-family: var(--font-mono);
    font-size: 10px;
    color: var(--fg-muted);
  }
  .danger {
    background: var(--danger-soft);
    border: 1px solid var(--danger-line);
    color: var(--danger);
    padding: 0.5rem 0.9rem;
    border-radius: var(--radius);
    cursor: pointer;
  }
  .danger:hover {
    background: color-mix(in srgb, var(--danger) 18%, transparent);
  }
  .adv-section {
    margin: 0 0 18px;
  }
  .adv-section h4 {
    margin: 0 0 4px;
    font-size: 13px;
    font-weight: 600;
    color: var(--fg);
  }
  .adv-section button {
    padding: 0.4rem 0.8rem;
    font-size: 12.5px;
  }
  .adv-section button.danger {
    background: var(--danger-soft);
    border-color: var(--danger-line);
    color: var(--danger);
  }
  .adv-section button.danger:hover:not(:disabled) {
    background: color-mix(in srgb, var(--danger) 18%, transparent);
  }
  .adv-section textarea {
    width: 100%;
    box-sizing: border-box;
    padding: 8px 10px;
    font-family: var(--font-mono);
    font-size: 11.5px;
    resize: vertical;
    margin: 0;
  }
  .adv-row {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    margin-top: 0.4rem;
  }
  .import-status.ok {
    color: var(--mint);
    font-size: 12px;
  }
  .import-status.err {
    color: var(--danger);
    font-size: 12px;
  }
  .fingerprint {
    background: var(--surface-sunken);
    border: 1px solid var(--border);
    padding: 0.25rem 0.5rem;
    border-radius: 6px;
    font-family: var(--font-mono);
    font-size: 12px;
    user-select: all;
  }
  .step-stops {
    margin-top: 12px;
  }
  /* #2877: a response category that narrows the one above it. */
  .response-sub {
    padding-inline-start: 1.5em;
  }
  /* ADR 0143 §3.1: the Gameplay tab's sections and its Advanced
     <details>. */
  .gp-section {
    margin-top: 18px;
  }
  .gp-heading {
    margin: 0 0 6px;
    font-size: 11.5px;
    font-weight: 700;
    letter-spacing: 0.08em;
    text-transform: uppercase;
    opacity: 0.8;
  }
  .pass-mode-choices {
    display: flex;
    flex-wrap: wrap;
    gap: 4px 18px;
  }
  .pass-mode-choices label {
    border-bottom: none;
  }
  .gp-advanced {
    margin-top: 22px;
    border-top: 1px solid var(--border);
    padding-top: 10px;
  }
  .gp-advanced > summary {
    cursor: pointer;
    margin-bottom: 0;
  }
  .gp-advanced[open] > summary {
    margin-bottom: 8px;
  }
  /* ADR 0143 §2.3: ten rows of two columns, My turn and Opponents'
     turns. Fits a 768 px panel side by side. */
  .step-stops-table {
    border-collapse: collapse;
    margin-top: 4px;
    font-size: 12.5px;
  }
  .step-stops-table th {
    font-weight: 500;
    text-align: left;
    padding: 4px 14px 4px 0;
  }
  .step-stops-table thead th {
    font-size: 11.5px;
    opacity: 0.75;
  }
  .step-stops-table td {
    padding: 4px 14px 4px 0;
    white-space: nowrap;
  }
  .step-stops-table input[type="checkbox"] {
    margin-left: 0;
    width: 30px;
    height: 18px;
    vertical-align: middle;
  }
  .step-stops-table input[type="checkbox"]::after {
    width: 12px;
    height: 12px;
  }
  .step-stops-table input[type="checkbox"]:checked::after {
    left: 14px;
  }
  .visually-hidden {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip: rect(0 0 0 0);
    white-space: nowrap;
  }

  /* ---- Shortcuts tab ------------------------------------------- */
  /* Every selector below is new and scoped to this component; nothing
     borrows a class from another component, which is how a previous
     PR shipped styles that silently did not apply. */
  .linkish {
    background: none;
    border: none;
    padding: 0;
    color: var(--accent);
    font: inherit;
    cursor: pointer;
    text-decoration: underline;
  }
  .sc-actions {
    display: flex;
    align-items: center;
    gap: 10px;
    margin: 6px 0 10px;
  }
  .sc-note {
    margin: 0 0 10px;
    padding: 7px 10px;
    border-left: 2px solid var(--accent);
    background: var(--accent-soft);
    border-radius: 0 8px 8px 0;
    color: var(--fg-muted);
    font-size: 11.5px;
    line-height: 1.45;
  }
  fieldset.sc-group {
    border: 1px solid var(--border);
    border-radius: 10px;
    padding: 4px 12px 8px;
    margin: 0 0 12px;
  }
  fieldset.sc-group legend {
    padding: 0 6px;
    font-family: var(--font-mono);
    font-size: 10px;
    letter-spacing: 0.1em;
    text-transform: uppercase;
    color: var(--fg-muted);
  }
  .sc-row {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 7px 0;
    border-bottom: 1px solid var(--border);
  }
  .sc-row:last-child {
    border-bottom: none;
  }
  .sc-label {
    display: flex;
    flex-direction: column;
    gap: 1px;
    min-width: 0;
    flex: 1 1 auto;
  }
  .sc-name {
    font-size: 12.5px;
    font-weight: 600;
    color: var(--fg);
  }
  .sc-desc {
    font-size: 11px;
    color: var(--fg-muted);
    line-height: 1.35;
  }
  .sc-conflict {
    font-size: 11px;
    color: var(--danger);
  }
  .sc-controls {
    display: flex;
    align-items: center;
    gap: 6px;
    flex: 0 0 auto;
  }
  .sc-capture {
    min-width: 92px;
    padding: 5px 10px;
    border-radius: 6px;
    border: 1px solid var(--border-strong);
    background: var(--surface-raised);
    color: var(--fg);
    font-family: var(--font-mono);
    font-size: 11px;
    cursor: pointer;
  }
  .sc-capture:hover {
    background: var(--surface-hover);
  }
  .sc-capture.listening {
    border-color: var(--accent);
    background: var(--accent-soft);
    color: var(--accent-strong);
  }
  .sc-row.conflict .sc-capture {
    border-color: var(--danger);
  }
  .sc-mini {
    padding: 4px 7px;
    border-radius: 6px;
    border: 1px solid var(--border);
    background: transparent;
    color: var(--fg-muted);
    font-size: 10px;
    letter-spacing: 0.06em;
    text-transform: uppercase;
    cursor: pointer;
  }
  .sc-mini:hover:not(:disabled) {
    color: var(--fg);
    border-color: var(--border-strong);
  }
  .sc-mini:disabled {
    opacity: 0.35;
    cursor: default;
  }
  /* Phone width (#2519): the 180px column left ~150px for a tab's
     content. Below the app's usual phone breakpoint the nav becomes a
     horizontally scrolling strip above the content, so every tab gets
     the full panel width. Still real buttons in DOM order, so Tab
     order and the active tab (aria-current) work as on desktop. */
  @media (max-width: 599px) {
    .settings-panel {
      width: 96vw;
    }
    .body {
      flex-direction: column;
    }
    nav {
      flex-direction: row;
      width: auto;
      border-right: none;
      border-bottom: 1px solid var(--border);
      padding: 8px 10px;
      overflow-x: auto;
      flex-shrink: 0;
    }
    nav button {
      flex-shrink: 0;
      white-space: nowrap;
    }
    section {
      padding: 14px 14px 18px;
    }
    /* Rows built for a 550px content column: let them wrap instead of
       pushing the panel sideways. */
    label.slider-row {
      flex-wrap: wrap;
    }
    label.slider-row > span:first-child {
      min-width: 0;
      flex: 1 1 100%;
    }
    input[type="range"] {
      flex: 1 1 140px;
      min-width: 0;
    }
    select {
      min-width: 0;
      max-width: 100%;
    }
    .sc-row {
      flex-wrap: wrap;
    }
  }
</style>
