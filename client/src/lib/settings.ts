import { get, type Writable } from "svelte/store";
import { guardedWritable } from "./guardedStore";
import { onDuck, setCategoryVolume, setMasterVolume, setMuted } from "./sounds";
import { setMusicDuck, setMusicMuted, setMusicVolumeMultiplier } from "./music";
import { setAnimationConfig } from "./animations";
import { STEP_IDS, NO_PRIORITY_STEPS, hasOwnStop, type StepID } from "./turn";
import { sanitizeOverrides } from "./shortcuts";
import { DEFAULT_STACK_STYLE, isStackStyle, type StackStyle } from "./stackLane";
import { DEFAULT_SKIN, isSkin, normalizeAccent, type Skin } from "./skins";
import { DEFAULT_TABLE_LAYOUT, isTableLayout, type TableLayout } from "./tableLayout";
import {
  DEFAULT_OPPONENT_CARD_FACING,
  isOpponentCardFacing,
  type OpponentCardFacing,
} from "./opponentCardFacing";
import { normalizeSeen } from "./hints/seen";
import { DEFAULT_EFFECTS_MODE, isEffectsMode, type EffectsMode } from "./tableEffects";
import { DEFAULT_PLAYMATS_MODE, isPlaymatsMode, type PlaymatsMode } from "./playmatMode";

// Settings is the client-wide preferences schema. Every toggle the
// Settings panel surfaces maps to a field here. Persisted to
// localStorage under STORAGE_KEY so preferences survive reloads,
// and broadcast via a Svelte writable so components react live
// without page refresh.
//
// Schema is versioned — bumping SETTINGS_VERSION and adding a
// migration in `migrate` lets us evolve the shape without stranding
// users on old JSON. Current version is 1. Absorbs the pre-S11.5
// `cmdctrl.muted` legacy key so mute state is preserved across the
// introduction of this module.
//
// Nothing in this module touches the DOM. Reactive application of
// settings is handled by consumers ($effect blocks in App.svelte,
// Settings.svelte, etc.), so this module stays testable from plain
// JS and safe to import from SSR contexts.

export interface Settings {
  // Schema version. Bump when fields change shape; add a migration.
  __version: number;

  audio: {
    // Master mute for every SFX. Replaces the pre-S11.5
    // localStorage["cmdctrl.muted"] flag.
    muted: boolean;
    // 0..100 linear; sounds.ts applies as multiplier on HTMLAudioElement.volume.
    masterVolume: number;
    // ADR 0209 §2: one 0..100 volume per sound category, under the master
    // volume and the mute. `effectsVolume` is the effects bus (the generic
    // cues and signature effects); before settings v29 it was the one
    // volume for every sound, and v29 copies it into the others.
    interfaceVolume: number;
    cardsVolume: number;
    combatVolume: number;
    effectsVolume: number;
    voiceVolume: number;
    // Music is scaffolded for a future music track; no-op until then.
    musicVolume: number;
  };

  animations: {
    // Master toggle for transitions + tweens. Auto-off if the OS
    // signals prefers-reduced-motion: reduce at first load; user
    // override persists thereafter.
    enabled: boolean;
    // Multiplier on tween/transition durations. Values >1 slow
    // animations down; <1 speed them up. Typed as one of a fixed
    // set so the UI can use a radio select.
    speed: 0.5 | 1 | 1.5 | 2;
    // Per-effect toggles. Disabled when `enabled === false`
    // regardless of the individual flag.
    cardDraw: boolean;
    cardPlay: boolean;
    cardTap: boolean;
    cardUntap: boolean;
    cardFlip: boolean;
    particlesEtb: boolean;
    damagePopups: boolean;
    // ADR 0121 §7: dice and coins tumble at the roller's seat. Off (or
    // the master switch off, or reduced motion) the result still shows,
    // settled, for the same hold; only the motion goes.
    dice: boolean;
    // ADR 0134 §5: attackers lunge and hits land. Off (or the master
    // switch off, or reduced motion) combat shows as it did before:
    // badges, the life popup, the log and the first-strike text cue.
    combat: boolean;
    // ADR 0119 amendment 2026-10-16 §D: a trace in the caster's seat
    // colour runs from an item's source to the stack as it goes on. Off
    // (or the master switch off, or reduced motion) the card still
    // appears and the arrows still draw; only the trace goes.
    stackArrival: boolean;
    // ADR 0209 §1, #4396: the generic table effects (destroy, exile,
    // sacrifice, bounce, counterspell, planeswalker, board wipe). Full
    // plays each cue (at most 1.5 s, scaled by animations.speed); Short
    // cuts each to 0.8 s; Off plays no motion. In every mode the sound
    // still plays, and with Off (or the master switch off, or reduced
    // motion) a still outcome badge says what happened.
    effects: EffectsMode;
  };

  display: {
    // The skin: a block of colour tokens in app.css (lib/skins.ts).
    // Stored under its pre-skins name, "theme", so the synced account
    // copy keeps working.
    theme: Skin;
    // A custom accent colour (#rrggbb) over the skin's own, or "" for
    // the skin's. The rest of the accent family is derived from it.
    accent: string;
    // Battlefield card size. Applied as a CSS var so re-tuning a
    // preference re-renders without DOM rebuilds.
    cardSize: "small" | "medium" | "large";
    // Hand fan vs. stack — fan is the existing S06 default.
    handLayout: "fan" | "stacked";
    // Table layout (Sept 2026 redesign). "quadrant" (default) keeps
    // the around-the-table seating (next seat bottom-left, the two
    // across-table seats on top); "row" puts every opponent in turn
    // order across the top and gives your panel the full width.
    //
    // #956 note: at THREE players those two seat the table the same
    // way — the viewer needs the whole bottom row there. Since #4066
    // the row layout splits the table evenly between your board and the
    // opponents' row, and quadrant keeps its shorter top row.
    //
    // "focus" (#2336) is the row arrangement split evenly: your board is
    // the bottom half, and every opponent is a summary in the top half,
    // whatever opponentDetail and expandActivePlayer say, and you
    // hover or click an avatar to see a whole board. See tableLayout.ts.
    tableLayout: TableLayout;
    // #4555: which way the cards on a top-row (flipped) opponent's panel
    // face. "them" (the default, how the table has always looked) draws
    // them turned 180°, facing their owner across the table as at a real
    // one. "me" draws them upright, facing the viewer, so the art, text,
    // P/T and counters read without tilting your head. It changes how the
    // cards are drawn and nothing else: the rows, the piles, the identity
    // and which seat sits where stay put. Synced: a taste, not a screen.
    opponentCardFacing: OpponentCardFacing;
    // #1467, ADR 0119 §1: how the stack is drawn. "pile" (the default
    // since v17) is a pile of large, readable cards on the left of the
    // table; phones and short boards draw "compact" instead, without
    // changing this value. "compact" is the docked card in the
    // top-left attention strip. The other three float a lane over the
    // middle of the table while the stack or pending triggers are
    // live — "fan" (cards with arrows to their targets), "spotlight"
    // (the next item large, the queue beside it) and "ribbon" (a
    // numbered row). The board grid never reflows for any of them; see
    // lib/stackLane.ts.
    stackStyle: StackStyle;
    // How an opponent's board is drawn. "summary" (the default)
    // renders a dense read-out — life, untapped mana by colour,
    // creature pips carrying P/T — and expands that seat to a full
    // board when an interaction needs card-level clicks. "full"
    // keeps every opponent rendered as cards at all times, which is
    // how the table worked before.
    //
    // The summary exists because card size is a share of panel
    // height with a clamp() floor (the #858 ramp): past the floor a
    // small panel stops shrinking its cards and starts clipping them,
    // which is #956. A representation that degrades by CHANGING
    // rather than SCALING has no floor to hit. See seatSummary.ts.
    opponentDetail: "summary" | "full";
    // Expand the active player's panel for the duration of their
    // turn. On by default: it changes on a turn boundary, so it
    // cannot land mid-click the way a "something interesting
    // happened" trigger would. Off means a seat only ever expands
    // from something the viewer did — a targeting prompt, block or
    // attack mode. With expandStyle "reflow" it also gates the reflow,
    // under full boards as well as summaries (#4065).
    expandActivePlayer: boolean;
    // TEMPORARY. Which mechanism makes room for the active player.
    //
    // "reflow" (ADR 0077 §6 as amended 2026-10-16, #4065): on an
    // opponent's turn, with every opponent in one row, the active
    // opponent's board takes most of the row and the others shrink to
    // an avatar card (expansion.ts, decideReflow). Every panel stays in
    // one plane, so CombatArrows measures both endpoints against
    // boardEl. "overlay" is not built: it keeps the boards equal. The
    // ADR 0120 overlay a hovered avatar opens is a different thing and
    // works under both.
    //
    // Both ship so they can be compared in a real game. ONE OF THEM
    // IS GOING TO BE DELETED along with this setting once that
    // comparison has an answer — don't build anything else on it.
    expandStyle: "reflow" | "overlay";
    // Hover preview delay in milliseconds, 0..1000. S11 hover
    // preview reads this as its activation threshold.
    hoverDelayMs: number;
    // Show opponent hand count badge on their panel. Existing
    // behaviour is always-on; this lets a viewer who finds it
    // distracting hide it.
    showOpponentHandCount: boolean;
    // #2209 (was #1954's single `artOnlyCards`). Where a card is drawn
    // as an art tile — Scryfall's art_crop with a name strip, its P/T
    // or loyalty, counters, status marks and keyword chips — instead
    // of the full card. The hover zoom always shows the whole card.
    // The stack, prompts, catalog, deck views and every face-down card
    // are untouched. Not in practiceTable's forced list on purpose.
    //   battlefieldArt — every permanent on the battlefield. Default ON
    //                    (owner answer 1, 2026-10-04).
    //   handArt        — the viewer's own hand. Default OFF: the hand is
    //                    where a player reads what a card does.
    battlefieldArt: boolean;
    handArt: boolean;
    // ADR 0128: whose playmats are drawn behind the battlefields.
    // "all" (the default) draws every player's, "mine" only yours,
    // "off" none. Per device: it is about this screen (a low-power
    // phone, a window where someone else's art is a distraction), not
    // about the person. Having a playmat of your own is an account
    // matter and lives on the server (PUT /me/playmat), not here.
    playmats: PlaymatsMode;
    // ADR 0179: show the links to buy the real cards (Decks, Catalog),
    // when the operator has configured a shop. Default on; off hides
    // every one. Per person: a signed-in account's choice follows it,
    // a guest's stays in this browser.
    shopLinks: boolean;
    // #4556: the quiet flourishes on battlefield cards that have a
    // keyword: flying hovers, reach leans up, deathtouch has a dark edge,
    // first and double strike carry blades, lifelink glows red. Default
    // on. Off draws none of them; the keyword chips are untouched. With
    // reduced motion (or the animations master switch off) the motion
    // goes and the still cues stay, whatever this says about them.
    keywordFlourishes: boolean;
  };

