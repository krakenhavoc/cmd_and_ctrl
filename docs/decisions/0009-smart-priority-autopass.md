# ADR 0009 — Smart priority auto-pass (S13.6)

**Status:** Accepted · 2026-04-23 · Sprint S13.6
**Amended by:** S60, 2026-10-09 — [ADR 0143](0143-gameplay-settings-overhaul.md)
replaces `autoPassPriority`, `smartAutoPass` and `alwaysStopOpponentStack` with
one Auto-pass choice (Smart, Careful, Manual), keeps the key windows on in Smart
and Careful, and splits the stops grid by whose turn it is. Its §2.5 is the
current precedence list, and `client/src/lib/autopassDecision.ts` follows it.
The settings that tune auto-pass live under Settings → Gameplay → Passing
priority and its Advanced section (ADR 0143 §3). The autopass toggle is now
**Skip to my turn** (ADR 0143 §4.2): decision 7's safety belt is always on,
`autopassPersistThroughTurns` is gone, and the toggle keeps Smart's key windows
when the viewer can respond.
**Amended by:** S31 sub-PR 2 ([ADR 0033](0033-ai-bot-seat.md) §1, PR #429) — the
mechanism under decisions 2–4 is gone, the policy above it is not.
**Amended by:** S35 (#526) — **decision 6 is reversed on one point: the autopass
toggle no longer overrides a manual pin.** See "Amendment: a manual pin beats the
autopass toggle (#526)" below. The gate chain also moved out of `Game.svelte`
into `client/src/lib/autopassDecision.ts`, which is where the precedence list
now lives in code.
**Amended by:** S35 (#1307), 2026-09-23 — smart autopass asks about
*responses* in *key windows*, mana and land stop counting, and an opponent's
spell you cannot answer now passes. It also adds bluffing and a "considering a
response…" chip. See "Amendment: key windows and response categories (#1307)"
below.
**Amended by:** S59 ([ADR 0118](0118-strict-payment-by-default-and-alternative-costs-for-every-spell.md)
owner decision 8, #2188), 2026-10-04 — rule 8 also holds the viewer's own
main phase when the engine may not see their mana: a spell in hand left out
for mana alone while they control a mana source the engine does not run. See
the precedence list below.
**Amended by:** S60 (#2853), 2026-10-09 — an untargeted activated ability is
no longer a response by default, and the hold toggle clears itself once the
stack it held has emptied. See "Amendment: only real interaction stops you
(#2853)" below.
**Amended by:** S60 (#2871), 2026-10-09 — "stop at a ticked step only when I
can do something" becomes its own setting, and crew, manlands and granted
combat keywords count as a response in combat windows. See "Amendment: ticked
steps and combat abilities (#2871)" below.
**Amended by:** S59 (#2881), 2026-10-09 — the dock's Pass turn no longer jumps
to the next turn. It sends `end_turn`, which passes priority for the active
player until their turn ends, so every step still happens and its triggers
fire. See "Amendment: pass turn walks the turn (#2881)" below.
**Amended by:** S72 (#3555), 2026-10-15 — owner answer 2 of the #2853
amendment is narrowed: an untargeted sacrifice outlet, protection, pump or
prevention effect stops you on an opponent's stack item only when that item
threatens you, and never at an empty-stack end step. Combat is unchanged. See
"Amendment: a free answer stops you only for a threat (#3555)" below.
**Amended again by:** S72 (#3825), 2026-10-15 — an opponent's activated
ability that wipes or edicts without a target (a planeswalker's minus,
Nevinyrral's Disk, Pestilence) is a threat too, read from its catalog row.
**Amended again by:** S72 (#3882), 2026-10-15 — an opponent's triggered
ability that sweeps or edicts (a saga chapter that destroys all creatures, a
Massacre Wurm's enters trigger, a Fleshbag Marauder's edict) is a threat
too, read from its catalog row the same way.
**Amended again by:** S75 (#4779), 2026-11-02 — the threat gate and owner
answer 4 read the abilities on the stack, which the engine keeps as metadata
alone, as well as the spell cards. See "Amendment of 2026-11-02: an ability
is read where the engine keeps it (#4779)" below.
**Amended by:** S75 (#4734), accepted 2026-10-31 — a
response held all game (a free Flawless Maneuver, Ranger-Captain of Eos's
sacrifice) stops you only when one of its declared answers can answer what
is happening now: a threat to you or yours for `protect` and `survive`, an
opponent's upkeep or spell for `restrict`, and the other kinds by what they
can change. A move that declares nothing stops as before. See "Amendment of
2026-10-30 (#4734)" below. On 2026-10-31 the owner also took your own
beginning of combat out of that match: a manland, a Crew row or a keyword
grant no longer stops you there every turn (see "Owner decision (2026-10-31):
your own beginning of combat").
**Amended by:** S78 (#2861), 2026-11-05 — the special-action category
splits in two. Turning a face-down creature face up still stops you by
default; foretell, suspend, plot, unlock and the other special actions no
longer do (owner decision, 2026-10-30). Settings schema v32. See
"Amendment: turning face up is the special action that stops you (#2861)"
below.
**Amended by:** S75 (#10109), 2026-12-29 — a dock toggle, **No interaction**,
adds rule 4b to the precedence list: while it is on, auto-pass passes every
window of an opponent's turn, and on your own turn every stack with an
opponent's item on it, whatever you hold and whatever the pass mode. It stays
on until pressed again. Rule 1's choices, a pin, the hold toggle on a stack and
a revealed miracle still stop it. The rule is in
[ADR 0143 §4.2's amendment of 2026-12-29](0143-gameplay-settings-overhaul.md#4-the-in-game-controls)
and in "Precedence, strongest first" below.
**Amended by:** S75 (#10138), 2026-12-29 — tall stacks. Three controls join
the precedence list: **Stop here** on a stack item (rule 3b, a pin on one item:
hold when it is on top); **Resolve all** on the stack panel, and the pile above
a Stop here mark (rule 4c: pass every stack window, until an opponent casts or
activates something new); and, in Smart, the 3rd and later repeat of one
trigger (same source, same ability) in one resolution chain passes without a
stop unless it targets you or your permanent while you hold a response (rule
6). The rules are in
[ADR 0143 §4.2's second amendment of 2026-12-29](0143-gameplay-settings-overhaul.md#4-the-in-game-controls)
and in "Precedence, strongest first" below.
**Input changed by:** [ADR 0142](0142-declared-answers-on-catalog-abilities.md),
2026-10-09 — `interacts` reads what the ability row declares it answers
(`Purpose.Answers`) before the printed-text read, and `combat_interacts`
carries the combat tier. The response classes here are unchanged. Since
ADR 0142 S4 (2026-10-10) the printed-text read is gone, including the combat
read in the "Combat abilities count in combat" amendment below: every catalog
row declares, and a row that declares nothing (one carried on a card
instance in practice) sets `interacts`, a false-positive stop over a false-negative skip.

`hasAnyLegalResponse` no longer walks the viewer's cards running per-action
predicates. The server enumerates the seat's legal moves and ships them as
`GameView.legal_moves`, so the aggregate question is
`legal_moves.some(m => m.kind !== "pass")` — one scan of a field the engine
already computed. Three consequences for a reader of the sections below:

- **Decision 3's conservatism is now structural rather than deliberate.** The
  client no longer has to assume every permanent is "potentially activatable"
  because it cannot see ability lists; the engine tells it exactly which
  activations are live. The false-positive-over-false-negative preference
  survives, and is what makes an ABSENT `legal_moves` (a pre-S31 server, or a
  frame where the seat owes nothing) resolve to "stop" rather than "skip".
- **Decision 4 is obsolete: mana affordability is now in scope**, for free. The
  enumerator pays for what it offers, so a hand of uncastable 7-drops correctly
  reports no response and the window is skippable.
- **Decision 2's memo cache is gone.** It existed because the card walk was
  O(hand + battlefield + command) per call; an array scan does not need it.
  `_resetCacheForTests` survives as a no-op so test teardowns don't break.

The module split decision 2 argues for (`timing.ts` per-action, `priority.ts`
aggregate) still holds and is unchanged.

## Amendment: a manual pin beats the autopass toggle (#526)

Decision 6 below says the autopass toggle "ignores every gate (stops grid,
smartAutoPass predicate, manual pins, `settings.autoPassPriority`)". The pins
half of that was wrong, and a playtester reported it as a bug: *"When autopass
is turned on, and a manual stop is placed on a step, the game continues to
autopass right through without ever stopping."*

**The precedence is now:** a manual pin (decision 5) sits **above** the autopass
toggle. Everything else in decision 6 stands — the toggle still out-votes
`settings.autoPassPriority`, the stops grid, the smartAutoPass predicate and the
#323 own-stack rule.

**Why the original reading doesn't survive contact with play.** Decision 6's
argument was "the point of autopass is 'no more asking'". But the pin is a
*later and narrower* instruction than the toggle: the toggle is standing intent
("I'm tapped out, carry me"), the pin is a click made for one step of one turn,
and the only reason to make it is to interrupt automatic passing. Under the old
order the affordance was dead in exactly the state where a player needs it —
the PhaseDisplay icon lit up and changed nothing. Decision 5's own argument
("if smartAutoPass could skip a pinned step, the affordance would be a lie")
applies with more force to the toggle, not less.

**It does not strand the toggle.** The pin is consumed on the next step
transition, so the cursor holds once and autopass resumes on its own with no
second click. The player who wants out of autopass entirely still clicks the
toggle.

**Two things deliberately kept above the pin:**

- The guards that are not questions about what the viewer *may* do — an open
  pending choice, an owed declare-blockers decision (#328), the CR 732 loop
  breaker ([ADR 0055](0055-loop-breaker.md), #628), mulligans, game over,
  elimination. All of these hold anyway, so the pin changes nothing there.
- The safety belt (decision 7). Entering the viewer's own `precombat_main`
  *disarms the toggle* instead of passing, which holds the cursor too — so a
  pin on your own main phase loses nothing by sitting under it, and gains the
  disarm. Putting the pin first would leave a forgotten toggle armed for the
  rest of that turn.

**Where the code lives.** The chain was ~90 lines inline in one `$effect` in
`Game.svelte`, which is how the bug survived four sprints: no test could reach
it. It is now `autopassDecision(gates) -> "hold" | "pass" | "clear-toggle"` in
`client/src/lib/autopassDecision.ts`, a pure function over resolved booleans,
with `autopassDecision.test.ts` covering the precedence, #526's reported
configuration and #599's declare-attackers window. The component keeps the
reactive reads and the two side effects.

## Amendment: key windows and response categories (#1307)

**Status:** Accepted · 2026-09-23 · Sprint S35

Smart autopass read the right signal — the viewer's own `legal_moves`, which
the enumerator already filters for timing, targets and mana — and then asked
the wrong questions of it:

- **Mana counted as a response.** "Anything but pass" included `mana` moves, so
  an untapped land held every ticked step. Smart autopass almost never skipped.
- **Most windows were never asked.** Unticked steps always passed, which by
  default is every step of an opponent's turn, counterspell in hand or not. An
  opponent's item on the stack always held, whether or not you could answer it.
- **The autopass toggle passed everything**, a live counterspell included.

### Responses and plays

`client/src/lib/responseWindow.ts` sorts each move (`classifyMove`):

| Move | Class |
|---|---|
| `pass`, `mana` | none — never a reason to hold |
| `land`; a `cast` / `activate` in the viewer's own main phase with an empty stack | play |
| a `cast` / `activate` with `targets_stack` | counter |
| any other `cast` | instant |
| any other `activate` | ability |
| `special_action` | special |
| `attack`, `block` | declaration |
| `choice`, `mulligan`, anything unknown | other |

`hasResponse` is "a counter, instant, ability or special move in an enabled
category". The four categories are settings (`respondCounterspells`,
`respondInstants`, `respondAbilities`, `respondSpecialActions`, schema v12),
all on by default. `hasPlay` is a response or a play, declaration or other move,
plus #328's owed block and #599's declared attack. It is asked only on ticked
steps, so a hand holding just a land still stops on your own main phase, and a
land never holds an opponent's window.

`targets_stack` is a server flag on the legal move (#1307 PR 1). A server that
does not send it gets its counterspells classed as instants, which with the
default categories changes nothing.

### Key windows

Outside the ticked steps, smart autopass now stops in the windows where a
response is worth having (`keyWindow`):

- **stackOpp** — the stack holds something the viewer did not put there, or a
  trigger is still queuing (it could be anyone's).
- **combat** — declare attackers or declare blockers with an attack declared.
- **oppEnd** — an opponent's end step.

Quiet steps (an opponent's upkeep with an empty stack, say) still pass.

### Precedence, strongest first

1. The guards: no priority, mulligans / game over / eliminated, a pending
   choice, an owed block (#328), the loop breaker (#628), no step → hold.
2. The safety belt (§7) → clear-toggle.
3. A manual pin (§5, #526) → hold.
   3b. Stop here (#10138, 2026-12-29): a stack item the viewer marked is on top
   → hold, before it resolves. It beats every pass below, Skip to my turn,
   No interaction and Resolve all included. The mark goes when the item leaves
   the stack.
4. The autopass toggle: stackOpp with a response → hold; stackOpp with a bluff
   armed → bluff; otherwise pass.
   4b. No interaction (#10109, 2026-12-29), on an opponent's turn or under an
   opponent's item on the stack: hold-priority on a non-empty stack → hold; a
   revealed miracle the viewer may cast (#6859) → hold; otherwise pass. It
   reads no response, matched answer, key window, ticked step, bluff or pass
   mode. Your own turn with nothing of an opponent's on the stack falls through
   to rule 5. See ADR 0143 §4.2's amendment of 2026-12-29.
   4c. Resolve all, or a Stop here mark below the top item (#10138,
   2026-12-29), on a non-empty stack: hold-priority → hold; a revealed miracle
   → hold; otherwise pass, in every pass mode and whatever the viewer holds.
   An opponent's spell or activated ability that was not on the stack when
   Resolve all was pressed (or the mark set) suspends it: Resolve all turns
   off, and the pile above a mark waits until that item has resolved. Triggers,
   anyone's, and the viewer's own moves are part of the pile. An empty stack
   ends Resolve all and falls through.
5. `autoPassPriority` off → hold.
6. A non-empty stack: hold-priority → hold; entirely the viewer's own → #323
   (`autoPassOwnStack` ? pass : hold), except that the viewer's own trigger
   on top holds for a move the server marks `answers_now: true` (#6523, and
   the amendment of 2026-12-19, #6999); smart autopass off or
   `alwaysStopOpponentStack` on → hold; in Smart, the 3rd or later repeat of
   one trigger in this resolution chain → pass, unless it targets the viewer or
   a permanent they control and they hold a response (#10138, 2026-12-29); a
   response → hold; a bluff armed → bluff; otherwise pass. "One trigger" is
   the same source card and the same ability (`source_card_id`, `label`,
   `ability_text`); a chain runs from the stack becoming non-empty to its
   emptying; and the repeat does not pass once a card that had no item on the
   stack when that trigger first went on it has joined the chain (a creature's
   own death trigger, an opponent's spell). Infinite loops stay ADR 0193's and
   CR 732's.
7. An empty stack with smart autopass on, in a combat or oppEnd window: a
   response → hold; an instant bluff armed → bluff; otherwise fall through.
8. A ticked step: hold if `smartAutoPass ? hasPlay || engineMayMissMana : true`.
   `engineMayMissMana` is ADR 0118 owner decision 8 ("stop if the engine may
   be wrong", 2026-10-04): the viewer's own main phase, a spell in hand that
   the move list leaves out for mana alone (the Cast anyway row's non-mana
   denials say nothing), and a permanent the viewer controls that carries
   `unimplemented` and has a mana ability on the wire or is a land
   (`client/src/lib/engineMayMissMana.ts`).
9. Pass.

Rules 4, 6 and 7 name a bluff verdict. A bluff only ever replaces a pass. It
never beats a guard, a pin, a real answer or any other hold. See "Bluffing"
below.

### The behaviour change

**With smart autopass on, an opponent's spell you cannot answer now passes.**
That is the S13.6 exit criterion ("Seat 3 holds no instants → cursor
auto-passes through seat 3"), which the old rule 6 never met. A player who
wants every opponent stack item to stop — to read it, or so that stopping
gives nothing away — turns on `alwaysStopOpponentStack` (default off).
Turning smart autopass off does the same, along with its other effects.

### §3 revisited

Decision 3 preferred a false-positive stop to a false-negative skip. That still
holds where the answer is unknown: a missing `legal_moves` while holding
priority counts as a response, and an unrecognised move kind counts as a play.
What changes is that a known *non*-answer no longer holds. Mana and land moves
are known not to be responses, and the enumerator already pays for what it
offers, so the permissive stance is no longer buying safety there. It only
cost clicks. The remaining false negatives are sandbox-only verbs the
enumerator does not list (moving a card by hand). A manual pin or
`alwaysStopOpponentStack` covers those.

### Where the code lives

`responseWindow.ts` holds the questions, `autopassDecision.ts` holds the order,
and `Game.svelte` gathers the gates. `hasAnyLegalResponse` is gone.
`hasNonPassMove` (mana included) stays in `timing.ts` for UI that wants "any
move at all".

### Bluffing

A smart hold is a tell. Automatic passes take one round trip, so any pause
means "they have something". Before this change the only way to bluff was a
manual pin (§5), clicked in advance, one step at a time.

A bluff is a pause the viewer takes when they have nothing. Two settings pick
where (schema v13), and both are off by default:

- `bluffCounterspell` — represent a counter: bluff at an opponent's item on the
  stack.
- `bluffInstant` — represent an instant: bluff there and in the other key
  windows (combat, an opponent's end step).

`bluffMode` picks how:

- **timed** (default) holds for a random delay, then passes. The delay is
  uniform between `bluffDelayMinMs` and `bluffDelayMaxMs` (1500 and 4000 by
  default), clamped to 500–15000 ms (`bluff.ts`).
- **manual** holds until the player clicks next, like a real hold.

Either one also needs the in-game **bluff** button in the phase widget. That is
a session switch (`bluffArmed`) which starts on at game load when either
setting is on, so a player can stop bluffing for the rest of a game without
opening Settings. The widget shows "bluffing — passes in Ns" or "bluffing —
click next" to the viewer only.

> **Amended by ADR 0111 §5 (S56 PR 1, #1958):** the bluff button is now always
> shown, not only when a bluff setting is on. It is a split button: the main
> part arms and disarms in one click (and so does the `b` key); with neither
> kind chosen that click also turns on "represent a counterspell". Its `▾` sets
> which bluff and how, writing the same settings. It is disabled while smart
> auto-pass is off.

The timed bluff lives in `Game.svelte` and is careful about one thing: it must
never pass a window that has changed under it.

- The delay is rolled once per frame (`seq`). A re-run of the effect on the
  same frame keeps the timer.
- Any other verdict cancels it, and so do `next`, any action sent through the
  board, and leaving the game.
- When it fires, it checks the frame is unchanged, that no pass was already
  sent for it, and that the client's action count has not moved (so any send
  path counts). It then re-runs the decision, and passes only if the answer is
  still a timed bluff or a pass.

**Costs, stated:**

- **Every bluff slows the table.** Several seats bluffing timed at a four-player
  table add up. The delay range is adjustable and both bluffs are off by
  default.
- **A timed bluff has a ceiling.** It always ends inside its range, so a pause
  longer than the maximum still means a real answer. Manual mode removes the
  ceiling, at the price of a click.
- `alwaysStopOpponentStack` is the other way to give nothing away on the stack:
  stop every time, answer or not.

### "Considering a response…"

The "Opponent thinking indicator" under "Not done" is resolved, and without the
cross-seat visibility it was waiting on. The client shows a "{name} is
considering a response…" chip, on the seat and in the stack overlay, when a
human seat other than the viewer's has held priority for more than 800 ms in a
response window. A response window is one where the stack is non-empty or the
holder is not the active seat, no blocking choice is open, and nobody owes a
block decision.

It is derived entirely client-side, from public data and elapsed time
(`considering.ts`). There is no protocol change and nothing leaks. An automatic
pass clears in about one round trip, well inside 800 ms. So a real hold, a
timed bluff, a manual bluff and a player who has stepped away all look the
same, which is the point. Bot seats keep their own `botThinking` chip.

## Amendment: only real interaction stops you (#2853)

**Status:** Accepted · 2026-10-09 · Sprint S60

In a real Commander game smart autopass almost never passed an opponent's
stack item. `classifyMove` counted every affordable non-mana activated ability
as an `ability` response, and `respondAbilities` was on by default, so a Mind
Stone, a fetch land, a Clue, a Wayfarer's Bauble or a card with cycling in hand
held every opponent spell. A probe in `internal/legal` reproduced it: three
Forests and Llanowar Elves give only pass and mana moves, and adding Mind Stone
and Evolving Wilds adds two `activate` moves with nothing to say they answer
anything.

**Owner decision 1 (2026-10-09).** By default an opponent's stack item stops you
only for real interaction: an instant you can cast, a counterspell or anything
else targeting the stack, or an activated ability that targets. An untargeted
value ability no longer stops you, and a setting brings the old behaviour back.

**Owner decision 2 (2026-10-09).** The hold toggle keeps holding every stack, an
opponent's item included. Its tooltip and shortcut hint now say so, and it
clears itself once the stack empties.

**Owner answer 2 (2026-10-09, on review).** An untargeted ability that DOES
interact must still stop you by default ("Stop for these too"): a sacrifice
outlet, regeneration, protection, indestructible, hexproof or shroud, phasing,
a blink, damage prevention, a pump or counters. Special actions stay on by
default (owner answer 1; a separate issue will look at them).

**The goal (owner, 2026-10-09).** "Make the autopass as smart as possible and as
convenient as possible so most of the time players are not thinking why do I
have to click to pass or thinking I missed my window to respond." Two halves,
both held: no pointless stops, and no missed windows.

### What changed

- **`has_targets` on the legal move.** The enumerator sets it on every `cast`
  and `activate` announcement that chose at least one target, on the stack or
  anywhere else (`legal.Move.HasTargets`, `docs/protocol.md`). It is per
  announcement, like `targets_stack`, and rides in `capLegalMoves`' key
  `(source, kind, targets_stack, has_targets)`, so a capped list never merges a
  targeted mode into an untargeted one.
- **`interacts` on the legal move.** For an untargeted activation that can still
  answer the stack, the enumerator sets `interacts`
  (`server/internal/legal/interacts.go`, `docs/protocol.md`). It reads the
  ability's shape, because the effect is a closure:
  - the cost: sacrificing, exiling or returning a creature you control (a
    sacrifice outlet or a save). Sacrificing a land, a Food, a Treasure, a Clue
    or a plain artifact is a price, not an answer;
  - the declared purpose (ADR 0126 §6): a pump, a combat-damage shield, damage
    to a creature, a sweep;
  - the printed effect text after the cost: regenerate, protection,
    indestructible, hexproof, shroud, persist, undying, first strike, double
    strike, deathtouch, phasing, prevention or redirection, a power/toughness
    change or +1/+1 and -1/-1 counters (monstrosity and adapt included), a
    blink, returning itself to hand, damage to each creature, a destroy that is
    not "destroy this", and "can't cast".

  On a mana ability only a creature sacrifice outlet (Ashnod's Altar, Phyrexian
  Altar) sets it. The rules lean to "interacts" only where the text cannot say.
  `interacts_internal_test.go` pins a list of printed answers and a list of
  printed value rows. An audit of the catalog's 706 untargeted instant-speed
  activated rows marked 245 as interacting; those outside the plain categories
  (regenerate, a pump, protection, prevention) were read one by one, and the
  value rows it caught at first (charge and storage counters, damage to each
  opponent, "destroy this enchantment", sacrificing Foods, Treasures and
  lands) were moved out by narrowing the rules. `interacts` is in the cap key
  too.
- **A new class.** `classifyMove` keeps `counter` and `instant` as they were and
  splits the rest of the activations:

  | Move | Class |
  |---|---|
  | `activate` with `has_targets` or `interacts` (not `targets_stack`) | ability |
  | `mana` with `interacts`, outside the viewer's sorcery window | ability |
  | any other `activate` | untargeted |

  Cycling is an `activate` from the hand, with no target, so it is untargeted.
  Special actions keep their own `special` class and setting. A server that
  sends no `has_targets` gets every non-counter activation classed as
  untargeted.
- **A fifth "Stop for" category.** `respondUntargetedAbilities` ("Value
  abilities (Mind Stone, fetch lands, Clues, cycling)"), off by default.
  `respondAbilities` now reads "Abilities that target or protect something
  (pumps, sacrifice outlets, regeneration)". Ticking the new one restores the
  pre-#2853 meaning of "Activated abilities". The Settings page says what the
  default stops for.
- **No missed windows: a visible "wait".** While the ADR 0119 §2 stack hold
  counts down to an automatic pass on an opponent's item, the action dock
  already showed "auto-pass in 1.4 s". It now carries a **wait** button beside
  it (`L.waitToRespond`, "wait, let me respond"). One click, or the hold key
  `h`, arms the hold toggle: the verdict turns to hold, the pending pass is
  cancelled, and the hold clears itself when that stack empties. A real answer
  in hand never reaches the countdown at all: the verdict is hold, and the
  timed pass re-asks the decision when it fires and goes only on a pass.
- **The hold toggle is for one stack.** `holdPriority` still holds every
  non-empty stack (rule 6 checks it before the own-versus-opponent split, as
  before). `noteStackForHold`, called with every frame, remembers a live stack
  while the hold is on (an item in either stack representation, or a trigger
  still queuing) and turns the hold off on the first frame after it with
  nothing there. Arming it on an empty stack, before a cast, never clears it.

The precedence list above is unchanged.

### The settings migration (schema v22)

A stored blob is materialised (see v15 → v16), so a stored
`respondAbilities: true` from the all-on v12 default cannot be told from a
chosen one. A `Stop for` list that differs from that default can be: a player
who turned any of the four v12 categories off looked at the list and left
abilities as they wanted them. So, for a blob from before v22:

- all four categories still on (or not stored at all): `respondUntargetedAbilities`
  takes the new default, `false`;
- any of the four off: `respondUntargetedAbilities` follows `respondAbilities`,
  which keeps their old "any ability" meaning.

An account copy from a v21 client goes through the same migrate
(`applySyncedCopy`). From v22 on, the stored value stands, and a non-boolean
falls back to the default.

### Costs

- A player who wanted a stop to crack a fetch land in response must now tick
  "Untargeted abilities", pin the step, or arm the hold.
- `interacts` is read from printed text, so a row whose label is worded unusually
  can be misread either way. The test lists are where a misread is fixed.
- Some combat-relevant untargeted rows still do not stop you: granting flying,
  haste, trample, menace or lifelink, "can block an additional creature", and a
  land or artifact that becomes a creature until end of turn. A board full of
  them would stop on every opponent spell, so they are left out for now.

## Amendment: ticked steps and combat abilities (#2871)

**Status:** Accepted · 2026-10-09 · Sprint S60

The owner's goal, which governs every choice here, is the one #2853 states:
"make the autopass as smart as possible and as convenient as possible so most
of the time players are not thinking why do I have to click to pass or thinking
I missed my window to respond".

### Stop at a ticked step only when I can do something

Rule 8 already skipped a ticked step with nothing to do in it, but only as one
half of `smartAutoPass`, whose other half governs the opponent's stack and the
key windows. A player who turned smart auto-pass off to see every opponent spell
also lost the skip, and nothing on the Settings page said the two were joined.

- **A setting of its own.** `gameplay.stepStopsOnlyWhenCanAct`, "Only stop at
  my ticked steps when I can do something", sits under the step grid, on by
  default. Rule 8 reads it in place of `smartAutoPass`:
  `stepStopsOnlyWhenCanAct ? hasPlay || engineMayMissMana : true`.
  `smartAutoPass` keeps rules 6 and 7 (opponent stack items and the key
  windows).
- **One toggle, not one per step.** The issue asked for a per-step option. One
  global toggle is simpler, and every step wants the same answer: a ticked step
  you cannot act on is dead air, whichever step it is. A player who wants one
  step to stop every time pins it (§5) or turns the toggle off. A per-step
  column would double the grid for a choice nobody has asked to make per step.
- **What counts as something to do** is `hasPlay`, unchanged:
  - on the viewer's own main phase with an empty stack, any cast, activation or
    land the enumerator offers (a value ability and a crew included), plus
    ADR 0118 owner decision 8's spell held back for mana alone. A main phase
    with any play in it is never skipped; only one with mana moves and nothing
    else is;
  - elsewhere, a move in an enabled "Stop for" category, a declaration, a
    choice, an unknown kind, an owed block (#328) or a declared attack (#599).
- **The "Stop for" list** applies whenever either setting is on, so its
  fieldset is disabled only when both are off.

### Combat abilities count in combat

#2853's costs named a gap: some untargeted abilities change a fight without
answering a spell, so `interacts` leaves them out, and smart auto-pass passed
the window to use them. They are now a response in a combat window and nowhere
else, because a board of them would stop the viewer on every spell.

- **`combat_interacts` on the legal move**, a server bit of its own rather
  than a wider `interacts`, so the client can gate it on the window
  (`server/internal/legal/combat_interacts.go`, `docs/protocol.md`). It is set
  on an untargeted activation that `interacts` does not mark, read from the
  ability's shape:
  - a crew cost (CR 702.122), or a crew row whose cost is printed another way;
  - printed effect text that makes it a creature (a manland, an animated
    artifact), gives or takes away flying, haste, trample, menace, lifelink,
    vigilance or reach, lets a creature block an additional creature or any
    number, makes it unblockable, lures ("must be blocked"), forces attacks,
    taps or untaps the enchanted creature, doubles damage, or makes tokens
    that enter tapped and attacking.
- **`combat_defender_only`, for token makers (owner answer, 2026-10-09).** An
  activation that makes a creature token that does not enter tapped, populates
  or amasses, and grants no combat keyword, sets `combat_interacts` and
  `combat_defender_only`. A token is a blocker, so it counts as a response only
  while the viewer is a defending player in this combat (`isDefending`: some
  attacker's defending player is the viewer, which covers a planeswalker they
  control and a battle they protect). When another player is attacked, or
  before attackers are declared, it stays untargeted. Crew, manlands and the
  keyword grants are not narrowed. A token row that also grants haste
  (Sokenzan, Ingris Stingerquill) or makes attacking tokens (Dalkovan
  Encampment) is a plain combat ability.

  Both bits ride in `capLegalMoves`' key, now `(source, kind, targets_stack,
  has_targets, interacts, combat_interacts, combat_defender_only)`. The change to `interacts.go` is
  none: `abilityInteracts` is asked first, and a row it marks is never marked
  again.
- **The combat window** (`inCombatWindow`, `client/src/lib/responseWindow.ts`):
  beginning of combat, declare attackers and declare blockers, or a triggered
  or activated item on the stack whose text names an attack or a block. Combat
  damage and end of combat are too late to make a blocker. There,
  `classifyMove` classes a `combat_interacts` activation as `ability` (on by
  default); elsewhere it stays `untargeted` (off by default). So a crew or a
  manland stops you at an opponent's declare attackers or blockers, and on a
  ticked beginning of combat, and not for an opponent's main-phase sorcery. A
  token maker stops you there only when you are the one attacked.
- **The audit.** Of the catalog's 478 untargeted, instant-speed activated rows
  that `interacts` does not mark, the rules mark 58 as combat abilities (27
  crew rows, the manlands and animated artifacts, the keyword grants, the
  extra-block rows) and 52 as defender-only token makers. The rest were read
  one by one. A tapped token (Automated Assembly Line) and a non-creature token
  (Treasure, Food, Clue, Blood) do not count; "becomes that type" and "becomes
  prepared" do not either. `combat_interacts_internal_test.go` pins both lists.

### The settings migration (schema v23)

A blob from before v23 copies `stepStopsOnlyWhenCanAct` from its
`smartAutoPass`, so nobody's behaviour changes: a player who turned smart
auto-pass off still stops at every ticked step, and everyone else keeps
skipping the empty ones. An account copy from a v22 client goes through the
same migrate (`applySyncedCopy`). From v23 on, the stored value stands, and a
non-boolean falls back to the default (on).

### Costs

- A token maker counts only while you defend, so a boast token maker
  (Dragonkin Berserker, Usher of the Fallen) or Goro-Goro's Dragon, usable only
  while you attack, never stops you. Their own turn's combat is the active
  player's to stop on (a ticked step or a pin).
- `combat_interacts` is read from printed text like `interacts`, with the same
  risk of a misread either way; the test lists are where one is fixed.
- A pump written without a `+N/+N` ("Double this creature's power") is still
  read as value by `interacts`; #2872's declared answers is the place to fix
  that, not this text reader.

## Amendment: pass turn walks the turn (#2881)

**Status:** Accepted · 2026-10-09 · Sprint S59. The dock's End turn no longer
sends `end_turn`: see
[the amendment of 2026-12-27](#amendment-of-2026-12-27-9316-9321-end-turn-stops-when-you-can-answer).

Decision 6 calls `pass turn` an "active-player-only whole-turn skip". It was
built as one: the server jumped the cursor to the next seat's untap step, so
the steps left in the turn never began. "At the beginning of combat", "at the
beginning of your end step" and every other step trigger was skipped with them,
for every player, and so was the cleanup discard. CR 500.1 has every phase
happen every turn, and CR 500.6 fires an "at the beginning of" trigger as its
step begins.

**Now:** the dock's Pass turn sends a new action, `end_turn`
(`Game.EndTurnByPassing`, `server/internal/game/pass_turn.go`). It is a
standing instruction to pass priority for the active player every time they
would hold it, until their turn ends. The steps are walked by the ordinary
priority engine, so each one begins, its triggers go on the stack the next
time a player would receive priority (CR 117.5, 603.3), and they resolve.

- **Only the active player is passed for.** The other players still get
  priority in every step (CR 117.3d). Their own automatic passing (this ADR's
  smart autopass, or a bot runner) decides whether they stop, so nobody misses
  a window because someone else passed the turn.
- **A decision stops it.** A "may", a target, a trigger ordering, the cleanup
  discard or any other prompt the table waits for, any prompt owed by the
  passing player, the CR 732 loop notice, or a pass the rules refuse (an attack
  requirement, CR 508.1d). The player answers, and the passing resumes on its
  own: `actions.Dispatch` settles it after every action, the room after every
  automatic answer.
- **It ends with the turn**, by any route, and an undo of the `end_turn` takes
  it back. It is not part of a restore point; after a server restart the
  active player presses Pass turn again.
- **A turn passed at a table of bots is slower than the old jump**: each bot
  passes each step at its table pace. (Since #8944, only during an attack or
  with something on the stack; otherwise it passes within 250 ms while a person is still in the game.)

The sandbox jump is unchanged and still reachable: `pass_turn`
(`Game.PassTurn`). [ADR 0143](0143-gameplay-settings-overhaul.md) Q5 moves it to
the ⋯ menu and relabels the dock's control "End turn"; that is its delivery PR
5, not this change.

## Amendment: a free answer stops you only for a threat (#3555)

**Status:** Accepted · 2026-10-15 · Sprint S72

Two bot arena audits (2026-10-14, 64 seat-games, every priority window put
through `autopassDecision` on default settings) found untargeted stack-tier
answers stopping their controller on almost every opponent spell and almost
never being used. A free sacrifice outlet (Viscera Seer, Ashnod's Altar)
stopped on about 120 opponent items it never acted on. Selfless Spirit
(`protect`) stopped on 18 opponent stack items and acted once, and on 8
empty-stack opponent end steps and acted on none. Purphoros (`pump`) and
Batterskull (`protect`) acted on none of theirs. In combat the same answers
were used often (Selfless Spirit: 29 stops, 13 acted). Owner answer 2 of the
#2853 amendment made these answers stop you by default, wherever an opponent's
item waits, and that is the half of the goal ("not thinking why do I have to
click to pass") it missed.

**Owner answers (2026-10-15, "Use recommendations for all").**

1. **Q1 (a): threat-gate a free sacrifice outlet.** On an opponent's stack item
   a `sac_outlet` answer counts only when that item threatens you. At an
   opponent's end step with an empty stack it never counts. Combat is
   unchanged.
2. **Q2 (a): the same gate for `protect`, `pump` and `prevent`.** `remove`,
   `restrict`, instants and flash keep stopping as they do today. `survive`
   (regenerate, indestructible, persist, undying, phasing, a blink), which
   [ADR 0142's 2026-10-15 amendment](0142-declared-answers-on-catalog-abilities.md)
   split from `protect` the same day, is gated with it: the question was
   asked about `protect` before the split, and Selfless Spirit, its example,
   now declares `survive`.
3. **Q3 (a): the server applies it** when it sets `interacts`, as it does for
   ADR 0142's owner answer 4. There is no protocol change, and the client, the
   bot and the MCP seat all get it.

**What "threatens you" means.** An item on the stack that the seat does not
control threatens it when:

- it **targets** the seat, a permanent the seat controls, or an item on the
  stack the seat controls (removal on your creature, a steal, an Aura, burn
  or an edict aimed at you, a counterspell aimed at your spell); or
- it is an **instant or sorcery spell with no target**, which could be a
  wipe, an edict or a steal.

Two readings the recommendation left open, settled here. A target on the
seat itself counts, not only on its permanents: `prevent` answers burn to the
face, and a targeted edict ("target player sacrifices a creature") is an
edict. And "a spell" means an instant or a sorcery. A permanent spell with no
target does nothing to the board while it is on the stack; its enters
trigger is an item of its own, and counts when it targets something of yours.
An untargeted triggered or activated ability is not a threat either, as the
recommendation said: the enumerator cannot tell a Massacre Wurm's enters
trigger from a draw trigger without the effect, so a wipe that arrives as a
trigger is the missed window this costs. An instant or sorcery is the
conservative reading: an opponent's Divination still stops you.

**How it is applied** (`server/internal/legal/interacts.go`):

- A row whose declared answers include `protect`, `survive`, `pump`,
  `prevent` or `sac_outlet` sets `interacts` only while the stack threatens the seat
  (`stackThreatens`). A row that also declares `remove` or `restrict` is not
  gated.
- Without a threat the row sets `combat_interacts` instead (never
  `combat_defender_only`: a pump or a shield helps an attacker too). The
  client counts that in its combat window (beginning of combat, declare
  attackers, declare blockers, an attack or block trigger on the stack), so
  combat stops for these answers as it did, and the empty-stack end step,
  an opponent's upkeep and an untargeted opponent spell do not.
- A mana sacrifice outlet (Ashnod's Altar) cannot carry `combat_interacts`, so
  the server reads the step itself: it sets `interacts` while the stack
  threatens the seat or in beginning of combat, declare attackers or declare
  blockers.
- ADR 0142's owner answer 4 is unchanged: "Sacrifice this creature: …" sets
  `interacts` while its creature is targeted by an opponent's item, and
  `combat_interacts` while it attacks or blocks, whatever the row declares.
  A row that declares nothing still sets `interacts` (ADR 0142 owner answer 3).

`threat_gate_test.go` and `TestAnswerFlagsThreatGate` (internal/legal) pin
both halves: an empty stack, an opponent's removal aimed at another player, an
opponent's creature spell and an untargeted trigger do not set `interacts` for
Viscera Seer, Undercity Troll, Evernight Shade, Spore Frog, Selfless Spirit or
Ashnod's Altar; removal on your creature, an untargeted sorcery, a spell aimed
at you, a counterspell aimed at your spell and a trigger aimed at your
creature do, and Pestilence (`remove`) interacts throughout.

**Measured.** Four seeded lockstep games (mono-black aristocrats, mono-white
weenie, esper control, boros voltron; 9,113 priority windows) replayed through
`autopassDecision` on default settings, before and after: stops on opponent
stack items fell from 96 to 87 and at opponent end steps from 15 to 13, and
none of the stops removed was one the bot acted on (27 and 4 acted on, before
and after). Combat stops were unchanged (244, 128 acted on).

**Costs.**

- A wipe or an edict that arrives as an ability with no target does not stop
  you for a free outlet, a shield or a pump when its catalog row declares
  neither a sweep nor an edict. Tick the step, pin it, arm the hold, or turn
  on "Value abilities" in "Stop for" to see it. An activated ability is read
  since #3825 and a triggered one since #3882, below.
- An opponent's untargeted instant or sorcery still stops you, a Divination
  included: without reading the spell's effect, the gate cannot tell it from a
  Wrath.

### Amendment: an untargeted wipe from an activated ability is a threat (#3825)

**Status:** Accepted · 2026-10-15 · Sprint S72

The first cut above missed the wipes that arrive as an activated ability: a
planeswalker's minus, Nevinyrral's Disk, Pestilence, Pernicious Deed, Ratchet
Bomb, Oblivion Stone. They have no target and are no instant or sorcery, and
a free sacrifice outlet, a regeneration shield or a protect effect matters
most against exactly these.

An activated ability of an item the seat does not control now also threatens
the seat when it **affects permanents the seat controls without targeting
them**. A stack item has no card type to read, so the server reads what the
catalog row it came from declares (`StackItem.AbilityPurpose`, through the
`Params.Ability` ref every catalog activation carries):

- a declared sweep (`Purpose.Sweep`: destroy, exile, bounce, damage, -N/-N or
  sacrifice) threatens when the seat controls a permanent of the class it
  matches (`sweepReaches`). `Matches` is an upper bound (`Partial`), so a
  miss is certain and a hit is a possibility. A sweep that names only the
  opponents' permanents (`OpponentsOnly`) is read the same way: the opponent
  is the ability's controller, so the seat is who it reaches. A creature
  sweep against a board with no creature does not stop you;
- else a row that declares `remove` (an edict, a sweep with no class named)
  threatens, since its candidates cannot be narrowed.

Everything else about an opponent's activated ability is as before: it
threatens by its targets, and an ability that pumps, shields or draws on its
own board does not. An activation with no catalog row (a sandbox activation,
a card carrying its own ability list) is not read. A triggered ability is
read since #3882, below.

Pernicious Deed is not in the catalog yet. When it lands, its `{X}, Sacrifice
this: Destroy each artifact, creature and enchantment with mana value X or
less` row declares the sweep and gets this with no further change.
`ability_threat_test.go` and `TestSweepReaches` (internal/legal) pin it:
Nevinyrral's Disk, Pestilence, The Eternal Wanderer's -4 and Liliana of the
Veil's -6 stop Viscera Seer, Undercity Troll, Evernight Shade, Spore Frog,
Selfless Spirit and Ashnod's Altar; an opponent's Evernight Shade pump, an
ability with no row and the seat's own Pestilence do not.

### Amendment: a sweep or an edict from a triggered ability is a threat (#3882)

**Status:** Accepted · 2026-10-15 · Sprint S72

#3825 left triggered abilities as a recorded cost: a saga chapter that
destroys all creatures, a Massacre Wurm's enters trigger, a "whenever ...
each opponent sacrifices a creature" trigger arrive untargeted and are no
instant or sorcery, so a free outlet, shield or pump did not stop you for
them.

An opponent's triggered ability now threatens the seat by the same rule as an
activated one (`abilityReaches`). A triggered stack item carries the same
`Params.Ability` ref, to the catalog triggered row, and
`StackItem.AbilityPurpose` reads that row's `Purpose`:

- a declared `Sweep` threatens when the seat controls a permanent of its class
  (`sweepReaches`, unchanged). Triggered rows already declared it for the bot:
  the saga chapters (Phyrexian Scriptures II, The Elder Dragon War I, One Ring
  to Rule Them All II, The Great Synthesis II, The Argent Etchings III),
  Toxrill, Noxious Ghoul, Balefire Dragon, Plague Boiler and others;
- an edict is declared `AnswerRemove` on the triggered row, which
  `effects.Register` now accepts on a triggered row and nowhere else off an
  activated one (the guard in ADR 0142 §2 refused it). `effects.TriggerEdict`
  wraps the row. Declared: Fleshbag Marauder, Merciless Executioner,
  Accursed Marauder, Plaguecrafter, Demon's Disciple, Sheoldred (the True
  Scriptures), Tithing Blade, and the dies edicts Butcher of Malakir, Grave
  Pact and Dictate of Erebos. Edicts whose effect is written in a body
  function of the card declare it on the row all the same: Barrensteppe
  Siege (Mardu), Witch of the Moors (both of its rows), Winter, Tormented
  Loner, Witch-king of Angmar, The Eldest Reborn (chapter I), The Grim
  Captain, Portal to Phyrexia, Shadowgrange Archfiend and Momentum Breaker.
  `remove` is a gate input only; the bot prices none of it
  (`PurposeView.Priced` ignores `Answers`);
- a permanent declares its enters effect on the card, not on the row, so an
  enters-watching row with no sweep of its own takes the sweep of its source
  card on the battlefield (Massacre Wurm, Crater Hellion). A card with a
  second enters-watching trigger would read as sweeping through it too, a stop
  over a missed window (decision 3).

A trigger that only touches their own board (a graveyard exile, damage to
each opponent), a death trigger that is not a sweep (Massacre Wurm's life
loss), the seat's own trigger, and a trigger built as an unkeyed closure (no
catalog ref) do not stop you.

**Costs.** The declaration is per row: a body function cannot be read, so a
new edict trigger stops you only once it is wrapped in `TriggerEdict`. The
sweep triggers need nothing. A declared edict stops you for the whole row, so
Winter's enters trigger stops you before it is known whether anything is
sacrificed (its "when you do" edict is a separate item with no row), and
Pharika's Spawn, whose edict needs the escape, is not declared because it
would also stop you for a cast from hand. A sweep a card declares on a mode or
an alternative cost is not read here.

`trigger_threat_test.go` (internal/legal) pins it: Fleshbag Marauder's edict,
Butcher of Malakir's dies edict, Phyrexian Scriptures II, Toxrill's slime
counters and Massacre Wurm's enters trigger stop Viscera Seer, Undercity
Troll, Evernight Shade, Spore Frog, Selfless Spirit and Ashnod's Altar;
Phyrexian Scriptures III, Massacre Wurm's life loss, Purphoros's damage and the
seat's own Fleshbag Marauder do not. The same file pins Barrensteppe Siege's
Mardu edict, Witch of the Moors' and Winter's enters trigger as stops, and
Barrensteppe Siege's Abzan counters and the seat's own Witch of the Moors as
not.

### Amendment of 2026-12-23: an edict on one player threatens only that player (#7595)

**Status:** Accepted · 2026-12-23 · Sprint S75 — Agents at the table: a current seat, quieter turns, sharper bots

Braids, Cabal Minion's "at the beginning of each player's upkeep, that player
sacrifices an artifact, creature, or land" and the rows like it (Smokestack,
Ruthless Winnower, Sheoldred, Whispering One) declared no edict, so a held save
matched nothing in the seat's own upkeep. They now declare `remove`, as #3882's
edicts do. `remove` alone would also stop every other player, so a triggered row
may declare beside it which player its event names (`Purpose.EdictPlayer`, set
by `effects.TriggerEdictOf`): the event's `Actor` (a step's player, a caster, a
searcher) or its `Target` (the player dealt the damage). `abilityReaches` then
reads the edict as reaching that player alone. A row that names nobody, and an
item with no triggering event, reach everyone as before.

An edict is still not read by class: Molder Slug stops a player with no
artifact, and Smokestack one it owes no soot counter, a stop over a missed
window (decision 3). A punisher ("loses 3 life unless that player sacrifices
..."), an optional sacrifice and a villainous choice are not declared, since the
player may keep everything. `EdictPlayer` is catalog data, not on the wire, and
the bot prices none of it. `upkeep_edict_test.go` (internal/legal) pins the two
upkeeps, and `TestEdictTriggerRowsDeclareTheEdict` (internal/decks) holds every
untargeted row whose label reads as an edict to a declaration or a named
exception (Pharika's Spawn, above; The Five Stages of Grief, whose undeclared
targeted chapters the bot would then read as the removal).

### Amendment of 2026-12-24: an edict on each opponent never reaches its controller (#7858)

**Status:** Accepted · 2026-12-24 · Sprint S75 — Agents at the table: a current seat, quieter turns, sharper bots

The amendment above left "each opponent sacrifices" naming nobody, so it
reached everyone, the seat's own Dictate of Erebos included. #7434's
own-stack hold then kept the seat's sacrifice outlets stopped under its own
trigger, the one thing that trigger can never take. `EdictPlayer` gains
`opponents`: the row takes only from its controller's opponents, and
`edictReaches` reads it as reaching every seat but the item's controller,
with or without a triggering event. The untargeted triggered rows whose label
says each opponent, each other player or defending player sacrifices declare
it (Grave Pact, Butcher of Malakir, Dictate of Erebos, Thraximundar, the saga
chapters), and `TestOpponentEdictRowsDeclareTheirOpponents` (internal/decks)
holds them to it. Gisa's Favorite Shovel is the named exception: an
Equipment's controller need not be the attacking player. "Each player
sacrifices" rows (Fleshbag Marauder) are unchanged, and an opponent's Dictate
still reaches you.

**Measured.** pass37's table T0 (seeds 3700000–007, `--autopass`, lockstep):
the same 8 games, stops 2,247 → 2,245, own-stack false stops 2 → 0, missed
answers 18 → 18. `boteval strength --seeds 4` against the pin is identical
(19 / 24, suite 2383 / 2754).

### Amendment of 2026-11-02: an ability is read where the engine keeps it (#4779)

**Status:** Accepted · 2026-11-02 · Sprint S75 — Agents at the table: a current seat, quieter turns, sharper bots

The engine keeps an activated or triggered ability on the stack as a
`StackMeta` entry alone, with no card on the stack zone (`game/stack.go`).
`stackThreatens` (#3555) and owner answer 4's `selfSacrificeThreatened`
walked only the cards in `g.Stack`, so an opponent's ability aimed at your
creature, Royal Assassin's activation or Ravenous Chupacabra's enters
trigger, set neither a threat-gated row's `interacts` nor a self-sacrifice
row's, while #4734's `answers_now` said yes. A move with no `answers_now`
verdict, which the browser and the bot's Layer A read through the old flag,
skipped a window in which you could answer it.

Both helpers now read every item through `stackEntries`, the reader #4734's
`readStack` uses: the spell cards with their metadata, then every ability.
The rules above are unchanged; what they read is now the whole stack. The
#3555, #3825 and #3882 tests put their abilities on the stack as metadata
alone, as the engine does, instead of beside a placeholder card that hid
the gap. `stack_ability_threat_test.go` pins the regression: an opponent's
activated and triggered ability aimed at Undercity Troll stop every gated
answer and agree with `answers_now`, one aimed at Sakura-Tribe Elder makes
its self-sacrifice interact, and the same ability aimed at the opponent's
own creature, or the seat's own, does not.

## Amendment: a value instant does not stop you on an opponent's spell (#2877)

**Status:** Accepted · 2026-10-30 · Sprint S78

Since #2853 an untargeted value ability (Mind Stone, cycling) does not stop
you on an opponent's stack item, but every castable instant still did,
however little it had to say. ADR 0142's Q5 kept that question apart. A
2026-10-14 bot arena replay (eight seeded four-seat games, 32 seat-games,
every priority window through `autopassDecision` on default settings)
counted about 75 stops whose only responses were value instants: Altar's
Reap 16 on opponent stack items and 4 in combat, none acted on; Entomb 10 on
the stack (none acted on) and 6 at an opponent's end step (2 acted on);
Frantic Search 8 on the stack (none) and 11 in combat or at an end step (6);
Dig Through Time 19, none. Real answers (Pongify, Counterspell, Swan Song,
Absorb, Force of Negation) were acted on far more often.

**Owner decision (2026-10-30): option (a).** A castable "value" instant
(Opt, Brainstorm) does not stop smart auto-pass on an opponent's stack item
by default, and a setting turns the stop back on. The combat and
opponent's-end-step stops stay: those are rule 7's windows, and they are
where a value instant is cast.

### What changed

- **The server says which casts answer nothing.** A cast move whose
  announcement is declared exactly `value` (ADR 0142's
  [2026-10-30 amendment](0142-declared-answers-on-catalog-abilities.md#amendment-2026-10-30--spells-declare-what-they-answer-2877--accepted))
  carries `value_only`. It never does on a cast that targets the stack, that
  gives up a creature as a cost (Altar's Reap is a sacrifice outlet), or
  that declares nothing; an undeclared instant stops you as before.
- **A new class.** `classifyMove` reads a `value_only` cast as
  `valueInstant` while the stack holds something, and as `instant` with the
  stack empty:

  | Move | Class |
  |---|---|
  | `cast` with `value_only`, stack not empty (not `targets_stack`, not the sorcery window) | valueInstant |
  | `cast` with `value_only`, stack empty | instant |

  The stack question is only asked with an opponent's item on it (a stack of
  your own is #323's, rule 6), and that item is what a value instant has no
  answer to. After it resolves you get priority again with the stack empty,
  and in combat or at an opponent's end step rule 7 holds for the instant.
- **A sixth "What counts as a response" category.**
  `gameplay.respondValueInstants`, labelled **Value instants (Opt,
  Brainstorm) on an opponent's spell** (`L.respondValueInstantsToggle`), off
  by default, under **Instants and flash** in Settings → Gameplay →
  Advanced. It narrows that category: a `valueInstant` counts only when both
  are on, and the checkbox is disabled while instants are off. The list's
  help adds: "A value instant, like Opt or Brainstorm, counts in combat and
  at an opponent's end step, and on an opponent's spell only when you tick
  it above."
- **The pass says why.** When rule 6 passes an opponent's item and the
  viewer held only a value instant, the dock's chip reads "Passed for you:
  only a value instant to respond with" (or "stack hold ended, only a value
  instant to respond with"), with the chip's Undo as usual
  (`passReason.ts`, gate `heldValueInstant`, which the decision never
  reads).
- **The MCP seat's smart pass** (`mcpseat/smart.go`) mirrors the default:
  a `value_only` cast is no response while the stack holds something.

The precedence list is unchanged. Careful stops at every opponent item
anyway, Manual holds everywhere, and Skip to my turn passes everything.

### No missed window

Only the client's automatic pass changes: priority is given exactly as
before (CR 117.3d), and the cast is legal and offered as before. A player who
wants Opt in response to a particular spell has, in that window, the stack
hold's countdown with its **wait** button (ADR 0119 §2, the table's pace),
the hold key `h`, a phase pin, or the pass chip's Undo; for every spell,
the setting. In combat and at an opponent's end step nothing changes.

### The settings migration (schema v31)

A blob from before v31 takes `respondValueInstants` from
`respondUntargetedAbilities`: a player who ticked "Value abilities" (off by
default since v22) asked to be stopped for value plays, so value instants
keep stopping them. Everyone else gets the new default, off. An account
copy from a v30 client goes through the same migrate (`applySyncedCopy`).
From v31 on, the stored value stands, and a non-boolean falls back to the
default.

### Costs

- A value instant cast *in response* for its own sake (Brainstorm to hide
  cards from a discard spell, a cantrip to dig for an answer to the spell on
  the stack) no longer stops you by default. Tick the setting, or use wait,
  hold or a pin.
- Until ADR 0142's spell sweep reaches it, an instant that answers nothing
  but declares nothing still stops you (about 946 instants and 151 flash
  cards on 2026-10-30). That is a pointless stop, not a missed window.
- A spell's other declared answers are not tiered or threat-gated: Altar's
  Reap (`sac_outlet`) still stops you on every opponent spell, as #3555's Q2
  kept for instants. Gating them would be a decision of its own.

## Amendment: turning face up is the special action that stops you (#2861)

**Status:** Accepted · 2026-11-05 · Sprint S78

The #2853 amendment kept special actions in one category, on by default
(owner answer 1), and left them to a separate issue. So smart auto-pass
still stopped you on every opponent stack item while you could take any
special action: a foretell card in hand on your own turn, a suspend card
with instant timing, a Damping Engine's ignore, and a face-down creature
you could turn face up. Only the last can answer a spell. Turning a
face-down creature face up is a special action (CR 116.2b) that the player
may take any time they have priority (CR 702.37e for morph), and a creature
that turns face up in response can change what the spell does: it becomes a
bigger blocker, gains an ability, or triggers. Foretelling, suspending,
plotting and unlocking a door put nothing between the spell and its
targets (plot and unlock are sorcery-timed, so they never meet a stack at
all).

**Owner decision (2026-10-30).** Split the special-action stop. "Turn a
face-down creature up" stops by default; foretell, suspend, plot and unlock
don't. A settings migration carries existing players over.

### What changed

- **Two classes.** `classifyMove` reads a `special_action` move's
  `params.kind`, which the enumerator has always sent
  (`legal/special_actions.go`):

  | Move | Class |
  |---|---|
  | `special_action`, in the viewer's sorcery window | play |
  | `special_action` with `kind: "turn_face_up"` | faceUp |
  | any other `special_action` | special |

  `special` covers foretell, suspend, plot and unlock, and also the kinds
  the issue did not name: CR 116.2d's ignore (Damping Engine, offered at
  every priority while the effect bears on you, so it would stop you on
  every spell), the Wish right's outside-the-game naming, and a kind this
  client does not know yet. Plot, unlock, companion and the planar die are
  sorcery-timed (the engine's timing table in `game/special_action.go`), so
  they only ever meet the first row, and the split changes nothing for
  them.
- **A special action in your own main phase with an empty stack is a play**,
  as a cast or activation there already is. Before, it was `special`
  everywhere, and the category being on made it count on a ticked main
  phase. With the category off by default, a hand whose only move is a
  foretell or a plot would otherwise skip a ticked main phase. Elsewhere on
  your own turn (a ticked upkeep, say) a foretell counts only with the
  setting on.
- **Two "What counts as a response" settings** replace
  `respondSpecialActions`: `gameplay.respondTurnFaceUp`, **Turning a
  face-down creature face up** (`L.respondTurnFaceUpToggle`), on by default,
  and `gameplay.respondOtherSpecialActions`, **Other special actions
  (foretell, suspend, plot, unlock)** (`L.respondOtherSpecialActionsToggle`),
  off by default. `ResponseCategories` gains `faceUp`, and `special` now
  means the other half.
- **The MCP seat's smart pass** (`mcpseat/smart.go`) mirrors the default: a
  special action is a response only when its `kind` is `turn_face_up`.

The precedence list is unchanged. Careful stops at every opponent item
anyway, Manual holds everywhere, and Skip to my turn passes everything.

### No missed window

Priority is given as before (CR 117.3d), and every special action is still
offered. A foretell or a suspend in response to a particular spell has, in
that window, the stack hold's **wait** button, the hold key `h`, a phase pin
or the pass chip's Undo; for every spell, the setting. Turning a creature
face up, the one special action that answers, stops you exactly as it did.

### The settings migration (schema v32)

A stored blob is materialised, so a `respondSpecialActions: true` from the
default cannot be told from a chosen one. For a blob from before v32:

- `respondTurnFaceUp` copies `respondSpecialActions` (on when it was not
  stored), so nobody's face-up stop changes.
- `respondOtherSpecialActions` is off when `respondSpecialActions` was off.
  When it was on, the rest of the list decides, as v22 did: a "What counts
  as a response" list that is not the v31 default (counterspells, instants
  or targeted abilities off, or value abilities or value instants on) is a
  list the player looked at and left special actions on in, so every
  special action keeps stopping them. Everyone still on the default moves to
  the new default, off.

`respondSpecialActions` is deleted, because the shallow merge keeps unknown
keys. An account copy from a v31 client goes through the same migrate
(`applySyncedCopy`). From v32 on, the stored values stand, and a non-boolean
falls back to the default. An older client that reads a v32 account copy
fills `respondSpecialActions` from its own default (on), so it stops for
every special action, as it always did.

### Costs

- A foretell or suspend cast in response for its own sake (to hide a card
  from a discard spell) no longer stops you by default. Tick the setting, or
  use wait, hold or a pin.
- The Damping Engine ignore is in the "other" half. Sacrificing a permanent
  to it in response to removal (to deny an exile) is possible and now needs
  the setting, wait or a pin.
- A kind this client does not know is put in the "other" half too, against
  §3's false-positive lean: every special action so far but turning face up
  answers nothing, and the server names the kind on every move, so a new
  one that answers gets its own class when it lands.

## Amendment of 2026-10-30 (#4734): a held answer stops you only when it can answer now

**Status:** Accepted · 2026-10-31 · Sprint S75 — Agents at the table: a
current seat, quieter turns, sharper bots. Proposed 2026-10-30. Issue:
[#4734](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4734). Related:
#3603 and #4186 (the MCP seat's `pass_until: smart`), #3555 and #2877 above.
No code changes with it. The owner's decision of 2026-10-30 is recorded
below. On 2026-10-31 the owner accepted the amendment and answered all five
[questions](#questions-for-the-owner-4734-answered-2026-10-31), each with the
recommended option (a); the answers are under
[Owner decisions](#owner-decisions-2026-10-31). The text marks what each
answer settled as "(Q1)" to "(Q5)". The changes land in the PRs under
[Slices](#slices).

The owner's standing goal for auto-pass: no pointless pass clicks, no missed
response windows, and a countdown that is visible and stoppable.

### Why

An MCP seat (Claude, Opus) played table `3376a15c` on cmd.labxp.io on
2026-10-30 with `pass_until: "smart"` throughout. It played the mono-white
"Strength in Numbers" (Adeline). Of the first 43 decisions it was stopped
at (to turn 15), 23 offered nothing but moves it held all game: Flawless Maneuver,
free once Adeline was out; Ranger-Captain of Eos's "Sacrifice this creature:
Your opponents can't cast noncreature spells this turn"; mana; pass. Fifteen
of the 23 were opponent windows: four declare-attackers steps with a trigger
on the stack, three precombat main phases with something on the stack, three
empty end steps, two empty declare-attackers steps, two empty
declare-blockers steps and one end step with something on the stack. The
other eight were the seat's own main phases, which stop by design.

Both moves are a response at every window under the rules above, in the
seat and in the browser alike (checked in `classifyMove` and
`mcpseat/smart.go`, not only in the docs):

- **Flawless Maneuver** declares nothing (`flawless_maneuver.go`), so its
  cast is an `instant` everywhere. #2877 narrowed only a cast declared
  exactly `value`.
- **Ranger-Captain's row** declares `restrict`. #3555 left `restrict` out of
  its threat gate, so the row sets `interacts` on every opponent item and
  counts as an `ability` in every key window.

### Owner decision (2026-10-30)

Option 1 of the issue. Smart auto-pass stops for a response held all game
only when it can answer what is happening, matched through
[ADR 0142](0142-declared-answers-on-catalog-abilities.md)'s declared
answers:

- **protect or survive:** a stack item or a combat threatens something of
  yours, targeted or not;
- **restrict:** at the start of an opponent's turn, or while an opponent's
  spell is on the stack;
- **counter:** an opponent's item is on the stack.

A move with no declared answer still stops, so no response window is
missed. The browser and the MCP seat share the rule, and the countdown and
its stop are unchanged. Not chosen: option 2 (the player marks a held card
"don't stop for this") and option 3 (change sacrifice outlets only).

### The rule

A move's declared answers are ADR 0142's: an activated row's
`Purpose.Answers`, a mana ability's `Answers`, and for a cast the card's,
its chosen modes' or its alternative cost's (`castAnswersOf`). For every
move that declares something other than `value` alone, the server says
whether any one of its answers matches the window the seat is in. A move
that declares several kinds matches when one of them does, the way a modal
card declares the union (ADR 0142 sweep ruling 4).

| Kind | Matches when | From |
|---|---|---|
| `protect`, `survive` | an opponent's item on the stack threatens you or yours, or a combat involves you (both below) | owner decision |
| `restrict` | it is an opponent's upkeep, or an opponent's spell is on the stack. A move whose only answer is a cast ban (`Purpose.CastBan`): an opponent's upkeep, or a spell on the stack that the active opponent controls, on their own turn (the amendment of 2026-12-29, #10011) | owner decision; #10011 (b) |
| a counter (`targets_stack`) | an opponent's item is on the stack | owner decision; already true, unchanged |
| `pump`, `prevent`, `sac_outlet` | as `protect` and `survive` | Q1 |
| `combat_grant`, `animate`, `makes_blocker` | a combat involves you (the table below); never beginning of combat | Q1; the owner decision of 2026-10-31 |
| `remove` | today's windows: an opponent's item on the stack, a declared attack, an opponent's end step. A move whose only answer is `remove` is false under an opponent's ability that does nothing to you (the amendment of 2026-12-29, #10010), also above an opponent's spell (#10092), and so is a move that declares `remove` with kinds none of which matches there (#10094); one aimed at a permanent such an ability equips or protects is true (#10095) | Q1; #10010 (b); #10092 (b); #10094 (b); #10095 |
| `graveyard` (a new kind) | an opponent's spell is on the stack, or an opponent's item targets a card in a graveyard | Q5 |
| `value` | unchanged: #2877 | — |

In the viewer's own main phase with an empty stack every cast and
activation is a play (`classifyMove`'s sorcery window), whatever it matches.
That is unchanged, so the seat's own main phases still stop.

**A threat on the stack.** The saving kinds are `protect`, `survive`, `pump`,
`prevent` and `sac_outlet`: each keeps or trades away something of yours.
An item on the stack that an opponent controls threatens you when:

- it targets a permanent you control: removal, a steal, an Aura, a fight,
  damage. This counts for every saving kind. Without the effect the server
  cannot tell a Murder from a Control Magic, so it does not try;
- it targets you (burn, a targeted edict, a "target player" effect). This
  counts for `protect`, `prevent` and `sac_outlet`. `survive` and `pump`
  cannot answer it (Q4);
- it targets a spell or ability you control (a counterspell). This counts
  for `protect` ("can't be countered") only (Q4);
- it is an instant or sorcery spell with no target (CR 115.10: a spell
  affects what it does not target). That holds unless its declaration says
  it cannot reach you: it is declared exactly `value`, or it declares a
  `Sweep` whose class holds nothing you control (`sweepReaches`). An
  undeclared untargeted spell threatens, as under #3555;
- it is an activated or triggered ability whose catalog row declares a sweep
  that reaches you, or an edict (`abilityReaches`, #3825 and #3882,
  unchanged).

A permanent spell with no target does not threaten. Its enters trigger is an
item of its own, put on the stack the next time a player would receive
priority (CR 603.3), and judged then. Your own items never threaten you.

**A combat that involves you.** "You or yours is attacked" means a creature
attacks you, a planeswalker you control or a battle you protect (CR 506.3,
310.9). Commander tables use CR 802.2, where every opponent of the attacking
player is a defending player for the whole combat, so the rule asks whether
you are attacked, not whether you are a defending player. The steps:

| Kind | Declare attackers step (after the declaration, CR 508.2) | Declare blockers step (CR 509.2) and a first-strike damage step (CR 510.4) |
|---|---|---|
| `protect`, `survive`, `sac_outlet` | you or yours is attacked, or you attacked | a creature you control is blocking or blocked (CR 509.1h); for `protect`, also an unblocked creature attacking you or yours (Q4) |
| `pump` | the same | a creature you control is blocking or attacking, blocked or not |
| `prevent` | the same | a creature you control is in combat, or an unblocked creature attacks you or yours |
| `combat_grant` (Q1) | the same | a creature you control is in combat |
| `animate`, `makes_blocker` (Q1) | you or yours is attacked (today's `isDefending`) | never: blockers are already declared (CR 509.1) |

Beginning of combat matches no kind from the combat itself, because nothing
is attacking yet. As first written, `animate` and `combat_grant` matched it
on your own turn, as the last moment to crew or animate an attacker, or to
give one a keyword before attacks (CR 507.2). The owner's decision of
2026-10-31 (below) took that out: a manland, a Crew row or a keyword grant
would otherwise stop you there every turn, with the step unticked. An
opponent's item on the stack still matches there, as in any step. The
regular combat damage step and end of combat match nothing: the damage is
dealt and state-based actions are checked before anyone gets priority
(CR 117.5, 704.5g). Under Q4 (b) the
saving kinds' rows become one: in any of the three steps, you or yours is
attacked, or a creature you control is attacking or blocking.

**The start of an opponent's turn** is their upkeep step. No player gets
priority in the untap step (CR 502.4), and the upkeep is the first step in
which anyone does (CR 503.1, 117.3a). A restriction made then lasts through
the main phases where they cast at sorcery speed (CR 117.1a, 611.2a). It
matches throughout their upkeep, with an upkeep trigger on the stack or
without one.

**An opponent could cast** at every window: an opponent may cast an instant
whenever they hold priority (CR 117.1a). So a restriction is not a question
of whether they can. A "can't" beats a "can" (CR 101.2) from the moment it
resolves, and it does nothing to what is already on the stack. It matters
most at the decision's two moments:

- before an opponent's turn reaches its main phases;
- while one of their spells is on the stack. They get priority again after
  it (CR 117.3b, 117.3c), to protect it or to fight over it.

"An opponent's spell" is any spell on the stack an opponent controls, a copy
included (CR 707.10). An opponent's ability on the stack does not match
`restrict`. That is the owner's line. Graveyard exile, which does answer a
reanimation trigger, is now a kind of its own, `graveyard` (Q5).

**Counters.** `targets_stack` is read from the announcement; it is not a
declared kind. The enumerator offers such a move only when a legal target is
on the stack (CR 601.2c). Smart auto-pass asks about it only with an
opponent's item there, since a stack that is all your own is #323's. The
decision's rule is what already happens, so nothing changes for counters.

**What keeps today's class.** These moves carry no verdict and are classed
exactly as today, so they stop in the same windows (decision 3, ADR 0142
owner answer 3):

- a cast that declares nothing: 1,133 of the catalog's 1,144 instant-speed
  cards (below), Flawless Maneuver among them;
- a row carried on a card instance, and a sorcery-speed row;
- a targeted activated row that declares nothing. From slice 7 such a row
  may declare, but need not (Q2). Since #10093 (the owner's option (b),
  2026-12-29) the catalog's are swept, and a new one must declare
  ([ADR 0142's amendment of 2026-12-29](0142-declared-answers-on-catalog-abilities.md#amendment-2026-12-29--targeted-rows-must-declare-10093--accepted));
- a move that declares `remove` (Q1);
- a move whose only declared answer is `value`. #2877's `value_only` covers
  it.

**Owner answer 4 is a match.** A "Sacrifice this creature: …" move matches
while its creature is a target of an opponent's item, or is attacking or
blocking, whatever the row declares (ADR 0142 owner answer 4; since #7300 an
attacker only once it is blocked). So
Ranger-Captain still stops you when it is the one being removed.

### The rules basis

The numbers here were checked against `MagicCompRules 20260925.txt`, the
edition AGENTS.md §6 pins.

- **Auto-pass removes no window.** It is a shortcut (CR 732.1) that passes
  priority for the player (CR 117.3d). The server still gives priority at the
  start of every step that has it, after every item resolves, and after every
  cast or activation (CR 117.3a to 117.3c). A step ends only when everyone
  passes with the stack empty (CR 500.2), and every item resolves only after
  everyone passes (CR 117.4). This rule changes only when the client or the
  seat passes on the player's behalf, never what the player may do.
- **Each new item is a new window.** After an item resolves, or a trigger is
  put on the stack (CR 117.5, 603.3), the question is asked again. So an
  opponent's creature spell that passes is followed by its enters trigger,
  judged on its own.
- **What each kind answers** is the CR's: protection and hexproof stop
  targeting (CR 702.16b, 702.11b), indestructible stops destruction and
  lethal damage but nothing else (CR 702.12b), and an illegal target makes an
  item do nothing to it (CR 608.2b).
- **The turn and combat steps** are the 500 series: the untap step, the
  upkeep, combat's five steps and the extra first-strike damage step
  (CR 502.4, 503.1, 506.1, 508.2, 509.2, 510.4), cited where each is used
  above.

### Which window owns the stop

| What matches | The window | Precedence |
|---|---|---|
| a threat on the stack; `restrict` on an opponent's spell; a counter | an opponent's item on the stack (`stackOpp`) | rule 6: a response → hold. Careful holds there anyway |
| `restrict` in an opponent's upkeep with a trigger on the stack | `stackOpp` | rule 6 |
| `restrict` in an opponent's upkeep, stack empty | no key window today | rule 7's new clause |
| a combat that involves you, in declare attackers or declare blockers | the combat key window | rule 7, as today |
| a combat that involves you, in the first-strike damage step | no key window today | rule 7's new clause |
| anything in your own main phase, stack empty | your sorcery window | rule 8 (a play), unchanged |
| a ticked step | that step | rule 8: `hasPlay` counts a matched answer, not an unmatched one |

**What changes in rules 6 to 8.** `hasResponse` and `hasPlay` read the
verdict first:

- an unmatched move is neither a response nor a play, outside the viewer's
  sorcery window;
- a matched move is a response in any window: a cast is an `instant`, and an
  activation or a mana move is an `ability`. It still needs that "What counts
  as a response" category to be on;
- a move with no verdict is classed as today.

Rule 7 gains one clause after its combat and end-step test: with the stack
empty, in any other window, a matched move in an enabled category → hold.
Its bluffs keep rule 7's combat and end-step windows, and nothing bluffs at
the new clause's windows. The precedence order does not change. The browser
slice adds the clause to ADR 0143 §2.5's list and to the `autopassDecision.ts`
header.

**The countdown.** When nothing matches an opponent's item, the verdict is
pass, and the ADR 0119 §2 stack hold counts down at the table's pace, with
its **wait** button and the `h` key, as today. An empty-stack window that
nothing matches passes at once, as a quiet step does today. The dock's chip
then says "Passed for you: nothing you hold answers this", with its Undo
(`passReason.ts`, a new gate `heldUnmatchedAnswer` that the decision never
reads, like #2877's `heldValueInstant`).

### One rule for the browser and the seat (Q3)

The match is computed once, by the server, for the seat whose moves are
being enumerated. It lives in `server/internal/legal`, in a new
`answer_window.go` beside `interacts.go` and `cast_answers.go`, and it ships
on each move:

- **`answers_now`** on the legal move (`Move.AnswersNow *bool`, omitted when
  nil): `true` when a declared answer matches now, `false` when none does,
  absent when the move keeps today's class (the list above). It is additive.
  It joins the wire cap's key (`capLegalMoves`), and goes into
  `docs/protocol.md` and `protocol.ts`.
- **The old flags stay as they are.** `interacts`, `combat_interacts` and
  `combat_defender_only` are still set as today, so a reader that does not
  know `answers_now` behaves as before: an older seat binary, or the bot's
  Layer A (`aiseat/rules/value_only.go`). A reader that knows the new field
  reads it first and ignores those three on that move.
- **Both readers.** The browser reads it in `classifyMove`. The seat reads
  it in `moveIsResponse`, and adds rule 7's new clause to
  `smartPassApplies`. Neither one works out a threat, a combat or a window
  from the view.

The server computes it for three reasons:

1. The threat reads what the view does not carry in full: the catalog row
   behind an opponent's stack item (`StackItem.AbilityPurpose`), each
   announcement's targets and costs, and who controls each target.
2. #3555 Q3 and #2877 already put this kind of gate on the server, so the
   client, the bot and the seat get one answer.
3. A second copy of the rule is the drift that #3603 and #4186 had to chase.

The rest of smart auto-pass stays where it is. The windows and the
precedence are in `autopassDecision.ts`, and the seat's port of them at the
default settings is in `smart.go`. An agreement fixture keeps those two
from drifting, as `timing_agreement.json` does for cast timing
(`internal/legal/agreement_test.go`):

- a Go test in `internal/legal` builds real games and writes their frames,
  each with its legal moves and a verdict declared by hand, to
  `server/internal/legal/testdata/smart_pass_agreement.json`. It lives there
  because `mcpseat` may not import `internal/game` (its `imports_test.go`);
- `smart_test.go` asserts the seat's verdict on each frame;
- `client/src/lib/smartPassAgreement.test.ts` asserts `autopassDecision`'s
  verdict at the default settings.

Either side drifting fails a test, and neither is the other's oracle.

### Coverage of declared answers, and a wrong one

Measured on 2026-10-30 at `develop` 24a00c8da. The spells were counted on
the 2026-10-14 Scryfall dump.

| Slot | Declared | Measured by |
|---|---|---|
| untargeted instant-speed activated rows, and mana abilities with a sacrifice cost (ADR 0142 §4's scope) | 1,135 of 1,135 | `TestEveryAnswersRowDeclares`, which fails CI on an undeclared row |
| targeted instant-speed activated rows | 0 of 638; ADR 0142 §1 refuses it until slice 7 | nothing: declaring one stays optional, with no ratchet (Q2) |
| instant-speed spells (instants and flash cards) | 11 of 1,144: nine `value`, plus Altar's Reap and Deadly Dispute (`sac_outlet`) | `go test ./internal/decks/ -run RealDumpSpellAnswers -v`, with `CMDCTRL_SCRYFALL_DUMP` |

By kind, the 1,135 rows declare `value` 520, `pump` 214, `makes_blocker` 79,
`animate` 78, `sac_outlet` 75, `survive` 60, `prevent` 56, `combat_grant`
54, `remove` 33, `restrict` 25 and `protect` 9. A row can declare more than
one.

**The gap is on spells.** Until they declare, 1,133 instant-speed cards are
classed as today. Flawless Maneuver is one of them, so the rule alone does
not quiet it. On activated rows the rule applies at once, Ranger-Captain's
included. The curated decks hold 56 undeclared instant-speed cards: Flawless
Maneuver, Teferi's Protection, Akroma's Will, Boros Charm, and the removal
and counters around them. Slice 5 declares those first. Until a card
declares, the fallback costs a click, never a window.

**A wrong declaration now costs more.** Before this, a spell's declaration
changed nothing unless it was `value`. Now a declaration that is too narrow
can pass a window the card could answer. Too broad is a pointless stop, as
before. These limit the damage:

- the union rule: a modal or mixed card declares every answer any mode can
  give (sweep ruling 4);
- the registration guard's cost rule: a cost that gives up a creature must
  declare `sac_outlet`, `protect` or `survive`, and `castValueOnly` reads a
  cast's sacrificed creatures from the announcement itself;
- owner answer 4's state read, above;
- the countdown with **wait**, the hold key, a pin, Careful, and the chip's
  Undo. The chip names the reason, so a bug report shows the miss;
- a fix is one line on one card, with a test.

A sweep PR that declares a spell anything but `value` lists each card and
its kind under "Verdicts changed", and merges on green, as ADR 0142 Q6 has
it. The build slice makes the listing count each kind, and every sweep PR
quotes the counts before and after. A CI ratchet for spells waits for the
type line in the checked-in oracle fixture, as ADR 0142's #2877 amendment
says.

### Measured: the #4734 game, replayed

The seat session's transcript holds the board text of every decision. The
replay ran each opponent window that offered only those standing moves
through the rule, with Flawless Maneuver declared `survive` (slice 5). It
reads the board text rather than re-running the engine, so it is
approximate. Repeated frames of one window count once.

| | Opponent windows today | Stop under Q4 (a) | Stop under Q4 (b) |
|---|---:|---:|---:|
| the issue's 15, to turn 15 | 15 | 4 | 5 |
| the whole session, to turn 31 | 68 | 18 | 23 |

What still stops, under (a):

- **Flawless Maneuver**, six times: four in the declare-attackers steps of
  two attacks on the seat, and two while Smaug the Magnificent's trigger was
  aimed at Mother of Runes. The issue named that last stop as the useful one.
- **Ranger-Captain**, twelve times, each with an opponent's spell on the
  stack: Boromir, Wolfbriar Elemental, Tireless Tracker, Smaug the
  Impenetrable, Generous Gift, Eternal Witness, Ghalta and others.

(b) adds two Palantír of Orthanc triggers that target the seat, and three
combat steps where an unblocked flyer or double striker hit the seat with
no block declared.

The rule also adds a stop the seat never had: each opponent's upkeep while
Ranger-Captain is on the battlefield. That was 11 upkeeps in this game, one
of them by turn 15. So in total, 68 stops become 29 under (a) and 34 under
(b). Ranger-Captain alone still stops about twice per opponent turn, which is
the decided rule for `restrict`. Every one of those stops is a window where a
restriction changes what that opponent may do for the rest of the turn.

### Calls made here

Accepted with the amendment on 2026-10-31. Any of them can still be
revisited in a slice's review.

1. **No history.** The rule reads a move's declared answers and the window.
   It does not track how long a card has been held, so a card drawn this turn
   and one held since turn 3 are treated alike.
2. **An opponent's upkeep, not their draw step.** One stop per opponent turn
   is enough to restrict before their main phases.
3. **An untargeted spell that declares it cannot reach you is no threat:**
   one declared exactly `value`, or a declared sweep whose class holds
   nothing of yours. An undeclared one still threatens, as #3555 has it.
4. **Counters are unchanged** (above).
5. **Smart and Careful alike.** In an empty-stack window the match applies in
   both modes, since rule 7 runs in both (ADR 0143 §2.2). Careful still holds
   every opponent item (rule 6), Manual holds everywhere, and Skip to my turn
   passes everything.
6. **Ticked steps read the match.** With "only stop when I can do something"
   on, an unmatched answer does not hold a ticked step. To stop there every
   time, turn that setting off or pin the step.
7. **No new setting.** Careful, **wait**, the hold key, pins and the chip's
   Undo are the ways to stop anyway. The seat keeps `pass_until: none` and
   `my_turn_or_stack`.
8. **`value` is unchanged.** #2877's windows stand: a value instant still
   stops you in combat and at an opponent's end step.
9. **The old move flags keep their meaning**, so the change is additive on
   the wire. Nothing new is captured, so there is no snapshot change, and
   `answers_now` holds no closure, so `closure_fields.txt` does not change.

### Costs

- `restrict` still stops often: on every opponent spell, and now also at
  every opponent's upkeep. That is three upkeep stops a round at a full
  table. The turn-off-protection rows (Detection Tower, Arcane Lighthouse,
  Shadowspear, the Glittering pair) are used before a targeted play of your
  own, so their stops at an opponent's upkeep and spells are pointless ones,
  never a missed window.
- A `protect` or `survive` answer no longer stops for a combat between other
  players, or at an empty end step. Casting one there for its own sake is
  rare. Pin the step to do it.
- Spells gain nothing until they declare (above).
- At the Fast table pace the stack hold is 0 s (ADR 0143 §2.6), so an
  unmatched opponent item passes at once. Undo and Careful remain.
- `remove` keeps today's windows (Q1), so Pestilence with {B} open still
  stops you on every opponent item.
- A manland, a Crew row or a keyword grant no longer stops you at your own
  beginning of combat (owner decision of 2026-10-31). To animate or crew in
  that step, tick it in the grid; the main phase before it is a stop anyway.

### Tests that prove it

**Server** (`internal/legal`, slice 2). Real games, as `threat_gate_test.go`
builds them:

- `TestAnswersNowByKind`, one table of kind against window:
  - an opponent's Murder on your creature, and on another player's;
  - a declared creature sweep, with and without a creature of yours;
  - an opponent's declared-`value` sorcery, and an undeclared one;
  - an opponent's creature spell, Fleshbag Marauder's edict and Pestilence's
    sweep;
  - your own item;
  - an attack on you, on your planeswalker, on a battle you protect, and on
    another player;
  - your blocker, and your attacker blocked and unblocked;
  - beginning of combat on your turn (no match: see
    `TestAnswersNowOwnBeginningOfCombat`), the first-strike damage step and
    the regular one;
  - an opponent's upkeep, empty and with a trigger, their draw step and their
    end step;
  - an opponent's spell against an opponent's ability, for `restrict`.
- `TestAnswersNowAbsentKeepsTodaysClass`: an undeclared cast, a run-time
  row, a targeted row, a `remove` row and a `value` cast carry no verdict.
  Over the catalog's in-scope rows, their `interacts`, `combat_interacts`
  and `value_only` stay identical before and after.
- `TestAnswersNowSelfSacrifice`: Ranger-Captain matches at any step while an
  opponent's Swords to Plowshares targets it.
- `TestAnswersNowUnion`: a row declaring `survive` and `restrict` matches in
  either one's window.
- **The #4734 regression**, `TestHeldAnswersTable3376a15c`. It rebuilds the
  game's standing board: Adeline on the battlefield; Flawless Maneuver in
  hand with its free cost; Ranger-Captain of Eos and Mother of Runes on the
  battlefield; Plains, Mind Stone and Arcane Signet. It walks the window
  shapes the transcript holds:
  - an opponent's creature spell (Smaug the Magnificent, Ghalta);
  - Smaug's trigger aimed at another player during an attack on the seat;
  - Goreclaw's untargeted trigger during an attack on another player;
  - Smaug's trigger aimed at Mother of Runes;
  - Palantír of Orthanc's trigger aimed at the seat;
  - Generous Gift on another player's Ghalta;
  - an empty opponent end step;
  - empty declare-attackers and declare-blockers steps, in an attack on
    another player and in one on the seat;
  - an opponent's upkeep;
  - the seat's own main phase.

  Each case asserts both moves' `answers_now`. Its frames join the agreement
  fixture, so slices 3 and 4 assert the browser's and the seat's verdicts on
  them too. Back-out: with the readers removed, every opponent window stops,
  as it did on 2026-10-30.

**Browser** (slice 3):

- `responseWindow.test.ts`: true, false and absent, for each class and
  window. The categories still filter, and the sorcery window is still a
  play.
- `autopassDecision.test.ts`: rule 7's new clause at an opponent's upkeep
  and in the first-strike damage step, with no bluff there. Careful, Manual,
  Skip to my turn and the stack hold's pass are unchanged.
- `passReason.test.ts`: the new reason.
- `smartPassAgreement.test.ts`: the shared fixture.
- A branch E2E, because this changes when a player is stopped.

**Seat** (slice 4): new `smart_test.go` cases and the shared fixture.

**Measured** (slice 8): the arena replay, as #3555 ran it. Eight seeded
four-seat games on the curated decks, every priority window through
`autopassDecision` at the default settings, before and after. It reports
stops by window and how many of them the bot acted on. Acceptance: no stop
the change removes is one the bot acted on.

### Slices

| # | Slice | What | Model | Needs |
|---|---|---|---|---|
| 1 | This amendment | docs | — | — |
| 2 | **The server's match** | `answer_window.go`: `answers_now` on casts, activations and mana moves; a combat that involves you; an opponent's upkeep; an opponent's spell; the stack threat as narrowed above; owner answer 4. `Move.AnswersNow`, the cap key, `docs/protocol.md`, `protocol.ts`. The per-kind counts in the spell listing. The server tests, the #4734 regression and the agreement fixture's writer. No reader yet, so no player sees a change | Opus (tier 3) | 1 |
| 3 | **The browser** | `classifyMove` and `hasPlay` read the verdict; rule 7's new clause; the pass reason; one sentence of help under "What counts as a response"; ADR 0143 §2.5 and the `autopassDecision.ts` header; the agreement test. Branch E2E | Sonnet (tier 2) | 2 |
| 4 | **The seat** | `moveIsResponse` and `smartPassApplies`; the agreement fixture read in `smart_test.go`; `docs/mcp-seat.md` and a pointer in ADR 0122 | Sonnet (tier 2) | 2 |
| 5 | **Declarations, first batch** | Flawless Maneuver and the curated decks' other 55 undeclared instant-speed cards, each from its effect with ADR 0142's table and rulings, quoting the listing's counts before and after. Inert until slice 2, so it can land first | Sonnet (tier 1) | — |
| 6 | **The spell sweep** | ADR 0142's #2877 sweep of the remaining ~1,077 instant-speed cards, in batches of about 80, protective kinds first | Sonnet (tier 1), about 14 PRs | 5 |
| 7 | **Targeted rows declare** (Q2 (a), planned) | the guard accepts `Answers` on a targeted activated row without requiring it; declare the protective ones first (Mother of Runes, Arwen, Liliana the Faultless, Plaza of Heroes, Skrelv, Zack Fair), then targeted pumps and prevents | Opus for the guard, Sonnet for the batches | 2 |
| 8 | **Measured** | the arena replay above; optionally, the bot's Layer A reads `answers_now` behind a `Config` switch, measured by ADR 0052's report | Opus (tier 3) | 3, 5 |
| 9 | **`graveyard` splits from `restrict`** (Q5 (a), planned) | a new kind after `restrict` on the wire, as `survive` split from `protect`: the guard, the boardtext label, and the retag of the eight graveyard-exile rows (Soul-Guide Lantern, Scavenger Grounds, Silent Gravestone, Stonespeaker Crystal, and `ExileFromASingleGraveyardAbility`'s Famished Ghoul, Rag Dealer, Unlicensed Hearse and Carrion Beetles) | Sonnet (tier 2) | 2 |

All nine slices are planned: Q2 (a) and Q5 (a) bring in slices 7 and 9.
Slices 3 and 4 can run in parallel, and so can 5, 7 and 9. A player sees
the change only with slice 3; the seat, with slice 4. Ranger-Captain is
quiet from slice 3, and Flawless Maneuver from slices 3 and 5.

Slice 7's guard and its six protective rows are
[ADR 0142's amendment of 2026-11-05](0142-declared-answers-on-catalog-abilities.md#amendment-2026-11-05--a-targeted-row-may-declare-4734-q2--accepted).
Mother of Runes, untapped, now stops you for an opponent's item that
threatens you or yours, and not at an empty opponent end step. The
second batch, 165 targeted regenerate, shield, pump and prevent rows
(Maze of Ith, Kor Haven, Selfless Savior, Timberwatch Elf, Kessig Wolf
Run among them) is in that amendment's "Second batch" paragraph. The
rest of the targeted rows declare nothing and stop as before: removal,
tappers, steals and the like, which `remove` would leave without a verdict
anyway.

Slice 6's first batch declares 95 protective instants, the kinds the sweep
takes first: fogs and damage shields (`prevent`), hexproof and protection
(`protect`), indestructible, regeneration and phasing out (`survive`), each
with the pump, combat keyword or tokens it also gives. Heroic Intervention,
Blossoming Defense, Snakeskin Veil and Veil of Summer are among them. A
modal, kicked or alternative-cost card waits for a later batch, and so does
one that also deals damage, destroys or exiles, since its `remove` keeps
today's windows. Fog stays undeclared, as the undeclared cast that
`internal/legal`'s tests pin. The listing went from 423 declared and 2,085
undeclared instant-speed cards to 518 and 1,990 (the
2026-11-20 dump). The remaining batches are `tier:1-mechanical`.

Slice 6's second batch declares 195 pump and combat-trick instants whose
printed text is nothing but +N/+N (or +X/+X, or a +1/+1 counter) on a
target or on creatures you control, a combat keyword, "untap it", or
indestructible or hexproof, plus riders that answer nothing (draw, scry,
life, a Clue, Food or Treasure): Giant Growth, Inspired Charge, Mighty Leap,
Make a Stand, Tyvar's Stand among them. Each declares the union of what it
gives (sweep ruling 4): `pump`, `combat_grant` for a keyword or an untap
(sweep ruling 14), `survive` for indestructible and `protect` for hexproof.
Left for later batches: a pump with a condition, a mode or a kicker, one
that also shrinks, fights or deals damage, and a targeted trade that can
kill an opponent's creature (Lash of Malice, Spatial Contortion), as in
slice 7. `TestPumpInstantsDeclare` pins every card. Measured on the
2026-12-01 oracle dump, whose catalog has grown since the first batch: 1,115
declared and 3,153 undeclared instant-speed cards (2,564 instants, 589 flash
cards) before, 1,310 and 2,958 (2,369 and 589) after. By kind, `pump` went
from 103 to 275, `combat_grant` from 46 to 156, `survive` from 55 to 70 and
`protect` from 58 to 62. The bot reads a cast's declaration only when it is
`value` (the value-only rule), so its play is unchanged.

Slice 6's third to twelfth batches (2026-12-08) declare 757 more
instant-speed cards, each batch with its own test in
`internal/cards/effects/tests/a/answers_spells_*_test.go`. A card joins
a batch only if every sentence of its printed text is a clause the
batch reads; the rest wait. Counterspells (94), destroy and exile (68),
damage, fights and bites (136), and bounce, tuck, shrink, edict and
"destroy all" sweeps (100) declare `remove`, on the curated decks'
precedent; a removal spell that populates adds `makes_blocker`, and
Dramatic Rescue, printed to save your own creature, adds `survive`. 84
modal charms and commands declare the union of their modes on the card
(sweep ruling 4), so the card speaks for every mode. 71 instants that
only draw, loot, scry, surveil, mill, tutor, regrow your own cards, fetch
a basic land, add mana or gain life declare `value`. 85 creatures with
flash declare `makes_blocker` (sweep ruling 7), with `remove` for the
three that remove something as they enter. 38 tappers, fogs and
graveyard-hate instants declare `restrict`, `prevent` or `graveyard`
(Fog itself stays undeclared). 47 token makers, blinks and mixed spells
declare their union: a blink of your own creature is `survive`, amass is
`pump|makes_blocker` (sweep ruling 15), and proliferate is `pump`. 34
counted pumps, attacker- or blocker-only pumps and untaps declare `pump`
and `combat_grant`. Measured on the 2026-12-08 oracle dump: 1,408
declared and 3,180 undeclared instant-speed cards (2,550 instants, 630
flash cards) before, 2,165 and 2,423 (1,878 and 545) after. By kind,
`remove` went from 781 to 1,260, `value` from 115 to 190,
`makes_blocker` from 36 to 167, `pump` from 281 to 346, `combat_grant`
from 164 to 188, `restrict` from 12 to 48, `graveyard` from 1 to 17,
`survive` from 74 to 86 and `prevent` from 83 to 91. Only the 71 `value`
casts reach the bot, through the value-only rule; every other
declaration leaves its play unchanged.

The thirteenth to twenty-second batches (#4734, 2026-12-09) took the
conditional and mixed cards that the keyword tagger could not settle
alone, using a guess for each card and then a review of each card. 73
counterspells with a condition or a rider declare `remove`. 190 damage
instants and 196 conditional removal instants declare `remove`, plus
the kind of their rider. 190 and 106 mixed instants declare the union
of their clauses (sweep ruling 4). 260 conditional pumps and combat
tricks declare `pump` or `combat_grant`, with tap-or-untap spells as
`restrict|combat_grant` (ruling 14). 141 defensive and tempo instants
declare `restrict`, `prevent`, `protect`, `survive`, `graveyard` or
`sac_outlet`; Fog stays undeclared. 297 flash creatures declare
`makes_blocker` plus their enter trigger's kind (ruling 7), and those
that enter tapped declare `value`. 182 flash auras, equipment and
enchantments declare what entering at instant speed gives. Names whose
oracle text the sweep could not read are left for a later batch.
Measured on the same dump: 2,169 declared and 2,427 undeclared (1,882
instants, 545 flash cards) before, 3,804 and 792 (726 and 66) after.
By kind, `remove` went from 1,263 to 2,022, `pump` from 346 to 807,
`makes_blocker` from 167 to 559, `combat_grant` from 188 to 414,
`survive` from 86 to 230, `restrict` from 48 to 163, `protect` from
71 to 150, `prevent` from 91 to 155, `graveyard` from 17 to 57,
`sac_outlet` from 5 to 54, `animate` from 6 to 12 and `value` from 191
to 224. The 33 new `value`-only casts are the only ones whose bot play
changes.

The last batches (#4734, 2026-12-11) declared the 792 cards left, the
ones whose oracle text the keyword sweep could not read: Adventures,
prepared creatures, Omens, split and aftermath cards, cards built by a
shared helper, and cards whose rules the earlier batches had no clause
for. A split card or an Adventure declares on the face cast at instant
speed, each face its own kinds. `effects.WithRiders` now carries a
rider's `Answers`: Collateral Damage, Fodder Cannon and Reckless Abandon
had declared `sac_outlet` there and lost it, and now declare
`sac_outlet|remove`. The same PR reviewed slice 6's `value` calls, the
one kind that changes play: 26 cards that can answer an opponent's
spell had been declared `value` and now declare what they do. Among
them, Collected Company, Fated Return and Rally the Ancestors put
untapped creatures onto the battlefield (ruling 7), When We Were Young
and Ambitious Assault pump, Summary Dismissal, Practiced Tactics and
Parting Gust remove, and Infuse and Jolt untap (ruling 14). Night and
Start, the instant halves of Night // Day and Start // Finish, declared
nothing; Tawnos Endures adds `remove`. Sudden Spoiling
(`remove|restrict`) and Illusionist's Gambit (`prevent|combat_grant`)
stand. Measured on the 2026-12-11 dump: 3,804 declared and 792
undeclared (726 instants, 66 flash cards) before, 4,595 and 1 (Fog)
after. By kind, `protect` went from 150 to 199, `survive` from 230 to
292, `pump` from 807 to 897, `prevent` from 155 to 177, `remove` from
2,022 to 2,272, `sac_outlet` from 54 to 69, `restrict` from 163 to 210,
`graveyard` from 57 to 70, `combat_grant` from 414 to 477, `animate`
from 12 to 21, `makes_blocker` from 559 to 666 and `value` from 224 to
498. The 296 new `value`-only casts now pass an opponent's spell, and
the 26 corrected cards stop for one again. `TestRealDumpSpellAnswers`
is now the ratchet ADR 0142 left for later: it fails on any undeclared
instant-speed card but Fog, and CI's `purpose-audit` job runs it.

### Back-out

Reading the verdict is the whole change for a player and for the seat. Drop
it in `classifyMove` and `moveIsResponse`, along with rule 7's clause, and
every move is classed as today. The server field is additive and can stay.

### Questions for the owner (#4734, answered 2026-10-31)

The 2026-10-30 decision did not settle these. Each lists the recommended
option first, the most rules-faithful one. The owner chose (a) on all five on
2026-10-31, and the text above is written for those answers. They are
recorded under [Owner decisions](#owner-decisions-2026-10-31) below.

1. **Q1. The kinds the decision does not name:** `pump`, `prevent`,
   `sac_outlet`, `remove` and the three combat kinds.
   - **(a) Recommended:** match each by what it can change.
     - `pump`, `prevent` and `sac_outlet` join `protect` and `survive`. Each
       saves or trades away something of yours, as #3555 already groups them.
       #3555 left combat alone for them, and this narrows that: they count
       in a combat only when it involves you.
     - The combat kinds count only in a combat that involves you, and only in
       steps where they can still change it: no new blocker after blocks are
       declared.
     - `remove` keeps today's windows. It acts on an opponent's board, so
       any opponent item, a declared attack or an opponent's end step can be
       the moment for it.
   - **(b)** Change only the three kinds the decision names. `pump`, `prevent`
     and `sac_outlet` keep #3555's gate (a stack threat, or any combat
     window). `remove` and the combat kinds stay as they are.
   - **(c)** As (a), and narrow `remove` too: an opponent's item on the
     stack, or a combat that involves you, but not an opponent's end step.
2. **Q2. Targeted moves.** ADR 0142 §1 does not let a targeted activated row
   declare. Its move carries `has_targets` and stops you at every key window.
   That is 638 rows, Mother of Runes among them: the classic answer held all
   game.
   - **(a) Recommended:** let a targeted activated row declare `Answers`,
     without requiring it (no ratchet), and declare the protective ones
     (slice 7). A declared targeted move is matched by its kind. An
     undeclared one stops as today.
   - **(b)** Read the announcement instead: a targeted move whose every
     target is the seat or something it controls is matched like `protect`
     and `survive`, with no declaration. Smaller, but it guesses: "untap
     target creature you control" would be read as a save.
   - **(c)** Leave targeted moves as they are.
3. **Q3. Where the match is computed.**
   - **(a) Recommended:** on the server, as `answers_now` on each move,
     which the browser and the seat read. The agreement fixture pins the
     seat's port of the windows to the browser's.
   - **(b)** The server ships the inputs as facts on the view (a threat, a
     combat that involves you, an opponent's upkeep, an opponent's spell),
     and each client matches the kinds from `purpose.answers` itself.
   - **(c)** Two ports of the whole rule, in the client and in the seat,
     pinned only by the agreement fixture.
4. **Q4. How exact "threatens something of yours" is.**
   - **(a) Recommended:** per kind, as the tables above. A target on your
     permanent, an untargeted spell, a declared sweep or edict, an attack on
     you or yours, and your creature in a block count for every kind that
     saves. A target on you counts only for `protect`, `prevent` and
     `sac_outlet`, and a target on your spell only for `protect`. In the
     declare-blockers step, an unblocked attacker at you or yours counts only
     for `protect` and `prevent`: indestructible does not stop damage to a
     player (CR 702.12b). In the #4734 game, (a) has 5 fewer stops than (b).
   - **(b)** One test for every kind: #3555's `stackThreatens` as it stands,
     plus, in declare attackers, declare blockers or a first-strike damage
     step, an attack on you or yours, or a creature of yours attacking or
     blocking.
5. **Q5. Graveyard exile and an opponent's ability.** Eight `restrict` rows
   exile from graveyards (ADR 0142 sweep ruling 9). Three do it with no
   target: Soul-Guide Lantern, Scavenger Grounds and Silent Gravestone. The
   other five choose targets, and their targeted moves stop as today
   (`has_targets`). A graveyard exile answers an opponent's reanimation or
   regrowth trigger, whose target is gone by the time it resolves
   (CR 608.2b): Eternal Witness's, in the #4734 game. The decided `restrict`
   windows match an opponent's spell, not an ability, so for those three the
   trigger passes.
   - **(a) Recommended:** split graveyard exile out of `restrict` as a new
     kind, `graveyard`, as `survive` split from `protect` on 2026-10-15
     (slice 9). It matches an opponent's spell on the stack, or an opponent's
     item that targets a card in a graveyard. `restrict` keeps the decided
     windows.
   - **(b)** Keep one kind, and add an opponent's ability that targets a card
     in a graveyard to `restrict`'s windows. Smaller, but Ranger-Captain
     would stop for those triggers too, with nothing to answer.
   - **(c)** As decided: an opponent's spell only, and a graveyard exile
     misses the trigger.

### Owner decisions (2026-10-31)

The owner accepted the amendment and answered each question with the
recommended option (a). The answers bind slices 2 to 9.

1. **Q1 (a): every kind is matched by what it can change.** `pump`,
   `prevent` and `sac_outlet` match like `protect` and `survive`: a threat
   on the stack, or a combat that involves you. That narrows #3555's "any
   combat window" for them. `combat_grant`, `animate` and `makes_blocker`
   count only in a combat that involves you, in the steps where they can
   still change it. `remove` keeps today's windows.
2. **Q2 (a): targeted rows may declare.** The registration guard accepts
   `Answers` on a targeted activated row, optional and with no ratchet, and
   the protective rows are declared first (slice 7). A declared targeted move
   is matched by its kind. An undeclared one stops as today.
3. **Q3 (a): the server computes the match.** `internal/legal` sets
   `answers_now` on each move, and the browser and the MCP seat both read it.
   The agreement fixture keeps the seat's port of the windows matched to the
   browser's.
4. **Q4 (a): the threat test is per kind**, as the tables in "The rule"
   give it. A target on you counts for `protect`, `prevent` and `sac_outlet`.
   A target on your spell counts for `protect`. An unblocked attacker at you
   or yours counts for `protect` and `prevent`.
5. **Q5 (a): graveyard exile becomes its own kind.** `graveyard` splits out
   of `restrict`, as `survive` split from `protect` (slice 9). It matches an
   opponent's spell on the stack, or an opponent's item that targets a card in
   a graveyard. `restrict` keeps the decided windows.

The owner asked for the build to start next, from slice 2.

### Owner decision (2026-10-31): your own beginning of combat

Slice 3 (#4776) parked a question. Rule 7's new clause holds the table in
any empty-stack window where a held answer matches, and the server matched
`animate` and `combat_grant` at the viewer's own beginning of combat
(CR 507.2). So a player holding a manland, a Crew row or a keyword-granting
row stopped there every turn, although the step is not ticked in the default
grid. Before the amendment it stopped only when the step was ticked.

The owner decided that the server stops matching `animate` and
`combat_grant` at the viewer's own beginning of combat, so the browser and
the seat agree. A player who ticks that step still stops there through the
step grid, and the old ticked-step logic is unchanged. Animating in the
first main phase is unaffected, and so are declare attackers and the steps
after it. Nothing else matched at beginning of combat, so the step now
matches nothing from the combat itself; an opponent's item on the stack
still matches there, as in any step.

One detail keeps the ticked step working. A `false` verdict means "neither a
response nor a play", so rule 8 under "only when I can do something" (call 6)
would not hold a ticked step for a manland that matches nothing. So at the
viewer's own beginning of combat, with no opponent's item on the stack, a
move that declares `animate` or `combat_grant` and matches nothing else
carries **no verdict** instead of `false`. It keeps the class it had before
the amendment (`combat_interacts`, a response in the combat window). With
the step unticked, which is the default, nothing holds it. Ticked, rule 8
holds it, as before. With an opponent's item on the stack the verdict is
`false`, as for every unmatched move. The seat needs no change: it has no
step grid, and a move with no verdict is classed as before, so the seat
revision stays at 4.

The agreement fixture gains `own_beginning_of_combat_manland_and_keyword_grant`
(verdict pass at the default settings), and the browser test asserts the
ticked half. The text of `docs/protocol.md` and `docs/mcp-seat.md` follows.

### Amendment of 2026-12-18 (#6860): an opponent's empty end step holds a flash creature or an instant-speed token maker

**Problem.** Flash creatures declare `makes_blocker` (ADR 0142 sweep ruling
7), and so do the instant-speed token makers (Raise the Alarm, Secure the
Wastes). Under #4734 `makes_blocker` matches only a combat that involves
you, so at an opponent's empty end step those casts carried `answers_now:
false` and were no response. Rule 7's opponent's-end-step key window never
held for them. That contradicted #2877's promise that a value instant
still stops you at an opponent's end step, and the end step is exactly
where these cards are held. The round-12 audit (#6860) counted 50 such
passes in 308 games, every one a window where the heuristic seat cast
Faerie Mastermind, Raise the Alarm, High Fae Trickster or another such
card.

**Decision.** The owner's direction for the round-13 routines
(2026-12-18): smart auto-pass stops at an opponent's end step while the
player holds a flash or instant-speed play of this kind. This is the
recommended option of #6860, and it applies at the default settings.

**The rule.** At an opponent's end step with nothing on the stack, a cast
that declares `makes_blocker` matches (`answerWindow.oppEndEmpty`,
`castAnswersNow`). Rule 7's key window then holds, in Smart and Careful
alike, and the browser and the MCP seat read the same verdict. These are
unchanged:

- an activation that declares `makes_blocker` (a manland, Castle
  Ardenvale's token) does not match there. An activated row the player
  can use every turn would stop every opponent's end step, the #4734
  complaint;
- with an opponent's item on the stack, the cast is judged as before
  (rule 6);
- `survive`, `pump` and the other kinds a flash card may declare beside
  it (Ripples of Potential) do not match there. A cast with no declared
  answer still keeps its class, so it already stopped there.

**Fixture.** `smart_pass_agreement.json` gains
`opponent_end_step_flash_creature` (Faerie Mastermind) and
`opponent_end_step_instant_token_maker` (Raise the Alarm), both "stop".
`TestAnswersNowMakesBlockerCastAtAnOpponentsEndStep` (internal/legal)
pins the window and what it leaves out.

### Amendment of 2026-12-18 (#6941): ninjutsu holds your own declare blockers step

**Problem.** A ninjutsu row (CR 702.49a, commander ninjutsu included)
declares `survive` (ADR 0142's retag: the return pulls an attacker out of
reach of what is on the stack). In the declare blockers step `survive`
matches only a creature of yours that is blocking or blocked, so with an
unblocked attacker, the one board on which ninjutsu can be activated at all
(its cost returns an unblocked attacker, CR 509.1h), the move carried
`answers_now: false`. Smart auto-pass then passed the step, and once
combat damage is dealt the swap no longer gets the Ninja's combat damage
trigger. The data14 audit (develop `a50bef6da`, 2026-12-18) found the
heuristic seat taking ninjutsu in windows smart auto-pass passed.

**Decision.** A missed window is the failure this ADR ranks worst (§3: a
stop over a missed window). The keyword's whole use is this step, and the
cost already keeps the move off every other board, so the stop costs a
player nothing on a turn without a Ninja to swap in.

**The rule.** In the declare blockers and first-strike damage steps, a
ninjutsu activation matches while the seat controls an unblocked attacker
(`answerWindow.ownUnblocked`, `ninjutsuVerdict`). These are unchanged:

- any other row that declares `survive` keeps the table above: it matches
  there only for a creature of yours that is blocking or blocked;
- the regular combat damage step and end of combat still match nothing.

`TestAnswersNowNinjutsuWithAnUnblockedAttacker` (internal/legal) pins the
window and the survive row it leaves alone.

### Amendment of 2026-12-18 (#6965): an opponent's empty end step holds a draw instant

**Problem.** The #6860 amendment above covers a cast that declares
`makes_blocker`. A draw instant that also declares another kind fell
between it and #2877: Intellectual Offering draws three and declares
`combat_grant`, which matches no combat at an opponent's end step, so its
cast carried `answers_now: false` and smart auto-pass passed the window a
careful player casts it in (the passaudit routine, seeds 20609 turn 13 and
20621 turn 9). An undeclared or `value`-only draw spell already stopped
there.

**The rule.** At an opponent's end step with nothing on the stack, a cast
whose announcement draws its controller cards (the declared purpose's
`draws`, `draws_is_x`, `draws_counted` or `each_player_draws_x`, read from
the chosen modes or a spell-changing alternative cost as the answers are)
matches, whatever else it declares (`castDraws`, `castAnswersNow`). The
limits of the #6860 amendment hold: activations are unchanged, and with an
opponent's item on the stack the cast is judged as before.

**Fixture.** `smart_pass_agreement.json` gains
`opponent_end_step_draw_instant` (Intellectual Offering, "stop").
`TestAnswersNowDrawCastAtAnOpponentsEndStep` (internal/legal) pins the
window and what it leaves out.

### Amendment of 2026-12-19 (#6999): your own trigger on top holds for a play it would change or lose

**Before.** The #323 carve-out (`gameplay.autoPassOwnStack`, on by default)
passes every window where the stack holds only the viewer's own items.
#6523 (PR #6524) made one exception: when the top item is a triggered
ability the viewer controls, a move one of whose targets is that trigger
(Strionic Resonator or Lithoform Engine copying it, a Stifle of your own)
carries `answers_now: true`, and the carve-out holds for it. Nobody chose
to put a trigger on the stack, so unlike the viewer's own spell it is a
window the viewer may want.

**Problem.** The passaudit2 games (216 games, #6999) found three plays the
carve-out still passed away with the viewer's own trigger on top, each gone
once the trigger resolved: Otawara's channel bouncing the viewer's own
Mystic Remora in response to its cumulative upkeep trigger (seed 50319,
table C3, turn 4), Stella Lee copying the viewer's spell below her own exile
trigger (51100, P1, turn 6), and Deepfathom Skulker activated under the
viewer's own Ulalek, Fused Atrocity trigger, which copies it (51600, P6,
turn 9). None of them targets the trigger, so #6523 did not match.

**Owner decision (2026-12-18, on #6999, option 3).** Smart auto-pass stops
on your own triggers: when your own trigger is on top of the stack and you
hold a play it would change or lose, it stops, as #6523 already does for a
move aimed at the trigger. Your own **spells** keep passing as #323
intended; the eight own-spell windows of #6999 (a response to your own
wipe, a copy of your own spell on top) are unchanged.

**The rule.** With a triggered ability the seat controls on top of the
stack (the item with the highest insertion order), a cast or activation
carries `answers_now: true`, whatever it declares, when any of these holds
(`answerWindow.ownTriggerVerdict`, internal/legal):

- one of its targets is the trigger (#6523);
- one of its targets is the trigger's source card;
- a target slot it declares `Copies` (ADR 0126's `TargetPurpose.Copies`)
  names another item on the stack the seat controls;
- it is an activation (not a mana ability, which never uses the stack) and
  the trigger's row declares `CopiesOwnAbilities`: the new
  `game.Purpose` flag, refused off a triggered row, which Ulalek's trigger
  declares ("copy all other activated and triggered abilities you
  control", CR 707.10).

These are unchanged:

- the viewer's own spell on top: such a move keeps the verdict it had
  before, and the carve-out passes (#323);
- an opponent's item on top, or anywhere on the stack: rule 6's other
  branches judge the window, as before;
- a move aimed at something the trigger does not involve.

The client and the MCP seat need no change: both already hold the
own-stack carve-out when the top is the viewer's own trigger and a move
carries `answers_now: true` (`autopassDecision.ts` rule 6,
`mcpseat.ReadSmartPass`), and the arena reads the seat's rule.

**Why not more.** Option 2 of #6999 (hold for a move whose source the
viewer's own wipe or bounce on top would take) was not chosen: casting the
spell already answered "give me the cursor here", and holding priority is
the tool for responding to it. A cast made under a trigger that copies the
viewer's spells (Ulalek's first clause) is not in this amendment's scope.

**Fixture and tests.** `smart_pass_agreement.json` gains three "stop"
frames, appended so the earlier frames are byte-identical:
`own_trigger_source_otawara`, `own_trigger_over_own_spell_stella_lee` and
`own_trigger_copies_activation_ulalek`. The shape tests are in
`answer_window_own_trigger_shapes_test.go` (internal/legal), each with a
case the match leaves alone.

### Amendment of 2026-12-21 (#7048): your own end step holds a cast from a hand over its maximum

**Problem.** Smart auto-pass passes the viewer's own end step at the
default settings (the step is not ticked), and a removal instant declares
`remove`, which carries no verdict. When the viewer's hand holds more
cards than its maximum hand size, the cleanup step makes them discard down
to it (CR 514.1), so the instant they would have cast at their end step is
discarded instead. The passaudit3 games (216 games, #7048) found 5 such
plays, each discarded in the replay: Path to Exile (seed 50106, table C1,
turn 6), Swords to Plowshares (50115, C1, turn 6), Go for the Throat
(53100, M1, turn 5), Lightning Bolt (53115, M1, turn 4) and Cyclonic Rift
(53406, M4, turn 6).

**The rule.** At the viewer's own end step with nothing on the stack, while
their hand holds more cards than their maximum hand size (CR 402.2, as
`EffectiveMaxHandSizeLocked` folds it: Reliquary Tower or Thought Vessel
lifts it), a cast of a card from that hand carries `answers_now: true`,
whatever it declares (`answerWindow.handSizeVerdict`, internal/legal). With
the stack empty a matched move holds in any window (rule 7's clause of
2026-10-30), so the step stops.

These are unchanged: a hand at or under the maximum, no maximum hand size,
an opponent's end step (only the active player discards, CR 514.1),
anything on the stack, a cast from any other zone, and every activation.
The client and the MCP seat need no change.

**Fixture and tests.** `smart_pass_agreement.json` gains
`own_end_step_over_hand_size` ("stop") and `own_end_step_at_hand_size`
("pass"), appended so the earlier frames are byte-identical.
`TestAnswersNowCastAtYourOwnEndStepOverYourHandSize` (internal/legal) pins
the window and what it leaves out.

### Amendment of 2026-12-21 (#7052): the source clause holds only under a trigger that sacrifices its source

**Problem.** The #6999 amendment's second clause matched any move aimed at
the source of the viewer's own trigger on top of the stack. Its principle
is "a play the trigger would change or lose", but as written it also matched
every removal or burn spell that can target the viewer's own creature
whenever that creature triggered: Lightning Strike at your own Niv-Mizzet
over its draw trigger, Swords to Plowshares at your own Sheoldred over its
life gain. In the passaudit3 games (216 games, develop `2908e671d`) that
made 1,187 own-stack stops where the heuristic did nothing, 5.5 per game,
and each move was offered again at the next stop.

**The rule.** The source clause now holds only when the trigger is one of
the keyword upkeep triggers that sacrifice their own source unless
something is paid or done: cumulative upkeep (CR 702.24a), echo
(CR 702.30), fading (CR 702.32a) and vanishing (CR 702.63a), read from
`TriggeredAbility.Keyword` (`game.TriggeredKeyKeyword`,
`sourceThreateningKeywords`). Mystic Remora's cumulative upkeep, the
owner's shape on #6999, keeps holding for Otawara. The other three clauses
(a move aimed at the trigger, a copy of the viewer's spell below it, an
activation a copying trigger copies) are unchanged.

**Given up.** A non-keyword trigger that sacrifices its own source (Uro's
"sacrifice it unless it escaped") passes again, as it did before #6999. A
declared `Purpose` flag can bring it back if wanted.

**Fixture and tests.** `smart_pass_agreement.json` gains
`own_trigger_source_left_alone` ("pass"), appended.
`TestAnswersNowOwnTriggerThatLeavesItsSourceAloneKeepsTheVerdict`
(internal/legal) fails without the change; the Otawara test still passes.

### Amendment of 2026-12-21 (#7077): a pump that raises only power matches only where power counts

**Problem.** An activated row that declares `pump` but raises only power
(Purphoros, God of the Forge's "{2}{R}: Creatures you control get +1/+0",
a firebreathing "{R}: +1/+0") matched everywhere the `pump` kind matches:
an opponent's wipe or edict, an untargeted instant or sorcery that might
be one (CR 115.10), a sweeping ability, an attack on the viewer before
blockers. Power saves nothing from any of them: lethal damage and a
toughness of 0 read toughness (CR 704.5f, 704.5g), and destroy, exile and
sacrifice read neither. In the passaudit4 games (216 games, develop
`4d39eb5f7`) Purphoros's row alone held 388 of the 1,823 matched stops
where the heuristic did nothing, the largest single holder.

**The rule.** For an activated row whose declared pump raises power and
nothing else (a self or team pump with no toughness, keyword or evasion,
no +1/+1 counters and no targeted pump beside it; `powerOnlyPump`), the
`pump` kind matches only:

- in declare attackers, when a creature of the viewer's is attacking;
- in declare blockers and the first-strike damage step, when a creature
  of the viewer's is attacking or blocking (as for every pump);
- when an opponent's item on the stack targets a creature the viewer
  controls: a fight deals damage by power, and "target creature with
  power N or less" loses a pumped target (CR 608.2b).

Its other declared kinds keep their own matches (a pump that also
sacrifices keeps `sac_outlet`'s). A pump that raises toughness or grants
a keyword, a cast, and a targeted pump are unchanged.

**Given up.** Pumping your team in response to an opponent's sweep that
reads power ("each creature with power 4 or greater") would make it
worse, so nothing is lost there. An attack on the viewer still stops a
power-only pump in declare blockers once the viewer blocks.

**Tests.** `TestAnswersNowPowerOnlyPumpMatchesOnlyWherePowerCounts` and
`TestAnswersNowPurphorosPumpOverAnOpponentsSorcery` (internal/legal) fail
without the change. Server-side only: the browser and the MCP seat read
`answers_now` and keep no copy of the window.

### Amendment of 2026-12-21 (#7109): "this creature can't be blocked" matches only before blocks, on its own attacker

**Problem.** Ghostly Pilferer's "Discard a card: This creature can't be
blocked this turn." declares `combat_grant`, which matches every combat
that involves the viewer: declare attackers when the viewer attacks or is
attacked, and declare blockers and the first-strike damage step while a
creature of the viewer's attacks or blocks. Evasion is checked as blockers
are declared (CR 509.1b), and a blocked creature stays blocked
(CR 509.1h), so after blocks the grant changes nothing; and it is a grant
to its own creature, so it changes nothing while that creature isn't
attacking. In the passaudit5 games (216 games, develop `fcce33b6a`) the
row held 92 matched stops where the heuristic did nothing.

**The rule.** For an activated row whose only grant is "this creature
can't be blocked" (a pump of its own source with `CantBeBlocked` and no
power, toughness, keyword, counters, team pump or targeted pump;
`evasionOnlyGrant`), the `combat_grant` kind matches only in declare
attackers while the row's source is attacking. Its other declared kinds
keep their own matches.

**Given up.** Nothing: after blocks the grant does nothing, and a
creature that isn't attacking can still be granted it in the declare
attackers step of a combat it attacks in (an extra combat included),
where the row still matches. A grant that adds a
keyword (first strike, flying), power or toughness, a cast, and a targeted
grant are unchanged.

**Tests.** `TestAnswersNowEvasionOnlyGrantMatchesOnlyBeforeBlocksOnItsAttacker`
and `TestAnswersNowGhostlyPilfererAfterBlocks` (internal/legal) fail
without the change. Server-side only.

### Amendment of 2026-12-21 (#7111): saving rows wait for blocks when the stack is empty

**Problem.** The amendment of 2026-10-31 matches the saving kinds in the
declare attackers step whenever the viewer or theirs is attacked, or the
viewer attacked (CR 508.2). Before blockers are declared nothing of the
viewer's is in danger from the combat yet: what a sacrifice outlet, an
indestructible grant, a regeneration shield or a protection grant saves
is a blocked or blocking creature, and the declare blockers step already
matches those (CR 509.2). In the passaudit5 games (216 games, develop
`fcce33b6a`) the saving rows held 251 matched stops before blocks where
the heuristic did nothing (Viscera Seer 90, Umbral Collar Zealot 31, Woe
Strider 31…), the largest cause left.

**Decision (owner, 2026-12-21).** With nothing on the stack in the
declare attackers step, `sac_outlet`, `survive`, `protect` and `prevent`
match nothing (`beforeBlocksIdle` in `readCombat`). The declare blockers
and first-strike damage steps match them as before. Unchanged: `pump`,
`combat_grant`, `animate` and `makes_blocker` (power, evasion and an
extra blocker before blocks change the blocks); an item on the stack in
declare attackers, an opponent's attack trigger included, which matches
the saving kinds through the combat and through its own threat as
before; and owner answer 4 (ADR 0142), a "Sacrifice this creature: …"
row on its own attacking creature. (Since #7229, below, the combat matches
none of the four before blocks, whatever is on the stack. An opponent's
item there matches them only through its own threat.)

**The owner's condition: stopping there by hand.** A player who wants to
act before blocks still can, and nothing new was needed in the client:
a click on the declare attackers icon of the phase track pins a one-time
stop that beats every pass rule (§5, rule 3 of `autopassDecision`), on
any player's turn; and the stops grid can tick declare attackers in
either column, which holds whenever "only when I can do something" is
off. On the viewer's own turn the attack review window (#599) holds the
ticked step regardless. `autopassDecision.test.ts` pins both.

**Given up.** A sacrifice made before blocks for its own sake (Viscera
Seer's scry), which the next window still offers.

**Tests.** `TestAnswersNowByKind`'s four empty-stack attack cases and
the 3376a15c frame `3376a15c_empty_declare_attackers_attack_on_seat`
(internal/legal) fail without the change; two new cases with an item on
the stack pin what stays. `smart_pass_agreement.json` was regenerated for
that frame, which now passes.

### Amendment of 2026-12-22 (#7132): a targeted move with no verdict matches on a creature in your fight once blockers are declared

**Problem.** Rule 7 holds a move with no verdict only in the declare
attackers and declare blockers steps (`keyWindow`, `smartPassApplies`). In
the first-strike damage step only a matched move holds. Labyrinth of
Skophos ("{4}, {T}: Remove target attacking or blocking creature from
combat") declares no answers, so its move carried no `answers_now`, and
smart auto-pass passed an opponent's first-strike damage step away while
the heuristic removed the attacker there (pass6, seed 131207, turn 9).
Whisk Away and the other "target attacking or blocking creature" cards
that declare `remove` carry no verdict either.

**Decision.** In the declare blockers and first-strike damage steps, a
cast or activation that carries no verdict of its own (an undeclared row,
or one that declares `remove`) carries `answers_now: true` when it
targets a creature in a fight that involves the seat
(`combatTargetVerdict`, `seatFight`): a creature of the seat's attacking
or blocking, a creature attacking the seat or what it controls
(CR 506.3), and every creature blocking or blocked by one of those
(CR 509.1h). The first-strike damage step is the last window before
regular combat damage (CR 510.4). Unchanged: a move with a verdict keeps
it (a row that declares its kinds is judged by them, Q2); a target in
another player's fight; the declare attackers step, where the old flags
already hold a targeted move; the regular combat damage step and end of
combat. Server-side only: the browser and the MCP seat read the verdict.

**Tests.** `TestAnswersNowCombatTargetFirstStrikeStep` and
`TestAnswersNowCombatTargetDeclareBlockersStep` (internal/legal) fail
without the change; `TestAnswersNowCombatTargetNotBeforeBlocks` and the
"another player's fight" case pin what stays. The smart-pass agreement
fixture holds no such frame and is unchanged.

### Amendment of 2026-12-22 (#7166): saving rows also wait for blocks under your own items

**Problem.** The #7111 amendment above tests for an empty stack. With
the viewer's own attack trigger on the stack (Clavileño, Hellrider,
Legion Warboss), the saving kinds still matched in declare attackers, so
each of the viewer's attack triggers stopped them once more for a
sacrifice outlet or a protect row before anything could be blocked. In
the passaudit6 games (216 games, develop `5a79ba555` plus `feat/pass6-1`
and `feat/passtrig1-1`) that was 81 matched stops where the heuristic did
nothing (Viscera Seer 30, Aethergeode Miner 20, Riot Control 9,
Whisperwood Elemental 8).

**Decision.** The test is "no opponent's item on the stack" (`oppItem`,
which `readStack` sets before `readCombat` runs) instead of "an empty
stack". The viewer's own items never threaten the viewer (the stack
reading's rule since #4734), so an own trigger is no more a danger before
blocks than an empty stack. An opponent's item on the stack still matches
the four kinds in declare attackers, whatever it does, as #7111 kept
(until #7229, below).
Everything else #7111 left unchanged stays unchanged. A play an own
trigger changes still matches through its own clause (#6523, #6999).

**Tests.** Three `TestAnswersNowByKind` cases (your own attack trigger,
your own trigger aimed at your attacker, an attack on you with your own
trigger on the stack) fail without the change; "your own trigger over an
opponent's" pins that an opponent's item still matches. The smart-pass
agreement fixture holds no such frame.

### Amendment of 2026-12-22 (#7164): a forced attack matches an opponent's beginning of combat

**Problem.** Bident of Thassa's "{1}{U}, {T}: Creatures your opponents
control attack this turn if able" declares `combat_grant` and
`forces_opponents_attack` (#7041). It does something only on an
opponent's turn before that player declares attackers, since only the
active player attacks (CR 508.1). `combat_grant` matched only a combat
that already involved the viewer, so the row never stopped smart
auto-pass in the one window it is for, and did stop it once an opponent
had attacked, when it was too late. In 24 logged blc games the bot was
offered the row in 26 windows, all on its own turn.

**The rule.** For an activated row declaring `forces_opponents_attack`,
the `combat_grant` kind matches only at an opponent's beginning of combat
(CR 507.2, the last priority before attackers are declared) while that
player controls a creature that could attack: untapped, without defender
and not summoning sick (CR 302.6). Attack restrictions and taxes are not
read, so it may stop for a creature that turns out unable to attack, but
never misses one that can. At the viewer's own beginning of combat the
row keeps the owner's 2026-10-31 carve-out (no verdict).

**Given up.** The opponent's upkeep, draw step and first main phase,
where the row would also work: one stop per opponent's turn is enough,
and the beginning of combat sees the board the attack is made from. The
row no longer matches a combat involving the viewer, where attackers are
already declared. Every other `combat_grant` row is unchanged.

**Tests.** `TestAnswersNowForcedAttackMatchesAnOpponentsBeginningOfCombat`
and `TestAnswersNowBidentOfThassaAtAnOpponentsBeginningOfCombat`
(internal/legal) fail without the change. Server-side only.

### Amendment of 2026-12-23 (#7357, #7375): items that do your things no harm

**Problem.** Q4 (a) matched every saving kind for any opponent's item that
targets a permanent you control, and for any untargeted instant or
sorcery not declared exactly `value`. A sacrifice outlet, indestructible,
a pump or a damage shield does nothing against a goad or a tap, or
against an opponent's Flawless Maneuver. pass16 counted 14 idle stops of
the first kind in 48 games, and passaudit13 11 of the second in 108.

**The rules (owner decisions, 2026-12-23).**

- *#7357.* An opponent's item that targets your permanent matches no saving
  kind when all it does is goad it, tap it, put stun counters on it, stop
  it attacking or blocking, remove it from combat, or put a flood counter
  on a land. A "Sacrifice this creature: …" row of that permanent waits
  too. `legal.harmlessToItsTarget` reads the Oracle text #7334 reads.
  Every clause must be one it knows; otherwise the stop stays. So it stays
  for a modal spell, a copy, a granted or hidden ability, an Aura
  (Pacifism) and a card with no text installed.
  A redirect (Spellskite, #7416) still answers such an item, since it moves
  the goad onto something else.
- *#7375.* An opponent's untargeted instant or sorcery whose chosen modes
  declare only `protect`, `survive`, `pump`, `combat_grant` and `value`
  can't reach you. `prevent` is left out (Comeuppance deals damage back).
  #7944 adds `makes_blocker`: a token instant (Secure the Wastes, Raise the
  Alarm) only puts its caster's creature tokens onto the battlefield.
  An undeclared spell, and a declared sweep that reaches you, still match.

**Given up.** Hexproof or protection in response would counter a goad or a
tap (CR 608.2b), and a creature about to be tapped can be sacrificed for
value first. A pinned step still stops there. In declare attackers any
opponent's item still restored the saving rows when this was written;
#7229, below, ended that.

**Tests.** `TestTargetOnYourPermanentReadsWhatTheItemDoes`,
`TestTargetOnYourPermanentReadsEveryLineOfASpell`,
`TestSelfSacrificeIgnoresAHarmlessTarget` and
`TestAnswersNowOpponentSavesItsOwnThings` (internal/legal). Server-side
only. The audits were not replayed.

### Amendment of 2026-12-22 (#7300): a creature that sacrifices itself waits for a block

**Problem.** ADR 0142's owner answer 4 matched a "Sacrifice this
creature: …" row whenever its creature was attacking, in every combat
step. The saving kinds stopped doing that before blocks (#7111, #7166)
and on the viewer's own unblocked attacker (#7261). In passaudit10's 125
games the old rule held 74 idle stops: 65 for Selfless Spirit, 6 for Spore
Frog and 3 for Ranger-Captain of Eos.

**The rule (owner decision, 2026-12-22).** The row matches on the viewer's
own attacker only once that attacker is blocked, in the declare blockers
and first-strike damage steps. Each attacker is read on its own: another
attacker's block does not count. Unchanged: a blocking creature, and a
creature an opponent's item targets, in any step. What the row declares
still matches as it did, so Selfless Spirit's `survive` stops the viewer
when another of their creatures is blocked.

**Given up.** The stop to use such a row for its other effect while its
creature attacks unhindered (Ranger-Captain's "can't cast noncreature
spells" before blocks). A pinned step still stops there.

**Tests.** `TestAnswersNowSelfSacrificeWaitsForABlock` (internal/legal)
fails without the change, and `TestAnswersNowSelfSacrifice`'s attacking
case is turned round. Server-side only. The audit was not replayed.

### Amendment of 2026-12-22 (#7194): firebreathing matches only while its own creature fights

**Problem.** The #7077 amendment matches a power-only pump wherever a
creature of the viewer's attacks or blocks, or is targeted by an
opponent's item. That is right for a team pump (Purphoros). A pump of
its own creature alone, firebreathing's "{R}: This creature gets +1/+0",
changes nothing while that creature stays home. In the passaudit7 games
(600 Standard 1v1 games, develop `455ec7d47` plus roll-up 26 and
`feat/passaudit6-1` and `-2`), Shivan Dragon's row held 157 matched stops
where the heuristic did nothing. In 61 of them Shivan Dragon was neither
attacking nor blocking. Its row also declared no `Pump` body, so #7077
could not tell that it raised only power, and it stopped the viewer at
every attack on them before blockers.

**The rule.** For an activated row whose power-only pump is of its own
source, on a creature (`selfCreaturePump`: a `Pump` and no `TeamPump`),
`pump` matches only where #7077 matches it and that creature is itself
attacking, blocking in a step where combat counts, or targeted by an
opponent's item on the stack (`powerCounts`). Shivan Dragon's row
declares `Pump{Power: 1}`. Unchanged: a team pump, a pump that raises
toughness or grants a keyword, a self pump on a source that isn't a
creature (an Equipment or an artifact row), and the row's other kinds.

**Given up.** Nothing: power on a creature that isn't in a fight, and
isn't the target of one, deals no damage and keeps no target.

**Tests.** `TestAnswersNowSelfPowerPumpMatchesOnlyItsOwnFight` and
`TestAnswersNowShivanDragonPumpAtHome` (internal/legal) fail without the
change. Server-side only. 73 more firebreathing rows declare `pump`
without a body (#7195).

### Amendment of 2026-12-22 (#7227): counters on its own creature match only while that creature fights

**Problem.** #7194's rule covers a pump of its own creature that raises
only power. A row whose only pump is +1/+1 counters on its own creature
(adapt, monstrosity, "put a +1/+1 counter on this creature") has the same
shape, and the pump kind matched it wherever any creature of the viewer's
attacked or blocked, or the viewer was attacked before blockers. In the
pass10 games (144 four-player precon games, develop `38a03a4e0` plus
roll-up 30 and the queued `feat/passaudit7-1` and `feat/pass9-1`), these
rows held 139 matched stops where the heuristic did nothing and the next
stop offered the same move again (Benthic Biomancer 57, Giggling
Skitterspike 29, Incubation Druid 25, Zegana 19, Pteramander 9). With the
rule below, 91 are left, each with the creature in the fight, targeted or
under a possible sweep, where growing it is a play. The adapt rows declared `pump` with no body, so nothing could
tell that they grow only their own creature.

**The rule.** For an activated row whose only pump is `SourceCounters`
on its own source, on a creature (`selfCountersPump`: no `Pump`, no
`TeamPump` or `TeamCounters`, no targeted pump), `pump` matches only
where it matched before and that creature is itself attacking, blocking
in a step where combat counts, or targeted by an opponent's item on the
stack (`powerCounts`), or an opponent's item could sweep it
(`sweepReach`: an untargeted instant or sorcery that could be a wipe,
CR 115.10, or an ability that declares a sweep reaching the viewer or an
edict). Toughness keeps a creature alive through damage (CR 704.5g), so
the sweep case stays, unlike #7194's power-only pump. The 19 adapt rows
declare `SourceCounters: N`; monstrosity already did. Unchanged: a team
pump or team counters, a targeted pump, a pump until end of turn, a row
on a source that isn't a creature, and the row's other kinds.

**Given up.** Nothing: counters on a creature that is not in a fight,
not targeted and not under a sweep keep nothing of the viewer's this
window, and the next window that involves the creature offers the row
again.

**Tests.** `TestAnswersNowSelfCountersMatchOnlyTheirOwnFight` and
`TestAnswersNowBenthicBiomancerAdaptAtHome` (internal/legal) fail without
the change. Server-side only; the heuristic prices adapt rows by their
label first (`adaptValue`), so the declarations move no bot decision.

### Amendment of 2026-12-22 (#7251): a fog matches only a combat

**Problem.** A fog ("prevent all combat damage that would be dealt this
turn": Fog, Holy Day, Moment's Peace, Spore Frog, Arachnogenesis) declares
`prevent`, the same kind as a row that prevents any damage, and `prevent`
is a saving kind, so it matched every opponent's item that threatens the
viewer: targeted removal, an untargeted instant or sorcery that could be
a wipe, a declared sweep or edict, burn aimed at the viewer. Combat
damage is dealt only in the combat damage step (CR 510.1), so a fog
answers none of them. In passaudit8's 164 four-player games a fog alone
held 241 idle matched stops outside combat (Fog 109, Arachnogenesis 91,
Spore Frog 41), 6.3% of all pointless matched stops.

**The rule.** A row or spell whose every prevention is of combat damage
declares `PreventsCombatDamageOnly` beside `prevent` (catalog data, not
on the wire; `effects.Register` refuses it without `prevent`). Its
`prevent` matches only where a combat that involves the viewer makes
`prevent` match (`readCombat`): declare blockers and first-strike damage
with a creature of the viewer's fighting or an unblocked attacker at the
viewer, and declare attackers while the viewer is in the combat and an
opponent's item is on the stack (#7229's question left alone here; its
amendment, below, answers it, and a fog now waits for declare blockers
there too). An item on the stack never makes it match. A cast is combat-only when every
purpose that speaks for its announcement and declares `prevent` declares
the flag (`castPreventsCombatOnly`). The 36 catalog rows that declare it
are pinned by `TestCombatOnlyFogsDeclarePreventsCombatDamageOnly`.

**Unchanged.** The row's other kinds (Arachnogenesis's `makes_blocker`
still matches an opponent's empty end step, #6860); owner answer 4's
self-sacrifice (Spore Frog targeted, attacking or blocking); every row
whose prevention reaches non-combat damage (Selfless Squire, a Circle of
Protection, Teferi's Protection).

**Given up.** Nothing: a prevention of combat damage does nothing until
combat damage is dealt.

**Tests.** `TestCombatFogMatchesNoStackThreat` (internal/legal) fails
without the change; `TestCombatFogStillMatchesCombat` pins the combat
windows. Server-side only.

### Amendment of 2026-12-22 (#7261): prevent waits for a block on your own attack

**Problem.** In the declare blockers and first-strike damage steps,
`prevent` matched whenever a creature of the viewer's was attacking,
blocked or not. An unblocked attacker assigns its combat damage to the
player, planeswalker or battle it attacks and is dealt none (CR
510.1b), so once nobody blocks and nothing attacks the viewer, a
prevention row has nothing of theirs to save. In passaudit8's 168
four-player games, Fog, Teferi's Protection, Spore Frog and
Arachnogenesis held 75 idle stops in the viewer's own declare blockers
or first-strike damage step with only unblocked attackers of theirs in
the fight.

**The rule.** In those two steps, `prevent` matches a creature the
viewer controls only while it is blocking or blocked, as protect,
survive and sac_outlet already do. An unblocked creature attacking the
viewer or what they control still matches it. Unchanged: `pump` and
`combat_grant` on the viewer's unblocked attacker (more damage is a
play), owner answer 4 (a "Sacrifice this creature" row while its
creature attacks, Spore Frog among them), an opponent's item on the
stack, and the declare attackers step.

**Given up.** Prevention that also covers damage from something other
than combat to an unblocked attacker; such damage comes from an item
on the stack, which still matches on its own.

**Tests.** `TestAnswersNowPreventSkipsYourUnblockedAttacker`
(internal/legal) fails without the change, and `TestAnswersNowByKind`'s
"your attacker, unblocked" case drops `prevent`. Server-side only.

### Amendment of 2026-12-22 (#7278): a fight keyword granted to its own creature matches only while that creature fights

**Problem.** `effects.S82OldB510ThisGainsRow` ("{G}: This creature gains
banding until end of turn", and islandwalk, deathtouch, trample, fear,
vigilance and haste on eight more cards) declared `survive`. None of those
keywords keeps a creature on the battlefield, so the row matched every
opponent's removal, sweep and edict. Its siblings declare `combat_grant`
with the keyword as their `Pump` body, but `combat_grant` matched every
combat that involves the viewer, so a creature at home stopped the viewer
for its keyword in every attack. In the passaudit9 games (160 four-player
cube and mixed-precon games, develop `4c0cc390d`), Beast Walkers and Shore
Snapper held 141 matched stops where the heuristic did nothing, 119 of
them with the creature neither attacking, blocking nor targeted.

**The rule.** The helper declares `combat_grant` with `Pump{Keywords:
[keyword]}`. For an activated row whose only grant is keywords for its own
creature (`selfFightGrant`: a self `Pump` on a creature, with no power,
toughness, counters, team pump, targeted pump, "can't be blocked" or
"can't block"), `combat_grant` matches only while that creature is
attacking or blocking (`inFight`). A potential blocker can take the grant
once blockers are declared, and an evasion keyword counts only for its own
attack (CR 509.1b). Unchanged: a grant that includes flying, reach,
protection, hexproof, shroud, indestructible or ward (flying and reach let
a creature at home block; the rest save it from what isn't combat), a
team or targeted grant, a grant with power or toughness (#7077, #7194),
"this creature can't be blocked" (#7109), and the row's other kinds.

**Given up.** First strike or trample bought before blockers for a
creature at home, which the viewer can still buy once it blocks.

**Tests.** `TestAnswersNowKeywordGrantRowsDontSurvive` (internal/legal)
fails 6 of 12 cases on develop, and the 3 "your attack without it" cases
with the declaration alone.
`TestAnswersNowEvasionOnlyGrantMatchesOnlyBeforeBlocksOnItsAttacker`'s
first strike row is now false in three windows where its creature isn't
in the fight. Server-side only.

### Amendment of 2026-12-22 (#7280): a self pump with fight keywords matches only while its own creature fights

**Problem.** #7194's rule narrows a pump of a row's own creature to that
creature's fight only when it raises only power. Fault Riders' "Sacrifice
a land: This creature gets +2/+0 and gains first strike until end of
turn" adds a keyword too, so it kept #7077's wider windows and every
threat's: any combat of the viewer's, an attack on them before blockers,
and any sweep. In the passaudit9 games (160 games on four-player cube and
mixed-precon tables) Fault Riders held 85 idle matched stops while it was
neither attacking, blocking nor targeted. Slaughter-Priest of Mogis'
"{2}, Sacrifice another creature or an enchantment: This creature gains
first strike" has the same shape and declared no body.

**The rule.** For an activated row whose pump is of its own source, on a
creature (`selfFightPump`), that adds no toughness, evasion clause or
counters, has no targeted pump beside it, and grants only keywords that
change combat damage or the damage of a fight (`fightDamageKeywords`:
first strike, double strike, trample, menace, deathtouch, lifelink), `pump`
matches the way #7194's power-only self pump does: only where #7077
matches it and that creature is itself attacking, blocking in a step
where combat counts, or targeted by an opponent's item (`powerCounts`).
None of those keywords keeps a creature at home alive or changes a
combat it is not in (CR 702.7b, 702.4b, 702.19b, 702.111b, 702.2b,
702.15b). A pump with flying, reach, haste, vigilance, protection,
hexproof, indestructible or any other keyword keeps every window: flying
and reach let a creature at home block an attacker it couldn't, and the
protective ones save it from what isn't combat. Slaughter-Priest's row
declares `Pump{Keywords: [first strike]}`; its `sac_outlet` matches are
unchanged.

**Measured.** On the audit's cube tables (16 games each, lockstep,
rotation, develop `47c6ad6ab` against the same plus this change), every
game identical move for move: K4 (seeds 290400–290415) Fault Riders' idle
matched stops 104 → 23, all idle matched stops 575 → 494; K3 (seeds
290300–290315) Slaughter-Priest's 49 → 32 (the rest are its `sac_outlet`
under a threat). The bot lens's missed answers are unchanged (108 and 36).

**Tests.** `TestAnswersNowSelfFightPumpMatchesOnlyItsOwnFight`
(internal/legal) fails without the change and pins a flying pump that
keeps its windows.

### Amendment of 2026-12-22 (#7299): a removal aimed only at your own unblocked attacker matches nothing

**Problem.** #7132's `seatFight` holds the viewer's own unblocked
attackers, so a removal that declares `remove` (and so carries no verdict
of its own) matched there when aimed at one: Swords to Plowshares,
Path to Exile, Pongify, Beast Within or Go for the Throat on the viewer's
own attacker stopped smart auto-pass in the viewer's own declare blockers
and first-strike damage steps. An unblocked attacker is dealt no combat
damage (CR 510.1a), so there is nothing to save it from, and removing it
only takes its damage away; #7261 reads `prevent` the same way. In
passaudit10's 125 cross-pool games (develop `543f0a039` plus the queued
smart-pass branches) these were 151 of 1,063 needless matched stops (the
seat did nothing, and its next stop offered the same moves).

**Decision.** In those two steps, a move that declares `remove` and
targets only the viewer's own unblocked attackers carries
`answers_now: false` (`combatTargetVerdict`, `ownUnblockedAttackers`).
Unchanged: the same move aimed at a blocked attacker of the viewer's, at
a blocker, or at an attacker coming at the viewer; a move that declares
nothing (Labyrinth of Skophos; Walking Ballista's ping until #7457), which
keeps #7132's match because it could be a pump, and more damage is a play; a
move with a verdict of its own; every other step.

**Tests.** `TestAnswersNowRemovalOnYourOwnUnblockedAttacker`
(internal/legal) fails without the change in both steps; its blocked and
"an opponent's unblocked attacker at you" cases, and #7132's tests, pin
what stays. Server-side only; the smart-pass agreement fixture holds no
such frame and is unchanged.

### Amendment of 2026-12-22 (#7334): a target on you matches by what the item does

**Problem.** Q4 (a) had an opponent's item that targets you match
`protect`, `prevent` and `sac_outlet` whatever the item does. A
sacrifice outlet only trades away what an edict would take, and
hexproof or a prevention shield only matters against something that
harms you. In passaudit11's 96 four-player games, 42 idle stops came
from items that neither sacrifice nor harm: Atogatog held 13 under
Go-Shintai's "deals X damage to target player" and Lord Xander's
discard, and Ms. Bumbleflower's "target opponent draws a card" held
10.

**The rule (the owner's decisions of 2026-12-22).** An opponent's item
that targets you matches `sac_outlet` only when it makes you sacrifice,
and `protect` and `prevent` only when it harms you: damage, life loss,
discard, mill, or a sacrifice. Exile and destroy count as harm too.
What the item does is read from Oracle text (`legal.targetOnYouKinds`):
an ability's own printed clause first (`oracletext.AbilityText`, the
text the stack shows, #3830), otherwise the whole text of the card it
comes from, through the card database the server installs at boot
(`game.OracleRulesText`). Each line is one ability, and an activated
ability's cost (before the colon) is not read, so Atogatog's "Sacrifice
an Atog:" is no edict. When the whole card is read for an ability (a
reflexive trigger, such as Go-Shintai's), the player-targeting line
whose words cover most of the stack item's label is read alone.

**When it cannot tell, it keeps all three** (the triage suggestion on
#7334): no card database (a bare engine, the arena), a source with no
oracle ID (a token that is no copy), a source face down or in a hand or
library, a copy, an ability granted by another permanent, a card with
no clause the reading knows targets a player, or a player-targeting clause whose verb is neither harm nor
one it reads as harmless (draw, gain life, create, scry, investigate,
untap). A missed response costs the player more than an extra stop.

**Unchanged.** A target on your permanent or your spell, an untargeted
spell or an ability that declares a sweep or an edict, and the combat.

**Tests.** `TestTargetOnYouReadsWhatTheItemDoes` and
`TestTargetOnYouReadsTheAbilitysOwnClause` (internal/legal) fail without
the change. `TestAnswersNowByKind`'s Lightning Bolt case is
unchanged: its tests install no card database. Server-side only.

### Amendment of 2026-12-22 (#7350): a grant of declaration keywords waits for nothing after blocks

**Problem.** A row that gives its own creature only keywords that
matter as attackers or blockers are declared (flying, reach, menace,
fear, intimidate, shadow, horsemanship, skulk, vigilance) kept its
`combat_grant` match in the declare blockers and first-strike damage
steps of every fight its creature was in. Blocks are checked as
blockers are declared (CR 509.1b) and a blocked creature stays blocked
(CR 509.1h), so after blocks the grant changes nothing. In
passaudit12's 108 four-player games, Olivia's Dragoon's flying and
Migloz, Maze Crusher's vigilance and menace held idle stops there.

**The rule.** `declarationOnlyGrant`: a self grant (no team or
targeted pump, no power, toughness or counters) of only those keywords
matches no `combat_grant` once blockers are declared. Unchanged: the
declare attackers step (flying on a creature that could block a flier,
menace on an attacker being declared), #7109's "can't be blocked" rule,
and a grant with any other keyword (first strike, trample, deathtouch,
protection). Haste is left out: it also lets a creature use a {T}
ability. 66 self rows that declared `combat_grant` with no keyword body
(Olivia's Dragoon, Cobalt Golem) now declare their keywords, so the rule
reads them.

**Tests.** `TestAnswersNowDeclarationOnlyGrantWaitsForNothingAfterBlocks`
(internal/legal) fails 9 of 12 cases on develop. With the rule but
without the bodies, Cobalt Golem's 3 after-blocks cases still fail.
Server-side only.

### Amendment of 2026-12-23 (#7373): a redirect matches your own trigger only when it has a target to move

**Problem.** #6523's clause matches any move whose target is the
viewer's own triggered ability on top of the stack. That is right for a
copy (Strionic Resonator) or a counter of your own, which change what
resolves. A redirect whose only slot declares `Redirects` (#6764:
Deflecting Swat, Misdirection, Divert, Bolt Bend) can also target any
trigger, but changing the targets of an item that has none does nothing
(CR 115.7). In passaudit13's 108 four-player games (develop
`a9711da6d`), Deflecting Swat was the only matched move in 78 idle stops
on a stack of the viewer's own items: its own Ragavan, Reckless
Fireweaver, Psychosis Crawler and Sword of the Animist triggers, none of
which targets.

**The rule.** A move aimed at the viewer's own top trigger matches
through #6523 unless that target slot only redirects and the trigger has
no target. A trigger with a target (Terror of the Peaks' damage) still
matches a redirect. Copies, counters, the source clause (#7052), the
Stella Lee clause and the copying-trigger clause (#6999) are unchanged.
The move otherwise keeps its own verdict: Deflecting Swat declares
`remove`, so it carries none and the own-stack carve-out (#323) passes.

**Tests.** `TestAnswersNowRedirectAtOwnUntargetedTriggerKeepsItsVerdict`
(internal/legal) fails without the change;
`TestAnswersNowRedirectAtOwnTargetedTriggerAnswersIt` and the #6523 and
#6999 tests pass. Server-side only, no fixture change.

#### Narrowed 2026-12-24 (#7812): only a target that is no longer legal

**Problem.** The viewer chose the targets of their own trigger as it went
on the stack (CR 603.3d), and with the trigger on top nothing has
changed since. A redirect then only picks again what they just picked.
In pass35's 64 four-player games (develop `e243a22fb`), Deflecting Swat
was the only matched move in 8 of the 13 false stops on a stack of only
the viewer's own items. Each one was under the viewer's own drain aimed
at a live opponent (Falkenrath Noble, Vengeful Bloodwitch, Vito, Thorn
of the Dusk Rose; seeds 7991000, 7991001 and 7997001), and the
heuristic cast Swat in none of them.

**The rule.** A target slot that only redirects matches the viewer's own
top trigger only when one of the trigger's targets is no longer legal
(`TargetStillLegalForEffect`, CR 608.2b). For example, the drained
player has lost, or the targeted creature has left the battlefield while
an opponent's response resolved. Then the trigger would do nothing for
that target, and a new legal target saves it. A trigger with no target
is the #7373 case and still keeps its own verdict. Copies, counters and
the other clauses are unchanged.

**Trade-off.** If an opponent pumps the trigger's target in response, the
target stays legal but may now be the worse pick, and the window passes
once their pump resolves. No such window came up in the 64 games, and
the hold-priority toggle covers it.

**Tests.** `TestAnswersNowRedirectAtOwnTriggerWithALegalTargetKeepsItsVerdict`
and `TestAnswersNowRedirectAtOwnTriggerAimedAtALiveCreatureKeepsItsVerdict`
(internal/legal) fail without the change. They replace #7373's
`TestAnswersNowRedirectAtOwnTargetedTriggerAnswersIt`.
`TestAnswersNowRedirectAtOwnTriggerWhosePlayerLostAnswersIt` and
`TestAnswersNowRedirectAtOwnTriggerWhoseCreatureIsGoneAnswersIt` pin the
case that still matches.

### Amendment of 2026-12-22 (#7279): a -1/-0 to every creature is a combat-only `prevent`

**Problem.** Fyndhorn Pollen's and Bone Flute's "All creatures get -1/-0
until end of turn" declared `remove` with a creature sweep of `minus 1`.
A `minus` sweep is -N/-N, so an opponent's activation read as a wipe of
every X/1 (CR 704.5f) and matched every saving row at the table, and the
heuristic priced the activation as that wipe. A -1/-0 changes no
toughness and kills nothing; it only lowers the damage creatures deal.
In the passaudit9 games (160 games on four-player cube and mixed-precon
tables) an opponent's Pollen activation held 95 idle matched stops.
passaudit9 tried `restrict` and dropped it: `restrict` matches every
opponent's spell for the row's own controller, which added 46 idle stops
for Pollen's controller.

**Decision.** Both rows declare `prevent` with
`Purpose.PreventsCombatDamageOnly` (#7251) and no sweep. Lowering every
creature's power is a partial fog, and it matters only in a combat that
involves the viewer: an opponent's activation matches nothing, and the
viewer's own row matches only where a combat makes `prevent` match. The
same -N/-0 spells (Marsh Gas, Hell Swarm, Lethargy Trap, Hydrolash, Ego
Erasure) are left as they are: an untargeted spell reaches unless it
declares `value` or a sweep (`untargetedSpellReaches`), so they need
their own change.

**Measured.** On the audit's K5 cube table (16 games, seeds
290500–290515, lockstep, rotation) Pollen's controller's idle stops held
by the Pollen row fell from 254 (no verdict) to 82, all in a combat that
involved them. Every game has the same winner. In 4 games the heuristic
no longer activates Pollen, which it had done 4 to 46 times a game as a
sweep; those games run 2 to 4 turns longer.

**Tests.** `TestAnswersNowOpponentsMinusPowerSweepHoldsNoSavingRow` and
`TestAnswersNowOwnMinusPowerSweepMatchesOnlyACombat` (internal/legal)
fail without the change; `TestCombatOnlyFogsDeclarePreventsCombatDamageOnly`
(internal/decks) lists both rows.

## Context

S13 shipped the per-step "stops" grid and a global `autoPassPriority`
toggle (ADR [0006](0006-priority-foundation.md)): auto-pass priority
through any step the viewer hasn't pinned, stop at every step they
have. S13.3 shipped `client/src/lib/timing.ts` — the legality
predicates (`canCastFromHand`, `canActivateAbility`, etc.) that
grey out hand cards the viewer can't play right now.

Four-player playtests exposed a rough edge the original design
didn't anticipate: **a stop means "don't skip this step," not "I
definitely have something to do here."** In practice the active
player gets stopped on their own upkeep with an empty hand, stopped
on combat steps with no creatures, and so on — a click per stop per
turn cycle, each of which adds up to a drumbeat of pointless
interactions in a 2–3 hour game.

## Decisions

### 1. The stops grid becomes an intent filter, not a gate

**Decision:** Add `gameplay.smartAutoPass: boolean` (schema v5;
default `true`). When on, the existing `autoPassPriority` effect in
`Game.svelte` folds in `hasAnyLegalResponse(snap, viewerID)`: if
the viewer holds priority on a stopped step but the legality
engine reports nothing legal, auto-pass anyway. The stops grid
still controls _where the player wants to consider stopping_; the
predicate decides whether there's actually anything to consider.

**Why a new setting instead of just changing behaviour:**

- Some players (especially sandbox testers) want every stop to
  hold open so they can think or fake plays that aren't in the
  catalog yet. Making this a toggle lets them opt out.
- Matches the pattern we used for the v2→v3 `autoPassPriority`
  re-default (ADR 0006 §3): ship the better default, give the
  holdouts a knob.

**Why default on:** the predicate is intentionally permissive
(see §3) so false-negative skips — the failure mode that would
eat a player's response — are rare. False-positive stops (the
flip side: stop when there was nothing to do) cost one extra
click and are self-explanatory. The ratio says on is the right
default.

### 2. The predicate lives in `client/src/lib/priority.ts`

**Decision:** `hasAnyLegalResponse(snap, viewerID, snapSeq?)` folds
the S13.3 timing helpers across the viewer's hand, command zone,
and viewer-controlled battlefield cards. Returns true as soon as
any predicate returns legal.

Memoised by `snap.seq` so repeat calls inside one snapshot window
(the autoPassPriority effect + any future UI consumer) don't
rescan the same state.

**Why a new module and not an extension of `timing.ts`:** scope
clarity. `timing.ts` is the per-action predicate layer
(card-in-hand vs. ability vs. pass). `priority.ts` is the
aggregate question "anything at all?" built on top. Keeping them
separate lets `timing.ts` stay focused on the grey-card UX and
`priority.ts` stay focused on the auto-pass UX without each
module's API growing tendrils into the other.

### 3. Predicate is conservative (false-positive-stop, not false-negative-skip)

**Decision:** Treat any viewer-controlled battlefield card as
"potentially has an activated ability" (via `canActivateAbility`,
which is the generic instant-speed gate). Treat any commander in
the command zone as castable via the same predicate as hand
cards.

**Why:**

- Skipping a priority window the player wanted is the bad
  outcome. The grey-card UX recovers from a false positive (you
  see the grey, you click pass); there's no recovery from a
  skipped window short of undo.
- We don't know per-card ability lists on the client — the
  server's effect catalog (S14) does, but the client doesn't
  carry that metadata on-wire. Treating every permanent as
  _potentially_ activatable keeps the predicate's false-negative
  rate near zero.

### 4. Mana affordability is out of scope (S13.6 ships without it)

**Decision:** `hasAnyLegalResponse` does **not** check whether the
viewer can afford the mana cost of any of their hand cards. A
player with a 7-drop and zero lands still counts as "has a legal
response" under this predicate.

**Why not:**

- Mana affordability requires the server's `/auto-tap-preview`
  endpoint (S15). Hitting it on every priority window for every
  card in hand, on every snapshot tick, is a perf cliff. The
  endpoint is designed for one-shot lookups, not hot-path
  scanning.
- The predicate's job is to skip _dead air_, not to divine
  intent. A player who can't afford their one sorcery usually
  still wants to see their upkeep land — if only to draw into
  something castable on the next priority window.

Future sprint (punted): a light affordance-precomputation on the
client that runs once per snapshot would let the predicate
tighten. Not shipping here.

### 5. Manual one-time stops (click-to-pin on phase icons)

**Decision:** `client/src/lib/priorityStops.ts` owns a Svelte store
of pinned `StepID`s. Clicking a priority-granting phase icon on the
PhaseDisplay track toggles that step in the set. When the auto-pass
effect sees a pinned step, it short-circuits before any other rule
(stops grid, smartAutoPass) — the cursor holds regardless. The pin
is consumed on the next snapshot step transition, so the next cycle
of that step is unpinned unless re-clicked.

**Precedence order (strongest first)** — amended by #526, which put the pin
above the autopass toggle of decision 6 as well:

1. Manual pin → hold (this decision).
2. `stepStops[step] === true` + `smartAutoPass=true` + predicate
   says "something to consider" → hold.
3. `stepStops[step] === true` + `smartAutoPass=false` → hold.
4. Everything else → auto-pass.

**Why manual stops override smartAutoPass:**
The whole point of a manual pin is "I want the cursor even though
the engine sees no reason for it." A player might want to think
about an upcoming line, fake a cast to bluff a counter, or
consider a play the catalog doesn't model yet (our coverage is
opt-in; lots of legal actions aren't predicate-visible). If
smartAutoPass could skip a pinned step, the affordance would be a
lie — so pins sit above the predicate in the hierarchy.

**Why priority-granting only:**
Untap and Cleanup don't grant priority (CR 502.4 / 514.3). Pinning
them would put a visible affordance on a step where the server
actively rejects `pass_priority`. `canManuallyStop(step)` gates
the toggle; the click handler no-ops on non-priority steps, and
the rendered icon shows a "no priority" tooltip so the missing
affordance is self-explanatory.

**Why one-time, not sticky:**
Sticky pins are the stops grid (persisted, persistent intent).
Manual pins are now-intent ("this cycle I want to see declare
attackers"). Sticky would duplicate the grid with worse ergonomics
(no Settings UI to unpin) and risk "I pinned this days ago and
forgot" stuck-cursor incidents. One-time consume on step
transition matches the feature as described and keeps state
disposable.

**Why not persisted across reloads:**
The store is process-scoped — a reload drops all pins. Consistent
with one-time semantics (a reload is a stronger signal than a step
transition), and anyone who reloads mid-game probably wants the
default stops behaviour to reassert.

### 6. Pared-down priority toolbar: just `next` + `autopass`

**Decision:** Replace the (pre-S13.6) six-button priority toolbar
(next step / pass priority / ⇥ pass step / → next stop / pass
until end of turn / pass turn) with two controls that live inside
the PhaseDisplay box itself, below the priority pills:

- **`next`** — fires a single `pass_priority`. Labelled "next"
  because the meaningful action is "move to the next priority
  window," not "pass [the thing I have]."
- **`autopass`** — a session toggle (not a one-shot). When on,
  the auto-pass `$effect` ignores every gate (stops grid,
  smartAutoPass predicate, ~~manual pins~~, `settings.autoPassPriority`)
  and fires `pass_priority` on every snapshot where the viewer
  holds priority. Persists until clicked off or reload.
  **Amended (#526): manual pins are no longer among the gates it
  ignores** — see the amendment near the top of this ADR.

`pass turn` (active-player-only whole-turn skip) and `undo` stay in
the Game.svelte toolbar — they're not priority passes, and they
belong with the other table-wide shortcuts.

**Why the toolbar got pared down:**
The intelligent auto-pass system (stops grid + smartAutoPass +
manual pins) makes the batch-pass buttons redundant — the cursor
advances to the next configured stop automatically. The only thing
a player needs a button for is the two extreme cases: "one more
step please" (`next`) and "I'm out, stop asking" (`autopass`).

**Why autopass lives inside PhaseDisplay (not the main toolbar):**
The priority pills + phase track + step label are the information
context; the two buttons are actions against that context. Keeping
them in the same visual box trims eye-travel and makes the widget
self-contained. Game.svelte's main toolbar stays focused on
one-shot game actions (draw, untap all, shuffle, life, pass turn,
undo) that aren't priority-specific.

**Why autopass must only fire when the viewer holds priority:**
The first iteration of autopass was a `passToEnd`-style loop that
bashed `pass_priority` until the step hit cleanup. That loop
didn't check `viewerHasPriority` between sends — during an
opponent's turn, priority rotates off the viewer, and every
subsequent send was rejected with `bad_request: you do not hold
priority`. The toggle form sidesteps this: the `$effect` fires
only when `viewerHasPriority` is true, so opponents' turns don't
generate rejection spam.

### 7. Autopass safety belt (`autopassPersistThroughTurns: false`)

**Decision:** The autopass toggle auto-clears the first time the
cursor enters the viewer's own `precombat_main` step — preventing
the nightmare case where a forgotten autopass skips your own turn.
A new gameplay setting `autopassPersistThroughTurns` (default
`false`, schema v6) is the opt-out: flip it on to keep autopass
engaged indefinitely. Labelled DANGER in the Settings UI with
explicit warning copy ("WARNING: ENABLING THIS SETTING MAY CAUSE
YOU TO SKIP YOUR OWN TURN").

**Why the safety is default on:**
The autopass toggle is tempting to leave on across turns ("I'll
turn it off when it matters"), but the failure mode — losing your
entire main phase to a one-click-forgot — is much worse than the
inconvenience of having to re-click autopass each rotation.
Default-on safety puts the sharp edge behind an explicit opt-in.

**Why precombat_main (not earlier):**
A paranoid reading would clear autopass on the viewer's untap
step, but that's premature: most players actively want autopass to
carry them through their own upkeep and draw steps when they're
tapped out and nothing is happening. The one step that almost
universally matters is precombat_main — that's where you cast
things. Disabling there is the minimum-surprise default.

**Why a danger label (not just a toggle):**
The opt-in doesn't merely change UX — it changes whether the
player can lose a turn to a forgotten UI state. Danger styling
(amber border, WARNING copy in caps) matches how other
minefield-adjacent settings are marked in similar projects. The
cost of over-warning a rare "I know what I'm doing" case is low;
the cost of a player flipping the toggle without noticing is a
missed turn.

## Consequences

### Good

- A four-player turn cycle where nobody has anything to respond
  with auto-walks from Untap to Untap with exactly the clicks
  players intentionally made — no drumbeat of pointless passes.
- The predicate surface is tiny (one function, one cache) and
  trivially extensible. When S13.5 visibility tightens, we can
  refine the opponent-legality questions; when S15-derived mana
  affordability is worth precomputing, we can fold it in.

### Tradeoffs

- False-positive-stop: the viewer controls _any_ permanent →
  `hasAnyLegalResponse` returns true. In Commander that's almost
  every mid-game priority window. Practically this means
  smart-auto-pass shines in empty-board and empty-hand scenarios
  (turn 1, board-wiped mid-game, etc.) and is a gentle no-op
  once players are established. That's fine — the frustration it
  addresses is precisely the empty-state drumbeat.
- Server-side authority: smart-auto-pass dispatches real
  `pass_priority` actions. If the client's predicate diverges
  from the server's legality model (e.g. an unshipped split-
  second effect that the server enforces but the client doesn't
  surface), the client might auto-pass through a priority window
  the server would have given the viewer anyway. Mitigation: the
  server's action dispatcher is authoritative — the worst case is
  the exact same "viewer had the chance, nothing happened" state
  you'd get by clicking pass by hand.

### Not done

- ~~**Opponent "thinking" indicator.** Accurate telegraph of
  "opponent can respond" requires their full hand / board
  visibility, which S13.5 doesn't grant across seats. Future
  sprint.~~ Resolved by #1307: the chip shows a hold, not
  whether the hold is real. See "'Considering a response…'" in the
  #1307 amendment.
- **Triggered-ability responses.** S19 will auto-fire catalog
  triggers; predicate doesn't consider them since they aren't
  the viewer's action to dispatch.
- **Mana affordability.** Out of scope per §4.
- **Per-player granularity on the smartAutoPass toggle.** Global
  for now; split if users ask.

### Amendment of 2026-12-22 (#7311): an extra-combat grant matches only your own combat

**Problem.** Najeela, the Blade-Blossom's "{W}{U}{B}{R}{G}: Untap all
attacking creatures. They gain trample, lifelink, and haste until end of
turn. After this phase, there is an additional combat phase. Activate
only during combat." declared a bare `combat_grant`, which matches any
combat that involves the viewer. Only the active player's creatures
attack (CR 506.2), so in an opponent's combat the row untaps that
opponent's attackers, gives them the keywords, and gives that opponent
the extra combat. passaudit11 counted 154 idle stops on the row in 96
games, 48 of them in an opponent's attack.

**The rule.** The row now declares its extra combat (`extra_combat: 1`).
An activated row that declares `combat_grant` and an extra combat
matches `combat_grant` only on the viewer's own turn. In the viewer's own
combat it matches as before.

**Given up.** Nothing: in an opponent's combat the row only helps that
opponent. Every other `combat_grant` row is unchanged (no other activated
row declares an extra combat).

**Tests.** `TestAnswersNowExtraCombatGrantMatchesOnlyTheSeatsOwnCombat`
and `TestAnswersNowNajeelaInAnOpponentsCombat` (internal/legal) fail
without the change. Server-side only.

### Amendment of 2026-12-23 (#7391): "target creature can't be blocked" matches only your attacker before blocks

**Problem.** About 80 catalog rows and spells are built from
`effects.CantBeBlockedUntilEOT(slot, 0, 0)` alone: Thassa, God of the
Sea's "{1}{U}: Target creature you control can't be blocked this turn",
Higure, the Still Wind, Merfolk Sovereign, Rogue's Passage, Deepfathom
Skulker. Most declare no kind, so they kept the targeted class and
stopped the viewer under every opponent's item, in their upkeep and draw
step and at every opponent's end step; through #7132 they also matched
the viewer's own attacker after blockers were declared. Infiltrate,
Teleport and Key to the City declare `combat_grant` on the same body,
which matched every combat that involves the viewer, an attack on them
included. passaudit14 counted 80 idle stops held only by such rows in
108 games.

**The rule.** A cast or activation whose purpose is that clause and
nothing else (no kind or only `combat_grant`, every target clause a
benefit until end of turn whose pump is `cant_be_blocked` alone, no other
field) carries `answers_now: true` only in the declare attackers step
when it targets one of the viewer's attacking creatures, and `false`
everywhere else. Evasion is checked as blockers are declared (CR 509.1b)
and a blocked creature stays blocked (CR 509.1h), so after blocks, on a
creature that isn't attacking, and in an attack on the viewer the grant
changes nothing. With only the viewer's own items on the stack it is
`false` there too: the viewer gets priority again in the step once they
resolve (CR 117.3b), as #7166 reads the viewer's own items. At the viewer's own beginning of combat with no
opponent's item on the stack it keeps no verdict, as the owner decided
on 2026-10-31 for animate and `combat_grant` moves. This is #7109's rule
for "this creature can't be blocked", extended to the targeted form.

**Given up.** Nothing a player could use: a move that also pumps, grants
a keyword, draws, or sacrifices something as a cost keeps its kinds
(Taigam's Strike's "+2/+0 and can't be blocked" still matches as a pump).
Manual priority and the stops grid are unchanged.

**Tests.** `TestAnswersNowTargetedEvasionOnlyInYourDeclareAttackers`
(internal/legal) pins Thassa and Infiltrate in your attack before and
after blocks (and before blocks under your own trigger and under an
opponent's ability), in an attack on you, under an opponent's Murder, at an
opponent's end step and at your own beginning of combat; it fails
without the change. `TestAnswersNowTargetedEvasionWithMoreKeepsItsVerdict`
pins the pump case. Server-side only.

### Amendment of 2026-12-23 (#7416): a redirect answers only an opponent's item that targets you or yours

**Problem.** Spellskite's "{U/P}: Change a target of target spell or
ability to this creature" declared nothing. Its move targets a stack
item, so every reader classed it as a counter (`targets_stack`), and it
stopped the seat under every spell and ability on the stack. pass19's
audit (72 four-player games on six new tables, seeds 1910000 + 100·t + g)
counted 242 idle stops held by it alone: under an opponent's untargeted
Treasure, counter and draw triggers, on stacks of the seat's own items,
and under the seat's own Spellskite activation, which the next move
offered to retarget. Changing the targets of an item with no targets
changes nothing (CR 115.7, and the card's 2020-08-07 ruling), and moving
an opponent's spell off another opponent's permanent saves nothing of
the seat's.

**Decision.** Spellskite's row declares its slot a redirect
(`RedirectsTarget(0)`) and `protect`. A cast or activation that carries a
verdict and whose every target on the stack only redirects its pick
(`slotOnlyRedirects`, #7373) is read by those picks, not as a counter
(`redirectVerdict`): `answers_now` is true when one of them is an
opponent's item that targets the seat, a permanent the seat controls, or
a spell or ability the seat controls (`oppTargetsYours`, read with the
stack) and no item of the seat's on the stack already targets it
(`ownAims`: a second Spellskite activation at the spell the first is
moving adds nothing), and false otherwise. #6523's own-trigger clause still applies on
top of it, as #7373 narrowed it. A move with no verdict is unchanged: the
redirect spells that declare `remove` (Deflecting Swat, Misdirection,
Bolt Bend and the rest) keep today's windows by Q1.

**Tests.** `answer_window_spellskite_redirect_test.go` (internal/legal):
an opponent's Murder at your creature and Bolt at you (true), a Murder at
another player's creature and an untargeted trigger (false), and your own
Spellskite activation on top of an opponent's Murder (false at the
activation and at the Murder). All five fail without the change.
Server-side only; the smart-pass agreement fixture holds no such frame
and is unchanged.

### Amendment of 2026-12-23 (#7396): indestructible answers only a removal that could destroy, and a Saves row only its class

**Problem.** `readStack` matched every saving kind when an opponent's
item targeted a permanent the seat controls, whatever the item does. So
an indestructible or regeneration row (`survive`) stopped the seat under
an exile, a bounce, a steal or a shuffle, none of which it can stop:
indestructible stops only destruction and lethal damage (CR 702.12b,
704.5g), and a regeneration shield replaces only a destruction
(CR 701.19a). A row's declared `Purpose.Saves` class was never read
either, so Selfless Spirit ("creatures you control") stopped the seat for
an Abrade aimed at an artifact. passaudit14 counted about 12 such idle
stops in 108 games (Flawless Maneuver under Swords to Plowshares and
Chaos Warp, Selfless Spirit under Abrade at Embercleave, Ainok Strike
Leader under Coercive Recruiter, Mortivore under Tear Asunder).

**Decision.** The engine declares how a targeted clause removes only in
places, so the item is read from its Oracle text, as #7334 reads an item
that targets a player (`stackEntryText`: an ability's own printed clause
first, otherwise the card's text from the server's card database). An
opponent's item aimed at a permanent of the seat's matches `survive`
only when its targeting clause destroys, deals damage, cuts toughness,
fights or sets a toughness (`survivableTarget`), or when the text can't
be read (no text, a hidden or granted source, a copy, no clause with
"target"): a missed response costs the player more than an extra stop.
Protect, pump, prevent and sac_outlet match as before, so a sacrifice
outlet or a protection row still answers an exile. An activated row that
declares `Saves` matches `survive` through targets only when one of the
targets indestructible could save is the row's own source or in its
class (`savesATarget`; `Saves.Matches` is an upper bound, so a permanent
outside it is certainly not covered). When `survive` also matches
through a sweep, an edict or a combat that involves the seat
(`surviveWide`), the class is not read. A cast declares no class
(`Saves` is refused off an activated row), so Flawless Maneuver is
narrowed by the mechanism only.

**Measured.** `boteval arena --autopass` with the card database
installed as the server installs it: 72 four-player all-heuristic games
on six new mixed tables, seeds 2110000 + 100·t + g, `rollup/s75-50`
against the same plus this change. Every game had the same winner on the
same turn; false stops 3,616 → 3,615 (Ainok Strike Leader under Oblivion
Stone's fate counter, seed 2110201, turn 5) and missed answers 186 → 186.
The windows passaudit14 found are rare on these tables; the tests pin
them.

**Tests.** `answer_window_survive_target_test.go` (internal/legal):
Selfless Spirit and Flawless Maneuver under Swords to Plowshares and
Chaos Warp (false), under Murder, a -3/-3, Abrade at a creature and an
unknown or textless spell (true); Selfless Spirit under Abrade at an
artifact (false; Flawless Maneuver true), under Coercive Recruiter's
steal trigger (false), under an exile beside an untargeted sorcery
(true) and under an exile at a creature beside a destroy at an artifact
(false). The Swords, Chaos Warp, artifact-class, steal and last cases
fail without the change. Server-side only; the smart-pass agreement
fixture holds no such frame and is unchanged.

### Amendment of 2026-12-23 (#7434): under your own trigger, only a play it changes or loses holds

**Problem.** With only the viewer's own items on the stack, smart
auto-pass passes (#323), except when the viewer's own trigger is on top
and a move carries `answers_now: true` (#6523, and the owner's rule of
2026-12-18 on #6999: "you hold a play it would change or lose"). The
server's verdict there was still the window's, so a move that matched
only through the combat also carried `true` and held the carve-out under
every attack trigger of the viewer's own: Boros Reckoner's first strike
while it attacks, a sacrifice outlet while the viewer's creature is
blocked, a manland in the viewer's own declare attackers step. None of
those is a play the trigger changes or loses. Once it resolves the
viewer gets priority again in the same step (CR 117.3b, 117.4), where the
same combat still matches the move. pass21's audit (72 four-player
games on six new tables, seeds 2110000 + 100·t + g) counted 24 such
stops; Boros Reckoner's under the viewer's own Frontier Warmonger
triggers were 11 of them.

**Decision.** With a triggered ability the seat controls on top of the
stack and no opponent's item anywhere on it (`ownTopOnly`), a cast,
activation or mana move whose verdict is true only through the window,
not through one of #6999's clauses (`ownTriggerVerdict`), carries
`answers_now: false` (`ownTopHold`). A trigger that targets a permanent
the seat controls, or that targets no permanent and declares a sweep
reaching the seat or an edict (`ownTriggerThreatens`), keeps every
verdict, since a save from it is lost once it resolves (a target picked
under a clause declared `Beneficial` is no threat: see the amendment of
2026-12-24, #7822). With an
opponent's item on the stack, or the viewer's own spell on top, nothing
changes. Two `TestAnswersNowByKind` cases that #7166 wrote ("your attack,
with your own attack trigger on the stack" and "an attack on you, with
your own trigger on the stack") pinned pump, combat_grant, animate and
makes_blocker as true there; they now expect false. Those kinds still
match in the same step once the trigger resolves, as #7111 and #7166
keep them.

**Measured.** `boteval arena --autopass` with the card database
installed, the same 72 games, `rollup/s75-50` against the same plus this
change: every game had the same winner on the same turn. Stops on a stack
of only the viewer's own items went 44 → 20, and the false stops among
them 42 → 19; all false stops 3,616 → 3,593. Missed answers went 186 →
187: an undeclared Laser Screwdriver activation (no verdict) under the
viewer's own Frontier Warmonger trigger (seed 2110205, turn 8), held
before only by Boros Reckoner's stop, and still offered in the same step
once the trigger resolves. Strionic Resonator's and Deepfathom Skulker's
stops under the viewer's own triggers are unchanged.

**Tests.** `answer_window_own_top_hold_test.go` (internal/legal): a
first-strike grant on the viewer's attacker is true with the stack
empty and false under the viewer's own attack trigger (fails without the
change), true under the viewer's own trigger over an opponent's, and
true under the viewer's own trigger aimed at that attacker. The two
`TestAnswersNowByKind` cases above fail without the change. Server-side
only; the smart-pass agreement fixture holds no such frame and is
unchanged.

### Amendment of 2026-12-23 (#7417): a ritual doesn't stop you where its mana is lost

**Problem.** #2877 kept the stop for a value instant at every combat step
and end step with an empty stack, because casting Opt at end of turn is a
real play. A ritual (Dark Ritual, Desperate Ritual, High Tide) declares
`value` too, and its mana empties as the step ends (CR 106.4). pass19
counted 201 stops in 72 games where rituals were the only response on
offer and the bot did nothing.

**Owner decision (2026-12-23).** Smart auto-pass doesn't stop for them
there.

**Decision.** A spell whose whole effect is mana for its controller this
turn declares `Purpose.ManaOnly` beside exactly `value`
(`TestRitualsDeclareManaOnly` lists them). Its cast carries
`answers_now: false` with nothing on the stack, outside the seat's own
main phases (`manaIdle`). It keeps no verdict, as before:

- in the seat's own main phases;
- with anything on the stack, where #2877's `value_only` already covers
  an opponent's item;
- while something keeps the seat's unspent mana (Upwelling, Omnath,
  Kruphix).

A spell that does anything else (Manamorphose draws, Spoils of Evil gains
life) and a ritual that sacrifices a creature (Culling the Weak, which is
an outlet) are unchanged.

**Consequence.** Smart auto-pass can now pass a window where the ritual
would have paid for something the seat can't afford without it: a flash
creature at an opponent's end step, or a firebreathing row in combat. The
second spell isn't a legal move until the mana is there, so the server
offers nothing that would hold the window. A player planning that turns
smart auto-pass off first. The same goes for casting a ritual only to
trigger something ("whenever you cast an instant").

**Tests.** `TestAnswersNowARitualWhereItsManaIsLost` (internal/legal)
fails without the change and pins Opt beside it. No client change: the
browser already reads `answers_now: false` as no response.

### Amendment of 2026-12-23 (#7547): your own end step over hand size holds foretell and suspend too

**Problem.** Foretell is legal any time you have priority during your turn
(CR 702.143a), so also at your own end step, where it keeps a card the
cleanup discard (CR 514.1) could take. Smart auto-pass passed that step at
the default settings: the server sent no verdict on a special action, and
both readers classed it by #2861's category alone, which is off by default.

**The rule.** In the #7048 window (the viewer's own end step, nothing on the
stack, a hand over the maximum), a foretell or a suspend of a card in that
hand carries `answers_now: true`
(`answerWindow.handSizeSpecialActionVerdict`, internal/legal). Suspend is
legal there only when the card could be cast then (CR 702.62a), such as an
instant. Plot never is (CR 702.170a, main phase only). No other special
action gets a verdict. Circling Vultures' discard (CR 116.2e) does not,
because it loses the card as the cleanup step would.

**What it changes in #2861.** `answers_now: true` replaces the category, as
it replaces the flags on every other move (#4734): the browser and the MCP
seat count a special action the server marks as a response. In the browser
it needs "abilities" or "other special actions" switched on; the first is on
by default. A special action without the mark keeps #2861's class, in every
window.

**Fixture and tests.** `smart_pass_agreement.json` gains
`own_end_step_over_hand_size_foretell` ("stop") and
`own_end_step_at_hand_size_foretell` ("pass"), appended.
`TestAnswersNowForetellAtYourOwnEndStepOverYourHandSize` (internal/legal),
`TestSmartPassReadsAnswersNowOnASpecialAction` (internal/mcpseat) and
`responseWindow.test.ts` pin the three sides.

### Amendment of 2026-12-23 (#7467): a counter aimed only at your own spell answers no opponent

With an opponent's item on the stack, a cast or activation whose every
target is a spell or ability the viewer controls now carries
`answers_now: false` (`ownStackOnlyVerdict`), whatever it declares. A
counterspell declares `remove`, which keeps no verdict (Q1), so the
client read its `targets_stack` as a response, and Negate stopped its
holder under an opponent's Consecrated Sphinx trigger when its only
legal target was the holder's own Enter the Enigma below it. Countering
your own spell answers nothing the opponent did, and with the viewer's
own items alone on the stack the client already passes (#4186). This is
the shape of #7299, where a removal aimed only at the viewer's own
unblocked attacker became false.

These keep the verdict they had:

- a target that an opponent's item targets: Remand, or a copy of your
  spell under an opponent's Counterspell, saves it;
- a slot declaring `Copies` or `Redirects` (#6999's copy clause, #7416's
  redirects);
- #6523's own-trigger clauses, which are laid over this one, so a
  Stifle of your own trigger on top keeps its match;
- a move with any other target;
- a stack of only the viewer's own items.

**Measured.** `boteval arena --autopass`: 48 four-player all-heuristic
games on four instant-heavy curated tables, seeds 7530000 + 100·t + g,
lockstep, rotation, turn budget 60, `--block-grace 0`, on `rollup/s75-53`
against the same plus this change. All 48 games had the same winner on
the same turn. Stops held only by moves aimed at the viewer's own
items, under an opponent's item, went 86 → 2; the bot acted in none of
them. All stops went 12,896 → 12,812, false stops 4,122 → 4,038, and
missed answers stayed at 93.

**Tests.** `answer_window_own_stack_counter_test.go` (internal/legal):
Counterspell at your own Divination is false under an opponent's
trigger and over an opponent's Grizzly Bears, and a counter row that
declares a kind is false there too. All three fail without the change.
These keep their verdict: Counterspell at the opponent's spell and at
your Divination under an opponent's Counterspell (no verdict), your
Divination alone on the stack (no verdict), and a copy row at your
Divination (true). The change is server-side only, and the smart-pass
agreement fixture is unchanged.

### Amendment of 2026-12-23 (#7543): your own end step over hand size holds cycling and channel too

**Problem.** The #7048 amendment matched a cast from a hand over its
maximum at the viewer's own empty end step, and left every activation
unchanged. Cycling, typecycling and channel are abilities activated from
that same hand whose cost discards the card itself. The cleanup step's
discard (CR 514.1) can take that card, and cycling it first turns it into
a new card with mana that would otherwise go unused. Smart auto-pass
passed the step at the default settings, because cycling declares `value`
and carries no verdict.

**The rule.** In the #7048 window (the viewer's own end step, nothing on
the stack, a hand over the maximum as `EffectiveMaxHandSizeLocked` folds
it), an ability activated from that hand whose cost discards or exiles
its own card carries `answers_now: true`
(`answerWindow.handSizeActivationVerdict`, internal/legal). These are
unchanged: an ability activated from the hand that keeps its card there,
every activation from another zone, every mana ability, and every window
#7048 leaves alone. Foretell, a special action from the same hand, is not
covered here (#7547).

**Fixture and tests.** `smart_pass_agreement.json` gains
`own_end_step_over_hand_size_cycling` ("stop"), appended so the earlier
frames are byte-identical. `TestAnswersNowCyclingAtYourOwnEndStepOverYourHandSize`
and `TestAnswersNowOverHandSizeLeavesOtherActivationsAlone` (internal/legal)
pin the window and what it leaves out. The client and the MCP seat need
no change: an activation with `answers_now: true` is a response.

### Amendment of 2026-12-23 (#7229): saving rows also wait for blocks under an opponent's harmless item

**Problem.** After #7111 and #7166, any opponent's item on the stack in
the declare attackers step still made the combat match `sac_outlet`,
`survive`, `protect` and `prevent`, whatever the item did. Attack triggers
are everywhere in four-player Commander (Combat Calligrapher, Hakbal,
Martial Impetus, Goldspan Dragon), so each one stopped every player in the
fight for a sacrifice outlet or a prevent spell before anything could be
blocked. In pass10's 144 four-player precon games that was the largest
single window: 218 idle matched stops, 74 of them held only by saving rows.
passaudit13 counted 122 more in 108 games, held by one Captain America,
Unbowed under Authority of the Consuls triggers.

**Decision (owner, 2026-12-22): "skip harmless".** In declare attackers the
combat adds none of the four kinds (`beforeBlocksIdle`), whatever is on the
stack. An opponent's item that doesn't threaten the viewer leaves them
unmatched, as an empty stack (#7111) and the viewer's own items (#7166)
already do. An item that does still matches them through the stack reading
(`readStack`), as in any other step: one that targets the viewer's
permanent and does it harm (#7357), or targets the viewer (#7334), an
untargeted instant or sorcery that could reach them, a sweep or an edict.
What `readStack` narrows now holds before blocks as well: a goad aimed at
the viewer's creature, or an exile for a `survive` row (#7396), used to be
matched there by the combat. Unchanged: everything #7111 left unchanged, the
declare blockers and first-strike damage steps, and a counter's match.

**A fog before blocks.** #7251 let a combat-only prevention (Fog, Spore
Frog) match in declare attackers while any opponent's item was on the
stack, and pinned it with an opponent's Murder on the viewer's creature.
That match now ends too. The Murder threatens the viewer, but a match needs
an answer to the threat, and by #7251 a fog answers no item on the stack.
The combat was its only reason to stop, and #7111 already holds that the
combat is no reason to stop for `prevent` before blocks. Keeping the match
would stop the viewer under a Murder for a spell that can't answer it,
while the same attack with an empty stack passes. Nothing is lost: declare
blockers matches the fog before any combat damage is dealt (CR 509.2,
510.1). A prevention that reaches other damage keeps its match under the
Murder.

**Given up.** A sacrifice or a fog before blocks in answer to a harmless
attack trigger, which the declare blockers step offers again. A player who
wants that window pins it on the phase track or ticks the step, as #7111
records.

**Tests.** `TestAnswersNowByKind`'s "an attack on you, with the attacker's
trigger on the stack" and "your attack, with your own trigger over an
opponent's", the declare attackers Murder case of
`TestCombatFogStillMatchesCombat`, and the 3376a15c frame
`3376a15c_smaug_trigger_at_bot1_attack_on_seat` (Smaug's trigger aimed at
another player during an attack on the seat) pinned the old match; they
now expect none, and fail without the change. Four new cases pin what
stays: the attacker's trigger aimed at the viewer's creature, a Murder on
it, an untargeted instant and an edict trigger. `smart_pass_agreement.json`
was regenerated for the Smaug frame, which now passes. Server-side only:
the browser and the MCP seat read `answers_now`.

### Amendment of 2026-12-24 (#7917, #7918): a phase-out, an untap and an ability's chosen mode do your permanent no harm

**The problem.** #7357's reading (`harmlessToItsTarget`) knew a goad, a
tap, a stun counter, "can't attack or block", removal from combat and a
flood counter. It read an opponent's ability by its whole printed line. So
Teferi, Master of Time's −3 ("Target creature you don't control phases
out.") aimed at the viewer's creature matched every saving kind, and a
sacrifice outlet held the stop (#7917). Lost Jitte's activation read as all
three of its modes behind a "choose one —" no clause knows, whichever mode
was chosen (#7918).

**The rule.** This applies the owner's #7357 decision of 2026-12-23 ("no
harm you can save it from"):
- A phase-out of the target is harmless. A phased-out permanent is treated
  as though it doesn't exist until it phases back in, unchanged (CR 702.26),
  as a tapped one is still there.
- An untap of the target is harmless too.
- An activated or triggered ability with exactly one chosen mode is read by
  that mode's oracle bullet (`StackItem.ModeLabels`), not by its whole line.
  A spell keeps its whole text, which can hold lines beside its modes, and
  an item with several chosen modes, a copy, a granted ability or a hidden
  source keeps the match as before.

A phase-out or an untap followed by a clause that harms, or by one the
reader doesn't know, keeps the match.

**Measured.** pass39's audit, 96 four-seat all-heuristic games with `boteval arena
--autopass` (seeds 3900000 + 1000·t + g, t = 0–11, g = 0–7; twelve tables
listed on #7917), lockstep, rotation, `--block-grace 0`, turn budget 60.
The build was develop `5bcac2861` with the then-queued smart-pass branches
merged, compared before and after the change. All 96 games are identical.
Stops went 29,048 → 29,039 and false stops 7,503 → 7,494 (matched
1,151 → 1,142), out of 220,281 windows. Missed answers stayed 292 → 292
and bot responses 1,343 → 1,343. The 9 are #7917's seven Teferi −3 stops
and #7918's two Lost Jitte stops.

**Tests.** `TestTargetOnYourPermanentReadsWhatTheItemDoes` gains a
phase-out, "up to two" phase-out, and two controls (a phase-out then damage,
a phase-out then an unknown clause). The new
`TestTargetOnYourPermanentReadsTheChosenMode` covers Lost Jitte's
can't-block and untap modes, a tap mode, a destroy mode, two modes and an
item with no mode spec. The harmless cases fail without the change.
`game.StackItem.SetModeSpecForTest` lets the test build the item.
Server-side only: the browser and the MCP seat read `answers_now`.

### Amendment of 2026-12-23 (#7173): a threat waits until no harmless opponent's item sits above it

**Problem.** The stack reading reads every opponent's item, not only the
top one, so a threat anywhere in the stack matched the saving kinds. A
spell cast into a table of "whenever a player casts" triggers (Veyran,
Young Pyromancer, Ms. Bumbleflower, prowess) has those triggers above it,
and they resolve one at a time. Each resolution gave the viewer priority
again with the same threat underneath, so smart auto-pass stopped once per
trigger for the same sacrifice outlet or shield. In passaudit6's 216 games
129 such idle stops formed 65 chains, so 64 were repeats (Pongify under ten
Dragon Elemental and Veyran triggers with Riot Control held: 18 stops in
one chain).

**Decision (owner, 2026-12-22, option 2).** An opponent's item matches
through what it threatens only while no opponent's item that threatens
nothing sits above it, by `StackItem.Seq` (`readStack`). Cast triggers go on
the stack above the spell before anyone gets priority (CR 117.5, 603.3), so
the viewer first stops for the threat once the harmless items above it have
resolved and it is on top. A threatening item above it matches as its own
item, so it still stops the viewer. The viewer's own items bury nothing.

An item threatens nothing when it matches no saving kind: an untargeted
trigger that declares no sweep or edict, a permanent spell, an item aimed at
another player's things, and what #7334, #7357 and #7375 read as harmless (a
draw, a goad, an opponent's own Flawless Maneuver). The legacy "goad ends"
trigger (#7228) is read as nothing, so it buries nothing either.

What waits is everything the threat matched: the saving kinds, owner answer
4 on the creature it targets, a self pump whose creature it targets or could
sweep (#7194, #7227), the targets `survive` reads (#7396), and a redirect
that would move it (Spellskite, #7416), which answers the threat rather than
the stack. Unchanged: `restrict` and `graveyard`, a counterspell's "an
opponent's item on the stack", the combat's own matches, and an item with no
`Seq` (a snapshot older than the field), which keeps the old reading.

**Given up.** Answering before the triggers above the threat resolve, for
example before a prowess pump lands on the creature a Pongify targets. The
play is not lost: every player gets priority again before the threat itself
resolves (CR 117.4), and passaudit6's replay offered every one of those moves
at a later stop. Option 3 (stop once per threat) needs state across windows,
which the per-enumeration reading does not keep.

**Measured.** `boteval arena --autopass`, 12 four-player all-heuristic
games on one precon table (lcc-blood-rites, blc-family-matters,
otc-quick-draw, mkc-blame-game; seeds 7229000–7229011, lockstep, rotation,
no Oracle text database): a small sample. Every game had the same winner on
the same turn. Develop, then with #7229, then with this change too: stops
2,518 → 2,462 → 2,457; false stops 571 → 515 → 510; missed answers 12 → 12
→ 12. This change's five were all on an opponent's ability.

**Tests.** `answer_window_buried_threat_test.go` (internal/legal): Murder,
Wrath of God and Lightning Bolt under one or three harmless triggers, under
a goad and under a Flawless Maneuver; a threatening trigger under a harmless
one; the self-sacrifice, self-pump and Spellskite rows. Those fail without
the change. The same file pins what still matches: the threat alone, over a
trigger, under the viewer's own trigger, under a threatening trigger, under a
goad-ends trigger, a second threat on top, and an item with no `Seq`.
Server-side only; the smart-pass agreement fixture holds no such frame and is
unchanged.

### Amendment of 2026-12-24 (#7852): on an opponent's turn, the combat waits under their harmless item

On an opponent's turn, while an opponent's item is on the stack and none
of the opponents' items whose threat counts now (`readStack`'s
`threats`, as #7173 above holds them back) matches a saving kind on its
own, a combat that involves the seat matches nothing
(`combatWaitsForStack`, `answer_window_combat_waits.go`). `readCombat`
matched the combat kinds whatever was on the stack, so a move matched
only by the combat stopped the seat under each of an opponent's attack
triggers and again on the empty stack. pass37's audit (64 four-seat
games on develop `f3af525c1`, seeds 3700000 + 1000·t + g) saw
Trostani, Selesnya's Voice's populate hold 30 such stops under Sun
Titan's and Beastmaster Ascension's triggers, and Filigree Racer,
Yawgmoth, Vault of the Archangel and Wan Shi Tong more.

The empty-stack window always follows: an item resolves only after
every player passes in succession with it on top, the active player
gets priority again in the same step (CR 117.3b, 117.4, 608.1), and the
step ends only when everyone passes with the stack empty (CR 500.2). The
same combat matches the same move there. This is #7434's reading of the
seat's own trigger on top, applied to an opponent's item that threatens
nothing of the seat's.

Still matched under such an item: everything the stack itself matches
(a counter, restrict, graveyard), an opponent's item that threatens the
seat (a target on its creature, a sweep, an edict: the combat's matches
stay too, since a save is lost once it resolves), and every move with
no verdict, which the client counts as a response under any opponent's
item (removal, Q1). The seat's own turn is unchanged. The change is
server-side only, and the smart-pass agreement fixture is unchanged.

### Amendment of 2026-12-24 (#7924): on your own turn, the combat waits under an opponent's harmless item on top

**Owner decision (2026-12-25): yes, drop the first stop.** An item that
does threaten the seat still stops it, and so does the empty stack that
follows. This narrows #7859, under which an opponent's item always stopped
the seat once it was on top: `TestAnswersNowOwnTriggerOverAnOpponentsItem`
now expects the combat to wait for the empty stack.

#7852's reading above now holds on the seat's own turn too, when the top
of the stack is an opponent's item. In the seat's own declare attackers or
declare blockers step, while an opponent's item that threatens nothing of
the seat's is on top, the combat matches nothing, and a ninjutsu
activation waits with it (`ninjutsuVerdict` reads `combatWaits`). The CR
gives the same guarantee on this turn. Once the item resolves, the seat,
as the active player, gets priority first in the same step (CR 117.3b),
and the step ends only when everyone passes with the stack empty. pass39's
audit (96 four-seat games, seeds 3900000 + 1000·t + g, listed on #7917)
saw 10 such matched stops in the seat's own combat under Woe Strider's scry,
Spawning Pit's charge, Sakura-Tribe Elder's sacrifice and Laurine's goad.
They were held by ninjutsu, Ink-Eyes' regeneration and Pongify at a
blocker, and the bot took none of them.

Unchanged: the seat's own trigger above an opponent's item, which is
#7859's case; an opponent's item that threatens the seat, such as Murder
at its attacker; the empty stack; and every move with no verdict. #7391's
targeted-evasion case "your attack, before blocks, an opponent's ability
on the stack" now expects false, and the empty-stack case still expects
true.

**Measured.** pass39's 96 games, before and after on develop `5bcac2861`
with the then-queued smart-pass branches merged (`feat/pass37-2` among
them). All 96 games are identical. Stops went 29,048 → 29,028 and false
stops 7,503 → 7,483 (matched 1,151 → 1,124), out of 220,281 windows.
Missed answers stayed 292 → 292 and bot responses 1,343 → 1,343.
- Under an opponent's activated ability, 6 stops are gone. Spawning Pit's
  4 still stop for Pongify, as removal with no verdict (Q1).
- The other 14 are under an opponent's trigger or spell on top in the
  seat's own combat (Carrion Feeder, Ink-Eyes, Mistblade Shinobi, Teferi's
  Protection).

**Tests.** `TestCombatOnYourOwnTurnWaitsUnderAnOpponentsHarmlessItem`
replaces `TestCombatOnYourOwnTurnUnchangedUnderAnOpponentsItem`.
`TestCombatOnYourOwnTurnMatchesAgainOnceTheStackIsEmpty`,
`TestCombatOnYourOwnTurnStillMatchesUnderAThreat` and
`TestAnswersNowNinjutsuWaitsUnderAnOpponentsHarmlessItem` are new. The
waiting cases fail without the change. Server-side only.

### Amendment of 2026-12-23 (#7457): a ping outside the fight doesn't hold your own combat

**Problem.** Walking Ballista's "Remove a +1/+1 counter: 1 damage to any
target" declares `ForTargets(DamageToTarget(0, 1))` and no answer kind.
#7132's `combatTargetVerdict` matched it at any creature in a fight that
involves the viewer, their own attacker included, though damage only brings
that attacker closer to dying. With that match gone the pings at a player or
at a creature outside the fight still carried no verdict, and an activation
with none is a response in a combat (rule 7), so the stop stayed. pass23's
audit (72 games) found 12 stops in the viewer's own declare blockers held by
nothing but Ballista.

**Decision (2026-12-23, delegated by the owner).** In the viewer's **own**
declare blockers and first-strike damage steps, an activated row whose
declared target clauses only deal damage (`damageOnlyClause`: `Damage`,
`DamageIsX`, `DamagePerTapped` or `DamageIsCastMV`, and no other field) and
that declares nothing else carries `answers_now: false`

- at the viewer's own creature in the fight, blocked or not (a cast's
  damage-only clause too, when nothing else gave it a verdict); and
- at a player, or at a creature outside the fight (`outsideDamageVerdict`).
  The play is as good in the second main phase.

At an opposing creature in the fight it is still `true`.

**What keeps the stop.** The pings outside the fight keep no verdict, as
before, when waiting could cost something:

- the row's source is an attacker that has been blocked. Its counters go
  with it if it dies (CR 122.2). Whether it would die is not worked out: a
  block is enough. An unblocked source nothing threatens doesn't hold;
- an opponent's item is on the stack. It could take the source, or save
  what the ping would kill (a pump on a creature outside the fight);
- an opposing creature is in the fight. Killing something outside it can
  change it: the creature that pumps the blocker, or the player who controls
  the blocker (CR 800.4a). The per-source cap of 12 moves can also leave the
  ping at the blocker itself off the list. For Ballista this adds no stop,
  since the ping at the blocker already holds;
- the row sacrifices another permanent, which the fight could kill.

Unchanged: every other step, opponents' turns (a ping at the viewer's own
blocker included), a row that declares an answer kind or nothing at all
(Labyrinth of Skophos), and an instant aimed outside the fight.

**Given up.** Pinging one's own attacker that profits from damage (Boros
Reckoner), or a player before combat damage rather than after it. Manual
priority and the stops grid still reach both.

**Measured.** pass23's own seeds, #7173 against the same plus this change:
tables T0 (8 games) and T1 (12), and the two single games that hold its
other two windows. A small sample, with no Oracle text database. Every game
had the same winner on the same turn and missed answers didn't change
(61 → 61 on T0 and T1). Ten of the 12 windows now pass, seed 2310111 turn 2
among them, where Ballista itself attacked unblocked. Two still stop (seed
2310111 turn 8, seed 2310211 turn 7): an opposing creature was blocking and
the cap had left the ping at it off the list. No window stopped because of
a blocked source.

**Tests.** `answer_window_combat_target_own_damage_test.go`
(internal/legal): the ping at your own attacker, blocked and unblocked, at a
player and at an outside creature, in both steps; Ballista itself attacking,
unblocked (false) and blocked (no verdict), also once the blocker has left;
under an opponent's Murder; on an opponent's turn and before blocks
(unchanged). `TestSmartPassBallistaInYourOwnDeclareBlockers` reads the whole
window as the MCP seat does: it passes with Ballista the only possible
response, and stops when Ballista is blocked. Server-side only: the browser
and the MCP seat read `answers_now` first and hold no copy of this rule. The
smart-pass agreement fixture holds no such frame and is unchanged.

### Amendment of 2026-12-24 (#7842): a sweep of a class nothing is in answers nothing

A cast whose card declares only `remove` and `value`, no modes and no
targets, and a `Sweep` with a named class that no permanent on the
battlefield matches, anyone's, now carries `answers_now: false`
(`emptySweepVerdict`, `answer_window_empty_sweep.go`). Aetherize
("Return all attacking creatures to their owner's hand") declares
`remove` with `Sweep{attacking_creatures, bounce}`, and `remove` keeps no
verdict (Q1), so the client counted it as a response wherever it was
castable. pass37's audit (64 four-seat games on develop `f3af525c1`,
seeds 3700000 + 1000·t + g) saw it hold 221 false stops on opponents'
turns with no creature attacking: under their token, scry and upkeep
triggers, and at their end step. With no attacker it resolves and does
nothing (CR 506.4). `Sweep.Matches` is an upper bound (`Sweep.Partial`),
so an empty class is certain, and an unnamed or unknown class matches
everything (`sweepMatchesCard`). Once a creature attacks, anyone's,
Aetherize has no verdict again, as before. This is the shape of #7787
(a counter at a spell that can't be countered) and #7251 (a combat fog
outside combat).

Only a cast with no verdict is read: one another rule already gave a
verdict (#7048's over-size hand at your own end step, #6523's
own-trigger clauses) keeps it. A card that declares any other answer, a
modal card, a cast with a target, an activation, and a sweep whose class
holds a permanent keep the verdict they had. The change is server-side only, and the smart-pass
agreement fixture is unchanged.

### Amendment of 2026-12-23 (#7590): removal of a draw punisher matches your own upkeep

**Context.** pass28's audit of the upkeep and draw step played 32
four-seat games with draw punishers on one side and removal on the other.
In the seat's own upkeep, with an empty stack, smart auto-pass passed 16
windows where the bot cast removal at an opponent's Sheoldred, the
Apocalypse, Smothering Tithe or Consecrated Sphinx. Each of those has a
row declared `Fires: opponent_draw` (#6626). The upkeep is the last
priority before the seat's draw. The draw is a turn-based action taken
before anyone gets priority in the draw step (CR 504.1, 504.2), and once
the row has triggered, removing its source doesn't stop it (CR 603.2,
603.3, 113.7a). The heuristic seat already makes this play
(`removesDrawPunisher`). Removal declares `remove` or nothing, so it
carried no verdict, and rule 7 holds an empty window outside the key
windows only for a matched answer.

**Decision.** In the seat's own upkeep, a cast or activation with no
verdict of its own (undeclared, or `remove`) gets `answers_now: true`
when it targets a permanent an opponent controls with a triggered row
declared `Fires: opponent_draw` (`drawPunisherVerdict`,
`answer_window_draw_punisher.go`). Everything else keeps its verdict:

- a move that carries a verdict of its own (Q2);
- the seat's own draw step, where the draw has happened;
- an opponent's upkeep, where the draw is that player's;
- a permanent of the seat's own.

With the seat's own trigger on top of the stack, #7434's hold still
applies over this: once the trigger resolves, the seat gets priority in
the upkeep again (CR 117.3b).

**Consequence.** A player who holds removal stops in their own upkeep
while an opponent has a draw punisher, once each upkeep. Under an
opponent's item they already stopped for that removal (Q1). On the
audit's 32 games, replayed with the change, stops in the seat's own empty
upkeep went from 0 to 24. The bot cast that removal in 16 of them and held
it in 8. Missed windows there went from 19 to 3, and the 3 left are casts
of a creature or a card from exile.

**Tests.** `TestAnswersNowRemovalAtADrawPunisherInYourOwnUpkeep`,
`TestAnswersNowDisenchantAtSmotheringTitheInYourOwnUpkeep` and
`TestAnswersNowDrawPunisherMatchesOnlyBeforeYourOwnDraw`
(internal/legal) fail without the change. `smart_pass_agreement.json`
gains `own_upkeep_removal_at_draw_punisher` ("stop"), appended after the
existing frames. No client change: the browser already reads
`answers_now: true` as a matched answer.

**Narrowed 2026-12-24 (#7747, pass31).** A row that fires on every card
an opponent draws *except the first one in each of their draw steps*
(Orcish Bowmasters) is no draw punisher here: the draw the upkeep guards
is that first card, which never fires it. Such a row declares
`Purpose.SparesDrawStepDraw` (refused unless `Fires` is
`opponent_draw`), and `drawPunisherVerdict` leaves it out, so removal at
an opponent's Bowmasters keeps no verdict in the seat's own upkeep and
the upkeep passes. ADR 0243 decision 6 reads Bowmasters the same way for
the bot. `TestAnswersNowBowmastersIsNoDrawPunisherInYourOwnUpkeep`
(internal/legal) fails without the change.

**Narrowed again 2026-12-24 (#7752, pass31).** A target clause whose
declared purpose only deals a fixed amount of damage matches a draw
punisher only when that damage would remove it: the creature's toughness
less the damage marked on it, or the planeswalker's loyalty, and never an
indestructible creature. Lightning Strike at Sheoldred, the Apocalypse
(4/5) leaves the punisher and its trigger in place, so it keeps no
verdict and the upkeep passes. A damage clause the reading can't size (X,
per tapped, the cast's mana value) still matches. In pass31's 48 audit
games the seat's own empty upkeep stopped 32 times. 6 of them were held
only by Lightning Strike, Shock or Kiora's Follower at a punisher they
couldn't remove, and the heuristic acted in none. Kiora's Follower's
untap (a `Beneficial` target) was left for later in #7752, and done on
2026-12-27: a target picked under a clause declared `Beneficial` never
matches a draw punisher (`TestAnswersNowUntapOfAPunisherInYourOwnUpkeep`).
`TestAnswersNowBurnBelowAPunishersToughnessInYourOwnUpkeep`
(internal/legal) fails without the change.

### Amendment of 2026-12-24 (#7891): your own goad-ends trigger holds nothing

**Problem.** Goad schedules the legacy "goad — the goad ends" delayed
trigger for the goader's next upkeep (`game.GoadEndsBody`), and the
goaded creatures ride on it as `Targets`. #7228 made an opponent's such
trigger match nothing: it ends nothing in this binary, and its payload is
no target (CR 115.1). A goad that reaches its controller's own creatures
(Agitator Ant goads every creature that got its counters) puts the same
trigger on top of the stack in that player's own upkeep, where #6523's
own-trigger clauses read it as a trigger aimed at their creature. Siren
Stormtamer's "counter target spell or ability that targets you or a
creature you control" and Strionic Resonator's copy then carried
`answers_now: true` and held the own-stack carve-out. pass38's audit
counted 3 such stops in 48 games (seed 3802000, turns 5–7), and the bot
passed every one.

**The rule.** With the seat's own goad-ends trigger on top
(`answerWindow.ownTopInert`), no own-trigger clause matches. It threatens
nothing (`ownTopThreatens` is false), so a move that matched only
through the window is false there, as `ownTopHold` reads any harmless own
trigger (#7434). An own delayed trigger with any other body is unchanged.

**Measured.** pass38's 48 games (`boteval arena --autopass`, six tables,
seeds 3800000 + 1000·t + g) on develop `bb5e82b69` and with the change:
the games are identical (113,162 windows). Stops 15,348 → 15,345, false
stops 4,376 → 4,373, missed answers 151 → 151.

**Tests.** `TestAnswersNowOwnGoadEndsTriggerIsNoPlay` (internal/legal)
fails without the change; `TestAnswersNowOwnOtherDelayedTriggerKeepsTheMatch`
pins what it leaves alone. Server-side only.

### Amendment of 2026-12-23 (#7313): a prevention of damage to you matches only a threat to you

**Problem.** A row or spell whose only prevention is of damage that would
be dealt to its controller (Thought Lash's "Prevent the next 1 damage
that would be dealt to you this turn", Riot Control, Conservator, the
Circles of Protection) declares a bare `prevent`, one of the saving
kinds. It matched wherever a threat to anything of the viewer's did: an
opponent's item aimed only at one of the viewer's permanents, and a fight
of the viewer's blocked or blocking creatures. A prevention of damage to
the player saves no permanent. In passaudit11's 96 four-player games
(seeds 400000 + 100·t + g, `boteval arena --autopass`) Thought Lash and
Riot Control held 40 matched stops where the heuristic did nothing, 19 of
them where no threat reached the player.

**The rule.** A row or spell can declare `PreventsOnlyDamageToYou`
(server-side, not on the wire). Its `prevent` then matches only where it
matched before and one of these could damage the viewer:

- an opponent's item on the stack that targets the viewer and matches
  `prevent` there (Q4 (a) as #7334 narrowed it);
- an untargeted opponent's item that reaches the viewer (a possible wipe,
  which may deal damage to players too);
- an opponent's item with a target that also damages a player it doesn't
  target (Smash to Smithereens, Devastate), as declared: see below;
- once blockers are declared (the combat matches no `prevent` before,
  #7229), an attacker attacking the viewer, not a planeswalker or battle
  (CR 510.1b), that is unblocked, has trample (CR 702.19b) or may assign
  its damage as though it weren't blocked. An attacker with trample over
  planeswalkers at the viewer's planeswalker counts too (CR 702.19c).

An item held back under an opponent's harmless one (#7173) is held back
here too.

A row that also declares `PreventsCombatDamageOnly` (#7251: Inkshield,
Druid's Deliverance) matches only through the last. A fused spell keeps
the flag only when every half that prevents says so, and a modal cast
only when every chosen mode that prevents does. `NextDamageShieldRow`
declares it for any shield that protects only "you", which covers the
Circles and Runes of Protection. The cards are pinned by
`TestYouOnlyShieldsDeclarePreventsOnlyDamageToYou` (internal/decks).
A shield that also covers a creature or planeswalker (Safe Passage,
Comeuppance) and a redirection of damage dealt to you (Beacon of Destiny)
keep the plain `prevent`, as do every row's other kinds.

**The declared fact.** `DamagesUntargetedPlayer` (server-side, not on the
wire) is set on a spell, mode, activated or triggered row that has a
target and also deals damage, or can, to a player it doesn't target: the
controller or owner of what it targets, each player or each opponent. It
is read off the stack item: the card's `Purpose` or a chosen mode's for a
spell, the row's through `StackItem.AbilityPurpose` for an ability. Card
text is not read (#7528). An item whose purpose can't be read (an
uncatalogued card, a reflexive trigger, a face-down source, a spliced
spell) keeps its match, so it still stops. 106 cards declare it.
`TestDamageToAnUntargetedPlayerIsDeclared` (internal/cards/coverage)
searches the oracle fixtures and fails on a card that looks like it and
neither declares it nor is in `testdata/undeclared_player_damage.txt` with
a reason.

**Given up.** A catalogued card that prints the damage and is listed there
in error, or whose wording the search doesn't find, no longer matches.

**Measured.** [bot-measurements/7313-prevent-damage-to-you.md](../bot-measurements/7313-prevent-damage-to-you.md):
over 12 four-player games, false stops outside the seats' own main phases
went 469 → 460, and missed answers stayed at 17.

**Tests.** `TestAnswersNowYouOnlyPreventMatchesOnlyAThreatToYou`,
`TestAnswersNowRiotControlAndThoughtLashOnlyForYou` and
`TestAnswersNowCombatFogForYouOnlyNeedsACombatAtYou` (internal/legal)
fail without the change. Server-side only.

### Amendment of 2026-12-23 (#7540): a spell aimed at you matches only a protect row that covers you

**Problem.** #7334 matches `protect` and `prevent` for an opponent's
item that targets the seat itself and harms it (Lightning Bolt at the
player). Every move that declares `protect` then answered now, including
rows whose protection reaches only permanents: Heroic Intervention
("Permanents you control gain hexproof and indestructible") and the
"target creature you control gains hexproof" rows. None of them stops a
spell aimed at the player; only protection, hexproof or shroud on the
player does. Dawn's Truce ("You and permanents you control gain
hexproof") and Teferi's Protection do, and keep their stop. pass27's 72
audit games had no window where such a row alone held a stop, so this
removes a wrong match rather than a measured cluster.

**Decision (owner, 2026-12-23).** The narrowing is worth taking without a
measured cluster, and it reads the answering card's Oracle text, as #7334
reads the item's, rather than a new declared `Purpose` field. `readStack`
keeps what the items aimed at the seat itself match apart from every other
match. When that player target is the only thing `protect` matches
(`protectOnlyYou`: no permanent or spell of the seat's targeted, no sweep or
edict that reaches it, no combat that matches protect), a cast or activated
row keeps `protect` only if its card's text has a clause that can stop the
item (`savesPlayer`):

- the player gains or has hexproof, shroud or protection: "You gain
  hexproof", "You and permanents you control gain hexproof", "Players gain
  hexproof", Faith's Shield's "instead you and each permanent you control
  gain protection". "Permanents you control gain hexproof" is none;
- "your life total can't change", "you can't lose life" (Flare of
  Fortitude, Courageous Resolve);
- damage to the player or to any target is prevented by a row that doesn't
  declare `prevent` (Withstand);
- the item's target is changed (Bolt Bend, Mizzium Meddler);
- the hand is exiled out of a discard's reach (Ignorant Bliss).

The clauses come from reading all 333 catalog cards that declare `protect`
against the card database.

**What keeps the match.** A row whose text can't be read: no card database,
no oracle ID, a face-down card, or a row another object granted, whose text
is on another card. An item whose text can't be read, or that says it reaches
what a player "controls" (Flame Wave: "each creature that player controls"),
since a row for permanents does answer that half. The whole card is read, not
the one row or mode, and a color is not checked (Veil of Summer under a red
spell), so a card can stop the player for a clause that doesn't apply, never
the reverse. `prevent` and `sac_outlet` are unchanged: Riot Control still
answers Grapeshot at you.

**Tests.** `player_protect_test.go` (internal/legal): under a Bolt at the
player, Heroic Intervention and Glaring Spotlight's row are false (they fail
without the change), and the cards above, Dawn's Truce, Teferi's Protection,
Blossoming Calm and The Stasis Coffin's row are true; under a Bolt at the
seat's creature, with one beside the Bolt at the player, and under Flame
Wave, Heroic Intervention is true; an unreadable row stays true.
`player_protect_internal_test.go` pins the clause reading. Server-side only;
the smart-pass agreement fixture is unchanged. Reading the text
adds one pattern to `card_text_regexes.txt`, which #7519's ratchet says only
falls: the owner's decision above is the exception.

### Amendment of 2026-12-23 (#7542): the last tap before your turn

**Problem.** At an opponent's empty end step smart auto-pass passed a player
whose only play was an untargeted {T} ability: Thermo-Alchemist's ping,
Hangarback Walker's counter, Sinister Starfish's surveil. The permanent
untaps in the player's next untap step (CR 502.3), so a tap not made by the
end step before it is lost. pass26 counted 134 such windows in 48 games; the
heuristic used one in 15. The pass followed two recorded rules: a value
ability is no response by default (#2853), and an activation doesn't match
an opponent's end step, since a row used every turn would stop at every one
(#6860, 2026-12-18).

**Decision (owner, 2026-12-23).** Yes, stop, but only at the end step of the
player whose turn comes just before yours, so at most one more end step a
round, and only for an untargeted {T} ability that doesn't sacrifice its
source. This narrows #2853 and #6860 at that one step; both stand at every
other.

**The rule** (`lastTapVerdict`, internal/legal/last_tap.go). `answers_now` is
true for an activation when all of these hold:

- the stack is empty, it is an opponent's end step, and the next turn is the
  seat's (`NextTurnSeatForEffect`: turn order past players who have left,
  queued extra turns and skipped turns);
- the row is on a permanent the seat controls and names no target. A
  targeted row keeps the class it had;
- its whole cost is {T}, with or without mana. Any other cost (a sacrifice or
  exile, life, Phyrexian mana paid with life, a discard, a counter, energy,
  another permanent) spends something that doesn't come back, so the row
  keeps its class. The lands that pay the mana untap too. A Treasure that
  pays it doesn't, and is not told apart;
- what it declares outlasts the turn: only `value`, `makes_blocker`, or a
  pump not declared to end with the turn. Bident of Thassa (`combat_grant`)
  and a prevention row keep their verdicts;
- nothing already declared says it would do nothing: a row over cards exiled
  with its source and none is (`NeedsExiledCard`), or one that puts a land
  from a hand with no land in it (`LandsFromHand`);
- the permanent will untap in the seat's next untap step. One that won't
  (a hold, a static, a "doesn't untap" marker) keeps its class.

**What it still stops on for nothing.** No declaration says that a `value`
row matters only this turn (Winding Canyons), or that a `pump` with no
amount ends with the turn or finds nothing to pump (Lord of the Accursed;
Oran-Rief, the Vastwood). Those stop once a round until they declare it.

**Readers.** The browser and the MCP seat already read `answers_now` first
and needed no code. The row holds under "Targeted and protective abilities",
on by default, whatever "Value abilities" says. The heuristic seats don't
read `answers_now`, so no bot decision changes. The arena's count is in
[7542-the-last-tap-before-your-turn.md](../bot-measurements/7542-the-last-tap-before-your-turn.md).

**Tests.** `last_tap_test.go` (internal/legal) pins the windows, with a
player who has left and extra turns, and the rows above, Thermo-Alchemist
true and Mind Stone absent among them. The smart-pass agreement fixture
gains `last_end_step_tap_ability`, `earlier_end_step_tap_ability` and
`last_end_step_sacrifice_ability`.

### Amendment of 2026-12-24 (#7701): a removal ability that targets reaches only its target

**The problem.** An opponent's activated or triggered ability whose
catalog row declares `remove` and no `Sweep` was read as an edict that
reaches every seat (`abilityReaches`, #3825), even when it has a target
that belongs to someone else. So every saving kind matched for every
other player, and `survive` matched wide, past #7396's reading of what
the item does to a target of yours. Yawgmoth, Thran Physician's -1/-1
counter on its controller's own Uro stopped a seat holding Jolrael's
pump; Oblivion Ring's enters trigger aimed at the seat's creature
stopped it for Selfless Spirit, though indestructible can't stop an
exile.

**The rule.** Such an ability that targets a permanent or a player
reaches the seat only through those targets (CR 115.1): a target of the
seat's is judged as any target is, a permanent by what the item does to
it and the seat by `targetOnYouKinds` (#7334). An ability that chose no
target for an "up to one" slot is still read as an edict, as is one with
no target at all, a declared `Sweep`, and annihilator.
`ownTriggerThreatens` already read the seat's own triggers this way. The
old `interacts` flag reads the same function, so it changes with it.

**Given up.** A row that declares a targeted removal beside an untargeted
edict and no `Sweep` would lose the edict's match. The edict rows a
search of the catalog found target a player or nothing.

**Measured.** pass29's audit, 32 four-player all-heuristic games on
develop `ff31426c5` (seeds 7850000 + 100·t + g, lockstep, rotation, four
tables listed on #7701), the same games before and after: stops
7,981 → 7,976, matched false stops 262 → 252, missed answers 59 → 59,
and the bot's 350 responses unchanged. `boteval strength --seeds 4`
against the pin is identical (19 / 24, suite 2188 / 2639).

**Tests.** `TestAnswersNowTargetedRemoveAbilityReachesOnlyItsTarget`
(internal/legal) fails without the change. `smart_pass_agreement.json`
gains `opponent_removal_ability_on_your_creature` (stop) and
`opponent_removal_ability_on_other_creature` (pass). Server-side only.

### Amendment of 2026-12-24 (#7915, the edict half): indestructible answers no sacrifice edict

**The problem.** An opponent's untargeted triggered edict declares
`remove` and no `Sweep`, so #7704's reading of a sweep's `How` never saw
it, and it matched every saving kind, `survive` included. Flawless
Maneuver or Boros Charm's indestructible mode stopped you under Grave
Pact's trigger.

**The rule.** A sacrifice is not destruction (CR 701.21a), so
indestructible and regeneration save nothing from it (CR 702.12b,
701.19a). The registry marks a triggered row `Purpose.EdictSacrifices`
when its effect is a `Do` of `EachPlayerSacrifices` steps with nothing
keyed after them, read through `DoStepsOf` as `source_blind.go` reads a
row (`effects/edict_sacrifice.go`). The flag is the registry's to set,
never a card file's, and is catalog data only. `abilitySweeps` reads such
a row as a sweep whose `How` is `sacrifice`, so #7704's rule leaves
`survive` out. 29 of the catalog's 132 untargeted triggered edict rows
qualify, Grave Pact, Butcher of Malakir and Fleshbag Marauder among them.

**Kept.** A row whose effect is a closure or a build, or that keys a
clause after the edict, keeps `survive`: a missed answer costs more than
an extra stop. Every other saving kind still matches, since a sacrifice
outlet still trades the creature away. `protect` still matches, so
Heroic Intervention's stop under Grave Pact (#7915's own case) stays
until the owner decides its `protect` half.

**Measured.** pass40's 32 four-seat games, `boteval arena --autopass` on
develop `5cd172783` against the branch (seeds 4000000 + 1000·t + g, four
tables): every count is the same (63,609 windows, 8,385 stops, 2,253
false stops, 57 missed), and so are all 32 games. No arena deck holds a
survive-only instant beside an opponent's sacrifice edict.

**Tests.** `TestAnswersNowSurviveSkipsASacrificeEdict` (internal/legal)
fails without the change; `TestAnswersNowSurviveKeepsADestroyingTrigger`
and `TestEdictSacrificeRowsAreClassified` (internal/decks) hold the rest.
Two `TestAnswersNowByKind` rows with Fleshbag Marauder's edict now expect
no `survive`. Server-side only.


### Amendment of 2026-12-24 (#7704): indestructible answers only a sweep that could destroy

**The problem.** An opponent's sweep matched every saving kind, `survive`
included, whatever it did, and made `survive` match wide past #7396's
Saves check. Selfless Spirit stopped you under a Farewell exiling your
creatures.

**The rule.** Indestructible stops only destruction and lethal damage
(CR 702.12b, 704.5g); regeneration replaces only destruction (CR
701.19a). Neither does anything against an exile, a bounce, a toughness
cut to 0 (CR 704.5f) or a sacrifice. So an opponent's sweep whose every
declared `Sweep.How` is `exile`, `bounce`, `minus` or `sacrifice` matches
the saving kinds except `survive`, and does not make `survive` match
wide (`survive_sweep.go`). The sweep is read where the card declares it:
its own `Purpose.Sweep` or each chosen mode's for a spell, the row's for
an ability. #7396 read the same rule for a removal that targets.

**Kept.** A sweep that destroys or deals damage; a sweep with no `How`;
a spell or chosen mode that declares no sweep (Farewell's graveyard
mode, an overloaded Cyclonic Rift, whose sweep is on its cost); an
undeclared untargeted spell; every other saving kind.

**Measured.** pass29's audit, the 32 games #7701 measured, with #7701 on
both sides: stops 7,976 → 7,975 and matched false stops 252 → 251 (an
opponent's Farewell held by Selfless Spirit alone, seed 7850001), missed
answers 59 → 59, and the bot's 350 responses unchanged. `boteval
strength --seeds 4` against the pin is identical (19 / 24, suite
2188 / 2639).

**Tests.** `TestAnswersNowSurviveReadsWhatASweepDoes` (internal/legal)
fails without the change. `smart_pass_agreement.json` gains
`opponent_exile_sweep_survive_row` (pass) and
`opponent_destroy_sweep_survive_row` (stop). Server-side only.

### Amendment of 2026-12-24 (#7822): your own trigger that helps your creature is no threat to it

**Problem.** #7434's hold keeps every verdict under the seat's own
trigger when the trigger targets a permanent the seat controls
(`ownTriggerThreatens`), since a save from it is lost once it resolves.
That read any target of the seat's own as a threat. Satya, Aetherflux
Genius's attack trigger makes a token copy of "up to one other target
nontoken creature you control", and Sunfrill Imitator's attack trigger
has it become a copy of "another target Dinosaur you control". Neither
takes anything from what it picks, so a combat move that matched only
through the window (Aethersphere Harvester's activation, a pump) held the
carve-out there. pass35's audit counted 4 such idle stops in 32 games
(seeds 7995003 and 7998001).

**Decision.** A target picked under a clause declared `Beneficial`
(`TargetSpec.Beneficial`, #6572; read off the item by
`StackItem.TargetClauseBeneficial`) is no threat in
`ownTriggerThreatens`. Satya's and Sunfrill Imitator's clauses declare
it. `Beneficial` was read by the wire only; this is its one reading
outside the wire, and it is advisory (the `answers_now` verdict), never a
game rule. A clause that picks without changing what it picks (a copy of
it) may declare it. The bot's pick of a copy clause declared
`Beneficial` keeps judged22's copy pricing (`tokenCopyPickValue`) ahead
of the beneficial-pick pricing, so its choices are unchanged.

**Measured.** `boteval arena --autopass`, 32 four-seat all-heuristic
precon games on develop `4cb74a090` (roll-up 65), lockstep, rotation,
`--block-grace 0`, `GOMAXPROCS=1`, seeds 7995000 + 1000·t + g on pass35's
four precon tables, the `work/s82-cards` dump with its 35
`reversible_card` printings flattened: all 32 games identical (windows
62,184 both). Stops 7,362 → 7,360, false stops 1,462 → 1,460, own-stack
false stops 54 → 52 (both Aethersphere Harvester under Satya, seed
7995003), missed answers 60 → 60.

**Tests.** `TestAnswersNowOwnBeneficialTriggerAtYourCreatureHoldsNoCombatMatch`
(internal/legal) fails without the change for Satya and Sunfrill
Imitator; a trigger of the seat's own that destroys its creature keeps
the save.

### Amendment of 2026-12-24 (#7702, #7751, #7758, #7759): four stops that follow what is lost

Four owner decisions of 2026-12-24, all read in `internal/legal` and carried
by `answers_now` (and, for one, `interacts`). No reader changed.

**#7702: an unblocked attacker matches only a protect row that could stop its
damage.** In an opponent's declare blockers and first-strike damage steps,
`protect` matched for any unblocked attacker at the seat, so Heroic
Intervention stopped you though the damage goes to you. *Decision:* no stop
for a permanent-only row; the stop stays for a row that could prevent the
damage. Where unblocked attackers are the only thing `protect` matches
(`protectUnblocked`: nothing of yours blocks or is blocked, and no item on
the stack matches it), a row keeps `protect` only if its card's text can stop
the damage (`stopsUnblockedDamage`):

- at you: you gain protection (CR 702.16e), can't lose life or the game, or
  have a life total that can't change, or the damage is prevented. Hexproof
  and shroud on you don't count: combat damage targets nothing;
- at a planeswalker or battle: a permanent gains protection, phases out, is
  exiled or is returned. If the planeswalker is also a creature, every row
  keeps its match.

This is #7540's reading with a stricter test, on the same card text and the
same pattern. A row whose text can't be read keeps the match. `prevent` is
unchanged, so fogs and Teferi's Protection still stop you. With a Bolt at you
beside the attacker, Dawn's Truce still answers the Bolt.

**#7751: an opponent's empty end step holds an unused instant-speed loyalty
ability.** Teferi, Master of Time's +1 can be activated once on every
opponent's turn (CR 606.3) and was passed on all of them. *Decision:* yes, at
any opponent's empty end step, while that planeswalker has activated nothing
this turn. An untargeted loyalty ability is `true` there
(`loyaltyEndStepVerdict`) and keeps its class everywhere else. It is read
from the move being legal, so it also holds The Wandering Emperor's
untargeted −1 on the turn she entered. A second activation in one turn (The
Chain Veil) doesn't hold.

**#7759: a loyalty row a grant opens follows #7751.** A row that is
sorcery-speed on its own card can't declare what it answers, and an
undeclared row interacts, so under Teferi, Temporal Archmage's emblem every
walker's +1 stopped you in every window. *Decision:* an untargeted loyalty
row that declares nothing no longer sets `interacts`, and #7751 holds it at
the end step. Targeted rows stay exactly as they were: equip under Leonin
Shikari, a −3, and an "up to one target" row, even announced with no target.
So do the other sorcery-speed rows Terry Pin, Turboturtle opens.

**#7758: a {T} row whose every target is a player follows #7542.** Loran of
the Third Path's draw targets a player and declares nothing, so it stopped
you in every window. *Decision:* for the whole class (about 166 rows, mill
and pings included), stop only where #7542 stops an untargeted {T} row. A row
is in the class (`PlayerTapRow`) when {T} is in its cost, every target clause
it has, its modes' included, takes only players, and it isn't sorcery-speed
or loyalty. "Any target" (Endbringer) is outside it. Such a move is `false`,
and `true` at the end step just before your turn under #7542's conditions: a
row that also costs a sacrifice, a card or life never matches there. Two
things keep their class:

- a row that declares a kind other than `value` (Relic of Progenitus's
  graveyard, Blighted Fen's edict);
- a row that sacrifices its own creature, while an opponent's item targets
  that creature or it is in a fight (ADR 0142 owner answer 4).

`CheckActivatedAnswers` accepts `value` on a row of the class. None needs it:
one that declares nothing is read the same way.

**What #7758 gives up.** The verdict is the class's, not the board's, so a
row that declares nothing is passed even where it is a real answer. Declaring
what it answers restores its stop, so the real answers in the class declare
(the owner's decision of 2026-12-24, after a read of all 187 rows):

- `graveyard`: Tormod's Crypt, Nihil Spellbomb, Stone of Erech, Tormod's
  Cryptkeeper, Thran Foundry, Guiding Spirit, as Relic of Progenitus does;
- `sac_outlet`: Gríma Wormtongue and The Karst, Enchanted;
- `makes_blocker`: Keeper of the Beasts;
- `remove`: Brigid, Hero of Kinsbaile. `remove` alone would stop you in every
  window (Q1), so her sweep also says `CombatOnly`: she is `true` while
  another player's creature is attacking or blocking, and `false` otherwise.

Still given up: a ping that would finish a player, and life gained under
lethal damage. Tariel, Reckoner of Souls, whose pick is random, declares
nothing.
It is also `false`, not absent, so it doesn't hold a step you ticked with
"only when I can do something" on.

**Measured.** [7702-7758-four-auto-pass-stops.md](../bot-measurements/7702-7758-four-auto-pass-stops.md).
The heuristic seats don't read `answers_now`, so no bot decision changes.

**Tests.** `unblocked_protect_test.go`, `loyalty_window_test.go` and
`player_tap_test.go` (internal/legal) pin the stop that goes and the stop
that stays for each rule; `TestStopsUnblockedDamage` pins the clause reading
and `TestAnswersGuardOnPlayerTapRows` the guard. `smart_pass_agreement.json`
gains ten frames, which the browser and the MCP seat also read.

### Amendment of 2026-12-24 (#7859): your own trigger on top of an opponent's item is read like a stack that is all yours

**The problem.** An opponent casts a spell and your own trigger goes on
the stack above it: Rhystic Study, Mystic Remora, Pitiless Plunderer. The
own-stack carve-out (#323) covered only a stack that is entirely yours, so
any response you held stopped you twice, once under your own trigger and
again when the opponent's spell was on top.

**Owner decision (2026-12-24, on #7859, option 1).** With your own trigger
on top of an opponent's item, Smart passes unless a move answers the
trigger itself, as it already does when the whole stack is yours. The
opponent's item stops you once it is on top.

**Why no response is lost.** An item resolves only after every player
passes in succession with it on top (CR 117.4, 608.1), and priority is
given out again after each resolution (CR 117.3b). So the opponent's item
can't resolve until you have had priority with it on top. Anything your
trigger puts on the stack is an item with its own window. If the trigger
ends the game, or the opponent's item leaves the stack, there is nothing
left to answer. Under a split-second spell you can cast nothing in either
window, and a mana ability never uses the stack.

**The rule.**

- Client (`autopassDecision.ts` rule 6) and MCP seat
  (`mcpseat.smartPassApplies`): the own-stack branch also covers a stack
  whose top item is a triggered ability you control. The arena reads the
  seat's rule.
- Server: `ownTopHold` (#7434) no longer asks for a stack with nothing of
  an opponent's on it. Under your own trigger, a move that matches only
  through the window (the combat, or an opponent's threat below) carries
  `answers_now: false` until the trigger has resolved. This is where your
  own items bury a threat: it amends #7173's "the viewer's own items bury
  nothing" for your own trigger on top, and `readStack` itself is
  unchanged.
- Still a stop: everything #6523, #6999 and #7052 match (a copy of the
  trigger, a move aimed at the source it sacrifices, a copy of your spell
  below it, an activation it copies), and every match under a trigger of
  yours that threatens your own permanents (`ownTriggerThreatens`).

**Unchanged.** Your own spell or activated ability on top of an opponent's
item: a response still stops you, though the same spell on a stack that is
all yours passes. An opponent's item on top. A pinned step, `hold`, Manual,
and Careful, which stops at every stack with an opponent's item on it. With
"Pass my own spells and triggers straight away" off, your own trigger on
top always stops you, as it does on a stack that is all yours. A trigger
still waiting to go on the stack holds the pass, since it may be anyone's.

**Bluffing.** No bluff is held under your own trigger. It is held once the
opponent's item is on top.

**Given up.** Responding before your own trigger resolves, when the trigger
takes away something the response needs in a way its catalog row doesn't
say: a trigger that discards your hand (Carnage Interpreter) while you hold
a counterspell, or a delayed trigger that sacrifices the creature you would
have sacrificed. A trigger that has you draw and then discard a card you
choose (Ledger Shredder's connive) can take the response too, by your own
choice. The stack that is all yours already had this gap. `hold` or a
pinned step keeps the window.

**Measured.** `boteval arena --autopass`, #7852's 64 four-player
all-heuristic games (seeds 3700000 + 1000·t + g), before and after: the
priority windows and the bot's responses were the same. Of 1,023 windows with the
seat's own trigger on top of an opponent's item, stops went 214 → 2, both
for Reverberate copying the seat's own spell below the trigger. No other
window changed. False stops outside the seat's own main phases went
5,825 → 5,641.

- The bot did nothing in 184 of the 212 removed stops. In 181 of them the
  seat's next window without its own trigger on top was a stop. In the
  other three there was none: twice the seat's own ward trigger was on top
  and the opponent's item left the stack, and once the game ended.
- The bot acted in the other 28, so its missed answers went 130 → 158. To
  see whether those plays were lost, a second run passed for the bot
  wherever the new rule passes, and read its next window. It passed 31
  plays: 28 were offered again at a stop. Two were Viscera Seer activations,
  offered again in a window that passes, as the first one did before this
  change. One was not offered: a Mana Drain that was gone from the bot's
  moves after its own Ledger Shredder connived, in a window that stopped
  for the Counterspell it still held.

**Tests.** `smart_pass_agreement.json` gains `own_trigger_over_opponent_spell`
(pass) and `own_trigger_resolved_opponent_spell_on_top` (stop), a Rhystic
Study trigger over a cast Divination played through the engine, and
`two_own_triggers_over_opponent_spell` (pass),
`opponent_trigger_over_own_trigger`, `own_activation_over_opponent_spell`
and `own_trigger_over_opponent_spell_strionic_resonator` (stop).
`answer_window_own_trigger_over_opponent_test.go` (internal/legal) passes
the table round from each seat and finds the counterspell offered again.
Three cases that pinned the old reading now expect no match: "your attack,
with your own trigger over an opponent's", "Murder on your creature, under
your own trigger", and #7434's first strike under your own trigger over an
opponent's.

### Amendment of 2026-12-24 (#7816): a value instant doesn't stop you in your own combat

**The problem.** #2877 kept the stop for a value instant (Brainstorm,
Thrill of Possibility, Sphinx's Revelation) in combat and at an opponent's
end step. In an opponent's combat that is right: their end step may be your
next stop. In your own combat your postcombat main phase comes next, and a
draw spell cast there does the same. pass35 counted 27 stops in 96 games in
the player's own declare attackers and declare blockers steps where value
instants were the only response on offer, and the bot cast none of them.

**Owner decision (2026-12-24).** A value instant doesn't stop smart
auto-pass in your own combat steps. Opponents' combats and end steps are
unchanged.

**The rule** (`own_combat_value.go`, internal/legal). A `value_only` cast
carries `answers_now: false` when all of these hold:

- it is the caster's own turn, in any step of a combat phase. When another
  player controls that turn (CR 723.1) it is still the active player's, so
  the controller's own instants keep their class;
- the stack is empty. With anything on it, #2877's rule stands;
- a main phase is still to come this turn. Fatespinner can skip it;
- the caster has no floating mana, which would be lost first (CR 106.4):
  firebending's mana lasts only until end of combat.

**Kept.** A card that also declares anything else (a trick, removal, a flash
blocker) is not `value_only` and is judged by its own verdict, and so is a
modal spell's other mode. Two kinds of value cast keep the stop, because the
fight matters to them:

- one that targets a permanent. Hunter's Insight, Warriors' Lesson, Ophidian
  Eye and Said // Done's Done declare `value` and are played before blocks or
  damage;
- one whose amount counts creatures a fight can remove or untap. These
  declare the new `Purpose.CountsFightCreatures`: Keep Watch, Crash the
  Party, Folk Medicine, Harmonized Crescendo, Lifestream's Blessing, War
  Report, Winged Portent and Return of the Wildspeaker's draw mode.

**Consequence.** Smart auto-pass can pass a combat step where you wanted the
card before blocks for what it might draw, or the cast itself for a trigger
(prowess). It also no longer stops a combat step you ticked yourself when a
value instant is all you hold and "only when I can do something" is on. A
player who unticks their postcombat main phase gets no stop there either. A
one-time stop on the step still works in each case.

**Readers.** The browser and the MCP seat already read `answers_now: false`
as no response, so only the settings help text changes. The heuristic seats
don't read it, so no bot decision changes.

**Measured.** `boteval arena --autopass` on 12 of pass35's games (the seeds #7816
names, with pass35's decks and chairs), develop `a430b365a` before and after,
lockstep, `--block-grace 0`, `GOMAXPROCS=1`. All 12 games are identical
(26,021 windows). Stops 3,369 → 3,342: 27 fewer, 16 in the player's own
declare attackers step and 11 in declare blockers, and no other window kind
changed. False stops 775 → 748. The bot's 137 responses and the 36 missed
answers are unchanged, so no response it used was lost. Of the 77 stops left
on a player's own turn outside the main phases and the end step, none is held
by value instants alone.

**Tests.** `own_combat_value_test.go` (internal/legal) pins every combat step
on both sides, the stack, a skipped main phase, floating mana, a controlled
turn and the casts that keep their class.
`TestFightCountersDeclareCountsFightCreatures` (internal/decks) lists the
cards. `smart_pass_agreement.json` gains `own_attack_value_instant` (pass)
and `opponent_attack_value_instant` (stop). #7417's test now expects `false`
for Opt at the player's own beginning of combat.

### Amendment of 2026-12-24 (#7991): your own declare attackers step with nothing attacking

**The problem.** In your own declare attackers step with no creature
attacking (none untapped, all summoning sick, or none declared), you still
get priority. The default grid ticks that step, and with "only when I can
do something" on the browser counted any held instant or targeted ability
with no verdict as something to play (rule 8), so Lightning Bolt in hand
stopped you. The MCP seat's port (`mcpseat.smartPassApplies`) passed: its
combat window needs an attacker. pass41 counted 95 such windows in 32
games where the browser would have stopped, and the bot cast nothing in
any of them. With no attackers, the declare blockers and combat damage
steps are skipped (CR 508.8), and your postcombat main phase comes next.

**Owner decision (Ian, 2026-12-24), option 1.** In your own declare
attackers step with nothing attacking and the stack empty, smart auto-pass
passes unless a move is a matched answer.

**The rule** (`own_declare_idle.go`, internal/legal). A cast or activation
with no verdict of its own carries `answers_now: false` when all of these
hold, which is #7816's window narrowed to one step and widened to every
class:

- it is the seat's own turn and its declare attackers step. A turn another
  player controls (CR 723.1) is still the active player's;
- no creature is attacking, and the stack is empty;
- a main phase is still to come this turn (Fatespinner can skip it);
- the seat has no floating mana, which the step's end would empty first
  (CR 106.4).

A move with a verdict keeps it, so a matched answer still stops you. The
browser's rule 8 then reads nothing to play at the ticked step, and the
port's conclusion is unchanged, so the two agree. Neither reader changes.

**Consequence.** An instant you wanted to cast in that step, rather than in
your postcombat main phase, no longer stops you there; a one-time stop on
the step still does. With an attack move on offer the step still stops
(#599's review window, through `hasPlay`).

**Tests.** `own_declare_idle_test.go` (internal/legal) pins Lightning Bolt
and an activated draw row false in the window, and keeps them unchanged
with an attacker declared, under an opponent's spell, at the seat's own
beginning of combat, in an opponent's declare attackers step, with no main
phase left and with mana floating. `smart_pass_agreement.json` gains
`own_declare_attackers_nothing_attacking` (Lightning Bolt held, pass),
which the browser, the MCP seat and the arena harness all read.

**Measured.** `boteval arena --autopass` on pass41's 32 four-seat all-heuristic games (four tables, seeds 4100000 + 1000·t + g, g = 0–7, as listed on #7985), develop `41c9c0db4` against the branch: lockstep, rotation, `--block-grace 0`, `--max-think 10m`, turn budget 60, `GOMAXPROCS=1`, `work/s82-cards` dump with its 35 `reversible_card` printings flattened. All 32 games are identical, and so is every count the harness keeps (63,537 windows, 8,581 stops, 2,596 false stops, 112 missed answers): it reads the MCP seat's port, which already passed this window. A probe of the browser's rule 8 (not committed) counted 597 windows in the seat's own declare attackers step with nothing attacking and the stack empty. On develop 127 of them held a cast or activation with no verdict, so the browser stopped (Lightning Bolt 238 of the moves, Deadly Rollick 25, Shock 16, Mystic Confluence 11); on the branch none did.

### Amendment of 2026-12-24 (#7906): a counter waits under an opponent's harmless items

**The problem.** An opponent's spell cast into a table of "whenever you
cast" triggers puts them above it (CR 603.3), and they resolve one at a
time. A counterspell whose only legal target is that spell (Swan Song can't
target an ability) stopped you again after each trigger resolved: a counter
with no verdict is a response to any opponent's item on the stack. The
spell can't resolve until every player has passed with it on top (CR
117.4, 608.1), so the counter is offered again then. pass38 found 44 such
stops in one upkeep (seed 3805006, turn 9). #7173's amendment buries a
threat under harmless items for the saving kinds, and kept the counter's
"an opponent's item on the stack" unchanged.

**Owner decision (Ian, 2026-12-24).** Yes, unless hold is on. A
counterspell whose every legal target sits under an opponent's item that
threatens nothing waits until that item is on top, or until a threatening
item lands above it. A counter that can also target the item on top keeps
its stop. When the player's hold-priority toggle is on, smart auto-pass
never skips: they get every window, including under their own triggers.

**The rule** (`buried_counter.go`, internal/legal). `readStack` records the
opponents' items that wait: each has at least one item above it, and every
item above it is an opponent's item that matches none of the saving kinds
on its own (#7173's harmless reading, a goad-ends trigger included). A cast
or activation whose every target is such an item carries
`answers_now: false`. Each target choice is its own move, so a counter's
move aimed at the item on top, or at an item with a threatening item or one
of the viewer's own above it, keeps its verdict, and holds the stop. The
browser and the MCP seat read a false verdict as no response, so neither
reader's rule changes.

**The hold toggle.** It is the browser's, and the server never sees it.
`autopassDecision.ts` checks it first on any stack (rule 6), before every
carve-out and before any verdict is read, so with it on every stack window
holds. `autopassDecision.test.ts` pins that for each stack shape these
amendments pass. The MCP seat and the arena read the default settings,
where it is off.

**Given up.** A counter "unless its controller pays" (Mana Leak, Arcane
Denial) waits too, though a Treasure trigger above the spell can give the
opponent the mana to pay by the time it is on top. A one-time stop, or the
hold toggle, still gives that window.

**Tests.** `buried_counter_test.go` (internal/legal) pins Counterspell false
under two harmless triggers, unchanged with the spell on top, under a
Murder aimed at the seat's creature and under the seat's own trigger, and
Stifle's move at the trigger on top kept. `smart_pass_agreement.json` gains
`counterspell_under_harmless_trigger` (pass) and
`counterspell_over_harmless_trigger` (stop).

**Measured.** `boteval arena --autopass` on pass41's 32 four-seat all-heuristic games (four tables, seeds 4100000 + 1000·t + g, g = 0–7, as listed on #7985), develop `41c9c0db4` against the branch: lockstep, rotation, `--block-grace 0`, `--max-think 10m`, turn budget 60, `GOMAXPROCS=1`, `work/s82-cards` dump with its 35 `reversible_card` printings flattened. This branch is stacked on #7991's, so the comparison is against that branch (identical games and counts to develop's). All 32 games are identical (63,537 windows). Stops 8,581 → 8,541 and false stops 2,596 → 2,558, all under an opponent's ability on top: Swan Song 17 → 5, Flare of Denial 17 → 6, Reprieve 17 → 7, Arcane Denial 15 → 8, Negate 8 → 2. Missed answers 112 → 114: twice the bot cast Mana Drain or Unwind at a spell still under a harmless trigger, where the same counter is offered again once the spell is on top (CR 117.4). The bot's 381 responses are unchanged.

### Amendment of 2026-12-24 (#7992): your own spell or ability on top of an opponent's item

**The problem.** You cast a spell or activate an ability in response to an
opponent's item, and you get priority again with yours on top (CR
117.3c). #7859 passes that window for your own trigger on top, but left
your own spell or activated ability out, so any response you held stopped
you straight away. Your item resolves first, and the opponent's can't
resolve until every player has passed with it on top (CR 117.4, 608.1), so
a response aimed at it is offered again then. pass41 counted 23 such stops
in 32 games, 20 of them idle.

**Owner decision (Ian, 2026-12-24), option 1 with a caveat.** With your
own spell or activated ability on top of an opponent's item, smart
auto-pass passes like #7859 unless a move answers your item. Caveat: keep
stopping if you hold another spell or ability you may want to put on top
of your own (a follow-up you could cast now, not only a matched answer).
And when the hold-priority toggle is on, smart auto-pass never skips:
every window, including under your own triggers.

**The rule** (`buried_counter.go`, internal/legal, widening #7906's). An
opponent's item waits when every item above it is one of the seat's own or
an opponent's harmless item. A move whose every target is a waiting item
carries `answers_now: false`. That is the response the caveat leaves out:
one aimed at the opponent's item below, which gets its own window. Every
other move keeps its verdict, so a move that answers the seat's own item
still stops it, and so does any follow-up it could put on top of its own
now: Lightning Bolt at a creature, Swords to Plowshares, a second pump. The
browser and the MCP seat read a false verdict as no response, so neither
reader's rule changes. Under the seat's own trigger on top the readers
already pass (#7859), and the verdict now says so too.

**The hold toggle.** As in #7906's amendment: the browser checks it first
on any stack (rule 6), so with it on every stack window holds, the seat's
own trigger, spell or ability on top included. `autopassDecision.test.ts`
pins it.

**Consequence.** Most of the stops pass41 counted were held by removal or
burn aimed at a creature (Rapid Hybridization, Swords to Plowshares,
Generous Gift), which the caveat keeps. What passes is a counter or other
stack-targeting move with nothing else held.

**Tests.** `TestAnswersNowOwnItemOnTopOfAnOpponents` (internal/legal) pins
Counterspell false at an opponent's spell under the seat's own spell or
ability, kept under a threat of theirs in between, and Lightning Bolt kept.
`smart_pass_agreement.json` gains `own_spell_over_opponent_spell_counter`
(pass) and `own_spell_over_opponent_spell_follow_up` (stop), and
`own_activation_over_opponent_spell` and
`opponent_trigger_over_own_trigger` now pass, with Counterspell's verdict
false there and in the #7859 frames.

**Measured.** `boteval arena --autopass` on pass41's 32 four-seat all-heuristic games (four tables, seeds 4100000 + 1000·t + g, g = 0–7, as listed on #7985), develop `41c9c0db4` against the branch: lockstep, rotation, `--block-grace 0`, `--max-think 10m`, turn budget 60, `GOMAXPROCS=1`, `work/s82-cards` dump with its 35 `reversible_card` printings flattened. Stacked on #7906's branch and measured against it. All 32 games are identical (63,537 windows). Stops 8,541 → 8,534 and false stops 2,558 → 2,551: 2 with the seat's own spell on top of an opponent's (23 → 21), and 5 under an opponent's harmless trigger above the seat's own item. Missed answers 114 → 114 and the bot's 381 responses are unchanged. The caveat keeps most of pass41's stops, which were held by removal and burn aimed at creatures.

### Amendment of 2026-12-24 (#7705): an extra-combat cast is read like an extra-combat row

**The problem.** #7311 keeps an extra-combat grant from matching an
opponent's combat, but read only activated rows. Take the Bait ("Untap
all attacking creatures and goad them. After this phase, there is an
additional combat phase", cast only during combat on an opponent's turn)
is a spell, so its `combat_grant` stopped you in the opponent's declare
attackers step, where nothing it does changes your blocks. pass30 counted
17 idle stops on it in 64 games.

**The rule.** A cast whose every declared `combat_grant` comes with an
extra combat (`extra_combat`) matches `combat_grant` only on the viewer's
own turn, as an activated row does (`castExtraCombatGrant`,
`ownCombatGrantsOnly`). The purposes read are the ones that speak for the
announcement: the card's, each chosen mode's, or the alternative cost's.
Take the Bait now declares its extra combat. Its `prevent` is unchanged:
it matches once blockers are declared with an attacker at you unblocked,
or a creature of yours blocking.

**A declaration corrected.** Valley Floodcaller's cast declared `pump`
and `combat_grant` for its "whenever you cast a noncreature spell"
trigger. Casting the Otter is a creature spell and fires nothing, so it
now declares `makes_blocker` alone, as Inspired Sprite and Skittering
Cicada do. It held 9 idle stops in the viewer's own combat.

**Given up.** The cast of Floodcaller no longer stops you so that a
second spell cast after it could pump and untap your creatures.

**Unchanged.** Every other cast that declares an extra combat (Overpowering
Attack, Grim Reaper's Sprint, Resurgence) declares no kind, so it has no
verdict to narrow. Illusionist's Gambit declares none: its only window is
an opponent's declare blockers step, where `prevent` matches whenever
`combat_grant` does.

**Tests.** `TestAnswersNowTakeTheBait`,
`TestAnswersNowExtraCombatCastMatchesOnlyTheSeatsOwnCombat` and
`TestAnswersNowValleyFloodcallerIsABlocker` (internal/legal) fail without
the change. Server-side only.

### Amendment of 2026-12-24 (#8052): a token maker counted by a combat doesn't hold an opponent's end step

**The problem.** The #6860 amendment matches any cast that declares
`makes_blocker` at an opponent's empty end step. Some instant-speed token
makers make their tokens only from a combat. Arachnogenesis's X is "the
number of creatures attacking you", Galadhrim Ambush's and Flurry of
Wings' X is the attacking creatures, Collective Override makes a Borg
for each attacking creature, Inkshield makes an Inkling for each 1 combat
damage it prevents, Right of Vengeance makes a token when a creature
deals you combat damage, and Desculpting Blast makes a Drone only if the
permanent it bounces was attacking. In an end step nothing attacks, and
no combat damage is left in the turn (CR 511.1, 513.1), so these make
nothing there. pass43 counted 26 stops on Arachnogenesis at opponents'
empty end steps in 32 four-seat games, and the heuristic seat cast it in
none of them.

**The rule.** A card whose every `makes_blocker` token is counted by a
combat declares `BlockersFromCombat` (catalog data, not on the wire; the
validator refuses it without `makes_blocker`). A cast whose purposes all
declare it (`castBlockersFromCombat`, read from the card, the chosen
modes or a spell-changing alternative cost, as the answers are) gets no
#6860 match in `castAnswersNow`. Its other kinds decide the verdict, so
the fogs among these cards carry `false` at that step, while the removal
halves (Right of Vengeance, Desculpting Blast) keep their Q1 class and
still stop you.

**Unchanged.** Druid's Deliverance (populate), Stone Idol Trap, Raise the
Alarm and every flash creature keep the end-step match. In combat the
declaration changes nothing: Arachnogenesis still matches an attacker at
you before blocks through `makes_blocker`, and its fog still matches once
blockers are declared. #6965's draw clause is unchanged.

**Tests.** `TestCombatTokenMakerAtAnOpponentsEndStep` (internal/legal)
fails without the change, and `TestCombatTokenMakersDeclareBlockersFromCombat`
(internal/decks) pins the seven cards. Server-side only.

### Amendment of 2026-12-24 (#7925): a sacrifice outlet answers a targeted removal only by giving up the target

**Problem.** An opponent's item that targets a permanent of the seat's
matches `sac_outlet` (#3555's Q1, `targetSavingKinds`): sacrificing the
target in response leaves the item without it. The match was kind-wide,
so every sacrifice-outlet move held the stop, whatever it sacrificed.
The enumerator offers one move per payment, and only a payment that gives
up a targeted permanent answers anything. Woe Strider's "Sacrifice
another creature: Scry 1." can never give up Woe Strider, so removal
aimed at it held the outlet for nothing. pass39's audit counted 3 such
idle stops in 96 games (seed 3900002, Ugin −3 and Oko +1 at Woe Strider).

**Decision.** When `sac_outlet` matches only through an opponent's items
aimed at the seat's permanents (`sacOnlyTargets`: no sweep, edict, target
on the seat itself or combat matches it), an activation's or a mana
ability's move matches `sac_outlet` only when its payment (the permanents
it sacrifices, exiles or returns, its source included when the cost
sacrifices it) gives up one of those targets (`sacPaymentNarrow`). A move
that gives up nothing keeps its verdict, as does a move that matches any
other kind, and owner answer 4's self-sacrifice reading is unchanged.
This reads #3555's Q1 as it was meant, so no new owner decision is
needed. A cast's sacrifice cost (`givesUpCreature`) is not narrowed here.

**Measured.** `boteval arena --autopass` on pass39's table T0
(`dimir-ninjas, boros-voltron, orzhov-aristocrats, atraxa-superfriends`),
8 four-seat all-heuristic games, seeds 3900000–007, lockstep, rotation,
`--block-grace 0`, turn budget 60, `GOMAXPROCS=1`, the `work/s82-cards`
dump with its 35 `reversible_card` printings flattened, develop
`131c86326` against the change: all 8 games identical (17,858 windows on
both). Stops 2,295 → 2,293 and false stops 480 → 478. Woe Strider's
matched false stop (1 → 0) is gone, and so is one of Viscera Seer's
(3 → 2), under an item aimed at a permanent it can't sacrifice. Missed
answers stayed at 42, and the bot responded in no removed stop.
`boteval strength --seeds 4` against the pin was identical on develop
`46bba1a8b` and the change: 16 / 24 (66.7%, 46.7–82.0%), Elo +120.
The suite was 2489 / 2756 on both (pin 825).

**Tests.** `TestAnswersNowSacOutletPaymentMustGiveUpATarget`
(internal/legal) fails on develop for removal at Woe Strider, at the
Bear (the Goat's payment) and at Woe Strider and the Goat. A Wrath of God
below and a blocked Bear keep every payment matched. Slaughter-Priest of
Mogis's and Dreadmobile's rows under a Murder now match only the payment
that sacrifices the Murder's target.

### Amendment of 2026-12-25 (#8086): an activated row that only grants combat keywords declares `combat_grant`

**Problem.** Sunhome, Fortress of the Legion's "{2}{R}{W}, {T}: Target
creature gains double strike until end of turn" declared its target entry
(`BenefitUntilEOT(0, 0, 0, "double strike")`) and no answer kind. An
undeclared row keeps no verdict (ADR 0142 owner answer 3), so it held a
stop under every opponent's item, in every step: pass44 saw it twice in one
opponent's upkeep (seed 4405002 T14). Boros Charm's double-strike mode
already declares what such a grant answers, `combat_grant`.

**Decision.** The registry derives the kind (`effects.CombatKeywordGrantRow`,
run in `FileDef` beside #7915's `EdictSacrifices`). An activated row gets
`combat_grant` when it declares no kind of its own, is instant speed (not
sorcery speed, loyalty, equip, reconfigure or class level), has no mode,
gives up no permanent as a cost, and its Purpose is only target entries,
each a benefit until end of turn of no power or toughness whose keywords
are all combat keywords: evasion (flying, menace, fear, intimidate, skulk,
shadow, horsemanship, every landwalk), first strike, double strike,
trample, vigilance and reach. Such a row then stops where a combat involves
the seat, narrowed as every `combat_grant` row is (#7111, #7278, #7109),
and no longer under an opponent's item outside it. 84 rows qualify.

Haste, lifelink and deathtouch are left undeclared, because they act
outside combat too (a {T} ability, any damage the creature deals), and a
missed answer costs the player more than an extra stop. So are rows with a
sacrifice, exile or return cost, which are sacrifice outlets as well, and
every protecting keyword. The player's hold-priority toggle still stops at
every window, and manual priority is unchanged.

**Tests.** `TestAnswersNowCombatKeywordGrantRow` (internal/legal) fails on
develop for Sunhome under an opponent's spell in their upkeep and under an
opponent's removal at the seat's creature, and holds its stop in the seat's
own attack and while its creature blocks.
`TestCombatKeywordGrantRowsDeclareCombatGrant` (internal/decks) pins the
derivation on the filed catalog. Server-side only; no wire or snapshot
change.

### Amendment of 2026-12-25 (#8086, second half): an activated row that only grants protecting keywords declares `protect` or `survive`

**Problem.** The amendment above left rows of protecting keywords
undeclared. Crimson Acolyte's "{W}: Target creature gains protection from
red until end of turn" and Ulrich's Kindred's "{3}{G}: Target attacking
Wolf or Werewolf gains indestructible until end of turn" declare their
target entry and no answer kind, so each held a stop under every
opponent's item, in every step. Mother of Runes, Giver of Runes and Gods
Willing already declare what such a grant answers: `protect`.

**Decision.** The registry derives the kind for the same shape as
`combat_grant` above (`effects.ProtectiveKeywordGrantAnswers`, run in the
same pass): a row of hexproof, shroud or protection alone declares
`protect`, a row of indestructible alone declares `survive`, and a row of
both declares both (ADR 0142's `AnswerProtect` and `AnswerSurvive`). A row
that mixes a protecting keyword with any other keyword declares nothing
new. 8 rows qualify: Crimson Acolyte, Obsidian Acolyte, Goblin Wizard,
Willow Priestess, Plaxcaster Frogling, Shell Skulkin, Svyelunite Priest
(`protect`) and Ulrich's Kindred (`survive`). Such a row now stops where a
removal threatens the seat's permanent, and no longer under an opponent's
draw spell. How a `protect` row reads an opponent's untargeted edict or
sweep is #7915's open owner question, which this doesn't settle. The
hold-priority toggle and manual priority are unchanged.

**Tests.** `TestAnswersNowProtectiveKeywordGrantRow` (internal/legal) fails
on develop for Crimson Acolyte under an opponent's Opt in their upkeep and
for Ulrich's Kindred under an opponent's Opt in the seat's attack, and
holds the stop under a Lightning Bolt at the seat's creature and a Murder
at the attacking Kindred. `TestCombatKeywordGrantRowsDeclareCombatGrant`
(internal/decks) pins both derivations on the filed catalog. Server-side
only; no wire or snapshot change.

### Amendment of 2026-12-25 (#8108, #8109): #7991's verdict for turning face up, and in an emptied declare blockers step

**The problem.** pass47 replayed 64 four-seat games' windows through the
browser's rule and found two gaps in #7991's pass:

- **#8108.** `own_declare_idle.go` gave its `answers_now: false` to casts
  and activations, not to special actions. Turning a face-down creature
  face up has no verdict there, and the browser counts it as a play by
  default (#2861), so the ticked declare attackers step still stopped:
  seed 4715000 turn 6, a manifested Kwain after Reality Shift exiled the
  seat's only attacker. The browser also read only a `true` verdict on a
  special action (#7547), so a `false` one would not have been enough on its
  own.
- **#8109.** An opponent removed every attacker in the declare attackers
  step (Reality Shift, Path to Exile, Aetherize, Swords to Plowshares).
  Attackers were declared, so the declare blockers step still happens (CR
  508.8 skips it only when none are), but nothing is attacking (CR 506.4):
  nobody can block, and no combat damage is dealt. The browser stopped at
  its ticked declare blockers box for any held instant with no verdict,
  while the port passed, since its combat window needs an attacker. There
  were 5 such frames in the 64 games.

**The rule.** This applies #7991's decision as worded ("passes unless a move
is a matched answer") to both cases. `ownDeclareIdle` holds in the seat's
own declare blockers step as well as its declare attackers step, under the
same conditions: no creature attacking, an empty stack, a main phase still
to come, and no floating mana. A special action with no verdict reads it as
a cast does (`special_actions.go`). Both readers treat a `false` verdict on
a special action as no response, as #4734 treats one on a cast:
`responseWindow.ts` `classifyWith` returns `none`, and
`mcpseat.moveIsResponse` returns false. In the viewer's own sorcery window
a special action is still a play. Today the server sends `false` on a
special action only in these two windows.

**Consequence.** If an opponent removes your last attacker, turning a
face-down creature face up, or holding an instant, no longer stops you in
your own declare attackers or declare blockers step. Your postcombat main
phase does. A one-time stop on the step still holds, and so does the hold
toggle once a stack is live.

**Tests.** `own_declare_idle_test.go` (internal/legal):
`TestAnswersNowOwnDeclareBlockersAfterEveryAttackerLeft` and
`TestAnswersNowOwnDeclareIdleTurnFaceUp` both fail on develop.
`responseWindow.test.ts` pins a false special action as `none`.
`smart_pass_agreement.json` gains two pass frames, read by the browser, the
MCP seat and the arena harness:
`own_declare_attackers_nothing_attacking_turn_face_up` and
`own_declare_blockers_every_attacker_left`.

**Measured.** pass47's 15 games that held the evidence frames, run with `boteval arena --autopass --oracle-text`: seeds 4700000–004 on `esper-control, izzet-spellslinger, azorius-counters, dimir-ninjas`, 4715000–001 on `esper-control, azorius-counters, group-hug, dimir-ninjas`, and 4716000–007 on `atraxa-superfriends, mono-blue-artifacts, esper-control, izzet-spellslinger`. Settings: lockstep, rotation, `--block-grace 0`, `--max-think 10m`, turn budget 60, `GOMAXPROCS=1`, `work/s82-cards` dump with its 35 `reversible_card` printings flattened. Develop `651c07579` (roll-up 83) against the branch. All 15 games are identical, and so is every count the harness keeps (40,042 windows, 5,847 stops, 2,050 false stops, 97 missed answers): it reads the MCP seat's port, which already passed these windows. A replay of the dumped windows through the browser's `autopassDecision` at the default settings (not committed) counted 457 windows in the seat's own declare attackers or declare blockers step with nothing attacking and the stack empty. On develop 6 of them stopped: Turn face up Kwain twice (seed 4715000 turn 6, both steps), and Generous Gift, Pongify, Rapid Hybridization and Beast Within once each in declare blockers. On the branch none did, and the bot acted in none of them. Browser stops 2,246 → 2,240, and browser/port disagreements 221 → 215 over 15,744 replayed windows. With the hold toggle on, every stack window still stops on both builds.

### Amendment of 2026-12-25 (#8126): a `protect` row answers a counter at your own spell only if it makes spells uncounterable

**Problem.** An opponent's item that targets one of the seat's own spells
or abilities on the stack (a Counterspell at it) matched `protect` for the
whole window, so every `protect` row answered now. pass48 saw Teferi's
Protection hold the only stop under An Offer You Can't Refuse at the seat's
Lost Jitte (seed 4800001, turn 10). Hexproof, shroud, protection and
phasing reach permanents and players, never a spell on the stack. Only a
clause that makes spells uncounterable, such as Veil of Summer's "Spells you
control can't be countered this turn", saves the spell.

**Decision.** That match is kept apart (`protectOnlyStack`, set like
#7540's `protectOnlyYou`: no other item and no combat matches `protect`).
`playerProtectNarrow` then drops `protect` for a row unless its card's
Oracle text says something "can't be countered". A card's own "This spell
can't be countered" doesn't count. The card is read the way #7540 reads
`savesPlayer`, under the owner's decision of 2026-12-23. A card with no
readable text keeps the match. When `protect` also matches through another
item or a fight, every `protect` row keeps it, as before. A counter, a copy
or Remand aimed at the opponent's item still stops the seat through its
target. The hold-priority toggle and manual priority are unchanged.

**Tests.** `TestAnswersNowProtectUnderACounterAtYourSpell` (internal/legal)
fails on develop. Under an opponent's Counterspell at the seat's Opt,
Teferi's Protection and Heroic Intervention read false and Veil of Summer
reads true. With no text installed, all three keep their match. Under a
Murder at the seat's bear, or a Counterspell over that Murder, the rows
keep it too. `TestUncountersReadsTheCardsText` pins the clause read.
Server-side only; no wire or snapshot change.

### Amendment of 2026-12-25 (#8171): a body-only spell whose text names no harm reads as `value`

**Problem.** An opponent's untargeted instant or sorcery reaches the seat
(a possible wipe, edict or steal, CR 115.10) unless its declaration says
`value`, so it holds every saving row at the table. #7078, #7167 and #7193
declared `value` on the rows they found, card by card. 478 untargeted,
non-modal rows still declare a body (`Draws`, `Tutors`, `Lands`, `Tokens`,
`ExtraTurns`, a life drain) and no answers. pass50 saw Carrion Feeder hold
the only stop under an opponent's Explore (seed 5500000, turn 2), Heroic
Intervention under Exsanguinate (5502005, turn 6) and Viscera Seer under
Migratory Route (5512004, turn 9).

**Decision.** In `untargetedSpellReaches`, a spell whose chosen answers are
none, whose declaration names a body and no sweep, and whose Oracle text
names no harm (`bodyOnlySpell`) no longer reaches: only `restrict` and
`graveyard` match it, as for a declared `value` spell. The body alone can't
decide it, since Ill-Timed Explosion declares `Draws` and deals damage to
each creature. So the card's text is read the way #7540 and #8126 read a
row's, as plain words with no new pattern: destroy, exile, sacrifice,
damage, return, control, a -N/-N, counter, tap, phase, fight, become,
cast, copy, discard, goad, "can't", proliferate, attach, face down,
transform, choose, vote and the mass nouns a sweep names ("each
creature", "all permanents", "nonland permanent") keep it reaching. A
card with no readable text and a row that declares nothing still reach,
as before. A life drain (Exsanguinate) is read as #7193 read Bond of Agony:
it touches no permanent. The hold-priority toggle and manual priority are
unchanged.

**Tests.** `TestAnswersNowBodyOnlySpellIsValue` (internal/legal) fails on
develop. Explore, Demonic Tutor and Exsanguinate match only `restrict` and
`graveyard`. Ill-Timed Explosion and an Explore with no text installed
still hold every saving row. Server-side only; no wire or snapshot change.

### Amendment of 2026-12-25 (#8185): a sweep of only your own permanents answers nothing

**Problem.** #7842 made Aetherize ("Return all attacking creatures to their
owner's hand") `answers_now: false` only when nothing is attacking. In your
own combat, only you have declared attackers (CR 508.1a), so every attacking
creature is yours and the spell would bounce only your own attack. Its row
still declares only `remove`, which keeps no verdict (Q1), so rule 7's
combat window held for it in your declare attackers and declare blockers
steps. pass51's audit (24 four-seat games on develop `7a1829317`, seeds
5100000 + 1000·t + g) saw it hold 23 stops in esper-control's own combats,
19 of them with nothing else held. The bot never cast it on its own turn.

**Decision.** With the stack empty, `emptySweepVerdict` reads the class for
an opponent's permanent, not for any permanent. A cast that declares only
`remove` and `value`, with no modes and no targets, whose named class holds
only your own permanents, carries `answers_now: false`. One own permanent
keeps the old reading: an attacker of yours that a creature blocks, under a
bounce sweep (`sweepSavesOwn`). Returning it to your hand before combat
damage saves it, so there Aetherize keeps no verdict. With anything on the
stack the class is read as before, because a sweep can still save your
permanent from an opponent's item (Evacuation under removal). An opponent's
combat is unchanged, since their attackers are theirs. Every move #7842
leaves alone is still left alone. The hold-priority toggle, the stops grid
and manual priority are unchanged.

**Tests.** `TestAetherizeInYourOwnCombatAnswersNothing` (internal/legal)
fails on develop. Aetherize reads false in your own declare attackers step
and in your own declare blockers step with nothing blocked.
`TestAetherizeKeepsNoVerdictWhereItCanStillMatter` keeps no verdict with your
attacker blocked, under an opponent's spell during your attack, and in an
opponent's attack. The change is server-side only, with no wire or snapshot
change.

### Amendment of 2026-12-25 (#8236): a search punisher answers an opponent's search on top of the stack

**Problem.** Wan Shi Tong, Librarian and Archivist of Oghma pay out
"whenever an opponent searches their library", and Opposition Agent
controls that search and takes what it finds. All three have flash. Cast
while an opponent's tutor or fetch is on the stack, the permanent resolves
first (CR 405.5, 608.1) and is on the battlefield for the search. Cast
afterwards, it gets nothing from that search. The server marked the cast
`makes_blocker` and `false` there, so smart auto-pass passed the window.
The bot makes the play (#6696, `Config.FlashBeforeSearch`): pass52 saw it
cast Wan Shi Tong under an opponent's Myriad Landscape while smart
auto-pass passed (seed 5200000, turn 10).

**Decision.** When the top item of the stack is an opponent's and searches
its controller's library, a cast of a permanent that pays out on that
search is `answers_now: true` (`searchPunisherVerdict`). "Pays out" is
`game.PaysOnOpponentSearch`: a triggered row that declares `Fires:
opponent_search`, or `Spec.ControlsOpponentsSearches`. A search is read off
declarations only (ADR 0126, #7519's ratchet): a spell that declares
`SearchesLibrary`, or an ability whose row declares `Lands` or `Tutors`
(a fetch land, Evolving Wilds, Myriad Landscape). A tutor trigger that
declares nothing (Ranger-Captain of Eos) is not read. Only the top item counts. A
search buried under another item is offered again once it is on top, as
#7906 waits for a buried target, and nothing above it resolves the search
first. The seat's own search, any other flash creature, and the
hold-priority toggle and manual priority are unchanged.

**Tests.** `TestAnswersNowSearchPunisherUnderAnOpponentsSearch`
(internal/legal) fails on develop. The cases are Harrow, Beseech the
Queen and Evolving Wilds' fetch. `TestAnswersNowSearchPunisherOtherwiseUnchanged`
keeps a draw spell, the seat's own Harrow, a Harrow under a Divination and
Ranger-Captain of Eos's sacrifice unmatched. Server-side only; no wire or snapshot change.

### Amendment of 2026-12-25 (#8254): a trigger that counters your spell without a target is aimed at it

**Problem.** #8126 matches `protect` for an opponent's item that targets
your spell or ability on the stack, and narrows it to a row that makes
spells uncounterable (Veil of Summer). An opponent's ward trigger ("counter
that spell or ability unless its controller pays {2}", CR 702.21a) and
Vexing Bauble's "counter that spell" have no target: the item they counter
is the one their triggering event names. So the answer window never saw
them aimed at your spell, and Veil of Summer was `answers_now: false` under
them. Smart auto-pass passed the one window where it saves the spell
without the payment.

**Decision.** A catalog trigger row declares what it counters as data
beside its effect: `CountersEventSpell` (#7855, the spell whose cast
triggered it) or the new `CountersEventItem` (the spell or ability that
made its permanent, or its controller, a target: ward and its ward-shaped
rows, Reality Smasher, Parnesse, Kira). `Game.CounteredItemForEffect`
reads either. An opponent's such trigger aimed at your item is read as a
Counterspell at it is: it matches `protect`, and only a row that makes
spells uncounterable answers it. It also stops counting as a harmless item
for #7173's and #7906's buried readings. A face-down permanent's ward {2}
is a keyed body with no catalog row, so it is read by its body key,
`game.FaceDownWardBodyKey` (#8269). The hold-priority toggle, the stops
grid and manual priority are unchanged.

**Tests.** `TestAnswersNowProtectUnderATriggerThatCountersYourSpell`
(internal/legal) fails on develop: Veil of Summer reads `true` under a ward
trigger, a face-down permanent's ward {2} and Vexing Bauble's trigger at
your spell, and `false` under a ward trigger at another opponent's spell. Teferi's Protection and Heroic
Intervention read `false` throughout. Server-side only; no wire or snapshot
change.

### Amendment of 2026-12-25 (#8281): a pump or a fog answers only a sweep that deals damage or cuts toughness

**Context.** #7704 narrowed `survive` by what a sweep does (`Sweep.How`), but
`pump` and `prevent` still matched under every sweep. Power and toughness save
a creature only from damage or a toughness cut (CR 704.5f, 704.5g), and a
prevention effect stops only damage (CR 615). pass54's audit saw Steel
Overseer's +1/+1 counters held at `answers_now: true` under an opponent's
Elspeth, Sun's Champion −3, "Destroy all creatures with power 4 or greater",
where a counter can only push your creatures into the sweep.

**Decision.** `sweepSavingKinds` leaves `pump` out of the saving kinds for a
sweep whose every declared `How` is destroy, exile or bounce. It leaves
`prevent` out for one whose every `How` is destroy, exile, bounce or a -X/-X
cut. `sweepReach`, which lets a self-counters row (#7227) match under a
sweep, is set only by a sweep that keeps `pump`. Damage sweeps, undeclared
sweeps and untargeted spells that declare no sweep are unchanged. A sacrifice
sweep (an edict) is unchanged too, because what answers an edict waits on
#7915. The hold-priority toggle, the stops grid and manual priority are
unchanged.

**Tests.** `TestAnswersNowPumpReadsWhatASweepDoes` (internal/legal) fails on
develop: Steel Overseer and Evolution Witness's adapt are `false` under Day of
Judgment and `true` under Pyroclasm. #7704's table
(`TestAnswersNowSurviveReadsWhatASweepDoes`) now expects the new kinds. The
change is server-side only, with no wire or snapshot change.

### Amendment of 2026-12-25 (#8347): after first-strike damage, only creatures still to deal damage keep combat answers

**Problem.** The first-strike damage step matched combat the way declare
blockers does: a creature of yours blocking or blocked matched `protect`,
`survive`, `sac_outlet` and `prevent`, and an unblocked attacker at you
matched `protect` and `prevent`. After that step's damage, though, only
creatures that had neither first strike nor double strike as it began, and
creatures with double strike, deal combat damage again (CR 510.4). So when
your first striker had killed its blocker, when your blocker had survived a
first striker without double strike, or when a first striker had already
hit you unblocked, Selfless Spirit, a regeneration row or a Fog was
`answers_now: true` with nothing left for it to answer. pass56 counted 27
such stops in 16 games and the bot used none of them.

**Decision.** In the first-strike damage step, a creature of the seat's
counts for the saving kinds only while a creature it fights (an attacker
it blocks, or a creature blocking it) is still to deal regular combat
damage. An unblocked attacker at the seat counts for `protect` and
`prevent` only while it is still to deal regular damage. `pump` and
`combat_grant` match while a creature of the seat's in combat is either
still in danger or still to deal damage itself. "Still to deal regular
damage" is the engine's own record (`Game.DealsRegularCombatDamageForEffect`,
which reads `participatesInStepLocked`), so a creature that loses first
strike in the window still counts. Declare blockers is unchanged. Owner
answer 4 ("Sacrifice this creature" on an attacking or blocking creature),
an opponent's item on the stack, the hold-priority toggle, the stops grid
and manual priority are unchanged.

**Tests.** `TestAnswersNowFirstStrikeDone` (internal/legal) fails on
develop. Your first striker that killed its blocker matches nothing, and
an opponent's first striker that hit you unblocked matches nothing. A
double striker keeps `pump` and `combat_grant`, a first striker whose
blocker survived keeps every kind, and a regular attacker beside the first
striker keeps `protect` and `prevent`. `TestAnswersNowByKind`'s new case
reads your blocker after a first striker as `pump` and `combat_grant`
only. The smart-pass agreement fixture gains
`first_strike_step_your_blocker_survive_done` (pass), and its blocker
frame now faces a double striker. Server-side only; no wire or snapshot
change.

### Amendment of 2026-12-25 (#8356): a blocked or blocking creature is in danger only while its fight could kill it

**Problem.** In declare blockers and the first-strike damage step, a
creature of yours that was blocking or blocked matched `protect`,
`survive`, `sac_outlet` and `prevent`, whatever it fought. Edgar Markov
(8/8) blocked by a 1/1 held Viscera Seer, and an Archangel of Thune blocked
by a 2/2 Wolf held Teferi's Protection. A save, a sacrifice outlet or a fog
for a creature the fight can't kill answers nothing in that combat.

**Decision.** In both steps, a creature of the seat's that is blocking or
blocked counts for those four kinds only while the creatures it fights
could deal it lethal combat damage (`Game.CombatCouldBeLethalForEffect`).
Those creatures are the attackers it blocks, or the creatures blocking
it. Each one counts at its full combat damage, as if it assigned all of
it to this creature, so a split among blockers (CR 510.1c) never
undercounts. It counts once per damage step still to come: twice for
double strike and three times for triple strike in declare blockers, and
after first-strike damage only for a creature still to deal regular
damage (#8347). Any damage from a deathtouch source is lethal
(CR 702.2c). Damage already marked counts against the threshold
(CR 704.5g). Prevention and protection aren't read, so a creature they
would save still keeps the stop. The board is read as it is: a pump or a
keyword an opponent gives one of those creatures goes on the stack, and
the seat gets priority again in the same step once it resolves
(CR 117.3b, 117.4), so the read is made again then. Unchanged: `pump` and
`combat_grant`, the unblocked-attacker reads (#7261, #7702), owner
answer 4 (ADR 0142; `ownBlocked` still holds every blocked attacker,
#7300), the Ballista rule (#7457), an opponent's item on the stack, the
hold-priority toggle, the stops grid and manual priority.

**Tests.** `TestAnswersNowCombatLethal` (internal/legal) fails on
develop: your 5/5 blocking a 2/2, your 5/5 blocked by a 2/2 and by a 0/4
wall match only `pump` and `combat_grant`. An even trade, a deathtoucher,
a double striker and a bigger blocker keep every kind.
`TestAnswersNowCombatLethalTwoBlockers` adds two blockers' damage, and
`TestAnswersNowCombatLethalKeepsOwnerAnswer4` keeps Ranger-Captain's
self-sacrifice. `TestAnswersNowProtectWithABlockToo`'s attacker gains
deathtouch so its blocker is still in danger. Server-side only; no wire or
snapshot change.

### Amendment of 2026-12-25 (#8085): a spell that can only change targets waits for a target

**The problem.** Deflecting Swat declares `remove`, so Q1 gave it no
verdict and it stopped the seat under any opponent's item, though changing
the targets of an item that has none does nothing (CR 115.7). pass44's 64
games (seeds 4400000 + 1000·t + g) had 4 such stops in an opponent's upkeep
or draw step, under Morska, Undersea Sleuth's "investigate" and Psychosis
Crawler's drain. The seat cast it in none of them.

**Owner decision (2026-12-25): yes.** This narrows Q1 for these spells. A
move that carries no verdict, and whose every target is a stack item in a
slot that only redirects (`slotOnlyRedirects`), is `false` while no item on
the stack has a target (`redirectVerdict`). While any item has one, whoever
controls it and whatever it is aimed at, the move keeps today's stop.

Unchanged: counterspells, which declare `remove` and are no redirect; a
slot that also copies; Spellskite and Bolt Bend, which declare `protect`
alone and carry a verdict already (#7416).

**Tests.** `answer_window_untargeted_redirect_test.go` (internal/legal):
`TestAnswersNowSwatWithNoTargetOnTheStackIsFalse` fails without the change,
and three guards keep the stop with a target on the stack and for
Counterspell. Server-side only; no wire or snapshot change.

### Amendment of 2026-12-27 (#8774): an automatic pass names its snapshot

**The problem.** `pass_priority` did not say which window it was for. With
one seat open on two devices, both auto-passed the same window. The first
pass landed and the table moved on; if the seat held priority again by the
time the second arrived, that window was passed too. With 60 ms of extra
latency on one device, a two-player game went from upkeep to cleanup without
stopping in the active player's main phase.

**Decision.** A pass the client makes by itself carries `if_seq`, the `seq`
of the snapshot it was decided on. The server compares it with the room's
`seq` under the room lock and refuses a mismatch with `stale_seq`. The client
already keeps a refused automatic pass quiet, and decides again on the next
snapshot. Any newer `seq` refuses, even one that left the window alone:
deciding again costs one round trip, and judging whether a change mattered
would repeat the decision on the server.

A pass the player clicks carries no `if_seq`, so a click is never lost to an
unrelated change. The field is optional, so an older client or server behaves
as before.

**Tests.** `TestStalePassIsRefused` (internal/ws) and
`tests-e2e/tests/two-devices-8774.spec.ts`.

**After a reconnect the client decides again.** It passes a frame once, and a
pass that dies with the socket brings no newer frame, so the table waited on
a seat that said it had passed. The first snapshot after a reconnect clears
that memory. If the pass had landed after all, `if_seq` refuses the second.
Test: `tests-e2e/tests/dropped-action.spec.ts`.

**A press on Next waits for the last pass's answer.** Until the server
answers, the screen shows a window already passed, so the client drops a
second press instead of sending it into the next window. The press after the
answer is sent as before (owner decision, 2026-12-27). Test:
`tests-e2e/tests/double-pass.spec.ts`.

### Amendment of 2026-12-27 (#8909): the priority an undo gives back is the player's

Undoing an automatic pass did nothing: the undo made a new frame, the client
decided that frame like any other, and passed again about a tenth of a second
later. The seat's undo for the turn was spent. The same happened to the attack
that `hasDeclaredAttackers` keeps an undo in reach for.

Now, after the viewer's own undo, no mode passes the priority it gave back, Skip
to my turn included (`undoneHere`, among rule 1's holds). It ends with the
viewer's next action, when a later frame shows them without priority, when they
press Skip to my turn, or if the server refused the undo. The "Passed for you"
line goes away with the pass it was about.

**One undo takes back the move too (owner decision, 2026-12-27).** A cast or an
attack that a pass followed by itself is two actions to the server and one move
to the player, who has one undo a turn by default. The dock's Undo and its key
now take back the passes the client made by itself and the move under them, for
one undo. The "Passed for you" line's Undo names the pass, so it still takes
back only that.

The client marks those passes `automatic`: every auto-pass, and the pass that
follows **Attack with N** and **No blocks**. Its Undo sends `past_automatic`.
The server walks down the caller's own entries from an automatic pass, over
other automatic passes and standing answers, to the first real move. With
none in reach (another player's action or a bot's is under the pass, the clone
is gone, or a secret vote was revealed since) it takes back the pass alone, as
before. Both params are optional, so an older client or server behaves as it
did.

**Tests.** `undo_past_automatic_test.go` (internal/ws).

### Amendment of 2026-12-27 (#8258): "tap target creature" stops only around combat

**The problem.** A row that taps a target creature declared nothing, so its
move carried no verdict and stopped its controller under every opponent's
item and in every key window. Drowner of Hope with one Eldrazi Scion stopped
the player under an opponent's harmless ability and at each end step.

**Owner decision (2026-12-27):** "Tap target creature" stops smart auto-pass
only around combat: before attacks on an opponent's turn, and before blocks
on yours.

**The windows.** An attacker and a blocker must both be untapped (CR 508.1a,
509.1a), and tapping one already declared changes nothing in that combat. So
each half has one window, the last priority before the declaration:

| Turn | Window | The target must be |
|---|---|---|
| An opponent's | beginning of combat (CR 507.2) | a creature of the active player's that could be declared as an attacker |
| Yours | declare attackers, once attackers are declared (CR 508.2) | a creature that could be declared as a blocker of one of your attackers |

A move whose targets fail the test is `false`, as every such move is in every
other window. Three existing rules carry over:

- At your own beginning of combat with no opponent's item on the stack the
  move carries no verdict, as an `animate` or `combat_grant` move does
  (2026-10-31): no stop by default, and one if you ticked the step.
- Under an opponent's item that threatens nothing of yours the match waits
  for the empty stack, which follows in the same step (#7852, #7924). Under
  one that does threaten you, a Murder at the tapper, it holds.
- Under your own trigger it waits too (#7434).

**The declaration.** `Purpose.TapsCreature`, on an activated row whose whole
effect is to tap the creature or creatures it targets. No existing kind has
this meaning: `combat_grant` starts after the declaration, and `restrict`
matches an opponent's upkeep and every spell of theirs. It isn't a new kind
either, because a kind is on the wire and the bot reads `purpose.answers` to
price a {T} row. The field is stripped from the view, so the bot plays as it
did. Seven rows that declared `restrict` (Squall Drifter, Old Guard) keep it
for the bot and set the field, which decides the window.

Not declared, and unchanged: a row that also stuns, holds its target tapped,
adds a counter, exiles, takes control or fights; one that taps or untaps; one
that can tap an artifact, a land or any permanent; a modal row; the two
forecast rows, which work only in their owner's upkeep; and spells, triggers,
loyalty and sorcery-speed rows.

**Tests.** `answer_window_tap_creature_test.go` (internal/legal), five
frames in `smart_pass_agreement.json` that the browser and the MCP seat read,
and `TestTapCreatureRowsDeclareTapsCreature` (internal/cards/effects/tests/t),
which fails on a row that only taps a creature and doesn't declare it, or
declares it and does more. No wire or snapshot change.

### Amendment of 2026-12-27 (#7787): a counter at a spell that can't be countered answers nothing

**The problem.** A counterspell declares `remove`, which keeps no verdict
(Q1), so the client read its `targets_stack` as a response. Counterspell,
Dispel and Force of Negation stopped their holders under an opponent's
Supreme Verdict, Void Rend or Niv-Mizzet, Parun, where the counter resolves
and does nothing (CR 101.2): 39 stops in the issue's 32 games.

**Decision.** A cast with no verdict carries `answers_now: false`
(`counterVerdict`, `answer_window_uncounterable.go`) when its every target
is a spell or ability on the stack that can't be countered, picked by a
clause the card declares only counters it (`TargetPurpose.Counters`,
`effects.CountersTarget`). "Can't be countered" is the engine's one gate
(`SpellCantBeCounteredForEffect`, `AbilityCantBeCounteredForEffect`), which
the stack view's `cant_be_countered` chip reads too (#1553, #2014), so a
spell covered by a mana rider, a mark or a permanent reads the same. What
is left of such a cast is its riders (Arcane Denial's draws, Rewind's
untap), which are value, and a value cast holds no stop under an opponent's
item (#2877). The heuristic already declines these casts (#7027).

`Counters` is a fact declared on the card (ADR 0126), not read from its
text (#7519). It is declared on the counterspells the arena decks hold: An
Offer You Can't Refuse, Arcane Denial, Counterspell, Dispel, Dovin's Veto,
Fierce Guardianship, Flare of Denial, Force of Negation, Mana Drain, Muddle
the Mixture, Negate, Plasm Capture, Rewind, Spell Pierce and Unwind. It is
not on the wire.

**The later window.** The verdict is read for the window the seat is in. A
spell that stops being uncounterable (its Prowling Serpopard dies) does so
through something above it on the stack, so the seat gets priority again
before the spell resolves (CR 117.4), and the counter has no verdict then.

These keep the verdict they had:

- a clause that declares no `Counters`: Unsubstantiate returns its pick and
  Mindbreak Trap exiles it, which still does something to a spell that
  can't be countered;
- an announcement that answers anything besides `remove` and `value`;
- a move with any target that can be countered, or that isn't on the stack;
- a modal spell. An activation (Glen Elendra Archmage's row) kept it here
  too; the amendment on activated counters below reads it;
- Flusterstorm, left undeclared: its storm copies may choose new targets;
- a cast whose payment gives up a permanent an opponent's item targets, or
  any permanent where `sac_outlet` matches otherwise (`paymentAnswers`):
  sacrificing a creature to Flare of Denial under Supreme Verdict is an
  outlet whatever the counter does (ADR 0142's owner answer 4). Flare of
  Denial cast for mana there is `false`;
- a move another rule already gave a verdict.

**Tests.** `answer_window_uncounterable_test.go` (internal/legal):
Counterspell at Supreme Verdict, at a spell marked uncounterable and at a
creature spell under Prowling Serpopard is `false`, and each fails without
the change. The Serpopard test plays the
later window through the engine from every seat. Unsubstantiate,
Flusterstorm, Mystic Confluence, a counterable target and Flare of Denial's
sacrifice keep theirs. Server-side only; no wire or snapshot change, and
the smart-pass agreement fixture is unchanged.

### Amendment of 2026-12-27 (#7805): a second counter at a spell your counter already targets waits

**The problem.** After you counter an opponent's spell you get priority
again with your counter on top, and a backup counter held at the same spell
stopped you: 21 stops in #7805's 32 games. Casting it then changes nothing.
#7992 (above) has since passed most of these, where nothing below your
counter threatens you. It keeps the stop when something does: their
Divination, their Murder on your creature above it, and your Counterspell
at the Divination on top still held Negate at the Divination.

**Decision.** `counterVerdict` (#7787, above) also counts a pick as
answered when a spell the seat controls targets it through a clause
declared `Counters`, sits above it on the stack, and has no item of any
other player above it (`ownCounterAims`, `answer_window_own_counter.go`).

**The later window.** Everything above the seat's counter is the seat's
own, so its counter is the next thing but the seat's own items to leave the
stack, and every player gets priority before anything else resolves
(CR 117.4). If the counter's "unless" is paid, its condition is false or its
target is illegal, the spell is still there, no counter of the seat's
targets it any more, and the backup has no verdict in that window. An
opponent's answer to the counter goes on the stack above it, and the backup
has no verdict under that either.

This is narrower than the issue asked, which kept the backup's verdict only
under an item that targets the seat's counter. Any other player's item above
the counter resolves first, and can take the backup away (a discard,
"players can't cast spells") or stop the counter without targeting it. Where
those items are all harmless, #7992 still passes.

These keep the verdict they had: a counter redirected at a spell above it,
which resolves too late; a counter beside the seat's own Unsubstantiate,
which declares no `Counters`; a counter another player controls, a
teammate's included; and everything #7787 keeps.

**Tests.** `answer_window_own_counter_test.go` (internal/legal): Negate at
the Divination above is `false`, and fails without the change. Six boards
and the redirected counter keep the stop.
`TestAnswersNowSecondCounterGetsALaterWindow` plays the pass through the
engine from every seat: Spell Pierce paid for, a counter that does nothing,
and a counter an opponent counters each give the seat priority with the
Divination still on the stack and the backup's stop back, and
`TestAnswersNowSecondCounterInATeamGame` plays one in Two-Headed Giant. Server-side only;
no wire or snapshot change, and the smart-pass agreement fixture is
unchanged.

### Amendment of 2026-12-27 (#7806): the catalog's plain counterspells declare `Counters`

#7787 declared `TargetPurpose.Counters` on the 15 counterspells the arena
decks hold. It is now on 205 more, 220 in all: every single-faced, non-modal
instant whose clauses that target the stack only counter their pick, and
that does nothing else that could answer the window. Each was read against
its Oracle text.

Left undeclared, so each keeps its stop:

- copies and storm (Flusterstorm, Lose Focus): a copy may choose new
  targets;
- modal, spree, split and entwined spells;
- life for the caster (Absorb, Fall of the Gavel, Offering to Asha,
  Overrule): it can outlast an uncounterable burn spell;
- a creature token (Access Denied, Geist Snatch, Launch Mishap, Repel
  Intruders, Summoner's Bane): a blocker, or what an edict takes;
- a free cast (Reinterpret, Hurl into History), a dungeon room (Bar the
  Gate) or the Ring (Glorious Gale);
- anything done to an opponent whether or not the spell is countered:
  Quash's search, Ionize's damage, Undermine's life loss, a mill, a
  discard, and a draw they can't decline (Dream Fracture, Long River's
  Pull's gift).

A cost that gives up a permanent doesn't keep a card off: `paymentAnswers`
(#7787) reads it for the window, so Familiar's Ruse still stops you under
Supreme Verdict.

**Tests.** `TestCountersDeclarationsAnswerNothingElse` (internal/decks)
keeps those off the list. `answer_window_counter_sweep_test.go`
(internal/legal): Mana Leak, Familiar's Ruse, Double Negative, and Stifle at
an ability under Spider-Punk or under the seat's own Voidslime fail without
the change.

### Amendment of 2026-12-27 (#8243): a save of its own source alone waits for a threat to that source

**The problem.** A row that only saves its own source (Mondrak's
indestructible counter, "Regenerate this creature") stopped the seat under
an opponent's removal aimed at a different permanent, where it does
nothing. `Purpose.SurvivesSourceOnly` narrowed 104 such rows whose bodies
are the shared regenerate and indestructible-counter ones. Rows with other
bodies, and every `protect` row (shroud, hexproof, protection on the source
itself), still stopped.

**The rule.** One flag covers both kinds, since it describes the whole body
of the row: it saves its source and changes nothing else. On a row that
declares it, `survive` and `protect` match an opponent's item aimed at a
permanent of the seat's only when that item

- targets the source, whatever it does to it;
- targets what the source is attached to;
- targets a permanent with the source's name (Maelstrom Pulse);
- targets a permanent the move's own payment gives up, so a sacrifice row
  that declares no `sac_outlet` still answers with that payment.

Everything else keeps the stop, for each kind on its own (`surviveWide`,
`protectWide`): a sweep, an edict, a combat that involves the seat, the
seat's own sweeping trigger, an item aimed at the seat or at its stack
items. The row's other kinds are not read differently.

**A targeted item can hit more than its target.** Star of Extinction aimed
at your land also deals 20 damage to each creature. The window read such an
item by its targets alone, which already lost Selfless Spirit's stop there.
Now an item whose card, chosen mode or row declares a `Sweep` the seat has
something of counts as a sweep for these narrowings. Where no `Sweep` can
say it, `Purpose.HitsUntargetedPermanents` does: radiance (Cleansing Beam),
"target player and each creature that player controls" (Chandra Nalaar),
Mists of Lórien. It adds no kind to the window; it only keeps a save from
being read against the targets alone. An item with no catalog row is read
by its targets, as before.

**Left unmarked.** A phase out takes the source's Auras and Equipment along,
so it can answer removal aimed at one of those. A save of a host, a class or
a chosen permanent keeps its stop, and so do a source whose leaving changes
other permanents (Crovax, Ascendant Hero), Deadeye Navigator's grant, Vortex
Elemental, and Icebreaker Kraken and Consecrated by Blood, whose payment of
several permanents is offered once.

**Tests.** `TestSourceOnlySavesDeclareSurvivesSourceOnly` (internal/decks)
resolves the body of every untargeted `survive` and `protect` row on a board
with other permanents, attached both ways, and fails on a row that declares
the flag and does more, or that saves only its source and doesn't declare
it. `TestHitsOnUntargetedPermanentsAreDeclared` (internal/cards/coverage)
finds the cards that hit past their target. The verdicts are in
`answer_window_saves_source_only_test.go` (internal/legal), whose "a Murder
at your other creature" cases fail without the change. Server-side only: no
wire or snapshot change.

### Amendment of 2026-12-27 (#7787): an activated counter that would do nothing holds no stop

**The problem.** #7787 and #7805 read casts only. Glen Elendra Archmage or
Disruptive Student still stopped its controller at a spell that can't be
countered, or that their own counter already targets.

**Decision.** An activation goes through `counterVerdict` too
(`counterActivationVerdict`, `answer_window_counter_activation.go`), on the
same terms: no verdict yet, not modal, and every target picked by a clause
declared `Counters`. Its row declares it. An activation's payment can be
worth making whatever the counter does, so these keep the verdict:

- a permanent it sacrifices, returns or exiles, its own source included,
  that `paymentAnswers` says could answer the window. That now includes one
  given up under a targeted spell that also hits what it doesn't target
  (Star of Extinction), for casts as well;
- a source that sacrifices itself while blocking or blocked (owner answer 4
  of ADR 0142);
- a discard, when a permanent of the seat's or a card in its hand triggers
  on one (madness, Glint-Horn Buccaneer);
- a tapped creature at beginning of combat or declare attackers, where it
  escapes a goad or a lure, and any tap a permanent of the seat's triggers on;
- a removed counter that does something by itself (-1/-1, stun, shield);
- a cost of any other kind, until someone reads it.

**Channel** needs no rule of its own: Mirrorshell Crab discards only itself,
from the hand, so only a discard trigger keeps its stop. The seat's own end
step with too many cards in hand still offers it (#7543).

**The seat's own activated counter counts** as its counter spell does in
#7805 (`ownCounterAims`). An ability leaves the stack the same way whatever
becomes of its source, and every player gets priority before the next item
resolves, so the later window is the same. Another player's item
above it still keeps the stop.

**Declared** on 66 cards, three of which grant the ability (Equinox, Psychic
Trance, Sunken Field). Left out: Goblin Artisans (it may draw instead), Ouphe
Vandals (it also destroys the artifact), Glen Elendra Guardian (a forced
draw), and three whose declared answers give them a verdict already, which
this only fills in: Ertai, the Corrupted and Voidmage Prodigy (`sac_outlet`)
and Vodalian Mage (`restrict`).

**Tests.** `answer_window_counter_activation_test.go` (internal/legal), whose
`false` cases fail without the call; one plays the later window through the
engine from every seat. `TestActivatedCountersDeclareCounters`
(internal/decks) fails on a row that declares it and does more, and on a
plain one that doesn't declare it. Server-side only: no wire or snapshot
change, and the smart-pass agreement fixture is unchanged.

### Amendment of 2026-12-27 (#9315, #9318, #9319): a pick stops the countdown, and hold and pins end when they should

**A pick in progress (#9315).** The countdown ran on while the player chose a
target, passed, and the server refused the cast. Now no mode passes while the
viewer is choosing something for a move they have not sent, Skip to my turn
included (`picking`, among rule 1's holds). It counts every request the player
opened in the dock (targets, X, modes, costs, mana, a combat selection), a
card's ability popover, mana source picker and right-click menu, and attackers
staged for **Attack with N** (`pickOpen.ts`).

When the pick is cancelled, the pass waits a whole two seconds at any table
pace, with the usual countdown and **wait**. When it is sent, that frame is
never passed; the next one is decided as usual.

There is no limit on how long a pick may stay open. In a response window the
others see "Considering…", as for any hold; on the viewer's own turn with an
empty stack they see only whose turn it is.

**Hold (#9318, narrows #2853).** Hold switched on over a live stack is on for
that stack, even when the next frame is empty. An undo that empties the stack,
anyone's, does not end it: the log's highest `seq` falls only on an undo.

**Pins, hold and Skip to my turn (#9319)** end with their game: a rematch, or
the next game of a match, starts with none of them. A reconnect to the same game keeps them.

**Tests.** `pickOpen.test.ts`, `holdPriority.test.ts`, `priorityStops.test.ts`
and `targetingDock.render.test.ts`.

### Amendment of 2026-12-27 (#9316, #9321): End turn stops when you can answer

**The problem.** The #2881 amendment made End turn a standing pass on the
server, "every time they would hold it". ADR 0143 §2.5 rule 4 and §4.2 say it
stops for an opponent's item you can answer and at a pin. The server's pass did
neither: pins, the hold toggle and what counts as a response are known only to
the client. An opponent's removal resolved past a counterspell in hand.

**Decision (owner, 2026-12-27).** ADR 0143 is right. End turn keeps passing for
the active player to the end of their turn, and stops for an opponent's spell or
ability they can answer and at a step they pinned.

**The client drives it,** as it does Skip to my turn. The dock sends one
`pass_priority` per window, and `autopassDecision` decides each:

- **Nothing of an opponent's on the stack:** pass, whatever the pass mode and
  the ticked steps. The hold toggle keeps the player's own stack.
- **An opponent's item:** Smart's own rule 6 in every mode, so there is no
  second verdict. It waits out the stack hold, as Smart does.
- **Rule 1, a pin, or a miracle the player may cast:** hold.

A stop does not end it. Once the player answers or passes, it runs on. It ends
with the turn, when pressed again, on the player's Undo, when they press Skip to
my turn, and on a reload, which also loses the pins it obeys. The press is
itself the pass for the window it is made in, pinned or not, and is not marked
`automatic`, so Undo takes back End turn and not the move before it (#8909).

**What #2881 promised still holds.** The passes are ordinary ones, so each step
begins, its triggers resolve and the cleanup discard happens.

**Rejected: the server pausing its standing pass.** It would need the player's
pins, hold and response settings on the wire and kept up to date, or a second
verdict of its own.

**What it costs.** One round trip per step, and an End turn pressed just before
the connection drops waits for the player, as any other automatic pass does.

**`end_turn` is unchanged** for scripts, e2e specs and older clients: it passes
every window and stops for neither.

**Skip to my turn (#9321, owner, 2026-12-27).** Pressed in the player's own
first main phase, it runs to their next turn's. The client remembers the turn it
was pressed in, and rule 2 clears the toggle in any other. An Undo in the same
turn switches it off.

**Tests.** `autopassDecision.test.ts`, `turnMark.test.ts` and
`tests-e2e/tests/end-turn-9316.spec.ts`.

### Amendment of 2026-12-27 (#9320): the dock says why auto-pass stopped you

**The problem.** #3343 gave each automatic pass a reason, and a stop none. A
player stopped on an opponent's spell read "Passed for you: no stop set for
Draw" for the rest of its six seconds, and nothing named what had stopped them.

**Decision.** The moment auto-pass stops the viewer, the pass line goes, and its
place in the dock says why for as long as they are stopped: "Stopped: your End
step pin", "Stopped: you can use Counterspell", "End turn paused: hold is on".
No verdict changes.

- **One walk.** `autopassDecision` and `autopassStop` read the same function,
  which names the gate at each hold. `passReason.ts` words every gate or records
  why it is silent, and a new gate does not compile until it does.
- **Silent on purpose,** though the old line still goes: an open prompt, opening
  hands and a finished game, a loop notice and a bluff (the status line has
  them), the viewer's own main phase with something to play, and Off, which
  stops at every window. A pick the viewer opened is not a new stop. The attack
  row and the block request are never covered.
- **One line.** A line is at most 44 characters, which fits the narrowest dock.
  One or two cards are named; more, or longer names, read "you can respond".
- **Spoken once per stop,** politely: not again when a pick over it closes or
  the reason changes in place. Every stop is spoken, unlike passes, because the
  table is waiting for the player.
- **Private.** The reason is worked out in the viewer's own client. It is not
  sent, and not written to the client log.

**Tests.** `passReason.test.ts`, `autoPassNotice.render.test.ts` and
`stopLine.render.test.ts`.

### Amendment of 2026-12-27 (#9317): only the device used last passes

**The problem.** With one seat open in two tabs or devices, both auto-passed.
A pin, a hold and an undone pass live in the page they were made in, so the
other page passed through them, about 30 ms after an undo.

**Decision (owner, 2026-12-27).** Only the tab or device used last auto-passes
for the seat. If it closes, another takes over.

**"Used"** is a click, a tap or a key press on the page. Nothing the client
does by itself counts, so two pages cannot take turns.

**The server picks,** because the devices may be on different machines. Each
page names itself and says how long ago it was used on its `visibility`
frames; the hub (`ws/seat_use.go`) tells a page when the answer changes, with
a `seat_use` frame. A page is the one until told otherwise. So a seat open once
is sent nothing and waits for nothing, and an older client or server behaves
as before.

- **A use elsewhere** moves it at once. The page it left cancels a pass that
  was waiting there, and Skip to my turn and End turn go off, so they can't
  start again under a later click.
- **The priority it was taken over with is the player's** until they act, as
  after an undo (#8909): the other page was holding it, or about to pass it,
  for reasons this one can't see.
- **Closed, hidden or silent for 10 s,** it gives way to a page that is none
  of these. The server looks every 2 s, and pings the pages of a seat open
  more than once, so a phone that lost its network is noticed after 10 to 14 s
  and not the usual minute. A page that takes over this way decides the window
  by its own settings. The pins and the hold of the one that left are not
  known to it, and the table must not wait on them.
- **A dropped socket or a reload** keeps its place for those 10 s. A page keeps
  its name across its own reconnects. A reloaded page has a new name, and
  takes the place of the one that has just closed.
- **Back again,** it is once more the one used last, unless another page was
  used meanwhile.
- **All of them hidden:** the one used last goes on passing, as one hidden tab
  does.
- **A page opened second,** and not yet clicked, leaves the passing to the
  first.
- **A server restart** forgets all this. Each page says how long ago it was
  used when it reconnects, so the same one is picked once both are back. Until
  then the first one back passes.

**What it covers:** every pass no click asked for. That is all of
`autopassDecision` (Smart, Skip to my turn, End turn, a timed bluff and the
stack hold) and the "attack with nothing" setting, whose pass now carries
`if_seq` too. "Auto-assign combat damage" also answers only there. The pass
after **Attack with N** or **No blocks** follows a click and goes with it.

**The server refuses too.** A pass with an `if_seq` from another page of the
seat gets `used_elsewhere`. The client alone would not do: a page just opened
gets its first frame before it can be told, and a pass may already be on its
way when the other page is clicked. `if_seq` catches neither, since a pin or a
hold moves no `seq`.

**What it doesn't know.** An admin who opens a player's seat is another person
and takes nothing over; both pass, as before. Nothing is stored, on the server
or in the browser.

**The dock** of the other pages says "auto-pass runs in your other tab or
device" where the countdown and the pass hint are, and gives no reason for a
stop (#9320): nothing passes there. The page taken over with priority says
"Stopped: you switched to this device".

**Rejected.** The pages agreeing among themselves (`BroadcastChannel`) can't
reach another machine. Sharing the pins, the hold and the undo through the
server would put three more kinds of client state on the wire and still leave
two pages deciding.

**Tests.** `seat_use_test.go` (internal/ws), `ws.reconnect.test.ts`,
`seatUse.render.test.ts` and `tests-e2e/tests/two-devices-8774.spec.ts`.

### Amendment of 2026-12-29 (#10010, #10011): held removal under a harmless ability, and a cast ban on another player's turn

Two narrowings of the amendment of 2026-10-30's windows (Q1 and the `restrict`
row), measured by trig152's audit (80 four-seat heuristic games on develop
`9c5cdc3a52`, `boteval arena --autopass --oracle-text --lockstep --rotate`,
seeds 15201000–15205009).

**The problems.** A held removal carries no verdict (Q1), so it stopped you
under every opponent's item on the stack. Under an opponent's triggered or
activated ability that did nothing to you it was used 70 times in 2,120 stops
(3.3%), with bursts of 33 to 50 stops in one turn. Removing an ability's
source doesn't stop the ability (CR 113.7a), and you get priority again once
it resolves (CR 117.3b). Ranger-Captain of Eos's "your opponents can't cast
noncreature spells this turn" declares `restrict`, which matched every
opponent's spell and upkeep: 62 stops in 5 games, used once. A cast ban stops
only spells cast after it (CR 601.3), so under a spell cast on another
player's turn it stops nothing of that turn.

**Owner decision (Ian, 2026-12-28, option (b) on each):**

- **#10010.** Under an opponent's ability, a move whose only declared answer
  is `remove` gets `answers_now: false` unless the ability targets you or
  something you control, declares a sweep or an edict that reaches you
  (`abilityReaches`), or reaches you as each-opponent damage or life loss.
  Spells, end steps and attacks keep the Q1 windows.
- **#10011.** A move whose only answer is a cast ban matches an opponent's
  upkeep and spells cast on that opponent's own turn, and no longer matches
  their spells on other players' turns.

**The rule (`internal/legal/q1_narrow.go`).**

- `oppAbilityIdle` holds when the top of the stack is an opponent's ability,
  no opponent's spell is anywhere on the stack, no combat involves you (a
  creature of yours attacking or blocking, or an attack on you or a
  permanent of yours), the step is not cleanup (CR 514.3a: no window comes
  back there), and no opponent's item on the stack reaches you. An item
  reaches you when it targets you, a permanent you control or a spell or
  ability you control, counters one of your items without a target (ward),
  declares a sweep or an edict that reaches you, or declares damage or life
  loss to each opponent, each player, a player it doesn't target, the
  defending player, or the drawer or enterer it fires on when that could be
  you (`DamageEachOpponent`, `LoseLifeEachOpponent`, `DamagesUntargetedPlayer`,
  `DrawerLosesLife` and their counted forms). An ability whose catalog row
  can't be read, or whose source is face down, reaches you: a stop over a
  missed window (§3). There a move whose answers are exactly `remove`, and
  that targets no stack object, is false. A row that also declares another
  kind (Yawgmoth, Thran Physician's `sac_outlet`) and a move that declares
  nothing (Walking Ballista's and Siege-Gang Commander's pings) keep no
  verdict, as the decision's text says.
- `Purpose.CastBan` (new, server-side only, not on the wire) is declared
  beside `restrict` on a row whose whole effect is a ban on casting:
  Silence, Cease-Fire, Hope of Ghirapur and Ranger-Captain of Eos's
  sacrifice. Rows whose restriction also does something else keep the
  `restrict` row as it was: Orim's Chant (its kicker stops attacks),
  Moonhold (lands), Abeyance (activations), Revel in Silence (loyalty
  abilities), Mandate of Peace (it ends combat), and Bilbo's Gambit,
  Aurelia's Fury and Calamity's Wake, which declare another kind. For a move
  whose only answer is `restrict` and whose row declares `CastBan`, `restrict`
  matches only at an opponent's upkeep or while a spell the active player
  controls (an opponent of yours) is on the stack, buried or not.

**Not decided here.** A drain or ping that a row performs but does not declare
(Purphoros, God of the Forge's damage trigger, Nadier's Nightblade) reads as
doing nothing to you, so a removal is false under it. That is a declaration
gap in the catalog, not a window: declaring the row fixes it.

**Measured** (trig152's 80 games re-played on develop `0f3e78b84` and on this
change, same seeds and flags; all 80 games are the same move for move on both,
since the heuristic never reads `answers_now`). Under an opponent's ability,
stops fell from 2,306 to 1,214, and the stops where the seat then did nothing
fell from 2,195 to 1,145 (6.9 to 3.6 a seat-game). Stops in other windows outside the seat's own main phases didn't
change, except 5 fewer under opponents' spells (the cast ban). The rest under
abilities are held by moves the decision leaves alone: Walking Ballista's
ping (undeclared) and Yawgmoth's `sac_outlet` and `remove` row each still
hold hundreds. `removed_acted` rose from 59 to 101. All 42 new ones are casts
of a removal under an opponent's ability that did nothing to the seat (Path to
Exile 7, Swords to Plowshares 4, Abrade 4, Reality Shift 4, Deadly Rollick 3,
and 20 others), against the 55 the audit predicted. Ranger-Captain of Eos held
58 stops where the seat didn't act on develop and 51 here. Most of its stops
come under creature spells cast on their caster's own turn and in upkeeps,
which (b) keeps. No use of it was lost. `boteval strength` against the pin
(`--tables curated --seeds 4`) gave the same 24 games on both builds, and the
suite was 2,815 of 3,003 on both.

**Tests.** `q1_narrow_test.go` (`TestAnswersNowRemoveOnlyUnderAnOpponentsAbility10010`,
`TestAnswersNowCastBanOnTheCastersOwnTurn10011`), and four frames in
`smart_pass_agreement.json`: `opponent_idle_ability_remove_only`,
`opponent_drain_ability_remove_only`, `cast_ban_casters_own_turn` and
`cast_ban_other_players_turn`.

### Amendment of 2026-12-29, second part (#10092, #10094, #10095): above a spell, with other kinds, and at an equipped or protected permanent

Three follow-ups to the part above, from ap2's re-measurement of it (120
four-seat heuristic games: trig152's 80 seeds plus 8 per table at 15206000,
15206100, 15206200, 15206300 and 15206400, on develop `b5ca92bf4` with that
part merged).

**The problems.**

- **#10092.** The narrowing required that no opponent's spell be anywhere on
  the stack. A cast trigger always sits above the spell that set it off (City
  of Brass, Sai, Edgar Markov, Rhystic Study, Mystic Remora), so a held Path
  to Exile still stopped you under each of them and then again under the
  spell: 427 idle stops, 14 used, and in 417 of 441 windows the spell's own
  stop came back in the same turn.
- **#10094.** The narrowing took only a move whose answers are exactly
  `remove`. About 405 rows declare `remove` with another kind; Yawgmoth, Thran
  Physician's `sac_outlet | remove` alone held 376 idle stops, used once, with
  bursts of 46 and 29 in one game.
- **#10095.** The narrowing passed you through an opponent's Swiftfoot Boots or
  Lightning Greaves equip. Once it resolves the creature has hexproof or
  shroud (CR 702.11b, 702.18a), so that window was the last in which you could
  remove it: the bot cast removal in 26 of the 60 stops under those equips on
  develop, and the first part auto-passed all 26.

**Owner decisions (Ian, 2026-12-29 04:50 ET).**

- **#10092, option (b).** Extend the narrowing to cast triggers above an
  opponent's spell. The stop under the spell itself stays.
- **#10094, option (b).** Narrow a move that declares `remove` with other
  kinds the same way: under the narrowing's windows it is false when none of
  its other kinds matches, and keeps that kind's `true` when one does (ADR
  0142 sweep ruling 4's union).
- **#10095, "make it smart"** (replacing the issue's options (a)–(c)). Under an
  opponent's ability that targets something (a Boots or Greaves equip, any
  protection grant), stop only if you hold an answer that can deal with what
  it targets: a removal or bounce you can afford that can legally target that
  permanent now. Otherwise pass.

**The rule (`internal/legal/q1_narrow.go`).**

- `oppAbilityIdle` no longer needs the stack free of opponents' spells. With
  one on the stack, every item above the topmost opponent's spell must be an
  opponent's ability, and none of those abilities, nor any other opponent's
  ability on the stack, may reach you (as above). The opponents' spells
  themselves aren't read: their own window comes back once the abilities above
  them resolve (CR 117.3b), and Q1 keeps it. A spell whose stack metadata is
  missing can't be placed and keeps Q1. The top of the stack must still be an
  opponent's ability; combats that involve you and cleanup still keep Q1.
- Under `oppAbilityIdle`, a move that declares `remove` and targets no stack
  object is `true` when one of its other declared kinds matches the window or
  its sacrificed source is threatened (`selfSacrificeMatches`), and `false`
  otherwise. A move whose only answer is `remove` is the case with no other
  kind, so it is false as before.
- `contested` is, under `oppAbilityIdle`, every permanent an opponent's
  ability on the stack targets that the ability's controller controls: what an
  equip or a protection grant (Mother of Runes, Giver of
  Runes) is aimed at. A move that declares `remove`, targets no stack object
  and targets a contested permanent is `true` (`removeTargetVerdict`, applied
  to every cast and activation). Moves are enumerated per legal, affordable
  target, so this is exactly "an answer you can afford that can legally
  target that permanent now": the same Swords to Plowshares aimed elsewhere,
  an untargeted removal, or one you can't pay for stays false. The rule
  doesn't read what the ability grants, so it also stops you under a
  Skullclamp equip when you hold removal for that creature; the decision
  names Boots, Greaves and protection as examples of "targets something".
  Abilities aimed at another player's permanents aren't contested: they are
  already that player's problem, and an ability aimed at yours reaches you.

**Measured** in the READY comment on #8661 for `feat/bot-r11-ap3-1` (ap2's
120 seeds, develop with the first part against develop with both parts).

**Tests.** `q1_narrow_ap3_test.go` (`TestAnswersNowRemoveAboveAnOpponentsSpell10092`,
`TestAnswersNowRemoveWithOtherKinds10094`, `TestAnswersNowRemoveAtAContestedPermanent10095`),
the updated `TestAnswersNowRemoveOnlyUnderAnOpponentsAbility10010`, and three
frames in `smart_pass_agreement.json`: `opponent_cast_trigger_above_spell_remove_only`,
`opponent_idle_ability_remove_and_sac_outlet` and
`opponent_boots_equip_removal_at_target`.
