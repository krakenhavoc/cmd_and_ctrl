# ADR 0018 — Triggered abilities use the stack

**Status:** Accepted · 2026-09-02 · Branch `feat/s19-triggers-on-stack`
**Addendum:** 2026-09-17 · **Accepted** · [Trigger doubling (CR 603.2d)](#addendum-2026-09-17-trigger-doubling-cr-6032d--accepted) · tracked on [#752](https://github.com/krakenhavoc/cmd_and_ctrl/issues/752)
**Amendment:** 2026-09-24 · **Accepted** · [Resolution-time LKI for a permanent that has left (CR 608.2h)](#amendment-2026-09-24--resolution-time-lki-for-a-permanent-that-has-left-cr-6082h--accepted--s38) · [#1379](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1379)
**Amendment:** 2026-09-24 · **Accepted** · [A batch that commutes needs no CR 603.3b order](#amendment-2026-09-24--a-batch-that-commutes-needs-no-cr-6033b-order--accepted--s48) · [#1511](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1511)
**Amendment:** 2026-09-24 · **Accepted** · [A trigger still announcing holds its batch (CR 603.3b / 603.3d)](#amendment-2026-09-24--a-trigger-still-announcing-holds-its-batch-cr-6033b--6033d--accepted--s39) · [#1529](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1529)
**Amendment:** 2026-10-11 · **Accepted** · [The independence check, on the boards people play](#amendment-2026-10-11--the-independence-check-on-the-boards-people-play-3013--accepted) · [#3013](https://github.com/krakenhavoc/cmd_and_ctrl/issues/3013)
**Amendment:** 2026-10-12 · **Accepted** · [An identical batch is asked again when its copies read their subjects](#amendment-2026-10-12--an-identical-batch-is-asked-again-when-its-copies-read-their-subjects-3021--accepted) · [#3021](https://github.com/krakenhavoc/cmd_and_ctrl/issues/3021)
**Amendment:** 2026-10-13 · **Accepted** · [The order prompt says why it asked](#amendment-2026-10-13--the-order-prompt-says-why-it-asked-3015--accepted) · [#3015](https://github.com/krakenhavoc/cmd_and_ctrl/issues/3015)
**Amendment:** 2026-10-13 (second) · **Accepted** · [The six remaining villainous-choice cards](#amendment-2026-10-13-second--the-six-remaining-villainous-choice-cards-3143--accepted--backlog) · [#3143](https://github.com/krakenhavoc/cmd_and_ctrl/issues/3143)
**Amendment:** 2026-10-15 · **Accepted** · [A became-target event says what kind of object targeted](#amendment-2026-10-15-seventh--a-became-target-event-says-what-kind-of-object-targeted-3779--accepted) · [#3779](https://github.com/krakenhavoc/cmd_and_ctrl/issues/3779)
**Amendment:** 2026-11-12 · **Accepted** · [A became-target event names the keyword ability that targeted](#amendment-2026-11-12--a-became-target-event-names-the-keyword-ability-that-targeted-5651--accepted) · [#5651](https://github.com/krakenhavoc/cmd_and_ctrl/issues/5651)
**Amendment:** 2026-12-23 · **Accepted** · [A later player's announcement waits for the earlier players'](#amendment-2026-12-23--a-later-players-announcement-waits-for-the-earlier-players-7468--accepted--s75) · [#7468](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7468)

## Context

S19 sub-PRs 1–5 shipped the auto-fire trigger pipeline: a per-game
`triggerHarvester` listener walks the battlefield on every event,
matches `Spec.Triggered` declarations, and calls `Build` to produce
a `StackItem`. Twelve catalog cards (ETB, dies, upkeep) ride it.

What they actually did, though, was apply the effect *inside*
`Build` and return `nil`. Mulldrifter drew two cards the instant
the creature resolved; Phyrexian Arena took its life and card as
the upkeep step began; Reclamation Sage destroyed the artifact the
moment its controller clicked "Yes". Nothing ever reached
`PendingTriggers` or `StackMeta`. The card files called this a
sandbox simplification "deferred to a future engine-completeness
sweep", and the engine had the matching gap: `resolveTopAbilityLocked`
deleted the item and emitted `resolve` with no way to run anything.

That shortcut cost three things:

- **No response window.** A trigger that resolves at announce time
  can't be answered — no counter-the-ability, no sacrifice in
  response, no bounce-the-target. S19's own exit criterion
  ("advance to upkeep with Phyrexian Arena → trigger goes on stack
  automatically") wasn't met.
- **No CR 608.2b re-check.** Targets picked at announce time were
  acted on immediately, so "target left before resolution" could
  never happen — and neither could the fizzle a correct engine
  produces.
- **A migration debt that grows per card.** Sub-PRs 6 and 7 add
  eight more trigger cards. Every one written in the inline pattern
  is one more to rewrite later.

The stack itself already supported ability items (S13.1 manual
`AnnounceTrigger`, `ActivateAbility`, the LIFO `Seq` fix in #202,
`CounterAbility`). Only the resolution effect was missing.

## Decisions

### 1. `StackItem.Effect` — a resolution callback on the item

```go
Effect func(g *Game, item *StackItem) error
```

`resolveTopAbilityLocked` now mirrors the spell path: remove the
item from `StackMeta`, run `spellAllTargetsIllegalLocked` (every
targeted slot illegal → `EventFizzle`, no effect), emit
`EventResolve`, then run `Effect`. An error from `Effect` surfaces
as `EventEffectError` and does not wedge the stack — the ability
has ceased to exist either way (CR 608.2n). `nil` keeps the S13.1
manual-sandbox meaning: the players resolve it by hand.

Why a closure on the item rather than routing through the
`EffectResolver` hook by oracle ID + ability index: the trigger's
announce-time context (which event fired it, the CR 603.10 LKI
snapshot, the auto-picked target) is already captured at `Build`
time, and a closure is the cheapest way to carry it to resolution.
The `triggerResumeFrame` on `PendingChoice` set the precedent for
func-valued state in the game struct. Games aren't serialised (the
protocol package projects its own views; undo goes through
`Clone`), so a func field costs nothing on the wire.

Two rules follow from undo: `cloneStackItem` copies `Effect`, and
the callback **takes the live `*Game`** instead of capturing one,
so an item restored from a snapshot resolves against the restored
game. For the same reason it must not capture `*Card` pointers into
zone slices — it reads controller / source / targets off the
`item` it receives. `NewTriggeredItem(source, label, effect)` is
the one-liner that gets the shape right.

### 2. `Build` builds; it does not resolve

`TriggeredAbility.Build` returns the item and **must not mutate
game state**. Targets are chosen here (CR 603.3d — when the
ability is put on the stack) and stamped onto `item.Targets`, so
the stack overlay shows them and the resolve-time re-check applies.
A targeted trigger with no legal target returns `nil` and never
reaches the stack, which is also what CR 603.3d says.

All twelve S19 cards were migrated. The dies-trigger and upkeep
cards were mechanical; Acidic Slime and Reclamation Sage share a
`destroyTargetTrigger` helper; Eternal Witness carries its
top-of-graveyard pick as a target and lets `ReturnFromGraveyard`
report `ErrCardNotFound` if the card was exiled in response.

### 3. Every priority boundary drains — including the ones that
### didn't before

A harvested trigger goes `PendingTriggers → StackMeta` via
`drainPendingTriggersAPNAPLocked`, which ran only from the
priority-wrap and step-advance paths. Two paths queued triggers and
then left them stranded until the next wrap — where an empty stack
would advance the step *before* draining, putting the trigger a
step late:

- `ResolveTriggerPrompt` (answering "Yes") now calls
  `runStateChecksLocked` — answering is the moment the ability is
  put on the stack (CR 603.3).
- `MoveCardByID` (the sandbox move_card verb) and the land branch
  of `CastSpell` now call `runStateChecksLocked`. Both are special
  actions after which the actor keeps priority (CR 116.3), and
  CR 117.5 puts SBAs + the trigger drain at exactly that boundary.
  A catalog creature dropped straight onto the battlefield gets its
  ETB trigger on the stack immediately.

### 4. Wire order is by `Seq`

`viewOfStackItemsInStackOrder` appended ability items in map
iteration order after the spell cards. With abilities on the stack
every turn, that's visibly random. It now sorts by insertion `Seq`
— the same order the engine resolves in — with stable ties keeping
the legacy spell-cards-first behaviour for zero-`Seq` snapshots.

### 5. Client: autopass passes through triggers; autopass off is full control

The S13.6 auto-pass gate treated "stack non-empty" as "a card is
on `Game.Stack`", so ability items didn't count and the
conventional (autopass-off) path would sail past every trigger —
Counterspell in hand or not. The gate now stops for ability items
exactly as it does for spells. The two modes mirror Arena:

- **Autopass on** (the session toggle): every priority window
  passes, triggers included — "get me through this turn".
- **Autopass off**: full control. Every spell *and* every trigger
  on the stack is a window the viewer answers by hand. Step stops
  and the smart-skip predicate still govern empty-stack windows
  as before; they never skip a non-empty stack.

No smart-skip escape for triggers: a player who wants routine
upkeep triggers to fly by turns autopass on.

### 6. "Unless that player pays" is a pending choice queued at resolution

Rhystic Study, Smothering Tithe and Esper Sentinel (sub-PR 6) ask
a *different* player a question when the trigger resolves. That is
`PendingChoicePayUnless`: the trigger's `Effect` queues it for the
taxed player (`PayUnless` primitive) and returns; the ability has
resolved and left the stack. The answer arrives as
`resolve_choice {apply}` like the other yes/no kinds. "Pay" spends
from the chooser's pool, auto-tapping their untapped sources first
via the S15 planner (no exclusions); a "Pay" they can't cover
degrades to a decline. Decline runs the card's consequence
(`OnDecline`) against a fresh `Context` for the original item.

Sandbox looseness, accepted: priority isn't gated on the pending
prompt, so play can continue while a Rhystic tax is unanswered.
It matches how the table plays it in paper ("you paying for that?"
while the next spell is already being cast) and avoids a modal
lockstep across four browsers.

**Amendment (2026-09-17, #730): the looseness is `pay_unless` only.**
Nothing refused `advance_step`, or a priority pass that would advance
the step, while *any* prompt sat in `Game.PendingChoices` — so the
sandbox latitude this section granted Rhystic Study was in practice
granted to every prompt in the engine, and a sacrifice, a scry or a
CR 616 ordering could be walked past and then answered against a game
that had moved on (#701 and #725 each had to add a stale-frame guard
for exactly that; #651 reports the same shape for effect discards).

`Game.blockingChoiceLocked` (`server/internal/game/choice_gate.go`) now
gates `AdvanceStep`, `PassPriority` and `PassTurn`, which return a
`*ChoicePendingError` (wrapping `ErrChoicePending`, naming the choice's
ID and kind) while a blocking prompt is outstanding. It is
**deny-by-default with an explicit allowlist**, so a choice kind added
later blocks without its author having to know this rule exists. The
allowlist, verbatim:

- **`pay_unless` — does not block.** The reason this section already
  gives: the ability has resolved and left the stack, the question is
  addressed to a *different* player, and the answer spends from that
  player's pool or runs `OnDecline` — neither reads the step. Play
  continues, as it does in paper.

Every other kind **blocks**: `discard_from_hand`, `mana_pick`,
`replacement_order`, `optional_replacement`, `damage_assignment`,
`trigger_prompt`, `trigger_order`, `pick_target`, `sacrifice_choice`,
`scry`, `surveil`, `look_at_top`, `search_library`, `may_cast`,
`choose_protector`, `legend_rule`, `choose_color`, `confirm`,
`choose_cards`, `entry_pay_life`, `copy_target`,
`choose_creature_type` — and anything added after this line.

`mana_pick` is the near miss worth recording: it looks like background
bookkeeping, but an unanswered colour pick is mana that has *not*
entered the pool, `internal/legal` already offers a seat nothing else
while one is open, and the auto-tapper refuses to create one precisely
because its contract is "no further player decisions required". It
blocks.

**Amendment (2026-09-18, #567): the latitude is per PROMPT, not per
kind, and cumulative upkeep's does not take it.** CR 702.24's "put an
age counter on this permanent, then sacrifice it unless you pay its
upkeep cost for each age counter on it" is a `pay_unless` — the same
prompt Rhystic Study raises, with the cost rebuilt each upkeep from the
counters. Every reason this section gives for letting the table walk
past one is Rhystic Study's and none of them survives the move: the
question is addressed to the **active player**, during their **own**
upkeep, and what hangs on the answer is whether a permanent is still on
the battlefield for the rest of the turn. So this prompt blocks.

It blocks through `PendingChoice.ForceBlocks`, a per-prompt flag read
by the one predicate `game.ChoicePromptBlocksTable`, which the engine's
gated verbs and `internal/legal` both call — the #794 rule that there is
exactly one answer to "does this stop the table" is preserved, and
`ChoiceBlocksTable(kind)` stays the answer for a KIND and stays what
`TestEveryChoiceKindIsClassifiedAndEnumerated` checks. The override is
**one-way**: it can only make a prompt block, never let one through, so
the deny-by-default direction is intact and the allowlist above is
still the whole of it. `pay_unless` remains the one non-blocking kind,
and Rhystic Study, Smothering Tithe and Esper Sentinel play exactly as
they did.

Queue a blocking one with `Game.QueueBlockingPayUnlessForEffect`
(card side: `PayUnless{Blocking: true}`). The rule of thumb the two
cases give: a pay-unless addressed to somebody ELSE after the ability
has resolved does not block; one addressed to the player whose turn it
is, about their own permanent, does.

What the gate does **not** do: answering a prompt (`resolve_choice`
and its kin), `concede`, chat, undo, and the admin context menu's raw
sandbox moves (`move_card`, `change_life`, `add_counter`,
`mark_damage` — ADR 0033 §8's list) are all untouched, so a table can
always be unstuck by hand. Casting and activating are not gated either;
`internal/legal` declines to offer them, and widening the refusal that
far is a bigger behaviour change than this bug needs.

**Amendment (2026-09-18, #794): one predicate, `game.ChoiceBlocksTable`,
read by the engine and by the bots.** The allowlist above was read only
from inside `choice_gate.go`, and `internal/legal` kept a second,
stricter rule of its own: `anyChoiceOpen` returned an empty move list
for *every* seat while *any* prompt sat in the queue, `pay_unless`
included. The two disagreed for the whole life of the allowlist. The
engine let the table play on through an unanswered Rhystic tax exactly
as this section decided, and the enumerator told every bot seat it had
nothing to do until a human answered it — so a bot idled on a question
that was not addressed to it, which is neither what this section
decided nor what a human at the same table may do.

The allowlist is now a full classification, one row per kind, in
`choiceGateDecisions` (`server/internal/game/choice_gate.go`), read
through the exported `game.ChoiceBlocksTable(kind)`. The gated verbs
ask it (`blockingChoiceLocked`) and so does the enumerator
(`legal.anyBlockingChoiceOpen`), so there is one answer to "does this
prompt stop the table" and no second list to drift from. The decisions
themselves are unchanged: `pay_unless` is still the only kind that does
not block, and an *unclassified* kind still blocks — `ChoiceBlocksTable`
is deny-by-default for exactly the reason this section already gives.

A seat that owes a non-blocking prompt is still offered that prompt's
answers and nothing else. The prompt is a question already in front of
it; answering is one dispatch, and the next window carries the seat's
whole turn. What changed is only what the *other* seats may do.

**The classification of the kind added since (#804).** `loop_shortcut`,
the CR 732 shortcut prompt, **blocks**. It is the one entry worth arguing
about, because ADR 0055 §4 was careful that the loop breaker refuse no
passes: the shortcut is proposed while the loop's trigger is still on the
stack, and what the answer decides is how many times that trigger resolves
next, so a table that could pass through the question would be answering it
by doing. It is never queued to a seat that has left, so blocking cannot
wedge a table.

Adding a kind is now gated rather than trusted:
`TestEveryChoiceKindIsClassifiedAndEnumerated`
(`server/internal/legal/choice_gate_test.go`) reads every
`PendingChoiceKind` constant out of `internal/game` and fails unless it
has a row here *and* a case in `legal.choiceMoves`. Those are the two
silent failures a new kind used to be able to ship with — a gate
decision nobody made, and an empty move list for the seat that owes it
(the #499 / #618 wedge).

**Amendment (2026-09-18, #796 / #568): a resolving effect may ask a
question, and it may ask it of somebody else.**

This section shipped the one prompt a resolving ability could put in
front of another player, and welded it to a *mana payment*. Three
shapes were left with nowhere to go, and each blocked real cards:

- **A free yes/no for the effect's own controller.** "Mill two cards.
  Then you may sacrifice this land" (Eden, Seat of the Sanctum). A
  trigger's CR 603.5 "you may" is asked before the ability goes on the
  stack and is over by the time anything resolves; `pay_unless` speaks
  about mana; search / scry / put-from-hand each carry their own
  decline because declining is part of that instruction.
- **The same yes/no, addressed to an opponent.** "Target opponent may
  have you draw three cards" (Combustible Gearhulk), "they may tap
  that permanent" (Charismatic Conqueror), "loses 5 life unless they
  discard a card" (Painful Quandary).
- **A choice among three or more consequences, addressed to an
  opponent.** "Each opponent loses 3 life unless that player
  sacrifices a nonland permanent of their choice or discards a card"
  (Torment of Hailfire), and the two piles of a Fact or Fiction split.

**One primitive, one new kind, and no new yes/no kind.**

`effects.MayChoice{Player, Question, YesLabel, NoLabel, LifeCost,
OnYes, OnNo}` (`server/internal/cards/effects/may_choice.go`) is the
yes/no, and it is built on the existing `PendingChoiceConfirm` — the
chained-choice two-way prompt from #552, which is already a question
whose branches are plain continuations supplied by the card, already
addressed by `Chooser`, already classified here, already enumerated,
already rendered. A `may` kind would have been a fourth spelling of a
question the queue can ask, and every consumer would have needed a case
for it. `Player` defaults to the effect's controller, which is what
"you may" means; #568's cards set it to another seat and the prompt is
otherwise identical.

`PendingChoiceOptionPick` (`option_pick`,
`server/internal/game/option_pick.go`) is the new kind: "choose one of
the following", addressed to any seat, answered with the INDEX of the
chosen option (`{option_index: N}`, routed by kind because zero is the
commonest answer). Its options are plain data — a label, a life cost,
and optionally the cards the option is about — and what an option MEANS
lives in the frame the queuing effect supplies, which is what keeps it
reusable rather than a second modal-spell system. A modal spell's
"choose one —" is NOT this kind: that choice is made at announce
(CR 601.2b) and lives on `Spec.Modes`.

**A pile split needs no kind at all.** It is two chained prompts to two
different seats (#552): a `choose_cards` addressed to the splitter with
a floor of zero, and an `option_pick` addressed back to the controller
whose two options each carry a pile. `Game.QueuePileSplitForEffect` /
`effects.PileSplit` is that composition and nothing more.

**Legality lives at queue time.** `ResolveOptionPick` validates the
index and nothing else, exactly as `ResolveConfirm` validates nothing
about the board. An effect builds its option list out of what the
chooser can actually do (CR 608.2's "as much as possible") — Torment
drops "sacrifice a nonland permanent" for a player who controls none —
and must put a branch that always works FIRST, because that is the one
`legal.choiceMoves` marks `AlwaysLegal`. A prompt whose every branch
could fail is a seat that can be stuck (#544).

**`option_pick` blocks the table**, like every other resolution-time
decision: the effect that asked it is paused mid-resolution and its
continuation is the rest of the card. `pay_unless` remains the only
kind that does not block, and the reason is unchanged — it is asked
*after* its trigger has left the stack.

**Redaction: one function, in the projection.** A prompt addressed to
seat B over seat A's cards is new, and `PendingChoiceView` shipping
cards a viewer should not see is the leak PR #513 fixed. All of it is
now `protocol.redactChoiceCards`, the only answer to "which of a
prompt's cards may this viewer see", applied to `Options` and to every
option's own `cards`:

1. A viewer who is not a knower of a card does not get it — dropped,
   not redacted to a back, because these lists come out of hidden
   zones and a stable instance ID is a correlation handle.
2. The CHOOSER keeps their whole list as answerable backs only when
   the pool is their OWN material, or when it is another player's
   HAND — a hand's size is public (CR 400.2), and a coercive discard
   that revealed nothing still has to be answerable by picking one of
   the backs. A pool that is neither (Fact or Fiction's five cards off
   the top of a LIBRARY) shows the chooser only what was revealed.

Rule 2 is therefore also a contract on the card: a cross-seat prompt
over a non-hand zone must reveal what it asks about (#549), or its
chooser is handed an empty list. That is the right failure — the
alternative leaks a hidden zone, and every printed card of this family
reveals first.

Two more drains fell out of the sub-PR 6 cards: `CastSpell` (the
caster gets priority right after casting, CR 117.3c — Rhystic's
trigger must be on the stack by then) and the sandbox `draw_card`
verb (Tithe / Sphinx watch draws). `Game.SpellsCastThisTurn` is
bumped before `EventCast` fires so "first noncreature spell each
turn" reads `Noncreature == 1` for the spell that triggered it.

**Amendment (2026-09-18, #914): `advance_step` passes priority until
the step ends. CR 117.4.**

The #730 gate above stops the cursor for a PROMPT. Nothing stopped it
for the STACK, and a step that ends owing something on its stack is
the one thing CR 117.4 forbids: "a step or phase ends when all players
pass in succession with an empty stack." So `AdvanceStep` walked past
a trigger the step had already announced, and the next step's
turn-based action happened first — combat damage before the afflict
out of `declare_blockers`, regular damage before the first-strike
damage triggers out of `first_strike_damage` (ADR 0045's amendment
recorded both as open), an upkeep trigger resolving after the draw.
It was never about combat: the cursor walked past anything.

**The verb now means "pass priority until this step ends."** With an
empty stack that is exactly what it always was — one move of the
cursor, no pass, no extra event. With something on the stack it is the
passes the rules require first: `AdvanceStep` drives `PassPriority`
for the caller until the stack is empty, so each resolution is
followed by state-based actions, the CR 603.3b trigger drain and
another priority round, in the order a table of humans clicking "next"
would produce. It is `PassPriority`'s own body under the lock
(`passPriorityLocked`) — one priority engine, not a second one beside
it — and the cursor moves at the end through the same
`advanceCursorLocked` as before.

**The drive stops on the three things that stop automatic passing
anywhere else**, each with the cursor left in the step that still owes
something and **no error**, because the resolutions it already made
are real and the caller has to see them (`Room.apply` broadcasts
nothing and mints no undo entry for a failed dispatch):

- a **blocking prompt** raised by one of the resolutions — this
  section's own rule, now applied to a prompt the verb itself caused;
- a **CR 732 loop notice** ([ADR 0055](0055-loop-breaker.md)), checked
  AFTER a pass so a standing notice still lets one manual nudge
  through, exactly as the client's "next" button does;
- the **game ending** under a resolution.

A prompt that was already open when the verb was called is still the
`*ChoicePendingError` refusal above: nothing has happened yet, so
there is nothing to broadcast.

**Bots are unaffected** — `internal/legal` has never enumerated
`advance_step`, and a bot reaches the same board by passing priority,
which is what the drive does on its behalf. **Three test expectations
changed** rather than being silenced, each to the rules answer:
Drana's first-strike trigger grows the attackers before regular
damage (2 + 3, not 2 + 2), Professional Face-Breaker's first-strike
Treasure is already made when the cursor reaches the regular step, and
`TestB492…` is flipped to "afflict, then damage". Cyberman Patrol's
caveat — the last of #388 — is gone with them.
**Amendment (2026-09-18, #929): choosing a PLAYER is the same kind
again.**

"Choose a player" / "choose an opponent" (Gluntch, the Bestower;
Skullwinder; Slithermuse; the still-unwritten "an opponent of your
choice gains control") is a closed list of things with exactly one
answer, which is the question `option_pick` already asks. So it gets
**no kind of its own**: `Game.QueueChoosePlayerForEffect`
(`server/internal/game/choose_player.go`) queues a
`PendingChoiceOptionPick` with one option per eligible seat, labelled
with that seat's name, and every consumer — the choice gate, the
enumerator, the wire projection, the client modal — answers it
unchanged. The card-facing shape is
`effects.ChoosePlayer{Chooser, Among, Except, Question, Then}`
(`cards/effects/choose_player.go`), with `Among` one of `Players`,
`Opponents` or `OpponentsOf(id)`.

**It is not a target, and it is not an ETB choice.** A target is named
at announce (CR 601.2c), is public from that moment, and is re-checked
at resolution (CR 608.2b); a chosen player is named while the effect
resolves and nothing may respond to it — which is why a Slithermuse
trigger cannot be fizzled by the opponent it was aimed at. The CR
614.12 form ("AS this enters, choose a player" — True-Name Nemesis) is
a third thing again: a replacement-time choice stored on the permanent
and read for the rest of its life, the shape `ChooseColorAsEnters`
already has for colours (#742, `Card.ChosenColor`).

**It is designed elsewhere and is not built here.** Protection has
since shipped ([ADR 0072](0072-protection.md), #662), and its §7
already specifies this field down to the detail — `Card.ChosenPlayer`
on `Card.ChosenColor`'s pattern, classified `carried`, cleared on every
zone change, written by an as-enters (CR 614.12) sibling of
`QueueChoosePlayerForEffect`, with the protection grammar resolving
"the chosen player" against it so no raw UUID ever reaches a display
string. That work is **#980**, and True-Name Nemesis waits on it; this
amendment deliberately does not restate the design, because two copies
of it would drift. What #929 owes #980 is the resolution-time prompt,
and that is what it ships.

**Amendment (2026-09-19, #980 / #994): the as-enters form landed on
this kind too, and the kind learned to prune itself.**

`Game.QueueChoosePlayerAsEntersForEffect` (`game/choose_player.go`) is
the CR 614.12 sibling, and it is the SAME `option_pick`: same option
list, same gate row, same enumerator case, same wire projection.
Nothing about this amendment's "no kind of its own" changes. The only
difference is where the answer goes — `Card.ChosenPlayer` on the
permanent, rather than a `TargetPlayer` ref on one item's payload —
and that difference is a lifetime, not a prompt. The design is ADR
0072 §7 and its #980 amendment; this one still does not restate it.

What DID change about the kind is worth recording here, because it is a
property of `option_pick` and not of either player prompt.
**`ChoiceOption` can now name a seat** (`ChoiceOption.Player`, #994),
`uuid.Nil` on every option that is not about one. Two consequences:

- **An open option list can SHRINK.** A seat that leaves the game is
  pruned off every open prompt that offers it (CR 800.4a) — by
  `reassignChoiceLocked` when the chooser is the one leaving, and by
  `pruneDepartedSeatOptionsLocked` when anybody else is. Before this,
  eligibility was filtered exactly once, at queue time, and a prompt
  went on offering a player who was not a player. A list pruned to
  nothing is dropped, which is the state `QueueChoosePlayerForEffect`
  refuses to queue in the first place and the departure table's own
  `dropDiscard` for this kind.
- **A seat prompt is therefore answered with its SEAT, not its index.**
  `OptionPickPrompt.ThenSeat` is the continuation for an option list of
  players; `ResolveOptionPick` reads `PickOptions[index].Player` off the
  list the chooser was shown and hands that to the branch. The index
  form (`Then`) is unchanged and is still what every consequence-shaped
  prompt uses — a pile, a Torment branch — because those options do not
  move. A player prompt's do, and a closure holding the candidate slice
  it was built with would record the player one seat along.

**The answer rides `StackItem.Payload`.** #636 already carries "what
the effect that created this item had to tell it" as `[]TargetRef`; a
chosen player is a `TargetPlayer` ref and goes there rather than on a
second payload field. `Targets` was not an option: a `pick_target`
answer replaces `Targets` wholesale, so a player parked there would be
erased by the next re-target prompt. A clause that asks twice appends
twice in ask order, which is what makes Gluntch's "a SECOND player"
expressible — `ctx.ChosenPlayers()` is the exclusion list and
`ctx.ChosenPlayer()` is the most recent answer. A question that could
not be asked records a `TargetNone` marker rather than nothing, so a
later clause reads "nobody was chosen" instead of the previous
clause's player.

**Eligibility and order.** A seat that has left the game is not a
player (CR 800.4a) and is never offered. The remaining seats are
offered most-life-first, ties by seat, and that ordering IS the bot
policy: `legal.choiceMoves` marks an option pick's first branch
always-legal, and `docs/bot.md`'s posture for a prompt from somebody
else's card is "price what you can see and take the first offer
otherwise". Reassigning a prompt whose chooser leaves AFTER it is
queued is `reassignChoiceLocked` (`game/pending_choice.go`, the CR
800.4g/h/i function that landed with the CR 800.4 remainder in #959),
not this primitive's business. What this primitive owns is the other
moment — a chooser who is already gone when the question would be
asked — and there the prompt is simply not queued and the absence is
recorded.

**Amendment (2026-09-19, #951): the latitude is Rhystic Study's SHAPE,
not the word `pay_unless` — a prompt whose decline counters an object
on the stack blocks while that object is there.**

Ward borrows this section's prompt (CR 702.21a is a triggered ability
whose resolution is "counter that spell or ability unless its
controller pays"), and so do Daze, Dazzling Denial, Izzet Charm, Mystic
Confluence and Spell Stutter. Every reason §6 gives for letting the
table walk past a pay-unless is Rhystic Study's, and not one of them
survives the move: the question is not background bookkeeping, it is
*whether the spell underneath it resolves*. A table that resolves that
spell has ANSWERED the question by doing it — for free, against the
payer, with the ward tax skipped. #951 reproduced it with Diffusion
Sliver: any third seat passing priority before the payer answered
killed a warded permanent for nothing. CR 117.4 does not let the top of
the stack resolve while a required action is outstanding, and CR 608.2
makes the counter part of the resolution that asked the question.

So the halt is **derived, not declared**. `PendingChoice.GuardsStackItem`
records what the decline is about — the "that spell" — and
`Game.ChoicePromptBlocksTable` (now a method, because the answer is a
question about the board rather than about the prompt) blocks while
that object is still on the stack. The alternative, a second per-card
"please block" switch beside `ForceBlocks`, was rejected for the reason
the six cards above are the evidence for: every one of them was written
after §6 and every one of them got it wrong the same way. A card says
what its text says; the engine works out what that means for the
cursor.

One door, `Game.QueueCounterUnlessPaidForEffect`
(`server/internal/game/counter_unless_paid.go`), with
`effects.CounterUnlessPaid` as its card-side primitive. It also absorbs
the two checks all six cards had been spelling out for themselves: an
object that has already left the stack raises no prompt at all (there
is nothing to counter and so nothing to charge for, CR 118.12), and the
decline re-checks before countering.

**The halt cannot outlive its question, which is what keeps it from
being a wedge.** The block is a live read, so a guarded spell that
leaves the stack some other way — countered underneath the trigger,
fizzled — takes the halt with it and the table plays on without anybody
answering. The prompt's own chooser is never gated by it; a chooser who
leaves the game is settled by the departure table's `dropDecline`
column (CR 800.4f, the 2026-09-18 #961 amendment to
[ADR 0060](0060-leaving-the-game.md)), which counters the spell and
frees the table; and `internal/legal` reads the same predicate, so a
bot seat is offered the answer and answers it.

**What is unchanged.** `pay_unless` is still the one kind classified
non-blocking, `ChoiceBlocksTable(kind)` is still the answer for a KIND
and still what `TestEveryChoiceKindIsClassifiedAndEnumerated` checks,
and Rhystic Study, Smothering Tithe, Esper Sentinel, Mystic Remora and
Kazuul play exactly as they did — their declines guard nothing. Both
per-prompt narrowings remain **one-way**: they can only make a prompt
block, never let one through.

**Noticed and not changed here.** Stasis ("at the beginning of your
upkeep, sacrifice Stasis unless you pay {U}") and Pact of Negation
("pay {3}{U}{U} … if you don't, you lose the game") are the #567 shape
rather than this one — the active player, their own upkeep, a
consequence that is not a stack object — and neither sets
`PayUnless.Blocking` today. They are a separate judgement about the
same section and are left for one. *(That judgement is the amendment
below, 2026-09-19 / #997, which also retired `PayUnless.Blocking`.)*

**Amendment (2026-09-19, #997): the upkeep shape blocks, and it blocks
because the ENGINE reads the cursor — `PayUnless.Blocking` and
`PendingChoice.ForceBlocks` are gone.**

The judgement the amendment above deferred: **yes, it blocks.** "At the
beginning of your upkeep, pay <cost> or <lose something you cannot get
back>" — Stasis, Pact of Negation, every cumulative upkeep — is asked
of the **active player**, during their **own upkeep**, and what hangs
on the answer is whether a permanent is on the battlefield for the rest
of the turn, or whether the player is still in the game. That is the
reasoning the #567 amendment already accepted for CR 702.24; nothing
about it is specific to cumulative upkeep. CR 117.3 does not pass
priority on with a required action outstanding, and CR 500.2 does not
end a step until it has been taken.

**The interesting half is why the fix is not "set the flag on two more
cards".** #567 shipped exactly that flag. Stasis and Pact of Negation
were both written afterwards, with the same sentence printed on them,
and neither author found it — which is #951's argument, arriving a
second time: a card says what its text says, and the engine works out
what that means for the cursor. So the halt is **derived** here too.

`PendingChoice.OwedInStep` is a `TurnStep` — the cursor's turn number
and step, frozen together when the prompt is queued — and
`Game.ChoicePromptBlocksTable` blocks while the game is still standing
in that step. It sits beside `GuardsStackItem` and is read through the
same one predicate, so #794's rule that "does this stop the table" has
exactly one answer is intact, and `ChoiceBlocksTable(kind)` is still
the answer for a KIND and still what
`TestEveryChoiceKindIsClassifiedAndEnumerated` checks. Both narrowings
are still one-way.

**Both narrowings are now facts about the BOARD, and that is what stops
either being a wedge.** #951's lifts when the guarded object leaves the
stack; this one lifts when the cursor leaves the step. Neither can
outlive the thing it is about, so an undo, a restore or an admin
walking the cursor by hand frees the table without anybody answering.

One door, `Game.QueueUpkeepPayUnlessForEffect`
(`server/internal/game/upkeep_pay_unless.go`), with
`effects.UpkeepPayUnless` as its card-side primitive. Stasis, Pact of
Negation and `CumulativeUpkeep` go through it. `PayUnless.Blocking`,
`Game.QueueBlockingPayUnlessForEffect` and `PendingChoice.ForceBlocks`
are **removed**: with the last declared halt derived, there is no
card-level "please block" switch left to miss, which was the whole
lesson of this amendment and of #951's.

The step is read off the cursor rather than hard-coded to the upkeep,
so a beginning-of-end-step pay-or-else is owed before the end step ends
for the same reason. The primitive is named for the family every
printed card of it belongs to.

**What is unchanged.** `pay_unless` is still the one kind classified
non-blocking, and Rhystic Study, Smothering Tithe, Esper Sentinel,
Mystic Remora's Rhystic half and Kazuul play exactly as they did — they
are asked of somebody else, about nothing the cursor cares about. A
departed payer is still settled by the departure table's `dropDecline`
column (CR 800.4f), and a bot seat answers the upkeep prompt through
the ordinary pay-unless policy.

**Amendment (2026-09-19, #1045): a prompt that blocks the table must
keep an answer the resolver would accept, or be withdrawn — and for
the choose-cards family that prune is ONE function keyed by zone.**

Every amendment above is about which prompts halt the cursor. This one
is the obligation that comes with halting it: a blocking prompt whose
answers have all become illegal holds the table forever, which is the
#544 wedge arriving from the other direction.

`PendingChoiceChooseCards` froze its candidate list when the effect
asked and re-checked each pick against the LIVE zone on submit
(`checkChooseCardsPicksLocked`), with nothing in between. So a discard
prompt whose hand was wheeled away, exiled by madness or bounced to a
library while it was open had no legal answer left and could not be
discharged — and since #1027 its RUN leg never settled either, so the
rest of the printed instruction (Syphon Mind's draw, Archon of
Cruelty's last three clauses) never ran. `pruneSacrificeChoicesLocked`
had had the equivalent prune since S17; `choose_cards` never grew one.

`Game.pruneCardSetChoicesLocked` (`server/internal/game/pending_choice.go`)
is that prune, and it is **keyed by `chooseCardsFrame.zone` rather than
by the verb**. A discard is a pick over the discarding seat's own HAND,
Thoughtseize's is one over somebody else's, Skullwinder's names a
GRAVEYARD and Genesis Wave's a LIBRARY — and "is this candidate still
there" has one answer for all of them, so it is one function and not a
`pruneDiscardChoicesLocked` beside a `pruneGraveyardChoicesLocked`. It
asks the SUBMIT path's own question
(`pickStillInPickZoneLocked`, shared with the resolver) so the offered
list and the accepted list cannot drift, and the bounds move with the
list (`setCardSetCandidates`, shared with the departure prune in
`reassignChoiceLocked`) because a floor no remaining set can reach is
the same wedge one card later — CR 701.8a's "as many as you can",
spelled arithmetically.

An emptied prompt goes out through `dropChoiceLocked`, so the departure
table's second column runs and a prompt that is one leg of a run
settles it with "nothing discarded" (#1016's `dropDefault`,
[ADR 0013](0013-replacement-effects.md) §5y item 5). A pick that is no
run's leg has no continuation to run — the table's existing answer for
the kind, unwidened here.

Three call sites, the ones `pruneSacrificeChoicesLocked` already had:
the shared exit primitive (`zone_route.go`), the battlefield-leave
resume (`mutations.go`) and the departure sweep (`leave_game.go`),
because a queued choice stops priority from passing and the state-check
loop is exactly what does NOT run while one is open.

**What is deliberately not swept.** `untap_choice` carries the same
payload (`isCardSetPickKind`) and is left alone: its continuation is
the rest of the untap step, its departure row is `dropDiscard`, so a
withdrawal would end the question by stranding the step — and CR 502.3's
determination is about the active player's own permanents during their
own untap step, where nothing has priority to move them. A pick with no
zone on its frame is left alone too: it re-checks nothing on submit, so
there is no live list for the engine to be right about.

**Amendment (2026-09-23, #1263): the exclusion above was aspirational,
not enforced.** `pruneCardSetChoicesLocked`'s loop excluded a kind with
no zone on its frame (the sentence just above, correctly) but had no
kind check at all for `untap_choice` or `entry_reveal_from_hand` — and
both of them DO set a real zone (`ZoneBattlefield`, `ZoneHand`), so the
loop's comment claiming untap_choice "sets no zone so it falls out at
the next line" was never true (`queueUntapChoiceLocked` has stamped
`Zone: ZoneBattlefield` since #826) and both kinds were examined and
could be WITHDRAWN exactly like a discard prompt. Neither kind's
departure row survives that: `untap_choice`'s `dropDiscard` runs
nothing, stranding the untap step, and `entry_reveal_from_hand`'s
paused `replacementResume` is settled only by
`dropChoicesForPlayerLocked` (a player's departure), never by the
plain withdrawal `dropChoiceLocked` performs here — so a withdrawal
strands the paused CR 614 entry too, with no path back. The fix is an
explicit kind check (`c.Kind == PendingChoiceUntapChoice ||
PendingChoiceEntryRevealFromHand`) rather than any change to the zone
logic, so this paragraph's claim is now what the code does rather than
what it was supposed to do. `TestAnUntapChoiceIsNotWithdrawnWhen-
ItsCandidateLeavesTheBattlefield` and
`TestAnEntryRevealFromHandIsNotWithdrawnWhenItsCandidateLeavesTheHand`
(`card_set_prune_test.go`) pin both shapes and fail without the kind
check.

**The reachability, stated.** No catalog card empties a hand under
another player's open discard prompt today, and the same is true of the
graveyard and library picks; this is the wedge closed before a card
reaches it, which is what #1027 asked for when it filed the hole rather
than living with it. The remaining uncovered door is a card LEAVING a
hand or library for the BATTLEFIELD, which does not go through the exit
primitive (`battlefield_put.go`'s batch and `mutations.go`'s inline
entry branch) — no prompt family can reach it today, and it is named
here rather than swept blind. *(Closed 2026-09-21 by
[#1069](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1069); see
the amendment below.)*

**Amendment (2026-09-21, #1069): the entry door is watched too, through
ONE funnel rather than three sprinklings.**

The paragraph above named the door and left it open. This is the same
prune at it, and the only judgement in the change is where the call
goes.

**1. Why the exits could not cover it.** `routeDestinationLocked`
refuses a battlefield or stack destination outright — *"not an exit,
the entry path owns these"* — so `executeZoneRouteLocked` never runs
for an arrival, and a graveyard pick whose candidate is reanimated
under the open prompt, or a hand pick whose candidate a Warp World-style
effect puts onto the battlefield, kept offering a card
`checkChooseCardsPicksLocked` would refuse. Zone-keyed as the prune is
(#1045), the question is identical to the discard's: the candidate is
not in the zone the answer is re-checked against. Only the mover
differs.

**2. One funnel.** The entry side has three landings and no shared
finisher: `executeEntryToBattlefieldLocked` (every resumable entry —
the land play, stack resolution, a search, an exile return, a
reanimation, a token), `putOntoBattlefieldFromZoneLocked` (the hand /
library batch and manifest) and `moveCardByRefLocked`'s inline branch
(the sandbox move into the battlefield **or the stack**). The last two
are the two sites that are deliberately not resumable
(`ReplacementEvent.entryResumable`), which is exactly why they cannot
be folded into the first. So the prune gets one named home,
`Game.pruneChoicesAfterArrivalLocked` in `battlefield_entry.go`, that
all three call — the shape `battlefieldExitLocked` already has on the
other side, where a landing added later is covered by the rule rather
than by a code review. (*2026-09-23, #1322:* the batch is resumable now
and lands through the same halves of the finisher — see the
[ADR 0061 amendment](0061-token-creation-and-discard-are-replaceable-events.md) —
but it still announces a whole batch after landing it, so it keeps its own
call to the prune. The sandbox move is the one unresumable landing.)

It takes no card ID: the prune re-reads every open pick against the
live board, so one call answers for a whole batch of arrivals, which is
why the batch site calls it once after phase 3 rather than once per
card. And it runs LAST in each landing — after the zone move, the ETB
event and the AsEnters hook — for `executeZoneRouteLocked`'s ordering
reason: a withdrawal settles a run leg, and that continuation is the
rest of somebody's printed instruction.

**3. No double-run.** By the refusal in item 1, not by a flag: an entry
cannot reach the exit primitive's prune block, so the new call adds a
door rather than doubling one. `entry_prune_test.go` pins that as a
fact about `routeDestinationLocked` alongside the two shapes the issue
named.

**4. What is deliberately still not swept, and it is now the only one.**
`pruneSacrificeChoicesLocked` needs no entry door at all — an entry only
ADDS permanents, so it can invalidate no option on an open sacrifice
prompt. `pruneStaleZoneChangeChoicesLocked` is a different matter: an
entry DOES empty a hand slot or take a card out of a graveyard, so a
queued prompt about moving that same card out of that zone is as stale
as it would be after an exit. It is not called here because #1069
scoped one prune at one door, and because nothing in the catalog queues
such a pair today. Named here rather than swept blind — the posture
#1045 took towards this door, one issue earlier. *(Closed 2026-09-21 by
[#1175](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1175); see
the amendment below.)*

**Amendment (2026-09-21, #1175): the entry funnel runs BOTH prunes, and
the sacrifice prune stays out for good.**

Item 4 above named the second gap and left it open. This closes it, and
the change is one line — `g.pruneStaleZoneChangeChoicesLocked()` after
the card-set prune in `Game.pruneChoicesAfterArrivalLocked`
(`server/internal/game/battlefield_entry.go`) — so what is worth
recording is the three judgements around it.

**1. It is the same question, asked at the other door.**
`pausedZoneChangeStaleLocked` asks whether the card a paused exit would
move is still in the zone that exit would leave. A commander's CR 903.9
prompt over a move out of a GRAVEYARD (CR 903.9 holds "from anywhere",
#539) whose card is reanimated while the question hangs has no answer
its own resume would accept — `dropStaleReplacementResumeLocked` is the
backstop that refuses it — and the reanimation reaches no exit, because
`routeDestinationLocked` refuses a battlefield destination outright.
Only the exile ran the prune; now both doors do.

**2. The order is the exit primitive's, and it is load-bearing.**
Card-set prune first, stale-move prune second, exactly as
`executeZoneRouteLocked:718-721` has it. The card-set drop's
continuation is a RUN LEG settling with nothing (#1016's `dropDefault`);
the stale-move prune's is a ROUTE continuation
(`abandonZoneRouteLocked`, #865) that can start the next move or queue
the next leg's prompt. Reversing them would let a route's next leg be
queued in front of a withdrawal the same arrival already owes.

**3. No double-run, and nothing new to prove it with.** The structural
fact item 3 above rests on covers the second prune unchanged: an
arrival never reaches `executeZoneRouteLocked`'s block, so the funnel
adds a door rather than doubling one. The second prune does bring one
hazard the card-set prune did not — a route continuation is somebody's
printed instruction, so running the funnel twice over one arrival would
run it twice — and the prune is idempotent because it re-reads the live
queue and a withdrawn prompt is no longer in it.
`TestTheArrivalFunnelIsIdempotent` pins that beside the issue's own
shape in `entry_prune_test.go`.

**4. `pruneSacrificeChoicesLocked` is now permanently out, not
deferred.** Its question is "is this candidate still on the battlefield
under its chooser's control", and an entry only ADDS permanents. There
is no board an arrival can produce that invalidates an option on an
open sacrifice prompt, so this is a closed argument rather than an
unscoped one. The entry funnel holds two prunes and will not grow a
third for this reason.

**Reachability, restated.** Still none in the catalog: the prompts in
question block the table (#791's gate), so one resolving effect would
have to hold the prompt open and move the same card onto the
battlefield, and no card does. This is the wedge closed before a card
reaches it, which is the posture #1027, #1045 and #1069 each took in
turn.

**Amendment (2026-09-22, #1198): a card-set pick can be welded to the
ENTRY pipeline, and the three tables say so one row each.**

§6's four tables — the gate (`choiceGateDecisions`), the departure rule
(`choiceDepartureDecisions`), the enumerator's `choiceMoves` and the
heuristic's `valueOfChoice` — are the whole contract for a new
`PendingChoiceKind`, and two tests refuse a kind that skips one
(`TestEveryChoiceKindIsClassifiedAndEnumerated`,
`TestEveryChoiceKindHasAReassignmentDecision`).
`entry_reveal_from_hand` (#1198, "as this land enters, you may reveal an
Island or Swamp card from your hand"; see
[ADR 0013](0013-replacement-effects.md) §5z for the pipeline half) is the
third kind to carry the `choose_cards` PAYLOAD after #826's
`untap_choice`, and the first to carry it welded to a PAUSED EVENT rather
than to a resolving effect. Its four rows, and the one thing each says
that is not obvious:

- **Gate: blocks.** For `entry_pay_life`'s reason rather than
  `choose_cards`': the permanent is mid-entry and the whole CR 614
  pipeline is suspended on the answer. A table that could walk past the
  question would be answering it by entering.
- **Departure: `{}` — dropped, and the drop does nothing**, which is
  `entry_pay_life`'s row verbatim and for its argument. The prompt is
  never reassigned (CR 800.4f: the reveal is the "unless" of the departed
  player's own entering permanent, which CR 800.4a takes out of the game
  in the same breath), and the paused event is not left dangling by the
  empty second column: the frame rides `PendingChoice.replacementResume`,
  so `dropChoicesForPlayerLocked` hands it to
  `finishDroppedReplacementLocked` → `abandonZoneRouteLocked` with no row
  of its own. **`dropDefault` would be wrong here**, not merely
  unnecessary: this kind's continuation is not a card's next sentence, it
  is a replacement event, and settling it twice — once through the drop
  action and once through the frame — is the double-resume the second
  column exists to avoid.
- **Enumerated: on the `choose_cards` / `untap_choice` branch**, a third
  verb and nothing else. The bounds ride on the choice, every set is run
  past `ChooseCardsPickLegalLocked`, and the floor is zero — so "reveal
  nothing" is the `AlwaysLegal` answer and no board can leave this seat
  with an empty move list.
- **Scored: its own branch, not `choose_cards`'.** The sign is the whole
  decision (#798). A card named to a `choose_cards` prompt over a bot's
  own hand is a card GIVEN UP, so that branch scores an answer by what it
  keeps; a card named here is revealed and stays in hand, so naming one
  costs nothing and buys an untapped land. #1028's fuel pricer is not the
  hint either — fuel prices a card SPENT to a cost, and a reveal spends
  nothing. Scored on the `untap_choice` side of the ledger: more is
  better, and the count settles itself.

**And one sweep it is deliberately outside.** `pruneCardSetChoicesLocked`
is not extended to it, for `untap_choice`'s reason plus one of its own:
the prune DROPS a prompt whose candidates have all gone, and dropping
this one would end the question by stranding the entry it is pausing.
It cannot need the prune either — its floor is zero, so a candidate list
emptied under it still has an answer the resolver accepts, which is the
property `untap_choice` does not have and `choose_cards` with a floor of
one does not have. The `pickStillInPickZoneLocked` re-check on submit
still refuses a stale pick, so the worst an un-pruned list can do is cost
one rejected click.

**Amendment (2026-09-22, #1214): three resolution-time picks over
cards and permanents — one payload, three kinds, one continuation.**

The #568 amendment above built the one resolution-time question the
queue could not ask ("choose one of the following", addressed to any
seat) and said a pile split needs no kind at all because it is two
chained prompts. Three rows of `docs/engine-seams.md` were the
questions it did not build, and all three are about CARDS or
PERMANENTS rather than about a labelled branch:

- **an opponent picks from a set you revealed** — Gifts Ungiven
  ("target opponent chooses two of those cards"), Intuition;
- **a non-owner chooses among another player's permanents** — Tragic
  Arrogance ("for each player, you choose from among the permanents
  that player controls …"). `PendingChoiceSacrifice` is queued
  `{Chooser: playerID, FromPlayer: playerID}` at its one queue site and
  `ResolveSacrificeChoice` refuses anything else, so nothing could
  point a permanent pick across the table;
- **"choose N of your own permanents", at resolution** — Scapeshift's
  "sacrifice any number of lands". The existing sacrifice prompt is a
  fixed count asked one permanent at a time, which cannot say "any
  number" and cannot be read for a total.

**One payload.** All three carry the choose-cards payload —
`ChooseCards`, `ChooseMin`, `ChooseMax` and a `chooseCardsFrame` — so
`isCardSetPickKind` (`chained_choice.go`) admits them, beside
`choose_cards`, CR 502.3's `untap_choice` and #1198's
`entry_reveal_from_hand` (the amendment above), and every rule about the
payload is written once and asks it:
`checkChooseCardsPicksLocked` (bounds, candidates, duplicates, the
live-zone re-check and #1017's set-level `Validate`),
`ChooseCardsPickLegalLocked` (the enumerator's window onto that),
`setCardSetCandidates`, and both prunes that keep an open prompt honest
as the board moves under it. `reassignChoiceLocked`'s candidate prune
became one `isCardSetPickKind` arm in the same pass, replacing the
`PendingChoiceChooseCards` case that was the same five lines.

**Three kinds, and each difference is observable.** The test surveil
had to pass to be a kind rather than a flag on scry:

| | `reveal_pick` | `their_permanents` | `own_permanents` |
|---|---|---|---|
| the pool | cards the card REVEALED (CR 701.20) | another seat's battlefield | the chooser's own battlefield |
| what a non-chooser sees | the cards and the bounds — the reveal is public | the cards and the bounds — the battlefield is public | the same |
| how a bot should read it | rank the pool by what matters (`Options.OrderTargets`) | the same | rank by what the seat would miss LEAST (`Options.OrderCostFuel`) |
| CR 800.4g | reassigned | reassigned | never — it is the chooser's own material |

A `choose_cards` over the same IDs would be wrong on every row.
`filterPendingChoices` withholds even a choose_cards prompt's BOUNDS
from a non-chooser, because its pool is usually a hand; running a
public reveal through that would hide from the table a fact it watched
happen. And a policy handed one ordering hook where the other was
wanted keeps its worst land and hands an opponent their bomb — the
mistake `Options.OrderCostFuel` exists as a separate type to prevent.

**One continuation: they are RUNS.** Every one of the three is queued
through `runPromptsLocked` (`prompt_run.go`), the shape #1019 built for
a prompted sacrifice and #1027 generalised for a prompted discard. That
is not reuse for its own sake — Tragic Arrogance is ONE printed
instruction asked as one prompt per player, and its "then each player
sacrifices all other nonland permanents they control" may not run until
the last of them is answered. It also settles the drop path for free:
each prompt is one LEG, so `dropDefault` reaches `settleRunLegLocked`
through `PendingChoice.promptRun` — the branch
`defaultDroppedChoiceLocked` already takes on the RUN LINK rather than
on the kind (#1027) — and none of the three needed a case of its own
anywhere. See ADR 0060's amendment of the same date for the departure
rows.

**Which kind a leg is queued as is decided in one line.**
`PermanentsPickedThenForEffect` asks whether the leg's subject IS the
chooser: yes is an `own_permanents`, anything else is a
`their_permanents`. Tragic Arrogance walks every player including its
own controller, so one printed sentence is both kinds and the card says
nothing about either.

**A pile split still needs no kind of its own — but its first leg now
has a name.** `QueuePileSplitForEffect` is unchanged in shape: a pick
addressed to the splitter, chained to an `option_pick` addressed back
to the controller. What changed is that the first leg is a
`reveal_pick` rather than a `choose_cards`, which is what it always
was — "an opponent picks from a set you revealed" is the sentence Fact
or Fiction prints. Two things follow. The prompt stops hiding its
bounds from the rest of the table. And it fixes a hole the #1006
amendment to ADR 0060 left one leg upstream of where it was looking: a
splitter who left AFTER the question went up hit a `dropDefault` that
found no run and no option frame on the prompt, ran nothing, and Fact
or Fiction put neither pile anywhere — the exact failure that amendment
names. It is now one leg of a run, so the withdrawal settles with
nothing separated and the controller still takes a pile.

**All three block the table**, for `option_pick`'s reason stated once:
the effect that asked is paused mid-resolution and its continuation is
the rest of the card. `their_permanents` is the one worth naming out
loud, because it LOOKS like `pay_unless`'s background question — a
prompt addressed to somebody who is not the permanents' controller —
and is not: nothing about a Rhystic tax is holding a spell
half-resolved.

**Narrated.** `EventCardsChosen` → `LogChooseCards`, for the reason
#1023 gave a chosen colour a line: a decision the table watched
somebody make is a decision the history has to carry. Without it the
only trace of Tragic Arrogance is a column of sacrifices with nobody's
name on them.

**Out of scope, stated.** The seam rows keep two cards each that this
does not reach, and both are a second axis rather than a deeper version
of this one. The Legend of Yangchen's chapter I ("starting with you,
each player chooses up to one permanent … from among permanents your
opponents control") needs several players choosing from ONE SHARED
POOL, with each answer narrowing the next — a run over one pool, not a
run over one pool each. Gluntch, the Bestower needs two target players
before the pick and a different effect per seat. Neither is blocked on a
kind any more; both are card work plus a sequencing shape, and they
stay on their rows.

**Amendment (2026-09-23, #1225): a withdrawn mid-card `choose_cards`
runs the rest of the card. The #1045 amendment's "unwidened here" is
repealed.**

That amendment closed the wedge and then declined the second half of
it, in one sentence: *"A pick that is no run's leg has no continuation
to run — the table's existing answer for the kind, unwidened here."*
It is wrong, and it is wrong about the commonest shape this kind has.

**The shape it missed.** Three things can be waiting on a dropped
prompt, and `defaultDroppedChoiceLocked` knew two of them. A RUN LINK
(#1019 / #1027): the leg settles with nothing moved. An OPTION FRAME
(#1006): the continuation runs with `NoChoiceIndex`. The third is a
`choose_cards` carrying **only a `chooseCardsFrame`** — a pick chained
from inside a resolution that is paused waiting for it, which is what
`effects.SacrificeChoice` is and what its own doc comment says it is
for: *"a sacrifice in the MIDDLE of an effect — Torment of Hailfire
repeats X times, and the next repetition must not be asked until this
one has finished."* `optionPickResume` is nil there,
`runWithNoChoice` returns nil on a nil receiver, and the rest of the
card never ran. **Torment of Hailfire stopped at the victim whose
board emptied and never asked the opponents after them** — the same
sentence the #1006 amendment to ADR 0060 wrote about the `option_pick`
half of the very same card, one prompt further in. The floor of one is
what makes it reachable: a zero-floor pick keeps "choose nothing" when
its list shrinks, so `pruneCardSetChoicesLocked` leaves it standing.

**The decision: the drop runs the frame with NOTHING PICKED.** One
case added to `defaultDroppedChoiceLocked`
(`server/internal/game/option_pick.go`), performed by
`chooseCardsFrame.runWithNoChoice`
(`server/internal/game/chained_choice.go`) — the sibling of
`optionPickFrame.runWithNoChoice`, and the one place "nobody chose" is
handed to this payload.

Three reasons it is the right answer rather than a flag on the frame
or a run wrapped around each caller, which were the two shapes #1225
proposed:

1. **The empty pick is not a new outcome.** `QueueChooseCardsForEffect`
   deliberately has no empty-candidate short-circuit, so every caller
   of it already wrote the "there was nothing to ask" path by hand —
   and every one of them runs *the same closure* with *the same empty
   answer*. `SacrificeChoice` runs `Then` immediately for a player with
   no candidate permanent; `PutFromLibraryOntoBattlefield` and
   `TakeFromLibraryToHand` call `finish(g, nil)`; Ward's sacrifice
   counters the spell. The drop was the one path into those
   continuations that did not reach them. What this fixes is a
   card that behaves one way when the board was empty as the question
   was asked and another way when it emptied while the question was
   open.
2. **`Validate` is untouched, because it was already excluded.**
   `ChooseCardsPrompt.Validate` is documented as never being called for
   an empty pick, since a floor of zero has to keep "choose nothing" as
   an answer the engine cannot refuse. So there is no set rule for the
   drop to be judged against and none to bypass.
3. **#1027's rule survives intact: branch on the PROMPT, not on the
   kind.** The run link is asked FIRST and exclusively, because a run
   leg's own frame settles the run from inside itself (the discard's
   `discardCardsLocked` → `opts.then`) and running both would settle
   the leg twice and pay the run out before its other legs were
   answered — `TestARunWhoseLegWasWithdrawnStillCompletes` is the guard.
   A prompt with neither a run nor a `then` still runs nothing, which
   is Thoughtseize's pick and is unchanged.

**What changes for the catalog, swept site by site.** Twenty catalog
`choose_cards` sites plus the engine's two. Seven move; thirteen
cannot.

- **Two cards stopped halfway and now finish** — Torment of Hailfire
  (`effects.SacrificeChoice`; the next repetition and every later
  victim) and Gluntch, the Bestower (the second and third players were
  never chosen). Both are the #544 shape.
- **Four clauses now run their remainder with nothing chosen**, which
  is byte for byte the call their own empty-candidate path already
  makes: `PutFromHandOntoBattlefield` (`then` with `Entered` unset),
  `PutFromLibraryOntoBattlefield` and `TakeFromLibraryToHand` (both
  `finish(g, nil)`), and Invasion of Tarkir (its reflexive damage
  trigger with X = 0 revealed Dragons).
- **One card was neither paid nor countered and now resolves the
  "unless"** — Vein Ripper's `ward—sacrifice a creature`. A payer
  whose last creature leaves mid-pick has not paid, so the spell is
  countered, which is exactly the branch the queue-time guard takes
  for a payer who had no creature to begin with. This is the one
  behaviour change that is not simply "more of the card happens", and
  it is CR 800.4f's shape reached through `dropDefault` rather than
  `dropDecline`.
- **Thirteen sites are unchanged by construction** — the ones whose
  continuation opens `if len(picked) == 0 { return nil }` or loops
  over the picks and so does nothing with none, and Sylvan Library,
  whose `sylvanLibrarySettle(…, nil)` returns immediately. Sylvan
  Library is pinned by a test of its own rather than by argument,
  because its continuation is the one that recurses into further
  prompts.

**The prompt kinds that are NOT touched, and why the table is still
what decides.** `untap_choice` and `entry_reveal_from_hand` carry the
same payload (`isCardSetPickKind`) and both are `dropDiscard` rows, so
neither reaches this action at all; `entry_reveal_from_hand` also
carries no `then`. The three #1214 picks are always run legs and take
case 1 unchanged. The four-table contract this section states for a
new kind is unchanged: what moved is the meaning of ONE cell of one
table, for one kind.

**Where the departure table is printed**, and the two gates in front
of the action, are ADR 0060's: the row is still
`{reassign: true, onDrop: dropDefault}` and `dropDefault`'s definition
there — *"the frame runs with the outcome the kind reserves for
'nobody chose'"* — needed no change, because an empty pick is that
outcome for this payload. Only the claim that this kind had no such
outcome, made here, did.

## Out of scope (explicit deferrals)

- **Treasure's sac-for-mana** is inert until S21 ships sacrifice
  as a cost component; Smothering Tithe makes countable artifacts.
- **"You may draw"** on Rhystic Study is treated as "draw".

- **Modal triggers** ("draw a card or gain 3 life") still need a
  `ModePrompt` slot; nothing in the catalog needs one yet.
- ~~**Trigger ordering UI** for one player's simultaneous triggers
  (CR 603.3b)~~ — shipped in sub-PR 8: `PendingChoiceTriggerOrder`
  holds the APNAP drain until each seat with ≥2 *differing*
  triggers has ordered them (identical ones auto-order, and since
  #1511 so does a batch that is all prowess — see that amendment; the
  submitted order is resolution order). A trigger arriving while a
  prompt is open re-asks with the full list.
- ~~**Cast / combat-damage triggers**~~ — shipped in sub-PRs 6 and 7
  in the `NewTriggeredItem` shape.
- ~~**Stack overlay art for ability items.**~~ Shipped in sub-PR 8:
  the overlay resolves `source_card_id` against battlefield / exile
  / graveyards for art, title and target names.
- **`PlayCard`** (hand → battlefield sandbox drop, pre-S13.1) still
  emits no ETB at all. Left alone; `move_card` is the verb the
  client uses.

## Consequences

- The test harness `passPriorityAroundTable` now waits for
  `Game.Stack`, `StackMeta`, and `PendingTriggers` to all empty, so
  "cast creature → ETB trigger → effect" settles in one call. Tests
  for optional triggers answer the prompt and call it again.
- The Playwright S19 suite resolves triggers through each player's
  own "next" button (`resolveStack`) rather than an admin
  `pass_priority`, so a browser that auto-passed can't be
  double-passed into a step advance.
- Engine coverage: effect runs on resolution not build; fizzle when
  every target is gone; effect error surfaces and clears the item;
  effect survives `Clone`/`RestoreFrom`; sandbox move drains onto
  the stack. Catalog coverage: countering Mulldrifter's trigger
  draws nothing; Reclamation Sage fizzles when its target leaves in
  response and does not re-pick; two dies triggers from one wrath
  stack APNAP.

## Addendum (2026-09-17): trigger doubling (CR 603.2d) — Accepted

**Status:** Accepted · 2026-09-17 · unscheduled (card-coverage audit, wave 2) · tracked on [#752](https://github.com/krakenhavoc/cmd_and_ctrl/issues/752)
**Numbering:** an addendum to ADR 0018, not a new ADR. No new number, and the ADR range line in AGENTS.md §3 is unchanged.
**Builds on:** this ADR (the harvester, `Build` / `Effect`, the APNAP drain, the `trigger_order` prompt),
[ADR 0049](0049-card-engine-seam-review.md) D2 (`OncePerBatch`, #587) and D4 (`CardDef`, #622),
the reflexive-trigger seam (#636, `game/reflexive.go`), the delayed-trigger queue
([ADR 0026](0026-delayed-triggers.md), `game/delayed.go`), the simultaneous-exit batch
(S23, `game/simultaneous.go`), [ADR 0041](0041-game-persistence.md) (snapshots) and
[ADR 0055](0055-loop-breaker.md) (the loop breaker's per-key count).
**Owner decisions:** three questions, answered 2026-09-17 and recorded at the
[end of this addendum](#decided-2026-09-17). The decisions below apply them:
extra instances are tagged on the stack overlay and on their prompt with no log
line (question 1), the first wave includes Elesh Norn, Mother of Machines and
Veyran, Voice of Duality with declared caveats (question 2), and each doubled
optional trigger gets its own yes/no prompt (question 3).

Line references are to `origin/develop` at `684f2786`.

### Context

#### What the rules ask for

CR 603.2d (Aug 7 2026 edition):

> An ability may state that a triggered ability triggers additional times. In
> this case, rather than simply determining that such an ability has triggered,
> determine how many times it should trigger, then that ability triggers that
> many times. An effect that states that an ability triggers additional times
> doesn't invoke itself repeatedly and doesn't apply to other effects that
> affect how many times an ability triggers. An effect that states a triggered
> ability of an object triggers additional times refers only to triggered
> abilities that object has, not to any delayed or reflexive triggered
> abilities (see rule 603.7 and rule 603.12) that may be created by abilities
> the object has.

The printed rulings on the cards this addendum is for (Scryfall, checked
2026-09-17) settle the rest. They say the same things across Panharmonicon,
Teysa Karlov, Yarok, Elesh Norn, Naban, Katara, Starfield Vocalist, Annie Joins
Up, Roaming Throne, Felix Five-Boots and Drivnod:

- **Not a copy.** "Doesn't copy the triggered ability; it just causes the
  ability to trigger twice." Modes and targets are chosen separately for each
  instance as it goes on the stack, and choices made on resolution are made
  separately too.
- **Doublers add up, they don't multiply.** Two Panharmonicons give three
  instances, three give four.
- **Simultaneity counts in both directions.** A permanent entering at the same
  time as Panharmonicon, Yarok, Elesh Norn, Naban, Katara or Starfield Vocalist
  (including the doubler itself) is doubled. A creature dying at the same time
  as Teysa or Drivnod (including Teysa herself) is doubled. If Teysa and a
  second Teysa meet through the legend rule, "an ability that triggers when it
  dies due to the legend rule triggers three times".
- **The cause is the event, not the words.** Teysa doubles "whenever an
  artifact is put into a graveyard from the battlefield" when an artifact
  creature dies, and doubles a "leaves the battlefield" trigger when the
  creature left by dying. She does not double "whenever you sacrifice a
  creature". Isshin doubles only conditions "directly related to attacking",
  not "whenever this creature becomes tapped". Felix doubles only triggers on
  the damage itself, not Ajani's Pridemate gaining from lifelink.
- **The creature is judged as it exists on the battlefield**, continuous
  effects included (a land that has become a creature dies and Teysa counts it;
  a Runeclaw Bear under Arcane Adaptation naming Wizard is a Wizard for Naban).
- **The count is fixed when the ability triggers.** Making a creature legendary
  after its ability triggered adds no instance under Annie Joins Up, and making
  it nonlegendary afterwards removes none.
- **Controller of the entering or dying object doesn't matter** unless the
  doubler prints "you control" (Naban's "a Wizard you control", Felix's "a
  creature you control"). The controller of the ability's *source* does: "a
  triggered ability of a permanent you control". Cloud, Midgar Mercenary is the
  one card here with no "you control" at all: "a triggered ability of Cloud or
  an Equipment attached to it".
- **Replacement effects and "as enters" choices are unaffected.** They are not
  triggers, and the engine already doesn't route them through the harvester.
- **Linked abilities:** extra instances are linked to the same second ability.
  "The exiled card" means every card any instance exiled.

#### Where triggers are put on the queue today

Every catalog trigger that comes from an event passes through
`dispatchTriggerLocked` (`game/triggers.go:364`). Its callers on develop:

| caller | line | what it harvests |
|---|---|---|
| `harvestFromZone` | `triggers.go:310` | battlefield watchers |
| `harvestCastFromStack` | `triggers.go:345` | `FromStack` abilities of the spell just cast (cascade) |
| `harvestLTB` | `triggers.go:449` | the leaving card's own triggers, off its LKI snapshot |
| `harvestSimultaneousExitLocked` | `simultaneous.go:147` | watchers that left earlier in the same batch |
| `QueueReflexiveTriggerForEffect` | `reflexive.go:175` | **CR 603.12 reflexive triggers** (shipped by #636 after the issue was written) |

Three more places build a triggered item without dispatch:

| site | line | what |
|---|---|---|
| `fireDelayedTriggersLocked` | `delayed.go:161`, queue at `:181` | CR 603.7 delayed triggers |
| `queueAltCostEntryTriggerLocked` | `alternative_cost.go:549`, queue at `:563` | evoke's "when this permanent enters, if its evoke cost was paid, its controller sacrifices it" (CR 702.74a). Warp's exile at `:557` is a delayed trigger. |
| `AnnounceTrigger` | `mutations.go:2093` | the sandbox's manual "trigger" button |

Three facts on develop shape the design:

1. **The issue's proposed check point would double reflexive triggers.**
   #752 suggests counting doublers inside `dispatchTriggerLocked`. Since #636,
   reflexive triggers enter that same function (`reflexive.go:175`), and CR
   603.2d excludes them by name.
2. **`OncePerBatch` would swallow the extra instance.** `dispatchTriggerLocked`
   returns at `triggers.go:365` when `triggerInFlightLocked` (`:554`) finds an
   item with the same source and key on `PendingTriggers`, on `StackMeta`, or
   waiting on a trigger or target prompt. A second dispatch for the same match
   finds the first one and returns.
3. **`harvestLTB` deletes the leaving card's LKI before the simultaneous-exit
   pass runs** (`defer delete` at `triggers.go:405`, and `OnEvent` calls
   `harvestSimultaneousExitLocked` after `harvestLTB`). A dying doubler's
   characteristics must therefore be read before that delete, or out of the
   batch copy (`simultaneous.go:78`).

#### What already exists

- `CardDef` (`game/carddef.go:31`): one precomputed catalog lookup, with a
  per-slot hook variable kept only where a test needs to stub it.
- `TriggeredAbility.Key` and `OncePerBatch` (`triggers.go:177-194`).
- The trigger and target prompts carry a value copy of the source, the LKI and
  the `Build` closure in `triggerResumeFrame` / `pickTargetFrame`
  (`pending_choice.go:604-625`), so each instance can own its own prompt.
- `seatNeedsTriggerOrder` (`mutations.go:2928`) already treats items with the
  same source and label as identical and skips the `trigger_order` prompt for
  them.
- Entries that go through `putOntoBattlefieldFromZoneLocked` move every card
  before announcing any of them (`battlefield_put.go:330-346`), so a watcher or
  doubler in the batch sees the others. Token creation announces each token as
  it is created (`effect_api.go:2098-2109`).
- The one catalog card that already declares the missing seam as a caveat:
  Cloud, Midgar Mercenary (`cards/effects/cloud_midgar_mercenary.go:34`).

### Decision 1 — A doubler is a catalog slot: `Spec.TriggerDoublers`

```go
// game/trigger_doubling.go
type TriggerDoubler struct {
	// Label names the static for tests and the attribution ("Panharmonicon").
	Label string
	// Applies reports whether this doubler adds one instance of the
	// ability described by q. Runs under g.mu in write mode and must not
	// take public locks or mutate state.
	Applies func(g *Game, q TriggerDoublingQuery) bool
}

type TriggerDoublingQuery struct {
	Event Event

	// The doubler as it is now (battlefield) or as it last existed (a
	// batch copy or the LKI of the card whose exit is being reported).
	Doubler    Card
	DoublerLKI Characteristic

	// The ability's source and the characteristics the harvester judged
	// it on (Effective() on the battlefield, the LKI snapshot for an LTB,
	// the batch copy for a simultaneous exit).
	Source    Card
	SourceLKI Characteristic
	// FromSpell is true for a FromStack ability of a spell being cast.
	// Every doubler except Echoes of Eternity prints "of a permanent".
	FromSpell bool
	Ability   *TriggeredAbility

	// Subject is the object the event is about (the entering, dying or
	// attacking permanent, the spell cast) with its characteristics as
	// the rulings require: live on the battlefield for an entry or an
	// attack, the LKI snapshot for an exit. Zero when the event has none.
	Subject    uuid.UUID
	SubjectLKI Characteristic
	HasSubject bool
}
```

`effects.Spec` gains `TriggerDoublers []game.TriggerDoubler`, `CardDef` gains
the same slot, and `buildDef` copies it. A `CatalogTriggerDoublers` hook
variable is added beside `CatalogTriggers`, because the engine tests in
`internal/game` stub doublers without importing the catalog (#622's rule for
when a per-slot variable earns its place).

**Why a predicate over the event rather than a declared cause enum.** The
wording varies more than an enum would (Gandalf's "a legendary permanent or an
artifact entering or leaving", Veyran's "you casting or copying", Felix's "a
creature you control dealing combat damage to a player", Cloud's "as long as
Cloud is equipped"). The common shapes become one-line helpers (Decision 6),
and a card with unusual wording writes its own predicate the way cards already
write `AppliesTo`.

**Why not a `StaticAbility`.** Statics are layer effects that the layer
engine recomputes. A doubler changes nothing in any layer. It is read at one
moment, by the harvester, and putting it into the layer system would make every
recompute carry a slot that is never applied.

**The count is `1 + the number of doublers whose Applies returns true`.** Each
doubler adds exactly one, so two Panharmonicons give three instances. A doubler
is never asked about its own contribution or another doubler's (the second
sentence of CR 603.2d), because doublers are not triggers and the scan never
looks at instances it has already added.

### Decision 2 — The count is taken at the harvest, not inside `dispatchTriggerLocked`

`dispatchTriggerLocked` is split in two:

```go
// harvestMatchLocked: the four harvest callers use this instead of
// dispatchTriggerLocked.
func (g *Game) harvestMatchLocked(pass *harvestPass, source Card, lki Characteristic, t TriggeredAbility, fromSpell bool) {
	if t.OncePerBatch && g.triggerInFlightLocked(source.InstanceID, t.Key) {
		return
	}
	extra := g.triggerDoublersLocked(pass, source, lki, t, fromSpell) // []doublerRef
	g.dispatchTriggerInstanceLocked(pass.ev, source, lki, t, doublerRef{})
	for _, d := range extra {
		g.dispatchTriggerInstanceLocked(pass.ev, source, lki, t, d)
	}
}

// dispatchTriggerLocked keeps its signature and meaning for the
// reflexive path: one instance, with the in-flight check.
func (g *Game) dispatchTriggerLocked(ev Event, source Card, lki Characteristic, t TriggeredAbility) {
	if t.OncePerBatch && g.triggerInFlightLocked(source.InstanceID, t.Key) {
		return
	}
	g.dispatchTriggerInstanceLocked(ev, source, lki, t, doublerRef{})
}
```

`dispatchTriggerInstanceLocked` is today's body from `triggers.go:368`
onward: the CR 603.3d empty-target drop, the optional prompt, the target pick,
`Build`, and the queue.

What this decides:

- **Reflexive triggers are never doubled**, because `QueueReflexiveTriggerForEffect`
  keeps calling `dispatchTriggerLocked`. **Delayed triggers are never doubled**,
  because `fireDelayedTriggersLocked` never reaches dispatch. Both are the CR
  603.2d exclusion, enforced by where the count is taken rather than by a flag
  someone could forget to set.
- **Each instance is a complete, independent dispatch.** It gets its own CR
  603.3d legal-target check, its own "you may" prompt, its own target pick, its
  own `Build` call and its own `EventTrigger`. That is the "choices are made
  separately for each instance" ruling, and it needs no new prompt kind.
- **The instances are queued one after another**, the first before the extras,
  so on `PendingTriggers` they are adjacent and in doubler order.
- **The manual `AnnounceTrigger` button is not doubled.** A player announcing
  by hand announces as many as they mean to.

#### Evoke's sacrifice trigger goes through the same count

CR 702.74a makes evoke's sacrifice "a triggered ability that functions on the
battlefield", triggered by the permanent entering, so Panharmonicon, Yarok,
Katara (for an Ally) and the like double it. `queueAltCostEntryTriggerLocked`
builds a `harvestPass` for a synthetic `EventETB` naming the card (the real
`EventETB` was emitted just before, at `mutations.go:1709` / `entry_choice.go:367`),
asks the same `triggerDoublersLocked`, and queues one sacrifice item per
instance. Nothing a player sees changes except the stack: the second sacrifice
resolves after the permanent is gone, and the existing `Effect` already does
nothing then (`alternative_cost.go:569-578`). Warp's exile stays a delayed
trigger and is not doubled (CR 702.185a, CR 603.2d).

#### Saga chapters are ordinary triggered abilities

Chapter abilities are catalog `TriggeredAbility` values watching
`EventSagaChapter` (`cards/effects/saga.go:51`). They reach the harvester like
any other ability, so a doubler keyed on the *source* (Katara, Annie Joins Up,
Roaming Throne, Echoes of Eternity) doubles them when the Saga fits its filter.
Doublers keyed on an *event* (entering, dying, attacking) do not, because the
chapter's event is a lore counter. For chapter I on a Saga's entry, this is the
engine's reading of CR 714.3a (the counter is put on "as it enters", a
replacement) and CR 714.2b (the trigger condition is the counter). Sub-PR 2
checks it against the rulings before any entry doubler ships. If a ruling says
otherwise, the entry helper gains the `EventSagaChapter` case whose counter came
from the entry, and nothing else moves.

### Decision 3 — Which doublers are asked, and as what

`OnEvent` builds a `harvestPass` once per event and passes it to all four
harvest functions:

```go
type harvestPass struct {
	ev         Event
	subject    uuid.UUID
	subjectLKI Characteristic
	hasSubject bool
	doublers   []doublerCandidate // nil until the first match needs them
	scanned    bool
}
```

1. **The subject is resolved eagerly, at the top of `OnEvent`.** For
   `EventLTB` it is the LKI snapshot of `ev.CardID`, read *before*
   `harvestLTB`'s delete (fact 3 in Context). For `EventETB`, `EventZoneMove`
   into the battlefield, `EventTokenCreated` and `EventAttack` it is the live
   battlefield card's `Effective()`. For `EventCast` it is the spell on the
   stack. For a combat `EventDealDamage` it is `ev.Source`, with `ev.Actor`
   already carrying its controller at emit time (`events.go`, the `Combat`
   field comment). This costs one map lookup or one battlefield find per event,
   and only for those kinds.
2. **Doubler candidates are collected lazily, on the first match of the
   event.** Most events match nothing, and most games have no doubler, so the
   scan runs only when a trigger is about to be dispatched, and then at most
   once per event. The candidates are:
   - every battlefield permanent whose `CatalogAbilityKey` has a non-empty
     `TriggerDoublers` slot (a permanent under a CR 613.1f "loses all
     abilities" effect has no key, so it is skipped: the ability-removal case
     from the issue);
   - every card in the open simultaneous-exit batch (`g.simultaneousExit`) that
     is no longer on the battlefield, read through `CatalogAbilityKey(copy)` on
     the batch copy, exactly as `harvestSimultaneousExitLocked` reads watchers;
   - for `EventLTB`, the leaving card itself when it is not in a batch: its
     `CatalogKey` from its destination zone, skipped when the captured LKI has
     `AbilitiesRemoved`, exactly as `harvestLTB` does.

   Candidates are de-duplicated by instance ID, and a batch copy or LKI wins
   over a destination-zone card.
3. **The candidate list is safe to reuse across the event's matches.** Nothing
   between the first match and the last one can change the battlefield:
   `Build` must not mutate state (Decision 2 of this ADR), and queueing a
   prompt or an item moves no card. A nested event (a listener emitting
   during dispatch) builds its own pass.

What this gives, against the rulings:

- **A doubler entering with the triggering permanents counts** whenever the
  engine's entry path puts them on the battlefield before announcing them
  (`battlefield_put.go:330-346`). Panharmonicon's own entry counts for an
  "whenever an artifact enters" watcher, because Panharmonicon is on the
  battlefield when its own `EventETB` fires. Where an entry path announces one
  permanent at a time (token creation), a doubler that enters later in the
  same effect misses the earlier ones. That is the gap watchers already have
  on that path, and this design adds no new one.
- **A doubler leaving in the same event counts**: Teysa dying alone (her own
  LKI), Teysa in a wipe (her batch copy, still visible when a later death in
  the batch is announced), and the legend-rule case (the dying Teysa's LKI
  plus the surviving one on the battlefield, giving three).
- **The count is taken once, when the ability triggers.** A doubler that
  leaves while an instance's prompt is open does not remove that instance, and
  a doubler that arrives later adds none (the Annie Joins Up ruling).

### Decision 4 — `OncePerBatch`: checked once per match, never per instance

The in-flight check runs once, before any instance is dispatched
(`harvestMatchLocked` above). Every instance of the match, including the extras,
is then queued without consulting it. The next event of the same batch finds
the first instance in flight and is declined as it is today, extras included.
Isshin plus Adeline with three attackers is exactly two Adeline triggers.

The check itself is unchanged, so its purpose for a later batch is unchanged.
Whatever replaces it later (see the follow-up below about a batch that
arrives while the previous batch's item is still on the stack) also runs once per
match, because it sits in the same place.

**Declared limitation: the doubler count comes from the batch's first event.**
The engine has no batch identity on events: "whenever one or more" is modelled
as "the first event of the batch, while nothing from it is in flight". If a
doubler's filter only matches a later member of the batch, the extra instance
is missed. Example: Naban plus a "whenever one or more creatures you control
enter" ability, when a non-Wizard's `EventETB` is announced before a Wizard's
in the same batch. The error only ever undercounts, so it is never stronger than
printed. Every doubler whose filter is the same for every member of a batch
(Isshin and Wulfgar for attacks, Teysa for "one or more creatures die",
Panharmonicon for an all-creature batch) is exact. The implementing PR adds a
test that pins this limitation, so fixing it later shows up as a deliberate test
change.

**Amendment (2026-09-17, #829): the check this decision keeps is gone; the
decision is not.** The follow-up named two paragraphs up has shipped. The
engine now HAS a batch identity on events — `Event.Batch`, advanced at one
boundary (a stack item beginning to resolve, or the turn cursor entering a new
step; see `server/internal/game/event_batch.go` and ADR 0049's #829
amendment) — and `dispatchTriggerLocked`'s in-flight scan is replaced by
`oncePerBatchAllowsLocked(ev.Batch, source, key)`. Two consequences for this
ADR, neither of which changes what it decides:

- The historical code samples above spell the guard `g.triggerInFlightLocked(...)`;
  `harvestMatchLocked` uses the batch guard instead, in exactly the same place. Decision 4 stands as written: the guard runs ONCE per
  match, before any instance is dispatched, and the extras are queued without
  consulting it.
- The declared limitation's premise ("the engine has no batch identity on
  events") is no longer true, so the implementing PR may be able to read the
  doubler count off the whole batch rather than off its first event. If it
  still takes the first-event reading, it should say so on its own terms rather
  than cite a missing identity. The implementation retains that reading: the
  count is fixed when the first matching event is harvested, before later
  members of the batch are emitted. A batch ID alone does not expose those
  future members.

### Decision 5 — An extra instance is an ordinary item with one attribution field

```go
// on StackItem
// DoubledBy names the CR 603.2d effect this instance exists because
// of: the doubler's instance ID and its name as it was when the
// ability triggered. Zero on the first instance and on every item
// that was not doubled.
DoubledBy     uuid.UUID
DoubledByName string
```

- **Not a copy.** `IsCopy` stays false. An extra instance is the ability
  triggering again (the rulings), so anything that asks "was this a copy"
  answers no, and the ability-copy seam (Strionic Resonator) stays separate.
- **`Label` and `Key` are identical to the first instance.** That keeps the
  three things that already key on them correct with no change:
  `triggerInFlightLocked`, `seatNeedsTriggerOrder` (identical instances don't
  prompt for order, as two Bident draws don't today), and
  `TurnTally.Triggered` (`turn_tally.go:349`), which counts every instance
  because the ability did trigger that many times.
- **The frames carry it.** `triggerResumeFrame` and `pickTargetFrame` gain a
  `doubledBy doublerRef`, and the item `Build` returns after the prompt is
  answered gets the field stamped on it, as `targetSpec` is stamped today.
- **Clone and snapshot.** `cloneStackItem` copies both fields.
  `stackItemSnapshot` gains `doubledBy` / `doubledByName` (omitempty), restore
  reads them, and the snapshot round-trip test gains a doubled item. There is
  no new `Game` state: the count is computed and never stored, and the harvest
  pass lives on the call stack. A file written before the fields existed
  decodes as "not doubled", which is correct. No schema bump.
- **Undo.** An extra instance is on `PendingTriggers` or `StackMeta` or in a
  prompt frame, and those are already cloned. Undo restores it the way it
  restores any trigger.
- **Wire (owner-decided, [question 1](#decided-2026-09-17)).** The field
  reaches the client as two additive fields, `doubled_by` / `doubled_by_name`,
  on `StackItemView` and on the `trigger_prompt` / `pick_target`
  `PendingChoiceView`. The stack overlay entry and the prompt show a tag, for
  example "Mulldrifter — draw two cards · additional (Panharmonicon)". There is
  **no log line**: the public log records changes to the game's outcome and
  turn structure, not per-object annotations, and it shows no triggers today.
  There is no reveal-strip cue either. The engine field also serves tests,
  which assert attribution, and the server log.

**Linked abilities.** "The exiled card" of a doubled linked ability means every
card any instance exiled. The catalog's shared record, `b27ExiledWith` (which
reads the event log by source; Angel of Serenity and Duplicant use it),
already returns all of them. Sub-PR 2 greps the catalog for card code that
stores a linked result in a single per-source slot, and each hit is fixed or
declared on its card.

### Decision 6 — Cause helpers make each card one line

`cards/effects/trigger_doubling.go`, a vocabulary file (ADR 0049 D1):

| helper | printed cause | catalog examples |
|---|---|---|
| `DoublesEntering(filter)` | "If a [filter] entering causes a triggered ability of a permanent you control to trigger" | Panharmonicon (artifact or creature), Yarok / Elesh Norn / Starfield Vocalist (permanent), Naban (Wizard you control), Ancient Greenwarden (land), Traveling Chocobo (land or Bird you control) |
| `DoublesLeaving(filter, diesOnly)` | "… dying causes …" / "… leaving the battlefield causes …" | Teysa Karlov, Drivnod (creature, dies only); Gandalf's second half |
| `DoublesAttacking(filter)` | "If a creature [you control] attacking causes …" | Isshin (any creature), Wulfgar (creature you control), Windcrag Siege's Mardu mode |
| `DoublesCasting(filter)` | "If you casting … causes …" | Veyran (instant or sorcery, the cast half) |
| `DoublesCombatDamageToPlayer(filter)` | "If a creature you control dealing combat damage to a player causes …" | Felix Five-Boots |
| `DoublesAbilitiesOf(filter, opts)` | "If a triggered ability of a [filter] you control triggers" | Katara (Ally), Annie Joins Up (legendary creature), Harmonic Prodigy (Shaman or another Wizard), Roaming Throne (another creature of the chosen type, `NamedTribe`), Cloud (Cloud or an Equipment attached to it, while equipped), Echoes of Eternity (colorless spell or another colorless permanent) |

Every helper:

- **checks the controller**: `q.SourceLKI.Controller == q.DoublerLKI.Controller`.
  The one exception is an opt-out for Cloud, whose text has no "you control";
- **refuses `FromSpell`** unless the option allows spells (Echoes of Eternity
  only);
- **combines with `AnyOf`**, for Gandalf's "entering or leaving".

**Every helper path ships with a real card** (owner policy, 2026-09-17). A
helper or option is built in the PR that ships the first card using it, never
ahead of one. In the first wave that is every row above except three pieces,
which wait for their card: `DoublesLeaving`'s "leaving" variant and `AnyOf`
(Gandalf the White), and `DoublesAbilitiesOf`'s spells option (Echoes of
Eternity, waiting on #666). Until then `FromSpell` is refused by every helper
without an option to turn it off.

The event cases are pinned as follows:

- **Entering**: `EventETB`, `EventZoneMove` into the battlefield, and
  `EventTokenCreated`. CR 701.7a defines creating a token as putting it onto
  the battlefield, and one ability watches one of these kinds, never two for
  the same entry.
- **Dying**: `EventLTB` or `EventZoneMove` from the battlefield to a graveyard,
  where the subject's LKI is a creature. `EventSacrifice` does not match (the
  Teysa ruling). A "leaves the battlefield" trigger on a creature that died
  does match, because it watches the same `EventLTB`.
- **Attacking**: `EventAttack` only. `EventTapCard` from attacking does not match
  (the Isshin ruling). Tokens created "tapped and attacking" were never
  declared as attackers and emit no `EventAttack`, which is correct.
- **Combat damage to a player**: a combat `EventDealDamage` whose `Target` is a
  seat and whose `Actor` is the doubler's controller. Life gained from
  lifelink is `EventChangeLife` and does not match (the Felix ruling).
- **Casting**: `EventCast` whose `Actor` is the doubler's controller and whose
  subject matches the filter.

### Decision 7 — Scope, stated

In scope: every triggered ability the harvester dispatches from an event (the
four harvest sites, including `FromStack`), plus evoke's sacrifice trigger.

Out of scope:

- **Trigger suppression**: Elesh Norn's third paragraph ("Permanents entering
  don't cause abilities of permanents your opponents control to trigger") and
  Torpor Orb. This is the "Ability-suppression static" row in
  `docs/engine-seams.md`. It would sit at the same point in `harvestMatchLocked`
  (a suppressor makes the count zero before the doublers are asked), so this
  design leaves room for it, but it does not build it.
- **Copying an ability item**: Strionic Resonator (the "Ability-copy" row).
- **The "or copying" half of Veyran**, until a spell-copy event exists.
- **Echoes of Eternity's "copy it" half**, which is #666 for a permanent spell.
- **Delayed and reflexive triggers** (CR 603.2d) and the manual
  `AnnounceTrigger` button (Decision 2).
- **Prompt batching for many identical optional instances.** Owner-decided
  ([question 3](#decided-2026-09-17)): each doubled optional instance gets its
  own yes/no prompt. A grouped "how many of these N?" prompt is built only if
  play shows the prompt count matters, and it would need its own design.

No bot legal-move change: extra instances produce more prompts of kinds the
enumerator and the heuristic already answer (`trigger_prompt`, `pick_target`,
`trigger_order`).

### Consequences

- **Doubled triggers are rules-correct for every catalog trigger at once**,
  including ward (a catalog `TriggeredAbility`, so Katara doubles a warded
  Ally's ward trigger and the caster pays twice), Saga chapters under a
  source-keyed doubler, and evoke's sacrifice.
- **More prompts.** Every optional or targeted instance asks separately. With
  two Panharmonicons and a "you may" watcher, five tokens entering are fifteen
  prompts. The owner accepted this for the first release (question 3); grouping
  waits for evidence from play.
- **The loop breaker trips sooner on big doubled turns.** ADR 0055 counts
  resolutions per `(source, label)` since the last decision, and threshold 25
  was "unreachable by accident". Nine creatures entering together under two
  doublers, with one mandatory "whenever a creature enters" watcher, is 27
  resolutions with no prompt answered. The notice only suspends autopass, and
  the first pass clears it. This is accepted and recorded here, and the threshold
  is not changed for it.
- **Harvest cost**: at most one extra battlefield walk per event that matched
  a trigger (lazy, memoised per event). `BenchmarkHarvestETBEvent_80perms`
  (`cards/effects/bench_test.go:84`) is re-run in sub-PR 1 and the numbers go
  in the PR description.
- **`dispatchTriggerLocked` keeps its name and meaning** for the reflexive
  path. The harvest callers move to `harvestMatchLocked`.
- **Cloud, Midgar Mercenary loses its caveat** in sub-PR 2.
- **`docs/engine-seams.md`**: the "Trigger doubling" row moves to Closed when
  sub-PR 2 lands (the seam and its first real cards reach develop together). The cards still waiting on a second seam (Elesh Norn's
  suppression, Echoes' copy, Gandalf's flash permission, Ancient Greenwarden,
  Traveling Chocobo's #765) move to that other seam's row.

### Alternatives considered

- **Count inside `dispatchTriggerLocked`** (the issue's suggestion). Since
  #636 this would double reflexive triggers, which CR 603.2d excludes, and it
  would need a "don't double" flag that every future dispatch caller would have
  to remember. Rejected.
- **Declared causes (an enum `Entering | Dying | Attacking | …`) instead of a
  predicate.** It doesn't cover Gandalf, Cloud or Roaming Throne without a
  second escape hatch, and the helpers give the one-line cards the same
  brevity. Rejected.
- **A `Multiplier` field on the item** (one item, resolved N times). This
  breaks every ruling about separate choices: a separate target, a separate
  "you may", and separate responses (a Stifle removes one instance, not all
  of them). Rejected.
- **Cloning the built item N times after `Build`.** Build runs once, so
  per-instance targets and optional answers are impossible, and an item whose
  `Build` depends on announce-time state would be shared. Rejected in favour
  of N full dispatches.
- **Bypassing `OncePerBatch` by giving extras a different `Key`.** The next
  event of the batch would no longer see the extras as in flight, the ordering
  prompt would treat identical instances as different, and `TurnTally` would
  split one ability into two keys. Rejected.
- **Doublers as `StaticAbility` in the layer system.** Nothing is applied in a
  layer, and the harvester would have to read layer output that has no reason
  to exist. Rejected.
- **An eager per-game doubler index** kept up to date on every zone change.
  It is faster only for events that match a trigger, and it is a second source
  of truth for "what is on the battlefield" that undo and snapshot would have
  to carry. The lazy per-event scan is enough. Rejected for now.

### PR split

**Sub-PR 1 — engine, no cards.**
- `game/trigger_doubling.go`: `TriggerDoubler`, `TriggerDoublingQuery`,
  `harvestPass`, `triggerDoublersLocked`, `harvestMatchLocked`,
  `dispatchTriggerInstanceLocked`.
- `CardDef.TriggerDoublers`, `CatalogTriggerDoublers`, `Spec.TriggerDoublers`,
  `buildDef`.
- The four harvest sites move to `harvestMatchLocked`. `OnEvent` builds the
  pass and captures the subject before `harvestLTB`'s delete.
- Evoke's sacrifice trigger goes through the count.
- `StackItem.DoubledBy` / `DoubledByName`, the frames, `cloneStackItem`,
  `stackItemSnapshot`.
- Engine tests 1–14 below, with doublers stubbed through `CatalogTriggerDoublers`.
- The benchmark re-run.
- **Merges only with sub-PR 2.** Sub-PR 2 is opened against this PR's branch,
  and the two reach develop together, so no develop build carries the seam
  without a real card using it (owner policy, 2026-09-17).
- Checks: `go test ./internal/game/... ./internal/ws/... ./internal/aiseat/... ./internal/legal/...`,
  then `go test ./...` and `make lint`.

**Sub-PR 2 — vocabulary and reference cards.**
- `cards/effects/trigger_doubling.go` (Decision 6).
- Panharmonicon, Teysa Karlov and Isshin, Two Heavens as One, each with the
  rulings above as card tests. Cloud's caveat removed. Panharmonicon's tests
  include an evoked Mulldrifter, so the evoke-sacrifice path ships with a real
  card.
- The Saga chapter I reading checked (Decision 2) and the linked-state grep
  (Decision 5).
- Census regenerated (`go test ./internal/cards/coverage -update`), and the
  clone-baseline gate passes.
- The engine-seams row moves to Closed.

**Sub-PR 3 — wire and client** (owner question 1, option (a)).
- `StackItemView.doubled_by` / `doubled_by_name`, and the same on the
  `trigger_prompt` / `pick_target` `PendingChoiceView`. Update
  `docs/protocol.md` and `client/src/lib/protocol.ts`.
- The stack overlay and `ChoicePromptModal` show the tag
  "· additional (Panharmonicon)" after the item's label. No log kind and no
  reveal-strip cue.

**Card PRs** — the rest of the first wave (owner question 2, option (b)):
Katara, Naban, Yarok, Annie Joins Up, Starfield Vocalist, Harmonic Prodigy,
Roaming Throne, Felix Five-Boots and Wulfgar of Icewind Dale, plus Elesh Norn,
Mother of Machines and Veyran, Voice of Duality with declared caveats (see
[Cards](#cards)). Each card follows AGENTS.md: completeness declared, caveats
weaker than printed and never stronger.

### Test plan

Engine (`internal/game`, doublers stubbed):

1. **One doubler, mandatory trigger**: two items on `PendingTriggers`, same
   `Label`, the second with `DoubledBy` set, and two `EventTrigger`.
2. **Stacking**: two doublers give three instances, three give four.
3. **The query carries the right controllers**: `SourceLKI.Controller` is the
   player who controlled the source when it triggered, including a stolen
   creature that dies (read off its LKI), and `DoublerLKI.Controller` is the
   doubler's. The helpers' "you control" check is tested on the cards
   (test 15).
4. **Optional instances**: two `trigger_prompt`s. Declining one leaves the
   other, and each "yes" builds its own item.
5. **Targeted instances**: two `pick_target`s with independent picks. With an
   empty legal set, both are dropped with no prompt (CR 603.3d).
6. **`OncePerBatch`**: three `EventAttack` in one batch under one attack
   doubler gives exactly two instances. A second batch after both resolve
   triggers again.
7. **`OncePerBatch` limitation pinned**: a non-matching first event followed
   by a matching one gives one instance (Decision 4).
8. **Doubler dying alone**: a stubbed "creature dying" doubler on a creature
   destroyed by `DestroyPermanentForEffect`, with a dies-watcher on the
   battlefield, gives two watcher instances.
9. **Doubler in a wipe**: doubler, watcher and a third creature all destroyed by
   `DestroyPermanentsForEffect` give two instances per death for the watcher,
   including the death announced after the doubler's own.
10. **Legend rule**: a second copy of the doubler enters, one goes to the
    graveyard, and a dies-watcher of the dying copy triggers three times.
11. **Doubler entering in a batch**: `putOntoBattlefieldFromZoneLocked` with
    the doubler and two creatures, and a "whenever a creature enters" watcher,
    doubles all three announcements.
12. **Ability removal**: a doubler with `AbilitiesRemoved` adds nothing, both
    live and in LKI.
13. **Exclusions**: a reflexive trigger from a doubled source's resolution, a
    delayed trigger scheduled by a doubled source, a warp exile, and a manual
    `AnnounceTrigger` each queue exactly one item. Evoke's sacrifice under an
    entry doubler queues two.
14. **Clone and snapshot**: a doubled item on `PendingTriggers`, one on
    `StackMeta`, and one inside a `pick_target` frame survive
    `Clone`/`RestoreFrom` with `DoubledBy` intact. The snapshot round trip
    keeps the two fields, and a snapshot without them decodes as not doubled.

Cards (`internal/cards/effects`):

15. **Panharmonicon**: an ETB doubled; its own entry doubles an "artifact
    enters" watcher; a land entering is not doubled; a creature entering under
    an opponent's control doubles my watcher; an opponent's Panharmonicon
    doesn't double my watcher; "enters with a counter" is not doubled.
16. **Teysa Karlov**: a dies trigger doubled; "whenever you sacrifice" not
    doubled; "leaves the battlefield" of a dying creature doubled; an artifact
    creature dying doubles "whenever an artifact is put into a graveyard from
    the battlefield"; Teysa dying herself doubles Blood Artist.
17. **Isshin**: "whenever this attacks" doubled, and "becomes tapped" from
    attacking not doubled.
18. **Cloud, Midgar Mercenary**: an attached Equipment's combat-damage trigger
    doubled while equipped, and not doubled once the Equipment is moved.
19. **Elesh Norn, Mother of Machines**: an entry doubled for her controller's
    watcher, and an opponent's entry watcher still triggers (the declared
    caveat, pinned so the suppression seam changes it deliberately).
20. **Veyran, Voice of Duality**: a magecraft trigger from casting an instant
    doubled; the "copy" half is the declared caveat.
21. **Catalog soak** (#601) with the first-wave cards added: no stalls on the
    extra prompts.
22. **Clone-baseline gate**: no new duplicate bodies (the helpers exist so
    that holds).

Client (sub-PR 3): the overlay tag and the prompt tag are checked by hand
until #689, and any pure helper (the tag text) is unit-tested with vitest.

### Cards

Oracle text checked against the Scryfall dump on 2026-09-17. "Doubler only"
means that on a read of the full oracle text, every other clause already has an
engine seam.

**Doubler only, or doubler plus clauses that already exist:**

| card | the doubling text | other clauses |
|---|---|---|
| Panharmonicon | "If an artifact or creature entering causes a triggered ability of a permanent you control to trigger, that ability triggers an additional time." | — |
| Teysa Karlov | "If a creature dying causes a triggered ability of a permanent you control to trigger, …" | "Creature tokens you control have vigilance and lifelink." |
| Isshin, Two Heavens as One | "If a creature attacking causes a triggered ability of a permanent you control to trigger, …" | — |
| Katara, the Fearless | "If a triggered ability of an Ally you control triggers, …" | — |
| Naban, Dean of Iteration | "If a Wizard you control entering causes a triggered ability of a permanent you control to trigger, …" | — |
| Yarok, the Desecrated | "If a permanent entering causes a triggered ability of a permanent you control to trigger, …" | deathtouch, lifelink |
| Annie Joins Up | "If a triggered ability of a legendary creature you control triggers, …" | ETB: 5 damage to target creature or planeswalker an opponent controls |
| Starfield Vocalist | "If a permanent entering the battlefield causes a triggered ability of a permanent you control to trigger, …" | warp {1}{U} |
| Harmonic Prodigy | "If a triggered ability of a Shaman or another Wizard you control triggers, …" | prowess, written as a cast trigger (no `prowess` helper exists yet) |
| Roaming Throne | "If a triggered ability of another creature you control of the chosen type triggers, it triggers an additional time." | ward {2}, "as this creature enters, choose a creature type", "is the chosen type in addition" |
| Felix Five-Boots | "If a creature you control dealing combat damage to a player causes a triggered ability of a permanent you control to trigger, …" | menace, ward {2} |
| Wulfgar of Icewind Dale | "If a creature you control attacking causes a triggered ability of a permanent you control to trigger, …" | melee, written from `EventAttack` (the issue's borderline card) |

**Doubler plus a clause another seam owns:**

| card | the other clause | waits on |
|---|---|---|
| Elesh Norn, Mother of Machines | "Permanents entering don't cause abilities of permanents your opponents control to trigger." | ability-suppression static (no issue yet). **Ships in the first wave** with the suppression declared as a caveat (owner question 2) |
| Veyran, Voice of Duality | "cast **or copy**", both halves | a spell-copy event. **Ships in the first wave** with the copy half declared as a caveat (owner question 2) |
| Echoes of Eternity | "Whenever you cast a colorless spell, copy it." | #666 |
| Gandalf the White | "You may cast legendary spells and artifact spells as though they had flash." | the per-player flash row |
| Ancient Greenwarden | "You may play lands from your graveyard." | play from graveyard |
| Traveling Chocobo | "You may play lands and cast Bird spells from the top of your library." | #765 |
| Windcrag Siege | "As this enchantment enters, choose Mardu or Jeskai." | shipped: the as-enters choice landed in #1646 (ADR 0071's 2026-09-27 amendment), and the doubler itself is gated by `TriggerDoubler.ActiveWhen` (#1647) since a `TriggerDoubler` is not an ability-list entry the ordinary designation gate can reach |

**Noticed while checking, not in the issue's list:** Drivnod, Carnage Dominus
has Teysa's exact text. Its other ability ("{B/P}{B/P}, Exile three creature
cards from your graveyard: Put an indestructible counter on Drivnod.") is not
checked here, and the card goes to whichever batch issue owns it.

### Decided (2026-09-17)

Answered by the owner on 2026-09-17. The options are kept, the chosen one is
marked **(chosen)**, and the recommendation text is kept for the record.

1. **How does a player see that a trigger is an extra instance?** Today the
   public log doesn't show triggers at all (`protocol/log.go` projects no
   `EventTrigger`). Players see a trigger as its stack-overlay entry and, when
   it asks something, its prompt.
   - (a) **(chosen)** A tag on the stack-overlay entry and on its prompt, for example
     "Mulldrifter — draw two cards · additional (Panharmonicon)". This needs
     two additive wire fields and no log kind.
   - (b) (a) plus a public log line per extra instance.
   - (c) Nothing: the instances look identical.

   **Recommendation: (a).** A player's question is "why is this on the stack
   twice?" and they ask it while looking at the stack or the prompt, so the
   answer belongs there. A log line for extra instances only, in a log that
   shows no triggers at all, would stand out for the wrong reason. (c) makes
   Panharmonicon look like a bug.

   **Decision: (a).** No log line, under the cross-ADR log rule (the log
   records changes to the game's outcome and turn structure, not per-object
   annotations), and no reveal-strip cue. Applied in Decision 5 and sub-PR 3.

2. **Which cards ship in the first wave?**
   - (a) The twelve "doubler only" cards above, plus Cloud's caveat removal.
   - (b) **(chosen)** (a) plus Elesh Norn, Mother of Machines and Veyran, Voice of Duality,
     each with a declared caveat for the missing half. Both caveats are weaker
     than printed.
   - (c) The seam plus the three reference cards (Panharmonicon, Teysa,
     Isshin) and Cloud, leaving the rest to the batch issues.

   **Recommendation: (b).** Both omissions only weaken their controller, which
   AGENTS.md allows once declared, and Cloud already set that precedent. Elesh
   Norn's doubling half is still a strong commander on its own. The cost is
   that a player who picks Norn for the hoser half doesn't get it until the
   suppression seam exists, and the caveat has to say so plainly.

   **Decision: (b).** Elesh Norn and Veyran ship with their caveats declared
   (tests 19 and 20 pin them). Under the owner's cross-cutting policy every
   new seam path ships with at least one real card, so sub-PRs 1 and 2 reach
   develop together and helpers without a first-wave card wait for it
   (Decision 6).

3. **Many identical optional instances: one prompt each, or grouped?** Two
   Panharmonicons and a "you may" watcher turn five tokens entering into
   fifteen yes/no prompts.
   - (a) **(chosen)** One prompt per instance, as the rules describe. This ships with
     sub-PR 1 and needs no new prompt kind.
   - (b) Group untargeted identical optional instances (same source, same
     label, same event) into one "how many of these N?" prompt. This is a new
     prompt shape with enumerator and bot work.

   **Recommendation: (a) now, and (b) only if play shows the spam matters.**
   Tokens entering already give one prompt per token today, so doubling
   multiplies an existing cost without creating a new one. (b) is a real
   feature with its own ADR-sized questions (what happens when the instances
   differ in `NoLegalTarget`, and how bots answer a count).

   **Decision: (a).** One yes/no prompt per doubled optional instance.
   Grouping is considered only if play demands it.

### Implementation checkpoint (2026-09-17)

The #752 implementation combines the engine, reference-card, and wire/client
stages so the mechanic ships with Panharmonicon, Teysa Karlov, Isshin and
Cloud's previously missing ability. The remaining card wave stays on #752.

Review also found that characteristics alone did not preserve a copied
permanent's catalog identity or an Equipment's attachment through a zone
change. The leave snapshot now carries a small companion record containing
the oracle ID, active face and attachment. Harvesting reads that record before
discarding it alongside the existing LKI; clone and snapshot round trips carry
it too. This keeps copied doublers and attached Equipment triggers correct
when they leave individually, as well as in a simultaneous batch.

The Saga reading was checked against the pinned [August 2026 rules
text](https://media.wizards.com/2026/downloads/MagicCompRules%2020260819.txt),
714.2b and 714.3a, and Wizards' [Saga
explanation](https://magic.wizards.com/en/news/feature/dominaria-mechanics-2018-03-21).
Chapter abilities trigger from lore counters; the entry counter is a
replacement effect. Therefore entry doublers do not double the chapter just
because its Saga entered. A regression test uses an artifact Saga so its
permanent type would otherwise satisfy Panharmonicon's filter.

The linked-state audit searched the catalog's exile/imprint helpers and
stored card IDs. `b27ExiledWith` keeps all matching exiles across resolutions;
Angel of Serenity's linked return already consumes that whole list. Duplicant
intentionally selects the last creature because its Oracle text says so.
Delayed-return payloads carry their own slices; none of these paths overwrites
a single per-source linked-card slot. The doubled Angel regression independently
targets two creatures and requires both to return.

### Note (2026-09-22, #1184): a trigger can watch an ACTIVATION now

`triggerHarvester.OnEvent` returns immediately on `EventTrigger`, and
that early return is still right: `EventTrigger` is the "an item
reached `PendingTriggers`" breadcrumb, a trigger that fires further
triggers does so at RESOLUTION, and re-entering the harvest at
announce would spam. The cost of it was that nothing could watch an
activation at all, because `ActivateCatalogAbility` announced with
that kind and no other — and with no ability identity on the event
either.

`EventActivateAbility` (`game/events.go`) is the announcement said in
a kind the harvest walks like any other. It carries the ability's
`Label` — the same string the activation record is keyed by — and an
`Exhaust` bit, both stamped at the announce because by the time a
watcher runs the source may be gone (a `SacrificeSelf` cost) and the
ability list may have been renumbered.
`EventManaAbilityActivated` carries the same two stamps, so a watcher
that means "any activated ability" (CR 605.1a) watches both kinds:
`effects.WheneverYouActivateAnExhaustAbility` does exactly that.

Nothing else about the harvest changes. The trigger goes on the stack
ABOVE the ability that made it and resolves first (CR 603.3b), the
zone wrappers work as they do for any other event — Afterburner
Expert's is `InGraveyard` — and the public log stays silent on the new
kind for the reason it is silent on `EventTrigger`: the LogResolve of
the ability it becomes already says it.

See [ADR 0020](0020-activated-abilities.md)'s note of the same date
for the other two seams the same issue opened, and
[docs/engine-seams.md](../engine-seams.md) for the "whenever an
opponent activates an ability" row that closes on this event next.

### Note (2026-09-22, #1210): the opponent-activation watch, on that same event

The note above ends by pointing at the `docs/engine-seams.md` row that
"closes on this event next". This is that row, closed, and it needed
one constructor and no engine change at all — which was the claim
#1184 made when it built the event wider than its two cards.

`effects.WheneverAnOpponentActivates(label, of, includeMana, build)`
(`cards/effects/triggers_common.go`) is the one declaration shape:

- **Whose activation.** `ByAnOpponent` on `Event.Actor`, the same
  predicate "whenever an opponent draws a card" uses. The ACTOR and
  not the source's controller, because that is what the cards print
  ("whenever an opponent activates an ability") and because the two
  differ exactly where it matters — an ability activated from a
  permanent somebody else controls.
- **Which abilities.** `includeMana` picks the watched kinds:
  `EventActivateAbility` alone, or both it and
  `EventManaAbilityActivated`. "…if it isn't a mana ability" is
  therefore not a predicate a card writes and can forget — it is the
  absence of a kind from `Watches`, decided once, at the only place
  that knows (CR 605.1a: a mana ability never reaches the stack and
  has its own event kind precisely so a watcher can tell).
- **Of what.** `of CardPredicate` runs against the ability's SOURCE
  object, looked up live on the battlefield — "an ability of an
  artifact, creature, or land **on the battlefield**" (Harsh Mentor),
  "of a creature or land" (Runic Armasaur). A nil predicate is "any
  source", which is the plain "whenever an opponent activates an
  ability" clause.
  **Corrected 2026-12-23 (#7665):** the event comes after the costs, so
  a live lookup missed a fetchland, a Bauble or a Treasure that paid for
  its own ability. The source is now read as it last existed when its
  cost took it away, an ability activated from another zone matches
  nothing (`Event.ActivatedFrom`, now on both activation kinds), and `of`
  is an `ActivationSourceClause` over the controller and card types.
- **"That player."** `build func(activator uuid.UUID) Effect` is
  handed `Event.Actor`, captured in the `Build` closure the way Ob
  Nixilis, the Hate-Twisted captures a drawer. It does NOT target:
  Harsh Mentor's 2 damage goes to the activator with no target
  chosen, so hexproof and "can't be the target of" do nothing about
  it, and CR 608.2b re-checks nothing at resolution.

`Optional(…)` composes as it does with every other trigger, which is
the whole of Runic Armasaur's "you may draw a card".

One engine line did change, and a back-out is what found it:
`EventManaAbilityActivated` set `Source` but not `CardID`, so a
source predicate looking the ability's object up by `CardID` matched
nothing on the mana path — a silent miss, not an error. Both emit
sites (the hand click and the auto-tapper's executor, CR 605.3) now
carry the same stamps `EventActivateAbility` always has, which is
what #1184 intended when it said a watcher can read the same fields
off either kind.

**Cards:** Harsh Mentor and Runic Armasaur, both `full`.

What stayed open on this family, and was a different row: a watch on
an ability's activation whose TARGET clause reads the triggering event
(`docs/engine-seams.md`, "Trigger/target clause reading the triggering
event's data"). A `Build` closure can capture an event field and hand
it to a non-targeted effect — that is what this note's `build`
argument is — but `TriggeredAbility.Targets` is a static `TargetSpec`
evaluated by the harvester and cannot see the event at all. **Closed
the same day by #1223** — see the amendment below, whose
`TriggeredAbility.TargetsFrom` is exactly that clause.

## Amendment 2026-09-22 — the triggering event is DATA on the item (CR 603.2, CR 603.10) · Accepted · S45

Issue [#1223](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1223).
Decision 2 above says `Build` builds and does not resolve. It is
silent on what happens to the EVENT, and the answer the catalog
settled on by default was "capture it in the `Effect` closure". That
works for exactly one reader and fails for three.

### What was actually missing

`TriggeredAbility` is handed the event twice — `AppliesTo(ev, …)` and
`Build(ev, …)` — and both hands go away immediately. `AppliesTo`
returns a bool; `Build` returns a `*StackItem`, and the only way past
it is a closure. A closure reaches resolution and reaches nothing
else:

- **The target clause.** A trigger's targets are chosen as it is put
  on the stack (CR 603.3d), by the harvester, from
  `TriggeredAbility.Targets` — STATIC catalog data declared before the
  game started. Scrap Trawler's "target artifact card in your
  graveyard with lesser mana value" could not be stated at all,
  because "lesser" is lesser than the mana value of the artifact that
  just died and no closure runs between the event and the clause.
- **The copy.** CR 707.10 copies a triggered ability together with the
  choices made when it triggered, and the Strionic Resonator rulings
  are explicit that the copy remembers the same event. A closure
  reached a copy only by accident of sharing a func pointer, and
  nothing said so.
- **The snapshot.** A func has no wire form, so a game paused on an
  unanswered CR 603.3d prompt could not be a restore point for any
  trigger whose effect needed its event.

The catalog's other way of reaching a past event — walking `g.Events`
backwards for the last one of a kind — is not a fourth answer either.
A sweep of all 29 log-walking helpers in `cards/effects` found NONE
re-deriving its own triggering event: every one of them is reading
game HISTORY (a per-turn tally, a counter total before the change, the
nearest resolution's actor) that the triggering event could never
answer. That is a good thing and this field is what keeps it true —
such a scan finds the wrong event the moment two of a kind land in one
batch (two creatures dying to one wrath), and nothing at all a
priority round later.

### Decision 8. One typed value, `StackItem.Trigger`

```go
type TriggerContext struct {
        Event  Event           // the triggering event, verbatim
        Object *ObjectSnapshot // CR 603.10 LKI about Event.CardID
}
```

`Event` whole, rather than a hand-picked subset, for two reasons: the
alternative is a new field for every clause that wants one more fact,
and `Event` is already the flat, closure-free, JSON-tagged shape the
log is built out of. `Amount` is the damage dealt or the life gained
or the counters placed; `StackItemID` is the ability that was
activated; `OldZone` / `NewZone` say where an object went.

Read by the effect as `effects.Context.Trigger()` and by the clause as
`TriggeredAbility.TargetsFrom`. The zero value — `Fired()` false — is
the honest answer for every cast spell, every activated ability and
every item restored from a snapshot written before the field existed.

It is **plain data**, which is the whole decision: it survives a copy
(copying it is copying a struct), it survives a snapshot (so a paused
trigger prompt is still a restore point, `carried` in
`snapshot_drift_test.go`), and it survives the log being walked past.

### Decision 9. `ObjectSnapshot` is a flat value, and it is NOT a `Card`

Half of what a trigger wants to know is about an object that has gone:
the creature that died, the artifact put into a graveyard. CR 603.10
judges such an ability on what the object looked like immediately
before the event, and the engine already keeps that reading in
`Game.lastKnownBattlefield` — written by every battlefield exit,
DELETED as `harvestLTB` ends. `objectSnapshotLocked` reads it while it
is still there and copies by value.

Not a `*Card`: a pointer into a zone slice is already invalid when an
LTB trigger is built. Not a `Card`: it carries `effective`,
`PrintedSelf` and the rest of the layer bookkeeping, none of which
means anything once the object is gone and all of which would have to
be snapshotted to keep the item restorable.

The two halves come from different places on purpose. Types, colours
and name are CHARACTERISTICS and come off the CR 603.10 snapshot; the
oracle id, the owner and the mana value are facts about the CARD and
come off the card, because a permanent's mana value is computed from
its printed cost (CR 202.3b) and `Characteristic` carries none.

**Power and toughness are deliberately absent.** "A creature with
power equal to the power of the creature that died" is a real printed
clause and is not answerable yet: `lastKnownBattlefield` holds a
`Characteristic`, the engine applies +1/+1 and -1/-1 counters OUTSIDE
it (`Card.PowerForComparison`), and `MoveCard` clears a permanent's
counters on the way off the battlefield — so by the time a
dies-trigger is harvested the number is gone from both places. A
`Power` field would silently read 2 for the 3/3 a counter made, which
is the one case such a clause is written about. It waits for a second
LKI store, and ADR 0072 §2 already records what a second store costs.

### Decision 10. The clause is a function of the event: `TargetsFrom`

```go
TargetsFrom func(tc TriggerContext, source *Card, g *Game) *TargetSpec
```

Non-nil wins over `Targets`, which such a card leaves nil. A FUNCTION
returning a whole spec rather than a predicate that receives the
context, because the event changes a clause's COUNT and LABEL as
readily as its predicate — "up to X target creatures", where X is the
damage dealt — and only a spec can say all three.

It is called at every point the dispatch needs the clause (the CR
603.3d fillability check, the target walk, the spec stamped on the
item for the CR 608.2b re-check) rather than cached in a frame, and
the contract is that every call must agree: the answer is a function
of the trigger context, which is carried and therefore stable, and of
the board, which is not and must not be — a clause re-read after an
optional prompt should see the board as it is, exactly as
`refreshTargetChoicesLocked` re-reads a frozen legal set for the same
reason.

### Decision 11. The stamp is the dispatch's, not the card's

`Build` is catalog code, ~2,200 declarations of it, and every one
would have had to remember. The two sites that call `Build`
(`buildOrPickTriggerLocked` and `finishPickTargetLocked`) call
`stampTriggerContext` immediately afterwards instead, so a card gets
the event on its item whether or not its author thought about it.

The context is built ONCE, in `dispatchTriggerInstanceLocked`, and
carried from there through every prompt frame (`triggerResumeFrame`,
`modePickFrame`, `pickTargetFrame` all hold `tc TriggerContext` where
they used to hold `ev Event`). That is not tidiness: the CR 603.10
snapshot is deleted from `lastKnownBattlefield` as the harvest ends,
which is before any prompt can be answered, so a context rebuilt later
would be missing exactly the half a dies-trigger needs.

**A CR 603.12 reflexive trigger is stamped with nothing.**
`QueueReflexiveTriggerForEffect` hands the dispatch a synthetic
`EventResolve` describing the resolution that created the trigger,
precisely because there was no triggering event; stamping it would
tell a card its trigger fired off a resolution and hand it a snapshot
of the parent's source, and both would be lies. The test is an ability
that WATCHES NOTHING — `len(t.Watches) == 0` — which is a fact rather
than a flag, since the harvester refuses to fire an ability that
declares no `Watches`.

### Cards

Scrap Trawler ships `full` (the clause is cut to the mana value of the
artifact that died, so a chain resolves in descending order as it does
in paper). Cloudstone Curio ships `caveats` — "shares a permanent type
with it" is built from the event, and the caveat is the Whitemane Lion
posture, that the permanent to return is picked as the trigger goes on
the stack rather than at resolution.

### Still not covered

Power and toughness on the object snapshot (above). Three helpers sit
next to this and are NOT replaced by it, each for a stated reason:
`b16EnteredFromStack` wants the ETB's ORIGIN ZONE, which
`EventETB` does not carry; `b30CastFromHand` wants a different,
earlier `EventCast`; and `random_effects.WheneverYouRollDice` wants
the whole die BATCH, of which the triggering event is one member.

## Amendment 2026-09-24 — resolution-time LKI for a permanent that has left (CR 608.2h) · Accepted · S38

Issue [#1379](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1379).
This ADR owns the engine's CR 603.10 last-known-information store
(`Game.lastKnownBattlefield`, written by `snapshotLKILocked` at every
battlefield exit and read by the harvester), so the resolution-time
sibling lands here rather than under a new number.

### What was missing

CR 603.10 looks back in time when a trigger is HARVESTED. CR 608.2h
is a different rule, applied when an ability RESOLVES: "where X is
that creature's power" is read then, and if the creature has left
the battlefield by that point, the ability uses the creature's
last-known information. The engine had nothing to answer that with.

- `lastKnownBattlefield` is deleted by `harvestLTB` as soon as the
  exit's dispatch ends, a priority round before anything resolves.
- `lastKnownCounters` (#1218) has the same lifetime and holds
  counters only.
- `LookupCardForEffect` finds the card in its new zone, with printed
  power, no counters and no continuous effects.

So every card that read a permanent at resolution chose one of two
wrong answers when the permanent had gone. Cream of the Crop fell back
to the power the creature had when the ability TRIGGERED, which misses
a pump in response. Tribute to the World Tree, Warstorm Surge and
Murderous Redcap did nothing. Claustrophobia could not find the
creature it had enchanted. Each shipped a caveat that said so.

Decision 9 above left "power and toughness on the object snapshot"
open for the same reason: the number was gone from both stores before
a trigger was even built.

### Decision 12. A second LKI store, per departed OBJECT, for the rest of the turn

```go
lastKnownPermanents map[uuid.UUID][]PermanentInfo // game.go

type PermanentInfo struct {
        Epoch          int            // Card.ObjectEpoch while on the battlefield
        Left           bool           // true on a record; false on a live read
        Controller     uuid.UUID
        Characteristic Characteristic // Effective(), as the CR 603.10 snapshot
        Power, Toughness int          // counters included, not clamped
        Counters       map[string]int
        AttachedTo     TargetRef
}
```

Written by `rememberDepartingPermanentLocked` from
`battlefieldExitLocked`, in the same beat, from the same live card and
the same layer cache as the CR 603.10 snapshot. There is no recompute,
for the reason the paid-tap freeze (#759) gives: in a board wipe the
permanents leave one at a time, and a recompute part-way through would
read a creature after its lord had already gone.

**Keyed by object, not by card.** The map key is the instance ID,
which survives a zone change. The value is a list, one entry per
battlefield object that card has been this turn, told apart by
`Card.ObjectEpoch` (CR 400.7). A creature bounced and replayed twice
in response to a trigger is two departed objects, and the trigger
names only the first.

**Power and toughness include counters.** `Characteristic` excludes
them by design, and `MoveCard` zeroes `Card.Counters` a line after the
snapshot. So the record takes `PowerForComparison()` and
`CurrentToughness()` while the counters are still there. This is the
number Decision 9 could not supply.

**Lifetime: the turn.** Cleared at the turn boundary alongside
`lastKnownStack` (#1255), for the argument that record makes. Whatever
refers to a departed permanent is a stack object or a pending trigger,
and the stack is empty before a turn can end. The size is bounded by
the turn's battlefield exits. A card leaving the GAME (CR 800.4a)
drops its records in `forgetObjectLocked`, with the other per-object
maps.

**Carried everywhere.** Clone and RestoreFrom copy it, so an undo
across the removal spell rewinds it. The persisted snapshot carries it
too (`GameSnapshot.LastKnownPermanents`, `carried` in
`snapshot_drift_test.go`). This is unlike `lastKnownStack`, whose only
readers are closures: the object ref below is plain data on the item,
so a data-driven reader can use the record after a restore.

### Decision 13. One read, live-or-last-known: `PermanentForEffect(ObjectRef)`

```go
type ObjectRef struct{ ID uuid.UUID; Epoch int }

func (g *Game) PermanentForEffect(ref ObjectRef) (PermanentInfo, bool)
func (g *Game) PermanentRefForEffect(cardID uuid.UUID) (ObjectRef, bool)
```

The read returns the LIVE permanent (after a layer recompute) while
the named object is still on the battlefield, so a Giant Growth in
response counts. Once the object has left, it returns the record. A
live card with a different epoch is a new object, and the read never
answers with it: the record is the answer.

The ref comes from the trigger context. `ObjectSnapshot` (Decision 9)
gains `Epoch`, the epoch of the object the event was about. For an
exit, that is the epoch the object had ON THE BATTLEFIELD, taken from
the record. It is not the epoch its card has now in the graveyard.
`ObjectSnapshot.Ref()` hands it to the read. On the card side,
`effects.Context.TriggeringPermanent()` is the one-line spelling, and
the proof cards use nothing else. An effect that is not a trigger takes
`PermanentRefForEffect` when it is built.

**Read, never written to.** Last-known information answers questions
about an object. It cannot receive counters, be tapped or be moved.
Tribute to the World Tree's "otherwise put two +1/+1 counters on it"
checks `Left` and does nothing for a creature that has gone. That
includes the case where the card is back on the battlefield as a new
object.

### Cards

Cream of the Crop, Tribute to the World Tree and Claustrophobia ship
`full`. Warstorm Surge and Murderous Redcap keep a narrower caveat.
A creature that has left now deals damage equal to its last-known
power. It deals that damage as a plain source, because the damage
tail reads lifelink and deathtouch off the battlefield only.

### Still not covered

- ~~**Damage-source keywords from a departed source.**~~ **Closed by
  [#1396](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1396)**
  (see the 2026-09-24 note below and
  [ADR 0056's 2026-09-24 amendment](0056-infect-wither-toxic.md)).
- **An exit that bypasses `battlefieldExitLocked`.** A player leaving
  the game takes their permanents with them (CR 800.4a), and those
  permanents get no record. The read answers false, and each card
  chooses the weaker answer.
- **`ObjectSnapshot` still has no power field.** A clause judged at
  HARVEST ("a creature with power equal to the power of the creature
  that died") can now read `PermanentForEffect(snapshot.Ref())` while
  it builds. No card needs it yet.

### Note 2026-09-24 — the record's first engine reader (#1396)

The non-combat damage tail now reads Decision 12's record when the
damage source has left the battlefield: `deathtouch` from the recorded
abilities and `lifelinkTo` from the recorded controller. The decision
belongs to [ADR 0056](0056-infect-wither-toxic.md) (its Decision 2 step
4), so the amendment lives there as Decisions 9-11. Two things it
changed here:

- **`PermanentInfo` gains `Tapped`** (ADR 0056 Decision 11). A status,
  not a characteristic, and last-known information all the same: Mana
  Vault's "if this artifact is tapped" is re-checked at resolution.
  It is written with the rest of the record, from the live card, before
  `MoveCard` clears the flag.
- **An object ref can now name a damage source.**
  `Game.DealDamageFromObjectForEffect(ObjectRef, target, amount)` and
  `effects.DealDamage{SourceObject: &ref}` read the named object's
  record, never a new object the card has become (Decision 13's rule,
  applied to the damage source). A bare instance ID reads the last
  object the card was, and only while the card has not moved since it
  left (ADR 0056 Decision 10).

## Amendment 2026-09-24 — every ability item names its source OBJECT (CR 400.7) · Accepted · S38

Issue [#1418](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1418),
found while building #1396. This ADR owns the trigger dispatch and the
two object reads Decisions 12–13 added, so the fix lands here.

### What was missing

A triggered stack item carried its source's instance ID
(`StackItem.SourceCardID`) and nothing that said which OBJECT that card
was. `StackItem.SourceEpoch` existed (#812) but only the two activation
announce paths stamped it, and `AbilitySourceGoneForEffect` asked it of
activated items only.

Decision 13 gave a trigger one way to name an object: the triggering
event's snapshot, `ctx.TriggeringPermanent()`. That covers a trigger
whose event is ABOUT its own source (an enter trigger, a dies trigger).
An upkeep, draw-step, cast or "another creature enters" trigger has no
source on its event. The only read left was
`PermanentRefForEffect(item.SourceCardID)`, which answers with the object
the card is now. A source that left and came back before its trigger
resolved was read as the new object.

- **Mana Vault** (its caveat after #1396): a Vault flickered in response
  to its draw-step trigger was judged as the new, untapped Vault and
  dealt no damage.
- **Living weapon, Hero's Blade** and any "attach this" trigger: the
  Equipment on the battlefield after a flicker is a new object (CR
  400.7), and the trigger attached it anyway. Only activated equip was
  refused.
- **Uthros Research Craft**'s "put a charge counter on this" landed on
  the new, counterless Craft.

### Decision 14. `StackItem.SourceObject ObjectRef`, stamped on every ability item where it is made

```go
type StackItem struct {
        …
        SourceEpoch  int       // unchanged: post-cost, activated only
        SourceObject ObjectRef // #1418: the object the ability came from
}
```

A new field rather than widening `SourceEpoch`, for two reasons.
`SourceEpoch`'s readers (ninjutsu, hideaway) want the reading taken
AFTER the costs are paid. And zero is a real epoch, so an int alone
cannot say "not stamped", which an item restored from an older
snapshot needs to say. The ref's ID is that bit.

Where the stamp is made. None of these is in catalog code, which is
the Decision 11 rule again: ~2,200 Builds would each have to remember.

| Path | What it names |
|---|---|
| Trigger dispatch, after `Build` (`stampTriggerSource`, beside `stampTriggerContext` at both call sites) | the dispatch's VALUE copy of the source, taken when the ability triggered and carried through every prompt frame. When the event is about the source itself (a dies trigger), the event snapshot's ref instead: the permanent that left, not the graveyard card |
| `queueHarvestedTriggerLocked`, when the item has none | the object the source card is now (`sourceObjectRefLocked`): live permanent, the permanent it was while its exit is being dispatched, the card in another zone, or a ceased token's last record |
| Catalog activation (`activated.go`) | the object read BEFORE any cost is paid, so a source sacrificed to its own ability is still "this permanent", as its record |
| Manual `ActivateAbility`, `AnnounceTrigger` | the object the card is now |
| `ScheduleDelayedTriggerForEffect` (new `DelayedTrigger.SourceObject`) | CR 603.7d: the resolving ability's own `SourceObject` when that ability is scheduling it from the same card, otherwise the object now. Copied onto the fired item |
| `QueueReflexiveTriggerForEffect` | CR 603.12: the parent's `SourceObject` |
| `createAbilityCopyLocked` | CR 707.10: the original's |

Spells carry none: a spell is its own source, and "this spell" is not a
permanent read. Clone, `RestoreFrom` and the persisted snapshot carry
the field on `StackItem` and `DelayedTrigger` (`sourceObject`, nil when
unstamped; `carried` in `snapshot_drift_test.go`).

### Decision 15. One read: `SourceObjectForEffect`, and `SourcePermanent()` on the card side

```go
func (g *Game) SourceObjectForEffect(item *StackItem) (ObjectRef, bool)

func (c *Context) SourceRef() (game.ObjectRef, bool)
func (c *Context) SourcePermanent() (game.PermanentInfo, bool) // = PermanentForEffect(SourceRef())
```

`SourcePermanent` is Decision 13's rule applied to "this": the live
permanent while the object is still there, and its record once it has
gone, including when the card is back as a new object. Like
`TriggeringPermanent`, it is something to read, never something to act
on. A clause that changes the permanent checks `Left` first.

An unstamped ability item (a pre-#1418 snapshot) falls back to
`PermanentRefForEffect`, which is what every reader had before. A spell
answers false.

### Decision 16. `AbilitySourceGoneForEffect` asks the object of every stamped item

The kind gate from [ADR 0036 decision 19](0036-attachments.md) (#812,
"Why the kind, not a sentinel") existed because only activated items had
an epoch. Every ability item has one now, so the gate reads the stamp
instead. The sentinel argument still holds: the ref's ID, not the epoch,
is what says an item was stamped. A stamped item whose source's epoch no longer matches is
gone. An unstamped one keeps the rule it was put on the stack under.

This is a deliberate behaviour change for every trigger that attaches or
counters its own source: living weapon (Batterskull, Batterbone, Kaldra
Compleat), Maul of the Skyclaves, Mithril Coat, Hero's Blade and Uthros
Research Craft. A source flickered in response is not the object the
trigger names, so those effects now do nothing. Each did it to the new
object before. That was stronger than printed (the #259 direction),
because CR 400.7 says the new object has no memory of the ability.

### Cards

Mana Vault ships `full`. Its caveat was this issue, and its upkeep untap
now checks the object too. Batterskull, Hero's Blade and Uthros Research
Craft were already `full` and now honour CR 400.7, one test each
(`cards/effects/source_object_test.go`).

### Still not covered

- **A spell's own object.** A spell item carries no `SourceObject`. "This
  spell" is never a permanent read, and CR 707.10's self-copy has its own
  slot (`Game.resolving`). Nothing asks yet.
- **Continuations frozen before a prompt.** A pause frame that captured an
  instance ID before #1418 still reads the card, not the object. The
  pick-target and trigger-prompt frames carry the source `Card` by value,
  which is why the stamp can be taken from them. Frames are not persisted
  anyway (`ChoiceResumeFrames` in the census).

### Note 2026-09-24 — the record's second engine reader: the CR 608.2b re-check (#1429)

Decision 12's record now also answers the CR 608.2b target re-check
for an ability whose source has left the battlefield.
`stackItemSourceLocked` (`server/internal/game/targets.go`) used to
look the source up in whatever zone held it, which is its graveyard
card, so protection was tested against the wrong object. It now returns
a snapshot of the record, found by `departedAbilitySourceLocked`:

- **A stamped item** (every ability item since Decision 14) names its
  object through `SourceObjectForEffect`. The object is read live while
  it is on the battlefield. Once it has left, its record is used. An
  object that was never a permanent (a graveyard trigger) has no record,
  and its card is read where it is. This is Decision 14's stamp doing
  what it was built for: a graveyard trigger from a card that died
  earlier this turn is judged as the graveyard card, and an activation
  that sacrificed its own source is judged as that source even after
  the card comes back.
- **An unstamped item**, restored from a snapshot written before
  Decision 14, keeps ADR 0056 Decision 10's instance-ID rule ("current
  epoch = recorded + 1").

Spells never consult the record. The decision belongs to ADR 0072
(protection's targeting source, §2), so the amendment lives there:
[ADR 0072 amendment 2026-09-24 (#1429)](0072-protection.md).

## Amendment 2026-09-24 — the primitives that act on "this" ask for the object (CR 400.7) · Accepted · S38

Issue [#1432](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1432),
the follow-on Decision 16 left open. Decisions 14–16 gave every ability
item its source's OBJECT and gave two readers (`AbilitySourceGoneForEffect`
for attach and station, `SourcePermanent()` for "this" as data). The
primitives that ACT on "this" did not ask.

### What was missing

About a hundred catalog files resolve an ability with its source's
instance ID as the target: `AddCounter{Target: item.SourceCardID}` (64
literals), `SacrificePermanent` (13), `UntapTarget` (12),
`BoostUntilEOT` / `GrantKeywordUntilEOT` (9), `BounceToHand`,
`ExileTarget`, `Transform`, `BecomePrepared`, crew's
`BecomeCreatureUntilEOT{}` (a zero target means the source), and a
further ~20 bodies that call a game mutator on the source directly
(`AddCounterThenForEffect`, `UntapTargetForEffect`,
`TuckToLibraryForEffect`, `SetClassLevelForEffect`, …). An instance ID
survives a zone change. A source that left and came back under the same
ID while its ability waited — bounced and replayed, died and
reanimated — is a NEW object (CR 400.7) with no memory of the ability,
and every one of those acts landed on it anyway: the counter, the
untap, the sacrifice that removed the wrong permanent. Stronger than
printed, the #259 direction. (The engine's own exile-and-return mints a
fresh instance ID, so `Flicker` itself never reached this; every route
that keeps the ID did.)

### Decision 17. The question lives in the primitive, keyed on "target == this item's source"

```go
func (g *Game) AbilitySourceIsNewObjectForEffect(item *StackItem) bool // game/ability_source.go
func (c *Context) isNewSourceObject(target uuid.UUID) bool             // effects/source_object_guard.go
func sourceIsNewObject(g *game.Game, item *game.StackItem) bool        // same, for (g, item) bodies
```

Every effects primitive that acts on a permanent asks
`ctx.isNewSourceObject(target)` before it acts and does nothing when
the answer is yes: `AddCounter` (both signs), `SacrificePermanent`,
`TapTarget`, `UntapTarget`, `BounceToHand`, `ExileTarget` (so `Flicker`
and `ExileThenIfItWas`), `DestroyTarget`, `Regenerate`, `GainControl`,
`Transform` (so `TransformThis`), `ExileAndReturnTransformed`,
`PreventNextDamage`, `PutIntoLibrary`, `PutIntoLibraryAtDepthOrBottom`,
`ExileWithPermission`, `Airbend` / `AirbendAll`, `Earthbend`,
`BecomePrepared`, `BecomeCreatureUntilEOT` / `BecomeArtifactCreature`,
the pinned-target path of `eotSnapshot` (so `BoostUntilEOT`,
`GrantKeywordUntilEOT`, `GrantAllCreatureTypesUntilEOT`,
`RestrictUntilEOT` and every card-local caller), the list primitives
through `withoutNewSourceObject` (`TurnFaceDown`, `PhaseOut`,
`PhaseOutUntilLeaves` — which also refuses an `Until` that is a new
object — `DoesntUntapNextUntapStep`, `TapAndFreeze`,
`DoesntUntapWhile`), fight (`b10Fight`, CR 701.14b: no damage at all),
and the "for as long as ~" duration builders (`DurationWhileSourceRemains`,
`DurationWhileYouControlSource`, the hold in
`TapAndHoldWhileThisRemainsTapped`: CR 611.2b, the effect never begins).
A skipped act with a `Then` tells it `false`: nothing was sacrificed,
exiled or bounced, so "if you do" does not pay.

`b09SourceStillOnBattlefield(g, item)`, the "is this still here" guard
~20 bodies put in front of an act on the source and its payoff
(Coalition Relic's mana, Caldera Pyremaw's damage), now means the same
object. The direct-mutator bodies ask `sourceIsNewObject(g, item)`
themselves, and the two "sacrifice it. When you do / If you do" bodies
that only checked the zone (`b08OverlookSacrifice`,
`b27SacrificeSelfThenTutorColorlessCreature`) ask before the payoff.
Devoted Druid moved onto `UntapTarget`. The engine's own evoke trigger
(`queueAltCostEntryTriggerLocked`) now asks `AbilitySourceGoneForEffect`,
so an evoked creature that left and came back is not sacrificed.

**Why the primitive and not a `Self()` target.** A `Self()` helper that
carries the ref is exact — it knows the card MEANT "this" — but it only
reaches the call sites someone edits: 109 literals in 103 files, plus
the direct-mutator bodies, plus every card written after. Keying on "the
target is this item's own source" reaches all of them with no card edit,
including the ones not written yet, and the regression tests below make
a new primitive decide. **Why not the game mutators**, keyed on the
resolving slot: the slot outlives its resolution until the next event
batch (resolving_item.go), so a mana ability of the new object activated
in that window would be misjudged, and engine-internal calls made during
a resolution would be caught with it.

**The cost, stated.** The ID cannot tell "this" from "each creature you
control" when the loop happens to reach the source. A card that loops
over its own "each" set with a per-permanent primitive, whose source
left and came back in response to that very ability, skips the new
object. That is weaker than printed, never stronger, and it needs both
halves at once. Mass primitives that select with a `Match` predicate are
not asked, so they are not affected.

### Decision 18. The card-following rule: the check governs a PERMANENT that came back without this effect's help

`AbilitySourceIsNewObjectForEffect` is true only when all four hold: the
item is a stamped ability (never a spell; an unstamped pre-#1418 item
keeps today's behaviour), the target is its source card, that card is
**on the battlefield** as an object other than the stamp, and **this
resolution did not put it there**. The last two are the exceptions, and
they are one rule — *text that follows the card is not asked*:

1. **Off the battlefield, the primitive follows the card.** "When this
   dies, return it to its owner's hand", "put it on the bottom of its
   owner's library", "return this card from your graveyard", suspend's
   time counters in exile. The first two name the card in the zone it
   went to (the CR 400.7 exception for a leaves-the-battlefield
   trigger); the rest name a card that was never a permanent. None of
   them is a permanent that left and came back, and the primitive keeps
   its own rule for that zone.
2. **A move this resolution made is followed.** CR 400.7 lets the rest
   of an effect find the object the effect itself moved: unearth returns
   the card and then gives IT haste; "return this card from your
   graveyard to the battlefield, then put a +1/+1 counter on it" puts
   the counter on. `beginResolvingLocked` records the source's epoch as
   the item starts to resolve (`resolvingItem.sourceEpoch`). Nothing
   else can move a card while an item resolves, so a source whose epoch
   has changed since was moved by the effect. A source that was already
   a new object when the resolution began is the case the guard exists
   for.

A game restored from a snapshot in the middle of a paused resolution has
no resolving slot, and falls back to the stamp alone.

### Decision 19. A delayed or reflexive trigger follows a source its creator put onto the battlefield

Decision 14 made a delayed trigger (CR 603.7d) and a reflexive trigger
(CR 603.12) inherit their creator's stamp. With Decision 17 that stamp
is acted on, and unearth shows why inheriting it verbatim is wrong: the
ability is activated from the graveyard, so its stamp is the graveyard
card, and the "exile it at the beginning of the next end step" it
schedules is about the creature it has just returned. Inherited as-is,
the returned creature would be a stranger to its own delayed trigger
and never be exiled.

`followedSourceObjectLocked(item)` is the stamp, unless the resolving
item's own resolution has moved its source ONTO THE BATTLEFIELD — then
the permanent that move made. Only a battlefield arrival is followed: a
source the resolution moved anywhere else keeps its stamp, so a "when
you do" after "exile this" still reads the permanent it was through
`SourcePermanent()`. A creature that leaves and comes back before the
delayed trigger fires is, correctly, a new object to it (CR 603.7c).

### Cards

Proof, one test each (`cards/effects/source_object_primitives_test.go`),
each with its no-flicker control:

- **Bartolomé del Presidio** (`AddCounter` on self, activated): no
  counter on a Bartolomé that came back.
- **Underworld Breach** (`SacrificePermanent` on self, end-step
  trigger): a Breach that came back is not sacrificed.
- **Devoted Druid** (untap self, activated): the new Druid stays tapped.
- **Mulldrifter**, evoked (the engine's sacrifice-on-entry trigger): the
  new Mulldrifter stays, and the draw still happens.
- **Krenko, Tin Street Kingpin** ships `full`: a Krenko that is not the
  attacker any more (removed, or back as a new object) takes no counter,
  and the Goblins are its last-known power through `SourcePermanent()`.
  Its caveat — the counter landing on the card in the graveyard — was
  this issue.

Exceptions: the unearth pair (`TestDregscapeZombieUnearthsWithHaste`,
`TestUnearthedCreatureIsExiledAtTheNextEndStep`) are the regression for
Decisions 18.2 and 19, and two test-only specs pin Decision 18
(`TestAnEffectThatMovedItsOwnSourceStillFindsIt`,
`TestADiesTriggerStillActsOnTheCardInTheZoneItWentTo`).

Regression: `TestEveryPrimitiveThatActsOnACardAsksAboutItsSource` parses
the package and fails for any `Apply` on a type with a `Target`, `Card`
or `Targets` uuid field that neither asks nor delegates to a primitive
that does, unless the type is in the test's exemption table with its
reason (`DealDamage`: damage FROM the source reads last-known
information, and damage TO it is dealt by loops as often as by "this";
`ReturnFromGraveyard`, `ReturnFromExile`, `GrantFlashbackToCard`,
`PlotExiled`: the card is in another zone; `CreateTokenCopy`: copiable
values, for which last-known information is the answer).
`TestNoCardActsOnItsOwnSourceThroughAGameMutatorWithoutAsking` does the
same for a card body that calls a game mutator on `item.SourceCardID` /
`ctx.Source()` directly. It is best effort: an ID copied into a variable
first is not followed, and a spell moving itself is allowed.

### Still not covered

- ~~**The "each" loop corner**~~ (Decision 17, the cost). Closed by
  [#1463](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1463) —
  Decision 20, below.
- **Durations keyed on the source outside the builders.** A card that
  builds a `game.Duration` by hand from `ctx.Source()` instead of
  `DurationWhileSourceRemains` is not asked.
- **Damage to "this".** `DealDamage` with the source as its target is
  exempt (above), so "deals N damage to itself" is not refused on a new
  object.

## Amendment 2026-09-24 — an "each" loop reaches its source's new object (CR 400.7, CR 611.2c) · Accepted · S38

Issue [#1463](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1463),
the cost Decision 17 stated.

### What was missing

Decision 17 keys the #1432 question on "the target is this item's own
source". The ID cannot say whether the card meant "this" or "each
creature you control", so every per-permanent primitive applied in a
loop over a set the card read off the board skipped one member: the
source's new object, when the source left and came back in response to
that very ability. Per CR 400.7 that object knows nothing of the
ability, but it is a creature you control like any other, and a set
the effect reads at resolution includes it (CR 611.2c). Weaker than
printed. Measured: 28 functions read a set off the board and loop a
guarded primitive over it, among them three whose source is a member
of its own set — **Steel Overseer** ("each artifact creature you
control"), **Mazirek, Kraul Death Priest** and **Kalonian Hydra**
("each creature you control"). A fourth shape hit it the same way: a
permanent CHOSEN at resolution from the ones you control
(`ReturnOneYouControl` — **Whitemane Lion**, the bounce lands —
`UntapUpToLands`, Gluntch's counters, Teferi, Akosa's taps), where the
new object is on offer and a player who picks it saw nothing happen.

### Decision 20. The group call site says so: `ctx.asGroupMember()`; "this" stays the default

```go
func (c *Context) asGroupMember() *Context                   // effects/source_object_guard.go
func (c *Context) isNewSourceObjectAsThis(target uuid.UUID) bool
```

`asGroupMember` returns a copy of the Context with one unexported flag
set. `isNewSourceObject` — the question every guarded primitive already
asks, directly or through `withoutNewSourceObject` and `eotSnapshot` —
answers false under that flag. A loop over a set read off the board,
and a continuation acting on a permanent chosen at resolution, applies
its primitive with `ctx.asGroupMember()`. The 28 loop sites and 4 pick
sites are one-token edits; the only primitive touched is crew's
zero-`Target` path (below).

**The three shapes considered.**

1. *A `Self()` marker on the "this" call sites*, so the primitive
   guards only a target that was marked. Exact, but it flips the
   default: the 109 "this" literals, the ~20 direct-mutator bodies and
   every card written after would have to remember the marker, and one
   that forgets acts on a stranger — stronger than printed, the #259
   direction, which is exactly what #1432 closed. Decision 17 already
   rejected it for reach; it is rejected again for its failure
   direction.
2. *An opt-out field on each per-permanent primitive*
   (`AddCounter{…, AnyObject: true}`). Same default as the choice
   below, but one field on ~25 structs, every one of which must honour
   it, and a new primitive that forgets to read the field silently
   ignores the opt-out. The #1465 scan would also have to learn the
   field.
3. *Chosen: the mark rides the Context.* How the text reached the
   target is a fact about the call site, and the Context is the one
   thing the call site hands every primitive. One field, one
   constructor, one check, and every primitive — current or future —
   honours it for free, because it already asks through
   `isNewSourceObject`. The default stays guarded, so a loop that
   forgets the mark fails in the stated direction: weaker, never
   stronger.

**A copy, not a mutation.** The caller's own Context keeps asking, so
an ability that does "put a counter on each creature you control, then
sacrifice this" is judged correctly on both halves. A `Then` handed
the marked Context inherits it — it continues the act on the same
member. A continuation that rebuilds `NewContext(g, item)` later (a
queued prompt's answer) starts unmarked, which is again the safe side.

**Sites that name the source by construction ignore the mark.**
`isNewSourceObjectAsThis` is the unmarked question, and it is what the
"for as long as ~" duration builders, `PhaseOutUntilLeaves.Until`,
`TapAndHoldWhileThisRemainsTapped`, fight, Eden's and Overlook's
self-sacrifice, and crew's zero-`Target` `BecomeCreatureUntilEOT{}`
ask. Each of those is "this" whatever Context it was handed, so a
duration built inside a group loop still never begins on a stranger
(CR 611.2b).

**Chosen targets keep the default.** A target is chosen as an object;
one that left and came back is already an illegal target at
resolution (CR 608.2b, the #1429 re-check), so asking again is
redundant and harmless. Spells are never judged at all (Decision 18),
so a spell's "destroy all creatures" loop behaves identically with or
without the mark; it carries the mark anyway so the rule reads the
same everywhere.

### Cards

Proof, one test each with its no-flicker control
(`cards/effects/source_group_member_test.go`):

- **Steel Overseer** (activated): the Overseer bounced and replayed in
  response still gets its counter, as does the other artifact creature.
- **Mazirek, Kraul Death Priest** (triggered): Mazirek back in response
  still counts himself.
- **Kalonian Hydra** (attack trigger, `b08DoubleCountersOnEachCreatureYouControl`):
  a Hydra back in response is no longer attacking but is still a
  creature you control, and its counters double.
- **Whitemane Lion** (a choice at resolution, `ReturnOneYouControl`):
  the new Lion is offered, and picking it returns it.

Primitive level: `TestAPrimitiveReachedAsAGroupMemberActsOnTheSourcesNewObject`
runs every #1432 primitive case four ways — live or flickered, "this"
or group-marked — and only "this" + flickered does nothing (the zero
`Target` crew case stays guarded under the mark).
`TestWithoutNewSourceObjectKeepsAGroupMember` pins the list primitives,
the copy semantics, and a duration built under the mark.

Regression: `TestEveryEachLoopReachesItsMembersAsAGroup` parses the
package and fails for any function that reads a set off the board
(`BattlefieldCardsForEffect`, a range over `Battlefield.Cards`, or a
package function returning `[]uuid.UUID` that does either) and applies
a guarded per-permanent primitive inside a loop without saying
`asGroupMember`, unless it is in the test's exemption table with its
reason (Rakdos Charm: the loop exiles a graveyard; the board read is
mode three's damage). It shares its parse with #1465's
`TestEveryPrimitiveThatActsOnACardAsksAboutItsSource` (`scanPrimitives`),
which still holds unchanged.

### Still not covered

- **Choices at resolution are not scanned.** The four pick sites were
  found by hand; a new `ChoosePermanents` / `ChooseCardsPrompt`
  continuation that forgets the mark skips a picked new object —
  weaker, never stronger.
- **A set built without a board read the scan recognises** (a zone's
  `Cards` other than the battlefield, a helper returning `[]game.Card`)
  is not followed. Same direction.

## Amendment 2026-09-24 — a batch that commutes needs no CR 603.3b order · Accepted · S48

Issue [#1511](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1511).
Follow-ups: [#1530](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1530).
Found alongside it: [#1529](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1529).

### What was wrong

Sub-PR 8 skipped the CR 603.3b prompt for one shape only: every item in
the seat's batch had the same source and the same label (two Bident
draws). Prowess (#706, ADR 0014 amendment 2026-09-24) fires on every
noncreature spell, one trigger per instance per creature. So two prowess
creatures asked their controller to order two "+1/+1 until end of turn"
triggers on every spell, and every answer gave the same board. That
prompt is rules-correct, but it cost a click per spell for a choice with
no consequence.

### Decision

**A seat's batch drains without a prompt when every item in it is a
`StackItem.Commutes` item.** `seatNeedsTriggerOrder` (`game/mutations.go`)
now skips the prompt for either of two shapes: all identical (unchanged)
or all commutative. A commutative item counts only while it carries no
targets and no modes (`commutesForOrdering`). An auto-ordered batch
keeps its queue order, which is harvest order, and the APNAP drain
places it exactly as it would place an answered prompt.

**`Commutes` is a closed, engine-owned class. Prowess is its only
member.** The prowess trigger's `Build` (`game/prowess.go`) sets it; no
card file may. Commutativity is a property of a PAIR of effects, so a
new member needs an argument against every existing member, recorded
here, before it joins. The flag is carried by `cloneStackItem` (undo)
and by the snapshot (`commutes`, additive and omitempty: a file written
before it restores with the flag false, which is the safe direction and
just prompts again).

**Why two prowess triggers commute.** Each one:

- reads only its own source, asking "is this still the object that
  triggered, on the battlefield" (the #1432 new-object check), and no
  prowess changes that for another creature;
- writes only a layer-7c +1/+1 until end of turn, pinned to its own
  source's instance ID and battlefield-entry stamp. Layer-7c
  modifications add up whatever their timestamps (CR 613.4c), and 7d
  switching runs after all of 7c whatever the order;
- emits no event: `registerScopedStaticLocked` appends to the registry
  and bumps the layer version, and nothing watches for a P/T change or
  for an ability resolving.

So every order leaves the same board, the same effects and the same
end-of-turn expiry. The only thing that differs is the sequence of
`EventResolve` breadcrumbs in the log.

**What the skip gives up, stated honestly.** Opponents get priority
between resolutions. Order therefore still decides which creature is
already pumped when someone responds halfway through the batch, for
example Shocking the second creature before its pump resolves. That is
a sliver of strategy, not a difference in the final board. The skip
takes it away. #1530 tracks an "always ask me" per-player preference
to give it back.

### Rejected

- **"All commutative items plus at most one other trigger"** (the shape
  #1511 suggested). The other trigger's position among the pumps is a
  real choice whenever it reads what they change. Caldera Pyremaw
  granted prowess is the example: "deals damage equal to its power"
  deals one more after its own pump than before it. The engine can't
  see what an `Effect` closure reads, so it can't tell a Pyremaw from
  a harmless trigger. Even Monastery Mentor's untargeted token trigger
  doesn't provably commute with a pump: the token's entry can trigger
  an ability that resolves between the pumps and reads them. **So
  Mentor and Sokka, Tenacious Tactician boards still prompt**, since
  each is prowess plus a token trigger. #1530 records the narrowest
  way to go further. *(Closed 2026-10-11 by the #3013 amendment's
  sub-PR 3 below, through declared footprints rather than this
  class: the `Commutes` skip itself is unchanged.)*
- **"Identical-effect triggers from copies of the same card with no
  targets."** A shared oracle ID and label say the closures are the
  same code, not that they commute. An untargeted trigger that reads
  its own source and writes shared state can resolve differently per
  order. Same-source, same-label batches were already skipped by
  sub-PR 8, and that shape is unchanged.
- **A client-side "always this order" memory.** The prompt is queued
  by the server, and the client's Settings are local (`settings.ts`).
  With no server-side per-seat preference seam, a client toggle could
  only answer the prompt faster, not skip it. The preference belongs
  with #1530.

### Bot

A skipped prompt is never queued, so `legal.EnumerateFor` offers the
caster ordinary priority instead of a `trigger_order` answer.
`legal/prowess_test.go` (`TestProwessTriggersAreAutoOrderedAndPassedLikeAnyOther`)
pins it: no `resolve_choice` move, and a pass is available.

### Tests

- `game/trigger_order_commutes_test.go`: the prowess `Build` marks its
  item; a table over `seatNeedsTriggerOrder` (two or three commuting →
  no prompt; commuting plus one untargeted other, plus a targeted one,
  or plus a moded one → prompt); the real drain with three prowess
  items (drains) and with three plus a targeted trigger (held, four
  IDs); and Clone + RestoreFrom keeping the flag.
- `cards/effects/prowess_order_test.go`: two and then three prowess
  creatures cast through with no prompt and pump once each. A Mentor
  board still prompted (until #3013 sub-PR 3; its tests are now in
  `trigger_independence_prowess_test.go`). Undo, restored from before the cast and from
  mid-batch, settles without a prompt and pumps exactly once.

The targeted case is pinned at the drain rather than end to end,
because of #1529. A targeted trigger picks its target before it joins
the queue, and by then the untargeted part of its batch has already
drained, so it never gets ordered at all. That gap predates this
amendment, and this amendment doesn't change it. (Closed by the #1529
amendment below, which also pins the targeted case end to end.)

## Amendment 2026-09-24 — a trigger still announcing holds its batch (CR 603.3b / 603.3d) · Accepted · S39

Issue [#1529](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1529).
Filed while building: [#1539](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1539).

### What was wrong

A triggered ability that has something to announce doesn't reach
`PendingTriggers` when it fires. The harvest opens a prompt first:
the CR 603.5 "you may" (`trigger_prompt`), the CR 603.3c mode pick
(`mode_pick`) or the CR 603.3d target pick (`pick_target`). The item
is built from the answer. Meanwhile the next priority boundary drained
the rest of the queue, so the batch-mates that had nothing to announce
went onto the stack alone. The announcing trigger then drained by
itself, on top.

The result was that an announcing trigger always resolved first and
was never offered in a CR 603.3b ordering prompt. The issue's repro
was a prowess creature plus Caldera Pyremaw, and that board has no
choice to lose. It matters when one trigger reads what another
changes: a Pyremaw that has prowess itself deals 5 damage if it is
pumped and then burns, and 4 if it burns and then is pumped. The
engine always chose 4. The same drain also broke APNAP across seats:
a non-active player's plain trigger drained first, and the active
player's targeted trigger landed above it.

### Decision

**Targets (and modes, and the "you may") first; then the whole batch
is ordered.** `drainPendingTriggersAPNAPLocked` (`game/mutations.go`)
returns "held" without placing anything while
`triggerAnnouncementOpenLocked` reports an open prompt that carries a
trigger continuation: `triggerResume`, `modePickResume` or
`pickTargetResume`. A `pick_target` for a spell copy (`copyResume`,
CR 707.10c) builds no triggered ability, so it doesn't count. When the
last announcement is answered, the item joins `PendingTriggers`, and
the ordinary drain runs `seatNeedsTriggerOrder` over the complete
batch. The announced item is then in the `trigger_order` prompt like
any other.

**The hold covers the whole queue, not only the announcing seat.**
This is the rule the ordering prompt already follows (sub-PR 8), and
for the same reason: APNAP placement has to see every seat's complete
batch. A seat-only hold would let the non-active player's triggers go
on the stack before the active player's, which is the second bug
above.

**Every blocking prompt already stops the table, so the hold stops
nothing new.** All three announcement kinds block (`choice_gate.go`),
and every pass is already refused while one is open. So the hold
changes only which items are on `StackMeta` and which are on
`PendingTriggers` during a window in which nobody can act anyway.
Each kind has an always-legal answer in the enumerator. A seat that
leaves has its prompts dropped by the departure table.

**Every way an announcement ends now runs the boundary.** An answer
that queues the item already did so (`finishPickTargetLocked`,
`ResolveTriggerPrompt` "yes", `ResolveModePick`). The paths that end
the announcement without an item now run it too, or the held batch
would wait for an unrelated action:
- `ResolveTriggerPrompt` answered "no".
- A frame-less answer to `ResolvePickTargets` or `ResolveModePick`.
- A target walk that CR 603.3d removes at a later required clause.
- `Concede` by the chooser of the last open announcement. Here the
  drain runs only when the concession closed an announcement that was
  open before it, so a concession at any other moment is unchanged.

The CR 704.3 checks inside the loop (`refreshTargetChoicesLocked`,
`sweepEliminatedChoicesLocked`, an elimination by state-based action)
already continue the loop, and the loop drains once nothing is
announcing.

**Why choosing targets before ordering is rules-correct.** CR 603.3b
has the player put each trigger on the stack in the order they choose.
CR 603.3d chooses each trigger's targets as it is put on the stack.
Between the first target choice and the last placement, no player
receives priority, no state-based action is checked and nothing
resolves. Putting an ability on the stack changes nothing a target
clause reads except the stack itself. So the legal set computed before
the order is chosen is the set the rules would compute at each
placement, and every answer the player can give under one scheme they
can also give under the other. The one exception is under *Still not
covered*.

**#1511's commuting-batch skip is unchanged.** `seatNeedsTriggerOrder`
and `commutesForOrdering` are untouched. An all-prowess batch still
drains without a prompt. A batch of prowess plus a targeted trigger
now reaches the prompt end to end from a cast, with the targeted item
in it, where #1511 could pin it only at the drain.

**Undo mid-announcement.** `Clone` used to share the
`pickTargetFrame` pointer between the live game and the undo snapshot.
`ResolvePickTargets` advances `step` and appends to `picked` in place,
so undoing an answered pick restored a prompt whose walk was already
finished, and answering it again silently dropped the trigger. This
predates #1529. It became easy to reach once the answer to a pick was
routinely followed by an ordering prompt the player might want to take
back. `clonePickTargetFrame` (`game/clone.go`) gives the snapshot its
own cursor, picks and modes. Everything else on the frame is read-only
once the walk starts and stays shared, like every other server-only
continuation.

### Rejected

- **Order first, then choose targets as each item is placed.** This is
  the literal reading of CR 603.3b/d, and the outcome is identical
  except for the case under *Still not covered*. But no `StackItem`
  exists until the announcement is answered: `Build` runs at the end
  of the target walk, and a "you may" hasn't been asked yet. The
  ordering prompt would need placeholder items and a drain that pauses
  halfway through placement across N further prompts. A CR 603.3d
  removal in the middle of placement would have to shrink an order the
  player already gave. And both the clone and the snapshot would have
  to carry a half-placed batch. That is a new continuation shape on
  the one path every trigger in the game takes, bought for no
  observable difference on any card in the catalog.
- **Hold only the announcing seat's items.** This fixes the issue's
  single-seat repro and keeps the APNAP bug. See above.
- **Build the item before the target pick and stamp targets later.**
  `Build` is catalog code (~2,200 declarations), and some of it reads
  the board when it builds. Running it before the pick would change
  what those Builds see. It still wouldn't answer the "you may" or the
  mode pick, which decide whether there is an item at all.

### Bot

The enumerator needed no change: `trigger_order` was already
enumerated as the queue order and its reverse (`canonicalOrders`).
`legal/trigger_batch_order_test.go`
(`TestBotOrdersATargetedTriggerWithItsBatch`) pins the new position.
A bot seat answers the target prompt, is then offered only the
ordering prompt, every offered order names the targeted item, and the
engine accepts each one, putting the first-to-resolve item on top.

### Wire

Unchanged. `pending_triggers` now also holds a batch while one of its
triggers is still announcing, and `docs/protocol.md` says so. The
client already renders the queue in the stack lane.

### Tests

- `game/trigger_batch_hold_test.go`:
  - `TestAnnouncingTriggerHoldsItsBatch` covers each of the three
    announcement kinds: the plain batch-mate is held, then both are
    ordered and placed as answered.
  - Declining a "you may" releases the batch.
  - Whole-queue APNAP: the active player's targeted trigger lands
    under the non-active player's plain one.
  - A target walk that CR 603.3d removes at its second clause
    releases the batch.
  - A concession releases a batch held for the conceder's trigger.
  - The pick frame is not shared with an undo snapshot.
- `cards/effects/trigger_batch_order_test.go`:
  - The issue's prowess plus Caldera Pyremaw repro: held, one prompt
    with both items, burn ordered under the pump.
  - A Pyremaw with prowess deals 5 pump-first and 4 burn-first.
  - An illegal "target opponent" pick is still refused and the batch
    stays held.
  - Undo to the ordering prompt and to the open target prompt, each
    re-answered.
- Eight existing card tests (Phlage ×2, Fury's evoke, Satyr Enchanter
  with Verduran Enchantress, Scrapshooter's gift, Betor, the
  aristocrats and blue-draw theme decks) had relied on the old stack.
  Each now answers the new prompt with `answerTriggerOrderLastQueuedFirst`,
  which rebuilds exactly the stack the old drain produced, so their
  assertions are unchanged.

### Still not covered

- **A trigger that targets an ability on the stack (CR 115.6) can't
  target a batch-mate.** Under strict placement, a batch-mate placed
  earlier would be on the stack when a later trigger chose its
  targets. Here the whole batch is still on `PendingTriggers` when
  targets are chosen. No catalogued triggered ability targets a
  triggered ability today.
- ~~**Becomes-the-target triggers join the batch that targeted.**~~
  **Closed by [#1539](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1539)**
  (see the 2026-10-02 note below). `finishPickTargetLocked` used to
  emit `EventBecomesTarget` when the item joined the queue, so Monk
  Gyatso's or a ward trigger landed in the same drain. When it shared
  a controller with the batch, it was offered in that batch's ordering
  prompt, although CR 603.3 would put it above the whole batch. This
  predated #1529, which only widened the set of orders it could reach.
- The snapshot can't carry a trigger continuation. This is unchanged:
  the census in `snapshot.go` already reports it, and such a snapshot
  is not a full-fidelity restore point. The hold keys on the
  continuation rather than on the prompt kind, so a prompt restored
  without one doesn't hold anything: the batch drains at the next
  boundary, and answering the prompt builds nothing.

### Note 2026-10-02 — becomes-the-target triggers wait for the batch (#1539)

CR 603.3d chooses a triggered ability's targets as it is put on the
stack, and CR 603.3b puts "abilities that triggered during this
process" on the stack only after the whole batch is placed and the
state-based actions are checked again. So a trigger set off by a
batch-mate's target choice is never part of that batch.

- **The event is owed, not emitted.** `finishPickTargetLocked` sets
  `StackItem.TargetsAnnouncePending` on the item and queues it. The
  drain that places the batch (`drainPendingTriggersAPNAPLocked`)
  emits each placed item's `EventBecomesTarget` once every seat's items
  are on the stack (`announcePlacedTargetsLocked`), in placement order.
  What that harvests lands on an emptied queue, and the
  `runStateChecksLocked` loop places it as the next batch, above the
  one that targeted, whichever seat controls it.
- **Both halves of the bug go.** A same-controller watcher is no longer
  offered in its controller's ordering prompt. A ward on the active
  player's creature, targeted by a non-active player's trigger, is no
  longer placed under that trigger by APNAP order.
- **The manual announce uses the same flag.** `AnnounceTrigger` used to
  drain, emit and drain again (#974). It now sets the flag, and the
  drain emits. The result is the same, except when the drain is held,
  where the old order let the ward join the held batch.
- **Carried.** A batch held behind its ordering prompt is a restore
  point, so the flag is in `Clone` and in the snapshot
  (`targetsAnnouncePending`, additive, shape v7).
- **Spells, activated abilities and copies are unchanged.** Each one
  is already on the stack when its event is emitted. What it sets off
  goes on at the next priority boundary, with any other trigger from
  the same cast, activation or resolution, which is CR 603.3b's batch
  for them. A copy's CR 707.10c re-target prompt is a mid-resolution
  prompt (#1289), so its event is part of the resolution's batch too.

## Amendment 2026-10-01 — trigger suppression (CR 603.2) · Accepted · S50

Issue [#1735](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1735)
(the Elesh Norn item). The doubling addendum's Decision 7 left room for
this at the same point in `harvestMatchLocked`, and said why: "a
suppressor makes the count zero before the doublers are asked".

### What was missing

"Creatures entering don't cause abilities to trigger" (Torpor Orb,
Hushwing Gryff, Tocatli Honor Guard), Hushbringer's "… entering or
dying …", and the third paragraph of Elesh Norn, Mother of Machines:
"Permanents entering don't cause abilities of permanents your opponents
control to trigger." `TriggerDoubler` can only add instances. Nothing
else in the engine could stop a trigger, and neither of the obvious
neighbours fits:

- It is **not a replacement effect** (CR 614). The event still happens:
  the creature enters, the token is created, the creature dies. Nothing
  is replaced, so there is no CR 616 ordering and nothing a replacement
  could watch.
- It is **not an ability removal** (CR 613.1f). The permanents keep
  their abilities, and the same ability still triggers on any event the
  static does not name. Its own entry is what stops it, not its source.
  So `AbilitiesRemoved` and `LoseAllAbilities` don't fit either.

It is a static that changes whether an event triggers an ability at all
(CR 603.2).

### Decision

**`Spec.TriggerSuppressors []game.TriggerSuppressor`, the doubler's
sibling, asked first at the harvest.** `game/trigger_suppression.go`:

```go
type TriggerSuppressor struct {
	Label      string
	Suppresses func(g *Game, q TriggerSuppressionQuery) bool
	ActiveWhen Designation // ADR 0071, as on TriggerDoubler
}
```

`TriggerSuppressionQuery` is `TriggerDoublingQuery` with two changes:
the static's card is the `Suppressor`, and `SourceIsPermanent` replaces
`FromSpell`. The suppressor cards' wording ("abilities of permanents
your opponents control") is about the object the ability belongs to.
`harvestMatchLocked` now takes a `triggerOrigin` instead of `fromSpell`:
a permanent (the battlefield walk, `harvestLTB`, the simultaneous-exit
pass, evoke's sacrifice), a spell (`FromStack`), or neither (an
emblem's ability, a card's ability that works from another zone, CR
113.6). The doubler reads one bit of it, as before.

**The order is the composition rule.** `harvestMatchLocked` asks the
suppressors first, then the once-per-batch guard, then the doublers:

- **A suppressed ability is not doubled.** Elesh Norn doubles an ability
  that a permanent entering "causes to trigger", and this one did not
  trigger. With an Elesh Norn on each side of the table, each player's
  enters triggers are stopped by the other player's, and nothing is
  left for either to double. Nothing triggers at all.
- **A suppressed match does not spend a once-per-batch slot.** A
  "whenever one or more artifacts and/or creatures enter" under Torpor
  Orb, with a creature and then an artifact entering together, triggers
  once, for the artifact. Asking after the guard would have spent the
  slot on the creature and then dropped the artifact.
- **Nothing is made**: no instance, no "you may" prompt, no target
  prompt, no `EventTrigger`, no `TurnTally.Triggered` count. CR 603.3d
  and the prompts never see it.

**One candidate list for both.** `scanTriggerDoublersLocked` became
`scanTriggerModifiersLocked`. The per-event candidate is now a
`modifierCandidate` carrying both slices and a `live` bit. The scan is
still lazy and still runs once per event that matched anything, so a
game with no suppressor pays one length check per candidate.
`hasTriggerModifierLocked` (formerly `hasTriggerDoublerLocked`) also
catches the layers up for an entering subject when a suppressor is on
the battlefield. Torpor Orb has to see a land that enters animated as
the creature it is.

### Which board is asked

CR 603.10 answers it. This is the rule the PR chose for a suppressor
that enters or leaves at the same time as the event:

- **Away from a leaves-the-battlefield event**, the board is the one
  immediately after the event. A suppressor that enters with the
  permanent applies: Torpor Orb and a creature flickered together, and
  Elesh Norn's own entry for both of her paragraphs (the doubler
  addendum already counted that half). A suppressor that has already
  left does not apply. That includes a member of an open simultaneous
  exit that has moved to its owner's graveyard. That copy is visible
  to the doubler and is not on the post-event board, which is what
  `modifierCandidate.live` records. A suppressor that is still on the
  battlefield when the entry is announced has already stopped the
  trigger, even if it leaves later in the same resolution.
- **A leaves-the-battlefield ability looks back in time** (CR 603.10a).
  The candidates are the ones the doubler already reads for that event:
  the open batch's pre-move copies and the leaving permanent's
  last-known information. A Hushbringer that dies in the same wipe as
  the creatures still stops their dies triggers, and its own death
  triggers nothing.

### Scope

Every harvest site goes through `harvestMatchLocked`, so every
event-caused triggered ability is covered: the battlefield, emblems,
declared zones, `FromStack`, `harvestLTB`, the simultaneous-exit pass,
and evoke's sacrifice. **Evoke's sacrifice is the creature's own enters
trigger** (CR 702.74a), so under Torpor Orb an evoked creature stays,
and under an opponent's Elesh Norn so does an evoked creature of yours.
That is the printed interaction, and the card tests pin it.

**Event-conditioned delayed triggers are covered too.** Torpor Orb's
text makes no exception for a delayed ability. `fireEventDelayedTriggersLocked`
now takes the harvest pass and keeps a suppressed match queued, because
the "next time" it waits for has not come. Its source is the permanent
that created it, if that permanent is still on the battlefield (CR
603.7e). The case on develop: an earthbent land that dies under
Hushbringer does not come back.

Not covered, because no suppressor's event can cause them: reflexive
triggers (caused by a resolution), state triggers (CR 603.8: a game
state, not an event), triggered mana abilities, the manual
`AnnounceTrigger` button, and `WardSuppressions` (#1560). Ward
suppression is scoped to the warded permanent, not to an event, and
stays where it is.

The cause helpers (`SuppressesEntering`, `SuppressesDying`) use the
doubler's own `isEntering` / `isDying`. So "entering" includes token
creation (CR 701.7a) and an `EventZoneMove` onto the battlefield, and a
"leaves the battlefield" ability is stopped when the creature died,
exactly as Decision 6 counts it for the doubler. Replacement effects
("enters tapped", "enters with counters") and `AsEnters` choices are
never triggers, so they are never suppressed. That is the rulings'
"replacement effects are unaffected".

**No wire, snapshot or bot change.** A suppressed ability leaves nothing
to attribute. Nothing is stored: the answer is computed per event from
the battlefield. The enumerator sees fewer prompts of kinds it already
answers.

### Rejected

- **A negative doubler count.** It would read the suppression as "minus
  one instance", which goes wrong under two suppressors or a doubler,
  and it would still have to sit in front of the once-per-batch guard.
  That is a separate slot in all but name.
- **A check inside each card's `AppliesTo`**, the way the ward
  suppression is read. Every enters- and dies-trigger in the catalog
  would have to remember to ask, and the evoke sacrifice has no
  `AppliesTo` at all.

### Cards

Torpor Orb, Hushwing Gryff, Tocatli Honor Guard, Doorkeeper Thrull
("Artifacts and creatures entering …", `SuppressesEntering(Or(Artifact(),
Creature()))`) and Hushbringer ship `full`. Elesh Norn, Mother of
Machines loses its caveat and goes `full`. That is every card the
seam row's waiting list named for this item.
The roadmap's "Stopping abilities" row narrows to the scoped ability
removal (Dress Down, Tishana's Tidebinder), and "trigger suppression"
joins the coverage table's mechanic probes beside trigger doubling.

### Still not covered

- **A suppressor that is not about entering or dying.** No catalogued
  card needs one yet. The query already carries the event and the
  subject, so one would be a new cause helper, not an engine change.
- The doubler's `OncePerBatch` first-event limitation (Decision 4) is
  unchanged. A suppressor cannot make it worse: a suppressed first
  member no longer spends the slot.

## Amendment 2026-10-05 — "always ask me to order my triggers" · Accepted · S48

Issue [#1530](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1530),
item 2. #1511's skip leaves the board identical in any order, but it
takes away one small choice: which creature is pumped first while
opponents can respond between resolutions. A seat that wants that
choice back sets a preference.

- **A per-seat flag on the server.** `Player.TriggerOrderAlwaysAsk`,
  default false, set by the `set_trigger_order_preference` action
  (`{always_ask}`, player-scoped: a seat sets only its own, the admin any
  seat). The skip decision is the server's, so the server must hold the
  value; the client's Settings store cannot reach it.
- **`seatNeedsTriggerOrder(items, alwaysAsk)`.** With the flag set, a
  batch of two or more with any item not yet `Ordered` prompts, the
  commuting and identical skips included. An answered batch is not asked
  twice. Every other seat's batch is decided as before.
- **Persistence: server-side, reconciled by the client.** The flag is
  cloned, snapshotted (additive `triggerOrderAlwaysAsk`, shape file
  updated, no schema bump: absent restores as false) and exposed in the
  seat's own `PlayerView` only. The client does not fire on connect;
  when its own seat's view disagrees with the local setting it sends the
  action once. One rule covers a toggle, a reconnect, a second device and
  a server restored from an older snapshot, without a join-time hook.
  Re-sending on join alone would have left the server copy stale after a
  restart and sent a redundant action on every join.
- **A setting, not a play.** It mints no undo entry (`MintsNoUndo`), and
  `RestoreFrom` carries the live value across an undo of an earlier
  action, as it does `Settings`. It is allowed during the opening roll.
  The legal-move enumerator never offers it, so no bot sets it.

Item 1 of #1530 (commutativity for token triggers) is unchanged and
stays open.

## Amendment 2026-10-09 — "whenever you put one or more loyalty counters on a planeswalker" (#2797)

Inspired Tethermage's trigger is one trigger per placement, not per counter (CR 603.2c). The engine already
gives it: `EventCounterPlaced` is one event per KIND per permanent per placement, carrying the total after the
change, and loyalty is one kind. A +2 loyalty ability, a Doubling Season that makes one counter two, and a
"put three loyalty counters" are each one event and so one trigger
(`TestLoyaltyCounterTriggerFiresOncePerPlacementNotPerCounter`, `…IsOneEventWhenTheCountersAreDoubled`); a
−N cost or damage is a removal and triggers nothing.

What the trigger must NOT collapse is two planeswalkers: "put a loyalty counter on each planeswalker you
control" is one placement per permanent, and a trigger on "a planeswalker" (an object) fires for each
(`TestLoyaltyCounterTriggerFiresForEachPlaneswalker`). So it is deliberately NOT `OncePerBatch`, which is
the right tool for "one or more counters on THIS permanent" (Aragorn) and the wrong one here.

"You put" reads the event's Actor first (a loyalty cost names its activating player, CR 606.4, and so does
any effect that goes through `AddCounterBy…`), and falls back to `b12CountersPlacedBy`'s attribution when
nobody is named, which credits only a planeswalker's controller. The fallback is weaker than printed where
it is wrong (a counter you put on an opponent's planeswalker by an effect that names no placer is not
credited), never stronger. A planeswalker entering with its counters counts (CR 122.6: "put" covers an
object given counters as it enters). The card side is `effects.WheneverYouPutLoyaltyCountersOnAPlaneswalker`
(`loyalty_counter_trigger.go`).

## Amendment 2026-10-09 — three trigger-order modes, and copies of one ability need no order (#1968) · Accepted · S60

Issue [#1968](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1968). Builds on #1511's skip and #1530's
"always ask", both above. Item 1 of [#1530](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1530)
(Mentor and Sokka boards) is unchanged.

### Owner decisions (2026-10-09)

1. #1530's checkbox becomes a three-way setting, `gameplay.triggerOrder`:
   - **Ask only when the order matters** (`when_it_matters`): the default, and the old checkbox off.
   - **Always ask** (`always`): the old checkbox on.
   - **Never ask: order them for me** (`never`): no CR 603.3b prompt for this seat at all.
2. When the game orders a seat's triggers, it uses **the order they triggered in**: the order the batch was
   collected in, which is what every skipped batch has always used.
   **Amended 2026-12-17 (#6721, below):** a `never` seat's batch whose order could change the game now goes on
   the stack in the order the view suggests, as an ADR 0127 automatic answer. A batch the game skips for every
   mode keeps the order it triggered in.
3. The default skip widens to copies of the same ability with no targets and no modes, from different source
   objects too: two Soul Wardens, or a set of tokens with the same trigger.

### Decision: the mode

- **`Player.TriggerOrder` (`game.TriggerOrderMode`) replaces `Player.TriggerOrderAlwaysAsk`.** The zero value
  is `when_it_matters`, so a seat that never chose has the default. `seatNeedsTriggerOrder(items, mode)` returns
  false for `never`, keeps #1530's rule for `always` (any batch of two or more with an item not yet `Ordered`),
  and runs the skips for `when_it_matters`. A mode this binary does not know behaves as the default. A `never`
  batch is placed by the same APNAP drain as any other, in queue order, and it still waits for other seats'
  prompts (CR 603.3b is APNAP).
- **Wire.** `set_trigger_order_preference` takes `{trigger_order: "when_it_matters" | "always" | "never"}`. The
  #1530 form `{always_ask: bool}` is still read for a cached client: `true` is `always`, `false` is
  `when_it_matters`, and `trigger_order` wins when both are sent. The seat's own `PlayerView` carries
  `trigger_order` (`"always"` or `"never"`, absent for the default) and still carries
  `trigger_order_always_ask` (true for `always`) for an older client. Both are private to the seat.
- **Snapshot, additive.** The seat gains `triggerOrder` (recorded with `-update-shape`, no bump). An `always` seat
  still writes `triggerOrderAlwaysAsk: true`, so a binary from before this change restores it as always; a
  `never` seat reads there as the default. A file from before it has only the boolean, and `true` restores as
  `always`. An unknown `triggerOrder` is kept as it is, so a roll-forward gets it back.
- **Undo** carries the live mode across `RestoreFrom`, as it carried the flag. It mints no undo entry.
- **Bots** are unchanged: they never set the mode, so they have the default and answer any prompt with their
  policy as before.
- **Client.** `gameplay.triggerOrder` (synced) replaces `gameplay.alwaysAskTriggerOrder` with no settings version
  bump, because the old key says which blob it is: a stored or synced `alwaysAskTriggerOrder: true` becomes
  `always`, anything else the default, and the old key is dropped. An account copy from an older client goes
  through the same migration (ADR 0110 §4). The reconcile (`triggerOrderPref.ts`) sends the enum, and now
  forgets a send the server refused (matched by the error frame's `replyTo`), so the next frame sends it again.

### Decision: copies of one source-blind ability

**A seat's batch drains without a prompt when every item is a copy of one source-blind catalog ability**
(`copiesOfOneSourceBlindAbility`, `game/mutations.go`):

- every item is a stamped catalog trigger (`Body` `catalog/triggered`) naming the **same `AbilityRef`**: the same
  catalog key, slot, row and label. Two Soul Wardens share their oracle ID's row; tokens from one template share
  the token's key; a granted bundle's rows share the bundle's key. Two different cards with the same words are
  two rows and still ask;
- the running catalog still hands that row back under the ref (`abilityRefMatched`), and the row is
  **`TriggeredAbility.SourceBlind`**;
- no item carries anything of its own: no targets, modes, payload, X or division.

**`SourceBlind` is engine-owned.** The catalog registry computes it as it files each definition
(`effects.fileDef` → `classifySourceBlind`, `cards/effects/source_blind.go`) and overwrites whatever a card file
set. A row is source-blind only when it has no `Build`, no target or mode clause, and its `Effect` is an
`effects.Do` whose every step is on a short list: `GainLife`, `DrawCards`, `MillCards`, `GetEnergy`,
`CreateToken`, `BecomeTheMonarch`, and `Scry` / `Surveil` with no `Then`. The registry can see the steps because
`Do`'s closure answers a probe item with them (and `Do` is `noinline`, so every Do closure shares one code
pointer the registry can recognise). Anything it cannot see, a hand-written closure above all, is not
source-blind and keeps asking. The safe direction: a row wrongly left off costs a click; a row wrongly put on
takes a real choice away.

### Why such copies commute (CR 603.3b)

CR 603.3b lets the controller put their simultaneous triggers on the stack "in any order they choose". The
order is theirs; the engine picks it only where every order gives the same game, or where they asked it to.

A triggered ability on the stack "has the text of the ability that created it, and no other characteristics"
(CR 603.3), and once triggered it exists independently of its source (CR 113.7a). Two copies of one row have the
same text and the same controller (the drain buckets by controller). What can still differ between them is
their source object, their trigger context, and anything chosen or recorded for each as it was put on the
stack. The conditions above rule out the last; a source-blind effect reads neither of the first two. So each
copy applies the same function of the game state, and resolving them in either order applies it, lets whatever
it caused go on the stack above the next copy and resolve first, then applies it again. The two orders produce
the same sequence of game states.

**Exceptions found, which keep asking:**

- **An effect that reads its source.** CR 608.2h: an effect that needs information from a specific object,
  "including the source of the ability itself", uses that object's current or last known information. Two
  sources can differ (counters, power, tapped, attachments), and one copy can change what the other reads: "Double
  the +1/+1 counters on this creature, then put a +1/+1 counter on each other creature you control" from two
  sources gives different boards in the two orders. No primitive on the list reads its source this way.
- **An effect whose source performs the action**, damage above all. A source's damage carries its own
  characteristics (lifelink, CR 702.15b; deathtouch; infect; commander damage), and state-based actions run
  between the two resolutions, so the first copy's damage can remove a creature the second would have hit, and
  which source dealt it decides who gains life. Impact Tremors is the example: two of them still ask
  (`TestTwoImpactTremorsStillAsk`).
- **An effect that reads its trigger context.** Two copies in one batch can come from different events ("you
  gain life equal to that creature's toughness"). No primitive on the list reads the event.
- **A continuation closure** (`Scry.Then`), a `Build` fill-in (per-source `Params`, payload or label), a target
  or mode clause: each can differ per copy, or cannot be read.

**What is left, stated honestly.** `GainLife` passes its source on as the gain's attribution (CR 119.9: "whenever
a source causes [a player] to gain life"), and `Scry` / `Surveil` as the prompt's. So the two orders differ in
which of two objects with the same ability is named first on two otherwise identical events. And, as with
#1511, opponents get priority between the two resolutions (CR 117.3b), so they can respond with the first copy
resolved and the second waiting; because the copies are interchangeable, which one is waiting does not change
what a response can do. **Always ask** gives the choice back to anyone who wants it.

Only the existing identical skip (same source and label) still ignores the trigger context. That shape is
unchanged.

### Rejected

- **Widen by identity alone** (same oracle ID and label, no targets or modes). That is the shape #1511 rejected,
  for the reason it gave: a shared row says the closures are the same code, not that they commute. The class
  above is identity plus a check of what the effect reads.
- **Simulate both orders on a clone and compare.** Exact in principle, but token IDs, prompts, hidden zones and
  random effects make the two results different objects even when they are the same game, and it would cost a
  clone per batch.
- **Mark source-blind rows by hand in card files.** It would rot and could be wrong silently. The registry
  derives it from what the row declares, and a card file cannot set it.

### Tests

- `game/trigger_order_mode_test.go`: each mode on two different untargeted triggers (when_it_matters and always
  ask; never does not, and keeps the collected order); never on a targeted pair; APNAP across a `never` seat and
  a default seat; always on an all-prowess batch; restore from the old boolean, the snapshot round trip, undo, the
  refusals and the parser; two copies of a source-blind row (no prompt, collected order), of a row that is not
  (prompt), under always (prompt), and with a target, mode, payload, X, another row or no stamp on one copy
  (prompt).
- `cards/effects/source_blind_test.go`: the `Do` probe; the classification table (a gain, a draw and a token,
  scry with and without `Then`, a damage step, a hand-written closure, an empty `Do`, a target clause, a `Build`);
  the registry marks Soul Warden and not Impact Tremors; two Soul Wardens see a creature enter, go on the stack
  with no prompt and gain 2; two Impact Tremors still ask; under never they do not.
- `actions/trigger_order_preference_test.go`: the enum through `Dispatch`, the old boolean, both keys.
- `protocol/trigger_order_preference_view_test.go`: each seat sees only its own mode.
- Client: `settingsTriggerOrder.test.ts` (the migration, local and synced), `triggerOrderPref.test.ts` (the
  reconcile sends the enum, reads an older server's boolean, and retries a refused send).

## Amendment 2026-10-09 — independent triggers need no order (#2884) · Accepted · S60

Issue [#2884](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2884). Builds on the #1968 amendment above, whose
three modes and copies skip are unchanged.

### Owner report and decision (2026-10-09)

Vivi Ornitier ("put a +1/+1 counter on Vivi Ornitier and it deals 1 damage to each opponent") and Ugin, Eye of the
Storms ("exile up to one target permanent that's one or more colors") triggered off one spell, and the game asked
the owner to order them under **Ask only when the order matters**. The two effects cannot touch each other unless
Ugin targets Vivi. Decision: "when it matters" asks only when one trigger's result can change what another does.

### Decision

**In `when_it_matters` mode (and for a mode this binary does not know), a seat's batch drains without a prompt when
its items are pairwise independent** (`Game.triggersIndependentLocked`, `game/trigger_independence.go`), after the
existing skips. It goes on the stack in the order it was collected, like every skipped batch, and APNAP placement is
unchanged. `always` and `never` are unchanged.

**The read and write sets are declared data.** Each catalog row carries an engine-owned
`TriggeredAbility.Footprint`, a list of `FootprintStep`s that the registry derives as it files the definition
(`effects.classifyFootprint`, `cards/effects/footprint.go`), next to `SourceBlind`. The registry reads the steps of
an `effects.Do` through the probe #1968 added, and asks each step to declare itself (`footprinter`). A row gets a
footprint only when it has no `Build`, no "you may" (`OptionalPrompt`), no mode clause, no `TargetsFrom` clause,
and every step declares one. Otherwise the footprint is nil and the row's triggers keep asking. `Purpose` and
ADR 0142's declared answers are not used: they say what an ability is for, are declared by hand, and are never read
by the rules engine. A footprint is derived from the effect the engine runs.

Three primitives were added so that rows which were hand-written closures can be declared:

- `CounterOnThis{Kind, N}`: N counters on the item's source, only while it is on the battlefield.
- `DamageEachOpponent{N}`: the source deals N damage to each opponent, in one damage event (`damageToEachOpponent`).
- `ExileChosenTarget{}`: exile the first card among the item's targets that is still legal (CR 608.2b), the body
  `b27ExileChosenTarget` now calls.

Four cards moved onto them with no change in behaviour: Vivi Ornitier, Ugin, Eye of the Storms' battlefield
trigger, Guttersnipe and Firebrand Archer. Ugin's cast trigger keeps its `Build` (it fills in the caster as
controller), so it still asks: see the question below.

### Why independent items commute (CR 603.3b, 603.3d, 608.2)

CR 603.3b lets each player put their triggered abilities on the stack "in any order they choose". As in #1511 and
#1968, the engine picks the order only where every order gives the same game.

CR 603.3d says the rest of putting a triggered ability on the stack is the casting process of 601.2c–d, so each
item's targets are chosen as it goes on the stack and are fixed before any item resolves. The check runs at the
drain, after the last target has been chosen (the #1529 hold), so it reads the targets the items will resolve with.

CR 608.2 is what resolving reads. An item checks its targets' legality (608.2b), follows its instructions in order
(608.2c), and takes any information it needs from the game or from an object when the effect is applied (608.2h).
So an item's result is a function of the part of the game state it reads at its own resolution. If nothing item A
writes is read or written by item B, and the other way round, B reads the same state whether A resolved first or
not, and each writes the same things in either order. The two orders end in the same state.

Two things happen between the resolutions, and the check covers both:

- **State-based actions** are checked before a player receives priority (CR 117.3b, 704). The ones a footprint can
  cause are a player losing at 0 or less life (CR 104.3b, 704.5a) or after drawing from an empty library
  (CR 104.3c). The check works out which players the whole batch could eliminate (its total life loss against
  their life, its total draws against their library). A player who leaves the game takes what they own with them,
  and abilities they control on the stack cease to exist (CR 800.4a). So the batch asks if its controller could be
  eliminated, and a pair asks if one item could eliminate a player the other touches (a gain of life, a library,
  a target, or an object they own or control). Two losses of life on one player commute even then.
- **Abilities that trigger during a resolution** go on the stack before the next priority (the last sentences of
  CR 603.3b), above the items still waiting, so where they land depends on the order. The check asks whenever
  anything watches an event kind the batch causes, whether or not it would fire: a triggered ability on a
  permanent or an emblem, one that works from another zone, a delayed trigger or an "until" return, a replacement
  effect (they change the event itself), and speed's inherent trigger (CR 702.179d). Damage from a source with
  lifelink (CR 702.15b), infect, wither or toxic is not on the list at all.

### What counts as a read and a write

Objects are cards and permanents by instance ID; "you" is the item's controller.

| Step | Reads | Writes | Events |
| --- | --- | --- | --- |
| `GainLife` | | your life, up | life change |
| `DamageEachOpponent` | the source (whatever the damage tail reads of it: the permanent, its last-known record once it has left, nothing once it has moved on; with no lifelink, infect, wither or toxic) | each opponent's life, down | damage, life change |
| `DamageController` | the source, as for `DamageEachOpponent` | your life, down | damage, life change |
| `TargetPlayerLosesLife` | the targeted player | that player's life, down | life change |
| `CounterOnThis` | the source | the source, if on the battlefield | counter placed |
| `ExileChosenTarget` | the targets | each card target | zone move, leaves the battlefield, unattach |
| `DrawCards` | | your library and hand (and a loss on an empty library) | draw |
| `MillCards`, `Surveil` (no `Then`) | | your library and graveyard | mill or surveil, zone move (a surveil also emits mill for the cards it puts in the graveyard: #3013 sub-PR 1) |
| `Scry` (no `Then`) | | your library | scry |
| `GetEnergy` | | nothing another step reads (energy only adds up) | player counter placed |
| `CreateToken` | | nothing another step reads (a token whose template has no text) | token created, enters, zone move |
| `BecomeTheMonarch` | | the monarch | monarch changed |

Every chosen target is a read. A pair conflicts when:

- one writes an object the other reads or writes. A tie on one object always asks, whatever the two do to it: Ugin
  targeting Vivi while Vivi puts a counter on herself;
- both touch one player's library or graveyard, or both become the monarch;
- one gains a player life and the other makes them lose it, and that player could reach 0 in between;
- one could eliminate a player the other touches (above);
- one writes an object that shapes the rules the other resolves under. That is an object with a static ability, a
  replacement effect, a trigger doubler or suppressor, or a rules-bearing slot; one whose text the engine leaves to
  the table; one that is attached or has something attached; or one named by a delayed trigger, an "until" return,
  a continuing effect's duration, or another card's record (found by walking those records for its ID, so a
  record the check has never heard of still counts).

A token step is declared only for a template whose definition has no triggered ability, no static ability or
replacement effect and no rules-bearing slot.

**The board can make the whole check give up** (`triggerOrderBoardOpaqueLocked`): a permanent or emblem with a
rules-bearing slot ("can't gain life", "damage can't be prevented", a player's hexproof, "can't lose", targeting
restrictions; `cardDefFieldClass` classifies every `CardDef` slot, and a test fails on a new one), a permanent
whose text the engine leaves to the table, a state trigger (CR 603.8 reads the game state itself), a player
static, or a continuing effect that is more than a fixed change to the characteristics of the objects it locked
in (CR 611.2c): a prevention or replacement, a "can't", a doubling, or a rule read live.

**Unknown always asks:** a hand-written closure, a `Build` (since relaxed, see the note below), a count of the board, a "may", a mode clause or chosen
modes, a `TargetsFrom` clause, an item with a payload, X, a division or `Params` of its own, and any step not in the
table.

### What is still given up

- **A static ability whose condition reads what an item writes.** The check reads the abilities of the objects an
  item writes, not the conditions of every static on the board. A static on another permanent that turns on or off
  with a life total, a counter or a count of permanents, and that changes a characteristic another item reads (the
  damage source's lifelink, the color Ugin's target needs), could make the order matter. The rules-bearing slots
  and continuing effects above are covered; layer statics on uninvolved permanents are not.
- **Priority between the resolutions.** As in #1511 and #1968, opponents get priority between the items
  (CR 117.3b) and can respond with one resolved and the other waiting.
- **Which object did it, and when.** Two damage triggers on an opponent who dies after the first: the second deals
  no damage to them, so "dealt damage by this source this turn" differs between the orders. Two token makers give
  their tokens different timestamps. The board is otherwise the same.

**Always ask** gives the choice back to anyone who wants it.

### Question for the owner

Ugin, Eye of the Storms' cast trigger has a `Build` that only fills in the caster as the controller, so casting
Ugin with Vivi out still asks. The check could accept a `Build` whose item carries nothing the footprint does not
read (no `Params`, payload, X or division). Recommended: **(a) yes**, in a follow-up, since the built item is
inspected anyway. (b) Keep every `Build` as unknown.

### Tests

- `cards/effects/trigger_independence_2884_test.go`: the registry's footprints (Vivi, both Ugin rows, Guttersnipe,
  Firebrand Archer, Soul Warden, Impact Tremors, two probes) and what it refuses; Vivi and Ugin on another
  permanent (no prompt, collected order, both resolve); Ugin targeting Vivi (asks); Guttersnipe and Firebrand Archer
  (no prompt), with an Ajani's Pridemate on the board (asks), with a lifelink source (asks); Soul Warden and Essence
  Warden (no prompt) and with a Pridemate (asks); a token maker beside a creature count (asks) and beside damage
  (no prompt); damage that can eliminate the opponent whose permanent Ugin targets (asks); always ask on an
  independent pair (asks); APNAP through a JSON restore, with the active seat's independent pair held behind the
  other seat's prompt and placed below it in collected order.
- `game/trigger_independence_test.go`: every `CardDef` slot is classified, `defBearsRules`, the ID walk, and
  undescribed items still ask.

### Note (2026-10-09): a plain `Build` is accepted

The owner answered the question above with (a). A row with a `Build` fill-in now gets the footprint of its declared
`Effect` like any other row; the footprint never comes from the `Build`. At the check, an item such a row built is
accepted only when it is exactly what the footprint describes (`builtItemIsPlain`, `game/trigger_independence.go`).
It may set only the fields the engine stamps and the footprint reads: identity, kind, controller and owner, source,
label, the triggering event, the row stamp in `Params.Ability`, and targets from the row's declared target clause.
Any other field set, such as `Params`, a payload, X, a division or modes, keeps the prompt, and so does a new
`StackItem` field until it is added to that list. Ugin, Eye of the Storms' cast trigger moved onto
`Do(ExileChosenTarget{})`, so casting Ugin with Vivi out no longer asks unless Ugin targets Vivi. Tests:
`cards/effects/trigger_independence_built_test.go`.

## Amendment 2026-10-11 — the independence check, on the boards people play (#3013) · Accepted

Issue [#3013](https://github.com/krakenhavoc/cmd_and_ctrl/issues/3013). Builds on the #1511, #1968 and #2884
amendments above. **Accepted on 2026-10-11** with the owner's answers below. The sub-PRs at the end implement
it, and #3013 stays open until they land.

### Owner decisions (2026-10-11)

1. **The direction:** approved. Widen #2884 with the changes under *Recommendation*. Option (b), engine-owned
   commuting classes, is rejected.
2. **Migration:** all of the one-sentence backlog (about 94 cards), in batches of about 25.
3. **Watchers and opaque boards:** no change for now. The rule is revisited once sub-PR 1's counter shows how
   often each reason fires.
4. **"Use this order again"** (c2): yes, as its own issue, which the owner files.
5. **The prompt says why it asked:** yes, as its own issue, which the owner files.

### The report

The owner was asked to order two triggers whose order cannot change anything. Both fire when another Elf enters
under their controller:

- **Marwyn, the Nurturer:** "Whenever another Elf you control enters, put a +1/+1 counter on Marwyn."
- **Wolverine Riders:** "Whenever another Elf you control enters, you gain life equal to its toughness."

The counter goes on Marwyn and the life is read off the entering Elf. Every order ends with the same board and
the same life total.

### Why it still asks

The issue says the skip covers only prowess (`StackItem.Commutes`). That was true after #1511. Since then
#1968 added copies of one source-blind row and #2884 added pairwise independence from declared footprints,
which is the "declared effect footprints" direction the issue asks for. It runs in **Ask only when the order
matters**, the default. It still asks here because neither row has a footprint:

- **Marwyn's row is a hand-written closure** (`AddCounter{Target: item.SourceCardID, …}.Apply`). The registry
  can read only an `effects.Do` of primitives that declare a step, so the row has no footprint. Its effect is
  exactly `Do(CounterOnThis{Kind: "+1/+1", N: 1})`, which does have one.
- **Wolverine Riders' row is a closure too** (`b20GainLifeEqualToToughnessEffect`), behind a `Build` that stamps
  `Params.Amount` (the toughness at trigger time, kept as a fallback in case the Elf leaves). No step in the
  vocabulary can say "an amount read off the trigger's subject". Also, an item with `Params` set is never plain
  (`builtItemIsPlain`).

So the theory is not missing anything. The gap is coverage: the check can describe only a few of the rows a
real board puts in a batch.

### How common these batches are

Counted on `develop` at `ab916eef6` (2026-10-11). A throwaway test walked `effects.All()`, ran each triggered
row through `footprintOfRow`, and matched the card's oracle text from the Scryfall dump. The test was not
committed, and the figures are approximate where they rely on regexes.

| Measured | Count |
|---|---:|
| Triggered rows in the catalog | 2,792 |
| — with a footprint | 502 (18%) |
| — a hand-written closure | 1,866 (67%) |
| — "you may" / modes / a `TargetsFrom` clause / a state trigger | 175 / 40 / 30 / 50 |
| — an `effects.Do` with a step outside the vocabulary | 129 |
| Rows that watch `EventETB` | 976 (35% of all rows) |
| — with a footprint | 275 (28%) |
| Cards that print "Whenever another … enters" or "one or more other … enter" | 63 |
| — their rows: footprint / closure / may / modes | 23 / 46 / 6 / 3 |
| Cards whose every trigger line is a one-sentence shape the vocabulary has or is one step from | 230 |
| — with no hand-written closure / with at least one | 136 / 94 |

The one-sentence lines on cards that are not yet footprinted include 39 that put a +1/+1 counter on the source
(none footprinted), 26 drains ("each opponent loses N life", none: no step loses life), 43 draws, 43 tokens, 14
fixed gains and 7 "gain life equal to".

What that means at a Commander table:

- **The owner's board makes this batch all the time.** Wolverine Riders makes an Elf at the beginning of *each*
  upkeep, so at a four-seat table the prompt comes four times a round before the owner casts a single Elf, and
  once more for each Elf they cast.
- **"Another creature enters" payoffs are a staple.** A deck with two of them makes a batch of two each time a
  creature or token enters. If a batch pairs two ETB rows at random from the catalog, both have footprints
  about 8% of the time (0.28²). That's a rough figure, but it explains why the #2884 skip rarely fires.
- **Not measured: the other reasons the check asks.** Even with every row described, the check asks when
  anything at the table watches an event kind the batch causes (36 catalog rows watch a life change and 21 a
  counter placement, any player's included). It also gives up on an opaque board: a permanent whose text the
  engine leaves to the table, or a rules-bearing slot. How often each reason fires in real games is unknown,
  so sub-PR 1 counts it.

### Options

#### (a) Declared effect footprints

This is #2884's mechanism, already Accepted. Its vocabulary matches the one the issue sketches:
`CounterOnThis` is "counters on its own source", `GainLife` is the controller's life, and `CreateToken` is a
token creation. Two items conflict when one writes what the other reads or writes
(`accessesConflictLocked`). The issue's sub-questions, answered for it:

- **How the declarations stay honest.** A footprint is not declared by hand. The registry derives it from the
  effect the engine runs (`classifyFootprint`), and it overwrites anything a card file sets. So a footprint
  can't drift from its card's code. It can be wrong in two ways only:
  1. A primitive's `footprint()` misdescribes its own `Apply`. Today nothing checks this. Sub-PR 1 adds a
     conformance test.
  2. The card's code misreads the printed text. That is a card bug, and every reader of the card inherits it,
     not just this one. `TestAbilitiesMatchOracleText` and the card's own tests are the existing guards.

  Coverage is a separate question from honesty. A row left without a footprint only costs a click. Sub-PR 1
  adds a shrink-only audit over the oracle fixtures, so the uncovered list can only get shorter.
- **Events the effects emit.** Each step declares the event kinds it causes (`addFootprintStepLocked`). If
  anything at the table watches one of them, the batch asks (`somethingReactsLocked`): a triggered ability on a
  permanent or emblem, one in another zone, a delayed trigger, a replacement, or speed's inherent trigger. An
  Ajani's Pridemate on any side keeps a life-gain batch asking. A "whenever one or more +1/+1 counters are put"
  watcher, or a counter replacement such as Hardened Scales, keeps a counter batch asking. #2884's tests pin
  the Pridemate case.
- **What the skip gives up when opponents respond.** Opponents get priority between the resolutions
  (CR 117.3b). The order decides what they see when they respond:
  - **Marwyn and Riders:** whether Marwyn is already bigger, or the life already gained.
  - **Prowess and Monastery Mentor's token trigger:** with the token first, a one-damage sweep cast between
    the two kills the new Monk. With the pump first, the Monk isn't there yet.

  A skipped batch goes on in collected order. **Always ask** gives the choice back.
- **#1530's "always ask me".** It shipped (#2334), and #1968 turned it into three modes. The widening proposed
  here applies only under **Ask only when the order matters**. **Always ask** and **Never ask** don't change.
  Nothing new needs to ship alongside it.

#### (b) Narrower engine-owned classes

Each class is argued pairwise, the way #1511 argued prowess. The classes:

- **P:** prowess.
- **C:** a +1/+1 counter on its own source.
- **G:** gain N life, with N fixed when the ability triggers.
- **G′:** gain life equal to a characteristic of the trigger's subject. This is what Wolverine Riders actually
  is.

| Pair | Commute? |
|---|---|
| P × P | Yes (#1511). |
| P × C | Yes. On different objects they don't touch. On the same object, the pump and the counter both add to its power and toughness, so the result is the same. |
| P × G, C × G | Yes, provided nothing watches the counter or the life change. |
| C × C | Yes on different sources, again provided nothing watches counter placement. |
| G × G | Yes. Gains add, and a gain can't eliminate anyone. "Can't gain life" stops both in either order. |
| G′ × G′ | Yes. Each reads its own subject. |
| G′ × C | **No, when the subject is C's source.** Ghostly Flicker on Marwyn and another Elf with Riders out: Riders triggers for both Elves and Marwyn for the other one. Riders' trigger for Marwyn gains 1 if it resolves before Marwyn's counter and 2 after. |
| G′ × P | Same rule as G′ × C. In practice it's rare, because a cast and an entry are seldom one batch. |

Why it is rejected:

1. **The owner's example isn't in class G.** Riders reads the Elf's toughness when its ability resolves (CR
   608.2h). Fixing it at trigger time would change the card: an opponent's −2/−2 on the Elf in response would be
   ignored.
2. **G′ needs a check per instance, not per class.** It commutes with C except when the subject is C's source.
   Telling those cases apart means comparing object IDs, and that is (a).
3. **Every pair says "provided nothing watches".** So each class would still need the reactor, opacity and
   elimination checks that #2884 already runs. The classes would rebuild (a), cover less, and need a new
   recorded argument for every member.

#### (c) Other directions found

- **c1. Reaction-aware.** Two ways a watcher could stop forcing the prompt:
  - It would not fire on the events this batch makes (an opponent's Pridemate watches *its controller's*
    gains).
  - Its own trigger has a footprint, and that footprint is independent of the rest of the batch.

  The first needs `AppliesTo` asked about events that have not happened yet, against a board the batch is
  changing. The second needs the check to recurse. Both are worth doing only if sub-PR 1 shows reactors are a
  common reason. **Deferred.**
- **c2. "Use this order again."** A per-seat standing answer, keyed by the batch's multiset of `AbilityRef`s
  and applied to the next batch with the same rows. This doesn't rely on the triggers commuting: the order is
  the player's own choice, which CR 603.3b leaves to them. It also covers batches where order *does* matter
  (Caldera Pyremaw with prowess). It's orthogonal to this amendment, and gets an issue if the owner wants it.
- **c3. Simulate both orders on a clone.** Rejected by #1968 (token IDs, prompts, hidden zones, randomness, and
  a clone per batch). Nothing has changed since.

### Recommendation

**(a): no new mechanism. Widen #2884's reach** with three vocabulary additions, one hardening fix and a
migration. The rules the check applies don't change.

1. **An amount read off the trigger's subject.** A step `GainLifeEqualToSubject{Stat}` (toughness first; the
   power variant comes when a card needs it).
   - It reads the subject through `PermanentForEffect` (Decision 13): the live permanent while it's on the
     battlefield, its last-known information once it has left. So it needs no `Build` and no `Params.Amount`.
   - Its footprint is `FootprintGainLife` plus a new `AmountFromSubject` flag. The check turns the flag into a
     read of `Trigger.Event.CardID` while that object is on the battlefield. Last-known information is frozen,
     so a subject that has left is not a read.
2. **Life loss for each opponent.** A step `EachOpponentLosesLife{N}`, the drain. It writes each opponent's life
   down, adds N to `lifeLoss` for the elimination check, and emits a life change. It doesn't name a source as
   the cause of the loss, so it has no lifelink question.
3. **A footprint for the engine's keyword triggers, starting with prowess.** The prowess trigger reads and writes
   its source (a +1/+1 until end of turn) and emits nothing.
   - The footprint comes from a table in `game` keyed by stack body (`"prowess/pump"`). `triggerAccessLocked`
     looks there for a keyed item, as it looks up the catalog row for a stamped one.
   - The `Commutes` skip stays as it is: it reads no board, so an all-prowess batch keeps skipping on an opaque
     board.
   - Monastery Mentor's and Sokka, Tenacious Tactician's token rows already have footprints. This closes
     #1530 item 1.
4. **Hardening.** `tokenTemplateInert` reads only a template's `Triggered`. A template whose keywords make
   keyword triggers that watch an event the batch causes would slip through (evolve watches entering). No
   catalogued token has evolve today. The check should refuse such a template anyway, with a test.
5. **Migration.** Move one-sentence closures onto `Do` primitives that already declare a step, starting with
   Marwyn (`Do(CounterOnThis{"+1/+1", 1})`) and the three cards on the `b20` body (Trostani, Selesnya's Voice;
   Verdant Sun's Avatar; Wolverine Riders). The 94 cards in the census are the backlog.

**The owner's pair under the existing rules, once 1 and 5 land:**

- **Marwyn** reads and writes Marwyn, and emits a counter placement.
- **Riders** reads the entering Elf, writes its controller's life upward, and emits a life change.

They conflict only when the Elf *is* Marwyn, which is the Ghostly Flicker case above, and the check correctly
asks then. Otherwise the batch goes on with no prompt, unless something at the table watches counters or life
or the board is opaque.

### What is still given up

The #2884 list is unchanged: statics whose condition reads what an item writes, priority between resolutions,
and "which object did it, and when". For this amendment's new cases:

- **Opponents respond between resolutions** (see the Mentor example above).
- **A life gain can flip a threshold static during the window.** For example, "as long as you have 30 or more
  life" can turn on between the two resolutions. The final state is the same.

**Always ask** gives the choice back.

### Snapshot, undo, wire and bot

- **Footprints are catalog data.** The registry derives them at registration, and game state never holds one.
  Prowess's footprint is an engine table. So there's no snapshot field, no `Clone` change, no shape bump and no
  new route in `closure_fields.txt`.
- **A migrated row keeps its label and its slot**, so a queued or stacked item still restores onto the same row
  (ADR 0041 P9). A Riders item that an older binary queued carries `Params.Amount`:
  - The new effect still accepts it, using it as the fallback.
  - `builtItemIsPlain` refuses it, so that batch asks. That's the safe direction.
- **Undo** restores the state from before the drain, and the drain decides again from the same inputs.
- **Wire and bot are unchanged.** A skipped prompt is never queued, as #1511 pinned for the bot. The optional
  "why it asked" line below would be an additive wire field.

### Sub-PRs

1. **Guards and measurement. No behaviour change.**
   - `cards/effects/footprint_conformance_test.go` covers every type that implements `footprinter`; a new type
     without a case fails. Each one resolves on a fixture board with an event recorder and a before-and-after
     diff of players and objects. The test fails if a step changes anything, or emits an event kind, outside
     what `addFootprintStepLocked` declares for it.
   - `cards/coverage/trigger_footprint_audit_test.go` reads `testdata/oracle/`, the Scryfall projection that CI
     already holds and `TestOracleFixtureIsCurrent` refreshes nightly against the dump.
     - It lists the catalogued cards that have a one-sentence trigger line in the vocabulary's shapes and a row
       with no footprint.
     - It compares that list with `testdata/unfootprinted_trigger_lines.txt`, which may only shrink, like
       `TestLegacyTriggerBuildsOnlyShrink`. The update flag never adds a line.
   - **Measuring the reasons.** `triggersIndependentLocked` returns why it asked: an undescribed row, a
     reactor, an opaque board, an object tie, a library, an elimination or the monarch. A closed-label counter
     records it (`cmdctrl_trigger_order_prompts_total{reason}`, ADR 0123).
2. **The owner's example.**
   - The changes: `GainLifeEqualToSubject` and `AmountFromSubject`; Marwyn moves onto `CounterOnThis`; the three
     `b20` cards move onto the new step.
   - New tests:
     - Riders' upkeep Elf and a cast Elf go on with no prompt.
     - A Pridemate at the table asks.
     - Marwyn and another Elf entering together under Riders asks.
     - An Elf that left before resolution gives its last-known toughness.
     - An older item carrying `Params.Amount` resolves as before and asks.
     - Always ask and never ask behave as before.
   - The audit list shrinks.
3. **Prowess.**
   - The changes: the keyed-body footprint table, and the `tokenTemplateInert` keyword fix.
   - New tests:
     - A Mentor board and a Sokka board cast a noncreature spell with no prompt.
     - A Mentor board with an ETB watcher asks.
     - Prowess plus Caldera Pyremaw still asks (Pyremaw is a closure, and described, it would tie on the
       source).
     - An evolve token template is refused.
   - This closes #1530, since its item 2 shipped already.
4. **Then: the drain step and the migrations.** `EachOpponentLosesLife`, then the census backlog by shape in
   batches of about 25 cards (counters on the source, drains, draws, tokens, fixed gains). Card tests stay
   unchanged and each PR shrinks the audit list. These are `tier:2` card work.

c1 and c2 are not on this list. Each is decided on sub-PR 1's data, or filed as its own issue.

### Questions for the owner

Answered on 2026-10-11: see *Owner decisions* at the top of this amendment.

1. **The direction.** Recommended: (a), widening #2884 with the four changes above, and (b) rejected.
2. **How much to migrate.** (a) The whole one-sentence backlog (94 cards). (b) Only cards in the decks the table
   plays (the curated decks and saved libraries), with the rest as they're touched. Recommended: **(a)**, since
   each batch is mechanical and the audit pins the list.
3. **Reactors and opaque boards.** An opponent's Pridemate, or one permanent the engine leaves to the table,
   keeps a batch asking. (a) Keep that until sub-PR 1's counter shows how often each reason fires, then decide
   on c1 and on narrowing the opacity rule. (b) Start c1 now. Recommended: **(a)**.
4. **"Use this order again"** (c2): file it as its own issue? Recommended: yes, as a `tier:3-design`.
5. **Say why the prompt appeared.** Should the `trigger_order` prompt show the reason, for example "Ajani's
   Pridemate reacts to life gain"? That's additive on the wire, plus a client line. Recommended: yes, after
   sub-PR 1, since it uses the same reason value.

### Note (2026-10-11): sub-PR 1, guards and measurement

- **Reasons.** `triggerOrderAskLocked` returns why a seat is asked (`game.TriggerOrderReason`): `always`,
  `undescribed`, `board_opaque`, `reactor`, `ripple`, `elimination`, `object_tie`, `rules`, `library` or
  `monarch`. The reason is the first conflict the check finds, and it never changes whether the seat is
  asked. The drain counts each prompt once, as it is queued, in `cmdctrl_trigger_order_prompts_total{reason}`
  (ADR 0123). A held drain passes the boundary again until the prompt is answered, and those passes don't
  count again.
- **Conformance.** `cards/effects/footprint_conformance_test.go` resolves every primitive that declares a step,
  on a real board. It fails on any player, object or event kind the step touches outside its declaration
  (`game.FootprintDeclarationForTest`, the check's own reading). A new primitive without a case fails. The
  test found one gap on its first run. A surveil's graveyard leg emits `EventMill` per card, as an ordinary
  mill does, and the step did not declare it. So a watcher of milling alone (Colossal Grave-Reaver) did not
  keep a surveil batch asking. The step now declares it, which only adds prompts.
- **Coverage.** `cards/coverage/trigger_footprint_audit_test.go` reads the oracle fixtures. It lists a
  catalogued card when it prints more one-sentence trigger lines of a shape the vocabulary has, or is one
  primitive away from, than it has rows with a footprint. Its shapes are wider than the census above
  (energy, the monarch, damage to each opponent, and any count written as a digit), so it lists 157 cards
  where the census found 94. The list is `cards/coverage/testdata/unfootprinted_trigger_lines.txt` and only
  shrinks. Sub-PRs 2 and 4 work through it.

### Note (2026-10-11): sub-PR 2, the owner's example

- **The step.** `GainLifeEqualToSubject{Stat: SubjectToughness}` reads the trigger's subject through
  `ctx.TriggeringPermanent` (Decision 13). That is the permanent as it is now while the object is on the
  battlefield, and as it last existed there once it has left. An item that a binary from before this change
  queued carries `Params.Amount`, which is used only when the subject has no record. Such an item is never
  plain, so its batch asks.
  - Its footprint is `FootprintGainLife` with `AmountFromSubject`. The check counts the subject as read while
    it is on the battlefield.
  - A zero or negative toughness gains nothing. The old body passed a negative toughness to the life change,
    which made it a loss.
- **The cards.**
  - Wolverine Riders, Trostani, Selesnya's Voice, Verdant Sun's Avatar and Righteous Valkyrie use the step.
    The `b20` body and Valkyrie's copy of it are gone.
  - Marwyn, the Nurturer is `Do(CounterOnThis{"+1/+1", 1})`.
  - Every row keeps its label, so a queued item restores onto the same row.
  - Five lines leave the audit list.
- **A rule the proposal did not have: a read through the layers.** An amount equal to a creature's toughness is
  the output of every static that applies to that creature. Another item in the batch can change what such a
  static reads: a counter, a creature entering, a life total for Righteous Valkyrie's "+2/+2 while you have 7
  more life". So the order can show although no object is shared. Example: Valkyrie and Trostani both gain
  for one Angel, and the first gain switches on the anthem that the second gain reads. So a subject read
  (`triggerAccess.charReads`) conflicts with any other item that changes game state when the board has a
  static that can change power or toughness: layer 7, a copy, or an ability removal (`layerStaticsLocked`).
  - The one exception: an item that only moves life totals passes unless one of those statics declares
    `DependsOnLifeTotal`. That is the layer engine's own contract for what such a static reads.
  - The reason is `characteristic`.
  - The cost: an Elf lord such as Elvish Archdruid keeps the Marwyn and Riders batch asking, although its
    output cannot change there. The check can't see what a static reads. If sub-PR 1's counter shows
    `characteristic` is common, a static that declares it reads nothing the batch writes is the next step.
- **Still not covered (unchanged).** Two triggers from one source with one label are skipped by sub-PR 8's
  identical rule, which has never read the trigger context. So two Righteous Valkyrie gains for two creatures
  entering together are auto-ordered, even across her +7 line.

### Note (2026-10-11): sub-PR 3, prowess

- **The footprint.** `keyedBodyFootprints` (`game/trigger_independence.go`) declares the footprint of an engine
  keyword trigger by its stack body. Prowess (`"prowess/pump"`) is its only entry: one `FootprintPumpSource`
  step. It reads its source, writes it while it is on the battlefield, and emits nothing.
  - `triggerAccessLocked` looks a keyed item up there, as it looks a stamped item's row up in the catalog. It
    accepts the item only when it is exactly what the prowess `Build` makes: no targets, modes, `Params`,
    payload, X or division, and no field outside `builtItemPlainFields`. `Commutes` joined that list, since it
    says how a batch may be ordered and changes nothing the item does.
  - The `Commutes` skip is unchanged and runs first, so an all-prowess batch still skips on an opaque board.
  - `game/trigger_footprint_keyed_test.go` is the table's conformance test. It resolves each body's real item
    and fails on any event, any player or object change, or any continuing effect outside the declaration. A
    body without a case fails.
- **The boards.** A Monastery Mentor board and a Sokka, Tenacious Tactician board cast a noncreature spell
  with no prompt, and so does the next spell, with the new token's prowess in the batch. #1530 item 1 is
  closed.
- **Two rules the proposal did not have.**
  1. **The printed-keyword static is not a rule the object shapes.** The registry turns `PrintedKeywords` into
     one self-only layer-6 static, so every catalog creature with a printed keyword had a `Static` slot, and
     `objectInertLocked` called it rules-bearing. Writing Monastery Mentor (printed prowess) therefore set
     `rules`. Such a row applies the object's own printed keywords to the object and reads nothing, so
     changing the object can't change what it does to anything else. The registry now marks that row
     (`StaticAbility.PrintedKeywordRow`, engine-owned: a card file's mark is cleared), and `defBearsRules`
     ignores it. This also applies to `CounterOnThis` and `ExileChosenTarget` writes on such creatures, which
     now pass where they used to ask under `rules`.
  2. **A pump reaches past its object only through what the layers compute.** A pump changes only its
     object's power and toughness, never its zone, counters or attachments. So a static on the pumped object
     can change only what the layers compute for other objects. Sokka's grants are such statics. A pump on an
     object that bears rules therefore sets `pumpRules`, not `rules`. `pumpRules` conflicts only with an item
     that reads through the layers: an amount off the subject (`charReads`), a damage source's lifelink,
     infect, wither or toxic, or a chosen target's legality (`traitReads`). The reason is `rules`. So Sokka's
     pump beside Firebrand Archer asks, and Mentor's doesn't.
     - Given up: a static on the pumped object that reads its power and *grants a triggered ability* to
       something, which would then watch the rest of the batch. This is the #2884 "static whose condition reads
       what an item writes" case, extended from other permanents' statics to the pumped object's own.
- **Hardening: a token's keyword triggers.** `tokenTemplateInert` read only a template's catalog `Triggered`.
  A token step now carries the template's keywords (`FootprintStep.TokenKeywords`), and the check reads the
  keyword triggers they make (`tokenKeywordWatches`, through `keywordTriggersFor`). If one of them watches an
  event kind the batch causes, the batch asks with the reason `reactor`. An evolve token beside another token
  maker asks. A Monk with prowess doesn't, because prowess watches a cast and no step casts. No catalogued
  token has evolve today. A keyword a static would *grant* the token once it enters is not read, which is the
  same given-up case as above.
- **Unchanged, by the owner's decisions.** Watchers still force the prompt. Ty Lee, Chi Blocker's own "when
  this enters" keeps Sokka's batch asking (`reactor`), as an ETB watcher such as Soul Warden keeps Mentor's.
  **Always ask** and **Never ask** behave as before. Caldera Pyremaw beside prowess still asks
  (`undescribed`).
- **Tests.** `cards/effects/trigger_independence_prowess_test.go` covers the keyed footprint, the Mentor and
  Sokka boards over two spells, the ETB watcher, Ty Lee, Pyremaw, Sokka's pump beside damage and Mentor's,
  always ask, the evolve and Monk tokens, and the registry's printed-keyword mark. In `game`:
  `trigger_footprint_keyed_test.go` (keyed conformance, `tokenKeywordWatches`, `defBearsRules` on the
  printed-keyword row). `prowess_order_test.go`'s "Mentor still prompts" test is gone.

### Note (2026-10-11): sub-PR 4, the drain and the first migrations

- **The step.** `EachOpponentLosesLife{N}` is "each opponent loses N life": the item's source is passed to the life
  change as its attribution (as `GainLife` does) and nothing else reads it.
  - Its footprint, `FootprintLoseLifeEachOpponent`, reads no object. It writes every opponent still in the game
    down, adds N to their `lifeLoss` for the elimination check, and emits a life change. It is not damage, so it
    has no lifelink, infect, wither or toxic question.
  - A drain is `Do(EachOpponentLosesLife{N: 1}, GainLife{Amount: 1})`. The two steps run in that order, as the
    hand-written bodies did. The step is not on the source-blind list, since a replacement of life changes could
    read the attribution.
  - `footprint_conformance_test.go` has its case.
- **Batch 1, the drains.** 24 cards move onto it with their labels and trigger conditions unchanged: Ayara, First of
  Locthwain; Bastion of Remembrance; Bontu's Monument; Cauldron Familiar; Cauldron of Essence; Cliffhaven Vampire;
  Consuming Sepulcher; Corpse Knight; Cruel Celebrant; Elas il-Kor, Sadistic Pilgrim; Funeral Room; Gixian
  Puppeteer; Kardur, Doomscourge; Marauding Blight-Priest; Marionette Apprentice; Mirkwood Bats; Nadier's Nightblade;
  Obyra, Dreaming Duelist; Plague Belcher; Poison-Tip Archer; Psychosis Crawler; Sanctum Seeker; Wayward Servant;
  Zulaport Cutthroat.
- **Left on the list.** Indulging Patrician and Lunar Convocation check "you gained life this turn" as they resolve
  (an intervening "if"), which no step expresses yet.
- **Batch 2, counters on the source.** 33 cards move onto `Do(CounterOnThis{Kind: "+1/+1", N: 1})` with their
  labels and conditions unchanged: Ajani's Pridemate; Animar, Soul of Elements; Brineborn Cutthroat; Champion of
  Lambholt; Champion of the Perished; Chandra's Emberling; Chasm Skulker; Danitha, Spear of Agony; Feral Ghoul;
  Frenzied Raider; Honored Dreyleader (its second row); Idol of False Gods; Inspired Tethermage; Juri, Master of
  the Revue; K'rrik, Son of Yawgmoth; Laelia, the Blade Reforged; Managorger Hydra; Massacre Girl, Most Wanted;
  Murktide Regent; Nesting Dovehawk; Orca, Siege Demon; Ravenous Squirrel; Stalwarts of Osgiliath; Toothy,
  Imaginary Friend; Unflinching Hortimancer; Vadrik, Astral Archmage; Valley Mightcaller; Vengeful Warchief;
  Vincent, Vengeful Atoner; Wildwood Scourge; Yahenni, Undying Partisan; Yoshimaru, Ever Faithful; Youthful
  Valkyrie.
  - **One difference.** Some of the old closures (Animar, Brineborn Cutthroat, Chandra's Emberling, Chasm Skulker,
    Danitha, Frenzied Raider, Inspired Tethermage, Massacre Girl, Nesting Dovehawk, Toothy, Valley Mightcaller,
    Yahenni, Yoshimaru) had no "still on the battlefield" check, so a source that had gone to the graveyard in
    response still received the counter. `CounterOnThis` puts nothing on a source that has left, as the printed
    "this creature" does (CR 400.7), so this is a fix, not a loss.
  - **Left on the list.** Edgar, Moonlit Sovereign (re-checks "you cast no spells this turn" as it resolves),
    Mausoleum Harpy (re-checks the city's blessing) and Runaway Steam-Kin (re-checks fewer than three counters)
    all have an intervening "if" that no step expresses. Rapacious Guest, Surly Badgersaur and Titanbones,
    Towering Heart have a second shape on the same card and are in a later batch.
- **Batch 3, damage to each opponent.** 23 cards move onto `Do(DamageEachOpponent{N})`, which already had a
  footprint, so no new step: Agate Instigator; Black Waltz No. 3; Brimstone Vandal; Coruscation Mage;
  Electrostatic Field; Erebor Flamesmith; Fiery Inscription; Firespitter Whelp; General Kreat, the Boltbringer;
  Glint-Horn Buccaneer; Impact Tremors; Kessig Flamebreather; Lambholt Raconteur and Lambholt Ravager;
  Molten Gatekeeper; Purphoros, God of the Forge; Reckless Fireweaver; Refraction Elemental; Syr Konrad, the Grim;
  Tinybones, Pocket Nuisance; Unstable Amulet; Warleader's Call; Weftstalker Ardent. Labels and conditions are
  unchanged.
  - **A test changed meaning.** `TestTwoImpactTremorsStillAsk` pinned that two Impact Tremors ask, because their
    row was a closure and is not source-blind. With a footprint each reads only its own source and lowers the
    opponents' life, which commutes, so the batch now goes on with no prompt
    (`TestTwoImpactTremorsSkipThePromptByTheirFootprint`). The registry test's Impact Tremors case now expects the
    damage footprint.
  - **Left on the list.** Lux Artillery: its 10 damage re-checks "30 or more counters" as it resolves
    (an intervening "if").
- **Batch 4, token makers.** 17 cards move onto `Do(CreateToken{...})`, `Do(CounterOnThis{...})` or `Do(MillCards{...})`
  with labels and conditions unchanged: Arahbo, the First Fang; Autarch Mammoth; Beetleback Chief; Bridled Bighorn;
  Cosmium Kiln; Desolation Twin; Elanor Gardner; Gilded Ghoda; Lossarnach Captain; On Wings of Gold; Open the
  Graves; Rapacious Dragon; Restless Anchorage; Sidisi, Brood Tyrant; and the counter rows of Rapacious Guest, Surly
  Badgersaur and Titanbones, Towering Heart, which finish those cards.
  - **No new footprint.** `CreateToken` already declares what a token entering does: it emits token created, enters
    and zone move, so any permanent on the battlefield that watches entering (an ETB watcher, a replacement that
    watches the event) keeps the batch asking with the reason `reactor`. A token whose template has a trigger,
    static, replacement or rules-bearing slot is refused, and an evolve-style keyword trigger on it is read too.
    `trigger_independence_tokens_test.go` pins a Zombie beside a drain skipping, and the same pair asking beside
    Impact Tremors.
  - **Copies of one maker.** Two sources with the same label (two Open the Graves) were already auto-ordered by the
    source-blind rule (#1968), which `CreateToken` is on the list for. That rule never read the board, so a migrated
    token maker joins it. It needs no order because the copies make the same token.
  - **Left on the list.** Tapped tokens (`CreateTokenAdvanced` has no footprint step): Alchemist's Talent, Diregraf
    Colossus, Don Andres, Nuka-Cola Vending Machine, Overseer of the Damned, Tormod, the Desecrator. Resolution-time
    re-checks (intervening "if"): Crested Sunmare, Field of the Dead, Keeper of the Accord, Ginger, Queen of Sweets,
    Faramir, Field Commander (wraps its draw). Counted or X amounts: Arboreal Alliance, Cadira, Caller of the Small.
- **Batch 5, draws.** 11 cards move onto `Do(DrawCards{N})`, with labels and conditions unchanged: Eternal of Harsh
  Truths; Frostbite Pyromental; Guidelight Matrix; High-Society Hunter; Ichor Wellspring; Ingenious Infiltrator;
  Llanowar Visionary; Seafloor Oracle; Vanquisher's Banner; Vedalken Archmage; Way of the Mind Sculptor.
  - **No new footprint.** `FootprintDraw` already marks the controller's library as touched (so a draw conflicts with
    a scry, a surveil, a mill or another draw of the same player, reason `library`), counts the draws for the empty
    library check, and emits a draw. A "whenever you draw" watcher on the board keeps the batch asking (`reactor`).
    `trigger_independence_draws_test.go` pins a draw beside a drain skipping, a draw beside a scry asking
    (`library`), and a draw beside Chasm Skulker asking (`reactor`).
  - **Eternal of Harsh Truths** builds its row with `WhenAttacksAndIsNotBlockedEffect`, whose callback gets the
    defending player. This payoff does not use it, so the row's `Effect` is replaced with the `Do` after the
    constructor builds it.
  - **Left on the list (intervening "if", re-checked as the ability resolves):** Agent of Treachery (three
    permanents you don't own), Beastbond Outcaster, Colossal Majesty and Garruk's Uprising (a creature with power 4
    or greater), Bugenhagen, Wise Elder (power 7), Deadeye Brawler (the city's blessing), Padeem, Consul of
    Innovation (the greatest artifact), Satoru, the Infiltrator (nothing cast with mana in the batch), The Gaffer
    (3 life gained this turn).
- **Batch 6, the rest that can be expressed.** 20 cards, and three steps' reach widened. Each change has a
  conformance case (`footprint_conformance_test.go` now keys a variant as `<Type>:<variant>`) and a skip and an
  ask test (`trigger_independence_final_test.go`).
  - **Gain life** (`Do(GainLife)`): Bishop of Wings (both rows, its Spirit too); Distinguished Conjurer; Glowing One;
    Interplanar Beacon; Lifecreed Duo; Merchant Ship (the row's `Effect` is replaced after its constructor builds it,
    as for Eternal of Harsh Truths); Nyx-Fleece Ram.
  - **Mill, scry, surveil:** Cephalid Illusionist; Hermes, Overseer of Elpis (scry and Bird); Lazav, the
    Multifarious; Restless Spire; Thassa, God of the Sea.
  - **Energy:** Decoction Module (`Do(GetEnergy)`). The old body passed no placer to the counter replacement window;
    `GetEnergy` names the controller, as CR 122.1 says the player getting energy does. Only a replacement that reads
    the placer can tell, and any such replacement on the board already makes the batch ask.
  - **Power variant.** `GainLifeEqualToSubject{Stat: SubjectPower}` is the same step as the toughness one (the
    footprint doesn't name the stat), for Conclave Mentor's death trigger. The subject is the Mentor itself, read as it
    last existed.
  - **Tapped tokens.** `CreateTokenAdvanced` declares the `FootprintCreateToken` step when its spec only sets
    `EntersTapped` (no counters, no granted keywords, the controller's own). Entering tapped changes only the new
    token's own state and emits no event, which the conformance case confirms. Alchemist's Talent, Diregraf Colossus,
    Don Andres (already a `Do`), Nuka-Cola Vending Machine, Overseer of the Damned and Tormod, the Desecrator use it.
    Boards with a permanent that watches an entering object, a zone move or a token still ask: Tormod beside On Wings
    of Gold asks (both watch zone moves), as do Overseer, Talent and Colossus (their own entry rows or replacement).

### Closing note (2026-10-11): what stays on the ratchet, and why

The audit's list holds 24 cards. Each is an exception, grouped here by the reason no footprint is declared. The
list is the testable record of this table, and `TestOneSentenceTriggersDeclareFootprints` keeps it from growing.
Every one of these keeps the CR 603.3b prompt when its trigger is in a batch, which is the safe direction.

**Intervening "if" re-checked as the ability resolves (CR 603.4).** The row's effect first reads game state and does
nothing if the condition is false, so its footprint would have to say that it reads that state. The check has no way
to say so today, and the effect can't be a bare `Do` without losing the re-check.

| Card | The condition re-checked at resolution |
| --- | --- |
| Agent of Treachery | Three or more permanents you control but don't own (end step draw) |
| Beastbond Outcaster | You control a creature with power 4 or greater |
| Colossal Majesty | You control a creature with power 4 or greater |
| Garruk's Uprising | You control a creature with power 4 or greater (its entry row; the other row is a `Do`) |
| Bugenhagen, Wise Elder | You control a creature with power 7 or greater |
| Crested Sunmare | You gained life this turn |
| The Gaffer | You gained 3 or more life this turn |
| Indulging Patrician | You gained 3 or more life this turn |
| Lunar Convocation | You gained life this turn (the loss row: and lost life) |
| Deadeye Brawler | You have the city's blessing |
| Mausoleum Harpy | You have the city's blessing |
| Edgar, Moonlit Sovereign | You cast no spells this turn |
| Field of the Dead | You control seven or more lands with different names |
| Keeper of the Accord | An opponent controls more creatures than you |
| Ginger, Queen of Sweets | You are the monarch |
| Inventors' Fair | You control three or more artifacts |
| Lux Artillery | Thirty or more counters among artifacts and creatures you control |
| Padeem, Consul of Innovation | You control the artifact with the greatest mana value |
| Runaway Steam-Kin | This creature has fewer than three +1/+1 counters |
| Satoru, the Infiltrator | Nothing entering this batch was cast with mana |
| Faramir, Field Commander | A creature died under your control this turn (the draw is wrapped in that check) |

What a step for these would need: a `Do` step that carries a condition, `If{Cond, Then...}`, where each `Cond` is a
named value that declares the state it reads (life gained this turn, a creature's power, the monarch, a cast tally,
a counter total). The footprint of the step would be the `Then` footprint plus a read of that state, and the check
would conflict it with any item that writes the state. The unit of work is one condition at a time.

**An amount that is counted or chosen.**

| Card | The amount |
| --- | --- |
| Arboreal Alliance | X, taken from the cast (a `Build` fills `Params.Amount`) |
| Cadira, Caller of the Small | One Rabbit for each token you control, counted as it resolves |

What a step would need: for X, a footprint that allows `Params.Amount` set by the engine's own cast record, which
`builtItemIsPlain` refuses today; for a count of the board, a step that declares the set it counts (tokens you
control) as a read, so a token maker beside it conflicts.

**The subject is not the event's object.**

| Card | The subject |
| --- | --- |
| Ikra Shidiqi, the Usurper | The creature that dealt combat damage. `EventDealDamage` names it in `Event.Source`, and `TriggerContext.Object` only snapshots `Event.CardID`, so `GainLifeEqualToSubject` can't find it and last-known toughness would be lost once it has left. |

What a step would need: the trigger context to snapshot the damage source as its object (a `TriggerContext` change,
so a snapshot field and a closure-fields entry), after which `GainLifeEqualToSubject{SubjectToughness}` fits.

## Amendment 2026-10-12 — an identical batch is asked again when its copies read their subjects (#3021) · Accepted

Issue [#3021](https://github.com/krakenhavoc/cmd_and_ctrl/issues/3021). Found by #3020 (the #3013 amendment's
sub-PR 2), which recorded it as "still not covered".

### The question

Sub-PR 8 skips the CR 603.3b order prompt when every item in a seat's batch has one source card and one label. Its
argument is that such items are interchangeable. That holds when the copies differ only in their source and
read nothing that differs between them. It does not hold when each copy reads its own triggering subject.
Two Righteous Valkyrie triggers, for two Angels that enter together, are one source and one label. Each gains life
equal to a different creature's toughness. Valkyrie's anthem (+2/+2 while you have 7 more life than you started
with) is a layer-7 static that reads the life total, so the first gain can cross the line and change what the
second one reads. The order shows, and sub-PR 8 skipped it without looking.

### Decision

**Yes. The same-source, same-label skip also passes the characteristic test of the #3013 amendment when the items read
their triggering subjects.** Nothing else of the independence check is added to it.

- `Game.identicalBatchOrderShowsLocked` (`game/trigger_independence.go`) runs only for a batch the pure
  `seatNeedsTriggerOrder` has just skipped. It asks (reason `characteristic`) when all of these hold:
  - the seat's mode is "when it matters" (an unknown mode behaves as that one; "never" and "always" are untouched),
  - at least one item is unanswered and every item is identical by the sub-PR 8 test (`identicalItems`),
  - every item is one the footprint check can describe, and at least one reads a characteristic of its subject
    (`triggerAccess.charReads`, set by `GainLifeEqualToSubject`),
  - for some pair, `characteristicReadConflict` holds: one copy changes something a static on the board could read
    (any change for a layer-7, copy or ability-removal static, and only a life total when the only static
    declares `DependsOnLifeTotal`; an item that only moves life passes the first kind).
  `characteristicReadConflict` is the test #3020 added, lifted out of `accessesConflictLocked` so both callers share
  one definition.
- **The narrowing is the point.** The full check is not run on an identical batch. It would add object ties (two
  counters on one permanent), reactors and the rest to boards that have never asked, for items that really are
  interchangeable. An item the check cannot describe keeps the old skip, for the same reason. So the prompt
  appears only for a copy that reads a different creature's toughness beside a static that can move it:
  Righteous Valkyrie's own batch. Trostani, Verdant Sun's Avatar and Wolverine Riders beside no such static,
  or beside a lord that does not read life (Elvish Archdruid), stay unasked, and so do two Bident draws, two
  prowess pumps and two Annihilator triggers.
- No wire or client change. The prompt is the existing `trigger_order`, and the enumerator (`legal/choices.go`) and
  the heuristic (`aiseat/heuristic/choices.go`) already answer it for any batch. It is counted under the existing
  `characteristic` metric label.
- Where the old rule is stated above (the sub-PR 2 note's "Still not covered", the #1968 amendment's "Only the
  existing identical skip still ignores the trigger context") it was true on 2026-10-11 and is superseded here for
  the subject-reading case only.

### Tests

`cards/effects/trigger_independence_3021_test.go`: two Valkyrie gains for two Angels ask and are counted under
`characteristic`; the bot is offered both orders and the engine accepts one; "never" does not ask; an answered batch
is not asked again; Trostani alone and Riders beside Elvish Archdruid do not ask. The unchanged-skip cases are
`game/trigger_order_test.go` (identical draws) and `cards/effects/annihilator_test.go`.

## Amendment 2026-10-13 — the order prompt says why it asked (#3015) · Accepted

Issue [#3015](https://github.com/krakenhavoc/cmd_and_ctrl/issues/3015). The owner chose it on 2026-10-11 (decision 5 of
the #3013 amendment), to build after sub-PR 1's reason counter. #3021's `characteristic` case (above) is covered too.

### The question

The CR 603.3b "Order your triggers" prompt says only that. A player who is asked for an order that looks irrelevant
(two life gains, a counter) cannot tell whether the game found a real conflict or gave up on a card it cannot read.
The engine already knows: `triggerOrderAskLocked` returns a `TriggerOrderReason`, and the drain counts it. The prompt
should say it.

### Decision

**Yes. Each prompt carries one sentence, built on the server from the reason, in the player's terms.**

- `PendingChoice.TriggerOrderWhy` (`game/pending_choice.go`) holds the sentence. It rides the snapshot
  (`pendingChoices[].triggerOrderWhy`, `omitempty`, an additive change that zero-values to "no sentence") and the
  wire as `trigger_order_why` on the `trigger_order` pending choice (`docs/protocol.md`). The client shows it under
  the heading. Server-side because the prompt's other text (`reason`, the labels) is built there, and because the
  facts a sentence needs (the card behind a static, the event a watcher watches) exist only where the check runs.
- **The check carries the facts it already found.** `triggerOrderConflictLocked` and `accessesConflictLocked` return a
  `triggerOrderWhy` (the reason plus the card, the event, the life direction or the player the sentence names)
  instead of the bare reason. `somethingReactsLocked` became `reactorLocked`, which returns the card and event kind
  it matched; `triggerOrderBoardOpaqueLocked` returns the first card that made the board opaque;
  `characteristicReadConflict` returns the card behind the static it found. The yes/no decision and the reason are
  unchanged (`triggerOrderAskLocked` is now a wrapper over `triggerOrderAskWhyLocked`), and the metric counts the
  same labels. Where the old code took the first of a map, it now takes the first in a fixed order, so the sentence
  is stable; no decision depends on which.
- **The words** (`game/trigger_order_why.go`, `triggerOrderSentenceLocked`). Every `TriggerOrderReason` has one, plus
  a generic fallback for a reason this binary has no case for. None uses the check's vocabulary (a test fails on
  "footprint", "characteristic", "batch", "engine" and the reason labels).

  | Reason | Sentence |
  |---|---|
  | `always` | You've set your triggers to ask every time. |
  | `undescribed` | The game can't yet compare *Wolverine Riders'* trigger with the others, so it can't tell whether the order matters. |
  | `board_opaque` | *Humility* could change how these triggers resolve. |
  | `reactor` | *Ajani's Pridemate* watches life totals. Named by the family of event the card declares it watches (life totals, damage, cards being drawn, permanents entering, and so on), never by a direction. A token the items create is "A token these triggers create watches …". |
  | `ripple` | Something else in play is keeping track of *Oblivion Ring*. |
  | `elimination` | You (or the player's name) could leave the game partway through these triggers, which changes what the rest do. |
  | `object_tie` | These triggers both change *Marwyn*. (One writes and one reads: "One of these triggers changes *Marwyn*, which another looks at.") |
  | `rules` | *Sokka's* trigger changes the rules the other triggers resolve under. |
  | `library` | These triggers both work on the same library or graveyard. |
  | `monarch` | These triggers both make you the monarch. |
  | `characteristic` | The life gain from one trigger can change *Righteous Valkyrie's* bonus, which another trigger counts. For an identical batch (#3021): "The first life gain can change …". |

  A legend is named by the part of its name before the comma ("Marwyn", "Sokka"); a face-down permanent is
  "a face-down permanent", because every seat reads the sentence (CR 708.2). A reason with no card to name (a player
  static, a delayed trigger) gets the same sentence with "Something in play".
- **What the sentence is not.** Display text. It is not read back, not part of the resolve payload, and not shown to
  the enumerator or a bot: `legal/choices.go` and the heuristic read `TriggerOrderIDs` only, and the #3021 test that
  offers a bot both orders runs against a prompt that now carries the sentence. A `reactor` sentence names the family of event the
  card watches and never a direction in it. A card's declared watch is an event kind (`change_life`), which does not
  say whether it cares about a gain or a loss, and the check cannot evaluate the card's own condition (which is why
  it asked). "Reacts to life gain" would be false for a card that watches life loss when the batch only gains, so the
  sentence says "watches life totals" for every watcher of the kind. If a watcher's direction is ever declared as
  data, the specific wording can return for it alone; until then the family wording is used everywhere. (The
  `characteristic` sentence does say "life gain" or "life loss": that is what the item itself does, which is known.)
- **A prompt queued before this change** has no sentence and shows the old heading alone.

### Tests

`game/trigger_order_why_test.go`: every reason in `TriggerOrderReasons()` has a case with the exact sentence, the
banned-word check, the fallbacks, the sentence stored on a queued prompt (and unchanged by the held drain), the
legend short name. `cards/effects/trigger_order_why_3015_test.go`: the real boards each reason can reach (reactor three
ways, undescribed, object tie, characteristic two ways, library, elimination, rules, always) produce their sentence.
`protocol/trigger_order_why_view_test.go`: the field rides the wire and is omitted when empty or on another kind.
`ChoicePromptModal` render test in `client/src/lib/choiceSheets.render.test.ts`.

## Amendment 2026-10-13 — villainous choice (#3140, CR 701.55) · Accepted · Backlog

Issue [#3140](https://github.com/krakenhavoc/cmd_and_ctrl/issues/3140). `option_pick` (decision 6 above) owns "choose one of the following" addressed to a seat that is not the controller, so a villainous choice is an option pick and not a new kind. Numbering: no ADR was reserved; this amends the ADR that owns the prompt.

### The rules

From the pinned Comprehensive Rules (`MagicCompRules 20260925.txt`):

- **CR 701.55a:** "[A player] faces a villainous choice — [option A], or [option B]" means "[A player] chooses [option A] or [option B]. Then all actions in the chosen option are performed."
- **CR 701.55b:** "While facing a villainous choice, a player may choose an option that is illegal or impossible. In that case, they perform as much of the action as is possible. This is an exception to rule 608.2d."
- **CR 701.55c:** "A replacement effect may replace an instruction to face a villainous choice with an instruction to face that choice some number of additional times. In that case, the entire process described in rule 701.55a is performed for that player the appropriate number of times one at a time."
- **CR 701.55d:** "If more than one player is instructed to face a villainous choice, the entire process described in rule 701.55a is performed for each of those players one at a time in APNAP order. This is an exception to rule 608.2e."

### Decisions

1. **A registered pair, faced through an option pick.** `effects.NewVillainousChoice(key, question, A, B)` registers one keyed option-pick continuation (`option-pick/villainous-<key>`, ledger line `option <key>`) holding the two bodies. `effects.FaceVillainousChoice{Players, Choice, Carry}` queues the question for the first player, addressed to them and not to the controller. Each option is a `VillainousOption`: the printed label, a `Body(ctx, Facing)` that captures nothing, and three hints for a bot. Nothing is a closure on the prompt, so a table waiting on the answer is a restore point (the prompt carries `pickThen` and `optionCarry`, both already on the wire since #2854).
2. **Both options are always offered (CR 701.55b).** The queue prunes nothing and the enumerator already offers every option of an option pick, so a player with no creature may pick "sacrifice a creature" and sacrifice nothing. This is the general rule 608.2d's exception, and the bodies do as much as they can. `VillainousOption.Possible` does not hide an option: it zeroes the bot hints of one that would do nothing to this player, so a bot takes the free one.
3. **One at a time, in APNAP order (CR 701.55c, d).** The prompt's carry is the players still to face the choice, `uuid.Nil`, then the card's own data. `FaceVillainousChoice` lists the players in APNAP order, each repeated once per time they face it, and each answer's continuation performs the chosen body and then asks the next entry. A player who has left the game is skipped (CR 800.4a). No count is stored: the list is the order.
4. **"An additional time" is a count read when the choice is faced.** `Spec.OpponentsFaceVillainousChoicesAgain` (The Valeyard) is read through `CatalogExtraVillainousChoice` and `CatalogAbilityKey`, as `ExtraVote` is: `Game.VillainousChoiceTimesForEffect(facing)` is one plus one for each such permanent under the control of someone other than the facing player. Two Valeyards make three questions, which is what two replacement effects give (CR 614.5 stops one effect applying to an event twice, not a second effect applying to the modified instruction). The count is fixed when the instruction is performed.
5. **The hints.** `ChoiceOption.Harm` (additive, omitted when 0; wire `pick_options[].harm`) is what an option costs the chooser besides life and mana, in cards, and `LifeCost` is the life. The engine never reads either. The heuristic (`aiseat/heuristic/villainous_choice.go`) takes the cheapest loss, prices life through `LifeCostValue`, and refuses an option that costs its last life. A prompt whose options carry no harm keeps the enumerator's first answer. The hints may not read a hidden zone: the controller's hand is never read into one.
6. **A follow-up question is not sequenced.** A body that asks one (a sacrifice, a discard) leaves it open beside the next question in the chain. The engine has no "after every prompt this body opened" seam; the effect is the same as the rules' because each answer stands alone, and the open question is a limit to lift if a card ever depends on the order.

### The cards

The Valeyard (its caveat is gone: Full), Damocles Base, Sword of Kang, The Dalek Emperor, This Is How It Ends, Sycorax Commander, Dr. Eggman, Davros, Dalek Creator and Great Intelligence's Plan, all Full. The Dalek token is a new `tokens_table.go` row. Six of the fourteen on #3140 are left for a card slice, with what each needs: Missy (a creature card put onto the battlefield from a graveyard face down and tapped with a listed Cyberman body; the library put is the only one that carries a listing today), Hunted by The Family (a no-duration "becomes a 1/1 white Human creature and loses all abilities" on up to four targets, each faced by its own controller), Genesis of the Daleks (the total power of Daleks that died this turn), The Master, Gallifrey's End (choosing the opponent with the most life, with the tie going to the controller), Midnight Crusader Shuttle (a creature put into an attack already declared, attacking that player) and Ensnared by the Mara (exile until a nonland card from an opponent's library, then a free cast from exile).

### Consequences

Additive in the wire (`harm`), the snapshot (`ChoiceOption.Harm` in `pickOptions` and `councilVote.options`, recorded in `testdata/snapshot_shape/v8.txt`; a binary before it drops the key and restores the same question) and the effect-key ledger (seven `option` lines). An older binary refuses a restore point with a villainous question open, as for any keyed option pick it lacks the key for. No client change beyond the `harm?` field on the type: the prompt is an ordinary option pick.

**Back-outs.** Each shape has a test that fails without it: `TestAVillainousChoiceIsAskedOfTheFacingPlayerNotTheController` (the addressee), `TestAnImpossibleOptionIsStillOnOfferAndCostsNothing` (both options offered), `TestTheValeyardMakesAnOpponentFaceTheChoiceAnAdditionalTime` and `TestTheAdditionalTimeIsCountedWhenTheChoiceIsFaced` (the count), `TestSeveralPlayersFaceItOneAtATimeInTurnOrder` and `TestEachPlayersAdditionalTimesAreAskedBeforeTheNextPlayer` (APNAP and one at a time), `TestAVillainousChoiceSurvivesCloneAndARestoreAndCarriesOn` (the keyed continuation), and the heuristic's `TestTheBotTakesTheCheaperOfTwoBadOptions`.

## Amendment 2026-10-13 (second) — the six remaining villainous-choice cards (#3143) · Accepted · Backlog

Issue [#3143](https://github.com/krakenhavoc/cmd_and_ctrl/issues/3143). The six cards the first amendment left each needed one piece besides the keyword action. Numbering: no ADR was reserved; this amends the ADR that owns the prompt. All six ship Full.

### Decisions

1. **One choice per target is a chain.** Hunted by The Family has a villainous choice for each of up to four targets, each faced by its own controller, and CR 701.55d wants them in APNAP order, one at a time. The card sorts the targets by their controllers' seat order and carries them; each option body starts the next target's question once its own last question is answered. `Facing.Remaining` (new, the number of questions this `FaceVillainousChoice` has still to ask, counting only players still in the game) is the signal: a Valeyard's additional times (CR 701.55c) repeat the same target and must not start the next one more than once. Later steps re-check each target by the clause (a creature on the battlefield the caster does not control), not by the stack item's target list, because the spell has left the stack by then. The choice is built from `init`, since its bodies read it again.
2. **A tally of the power that died, by creature type.** `TurnTally.DiedPowerBySubtype` is the table-wide total power of creatures that went from the battlefield to a graveyard this turn, per creature type they had as they died (a changeling under one `*` bucket, as `EnteredSubtypes` does), read through `Game.DiedPowerWithSubtypeThisTurn`. Power is the departure record's (layers and counters, CR 608.2h), types are the event's (CR 603.10a). A tally and not a graveyard walk, because a token that died is gone by the time anyone asks (CR 704.5d). Additive within the current snapshot schema (`diedPowerBySubtype`, omitted when empty), carried by `cloneTurnTally`. Genesis of the Daleks reads it after its own sweep, so the Daleks that option destroys are among those that died.
3. **Putting a creature that is already in play into combat.** `Game.PutOnBattlefieldAttackingForEffect(id, defender)` is the second door onto `stampEntryAttackerLocked`, the CR 506.3c rule ninjutsu and attacking tokens use: the creature attacks without having been declared, so no "whenever ~ attacks" trigger fires. It runs the layer pass first, so a control change registered by the same effect is applied before the stamp and cannot take the creature out of combat afterwards (CR 506.4). Midnight Crusader Shuttle gains control until end of turn, checks the control actually changed, taps the creature and calls it.
4. **A tied "most life" opponent.** `effects.OpponentsWithTheMostLife` lists them; one is the answer and several go to `ChoosePlayer{Only: tied}` for the controller to break the tie. `ChoosePlayer.Only` is new: a pool computed from the board, in place of `Among`.
5. **A dies trigger that acts on "it".** `eventCardTriggerItem` and `deadCardInGraveyard` (`dead_card_trigger.go`) record the card and its object epoch when the trigger fires and find it again when it resolves, as Ares' own copy of the shape does; The Master (exile it, then the choice) and Missy (return it face down) use them.
6. **Nothing else was needed.** Missy's graveyard put was already `ReturnFromGraveyardFaceDownForEffect` (the issue was written before it was seen); Hunted by The Family's no-duration effect is `ScopedEffectFor` with `IndefiniteDuration` pinned to the object and the existing type, colour, ability and base-P/T mods; Ensnared by the Mara is `MillToZone` with an `Until` and the free-cast grant Emergent Ultimatum uses. "Chaos ensues" (Missy) is Planechase's planar die: it does something only with a planar deck, which a Commander game on this engine does not have, so the clause has nothing to perform.

### The cards

The Master, Gallifrey's End; Genesis of the Daleks; Hunted by The Family; Midnight Crusader Shuttle; Ensnared by the Mara; Missy. All Full.

### Consequences

One additive field in the snapshot (`turnTally.diedPowerBySubtype`), six effect-key `option` lines, no wire change.

**Back-outs.** Each shape has a test that fails without it: `TestDiedPowerTotalsTheDalekPowerThatDiedThisTurn` and `TestDiedPowerIsThePowerItHadWithCounters` (the tally and its LKI power), `TestPutIntoCombatSurvivesTheControlChangeBeingApplied` (the layer pass first), `TestHuntedByTheFamilyWithTheValeyardAsksEachControllerTwiceAndChainsOnce` (`Facing.Remaining`), `TestHuntedByTheFamilyAsksEachControllerInTurnOrderAndSkipsATargetThatLeft` (the chain and the re-check), `TestTheMasterAsksTheControllerToBreakATieAmongTheTiedOnly` (`ChoosePlayer.Only`).

## Amendment 2026-10-13 (third) — choices made as the ability resolves, not as it goes on the stack (#3172) · Accepted · Backlog

Issue [#3172](https://github.com/krakenhavoc/cmd_and_ctrl/issues/3172), slice "cav-a, choices made at the right time". Twenty-four catalog cards carried a caveat that came down to one of three things: a choice settled when the ability went on the stack (as its target) instead of as it resolved, a choice replaced by a fixed rule, or a condition read once instead of twice. Numbering: no ADR was reserved; this amends the ADR that owns triggers on the stack. All twenty-four ship Full.

### Decisions

1. **A resolution-time "may sacrifice" is one helper.** `maySacrificeOne` (`may_sacrifice.go`) is `ChoosePermanents` with a floor of zero over the controller's own permanents, then the ordinary simultaneous sacrifice, and it runs the card's `then` only for a permanent that really left (`SacrificeAllThenForEffect`'s landed list, not the pick). Ruthless Technomancer, Disciple of Freyalise, Chitterspitter, The Goose Mother and Ziatora use it. The creature's power is its last-known information (`departedCreaturePower`).
2. **A keep-set is asked once per seat, then the rest are sacrificed together.** `keepCreaturesThenSacrificeTheRest` (`keep_creatures_sacrifice_rest.go`) runs `ChooseCardsRunThenForEffect` with one leg per seat in APNAP order, `most` as the ceiling and a set rule (`totalPowerAtMost`) as `Validate`, then sacrifices everything not kept in one batch so a Blood Artist sees every death. It replaces Archfiend of Depravity's "sacrifice one at a time until two remain" and Slaughter the Strong's lowest-power auto-pick.
3. **"Any number of counters" is a number per kind.** `chooseCounters` (`choose_counters.go`) asks a `ChooseNumber` for each kind of counter on the permanent, in sorted order, bounded by what it has and what is left of the ceiling. Glissa Sunslayer removes up to three; Resourceful Defense moves any number. No new prompt kind.
4. **"Discard two unless you discard a <kind> card" is a set rule.** `discardTwoUnlessOne` registers a draw-then continuation whose discard prompt has a floor of one and a `Validate` that accepts a single card only when it qualifies. A hand of one is discarded whole, an empty hand asks nothing (CR 701.9a).
5. **Resolution-time re-checks of an intervening "if"** (CR 603.4) for Thopter Spy Network and Emeria, the Sky Ruin: the second read sits at the top of the `Effect`.
6. **Cards that needed no engine change.** Expel the Interlopers asks its number with `ChooseNumber` (0 to 10, a bot suggestion that trades their creatures against yours); Mount Doom, Breena, Teval, Blossoming Tortoise, Extract from Darkness, Command Beacon, Erebos, Chain of Smog and Tireless Provisioner use `QueueChooseCardsForEffect`, `ChoosePermanents`, `MayChoice`, `PickOption` and the discard prompt as they stand. Blossoming Tortoise's discount is `ActivationCostsLess` over lands you control. Breena's per-turn tally was removed: the batch guard already resets with each step, so an additional combat triggers her again.
7. **Three caveats were already false.** Buried Alive asks "up to three" at any library size (a search that names a quality may find fewer, #3053), Ziatora's damage already counted an anthem (the departure record holds the post-layer power), and Resourceful Defense already triggers for a token that leaves. Each now has a test.

### Consequences

No wire change, no snapshot change, no new prompt kind, no effect-key ledger line. Prompts a closure holds (`maySacrificeOne`'s `then`, `chooseCounters`' `then`) make the table unrestorable while they are open, as every `Then`-closure prompt already does (the Volcano Hellion posture).

**Back-outs.** Each shape has a test that fails without it: `TestRuthlessTechnomancerPaysNothingForACancelledSacrifice` (the landed list, not the pick), `TestB22SlaughterTheStrongKeepsLowestPowerWithinFour` (the set rule), `TestB18ThirstForKnowledgeAcceptsOneArtifactOrTwoCards` (the unless rule), `TestCavAEmeriaRechecksThePlainsOnResolution` and `TestCavAThopterSpyNetworkRechecksTheArtifactOnResolution` (the re-checks), `TestCavAGlissaChoosesHowManyCountersOfEachKind` (the ceiling), `TestB17BreenaTriggersAgainInAnAdditionalCombat` (no per-turn tally), `TestB31BlossomingTortoiseDiscountsLandActivations` (the discount).

## Amendment 2026-10-13 — Graveyard watchers use the actual exit set (#3417) — Accepted

`Event.Batch` spans a whole resolution and cannot tell whether two battlefield
exits were simultaneous. Nether Traitor must see a creature that dies in a
later instruction after the Traitor has entered the graveyard, including when
both instructions belong to one resolving spell.

Expose `Game.InSameSimultaneousExitForEffect(a, b)` as a read-only query over
the already published simultaneous-exit copies. A graveyard watcher is
excluded only when both it and the qualifying exiting creature are members of
that exit. Checking both IDs matters: an outer batch can remain published
while its continuation starts a later instruction. Existing graveyard scope,
last-known owner/type checks, resolution-time payment and object-epoch guards
remain the authoritative checks for their respective questions.

This adds no event or persisted state and introduces no second batching
system. Tests distinguish sequential instructions inside one resolution from
an actual simultaneous wipe/sacrifice, and retain the existing recursion
regressions. Clear Nether Traitor's ordering caveat only with those tests.

## Amendment 2026-10-14 — a source that died, damage to you, and the targeted drain · Accepted

Found by replaying eight four-seat `boteval arena` games (esper-control, mono-black-aristocrats, simic-ramp,
wubrg-dragons): 81 ordering prompts in 32 seat-games, nearly all "X's trigger is handled by the players". Three
gaps in the footprint vocabulary covered most of them.

1. **A damage step reads what the damage tail will read.** `DamageEachOpponent` refused whenever its source had
   left the battlefield, which is the aristocrats case: Syr Konrad dies in the wipe whose deaths he triggers on, and
   as the deck's commander goes on to the command zone. `footprintDamageSourceLocked` now builds the tail the step
   will build (`effectDamageTailLocked`) and refuses only lifelink, infect, wither or toxic on it, so the two
   cannot disagree: the permanent while it is on the battlefield, its last-known record once it has left (CR
   608.2h), no traits once the card has moved on and no record matches. The source stays a read, because an item
   that moves the card back changes which object deals the damage.
2. **`DamageController{N}`** is "~ deals N damage to you" (City of Brass, Midnight Reaper): the same source
   questions, and the controller's life, down.
3. **`TargetPlayerLosesLife{N}`** is "target player loses N life", the first half of Blood Artist's and Falkenrath
   Noble's drain (`Do(TargetPlayerLosesLife{N: 1}, GainLife{Amount: 1})`). It reads and lowers the targeted
   player's life. A target who could reach 0 in the batch keeps the prompt through the existing elimination rule,
   since a later drain then has no legal target.
4. **Two draws commute.** A library touched by two items asked whatever they did to it, so Midnight Reaper's three
   "draw a card" for one wipe asked among themselves. Two items that only draw from the top of one library put the
   same cards in the same hand in either order. The library tie (reason `library`) now asks only when one side
   mills, scries or surveils that library. A draw that could empty it is still the elimination rule's (the draws are
   counted), and a "whenever you draw" watcher still the reactor rule's.

Tatyova, Vindictive Vampire and the Pest token move onto `Do` with steps that already existed. Moving the Vampire
showed it saw its own death, against its oracle's "another creature you control"; its condition now excludes
itself (`TestVindictiveVampireDoesNotSeeItsOwnDeath`). No wire or snapshot
change. Each new step has a case in `footprint_conformance_test.go` (`DamageEachOpponent:departed` and
`DamageController:departed` resolve with the source in the graveyard, `DamageEachOpponent:moved-on` with it exiled
from there).

**Back-outs.** `TestSyrKonradDyingInTheWipeHeTriggersOnDoesNotAsk` and
`TestSyrKonradMovedOnFromTheGraveyardDoesNotAsk` fail without item 1,
`TestADepartedLifelinkSourceStillAsks` without its lifelink refusal, `TestTwoTargetedDrainsDoNotAsk` without item 3,
`TestTwoTargetedDrainsAskWhenTheTargetCanDie` if the drain stopped being a player read, and the Syr Konrad test
again without item 4 (Reaper's three draws). The draw-beside-scry case in `trigger_independence_draws_test.go`
keeps item 4 from going further.

## Amendment 2026-10-14 (second) — a tapland in play is not a reactor · Accepted

A second arena replay (mono-green-stompy, mono-red-aggro, mono-white-weenie, boros-voltron; seeds 101–108) and the
first round's games both had prompts whose reason was a land "watching cards changing zones": Myriad Landscape,
Shipwreck Marsh. Their only replacement is "This land enters tapped" (`SelfEntersTapped` and its conditional
siblings). It watches zone moves, so the reactor rule counted it for every batch that made a token or moved a
card, as long as the land was on the battlefield.

1. **`EntryOnly` replacements on a permanent in play are set aside** (`reactorLocked`). Such a replacement changes
   only its own object's entry, which a permanent in play has already made, and no described footprint step puts
   that object onto the battlefield again. `ReplacementEffect.EntryOnly` was display-only. It is now a promise the
   check relies on, so `TestEntryOnlyReplacementsApplyOnlyToTheirOwnEntry` probes every catalog row that declares
   it with another card entering, and fails if one applies.
2. **Aurelia, the Law Above's** five-attacker drain moves onto `Do(DamageEachOpponent{N: 3}, GainLife{Amount: 3})`.
   Beside her three-attacker draw it no longer asks (`TestB16AureliaFiresOncePerDeclarationAtThreeAndFive` now pins
   that). Wearing Batterskull, her damage has lifelink and the batch still asks, as it should.

Second round, same seeds: 16 → 13 prompts. In the first round's games, the Shipwreck Marsh batches now stop on the
real reactor beside it (Smothering Tithe watches draws) instead.

**Back-outs.** `TestATaplandInPlayIsNotAReactor` fails without item 1; `TestAureliasTriggersDeclareFootprints`
without item 2.

## Amendment 2026-10-14 (third) — a paid branch for counter-unless-pays, and a per-controller tally of what died (#3591, #3592) · Accepted

Two small gaps found clearing the caveats of the incubate cards (Assimilate Essence, Brimaz, Blight of Oreskos).

1. **`CounterUnlessPaidPrompt.OnPaid` (#3591).** "Counter target spell unless its controller pays {4}. If they do, you incubate 2." The prompt underneath (`queuePayUnlessLocked`) already carried a paid branch (`payUnlessExtras.onPay`, echo and may-pay use it); `QueueCounterUnlessPaidForEffect` never passed one. It now passes `OnPaid`, so exactly one of the two branches runs for an answer: a payment that was made runs `OnPaid`, a decline or a "pay" the chooser cannot fund runs the decline. The stack guard is the one that was already there: `answerPayUnlessLocked` drops both branches when the guarded object has left the stack, which is right for the paid half too, since the payment then bought off nothing. On the card side `effects.CounterUnlessPaid.OnPaid` is a `*Context` branch bound to the resolving spell, so `Controller()` is the caster ("you"), not the payer. Nil changes nothing for the other counter-unless-pays cards.
2. **`TurnTally.DiedSubtypes` (#3592).** "If a Phyrexian died under your control this turn." The tally had a per-controller count of creatures that died and a table-wide power by type; this is the per-controller count by creature type, with the same last-known types (CR 603.10a), the same "under the controller it left from" (`LeftUnderControlOf`), the same changeling bucket (`enteredAllCreatureTypes`) and the same keys as `EnteredSubtypes`. Read through `Game.DiedWithSubtypeThisTurn(player, subtype)`. It shares `diedSubtypesLocked` with `recordDiedPowerLocked`, so the two tallies cannot read different types for one death. Additive in snapshot schema v8 (`turnTally.diedSubtypes`, omitted when empty, carried by `cloneTurnTally`, reset by `resetTurnTallyLocked`).

**Back-outs.** `TestACounterUnlessPaidRunsOnPaidOnlyForAPaymentThatWasMade` and `TestAssimilateEssenceIncubatesTwoForTheCasterWhenTheTaxIsPaid` fail without the `onPay` pass-through; `TestDiedSubtypesCountsPerControllerAndPerType` (and Brimaz's `TestBrimazBlightProliferatesAtTheEndStepAfterAPhyrexianDiedUnderYou`) fail without the record call; `TestDiedSubtypesSurvivesCloneTurnTally` without the clone line.

## Amendment 2026-10-14 (fourth) — an intervening "if" as a footprint step (#3033) · Accepted

The #3013 closing note left 24 cards on the ratchet. 21 of them re-check an intervening "if" as the ability resolves
(CR 603.4), and a bare `Do` can't say that. This amendment adds the step that closing note sketched and moves the
21 onto it. Arboreal Alliance, Cadira and Ikra Shidiqi are left for the next slice.

### Decision

1. **The step.** `effects.If{Cond, Then}` runs its `Then` steps only when `Cond` holds as the item resolves. Its
   footprint is one `FootprintCondition` step that names the state the condition reads (`FootprintStep.Cond`),
   followed by the footprint of every `Then` step, declared as if it runs. If a `Then` step can't declare a
   footprint, the row gets none, as with a plain `Do`. An `If` can sit inside another `If` (Lunar Convocation's
   "gained and lost life").
2. **The conditions.** Each `effects.Condition` is a named value whose `condition()` names one
   `game.FootprintCond`, and `addConditionReadLocked` reads each one:

   | Condition | Cards | What the check reads |
   | --- | --- | --- |
   | `CondLifeGained{N}`, `CondLifeLost{N}`, `CondCreatureDied` | The Gaffer, Crested Sunmare, Indulging Patrician, Lunar Convocation, Faramir | Nothing, once the tally already holds. The tally only rises during a turn, and a turn can't end with the batch on the stack. A tally that doesn't hold yet is refused, since another item could make it true. |
   | `CondCitysBlessing` | Deadeye Brawler, Mausoleum Harpy, Resplendent Griffin | Nothing, once held: the blessing is never lost (CR 702.131c). Refused before then. |
   | `CondNoSpellsCast` | Edgar, Moonlit Sovereign | Nothing while it holds, since no step casts a spell. Refused once a spell was cast. |
   | `CondMonarch` | Ginger, Queen of Sweets | `monarchRead`. It conflicts with an item that makes a player the monarch. |
   | `CondFewerCountersOnThis{Kind, N}` | Runaway Steam-Kin | A read of the item's source, like a counter on it. |
   | `CondPowerAtLeast{N}`, `CondBoard{Test}` | Agent of Treachery, Beastbond Outcaster, Colossal Majesty, Garruk's Uprising, Bugenhagen, Field of the Dead, Keeper of the Accord, Inventors' Fair, Lux Artillery, Padeem, Satoru | `boardReads`: the whole battlefield, read through the layers. `CondBoard`'s test may read only the battlefield, the item's controller, source and triggering event, and this turn's event log. |

3. **What a board read conflicts with** (`boardConditionSees`). Another item conflicts if it changes or pumps a
   permanent, creates a token, moves a card, puts a counter on a permanent, makes someone the monarch, or gives a
   player counters. Since a static may read the monarch or a player's counters without declaring it, those two
   conflict too. An item that only moves life totals conflicts only when some static on the board declares
   `DependsOnLifeTotal`. One that only touches a hand or library conflicts only when a static declares
   `DependsOnHandSize` or `DependsOnLibraryTop`. A pump on an object that bears rules (`pumpRules`) conflicts, as it
   does with a characteristic read. So does an item that can take a player out of the game, since that player's
   permanents leave with them (CR 800.4a).
4. **A new reason, `condition`.** A conflict found by rule 3, or by the monarch read, is counted under
   `cmdctrl_trigger_order_prompts_total{reason="condition"}`. The prompt then says: "<Card>'s trigger checks its
   "if" again as it resolves, and another of these triggers can change the answer."

### What changes for players

- **Lunar Convocation.** With life both gained and lost, the drain and the Bat no longer ask for an order.
  `TestB30LunarConvocationDrainsOnGainAndMakesABatOnGainAndLoss` now pins that.
- **Edgar, Runaway Steam-Kin and the blessed counters.** These move onto `CounterOnThis`, which already puts
  nothing on a source that has left (CR 400.7). Edgar's old body had no such check.
- **Keeper of the Accord.** Its Soldier row no longer reads a missing trigger context.
- **Unchanged.** Every row keeps its label and its trigger-time condition, so a queued item restores onto the same
  row, and there's no snapshot, wire or closure-field change.

### Tests

- `game/trigger_condition_test.go` covers each condition kind. It checks the refusal before a tally holds and the
  empty read after, the monarch and source reads, a board read against every step kind, the static-driven life
  and hand cases, and elimination.
- `footprint_conformance_test.go` resolves an `If` case for every `Condition` type
  (`TestEveryConditionHasAConformanceCase`), and a nested one.
- `trigger_independence_if_test.go` checks that each of the 21 rows declares its condition. On real boards, two
  board-condition draws skip the prompt, a board condition beside a token maker asks under `condition`, and The
  Gaffer beside Indulging Patrician skips it.
- The ratchet file goes from 24 lines to 3.

### Note (2026-10-14): the last three, counted and X amounts and Ikra

- **X from the cast.** `TriggeredAbility.XFromCast` makes the engine set the built item's `XValue` to its source's
  `Card.CastX` (CR 107.3m). The row needs no Build. The check accepts that `XValue` only on such a row, since it is
  a constant of the item fixed before the batch exists. Arboreal Alliance is `Do(CreateXByXToken{Template})`. An
  item queued before this change carries X in `Params.Amount`, which the step still reads, and is never plain.
  Arboreal Alliance's own "when this enters" row watches entering, so the check still treats the board as having a
  reactor. Its batches still ask (`reactor`) until the deferred c1 rule exists.
- **A count of the board.** `CreateTokensForEach{Template, Count}` declares a board read (`FootprintCondBoard`)
  and then the token step, so a token maker or anything else that changes the battlefield conflicts with it.
  Cadira, Caller of the Small uses it.
- **The subject is the event's source.** `TriggeredAbility.SubjectIsEventSource` snapshots `Event.Source` as
  `TriggerContext.Object`, at the moment and with the CR 603.10 reading the event's own object gets. That is
  catalog data, so there is no snapshot field and no new closure route. Ikra Shidiqi is
  `Do(GainLifeEqualToSubject{SubjectToughness})`. The creature that dealt the damage gives its toughness as it
  last existed once it has left, where the old body gave the toughness it had when it dealt the damage. An older
  queued item's `Params.Amount` is the fallback.
- **The ratchet file is empty.** `unfootprinted_trigger_lines.txt` keeps only its header, and the audit still fails
  on any new one-sentence trigger written as a closure.

### Note (2026-12-23): training, increment, and one ability queued twice (#7455)

The trig24 audit found prompts for batches whose order could not change the game.

- **Training.** It is a catalog row, not an engine keyed body, so it needs no `keyedBodyFootprints` entry. Its
  effect is `Do(CounterOnThis{+1/+1, 1})`, which has the argument and the conformance case already, and keeps the
  CR 400.7 guard the hand-written body had.
- **Increment.** `Do(If{CondManaSpentExceedsThis, CounterOnThis})`. The condition compares the item's
  `Params.Amount`, frozen as the spell was cast, with the source's power and toughness as it resolves (CR 603.4).
  `FootprintCondSourceSize` declares a read of the source and of its characteristics, so a counter or pump on the
  same creature asks (`object_tie`), and any changed permanent asks while a static that sets power and toughness is
  on the board (`characteristic`) or one that sets types is (`condition`). The amount is accepted on such a row as an
  `XFromCast` X is: a constant of the item.
- **One ability queued twice.** Two draws beside two Lorescale Coatls queue each Coatl's counter twice, and the two
  that share a source tied with each other. Items with the same source object, row, label, amount and no targets
  are exchangeable whatever they do (`interchangeableItems`), so that pair is no conflict. An item that reads its
  own triggering event, or an "if" that may, is not covered (#3021's Valkyrie gains still ask). The other way
  round, one creature's increments with two different amounts were skipped as identical and now ask. Only items
  whose `Params` differ are checked for that, so every other identical batch is skipped as before.
- **Damage records.** `DealtDamageThisGame` and `MarkedBySource` name an object without following it, so they no
  longer count as a ripple. A creature that had once damaged Ral, Crackling Wit made every later loyalty counter on
  him beside a prowess trigger ask.
- **What still asks.** Ral beside prowess asks while any permanent watches counters (`reactor`), Cloaked Cadet
  included, though a loyalty counter does not trigger it: owner decision 3 of #3013 stands. The tests are in
  `trigger_independence_7455_test.go`.

## Amendment 2026-10-15 (fifth) — the attachments of a permanent that left (#3780) · Accepted

Decision 12's `PermanentInfo` records what a departed permanent was attached TO (`AttachedTo`, `AttachedObject`) but not what was attached to IT. By the time a sacrifice-cost ability resolves, the state-based action has already unattached an Equipment from the departed host (CR 704.5n) or put an Aura into a graveyard (CR 704.5m), so the attachment's own link is gone. Zack Fair's "attach an Equipment that was attached to Zack Fair to that creature" (the Cloud, Ex-SOLDIER deck, #3656) had nothing to read and shipped with a caveat.

- **`PermanentInfo.Attachments []ObjectRef`.** Every Aura, Equipment and Fortification attached to the permanent as it last existed, each as the object (CR 400.7), in battlefield order. It is written at the same moment and from the same live card as the rest of the record (`rememberDepartingPermanentLocked`), and filled on a live read too, so a reader sees one shape either way. A pinned link whose host has the same ID but a newer epoch (#3159) names an earlier object and is not counted (`attachmentObjectsLocked`).
- **`Game.LiveAttachmentsForEffect(refs)`.** The refs that are still the same object on the battlefield, in order. An Aura the state-based action binned is gone; an Equipment that was blinked is a new object and is skipped.
- **Zack Fair.** Of those, only an Equipment that could legally be attached to the target (`AttachLegalForEffect`, CR 701.3b) counts. One is attached; with several the controller picks one (`choose_cards`, min and max 1, "an Equipment"); none does nothing. A target that left in response ends the ability before this runs (CR 608.2b). Zack Fair is Full.
- **Snapshot.** `lastKnownPermanents{}[].attachments` is additive in v9 and recorded in the shape file. A file from before this carries no attachments, so the Equipment is simply not moved; a binary from before this that drops the key restores the game, with the same result. No bump.

**Back-outs.** Without the write in `rememberDepartingPermanentLocked`, `TestPermanentLKIRecordsWhatWasAttachedToIt`, `TestZackFairMovesTheEquipmentThatWasAttachedToHim` and `TestZackFairWithTwoEquipmentAsksWhichMoves` fail. Without the epoch comparison in `LiveAttachmentsForEffect` the same game test fails; without the pinned-epoch skip `TestPermanentLKIIgnoresALinkToAnEarlierObject` fails; without the copy in `cloneLastKnownPermanents` `TestPermanentLKIAttachmentsRideCloneAndSnapshot` fails.

## Amendment 2026-10-15 (sixth) — "that spell's mana value" counts X in the trigger snapshot (#3782) · Accepted

Krile Baldesion returns "target creature card with mana value equal to that spell's mana value". The clause is built as
the trigger goes on the stack (CR 603.3d) by a `TargetsFrom` that reads only its trigger context, so restore can
re-derive it and the row needs no `TargetsFromReadsBoard`. The context's `Object.ManaValue` was `Card.ManaValue()`,
which reads `{X}` as zero, so a Fireball cast for X=3 would have offered the one-drops.

`objectSnapshotLocked` now takes the value the spell has on the stack (CR 202.3e): when the object is a spell on the
stack with an announced X, the snapshot's `ManaValue` is the cost's mana value with that X. The snapshot is taken as
the event fires, while the spell is still on the stack, and is carried verbatim on the item and across a clone or
restore, so the value cannot drift once the spell resolves. Every other object (a permanent, a card in a graveyard)
still reads `{X}` as zero, which is what Scrap Trawler's "lesser mana value" wants. No wire, snapshot-schema or
closure-field change.

**Back-outs.** `TestACastTriggersSnapshotCountsTheXTheSpellWasCastWith` and `TestKrileCountsTheXAnXSpellWasCastWith`
fail without the X read; `TestKrileUsesTheTurnOnlyWhenACardIsReturned` fails without the `NoteDoneThisTurn` call.

## Amendment 2026-10-15 (seventh) — a became-target event says what kind of object targeted (#3779) · Accepted

"Whenever one or more creatures you control become the target of an activated ability" (Professor Hojo) has to tell an
activated ability from a spell or a triggered ability. `EventBecomesTarget` carried `StackItemID` but not the kind of
the thing it named, so a trigger would have had to look the item up on the stack itself, which works only while the
item is still there.

### Decision

1. **`Event.TargeterKind`** (`StackItemKind`: `spell`, `activated` or `triggered`) is stamped by
   `emitBecameTargetLocked`, once for the whole fan-out, from `StackMeta[itemID].Kind`. Every caller creates its stack
   item before it emits (the cast, the catalog and sandbox activations, a spell copy, an ability copy, a change of
   targets, and the CR 603.3b drain for a trigger), so one helper stamps all of the sites. An item that is not on the
   stack reads empty, which matches nothing. A copy of an activated ability is an activated ability (CR 707.10).
2. **The predicate** is `creatureYouControlBecameTargetOfAnActivatedAbility` in `professor_hojo.go`: a card target, a
   creature on the battlefield controlled by the source's controller, `TargeterKind == StackItemActivated`.
3. **"One or more … only once each turn" is one gate.** An activation naming two creatures is two events;
   `b11TriggeredThisTurn` declines the second because the first trigger is already counted from the moment it is put
   on the stack, the same way Welcoming Vampire collapses a batch. A trigger that was countered still counts.
4. **Snapshot.** `events[].targeter_kind` and the same field inside every embedded trigger event are additive under v9
   and omitted when empty. A binary that drops the key reads the old events as having no kind, which only means an
   older Hojo trigger does not fire for them.

## Amendment 2026-10-14 (eighth) — "use this order again" for a repeated batch (#3016) · Accepted (2026-10-15)

Issue [#3016](https://github.com/krakenhavoc/cmd_and_ctrl/issues/3016), c2 of the #3013 amendment. The owner chose
the feature on 2026-10-11 (decision 4 there) and asked for this amendment **for review before anything is built**.
No code changes with it. It builds on [ADR 0127](0127-answering-repeated-prompts-for-you.md) (standing answers),
whose §1 lists the trigger order as "never covered"; this amendment is the exception. Numbering: an amendment to
ADR 0018, so no ADR number is taken.

### The question

A seat that orders the same rows again and again is asked again and again. The #3013 work removes the prompt where
the order cannot change the game, and #3540 (2026-10-14) took #3016's reported pair (Pitiless Plunderer and
Falkenrath Noble) off the prompt entirely. What is left is a batch the check still asks about: a reactor on the
board, an undescribed row, or a pair whose order really matters (prowess beside Caldera Pyremaw). The player there
has a policy ("Treasure first, then the drain") and gives it ten times a game. CR 603.3b makes the order theirs to
choose, and nothing stops them choosing it once, as a CR 732.1a shortcut the table can see.

The issue's five questions: what counts as the same batch; how a remembered order meets the three modes (#1968,
#2334); undo and snapshots; the bot seat; how a player sees and clears it. Two more came up: hidden information, and
when a remembered order expires.

### What exists

- **The prompt.** `drainPendingTriggersAPNAPLocked` (`game/mutations.go`) asks a seat whose batch
  `triggerOrderAskWhyLocked` says needs an order, by queueing one `PendingChoiceTriggerOrder` with the items' IDs
  (`TriggerOrderIDs`) and the #3015 sentence. `ResolveTriggerOrder` (`game/pending_choice.go`) takes a resolution
  order, marks the items `Ordered`, dequeues the prompt (a player decision, so the CR 732 loop run restarts) and
  runs the drain again.
- **Row identity.** A stamped catalog trigger carries `Params.Ability`, an `AbilityRef` `{key, slot, ref, name}`
  (ADR 0041 P9). An engine keyword trigger carries a keyed body (`"prowess/pump"`). A closure trigger with no ref,
  and an engine-built delayed or reflexive trigger, have neither.
- **Standing answers** (ADR 0127, `game/auto_answer.go`). A prompt with an `AutoAnswerKey` and a rule for it is
  answered by the room after the commit that raised it, as a commit of its own (`NextAutoAnswer`, then
  `AutoAnswer`). That commit is the chooser's and is `freeUndo`. It writes an `auto_answer` log line marked
  "(automatic)" and does not restart the loop run. Undoing it reopens the prompt marked `AskedByHand: undone`. A
  controlled chooser (ADR 0167 §4), an open loop notice and a bot seat are never answered. The rules live in
  `Player.AutoAnswers` (account-synced, `always` or `never`).
- **The client.** `ChoicePromptModal.svelte` draws the order as a click-to-number list with **Resolve in this order**
  and **Auto-order** (#3036). The dock's notice for an automatic answer has **Undo** and **Ask me next time** (ADR
  0127 §6).

### A. Which batches are "the same"

- **(A1) The set of distinct rows. Recommended.** Each item maps to a *row identity*: its `AbilityRef` as
  `key|slot|ref|name`, or, for an engine keyword trigger, its keyed body plus its source's catalog key
  (`prowess/pump@<key>`, since prowess on two different creatures pumps two different creatures). The batch key is
  the sorted set of distinct identities. Counts don't matter: three Falkenrath drains and one Solemn draw are the
  same batch as one drain and one draw. Source instances don't matter: a second Blood Artist, or a token copy, is
  the same row.
- **(A2) The multiset of rows.** A1 with counts. Three drains and a draw would differ from one and one, so the player
  answers once per batch size. More exact, and more prompts in exactly the case the issue is about.
- **(A3) Source instances and labels.** A new copy of a card, or a card that dies and comes back, starts over.
  Rejected: it fails the aristocrats board, where sources come and go.
- **(A4) Oracle ID and label.** Like A1, but it merges rows the catalog keeps apart. Rejected: `AbilityRef` is
  already the identity the snapshot trusts.

An item with no row identity leaves the whole batch unkeyed, and it is asked as today. So does an item whose source
is face down or in a hidden zone (G).

### B. What is remembered

**A ranking of the batch's rows, not a permutation of item IDs.** Applying it is a stable sort of the new batch by
rank, so copies of one row stay together in the order they triggered (owner decision 2 of #1968). An answer that
interleaves copies of one row (Plunderer, Noble, Plunderer) is not a ranking. The **Use this order again** toggle is
disabled on it, with the hint "Only an order that keeps each card's triggers together can be reused."

### C. Where it lives and when it expires

- **(C1) Per seat, per game. Recommended, and what the issue says the owner chose.** `Player.TriggerOrderMemory`, a
  map from batch key to ranking, at most **32** entries (a 33rd replaces the one applied least recently). It is game
  state: cloned, snapshotted additively as `triggerOrderMemory` (shape file updated, no schema bump; absent restores
  empty), and gone when the game ends. It needs no expiry inside the game: it applies only when the same rows
  trigger together, and a row no longer in play never does.
- **(C2) The account's synced settings, like ADR 0127's rules.** One answer for every game with that deck. Rejected
  for now: the right order depends on the board around it, and the issue chose per game.

### D. Opting in and out

- **(D1) A toggle on the prompt. Recommended.** The trigger-order prompt shows **Use this order again** under the
  list. It is off by default, and on when the batch already has a remembered order (a prompt asked by hand). **Resolve
  in this order** with it on sends `remember: true`, and the server stores the ranking in the same commit. With it
  off, `remember: false` clears any remembered order for that key. The toggle is hidden on a prompt with no key.
- **(D2) A "Same as last time" button, and nothing standing.** One click per prompt instead of none. Simpler (no
  automatic answer, no new state), but it doesn't remove the interruption the issue is about.
- **(D3) Remember every answer without asking.** Rejected: a one-off order would silently become a policy.

**Seeing and clearing it.** An applied order is an ADR 0127 automatic answer, so it reuses all of that: the public
log line "Luke ordered Pitiless Plunderer, then Falkenrath Noble (automatic)", the chooser's notice with **Undo** and
**Ask me next time**, and the `freeUndo` commit. **Ask me next time** sends a new action, `forget_trigger_order
{key}` (seat-scoped, mints no undo entry, never offered by the enumerator). The game menu gets **Forget remembered
trigger orders (N)**, which sends it with no key to forget all. Every name goes in `client/src/lib/labels.ts`, each
with a hint (the AGENTS.md labels contract).

### E. The three modes

- **When it matters** (the default): a remembered order answers only a batch the check would ask. A batch the check
  skips is never touched, since its order can't change the game.
- **Always ask.** **(E1) A remembered order still answers. Recommended.** The toggle is an explicit, per-batch choice
  made after the global one, so it is the more specific instruction. (E2) Always ask wins and the toggle is hidden.
  That keeps #1530's promise literally, but an always-ask player then can't use the feature at all.
- **Never ask:** no prompt is queued, so nothing is answered and nothing is learnt. A memory from before the switch is
  kept but unused. "Never" means "order them for me", and the game's order is the order they triggered in.

### F. Applying it, and the validity check

The prompt is queued as today, with `AutoAnswerKey = "trigger_order|" + batch key` (empty when unkeyed).
`NextAutoAnswer` reads the rule from `TriggerOrderMemory` instead of `AutoAnswers` for this kind, and `AutoAnswer`
gains a `PendingChoiceTriggerOrder` case. Before it answers, it checks again, on the live batch:

1. every item in `TriggerOrderIDs` still maps to a row identity, and their set equals the stored key;
2. no source is face down or in a hidden zone;
3. the chooser is not controlled by another player (asked by hand, `controlled`), and no loop notice is open
   (`loop`).

If a check fails, the prompt is asked by hand with that reason, as in ADR 0127. Otherwise the answer is the stable
sort, applied through `ResolveTriggerOrder`'s body without `dequeueChoiceLocked`'s player-decision mark. So a
remembered order never restarts the CR 732 loop run, and a Plunderer and Noble sacrifice loop still reaches ADR
0055's breaker. Applying the order inside the drain instead was considered and rejected: it would leave nothing to
undo, no notice and no log line.

### G. Hidden information

The key and the ranking are private to the seat: `auto_answer_key` and `trigger_order_remembered` are on the
chooser's view only. The applied order is public, because the items go on the stack in that order and the log line
names only what the stack already names. A face-down source is never keyed: its row identity is its real catalog key,
and an automatic log line built from it would name the card to the table (CR 708.2). An item whose source is in a
hidden zone is not keyed for the same reason.

### H. Undo and snapshot

- **The memory is written by the commit that answered the prompt.** Undoing that commit takes the memory back with
  the answer. This differs from `AutoAnswers` and `TriggerOrder`, which `RestoreFrom` carries across an undo as
  settings. The memory is part of the play that taught it, not a setting, so `RestoreFrom` does not carry it.
- **`forget_trigger_order` mints no undo entry.** An undo of a commit made after the forget keeps it forgotten; an
  undo of a commit made between teaching and forgetting brings the order back. That is the cost of not carrying the
  memory across `RestoreFrom`, and it is rare.
- **Undoing an automatic answer** reopens the prompt marked `undone`, as ADR 0127 §6 does. The player answers by
  hand, and the toggle decides whether the memory stays.
- **Snapshot.** `triggerOrderMemory` is additive. The prompt's `AutoAnswerKey` is already snapshotted. A prompt
  queued by an older binary has no key and is asked by hand.

### I. Bots and agent seats

- **Bots don't use it.** They answer an order prompt from the heuristic at no cost, a bot seat never has a memory,
  and `autoAnswerRuleLocked` already skips `IsBot`.
- **Agent seats (MCP).** #3016's evidence came from one: Claude-QA was asked the same pair about ten times. **(I1)**
  `legal` offers an agent seat one extra move on a keyed trigger-order prompt, "resolve in the order shown and use it
  again", which sends `remember: true`. Recommended, since an agent seat pays for every prompt in tokens. **(I2)**
  Agent seats don't get it.

### J. ADR 0193 (proposed, PR #3699)

A recorded loop replays the prompt answers it recorded; a standing order is answered by the room, like any standing
answer. They share no state. A remembered order that fires during a recording is an automatic commit, which ADR
0193 §2 would record or skip; that is its call.

### Wire

- `resolve_choice` for `trigger_order` gains `remember?: boolean`. Absent means "change nothing", so an older client
  is unaffected.
- `PendingChoiceView` for `trigger_order`: `auto_answer_key` (exists) and `trigger_order_remembered`, both on the
  chooser's view only.
- `PlayerView.trigger_order_memory_count`, own view only, for the menu entry.
- `forget_trigger_order {key?: string}`; no key forgets all.
- The `auto_answer` log line gains a trigger-order rendering (`Event.Call = "order"`, the row labels in order).
- `docs/protocol.md` documents each; `docs/bot.md` says bots ignore it.

### Tests (when built)

- `game`: batch keys (counts and source instances ignored; a closure row, a delayed trigger and a face-down source
  leave the batch unkeyed); a remembered order applied by stable sort; an interleaved answer refused for `remember`;
  each validity failure asked by hand with its reason; the loop run not restarted, and a sacrifice loop stopped by
  the breaker; "never" untouched and "always" answered (E1); a skipped batch untouched; the 33rd entry; clone,
  snapshot and shape; undoing the teaching commit removes the memory.
- `ws`: the automatic commit is the chooser's and `freeUndo`; undoing it reopens the prompt marked `undone`.
- `legal`: the agent-seat move, never offered to a bot.
- `protocol`: the fields on the chooser's view only; the log line.
- Client (vitest): the toggle's default and disabled states and hint, the payload, the notice's **Ask me next time**,
  the menu entry, `labels.test.ts`. Playwright: two batches of the same rows, the second answered automatically and
  shown in both seats' logs.

### Delivery (after review)

1. Server: keys, memory, `AutoAnswer`'s new case, `forget_trigger_order`, snapshot, view, log, `legal`, docs.
2. Client: the toggle, the notice reuse, the menu entry, labels and tests.

### Owner decisions (2026-10-15)

The owner approved the recommendations on 2026-10-15. Each one is accepted as written:

1. **The same batch.** (A1) the set of distinct rows, counts ignored. **Accepted.**
2. **Rankings only.** Only an order that keeps each row's copies together is remembered (B). **Accepted.**
3. **Opt-in.** (D1) a toggle on the prompt, off by default. **Accepted.**
4. **Always ask.** (E1) a remembered order still answers. **Accepted.**
5. **Undo.** The memory is game state, undone with the answer that taught it and not carried across `RestoreFrom`
   (H). **Accepted.**
6. **Agent seats.** (I1) MCP seats get the remember move. **Accepted.**
7. **The cap.** 32 remembered orders per seat per game, the least recently applied replaced. **Accepted.**

### As built (2026-10-15)

Built for #3016 as written. The details the amendment left open:

- **The key.** `trigger_order|` and the sorted rows joined by `+`. A catalog row is `key|slot|ref|name`; a keyword row
  is `<body>@<source catalog key>` for the engine keyword triggers (prowess, exalted, annihilator, undying, persist,
  decayed, modular, evolve, renown, casualty, madness, miracle, suspend). Every other body is a delayed or reflexive
  trigger and leaves the batch unkeyed (`game/trigger_order_memory.go`).
- **The client's grouping.** Each `trigger_options[i]` of a keyed prompt carries `row`, so the client can tell an
  interleaved order without knowing the rows. The chooser's alone, like the key.
- **The hand reasons.** Check 1 failing marks the prompt `asked_by_hand: "changed"`, check 2 `"hidden"`.
- **A controlled chooser.** `remember` from a chooser another player controls changes nothing: the order is not
  theirs to teach (CR 723.5), and their prompts are asked by hand anyway.
- **The agent move.** "The order shown" is the listed order with each row's later copies moved up beside its first.

## Amendment 2026-10-19 — a trigger doubler can be granted to another permanent (#4137) · Accepted · S58

The trigger-doubling addendum above (Decision 1) made a doubler a catalog slot: `Spec.TriggerDoublers`, read from
the permanent that prints it. Two cards print it on a different object. Dungeon Delver: "Commander creatures you own
have 'Room abilities of dungeons you own trigger an additional time.'" The Masamune: "Equipped creature has 'If a
creature dying causes a triggered ability of this creature or an emblem you own to trigger, that ability triggers
an additional time.'" The doubler belongs to the RECIPIENT (CR 113.10): its "you" is the recipient's controller, a
recipient that loses all its abilities loses it (CR 613.6), and each recipient is one more doubler, so two commander
creatures are two additional triggers (CR 603.2d: doublers add, as Decision 3 already counts them).

**1. The declaration.** `effects.AbilityGrant.TriggerDoublers` holds the doublers, as `GameEndGates` holds the
gates ([ADR 0093](0093-abilities-granted-to-other-permanents.md), amendment 2026-10-15). `buildGrantDef` copies them
onto the bundle's `CardDef`, and `mergeCatalogParts` appends them to the recipient's composite definition.

**2. The reader needs no change.** `scanTriggerModifiersLocked` already reads
`CatalogTriggerDoublers(CatalogAbilityKey(c))` for every battlefield permanent, and the recipient's key carries the
grant. So the doubler is found while the grant is, with `TriggerDoublingQuery.Doubler` the recipient, and it is
lost the pass the grant is (the grantor leaves, a newer ability removal hits the recipient, the equipment moves).
The leaving permanent's last-known key carries its grants (CR 603.10a), so a granted doubler counts a trigger of
the creature that died in the same event. Checked: `TestTheMasamuneDoublesTheEquippedCreaturesDiesTrigger`.

**3. One addition to the reader.** `hasTriggerModifierLocked` decides whether an ENTERING permanent needs the layers
recomputed before the harvest reads it. It looked at the printed slot only, and a recipient's grants are the stale
part of a cache that has not yet seen the entry. It now also asks the grantor: a battlefield permanent whose static
grants a bundle carrying a doubler (`grantsTriggerDoubler`) makes the entry worth the recompute.

**4. Refusals at registration** (`checkGrantAbilities`), the same as for a granted trigger: `ActiveWhen` is the
host's, so gate the grantor's static instead; and a doubler with no `Applies` would silently double nothing. A
zone grant still holds activated abilities only (`checkZoneGrantBundle`).

**Cards.** Dungeon Delver and The Masamune, both Full. Hama Pashar's doubler is now a shared constructor
(`roomAbilitiesOfDungeonsYouOwnDoubler`) with a row label; its behaviour is unchanged. Pinned by
`granted_trigger_doubler_test.go` (`internal/cards/effects`): no commander, one, two (three Goblins), a
non-commander and an opponent's commander, an opponent's dungeon, a later ability removal, a stolen commander (the
thief's dungeons double, mine do not), the Background leaving, the Masamune's host, an unequipped creature, a
let-go creature, the doubler's own predicate for the host and for an emblem you own, first strike and "must be
blocked" only while attacking, and the registration refusals.

**Not covered.** A trigger doubler on a TOKEN template's granted bundle (ADR 0093, 2026-10-08) rides the same
`AbilityGrant` and needs nothing more, but no card needs it yet.

## Amendment 2026-10-23 — a surveil's footprint emits no mill (#2809) · Accepted · S76

The footprint table's `MillCards`, `Surveil` row says a surveil "also emits mill for the cards it puts in the
graveyard (#3013 sub-PR 1)". Since ADR 0013's amendment of 2026-10-23 it does not: surveil is not a mill (CR
701.25a), and its graveyard leg is an ordinary library-to-graveyard zone move. `FootprintSurveil` now declares
`EventSurveil` and `EventZoneMove`, and the conformance test (`footprint_conformance_test.go`) still holds the
declaration to what the step emits. A watcher of milling alone (Zellix, Glowing One) no longer conflicts with a
surveil; a "put into your graveyard from your library" watcher (Colossal Grave-Reaver) still does, through the
zone move it now watches as well.

## Amendment 2026-10-23 — a pay-unless decline can be a key, so a table waiting on the payer is a restore point (#4256)

§6's pay-unless parks its decline on the prompt's `payUnlessFrame` as a closure, with the parsed cost beside it, and a prompt with a frame is not written to a restore point. A table waiting on Rhystic Study's, Smothering Tithe's or Esper Sentinel's payer (CR 118.12a) could be undone but not saved and restored.

**Decision.** `game.RegisterPayUnlessElse(key, fn)` (`game/pay_unless_keyed.go`) registers a decline under an on-disk key, in a new registry that shares the effect-key namespace and is ledgered as `payunless <key>`. `QueuePayUnlessKeyedForEffect(chooser, source, cost, question, decline, carry)` queues the plain mana shape with no frame: the payer (`Chooser`), the card that asked (`Source`), the cost as printed (`PayCost`), the decline's key (`PickThen`) and the carried IDs (`OptionCarry`), all fields the snapshot already writes. `payUnlessFrameOf` builds the frame from that data (the cost re-parsed, the decline looked up by its key when it runs), and every reader of a pay-unless frame goes through it: the resolver, the automatic answer (ADR 0127) and the departure table's decline (CR 800.4f), so a keyed prompt is answered, auto-answered and dropped as a framed one is. On the card side `PayUnless{Else, Carry}` takes the key; `effects.PayUnlessElse` builds the decline's Context from a stand-in for the asking item (its controller, put first on the carry, and its source card), because the item has long resolved when the payer answers.

**Callers.** Rhystic Study, Mystic Remora, Smothering Tithe, Esper Sentinel, Kazuul, Elesh Norn // The Argent Etchings' chapter, Wandering Archaic (the spell on the carry) and Arcum's Whistle (the creature on the carry): every `PayUnless` in the catalog. A decline that asks a "you may" (Rhystic Study, Wandering Archaic) queues it as before; that second prompt is still a closure.

**Not keyed.** The shapes with more on the frame: `UpkeepPayUnless` (the step anchor), `GuardedPayUnless` and counter-unless-pays (a guarded stack item), the any-player offers, may-pay and may-pay-else (an `onPay`), and the non-mana payments.

**Compatibility.** An older binary refuses a file with a keyed pay-unless open (`checkEffectKeys`, `pay-unless decline <key>`). No snapshot field and no closure route is added. **Tests** (`effects/keyed_prompts_restore_test.go`): Smothering Tithe across a strict restore, declined (the Treasure) and paid (none); Rhystic Study across one, declined and drawn; the decline still runs when the payer leaves with the keyed prompt open; an unknown key refused. **Back-out:** giving the keyed prompt its frame back fails `TestSmotheringTithePayUnlessIsARestorePoint` and `TestRhysticStudyPayUnlessIsARestorePoint`.

## Amendment 2026-10-24 — the other pay-unless shapes and the "you may" confirm are keyed (#4264)

The 2026-10-23 amendment above keyed the plain mana pay-unless and listed what it left: the upkeep anchor, the guarded and counter-unless-pays shapes, the any-player offers, may-pay and may-pay-else, the non-mana payments, and the "draw a card?" / "copy that spell?" confirm that Rhystic Study, Mystic Remora and Wandering Archaic queue after a decline.

**Decision.** One registry entry now names both branches of a keyed pay-unless: `game.RegisterPayUnlessBranches(key, onPay, onDecline)` (either may be nil; `RegisterPayUnlessElse` is the decline-only form), and `QueuePayUnlessPromptKeyedForEffect(PayUnlessKeyedPrompt)` is the one door for every shape, which differ only in plain data the prompt already carries or now carries: the step it is owed in (`OwedInStep`, from `InThisStep`: the upkeep "pay or else" and a may-pay about the phase in progress), the stack object it guards (`GuardsStackItem`, read by the branches as `PayUnlessAnswer.Guards`), the life paid with the cost (`LifeCost`), and a non-mana payment as `PendingChoice.PayActionClause`, a new snapshot field (plain data like the rest of `PayAction`, additive within v9, `-update-shape`). `MayPay` is the same prompt with `MayPay: true`, so a payer who cannot be asked runs nothing, where a pay-unless runs its decline. `payUnlessFrameOf` builds the frame from that data; `PendingChoice.PayAction()` reads the clause. `QueueCounterUnlessPaidForEffect` keys the plain "counter that spell" itself (`pay-unless/counter-guarded`, the guarded spell on the prompt), so Daze, Mana Leak and ward's mana half are restore points with no card change; a card's own consequence is `CounterUnlessPaid{Then}` / `GuardedPayUnless{Else}`; a waterbend clause keeps its frame. The any-player offer is `game.RegisterAnyPlayerPays(key, onPaid, onNobody, perPayer)` and `QueueAnyPlayerPaysKeyedForEffect` (ADR 0150, amendment of the same date). The confirm is `game.RegisterConfirmThen(key, fn)` with `QueueConfirmKeyedForEffect`, the key on `pickThen` and the IDs on `optionCarry`; `confirmFrameOf` builds the frame the resolver and the standing answer (`confirmCovered`) read. Card side: `effects.PayUnlessBranches`, `UpkeepPayUnless{Else}`, `MayPay{Then}`, `MayChoice{Then}` with `effects.MayAnswer`. New keys are ledgered `payunless`, `anyplayer` and `confirm`; an older binary refuses a file naming one (`checkEffectKeys`).

**Callers.** The confirm: Rhystic Study, Mystic Remora, Wandering Archaic. Upkeep: Stasis, Haazda Shield Mate, Koskun Falls (a tap), Pact of Negation, every cumulative upkeep that does not flip a coin (one shared key, `pay-unless/upkeep-sacrifice-source`). May-pay: Extort (every extort card), Hellkite Charger, Banon. Guarded: Divert, and every plain counter-unless-pays through the engine's key. Any-player: Dash Hopes, Brain Gorgers, Phantasmagorian, Temporal Extortion.

**Not keyed.** Echo (its decline checks the item's object identity, which the stand-in does not carry), Mana Vault and the other may-pays whose branch reads `SourceObjectForEffect` (a stand-in has no object epoch, so a permanent that left and came back would read as the same one), the remaining `MayPay` and `PayUnless` closure callers (each needs its state moved to data), a cumulative upkeep that flips coins, Pillar Tombs of Aku, the waterbend clause, the per-object any-player offer (`AnyPlayerPaysForEach`, whose legs are `choose_cards`) and every other any-player caller whose consequence reads the stack item. One limit that is not new: a keyed `Wandering Archaic` "copy that spell?" restored after a restart finds no spell to copy, because the snapshot drops the resolving slot (`Game.resolving`) the copy reads; the first prompt's restore (#4256) leaves the same state. (#4270 closed it: the snapshot carries the slot, ADR 0041's amendment of 2026-10-24.)

**Tests** (`effects/keyed_prompts_restore2_test.go`, `keyed_pay_unless_shapes_test.go`, `game/keyed_confirm_rule_test.go`): each prompt across a strict restore (the confirm on Rhystic Study, Mystic Remora and Wandering Archaic, declined and accepted; Stasis paid and unpaid, holding its upkeep; Pact of Negation; Koskun Falls' tap; a cumulative upkeep; Extort paid and unpaid; Hellkite Charger holding its step; Divert holding the guarded spell; Daze; Dash Hopes at the first and again at the second link; Temporal Extortion's per-payer price; Banon's payment and then its discard), a standing answer covering a keyed confirm, and an unknown key refused on every registry. **Back-out:** sending Rhystic Study's confirm back to the closure form fails `TestRhysticStudyDrawConfirmIsARestorePoint`; dropping the step anchor (`OwedInStep`) from the keyed prompt fails `TestStasisUpkeepPromptIsARestorePoint` and `TestHellkiteChargerMayPayIsARestorePoint`; making `KnownConfirmThen` accept every key fails `TestConfirmWithAnUnknownKeyIsRefused`; dropping `PayActionClause` from the keyed prompt fails `TestKoskunFallsTapPaymentIsARestorePoint`; dropping `Guards` fails `TestDivertGuardedPayUnlessIsARestorePoint` and `TestDazeTaxIsARestorePoint`; returning nil from `anyPlayerFrameOf` fails `TestAnyPlayerOfferIsARestorePointAtEveryLink`.

## Amendment 2026-10-24 (second) — the remaining may-pay, any-player, upkeep and echo callers are keyed, and a keyed prompt carries the item that asked it as data (#4264)

The amendment above keyed the shapes and left every caller whose branch read the stack item, the source object's epoch or a Go value on the closure form, because a keyed branch ran against a stand-in item with a controller and a source card and nothing else. That is the gap this closes.

**The asking item is plain data.** `game.AskedItem` (`asked_item.go`) is the part of the item an answer reads: its ID, kind, controller, owner and source card, the object the ability came from (`SourceObject`, the card and the epoch it had, CR 400.7), `SourceTurnOvers` and `SourceEpoch`, the label, the targets, the triggering event, X and the modes. `PendingChoice.Asked` carries it on a keyed pay-unless, may-pay, upkeep, counter-unless-pays or any-player prompt (an additive snapshot field, `pendingChoices[].asked`; `-update-shape`, no fixture edited), the undo clone copies it, and `PayUnlessAnswer.Item` / `AnyPlayerAnswer.Item` hand a branch the item rebuilt from it. The card-side adapters (`payUnlessBranch`, `AnyPlayerConsequences`) run the branch against that item when the prompt has one, so `ctx.Trigger()`, `ctx.Item.Targets`, `ctx.SourceRef()` and `sourceIsNewObject` read what they read under a closure. `PayUnless`, `MayPay`, `UpkeepPayUnless`, `CounterUnlessPaid`, `GuardedPayUnless` and `AnyPlayerPays` attach it themselves. The item carries no `Effect`, no target clause and no `Params`: the effect that asked has run and nothing re-resolves it. `PendingChoice.OptionObjects` (`MayPay.CarryObjects`, `PayUnlessAnswer.Objects`) carries named objects with their epochs for the one caller whose object is not the source (Dance of the Dead's enchanted creature).

**Callers keyed** (every one a `PayUnlessBranches` / `AnyPlayerConsequences` / `AnyPlayerEachConsequence` key appended to the ledger): the remaining 34 `MayPay` callers (the seven "pay, draw a card" cards share `pay-unless/draw-a-card`; Mana Vault, Island Fish Jasconius, Intet, Goblin Vandal, Giant's Amulet and the graveyard returns read the asking item's source object; Hashaton, Inalla, Arahbo, Mendicant Core and Rings of Brighthearth read its trigger; Veinwitch Coven its targets; Ripples of Undeath, Lich's Relic and Goblin Vandal carry IDs); the remaining 17 `AnyPlayerPays` callers (Aether Rift, Barbarian Bully, Nakaya Shade, Desecration Demon, Distant Memories, Icy Prison, Innocent Traveler, Prowling Pangolin, the three Rhystic cards, Soul Strings, Wild Might, Worms of the Earth, Carrion Rats and Wurm, the Argothian Wurm and Shivan Wumpus tuck, and the three "take N damage" sorceries); echo (both answers under one key: a payment announces `EventEchoPaid`, a decline sacrifices unless the permanent is a new object), Heroism, Jace, Multiverse Architect, Pillar Tombs of Aku and the cumulative upkeep that flips coins (Karplusan Minotaur: the coins and the question are worked out from the age counters when the answer arrives); Springheart Nantuko (`PayUnless{Else}` with both answers under one key); Assimilate Essence (a registered key's branches replace the engine's own "counter that spell", so the decline is `Game.CounterIfStillOnStackForEffect`).

**The waterbend clause.** `Ward—Waterbend {4}` is a pay-unless with a `TapPermanentsCost`, whose target spec holds predicates. It is built from two strings, so a keyed prompt carries them (`PendingChoice.PayTap`, a `PayTapSpec` kind and extra cost; additive snapshot field `pendingChoices[].payTap`) and `game.RegisterTapCost(kind, build)` rebuilds the clause (`payUnlessFrameOf`, `PayTapCost`). The kind is an on-disk identity ledgered `tapcost <kind>`; `effects` registers `waterbend`. A counter-unless-pays with a registered clause is keyed by the engine as every plain one is. An older binary refuses a file naming a tap kind it lacks (`checkEffectKeys`, `tap cost <kind>`).

**Still a closure:** `MayPayX` (Flameblast Dragon, Leyline Tyrant: a `choose_number` prompt first), the energy payments (`MayPayEnergy`, `PayEnergyUnless` and the helpers over them), `MayChoice`, ward's life, sacrifice and discard confirms, and the multi-seat discard runs.

**Tests** (`effects/keyed_asked_item_restore_test.go`, each a strict restore with the prompt open): Mana Vault and Dance of the Dead (the object's epoch survives, and a permanent that left and came back is not untapped), echo (paid, declined, and declined after a new object), Karplusan Minotaur, Ripples of Undeath, Hashaton, Lich's Relic, Springheart Nantuko, the Argothian Wurm, Aether Rift, the Unagi's waterbend ward and `TestAskedItemIsPlainData`. Unknown keys are refused for the Vault and for an unknown tap kind. **Back-outs:** removing `LiveZone` from the ward's pick fails `TestSacrificeWardCountersWhenItsPickIsWithdrawn`; dropping `Asked` from the restore half of the snapshot fails the Vault, echo, Hashaton and Wurm tests; making `payUnlessBranch` ignore `r.Item` fails the Vault, echo and Hashaton tests; dropping `Objects` from `payUnlessFrameOf` or `OptionObjects` from the restore fails the Dance test; dropping `f.tap = tapCostOf(c.PayTap)` fails `TestWaterbendWardIsARestorePoint` and `TestUnagiWardPaidByWaterbending`; making `KnownTapCost` accept every kind fails `TestWaterbendWardWithAnUnknownTapKindIsRefused`; computing the coin count as 1 fails `TestKarplusanMinotaurFlipUpkeepIsARestorePoint`; dropping Springheart's carry fails `TestSpringheartNantukoOfferIsARestorePoint`.

## Amendment 2026-10-24 (third) — the `MayChoice` callers and a ward's life, sacrifice and discard confirms are keyed (#4291)

The two amendments above keyed the confirm (`game.RegisterConfirmThen`, `QueueConfirmKeyedForEffect`, `effects.MayChoice{Then}`, `effects.MayAnswer`) and gave a keyed pay-unless, any-player or upkeep prompt the item that asked it as data (`game.AskedItem`). They left about ninety `MayChoice` callers on `OnYes` / `OnNo` closures, and a ward's three non-mana legs on `OnAccept` / `OnDecline`, so a table waiting on any of them could be undone but not saved and restored. This moves all of them.

**The confirm carries what a branch reads.** `ConfirmPrompt` gains `Asked` (the asking item, `NewAskedItem`), `Word` (the one string of the card's text) and `Objects` (objects with their epochs); `QueueConfirmKeyedForEffect` writes them to the prompt (`PendingChoice.Asked`, `PickMatchArg`, `OptionObjects`: fields that already exist and are already in the snapshot, so there is **no snapshot-shape change**) and `confirmFrameOf` hands them to the answer as `ConfirmAnswer.Item`, `.Word`, `.Objects`, beside the existing `.Carry` and the new `.LifeCost` (the life the prompt declares). `effects.MayAnswer` runs the body against a copy of the asking item when the prompt has one, and `MayChoice` always attaches it. `MayChoice` gains `Word` and `Objects`; `MayYes` and `MayYesNo` are the one-body and two-body forms. A keyed answer sees the item without its target and mode clauses, so `ctx.LegalTargets()` is an existence check there: the asking code works out the target while it still has the clauses and carries it. That is safe because a table with a confirm open does not move: the choice gate holds every other action until it is answered.

**Shared keys.** Where several cards print the same consequence they share one registered key and carry their number or name on the prompt (`may_shared.go`): `confirm/draw-cards` (Bringer of the Blue Dawn, Spiritual Focus, Heartwood Storyteller, Tataru Taru), `confirm/gain-life` (Deathgreeter), `confirm/create-tokens` (Herd Baloth, Scurry Oak, Darien), `confirm/copy-this-spell` (Chain of Smog, Chain of Vapor, Sevinne's Reclamation), `confirm/pay-life-draw` (Call of the Ring, Erebos, Crossway Troublemakers, Gix), `confirm/search-named-library-or-graveyard` (Ajani's Aid), `confirm/fabricate` (Angel of Invention and every Fabricate card), `confirm/laccolith-blocked-damage` (the four Laccolith creatures). Every other caller has a key of its own, and a recursive "ask each player in turn" caller (Kwain, Model of Unity, Mog, Myriad, Snort, the Second Doctor) carries its two lists in one `Carry`, split at a `uuid.Nil` (`joinCarry`, `splitCarry`), and registers its key in `init`.

**Ward.** `confirm/ward-pay-life` reads the life off the prompt, `confirm/ward-discard` the count and "at random" off its Word. A sacrifice cost holds a predicate, a function, so it cannot ride a prompt. `WardSacrifice` registers, once per printed label, `confirm/ward-sacrifice-<slug>` and the pick it chains, `choose-cards/ward-sacrifice-<slug>`, and the label IS the cost: a second cost with the same label must be the same cost (a different count panics). In each leg the targeting spell is the carried stack ID, the payer the chooser and the warded permanent the source. The chained pick opts into a **live-zone re-check** that a keyed `choose_cards` pick did not have: `ChooseCardsPrompt.LiveZone` is written to `PendingChoice.ChooseLiveZone` (a new additive snapshot field, `-update-shape`), `checkChooseCardsPicksLocked` and the sweep that withdraws a pick whose candidates have all left (`pruneCardSetChoicesLocked`, #1045) read it through `PendingChoice.liveZone`, and the withdrawal runs the continuation with nothing picked, which counters the spell (#1225). Without it a keyed sacrifice pick would wedge the table when the payer's creatures leave under it.

**Ledger and rollback.** 105 keys are appended to the ledger (`confirm`, `choose`), none renamed or reused, and one snapshot field is added (`chooseLiveZone`); a binary from before this change refuses a restore point naming one (`checkEffectKeys`). **Still a closure:** the `OnYes` / `OnNo` form of `MayChoice` itself (the engine still supports it; no catalog card uses it), `MayPayX`, the energy payments, and the closure-form confirms outside `MayChoice` and ward (the `QueueConfirmForEffect` callers that are not "you may": Sylvan Library's, the CR 616 optional-replacement prompt).

**Tests** (`effects/may_choice_keyed_restore_test.go`, each a strict restore with the prompt open, then the answer on the restored table): one caller per shared key, the Second Doctor, Kwain and Myriad (the carried lists and the attacker's object), Necroskitter (the trigger's event), the life ward, the sacrifice ward at both legs, the discard ward and the at-random discard, and the unknown-key refusals. **Back-outs:** removing `LiveZone` from the ward's pick fails `TestSacrificeWardCountersWhenItsPickIsWithdrawn`; dropping `Asked` from `QueueConfirmKeyedForEffect` fails the Necroskitter test; dropping `Word` from it fails the draw, fabricate and discard-ward tests; dropping `LifeCost` from `confirmFrameOf` fails the pay-life-draw and life-ward tests; dropping `Objects` fails the Myriad test; making `MayAnswer` ignore `r.Item` fails the Necroskitter test; `joinCarry` without its separator fails the Second Doctor test.

## Amendment 2026-10-24 (fourth) — the remaining closure confirms are keyed (#4298)

The third amendment keyed every `MayChoice` caller and a ward's legs. Fourteen confirms still queued `QueueConfirmForEffect` with `OnAccept` / `OnDecline` closures, so a table waiting on one could be undone but not saved and restored. All fourteen now go through `QueueConfirmKeyedForEffect` (engine callers) or `MayChoice{Then}` (card callers), each answer a `confirm/<name>` key.

**Engine callers.** `confirm/opening-hand-offer` (`opening_hand.go`, ADR 0133): the card is the prompt's source and its `OpeningHandAction` is read from the catalog again when the answer arrives, so the prompt carries nothing a catalog row does not have. The offer's words name a card in a hidden zone, so `PendingChoice.private` is now **written to the snapshot** (`pendingChoiceSnapshot.Private`, `omitempty`, an additive field within v9, recorded with `-update-shape`); before, every prompt that set it held a closure and was never saved. `confirm/exiled-creature-battlefield-or-hand` (`exiled_card_chapters.go`, The Creation of Avacyn III): the exiled card is the carried ID. `confirm/explore-graveyard` (`explore.go`, CR 701.44a): the revealed card and the explorer are the carried IDs, and EventExplored (CR 701.44b) is emitted by the answer. `ExploreForEffect` loses its `then` parameter, and `Explores` its `Then` field: no catalogued card passed one, and a continuation on the question is what kept the table from being saved. A card that wants something after an explore watches `EventExplored`.

**Card callers** (all `MayChoice{Then}`, so the prompt carries the asking item as `AskedItem`): Ponder (`confirm/ponder-shuffle`, the draw on both branches), Portent (`confirm/portent-shuffle`, the library's owner carried), Lurking Predators (`confirm/lurking-predators-bottom`, the revealed card carried), Obeka's "end the turn" (`confirm/end-the-turn`, asked of the active player), Sephiroth, Fallen Hero (`confirm/sephiroth-cell-counter`, the target is found while the item still has its clauses and carried), Lazav, Familiar Stranger (`confirm/lazav-familiar-stranger-copy`, the exiled card carried and its printed values read from it when answered), Channel Harm (`confirm/channel-harm-deal`, the target carried, the prevented damage the Word), Reckless Endeavor (`confirm/reckless-endeavor-result`, the two rolls the Word). `MayChoice` gains `DeclineEndsLoop`, the bot hint Channel Harm's prompt already declared.

**Loops are data on the prompt.** Tainted Pact (`confirm/tainted-pact-take`) carries the card it just exiled and the names exiled so far, one per line, as the Word: a no repeats the step with that list, and the process still ends on a second card with the same name after a restore. Sylvan Library (`confirm/sylvan-library-pay-or-top`) carries the chosen cards still to settle; the answer pays and asks about the next, or tucks the card and asks, through the same `ThenSteps` as before. Tempt with Discovery (`confirm/tempt-with-discovery-search`) carries the opponents still to ask after the one asked; `b07TemptWithDiscoveryOffer` takes a `Context` rather than a game, the caster being the asking item's controller.

**Ledger and rollback.** Fourteen `confirm` keys are appended, none renamed or reused, and one snapshot field is added (`private`). A binary from before this change refuses a restore point naming one (`checkEffectKeys`), and would drop `private` from a prompt it did restore. `closure_fields.txt` is unchanged: `confirmResume` keeps its census count because `MayChoice`'s own closure form (the `OnYes` / `OnNo` fields no catalog card uses) and tests still queue closure confirms. **Still a closure:** that form, and the prompts that chain into these confirms: Ponder's look-at and Portent's put-in-library `Then`, Sylvan Library's and Lazav's choose-cards picks, and the searches in Tempt with Discovery. The London-mulligan bottom pick (`mulligan_order.go`) also sets `private` and is still a closure.

**Tests** (`effects/confirm_closures_keyed_restore_test.go`, each a strict restore with the prompt open, then the answer on the restored table): the opening-hand offer (private after the restore, both answers), explore (both answers, the explorer's counter and event), The Creation of Avacyn III (both answers), Ponder (both answers, the draw on each), Portent, Sylvan Library (restored at the first payment and again at the second), Tainted Pact (restored at each prompt; and the duplicate-name end after a restore), Lurking Predators, Obeka, Sephiroth (both answers), Lazav, Channel Harm (both answers), Reckless Endeavor (both answers), Tempt with Discovery (restored at two opponents), the `DeclineEndsLoop` hint, and an unknown-key refusal for the opening-hand offer, explore, the chapter, Ponder, Sylvan Library, Tainted Pact and Tempt with Discovery. **Back-outs, each failing the test named:** dropping `Private` from the capture fails the opening-hand test; dropping the explorer from explore's carry fails the explore test; making the opening-hand answer take no action fails the opening-hand test; a decline that does not put the exiled card into the hand fails the chapter test; a Ponder that draws only on a yes fails the Ponder test; carrying only the first Sylvan Library card fails its test; Tainted Pact's Word as the latest name alone fails its duplicate-after-restore test; dropping `Carry` from Tempt, Lazav, Sephiroth, Portent, Lurking Predators or the `Word` from Channel Harm fails each card's test; swapping Reckless Endeavor's assignment fails its test; an `end the turn` answer that does not end it fails the Obeka test; dropping `DeclineEndsLoop` from `applyKeyed` fails the hint test.

## Amendment 2026-10-24 (fifth) — the prompts that lead into the keyed confirms are keyed (#4301)

The fourth amendment keyed the confirms and listed what still chained into them through a closure. Four of those are keyed now, so a table is a restore point from the first prompt of Ponder, Portent, Sylvan Library and Lazav, Familiar Stranger, and from the London mulligan's first prompt (ADR 0168, amendment of the same date).

**A look-at-top has a keyed "then".** `LookAtTop` gains `ThenTail` (a `game.KeyedTail`, as `Scry.ThenTail` and `Surveil.ThenTail`; `Then` wins if both are set) and `Game.LookAtTopKeyedForEffect`. The prompt kind is `look_at_top`, which now carries `PendingChoice.scryThen` to a restore point: `ScryThen` is written for a scry, a surveil and a look-at-top (`carriesLookAtThen`, which replaces `isScryOrSurveil`), its key riding `PickThen`. A look-at-top with no "then" (Sensei's Divining Top, Soothsaying, Discombobulate) holds no continuation and was always a restore point. Ponder's "then" is the tail `ponder/ask-shuffle`, with the asking item as its data (`Context.ItemTail`), and asks the `confirm/ponder-shuffle` question of the fourth amendment.

**An ordering prompt has one too.** `PutInLibrarySpec`, `PutInLibraryInAnyOrder` and `LookAtLibraryThenPlace` gain `ThenTail`. A `put_in_library` prompt queued with one holds no `libraryOrderResume` closure: it carries `PendingChoice.libraryOrderKeyed` (how the cards move, `from` / `depth` / `counter`, and the tail), written as `pendingChoiceSnapshot.LibraryOrder` with the tail's key in `PickThen`, and `ResolvePutInLibrary` rebuilds the placement from it (the chooser is the prompt's). Portent's "then" is `portent/ask-shuffle`, with the library's owner as its carried ID.

**Two picks are keyed `choose_cards`.** Sylvan Library's "choose two cards drawn this turn" is `choose-cards/sylvan-library-chosen` (`LiveZone: ZoneHand` keeps the closure form's hand re-check; the chooser and source are the prompt's, so the chain runs against `keyedContext`, as the payments after it already did). Lazav's "you may exile a card from a graveyard" is `choose-cards/lazav-familiar-stranger-exile`.

**Ledger and rollback.** Six keys are appended (`choose` x3, `tail` x3: `ponder/ask-shuffle`, `portent/ask-shuffle`, `london-mulligan/cards-down`), none renamed or reused. Two snapshot fields are added within v9 and recorded with `-update-shape`: `pendingChoices[].libraryOrder` and `seats[].mulliganBottoming`. A binary from before this change refuses a restore point naming one of the keys (`checkEffectKeys`; a `put_in_library` prompt must carry its `LibraryOrder` and a tail it registers). `closure_fields.txt` is unchanged: `libraryOrderKeyed` is plain data.

**Still a closure.** The search prompt itself: Tempt with Discovery's searches have had a `ThenTail` since #4253 slice 4, but the prompt (`PendingChoice.searchResume`) is not keyed, so a table waiting on one of its four searches is still not a restore point (a separate slice). The closure forms of `LookAtTop.Then`, `LookAtLibraryThenPlace.Then` and `PutInLibrarySpec.Then`, which other cards use. And two pauses inside the keyed cards that run closures when they happen: a commander tucked by Sylvan Library asks its owner about the command zone (CR 903.9) through `TuckToLibraryThenForEffect`'s continuation, and Lazav's exile can stop on a CR 616 prompt through `ExileTarget.Then`.

**Tests** (`effects/chained_prompts_keyed_restore_test.go`, each a strict restore with the prompt open, then the answer on the restored table): Ponder (restored at the look, then at the question, both answers, the draw on each, the kept order drawn), Portent (restored at the order prompt, then at the question with the owner carried, both answers), a look-at-top with no "then", Sylvan Library (restored at the pick, then at each payment; the pick still refuses a stranger and a short set), Lazav (restored at the pick, accept and decline), and an unknown-key refusal for each prompt. **Back-outs, each failing the test named:** Ponder's `ThenTail` back to a closure fails `TestPonderLookIsARestorePoint`; Portent's, `TestPortentLookIsARestorePoint`; Sylvan Library's `ThenKey` back to a closure fails `TestSylvanLibraryPickIsARestorePoint`; Lazav's, `TestLazavFamiliarStrangerPickIsARestorePoint`; `carriesLookAtThen` without `look_at_top` fails Ponder's test; `ResolvePutInLibrary` ignoring `libraryOrderKeyed` fails Portent's.

## Amendment 2026-11-12 — a became-target event names the keyword ability that targeted (#5651) · Accepted

"Whenever a creature you control becomes the target of a backup ability, copy that ability" (Mirror-Shield Hoplite) has
to tell a backup ability from every other triggered ability. The 2026-10-15 (seventh) amendment's `Event.TargeterKind`
says "triggered" and no more. CR 702.165a: "Backup is a triggered ability. 'Backup N' means 'When this creature enters,
put N +1/+1 counters on target creature. …'", so on the stack it is an ordinary enters trigger, and what makes it a
backup ability is the row it came from.

### Decision

1. **`Event.TargeterKeyword`** is stamped by `emitBecameTargetLocked` beside `TargeterKind`, once for the whole fan-out.
   It is the `TriggeredAbility.Keyword` of the catalog row the targeting item names (`targeterKeyword`, `game/backup.go`):
   a triggered item whose body is `catalog/triggered`, resolved through its `Params.Ability` ref against the running
   catalog (ADR 0041 P9). A spell, an activated ability, a keyed engine trigger, an unkeyed legacy `Build` and a ref the
   catalog no longer has all read empty, which matches nothing.
2. **Nothing new is carried on the stack item.** The row already says which keyword it is and the item already names
   its row, so a restored item answers as the original did, and so does a copy: `createAbilityCopyLocked` keeps `Body`
   and `Params`, and CR 707.10 says a copy "copies both the characteristics of the spell or ability and all decisions
   made for it". A copy of a backup ability is a backup ability.
3. **`game.KeywordBackup`** (`"backup"`) is stamped by `effects.Backup` and nowhere else. It is not a `canonicalKeywords`
   token: backup has no keyword chip, so `abilityRowsOf` keeps the row, as it does for cumulative upkeep (#3869).
4. **The predicate** is `creatureYouControlBecameTargetOfABackupAbility` in `mirror_shield_hoplite.go`: a card target, a
   creature controlled by the source's controller, `TargeterKeyword == KeywordBackup`. Whose backup ability it is does
   not matter, as printed. The body is the existing `copyTheTriggeringAbility`; the copy has the original's source
   (CR 707.10b: "A copy of an ability has the same source as the original ability"), so "if that's another creature" is
   asked of the creature with backup and the abilities granted are that creature's.
5. **"This ability triggers only once each turn"** is the existing `TriggersOnlyOnceEachTurn`. The copy naming a creature
   its controller controls is a second became-target event with the same keyword, and the gate declines it.
6. **Snapshot.** `events[].targeter_keyword` and the same field inside every embedded trigger event are additive under
   v9 and omitted when empty. A binary that drops the key reads old events as naming no keyword, which only means an
   older Hoplite trigger does not fire for them. No wire, effect-key or closure-field change.

**Back-outs.** Without the stamp in `effects.Backup`, or without the read in `emitBecameTargetLocked`,
`TestMirrorShieldHopliteCopiesTheBackupAbilityAtANewTarget` and its siblings fail; without the row lookup
`TestTargeterKeywordReadsTheCatalogRow` fails; without the `KeywordBackup` exemption in `abilityRowsOf`
`TestBackupKeepsItsAbilityRow` fails.

## Amendment 2026-11-20 — every pay-unless a resolution asks holds the table; §6's latitude is retired (#5793) · Accepted · S82

### What was wrong

§6 let the table play on while a `pay_unless` was open, for Rhystic Study's reasons: the ability has left the stack, the question is another player's, and neither answer reads the step. #951 (a decline that counters a stack object) and #997 (the upkeep pay-or-else) took two shapes back out of that latitude. Every other pay-unless kept it, including shapes §6's reasons never covered. #5793 reproduced it with a real engine: a sorcery reading "return target creature to its owner's hand unless its controller pays {1}. Draw a card." drew the card and went to the graveyard before the payer answered. Then any seat could pass, the step could end, and the bounce landed whenever the payer got round to answering. Crystal Shard's activated ability behaved the same way. So did Arcum's Whistle (the forced attack could be answered after declare attackers), Waterbending Lesson (the discard), Combustion Man and Kazuul (the destroy and the Ogre after blockers) and Elesh Norn // The Argent Etchings (the life loss). The six Prophecy "Rhystic" spells were left out of the catalog for this reason.

The rules have no latitude here. CR 118.12 and 118.12a make the payment "a cost, paid when the spell or ability resolves". CR 608.2g lets the payer activate mana abilities in the middle of that resolution. CR 117.3b gives the active player priority only after the spell or ability resolves. The resolution is not finished until the payer answers, so nobody may act and the step may not end in the meantime. ADR 0150 decision 2 already said the same of the any-player offers: "That latitude only makes sense when nothing on the board waits on the answer."

### Owner decision (2026-11-19, on #5793)

Option 1 of the four the findings listed: **the engine derives a step halt for every keyed pay-unless asked mid-resolution**, this amendment retires §6's latitude, and ADR 0127 is amended in the same change so that "Always / Never pay" still answers the step-owed prompts it covered before (Rhystic Study and the rest). Ashling, the Limitless moves to `UpkeepPayUnless` under #997. The other options were narrower halts: everything except an opponent asked by a trigger; spells and activated abilities only; or a card-side `PayUnless.InThisStep` flag, which would bring back the per-card switch #997 removed.

### Decision

1. **A pay-unless a resolution asks is owed in the step it is asked in.** `QueueChoiceForEffect` stamps the prompt `midResolution` when a resolution is open and the prompt belongs to it (#1289, `resolution_pause.go`). For a `pay_unless` so stamped that names no step yet, it also sets `PendingChoice.OwedInStep` to the cursor (`Game.oweResolutionPayUnlessInStepLocked`, `server/internal/game/resolution_pay_unless.go`). This is every door, because they all reach `QueueChoiceForEffect`: plain `PayUnless`, `PayUnlessBranches`, `MayPay`, the waterbend and non-mana payments, `CounterUnlessPaid` and `GuardedPayUnless` (still guarded too), and an any-player link, whose next link takes the same anchor.
2. **Nothing else had to change.** #997's gate reads the anchor (`ChoicePromptBlocksTable`), so the prompt blocks `advance_step`, `pass_priority` and `pass_turn`, and `internal/legal` offers the other seats nothing. A blocking stamped prompt holds the resolution open (`pausedResolutionChoiceLocked`), so a spell's later steps (#4012), its exit (#3613) and the CR 704.3 boundary wait. The answer's own `runStateChecksLocked` then resumes them. A bot answers it through the ordinary pay-unless policy, as it already answered the upkeep and guarded shapes. The client already draws every `pay_unless` for its chooser, whether or not it blocks.
3. **The kind row is unchanged.** `choiceGateDecisions[pay_unless]` stays `false`. It is still the answer for a prompt queued outside a resolution, which is rare: a test, a restore point written before this change, or a branch that runs after its resolution has closed. The halt is a fact about the prompt, derived as #951's and #997's are, and a card cannot declare it.
4. **It cannot wedge a table, for #997's reason.** The anchor is a live comparison with the cursor and cannot outlive its step. Every pay-unless has an always-legal answer (decline), and a departing payer's prompt is settled by the departure table (CR 800.4f).
5. **Snapshot.** No change. `OwedInStep` and `midResolution` are already carried. A restore point from before this change keeps its open pay-unless as it was (unanchored), and a new one restores held (`TestADerivedAnchorSurvivesARestore`, `TestPayUnlessOnAResolvingSpellIsARestorePoint`). No effect key, wire field or closure route is added.

### What changes for players

Rhystic Study, Mystic Remora's Rhystic half, Smothering Tithe, Esper Sentinel and Wandering Archaic now hold the table while their payer decides, like any other question asked during a resolution. §6's "you paying for that?" while the next spell is already being cast is gone. Without a standing answer, the payer answers before anyone else acts. With one (ADR 0127's amendment of this date), the server answers at once, as before. Crystal Shard, Arcum's Whistle, Waterbending Lesson, Combustion Man, Kazuul and Elesh Norn's consequences now land inside the resolution that asked, before anyone gets priority. The six Prophecy cards (Rhystic Lightning, Rhystic Syphon, Rhystic Deluge, Excise, Withdraw, Flay) can be written with plain `PayUnless{Else}` inside `ResolveSteps`. They are left for a card batch.

Ashling, the Limitless already asks through `UpkeepPayUnless` (#5803), so it needs no change here.

### Tests

`game/resolution_pay_unless_test.go`: the anchor, the gate, the held resolution and the answer finishing it; the anchor across a strict restore; ADR 0127 coverage kept for the derived anchor and still refused for the card's own. `game/resolution_pause_test.go`: a pay-unless the resolution asks now holds the sweep, and one queued outside a resolution does not. `effects/pay_unless_resolving_spell_test.go`: #5793's reproduction (on f2353f118) with its assertions turned round, on a test sorcery with a later instruction (declined, paid, and across a strict restore) and on Crystal Shard. Card tests that walked past an open pay-unless now answer it first: Kazuul (two triggers, answered one at a time), Banon, Aphelia and Elenda and Azor (an attack or end-step offer), Urza's Sylex and Nihil Spellbomb (the sacrifice or exile cost's trigger resolves above the ability), Lifecrafter's Bestiary, the blue draw deck smoke test, Mystic Remora's Rhystic half (now step-owed and still keyed), and Wandering Archaic, whose #4276 "the table moved on" tests became "the table waits". **Back-out:** dropping the stamp in `QueueChoiceForEffect` fails `TestAPayUnlessAResolutionAsksIsOwedInItsStep` and `TestPayUnlessOnAResolvingSpellHoldsTheTable`. Stamping it before the ADR 0127 key fails `TestADerivedAnchorKeepsAStandingAnswer`.

## Amendment 2026-12-11 — a landfall row reads its filter, and a choice between inert tokens has a footprint (#3556) · Accepted · S82

### What was wrong

After #3540 the eight seeded arena games still raised 63 CR 603.3b ordering prompts, and Tireless Provisioner was in
9 of them. Its "create a Food token or a Treasure token" had no footprint, but describing it was not enough (the
2026-10-14 attempt on #3556). The reactor rule (`reactorLocked`) matched a trigger row by event kind alone: every
landfall row watches `EventETB`, Provisioner's token emits `EventETB`, so the check reported "Tireless Provisioner
watches permanents entering the battlefield" and kept the prompt for its own landfall batch, beside Tatyova, Courser of
Kruphix, Rampaging Baloths or Tireless Tracker. A landfall ability (CR 207.2c) cannot trigger on a Treasure.

### Owner decision (2026-12-11, on #3556)

Option 1 of the two the issue listed: a filter-aware reactor for landfall, under this amendment. Option 2 (leave
Provisioner prompting) was declined.

### Decision

1. **A trigger row may declare its entry filter as data.** `TriggeredAbility.EntryWatch` (`Land`, `YourControl`) says
   which permanents entering the row sees. The zero value declares nothing. `effects.Landfall` sets
   `{Land: true, YourControl: true}`, so `LandfallPaying` does too. The field is plain data, never a func: it adds no
   route from `Game` to a closure. It is a promise the check relies on, like `ReplacementEffect.EntryOnly` (the
   2026-10-14 second amendment). `TestEntryWatchRowsMatchOnlyTheirFilter` (`effects/tests/to`) probes every catalog
   row that declares one. It fails if the row's `AppliesTo` matches an artifact or a creature entering, or, for
   `YourControl`, a land entering under an opponent's control.
2. **A token step says whether its template is a land.** `FootprintStep.TokenNonland` is set by
   `game.FootprintTokenStep`, which every token footprint now builds through, when the template names its types and
   land is not one of them. The zero value is the conservative one. A token step records one entry under the item's
   controller, since a token enters under the control of the player who created it (CR 111.2).
3. **The reactor sets a landfall row aside when no land can enter** (`entryWatchSetAsideLocked`). A row is set aside
   when all of these hold: it declares `EntryWatch.Land`; `EventETB` is the only kind it watches that the batch
   causes; every item that emits `EventETB` recorded what enters; and no recorded entry might be a land under the
   row's controller (any controller, without `YourControl`). Every other watcher is read exactly as before.
4. **A type-changing static undoes it.** A static on the battlefield or an emblem in layer 4 (CR 613.1d) or layer 1
   (CR 613.1a) could give the entering token the land type (Life and Limb makes every Saproling a Forest land). With
   one in play, every entry counts as a possible land (`boardChangesTypesLocked`). A continuing effect from a
   resolution locks in its objects before the token exists (CR 611.2c). One that does not is a scoped effect, which
   already makes the board opaque.
5. **`FootprintCreateOneOfTokens`.** "Create one of these tokens", picked as the step resolves (CR 608.2c), declares one
   `FootprintCreateToken` option per template in `Options`. The check reads the step as every option at once, the
   union of what any answer can do. Each option is held to the same `tokenTemplateInert` test as a token step of its
   own, and an option that is not a single plain token step leaves the item undescribed.
   `effects.CreateFoodOrTreasureStep` declares it. Tireless Provisioner and Ant-Man's Army both use it, and Ant-Man's
   Army's card-local step is retired. The answer is still the keyed `option-pick/tireless-provisioner-token`
   continuation, unchanged.
6. **Snapshot.** No change. `EntryWatch`, `TokenNonland` and `Options` live on catalog rows, which are derived at
   boot and never written to a restore point. No effect key is added, renamed or removed, and no wire field or
   closure route is added.

### What it does not fix

Uro, Titan of Nature's Wrath still asks for its own pair (the sacrifice and the gain, draw and land drop). The land
drop is a resolution-time "you may" that puts an unknown card onto the battlefield, which no footprint describes. Any
batch with an undescribed row keeps the prompt. The landfall batch that Uro's land drop causes now goes on without
one when its rows are described.

### Tests

`effects/tests/to/trigger_independence_landfall_test.go`:
- Tatyova and Provisioner on one land, and the landfall batch from Uro's land drop, no longer ask
  (`TestTatyovaAndProvisionerOnOneLandDoNotAsk`, `TestUrosLandDropIntoLandfallDoesNotAsk`). The second also pins that
  Uro's own pair still asks once.
- The same batches still ask beside a real artifact-entry watcher, Reckless Fireweaver, with the reactor reason
  counted.
- They also still ask beside Impact Tremors (no filter declared) and beside Life and Limb (a type-changing static).
- The probe of every `EntryWatch` row, and the footprint and filter declarations of Provisioner and Tatyova.

`game/trigger_independence_entry_test.go`: the entry facts (`mayLetALandEnter`) and the nonland reading of a
template. `footprint_conformance_test.go` resolves `CreateFoodOrTreasureStep` against its declaration.

The change only removes reactor matches. No batch that skipped its prompt before can start asking.

**Back-outs.** Making `entryWatchSetAsideLocked` return false fails `TestTatyovaAndProvisionerOnOneLandDoNotAsk` and
`TestUrosLandDropIntoLandfallDoesNotAsk`. Making `boardChangesTypesLocked` return false fails
`TestALandfallBatchStillAsksBesideATypeChangingStatic`.

## Amendment 2026-12-17 — a "never" seat's batch takes the suggested order (#6721) · Accepted · S75

Issue [#6721](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6721). Amends owner decision 2 of the #1968
amendment above for `never` seats.

### What was wrong

Since #6695 every trigger-order prompt carries `trigger_order_suggested`: the batch sorted by the rules the bot
orders its own batches with (`protocol/trigger_order_suggest.go`: a scry before the draw it improves, life gain
before lethal damage, tokens before what counts them). A `never` seat was never prompted, so its batch went on
the stack in the order it triggered and never got that benefit: Temple of Mystery's scry could resolve after
Tatyova's draw.

### Owner decision (2026-12-17)

Option (a) of the issue: a `never` seat gets each batch in the view's suggested order, applied as an ADR 0127
automatic answer and logged "(automatic)". Manual ordering stays available by switching mode. Rejected: moving
the trait reading into a leaf package the engine can import (b), and a fourth mode beside `never` (c).

### Decision

1. **The drain queues the prompt.** For a `never` seat, `drainPendingTriggersAPNAPLocked` asks the default mode's
   question (`triggerOrderAskWhyLocked(items, when_it_matters)`). A batch the default would skip (one trigger,
   identical copies, a source-blind or independent batch) still goes on in the order it triggered, logged as
   before (`triggers_ordered`, call `never`). A batch whose order could change the game is queued as an ordinary
   `trigger_order` prompt, with its reason sentence, and holds the drain like any other (CR 603.3b is APNAP). It
   is not counted in `cmdctrl_trigger_order_prompts_total`, since the player never sees it.
2. **The room answers it at once.** `autoAnswerRuleLocked` has a third rule beside a standing answer and a
   remembered order: `autoAnswerSuggested`, read from the chooser's mode rather than filed under a key, so it
   comes before the memory and `set_auto_answers` cannot set it. `Room.autoAnswerLocked` sees it
   (`Game.TriggerOrderSuggested`), asks the view for the order (`protocol.SuggestedTriggerOrder`, the
   `trigger_order_suggested` the prompt would show), and answers with `Game.AutoAnswerTriggerOrder`. The engine
   cannot import `protocol`, which is why the room computes it. An order that is not exactly the prompt's items,
   or none (a caller with no view, such as `effectstest.AutoAnswerAll`), answers in the order the batch
   triggered: the old behaviour.
3. **It is an automatic answer.** Its own commit, the chooser's free undo, and an `auto_answer` log line with call
   `order` and the labels in resolution order: "Alice ordered Temple of Mystery — scry 1, then Tatyova, Benthic
   Druid — gain 1 life and draw a card (landfall) (automatic)". It carries **no** `auto_answer_key`, because no
   standing answer was filed: the chooser's notice, which needs a key, does not appear, and nothing offers an
   "Ask me next time" that would forget an unrelated rule. Undoing it marks the prompt asked by hand
   (`MarkAskedByHand` now marks an unkeyed trigger-order prompt too), so the player orders that batch themselves,
   with the suggestion preselected. A remembered order is not applied to a `never` seat, as before.
4. **Who gets it.** A human seat no one else controls, with no loop notice up (ADR 0127 §7): `neverSeatGetsSuggestionLocked`.
   A bot seat never sets the mode; if one did, it keeps the old path. A controlled seat's batch is ordered by its
   controller's mode (ADR 0167 §4), and a controller in `never` keeps the old path too, since the room's automatic
   answers are never given for a controlled chooser.
5. **Manual control.** Switching to "Ask only when the order matters" or "Always ask" gets the prompt back. CR
   603.3b gives the order to the controller; this changes which order the game picks for a player who asked it
   to pick, not what any player may choose.

**Snapshot and wire.** No new field. The prompt is an ordinary `trigger_order` prompt, open only inside the commit
that raised it; a restore point taken between the two commits restores it, and the next commit answers it.
No closure route is added.

### Tests

- `ws/trigger_order_never_test.go`: a `never` seat with Tatyova, Benthic Druid playing Temple of Mystery gets the
  scry above the draw with an `(automatic)` order line and no key, a free undo, and after the undo a prompt asked
  by hand with the scry suggested first; a batch whose scry was collected first is reordered (this test fails
  without the change); an `always` seat is still asked; a one-trigger batch raises no prompt and no automatic
  answer.
- `game/trigger_order_mode_test.go`: the three modes on two different triggers (a `never` seat's prompt is
  answered for it, in the order they triggered when no order is given), APNAP beside a default seat, a `never` bot
  seat keeps the old path, and a given order is placed and logged with no key.
  `trigger_order_memory_test.go`: `never` still leaves a remembered order unused.
  `trigger_order_logged_test.go`: a `never` seat's skipped batch is still logged as its choice.

## Amendment 2026-12-23 — a later player's announcement waits for the earlier players' (#7468) · Accepted · S75

Issue [#7468](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7468).

### What was wrong

When one event triggered abilities with something to announce for several players, the harvest opened every player's
prompt at once. The #1529 hold placed the batch in APNAP order, but the choices could come in any order, so a
non-active player could lock in targets before the active player had chosen theirs. CR 603.3b has each player, in
APNAP order, put their abilities on the stack, choosing modes and targets as they do (CR 603.3c, 603.3d), and CR 101.4b
says "a player knows the choices made by the previous players when making their choice."

### Owner decision (2026-12-23)

Later players wait.

### Decision

1. **A prompt waits while an earlier player is still announcing** (`Game.ChoiceWaitsFor`, `game/announce_turn_order.go`).
   It covers the prompts the #1529 hold covers: a trigger's "you may", modes, targets, and a doubler's additional taps.
   Earlier is by the ability's controller, not by who answers: a target an opponent chooses is part of its
   controller's turn to announce. One player's own prompts never wait for each other.
2. **A waiting prompt isn't asked.** It is left out of `pending_choices` and of the legal moves, no standing answer
   (ADR 0127) is given for it, and an answer is refused with `ErrEarlierPlayerChoosing`.
3. **Nothing is stored.** The wait is read off the open prompts each time. So a restored or undone game waits the same
   way with no snapshot field, a player who leaves stops holding the others, and a choice that opens a new
   announcement for an earlier player makes the later ones wait again (CR 101.4d).
4. **Placement is unchanged**: still APNAP, once every announcement is answered.

**Rejected:** a `waiting_for` field on the prompt, stored and on the wire. Every client and bot reads a
`pending_choices` entry of its own as an answer it owes, so each would need to learn that some aren't. The waiting
player is told by `trigger_turns` instead (point 5).

5. **The table is told.** `trigger_turns` names whose abilities are being announced and whose wait, in turn order. The
   dock's status line reads "choosing for Alice's triggers, then Bob's" for everyone without a prompt of their own.

**Consequence.** A table with triggers for several players answers them one player at a time, which is slower than all at
once.

### Tests

- `game/announce_turn_order_test.go`: both battlefield orders, the refused early answer, a copy of the game, APNAP
  placement, and the wait ending when the earlier player leaves.
- `legal/announce_turn_order_test.go`: the waiting prompt is on neither the wire nor the move list until its turn.

## Amendment 2026-12-24 — an intervening "if" that reads a life total or a hand (#7660) · Accepted · S83

Issue [#7660](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7660).

### What was wrong

`CondBoard` (the #3033 amendment above) declares a read of the battlefield, and `boardConditionSees` therefore ignores
a life gain and a draw. 40 cards had a `CondBoard`, or a count declared the same way, whose test read a life total or a
hand. "When it matters" then skipped the order prompt for a batch whose order decided whether the "if" still held:

- **Life.** Convalescent Care at 5 life beside Fountain of Renewal: 9 life and a card, or 6 life and no card.
- **Hand.** Hollowborn Barghest with no cards in hand beside Staff of Nin's draw: each opponent loses 2, or nothing.
  Wojek Investigator's count of opponents with more cards in hand has the same fault beside a draw.

### Decision

1. **A new condition, `FootprintCondPlayers`.** `effects.CondPlayers` (and `InterveningIfPlayers`, for a test about the
   ability's controller) declares `PlayerReads`. Each names a fact (a life total or a hand size), whose it is (you,
   your opponents, each player, or "that player", the actor of the trigger's event) and what breaks the condition (a
   rise, a fall, or either).
2. **What it conflicts with** (`playerConditionSees`). Another item conflicts if it moves a life total the condition
   reads in a direction that could break it, or draws for a player whose hand it reads. A draw is the only step that
   changes a hand, and it only adds to it. An item that could take a player it reads out of the game also conflicts.
   The reason is `condition`, as for a board read.
3. **The direction counts only while the condition holds.** A draw can't break "seven or more cards in hand", but it
   could make it true. So the check asks the row's outermost "if" (`CatalogTriggerInterveningIf`) whether it holds now.
   If it doesn't, or the "if" is nested in another, either direction conflicts. This keeps Ivory Crane Netsuke beside
   a draw from asking: both orders give the same game.
4. **A player condition doesn't read the battlefield**, so a token or a counter no longer makes one ask. One that reads
   both sets `Board` (Happily Ever After), and conflicts with either.
5. **A count can declare the same reads.** `CreateTokensForEach` and `InvestigateForEach` take `Reads` in place of the
   board read.

**Rejected:** treating every change to the fact as a conflict. It is simpler, but it asks about orders that can't
matter, which is what "when it matters" exists to avoid.

### What changes for players

Seven rows have a footprint, so only their batches change: Convalescent Care, Convalescence, Hollowborn Barghest, Ivory
Crane Netsuke, Kiyomaro, Linvala, the Preserver (its life gain) and Wojek Investigator. The other cards already asked,
because their effects are undescribed. They declare the read so that describing the effect later doesn't bring the fault
back. No snapshot, wire or closure-field change.

### Tests

- `game/trigger_player_reads_test.go`: each fact, player and direction against the steps that can and can't change it.
- `ws/trigger_order_player_condition_test.go`: the batches above from the real cards, in both harvest orders, with both
  answers played out; and four batches that still don't ask, two plain life gains among them.
- `effects/tests/cm/condition_player_reads_test.go`: scans the source of every condition's test and fails on a life or
  hand read it doesn't declare. `condition_player_reads_direction_test.go` moves each player's life and hand and holds
  every declared condition to whose it says and which way.

## Amendment 2026-12-24 (second) — a ping at the attacked player has a footprint (#7754) · Accepted · S75

Issue [#7754](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7754).

### What was wrong

Hellrider's "1 damage to the player or planeswalker it's attacking" was a hand-written `DealDamage`, so its row had no
footprint and "when it matters" asked about every attack that fired it beside a different card's attack trigger. The
trig31 audit found the prompt for Hellrider with Sanctum Seeker's drain and with Druids' Repository's charge counter,
with the reason "Hellrider's trigger is handled by the players". Each order gives the same game: the ping moves only the
attacked player's life, which neither other trigger reads.

### Decision

1. **A new step, `FootprintDamageAttackedPlayer`**, declared by the primitive `effects.DamageAttackedPlayer{N}`: the
   item's source deals N damage to what its triggering attack is at, read off the item's `Trigger.Event.Target` as it
   resolves. `ToDefendingPlayer` is "to defending player", read the same way.
2. **The argument for adding it** (the #3013 amendment's test for a primitive): the step touches the item's source (the
   damage source, through `footprintDamageSourceLocked`, as `FootprintDamageEachOpponent` does) and one player fixed by
   the triggering event, not chosen as it resolves, and its amount is a constant. The check reads it only while that
   target is a player still in the game. An attack at a planeswalker or a battle damages a permanent, which the step
   doesn't describe, so the item keeps its prompt. The player's loss joins the elimination rule like any other loss of
   life.
3. **Rows:** Hellrider, Scorch Spitter and Commander Mustard's granted "it deals 1 damage to defending player" use it.
   Falkenrath Perforator keeps its own row: it fixes the defending player when the attack is declared, and the step
   reads it as the ability resolves, which differs once an attacked planeswalker has left.

### What changes for players

A batch of these pings beside triggers that only move life or the trigger's own source (Sanctum Seeker, Scorch Spitter,
a counter on its source) goes on the stack with no prompt. A batch with any undescribed attack trigger still asks: 2,095
of the catalog's 2,363 attack-watching rows have no footprint, Druids' Repository and Mardu Ascendancy among them. No
snapshot, wire or closure-field change: the rows keep their keys and labels.

### Tests

- `effects/tests/ex/footprint_conformance_test.go`: `DamageAttackedPlayer` and its `:defending` variant resolve on a board
  and change nothing they don't declare.
- `effects/tests/to/trigger_independence_7754_test.go`: Hellrider with Sanctum Seeker, and with Scorch Spitter, go on
  with no prompt and the right life totals (both fail on develop with the prompt). Hellrider attacking a planeswalker
  beside Sanctum Seeker still asks.

## Amendment 2026-12-24 (second) — the `undescribed` sentence no longer says the players handle the trigger (#7775) · Accepted · S75

The 2026-10-13 amendment's sentence for `undescribed` read "*X*'s trigger is handled by the players, so the game
can't tell whether the order matters." That reason covers any item the check can't describe (a row with no footprint,
a hand-written closure, a "you may", a mode clause), and nearly all of those resolve automatically: Rhystic Study,
Mystic Remora, Esper Sentinel (#7755), Hellrider (#7754), Druids' Repository (#7765). A card the table really handles
makes the board opaque and gets `board_opaque`'s sentence. The sentence is now "The game can't yet compare *X*'s
trigger with the others, so it can't tell whether the order matters." Display text only: no decision, reason label or
payload changes, and a prompt restored from a snapshot keeps the sentence it was stored with.

## Amendment 2026-12-24 (third) — "you lose N life" is a footprint step (#7779) · Accepted · S75

### What was wrong

The vocabulary had loss steps for other players (`lose_life_each_opponent`, `target_player_loses_life`) and a damage
step for you (`damage_controller`), but none for the controller's own life loss. `GainLife{Amount: -N}` declared
nothing, and Phyrexian Arena's body was hand-written, so Arena beside Bitterblossom asked for an order at every upkeep.

### Decision

`FootprintLoseLife` ("lose_life"): the item's controller loses N life, read like the other loss steps (`lifeDown` and
`lifeLoss` on the controller), so the elimination rule (CR 704.5a) still asks when a gain or anything else the player
touches could come after a loss that takes them to 0. `GainLife` with a negative `Amount` and no player declares it.
Phyrexian Arena's row is `Do(DrawCards{N: 1}, GainLife{Amount: -1})`, the same body in the printed order.

### What changes for players

A row that is a `Do` of declared steps and a `GainLife{Amount: -N}` now has a footprint: Bitterblossom, Phyrexian Arena
and the other upkeep costs written that way. Their batches with other described triggers stop asking, except at a life
total the loss could end. No snapshot, wire or closure-field change.

### Tests

- `effects/tests/to/trigger_independence_7779_test.go`: Arena beside Bitterblossom (no prompt, the right life and hand),
  Bitterblossom beside Fountain of Renewal at 1 life (asks) and at 20 (doesn't), Arena beside Dark Confidant (asks).
- `effects/tests/ex/footprint_conformance_test.go`: `GainLife:loss`.

## Amendment 2026-12-24 (fourth) — a storm trigger with a count of 0 touches nothing (#7790) · Accepted · S75

### What was wrong

A storm spell cast as the turn's first spell beside prowess or Young Pyromancer asked for an order. Its trigger copies
the spell once for each spell cast before it this turn (CR 702.40a), and that count is 0.

### Decision

The count is the storm spell's index in the turn's cast order (ADR 0086 Decision 2). It is fixed when the spell is cast,
and a later spell is appended after it, so nothing in a batch can raise it. A storm item the row built plainly, whose
spell is first in `TurnTally.Casts`, reads as touching nothing except its `EventStorm` announcement, which the reactor
rule reads. This follows #7710's precedent for the goad-ends trigger. A storm with a count of 1 or more keeps the prompt,
because its copies resolve before or after the other items.

### Tests

- `effects/tests/to/trigger_independence_storm_test.go`: Empty the Warrens as the first spell beside Monastery
  Swiftspear and Young Pyromancer gives no prompt and the right board; after another spell it still asks.

## Amendment 2026-12-24 (fifth) — a pump of the trigger's own source, as a catalog step (#7817) · Accepted · S75

The trig35 audit found landfall, attack and cast pumps asking for an order that can't matter: Steppe Lynx beside Akoum
Hellhound at every land drop, Steppe Lynx beside Tunneling Geopede. "This creature gets +N/+M until end of turn" was a
hand-written closure (`effects.ThisGetsUntilEndOfTurn`), so about 120 triggered rows had no footprint, and Tunneling
Geopede's ping was a closure around the same call `DamageEachOpponent` makes.

1. **`FootprintPumpSource` gets a catalog primitive.** `effects.ThisGetsUntilEOT{Power, Toughness, Label}` is
   `BoostUntilEOT` on the item's source, and `ThisGetsUntilEndOfTurn` now returns `Do` of it, so every row built on the
   helper resolves as before and declares the step. The step was the prowess body's alone (#3013).
2. **The argument for it** (the #3013 amendment's test for a primitive): the step touches only the item's source, which
   the step reads as prowess's does (a source that left, or came back as a new object, gets nothing, CR 400.7); its
   values are constants; and registering the record emits no event. **A negative value declares nothing.** A −N
   toughness can kill the source as state-based actions follow the resolution, and the death triggers that land
   mid-batch aren't an event the step emits (Flowstone Charger's +3/−3 keeps its prompt).
3. **Tunneling Geopede's** landfall row is `Do(DamageEachOpponent{N: 1})`.

No snapshot, wire or closure-field change: rows keep their keys and labels, and `Do` adds no route from `Game` to a
func (a row's Effect was a closure before and is one now).

### Tests

- `effects/tests/ex/footprint_conformance_test.go`: `ThisGetsUntilEOT` resolves on a board, raises its source's power,
  emits nothing and changes nothing else (a `pumps` case, since a pump emits no event to prove it ran).
- `effects/tests/to/trigger_independence_7817_test.go`: the rows' footprints; a negative pump declares none; Steppe Lynx
  with Akoum Hellhound, and Tunneling Geopede with Rampaging Baloths, go on with no prompt and the right board (both fail
  on develop with the prompt).

## Amendment 2026-12-24 (fifth) — a plain "you may" is described by its "yes" (#7821) · Accepted · S75

### What was wrong

Every row with an `OptionalPrompt` had no footprint, and `triggerAccessLocked` read every optional item as
undescribed: a CR 603.5 "you may" is decided as the item resolves, on whatever board it resolves on. So Emeria Angel
("you may create a 1/1 Bird") beside Rampaging Baloths asked at every land, and Coastal Piracy beside
Reconnaissance Mission ("you may draw a card", twice) at every hit. About 875 catalog card files use
`effects.Optional` or `effects.OptionalDraw`. In those batches the order can't change what the player can end up with,
or what they know when they decide.

### Decision

1. **A plain "you may" declares the footprint of its "yes".** `effects.FootprintOfRow` derives the footprint of an
   optional row's effect, as for any row. "Plain" means `Optional`'s shape: the controller is asked, and a "No" resolves
   the item doing nothing. A "may" with another chooser (`Chooser`, Edric's "that player may draw"), a trade (`Trade`)
   or one asked before the stack (`BeforeStack`, miracle) keeps no footprint. `triggerAccessLocked` reads an optional
   item by that footprint and marks it optional. The "yes" is the most the item can do, and the "No" touches nothing,
   so the pairwise comparison, the reactor rule and the elimination rule all read the larger of the two.
2. **The decision is read too** (`optionalOrderShows`). The order changes what a player knows when they decide only
   when something hidden comes to light between two items. So a batch with an optional item still asks, with the
   `undescribed` reason as before, when:
   - another item's footprint reveals something hidden: a draw, a mill, a scry or a surveil, any of which could resolve
     before the "you may" is decided (Coastal Piracy beside Ohran Frostfang's draw); or
   - the optional item reveals something itself, and another item makes a choice as it resolves: another "you may", a
     "create one of these tokens" (CR 608.2c) pick, or a scry or surveil.

   Public, fixed changes (life, counters, tokens, a pump) don't count. The player can read the board they will decide
   on before anything resolves, whatever the order, so every set of answers reaches the same game in every order.
   A step kind that `footprintReveals` and `footprintDecides` don't list counts as both, so a new kind keeps these
   batches asking until it is classified.
3. **Two identical optional draws.** Two optional items of one controller whose every step is the same draw ("you may
   draw a card" twice) are exempt from each other. In either order they are the same two decisions: the first blind,
   the second after one card.

This reads the original #1968/#2884 exclusion of "you may" rows more narrowly. It leaves decision 3 of the #3013
amendment ("watchers: no change for now") as it is: no watcher is set aside, and `TestTyLeeBesideSokkaStillAsks` and
`TestTwoPingersStillAskBesideALifeWatcher` are unchanged.

### What changes for players

A batch of "you may" triggers that only make public changes, beside other described triggers, goes on with no prompt.
Examples are Emeria Angel beside Rampaging Baloths, Steppe Lynx or Avenger of Zendikar's landfall, and two "you may draw
a card" triggers off one hit. Each "you may" is still asked as its item resolves (CR 603.5), and the **Always ask**
setting still gives the order back. A batch that skipped its prompt before is unchanged. Wire, snapshot and
closure-field data are unchanged: `Footprint` is derived at boot and never written to a restore point.

### Tests

`effects/tests/to/trigger_independence_optional_test.go`:
- Emeria Angel, Coastal Piracy and Reconnaissance Mission declare their "yes" footprints.
- Emeria beside Baloths on one land gives no prompt, one "you may", a Bird and a Beast. Piracy beside Mission on one
  hit gives no prompt, two "you may"s and two cards. Both fail on develop with the prompt.
- Piracy beside Frostfang's draw still asks, and so does Emeria beside Tatyova's draw.

Three older tests relied on every optional trigger asking. `TestStandingNoOptionalTriggerIsNotOrdered` now sets its
optional draw beside a mandatory draw probe (beside a token it no longer asks). The Fable of Wolf and Owl test answers
each "may" by its question. The Cleaver Skaab test settles its doubled batch with `TctSettle`, since Mister Fantastic's
"you may draw" no longer stops the batch at an order prompt. `TestFootprintOfRowRefusesWhatItCannotRead` now lists the
three "may" shapes that keep no footprint.

**Back-outs.** Making `optionalOrderShows` return false fails `TestCoastalPiracyBesideFrostfangsDrawStillAsks` and
`TestEmeriaBesideARevealStillAsks`.

## Amendment 2026-12-24 (sixth) — the player who drew has a footprint (#7824) · Accepted · S75

The trig35 audit found draw punishers asking for an order that can't matter: Sheoldred, the Apocalypse beside Underworld
Dreams, and Fate Unraveler beside it, on every card an opponent drew. None of the catalog's seven "whenever an opponent
draws a card" punishers had a footprint. Each was a closure reading the drawer off the triggering event, or a `Build`
that copied it into `Params.Player`.

1. **Two steps.** `FootprintDamageDrawer` (the item's source deals N damage to the player whose draw triggered it) and
   `FootprintDrawerLosesLife` (that player loses N life), declared by `effects.DamageThePlayerWhoDrew{N}` and
   `effects.ThePlayerWhoDrewLosesLife{N}`. The player is the item's `Trigger.Event.Actor` on an `EventDrawCard`.
2. **The argument for adding them** (the #3013 amendment's test for a primitive, as the second 2026-12-24 amendment made
   it for `FootprintDamageAttackedPlayer`): the steps touch the item's source (for the damage, through
   `footprintDamageSourceLocked`) and one player fixed by the triggering event, not chosen as it resolves, and the amount
   is a constant. The check reads them only while that player is in the game, and refuses an item with no draw event.
   The loss joins the elimination rule like any other, and two losses on one player commute.
3. **Rows:** Underworld Dreams, Fate Unraveler, Nekusar, the Mindrazer, Ob Nixilis, the Hate-Twisted and Razorkin
   Needlehead deal 1; Sheoldred, the Apocalypse (2) and Scrawling Crawler (1) take life. The three `Build`s that copied
   the drawer into `Params.Player` are gone. **Snapshot:** none needed. A restored item made before this still carries
   `Params.Player`, and both primitives resolve on that player first, so it acts as it did; the check refuses it
   (its `Params` are not plain), so it keeps its prompt. Row keys and labels are unchanged.

### Tests

- `effects/tests/ex/footprint_conformance_test.go`: both primitives resolve on a board with a triggering draw (the damage
  one also with its source gone) and change nothing they don't declare.
- `effects/tests/to/trigger_independence_7824_test.go`: the seven rows declare their step; Sheoldred with Underworld
  Dreams, and Fate Unraveler with it, go on with no prompt at 20 life and at 2 and take the right life; a restored item
  with `Params.Player` resolves on that player.
## Amendment 2026-12-24 (sixth) — "double this creature's power" has a footprint, and "enters with counters" is entry-only (#7836) · Accepted · S75

### What was wrong

In the trig36 arena games, a creature entering under Devilish Valet and Boss's Chauffeur asked for an order between
Valet doubling its own power and Chauffeur putting a +1/+1 counter on itself. Each touches only its own creature.
There were two causes:

1. `effects.Cmdr2B23DoubleThisPower` (Devilish Valet, War-Trained Slasher) was a hand-written closure, so the
   trigger was undescribed.
2. `effects.B10EntersWithCounters` (171 card files) and `B19EntersWithCountersCounted` (58) apply only to their own
   object's entry, but didn't declare `EntryOnly`, as `docs/adding-cards.md` asks. On a creature in play, the
   reactor rule counted the replacement for every batch with a zone move, which includes every token. And
   `objectInertLocked` read the creature as rules-bearing, so a counter on Chauffeur conflicted with everything:
   "Boss's Chauffeur's trigger changes the rules the other triggers resolve under."

### Decision

1. **`FootprintDoubleSourcePower`** ("double_source_power"): the item's source gets +X/+0 until end of turn, X its
   power as the item resolves (CR 701.10b). It is read as `FootprintPumpSource` is: a read of the source, and a pump
   of it while it is on the battlefield. Because X is read through the layers, it also sets `charReads`. Another
   item that writes the source therefore conflicts with it, as does one that changes what a static reading it sees.
   `effects.DoubleThisPower{Label}` declares it, and `Cmdr2B23DoubleThisPower` is now `Do(DoubleThisPower{…})`, the
   same body.
2. **The two "enters with counters" helpers declare `EntryOnly`.** `TestEntryOnlyReplacementsApplyOnlyToTheirOwnEntry`
   already probes every declared row with another card entering, and they pass it.
3. **`objectInertLocked` sets entry-only replacements aside on a permanent in play.** The argument is the one the
   2026-10-14 second amendment makes for the reactor rule: the object has made its entry, and no described step puts
   it onto the battlefield again. So a write to it (a counter, a zone move) changes no rules through that
   replacement. Any other rules-bearing slot still counts.

### What changes for players

Valet beside Chauffeur goes on with no prompt. So does a token or zone-moving batch beside an "enters with N
counters" creature in play (Kalonian Hydra, Boss's Chauffeur), and a counter on such a creature beside other described
triggers. A creature that doubles its power and gets a counter off the same entry still asks. Display: an "enters with
counters" ◆ chip on the art tile now drops once the creature is in play, as a tapland's does (#2410). No snapshot,
wire or closure-field change: `EntryOnly` and `Footprint` live on catalog rows.

### Tests

`effects/tests/to/trigger_independence_double_power_test.go`:
- The two rows declare the step.
- Valet beside Chauffeur gives no prompt, Valet's power doubled and one counter on Chauffeur.
- A probe that doubles its power and puts a counter on itself still asks.
- Tatyova and Provisioner beside Kalonian Hydra give no prompt.
- Hydra's and Chauffeur's replacements are `EntryOnly`.

`effects/tests/ex/footprint_conformance_test.go` has a `DoubleThisPower` case. The step emits no event (a layer-7c
record), so the case is marked `silent`: instead of an event, the probe requires the source's power to change and the
source to be declared written.

**Back-outs.** Without item 3, `TestValetBesideChauffeurDoesNotAsk` fails. Without item 2, it fails, and so do
`TestAnEntersWithCountersCreatureInPlayIsNotAReactor` and `TestEntersWithCountersRowsAreEntryOnly`.

## Amendment 2026-12-24 (seventh) — "When this enters" on a permanent in play is not a reactor (#7813) · Accepted · S83

### What was wrong

With Solemn Simulacrum in play, a creature dying under Zulaport Cutthroat and Pitiless Plunderer asked for an order,
because "Solemn Simulacrum watches permanents entering the battlefield." The reactor rule (`reactorLocked`) counts a
trigger row by the event kinds it watches. Solemn's row triggers only as Solemn enters, which happened turns ago, so
Plunderer's Treasure can't trigger it. Every permanent with a "When this enters" trigger did the same to every batch
that makes a token.

### Owner decision (2026-12-24, on #7813)

Yes: the reactor rule sets aside a "When this enters" trigger on a permanent already in play, because it can't fire on
another object entering. **This replaces decision 3 of the #3013 amendment ("watchers: no change for now") for this
case only.** A watcher that declares nothing is still counted by event kind, whatever its condition.

### Decision

1. **`TriggeredAbility.Enters` is now a promise the check relies on.** `effects.WhenThisEnters` sets it. Until now only
   the bot read it (#7637). It says the row watches nothing but `EventETB` and matches no other object's entry.
2. **`ownEntrySetAside`** sets such a row aside when it is on a permanent on the battlefield, `EventETB` is the only kind
   it watches that the batch causes, and every item that emits `EventETB` recorded what enters. This is the argument the
   2026-10-14 second amendment made for `EntryOnly` replacements: the permanent has made its entry, and no described step
   puts that object onto the battlefield again. What a step puts there is a new token.
3. Everything else on the board is read as before: another watcher of entries, and any replacement effect that could
   turn the token into something else (Academy Manufactor, Doubling Season).

No snapshot, wire or closure-field change. The change only removes reactor matches, so no batch that skipped its prompt
before can start asking.

### Tests

- `effects/tests/to/trigger_independence_7813_test.go`: Solemn or Mulldrifter beside Zulaport and Plunderer, with one, two
  and three deaths, gives no prompt and the right life and Treasures. So does Bastion of Remembrance beside Plunderer.
  Soul Warden (mine or an opponent's), Reckless Fireweaver, Academy Manufactor and Doubling Season still ask.
  `TestEntersRowsMatchOnlyTheirOwnEntry` probes every catalog row that sets `Enters` with other objects entering.
- `game/trigger_independence_entry_test.go`: `TestOwnEntrySetAside`.
- `TestTyLeeBesideSokkaStillAsks` pinned the old behaviour for this very case (Ty Lee's "When this enters" beside Sokka's
  Ally token). It is now `TestTyLeeBesideSokkaDoesNotAsk`, which overtakes the fifth amendment's note that
  the test is unchanged.

**Back-out.** Making `ownEntrySetAside` return false fails the Solemn, Mulldrifter, Bastion and Ty Lee tests above.

### Note 2026-12-24 (#8019): the registry sets `Enters` on a literal "When this enters" row

Decision 1 left `Enters` to `effects.WhenThisEnters`, but about 200 rows spell the same trigger out: `Watches`
`EventETB` alone with `AppliesTo` `effects.Self` or `effects.B06SelfETB` (every gain land through `RegisterGainLand`,
Bojuka Bog), or an inline closure with the same body. The trig42 audit counted 27 of 180 prompts in 40 games from them.
`FileDef` now sets `Enters` on such a row (`effects.IsWhenThisEntersRow`, by the condition's code pointer, as
`EntersTreasuresOf` reads `Self`), and the 57 inline closures became `effects.Self`. The promise and its probe,
`TestEntersRowsMatchOnlyTheirOwnEntry`, are unchanged; the probe now covers these rows too. The bot's readers of the
row's `enters` flag (#7637) see it on these rows as well. Tests: `effects/tests/to/trigger_independence_enters_rows_test.go`.

### Note 2026-12-27 (#8687): an "if" beside the entry, however it is written

`IsWhenThisEntersRow` reads a bare `Self` and nothing inside another condition, so a "When this enters, if …" row kept
the prompt unless it went through `effects.WhenThisEntersIf` (#8658). The rows that spelled it another way now declare
`Enters` too: comparisons in a closure (The One Ring), named conditions (`SelfEnteredUntapped`), the rows that gift,
squad, soulbond and battlebond build, literals over `AllOf(Self, …)`, and a bare `Self` under `InterveningIfYou`. The
Highland Runner and The Gunky Runner also watch the first upkeep, so they set `OwnEntry` instead.
`TestOwnEntryRowsDeclareEnters` (`cards/coverage`) reads the source and fails on a new one. It has no exceptions.

### Note 2026-12-28 (#9969): the registry sets `OwnEntry` on a literal "enters or …" row

`IsWhenThisEntersRow` reads only rows that watch EventETB alone, so a "whenever ~ enters or attacks" row spelled as a
literal (`Watches` EventETB beside another kind, `AppliesTo` `effects.Self` or `effects.B06SelfETB`) declared neither
flag, and once its permanent was in play every token a batch made asked (Skysovereign, Consul Flagship beside a
Treasure, data151). `classifyEnters` now also sets `OwnEntry` on such a row (`effects.IsWhenThisEntersOrRow`): a `Self`
condition matches only the row's own object, whatever the event, so its entry half is its own entry, which is what
`OwnEntry` declares (#8498). 23 catalog rows gain it (Skysovereign, Archon of Cruelty, Sun Titan, Vengeful Ancestor,
Korvold, five Lae'zels). A row whose condition is a closure is not read, and never loses a flag its card file set.
`TestEntersRowsMatchOnlyTheirOwnEntry` probes these rows too. Tests:
`effects/tests/to/trigger_independence_self_enters_or_9969_test.go`.

The same reading covers the two shared "When this enters and at the beginning of your …" conditions,
`effects.ThisEntersOrYourUpkeep` and `effects.ThisEntersOrYourFirstMain`, whose entry half is `Self` (15 rows:
Unshakable Tail, Grenzo, Crack in Time, Võx). Stitcher's Supplier, Hazel's Brewmaster and Rendmaw, Creaking Nest, whose
conditions are closures, set `OwnEntry` in their card files (#9970). The other closure rows #9970 lists still need
reading one by one. Tests: `effects/tests/to/trigger_independence_enters_or_closures_9970_test.go`.

### Note 2026-12-29 (#9970): the closure "enters or …" rows declare `OwnEntry` through `effects.WithOwnEntry`

The rest of #9970's rows were read one by one, and 68 declare `OwnEntry` in their card files: `effects.WithOwnEntry`
wraps 55 `OnAny` rows (as `effects.NotHostTrigger` and `WithEntryCreature` wrap theirs), and six literals set the
field. `effects.WhenThisEntersOrTheCreatureItHauntsDies` sets it for the seven haunt rows (Absolver Thrull, Orzhov
Pontiff). Among the rest: Inferno Titan, Orcish Bowmasters, Patron of the Arts, Sidisi, the "enters or transforms
into" faces, and Redemption Choir and Omnivorous Flytrap, whose intervening condition is narrower than their own entry.
Projektor Inspector's "this creature or another Detective you control enters" is not its own entry alone and is left
out. `TestEntersOrClosureRowsDeclareOwnEntry` repeats the census #9970 was found with and fails on a new closure row
that matches only its own plain entry without the flag, apart from a listed exception. Tests:
`effects/tests/to/trigger_independence_enters_or_closures_trig150_test.go`.

## Amendment 2026-12-24 (eighth) — "Whenever you gain life" reacts only to its controller's gain (#7820) · Accepted · S83

### What was wrong

With Ajani's Pridemate in play, a draw under Psychosis Crawler and Chasm Skulker asked for an order, because "Ajani's
Pridemate watches life totals." The Crawler only makes opponents lose life. Pridemate watches the event kind
`EventChangeLife`, and the reactor rule read no further, so every loss, damage or gain by anyone kept the prompt.

### Owner decision (2026-12-24, on #7820)

Yes: the reactor rule reads a "whenever you gain life" watcher's filter, and sets the watcher aside when nothing in the
batch raises its controller's life. **This replaces decision 3 of the #3013 amendment ("watchers: no change for now")
for this case only.** A watcher of life lost (Exquisite Blood) is still counted by event kind.

### Decision

1. **`TriggeredAbility.LifeWatch{YouGain}`** declares the filter as data, as `EntryWatch` does for landfall (#3556).
   `WheneverYouGainLife` and `WhenYouGainLifeOnly` set it, and so does every catalog row that asks the same question in
   its own words. A row that also fires on a loss declares nothing.
2. **`batchLives`** collects whose life totals the batch raises, from the same footprints the pairwise check reads. An
   item that changes a life total without saying whose makes it unknown, and nothing is set aside.
3. **`lifeWatchSetAside`** sets a declared row aside when a life total changing is the only kind it watches that the
   batch causes and no item raises its controller's. Whose gain it is decides: my gains keep the prompt beside my own
   Pridemate and not beside an opponent's.
4. Replacement effects are still found by event kind in either direction, so one that turns a loss, damage or a draw
   into a gain, or a gain into a loss (Tainted Remedy), keeps the prompt.

No snapshot, wire or closure-field change. The change only removes reactor matches, so no batch that skipped its prompt
before can start asking.

### Tests

- `effects/tests/to/trigger_independence_7820_test.go`: Crawler and Skulker beside Pridemate on one draw and on three;
  Marauding Blight-Priest beside Pridemate on a gain; the same gains beside my Pridemate (asks) and an opponent's (does
  not); Exquisite Blood and Tainted Remedy still ask. `TestLifeWatchRowsMatchOnlyTheirFilter` probes every declared row
  with its controller losing life and an opponent gaining and losing it, and logs any row that could declare the filter
  and doesn't.
- `game/trigger_life_watch_7820_test.go`: `TestLifeWatchSetAside`.
- Three tests used an opponent's Pridemate beside damage as their example of a reactor, which this decision covers.
  `TestTwoPingersDoNotAskBesideALifeGainWatcher` pins the new answer. `TestTwoPingersStillAskBesideALifeWatcher`,
  `TestDamageTriggersAskWhenTheBoardReactsToLifeChanges` and the reactor case of
  `TestTriggerOrderPromptsAreCountedByTheirReason` now use Exquisite Blood, which does react to the loss.

The fifth amendment's note that the old two-pingers test is unchanged is overtaken by this one.

**Back-out.** Making `lifeWatchSetAside` return false fails the Crawler, Blight-Priest, opponent's Pridemate and
two-pingers tests.

## Amendment 2026-12-24 (ninth) — a batch of mana taxes on one player is not asked about (#7755) · Accepted · S75

### What was wrong

Rhystic Study beside Mystic Remora asked its owner to order the two triggers on every noncreature spell an opponent cast,
and so did Study beside Esper Sentinel, and two creatures with ward {2} hit by one spell. The click decided nothing: the
caster answers each tax as it resolves, with the same mana.

### Owner decision (2026-12-24, on #7755)

Yes: "Ask only when the order matters" skips a batch made only of fixed mana taxes charged to one player, within the
limits the issue proposed. Life, sacrifice, discard and other non-mana costs still ask, and so does a batch with a
reactor, or with a mandatory draw from a library that is too small.

### Why the order decides nothing

This is not a footprint. Two taxes touch the same thing, the payer's mana, so the pairwise check would rightly call them a
conflict. Their order is irrelevant for another reason: one player answers them all, and mana stays in the pool until the
step ends (CR 500.5), so any set of taxes that player can pay in one order they can pay in every other.
`TestThePayerCanPayTheSameTaxesInEitherOrder` tries it: three taxes, all six orders, every answer, from no lands to
seven.

### Decision

1. **`TriggeredAbility.ManaTax`** declares the tax as data: the generic mana (or "its power", for Esper Sentinel), the
   cards its controller draws on a decline and whether they may refuse, and whether a decline counters the spell.
   `Ward` and `WardGranted` set it for a cost of generic mana alone. Rhystic Study, Mystic Remora and Esper Sentinel set
   it by hand. The effect never reads it.
2. **`taxBatchWhyLocked`** (`trigger_tax_batch.go`) answers for a batch in which every item is a declared tax and all of
   them charge the same player. Any other batch goes to the footprint check as before.
3. It still asks when:
   - the board can't be read, or something in play reacts to a draw, to a spell being countered or moved, or to the
     payment (the payer's Smothering Tithe or City of Brass). When a permanent the payer controls makes mana by more than
     tapping (a Treasure, Mana Confluence), what those costs cause counts as part of the payment;
   - something is keeping track of the spell a ward would counter;
   - a player who must draw (Esper Sentinel) has fewer cards than the batch could draw. "You may draw" alone never asks;
   - a tax reads Esper Sentinel's power and a static that could change power is in play;
   - a ward could counter the spell while another tax is still to be asked, and the payer has mana that reads the board
     (Crypt of Agadeem counts the graveyard the spell goes to).
4. **The reason line.** The issue quoted "Rhystic Study's trigger is handled by the players", which is wrong for an
   automated card. #7775 had already replaced that sentence. The tests now hold every tax batch that still asks to a
   sentence that doesn't say it, and the check can name spells being countered, permanents becoming tapped or sacrificed,
   and mana as what a card watches.

### What is given up

- The payer decides each tax without knowing which one they would have been asked first in another order. The sets they
  can pay are the same; a payer who answers by habit (a standing answer, or a bot that pays whatever it can) may pick a
  different one. The tax's controller can no longer steer that, except with "Always ask".
- With a mandatory draw beside a "you may draw", the controller no longer picks which comes first.
- The payer's hand is not read, so a mana ability used from it (a Spirit Guide) is not counted as part of the payment.
  Asking because of one would tell the tax's controller what the payer holds.
- Face-down ward {2}, waterbend, coloured or X wards, Smothering Tithe, and cards that print a ward-like tax in their own
  words (Amulet of Safekeeping) declare nothing and still ask.

No snapshot, wire or closure-field change.

### Tests

- `effects/tests/to/trigger_tax_batch_7755_test.go`: each row of the issue's table, paid and declined; a ward beside a
  Study; the orders test above; and `TestATaxBatchStillAsksWhenTheOrderCanShow`, one board for each limit, most with a
  twin that doesn't ask.
- `TestDeclaredManaTaxesDoOnlyWhatTheyDeclare` resolves every declared row, paid and declined, and fails on any prompt,
  draw, counter or event beyond the declaration. `TestNoManaAbilityReadsAnOpponentsDraw` probes the catalog's conditional
  mana abilities.

**Back-out.** Dropping the `taxBatchWhyLocked` call from `triggerOrderConflictLocked` brings every prompt back.

## Amendment 2026-12-24 (tenth) — the player whose draw step it is has a footprint (#7984) · Accepted · S75

The trig41 audit (4-player arena games, logged at every trigger-order prompt) found the group-hug draw-step rows asking
for an order that can't matter: Howling Mine beside Rites of Flourishing asked their controller on every player's draw
step, 10 prompts in one game, and Kami of the Crescent Moon beside Howling Mine, Dictate of Kruphix or Rites did the
same. Each "at the beginning of each player's draw step, that player draws an additional card" row was a closure
reading the drawer off the triggering event, so the check could not describe it.

1. **One step.** `FootprintDrawStepPlayerDraws` ("draw_step_player_draws"): the player whose draw step triggered the
   item, its `Trigger.Event.Actor` on an `EventBeginDrawStep`, draws N cards. It is read as `FootprintDraw` is, for
   that player: their library is touched by a draw only, so two draws for one player commute, and an empty library is
   the elimination rule's. `effects.TheDrawStepPlayerDraws{N}` declares it.
2. **The argument for adding it** (the #3013 amendment's test, as the sixth amendment made it for the player who drew):
   the step touches one player fixed by the triggering event, not chosen as it resolves, and the amount is a constant.
   The check reads it only while that player is in the game, and refuses an item with no draw-step event.
3. **Howling Mine's "if untapped"** is `effects.CondThisUntapped`, a `FootprintCondSource` read of the item's source,
   re-checked as it resolves (CR 603.4) with the body it always had: the card wherever it is, and no draw when the game
   can't find it.
4. **Rows:** Howling Mine, Rites of Flourishing, Kami of the Crescent Moon, Dictate of Kruphix, Well of Ideas (another
   player's draw step) and the draw halves of Spiteful Visions and Nekusar, the Mindrazer draw 1; Font of Mythos draws
   2. Row keys and labels are unchanged. **Snapshot:** none needed; `Footprint` is derived at boot.

A batch beside a "whenever a player draws" watcher (Spiteful Visions' own damage half, Scrawling Crawler, Sheoldred)
still asks through the reactor rule, as decision 3 of the #3013 amendment leaves watchers.

### Tests

- `effects/tests/ex/footprint_conformance_test.go`: the primitive resolves on a board with an opponent's draw step, and
  `If` with `CondThisUntapped` declares its read and its Then step.
- `effects/tests/to/trigger_independence_7984_test.go`: the eight rows declare their step; Howling Mine with Rites,
  Kami with Dictate and Font of Mythos with Howling Mine go on with no prompt on an opponent's draw step and on their
  controller's own, and the player draws them all; a Mine tapped after it triggers still draws nothing.

## Amendment 2026-12-24 (eleventh) — a scoped record of attack and block rules leaves the board readable (#8000) · Accepted · S75

The trig41 audit found the board-opaque rule asking where the order can't matter. In one four-seat game (seed 4141402,
`WideStrengthTables[1]`), 9 of the 10 Howling Mine + Rites of Flourishing prompts left after #7984 came from two records:
Orzhov Advokist's "until your next turn, creatures that player controls can't attack you", a `ScopeYourCreatures` record
of one `cantAttackPlayer` mod, and a locked record carrying a `setTypes` mod. `triggerOrderBoardOpaqueLocked` read any
scoped record as opaque, whatever its mods, and `setTypes` was missing from `characteristicModKinds`.

### Decision

The owner's trig42 routine assigned #8000 with this direction.

1. **A scoped record made only of attack and block declaration mods** (`combatDeclarationModKinds`) leaves the board
   readable: attack requirements and restrictions (goad, "attacks each combat if able", "can't attack you",
   `cantAttackOwner`, `cantAttackUnlessDefenderControls`, a waived defender) and block requirements and restrictions
   ("can't be blocked except by", "can't be blocked by tokens", "can block any number", and the rest of the
   `readerBlockRule` kinds).
2. **The argument** (the #3013 amendment's test for an exemption). A locked record's characteristic mods were exempt
   because they do the same thing to their objects in every order. A scoped record also reaches objects that enter or
   change controller partway through the batch, so that argument doesn't carry over by itself. These mods are read only
   as attackers or blockers are declared (CR 508.1, CR 509.1), and no step a batch resolves declares either. Whichever
   objects the record covers as each item resolves, it changes nothing a step reads or writes. Its duration ends at a
   step or turn boundary, never between two items of one batch.
3. **Still opaque:** a scoped record with any other mod, whatever else it carries. That includes `addRestrictions`, whose
   bits also hold "can't activate" and "can't block" together; the as-though-unblocked and by-toughness damage
   assignments; replacements, preventions and grants; and a record with no mods.
4. **`setTypes`, `addSupertypes` and `removeSupertypes`** join `characteristicModKinds`. They are layer-4 type changes,
   like `addTypes` and `setCreatureTypes`, which already exempt a locked record for the #3013 reason. On a locked record
   they change only the objects it locked in, and do it in every order.

No snapshot, wire or closure-field change. A record the catalog registers is unchanged; only the check reads it
differently.

### Tests

`effects/tests/to/trigger_independence_8000_test.go`: Howling Mine and Rites of Flourishing on an opponent's draw step
draw both with no prompt under Orzhov Advokist's record, under a scoped "can't be blocked by tokens", and under a locked
`setTypes`. A scoped record that adds "can't activate" to the same attack restriction still asks.

**Back-out.** Dropping the `allCombatDeclarationMods` test from `triggerOrderBoardOpaqueLocked` brings every prompt back.

## Amendment 2026-12-24 (twelfth) — a player's cast-timing, activation-timing or can't-attack static leaves the board readable (#8023) · Accepted · S75

The trig42 audit (the same 40 games as #8019) found 22 board-opaque prompts with no card named. With #8000's fix in, the
only cause left on each board was one `PlayerStatic`: Teferi, Time Raveler's +1, "until your next turn, you may cast
sorcery spells as though they had flash". `triggerOrderBoardOpaqueLocked` gave up on any player static at all.

### Decision

The owner's trig42 routine assigned the audit's fixes. This one widens #8000's argument from scoped records to players.

1. **`playerStaticReadable`** reads past a player static whose only statements are a cast-timing rule (`Timing`), an
   activation-timing grant (`ActivationTiming`) or a "creatures can't attack you" grant (`CantAttack`). The source,
   label and duration don't count as statements.
2. **The argument.** A cast-timing rule is read only as its player casts a spell (CR 601.3), an activation-timing grant
   only as an ability is activated (CR 602.5), and a can't-attack grant only as attackers are declared (CR 508.1).
   Nothing a batch resolves does any of those, so the static changes no step in either order.
3. **Still opaque:** a static with any other field set, among them a keyword (hexproof, protection), a life lock or
   floor, a cast ban, a counter shield, a hand-size grant, a granted mana ability and the next-spell promise. The test
   zeroes the three fields it allows and asks whether anything is left (`reflect.Value.IsZero`), so a field added to
   `PlayerStatic` later keeps the board opaque until it is argued here.

No snapshot, wire or closure-field change.

### Tests

`effects/tests/to/trigger_independence_player_static_test.go`: Phyrexian Arena beside Bitterblossom at my upkeep gives no
prompt and draws one card under an opponent's Teferi +1 static, and gives none under an opponent's can't-attack grant. It
still asks under an opponent's granted hexproof.

**Back-out.** Making `playerStaticReadable` return false brings every prompt back.

## Amendment 2026-12-24 (thirteenth) — a delayed trigger's body declares its footprint (#8038) · Accepted · S75

The trig43 audit found that a delayed trigger (CR 603.7) asked for an order beside every other trigger. Its stack item
is keyed by its registered body (`sacrifice/listed-cards`, `exile/listed-cards`, `draw/one-card`), not stamped with a
catalog row, and no body declared what it does. So the check could never describe one: Kiki-Jiki's "sacrifice the token"
beside God-Pharaoh's Statue's drain, an unearth exile beside a draw, two tokens leaving at once. 47 of 118 order prompts
in the audit's 16 logged games had a delayed trigger in the batch.

1. **The seam.** `BodyRef.Footprint(steps...)` declares a body's footprint beside its registration, as
   `BodyRef.Removes` declares what it takes off the battlefield (`game/delayed_footprint.go`). It is a table filled at
   init and never reached from a `Game`, so the closure ratchet is unchanged. `triggerAccessLocked` reads it after
   `keyedBodyFootprints`, for an item exactly as `DelayedTrigger.stackItem` makes it: the engine's stamps, the
   controller, the label, the body and the listed cards as its card targets. An item with `Params`, a payload, X, modes
   or a turned-over source is refused, so it still asks.
2. **One new step.** `FootprintSacrificeTargets`: the item's controller sacrifices each listed permanent they still
   control, which is what the body does (CR 701.21a). It writes each such permanent, touches its owner's cards when it
   isn't a token (it goes to their graveyard), and emits a sacrifice and a zone move off the battlefield. The exile body
   declares `FootprintExileTargets` and the draw body `FootprintDraw` 1, the steps catalog rows already use.
3. **The argument** is the #3013 amendment's test for a primitive. The steps touch only the listed objects and the
   controller's library, fixed when the trigger was created and not chosen as it resolves. Everything that can make the
   order show is already the check's: a written object that bears rules (`markRulesLocked`), a watcher of the death or
   zone move (the reactor rule), an intervening "if" that reads the board (Platoon Dispenser's "two or more other
   creatures"), and two items on one object.
4. **Not covered:** a delayed return of exiled cards to the battlefield (#8039) puts a permanent onto the battlefield
   and needs an entry step. Every body without a declaration still asks. **Snapshot:** none. The item is unchanged, and
   the declaration is read from the body key a restored item already carries.

### Tests

- `effects/tests/ex/footprint_conformance_delayed_test.go`: every declaring body has a case, and each one resolves its
  real item (scheduled, fired at the end step) over a token, a nontoken creature and an opponent's creature. It fails on
  any event, player or object change outside the declaration.
- `effects/tests/to/trigger_independence_8038_test.go`: Kiki-Jiki's copy end to end beside the Statue, an unearth exile,
  Bauble's draw, and two tokens leaving, all with no prompt. Zulaport Cutthroat, Platoon Dispenser's "if" and two
  removals of one token still ask, and so does an item with `Params`.

**Back-out.** Dropping the `delayedBodyFootprintOf` hook from `triggerAccessLocked` brings every prompt back.

## Amendment 2026-12-24 (fourteenth) — an eminence trigger's zone check is a source read (#8032) · Accepted · S75

The trig42 audit found Edgar Markov's Vampire beside City of Brass's "1 damage to you" asking for an order that can't
matter (12 prompts in 3 of 40 games). Edgar's row is a `Do(CreateToken)`, but `effects.EminenceTrigger` wrapped it in a
closure for its intervening "if Edgar is in the command zone or on the battlefield", so the row declared nothing.

1. **The condition.** `effects.CondEminence` is that "if" (CR 603.4), re-checked as the item resolves. It reads one fact
   about the item's source, the zone it is in, so it declares a `FootprintCondSource` read: only another item that
   writes that object can change the answer. No footprinted step moves a card out of a command zone.
2. **The wrapper.** `EminenceTrigger` builds `InterveningIf(CondEminence{}, t)` when the Effect is a `Do`, so the row
   keeps its steps' footprint (as `InterveningIf` does, #4019). Hand-written eminence rows (Inalla, Sidar Jabari, Sahir,
   Arahbo) keep their closure and declare nothing, as before.
3. **The reactor rule's other zones.** A card off the battlefield counted as a reactor when it declared any
   non-battlefield trigger and some card in the catalog watched the batch's event from that zone. So Edgar in the command
   zone "watched permanents entering", because other commanders do. `declaredZoneRowWatches` now asks the card's own rows,
   as `harvestFromDeclaredZone` fires them: a row that watches that event from that zone. Its zone-granted rows count, and
   a card with no rows to read, a granted suspend or an exile countdown still counts as watching.

No snapshot, wire or closure-field change.

### Tests

- `effects/tests/to/trigger_independence_8032_test.go`: Edgar's eminence row declares a source read and its token;
  Edgar beside City of Brass makes its Vampire with no prompt from the command zone and from the battlefield; Edgar moved
  to a graveyard before the trigger resolves makes nothing; Inalla in the command zone, whose eminence row watches a
  Wizard entering, still asks as a reactor.

**Back-out.** Dropping the `Do` branch in `EminenceTrigger` and the `declaredZoneRowWatches` call brings every prompt
back.

## Amendment 2026-12-24 (fifteenth) — "you get an experience counter" declares its step (#8033) · Accepted · S75

The trig42 audit found Meren of Clan Nel Toth's "whenever another creature you control dies, you get an experience
counter" asking beside every other death trigger (12 of 180 distinct prompts in 40 games: Stitcher's Supplier's mill,
Skullclamp's draw, Vat of Rebirth). The row was a closure, `effects.YouGetAnExperienceCounter`.

1. **No new step.** `FootprintPlayerCounter` (S9-06, the acorn counter) already says "the controller gets N counters of
   a kind with no rule of its own", and `effects.GetPlayerCounters` declares it. An experience counter is such a kind: no
   rule reads it, only the cards that count it. Poison is not, and never uses the step.
2. **What still conflicts.** The step is a write (`writesAnything`) and emits `EventPlayerCounterPlaced`, so a static
   that reads experience counters through the layers (Minthara's "+1/+0 for each experience counter") still conflicts
   with an item that reads a characteristic, a board condition still sees it, and a watcher of a player getting
   counters (All Will Be One) still reacts. Every other reader of experience counters (Meren's end step, Katara, Ezuri,
   Kalemne) is a closure with no footprint, which conflicts with everything already.
3. **Rows.** `effects.GetAnExperienceCounter` is `Do(GetPlayerCounters{experience, 1})`, the same placement through the
   ADR 0056 window. Meren, Mizzix, Daxos, Ezuri, Kalemne, Azlask, Aang, Katara, Kratos, Minthara, Toph and Zuko use it as
   the whole Effect of their experience row. Kelsien's delayed body, Otharri's and The Goblin Sparring Grounds' mana rider
   keep the closure. Row keys and labels are unchanged; no snapshot, wire or closure-field change.

### Tests

- `effects/tests/to/trigger_independence_8033_test.go`: Meren, Mizzix and Daxos declare one experience counter; Meren
  beside Stitcher's Supplier (one, two and three deaths) and beside Skullclamp goes on with no prompt, and the counters,
  the mill and the draws all land; beside All Will Be One it still asks, as a reactor.

**Back-out.** Pointing the rows back at `YouGetAnExperienceCounter` brings every prompt back.

## Amendment 2026-12-25 (sixteenth) — "target opponent loses that much life" declares its step (#8064) · Accepted · S75

The trig45 audit of aristocrats boards found "whenever you gain life, target opponent loses that much life" asking in
every batch it joined: 19 of 518 prompts in 60 games, 11 of them in one turn with Vito, Thorn of the Dusk Rose beside
Sanguine Bond and nothing else, one prompt per gain. The row (`effects.WheneverYouGainLifeTargetOpponentLosesThatMuch`)
was a closure.

1. **No new step.** `FootprintTargetPlayerLosesLife` (Blood Artist's half of a drain) now honours `AmountFromItem`, as
   `FootprintLoseLifeEachOpponent` does since S82 S8-01: the loss is the item's own `Params.Amount`, which the row's
   Build froze from the gain as the trigger was put on the stack. The elimination rule reads that amount.
2. **The frozen amount is a constant of the item.** A footprint with an `AmountFromItem` step reads `Params.Amount`, so
   the "carries nothing the footprint does not read" test clears it, as it already did for a `FootprintCondSourceSize`
   comparison (#7455). Lurking Spinecrawler's drain, declared with `AmountFromItem` but refused by that test until now,
   is described too.
3. **What still conflicts.** The step reads its target and lowers a life total, so a life-total watcher (Exquisite
   Blood, Vito or Bond themselves beside a gain in the batch) still reacts, and an opponent the losses could take out
   of the game still asks through the elimination rule.
4. **Rows.** The row's Effect is `Do(TargetPlayerLosesItemAmount{})`, the same loss, now only at a target still legal
   as it resolves (CR 608.2b). Vito, Sanguine Bond, Defiant Bloodlord, Professor Dellian Fel and
   Asmoranomardicadaistinaculdacar use it. Row keys and labels are unchanged; no snapshot, wire or closure-field change.

### Tests

- `effects/tests/to/trigger_independence_8064_test.go`: Vito and Sanguine Bond declare one targeted loss of the item's
  amount; the two beside each other drain 6 for a gain of 3 with no prompt; they still ask with the opponent at 2,
  beside Exquisite Blood, and beside Cruel Celebrant's gain.

**Back-out.** Pointing the row back at its closure brings every prompt back.

## Amendment 2026-12-25 (seventeenth) — "each opponent loses N life and you gain the life lost" declares its steps (#8080) · Accepted · S75

The same trig45 audit found Kokusho, the Evening Star's death trigger asking beside every other death trigger (7 of 518
prompts in 60 games: Grim Haruspex's draw, Falkenrath Noble's and Blood Artist's drains, Cruel Celebrant, Zulaport
Cutthroat). Every row that drains through `effects.B21DrainEachOpponentAndGainTheTotal` called it from a closure.

1. **No new step.** `effects.DrainEachOpponentGainTheTotal{N}` is that helper as a Do step, and declares
   `FootprintLoseLifeEachOpponent` N and then `FootprintGainLife`, the shape Cruel Celebrant's drain already declares.
2. **Why the gain needs no amount.** The gain is the sum of what the opponents lost. Each loses a fixed N, so another
   item in the batch can change the sum only by taking an opponent out of the game first. The elimination rule reads
   the step's losses and asks in exactly that case. A life-total watcher still reacts to both steps.
3. **Rows.** Kokusho, Agent of Masks, Subversion and Servant of Tymaret use the step as their whole Effect. Gray
   Merchant (a devotion count), Exsanguinate and Debt to the Deathless (spells, never in a batch), extort, and the
   activated drains keep calling the helper. Row keys and labels are unchanged, and the keyed gain tail
   (`drain/gain-the-life-lost`) is the same; no snapshot, wire or closure-field change.

### Tests

- `effects/tests/to/trigger_independence_8080_test.go`: the four rows declare the two steps; Kokusho dying beside Grim
  Haruspex and beside Falkenrath Noble goes on with no prompt, and every loss, gain and draw lands; with the opponent
  at 5 it still asks.

**Back-out.** Pointing the rows back at their closures brings every prompt back.

## Amendment 2026-12-25 (eighteenth) — a flicker's delayed return declares an entry footprint (#8039) · Accepted · S75

The trig43 audit found a flicker's end-step return ("return the exiled card to the battlefield under its owner's control
at the beginning of the next end step": Flickerwisp, Ghostway, Eerie Interlude, Yorion, Vizier of Deferment) asking
beside every other trigger. The thirteenth amendment gave delayed bodies a footprint and left this one out: a return is
an entry, not a removal.

1. **One new step.** `FootprintReturnExiled` (`game/delayed_footprint_return.go`), declared by the four return bodies
   (`flicker/return-exiled-to-owners`, `-to-owners-tapped`, `-with-additional-counters`, `-lands-tapped`;
   `WithCounters` on Semester's End's). Each listed card still in exile is written and recorded as an entry under its
   **owner**, known not to be a land when its type line says so, the facts the landfall filter (#3556) reads. The step
   emits a zone move and an entry, and a counter placement when a card enters with counters (the additional counter, a
   planeswalker's loyalty, or a card's own "enters with N counters"). A card no longer in exile is skipped, as the body
   skips it, and stays a read.
2. **What the card brings.** The step describes a card only when it brings nothing another item can feel: no triggered
   ability, no static, replacement or rules-bearing slot beyond an unconditional "enters tapped" or "enters with N
   counters" of its own (`SelfEntersTapped`, `SelfEntryCounters`), no text left to the table, not face down, not an
   Aura (CR 303.4f attaches it as it enters), not a battle, not a creature with toughness 0 or less, and not a legend
   whose owner already controls one of that name (CR 704.5j). Any other card leaves the item undescribed, so it asks.
   A card with a "when this enters" trigger (Mulldrifter) still asks: describing its trigger is not part of this step.
3. **The argument** is the thirteenth amendment's. The listed cards were fixed when the trigger was created. Whatever
   can make the order show is already the check's: a watcher of the entry (Soul Warden, the reactor rule), a landfall
   watcher when a land may enter under its controller, an intervening "if" that reads the board (Platoon Dispenser),
   a static that could change an entering card's types, and two items on one card.

No snapshot, wire or closure-field change. The conformance test's declaration now carries the step's entries
(`FootprintDeclaration.Entries`), and a new permanent on the battlefield must match one.

### Tests

- `effects/tests/ex/footprint_conformance_delayed_test.go`: each return body resolves its real item over a creature
  card, a planeswalker card, an opponent's land card and a card that left exile, and fails on anything outside the
  declaration.
- `effects/tests/to/trigger_independence_8039_test.go`: Flickerwisp's return of a vanilla creature beside
  God-Pharaoh's Statue resolves with no prompt and the creature comes back under its owner; the opponent's creature, the
  counters, tapped and lands-tapped returns, Tatyova beside an opponent's land and a return beside a token's sacrifice
  don't ask. Soul Warden, Tatyova beside my land, Platoon Dispenser, a returning card with a trigger and a duplicate
  legend still ask.

**Back-out.** Dropping the four `.Footprint` declarations brings every prompt back.

## Amendment 2026-12-25 (nineteenth) — a record that only sends its own objects to exile leaves the board readable (#8093) · Accepted · S75

The trig43 audit (evidence on #8000) and the trig46 audit found unearth's "if it would leave the battlefield, exile it
instead" making the whole board opaque for as long as the unearthed creature is out. It is a `ScopeNone` record pinned to
that creature whose mod (`ModExileInsteadOfLeaving`) is not a characteristic change, so the eleventh amendment's rule
for locked records refused it, and every batch at the table asked "Something in play could change how these triggers
resolve". Lava Coil's and Disintegrate's "if that creature would die this turn, exile it instead" pinned to one creature
(`ModExileIfWouldDie`) is the same record.

1. **The rule.** `pinnedExileInsteadRecord`: a `ScopeNone` record whose every mod is `ModExileInsteadOfLeaving` or
   `ModExileIfWouldDie` with nothing on it but its kind no longer makes the board opaque, and its duration's pin on its
   object is not a ripple (`writtenObjectsRippleLocked`).
2. **The argument.** The objects are fixed and the effect is a fixed redirection of their exit to exile (CR 614.1a),
   so it changes the same exits in either order. A step that sacrifices, bounces or exiles such an object is declared as
   a move to a graveyard, a hand or exile, a superset of what happens, so what it can conflict with is already the
   check's: a watcher of the death or the zone move still reacts, an intervening "if" on the board or a graveyard still
   sees it, and two items on one object still tie. When the object leaves, the record ends with it (CR 400.7), which no
   step reads.
3. **Not covered.** A live-set record (`Scope` set: Flaying Tendrils' "if a creature would die this turn", Cosmic
   Intervention), one that also exiles a linked card (`ExileLinked`), a damage-prevention record (Morningtide's Light's
   "prevent all damage that would be dealt to you", #8094) and any other mod still make the board opaque.

No snapshot, wire or closure-field change.

### Tests

- `effects/tests/to/trigger_independence_exile_instead_test.go`: an unearthed creature beside God-Pharaoh's Statue and a
  delayed draw, unearth's own exile, a sacrifice of the creature, and Lava Coil's record on a creature all resolve with no
  prompt, and the sacrificed creature ends in exile. Zulaport Cutthroat beside the sacrifice, Platoon Dispenser's "if",
  and a live-set record still ask.

**Back-out.** Dropping the two `pinnedExileInsteadRecord` calls brings every prompt back.

## Amendment 2026-12-25 (twentieth) — a plain prevention record to fixed recipients leaves the board readable (#8094) · Accepted · S75

The trig46 audit found Morningtide's Light ("until your next turn, prevent all damage that would be dealt to you")
making the whole board opaque for a full round: 9 of the 21 "Something in play could change how these triggers resolve"
prompts in its 32 games, most of them batches with no damage in them (Trostani's gain beside Garruk's Uprising's draw).
It is a `ScopeGame` record with `ModPreventFromSource`, which the eleventh amendment's rule for scoped records refused.
Fog's "prevent all combat damage this turn" (`ModPreventCombatDamage`) was refused the same way.

1. **The rule.** `plainPreventionRecord`: a record whose every mod is `ModPreventCombatDamage` or `ModPreventFromSource`
   carrying nothing but its kind, its player and `CombatOnly`, either game-wide (`ScopeGame`: "to you", "to that player",
   or to everything) or pinned to the permanents it protects (`ScopeNone`, naming no player), no longer makes the board
   opaque. While one is in play, a batch that deals damage is also read as causing `EventDamagePrevented`, so a
   "whenever damage is prevented" row (Selfless Squire) still reacts.
2. **The argument.** The recipients are fixed: a player, everything, or objects pinned as they are (CR 400.7). The
   record reads nothing a step can change, since it has no source, property or recipient filter to recheck as the
   damage would be dealt (CR 615.9), and it neither spends a charge nor does anything with the damage it prevents. So it
   prevents the same damage in either order. A step's declared damage to a protected recipient is then the most that
   step can do: the life it is read as losing is an overestimate, which keeps the elimination rule asking (the
   conservative direction), and a damage or life watcher still counts as a reactor. A pinned record's duration is still
   the ripple rule's.
3. **Not covered.** A charge (`ModPreventDamage`, or an `Amount`), whose charge goes to whichever damage comes first; a
   "next damage from a source" shield; a follow-up (`Then`, `To`: a gain, counters or damage for the damage prevented);
   a pinned or filtered source, a CR 615.9 recheck, a recipient filter or "you and <types> you control"; a random amount;
   "dealt to and dealt by"; a redirection; and any field added later. All still make the board opaque.

No snapshot, wire or closure-field change.

### Tests

- `effects/tests/to/trigger_independence_prevention_8094_test.go`: Morningtide's Light's record (for the active player or
  an opponent), Fog's and Druid's Deliverance's beside God-Pharaoh's Statue's drain and a delayed draw, and Guttersnipe's
  and Firebrand Archer's damage at a shielded opponent, resolve with no prompt, and the shield still prevents the damage.
  A 3-point charge and a combat shield with a follow-up still make the board opaque; Selfless Squire beside damage at its
  shielded controller still asks (reactor), and Vivi's damage at a shielded opponent at 1 life beside Ugin's exile of
  their permanent still asks (elimination).

**Back-out.** Dropping the `plainPreventionRecord` call in `triggerOrderBoardOpaqueLocked` brings every prompt back.

## Amendment 2026-12-25 (twenty-first) — a replacement that only scales its event's amount is not a reactor (#8095) · Accepted · S75

The trig46 audit found `reactorLocked` counting every battlefield replacement whose `Watches` overlap a batch's events as
a reactor, as it counts a trigger: "Doubling Season watches tokens being created" beside Myr Battlesphere's Myr and a
draw, "Angel of Vitality watches life totals" beside five batches of "gain 1 life". trig42 saw the same for token
makers beside Grumgully. A replacement puts nothing on the stack between the items. One that only scales the amount of
each event it applies to, and decides whether it applies from that event alone, applies the same way to each item's
event in either order.

1. **The declaration.** `ReplacementEffect.ScalesOnly` (`ScaledCounterPlacement`, `ScaledTokenCreation`,
   `ScaledLifeGain`, in `trigger_scaling_replacement.go`) says the effect only scales that one kind of event, as its
   `Modification` says, and that `AppliesTo` reads only the event: its own object's characteristics and controller,
   the creating or gaining player, and the source's controller. Never a count of the board, a life total, the turn's
   history or whose turn it is. Declared on `TokensDoubled` and `AnyPlayersTokensDoubled` (Doubling Season, Parallel
   Lives, Anointed Procession, Primal Vigor and the rest of that family), Doubling Season's counter row, Hardened Scales,
   and `LifeGainBecomes` whenever its modification is `ModifyAdd` or `ModifyMultiply` (Angel of Vitality, Rhox
   Faithmender). Phial of Galadriel's "at 5 or less life" gate and Alhammarret's Archive (whose modification is cleared
   for the snapshot corpus) take it off again.
2. **The rule.** `scalingReplacementSetAside`: a battlefield replacement that declares `ScalesOnly`, watches exactly that
   event's kind, declares a `ModifyAdd` or `ModifyMultiply` of at least 1, and is mandatory is not a reactor.
3. **The argument.** The effect changes how much of each event happens, never which events happen or to what, so every
   object a step writes and every event kind it causes is as declared, and two items' conflict on an object, a board or
   graveyard condition, or a watcher of the event is still the check's. Whether it applies can't change partway
   through the batch: it reads only the event, and a control or characteristic change of the object an event names is
   a tie on that object already. A change to its own source is the rules flag's (`markRulesLocked`: an item that changes
   a permanent bearing a replacement conflicts with every other item). Scaling the amount can't reach another rule:
   counters on a permanent and tokens don't change the event kinds a footprint declares, and a larger gain of life moves
   no one toward 0, which is all the elimination rule reads.
4. **Not covered.** A damage or life-loss amplifier (Torbran, Bloodletter of Aclazotz) changes who can be brought to 0,
   and a draw multiplier who can deck out: they keep reacting. So do a player's counters (poison), an entry replacement
   (Kismet's "enters tapped", Grumgully's "enters with an additional +1/+1 counter"), whose added state a later step
   that touches the entering permanent can see in one order and not the other (an "untap all" before or after a token
   enters tapped), a "may", a once-per-turn or board-dependent filter, and any row without the declaration.

No snapshot, wire or closure-field change: `ScalesOnly` is catalog data on a `ReplacementEffect`, which is never
written to disk.

### Tests

- `effects/tests/s82v/scales_only_test.go`: every `ScalesOnly` row in the catalog has a scaling modification, watches
  exactly its kind, is mandatory, never applies to a player's counters or a loss of life, applies to some probe event,
  and gives the same answer on every probe event after the board, the life totals and the turn are changed. A board
  count, a life threshold, a second watched kind, a halving and a loss amplifier declared as a gain one are caught.
- `effects/tests/to/trigger_independence_scaling_8095_test.go`: Angel of Vitality (either player's) beside God-Pharaoh's
  Statue's drain and a delayed draw, and Doubling Season, or Parallel Lives with Hardened Scales, beside Young
  Pyromancer's Elemental and Guttersnipe's damage resolve with no prompt, and Doubling Season still makes two
  Elementals. Torbran beside two damage triggers, and Ugin's exile of a Doubling Season beside Vivi's damage, still ask.
- `effects/tests/to/trigger_independence_7813_test.go`: Doubling Season leaves the list of real reactors beside the
  aristocrats board (Zulaport Cutthroat's drain and Pitiless Plunderer's Treasure), and
  `TestDoublingSeasonBesideTheAristocratsDoesNotAsk` holds the batch to no prompt, two Treasures and one drain. Academy
  Manufactor, which replaces the token with others, stays on the list.

**Back-out.** Dropping the `scalingReplacementSetAside` check in `reactorLocked` brings every prompt back.

## Amendment 2026-12-25 (twenty-second) — the player who controlled a departing creature draws, with a footprint (#8089) · Accepted · S75

The pass45 audit of Planechase tables (#8089) found planes' triggered rows declaring no footprint, so a batch with one
always asked. The largest was Takenuma's "whenever a creature leaves the battlefield, its controller draws a card": a
wipe under it asked for the order of ten draws beside Solemn Simulacrum's, Skullclamp's or Super Shredder's trigger.

1. **One step.** `FootprintLeaverControllerDraws` ("leaver_controller_draws"): the player who controlled the permanent
   whose leaving triggered the item, as it last existed on the battlefield (CR 603.10a: the triggering `EventLTB`'s
   `LastKnownController` stamp), draws N cards. It is read as `FootprintDrawStepPlayerDraws` is (seventh amendment), for
   that one player, and only while the event carries the stamp and the player is in the game; an exit with no stamp is
   refused. The primitive is `effects.TheLeaverControllerDraws`; Takenuma's draw row is now
   `Do(TheLeaverControllerDraws{N: 1})`, keeping its slot and so its catalog ref. With a stamp it draws for that player
   even when the card itself can no longer be found (a token that left), as the printed text says; with none it falls
   back to the card's controller as it sits now, as before.
2. **The argument.** The player is fixed by the triggering event before the batch exists, so the step draws for the
   same player in every order, and two draws commute. A draw watcher still reacts, and a player who
   would draw from an empty library is still the elimination rule's. The plane's source being in the command zone
   changes nothing the step reads.
3. **Not covered.** Takenuma's chaos bounce, Agyrem's two "return it at the beginning of the next end step" rows and
   Ten Wizards Mountain's two rows still declare no footprint and keep asking (#8089 stays open for them).

No snapshot, wire or closure-field change.

### Tests

- `effects/tests/ex/footprint_conformance_test.go`: `TheLeaverControllerDraws` draws for the stamped controller and does
  nothing else.
- `effects/tests/to/trigger_independence_takenuma_8089_test.go`: a wipe of Zulaport Cutthroat and three creatures under
  Takenuma (four draws beside three drains) resolves with no prompt, each controller draws, and the drains land. Scrawling
  Crawler on the board, or an opponent with an empty library, still asks.

**Back-out.** Restoring Takenuma's closure body brings the prompt back.

## Amendment 2026-12-25 (twenty-third) — a death trigger that only schedules a delayed return of its card, with a footprint (#8089) · Accepted · S75

The same Planechase audit (#8089) found Agyrem's two death rows ("return the white creature to the battlefield", "return
the nonwhite creature to its owner's hand", each "at the beginning of the next end step") declaring no footprint. A
wipe under Agyrem asked for the order of every one of them (seed 4501000 T6: an 11-trigger prompt), though each only
creates a delayed trigger for its own card.

1. **One step.** `FootprintScheduleForEventCard` ("schedule_for_event_card"): one delayed trigger is created naming the
   card the item's triggering `EventLTB` moved, if that card is still in a graveyard and is not a token (CR 603.7a: the
   delayed ability exists from when the item resolves). Creating it emits no event and changes no object, player or
   zone, so the step declares only a read of that card, and that the item reads its own event (two items of the row
   name different cards). An exit that names no card is refused. The primitive is `effects.ScheduleForTheDeadCard`
   (`Label`, `Body`), Agyrem's former closure moved as it was; both death rows are now a `Do` of it in the same slots,
   keeping their catalog refs, and the delayed bodies' keys are unchanged.
2. **The argument.** Each item touches only its own card, read as it sits in the graveyard as the item resolves, so
   another item that moves or changes that card ties with it (an object tie, which asks), and a player the batch could
   take out of the game who owns it is the elimination rule's (CR 800.4a takes their cards with them). The delayed
   triggers the items leave differ only in the order they wait in, and they are ordered on their own, by the same
   check, when they trigger at the end step. So the order the items resolve in never shows.
3. **Not covered.** The end-step returns themselves (Agyrem's two delayed bodies) still declare no footprint and keep
   asking; returning creatures one at a time can show (an entry watcher between them). Ten Wizards Mountain's two rows
   and Takenuma's chaos bounce need kinds this amendment does not add: a keyword grant to a locked-in set of
   creatures beside a counter on one of them is an object tie today, and commuting the two needs its own argument.

No snapshot, wire or closure-field change: the delayed trigger and its body are what they were.

### Tests

- `effects/tests/ex/footprint_conformance_test.go`: `ScheduleForTheDeadCard` on an opponent's destroyed creature queues
  one delayed trigger naming that card, emits nothing, and declares the card read.
- `effects/tests/to/trigger_independence_agyrem_8089_test.go`: a wipe of Zulaport Cutthroat and four creatures across
  two players under Agyrem (five returns beside three drains) resolves with no prompt (on the base it asked "The game
  can't tell whether the order of these triggers matters"), the drains land, five returns wait, and at the end step the
  white creatures come back and the nonwhite ones go to their owners' hands. An opponent at 1 life whose cards are among
  the dead still asks (elimination).

**Back-out.** Restoring Agyrem's closure body brings the prompt back.

## Amendment 2026-12-25 (twenty-fourth) — a draw is no characteristic conflict for a P/T static that reads no hand or library (#8127) · Accepted · S75

The trig49 audit of enters, landfall and cast-trigger tables (#8127) found Trostani's "gain life equal to its toughness"
beside a plain "draw a card" asking whenever a P/T static was on the board: 19 prompts in 6 of 32 games, 10 of them in
one game beside Caretaker's Talent's own draw and its "creature tokens you control get +2/+2".

1. **The rule.** `characteristicReadConflict` (the #3013 amendment) already let an item that only moves life totals past
   a P/T static that does not declare `DependsOnLifeTotal`. It now also lets an item whose only changes are life totals
   and draws (`writesOnlyLifeAndDraws`: no object written, no mill, scry or surveil, no zone move, token, player counter
   or designation) past a P/T static that declares none of `DependsOnHandSize`, `DependsOnLibraryTop` and
   `DependsOnLibrarySize` (`layerStatics.cards`). A P/T static that reads a life total still conflicts with every write,
   as before.
2. **The argument.** A draw moves a card from the top of a library to a hand, two hidden zones. The layer engine's
   contract (`layerVersionBump`) is that a hand-only move re-runs the layer pass only for a static that declares it
   reads a hand or a library, so no other static's output, and no characteristic read through it, can differ between
   the orders. A draw watcher is still the reactor rule's, and a draw from an empty library is still the elimination
   rule's.

No snapshot, wire or closure-field change.

### Tests

- `effects/tests/to/trigger_independence_draw_statics_8127_test.go`: a creature token entering under Trostani and
  Caretaker's Talent resolves with no prompt (on the base it asked "What one of these triggers does can change Caretaker's
  Talent's bonus, which another trigger counts"), the draw and the gain land. With Kagemaro, First to Suffer (P/T equal
  to the cards in its controller's hand) on the board it still asks, counted under `characteristic`.
- The #3013 tests are unchanged: Elvish Archdruid beside Marwyn's counter still asks, and Righteous Valkyrie's
  life-keyed anthem beside two gains still asks.

**Back-out.** Dropping the `writesOnlyLifeAndDraws` clause in `characteristicReadConflict` brings the prompts back.

## Amendment 2026-12-25 (twenty-fifth) — the creature that entered gains a keyword until end of turn, with a footprint (#8128) · Accepted · S75

The same audit (#8128) found Rapid Augmenter's "whenever another creature you control with base power 1 enters, it gains
haste until end of turn" in 16 prompts in 4 of 32 games: a closure, so every entry batch spread across it and another
permanent's trigger asked (seed 4949106: beside Nesting Dovehawk's "+1/+1 counter" on itself).

1. **One step.** `FootprintKeywordOnSubject` ("keyword_on_subject"): the permanent whose entering triggered the item (the
   item's `Trigger.Object` on an `EventETB`) gains keywords until end of turn, a layer-6 record pinned to that object,
   if it is still that object on the battlefield (CR 400.7). The step reads the object, writes it while it is there,
   reads its own event, and emits nothing; an entry with no object snapshot is refused. The primitive is
   `effects.TheEnteredGainsUntilEOT` (`Keywords`, `Label`); Rapid Augmenter's haste row is now a `Do` of it in the same
   slot, keeping its catalog ref. It now also checks the object's epoch, so a creature that left and came back before
   the item resolved no longer gains haste.
2. **The argument.** A keyword record changes only the one object it names, so it is read as any write of that object:
   another item that reads or writes it ties (Trostani's toughness read of the same creature asks), a rules-bearing
   object makes the write a rules change (`markRulesLocked`), a P/T static on the board is the characteristic rule's,
   and a delayed trigger or record naming it is the ripple rule's. Nothing watches a keyword being gained.
3. **Not covered.** Ten Wizards Mountain's flying grant to every creature you control (#8089) writes a set locked in as
   it resolves, which another item's entry can change; it needs its own argument. Rapid Augmenter's "if it wasn't cast"
   row is still a closure (and misses tokens, #8131).

No snapshot, wire or closure-field change.

### Tests

- `effects/tests/ex/footprint_conformance_test.go`: `TheEnteredGainsUntilEOT` gives the entering creature haste, emits
  nothing, and declares the creature written.
- `effects/tests/to/trigger_independence_entered_keyword_8128_test.go`: a cast 1/1 Elf under Rapid Augmenter and Marwyn,
  the Nurturer (haste on the Elf beside Marwyn's counter on herself) resolves with no prompt and the Elf has haste; on
  the base it asked "The game can't yet compare Rapid Augmenter's trigger with the others". With Trostani, whose gain
  reads the same Elf's toughness, it still asks, counted under `object_tie`.

**Back-out.** Restoring Rapid Augmenter's closure body brings the prompt back.

## Amendment 2026-12-25 (twenty-sixth) — impulse draw from your own library, with a footprint (#8129) · Accepted · S75

The trig49 audit (#8129) found Stella Lee, Wild Card's "whenever you cast your second spell each turn, exile the top
card of your library; until the end of your next turn, you may play that card" in 17 prompts in 9 of 16 cast-heavy
games: a closure, so a cast batch holding it always asked, 7 times beside Prowess's "+1/+1 until end of turn" alone.

1. **One step.** `FootprintImpulseExile` ("impulse_exile"): the item's controller exiles the top N cards of their own
   library and may play them for a while. It marks that library as touched beyond a draw from its top
   (`triggerAccess.beyondDraw`, the mill's mark) and emits `EventZoneMove`, the event the move emits; it reads and
   writes no object on the battlefield and no life total. The primitive is `effects.ExileTopYouMayPlay` (`N`,
   `Window`: this turn or until the end of your next turn); Stella Lee's row is now a `Do` of it in the same slot,
   keeping its catalog ref.
2. **The argument.** The cards it moves are the library's top cards, so a draw, mill, scry, surveil or another impulse
   exile of the same library ties with it under the library rule (which card is exiled and which is drawn or milled
   depends on the order). The move to exile is a zone move, so a zone-move or exile watcher is the reactor rule's, and
   a graveyard or board condition that watches zone moves still asks. The play permission it stamps names only the
   cards it exiled, which no other step in the vocabulary names or reads; it is used after the batch, not in it. Its
   step reveals the cards, so a "you may" item beside it keeps its prompt (`footprintReveals` does not list it); it
   makes no choice as it resolves (`footprintDecides` lists it).
3. **Not covered.** Valakut Exploration's landfall exile is linked to the enchantment ("cards exiled with this", read
   by its end-step sweep) through `ExileTopLinked` and stays a closure; beside Icetill Explorer's mill it would ask
   either way. Impulse draw from another player's library, face down, or with a budget or a filter is not this step.

No snapshot, wire or closure-field change.

### Tests

- `effects/tests/ex/footprint_conformance_test.go`: `ExileTopYouMayPlay` in both windows moves the top cards from the
  controller's library to exile and emits only what it declares. The probe accepts a card that left a declared library
  for exile, the shared zone, when the step declares the zone move.
- `effects/tests/to/trigger_independence_impulse_8129_test.go`: Stella Lee beside a prowess creature, on the second
  spell, resolves with no prompt and exiles one card; on the base it asked "The game can't yet compare Stella Lee's
  trigger with the others". Beside a second-spell mill of the same library it still asks, counted under `library`.

**Back-out.** Restoring Stella Lee's closure body brings the prompt back.

## Amendment 2026-12-25 (twenty-seventh) — "untap this creature", with a footprint (#8151) · Accepted · S75

The trig51 audit of Planechase and Casual-style tables (#8151) found Thermo-Alchemist's "whenever you cast an instant or
sorcery spell, untap this creature" in 14 prompts in 3 of 48 games: a closure, so every instant or sorcery cast beside
another cast trigger asked (seed 5151400, T6: 9 prompts beside Archmage Emeritus's draw, Veyran's pump, Third Path
Iconoclast's Soldier and Kessig Flamebreather's ping).

1. **One step.** `FootprintUntapSource` ("untap_source"): the item's source untaps, if it is still on the battlefield and
   still the object that triggered (CR 400.7). It reads the source, writes it while it is on the battlefield, and emits
   `EventUntapCard` (none when the source was already untapped, CR 701.26b, which is less than it declares). The
   primitive is `effects.UntapThis`, `B31UntapSelf` as a `Do` step. Thermo-Alchemist's row and the four
   "whenever you cast a noncreature spell, untap this creature" rows (Blisterspit Gremlin, Zephyr Scribe, Kindlespark
   Duo, Tal Shiar Analyst) are now a `Do` of it in the same slot, keeping their catalog refs.
2. **The argument.** It is `FootprintCounterOnSource`'s argument with a tap state in place of a counter: a write of the
   one object, so another item that reads or writes it ties, a rules-bearing source makes it a rules change
   (`markRulesLocked`), a P/T static on the board is the characteristic rule's (the layer engine re-runs on a tap
   change), and an untap watcher is the reactor rule's. It reveals nothing and makes no choice as it resolves.
3. **Not covered.** The optional "you may untap it" rows (Leonin Battlemage, Inspired Sprite) and the untaps written
   inside activated abilities stay as they are.

No snapshot, wire or closure-field change.

### Tests

- `effects/tests/ex/footprint_conformance_test.go`: `UntapThis` untaps a tapped source, emits only the untap and
  changes only the source.
- `effects/tests/to/trigger_independence_untap_8151_test.go`: a tapped Thermo-Alchemist beside a prowess creature, on
  an instant, resolves with no prompt and the Alchemist is untapped; on the base it asked "The game can't yet compare
  Thermo-Alchemist's trigger with the others". With an untap watcher on the board it still asks, counted under
  `reactor`.

**Back-out.** Restoring Thermo-Alchemist's closure body brings the prompt back.

## Amendment 2026-12-25 (twenty-eighth) — a graveyard filter on a zone-move watcher (#8156) · Accepted · S75

The trig51 audit (#8156) found Disa the Restless's "whenever a Lhurgoyf permanent card is put into your graveyard from
anywhere other than the battlefield, put it onto the battlefield" in 7 prompts in 3 of 24 Planechase games, as a
reactor: it watches zone moves, and a token's entry is declared as one, so every batch that made a token beside it asked
(seeds 5151300 and 5151307: Young Pyromancer's Elemental beside Veyran's pumps).

1. **One declaration.** `TriggeredAbility.GraveyardWatch` (`NotFromBattlefield`): the row sees only a card put into a
   graveyard from anywhere other than the battlefield, as `EntryWatch` (#3556) and `LifeWatch` (#7820) declare theirs.
   It is a promise about `AppliesTo`, probed for every catalog row that declares it
   (`TestGraveyardWatchRowsMatchOnlyTheirFilter`: no death, no entry, no exile matches). Disa's row declares it.
2. **The set-aside.** `reactorLocked` sets such a row aside (`graveyardWatchSetAside`) when every kind it watches that
   the batch causes is a zone move, a mill or a discard, and no item can put a card into a graveyard except from the
   battlefield. The footprint steps that can are the mill and the surveil (`triggerAccess.graveyardFeed`, gathered into
   `batchEntries.graveyard`); a death or a sacrifice leaves the battlefield, and a token's entry, an exile, an impulse
   exile and a return from exile go nowhere near a graveyard. A mana-tax batch (#7755) is not read step by step, and
   its decline counters a spell, which goes to a graveyard from the stack, so it sets the flag and keeps asking.
3. **Not covered.** Other "put into your graveyard from anywhere other than the battlefield" and "from your library"
   rows (Syr Konrad's second clause, Sidisi) don't declare the filter yet. Disa's Tarmogoyf token row stays
   undescribed beside other items: the token's characteristic-defining power reads every graveyard.

No snapshot, wire or closure-field change: the declaration is data on the catalog row.

### Tests

- `effects/tests/to/trigger_independence_graveyard_watch_8156_test.go`: the catalog probe above; Disa beside Young
  Pyromancer and a prowess creature, on an instant, resolves with no prompt and makes the Elemental (on the base it
  asked "Disa the Restless watches cards changing zones."); with a "whenever you cast a noncreature spell, mill a card"
  probe beside them it still asks, counted under `reactor`.

**Back-out.** Dropping Disa's `GraveyardWatch` (or the `graveyardWatchSetAside` call) brings the prompts back.

## Amendment 2026-12-25 (twenty-ninth) — "each opponent mills N", with a footprint (#8159) · Accepted · S75

The trig52 audit (64 four-seat games on landfall, upkeep, beginning-of-combat and cast tables, seeds 5200000–5203015)
found Ruin Crab's "Landfall — Whenever a land you control enters, each opponent mills three cards" named in 87 of 1,445
prompts in 8 games: a closure, so every landfall batch it was in asked (seed 5202000: beside Lotus Cobra; seed 5203000:
beside Scythecat Cub; beside Tatyova, Aesi and Chocobo Racetrack).

1. **One step.** `FootprintMillEachOpponent` ("mill_each_opponent"): each opponent of the item's controller still in the
   game mills N cards, one at a time in APNAP order. It is `FootprintMill` for each of those players: their cards are
   touched beyond a draw (so a draw or another mill of the same library ties under `library`), and the step emits
   `EventMill` and `EventZoneMove`. A milled card is public, so `footprintReveals` counts the step (an optional item
   beside it keeps the prompt), and `footprintDecides` does not: a mill chooses nothing. The primitive is
   `effects.MillEachOpponent{N}`, the keyed `MillEachPlayerInTurn` (#4266), so a CR 616 prompt on one library is still a
   restore point. Ruin Crab, Manic Scribe's enters row, Deepmuck Desperado and Aether Syphon are now a `Do` of it in the
   same slot, keeping their catalog refs.
2. **The argument.** As for the controller's own mill: what a mill writes is the milled player's library and graveyard.
   An item that touches another player's cards, a life total, or the controller's own board can't see it, a "whenever
   you mill" or zone-move watcher is the reactor rule's, and a graveyard count on a P/T static is the characteristic
   rule's. It sets `triggerAccess.graveyardFeed`, as the controller's own mill does, so a `GraveyardWatch` row (the
   twenty-eighth amendment) beside it still asks.
3. **Not covered.** Hedron Crab's "target player mills three cards" (a target, not each opponent) and Hag of Scoured
   Thoughts' mill-then-exile are still closures.

No snapshot, wire or closure-field change.

### Tests

- `effects/tests/ex/footprint_conformance_test.go`: `MillEachOpponent` moves only opponents' cards and emits only what
  it declares.
- `effects/tests/to/trigger_independence_mill_each_opponent_8159_test.go`: Ruin Crab, Tatyova and Tireless Provisioner
  on one land resolve with no prompt, and each opponent mills three; on the base it asked "The game can't yet compare
  Ruin Crab's trigger with the others". Beside Aesi's "you may draw a card" it still asks.

**Back-out.** Restoring Ruin Crab's closure body brings the prompts back.

## Amendment 2026-12-25 (thirtieth) — a combat-only filter on a damage watcher (#8177) · Accepted · S75

The trig51 audit (#8177) found "whenever ~ deals combat damage to a player" and "whenever one or more creatures you
control deal combat damage to a player" rows in 6 prompts as reactors: they watch `EventDealDamage`, so every batch
that dealt noncombat damage beside one asked ("<card> watches damage."). Yuriko, the Tiger's Shadow beside Firebrand
Archer's and Kessig Flamebreather's pings (seed 5151400 T7), Ninja of the Deep Hours beside Guttersnipe (5151404 T9),
Ongoing Investigation, Evercoat Ursine, and Disa the Restless's Tarmogoyf row once #8156 set its other row aside.

1. **One declaration.** `TriggeredAbility.DamageWatch` (`CombatOnly`): the row sees only combat damage, as
   `EntryWatch` (#3556), `LifeWatch` (#7820) and `GraveyardWatch` (#8156) declare theirs. It is a promise about
   `AppliesTo`, probed for every catalog row that declares it (`TestDamageWatchRowsMatchOnlyCombatDamage`: damage
   from the row's own creature to an opponent or to its controller, with `Combat` unset, matches nothing; with it set,
   at least one row matches). `effects.CombatDamageOnly` sets it, and the two printed-shape helpers
   (`WheneverThisDealsCombatDamageToAPlayer`, `WheneverOneOrMoreCreaturesYouControlDealCombatDamageToAPlayer`) call
   it, which covers Ninja of the Deep Hours, Ongoing Investigation and Disa. Yuriko's and Evercoat Ursine's own rows
   declare it too.
2. **The set-aside.** `reactorLocked` sets such a row aside (`damageWatchSetAside`) when damage being dealt is the
   only kind it watches that the batch causes. Combat damage is dealt only as a combat damage step's turn-based
   action (CR 510.2), and no batch item's resolution is one, so nothing a batch does can trigger the row. No footprint
   is read: the answer is the same for every batch.
3. **Not covered.** Rows built from `On(EventDealDamage, …)` with their own combat condition (the
   `ThisDealtCombatDamageToAPlayerOrPlaneswalker` family, the batch helpers' subtype variants other than Yuriko's)
   don't declare the filter yet; each can, behind the probe. A row that watches any damage ("whenever a source you
   control deals damage") still reacts.

No snapshot, wire or closure-field change: the declaration is data on the catalog row.

### Tests

- `effects/tests/to/trigger_independence_combat_damage_8177_test.go`: the catalog probe above; Yuriko, Ninja of the
  Deep Hours, Ongoing Investigation, Evercoat Ursine and Disa each declare the filter; Impact Tremors and Molten
  Gatekeeper on one entry, beside an opponent's Yuriko, Ninja and Ongoing Investigation, resolve with no prompt (on
  the base it asked "… watches damage."); with a "whenever a source you control deals damage, draw a card" probe
  beside them it still asks, counted under `reactor`.

**Back-out.** Dropping `CombatDamageOnly` from the helpers (or the `damageWatchSetAside` call) brings the prompts back.

## Amendment 2026-12-25 (thirty-first) — a spend rider's trigger, with a footprint (#8157) · Accepted · S75

The trig51 audit (#8157) found Path of Ancestry's "when that mana is spent to cast a creature spell that shares a
creature type with your commander, scry 1" in 9 prompts in 3 Casual-style games, all `mardu-vampires`'s Vampire
casts beside Edgar Markov's eminence token or City of Brass's damage: "The game can't yet compare Path of Ancestry's
trigger with the others". A spend rider (#1547) is no catalog row: its item is keyed under `mana-rider/dispatch` by its
registry key, so it never had a footprint.

1. **One declaration, read as a delayed body's is.** `game.ManaSpendTrigger.Footprint` is the registered trigger's
   footprint, read for an item keyed under `mana-rider/dispatch` (`manaRiderTriggerAccessLocked`) the way #8038's
   delayed-body declaration is: only for an item that is exactly what the engine makes at the spend (the controller,
   the label, the source, `Params.Name` and the spell paid for as `Payload[0]`, which counts as read). It is the
   registry's to set: `effects.WhenManaSpent` derives it with `FootprintOfRow` from an `Effect` that is a `Do` of
   footprinted steps, as `classifyFootprint` does for a catalog row, and a trigger with a target clause has none.
2. **Path of Ancestry's effect is `Do(Scry{N: 1})`,** a scry of the spender's library, so its Vampire cast beside
   Edgar's 1/1 token goes on with no prompt. Lapis Orb of Dragonkind's scry 2, Gilanra's draw and The Magical City's
   counter were already a `Do` and now declare theirs too. Barracks of the Thousand's Gnome Soldier declares one the
   check refuses (its power and toughness count the board), so its batches still ask.
3. **Conformance.** `TestManaSpendRiderFootprintsDoOnlyWhatTheyDeclare` resolves the engine's own item
   (`ManaRiderItemForTest`) for every registered trigger with a footprint (`ManaSpendFootprintTriggers`) and fails
   on any change or event outside the declaration, with #8038's checks (`resolveWithinDeclaration`). A declaration
   the check refuses on the test's board is skipped, except Path's, which must be read.

No snapshot, wire or closure-field change: the footprint is data in the rider registry, which no `Game` reaches, and
the item is built as before.

### Tests

- `effects/tests/ex/footprint_conformance_rider_test.go`: Path's rider declares one scry 1; the conformance test above.
- `effects/tests/to/trigger_independence_spend_rider_8157_test.go`: Edgar Markov in the command zone, a Vampire cast
  with Path's {B}: no prompt, and Edgar's token is made (on the base it asked "can't yet compare"); with a "whenever
  you cast a creature spell, draw a card" probe beside it, it still asks.

**Back-out.** Dropping the `mana-rider/dispatch` branch of `triggerAccessLocked` (or Path's `Do`) brings the prompts
back.

## Amendment 2026-12-25 (thirty-second) — a delayed body keyed by its object declares its footprint (#8214) · Accepted · S75

The trig56 audit looked at delayed and end-step trigger ordering. It found that the thirteenth amendment (#8038) reads a
delayed body's declaration only for an item whose `Params` are empty. Some sacrifice bodies name their creature in
`Params.Object` instead of the card list, so they can act on it only while it is still that object (CR 400.7,
603.7c). So they were never described, and every batch they joined asked "The game can't tell whether the order of
these triggers matters". There are two such bodies. `meek-attack/sacrifice` serves Sneak Attack, Through the Breach,
Treacherous Urge, Cauldron Dance, Apprentice Necromancer, Arms Race, Meek Attack and Planebound Accomplice.
`incandescent-soulstoke/sacrifice` serves Incandescent Soulstoke, Wake the Dead, Wings of Hubris, In Thrall to the Pit,
Fatal Frenzy and Macabre Mockery. Shared helpers' "it gains haste, sacrifice it at the beginning of the next end step"
reach more cards through both bodies.

1. **The seam, extended.** `BodyRef.FootprintOfObject(steps...)` is `Footprint` for a body that acts on the object its
   trigger names in `Params.Object` and reads no other param. `delayedTriggerAccessLocked` reads that object as the
   steps' one listed card, after any card targets. It refuses an item whose `Params` carry anything besides the object,
   or name no object. The item is otherwise checked against `delayedItemPlainFields`, as before. The opt-in is filled at
   init beside the declarations, and no `Game` reaches it, so the closure ratchet is unchanged.
2. **Both bodies declare `FootprintSacrificeTargets`.** The step is what the body does: the controller sacrifices the
   object if they still control it on the battlefield (CR 701.21a). The body also checks the object's epoch. The step
   doesn't, so if the creature has left and come back, the step describes more than the body does, which never hides an
   order.
3. **The argument** is the thirteenth amendment's. The object is fixed when the trigger is created. A death watcher is
   the reactor rule's (Zulaport Cutthroat beside the Statue still asks), and a second removal of the same creature is an
   object tie. A creature that bears rules is `markRulesLocked`'s.

No snapshot, wire or closure-field change: the item is unchanged, and the declaration is read off its body key.

### Tests

- `effects/tests/ex/footprint_conformance_delayed_test.go`: both bodies have a `listsObject` case. Each resolves its
  real item over one of the controller's nontoken creatures, and the case fails on anything outside the declaration.
- `effects/tests/to/trigger_independence_object_delayed_8214_test.go`: Sneak Attack end to end beside God-Pharaoh's
  Statue gives no prompt, the creature is sacrificed and the opponent loses 1. On the base it asked "The game can't yet
  compare Sneak Attack's trigger with the others". So do Soulstoke's sacrifice beside the Statue and a Sneak Attack
  sacrifice beside an unearth exile. Zulaport Cutthroat, a second removal of the same creature and an item with more
  `Params` still ask.

**Back-out.** Dropping the two `FootprintOfObject` declarations brings the prompts back.

## Amendment 2026-12-25 (thirty-third) — delayed triggers from one source that list different cards aren't copies (#8215) · Accepted · S75

The sub-PR 8 skip (`identicalItems`) reads a batch as interchangeable when every item has one source card and one
label, and #3021 asks again only when the copies read their subjects through a static. The trig56 audit found that
delayed triggers break that reading. Two activations of Kiki-Jiki, or of Sneak Attack, schedule two "sacrifice the
creature" items. They share the source and the label, but each lists its own creature. When one of the creatures
watches the other die, the order shows, and the player was never asked (CR 603.3b). Kiki-Jiki's copy of Zulaport
Cutthroat sacrificed after the other token drains twice, and sacrificed before it drains once.

1. **The rule.** `identicalBatchOrderShowsLocked` already describes every item of an identical batch. If every item's
   body declares a delayed footprint (the thirteenth and thirty-second amendments) and two items differ in their body,
   their card list or their `Params` (`delayedItemsListDifferentCards`), the batch gets the check any other batch gets:
   `triggerOrderConflictLocked`, and it asks for the reason that check finds.
2. **What doesn't change.** Catalog triggers keep the sub-PR 8 skip and #3021 exactly as before. An identical batch
   with an item the check can't describe stays skipped, as #3021 decided. So this adds no prompt the footprint check
   wouldn't give, and two sacrifices of two vanilla tokens still give none.

No snapshot, wire or closure-field change.

### Tests

- `effects/tests/to/trigger_independence_delayed_same_source_8215_test.go`: two same-source sacrifices, one of
  Zulaport Cutthroat and one of a vanilla token, as Kiki-Jiki's card list and as Sneak Attack's object. Each asks, and
  answering token first drains 2 while Zulaport first drains 1. On the base there was no prompt. Two vanilla tokens, two
  vanilla Sneak Attack creatures and two undescribed same-source returns give none.

**Back-out.** Dropping the `delayedItemsListDifferentCards` branch restores the silent skip.

## Amendment 2026-12-25 (thirty-fourth) — a delayed return to hand, with a footprint (#8216) · Accepted · S75

The trig56 audit found three more delayed returns at the next end step with no declaration, so every batch they joined
asked:

- `zara/return-to-hand`, which is object-keyed: Ilharg, the Raze-Boar, Greasefang, Okiba Boss, Nahiri, the Harbinger,
  Swift Warkite, Dragon Mask, Surprise Deployment, Scrappy Bruiser, Arthur, Marigold Knight, Anzrag's Rampage and
  Cauldron Dance.
- `graveyard/return-listed-to-hand`: The Locust God, The Scorpion God, Liesa, Forgotten Archangel, Rienne, Angel of
  Rebirth and Tiana, Ship's Caretaker.
- `flicker/return-exiled-with-a-plus-one-counter`: Otherworldly Journey and Long Road Home, the one flicker return the
  eighteenth amendment (#8039) left out.

1. **One new step.** `FootprintReturnToHandTargets` ("return_to_hand_targets"): each listed card that is on the
   battlefield or in a graveyard goes to its owner's hand. It writes each such card and touches its owner's cards unless
   it is a token, which ceases to exist (CR 111.7). It emits a zone move, and for a card that leaves the battlefield an
   LTB and an unattach too. The Zara body declares it with `FootprintOfObject` (the thirty-second amendment), and the
   graveyard body with `Footprint`. Each body acts on only one of the two zones, and Zara's also checks the object's
   epoch, so the step may describe more than the body does, never less.
2. **Journey's counter.** `FootprintStep.CounterOnEach` marks a `WithCounters` return whose counter goes on every
   returned card, not only a creature or planeswalker ("with a +1/+1 counter on it"). The return body declares
   `FootprintReturnExiled{WithCounters, CounterOnEach}`, and the eighteenth amendment's entry rules are unchanged.
3. **The argument** is the thirteenth amendment's. The cards are fixed when the trigger is created. A watcher of permanents
   leaving is the reactor rule's, and that rule stays conservative: Zulaport Cutthroat beside a return to hand still
   asks. A return and a sacrifice of one creature is an object tie, and a returned card that bears rules is
   `markRulesLocked`'s or the eighteenth amendment's.

No snapshot, wire or closure-field change.

### Tests

- `effects/tests/ex/footprint_conformance_delayed_test.go`: Zara's body has a `listsObject` case, the graveyard body a new
  `listsGraveyard` case (a card of the controller's, an opponent's, and one still on the battlefield), and Journey's
  return the `listsExiled` case.
- `effects/tests/to/trigger_independence_delayed_returns_8216_test.go`: an Ilharg return, a Locust God return and an
  Otherworldly Journey return, each beside God-Pharaoh's Statue. None asks, and each card ends in its owner's hand, or
  on the battlefield with its counter. On the base all three asked "The game can't tell whether the order of these
  triggers matters". Zulaport Cutthroat, and a return and a sacrifice of one creature, still ask.

**Back-out.** Dropping the three declarations brings the prompts back.

## Amendment 2026-12-25 (thirty-fifth) — the player who cast the spell draws, with a footprint (#8089) · Accepted · S75

The trig51 audit (#8089) saw Coal Hill School's "whenever a player casts a historic spell, that player draws a card" in
three prompts, among them two draws for the same player (a cast beside Mesa Enchantress's draw, seed 5151104 T9).
The row was a closure, so every batch it joined asked.

1. **One step.** `FootprintCasterDraws` ("caster_draws"): the player who cast the spell that triggered the item, the
   triggering `EventCast`'s Actor, draws N cards. It is read as `FootprintDrawStepPlayerDraws` (seventh amendment) and
   `FootprintLeaverControllerDraws` (twenty-second) are, for that one player, and only while the event is a cast and
   the player is in the game; anything else is refused. The primitive is `effects.TheCasterDraws`; Coal Hill School's
   draw row is now `Do(TheCasterDraws{N: 1})`, keeping its slot and so its catalog ref.
2. **The argument** is the twenty-second amendment's. The caster is fixed by the triggering event before the batch
   exists, so the step draws for the same player in every order, and two draws commute. A draw watcher still reacts,
   and a caster who would draw from an empty library is still the elimination rule's. The plane being in the command
   zone changes nothing the step reads.
3. **Not covered.** Coal Hill School's chaos return, Ten Wizards Mountain's two rows, Takenuma's chaos bounce and
   Agyrem's end-step returns still declare no footprint (#8089 stays open for them).

No snapshot, wire or closure-field change.

### Tests

- `effects/tests/ex/footprint_conformance_test.go`: `TheCasterDraws` draws for the caster and does nothing else.
- `effects/tests/to/trigger_independence_coal_hill_8089_test.go`: an artifact cast under Coal Hill School with Vedalken
  Archmage out resolves with no prompt and the caster draws two. On the base it asked "The game can't tell whether the
  order of these triggers matters". Scrawling Crawler on the board, or a caster with an empty library, still asks.

**Back-out.** Restoring Coal Hill School's closure body brings the prompt back.

## Amendment 2026-12-25 (thirty-sixth) — undying's and persist's return, with a footprint (#8284) · Accepted · S75

The trig58 audit (death triggers under mass removal) found that a sweeper over an undying or persist creature asked for
an order whenever any other death trigger joined the batch: Wrath of God over Young Wolf and Blood Artist asked "The game
can't yet compare Young Wolf's trigger with the others". The dies-return bodies (`undying/return`, `persist/return`,
`oildying/return`, `undying_persist.go`) are engine keyword triggers with no catalog row and no declaration.

1. **One step.** `FootprintReturnSourceFromGraveyard` ("return_source_from_graveyard"), with `Counter`: the item's own
   card, while it is still the graveyard object it became as it died (CR 400.7e), returns to the battlefield under its
   owner's control with one counter of that kind (CR 702.93a, CR 702.79a). The three bodies declare it in
   `keyedBodyFootprints`, keyed by their on-disk names (the body values reach the table through the engine, an
   initialization cycle; `TestDiesReturnFootprintKeysNameTheirBodies` pins the names).
2. **What it reads and writes.** It reads its card. Its intervening "if" reads the departed permanent's last-known
   counters (CR 603.4), the same frozen record the trigger was put on the stack with, so nothing in the batch can change
   it: a failed condition, or a card no longer the same graveyard object, is an item that does nothing. Otherwise it
   writes the card, touches its owner's graveyard, records one entry under the owner, and emits an entry, a zone move
   and a counter placed.
3. **What it refuses.** The returning card is read by the eighteenth amendment's rule (`returningCardInertLocked`): a
   card that brings a triggered ability of its own (Kitchen Finks, Geralf's Messenger, Murderous Redcap), a static, a
   replacement beyond its own "enters tapped" or "enters with counters", text left to the table, or a legend rule
   choice leaves the item undescribed, and the batch asks as before. So does a persist creature with toughness 1 or
   less, which its -1/-1 counter kills at once (CR 704.5f).
4. **What still asks.** Undying and persist on one card (a persist creature beside Mikaeus, the Unhallowed's grant) both
   read and write that card, so the batch asks: "These triggers both change …". An entry watcher on the board (Impact
   Tremors) is the reactor rule's.

No snapshot, wire or closure-field change.

### Tests

- `effects/tests/ex/footprint_conformance_dies_returns_8284_test.go`: each of the three bodies, made by a real death,
  resolves within its declaration, and the card is back with one counter.
- `game/dies_return_footprint_test.go`: the table's keys are the bodies' own, with the right counter.
- `effects/tests/to/trigger_independence_dies_returns_8284_test.go`: Wrath of God over Blood Artist, Young Wolf and two
  Bears resolves with no prompt (on the base it asked), and so do two plain undying creatures. A persist creature with
  Mikaeus's undying, Impact Tremors beside the wolf, and a 1/1 persist creature still ask.

**Back-out.** Dropping the three `keyedBodyFootprints` entries brings the prompts back.

## Amendment 2026-12-25 (thirty-seventh) — the dying creature's controller loses life, with a footprint (#8295) · Accepted · S75

The trig58 audit found Massacre Wurm's "whenever a creature an opponent controls dies, that player loses 2 life" and
Archfiend of the Dross's "…, its controller loses 2 life" written as closures with `Params.Player`. So a wipe that killed
an opponent's creatures beside any other death trigger asked: Massacre Wurm and Blood Artist over two of an opponent's
Bears gave a 6-item prompt, "The game can't yet compare Massacre Wurm's trigger with the others".

1. **One step.** `FootprintLeaverControllerLosesLife` ("leaver_controller_loses_life"): the player who controlled the
   departing permanent as it last existed (CR 603.10a), the triggering `EventLTB`'s stamp, loses N life. It is read as
   `FootprintLeaverControllerDraws` (twenty-second amendment) is, only from a stamped exit and while that player is in
   the game, and the loss is `FootprintLoseLifeEachOpponent`'s for that one player. The primitive is
   `effects.TheLeaverControllerLosesLife`. Both rows are now `Do(TheLeaverControllerLosesLife{N: 2})`, keeping their
   slots and so their catalog refs.
2. **The argument** is the twenty-second amendment's. The loser is fixed by the triggering event before the batch exists,
   so the step costs the same player the same life in every order. Losses commute with losses and with other players'
   gains. A loss that can take that player to 0 partway through is still the elimination rule's, and a life watcher on
   the board is still the reactor rule's.

No snapshot, wire or closure-field change.

### Tests

- `effects/tests/ex/footprint_conformance_test.go`: `TheLeaverControllerLosesLife` costs the exit's controller 2 life
  and does nothing else.
- `effects/tests/to/trigger_independence_leaver_loses_life_8295_test.go`: both rows declare the step. Wrath of God over
  Massacre Wurm (or Archfiend of the Dross), Blood Artist and an opponent's two Bears resolves with no prompt, and the
  opponent loses 8 (on the base it asked). With the opponent at 3 it still asks, for the elimination reason.

**Back-out.** Restoring the two closure rows brings the prompt back.

## Amendment 2026-12-25 (thirty-eighth) — counters on each creature of a type, and tokens counted off the item, with footprints (#8298) · Accepted · S75

The trig58 audit found four death payoffs with no footprint, so a wipe over any of them beside another death trigger
asked "The game can't yet compare X's trigger with the others". Two of them fit a step: Cordial Vampire's "put a +1/+1
counter on each Vampire you control" was a closure, and Elenda, the Dusk Rose's "create X 1/1 Vampire tokens, where X is
Elenda's power" was a closure over the X her `Build` froze. Wrath of God over Elenda, Blood Artist and a Bear beside an
opponent's two Bears gave a 10-item prompt.

1. **`FootprintCounterOnEachSubtype`** ("counter_on_each_subtype", with the new `FootprintStep.Subtype`): N counters of
   kind `Counter` on each creature the item's controller controls with the subtype, as the source's text names it (CR
   612.2, read through `TextReaderForEffect`, which answers a departed source's last words). The check reads the
   creatures through the layers as the item would resolve now: each is read and written, so another item that touches
   one is an object tie, and the item sets `traitReads`. The set itself is read: an item that can put a permanent onto
   the battlefield under that player (an entry it records under them, or an entry it does not place) asks, as the
   reactor rule does, with the sentence "<card> watches permanents entering the battlefield". The entry is not
   filtered by subtype; an entry of another type still asks. The primitive is `effects.CounterOnEachOfTypeYouControl`,
   and Cordial Vampire's row is now `Do(CounterOnEachOfTypeYouControl{Subtype: "Vampire"})`.
2. **`FootprintCreateToken` with `AmountFromItem`**: the token step whose count is the item's `Params.Amount`, as the
   S82 drain and Sanguine Bond's loss read theirs (#8064). The count is frozen as the trigger is put on the stack (Elenda's
   last-known power, CR 603.10a, 608.2h), so no item of the batch can change it, and the token step reads nothing else.
   The primitive is `effects.CreateTokensForItemAmount`; Elenda's death row keeps its `Build` and is now
   `Do(CreateTokensForItemAmount{…})`. Both rows keep their slots and so their catalog refs.
3. **The argument.** After a wipe every Vampire is gone, so Cordial Vampire's counters land on nothing in every order,
   and Elenda's counters on herself find no Elenda; the tokens she leaves are the same tokens in every order. Counters
   on living Vampires beside a drain that reads none of them are the same counters in every order. Where the order
   shows it still asks: Elenda dying under a living Cordial Vampire puts Vampires onto the battlefield that the counters
   reach only if her trigger resolves first.

Fecundity (a "may" decided by the dying creature's controller) and Mimic Vat (an optional exile and the artifact's own
exile pile) are not described: each needs a design of its own, recorded on #8298.

No snapshot, wire or closure-field change.

### Tests

- `effects/tests/ex/footprint_conformance_test.go`: `CounterOnEachOfTypeYouControl` puts a counter on the
  controller's two Vampires and not the opponent's, and `CreateTokensForItemAmount` makes the item's two tokens, each
  within its declaration.
- `effects/tests/to/trigger_independence_vampire_payoffs_8298_test.go`: both rows declare the steps. Wrath of God over
  Cordial Vampire and Blood Artist, or over Elenda and Blood Artist, resolves with no prompt (on the base both asked), and
  a Bear dying under Cordial Vampire and Blood Artist too. Elenda dying alone under a living Cordial Vampire still asks.

**Back-out.** Restoring the two closure effects brings the prompts back.

## Amendment 2026-12-25 (thirty-ninth) — exalted's pump of its attacker, with a footprint (#8335) · Accepted · S75

The trig60 audit of attack triggers found that exalted has no footprint. So a lone attack under an exalted permanent
asked "The game can't yet compare Akrasan Squire's trigger with the others" whenever another attack trigger fired with
it. A Bear attacking alone under two Akrasan Squires, with Hellrider on the battlefield, asked for an order of two
+1/+1s on the Bear and Hellrider's 1 damage to the defender. Exalted is an engine keyword trigger (`exalted/pump`,
CR 702.83a) whose item pins the attacker in `Params.Object` by instance ID and object epoch. `keyedBodyFootprints`
declared only prowess, and `keyedTriggerAccessLocked` refused every item with `Params` set.

1. **`FootprintPumpObject`** ("pump_object"): the object the item names in `Params.Object` gets +N/+N until end of turn,
   a layer-7c record pinned to it, if it is still that object on the battlefield (CR 400.7). The step reads that object
   and the item's source, which names the record, and pumps the object only while it is the same object on the
   battlefield. As for `FootprintPumpSource`, `markRulesLocked` counts the pumped object as written, and a pump of a
   rules-bearing object sets `pumpRules`.
2. **`keyedBodyFootprints`** declares `exalted/pump` as one `FootprintPumpObject` with N 1. `keyedTriggerAccessLocked`
   accepts `Params` holding the attacker and nothing else, only for a body whose footprint has that step. Any other
   param is still refused.
3. **Two `Commutes` items are not compared with each other.** `triggerOrderConflictLocked` skips a pair whose items
   both pass `commutesForOrdering`, the pairwise form of the #1511 skip. Two exalted instances from two sources both
   pump the one lone attacker, an object tie the check would otherwise ask about, and #1511 already argues they leave
   the same board in either order. Each is still compared with every other item of the batch.
4. **The argument** is prowess's (#3013). Each exalted instance reads only whether its pinned attacker is still the same
   object, and writes only a +1/+1 to it. Registering the record emits no event. An item that reads or writes the
   attacker (a fight, a count of its power, Krenko, Tin Street Kingpin's "tokens equal to Krenko's power") still ties
   with it, and an undescribed item still asks.

No snapshot, wire or closure-field change.

### Tests

- `game/trigger_footprint_keyed_test.go`: the keyed-body conformance case builds exalted's item for a probe that attacks
  alone, resolves it, and finds only the declared +1/+1 on the attacker.
- `effects/tests/to/trigger_independence_exalted_trig60_test.go`: a Bear attacking alone under two Akrasan Squires and
  Hellrider goes on with no prompt (on the base it asked). The defender loses 1 and the Bear is a 4/4. Krenko attacking
  alone beside an Akrasan Squire still asks.

**Back-out.** Removing the `exalted/pump` row from `keyedBodyFootprints` and the pairwise `Commutes` skip brings the
prompts back.

## Amendment 2026-12-25 (fortieth) — a creature filter on an entry watcher (#8340) · Accepted · S75

The trig61 audit (#8340) of batches where several permanents enter at once found that a "whenever a creature enters"
row is a reactor for any entry. Prosperous Innkeeper entering beside Soul Warden and Impact Tremors asked "Soul Warden
watches permanents entering the battlefield." for its Treasure, and so did Living End with Pitiless Plunderer's
Treasure beside Mulldrifter's draw and Soul Warden's gain. Nothing in play could see the Treasure, so every order was
the same game. The rows' conditions are the catalog's three "a creature enters" predicates
(`effects.AnotherCreatureEntered`, `CreatureEnteredUnderYourControl`, `AnotherCreatureEnteredUnderYourControl`), which
about 130 card files use.

1. **One declaration.** `EntryWatch.Creature`: the row sees only a creature entering. It sits beside `Land`,
   `YourControl` (#3556) and `Subtypes` (#8203). The registry declares it, with `YourControl` for the "you control"
   predicates, on any row that watches `EventETB` and whose condition is one of the three
   (`effects.classifyEntryWatch`, which reads the condition by code pointer as `classifyEnters` does for #8019). It
   never changes a filter a card file declared. A row whose condition wraps a predicate in a closure of its own is
   not declared, and it is read as before. `TestEntryWatchRowsMatchOnlyTheirFilter` probes every declared row: none
   may match a Treasure or a land entering, and for `YourControl` none may match an opponent's creature. The test
   also fails if fewer than 100 rows declare the filter.
2. **The set-aside.** `entryWatchSetAsideLocked` reads it as it reads the other filters. `batchEntries.mayMatch`
   skips an entry whose token template is typed and names no creature type (`footprintEntry.mayBeCreature`). An entry
   whose footprint doesn't type it might be a creature: a return from a graveyard or from exile, or a delayed return.
   So might every entry while a layer-4 or copy static is on the board (`boardChangesTypesLocked`), since March of the
   Machines makes a Treasure a creature as it enters.
3. **The argument.** A creature-entry watcher triggers only on a creature entering, which is what its probe holds it to. A batch that puts only
   noncreature permanents onto the battlefield gives it nothing to trigger on in any order, so it can't make the order
   show. Where the order shows it still asks: Hornet Queen's Insects beside Soul Warden and Impact Tremors, and
   Prosperous Innkeeper under March of the Machines.

This narrows decision 3 of the #3013 amendment ("watchers: no change for now") in the way the #3556, #7820, #8156 and
#8177 amendments do: a watcher that declares its filter is read by it. Watchers without a declared filter are counted
by event kind, as before. No snapshot, wire or closure-field change: the field is plain data on a catalog row.

### Tests

- `effects/tests/to/trigger_independence_creature_entry_8340_test.go`: Prosperous Innkeeper beside Soul Warden and
  Impact Tremors, and Living End with Pitiless Plunderer, Mulldrifter and Soul Warden, give no prompt (on the base
  both asked). Hornet Queen beside the same two, and Innkeeper under March of the Machines, still ask.
- The tests that used Soul Warden or Impact Tremors as their unfiltered watcher now use Reckless Fireweaver, which
  sees the Treasure. They also say the creature watcher no longer asks: `TestATreasureBatchDoesNotAskBesideSoulWarden`,
  `TestProvisionerDoesNotAskBesideACreatureEntryWatcher` and `TestSolemnInPlayBesideSoulWardenDoesNotAsk`.

**Back-out.** Removing `classifyEntryWatch` from `FileDef` brings the prompts back, and the probe fails on its row count.

## Amendment 2026-12-25 (forty-first) — counters on each creature you control, with a footprint (#8341) · Accepted · S75

The trig61 audit (#8341) found Cathars' Crusade's "Whenever a creature you control enters, put a +1/+1 counter on each
creature you control" written as a closure, so every batch it was in asked "The game can't yet compare Cathars'
Crusade's trigger with the others". That included Raise the Alarm under Cathars' Crusade and Soul Warden (two Crusade
and two Soul Warden triggers), and Empty the Warrens under Cathars' Crusade and Impact Tremors.

1. **`FootprintCounterOnEachCreature`** ("counter_on_each_creature"): N counters of kind `Counter` on each creature the
   item's controller controls. It's the thirty-eighth amendment's `FootprintCounterOnEachSubtype` without a subtype.
   The check reads the creatures through the layers as the item would resolve now: each is read and written, so
   another item that touches one is an object tie, and the item sets `traitReads`. The set itself is read
   (`triggerAccess.creatureSetReads`). An item that can put a permanent onto the battlefield under that player asks,
   as the subtype step does, with "<card> watches permanents entering the battlefield". The primitive is
   `effects.CounterOnEachCreatureYouControl`. Cathars' Crusade's row is now
   `Do(CounterOnEachCreatureYouControl{N: 1})`, with the same label and slot, so its catalog ref is unchanged.
2. **The argument.** Counters on the controller's creatures beside a gain or damage to opponents, which read none of
   them, are the same counters in every order. Two Crusade triggers put the same counters on the same creatures in
   either order. Where the order shows it still asks: under Cathars' Crusade, Hornet Queen's four Insects get the
   counter for the Queen only if her token trigger resolves first.

The other rows that call `B11PutCountersOnEachCreatureYouControl` from a closure are not converted. No snapshot, wire
or closure-field change.

### Tests

- `effects/tests/ex/footprint_conformance_test.go`: `CounterOnEachCreatureYouControl` puts a counter on each of the
  controller's two Bears and not on the opponent's, within its declaration.
- `effects/tests/to/trigger_independence_cathars_crusade_8341_test.go`: the row declares the step. Raise the Alarm under
  Cathars' Crusade and Soul Warden, and Empty the Warrens under Cathars' Crusade and Impact Tremors, give no prompt
  (on the base both asked), with two counters on each creature. Hornet Queen under Cathars' Crusade still asks.

**Back-out.** Restoring the closure brings the prompts back.

## Amendment 2026-12-26 (forty-second) — the Swords' discard, untap and targeted damage, with footprints (#8346) · Accepted · S75

The trig60 audit (#8346) found the Swords' "whenever equipped creature deals combat damage to a player" rows written as
closures, so every combat-damage batch with one of them asked "The game can't yet compare Sword of Feast and Famine's
trigger with the others". That included Sword of Feast and Famine beside Ohran Frostfang's "draw a card", where the
discard, the untap and the draw are the same in every order.

1. **`FootprintDamagedPlayerDiscards`** ("damaged_player_discards"): the player the triggering damage was dealt to (the
   item's `Trigger.Event.Target` on an `EventDealDamage`) discards N cards of their choice. That player's hand and
   graveyard are touched beyond a draw (`cards`, `beyondDraw`), so a draw, mill or discard of theirs in the batch asks;
   the card goes to a graveyard from a hand (`graveyardFeed`); and it emits `EventDiscardCard` and `EventZoneMove`, so a
   discard watcher is the reactor rule's. It is not in `footprintReveals` or `footprintDecides`: the card is shown and
   the player chooses, so an optional item beside it keeps asking (#7821).
   - **The hidden pool.** A card can make a discard more than a move to the graveyard: madness exiles it and offers a
     cast (CR 702.35a), a discard replacement puts it elsewhere (Obstinate Baloth), and an ability that works from a
     hidden zone or the graveyard can trigger on it. Any of those puts a new item on the stack between the batch's
     items. The check can't know which card will be picked, and it must not tell the table what a hand holds. So the
     step is read only while **every card in that player's hand and library** is plain (`discardPoolInertLocked`):
     the engine runs it, it has no replacement, no discard-by-an-opponent rule, no madness, and no triggered or static
     ability that works outside the battlefield. Whether the prompt appears then says only that the player's unseen
     cards, together, include such a card, which is a fact about their deck, not their hand.
2. **`FootprintUntapLandsYouControl`** ("untap_lands_you_control"): every land the item's controller controls untaps.
   Each is read and written, the set is read (`triggerAccess.landSetReads`), and an item that can put a permanent onto
   the battlefield under that player asks, as the forty-first amendment's counters do. It emits `EventUntapCard`.
3. **`FootprintDamageTargetPlayer`** ("damage_target_player"): the item's source deals N damage to its chosen target,
   read only while that target is a player still in the game. A card target keeps the prompt: damage to a creature or
   planeswalker can destroy it, which the step doesn't describe. The source is read as `FootprintDamageEachOpponent`'s
   is. A row that declares it needs a target clause, like `FootprintTargetPlayerLosesLife`.
4. **The cards.** Sword of Feast and Famine's row is now `Do(DamagedPlayerDiscardsStep{N: 1}, UntapLandsYouControl{})`,
   and Sword of Fire and Ice's `Do(DamageChosenTargets{N: 2}, DrawCards{N: 1})`, with the same labels and slots, so their
   catalog refs are unchanged. Both rows and Ohran Frostfang's now declare `DamageWatch.CombatOnly` (#8177): each
   matches only combat damage, so none of them is a reactor to Fire and Ice's own 2 damage.
5. **The argument.** The damaged player's discard, the controller's untap, damage to a player and a draw read nothing
   the others write. Feast and Famine beside War and Peace still asks (#8325): War and Peace counts that player's hand,
   and has no footprint.

The other Swords (Body and Mind, Light and Shadow, Truth and Justice, War and Peace) are not converted. No snapshot,
wire or closure-field change.

### Tests

- `effects/tests/ex/footprint_conformance_test.go`: `DamagedPlayerDiscardsStep` (a discard by the damaged opponent),
  `UntapLandsYouControl` (the controller's two tapped lands untap and the opponent's doesn't) and `DamageChosenTargets`
  (2 damage to a player target) stay within their declarations.
- `effects/tests/to/trigger_independence_swords_8346_test.go`: both rows declare their steps. Feast and Famine beside
  Ohran Frostfang, and Fire and Ice aimed at the damaged player beside Ohran, give no prompt (on the base both asked),
  with the discard, the untap, the damage and the draws all landing. Fire and Ice aimed at a creature still asks, and so
  does Feast and Famine with Basking Rootwalla (madness) in the damaged player's hand or in their library. The trig60
  tests still find Feast and Famine beside War and Peace asking.

**Back-out.** Restoring the closures brings the prompts back.

## Amendment 2026-12-26 (forty-third) — Mimic Vat's imprint, with a footprint (#8298) · Accepted · S75

The trig58 audit (#8298) found Mimic Vat's "Whenever a nontoken creature dies, you may exile that card. If you do,
return each other card exiled with Mimic Vat to its owner's graveyard" written as a closure, so every death batch with
it asked "The game can't yet compare Mimic Vat's trigger with the others", including one creature dying under Mimic
Vat and Blood Artist.

1. **`FootprintExileDeadCardWithSource`** ("exile_dead_card_with_source"): the card whose death triggered the item
   (`Trigger.Event.CardID` on an `EventLTB`) is exiled from its graveyard with the item's source, and every other card
   exiled with that source goes to its owner's graveyard. The dead card is read, and written while it is in a
   graveyard; the item reads its own event (`ownReads`). The source is read and written: the link names it, so two
   such items of one Vat tie on it ("These triggers both change Mimic Vat"), since which card stays exiled depends on
   the order. Every card now exiled with the source (any object of it, a superset) is written. The graveyards of the
   dead card's owner and of each returned card's owner are touched beyond a draw, the returned cards reach a graveyard
   from exile (`graveyardFeed`), and the step emits `EventZoneMove`. Exiled cards are public, so it is in
   `footprintReveals` and `footprintDecides`' lists: the row's "you may" is decided on what the board shows (#7821).
   Writing the Vat doesn't make the item a rules item: its triggered and activated abilities don't change how other
   items resolve (`objectInertLocked`).
2. **The card.** Mimic Vat's row is now `OptionalAboutIt(On(…, Do(ExileDeadCardReturnOthers{})))`, with the same label,
   question and slot, so its catalog ref is unchanged. The "if you do" tail keeps its key, `mimic-vat/return-others`
   (an on-disk identity), now registered by `effects.ExileDeadCardReturnOthers`.
3. **The argument.** One death under Mimic Vat beside a drain: the imprint touches the dead card, the Vat and the cards
   exiled with it, and the drain only life totals, so every order is the same game. A batch of the Vat's items alone
   is copies of one ability, which the #1511 skip doesn't ask about, as before.

Fecundity's row on #8298 waits on the owner question there (a "may" whose chooser is the dying creature's controller).
No snapshot, wire or closure-field change.

### Tests

- `effects/tests/ex/footprint_conformance_test.go`: `ExileDeadCardReturnOthers` exiles an opponent's dead creature card
  from the graveyard and returns the card exiled with the source before, within its declaration.
- `effects/tests/to/trigger_independence_mimic_vat_8298_test.go`: the row declares the step. One death under Mimic Vat
  and Blood Artist gives no prompt (on the base it asked), the dead card is exiled and the old one returned. Wrath of
  God over two creatures under Mimic Vat and Blood Artist still asks, on the Vat.

**Back-out.** Restoring the closure brings the prompts back.

## Amendment 2026-12-26 (forty-fourth) — the damaged player's mill, with a footprint (#8379) · Accepted · S75

After #8346, Sword of Body and Mind's "you create a 2/2 green Wolf creature token and that player mills ten cards" was
still undescribed: its mill was a closure on `Trigger.Event.Target`, so the Sword beside Ohran Frostfang's draw asked.

1. **`FootprintDamagedPlayerMills`** ("damaged_player_mills"): the player the triggering damage was dealt to (the
   forty-second amendment's `FootprintDamagedPlayerDiscards` player) mills N cards. It is `FootprintMill` for that
   player: their library and graveyard are touched beyond a draw, the cards reach a graveyard from the library
   (`graveyardFeed`), and it emits `EventMill` and `EventZoneMove`. A milled card is public, so `footprintReveals`
   counts it; it decides nothing.
2. **The card.** The row is now `Do(CreateToken{2/2 green Wolf}, DamagedPlayerMills{N: 10})`, with the same label and
   slot, and declares `DamageWatch.CombatOnly` (#8177).
3. **The argument.** The Wolf, the damaged player's mill and a draw of the controller's read nothing the others write.
   A draw, mill or discard of the damaged player in the batch still asks.

No snapshot, wire or closure-field change.

### Tests

- `effects/tests/ex/footprint_conformance_test.go`: `DamagedPlayerMills` mills the damaged opponent within its
  declaration.
- `effects/tests/to/trigger_independence_body_and_mind_8379_test.go`: the row declares both steps. Body and Mind beside
  Ohran Frostfang gives no prompt (on the base it asked), with the Wolf, ten cards milled and the draw. Body and Mind
  beside Feast and Famine still asks.

**Back-out.** Restoring the closure brings the prompt back.

## Amendment 2026-12-26 (forty-fifth) — doubling the counters on its own source, with a footprint, and "enters with counters" set aside in play (#8377) · Accepted · S75

The trig64 audit (#8377) looked at creatures that enter with +1/+1 counters, beside the replacements that scale
counters. It played 22 arena games on fresh seeds 64640000 and up. Mossborn Hydra asked in 5 prompts. Four of them
said "The game can't yet compare Mossborn Hydra's trigger with the others", because its landfall "double the number of
+1/+1 counters on this creature" was a closure. One said "Mossborn Hydra watches cards changing zones", because its
own "enters with a +1/+1 counter" replacement wasn't marked as applying only to its own entry. In fixtures, Mossborn
Hydra beside Rampaging Baloths asked on every land, and so did the same board with Hardened Scales or Doubling Season.

1. **`FootprintDoubleCountersOnSource`** ("double_counters_on_source"): as many counters of kind `Counter` on the item's
   source as it has as the item resolves, if it is still on the battlefield (CR 701.10e). The count reads only the
   source's own counters, so the step's access is `FootprintCounterOnSource`'s. The source is read and written, the
   step records counters on it (`triggerAccess.countersOn`) and emits `EventCounterPlaced`. Another item that writes or
   reads the source is an object tie and asks. The counters are placed through `AddCounter`, so Hardened Scales and
   Doubling Season scale the doubling the same way in every order. The rule from #8095 already sets those replacements
   aside as scaling only. The primitive is `effects.DoubleCountersOnThis{Kind}`. Mossborn Hydra's landfall and
   Primordial Hydra's upkeep rows are now `Do(DoubleCountersOnThis{Kind: +1/+1})`, with the same labels and slots, so
   their catalog refs are unchanged.
2. **`EntryOnly` on "enters with N counters".** Eight catalog self-replacements apply only to their own object's entry
   but didn't declare `EntryOnly`: Mossborn Hydra, Reyhan, Storm Entity, Ulamog the Defiler, Agent's Toolkit,
   Arixmethes, Unbreathing Horde and Myriad Construct. Each now does.
   `TestEntryOnlyReplacementsApplyOnlyToTheirOwnEntry` holds them to the meaning, which `reactorLocked` and
   `objectInertLocked` already read. On a permanent in play, the replacement is set aside, as a tapland's is.
3. **The argument.** A doubling of the Hydra's own counters, beside a token, a gain, a draw or a drain that doesn't
   touch the Hydra, gives the same counters and the same board in every order. Where the order shows, it still asks:
   under Cathars' Crusade, the Beast entering before the doubling puts a counter on the Hydra that the doubling then
   doubles.

**Not covered.** Primordial Hydra's own "trample as long as it has ten or more +1/+1 counters" static makes it a
rules-bearing object (`markRulesLocked`). So any counter on it still asks, footprint or not. Voracious Hydra's modal
ETB ("double the counters, or fight") is a modal trigger, and modal rows have no footprint. No snapshot, wire or
closure-field change.

### Tests

- `effects/tests/ex/footprint_conformance_test.go`: `DoubleCountersOnThis` doubles a source's two counters, within its
  declaration.
- `effects/tests/to/trigger_independence_double_counters_8377_test.go`: both Hydras' rows declare the step. Mossborn
  Hydra beside Baloths gives no prompt, with no replacement (2 → 4), with Hardened Scales (2 → 5) or with Doubling
  Season (2 → 6 and two Beasts); on the base all three asked. Storm Entity in play beside Baloths and Tatyova gives no
  prompt; on the base it asked, "Storm Entity watches cards changing zones". Under Cathars' Crusade it still asks.

**Back-out.** Restoring the closures and dropping `EntryOnly` brings the prompts back.

## Amendment 2026-12-26 (forty-sixth) — a modal trigger's chosen bullets, with footprints (#8381) · Accepted · S75

The trig64 audit (#8381) found every modal triggered row undescribed: `triggerAccessLocked` gave up on `row.Modes !=
nil`, and the registry declared no footprint for a row with a mode clause. In arena seed 64640901, turn 6, Charming
Prince entering beside Soul Warden asked "The game can't yet compare Charming Prince's trigger with the others". With
"You gain 3 life" chosen, that's two gains, the same in either order. A modal trigger's bullets are chosen as it's put
on the stack (CR 603.3c), before the order is, so the check can read them.

1. **`game.ModeOption.Footprint`**, engine-owned like `TriggeredAbility.Footprint`. The registry
   (`effects.classifyFootprint`, `modeFootprints`) stamps it on its own copy of the row's `ModeSpec`. A bullet gets one
   only when:
   - the row does nothing but its bullets: its `Effect` is an empty `Do()`, with no target clause, no `Build`, no
     `TargetsFrom`, and no "you may" another player decides, traded or asked before the stack;
   - the bullet is untargeted and written with `effects.ModeSteps` (#4019);
   - every step declares a footprint.

   Anything else stays nil.
2. **The check.** For a modal row, `chosenModesFootprint` is the item's footprint: each chosen bullet's, in printed
   order (CR 608.2c, `PrintedModeOrder`), as the item will resolve them. A chosen bullet with no footprint, or an item
   with no chosen bullet, keeps the batch asking ("can't yet compare"). The rest of the check reads it as any row's
   footprint.
3. **Converted rows.** Charming Prince's row body is `Do()`. Its "Scry 2." and "You gain 3 life." bullets are
   `ModeSteps` of `Scry{N: 2}` and `GainLife{Amount: 3}`. Its targeted exile bullet is unchanged. Voracious Hydra's row
   body is `Do()`, and its doubling bullet is `ModeSteps` of the forty-fifth amendment's `DoubleCountersOnThis`. Its
   targeted fight bullet is unchanged. The labels and slots are the same, so the catalog refs are unchanged.

**Not covered.** The catalog's other modal triggered rows keep their `ModeDoing` closures and keep asking. They can be
converted one at a time, with no further engine change. No snapshot, wire or closure-field change.

### Tests

- `effects/tests/to/trigger_independence_modal_8381_test.go`:
  - Charming Prince's scry and gain bullets declare their steps and its exile bullet doesn't; Voracious Hydra's
    doubling does and its fight doesn't.
  - Charming Prince's gain beside Soul Warden doesn't ask (+4 life), and Voracious Hydra's doubling beside Soul Warden
    doesn't ask (X = 3 → 6 counters, +1 life). On the base both asked: every modal row was undescribed.
  - Charming Prince's exile bullet beside Soul Warden still asks.

**Back-out.** Dropping the stamp (or the check's read of it) brings the prompts back.

## Amendment 2026-12-26 (forty-seventh) — a token adder is not a reactor (#8382) · Accepted · S75

The trig64 audit (#8382) found Stridehangar Automaton's "those tokens plus an additional 1/1 Thopter" read as a reactor
to every token batch: 9 of 169 logged prompts asked "Stridehangar Automaton watches tokens being created", in Veyran,
Murmuring Mystic, Third Path Iconoclast and Talrand batches of up to 10 triggers. The twenty-first amendment set aside a
replacement that only scales its event's amount. A replacement that appends one fixed group of tokens to each creation
it applies to, deciding from that creation alone, is the same case.

1. **`ScalesOnly: ScaledTokenCreation` now also admits `ModifyAddTokens`.** `scalingReplacementSetAside` reads past a
   mandatory battlefield replacement that watches only `EventTokenCreated` and declares either a scaling or a token
   adder, provided the added token is inert (`tokenTemplateInert`, no keyword trigger).
2. **The extra token is an entry.** It is a permanent entering under the adder's controller, so for any batch that
   creates a token, `tokenAdderEntriesLocked` adds each adder's token to the batch's entries before the reactor rule
   runs. An entry filter (`EntryWatch.Creature`, `Land`, `Subtypes`) then sees Stridehangar's Thopter beside a Treasure.
   This is read whoever creates the token, which is wider than the adder's own filter and only costs a prompt.
3. **Declared on:** Stridehangar Automaton (which now also declares its `Modification`), Xorn, Jolene, the Plunder Queen,
   and `PlusAnAdditionalTokenReplacement` (Peregrin Took, Quina, Qu Gourmet). The conformance test
   `TestScalesOnlyDeclarationsReadOnlyTheirEvent` accepts the adder and now also probes a Treasure creation, so a
   filter that sees only artifacts or Treasures is shown to be stable.

The argument: each item's creation gets the same extra token whichever order the items resolve in, and anything that
watches the extra token entering is a reactor on its own. No snapshot, wire or closure-field change.

### Tests

- `effects/tests/to/trigger_independence_token_adder_8382_test.go`: an instant under Stridehangar Automaton, Murmuring
  Mystic and Third Path Iconoclast gives no prompt (on the base it asked), with one Bird, one Soldier and one Thopter.
  With Reckless Fireweaver it still asks. Prosperous Innkeeper's Treasure beside Soul Warden and Impact Tremors under
  Stridehangar still asks, because the Thopter is a creature; without the added entry it would not.

**Back-out.** Removing the adders' `ScalesOnly` brings the prompts back.

## Amendment 2026-12-26 (forty-eighth) — a God's own type removal doesn't type an entering token (#8383) · Accepted · S75

The trig64 audit (#8383) found `boardChangesTypesLocked` reading any layer-4 static as one that could make an entering
token a creature or a land, which turns off every entry filter (`EntryWatch.Creature`, the fortieth amendment; `Land`,
#3556). A Theros God's "isn't a creature unless your devotion to X is five or more" is one, but it applies to the God
alone. On seed 64640800, turn 4, Captain Lannery Storm's Treasure beside Goldspan Dragon's Treasure asked "Purphoros
watches permanents entering the battlefield".

1. **`StaticAbility.SelfOnly`** declares that `AppliesTo` is true of no object but the static's own source.
   `boardChangesTypesLocked` reads past such a static: a token entering the battlefield is a new object, never the
   source. Leaving it unset is always safe and costs a prompt.
2. **Declared on** the Gods' devotion gates: `effects.GodUnlessDevotion`, `GodUnlessDevotionToColors`, and the
   hand-written gates of Heliod, Sun-Crowned, Thassa, Deep-Dwelling and Thassa, God of the Sea.
3. **The probe.** `TestSelfOnlyStaticsApplyToTheirSourceOnly` seeds each declaring card beside a second copy of it, a
   Bear on each side and two tokens, and asks `AppliesTo` of each at low and at high devotion: true only of the source,
   and of the source at least once. `TestAWrongSelfOnlyDeclarationIsCaught` shows it refuses a static over the
   controller's creatures, over every card of its name, over tokens, and one that applies to nothing.

No snapshot, wire or closure-field change.

### Tests

- `effects/tests/to/trigger_independence_god_self_type_8383_test.go`: Prosperous Innkeeper entering beside Purphoros,
  Soul Warden and Impact Tremors gives no prompt (on the base it asked "Purphoros watches permanents entering the
  battlefield"), and the opponent loses 3. Under March of the Machines the same board still asks.

**Back-out.** Removing the `SelfOnly` skip in `boardChangesTypesLocked` brings the prompts back.

## Amendment 2026-12-26 (forty-ninth) — a token coming into the game is no graveyard move (#8403) · Accepted · S75

The trig65 audit (#8403) logged every trigger-order prompt in 12 four-seat heuristic games (seeds 65650000 + 100·t +
0…3). 12 of 130 asked "Syr Konrad watches cards changing zones" or "Turntimber Sower watches cards changing zones" beside
batches whose only zone moves were tokens being created: Pawn of Ulamog's Spawn beside Falkenrath Noble drains,
Tireless Tracker's Clue beside a scry, Young Pyromancer's Elementals beside Fiery Inscription. A token being created
emits `EventZoneMove`, and both rows watch zone moves, but each sees only a card put into a graveyard or leaving one.

1. **`GraveyardWatch.GraveyardMovesOnly`** declares that the zone moves a row sees are only cards put into a graveyard
   or leaving one. Its other watched kinds (a death, a mill, a discard, a cast) are read as before. Declared on Syr
   Konrad, the Grim (through `effects.GraveyardMovesOnly`), and on every row built on the "a land card is put into your
   graveyard from anywhere" predicate (`GitrogLandToGraveyard`): `Cmdr2B13OneOrMoreLandCardsToYourGraveyard` (Turntimber
   Sower), `S82MidB15LandCardToYourGraveyard` (Slogurk), The Gitrog Monster, Skola Grovedancer, Titania, Voice of Gaea,
   Crawling Sensation and Sand Scout. The replayed audit found Skola Grovedancer next in line once Syr Konrad was set
   aside.
2. **The batch side.** A footprint step's `EventZoneMove` is recorded as a card moving (`triggerAccess.nonTokenZoneMove`)
   unless it is a token's creation (`FootprintCreateToken`, `FootprintInvestigate`, and each option of
   `FootprintCreateOneOfTokens`). `graveyardMovesSetAside` reads past such a row when a zone move is the only kind it
   watches that the batch causes, and no item moves a card.
3. **The probe.** `TestGraveyardMovesOnlyRowsMatchOnlyTheirFilter` asks each declaring row about a creature card and a
   land card its controller owns. It must match neither on a token's entry, an entry from the hand or the stack, an
   exile from the library or the battlefield, a bounce or a tutor, and must match one of them milled. #8156's probe now
   reads only `NotFromBattlefield` rows, since Syr Konrad's row also watches deaths.

No snapshot, wire or closure-field change.

### Tests

- `effects/tests/to/trigger_independence_graveyard_moves_8403_test.go`: an instant under Young Pyromancer and
  Guttersnipe beside Syr Konrad, and beside Turntimber Sower, gives no prompt (on the base both asked), with one Elemental
  and 2 damage to the opponent. A mill beside Young Pyromancer under Syr Konrad still asks.

**Back-out.** Removing `graveyardMovesSetAside` from `reactorLocked` brings the prompts back.

## Amendment 2026-12-26 (fiftieth) — a token's own "when this token dies" leaves it inert as it enters (#8409) · Accepted · S75

**Context.** The rule above said that a token step is declared only for a template whose definition has no
triggered ability, because a token's own "when this enters" would react to its own entry. A token's own **"when
this token dies"** can't fire as it enters. Under that rule, though, every batch with a maker of such a token asked
"can't yet compare". Examples: Sedgemoor Witch's magecraft Pest beside Guttersnipe or Young Pyromancer, and Wrath of
God over Mitotic Slime and Blood Artist. Six catalog token templates carry only a self-dies row (`token:pest`,
`token:devil`, `token:fish`, `token:dragon-egg`, `token:smaug` and Mitotic Slime's Ooze), and 11 triggered rows make them.

**Decision.**
1. `tokenTemplateInert` allows triggered rows that fire only on their own object's death. That means
   `TriggeredAbility.Dies` (set by `effects.WhenThisDies` and `effects.WhenThisEntersOrDies`) on a row that watches
   `ltb` alone and is no state trigger, which excludes the "enters or dies" rows. Any other triggered row still makes
   the template not inert.
2. Those rows' event kinds join the item's `tokenWatches`, as a token's keyword triggers did in the #3013 amendment.
   The token enters partway through the batch, so the batch asks (`reactor`, "A token these triggers create
   watches…") when another item makes a permanent leave the battlefield.
3. Everything else is unchanged. An entry watcher (Soul Warden, Impact Tremors, Cathars' Crusade) still makes the
   token's entry ask, and statics, replacements and rules-bearing slots on the template still refuse it.

**Not covered.** No change to snapshots, the wire or closure fields. `Dies` was bot-only data until now. Its doc now
names this one engine read.

### Tests

- `effects/tests/to/trigger_independence_token_own_death_8409_test.go`:
  - The five templates checked by name each carry only a self-dies row.
  - Sedgemoor Witch beside Guttersnipe doesn't ask: one Pest, and the opponent loses 5. Beside Young Pyromancer it
    doesn't ask either: one Pest and one Elemental.
  - Wrath of God over Mitotic Slime and Blood Artist doesn't ask, and makes two Oozes.
  - Each of these asked "can't yet compare" on the base.
  - The Witch beside Guttersnipe and Soul Warden still asks, and so does the wipe under Cathars' Crusade.

**Back-out.** Restoring `len(d.Triggered) > 0` as a refusal in `tokenTemplateInert` brings the prompts back.

## Amendment 2026-12-26 (fifty-first) — Math is for Blockers' exile of an attacker, with a footprint (#8089) · Accepted · S75

The trig51 audit (#8089) found Math is for Blockers' "Whenever a nontoken creature attacks, exile it. Return it to the
battlefield under its owner's control tapped and attacking at the beginning of that player's next declare attackers
step" written as a closure, so 6 batches in one Planechase game (seed 5151204, T5–T10) asked "The game can't yet compare
Math is for Blockers (Plane)'s trigger with the others". The number follows the forty-ninth on `feat/trig65-4`, queued
on #6980.

1. **`FootprintExileEventAttacker`** ("exile_event_attacker"): the creature the item's triggering `EventAttack` names
   (`Trigger.Event.CardID`) is exiled, and once it is in exile one delayed trigger is created naming it (CR 603.7a). The
   exile is `FootprintExileTargets`' for that one card: it is read and written, the item reads its own event
   (`ownReads`), and the step emits `EventZoneMove`, `EventLTB` and `EventUnattach`. Creating the delayed trigger emits
   nothing and changes nothing else; the return is ordered on its own when it triggers, as #8089's
   `FootprintScheduleForEventCard` argued, so the order two were created in never shows. A card that is not on the
   battlefield as the batch is read also touches its owner's cards, since the exile takes a card from any zone. No
   attack event, or one naming no card, is refused. The step is in `footprintReveals` and `footprintDecides`' lists,
   as `FootprintExileTargets` is.
2. **The card.** The plane's attack row is now `Do(ExileAttackerReturnAtOwnersAttack{})`, with the same label and slot,
   so its catalog ref is unchanged. Its tail (`tail/gap8-g003-math-is-for-blockers-exiled`), delayed body
   (`gap8-g003-math-is-for-blockers/return`) and attack pick (`option-pick/gap8-g003-math-is-for-blockers-attacks`) keep
   their keys, which are on-disk identities, and are now registered by `effects`. What the row does is unchanged.
3. **The argument.** Math's exile beside another attack trigger that touches neither the attacker nor anything a
   departure can change (Moonrise Cleric's "you gain 1 life"): every order gives the same game. An attack trigger that
   writes the same creature (Operations Officer's counter on itself) ties on it and asks. Exiling a permanent with a
   static (Goldspan Dragon, whose Treasures lose its mana grant) is a rules change and asks, as any exile does.

Ten Wizards Mountain, Agyrem's end-step returns, the chaos rows and the other planes on #8089 stay open. No snapshot,
wire or closure-field change.

### Tests

- `effects/tests/ex/footprint_conformance_test.go`: `ExileAttackerReturnAtOwnersAttack` exiles the attacking source and
  schedules its return, within its declaration.
- `effects/tests/to/trigger_independence_math_8089_test.go`: Moonrise Cleric and a Bear attacking under Math give no
  prompt (on the base it asked), both are exiled and the controller gains 1. Operations Officer and Goldspan Dragon
  attacking still ask. `effects/tests/g/gap8_g003_cards_test.go` still returns the exiled creature attacking on its
  owner's next turn.

**Back-out.** Restoring the closure brings the prompts back.

## Amendment 2026-12-26 (fifty-second) — a counter on a chosen target, with a footprint (#8089) · Accepted · S75

#8089 lists Ten Wizards Mountain's "put a +1/+1 counter on up to one target creature" among the planar rows with no
footprint, and Strixhaven Rivalry's "whenever you cast a spell that shares a color with your college" row says the
same words. Both were closures, so a white spell cast under Strixhaven Rivalry by a Lorehold player with Balefire Liege
asked "The game can't yet compare Strixhaven Rivalry's trigger with the others" beside the Liege's "you gain 3 life".
The number follows the fiftieth, which `feat/trig66-1` and `feat/trig67-1` (both queued on #6980) each claim; the
fifty-first is left for whichever of them is renumbered.

1. **`FootprintCounterOnTargets`** ("counter_on_targets"): N counters of kind `Counter` on the first card among the
   item's targets still legal as it resolves (CR 608.2b). It is `FootprintCounterOnSource` for a chosen target: each
   card target is read (its legality, through the layers, is read already), each one still on the battlefield is
   written and recorded in `countersOn`, and the step emits `EventCounterPlaced`. A card that has left the battlefield
   gets nothing, as `AddCounter` does nothing for it. A step with no counter kind or no count is refused. The kind is in
   `footprintReveals`' and `footprintDecides`' lists, as `FootprintCounterOnSource` is.
2. **The step.** `effects.CounterOnChosenTarget{Kind, N}` declares it. Ten Wizards Mountain's planar-die row and
   Strixhaven Rivalry's cast row are now `Do(CounterOnChosenTarget{Kind: +1/+1, N: 1})`, with the same labels, slots
   and target clauses, so their catalog refs are unchanged. What the rows do is unchanged.
3. **The argument.** One counter on one creature, beside an item that touches neither that creature nor anything a
   counter on it can change (a gain, a draw, a counter on another creature): every order gives the same game. An item
   that writes or reads the same creature ties on it and asks. A target that bears rules (a static, such as Balefire
   Liege's pumps) is a rules change and asks, as any write to such a permanent does. A watcher of counters placed is a
   reactor and asks.

Ten Wizards Mountain's chaos roll still asks: its flying grant to the creatures you control has no footprint, and with
one it would tie with the counter on any creature of yours (the keyword-record write class #8089 names). No snapshot,
wire or closure-field change.

### Tests

- `effects/tests/ex/footprint_conformance_test.go`: `CounterOnChosenTarget` puts its counter on the target only, within
  its declaration.
- `effects/tests/to/trigger_independence_counter_target_8089_test.go`: a white spell under Strixhaven Rivalry
  (Lorehold) with Balefire Liege and a Bear gives no prompt with the Bear targeted (on the base it asked); the Bear gets
  its counter and the caster gains 3. With the Liege itself targeted it still asks. `effects/tests/s82m` and
  `effects/tests/p` still pass Strixhaven Rivalry's and Ten Wizards Mountain's own tests.

**Back-out.** Restoring the closures brings the prompts back.

## Amendment 2026-12-26 (fifty-third) — a counter on the creature that entered, with a footprint (#8439) · Accepted · S75

The trig69 audit (#8439) put catalog boards in `effects/tests/to` for three angles: death and leaves-the-battlefield
triggers in a wipe, entry batches with counters and tokens, and triggers controlled by different players. Raise the
Alarm under Good-Fortune Unicorn and Soul Warden asked "The game can't yet compare Good-Fortune Unicorn's trigger with
the others". Each Soldier gets its counter and you gain 2 in every order. The Great Henge's "put a +1/+1 counter on it
and draw a card" asked the same way beside Soul Warden: its draw had a footprint, but its counter was a closure.

1. **`FootprintCounterOnSubject`**: N counters of kind `Counter` on the permanent whose entering triggered the item, its
   `Trigger.Object` on an `EventETB`, if it is still that object on the battlefield (CR 400.7). It takes
   `FootprintKeywordOnSubject`'s object (#8128), refused the same way when there is no entry or no object snapshot, and
   `FootprintCounterOnSource`'s step. It reads and writes that object, so anything else that touches it ties. It puts
   the object in `countersOn` and emits `EventCounterPlaced`, so a counter watcher still reacts. The counters go through
   the replacements that scale them, as any counter does. It reveals nothing and decides nothing.
2. **`effects.CounterOnTheEntered{Kind, N}`** declares it, finding the object as `TheEnteredGainsUntilEOT` does. Good-
   Fortune Unicorn's row is now a `Do` of it, and The Great Henge's counter step is too, before its draw. Keleth,
   Sunmane Familiar's counter goes on an attacker, not an entering creature, so it keeps
   `B33PutCounterOnEnteredCreature` and no footprint.

No snapshot, wire or closure-field change. The rows keep their keys, and the Henge's `Do` keeps its two steps.

### Tests

- `effects/tests/to/trigger_independence_counter_on_entered_8439_test.go`: both rows declare the step. Raise the Alarm
  under Good-Fortune Unicorn and Soul Warden gives no prompt (on the base it asked), with one counter on each Soldier
  and +2 life. A creature cast under The Great Henge and Soul Warden gives no prompt, with one counter, one card and one
  life. Beside Simic Ascendancy, which watches counters, it still asks.

**Back-out.** Removing the `FootprintCounterOnSubject` case from `addFootprintStepLocked` brings the prompts back.

## Amendment 2026-12-26 (fifty-fourth) — Agyrem's end-step returns, with footprints (#8089) · Accepted · S75

#8089's Agyrem rows schedule one delayed return per dead creature (the twenty-third amendment's
`FootprintScheduleForEventCard`), so a wipe under the plane no longer asks. The returns themselves declared nothing, so
the end step asked again: seed 4501000 ordered 11 returns at T6 end, and a wipe of two white and three nonwhite
creatures asked "The game can't yet compare Agyrem's trigger with the others". The number follows the fifty-third on
`feat/trig69-2` (#8439), taken first in roll-up 113.

1. **`FootprintReturnFromGraveyard`** ("return_from_graveyard"): each card the item lists that is still in a graveyard
   returns to the battlefield under its owner's control (CR 603.7). The card is read and written, its owner's cards are
   touched (it leaves their graveyard), and its entry is read as a flicker's return is (`returningCardInertLocked`,
   #8039): a card that brings a triggered ability, a static, a replacement beyond its own "enters tapped" or "enters with
   counters", text left to the table or a legend-rule choice leaves the item undescribed, and the batch asks as before. A
   card listed twice (in `Cards` and as `Params.Object`) is one entry. The step emits `EventETB` and `EventZoneMove`,
   and `EventCounterPlaced` for a card that enters with counters. A card no longer in a graveyard, or a token, is
   skipped, as the body skips it; it is still read, so another item that moves it ties.
2. **The bodies.** `agyrem/return-to-the-battlefield` declares `FootprintReturnFromGraveyard` and `agyrem/return-to-hand`
   declares the existing `FootprintReturnToHandTargets` (#8216), both through `FootprintOfObject`, since each acts on the
   card object its trigger names (CR 400.7). The keys are unchanged; the two `BodyRef`s are exported so the conformance
   test can name them. What the bodies do is unchanged.
3. **The argument.** Each return moves one card of its own between its owner's graveyard and the battlefield or their
   hand. Two returns of different cards touch different objects; the entries are inert, so no watcher's trigger and no
   rule tells their order apart. A returning card with an enters trigger (Charming Prince) still asks, and so does a
   watcher on the board that reads entries or a graveyard, through the existing rules. The new kind isn't in
   `footprintReveals` or `footprintDecides`' lists, as `FootprintReturnExiled` isn't, so an optional item beside it
   still asks.

Ten Wizards Mountain's flying grant, the chaos rows and the other planes on #8089 stay open. No snapshot, wire or
closure-field change.

### Tests

- `effects/tests/ex/footprint_conformance_delayed_test.go`: both Agyrem bodies resolve on a graveyard card named as
  `Params.Object` within their declarations (new `listsGraveyardObject`).
- `effects/tests/to/trigger_independence_agyrem_endstep_8089_test.go`: after a wipe of two white and three nonwhite
  creatures under Agyrem, the end step's five returns give no prompt (on the base it asked), the white creatures are on
  the battlefield and the nonwhite cards in their owners' hands. A returning Charming Prince still asks.

**Back-out.** Dropping the two declarations brings the end-step prompts back.

## Amendment 2026-12-26 (fifty-fifth) — Valakut Exploration's linked impulse exile, with a footprint (#8460) · Accepted · S75

The trig71 audit (#8460) found Valakut Exploration's landfall "exile the top card of your library. You may play that card
for as long as it remains exiled" written as a closure, so 4 land drops in 2 arena games asked "The game can't yet
compare Valakut Exploration's trigger with the others". Three of them sat beside only Evolution Sage's proliferate and
Courser of Kruphix's life (seed 7172004, T5–T7). The number follows the fifty-second (#8089, roll-up 111).

1. **A third window for the twenty-sixth amendment's step.** `effects.ExileTopYouMayPlay` gains
   `ImpulseWhileExiledWithSource`: the controller exiles the top N cards of their own library, linked to the item's
   source (`ExileTopLinked`), and may play them for as long as they remain exiled. It declares the same
   `FootprintImpulseExile` as the other two windows: a beyond-draw touch of that library and an exile zone move.
2. **The argument.** The play permission names only the cards the step exiled, as before. The link is keyed by the
   source and the item's label (`B27ExiledWith`), and only a later row of the same card reads it (Valakut's end-step
   sweep, which triggers on its own event and is never in a landfall batch). Two of the same source's items in one batch
   only add cards to it. So the link is read by no step of the batch, and a land drop beside rows that touch neither the
   library nor exile gives the same game in every order. A mill, draw, scry, surveil or other impulse exile of the same
   library still ties on it and asks (Icetill Explorer), as does an exile watcher.
3. **The card.** The landfall row is now `Do(ExileTopYouMayPlay{N: 1, Window: ImpulseWhileExiledWithSource})`, with
   the same label and slot, so its catalog ref and the end-step sweep's linked read are unchanged. What the row does is
   unchanged.

Lotus Cobra's "add one mana of any color" landfall, seen beside it, has no footprint and keeps asking. No snapshot, wire
or closure-field change.

### Tests

- `effects/tests/ex/footprint_conformance_test.go`: the new window stays within its declaration.
- `effects/tests/to/trigger_independence_valakut_linked_impulse_8460_test.go`: a land drop under Valakut Exploration,
  Courser of Kruphix and Evolution Sage gives no prompt (on the base it asked), exiles one card and gains 1. Beside
  Icetill Explorer's mill it still asks. `effects/tests/u/valakut_exploration_test.go` and the restore test in
  `effects/tests/t/tail_leftovers_restore_test.go` still pass.

**Back-out.** Restoring the closure brings the prompts back.

## Amendment 2026-12-26 (fifty-sixth) — a "may" another player decides, described by its "yes" (#8298) · Accepted · S75

#8298's last row: Fecundity's "whenever a creature dies, that creature's controller may draw a card" declared no
footprint, because its "may" is decided by the dying creature's controller (`OptionalPrompt.Chooser`) and its draw
went to a `Params.Player` its Build stamped. A wipe over Fecundity beside Blood Artist asked "The game can't yet
compare Fecundity's trigger with the others". The number follows the fifty-fifth (`feat/trig71-1`, roll-up 114),
and the fifty-third and fifty-fourth (roll-up 113).

1. **The rule.** A "may" another player decides is read as #7821 reads a plain one: by its "yes", the most it can do.
   Its chooser is read off the triggering event and stamped on the item as it is built (`OptionalTrigger.Chooser`), so
   it is a constant of the item before the batch exists, as an X from its cast is. `effects.FootprintOfRow` no longer
   refuses a `Chooser`; a trade or a "may" asked before the stack is still refused. `triggerAccessLocked` reads the
   stamped chooser (`triggerAccess.chooser`, `optionalChooser`) and refuses a row with a `Chooser` whose item carries
   no stamp.
2. **`optionalOrderShows` is unchanged.** Any other item that reveals a card (a draw anywhere), and any other optional
   or deciding item beside one that reveals, still asks, whoever decides. Its one exception, two optional items that
   only draw the same number, now compares the choosers rather than the controllers, and needs each item's only drawer
   to be its chooser: two of one player's creatures dying under Fecundity are the same two decisions in either order.
   Two players' creatures dying give two choosers, and each draw is something the other may learn of first, so that
   batch still asks.
3. **Fecundity.** Its row is now `Do(TheLeaverControllerDraws{N: 1})` (#8089's step), with the same key, watch,
   `AppliesTo` and prompt. The Build is gone. An item restored from an older snapshot still carries `Params.Player`,
   which the check refuses (it keeps asking), and the step reads the stamped exit, which names the same player
   `LeftUnderControlOf` did. What the card does is unchanged.

No other catalog row changes: Fecundity is the only row with a `Chooser` whose effect is a `Do` of declared steps.

### Tests

- `effects/tests/to/trigger_independence_fecundity_8298_test.go`: Fecundity declares the leaver-controller draw; Wrath
  of God over Fecundity, Blood Artist and two of my Bears gives no prompt (on the base it asked), and I draw three
  and drain three. One Bear of an opponent's in the wipe still asks, and the opponent draws theirs.
- `effects/tests/to/trigger_independence_2884_test.go`: the "you may another player answers" case is no longer a
  refusal.

**Back-out.** Restoring the Build and the refusal brings the prompts back.

## Amendment 2026-12-26 (fifty-seventh) — a state trigger declares what it reads (#8153) · Accepted · S75

`triggerOrderBoardOpaqueLocked` gave up on the whole board for any state trigger (CR 603.8), so an opponent's Covetous
Dragon made every batch at the table ask "Covetous Dragon could change how these triggers resolve": 10 prompts in two
games of #8153's audit, beside Sai, Master Thopterist's Thopter and Vedalken Archmage's draw.

1. **`TriggeredAbility.StateWatch`** declares what a state trigger's condition reads. The one shape is
   `StateWatch{ControlsNo: q, Other}`: "when you control no <permanents matching q>" (Covetous Dragon's artifacts,
   Barbarian Outcast's Swamps, the serpents' Islands, Emperor Crocodile's other creatures). Only
   `effects.WhenYouControlNo` and `WhenYouControlNoOther` set it, beside the condition they file, so it says what the
   condition reads and no more. Plain data, never on a snapshot, no func: the closure ratchet gains nothing.
2. **The board check.** A state trigger on the battlefield that declares a watch, and whose state doesn't hold now, no
   longer makes the board opaque. A state that holds now has triggered or is latched, and what the batch does to that
   item is not read, so it still does. Every other state trigger still does.
3. **The items.** Such a state becomes true only when one of that player's permanents leaves the battlefield, changes
   controller or changes characteristics. So the batch asks, with the same sentence, when any item changes the rules
   (or pumps an object that bears them), writes an object that player owns or controls or one the check can't find,
   emits a leave-the-battlefield, a sacrifice or a control change. A permanent entering, a draw, a life total or
   another player's permanent can't make it true, and is read past.

### Tests

- `effects/tests/to/trigger_independence_state_watch_8153_test.go`: Covetous Dragon declares its watch; an opponent's
  Dragon beside their artifact no longer makes Sai's Thopter and Vedalken Archmage's draw ask (on the base it did). A
  Dragon whose controller has no artifacts still asks.

**Back-out.** Dropping the watch from the two constructors brings the prompts back.

## Amendment 2026-12-26 (fifty-eighth) — a described draw watcher's triggers read as items of the batch (#8152) · Accepted · S75

Decision 3 of the #3013 amendment, and #7984's, kept every "whenever a player draws a card" watcher asking. Spiteful
Visions asked its controller to order its own damage and extra draw on every draw step: 27 prompts in two games of
#8152's audit. Its damage row was also a closure.

1. **Spiteful Visions.** Its damage row is now `Do(DamageThePlayerWhoDrew{N: 1})` (#7824's step), with the same key,
   watch and purpose. What it does is unchanged.
2. **The rule.** `inducedDrawItemsLocked` reads a draw watcher on the battlefield as more items of the batch when its
   row watches only `EventDrawCard`, has no "you may", no target clause, no mode, no Build and no intervening "if",
   and the item it would build for each player the batch makes draw declares a footprint that draws nothing. It
   triggers once per card drawn, and its items go on the stack above the batch items still waiting, so they are held
   to the batch's own test: they must commute with every item, their life loss counts toward who could leave the game
   (CR 104.3b, 704.5a), and what they emit is held to the rest of the reactor rule. The reactor rule then sets that row
   aside. A batch that emits a draw without naming the drawer, a row that can't be read, or one whose item draws,
   keeps the prompt.
3. **What changes beyond Spiteful Visions.** Every described draw watcher is read the same way: Chasm Skulker's
   counter on itself, Underworld Dreams' and Scrawling Crawler's 1 to the drawer, Sheoldred's loss. Their prompts go
   where the order can't show. The tests that kept a prompt with one of them now use an undescribed watcher (Sphinx's
   Tutelage's targeted mill, Kederekt Parasite's closure), and Underworld Dreams' case asks at 2 life.

### Tests

- `effects/tests/to/trigger_independence_draw_watcher_8152_test.go`: Spiteful Visions' damage row declares its step; on
  an opponent's draw step and its controller's own, the drawer draws two and takes two with no prompt (on the base
  it asked). A drawer at 2 life and a Kederekt Parasite beside it still ask.
- `trigger_independence_draws_test.go`: a draw and a drain beside Chasm Skulker no longer ask (on the base they did).
  `trigger_independence_opponent_draw_8206_test.go`: an opponent's Underworld Dreams no longer asks, and I take its 1;
  at 2 life it still asks.

**Back-out.** Returning nil from `inducedDrawItemsLocked` brings the prompts back.

## Amendment 2026-12-28 (hundred and thirty-second) — a "When this dies" row of a permanent the batch writes, read as an item of the batch (#9121) · Accepted · S75

The hundred and twenty-seventh amendment described blitz's end-step sacrifice, but a blitz batch still asked: the
blitzed creature's own granted "When this creature dies, draw a card" (CR 702.152a) watches that sacrifice, and the
reactor rule saw a row watching a permanent the batch writes leave the battlefield. Beside God-Pharaoh's Statue the
order can't show: the death sets off the draw, which goes on the stack above the items still waiting, and a draw that
commutes with each of them gives the same game wherever it lands.

### Decision

`inducedOwnDeathItemsLocked` (`game/induced_own_death_9121.go`) reads such a row the way the fifty-eighth amendment
reads a draw watcher (#8152) and #8553 reads a gain watcher: its item, built as the harvester would build it from a
death event, is one more item of the batch and is held to the same test as every other. It is read once, since its
object dies at most once (CR 400.7), and before the draw and gain watchers, so that what it does feeds theirs. The row
is then set aside by the reactor rule. A row qualifies only when:

1. it fires only on its own death (`tokenRowOnlyOwnDeath`), with no "you may", target, mode, `Build` or intervening
   "if", and declares a plain footprint;
2. its permanent is one an item of the batch writes. A permanent no item touches stays `ownDeathSetAsideLocked`'s
   question (#8572), with the answer it had;
3. no item of the batch emits an entry or a control change, or returns a card: a permanent that comes back is a new
   object with the row again, and a controller who changes before the death changes whose item it is (CR 603.3a);
4. its own item emits no departure, entry or control change.

Anything else keeps the reactor rule's prompt. To be readable, blitz's shared grant (`effects/blitz.go`) now declares
its draw as `Do(DrawCards{N: 1})` instead of a closure; what it does is unchanged. So a blitzed creature's two dies
triggers, its own and the draw (Riveteers Requisitioner's Treasure), are now both described and commute: they no longer
ask either.

No snapshot, wire or closure-field change.

### What still asks, on purpose

- A watcher of the death itself (Zulaport Cutthroat, Blood Artist): the reactor rule, as before.
- An item that reads the hand the draw adds to, such as an intervening "if you have no cards in hand": the
  `condition` reason for an "if" checked again as it resolves.

### Tests

- `effects/tests/to/trigger_order_blitz_own_death_9121_test.go`: a blitzed Bear's end step beside God-Pharaoh's Statue
  doesn't ask and ends with the same game in both orders (always-ask, answered each way), with the drain and the draw
  both made; beside Zulaport Cutthroat, and beside a described hellbent "if" with an empty hand, it still asks, for
  those reasons.
- `effects/tests/av/blitz_cards_test.go`: the blitzed Requisitioner's Treasure and draw settle without a prompt.

**Back-out.** Dropping the `inducedOwnDeathItemsLocked` call in `triggerOrderConflictLocked` brings the prompt back.

## Amendment 2026-12-26 (fifty-ninth) — ward {N} described by its declared tax (#8342) · Accepted · S75

Ward (`effects.Ward`, `WardGranted`) declared no footprint, so any other trigger of the warded player's on the same
targeting asked: Rimeshield Frost Giant beside Shapers' Sanctuary, in #8342's audit.

1. **The access.** A row with no footprint whose declared `ManaTax` (#7755) is ward's, a fixed generic `{N}` with
   `Counters` and no draw, is described by `wardTaxAccessLocked` (`FootprintWardTax`, "ward_tax"). The tax is plain data
   that `TestDeclaredManaTaxesDoOnlyWhatTheyDeclare` already holds to doing only that, paid and declined. The item
   writes the spell or ability its triggering event names (for a spell, its card's instance ID), spends the mana of
   the player who controls it (`triggerAccess.manaOf`), emits the mana payment events and, on a decline, a counter and
   a zone move, which can put a card into a graveyard. A payer with a mana ability that costs more than a tap, a payer
   who has left the game, or a targeting item no longer on the stack keeps it undescribed.
2. **`TriggerOrderReasonMana`** ("mana", a metric label too). Two items that spend one player's mana, or one that
   spends it beside one that puts a permanent onto the battlefield under that player, untaps their lands or writes an
   object they own or control, ask: "These triggers both ask <player> to pay mana", or "One of these triggers asks
   <player> to pay mana, and another changes what they can pay with". Two wards on one spell beside a gain ask. A batch
   of wards and taxes alone is still #7755's tax batch.
3. **What it decides.** The payer chooses as the ward resolves, so `FootprintWardTax` is not in `footprintDecides`' list:
   a described "you may draw" beside a ward still asks (#7821). It reveals nothing, so it is in `footprintReveals`'
   list. A gain, a token or a counter beside a ward doesn't ask. Shapers' Sanctuary, #8342's own board, still asks
   too: its row is described (a `Do` of `DrawCards`), and its "may" beside the ward is that #7821 case. (The sixty-third
   amendment gives that prompt its own sentence.)

### Tests

- `effects/tests/to/trigger_independence_ward_8342_test.go` with probes in `effectstest/trigger_independence_ward_8342.go`:
  Lightning Bolt at Rimeshield Frost Giant beside a "you gain 1 life" on the same targeting gives no prompt (on the
  base it asked). A second ward, from a "creatures you control have ward {1}" probe, beside the gain asks, and so
  does Shapers' Sanctuary beside the ward.
- `game/trigger_order_why_test.go`: the mana reason's two sentences.

**Back-out.** Returning false from `wardTaxAccessLocked` brings the prompts back.

## Amendment 2026-12-26 (sixtieth) — a row that watches only its own counters, and a typed entry beside a set read (#8475, #8477) · Accepted · S75

The trig74 audit played 16 curated four-seat games (seeds 7474000–007 and 7474100–107) and found 143 order prompts.
Two families asked where no order could show.

**A suspended card watched everything (#8477).** `declaredZoneRowWatches` read any exiled card with `SuspendGranted`
or an active `ExileCountdown` as watching every event kind, and Watcher of Hours' "whenever a time counter is removed
from it, surveil 1" declared nothing narrower than `EventCounterPlaced`. A suspended Watcher of Hours therefore made
every batch of +1/+1 counters on the battlefield ask "Watcher of Hours watches counters being put on permanents"
(14 prompts).

1. **`TriggeredAbility.CounterWatch{OnSelf}`**: the row's `AppliesTo` matches only a counter event whose `Target` is
   its own object. Suspend's last-counter row (CR 702.62a), an exile countdown's last-counter row and
   `effects.WheneverACounterIsRemovedFromThis` set it.
2. For an `EventCounterPlaced` batch whose footprints say where every counter goes (`batchCounters` known), with none
   on the exiled card, `declaredZoneRowWatches` reads the card's rows instead of the marker shortcut, and a row that
   declares `OnSelf` is set aside. The upkeep rows of suspend and a countdown watch `EventBeginUpkeep`, which no item
   causes. Any other event kind keeps the shortcut. On the battlefield, `countersOnSelfSetAside` reads `OnSelf` as it
   reads `FiresCountersOnSelf` (#8208).

**Any entry joined a set read (#8475).** Avenger of Zendikar's two rows were closures. They are now a `Do` of
`CreateTokensForEach` ("a 0/1 Plant for each land you control") and `CounterOnEachOfTypeYouControl{Plant}`. The
#8298 rule then asked beside any item that puts a permanent onto the battlefield under the reader's controller, so a
Clue from Tireless Tracker still asked. `entryJoinsReadSetLocked` now asks only when an entry could join the set:
a creature with one of `subtypeReads`, any creature for `creatureSetReads`, a land for `landSetReads`. An unrecorded
entry, an untyped one and every token under a type-changing static (`boardChangesTypesLocked`) still count as
anything.

No snapshot, wire or closure-field change. The rows keep their keys.

### Tests

- `effects/tests/to/trigger_independence_suspended_counters_8477_test.go`: Nesting Dovehawk's counter beside Impact
  Tremors, with Watcher of Hours suspended or a card given suspend, gives no prompt (on the base it asked). The time
  counters are untouched. Beside Cordial Vampire's counters, which don't name their objects, it still asks.
  `TestCounterWatchRowsMatchOnlyTheirOwnObject` probes every `OnSelf` row, catalog and engine, with counter events on
  another object.
- `effects/tests/to/trigger_independence_avenger_8475_test.go`: both rows declare their steps. Avenger's landfall
  beside Tireless Tracker gives no prompt (on the base it asked), and Khalni Garden's Plant beside it still asks. Avenger
  entering under Guardian Project no longer names Avenger, but it still asks, because Guardian Project's "nontoken"
  filter is not declared.

**Back-out.** Dropping the `OnSelf` branch in `declaredZoneRowWatches`, and the `entryJoinsReadSetLocked` test in
`accessesConflictLocked`, brings the prompts back.

## Amendment 2026-12-26 (sixty-first) — adding mana in a trigger that uses the stack, with a footprint (#8463) · Accepted · S75

The trig71 audit (#8463) found Lotus Cobra's "Landfall — whenever a land you control enters, add one mana of any color"
asking beside other landfall rows in 6 prompts in 3 games (seeds 7171000 and 7172002, T4 and T5): "The game can't yet
compare Lotus Cobra's trigger with the others". Beside Courser of Kruphix's 1 life, every order gives the same mana and
the same life. The trigger uses the stack because it isn't a mana ability (CR 605.1b). Its mana stays in its controller's
pool until the step ends (CR 106.4), and every item of a batch resolves within that step. The number follows the
sixtieth (#8475, #8477, roll-up 115).

1. **`FootprintAddMana`** ("add_mana"): N mana is added to the item's controller's pool. The step writes only that
   player's pool (`triggerAccess.manaPools`), which no described step reads or spends: a "you may pay" or a tax is
   undescribed or the tax rule's (#7755). Each mana emits `EventManaAdded`, so a "whenever mana is added" watcher is the
   reactor rule's. `ManaPick` marks mana whose colour is picked as the item resolves ("any color"). Fixed-colour mana is
   no choice.
2. **The pick.** A colour picked after its controller has seen a hidden card can follow that card. So an item whose
   `manaPick` is set ties with one that touches that player's library, hand or graveyard, draws for them, or has a
   step in `footprintReveals`. Such a pair asks "can't yet compare", naming the mana's source. `footprintDecides` counts a
   picked step, so an optional item beside it asks as before. Lotus Cobra beside Tatyova's draw still asks.
3. **Replacements.** The step describes the mana as printed. While a replacement on the board would apply to mana an
   effect of the item's source adds to that pool (CR 106.12b, `replaceProducedManaLocked` with `fromTap` false), the step
   is refused and the item is undescribed. Mana Reflection, Damping Sphere and Reality Twist apply only to tapping for
   mana and don't refuse it.
4. **The primitive.** `effects.AddMana` declares the step for its plain form only: the item's controller, a `Produced`
   string of one-colour or pick slots, no count form, no "N mana of any one color", no "different colors", no spend
   restriction and no rider. Rider mana is a spend trigger the step doesn't describe. 38 catalog triggered rows (35 cards) declare
   it, Lotus Cobra's among them, with no change to their labels or slots, so their catalog refs are unchanged.

**Not covered.** A count-form or rider row (`AddMana.Amount`, `KeepManaUntilEndOfTurn`) keeps asking. No snapshot, wire or
closure-field change.

### Tests

- `effects/tests/ex/footprint_conformance_test.go`: `AddMana` with a pick and with fixed colours each add only to their
  controller's pool, within their declarations. The probe now compares each player's pool total and answers a mana pick.
- `effects/tests/to/trigger_independence_lotus_cobra_mana_8463_test.go`: Lotus Cobra's row declares one picked `add_mana`
  step. Beside Courser of Kruphix, and beside Courser and Rampaging Baloths, a land drop gives no prompt (on the base
  both asked), with the mana in the pool afterwards. Beside Tatyova's draw it still asks.

**Back-out.** Dropping `AddMana`'s declaration brings the prompts back.

## Amendment 2026-12-26 (sixty-second) — four closures and the monarch's draw, with footprints (#8461) · Accepted · S75

The data108 arena round (#8461) found five hand-written closures that asked for an order every turn beside items that
touch none of what they touch: 25 of its 175 `trigger_order` prompts. This amendment describes four of them, and the
monarch's end-step draw, which sat undescribed beside two of them. The number follows the sixty-first (#8463).

1. **Drana, Liberator of Malakir** ("a +1/+1 counter on each attacking creature you control"): `FootprintStep.Attacking`
   narrows the forty-first amendment's `FootprintCounterOnEachCreature` to the attacking creatures the controller
   controls. Each is read and written, as before. A permanent put onto the battlefield isn't attacking (CR 506.3), so
   the step doesn't read the set of creatures as one an entry can grow (`creatureSetReads` stays unset). A creature that
   leaves the battlefield is an object tie. Primitive: `effects.CounterOnEachAttackingCreatureYouControl`.
2. **Murmuration** ("for each spell you've cast this turn, create a 1/2 Storm Crow"): a `FootprintCreateToken` step with
   `AmountFromCastCount`. The count is the controller's cast tally as the item resolves. No described step casts a spell,
   so no other item of the batch can change it. Primitive: `effects.CreateTokensForEachSpellYouCastThisTurn`.
3. **Arvinox, the Mind Flail** ("exile the bottom card of each opponent's library face down; you may cast permanent
   spells from among them"): **`FootprintExileBottomEachOpponent`** ("exile_bottom_each_opponent"). Each opponent still in
   the game has their library touched beyond a draw, as `FootprintImpulseExile` touches its controller's, and the step
   emits `EventZoneMove`. It isn't in `footprintReveals`' list, so an optional item beside it asks. Primitive:
   `effects.ExileBottomOfEachOpponentsLibraryFaceDown`, with the closure's permission.
4. **Vengeful Ancestor** ("a goaded creature attacks: it deals 1 damage to its controller"):
   **`FootprintEventAttackerDamagesController`** ("event_attacker_damages_controller"). The attacker the item's
   `EventAttack` names is the damage source, read as `FootprintDamageController` reads the item's source
   (`footprintDamageSourceLocked`: a lifelink, infect or wither question refuses it). Its controller's life goes down.
   The step is read only while the attacker is on the battlefield and its controller is in the game. Primitive:
   `effects.AttackerDamagesItsController`.
5. **The monarch's draw** (CR 725.2, body `monarch/draw`): `BodyRef.FootprintOfController` declares a delayed body that
   acts on the player in `Params.Player`. The check reads it only while `Params` is exactly the item's controller, and
   the monarch's trigger is always created that way. The body declares one `FootprintDraw`. `MonarchDrawBody` is
   exported for the conformance test.

Each card row keeps its label and slot, so its catalog ref is unchanged.

**Not covered.** Chitterspitter's "you may sacrifice a token; if you do, an acorn counter" is a "you may" decided as it
resolves. Beside Scrawling Crawler's "each player draws a card" its controller decides after seeing the card, which
#7821's rule (`optionalOrderShows`) counts as an order that shows. So it keeps asking, footprint or not. Vengeful
Ancestor's batches in data108 also held Curse of Opulence's "create a Gold token; the attacking opponent does the same"
(a closure in `effects.CurseYouAndEachAttackingOpponent`), and Martial Impetus's pump of the other attackers. The first
is still undescribed, and the second ties on any goaded attacker it pumps, so those batches still ask, now naming the
Curse. Drana's data108 batches held Bloodforged Battle-Axe's token copy of itself, also a closure, so they still ask,
naming the Axe. No snapshot, wire or closure-field change.

### Tests

- `effects/tests/ex/footprint_conformance_test.go`: the four primitives each resolve within their declarations.
  `footprint_conformance_delayed_test.go`: `monarch/draw` resolves within its declaration (new `listsController`).
- `effects/tests/to/trigger_independence_closures_8461_test.go`: each of the four rows declares its step. At the end
  step, Murmuration (2 spells cast) beside the monarch's draw gives no prompt, two Storm Crows and the card. So does
  Arvinox beside Brightcap Badger and the monarch's draw, with one card exiled face down per opponent and the Saproling.
  Drana and a 2/2 attacking beside Ohran Frostfang give no prompt at first-strike damage, with a counter on each and
  Ohran's card. Vengeful Ancestor beside Curse of Opulence still asks, naming only the Curse. On the base, each of these
  named the converted row.

**Back-out.** Restoring the closures, and dropping `monarch/draw`'s declaration, brings the prompts back.

## Amendment 2026-12-26 (sixty-third) — a sentence for a "you may" the order can inform (#8342) · Accepted · S75

#7821's `optionalOrderShows` asks when a described "you may" sits beside an item that reveals something, or that
decides as it resolves while the "may" reveals. It reported that prompt as `undescribed`, so Shapers' Sanctuary
beside Rimeshield Frost Giant's ward said "The game can't yet compare Shapers' Sanctuary's trigger with the others",
about a row the check had described. The decision is unchanged; only its reason and sentence are.

1. **`TriggerOrderReasonDecision`** ("decision", a metric label too) is the reason `optionalOrderShows` gives. It names
   the optional item's card and its chooser: "*Shapers' Sanctuary's* "you may" is decided as it resolves, and another of
   these triggers could change what you (or the chooser's name) know(s) by then." With no card, "One of these
   triggers' "you may" …"; with no chooser, "its player".
2. **Why the order can show there.** Ward first, the warded player knows whether the Bolt was paid for when choosing
   to draw; Sanctuary first, the Bolt's controller has seen the draw taken or declined when choosing to pay.

### Tests

- `effects/tests/to/trigger_independence_ward_8342_test.go`: Shapers' Sanctuary beside the ward asks with the new
  sentence. Two more probes, "you draw a card" and "create a Food token" on the same targeting, beside the ward give no
  prompt, which with the gain covers the done-when's three examples.
- `game/trigger_order_why_test.go`: the decision reason's two sentences.

**Back-out.** Returning `TriggerOrderReasonUndescribed` from `optionalOrderShows`' branch brings the old sentence back.

## Amendment 2026-12-26 (sixty-fourth) — offspring's token copy and suspend's upkeep tick, with footprints (#8488) · Accepted · S75

The trig74 audit (#8488) found two keyword triggers the engine derives, with no catalog row and no footprint: the
offspring Zinnia, Valley's Voice gives a creature spell ("create a token that's a copy of it, except it's 1/1", CR
702.175a) and suspend's "at the beginning of your upkeep, … remove a time counter from it" (CR 702.62a). 14 prompts in
16 games asked "The game can't yet compare X's trigger". The number follows the sixty-third (trig77-1,
#8342), after trig72-1's sixty-first and sixty-second (roll-up 116).

1. **`FootprintCreateTokenCopyOfSource`** (`create_token_copy_of_source`), declared for granted offspring's keyed body
   `offspring/granted-token` in `keyedBodyFootprints`. The copy is read off the source's copiable values as the body
   reads them (`TokenCopySourceForEffect`), and the source is read. The check reads the copy's definition as a token
   template's (#3013, #8409), with two allowances:
   - A "When this enters" row of the copy (`TriggeredAbility.Enters`) fires on the token's own entry and goes on the
     stack above the rest of the batch, so it always resolves right after the item that made the token. Its steps are
     folded into that item's footprint, when each is one about its controller alone (a token, a Clue, a draw, life
     gain, scry, surveil, mill, energy or a player counter: `foldableTokenEntryStep`). A step that reads its source,
     its targets, its event or its own amount means something else on the maker's item, and is refused.
   - Any other row that triggers from the battlefield is read as a token keyword trigger is: by the events it watches,
     and a batch that causes one of them keeps asking.
   A static, a replacement other than its own entry's, a state trigger, a granted or removed copiable ability, a
   transforming or face-down source, or text the engine leaves to the table keeps the batch asking. So Blade Splicer's
   and Thopter Engineer's copies, which bring a keyword grant, still ask: reading a static that enters mid-batch is the
   keyword-record write class #8089 names.
2. **`FootprintRemoveTimeCounterFromSource`** (`remove_time_counter_from_source`), declared for `suspend/tick`. The card
   is read and its counters written; a card in exile bears no rules. It is refused unless the card is suspended with two
   or more time counters: taking the last one triggers the free cast, which the batch would have to answer for.
   The sixtieth amendment already sets aside a card's own-counter rows for a batch that touches none of its counters.
   For the tick's own card, suspend's "when the last time counter is removed" row (`SuspendLastCounterTrigger`) is
   set aside when every counter step in the batch says what it touches and the card holds two or more time counters
   (`suspendLastCounterSetAside`): one upkeep ticks a card once. Watcher of Hours' "whenever a time counter is removed from this card, surveil 1" is a reactor
   and keeps its batches asking: its surveil resolves between the tick and the rest.
3. **Two rows marked `Enters`.** Granted offspring's own trigger (`AppliesTo: Self`) and Jacked Rabbit's ravenous draw
   (Self, and a cast X a token never has) fire only on their own entry, the promise `ownEntrySetAside` reads and
   `TestEntersRowsMatchOnlyTheirOwnEntry` probes. What either does is unchanged.

The printed `effects.OffspringToken` row is still a closure and keeps asking. No snapshot, wire or closure-field change;
the bodies' on-disk names are unchanged.

### Tests

- `effects/tests/ex/footprint_conformance_keyed_8488_test.go`: each body's real item stays within its declaration.
- `effects/tests/to/trigger_independence_offspring_8488_test.go`: Hanged Executioner cast with granted offspring gives
  no prompt (on the base it asked) and makes two Spirits; Jacked Rabbit for X = 5 beside its ravenous draw gives none and
  draws one. Blade Splicer's copy, which brings a static, still asks.
- `effects/tests/to/trigger_independence_suspend_tick_8488_test.go`: a suspended Mox Tantalite with three counters
  beside Phyrexian Arena gives no prompt (it asked) and ends with two; another player's suspended card doesn't react;
  the tick of the last counter still asks.

**Back-out.** Removing the two `keyedBodyFootprints` entries brings the prompts back.

## Amendment 2026-12-26 (sixty-fifth) — "nontoken" and "power N or greater" entry filters (#8494) · Accepted · S75

The trig74 audit (#8494) found Guardian Project's "whenever a nontoken creature you control enters" and Garruk's
Uprising's "whenever a creature with power 4 or greater you control enters" in closures the check couldn't read, so a
batch that made a 0/1 Plant or a 3/3 Golem asked "X watches permanents entering the battlefield" (seeds 7474101 t16,
7474103 t7 and t13). The number follows the sixty-fourth (trig76-1, #8488), after trig72-1's sixty-first and sixty-second (roll-up
116) and trig77-1's sixty-third.

1. **Two more filters on `EntryWatch`.** `Nontoken`: only a nontoken permanent entering. A token is a token wherever it
   is (CR 111.1), so a token step's entry never matches it. `MinPower`: only a creature whose power is at least N as it
   enters. A token step now records its template's printed power (`FootprintStep.TokenPower`) and whether that number
   is real (`TokenPowerKnown`: a typed creature template, numeric P/T, no counters of its own; an X/X or `*` is not).
   Entries from a returned card stay untyped: they might be anything.
2. **What can change the power.** The printed power is not read when the board has a static that changes power or
   toughness, copies or removes abilities (`layerStaticsLocked().pt`), or a permanent with an undeclared replacement or
   one that makes a permanent enter with counters (`boardChangesEntryPowerLocked`). It is blunt: an anthem over another
   player's creatures still counts.
3. **The cards.** Guardian Project's row adds `WithEntryNontoken`. Garruk's Uprising's "another creature" row declares
   `WithEntryCreature(…, true)` and `WithEntryMinPower(…, 4)`, and its own "when it enters, if …" row declares `Enters`.
   What each row does is unchanged.

### Tests

- `game/trigger_independence_entry_nontoken_power_8494_test.go`: the filters and `templatePowerKnown`.
- `effects/tests/to/trigger_independence_entry_nontoken_power_8494_test.go`: Beskir Shieldmate's 1/1 Warrior beside
  Blood Artist's drain gives no prompt under either card (on the base it asked), and still asks beside Glorious Anthem.
- `TestEntryWatchRowsMatchOnlyTheirFilter` probes every `Nontoken` row with a token creature and every `MinPower` row
  with creatures of power N-1 and N.

**Back-out.** Dropping the two fields brings the prompts back.

## Amendment 2026-12-26 (sixty-sixth) — a static that only waives its own source's defender (#8493) · Accepted · S75

The trig74 audit (#8493) found 15 prompts saying "Thoughtbound Phantasm's trigger changes the rules the other triggers
resolve under": its +1/+1 counter beside Mirko, Obsessive Theorist's. `objectInertLocked` counted any static as
rules-bearing, and Phantasm's only static is "as long as it has three or more +1/+1 counters, it can attack as though it
didn't have defender".

1. **`StaticAbility.OwnAttackPermission`.** It declares a static that adds only a `DefenderWaiver`, and only to its own
   source. Attack legality is read only as attackers are declared (CR 508.1c), never by a spell or ability resolving,
   so an object whose statics are all of this kind is read as inert, and a counter on it is not a rules write.
2. **Where it is set.** `effects.AvB18CanAttackAsThoughNoDefenderWhile` (Phantasm and about twenty others) and
   `OldB396MonstrousMayAttackDespiteDefender` (Colossus of Akros). High Alert reuses the first helper with its own
   "creatures you control" AppliesTo, so it clears the flag.

### Tests

- `effects/tests/to/trigger_independence_own_attack_permission_8493_test.go`: Phantasm's counter beside Mirko's gives
  no prompt (on the base it asked with the issue's reason). Given an anthem whose condition reads its counters, it
  still asks. A probe holds every declaration to "applies to no other creature, and changes nothing but defender
  waivers". It caught High Alert.

**Back-out.** Dropping the field brings the prompts back.

## Amendment 2026-12-26 (sixty-seventh) — an "enters or attacks" row's own entry (#8498) · Accepted · S75

The trig72 audit (#8498) found that Omo, Queen of Vesuva's "whenever Omo enters or attacks" read as a reaction to
Brightcap Badger's Saproling (seed 10810300). `ownEntrySetAside` read only `Enters`, which also tells the bot that a row
is used up once its object is on the battlefield, and so can't go on a row that also watches attacks.

1. **`TriggeredAbility.OwnEntry`.** It declares a row that watches EventETB beside other kinds and whose entry
   condition matches only its own object. `ownEntrySetAside` accepts it as it does `Enters`: the row is set aside only
   when every kind it watches that the batch causes is EventETB. The bot never reads it.
2. **Where it is set.** `effects.WhenThisEntersOrAttacks`, `WhenThisEntersOrDies` and `WhenThisEntersOrLeaves`.

### Tests

- `effects/tests/to/trigger_independence_enters_or_attacks_8498_test.go`: Beskir Shieldmate's Warrior beside Blood
  Artist and Omo gives no prompt (on the base it asked), and still asks beside Soul Warden.
- `TestEntersRowsMatchOnlyTheirOwnEntry` probes every `OwnEntry` row's entry condition against other objects entering.

**Back-out.** Dropping the field brings the prompts back.

## Amendment 2026-12-26 (sixty-eighth) — proliferate, with a footprint (#8464) · Accepted · S75

The trig71 audit (#8464) found Evolution Sage's "Landfall — proliferate" asking beside other landfall rows (seed
7172004 T5–T7): "The game can't yet compare Evolution Sage's trigger with the others". To proliferate is to choose any
number of permanents and players that have a counter, and give each another counter of each kind already there
(CR 701.34a). So the step reads every counter on the board and on every player as it resolves, and writes the ones
chosen. The number follows roll-up 117's sixty-seventh (#8498). No other remote branch used sixty-eighth.

1. **`FootprintProliferate`** ("proliferate"): the item's controller proliferates once. Every permanent with a counter
   now is read and written, and its counters are recorded (`countersOn`), so a "whenever counters are put on this"
   row is read as for any counter step. The step emits `EventCounterPlaced`, `EventPlayerCounterPlaced` and
   `EventProliferate`, so a counter watcher or a "whenever you proliferate" row is the reactor rule's.
2. **The set.** `triggerAccess.counterSetReads` marks the read of the whole set. An item ties with it, as a reactor
   naming the proliferating card, if it can change what may be chosen (`counterSetSeesLocked`): it puts a counter on a
   permanent or a player (energy and player counters included), puts a permanent onto or off the battlefield, writes a
   permanent, or changes the rules. A player who could leave the game takes their permanents and counters with them, so
   the elimination rule counts the set read as it counts a board condition. A gain, a draw, a mill, a scry or an exile
   from a library touches none of these.
3. **The pick.** The choice is made as the item resolves. As with the sixty-first's mana colour, a choice made after its
   controller has seen a hidden card can follow that card. So the step also ties with an item that touches that
   player's library, hand or graveyard, draws for them, or has a step in `footprintReveals`. `footprintDecides` counts
   it, so an optional item beside it asks as before.
4. **Refusals.** The step is refused, and the item is undescribed, while a counter it could add has a rule of its own: a
   poison counter on a player still in the game (CR 704.5c), a -1/-1 counter or another that lowers toughness on a
   permanent (CR 704.5f, CR 704.5q), a lore counter (CR 714.2b), or charge counters on a Spacecraft (its station).
5. **The primitive.** `effects.Proliferate` declares the step for its plain form only: no explicit choice, no other
   proliferating player and no `ThenTail`. Evolution Sage's row declares it, with no change to its label or slot, so its
   catalog ref is unchanged.

**Not covered.** Evolution Sage beside Valakut Exploration and Courser of Kruphix, the batch #8464 names, still asks:
Valakut's exile shows the Sage's controller a card before they choose (rule 3). Whether a proliferate choice should be
exempt from the pick rule is an owner question on #8464. "Proliferate twice" and a proliferate with a tail (Tezzeret's
Gambit's draw) keep asking. No snapshot, wire or closure-field change.

### Tests

- `effects/tests/ex/footprint_conformance_test.go`: `Proliferate` over a creature with a +1/+1 counter and a player with
  an experience counter, every candidate chosen, stays within its declaration. The probe answers a proliferate prompt.
- `effects/tests/to/trigger_independence_proliferate_8464_test.go`: Evolution Sage's row declares one proliferate step.
  Beside Courser of Kruphix, and beside Lotus Cobra, a land drop gives no prompt (on the base both asked), and the
  proliferate still adds its counter. Beside Sazh's Chocobo's +1/+1 counter, Nissa, Worldsoul Speaker's energy,
  Earthbender Ascension's quest counter and Valakut Exploration's exile it still asks, as a described item. With a
  poison counter on a player it asks as undescribed.

**Back-out.** Dropping `Proliferate`'s declaration brings the prompts back.

## Amendment 2026-12-26 (sixty-ninth) — a destroyed target, and damage to the creature that entered, with footprints (#8487) · Accepted · S75

The trig74 audit (#8487) found three hand-written closures that asked for an order beside items that touch none of what
they touch: 14 of its 143 `trigger_order` prompts. This amendment describes two of them. The number follows the
sixty-eighth (#8464, roll-up 119).

1. **Bladegriff Prototype** ("destroy target nonland permanent of that player's choice that one of your opponents
   controls"): **`FootprintDestroyTargets`** ("destroy_targets"). Each card target still on the battlefield is written;
   a nontoken card goes to its owner's graveyard, so the step touches that player's cards, and the move emits
   `EventZoneMove`, `EventLTB` and `EventUnattach`. An indestructible target isn't destroyed (CR 702.12b), which does less
   than the step declares. A target with a regeneration shield is refused, since the shield taps it and removes it from
   combat instead (CR 701.19a), which the step doesn't describe. That is why `knownBuiltinReplacementLabels` can keep
   setting the shield aside. Umbra armor is a catalog replacement on the Aura, which the reactor rule already sees. The
   target is chosen as the item is put on the stack (CR 603.3d), so it doesn't matter that the damaged player chose it.
   Primitive: `effects.DestroyChosenTarget`. Like `FootprintExileTargets`, it needs a declared target clause.
2. **Marauding Raptor** ("this creature deals 2 damage to it. If a Dinosaur is dealt damage this way, this creature
   gets +2/+0 until end of turn"): **`FootprintDamageSubject`** ("damage_subject"), on the twenty-fifth and fifty-third
   amendments' subject (the entering object, `Trigger.Object`). The subject is read, and while it is still that object on the
   battlefield it is written. The step emits `EventDealDamage`. Where the damage is lethal it destroys the subject as
   state-based actions follow (CR 704.5g, CR 704.5h), so then the step also emits the departure's kinds and touches the
   owner's cards (`footprintDamageMayKillLocked`: a deathtouch source, an unknown toughness, or the damage already marked
   plus N reaching the subject's toughness through the layers). Damage that can't kill declares no departure, so a
   "whenever a creature dies" watcher such as Skullclamp doesn't keep a 3/3's batch asking. The source is read as a
   damage step's source is, through the tail for damage to a permanent (`footprintDamagePermanentSourceLocked`).
   Deathtouch only destroys, so it is allowed. Lifelink, infect and wither do more, so they are refused, and so is a
   subject with a regeneration shield. The subject's characteristics are read through the layers (`charReads`), because
   its toughness decides whether it dies and the rider reads its types. The Dinosaur rider is the card's existing
   recipient tail (`recipient/marauding-raptor-dinosaur-pump`, an on-disk key, kept). The primitive's
   `ThenPumpsSource` says the tail can do no more than pump the source, so the footprint adds a `FootprintPumpSource` of
   2, counted as if it runs. Primitive: `effects.DamageTheEnteredPermanent`. It also drops a subject that left and came
   back as a new object (CR 400.7), which the closure hit. The Raptor's condition is now the shared
   `effects.AnotherCreatureEnteredUnderYourControl`, the same test as its inline closure, so the registry declares its
   creature entry filter (#8340) and a token that isn't a creature doesn't make the Raptor a reactor.

Each card row keeps its label and slot, so its catalog ref is unchanged.

**Not covered.** Yuma, Proud Protector's "you may sacrifice a land. If you do, draw a card" is a choice made as it
resolves, through `MaySacrificeOne`. In every batch the issue lists, the other item is a draw for the same player
(Garruk's Uprising, Guardian Project). That player could decide whether to sacrifice after seeing that card, which
#7821's rule (`optionalOrderShows`) counts as an order that shows. So those six prompts are real choices, and Yuma keeps
asking, footprint or not. Chitterspitter (sixty-second amendment) is the same case. No snapshot, wire or closure-field
change.

### Tests

- `effects/tests/ex/footprint_conformance_test.go`: `DestroyChosenTarget`, and `DamageTheEnteredPermanent` with damage
  the subject survives and with lethal damage, each resolve within their declarations.
- `effects/tests/to/trigger_independence_closures_8487_test.go`: both rows declare their steps. A Grizzly Bears entering
  under Marauding Raptor and Soul Warden gives no prompt. It takes the 2 damage, I gain 1, and when it's typed a Dinosaur
  the Raptor gets +2. Beside Good-Fortune Unicorn, whose counter can save the creature, it still asks. Bladegriff and an
  outlaw connecting beside Olivia, Opulent Outlaw give no prompt: the opponent's Bear is destroyed and the Treasure made.
  At a Bear with a regeneration shield, it still asks. Under Raptor, Soul Warden and an unattached Skullclamp, a 3/3
  entering gives no prompt and a 3/2 still asks, naming Skullclamp. The Raptor's row declares its entry filter. On the
  base, each of the batches that no longer ask named the converted row.

**Back-out.** Restoring the two closures brings the prompts back.

## Amendment 2026-12-26 (seventieth) — combat-damage rows declare their filter, and a static that adds only subtypes leaves entry filters readable (#8529, #8530) · Accepted · S75

data115's audit found two ways a batch that can't depend on its order still asked.

1. **Kaust, and the rest of the bare combat-damage rows (#8529).** Kaust, Eyes of the Glade's "a creature you control
   that was turned face up this turn deals combat damage to a player" row was `On(EventDealDamage, …)` without
   `CombatDamageOnly`, so #8177's reactor rule read it as watching the noncombat damage of two pings. That was 12 prompts
   in one game, Purphoros beside Agate Instigator. `effects.OnCombatDamage(when, label, effect)` is
   `CombatDamageOnly(On(EventDealDamage, when, label, effect))`. All 125 catalog calls that passed a "deals combat
   damage" predicate to a bare `On(EventDealDamage, …)` now use it. `TestDamageWatchRowsMatchOnlyCombatDamage` already
   probes every declaration, so a predicate that matches noncombat damage fails it.
2. **`StaticAbility.SubtypesOnly` (#8530).** `boardChangesTypesLocked` read every layer-4 static as one that could
   give an entering token a card type it wasn't printed with. Beside Dryad of the Ilysian Grove ("lands you control are
   every basic land type"), Tireless Tracker's Clue might have been a land, so its landfall batch with Tatyova asked
   (13 prompts in 2 games). A static that declares `SubtypesOnly` changes no card type, supertype or all-creature-types
   bit. `boardTypeChangesLocked` returns which of the two kinds the board's statics change. The land and creature
   questions (`mayMatch`'s `Land` and `Creature`, and `entryJoinsReadSetLocked`'s land and creature set reads) read
   only card-type changes. A subtype filter still counts a subtype change, because a land token can get "Forest"
   from the Dryad. `boardChangesTypesLocked` keeps its old answer, either kind, for its other caller (a source's size).
   The declarations are Dryad of the Ilysian Grove, Prismatic Omen, Urborg, Tomb of Yawgmoth, Stormtide Leviathan,
   Realmwright's five, and the shared `EachLandIsAlso` (Yavimaya, Cradle of Growth; Swampbenders through
   `AvB27LandsYouControlAreAlso`) and `S82OldB788EachLandIsAlso` (Blanket of Night).

Leaving `SubtypesOnly` unset is always safe and costs a prompt. The probe's candidate list
(`SUBTYPES_ONLY_CANDIDATES=1`) names about 180 more layer-4 statics that change only subtypes, such as creature-type
grants on Equipment and Auras and "becomes a Mountain" land changers. They are left for when a batch beside one is
seen asking. No snapshot, wire or closure-field change, and each card row keeps its label and slot.

### Tests

- `effects/tests/to/trigger_independence_combat_damage_8529_test.go`: Kaust declares the filter. Impact Tremors and
  Molten Gatekeeper beside an opponent's Kaust give no prompt, and neither do Purphoros and Agate Instigator beside it,
  with 3 damage dealt. On the base each asked "Kaust watches damage."
- `effects/tests/st/subtypes_only_static_test.go`: `TestSubtypesOnlyStaticsChangeNoCardType` applies every
  declaration to six sample characteristics: no card type, supertype or all-creature-types bit changes, and some
  subtype does. `TestAWrongSubtypesOnlyDeclarationIsCaught` refuses Life and Limb's land type, a type removal, every
  creature type and a snow supertype.
- `game/trigger_independence_subtypes_only_8530_test.go`: `mayMatch` beside a subtypes-only change reads a Clue as no
  land and no creature, but as a possible Forest.
- `effects/tests/to/trigger_independence_subtypes_only_8530_test.go`: a Forest played under Tireless Tracker and
  Tatyova gives no prompt on a plain board or beside a Dryad, and does beside Life and Limb. On the base, the Dryad
  board asked "Tireless Tracker watches permanents entering the battlefield."

**Back-out.** Reverting `OnCombatDamage` to `On(EventDealDamage, …)`, or dropping the `SubtypesOnly` case in
`boardTypeChangesLocked`, brings the prompts back.

## Amendment 2026-12-26 (seventy-first) — a P/T static a batch can't change (#8540) · Accepted · S75

The trig80 audit (#8540) found the "characteristic" reason asked where no item of the batch can change the static it
names: Nesting Dovehawk's +1/+1 counter beside Devilish Valet's doubling under Skullclamp (7 prompts, 8080102 t11),
and Mystic Remora beside Esper Sentinel under Sword of the Squeak (3 prompts, 8080101 t9). `layerStaticsLocked` read
every layer-7 static as one that any write can change. The number skips the ordinals other open branches use.

1. **`StaticAbility.FixedPT`.** A layer-7c static that adds a fixed amount to the one object its source is attached to,
   and reads nothing else. `effects.PumpAttached` sets it, and the registry (`classifyFixedPT`) clears it wherever a
   card file narrows the static's `AppliesTo` (Toralf's Hammer's "as long as it's legendary"). When every P/T static
   on the board declares it, `characteristicReadConflict` asks only for an item that writes one of their sources, or
   attaches, unattaches or moves a nontoken object.
2. **`StaticAbility.ReadsCreaturesOnly`.** A layer-7 static whose output depends only on which creatures are on the
   battlefield (controllers, types, base power and toughness) and on its source's attachment. Sword of the Squeak sets
   it. The tax batch's Esper Sentinel check (`taxBatchWhyLocked`) reads past a static that declares either flag,
   unless paying can cost more than tapping: a tax's payment taps, its decline draws or counters a spell, and none of
   that changes such a static.

Still asked: an anthem (it declares neither), a counter on the creature whose power is read (an object tie), and
Skullclamp on the counter's creature or on Valet, where its "whenever equipped creature dies" keeps track of it.

### Tests

- `effects/tests/to/trigger_independence_fixed_pt_8540_test.go`: the two batches give no prompt (on the base each asked
  with the issue's sentence). Glorious Anthem and Cathars' Crusade keep it.
- `effects/tests/ex/fixed_pt_static_test.go`: every declaration of either flag gives the same output after taps,
  counters, draws, cards put into graveyards, life changes and a new turn, and a `FixedPT` static applies only to its
  source's host. Wrong declarations (a pump per card in hand, per ten life, per counter, per untapped permanent, an
  anthem) are caught, and Toralf's Hammer's narrowed pump is filed without the flag.

**Back-out.** Dropping the two fields brings the prompts back.

## Amendment 2026-12-26 (seventy-second) — Gonti's exile, Witty Roastmaster's ping and Old Gnawbone's Treasures, with footprints (#8545) · Accepted · S75

The data114 round (#8545) found four closures with no footprint naming 26 of 291 prompts. This amendment describes
three of them.

1. **Gonti, Canny Acquisitor and Dream-Thief's Bandana** ("look at the top card of that player's library, then exile
   it face down; you may play it"): **`FootprintDamagedPlayerExilesTop`** ("damaged_player_exiles_top"). The player is
   `FootprintDamagedPlayerMills`' player, the item's `Trigger.Event.Target` on an EventDealDamage. Their library is
   touched beyond a draw, as `FootprintExileBottomEachOpponent` touches each opponent's, and the step emits
   EventZoneMove. The card is seen by the item's controller only, so the step isn't in `footprintReveals`' list.
   Primitive: `effects.DamagedPlayerExilesTopToPlay`, which calls the closure it replaces.
2. **Witty Roastmaster** ("1 damage to each opponent"): Purphoros's `effects.DamageEachOpponent{N: 1}`.
3. **Old Gnawbone** ("create that many Treasures"): its Build freezes the damage into `Params.Amount`, and the row is
   `effects.CreateTokensForItemAmount` (the thirty-eighth amendment's `AmountFromItem` token step). Its new
   `OrEventAmount` reads the event's amount for an item saved before the freeze, so a restored stack is unchanged.

Each row keeps its label and slot, so its catalog ref is unchanged.

**Not covered.** Ghirapur Grand Prix's "X counters, where X is your speed", and Old Gnawbone beside speed's increase:
the `speed/increase` body declares no footprint, and a speed that reaches 4 partway through a batch can turn on a
"Max speed" ability, so describing it needs its own argument.

### Tests

- `effects/tests/to/trigger_independence_footprints_8545_test.go`: the four rows declare their steps. Witty Roastmaster
  beside Purphoros, Old Gnawbone beside Sword of Body and Mind, and Gonti beside Old Gnawbone give no prompt (on the
  base each asked). Gonti beside Sword of Body and Mind's mill of the same library still asks. An Old Gnawbone item with
  no frozen amount makes as many Treasures as its event's damage.
- `footprint_conformance_test.go` has a case for `DamagedPlayerExilesTopToPlay`.

**Back-out.** Restoring the three closures brings the prompts back.

## Amendment 2026-12-26 (seventy-third) — a batch of goad ends beside one other item (#8574) · Accepted · S75

The trig84 audit (#8574) found Veiled Ascension's upkeep cloak, a closure, asking beside one or two legacy "goad — the
goad ends" delayed triggers (7 prompts in 2 games). #7710 already reads a goad end as touching nothing, but the batch
still failed on the closure beside it.

1. **The rule.** `triggerOrderConflictLocked` returns "no conflict" before any other test when every item but at most
   one is a goad end (`oneItemBesideExpiredGoads`). A goad end does nothing wherever it resolves, and nothing in the
   batch can change that (`EndsOnlyExpiredGoads`), so with one other item every order gives the same game, whatever that
   item does, whatever reacts to it, and whether or not the check can describe it or read the board.
2. **What it leaves.** Two or more other items are compared as before. A standing "No" on an optional trigger is not
   counted with the goad ends, because whether it holds reads the seat's settings and its controller.

### Tests

- `effects/tests/to/trigger_order_goad_ends_test.go`: Veiled Ascension beside a goad end gives no prompt (on the base it
  asked with the issue's reason), and Veiled Ascension and Cemetery Tampering beside one still ask.

**Back-out.** Dropping the early return brings the prompts back.

## Amendment 2026-12-26 (seventy-fourth) — the damaging creatures' controller draws, with a footprint (#8577) · Accepted · S75

The trig84 audit (#8577) found Nelly Borca, Impulsive Accuser's "you and the controller of those creatures each draw a
card" asking beside Puppet Master, String Puller's Treasure (11 prompts in 3 games): the row was a closure.

1. **`FootprintDamagerControllerDraws`.** The player whose creatures dealt the triggering damage, the EventDealDamage's
   Actor, draws N cards. It is `FootprintCasterDraws` (#8089) for a damage event: one player fixed by the event before
   the batch exists, refused when the event is not damage or that player has left the game, and read like a draw
   everywhere a caster's draw is.
2. **`effects.TheDamagerControllerDraws`** declares it, and Nelly's row is `Do(DrawCards{N: 1},
   TheDamagerControllerDraws{N: 1})`.

### Tests

- `effects/tests/to/trigger_independence_nelly_borca_8577_test.go`: a goaded creature's hit gives Nelly's draws and
  Puppet Master's Treasure with no prompt (on the base it asked with the issue's reason), and under Smothering Tithe,
  whose payment the check can't compare, it still asks. The footprint conformance probe has a case for the new step.

**Back-out.** Restoring the closure brings the prompts back.

## Amendment 2026-12-26 (seventy-fifth) — an "enters tapped" entry filter and an untap of the entered permanent (#8538) · Accepted · S75

The trig80 audit (#8538) found 7 prompts in 2 games from Amulet of Vigor ("whenever a permanent you control enters
tapped, untap it"), a hand-built row with no entry filter and a closure for its untap. It asked as a reactor beside
batches whose tokens all enter untapped (Pitiless Plunderer's Treasure beside Cruel Celebrant's drain, seed 8080204
t8), and its own trigger asked beside anything (Skeleton Crew's token, 8080204 t6).

1. **`EntryWatch.Tapped`.** A row that sees only permanents entering tapped. A token step's entry is known to enter
   untapped (`FootprintStep.TokenUntapped`, set by `FootprintTokenStep` from an untapped template, cleared by
   `CreateTokenAdvanced` for a spec that enters tapped; a token adder's untapped template too), and such entries are
   left out of the filter's match unless a battlefield replacement could make an entering permanent enter tapped
   (`boardMayTapEntriesLocked`: undeclared, or an enters-tapped modification, other than an entry-only one). Any
   other entry, a card returned or put onto the battlefield, may be tapped.
2. **`FootprintUntapSubject`** ("untap_subject", `effects.UntapTheEntered`): the permanent whose entering triggered
   the item is untapped, if it is still that object on the battlefield. `FootprintKeywordOnSubject`'s object with
   `FootprintUntapSource`'s step: it writes that object and emits EventUntapCard.
3. **Where it is set.** Amulet of Vigor's row declares `EntryWatch{YourControl, Tapped}` and
   `Do(UntapTheEntered{})`. A bounce land's return is undescribed and still asks beside it (#6966).

### Tests

- `effects/tests/to/trigger_independence_enters_tapped_8538_test.go`: Murmuring Mystic's and Third Path Iconoclast's
  untapped tokens under Amulet give no prompt, and Amulet's untap of Temple of Silence beside the Temple's scry gives
  none and leaves the Temple untapped (on the base both asked). Orzhov Basilica's return beside Amulet still asks.
- `TestEntryWatchRowsMatchOnlyTheirFilter` probes an enters-tapped row with untapped permanents and an opponent's
  tapped land; `TestFootprintStepsDoOnlyWhatTheyDeclare` probes `UntapTheEntered` on a tapped subject.

**Back-out.** Restoring Amulet of Vigor's closure and dropping its `EntryWatch` brings the prompts back.

## Amendment 2026-12-26 (seventy-sixth) — tokens created tapped and attacking, and by the attacking player (#8537) · Accepted · S75

The trig80 audit (#8537) found 16 prompts in 6 games from Combat Calligrapher ("that attacking player creates a tapped
2/1 white and black Inkling … that's attacking that opponent") and Soaring Lightbringer ("create a 1/1 white Glimmer
enchantment creature token that's tapped and attacking that player"), both closures (seeds 8080106 t7, 8080104 t6).

1. **`TokenAttacking` and `TokenForAttacker`** on a `FootprintCreateToken` step (`effects.CreateTokensAttackingThatPlayer`):
   the tokens enter tapped and attacking the player the triggering attack is at (CR 506.3c), and with
   `TokenForAttacker` under the attacking player, the attack's Actor (CR 111.2), not the item's controller. The step is
   read only from an attack at a player still in the game. Each token is an entry under its creator, marked attacking.
2. **The attacking creatures are a set that grows.** `FootprintCounterOnEachCreature` with `Attacking` (Drana, #8461)
   read the set as closed, since a permanent put onto the battlefield isn't attacking. A token created attacking does
   join it: the step now records `attackingSetReads`, and an item that puts a creature entering attacking under that
   player conflicts with it (`entryJoinsReadSetLocked`). Wingmate Roc's "gain 1 life for each attacking creature" is
   still a closure, and asks.
3. **Where it is set.** Combat Calligrapher's and Soaring Lightbringer's rows are now `Do(CreateTokensAttackingThatPlayer{…})`.

### Tests

- `effects/tests/to/trigger_independence_attacking_tokens_8537_test.go`: Calligrapher beside Lightbringer gives no
  prompt and makes two tapped tokens attacking the opponent (on the base it asked); a seat attacking two opponents of
  another seat's Calligrapher gets one Inkling at each; Lightbringer beside Wingmate Roc still asks.
- `effects/tests/ex/footprint_conformance_test.go`: both forms of `CreateTokensAttackingThatPlayer`.

**Back-out.** Restoring the two closures brings the prompts back.

## Amendment 2026-12-26 (seventy-seventh) — an upkeep player's life loss, a -1/-1 counter that spares its creature, and an event-only TargetsFrom (#8536) · Accepted · S75

The trig80 audit (#8536) found 13 prompts in 3 games where Persistent Constrictor's "at the beginning of each
opponent's upkeep, they lose 1 life and you put a -1/-1 counter on up to one target creature they control" asked
"The game can't yet compare Persistent Constrictor's trigger with the others" (seed 8080201 from turn 7). Its two
steps were closures, and its row builds its clause from the upkeep's player (`TargetsFrom`).

1. **`FootprintUpkeepPlayerLosesLife`** ("upkeep_player_loses_life", `effects.TheUpkeepPlayerLosesLife`): the player
   whose upkeep triggered the item, its EventBeginUpkeep's Actor, loses N life. Read only while that player is in
   the game; life loss named to no damage source, like `FootprintLoseLifeEachOpponent`.
2. **A -1/-1 counter on a chosen target.** `FootprintCounterOnTargets` with a -1/-1 counter is read only while the
   counters leave each target alive: not a creature, or a known toughness that stays above its marked damage (CR
   704.5f, 704.5g), with no battlefield replacement that watches counters being put (Doubling Season could add
   more). Otherwise the death would put triggers mid-batch, which the step does not describe, so the item is
   undescribed and asks, as `FootprintReturnSourceFromGraveyard` already refuses a persist return its counter kills.
3. **`TargetsFrom`.** A row's clause built by `TargetsFrom` that does not declare `TargetsFromReadsBoard` reads only
   its trigger context (ADR 0041 P9's audit), so it is fixed as the trigger is put on the stack, as a printed
   `Targets` clause is. `FootprintOfRow` and `triggerAccessLocked` no longer refuse it; the item's chosen targets are
   what the steps read. A catalog sweep found one row that gains a footprint from this: Persistent Constrictor's.

### Tests

- `effects/tests/to/trigger_independence_upkeep_loss_8536_test.go`: two Constrictors putting their counters on a 2/2
  and a 3/3 give no prompt (on the base they asked), and each creature gets its counter while the opponent loses 2.
  They still ask when a counter kills a 1/1, when both target one creature, and beside Bloodthirsty Conqueror, which
  sees the life loss. The row declares both steps.
- `effects/tests/ex/footprint_conformance_test.go`: `TheUpkeepPlayerLosesLife`, and `CounterOnChosenTarget` with a
  -1/-1 counter.

**Back-out.** Restoring the two closures in Persistent Constrictor's file brings the prompts back.

## Amendment 2026-12-28 (hundred and thirty-third) — afflict's "defending player loses N life", and Rafiq's double strike for a lone attacker (#8693) · Accepted · S75

#8693 lists the combat rows the trig97 audit found still undescribed after #8683. One of them is afflict (CR 702.130a,
"Whenever this creature becomes blocked, defending player loses N life": Frontline Devastator, and Vedalken Ghoul's
printed twin) and the bodies that reuse it (Neheb, the Eternal, Cyberman Patrol). The row was a closure, so a block
that set it off beside another described block trigger asked "can't yet compare".

### Decision

`FootprintBlockedDefenderLosesLife` is the loss of one player fixed by the triggering event: the Actor of the item's
`EventBecomesBlocked`, the attacker's defending player. It is read the way `FootprintUpkeepPlayerLosesLife` (#8536) is,
and shares its case: another event, a missing Actor or a player who has left the game is refused. It is life loss
named to no damage source. `effects.AfflictDefenderLoses` is now `Do(TheBlockedDefenderLosesLife{N})`; what it does is
unchanged.

Rafiq of the Many's "Whenever a creature you control attacks alone, it gains double strike until end of turn"
(`effects.AlaB1LoneAttackerGains`, also Battlegrace Angel's lifelink) was a closure. It is now
`Do(TheAttackerGainsUntilEOT{…, Lone: true})`, Frontier Warmonger's step (#8579) on the attacker its event names.
With `Lone` the step names its keywords, and when every one is a combat-only keyword (`combatOnlyGrantKeywords`) the
attacker is read as #8089's team grants read their creatures: `keyworded`, not written, and `keywordOne` sets
`givesKeywords`, so `keywordGrantConflictLocked` still refuses a board that could read a keyword and an item whose steps
aren't keyword-blind. `keywordTieSteps` accepts the step for such a grant, so it commutes with exalted's pump of the
same attacker (CR 613.1f and 613.4c: a layer-6 and a layer-7c record, neither read between them). Warmonger's own
rows don't set `Lone` and are read as before.

No snapshot, wire or closure-field change.

### What still asks, on purpose

- An item whose "if" reads that player's life the loss can turn (`condition`), and everything the loss already ties
  with (a gain for the same player, a player it can take out of the game beside items that touch them).
- Battlegrace Angel's lifelink beside its exalted: lifelink is read by damage a step deals, so it is not combat-only
  and the grant still writes the attacker.
- The other rows of #8693 (myriad, tokens entering attacking, rampage, flanking, the other becomes-blocked closures)
  are not described here.

### Tests

- `effects/tests/to/trigger_order_afflict_8693_test.go`: two afflicts on one block, and afflict beside Kitsune
  Blademaster's or Numai Outcast's pump, don't ask (each asked on develop) and the defending player loses the sum; the
  step is refused off a becomes-blocked event or without a defender; beside a described "if an opponent has 3 or more
  life" with the defender at 3 it still asks, for that reason.
- `effects/tests/to/trigger_order_lone_attacker_8693_test.go`: a lone attacker under Rafiq, alone and beside Sigiled
  Behemoth's exalted, doesn't ask and ends the same in both orders with double strike and each +1/+1 (it asked on
  develop); Battlegrace Angel still asks ("both change").
- `effects/tests/ex/footprint_conformance_test.go`: conformance cases for `TheBlockedDefenderLosesLife` and a `Lone`
  `TheAttackerGainsUntilEOT`.

**Back-out.** Restoring the closures in `AfflictDefenderLoses` and `AlaB1LoneAttackerGains` brings the prompts back.

## Amendment 2026-12-26 (seventy-eighth) — an entry-counter replacement is not a reactor (#8535) · Accepted · S75

The trig80 audit (#8535) found 12 prompts in 4 games that asked "Grumgully watches cards changing zones" beside
batches that made no creature (Tireless Provisioner's Treasure beside Mossborn Hydra's doubling, seed 8080005 t4) or
whose creature gets its counter the same way in either order (Oketra's Monument's Warrior, 8080008 t4). Grumgully's
"each other non-Human creature you control enters with an additional +1/+1 counter" is a CR 614.1c replacement: the
counter is part of each entry, as Doubling Season's scaling (#8095) is part of each creation.

1. **`ScaledEntryCounters`.** A new `ScalesOnly` kind, watched as EventZoneMove, with a `ModifyEntersWithCounters`
   modification. `scalingReplacementSetAside` reads it past as a reactor, like the other kinds.
2. **The counters are still put on something.** CR 122.6: a permanent entering with counters has them put on it. When
   such a replacement could apply to a creature the batch puts onto the battlefield under its controller
   (`entryCountersEmitLocked`, which does not read the replacement's own filter), the batch is recorded as putting
   counters on objects it can't name (EventCounterPlaced, `batchCounters.unknown`), so a row that watches counters
   being put still reacts. The entering creature's power was already read as changeable
   (`boardChangesEntryPowerLocked`).
3. **Where it is set.** Grumgully's body, `effects.B41OtherNonHumanCreaturesYouControlEnterWithACounter`. Other
   entry-counter rows keep their prompt until they are declared.

### Tests

- `effects/tests/to/trigger_independence_entry_counters_8535_test.go`: Murmuring Mystic's Bird and Third Path
  Iconoclast's Soldier under Grumgully give no prompt and each get the counter (on the base it asked); with Moss-Pit
  Skeleton in the graveyard, which sees counters put on a creature, the batch still asks.
- `TestScalesOnlyDeclarationsReadOnlyTheirEvent` probes the declaration with creatures, Humans and artifacts entering
  for each player; `TestAWrongScalesOnlyDeclarationIsCaught` refuses an enters-tapped and a board count declared as
  entry counters.

**Back-out.** Dropping the declaration from Grumgully's body brings the prompts back.

## Amendment 2026-12-26 (seventy-ninth) — a row's count of its own resolutions (#8534) · Accepted · S75

trig80's audit (#8534) found two rows that count their own resolutions this turn in closures: Tannuk, Memorial Ensign's
landfall ("1 damage to each opponent; if this is the second time this ability has resolved this turn, draw a card", 29
prompts in 8 games) and Rose Room Treasurer's Alliance ("create a Treasure if this is the first or second time …
Otherwise, you may pay {X}", 13 prompts in 4 games). Every batch they sat in asked "The game can't yet compare X's
trigger". The number follows the seventy-eighth (`feat/trig82-1`, roll-up 123).

1. **`FootprintCondOwnResolutions`.** The count is the engine's per-object tally of the item's own row
   (`Game.ResolvedThisTurn`, the resolution in progress counted). Only that row resolving moves it. Another item of
   the row in the batch is interchangeable with this one, so the condition doesn't set `ownReads`. A new item of the
   row is put on the stack only by an event the row watches, which the reactor rule reads. A step that moves the
   source makes it a new object with its own count (CR 400.7), so the condition reads the source. In `effects` it is
   `CondThisResolution{Nth}` inside an `If`, and its `Then` steps are declared as if they run, as for any `If`.
2. **`FootprintCondOwnResolutionsAtMost`.** `WhileResolvedAtMost{N, Then, Otherwise}` runs `Then` while the count is N
   or less, and `Otherwise` after that. `Otherwise` is not described. So the check reads the item only when the count
   so far, plus every item of the row in the batch, is still N or less (`ownResolutionsPastLocked`). Then each of those
   items resolves as `Then` alone. Past that, the batch asks as before.
3. **The cards.** Tannuk's row is `Do(DamageEachOpponent{1}, If{CondThisResolution{2}, DrawCards{1}})`. Rose Room
   Treasurer's row is `Do(WhileResolvedAtMost{2, CreateToken Treasure, MayPayX …})`, and its condition is now the
   shared `AnotherCreatureEnteredUnderYourControl`, so the registry declares its creature entry filter (#8340). What
   each row does is unchanged. Rose Room's third and later resolutions, the {X} payment and its reflexive damage to
   any target, still ask.

### Tests

- `game/trigger_condition_own_resolutions_8534_test.go`: both conditions read only the source and keep two items of the
  row interchangeable, and the at-most form counts the row's items in the batch.
- `effects/tests/to/trigger_independence_own_resolutions_8534_test.go`: Tannuk beside Courser of Kruphix's gain or
  Rampaging Baloths' Beast gives no prompt (on the base it asked with the audit's reason), still asks with Niv-Mizzet,
  Parun watching the draw, and draws on the second land only. Rose Room's Treasure beside Soul Warden's gain gives no
  prompt on its first and second resolutions (on the base it asked), and its third still asks.
- `footprint_conformance_test.go`: `If:this-resolution` and `WhileResolvedAtMost`.

**Back-out.** Restoring the two closures brings the prompts back.

## Amendment 2026-12-26 (eightieth) — seven closures with footprints: a restriction on the source, a tapped target, an attacker's keyword, an upkeep player's draw (#8572, #8578, #8579, #8581) · Accepted · S75

The data116, data117 and trig84 audits found hand-written closures that asked for an order beside items that touch none
of what they touch: 21 prompts (#8572), 19 (#8578), 10 (#8579) and 23 (#8581). This amendment describes seven rows. The
number follows the seventy-ninth (#8534, `feat/trig83-2`, roll-up 124); it was written as the seventy-fifth and
renumbered by roll-up 125.

1. **Rapid Augmenter** ("put a +1/+1 counter on this creature and it can't be blocked this turn"): `CounterOnThis`,
   then **`FootprintRestrictSource`** ("restrict_source"). The source is read, and while it is on the battlefield it is
   written. Registering a restriction record emits no event, the argument `FootprintPumpSource` makes (#7817).
   Primitive: `effects.ThisRestrictedThisTurn`.
2. **Junk Winder** ("tap target nonland permanent an opponent controls. It doesn't untap during its controller's next
   untap step"): **`FootprintTapTargets`** ("tap_targets"). Each card target is read, and while it is on the battlefield
   it is written. The step emits `EventTapCard`. A face-down target is refused, because a tap can turn one face up
   (Illusionary Mask, #6219). The skipped untap is a record on the target and emits nothing. Primitive:
   `effects.TapChosenTargetAndFreeze`, which needs a declared target clause. Two taps of one target still tied on that
   object and asked; the eighty-fifth amendment ends that.
3. **Frontier Warmonger** ("those creatures gain menace until end of turn", one trigger per declared attacker):
   **`FootprintKeywordOnSubject`** (the fifty-third amendment, #8128) on an `EventAttack`. The step writes the attacker the
   event names while it is on the battlefield, and the item reads its own event. Primitive:
   `effects.TheAttackerGainsUntilEOT`.
4. **Ghirapur Orrery** ("if that player has no cards in hand, that player draws three cards"):
   the condition is now `effects.CondThatPlayerHasNoCardsInHand`, a `CondPlayers` that declares its read, `HandAtMost`
   of `FootprintThatPlayer` (#7660), in place of `Cmdr2B01CondActorHandEmpty`, which declared none. The draw is
   **`FootprintDrawStepPlayerDraws`**, which now also takes the Actor of an `EventBeginUpkeep`: one player, fixed by the
   triggering step. Primitive: `effects.TheUpkeepPlayerDraws`. Asylum Visitor's row shares the condition, so it declares
   the read too. A draw for that player beside the Orrery still asks: drawn first, it breaks the "if" (CR 603.4).
5. **Creeping Bloodsucker** ("deals 1 damage to each opponent. You gain life equal to the damage dealt this way"):
   `FootprintDamageEachOpponent`, then `FootprintGainLife`, the shape `DrainEachOpponentGainTheTotal` declares (#8080).
   Primitive: `effects.DamageEachOpponentGainThatMuch`.
6. **Beast-Kin Ranger** ("+1/+0 until end of turn"): `ThisGetsUntilEOT`, `FootprintPumpSource`.
7. **Tataru Taru** ("create a tapped Treasure token"): `CreateTokenAdvanced` with `EntersTapped`, `FootprintCreateToken`.

Each card row keeps its label and slot, so its catalog ref is unchanged.

**Not covered.** Mycosynthwave's affinity grant and Meren of Clan Nel Toth's end-step return (#8581). Uro's sacrifice,
Clavileño's Demon grant and Smothering Tithe's Treasure (#8572). Chitterspitter beside the Orrery is a real choice: its
"you may sacrifice a token" is made as it resolves, and its controller is the player the Orrery draws for, so
`optionalOrderShows` keeps asking (the sixty-ninth amendment's Yuma case). The "Something in play" prompt in 8480208
(#8579) is not named here. No snapshot, wire or closure-field change.

### Tests

- `effects/tests/ex/footprint_conformance_test.go`: `ThisRestrictedThisTurn`, `TapChosenTargetAndFreeze`,
  `TheAttackerGainsUntilEOT`, `TheUpkeepPlayerDraws` and `DamageEachOpponentGainThatMuch` each resolve within their
  declarations.
- `effects/tests/to/trigger_independence_closures_8578_test.go`: two tokens entering under Junk Winder and Rapid Augmenter
  (two taps of different targets, two counters, two hastes) give no prompt. Two taps of one target still ask.
- `effects/tests/to/trigger_independence_warmonger_8579_test.go`: two and three Warmonger triggers beside Captain Lannery
  Storm's Treasure give no prompt, and every attacker has menace. Beside Operations Officer's counter on itself, an
  attacker, the batch still asks.
- `effects/tests/to/trigger_independence_closures_8581_test.go`: Creeping Bloodsucker beside Phyrexian Arena gives no
  prompt, and beside Bitterblossom it asks only at 1 life. Ghirapur Orrery beside Bitterblossom with an empty hand gives no
  prompt, and beside Phyrexian Arena it still asks.
- `effects/tests/to/trigger_independence_closures_8572_test.go`: Beast-Kin Ranger beside Soul Warden and Tataru Taru beside
  Scrawling Crawler give no prompt. On the base, each of the batches that no longer ask named the converted row.

**Back-out.** Restoring the closures brings the prompts back.

## Amendment 2026-12-26 (eighty-first) — a "first time during each of their turns" life-loss row, read as one item of the batch (#8580) · Accepted · S75

trig84's audit found Valgavoth, Harrower of Souls ("whenever an opponent loses life for the first time during each of
their turns, put a +1/+1 counter on Valgavoth and draw a card") read as a reactor to any loss of life. Every batch that
made the drawing opponent lose life asked "Valgavoth watches life totals": 9 prompts in 2 games, Scrawling Crawler's
loss beside Fate Unraveler's damage on the same player. Its own row was a closure too (5 more).

1. **`LifeWatch.OpponentFirstLossOnTheirTurn`.** A row that declares it promises its `AppliesTo` matches only an
   opponent of its controller losing life during that opponent's own turn, the first time that turn. Valgavoth
   declares it. `TestFirstLossLifeWatchRowsMatchOnlyTheirFilter` probes every declaration with its controller's loss,
   the active opponent's gain, another opponent's loss and an opponent's loss on the controller's turn.
2. **`inducedFirstLossItemsLocked`**, beside #8152's `inducedDrawItemsLocked`. When every item says whose life it
   changes and the batch lowers the life of at most one player:
   - if that player isn't the active player, isn't an opponent of the row's controller, or has lost life this turn
     already, or nobody loses life, the row can't trigger and the reactor rule sets it aside;
   - otherwise it triggers exactly once whatever the order, after whichever item makes the first loss. Its item is
     built the way the harvester builds it and read as one more item of the batch, which must commute with all of
     them, as #8152's draw items must. The row needs no "you may", target, mode, Build or intervening "if", and its
     item must declare a footprint that changes no life total. An item that draws is refused while draw watchers'
     items are already being read as part of the batch, because those were counted without its draw.

   A batch that lowers two players' life, or a life total it doesn't name, keeps the reactor rule's prompt.
3. Valgavoth's body is `Do(CounterOnThis{+1/+1, 1}, DrawCards{1})`. `CounterOnThis` goes through `AddCounter`, which
   asks the #1432 new-object question, so it does what `B35PutCounterOnSelf` did.

The other "first time each turn" life-loss rows in the catalog are "whenever **you** lose life for the first time each
turn" (Vengeful Warchief, Gonti's Machinations, Intermediate Chirography). They aren't tied to the active player, so
this flag doesn't cover them. A sibling flag could, with the same at-most-once argument. No snapshot, wire or
closure-field change.

### Tests

- `effects/tests/to/trigger_independence_first_loss_8580_test.go`: on an opponent's turn, the Crawler's loss and the
  Unraveler's damage on the drawing opponent under my Valgavoth give no prompt. Valgavoth gets one counter and I draw
  one. After the opponent's first loss of the turn the batch doesn't ask either, and Valgavoth stays at one counter.
  Two opponents drawing, so two players losing life, still asks. On the base the first two asked "Valgavoth watches
  life totals."

**Back-out.** Dropping the `inducedFirstLossItemsLocked` call brings the prompts back.

## Amendment 2026-12-26 (eighty-second) — "When you do, if this has N or more counters", declared while it can't happen (#8576) · Accepted · S75

Earthbender Ascension's landfall ("put a quest counter on this enchantment. When you do, if it has four or more quest
counters on it, put a +1/+1 counter on target creature you control. It gains trample until end of turn") made its
reflexive trigger in an `Instruction`, which declares nothing. So every landfall batch with it asked "can't yet compare
Earthbender Ascension's trigger": 30 prompts in 4 games, most beside Druid Class's gain.

1. **`FootprintReflexiveIfSourceCounters`** (`effects.WhenYouDoIfSourceCounters`). It declares "When you do, if this
   has N or more `Counter` counters on it" (CR 603.12, with the intervening "if" of CR 603.4). The reflexive trigger
   isn't described: its target is chosen as it goes on the stack, above the batch's other items, so beside a token
   maker or a counter doubler the order can show. The step is accepted only while the source, with the counters this
   item's own `FootprintCounterOnSource` steps add (`triggerAccess.sourceCounters`), holds fewer than N. Then it can't
   be made this resolution, and the row is a counter on itself. A source that has left can't make it.
2. The step reads the source and marks the item `ownReads`, so the item isn't skipped as interchangeable. Any other
   item that could put a counter on the source writes it and conflicts. That covers a second landfall of the same
   Ascension beside another item, a proliferate, or a counter on a target. Two landfalls of one Ascension and nothing
   else are identical items, whose order can't show.
3. `effects.SourceHasCounters` is the shared check. `AirbenderAscensionCharged` now calls it.

**Not shared with #8489's "when you do" (Aetherstorm Roc).** The Roc's reflexive trigger follows a payment that can
always be made, so its steps would have to be declared. This step declares only when the reflexive trigger can't
happen. A described reflexive item, read like #8152's induced items, would serve both and is left for #8489.

### Tests

- `effects/tests/to/trigger_independence_reflexive_quest_8576_test.go`: with 0 or 2 quest counters, a land played
  under Ascension and Druid Class gives no prompt. The counter lands, the gain happens, and no creature gets a
  counter. With 3 or 5 it asks. With 2 and two lands entering together beside Druid Class, it asks. On the base the
  first asked "can't yet compare Earthbender Ascension's trigger."
- `effects/tests/ex/footprint_conformance_test.go`: a `WhenYouDoIfSourceCounters` case on a source with two quest
  counters. A new `inert` mark holds a step that is declared only where it does nothing to emitting nothing and
  declaring its source read.

**Back-out.** Returning Earthbender Ascension's row to its `Instruction` brings the prompts back.

## Amendment 2026-12-26 (eighty-third) — a described "whenever you gain life" row, read as items of the batch (#8553) · Accepted · S75

A "whenever you gain life, (target / each) opponent loses …" row was described (#8064) but still a reactor, so any batch
that gained its controller life asked "Vito watches life totals": 17 prompts in 3 games (Vito, Thorn of the Dusk Rose
beside Sangromancer's gain and Elenda's counter, Sanguine Bond, Marauding Blight-Priest). Each gain triggers the row
once, and its item goes on the stack above the items still waiting, so it is the shape #8152 settled for draws.

1. **`inducedGainItemsLocked`**, beside `inducedDrawItemsLocked`. A `FootprintGainLife` step now records each gain's
   amount (`triggerAccess.gains`, -1 for an amount read off another object). For every row on the battlefield that
   declares `LifeWatch.YouGain`, watches only `EventChangeLife`, and has no "you may", mode, `TargetsFrom` or
   intervening "if" and a footprint, one item per gain its controller makes is built as the harvester builds it (a
   `Build` fill-in included, held to `builtItemIsPlain` by `triggerAccessLocked`). The items are read as more items of
   the batch: they must commute with every item, and their losses count toward who could leave the game.
2. **A player target is read for every player its `PlayerOK` allows.** Vito's and Sanguine Bond's "target opponent" is
   chosen as the item goes on the stack, after some batch items have resolved. Each candidate gets its own copy of the
   item, so every opponent is a possible loser. That is a superset of what the item does, the conservative reading of
   a choice. A target that isn't a player keeps the prompt.
3. **It's read as triggering on every gain**, even for a row that also asks "the first time each turn". More items
   than it makes can only make the batch ask more.
4. **Refused, so the prompt stays:** a gain whose amount isn't known, and an induced item that gains life or draws,
   because that would trigger the row or a draw watcher again. Other life watchers stay reactors: Exquisite Blood's
   "whenever an opponent loses life" sees the induced loss and asks.

The rows this covers include Ajani's Pridemate's counter on itself. So the tests that held a Pridemate batch to asking
(#2884, #7820, the drain pair) now hold it to not asking, and their "still asks" cases use Exquisite Blood. A gain under
Vito and Bond beside Cruel Celebrant's drain doesn't ask either: every loss falls on opponents nobody can bring to 0.
Order: draw items first, then gain items, then #8580's first-loss items, so each counts what the earlier ones add. No
snapshot, wire or closure-field change.

### Tests

- `effects/tests/to/trigger_independence_induced_gain_8553_test.go`: Zulaport Cutthroat's drain beside Pitiless
  Plunderer's Treasure under Vito, Sanguine Bond or Marauding Blight-Priest gives no prompt, and the losses land.
  Sangromancer's gain beside Elenda under Vito (the issue's 8080307) gives none. Blood Artist aimed at an opponent on 2
  life under Sanguine Bond still asks (the elimination rule), and so does Vito beside Exquisite Blood. On the base
  the no-ask cases asked "<row> watches life totals."
- The #2884, #7820, #8064, #8533 and drain tests are updated as above.

**Back-out.** Dropping the `inducedGainItemsLocked` call brings the prompts back, and the old expectations with them.

## Amendment 2026-12-26 (eighty-fourth) — "exile that card from your graveyard" on a discard row, with a footprint (#8508) · Accepted · S75

The data113 audit (#8508) found Currency Converter's "Whenever you discard a card, you may exile that card from your
graveyard" written as a closure, so a batch beside it asked "The game can't yet compare Currency Converter's trigger
with the others" even beside Ethereal Investigator's Spirit (11310304 T4/T6, 11310904 T9, 11310302 T8). Bag of
Holding's unconditional "exile that card from your graveyard" shared the same body.

1. **`FootprintExileDiscardedCard`** ("exile_discarded_card"): the card whose discard triggered the item
   (`Trigger.Event.CardID` on an `EventDiscardCard`) is exiled from its graveyard, linked to the item's source
   (CR 607.2a), while it is still the object that was discarded (CR 400.7). No discard event, or one naming no card,
   is refused. The card is read, and written while it is in a graveyard; the item reads its own event (`ownReads`).
   The source is read, and written while it is on the battlefield, as the forty-third amendment's Mimic Vat step does:
   two such items of one discard (Bag of Holding beside Currency Converter) tie on the card, since the first to resolve
   takes it and links it to its own source. The owner's graveyard is touched beyond a draw, so a reader of graveyards
   ties, and the step emits `EventZoneMove`. A graveyard card is already public, so the step is in
   `footprintReveals`' and `footprintDecides`' lists, and Currency Converter's "you may" is decided on what the board
   shows (#7821).
2. **The cards.** Currency Converter's row is now `OptionalAboutIt` of a row whose effect is
   `Do(ExileTheDiscardedCard{})`, and Bag of Holding's is the same step without the "you may". Their keys, labels and
   purposes are unchanged, so the "exiled with this artifact" records their activated abilities read (`B27ExiledWith`)
   still find the cards.

### Tests

- `footprint_conformance_test.go`'s `ExileTheDiscardedCard` case: a card of mine in my graveyard, named by a discard
  event, goes to exile linked to the source, and the step declares the card written and every event it emits.
- `trigger_independence_discard_exile_8508_test.go`: both rows declare the step; Currency Converter beside Ethereal
  Investigator on a loot that is the turn's second draw gives no prompt (it asked on develop), exiles the card with
  Currency Converter and makes the Spirit; Bag of Holding beside Currency Converter on one discard still asks.

**Back-out.** Restoring the two closures brings the prompts back.

## Amendment 2026-12-27 (eighty-fifth) — two taps of one target by one ability (#8578) · Accepted · S75

The eightieth amendment gave Junk Winder's "tap target nonland permanent an opponent controls. It doesn't untap during
its controller's next untap step" a footprint, a write of its target. Two tokens entering at once make two of those
triggers, and a player who aims both at one permanent was asked for an order, because two writes of one object tie. That
order can't show.

1. **`sameTapOfOneTarget`**, a pair the conflict check skips, beside `interchangeableItems` and the two-`Commutes` skip.
   Two items are such a pair when they are the same catalog ability, with the same controller, `Params` and one
   chosen target, and the whole footprint of each is one `FootprintTapTargets`. The sources may differ (two Junk Winders).
2. **Why the order can't show.** Only an untapped permanent can be tapped (CR 701.26a), so the second tap does nothing
   and emits nothing. The skipped untap is recorded once however often it is put there
   (`SkipNextUntapStepsForEffect`). So the first of the two that does anything does all of it. That needs no knowledge of
   the target clause: if the first tap made the second item's target illegal (CR 608.2b), the target is tapped already.
3. **Why one ability.** Another ability could keep the target tapped for more untap steps, or have a clause such as
   "target untapped creature" that the first tap closes to it while the reverse order doesn't. Taps by two different
   abilities still tie and ask. So do items with several targets: the step taps the first one still legal, so a first tap
   that made one illegal could move the second item to the next.
4. **Everything else is as it was.** The skip is for the pair alone. An item that reads or writes the tapped permanent
   still ties with each tap, and a permanent that watches something becoming tapped is still a reactor. An "if", a second
   step or a "you may" keeps the pair out.

No snapshot, wire or closure-field change.

### Tests

- `game/trigger_same_tap_8578_test.go`: what the pair must share, and a tap beside a destroy, an exile, a counter and a
  read of its target, which still tie.
- `effects/tests/to/trigger_independence_closures_8578_test.go`: two taps of one target from one Junk Winder, and four
  from two, give no prompt and leave the target tapped with one untap step to skip. Beside Ivy Lane Denizen or Solitary
  Sanctuary the batch still asks. On the base both of the first two asked.

**Back-out.** Dropping the skip brings the prompt back.

## Amendment 2026-12-27 (eighty-sixth) — a copied creature spell, a counter taken off its own source, and copies of one Wolf (#8616) · Accepted · S75

The data121 audit (#8616) read 466 prompts and found four groups whose order it judged couldn't matter. Tataru Taru's
Treasure beside Scrawling Crawler (7 prompts) no longer asks since #8572. This amendment is the other three.

1. **Arixmethes, Slumbering Isle** ("you may remove a slumber counter from it"): **`FootprintRemoveCounterFromSource`**
   ("remove_counter_from_source"), the primitive `effects.CounterOffThis`. The source is read, and written while it is on
   the battlefield. A counter with a rule of its own (a P/T, keyword, loyalty, lore, shield, stun, time counter and the
   like: `inertCounterKind`) is refused.
   Arixmethes' own static ("as long as it has a slumber counter on it, it's a land") made any change to it a rules write.
   **`StaticAbility.WhileOwnCounter`** declares a static that applies only to its own source and depends only on whether a
   counter of that kind is there, and `objectInertLocked` reads past it. The one change that flips it is the last
   counter, so a batch that could take the last one asks (`lastCounterTakenLocked`).
2. **Salinae, the Ocean Mother** ("copy that spell, except the copy is a 1/1 Fish creature"):
   **`FootprintCopyTriggeringSpell`** ("copy_triggering_spell"), the primitive `effects.CopyTriggeringSpell`. The copy
   goes on the stack above the rest of the batch, so it resolves right after its maker, into a token (CR 608.3f). The
   step is therefore read as creating that token, by the rules offspring's token copy is read by (the sixty-fourth
   amendment, now shared as `addTokenCopyLocked`): a simple "When this enters" row is folded in, and a static, a
   targeted entry or any other text it can't read keeps the prompt. It emits `EventSpellCopied` and `EventResolve` too,
   and `EventCounterPlaced` when the copy could enter with counters. A spell with targets or modes, a face-down, spliced,
   transforming or uncopyable one, and a legend whose name is already there (CR 704.5j) are refused.
   The folded steps count for `optionalOrderShows`, so Arixmethes' "you may" beside a copy that draws still asks (#7821).
3. **Kederekt Parasite**: its closure is now `If{CondBoard, DamageThePlayerWhoDrew{1}}`. Declared, the
   "if" is checked again before the "you may" is asked (CR 603.4, #3907); the closure asked, then did nothing. Damage or life loss to the
   player who drew is now in `footprintReveals`' and `footprintDecides`' lists: it shows and decides nothing.
4. **Garruk's Wolf tokens** ("put a loyalty counter on each Garruk you control"): the row reads nothing but its
   controller, so it is source-blind (#1968) and copies of it on different tokens don't ask. The narrow answer was
   enough: "identical rows of copies of one token" in general would need to know that the effect doesn't read its
   source, which is what the source-blind list says.

**Not covered, on purpose.** The audit called every Salinae prompt needless. Some aren't, or can't be shown to be: a copy
that draws before Arixmethes' "you may" is decided, a copy whose entry trigger picks a target, the last slumber counter,
and Dreamtide Whale's proliferate, which chooses among permanents the copy joins. Those keep asking.

Casting each of the 39 creatures and artifacts of the preview deck `preview-nauctis-sea-monsters` (which plays both cards) beside
Salinae and an Arixmethes with four counters: 39 asked before, 17 ask now. Of the 17, Mulldrifter and Baleful Strix draw,
and Arixmethes and Salinae themselves meet their namesake. Most others have an entry trigger or a static the check can't
read (Scourge of Fleets, Gyruda, Tromokratis, Stormtide Leviathan), where the order may well not matter. #8616 stays
open for those.

Seven lockstep arena games with that deck in three seats, on the old and the new code: 146 order prompts in both, so none is new and
none went away. The six Salinae batches copied Xeketh, Tromokratis or Scourge of Fleets, or had Xeketh in play, which
draws when an emerged creature enters. The audit's own seeds were not replayed: their line-ups aren't recorded.

### Tests

- `trigger_independence_data121_8616_test.go`: no prompt for each group, and the outcome checked. Still asking: the last
  slumber counter, copies of Baleful Strix and Eternal Witness, a legend already in play, a drawer at 2 life. A probe
  holds each `WhileOwnCounter` static to "the same at one counter as at seven".
- `footprint_conformance_test.go`: a case for each new primitive; the copy is resolved before the board is compared.

## Amendment 2026-12-27 (eighty-seventh) — Uro's sacrifice and land drop, and Clavileño's Demon, with footprints (#8572) · Accepted · S75

The data116 audit (#8572) found Uro, Titan of Nature's Wrath asking for the order of its own two triggers on every hard
cast (11601000 t7 and t8, 11601002 t8, 11601003 t5), and Clavileño, First of the Blessed asking beside Glass-Cast Heart's
Blood token (11600102 t5, 11600103 t5). Three closures declared nothing: "sacrifice it unless it escaped", "you may put a
land card from your hand onto the battlefield", and "becomes a Demon … It gains …". Smothering Tithe, the issue's other
row, is not here: another player's payment is an open owner question.

1. **`FootprintSacrificeSourceUnlessEscaped`.** The source, while its controller controls it and it did not escape (CR
   702.138b; how it was cast is fixed, CR 400.7d). A sacrifice of that one permanent. The card it puts into a graveyard is
   recorded as `buries`, not as a touched card zone: it ties only with an item that touches a graveyard
   (`footprintSparesGraveyard`, an allow-list), so a scry or a draw beside it does not ask.
2. **`FootprintPutLandFromHand`** (`put_land_footprint.go`). The land is picked as the item resolves, and may be the card
   the item just drew. The check reads every land in that player's **hand and library together**, as the forty-second
   amendment's hidden pool does, so whether a prompt appears tells the table about a deck and never about a hand. The
   step is described while each of those lands is one the check can read:
   - A land's own "when this enters" trigger goes on the stack above the items still waiting, so it resolves straight
     after the land's item in every order, and is folded into that item. Folded steps are a token, life, a scry, a
     surveil, a returned land (`FootprintReturnLandYouControl`) and Field of the Dead's "if" (`FootprintCondLands`).
   - "Enters tapped", a shockland's life and a count or type of lands you control are read (`landReads`).
   - Anything else keeps the prompt. Mortuary Mire can target the Uro that was just sacrificed, Rivendell enters untapped
     only beside a legendary creature, High Market could eat Uro first. So do an "as this enters" choice, a targeted or
     modal entry trigger, a second copy of a legendary land you control, and a static that adds a card type.
   - The land enters after everything its own item did, so its other triggers count only against other items' events
     (`landWatches`). A landfall row already on the battlefield is still a reactor: Uro beside Tatyova asks.
   - The pick can follow a card another item draws or shows, so such a batch asks (`handPick`).
3. **`FootprintGrantTargets`.** Clavileño's one record on its target: a write of the target and no event. A count of a
   creature type another item reads ties with it (`grantsTypes`).
4. **Hand sizes.** `playerConditionSees` held a draw to be the only step that changes a hand. The land drop lowers one, and
   a bounce land or a "return target … to its owner's hand" raises one, so those record it (`handMoves`) and an "if" that
   counts a hand sees it.

5. **The Ring.** `boardTypeChangesLocked` took the Ring emblem's "your Ring-bearer is legendary" (CR 701.54c) for a static
   that could change the type line of anything entering. A permanent that enters is a new object nobody chose (CR 400.7),
   so the emblem is read past. This also quiets token batches on any table with a Ring.

The rows that share the steps change with them: Phlage's sacrifice, the bounce lands, and every trigger built on
`MayPutALandFromHand` alone (Burgeoning, Chulane's second clause). Keys, labels and purposes are unchanged. As elsewhere in
this ADR, what a player could do with priority between two of the items is set aside. No snapshot, wire or closure-field
change.

### Measured

60 all-heuristic games on each build (a table with the stock Simic deck, and the four Lost Caverns precons), same seeds.
Prompts fell from 461 to 453. Uro's own pair asked 30 times on both: that deck is built on landfall and sits beside an
aristocrats deck, so each prompt but one now names a real or possible watcher (Tatyova, Field of the Dead, Icetill
Explorer, Syr Konrad, Blood Artist) where it said "can't yet compare". The other is an aristocrats seat that took Uro and
runs Urborg, Tomb of Yawgmoth. The gain is for a deck without such a watcher in play. Three of the 30 name Wurmcoil Engine,
which only sees its own death: setting such a row aside is left for later. Clavileño beside Glass-Cast Heart no longer
asks; its other prompts wait on the other row (Carmen, Majestic Heliopterus, Redemption Choir) or a watcher.

### Tests

- `footprint_conformance_test.go`: a case for each step and for the lands "if", including a shockland with its life paid.
- `trigger_independence_uro_clavileno_8572_test.go`: for ten lands (a basic, Breeding Pool, Hinterland Harbor, Dreamroot
  Cascade, Rejuvenating Springs, Temple of Mystery, Simic Growth Chamber, Path of Ancestry, City of Brass, Field of the
  Dead) both orders are played and give the same game, and Uro's pair does not ask. Mortuary Mire and Rivendell give two
  different games, and ask from the hand and from the library alike. Every nonbasic land of the stock Simic deck is
  described. High Market, Elemental Bond, Tatyova and Life and Limb still ask; an escaped Uro beside Blood Artist, and
  Uro beside an opponent's The Ring, do not. Clavileño beside Glass-Cast Heart gives no prompt, the Vampire is a Demon
  and leaves its token; beside a counter on the same Vampire it still asks.
- `trigger_hand_moves_test.go`: a hand-size "if" sees a land leave or join that hand, in the direction that can break it.

**Back-out.** Restoring the closures brings the prompts back.

## Amendment 2026-12-27 (eighty-eighth) — Demolisher Spawn, Pyrogoyf and "you may pay", with footprints (#8508) · Accepted · S75

The data113 audit (#8508) found five more rows written as closures, so each asked "The game can't yet compare X's
trigger with the others" beside anything. Four now declare a footprint. Winter, Cynical Opportunist's end-step pick
keeps asking (point 5). What the cards do is unchanged.

1. **Demolisher Spawn's pump.** `FootprintPumpOtherAttackers` ("pump_other_attackers") pumps every attacking creature
   but the source, whoever controls it, and reads the whole set of attackers. A token or card that could enter
   attacking ties with it, and so does an item that changes one of the attackers. Its "if" is
   `FootprintCondCardTypesInGraveyard` ("card_types_in_graveyard"), which `B24CondDelirium` now declares, so the other
   delirium rows written with it gain the read too. While there are enough types, only an item that takes a card out
   of that graveyard can break it (`graveyardMayShrinkLocked`), so Winter's mill beside it doesn't ask. While there
   aren't, any move into a graveyard ties. A card in a library or hand that triggers as it is milled (Kozilek) could
   empty the graveyard. The check looks at both zones together, so the prompt doesn't say which one holds it.
2. **Pyrogoyf's damage.** `FootprintSubjectDamagesTarget` ("subject_damages_target") is the creature that entered
   dealing its power to the one target. The subject is read with its power through the layers and its damage traits,
   so anything that feeds a graveyard ties. The step is refused, and the batch asks, when the subject has left, when
   it has lifelink, infect or wither, when the target is a planeswalker or battle, and when a replacement on the board
   watches damage.
3. **"You may pay {N}. If you do, …".** `FootprintMayPayMana` ("may_pay_mana") comes before the paid step's own
   footprint. The item is optional and decided by its controller (#7821), so it asks beside anything that shows them
   a hidden card. The payment writes every permanent with a mana ability they control, since any may be tapped, and
   emits the events of tapping for and spending mana. Another item ties with it when it spends that player's mana, adds
   mana, puts a permanent under them or untaps their lands (`mayPayConflictLocked`). So two such abilities always ask,
   except two triggers of one ability of one object, which are the same two decisions in either order. A mana ability
   that reads the board ties with any item that changes something. The step is refused when the cost could be paid with
   life, when a mana ability costs more than tapping (a Treasure), when another player's permanent has a mana ability
   anyone may activate, and when a triggered mana ability is on the board. Ward's rule (#8342) is unchanged.
4. **The cards.** `MayPay` with no `Chooser` is the controller's and has a footprint when its branch was registered by
   `MayPayStep(key, step)`. Mentor of the Meek and the fifteen other rows with the same closure and
   `pay-unless/draw-a-card` use it. Copy Catchers' branch is `CreateTokenCopyOfThis`, which declares offspring's
   `FootprintCreateTokenCopyOfSource` (#8488). Both on-disk keys are the ones they had.
5. **Winter keeps asking.** The pick puts any permanent card from the graveyard onto the battlefield, chosen as the
   ability resolves, so a footprint would have to describe whatever that card does. The audit's partners aren't
   described either (Whisperwood Elemental's manifest, Bowie Base One's goad). And a manifest shows its controller a
   hidden card, which can change the pick, so that prompt is right by #7821.

### Tests

- `effects/tests/to/trigger_independence_{demolisher_spawn,pyrogoyf,may_pay}_8508_test.go`: the issue's batches give no
  prompt, and the same batch asked in both orders ends in the same state. Each file holds the batches that must still
  ask: two payments, a draw, a mill, watchers, a Treasure, Mana Flare, K'rrik, a damage doubler, a token entering.
- `trigger_independence_winter_8508_test.go`: Winter beside a mill and beside a manifest still asks.
- `effects/tests/ex/footprint_conformance_test.go`: a case for each new step.

### What a replay showed

18 all-heuristic games on the decks with these cards played to the same results before and after, and asked 81 times
both times. The nine prompts that named Copy Catchers or Demolisher Spawn now give another reason. Three have two or
more Copy Catchers, which should ask. The other six meet a rule this amendment leaves alone: "something in play watches
cards changing zones" (four), a landfall row that declares no entry filter (Hedron Crab), and a record that names a
Swamp the payment could tap. No batch in those games had Pyrogoyf or Mentor of the Meek in it.

**Back-out.** Restoring the closures brings the prompts back.

## Amendment 2026-12-26 (eighty-ninth) — a next-spell promise, and Meren's return by experience (#8581) · Accepted · S75

The data117 audit (#8581) found two closures that `feat/trig85-1` left: Mycosynthwave's "the next spell you cast this
turn has affinity for artifacts" (6 prompts, seed 11710704 r4–8) and Meren of Clan Nel Toth's end-step return (5
prompts beside the monarch's draw, 11710604 r5–10). Each asked "The game can't yet compare X's trigger with the
others".

1. **`FootprintNextSpellPromise`.** `effects.GrantNextSpellPromise` to the item's controller declares it. The promise
   is a player static read only as that player casts a spell (CR 601.2f), and no described step casts one, so the step
   writes nothing, reads nothing and emits nothing. Two promises both apply to the next spell, whichever came first.
2. **`FootprintReturnTargetByExperience`.** `effects.ReturnChosenCardByExperience`, Meren's body, declares it. The
   check reads the controller's experience counters now and describes the chosen card's move where they send it: to
   the battlefield as `FootprintReturnFromGraveyard` does, or to hand as `FootprintReturnToHandTargets`' graveyard
   leg does. Where the card goes is read as the item resolves, so the step records the player's experience as read,
   and another item that emits `EventPlayerCounterPlaced` (any player counter, since that step does not name one, or a
   proliferate) conflicts with it as a condition.

### Tests

- `effects/tests/to/trigger_independence_trig88_8581_test.go`: Mycosynthwave's chaos beside Brazen Dwarf's damage
  gives no prompt, and Meren's return beside the monarch's draw gives none either, whether the card goes to hand (no
  counters) or to the battlefield (three). On the base each asked with the audit's sentence.
- `game/footprint_return_by_experience_test.go`: the return asks beside an experience counter and beside energy, and
  not beside a draw, a life gain or a promise. A promise touches nothing.
- `effects/tests/ex/footprint_conformance_test.go`: `ReturnChosenCardByExperience` both ways, and
  `GrantNextSpellPromise`, with `graveyardTarget` and `promises` probes.

**Back-out.** Dropping the two `Footprint` methods brings the prompts back.

## Amendment 2026-12-27 (ninetieth) — evolve, with a footprint (#8648) · Accepted · S75

The trig94 audit (#8648) found evolve (CR 702.100a) asking beside every other trigger: it is an engine keyword trigger,
and `keyedBodyFootprints` had no entry for its body, so the check couldn't describe it. That was 11 of 217 prompts in 32
games, all from Pollywog Prodigy, each "The game can't yet compare Pollywog Prodigy's trigger with the others". The batches
held a draw, a Treasure, a counter on a third creature, or a second evolver growing off the same creature.

1. **`FootprintEvolve`**, declared for `evolve/grow`. The intervening "if" (CR 603.4) reads both creatures through the
   layers as the item resolves: the one that entered (the item's `Trigger.Object`, live or as it last existed) and the
   item's source. The step reads both and sets `charReads` and `ownReads`. It writes the source while that is on the
   battlefield, puts a +1/+1 counter on it, and emits `EventCounterPlaced` and `EventEvolved` (CR 702.100b).
2. **What still asks.** The object-tie rule asks for another item that changes either creature, for example a pump or a
   counter on the evolver, or a counter on the creature that entered. The same rule asks for two evolve triggers on one
   creature, since each changes what the other compares. `characteristicReadConflict` asks where a static on the board
   reads what another item changes. The prompt stays where `evolve.go` said it must: the order can decide whether the
   counter lands.
3. **A self-only P/T static, for evolve.** Once evolve was described, two evolvers growing off one creature beside Zinnia,
   Valley's Voice asked "can change Zinnia's bonus" (9400304 t12, and 9400306 t6, where two Storm Crows had been
   skipped as identical). Zinnia's +X/+0 changes only Zinnia, and it now declares `StaticAbility.SelfOnly` (#8383's
   flag, held by `TestSelfOnlyStaticsApplyToTheirSourceOnly`). `staticsReadByLocked` leaves a `SelfOnly` layer-7 static
   out of `characteristicReadConflict` only for an item whose every step is `FootprintEvolve`, and only when the
   static's source is neither creature the item reads. Those two creatures are exactly what evolve reads through the
   layers. Every other item weighs the board's statics as before.

### Tests

- `effects/tests/to/trigger_independence_evolve_8648_test.go`. Two evolvers beside Zinnia give no prompt. An evolving
  Zinnia beside another evolver still asks. Three batches give no prompt: evolve beside Elvish
  Visionary's draw, two evolvers growing off one creature entering, and evolve beside Loporrit Scout pumping itself.
  On the base, each asked with the audit's sentence. An evolving Loporrit Scout still asks, because its pump of itself
  can make the comparison fail.
- `effects/tests/ex/footprint_conformance_evolve_8648_test.go` resolves the real item, as a creature enters through
  the entry path, and fails on anything it changes or emits beyond the declaration.

**Back-out.** Dropping the `evolve/grow` entry from `keyedBodyFootprints` brings the prompts back.

## Amendment 2026-12-27 (ninety-first) — two grants of one keyword to one object by one ability (#8674) · Accepted · S75

The fifty-third amendment gave Rapid Augmenter's "it gains haste until end of turn" a footprint,
`FootprintKeywordOnSubject`, a write of the object that entered. A player with two Rapid Augmenters gets two of those
triggers for each creature that enters, both writing that creature, and was asked for an order: "These triggers both
change Spirit" three times in one turn of seed 12240303 (data124). That order can't show.

1. **`sameKeywordOnOneSubject`**, a pair the conflict check skips, beside `sameTapOfOneTarget` (the eighty-fifth
   amendment). Two items are such a pair when they are the same catalog ability, with the same controller, label and
   `Params`, no targets, and the whole footprint of each is one `FootprintKeywordOnSubject` naming the same object: the
   same entering object (snapshot ID and epoch) or, on an attack, the same declared attacker. The sources may differ
   (two Rapid Augmenters).
2. **Why the order can't show.** Each item registers the same until-end-of-turn keyword record on that object, and
   registering one emits nothing. Whichever resolves first, the object ends the batch with the same abilities, and an
   item that finds the object gone does nothing either way.
3. **Why one ability.** Two different grants also commute, but this check does not compare keyword lists, and one
   ability with one label grants one list. Different abilities still tie and ask.
4. **Everything else is as it was.** The skip is for the pair alone. An item that reads or writes the object still ties
   with each grant. A second step or a "you may" keeps the pair out.

No snapshot, wire or closure-field change.

### Tests

- `game/trigger_same_keyword_8674_test.go`: what the pair must share, on an entry and on an attack.
- `effects/tests/to/trigger_independence_double_haste_8674_test.go`: two Rapid Augmenters and one Spirit token give no
  prompt, the Spirit gains haste and each Augmenter gets its counter. On the base it asked. Beside Trostani, Selesnya's
  Voice, which reads the token, the batch still asks.

**Back-out.** Dropping the skip brings the prompt back.

## Amendment 2026-12-27 (ninety-second) — battle cry and melee with footprints, two pumps of one creature, and block assignments (#8683) · Accepted · S75

The trig97 audit (#8683) put pairs of catalog attack and block triggers on four-seat boards and declared the combat.
Battle cry asked beside every other trigger, as "The game can't yet compare Accorder Paladin's trigger with the
others": 9 of its 12 pairs, including two battle cries and battle cry beside exalted or melee. Two attacking bushido
creatures that were blocked asked "Something else in play is keeping track of Numai Outcast".

1. **Battle cry is a step.** `effects.BattleCry` and Hero of Bladehold's battle cry are
   `Do(OtherAttackersGetUntilEOT{Power: 1})`, the step Demolisher Spawn declares (`FootprintPumpOtherAttackers`,
   eighty-eighth amendment). The labels are the ones they had. Syr Joshua and Syr Saxon's granted battle cry pumps
   every attacker but the one that triggered it, not its source, and stays a closure.
2. **Melee is keyed.** `melee/pump` declares `FootprintPumpObject`, as exalted's body does. Its count is read from
   this combat's attack records. No item adds one (a creature put onto the battlefield attacking is no record), and
   a player who leaves the game stays in `Seats`, so the count can't change between two resolutions.
3. **Two pumps of one creature commute.** "A tie on one object asks" now skips an object both items pump when every
   step of each is `FootprintPumpSource`, `FootprintPumpObject` or `FootprintPumpOtherAttackers` (`pumpsCommuteOn`).
   Those steps declare only a pump that is not negative, so each adds a +N/+N in layer 7c, which sums the same in
   either order (CR 613.4c), kills nothing and emits no event. Doubling a power, a counter, a pump of a creature whose
   own statics shape the rules, and an item that does anything else keep the tie. Without this, two battle cries
   with any third attacker, and battle cry beside melee, still asked "These triggers both change …".
4. **A block assignment is no ripple.** `BlockingTarget` and `AlsoBlocking` join the damage records #7455 set aside
   (`recordOnlyCardFields`). They name the attackers a creature blocks, and nothing about them changes between two
   resolutions when an item pumps, counters or moves that attacker. An item that reads who blocks whom declares that
   read itself.

What still asks: battle cry beside tokens that enter attacking (Hero of Bladehold's Soldiers, Adeline, myriad), which
are pumped only if they enter first; annihilator, whose sacrifices keep asking by the owner's decision on #8083;
rampage and flanking, which have no footprint yet.

### Tests

- `effects/tests/to/trigger_order_combat_8683_test.go`: two battle cries with a third attacker, battle cry beside
  melee and beside exalted, and two blocked attackers' pumps (bushido, Viashino Weaponsmith, Tin Street Cadet's
  token) give no prompt, and each creature ends with the power both triggers give it. At a Two-Headed Giant table the
  active seat's two battle cries pump the teammate's attacker, and the team's batch (CR 805.7) asks nothing. Battle
  cry beside Hero of Bladehold or Adeline still asks, the teammate's Adeline included, and the suggestion makes the
  tokens first. On the base every no-prompt case asked.
- `game/trigger_pumps_commute_8683_test.go`: the commute holds only for pump-only items on a creature both pump.
- `game/trigger_footprint_keyed_test.go`: a conformance case for `melee/pump`.

**Back-out.** Restoring the closures, dropping the `melee/pump` row, `pumpsCommuteOn` and the two fields brings the
prompts back.

## Amendment 2026-12-27 (ninety-third) — lifegain payoffs with footprints, and a static that turns on at a count of its own counters (#8709) · Accepted · S75

The trig100 audit (#8709) put pairs of catalog lifegain and drain triggers under one player on four-seat boards, then
had a creature enter, a creature of theirs die, or that player gain 3 life. Entering and dying asked nothing. Gaining
life asked in 33 of 91 pairs, and 12 more beside Heliod, Sun-Crowned. Both orders of every one left the same life totals
and counters.

1. **Enduring Tenacity is Sanguine Bond's row.** `WheneverYouGainLifeTargetOpponentLosesThatMuch`, with the label it had.
   Its closure read the amount off the triggering event; the row freezes it in `Params.Amount` as the item is built.
   `TargetPlayerLosesItemAmount` falls back to the event's amount for an item that froze none, so a Tenacity trigger
   saved before this change still drains what was gained.
2. **Archangel of Thune and Heliod declare their steps.** Archangel's body is `CounterOnEachCreatureYouControl{N: 1}`
   (Cathars' Crusade, forty-first amendment) and Heliod's is `CounterOnChosenTarget` (#8089). Both make the same
   placements as the closures they replace.
3. **A static that turns on at a count of its own counters.** `StaticAbility.WhileOwnCounterAtLeast` refines
   `WhileOwnCounter` (#8616) from "a counter" to "at least N": the static reaches only its source, and only by whether
   that source has N or more counters of the kind. Voice of the Blessed's flying and vigilance (four +1/+1 counters) and
   indestructible (ten) declare it, with `SelfOnly`. `objectInertLocked` already sets such statics aside, so a counter
   on Voice is no longer a write to the rules every item resolves under.
4. **A batch that could carry the count across N keeps asking** (`ownCounterThresholdCrossedLocked`, beside
   `lastCounterTakenLocked`). The count is known only for the permanent's own items whose every step puts counters on
   or takes them off their source, or touches only players. Any other item that changes the permanent, such as
   Archangel's counter on each creature, can change the count by an amount the check doesn't bound, so it keeps the
   prompt. The bound is crossed when the count before the batch and the count after all the known additions (or all the
   known removals) fall on different sides of N.
   `TestWhileOwnCounterStaticsReadOnlyWhetherOneIsThere` now checks each declaration off at N - 1 and at 0, and the
   same at N as at N + 6.

5. **Two +1/+1 counter items on one permanent commute** (`plusCountersCommuteOn`, beside the ninety-second
   amendment's `pumpsCommuteOn`). "A tie on one object asks" now skips an object both items write when every step of
   each is `FootprintCounterOnSource`, `FootprintCounterOnEachCreature` or `FootprintCounterOnTargets` of N +1/+1
   counters. The object ends with the sum in either order, and a +1/+1 counter only raises toughness, so nothing dies
   between them. A rules-bearing object keeps the tie, a threshold static is item 4's, and a trigger on a counter
   being placed is a reactor, read apart. Archangel beside Ajani's Pridemate, Karlov or a second Archangel, and Heliod
   beside Pridemate, asked "These triggers both change Ajani's Pridemate".

What still asks: Archangel beside Voice of the Blessed (item 4), and the 54 lifegain and death-payoff rows the wide pass
found with no footprint, filed as #8726.

No snapshot, wire or closure-field change.

### Tests

- `game/trigger_pumps_commute_8683_test.go`: the counter commute holds only for +1/+1-counter-only items.
- `effects/tests/to/trigger_order_lifegain_8709_test.go`: fourteen pairs (Tenacity, Archangel, Heliod and Voice beside
  Pridemate, Karlov, Sanguine Bond, Blight-Priest, Epicure of Blood, Dina, and two Archangels) give no prompt and leave the life totals and counters
  the printed text gives. On the base each asked. Two Voices give no prompt and get one counter each. Voice at three
  counters beside Pridemate, and Voice beside Archangel, still ask. A Tenacity item with no frozen amount drains 3.

**Back-out.** Restoring the four rows' closures, dropping `WhileOwnCounterAtLeast` from Voice and dropping
`plusCountersCommuteOn` brings the prompts back.

## Amendment 2026-12-27 (ninety-fourth) — a token sized by the graveyards, a self-sacrifice after a mill, and a creature-only leaving filter (#8617) · Accepted · S75

The trig90 audit (#8617) found two rows behind 13 `trigger_order` prompts, most of them with nothing to order. Disa the
Restless' Tarmogoyf token was refused by the token check for its own characteristic-defining ability (6 prompts, 9090403
T8 beside Zulaport Cutthroat's drain). Demonic Covenant's end step was a chain of keyed tails with no footprint (7
prompts, 9090301 T7 and T11 beside Athreos, Shroud-Veiled). Two things in Athreos kept that second pair asking as well:
its coin counter was a closure, and its "whenever a creature with a coin counter on it dies or is put into exile" watches
every permanent that leaves, which the Covenant's sacrifice of itself is.

1. **`StaticAbility.GraveyardCDA`** declares a layer-7a characteristic-defining ability that sets its own source's power
   and toughness from the cards in graveyards and nothing else, never with a toughness below 1. The Tarmogoyf token
   declares it. `tokenTemplateInert` sets such statics aside: a CDA affects no other object (CR 604.3a), so the token
   changes nothing another item resolves under. Its power is still unknown to an entry filter
   (`EntryWatch.MinPower`, Garruk's Uprising), and a board condition still conflicts with any token's entry, so an item
   that reads the token's power asks as before.
2. **The one way its size shows.** The token reads graveyards for as long as it exists, so a mill before or after it
   leaves the same token, unless something lowers its toughness: under -1/-1 it dies as it enters while the graveyards
   are empty (CR 704.5f) and survives once a card is there. So beside an item that can change a graveyard, the batch asks
   when a permanent or an emblem has a layer-7 static, a copy effect or an ability removal that could reach an entering
   token (`enteringToughnessStaticLocked`). The prompt says so in its own sentence. A token adder that adds such a token
   is not read past (`addedTokenInert`), since no item records it.
3. **`FootprintSacrificeSource`** ("sacrifice_source"): the item's controller may have to sacrifice its source, declared
   as if it always happens. It writes the source while that player controls it, touches its owner's graveyard, and emits
   what `FootprintSacrificeTargets` does.
4. **`effects.CreateTokenThenMillMaySacrificeThis`** is Demonic Covenant's end step: the token, `FootprintMill` and
   `FootprintSacrificeSource`. The mill and the check over the milled cards stay the card's own tails, under their
   on-disk keys. An item that touches that library or reads that graveyard ties with the mill.
5. **`TriggeredAbility.LeaveWatch`** (`Creature`) declares a row that sees only creatures leaving the battlefield. The
   check sets it aside when leaving is the only kind it watches that the batch causes, and nothing the batch can take off
   the battlefield is a creature. Only `FootprintSacrificeSource` says that so far, for a source that is not a creature
   on a board where no static could make it one. Every other step that takes a permanent off the battlefield still counts
   as taking a creature, and so does a batch of mana taxes, whose payer can sacrifice one for mana. Athreos' second row
   declares it (`effects.WatchingCreaturesLeave`), and its coin counter is now `CounterOnChosenTarget`.

Demonic Covenant beside Spirit-Sister's Call still asks: the Call returns a card from the graveyard the mill fills. The
other rows that watch creatures die do not declare the filter yet, so the Covenant beside one of them on the board still
asks.

### Tests

- `trigger_independence_token_cda_8617_test.go`: every `GraveyardCDA` static applies to its source alone, reads
  graveyards alone and keeps toughness at 1 or more; Disa beside Zulaport Cutthroat gives no prompt (it asked on
  develop); Disa beside Garruk's Uprising, or beside an "if" that reads the token's power, still asks; a graveyard-sized
  token beside a mill asks only with a static that shrinks it.
- `trigger_independence_covenant_8617_test.go`: the Covenant's footprint; every `LeaveWatch` row matches no noncreature
  leaving; the Covenant beside Athreos gives no prompt whether or not it is sacrificed (it asked on develop); an animated
  Covenant, a draw from its controller's library, an "if" over their graveyard, and Spirit-Sister's Call still ask.
- `trigger_tax_batch_7755_test.go`: a batch of taxes whose payer has Ashnod's Altar still asks beside Athreos.
- `footprint_conformance_test.go`'s `CreateTokenThenMillMaySacrificeThis` case, with a tail that always sacrifices.

**Back-out.** Dropping the two declarations and restoring the closures brings the prompts back.

## Amendment 2026-12-27 (ninety-fifth) — six end-step rows with footprints, and six that keep asking (#8741) · Accepted · S75

The trig105 audit (#8741) paired the end-step cards in the arena's decks and found twelve rows with no footprint, so a
batch with any of them asked for an order whatever sat beside it. Six now declare one.

1. **The six rows.** Each does what its closure did, under the label it had.
   - Wilderness Reclamation: `UntapLandsYouControl` (the Sword of Feast and Famine step).
   - Xolatoyac, the Smiling Flood: `UntapCounteredPermanentsYouControl`, a new kind (`untap_countered_you_control`).
   - Gadrak, the Crown-Scourge: `CreateTokensForEachNontokenDeathThisTurn`, a token step whose count is the turn's
     tally of nontoken creatures that died (`AmountFromNontokenDeaths`).
   - Spawnbed Protector: `ReturnChosenGraveyardCardsToHand`, then `CreateToken`.
   - Primordial Mist: `Manifest` declares a new kind (`manifest`) for the item's own controller.
   - Betor, Ancestor's Voice: `CountersForLifeGainedOnClause`, a counter step whose number is the life its controller
     gained this turn (`AmountFromLifeGained`), then `ReanimateClause`.
2. **An untap writes only what is tapped.** Both untaps read every permanent in their set and write the tapped ones,
   since an untapped permanent can't be untapped (CR 701.26b). Two untaps of one permanent commute (`untapsOnly`): the
   second finds it untapped. An untap beside a tap of the same permanent still asks.
3. **What the counts read.** A counter put on a permanent of the controller's that had none, or an entry that could
   come in tapped with one, can grow Xolatoyac's set, so that pair asks. Gadrak's count asks beside anything that takes
   a permanent off the battlefield, or puts a creature card onto it while a static changes power and toughness. Betor's
   number asks beside a life gain, and is a gain read even when nothing has been gained yet.
4. **A manifest is a library read, a face-down entry and a card seen.** It asks beside a draw or a mill, beside
   anything that reads or changes each creature, and beside a "you may" decided later.
5. **A step that needs a target needs a target clause.** `FootprintReturnToHandTargets` and
   `FootprintReturnFromGraveyard` join the steps `FootprintOfRow` refuses on a row that declares none.

**Six rows keep asking, on purpose.** Each has a player decide something as it resolves, off a board, a hand or a mana
pool that the other items can change:

| row | what is decided as it resolves |
|---|---|
| Killer Service | whether to pay {2}, and which token to sacrifice |
| Chimil, the Inner Sun | whether to cast the discovered card, which can do anything |
| Fandaniel, Telophoroi Ascian | each opponent sacrifices a nontoken creature or loses life counted off your graveyard |
| Promise of Aclazotz | which creature to sacrifice, then which token to copy |
| Kynaios and Tiro of Meletis | each player may put a land onto the battlefield |
| Ziatora, the Incinerator | which creature to sacrifice, then a reflexive trigger's target |

**Measured.** A throwaway probe put each pair of the arena decks' end-step cards on two boards, one with tapped lands,
counters, graveyard cards, deaths and life gained, one bare, and played both orders of every two-item prompt. Over the
1,569 settled boards the prompts fell from 726 to 644. All 82 that went left the same board either way, none was added,
and no pair whose orders were both played out and differed went unasked. This is not the audit's own probe, so its
numbers don't compare with the 236 there. What still asks and leaves the same board is a row with no footprint (the six
above, or one outside this issue such as Duplicity or Tombstone Stairwell), an "if" read again as it resolves (Jadar), a
proliferate (Atraxa), a "you may" beside a card seen, or two items on one library or graveyard.

No snapshot, wire or closure-field change.

### Tests

- `game/trigger_end_step_8741_test.go`: what each new step reads and writes, and what each asks beside.
- `effects/tests/to/trigger_independence_end_step_8741_test.go`: each row's steps; eight pairs that give no prompt and
  do both things; Betor beside Spawnbed Protector, and Xolatoyac beside Atraxa, which still ask.
- `effects/tests/ex/footprint_conformance_test.go`: a case for each new step and for `Manifest`.

**Back-out.** Restoring the five closures and dropping `Manifest.Footprint` brings the prompts back.

## Amendment 2026-12-27 (ninety-sixth) — fourteen combat-damage triggers: eleven with footprints, three that keep asking (#8742) · Accepted · S75

The trig105 audit (#8742) paired combat-damage creatures from the arena's decks and found fourteen rows that were still
closures, so every batch with one asked. Eleven now declare what they do. Three keep asking on purpose. Who was hit, by
what and for how much is read off the item's triggering damage event, which is fixed before the batch exists.

### On the board and on life totals

1. **Mist-Syndicate Naga, Giant Adephage.** The row is `Do(CreateTokenCopyOfThis{})`, as Copy Catchers' is. The copy's
   own trigger watches only combat damage (`DamageWatch.CombatOnly`), and no item deals combat damage, so the copy no
   longer counts as watching a batch that deals damage. A token copy of the source now counts as revealing and deciding
   nothing, and the steps of the copy's "When this enters" rows are read in its place, as a copied spell's are. A
   legendary source is refused: its copy would meet the legend rule.
2. **Cazur, Ruthless Stalker.** `FootprintCounterOnDamager` reads and writes the creature that dealt the damage. An
   item that only reads that creature (its own damage, its own copy) still ties with it and asks. Beside another item
   that only puts +1/+1 counters on it, it commutes, as the ninety-third amendment's item 5 has it.
3. **Hydra Omnivore** and the three cards that share its helper. `FootprintDamageOtherOpponents` is the damage step for
   the event's amount, at every opponent but the one hit. A source with lifelink, infect, wither or toxic is refused,
   as in every damage step, and a replacement of damage is the reactor rule's.
4. **Shredder, Shadow Master** and the cards with the same combat-damage closure (Unstoppable Slasher, Virtus the
   Veiled, Ebonblade Reaper, Radioactive Man, Scytheclaw). `FootprintDamagedPlayerLosesHalfLife` reads that player's
   life total as it resolves. Any other item that changes it, up or down, makes the batch ask, a second halving
   included. It is refused where players share a life total.
5. **Hellkite Tyrant.** `FootprintGainControlOfDamagedPlayersArtifacts` writes each artifact that player controls, and
   describes each as arriving under its new controller, so a count of their creatures or lands, or a cost they may pay,
   sees it. An item that could add an artifact to that player's side conflicts. The step is refused, and the batch asks,
   for a legendary artifact, one with a triggered ability (it would watch for its new controller), one whose
   definition does more than make mana, activate, or hold a static or a replacement (a revealed library would be another
   player's), one that is face down, a Ring-bearer, a planeswalker or a battle, and on a board with a static that sets
   card types, copiable values or control. An artifact with a static or a replacement changes the rules, so it asks. An
   item that reads abilities or a target's legality also asks while a static on the board could change them. While a
   static sets power or toughness, a creature can die of the change of sides, so what watches a death asks.
6. **Mari, the Killing Quill.** `FootprintRemoveCounterFromDamagedPlayersExile`, then a draw and two Treasures. It is
   described only while that player owns an exiled card with a hit counter. The row is optional and draws, so beside
   another draw or another "you may" it still asks (#7821).

The prompt's sentence for points 4 and 5 is new: "Shredder, Shadow Master's trigger counts a life total as it resolves,
and another of these triggers can change it."

### On a library, a hand or exile

7. **Fallen Shinobi** ("that player exiles the top two cards of their library … you may play those cards") is
   `FootprintDamagedPlayerExilesTop`, Gonti's step, with two cards face up. The permission is not a cast while the
   trigger resolves.
8. **Nashi, Moon Sage's Scion** is `FootprintExileTopEachPlayer`: the same step for every player still in the game,
   so it ties with a draw, a mill or a scry of any player's library.
9. **Dragonlord Ojutai** is `FootprintDigToHand`: its controller's library is touched beyond a draw, one card goes to
   their hand, and that card is picked as the trigger resolves. Another item that shows a hidden card can change the
   pick, so it asks as a "you may" does (#7821). The prompt says "Dragonlord Ojutai's pick is made as it resolves …".
10. **Higure, the Still Wind** is `FootprintMaySearchToHand`: the same, with a search, a reveal and a shuffle, each of
    which a watcher sees. It is refused while a permanent takes over, narrows or stops searches (Opposition Agent,
    Aven Mindcensor, Leonin Arbiter, Stranglehold, Ashiok). It is refused too while its controller's hand or library
    holds a card they could cast while searching (Panglacial Wurm). The two zones are read together, so the prompt
    says nothing about which of them holds the card.
11. **Moon-Circuit Hacker** is `FootprintMayDrawDiscardUnlessEntered`. A Hacker that entered this turn stays one that
    entered this turn, so the row is then read as "you may draw a card", and beside Ninja of the Deep Hours it is the
    same two decisions in either order. Otherwise the player also discards: the source is read, and the discard is read
    only while every card in the player's hand and library is one a discard just puts into the graveyard
    (`discardPoolInertLocked`).

Points 7 to 11 all count as showing a hidden card, so a "you may" beside one still asks: Fallen Shinobi beside Ninja of
the Deep Hours does, since the exiled cards are seen before the draw is decided.

### What still asks, on purpose

- **Bismuth Mindrender** and **Silent-Blade Oni** let their controller cast a spell while the trigger resolves
  (CR 608.2g). That spell goes on the stack above the triggers still waiting and can do anything to them.
- **Rampant Frogantua** mills, then puts any number of the milled lands onto the battlefield together.
  `FootprintPutLandFromHand` reads one land. Several can see each other enter, each can trigger, and any milled card
  can trigger from the graveyard, so the step can't be described exactly.

**Measured.** A probe attacked with each pair of 55 combat-damage creatures from those decks and played every order of a
batch of up to four items. Over 1,540 pairs, 1,465 of which reached damage, the prompts fell from 779 to 584. No pair
asks that didn't before, and all 77 whose orders ended differently still ask. Of the 195 that went, 186 ended alike in
every order, and nine had more than four items and were not played out. The audit's own probe counted 356 of 541, over
other pairs, so the numbers don't compare. What still asks and ends alike is mostly rows outside this issue.

No snapshot, wire or closure-field change, and what each card does is the same. Moon-Circuit Hacker's
on-disk answer key keeps its name.

### Tests

- `effects/tests/to/trigger_independence_combat_hits_8742_test.go`: batches of each row with no prompt, whose two orders
  end alike when asked for, batches that must still ask, and Naga copied from the graveyard. On the base every no-prompt
  batch asked.
- `game/combat_hit_footprints_test.go`: what conflicts with the artifact set and with the halved life total.
- `effects/tests/to/trigger_independence_library_rows_8742_test.go`: each of the five beside a counter and beside a
  token gives no prompt, and asked in both orders it ends in the same state. Without the footprints each asks. Beside
  a draw, scry, mill, exile, search, shuffle, discard or exile watcher, and with a taken-over search, Panglacial Wurm
  or a madness card, they still ask. The three rows left asking are pinned.
- `effects/tests/ex/footprint_conformance_test.go`: a case for each step, the Hacker's both ways.

**Back-out.** Restoring the closures brings the prompts back.

## Amendment 2026-12-27 (ninety-seventh) — an energy payment, and a token copy of a target, with footprints (#8489) · Accepted · S75

The trig74 audit (#8489) found Aetherstorm Roc's "Whenever this creature attacks, you may pay {E}{E}. If you do, …" and
Satya, Aetherflux Genius's "create a tapped and attacking token that's a copy of up to one other target nontoken
creature you control. You get {E}{E}" asking "The game can't yet compare X's trigger with the others" beside Goldspan
Dragon's Treasure and Aethergeode Miner's {E}{E}, where no order can show (seeds 7474004 t5, t8, t9, t10; 7474005 t6;
7474007 t5). Both were closures.

The Roc's "If you do" is one resolution (CR 118.12), not a reflexive "when you do" (CR 603.12): its target is chosen as
the trigger is put on the stack (CR 603.3d). So the described reflexive item the eighty-second amendment left for #8489
isn't needed here. It is still what Aurora Shifter's "When you do" would need, and that row stays undescribed.

1. **`FootprintPayEnergy`** ("pay_energy", N, `Paid`): the controller may pay N {E} as the item resolves, and `Paid`
   is what follows, read as if it always happens. A payment reads and changes its payer's energy, `FootprintEnergy`
   changes its controller's, and an item that may pay beside another that pays or changes the same player's energy asks
   with a new reason, `energy` ("One of these triggers asks you to pay {E}, and another changes how much {E} you
   have"): whether the payment can be made depends on the order (CR 118.3). Two payments by one player ask even when
   there is energy for both. The question is a "you may" like any other (#7821), so another item that could show the
   payer a hidden card keeps the prompt. A row a draw or a life gain would induce (#8152, #8553, #8580) is not read
   when it holds a payment.
2. **How a card declares it.** `effects.EnergyPaidSteps(key, steps…)` is `EnergyPaid` for a paid half written as
   primitives, and `MayPayEnergy` declares those steps. `EnergyPaid` with a closure declares nothing, as before. The
   on-disk keys are unchanged. Besides the Roc, the two shared halves are written this way: "put a +1/+1 counter on it"
   (the Thriving cycle, Scrapper Champion, Overclocked Electromancer) and "create a 1/1 Servo" (Aether Chaser's cycle).
3. **`FootprintCreateTokenCopyOfTarget`** ("create_token_copy_of_target"): the copy is read as the sixty-fourth
   amendment reads offspring's, off the target's copiable values, and enters attacking (#8537). With no target, or one
   that has left, no token is made. A target with printed toughness 0 or less is refused, since its copy dies as it
   enters (CR 704.5f). The step says whether the copy's own "When this enters" could show a hidden card, so a copy that
   doesn't is no reason to hold back a "you may" beside it. The delayed sacrifice Satya schedules is not a step: it
   changes only the table of waiting triggers, as Agyrem's does.
4. **What a copied permanent may carry** (both token-copy steps). A static that only gives permanents mana or activated
   abilities is allowed: Goldspan Dragon's "Treasures you control have …", which all of the audited copies brought. No
   resolving item uses such an ability; it can reach a target's legality or a condition through the layers, so the item
   counts as one that changes those (`pumpRules`). A **legendary** original is now refused, for offspring too: the
   legend rule makes its controller put one of the two into a graveyard (CR 704.5j), which the step did not declare.
5. **The legacy "the goad ends" trigger follows nothing.** Seed 7474004 t9 still asked because the creature the Roc
   would tap had been goaded, and the delayed trigger kept for binaries from before #1598 lists it. That trigger does
   nothing in this one (`EndsOnlyExpiredGoads`), so it no longer counts as a record that follows the creature.

### Tests

- `trigger_independence_energy_8489_test.go`: one, two and three Dragons beside the Roc, and Satya's copy of the Dragon
  beside its Treasure with and without the Miner, give no prompt and resolve as printed; so does the Roc's
  tap of a goaded creature. The Roc beside the Miner's or Satya's {E}{E}, two Thriving Rhinos, a payment beside a draw,
  and Satya's copy of Blade Splicer, a legend or a 0/0 still ask.
- `footprint_conformance_test.go`: `MayPayEnergy` (paid), `TapChosenTarget` and `AttackingCopyOfTargetAndEnergy`.

**Back-out.** `EnergyPaid` with a closure and a hand-written Satya effect bring the prompts back.

## Amendment 2026-12-27 (ninety-eighth) — a next-spell promise leaves the board readable (#8579) · Accepted · S75

The trig84 audit had two prompts in seed 8480208 that said "Something in play could change how these triggers resolve"
and named no card. Replayed on the audit's commit (`de9ffbc72`) under all 24 seatings of the four mkc decks, one seating
gives the audit's prompts: `mkc-blame-game, mkc-deep-clue-sea, mkc-revenant-recon, mkc-deadly-disguise`. It also gives
8480204's Warmonger prompts at t10 to t12. The cause was one `PlayerStatic`: Panoptic Projektor's "The next face-down
creature spell you cast this turn costs {3} less to cast", which the twelfth amendment left opaque without arguing it.

1. **`playerStaticReadable`** also reads past a static whose statement is a next-spell promise (`NextSpell`), whatever
   riders it carries.
2. **The argument** is the twelfth amendment's. Every reader of a promise runs as its player casts a spell: when it may
   be cast, what it costs, what may pay for it, and the marks put on it as the promise is spent (CR 601). No step in
   the footprint vocabulary casts a spell, so an item that casts one as it resolves is undescribed and asks for that.
3. **Still opaque:** a promise beside any other statement the check can't read, on the same static or another one.

No snapshot, wire or closure-field change.

### Tests

- `trigger_independence_player_static_test.go`: Phyrexian Arena beside Bitterblossom gives no prompt under an opponent's
  promise, for Projektor's and for one with other riders. Beside a granted hexproof it still asks.
- `trigger_independence_warmonger_8579_test.go`: three attackers under Frontier Warmonger beside Captain Lannery Storm's
  Treasure, after a real Panoptic Projektor activation, give no prompt.
- Seed 8480208 on `3c55b1051`: 4 "Something in play" prompts before, 0 after. Two of those batches no longer ask. The two
  with Warmonger still ask for another reason: "Something else in play is keeping track of Mirko", not examined here.

**Back-out.** Dropping `NextSpell` from `playerStaticReadable` brings the prompts back.

## Amendment 2026-12-27 (ninety-ninth) — a keyword grant beside steps that read no keyword (#8089, #8488) · Accepted · S83

Two batches asked for an order that cannot show. Ten Wizards Mountain's chaos roll puts "a +1/+1 counter on up to one
target creature" beside "creatures you control gain flying until end of turn", which had no footprint (#8089). Offspring's
token copy of Blade Splicer ("Golems you control have first strike") or Thopter Engineer ("artifact creatures you control
have haste") stood beside the creature's own enters trigger, and a copy that brings any static was refused (#8488).

A keyword grant commutes with another item when the other neither reads a keyword nor changes who receives the grant.
A prompt wrongly skipped takes a choice away and one wrongly shown is only an annoyance, so both halves are allow-lists,
and whatever is on none of them asks.

1. **The keywords** (`combatOnlyGrantKeywords`): flying, reach, menace, vigilance, trample, first strike, double strike,
   haste. The engine reads them for attacking, blocking, combat damage and summoning sickness, none of which happens while
   a batch resolves. Left out: deathtouch, lifelink, infect, wither and toxic (a step's damage), indestructible
   (destruction, state-based actions), hexproof, shroud, protection and ward (targets), persist, undying and every other
   triggered keyword, and changeling and devoid (types, colours).
2. **The until-end-of-turn grant** is `FootprintKeywordsOnYourCreatures`, declared by `CreaturesYouControlGainUntilEOT`.
   Its set is locked in as it resolves (CR 611.2c), so it reads the set of creatures its controller controls, and a
   creature token entering under that player asks. It writes each member, but that is no tie with steps that only put
   +1/+1 counters, pump without lowering, or grant more keywords (`keywordTieSteps`).
3. **The static that arrives with a token copy** is never locked in: it covers what entered before it and after it, so a
   creature token beside it does not ask. `arrivingKeywordStatics` allows only layer-6 grants of the listed keywords
   that declare `KeywordBlind`. Flying is not allowed there, because a creature that has flying as it enters is tallied
   for the turn (`TurnTally.EnteredFliers`), and that depends on the order.
4. **The other items** (`keywordBlindSteps`) may gain or lose life by a fixed amount, draw, scry, get energy, create
   tokens, investigate, take the monarchy, or do what item 2 allows. A step not listed asks: damage, destroy, exile, tap,
   untap, mill, -1/-1 and keyword counters, an intervening "if", a second token copy that brings a static. So does
   an item the check itself added for a draw or life watcher. The eighty-fifth amendment's skip is between two taps of one
   target; it does not reach a grant beside them, because this check runs first and a tap is not on the list. A card target
   must come from one clause that declares `TargetSpec.KeywordBlind`, because "target creature without flying" is checked
   again on resolution (CR 608.2b). The steps of the eighty-sixth and eighty-seventh amendments (a counter taken off, a
   copied spell, Uro's sacrifice and land drop, Clavileño's Demon) are not on the list either,
   nor are evolve and a keyword on the entering object (the ninetieth and ninety-first).
5. **The board** (`keywordReaderLocked`): every continuous effect of the layer pass must be known to read no keyword. A
   static says so with `StaticAbility.KeywordBlind`; `effects.FileDef` sets it on what the shared constructors built, by
   the code of both closures, so a card file that swaps one loses it. "Loses all abilities", "can't have", granted
   abilities, a replacement, any Aura on a permanent, and scoped records outside `keywordBlindModKinds` ask. Beside an
   until-end-of-turn grant, so does any effect in layers 1 to 4 except one that only adds subtypes, since it could change
   who is a creature or who controls it.
6. **A player who could leave the game** asks, because permanents and control effects leave with them (CR 800.4a).
7. **Printed offspring** (`OffspringToken`) now has a footprint, `OffspringCopyOfThis`. It is marked `OnlyIfCast`: the
   token copy carries the row, but was not cast, so the row never fires for it.
8. **A legendary offspring source now asks.** The token is legendary too, so the legend rule (CR 704.5j) takes one of the
   two between the resolutions. The step never declared that and the prompt was skipped, so this case is stricter than it
   was.
9. **A copied creature spell gets neither allowance.** Salinae's copy (the eighty-sixth amendment) is read by the same
   `addTokenCopyLocked`, but only a token copy of the source passes `tokenOfSource`. A copy of a spell copies whether its
   offspring cost was paid, so there an `OnlyIfCast` row can fire, and the row is refused as before. A copied spell that
   brings a keyword static is refused too: nothing has shown it sound. Item 8 is in the source's own path, so Salinae
   keeps the legend rule the eighty-sixth amendment gave it.
10. **Arixmethes' static** declares `WhileOwnCounter`, which says nothing about keywords and is not read here: it changes
    types, so beside an until-end-of-turn grant it asks, and a token copy may not bring one.

`KeywordBlind`, `Keywords` and `OnlyIfCast` are catalog declarations, not game state: no snapshot, wire or
closure-field change. Undercity Reaches, the suspend tick that removes the last counter, Takenuma, Golden City, Lorwyn
Arena and Isle of Vesuva are not covered here.

### Tests

- `effects/tests/to/trigger_independence_keyword_grant_8089_test.go`: the grant beside one probe trigger or board at a
  time. Each case that no longer asks is played three times (skipped, the offered order, the reverse) and must end in
  one game. The cases that still ask include three whose two orders are shown to end differently.
- `effects/tests/to/trigger_independence_keyword_grant_guards_8089_test.go`: each refusal on its own, held to the reason
  the prompt gives.
- `effects/tests/to/trigger_independence_keyword_grant_newer_steps_8089_test.go`: the grant beside each step of the
  eighty-sixth and eighty-seventh amendments, and beside Arixmethes; Salinae's copy of Blade Splicer and of a creature
  that prints offspring still asks, and a paid one's copy does make an offspring token of its own.
- `effects/tests/to/trigger_independence_offspring_8488_test.go`: the same comparison for Blade Splicer, Thopter
  Engineer, a printed offspring creature, and printed and granted offspring together; copies and boards that still ask.
- `effects/tests/p/planes_f003_test.go`: Ten Wizards Mountain's chaos roll, targeting a creature that gains flying and one
  that does not.
- `effects/tests/i/keyword_blind_test.go` holds every `KeywordBlind` declaration in the catalog to a board where every
  permanent gains the listed keywords, and shows that wrong declarations are caught. `footprint_conformance_test.go` has a
  case for each new primitive.

**Back-out.** Dropping `CreaturesYouControlGainUntilEOT`'s `Footprint` and the `arrivingKeywordStatics` branch brings the
prompts back.

## Amendment 2026-12-27 (hundredth) — a token copy's command-zone row (#8616) · Accepted · S75

The eighty-sixth amendment reads Salinae's copy, and offspring's, as the token it becomes (`addTokenCopyLocked`), and
refuses a copy with a row it can't read. The Noble Serpent's first-upkeep mill triggers only while it is in its owner's
command zone (`Zones: [ZoneCommand]`), so Salinae's copy of it beside Arixmethes asked "The game can't yet compare
Salinae's trigger". A token is created on the battlefield and can't move again once it has left (CR 111.8), and the only
cards the engine sends to the command zone are commanders and Attraction cards (CR 717.6). A copy is neither, so that row never
triggers for the token. **`commandZoneOnlyRow`** (`token_copy_command_rows.go`) now lets the check read past a row whose
`Zones` name the command zone and no other zone. The copy's other rows are read as before: The Noble Serpent's end-step
return watches its step from the battlefield.

Casting each of the 39 creatures and artifacts of `preview-nauctis-sea-monsters` beside Salinae and an Arixmethes with four
counters: 17 asked on develop `405d94044`, and 16 ask now. The Noble Serpent is the one that went.

### Tests

- `TestSalinaesCopyOfACommandZoneRowBesideArixmethesDoesNotAsk` (`tests/to`): no prompt, one Serpent left after the legend
  rule, three slumber counters. It fails with the case switched off.
- `TestCommandZoneOnlyRow` (`game`).

**Back-out.** Dropping the case brings the prompt back.

## Amendment 2026-12-27 (hundred and first) — what a cast trigger does, read off its spell (#8833, #8838) · Accepted · S75

A sweep of every "whenever you cast a spell" row (#8833) found that most were still closures, so any two of them asked
for an order, however plain. This amendment adds the steps they needed and converts the rows whose effect the steps
describe exactly. The rest keep asking.

1. **Amounts off the spell.** `ByCast{Amount, Make}` reads one number as the trigger resolves: the spell's mana value,
   its number of colors, or how many spells (or noncreature spells) you or its caster have cast this turn. No described
   step casts a spell or changes one on the stack, and a spell that has left is read as it last existed there
   (CR 608.2h), so the number is the same in every order. The step is described with that number, and not at all when
   it is 0. `TriggeringSpellMVAtLeast{N}` is the same reading as a condition.
2. **The caster.** `DamageTheCaster`, `TheCasterLosesLife` and `TheCasterDraws` act on the player who cast the spell.
3. **Chosen targets.** Pump, keyword, restriction, tap, untap, "tap or untap", lose all abilities, type counters, damage
   and return to hand, each read against the targets the item has already chosen. Damage describes a death only when it
   can kill. A row must declare its target clause.
4. **The source.** Sacrifice, return to hand and tap of the item's own source, and removing a -1/-1 counter from it.
   Fixed damage from a source is not affected by a pump, a +1/+1 counter or a keyword damage doesn't read on that
   source, so those pairs no longer ask. Lifelink, deathtouch, infect, wither and toxic still do.
5. **Loot, and untapping your nonland permanents** (Paradox Engine).
6. **#8838.** Deeproot Waters' token, Hakbal's explore and its "put a land from your hand or draw", and the rows beside
   them (Skysovereign, Merrow Reejerey, Warkite Marauder, Xolatoyac's attack row, Omo) use these steps. Hakbal beside
   Svyelun and Deeproot Waters beside Defiler of Vigor still ask, because there the order matters.

### What changed in play

- A spell countered in response keeps the X it was cast with for Manaplasm, Geometric Nexus, Endrek Sahr, Shark
  Typhoon, Metallurgic Summonings, Prismari Apprentice, and Dancing from Dark to Dawn (CR 608.2h). They read it as 0.
- "For each of that spell's colors" (Ramos, Ancient Cornucopia) reads the color the spell has now, not its printed one.
- "Tap it, and it doesn't untap" names the player who tapped it, so Icewrought Sentry and Solitary Sanctuary see it.
- Jalira's Showroom waits for its draw to finish before the discard, and its prompt names the card.

### What still asks, on purpose

Rows that copy, counter or change a spell, cast one for free, dig through or search a library, or make a choice as they
resolve; rows whose step would be refused anyway (a lifelink source, a type-changing static); and rows that each need a
step of their own. #8833 lists them. Team pumps wait for #8757 and #8852, and self keyword grants for
`FootprintKeywordOnSource`.

**Measured.** A probe put each of 1,672 cards with a cast trigger beside Young Pyromancer (a sorcery is cast) and beside
Beast Whisperer (a creature is cast), and played both orders. Over 3,344 boards the prompts fell from 458 to 360. No
board asks that didn't before, no skipped prompt had orders that ended differently, and the four whose orders do
differ still ask.

No snapshot, wire or closure-field change; on-disk answer keys keep their names.

### Tests

- `effects/tests/to/trigger_independence_cast_8833*_test.go`: each converted row beside a quiet trigger gives no prompt,
  pairs whose order matters still ask, and what each row does is checked.
- `game/cast_amount_footprint_test.go`: the amounts, and when a changed source spares fixed damage.
- `effects/tests/ex/footprint_conformance_test.go`: a case for each step.

## Amendment 2026-12-27 (hundred and second) — counters far below a threshold, and +1/+1 counters beside pumps and fixed damage (#8723, #8722) · Accepted · S75

The trig101 audit put each "whenever a creature enters" catalog card beside eight common entry payoffs. Beside Soul
Warden, Cathars' Crusade and the rest, a +1/+1 counter on Pelt Collector or Skyknight Squire read as a change to the
rules (20 prompts), and Crusade's counter tied with another counter, a pump, or printed damage from the creature it
also reached (22). Both orders of each left the same game.

1. **Pelt Collector and Skyknight Squire declare their three-counter statics** with the ninety-third amendment's
   `WhileOwnCounterAtLeast` (and `SelfOnly`). A counter on either is no longer a write to the rules while the batch
   can't take it to three.
2. **The threshold bound counts another item's known counters** (`countersAddedTo`). An item that isn't the
   permanent's own, whose every step puts N counters on its source or on each creature its controller controls,
   touches only players, or is an intervening "if", adds at most those N. Crusade's counter on Squire at 0 keeps it
   below three; at 1 it doesn't. An intervening "if" only stops an item, so it stays a bound. Any other step that can
   reach the permanent still keeps the prompt. This also settles the ninety-third amendment's Archangel of Thune
   beside Voice of the Blessed: from no counters the batch reaches two of four and no longer asks; from two it still
   does, which `TestArchangelOfThuneBesideVoiceStillAsks` now checks.
3. **A replacement that adds counters keeps the prompt** (`counterPlacementReplacedLocked`, the read
   `minusCountersSpareLocked` already made): under Hardened Scales or Doubling Season a counter can be more than its
   step says, so a permanent below its count that the batch touches asks.
4. **A pump and a +1/+1 counter commute on one creature** (`ptAddsCommuteOn`, beside `pumpsCommuteOn` and
   `plusCountersCommuteOn`). Each item's steps are pumps of `pumpOnlySteps`, N +1/+1 counters on its source, each
   creature, its target or the entering creature, and steps that touch only players (a draw, a printed gain or loss
   of life). Both add in layer 7c (CR 613.4c). Griffin Protector, Beast-Kin Ranger and The Great Henge beside Crusade
   no longer ask.
5. **Printed player damage doesn't read a counter on its source** (`ptAddBesideFixedDamageLocked`). When one item only
   adds to a creature's power and toughness (item 4) and the other only deals printed damage to players from that
   creature, they don't tie on it: the damage reads its source's abilities, not its power. While a static on the
   board could grant a damage-relevant keyword (`traitStaticInPlayLocked`), the tie stays. Witty Roastmaster and
   Agate Instigator beside Crusade no longer ask.

Still asks: Marauding Raptor's damage to the entering creature beside Crusade (the counter decides whether it
lives), a count the batch can carry across its threshold, and Roastmaster beside Crusade under Syphon Sliver.

## Amendment 2026-12-27 (hundred and third) — a keyword its source gains or loses, with a footprint (#8724, #8726) · Accepted · S75

The trig101 audit (#8724) put each catalog landfall card beside 17 common ones and played a Forest. A row whose whole
effect is "this creature gains <keyword> until end of turn" was a closure, so it asked "The game can't yet compare
Snapping Creeper's trigger with the others" beside every partner.

1. **`FootprintKeywordOnSource`** ("keyword_on_source"): the item's source gains or loses keywords until end of turn,
   a layer-6 record pinned to it (CR 613.1f), if it is still on the battlefield. Its access is
   `FootprintRestrictSource`'s (the eightieth amendment): the source is read, and written while it is on the
   battlefield. Registering the record emits no event. So anything that reads or writes the source ties with it, a
   static that reads characteristics sees the write, and a board-reading condition sees it as it sees any write.
2. **`effects.ThisKeywordsUntilEOT{Keywords, Lose, Label}`** is the Do step that declares it. It does what the
   closures `ThisGainsKeywordUntilEndOfTurn` and `ThisLosesKeywordUntilEndOfTurn` did, and does nothing once the
   source has left the battlefield or come back as a new object (CR 400.7), as Nirkana Assassin's closure did. Snapping Creeper, Fledgling Griffin, Geyser Glider, Belligerent Whiptail,
   Surrakar Marauder and Shoal Serpent ("loses defender") use it for their landfall rows, and Baloth Woodcrasher's
   "+4/+4 and trample" is `Do(ThisGetsUntilEOT, ThisKeywordsUntilEOT)`. Three lifegain payoffs from #8726 use it too:
   Kalastria Nightwatch (flying), Nirkana Assassin (deathtouch) and Rodolf Duskbringer (indestructible). Lurking Roper
   and Famished Paladin's "untap it" on a gain are `Do(UntapThis{})`, Thermo-Alchemist's step
   (`FootprintUntapSource`). The labels are the ones they had. Activated
   rows keep the closures: the check reads only triggers.
3. **Why the order can't show.** A keyword grant changes only its source. Every item that reads that creature (its
   power, its abilities, a damage it deals, a target) ties on it, and a two-item batch that touches it otherwise
   never sees the keyword.

No snapshot, wire or closure-field change.

### Tests

- `effects/tests/to/trigger_order_counters_8722_8723_test.go`: Pelt and Squire at 0 beside Warden, Squire at 1 beside
  Warden and at 0 beside Crusade give no prompt and the counters the text gives. Squire at 2 beside Warden, at 1
  beside Crusade or under Hardened Scales, and Pelt at 2 beside Crusade still ask. Crusade beside Champion of Lambholt,
  Boss's Chauffeur, Celebrity Fencer, Griffin Protector, Beast-Kin Ranger, Witty Roastmaster, Agate Instigator and
  The Great Henge gives no prompt, with the counters, power and life the text gives.
- `game/pt_add_commute_footprint_test.go`: the commute holds only for items that add to power and toughness, and
  printed damage only for a printed amount.

**Back-out.** Dropping the two cards' declarations, `countersAddedTo`, `ptAddsCommuteOn` and
`ptAddBesideFixedDamageLocked` brings the prompts back.

- `effects/tests/to/trigger_independence_self_keyword_8724_test.go`: each of the seven beside Courser of Kruphix's
  gain and beside Rampaging Baloths' Beast gives no prompt and changes the keyword. On the base each asked. Snapping
  Creeper, a Plant, beside Avenger of Zendikar's counter on each Plant still asks.
- `effects/tests/to/trigger_independence_lifegain_self_8726_test.go`: each of the five lifegain payoffs beside Ajani's
  Pridemate, with 3 life gained, gives no prompt and gains its keyword or untaps. On the base each asked.
- `effects/tests/ex/footprint_conformance_test.go`: a `ThisKeywordsUntilEOT` case, which must change the source's
  keywords, declare the source written and emit nothing.

**Back-out.** Restoring the twelve closures brings the prompts back.

## Amendment 2026-12-27 (hundred and fourth) — five "whenever you gain life" rows declare what they do (#8817) · Accepted · S75

Blech, Loafing Pest, Spider-Man, Peter Parker, Heroic Feast, The Destined White Mage and Prize Pig were closures, so a
life gain with one of them beside any other payoff asked for an order. Each now runs a step that says what it does.

1. **Blech** is `FootprintCounterOnEachPermanentOfSubtypes`: one +1/+1 counter on each permanent its controller controls
   with one or more of five subtypes. It is a new kind because the set is of permanents, not creatures, and one permanent
   with two of the types gets one counter. It reads and writes each member, and beside another item that only puts +1/+1
   counters on them it commutes.
2. **Spider-Man** is `FootprintCounterOnTargets` and `FootprintGrantTargets`, whose new `Keywords` says the grant is those
   keywords and no subtype. Indestructible stops only a destroy, so it is read past beside another item's +1/+1 counters
   on the same creature. No other keyword is: hexproof, for one, changes whether a target is legal.
3. **Heroic Feast** is `FootprintCounterOnTargets`, which already reads and writes every chosen target.
4. **The Destined White Mage** is `FootprintCounterOnTargets` with a new `FullPartyN`, which makes the item read its
   controller's party.
5. **Prize Pig** is `FootprintCountersOnSourceThenUntap`. All it reads and changes is the Pig, so an item that touches the
   Pig ties with it, below three ribbons and above.

**A set counted by type.** An item that reads Blech's set or a party conflicts with an item that can change who is in it:
one that puts a permanent with one of the types under that player, gives a permanent a type, changes who controls one, or
can take a player out of the game whose permanent is in it. A party also conflicts with an item that takes a permanent
off the battlefield. While a static or an emblem on the board sets types or copiable values, any item that changes
something conflicts, since that static may read it. Two are read past: one that gives only basic land types, and a God's
devotion on a God with none of the types.

**Two checks widened, both toward asking.** The token a token adder makes beside another (Chatterfang's Squirrel) now
counts as an entry for every set of creatures, not only for entry watchers. And a counter from an item the batch would
cause is now held to the static-threshold check, as a counter from the batch itself is.

### What still asks, on purpose

- Prize Pig beside Archangel of Thune, or any other counter or untap on the Pig. The two mostly end alike, but the check
  does not try to prove it.
- Blech or the White Mage beside a token maker while Maskwood Nexus is out, where the order does change the counters.
- Any of the counters on Voice of the Blessed as it crosses four.

**An older gap, closed.** Items of one source and one label are taken as copies of one trigger, so one Prize Pig's
triggers for different amounts were never asked about. With 3 and 1 life gained it ends with one ribbon or none, so such
a batch now asks (`thresholdAmountsDiffer`). Equal amounts still don't.

No snapshot, wire or closure-field change. What each card does, its label and Prize Pig's on-disk key are the same.

### Tests

- `effects/tests/to/trigger_order_lifegain_rows_8817_test.go`: batches of each row beside Ajani's Pridemate, Archangel of
  Thune or another payoff, with no prompt, whose two orders end alike when asked for, and batches that still ask. With
  the closures restored every no-prompt batch asks.
- `game/lifegain_footprints_8817_test.go`: what conflicts with a set read by type, and what the new steps refuse.
- `effects/tests/st/subtypes_only_land_types_8817_test.go`: a static declared `SubtypesOnly` gives only basic land types.
- `effects/tests/ex/footprint_conformance_test.go`: a case for each step, the party's and the Pig's both ways.

**Back-out.** Restoring the five closures brings the prompts back.

## Amendment 2026-12-27 (hundred and fifth) — what a hit gives its controller (#8848) · Accepted · S75

#8742's audit left six combat-damage rows with no footprint, so each asked beside every other trigger. All six are now
described, and so are the cards written with the same helpers. New kinds are in `game/damage_reward_footprints.go`.

1. **Ramirez DePietro, Pillager** ("exile the top card of that player's library … you may cast that card") is
   `FootprintDamagedPlayerExilesTop`, Fallen Shinobi's step, with one card. Edward Kenway's second row and
   Rev, Tithe Extractor's exile use the same step. Breeches, Brazen Plunderer doesn't: its one trigger covers every
   opponent hit (#9065), which the step can't say, so it keeps asking.
2. **Scion of Calamity** ("destroy target artifact or enchantment that player controls") is `FootprintDestroyTargets`.
   So are Sunder Shaman, Throat Slitter, Rustmouth Ogre and the playtest Joven and Chandler.
3. **Quartzwood Crasher** is `FootprintTokenSizedByDamage`: a created token whose power is the triggering damage. The
   amount is settled before the batch exists, so a watcher of "power 4 or greater" is set aside for a hit of 3 and asks
   for a hit of 4.
4. **Orochi Soul-Reaver** is a Treasure, then `FootprintManifestThatPlayersTop`: the damaged player's library is
   touched, and the 2/2 enters under Orochi's controller. That player may look at the card, so a "you may" beside it
   still asks. The step is refused while a static could give the 2/2 a toughness of 0. Thieving Amalgam's upkeep row
   is the same step for the player whose upkeep it is.
5. **Misfortune Teller** is `FootprintExileGraveyardCardByType`. The target's types are read now, because a card in a
   graveyard keeps them, and another item that moves the card ties on it. Only the matching reward is declared: a Rogue
   for a creature card, a Treasure for a land card, both for a card that is both, and 3 life for any other card. The
   row also triggers as the Teller enters, and it now says that no other permanent's entry sets it off
   (`TriggeredAbility.OwnEntry`). Without that the Teller watched its own token.
6. **Ink-Eyes, Servant of Oni** is `FootprintMayPutGraveyardTargetUnderYou`, decided as it resolves. It is described
   only for a card that brings nothing another item can feel, which is the test a flickered card gets
   (`returningCardInertLocked`). A legendary card, a commander, a card with an ability of its own, and any board with a
   static that sets power or toughness still ask.

### A creature that shrinks

Destroying an artifact, or exiling a card from a graveyard, can lower the toughness of a creature that counts them.
That creature can die (CR 704.5f), and a second item that raises the count or gives the creature a counter could have
saved it had it gone first. An item now records that it can do this (`triggerAccess.shrinks`) while a static that
isn't fixed is in play. It then asks beside any item that changes the board or a graveyard. This covers
`FootprintDestroyTargets` everywhere, not only on these rows. Destroying a permanent only adds to the graveyards, so a
static that grows with them and reads nothing else is set aside there: Grim Flayer's delirium says so
(`StaticAbility.GrowsWithGraveyards`), and Tarmogoyf's kind already does (`GraveyardCDA`).

The Crasher's token and the Teller's Rogue can also die as they enter, while a static could lower their toughness. Both
steps then say that a creature may die. Other created tokens don't say so yet.

### What still asks, on purpose

- Each row beside another that works on the same card, permanent or library, and beside a watcher of what it does.
- A commander in a graveyard as the target, for Ink-Eyes and the Teller: its owner may move it to the command zone
  (CR 903.9).

**Measured.** With #8742's probe (1,540 pairs, 1,465 of which reached damage), the prompts fell from 584 to 441. No pair
asks that didn't before, and all 77 whose orders ended differently still ask. Of the 143 that went, 135 ended alike in
every order, and 8 had more than four items and were not played out.

No snapshot, wire or closure-field change, and what each card does is the same. Ink-Eyes' on-disk answer key keeps its
name.

### Tests

- `effects/tests/to/trigger_independence_damage_rewards_8848_test.go`: each row beside a counter and beside a token
  gives no prompt, and asked in both orders it ends in the same state. Without the footprints each asks. Batches that
  must still ask, two of which only the shrinking rule catches.
- `effects/tests/ex/footprint_conformance_test.go`: a case for each step, the Teller's for each kind of card.
- `effects/tests/ex/fixed_pt_grows_with_graveyards_test.go`: every static that says it only grows does.

**Back-out.** Restoring the closures brings the prompts back.

## Amendment 2026-12-27 (hundred and sixth) — a step kind for adding phases (#8721) · Accepted · S75

The trig101 audit played a Forest beside each of the catalog's 224 landfall cards and 17 common landfall cards. Moraug,
Fury of Akoum asked beside every partner, 103 prompts, more than any other card: "The game can't yet compare Moraug's
trigger with the others". Its row is `effects.Do(ExtraCombatAfterThisPhase with AtThatCombat)`, and
`effects.AddPhases` declared no footprint.

1. **`FootprintAddPhases`, a new step kind.** `AddPhases.Footprint` declares it, with `FootprintStep.Phases` naming the
   anchor, the phases in printed order and the body of the delayed trigger bound to the first added combat
   (`AtThatCombat`). An `AddPhases` with a rule bound to that combat (`DuringThatCombat`,
   `ThoseCreaturesThatCombat`), or a delayed trigger that carries more than its label and body, declares none. The step
   changes only the turn's plan, which no other described step reads, and the delayed trigger waits for that combat.
   It reads and writes no object and emits `EventPhasesAdded`, which the reactor rule reads.
2. **Two items that add phases conflict** (`phasesConflict`) unless their `Phases` are equal and they have one
   controller. The most recently added phase comes first (CR 500.8), so two different additions run in an order the
   batch decides. Two Moraug triggers add two combats, each with its own untap, which are interchangeable.
3. **Moraug's landfall declares its entry filter** (`EntryWatch{Land, YourControl}`, as `effects.Landfall` does). Its
   `AllOf` with the main-phase "if" had hidden it, so Tireless Tracker's Clue read as a land it might react to.

Still asks: Moraug beside another extra-combat item with a different rider or anchor, or another player's.

No snapshot, wire or closure-field change: `Phases` is a new field of a footprint step, which is never stored.

### Tests

- `effects/tests/to/trigger_order_moraug_8721_test.go`: Moraug beside Tireless Tracker, Lotus Cobra, Tatyova or a second
  Moraug gives no prompt, and each Moraug trigger still adds a combat with an untap bound to it. On the base each asked.
- `game/add_phases_footprint_test.go`: equal additions under one controller don't conflict; a different rider, no rider,
  a combat and a main, or another player's do.
- `effects/tests/ex/footprint_conformance_test.go`: the `AddPhases` cases (Moraug's and Relentless Assault's) add to
  the turn plan, bind the untap, emit only what they declare, and declare no object.

**Back-out.** Dropping `AddPhases.Footprint`, the step kind and Moraug's `EntryWatch` brings the prompts back.

## Amendment 2026-12-27 (hundred and seventh) — a token whose attack is chosen, and decayed's attack trigger, with footprints (#9067, #8656) · Accepted · S75

1. **Satya's token asks what it attacks.** "Create a tapped and attacking token" names no player, so its controller
   chooses as the trigger resolves (CR 508.4). The token used to attack the player Satya attacked. The question is
   `CreateTokensAttackingYourChoice`'s, offered what Satya attacks first, and isn't asked when there is one thing to
   attack. The {E}{E} and the end-step sacrifice follow as a keyed tail.
2. **The ninety-seventh amendment's skip still holds, with four limits.** `FootprintCreateTokenCopyOfTarget` now
   carries that choice (`attackPick`). Another item that only does something public and fixed gives the same choice in
   either order. The batch asks when another item:
   - could show the chooser a hidden card first, or has another player decide something as it resolves;
   - could put a planeswalker or battle onto the battlefield, or make something one;
   - changes a planeswalker or battle that can be attacked (each is read);
   - could take a player out of the game.

   So Satya beside a draw or a scry asks where it didn't before. Beside Goldspan Dragon's Treasure and Aethergeode
   Miner's {E}{E} it still doesn't.
3. **`FootprintScheduleForObject`** ("schedule_for_object"): decayed's attack trigger (CR 702.147a) creates one delayed
   trigger about the creature in `Params.Object`, whether or not it is still there. That reads nothing, emits nothing
   and changes no object, player or zone. A swing of decayed Zombies now asks for no order as it attacks; #8656's
   first half did the same for the sacrifices. Those are ordered on their own when they trigger, so a death watcher
   still brings that prompt.

### Tests

- `trigger_independence_satya_attack_9067_test.go`: the choice, at each player and at a planeswalker; both orders beside a Treasure end
  alike; beside a draw it asks. `game/attack_pick_footprint_test.go`: each thing the choice conflicts with, and what it
  doesn't.
- `trigger_independence_decayed_8656_test.go`: five decayed Zombies attacking, alone and beside Goldspan Dragon.
  `trigger_footprint_keyed_test.go`: the body schedules one delayed trigger about its source and does nothing else.

**Back-out.** Removing `decayed/schedule` from `keyedBodyFootprints`, and Satya's `footprints` method, brings the
prompts back.

## Amendment 2026-12-27 (hundred and eighth) — plain counters, draws and life, and counts of the board (#9070) · Accepted · S75

The trig114 audit (#9070) listed the arena decks' rows that still declared nothing though every step they take could be
described. They were hand-written closures. They are `Do` steps now, and each does what it did.

1. **Plain steps.** "Put a +1/+1 counter on this" (Exemplar of Light, Tireless Tracker), a counter on a chosen target
   (Duskshell Crawler, Singer of Swift Rivers), "draw a card and lose 1 life" (Dusk Legion Zealot) and "destroy, then
   gain life" (Lamentation) use the steps other rows use.
2. **`FootprintDrawEachPlayer`** ("draw_each_player"; Scrawling Crawler, Stormfist Crusader) is `FootprintDraw` for every
   player still in the game. Two such draws commute, a library a draw could empty is the elimination rule's, and a
   watcher of draws is the reactor rule's.
3. **`FootprintCondAnyPlayerLostLife`** ("any_player_lost_life", Y'shtola) reads a tally that only rises. While the
   item's controller is one of the players it holds for, nothing in the batch can make it false. Otherwise each player it
   holds for is read, so an item that could take one out of the game conflicts. One that doesn't hold yet is refused.
4. **Two steps read one more event.** `FootprintCounterOnSubject` reads a permanent turned face up, with its types read
   through the layers, since Salt Road Ambushers counts only a creature. `FootprintCasterDraws` reads the player who
   played a land (Horn of Greed).
5. **Counts.** A row whose amount is counted as it resolves declares the read, then its steps. Creatures, attackers,
   Deserts and Vampires read the board (`FootprintCondBoard`), and Izoni reads her controller's graveyard. "For each
   opponent you have" (Chittering Witch) reads `FootprintCondOpponents`, every other player still in the game, which only
   an item that can take a player out changes.
6. **`AmountFromBoard`** marks a counted draw or loss. The elimination rule needs a number no smaller than the real one,
   so it uses the controller's creatures, or their permanents with the step's subtype. That holds because the step reads
   the board, so any item that could change the count conflicts. It is refused after a step of the item's own that
   changes the battlefield.
7. **A static that reads a library's size** now counts as one that reads cards (`layerStatics.anyCards`). It was missed,
   so this can only add prompts.

**Still asks, on purpose.** Fight Rigging reads its creature's power after the counter lands and then may play a hidden
card. Summon: Yojimbo's chapter IV is a final chapter: the Saga is sacrificed once it leaves the stack (CR 714.4), partway
through the batch, and no step says so.

### Tests

- `effects/tests/to/trigger_independence_counters_and_draws_9070_test.go`, `…_board_counts_9070_test.go` and
  `…_opponent_counts_9070_test.go`: batches with no prompt whose orders end alike when asked for, and batches that must
  still ask, most of them shown to end differently.
- `game/board_amount_footprint_test.go`: the bound, and when it is refused. `footprint_conformance_test.go`: a case for
  each new step.

**Back-out.** Restoring the closures, or dropping a primitive's `footprints()`, brings the prompts back.

## Amendment 2026-12-27 (hundred and ninth) — a token's own attack trigger (#8657) · Accepted · S75

The trig94 audit (#8657) found Gwaihir, Greatest of the Eagles' end step asking beside items that touch nothing it does
(9400300 T14 beside Murmuration, 9400301 T5 beside Tenuous Truce's draws). The row already declares `CreateToken`, but
its Bird has "Whenever this creature attacks, target attacking creature gains flying until end of turn", and
`tokenTemplateInert` refused any token row but its own "when this token dies" (#8409).

1. **`tokenRowOnlyAttacks`.** A token row that watches attack declarations (`EventAttack`) and nothing else, and is no
   state trigger, is set aside by `tokenTemplateInert`. Attackers are declared only as a turn-based action, never while
   an item resolves, and a creature put onto the battlefield attacking was never declared (CR 508.3a, 508.4), so the
   row can't trigger while the batch resolves, and what it does later doesn't depend on the order. No described step
   emits `EventAttack`. The one effect that triggers such rows without a declaration, The Vast Scrier's
   (`TriggerOwnAttackTriggersForEffect`), is an undescribed item that makes its batch ask anyway, and it puts a card
   from a hand onto the battlefield, not a token.
2. **What still asks.** The token still enters, so an entry watcher (Soul Warden), an item that reads the creatures or
   Birds its controller has, and anything else that conflicts with a token's entry still ask. A row that watches its own
   entry beside attacks ("whenever this creature enters or attacks") is not set aside.

### Tests

- `game/trigger_independence_token_attack_row_8657_test.go`: only an attack-only, non-state row is set aside.
- `effects/tests/to/trigger_independence_gwaihir_bird_8657_test.go`: Gwaihir's end step beside a draw gives no prompt,
  makes one Bird and draws one card (it asked on develop); beside Soul Warden, or beside an "if" that reads the Birds
  its controller has, it still asks.

**Back-out.** Dropping the `tokenRowOnlyAttacks` check in `tokenTemplateInert` brings the prompts back.

## Amendment 2026-12-27 (hundred and tenth) — a pump of each creature its controller controls, and a sacrifice of any number for cards (#8757, #8746) · Accepted · S75

Two shapes still answered "The game can't yet compare X's trigger with the others" beside every trigger in their
batch. "Creatures you control get +N/+M until end of turn", written as `Do(BoostUntilEOT{Match: …})`, declared
nothing, because a `CardPredicate` is a function the check can't read: Canyon Jerboa's landfall (#8724), Wildfire
Elemental, Zhao, Ruthless Admiral and the rest of #8757's list. Asmoranomardicadaistinaculdacar's Kitchen's chaos row
was a closure, and it was the one row left in Mycosynthwave's batch after `FootprintNextSpellPromise` (trig104's
data117 replay asked in 12 places, game 11710704, #8746).

1. **A pump of each creature its controller controls is a step.** `effects.PumpEachCreatureYouControl{Power,
   Toughness}` resolves as `BoostUntilEOT{Match: And(Creature(), YouControl())}` did, with the same labels, and
   declares `FootprintPumpEachCreature` ("pump_each_creature") when neither value is negative. The set is fixed as
   the item resolves (CR 611.2c). Each creature the item's controller controls then is read and pumped, and the set
   is read (`creatureSetReads`, the forty-first amendment's set): a creature another item puts onto the battlefield
   under that player is pumped only if it enters first, so that batch asks. Whether each is a creature, and who
   controls it, is read through the layers. A static that could change either makes the step read the board, as
   `FootprintPumpOtherAttackers` does. The step joins `pumpOnlySteps` (ninety-second amendment): a +N/+M in layer 7c
   sums the same in either order (CR 613.4c), kills nothing and emits no event. The 39 card files whose Do held that
   literal now use the step. Rows that match a subtype, attackers or blockers, or give a negative value, and rows
   written as closures, are unchanged.
2. **A sacrifice of any number, then a draw and a loss of that many, is a step.**
   `effects.SacrificeAnyArtifactsOrCreaturesDrawAndLose` is the Kitchen's chaos body, its pick keyed as before
   (`prompt-run/asmoranomardicadaistinaculdacars-kitchen-sacrifice`). It declares `FootprintSacrificeAnyDrawAndLose`
   ("sacrifice_any_draw_lose"). Each artifact and creature the controller controls is written, since any may be
   sacrificed (CR 701.21a). The set is read, and a creature or artifact another item puts onto the battlefield under
   that player joins it (`artifactCreatureSetReads`): a Treasure, a Food or a Clue counts. The pick is made as the
   item resolves and none is a legal pick (CR 608.2d), so the item is read as an optional one its controller decides
   (`optionalOrderShows`, the amendment of 2026-12-24). Another item that shows that player a
   hidden card, or that itself decides something, keeps the prompt. The draw and the loss are declared at the number
   of candidates the board holds, an upper bound, so the elimination rules read the worst case.
3. **A next-spell promise reveals nothing and decides nothing.** `FootprintNextSpellPromise` joins the lists of
   `footprintReveals` and `footprintDecides`. Its promise is public and fixed, and nothing is picked as it resolves.

What still asks: the Kitchen beside a draw (Panopticon's chaos), beside a token maker under its controller (The
Matrix of Time's Treasures), or with a "whenever a creature dies" watcher out (Blood Artist); Canyon Jerboa beside
Avenger of Zendikar's counters on a Plant it also pumps, and beside Khalni Garden's new Plant.

### Tests

- `effects/tests/to/trigger_independence_team_pump_8757_test.go`: Canyon Jerboa's landfall beside Courser of Kruphix
  and beside Steppe Lynx gives no prompt, and Jerboa ends 1 power bigger. Beside Avenger of Zendikar with a Plant out,
  and beside Khalni Garden, it still asks, for a reason other than an undescribed row. Five rows declare the step.
- `effects/tests/to/trigger_independence_kitchen_8746_test.go`: the Kitchen's chaos beside Mycosynthwave gives no
  prompt; the Bear is sacrificed, a card drawn, a life lost and the promise granted. Beside Panopticon and The Matrix
  of Time it still asks, and so does Mycosynthwave's batch with Blood Artist out, which sees the sacrifice; none of them
  as undescribed. On the base every no-prompt case asked.
- `game/trigger_pumps_commute_8683_test.go`: `FootprintPumpEachCreature` commutes with the other pump-only steps.
- `footprint_conformance_test.go`: a case for each step. The pump grows the controller's two creatures and not the
  opponent's, and the sacrifice declares everything it changes.

**Back-out.** Restoring `BoostUntilEOT` in the 39 files and the Kitchen's closure, and dropping the two kinds and the
two list entries, brings the prompts back.

## Amendment 2026-12-27 (hundred and eleventh) — a charged Earthbender Ascension's reflexive counter, described (#8576) · Accepted · S75

The eighty-second amendment declared Earthbender Ascension's "When you do, if it has four or more quest counters on it"
only while it can't happen. From three quest counters on, the row was refused, so a charged Ascension asked beside
everything, Druid Class's "you gain 1 life" included.

1. **`FootprintStep.ReflexiveGrowsChosen`** (`effects.WhenYouDoIfSourceCounters.GrowsChosen`). A step that sets it
   declares its reflexive trigger as "put a +1/+1 counter on target creature you control; it gains a keyword until end
   of turn", and nothing else. Once the source, with this item's own counters, holds N or more, the trigger is made,
   goes on the stack above the batch's other items and resolves right after this item (CR 603.12, CR 603.3b). Its
   target is chosen then, so the check doesn't know which creature it will be: every creature the controller controls
   is read, written and may get the counter (`countersOn`), and the set of creatures is read (`creatureSetReads`), so
   a creature another item makes earlier in the batch could be the target and that batch asks. The step emits
   `EventTrigger`, `EventBecomesTarget`, `EventResolve` and `EventCounterPlaced`: the trigger is made, its target becomes a
   target, and it resolves.
2. A step without `GrowsChosen` is still refused at its threshold. Earthbender Ascension is the only row that sets it.
3. Below the threshold nothing changes.

**Still not shared with #8489's "when you do" (Aetherstorm Roc).** The Roc's reflexive trigger follows a payment and
deals damage; `GrowsChosen` describes only a counter and a keyword on a creature chosen as the trigger is made.

### Tests

- `effects/tests/to/trigger_independence_reflexive_quest_8576_test.go`: with 3 or 5 quest counters, a land played
  under Ascension and Druid Class gives no prompt; the gain happens and the Bear gets the reflexive counter. On the
  base it asked "can't yet compare Earthbender Ascension's trigger." With 3, beside Rampaging Baloths' Beast or Mossborn
  Hydra's doubling, it still asks; with 2 it doesn't name Ascension.
- `effects/tests/ex/footprint_conformance_test.go`: a `WhenYouDoIfSourceCounters:charged` case on a source with four
  quest counters, whose reflexive trigger targets the source and resolves before the probe reads what changed.

**Back-out.** Dropping `GrowsChosen` from Earthbender Ascension's row brings back the prompts for a charged Ascension.

## Amendment 2026-12-27 (hundred and twelfth) — an intervening "if" that compares two powers (#8754) · Accepted · S75

Pelt Collector at no counters beside Cathars' Crusade, with a 3/3 entering under the same player, asked "These
triggers both change Pelt Collector" (#8754, found on `feat/bot-r11-trig103-1`). Both orders give the same game.
Pelt first: its "if" holds (3 > 1), Pelt gets a counter, then Crusade puts one on each creature. Crusade first:
Pelt is 2/2, the creature 4/4, the "if" still holds, and Pelt gets its counter. Pelt ends with two either way. Pelt's
"if" declared only `FootprintCondBoard`, so the check read it as a read of the whole board, and its item was not one
of the counter-only items that commute (`plusCountersCommuteOn`).

1. **The "if" says what it compares.** `FootprintCondSubjectOutpowersSource` ("subject_outpowers_source") is
   Pelt's "if that creature's power is greater than this creature's". It is checked as the trigger fires and again
   as the item resolves (CR 603.4). It reads the creature the triggering event names, as it is now or as it last
   existed (CR 608.2h), and the item's source, both through the layers, and nothing else on the board.
2. **The same on both doesn't change it.** An item that puts the same number of +1/+1 counters on both creatures,
   and does nothing else, adds the same amount to each power, so the comparison comes out the same in either order
   (`addsSameToBothLocked`). Today that is a `FootprintCounterOnEachCreature` step (Cathars' Crusade's counter on
   each creature its controller controls) with both creatures on the battlefield. A replacement that changes how
   many counters are put (`counterPlacementReplacedLocked`, Hardened Scales) is refused, since it need not treat the
   two alike. Beside such an item, a tie on either creature is skipped when the comparing item's other steps only
   put +1/+1 counters (`comparisonCommutesOnLocked`).
3. **Anything else asks.** Another change to either creature (a counter on the entering creature alone, a pump of
   Pelt), a permanent entering or leaving, an attachment, or a change to the rules can change the comparison
   (`powerComparisonSeesLocked`), and the batch asks for the condition. A static on the board that could change a
   power still asks through the characteristic rule (`charReads`).

What still asks: Pelt beside Good-Fortune Unicorn's counter on the entering creature; Pelt beside Crusade under
Hardened Scales; Pelt at two counters beside Crusade, whose trample turns on partway (#8723); a creature dying
beside Crusade, since the dead creature gets no counter and Pelt does.

### Tests

- `effects/tests/to/trigger_order_pelt_crusade_8754_test.go`: Pelt at 0 beside Crusade with a 3/3 entering gives
  no prompt and ends with two counters, the 3/3 with one. Beside Good-Fortune Unicorn, and beside Crusade under
  Hardened Scales, it still asks, and not as an undescribed row. On the base the first case asked.
- `game/power_comparison_footprint_test.go`: the comparison commutes only with an item that adds the same to both.

**Back-out.** Pelt's "if" declaring `FootprintCondBoard` again, and dropping the kind and its two rules, brings the
prompt back.

## Amendment 2026-12-27 (hundred and thirteenth) — a "when this dies" row, and a finality counter, on a permanent the batch can't take away (#8572, #8508) · Accepted · S75

In 60 replayed games, 3 of Uro's 30 pairs still asked because Wurmcoil Engine was in play. The reactor rule read its
"When this dies" row as watching Uro's sacrifice, though the row fires only when its own object dies (CR 700.4). In the
same way, a finality counter on any permanent made every batch that moved a card say "Something in play watches cards
changing zones", though CR 122.1h's replacement applies only to a permanent with the counter.

1. **One question for both: does the permanent stay?** `staysOnBattlefieldLocked` (`stays_on_battlefield.go`) reports a
   permanent that nothing in the batch can take off the battlefield. A row marked `TriggeredAbility.Dies` on such a
   permanent is set aside (`ownDeathSetAsideLocked`), and so is the finality replacement when every permanent with the
   counter is one (`finalityCountersUntouchedLocked`). An "enters or dies" row also needs its own-entry mark and a batch
   whose entries are known.
2. **No item may write it.** Every step that destroys, sacrifices, exiles or returns a permanent writes it. Every item
   must be read step by step.
3. **That is not enough**, since state-based actions take permanents no step names. Each case is refused:
   - A static on the board that sets power, toughness or card types. What it counts may be destroyed, stolen or created,
     or it may leave with a creature that dies the same way. Two kinds are read past, if they are on another permanent and
     not on a host that is this one: a static that reaches only its own source, and one that gives a fixed amount to what
     it is attached to. An effect that lasts "for as long as" something holds counts too, unless it gives only control or
     keywords.
   - A permanent that lethal damage has been dealt to, kept alive by indestructible, or with toughness 0 or less.
   - Anything attached, any Aura, a Saga, a battle, a planeswalker with no loyalty and a world permanent.
   - A legendary permanent while something enters, or beside another permanent of its name, whoever controls it (CR
     704.5j).
   - A batch that could make any player lose the game: what they own leaves with them (CR 800.4a), such as the Aura
     keeping a creature alive.
   - A batch with an item that changes the rules, removes what a static counts (`shrinks`), or has a player pay mana.

These refusals are blunt. An anthem that has nothing to do with the batch keeps the prompt. That costs a prompt; the
other mistake would take a choice away.

A row that sees any creature die (Blood Artist) is unchanged. No footprint, key, snapshot, wire or closure-field change.

### Tests

- `game/trigger_independence_own_death_8572_test.go`: each refusal, asked of both set-asides.
- `effects/tests/to/trigger_independence_stays_put_8572_test.go`: batches that leave the permanent alone don't ask, and
  both orders give one state. An anthem destroyed, a counted permanent destroyed or stolen, a token entering under a
  lowering static, an Aura's owner losing and a namesake still ask.
- `effects/tests/to/trigger_independence_own_death_8572_test.go`: Uro's pair beside Wurmcoil Engine doesn't ask. Every
  `Dies` row in the catalog matches its own death only.
- `effects/tests/to/trigger_independence_finality_8508_test.go`: Uro's pair beside a finality counter doesn't ask, and
  beside one on a legend it does, since the land enters.

**Back-out.** Removing the two set-asides brings the prompts back.

## Amendment 2026-12-27 (hundred and fourteenth) — "players can't gain life" and a player's hexproof, read past while they hold (#8440) · Accepted · S75

**The owner's decision.** Rampaging Ferocidon's "Players can't gain life." made the whole board opaque, so every batch
beside it asked: Soul Warden and Impact Tremors on Raise the Alarm, for one. The owner decided that such a static does
not ask by itself, unless something in the batch could remove its source or change who controls it.

**Why that is sound.** A rule that holds from the first item to the last does the same to each item wherever it sits. A
gain that can't happen happens in no order. The check still counts the gain as one that may happen, which can only add
a conflict. So the order shows only if the rule starts or stops partway through.

`triggerOrderBoardOpaqueLocked` now reads a permanent's definition without `CantGainLife` (`readsPastRuleStatics`).
Every other rule on the card still makes the board opaque: Leyline of Punishment's "Damage can't be prevented" and
Mornsong Aria's "can't draw cards" ask as before. `ruleStaticConflictLocked` then asks in these cases.

- **An item changes the source**: destroys, exiles, returns, pumps or puts a counter on it. This asks whatever else is
  in the batch.
- **An item gains life, and the rule could start or stop with no item naming its source:**
  - Its owner, its controller or the player it enchants could lose the game (CR 800.4a).
  - A static that sets control, copies, text or types, or that takes abilities away, is in play and the batch changes
    something it may read. A source that has lost its abilities counts too, since it could get them back.
  - The source is a creature, and a static that sets power or toughness is in play and the batch changes something it
    may read (CR 704.5f, 704.5g). An anthem that only adds is set aside if the source would live without every anthem.
  - The source has lethal damage marked, something attached to it, or is attached to a permanent, and the batch changes
    the board.
  - An effect on it lasts "for as long as" something (CR 611.2b), and the batch changes the board.
  - It is a world permanent and a permanent enters (CR 704.5k), or an item puts a permanent the check can't name onto
    the battlefield.

Nothing a described step puts onto the battlefield can bring a new such rule. Tokens, token copies, returned cards and
lands from a hand are refused if their definition bears a rule, and a manifested card is face down. The legend rule
(CR 704.5j) needs a second card of the same name, so it is covered by the same refusals.

**A player's hexproof** passes the same test, so it is read past too (CR 702.11c). It decides only whether a player is
a legal target, so it matters only beside an item that targets a player. It is also read off an ongoing scheme, which
stays until it is abandoned or its player leaves; no described step abandons one.

### What still asks, on purpose

- A stored "can't gain life this turn" (Skullcrack). It is a record, not a permanent's static, and the decision was
  about the static.
- A player's shroud or protection, a hexproof with a condition, and a scheme that isn't ongoing.
- Which permanents a static reaches is not asked, since an item could change that. So a type-setting static anywhere
  asks beside a token, even if it doesn't reach the source.

No snapshot, wire or closure-field change, and what each card does is the same.

### Tests

- `effects/tests/to/trigger_independence_rule_statics_8440_test.go`: the issue's batch and one for each shape of source
  give no prompt, and asked in both orders they end in the same state. So does a drain beside a hexproof player.
  Batches that must still ask, and a guard that every declared anthem only adds.
- `game/rule_statics_footprint_test.go`: each way the rule could change, one by one.

**Back-out.** Passing the whole definition to `defBearsRules` in `triggerOrderBoardOpaqueLocked` brings the prompts
back.

## Amendment 2026-12-27 (hundred and fifteenth) — a dies-return read with the returning card's own "When this enters" triggers (#8297) · Accepted · S75

The thirty-sixth amendment (#8284) described undying's and persist's return, but refused a card with a triggered
ability of its own. So a wipe over Kitchen Finks or Geralf's Messenger still asked. **Owner decision (Luke,
2026-12-27):** a dies-return's footprint may include the returning card's own footprinted enters triggers.

The card's own trigger is put on the stack above the items still waiting (CR 603.3) and resolves before the next of
them, unless a player responds. So in every order it comes straight after the return, and the check reads the two as one
item. The code is `game/dies_return_entry_footprint.go`.

1. **Which rows.** Only a row that triggers on every entry of its own object, with no "you may", mode or built item.
   `Enters` alone doesn't say that: a "When this enters, if …" row sets it too, and its "if" may read what another item
   changes. The registry now marks the plain rows (`TriggeredAbility.OwnEntryRow`), from the row's own condition.
2. **Which steps.** Steps about the row's controller or each of their opponents, with a printed number: life gained or
   lost, cards drawn or milled, scry, surveil, tokens, energy, player counters and the monarch. No trigger exists yet, so
   a step that reads its triggering event, its source or an amount of its own is refused. Damage is refused too: its
   source is the creature as it is by then.
3. **One target clause.** "Target opponent" with nothing narrower (`effects.TargetAnOpponent`). Each opponent is read
   as the one it could be, as #8553 reads one. The target is picked partway through the batch, so an item that shows a
   hidden card, or one another player decides, makes the batch ask. A watcher of targeting does too. Geralf's Messenger
   uses the clause, and its closure is now `Do(TargetPlayerLosesLife{N: 2})`. It does the same thing, in the same slot.
   An opponent whose hexproof holds for the whole batch (#8440) only narrows the pick, so it adds no prompt.
4. **What a dies-return refuses with its triggers.** A card that returns to a player who doesn't control the batch. Any
   permanent that doubles or stops triggers (Panharmonicon, Torpor Orb). Any other triggered ability on the card.
5. **Near-lethal life.** Finks beside Midnight Reaper at 3 life still asks, as the owner said. The two Reaper triggers
   leave 1 life there, so no order kills. The check asks while the batch's losses would leave the player no more life
   than their folded triggers gain, since a player can respond before the gain (`entryGainNearLethalLocked`).
6. **The card's own "enters tapped"** no longer counts as a rule the other items resolve under. "Enters with counters"
   still does.

A return is a card everyone sees leave a graveyard, so it no longer counts as showing or deciding anything beside a "you
may" (`footprintReveals`, `footprintDecides`).

### Any dies-return that could die again

Three boards were read as safe for every persist or undying creature, with or without a trigger. They ask now:

- persist beside a replacement that adds counters (Doubling Season): two -1/-1 counters can kill the creature;
- a static that could lower toughness (Night of Souls' Betrayal): the return counts as taking a creature off the
  battlefield, so a death watcher makes the batch ask. Beside an entry-counter replacement it is refused, because the
  creature could return again (CR 704.5q);
- a static that grants an ability with a trigger in it: the returning creature could get one.

### What still asks, on purpose

- **Murderous Redcap.** "Any target" can be a creature the batch puts onto or takes off the battlefield, and the damage
  can kill one.
- A returning card with an optional, modal, conditional or searching entry trigger, or one whose effect is a closure.
- The other returns that use `returningCardInertLocked` (a flicker's, Agyrem's and Ink-Eyes'). They still refuse any
  triggered ability: the decision is about dies-returns.

No snapshot, wire or closure-field change.

### Tests

- `effects/tests/to/trigger_order_dies_return_entry_8297_test.go`: Wrath of God over each described board gives no
  prompt, and asked in four orders it ends in the same state. Without the fold each asks. The boards that must ask are
  pinned.
- `effects/tests/ex/footprint_conformance_dies_return_entry_8297_test.go`: a real return and its entry trigger do no
  more than the return declares, and the registry marks only the plain rows.

**Back-out.** Having `addReturningEntryRowsLocked` refuse every row brings the prompts back.

## Amendment 2026-12-27 (hundred and sixteenth) — a finished Saga's sacrifice, and a draw equal to the source's power (#9264, #9265) · Accepted · S75

Two batches were not asked about although their order showed.

1. **A finished Saga is sacrificed partway through the batch (CR 714.4, 704.5s).** Once no chapter of it is left on the
   stack, it goes before the next item resolves. Maximum Carnage's chapter III beside a trigger that counts enchantments
   gave a different count in each order. An item whose source is a Saga with its last lore counter on it now also
   declares `FootprintSacrificeSource` (`addSagaSacrificeLocked`). So what counts the Saga, or watches it leave, asks,
   and a life gain beside it doesn't. With two chapters of one Saga in the batch, the sacrifice is read after each,
   which only asks more.
2. **"Draw cards equal to its power" (Gregor, Shrewd Magistrate)** declared a draw of one. `AmountFromSourcePower` now
   marks a `FootprintDraw` too, so the elimination rule counts the whole draw, and an item that changes the source's
   power conflicts. `AmountFromItem` marks one whose amount is fixed on the item: Bladecoil Serpent's pairs of {U}. Its
   draw asked in every batch, since the check refused the amount, and now asks only when it matters. `DrawForEach` with
   no known limit declares nothing.

The final chapters of Summon: Yojimbo and other Sagas written as closures still declare nothing.

Tests: `effects/tests/to/trigger_independence_final_chapter_test.go`, and the `DrawForEach` conformance case.

**Back-out.** Dropping `addSagaSacrificeLocked`'s call brings the first gap back; Gregor's row can go back to a closure,
which asks.

## Amendment 2026-12-27 (hundred and seventeenth) — a player's speed, with a write and a read (#8545) · Accepted · S75

The data114 round (#8545) left two batches asking that the order can't change: Old Gnawbone's Treasures beside the speed
trigger's increase (11400903 t6–t8), and Ghirapur Grand Prix's "put X +1/+1 counters on target creature you control,
where X is your speed" beside the monarch's end-step draw (t6–t7). Neither the inherent speed trigger's body
(`speed/increase`) nor the plane's end-step row declared a footprint.

1. **The write.** `speed/increase` declares `FootprintIncreaseSpeed` for its controller (`BodyRef.FootprintOfController`,
   as the monarch's draw does): that player's speed goes up by 1 below the cap (CR 702.179d), emitting
   `EventSpeedChanged` when it moves. Two increases of one speed commute, since each adds 1 up to the cap.
2. **The read.** Grand Prix's row is `SpeedCountersOnChosenTarget`, a `FootprintCounterOnTargets` step whose number is its
   controller's speed as it resolves (`AmountFromSpeed`). It reads that speed even at 0, so an increase of the same
   player's speed beside it asks, with the `condition` reason ("…counts a player's speed as it resolves").
3. **What else reads a speed is refused, not described.** Speed is a layer input, and a static or a "Max speed —"
   ability (CR 702.178a) reads it: Samut's +X/+0, Need for Speed's grants, a max speed pump or replacement. So the
   increase is undescribed while any permanent on the battlefield has "Start your engines!" or a max speed ability.
   Every catalog card that reads a speed has one of the two, except planes, which are never on the battlefield
   (`TestSpeedReadersStartEnginesOrHaveMaxSpeed` scans the card files).

No snapshot, wire or closure-field change, and what each card does is the same. The body's key is unchanged; only its Go
name is exported, for the conformance test.

### Tests

- `game/speed_footprint_test.go`: the increase beside a draw, a gain, the monarch and a second increase doesn't tie;
  the speed read ties with an increase of the same speed and not with another player's; a "Start your engines!"
  permanent refuses the increase.
- `effects/tests/to/trigger_independence_speed_8545_test.go`: Old Gnawbone beside the increase and Grand Prix beside the
  monarch's draw give no prompt (both asked on the base); with Samut out, the increase's batch asks.
- `effects/tests/ex/footprint_conformance_test.go` and `footprint_conformance_delayed_test.go`: a case for each step,
  and a player's speed is now part of what the conformance tests compare.

**Back-out.** Dropping the declarations brings the prompts back.

## Amendment 2026-12-27 (hundred and eighteenth) — Bloodforged Battle-Axe's token copy, and an Equipment that only pumps its host (#8498) · Accepted · S75

data108's 10810200 r8–r10 asked at first-strike damage for Drana, Liberator of Malakir's counters beside Bloodforged
Battle-Axe's "create a token that's a copy of this Equipment" (#8461, then #8498). The Axe's row was a closure, and two
rules would have kept the batch asking once it wasn't.

1. **The row.** The Axe is `effects.CreateTokenCopyOfThis`, whose step is the existing `FootprintCreateTokenCopyOfSource`
   (#8488). The card does the same thing.
2. **An Equipment's token copy enters attached to nothing.** `addTokenCopyLocked` sets aside the copy's fixed pumps of
   the creature it equips (`FixedPT`, `effects.PumpAttached`), only for an Equipment that isn't an Aura: nothing in the
   copy effect attaches it, and only an equip ability, which no batch item activates, can. An Aura's copy may enter
   attached, so its statics still count. Any other static of the copy still refuses it.
3. **A fixed pump of its host is no rule of the host's.** An attachment whose only statics are fixed pumps of its host,
   with no granted or borrowed ability, is `fixedPumpAttachmentLocked`. Writing its host no longer counts as changing an
   object that bears rules (`objectInertLocked`, `pumpInertLocked`), and its `AttachedTo` is no ripple
   (`writtenObjectsRippleLocked`). A counter, a pump or a tap of the host doesn't change what such a pump gives. Its
   triggers watch events, which the reactor rule reads as before.

Swiftfoot Boots or any other Equipment that grants an ability, beside the Axe on the same creature, still asks, and so
does the Axe's copy beside a watcher of artifacts entering (Quicksmith Genius).

No snapshot, wire or closure-field change.

### Tests

- `effects/tests/to/trigger_independence_battle_axe_8498_test.go`: the Axe's footprint; Drana carrying the Axe at
  first-strike damage gives no prompt (it asked on the base), with Drana's counters and the Axe's copy both made; with
  Swiftfoot Boots on Drana, or Quicksmith Genius out, the batch asks.

**Back-out.** Restoring the closure and the two checks brings the prompt back.

## Amendment 2026-12-28 (hundred and nineteenth) — five upkeep triggers of the audit declare what they do (#9494) · Accepted · S75

The #9311 audit found ten upkeep triggers with no usable footprint, so the check asked about every batch they were in.
Five now declare one. The code is `game/upkeep_row_footprints_9494.go` and `effects/footprint_closures_9494.go`.

1. **March of the Canonized.** Its token was described, but its "if" was a read of the whole board. It is now a
   devotion read (`CondDevotion`). Devotion counts the mana costs of permanents you control (CR 700.5), so a token with
   no mana cost leaves it alone. A token with a cost, or any change to a permanent, still asks.
2. **Karn, Legacy Reforged.** Mana for each artifact you control. An item asks beside it when it changes a permanent,
   puts something onto the battlefield under you that could be an artifact, or may pay mana.
3. **Hag of Scoured Thoughts.** The mill step that was already there, then the exile of each opponent's graveyard. It
   asks beside anything that touches an opponent's library, hand or graveyard. It also asks while a card in one of those
   graveyards has text that could shape the rules, or while an opponent's commander is in their library or graveyard
   (CR 903.9).
4. **Cinder Giant.** Damage to each creature you control but the source, read one creature at a time as
   `FootprintDamageSubject` reads its one. A creature token of yours, or a counter on one of the creatures, asks.
5. **Descent into Avernus.** X is the descent counters there now plus the two the item puts there. Each player is read as
   making Treasures and losing X life. It asks beside a mana payment, a count of artifacts, or a loss or gain near a
   lethal X. It is refused while a replacement could change how many counters are put.

**Counts and statics.** A token can reach a counted permanent through a static ability, for example by lowering its
toughness. So the two counts still ask on a board with a copy, control, text or ability-removing static, or a power and
toughness static that declares nothing. Karn's own static declares `StaticAbility.GrowsWithPermanents`: a permanent
entering never lowers it. A guard test holds every declaration to that.

**A player who leaves** takes their permanents along and gives back what they controlled (CR 800.4a). So an item that
could take a player out of the game asks beside March, Karn and Cinder Giant.

### What still asks, on purpose

- **Eldrazi Monument.** Its controller picks a creature to sacrifice as it resolves, so the choice can follow what the
  other items did. The Monument is also a static the others resolve under.
- **Alexios, Deimos of Kosmos.** Another player gains control of a creature whose own abilities shape the rules.
- **Bottled Cloister and Moonring Mirror.** They move a whole hand face down, or swap it. Anything that draws, discards
  or counts a hand shows the order, and the check has no step for cards that go and come back.
- **Descent beside March, and other pairs where a permanent only changes.** The order doesn't matter there, but the
  check doesn't yet tell a counter that does nothing from any other change.

**Awakening Zone** needed no change. Its token was already described, and it asked only because of its neighbours.

No snapshot, wire or closure-field change, and what each card does is the same.

### Tests

- `effects/tests/to/trigger_independence_upkeep_rows_9494_test.go`: each row beside each neighbour, in one upkeep at a
  four-seat table. The batches that no longer ask end in the same state in both orders. The ones that must ask are
  pinned, and most of those are shown to end differently.
- `effects/tests/ex/footprint_conformance_upkeep_rows_9494_test.go`: a conformance case for each step, the boards each
  refuses, and the `GrowsWithPermanents` guard.

**Back-out.** Having `addUpkeepRowStepLocked` return false, and March's "if" declare `FootprintCondBoard`, brings the
prompts back.

## Amendment 2026-12-28 (hundred and twentieth) — the primitives ask about "it" and "that creature" too (CR 400.7) · Accepted · S70

### What was missing

The 2026-09-24 amendment (Decisions 17 to 20) taught the primitives to leave the ability's own source alone once it is a
new object. They asked nothing about the permanent a trigger's event names. "Whenever a creature you control attacks,
**it** gets +2/+2" passes `item.Trigger.Event.CardID` to `BoostUntilEOT`, and a creature that died and came back while
the trigger waited has the same card ID, so it got the bonus. CR 400.7 makes it a new object the trigger knows nothing
about. That is stronger than printed. On the code before this change, all eight cards tried did it.

About 187 card bodies act on that ID without asking. 141 of them go through a primitive or helper that can ask.

### The rule

1. **`Context.IsNewSourceObject` also asks about the trigger's subject** (`IsNewTriggerSubject`,
   `game.TriggerSubjectIsNewObjectForEffect`). The subject is the permanent `Event.CardID` names. It is compared with the
   epoch in `TriggerContext.Object`, which every trigger already records as it triggers, so no snapshot field is new.
   Fight and `AttachSourceForEffect` ask as well. No card file changes for a body that acts once, through a primitive.
2. **Decision 18's exceptions apply unchanged.** A card that is off the battlefield is followed ("return it", "that
   card"). So is one this resolution moved, which `beginResolvingLocked` now records for the subject as it does for the
   source. Phasing, a new controller, becoming a copy and being attached change no epoch, so the trigger still finds
   the permanent. A chosen target is left to CR 608.2b.
3. **Decision 20's mark covers the subject.** "Each creature you control" may reach the trigger's own subject back as a
   new object, and that is a member of the set like any other. The marks this needs were added, about 180, to loops, to
   list primitives and to picks made as the ability resolves. Two scans now find a missing one, including picks and sets
   built in a helper, which Decision 20 left uncovered.
4. **A body in two parts asks once, for both.** Graft took its counter off and then placed none. The Ordeals counted
   the counters of the new object. Such a body asks `ctx.TriggerSubjectHere(id)` before the first part, or reads
   `ctx.TriggerSubjectInfo()`, which is the permanent as it last existed (CR 608.2h). Ten more cards needed one of
   these.
5. **`DealDamage` still doesn't ask.** The 2026-09-24 amendment exempts it by name, since a loop deals damage to a
   permanent as often as "it" does. A card that deals damage to "it" asks for itself: no damage to a creature that has
   left, or is new.
6. **A delayed or reflexive trigger is not asked by the primitives.** Neither records a subject. One that acts on the
   first trigger's "it" is pinned with `ctx.PinnedToSubject` and asks `ctx.PinnedHere`. A delayed trigger about an
   object its own event names registers a `DelayedEachCondition`, which hands it over as one.
7. **The event's `Source` or `Target` is recorded when the row says so.** `AboutEventSource` ("the creature that dealt
   the damage") sets `SubjectIsEventSource`, and the body asks `ctx.EventSourceHere`. `AboutEventTarget` ("the creature
   dealt damage", "the planeswalker it's attacking") pins the target in the item's `Params`, and the body asks
   `ctx.EventTargetHere`. Neither changes when the trigger triggers, and neither needs a new snapshot field.
8. **An answer given while the ability resolves still knows its source.** `KeyedContext` now carries the object of the
   ability that is resolving, so "sacrifice this" after a question leaves a new object alone (Eldrazi Monument). It
   reads the resolving item the snapshot already keeps, so no field is new. A pick needs `AsGroupMember`, as in rule 3.

### What it costs

An "each" loop or a pick that forgets `AsGroupMember` skips the subject's new object. That is weaker than printed, never
stronger, and is the cost Decision 17 already took for "this". A trigger saved with no object to compare, or saved in
the middle of its resolution, resolves as it did before.

### Bodies that act on the ID by another route

99 bodies got round the guard: a call made on the game directly, `DealDamage`, an ID carried to a later ability, and a
permanent named by the event's `Source` or `Target`. They now ask by rules 4 to 7, or act on something that has not
moved. `subjectChecked`, in `source_trigger_subject_test.go`, lists the acts that need no question, each with its
reason. Any other fails `TestEveryActOnTheTriggersSubjectKnowsItsObject`, and
`TestATriggerThatAsksAboutItsEventsObjectRecordsIt` fails a body that asks by rule 7 when its row records nothing.

An item asked a question keeps no `Params`, so a body that acts on the event's target after a prompt carries the answer
on the prompt (`CarryEventTarget`).

### Still not covered

- **What the scan can't follow.** It takes a body that asks anywhere as one that asks everywhere, and it doesn't follow
  an ID through a loop or a list built elsewhere.
- **A card that left the graveyard and came back to it** is still found by text that follows the card, wherever that
  text doesn't compare the epoch itself.

### Tests

- `effects/tests/t/that_permanent_came_back_triggers_test.go`: eight cards, with the creature still there, back as a
  new object, and back with a save and restore in between.
- `that_permanent_two_part_triggers_test.go`: graft, the Ordeals and the other two-part bodies.
- `that_permanent_object_changes_test.go`: a phased, stolen, copied, token and equipped permanent; a trigger made by a
  trigger; a copied trigger; a delayed sacrifice; a v7 fixture whose trigger has no object; and a pick of the new object.
- `that_permanent_unguarded_acts_test.go`: the direct calls, the event's source and target, the later abilities (with a
  save and restore) and a Contract whose creature changed controller and left.
- `effects/tests/ms/new_object_trigger_test.go`: rule 8, each with the permanent left alone, back as a new
  object, and back with a save and restore before the ability resolves and at each question.
- `effects/tests/so/source_group_member_picks_test.go` and `source_trigger_subject_test.go`: the scans.

**Back-out.** Dropping `IsNewTriggerSubject` from `IsNewSourceObject`, `B10Fight` and `AttachSourceForEffect` brings the
old behaviour back. The marks and the two-part fixes can stay.

## Amendment 2026-12-28 (hundred and twenty-first) — warp's end-step exile declares what it does (#9122) · Accepted · S75

Warp's "exile it at the beginning of the next end step" (`warp/exile`, CR 702.185a) had no footprint, so every end step
with a warped permanent and another trigger asked. It now declares a step of its own, `FootprintWarpExile`. The code is
`game/warp_exile_footprint_9122.go`.

- **What the step says.** Each listed card on the battlefield is read and written, and the exile emits its move, its
  departure and `EventWarpExiled`. The plain exile step doesn't declare that last event, which Frie, Displaced in Time
  watches. The cast permission names only the exiled card, so nothing but the card carries it. It belongs to the card's
  owner, and an item that could take that owner out of the game asks.
- **The turn floor.** The card can be cast "after the current turn has ended", and that is the turn of the exile
  (CR 702.185a). The body now sets the floor as it resolves. It used to be fixed as the trigger was created, so a
  creature warped in an end step (Vedalken Orrery) could be cast on the turn it was exiled. A new trigger has no
  `Params.Amount`. One from an older restore point does, and the later of the two floors counts.
  `BodyRef.FootprintWithTurnFloor` lets a declaration carry that one param, beside the body's pins. An item whose
  params hold anything else is still not described.
- **The object, not the card.** Warp exiles "the permanent this spell becomes", so the body now pins it (`PinsCards`,
  CR 400.7). A warped creature that left and came back stays, also when it kept its instance ID (Undying Malice, or a
  bounce and a second cast). A listed card that is a new object isn't described at all, for every pinned body: an epoch
  only climbs, so no other item can bring the exile back to it.
- **A card that has left.** The body skips it, so the step writes and emits nothing, and even Frie doesn't make the
  batch ask.
- **An older restore point.** Its warp trigger has no pin. It resolves as it did, by the card's ID, and its card is
  still read, so an item that could put the card back first asks.

### The plain exile step

`FootprintExileTargets` is what unearth, myriad and the token copies' "exile it at the beginning of the next end step"
use, and a trigger that exiles a chosen target. It missed two things, and now shares its reading of a permanent with
warp's step (`addExiledPermanentLocked`).

- **A commander asks.** For a chosen target that holds in any zone. A delayed trigger's card counts only while it is on
  the battlefield.
- **A static that counts permanents asks** when another item could save the creature it shrinks: an unearthed creature's
  exile beside Breeding Pit's Thrull, with a hurt Scion of the Wild.
- **What stays quiet.** A plain drain or draw beside such a static. A declared anthem (`StaticAbility.Anthem`), while no
  creature on the battlefield needs it to live. Two delayed exiles, when every static that counts permanents declares
  `GrowsWithPermanents`: neither can save what the other shrinks. Eleven "number of creatures you control" cards now
  declare it.

### What still asks, on purpose

- A watcher of the exile, of a zone move or of a permanent leaving; a count of permanents; a static the exile takes
  away; a static that counts permanents, when another item could save the creature it shrinks.
- A commander. Its owner chooses after the exile whether it goes to the command zone (CR 903.9a), and that choice can
  follow what the earlier items showed.
- A face-down permanent, a melded or merged one, and a card with an ability that triggers from outside the battlefield.
- For a trigger with no pin, a card back in its owner's hand or library, beside an item that touches that player's
  cards.

No snapshot-shape, wire or closure-field change. The body's key is the same.

### Tests

- `effects/tests/to/trigger_independence_warp_exile_9122_test.go`: warp's trigger beside each neighbour at a four-seat
  table. The quiet batches end in the same state in both orders, and the ones that must ask are pinned. One test casts a
  creature for its warp cost beside God-Pharaoh's Statue and casts it again from exile on a later turn.
- `effects/tests/to/trigger_delayed_warp_object_9122_test.go`: with real cards, a warped creature that left and came
  back stays, and a trigger with no pin still exiles by ID. A card warped in an end step waits for the turn after its
  exile, also from an older restore point.
- `effects/tests/to/trigger_independence_exile_targets_9122_test.go` and
  `effects/tests/ex/footprint_conformance_exile_targets_9122_test.go`: the plain exile step, with real cards and case by
  case.
- `effects/tests/ex/footprint_conformance_delayed_test.go` resolves the real body against its declaration, and
  `footprint_conformance_warp_exile_9122_test.go` holds the boards the step refuses.

**Back-out.** Removing `FootprintWithTurnFloor` from the `warp/exile` registration brings the prompts back.

## Amendment 2026-12-28 (hundred and twenty-second) — the rest of the audit's dies and leaves triggers (#8743) · Accepted · S75

The trig105 audit found twenty dies and leaves-the-battlefield triggers with no footprint, so the check asked about
every sweeper batch they were in. Four were done first (tokens counted off the item). Fourteen of the other sixteen now
declare what they do, and two keep asking. The steps are in `effects/footprint_closures_8743.go`.

**1. A creature's own move out of the graveyard** (`game/dies_move_footprints_8743.go`).

- **Murderous Rider** goes to the bottom of its owner's library. A draw takes the same cards from the top either way, so
  it doesn't ask beside one. A second card put on the bottom asks, and so does a mill, a scry or an exile from that library.
- **Enduring Curiosity** and the rest of its cycle, and **Otherworldly Escort**, come back changed: with a new type line,
  and for the Escort with four charge counters. They are read as undying's return is (#8284, #8297). Enduring Vitality's
  static and the entry watches of Enduring Innocence and Enduring Courage come back too, so those three keep the prompt.
- **Persistent Constrictor** needed no new step. A returning card's trigger that can't see its own entry is now read for
  what it watches afterwards, as a land's is (#8572). This holds for every dies-return.
- **Ashcloud Phoenix** comes back face down, a 2/2 with no text (CR 708.2a).

**2. A payout fixed before the batch exists** (`game/dies_reward_footprints_8743.go`).

- **Boss's Chauffeur** makes tokens as Hangarback Walker does. An item saved without a count reads the last counters.
- **Bloodtracker** draws for the counters it last had. **Grothama** draws for the damage dealt to it. It ties with an
  item that puts Grothama back, since that is a new object (CR 400.7).
- **Atsushi**'s two bullets are the impulse exile and token steps that were already there.
- **Mari** exiles the dead card with a hit counter.

**3. A graveyard read or emptied** (`game/graveyard_set_footprints_8743.go`).

- **Reveillark** uses the graveyard-return step over its targets.
- **World Shaper** returns each land card there now. **Skyfisher Spider** counts each creature card there now. Both ask
  beside an item that moves one of those cards or could put another card into a graveyard.
- **Luminous Broodmoth** returns the dead card as undying does, with a flying counter.

**Refused**, so the batch asks: a commander that would leave the graveyard for exile or the library (CR 903.9), a melded
or merged permanent's card, an item that doesn't name its object, and a returning card with a static, a choice as it
enters, or an entry trigger the check can't read. The shared graveyard-return step now also refuses two legendary cards
of one name, and counts a creature a static could kill as it lands.

### What still asks, on purpose

- **Dinosaur Egg.** Discover exiles cards nobody has seen and may cast one while the item resolves.
- **Moldgraf Monstrosity.** It returns two creature cards at random. Any change to the creature cards there changes the
  pick, and the cards that come back aren't known when the check runs.
- **Atsushi's exile beside a card that only leaves a graveyard.** The order doesn't matter, but the check doesn't yet
  tell the top of a library from the rest of it.

No snapshot, wire or closure-field change, and what each card does is the same.

### Tests

- `effects/tests/to/trigger_independence_dies_moves_8743_test.go`, `…_dies_rewards_8743_test.go` and
  `…_graveyard_sets_8743_test.go`: one Wrath of God over each row. The batches that don't ask end in the same state in
  both orders. The ones that ask are shown to end differently.
- `effects/tests/ex/footprint_conformance_…_8743_test.go`: a conformance case for each step, and what each refuses.

**Back-out.** Having `addDiesMoveStepLocked` return false brings back every prompt but those of Boss's Chauffeur,
Atsushi, Reveillark and Persistent Constrictor, whose rows go back to closures or to the old refusal.

## Amendment 2026-12-27 (hundred and twenty-third) — "an artifact" and "mana value N or greater" entry filters (#8531, #8601) · Accepted · S75

data115's round (#8531) found Simulacrum Synthesizer's "whenever another artifact you control with mana value 3 or
greater enters" in a closure the check couldn't read, so Sai, Master Thopterist's Thopter beside Vedalken Archmage's
draw asked "Simulacrum Synthesizer watches permanents entering the battlefield" five times in seed 11510803. Reckless
Fireweaver's "whenever another artifact you control enters" did the same beside Young Pyromancer's Elemental (#8601).

1. **Two more filters on `EntryWatch`.** `Artifact`: only an artifact entering. A typed token template that doesn't
   name artifact is not one, unless a static could change card types (`boardTypeChange.cardTypes`). `MinManaValue`:
   only a permanent whose mana value is at least N as it enters. A token step now records its template's mana value
   (`FootprintStep.TokenManaValue`) and whether it is known (`TokenManaValueKnown`: a typed template whose mana cost
   reads, zero for one with none, CR 202.3a). Entries from a returned card, and token copies, stay unknown.
2. **What can change the mana value.** Only a copy effect (CR 707.2). The template's value is not read when the board
   has a Layer 1 or Layer 4 static (`cardTypes`), or a permanent with an undeclared replacement
   (`boardHasUndeclaredReplacementLocked`): no declared `ReplacementModification` makes a permanent enter as a copy.
3. **The cards.** `AnotherArtifactEnteredUnderYourControl` names the condition fifteen cards had each wrapped in a
   function of their own (Reckless Fireweaver, Ingenious Artillerist, Lumengrid Sentinel and the rest), and the registry
   declares `{Artifact, YourControl}` for it. Mechan Assembler, which adds "once each turn", declares it on its row.
   Simulacrum Synthesizer's Construct row declares `{Artifact, YourControl, MinManaValue: 3}`. The
   registry declares `{Artifact, YourControl}` for every row whose condition is `ArtifactEnteredUnderYourControl` or
   `NeoB04ArtifactYouControlEntered` (Quicksmith Genius, Thopter Architect, Steelfin Whale and the other rows built on
   them), as it does the creature predicates (#8340). What each row does is unchanged.

### Tests

- `game/trigger_independence_entry_artifact_mv_8531_test.go`: the filters and `templateManaValue`.
- `effects/tests/to/trigger_independence_entry_artifact_mv_8531_test.go`: Sai's Thopter beside Vedalken Archmage's
  draw gives no prompt with Simulacrum Synthesizer out (on the base it asked with data115's reason), and makes no
  Construct.
- `TestRecklessFireweaverWatchesOnlyArtifacts`, in the same file: an Elemental beside Guttersnipe doesn't ask, and a
  Treasure does.
- `TestEntryWatchRowsMatchOnlyTheirFilter` probes every `Artifact` row with a nonartifact creature, a land and an
  opponent's artifact, and every `MinManaValue` row with artifacts of mana value N-1 and N.

**Back-out.** Dropping the two fields brings the prompts back.

## Amendment 2026-12-27 (hundred and twenty-fourth) — Smothering Tithe's {2}, paid or declined by the drawer, beside items that aren't taxes (#8736) · Accepted · S75

**Owner decision (2026-12-27, on #8736):** yes, with the limits the issue lists. A fixed mana payment another player
decides is a declared step. It still asks when another item changes the payer's mana or costs, reads the Treasure a
decline makes, or could take the payer out of the game.

1. **The declaration.** Smothering Tithe's row declares `ManaTax{Mana: "{2}", Treasures: 1}`. The registry stamps the
   Treasure as the step `CreateToken` declares for it, on `TriggeredAbility.ManaTaxDecline`; a card file never sets
   that field. The closure is unchanged.
2. **How it is read** (`declinedTaxAccessLocked`, step `FootprintPayerMayPayTax`, "payer_may_pay_tax"). The payer is
   the player the triggering draw names, and must be another player than the item's controller and still in the game.
   The item spends the payer's mana (`manaOf`), as ward's does. Its decline is the Treasure step, the most it can do, so
   an item that reads the Treasure, or a permanent that reacts to a token or an artifact entering, asks as beside any
   token maker. The payment's tap and mana events go to the reactor rule. The payer decides, so the item is optional
   with the payer as its chooser: an item that shows them a hidden card first asks (`optionalOrderShows`).
3. **What still asks.** The item is left undescribed when the payer has a mana ability that costs more than a tap, a
   "pay life for mana" grant, or when any permanent has a triggered mana ability. Beside it, another item asks when it
   spends the payer's mana, adds mana to their pool, puts a permanent under them or writes one they own or control, or
   when the batch's life loss or draws could eliminate the payer (CR 104.3b, 104.3c). The last two checks now cover
   ward's payer too: a ward's payer who leaves the game takes the spell it guards with them (CR 800.4a).
4. **Not a tax batch.** A batch made only of Tithes is not read by #7755's tax-batch rule, which doesn't place the
   Treasure. Two Tithe items of one draw of two cards are interchangeable and skip as before.

No snapshot, wire or closure-field change.

### Tests

- `effects/tests/to/trigger_tax_tithe_8736_test.go`: the row's declaration; `TestSmotheringTitheBesideSheoldredDoesNotAsk`
  (one card and two, paid and declined); the drawer at 2 beside Sheoldred, and Reckless Fireweaver beside the
  Treasure, still ask.
- `effects/tests/to/trigger_tax_batch_7755_test.go`: `TestDeclaredManaTaxesDoOnlyWhatTheyDeclare` resolves Tithe paid
  and declined and checks the Treasure goes to its controller and nothing else happens.

**Back-out.** Dropping the row's `ManaTax` brings the prompt back.

## Amendment 2026-12-27 (hundred and twenty-fifth) — "a +1/+1 counter on target …" rows built on B36CounterOnChosenAnimal declare their step (trig113 audit) · Accepted · S75

The trig113 audit (24 precon-table games, seeds 11300000–11300503) found Deeproot Elite's "put a +1/+1 counter on target
Merfolk you control" asking beside Topography Tracker's Map (seed 11300101, turn 5): *"The game can't yet compare
Deeproot Elite's trigger with the others"*. Its body, `effects.B36CounterOnChosenAnimal`, shared by 29 card files, was
a closure that does exactly what `CounterOnChosenTarget{+1/+1, 1}` does: the first card target still legal gets the
counter (CR 608.2b).

1. **The helper is a Do.** `B36CounterOnChosenAnimal` is now `Do(CounterOnChosenTarget{Kind: +1/+1, N: 1})`, so every
   triggered row built on it declares `FootprintCounterOnTargets` and is read like Strixhaven Rivalry's (#8089).
   Activated abilities and spells that use it resolve the same way.
2. **Deeproot Elite's filter as data.** Its row declares `EntryWatch{Subtypes: Merfolk, YourControl}`, so a Map or a
   Clue entering doesn't make it a reactor. `TestEntryWatchRowsMatchOnlyTheirFilter` holds it to that.

No snapshot, wire or closure-field change.

### Tests

- `effects/tests/to/trigger_independence_counter_on_chosen_trig113_test.go`: the helper is a Do of one step; five rows
  declare the step; Topography Tracker entering beside Deeproot Elite gives no prompt, one Map and one counter.

**Back-out.** Restoring the closure brings the prompts back.

## Amendment 2026-12-27 (hundred and twenty-sixth) — a token count of creatures with defender, and an entry filter by keyword (#8990) · Accepted · S75

The trig113 audit (24 games on the six precon tables, develop `a028c5ea1`) saw Wingmantle Chaplain's batches ask "The
game can't yet compare Wingmantle Chaplain's trigger with the others" twice, on seed 11300003 turns 8 and 9. Its enter
row, "create a 1/1 white Bird creature token with flying for each creature with defender you control", was a closure,
so it declared nothing. Its other row, "whenever another creature you control with defender enters, create a Bird",
watched every entry, so it was read as reacting to the Birds and to Thopter Engineer's Thopter.

1. **`FootprintStep.AmountFromDefendersYouControl`** marks a token step whose count is the item's controller's
   creatures with defender, read through the layers as it resolves (`effects.CreateTokensForEachDefenderYouControl`).
   The step reads every permanent of that player with defender (a noncreature one too, since a type change could make
   it count), so a write to one is an object tie. `defenderSetMayChangeLocked` also asks beside an item that:
   - puts a card onto the battlefield under that player, whose keywords the footprint doesn't know;
   - makes a token there whose template has defender, or an entry it doesn't record;
   - takes a permanent off the battlefield or changes control of one;
   - grants keywords, subtypes or abilities (`FootprintKeywordOnSubject`, `FootprintGrantTargets`);
   - changes anything at all while a static on the board could grant or remove defender, or change what is a creature
     (`keywordStaticInPlayLocked`). That covers every static except a layer-7 P/T change that removes no abilities, an
     attack permission for its own source, and a keyword grant that declares `GrantsKeywords` without the keyword.
     Thopter Engineer's haste is one of the skipped kinds.
2. **`EntryWatch.Keyword`** narrows an entry watcher to permanents entering with that keyword. A token entry now
   carries its template's keywords. The filter is read off them only while `keywordStaticInPlayLocked` finds no
   static. A card entering might have any keyword, so it always matches. The Chaplain's second row declares
   `{Creature, YourControl, Keyword: "defender"}`.
3. **Not folded.** A copy's or a land's own enter row with this step is not folded into the item that put it there
   (`foldableTokenEntryStep`, `foldableLandEntryStep`), because the count would read a board the copy isn't on yet.

**Still asks:** the Chaplain's offspring copy (#8488), Tataru Taru's enter row (a closure in which an opponent decides
whether to draw), and every case in point 1.

No snapshot, wire or closure-field change.

### Tests

- `trigger_defender_count_8990_test.go` (game): what the count reads, and the reason given beside a Thopter, a draw, a
  gain, a counter on another creature, a Plant with defender, a destroy, a counter on the defender and a manifest.
  Statics: a haste grant and an anthem don't ask; a defender grant, an undeclared layer-6 static and a type change do.
  The keyword entry filter: a Bird doesn't match, but a Plant with defender, a token with unknown keywords, and a card
  do.
- `trigger_independence_defender_count_8990_test.go` (`effects/tests/to`): the Chaplain and Thopter Engineer entering
  together don't ask, with 1 Bird made. With a second Chaplain already in play they make 3 Birds. Both asked before
  this change. Every row with a keyword entry filter is probed against its `AppliesTo`.
- `footprint_conformance_test.go`: the step does only what it declares, on a board with two defenders of mine, one
  creature of mine without defender, and an opponent's defender.

**Back-out.** Restoring the Chaplain's closure and dropping its `EntryWatch` brings the prompts back.

## Amendment 2026-12-27 (hundred and twenty-seventh) — blitz's and dash's end-step triggers and Mishra's Bauble's upkeep draw, with footprints (#9098) · Accepted · S75

**Context.** Blitz's "sacrifice it at the beginning of the next end step" (CR 702.152a) and dash's "return it to its
owner's hand at the beginning of the next end step" (CR 702.109a) are delayed triggers (CR 603.7) whose bodies
declared no footprint. Both also record the creature's `ObjectEpoch` in `Params.Amount`, which the delayed-item check
(#8038) refused. So every end step where a dashed or blitzed creature shared a batch with another trigger asked, with
"can't yet compare". Dash's haste, a record pinned to the creature for as long as it remains on the battlefield, would
then have been read as a ripple, since its duration names the creature.

**Decision.**

1. `blitz/sacrifice` declares `FootprintSacrificeTargets` and `dash/return` declares `FootprintReturnToHandTargets`.
   `delayedTriggerAccessLocked` reads a body that `removesAtAmountEpoch` declares only while `Params` is exactly
   `{Amount: n}`. The body acts only while the listed card is still that object, so the steps describe at most what it
   does.
2. `selfPinnedWhileOnBattlefieldRecord`: a record with no live set, every member of whose affected set is its duration's
   source pinned at that source's entry, and whose duration is only "while the source remains on the battlefield", is
   no ripple. It changes only that permanent, the same way in either order, and ends when it leaves (CR 400.7, 611.2b).
   What it grants (a keyword, a triggered ability) is read off the board like a printed ability, so a reactor it
   grants still asks.
3. `portent/draw`, the "draw a card at the beginning of the next turn's upkeep" of Mishra's Bauble, Portent and Ritual
   of Steel, is the same body as `draw/one-card` under its own key and now declares the same `FootprintDraw` 1. A
   Bauble cracked before your turn no longer makes your upkeep ask beside Bitterblossom.

No snapshot, wire or closure-field change; the two test accessors are functions.

### What still asks, on purpose

- A blitzed creature's own granted "when this creature dies, draw a card" reacts to the sacrifice, so a blitz batch
  still asks, now as a reactor ("Bear watches permanents leaving the battlefield") rather than as undescribed. (The
  hundred and twenty-ninth amendment, #9121, reads that draw as an item of the batch.)
- A watcher of the sacrifice (Zulaport Cutthroat), and an intervening "if" that counts the creature (Platoon Dispenser).
- `warp/exile`, which also grants a cast permission and emits `EventWarpExiled`, is not declared.

### Tests

- `effects/tests/to/trigger_order_delayed_epoch_trig117_test.go`: a dashed Treetop Ambusher beside God-Pharaoh's
  Statue doesn't ask and goes back to hand; Zulaport and Platoon Dispenser still ask.
- `effects/tests/to/trigger_order_upkeep_draw_trig117_test.go`: the Bauble's draw beside Bitterblossom, and beside a
  second delayed draw, doesn't ask; at 1 life or with an empty library it still asks (a player can leave the game).
- `effects/tests/ex/footprint_conformance_delayed_test.go` has an epoch-keyed case for blitz and dash, and a case for
  `portent/draw`.
- `game/self_pinned_record_9098_test.go`: the record's guards one at a time.

**Back-out.** Dropping the three `Footprint` calls and the `epochIsAmount` branch brings the prompts back.

## Amendment 2026-12-28 (hundred and twenty-eighth) — at a Star table, two lethal hits on different players ask when one departure ends the game (#9685) · Accepted · S75

Elsewhere, two items that can each take a different player out of the game leave the same table in either order: both
players leave, and the batch ends the same way. A Star game (ADR 0252 §3) ends with the first departure that leaves a
player with both enemies out. `starEnemiesOutWinLocked` runs after every batch of departures, and the state-based
actions run between resolutions (CR 704.3), so the batch stops where that departure happens. Hellrider pinging its
controller's last enemy and an ally whose departure completes another seat's pair was put on the stack in declared order.
That order decided the winner, and no prompt opened: the two pings are copies of one trigger, and a mixed batch read
"another loss of life is the same either way".

`starDepartureOrderLocked` (`game/star_trigger_order.go`) now asks, with reason `elimination`. It asks when one item can
take out a player whose departure by itself ends the game (`starDepartureEndsGameLocked`: that player is one enemy of
someone still in the game whose other enemy has left), and another item can take out a different player. It runs in
`triggerOrderConflictLocked`, beside the controller-elimination rule, and in `identicalBatchOrderShowsLocked` for
copies of one trigger. Two copies that lower the same players' life by the same amounts (`sameLifeLoweredCopies`)
are passed over. A "can't win the game" gate isn't read, so the batch asks either way. Off a Star table nothing changes.

APNAP placement at five seats needed no change: `triggerDrainSeatsLocked` walks every seat from the active player in
turn order, and skips a departed seat without the seats closing up.

Which order the prompt suggests (the item that completes its controller's own pair first) is #9686: the suggestion and
the bot still keep the declared order.

### Tests

`game/star_trigger_order_test.go` (APNAP across five seats, reversed and with a seat out; the rule's three cases; a
four-seat table unchanged) and `effects/tests/to/trigger_order_star_trig127_test.go` (Hellrider at a Star table:
asks with an enemy and an ally at 1 life and an enemy out; doesn't with nobody out, or with nobody at 1 life).

**Back-out.** Removing the two `starDepartureOrderLocked` calls brings the old answer back.

## Amendment 2026-12-28 (hundred and twenty-ninth) — at a Star table, the suggested order resolves the winning hit first (#9686) · Accepted · S75

The hundred and twenty-eighth amendment makes a Star batch ask when its order picks the winner. Nothing recommended the
winning order: `trigger_order_suggested`, a "never" seat's automatic answer (#6721) and the bot's `triggerOrderValue`
read only the controller's own life, so the pings kept the order the attacks were declared in.

The game now puts on each option of a Star table's trigger-order prompt `takes_out`: the players that item can by
itself take out while the batch resolves (`TriggerOrderTakesOutLocked`, from the same footprint, `batchEliminableLocked`
and `accessCanEliminateLocked` the check reads). It is public, like the stack items, and absent at every other table.
`protocol.StarDepartureTraits` reads it with each seat's `star_enemies` and who has left: a departure that gives the
chooser both enemies out is `StarWins`, one that gives another player still in the game both enemies out is
`StarHandsWin`. Two pairwise rules weighed above every other one resolve the first before the rest and the second after
them: "the hit that wins you the Star game first" and "a hit that hands another player the Star game last". The bot
reads the same traits behind `Config.StarTriggerOrder` (on in DefaultConfig, off in BaselineConfig).

Display and policy only: the answer is validated as any other order, manual ordering stays available, and the rules
do not change what any trigger does (CR 603.3b). Nothing rides the snapshot; `takes_out` is built with the view.

### Tests

`effects/tests/to/trigger_order_star_suggest_9686_test.go` (Hellrider at a Star table declared both ways: the suggestion
resolves the last enemy's ping first, and answering with it wins the game), `aiseat/heuristic/trigger_order_star_test.go`
(the bot's order, the switch off, and the traits read from the seats' pairs).

## Amendment 2026-12-28 (hundred and thirtieth) — Nelly Borca's "suspect target creature. Then goad all suspected creatures" declares its step (#8686) · Accepted · S75

Nelly Borca, Impulsive Accuser's attack trigger was a closure, so beside Giggling Skitterspike's damage to each opponent
(#8659's table, data122 seed 12220000 round 11) the batch asked "The game can't yet compare Nelly Borca's trigger with
the others".

1. **`FootprintSuspectTargetsGoadSuspected`** ("suspect_targets_goad_suspected"), whose Do step is
   `effects.SuspectTargetThenGoadSuspected`: each chosen target still on the battlefield becomes suspected (CR 701.60a),
   then the controller goads every suspected creature (CR 701.15a). Both are records on the permanents and emit no
   event. The step writes each target on the battlefield and reads and writes every permanent suspected as the check
   runs. An item with no chosen target is refused.
2. **The suspected set.** "All suspected creatures" is read as the item resolves, and only a suspect adds to it. The
   step sets `triggerAccess.suspectedSetReads` and `suspects`, and an item that reads the set ties with any that adds
   to it, whatever each targets. The sentence is "Nelly Borca's trigger counts the suspected creatures as it resolves,
   and another of these triggers can change it." Every other suspect effect is still a closure, which asks anyway.
3. The legacy "the goad ends" delayed trigger the goad schedules ends nothing (#7710), so the step declares nothing for it.

No snapshot, wire or closure-field change: the row's on-disk key is its label, unchanged.

### Tests

- `effects/tests/to/trigger_independence_nelly_suspect_8686_test.go`: Nelly and the Skitterspike attack with a
  creature already suspected. No prompt (on develop it asked), each opponent takes 3, and both the target and the
  suspected creature are suspected and goaded by Nelly's controller.
- `game/suspect_goad_footprint_8686_test.go`: the writes, a refusal with no target, and a tie with a second
  suspect-and-goad of another creature but not with a life gain or damage to each opponent.
- `effects/tests/ex/footprint_conformance_suspect_goad_8686_test.go`: two conformance cases. The probe's object
  fingerprint now records `Suspected` and the goads, so an undeclared suspect or goad fails it.

**Back-out.** Making Nelly's row a closure again brings the prompt back.

## Amendment 2026-12-28 (hundred and thirty-first) — lifelink's gain is declared beside a damage step, and a counter step can count the triggering event (#8726, #8817) · Accepted · S75

#8726 and #8817 list death and lifegain payoffs that still asked *"The game can't yet compare X's trigger with the
others"* beside Blood Artist or Ajani's Pridemate. Four are settled here.

1. **Three rows become Do steps that already exist.** Fleshmad Steed's "tap this creature" is `TapThis`
   (`FootprintTapSource`). Sanguinary Priest's "1 damage to any target" is `DamageChosenTargets{1}`
   (`FootprintDamageTargetPlayer`). Fallen Angel Avatar's "target opponent loses 1 life and you gain 1 life" is Blood
   Artist's `TargetPlayerLosesLife{1}`, `GainLife{1}`.
2. **Lifelink's gain is declared.** `footprintDamageSourceLocked` and `footprintDamagePermanentSourceLocked` refused a
   source with lifelink, because its damage also gains life (CR 702.15b). They now declare that gain instead
   (`footprintLifelinkLocked`). The gaining player's life goes up, `EventChangeLife` is emitted, and the gain is listed
   with an unknown amount (-1), since prevention can make it smaller than the step's N. Infect, wither and toxic are
   still refused. A watcher of gains is still the reactor rule's. Because the amount is unknown, #8553's induced
   gain items are not built for it, so Ajani's Pridemate beside lifelink damage still asks. Sanguinary Priest has
   lifelink, so without this its row would always ask.
3. **`FootprintStep.AmountFromEvent`.** A step whose amount is the triggering event's own `Amount` ("put that many
   +1/+1 counters", after a life gain). `addFootprintStepLocked` reads `Trigger.Event.Amount` into N. It refuses an
   item with no trigger event or an amount below 1. Steps that fold a token's or a returning card's entry rows refuse
   it, because they read no event of their own. `CounterThenKeywordsOnChosenTarget.ThatMany` declares it, and Cat
   Café's life-gain row now uses that step: that many +1/+1 counters, then trample, on the target.

No snapshot, wire or closure-field change.

### What still asks, on purpose

- **Nykthos Paragon.** Its "you may … Do this only once each turn" is a turn tally that the item writes as it
  resolves. Which of two Paragon triggers puts the counters depends on the order, and no step declares that tally yet.
- Sanguinary Priest or another lifelink source beside a gain watcher, as above. A Priest that targets a creature is
  read by #8487's damage-to-a-permanent rules.
- Cat Café's counters on a Voice of the Blessed that is about to cross its counter threshold.

### Tests

- `effects/tests/to/trigger_independence_payoffs_trig146_test.go`: Fleshmad Steed, Sanguinary Priest, Fallen Angel
  Avatar and Cat Café beside Blood Artist or Ajani's Pridemate don't ask, and both orders end alike. The Priest beside
  a Pridemate, and Cat Café on a Voice at three counters, still ask. Cat Café puts three counters and trample.
- Pins that lifelink always asked now separate a lifelink source with nothing reading it, which doesn't ask, from one
  beside a gain watcher, which does: `TestDamageFromALifelinkSourceAsksOnlyBesideAGainWatcher`,
  `TestADepartedLifelinkSourceAsksOnlyBesideAGainWatcher`, and Cinder Giant's "a lifelink grant" case. The two
  upkeep-row conformance cases with lifelink are now described.
- `effects/tests/ex/footprint_conformance_test.go`: `CounterThenKeywordsOnChosenTarget:that-many`.

**Back-out.** Restoring the `lifelinkTo` refusal and the three closures brings the prompts back.

## Amendment 2026-12-28 (hundred and thirty-fourth) — the attacking opponent's half of a Curse, Octomancer's copy of its target, and Vengeful Ancestor's own entry (#8498) · Accepted · S75

Three rows kept a batch asking where the order can't change the result (data108, seeds 10810300 and 10810602).

**The Curse family's "Each opponent attacking that player does the same."** `CurseYouAndEachAttackingOpponent`'s live
row was `Do(curseStep, curseStep)` over a closure, so Curse of Opulence beside Vengeful Ancestor's ping asked "can't yet
compare" every combat. `CurseYouAndEachAttackingOpponentDo` now builds the live row from two declared steps, the
controller's own and the attacking opponent's. The retired rows (#7466) still run the closure. The attacking
opponent's steps are new (`effects/footprint_curse_8498.go`) and do nothing when there is no attacking opponent: the
Curse's controller attacked, or the attacker has left the game (`TheAttackingOpponent`).

- `TheAttackingOpponentDraws` declares `FootprintAttackingOpponentDraws`, and `TheAttackingOpponentGainsLife` declares
  `FootprintAttackingOpponentGainsLife` (`game/attacking_opponent_footprint.go`). Each is the draw or gain of the
  attack's Actor, one player fixed by the triggering event before the batch exists, as `FootprintCasterDraws`'s
  drawer is. Each is refused with no attack event or with the attacker out of the game, and declares nothing when the
  attacker is the item's controller.
- `TheAttackingOpponentCreates` declares the existing `FootprintCreateToken` with `TokenForAttacker` (#8537). When the
  controller attacked, that step still declares the token it doesn't make. One extra declared entry only adds a
  conflict.

- `TheAttackingOpponentUntapsNonland` declares `FootprintAttackingOpponentUntapsNonland`, Paradox Engine's
  `FootprintUntapNonlandYouControl` for that player. Each of their nonland permanents is read and a tapped one written.
  Their player goes on `triggerAccess.nonlandUntapOf`, so an item that could put a permanent onto the battlefield
  tapped under them ties, as `nonlandUntapReads` does for the controller. The step counts as an untap for
  `untapsOnly`.

All five Curses use it: Opulence, Verbosity, Vitality, Disturbance and Bounty.

**Octomancer.** "Create a token that's a copy of target creature token that entered the battlefield this turn" is
now `CopyTheChosenToken`. It declares `FootprintCreateTokenCopyOfTarget` without `TokenAttacking`. That step needed
`TokenAttacking` before. Now, without it, the copy enters attacking nothing and no attack choice is read. Otherwise it is
read as Satya's copy is: the target and its copiable values, and the copy's own definition through
`addTokenCopyOfLocked`. The target is chosen as the trigger goes on the stack (CR 603.3d), so a Storm Crow that
Murmuration makes later in the batch can't become it. The copy's entry is still an entry, so a watcher such as Soul
Warden keeps the batch asking.

**Vengeful Ancestor's "Whenever this creature enters or attacks"** was hand-built with `Self` over `EventETB` and
`EventAttack`, and didn't set `OwnEntry` the way `WhenThisEntersOrAttacks` does. Its row now sets it, so a Gold token
entering beside it isn't read as one it reacts to. `TestEntersRowsMatchOnlyTheirOwnEntry` probes it.

### Tests

- `effects/tests/to/trigger_independence_curses_8498_test.go`: Vengeful Ancestor beside Curse of Opulence, Verbosity
  and Vitality doesn't ask, and each player gets their half. On develop each asked "can't yet compare". At 1 life the
  ping beside Vitality still asks, for elimination. Curse of Disturbance beside Soul Warden still asks. With the
  controller attacking, the steps do nothing. Curse of Bounty beside Curse of Opulence doesn't ask (on develop it
  asked "can't yet compare"), and both untaps happen.
- `effects/tests/to/trigger_independence_octomancer_8498_test.go`: Octomancer beside Murmuration and the monarch's
  draw doesn't ask (on develop it asked "can't yet compare"), and makes its copy. Beside Soul Warden it still asks.
- `effects/tests/ex/footprint_conformance_test.go` has a case for each new step, with an attack by an opponent
  (`attackedByOpp`).

**Back-out.** Putting the closures back on the five Curses and Octomancer, and dropping `OwnEntry` from Vengeful
Ancestor, brings the prompts back.

## Amendment 2026-12-29 (hundred and thirty-fifth) — Kari Zev's Ragavan, Strong's enrage, Mirko's return and Purestrain Genestealer's counter declare their steps (#10099) · Accepted · S75

trig158's trigger-order audit (seeds 158000–158403) found four rows that asked "can't compare" where the order can't
matter. Each is now a `Do` step with a declared footprint, and four seams are extended for them.

1. **`FootprintStep.TokenAttackPick`** on a `FootprintCreateToken` step: the tokens enter tapped and attacking what
   their creator chooses as the item resolves (CR 508.4). It is read as `attackPick`, as Satya's
   `FootprintCreateTokenCopyOfTarget` is (#9067): an item that shows its controller something first, or could add a
   thing to attack, keeps the batch asking. `effects.TappedAttackingTokensExiledAtEndOfCombat` declares it, with a
   `FootprintScheduleForObject` for the end-of-combat exile. Kari Zev, Skyship Raider uses it.
2. **Counter-blind permanents.** `ReplacementEffect.ReadsOnlySourceController` marks a replacement that reads nothing
   of its source but who controls it. An item whose every step puts +1/+1 counters on permanents or counters on a
   player (`plusCountersOnly`) doesn't make a rules change by writing a permanent whose only rules are such
   replacements (`counterBlindLocked`). Strong, the Brutish Thespian's "gain life rather than lose life from
   radiation" sets it, and `YouGetRadCounters` declares `FootprintPlayerCounter` (rad counters do nothing until their
   owner's precombat main phase, CR 728.1). Any other write to Strong, a destroy or damage, is a rules change as before.
3. **`FootprintReturnFromGraveyard` with a `Counter`**: each card enters with a counter of that kind
   (`effects.ReturnTargetWithACounter`, Mirko, Obsessive Theorist's finality counter). A target clause described
   relative to its source (`TargetSpec.RelativeToSource`, "power less than Mirko's") now reads the source through the
   layers, since the comparison is made again as the item resolves (CR 608.2b).
4. **`FootprintRemoveCounterFromSource` of +1/+1 counters**, refused unless the source survives losing them
   (`plusCountersTakenSpareLocked`). `effects.MayRemoveAPlusOneCounterToSearchBasicLand` declares it, then
   `FootprintMaySearchBasicLandTapped`, for Purestrain Genestealer.

No snapshot, wire or closure-field change. Purestrain Genestealer's "yes" keeps its on-disk key
(`confirm/purestrain-genestealer-remove-counter`), now registered in `effects`.

### What still asks, on purpose

- Mirko's "you may" beside the monarch's draw (the audit's own batch): the drawn card is what Mirko's controller knows
  when deciding (#7821). Beside a Thrull it doesn't ask.
- Kari Zev's Ragavan and Purestrain Genestealer beside a draw for their controller, for the same reason.
- A Genestealer that would die once its counter is gone.
- Purestrain Genestealer beside Hakbal (#8461), whose own row is still a closure.

### Tests

- `effects/tests/to/trigger_independence_trig160_10099_test.go`: each row beside a trigger it can't affect doesn't
  ask (all four fail on develop), with the board each order leaves; each has a case that still asks.
- `effects/tests/ex/footprint_conformance_trig160_test.go`: the four steps.

**Back-out.** Restoring the four closures and the flag brings the prompts back.

## Amendment 2026-12-29 (hundred and thirty-sixth) — a "whenever you draw" row is read for its controller's draws only (#10122) · Accepted · S75

trig161's audit (seed 161372, turns 11 and 12) asked "Sand Scout watches cards changing zones" six times, beside
Skullclamp's draw and Pitiless Plunderer's Treasure. The check reads a plain draw-watching row as more items of a
batch that makes players draw (#8152, `inducedDrawItemsLocked`), once for each card each drawer draws. It read every
such row for every drawer, so a third player's On the Trail ("whenever you draw your second card each turn, you may put
a land card from your hand onto the battlefield tapped") became an item of my draw. Its land entry read as a card move,
and Sand Scout's `GraveyardMovesOnly` filter (#8403) couldn't set it aside.

**`TriggeredAbility.DrawWatch{YouDraw}`** declares, as data beside `AppliesTo`, that a row sees only cards its
controller draws, as `LifeWatch.YouGain` does for gains (#7820). `effects.WhenYouDrawOnly` sets it, and
`effects.WheneverYouDraw` and the shared second-draw, seek-out and first-draw helpers use it. The check reads it twice:

- `inducedDrawItemsLocked` builds such a row's items for its controller's draws only. A row with no item left is still
  one the reactor rule sets aside: it triggers on nothing the batch does.
- `reactorLocked` sets such a row aside (`yourDrawSetAside`) when a draw is the only kind it watches that the batch
  causes, every item says who draws, and its controller isn't one of them. That covers rows the induced read refuses: a
  target (Niv-Mizzet), a "you may", an intervening "if".

119 catalog rows declare it. `TestYouDrawOnlyRowsDeclareDrawWatch` fails on a row that watches only draws, matches its
controller's and no other player's, and doesn't declare it. `TestDrawWatchRowsMatchOnlyTheirControllersDraws` fails on
a declared row that matches another player's draw, or none of its controller's. The probe draws for each player with
one to six cards drawn this turn, on either player's turn, every player at max speed.

### Tests

`effects/tests/to/trigger_independence_you_draw_trig161_test.go`: Skullclamp's draw and Pitiless Plunderer's Treasure
beside an opponent's On the Trail and Sand Scout don't ask, and beside an opponent's Niv-Mizzet, Parun don't ask. Both
asked on develop. Beside my own On the Trail or my own Niv-Mizzet the batch still asks.

**Back-out.** Dropping the two reads brings the prompts back. The declarations then do nothing.

## Amendment 2026-12-29 (hundred and thirty-seventh) — a token replacement that sees only its controller's tokens (#10130) · Accepted · S75

trig162's team-table audit found an opponent's Chatterfang, Squirrel General asking 11 times across three seats of one
Emperor game (seed 162651): "Chatterfang watches tokens being created" beside two Treasure makers, or a Treasure maker
and Zulaport Cutthroat. Chatterfang's replacement reads "If one or more tokens would be created **under your
control**", so another player's tokens are none of its business, but its row declared only `Watches:
EventTokenCreated`, and `reactorLocked` counted it for any batch that created a token, whoever made it. A table with
more opponents (Emperor's five, a team's two) pays for that more often.

**`ReplacementEffect.TokensUnderControllerOnly`** declares that the replacement watches only token creations (its
`Watches` is exactly `EventTokenCreated`) and that its `AppliesTo` is false for a creation under any player but the
source's controller. `reactorLocked` reads past such a battlefield replacement (`tokenReplacementSetAside`,
`game/trigger_scaling_replacement.go`) when the batch's entries are all known and none of them is a token entering under
that controller. Every token step and token copy records its entry with its creator as controller (CR 111.2), and so does
a token adder that `scalingReplacementSetAside` reads past (`tokenAdderEntriesLocked`), so any creation the replacement
could apply to is one of them. A batch that creates one there still asks. A change of the source's controller partway
through the batch is the rules flag's, as for `ScalesOnly`. Unlike `ScalesOnly`, the declaration says nothing about what
the replacement does, so it is sound for a "may" (Esix) and for one gated by game state (a solved Case): a replacement
that applies to no event in the batch changes nothing, whatever it would do.

Ten rows declare it, each checked against its oracle text: Chatterfang, Queen Allenal of Ruadach, Ojer Taq, Donatello,
Case of the Pilfered Proof, Draconic Visitor, Hosting Season, Tippy-Toe, Worldwalker Helm and Esix, Fractal Bloom.
Fisher's Talent's level-gated rows aren't declared: the conformance probe can't reach them.

### Tests

- `effects/tests/to/tokens_under_controller_only_test.go`: every declaration watches exactly `EventTokenCreated`,
  applies to some creation under its controller and to none under another player, before and after the board is
  reshaped, and to no other kind of event. A filter on any creator, a second watch and a row that never applies are each
  caught. A granted row may not declare it.
- `effects/tests/to/trigger_independence_chatterfang_trig162_test.go`: an opponent's Chatterfang beside my Pitiless
  Plunderer and Zulaport Cutthroat doesn't ask (on develop it asked "Chatterfang watches tokens being created"), I get
  one Treasure and no Squirrel, and the opponent loses 1. Under my own control it still asks and adds a Squirrel.

**Back-out.** Dropping the field from the rows brings the prompts back.

## Amendment 2026-12-29 (hundred and thirty-eighth) — "Do this only once each turn" declares its tally (#9977) · Accepted · S75

The hundred and thirty-first amendment left Nykthos Paragon asking beside Ajani's Pridemate: *"Whenever you gain life,
you may put that many +1/+1 counters on each creature you control. Do this only once each turn."* Its body was a
closure that read and wrote a per-turn tally, so no footprint described it.

1. **`FootprintCondOnceEachTurn`.** A condition step: the item's source's controller has not yet taken the item's
   once-each-turn action this turn (CR 603.2h). The steps after it are what the item does while the tally is unset,
   and the item writes the tally as it takes them. The tally is the engine's per-object one
   (`Game.InstructionDoneThisTurn`), keyed on the object the item came from, so only another item of the same row of
   the same object reads or writes it. The step adds no object read and doesn't set `ownReads`.
2. **Two items of the row tie** (`onceEachTurnTie`). Two items of one row of one object in a batch ask, as a
   `condition` reason ("Nykthos Paragon's trigger counts its once-each-turn use as it resolves…"), when their events
   carry different amounts or either reads its own event. Two that are the same take the same action whichever
   resolves first, so they don't ask. The tie is read for a mixed batch and for an identical one
   (`identicalBatchOrderShowsLocked`), which before this skipped two Paragon triggers from gains of 3 and 2.
3. **A tally already set** makes the item do nothing in every order. The described steps overstate it, which only
   costs a prompt.
4. **Plus-counter batches.** `plusCounterOnlyAccess` passes over a `FootprintCondOnceEachTurn` step (doing nothing
   commutes with anything) and accepts a counter step whose amount is `AmountFromEvent` (read as at least 1). So the
   Paragon's counters on Ajani's Pridemate commute with the Pridemate's own counter.
5. **Steps.** `effects.OnceEachTurn{Done, Then}` declares the condition and then each `Then` step.
   `CounterOnEachCreatureYouControl.ThatMany` is "that many" counters, the event's amount (`AmountFromEvent`). The
   "you may" stays the row's `OptionalPrompt` (CR 603.5): a "no" never reaches the step and leaves the tally alone,
   as before. Nykthos Paragon's body is now `Do(OnceEachTurn{…, CounterOnEachCreatureYouControl{ThatMany: true}})`;
   its `AppliesTo` still reads the tally, so no trigger is made once the counters are down.

No snapshot, wire or closure-field change.

### Tests

- `effects/tests/to/trigger_independence_paragon_9977_test.go`: the Paragon beside Ajani's Pridemate after a gain of 3
  doesn't ask, and both orders end alike (it asked on develop). Two Paragon triggers from gains of 3 and 2 ask, with
  or without the Pridemate, and the two orders give different games. Two from gains of 2 and 2 don't ask. A second
  gain later in the turn makes no trigger.
- `game/once_each_turn_footprint_test.go`: the step reads nothing else, and the tie table (one item, one size, two
  sizes, beside another row, two source objects).
- `effects/tests/ex/footprint_conformance_once_each_turn_9977_test.go`: `OnceEachTurn` and
  `CounterOnEachCreatureYouControl:that-many`.

**Back-out.** Putting the closure back on Nykthos Paragon brings the prompt back.

## Amendment 2026-12-29 (hundred and thirty-ninth) — a finality permanent beside a self-only CDA or an anthem it survives without (#10123) · Accepted · S75

trig162's team audit found a finality counter (CR 122.1h) asking for batches that only pumped, drew, milled, exiled
the top of a library or made tokens, on a board where nothing could put that permanent into a graveyard. The batch
spared every permanent it didn't write (`sparesUntouched`), but `boardPropsLocked` reported the board `open`: some
layer-7 static on it didn't declare what it reaches, so `staysOnBattlefieldLocked` couldn't vouch for the finality
permanent's toughness.

On the precon tables the open statics include characteristic-defining abilities that set their own source's power and
nothing else: Smoldering Stagecoach's "power is equal to the number of instant and sorcery cards in your graveyard"
(Quick Draw, one of the decks Dire Fleet Daredevil is in) and Nighthawk Scavenger's "1 plus the number of card types among
cards in your opponents' graveyards" (Most Wanted). Neither declared `StaticAbility.SelfOnly`, so each was read as a
static that might lower any permanent's toughness. So do the tribal lords of Ahoy Mateys, the deck whose Admiral Brass
puts the finality counters on the Pirates it returns: Merrow Reejerey's "other Merfolk you control get +1/+1" and the
like. trig162's shuffled tables weren't committed, so the 162450 board couldn't be replayed exactly; these are the
open statics of the decks it names.

A local replay names more. Six Emperor games (seeds 166050–166055) on a table of the four decks that make finality
counters (Ahoy Mateys, Quick Draw, Revenant Recon, Death Toll) plus Most Wanted and Desert Bloom gave five finality
refusals: Nightmare Shepherd under Dune Chanter's "are Deserts in addition to their other types" (read as a card-type
change), twice; Demolisher Spawn, the issue's 162150 permanent, under Marshal's Anthem (a +1/+1 that declares no
`Anthem`) and with an attachment's fixed bonus on it, twice; and Malcolm, a legend, while something entered. None of
those is settled here (see "Still open").

1. **The registry declares it** (`effects.classifySelfOnly`, run by `FileDef`). A static whose `AppliesTo` is
   `effects.SelfOnly` itself (compared by code pointer, as `classifyKeywordBlind` and `classifyFixedPT` compare theirs)
   applies to no object but its own source, which is what `SelfOnly` declares. The filed def's slice is copied; the
   card file's own is untouched. Every reader of `SelfOnly` (`reachesOnlyItsSource`, `enteringToughnessStaticLocked`,
   `boardTypeChangesLocked`, `staticReachesRuleSource`, evolve's `staticsReadByLocked`, the entry-grant and devotion
   reads) asks only whether the static can reach another object, so the declaration is true for all of them.
2. **Nighthawk Scavenger** declares `SelfOnly` by hand: its `AppliesTo` is its own closure.
   `TestSelfOnlyStaticsApplyToTheirSourceOnly` holds it.
3. **An anthem is bounded, not refused.** `boardPropsLocked` sets aside a declared anthem that gives a fixed +P/+T with
   a toughness of 0 or more (`StaticAbility.Anthem`, CR 613.4c; `raisesToughnessOnly`) and adds its toughness to
   `boardProps.anthemToughness`. Such a static can lower a permanent's toughness only by ceasing to apply to it, and
   then by its own amount at most; applying to more only raises it. So `staysOnBattlefieldLocked` vouches for a
   permanent whose toughness, less every such anthem's on the board, is still more than the damage marked on it: the
   bound `staticReachesRuleSource` already puts on a rule source (#8616's `sturdy`). One the anthems keep alive is
   refused, as before.
4. **Still open, on purpose.** A static that reaches other permanents and doesn't declare a fixed amount (`FixedPT`)
   and isn't such an anthem still opens the board: "-1/-1 for each …" can lower a finality permanent's toughness when
   the batch changes its count. So does a static of the finality permanent's own (`ownStaticsMayKill`), a lord with a
   finality counter included. Reading which counts a batch changes needs a declaration no static has yet. Two
   declarations the replay points at are left out on purpose: `SubtypesOnly` on Dune Chanter's Deserts breaks
   `TestSubtypesOnlyStaticsGiveOnlyLandTypes` (its readers take such a static to give basic land types only), and
   `Anthem` on Marshal's Anthem changes what the bot casts first (`TestAKickedCastPutsCobraAheadOfTheLand7995`), a
   heuristic question for another lane.

No snapshot, wire or closure-field change.

### Tests

- `effects/tests/to/trigger_independence_finality_open_static_10123_test.go`: Uro's pair beside Smoldering Stagecoach
  or Nighthawk Scavenger and a 3/3 with a finality counter doesn't ask, and both orders end alike (each asked once on
  develop). Beside Night of Souls' Betrayal it still asks. A 1/1 Merfolk with a finality counter under Merrow Reejerey doesn't ask (asked on develop); with 1 damage marked, so that the anthem keeps it alive, it asks. The Stagecoach's filed static is `SelfOnly` and its card
  file's isn't changed; Night of Souls' Betrayal's isn't `SelfOnly`.

- The replay above, on develop and on this change: the same 52 records (40 asked, 12 automatic), and the same five
  finality refusals, since none of its five has a self-only CDA or a declared anthem as its cause.

**Back-out.** Removing `classifySelfOnly` from `FileDef`, the Scavenger's declaration and the anthem skip in
`boardPropsLocked` brings the prompts back.

## Amendment 2026-12-29 (hundred and fortieth) — cumulative upkeep, echo and fading declare their steps (#9493) · Accepted · S75

trig118's upkeep audit (#9311) found the keyword upkeeps asking "The game can't yet compare" in batches whose orders
gave the same board: Mystic Remora 34 times, Fyndhorn Pollen 29, Tombstone Stairwell 12 (cumulative upkeep, CR
702.24a), Saproling Burst 33 (fading, CR 702.32a) and Basalt Gargoyle 23 (echo, CR 702.30a). Each was a hand-written
closure.

**Cumulative upkeep and echo** are now Do steps (`effects.CumulativeUpkeepStep`, `effects.EchoStep`) whose footprints are
steps the check already reads, the shape of #9282's "sacrifice it unless you pay" rows: the age counter
(`FootprintCounterOnSource`, cumulative upkeep only), the payment (`FootprintMayPayMana`, which makes the item one its
controller decides), and the sacrifice a decline makes (`FootprintSacrificeSource`). The payment is declared at the
printed cost per counter: what the check reads of a payment is whether the payer's mana can change, not how much is
owed. Two new steps say what each keyword announces as it is answered, for the rows that watch it:
`FootprintAnnounceCumulativeUpkeep` (paid or not paid, with the age count: Balduvian Fallen, Heart of Bogardan) and
`FootprintAnnounceEchoPaid` (Shah of Naar Isle). Only a payment of mana alone is declared: Thought Lash's library exile,
a sacrifice, a discard, life, a coin flip, Braid of Fire's added mana and an echo whose cost is worked out as it
resolves (`EchoX`, `EchoPayment`) keep their prompt. The intervening "if" of echo reads the source's control history,
which only a step that writes the source can change, and the sacrifice already reads it.

**Fading** has its own step, `FootprintRemoveFadeCounterOrSacrificeSource` (`effects.FadingUpkeepStep`), rather than a
wider `FootprintRemoveCounterFromSource`: `inertCounterKind` still refuses a fade counter for the generic step. The step
reads and writes the source and its counters. With a fade counter on the source it is the removal alone, because only
another item that writes the source could take that counter first, and that ties anyway; with none, it is
`FootprintSacrificeSource`. It is refused while a permanent linked to the source is on the battlefield (Saproling
Burst's Saprolings, CR 607.1d, whose size is its fade counters) and while the source has a static ability of its own.

None of the three steps shows a hidden card or leaves a choice to a player, so `footprintReveals` and
`footprintDecides` count none of them; the one decision is the payment's.

### What still asks, on purpose

- A cumulative upkeep or echo beside a draw or a scry (#7821: a card shown first can change the answer), beside another
  payment or a Treasure, or beside a permanent entering under its payer (#8508's mana rule).
- Fyndhorn Pollen: its "All creatures get -1/-0" leaves with it when its upkeep is declined.
- Saproling Burst with its Saprolings out, and Saproling Burst at its last upkeep, where its own "leaves the
  battlefield" row watches the sacrifice.
- Tombstone Stairwell: its other upkeep row, the Tombspawn maker, is still a closure.

### Tests

- `effects/tests/ex/footprint_conformance_keyword_upkeeps_9493_test.go`: each step paid and declined, or with a counter
  and without, does only what it declares. The fading step refuses a source with a linked Saproling.
- `effects/tests/to/trigger_independence_keyword_upkeeps_9493_test.go`: Mystic Remora, Saproling Burst and Basalt
  Gargoyle beside each neighbour on #9494's table. The quiet batches asked on develop and now open no prompt, with one
  final state in both orders; the batches above still ask.

**Back-out.** Putting the closures back as the rows' effects brings the prompts back.

## Amendment 2026-12-29 (hundred and forty-first) — a read of the artifacts you control, past pumps (#9883) · Accepted · S75

The data144 lane's games (#9883) asked "The game can't yet compare Pyreswipe Hawk's trigger with the others" five times:
three Hawks attacking together at 14411801, two at 14411803, and a Hawk beside Hermes, Overseer of Elpis' scry 2 at
14410500. "Whenever this creature attacks, it gets +X/+0 until end of turn, where X is the greatest mana value among
artifacts you control" was a closure. Each Hawk pumps only itself, and none of the batch touches an artifact, so the
order can't show.

**`FootprintCondArtifacts`** is a narrower `FootprintCondBoard`, as `FootprintCondLands` is for lands (#8572): a fact
about the artifacts the item's controller controls, which they are and their mana values, read through the layers as
the item resolves. It sets `triggerAccess.artifactValueReads`. Another item conflicts with it when
`changesArtifactsOfLocked` says it can change that set:

- a subtype grant, or anything `countMayChangeLocked` (#9494) counts as changing a count of permanents that reads card
  types: a write to a permanent, a counter, a permanent leaving, a change of control, an entry the footprint doesn't
  type, a legendary token, or a static that could carry an arrival to a permanent already there;
- with one widening. An item whose every step is a pump until end of turn or a condition changes no card type and no
  mana value (CR 613.4c), so its pumps are read past unless one is of an artifact the reader's controller controls, or
  of an object the check can't find. `markRulesLocked` has already counted each pumped object as written, which is why
  the item must be pumps alone. A pump of a rules-bearing creature (`pumpRules`) isn't read past.

An entry that may be an artifact under the reader's controller (a Treasure, a Clue, an untyped entry) is
`entryJoinsReadSetLocked`'s, and a player who can be eliminated takes the set along, as for `landReads`.
`artifactReads` (#9494's count of artifacts, for upkeep mana rows) is left as it was.

**`effects.ThisGetsGreatestArtifactManaValueUntilEOT`** is Pyreswipe Hawk's attack trigger as a step. It declares
`CondStep(FootprintCondArtifacts, 0)` and then `FootprintPumpSource`. +X/+0 never lowers toughness.

### Tests

- `game/artifact_reads_footprint_test.go`: two artifact readers pumping non-artifacts don't conflict, and neither does a
  pump of another creature. A pump of an artifact creature, a counter on an artifact and a Treasure entering under the
  reader's controller each still conflict.
- `effects/tests/to/trigger_independence_pyreswipe_hawk_9883_test.go`: two Hawks attacking with a {3} artifact don't ask
  (on develop they asked "can't yet compare Pyreswipe Hawk's trigger"), and each ends at 7 power. A Hawk beside Hermes'
  scry doesn't ask. Beside Goldspan Dragon's Treasure it still asks.
- `effects/tests/ex/footprint_conformance_artifact_pump_9883_test.go`: the step's conformance case, with a {3} artifact
  on the board.

**Back-out.** Putting the closure back on Pyreswipe Hawk brings the prompts back.

## Amendment 2026-12-30 (hundred and forty-second) — Scourge of Fleets' bounce, and its token copy beside Arixmethes (#8616) · Accepted · S75

#8616's probe (each creature and artifact of `preview-nauctis-sea-monsters` cast beside Salinae, the Ocean Mother and
an Arixmethes, Slumbering Isle with four slumber counters) still asked for Salinae's copy of Scourge of Fleets: "A token
these triggers create watches permanents entering the battlefield". The copy's "When this creature enters, return each
creature your opponents control with toughness X or less to its owner's hand, where X is the number of Islands you
control" was a closure, so `addTokenCopyLocked` couldn't fold it. Arixmethes' trigger only takes a counter off
Arixmethes. While a counter stays on it, Arixmethes is a land with no subtype in either order, so it never counts as an
Island, and it is its controller's own permanent, which the bounce never returns. The order can't show.

**`FootprintBounceOpponentsCreaturesByIslands`** (`game/island_bounce_footprint_8616.go`) is the bounce as a step. It reads
neither its source nor its targets, so `foldableTokenEntryStep` lets a token copy's row fold into the item that makes the
token, as a draw or a token does.

- **Reads.** It reads each Island its controller controls, and each creature an opponent of theirs controls (toughness,
  through the layers: `charReads`). It also reads any permanent whose own type static applies while a counter is on it
  (`StaticAbility.WhileOwnCounter`) and could put it in either set. A slumbering Arixmethes is read past: it is no Island
  now, its static sets its subtypes to none, and its printed type line has no Island, so it is no Island with the
  counter or without it.
- **Writes.** It writes each creature the count reaches. A nontoken card moves to its owner's hand, which is a hand
  move for that player. A token ceases to exist (CR 111.7). It emits the zone move, the leave and the unattach, and a
  removal that can shrink a creature is `removalMayShrinkLocked`'s.
- **Refusals.** It refuses while a static on the board could give or take a card type or a subtype
  (`boardTypeChangesLocked`: Stormtide Leviathan's "all lands are Islands"), or could change text (layer 3). It also
  refuses while the source's own text names another land type (CR 612.2), and while a permanent has a type static of its
  own that isn't gated by its own counter, which may read the board. It refuses while a creature's toughness isn't
  known, and while an opponent's commander would return: its owner may put it into the command zone instead (CR
  903.9b), a choice the step doesn't describe.

**`islandBounceConflictLocked`** covers what the object ties miss. Another item conflicts with the step when it does
any of these:

- grants a type, changes control, or bears rules;
- puts a permanent onto the battlefield that could be an Island under the step's controller, or a creature under one of
  their opponents (an entry the footprint doesn't place counts as anyone's);
- writes a land of the step's controller that is no Island now, by more than counters on or off its source;
- can take a player out of the game, whose permanents then leave and come back (CR 800.4a).

The reason shown is "… trigger counts your Islands and your opponents' creatures as it resolves, and another of these
triggers can change it."

**`effects.BounceOpponentsCreaturesByIslands`** is the closure as a `Do` step, unchanged in what it does. Scourge of
Fleets uses it.

### Tests

- `effects/tests/to/trigger_independence_scourge_copy_8616_test.go`: Salinae's copy of Scourge beside Arixmethes (four
  counters, two Islands, an opponent's 1/1 and 5/5) doesn't ask. On develop it asked. The 1/1 returns, the 5/5 stays, and
  Arixmethes has three counters left. With the last slumber counter, or with Stormtide Leviathan out, it still asks.
- `game/island_bounce_footprint_8616_test.go`: beside a life gain, a Bird token under its controller, or a counter
  taken off a Forest, it doesn't conflict. Beside a tapped Forest, an Island token, a Bird token under an opponent, or
  a counter on a creature the count reads, it does.
- `effects/tests/ex/footprint_conformance_island_bounce_8616_test.go`: the step's conformance case, plus refusals for
  an opponent's commander and Stormtide Leviathan. A slumbering Arixmethes isn't refused.

**Back-out.** Putting the closure back on Scourge of Fleets brings the prompt back.

## Amendment 2026-12-30 (hundred and forty-third) — a team pump narrowed to a subtype or to the attackers (#8852) · Accepted · S75

#8852's group 2 were triggered team pumps written as `Do(BoostUntilEOT{Match: …})` over a narrower set than "creatures you
control": Riot Ringleader's and Goblin General's subtype, Flowerfoot Swordmaster's Mice, and the attackers of Iroh,
Firebending Instructor, Pianna, Nomad Captain and General Thunderbolt Ross. They declared nothing, so each asked "The game
can't yet compare X's trigger with the others" beside every trigger in its batch: Riot Ringleader beside Goblin General,
Iroh beside Pianna.

`FootprintPumpEachCreature` (the hundred and tenth amendment) now reads two existing `FootprintStep` fields:

- **`Subtype`** ("Human creatures you control get +1/+0"). Every creature the controller controls is still declared read
  and pumped, which can only ask more. What changes is the set that can grow: an item that puts a creature onto the
  battlefield under that player joins it only if the creature may have the subtype (`subtypeReads`, as for
  `FootprintCounterOnEachSubtype`, #8298), read through the source's text as it is now. An entry the footprint doesn't
  type, or one while a static could change types, may have it.
- **`Attacking`** ("attacking creatures get +1/+1"). The set is every attacking creature, whoever controls it (a
  teammate's attackers too in Two-Headed Giant's combined attack, CR 805.10b), the source included: `addAttackerSetReadLocked`'s read
  (`allAttackersRead`, every player still in the game, whether each is a creature through the layers), each attacker
  pumped. **Why the set can't grow, except by a token created attacking:** a permanent put onto the battlefield isn't
  attacking unless the effect that puts it there says so (CR 506.3), so only an item that creates a token attacking
  (Satya's copy, Soaring Lightbringer's Glimmer) adds one, and `allAttackersRead` already conflicts with it. An attacker
  that leaves, or stops being a creature, is an object tie on a creature already read. The two narrowings aren't
  combined: a step with both declares nothing.

A negative value still declares nothing, as for every pump step: it can kill. `effects.PumpEachCreatureYouControl` takes
`Subtype`; `effects.AttackingCreaturesGetUntilEOT` is the attackers' pump with the source (`OtherAttackersGetUntilEOT`,
#8508, leaves it out).

### What still asks, on purpose

- **Kangee, Sky Warden** ("attacking creatures with flying", "blocking creatures with flying") and **Telim'Tor**
  ("attacking creatures with flanking"). Their set is narrowed by a keyword, and the keyword-grant class
  (`keywordTieSteps`, `keywordBlindSteps`) reads `FootprintPumpEachCreature` as a step that reads no keyword. Beside a
  grant of flying the order can show, so these stay closures until the step declares a keyword read.
- Negative pumps (Havoc Demon, Elvish Dreadlord and the rest), as before.

### Tests

- `effects/tests/to/trigger_independence_narrow_team_pump_8852_test.go`: the six rows declare the step, and Hero of the
  Pride's heroic beside Monastery Swiftspear's prowess (group 1) doesn't ask. Riot Ringleader
  beside Goblin General and Iroh beside Pianna don't ask (on develop both asked "can't yet compare"), and each creature
  ends at the right power. Riot Ringleader beside Soaring Lightbringer's attacking Glimmer doesn't ask; Iroh beside it
  still asks, and both still ask beside Satya's attacking copy of a Human.
- `effects/tests/ex/footprint_conformance_test.go`: `PumpEachCreatureYouControl:subtype` and
  `AttackingCreaturesGetUntilEOT`.

**Back-out.** Putting the `BoostUntilEOT` back on the six rows brings the prompts back.

## Amendment 2026-12-30 (hundred and forty-fourth) — Ukkima's leave trigger and Jyoti's land-creature pump (#9903) · Accepted · S75

The bot291 lane's precon games (#9903) asked "The game can't yet compare X's trigger with the others" for two closures
whose batch couldn't change with the order: Ukkima, Stalking Shadow's leave trigger beside Skullclamp's draw and Mari's
exiles (seeds 91000 t13, 92303 t11), and Jyoti, Moag Ancient's beginning-of-combat pump beside Desert Warfare's Sand
Warriors (91204 t10).

- **Ukkima** ("When Ukkima leaves the battlefield, it deals X damage to target player and you gain X life, where X is its
  power"). `AmountFromDepartedSourcePower` (#8684's reading of Heartfire Hero) now sizes a
  `FootprintDamageTargetPlayer` and a `FootprintGainLife` step too: X is the power the source left with (CR 608.2h), read
  by `footprintDepartedSourcePowerLocked`, so nothing in the batch can change it, and the step is refused as before when
  the triggering object isn't the source, the record is missing, damage is replaced on the board or X isn't above zero.
  `effects.ItLeftDealsItsPowerToTargetPlayerAndYouGainThatMuch` declares both. A step with the flag is never folded
  into a token's maker (`foldableTokenEntryStep`).
- **Jyoti** ("land creatures you control get +X/+X until end of turn, where X is Jyoti's power"). A new
  `FootprintStep.LandCreatures` narrows `FootprintPumpEachCreature` (the hundred and forty-third amendment) to the land
  creatures: every land and creature the controller controls is read (an item that animates a land, or makes a creature
  a land, writes it), every creature of theirs is declared pumped, which can only ask more, and the set that can grow is
  a land entering (`landSetReads`). `AmountFromSourcePower` on the step reads the source's power through the layers
  (`footprintSourcePowerLocked`) and refuses a power that isn't above zero, which could lower a toughness. Such a pump
  reads the power another pump of the source changes, so it is no `pumpOnlyStep`: `pumpsCommuteOn`, `ptAddOnlyAccess`
  and `pumpsAndConditionsOnly` don't read it as a constant pump. `effects.LandCreaturesYouControlGetSourcePowerUntilEOT`
  declares it.

### What still asks

- Jyoti beside a counter or pump on itself (Zimone's counter), beside a land entering, and beside Aurora Shifter's copy,
  which can make the Shifter a land creature and is itself undescribed.
- **Dragon Tempest** and **Floriferous Vinewall** stay closures. Dragon Tempest's damage is dealt by the entering Dragon,
  not the item's source, and its X counts Dragons you control; beside its own haste grant to that Dragon, the grant's
  write of the dealer ties with the damage read, so it needs a subject-dealer damage step with a subtype count and
  `damageSourceSpared` widened to a subject dealer. Vinewall's take is a keyed `TakeFromLibraryToHand` (a land only, "you
  may", the rest to the bottom in a random order) that reveals what it takes, which `FootprintDigToHand` doesn't emit.

### Tests

- `effects/tests/to/trigger_independence_ukkima_9903_test.go`: Ukkima, grown by three counters, dies beside Pitiless
  Plunderer's Treasure and doesn't ask (on develop it asked "can't yet compare Ukkima's trigger"); the opponent takes X
  and I gain X.
- `effects/tests/to/trigger_independence_jyoti_9903_test.go`: Jyoti beside Goblin Rabblemaster's Goblin doesn't ask (on
  develop it asked), and the Forest Dryad gets +4/+4; beside Zimone's counter on Jyoti it still asks, not as undescribed.
- `game/pump_only_step_9903_test.go`: a pump sized by its source's power is no pump-only step.
- `effects/tests/ex/footprint_conformance_test.go`: `ItLeftDealsItsPowerToTargetPlayerAndYouGainThatMuch` and
  `LandCreaturesYouControlGetSourcePowerUntilEOT`.

**Back-out.** Putting the closures back on Ukkima and Jyoti brings the prompts back.

## Amendment 2026-12-30 (hundred and forty-fifth) — Rampaging Ferocidon's ping, Overclocked Electromancer's doubling, and two seven-lands landfall rows (#9992) · Accepted · S75

trig148's audit (#9992 section 2) found two closures that asked "The game can't yet compare X's trigger with the others"
where the order couldn't change the game: Rampaging Ferocidon's entry ping beside Topography Tracker's Map and Llanowar
Reborn's graft (seeds 248600 T8, 248606 T9 and T10), and Overclocked Electromancer's attack trigger beside Stone Idol
Generator's energy (148502 T8, 148503 T8).

- **Rampaging Ferocidon** ("whenever another creature enters, this creature deals 1 damage to that creature's
  controller"). A new step kind, `FootprintDamageSubjectController` (`game/subject_controller_damage_footprint.go`): the
  item's source deals N damage to the entering object's controller as it entered, read off the trigger's snapshot
  (`TriggerContext.Object.Controller`), so the player is fixed before the batch exists. It is then
  `FootprintDamageDrawer`'s damage for that one player: refused with no entry or no snapshot, or once that player has
  left the game; held to `footprintDamageSourceLocked`'s damage-source questions; listed in `playerDamageSteps` and
  `fixedDamageSteps`, and as revealing and deciding nothing. `effects.DamageTheEnteringCreaturesController` declares it.
- **Overclocked Electromancer** ("whenever this creature attacks, double its power until end of turn") is now the
  existing `effects.DoubleThisPower` step, which declares `FootprintDoubleSourcePower` (#7836). `DoubleThisPower` reads
  the power through `DoubledBy`, as the closure's `DoublePowerUntilEOT` did: it recomputes stale layers and does nothing
  for a source that isn't a creature on the battlefield any more, besides the same-object check it already had (CR
  400.7). Devilish Valet and War-Trained Slasher use the same step.
- **Nissa, Vastwood Seer** and **Twists and Turns** (#9992 section 1, "whenever a land you control enters, if you control
  seven or more lands, …") declare `EntryWatch{Land, YourControl}` through a new `effects.WithEntryLand`, as
  `effects.Landfall` does. trig149 left them for their intervening "if", but that is read only once a land has entered
  (CR 603.4): a batch that puts no land onto the battlefield can't trigger either row, whatever it does to the lands
  already there. `TestEntryWatchRowsMatchOnlyTheirFilter` holds both. Both are now landfall rows (`IsLandfallRow`), which
  they are.

### What still asks

- Ferocidon beside any row that watches damage or life changing, which reacts to the ping.
- The Electromancer beside a counter or pump on itself: the doubling reads its power.
- Miirym, Ainok Strike Leader and Rose Room Treasurer stay as #9992 lists them.

### Tests

- `effects/tests/to/trigger_independence_ferocidon_electromancer_9992_test.go`: an opponent's Bear token entering
  beside my Ferocidon and an entry counter doesn't ask (on develop it asked "can't yet compare Rampaging Ferocidon's
  trigger"), and the Bear's controller takes 1; beside a damage watcher it still asks, for a reason read off the
  footprint. The Electromancer attacking beside an each-opponent drain doesn't ask (on develop it asked) and ends at 4
  power; beside a counter on each creature I control it still asks.
- `effects/tests/to/trigger_independence_seven_lands_9992_test.go`: an opponent's Nissa or Twists and Turns beside my
  Tireless Tracker's Clue and Tatyova doesn't ask (on develop each asked "… watches permanents entering the
  battlefield"); beside Life and Limb, which can make the Clue a land, it still asks.
- `effects/tests/ex/footprint_conformance_test.go`: `DamageTheEnteringCreaturesController`.

**Back-out.** Putting the closures back on Ferocidon and the Electromancer, or dropping `WithEntryLand` from Nissa and
Twists and Turns, brings the prompts back.

## Amendment 2026-12-30 (hundred and forty-sixth) — Ainok Strike Leader's Goblins attacking each opponent (#9992) · Accepted · S75

trig148's audit (#9992 section 2) found Ainok Strike Leader's "for each opponent, create a 1/1 red Goblin creature token
that's tapped and attacking that player" asking "The game can't yet compare Ainok Strike Leader's trigger with the
others" beside Nelly Borca's suspect-and-goad, Skysovereign's 3 damage and Frontier Warmonger's menace (148203 T6, 248704
T7, 248707 T12). It was a closure.

- A new `FootprintStep.TokenAttackingEachOpponent` marks a `FootprintCreateToken` step that makes N tokens for each
  opponent of the item's controller still in the game, tapped and attacking that opponent, created by the controller.
  How many there are reads who the opponents are, as `FootprintCondOpponents` does (`playerReads` of each), so an item
  that could take an opponent out of the game keeps the elimination rule asking. A step with no opponent left, or that
  also sets `TokenAttacking`, `TokenForAttacker` or `TokenAttackPick`, is refused. The entry is attacking, so a read of
  the attacking set sees it. The tokens weren't declared as attackers (CR 508.4), so no attack trigger sees them.
  `foldableDiesReturnEntryStep` refuses the flag, since the number is read off the game.
- `effects.CreateTokenAttackingEachOpponent` declares it, and Ainok Strike Leader uses it in place of its closure.

### What still asks

- Ainok beside an item that can take an opponent out of the game, such as a drain on an opponent at 1 life.
- Miirym, Sentinel Wyrm and Rose Room Treasurer stay as #9992 lists them.

### Tests

- `effects/tests/to/trigger_independence_ainok_9992_test.go`: Ainok attacking beside an each-opponent drain doesn't ask
  (on develop it asked "can't yet compare Ainok Strike Leader's trigger"), and makes one tapped, attacking Goblin for each
  opponent. With the opponents at 1 life it still asks, for a reason read off the footprint.
- `effects/tests/ex/footprint_conformance_test.go`: `CreateTokenAttackingEachOpponent`.

**Back-out.** Putting the closure back on Ainok Strike Leader brings the prompt back.

## Amendment 2026-12-30 (hundred and forty-seventh) — a SubtypesOnly static may give any land type (#10123) · Accepted · S75

The hundred and fourth amendment (#8817) read past a `SubtypesOnly` static beside a set counted by creature type, on the
promise that such a static gives only basic land types (`TestSubtypesOnlyStaticsGiveOnlyLandTypes`). The reason it is
sound is wider than the promise: a land type is never a creature type (CR 205.3), so no set the check counts by creature
type can gain or lose a member through one. The promise is now "only land types" (CR 205.3i's list, `game.IsLandType`),
and the readers' comments say so. No reader changes: none of them names a land subtype.

**Dune Chanter** ("lands you control and land cards you own that aren't on the battlefield are Deserts in addition to
their other types") declares `SubtypesOnly` on both statics. Before, they read as card-type changes, so
`boardPropsLocked` found the board open and `staysOnBattlefieldLocked` couldn't vouch for a finality permanent the batch
doesn't write (trig166's replay: Nightmare Shepherd beside Dune Chanter, twice). A static that gives only a land type
changes no toughness and makes no card a creature, so CR 122.1h's replacement can't come to apply.

### What still asks

- A finality permanent beside Dune Chanter and a static that lowers toughness (Night of Souls' Betrayal).
- #10123's other causes: Marshal's Anthem declares no `Anthem` (declaring it changes what the bot casts first), and an
  attachment's fixed bonus has no declared amount.

### Tests

- `effects/tests/to/trigger_independence_finality_dune_chanter_10123_test.go`: Uro's pair beside Dune Chanter and a
  finality permanent doesn't ask (on develop it asked) and gives the same game in both orders; with Night of Souls'
  Betrayal it still asks; both Desert statics are declared.
- `effects/tests/st/subtypes_only_land_types_8817_test.go`: a static declared `SubtypesOnly` gives only land types.

**Back-out.** Taking `SubtypesOnly` off Dune Chanter's statics brings the prompts back.

## Amendment 2026-12-30 (hundred and forty-eighth) — a replacement that sees only lands entering (#9896) · Accepted · S75

Horizon Explorer's "lands you control enter untapped" is a replacement that watches zone moves, so the reactor rule
counted it for every batch that moves a card: "Horizon Explorer watches cards changing zones" asked three times in
trig159's audit, beside Lamentation's destroys, Mari's exiles and a sacrifice beside a Lander token, and no item put a
land onto the battlefield.

`ReplacementEffect.LandEntriesOnly` declares that a row watches only zone moves and applies to nothing but a land being
put onto the battlefield (CR 614.1c). `landEntryReplacementSetAside` reads such a row past when the batch's entries are
all known and none can be a land, under any player (`batchEntries.mayLetALandEnter`). A static that could give an
entering token a card type keeps it counted. It's the land-entry twin of `TokensUnderControllerOnly` (#10130). It reads
no controller: the row checks the entering card's controller before the move, which an item putting a card onto the
battlefield under another player's control could make differ from the entry's.
`effects.B16LandsYouControlEnterUntapped` declares it, so Horizon Explorer, Vigorous Farming, The Wandering Minstrel and
Warp Speed do.

### What still asks

- Horizon Explorer beside a batch that puts a land onto the battlefield, under anyone, or whose entries aren't all known.
- #9896's other static and replacement rows (Kinjalli's Sunwing, Curator Beastie, Snake Umbra, Kami of Whispered Hopes,
  Nissa). Each needs its own declaration of what it applies to.

### Tests

- `effects/tests/to/trigger_independence_land_entries_only_9896_test.go`: every declaration applies only to a land entering, mine or an
  opponent's, tapped or not, beside other zone moves and other event kinds, and a wrong declaration is caught.
- `effects/tests/to/trigger_independence_horizon_explorer_9896_test.go`: Horizon Explorer beside Demonic Covenant's
  Demon, mill and sacrifice doesn't ask (on develop it asked); beside Uro's land from hand it still asks.

**Back-out.** Taking `LandEntriesOnly` off the helper brings the prompts back.

## Amendment 2026-12-30 (hundred and forty-ninth) — Cold-Eyed Selkie's "draw that many", and "the same number" settled (#8680) · Accepted · S75

data124's seed 12240101 (#8680) asked "The game can't yet compare Cold-Eyed Selkie's trigger with the others": its "you
may draw that many cards" was a closure.

- `effects.DrawThatMany` is the item's controller drawing its triggering event's Amount, declared as `FootprintDraw`
  with `AmountFromEvent`: the amount was fixed as the trigger was made, so nothing in the batch can change it. Cold-Eyed
  Selkie and Starwinder use it; the "you may" stays the row's `OptionalPrompt`, which `optionalOrderShows` reads.
- `sameOptionalDraw` (#7821's one exception: two optional draws one player decides, "the same number") compared the
  declared steps. Two `AmountFromEvent` draws are equal as declared but draw what each event dealt, so it now also
  compares the settled counts (`draws`). A blind 1 then a 3 after one card aren't the decisions a blind 3 then a 1
  after three cards are, so that pair asks; two of the same size still don't.

### What still asks

- The Selkie beside any other trigger that draws, scries or looks at a hidden card (Jeskai Shrinekeeper, Gonti, Canny
  Acquisitor, Bident of Thassa): that card is seen before its "you may" (#7821). This is the Gonti pair from the seed.

### Tests

- `effects/tests/to/trigger_independence_draw_that_many_8680_test.go`: the Selkie beside Old Gnawbone, and beside
  Starwinder with equal hits, doesn't ask (on develop both asked "can't yet compare"); beside Jeskai Shrinekeeper, and
  beside Starwinder hitting for 3 to its 1, it asks for the "you may" reason.
- `effects/tests/ex/footprint_conformance_test.go`: `DrawThatMany`.

**Back-out.** Putting the closure back on the two cards brings the prompt back; reverting `sameOptionalDraw`'s count
check lets unequal "draw that many" pairs through.

## Amendment 2026-12-30 (hundred and fiftieth) — Norn's Wellspring's scry and Selhoff Occultist's mill (#8726) · Accepted · S75

#8726's library, hand and graveyard group: two death payoffs whose bodies were closures, so beside Blood Artist the
batch asked "The game can't yet compare X's trigger with the others".

- **Norn's Wellspring** ("scry 1 and put an oil counter on this artifact") wrapped `Scry{Player: controller}` in an
  `Instruction`. It is `Do(Scry{N: 1}, CounterOnThis{oil, 1})` now: the same two steps, both already declared.
- **Selhoff Occultist** ("target player mills a card"). A new kind, `FootprintTargetPlayerMills`, is
  `FootprintDamagedPlayerMills` for the item's first player target, found as `FootprintTargetPlayerLosesLife` finds it:
  that player's library and graveyard are touched beyond a draw, the cards reach a graveyard from the library (so it is
  in `graveyardOnlyGrows` and a graveyard watch still asks), and a milled card is public, so `footprintReveals` counts
  it. It decides nothing. An item with no player target, or one whose target has left the game, is refused.
  `effects.TargetPlayerMillsStep` declares it; the other 26 rows built on the `TargetPlayerMills` closure are unchanged.

### What still asks

- Either card beside a "you may" its controller decides (Fecundity's draw): the scry or the milled card is seen first.
- The rest of the group: Spinner of Souls (reveal until a creature card), Death's Oasis (mill, then return a land card
  milled this way) and Grinning Demon Avatar (target opponent discards, a choice no step declares for a target).

### Tests

- `effects/tests/to/trigger_independence_library_payoffs_8726_test.go`: each beside Blood Artist doesn't ask (on develop
  each asked "can't yet compare"), the Wellspring gets its oil counter and one card is milled; beside Fecundity each
  still asks, not as undescribed.
- `effects/tests/ex/footprint_conformance_test.go`: `TargetPlayerMillsStep`.

**Back-out.** Putting the closures back on the two cards brings the prompts back.

## Amendment 2026-12-30 (hundred and fifty-first) — counters on an attached Equipment, and a threshold anthem (#10049) · Accepted · S75

trig154's audit asked two needless prompts this amendment removes. Lost Jitte's "put a charge counter on Lost Jitte"
beside Sword of Fire and Ice's damage and draw, both on one creature hitting a player (seed 154105 T8), and Beastmaster
Ascension's "you may put a quest counter on it" beside another attack trigger (154304 T9). Both rows were closures.
Declared as `Do(CounterOnThis{...})`, each then asked "changes the rules": `objectInertLocked` refuses any object
attached to another (a zone change would unattach it), and any object with a static that reaches other objects
(Beastmaster's +5/+5 to every creature you control at seven quest counters).

- An item whose every step puts counters, of any kind, on permanents (`countersOnlyFootprint`: the `plusCounterSteps`
  kinds with N above zero) moves nothing and attaches nothing. `markRulesLocked` doesn't count its write of a
  permanent as a rules change when `counterWriteInertLocked` holds: the permanent is inert but for two things such an
  item can't change.
  - It is a **noncreature** attached to another. A noncreature's counters change no power or toughness. An Equipment
    with a static of its own (Banshee's Blade's pump per charge counter), or one that is a creature, is refused as before.
  - Its statics declared `StaticAbility.AnthemWhileOwnCounter` (a counter kind) and `AnthemWhileOwnCounterAtLeast` (a
    count, two or more): on or off by nothing but whether the source has that many of its own counters, whatever they
    reach. Adding counters leaves such a static as it was unless the batch carries the count across, and
    `ownCounterThresholdCrossedLocked` reads these statics as it reads `WhileOwnCounterAtLeast` (#8709), so that batch
    keeps asking. Unlike `WhileOwnCounter`, the declaration says nothing about what the static reaches:
    `reachesOnlyItsSource` and `staticReachesRuleSource` don't read it, and a zone change of the source is still a rules
    change.
- Lost Jitte and Umezawa's Jitte declare their counter rows as `Do(CounterOnThis{charge, N})`, which keeps the closure's
  "only if it is still on the battlefield" guard. Beastmaster Ascension's row is `Do(CounterOnThis{quest, 1})` under its
  `Optional` prompt, and its anthem declares `AnthemWhileOwnCounter: "quest"`, `AnthemWhileOwnCounterAtLeast: 7`.

### What still asks

- The Jitte beside anything that reads its counters: Thrummingbird's proliferate on the same creature.
- Beastmaster Ascension at six beside two of its own triggers (they reach seven), and the audit's fifteen copies beside
  Myr Battlesphere, whose attack trigger is still a closure.
- Sword of the Squeak's attach (#10063) changes two hosts; it needs an attach step.

### Tests

- `effects/tests/to/trigger_independence_lost_jitte_trig180_test.go`: Lost Jitte and Umezawa's Jitte beside Sword of
  Fire and Ice don't ask (both asked on develop), the counters land and the Sword deals 2 and draws; Lost Jitte on
  Thrummingbird still asks.
- `effects/tests/to/trigger_independence_beastmaster_trig180_test.go`: Beastmaster Ascension at no counters beside
  Hellrider, two attackers, doesn't ask (it asked on develop), gets two quest counters, and Hellrider pings twice; at six
  it still asks. `TestAnthemWhileOwnCounterStaticsSwitchOnlyAtTheirCount` holds every declaration to its count.

**Back-out.** Dropping `countersOnly` from `markRulesLocked` brings both prompts back.

## Amendment 2026-12-30 (hundred and fifty-second) — Oran-Rief Hydra's "if that land is a Forest" (#8724) · Accepted · S75

Oran-Rief Hydra's landfall puts one +1/+1 counter on it, or two when the land that entered is a Forest. The count
depends on the triggering land's subtypes, and no `FootprintCond` read the object a triggering event names, so the row
was a closure and asked "can't yet compare Oran-Rief Hydra's trigger" beside every other landfall trigger (trig101's
audit; trig174 named the missing condition).

`FootprintCondEnteredSubtype` (`entered_subtype`) is a subtype of the object the item's triggering event names. The
check reads that object (`reads`, from `Trigger.Object` or the event's card), so a step that changes or moves it
conflicts; it sets `ownReads`, since it reads its own event; and it reads the board while a static on the board can
change subtypes (`boardChangesTypesLocked`), as `FootprintCondSourceSize` does for types. An item with no triggering
event is refused. `effects.EnteredHasSubtype{Subtype}` is its `Condition`, read as the item resolves (the subtype a word
of the source's text, CR 612.2). Oran-Rief Hydra is now
`Do(IfElse{Cond: EnteredHasSubtype{"Forest"}, Then: CounterOnThis{+1/+1, 2}, Else: CounterOnThis{+1/+1, 1}})`.

### What still asks

- Oran-Rief Hydra beside an item that changes or moves the land that entered (Amulet of Vigor's untap of a tapped
  land), or beside one that writes the Hydra, as any counter on its source does.
- Undergrowth Champion (its prevention shield) and the rest of #8724's rows.

### Tests

- `effects/tests/to/trigger_independence_oran_rief_hydra_8724_test.go`: the Hydra beside Courser of Kruphix's gain or
  Rampaging Baloths' Beast, with a Forest and with an Island entering, doesn't ask (on develop all four asked "can't yet
  compare Oran-Rief Hydra's trigger"), and gets two counters for the Forest, one for the Island.
- `game/trigger_condition_entered_subtype_8724_test.go`: the condition reads the entered land and its own event, not the
  board; a gain or a token beside it doesn't conflict, a counter on the land does; with no triggering event it is
  refused.
- `effects/tests/ex/footprint_conformance_entered_subtype_8724_test.go`: `If:the entered object's subtype`.

**Back-out.** Putting the closure back on Oran-Rief Hydra brings the prompts back.

## Amendment 2026-12-30 (hundred and fifty-third) — a sacrifice names its leavers; Necromancy's sacrifice is described (#10216, #10049) · Accepted · S75

**Necromancy's "that creature's controller sacrifices it."** The delayed body Animate Dead's family shares
(`attach/sacrifice-the-returned-creature`) declares Sneak Attack's step, `FootprintOfObject(FootprintSacrificeTargets)`,
with the new `FootprintStep.ByItsController`: the creature is sacrificed by whoever controls it then (CR 701.21a), so the
step is described only while it is the item controller's, and refused otherwise. `BodyRef.IgnoresItsEvent` says the
body reads neither its item's `Trigger` nor its `Payload` (the Aura's exit), so an event-fired instance is read as one
fired at a step is.

**A sacrifice names its leavers.** `FootprintSacrificeTargets`, `FootprintSacrificeSource` and
`FootprintSacrificeSourceUnlessEscaped` emit `EventLTB` naming the permanents they can take off the battlefield
(`triggerAccess.creatureLeavers`). Any other `EventLTB` of a possible creature leaves the batch's leavers unknown. Two new
`LeaveWatch` filters read them, in `leaversSetAsideLocked`, beside `LeaveWatch.Creature`:

- `OpponentsOnly`: the row sees only a creature an opponent of its controller controlled (Overseer of the Damned, Fire
  Nation Sentinels). It is set aside when every named leaver is controlled by a player who isn't an opponent.
- `Subtype`: the row sees only a creature with that creature type (Plague Belcher's "another Zombie"). It is set aside
  when no named leaver has it (`Card.HasSubtype`, so a changeling has it), no static on the board changes types, and
  the row's word has no text change.

A leaver is read before the batch resolves. An item that changes it or its controller writes it, which is an object
tie, so the read can't go stale inside the batch. `TestLeaveWatchRowsMatchOnlyTheirFilter` holds both filters to their
`AppliesTo`.

### What still asks

- Necromancy's sacrifice of a creature another player controls, and beside a row that sees it die (Pitiless Plunderer;
  Plague Belcher when it is a Zombie).
- The trig176 audit's batch itself (176206 T12): the creature Necromancy returned is the Overseer of the Damned, with a
  finality counter, so the sacrifice can exile it and the batch asks for that reason, not "can't yet compare".
- Hellkite Tyrant at 176300 T8: the damaged player controls Skullclamp, an Equipment with a triggered ability and a
  static, which `addGainControlOfArtifactsLocked` refuses on purpose.

### Tests

- `effects/tests/to/trigger_independence_necromancy_10216_test.go`: beside Overseer of the Damned's Zombie for an
  opponent's creature it doesn't ask (on develop it asked "can't yet compare Necromancy's trigger") and both orders end
  the same game; a stolen creature, Pitiless Plunderer and Plague Belcher still ask.
- `effects/tests/to/trigger_independence_uro_belcher_10049_test.go`: Uro's pair beside Plague Belcher doesn't ask and
  gives the same game in both orders.
- `effects/tests/ex/footprint_conformance_delayed_test.go`: the body's case.

**Back-out.** Dropping the body's footprint, or the two filters, brings the prompts back.

## Amendment 2026-12-30 (hundred and fifty-fourth) — Noxious Gearhulk's destroy and life (#9881) · Accepted · S75

judged125 (#9881) found Noxious Gearhulk's enters trigger ("you may destroy another target creature. If a creature is
destroyed this way, you gain life equal to its toughness") asking "The game can't yet compare Noxious Gearhulk's trigger
with the others" beside Garruk's Uprising's draw (12500301 T9) and Agate Instigator's 1 damage to each opponent
(12500304 T8). The row was a closure.

- `FootprintStep.AmountFromTarget` marks a `FootprintGainLife` step whose amount is the toughness of the item's chosen
  card target, read through the layers as the item resolves and before an earlier step destroys it. The check reads the
  target and its characteristics (`charReads`), so a counter or pump on the target ties, and the gain counts as one of an
  unknown amount. With no card target the row is refused. Every reader that refuses `AmountFromSubject` as an amount it
  can't fold or compare refuses `AmountFromTarget` too (the cast-amount damage sparing, the counter threshold, the dies
  return and land entry folds, the token-copy entry fold, the player-only step test and the keyword-blind test).
- `effects.DestroyTargetGainItsToughness` declares `FootprintDestroyTargets` and then that gain, as if the destroy
  happens. It does what the closure did: the target other than the source, its toughness read first, the life only if the
  creature left the battlefield. The Gearhulk's "you may" is the plain CR 603.5 one, read as its "yes" (#7821).

### What still asks

- The Gearhulk beside a draw (Garruk's Uprising): the draw first shows its controller a card before the "you may" is
  decided, so it asks with that sentence instead of "can't yet compare", as Rhystic Study beside Niv-Mizzet does.
- The Gearhulk aimed at a creature another item in the batch counts, pumps or puts a counter on (Cathars' Crusade with
  my own creature as the target): the life gained shows the order.
- #9881's other rows: Hammer of Nazahn's attach and Valakut Exploration's end-step sweep need step kinds of their own.

### Tests

- `effects/tests/to/trigger_independence_gearhulk_9881_test.go`: the Gearhulk beside Agate Instigator doesn't ask (on
  develop it asked "can't yet compare Noxious Gearhulk's trigger"), destroys an opponent's 2/3 and gains 3. Beside
  Garruk's Uprising, and beside Cathars' Crusade aimed at my own creature, it still asks, for a reason read off the
  footprint.
- `effects/tests/ex/footprint_conformance_test.go`: `DestroyTargetGainItsToughness`.

**Back-out.** Putting the closure back on Noxious Gearhulk brings the prompt back.

## Amendment 2026-12-30 (hundred and fifty-fifth) — Hazel of the Rootbloom's token copies (#9883) · Accepted · S75

data144 (#9883) found Hazel of the Rootbloom's end step ("create a token that's a copy of target token you control. If
that token is a Squirrel, instead create two tokens that are copies of it") asking "The game can't yet compare Hazel of
the Rootbloom's trigger with the others" beside Brightcap Badger's Saproling and Jadar's Zombie (14410500 r8–r11,
14410502 r8, 14411602 r10). The row was a closure.

- `FootprintCreateTokenCopyOfTarget` (#8498's Octomancer step) takes a `Subtype`: with it set, the step makes two copies,
  entering together, when its target has that subtype as the item resolves, as printed or as the source's text names it
  (CR 612.2). The check reads the target's characteristics (`charReads`), so an item that could change its types ties,
  and reads each copy's entry as it reads the one copy's. An attacking copy with a `Subtype` is refused: no row has one.
- The step's refusal of a target whose printed toughness is 0 or less (the copy would die as it enters, CR 704.5f) now
  applies only to a creature. A noncreature token has no toughness to read: Hazel copying a Blood token beside Jadar's
  Zombie (14410500 turn 8) asked "can't yet compare" for that refusal alone.
- `effects.CopyTheChosenTokenTwiceIf` declares it. It does what the closure did: the first card target still legal
  (CR 608.2b), one creation of one or two copies. The target was chosen as the trigger was put on the stack (CR 603.3d),
  so a token another item of the batch makes can't become it.

### What still asks

- Hazel beside a row that watches tokens or creatures entering (Soul Warden): it reacts to the copies.
- #9883's other rows: Deadbridge Chant's random return, Ondu Spiritdancer's copy of the event's enchantment, Dragon
  Tempest's pair, Tangletrove Kelp's animated Clues and Chimil's discover each need a step kind of their own.

### Tests

- `effects/tests/to/trigger_independence_hazel_9883_test.go`: Hazel beside Brightcap Badger and the monarch's draw
  doesn't ask (on develop it asked "can't yet compare Hazel of the Rootbloom's trigger"), and makes two copies of a
  Squirrel and one of an Elf Warrior or a Blood token. Beside Soul Warden it still asks, for a reason read off the footprint.
- `effects/tests/ex/footprint_conformance_test.go`: `CopyTheChosenTokenTwiceIf`, with one copy and with two.

**Back-out.** Putting the closure back on Hazel of the Rootbloom brings the prompt back.

## Amendment 2026-12-30 (hundred and fifty-sixth) — Summoner's Sending, and Murmuration's anthem (#8461) · Accepted · S75

Replaying data108's table T3 (`lcc-explorers-of-the-deep, m3c-tricky-terrain, otc-grand-larceny, blc-peace-offering`,
seeds 10810300–303) on develop `b2301f066` showed Murmuration's end-step Crows still asking at 10810301 r11–r13, now
beside Summoner's Sending ("exile target creature card from a graveyard. If you do, create a 1/1 white Spirit creature
token with flying. Put a +1/+1 counter on it if the exiled card's mana value is 4 or greater"), a closure with no
footprint.

`FootprintExileGraveyardCardByType` (Misfortune Teller's) gets a one-option form: with one option the target must be a
creature card and `Options[0]` is its reward. `FootprintStep.CounterAtManaValue` adds one +1/+1 counter to that
reward's token (`TokenPlusOneCounters`) when the card's mana value is at least it. The mana value is read now, as the
types already are: a card in a graveyard keeps it, and an item that moves the card first ties on it.
`effects.ExileGraveyardCreatureForToken{Template, CounterAtManaValue, Exile}` declares it. `Exile` is the card's own
resolution, whose keyed tails (`summoners-sending/after-exile`, `summoners-sending/counter-if-big`) are on-disk
identities and stay as they were.

Murmuration's "Birds you control get +1/+1" now declares `ReadsCreaturesOnly` (#8540): what it applies to depends only
on creatures' controllers and types. Without it, any graveyard card leaving counted as able to shrink a creature, so
Murmuration's own anthem kept the Sending's batch asking.

### What still asks

- The Sending's "you may" beside a draw, such as the monarch's (#7821): draw first, and its controller has seen a card
  before choosing whether to exile. The prompt now says so (`decision`).
- The Sending beside an item that moves or reads the same graveyard card.

### Tests

- `effects/tests/to/trigger_independence_summoners_sending_8461_test.go`: Murmuration beside Summoner's Sending, with
  a mana value 2 and a mana value 5 creature card, doesn't ask (on develop it asked "can't yet compare Summoner's
  Sending's trigger"); two Storm Crows, one Spirit, with a counter only for the 5. Beside the monarch's draw it still
  asks, with the `decision` sentence.
- `effects/tests/ex/footprint_conformance_test.go`: `ExileGraveyardCreatureForToken` and `:big`.

**Back-out.** Putting the closure back on Summoner's Sending brings the prompt back.

## Amendment 2026-12-30 (hundred and fifty-seventh) — a finality permanent carrying a fixed bonus (#10123) · Accepted · S75

trig166's replay of #10123 found Demolisher Spawn's finality counter refused for a second reason: it carried an
attachment's fixed bonus (`boardProps.hosts`). `staysOnBattlefieldLocked` refused every permanent something with a
`FixedPT` static was attached to, because the attachment may leave or fall off partway through the batch, and the
permanent then loses the bonus.

- The bonus can end, but it can't change size: a `FixedPT` static adds the same amount to its host whatever else
  changes (#8540, `TestFixedPTStaticsAddAFixedAmountToTheirHost`). `boardProps.hosts` now holds, per host, the toughness
  its attachments' `FixedPT` statics add, counting only those that raise it, read off each static's `Apply` on an empty
  characteristic. A host is vouched for when it would still be alive without all of it and without every declared
  anthem (the hundred and thirty-ninth amendment's floor): its toughness minus both is more than its damage.
- A bonus that lowers toughness (Skullclamp's +1/-1) only raises it by ending, so it isn't counted. A `FixedPT` static
  with no `Apply`, or one attached to something not on the battlefield, still refuses.
- Nothing else changes: the batch must still write nothing but what it names (`sparesUntouched`), and an open static, an
  indestructible permanent at lethal damage, or the permanent's own attachment still refuse.

### What still asks

- A host only its bonus keeps alive (a 1/1 with a +2/+2 Equipment and 1 damage).
- Marshal's Anthem's undeclared `Anthem` (trig166): declaring it changes what the bot casts first, a heuristic question.

### Tests

- `game/trigger_independence_own_death_8572_test.go`: an Equipment on the permanent is now vouched for; with damage
  only its +2 survives, or with two such Equipment and damage only one survives, it is not; Skullclamp's +1/-1 with 5
  damage on a 6/6 is.
- `effects/tests/to/trigger_independence_finality_equipped_10123_test.go`: Uro's pair beside a finality 1/1 wearing
  Vulshok Morningstar doesn't ask (on develop it asked) and both orders give the same game; with 1 damage marked it
  still asks.

**Back-out.** Making `boardProps.hosts` refuse every host again brings the prompt back.

## Amendment 2026-12-30 (hundred and fifty-eighth) — a cumulative upkeep that pays life (#9493) · Accepted · S75

trig168's amendment for #9493 declared the cumulative upkeeps that pay mana. The five that pay life (Morinfen,
Gallowbraid, Inner Sanctum, Glacial Chasm and Dystopia, "Cumulative upkeep—Pay N life", CR 702.24a) were still closures,
and asked "The game can't yet compare X's trigger with the others" beside a drain, a token, a Treasure or a team counter.

- `FootprintMayPayLife` (`game/may_pay_life_footprint_9493.go`): the controller may pay N life as the item resolves, or N
  for each counter of a kind on the source (`Counter`, the age counters, read as they are now plus those the item's own
  steps put). It is an optional item, as `FootprintMayPayMana`'s is, so a card shown first still asks. It reads the
  payer's life total in both directions (CR 119.4: a player can pay only with that much), and writes it down by the
  most it can cost (CR 704.5a's elimination rule) with an `EventChangeLife`. It refuses a payer whose life total can't
  change, who can't lose life or whose life loss is locked (CR 119.8).
- `effects.CumulativeUpkeepStep` takes `Life` in place of `Mana`: its footprint is the age counter, the life payment,
  the sacrifice for a decline and the announcement. `CumulativeUpkeepPaying` uses it for a payment of life alone
  (`LifePayment`); a payment of mana and life together (Infernal Darkness) stays a closure.

### What still asks

- Beside a life gain or a drain of the payer, another life payment, a draw, another "you may" of the same player, a
  removal aimed at the source, and a closure.
- Inner Sanctum and Glacial Chasm: the prevention or the statics leave with them on a decline, as Fyndhorn Pollen's do.
- Dystopia: its edict is still a closure.
- The other non-mana payments (Thought Lash's library exile, sacrifice, discard, coin flips, a granted cumulative
  upkeep) keep their prompt.

### Tests

- `effects/tests/to/trigger_independence_life_upkeeps_9493_test.go`: Morinfen beside a drain of the opponents, a team
  counter, Cinder Giant, a creature token and a Treasure, and with three age counters already, doesn't ask (each asked
  on develop) and ends the same in both orders. It still asks in the cases above.
- `effects/tests/ex/footprint_conformance_life_upkeeps_9493_test.go`: `CumulativeUpkeepStep`'s life payment, paid and
  declined.

**Back-out.** Dropping the `Life` branch from `CumulativeUpkeepPaying` brings the prompt back.

## Amendment 2026-12-30 (hundred and fifty-ninth) — creature-entry replacements: Kinjalli's Sunwing and Curator Beastie (#9896) · Accepted · S75

trig132's audit (#9896) found Kinjalli's Sunwing's "creatures your opponents control enter tapped" asking "Kinjalli's
Sunwing watches cards changing zones" beside Pitiless Plunderer's Treasure (13601 t10), and Curator Beastie's "colorless
creatures you control enter with two additional +1/+1 counters" asking "Curator Beastie watches cards changing zones"
beside two Treasures (13403 t7). Each is a replacement that watches zone moves, so the reactor rule counted it for every
batch that moves a card. This is the creature-entry twin of the hundred and forty-eighth amendment's `LandEntriesOnly`.

- `ReplacementEffect.CreatureEntriesOnly` declares that a row watches only zone moves and applies to nothing but a
  creature being put onto the battlefield (CR 614.1c), under its source's controller (`CreatureEntriesYours`) or under
  any other player (`CreatureEntriesNotYours`; an opponent, and conservatively a teammate). The reactor rule reads past
  it (`creatureEntryReplacementSetAside`) when the batch's entries are all known and none can be a creature on the
  declared side. A row whose one declared change is "enters tapped" (`ModifyEntersTapped`) also reads past an entry known
  to enter tapped already: tapping it changes nothing, and the Modification is held to Replace. A static that could give
  an entering token a card type keeps it counting, as for `LandEntriesOnly`.
- `effects.B31OpponentsCreaturesEnterTapped` (Kinjalli's Sunwing, Imposing Sovereign) declares `CreatureEntriesNotYours`.
  Curator Beastie, Sage of Fables' and Oona's Blackguard's rows declare `CreatureEntriesYours`. The check doesn't read
  color or subtype: the Beastie still counts beside any creature of its controller's.
- `TestCreatureEntriesOnlyDeclarations` probes every declaration with creature and noncreature entries, under each seat,
  to every zone, and holds an "enters tapped" row to leaving a tapped entry unchanged.

### What still asks

- An opponent's Sunwing beside a creature entering untapped under its opponent, and the Beastie beside a creature
  entering under its controller, whatever its color.
- A batch whose entries aren't all known.
- #9896's other rows: Snake Umbra, Kami of Whispered Hopes and Nissa, Who Shakes the World.

### Tests

- `effects/tests/to/trigger_independence_creature_entries_9896_test.go`: an opponent's Sunwing and my own Beastie beside
  Pitiless Plunderer's Treasure and Zulaport Cutthroat's drain don't ask (both asked on develop); my own Sunwing and an
  opponent's Beastie beside Demonic Covenant's Demon don't ask; an opponent's Sunwing and my own Beastie beside the
  Demon still ask.
- `effects/tests/to/trigger_independence_creature_entries_only_9896_test.go`: the guard, and a test that it catches
  wrong declarations.
- `game/creature_entry_replacement_set_aside_test.go`: the set-aside's edges (a tapped entry, a retyping board, unknown
  entries).

**Back-out.** Taking `CreatureEntriesOnly` off the helpers brings the prompts back.

## Amendment 2026-12-30 (hundred and sixtieth) — Rendmaw's Bird for each player (#8680) · Accepted · S75

data124 (#8680) found Rendmaw, Creaking Nest's "each player creates a tapped 2/2 black Bird creature token with flying.
The tokens are goaded for the rest of the game" asking "The game can't yet compare Rendmaw's trigger with
the others" beside Guardian Project's draw on Rendmaw's own entry (12240301 r9, r11). The row was a closure.

- `FootprintStep.TokenForEachPlayer` marks a `FootprintCreateToken` step in which each player still in the game creates
  the tokens, each under their own control (CR 111.2). The check reads one entry per player, and reads each player
  (`playerReads`), so an item that could take a player out of the game first, and so leave one Bird fewer, keeps the
  batch asking. A step that also says its tokens attack, or sizes or counts them off the game, is refused
  (`tokenCreatorsLocked`), and a dies-return entry doesn't fold one.
- `effects.EachPlayerCreatesGoadedBird` declares it and does what the closure did (`Cmdr2S34EachPlayerCreatesGoadedBird`'s
  chain of keyed tails, unchanged). The goad is a record on each new Bird and emits no event. A Bird that didn't exist
  before the item resolved is no object another item could have read or written (CR 400.7), so its entry is all the
  batch can see.
- Rendmaw's row also watches lands played ("whenever you play a card with two or more card types"), so it now declares
  `ZoneMoveWatch.LandPlaysOnly`. A token's creation emits both an entry and a zone move, and the own-entry and land-play
  set-asides each read a row one kind at a time, so `ownEntryAndLandPlaysSetAside` reads both together for a row that
  declares both. `TestLandPlaysOnlyRowsMatchOnlyLandPlays` now also plays a land with two card types.

### What still asks

- Rendmaw beside a row that reads the creatures its controller controls (Cathars' Crusade): its counters reach the Bird
  only if the Bird is made first.

### Charnel Serenade

#8680 also listed Charnel Serenade's upkeep tick. The card is exiled with three time counters and has suspend, so it is
suspended (CR 702.62b), and its tick is suspend's (`FootprintRemoveTimeCounterFromSource`, #8488). On develop it already
doesn't ask with two or more counters left. The tick that takes the last counter casts the card, which the check can't
compare, so it still asks; that is right.

### Tests

- `effects/tests/to/trigger_independence_rendmaw_8680_test.go`: Rendmaw beside Guardian Project doesn't ask (on develop
  it asked "can't yet compare Rendmaw's trigger"), makes one tapped, goaded Bird for each player, and none
  for a player who has left. Beside Cathars' Crusade it still asks. Charnel Serenade beside Phyrexian Arena doesn't ask
  with three or two counters and asks with one.
- `effects/tests/to/trigger_independence_enters_or_closures_9970_test.go`: Beskir Shieldmate's Warrior entering beside a
  Rendmaw already in play no longer asks (it read the token's zone move as a land play).
- `effects/tests/ex/footprint_conformance_test.go`: `EachPlayerCreatesGoadedBird`.

**Back-out.** Putting the closure back on Rendmaw, Creaking Nest brings the prompt back.

## Amendment 2026-12-30 (hundred and sixty-first) — "if you control no Snakes" reads the Snakes (#9311) · Accepted · S75

trig120 declared Ophiomancer ("At the beginning of each upkeep, if you control no Snakes, create a 1/1 black Snake")
with its intervening "if" as a `CondBoard`, a read of the whole battlefield. trig190's re-run of #9311's upkeep audit
on develop `3c248f5fd` (45 upkeep rows of the curated, wide and precon lists, every pair on #9494's table) found it
asking "Ophiomancer's trigger checks its \"if\" again as it resolves" in 9 pairs with the same board in both orders,
beside rows that make no Snake: Bitterblossom, Awakening Zone, Thopter Spy Network, Beledros Witherbloom, Illustrious
Wanderglyph, Morska, Theater of Horrors, Aminatou and Case of the Shifting Visage. Only a Snake can change that "if".
With this amendment that reason gives none of the audit's same-board prompts: 8 of the 9 pairs open none, and Thopter
Spy Network still asks for its own "if". The audit's prompted pairs fall from 481 to 473, its same-board prompts from
466 to 458, and no pair that skips the prompt ends differently in the two orders.

- `FootprintCondControlsSubtype` (`game/subtype_condition_footprint_9311.go`): whether the item's controller controls a
  permanent with one of the step's `Subtypes`, as the source's text names them (CR 612.2). It reads each such permanent
  as an object, and the set through `permanentSubtypeReads`, which #8817's `countedTypesConflictLocked` already weighs:
  a permanent that could have the type entering under that player, a type given, a control change, or a change while
  a static could give or take a type. It refuses a subtype a token can be treated as (Bin Chicken's Food and Junk).
- `effects.CondControlsSubtype{Subtype, None}` declares it, and reads as `B05ControlsSubtype` did. Ophiomancer uses it
  in place of its `CondBoard`; it does what it did, rechecked on resolution (CR 603.4).

### What still asks

- Ophiomancer beside a Snake token maker, beside another Ophiomancer, and beside a closure.
- Other "if you control no X" rows written as a `CondBoard`. They can move to this condition one at a time.

### Tests

- `effects/tests/to/trigger_independence_ophiomancer_9311_test.go`: Ophiomancer beside Bitterblossom, Awakening Zone, a
  creature token and a Treasure doesn't ask (each asked on develop) and ends the same in both orders. Beside a Snake
  token it asks, and the two orders end differently. trig120's "beside a token maker still asks" test is replaced by
  these.
- `effects/tests/ex/footprint_conformance_controls_subtype_9311_test.go`: the condition with no Snake and with one.

**Back-out.** Putting the `CondBoard` back on Ophiomancer brings the prompt back.

## Amendment 2026-12-30 (hundred and sixty-second) — a lord's bonus reads only its creature (#10216) · Accepted · S75

trig177 left Carmen, Cruel Skymarcher's audit batch (176100 T6) asking "What one of these triggers does can change
Merfolk Sovereign's bonus". Carmen's return is sized by her power. Clavileño, First of the Blessed made another
attacking Vampire a Demon. Merfolk Sovereign's "other Merfolk you control get +1/+1" was an open power/toughness static,
so the check read any write, and any card leaving a graveyard, as something that could change Carmen's power.

- `StaticAbility.PerObject` declares a layer-7c static that adds the same fixed amount to each object it applies to, and
  applies to an object by that object's own characteristics and controller and its source's alone. `effects.TribalAnthem`
  declares it, and `classifyPerObject` drops it from any card file whose static no longer applies by the `TribeFilter`
  alone or is gated on a designation. 243 lords declare it.
- `layerStatics` records whether every open P/T static is a `PerObject` one (`ptOpenOther`, `perObjectSources`).
  `characteristicReadConflict` then reads one as changeable only when the other item writes an object the reader reads or
  a lord, moves a permanent onto or off the battlefield, attaches or unattaches anything, changes control or the rules.
  `ptOpen` itself is unchanged, so every other reader of it (`boardProps`, removal and warp shrinks) is unchanged too.
- `graveyardLeaveMayShrinkLocked` sets a `PerObject` static aside: it reads no graveyard.

### What still asks

- Clavileño aimed at Carmen herself: the type change is on the creature whose power is read.
- A static that counts creatures (Coat of Arms) beside the same grant.
- 176100 T8 asks "Something else in play is keeping track of Clavileño", a reactor reason this doesn't touch.

### Tests

- `effects/tests/ex/fixed_pt_per_object_static_test.go`: every `PerObject` static gives a changeling probe creature the same
  amount when every other permanent is tapped, given counters, made an Ox, removed, or joined by more creatures, and when
  cards are drawn, life changes and a turn passes. 224 of the 243 reach the probe. The others are chosen-tribe lords with no
  tribe chosen. A narrowed lord loses the flag, and a "+1/+1 for each other creature" declared `PerObject` is caught.
- `effects/tests/to/trigger_independence_carmen_lord_10216_test.go`: Carmen beside Clavileño on another Vampire, with
  Merfolk Sovereign out, doesn't ask (on develop it asked), and both orders give the same game. With Clavileño on Carmen,
  or beside Coat of Arms, it still asks.
- `effects/tests/to/trigger_independence_3013_test.go` and `trigger_order_why_3015_test.go`: Elvish Archdruid beside
  Marwyn's counter and Wolverine Riders' gain was the stand-in for "a P/T static the check can't read", and asked though
  its output couldn't change. It no longer asks (a new subtest), and Coat of Arms is the stand-in now, with its sentence.

**Back-out.** Dropping `PerObject` from `TribalAnthem` brings the prompt back.

## Amendment 2026-12-30 (hundred and sixty-third) — umbra armor beside a batch that destroys nothing it protects (#9896) · Accepted · S75

trig132's audit (#9896) found Snake Umbra asking "Snake Umbra watches cards changing zones" beside Thopter Engineer's
offspring copy and its Thopter (13502 t8). Umbra armor is a replacement that watches zone moves, so the reactor rule
counted it for every batch that moved a card, though it applies only to a destruction of its Aura's host (CR 702.89a).

- `footprintDestroyableLocked`, which every described step that destroys asks (`FootprintDestroyTargets`,
  `FootprintDamageSubject`'s lethal damage, the damage steps that may kill), now also refuses a permanent with an Aura on
  it that has umbra armor, its own or granted (`UmbraArmorAurasForEffect`). That is the regeneration shield's precedent
  (#8487): the step can't say what a replaced destruction does, so the item asks.
- The reactor rule then reads past a battlefield replacement marked `UmbraArmor`, and Umbra Mystic's `GrantsUmbraArmor`
  row, when the batch's entries are known: no described step of the batch can destroy a permanent umbra armor protects.

### What still asks

- A described destroy of, or lethal damage to, a permanent with umbra armor: the step is refused.
- #9896's Nissa, Who Shakes the World row.

### Tests

- `effects/tests/to/trigger_independence_snake_umbra_9896_test.go`: Noxious Gearhulk's destroy of an opponent's Bear beside
  Agate Instigator, with Snake Umbra on another creature, doesn't ask (on develop it asked "Snake Umbra watches cards
  changing zones"). With Snake Umbra on the Bear it still asks, and the Umbra is destroyed instead of the Bear.

**Back-out.** Taking the umbra armor check out of `footprintDestroyableLocked` and the reactor rule brings the prompt
back.

## Amendment 2026-12-30 (hundred and sixty-fourth) — Kangee and Telim'Tor's attackers with a keyword (#8852) · Accepted · S75

#8852's group 2 (the hundred and forty-second amendment, trig173) left two rows asking "The game can't yet compare X's
trigger with the others" beside every trigger in their batch: Kangee, Sky Warden's "whenever Kangee attacks, attacking
creatures with flying get +2/+0" and Telim'Tor's "whenever Telim'Tor attacks, all attacking creatures with flanking get
+1/+1". Their set is the attackers narrowed by a keyword, and the keyword-grant check read every team pump as reading no
keyword, so the plain `Attacking` step would have let a grant of flying beside Kangee through.

`FootprintStep.WithKeyword` narrows a `FootprintPumpEachCreature` step with `Attacking` to the attackers with that
keyword as the item resolves (the set is locked then, CR 611.2c). The step's read is `Attacking`'s: every attacker,
whoever controls it, is declared read and pumped, which can only ask more, and a token created attacking joins the set
(CR 506.3). Two things are new, because the step reads a keyword:

- It is no keyword tie and not keyword blind (`keywordTieSteps`), so any item of the keyword write class beside it
  (a grant of keywords to creatures, a token copy's static grant) keeps the batch asking.
- It is refused while the board has a continuous effect that could change a keyword partway through the batch
  (`keywordStaticOnBoardLocked`): a static of a permanent, an emblem, a plane or a card in another zone in layers 1 to 6,
  or a scoped record with a duration other than the turn, the combat, the next turn or for good. A scoped record from a
  resolved spell applies to the objects it locked in. Printed keywords and keyword counters are on the attacker itself,
  which another item changes only by writing it, and the step reads each attacker.

`effects.AttackingCreaturesGetUntilEOT{WithKeyword}` declares it; Kangee's attack trigger and Telim'Tor's use it, with
their labels kept. A pump that lowers a value still declares nothing.

### What still asks

- Kangee's block trigger ("blocking creatures with flying get +0/+2") is still a plain `BoostUntilEOT`. No step reads
  the set of blockers yet.
- Kangee or Telim'Tor beside a keyword grant, under a static in layers 1 to 6 (Levitation), or beside a token created
  attacking (Satya's copy).

### Tests

- `effects/tests/to/trigger_independence_keyword_attacker_pump_8852_test.go`: Kangee, Telim'Tor and Iroh attacking
  together don't ask (on develop `e017c40f1` it asked "can't yet compare Kangee's trigger") and end at 6, 4 and 3 power.
  Beside Satya's attacking copy of Kangee it still asks, for a reason read off the footprint; beside Salvation Colossus's
  grant and under Levitation it still asks.
- `game/trigger_keyword_grant_9903_test.go`: a `WithKeyword` step is neither a keyword tie nor keyword blind.
- `effects/tests/ex/footprint_conformance_test.go`: `AttackingCreaturesGetUntilEOT:flying`.

**Back-out.** Putting `BoostUntilEOT` back on the two rows brings the prompt back.

## Amendment 2026-12-30 (hundred and sixty-fifth) — Isle of Vesuva's copy and The Golden City of Orazca's combat row (#8089) · Accepted · S75

Two planar rows trig51 saw asking (P2 5151200 T7–T8, P3 5151306 T6) were closures, so any batch that held one asked
"can't yet compare".

**Isle of Vesuva.** "Whenever a nontoken creature enters, its controller creates a token that's a copy of that
creature" is `effects.CopyTheEnteredForItsController`, declared as the new `FootprintCreateTokenCopyOfSubject`: one token
copy of the trigger's subject (the `EventETB` object), read through `addTokenCopyOfLocked` exactly as offspring's copy
of its source is, so the copy's own enters rows are folded in and the same definitions are refused. It is described
only while the subject is that object on the battlefield under the item's controller. The token is made for the
creature's controller, so a creature another player controls, or one already gone (its copy then comes from last-known
values, CR 608.2h), is refused. A creature copy whose toughness is 0 or less is refused too (CR 704.5f). The subject is
read, so an item that changes it ties.

**The Golden City of Orazca.** "Create a Treasure token. Then draw a card if you have the city's blessing" ends in a
declared `If{CondCitysBlessing}` now, not a closure. The condition was already a `FootprintCondition`
(`FootprintCondCitysBlessing`, Deadeye Brawler's). The check accepts it only once the blessing is held, since the
blessing is never lost (CR 702.131c). Before then the Treasure, or another item's permanent, can give it (CR
702.131b), so the batch still asks.

### What still asks

- Isle of Vesuva beside an item that reads the set of creatures its controller controls (Cathars' Crusade's counter on
  each, which the copy can receive), and any copy made for a player other than the planar controller.
- The Golden City of Orazca before its controller has the city's blessing.
- Isle of Vesuva's, Takenuma's, The Golden City of Orazca's, Lorwyn Arena's, Agyrem's and Undercity Reaches's chaos rows,
  and Lorwyn Arena's clash rows: still closures.

### Tests

- `effects/tests/to/trigger_independence_isle_of_vesuva_8089_test.go`: Elvish Visionary entering under Isle of Vesuva
  doesn't ask (on develop it asked "can't yet compare Isle of Vesuva's trigger"), with two Visionaries and two draws.
  Beside Cathars' Crusade it asks for a reason other than "can't yet compare". An opponent's creature entering beside
  the planar controller's Soul Warden still asks.
- `effects/tests/to/trigger_independence_golden_city_8089_test.go`: with the blessing held, Golden City's Treasure
  and draw beside Ongoing Investigation's Clue don't ask (on develop it asked); without the blessing it still asks.
- `effects/tests/ex/footprint_conformance_test.go`: `CopyTheEnteredForItsController`.

**Back-out.** Putting the closures back on either row brings its prompt back.

## Amendment 2026-12-30 (hundred and sixty-sixth) — "untap up to N lands" is a pick (#10049) · Accepted · S75

trig154's audit (seed 154001 T7) found Peregrine Drake's "When this creature enters, untap up to five lands" asking
"The game can't yet compare Peregrine Drake's trigger": `effects.UntapUpToLands` declared no footprint, so every batch
with Peregrine Drake, Palinchron or Great Whale asked.

`FootprintUntapUpToLands` (`untap_up_to_lands_footprint.go`) is that step. The controller picks, as it resolves, up
to N lands on the battlefield, any player's (the clause says neither "target" nor "you control", CR 608.2d). Every
land is read through the layers, and every tapped one is written; an untapped one isn't, since untapping it does
nothing (CR 701.26b). The set is read too (`triggerAccess.anyLandSetReads`): an item that may put a land onto the
battlefield under any player asks, with the reactor sentence. The item is optional and picks, as
`FootprintSacrificeAnyDrawAndLose`'s is, so `optionalOrderShows` reads it. It shows nothing hidden.

### What still asks

- The Drake beside a draw of its controller's, such as the audit's Solemn Simulacrum: draw first and the player has
  seen a card before picking the lands (#8572's rule for a pick made as it resolves). The prompt now gives the
  `decision` sentence.
- Beside an item that taps, untaps, destroys or moves a land, or puts one onto the battlefield.

### Tests

- `game/untap_up_to_lands_footprint_10049_test.go`: the reads and writes, the pair conflicts (a land token and a tap or
  destroy of a land ask; a gain, a Treasure and a tap of a creature don't), and the decision beside a draw.
- `effects/tests/to/trigger_independence_untap_up_to_lands_10049_test.go`: Peregrine Drake beside Soul Warden doesn't
  ask (on develop it asked "can't yet compare Peregrine Drake's trigger"), and the lands picked untap, an opponent's
  among them. Beside Garruk's Uprising's draw it still asks.
- `effects/tests/ex/footprint_conformance_test.go`: `UntapUpToLands`.

**Back-out.** Removing `UntapUpToLands.Footprint` brings the prompt back.

## Amendment 2026-12-30 (hundred and sixty-seventh) — Fandaniel's end step (#10126) · Accepted · S75

trig161's audit (FFA 161172 T7, T8) found Fandaniel, Telophoroi Ascian's end step ("each opponent may sacrifice a
nontoken creature of their choice. Each opponent who doesn't loses 2 life for each instant and sorcery card in your
graveyard") asking "can't yet compare Fandaniel's trigger": the row was a closure.

`effects.FandanielEndStep` runs the same chain (its keyed tails, `option-pick/fandaniel-telophoroi-ascian-sacrifice-or-lose-life`
and `then/fandaniel-telophoroi-ascian-next-opponent`, are on-disk identities and stay as they were) and declares
`FootprintOpponentsSacrificeNontokenOrLose` with N = 2 (`opponents_sacrifice_or_lose_footprint_10126.go`):

- Each opponent decides as it resolves (CR 701.21a), so the item is optional (`optionalOrderShows`).
- Every nontoken creature an opponent controls is written and named as a leaver (`stepLeavers`, #10216); every
  nontoken permanent of theirs is read, since one made a creature joins the choice. A control change, an entry the
  footprint doesn't describe, or a nontoken entering under an opponent asks (`opponentNontokenSetGrowsLocked`,
  `triggerAccess.opponentNontokenSetReads`). A token can't be chosen, so a token entering under anyone is set aside.
  A static that could change card types refuses the step.
- The instant and sorcery count in the controller's graveyard is read now (`triggerAccess.spellCountReads`): an item
  that can change a graveyard (`graveyardMayChange`, which sets a token's own entry aside) asks. Each opponent is
  declared to lose N for each card, the worst case, for the elimination rules.

### What still asks

- Beside a draw, such as the monarch's: it shows a hidden card before the opponents decide (#7821).
- Beside an item that moves a card into or out of a graveyard, or that touches an opponent's nontoken permanent.

### Tests

- `game/opponents_sacrifice_or_lose_footprint_10126_test.go`: the reads, writes and losses, the pair conflicts, and the
  set growth.
- `effects/tests/to/trigger_independence_fandaniel_10126_test.go`: Fandaniel beside Murmuration's end-step Storm Crows
  doesn't ask (on develop it asked "can't yet compare Fandaniel, Telophoroi Ascian's trigger"); the next seat
  sacrifices its Bear and the others lose 4. Beside the monarch's draw it still asks, with the `decision` sentence.
- `effects/tests/ex/footprint_conformance_test.go`: `FandanielEndStep`.

**Back-out.** Putting the closure back on Fandaniel's end-step row brings the prompt back.

## Amendment 2026-12-30 (hundred and sixty-eighth) — Floriferous Vinewall's look for a land (#9903) · Accepted · S75

bot291's seed 91201 t5 asked "can't yet compare Floriferous Vinewall's trigger" beside Aggressive Biomancy's fight.
Vinewall's "look at the top six cards of your library. You may reveal a land card from among them and put it into your
hand. Put the rest on the bottom of your library in a random order" was a closure with no footprint, so it asked beside
anything.

`FootprintDigRevealToHand` (`game/library_rows_footprint.go`) is `FootprintDigToHand` with a "may" and a reveal: the
controller's library is touched beyond a draw, a card may go to their hand (an optional pick, so an item that shows a
hidden card first still asks), and it emits a reveal. The random order reorders only that player's library, which the
library touch already holds against any other item that reads or moves it. `effects.LookAtTopMayRevealToHand{N, Match,
Label, Key}` declares it; `Key` is the registered take (`DmuB04VinewallTake`, an on-disk key, unchanged), which reveals
the card taken and puts the rest on the bottom in a random order. A step with no key or no cards declares nothing.

### What still asks

- Vinewall beside a draw from the same library (Guardian Project's): drawn first, the top six are other cards.

### Tests

- `effects/tests/to/trigger_independence_vinewall_9903_test.go`: Vinewall entering beside Soul Warden doesn't ask (on
  develop `e017c40f1` it asked "can't yet compare Floriferous Vinewall's trigger"), takes the land and gains the 1 life.
  Beside Guardian Project's draw it still asks, and not because Vinewall is undescribed.
- `effects/tests/ex/footprint_conformance_test.go`: `LookAtTopMayRevealToHand`.

**Back-out.** Putting the closure back on Floriferous Vinewall brings the prompt back.

## Amendment 2026-12-30 (hundred and sixty-ninth) — Miirym, Sentinel Wyrm's copy of the entering Dragon, and The Lost and the Damned's land watch (#9992) · Accepted · S75

trig148's seed 248108 T9 and T10 asked "can't yet compare Miirym, Sentinel Wyrm's trigger" beside Ganax's Treasure and
Rapacious Dragon's two Treasures. Miirym's "Whenever another nontoken Dragon you control enters, create a token that's a
copy of it, except the token isn't legendary" was a closure with no footprint, and its filter was a closure too, so it
also asked "Miirym watches permanents entering the battlefield" beside the Treasures.

`FootprintCreateTokenCopyOfEntered` (`game/token_copy_entered_footprint.go`) is the token copy of the permanent the
triggering entry put onto the battlefield, read off its copiable values as the item resolves, or its last-known ones if
it has left (CR 707.2, CR 608.2h). It is read exactly as `FootprintCreateTokenCopyOfTarget` reads its copy
(`addTokenCopyOfLocked`) and refused for the same originals. `FootprintStep.TokenNotLegendary` is "except the token
isn't legendary": a legendary original is then described, and its copy enters without the supertype, so no legend rule
choice follows. Without it a legendary original is still refused. An item with no triggering entry, or whose entry is
its own source's, is refused. `effects.CreateTokenCopyOfTheEntered{NotLegendary}` declares it. Miirym's row now also
declares its entry filter: a nontoken Dragon you control (`WithEntrySubtypes`, `WithEntryNontoken`).

The Lost and the Damned (section 1) watches lands of yours entering from anywhere but your hand, and casts from anywhere
but your hand, in one closure, so beside any token maker it asked "The Lost and the Damned watches permanents entering
the battlefield". Its row now declares a land you control (`WithEntryLand`), wider than the closure. The cast half is
untouched: `entryWatchSetAsideLocked` sets a row aside only when every kind it watches that the batch causes is an
entry, so a batch that casts a spell still reaches it.

### What still asks

- Miirym beside Cathars' Crusade: with the copy made first, the original's Crusade trigger puts a counter on the copy
  too.
- Miirym beside Ganax, Astral Hunter: Ganax sees the copy, a Dragon, enter, so the reactor rule still asks (#9791's
  class). It no longer asks because Miirym is undescribed.
- The Lost and the Damned beside Life and Limb, which can make an entering token a land.

### Tests

- `effects/tests/to/trigger_independence_miirym_9992_test.go`: Rapacious Dragon entering beside Miirym doesn't ask (on
  develop `e017c40f1` it asked "can't yet compare Miirym's trigger"), and ends with the Dragon, one token copy and four
  Treasures. A legendary Dragon's copy (Ganax) isn't legendary. Beside Cathars' Crusade it still asks, and beside Ganax
  it asks only for Ganax.
- `effects/tests/to/trigger_independence_lost_damned_9992_test.go`: mine or an opponent's beside Rapacious Dragon's
  Treasures and Soul Warden doesn't ask (on develop it asked "The Lost and the Damned watches permanents entering");
  beside Life and Limb it still asks, naming its watch.
- `effects/tests/ex/footprint_conformance_test.go`: `CreateTokenCopyOfTheEntered`.

**Back-out.** Putting the closure back on Miirym, Sentinel Wyrm brings the prompt back.

## Amendment 2026-12-30 (hundred and seventieth) — an entry watcher's triggers for what the batch puts onto the battlefield, read as items of the batch (#9791) · Accepted · S75

The trig130 audit of token chains found that a token maker beside a "whenever a creature enters" watcher always asked,
with the reason `reactor`. Siege-Gang Commander's Goblins beside Impact Tremors and Soul Warden asked on every entry, with
or without Doubling Season, and so did the same Goblins beside Corpse Knight. Every order of each prompt ended in the same
game. The 2026-10-11 amendment deferred this as **c1**: the watcher's own trigger has a footprint, and that footprint is
independent of the rest of the batch. #8152 (draws), #8553 (gains) and #8580 (first losses) have built it for other
event kinds since. This amendment builds it for entries. The code is `game/trigger_induced_entries.go`.

**The rule.** `inducedEntryItemsLocked` reads a battlefield row as more items of the batch when:

1. the row watches only `EventETB`, declares a footprint, and has no "you may", target, mode, `Build`, state trigger,
   zone list or intervening "if";
2. the item it would build doesn't read what entered (`ownReads`, or the entering object among its reads and writes),
   and doesn't put a permanent onto the battlefield, draw, move a card or change the rules. Those would trigger it, or
   another watcher, again;
3. no item of the batch writes the watcher, makes anything leave the battlefield, or moves a card, so the watcher is
   still there, unchanged, when the tokens arrive. One write is allowed (#9843): an item that only puts +1/+1 counters
   on the watcher (`plusCounterOnlyAccess`), when no item changes the rules. Champion of Lambholt's own counter for
   Siege-Gang Commander is one: a counter can't take the Champion away or change what it watches, and its blocking
   static is read by no item;
4. every entry says how many objects it is. A token step counts `N` times the product of the token-creation
   replacements the reactor rule reads past (`tokenCreationScaleLocked`: Doubling Season x2, Ojer Taq x3, an adder of n
   x(1+n)), which is at least what is made. A step whose count is decided as it resolves, or a token adder that makes a
   token of its own, keeps the prompt.

The row gets one item for each object its entry filter may see (`entryWatchSetAsideLocked`, read one entry at a time),
up to 48. Those items go into the pairwise check, the elimination check and the threshold checks like any other, before
the gain and first-loss watchers read the batch, and the row is set aside as a reactor. Reading more items than the batch
makes can only make it ask more, so a row with "only once each turn" is read as triggering on every entry.

**Why it is the CR 603.3b argument again.** The watcher's triggers go on the stack above the items still waiting, after
the item that made the tokens resolves (CR 603.3b, last sentences). If each of them commutes with every item of the
batch, where they land among those items can't change the game, so neither can the order.

### What still asks, on purpose

- Hornet Queen beside Cathars' Crusade. Queen first gives the Insects five counters, and Crusade first gives them four.
  The suggestion still puts Queen first.
- Trostani, Selesnya's Voice, which reads the entering creature's toughness, and Ogre Battledriver, which pumps it.
- "You may" watchers: Soul's Attendant, Mentor of the Meek, Quicksmith Genius. The tests that used Soul Warden, Impact
  Tremors or Reckless Fireweaver as "a real reactor" now use one of these, since those three now commute.
- Welcoming Vampire, whose trigger draws.
- A populate beside a token maker (Growing Ranks beside Bitterblossom): the populate's choice can include the new token.

No snapshot, wire or closure-field change. The change only removes reactor matches, so no batch that skipped its
prompt before can start asking.

### Tests

- `effects/tests/to/trigger_independence_entry_reactions_9791_test.go`: Siege-Gang beside Impact Tremors and Soul
  Warden, with and without Doubling Season, beside Corpse Knight, and beside a seat at 2 life, asks nothing and ends with
  the right life totals and Goblins. Hornet Queen beside Cathars' Crusade still asks, with Queen suggested first.
  Siege-Gang beside Trostani and Crusade still asks.
- `effects/tests/to/trigger_independence_champion_counter_9843_test.go`: Siege-Gang beside Champion of Lambholt asks
  nothing and ends with four counters and three Goblins, as both orders do when asked. Beside Cathars' Crusade it still
  asks.
- The rebase onto roll-up 188 moved five newer "still asks" tests off Soul Warden and Impact Tremors (Curse of
  Disturbance, Octomancer, Beskir Shieldmate beside Inferno Titan or Skysovereign, Infested Thrinax) to Soul's Attendant,
  and Smothering Tithe's artifact-entry case off Reckless Fireweaver to Quicksmith Genius.
- The rebase onto roll-up 192 (trig195) moved `TestHazelBesideSoulWardenStillAsks9883` (#9883) to Soul's Attendant.
  Its batch is Hazel's copies and the monarch's draw: Soul Warden's fixed gain for each copy commutes with both, so
  `TestHazelBesideSoulWardenDoesNotAsk9791` now holds that it asks nothing and ends two life up.

**Back-out.** Having `inducedEntryItemsLocked` return no items brings the prompts back.

## Amendment 2026-12-30 (hundred and seventy-first) — a static that needs a counter never reaches an entering token, and an entry watcher's draw is read as an item of the batch (#10321) · Accepted · S75

trig199's audit (64 four-seat games on trigger-heavy tables, develop `815694129`) found prompts asked where the order
can't matter. Two of its rows have one cause each.

**A static that applies only to an object with a counter (`StaticAbility.OnlyWithCounter`).** Omo, Queen of Vesuva's
and Bagel Valley's everything-counter statics ("each land with an everything counter on it is every land type",
"each nonland creature with an everything counter on it is every creature type") are layer-4 type changes, so
`boardTypeChangesLocked` read them as able to make any entering token a land. Beside Omo, Tireless Tracker's landfall
batch asked "Tireless Tracker watches permanents entering the battlefield" for its own Clue (seed 199101, turn 9).
A permanent that enters is a new object (CR 400.7) and carries only the counters it enters with (CR 614.1c). The two
statics now declare `OnlyWithCounter: "everything"`, and `boardTypeChangesLocked` skips such a static unless a
replacement on the battlefield could make an entry enter with that kind of counter
(`boardMayAddEntryCounterLocked`: an undeclared one, or one whose enters-with-counters modification names the kind;
an entry-only replacement changes only its own object). `TestOnlyWithCounterStaticsNeedTheCounter` holds every
declaration to it: on each sample land and creature, `AppliesTo` is false with no counter of the kind, and true for
at least one with one.

**An entry watcher's draw.** The hundred and seventieth amendment's rule 2 refused an induced entry item that draws.
Garruk's Uprising ("whenever a creature you control with power 4 or greater enters, draw a card") beside a batch that
makes a 4/2 or a 5/5 asked "Garruk's Uprising watches permanents entering the battlefield" (seeds 199101 turn 13,
199107 turns 6 and 7). A draw moves a card between two hidden zones and triggers no entry watcher. The draw watchers
are read after the entry watchers, over every item's draws (`inducedDrawItemsLocked` counts them all), so a described
"whenever you draw" row adds its own items and any other still asks as a reactor. Rule 2 now reads: the item doesn't
read what entered, and doesn't put a permanent onto the battlefield, move a card or change the rules.
A row with a power filter (`EntryWatch.MinPower`) is no longer read as items at all beside an entry whose power the
footprint doesn't know (Disa the Restless' Tarmogoyf token, whose CDA counts the graveyards), or on a board where
something could change an entering token's power (`boardChangesEntryPowerLocked`: Glorious Anthem). Whether it triggers
can then depend on what the other items do first, so it keeps the reactor prompt
(`TestDisaBesideAnEntryPowerWatcherStillAsks`, `TestAPowerFilterIsNotReadBesideAnAnthem`).
`TestTheCrashersTokenIsSizedByTheDamage8848` now holds that the Crasher's 4/4 beside Garruk's Uprising and Slith
Strider's counter asks nothing: Garruk triggers in every order, and its draw commutes with the counter. The test had
pinned the reactor prompt, not an order that shows.

### What still asks

- Sword of the Animist beside Omo's attack trigger: Omo's everything counter on a land is still read as a change to
  the rules (#8838 left it out on purpose). Only the static's part of that prompt is gone.
- Garruk's Uprising beside a draw watcher the check can't read as items (Niv-Mizzet, Parun's targeted ping).
- Every other layer-4 static, and an everything-counter static beside a replacement that may add counters it doesn't
  declare.

### Tests

- `effects/tests/to/trigger_independence_subtypes_only_8530_test.go`: `TestTrackerAndTatyovaLandfallBesideOmoDoesNotAsk`
  asks nothing and ends with one Clue. It fails on develop `66850eb96` with the audit's sentence.
- `effects/tests/to/trigger_independence_garruk_draw_10321_test.go`: Garruk's Uprising beside Omnath, Locus of Rage's
  5/5 and Tireless Tracker's Clue asks nothing and draws one card; beside Niv-Mizzet, Parun it still asks.
- `effects/tests/o/only_with_counter_static_test.go`: the declaration guard above.

**Back-out.** Removing the `OnlyWithCounter` check from `boardTypeChangesLocked`, and putting the draw back in
`inducedEntryItemsLocked`'s refusal, brings the prompts back.

## Amendment 2026-12-30 (hundred and seventy-second) — extort and the other "you may pay mana. If you do, …" rows are source-blind (#10333) · Accepted · S75

trig200's audit (seed 200305, turns 9–12) found 13 prompts on one board: once Ondu Spiritdancer made a token copy of
Life Insurance, every spell its controller cast asked for the order of "Life Insurance — extort" and the token's
"Life Insurance — extort", with "The game can't yet compare Life Insurance's trigger with the others". The board had
a payment the check can't describe (`addMayPayManaLocked` refuses the payment while a triggered mana ability, or a
mana ability any player may activate, is on the battlefield), and on a plain board two extorts asked for the shared "you may" instead.
Neither prompt was needed: the two items are one ability of one catalog row with nothing chosen for either.

**The #1968 list gains two primitives** (`effects.sourceBlindStep`):

- `DrainEachOpponentGainTheTotal`: each opponent loses a fixed amount and the controller gains the total. The source
  is passed on only as the loss's and the gain's attribution (CR 119.9), as `GainLife` passes it.
- `MayPay` in its footprint form (`MayPay.footprints`): the controller's own mana payment, no other chooser, no life
  or non-mana payment, nothing carried and no held step, for a `MayPayStep` branch whose one step is itself on the
  list (not another `MayPay`). The source is the offer's attribution, and a standing answer (ADR 0127) is filed by
  the catalog row, so a card and its token copy share it.

**Why such copies commute.** Two copies are one offer queued twice to one player. Whichever goes first, the player
answers the same offer with the same mana, and then the same offer again: the first payment can leave the second
unpayable, but that is true in both orders, and every sequence of answers ends in the same game. Nothing either item
does reads its own source.

The skip is the batch-wide one: every item names the same `AbilityRef`. Extort beside any other trigger is the
pairwise check's, as before. `TestExtortAndItsCopyStillAskBesideADraw` keeps Archmage of Runes' draw asking, since
resolved first it shows the payer a card before either offer. `TestTwoExtortsStillAsk` (#8680) pinned the prompt for
two Life Insurances and is now `TestTwoExtortsDoNotAsk`; the "two may-pays for one mana" case of
`TestMentorOfTheMeekStillAsks` (#8508), two Mentors of the Meek and one Plains, is now
`TestTwoMentorsOfTheMeekForOneManaDoNotAsk`, which plays both orders and gets the same game. Rows newly read as source-blind besides extort's: Azorius
Aethermage, Eyes of the Watcher, Goblinslide, Lifecrafter's Bestiary, Mind's Eye, Uhura, Xenolinguist and Urza's Miter
(may pay, then draw, scry or a token), and Subversion, Servant of Tymaret and Agent of Masks (the drain).

**Tezzeret, Cruel Captain** (trig201's audit, seed 201407 turn 13). "Whenever an artifact you control enters, put a
loyalty counter on Tezzeret" was a closure, so it asked "The game can't yet compare Tezzeret's trigger with the
others". It is now `Do(CounterOnThis{loyalty, 1})`, as Nissa of Shadowed Boughs' and Ral, Crackling Wit's are, and
is read as an item of the batch beside a Treasure it sees enter (the hundred and seventieth amendment).
`TestTezzeretBesideATreasureBatchStillAsksTrig154` pinned the prompt the closure caused, and is now
`TestTezzeretBesideATreasureBatchSeesTheTreasureTrig154`: no prompt, and Tezzeret gets its counter for the Treasure.
The audit's own batch still asks, for Solemn Simulacrum's land search, which declares no footprint.

## Amendment 2026-12-31 (hundred and seventy-third) — Solemn Simulacrum's search, Bloodghast's return and Fanatic of Mogis' devotion damage are declared (#10346) · Accepted · S75

trig201's audit (#10346) listed thirteen rows where the order can't matter but the batch asked. Three of them asked
because the row was a closure: "The game can't yet compare X's trigger with the others".

**Solemn Simulacrum** (row 4, seeds 201407 turn 13 and 201202 turn 9). The entry's "you may search your library for a
basic land card, put that card onto the battlefield tapped, then shuffle" is Sword of the Animist's declared
`MaySearchBasicLandTapped` (`FootprintMaySearchBasicLandTapped`, #9891). `Asked` marks it: its "you may" was already
asked as the trigger went on the stack, so the search doesn't offer to decline it again. A search for a basic land card
can still find nothing (CR 701.23b).

**Bloodghast** (row 1, 11 prompts). "Landfall — you may return this card from your graveyard to the battlefield" is a
`FootprintReturnSourceFromGraveyard` step with no counter (`ReturnThisCardToTheBattlefield`). It reads the graveyard
object the row triggered from. If that card has left the graveyard, it is a new object (CR 400.7) and the item does
nothing. Otherwise the card enters under its owner, read as a dies-return's entry is (#8284, #8297). Three readings
make that entry describable:

- A returning card whose statics are all declared `SelfOnly` and add only keywords or restrictions to that card
  (layer 6, with no ability removed, granted as a bundle or borrowed) is read as inert
  (`allSelfOnlyAbilityStatics`). Bloodghast's "can't block" and its haste while an opponent is at 10 life or less now
  declare `SelfOnly`, and `TestSelfOnlyStaticsApplyToTheirSourceOnly` holds them to it.
- A row that functions only from a graveyard (CR 113.6k) can't trigger on its card's own entry
  (`graveyardOnlyRow`).
- `FootprintReflexiveIfSourceCounters` (Earthbender Ascension's quest counter) shows nothing hidden. The target it
  picks is `footprintDecides`' concern.

**Fanatic of Mogis** (row 8, seeds 201003 turn 7 and 201007 turn 6). "It deals damage to each opponent equal to your
devotion to red" is a `FootprintDamageEachOpponent` step with `AmountFromDevotion: "R"`. The amount is counted as the
item resolves (CR 700.5). The step sets `devotionReads`, the read that `FootprintCondDevotion` already makes (#9494).
So an item that puts a permanent with a mana cost onto the battlefield under the Fanatic's controller, or takes one off
it, still asks beside it. The count sizes the life loss that the elimination check adds up. Beside a permanent that
adds to devotion (Altar of the Pantheon, registered through `game.RegisterDevotionBonus`), the step is refused.

### What still asks

- Solemn beside Simulacrum Synthesizer (201202 turn 9): the Construct's "+1/+1 for each artifact you control" is a
  static the check doesn't read on an entering token.
- Bloodghast beside Evolution Sage, Ob Nixilis, the Fallen, and Lotus Cobra. Each asks for its own reason ("watches
  counters being put on permanents", "watches permanents entering the battlefield", or the mana pick), not for
  Bloodghast's.
- Bloodghast beside Earthbender Ascension at three quest counters: the fourth counter's +1/+1 counter can go on
  Bloodghast if it returned first.
- Solemn beside a draw from the library it searches (Mentor of the Meek), and the Fanatic beside Altar of the Pantheon.

### Tests

`effects/tests/to/trigger_independence_trig202_test.go`. Each "does not ask" position plays the unasked game against
both forced orders (`k8089Same`), and each fails on develop `de54fd58e`.

**Back-out.** Putting the three closures back brings the prompts back.

## Amendment 2026-12-31 (hundred and seventy-fourth) — Six's mill, Tribute to the World Tree's branch, Meren's deaths, Dragonborn Champion's amount and Liesa's replacement are declared (#10346) · Accepted · S75

trig201's audit (#10346) found five more rows where the order can't matter and the batch asked. Each now says what it
touches, as data the check reads:

- **Six** (row 9, 201301 T7 and T10). "Mill three cards. You may put a land card from among them into your hand" was a
  closure. It is now `effects.MillThenMayTakeOne`, which declares the new `FootprintMillMayTakeToHand`: the mill
  (`FootprintMill`), and a pick among the public cards it moved that may put one into the hand. The pick is a decision
  made as the item resolves (`picks`), the hand can grow, and a card can leave the graveyard, so the step is not one of
  `graveyardOnlyGrows`. The tail that asks stays the card's own registered key.
- **Tribute to the World Tree** (row 2, 201203 T8). "Draw a card if its power is 3 or greater. Otherwise, put two +1/+1
  counters on it" is now an `IfElse` on the new `FootprintCondEnteredPower`: a read of the entered object and its
  characteristics through the layers (`charReads`), so a counter on it, a pump of it or a static that could reach it
  still conflicts. Both branches are declared, as every `IfElse` is.
- **Meren of Clan Nel Toth** (row 10, 201301 T9 and T11). "Whenever another creature you control dies" now declares the
  new `LeaveWatch.DiesOnly` (CR 700.4). The exile steps (`FootprintExileTargets`, which Whip of Erebos' delayed "exile
  it" body declares) set `leaverExiled` while they emit, unless the exile could shrink another creature to death
  (`shrinks`). A batch whose every leave is such an exile (`batchEntries.permanentDies` unset) sets the row aside. An
  exile can be replaced only by another move that isn't to a graveyard (a commander to the command zone, CR 903.9a).
- **Liesa, Forgotten Archangel** (row 7, 201200 T9 and 201205 T8). Her "if a creature an opponent controls would die,
  exile it instead" was read as reacting to every zone move. The new `ReplacementEffect.DiesOnly` says it applies only to
  a death, and the reactor rule sets it aside for a batch in which nothing can die, read as Meren's row is. Every
  replacement built on `RfOpponentCreatureWouldDie` or `OpponentNontokenCreatureWouldDie` (fifteen cards) declares it.
  `StopsDeaths` couldn't be used for this: it is an upper bound on whose deaths a static stops, and Leyline of the Void's
  also catches milled and discarded cards.
- **Dragonborn Champion** (row 12, 201107 T10). "Whenever a source you control deals 5 or more damage to a player" now
  declares the new `DamageWatch.AtLeast`. A `FootprintDamageEachOpponent` step with a fixed amount notes it
  (`hitMax`, `hitNoted`); any other damage step leaves it unknown (`hitUnknown`). The row is set aside when every hit is
  known and below the amount, and nothing in play can make damage greater (`damageMayGrowLocked`): no catalog
  replacement on a permanent or a command-zone source watches damage (Torbran, Thane of Red Fell; a prevention shield is
  read the same way, which only costs a prompt), and no damage multiplier, addition or set is live.

Row 11 (an opponent's Consecrated Sphinx watching Tatyova's draw beside Tireless Provisioner's Treasure) no longer
asks on develop `c96eb9f1e`. Row 13 keeps asking on purpose: Yuriko's loss is sized by the mana value of a card no one
has seen, so it can take the damaged player out of the game before Fallen Shinobi's exile resolves, and then the
player who resolved Shinobi first had a window to cast what it exiled (CR 800.4a).

### What still asks

- Six beside a scry of the library it mills (Spined Megalodon).
- Tribute to the World Tree beside a counter on the creature that entered (Cathars' Crusade).
- Meren, and Meren under Liesa, beside an end-step sacrifice.
- Aurelia's 3 damage beside Dragonborn Champion under Torbran, Thane of Red Fell.

### Tests

`trigger_independence_trig203_test.go` plays each "does not ask" position against both forced orders (`k8089Same`), and
each fails on develop `c96eb9f1e`. `TestLeaveWatchRowsMatchOnlyTheirFilter` now fails a dies-only row that matches an
exile; `TestDiesOnlyReplacementsSeeOnlyDeaths` probes every `DiesOnly` replacement with seven moves that aren't deaths
and a damage event; `TestDamageAtLeastRowsMatchOnlyTheirAmount` probes every `AtLeast` row one below its amount. The
footprint conformance probe has cases for `MillThenMayTakeOne` and both branches of the entered-power `IfElse`.

## Amendment 2026-12-31 (hundred and seventy-fifth) — a static that adds only named subtypes, Amulet of Vigor's untap read as an item of the batch, and evolve's entry filter (#10321) · Accepted · S75

trig199's audit (#10321), replayed by trig204 on develop `698163f38` (roll-up 202), still asked in two of its "watchers
read as reacting" rows where the order can't matter.

**Emeria Angel** (seed 199202, turns 8 and 9: two Combat Calligrapher Inklings, "Emeria Angel watches permanents
entering the battlefield"). The Inklings are creature tokens, never lands. Gourmand's Talent was on the board, and its
"artifacts you control are Foods in addition to their other types" is a layer-4 static, so `boardTypeChangesLocked`
read it as able to make any entering token a land. Read from the other attacker, the same board asked for Sword of the
Squeak's Hamster, Mouse, Rat or Squirrel watch. `StaticAbility.AddsSubtypes` now declares a layer-4 static that
changes no card type, supertype or the all-creature-types bit, takes no subtype away, and adds only the subtypes it
lists. A token that gains one is still the land, creature or neither it was printed as (CR 205.1b). Unlike
`SubtypesOnly`, what it adds need not be a land type, so only `boardTypeChangesLocked` reads it. It sets `subtypes`,
never `cardTypes`, and records what it adds. An entry filter by subtype (`mayMatch`) and a set the batch counts by
subtype (`entryReachesLocked`) then read the change only when one of their subtypes is among those listed
(`boardTypeChange.mayGive`). A `SubtypesOnly` static still gives any subtype there. Every other reader keeps the broad
`any()`. Declared: Gourmand's Talent (Food), `effects.AreAlsoEquipment` (Equipment: Gemcutter Buccaneer, Arterial
Alchemy and five more) and Earl of Squirrel (Squirrel). `TestAddsSubtypesStaticsAddOnlyTheirSubtypes` applies every
declaration to six samples and fails one that changes a type, takes a subtype or adds one it doesn't list.

**Amulet of Vigor** (seeds 199204 turn 10 and 199205 turn 13: Gemcutter Buccaneer's tapped Treasure beside Marauding
Raptor's damage to the Pirate that entered). Amulet triggers on the Treasure partway through the batch. The hundred and
seventieth amendment's induced entry items (`inducedEntryItemsLocked`, #9791) refused its untap, because the item
names what entered. A row whose whole footprint is one `FootprintUntapSubject` step is now read as an item of the batch.
The permanent it untaps is new (CR 400.7), so no item of the batch names it. An untap commutes with anything else that
happens to that permanent except a tap, and no batch item can aim one at it. A second untap finds it untapped
(CR 701.26b). Its `EventUntapCard` is read like any induced item's emits.

**Evolve** (seed 199302, turns 8 to 10: Edgar Markov's Vampire beside Path of Ancestry's scry, "Pollywog Prodigy
watches permanents entering the battlefield", for a Prodigy another player controlled). Evolve's keyword trigger
declared no `EntryWatch`, so every evolver read as watching every entry. It sees only a creature its controller controls
entering (CR 702.100a), and now declares `EntryWatch{Creature, YourControl}`. The comparison stays the trigger's own:
the filter is wider than it, never narrower.

### What still asks

- An evolver beside a creature entering under its controller, whatever the two creatures' sizes: the comparison
  isn't read.
- The Inklings beside Emeria Angel under Life and Limb, a static that does change card types.
- The Inklings beside Sword of the Squeak under Earl of Squirrel, which makes them Squirrels.
- Amulet beside a bounce land's return (#6966), unchanged.

### Tests

`effects/tests/to/trigger_independence_adds_subtypes_10321_test.go`,
`trigger_independence_amulet_induced_10321_test.go` and `trigger_independence_evolve_entry_watch_10321_test.go`. Each "does not ask" position fails on develop `698163f38`, and the
played-out ones give the same game unasked as in both forced orders (`k8089Same`).

**Back-out.** Removing the `AddsSubtypes` declarations, the `untapsTheEnteredOnly` exception and evolve's
`EntryWatch` brings the prompts back.

## Amendment 2026-12-31 (hundred and seventy-sixth) — enrage rows see only damage to themselves, damage to a named permanent, attack and block taxes, and an opaque board names its source (#10403, #10406) · Accepted · S75

trig204's audits on develop `698163f38` and `a07a771d4` asked in two places where the order can't matter.

**Enrage beside damage to another permanent** (#10403; seeds 199204 turn 10 and 199205 turn 13: Gemcutter Buccaneer's
Treasure beside Marauding Raptor's 2 damage to the Pirate that entered, "Ranging Raptors watches damage", and with the
Raptors gone "Hornet Nest watches damage"). `effects.Cmdr2B08EnrageTrigger`, the "whenever this creature is dealt damage"
shape behind 36 card files, now declares `DamageWatch.DealtToSelfOnly`, and
`TestDealtToSelfDamageRowsMatchOnlyTheirObject` holds its rows to it. A damage step that names the permanents it damages
now says so (`triggerAccess.emitDamageTo`): `FootprintDamageSubject`'s creature that entered,
`FootprintSubjectDamagesTarget`'s target, and the permanents `FootprintDamageTargetPlayer` aims at. A `DealtToSelfOnly`
row on the battlefield is set aside when every damage step of the batch damages only players and named permanents, and
none of them is the row's own object (`damageWatchSetAside`). A permanent that enters is a new object (CR 400.7), so it is
never the watcher. With a replacement that watches damage on the board (`damageReplacedOnBoardLocked`: Pariah's
"dealt to this creature instead"), a named recipient is not read. `FootprintDamageTargetPlayer`'s permanent targets are now
recorded. Before, the step counted as one that damages only players.

**Attack and block taxes** (#10406; seed 204000 turns 14 and 15: 28 prompts saying "Something in play could change how
these triggers resolve"). Summon: Yojimbo's "until your next turn, creatures can't attack you unless their controller
pays {2} for each of those creatures" is a game record with one `ModAttackTax`. A tax on attacking or blocking is priced
only as attackers or blockers are declared, as a permanent's own `AttackTaxes` and `BlockTaxes` are (`defFieldInert`).
`ModAttackTax`, `ModAttackTaxLife` and `ModBlockTaxThisTurn` join `combatDeclarationModKinds` (the amendment of
2026-12-24, #8000).

**Naming the source.** A player static or a continuing effect that still makes the board opaque now names its source in
the sentence (`opaqueRecordNameLocked`). That's the card, if the check can find it, as `whyCardName` names it (so a
face-down permanent stays hidden). Otherwise it's the record's source name, or its label up to the first " — ".
"Something in play" is left only for a record that names nothing.

### What still asks

- Damage to each creature (`FootprintDamageEachOtherCreature`) beside a `DealtToSelfOnly` row: the step names no recipient.
- Damage to the row's own object, an entering creature that is the watcher, or a target that is the watcher.
- Any named-recipient damage while a damage replacement is on the board.
- Every other scoped record that isn't a fixed change to characteristics or a combat-declaration rule. It now names its
  source.

### Tests

`effects/tests/to/trigger_independence_enrage_entering_10403_test.go` (fails on develop `0d3a5a3fd`: "Ranging Raptors
watches damage.", "Hornet Nest watches damage."; the played-out positions give the same game unasked as in both forced
orders, `k8089Same`), `game/damage_named_recipient_10403_test.go` and `game/board_opaque_names_source_10406_test.go`.

**Back-out.** Removing the enrage declaration, `emitDamageTo` and the three tax kinds brings the prompts back.

## Amendment 2026-12-31 (hundred and seventy-seventh) — Myr Battlesphere's attack is a declared step, and Padeem's "if" reads only the artifacts (#10321, #10049) · Accepted · S75

trig199's audit (199200 turn 6) and trig204's replay (199004 turns 9–12) asked "The game can't yet compare Myr
Battlesphere's trigger with the others" beside Pyreswipe Hawk's pump, Aetherstorm Roc's energy and Voice of Victory's
mobilize. The attack trigger ("you may tap X untapped Myr you control. If you do, this creature gets +X/+0 until end of
turn and deals X damage to the player or planeswalker it's attacking") was a closure.

It is now `effects.MyrBattlesphereAttack`, a declared step, `FootprintTapSubtypePumpAndHitAttacked` (Subtype "Myr", as
the source's text names it, CR 612.2). The keyed pick (`choose-cards/myr-battlesphere-tap`) keeps its key.

- **The pick.** The controller chooses any number of untapped Myr as it resolves, so the item is optional and picks
  (`optionalOrderShows`): an item that shows that player a hidden card first, or decides something itself, keeps the
  prompt.
- **The Myr.** Every Myr creature the controller controls is read, and every untapped one is written (it may be
  tapped). The set is read too (`subtypeReads`): a creature that may be a Myr entering under that player, or a type
  grant, asks. A static on the board that could change card types, or give the subtype, refuses the step.
- **The pump and the damage.** The source is pumped, as `FootprintPumpSource` is. The attacked player is declared to
  lose one life for each untapped Myr, the worst case. An attack on a planeswalker or a battle, a player who has left,
  or a source whose damage does more than cost life is refused.
- **Artifact reads.** An item made only of this step changes no artifact's card types or mana value: a tap changes a
  status, not a characteristic (CR 110.5), and a +X/+0 pump is layer 7c. So `changesArtifactsOfLocked` reads it past,
  unless the item damages the reading item's controller. Pyreswipe Hawk's pump, which reads its controller's artifacts,
  is set aside beside it.

**Padeem's "if"** (#10049; trig154's audit, 154204 turn 9: Thopter Spy Network's upkeep Thopter beside Padeem, Consul
of Innovation's draw). "If you control the artifact with the greatest mana value or tied for the greatest mana value"
was a `CondBoard`, a read of the whole battlefield, so any token asked. It is now `effects.CondGreatestArtifact`, declared
as `FootprintCondGreatestArtifact`: the artifacts on the battlefield, any player's, their mana values and controllers.
Another item changes the answer only if it can change an artifact (a write, a counter, a leave, a control change), or
puts onto the battlefield an artifact that could top the greatest mana value, or tie it under the reading item's
controller while that player ties nothing now (`changesGreatestArtifactLocked`, `countMayChangeLocked`'s question). A
token whose mana value isn't known, a card put onto the battlefield, any entry while no artifact is on the battlefield,
and any entry while a static could change card types, are read as able to. A pump until end of turn of a non-artifact
is read past, as for `FootprintCondArtifacts`. A player who could leave the game takes artifacts with them, so the read
joins the elimination rule's list.

**The scan.** `TestATriggerThatAsksAboutItsEventsObjectRecordsIt` follows a method by its receiver type, not its name:
`MyrBattlesphereAttack.Apply` asks about its event's target, and every primitive's method is called `Apply`.

### What still asks

- Padeem beside an item that destroys, bounces or changes an artifact, or makes an artifact token of unknown or
  greater mana value, or one that ties under Padeem's controller when that player ties nothing.
- Two Battlespheres attacking together: they pick among the same Myr.
- A Myr entering under the controller, an untap of a tapped Myr, or a type grant in the batch.
- A draw, scry or other hidden card shown to the controller before the pick.

### Tests

`effects/tests/to/trigger_independence_myr_battlesphere_10321_test.go` (the Hawk batch fails on develop `0d3a5a3fd` with
"can't yet compare Myr Battlesphere's trigger"; on the branch it settles with both Myr tapped, the Battlesphere at 6
power and the attacked player down 2) and the conformance case `MyrBattlesphereAttack`;
`effects/tests/to/trigger_independence_padeem_thopter_10049_test.go` (fails on develop with "Padeem's trigger
checks its \"if\" again as it resolves"; `TestInterveningIfRowsDeclareTheirCondition` now expects the new condition), `game/greatest_artifact_footprint_10049_test.go` and the
conformance case `If:greatestArtifact`.

**Back-out.** Returning the Battlesphere's row to its closure, or Padeem's to a `CondBoard`, brings each prompt back.

## Amendment 2027-01-01 (hundred and seventy-eighth) — Valakut Exploration's sweep reads its Payload, and Charming Scoundrel's bullets are declared (#9881, #10049) · Accepted · S75

**Valakut Exploration's end step** (#9881; judged125's audit, 12500204 turn 10, beside the monarch's draw). "Put them
into their owner's graveyard, then this enchantment deals that much damage to each opponent" was a closure, and its
Build freezes the cards exiled with the enchantment on the item's `Payload`, which the check refused outright. The row is
now `Do(effects.PayloadExiledToGraveyardThenDamageEachOpponent{…})`, with its keyed damage tail unchanged
(`then/valakut-exploration-damage`), declared as the new step `FootprintPayloadExiledToGraveyardDamageEachOpponent`:

- Every Payload card is read. Each one still in exile is written, its owner's graveyard is touched (`cards`, not
  `beyondDraw`: no library is), and the item feeds a graveyard from outside the battlefield and emits a zone move.
- Then each opponent takes that many damage from the source, read as `FootprintDamageEachOpponent` with N the count
  still in exile.
- A Payload naming anything but cards is refused. An item whose footprint reads its Payload is no longer refused for
  having one (`readsItemPayload`): the Payload was frozen as the trigger was put on the stack, a constant of the item,
  like an X from its cast.

**Charming Scoundrel's modal entry** (#10049; trig154's audit, 154002 turn 5, beside Purphoros's and Weftstalker
Ardent's pings). The row is now an empty `Do`, as Charming Prince's is, so the forty-sixth amendment's bullet reading
applies. The rummage is `effects.CharmingScoundrelRummage`, a `FootprintLoot` of one (the loot step already reads
"draw, then discard" and the other way round alike), and the Treasure bullet is a plain `CreateToken`. The Wicked Role
bullet stays undescribed.

### What still asks

- Valakut's sweep of a creature card beside Syr Konrad, the Grim, who sees it put into a graveyard (the reactor rule),
  and beside any item that moves one of the Payload cards, mills or otherwise adds to the same graveyard.
- Charming Scoundrel's Wicked Role bullet, always: a Role entering pumps its host and can put that player's older Role on
  it into the graveyard.

### Tests

`effects/tests/to/trigger_independence_valakut_sweep_9881_test.go` (the monarch batch fails on develop `1b352166f`
with "can't yet compare Valakut Exploration's trigger"; on the branch it settles with the card in the graveyard, each
opponent down 1 and the draw taken), `effects/tests/to/trigger_independence_charming_scoundrel_10049_test.go` (the
Treasure and rummage batches fail on develop with "can't yet compare Charming Scoundrel's trigger"), and the
conformance cases `PayloadExiledToGraveyardThenDamageEachOpponent` and `CharmingScoundrelRummage`.

**Back-out.** Returning either row to its closure brings its prompt back.

## Amendment 2027-01-01 (hundred and seventy-ninth) — Gray Merchant of Asphodel's drain counts devotion as Fanatic of Mogis's damage does (#9897) · Accepted · S75

**Gray Merchant of Asphodel** (#9897; trig132's audit). "Each opponent loses X life, where X is your devotion to black.
You gain life equal to the life lost this way" was a closure. trig172 left it because the count had to include Altar of
the Pantheon's bonus, an effects-side table; the hundred and seventy-third amendment's `footprintDevotionLocked`
(Fanatic of Mogis, #10346) now counts devotion game-side and refuses the step while a devotion bonus is under the
controller. The row is now `Do(effects.DrainEachOpponentForDevotion{Color: "B"})`, whose footprint is
`DrainEachOpponentGainTheTotal`'s shape with the loss sized by `AmountFromDevotion`:
`FootprintLoseLifeEachOpponent` reads that count (and sets `devotionReads`) exactly as `FootprintDamageEachOpponent` does,
then `FootprintGainLife`.

### What still asks

- Beside Altar of the Pantheon, or anything else registered as a devotion bonus.
- Beside an item that puts a permanent with a mana cost onto the battlefield under the controller, takes one off, or
  changes one (`upkeepRowConflictLocked`'s devotion read), and where an opponent could reach 0 (the elimination rule).

### Tests

`effects/tests/to/trigger_independence_gray_merchant_9897_test.go` (the row declares the two steps; beside Purphoros
the unasked game matches both forced orders; beside Altar of the Pantheon it asks, naming Gray Merchant) and the
conformance case `DrainEachOpponentForDevotion`.

**Back-out.** Returning the row to its closure brings the prompt back.

## Amendment 2027-01-02 (hundred and eightieth) — an offspring copy's growing static, "double this creature's power" beside a self-only bonus, Echoing Assault's attacking copy (#10406), a "creature you control dies" watcher's items (#10346), a sacrificed finality permanent (#10216), and a static that reaches only mana value 4 or more (#10321) · Accepted · S75

Three of the batches that still asked in seed 204000 T14–T15 (trig204's audit, trig205's note on #10406), #10346's
row 6, #10216's Necromancy batch, and #10321's 199202 T9 board.

**Skycat Sovereign's offspring.** The copy Zinnia, Valley's Voice's offspring makes carries Skycat's "+1/+1 for each
other creature you control with flying", and `addTokenCopyLocked` refused any static a copy brings but a keyword or
activated-ability grant. Skycat's static now declares `SelfOnly` and `GrowsWithPermanents` (the probe
`TestGrowsWithPermanentsStaticsOnlyGrow` now puts fliers among its probe creatures). A copy of the item's source whose
every static is a layer-7 static with both declarations is read with the static set aside, and the item is marked
`growingCopy`. The static is read continuously (CR 611.3a), so after the batch the copy's size doesn't depend on the
order. `growingCopyOrderShowsLocked` keeps the batch asking while a static on the board could lower the copy's
toughness as it enters (`enteringToughnessStaticLocked`: whether it survives, CR 704.5f, turns on what has entered by
then), and beside an item that reads a characteristic, the board, or a set of creatures as it resolves.

**Devilish Valet beside Zinnia.** "Double this creature's power" (`FootprintDoubleSourcePower`) reads one
characteristic, its own source's power, and that source is in the item's reads. `staticsReadByLocked` already left out,
for evolve's comparison (#8648), a `SelfOnly` P/T static whose source the item doesn't read. The same holds for this
step and for `FootprintPumpSource` (`ownReadsOnlyCharSteps`), so Zinnia's +X/+0 no longer makes Valet's doubling
beside Boss's Chauffeur's counter ask.

**Echoing Assault** (new in the replay, 2 prompts). Its attack trigger was a closure. It is now
`Do(effects.OneOneCopyOfTargetAttackingThatPlayer{Then: …})`, declared as `FootprintCreateTokenCopyOfTarget` with the
new `TokenAttackingThatPlayer`: the copy enters tapped and attacking the player the attack is at (CR 508.4), so no
attack pick is made, and the step is read only from an attack at a player still in the game. The end-step sacrifice is
the delayed trigger its tail schedules, which emits no event (Satya's, #8489).

**Bastion of Remembrance beside Mulldrifter's evoke** (#10346 row 6, 201007 T4). The sacrifice kills a creature
Bastion's controller controls, so Bastion's drain goes on the stack above the items still waiting, and the reactor rule
asked. `LeaveWatch.YourControlOnly` (new, held by `TestLeaveWatchRowsMatchOnlyTheirFilter` against an opponent's
creature dying) declares whose creatures a row sees; `effects.WatchingYourCreaturesDie` sets it with `Creature` and
`DiesOnly`, and Bastion's row uses it. `inducedDeathItemsLocked` reads such a row (or an `OpponentsOnly` one) as #9791
reads an entry watcher: one item per creature the batch names as leaving (`creatureLeavers`) that the filter may see,
each counted once (CR 400.7), held to the same test as every other item, its losses counted for the elimination rule.
It reads only when every item names its leavers and none puts a permanent onto the battlefield, changes control or the
rules; the row must watch only leaving, with no "you may", target, mode, Build, state or "if"; no item may write the
row's permanent; and its item must not touch the creature that died or move anything. `leaversSetAsideLocked` also sets
aside a `YourControlOnly` row when every leaver is another player's.

**Necromancy's sacrifice of a finality creature** (#10216, 176206 T12). The creature Necromancy returned had a finality
counter, and `finalityCounterAtRiskLocked` (#10120) asked. The sacrifice is the step that moves it, so the step now says
where it goes (`finality_sacrifice_10216.go`): `FootprintSacrificeTargets` and `FootprintSacrificeSource` read a
nontoken, noncommander permanent with a finality counter as exiled (CR 122.1h). It adds no card to its owner's graveyard;
when every permanent the step names is such a one the leave is an exile (`leaverExiled`), which a `DiesOnly` row excludes;
it is still sacrificed and still leaves the battlefield. `batchEntries.finalityExiled` then takes it off the finality
counter's risk list. Another item that moves it writes it too, an object tie.

**Sword of the Squeak under Bello, Bard of the Brambles** (#10321, 199202 T9). Combat Calligrapher's Inklings for an
attacking player with Sword of the Squeak asked "Sword of the Squeak watches permanents entering the battlefield": an
Inkling is no Hamster, Mouse, Rat or Squirrel, but Bello's "each … artifact and … enchantment you control with mana
value 4 or greater is a 4/4 Elemental creature" read as a static that could retype any entering token.
`StaticAbility.MinManaValue` (new, held by `TestMinManaValueStaticsReachNothingBelowIt`) declares that `AppliesTo`
reaches no object of a lower mana value; Bello's type, keyword and P/T statics declare 4. `boardTypeChangesLocked` also
reads the board without such statics (`boardTypeChange.zeroManaValue`), and the entry filter (`batchEntries.mayMatch`)
uses that reading for a token known to have no mana cost (mana value 0, CR 202.3a).

### What still asks

- The Inklings under Earl of Squirrel, whose Squirrels the Sword sees.
- A commander with a finality counter (its owner may choose the command zone, CR 903.9a), a token with one, and any
  finality permanent a step other than a sacrifice can move.
- Blood Artist and any other death watcher with a target, or one whose filter doesn't say whose creatures it sees.
- The offspring copy under a static that lowers toughness (Elesh Norn, Grand Cenobite's -2/-2), or beside an item that
  reads power, the board or the creatures.
- Echoing Assault beside Wingmate Roc's count of attackers, and a copy of a target whose definition the check can't read.
- Junk Winder's taps: a tap writes a permanent whose statics, replacements or trigger conditions may read whether it is
  tapped (Howling Mine, Juniper Order Advocate, Farsight Mask), and its own entry trigger is a targeted item the induced
  entry rule (#9791) doesn't read. Both stay open on #10406.
- The "you may" rows of the same turns (Temple of Epiphany, Bident of Thassa, Curiosity Crafter) are #8342's.

### Tests

`effects/tests/to/trigger_independence_skycat_offspring_10406_test.go` (the offspring batch fails on develop
`bf29be910` with "can't yet compare Skycat Sovereign's trigger", and Valet's with "can change Zinnia's bonus"; on the
branch both give the unasked game in both forced orders; under Elesh Norn it asks, naming her),
`effects/tests/to/trigger_independence_echoing_assault_10406_test.go` (beside Combat Calligrapher it fails on develop
with "can't yet compare Echoing Assault's trigger" and on the branch makes a tapped 1/1 copy and an Inkling attacking
the same player; beside Wingmate Roc it asks for Roc's count), the conformance case
`OneOneCopyOfTargetAttackingThatPlayer`, and `effects/tests/to/trigger_independence_induced_deaths_10346_test.go`
(Bastion beside an evoked Mulldrifter fails on develop with "Bastion of Remembrance watches permanents leaving the
battlefield"; on the branch the unasked game matches both forced orders, with the drain resolved; beside Blood Artist it
still asks), and `effects/tests/to/trigger_independence_necromancy_finality_10216_test.go` (beside Overseer of the
Damned it fails on develop with "Gravecrawler has a finality counter…"; on the branch the Gravecrawler is exiled and the
opponent's Bear gives one Zombie; beside Pitiless Plunderer no Treasure is made; a commander still asks), and
`effects/tests/to/trigger_independence_min_mana_value_10321_test.go` (the Inklings under Bello fail on develop with
"Sword of the Squeak watches permanents entering the battlefield"; under Earl of Squirrel they still ask).

**Back-out.** Removing the two declarations on Skycat's static, the two step kinds from `ownReadsOnlyCharSteps`, returning
Echoing Assault's row to its closure, Bastion's row to `WatchingCreaturesLeave`, dropping
`sacrificeExilesForFinalityLocked`, or Bello's `MinManaValue`, brings each prompt back.