  gameplay: {
    // Confirm-before-exit when navigating away from an active game.
    confirmExit: boolean;
    // ADR 0143 §2.1 (schema v24): the one Auto-pass choice, replacing
    // autoPassPriority, smartAutoPass and alwaysStopOpponentStack.
    //   "smart"   (default) stops at a ticked step when there is
    //             something to do there, and at an opponent's spell,
    //             combat once attackers are declared, and an opponent's
    //             end step when the viewer can respond. Passes the rest.
    //   "careful" Smart, plus every opponent spell and ability, answer
    //             or not.
    //   "manual"  never passes for the viewer.
    // The rules live in autopassDecision.ts.
    passMode: PassMode;
    // Per-step stops (S13). For each priority-granting step, true
    // means "stop here when priority lands on me" and false means
    // "auto-pass through it". Untap and Cleanup are not stoppable
    // (they don't grant priority) and are absent from this map.
    // Defaults seeded by defaultStepStops().
    // ADR 0143 §2.3 (schema v25): this is the My-turn column, read
    // while the viewer is the active player.
    stepStops: Record<string, boolean>;
    // ADR 0143 §2.3 (schema v25): the Opponents'-turns column, read on
    // every other player's turn. Same keys as stepStops; starts empty
    // (defaultOpponentStepStops), because the key windows already stop
    // the viewer whenever they can answer something on an opponent's
    // turn.
    stepStopsOpponents: Record<string, boolean>;
    // S15: mana-cost enforcement. When true, the client tags every
    // cast_spell action with `strict: true, auto_tap: true` (ADR
    // 0118 §1; and, since #1296, every catalog activate_ability the
    // same way — manaEnforcement.ts) and the server taps what the
    // pool is missing and gates the cast on the payment (plus
    // commander tax for casts from the command zone). Default true
    // since ADR 0118 (settings v19); false is the sandbox / paper
    // tracking posture. A card the board can't pay for still offers
    // "Cast anyway (pay on paper)", which casts with `force_cast: true`.
    strictMana: boolean;
    // #1968 (replacing #1530's alwaysAskTriggerOrder): when to raise
    // the CR 603.3b "order your triggers" prompt. "when_it_matters"
    // (default) lets the server order a batch whose order cannot change
    // the game (#1511's prowess, #1968's copies of one ability);
    // "always" asks for every batch; "never" never asks and puts the
    // batch on the stack in the order it triggered. The decision is the
    // server's, so the server holds the seat's copy and the client keeps
    // it in step (triggerOrderPref.ts).
    triggerOrder: TriggerOrderMode;
    // ADR 0127 §3: standing answers to repeated prompts ("never pay
    // for Rhystic Study"), one per prompt key. Ask is the absence of a
    // rule. `card` and `prompt` are display copies so Settings can list
    // the rules without a game. The server holds the seat's copy and
    // answers for the player (autoAnswerPref.ts keeps it in step).
    // At most MAX_AUTO_ANSWERS. Default empty.
    autoAnswers: AutoAnswerRule[];
    // #2871 (schema v23): a ticked step stops only when the viewer has
    // a real play there. On their own main phase that is anything
    // castable or playable, a land included; elsewhere it is a move in
    // an enabled "Stop for" category. Defaults on. Off, every ticked
    // step demands a click. Until v23 this was the first half of
    // smartAutoPass, and the v23 migration copies that setting.
    stepStopsOnlyWhenCanAct: boolean;
    // #1307: what counts as a response, in every pass mode (ADR 0143
    // §2.5: read always, so never greyed out). Each is a
    // category of the viewer's own legal moves; mana abilities and
    // land plays are never responses. All on by default except
    // respondUntargetedAbilities (#2853, schema v22),
    // respondValueInstants (#2877, schema v31) and
    // respondOtherSpecialActions (#2861, schema v32).
    //   respondCounterspells       — casts / activations that target the stack
    //   respondInstants            — any other instant-speed cast
    //   respondAbilities           — any other activated ability that
    //                                targets or protects (a sacrifice
    //                                outlet, regeneration, a pump)
    //   respondUntargetedAbilities — any other non-mana activated
    //                                ability: pure value (Mind Stone, a
    //                                fetch land, cycling). Off by
    //                                default: not interaction.
    //   respondTurnFaceUp          — #2861 (schema v32): turning a
    //                                face-down creature face up (morph,
    //                                disguise, a manifested card). It
    //                                can answer a spell, so it is on by
    //                                default.
    //   respondOtherSpecialActions — #2861 (schema v32): every other
    //                                special action (foretell, suspend,
    //                                plot, unlock). Off by default
    //                                (owner, 2026-10-30). Until v32 the
    //                                two were respondSpecialActions.
    //   respondValueInstants       — #2877 (schema v31): a value
    //                                instant (Opt, Brainstorm: a cast
    //                                the server marks value_only) also
    //                                counts on an opponent's stack item.
    //                                Off by default (owner, 2026-10-30,
    //                                option (a)); it counts in an
    //                                opponent's combat and end step
    //                                either way, and never without
    //                                respondInstants.
    respondCounterspells: boolean;
    respondInstants: boolean;
    respondValueInstants: boolean;
    respondAbilities: boolean;
    respondUntargetedAbilities: boolean;
    respondTurnFaceUp: boolean;
    respondOtherSpecialActions: boolean;
    // #1307 bluffing (Smart pass mode only, ADR 0143 §4.3). When smart autopass would pass a window you
    // cannot answer, act as if you could instead, so a pause gives
    // nothing away.
    //   bluffCounterspell — represent a counter: bluff at an
    //                       opponent's item on the stack.
    //   bluffInstant      — represent an instant: bluff there and in
    //                       the other key windows (combat, an
    //                       opponent's end step).
    //   bluffMode         — "timed" holds for a random delay between
    //                       the two bounds then passes; "manual"
    //                       holds until you click next.
    // Both bluffs also need the in-game bluff toggle (bluff.ts),
    // which starts on at game load when either is set.
    bluffCounterspell: boolean;
    bluffInstant: boolean;
    bluffMode: "timed" | "manual";
    bluffDelayMinMs: number;
    bluffDelayMaxMs: number;
    // #323: when every item on the stack is one the viewer put
    // there, auto-pass instead of asking "Counter or Pass?" about
    // your own spell. Defaults on — casting is already the
    // decision, so the follow-up click is pure friction. A stack
    // that holds ANY opponent item still stops, and the session
    // "hold" toggle (holdPriority.ts, surfaced in the action dock
    // and the stack card) suspends this per-window when you do want
    // to respond to your own spell or trigger. Flip off to restore
    // the pre-#323 "every stack stops" behaviour permanently.
    autoPassOwnStack: boolean;
    // #170: right-click any card for a per-card override menu —
    // move between zones, add / remove counters, mark damage,
    // declare combat by hand. Off by default, so right-click keeps
    // its historic meaning (the mana / activated-ability popover)
    // until a player opts in. NOT gated on the admin role: every
    // action the menu can send is already gated server-side to the
    // caller's own cards (requireCardController), so a seated
    // player who turns it on gains a surface, not authority.
    adminOverrides: boolean;
    // S31 sub-PR 8: surface a bot's stated reasoning in the table
    // feed. Bots always announce an improvisation — that disclosure
    // is mandatory and this toggle does not touch it — but the
    // per-move "why" is debug output and off by default.
    //
    // Worth knowing before turning it on: a bot's reasoning can
    // mention cards in its OWN hand. That is a disadvantage to the
    // bot, not a leak of yours (a policy never sees another seat's
    // hidden state), but it does make the game easier.
    showBotReasoning: boolean;
    // ADR 0105 (#1789): mark what you can do right now — a ring on a
    // castable card or a playable land, "N ready" on a pile — while
    // you owe a decision. Off removes only that positive treatment;
    // the dimming of a card you cannot play is a gate and stays.
    highlightLegalActions: boolean;
    // #2956 (ADR 0147): when an attacker's damage covers lethal for
    // every creature blocking it, assign it for me: lethal to each
    // blocker, the rest to the player with trample or to the last
    // blocker without. Short of that, the prompt still asks, pre-filled.
    autoAssignCombatDamage: boolean;
    // #3586: what the declare-attackers step starts with. "ask" is
    // today's behaviour (nothing staged, the primary reads No
    // attacks); "all" pre-stages every eligible creature when exactly
    // one opponent is attackable; "none" declares no attackers by
    // itself unless a stop, a hold or a combat prompt applies. See
    // attackDefault.ts. Client-only: no wire is involved.
    attackDefault: AttackDefaultMode;
  };

  shortcuts: {
    // Master switch for the global keymap. Off leaves every local
    // handler alone — modals still close on Escape, prompts still
    // confirm on Enter, cards are still operable from the keyboard.
    // Only the global layer stands down.
    enabled: boolean;
    // OVERRIDES ONLY. A row the user has never touched is absent
    // here and resolves against shortcuts.ts's current default, so
    // retuning a default reaches everyone who did not deliberately
    // choose otherwise. An explicit unbind is stored as "" — which
    // is exactly why this can't be a full map with holes.
    //
    // Keys are ShortcutID; typed as a loose record so settings.ts
    // does not have to move whenever an action is added, and
    // sanitized on the way in by shortcuts.sanitizeOverrides.
    bindings: Record<string, string>;
  };

  accessibility: {
    // Honours the OS prefers-reduced-motion signal at first load;
    // subsequent flips persist as explicit overrides.
    reduceMotion: boolean;
    // CSS --font-scale multiplier. 1.0 = browser default.
    textScale: 0.9 | 1.0 | 1.2 | 1.5;
    // Colour-blind-friendly seat palette override. Swaps colors.ts
    // default palette for an alternate set.
    colorblindPalette: boolean;
    // Always-visible focus outlines. Overrides :focus-visible
    // suppression on buttons + inputs.
    alwaysShowFocus: boolean;
  };

  // ADR 0125 §4: the first-use hints. Both fields are per person, so a
  // signed-in person's seen hints follow them to every browser, and a
  // guest's stay in this one.
  help: {
    // Hint id → the version the person last dismissed (lib/hints/). A
    // hint is unseen when its id is missing or its stored version is
    // lower than its own, so bumping a hint's version offers it again.
    // Ids this client does not know are KEPT: an older tab must not
    // drop a newer client's hints. Only retired ids (hints/retired.ts)
    // are dropped. Merged by union at sign-in and on a 412, never
    // field-wins (settingsSync.ts).
    seen: Record<string, number>;
    // "Hide tips": no hint is offered until it is switched back on.
    tipsOff: boolean;
  };
}

export const SETTINGS_VERSION = 32;
const STORAGE_KEY = "cmdctrl.settings.v1";
const LEGACY_MUTED_KEY = "cmdctrl.muted";

// defaultStepStops seeds the per-step stops map. The defaults match
// MTG Online's standard "stops" — the active player gets stopped on
// their main phases and combat declarations; everyone else passes
// through routine begin/end-step priority unless they opt in.
// Untap and Cleanup are excluded because they don't grant priority
// (CR 502.4 / 514.3); the server's NoPriority sentinel makes any
// attempt to pass during them a no-op anyway. The first-strike combat
// damage step is excluded too, for a different reason: it shares the
// combat_damage stop (turn.ts `stopKeyFor`), so the map keeps the same
// keys it always had and no stored blob needs migrating.
//
// ADR 0143 §2.3 (schema v25): stepStops is the My-turn column, and its
// default no longer ticks the end step, because you rarely act in your
// own. The Opponents'-turns column (stepStopsOpponents) starts empty:
// the key windows already stop you whenever an opponent's turn gives
// you something to answer.
export function defaultStepStops(): Record<string, boolean> {
  return stepStopsWith([
    "precombat_main",
    "declare_attackers",
    "declare_blockers",
    "postcombat_main",
  ]);
}

/** The Opponents'-turns column's default: nothing ticked (ADR 0143 §2.3). */
export function defaultOpponentStepStops(): Record<string, boolean> {
  return stepStopsWith([]);
}

// legacyDefaultStepStops is the one grid every player had by default
// from v2 to v24, end step included, before it applied to every turn.
// The v2 → v3 and v24 → v25 migrations compare a stored grid with it
// to tell an untouched grid from a tuned one.
function legacyDefaultStepStops(): Record<string, boolean> {
  return stepStopsWith([
    "precombat_main",
    "declare_attackers",
    "declare_blockers",
    "postcombat_main",
    "end",
  ]);
}

function stepStopsWith(ticked: readonly StepID[]): Record<string, boolean> {
  const out: Record<string, boolean> = {};
  const opted: ReadonlySet<StepID> = new Set(ticked);
  for (const id of STEP_IDS) {
    if (!hasOwnStop(id)) continue;
    out[id] = opted.has(id);
  }
  return out;
}

// normalizeStepStops keeps a stored grid's boolean entries for steps
// that grant priority, and drops everything else. Anything that is not
// a plain object is null.
function normalizeStepStops(v: unknown): Record<string, boolean> | null {
  if (!v || typeof v !== "object" || Array.isArray(v)) return null;
  const out: Record<string, boolean> = {};
  for (const id of STEP_IDS) {
    if (!hasOwnStop(id)) continue;
    const val = (v as Record<string, unknown>)[id];
    if (typeof val === "boolean") out[id] = val;
  }
  return out;
}

// prefersReducedMotion reads the OS hint without subscribing. Used
// to pick the initial default for accessibility.reduceMotion when
// the user has no saved settings yet. SSR-safe.
function prefersReducedMotion(): boolean {
  if (typeof window === "undefined" || !window.matchMedia) return false;
  return window.matchMedia("(prefers-reduced-motion: reduce)").matches;
}

/**
 * reducedMotion is true when the setting or the device asks for less
 * motion. A blob saved before the device's setting was turned on still
 * says reduceMotion: false, so the setting alone is not the answer.
 */
export function reducedMotion(s: Settings): boolean {
  return s.accessibility.reduceMotion || prefersReducedMotion();
}

// defaultSettings assembles a fresh Settings object with reasonable
// defaults. Call-site runs once at first load or on reset.
export function defaultSettings(): Settings {
  const reduced = prefersReducedMotion();
  return {
    __version: SETTINGS_VERSION,
    audio: {
      muted: false,
      masterVolume: 80,
      interfaceVolume: 100,
      cardsVolume: 100,
      combatVolume: 100,
      effectsVolume: 100,
      voiceVolume: 100,
      // Music is off for a new visitor (#3344). Sound effects stay on:
      // they follow `muted`, which is left alone. A returning visitor's
      // stored musicVolume is merged over this default, so it stays.
      musicVolume: 0,
    },
    animations: {
      // If the OS asks for reduced motion, we start with animations
      // off — but the user can flip them on without overriding the
      // OS pref for other apps (our storage is per-site).
      enabled: !reduced,
      speed: 1,
      cardDraw: true,
      cardPlay: true,
      cardTap: true,
      cardUntap: true,
      cardFlip: true,
      particlesEtb: true,
      damagePopups: true,
      dice: true,
      combat: true,
      stackArrival: true,
      effects: DEFAULT_EFFECTS_MODE,
    },
    display: {
      theme: DEFAULT_SKIN,
      accent: "",
      cardSize: "medium",
      handLayout: "fan",
      // Row from #2433 (owner decision): opponents in one row along the
      // top, the viewer's board under them.
      tableLayout: DEFAULT_TABLE_LAYOUT,
      opponentCardFacing: DEFAULT_OPPONENT_CARD_FACING,
      // v17 default: the pile (ADR 0119 §1, owner answer 1). It was
      // compact from v14, until the owner picked the pile.
      stackStyle: DEFAULT_STACK_STYLE,
      // Full from #2433 (owner decision). It was summary from v11,
      // because the full boards clipped at small panel sizes (#956);
      // #2336 sized boards by relevance and fitted every row to its
      // panel, so a full opponent board no longer clips or scrolls.
      opponentDetail: "full",
      // v11 default: on. Expanding the active player is the one
      // automatic expansion that cannot surprise you mid-click,
      // because it happens on a turn boundary.
      expandActivePlayer: true,
      // Overlay from #2433 (owner decision). It was reflow from v11,
      // which keeps combat arrows in one plane. Temporary; see the
      // field comment.
      expandStyle: "overlay",
      hoverDelayMs: 300,
      showOpponentHandCount: true,
      // v16 defaults (#2209): art tiles on the battlefield, full cards
      // in the hand.
      battlefieldArt: true,
      handArt: false,
      // ADR 0128: every player's playmat is drawn, until the player
      // turns them down.
      playmats: DEFAULT_PLAYMATS_MODE,
      // ADR 0179 default: shown (owner rule, #3444).
      shopLinks: true,
      // #4556 default: shown.
      keywordFlourishes: true,
    },
    gameplay: {
      confirmExit: true,
      // ADR 0143 §2.1 default: Smart.
      passMode: DEFAULT_PASS_MODE,
      stepStops: defaultStepStops(),
      stepStopsOpponents: defaultOpponentStepStops(),
      // ADR 0118 §1 default: on. A spell costs what it says, and a
      // click taps the lands for it. Off (the S15 default) is the
      // sandbox / paper-tracking posture, still a supported choice.
      strictMana: true,
      // #1968 default: ask only when the order can change the game.
      triggerOrder: DEFAULT_TRIGGER_ORDER,
      // ADR 0127 default: no rules; every prompt is asked.
      autoAnswers: [],
      // #2871 default: on. The step-stops grid is the intent
      // affordance; this lets it mean "stop if I can do something
      // here" instead of "stop every time."
      stepStopsOnlyWhenCanAct: true,
      // #1307 defaults: every response category counts, and an
      // opponent's spell you can't answer passes. #2853: except an
      // untargeted ability, which is not interaction.
      respondCounterspells: true,
      respondInstants: true,
      // #2877 default: off. A value instant has nothing to answer on the
      // stack; the stops in combat and at an opponent's end step stay.
      respondValueInstants: false,
      respondAbilities: true,
      respondUntargetedAbilities: false,
      // #2861 defaults (owner, 2026-10-30): turning a face-down creature
      // face up can answer a spell; foretell, suspend, plot and unlock
      // answer nothing.
      respondTurnFaceUp: true,
      respondOtherSpecialActions: false,
      // #1307 bluff defaults: off, timed, 1.5–4 s. A bluff slows the
      // table, so nobody gets one they didn't ask for.
      bluffCounterspell: false,
      bluffInstant: false,
      bluffMode: "timed",
      bluffDelayMinMs: 1500,
      bluffDelayMaxMs: 4000,
      // #323 default: ON. "I cast it" is already the decision; the
      // client shouldn't ask you to confirm it. Opponent items on
      // the stack still stop, and the in-game "hold" toggle is the
      // per-window opt-out.
      autoPassOwnStack: true,
      // #170 default: OFF. Right-click keeps meaning "show this
      // permanent's abilities" until the player opts in to the
      // override menu.
      adminOverrides: false,
      // S31 default: OFF. The improvisation announcement is shown
      // regardless; this only adds the per-move narration, which is
      // a debug surface and a lot of lines.
      showBotReasoning: false,
      // ADR 0105 default: ON, for everyone (owner decision 4).
      highlightLegalActions: true,
      // #2956 default: ON. When the damage kills every blocker, the
      // split has nothing left to choose.
      autoAssignCombatDamage: true,
      attackDefault: DEFAULT_ATTACK_DEFAULT,
    },
    shortcuts: {
      // v10 default: ON. The defaults are chosen not to collide with
      // a browser or OS reservation and the dispatcher refuses to
      // fire while a text field has focus or a modal is up, so
      // shipping the keymap live is what makes the game feel faster
      // for someone who never opens this panel. The switch exists
      // for the player who wants none of it.
      enabled: true,
      // No overrides until the player makes one. See the field
      // comment on Settings["shortcuts"]["bindings"].
      bindings: {},
    },
    accessibility: {
      reduceMotion: reduced,
      textScale: 1.0,
      colorblindPalette: false,
      alwaysShowFocus: false,
    },
    help: {
      seen: {},
      tipsOff: false,
    },
  };
}

// --- per-person and per-device fields (ADR 0110 §4, owner answer 5) ---
//
// A signed-in person's settings follow them to every browser they sign
// in on, except the ones that belong to the SCREEN or the machine. The
// split is decided here, field by field, and nowhere else:
//
//   "synced"  per person. Uploaded to the account (PUT /me/settings) and
//             applied from it at sign-in. How someone plays and what
//             they like the table to look like.
//   "device"  per device. Never leaves this browser. Volumes (speakers
//             versus headphones), anything that depends on screen size
//             (#956), and the two settings that follow the OS
//             reduced-motion signal at runtime.
//
// The type makes the map exhaustive: a field added to Settings without
// a line here is a compile error, and settingsSyncFields.test.ts fails
// too. Nobody can ship a setting without deciding where it lives.
//
// The practice table (practiceTable.ts) forces four fields. Two are
// synced (strictMana, passMode) and settingsSync.ts never
// uploads their forced values; two are per device (tableLayout,
// cardSize) and never upload at all.

export type SettingsGroup = Exclude<keyof Settings, "__version">;
export type FieldScope = "synced" | "device";
export type SettingsFieldScopes = {
  [G in SettingsGroup]: { [K in keyof Settings[G]]-?: FieldScope };
};

export const SYNCED_FIELDS: Readonly<SettingsFieldScopes> = Object.freeze({
  audio: {
    muted: "device",
    masterVolume: "device",
    interfaceVolume: "device",
    cardsVolume: "device",
    combatVolume: "device",
    effectsVolume: "device",
    voiceVolume: "device",
    musicVolume: "device",
  },
  animations: {
    // Follows the OS reduced-motion signal at runtime.
    enabled: "device",
    speed: "synced",
    cardDraw: "synced",
    cardPlay: "synced",
    cardTap: "synced",
    cardUntap: "synced",
    cardFlip: "synced",
    particlesEtb: "synced",
    damagePopups: "synced",
    dice: "synced",
    combat: "synced",
    stackArrival: "synced",
    effects: "synced",
  },
  display: {
    theme: "synced",
    accent: "synced",
    cardSize: "device",
    handLayout: "device",
    tableLayout: "device",
    opponentCardFacing: "synced",
    stackStyle: "synced",
    opponentDetail: "device",
    expandActivePlayer: "device",
    expandStyle: "device",
    hoverDelayMs: "synced",
    showOpponentHandCount: "synced",
    // #1954 / #2209: a taste, not a screen size (ADR 0110 owner
    // answer 5).
    battlefieldArt: "synced",
    handArt: "synced",
    // ADR 0128: about this screen, not the person.
    playmats: "device",
    // ADR 0179: the person's choice, on every device.
    shopLinks: "synced",
    // #4556: a taste, like the art tiles.
    keywordFlourishes: "synced",
  },
  gameplay: {
    confirmExit: "synced",
    passMode: "synced",
    stepStops: "synced",
    stepStopsOpponents: "synced",
    strictMana: "synced",
    triggerOrder: "synced",
    // ADR 0127 §3: the cards are in a person's decks, so the answers
    // travel with the person.
    autoAnswers: "synced",
    stepStopsOnlyWhenCanAct: "synced",
    respondCounterspells: "synced",
    respondInstants: "synced",
    respondValueInstants: "synced",
    respondAbilities: "synced",
    respondUntargetedAbilities: "synced",
    respondTurnFaceUp: "synced",
    respondOtherSpecialActions: "synced",
    bluffCounterspell: "synced",
    bluffInstant: "synced",
    bluffMode: "synced",
    bluffDelayMinMs: "synced",
    bluffDelayMaxMs: "synced",
    autoPassOwnStack: "synced",
    adminOverrides: "synced",
    showBotReasoning: "synced",
    highlightLegalActions: "synced",
    autoAssignCombatDamage: "synced",
    attackDefault: "synced",
  },
  shortcuts: {
    enabled: "synced",
    bindings: "synced",
  },
  accessibility: {
    // Follows the OS reduced-motion signal at runtime.
    reduceMotion: "device",
    textScale: "device",
    colorblindPalette: "synced",
    alwaysShowFocus: "synced",
  },
  // ADR 0125 §4: both per person.
  help: {
    seen: "synced",
    tipsOff: "synced",
  },
});

/** SyncedSettings is the account's copy: group → synced field → value. */
export type SyncedSettings = Record<string, Record<string, unknown>>;

/** syncedPaths lists every synced field as [group, key], in map order. */
export function syncedPaths(): Array<[SettingsGroup, string]> {
  const out: Array<[SettingsGroup, string]> = [];
  for (const group of Object.keys(SYNCED_FIELDS) as SettingsGroup[]) {
    const scopes = SYNCED_FIELDS[group] as Record<string, FieldScope>;
    for (const key of Object.keys(scopes)) {
      if (scopes[key] === "synced") out.push([group, key]);
    }
  }
  return out;
}

/**
 * syncedSubset is the part of s that goes to the account: every synced
 * field, deep-copied, grouped as in Settings. Nothing per device.
 */
export function syncedSubset(s: Settings): SyncedSettings {
  const out: SyncedSettings = {};
  for (const [group, key] of syncedPaths()) {
    const value = (s[group] as Record<string, unknown>)[key];
    if (value === undefined) continue;
    (out[group] ??= {})[key] = JSON.parse(JSON.stringify(value));
  }
  return out;
}

/** canonicalJSON is JSON with object keys sorted, for comparing copies. */
export function canonicalJSON(v: unknown): string {
  if (Array.isArray(v)) return `[${v.map(canonicalJSON).join(",")}]`;
  if (v !== null && typeof v === "object") {
    const o = v as Record<string, unknown>;
    return `{${Object.keys(o)
      .sort()
      .filter((k) => o[k] !== undefined)
      .map((k) => `${JSON.stringify(k)}:${canonicalJSON(o[k])}`)
      .join(",")}}`;
  }
  return JSON.stringify(v);
}

/**
 * applySyncedCopy returns base with its synced fields replaced by an
 * account copy written by client version `version`. The copy goes
 * through migrate, the one schema validator, so a copy from an older or
 * newer client, or a hand-edited one, comes out in this client's shape.
 * Per-device fields are base's, always.
 */
export function applySyncedCopy(base: Settings, copy: unknown, version: number): Settings {
  if (!copy || typeof copy !== "object" || Array.isArray(copy)) return base;
  const migrated = migrate({ ...(copy as object), __version: version });
  const next: Settings = {
    ...base,
    audio: { ...base.audio },
    animations: { ...base.animations },
    display: { ...base.display },
    gameplay: { ...base.gameplay },
    shortcuts: { ...base.shortcuts },
    accessibility: { ...base.accessibility },
    help: { ...base.help },
  };
  for (const [group, key] of syncedPaths()) {
    (next[group] as Record<string, unknown>)[key] = (migrated[group] as Record<string, unknown>)[
      key
    ];
  }
  return next;
}

// migrate normalises a stored settings blob into the current schema.
// Accepts anything that parses as JSON and does a shallow field-by-
// field merge against defaults, dropping unknown fields and filling
// in missing ones. loadSettings then absorbs legacy per-feature localStorage
// keys (currently just cmdctrl.muted) so pre-S11.5 preferences
// don't get silently discarded on first load after upgrade.
function migrate(raw: unknown): Settings {
  const d = defaultSettings();
  if (!raw || typeof raw !== "object") return d;

  const s = raw as Partial<Settings>;
  const merged: Settings = {
    __version: SETTINGS_VERSION,
    audio: { ...d.audio, ...(s.audio ?? {}) },
    animations: { ...d.animations, ...(s.animations ?? {}) },
    display: { ...d.display, ...(s.display ?? {}) },
    gameplay: { ...d.gameplay, ...(s.gameplay ?? {}) },
    shortcuts: { ...d.shortcuts, ...(s.shortcuts ?? {}) },
    accessibility: { ...d.accessibility, ...(s.accessibility ?? {}) },
    help: { ...d.help, ...(s.help ?? {}) },
  };
  // v1 → v2 (S13): the gameplay.stepStops map was scaffolded as `{}`
  // pre-S13. Seed defaults for any user whose stored map is empty so
  // the per-step stops UI has something meaningful on first paint.
  // Existing user-configured maps are preserved untouched. Strip any
  // entries for no-priority steps (Untap / Cleanup) to keep the map
  // canonical. While we're here, flip `autoPassPriority` to true if
  // the user is still on the v1 default (false) — at v1 the toggle
  // was a global "auto-pass on opponents' turns" with no per-step
  // control, so off was the only safe default. With stops, the
  // toggle gates the per-step auto-pass and on is the natural
  // default. Pre-existing v1 users who explicitly turned it on stay
  // on; users who left it off get the new behaviour. We can't
  // distinguish "user explicitly left it off" from "user never
  // touched the default" at v1, but the worst case is "auto-pass
  // through opponents' turns the user wasn't expecting" — which
  // their stops grid (also being seeded here) prevents.
  const storedVersion = typeof s.__version === "number" ? s.__version : 0;
  const fromV1 = storedVersion < 2;
  // The keys v24 retired (ADR 0143 §5) are read and written through
  // this view until the v24 block below turns them into passMode.
  const legacyGameplay = merged.gameplay as unknown as Record<string, unknown>;
  if (Object.keys(merged.gameplay.stepStops).length === 0) {
    // The v2-v24 default: the v24 → v25 block below moves it on.
    merged.gameplay.stepStops = legacyDefaultStepStops();
    if (fromV1) {
      legacyGameplay.autoPassPriority = true;
    }
  } else {
    for (const id of NO_PRIORITY_STEPS) {
      delete merged.gameplay.stepStops[id];
    }
  }
  // v2 → v3 (S13 hotfix): early v2 builds (the previous client
  // commit) shipped autoPassPriority=false through the v1→v2
  // migration even after the new "default true" landed. Anyone who
  // already migrated to v2 with stepStops seeded still has the
  // toggle off and hits the "game halts at draw" trap. v3 flips
  // autoPassPriority on for users coming from v2 whose stops grid
  // matches the seeded default — strong signal they haven't tuned
  // either knob, so re-applying the new pairing is safe. Users who
  // customised stops keep their autoPassPriority value untouched.
  if (storedVersion === 2 && stepStopsMatchDefault(merged.gameplay.stepStops)) {
    legacyGameplay.autoPassPriority = true;
  }
  // v3 → v4 (S15): the gameplay.strictMana toggle is new. The
  // shallow merge above already populated it from defaults
  // (false) for any v3 blob that omits the field; nothing else
  // to do here — calling it out so future migrations have a
  // hook to extend.
  //
  // v4 → v5 (S13.6): gameplay.smartAutoPass. Same shape as the
  // v3→v4 migration — the shallow merge fills it from defaults
  // (true) for any v4 blob that omits the field. No user state
  // to rescue from the old world.
  //
  // v5 → v6 (S13.6): gameplay.autopassPersistThroughTurns. Defaults
  // to false (safe); existing v5 blobs inherit the safe default via
  // the shallow merge. The opt-in has a danger-warning banner in
  // the UI so anyone flipping it knows the risk.
  //
  // v6 → v7 (#170): gameplay.adminOverrides. Same shape again — the
  // shallow merge fills it from defaults (false) for any v6 blob
  // that omits the field. Nothing to rescue: the affordance it
  // replaces (Shift+click for a +1/+1 counter) had no stored state.
  //
  // v7 → v8 (#323): gameplay.autoPassOwnStack. Shallow merge fills
  // it from defaults (true) for any v7 blob that omits the field,
  // so existing users pick up the one-fewer-click behaviour without
  // touching their stops grid. Nothing to rescue — the behaviour it
  // replaces was hard-coded, not stored.
  //
  // v8 → v9 (S31 sub-PR 8): gameplay.showBotReasoning. Same shape
  // again — the shallow merge fills it from defaults (false) for any
  // v8 blob that omits the field. Nothing to rescue: bot seats did
  // not exist at v8, so no stored state can be about them. Note this
  // setting does NOT gate improvisation announcements, which are
  // mandatory disclosure and shown at every version.
  //
  // v9 → v10 (#565): the `shortcuts` section. Two things worth
  // spelling out, because neither is the usual "shallow merge fills
  // it from defaults" story this chain has told eight times.
  //
  // First, there IS pre-existing user state to respect, and it is not
  // in this blob. Settings.svelte has bound "," to the settings panel
  // since S11.5 and the command bar's gear button advertises it, so
  // "," is the shipped default for `openSettings` rather than a new
  // key we picked — nobody's muscle memory moves on upgrade.
  //
  // Second, and this is the discipline the rest of this chain is
  // careful about: we store OVERRIDES, never a materialised map. A
  // v9 user has no bindings at all, so they get today's defaults; a
  // v10 user who rebinds one row stores one key. When a default is
  // retuned later, everyone who never touched that row moves with it
  // and everyone who did keeps their choice — which is the same
  // "don't clobber an explicit decision" rule the v2→v3 stepStops
  // migration had to reconstruct from a structural comparison,
  // except here the storage shape makes it free.
  //
  // sanitizeOverrides drops unknown action ids, unparseable chords
  // and the reserved chords (Escape / Enter / Tab), and canonicalises
  // what survives. It also drops an override that has become equal to
  // the current default, so a row the user "changed" back to the
  // shipped value stops being pinned.
  //
  // v10 → v11 (#956 follow-up): display.opponentDetail,
  // display.expandActivePlayer and display.expandStyle. The shallow
  // merge fills all three from defaults for any v10 blob, which is
  // the usual story — but be clear about what that means here,
  // because it is not what the previous nine migrations did.
  //
  // opponentDetail defaults to "summary", so an existing player's
  // opponents CHANGE APPEARANCE on upgrade without them touching
  // anything. Every earlier migration in this chain changed how the
  // client behaved; this is the first that changes what the table
  // looks like. It is deliberate — the full-card rendering clips at
  // small panel sizes and has nowhere left to shrink (#956) — and
  // "full" restores the old look exactly, but a player who opens
  // Settings after upgrading is looking for this row, so it sits at
  // the top of the Display tab rather than the bottom.
  //
  // expandStyle is temporary and disappears with one of the two
  // expansion mechanisms; a stored value for it is expected to stop
  // being honoured, which is fine because the shallow merge will
  // simply drop an unknown field at v12.
  //
  // v11 → v12 (#1307): gameplay.respondCounterspells,
  // respondInstants, respondAbilities, respondSpecialActions (all
  // true) and alwaysStopOpponentStack (false). The shallow merge
  // fills them. Nothing is stored to rescue, but the upgrade does
  // change behaviour for a player who touched nothing: with smart
  // autopass on, an opponent's spell they cannot answer now passes
  // instead of stopping, and a mana ability no longer counts as a
  // response. alwaysStopOpponentStack puts the old stop back.
  //
  // v12 → v13 (#1307 bluffing): gameplay.bluffCounterspell,
  // bluffInstant (false), bluffMode ("timed"), bluffDelayMinMs (1500)
  // and bluffDelayMaxMs (4000). The shallow merge fills them, and
  // with both bluffs off nothing behaves differently. The delay
  // bounds are clamped where they are read (bluff.ts), so a
  // hand-edited blob cannot stall the table.
  //
  // v13 → v14 (#1467): display.stackStyle. The shallow merge fills it
  // from defaults ("compact"), so nobody's stack moves on upgrade —
  // the floating lanes are opt-in. Unlike the enums before it, the
  // value is also checked: this one picks which component the board
  // mounts, and an unknown string (a style that was tried and
  // removed, a hand-edited blob) must fall back to the docked card
  // rather than to no stack at all. (Since v17 that fallback is the
  // pile, the default; see below.)
  if (!isStackStyle(merged.display.stackStyle)) {
    merged.display.stackStyle = DEFAULT_STACK_STYLE;
  }
  // v14 → v15 (ADR 0105, #1789): gameplay.highlightLegalActions. Not
  // the usual shallow-merge fill: the owner decided the highlights
  // start ON for every player, existing ones included (ADR 0105 owner
  // decision 4), so the upgrade writes `true` whatever the stored blob
  // says — a value left over from a hand edit or a pre-release build
  // does not survive it. From v15 on, the stored choice is honoured.
  if (storedVersion < 15) {
    merged.gameplay.highlightLegalActions = true;
  } else if (typeof merged.gameplay.highlightLegalActions !== "boolean") {
    merged.gameplay.highlightLegalActions = true;
  }
  // v15 → v16 (#2209): display.artOnlyCards splits into
  // display.battlefieldArt (default true) and display.handArt (default
  // false). A stored blob is a MATERIALISED copy of every field, the
  // default included, so `artOnlyCards: false` cannot be told from
  // "never touched it" — and neither can an account copy, which is the
  // same subset written the same way (ADR 0110 §4). Only `true` is
  // certainly a choice: the option was off by default. So `true` keeps
  // art in both places, and anything else takes the new defaults —
  // which is what the owner asked for (owner answer 1, 2026-10-04): the
  // battlefield goes to art for everyone who had not opted in.
  const display = merged.display as Settings["display"] & { artOnlyCards?: unknown };
  if (storedVersion < 16) {
    const hadArt = display.artOnlyCards === true;
    display.battlefieldArt = hadArt || d.display.battlefieldArt;
    display.handArt = hadArt || d.display.handArt;
  }
  if (typeof display.battlefieldArt !== "boolean") {
    display.battlefieldArt = d.display.battlefieldArt;
  }
  if (typeof display.handArt !== "boolean") display.handArt = d.display.handArt;
  delete display.artOnlyCards;
  // v16 → v17 (ADR 0119 §1, #2204): the pile becomes the default. A
  // stored `compact` from before v17 becomes `pile`. `compact` was the
  // default, and the shallow merge above has always written defaults
  // into the stored blob, so an untouched `compact` and a chosen one
  // look the same; the v2 → v3 migration met the same problem and moved
  // the untouched case. A stored fan, spotlight or ribbon is kept:
  // nobody reaches those without choosing them. From v17 on, a stored
  // `compact` is honoured.
  if (storedVersion < 17 && merged.display.stackStyle === "compact") {
    merged.display.stackStyle = "pile";
  }
  // v17 → v18 (ADR 0119 §2, #2204): gameplay.stackHoldMs. The shallow
  // merge fills it from defaults (2000) for any v17 blob, so every
  // player gets the hold on upgrade, as the owner asked: an
  // opponent's spell stays up for about 2 s before auto-pass lets it
  // resolve. Nothing is stored to rescue. The value is clamped where
  // it is read (stackHold.ts), as the bluff bounds are. (v26 removed
  // it again: the table's pace sets the hold, ADR 0143 §2.6.)
  //
  // v18 → v19 (ADR 0118 §1, #2188): strict payment becomes the
  // default, and everyone is moved to it ONCE (owner decision 5). A
  // stored `false` is the old default materialised, so it cannot be
  // told from a choice; the v14 → v15 block met the same problem and
  // wrote the new value for everyone. An account copy goes through
  // this same migrate with the version that wrote it (applySyncedCopy),
  // so a synced `false` from a v18 client moves too. From v19 on, the
  // stored choice is honoured: a player who turns it off stays off.
  // (The ADR planned this as v16; v16–v18 went to #2209 and ADR 0119
  // first, so it is v19.)
  if (storedVersion < 19) {
    merged.gameplay.strictMana = true;
  } else if (typeof merged.gameplay.strictMana !== "boolean") {
    merged.gameplay.strictMana = d.gameplay.strictMana;
  }
  // v19 → v20 (player skins): display.theme now names a skin. Until
  // v20 the Theme select was disabled, so a stored value is almost
  // always the old default "dark", which is not a skin: it falls back
  // to the default skin, as does any unknown value (a removed skin, a
  // hand edit). A stored "light" or "high-contrast" is a skin and is
  // kept. display.accent is new; anything but #rrggbb is "".
  if (!isSkin(merged.display.theme)) {
    merged.display.theme = DEFAULT_SKIN;
  }
  merged.display.accent = normalizeAccent(merged.display.accent);
  // #2336: display.tableLayout gained "focus". A new value of an
  // existing field needs no version bump, but the value is checked
  // from here on: an unknown string (a hand edit, a layout that was
  // tried and removed) falls back to the default (the row, #2433) rather than to a
  // board with no grid template.
  if (!isTableLayout(merged.display.tableLayout)) {
    merged.display.tableLayout = DEFAULT_TABLE_LAYOUT;
  }
  // #4555: display.opponentCardFacing is new. The shallow merge fills it
  // with "them" (today's look) for any older blob, and a value that is
  // not one of the two (a hand edit) falls back to it. No version bump.
  if (!isOpponentCardFacing(merged.display.opponentCardFacing)) {
    merged.display.opponentCardFacing = DEFAULT_OPPONENT_CARD_FACING;
  }
  // ADR 0128: display.playmats is new. The shallow merge fills it with
  // "all" for any older blob, and a value that is not one of the three
  // (a hand edit) falls back to the default rather than to a board that
  // draws nothing for a reason nobody can see. No version bump: it is
  // per device, so no account copy carries it.
  if (!isPlaymatsMode(merged.display.playmats)) {
    merged.display.playmats = DEFAULT_PLAYMATS_MODE;
  }
  merged.shortcuts = {
    enabled: merged.shortcuts?.enabled !== false,
    bindings: sanitizeOverrides(merged.shortcuts?.bindings),
  };
  // v20 → v21 (ADR 0125 §4): the `help` group. The shallow merge fills
  // it from defaults (nothing seen, tips on) for any v20 blob, so every
  // existing player is offered each hint once. The map is checked, not
  // trusted: a hand-edited or hostile blob keeps only string ids with a
  // positive integer version, and retired ids are dropped. Unknown ids
  // are kept, because adding a hint does not bump SETTINGS_VERSION and
  // an older tab must not drop a newer client's hints on its next write.
  merged.help = {
    seen: normalizeSeen(merged.help?.seen),
    tipsOff: merged.help?.tipsOff === true,
  };
  // v21 → v22 (#2853, owner decision 1): respondAbilities splits.
  // It now means an ability that targets, and the new
  // respondUntargetedAbilities (default false) covers the rest: Mind
  // Stone, fetch lands, Clues, cycling. A stored blob is materialised,
  // so a `true` from the all-on v12 default cannot be told from a
  // chosen one. What can be told apart is a "Stop for" list that is
  // not the old default: a player who changed any of the four
  // categories looked at the list and left abilities as they wanted
  // them, so they keep the old meaning (untargeted follows
  // respondAbilities). Everyone still on the all-on default moves to
  // the new default. An account copy from a v21 client goes through
  // here too (applySyncedCopy). From v22 on, the stored choice stands.
  const gp = merged.gameplay as Settings["gameplay"];
  if (storedVersion < 22) {
    // respondSpecialActions is v12-v31's key (v32 splits it below).
    const old = s.gameplay as
      | (Partial<Settings["gameplay"]> & { respondSpecialActions?: unknown })
      | undefined;
    const customised =
      !!old &&
      [
        old.respondCounterspells,
        old.respondInstants,
        old.respondAbilities,
        old.respondSpecialActions,
      ].some((v) => v === false);
    gp.respondUntargetedAbilities = customised
      ? gp.respondAbilities !== false
      : d.gameplay.respondUntargetedAbilities;
  } else if (typeof gp.respondUntargetedAbilities !== "boolean") {
    gp.respondUntargetedAbilities = d.gameplay.respondUntargetedAbilities;
  }
  // v22 → v23 (#2871): "stop at a ticked step only when I can do
  // something" becomes its own setting. Until v23 it was half of
  // smartAutoPass, so a blob from before v23 copies that choice: a
  // player who turned smart auto-pass off still stops at every ticked
  // step, and everyone else keeps skipping the empty ones. An account
  // copy from a v22 client goes through here too (applySyncedCopy).
  // From v23 on, the stored choice stands.
  if (storedVersion < 23) {
    gp.stepStopsOnlyWhenCanAct =
      typeof legacyGameplay.smartAutoPass === "boolean"
        ? legacyGameplay.smartAutoPass
        : d.gameplay.stepStopsOnlyWhenCanAct;
  } else if (typeof gp.stepStopsOnlyWhenCanAct !== "boolean") {
    gp.stepStopsOnlyWhenCanAct = d.gameplay.stepStopsOnlyWhenCanAct;
  }
  // v23 → v24 (ADR 0143 §2.1 and §5): autoPassPriority, smartAutoPass
  // and alwaysStopOpponentStack become the one gameplay.passMode.
  //   autoPassPriority false                      → "manual"
  //   else smartAutoPass false                    → "careful"
  //   else alwaysStopOpponentStack true           → "careful"
  //   else                                        → "smart"
  // smartAutoPass off maps to Careful, not to a mode without the key
  // windows: no mode has that any more (§2.2), so this player gets the
  // combat and opponent-end-step stops back, only where they can
  // respond. The defaults no longer carry the old keys, so a value seen
  // here is the stored one (or the v1-v3 blocks' rescue above). A blob
  // from before v24 that has any of the three keys is mapped from them,
  // even if it also carries a passMode: an older client keeps a newer
  // client's unknown keys, and the old keys are the ones it last wrote.
  // Otherwise a valid stored passMode stands (a hand-seeded blob with
  // no version, such as the e2e suite's), and anything else is the
  // default. The old keys are deleted either way, because the shallow
  // merge keeps unknown keys. An account copy from an older client goes
  // through here too (applySyncedCopy).
  const storedPassMode = (s.gameplay as Record<string, unknown> | undefined)?.passMode;
  const hasLegacyPass =
    storedVersion < 24 &&
    ["autoPassPriority", "smartAutoPass", "alwaysStopOpponentStack"].some(
      (k) => legacyGameplay[k] !== undefined,
    );
  if (hasLegacyPass) {
    if (legacyGameplay.autoPassPriority === false) gp.passMode = "manual";
    else if (legacyGameplay.smartAutoPass === false) gp.passMode = "careful";
    else if (legacyGameplay.alwaysStopOpponentStack === true) gp.passMode = "careful";
    else gp.passMode = "smart";
  } else {
    gp.passMode = isPassMode(storedPassMode) ? storedPassMode : DEFAULT_PASS_MODE;
  }
  delete legacyGameplay.autoPassPriority;
  delete legacyGameplay.smartAutoPass;
  delete legacyGameplay.alwaysStopOpponentStack;
  // v24 → v25 (ADR 0143 §2.3 and §5): the stops grid splits by whose
  // turn it is. stepStops keeps its key and becomes the My-turn column;
  // stepStopsOpponents is new.
  //   - A grid still on the v2-v24 default (or none stored at all)
  //     moves to the new defaults: My turn without the end step, and
  //     nothing ticked for opponents' turns. These players stop
  //     stopping at every opponent's main phases and end step; the key
  //     windows still stop them whenever they can respond (owner
  //     answer Q2 (a)).
  //   - A grid the player tuned is kept as their My-turn column and
  //     copied into the Opponents' column, so they stop exactly where
  //     they did before, on every turn.
  // A stored grid is materialised, so "untouched" can only be told by
  // comparing it with the old default, as the v2 → v3 block does. An
  // account copy from an older client goes through here too
  // (applySyncedCopy). From v25 on, both stored columns stand.
  const storedStops = normalizeStepStops(
    (s.gameplay as Record<string, unknown> | undefined)?.stepStops,
  );
  if (storedVersion < 25) {
    if (storedStops === null || stepStopsMatchDefault(gp.stepStops)) {
      gp.stepStops = defaultStepStops();
      gp.stepStopsOpponents = defaultOpponentStepStops();
    } else {
      gp.stepStopsOpponents = { ...gp.stepStops };
    }
  } else {
    gp.stepStopsOpponents =
      normalizeStepStops((s.gameplay as Record<string, unknown> | undefined)?.stepStopsOpponents) ??
      defaultOpponentStepStops();
  }
  gp.stepStops = normalizeStepStops(gp.stepStops) ?? defaultStepStops();
  // v25 → v26 (ADR 0143 §2.6, owner answer Q4 (a)): gameplay.stackHoldMs
  // is gone. The table's pace (settings.bot_pace, the host's "Table
  // pace") sets the stack hold for people and bots alike, so one
  // player's 3 s can no longer slow the whole table, nor a 0 speed it
  // up. Nothing is mapped: a stored value, chosen or not, is dropped,
  // because the hold is no longer a personal choice. The key is deleted
  // because the shallow merge keeps unknown keys, and an account copy
  // from an older client loses it the same way (applySyncedCopy).
  delete legacyGameplay.stackHoldMs;
  // v26 → v27 (ADR 0143 §4.2, owner answer Q5 (a)): the autopass toggle
  // is Skip to my turn, and it always clears at the viewer's own
  // precombat main. gameplay.autopassPersistThroughTurns, the danger
  // setting that kept it on, is gone. Nothing is mapped: a player who had
  // it on now gets the safety belt back, which is the point. The key is
  // deleted because the shallow merge keeps unknown keys, and an account
  // copy from an older client loses it the same way (applySyncedCopy).
  delete legacyGameplay.autopassPersistThroughTurns;
  // #1968: gameplay.alwaysAskTriggerOrder (#1530's checkbox) becomes
  // gameplay.triggerOrder. No version bump: the old key itself says
  // which blob this is. A stored or synced blob that has a valid
  // triggerOrder keeps it; one that has only the old key maps `true` to
  // "always" and anything else to the default (an untouched `false` and
  // a chosen one look the same, and both meant "ask only when it
  // matters"). The old key is dropped. An account copy from an older
  // client goes through here too (applySyncedCopy), so a checkbox ticked
  // on another device arrives as "always".
  const gameplay = merged.gameplay as Settings["gameplay"] & { alwaysAskTriggerOrder?: unknown };
  const storedGameplay = (s.gameplay ?? {}) as Record<string, unknown>;
  if (isTriggerOrderMode(storedGameplay.triggerOrder)) {
    gameplay.triggerOrder = storedGameplay.triggerOrder;
  } else if (storedGameplay.alwaysAskTriggerOrder === true) {
    gameplay.triggerOrder = "always";
  } else {
    gameplay.triggerOrder = DEFAULT_TRIGGER_ORDER;
  }
  delete gameplay.alwaysAskTriggerOrder;
  // ADR 0127 §3: gameplay.autoAnswers. New fields fill from the default
  // (empty) through the shallow merge, so SETTINGS_VERSION stands. The
  // list is checked, not trusted: only well-formed rules survive, one
  // per key, at most MAX_AUTO_ANSWERS.
  merged.gameplay.autoAnswers = normalizeAutoAnswers(merged.gameplay.autoAnswers);
  // #2956: gameplay.autoAssignCombatDamage fills from the default (on)
  // through the shallow merge, so SETTINGS_VERSION stands. Anything but
  // a boolean is the default.
  if (typeof merged.gameplay.autoAssignCombatDamage !== "boolean") {
    merged.gameplay.autoAssignCombatDamage = true;
  }
  // v27 → v28 (#3586): gameplay.attackDefault. The shallow merge fills
  // the default ("ask", today's behaviour) for every stored blob, so an
  // existing player is unchanged. Anything but a known mode is the
  // default, which also cleans an account copy from a newer client.
  if (!isAttackDefaultMode(merged.gameplay.attackDefault)) {
    merged.gameplay.attackDefault = DEFAULT_ATTACK_DEFAULT;
  }
  // v28 → v29 (ADR 0209 §2, #4394): a volume for each sound category.
  // Until now `effectsVolume` was the one volume for every sound, so a
  // blob from before v29 copies it into the interface, cards, combat and
  // voice volumes: a player who turned effects down or off hears no change,
  // and the sounds that are new to them start at the level they chose.
  // `effectsVolume` itself stays, as the effects bus. A blob at v29 or
  // later keeps what it stored. Anything that is not 0..100 is the default.
  const storedAudio = (s.audio ?? {}) as Record<string, unknown>;
  merged.audio.masterVolume = volumeOr(merged.audio.masterVolume, d.audio.masterVolume);
  const legacyVolume = volumeOr(storedAudio.effectsVolume, d.audio.effectsVolume);
  const volumes = merged.audio as unknown as Record<string, number>;
  for (const key of CATEGORY_VOLUME_KEYS) {
    volumes[key] = volumeOr(storedAudio[key], d.audio[key]);
  }
  if (storedVersion < 29) {
    merged.audio.interfaceVolume = legacyVolume;
    merged.audio.cardsVolume = legacyVolume;
    merged.audio.combatVolume = legacyVolume;
    merged.audio.voiceVolume = legacyVolume;
  }
  // v29 → v30 (ADR 0209 §1, #4396): animations.effects. The shallow merge
  // fills the default ("full") for every stored blob, so the effects play
  // for a player who touched nothing, as the new cues are the point of the
  // release. Anything but a known mode is the default, which also cleans an
  // account copy from a newer client.
  if (!isEffectsMode(merged.animations.effects)) {
    merged.animations.effects = DEFAULT_EFFECTS_MODE;
  }
  // v30 → v31 (#2877, ADR 0142's amendment of 2026-10-30):
  // gameplay.respondValueInstants. The owner chose option (a): a value
  // instant (Opt, Brainstorm) no longer stops you on an opponent's
  // stack item unless you ask, so the default (off) changes behaviour
  // for a player who touched nothing, as v22 did for value abilities.
  // A player who ticked "Value abilities" (respondUntargetedAbilities,
  // off by default since v22) asked to be stopped for value plays, so a
  // blob from before v31 with it on keeps value instants stopping too.
  // An account copy from an older client goes through here as well
  // (applySyncedCopy). From v31 on, the stored choice stands, and
  // anything but a boolean is the default.
  if (storedVersion < 31) {
    gp.respondValueInstants = gp.respondUntargetedAbilities === true;
  } else if (typeof gp.respondValueInstants !== "boolean") {
    gp.respondValueInstants = d.gameplay.respondValueInstants;
  }
  // v31 → v32 (#2861, owner decision 2026-10-30): respondSpecialActions
  // splits in two. Turning a face-down creature face up can answer a
  // spell (CR 116.2b), so respondTurnFaceUp is on by default; foretell,
  // suspend, plot and unlock answer nothing, so
  // respondOtherSpecialActions is off. For a blob from before v32:
  //   - respondTurnFaceUp copies respondSpecialActions (on when it was
  //     not stored), so nobody's face-up stop changes.
  //   - respondOtherSpecialActions is off when respondSpecialActions
  //     was off. When it was on, a stored blob is materialised, so a
  //     `true` from the default cannot be told from a chosen one; as
  //     v22 did, a "Stop for" list that is not the v31 default can be:
  //     a player who changed any category looked at the list and left
  //     special actions on, so they keep stopping for all of them.
  //     Everyone still on the default moves to the new default, off.
  // The old key is deleted because the shallow merge keeps unknown
  // keys. An account copy from an older client goes through here too
  // (applySyncedCopy). From v32 on, the stored choices stand, and
  // anything but a boolean is the default.
  if (storedVersion < 32) {
    const old = legacyGameplay.respondSpecialActions;
    const specialOn = old !== false;
    const customised =
      gp.respondCounterspells === false ||
      gp.respondInstants === false ||
      gp.respondAbilities === false ||
      gp.respondUntargetedAbilities === true ||
      gp.respondValueInstants === true;
    gp.respondTurnFaceUp = specialOn;
    gp.respondOtherSpecialActions = specialOn && customised;
  } else {
    if (typeof gp.respondTurnFaceUp !== "boolean") {
      gp.respondTurnFaceUp = d.gameplay.respondTurnFaceUp;
    }
    if (typeof gp.respondOtherSpecialActions !== "boolean") {
      gp.respondOtherSpecialActions = d.gameplay.respondOtherSpecialActions;
    }
  }
  delete legacyGameplay.respondSpecialActions;
  // ADR 0179: display.shopLinks fills from the default (shown) through
  // the shallow merge, so SETTINGS_VERSION stands. Anything but a
  // boolean is the default.
  if (typeof merged.display.shopLinks !== "boolean") {
    merged.display.shopLinks = true;
  }
  // #4556: display.keywordFlourishes fills from the default (on) through
  // the shallow merge, so SETTINGS_VERSION stands. Anything but a boolean
  // is the default.
  if (typeof merged.display.keywordFlourishes !== "boolean") {
    merged.display.keywordFlourishes = true;
  }
  return merged;
}

// The audio volumes that are one per sound category (ADR 0209 §2).
const CATEGORY_VOLUME_KEYS = [
  "interfaceVolume",
  "cardsVolume",
  "combatVolume",
  "effectsVolume",
  "voiceVolume",
] as const;

// volumeOr is a stored volume when it is a number from 0 to 100, else the
// fallback. Rounded: the sliders step by whole numbers.
function volumeOr(v: unknown, fallback: number): number {
  return typeof v === "number" && Number.isFinite(v) && v >= 0 && v <= 100
    ? Math.round(v)
    : fallback;
}

// ---- ADR 0143 §2.1: the one Auto-pass choice ----------------------------

/** How auto-pass behaves for this person (ADR 0143 §2.1). */
export type PassMode = "smart" | "careful" | "manual";

export const PASS_MODES: readonly PassMode[] = ["smart", "careful", "manual"];

export const DEFAULT_PASS_MODE: PassMode = "smart";

export function isPassMode(v: unknown): v is PassMode {
  return typeof v === "string" && (PASS_MODES as readonly string[]).includes(v);
}

// ---- #3586: what declare attackers starts with --------------------------

/** What the declare-attackers step starts with (#3586). */
export type AttackDefaultMode = "ask" | "all" | "none";

export const ATTACK_DEFAULT_MODES: readonly AttackDefaultMode[] = ["ask", "all", "none"];

export const DEFAULT_ATTACK_DEFAULT: AttackDefaultMode = "ask";

export function isAttackDefaultMode(v: unknown): v is AttackDefaultMode {
  return typeof v === "string" && (ATTACK_DEFAULT_MODES as readonly string[]).includes(v);
}

// ---- #1968: when to ask for a trigger order ------------------------------

/** When the game asks this seat to order its triggers (#1968). */
export type TriggerOrderMode = "when_it_matters" | "always" | "never";

export const TRIGGER_ORDER_MODES: readonly TriggerOrderMode[] = [
  "when_it_matters",
  "always",
  "never",
];

export const DEFAULT_TRIGGER_ORDER: TriggerOrderMode = "when_it_matters";

export function isTriggerOrderMode(v: unknown): v is TriggerOrderMode {
  return typeof v === "string" && (TRIGGER_ORDER_MODES as readonly string[]).includes(v);
}

// ---- ADR 0127: standing answers ------------------------------------------

/** The server's ceiling on one seat's rules (game.MaxAutoAnswerRules). */
export const MAX_AUTO_ANSWERS = 100;
/** The server's ceiling on one key, in bytes (game.MaxAutoAnswerKeyLen). */
export const MAX_AUTO_ANSWER_KEY_BYTES = 256;
// Display copies are trimmed so 100 rules stay well inside the
// account's 32 KiB of settings.
const MAX_AUTO_ANSWER_TEXT = 120;

/** One standing answer: "always" or "never" for the prompt `key`. */
export interface AutoAnswerRule {
  key: string;
  card: string;
  prompt: string;
  answer: "always" | "never";
}

/** utf8Length is a string's length in UTF-8 bytes, as the server counts. */
export function utf8Length(s: string): number {
  return new TextEncoder().encode(s).length;
}

/** normalizeAutoAnswers keeps the well-formed rules of a stored list. */
export function normalizeAutoAnswers(raw: unknown): AutoAnswerRule[] {
  if (!Array.isArray(raw)) return [];
  const out: AutoAnswerRule[] = [];
  const seen = new Set<string>();
  for (const r of raw) {
    if (!r || typeof r !== "object") continue;
    const o = r as Record<string, unknown>;
    const key = o.key;
    const answer = o.answer;
    if (typeof key !== "string" || key === "" || utf8Length(key) > MAX_AUTO_ANSWER_KEY_BYTES) {
      continue;
    }
    if (answer !== "always" && answer !== "never") continue;
    if (seen.has(key)) continue;
    seen.add(key);
    out.push({
      key,
      card: typeof o.card === "string" ? o.card.slice(0, MAX_AUTO_ANSWER_TEXT) : "",
      prompt: typeof o.prompt === "string" ? o.prompt.slice(0, MAX_AUTO_ANSWER_TEXT) : "",
      answer,
    });
    if (out.length >= MAX_AUTO_ANSWERS) break;
  }
  return out;
}

/** trimAutoAnswerText is a display copy as a rule stores it. */
export function trimAutoAnswerText(s: string | undefined): string {
  return (s ?? "").slice(0, MAX_AUTO_ANSWER_TEXT);
}

// stepStopsMatchDefault reports whether the supplied stepStops map
// is structurally identical to the v2-v24 default grid
// (legacyDefaultStepStops). Used by the v2→v3 migration to detect
// "user hasn't customised stops" so we can safely re-seed
// autoPassPriority without overwriting an explicit off-toggle, and by
// the v24→v25 split (ADR 0143 §5).
function stepStopsMatchDefault(actual: Record<string, boolean>): boolean {
  const expected = legacyDefaultStepStops();
  const actualKeys = Object.keys(actual);
  const expectedKeys = Object.keys(expected);
  if (actualKeys.length !== expectedKeys.length) return false;
  for (const k of expectedKeys) {
    if (actual[k] !== expected[k]) return false;
  }
  return true;
}

// absorbLegacy folds pre-S11.5 single-key localStorage flags into
// the unified schema, then clears the legacy keys so migration is
// one-shot. Callers that still read the old keys (e.g. sounds.ts
// isMuted()) keep working; after this migration their next read
// picks up the unified value through the wrapper.
function absorbLegacy(s: Settings): Settings {
  if (typeof localStorage === "undefined") return s;
  const legacyMuted = localStorage.getItem(LEGACY_MUTED_KEY);
  if (legacyMuted !== null) {
    s.audio.muted = legacyMuted === "1";
    localStorage.removeItem(LEGACY_MUTED_KEY);
  }
  return s;
}

function loadSettings(): Settings {
  if (typeof localStorage === "undefined") return defaultSettings();
  let raw: string | null;
  try {
    // Reading can throw too (blocked site data, some private modes).
    raw = localStorage.getItem(STORAGE_KEY);
  } catch {
    return defaultSettings();
  }
  if (!raw) return absorbLegacy(defaultSettings());
  try {
    return absorbLegacy(migrate(JSON.parse(raw)));
  } catch {
    // Corrupted blob — fall back to defaults. We don't want to
    // strand a user in an un-openable settings panel because of a
    // bad write.
    return defaultSettings();
  }
}

function saveSettings(s: Settings): void {
  if (typeof localStorage === "undefined") return;
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(s));
  } catch {
    // QuotaExceeded or Safari-private-mode — swallow. The live
    // store still has the update; persistence is best-effort.
  }
}

export const settings: Writable<Settings> = guardedWritable(loadSettings(), "settings");

// True while this tab takes up another tab's settings, below.
let following = false;

/**
 * followingStored is true while a change to `settings` is one that another
 * tab made and stored. That tab also uploads it (settingsSync.ts).
 */
export function followingStored(): boolean {
  return following;
}

// Persist on every mutation. Subscribe rather than wrapping every
// setter because .update() / .set() fire here too.
settings.subscribe((s) => {
  if (!following) saveSettings(s);
});

type FollowFilter = (mine: Settings, stored: Settings) => Settings;
let followFilter: FollowFilter = (_mine, stored) => stored;

/** The practice table keeps its forced values to its own tab (practiceTable.ts). */
export function setFollowFilter(filter: FollowFilter): void {
  followFilter = filter;
}

// Another tab of this browser changed a setting: take it up, so every open
// tab shows what is stored, and this tab's next save, which writes its whole
// copy, does not put old values back. Nothing is written here.
function followStored(raw: string | null): void {
  if (!raw) return;
  let stored: Partial<Settings> | null;
  try {
    stored = JSON.parse(raw) as Partial<Settings> | null;
  } catch {
    return;
  }
  // A tab running another version of the site stores another shape.
  if (stored?.__version !== SETTINGS_VERSION) return;
  const cur = get(settings);
  const next = followFilter(cur, migrate(stored));
  if (JSON.stringify(next) === JSON.stringify(cur)) return;
  following = true;
  try {
    settings.set(next);
  } finally {
    following = false;
  }
}
if (typeof window !== "undefined") {
  window.addEventListener?.("storage", (e) => {
    if (e.key === STORAGE_KEY) followStored(e.newValue);
  });
}

// Bridge audio.muted into sounds.ts. sounds.ts keeps its own cache
// for cheap isMuted() reads from non-reactive call sites; this
// bridge keeps that cache in sync whenever the settings value
// changes — including the migration-time absorption of the legacy
// cmdctrl.muted key.
let lastMuted: boolean | null = null;
let lastMusicVolume: number | null = null;
let duckWired = false;
settings.subscribe((s) => {
  // An interface cue ducks the music bus while it plays (ADR 0209 §2).
  // Wired here, not at import, like the rest of the bridge: a test that
  // replaces ./sounds with a stub must not fail on loading settings.
  if (!duckWired) {
    duckWired = true;
    onDuck(setMusicDuck);
  }
  if (s.audio.muted !== lastMuted) {
    lastMuted = s.audio.muted;
    setMuted(s.audio.muted);
    setMusicMuted(s.audio.muted);
  }
  // The master volume and one volume per category (ADR 0209 §2), each
  // 0..100, normalised to 0..1. sounds.play() multiplies master × the
  // sound's category into the per-event volume.
  setMasterVolume(s.audio.masterVolume / 100);
  setCategoryVolume("interface", s.audio.interfaceVolume / 100);
  setCategoryVolume("cards", s.audio.cardsVolume / 100);
  setCategoryVolume("combat", s.audio.combatVolume / 100);
  setCategoryVolume("effects", s.audio.effectsVolume / 100);
  setCategoryVolume("voice", s.audio.voiceVolume / 100);
  // Same shape for music: master × music feeds the ambient track's
  // HTMLAudioElement.volume. music.ts pauses the element when the
  // product is 0, so "master=0" or "music=0" stops decoding rather
  // than silently streaming.
  const musicVol = (s.audio.masterVolume / 100) * (s.audio.musicVolume / 100);
  if (musicVol !== lastMusicVolume) {
    lastMusicVolume = musicVol;
    setMusicVolumeMultiplier(musicVol);
  }
});

// Bridge animations.* into animations.ts. Pushes the entire
// animations group on every change rather than diffing because
// (a) the payload is small (<10 booleans + a number), (b) the
// receiver does shallow Object.assign, and (c) animations are
// next-tick-bound so a redundant push has no observable effect.
//
// `enabled` is the master switch and no reduced-motion signal (DESIGN.md
// §4): the CSS rule in app.css cannot stop a Web Animation or a Svelte
// transition, so a tap, a deal or an entry pop would still move.
function pushAnimationConfig(s: Settings): void {
  setAnimationConfig({
    enabled: s.animations.enabled && !reducedMotion(s),
    speed: s.animations.speed,
    cardDraw: s.animations.cardDraw,
    cardPlay: s.animations.cardPlay,
    cardTap: s.animations.cardTap,
    cardUntap: s.animations.cardUntap,
    cardFlip: s.animations.cardFlip,
    particlesEtb: s.animations.particlesEtb,
    damagePopups: s.animations.damagePopups,
    dice: s.animations.dice,
    combat: s.animations.combat,
    stackArrival: s.animations.stackArrival,
    effects: s.animations.effects,
  });
}
settings.subscribe(pushAnimationConfig);

// Observe the OS reduced-motion hint and propagate flips to the
// store when the user has not explicitly overridden. "Explicitly
// overridden" is tracked by comparing the current value to what
// prefersReducedMotion would return — if they match, we keep
// tracking; if they diverge, the user has opted out of OS sync.
// Installed module-scope so it outlives any single component's
// lifecycle.
if (typeof window !== "undefined" && window.matchMedia) {
  const mq = window.matchMedia("(prefers-reduced-motion: reduce)");
  const onChange = (e: MediaQueryListEvent) => {
    const s = get(settings);
    // Only follow OS flips while the in-app toggle still matches
    // the pre-flip OS value. This heuristic means a user who
    // manually toggled the setting stays in charge.
    if (s.accessibility.reduceMotion !== e.matches) {
      // They're different — either (a) we installed after a manual
      // override, (b) the user flipped OS without touching our
      // setting. In either case, sync towards OS so a user who
      // turns on low-motion at the OS level gets it here too.
      settings.update((prev) => ({
        ...prev,
        accessibility: { ...prev.accessibility, reduceMotion: e.matches },
        animations: { ...prev.animations, enabled: !e.matches },
      }));
    } else {
      // The settings already agree, so nothing above pushed the change.
      pushAnimationConfig(s);
    }
  };
  // addEventListener is the modern API; Safari < 14 ships
  // addListener instead. Fall back once.
  if (mq.addEventListener) mq.addEventListener("change", onChange);
  else mq.addListener?.(onChange);
}

// toggleMutedSetting is what every mute control calls: the game's speaker
// button and the M shortcut. The bridge above carries it to the sounds and
// the music.
export function toggleMutedSetting(): void {
  settings.update((prev) => ({
    ...prev,
    audio: { ...prev.audio, muted: !prev.audio.muted },
  }));
}

// updateSettings mutates a single path in the settings tree. Saves
// a few keystrokes at every call-site over the equivalent
// settings.update(prev => ({ ...prev, group: { ...prev.group, key: v } })).
export function updateSettings<G extends keyof Omit<Settings, "__version">>(
  group: G,
  key: keyof Settings[G],
  value: Settings[G][keyof Settings[G]],
): void {
  settings.update((prev) => ({
    ...prev,
    [group]: { ...prev[group], [key]: value },
  }));
}

// resetSettings restores defaults. Used by the "Reset all" button
// in the Advanced tab. Keeps the __version bump so a reset after a
// schema migration doesn't revert to the old shape.
export function resetSettings(): void {
  settings.set(defaultSettings());
}

// settingsOpen drives the modal visibility. Exported so any surface
// (header gear, keyboard shortcut, chat slash-command later) can
// toggle it without the modal needing prop drilling. Settings.svelte
// subscribes and renders itself when this is true.
export const settingsOpen: Writable<boolean> = guardedWritable(false, "settingsOpen");

// SettingsTab names the panel's sidebar entries. Lives here rather
// than in Settings.svelte so a caller can ask for a specific tab
// without importing the component.
export type SettingsTab =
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

// settingsTab is which tab the panel shows on its next open. The
// panel resets this to "audio" when it closes, so "open settings"
// with no argument keeps landing on the first tab the way it always
// has; the shortcuts overlay's "Customise" link is what needs the
// deep link.
export const settingsTab: Writable<SettingsTab> = guardedWritable("audio", "settingsTab");

export function openSettings(tab: SettingsTab = "audio"): void {
  settingsTab.set(tab);
  settingsOpen.set(true);
}

export function closeSettings(): void {
  settingsOpen.set(false);
}

// exportSettings serialises the current settings to a JSON string
// suitable for copying to the clipboard. The Advanced tab uses this
// for the "copy my settings" button; a user on a second device can
// then paste the blob into importSettings to carry their prefs
// across without a server-side sync layer.
export function exportSettings(): string {
  return JSON.stringify(get(settings), null, 2);
}

// ImportResult reports what happened. `changed` signals whether the
// store actually updated — a valid no-op import (JSON matches
// current state) returns ok: true, changed: false so callers can
// flash an appropriate confirmation.
export interface ImportResult {
  ok: boolean;
  error?: string;
  changed?: boolean;
}

// importSettings validates the blob, merges via the same migration
// path used at module load, and writes to the store. Rejects on
// parse failure or on blobs that aren't a plain object. Schema
// mismatches are tolerated — missing fields fall back to defaults
// via migrate(), unknown fields are dropped.
export function importSettings(raw: string): ImportResult {
  let parsed: unknown;
  try {
    parsed = JSON.parse(raw);
  } catch (e) {
    return { ok: false, error: (e as Error).message };
  }
  if (!parsed || typeof parsed !== "object" || Array.isArray(parsed)) {
    return { ok: false, error: "settings JSON must be an object" };
  }
  const before = JSON.stringify(get(settings));
  const next = migrate(parsed);
  const after = JSON.stringify(next);
  settings.set(next);
  return { ok: true, changed: before !== after };
}

// fingerprintSettings returns a short alphanumeric hash of the
// current settings for bug reports. Not cryptographic — FNV-1a
// 32-bit keeps the implementation small and dependency-free, which
// is enough to distinguish "same prefs" from "different prefs" when
// comparing two players' reports.
export function fingerprintSettings(): string {
  const str = JSON.stringify(get(settings));
  let h = 0x811c9dc5;
  for (let i = 0; i < str.length; i++) {
    h ^= str.charCodeAt(i);
    h = (h + ((h << 1) + (h << 4) + (h << 7) + (h << 8) + (h << 24))) >>> 0;
  }
  return h.toString(36).padStart(7, "0");
}
