# ADR 0013 — Replacement effects engine (S17)

**Status:** Accepted · 2026-04-22 (planned), 2026-04-23 (shipped) · Sprint S17
**Amended:** 2026-09-16 · Branch `docs/discard-rules-library-of-leng` — §10 withdrawn, see [§10a](#10a-amendment-2026-09-16-10-misread-the-card-and-the-rules)
**Amended:** 2026-09-17 · Branch `fix/792-identical-replacements-no-prompt` — §5's prompt has two exceptions now, see [§5a](#5a-amendment-2026-09-17-when-the-616-prompt-has-only-one-answer)
**Amended:** 2026-09-17 · Branch `fix/799-853-discard-helper` — §5f's open note is closed: a discard is an exit too, see [§5g](#5g-amendment-2026-09-17-a-discard-is-an-exit-too)
**Amended:** 2026-09-17 · Branch `fix/815-847-replacement-outcomes` — §5a's "never collapsed" limit now holds on the multi-effect order paths too, see [§5h](#5h-amendment-2026-09-17-a-may-inside-a-chosen-order-is-still-a-question)
**Amended:** 2026-09-17 · Branch `fix/815-847-replacement-outcomes` — §5d's landed-outcome rule now decides the destruction COUNT as well, see [§5i](#5i-amendment-2026-09-17-destroyed-this-way-counts-what-was-destroyed)
**Amended:** 2026-09-19 · Branch `feat/1027-1026-discard-continuation-and-springbloom` — §5x's run is shared with the prompted DISCARD, and §5g's "no continuation form" note is closed, see [§5y](#5y-amendment-2026-09-19-a-prompted-discard-is-the-same-run-and-both-verbs-share-one-body)
**Amended:** 2026-12-24 · #7931 — a permanent's own plain entry effect no longer makes an order prompt, see its amendment near the end
**Amended:** 2026-12-24 · #7932 — one shield that prevents all of the damage is applied first when the other effects only change the amount, see the last amendment
**Amended:** 2026-12-31 · #10376 — a shield with no additional effect is applied first beside partial preventions that have none either (Take the Bait beside Gisela), see the amendment at the end
**Amended:** 2026-12-23 · #7556 — the prompt suggests an order for the player asked, see the last amendment
**Amended:** 2026-12-23 · #7549 — §5a gains a third exception, different cards that declare the same modification, see the amendment at the end
**Amended:** 2026-12-24 · #7929 — different multipliers, or different flat adders, commute and apply without a prompt, see the #7549 amendment
**Amended:** 2026-12-24 · #7930 — life-gain and life-loss replacements declare their modification, and the prompt suggests the most life, see the #7549 and #7556 amendments
**Amended:** 2026-11-25 · #6210 — a mana-production replacement that asks for a colour chooses it at the tap, see the amendment at the end
**Amended:** 2026-09-22 · Branch `feat/amount-replacements` — §13's deferred `RepEventManaProduced` is answered and the draw event grows a COUNT, see [§5ab](#5ab-amendment-2026-09-22-the-last-two-amount-replacements--mana-produced-and-cards-drawn)
**Amended:** 2026-09-29 · Branch `fix/shuffle-after-replacement-1735` — a redirected library destination can now be a genuine shuffle, not just a placement, see [§5ah](#5ah-amendment-2026-09-29-a-redirected-library-destination-can-ask-for-a-shuffle)
**Amended:** 2026-12-24 · #7946 — a token creation's prompt suggests the most tokens, see the last amendment
**Amended:** 2026-10-01 · Branch `feat/1743-explore-the-vastlands` — §5x's run takes an arbitrary choose_cards leg per seat, and a look-and-take can name two kinds of card at once, see [§5ai](#5ai-amendment-2026-10-01-a-card-set-pick-is-a-run-too--every-player-chooses-from-their-own-look)
**Amended:** 2026-10-04 · Branch `feat/s58-0115-pr3-commander-return-switch` — the CR 903.9 built-in applies to a HAND or LIBRARY destination only (CR 903.9b); a commander put into a graveyard or exile lands there and the CR 903.9a state-based action asks its owner afterwards. §5f's resume and §5af's ask-before-paying now serve bounces and tucks only. See [ADR 0115](0115-commanders-die.md)
**Amended:** 2026-12-28 · a card that reveals cards and puts them into a graveyard without the word "mill" is not a mill, which corrects §5v, §5z and §5aa on Consuming Aberration and Hermit Druid, see the last amendment
**Amended:** 2026-10-15 · Branch `fix/3482-stable-replacement-ids` — a catalog or dredge `ReplacementEffectID` names its source OBJECT, not its position in a zone, see [§5aj](#5aj-amendment-2026-10-15-an-effect-id-names-an-object-not-a-slot)

## Context

S16 shipped the CR 613 layer engine — the catalog can now describe
continuous effects that exist while a permanent is on the battlefield.
What the engine still cannot do is *intercept* events before they
happen. A creature can't "enter the battlefield tapped", Doubling
Season can't double +1/+1 counters, Stasis can't skip untap steps,
and S13.1's commander-zone rewrite is hand-rolled inline with no
generalisation path.

Replacement effects (CR 614) are the structural answer: effects that
watch for candidate events and substitute a different event — or
cancel it — before it resolves. They are the second-most complex
rules subsystem after the stack, and they unblock most of Phase 7's
remaining card catalog (S18 combat keywords, S21 tokens, S22 draw,
S30 damage prevention all depend on the hooks).

S17 ships the engine plus twelve cards (seven listed on the sprint
doc + three enters-tapped finishes from S14 + Library of Leng +
Fog), refactors S13.1's commander-zone replacement into a built-in,
and closes the S14–S16 deferrals that were bundled here. Mind
Control's aura infrastructure, cost-replacement effects (Trinisphere
/ Thalia / Spellshift / Kambal), and damage-prevention shields with
charges are explicitly deferred — tracked in S24, S28, and S30
respectively.

## Decisions

### 1. Pre-event pipeline with a tagged-union value type

Replacement effects fire *before* a mutation runs, not after. The
architecture introduces `ReplacementEvent` — a mutable tagged-union
struct with per-kind payload fields (draw / move / counter / life /
damage / step-transition) — and `applyReplacementsLocked(ev)` as the
central pipeline call. The five rules-visible mutation functions
(`AddCounter`, `MoveCardByID`, `DrawCard`, `ChangePlayerLife`,
`MarkDamage`) each construct a `ReplacementEvent`, call the
pipeline, and branch on the result: apply (possibly mutated),
cancel, or bail out pending a CR 616 prompt.

**Why a tagged union, not an interface:** mirrors the `Event` struct
that `EmitEvent` already uses. A typed-fields struct is the shape
replacement-effect cards want to read — Doubling Season reads
`CounterDelta`, Kismet reads `NewZone` — and matches the existing
wire projection pattern. An interface would force every card to
unwrap via type assertion, and the field surface is small and
bounded.

**Why pre-event, not post-event:** CR 614 is explicit — "substitute
a different event before it happens." Post-event interception would
require emit-then-rollback on cancellation, which is intractable
once any listener has already observed the original event. The
pipeline runs synchronously under the same game write lock the
mutation already holds; no observer sees partial state.

### 2. `ReplacementEffect` is a declarative struct sibling of `StaticAbility`

```go
type ReplacementEffect struct {
    Watches         []EventKind
    AppliesTo       func(*ReplacementEvent, *Game, *Card) bool
    Replace         func(*ReplacementEvent, *Game, *Card) error
    Controller      func(*ReplacementEvent, *Game, *Card) uuid.UUID
    SelfReplacement bool
    Label           string
}
```

Same func-field shape as S16's `StaticAbility`. Cards register via
`effects.Spec.Replacements []game.ReplacementEffect` — a parallel
field to `Static`, `OnETB`, `OnResolve`, `ManaAbilities`. A seventh
function-var hook `CatalogReplacements` joins the existing six,
following the cycle-break pattern every sprint since S14 has used.

**Why not an interface:** card files already import `game` for
`Card` / `Game` / `Characteristic`; a parallel interface adds zero
information. Func fields are what the catalog needs.

### 3. CR 616.1 iterative apply-loop, centrally enforced

`applyReplacementsLocked` runs a bounded loop. Each iteration:
gather applicable replacements (filtered by `Watches`, `AppliesTo`,
and the per-event already-fired map), pick one, apply it, iterate.
Stop when no more apply or the iteration cap is hit (emit
`EventEffectError`). If two or more apply in the same iteration,
queue a `replacement_order` PendingChoice and return — the caller
handles re-entry.

**Why centrally:** CR 614/616 correctness is cross-cutting. A
card-level apply-loop would repeat the logic in every card file
and drift. Cards declare `AppliesTo` + `Replace`; the engine owns
the iteration, the once-per-event map, and the ordering prompt.

### 4. Once-per-event tracking applies to all fired replacements, not just `SelfReplacement`

CR 614.5 prevents "an otherwise infinite number of applicable
replacement effects from the same source" by capping self-
replacement at one per event. In practice the apply-loop needs the
same guarantee for *all* effects — once Doubling Season doubles a
counter-placement event, the loop must not pick it again the next
iteration. (A pure "re-evaluate AppliesTo every iteration" approach
is brittle: Doubling Season's predicate is "any creature gets
counters," which stays true after it fires.)

Decision: the once-per-event map keys on
`(ReplacementEventID, ReplacementEffectID)` and tracks every fired
effect. `SelfReplacement` stays on the struct as a hook /
documentation flag for future differentiation (e.g. if the "same
source, different event" distinction ever matters for a specific
card), but the apply-loop does not treat self-replacements
specially in S17.

Map scope is **per-call**: `defer delete(g.replacementsAppliedThisEvent, ev.ID)`
at the outermost entry point. The map survives across CR 616 prompt
pauses because the outermost entry is the pipeline function, which
doesn't return until the whole event settles (or is canceled).

### 5. CR 616 affected-player-chooses-order via `replacement_order` PendingChoice

When ≥2 replacements apply in the same iteration, the affected
player picks the order. Implementation: a new `PendingChoiceKind`
value alongside the existing `discard_from_hand` / `mana_pick` /
reserved `mode_pick` / `mill_reveal`. The PendingChoice carries
`ReplacementEffectIDs []ReplacementEffectID`; the wire projection
adds `ReplacementOptions []ReplacementOptionView` (id + label +
source card id).

The engine stashes a server-only `replacementResume` frame on the
PendingChoice — the in-flight `ReplacementEvent` plus the gathered
applicable list. When the client submits `resolve_choice` with
`order: [id1, id2, …]`, `ResolveReplacementOrder` validates the
permutation, locks in the order, and re-invokes the pipeline body
via a `resumeXxxLocked` helper keyed on the original event kind.

**Why queue-and-return, not block:** the existing PendingChoice
infrastructure (since S13 for targeting, S15 for mana picks) is
synchronous queue-then-return. The game-write-lock releases when
the pipeline function returns; the client renders the modal; the
client's `resolve_choice` acquires the lock and resumes. No
goroutines, no channels — same shape Thoughtseize / Arcane Signet
already use.

**Load-bearing invariant:** the pipeline function emits no events
and performs no observable mutation before the prompt queues. A
partial state is impossible because the actual mutation
(`actuallyDrawCardLocked`, `applyCounterLocked`, etc.) only runs
after the replacement loop settles.

### 5a. Amendment, 2026-09-17: when the 616 prompt has only one answer

*Amendment, 2026-09-17, branch `fix/792-identical-replacements-no-prompt`.
Closes [#792](https://github.com/krakenhavoc/cmd_and_ctrl/issues/792) and
records [#710](https://github.com/krakenhavoc/cmd_and_ctrl/issues/710),
which shipped the first half of this and did not amend §5.*

§5 says "when ≥2 replacements apply in the same iteration, the
affected player picks the order", and the engine queued the prompt on
that count alone. CR 616.1 gives the affected player a choice; it does
not require asking a question whose answers are indistinguishable. Two
exceptions now apply the gathered order inline instead, both in
`applyReplacementsLocked`:

1. **Every applicable effect is a pure cancel** (#710) — whichever is
   put first cancels the event and ends the apply-loop.
   `ReplacementEffect.PureCancel` is the card's declaration that its
   `Replace` does nothing but `ev.Cancel()`. Two "skip your draw step"
   enchantments under one controller.
2. **Every applicable effect is the same declared effect** (#792) —
   two Doubling Seasons, two Rhox Faithmenders, two Hardened Scales.
   Same modification, applied N times, in any order.

"The same declared effect" is `replacementIdentity` in
`replacements.go`: the source's `CatalogAbilityKey`, the slot index
into that entry's `Replacements` slice, and the controller of the
object contributing it. It is the engine's existing catalog-
replacement key with the OBJECT dropped — `ReplacementEffectID` says
"the Season in battlefield slot 3", the identity says "Doubling
Season's counter-doubling, controlled by Ian". The controller belongs
in it because replacements read their own controller (Notion Thief
writes `src.Controller` straight into the event), so two copies under
different controllers are two different modifications. Built-in,
turn-scoped and test replacements are registered per instance rather
than declared on a catalog entry and have no identity, so they never
collapse.

Three deliberate limits:

- **A mixed window still prompts with everything listed.** Two Seasons
  and a Hardened Scales do not collapse to two entries: CR 616.1 lets
  the affected player interleave, and Season → Scales → Season is 6
  counters, which neither Season → Season → Scales (5) nor
  Scales → Season → Season (8) can reach. Collapsing would remove a
  legal outcome, which is worse than one extra prompt.
- **An effect that asks its controller a question is never
  collapsed** — a "may", a shockland's pay-life, a copy
  selector. Skipping the ordering prompt would skip its question too.
  Shared by both exceptions as `asksItsOwnQuestion`.
- **An effect whose `Replace` writes its own SOURCE into the event is
  not covered.** "That damage is dealt to this creature instead" from
  two copies of one card would share an identity and would not be
  interchangeable. Nothing in the catalog does that today — the two
  source-reading replacements that exist are additive, and Arwen is
  legendary — and AGENTS.md §7 (now docs/adding-cards.md) tells card authors to raise it rather
  than ship it quietly. If one ever lands, the fix is a declared flag
  in the `PureCancel` mould, not a per-card special case.

*Amended 2026-12-23 (S75, #7549): there is a third exception, for
different cards that declare the same modification. See
"Amendment 2026-12-23 (S75, #7549)" at the end.*

### 5b. Amendment, 2026-09-17: what a paused life change owes its caller, and why a cost never pauses

*Amendment, 2026-09-17, branch `fix/793-life-change-continuation`.
Closes [#793](https://github.com/krakenhavoc/cmd_and_ctrl/issues/793),
which [#482](https://github.com/krakenhavoc/cmd_and_ctrl/issues/482)
(PR #790) created by routing every life change through this pipeline.*

§5 says the affected player picks the order and the event lands from the
resume. Everything in §5 is still true; what it did not say is what
happens to the code that ASKED for the event while it is waiting.

Before #482, a life change could not pause, so a caller could change a
life total and read it back on the next line to find out how much
actually moved. "Each opponent loses X life. You gain life equal to the
life lost this way" — Exsanguinate, Debt to the Deathless, Gray Merchant
of Asphodel, Kokusho — is that shape, and after #482 it reads a total
that has not moved yet and gains nothing. Two decisions:

**1. A life change carries its continuation, the way a damage event
carries its tail.** `ReplacementEvent.lifeTail` holds `then(g, applied)`
and `runLifeTailLocked` is the one place it runs, reached from every
TERMINAL outcome of a life event: landed (`applyResolvedLifeChangeLocked`,
the same function the CR 616 resume calls), replaced away under
CR 614.10, or its player gone. `applied` is the post-replacement delta,
signed the way the event is, and `0` for the two non-outcomes — the
caller is told either way, because a batch waiting on several players
must not stall on the one that moved nothing.

The public surface is `ChangePlayerLifeThenForEffect` for one player and
`LoseLifeEachThenForEffect` for "each opponent", the second built on the
first so there is one implementation of waiting rather than one per
card. The batch drains players IN SEQUENCE, each from the previous
one's continuation: that is what keeps the running total a value carried
forward rather than a shared accumulator, which is what makes an undo
across the prompt replay identically. The observable cost is that a
paused first opponent delays the rest of the drain until the prompt is
answered; the losses are simultaneous in the rules and sequential in
this engine either way, and doing them all on the far side of the prompt
is the closer of the two.

`Then` takes the live `*Game`, the contract every other continuation
frame in the engine follows. Nothing new is snapshotted: the tail rides
the `ReplacementEvent` on the existing `replacementResume` frame, which
`ContinuationCensus.ChoiceResumeFrames` already counts and `Snapshot`
already refuses to call a restore point.

One thing DID have to change for undo. `Clone` shallow-copied the
`PendingChoice`, so the undo snapshot shared the in-flight
`ReplacementEvent` with the live game — and answering a prompt mutates
that event in place. Undoing the answer and answering again therefore
doubled an already-doubled delta and found the continuation consumed.
`cloneReplacementResume` now gives the snapshot its own copy of the
event (the gathered `applicable` list stays shared; a resume only reads
it). That was a latent bug for counters and damage too, not just life.

*Corrected by §5e (#808):* the event was not the only thing the answer
consumed. An effect that applied on its own BEFORE the prompt was queued
is marked only in `Game.replacementsAppliedThisEvent`, which `Clone` did
not copy and the answer deletes when the event settles, so undoing into
the open prompt and answering again fired that effect a second time.
The map is now part of the undo snapshot, and "undo across the prompt
replays the same way" holds for that case too.

**2. Paying life is a life LOSS, but a cost never pauses.**
CR 119.4: "If a player pays life, the payment is subtracted from their
life total; in other words, the player loses that much life." So the
window runs on a payment and a life-loss replacement sees it; the issue's proposal to route costs
around the pipeline as "not a life-change effect" would have been a
rules change. What a payment is *not* is life GAIN, so Rhox Faithmender
and Alhammarret's Archive never touch it — which is the half the issue
was actually worried about, and it needs no special case at all.

What the payment cannot do is stop to ask a question. CR 601.2h pays a
spell's costs as one indivisible step of casting it and CR 601.2 rewinds
the announcement if they cannot all be paid; CR 602.2b says the same for
an activated ability, and CR 605.3b resolves a mana ability immediately
and without the stack. A CR 616 ordering prompt in the middle of any of
those leaves a half-paid cost that no rewind can take back. So
`PayLifeForEffect` sets `ReplacementEvent.mustSettleNow` and the
apply-loop settles without prompting:

- an ordering window applies in the order it was gathered — the escape
  §5a already uses for a pure-cancel set, for identical effects, and for
  an eliminated chooser — one effect at a time, re-gathering after each
  (CR 616.1f; §5e);
- anything that would ask its own question (`asksItsOwnQuestion`: a
  "may", a shockland's pay-life, a copy selector) is skipped
  un-applied, the weaker-never-stronger posture
  `optionalReplacementResumableLocked` takes for an entry with nothing
  to resume it.

The affected player gives up their CR 616 ordering choice on a cost
payment. That is a real, declared simplification: arbitrary but
deterministic, reachable only with two DIFFERENT life-loss replacements
on one table, and the alternative is a spell stuck on the stack.

**A payment the window cancels is refused, not free** (§5e, #808).
CR 119.8: if a player can't lose life, "a cost that involves having that
player pay life can't be paid", and CR 614.17b: "If an event can't
happen, a player can't choose to pay a cost that includes that event."
The engine models "your life total can't change" as a null replacement,
so `PayLifeForEffect` returns `ErrInvalidParam` when the window cancels
the payment. A replacement that only changes the amount is still a
payment. This amendment originally said nothing about the cancelled
case and the code paid the cost for nothing.

`mustSettleNow` is deliberately a property of the EVENT rather than of
life: any future entry point with no resume and no rewind can set it,
and the two branches that honour it are three lines each.

### 5c. Amendment, 2026-09-17: damage owes its caller the same continuation

*Amendment, 2026-09-17, branch `fix/708-807-damage-path`.
Closes [#807](https://github.com/krakenhavoc/cmd_and_ctrl/issues/807).*

§5b is about life. Everything in it is true of DAMAGE, word for word,
because damage has run this window since S22 (players) and S30
(permanents) and therefore pauses the same way. Creeping Bloodsucker —
"this creature deals 1 damage to each opponent. You gain life equal to
the damage dealt this way" — read each opponent's life total back on the
line after damaging them, which is #793's shape with
`DealDamageToPlayerForEffect` in place of `ChangePlayerLifeForEffect`,
and gained nothing for an opponent whose damage was still waiting on a
CR 616 prompt.

**The decision is to make it one idiom rather than two.**
`damageTail` already existed (#694) and carried what the ENGINE owes a
settled damage event; it now also carries `then(g, dealt)`, the CALLER's
half, exactly as `lifeTail` does. `runDamageTailLocked` is the one place
it runs, reached from every TERMINAL outcome — landed, fully prevented,
replaced away, target gone — with `dealt` the post-replacement amount
and `0` for the three non-outcomes.

The public surface mirrors the life side name for name:
`DealDamageToPlayerThenForEffect`, `DealDamageToCreatureThenForEffect`,
and `DealDamageEachThenForEffect` for "each opponent", the batch built
on the single forms and sequenced through their continuations so the
running total is a value carried forward rather than a shared
accumulator. Card authors learn `...ThenForEffect` once.

Two things fell out of doing it this way:

- **Six copies of the pipeline dance became one.**
  `damageThroughReplacementsLocked` is `changeLifeThroughReplacementsLocked`
  for damage, and all six entry points (two effect deals, three combat
  paths, the manual sandbox mark) now call it. Adding a terminal outcome
  to a damage event is one edit, not six — which is the property #694
  was reaching for and did not quite get.
- **`Clone` deep-copies the `damageTail`.** The life tail is cleared by
  nilling the POINTER on the event, which the snapshot already has its
  own copy of; the damage tail is cleared by nilling `then` INSIDE it,
  because the rest of the tail is still being read when the continuation
  runs. Sharing the struct would let the live game's run consume the
  snapshot's continuation, so an undone answer would land the damage and
  skip the rest of the card.

Nothing new is snapshotted: the tail rides the `replacementResume`
frame, already counted by `ContinuationCensus.ChoiceResumeFrames`.

The catalog lint from #793 grew a second pattern rather than a second
file — `life_continuation_guard_test.go` now scans for a `.Life` or
`.DamageMarked` read after a damage call as well as after a life change,
and recognises the `DealDamage{…}.Apply(ctx)` primitive spelling. One
card needed converting; the sweep found no others.

### 5d. Amendment, 2026-09-17: a destruction clears damage only when it lands

*Amendment, 2026-09-17, branch `fix/708-807-damage-path`.
Closes [#708](https://github.com/krakenhavoc/cmd_and_ctrl/issues/708),
noticed while fixing [#605](https://github.com/krakenhavoc/cmd_and_ctrl/issues/605)
(PR #701).*

§6 lists `routeBattlefieldCardToOwnerGraveyardLocked` as a pipeline
integration point: a battlefield exit runs the CR 614 window so the
CR 903.9 commander built-in — and any future "if it would be destroyed,
instead …" — can replace it. What §6 did not notice is that the same
function cleared `Card.DamageMarked` on the line that found the owner,
*before* opening that window.

That is the ordering inverted. The damage was gone before the
replacements could see it, and it was gone whether or not the permanent
actually left. A destruction a replacement rewrote left the permanent
standing with its marks erased, which is wrong twice: CR 514.2 removes
marked damage at the cleanup step, not when something tried and failed
to destroy the permanent; and the CR 704.5g lethal-damage check would
not see it again on the next pass.

**Decision: the clear is a TERMINAL-OUTCOME mutation, like landing
damage and landing a life change.** It moved into
`executeBattlefieldLeaveLocked`, the one function that actually performs
the move and the one both the unpaused path and the CR 903.9 resume go
through. `clearBattlefieldDamageLocked` (permanent_damage.go, next to
the marking it undoes) is the named verb, and its doc comment is the
short list of who may call it.

*Extended, 2026-09-17 (#816):* "the one function that actually performs
the move" was only true of the DESTROY route. Every other exit —
exile, bounce, tuck, mill, the sandbox move — reaches the battlefield
through `MoveCard`'s CR 400.7 cleanup instead, and cleared nothing, so
an exiled or bounced permanent carried its damage into the new zone,
showed it there, and brought it back onto the battlefield when the card
was replayed. (Not every return: the exile → battlefield helper scrubs
the card as it mints the new instance ID, so a blink was fine and a
recast was not — per-path coverage, which is the thing being ended.)
The clear now lives
in that ONE exit cleanup (`clearBattlefieldDamage`, card-level, called
from `MoveCard` and from the CR 514.2 sweep), which is still the landed
outcome and is now the landed outcome of every route; it takes the
CR 702.2c deathtouch flag with it. Nothing above changes: a replaced
destruction still never reaches a move, so it still keeps its damage.

Consequences, checked caller by caller:

| Caller | Before | After |
| --- | --- | --- |
| SBA lethal-damage / deathtouch destruction | cleared, then maybe moved | cleared iff it moves |
| `DestroyPermanentForEffect` (Doom Blade) | same | same |
| `DestroyPermanentsForEffect` (Wrath) | same, per card | same, per card |
| Sacrifice (`sacrifice.go`) | cleared on the shared ramp | unchanged — it always lands |
| Legend rule, aura/equipment SBA | unchanged | unchanged |
| A REPLACED exit | damage lost | damage kept, and readable by the replacement |

LKI is deliberately untouched: the clear sits just before
`snapshotLKILocked`, where the old one effectively did, so a
dies-trigger sees the same permanent it has always seen. Whether a dying
creature's last-known information should show the damage that killed it
is a separate question with nobody asking it.

**Regeneration does not ride on this.** CR 701.15a makes removing all
damage part of the regeneration shield's own replacement, not part of
being destroyed — which is exactly why the destroy path must not do it.
Regeneration is still unmodelled (keywords.go's canonical set does not
contain it); when it lands, it clears the damage in its own `Replace`.

**The SBA does not loop.** A permanent that survives a replaced
destruction with lethal damage still on it would be doomed again on the
next pass, so the recurrable cases were enumerated: indestructible is
filtered out of `doomed` before anything is destroyed (CR 702.12b), a
paused exit is skipped by #605's `zoneChangePausedLocked`, and an "exile
it instead" removes the permanent so there is nothing to re-doom. What
remains is a replacement that cancels a destruction outright without
regenerating, which no rules text describes and no catalog card
registers; `runStateChecksLocked`'s 32-pass bound is the backstop, and
there is a test that says so.

### 5e. Amendment, 2026-09-17: a player leaving mid-event, and CR 616.1f

*Amendment, 2026-09-17, branch `fix/808-life-continuation-leave`.
Closes [#808](https://github.com/krakenhavoc/cmd_and_ctrl/issues/808),
the post-merge review of #806 (§5b).*

§5b says the continuation runs on every TERMINAL outcome of a life
event, and §5c says the same for damage. Leaving the game was a terminal
outcome neither had:

**1. A dropped prompt finishes its event.** `cleanupStackForEliminatedLocked`
drops every prompt the departed player owed (the S31 fuzzer fix), and
that used to discard the `replacementResume` frame with it. The drain
batches run each leg from the previous leg's continuation, so dropping
the first opponent's frame dropped every later opponent's loss and the
caster's gain. `finishDroppedReplacementLocked` now settles a dropped
life or damage event:

- when the departed player is the one the event happens to (the CR 616
  chooser always is), nothing lands — CR 800.4a takes them out of the
  game — and the continuation runs with zero;
- when they only owned a "may" on somebody else's event, the
  pipeline resumes and the existing gone-chooser escapes decide for them
  (the "may" is declined), and the event lands with its continuation.

Other event kinds are unchanged apart from clearing their once-per-event
entry, which nothing would clear otherwise.

**2. An eliminated player is gone** (CR 800.4a). An eliminated seat stays
in `g.Seats`, so the `playerByIDLocked == nil` checks never fired for a
player who had conceded. The drain and damage batches skip eliminated
players, the single `...ThenForEffect` entry points treat one as a no-op
with a zero continuation, and the landing functions
(`applyResolvedLifeChangeLocked`, `applyResolvedDamageToPlayerLocked`)
return `ErrPlayerEliminated` after running the continuation with zero,
which the CR 616 resume logs and moves past.

**3. CR 616.1f re-checks after each applied effect.** "Once the chosen
effect has been applied, this process is repeated (taking into account
only replacement or prevention effects that would now be applicable)."
Every path that applied several effects without a prompt — pure
cancels, identical effects, an eliminated chooser, a cost — applied the
whole gathered list back to back, so an effect the first one had switched
off still fired. Those paths now apply the first gathered effect and go
round the apply-loop again (`applyFirstGatheredLocked`). The CR 616
ordering answer keeps "one prompt, one ordering decision" but checks each
chosen effect still applies (`stillAppliesLocked`) before firing it; an
effect that no longer does is left unmarked for the re-entered loop.

**4. Undo into an open prompt replays exactly.** See the correction
under §5b: `Game.replacementsAppliedThisEvent` is deep-copied by `Clone`
and restored by `RestoreFrom`. It stays out of the persisted snapshot —
between actions it is non-empty only while a replacement prompt is open,
and `Snapshot` already refuses to call that a restore point.

**5. The iteration cap on a resume.** Every unpaused entry point lets an
event through as-is when the apply-loop hits its cap; the two resumes
(`ResolveReplacementOrder`, `ResolveOptionalReplacement`) returned the
error instead, dropping the event and its continuation on a prompt that
was already dequeued. They now tolerate it the same way.

### 5f. Amendment, 2026-09-17: the CR 903.9 resume finishes a move from any zone

> **Narrowed by [ADR 0115](0115-commanders-die.md) (2026-10-04).** The
> commander-zone built-in now applies only to a move into a hand or a
> library (CR 903.9b). A commander headed for a graveyard or exile is
> no longer replaced and no longer pauses: it lands, and the CR 903.9a
> state-based action (`commander_return`) asks its owner afterwards. The
> resume below still finishes a paused bounce or tuck, and any other
> optional exit replacement, from any zone.

*Amendment, 2026-09-17, branch `fix/707-816-battlefield-exit`.
Closes [#707](https://github.com/krakenhavoc/cmd_and_ctrl/issues/707),
noticed while fixing [#605](https://github.com/krakenhavoc/cmd_and_ctrl/issues/605)
(PR #701).*

§8 makes the commander-zone rewrite a "may", and #529 (see
the note in `zone_route.go`) moved the window that offers it down into
the shared exit primitive so CR 903.9's "from ANYWHERE" holds for every
route: countered, fizzled, exiled, bounced, tucked, milled. Asking is
not the same as finishing, and one caller was still asking on its own.

`MoveCardByIDAsCommander` — the sandbox `move_card` verb, §6's second
integration point — kept its own pipeline call, on the stated grounds
that it accepts an arbitrary source AND destination, the battlefield
included, which an exit primitive has no business expressing. What it
did not keep is a continuation: `applyResolvedReplacementEventLocked`
could finish a BATTLEFIELD exit (`executeBattlefieldLeaveLocked`) or a
move carrying a `zoneRoute`, and this one was neither. So a commander
moved by hand out of a graveyard, a hand, a library or the stack paused
on the prompt and then did nothing at all — the prompt closed, the card
stayed where it was, and BOTH answers lost the move.

**Decision: the sandbox move is two verbs wearing one name, and only
one of them is an exit.** A destination of battlefield or stack is an
ENTRY — it owes enters-tapped, enters-with-counters and the ETB fire,
and none of CR 903.9's four destinations are among them — and stays
inline where it was. Every other destination IS an exit and now goes
through `routeCardToZoneLocked` like every other exit in the engine.
The resume comes with it: the `zoneRoute` frame records what the move
asked for and `ev.OldZone` records where the card was, so
`executeZoneRouteLocked` finishes it from whatever zone the window
opened over. No second resume, and the `RepEventMove` branch of the
answer path is now one general case plus the two older hand-rolled
ones (the battlefield entry and the destroy / sacrifice / SBA leave).

Three things fell out of it:

- **The per-zone details survive the pause, because the route already
  carries them.** "Library (bottom)" was a post-move reorder (ADR 0028
  §7) that ran while the paused card was still in its old zone, found
  nothing, and let the commander land on TOP when its owner declined;
  it is now `zoneRoute.ToBottom`, honoured against the settled
  destination. A card moved off the stack by hand now retires its
  `StackMeta` entry (`DropStackMeta`) instead of leaving a ghost item
  on the client's stack.
- **A stale prompt is still pruned** (#701). `pausedZoneChangeStaleLocked`
  keys on `ev.OldZone` and was already zone-general, and the exit
  primitive calls the prune on every landing, so a card that leaves by
  another route while the prompt is open takes the prompt with it —
  and an answer that races the prune is dropped with a breadcrumb
  rather than moving the card a second time out of a zone nobody asked
  about.
- **The `src` ZoneRef stays load-bearing.** The exit primitive finds
  the card by scan, so the sandbox verb checks the card is in the
  named source zone before routing: a stale client request naming a
  zone the card has already left is still `ErrCardNotFound`, not a
  move out of wherever it ended up.

What is deliberately NOT fixed here: a DISCARD does not open the window
at all (`effect_api.go` `discardPicksLocked`, `mutations.go`'s
`DiscardCards`, `pending_choice.go`'s discard leg all call `MoveCard`
raw), so a discarded commander is never offered the command zone. That
is a missing window rather than a missing resume, and every one of
those sites would have to learn to tolerate a pause — the cost path
among them, which CR 601.2h says must not pause at all (§5b).
*Closed by [§5g](#5g-amendment-2026-09-17-a-discard-is-an-exit-too).*

### 5g. Amendment, 2026-09-17: a discard is an exit too

*Amendment, 2026-09-17, branch `fix/799-853-discard-helper`.
Closes [#853](https://github.com/krakenhavoc/cmd_and_ctrl/issues/853)
and [#799](https://github.com/krakenhavoc/cmd_and_ctrl/issues/799).
This is the paragraph §5f left open.*

§5f named the last exit that did not go through the primitive and left
it there. It is fixed now, and the reason it took a second PR is the
reason §5f gave: there was no ONE place to put the window. Five sites
discarded — the CR 514.1 cleanup discard, the effect-discard
continuation (#797), the revealed-hand leg of `ResolvePendingChoice`,
the random discard, and the discard component of an additional cost —
and each moved the card with a raw `MoveCard` in its own three-line
loop. #799 folded them onto `discardCardsLocked(player, cards, opts)`
in `discard.go` first; #853 is then four lines of `zoneRoute` in one
function.

**Decision: a discard is an ordinary exit, and `zoneRoute.Discard` is
the flag that keeps its event shape.** A routed move emits one event,
never two — `EventCounterSpell` for a counter, `EventMill` for a mill,
otherwise `EventZoneMove` — because Syr Konrad and Bloodchief Ascension
watch the whole family and a second event double-counts. A discard
takes the same slot with `EventDiscardCard`, so nothing downstream sees
a discard differently than it did before the window existed.

Where it does NOT follow the mill is the redirect. `Mill` is honoured
only when the card really lands in a graveyard, because CR 701.17a
defines the keyword action by its destination; `Discard` is honoured
wherever the card lands, because CR 701.8a defines a discard by its
SOURCE — "move it from its owner's hand". A commander whose owner takes
the CR 903.9 offer was still discarded, so Megrim and Containment
Construct still see it, and the event's `NewZone` says `command` for a
listener that cares.

Three things fell out of it:

- **A discard can pause, so a multi-card discard is sequenced through
  the resume.** The card whose owner is being asked has not moved, and
  the answer arrives an action later, so the cards after it in the
  batch cannot be discarded on the next line. `zoneRoute.then` carries
  the rest of the batch — the remaining slice, one card shorter each
  time — and the last card's continuation runs the discard's own
  `Then` (#797). A value carried forward rather than a shared cursor,
  for `LoseLifeEachThenForEffect`'s reason (§5b): an undo across the
  open prompt has nothing to put back. Mill made the opposite call in
  #529 and was right to — a paused mill must not re-read the top of
  the library, so it proceeds around the paused card — but a discard
  reads a list that was fixed before the first card moved, so
  sequencing costs it nothing and buys an honest "then".
- **The cost site settles instead of asking.** `zoneRoute.MustSettleNow`
  sets the event's `mustSettleNow`, so the CR 903.9 "may" is skipped
  un-applied and a commander pitched to an additional cost goes to the
  graveyard. Weaker than printed, never stronger; the same posture and
  the same rule (CR 601.2h) as `payLifeAsCostLocked` (§5b), which is
  the other half of the same cost line.
  *(2026-09-24: superseded for a commander by §5af — the owner is now
  asked BEFORE the payment, and the payment still settles.)*
- **The undo snapshot needs its own copy of the route.**
  `cloneReplacementResume` shared the `zoneRoute` on the stated grounds
  that it is written once and only read afterwards. That stopped being
  true the moment it carried a continuation: `runRouteTailLocked` clears
  `then` THROUGH the pointer, exactly as `runDamageTailLocked` does
  (§5c), so a shared struct would let the live game's answer consume
  the snapshot's continuation and a replayed answer would move the card
  and skip the rest of the discard.

What is still NOT fixed: the event a discard pushes through the window
is a plain `RepEventMove` with no CAUSE on it. The destination is
replaceable — which is all CR 903.9 needs — but "if you would discard a
card" is not, so Library of Leng and madness still wait on #650 and
§10a still stands. No catalog replacement fires on a discard today
except the built-in: every `RepEventMove` watcher in the catalog gates
on `OldZone == ZoneBattlefield` or `NewZone == ZoneBattlefield`.

### 5h. Amendment, 2026-09-17: a "may" inside a chosen order is still a question

*Amendment, 2026-09-17, branch `fix/815-847-replacement-outcomes`.
Closes [#847](https://github.com/krakenhavoc/cmd_and_ctrl/issues/847),
noticed by the #802/#801 agent in PR #845 and not fixed there.*

§5a's third limit says an effect that asks its controller a question is
never collapsed, "because skipping the ordering prompt would skip its
question too". That was true of the two paths §5a was about. It was not
true of the two paths that apply several effects once the prompt has
been answered or ruled out, and both of them answered a "may"
on its controller's behalf, in the direction that favours it.

**1. The chosen-order loop asks.** `ResolveReplacementOrder` fires the
whole submitted order in one pass (§5, "one prompt = one ordering
decision"), and it already refused to fire a copy selector or a
shockland's pay-life blind — each queues its own prompt and bails, and
the effects later in the order are left unapplied for the apply-loop
re-entry to pick up. `Optional` had no such branch, so a "may" that
shared a window with any other effect simply happened. Now it takes the
identical branch, through `offerOptionalReplacementLocked` — the same
helper the single-effect path in `applyReplacementsLocked` now uses, so
there is one place that knows when the question is asked and when it is
declined inline (chooser gone, or an entry with nothing to resume it —
§5b's "weaker, never stronger", #359).

The resume is the existing one: `ResolveOptionalReplacement` fires or
skips, then re-enters the apply-loop, which re-gathers. No second
resume and no new frame — the effects after the "may" in the chosen
order are unapplied, so the gather finds them exactly as it finds the
ones after a copy selector. The cost of that, shared with the two older
branches, is that an order of THREE or more whose middle effect pauses
offers the remaining two as a fresh ordering prompt rather than
remembering the tail of the first answer. CR 616.1 re-chooses after
every applied effect anyway, so re-asking is the rules-faithful
direction; it is recorded here because "one prompt, one ordering
decision" is the thing it bends.

**2. The eliminated-chooser fallback drops the question.**
§5b gave `mustSettleNow` a fallback that applies the gathered order
through `skipQuestionsLocked` — anything that would ask its own
question is skipped un-applied rather than fired. The gone-chooser
fallback beside it (§5, the S31 fuzzer finding) passed the gathered
list straight to `applyFirstGatheredLocked`, so the same "may" that a
cost would have skipped was fired when the affected player had left the
table. It routes through `skipQuestionsLocked` too now. The two
fallbacks are the same sentence: an order nobody chose cannot carry an
effect whose answer nobody gave.

A "may" whose own controller is still seated is declined here even
though they could have answered it, because the event they would be
answering about belongs to a player who is gone (CR 800.4a) and the
engine has no way to sequence one question inside an order it is
applying un-prompted. Weaker than printed, never stronger — the posture
every other un-prompted path in this ADR takes.

Nothing new is snapshotted: the "may" pauses on the same
`PendingChoiceOptionalReplacement` and the same `replacementResume`
frame it has used since S17, which `ContinuationCensus.ChoiceResumeFrames`
already counts and `cloneReplacementResume` already copies. The undo
contract from §5b/§5e carries over unchanged — rewinding into the
prompt and answering again lands the same event, because the ordering
answer's applied-effect marks live in `Game.replacementsAppliedThisEvent`,
which `Clone` deep-copies.

### 5i. Amendment, 2026-09-17: "destroyed this way" counts what was destroyed

*Amendment, 2026-09-17, branch `fix/815-847-replacement-outcomes`.
Closes [#815](https://github.com/krakenhavoc/cmd_and_ctrl/issues/815),
noticed by the #708/#807 agent in PR #813 and not fixed there.*

§5d moved the marked-damage clear onto the landed outcome of a
destruction. This is the same move for the destruction's NUMBER.

`destroyPermanentsLocked` counted a leg as destroyed whenever
`routeBattlefieldCardToOwnerGraveyardLocked` returned no error, and
that call returns no error for three things that are not a
destruction: one the CR 614 window cancelled outright (indestructible
granted mid-window, "it isn't destroyed instead"), one a replacement
sent somewhere other than a graveyard, and one that has merely PAUSED
on the CR 903.9 prompt and has not happened yet. Every card that reads
"for each creature destroyed this way" — Fumigate, Deadly Tempest,
Bane of Progress, Blood Money, The Battle of Bywater — was paid for
permanents that were still standing.

**1. The rule is CR 701.8a, read off the landed outcome.** "To destroy
a permanent, move it from the battlefield to its owner's graveyard."
So `destroyedThisWayLocked` asks where the permanent actually ended up:

| Where it landed | Destroyed? |
| --- | --- |
| a graveyard | yes |
| the command zone | yes — CR 903.9, see below |
| exile, hand, library (a replacement rewrote the destination) | no |
| still on the battlefield (the window cancelled it) | no |

The exile row is the judgement, and it is the one the issue left open.
A permanent that an "exile it instead" replacement removed really did
leave the battlefield, and it is tempting to call that destroyed
because the destruction is what moved it. CR 701.8a names the
graveyard, so the engine does not: it was never put into one, so it
was not destroyed. The consequence is deliberate and small —
Fumigate gains nothing for it, Deadly Tempest charges nobody for it,
and a "whenever a creature dies" trigger never saw it either, because
it did not die.

The command-zone row is a **declared carry-over**, not something
CR 701.8a compels: by the letter of the same sentence a commander put
into the command zone was not put into a graveyard either. The engine
has counted it since S23 on the stated grounds that "CR 903.9 replaces
the zone change, not the destruction" (simultaneous.go's header), the
catalog's notes say so on the cards, and changing it would quietly
change every wrath payoff's number for commanders. It stays, in ONE
place — `destroyedThisWayLocked` — which is where to change it if it
ever flips.

The outcome is read off the LIVE BOARD in the continuation rather than
off the settled event, because that is the reading that is still true
after an undo rewinds into an open CR 903.9 prompt and the answer is
replayed. A captured event pointer is the snapshot's problem (§5b);
the board is not.

**2. It is a continuation, because any leg can pause.** Same idiom,
same names as §5b and §5c: `DestroyPermanentsThenForEffect(ids,
then(destroyed []uuid.UUID))` beside the fire-and-forget
`DestroyPermanentsForEffect(ids) int`. The legs are destroyed IN
SEQUENCE, each from the previous one's continuation, with the landed
list carried forward BY VALUE — the property that makes an undo across
the prompt replay identically, for the reason
`LoseLifeEachThenForEffect` gives.

The continuation rides `zoneRoute.then`, the frame #856 added for the
discard batch, so there is one continuation idiom on the exit side and
not two. The destroy / sacrifice / SBA route still performs its own
move (§5f says why folding it into `routeCardToZoneLocked` is a change
of its own), so the route it now carries is flagged
`ViaBattlefieldLeave` and exists only to hold `then`:
`routeBattlefieldExitThenLocked` puts it on the event and
`finishBattlefieldLeaveLocked` runs it from the one place both the
unpaused path and the CR 903.9 resume land in.

**3. The pause does not break the simultaneity batch.** Sequencing a
batch through a prompt would normally close the batch on the way out
and re-open it — or not — on the far side, which is exactly what
simultaneous.go exists to prevent: the copies are taken BEFORE the
first move, and a batch re-taken afterwards has lost the creatures
that already left. So the copies are taken once and carried forward in
the continuation with the landed list (`simultaneousExitSnapshotLocked`
/ `publishSimultaneousExitLocked`), and every leg re-publishes the same
ones. A Blood Artist still sees the whole board die with it, on either
side of a commander's prompt.

**4. What can now pause that could not before.** A `DestroyAllMatching`
with a `Then` clause — and only one with a `Then`; the fire-and-forget
sweeps are untouched. Five cards: Fumigate, Deadly Tempest, Bane of
Progress, Blood Money, The Battle of Bywater. When a commander is
caught in one of those wipes, the rest of the sweep AND the "for each"
clause now happen when its owner answers CR 903.9, an action later,
instead of happening immediately with the commander counted on the
strength of the prompt having been queued. The observable cost is the
one the drain (§5b), the damage batch (§5c) and the discard batch
(§5g) already pay, and it buys the only thing that can report a true
number.

`Then` also receives the swept CARDS narrowed to the ones that were
destroyed, so the clause that reads the cards (Deadly Tempest's
per-controller tally, The Battle of Bywater's "creatures you control")
and the clause that reads the count can no longer disagree. That was
already the stated intent of the indestructible filter in mass.go; it
is now true of the permanents the window takes away mid-sweep too.

**5. The fire-and-forget count and the SBA flag.**
`DestroyPermanentsForEffect` keeps its `int` and it now means the same
thing — how many of the legs that SETTLED landed as destructions —
which is every leg unless one paused. A card that reads the number
must use the `Then` form; that is what its doc comment says and what
AGENTS.md §7 (now docs/adding-cards.md) says. The state-based-action sweep never wanted a
destruction count: its question is "did this pass do anything", and it
now answers that from the `doomed` set it collected rather than from a
number that deliberately excludes a cancelled destruction the sweep
still has to look at again.

**Not fixed here**, and listed so the next reader does not assume it
was: `ExileCardsForEffect` and `BounceCardsToHandForEffect`
(simultaneous.go) count a paused or cancelled leg exactly the way the
destroy sweep used to, and a paused exit whose prompt is DROPPED —
its chooser left the game (`finishDroppedReplacementLocked`,
mutations.go) or it went stale (`dropStaleReplacementResumeLocked`,
pending_choice.go) — never runs its route's continuation, so a
sequenced batch behind it stalls. That hole is #853's as much as this
one's; both are filed separately. (Both are now closed — §5j and §5k.)

### 5j. Amendment, 2026-09-17: a prompt taken away is still an outcome

*Amendment, 2026-09-17, branch `fix/865-866-route-tail`.
Closes [#865](https://github.com/krakenhavoc/cmd_and_ctrl/issues/865),
filed by the #847/#815 agent in PR #863 and listed as not-fixed at the
end of §5i.*

§5g gave an exit a continuation (`zoneRoute.then`) and §5i put a
sequenced batch on it. Both assumed a paused prompt is eventually
ANSWERED. Two things take a prompt away instead, and both simply threw
the frame out:

- **dropped** — its chooser left the game, so nobody can answer it
  (`cleanupStackForEliminatedLocked` → `finishDroppedReplacementLocked`,
  mutations.go, CR 800.4a);
- **pruned** — the card moved by some other route while the question
  was open, so the move the prompt asks about can never happen
  (`pruneStaleZoneChangeChoicesLocked`, #605/#701, and its answer-path
  twin `dropStaleReplacementResumeLocked`).

The continuation went out with the frame. A two-card discard stopped
after the first card, a `DestroyAllMatching` with a `Then` stopped
after the commander, and the caller's own clause — "then draw two",
"for each creature destroyed this way" — never ran at all. The batch
did not fail; it waited forever.

**1. Abandoning is a terminal outcome, and has one function.** #808
made "the player left" a terminal outcome of the life and damage tails
for exactly this reason, and this is the same move for the exit:
`abandonZoneRouteLocked(frame)` (zone_route.go) releases the CR 614.5
once-per-event entry and runs `runRouteTailLocked`. All three sites
call it; none of them has a copy of the reasoning.

**2. Nothing moves, and the leg reports itself as not landed.** A
paused route has moved nothing — the card is still in its old zone and
no event has been emitted (`routeCardToZoneLocked`) — so an abandoned
route is shaped exactly like a CR 614.10 cancellation: no
`EventDiscardCard`, no `EventZoneMove`, no `EventLTB`. It follows that
the leg is not counted, and it follows without a flag: every reader of
a route's outcome reads the LIVE BOARD (`destroyedThisWayLocked`,
`landedInZoneLocked` — §5i, §5k), and the board still has the card
where it was. A commander whose owner conceded mid-prompt is not
"destroyed this way", and a discard that never left the hand did not
happen.

**3. Every other exit of the frame, too.** Once "the tail runs at every
terminal outcome" is the rule, the exceptions are bugs waiting to be
found rather than decisions. `routeCardToZoneLocked` and
`executeZoneRouteLocked` now run the tail from a deferred terminal
outcome covering every return — a card that is nowhere, a destination
that cannot be resolved, a failed `MoveCard`, the apply-loop erroring —
rather than from the two branches that remembered to. The pause is the
one exit that is deliberately not terminal, and it is the one the
defer skips. `finishBattlefieldLeaveLocked` already made this call for
the other exit ("the tail runs even when the move failed"); this is
that rule, applied to the shared primitive.

**4. The prune sweeps before it runs anything.** A tail may queue the
next leg's prompt, and when that leg lands it re-enters
`pruneStaleZoneChangeChoicesLocked` through `executeZoneRouteLocked`.
So the prune collects its frames and drops every one of them from the
queue FIRST, then runs the tails — the shape
`cleanupStackForEliminatedLocked` already used for the dropped frames
of #808, and for the same reason: walking a slice by index while a
callee mutates it is the bug this avoids.

**5. What this does not change.** Nothing about who is asked, when, or
what an answered prompt does. The only observable difference is that a
batch behind an abandoned prompt now finishes, with the abandoned leg
counted as nothing.

### 5k. Amendment, 2026-09-17: one batch body, and "this way" means arrived

*Amendment, 2026-09-17, branch `fix/865-866-route-tail`.
Closes [#866](https://github.com/krakenhavoc/cmd_and_ctrl/issues/866),
filed by the #847/#815 agent in PR #863 and listed as not-fixed at the
end of §5i.*

§5i fixed the destroy sweep's count and left the exile and bounce
sweeps counting the way it used to: a leg the CR 614 window had
cancelled, and a leg that had merely PAUSED on the CR 903.9 prompt,
were both counted as having moved. Settle the Wreckage
(`b29ExileAttackersThenTheyFetchBasics`) read one of those numbers
synchronously, so it handed its victim a basic land for every attacking
creature whose owner had been *asked* about the command zone.

**1. The rule for these two is CR 400.7, not CR 701.8a.** A card that
changes zones becomes a new object in the zone it arrives in, so "for
each card exiled this way" means the cards that reached EXILE.
`landedInZoneLocked` (simultaneous.go) asks exactly that, against the
destination the route requested:

| Where it landed | Exiled this way? |
| --- | --- |
| exile | yes |
| the command zone (CR 903.9 took the offer) | **no** |
| anywhere else (a replacement rewrote the destination) | no |
| still where it was (cancelled, or the prompt abandoned — §5j) | no |

The command-zone row is where this parts company with destroy, and the
difference is not an inconsistency. §5i counts a commander as destroyed
because CR 903.9 replaces the zone change and not the destruction — the
permanent was still destroyed. Nothing correspondingly replaces the
fact that an exile put the card in exile: it did not, so it was not
exiled this way. The two rules live one function apart
(`destroyedThisWayLocked`, `landedInZoneLocked`) and
`routeLegLandedLocked` picks between them.

**2. One body, not three.** Writing §5i's sequencing twice more would
have been three copies of one loop. It is now
`routeAllThenLocked(route, ids, then(landed))` plus its fire-and-forget
twin `routeAllLocked(route, ids) int`, parameterised by a `zoneRoute`
TEMPLATE — the description of what each leg is — and three small
switches on it: which mover the leg takes (`routeLegLocked`), what
counts as nothing to do (`routeLegNothingToDoLocked`), and what counts
as landed (`routeLegLandedLocked`). The destroy sequencing from §5i was
rebased onto it and `destroyEachStepLocked` is gone; the destroy
fire-and-forget loop the SBA sweep shares went the same way. The
templates are `destroyRoute`, `exileRoute`, `bounceRoute`, and the
destroy one carries no destination at all — `ViaBattlefieldLeave` says
the move belongs to `executeBattlefieldLeaveLocked`, which names its
own (§5i.2, §5f).

A leg with nothing to do is now SKIPPED rather than routed — a card
that is not where the route expects it, or is already at the
destination. That was true of the destroy sweep's sequenced form
already; extending it is what stops a batch from opening a CR 614
window (and a commander's prompt) for a move that cannot happen.

**3. The pause keeps the batch open on this side too.** `zoneRoute`
already carried `simultaneousExit` for §5i's destroy legs;
`executeZoneRouteLocked` now publishes it around the move and the
continuation the way `finishBattlefieldLeaveLocked` does, so an exile
or bounce batch that stops for a CR 903.9 answer is still one event to
the watchers in it.

**4. What can now pause that could not before.** An `ExileAllMatching`
or `BounceAllMatching` with a `Then`, and `ReturnAllToHand` with one —
and only those; every fire-and-forget sweep in the catalog (Farewell,
Merciless Eviction, Evacuation, Cyclonic Rift, River's Rebuke, Whelming
Wave, Wash Out, Aetherize, Aether Gale, Selective Obliteration,
Desynchronization, Wave Goodbye, Perplexing Test) is untouched. One
card reads such a count today: **Settle the Wreckage**. When an
attacking commander is caught in it, the rest of the sweep and the
"search for that many basic lands" now happen when its owner answers
CR 903.9, an action later, instead of happening immediately with the
commander counted on the strength of the prompt having been queued.

**5. The fire-and-forget counts.** `ExileCardsForEffect` and
`BounceCardsToHandForEffect` keep their `int` and their signatures, and
the number now means what `DestroyPermanentsForEffect`'s has meant
since §5i: how many of the legs that SETTLED landed where the route
asked. A cancelled leg is not in it; a paused leg cannot be, which is
what the `Then` forms are for.

*#870: the SINGLE-CARD read-back joins this body rather than keeping
its own — `ExileCardThenForEffect` is a wrapper over
`ExileCardsThenForEffect` with a batch of one, so one card gets the
same CR 400.7 answer and the same replay-under-undo as a sweep.*

### 5l. Amendment, 2026-09-18: a mill counts what landed

*Amendment, 2026-09-18, branch `fix/893-894-mill-and-living-death`.
Closes [#893](https://github.com/krakenhavoc/cmd_and_ctrl/issues/893),
filed by the #870/#877 agent in PR #878.*

§5i fixed the destroy sweep's number and §5k fixed exile's and
bounce's. The mill was the fourth verb with a "this way" clause on it
and the one nobody had looked at: `MillToZoneForEffect` returned every
leg that had not PAUSED, so the list it handed back held a card the
CR 614 window had cancelled, a card a replacement had sent somewhere
else, and — because a pause is the one thing it did check — nothing at
all for the leg that mattered most. Oona, Queen of the Fae reads that
list as "for each card of the chosen color exiled this way" and made a
Faerie for a commander whose owner was still being ASKED about the
command zone.

**1. The rule is CR 400.7, read against the destination the mill asked
for.** Not a new rule and not a new function: `landedInZoneLocked` is
the one §5k wrote, and the mill asks it the same question exile and
bounce do.

| Where it landed | Milled this way? |
| --- | --- |
| the destination the mill named (a graveyard, or exile for "exile the top N") | yes |
| the command zone (CR 903.9 took the offer) | no |
| anywhere else — "if a card would be put into a graveyard from anywhere, exile it instead" | no |
| still on the library (cancelled, or the prompt abandoned — §5j) | no |

The event shape already agreed with this and had since #529:
`zoneRoute.Mill` is honoured only when the card really reaches a
graveyard, because CR 701.17a defines the keyword action by its
destination. What did not agree was the number the caller was handed.
Now one answer serves both.

**2. One body, and no second mill.** The mill joins
`routeAllThenLocked` with a fourth template, `millRoute(player, dest)`
— a function rather than a package var because two things about a mill
belong to the caller: the destination (a graveyard for CR 701.17a's
mill, exile for "exile the top N cards of your library", which is not a
mill) and the Actor, which is the player whose library is being read
and not the card's owner.

`MillToZoneThenForEffect(player, n, dest, until, then)` is the
continuation form, `MillToZoneForEffect` keeps its signature and its
slice, and both plan the mill through `millPlanLocked` so they cannot
disagree about what a mill of n is. The fire-and-forget form needed the
IDs rather than a count, so `routeAllLocked`'s loop became
`routeAllLandedLocked` and the count is its length — one loop, not two.

**3. `until` is answered before the first move, and that is exact.**
Helm of Obedience's "mills until a creature card is put into their
graveyard" is a predicate on the card that came OFF THE LIBRARY, not on
where that card ended up, and the batch was already chosen up front
(#529). So the run is truncated in the plan, which is what lets the
plan be a plain list of IDs — the only thing the shared body takes —
and it is identical to the old post-move loop card for card.

Its one deviation is now declared on the card: a commander that takes
the command zone was never put into a graveyard, so by CR 701.17a's
letter the Helm should keep milling, and it stops instead. That is the
caveat Helm of Obedience carries, rewritten to say so.

> **Amendment (2026-09-21, [#1159](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1159)): §3 was wrong, and
> the deviation it declared was the bug.** "Exact" was the claim that
> answering `until` before the first move is card-for-card identical
> to answering it after the last, and it is not: a card the CR 614
> window diverts comes off the library and never arrives, so the two
> readings disagree on exactly the case §3 shipped as a caveat. CR
> 400.7 — the reading `landedInZoneLocked` already gives the `Then`
> continuation, §5l — says the clause counts the object that ARRIVED.
>
> What changed: `millPlanLocked` still chooses the whole candidate set
> up front, top-down, before anything moves, so #529's paused-leg
> behaviour and the flat list of IDs are untouched. It no longer
> TRUNCATES that list. The verdict moved into the routing loop, as a
> stop predicate `routeAllThenUntilLocked` and
> `routeAllLandedUntilLocked` consult only for legs that landed.
>
> The clause is now typed as a function of the whole landed list,
> `func([]Card) bool`, rather than of one card. The loops carry that
> list forward by value across a pause (§5b), so a predicate over it
> is pure and an undo that rewinds into an open CR 903.9 prompt asks
> the same question twice and gets the same answer. A per-card
> predicate accumulating state across legs — Improvisation Capstone's
> running mana-value total — would be consumed by the first run and
> wrong on the replay, which is the reason for the shape and not a
> stylistic preference. `effects.UntilCard` and
> `effects.UntilTotalManaValue` are the two catalog shapes.
>
> The fire-and-forget form keeps §4's trade in one more place: a leg
> paused on CR 903.9 has not landed when the loop asks, so the run
> carries on past it rather than waiting. A card that must be exact
> about where the run ends uses the `Then` form, which both Helm of
> Obedience and Improvisation Capstone do.
>
> Helm of Obedience's "until" caveat and Improvisation Capstone's
> diverted-card caveat both come off. What Helm still declares is the
> OTHER half of its printed sentence: X bounds the cards the run takes
> off the library, not the cards that arrive. That is the mill AMOUNT
> (CR 701.17b counts cards moved, and it is the number Bruvac the
> Grandiloquent doubles), not the clause, and it is filed rather than
> folded in here. *(Closed 2026-09-21 by
> [#1161](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1161),
> §5z: the bound is not the amount, it is the rest of the same clause,
> and the fire-and-forget form's trade named in the paragraph above is
> gone because that form no longer takes an `until` at all. §5aa then
> made each repetition of the run its own one-card mill instruction, so
> a mill-amount replacement doubles the repetitions without touching
> the bound.)*

**4. The two forms differ in one thing, and #529 chose it.** A paused
mill must not re-read the top of the library, and the plan-up-front
answers that for both forms. What the FIRE-AND-FORGET form keeps is
#529's second half: it proceeds AROUND the paused card, milling the
rest on this line, because nothing is waiting on its answer. The `Then`
form cannot — a list that is still being decided is not a list — so it
sequences, and the rest of the mill happens when the prompt is
answered. That is the same trade §5i's destroy batch and §5g's discard
batch make, and it is the only version that can report a true list.

**5. What can now pause that could not before.** Five catalog readers,
and only readers; every fire-and-forget mill in the catalog is
untouched.

- **Oona, Queen of the Fae** — the issue. The Faeries wait for the
  answer and a commander that takes the command zone pays for none.
- **Helm of Obedience** — "a creature card put into their graveyard" is
  now read after the answer, so a commander that goes to the graveyard
  IS reanimated. It used to read the list with the prompt open, find
  nothing, and drop its own second half.
- **Sphinx's Tutelage** — the repeat is recursion through the
  continuation rather than a loop, so "if two nonland cards that share
  a color were milled this way" is asked about cards that arrived.
- **Dread Summons** — the seats are milled in sequence, each from the
  previous one's continuation, with the creature tally carried forward
  BY VALUE for the reason `LoseLifeEachThenForEffect` gives (§5b).
- **Oblivion Sower** — it walks the exile zone rather than the returned
  slice, which is the same read one line too early.

**6. Nothing new is snapshotted.** The mill rides `zoneRoute.then` and
the `replacementResume` frame every other exit has used since §5g, and
`cloneReplacementResume` already gives an undo snapshot its own copy of
the route. The undo contract is the one §5k's exile batch signs, and
`milled_this_way_test.go` pins it: rewind into the open prompt, answer
again, and the same cards are milled and the same list reported,
because the landed list is carried forward by value.

### 5m. Amendment, 2026-09-18: a card that exiles and then uses the card waits

*Amendment, 2026-09-18, branch `fix/893-894-mill-and-living-death`.
Closes [#894](https://github.com/krakenhavoc/cmd_and_ctrl/issues/894),
filed by the #870/#877 agent in PR #878.*

§5k gave the batch a continuation and #870 gave the single card one.
This is the two catalog callers that still wrote the next line instead
of handing one over, and the first of them lost a card doing it.

**1. Living Death, and the only bug in this pair that changes an
outcome.** "Each player exiles all creature cards from their graveyard,
then sacrifices all creatures they control, then puts all cards they
exiled this way onto the battlefield." The three passes were three
loops, and the first loop's legs can PAUSE: a commander card in any
graveyard asks its owner about the command zone. The swap did not wait.
It sacrificed, it reanimated what was in exile at that moment, and it
finished — and the commander then landed in exile with the step that
would have returned it already over. Stranded, with nothing in the game
that could ever move it again.

Now the exile is ONE batch (`ExileCardsThenForEffect`) and the other
two passes are its continuation. Three things fall out of it:

- **The reanimated set is the LANDED list**, which is precisely what
  "all cards they exiled this way" means (CR 400.7, §5k). A commander
  that takes the command zone is not in it and does not come back —
  the right answer, where the old loop had no answer at all.
- **Both remaining passes share ONE continuation**, because a
  battlefield ENTRY cannot pause:
  `ReturnFromExileToBattlefieldForEffect` consults the pipeline before
  the card leaves exile and DROPS the return if a CR 616 prompt is
  queued rather than waiting on it. If that ever changes, the
  reanimation half needs a continuation of its own.
- **Both sides are gathered before anything moves**, the graveyard side
  in particular. The creatures sacrificed in pass 2 land in graveyards,
  and a set re-gathered on the far side of the exile would reanimate
  them too — the trick the card is built on, and it is now protected by
  a value carried into the continuation rather than by the passes
  happening to run back to back.

The sacrifice pass is still per-card and fire-and-forget. A commander
sacrificed there is asked its own CR 903.9 question and lands a beat
later, which strands nothing — the card is where it was until the
answer — and nothing in Living Death reads the sacrifice. There is no
batch-with-continuation form of sacrifice to use; when one exists this
is a caller for it.

**2. Path to Exile, and the reason it is here anyway.** The outcome was
always right: "Exile target creature. Its controller may search their
library for a basic land card." The search ran on the next line, so a
commander's owner was offered the search while their own command-zone
question was still open — two prompts at once, in the wrong order, at a
table where the second one is a reasonable thing to answer first. It
moves into `ExileTarget.Then` and the `exiled` answer is deliberately
IGNORED: the search is a separate sentence, not an "if you do", so it
is offered whichever way the question is answered. Only the ORDER
changes, which is the whole of the fix and the whole of its risk.

**3. The `Flicker` primitive is Living Death with one card.** "Exile
it, then return it" was the same two lines, and a flickered commander
was asked about the command zone, had its return run against an empty
exile, and stayed in exile for good. It is `ExileTarget.Then` now,
gated on `exiled` this time — a commander that takes the command zone
stays there, which is what CR 903.9 says happens and not a card lost.
One catalog card uses it today (Y'shtola Rhul); every future one gets
the fix for free, which is the argument for putting it in the primitive
rather than in the card.

**4. What can now pause where it could not before.** Living Death's
sacrifice and reanimation halves, Path to Exile's search, and any
`Flicker`. In each case the delay is one action and it happens only
when a commander is actually caught in the effect.

**5. What was deliberately NOT converted**, so the next reader does not
assume it was missed:

- **The mass exiles with no `Then`** — Farewell's up-to-four halves,
  Merciless Eviction, Selective Obliteration. §5k already declared the
  fire-and-forget sweeps untouched; no half reads another's outcome and
  nothing is stranded, so what a paused leg costs them is interleaving,
  not correctness.
- **Exile-then-a-silent-unconditional-clause** — Swords to Plowshares,
  Solitude, Resculpt, Anguished Unmaking, Ashes to Ashes, Cemetery
  Reaper, Heritage Reclamation, Patron of the Vein, Deathrite Shaman's
  two graveyard modes. The clause is not gated on the exile and asks
  nobody anything, so the order is unobservable.
- **Exile-then-a-clause-about-the-CARD** — Cling to Dust, Scavenging
  Ooze, Deluge of the Dead ("if it was a creature card"). The condition
  reads the card's type, which is known before the move, and CR 903.9
  is a "may" the clause does not mention. Gating these on the landed
  outcome is a rules question rather than a plumbing one, and it is not
  this issue's.
- **Deathrite Shaman's mana mode.** Its target is a land card in a
  graveyard, which the CR 903.9 built-in can only fire for if a land is
  flagged as a commander, and the follow-up is MANA — delaying that
  behind a prompt in the middle of paying for something is a change
  with a bigger blast radius than the ordering it would fix.

**6. Nothing new is snapshotted.** Both cards ride
`ExileCardsThenForEffect` / `ExileCardThenForEffect`, which ride
`zoneRoute.then` and the `replacementResume` frame from §5g. The undo
contract is §5k's and `paused_exile_continuations_test.go` pins it on
the card: rewind into the open prompt, answer the other way, and the
board follows that answer.

### 5n. Amendment, 2026-09-18: a tuck waits for the CR 903.9 answer

*Amendment, 2026-09-18, branch `fix/783-478-tuck-and-fetch-pause`.
Closes [#783](https://github.com/krakenhavoc/cmd_and_ctrl/issues/783),
filed while reviewing PR #773.*

A library is a CR 903.9 destination. §5f made a tuck pausable and §5m
made the exile's callers wait; the tuck's callers were still writing the
next instruction on the next line, because `TuckToLibraryForEffect`
returns `nil` whether the card moved or a prompt was queued. Three
catalog cards read straight past the question.

**1. Chaos Warp, and CR 608.2c.** "The owner of target permanent
shuffles it into their library, then reveals the top card of their
library. If it's a permanent card, they put it onto the battlefield."
The instructions run in order, and the shuffle-in cannot be finished
while it is still a question. The old code shuffled and revealed with
the commander still on the battlefield; an owner who then declined had
their commander land on **top** of the already-shuffled library rather
than shuffled into it. That was the card's declared caveat and the only
reason it was not `full`. The shuffle and the reveal are now the tuck's
continuation, and the answer is deliberately **ignored**: the shuffle is
one sentence about the library, not an "if you do", so a commander that
goes to the command zone instead still leaves its owner shuffling and
revealing. Chaos Warp is `full`.

**2. The God-Eternals, and a positioned landing.** "Put it into its
owner's library third from the top" was a tuck to the TOP followed by a
remove-and-reinsert on the next line. With the prompt open the card was
still in the graveyard or in exile, so the reinsert's `Remove` returned
`ErrCardNotFound` and the trigger logged an `EventEffectError`; when the
owner then declined, the God-Eternal landed on top. God-Eternals are
commonly commanders, so this was a normal path rather than a corner.
`TuckToLibraryAtDepthForEffect` already existed (§5f's `zoneRoute.Depth`
rides the route and is applied against the SETTLED destination);
`b22TuckThirdFromTop` simply predated it. The reposition is now a
**positioned landing** — the card is placed once, where the card says —
and no continuation is needed, because nothing follows the tuck.

**3. Aetherspouts counts what landed.** Each owner's "top or bottom for
each" is asked as a scry over the cards that reached their library, and
the count included an attacking commander whose tuck had merely PAUSED.
The owner scried a library card they had no right to look at, and the
commander landed on top afterwards, never ordered. The scry is now the
batch's continuation over the LANDED list — CR 400.7's reading, §5k's.

**4. Sylvan Library's chain.** The put-back leg tucked and then asked
the next card's question on the next line, so a drawn commander put back
was asked about the command zone while the second "pay 4 life or put it
back" was already on the table. The next link now hangs off the tuck's
continuation, for the same reason the first link hangs off the answer
before it.

**5. One route template, two halves.** Rather than a fifth copy of the
sequencing, the tuck is a `zoneRoute` template beside `destroyRoute`,
`exileRoute`, `bounceRoute` and `millRoute` (§5k, §5l), with `TuckOptions`
naming the position (top, bottom, Nth from the top). Both halves are
built from it: `TuckCardsToLibraryThenForEffect` /
`TuckToLibraryThenForEffect` sequence through `routeAllThenLocked`, and
the fire-and-forget `TuckToLibraryForEffect` /
`TuckToLibraryAtDepthForEffect` keep their signatures and their single
`routeCardToZoneLocked` call. The single-card `Then` form is a wrapper
over the batch, exactly as `ExileCardThenForEffect` is (#870).

**6. What was deliberately NOT converted.** Sensei's Divining Top
("draw a card, then put this artifact on top of its owner's library")
and Mistveil Plains — in both the tuck is the LAST instruction, so
fire-and-forget is the right form and a pause costs nothing. Teferi,
Hero of Dominaria was already on the at-depth entry point.

**7. Nothing new is snapshotted.** The tuck rides `zoneRoute.then` and
the `replacementResume` frame from §5g, with §5k's undo contract;
`paused_tuck_continuation_test.go` (engine) and
`paused_tuck_continuations_test.go` (catalog) pin it.

### 5o. Amendment, 2026-09-18: an entry can pause, and the effect waits

*Amendment, 2026-09-18, branch `fix/783-478-tuck-and-fetch-pause`.
Closes [#478](https://github.com/krakenhavoc/cmd_and_ctrl/issues/478),
filed by the batch 16 card agent in PR #477 and re-confirmed in the
2026-09-14 triage sweep.*

§5f gave the EXIT side a resume that finishes a move from whatever zone
the window opened over. This is the ENTRY side's, and the bug it closes
is worse than a missing prompt: with two entry replacements on one
fetched permanent (Kismet plus Thalia, Heretic Cathar on a Guildgate)
the CR 616 ordering prompt was still queued, the player still answered
it, and **the card was still in the library afterwards**. The library was
never shuffled either.

**1. The old reasoning, and the half of it that was right.** Three
effect-side entries — the library search, the exile return and the
reanimation — deliberately did not set `entryResumable`, with the
argument written out at length above `searchEnterBattlefieldLocked`:
`executeEntryToBattlefieldLocked` can finish the MOVE, but it knows
nothing about the search that started it, so the library would never be
shuffled, `EventSearchLibrary` would never fire, and the `Then`
continuation would never run — and a missing shuffle silently leaks
library order, which is worse than a missing prompt.

That is a correct account of the COST and the wrong conclusion. It
justifies the one-replacement case, where the pipeline never pauses and
a fetched shockland simply enters tapped with no payment offered
(weaker than printed, never stronger — the posture `entryResumable`
exists to enforce). It does not justify the two-replacement case, which
is not a graceful degradation at all.

**2. The answer is the one the exit already had.** Not "don't resume":
carry the duties across the pause, exactly as `zoneRoute` carries the
destination, the to-the-bottom instruction and the caller's
continuation. `ReplacementEvent.entryTail` (`entry_tail.go`) holds what
the effect still owes — the CR 400.7 new object an exile return mints,
and `then`, the rest of the effect — and the same
`replacementResume` frame every other paused event uses carries it.
There is no second entry resume:
`applyResolvedReplacementEventLocked`'s entry branch →
`executeEntryToBattlefieldLocked`, which is also now the finisher the
INLINE path runs, so a fetched permanent cannot enter differently
depending on whether anybody happened to be asked a question.
`enterBattlefieldThroughPipelineLocked` is the entry primitive the three
sites share, built to `routeCardToZoneLocked`'s shape: paused means
nothing moved, and every other exit is terminal and runs the tail.

**3. What can now pause where it could not before.** A library search
(`SearchLibraryThenForEffect` and every wrapper over it — every fetch,
tutor and Cultivate in the catalog), `ReturnFromExileToBattlefieldForEffect`
(every blink and flicker), and `ReturnFromGraveyardUnderControlForEffect`
with a battlefield destination (every reanimation). In each case the
delay is one action and it happens only when two entry replacements
apply, or a shockland is fetched, or a Clone is reanimated. The public
`...ForEffect` signatures are unchanged; what changed is that
`ReturnFromExileToBattlefieldForEffect` may return `uuid.Nil` with a nil
error meaning "not yet", which was already its cancel-and-redirect
return, and that the line after a fetch may run one action later than
the call. A card that reads what arrived uses `SearchLibrarySpec.Then`.

**4. A multi-card fetch is sequenced.** A search may take more than one
card, and a battlefield take is an entry, so the takes go IN SEQUENCE —
each from the previous one's continuation, with the found list carried
forward by value — and `finishSearchLocked` (the shuffle,
`EventSearchLibrary`, `spec.Then`) is the base case. Skyshroud Claim's
second Forest does not arrive over the top of the first one's open
question. The same idiom §5g's discard batch and §5k's exit sweeps use,
and for the same undo reason.

**5. Two rules that had to move with it.**

- **CR 305.2, the land drop.** The resume bumped `LandsPlayedThisTurn`
  for "a land with no stack item", which identified the land play
  correctly while the land play and stack resolution were the only
  resumable entries and would have counted a fetched, reanimated or
  blinked land now that they are not. The signal is declared on the
  event (`landPlay`) instead of inferred.
- **#701's stale-prompt prune.** A paused entry moves nothing, so the
  card sits in its LIBRARY with the question open and a mill, a draw or
  an opponent's exile can take it. `pausedZoneChangeStaleLocked` covers
  entries now (a card already on the battlefield is not stale — the
  resume short-circuits), and `executeEntryToBattlefieldLocked` refuses
  to move a card that is no longer in `ev.OldZone` as the backstop for a
  departure the prune does not run at. The abandoned entry's tail still
  runs, so the search behind it is not stranded.

**6. §5m's caveat is discharged.** It said Living Death could hang both
of its remaining passes off one continuation "because a battlefield
ENTRY cannot pause", and that if that changed the reanimation half would
need a continuation of its own. It does not: the return is no longer
DROPPED on a pause, so a creature whose entry stops for a prompt arrives
when the answer comes and the rest of the pass carries on around it —
the fire-and-forget posture the sacrifice pass already has. Nothing in
Living Death reads the returns, and nothing is stranded.

**7. The one entry that still cannot pause.**
`putOntoBattlefieldFromZoneLocked` — the hand / library "put onto the
battlefield" batch (#654, #745). It runs every card's pipeline against
the pre-entry board and then moves them together, which is what makes
"any number of permanent cards" a simultaneous entry (CR 614.12,
CR 603.6a); a per-card resume would break that. A card of that batch
whose pipeline pauses stays where it was: weaker than printed, never
stronger, and it is now the only site `optionalReplacementResumableLocked`
and `offerEntryLifePaymentLocked` refuse to prompt for.

*Superseded 2026-09-23 (#1322):* the batch is resumable now. It walks its
cards' windows one at a time, carries itself across a question on
`entryTail.batch`, and lands everything once the last answer is in, so
simultaneity survives the pause. The one entry left unflagged is the
sandbox `move_card` verb. See the
[ADR 0061 amendment of 2026-09-23](0061-token-creation-and-discard-are-replaceable-events.md#amendment-2026-09-23-a-simultaneous-entry-can-ask-can-come-from-two-zones-and-the-exile-return-reports-what-arrived).

**8. Nothing new is snapshotted.** `entryTail` rides the
`replacementResume` frame the census already counts
(`ChoiceResumeFrames`), and gets its own copy in
`cloneReplacementResume` for the reason `zoneRoute` and `damageTail` do:
its `then` is cleared THROUGH the pointer, so sharing the struct would
let the live game's run consume the snapshot's continuation.
`paused_entry_continuations_test.go` pins the undo — rewind into the
open entry prompt, answer it again, and the Guildgate arrives again.

### 5p. Amendment, 2026-09-18: regeneration is an engine built-in on the destroy event

**Status:** Accepted (#667). Extends Decision 5 and Decision 8; no
decision is reversed.

CR 701.19 was the last thing in the sprint's "S30 tail" that the
engine could print and not read. There was no regeneration shield, no
"regenerate" primitive and no destruction replacement, so "it can't be
regenerated" was cosmetic on every card that printed it — eleven of
them in the catalog — and Asceticism plus fourteen batch skips were
waiting on it.

**1. The shield is a count on the permanent, not a scoped effect.**
`Card.RegenerationShields int`. CR 701.19a creates a shield *for a
permanent*; it changes no characteristic, it is consumed rather than
expiring when it applies, and "regenerate it twice" is two shields
that survive two destructions. A per-object integer says all of that;
a [ADR 0063](0063-durations-and-control.md) `Duration`-scoped entry
would have said none of it, because `ScopedStatics` is the registry
for continuous effects and a shield is not one. It is deliberately NOT
a counter (CR 122): nothing that reads, removes, doubles or
proliferates counters may see it, so it does not live in
`Card.Counters`. It clears at the cleanup step beside the marked
damage (`sweepTurnEndLocked`) and on the way off the battlefield
(`MoveCard`'s exit cleanup), the latter because CR 400.7 makes the
card in the next zone a new object.

**2. One built-in replacement owns the rule.**
`regenerationShieldReplacement` in `builtin_replacements.go`, beside
CR 903.9's, because the rule is printed in the Comprehensive Rules
rather than on any object and the shield outlives the ability that
made it — the Asceticism that shielded your creature may be gone
before the shield is spent. Its `AppliesTo` is "this is a destruction,
the destroying effect did not forbid regeneration, and the permanent
has a shield"; its `Replace` spends one shield, cancels the move, taps
the permanent, clears its damage through the shared
`clearBattlefieldDamage`, removes it from combat through #921's
`removeFromCombatLocked`, and emits `EventRegenerated`.

Cancelling rather than redirecting is what makes the rest fall out
right: nothing leaves the battlefield, so no `EventLTB` fires, no
dies-trigger sees it, and `destroyedThisWayLocked` reads the live
board and counts no destruction (§5i).

**3. It is NOT flagged `PureCancel`, although it cancels.** That flag
(§5a) declares that `Replace` "rewrites no other field on the event
and changes nothing else in the game", and this one changes four
things about the permanent. The cost of leaving it false is a CR 616
ordering prompt in the single window where a second replacement also
applies — a shielded COMMANDER, where CR 903.9 is also offering — and
that prompt is the correct outcome, not a wart: CR 616.1 gives the
affected permanent's controller the choice. Both orders reach the same
board (regeneration first cancels the move; CR 903.9 first rewrites a
destination the CR 616.1f re-check then lets the shield cancel
anyway), but the question is genuinely asked.

Two SHIELDS never prompt, and not through §5a's identical-window rule:
a built-in is registered once per game, so two shields on one
permanent are ONE applicable replacement in the gather. The second
waits for the next destruction.

**4. "Destruction" is declared on the event, never derived.**
`ReplacementEvent.Destruction`. Every way a permanent leaves the
battlefield goes through one exit primitive — destroy, sacrifice
(CR 701.21a), the legend rule, an illegally attached Aura (CR 704.5m),
zero toughness (CR 704.5f), zero loyalty (CR 704.5i), zero defense
(CR 704.5v/w) — and every one of them ends in the same graveyard, so
there was nothing a reader could have looked at to tell them apart.
Indestructible sidesteps the question by filtering BEFORE the window
opens; a replacement cannot. So the destroy route sets the flag
(`destroyRoute`) and every other exit uses `battlefieldExitRoute`,
which does not.

The state-based-action sweep is the interesting caller, because ONE
pass (CR 704.3) collects permanents doomed by five different rules,
two of which destroy and three of which merely put into a graveyard.
They still leave as one simultaneous event, each by its own route:
`doomedPermanent{id, destruction}` and `routeAllLandedPerLegLocked`.

**5. "Can't be regenerated" is a rider carried on the same event, and
it does not spend the shield.** `DestroyOptions{CantBeRegenerated}` →
`zoneRoute` → `ReplacementEvent.CantBeRegenerated` → the built-in's
`AppliesTo` declines. Gating `AppliesTo` rather than consuming the
shield inside `Replace` is CR 701.19c: an ignored shield stays on the
permanent for a later destruction that does not say this. The rider is
VARIADIC on the destroy verbs (`DestroyPermanentForEffect(id, opts
...DestroyOptions)`) so that the ~120 existing "destroy this" call
sites, almost all of them tests, stay exactly as they were.

**6. What shipped on the cards.** Four conversions — Asceticism
(full), Wrap in Vigor, Welding Jar, Goblin Chirurgeon — and the rider
wired onto the eleven catalog cards that print it. Golgari Charm's
regenerate mode still waits on the modal-clause seam (#764), which is
the only reason it is not in that list. Totem armor (CR 702.111) and
CR 701.19b's static "if this would be destroyed, regenerate it"
remain unmodelled; no catalog card needs either yet. *(Update
2026-10-14, #3654: umbra armor, the renamed totem armor, is CR 702.89,
not 702.111, and has shipped as a catalog replacement on the Aura,
`effects.UmbraArmor`. It reads the same `ev.Destruction` flag and
ignores "can't be regenerated"; see engine-seams.md.)*

### 5q. Amendment, 2026-09-18: every graveyard arrival opens the window

*Amendment, 2026-09-18, branch
`fix/931-910-graveyard-route-and-sacrifice-batch`.
Closes [#931](https://github.com/krakenhavoc/cmd_and_ctrl/issues/931),
filed by the #762/#650 agent in PR #923 and named in
[ADR 0061 §7](0061-token-creation-and-discard-are-replaceable-events.md)
as the work that ADR deliberately did not do.*

§5g folded the discard into the exit primitive and ADR 0061 gave it its
own event kind. Two graveyard arrivals were left outside: a library
SEARCH with a graveyard destination (`executeSearchTakeLocked` —
Entomb, Buried Alive, Unmarked Grave, Vile Entomber, Goblin Engineer,
Final Parting) and SURVEIL's graveyard leg (`ResolveSurveil`). Both
moved the card with a raw `MoveCard` and emitted their own event, so
neither opened a `RepEventMove` — and a replacement effect only ever
runs for a mover that asks.

**1. What that cost.** "If a card would be put into a graveyard from
anywhere, exile it instead" is one sentence whose only content is the
word *anywhere*, so a card that prints it is not writable while any
arrival is outside the window. **Rest in Peace** and **Leyline of the
Void** were on [#383](https://github.com/krakenhavoc/cmd_and_ctrl/issues/383)'s
skip list for exactly that, and CR 903.9 was missing the same two
movers: a tutored or surveilled commander was never offered the command
zone, though a MILLED one had been since #529.

**2. One template per cause, and the two causes here are not the same
one.** The search take joins the shared batch body (`routeAllThenLocked`)
with a sixth template, `searchRoute(player, dest)` — a function rather
than a package var for `millRoute`'s two reasons: the destination
belongs to the card and the Actor is the SEARCHER, who is the library's
owner but not always the card's. It deliberately does not set `Mill`:
CR 701.17a defines a mill from the TOP of a library by count, and no
mill payoff may see an Entomb.

Surveil takes `millRoute` itself, because that is what the engine had
already decided surveil's graveyard leg IS: it has emitted `EventMill`
per binned card since S22, on the stated ground that a "whenever a card
is put into your graveyard from your library" payoff must not care which
keyword moved it. Routing it does not revisit that call; it keeps the
same event and adds the window underneath. (The rules are narrower —
surveil is not a mill — and the engine's `EventMill` is the broader
"put into a graveyard from a library" signal. That is a pre-existing
declared reading, not a new one.)

**3. The search take is the whole take, not the graveyard half.** The
hand destination rides along, because it is the same two lines of the
same function and leaving one of them on a raw `MoveCard` is how the
seventh mover reintroduces the defect for free (zone_route.go's opening
argument). The visible gain is CR 903.9 on a tutored commander going to
a HAND, which was missing for the same reason. A BATTLEFIELD destination
is an entry, not an exit, and `searchEnterBattlefieldLocked` still owns
it (§5o).

**4. Both can now PAUSE, so both finish from a continuation.** The
search's `EventSearchLibrary`, its shuffle and its `Then` run from the
batch's continuation — the shape §5o already gave the battlefield
branch — and `found` is the batch's CR 400.7 answer: the cards that
ARRIVED where the search aimed them. A card an "exile it instead"
replacement took and a commander that took CR 903.9's offer are not in
it, exactly as a fetched permanent whose entry was replaced away has not
been "found" since §5o.

Surveil's `EventSurveil` and its `scryResume` moved into the same
continuation. `EventSurveil.Amount` has always been documented as "how
many went to the GRAVEYARD", so it is now the landed count and says
0 under Rest in Peace, which is what the field claims.

**5. Surveil's one ordering subtlety.** A move can only be replaced out
of the zone the card is in, so the cards the player chose to bin are put
BACK on top of the library — above the ones they kept — and then routed
out of it. Once they have left, the kept cards are the top of the
library in the chosen order, which is what the printed instruction
means. The one visible consequence is a leg the window CANCELS
outright: that card stays on top of the library rather than under the
kept ones. The rules name no position for a move that never happened,
and the alternative (deciding a position for it) would be inventing one.

**6. The proof, and what it says about the rest.** Rest in Peace and
Leyline of the Void ship with it, built from one
`GraveyardBecomesExile{OpponentsOnly}` builder in
`cards/effects/graveyard_replacements.go` — the shape
`DiscardBecomes{…}.Build()` set in ADR 0061. They watch both exit kinds
(`EventZoneMove` and `EventDiscardCard`) for the reason the CR 903.9
built-in does, and the tests are one per MOVER rather than one per card:
search, surveil, mill, and a creature dying. Both carry the declared
deviation Liesa and Stone of Erech already carry — a commander whose
owner takes CR 903.9's offer goes to the command zone, because the
built-in rewrites the destination first and this replacement then no
longer applies. Weaker than printed, never stronger.

### 5r. Amendment, 2026-09-18: a sacrifice batch, and what "sacrificed this way" counts

*Amendment, 2026-09-18, branch
`fix/931-910-graveyard-route-and-sacrifice-batch`.
Closes [#910](https://github.com/krakenhavoc/cmd_and_ctrl/issues/910),
filed by the #893/#894 agent in PR #909.*

§5i gave destroy a batch with a continuation, §5k gave exile and
bounce one and folded all three onto a single body, §5l added the mill.
Sacrifice was the verb nobody had come back for: it had only the
per-card `sacrificePermanentLocked`, so Living Death's second pass
fired and forgot and God-Eternal Bontu counted its draws on the line
after the loop.

**1. It is a sibling of the battlefield exit, not a new path.**
`sacrificeRoute(source)` is built on §5p's `battlefieldExitRoute` — the
exit WITHOUT the `Destruction` flag — plus two declared differences,
and it takes the same mover (`routeBattlefieldExitInBatchThenLocked`)
because a sacrifice is a battlefield exit that is not a destruction:
CR 701.17a, "sacrificing a permanent doesn't destroy it, so
regeneration and other effects that replace destruction can't affect
it". Inheriting the undestructive route is what makes that true by
construction — §5p's regeneration built-in reads `Destruction`, and a
sacrifice never sets it.

- it ANNOUNCES. `EventSacrifice` is emitted by the leg, while the
  permanent is still on the battlefield and before the window opens
  over its move, because a "whenever you sacrifice" payoff reads
  characteristics (Ziatora's power, Witch's Oven's toughness) that the
  CR 400.7 forget wipes a moment later. That has been true since S21;
  what changed is that the announcement is now part of the LEG, so a
  batch and a single sacrifice cannot drift.
- "this way" is a different rule (below).

`sacrificePermanentLocked` is that same leg with no batch and no
continuation, so there is one sacrifice path in the engine and not two.

**2. Sacrifice is not replaceable; its MOVE is.** Nothing replaces the
sacrifice itself, which is why the announcement is unconditional. The
zone change it makes is an ordinary one: the CR 614 window opens over
it, a sacrificed commander gets the CR 903.9 prompt, and Rest in Peace
(§5q) can rewrite where the card goes. So a leg can PAUSE, which is the
whole reason the batch hands its answer to a continuation.

**3. "Sacrificed this way" is the permanent that LEFT.**
`sacrificedThisWayLocked` asks whether it is still on the battlefield,
and this is where sacrifice parts company with destroy:

| Where it ended up | Destroyed this way? | Sacrificed this way? |
| --- | --- | --- |
| a graveyard | yes | yes |
| the command zone (CR 903.9 took the offer) | yes (§5i's declared carry-over) | yes |
| exile, a hand, a library (a replacement rewrote it) | **no** | **yes** |
| gone entirely (a token, CR 111.8) | no | yes |
| still on the battlefield (cancelled, or the prompt abandoned — §5j) | no | no |

The two rules are why, and the difference is not an inconsistency.
CR 701.8a defines a DESTRUCTION by the graveyard — "move it from the
battlefield to its owner's graveyard" is what the word means, so a
permanent an "exile it instead" replacement took was never destroyed
however thoroughly it left, and the command zone is destroy's one
declared exception (§5i). CR 701.17a names the same destination, but
the keyword action is the CONTROLLER'S MOVE off the battlefield and
nothing replaces that: Korvold triggers on a sacrifice whose card Rest
in Peace exiled, and so the same sacrifice is in the list. Two rules,
two functions, one board read each; `routeLegLandedLocked` picks
between them.

**4. What the catalog reads back.** `SacrificeAllThenForEffect(source,
ids, then)` is the batch, `SacrificeThenForEffect` its single-card
wrapper (#870's shape, for "sacrifice a creature. If you do, …"), and
`SacrificeAllForEffect` the fire-and-forget twin whose count is the
legs that had left by the time it returned. Three cards converted:

- **Living Death** — pass 2 is one batch and pass 3 hangs off ITS
  continuation, so the reanimation waits for a sacrificed commander's
  CR 903.9 answer instead of running with the question open, and the
  creatures leave as one simultaneous exit.
- **God-Eternal Bontu** — "then draw that many cards" is the
  continuation's `len(sacrificed)`. It used to be a tally taken on the
  line after the loop, which drew a card for a commander that had only
  been ASKED about the command zone.
- **All Is Dust** (with Slaughter the Strong on the same helper) — the
  fire-and-forget batch, which cost it its caveat: a Blood Artist swept
  by the spell now sees every death including its own (CR 603.10),
  where the old loop showed it only the permanents that left after it.

**5. Nothing new is snapshotted.** The batch is `routeAllThenLocked`
with a different template, so the undo contract is the one §5k signed
and `sacrificed_this_way_test.go` pins it the same way: rewind into the
open CR 903.9 prompt, answer again, and the same permanents are
sacrificed and the same list reported.

### 5s. Amendment, 2026-09-18: a keyword action with a count is a replaceable event

*Amendment, 2026-09-18, branch
`feat/976-974-keyword-action-replacements-and-announce-drain`. Closes
[#976](https://github.com/krakenhavoc/cmd_and_ctrl/issues/976). Follows
[ADR 0061](0061-token-creation-and-discard-are-replaceable-events.md)
decision 1, which is the shape this reuses.*

A keyword action is a verb the rules define once and cards print by
name. Three of them carry a COUNT — proliferate (CR 701.34), scry
(CR 701.22), surveil (CR 701.25) — and printed cards replace that
count: Tekuthal, Inquiry Dominus's "if you would proliferate,
proliferate twice instead", the Crystal Ball family's "if you would
scry, scry that many plus one instead". None of them had a seam.
`ProliferateForEffect` applied its choice directly and
`lookAtTopForEffect` queued its prompt directly, so nothing in the
CR 614 pipeline saw either, and Tekuthal shipped with the clause as a
declared caveat (#943).

**1. One event kind, opened once per INSTRUCTION.**
`RepEventKeywordAction` carries

```go
RepEventKeywordAction:
    KeywordAction      KeywordAction  // proliferate | scry | surveil
    KeywordActionCount int            // the one field a replacement rewrites
    Actor              uuid.UUID      // the player taking the action
    Source             uuid.UUID      // the card whose effect asked
```

opened at the one entry point of each action —
`ProliferateForEffect` (`keyword_action.go`) and
`keywordLookAtTopForEffect` (`effect_api.go`, in front of the
prompt-queueing body scry, surveil and look-at-top share) — and the
action is taken only once the window settles. That is ADR 0061
decision 1 applied to a verb instead of to a creation: "proliferate"
is one keyword action however many permanents its choice names, so a
doubler modifies the instruction, not the counters.

ONE kind with an `Action` discriminator rather than one kind per verb.
Everything downstream of the count is the same code for all three —
the gather, the CR 616.1 apply-loop, #792's identical-window skip, the
resume — so a fourth counted keyword action (investigate, explore) is
a constant and an arm of one switch rather than a new event. The
card-side helper narrows on the action, so a scry replacement is never
woken by a proliferate.

**2. What the count means is per action, and it is the rules' own
distinction.** For proliferate the count is the number of TIMES the
whole action is taken (base 1): CR 701.34 makes the choice part of the
action, so "proliferate twice" is the action twice, not two counters.
For scry and surveil it is the number of CARDS (base N), which is what
"scry that many plus one" adds to. Collapsing the two into "a count of
things" would have made "proliferate twice" place two counters on one
permanent, which is not what the card says.

**3. `EventKeywordAction` is a watch sentinel, not a logged event.**
`ReplacementEffect.Watches` keys on `EventKind`, and the family has no
single post-event twin: `EventScry` and `EventSurveil` fire AFTER the
player has put the cards back (with the count this window settled on),
and there is no proliferate event at all. So the watch key is one
engine-internal sentinel, exactly as `EventStepTransition` has been
since S17, and the ACTION lives on the event where a predicate can
read it.

**4. Identity and order are inherited, not declared.** Two Tekuthals
are two objects contributing one declared effect, so #792's
identical-window skip applies and nobody is asked to order ×2 against
×2 — four proliferates. A doubler beside a "plus one" is two different
declared effects and the affected player really is asked, because
CR 616.1's orderings differ (×2 then +1 is 3 proliferates from a base
of 1; +1 then ×2 is 4). The affected player of a keyword action is the
player TAKING it, so `affectedPlayerForEvent` returns `Actor` rather
than falling through to the first gathered effect's controller.

**5. Both entry points can pause, and the tail carries what they
owe.** `keywordActionTail` is the keyword-action sibling of
`zoneRoute`, `damageTail`, `lifeTail` and `tokenTail`: the
proliferate's chosen lists, and the scry's prompt kind and its "then"
continuation. A paused proliferate has placed NO counters and a paused
scry has queued NO prompt when the entry point returns — the resume
does both, through the same `applyResolvedKeywordActionLocked` the
unpaused path runs, so the two cannot drift apart.
`ScryThenForEffect`'s returned count is 0 on a pause, which is the
contract `CreateTokensForEffect`'s empty ID slice already carries and
no production caller reads. `cloneReplacementResume` gives an undo
snapshot its own copy of the tail and its own slices, for the reason
the token tail gets one: the continuation is cleared through the
pointer.

A CANCELLED keyword action — a CR 614.10 null replacement, or a count
replaced down to zero — still runs the continuation. "Scry 2, then
draw a card" draws whether or not the scry happened, and a caller
sequenced behind the action has to be told either way (#808's call for
the life tail, #853's for the route, #762's for the tokens).

**6. What is deliberately not here.**

- **Look at the top N cards** is not a keyword action — Ponder and
  Sensei's Divining Top print the sentence in full — so
  `LookAtTopThenForEffect` opens no window. Routing it through one
  would invent an "if you would look at the top" the rules do not
  have.
- **A scry of zero or less opens no window either.** You would not
  scry, so there is nothing to replace; the continuation still runs.
- **The counted actions only.** Sacrifice, tap, exile and the rest are
  already ordinary mutations with events of their own; a count is what
  a replacement of this family rewrites.
- **Each proliferate of a doubled one is not re-chosen.** The choice
  is made before the window opens and applied each time. Under the
  catalog's deterministic beneficial pick (`cards/effects/proliferate.go`)
  a second pick over the board the first one left returns the same two
  lists, because proliferate only ever adds a counter of a kind
  already there; a real picker, when one lands, is where this becomes
  a choice per iteration.
- **A repeat cap.** `maxKeywordActionRepeats` is 64. The apply-loop is
  bounded at 32 iterations and a doubler is multiplicative, so a buggy
  card could ask for 2^32 proliferates; over the cap the action is
  taken 64 times and the overflow is logged, which is
  `ErrReplacementIterationExceeded`'s posture.

**7. What shipped on the cards.** One conversion: Tekuthal, Inquiry
Dominus goes from `CompletenessCaveats` to `CompletenessFull`, its one
caveat replaced by `ProliferateTwice(...)` in its `Replacements`
slice. No catalog card prints the scry or surveil side yet;
`ScryPlusOne` and `SurveilPlusOne` exist beside the generic
`KeywordActionBecomes` so the first one that does is a line, and they
are exercised through probe entries registered in the test file.

### 5t. Amendment, 2026-09-19: an "if it was" clause is gated on the exile, and a spell that moves itself is not routed

*Amendment, 2026-09-19, branch
`fix/911-489-cancelled-exile-payouts-and-self-exile`. Closes
[#911](https://github.com/krakenhavoc/cmd_and_ctrl/issues/911) and
[#489](https://github.com/krakenhavoc/cmd_and_ctrl/issues/489). §5m
item 5 deferred the first of these as "a rules question rather than a
plumbing one"; this is the answer. The second is here because the
reason it changed shape is §5f's exit primitive.*

## 1. "If it was a creature card" needs a card that was exiled

§5m converted the exile's callers and listed three it deliberately did
not: Cling to Dust, Scavenging Ooze and Deluge of the Dead, all of
which print "Exile target card from a graveyard. If it was a creature
card, …". The reasoning there was that the condition reads the card's
TYPE, which is known before the move, so nothing about it needs the
answer. That is half true and the half it misses is the subject.

The type is indeed read before the move — it has to be, because after
the move the card is in exile with none of its battlefield-era layers,
so "it WAS a creature card" is a question about the past (CR 608.2h).
But "it" is a reference to the card the FIRST SENTENCE MOVED. When no
card moved there is no "it", and the clause has nothing to be about.
CR 614.10 is what makes that concrete: an event replaced with nothing
never happened, so a Scavenging Ooze whose meal a graveyard static kept
in place ate nothing, and a clause that begins "if it was" cannot be
asking about a card that is still in its owner's graveyard.

**Decision: the clause runs only when the card ARRIVED in exile**, which
is §5k's CR 400.7 reading and the one every other "this way" clause in
the engine already uses. Three outcomes pay out nothing:

- the CR 614 window CANCELLED the exile ("cards in graveyards can't be
  exiled");
- a replacement REDIRECTED it — the card left the graveyard, but not for
  exile;
- a commander card took CR 903.9's offer. It left, and it did not reach
  exile, so it is not "it" either — the same answer §5k gives "for each
  card exiled this way" and §5m gives `Flicker`.

**Cling to Dust's `Otherwise` goes with it.** "Exile target card from a
graveyard. If it was a creature card, you gain 3 life. Otherwise, you
draw a card" is ONE conditional with two branches, both about the same
"it". A cancelled exile therefore draws no card either. Writing it the
other way — no life, but still a draw — would make "otherwise" mean
"or if nothing happened", which is not what the word does.

**The line this does NOT cross** is the one §5m drew in the same list
and it stays where it is: exile-then-an-unconditional-clause. Swords to
Plowshares' "its controller gains life equal to its power", Solitude's
copy of it, Path to Exile's search, Anguished Unmaking's life loss. The
second sentence there is about a PLAYER, makes no claim about the card
and is not introduced by a condition, so it happens either way. The
distinction is grammatical and it is checkable: a clause GATED on a
pre-exile fact is about the card; a clause that merely USES one as a
value is not.

**One body, and a lint to keep it the only one.** The three cards share
`effects.ExileThenIfItWas{Target, Was, Then, Otherwise}` with
`WasCreatureCard` as the printed predicate (`cards/effects/primitives.go`).
It holds both halves — the `Was` question answered before anything
moves, the clause hung off `ExileTarget.Then` and gated on `exiled` —
so a fourth card with the same text gets the rule rather than
re-deriving it. `cards/effects/exile_payout_guard_test.go` is the lint,
the #911 half of what `life_continuation_guard_test.go` is for §5b and
§5c: a source scan that fails on a CONDITION, after a fire-and-forget
exile, reading a local the function assigned before it. It carries its
own self-test so it cannot rot into a pass-everything, and one
allowlist entry, Solitude's `if power <= 0` — a guard against gaining
zero life, not a gate on the exile.

**Not converted, and why.** The other exits have the same shape
available and no known caller in the wrong: the lint is deliberately
scoped to exile, because widening it to destroy, bounce, tuck, mill and
sacrifice flags six more sites that each need their own rules answer
(#993). Nothing new is snapshotted: `ExileThenIfItWas` rides
`ExileCardThenForEffect` → `zoneRoute.then` and §5k's undo contract,
pinned on a card by
`cards/effects/exile_payout_cards_test.go`'s replay.

## 2. A spell that moves itself as it resolves has nothing left to route

A spell's own text can move the spell out of the stack: "exile Ascend
from Avernus", Genesis Ultimatum's "exile Genesis Ultimatum", and by
the same shape any "shuffle this into your library" rider. The
instruction is the card's, so it runs inside the catalog's `OnResolve`,
which is BEFORE the resolution frame decides where the spell goes next.
All three of that frame's post-effect exits assume the spell is still
on the stack: the battlefield entry for a permanent, CR 707.10's
cease-to-exist for a copy, and CR 608.2n's "as the final part of an
instant or sorcery spell's resolution, the spell is put into its
owner's graveyard".

#489 was filed against the ERROR that produced: `MoveCard(g.Stack, …)`
returned `ErrCardNotFound` and `PassPriority` handed it to the caller
with the post-resolution state checks and the priority reset skipped.
§5f then put the stack exit on the shared exit primitive, which finds a
card's zone BY SCAN rather than assuming the stack — and that changed
the defect rather than fixing it. The frame found the spell in exile,
saw a destination that was not exile, and moved the spell OUT of the
exile its own effect had just put it in and into the graveyard. No
error anywhere. **A move primitive that tolerates any source zone makes
"is this object still where I left it" a question the caller has to ask
out loud**, and that is the general lesson worth recording beside §5f.

**Decision: one check, in the resolution frame** —
`spellMovedItselfLocked` (`game/mutations.go`), immediately after the
card's own body and its chosen modes have run, before the three exits
branch. CR 608.2n is the rule that licenses it: the thing put into a
graveyard is the spell ON THE STACK, and there is none.

It sits in the frame rather than in `routeStackCardToGraveyardLocked`
for two reasons. All three exits share the assumption, and the
permanent one does not go through that function — it would reproduce
the original error verbatim. And the two exits ABOVE the check, the
CR 608.2b fizzle and the no-`StackMeta` fallback, run before any card
code and cannot be in this state, so that function keeps one
responsibility and one destination decision.

**A resolution that FAILS still owes the table its bookkeeping.** The
second half of the report, and it is not about self-moves: the
state-based actions and the CR 117.3b priority reset belong to the
PASS, not to the resolution, so `passPriorityLocked` runs both whatever
`resolveTopOfStackLocked` returned. The error is reported as an
`EventEffectError` — the posture `fireEffectResolverLocked` and
`applyFirstGatheredLocked` already take for a resolution-time failure —
rather than returned as a failed pass, because the pass succeeded: the
item left the stack, its effect ran and the game moved on.

**Deliberately not covered: a self-move that PAUSED.** The card is
still on the stack while a CR 614 prompt about its own move is open, so
the check says no and the frame routes it to the graveyard, which
prunes the stale prompt (#605). Skipping the route instead would leave
the spell on the stack with nobody left to finish it, which is a wedge
and worse than the misordering. It is also out of reach in practice: an
instant or sorcery is never a commander, so the only pause available to
one is a CR 616 ordering prompt between two replacements that both
apply to its own exit.

**What this unblocks.** Ascend from Avernus (batch 24) and Genesis
Ultimatum, which `docs/engine-seams.md` listed as waiting on "a spell
that exiles itself as it resolves". No catalog card moves itself on
resolution today, so the regression test
(`game/resolution_self_move_test.go`) drives a stub catalog card
through the real priority loop.

### 5u. Amendment, 2026-09-19: the mill amount is a quantity, and a kind cannot be forgotten

*Amendment, 2026-09-19, branch
`fix/982-569-replacement-affected-player-and-mill-amount`. Closes
[#569](https://github.com/krakenhavoc/cmd_and_ctrl/issues/569) and
[#982](https://github.com/krakenhavoc/cmd_and_ctrl/issues/982). §5s's
shape applied to a third verb, and the gate that stops the fourth from
going in half-wired. §5t is [#995](https://github.com/krakenhavoc/cmd_and_ctrl/pull/995)'s.*

**1. What was missing about the mill, precisely.** Not the per-card
window. "`MillToZoneForEffect` skips the CR 614 pipeline" circulated on
three status comments on #74 and one PR body, and it was never true:
since #529 every milled card goes through `routeCardToZoneLocked`,
which builds a `RepEventMove` and runs `applyReplacementsLocked`, so
Leyline of the Void and Stone of Erech see each card and a milled
commander is offered the command zone (CR 903.9, #539). §5l went
further and chose the batch up front so one card's prompt does not
shorten the rest of the run.

What was missing is narrower. "If an opponent would mill one or more
cards, they mill twice that many cards instead" is not a per-card zone
move at all: it replaces the NUMBER, once, before anything leaves the
library. So `RepEventMill` is the third member of the count-carrying
family, built on exactly the shape ADR 0061 decision 1 gave the
creation and §5s gave the keyword action:

```go
RepEventMill:
    MillPlayer uuid.UUID  // whose library is read — the affected player
    MillCount  int        // the one field a replacement rewrites
```

opened once per INSTRUCTION at `millThroughReplacementsLocked`
(`mill.go`), the one body both `MillToZoneForEffect` and
`MillToZoneThenForEffect` now go through, with the plan and the route
run only once the window settles. A mill therefore opens two kinds of
window in sequence: one for the amount, then the per-card `RepEventMove`
the exit primitive has always opened.

**2. The window opens only for a mill, which is narrower than the
helper.** Two gates, and both are the rules' own:

| Instruction | Window? |
| --- | --- |
| mill N into a graveyard | yes |
| "exile the top N cards of your library" (the same helper, `dest` exile) | no — CR 701.17a defines the keyword action by where the cards go, and `millRoute` has honoured that distinction since #893 |
| an unbounded `until` run (Helm of Obedience, `n <= 0` with a predicate) | no — it names no number to double |
| a count of zero or less | no — "one or more cards" is the printed condition |

Same posture §5s takes for a scry of zero: you would not scry, so there
is nothing to replace, and the continuation still runs.

**3. The count is the INSTRUCTION's, not the library's.** CR 701.17b
makes a player told to mill more cards than they have mill as many as
possible, and that clamp stays where it was, in `millPlanLocked`, AFTER
the window. So Bruvac doubling a twenty-card mill against a twelve-card
library mills twelve and doubles twenty — which is not a distinction
without a difference the moment a "plus four" shares the window and the
orderings have to compose over the same number.

**4. Both forms can pause, earlier than either could before.** Two
amount replacements in one window is a CR 616.1 ordering prompt, and it
lands before a single card has been chosen. `millTail` is the mill's
sibling of `zoneRoute`, `tokenTail`, `damageTail` and
`keywordActionTail`: the destination, the `until` predicate and the
caller's continuation, carried on the event so the resume plans and
routes through the same `applyResolvedMillLocked` the inline path runs.
`MillToZoneForEffect`'s slice is empty on such a pause — the contract
`CreateTokensForEffect`'s empty ID slice already carries — and
**Combustible Gearhulk**, the one catalog card that read that slice,
moves to the continuation form, because "the total mana value of those
cards" would otherwise be zero.

A cancelled mill (CR 614.10), one replaced down to zero, and one whose
prompt is taken away (§5j) all run the continuation with an empty list:
#808's call for the life tail, #853's for the route, #762's for the
tokens, #976's for the keyword action.

**5. What is deliberately not here.** A surveil's graveyard leg is not
a mill. `ResolveSurveil` routes those cards with `millRoute` so the
per-card graveyard window and the mill PAYOFFS see them — a "whenever a
card is put into your graveyard from your library" trigger must not
care how it got there — but CR 701.14a is its own keyword action and no
mill instruction was given, so Bruvac does not double it. The same
reading keeps Tasha's Hideous Laughter out, and its card file has said
so since it shipped.

The event carries no `Source`. Nothing printed reads "if a source you
control would mill", the mill helpers take no source parameter, and
inventing one to fill a field would be a signature change with no
reader.

**6. #982: the affected player, and the five switches.** CR 616.1 gives
the ordering choice to the affected player, never to whoever controls
the replacements. `affectedPlayerForEvent` names that player per kind
and falls through, when it has no case, to the FIRST GATHERED EFFECT's
controller — the effect whose source happens to sit earliest in
battlefield order. Two of the kinds ADR 0061 added had no case:
`RepEventDiscard` (the answer is `ev.DiscardPlayer`, CR 701.8a) and
`RepEventCreateTokens` (`ev.TokenController`, "create one or more
tokens under your control").

It was invisible because every catalog replacement of those two kinds
is controller-scoped, which makes the fallback accidentally right.
Bruvac is where it stops being invisible: the replacement is its
controller's and the affected player is the OPPONENT, so Bruvac beside
The Water Crystal is the first printed board where the fallback names
the wrong player.

The structural half is the point, and it is the reason this is one
amendment rather than two. A kind has obligations at five switches and
no compiler to enforce any of them:

| Switch | What a missing arm costs |
| --- | --- |
| `eventKindMatches` | no `EventKind` maps to the kind, so `Watches` never matches and no replacement of it can fire |
| `affectedPlayerForEvent` | the CR 616.1 prompt goes to the wrong player |
| `applyResolvedReplacementEventLocked` | a paused event of that kind resumes into nothing |
| `finishSettledReplacementLocked` | a cancelled one never tells its caller |
| `abandonZoneRouteLocked` | one whose prompt is taken away never tells its caller |

Every one of those failures is silent until the first card whose scope
or continuation differs from the default. `TestEveryReplacementEventKindIsSwitchedOn`
(`game/replacement_kind_gate_test.go`) reads the kinds and the switches
straight out of the source and fails until a new kind has an arm in
each — the mechanism `TestEveryChoiceKindIsClassifiedAndEnumerated`
(`internal/legal`) has used for `PendingChoiceKind` since #794.

It found a second gap on its first run: `abandonZoneRouteLocked` had no
arm for `RepEventKeywordAction`, so a scry whose ordering prompt was
dropped or pruned lost its "then draw a card" with the frame. §5s gave
a CANCELLED keyword action its terminal outcome and never gave one to
an ABANDONED one.

Two of the five arrived as if-chains and are now switches, with no
change to what they do — every condition on either chain was exclusive
on `Kind` — so that "nothing is owed for this kind" is a written arm
rather than the end of a chain. A switch that is deliberately PARTIAL
(`gatherSelfReplacementsLocked`'s `ev.Kind != RepEventMove` guard, a
card's `AppliesTo`) is not on the list and the test never looks at it.

**7. What shipped on the cards.** Two new entries, both `full`:
**Bruvac the Grandiloquent** (`OpponentsMillTwice`) and **The Water
Crystal** (`OpponentsMillPlus(4)`, plus a blue-spell cost reduction on
the new `ColoredSpell` predicate and a tap ability that mills each
opponent for the controller's hand size). Two, deliberately: the kind
is not shaped around one card, and ×2 against +4 is the pair CR 616.1's
ordering question is actually about — Bruvac first is 10 cards from a
base of 3, the Crystal first is 14. One conversion: Combustible
Gearhulk to the continuation form. `MillBecomes{Count, Scope, Label}`
carries the family, with `MillsByController` and `MillsByAnyone` beside
`MillsByOpponents` so the first printing of either is a line.

### 5v. Amendment, 2026-09-19: the payout lint is about EXITS, and an ordering fix is not a gate

*Amendment, 2026-09-19, branch
`chore/993-1005-exit-lint-and-carried-enforcement`. Closes
[#993](https://github.com/krakenhavoc/cmd_and_ctrl/issues/993). §5t
scoped the payout lint to exile "because widening it to destroy, bounce,
tuck, mill and sacrifice flags six more sites that each need their own
rules answer". This is those answers, and the widening.*

**1. One lint, every pausable exit.** `exile_payout_guard_test.go` is
`exit_payout_guard_test.go`, and its two tables carry a VERB rather than
a bool: exile, destroy, sacrifice, bounce, tuck, mill, a discard (§5g)
and a graveyard arrival (§5q). The shape it flags is unchanged — a
CONDITION, after a fire-and-forget exit, reading a local the function
assigned before it — and the verb is what lets a finding name its own
fix, which is the only way a lint in a tree this size stops costing the
next author an afternoon.

The lint asks a COARSE question on purpose: "is this clause gated on
something read before the move?" The fine question is the one below, and
it is why the lint has an allowlist rather than a cleverer AST walk.

**2. The line §5t drew, restated so it decides cases.** §5t said a
clause GATED on a pre-exile fact is about the card and a clause that
merely USES one as a value is not. That is the right answer for the
family §5t was about and it is not the test. The test is **what the
clause is ABOUT**:

- **About the object that moved** — "if it WAS a creature card", "for
  each card exiled this way", "if you do". A move that did not happen
  leaves the clause with no referent (CR 614.10: an event replaced with
  nothing never happened), so the clause does not run. §5t's three
  cards, and Ruthless Technomancer below.
- **About a player, or about the spell's TARGET** — "its controller
  gains life equal to its power", "you lose life equal to its mana
  value", "if you controlled that permanent, draw a card", "then that
  permanent's controller may sacrifice a land". Every one of these is
  true or false before anything moves and no replacement can rewrite it:
  a commander of yours that took CR 903.9's offer was still yours. The
  clause runs whichever way the question is answered — and it still has
  to WAIT for the answer, because the order is observable.

So the six sites split three ways — seven, in fact: widened, the scan
also finds Chain of Vapor, which #993 did not list and which is
Boomerang Basics with a different second sentence. Only one of the seven
changed an outcome.

**3. The one that was wrong: Ruthless Technomancer.** "You may sacrifice
another creature you control. **If you do**, create a number of Treasure
tokens equal to that creature's power." The card read the live board on
the line after the sacrifice — "is it still on the battlefield?" — which
is `sacrificedThisWayLocked`'s rule written out by hand, and correct for
every outcome but the one that matters: a sacrificed COMMANDER is still
on the battlefield while its owner answers CR 903.9, so the read said
"not sacrificed" and the Treasures never came for a sacrifice that
landed a beat later. It is `SacrificePermanent.Then` now. Both answers
pay — CR 701.17a's keyword action is the controller's move OFF the
battlefield, and a replacement rewrites only where the permanent goes —
and a sacrifice the window cancelled outright pays nothing.

**4. The ones that were only out of order.** Boomerang Basics' draw and
Chain of Vapor's chain, on the reading in item 2, and Hermit Druid's
hand-off. All three move into the continuation with the answer
deliberately IGNORED, which is §5m item 2's shape (Path to Exile's
search) and its whole risk: only the order changes.

- Boomerang Basics — "Return target nonland permanent to its owner's
  hand. If you controlled that permanent, draw a card." The condition is
  about the player, and the draw was landing while the bounced
  commander's owner was still being asked about the command zone.
- Chain of Vapor — "Then that permanent's controller may sacrifice a
  land of their choice." Two prompts at once, in the wrong order, at a
  table where the second is a reasonable thing to answer first.
- Hermit Druid — "Put that card into your hand and all other cards
  revealed this way into your graveyard" is one instruction about a
  settled run, and the land was reaching hand with cards above it still
  in the library.

**5. The one that was spinning: Consuming Aberration.** "Each opponent
reveals cards from the top of their library until they reveal a land
card." The loop read the top of the library, milled one card, and asked
whether the card it had READ was a land. A paused leg leaves the card
exactly where it was (`millPlanLocked`), so the next pass read the same
card and milled it again — round and round to the 1000-iteration fuse.
It is `MillToZone`'s own `Until` run now, chosen up front against the
pre-move copies, which is the same reason §5l gave for choosing a mill's
batch before the first card moves.

**6. Two allowlist entries, both the ungated family.** Solitude's
`if power <= 0` (§5t's) and Dark Confidant's `if life == 0`. Neither is
a gate on the move: both are guards against asking the engine for a
change of nothing, in front of a clause about a PLAYER that §5m item 5
declared ungated. They stay as they are, with the reason on the entry.

**7. What the engine grew, and what it did not.**
`BounceToHandThenForEffect` is the fourth single-card WRAPPER over the
batch, beside `ExileCardThenForEffect` (#870), `SacrificeThenForEffect`
(#910) and `TuckToLibraryThenForEffect` (#783) — six lines, no second
path, because a second path with its own notion of what landed is how
exile and destroy drifted apart (#815, #866). `BounceToHand.Then` and
`SacrificePermanent.Then` are the catalog side, shaped exactly like
`ExileTarget.Then`. `SacrificeChoice.Then` now means what its doc always
said, "once the permanent has gone".

**Deliberately NOT in the lint's tables:**
`g.PlayerSacrificesForEffect` and `g.EachPlayerSacrificesForEffect`.
They queue a QUESTION and return how many seats were asked; nothing has
left the battlefield when they return, and the prompt carries no
continuation for a card to hang a clause on. Rise of the Witch-king's
"if you sacrificed a creature this way" therefore pays out before the
answer, which the card declares as a caveat and
[#1019](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1019) tracks.
A lint whose message names a fix that does not exist is worse than no
lint.

**8. Nothing new is snapshotted.** Every migrated site rides an existing
`zoneRoute.then` and the `replacementResume` frame from §5g, with §5k's
undo contract. `cards/effects/exit_payout_cards_test.go` pins all five
cards on a real board, and each fix was backed out and its test confirmed
to fail without it.

### 5w. Amendment, 2026-09-19: the settled entry counters drain in a canonical order

*Amendment, 2026-09-19, branch
`fix/1009-1010-turn-boundary-and-entry-counter-order`. Closes
[#1010](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1010).*

`ReplacementEvent.EntersWithCounters` is a `map[string]int`, and the
map that the CR 614 entry window leaves behind was drained with a bare
`range` at four sites — `entry_choice.go`, `battlefield_put.go` and
`mutations.go` twice. Go randomises map iteration. Each kind is placed
through `AddCounterForEffect`, which opens **its own `RepEventCounter`
window**, so with two counter KINDS on one entry the drain order
decided:

- which window opened first, and therefore the order a CR 616 ordering
  prompt inside them was asked in;
- the order the `EventCounterPlaced` events landed in the log.

Both differed on every run and on every replay of the same game. The
engine is otherwise deterministic from its event log — `Clone`,
`RestoreFrom`, the persisted snapshot, the bot harness and the replay
tooling all rest on that — and this was the one place an entry could
come out differently for no reason a player could point at.

**The decision.** One drain, `(*Game).applyEntryCountersLocked`
(`server/internal/game/entry_counters.go`), called from all four sites;
nothing else ranges the map, and the field's doc comment says so, so a
fifth entry site cannot spell it differently. The order is **the
counter name, ascending** — the canonical order `sortedCounterKinds`
already gives proliferate (`proliferate.go`), for the same stated
reason: an event log that reorders between runs makes replay diffs
unreadable.

**Why it is not a CR 616 question.** CR 616.1 gives the affected player
the choice of order when two or more replacement **effects** would
apply to one event. Two kinds on one entry are not two effects. They
are one settled event with two components — the CR 616 window that
produced the map has already closed — and no kind's window can change
what another kind's window does, so the board is identical whichever
goes first. The only thing a choice would decide is which of two log
lines comes first, and §5a's principle applies: CR 616.1 does not
require asking a question whose answers are indistinguishable.

**Seeding order was the alternative, and was rejected.** #1010 offered
"an ordered slice of `{name, n}` pairs that records seeding order,
which is the more honest shape". It is honest about one thing and wrong
about another: a permanent can be seeded from the card's printed clause
(`applyCastEntryCountersLocked`, CR 614.1c) and from an alternative
cost's clause (`applyAltCostEntryCountersLocked`, CR 702.138c) one line
apart, and a replacement in the window can add a third key later. The
canonical order gives the same log whichever path ran first, which is
what a replay needs; the seeding order gives a different one, and no
rule prefers either. It would also change the field's type across the
catalog for a distinction nothing observes.

**Not covered, deliberately.** A negative or zero cell is drained
exactly as the bare ranges drained it (`AddCounterForEffect` no-ops on
zero), which is why the helper sorts the keys itself rather than
calling `sortedCounterKinds` — that one drops non-positive cells.

**Latent, and pinned anyway.** No catalogued card declares two kinds on
one entry today, which is why this was a latent ordering bug rather
than a live one. `game/entry_counter_order_test.go` runs the same
two-kind entry 60 times and asserts one order, asserts the order does
not depend on which clause seeded first, and pins Doubling Season
doubling both kinds through their separate windows.

### 5x. Amendment, 2026-09-19: a prompted sacrifice is a RUN, and its continuation waits for every seat

*Amendment, 2026-09-19, branch
`feat/1019-1013-player-sacrifice-continuation-and-bot-cost-choice`.
Closes [#1019](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1019).
§5v's item 8 named one hole and left it open: the two PROMPT-driven
sacrifices are out of the lint's tables "because a lint whose message
names a fix that does not exist is worse than no lint". This is the
fix, and the tables now carry them.*

**1. What was wrong.** `g.PlayerSacrificesForEffect` and
`g.EachPlayerSacrificesForEffect` do not sacrifice anything. They queue
a `PendingChoiceSacrifice` per seat and return **how many seats were
asked**; the permanent leaves the battlefield when a player answers,
which is one or more actions later. Every clause a card wrote on the
next line was therefore the §5t shape arriving through a prompt — Rise
of the Witch-king's "if you sacrificed a creature this way" was really
"was the controller handed a prompt", and the permanent came back from
the graveyard before anybody had chosen a creature.

It is a worse hole than a fire-and-forget exit's, because a count of
QUESTIONS is not even an incomplete outcome. A seat that is asked and
then has its prompt withdrawn — its only creature died to somebody
else's answer — sacrificed nothing, and the count says it did.

**2. The form: a RUN.** One run is **one printed instruction**, however
many prompts it takes to ask it: "each player sacrifices a creature of
their choice" over four seats, "sacrifice two lands" over one seat
twice. Its continuation runs ONCE, after the LAST of those prompts has
settled, and is handed `game.PromptedSacrifices` — one entry per seat
that was ASKED, in ask order, carrying the permanents that really left
the battlefield.

Four entry points, one body (`server/internal/game/sacrifice_run.go`):

| entry point | the instruction |
| --- | --- |
| `EachPlayerSacrificesThenForEffect` | the APNAP fan-out, Rise of the Witch-king |
| `PlayersSacrificeThenForEffect` | a named set of seats, Priest of Forgotten Gods' two targets |
| `PlayerSacrificesThenForEffect` | one seat asked `count` times, Lich-Knights' Conquest |
| `PlayerSacrificesNForEffect` | the same ask with nothing waiting on it |

`EachPlayerSacrifices.Then` is the catalog side, shaped exactly like
`SacrificePermanent.Then` (§5v item 7).

**3. It waits for the MOVE, not for the answer.** `ResolveSacrificeChoice`
routes the picked permanent through `SacrificeThenForEffect` rather than
the fire-and-forget `sacrificePermanentLocked`, so the leg rides
`sacrificeRoute` (#910, #964) like every other sacrifice. A sacrificed
commander is still ON the battlefield while its owner answers CR 903.9,
and the run waits for that too. What lands in the run is
`sacrificedThisWayLocked`'s answer, so a commander that takes the
command zone counts — CR 701.17a's keyword action is the controller's
move off the battlefield, and a replacement rewrites only where the card
goes — and a leg the CR 614 window cancelled does not.

**4. A withdrawn prompt settles its leg.** This is #1016's `dropDefault`
at a second kind, and the reason `PendingChoiceSacrifice` grows an
`onDrop` in the departure table: the question ends, the rest of the card
does not. Both withdrawal paths reach it —
`pruneSacrificeChoicesLocked` when a seat's board empties under an open
prompt, and the departure sweep when a seat leaves — through the one
action, `runChoiceDropActionLocked`. The departure sweep's gate is
unchanged (`choiceObjectSurvivesLocked`), so a run whose own source left
the game with its controller is abandoned rather than paid out, which is
right: the payout belonged to the seat that has gone.

**5. The run state is on the GAME, not in a frame on the prompt.** The
prompts of one run are answered in any order, so the run is SHARED by
all of them and MUTATED as each settles. A server-only frame shared by
pointer is copied per prompt by `cloneLocked`, which would hand an undo
snapshot as many half-finished runs as the run had prompts; keyed by a
plain uuid on the choice, the link survives a value copy for free and
`cloneSacrificeRuns` deep-copies each run once. The counter and the
landed lists then rewind together with the queue, and an undone answer
replays to the same place. It is `Game.replacementsAppliedThisEvent`'s
shape, for #808's reason. Both fields are `dropped` in the snapshot plan
with the run counted in `ContinuationCensus.ChoiceResumeFrames`.

**6. Six catalog callers, three kinds of debt.** `git grep` finds
fourteen files calling the two entry points; ten have nothing hanging
off the answer and are untouched.

- **The ANSWER.** Rise of the Witch-king, above. The only changed
  outcome, and the one the lint surfaced.
- **The COUNT.** Lich-Knights' Conquest's "return that many" was how
  many prompts went up, so a prompt withdrawn because its Treasure had
  already gone still bought a creature card. It is
  `sacrificed.Count()` now.
- **The ORDER.** Planar Engineering (the search was queued alongside the
  prompts, so with a small library the basics entered before the
  sacrifice and were offered as the land to sacrifice), Cornered by
  Black Mages, Will of the Abzan and Priest of Forgotten Gods. Each is
  §5v item 2's second bullet: a clause about a PLAYER, true whichever
  way the prompt is answered, moved into the continuation with the
  answer deliberately ignored, for the ordering alone.

Deliberately NOT migrated: Archon of Cruelty
(`batch09_helpers.go:128`). Its printed order is sacrifice, discard,
lose life, and the discard prompt has no continuation of its own — the
`discardVerb` row of the lint says so — so the sequence cannot be made
right by this change alone, and moving half of it would trade one wrong
order for another. Filed as
[#1027](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1027).

**7. The lint's tables, and a second scan.** Both entry points are in
`exitStartsTheClock` with `sacrificePromptVerb`, and
`EachPlayerSacrifices` is in `exitPrimitives`. The existing scan is not
enough on its own: it keys on a gate reading a local assigned BEFORE the
exit, and Rise of the Witch-king had no such local — it read the call's
own return value. So `questionCountGatesIn` is a second, narrow scan for
exactly that, in both spellings (`if g.PlayerSacrificesForEffect(…) ==
0` and `asked := …; if asked == 0`), and it is scoped to the verbs whose
return is a count of QUESTIONS rather than of permanents. The other
verbs' counts are outcomes — incomplete ones, which is what the rest of
§5t is about — and reading them is a different judgement.

The stop rule a fire-and-forget caller needed the count for — "ask N
times, stop when the seat has nothing" — is `PlayerSacrificesNForEffect`
now, so no legitimate caller reads it and the new scan needs no
allowlist entry. Archfiend of Depravity, Phyrexian Obliterator and Lotus
Field lost their hand-written loops to it.

**8. Still open, with the seam named.** Springbloom Druid
(`springbloom_druid.go`) chose its land as a TRIGGER TARGET rather than
through a resolution-time prompt precisely because the prompt had no
continuation; it does now, so that caveat is closable. It is left alone
here because moving the choice from trigger time to resolution time
changes WHICH land can be sacrificed, not the ordering the comment was
about, and that is a card decision rather than this mechanic's. Filed
as [#1026](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1026).

### 5y. Amendment, 2026-09-19: a prompted discard is the same RUN, and both verbs share one body

*Amendment, 2026-09-19, branch
`feat/1027-1026-discard-continuation-and-springbloom`.
Closes [#1027](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1027)
and [#1026](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1026).
§5x deliberately left Archon of Cruelty alone and named the reason:
"the discard prompt has no continuation of its own — the `discardVerb`
row of the lint says so". This is that continuation, and the
`discardVerb` family now names a fix.*

**1. What was wrong.** `g.QueueDiscardChoiceForEffect` discards
nothing. It queues a `PendingChoiceChooseCards` over the player's own
hand and returns the PROMPT'S ID; the cards leave the hand when that
player answers, which is one or more actions later — and they can
leave later still than that, because §5g made a discard a real exit
and a discarded commander's CR 903.9 prompt pauses the batch mid-way.

Archon of Cruelty is the card the hole was filed on. Printed: *"target
opponent sacrifices a creature or planeswalker of their choice,
discards a card, and loses 3 life. You draw a card and gain 3 life."*
Four clauses; the body queued the sacrifice prompt, queued the discard
prompt beside it, and ran the last three on the next line. Nothing was
WRONG about any of the three — each is a clause about a PLAYER and
happens whichever way the prompts are answered (§5v item 2) — except
the ORDER, and the order is observable: the opponent chose what to
pitch already three life down, and a Blood Artist drain off the
sacrifice arrived after the caster had drawn.

**2. The form is §5x's, unchanged.** One run is ONE PRINTED
INSTRUCTION, however many prompts it takes: "target player discards
two cards" is one prompt over the hand, "each opponent discards a
card" is one per opponent. Its continuation runs ONCE, after the last
prompt has settled AND the cards it named have finished moving, and is
handed `game.PromptedDiscards` — one entry per seat that was ASKED, in
ask order, carrying the cards that really left that hand.

| entry point | the instruction |
| --- | --- |
| `PlayerDiscardsThenForEffect` | one seat, Archon of Cruelty |
| `PlayersDiscardThenForEffect` | a named set of seats |
| `EachPlayerDiscardsThenForEffect` | the APNAP fan-out, Syphon Mind |
| `EachPlayerDiscardsForEffect` | the same fan-out with nothing waiting on it |

**3. ONE BODY FOR BOTH VERBS, and that is the load-bearing half of
this amendment.** Everything about a run except which prompt it queues
and what its answer is CALLED is identical between a sacrifice and a
discard: the outstanding counter, the ask order, the per-seat landed
lists, the settle-once rule, the deep copy an undo needs. Writing it
twice would have been a second body for one mechanic, which is the
shape the catalog's clone gate exists to refuse.

So §5x's machinery moved from `sacrifice_run.go` to `prompt_run.go`
and the two verbs are thin:

- `promptRun` and `runPromptsLocked(asks, then, queue)` — the queue
  loop with the per-verb prompt builder injected.
- `settleRunLegLocked(runID, seat, landed)` — THE one place a leg
  settles, for either verb.
- `clonePromptRuns` — one deep copy.
- `SeatCards` is the shared entry; `PromptedSacrifices` and
  `PromptedDiscards` are two defined types over `[]SeatCards`, each
  spelling its own verb (`.Sacrificed(seat)` / `.Discarded(seat)`) over
  shared one-line bodies.

Three renames fell out and are worth naming because they are in the
undo contract: `Game.sacrificeRuns` → `Game.promptRuns` (ONE registry,
because the keys are freshly minted uuids and "which prompt is a leg
of which run" is one question), `PendingChoice.sacrificeRun` →
`PendingChoice.promptRun`, and `defaultDroppedChoiceLocked` now
branches on the run LINK rather than on the prompt KIND. That last one
is not tidiness: a discard prompt is a `PendingChoiceChooseCards`, the
same kind Thoughtseize's revealed-hand pick uses, and that pick is no
run's leg — so "is this prompt part of a run" is a question about the
prompt, not about its kind. A fourth verb needs no fourth case.

**4. "Discarded this way" is CR 701.8a's move OUT of the hand.**
`discardedThisWayLocked(player, card)` is `sacrificedThisWayLocked`
with the hand in place of the battlefield, and the two rules have the
same form because CR 701.8a and CR 701.17a do — both name the keyword
action as a move out of a zone, and a replacement rewrites only where
the card then goes. §5g already decided this for the EVENT
(`zoneRoute.Discard` is honoured wherever the card lands); this is the
same decision for the COUNT.

| the card ends up | discarded this way |
| --- | --- |
| its owner's graveyard (printed) | yes |
| exile — madness (CR 702.35a, #657), Rest in Peace | yes |
| the top of its library — Library of Leng | yes |
| the command zone — CR 903.9 | yes |
| still in the hand — the CR 614 window cancelled it, or the prompt was abandoned (§5j) | no |

Destroy remains the odd one out (§5i): CR 701.8a defines a destruction
by the graveyard it arrives in.

The landed list is accumulated by `discardBatchLocked`, carried
forward by value alongside the shrinking `cards` slice for the reason
§5g gives — an undo across the open CR 903.9 prompt has nothing
half-written to put back. `discardOptions.then` therefore takes it,
which is what lets a leg settle honestly from inside the batch rather
than from a hand re-read on the far side of it.

**5. A withdrawn prompt settles its leg**, #1016's `dropDefault` at a
third kind. `PendingChoiceChooseCards` declares `onDrop: dropDefault`
in the departure table; the gate is unchanged
(`choiceObjectSurvivesLocked`), so a run whose own source left the
game with its controller is abandoned rather than paid out. A
Thoughtseize pick is untouched, because the action reads the run link
and a pick that is no run's leg has none.

**6. Two continuations, and they are not interchangeable.**
`DiscardPrompt.Then` stays, and it is now `func(g, seat, discarded)`:
it is ONE LEG's own sentence — Vicious Rumors' "each opponent discards
a card, THEN mills a card" — it runs per seat, and it still fires for
an empty hand, which is the #797 contract ("discard your hand, then
draw three"). It takes the seat because a fan-out copies ONE template
per seat, so a closure over a loop variable would mill the wrong
player. The RUN's continuation is the rest of the instruction and runs
once. A payoff written on the leg pays out per answer, which is
exactly what Syphon Mind did.

**7. Four catalog callers migrated; the rest were already right.**
`git grep` finds twenty-seven call sites of the two discard entry
points; twenty-three have nothing hanging off the answer and are
untouched.

- **The ORDER.** Archon of Cruelty (`batch09_helpers.go`) is one
  nested chain now — the sacrifice run's continuation is the discard
  run, and the discard run's continuation is the last three clauses,
  both answers deliberately ignored. Vicious Rumors
  (`vicious_rumors.go`) moved its "You gain 1 life", printed last, off
  the line after the fan-out and onto the run, keeping its per-opponent
  mill on the leg.
- **The COUNT.** Syphon Mind's "you draw a card for each card
  discarded this way" was one card per ANSWER, off each prompt's own
  `Then`, with a hand-rolled empty-hand skip; it is `discarded.Count()`
  once, after the table has pitched, and the skip is the engine's rule.
  `b39MayDiscardThenDraw` (Thrilling Discovery, Cathartic Pyre)
  measured the count by subtracting hand sizes across the prompt. That
  agrees with the run on every board reachable today — a madness card
  and a CR 903.9 commander both leave the hand, and a cancelled leg
  both stays in it and is not counted — so this one changes no outcome.
  It is migrated because it was a SECOND reading of "what was
  discarded", and the engine already answers that question; two
  readings of one rule are the pair that drifts.

**8. Springbloom Druid (#1026), on §5x's machinery rather than this
one.** §5x item 8 left it open: the land was chosen as a TRIGGER
TARGET because a sacrifice prompt had no continuation, so the search
would have had to be queued beside it and — with a small library, where
the search resolves synchronously — the basics would have entered
BEFORE the sacrifice and been offered as the land to sacrifice. The
`Targets` clause is gone, the `OptionalPrompt` stays, and the body is
one `PlayerSacrificesThenForEffect(…, 1, then)` whose continuation is
the search, gated on `sacrificed.Sacrificed(controller)` — the card's
own "if you do".

Two things that changes, both towards printed, and both card decisions
rather than mechanic ones, which is why #1019 filed it separately:
WHICH land can be sacrificed (the choice is made at resolution over
the board as it then is, so a land played in response is a legal answer
and nothing is announced for an opponent to respond to), and what
happens with no land (asked nothing, searches for nothing — "you may
sacrifice a land. If you do" — rather than the whole trigger being
removed by CR 603.3d for want of a target the card does not print).
Its caveat is deleted and it is `CompletenessFull`.

**9. The lint's tables.** `discardPromptVerb` names the run and carries
`returnIsAQuestion`, so `questionGatesIn` — §5x item 7's second scan,
renamed from `questionCountGatesIn` because a prompt ID is a question
as much as a count is — flags `if g.QueueDiscardChoiceForEffect(…) ==
uuid.Nil` as well as the two sacrifice spellings.
`QueueDiscardChoiceForEffect`, `DiscardChoiceForEffect` and
`EachPlayerDiscardsForEffect` are in `exitStartsTheClock` under it.
`discardVerb` is the RANDOM discard beside them and names
`g.DiscardRandomThenForEffect`, added here so that no row in the table
says "there is no continuation form yet" while one exists.
`graveyardVerb` still does, and it is now the only one.

One allowlist entry came with the widening, and it is a scanner
artifact rather than a card: `kolaghans_command.go:70`. `exitPayoutsIn`
walks a func literal both on its own and as part of the declaration it
sits in, so on the enclosing pass every mode of a modal spell looks
like one function — the damage mode's `ok` is read after the discard
mode's prompt, three closures earlier, and the two never share a scope.
The per-closure pass reports nothing, which is the right answer.

**10. Still open, and named.** `graveyardVerb` has no continuation form
(`g.PutIntoGraveyardForEffect`), and no catalog caller reads one back
today. A discard prompt whose candidates ALL leave the hand before it
is answered has no prune — there is no `pruneDiscardChoicesLocked`
beside `pruneSacrificeChoicesLocked` — so the prompt becomes
unanswerable rather than being withdrawn and settling its leg. It is
reachable only by an effect emptying a hand under an open prompt, which
no catalog card does, and it predates this change; filed as
[#1045](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1045) rather
than fixed here. *(Closed 2026-09-19 by #1045, and the prune is keyed
by ZONE rather than by the verb — one function for the hand, the
graveyard and the library picks alike. See
[ADR 0018](0018-triggers-on-the-stack.md) §6's 2026-09-19 amendment;
the withdrawal settles the leg through this section's `dropDefault`,
unchanged.)*

### 5z. Amendment, 2026-09-21: a run's BOUND counts arrivals too, and only the form that WAITS may carry a clause

*Amendment, 2026-09-21, branch
`fix/1161-1069-helm-x-bound-and-entry-door-prune`.
Closes [#1161](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1161).
§5l's #1159 amendment fixed one half of Helm of Obedience's printed
sentence and filed the other half as "a change to a different rule";
this is that half, and the different rule turned out to be the same
one.*

**1. The sentence has one verb and two stop conditions.** *"Target
opponent mills a card, then repeats this process until a creature card
OR X CARDS have been put into their graveyard this way, whichever comes
first."* "Put into their graveyard this way" governs both halves, so
both are CR 400.7 questions about the object that ARRIVED — §5l's
reading, applied to the whole clause rather than to the first half of
it. Written out, it is one predicate over the landed list with both
conditions in it:

```go
Until: UntilAny(
    UntilCard(func(c game.Card) bool { return c.IsCreature() }),
    UntilCount(ctx.X()),
),
```

`effects.UntilCount` and `effects.UntilAny` are the two new shapes
(`primitives.go`), beside `UntilCard` and `UntilTotalManaValue`. Both
are pure in the sense §5l requires — `UntilCount` reads a length,
`UntilAny` is as pure as its parts — so an undo that rewinds into an
open CR 903.9 prompt replays the same answer.

**2. A BOUND is not an AMOUNT, and this is the line between them.**
#1159 declined to move X because moving it looked like a change to the
mill amount. It is the opposite: X was only ever *modelled* as the
amount, and that model is what made the two disagree.

| | the AMOUNT (CR 701.17b) | the BOUND (this clause) |
| --- | --- | --- |
| what it counts | cards the instruction MOVES off the library | cards that are PUT INTO the named zone |
| a diverted card | spends one (it was milled) | costs it nothing (it never arrived) |
| written as | `MillToZone.N` | a condition inside `MillToZone.Until` |
| replaceable | yes — `RepEventMill`, Bruvac the Grandiloquent | no — the run names no number at all |

So Helm asks for an unbounded run (`N` left 0 with an `Until`) and
stops itself. Three consequences, all of them the card as printed:
a milled commander that takes the command zone no longer spends one of
the X; under Rest in Peace or Leyline of the Void nothing is ever put
into that graveyard, so the run mills the whole library (the famous
combo, falling out of the reading rather than special-cased); and
Bruvac doubles mills and not bounds — X=2 is two cards with him on the
battlefield exactly as it is without.

~~Paper doubles each one-card repetition instead and can overshoot the
bound by a card; the engine models the run as ONE instruction, which is
the same modelling decision §5s made for a keyword action with a
count.~~ ***Superseded 2026-09-22 by
[#1176](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1176),
§5aa:*** *the run is a SEQUENCE of one-card mill instructions, each
with its own `RepEventMill` window, so Bruvac does double each
repetition and X=3 mills four cards as it does in paper. The row of the
table above still holds as written — the BOUND names no number and
nothing replaces it — and the `millAmountIsReplaceable` reading it
rests on is untouched; what changed is that a repetition is an
instruction and it names `1`. X=2 still mills two, because the first
doubled repetition already reaches the bound, which is why the board
this amendment measured did not show the gap.*

**3. The over-mill #1161 named is closed BY CONSTRUCTION.** The issue's
own warning: a landed-count bound plus the fire-and-forget loop is a
run that walks the whole library, because a leg paused on CR 903.9 has
not landed when that loop asks and the loop does not wait for it. The
answer is not a check inside the mill. `MillToZoneForEffect` — the form
that does not wait — no longer takes an `until` parameter, so the
combination cannot be written:

| entry point | takes `until` | why |
| --- | --- | --- |
| `MillToZoneThenForEffect` | yes | it sequences: each leg from the previous one's continuation, so a clause about arrivals has arrivals to read |
| `MillToZoneForEffect` | no | it routes every leg on one line and cannot answer "has it landed yet" |

`routeAllLandedUntilLocked` is deleted with it and
`routeAllLandedPerLegLocked` is the fire-and-forget loop again, with no
`stop` to hand it. #1159's "standing trade" paragraph — the
fire-and-forget run that ends one card late — describes a combination
that no longer exists.

**4. What that changes in the catalog.** `MillToZone.Apply` picks the
sequencing form whenever `Until` is set, whatever `Then` says; the
fire-and-forget return value it gives up was discarded on that line
anyway. Two cards were writing an `until` run with nothing hanging off
it — `b14MillUntilLand` (Consuming Aberration) and
`b27ExileTopUntilTotalManaValue` (Tasha's Hideous Laughter) — and both
get the exact version: a commander's prompt now holds the rest of THAT
SEAT's run instead of being walked past, and the card that ends the run
is the card that arrived. Every other mill in the catalog names a
number and is untouched.

**5. Helm of Obedience is `CompletenessFull`.** Both halves of the
clause read what arrived, the reanimation already read it (§5l item 5),
and there is no printed clause left unmodelled. `helm_x_bound_test.go`
pins the three boards where the two readings disagree: the diverted
commander, Rest in Peace, and Bruvac.

### 5aa. Amendment, 2026-09-22: a run REPEATS an instruction, so a mill-amount replacement replaces each repetition

*Amendment, 2026-09-22, branch
`feat/1181-1176-exhaust-and-until-run-repetitions`.
Closes [#1176](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1176),
filed from #1177 while §5z was being written. It supersedes one
paragraph of §5z item 2 and nothing else: the line between an AMOUNT
and a BOUND stands, and so does every consequence §5z drew from it.*

**1. "Mills a card, then repeats this process" is a loop over
instructions.** Helm of Obedience gives ONE instruction — "target
opponent mills a card" — and the rest of the sentence repeats it. §5z
modelled the whole run as one instruction that named no number, which
made the bound safe from a mill-amount replacement (right) and made the
AMOUNT invisible (wrong): there was no number for Bruvac the
Grandiloquent to double, and the engine milled three cards where paper
mills four.

The rulings are unambiguous — each repetition is a separate mill, a
mill-amount replacement applies to each of them, and the stop condition
is checked after each replaced mill, which can overshoot the bound:

| board | paper | engine before | engine now |
| --- | --- | --- | --- |
| Helm X=1, Bruvac out | 2 | 1 | 2 |
| Helm X=2, Bruvac out | 2 | 2 | 2 |
| Helm X=3, Bruvac out | 4 | 3 | 4 |

X=2 is why the gap survived §5z: it is the one small board where the
two readings agree on the total, and it is the board §5z's test
measured.

**2. The shape: `millUntilRunLocked`, one repetition at a time.** An
`until` clause no longer rides the mill's tail at all. It makes the
call a RUN (`game.millRun`), and each repetition is an ordinary
one-card mill through the very same entry point — the same CR 614
window on its own amount, the same `millPlanLocked`, the same
sequencing routing loop. Nothing about a repetition knows it is part of
a run.

| | before (§5z) | now |
| --- | --- | --- |
| the instruction | the whole run, naming no number | one repetition, naming `1` |
| `RepEventMill` windows | none for the run | one per repetition |
| where the clause is asked | inside the routing loop, after each LEG | between repetitions, with everything that has landed |
| what carries it | `millTail.until` | `millRun.until` |

`millTail` keeps only the destination and the caller's continuation.
`millStopForLocked` and `routeAllThenUntilLocked` are deleted, and
`routeEachStepLocked` loses its `stop` parameter: a batch is a batch
again.

**3. The over-mill is still closed by construction, and more of it.**
§5z item 3's property — a run that ends on what ARRIVED may only be
carried by the form that WAITS — is unchanged and strengthened.
`MillToZoneForEffect` still takes no `until`, every repetition still
goes through `MillToZoneThenForEffect`'s sequencing body, and the next
repetition is started FROM the previous one's continuation, so a leg
paused on the CR 903.9 prompt holds the whole run rather than being
walked past. What is new is that no routing loop can be handed a clause
either, because the verdict is not inside one.

**4. A loop needs a TERMINATION guard, and a single instruction did
not.** A repetition is a real instruction, so it can be replaced away:
CR 614.10's null replacement cancels a mill, and a replacement that
halved an amount would turn a mill of one into a mill of none. The
library is then where it was, the clause is where it was, and the run
asks for the same repetition forever — without the guard the test for it
blows the goroutine stack. `millRun.stalled` ends the run when a
repetition leaves the library no shorter than it found it.

The measure is the library's DEPTH and not the landed list, and that
distinction is the whole of the guard's correctness: a run under Rest in
Peace lands NOTHING and is still making progress, which is the famous
Helm combo (§5z item 2) and must still walk to the bottom of the
library. The old model could not reach this at all — a run named no
number, so it opened no amount window and nothing could replace it to
nothing. A card put BACK on the library by the same repetition reads as
no progress and ends the run: conservative on purpose, because the
alternative is a run that mills the same card forever.

**5. The clause is still about ARRIVALS, and still pure.** `millRun`
values are immutable: a repetition's continuation builds a FRESH run
with a fresh landed slice rather than appending in place, and the
pre-move card copies the clause reads are taken ONCE, from the library
as the run began. So an undo that rewinds into an open CR 903.9 prompt
and replays the answer asks the clause the same question and gets the
same answer — §5l's property, kept at the new boundary.

**6. "Put ONE OF THEM onto the battlefield" became a real choice.**
Helm's doc comment said a prompt was unnecessary because the run stops
AT the first creature card, so there is never more than one to choose
from. That was true of a one-card repetition and is not true of a
doubled one: two creature cards can now land together. The card asks —
a one-of `ChooseCardsPrompt` over the victim's graveyard, answered by
the Helm's controller, raised ONLY when there is more than one — so the
common case is still promptless and the card stays
`CompletenessFull`.

**7. What else it reaches.** Every `until` run in the catalog, which is
three: `b14MillUntilLand` (Consuming Aberration) and Helm of Obedience
into a graveyard, where the per-repetition window is the point, and
`b27ExileTopUntilTotalManaValue` / Improvisation Capstone into EXILE,
where no window opens at all because exiling the top N is not a mill
(CR 701.17a). Every other mill in the catalog names a number and is
untouched.

### 5z. Amendment, 2026-09-22: a CARD choice inside an entry replacement, and the third card-set pick

*Status: Accepted. Issue #1198, seam row "Reveal-from-hand entry choice"
(`docs/engine-seams.md`), tracker S39 #882.*

#### Context

The entry pipeline could stop and ask three questions, and all three are
yes/no-shaped: a "may" (`Optional`, §5h), a shockland's
"you may pay 2 life" (`EntryLifeCost`, `entry_choice.go`) and a copy
selector's "enter as a copy of what?" (`CopySelector`, §5o). None of them
can express the one sentence twelve catalog-waiting cards print:

> "As this land enters, you may reveal an Island or Swamp card from your
> hand. If you don't, this land enters tapped."   — Choked Estuary, ×10

The census filed the family in batch 02 under its own name — *"A card
choice inside a replacement effect"*
(`docs/decklists/card-coverage-roadmap.md:418`) — and the diagnosis there
is still the right one: **the replacement pipeline is synchronous with no
per-card prompt**. `Optional` is a bare yes/no and cannot name a card;
`CopySelector` names a card but only a permanent on the battlefield, and
its answer rewrites the entering object rather than a player's hand.

The shape is `EntryLifeCost`'s exactly, with the payment swapped: the
player is offered a way to AVOID the replacement, declining is what makes
it fire, and the decision happens before the permanent moves. What is new
is that the answer is a set of CARDS in a hidden zone.

#### Decision 1 — A fourth branch on the apply-loop, not a fourth pipeline

`ReplacementEffect.EntryHandReveal *EntryHandReveal` joins `Optional`,
`EntryLifeCost` and `CopySelector` as a branch in
`applyReplacementsLocked`'s single-applicable arm
(`server/internal/game/replacements.go`), and joins `asksItsOwnQuestion`,
so the two windows that cannot put a question to anybody —
`ev.mustSettleNow` and a CR 616 ordering whose affected player has left —
skip it un-applied exactly as they skip the other three. That is the
weaker branch of the card ("you didn't reveal"), which is the posture
every un-prompted path in this ADR already takes.

Everything else it reuses: `entryChoicePlayerLocked` (the pay-life file's
"who does this entry ask", renamed off `entryLifePayerLocked` because the
rule was never about life), the `replacementResumeFrame`, and
`finishSettledReplacementLocked` as the one finisher. In particular a
prompt that is taken away when its chooser leaves the game settles the
paused entry through `finishDroppedReplacementLocked` →
`abandonZoneRouteLocked` with no new code, which is §5j's rule holding.

**The guards are `EntryLifeCost`'s, one for one**, and for its reasons:

| Guard | Why | Outcome |
|---|---|---|
| `!ev.entryResumable` | pausing an entry with no resume strands the card in its old zone (§5o) | replacement applies, unprompted |
| no matching card in hand | a question whose only answer is "no" is worse than not asking | replacement applies |
| chooser has left | CR 800.4a | replacement applies |

The second is the one that differs in kind from pay-life's "can they
afford it": an empty hand is not a refusal, it is the absence of the
question. The observable result is the same in both files — weaker than
printed, never stronger.

#### Decision 2 — One new prompt kind, carrying the choose-cards payload

`PendingChoiceEntryRevealFromHand` (`entry_reveal.go`) is the **third**
member of `isCardSetPickKind`, after `choose_cards` (#74) and #826's
`untap_choice`. It carries `ChooseCards` / `ChooseMin` / `ChooseMax` and a
`chooseCardsFrame{zone: ZoneHand}`, so `checkChooseCardsPicksLocked`
(#1017) — bounds, candidacy, duplicates, the live-zone re-check and the
set-level `Validate` hook — is the ONE copy of "would this answer be
accepted", shared with the submit path and with
`ChooseCardsPickLegalLocked` in the enumerator.

It is a separate KIND rather than a `choose_cards` with a replacement
frame on it, for `untap_choice`'s three reasons with the third again
deciding:

- **The continuation is not a card's next sentence, it is a paused
  ENTRY.** `resolveCardSetPick` dequeues and runs `frame.then`; this kind
  has to re-enter `applyReplacementsLocked` and then
  `finishSettledReplacementLocked`, which is the replacement pipeline's
  resume contract and not the chain's.
- **The sentence is different.** "Choose cards" is not "reveal a card to
  keep this untapped", and the kind is what the client renders from.
- **The SIGN is inverted for a bot.** The heuristic's `choose_cards`
  branch scores an answer by what it does NOT name (#798) — naming a card
  there is giving it up. A card named here is REVEALED and stays in hand;
  it is not spent, so #1028's fuel pricer is not the hint either. Scored
  through the choose_cards branch, "reveal nothing" would beat "reveal",
  and every one of the ten lands would enter tapped forever.

**Declining is a real answer**, not a second prompt: the floor is zero,
which makes "reveal nothing" the enumerator's `AlwaysLegal` answer and
means this prompt can never be the #544 wedge even with every candidate
gone from the hand. For the same reason it is deliberately NOT swept by
`pruneCardSetChoicesLocked` — `untap_choice`'s exemption for
`untap_choice`'s reason, plus one of its own: the prune DROPS an emptied
prompt, and dropping this one would strand the entry it is pausing.

#### Decision 3 — Revealing is `RevealForEffect`, and the table reads it in the log

The answer is not applied by hand. `RevealForEffect` (`reveal.go`) makes
every seated player a knower of each named card and announces the run as
grouped `EventRevealCards` — so the picker is the owner's alone
(`filterPendingChoices` drops both options AND bounds from every other
seat, `choose_cards`' redaction, because the COUNT of matches in a hand is
itself hidden information) and the other seats learn what was shown
afterwards, through the log, which is exactly CR 701.20's "entitled to
remember". Nothing moves: a reveal is not a zone change (CR 701.20b), so
the card is still in hand when the land finishes entering.

#### Decision 4 — The clause, and what is NOT in it

Card side is one constructor in the land vocabulary, beside
`EntersTappedUnlessYouPayLife` and `SelfEntersTappedUnless`:

```go
EntersTappedUnlessYouRevealFromHand(name, "an Island or Swamp card",
    Or(IsLandWithSubtype("island"), IsLandWithSubtype("swamp")))
```

`EntryHandReveal` carries `Matches func(game.Card) bool` (a function of
the card, no `*Game` — `ChooseCardsPrompt.Validate`'s rule, for its
reason: the predicate runs under the write lock on submit and under the
READ lock inside `legal.EnumerateFor`), `Min` / `Max`, the prompt
`Question`, and an optional `Then(g, revealed)` continuation.

Deliberately absent, and each with a card that proves it is a different
shape:

- **Exile** ("imprint"). Chrome Mox is already `CompletenessFull`
  (`server/internal/cards/effects/chrome_mox.go`) and must stay where it
  is: it prints *"When this artifact enters"*, so its imprint is an
  ordinary ETB TRIGGER on the stack — #578's distinction, and observable,
  because a Mox flickered in response to its own trigger imprints
  nothing. No card in the catalog or on the seam row exiles from hand as
  part of a CR 614 entry, so an exile branch would ship a bot
  sign-inversion with nothing to prove it. `Then` is the door.
- **Discard.** Mox Diamond, and discarding is a COST — its own seam row
  (`docs/engine-seams.md:76`).
- **A conditional "if you don't"**. Temple of the Dragon Queen prints
  *"unless you revealed a Dragon card this way **or you control a
  Dragon**"* and a second CR 614.12 clause (choose a colour) besides. Two
  clauses on one entry is a question this amendment does not answer.

#### Consequences

- The ten reveal-lands ship from one clause, one file, one row each.
- `entryLifePayerLocked` is `entryChoicePlayerLocked`; nothing else in
  `entry_choice.go` moves.
- A third card-set-pick kind means three places now read
  `isCardSetPickKind` rather than two. That is the intended direction:
  the alternative was a fourth copy of the bounds-and-candidates
  validation, which is the pair that drifts.
- A game with this prompt open writes no restore point, like every other
  continuation-bearing prompt: the choice holds two frames
  (`replacementResume` and `chooseCardsResume`) and both are counted in
  `ContinuationCensus.ChoiceResumeFrames`.


### 5ab. Amendment, 2026-09-22: the last two amount replacements — mana produced and cards drawn

*Status: Accepted. Issue [#1222](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1222),
seam rows "Mana-production replacement event" and "Draw-replacement count"
(`docs/engine-seams.md`), tracker S39 [#882](https://github.com/krakenhavoc/cmd_and_ctrl/issues/882).*

#### Context

The CR 614 surface has grown one amount-carrying event at a time —
`RepEventCreateTokens` (ADR 0061 decision 1), `RepEventKeywordAction`
(§5s), `RepEventMill` (§5u, §5aa) — and each of them was the same gap
read off a different card: a mutation that a printed replacement wants to
change the NUMBER of, reaching the board with no event that names the
number. Two were left on the registry, and they are the last two:

> "If you tap a permanent for mana, it produces twice as much of that
> mana instead."  — Mana Reflection; Nyxbloom Ancient's is three

> "If you would draw a card, draw two cards instead."  — Thought
> Reflection; Alhammarret's Archive, with an "except the first" clause

The draw half is the narrower one. `RepEventDraw` has existed since S17
and Notion Thief has been rewriting its DRAWING PLAYER since S20; what
there was no room on the event for is HOW MANY.

The mana half had no event at all, and §13 of this ADR is where it was
last looked at: sub-PR 6 named `RepEventManaProduced` as a "seventh
integration point outside the core S17 scope" and deferred it. Four
production sites have grown since (ADR 0074 §3 lists three of them, and
#742's pick is the fourth), so the deferral was the right call then and
the shape is clearer now.

#### Decision 1 — `RepEventProduceMana` carries COLOURS, not a count

CR 106.12b replaces the mana an object produces, and both printed cards
say "twice as much of **that** mana". A bare count could not say which
mana: a doubled Forest is `{G}{G}` and a doubled Sol Ring is
`{C}{C}{C}{C}`. So the event carries `ManaColors []string`, one entry per
mana, in the order it would reach the pool, and `MultiplyMana(n)` is the
whole arithmetic — a method on the event rather than a card-side loop,
because a card reaching for the slice directly could change the COLOURS,
which CR 106.12b does not license.

The event also carries `ManaFromTap`, and it is the printed CONDITION
rather than a convenience: both cards say "if you **tap** a permanent for
mana" (CR 106.12a), so a resolving spell's `Add {B}{B}{B}`, a mana
ability with no `{T}`, and a triggered mana ability's own output
(Wild Growth's extra `{G}`, which comes from the Aura) are all
productions and none of them is doubled. It is the same bit
`PendingChoice.ManaTapped` already carries for ADR 0074 §3's triggers,
read at the same two places.

**One body, four sites.** `produceManaLocked` (`produce_mana.go`) is now
the only place in the engine that mints a `ManaToken` and emits
`EventManaAdded`:

| site | what it produces | window opens |
|---|---|---|
| `ActivateManaAbility` | a printed single-colour slot | at the activation |
| `ResolveManaChoice` | a pipe slot's answered pick | at the PICK |
| `materializePlanLocked` | the auto-tap executor's own taps | at the tap |
| `addManaSlotsLocked` | a spell's `Add …`, and #763's triggers | at the add, `ManaFromTap` false |

The pick is the interesting row. A multi-option slot has no settled
colour at the activation, so it opens no window there; the window opens
when the pick is answered, which is the only moment a Birds of Paradise's
colour exists — ADR 0074 §3 fires the triggered mana abilities from the
same place for the same reason. The consequence is the one the card
wants: a doubled Birds is still ONE pick minting two of the chosen
colour, so it cannot pay `{W}{U}`.

#### Decision 2 — A production can never pause, and that is a rule

Every `RepEventProduceMana` sets `mustSettleNow`. For the two halves of
#793's cost line that flag is a cost argument; here it is CR 605.3b:
activating a mana ability is a single indivisible step with no stack and
no priority window inside it, so there is no point between paying the
cost and producing the mana at which anybody can be asked anything. The
auto-tapper adds a second, independent reason — its contract is "no
further player decisions required", and a prompt raised halfway through
`materializePlanLocked` strands a half-tapped board mid-cast.

What that costs is the CR 616.1 ordering choice when two production
replacements share a window; the apply-loop applies the gathered order
inline instead, one effect per pass. It is unobservable for both printed
cards — ×2 then ×3 is ×6 in either order — and it is stated here rather
than discovered later, because a future production replacement that is
NOT a multiplication would make it observable. (It has been since Damping
Sphere and Contamination. The engine now picks the order that makes the most
mana: [ADR 0040](0040-mana-pipeline.md), amendment of 2026-12-28.)

**What that buys is no tail.** A mill, a token creation and a keyword
action each carry one because their window can pause and the resume has
to finish what the caller asked for. A window that cannot pause owes
nothing across a boundary that does not exist, so all three of #982's
"what does this kind owe" switches say *nothing, and here is why*.

#### Decision 3 — The auto-tap PLANNER prices through the same predicate

A Mana Reflection board pays more per land, so a planner that booked the
printed amount would tap two lands where one pays — and, worse, would
read a payable cast as unpayable in strict mode, which is the failure
#779 and #273 are both about. The planner cannot open a real window: it
runs under a read lock inside `ReadSnapshot` and must not write the
once-per-event map.

So `producedManaPreviewLocked` walks the SAME gathered `AppliesTo` /
`Replace` pairs against a scratch event, with its own applied set
standing in for the map. One predicate, two readers. It is sound only
because a replacement of this kind rewrites the event and nothing else —
which is the contract written on `ManaColors`, and the reason the preview
skips anything that would ask its controller a question (there is nobody
to ask while planning, and the real window skips them too under
`mustSettleNow`).

`priceProducedSlotsLocked` then expresses the answer in the grammar the
planner already has: a doubled single-option slot becomes two slots of
that colour (what `ParseProducedMana` already does for `{G2}`), and a
doubled multi-option slot becomes one slot with per-option `Amounts` —
#779's "N mana of any one color", which `appendTapSource` already expands
into one candidate per colour. That is what makes a doubled Birds unable
to pay `{W}{U}` in the PLAN as well as in the pool.

The EXECUTOR does not price. It produces from the printed slots and lets
the real window apply the amount; pricing there too would multiply twice.
What it takes from the plan is the booked COLOUR — `plannedTap.OneColor`,
which the printed slot list cannot show as a pick — and `firstSlotOffering`
is how it finds the slot that colour was booked for.

Both halves are gated on `producesManaReplacementsExistLocked`, one
battlefield walk asking only the watch key, because on ~every board the
answer is no and the pricing pass is a gather per colour per slot.

#### Decision 4 — `DrawCount` is per INSTRUCTION, and its base is always one

CR 121.2: "if a player is instructed to draw multiple cards, that player
performs that many individual card draws". `DrawNForEffect` has always
looped through `drawCardLocked`, so a "draw three" is already three
events — and that is what makes the count's base one and makes a doubler
double EACH of them. A Thought Reflection on Divination draws four.

The cards the settled count asks for are then drawn one at a time
(`actuallyDrawCardsLocked`), because every per-card payoff in the catalog
reads `EventDrawCard` — Nekusar, Sheoldred, Consecrated Sphinx, Fate
Unraveler — and a doubled draw that emitted one event would fire them
once for two cards.

**The window is NOT re-opened for the extra cards.** They are one event,
and CR 614.5's once-per-event tracking covers all of them. That is what
stops a doubler from doubling its own output forever, and it is what
makes two Thought Reflections draw FOUR rather than three: the second
multiplies the count the first left, through the ordinary CR 616.1
apply-loop, exactly as two mill doublers do.

**The declared consequence**, and it is the one place this is weaker than
paper: a CANCEL-style draw replacement sharing the window with a doubler
takes the whole doubled draw rather than one card of it. Dredge in paper
replaces a single card draw, so against "draw two" it applies to one of
the two; here the affected player orders the two replacements and a
dredge ordered second eats both. Nothing in the catalog is affected —
no dredge card is catalogued, and Notion Thief redirects rather than
cancels, so it composes exactly as printed — and the fix, if a dredge
card is ever written, is to re-open the per-card window with the
once-per-event map carried across, which is the shape §5aa gave a mill
run.

#### Decision 5 — "Except the first one you draw in each of your draw steps"

Alhammarret's Archive prints it and so does Notion Thief, and the engine
keeps no per-draw-step draw tally. Both read it as "except ANY draw
during that player's own draw step", and the Archive ships the same
`caveats` line Notion Thief does. The direction is the same in both
files even though the cards point opposite ways: the Thief steals one
card fewer, the Archive gives its controller one card fewer. Weaker for
the replacement's controller, never stronger.

`drawnInOwnDrawStep` (`cards/effects/draw_replacements.go`) is now the
one copy of the predicate, and Notion Thief's inline version is gone.
Closing it properly is a per-draw-step tally on the player — the other
half of the "Draw-replacement count" row, which Teferi's Ageless Insight
also waits on.

#### Consequences

- The "Mana-production replacement event" and "Draw-replacement count"
  rows close. Mana Reflection, Nyxbloom Ancient and Thought Reflection
  ship `full`; Alhammarret's Archive ships with decision 5's caveat, and
  its life half needed no engine work at all (#482's window, shared with
  Rhox Faithmender through the new `life_replacements.go`).
- §13's deferred `RepEventManaProduced` is answered, seventeen sprints
  later and with four production sites instead of one.
- `produceManaLocked` is a real unification: five copies of
  "`AddMana` then `EmitEvent(EventManaAdded)`" became one, which is also
  why the doubled tokens keep their spend restrictions (#259) without
  anybody remembering to copy that line.
- The CR 616.1 ordering prompt is now reachable on a DRAW for the first
  time from the catalog: a Thought Reflection beside an Alhammarret's
  Archive asks the drawer to order two replacements that agree. That is
  the printed behaviour and the same cost §5a already accepted for two
  different token doublers.
- One more `ReplacementEventKind`, so the five switches #982 enumerates
  are five arms longer. Three of them say "nothing is owed", which is a
  written decision rather than a fall-through — and the back-out for the
  fourth (`affectedPlayerForEvent`) is the gate test failing by name.

### 5ac. Amendment, 2026-09-23: a counter placement carries its continuation

**Issue [#1282](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1282).**
Trackers [#882](https://github.com/krakenhavoc/cmd_and_ctrl/issues/882)
(replacements) and [#879](https://github.com/krakenhavoc/cmd_and_ctrl/issues/879)
(tables that wedge).

#### The gap

`AddCounterByForEffect` was the last pausable primitive with no
continuation form. The RepEventCounter window queues the CR 616 ordering
prompt when two different replacements apply (a Doubling Season beside a
Hardened Scales) and returns nil with **nothing placed**; the placement
lands from the resume, an action later. Every caller that did more work
on the next line did it while the prompt was open. ADR 0081 and ADR 0087
decision 7 both declared this for earthbend and amass. The sweep found
three more:

- **A Saga's entry lore counter** (CR 714.3a). The chapter check read the
  lore count on the next line, saw zero, fired nothing. Then the resume
  placed the counter and never asked again, so chapter I was lost.
- **Dawn of a New Age** and **Gemstone Mine** remove a counter and then
  check "if there are no … counters". Read too early, the check still
  sees the counter, and the permanent is never sacrificed.

#### Decision

`AddCounterThenForEffect(cardID, name, delta, then)` and
`AddCounterByThenForEffect(placer, …)` (`game/counter_tail.go`) use the
shape `CreateTokensThenForEffect` and `ChangePlayerLifeThenForEffect`
already have:

1. **The event carries the tail.** `ReplacementEvent.counterTail` is set
   before the window opens, because a pause returns with nothing placed
   and the resume has nothing else to go on.
2. **One settled exit.** `applyResolvedCounterThenLocked` lands the
   counters and then runs the tail with the delta the window settled on.
   The inline path uses it, and so does the CR 616 / "may" replacement resume
   (`applyResolvedReplacementEventLocked`'s RepEventCounter arm). So a
   paused placement and an unpaused one cannot disagree about when the
   rest of the effect runs.
3. **Every terminal outcome runs the tail.** A zero delta, a CR 614.10
   cancellation (inline, or on the resume: `finishSettledReplacementLocked`
   has its own RepEventCounter arm now, split from draw and mana), and a
   target that left mid-prompt all pass the tail zero. A caller
   sequenced behind the placement is always told.
4. **The tail is cleared on the event**, the way the lifeTail is, not
   through the pointer. `cloneReplacementResume` copies the event by
   value, so an undo snapshot taken with the prompt open still carries
   the continuation, and an undone-then-redone answer runs it again.
5. **`AddCounterByForEffect` is the same body with nil**, so there is
   one implementation and the ~20 fire-and-forget callers do not change.

Earthbend and amass also detach their own continuation from the keyword
action's tail **as a value** (`takeKeywordActionThen`, the amass
`amassed` read) before they hand it to the placement. Their tail is
cleared through a pointer the undo snapshot does not own. If a closure
captured the tail instead of its value, a replayed answer would find it
already cleared.

`game.EarthbendThenForEffect` / `effects.Earthbend.Then` is new, because
earthbend had no card-side way to say "then". Earthshape is its proof
card.

#### Found on the way: earthbend's placement read a stale layer cache

`animateEarthbentLandLocked` registers three layer effects and the
counters go on straight after. The cached characteristic still said
"Land", so Hardened Scales' "a creature you control" check never matched
an earthbend. `applyEarthbendLocked` now recomputes before placing, which
is a no-op when nothing is stale. `TestHardenedScalesSeesAnEarthbend`
covers it.

#### Not closed here

- **State-based actions run inside a paused resolution.** The resolution
  bookend sweeps while the ordering prompt is open, so a fresh 0/0
  (an earthbent land with no counters, a freshly created Army) dies to
  CR 704.5f before its counters land. The tail then correctly runs with
  zero. That is a different wrong answer with a different fix, and it has
  its own follow-up issue:
  [#1289](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1289).
  **Closed by §5ae.**
- **Card-side placements through the `AddCounter` primitive** that read
  the counters on the next line: Assemble the Legion, Krenko Tin Street
  Kingpin, Caldera Pyremaw, Invigorating Surge, Fangs of Kalonia, Insight
  Engine, The One Ring, cumulative upkeep, Replicating Ring, Finneas Ace
  Archer and Malcolm. The primitive is outside the ~20 direct callers #1282
  counted, so these are filed as a follow-up:
  [#1290](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1290). Each is now a mechanical
  move onto `AddCounterThenForEffect`.
- **Doubling Season, Hardened Scales and Branching Evolution apply to
  counter REMOVALS.** They do not check the sign of the delta, so a
  removal can also pause. That is
  [#1291](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1291). The
  Dawn of a New Age and Gemstone Mine tests use sourceless removal probes
  so they do not depend on it.


### 5ad. Amendment, 2026-09-23: a stack exit retires its record by source zone, and a move carries its cause

**Issues [#1318](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1318)
and [#1320](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1320).**
Trackers [#879](https://github.com/krakenhavoc/cmd_and_ctrl/issues/879)
(tables that wedge) and [#882](https://github.com/krakenhavoc/cmd_and_ctrl/issues/882)
(replacements). Found by the *Aang is so flashy* deck triage,
[#1306](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1306).

#### 1. The gap: a spell exiled from the stack left its record behind

A spell on the stack is two things: its card in `Game.Stack` and its
`StackItem` in `Game.StackMeta`. The resolver reads them together. The
shared exit primitive (`routeCardToZoneLocked`, §5f) moved the card, and
retired the record only when the route said `DropStackMeta`. Two callers
said it: the counter / return-to-hand body (`exitSpellFromStackLocked`,
#1230) and the sandbox move. Every other exit that could reach a spell
did not.

Aang, Swift Savior, the deck's commander, airbends "up to one other
target creature or SPELL". Airbend goes through the plain exile route.
The spell's card went to exile and its record stayed. A record with no
card is a spell the resolver can never finish, and 27 passes never left
the step.

#### Decision 1. The source zone decides, not a flag

`zoneRoute.DropStackMeta` is gone. `executeZoneRouteLocked` retires the
record when the card it moved came FROM the stack, and
`routeCardToZoneLocked` takes the CR 608.2h last-known record
(`rememberLeavingSpellLocked`, ADR 0043 decision 16) on the same
condition. Whether a card is still a spell is a fact about where it is
(CR 400.7). A flag that some callers set is how the gap got in: the
exile route was never wrong about the card, it just never knew it had to
say something. This is the same reasoning #529 used to move the CR 903.9
window down into the primitive.

A resolving spell's record is already out of `StackMeta` before its card
is routed (`resolveTopOfStackLocked`), so the new condition changes
nothing for resolution. Resolution is still not a writer of the
last-known record.

#### Decision 2. "Exile target spell" is its own verb

`Game.ExileSpellForEffect(stackID)` and
`Game.ExileSpellThenForEffect(stackID, then)` are the third verb over
`exitSpellFromStackLocked`, beside the counter and the return to hand.
`effects.ExileTargetSpell{StackID, Then}` is the card-side primitive.
Three properties come from the shared body:

- It is **not a counter** (CR 701.6). A spell that can't be countered is
  exiled all the same, and no `EventCounterSpell` fires.
- It **refuses anything that is not a spell on the stack**
  (`ErrCardNotOnStack`), so a card that says "spell" cannot exile a
  permanent by mistake.
- The `Then` form hears **CR 400.7's answer**: `exiled` is true only if
  the card is in exile once the move settles. A commander spell whose
  owner takes CR 903.9's offer went to the command zone, so there is
  nothing to plot. `exitSpellFromStackLocked` gained a `then` parameter
  to carry the continuation onto the route. A spell that already left in
  response is not an error; `then` hears false.

The fix in Decision 1 is what un-wedges airbend. Decision 2 is what lets
a card say "spell" and get a refusal when it points at something else.

#### Decision 3. Plot, the effect half (CR 702.170c/d)

`Game.PlotExiledCardForEffect(cardID, source)` (`game/plot.go`) makes a
card in exile plotted. It grants a cast permission (ADR 0066):

| Clause | Field |
|---|---|
| its owner may cast it | `Player` = owner, `CastOnly` |
| from exile | `Zone` = exile, `ScopeCards` on the instance |
| without paying its mana cost | `Cost: "{0}"` (the cascade idiom) |
| main phase, stack empty | `Timing: TimingPlot` |
| any turn after this one | `NotBeforeTurn` |

`TimingPlot` is a new `GrantTiming` value. It is **not** `TimingSorcery`,
because a per-player flash grant (Vedalken Orrery) overrides a
permission's sorcery timing, and the plot window is the permission's own
rule, not the card's speed. `CastTimingOpenLocked` answers it first and
stops, so neither the card's own flash nor a grant widens it.

`Turn.Number` counts ROUNDS, so "a later turn" is not `Number + 1`. The
plot window only opens on the owner's turn, so the floor is the current
round when the card is plotted on someone else's turn, and the next
round when it is plotted on the owner's own turn. An extra turn the
owner takes right after their own, in the same round, waits one round.
That is weaker, never stronger.

Not built: the plot KEYWORD's special action (CR 702.170a, "exile this
card from your hand"). Aven Interrupter does not need it; it is
[#1342](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1342).

#### 2. The gap: nothing said what moved a card

Ranar the Ever-Watchful triggers when "a spell or ability you control
exiles one or more permanents". `EventZoneMove` said where a card went,
and sometimes whose action it was (`Actor`) and which card asked
(`Source`). The plain exile route left both empty. An airbend, an
opponent's Swords to Plowshares and a sandbox drag into exile all looked
the same.

#### Decision 4. The route carries a cause, and the effect case is inferred

`zoneRoute.Cause` is a `game.MoveCause{Kind, Controller, Item}`
(`game/move_cause.go`). The zone-change events carry it as
`Event.Cause` / `CauseController` / `CauseItem`: `EventZoneMove`,
`EventMill`, `EventDiscardCard`, `EventCounterSpell`, and the `EventLTB`
beside them. There are five kinds:

| Kind | Named by | Controller |
|---|---|---|
| `effect` | inferred | the resolving item's controller |
| `cost` | `exile_cost.go`, `return_cost.go`, a cost discard | the payer |
| `special_action` | foretell, suspend | the player |
| `rule` | a spell's own move off the stack (CR 608.2n), the cleanup discard | — |
| `manual` | the sandbox move | — |

The **effect** case is the one no route names. When the route leaves
`Cause` zero, `routeCardToZoneLocked` fills it from `Game.resolving`
(`resolving_item.go`, #920). That slot is set for spells and abilities
alike, and it lasts through every paused continuation of the resolution
that set it, because a resolution-time prompt blocks the table. That is
about forty effect exits that need no change. The alternative was
threading the item through every one of them, and a forty-first mover
would forget.

Two details make the inference sound:

- **The cause is captured onto the route when the move is asked for**,
  not when it lands. A commander exiled by an effect that pauses on
  CR 903.9 keeps its cause through the answer, whatever the slot says by
  then.
- **The explicit kinds exist for the one window where the slot is
  stale.** `Game.resolving` is cleared at the next batch boundary, not
  when the resolution ends. So a cost paid, a special action taken or a
  card moved by hand after a spell resolved, in the same priority
  window, would otherwise be claimed by that spell.
  `TestCostExileIsNotTheLastResolutionsDoing` pins it.

`game.ExiledBySpellOrAbilityOf(ev, player)` is the reader Ranar uses. The
protocol does not project the fields (`protocol/log.go`), so the wire is
unchanged.

#### Not closed here

- **The destroy / sacrifice / SBA exit carries no cause.**
  `executeBattlefieldLeaveLocked` keeps its own mover (the reason is at
  the top of `zone_route.go`). A destruction that Rest in Peace turns into
  an exile is therefore not recorded as "the spell exiled it". Weaker for
  a reader like Ranar, never stronger.
- **A cost is not counted as "a spell or ability exiles".** The engine
  records a cost as its own kind. Ranar does not count it, because no
  ruling settles whether paying a cost is the ability exiling. Not
  counting it is the weaker reading.
- ~~**Special actions share an event batch.**~~ **Closed by
  [#1341](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1341).**
  `PerformSpecialAction` now opens its own event batch (CR 116.2 is
  itself an event), so two foretells with nothing resolving between
  them are two occurrences, as CR 603.2c asks. Ranar's second caveat
  is gone and `TestRanarTwoForetellsInOneWindowMakeTwoSpirits` pins
  the fixed behaviour.
- ~~**Ranar's foretell discount** waits on #1319.~~ **Closed by
  [#1319](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1319)
  (`SpecialActionCostsLess`, `TheFirstOneThisTurn`).** With #1341
  also closed, Ranar the Ever-Watchful carries no caveat and is
  `full`.
- **The leaving-player cleanup** moves spells with a raw `MoveCard` and
  deletes their records itself (`cleanupStackForEliminatedLocked`). It
  emits no zone-change event, so it has no cause to carry.


### 5ae. Amendment, 2026-09-23: a paused window is part of the resolution that opened it

**Issue [#1289](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1289).**
Trackers [#882](https://github.com/krakenhavoc/cmd_and_ctrl/issues/882)
(replacements) and [#879](https://github.com/krakenhavoc/cmd_and_ctrl/issues/879)
(tables that wedge). The state-based-action half is
[ADR 0007 §7's amendment of the same date](0007-stack-foundation.md#7-five-sbas-in-one-loop-with-the-placeholder-creature-exemption).

#### The gap

§5ac made a paused counter placement carry its continuation, and
listed what that did not fix: the resolution bookend swept while the
CR 616 prompt was open. CR 616.1 has the affected player choose the
order *during* the event, and the event is inside a resolving spell or
ability, so the resolution has not finished. CR 704.3 checks nothing
until it has. The sweep killed the fresh 0/0 the placement was for (an
earthbent bare land, a newly created Army), and the tail then ran with
zero.

#### Decision

Every CR 614 window that pauses mid-resolution queues its prompt
through `QueueChoiceForEffect`, so every one of them is stamped
`PendingChoice.midResolution`: the CR 616 ordering prompt, the "may"
optional replacement, the entry payment and entry reveal, and the copy
choice. While one is open the CR 704.3 boundary is held, and the answer
that settles the event runs it (`finishReplacementResumeLocked`, and the
RepEventCounter arm of `applyResolvedReplacementEventLocked`, already end
in `runStateChecksLocked`). A second pause chained from the first answer
(amass's choose-an-Army prompt and then its counter-order prompt) is
queued while the resolution is still open and holds in turn.

Nothing in the pipeline changed. The rule lives in
`game/resolution_pause.go` and applies to every prompt kind a
resolution can raise, not only this family; the replacement windows
are the case that found it.

What is observable on the two boards #1289 named:

- **Earthbend onto a bare land** (Earthshape, Doubling Season, Hardened
  Scales): the land is a 0/0 for the whole of the pause, and the same
  object gets its 7 counters. `TestEarthshapeReadsTheLandAfterAPausedPlacement`
  now uses the bare land; §5ac's version started the land with a counter
  to step around this.
- **Amass with no Army** (Widespread Brutality on the same board): the
  doubled creation makes two 0/0 Armies, both survive to be chosen, the
  chosen one gets its 5 counters and deals 5, and the other dies to
  CR 704.5f once the resolution is over.

#### §5ac's "Not closed here", updated

The first bullet (state-based actions inside a paused resolution) is
closed by this amendment. The other two (#1290, #1291) are unchanged.


### 5af. Amendment, 2026-09-24: a commander paid as a COST is asked before the payment, not during it

> **Narrowed by [ADR 0115](0115-commanders-die.md) (2026-10-04).** Only a
> cost that puts a commander into a hand or a library (a return to hand,
> ninjutsu, Daze's alternative cost, a card put on top of its library)
> is still asked before the payment (CR 903.9b). A commander sacrificed,
> discarded or exiled to pay a cost is paid like any other card and
> offered the command zone afterwards by the CR 903.9a state-based
> action. The paused-card gate (`refusePausedCostCardsLocked`) is
> unchanged; it now fires only for a bounce or a tuck.

**Issue [#1397](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1397).**
Trackers [#882](https://github.com/krakenhavoc/cmd_and_ctrl/issues/882)
(replacements) and [#887](https://github.com/krakenhavoc/cmd_and_ctrl/issues/887)
(mana and costs). Supersedes the commander half of §5g's "the cost site
settles instead of asking" and of
[ADR 0062 Decision 3](0062-abilities-and-special-actions-from-the-hand.md#3-a-cost-settles-now--cr-6012h--cr-6022b--including-for-a-commander).

#### The gap

CR 903.9 gives a commander's OWNER the command zone whenever the
commander would be put into a hand, library, graveyard or exile "from
anywhere". Paying a cost moves cards, and any of them can be a
commander. The engine answered that two incompatible ways:

- **The discard, return and exile payers skipped the question.** Each
  set `zoneRoute.MustSettleNow` for CR 601.2h / 602.2b (costs are one
  indivisible step) and CR 605.3a (a mana ability has no window at all),
  and `mustSettleNow` skips anything that asks. A commander discarded to
  Thrill of Possibility or cycled, returned by ninjutsu or Quirion
  Ranger, exiled to Cadaverous Bloom, Grim Lavamancer, a scavenge or a
  Spirit Guide went to the graveyard, the hand or exile, and its owner
  was never asked. Weaker than printed — and routinely, for ninjutsu,
  whose whole point is returning an attacker, very often a commander.
- **The sacrifice and alternative-cost payers PAUSED half way through
  the payment.** Neither set the bit, so a sacrificed commander (Viscera
  Seer, Ashnod's Altar, Village Rites) or a pitched / returned / escaped
  one opened the ordinary CR 903.9 prompt mid-payment. The ability went
  on the stack, or the mana into the pool, with the commander still
  where it was — and it could be spent AGAIN. A second Ashnod's Altar
  activation naming the same stolen commander was accepted and paid
  while the first prompt was open. Stronger than printed, which is the
  direction the engine never errs in.

#### Decision

**Ask first, then pay.** Every announcement that moves cards as a cost —
`ActivateCatalogAbility`, `CastSpell`, `ActivateManaAbility` — validates
its whole payload, then passes the one gate
`askCostCommanderLocked` (`cost_commander_choice.go`) before anything is
paid. The gate is handed every card the payment is about to move: the
sacrifices, the returns, the discards, the exiles, an alternative cost's
card(s), and the source itself when the cost moves it (sacrifice-this,
discard-this, exile-this).

- If one is a commander whose owner has not answered, the announcement
  is **parked**: nothing is tapped, spent, moved or put on the stack,
  and a CR 903.9 prompt is queued to the card's **owner** — the
  opponent, when the commander was stolen.
- The owner's answer **re-makes the whole announcement** with the answer
  attached (`params.commanderAnswers`, unexported on all three params
  types so no payload can answer for somebody else's commander). A
  payment that moves two commanders asks twice, one card per prompt,
  the first answer riding into the second.
- The payment that follows is the ordinary indivisible one. The discard,
  return and exile moves keep `MustSettleNow`; the sacrifice and
  alternative-cost moves keep the posture they had. *(Superseded for
  non-commander replacement questions by §5ag.)* Each commander's
  move carries its owner's answer on `zoneRoute.commanderAnswer` onto
  `ReplacementEvent.commanderAnswer`, and the gather reads it: a "no"
  keeps the CR 903.9 built-in from being gathered; a "yes" gathers it as
  a MANDATORY replacement for that one event, so a settle-now event
  applies it rather than skipping it as a question, in the ordinary
  CR 616 company of any other replacement (Rest in Peace still meets it,
  and the command zone still wins because the owner chose it).

**Why this is the rules-correct direction, not a default.** The two
alternatives were a documented default (the old skip — weaker than
printed and invisible to the player, so rejected) and a genuine
mid-payment pause with a continuation. The continuation machinery can
pause a *move* — the sacrifice path proved it — but the pause is the
problem: it leaves a committed card in its old zone, available, while
the question is open, and there is no cheap way to make "this card is
already spent" true of every entry point that could reach it. Asking
first has none of that. Nothing between the answer and the payment can
change what the payment is, because the payment is re-validated from
scratch when the announcement is re-made; if the payer spent the card,
the mana or the source on something else meanwhile, the re-run is
refused and nothing is paid. The owner's decision is the same decision
paper asks for — where does this card go — made at the moment paper
would make it known: when the payer names it.

**The question is the existing `optional_replacement` prompt.** No new
kind, so the client modal, the legal enumerator (yes / no) and the bot
heuristic answer it unchanged, and it blocks the table like every
CR 614.10 prompt. `ResolveOptionalReplacement` tells it apart by the
frame it carries (`PendingChoice.costCommanderResume`) and routes the
answer to `resolveCostCommanderChoiceLocked`. The frame is immutable and
captures its arguments by value, so the undo snapshot shares it safely
and a rewind into the open prompt replays the same announcement with
either answer; the persisted snapshot drops it and counts it in the
continuation census, as every other resume frame is.

**A refused re-run goes back only to the payer.** When the payer is the
one answering, the refusal is returned to them (they can act on it).
When the owner is an opponent, the answer is accepted and the refusal
is logged as an `EventEffectError` — an opponent is not handed
"insufficient mana" for someone else's ability. An owner who has left
the game (CR 800.4a) is not asked; their commander is recorded as a
decline and the payment goes ahead.

#### What it costs, stated

- **The payer's intent is visible early.** The owner sees "Atraxa is
  paying Viscera Seer's cost" before the payment exists. In paper the
  payer names the card and the owner answers at once, so this is the
  same information at the same moment.
- **An unpayable announcement can still ask.** The gate runs after
  validation and before the mana is spent, so a CR 602 activation whose
  mana turns out to be short asks its question and is then refused on
  the re-run. The mana ability path checks its mana before the gate and
  does not have this.
- **The payer keeps priority while the owner decides.** The engine does
  not refuse the payer's other actions (it never has, for any prompt);
  whatever they do is simply in the past when the announcement is
  re-made, which is re-validated against it.

#### Not closed here

- **The auto-tapper's cost moves.** A mana source the auto-tapper cracks
  (a Treasure's sacrifice, a Spirit Guide's exile from hand) is paid
  with no answers, i.e. unasked, inside a cast. No commander carries
  such a self-costed mana ability, so this is recorded rather than
  built.
- **Other questions on a sacrifice or alternative-cost move.** Those two
  payers still do not set `MustSettleNow`, so a CR 616 ordering between
  two OTHER replacements on a sacrificed permanent can still pause the
  payment half way, with the double-spend exposure described above.
  The commander no longer does. Filed as
  [#1420](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1420).
  **Closed by §5ag.**

### 5ag. Amendment, 2026-09-24: every cost move settles its replacement window before the announcement commits

**Issue [#1420](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1420).**
Trackers [#882](https://github.com/krakenhavoc/cmd_and_ctrl/issues/882)
(replacements) and [#887](https://github.com/krakenhavoc/cmd_and_ctrl/issues/887)
(mana and costs). Closes §5af's remaining non-commander replacement
question.

#### Decision

The sacrifice and alternative-cost card payers set
`zoneRoute.MustSettleNow`, matching every other card moved to pay a cost.
The battlefield-exit bridge carries that bit from the sacrifice route to
its `ReplacementEvent`; the alternative-cost payer sets it on each exile,
return or escape route directly.

This is the existing CR 601.2h / 602.2b policy, not a new default. A cost is
one indivisible payment step: it cannot leave a spell or ability on the
stack while a CR 616 ordering prompt holds the paying card in its old zone.
When multiple mandatory replacements apply, their gathered order stands
and the apply-loop re-gathers after each one, as every other settle-now
cost already does. A replacement that asks its own optional question is
skipped in the weaker direction under §5b's existing rule. CR 903.9 is
unchanged: §5af asks the commander's owner before payment and carries that
answer onto the settle-now move.

Ordinary effect-driven and manual sacrifices remain prompt-capable. Only
the `sacrificeAnsweredLocked` cost path sets the bit; the shared
`sacrificePermanentLocked` effect path does not.

#### Proof

`cost_payment_settle_test.go` opens two genuinely different mandatory
replacement effects over each of the two formerly pausing routes:

- an activated ability paid by sacrificing a creature settles the move,
  creates one stack item, queues no ordering prompt, and cannot spend that
  creature again;
- a spell paid by pitching a card to an alternative cost settles the move
  before returning from `CastSpell`, with the spell on the stack and no
  ordering prompt.

No wire or client shape changes.

#### Addendum, 2026-09-24: a card an EFFECT has paused cannot pay ([#1445](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1445))

Asking first closed the double spend for a card a COST moves. An effect
still pauses. A commander that Doom Blade destroys, that Bojuka Bog exiles
out of a graveyard, or that Mind Rot discards waits where it is while its
owner answers. Before this addendum, any cost could name it in that
window. Ashnod's Altar would sacrifice the destroyed commander for
{C}{C}, and the destroy's own prompt was then withdrawn as stale, so one
object was both destroyed and spent.

**Decision.** The three announcement sites hand the same `moving` list to
a second gate, `refusePausedCostCardsLocked`, immediately before
`askCostCommanderLocked`. A card whose exit is already paused
(`zoneChangePausedLocked`, the read the SBA sweep has used since #605)
refuses the whole announcement with `ErrChoicePending`. Nothing is paid
and nothing is asked. It is a refusal rather than a park because the
question blocking this payment belongs to someone else and is already on
the table. Once it is answered, the card has gone.

The auto-tapper never passes through those sites, so it asks the same
thing itself. The planner (`gatherTapSources`, `gatherManaZoneSources`)
does not offer a paused source whose ability would sacrifice or exile it.
The executor (`materializePlanLocked` and its hand arm) drops one from a
stale plan.

Tapping a paused permanent (`{T}`, crew, convoke) does not move it and is
not covered. That half is
[#1427](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1427).

#### Addendum, 2026-09-24: nor can a card an effect has paused be TAPPED to pay ([#1427](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1427))

The case above was left open on purpose: a tap cost does not pay the same
cost twice, and the destroy's prompt even survives it, since a tapped card
goes nowhere. But the permanent has already left as far as the rules are
concerned (CR 903.9 is a replacement, instantaneous in paper; the prompt
is only the engine asking the owner). A destroyed commander Birds of
Paradise tapping for {G} while its owner decides is mana from an object
that is gone, and crewing or convoking with it is the same use after
spend.

**Decision.** Refuse it, through the same gate. `refusePausedCostCardsLocked`
now takes two lists, `moving` and `tapping`, and refuses on either. They
stay apart because only `moving` goes on to `askCostCommanderLocked`:
tapping a live commander asks nothing. The `tapping` list is:

- `ActivateCatalogAbility`: the source for `{T}`, the crew picks, the
  tap-another picks (`TapIDs`) and the waterbend picks.
- `ActivateManaAbility`: the source for `{T}` and the tap-another picks.
- `CastSpell`: the convoke / waterbend picks (`TapIDs`).

The auto-tapper's battlefield planner and executor extend #1445's
sacrifice check to an ability that owes `{T}`, so a paused Birds is
neither planned nor tapped from a stale plan.

The exile-this-off-the-battlefield half of #1427 (a scavenge from the
graveyard, a Spirit Guide from hand) needed nothing further: #1423's
`moving` list already carries the source for `ExileSelf`, so the #1445
gate above refuses it. Re-checked on develop at `4ef62c39`.

#### Addendum, 2026-09-24: nor can a card an effect has paused be CAST, or activate ([#1474](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1474))

Two uses of a paused card were still in neither list.

- **Casting it.** CR 601.2a moves the spell to the stack before any cost
  is paid, so the card being cast is not a cost card and was never in
  `moving`. A commander `ExileCardForEffect` had paused in its owner's
  hand went onto the stack while the exile's prompt was still open. The
  same held for a cast out of the graveyard (Gravecrawler's own text, a
  flashback, a permission) of a commander Bojuka Bog was exiling, and
  for a land play of either.
- **Activating one of its abilities** through a component that neither
  moves nor taps it: removing a counter from it, putting a -1/-1 counter
  on it, a loyalty cost, or no cost at all. Naming it as ANOTHER
  permanent's counter-removal source (Heart of Kiran's "remove a loyalty
  counter from a planeswalker you control") was the same hole one step
  removed.

**Decision.** Refuse both, still through the one gate, and key the
activation half on the SOURCE rather than on one more component list.
The issue offered the choice. The source is the right key because the
object is gone whatever the ability costs: an ability of a paused
permanent is a use of it even when nothing is paid.

- `refusePausedCostCardsLocked` takes any number of lists and gives each
  the same answer. `moving` stays a separate argument because it alone
  goes on to `askCostCommanderLocked`.
- `castSpellLocked` asks the gate about the card itself, right after
  finding it in its source zone and before any other check, so the
  refusal covers every source zone and the land play alike.
- `ActivateCatalogAbility` and `ActivateManaAbility` pass a third list,
  `spending`: the source, plus every permanent the counter-removal
  component names (`counterPayment.cardIDs`). The sandbox
  `ActivateLoyalty` verb asks the gate about the walker.
- The view clears `castable_here` on a card the gate would refuse
  (`castableNow` asks `CardExitPausedForEffect`), so the zone browser
  shows no cast button the engine refuses. The enumerator already agreed:
  the CR 903.9 prompt blocks the table, so it offers no seat anything
  while it is open.

The refusal is `ErrChoicePending` with nothing moved or paid. Once the
owner answers, the card is wherever the answer sent it and is cast from
there as usual (from the command zone, for a commander the owner kept).

### 5ah. Amendment, 2026-09-29: a redirected library destination can ask for a shuffle

*Amendment, 2026-09-29, branch `fix/shuffle-after-replacement-1735`.
Relates to [#1735](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1735).*

§2's `NewZone` lets a `Replace` redirect a move's destination — Library
of Leng's hand → top-of-library, Stone of Erech's graveyard → exile,
Blightsteel Colossus's graveyard → library. What none of them could say
is HOW the card lands there. Library of Leng means it, literally, on
top; Blightsteel Colossus's printed text is "shuffle it into its
owner's library instead," and the engine had no way to tell the two
apart. Before this amendment Blightsteel shipped as a declared caveat:
the card landed on top of its own library, a real information leak —
every player at the table knows the top card — that "reveal" does not
excuse, because the printed card reveals WHICH card, never WHERE it
ends up. The Eldrazi titans' own graveyard clause turned out NOT to be
the same shape on inspection (closing note below) and is untouched by
this amendment.

**1. `ShuffleDestinationLibrary` is a bool on the event, set by the
same `Replace` that rewrites `NewZone`.** Declared, not derived, for
the same reason `Destruction` and `Mill` are (§5d, §5s): nothing about
a library destination says whether the printed text placed the card or
shuffled it, and guessing wrong is either a Library of Leng discard
that shuffles when it should sit on top, or a Blightsteel that stays
on top when it should shuffle. It rides `ReplacementEvent`
(`replacements.go`), next to `NewZone`/`NewZoneOwner`, because it is
consumed exactly once, by whichever of the two exit primitives
actually performs the landing.

**2. Consumed at the landing, not at the redirect — the two places a
replaced move actually happens.** `Replace` runs before anything
moves; the shuffle has to run after, once the card is actually IN a
library, or a further replacement (or a redirect to a missing player)
could still send it somewhere else. Two functions perform every
replaced move's physical landing — `executeBattlefieldLeaveLocked`
(a battlefield exit: destroy, sacrifice, an SBA) and
`executeZoneRouteLocked` (every other exit: discard, mill, exile,
bounce, tuck, counter, `zone_route.go`) — and both now read the flag
off the settled event and call `ShuffleLibraryForEffect` on whichever
player's library the card landed in, never on a destination the window
redirected elsewhere. `executeBattlefieldLeaveLocked` grew a
`shuffleAfter bool` parameter rather than reading the flag off an
event, because its signature already outlives the `*ReplacementEvent`
that produced it (`finishBattlefieldLeaveLocked` calls it with the
settled `dest`/`destOwner` apart from `ev`); every other caller (the
two `leave_game.go` cleanup sweeps) passes `false`.

**3. A redirect back into the SAME library the card started in is
still a shuffle, not a no-op.** `executeZoneRouteLocked` already
special-cases `dstZone == src` as nothing-to-do — a card whose
redirected destination is the exact zone it is already in never runs
`MoveCard`. That is correct for a placement (Library of Leng redirects
hand → library, never triggering this case), but it is exactly the
shape a MILLED Blightsteel takes: the card is already in its owner's
library (that is where a mill reads it from), so the redirected
`NewZone == ZoneLibrary` resolves to the very `*Zone` it started in,
and the pre-existing early return skipped the card entirely — leaving
a milled Blightsteel exactly on top, un-shuffled, silently not milled.
`ShuffleDestinationLibrary` is now checked inside that branch too: no
move is needed (there is nowhere to move it FROM), but the shuffle
still runs, because "shuffle it into its own library" is true even
when the library in question is the one the card never left.

**4. `ShuffleLibraryForEffect` already did the information-theoretic
work; this only had to call it in the right place.** It shuffles with
the game's own RNG stream and clears every card's Known-by in that
library (#1335) — the "reveal it, then it's hidden again" contract —
so no extra plumbing was needed for the knowledge side once the hook
existed. It also emits `EventSearchLibrary` with `Label: "shuffle"`,
which is what a test (or a future Storm-Kiln-Artist-style payoff)
reads to confirm a shuffle actually ran, as distinct from a card that
merely ended up in the right zone.

**5. A discard is its own `ReplacementEventKind` (§5g), and a catalog
card that wants "from anywhere" has to say so twice.** Blightsteel's
`AppliesTo` checked only `RepEventMove`, and §5g's closing note flagged
why that was survivable at the time: "every `RepEventMove` watcher in
the catalog gates on `OldZone == ZoneBattlefield` or
`NewZone == ZoneBattlefield`," so nothing in the catalog cared that a
discard is `RepEventDiscard` under a different `Watches` key
(`EventDiscardCard`, not `EventZoneMove`) rather than a special case of
the ordinary move. Blightsteel is the first catalog card whose
`AppliesTo` genuinely means "from anywhere" including a discard, and it
now declares both keys and checks `ev.Kind == RepEventMove ||
ev.Kind == RepEventDiscard` — the same pair `isExitMove` already
names internally for the engine's own exit bookkeeping, now spelled
out because a card file cannot call an unexported helper. The next
"from a graveyard/hand/anywhere" catalog card should do the same
rather than rediscover the gap.

**Closing note: the Eldrazi titans are not this card's shape.**
Ulamog, the Infinite Gyre; Kozilek, Butcher of Truth; and Emrakul, the
Aeons Torn all print "When ~ is put into a graveyard from anywhere,
its owner shuffles THEIR GRAVEYARD into their library" — a triggered
ability that shuffles the whole graveyard, fired AFTER the titan has
actually settled into it, not a replacement that redirects the titan's
own destination before it lands. It reads as the same clause at a
glance and is a different mechanic: no `ReplacementEffect` is
involved, the titan really does go to the graveyard (and could be
brought back by a graveyard-recursion effect an instant before the
trigger resolves), and the payoff is "shuffle everything a player's
graveyard holds," not "shuffle this one card in." None of the three
are catalogued today, and none is a one-file addition regardless: each
also prints Annihilator (CR 702.86), which the engine does not
implement, and a cast trigger of its own (destroy a permanent /
draw four / take an extra turn). Cataloguing any of them without
Annihilator would ship a titan strictly weaker than printed in one
respect and require the shuffle-the-graveyard trigger this amendment
does not build; cataloguing one WITH a hand-rolled Annihilator would be
new engine machinery disguised as a card file, which is a seam of its
own and out of scope here. Filed for the record rather than as a
tracked follow-up: the graveyard-shuffle trigger is straightforward
whenever a titan is chosen for the catalog, and Annihilator is the
actual gate.

### 5ai. Amendment, 2026-10-01: a card-set pick is a RUN too — every player chooses from their own look

*Amendment, 2026-10-01, branch `feat/1743-explore-the-vastlands`.
Closes item 3 of [#1743](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1743).*

Explore the Vastlands (the back face of Wandering Archaic) prints:
"Each player looks at the top five cards of their library and may
reveal a land card and/or an instant or sorcery card from among them.
Each player puts the cards they revealed this way into their hand and
the rest on the bottom of their library in a random order. Each player
gains 3 life." Two things in that sentence had no shape. Every "look
at the top N" primitive was ONE player choosing at most one card
against ONE predicate (`effects.TakeFromLibraryToHand`, Horn of the
Mark), and nothing could ask that question of every player as one
instruction, with the rest of the card waiting for all of them.

**1. The fan-out is §5x's run, with choose_cards as the leg.** §5y
already made the discard leg a `choose_cards` prompt with a run link;
what no caller could do was hand the run an ARBITRARY choose_cards
question per seat, because the link (`ChooseCardsPrompt.promptRun`) is
unexported on purpose. `Game.ChooseCardsRunThenForEffect(legs, then)`
(`server/internal/game/choose_cards_run.go`) is that entry point: one
leg per seat, each an ordinary `ChooseCardsPrompt` with its own chooser,
candidates, bounds, zone re-check and `Validate`, and `then` handed
`PromptedPicks` once, after the last leg settles. Everything about
answering a leg is `choose_cards`' own and unchanged —
`checkChooseCardsPicksLocked`, `ChooseCardsPickLegalLocked`, the
non-chooser redaction, the candidate prunes, the departure row
(`dropDefault` already settles a run leg through the link, §5y) and the
deep copy an undo needs (`clonePromptRuns`). A leg with no candidates
is not asked and has no entry: "you may choose" over nothing is not a
question.

**2. Order: queued APNAP, answered in any order, acted on together.**
CR 101.4 has the active player choose first and the actions happen
simultaneously; CR 101.4a lets a choice of cards in a hidden zone stay
face down as it is made. So the legs go up together, in APNAP order,
and no seat learns another's answer until the run's continuation acts
on all of them. Sequential prompts would cost three players a wait for
no information they are entitled to. A card whose choices are PUBLIC
as they are made (Selective Obliteration's colour) still asks one seat
at a time, and is not this door.

**3. Two predicates, one look, one prompt: `TakeSlot`.** "A land card
and/or an instant or sorcery card" is not two prompts — it is one
`choose_cards` question over every card that fits ANY slot, with a rule
about the picked SET: each card fills one slot it matches, no slot over
its `Max`, no card in two. `TakeFromLibraryToHand.Slots` carries it; the
rule is a maximum bipartite matching (`takeSlotRule.fill`), riding the
prompt's existing `Validate`, with which slots each candidate fits
frozen when the prompt is asked (`Validate` is handed no `*Game`, and a
card's characteristics in a library do not move under an open prompt).
Two consequences are deliberate:

- **The ceiling is what the slots can hold out of the ACTUAL
  candidates**, not the sum of the slots. Three lands and no spell is
  "up to one", so the client's own `choose_max` stops a second land
  before the server has to refuse it; and a mandatory slotted clause
  gets that same number as its floor, so it can never queue a prompt
  no set satisfies (the #544 wedge).
- **A card matching both slots fills one.** An artifact creature under
  "a creature card and/or an artifact card" may go in either slot, so
  it plus a plain creature is legal and two plain creatures are not.

The wire does not change: it is a `choose_cards` prompt with a set
rule, which the client already answers and whose refusal it already
shows inline (#624). `internal/legal` needed nothing — every set it
offers goes through `ChooseCardsPickLegalLocked`, which is the slot
rule.

**4. The card side is `effects.EachPlayerTakesFromLibrary`.** Each
player LOOKS at their own N (only they become a knower) and is asked
exactly the question `TakeFromLibraryToHand` would ask them alone — the
same `ask`, split out of `Apply` for it. When the run settles, every
player's picks are revealed (all of them before any card moves, which
is CR 101.4's "then the actions happen simultaneously"), then each
player's picks move to hand and that player's own `Take.Then` runs —
`TakeRestOnBottomInRandomOrder`, on that player's own `random_order`
stream, clearing every knower so the look leaks no library order —
with the next player's move chained from inside that continuation so a
commander's CR 903.9 pause is not overtaken. The fan-out's own `Then`
runs last, once: "each player gains 3 life".

**Not closed here.** "Each player REVEALS the top N" (a public look)
would be the same fan-out with `RevealTopOfLibraryForEffect` in place
of the look; no card in the catalog's gap needs it yet, so the field
was not added.

### 5aj. Amendment, 2026-10-15: an effect ID names an object, not a slot

*Amendment, 2026-10-15, branch `fix/3482-stable-replacement-ids`, #3482.*

A catalog replacement's `ReplacementEffectID` packed its source's
battlefield index, and a dredge offer's packed its graveyard index.
Both outlive a pause: §4's once-per-event marks, §5's prompt IDs, an
expanded draw's inherited history and a damage instance's remembered
redirection order hold them while a prompt is open. A permanent earlier
on the battlefield leaving in that time renumbered every later effect,
so an applied Rhox Faithmender was gathered again under its new number
and doubled the same gain twice.

The IDs now pack a per-game **object serial** in place of the index
(`replacement_serials.go`). It is handed out the first time a gather
sees the object, keyed by instance ID and `Card.ObjectEpoch`
(CR 400.7), and never reused. So an ID follows its object wherever the
zone's slice puts it, an object that has left names nothing rather than
its neighbour, and a card that comes back is a new object with a new
ID. The registry is not in the snapshot (a game paused on a replacement
prompt is never a restore point); `Clone` and `RestoreFrom` copy it,
so an undo into an open prompt replays against the same IDs. A gather
under a read lock (the auto-tap planner's mana preview) hands an
unseen object a provisional serial instead of writing the registry.

A gathered catalog effect also records its source object, because its
`source` pointer is into the battlefield slice and shifts the same way.
The CR 616 order answer and the "may" answer find the source again by
that object before applying it, and drop the effect if its source has
left.

### 5ak. Amendment, 2026-10-16: an entry names the ability that made it

*Amendment, 2026-10-16, branch `feat/3933-kodama-entry-provenance`, #3933.*

Kodama of the East Tree: "Whenever another permanent you control enters,
if it wasn't put onto the battlefield with this ability, you may put a
permanent card with equal or lesser mana value from your hand onto the
battlefield." The intervening "if" (CR 603.4) needs to know which ability
put a permanent onto the battlefield, and no entry event said. Without it
one Kodama chains off its own puts until the hand is empty.

**Decision.** §5ad's inference, on the entry: an effect entry runs while
the item that made it is resolving, and `Game.resolving` names that item
through every paused continuation of its resolution (Kodama's put waits
on a prompt). So the entry's `EventETB` is stamped at the one place every
entry announces itself (`announceEntryLocked`,
`stampEntryProvenanceLocked` in `game/entry_provenance.go`), never by its
~40 callers, with two new fields: `CauseSource` (the item's
`SourceObject`, CR 400.7) and `CauseAbility` (its catalog row,
`Params.Ability`, ADR 0041 P9). Both are pointers with `omitempty`, so
the change is additive within the snapshot version and no fixture moves.
§5ad's `Cause` fields stay empty on an `EventETB`, as they always were:
frozen fixtures hold those zero values. It is stamped only while the resolution is
open (`resolutionOpen`), never in the window after it finished where
`Game.resolving` is stale and a land may be played, and never on a spell
resolving into a permanent, which nothing "put" there.

`TriggeredAbility.NotPutByThisAbility` is the condition: an `EventETB`
whose `CauseSource` is this trigger's source object and whose
`CauseAbility` is this trigger's own row
(`TriggeredAbilityRef`) does not trigger it (`harvestMatchLocked`).
Object and row together are "this ability": a Kodama that left and came
back is a new object with a new ability, and a second Kodama's put
triggers the first, as printed. The cause is fixed with the event, so the
CR 603.4 check as the ability resolves always agrees with the one as it
triggered; there is nothing to re-read. `effects.Register` refuses the
flag off an `EventETB` row with a declared Effect, since only such a row
has an identity to compare.

**Limits, declared.** A restore point taken while an ability is paused
mid-put does not carry `Game.resolving`, so an entry finished after the
restore names no ability and could trigger its maker once more. An ability
copy (CR 707.10) carries its original's row, so it counts as the same
ability; no card in the catalog copies a Kodama trigger.

### 6. Six pipeline integration points (five mutations + step transition)

The core five mutations named in the sprint plan are the rules-
visible event emitters:

| Function | File:Line | Kind |
|---|---|---|
| `drawCardLocked` | `mutations.go:114` | `RepEventDraw` |
| `MoveCardByIDAsCommander` | `mutations.go:1777` | `RepEventMove` |
| `ChangePlayerLife` | `mutations.go:2772` | `RepEventLife` |
| `MarkDamage` (+ new `MarkCombatDamage` wrapper) | `mutations.go:1460` | `RepEventDamage` |
| `AddCounter` | `mutations.go:2797` | `RepEventCounter` |

A sixth integration point — `runStepEntryHooksLocked`
(`game.go:503`) — fires `RepEventStepTransition` at the top of the
step-entry path so Stasis can cancel `StepUntap`. Step advance does
not emit a wire `Event` today; the new kind is engine-internal only
and the apply-loop short-circuits on the cancel path (replacements
for skip-step are order-irrelevant).

Parallel hooks in the `effect_api.go` `*ForEffect` helpers
(`AddCounterForEffect`, `ChangePlayerLifeForEffect`,
`DealDamageToCreatureForEffect`, `DealDamageToPlayerForEffect`)
route catalog-effect-driven mutations through replacements too, so
Doubling Season works whether a counter lands via the public action
or via an effect's primitive.

### 7. `enterBattlefieldLocked` shared helper

*Partly delivered 2026-09-18 by
[ADR 0061](0061-token-creation-and-discard-are-replaceable-events.md)
(#762): TOKEN creation is the entry site this section promised and
never got. A created token now runs
`enterBattlefieldThroughPipelineLocked` and `executeEntryToBattlefieldLocked`
— the same entry primitive and the same finisher a library search, an
exile return and a reanimation run (#478) — so
enters-tapped, enters-with-counters, CR 614.12 self-replacement and
`fireETBHookLocked` all reach a token. Token creation itself also
became its own replacement event (`RepEventCreateTokens`), which this
section did not anticipate.*

All battlefield-entry sites (`mutations.go:364`, `:780`, `:1828`,
plus `SearchLibraryForEffect`'s battlefield branch) consolidate
into one helper. Required so the `RepEventMove.EntersTapped` and
`EntersWithCounters` replacements fire uniformly from every entry —
cast resolution, admin direct-drop, commander-zone rewrite, land
fetch, token creation. Refactoring blast radius is the riskiest
leg of sub-PR 2; factored into its own commit with explicit
regression tests.

### 8. S13.1 commander-zone replacement refactored into a built-in

Today the commander-zone rewrite lives inline in
`MoveCardByIDAsCommander` via `applyCommanderZoneReplacementLocked`
(`mutations.go:1833`). After S17 it is one built-in
`ReplacementEffect` in `builtin_replacements.go`, registered at
`NewGame` alongside S16's `layerVersionBump` listener.
`AppliesTo` gates on `ev.asCommanderMove && card.IsCommander &&
NewZone ∈ {graveyard, exile, hand, library}`; `Replace` rewrites
`NewZone = ZoneCommand`. The bespoke function is deleted; existing
`mutations_test.go` commander-zone tests must still pass unchanged.

**Why built-in, not a catalog entry:** it's a rules-engine
replacement (CR 903.9), not a card-defined one. Registering it
through the catalog would require a synthetic oracle ID per
commander. Built-in is the right shape.

### 9. Enters-tapped for fetched lands uses a primitive flag, not the pipeline

Cultivate, Path to Exile, and Solemn Simulacrum fetch lands to the
battlefield. Their S14 simplification ("enters untapped") predated
the replacement pipeline; the obvious S17 path is to declare each
card with an enters-tapped replacement. That's heavier than the
text warrants — Cultivate's "tapped" is hard-coded for the card,
not a general effect that watches other moves.

Decision: add `TappedOnEntry bool` to the `SearchLibrary` primitive
(`server/internal/cards/effects/primitives.go`) + parallel flag on
`SearchLibraryForEffect`. Set `Tapped = true` after push. Simpler,
matches the card text, and doesn't grow the generic replacement
surface.

Kismet — "creatures, artifacts, and lands opponents control enter
the battlefield tapped" — stays in the generic replacement path
because it watches arbitrary other moves.

### 10. Library of Leng scope limited to cleanup-step discard

**Withdrawn 2026-09-16: this section misstates both the card and the
rules. Read [§10a](#10a-amendment-2026-09-16-10-misread-the-card-and-the-rules) instead —
and then [ADR 0061](0061-token-creation-and-discard-are-replaceable-events.md),
which is where the work §10a described landed: a discard is its own
replacement event (`RepEventDiscard`) carrying the cause (effect, cost
or cleanup) the rules actually distinguish, and Library of Leng is an
ordinary catalog card on it.**
The original text stays below as the record of what was decided.

> CR 701.8a/c distinguishes voluntary vs involuntary discard. Library
> of Leng's "top or bottom of library instead" only replaces
> voluntary discards. Threading `IsVoluntary` through every discard
> caller (cleanup, Mind Rot, Liliana's Caress, cast-trigger
> discard-to-draw) is out of scope for this sprint.
>
> Decision: S17 ships Library of Leng wired into the cleanup-step
> discard path only (where voluntariness is implicit). An
> involuntary-discard follow-up issue tracks the gap; proper CR
> 701.8a/c detection lands when a second voluntary-discard
> replacement enters the catalog.

### 10a. Amendment, 2026-09-16: §10 misread the card and the rules

*Amendment, 2026-09-16, branch `docs/discard-rules-library-of-leng`.
Closes [#160](https://github.com/krakenhavoc/cmd_and_ctrl/issues/160)
as not planned. The work moves to
[#650](https://github.com/krakenhavoc/cmd_and_ctrl/issues/650) and
[#651](https://github.com/krakenhavoc/cmd_and_ctrl/issues/651).*

Nothing §10 describes ever shipped. Library of Leng was dropped from
S17 (see Consequences), it is still not in the catalog (batch 28,
[#390](https://github.com/krakenhavoc/cmd_and_ctrl/issues/390), skipped
it), and `IsVoluntary` was never added. The problem is that the
follow-up §10 created (#160) planned the wrong work.

**What the card says.** Oracle text: "You have no maximum hand size.
If an effect causes you to discard a card, discard it, but you may put
it on top of your library instead of into your graveyard."

- **What matters is effect, cost or game rule, not voluntary or
  involuntary.** The rules have no such thing as a voluntary discard,
  and the discard keyword action §10 cites doesn't say otherwise. An
  effect is what a spell or ability does (CR 609.1). A cost is
  something a player pays (CR 118.1). The cleanup hand-size discard is
  a turn-based action (CR 514.1, 703.1). Leng replaces only a discard
  caused by an effect. From the Gatherer rulings (2004-10-04): "You
  can't use the Library of Leng ability to place a discarded card on
  top of your library when you discard a card as a cost, because costs
  aren't effects."
- **It applies to Mind Rot**, which §10 listed as a discard Leng must
  not replace. The same rulings: "The ability applies any time a spell
  or ability has you discard as part of its effect. It does not matter
  if you or your opponent control the spell or ability." Looting
  ("draw, then discard") is also an effect discard.
- **It never applies to the cleanup discard**, which is the one path
  §10 wired it to. That discard is a turn-based action (CR 514.1,
  703.1), not an effect. Leng usually removes your maximum hand size
  (CR 402.2), but a later hand-size effect can set one again: hand-size
  effects apply in timestamp order, so Null Profusion entering after
  Leng makes your maximum hand size two (ruling, 2009-10-01). You can
  still owe a cleanup discard then, and Leng doesn't replace it.
- **The card goes on top of the library, not "top or bottom".** The
  replacement is a "may", which fits the existing
  `optional_replacement` prompt. When one effect discards several
  cards, the player decides for each card and chooses the order of
  the ones that go to the library (ruling). A card put there isn't
  revealed unless the discarding effect says so.
- **Some discards during resolution are costs.** In "[do X]. If you
  do, …" and "… unless [a player does X]", X is a cost paid while the
  spell or ability resolves (CR 118.12, 118.12a). So a discard that
  happens during resolution isn't automatically an effect discard.
  Thirst for Knowledge's "unless you discard an artifact card" branch
  is a cost, and Leng doesn't apply to it.
- The wording #160 quoted as Leng's ("if a spell or ability an
  opponent controls causes you to discard") belongs to Obstinate
  Baloth, Loxodon Smiter, Wilt-Leaf Liege and Dodecapod.

**What the engine has to know about each discard** is its cause
(effect, cost or turn-based action), the source, and who controls the
source. Leng needs the cause. The Obstinate Baloth family also needs
the controller. Madness (CR 702.35a) needs neither, because it
replaces every discard. Rest in Peace needs no cause either, but all
of these need discards to go through the replacement window first.

**None of it can be written today, because no discard reaches the
CR 614 window.** All four places that discard call
`MoveCard(hand, graveyard)` directly and then emit `EventDiscardCard`
without a `Source` (develop at `7c1ae9b`):

| site | what discards there |
|---|---|
| `game/mutations.go` `DiscardSelection` | the cleanup hand-size discard (CR 514.1) |
| `game/effect_api.go` `discardPicksLocked` | every effect discard the player chooses — Mind Rot, looting (#651 moved these off `DiscardSelection`) |
| `game/effect_api.go` `DiscardRandomForEffect` | random discards |
| `game/additional_cost.go` `payAdditionalCostLocked` | discard as an additional cost to cast a spell |
| `game/pending_choice.go` `PendingChoiceDiscardFromHand` | Thoughtseize-style "you choose, they discard" |

`routeCardToZoneLocked` (`game/zone_route.go`) already opens the
window for mill, countered spells, exile and bounce
([#529](https://github.com/krakenhavoc/cmd_and_ctrl/issues/529)), but
it has no discard flag. Two more graveyard arrivals skip the window
too: a library search that puts the card into a graveyard (Entomb,
`effect_api.go`) and surveil (`ResolveSurveil` in `pending_choice.go`).
So Rest in Peace also needs those two.

**There was also a bug underneath, now fixed (#651).** An effect
discard did not block the game: `DiscardChoiceForEffect` added to
`DiscardPending`, the map the cleanup step uses, nothing read that map
outside cleanup, and entering cleanup reset it to the hand-size count
— so players could pass priority while a Mind Rot discard was still
owed, and at cleanup the discard was lost. An effect's discard is now
a `PendingChoice` (ADR 0010 §10 amendment), so it is owed, gated and
never erased, and it has somewhere stable to pause when the
replacement window arrives. `DiscardPending` is cleanup-only.

**Where the work went.**

- [#650](https://github.com/krakenhavoc/cmd_and_ctrl/issues/650):
  ADR for discard as a replaceable event with a cause. It decides the
  cause taxonomy, a single route for all four sites, the CR 118.12
  cost case, picking random discard sets up front, the CR 903.9 prompt
  on a discarded commander, and what bots answer. It also decides
  whether that lands as another amendment here or as a new ADR.
  Depends on #651. *Partly delivered by #799/#853, see
  [§5g](#5g-amendment-2026-09-17-a-discard-is-an-exit-too): the single
  route, the up-front random set, the CR 903.9 prompt and the cost
  case are done. What #650 still owes is the CAUSE on the event.*
- [#651](https://github.com/krakenhavoc/cmd_and_ctrl/issues/651): bug.
  Effect discards can be passed through and are wiped at cleanup.
- [#657](https://github.com/krakenhavoc/cmd_and_ctrl/issues/657):
  madness, which needs #650's routing but not the cause.
- Library of Leng itself becomes an ordinary catalog card once #650
  lands. It stays on #390's skip list until then.

**Closed 2026-09-18 by
[ADR 0061](0061-token-creation-and-discard-are-replaceable-events.md)
(#650).** The discard route opens `RepEventDiscard`, carrying
`DiscardPlayer`, `DiscardCause` (`"effect"` / `"cost"` / `"cleanup"`)
and the causing `Source`, alongside the move payload it already had.
Library of Leng is in the catalog and reads the cause; madness (#657)
needs only the event and can be written on it; the Obstinate Baloth
family reads the cause plus the controller of `Source`. What ADR 0061
deliberately does NOT close is search-to-graveyard and surveil, so Rest
in Peace is still on #383's skip list.

### 11. Damage prevention hook only, no shield mechanic

Fog ships as a proof-of-concept damage-prevention card: a turn-
scoped replacement cleared at `StepCleanup` that cancels combat
damage. The `MarkCombatDamage(source, target, delta)` wrapper
around `MarkDamage` flags `IsCombatDamage=true` in the
`ReplacementEvent` so combat-only prevention distinguishes cleanly
from spell damage.

Full CR 615 damage-prevention with charges (Shield of the Oversoul,
Story Circle) — a stateful "shield has N uses, tick on apply" —
stays in S30. The S17 turn-scoped `DamagePreventionUntilEndOfTurn`
slice is a scaffold S30 extends, not a full implementation.

### 12. Additive wire protocol — no version bump

`PendingChoiceView.ReplacementOptions` is a new optional field;
pre-S17 clients ignore it. The new `replacement_order` kind only
ships on the wire when an S17 card creates one. No message
version increment; the protocol stays v0 per the existing
conventions.

### 13. Mycosynth Lattice clauses — provisional sub-PR with deferred scope decision

Lattice's "lands tap for any color" + "no land's mana ability adds
non-colorless" clauses were deferred from S16 and slotted for S17.
Both overlap S15 mana-ability machinery. Two paths evaluated in
sub-PR 6:

- **Route through replacement pipeline**: introduce
  `RepEventManaProduced` fired from `ActivateManaAbility` before
  the token drops into the pool. Seventh integration point outside
  the core S17 scope; manageable if cheap.
- **Defer to S18**: hold the clauses. Lattice stays type-adder
  only; the new clauses land in S18 alongside the mana-ability
  rewrite.

Scope decision deferred to sub-PR 6 PR-open time with an explicit
user prompt. Either outcome is tracked (§Consequences below).

**Deferred, then closed 2026-09-22 by
[§5ab](#5ab-amendment-2026-09-22-the-last-two-amount-replacements--mana-produced-and-cards-drawn)
(#1222).** S17 held the clauses; the event landed seventeen sprints later
as `RepEventProduceMana`, and by then there were FOUR production sites
rather than the one this section imagined — which is why the deferral was
right. Mycosynth Lattice's own two clauses are still not written: "lands
tap for any color" is a layer-4 grant on the mana ability rather than a
replacement of the amount, and "no land's mana ability adds non-colorless"
is a COLOUR rewrite, which decision 1 of §5ab deliberately does not offer
the catalog.

## Out of scope (explicit deferrals)

- **Aura / Equipment attachment infrastructure** (Mind Control) →
  **S24** [#76](https://github.com/krakenhavoc/cmd_and_ctrl/issues/76). The S16 doc bundled this into S17; re-homed to
  S24 because aura attachment + combat-state coupling fits
  S24's equipment/aura scope more naturally.
- **Cost-replacement effects** (Trinisphere / Thalia / Spellshift /
  Kambal) → **S28** [#93](https://github.com/krakenhavoc/cmd_and_ctrl/issues/93). The S17 pipeline hooks touch
  event-path mutations; cost replacement touches the S15 cost-
  computation engine. Separate architectural surface.
- **Damage prevention shields with charges** (CR 615) → **S30**
  [#95](https://github.com/krakenhavoc/cmd_and_ctrl/issues/95). Fog
  in S17 is atomic cancel; stateful shields are a different shape.
- **Dependency detection** (CR 613.8) + Layer 1 copy effects →
  **S16.5** layer-system follow-ups. Not blocking for replacements.
- ~~**Library of Leng voluntary-vs-involuntary discard precision** —
  S17 ships cleanup-path only; proper CR 701.8a/c detection
  tracked as a follow-up issue.~~ Withdrawn 2026-09-16: the premise
  was wrong, see §10a. Tracked now as
  [#650](https://github.com/krakenhavoc/cmd_and_ctrl/issues/650) and
  [#651](https://github.com/krakenhavoc/cmd_and_ctrl/issues/651).
- **Non-self repeat replacements** — if a future card needs
  "replace the event again" behavior beyond CR 614/616, flag for
  rules review.

## Consequences (as shipped 2026-04-23)

- **9 catalog entries ship**: six new cards (Doubling Season,
  Hardened Scales, Branching Evolution, Stasis, Kismet, Fog) plus
  three S14 finishers (Cultivate / Path to Exile / Solemn Simulacrum)
  that now set `SearchLibrary.TappedOnEntry`. Hangarback Walker,
  Champion of Lambholt, Library of Leng, and the Mycosynth Lattice
  clauses deferred — see Out of Scope below. (Library of Leng is
  still not in the catalog as of 2026-09-16; see §10a.)
- **Seventh catalog hook** `CatalogReplacements` joins the
  S14/S15/S16 six.
- **`Spec.Replacements []game.ReplacementEffect`** new field on the
  catalog spec; parallel to `Static`.
- **Two new PendingChoiceKinds**: `replacement_order` (CR 616
  multi-effect ordering) + `optional_replacement` (a "may" yes/no).
  Each has a resume method (`ResolveReplacementOrder`,
  `ResolveOptionalReplacement`) and a dispatcher leg. Wire
  projection adds `ReplacementOptions`.
- **`ReplacementEffect.Optional bool`** (sub-PR 6) flags effects
  that need owner opt-in before firing. Used today by the CR 903.9
  commander-zone built-in; future home for "may exile instead" cards.
- **S13.1 commander-zone replacement deleted**; built-in
  replacement takes over AND widened: fires on EVERY commander
  move (spell-driven, SBA-driven, admin-driven) instead of only
  admin-flagged moves. Closes [#164](https://github.com/krakenhavoc/cmd_and_ctrl/issues/164).
- **Battlefield-entry pipeline routing** is inline at each entry
  site (cast resolve, land play, admin move). The planned
  `enterBattlefieldLocked` shared-helper refactor was scoped out
  in favor of targeted per-site calls — less churn, same behavior.
- **`routeBattlefieldCardToOwnerGraveyardLocked` routes through
  the pipeline** so SBA deaths + wrath destroys fire the commander-
  zone replacement. New `executeBattlefieldLeaveLocked` helper
  runs the physical move post-pipeline.
- **`MarkCombatDamage(source, target, delta)`** new wrapper around
  `MarkDamage`; flags `IsCombatDamage=true` for Fog / combat-only
  prevention.
- **`RepEventStepTransition`** engine-only event kind fired at the
  top of `runStepEntryHooksLocked` so Stasis can cancel StepUntap.
  Step advance still does not emit a wire `Event`.
- **`Game.TurnScopedReplacements`** new per-turn replacement slot
  cleared at `StepCleanup`. Fog-class transient effects live here.
- **`SearchLibrary` primitive gains `TappedOnEntry bool`**;
  Cultivate / Path to Exile / Solemn Simulacrum stop shipping the
  "enters untapped" sandbox note.
- **CR 514.1 cleanup-step discard scoped to active player only**
  (sub-PR 6 bug fix). Pre-S17 the check populated `DiscardPending`
  for every seated player; the correct rule is active-player-only.
- **Wire P/T includes counter delta** — `viewOfCard` sources from
  `c.CurrentPower()` / `c.CurrentToughness()` so the on-card P/T
  pip matches the SBA + combat-damage reads. Pre-existing S13.2
  bug surfaced by S17's first counter-placing scenario.
- **Cast-payload retry stash** in `Game.svelte.sendAction` — the
  insufficient-mana "Cast anyway" and "Auto-tap & cast" retries
  now replay the original cast_spell payload (targets, modes, X,
  distribution) instead of hand-rolling a bare payload. Pre-
  existing S15 bug surfaced by a Path to Exile / Swords manual
  test.
- **`CastSpell` target-required guard** rejects cast_spell with
  empty `params.Targets` when the card's `target_mode` is non-
  empty. Turns silent "no effect" resolutions into visible
  `ErrInvalidParam` toasts.
- **Shift+click per-card `+1/+1` counter** in `PlayerPanel.svelte`
  as a debug affordance until the right-click admin context menu
  mini-sprint ([#170](https://github.com/krakenhavoc/cmd_and_ctrl/issues/170)) ships.
- **`CounterPips.svelte` rendering** disambiguated — abbr + count
  as two spans with a tabular-numeric badge (the previous `·`
  separator read as `+` at 10px font).
- **`EventEffectError` logged via `slog.Warn`** at emission time —
  until the client learns to render effect errors as toasts,
  server terminal output is the diagnostic surface.
- **S18** inherits combat-keyword behavior + the Mycosynth Lattice
  "lands tap for any color" + "no mana ability adds non-colorless"
  clauses (re-homed from S17's provisional sub-PR 6).
- **S24** inherits Mind Control + aura attachment infrastructure
  (bundled out of S17 during planning).
- **S28** inherits cost-replacement effects (Trinisphere, Thalia,
  Spellshift, Kambal's life-gain-on-cast).
- **S30** inherits damage-prevention shields with charges, built on
  top of the S17 `MarkCombatDamage` hook + turn-scoped prevention
  pattern.
- **No protocol version bump.** New PendingChoice kinds + wire
  fields are additive; old clients ignore them.

## Decision log (planning round, 2026-04-22)

1. Aura / Mind Control → S24, not S17.
2. Cost-replacement effects → S28.
3. Damage prevention split — S17 ships the hook + Fog; S30 ships
   the shield mechanic with charges.
4. Library of Leng → cleanup-path only; strict voluntariness
   deferred. *Withdrawn 2026-09-16: see §10a.*
5. Mycosynth Lattice clauses → own sub-PR, scope decision deferred
   to PR-open.
6. Enters-tapped for fetched lands → `SearchLibrary.TappedOnEntry`
   primitive flag, not the generic replacement pipeline.
7. Once-per-event tracking applies to all fired replacements, not
   only `SelfReplacement`.
8. No protocol version bump; `replacement_order` is additive.

## Amendment (2026-10-05) — "draw, then …" waits for a paused draw (#2391)

A clause printed after a draw ("draw two cards, then discard two") is
part of the same instruction (CR 608.2c), and since #2388 a draw can
pause on a prompt: a dredge offer, a draw-instead pick or a CR 616
ordering prompt. A statement written after `DrawNForEffect` ran as soon
as the call returned, with the draw unanswered.

`Game.DrawNThenForEffect(player, n, game.DrawThen{...})` is the
continuation form. The rest of the card is DATA, not a closure: a key
into a registry (`game.RegisterDrawThen`, the shape
`RegisterDrawInstead` uses) plus a player, a source card and an int. It
rides `ReplacementEvent.drawThen` through the same resume frame as
`drawTail`, so undo and a mid-pause snapshot replay it, and the closure
census gains no line. It runs once the last draw of the instruction is
done, inline when nothing paused, from the answer when something did,
and also when a draw found the library empty. Effects-side helpers
live in `cards/effects/draw_then.go`; the looters, Faithless Looting,
Frantic Search, Brainstorm, Chart a Course, Anvil of Bogardan, Depth
Defiler, Cephalid Coliseum, Mask of Memory, Malcolm and Teferi, Akosa
of Zhalfir use it. Other "draw, then …" cards whose follow-up is not a
prompt (a life loss, a token) still sequence after the draw and are not
converted here.

## Amendment (2026-10-07) — proliferate is the player's choice (#2525)

CR 701.34a: "Choose any number of permanents and/or players with
counters on them, then give each another counter of each kind already
there." The catalog picked for the player (`BeneficialProliferateChoice`):
everything of yours a counter helps and everything of theirs one hurts.
That is what a player takes nearly every time, and it is not the rule —
a player could not decline a counter ("put another -1/-1 counter on my
own persist creature"), and ten cards carried a caveat saying so.

**1. A prompt, after the window.** `PendingChoiceProliferate` (kind
`proliferate`, `game/proliferate.go`) is a card-set pick: it joins
`isCardSetPickKind`, so the bounds, candidate and duplicate checks, the
enumerator's subset walk, the wire's `options` projection and the
departure table are the card-set picks' own. The player answers with
`{card_ids}`, floor zero. The prompt is queued only once the CR 614
window on the keyword action has settled, so a replacement still
rewrites the COUNT and nothing else.

**2. Each proliferate is its own choice.** `ProliferateChoosingForEffect`
(`keyword_action.go`) is the asking entry point; the settled count of
"proliferate twice" queues one prompt, and the second is built from the
board the first answer left, as in paper. This retires the declared
simplification in `keywordActionTail`. `ProliferateForEffect`, with
explicit lists, is unchanged and queues nothing.

**3. Seats ride in the same list.** `PendingChoice.ChoosePlayers` are the
seats on offer beside `ChooseCards`; a seat is named in `card_ids` by its
player ID. The candidate check accepts either. No second payload field.

**4. A suggestion, not a rule.** `PendingChoice.ChooseSuggested` is the
beneficial pick, moved into the engine
(`Game.ProliferateSuggestionForEffect`; the catalog's
`BeneficialProliferateChoice` is a wrapper). The client pre-selects it,
`legal` always offers it as one whole move and puts its members first in
the pool (so a board past the expansion cap still reaches it), and the
heuristic scores an answer by its overlap with it (+1 a member, -1.5 a
non-member), so the exact suggestion wins and the empty answer wins when
there is none. The model tiers see the same move list. The empty answer is
the AlwaysLegal move.

**5. The rest of the sentence is a continuation.** A prompt pauses the
effect that asked, so "Proliferate. Draw a card." (Steady Progress)
cannot draw on the next line. `Proliferate{Then: …}` and
`ProliferateChoosingForEffect(…, then)` carry it; it runs once every
proliferate has been answered, at once when nothing on the board has a
counter, and on a cancelled action. It is taken off the tail as a value
(earthbend's #1282 shape) so it runs exactly once.

**6. Departure.** `dropDefault` in the departure table: a chooser who
leaves gives no counters, a "proliferate twice" does not ask the departed
seat again, and the rest of the card finishes. Never reassigned.

**7. Cards freed.** The shared caveat ("You don't choose what to
proliferate") came off Staff of Compleation, Karn's Bastion, Contagion
Clasp, Evolution Sage, Flux Channeler, Inexorable Tide, Bloated
Contaminator, Cankerbloom and Mutational Advantage, which are now
`CompletenessFull`; Steady Progress, which declared nothing, is stamped
`CompletenessFull`. Yawgmoth, Thran Physician was already Full and is now
true.

**Not done.** A human answers in the modal grid; the permanents are not
picked on the board the way a battlefield `choose_cards` is
(`isBoardPickedCardSetKind`), because a seat has no card to click there.
The wire's non-chooser view is the same as the chooser's: counters are on
the table.

## Amendment (2026-10-09) — graveyard cards chosen after a sacrifice (#2863)

§5x gave a prompted sacrifice a continuation, and §5x item 6 converted
Rise of the Witch-king and Lich-Knights' Conquest to read the run's
answer. It did not move the OTHER choice those cards make. Both printed
cards return cards from your graveyard that are chosen as the spell
resolves, after the sacrifice; both picked them as targets at cast,
because no card had yet put a graveyard pick inside a continuation.
Victimize sacrificed as a cast cost, from the time before §5x, when a
cost was the only sacrifice with a choice in it. Three caveats followed:
opponents saw the picks and could respond to them; the creature you
sacrificed could never be the card that came back; and Victimize could
not be cast with no creature, and its sacrifice's death triggers
resolved before it did.

**1. The order is the printed order (CR 608.2c).** The sacrifice
happens, the continuation runs once it has landed (§5x item 3), and only
then is the graveyard read. Whatever the sacrifice put there is on
offer. Nothing about this needs a new engine piece: the continuation is
§5x's, and the pick is the existing `choose_cards` prompt with its
`Then`, queued from inside it, with `Zone: ZoneGraveyard` so a card that
leaves while the question is open is refused on submit.

**2. One shape for the catalog.** `effects.ReturnChosenFromGraveyard`
(`cards/effects/graveyard_return_together.go`) is "return N cards of a
kind from your graveyard to the battlefield", chosen when it runs:
`Match` narrows the permanent cards on offer (a token is never one: it
has ceased to exist), `Min` and `Max` bound the pick, `Except`
is "another", and `Tapped` is the printed "tapped". The chosen cards
enter together through `ReturnFromGraveyardTogether` (#1867). With
nothing on offer there is no prompt. A mandatory "that many" with too
few cards takes all of them (CR 608.2: the queue clamps `Min` to the
offer). `Destination` is declared (`battlefield`, #2680's vocabulary),
and the heuristic already scores a pick from its own graveyard as cards
it gets (`valueTakenFromGraveyard`, #2523), so a bot takes the return.
It is not a target: no card is announced at cast, and the spell cannot
fizzle for want of one.

**3. The three cards.**

- **Victimize** keeps its two targets at cast (they ARE targets), and
  its sacrifice is a one-seat `PlayerSacrificesThenForEffect` run on
  resolution. "If you do" is `Sacrificed(controller)`; the targets are
  re-checked then. It can be cast with no creature and does nothing, a
  countered Victimize costs no creature, and the creature's death
  triggers go on the stack after it has resolved. The sacrificed
  creature still cannot be one of the two: the targets were chosen
  before it died, which is the printed card too.
- **Rise of the Witch-king** keeps its APNAP edict
  (`EachPlayerSacrificesThenForEffect`) and its gate. The return is a
  `ReturnChosenFromGraveyard` of any permanent card, floor zero ("you
  may"), ceiling one. "Another" is another than Rise itself, which is on
  the stack as it resolves; the creature you just sacrificed is a legal
  choice.
- **Lich-Knights' Conquest** asks "sacrifice any number of artifacts,
  enchantments, and/or tokens" as ONE own-permanents pick with a floor of
  zero (`ChoosePermanents`, Scapeshift's shape, #1214), sacrifices the
  chosen ones together (`SacrificeAllThenForEffect`), and reads "that
  many" off what really left the battlefield, not off the clicks (§5x's
  rule). Then it asks for exactly that many creature cards. A sacrificed
  artifact creature card is in the graveyard by then and can return; a
  sacrificed creature token cannot. The old form asked one sacrifice
  prompt per targeted card, capped by the targets, which made the
  sacrifice count a consequence of the return rather than the other way
  round.

The printed card's sacrifice is part of the effect, not an additional
cost (the oracle text has no "as an additional cost"), and it stays on
resolution.

**4. What did not change.** No snapshot field, no closure route, no
pending-choice kind, no wire change. An undo across either prompt
replays as every `choose_cards` and run prompt already does, because
the continuation holds the stack item and rebuilds its `Context` from
the live `*Game` (`resumeClause`'s contract).

**5. Cards freed.** Victimize, Rise of the Witch-king and Lich-Knights'
Conquest lose their caveats and are `CompletenessFull`. The roadmap row
`graveyard-choice-after-a-sacrifice` is closed.

**Grapple with the Past (#2941).** Moved to the same helper afterwards.
The mill is a synchronous primitive, so no continuation was needed: the
spell mills, then `ReturnChosenFromGraveyard` (new `ToHand` field; any
creature or land card, Min 0, Max 1) offers the graveyard as it then is.
It has no target clause and is `CompletenessFull`.


## Amendment — 2026-10-12: individual expanded draws and first-draw exceptions (S58, #2033, #2077)

This supersedes §5ab Decisions 4 and 5. An amount replacement such as
Thought Reflection expands one draw into individual descendant draws
(CR 121.2). Before the next replacement is gathered or applied, the
pipeline keeps one draw and carries the remaining descendants as data.
Every descendant inherits its parent's already-applied replacement IDs
(CR 614.5), so two doublers still produce four cards. A replacement that
has not yet applied can affect each descendant independently: Notion
Thief may redirect later cards, and dredge or Underrealm Lich can replace
one card without replacing all of them.

Descendants complete before the original instruction's remaining draws
and registered `DrawThen` continuation (CR 121.6b). Optional and ordering
prompts can pause any descendant; replacement resume cloning deep-copies
the pending draws and their applied-effect lists. The continuation runs
once after the full sequence. Empty-library draws retain the existing
attempted-draw loss marker and manual `DrawCard` error contract.

`Game.DrawnThisStep` counts completed draws, reset when a step begins.
A replaced draw does not consume the first-draw exception. Replacement
and trigger readers are separate because the draw has already happened
when a draw trigger is harvested. Notion Thief, Alhammarret's Archive and
Orcish Bowmasters use these readers; their old all-draw-step caveats are
removed. The tally is copied into undo and schema-v8 snapshots; an older
snapshot reconstructs the current step's count from its event history.

## Amendment 2026-10-13 — a duration grant of "enters with additional counters" (#3172)

An entry replacement that a resolving ability creates for a duration
("until your next turn, each creature you control enters with an additional
+1/+1 counter", Arlinn, the Pack's Hope's +1) cannot live on a permanent, which
may leave, and has no source object to ask. It is a `PlayerStatic` payload
(`CreaturesEnterWithCounters`, kind and count) with an ordinary duration, read
by the built-in `playerEntryCountersReplacement`
(`game/player_entry_counters.go`) on the entry event. The entering card is
found through `LookupCardForEffect`, which also finds a token whose entry
window is open, and the counters go through `ev.AddCounterAtETB`, so they ride
the counter pipeline and a Doubling Season doubles them. The built-in is set
aside by the trigger-independence check (`knownBuiltinReplacementLabels`): it
exists only while a player static does, and any player static already makes the
board opaque to that check.

## Amendment — 2026-10-13: a replacement can leave a counter on the card it exiles (#3212)

Dauthi Voidwalker's "if a card would be put into an opponent's graveyard from
anywhere, instead exile it with a void counter on it" is
`GraveyardBecomesExile` plus a counter on the card that lands.

- **`ReplacementEvent.ExileCounter`** (a counter kind, empty for none) is
  `ExiledWith`'s twin. A replacement runs before the card moves, so it cannot
  write to the card; it leaves the kind on the event, and the two functions
  that perform every replaced move's landing (`executeZoneRouteLocked` and
  `executeBattlefieldLeaveLocked`) call `stampExileCounterLocked` once the card
  has really landed in exile. A move a later replacement redirected to the
  command zone, a library or a hand stamps nothing. The counter is one `+1` on
  `Card.Counters`, so it is cleared by the next move like any counter off the
  battlefield.
- **`GraveyardBecomesExile.ExileCounter`** sets it. `Dauthi Voidwalker` is the
  first user ("void").
- `executeBattlefieldLeaveLocked` gains an `exileCounter string` parameter;
  its three callers pass the event's value or `""`.
- **Back-out.** Delete the `stampExileCounterLocked` call in
  `executeZoneRouteLocked`: `TestDauthiVoidwalkerExilesOpponentsCardsWithAVoidCounter`
  fails (no counter on a milled card). Delete the call in
  `executeBattlefieldLeaveLocked`: `TestDauthiVoidwalkerExilesADyingOpponentCreature`
  fails.

## Amendment 2026-10-16 — a mana ability's production is one event (#3939)

§5ab Decision 1 opened the production window once per mana SLOT, so
Ancient Tomb's `{C}{C}` was two events of one mana each. CR 106.12b says
the replacement modifies "the mana production event while such an ability
is resolving and producing mana", which is the ability's whole output, and
Damping Sphere's "if a land is tapped for two or more mana, it produces {C}
instead of any other type and amount" can only be answered against it.

- **One window per activation.** `ActivateManaAbility` collects every colour
  it knows (fixed slots, colours named up front) and produces them in one
  `produceManaLocked` call. When the activation also has colours to pick,
  nothing reaches the pool yet. One `PendingChoiceMana` is asked once per
  pick, carrying the known colours in `ManaSettled` and the picks still owed
  in `ManaPicksLeft` (a `ManaPickSlot` each). Every answer but the last
  rewrites the choice in place with a fresh ID, the way #2558's
  different-colours pick does. The last produces everything in one window
  and fires the triggered mana abilities once, so a filter land is one tap
  for Mana Flare too. Both fields are additive snapshot data inside v9.
- **The auto-tap executor** produces each source's whole output in one call
  too. It books the ledger from what arrived (`bookProduced`): each colour
  it meant to book is booked if it arrived, and anything that arrived beyond
  what it asked for is booked as surplus. `produceManaLocked`'s own surplus
  booking counts per colour, not off the tail. `MultiplyMana` repeats each
  mana in place, so the tail of a doubled `{W}{U}` is not its surplus.
- **The planner** (`priceWholeOutputLocked`) previews a source of two or more
  slots as one production, beside the per-slot preview. When they agree,
  which is every board without a whole-output replacement (a doubler is per
  mana), nothing changes. When they disagree, a source of fixed slots is
  priced as the whole preview (Ancient Tomb under a Sphere is one `{C}`
  slot). A source with a pick is declined, the #2558 posture, and the player
  taps it by hand.
- **Order** stays §5ab Decision 2's: a production cannot pause, so nobody is
  asked. (The order that makes the most mana applies since ADR 0040's
  amendment of 2026-12-28.) "Two or more" is read off the event as it stands,
  so Mana Reflection doubling a Forest's `{G}` makes the Sphere apply to the
  `{G}{G}`. This is the CR 616.1e re-check after each replacement.

- **Snapshots.** `manaSettled` and `manaPicksLeft` are recorded in the v9
  shape as additive fields. A file written before them has no grouped pick
  to resume. A binary from before them restoring a newer file mid-pick drops
  the colours the activation had settled, and loses that one activation's
  mana, not the game. One corpus board,
  `granted_mana_spent_readers`, minted one production id per slot, so the
  ids after it moved. Its v9 fixture stays as written, and the same board is
  a new file (`granted_mana_spent_readers_one_production`, the #2494
  precedent).

Damping Sphere ships `full`.

## Amendment 2026-10-23 — a surveil is not a mill (#2809)

§5q decision 2 kept surveil's graveyard leg on `EventMill`, the event a
mill emits, on the ground that a "whenever a card is put into your
graveyard from your library" payoff must not care which keyword moved it.
It said then that the rules are narrower: surveil is its own keyword
action (CR 701.25a), not a mill (CR 701.17a). The second rad-counter batch
makes that reading wrong in play. Mirelurk Queen, Screeching Scorchbeast
and The Wise Mothman print "whenever one or more nonland cards are
milled", Infesting Radroach "whenever an opponent mills a nonland card",
and Tato Farmer and The Master, Transcendent "a card in a graveyard that
was milled this turn". Every one of them saw a surveil as a mill, and so
did the cards already shipped on the same event (Glowing One, Zellix,
Sanity Flayer's Hive Mind). That was stronger than printed.

- **The leg emits `EventZoneMove`.** `ResolveSurveil` still routes the
  binned cards through `millRoute` (the same CR 614 window, the same CR
  903.9 offer), with `Mill` cleared, so the completed move is an ordinary
  library-to-graveyard zone move. `EventSurveil` is unchanged. The CR
  614 window, the batch and the continuation are as §5q left them.
- **"Put into your graveyard from your library" watches both kinds.**
  The two payoffs that watched `EventMill` alone for that wording,
  Colossal Grave-Reaver and Sidisi, Brood Tyrant, now watch `EventMill`
  and `EventZoneMove` and read the zone pair
  (`effects.cardPutIntoYourGraveyardFromYourLibrary`,
  `cardsPutIntoGraveyardFromLibraryInBatch`, `library_to_graveyard.go`).
  So a surveilled creature card still counts for them, and an Entombed
  one now does too, which their old comments listed as a gap. Every
  other reader of that wording already watched both kinds.
- **The footprint follows.** ADR 0018's `FootprintSurveil` step declares
  `EventSurveil` and `EventZoneMove`, not `EventMill`: the declaration is
  what the step emits, and the conformance test holds it there.
- **No snapshot change.** An event logged before this as a surveil's
  `EventMill` stays one; only new surveils emit the zone move. A restored
  turn whose log holds an old surveil's `EventMill` reads that card as
  milled this turn, until the turn ends.

Still as before: a card a replacement sends elsewhere (Rest in Peace) was
not put into a graveyard and emits no `EventMill`, so it is not "milled"
for these payoffs either. CR 701.17c lets an effect find a milled card in
the zone it moved to; no catalog card asks that of an exiled one yet.

## Amendment 2026-10-23 — a one-seat "discard, then" is keyed, so a table waiting on it is a restore point (#4256)

§5y's run keeps the rest of the card as a closure on `Game.promptRuns`, linked from the prompt by a run id, and the prompt's own continuation is a closure too; neither is written to a restore point (the census counts `promptRun`). A table waiting on learn's "you may discard a card" (CR 701.48a) could be undone but not saved and restored.

**Decision.** The one-seat shape is one prompt, so it needs no run. `game.RegisterDiscardThen(key, fn)` (`game/discard_run_keyed.go`) registers the rest of the card as a keyed choose-cards continuation (ledgered `choose <key>`), and `PlayerDiscardsThenKeyedForEffect(prompt, then, carry)` queues the discard as a keyed `choose_cards` pick over the hand with no run link. The continuation discards the picks through the one discard path (`discardCardsLocked`, CR 701.9a), so a pick no longer in the hand is skipped as every discard skips one, and once they have landed runs the card's continuation with `DiscardsDone{Player, Source, Discarded, Carry}`. `Discarded` reads as the run's answer does. When nothing is asked (an empty hand, a discard an opponent's effect cannot cause, a player who has left) the continuation runs at once with nothing discarded, as the closure form's does; a prompt that ends unanswered settles with nothing discarded, as a withdrawn leg does. The prompt's own `Then` and `Validate` are closures and must be nil.

**Callers.** Learn's discard half (`choose-cards/learn-discard`), Abandon Attachments (`choose-cards/abandon-attachments-draw`) and Charming Scoundrel's rummage (`choose-cards/charming-scoundrel-draw`).

**Not keyed.** The multi-seat forms (`PlayersDiscardThenForEffect`, `EachPlayerDiscardsThenForEffect`) still need a run, whose shared counter and landed lists would have to be snapshot data; and the other `PlayerDiscardsThenForEffect` callers, whose continuations capture the stack item or a Go value (Last Rites, Pia, Eriette's Whisper, Mishra's Command and the rest), stay on the closure form until each is rewritten. A discard the CR 903.9 commander prompt pauses part-way is still a closure for as long as that prompt is open.

**Compatibility.** An older binary refuses a file with one of these prompts open (`checkEffectKeys`). No snapshot field and no closure route is added. **Tests** (`effects/keyed_prompts_restore_test.go`): learn's discard across a strict restore, discarded (and drawn) and declined (and the Lesson offered); Abandon Attachments and Charming Scoundrel across one; an unknown key refused. **Back-out:** sending the keyed prompt back to the closure form (`queueDiscardPromptLocked`) fails `TestLearnDiscardIsARestorePoint`, `TestAbandonAttachmentsDiscardIsARestorePoint` and `TestCharmingScoundrelRummageIsARestorePoint`.

## Amendment 2026-10-24 — the one-seat discard-then callers are keyed, and a keyed discard keeps its set rule (#4264)

The amendment above keyed `PlayerDiscardsThenKeyedForEffect` and three callers and left the rest of the one-seat `PlayerDiscardsThenForEffect` callers on the closure form, because their continuations hold the stack item or a Go value.

**Decision.** Each remaining one-seat caller moves what its continuation read onto the prompt: the carried IDs (`DiscardsDone.Carry`: Last Rites' target; Eriette's Whisper's caster and the creature read as the spell resolved, CR 608.2b; Jiang Yanggu's attacker; Archon of Cruelty's controller; Tomb of Annihilation's controller and the players still to be asked), the chooser and the source card. A continuation that needs a Context builds a stand-in (`effects.keyedContext`: controller and source). The "discard up to N, then draw" family (every card through `b39MayDiscardThenDraw`) passes one of five registered draw rules instead of a closure (`registerDiscardDraw`: as many, one more than that, one if any, two if any, three if two), so all of them share five keys. A set rule over the discard is registered with the continuation, never a `Validate` on the prompt: `game.RegisterDiscardThenRule(key, rule, fn)` over `RegisterChooseCardsThenRule`, looked up by `PickThen` when an answer is checked (`checkChooseCardsPicksLocked`) and by the enumerator's window (`ChooseCardsPickLegalLocked`), so Thrilling Discovery's "two cards or none" holds across a restore. The rule shares the continuation's key, so it needs no ledger line of its own.

**Callers.** Last Rites, Pia Aether Ascetic, Eriette's Whisper, Mishra's Command, Malcolm Alluring Scoundrel, Occult Epiphany, Banon, Jiang Yanggu Alone, Archon of Cruelty (its discard; the sacrifice before it is still a run), Tomb of Annihilation's Veils of Fear, and the draw family (Thrilling Discovery with its rule, Tersa Lightshatter, Into the Night, Cathartic Pyre, Fable of the Mirror-Breaker, Celes, Brass's Tunnel-Grinder, Witch's Mark, Quicksmith Genius and the rest).

**Not keyed.** The multi-seat forms (Sheoldred, Vicious Rumors, Syphon Mind, Garruk) are runs and stay as they are. A caller's own next prompt is a separate question: Last Rites' revealed-hand pick and Pia's search keep their closures.

**Compatibility.** An older binary refuses a file with one of these prompts open (`checkEffectKeys`). No snapshot field and no closure route is added. **Tests** (`effects/keyed_prompts_restore2_test.go`): Last Rites (the target on the carry), Eriette's Whisper (the Role under the caster's control on the same creature), Pia, Mishra's Command, Tersa Lightshatter and Thrilling Discovery (the set rule refusing one card after the restore, and the enumerator's window agreeing) across a strict restore; an unknown key refused. **Back-out:** sending the keyed discard prompt back to the closure form (`queueDiscardPromptLocked`) fails `TestLastRitesDiscardIsARestorePoint`, `TestEriettesWhisperDiscardIsARestorePoint` and `TestPiaDiscardIsARestorePoint`; dropping the keyed rule lookup in `checkChooseCardsPicksLocked` fails `TestThrillingDiscoveryDiscardKeepsItsSetRuleAcrossARestore`, `TestExtrapolateTheImpossiblePickIsARestorePoint` and `TestKeyedChooseCardsKeepsItsSetRuleAndWordAcrossARestore`.

## Amendment 2026-10-23 — a CR 616 prompt's resume frame is data, so a table waiting on one is a restore point (#4253)

Every CR 616 prompt — a "may" replacement's yes/no, riot's question, the CR 616.1 ordering prompt — pauses one `ReplacementEvent` and resumes it through `PendingChoice.replacementResume`: the event, the effects gathered for it, and the CR 614.5 once-per-event marks on the Game. None of that was written to a restore point, so the census counted the frame (`ChoiceResumeFrames`) and a table with a dredge offer, a Retriever Phoenix question, a riot or unleash question, a commander's CR 903.9b bounce or an ordering prompt open could be undone but not saved and restored.

**Decision: additive, within schema v9.** A frame whose event holds no closure is written as data (`game/replacement_resume_keyed.go`), and is then not counted. No version bump: every field is new and optional (absent when zero), no fixture changes, and an older binary refuses the file instead of restoring a prompt with no frame behind it (below). The frame on disk is four things:

1. **The event** (`pendingChoices[].replacementResume.event`): its kind and its fields. Its own continuation is data already for the kinds keyed here — a draw's `drawTail` and `drawThen` (#2391), a replaced draw's or learn's registered body (`drawInstead`, `keywordInstead`), an expanded draw's pending siblings with their inherited marks (`drawPending`), an entry's resolving permanent spell (`stackItem`, through the stack-item mirror) — or it is engine code chosen by the kind (`finishSettledReplacementLocked`'s arm). Every field of `ReplacementEvent` is classified in `replacementEventFields`: carried, a cache (the CR 614.12 look-ahead), or a gate. A frame whose event sets a gate field is not keyed and is counted exactly as before; an unclassified field counts as a gate, and `TestReplacementEventFieldsAreClassified` fails until it is classified.
2. **The pending replacement set** (`applicable`): the gathered effects' IDs, in order. The effects are rebuilt on restore by gathering the restored event again and picking those IDs, since every source a gather reads is in the restore point (the board, the graveyards, the entering card and its look-ahead, the scoped records, the built-ins). The object serials catalog and dredge IDs pack (§5aj, #3482) are written beside the prompts (`replacementSerials`, `nextReplacementSerial`), only when a keyed frame is, so the IDs name the same objects after the restore. An ID the running binary no longer gathers (its catalog row is gone) is restored as an effect that no longer applies (CR 616.1f): a "yes" fires nothing, an ordering answer skips it, riot settles nothing, and the window goes on with what the board still has. The game is never abandoned.
3. **The marks** (`applied`): `replacementsAppliedThisEvent` for the event (CR 614.5). Restore also puts the event-ID counter past every restored event.
4. **A registered key for the tail**, one per keyed event kind: `replacement-resume/draw`, `replacement-resume/keyword-action`, `replacement-resume/move` (ledgered as `resume <key>`, never renamed or reused). It rides the prompt's `pickThen`. A binary from before this change checks a `pickThen` on a prompt kind it does not know as a revealed-hand pick's continuation, so it refuses the file (`ErrUnknownEffectKey`) and the file is kept for the roll-forward. This binary refuses a tail it does not know, a tail over the wrong kind of event, a frame with no tail, and a draw-instead, draw-then or keyword-instead body or stack-item body it does not register. Those three body registries are ledgered too (`drawinstead`, `drawthen`, `keywordinstead`; their keys may hold spaces, so a ledger line's key is the rest of the line), and every "then discard" body is now registered at init rather than on first use, so a freshly booted binary knows the key a paused draw names (`TestEveryDrawThenDiscardQuestionIsRegisteredAtInit`).

**Keyed, by event kind.**

- **A draw** (CR 121.2): a dredge offer (CR 702.52a), and an ordering prompt over a draw (a draw doubler beside a dredge card, Underrealm Lich or Forbidden Crypt), including a restore taken at a descendant's offer with the next draw still owed. What a replaced draw's body asks afterwards (Underrealm Lich's look, Forbidden Crypt's pick) is a prompt of its own and is not changed here.
- **A keyword action with no tail**: learn (CR 701.48a), so Retriever Phoenix's "return it instead of learning?".
- **A zone move**: an exit whose route carries no continuation, no simultaneous exit and no exchange entry (a commander's CR 903.9b bounce), and a battlefield entry with no batch and no entry continuation — riot (CR 702.136a), unleash (CR 702.98a), and any "may" or ordering prompt on a permanent spell's entry or a single put.

The prompt kinds keyed are the three whose resolve path reads nothing but the frame and the prompt's own data: `optional_replacement` (not the CR 903.9 question asked before a cost, which parks an announcement instead), `replacement_order` and `entry_riot`.

**Not keyed (the frame is still a closure, counted by the census).** By event kind: a discard (CR 701.9a), a token creation, a counter placement, a life change, damage (its tail and the redirect order), a mill, a step transition, a countered spell; a keyword action with a tail (a scry's, surveil's or proliferate's "then", an amass's Army); a move whose route has a `then`, a simultaneous exit or an exchange (the multi-card discard, mill and exile batches, #4257's exile-top-face-down batch and #4261's Necropotence, whose tests still pin that their ordering prompts are not restore points); an entry inside a batch or with an entry continuation (a library search's shuffle, Replenish). By prompt kind: the other entry questions that pause through the same frame — copy (`copy_target`), entry controller, entry card choice and entry sacrifice, aura host (#4260), read ahead and the entry life payment. Each is the same frame, so keying one is classifying its tail as data and allow-listing its prompt kind, with a restore test. A frame whose applicable set holds a test-injected replacement is never keyed.

**Still not carried:** `Game.resolving`, #920's self-copy slot for a resolution paused on a prompt. A keyed prompt asked mid-resolution restores without it, as every keyed prompt before this one (#4258, #4263) already does; nothing a keyed tail runs reads it.

**Compatibility.** Schema v9 gains `pendingChoices[].replacementResume` (and its event mirror) and `replacementSerials` / `nextReplacementSerial`, recorded with `-update-shape`; no fixture is edited, and two new fixtures freeze the shape (`v9/dredge_offer.json`, `v9/riot_entry.json`). 35 keys are appended to the ledger. No closure route is added or removed: `PendingChoice.replacementResume` and the event's tail fields stay classified `census:ChoiceResumeFrames`, the route an unkeyed frame still takes, and no ceiling moves.

**Tests.** `effects/replacement_resume_restore_test.go`, each a strict restore with the prompt open, answered on the restored table: a dredge offer before a loot's discard (both answers, the discard opening after); a CR 616.1 ordering prompt between Thought Reflection and two dredge cards, restored at the ordering prompt and again at a descendant's offer; a descendant's offer declined after the restore, so the once-per-event marks hold (`TestARestoredDrawKeepsItsOncePerEventMarks`); an ordering prompt whose dredge card was given its serial before the doubler (`TestARestoredFrameKeepsItsObjectSerials`); Retriever Phoenix (both answers); riot (both answers); unleash under Tesak. Tune the Narrative's and Imoen's dredge tests now also answer across a strict restore. `game/replacement_resume_keyed_test.go`: the field classification, the event mirror's round trip (every carried field), the gates, a commander's bounce prompt across a strict restore (both answers), the refusals, and a lost effect. `TestRetrieverPhoenixQuestionIsNotARestorePoint` is replaced by `TestRetrieverPhoenixQuestionIsARestorePoint`.

**Back-outs**, each failing the named tests:

- Dropping the draw tail from the registry fails `TestADredgeOfferIsARestorePoint`, `TestAnOrderingPromptOverADrawIsARestorePoint`, `TestTuneTheNarrativeEnergyWaitsForDredge`, `TestImoenSecondDrawWaitsForDredge` and the corpus tests on `v9/dredge_offer.json`.
- Dropping the keyword-action tail fails `TestRetrieverPhoenixQuestionIsARestorePoint`.
- Dropping the move tail fails `TestARiotQuestionIsARestorePoint`, `TestAnUnleashQuestionIsARestorePoint`, `TestABouncedCommandersPromptIsARestorePoint`, `TestAKeyedFrameWithAnUnknownTailIsRefused` and the corpus tests on `v9/riot_entry.json`.
- Not restoring the object serials fails `TestARestoredFrameKeepsItsObjectSerials`.
- Not restoring the marks fails `TestARestoredDrawKeepsItsOncePerEventMarks`.
- Not restoring an expanded draw's inherited marks fails `TestAnOrderingPromptOverADrawIsARestorePoint` and `TestReplacementEventMirrorRoundTrips`.
- Not restoring an entry's stack item fails `TestReplacementEventMirrorRoundTrips` and `TestSnapshotCorpusRestores` on `riot_entry.json`.
- Not writing the tail key on `pickThen` fails every restore test above.
- Restoring an unknown effect as a live one fails `TestALostEffectInARestoredFrameNoLongerApplies`.

## Amendment 2026-10-24 — the entry questions, counter and life changes, and data-only keyword actions share the keyed frame (#4253, slice 2)

The 2026-10-23 amendment keyed the CR 616 resume frame for three prompt kinds and three event kinds. This slice keys the rest of what shares that frame with no new continuation, inside schema v9 again.

**Prompt kinds keyed.** Each one pauses a battlefield entry through the same `replacementResume` frame, and its resolve path reads nothing but the frame and the prompt's own written fields, so keying it is allow-listing it in `keyedReplacementPromptKind`:

- `copy_target` (CR 707.2, Clone's "enter as a copy");
- `entry_controller` (ADR 0102, Captive Audience);
- the four entry card choices: `entry_reveal_from_hand` (a reveal land), `entry_discard_from_hand` (Mox Diamond), `entry_sacrifice` (Heart of Yavimaya) and `entry_choose_permanents` (Phylactery Lich, ADR 0170);
- `aura_host` (CR 303.4f, #4260: Animate Dead returned by Sun Titan);
- `entry_read_ahead` (CR 702.155b);
- `entry_pay_life` (a shockland's 2 life).

Two of them need more than the allow-list. An `aura_host` frame holds the event and no gathered effect, because the apply-loop asks CR 303.4f's question itself once nothing is left to apply; it is the one kind keyed with an empty applicable set (`keyedPromptNeedsApplicable`). An entry card choice also holds a `chooseCardsFrame` for the live-zone re-check, and for these kinds that frame is only the zone, which its prompt kind names (`entryCardChoiceZone`). A keyed one is written without it, is not counted for it, and gets it back from the kind on restore. A frame with anything more (a `then`, a validator, ordered-permanent receipts, another zone) is not keyed. What the answer starts afterwards (Mox Diamond's discard, Heart of Yavimaya's sacrifice, a discard replaced by Library of Leng) is a later event with its own frame, and is not changed here.

**Event kinds keyed.**

- **A counter placement with no tail** (`replacement-resume/counter`): an ordering prompt between Hardened Scales and Doubling Season over a sandbox counter, or over Vivi Ornitier's counter, whose damage waits as steps. The counter fields are carried; `counterTail` stays a gate.
- **A life change with no tail** (`replacement-resume/life`): an ordering prompt between Rhox Faithmender and Alhammarret's Archive over one gain. The life fields are carried; `lifeTail` stays a gate.
- **A keyword action whose tail is data** (under the existing `replacement-resume/keyword-action`): a scry or surveil with no "then" (its prompt kind), a proliferate's chosen lists or its `ask`, an earthbend's land. `ReplacementEvent.keywordAction` is now carried as its data half (`replacementResume.event.keywordActionTail`), and `replacementFrameKeyable` refuses a tail with a `then`, amass's Army or its "the Army you amassed". A restore refuses a tail naming a prompt kind it does not know.

Two new tail keys, ledgered as `resume replacement-resume/counter` and `resume replacement-resume/life` (appended; never renamed or reused). A file holding one is refused by a binary from before this slice, which does not know the key, and a file holding a newly keyed prompt kind is refused by the slice-1 binary, which refuses a frame on a prompt kind it does not key. Either way the file is kept for the roll-forward.

**Every field the new kinds use, re-checked against `replacementEventFields`.** The entry prompts read only fields slice 1 already carries (`EntersAsCopyOf`, `copySourceID`, `copyUntilEndOfTurn`, `exchangeTextWith`, `entryControllerSet`, `entryControllerPrior`, `Actor`, `auraHost`, `auraHostFixed`, `auraHostSettled`, `EntersWithCounters`, `EntersTapped`, `landPlay`, `landPlayer`, `stackItem`, the look-ahead cache). The counter and life fields move from gate to carried; `counterTail`, `lifeTail` and every damage, token, mill, discard, step, extra-turn, countered-spell and mana field stay gates, and an unclassified field is still a gate. One gate is added outright: an entry of a created token staged in `Game.enteringTokens`, which a restore point does not carry. Every such entry has an entry-tail `then` or a batch today, so the gate is a backstop.

**Still not keyed**, each a frame whose continuation is a closure that must be keyed first: a move whose route has a `then`, a simultaneous exit or an exchange (the multi-card discard, mill and exile batches, #4257's exile-top-face-down batch, #4261's Necropotence); an entry in a batch or with an entry-tail `then` (a library search's shuffle, Replenish, a created token); a counter placement with a tail (amass, a Saga chapter check, a `ThenForEffect` caller); a life change with a tail (a drain's gain, radiation's mill); a keyword action with a `then` (Preordain's draw) or an amass; a discard, token creation, damage, mill, step transition or countered spell.

**Compatibility.** Schema v9 gains `replacementResume.event.keywordActionTail` and the counter and life fields of the event mirror, recorded with `-update-shape`. No fixture is edited; three new corpus boards freeze the new shapes (`v9/counter_order.json`, `v9/life_order.json`, `v9/entry_sacrifice.json`). No closure route is added or removed, and no ceiling moves: `PendingChoice.replacementResume`, `chooseCardsFrame.then` and the tails stay `census:ChoiceResumeFrames`, the route an unkeyed frame still takes.

**Tests.** `effects/entry_prompt_restore_test.go`, each a strict restore with the prompt open, answered on the restored table: Clone (copy and decline), Captive Audience, a Snarl (reveal and decline), Mox Diamond, Heart of Yavimaya (the restored prompt still refuses an empty answer), Phylactery Lich (the suggestion survives), Animate Dead under Sun Titan, a read ahead Saga (the chapter rule still holds afterwards), a shockland (pay and decline), Doubling Season with Hardened Scales (both orders), Rhox Faithmender with Alhammarret's Archive, and a scry under two scry replacements (both orders). Flipped: `TestAuraHostSurvivesAnUndoMidChoice` and `TestReadAheadRestoreWithTheChoicePending` now require a restore point, and `TestViviDamageWaitsForTheCounterOrder` answers on a strictly restored table as well. `game/replacement_resume_keyed_test.go`: the new kinds keyed and the new gates refused, the mirror's round trip over the counter, life and keyword-tail fields, and three more refusals.

**Back-outs**, each failing the named tests:

- Dropping `copy_target` from the allow-list fails `TestACopyTargetQuestionIsARestorePoint`.
- Dropping `entry_controller` fails `TestAnEntryControllerQuestionIsARestorePoint`.
- Dropping `aura_host`, or requiring a gathered effect for it, fails `TestAnAuraHostQuestionIsARestorePoint` and `TestAuraHostSurvivesAnUndoMidChoice`.
- Dropping `entry_read_ahead` fails `TestAReadAheadQuestionIsARestorePoint` and `TestReadAheadRestoreWithTheChoicePending`.
- Dropping `entry_pay_life` fails `TestAnEntryLifePaymentIsARestorePoint`.
- Dropping the four entry card choices fails `TestAnEntryRevealQuestionIsARestorePoint`, `TestAnEntryDiscardQuestionIsARestorePoint`, `TestAnEntrySacrificeQuestionIsARestorePoint` and `TestAnEntryChoosePermanentsQuestionIsARestorePoint`.
- Counting a keyed entry card choice's zone frame fails `TestAnEntryRevealQuestionIsARestorePoint` and `TestAnEntrySacrificeQuestionIsARestorePoint`; not rebuilding it on restore fails `TestAnEntryDiscardQuestionIsARestorePoint`, whose restored prompt then takes a land that has left the hand.
- Dropping the counter tail fails `TestACounterOrderingPromptIsARestorePoint` and `TestViviDamageWaitsForTheCounterOrder`; not restoring the counter delta fails `TestACounterOrderingPromptIsARestorePoint`.
- Dropping the life tail, or not restoring the life delta, fails `TestALifeOrderingPromptIsARestorePoint`.
- Not restoring a keyword tail's prompt kind fails `TestAKeywordActionOrderingPromptIsARestorePoint`; not checking it fails `TestAKeyedFrameWithAnUnknownTailIsRefused`.
- Keying a keyword action with a `then`, a staged token's entry, or an entry card choice whose frame holds more than its zone fails `TestAFrameHoldingAClosureIsNotKeyed`.

## Amendment 2026-10-24 — a paused event's continuation can be data: searches, put batches, tokens, counter and life tails, face-down exiles and look-ats (#4253, slice 3)

Slices 1 and 2 keyed every CR 616 frame whose event holds no closure. What was left is the frames whose event carries the rest of the effect as a Go closure: a library search's remaining takes and its shuffle, a simultaneous entry's caller, a token creation and its batch of entries, a counter placement's or a life change's tail, a face-down exile batch, a keyword action's "then". Each of those prompts could be undone but not saved and restored.

**Decision: a tail has a closure-free form beside the closure, within schema v9.** Nothing is renamed or removed, and a caller that still passes a closure keeps the closure form, whose frame the census still counts.

- **A registered continuation** (`game/keyed_tail.go`): `KeyedTail` is a body registered under a key (`RegisterTail`, ledgered `tail <key>`, never renamed or reused) plus the scalars it reads (`Player`, `Source`, `Carry`, `N`). It is told the outcome: the IDs that entered or were created, or the amount placed or moved (`TailOutcome`). An entry batch, a token creation, a counter placement, a life change, a face-down exile batch, a library search (`SearchLibrarySpec.ThenTail`) and a scry or surveil each take one: `PutCardsFromLibraryOntoBattlefieldKeyedForEffect`, `PutOntoBattlefieldTogetherKeyedForEffect`, `CreateTokensKeyedForEffect`, `AddCounterByKeyedForEffect`, `ChangePlayerLifeKeyedForEffect`, `LoseLifeEachKeyedForEffect`, `ExileTopFaceDownKeyedForEffect`, `ScryKeyedForEffect`, `SurveilKeyedForEffect`. A restore refuses a tail key the running binary does not register (`checkEffectKeys`).
- **An engine sequencer's own data.** A sequencer that walked its batch in nested closures now walks a value carried on the tail: a battlefield search's spec without its closures, the takes still to enter and the permanents that have (`entryTail.search`, `searchEntryRun`); a token batch's staged token IDs, entry clauses and tokens created (`entryTail.tokens`, `tokenEntryRun`); a lose-life batch's players, amount and running total (`lifeTail.each`, `lifeEachRun`); a face-down exile batch's remaining and landed cards (`zoneRoute.faceDownLegs`, `faceDownExileRun`). A paused simultaneous entry (`entryTail.batch`) is written whole: members, cursor, options, and the settled events of the members already asked, each through the event mirror.
- **A synchronous door's result is not a continuation.** `PutCardsFromLibraryOntoBattlefieldForEffect` (and the other doors over `putOntoBattlefieldFromZoneLocked`), `CreateTokensForEffect` and `ExileTopFaceDownForEffect` read their result on the next line. They used to hand the batch a closure over a local, which a paused batch then held for nothing (the door had already returned). The result is now written onto the batch or a report as it finishes (`entryBatch.done`/`landed`, `tokenTail.report`, `faceDownExileRun.report`), and a restore point drops it.
- **Created tokens.** A token batch with a keyed continuation stages every minted token in `Game.enteringTokens` at once, so the objects are in a field a restore point carries; a token is only ever looked up by its ID, and no one outside the creation knows a waiting token's ID. `Game.enteringTokens` is written beside a keyed frame (`GameSnapshot.EnteringTokens`) and restored before the frames are rebuilt, since the gather reads the entering token. A staged token's entry is keyed when its batch is data and every staged token is written whole by the card mirror. A token creation instruction (CR 701.7a) is a new keyed event kind, `replacement-resume/create-tokens`: its controller, groups (templates through the card mirror), attack target and data tail are carried, and a template the card mirror cannot write whole keeps the frame off the disk.
- **A look-at's "then".** A scry or surveil prompt whose continuation is a keyed tail is a restore point by itself, not only the CR 616 frame before it: the tail is written on the prompt (`pendingChoices[].scryThen`) and its key rides `pickThen`, so a binary from before it, which reads a `pickThen` it does not know as a revealed-hand pick's, refuses the file instead of restoring the scry without the rest of its card.

**Classification re-checked** (`replacementEventFields`). Moved from gate to carried: `TokenController`, `TokenGroups`, `TokenAttacking`, `TokenTogether`, `TokenAttackChoicesLabel`, `tokenTail`, `counterTail`, `lifeTail`. Each tail is carried as its data half, and `replacementEventKeyable` refuses one holding a closure (`then`), as `entryTail` and `zoneRoute` already were. Every damage, discard, mill, mana, step, extra-turn and countered-spell field stays a gate. The staged-token gate is narrowed rather than removed: a staged token's entry is keyed only with its batch as data.

**Callers moved to the keyed form.** Every battlefield search whose card passes no closure "then" (every fetchland, Evolving Wilds and Terramorphic Expanse, and the rest of the "search for a land, put it onto the battlefield" family); every synchronous put door; every `CreateTokenForEffect` and `CreateTokensForEffect` caller (most catalog tokens); Sword of Hearth and Home's shuffle; Monstrosity, renown and evolve (engine tails `engine/become-monstrous`, `engine/become-renowned`, `engine/evolved`); the drain helper (`drain/gain-the-life-lost`: Gray Merchant of Asphodel, Kokusho, Exsanguinate, Debt to the Deathless, extort, Gonti's Machinations); Necropotence's delivery (`necropotence/schedule-delivery`) and the plain face-down batch (Flamewar); Opt, Preordain and Consider (`then/draw-a-card`).

**Still a closure** (the frame is counted, as before), with its callers:

- A search whose card passes a closure "then": 15 battlefield searches (Cultivate, Fabled Passage, Finale of Devastation, Green Sun's Zenith, Nature's Rhythm, Anchor to Reality, Explore the Underdark, Sundering Eruption, Volatile Fault, and the batch07/08/17/30 helpers) and 27 to other zones. The search prompt itself (`searchResume`) holds the predicate and is not keyed.
- A put batch, token creation or exile return whose card passes a closure: 19 put-door callers, 23 `CreateTokensThenForEffect` callers (amass's Army, living weapon, myriad, Role tokens, incubate and the rest), the exile and graveyard return doors' `Then` forms; a token batch created together or attacking a split of defenders (an entry batch of tokens).
- Counter placements with a card closure: 37 `AddCounter…ThenForEffect` callers (amass's counters, awaken, earthbend, explore, proliferate's repeat, cumulative upkeep and the card files). A Saga's chapter check has no tail and was keyed in slice 2.
- Life changes with a closure: 8 `ChangePlayerLifeThenForEffect` and 2 `LoseLifeEachThenForEffect` callers, the ADR 0178 life-after-move sequence, and radiation's mill.
- Routes with a `then` or a simultaneous exit: the multi-card discard, mill and exile batches (`routeAllThenLocked`, `discardCardsLocked`, `millRun`, `ExileCardsThenForEffect`'s 45 callers), whose legs also carry the LKI batch (`zoneRoute.simultaneousExit`).
- Keyword actions with a closure: 22 card files' scry or surveil `Then`, proliferate's and earthbend's "then", amass's Army.

**Compatibility.** Schema v9 gains `replacementResume.event.entryTail.{search,batch,tokens}`, the token fields and `tokenTail`, `counterTail`, `lifeTail`, `keywordActionTail.then`, `zoneRoute.faceDownLegs`, `pendingChoices[].scryThen` and `enteringTokens`, recorded with `-update-shape`. No fixture is edited; eight new corpus boards freeze the shapes (`v9/fetched_shockland.json`, `put_batch_second_question.json`, `token_creation_order.json`, `token_copy_entry.json`, `monstrosity_order.json`, `drain_order.json`, `face_down_exile_leg.json`, `preordain_scry.json`). A binary from before this slice ignores a JSON field it does not know, so a frame whose event carries a data tail is written under a key of its own (`replacement-resume/move-tail`, `counter-tail`, `life-tail`, `keyword-action-tail`; a token creation's key is new anyway) and that binary refuses the file (`ErrUnknownEffectKey`) instead of restoring the prompt without the rest of its effect; this binary refuses a data tail under the untailed key. A look-at's tail rides `pickThen` for the same reason. Five resume keys and seven tail keys are appended to the ledger (`resume replacement-resume/create-tokens`, the four tailed keys; `tail sword-of-hearth-and-home/shuffle`, `drain/gain-the-life-lost`, `engine/become-monstrous`, `engine/become-renowned`, `engine/evolved`, `necropotence/schedule-delivery`, `then/draw-a-card`), never renamed or reused. No closure route is added or removed: the `then` fields stay `census:ChoiceResumeFrames`, the route an unkeyed frame still takes, `Game.enteringTokens` keeps its class for the same reason, and no ceiling moves.

**Tests** (`effects/keyed_tail_restore_test.go`), each a strict restore with the prompt open, answered on the restored table: a Polluted Delta's Watery Grave (pay and decline; the search event and the shuffle once, after); a two-card search restored at each take; a search's keyed "then"; two shocklands put together, restored at each question; Sword of Hearth and Home's Clone question (the shuffle once); Doubling Season with Academy Manufactor over a Treasure (both orders) and a keyed creation tail; two token copies of Clone, restored at each token; Monstrosity under Hardened Scales and Doubling Season (both orders, monstrous after); a keyed life gain under Rhox Faithmender and Alhammarret's Archive; an extort drain over three opponents' ordering prompts (the gain is what they lost); Necropotence's exile ordering (delivered at the end step) and a three-card face-down batch paused on its middle card; Preordain's scry, Consider's surveil, and a scry with a keyed "then" under two scry replacements (restored at the ordering prompt and again at the scry). `game/replacement_resume_keyed_test.go`: the new carried fields in the mirror's round trip, the new keyed shapes, the closure gates, and three more refusals (a data tail under the untailed key, an unknown tail, an unknown tail inside a batch's settled member). Pinned limits: `TestNecropotenceDeliveryScheduledFromAPromptSurvivesARestore` and `TestExileTopFaceDownBatchLeavesARestorePointOnceItIsDone` still find their tables off the disk, now only because their replacements are test-injected (a restore could not gather them); the catalog-backed tests above restore the same shapes.

**Back-outs**, each failing the named tests:

- Building a battlefield search's next take with the closure again (`searchEnterEachThenFinishLocked`) fails `TestAFetchedShocklandIsARestorePoint`, `TestATwoCardSearchIsARestorePointAtEachTake`, `TestASearchsKeyedThenRunsAfterARestore` and the corpus tests on `fetched_shockland.json`.
- Refusing every paused batch (`entryBatchKeyable`) fails `TestAPutBatchIsARestorePointAtEachQuestion`, `TestSwordOfHearthAndHomeIsARestorePointAtACloneQuestion` and the corpus tests on `put_batch_second_question.json`; not restoring a batch's settled member events fails `TestAPutBatchIsARestorePointAtEachQuestion`.
- Dropping the create-tokens tail fails `TestATokenCreationOrderingPromptIsARestorePoint`, `TestATokenCreationsKeyedThenRunsAfterARestore` and the corpus tests on `token_creation_order.json`.
- Entering a keyed token batch through the closure form fails `TestATokenEntryQuestionIsARestorePointForEachToken` and the corpus tests on `token_copy_entry.json`; not restoring the staged tokens fails `TestATokenEntryQuestionIsARestorePointForEachToken`.
- Sending Monstrosity's tail back to a closure fails `TestAMonstrosityOrderingPromptIsARestorePoint` and the corpus tests on `monstrosity_order.json`; not restoring a counter tail fails `TestAMonstrosityOrderingPromptIsARestorePoint`.
- Not restoring a life tail fails `TestAKeyedLifeTailRunsAfterARestoredOrder` and `TestADrainIsARestorePointAtEachOpponentsOrder`; sending the drain back to `LoseLifeEachThenForEffect` fails `TestADrainIsARestorePointAtEachOpponentsOrder` and the corpus tests on `drain_order.json`.
- Giving a face-down exile leg a closure again fails `TestANecropotenceExileOrderingPromptIsARestorePoint`, `TestAFaceDownExileBatchIsARestorePointMidBatch` and the corpus tests on `face_down_exile_leg.json`.
- Not writing a look-at's keyed then fails `TestAPreordainScryIsARestorePoint`, `TestAConsiderSurveilIsARestorePoint`, `TestAScryWithAKeyedThenIsARestorePointAtBothPrompts` and the corpus tests on `preordain_scry.json`; not restoring it fails the first two; not restoring a keyword tail's then fails the third.
- Writing a data tail under the untailed key fails `TestAFetchedShocklandIsARestorePoint`, `TestAMonstrosityOrderingPromptIsARestorePoint`, `TestADrainIsARestorePointAtEachOpponentsOrder` and `TestAScryWithAKeyedThenIsARestorePointAtBothPrompts`; not checking it, or not refusing an unknown tail key, fails `TestAKeyedFrameWithAnUnknownTailIsRefused`.

## Amendment 2026-10-24 — the card tails of a library search and of a scry or surveil are registered tails (#4253, slice 4)

Slice 3 gave a paused event's continuation a closure-free form (`KeyedTail`, `RegisterTail`) and keyed the engine's own tails; the card-side "then" of a search and of a look-at was still a closure, so the 15 battlefield searches that hand a closure to `SearchLibrarySpec.Then` and the card files whose scry or surveil passed `Then` kept their frames off the disk. This slice moves those cards over. It is mechanical: no new event, no new resume frame, no closure route added or removed, no ceiling moves.

**The seam.** `SearchLibrary.ThenTail` (the effects primitive; the game-side `SearchLibrarySpec.ThenTail` already existed) and `Scry.ThenTail` / `Surveil.ThenTail` take a tail where the card had a closure. `CardTail(key, body)` registers a body that runs against a `Context` rebuilt from the tail, and `ctx.Tail`, `ctx.TailN` and `ctx.ItemTail` build the tail from the resolving effect (`effects/keyed_tails.go`). Where a body read more than a controller, a source card, a number and some IDs (its targets, its X, the words of its text, the window its source object had), the tail now carries the asking item as data: **`KeyedTail.Asked`**, the same `AskedItem` a keyed pay-unless prompt writes, rebuilt as a copy of the item for the body (`AskedItem.StackItem`). It is written wherever a `KeyedTail` is (`keyedTailSnapshot.asked`), deep-copied by `copyKeyedTail` and by the mirror of a search run, and a body that does not set it runs against the stand-in `keyedContext` as before. `Scry` and `Surveil` fill a tail's zero `Player` and `Source` with the scrying player and the effect's source card, as `SearchLibrary` does with the searcher and the source.

**Shared tails.** One key where the clause is the same (`effects/keyed_tails.go`): `then/shuffle`, `then/draw-n-cards` (N), `then/change-life` (N below zero loses life), `then/discard-at-random` (N), `then/get-energy` (N), `then/put-found-lands-onto-battlefield-tapped`, and `the-ring/tempts-you-next` (an `ItemTail`). The rest are the card's own, named `<card>/<what>`. A tail that runs the effect that names it (a chain of searches) is registered in `init`, as the confirm and may-answer bodies are.

**Cards moved.**

- Searches to the battlefield (15): Anchor to Reality (`anchor-to-reality/scry-if-cheaper`, the sacrificed mana value in N), Cultivate and Kodama's Reach (`cultivate/basic-land-to-hand`, `kodamas-reach/basic-land-to-hand`), Explore the Underdark, Fabled Passage, Finale of Devastation (X in N, the item in `Asked`), Green Sun's Zenith, Nature's Rhythm (`then/shuffle`, the owner as Player), Sundering Eruption, Volatile Fault, Tempt with Discovery (`tempt-with-discovery/caster-search` and `next-offer`, the opponents in Carry and the seat to ask in N), Krosan Verge, the Overlook lands (`then/change-life`), Claim Jumper (`claim-jumper/repeat`) and Hour of Promise (the item in `Asked`, for the words of its text).
- Searches to other zones (26): Archdruid's Charm, Attune with Aether, Axgard Armory, Beseech the Mirror (the mana value cap in N), Clay-Fired Bricks, Conflux (`conflux/next-search`, the colour in N), Cool but Rude, Curse-Marred Demon, Distant Memories, Emergent Ultimatum, Final Parting, Gamble, Gifts Ungiven and Intuition (the target opponent in Carry), Grim Servant, Grim Tutor and the Cruelty of Gix's chapter II, Hoarding Broodlord, Invent, Kotose, the Silent Spider (the first exiled card in Carry, the item in `Asked`), Many Partings, Reckless Handling, Scholar of New Horizons, Sword of Hearth and Home (the exiled card in Carry), Ugin, Eye of the Storms and Wishclaw Talisman.
- Scry and surveil (24 cards): Behold the Multiverse; Cait Sith, Fortune Teller; Central Elevator // Promising Stairs; Champions from Beyond; Diviner's Portent; Elrond, Lord of Rivendell and Horses of the Bruinen (`the-ring/tempts-you-next`); Glassblower's Puzzleknot (`then/get-energy`); Erestor of the Council; Galadriel, Light of Valinor; Glimmer of Genius; Grave Researcher; Kozilek's Command; Lembas; Model of Unity (`model-of-unity/ask-next`, the players still to ask in Carry); Palantir of Orthanc; Plan the Heist; Read the Bones; Eye of Jace; Enlightened Confidant (the top card in Carry, the life gained in N); Saheeli Rai; The Legend of Kuruk; Thrasios, Triton Hero; and the surveil that returns the noncreature, nonland cards it binned (Chandra, Chill of Compliance; the graveyard it started with in Carry).

**Still a closure.**

- The search prompt itself (`PendingChoice.searchResume`, a `searchResumeFrame` holding the whole `SearchLibrarySpec`) is not keyed. A search is a restore point only once its takes have been made, that is while a fetched permanent's entry question is open. The frame holds the spec's `Pred` and `Validate`, which `checkSearchPicksLocked` and the legal enumerator (`SearchPickLegalLocked`) judge the answer with, and a library search's predicate is a closure at about 220 call sites that read X, a colour, a land type, a text-changed word (the primitive wraps the predicate in `ThroughTextOf` for CR 612.2) or the library itself. Keying the prompt means registering each predicate as a function of the card and plain words, the way `RegisterOutsidePick` did for the outside-the-game pick (#4256); the engine half (writing the spec's data, looking the predicate up by key on a restore, the enumerator) is contained, but nothing benefits until a card's predicate is registered, so it is a per-card conversion and the next slice. A search to the hand or the graveyard also takes through `routeAllThenLocked`, whose `then` closure (the LKI batch of the open item below) holds the finish, so it has no restorable prompt between the take and the tail either.
- Starving Revenant's surveil: its tail reads the number of cards the surveil looked at, which `SurveilThenForEffect` returns after the keyword-action window has settled, so it cannot be data when the prompt is queued.
- `LookAtTop` (Ponder, Sensei's Divining Top, Soothsaying) has no `ThenTail`; it is not a scry or surveil and no card in this slice used it.
- The remaining items of slice 3's list: the put and return doors' `…ThenForEffect` forms, `CreateTokensThenForEffect`, the `AddCounter…ThenForEffect` callers, the life-change `Then` callers, the route batches with a `then` or a simultaneous exit, and proliferate's, earthbend's and amass's tails. A card tail that calls one of those (Green Sun's Zenith's `TuckToLibraryThenForEffect`, Cait Sith's impulse exile) runs it from the keyed body, so the closure lives only as long as that call.

**Compatibility.** Schema v9 gains `asked` (and its fields) under every `keyedTailSnapshot`, recorded with `-update-shape`; nothing is renamed or removed. Three corpus boards are new (`v9/cultivate_fetch.json`, `hour_of_promise_fetch.json`, `eye_of_jace_surveil.json`); no fixture is edited. A binary from before this slice reads a `KeyedTail` without its item, and refuses the file for the same reason it refuses any data tail (the tailed resume key, or `pickThen` on a look-at). 49 `tail <key>` lines are appended to the ledger, never renamed or reused. The closure routes and their ceilings do not move: the search spec's `Then` and the scry's `Then` stay `census:ChoiceResumeFrames` for the callers that keep them.

**Tests** (`effects/search_scry_tail_restore_test.go`), each a strict restore with the prompt open, answered on the restored table: Cultivate's first land (the hand half is asked after the answer, the second search shuffles); Fabled Passage (the land is untapped after the answer); Green Sun's Zenith and Nature's Rhythm at a found Clone's copy question (the Zenith is shuffled into the library, one shuffle after the answer); Anchor to Reality at a Kismet and Thalia ordering prompt (the scry 2 for a cheaper find); an Overlook land (`then/change-life`, 1 life); Hour of Promise (the Zombies); Behold the Multiverse (`then/draw-n-cards`); Glassblower's Puzzleknot (`then/get-energy`); Eye of Jace's surveil (the item rides the tail, and the seven-card check, sacrifice and payout still run); every shared tail off a restored scry; and a tail left without a Player or Source. The three corpus boards are restored by `TestSnapshotCorpusRestores`.

**Back-outs**, each failing the named tests:

- Dropping `ThenTail` from `SearchLibrary.Apply` fails `TestCultivateIsARestorePointAtTheFetchedLandsQuestion`, `TestFabledPassageIsARestorePointAtTheFetchedLandsQuestion`, `TestGreenSunsZenithIsARestorePointAtTheFoundCreaturesQuestion`, `TestNaturesRhythmShuffleIsARestorePoint`, `TestAnchorToRealityIsARestorePointAtTheEquipmentsOrderingPrompt`, `TestAnOverlookLandsLifeGainIsARestorePoint`, `TestHourOfPromiseIsARestorePointAtTheFetchedLandsQuestion` and the card tests of every search that moved.
- Not restoring `KeyedTail.Asked` fails `TestEyeOfJaceSurveilIsARestorePoint` and `TestSnapshotCorpusRestores` on `eye_of_jace_surveil.json`; not writing it fails the same two and `TestSnapshotCorpusBoardsStillMatchTheirFixtures`.
- Sending Behold the Multiverse's draw back to a closure fails `TestBeholdTheMultiverseScryIsARestorePoint`.
- Renaming a registered tail key fails `TestEveryPersistedEffectKeyResolves` and `TestEveryLedgerKeyResolvesAtBoot`.

## Amendment 2026-10-24 — the multi-seat prompted runs are keyed, so a table waiting on any leg is a restore point (#4290)

§5x's and §5y's run is `{outstanding, seats, landed, then}`, and everything but `then` was already data. The run lived only on `Game.promptRuns`, a closure map the snapshot did not carry, and every leg was counted by the census through `PendingChoice.promptRun`, so a table waiting on any leg of "each opponent discards a card" or "sacrifice two lands" could be undone but not saved and restored. The one-seat discard was keyed by the two amendments above; the fan-outs were not.

**Decision.** A run may carry its continuation as a KEY (`game/prompt_run_keyed.go`). `game.RegisterPromptRunThen(key, fn)` registers it (ledgered `run <key>`, in the shared effect-key namespace), and `promptRun` gains `thenKey`, `carry` and `source`: the rest of the card is looked up by key when the last leg settles and handed `RunDone{Source, Landed, Carry}`, read as `Discards()`, `Sacrifices()` or `Picks()`. `RegisterPromptRunThenLeg(key, leg, fn)` adds a per-seat tail for a discard run (Vicious Rumors' "then mills a card"), run as each seat's discard lands and, as `DiscardPrompt.Then` is, at once for a seat whose hand is empty (CR 701.9a). The settle rule is unchanged: one `settleRunLegLocked`, one `finishRunLocked` for both forms, and departure (`dropDefault`) still settles a leg with nothing landed because `defaultDroppedChoiceLocked` reads the run link before anything else.

- **Discard legs.** A leg of a keyed discard run is a keyed `choose_cards` pick under one engine continuation, `choose-cards/discard-leg`, linked to its run by `PendingChoice.promptRun` (now also on a keyed pick, and handed to the continuation as `CardsChosen.Run`). It discards the picks through `discardCardsLocked`, runs the run's per-seat tail, then settles the leg; the run's own key runs the rest of the card once. This departs from the issue's sketch (the card's own `DiscardThen` key on every leg) on purpose: a leg's job is the same for every card, so one engine key does it, and the card registers only what is its own. The prompt's `Then` and `Validate` must be nil.
- **Fire-and-forget fan-outs.** A discard run nothing waits on (`EachPlayerDiscardsForEffect`, and `PlayersDiscardThenForEffect` / `EachPlayerDiscardsThenForEffect` with a nil continuation) whose prompt sets no `Then` or `Validate` queues the same keyed legs with no run, so they hold no closure either.
- **Sacrifice legs.** A `PendingChoiceSacrifice` was data already, so `PlayerSacrificesThenKeyedForEffect` keys only the run. Each leg names its run's key in `PickThen`, so a binary without the key refuses the file at the leg (`checkEffectKeys`) rather than restoring a sacrifice that settles into nothing.
- **Permanent-pick legs.** An `own_permanents` / `their_permanents` leg's frame is the battlefield re-check and the leg settle, both functions of the prompt's own fields, so `PermanentsPickedThenKeyedForEffect` keys the run and the leg names the run's key in `PickThen`; such a leg's frame is not counted and is rebuilt on restore (`permanentPickLegIsData`, `restorePermanentPickLeg`). The prompt's `Validate` must be nil.
- **What a keyed discard leg keeps** is the closure leg's live-zone re-check and prune: it opts in with `ChooseCardsPrompt.LiveZone` (`ZoneHand`, #4291), so a card that has left the hand is refused as an answer and a leg whose candidates have all left is withdrawn, which settles it with nothing discarded.

**Callers.** Discard runs: Syphon Mind (`prompt-run/syphon-mind-draw`), Vicious Rumors (`prompt-run/vicious-rumors-gain`, with its mill as the leg tail), Sheoldred, the True Scriptures' chapter II (`prompt-run/sheoldred-the-true-scriptures-mill`) and Garruk, Veiled Butcher's −3 (`prompt-run/garruk-veiled-butcher-draws`). Fire-and-forget legs: Tasigur's Cruelty, the voting helper's "each opponent discards" and Momentum Breaker's discard for the opponents who could not sacrifice, with no card change. Permanent picks: annihilator (`prompt-run/annihilator-sacrifice`, in the engine). Sacrifice runs: Doomgape, Tenured Tethermage, Entrust the Spark, Springbloom Druid, Garruk, the Veil-Cursed's −1, Entish Restoration and Consuming Vapors (`prompt-run/<card>-…`), each with its controller (and Consuming Vapors' victim) on the carry and `effects.keyedContext` for a Context.

**Not keyed.** The other `PlayerSacrificesThenForEffect` callers read the stack item's targets, a captured name or the step record (Daretti, Dire Flail, Tomb of Annihilation's two cells, Bound // Determined, Way of the Deathbringer, Acererak, Serendib Djinn, Altar of the Wretched, the batch 33 helper, Grab the Reins, Victimize, Disciple of Bolas, Archon of Cruelty's sacrifice, Roiling Regrowth and Cycle of Renewal); each moves when its continuation's reads are on the carry. `EachPlayerSacrificesThenForEffect` and `PlayersSacrificeThenForEffect` are not runs since #3664 but ADR 0175's ordered collector, whose frame (`earlierPermanentChoices`) is its own question. `ChooseCardsRunThenForEffect`'s legs carry a caller's own closures (a per-leg `Then`, a `Validate`) and its five callers' continuations capture Go values (`ill_gotten_gains.go`, `ghouls_night_out.go`, `keep_creatures_sacrifice_rest.go`, `take_from_library.go`, `manifest_from_hand.go`), so they stay closures until each leg's extra and set rule are registered. The catalog's `ChoosePermanents` (Tragic Arrogance and the rest) keeps its closure continuation and set rule; it moves to the keyed form when its `Then` and `Validate` are registered.

**Compatibility.** Additive within v9: `GameSnapshot.promptRuns` (id, outstanding, ask order, landed per seat, key, carry, source) and `pendingChoices[].promptRun`; ADR 0041's amendment of the same date. A run whose continuation is a closure is not written and is counted once by the census. No route from `Game` to a func is added; `closure_fields.txt` does not move.

**Tests.** `game/prompt_run_keyed_test.go`: a keyed discard run, a keyed sacrifice run and a keyed permanent-pick run (an own and a their leg) across a strict restore with one leg answered and the next open; annihilator's choice across a strict restore; an unknown permanent-pick leg key refused and a `Validate` refused; a closure run counted once; an unknown run key, leg key and sacrifice-leg key refused; departure settling a keyed discard leg, a keyed sacrifice leg and a keyed permanent-pick leg with nothing landed on a restored table; the per-seat tail for an empty hand and for an answer; a fire-and-forget fan-out across a restore. `effects/keyed_runs_restore_test.go`: Syphon Mind, Vicious Rumors, Tasigur's Cruelty and Consuming Vapors across a strict restore, and the unknown-key refusals.

**Back-outs**, each failing the named tests:

- Not restoring `promptRuns` fails `TestAKeyedDiscardRunIsARestorePointWithALegAnswered`, `TestAKeyedSacrificeRunIsARestorePointWithALegAnswered` and `TestSyphonMindRunIsARestorePointWithALegAnswered`; not restoring a leg's `promptRun` fails the first and `TestViciousRumorsRunIsARestorePointWithALegAnswered`; dropping the link from a keyed `choose_cards` pick (`QueueChooseCardsForEffect`) fails the first.
- Counting a keyed run in the census fails `TestAKeyedDiscardRunIsARestorePointWithALegAnswered` and `TestConsumingVaporsSacrificeIsARestorePoint`.
- Not checking a run's key fails `TestAKeyedRunWithAnUnknownKeyIsRefused` and `TestSyphonMindRunWithAnUnknownKeyIsRefused`; not stamping a sacrifice leg's `PickThen` fails `TestAKeyedSacrificeRunIsARestorePointWithALegAnswered`, and a permanent-pick leg's `TestAnnihilatorSacrificeChoiceIsARestorePoint`.
- Leaving the fire-and-forget legs on the closure form fails `TestAFireAndForgetDiscardFanOutIsARestorePoint` and `TestTasigursCrueltyFanOutIsARestorePoint`; dropping the per-seat tail from `choose-cards/discard-leg` fails `TestAKeyedDiscardRunsItsPerSeatTail` and `TestViciousRumorsRunIsARestorePointWithALegAnswered`.
- Counting a keyed permanent-pick leg's frame, or not rebuilding it on restore, fails `TestAnnihilatorSacrificeChoiceIsARestorePoint` and `TestAKeyedPermanentPickRunIsARestorePointWithALegAnswered`.
- Dropping the run-link branch of `defaultDroppedChoiceLocked` fails `TestASeatLeavingSettlesItsKeyedSacrificeLegs`.

## Amendment 2026-10-26 — the rest of the prompted runs are keyed: item-reading sacrifices, choose_cards fan-outs and permanent picks (#4290, #4294)

The 2026-10-24 amendment keyed the run itself and listed what stayed on a closure. All of it is keyed now, so a table waiting on any leg of a sacrifice, a choose_cards fan-out or a permanent pick is a restore point.

**The run carries more data.** `promptRun` gains `nums` and `asked` beside `carry` and `source`, written as `promptRuns[].nums` and `.asked`; `game.RunData{Carry, Nums, Asked}` is what a queuing card hands a keyed run (`PlayerSacrificesThenKeyedDataForEffect`, `ChooseCardsRunThenKeyedForEffect`, `PermanentsPickedThenKeyedForEffect`, `EachPlayerSacrificesThenKeyedForEffect`), and `RunDone` is handed it back with `Item()`, a copy of the asking stack item rebuilt from `AskedItem` (#4264). A continuation that read the item's targets (Daretti, Victimize, Grab the Reins), the words of its text (Serendib Djinn's "Island", CR 612.2) or the step record (Altar of the Wretched, Disciple of Bolas and Disciple of Freyalise, whose record is filed under the item) reads them from that copy: the item's announced clauses are re-derived from the card (`itemAnnouncedClauses`), so a target is re-checked under its own clause (CR 608.2b) and not by existence alone. `effects.RunThen(key, body)` registers a continuation whose body runs against that Context, `Context.RunData(carry, nums...)` builds the data, and `Context.SacrificeThen` / `PlayersSacrificeThen` queue the run.

**Callers that read the item, keyed.** Daretti, Rocketeer Engineer (`prompt-run/daretti-return`), Dire Flail // Dire Blunderbuss (`…/dire-blunderbuss-sacrificed`), Tomb of Annihilation's Sandfall Cell and Oubliette (a chain of three runs, one key each, each asking the next), Bound // Determined (the sacrifice, and the second choice as a keyed `choose-cards/bound-return` pick), Way of the Deathbringer, Acererak the Archlich, Serendib Djinn, Altar of the Wretched, Planar Engineering (the number of basics is the run's number), Grab the Reins (the target is the carry), Victimize, Disciple of Bolas, Archon of Cruelty's sacrifice, and Roiling Regrowth and Cycle of Renewal (one key each, because the prompt names the card).

**choose_cards fan-outs.** `ChooseCardsRunThenKeyedForEffect(legs, then, source, data)` queues each leg as a keyed pick under `choose-cards/run-leg`, which settles the run with the seat's answer, or under a key of its own that holds the leg's set rule (`RegisterChooseCardsRunLegRule`, never called for an empty pick); `Zone` is read as `LiveZone`, and a leg's `Then` and `Validate` must be nil. Keyed: Ill-Gotten Gains, Ghouls' Night Out, the keep-N-sacrifice-the-rest helper (Archfiend of Depravity; Slaughter the Strong, whose total-power rule is `choose-cards/slaughter-the-strong-keep-leg`), the manifest fan-out (Kozilek, the Broken Reality and Scroll of Fate; the hands manifested without a choice ride the carry) and Explore the Vastlands' takes (`effects.RegisterEachTake`; each player's slot rule is the leg's set rule).

**Permanent picks.** `RegisterPromptRunThenRule(key, rule, fn)` registers a set rule beside the run, looked up by the run's key when a leg is queued and when it is rebuilt on restore (`chooseCardsFrame.keyedRule`, so such a frame is data and is not counted). `effects.ChoosePermanents` now takes only a registered pick (`RegisterPermanentsPick(key, PermanentsDef{Validate, Sacrifice, Then})`, ledgered `run <key>`); its closure `Validate`, `Sacrifice` and `Then` are gone, and its 43 callers moved. Tragic Arrogance's "one of each type" rule is `Validate`. A body that asks the next seat (Promise of Loyalty, Summon: Valefor, The Legend of Yangchen, Elrond of the White Council) carries the seats still to ask and the picks so far as IDs and numbers on the run. `maySacrificeOne` / `mustSacrificeOne` take a `SacrificedOne` (`RegisterSacrificedOne`), as do Exploit and Empower Jace (`RegisterEmpowerThen`).

**Take from library.** `TakeFromLibraryToHand.Key` names a registered take (`RegisterTake`: reveal, set rule, "the rest"), so the look's pick is a keyed `choose_cards` whose carry is the looked-at cards. Plunge into Darkness's pick is `choose-cards/plunge-into-darkness-take` (#4294). The other look-at-top callers keep their closures, since their `Match`, `Validate` and `Then` are card closures; they move one at a time with a registration.

**Not a run, and keyed too: ADR 0175's collector.** See that ADR's amendment of the same date.

**Compatibility.** Additive within v9: `promptRuns[].nums`, `promptRuns[].asked` and `pendingChoices[].ordered`. No route from `Game` to a func is added and `closure_fields.txt` does not move. The census, `checkEffectKeys` and the ledger treat the new keys as the old ones: a binary that lacks a run, a leg or a collection key refuses the file.

**Tests.** `game/keyed_collections_test.go`: a keyed choose_cards run across a strict restore with a leg answered (the run's data, its asking item and a leg's set rule survive), an unknown run or leg key refused, a leg with a closure refused, a departure settling a keyed leg; a keyed permanent-pick run's registered set rule enforced on the restored table. `effects/keyed_collections_restore_test.go` and `keyed_chains_restore_test.go`, each a strict restore with the prompt open and the first leg answered where there are several, answered on the restored table: Victimize, Disciple of Bolas, Bound // Determined (both picks), Tomb of Annihilation's Oubliette (every step), Ill-Gotten Gains, Slaughter the Strong, Kozilek, Explore the Vastlands, Tragic Arrogance, Promise of Loyalty (every question), Plunge into Darkness (both bullets), Syphon Flesh and Rise of the Witch-king; and the unknown-key refusals.

**Back-outs**, each failing the named tests:

- Dropping the asking item from `Context.RunData` fails `TestVictimizeSacrificeIsARestorePoint`, `TestDiscipleOfBolasPayoutSurvivesARestore` and `TestBoundBothPicksAreRestorePoints`; not writing `promptRuns[].asked` fails `TestAKeyedChooseCardsRunIsARestorePointWithALegAnswered`.
- Not looking up the registered set rule when a permanent-pick leg is rebuilt fails `TestAKeyedPermanentPickRunKeepsItsRegisteredSetRule`; dropping `Validate` from Tragic Arrogance's registration fails `TestTragicArroganceIsARestorePointWithALegAnswered`.
- Dropping the `Zone` to `LiveZone` mapping on a keyed run's leg fails `TestIllGottenGainsLegRefusesACardThatLeftTheGraveyard`; leaving Ill-Gotten Gains' players off the carry fails `TestIllGottenGainsRunIsARestorePointWithALegAnswered`.
- Dropping a take's slot rule from `takeRule` fails `TestExploreTheVastlandsTakesAreARestorePointWithAPlayerAnswered`.
- Sending Plunge into Darkness's pick back to a closure fails `TestPlungeIntoDarknessBothPicksAreRestorePoints`.
- Asking Oubliette's first stage's key at every step fails `TestTombOublietteSacrificeChainIsARestorePointAtEveryStep`.

## Amendment 2026-10-26 — the put and return doors and token creation take their rest of the effect as a registered tail (#4253, slice 6)

Slices 3 and 4 gave a paused event's continuation a closure-free form (`game.RegisterTail`, `KeyedTail`, `CardTail`) and moved the searches and the scry and surveil cards onto it. The doors that put a card onto the battlefield or bring one back, and token creation, still took their "then" as a closure at about 50 call sites, so a table waiting on the entry question of a returning Clone, or on the CR 616 order of a token creation, could be undone but not saved and restored. This slice is the mechanical move of those callers. It adds no event and no resume frame, and no closure route is added or removed.

**The doors.** A single permanent's return keeps its tail on its own entry: `entryTail.keyed` is `entryTail.then`'s data twin, run where `then` is, told the entering permanent as `TailOutcome.IDs` (empty when nothing entered, so the tail runs on every terminal outcome, as the closure did). It is written under the tailed move key (`replacement-resume/move-tail`) beside the other data tails. New keyed doors: `ReturnFromGraveyardToBattlefieldKeyedForEffect`, `ReturnFromGraveyardWithCountersKeyedForEffect`, `ReturnFromExileToBattlefieldKeyedForEffect`, `ReturnFromExileWithCountersKeyedForEffect` (over the new `entryThen`, the closure or the tail, never both), `PutFromHandOntoBattlefieldKeyedForEffect`, `PutCardsFromHandOntoBattlefieldKeyedForEffect` and `ManifestFromHandsKeyedForEffect` (over the entry batch, which already carried a keyed tail). The `...Keyed...` doors of slice 3 take a zero `KeyedTail` for a caller with nothing to do afterwards, so the nil-closure callers move too.

**Two fields on `KeyedTail`.** `Word` is a word the body reads (a creature type, a keyword, a card's name), and `Next` is a tail to run after this one, as data. An engine tail that finishes a keyword action and then hands the card's own tail what it produced uses it. Both are additive under every `keyedTailSnapshot`; a tail copies and restores its `Next` whole, and a restore refuses a `Next` the binary does not register.

**Amass.** An amass whose clause holds no closure creates its Army through `engine/amass-created`, a tail that carries the amassing player, the source card, the count (N) and the creature type (Word) and re-reads the board; the counters' placement runs `engine/amass-counters-placed` and the card's own "the Army you amassed" tail is each one's `Next`. `AmassKeyedForEffect` is the new door; the keyword action's event is itself still unkeyed (its `armyToken` and `armySubtype` are not mirrored), so the table is a restore point at the Army's CR 616 order prompt, not at the earlier replacement window of the action. The "choose an Army" prompt keeps its closure (a `choose_cards` pick).

**Engine tails registered** (`tail engine/…`): `restart-entered` (a restart's simultaneous entry), `exiled-creature-or-hand` (a Saga chapter's "put it onto the battlefield or into your hand"), `meld-entered`, `opening-hand-entered` (the catalog is read again by the entered card's key), `spell-copy-token` (a copied permanent spell's token: the targets ride the asking item, two flags ride N), `amass-created` and `amass-counters-placed`.

**The card side.** `Then` is removed from `PutFromLibraryOntoBattlefield`, `PutFromHandOntoBattlefield`, `ReturnFromExile`, `ReturnFromGraveyardTogether`, `ReturnFromExileTogether`, `Amass`, `Incubate` and `CreateTokensAttackingYourChoice`; each takes a `ThenTail`. `EmpowerJace` and `EachManifestsFromHand` keep the registered rest #4290 gave them (`EmpowerThen`, `ManifestThen`); what this slice keys is the engine's own continuation after them: `empower-jace/place-counters` runs once the Jace token exists and names the registered rest by its key (the tail's Word), and each `RegisterManifestThen` also registers the manifest's entry tail, `manifest-from-hand/<run key>`. The helpers that register a body: `PutFromLibraryTail` / `PutFromLibraryTailCarrying`, `PutFromHandTail`, `EnteredTail`, `TogetherTail`, `AmassTail`, all over `CardTail`, so a body runs against a Context rebuilt from the asking item, which rides the tail (`Context.ItemTail`). The item does not carry `IsCopy`, `Params` or an alternative cost, so a body that reads one puts the bit in N (Yawgmoth's Vile Offering's copy flag; Rohirrim Chargers' exerted creature is its ID and epoch).

**Shared keys** (one key where the clause is the same): `put-from-library/rest-on-bottom-in-random-order` (Ao, the Dawn Sky, Kaslem's Stonetree, Lonis, Majestic Genesis, Ojer Kaslem, Open the Way, The Ring Goes South, Turntimber Symbiosis, and the reveal-until and look-at-the-top helpers), `put-from-library/rest-into-graveyard` (Earth's Mightiest Heroes, Genesis Wave, Shigeki, Sméagol), `then/shuffle` (from slice 4: Blessed Reincarnation, Synthetic Destiny and the Reality Fracture helper), `then/suspect-each` (Presumed Dead, It Doesn't Add Up, Case of the Stashed Skeleton), `then/created-gain-keyword-until-eot` (Sokenzan, Mardu Charm; the keyword is the Word, the label the source card's name), `token-and-attach-source/attach` (living weapon, job select and the cards that print "create …, then attach this Equipment to it"), `role-tokens/attach-to-host` (every Role token, the host in Carry), `graveyard-auras/attach-and-schedule-sacrifice` (Animate Dead's family and the Aura-becoming reanimators; the Aura's epoch in N) and `the-ring/tempts-you-next` (slice 4's, now also Slip on the Ring and In the Darkness Bind Them). The rest are the card's own, named `<card>/<what>`: 69 `tail <key>` lines are appended to the ledger, never renamed or reused.

**Callers moved.** Put from a library (27 cards through `PutFromLibraryOntoBattlefield`, two helpers in `put_from_library.go`, Jhoira, Weatherlight Corsair); from a hand (Howlpack Piper, Surprise Deployment, Budoka Gardener, Pendant of Prosperity, Spelunking, Ultra Magnus, Zara, Smuggler's Surprise, Portal to Phyrexia, and the manifest from a hand of Kozilek and Scroll of Fate); put together (the eleven `ReturnFromGraveyardTogether` cards that passed a `Then`, Sword of Hearth and Home's sibling Together doors, put-attacking, Gift of Immortality, Cirdan, Last March of the Ents, Died Objects); returned from exile (Phelia, Essence Flux, Slip on the Ring, Vindictive Triumph); returned from a graveyard (From the Catacombs, Presumed Dead, It Doesn't Add Up, Makeshift Mannequin, Ascent of the Worthy, the Animate Dead family); token creation (insidious roots, Case of the Stashed Skeleton, Sokenzan, Cori-Steel Cutter, Mardu Charm, In the Darkness Bind Them, Role tokens, myriad's token half, living weapon and job select, incubate, Saheeli the Gifted, Rabble Rousing, Summoner's Sending, White Sun's Twilight, Mechanized Production, Empower Jace, Gisa, Tombstone Stairwell, Calamity, Galloping Inferno's copies, a copied permanent spell, amass); and the engine's own six above.

**Still a closure** (the frame is counted, as before):

- `game/manifest_dread.go`'s entry. Its tail finishes a graveyard route batch (the LKI batch of slice 3's open list) and runs the card's `Then`, a closure on `ManifestDread` and `ManifestDreadTimes`.
- `game/discard_entry.go`'s entry (Obstinate Baloth). Its tail is the discard batch's `then`, a route continuation.
- `resolvePermanentSpellCopyLocked`'s closure form, taken only when the copy's control was changed on the stack (ADR 0104): the records it re-pins are `ScopedEffect`s, which a tail cannot carry.
- The closure forms of the doors themselves, `…ThenForEffect`, and `AmassForEffect`'s closure, which have no production caller left in `cards/effects` and remain for the tests in `game` and `cards/effects` (about forty calls).
- Everything slice 3 listed that this slice does not touch: the 37 `AddCounter…ThenForEffect` callers, the life-change `Then` callers, the route batches with a `then` or a simultaneous exit, proliferate, earthbend, and amass's "choose an Army" pick. The pick prompts that lead into a put (`PickOption`'s "what does it attack?", a `choose_cards` pick) keep their closures; those are #4290's.

**Compatibility.** Schema v9 gains `replacementResume.event.entryTail.keyed` and `word` and `next` under every `keyedTailSnapshot`, recorded with `-update-shape`. Two corpus boards are new (`v9/it_doesnt_add_up_clone.json`, `v9/amass_army_order.json`); no fixture is edited. A move whose single-permanent entry carries a tail is written under a resume key of its own, `replacement-resume/move-entry-tail`: the binaries since slice 3 know the move-tail key, would drop the field they do not know and restore the prompt without the rest of its card, so a binary without the new key refuses the file (`ErrUnknownEffectKey`), and this binary refuses an entry tail under the move-tail key. The other new data (a token creation's or a batch's tail with a `word` or a `next`) names tail keys an older binary does not register, which it refuses. 69 `tail <key>` lines and the one `resume` line are appended to the ledger, never renamed or reused. No closure route is added or removed, and no ceiling moves.

**Tests.** `effects/closure_doors_restore_test.go` and `closure_doors_token_restore_test.go`, each a strict restore with the prompt open, answered on the restored table: Open the Way and Genesis Wave (the two shared put-from-library riders, at a shockland's question), Surprise Deployment (the hand door; a Clone, then the delayed return), Essence Flux (the exile return; the Spirit counter read from the item's text), It Doesn't Add Up (`then/suspect-each`), Makeshift Mannequin (the counters door), Zombie Apocalypse and Chorale of the Void (the together door and put-attacking), and, at a Doubling Season beside a Parallel Lives, Mardu Charm (`then/created-gain-keyword-until-eot`), Case of the Stashed Skeleton (`then/suspect-each`), Batterskull (living weapon), Glissa's "incubate 2 twice" (restored at each round), Widespread Brutality (amass and its sweep), Protege's Awakening (Empower Jace and its draw), Monstrous Rage (a Role) and Double Major (a copied permanent spell). `game/replacement_resume_keyed_test.go`'s sample carries `entryTail.keyed` and a tail's `Word` and `Next`, and three more refusals: an entry tail under the move-tail key, an unknown entry tail, an unknown tail chained as a `Next`.

**Back-outs**, each restored:

- Not restoring `entryTail.keyed` fails `TestEssenceFluxIsARestorePointAtTheReturningClonesQuestion`, `TestItDoesntAddUpIsARestorePointAtTheReturningClonesQuestion` and `TestMakeshiftMannequinIsARestorePointAtTheReturningClonesQuestion`.
- Sending the three batch doors (`PutCardsFromLibraryOntoBattlefieldKeyedForEffect`, `PutFromHandOntoBattlefieldKeyedForEffect`, `PutOntoBattlefieldTogetherKeyedForEffect`) back to a closure fails `TestOpenTheWayIsARestorePointAtThePutLandsQuestion`, `TestGenesisWaveIsARestorePointAtAChosenPermanentsQuestion`, `TestSurpriseDeploymentIsARestorePointAtTheCloneQuestion`, `TestZombieApocalypseIsARestorePointAtTheReturningCloneQuestion`, `TestChoraleOfTheVoidIsARestorePointAtTheRaisedClonesQuestion` and slice 3's `TestSwordOfHearthAndHomeIsARestorePointAtACloneQuestion`.
- Taking the data path out of `applyAmassLocked` fails `TestAmassIsARestorePointAtTheArmysOrderPrompt`; not restoring a tail's `Next` fails it; not restoring its `Word` fails `TestMarduCharmIsARestorePointAtTheTokenOrderPrompt` and `TestEmpowerJaceIsARestorePointAtTheTokenOrderPrompt`; ending `incubate/next-round` after one round fails `TestIncubateTwiceIsARestorePointAtEachRoundsOrderPrompt`.
- Not telling an entry tail's key from the move-tail key on restore fails `TestAKeyedFrameWithAnUnknownTailIsRefused` ("an entry tail under the move-tail key"); writing it under the move-tail key fails the strict restores of Essence Flux, It Doesn't Add Up and Makeshift Mannequin, which look for the move-entry-tail frame.
- Renaming a registered tail key fails `TestEveryPersistedEffectKeyResolves` and `TestEveryLedgerKeyResolvesAtBoot`.

## Amendment 2026-10-26 — the myriad split is not part of the pipeline (#4294)

A token creation's "how many of the copies attack this player, how many their planeswalker" (myriad, CR 702.116a, 508.4) was asked from inside `applyResolvedTokenCreationLocked`, holding the whole `ReplacementEvent`, an index and the groups chosen so far in nested closures. It looked like part of the CR 614 pipeline and kept a table waiting on it from being a restore point. It is not part of the pipeline: the CR 701.7b window has settled by then (a token doubler has multiplied each opponent's copy), and the split asks no replacement anything. It reads the settled event's controller, source, groups, `TokenAttacking`, `TokenTogether`, label and tail, and nothing else, so **the split takes those as data and the event is not carried.** The settled creation rides the prompt as the engine's attack split (`AttackSplit.settled`, ADR 0129's amendment of 2026-10-26), its groups written through the card mirror the CR 616 frame already uses for `TokenGroups` (`tokenGroupSnapshot`, `snapshotTokenGroups`, `restoreTokenGroups`). The classification of `replacementEventFields` is unchanged: every field the split reads was already `carried`.

One rule follows for a creation that is split between opponents: its tail is a keyed tail or none (`startSettledSplitLocked` refuses a closure `then` with `ErrInvalidParam`), because the tail rides the prompt. Myriad's is `myriad/exile-tokens-at-end-of-combat` (#4253 slice 6).

## Amendment 2026-10-26 — the library-search prompt is a restore point (#4253, slice 5)

Slice 4 left the search prompt itself (`PendingChoice.searchResume`, a `searchResumeFrame` holding the whole `SearchLibrarySpec`) on the closure form, so a table was a restore point only once a search's takes were made. Its note said the frame held the spec's `Pred` and `Validate` "which `checkSearchPicksLocked` and the legal enumerator judge the answer with", and proposed registering each of about 220 card predicates. Reading the answer path again, that is half right: the answer reads `Validate`, and does not read `Pred`.

**What the answer reads.** `Pred` is read once, in `SearchLibraryThenForEffect`, when the candidates are listed. The prompt carries the list (`SearchCards`, `SearchGraveyardCards`, `SearchHandCards`, all already written), and `checkSearchPicksLocked` checks a pick against that list and the live zones, never against the predicate. The one fact of the predicate the answer still needs is whether the search names a quality (CR 701.23b: it may find nothing; CR 701.23d: an unconditional search must find), which the floor of an "and/or graveyard" search recomputes from the spec. A predicate that read X (Green Sun's Zenith), a colour, the library, or a text-changed word through `ThroughTextOf` (CR 612.2) has done so by the time the prompt opens. `Validate` judges the picked set, so the answer does read it, and so does the enumerator, through `SearchPickLegalLocked`. `Then` is the card's continuation, whose data form (`ThenTail`) slices 3 and 4 built.

**The seam** (`game/search_prompt_keyed.go`).

- The prompt drops the predicate. `queueSearchChoiceLocked` stores `spec.forPrompt()`: `Pred` set to nil and the quality kept as `namesQuality`, which `statedQuality` reads. The live table and a restored one answer through the same spec, so nothing can come to depend on a predicate the disk does not have.
- A set rule can be data: `SearchLibrarySpec.Rule` (`SearchLibrary.Rule` in effects), a rule registered with `RegisterSearchRule(key, func(picked []Card, n int) bool)` and the one number it reads (`SearchRule.N`, `WithN`). `setAllows` runs the closure `Validate` or the registered rule, for the forced take, for `checkSearchPicksLocked` and so for the enumerator; an unknown key allows nothing. A spec with both, or with a rule this binary does not know, is refused before any prompt opens. Rule keys share the effect-key namespace and are ledgered `searchrule <key>`.
- A prompt whose spec has no closure `Validate` and no closure `Then` is written: `pendingChoices[].searchPrompt` holds the spec's data half (slice 3's `searchTailSpec`, its `ThenTail` included), `quality`, `rule` and `ruleN`, the undecided flag of a "you may search" (#4134), and a TakeAll search's graveyard finds (#4033). `PickThen` says `search-library/prompt` (`SearchPromptKey`). The census no longer counts its `searchResume`; restore rebuilds the frame and clears `PickThen`.
- `checkEffectKeys` refuses a search prompt whose marker and frame disagree, a frame on another kind, an unknown rule and an unknown tail. A binary from before this slice reads a search prompt's `PickThen` as a revealed-hand pick's continuation, a registry the marker is not in, and refuses the file.

**Shared rules** (`effects/search_rules.go`): `search/different-names` (Gifts Ungiven, Emergent Ultimatum, Tiamat, Shared Summons, Fblthp, Knows the Way, Saheeli Rai's −7; the three copies of the clause the card files held are folded into `DifferentNames`), `search/basics-share-a-land-type` (Myriad Landscape) and `search/total-mana-value-at-most` (Protean Hulk, N = 6). Those eight call sites were every search that set a closure `Validate`; no catalog search sets a closure `Then` since slice 4. So every catalog search prompt is now a restore point. What still builds a search with a closure is `OutsideCollection`'s own frame (a `PendingChoiceOutsideCollection`, not this kind; its keyed form is #4256's `RegisterOutsidePick`) and the closure fields themselves, kept for a future card: the closure form keeps working and is counted.

**Not done, on purpose.** The 220 per-card predicates stay closures. Registering them would change nothing a restore reads, and a registered copy of a predicate that a card file also states is the drift risk `checkSearchPicksLocked`'s comment warns about.

**Compatibility.** Schema v9 gains `pendingChoices[].searchPrompt` and its fields, recorded with `-update-shape`; nothing is renamed or removed. Two corpus boards are new (`v9/myriad_landscape_search.json`, `v9/trophy_search_undecided.json`); no fixture is edited. Three `searchrule` lines are appended to the ledger. The closure routes do not move (`Pred`, `Validate` and `Then` remain fields, `census:ChoiceResumeFrames`), so no ceiling changes.

**Tests.** Engine (`game/search_prompt_keyed_test.go`): the prompt keeps the quality and drops the predicate, and a restored stated-quality search may find nothing; a restored unconditional "and/or graveyard" search keeps its floor; a registered rule judges the restored prompt and the enumerator's window; a restored prompt runs its keyed "then"; a closure rule or "then" is still counted; two rules, or an unknown one, are refused; a malformed or unknown-keyed frame is refused. Catalog (`effects/search_prompt_restore_test.go`), each a strict restore with the prompt open and answered on the restored table: a fetchland (Polluted Delta into Watery Grave's entry question), the same fetchland after Magical Hack changed its word, Demonic Tutor (must find), Green Sun's Zenith for X = 1, both of Cultivate's searches, Myriad Landscape (the rule, and the enumerator's picks before and after), Tempt with Discovery's searches (the caster's, an opponent's, the caster's payback), Assassin's Trophy's "you may search" before and after it begins, and Eradicate (the graveyard's finds ride the prompt); an unknown rule on the disk is refused.

**Back-outs**, each failing the named tests:

- Not writing the frame fails every restore test above (engine and catalog), `TestAMalformedSearchPromptIsRefused`, `TestASearchPromptWithAnUnknownRuleIsRefused`, `TestSnapshotCorpusBoardsStillMatchTheirFixtures` and `TestSnapshotCorpusRestores`.
- Counting a written prompt's `searchResume` in the census fails every restore test above and the three corpus tests.
- Not rebuilding the frame on restore fails every restore test above and `TestSnapshotCorpusRestores`.
- Dropping the predicate without keeping the quality fails `TestASearchPromptKeepsTheQualityAndDropsThePredicate` and `TestSnapshotCorpusBoardsStillMatchTheirFixtures`.
- Judging picks by the closure `Validate` alone fails `TestASearchPromptWithARegisteredRuleIsARestorePoint` and `TestMyriadLandscapeSearchPromptIsARestorePoint`.
- Not checking a written prompt's keys fails `TestAMalformedSearchPromptIsRefused` and `TestASearchPromptWithAnUnknownRuleIsRefused`.
- Not restoring the rule fails `TestASearchPromptWithARegisteredRuleIsARestorePoint`, `TestMyriadLandscapeSearchPromptIsARestorePoint` and `TestSnapshotCorpusRestores`; not restoring the undecided flag fails `TestAnOptionalSearchPromptIsARestorePointBeforeAndAfterItBegins` and `TestSnapshotCorpusRestores`; not restoring the graveyard finds fails `TestEradicateSearchPromptIsARestorePointWithItsGraveyardFinds`.

## Amendment 2026-10-26 — the counter and life-change doors take their rest of the effect as a registered tail (#4253, slice 7)

Slice 3 gave a counter placement and a life change a keyed tail (`AddCounterByKeyedForEffect`, `ChangePlayerLifeKeyedForEffect`, `LoseLifeEachKeyedForEffect`) and moved monstrosity, renown, evolve and the drain helper onto it. About forty catalog and engine callers of `AddCounter…ThenForEffect` and the life-change `Then` doors still passed a closure, so a table waiting on the CR 616 order prompt that two different counter (or life) replacements ask, over a cumulative upkeep's age counter, an awaken, an earthbend, an explore or a Gemstone Mine's removal, could be undone but not saved and restored. This slice is the mechanical move of those callers. It adds no event, no resume frame and no snapshot field, and no closure route is added.

**Engine callers.** Awaken's animation is `engine/awaken-animate`, a tail on its counters (the land in Carry, its entry stamp in N, the source card and the awakening player in Source and Player); a land that left or came back is skipped as before. Explore's graveyard question is `engine/explore-ask` on the +1/+1 counter (the explorer and the revealed card in Carry). Earthbend gains `EarthbendKeyedForEffect` over one body with the closure door (`earthbendLocked`): a keyed rest rides the counters as `engine/earthbend-counters-placed`, whose Next is the card's tail, and the keyword action's event already wrote a keyed tail (slice 3). `KeyedTail.RunTold(g, ids, amount)` runs a tail with the amount the event settled with, for a tail that hands what it was told to its Next (the life exchange).

**The card side.** 36 catalog callers moved, and each tail is `CardTail` or `game.RegisterTail` with the asking item riding it (`Context.ItemTail`) where the body reads its targets, its text or its modes. What a closure captured is data on the tail: the permanent or the permanents still owed (`Carry`), a count (`N`), a counter kind (`Word`), the mode occurrence (Go Nuts), or the exiled card and its epoch (Fight Rigging). Two things the item does not carry: whether awaken was paid (Earthen Arms puts it in N) and the trigger's `Params.Amount` (Assemble the Legion puts the count it saw in N).

**Shared keys.** `counter/put-on-each-next` (the list of placements `b13PutCounterOnEachThen` walks, one placement behind the last, with the caller's own tail as Next: Now for Wrath, Now for Ruin!, Finneas, Ace Archer, Bounding Felidar), `counter/double-plus-one` (Invigorating Surge), `counter/double-if-grew` (Fangs of Kalonia's per-creature doubling), `counter/draw-per-counter` (Insight Engine's charge, The One Ring's burden), `life/gain-equal-to-lost` (Devouring Greed) and `cumulative-upkeep/<label slug>`. A cumulative upkeep's payment is the ability's own printed data, so each distinct label registers one tail at `CumulativeUpkeepPaying` and the payment is checked against the label (a second use of a label for a different payment panics at boot). The quoted "Cumulative upkeep {1}" that Mana Chains, Breath of Dreams, Balduvian Shaman and others grant shares one key. The rest are `<card>/<what>`; 53 `tail <key>` lines are appended to the ledger, never renamed or reused.

**Callers moved.** Counter placement: Archdruid's Charm, Assemble the Legion, Brass's Tunnel-Grinder (both placements), Caldera Pyremaw, Dawn of a New Age, Earthen Arms, Faithbound Judge's Sinner's Judgment, Fight Rigging, Gemstone Mine, Go Nuts!, Heroic Sacrifice (a placement per counter kind, the kinds still owed in Word), Krenko, Tin Street Kingpin, Malcolm, Alluring Scoundrel, Nesting Grounds, Primal Amulet (both), Replicating Ring, Rottenmouth Viper, Simic Fluxmage, The One Ring, Turtle Van, Vigorbloom Charm, Insight Engine, Invigorating Surge, Fangs of Kalonia's helper, the three `b13PutCounterOnEachThen` cards, Earthshape, Empower Jace's loyalty counters (the card's rest is named by its key, as slice 6 did for the token half) and every cumulative upkeep. Life: Blitzwing, Cruel Tormentor, Carnival of Souls, Devouring Greed, Mister Negative with the life exchange (the second half is `life-exchange/second-half`), and Survival Cache. The nil-`then` callers (Ojer Pakpatiq, Genesis of the Daleks, Skemfar Shadowsage) call the plain or keyed door.

**Still a closure** (the frame is counted, as before):

- Proliferate's counter loop (`game/proliferate.go`). Its rest is a closure that comes from outside the loop: the ask prompt's `chooseCardsFrame.then`, `ProliferateChoosingForEffect` and Steady Progress's `Then`, so keying the counters alone would change nothing. It needs the proliferate prompt keyed first (the way slice 5 keyed the search prompt). Its player half goes through `addPlayerCounterByThenLocked`, a player-counter twin that is not one of these doors.
- Talara's Bane's gain. `RevealedPick.Done` is an engine closure that moves the chosen cards, so the life tail cannot carry it until the move is data.
- The closure doors themselves (`AddCounterThenForEffect`, `AddCounterByThenForEffect`, `ChangePlayerLifeThenForEffect`, `LoseLifeEachThenForEffect`, `AmassForEffect`'s and `EarthbendThenForEffect`'s closure forms) and the engine's fallbacks that use them (`finishAmassLocked`, `applyEarthbendLocked`): no catalog card calls one any more, and the tests that record what a continuation was told still do (about forty calls). `TestNoCatalogCardCallsAClosureCounterOrLifeDoor` counts every production call by file against a list that may only fall.
- Radiation's mill (`game/rad_counters.go`) and the ADR 0178 move-life sequence (`game/move_life.go`) are life tails built directly, not through these doors, and are untouched.
- The route batches with a `then` or a simultaneous exit, and the attack-target pick closures: slice 3's and #4294's open lists.

**Compatibility.** No snapshot field is added; the new tails are keyed `tail` lines in the ledger, so an older binary refuses a file whose paused counter or life event names one (`ErrUnknownEffectKey`). No fixture is edited. No closure route is added, and no ceiling moves.

**Tests.** `effects/closure_doors_counter_life_restore_test.go`, each a strict restore with the CR 616 prompt open, answered on the restored table: Now for Wrath, Now for Ruin! (a restore at each creature's placement, then the vigilance and the temptation), Invigorating Surge (the first placement and the doubling), Insight Engine (`counter/draw-per-counter`), Devouring Greed (the loss, then `life/gain-equal-to-lost`), Earthshape (earthbend and its keyed rest), awaken, Mystic Remora's cumulative upkeep (the cost is for the three age counters), Widespread Brutality (amass's counters) and explore (the counter, then the graveyard question). The board is Doubling Season with Hardened Scales, or with a test card that adds one counter (`Counter Plus One Probe`) where Hardened Scales does not apply (a land, an enchantment). `closure_counter_life_doors_guard_test.go` is the ratchet.

**Back-outs**, each restored:

- Sending Devouring Greed back to `ChangePlayerLifeThenForEffect` fails `TestDevouringGreedIsARestorePointAtTheLifeLossOrderPrompt` (the frame is not keyed) and `TestNoCatalogCardCallsAClosureCounterOrLifeDoor`.
- Sending the cumulative upkeep's counter back to `AddCounterThenForEffect` fails `TestCumulativeUpkeepIsARestorePointAtTheAgeCounterOrderPrompt`.

## Amendment 2026-10-26 — the look-and-take callers, the last prompt of the graveyard-return chains and the attack-target picks are keyed (#4253, slice 8)

Slice 6 left three families of closures at the end of otherwise keyed chains, and #4331 and #4297 had already built the keyed forms for them. This slice is the move of their callers, so a table waiting on any of those prompts is a restore point. It adds no event and no resume frame.

**The takes.** All 26 callers of `TakeFromLibraryToHand` that still passed a `Validate`, a `Reveal` or a `Then` name a registered take (`RegisterTake`, `take_keyed.go`), through `take_defs.go` and a few of the cards' own. What a take needs after the pick is the looked-at cards (the prompt's carry), the player and the source (the prompt's chooser and source), and the clause's reveal and "the rest", which are card text and live in the registration. Cards whose consequence is the same share a key: `choose-cards/take-rest-bottom-random` (Fomori Vault, Memory Deluge, The Lady of Otaria, Marina Vendrell, Yuna's Whistle, Artificer Class, Prophetic Titan), `take-rest-bottom-any-order` (Dig Through Time, Stock Up, the look-at helper and `RevealTopThenTakeToHand`), `take-reveal-rest-bottom-random` (Monumental Henge and `LookAtTopThenMayTakeToHand`), `take-reveal-rest-bottom-any-order` (Duskwatch Recruiter, Growing Rites of Itlimoc, Gavony Dawnguard, Oath of Nissa) and `take-rest-graveyard` (Wail of the Forgotten, Tamiyo, Collector of Tales). The cards with a rider of their own register it under their own key: Sorin the Mirthless, Ellywick Tumblestrum, Narset Transcendent, Expressive Iteration, Darkstar Augur and Twilight Prophet. The last two read a mana value they used to capture in a closure; `TakeFromLibraryResult` gains `Looked`, the cards the take was offered in the order given, and the rider reads the mana value off the first of them. A card the take moved to the command zone (CR 903.9b) is still read.

**The graveyard-return chains.** `ReturnChosenFromGraveyard` queues a keyed `choose_cards` pick, `choose-cards/return-chosen-from-graveyard`, whose two flags (tapped, to hand) are `CarryNums` and whose asking item rides the prompt (`Asked`), so Rise of the Witch-king, Lich-Knights' Conquest, Sail into the West, Travel Through Caradhras and Grapple with the Past run the same continuation against a copy of their item. The live-zone check is `LiveZone`. The Grim Captain's "may put an exiled creature card" is `choose-cards/the-grim-captain-put`.

**The attack-target picks.** `putAttackingYourChoice` asks "what does it attack?" as a keyed option pick, one registration per zone the card comes from (`option-pick/put-attacking-from-graveyard` for Chorale of the Void and Interceptor, Shadow's Hound; `…-from-exile` for the Grim Captain). The card and the attack targets, in the order the options list them, are the prompt's carry, so the answer's index names one. Ultra Magnus, Tactician needs the resolving item for its convert tail (it records the turn-over count of Magnus), so `OptionPickPrompt` gains `Asked` and `OptionPicked` gains `Asked`, written to `PendingChoice.Asked` like every other keyed prompt that carries its item; `PickOption.WithItem` sets it. Both of Magnus's prompts are keyed (`choose-cards/ultra-magnus-tactician-put`, `option-pick/ultra-magnus-tactician-attacks`).

**Amass's "choose an Army".** The pick is keyed when the clause holds no closure (`choose-cards/amass-army`): the amassing player and the card are the chooser and source, the count is a number, the creature type the prompt's word, and CR 701.47c's tail rides the prompt as `ChooseCardsPrompt.Tail`, `CardsChosen.Tail` and, on disk, `pendingChoices[].pickTail` (additive in v9, recorded with `-update-shape`; the keys it names are checked on restore, so a binary that does not register the tail refuses the file). This closes the last item of slice 6's "still a closure" list that is not a different family.

**Still a closure**, counted as before:

- Underrealm Lich's take (`underrealm_lich.go`): its rest is the draw-instead's `done`, which the draw run supplies as a closure.
- Expressive Iteration's pick of the two cards left after its take, and its put-in-library order, which queue a `choose_cards` closure and a `PutInLibrarySpec.Then`.
- Tamiyo, Collector of Tales's card-name choice, which hands the take its player and source in a closure.
- Demonic Consultation's `TakeFromLibraryToHandThenForEffect` (the engine door's closure form).
- `AmassForEffect`'s closure form, which has no production caller left and remains for the tests in `game`.

**Compatibility.** Schema v9 gains `pendingChoices[].pickTail` (and under it the existing `keyedTailSnapshot` shape); nothing is renamed or retyped, and no fixture is edited. 18 `choose` and `option` lines are appended to the effect-key ledger, never renamed or reused.

**Tests.** `effects/keyed_take_attack_restore_test.go`, each a strict restore with the prompt open, answered on the restored table: Stock Up, Memory Deluge, Monumental Henge, Oath of Nissa and Wail of the Forgotten (one for each shared take key), Rise of the Witch-king's return pick, Chorale of the Void's attack pick, Ultra Magnus's two prompts, the Grim Captain's two prompts, and the Army pick of an amass (Widespread Brutality), and a refusal for a binary that does not register the take or the return key.

**Back-outs**, each restored:

- Sending Stock Up back to a `Then` closure fails `TestStockUpTakeIsARestorePoint`.
- Taking the keyed branch out of `chooseAmassArmyLocked` fails `TestAnAmassArmyPickIsARestorePoint`.

## Amendment 2026-10-26 — a route batch carries the rest of the batch as data: exiles, mills, discards, manifest dread and the Baloth's entry (#4253, slice 9)

Slices 3 to 8 keyed every CR 616 frame whose event or tail was data. What was left is the frames of a **route batch**: the one-card-at-a-time walk `routeAllThenLocked` makes over a destroy, exile, sacrifice, bounce, tuck, mill or plain move to a graveyard, the discard batch (`discardBatchLocked`), a "mills a card, then repeats this process until …" run (`millRun`), manifest dread (two moves and a pick) and Obstinate Baloth's discard that becomes an entry. Each leg's route held the rest of the batch in a closure (`zoneRoute.then`) and, for a battlefield batch, the batch's last-known information as live cards (`zoneRoute.simultaneousExit`, CR 603.10), so a table waiting on an ordering prompt or a "may" over the second card of a Crypt Incursion, a mill, a Mind Rot or a manifest dread could be undone but not saved and restored.

**Decision: the batch is data riding the route of the leg now moving, as slice 3's face-down exile batch is (`zoneRoute.faceDownLegs`), within schema v9.** Nothing is renamed or removed; a caller that still passes a closure keeps the closure form, whose frame the census still counts.

- **A route batch** (`game/route_batch_keyed.go`): `zoneRoute.batchLegs` is a `routeBatchRun` — the leg, the cards still to route, the cards that went this way (CR 400.7), and the caller's registered tail (`KeyedTail`), told the landed cards as `TailOutcome.IDs`. The next leg's route is the settled leg's route with its card cleared: the verb's template plus the cause `routeCardToZoneLocked` captured on the first leg, which is the same for every leg. The last-known copies stay where they were, on the route's `simultaneousExit`, and are written through the card mirror beside the run; a frame whose copies the mirror cannot write whole stays counted. The batch is published around the tail too, so a tail reads the copies of what left (`Game.SimultaneousExitCardsForEffect`), from any terminal outcome of the last leg. Keyed doors: `ExileCardsKeyedForEffect`, `ExileCardKeyedForEffect`, `ExileLinkedKeyedForEffect`, `DestroyPermanentsKeyedForEffect`, `SacrificeAllKeyedForEffect`, `BounceCardsToHandKeyedForEffect`, `TuckCardsToLibraryKeyedForEffect`, `PutCardsIntoGraveyardKeyedForEffect`.
- **A mill** (`game/mill_keyed.go`): `MillToZoneKeyedForEffect` and `MillToZoneKeyedMovedForEffect` put the planned cards on the keyed batch (the latter told every planned card that left its library, CR 701.17c). A run with a stop clause is `millUntilRun`, data riding the batch of the repetition in flight: the clause is a registered predicate (`game.RegisterMillUntil`, ledgered `milluntil <key>`) and the number it reads, and the run's view of the cards it has landed is their pre-move copies, written through the card mirror (`Seen`, taken from the repetition's plan). The catalog's clauses are five shared keys (`until/nonland-card`, `until/land-card`, `until/legendary-card`, `until/total-mana-value`, `until/creature-card-or-count`) and Strago and Relm's own. The mill-amount window (`RepEventMill`, Bruvac's doubling) still carries its tail as a gate field: an ordering prompt between two mill-amount replacements is not yet a restore point.
- **A discard** (`game/discard_keyed.go`): a discard is its own replacement event kind (#650), which no key covered. It is keyed now (`replacement-resume/discard`; `DiscardPlayer`, `DiscardCause` and `DiscardCauseController` move from gate to carried), and the batch rides `zoneRoute.discardLegs`: the cards still to discard, the ones discarded this way, the legs a replacement put on top of the library with the object epoch each landed with (#3541), the event-log mark the leg began at, and the caller's tail. Every discard with no closure "then" and no cost answers takes the keyed batch; the prompted discards' own continuations are engine tails (`engine/discard-leg-settled`, `engine/discard-then-done`, `engine/discard-order-placed`).
- **Obstinate Baloth** (`discard_entry.go`): a keyed discard leg the replacement turned into an entry hands the rest of the batch to the entry as data (`entryBatch.discard`, a `discardEntryRun` holding the card, what its EventDiscardCard names and the legs), run at the entry's terminal outcome, where the closure form ran `finish`.
- **Manifest dread** (`game/manifest_dread_keyed.go`): the pick is a keyed `choose_cards` prompt (`manifest-dread/pick`, the card's tail packed into its carried data), the face-down entry's tail routes the other card through a keyed batch (`engine/manifest-dread-entered`), and that batch's tail announces the action and runs the card's (`engine/manifest-dread-finished`, told `[manifested, graveyarded]`). `ManifestDreadKeyedForEffect` is the door; `ManifestDread` and `ManifestDreadTimes` use it.

**Classification re-checked** (`replacementEventFields`): `DiscardPlayer`, `DiscardCause` and `DiscardCauseController` are carried. `zoneRoute` keeps its class; `replacementEventKeyable` now admits a route with last-known copies when it is a keyed batch's and the copies are data, and still refuses a closure `then` or an exchange.

**Callers moved.** The primitives `ExileTarget` (its `Then` closure becomes `ThenTail`; 27 card files), `MillToZone` (`Then` becomes `ThenTail` and `Until` a registered clause; 31 card files, including Helm of Obedience, Etali, Fevered Suspicion, Nicol Bolas, God-Pharaoh, The Day of the Doctor, Improvisation Capstone and Strago and Relm), `ManifestDread` and `ManifestDreadTimes` (every manifest dread card; shared tails `manifest-dread/attach-source`, `manifest-dread/put-counters`, `manifest-dread/again`). The direct exile callers: Arcane Bombardment, Blue Mage's Cane, Brago, Crabomination, Crypt Incursion, Curse of the Swine, Demonic Consultation, Elkin Lair, Espers to Magicite, Fiery Annihilation, Fortune, Ghostly Flicker, Golden Argosy, Hama, Herigast, Jace, the Mind Sculptor's −12, Kaervek, Living Death (its sacrifice and return too), Morningtide's Light, Phelia, Quintorius Kand, Roving Actuator, Silent Gravestone, Spellweaver Volute, Summon: Esper Valigarmanda, Sword of Hearth and Home, Taster of Wares, The Binding of the Titans, Uldaros, the copy-and-cast, flicker (`flicker/schedule-return-at-end-step`, `flicker/return-on-owners-end-step`, `flicker/return-exiled`), Settle-the-Wreckage and single-graveyard helpers (Cease, Ebony Charm, Graveyard Trespasser, Kaya, Pestilent Cauldron, Qutrub Forayer, Soul-Shackled Zombie, Waste Management; `GraveyardExileTail`). The mills of Palantir of Orthanc and Combustible Gearhulk; the random discards of Aether Rift and Forgotten Creation; and every tuck, sacrifice, destroy and graveyard move whose "then" is nothing or a shuffle of the owner's library (`then/shuffle`: Approach of the Second Sun, the Beacons, the Suns' Zeniths, Living Library, Sin, Teferi Akosa and the rest), plus Afflicted Deserter, Budding Insurgent, Claim the Precious (`the-ring/tempts-you-next`), Clash of Elements and Currency Converter. The engine's own prompted discards (Mind Rot, the keyed discard-then and discard-leg continuations) take the keyed batch with no card change.

**Still a closure** (the frame is counted, as before), with the reason: 

- A clause that reads data a tail cannot carry: a `CastPermission` (the airbend family's `ExileWithPermission`, Kefka, the free-cast grant helper, the exile-until-nonland grant, `ExileUntil`'s grant and until-return record behind the Oblivion Ring family), a token template (Sauron, the Necromancer; `ExileTargetThenTokenCopy`'s `except`), or a caller's own closure (`ExileThisThen`, `ExileThenIfItWas`'s clauses, `eachPlayerInTurn`'s chain behind Consuming Aberration and Tasha's Hideous Laughter, dredge's `done`, the Reality Fracture take-from-milled helper, Locke's per-seat step, The Key to the Vault's pick). These keep the closure door, ExileTarget's through `exileTargetThen`, which asks the same source-object question.
- The mass verbs' and the single-permanent verbs' `Then` closures (`DestroyAllMatching`, `ExileAllMatching`, `BounceAllMatching`, `ReturnAllToHand`, `SacrificePermanent`, `BounceToHand`) and their card users; `MassTail` is ready for them.
- The rest of the destroy, sacrifice, bounce and tuck callers whose "then" is a card clause, not yet moved: Boseiju, Braids, Chaos Warp, Coercive Portal, Disturbing Mirth, Echo of Eons, Emergent Ultimatum, Fateful Tempest, Guff Rewrites History, Horses of the Bruinen, Intuition, Lich-Knights' Conquest, the library-order helper, May Sacrifice, Megatron, Midnight Clock, the keyed permanent pick's sacrifice, Prophesied End, Reality Scramble, the resolution choice, Serene Remembrance, Shadow, Shatter the Oath, Soothing of Sméagol, Sorin, Star Athlete, Stay Hidden, Sylvan Library, Synth Eradicator, Teferi, Temporal Pilgrim, Terminus, The Falcon, This Is How It Ends, Tibalt's Trickery, Twisted Fates, Valakut Exploration, Volcanic Offering, Zoyowa's Justice and a batch-26 helper (about 60 calls).
- The mill-amount window (`RepEventMill`) and an exchange (`zoneRoute.simultaneousEntry`).
- The closure doors themselves (`…ThenForEffect`), which the callers above and the tests still use.

**Compatibility.** Schema v9 gains `zoneRoute.batchLegs`, `zoneRoute.simultaneousExit`, `zoneRoute.discardLegs`, the discard fields of the event, and `entryTail.batch.discard`, recorded with `-update-shape`. No fixture is edited. A binary from before this slice knows the move-tail key and would drop the new fields, so a frame carrying a batch is written under a key of its own (`replacement-resume/move-batch`, `replacement-resume/discard`, `replacement-resume/discard-entry`) and that binary refuses the file (`ErrUnknownEffectKey`); this binary refuses a batch under the move-tail key, an unknown tail inside a batch, and an unknown stop clause. 128 lines are appended to the ledger, never renamed or reused: 117 `tail`, 6 `milluntil`, 3 `resume` and 2 `choose` (`manifest-dread/pick`, `hama/exile-pick`). No closure route is added: `batchLegs`, `discardLegs`, `entryBatch.discard` and `millTail.keyed`/`run` are data. Three corpus boards are new (`v9/crypt_incursion_exile_leg.json`, `mind_rot_discard_leg.json`, `obstinate_baloth_discard_entry.json`). No ceiling moves: the closure routes the census counts are the same lines.

**Tests** (`effects/route_batch_restore_test.go`), each a strict restore with an ordering prompt open over the batch's second card, answered on the restored table: an "exile until a nonland card" run restored at its second repetition (the run ends on the nonland card); an opponent's Mind Rot over a filler and a Needle (`replacement-resume/discard`); a random discard with a keyed "then", restored at both legs; Hama, the Bloodbender's mill of three (the pick after it opens); Crypt Incursion's exile of two creature cards (6 life after the answer); Manifest Dread (restored at the pick, then at the graveyard card's order; the event names both cards); and an opponent's Mind Rot over a filler and an Obstinate Baloth whose entry asks (`replacement-resume/discard-entry`; the Baloth enters, its discard is logged on the battlefield, its trigger gains 4). `game/replacement_resume_keyed_test.go`: the mirror's sample carries the new fields; the gate test keys a batch leg, a batch with data copies, a discard leg and a discard's entry, and keeps a route's copies with no batch, copies holding a closure, a discard's closure and a mill amount counted; the refusal test adds a batch under the move-tail key, an unknown tail in a batch, an unknown stop clause, a discard entry under the move-tail key and an unknown tail in a discard entry's legs.

**Back-outs**, each restored: 

- Refusing a keyed batch's frame (`replacementEventKeyable` on `batchLegs`) fails `TestAMillIsARestorePointAtTheSecondCardsOrder`, `TestCryptIncursionIsARestorePointAtTheSecondCardsOrder` and `TestManifestDreadIsARestorePointAtThePickAndAtTheGraveyardCardsOrder`.
- Not restoring `zoneRoute.batchLegs` fails the same three: the mill stops at the Needle and Hama's pick never opens, Crypt Incursion gains nothing, manifest dread never announces itself.
- Not restoring `zoneRoute.discardLegs` fails `TestAKeyedDiscardsThenRunsAfterARestoreMidBatch`; not restoring `entryBatch.discard` fails `TestObstinateBalothsEntryIsARestorePointMidDiscard` (the Baloth's discard is never logged).
- A stop clause that never stops fails `TestAnExileUntilRunIsARestorePointMidRun` (the run passes the nonland card).

## Amendment 2026-10-26 — the mass and single-permanent verbs, their card clauses, a cast permission as data, the mill-amount window and an exchange (#4253, slice 10a)

Slice 9 keyed the route batches but left several things on closures: every caller whose "then" read something a tail could not carry yet, the mass and single-permanent verbs' own `Then` closures, the mill-amount window (`RepEventMill`) and the exit half of an exchange (`zoneRoute.simultaneousEntry`). A table could be undone, but not saved and restored, while it waited on an ordering prompt over one leg of a Fumigate, a Chaos Warp's tuck, an Oblivion Ring's exile, a Goblin Welder's sacrifice or a pair of mill-amount replacements.

**Decision: the clause is a registered tail on the keyed doors slice 9 built, and what it reads is carried as data, within schema v9.** Nothing is renamed or removed. Each verb keeps its closure field beside the new one, so a caller not moved here keeps its closure door, and its frame is still counted.

- **The verbs.** `DestroyAllMatching`, `ExileAllMatching`, `BounceAllMatching`, `ReturnAllToHand`, `SacrificePermanent`, `BounceToHand` and `PutIntoLibrary` gain `ThenTail game.KeyedTail`, which wins over `Then` when both are set. A mass verb's tail is registered with `MassTail`, or with `MassTailOf` for a body that reads the tail's own N, Carry or Word. It is told the pre-move copies of what went this way (CR 603.10). A single-card door's tail is told the card when it went this way and nothing when it did not (`oneWentThisWay`, CR 400.7). `ExileThenIfItWas` gains `Keyed`: `IfItWasTail` registers both branches as one tail, with the answer to `Was` as its N. `SacrificeThisThen` and `ExileThisThen` take a key and register their "if you do" once, from the card's init. `ExileTargetThenTokenCopy` takes a tail registered with `ExileThenTokenCopyTail`, which builds the exception against the asking item's text (CR 612.2).
- **A cast permission as data.** `KeyedTail.Permission` (`*CastPermission`, written whole through the mirror the game snapshot already uses) carries an exile's grant. Its users are airbend and `ExileWithPermission` (`exile/grant-permission-over-landed`), the free-cast grant helper (`exile/grant-permission-then-offer`), the exile-until-nonland grant (`exile-until-nonland/grant-cast`), Kefka (`exile/kefka-dancing-mad-grant`) and `ExileUntil` (`exile-until/record-return`). `ExileUntil`'s tail also carries the "until this leaves the battlefield" record: the object as Carry and N, and its label as Word. Impulse exile has a keyed door, `ExileTopWithPermissionKeyedForEffect`: the grant is an engine tail (`engine/impulse-exile-granted`), and the caller's tail is its `Next`. Every tail that reads a permission is a new key, so a binary from before the field refuses the file instead of dropping the grant.
- **The mill-amount window** is keyed (`replacement-resume/mill`). `MillPlayer`, `MillCount` and `mill` move from gate to carried. The tail's data half is written as `millTail`: the destination, `allMoved`, whether a keyed door sequenced the mill, its keyed tail and its keyed "until" run. A tail with a closure `then` still gates.
- **An exchange.** The settled entry an exchange's exit lands with (`settledExchangeEntry`, already plain data) is written beside the route (`zoneRoute.exchange`) under `replacement-resume/move-exchange`. It has a key of its own because a binary from before it knows the move key and would drop the entry. `replacementEventKeyable` no longer refuses a route because of `simultaneousEntry`.

**Classification re-checked** (`replacementEventFields`): `MillPlayer`, `MillCount` and `mill` are carried. The round-trip sample now sets them, an exchange's entry and a keyed tail's permission. The gate test keys a mill window with a keyed tail or none, and an exchange's exit. It keeps counted a mill window with a closure `then` and an exchange whose exit has one. The refusal test adds an exchange under the move and move-tail keys, a mill under the move key, and an unknown tail or stop clause in a mill window.

**Callers moved.**

- The mass verbs' users: Fumigate, Avenge (`destroyAllCreaturesGainLifeForEach`) and Ob Nixilis, the Ascended (these three share `mass/gain-life-for-each`), Bane of Progress, Blood Money, Kaya's Wrath, Phyrexian Rebirth, Starfall Invocation, The Battle of Bywater, Genesis of the Daleks, the Settle-the-Wreckage helper, Mass Polymorph, Sunfall, Overwrite the Multiverse, Synthetic Destiny and Flood of Tears.
- The single verbs' users: Acererak, Arcum Dagsson, Boomerang Basics, Caustic Bronco, Glitch Interpreter, Unnerving Grasp, River's Grasp, Sorin, Grim Nemesis, Stronghold Arena, Ogre-Head Helm (`then/if-it-went-run-steps`), Lembas, Oust, and every `SacrificeThisThen` and `ExileThisThen` card (Ajani's Last Stand, Dark Depths, Deadly Designs, Plague Boiler, Mazemind Tome, Nine Lives). River's Grasp's mana spent rides the tail, because an asked item does not carry its payment.
- The direct destroy, sacrifice, bounce, tuck and mill callers: Boseiju, Chaos Warp, Coercive Portal, Echo of Eons (and Game Plan and Temporal Cascade, which share its helper), Aetherspouts, Terminus and Trial of a Time Lord (these three share `tuck/each-owner-orders`), Guff Rewrites History, Horses of the Bruinen, Intuition's reveal-pick helper (`then/shuffle`), Lich-Knights' Conquest, Megatron, Midnight Clock, Prophesied End, Reality Scramble, Serene Remembrance, Shatter the Oath, Soothing of Sméagol, Sorin, Lord of Innistrad, Star Athlete, Stay Hidden, Stay Silent, Sylvan Library, Synth Eradicator, The Falcon, This Is How It Ends, Tibalt's Trickery, Fateful Tempest, Twisted Fates, Valakut Exploration, Volcanic Offering and Zoyowa's Justice. Serene Remembrance and Teferi, Temporal Pilgrim share `then/shuffle-each-carried`. The sacrificed-one runs (`RegisterSacrificedOneRun`) put the run's carry, its one number and the asking item on a `sacrificed-one/<run key>` tail.
- The callers' own closures:
  - Sauron, the Necromancer: the card and Sauron's object ride the tail. The copy's template is read once the card has moved, which does not change its copiable values (CR 707.2).
  - The Scarab God and Ardyn, the Usurper.
  - Scavenging Ooze and Lion Sash.
  - Locke, Treasure Hunter's per-seat mill: the seats are the Carry and the index is N.
  - The Key to the Vault: its pick is now a registered `choose_cards` continuation too.
  - Something Worth Saving's mill and Doomsday Excruciator's per-player chain.
  - The impulse exiles: Cait Sith, Bonehoard Dracosaur and the budgeted `ExileTopWithPermission`.
  - Hostage Taker and the Oblivion Ring family, through `ExileUntil`.

**Still a closure** (the frame is counted, as before), with the reason:

- Sweep batch 01's files, which another builder has open (#4340):
  - `chain_of_vapor.go` and `diviner_of_victory.go`: `BounceToHand.Then`.
  - `culling_ritual.go`, `deadly_tempest.go` and `elesh_norn_the_argent_etchings.go`: `DestroyAllMatching.Then`.
  - `disturbing_mirth.go` and `emergent_ultimatum.go`: direct closure doors.
  - `cling_to_dust.go` and `deluge_of_the_dead.go`: `ExileThenIfItWas.Then`. `Keyed` is ready.
  - `coin_of_fate.go`: `PutIntoLibrary.Then`. `ThenTail` is ready.
  - `dredge.go`: dredge's `done`.
  - `each_player_in_turn.go`: the chain behind Consuming Aberration and Tasha's Hideous Laughter, and the chain's closure callers in `batch14_helpers.go`, `batch27_helpers.go` and `ExileTopWithPermission.ApplyThen`.
- `braids_arisen_nightmare.go`: sweep batch 00 (#4339) rewrites the function.
- `resolution_choice.go` (`SacrificeChoice`): slice 10b's prompt primitives.
- A sacrifice or bounce inside a pick that is itself a closure: Shadow, Mysterious Assassin, The Gitrog, Ravenous Ride, and Teferi, Temporal Pilgrim's pick (its bounce and tuck are keyed). The pick has to be keyed first.
- `permanents_pick_keyed.go`'s `Sacrifice: true`: its continuation reads the run's `RunDone` (each seat's landed list), which a tail does not carry.
- `RegisterSacrificedOneRun` keeps the closure door for a run with more than one number. No card has one.
- `ExileUntil` with a `Then` (Abdel Adrian) or an event "until" (Palace Jailer): neither the event's condition nor the clause is on a tail.
- The `choose_cards` picks after a mill (`takeOneIntoYourHand`, `rfSpellBMayTakeFromMilled`): the mill's tail is keyed, but the pick it queues is not.
- The closure doors themselves, which the callers above and the tests still use.

**Compatibility.** Schema v9 gains `keyedTail.permission` (everywhere a keyed tail is written), the mill window's `millPlayer`, `millCount` and `millTail`, and `zoneRoute.exchange`, recorded with `-update-shape`. No fixture is edited. 85 lines are appended to the ledger, never renamed or reused: 82 `tail`, 2 `resume` (`replacement-resume/mill`, `replacement-resume/move-exchange`) and 1 `choose` (`choose-cards/the-key-to-the-vault`). No closure route is added: the permission, the mill tail and the exchange entry are data. No ceiling moves.

**Tests** (`effects/mass_route_restore_test.go`). Each takes a strict restore at an open ordering prompt and answers it on the restored table:

- Fumigate at its second creature's destruction: 2 life after.
- Sunfall mid-sweep: the Incubator follows.
- `ReturnAllToHand`, `BounceToHand` and `SacrificePermanent` with a keyed "then", each told what went.
- Chaos Warp at the tuck: the owner shuffles, reveals the Needle and puts it back onto the battlefield.
- Terminus at its second tuck: the owner's bottom-order prompt over both cards opens.
- Oblivion Ring at its exile: destroying the Ring brings the card back, so the record came off the disk.
- Airbend at its exile: the owner holds the permission.
- Goblin Welder's exchange at its exit (`replacement-resume/move-exchange`): the returning artifact lands.
- Two mill-amount replacements over a keyed mill of one (`replacement-resume/mill`): three cards are milled and the tail is told them.

`game/replacement_resume_keyed_test.go` covers the classification changes above.

**Back-outs**, each restored:

- Not restoring the exchange's entry (`restoreExchangeEntry`) fails `TestAnExchangeIsARestorePointAtItsExit`: the returning artifact never lands.
- Not restoring the mill window's tail (`restoreMillTail`) fails `TestAMillAmountWindowIsARestorePoint`: the keyed "then" never runs.
- Not restoring a keyed tail's permission (`restoreKeyedTail`) fails `TestAirbendsGrantSurvivesARestoreAtTheExile`: there is no permission over the exiled card.

## Amendment 2026-10-26 — the card-name choice, the choose-a-source prompt, the land-mana walk and a draw-instead body's `done` are data (#4253, slice 10c)

Four prompts and continuations still held a Go closure that a restore point cannot carry. Each now has a keyed form, additive beside the old one, and its callers have moved. No event, no resume frame and no closure route is added, and no ceiling moves.

**The card-name choice.** `QueueCardNameChoiceThenForEffect` took a closure and rode the colour prompt's `chooseValueResume` frame. `QueueCardNameChoiceKeyedForEffect(chooser, source, reason, tail)` takes a registered tail (`game.RegisterTail`) and its data. The prompt carries it as `PendingChoice.nameThen` (written as `pendingChoices[].nameThen`, its key on `pickThen` so an older binary refuses the file), and the answer runs a copy of the tail with the chosen name as its `Word`, under the cause the prompt was queued under. The closure door is removed: Demonic Consultation (`then/demonic-consultation-named`, the asking spell riding the tail as `ItemTail`) and Tamiyo, Collector of Tales (`then/tamiyo-collector-named`) were its only callers.

**The choose-a-source prompt.** `ChooseSourcePrompt.Then` was a closure on a `chooseCardsFrame`. `choose_source` now rides the keyed `choose_cards` machinery: `game.RegisterChooseSourceThen(key, fn)` registers a continuation (ledgered `choose <key>`) handed the source as it is now (`ChosenSource.Ref`, `Zone`, the zero ref when no source could be chosen or the chooser left) with `Carry`, `Word`, `Nums` and `Asked` as the card put them. Most callers only make a shield, so the three shield descriptions are plain data the engine completes itself: `ChooseSourcePrompt.Shield` (`game.SourceShield`, one of `NextDamageShield`, `DamageShield`, `DamageRedirection`) is carried as `pendingChoices[].sourceShield` (each wire form beside its follow-up body's key, which `BodyRef` keeps out of JSON) and finished by the engine's `choose-source/shield`. `shieldSourcePick.resolve` takes the shield, so the Circles and Runes of Protection, Deflecting Palm, Harm's Way, Beacon of Destiny, Ajani's Aid and every other `PreventNextDamageFromSource`, `PreventDamageFromSource` and `RedirectDamage` with `Choose` are keyed with no card edit. Desperate Gambit registers `choose-source/desperate-gambit` (the caster and its stack item in Carry). The closure `Then` is removed from the prompt.

**The land-mana walk.** `ActivateAManaAbilityOfEachLand` held the lands still to visit in a `landManaWalk` value its option pick's closure captured. The walk is now the option pick's data: `Carry` is the land asked about, then the lands still to visit, then the deferred ones; `Nums` is how many are still to visit and whether this is the second pass; `Words` is the card, the tail's key and the labels of options already refused. `OptionPickPrompt` and `PickOption` gain `Words` and `Nums` (`PendingChoice.PickWords`, `PickNums`, handed back as `OptionPicked.Words`, `Nums`), and `OptionPicked.Carry` is unchanged. The answer asks the land for its options again (the board has not moved), takes the chosen one by index and label, and a refusal asks again without it. `Then` is a registered tail (`RegisterLandManaThen`), run with the card's controller and source and the lost mana written as its `Word` and its total as its amount: Drain Power (`then/drain-power-add-lost-mana`) and Pygmy Hippo (`then/pygmy-hippo-schedule-lost-mana`).

**A draw-instead body's `done`.** `DrawInsteadFunc` was handed `done func(*Game) error`, a closure over a copy of the draw's frame that a prompt's continuation captured. It is handed a `game.DrawDone`, a value with two forms. Inline, it holds the frame by value and `Run` pays what the replaced draw still owes (the draws after it, the instruction's `drawThen`). A body that asks parks it: `Park(g)` stores the tail as plain data on the game (`Game.parkedDraws`: the drawing player, the expanded draws still to perform, the count after this one and the `DrawThen` by key; written as `GameSnapshot.parkedDraws`) and returns an ID the body puts on its prompt's `Carry`; `game.DrawDoneByID` gives the handle back and `Run` pays it once and forgets it. Undo clones the parked tails. Forbidden Crypt's and The Necrobloom's graveyard picks (`choose-cards/draw-instead-graveyard-return`, `choose-cards/necrobloom-dredge-pick`) and Underrealm Lich's look (`choose-cards/underrealm-lich-take`, the looked-at cards after the ID in Carry) are keyed `choose_cards` picks. A parked tail whose prompt is dropped (its chooser left) stays, as inert data, until the game ends: the closure it replaces was dropped with the prompt and paid nothing either.

**Still a closure.** Dredge's own body (`dredgeBody`) mills with `MillToZoneThenForEffect`, whose `then` closure returns the card and pays `done`. A mill that pauses (a commander offered the command zone, CR 903.9) is the only prompt it can open, and the mill's continuation is the route-batch work of slice 9 (`MillToZoneKeyedForEffect`); the `done` it pays is data now, so the move is one tail. `NextTimeFlip.queue`'s coin call (Desperate Gambit, Impulsive Maneuvers) is `CoinFlipSpec.Then`, a primitive of slice 10b. `TakeFromLibraryToHandThenForEffect`'s `report` closure in `finishTake` (the card moves to hand) is slice 8's look-and-take door.

**Compatibility.** Four additive snapshot fields within v9, recorded with `-update-shape` (`pendingChoices[].nameThen`, `pendingChoices[].sourceShield`, `parkedDraws`), no fixture edited, and ten keys appended to the ledger (four `tail`, one `option`, five `choose`). A restore refuses a tail, a choose key or a shield follow-up body this binary does not have.

**Tests.** `effects/sweep_10c_restore_test.go` (Demonic Consultation's and Tamiyo's name prompts), `sweep_10c_land_mana_restore_test.go` (Drain Power over two cities and a forest, restored at each question, and a filter land on the second pass), `sweep_10c_choose_source_restore_test.go` (Desperate Gambit, Circle of Protection: Red, Deflecting Palm with its follow-up, Harm's Way's redirection) and `sweep_10c_draw_done_restore_test.go` (Underrealm Lich over "draw two, then discard" restored at each pick, Forbidden Crypt, The Necrobloom's dredge, and the parked tails' round trip), each a strict restore with the prompt open, answered on the restored table. `game/choose_source_keyed_test.go` covers the prompt's data, a chooser's departure, the refusals and the shields' wire.

**Back-outs**, each restored:

- Not writing `nameThen` fails `TestDemonicConsultationNamePromptIsARestorePoint` and `TestTamiyoNamePromptIsARestorePoint`.
- Not restoring `sourceShield` fails `TestChooseSourceShieldsSurviveARestore`, `TestCircleOfProtectionSourcePromptIsARestorePoint` and the other shield restores.
- Not restoring `parkedDraws` fails `TestUnderrealmLichPickIsARestorePointAndOwesTheRestOfTheDraw`, `TestForbiddenCryptPickIsARestorePoint` and `TestNecrobloomDredgePickIsARestorePoint`.
- Dropping the walk's `Carry` from the land question fails `TestDrainPowerWalkIsARestorePointAtEachQuestion`.

## Amendment 2026-10-26 — the prompt-level primitives take their rest of the effect as data (#4253, slice 10b)

The closure sweep (#4253's batches) found the same handful of catalog primitives under most of its leftovers: each queued a prompt whose continuation was a Go closure, whatever the caller passed, so no caller could be keyed until the primitive was. This slice gives each a keyed form beside the closure form (the closure form keeps working for callers not yet moved) and moves the callers the sweep named. A primitive's keyed form is taken whenever the caller passes no closure, so callers that pass nothing at all (a bare `SacrificeChoice`, `Populate{}`, `TheRingTemptsYou{}`, `Proliferate{}`, `FlipACoin`, a cumulative upkeep's coins, Misleading Signpost) became restore points without being edited.

**New keyed forms.**

- **Coin flips.** `game.RegisterCoinFlipThen` (ledgered `coinflip <key>`) and `CoinFlipSpec.ThenKey` with `Carry`, `Nums`, `Words` and `Asked`; the call's own data (flipper, coins, stop rule, wins) already rode the prompt. A flip with no continuation is keyed under the engine's `coin-flip/nothing`. `effects.CoinFlipThen` runs the body against the asking item. Callers: Fighting Chance, Invert Polarity, The Gold Saucer, Krark, the Thumbless, Plasma Caster, Goblin Psychopath, `NextTimeFlip` (Desperate Gambit, Impulsive Maneuvers) and Breeches, the Blastmaker.
- **Attack reselection** (CR 508.7). A `ReselectAttackPrompt` with no `Then` is a keyed option pick, `option-pick/reselect-attack`, the attacker first in its carry; `Next` lists the attackers still to ask about, so Windshaper Planetar's "for each attacking creature" chain is data. Misleading Signpost and Portal Mage needed no edit.
- **SacrificeChoice.** `ThenTail`; with no `Then`, the pick is `choose-cards/sacrifice-choice`, carrying the tail (`ChooseCardsPrompt.Tail`, slice 8) and re-checking the battlefield as the closure's `Zone` did. It still asks over a single candidate. Callers moved: Ob Nixilis, Unshackled (`then/change-life`) and High-Society Hunter; Gatekeeper of Malakir, Indulgent Tormentor, Mana Vortex, Michiko Konda, Mogis and the sacrifice-unless-land helper pass no `Then` and are keyed as they stand.
- **Bolster.** `ThenTail`, told the chosen creature; the existing `choose-cards/bolster` pick now carries the tail and the asking item. Optimus Prime, Autobot Leader's trample and convert is `then/optimus-prime-bolstered`.
- **PutFromLibraryOntoBattlefield's own pick.** With no `Validate`, `CountersFor` or `Counters`, the pick is `choose-cards/put-from-library-onto-battlefield`: "tapped" is its number and the put's `ThenTail` its tail, through the keyed library door.
- **Pile splits.** `PileSplitPrompt.ThenTail` and `PileSplit.ThenTail` (registered with `effects.PileTail`): the split is a keyed reveal pick (`choose-cards/pile-split`) and the pick a keyed option pick (`option-pick/pile-split-take`, the two piles in its carry), and the tail is told the pile taken then the pile left, with how many were taken as its amount. A face-down split reveals its face-up pile as before. Callers: Fact or Fiction, Liliana of the Veil and the face-down piles helper (Atris, Fortune's Favor, Curator of Destinies, Riddles in the Dark: `then/face-down-piles-to-hand`; Sauron's Ransom: `then/saurons-ransom-take`, its opponent `option-pick/saurons-ransom-splitter`).
- **Populate.** `ThenTail`, told the tokens created; with no `Then` and no `Except`, the pick is `choose-cards/populate`. Full Flowering's next populate is `then/full-flowering-populate-again`, the populates still owed as its number.
- **The Ring tempts you.** `game.RingTemptsKeyedForEffect` and `TheRingTemptsYou.ThenTail` (registered with `effects.RingTail`, told the Ring-bearer); the ring_bearer prompt is `choose-cards/ring-bearer`. Callers: Galadriel, Elven-Queen, Frodo, Adventurous Hobbit, The One Ring to Rule Them All's chapter I, Ringsight and The Ring Goes South.
- **Proliferate.** `game.ProliferateChoosingKeyedForEffect` and `Proliferate.ThenTail`. The choice is `choose-cards/proliferate` (the proliferates still owed as its number, the rest as its tail), and the walk over the chosen permanents and players is one engine tail, `engine/proliferate-step`, that places one counter with the position after it as that counter's tail: the targets (permanents first), the target and counter kind in turn, and the kinds the target had when its turn came (`KeyedTail.Nums` and `KeyedTail.Words`, new), so a counter's CR 616 order prompt is a restore point too. The player half uses `addPlayerCounterByKeyedLocked`, the keyed twin of `addPlayerCounterByThenLocked`. Steady Progress (`then/draw-n-cards`), Tam, Mindful First-Year and Tromell (`then/proliferate-again`) moved.
- **ChoosePlayer.** One keyed form: `ChoosePlayer.ThenKey` and `Carry`, the asking item on the prompt (`ChoosePlayerPrompt.Asked`), and `effects.ChoosePlayerThen`, which records the answer on the copy of the item the body runs against (`game.RecordChosenPlayerForEffect`). `AskedItem` now carries the item's `Payload`, so a later question reads every answer before it: Gluntch, the Bestower's "a second player" excludes the first after a restore. Gluntch's four questions are keyed (`option-pick/gluntch-the-bestower-first`, `-second`, `-third`, `choose-cards/gluntch-the-bestower-creature`); its ledgered `then-steps/gluntch-the-bestower-*` steps are unchanged. Sweep batch 01's `ChoosePlayer{ThenKey, Carry}` is this form, and its two callers register with `ChoosePlayerThen` under their keys (`option-pick/coin-of-fate-opponent`, `option-pick/emergent-ultimatum-opponent`). Sweep batch 02's `ChoosePlayerKeyed` and `ChoosePlayerThen` are folded into it (its callers, flicker's opponent and the face-down piles' opponent, keep their keys `option-pick/flicker-return-under-an-opponent` and `option-pick/face-down-piles-*`), and its `itemChoice` is now a thin alias of batch 00's `askedPick`.
- **Talara's Bane.** `RevealedPick.DoneTail`, `engine/revealed-pick-done`: the move of the chosen cards as data, so the gain is `ChangePlayerLifeKeyedForEffect` and its CR 616 order prompt is a restore point.
- **Amass.** The keyword action's frame carries the Army token template (through the card mirror, as a token group's is) and the creature type (`keywordActionTail` snapshot `armyToken`, `armySubtype`), so a paused amass is keyed. A template the mirror cannot write keeps the frame off the disk.
- **Surveil count.** A look-at's keyed tail is told how many cards went back on top (`TailOutcome.Amount`); Starving Revenant's "for each card you put on top" is `then/starving-revenant-kept`.
- **Expressive Iteration.** The bottom card's order prompt takes `PutInLibrarySpec.ThenTail`, `then/expressive-iteration-exile`.

**Engine plumbing.** `OptionPickPrompt` and `OptionPicked` gain `Nums` and `Tail` (on the prompt, `PickNums` and `pickTail`); `pickTail` is written for a reveal pick, a proliferate, a Ring-bearer choice and an option pick as well as a choose_cards pick (`carriesPickTail`), and the keys it names are checked on restore. `isKeyedChooseCards` admits a keyed proliferate and Ring-bearer choice.

**Still a closure.**

- `DealDamageToPlayerThenForEffect` (Screaming Nemesis's "can't gain life" in batch35): a damage event's frame is never data (`damageTail` is a gate field: it holds the source's last-known characteristics, its lifelink and deathtouch), so keying the "then" alone would not make a table restorable. It needs the damage frame written first.
- `ExileSpellThenForEffect` (Aven Interrupter's plot): the exit rides a single zone route's `then`, the route batches' seam (slice 9).
- `SacrificeChoice`'s and Breeches's sacrifice itself: `SacrificeAllThenForEffect` is a route batch with a closure; it pauses only on a sacrificed commander's CR 903.9 offer, and moves with slice 9's keyed sacrifice door.
- Callers whose own closure sits outside the primitive: Punisher's and Read the Runes's repeated option picks (their `PickOption.Then` chains), Do or Die (sweep batch 01), and `ProliferateChoosingThenForEffect` (Ripples of Potential, which reads the log since a captured event number).
- The closure forms of every primitive above, kept for the callers not yet moved.

**Compatibility.** Within schema v9, additive and recorded with `-update-shape`: `AskedItem.payload`, `keyedTailSnapshot.nums` and `.words`, `keywordActionTailSnapshot.armyToken` and `.armySubtype`, and `pickTail` on more prompt kinds. No fixture is edited. New ledger lines (`coinflip`, `choose`, `option`, `tail`) are appended, never renamed or reused; an older binary refuses a file naming one. No closure route is added and no ceiling moves.

**Tests.** `effects/prompt_primitives_restore_test.go` and `prompt_primitives_keyed_restore_test.go`, each a strict restore with the prompt open, answered on the restored table: Krark's coin call, a bare coin flip, Windshaper Planetar at both questions, Starving Revenant's surveil, Talara's Bane at the gain's order prompt, a SacrificeChoice over one candidate, a Bolster over a tie with its tail, Full Flowering at both populates, a Ring-bearer choice with Galadriel's tail, Steady Progress under Tekuthal at both proliferates, a proliferated counter at its order prompt, Fact or Fiction at the split and the pick, and Gluntch at all four questions. `game/replacement_resume_keyed_test.go` checks the amass frame's Army round-trips and that a template the mirror cannot write is refused.

**Back-outs**, each restored:

- Always giving a coin call its closure frame fails `TestABareCoinFlipIsARestorePoint`.
- Taking the keyed branch out of the proliferate arm fails `TestSteadyProgressProliferatesAreRestorePoints`.
- Not recording the chosen player in `ChoosePlayerThen` fails `TestGluntchIsARestorePointAtEveryQuestion`.

## Amendment 2026-10-26 — "exile target spell", an "until" exile's "then" and a damage event's frame are data (#4253)

Slice 10b left two primitives as closures because neither could be keyed by its "then" alone: `ExileSpellThenForEffect`, whose continuation rode a single route's `then`, and `DealDamageToPlayerThenForEffect`, whose damage event was never written to a restore point. `ExileUntil` took its keyed path (slice 10a) only when the caller passed no `Then`, so a caller counting the exiles (Abdel Adrian) stayed a closure. Each now has a keyed form beside the closure form, taken when the caller passes no closure.

**New keyed forms.**

- **"Exile target spell."** `Game.ExileSpellKeyedForEffect` and `ExileTargetSpell.ThenTail` (`exile_spell_keyed.go`). The exit is the route the closure form builds (`spellExitRouteLocked`: the stack record retired, flashback's CR 702.34a exile applied), riding as a one-leg route batch (`zoneRoute.batchLegs`, slice 9), so a CR 616 prompt over the move is the existing `replacement-resume/move-batch` frame. The tail is told the spell when it is in exile once the move settles (CR 400.7) and nothing when it is not: it went to the command zone instead (CR 903.9), or had already left the stack. A bare `ExileTargetSpell` is the plain exile. Callers: Mindbreak Trap (`then/mindbreak-trap-exile-rest`, the spells still to exile as its `Carry`) and Aven Interrupter (`then/aven-interrupter-plot`).
- **An "until" exile's "then."** `ExileUntil.ThenTail` rides the record of the return (`exile-until/record-return`) as its `Next`, told the card when it was exiled, after the grant and the record are written; it does not run when the "until" event had already happened (CR 610.3), as `Then` does not. The record tail now runs its `Next` on every outcome; a file written before carries none. Caller: Abdel Adrian, Gorion's Ward (`then/abdel-adrian-exiled-one`: the picks left as `Carry`, the count as `N`, the asking item as `Asked`).
- **Damage to a player.** `Game.DealDamageToPlayerKeyedForEffect` and `damageTail.keyed`: a registered tail told the player as `IDs` and the damage dealt as `Amount`, on every terminal outcome the closure is told (nothing dealt, a player who has left, prevented, replaced away). Caller: Screaming Nemesis (`then/screaming-nemesis-cant-gain-life`, the player as its `Carry`).

**A damage event's frame** (`damage_keyed.go`). The damage fields of `ReplacementEvent` (`DamageSource`, `DamageTarget`, `DamageAmount`, `DamageInstance`, `SourceLKI`) and `damageTail`'s data half (its kind, actor, the source's last-known characteristics, deathtouch, lifelink, commander source, infect/wither/toxic result, controller, the instruction's CR 615.12 marks, the source's own "can't be prevented", whether this event ends its instance, and the keyed tail) are now carried, under a key of its own, `replacement-resume/damage`: no binary before it keyed a damage event at all. A frame stays a closure, counted by the census, when its tail holds a closure `then`, when it is combat damage (`IsCombatDamage` stays a gate; the step it belongs to is not data), when it carries redirected parts or was released from a shield division, when it is the sandbox's manual mark, or when a shield division or a redirection order is held for its instance (neither is written to a restore point). A rebuilt frame moves the damage-instance counter past its instance.

**A parked damage continuation.** When the event ends its instance and a prevention follow-up of that instance asks (#2040), a keyed tail is parked as data (`followUpPark.keyed`, written as `GameSnapshot.FollowUpParks`), told the target and the damage dealt when the park resumes. A closure park is counted as before. Restore moves the instance counter past every park's instance.

**Still a closure.** `ExileSpellThenForEffect`, `ExileUntil.Then`, `DealDamageToPlayerThenForEffect` and every other damage `...ThenForEffect` door (creatures, `DealDamageEachThenForEffect`), kept for their callers; combat damage frames. An event-conditioned `ExileUntil` (Palace Jailer's monarch) with a `ThenTail` runs it from its closure frame.

**Compatibility.** Within schema v9, additive and recorded with `-update-shape`: `replacementEventSnapshot`'s damage fields and `damageTail`, and `GameSnapshot.followUpParks`. No fixture is edited. New ledger lines are appended (`resume replacement-resume/damage` and four `tail` keys); an older binary refuses a file naming one. No closure route is added and no ceiling moves.

**Tests.** `effects/sweep_k3_restore_test.go`, each a strict restore with a CR 616 ordering prompt open, answered on the restored table: Mindbreak Trap at its first target's exile (the second target exiled after the answer), Aven Interrupter's exile (plotted after the answer), Abdel Adrian at his first pick's exile (both exiled, two Soldiers, both back when he leaves) and Screaming Nemesis's reflected damage (dealt, and the player can't gain life, after the answer). `game/damage_keyed_test.go` checks that a held shield division or redirection order keeps a damage frame off the disk and that a keyed park round-trips and runs; `game/replacement_resume_keyed_test.go` round-trips the damage fields and lists the damage frames that are and are not keyed.

**Back-outs**, each restored:

- Putting Mindbreak Trap back on `ExileTargetSpell.Then` fails `TestAMindbreakTrapRunIsARestorePointAtItsFirstExile` (the ordering prompt's frame is a closure again).
- Not restoring a damage event's fields (`restoreDamageEvent`) fails `TestAScreamingNemesisDamageOrderIsARestorePoint`: the restored answer deals nothing and the player can still gain life.
- Staging a damage event that carries a keyed tail (the shield-division group, ADR 0108 §7) would drop it; `stageDamageEventLocked` refuses one, as it refuses a closure, and `TestStagedDamageCarriesTheWholeTail` names the field.

## Amendment 2026-10-27 — the damage continuations, a put's pick and the proliferate report are data, and their closure doors are gone (#4253)

The amendment above keyed damage to a player and left the other damage `...ThenForEffect` doors as closures, and slice 10b keyed `PutFromLibraryOntoBattlefield`'s pick only when it had no set rule and no counters. Those were the last callers of their closure forms; each now has a keyed form, and the closure form is deleted.

**New keyed forms.**

- **Damage to a permanent.** `Game.DealDamageToCreatureKeyedForEffect`: the permanent-target sibling of `DealDamageToPlayerKeyedForEffect`, its registered tail told the permanent as `IDs` and the damage dealt as `Amount` on every terminal outcome. Caller: Ballista Wielder (`then/ballista-wielder-cant-block`).
- **Damage to each of several.** `Game.DealDamageEachKeyedForEffect` (`damage_each_keyed.go`): the Each walk on a data tail, the damage twin of `LoseLifeEachKeyedForEffect`. The walk (`damageEachRun`: the recipients still to be dealt damage, the amount, the running total, the walk's damage instance and whether it ended it, and the effect's tail) rides each leg's damage tail as `damageTail.each`, so the leg's event is data (`damageEventIsData`) and its CR 616 frame is the existing `replacement-resume/damage`. The tail is told the total as `Amount` and no `IDs`. When the walk's own instance ends on a prevention follow-up's prompt (#2040), the tail is parked as data (`followUpPark.keyed` with no target). A walk that must first divide a charged shield (ADR 0108 §7) still asks on the closure `divide_shield` prompt, so that prompt is not a restore point. Callers: Creeping Bloodsucker's family and Rite of Consumption (the shared `then/gain-life-equal-to-damage-dealt`), Mob Verdict (`then/mob-verdict-next-strike`, the voters still to strike as `Carry`), Reckless Endeavor (`then/reckless-endeavor-treasures`), Breaking of the Fellowship and Ranger's Firebrand (the existing `the-ring/tempts-you-next`, the item as `Asked`), and with a zero tail Lim-Dûl's Hex, Trailblazer's Torch, Chandra, Torch of Defiance and Huntmaster of the Fells.
- **The proliferate report.** `Game.ProliferateChoosingThenKeyedForEffect`: the keyed proliferate (slice 10b) with an engine tail (`engine/proliferated-since`) that reads what got a counter off the log from the event number it carries (`N`) and runs the card's tail told it: the permanents then the players as `IDs`, the number of permanents as `Amount`. Caller: Ripples of Potential (`then/ripples-of-potential-proliferated`).
- **A put from among revealed or looked-at cards.** `PutFromLibraryOntoBattlefield`'s pick is always keyed. Its set rule is `Rule`, a `RegisterPutRule` (the put's own continuation registered under the rule's key with `game.RegisterChooseCardsThenRule`), and its counters are `Counters`, a `PutCounters` (a kind, a count, and an optional "if its mana value is N or less" gate read off the picked card in the library), carried as the pick's word and numbers. Callers: Ojer Kaslem (`choose-cards/put-from-library-ojer-kaslem-creature-and-or-land`), Ao, the Dawn Sky (`choose-cards/put-from-library-ao-the-dawn-sky-total-mana-value-4`), Turntimber Symbiosis (gated counters) and the Undercity's Throne of the Dead Three (counters).

**Deleted**, with no non-test caller left: `Game.DealDamageToCreatureThenForEffect`, `Game.DealDamageEachThenForEffect`, `Game.ProliferateChoosingThenForEffect`, and `PutFromLibraryOntoBattlefield.Validate` and `.CountersFor`; `Counters` changed from a map to `PutCounters`. Their tests ask through the keyed forms and hear the continuation through registered test tails. `DealDamageEachEachThenForEffect` (a per-recipient closure, `exile_if_dies.go`, `exile_if_dies_g3.go`, `red_suns_zenith.go`) is unchanged.

**Compatibility.** Within schema v9, additive and recorded with `-update-shape`: `damageTailSnapshot.each`. No fixture is edited. A put pick written before this carries `[tapped]` alone and restores as before. New ledger lines are appended (two `choose` keys and six `tail` keys); an older binary refuses a file naming one. No closure route is added and no ceiling moves.

**Tests.** `effects/sweep_x_restore_test.go`, each a strict restore answered on the restored table: Ranger's Firebrand and Creeping Bloodsucker paused on a CR 616 ordering prompt over one leg (the rest of the walk dealt and the tempt or the total gain after the answer), Ballista Wielder's ping (the creature can't block after the answer), Ripples of Potential at its proliferate (the phase-out pick offers what got a counter), Turntimber Symbiosis at its pick (three counters on a mana value 3 creature, none on a 5) and Ojer Kaslem at its pick (two creatures refused, a creature and a land put). `game/damage_each_keyed_test.go` checks that a walk paused on a leg is written with the rest of the walk and that the keyed creature door tells its tail the permanent and the damage.

**Back-out**, restored: not writing a damage tail's walk (`snapshotDamageEvent` without `Each`) fails `TestACreepingBloodsuckerDrainIsARestorePointMidWalk` (after the restored answer the other two opponents take nothing and the controller gains nothing) and `TestAKeyedDamageWalkIsWrittenWithTheRestOfTheWalk` (the restored walk is nil).

## Amendment 2026-10-27 — combat damage frames are data (#4362)

The amendment headed "a damage event's frame are data" kept combat damage a closure frame: `IsCombatDamage` was a gate field and `damageTail`'s combat flag and step tag were not in the mirror. Separately, a combat damage step that holds its damage behind its CR 510.1c / 510.1d `damage_assignment` prompts (#3665, CR 510.2) kept the hold off the disk, so the census counted it. A game paused anywhere in a combat damage step rewound to before the step on a deploy.

**The CR 616 frame.** A combat damage event that waits on a CR 616.1 order prompt is written with the rest of its frame: `replacementResume.event.isCombatDamage`, `damageTail.combat` and `damageTail.combatStep`. `IsCombatDamage` is carried. The frame takes a key of its own, `replacement-resume/combat-damage` (ledgered `resume`), because a binary that keys only noncombat damage would drop the combat fields and deal the answer as noncombat damage: no commander damage and no "deals combat damage" trigger. Restore refuses a combat event under any other key, and a noncombat or tailed event under this one. A combat event with redirected parts is still not written, the same as a noncombat one.

**The held step.** `GameSnapshot.heldCombatDamage` writes the hold: the step's tag, every assignment the step decided without a prompt (source, recipient, amount, and whether it goes to what the attacker is attacking), and each answered prompt with its frame, division and trample excess. Every open `damage_assignment` prompt of the step names `damage-assignment/held-step` in `pickThen`. Without it, a binary from before this would read the prompt as one from before #3665 and deal its answer at once, dropping the rest of the step; with it, that binary refuses the file. Restore refuses the marker with no hold, a hold whose prompt does not name it, and any other key on a `damage_assignment` prompt. A hold with no prompt open is never seen at a capture (the next state check deals it), and is counted if it is.

**What a restore does with damage already dealt.** Nothing new. Damage dealt before the capture is on the board and in the log; nothing is replayed. A held step has dealt nothing, and its restored last answer deals all of it at once, as the unrestored step would. The step's shared damage instance stays transient (ADR 0108 owner decision 4): a paused event keeps the instance written on it, and the rest of a restored step takes a new one.

**Prevention follow-ups.** A follow-up that asks in the combat damage step (#2040, Khârn the Betrayer blocking) was already data, since a combat event owes no continuation to park. It is a restore point when its own prompt is keyed. A test now pins it.

**Compatibility.** Within schema v9, additive and recorded with `-update-shape`. No fixture is edited. One `resume` key is appended to the ledger. No closure route is added and no ceiling moves.

**Tests.** `game/combat_damage_keyed_test.go`, each a strict restore through JSON while the prompt is open, answered on the restored table and checked against the same answer on a table that was never restored: a commander's lifelinking damage to a player on its CR 616 prompt; two attackers at two defenders with two prompts, restored again between the answers; the held step with two multi-blocked attackers and an unblocked one, restored before the first answer and again after it; a first-strike step's CR 616 pause followed by the regular step; and a first-strike step held behind its prompt followed by the regular step. The same file checks the refusals. `effects/combat_damage_keyed_restore_test.go` restores Khârn's question in the combat damage step.

**Back-out**, restored: counting the hold again fails `TestAHeldCombatDamageStepIsARestorePoint`, `TestAHeldFirstStrikeStepIsARestorePoint` and `TestCombatDamageKeysAreRefusedOutOfPlace`. Gating combat damage in `damageEventIsData` again fails the CR 616 tests (`TestACombatDamageOrderPromptIsARestorePoint`, `TestSeveralPausedCombatDamageEventsAreARestorePoint`, `TestAFirstStrikeCombatDamagePauseIsARestorePoint`) and the refusal test. Dropping the combat fields on restore deals the restored answer as noncombat damage (commander damage 0, no combat event) and fails `TestReplacementEventMirrorRoundTrips`. Dropping the key check lets a combat frame restore under the plain damage key.

## Amendment 2026-10-28 — a damage event's redirected parts are data (#4404)

A charged redirection ("the next 2 damage that would be dealt to you this turn is dealt to any target instead": Harm's Way, the Kor family) that meets a bigger event splits it (ADR 0108 §9). The charge goes to the destination as a part riding the event's tail (`damageTail.redirected`), dealt as the event reaches its terminal outcome, with the effects already applied to it (CR 614.5). When the rest of the event then waited on a CR 616.1 order prompt or a "may" (a Blood of the Martyr offer), the part kept the frame off the disk (`damageEventIsData`), so the table rewound on a deploy. That held for noncombat and combat damage alike.

**The part on disk.** Each part is written on the tail's mirror (`damageTail.redirected[]`: the recipient, the amount and the applied effects by ID). The IDs are the ones the frame's own marks use, packed over the object serials the snapshot writes (`replacementSerials`), so they name the same effects on the restored table.

**Keys.** A binary that keys damage but not parts would read the frame and drop the part, and the redirected damage would never be dealt. So a frame with parts is written under a key of its own: `replacement-resume/damage-redirected` for noncombat damage and `replacement-resume/combat-damage-redirected` for combat damage (both ledgered `resume`). Restore accepts a damage frame under exactly one key, chosen by its two marks (combat or not, parts or not), and refuses it under any other.

**Compatibility.** Within schema v9, additive and recorded with `-update-shape`. No fixture is edited. Two `resume` keys are appended to the ledger. No closure route is added and no ceiling moves.

**Tests.** `game/damage_redirected_keyed_test.go`. Each test takes a strict restore through JSON while the "may" is open, answers it on the restored table, and checks the result against the same answer on a table that was never restored. It covers noncombat damage to a player, answered yes and no, and an attacker's combat damage. The same file checks the refusals and the key each mark selects.

**Back-out**, restored: re-gating parts in `damageEventIsData` fails both restore tests (the table is not a restore point), the refusal test and the key test. Not writing the parts makes restore refuse the frame, because the key no longer matches. Not restoring them leaves the restored event with no part. Dropping the key check lets a frame with parts restore under the plain damage key.

## Amendment 2026-10-28 — tokens entering together and an Attraction's open are data (#4404)

The amendment headed slice 3 keyed a simultaneous entry (`entry_batch_keyed.go`) but left two kinds of batch off the disk. One was created tokens entering together (`TokenCreation.Together`: myriad, Saheeli the Gifted, Gisa the Hellraiser), because their objects live only in `Game.enteringTokens`. The other was an Attraction's open (CR 701.51), because the card entering is in no zone the index reaches except through `Game.attractionEntering`. When one card's entry in such a batch waited on a question (two enters-tapped effects on an opponent's tokens, a token copy with riot), the table rewound on a deploy.

**Tokens.** A keyed frame already writes the staged tokens (`enteringTokens`). Each member now also carries its membership: `entryTail.batch.members[].token`, `.tokenEntry` (the creation's entry clause, the same mirror `tokenEntryRun` uses) and `.attacking`. The creation's synchronous door result (`entryBatch.report`) is not written, for the reason `tokenEntryRun.report` is not: a creation that paused has already returned to its door. A token member's settled event is checked like any other member's, without asking for a token run on its own tail.

**An open.** The rest of an "open N Attractions" (`attractionOpenRun`: the player, the source, the opens left and the card entering) is written on the batch (`entryTail.batch.attraction`). `GameSnapshot.attractionEntering` is written beside a keyed frame and restored before the frames are rebuilt, so the gather sees the card again.

**Keys.** A binary that keys batches but not these would read a token member as a card from no zone, or finish an open as an ordinary batch and lose the opens still to come. So each takes a key of its own, `replacement-resume/move-token-batch` and `replacement-resume/move-attraction-open` (both ledgered `resume`), and restore refuses either batch under the move-tail key. A frozen entry (#4361 S17) over either batch is still counted rather than written: it is named by its action's tail, not by a resume key, so the binaries that know frozen entries could not refuse it.

**Compatibility.** Within schema v9, additive and recorded with `-update-shape`. No fixture is edited. Two `resume` keys are appended to the ledger. No closure route is added and no ceiling moves.

**Tests.** `game/entry_batch_keyed_test.go`. Each restore is strict, through JSON while the prompt is open, answered on the restored table and checked against a table that was never restored. It covers two Goblins created together under two enters-tapped effects, restored at each token's prompt (both land tapped with their counter, together, and the creation's continuation is told both once), and "open two Attractions" under the same effects, restored at each open (both open tapped, two opens announced, the deck down two, the index window closed). The same file checks the refusals, the key each batch takes, the frozen-entry exclusion and the member mirror's round trip.

**Back-out**, restored: gating token members again in `entryBatchKeyable` fails the token restore, the refusal and the key test. Gating the open again fails the open's restore, the refusal and the key test. Not restoring `attractionEntering` fails the open's restore. Not writing a member's token membership makes restore refuse the frame and fails the round trip.

## Amendment 2026-10-29 — a source that leaves in the same simultaneous event still replaces it (#4521)

A wipe destroys every creature at once (CR 608.2f), and a replacement effect only has to exist before the event (CR 614.4). Liesa, Forgotten Archangel's "if a creature an opponent controls would die, exile it instead" exists when Wrath of God's destruction begins, so every opponent's creature in the wipe is exiled, even though Liesa is destroyed by the same event. The engine moves a batch's legs one at a time (`simultaneous.go`), and the gather read only the live battlefield, so a source whose leg moved first took its effect away from every later leg. Head of the Hunt (#4517) and a "destroy all nonland permanents" that catches Rest in Peace had the same gap.

**The gather.** While a battlefield exit batch is open and the event is one of its legs (a move off the battlefield of a batch member), the members that have already left contribute their catalog replacements, read off the pre-move copies the trigger harvester already uses (`departedBatchSourcesLocked`, `simultaneous_replacements.go`). The copy is the object as it was when the event began. A fire-and-forget batch publishes its copies on the game; a keyed batch's copies ride the leg's route (`zoneRoute.simultaneousExit`), which is read first.

**Who orders.** Unchanged. The departed effect joins the gathered set, and CR 616.1 gives the order to the affected object's controller.

**IDs and a pause.** A departed effect is named by its object's serial (§5aj), the one the live walk gave it, and the serial registry's compaction keeps the refs of open batches. `activeReplacement.departed` marks it, and `liveReplacementSourceLocked` fires it from the copy after a pause, since its source left in the event rather than before it. The prompt's label is read from the frame that holds it.

**Restore.** A keyed batch's frame regathers the departed effect from the route's copies, which a restore point already writes (#4253 slice 9). A fire-and-forget leg's event does not carry the batch, so a frame holding a departed effect there is not written (`frameDepartedUnregatherable`) and the table is not a restore point until the prompt is answered.

**Umbra armor keeps its ordering** (`hostsBeforeAttachmentsLocked`). Its effect reads the Aura on the battlefield and its instruction destroys the Aura, so the host's leg must still find the Aura there.

**Compatibility.** Nothing new is written: no snapshot field, no resume key, no fixture edit. No closure route is added and no ceiling moves.

**Tests.** `effects/simultaneous_replacements_test.go`: Wrath of God over Head of the Hunt and three opponents' creatures (all three exiled, three Wolves, Head of the Hunt dies); Wrath of God over Liesa and three opponent creatures (all three exiled, Liesa dies); two Liesas under two players wiped together (each exiles the other); Wrath of God over Dauthi Voidwalker and two opponent creatures (both exiled with a void counter); a single destroy and a destroy after a finished wipe are unchanged; Wrath of God's CR 616 prompt between a departed Liesa and a no-op probe of the opponent's goes to the creature's controller, and the creature is exiled in either order; that fire-and-forget prompt is not written; Fumigate restored at the same prompt, mid-batch, answered on the restored table, with the next leg still replaced and only Liesa counted as destroyed.

**Back-out**, restored: removing the departed gather fails the Head of the Hunt, Liesa, two-Liesa, ordering and Fumigate tests. Not firing a departed source after the pause (`liveReplacementSourceLocked`) fails the ordering test in both orders; the keyed Fumigate restore still passes, because its re-entry regathers the effect from the route's copies. Writing the fire-and-forget frame fails the not-written test. Dropping the departed label fails the ordering and Fumigate tests. Skipping `hostsBeforeAttachmentsLocked` still fails `TestBearUmbraSavesItsCreatureFromAWipeThatAlsoHitsIt` with the Aura first, which is why it stays.

**Not changed: a regeneration after an "exile instead".** Regeneration and umbra armor read `ev.Destruction`, which stays set after a replacement has sent the creature to exile, so either one chosen after Liesa still cancels the move. That is older than this amendment and filed as #4526.

## Amendment 2026-10-29 — a redirect ends the destruction for the rest of the order (#4526)

CR 701.8a: to destroy a permanent is to move it from the battlefield to its owner's graveyard. A replacement that sends the move somewhere else ("exile it instead": Liesa, Rest in Peace, Head of the Hunt, Dauthi Voidwalker, a shuffle-in) has replaced the destruction, and CR 616.1f has the controller choose again among "only replacement or prevention effects that would now be applicable". A regeneration (CR 701.19a), a static regeneration (CR 701.19b), umbra armor (CR 702.89a) and a shield counter (CR 122.1c) replace only a destruction, so they stop applying. The engine kept `ReplacementEvent.Destruction` set (§5d: declared by the route, never derived), so each of them still applied after the redirect, and a shielded creature stayed on the battlefield under a Liesa that had been ordered first.

**The rule.** `runReplaceLocked`, the one door every apply path fires a `Replace` through, compares `ev.NewZone` before and after. If a `RepEventMove` that is a `Destruction` came out of a `Replace` headed somewhere new and not cancelled, `Destruction` is cleared (`endDestructionOnRedirectLocked`, `prevention_then.go`). The four `AppliesTo` readers needed no change, and a catalog replacement written later gets the rule without asking for it. Declared stays declared: nothing derives a destruction from the destination, so the exile-by-default of a departed owner's destruction (§5d) is still a destruction until something moves it.

**The mirror.** A regeneration or umbra armor chosen first cancels the event (§5i), and the loop does not offer the rest.

**What was left alone.** `ReplacementEvent.LeaveCause` is stamped from the route when the event is built and still says "destroy" for a creature a replacement then exiled. It is the event log's word for why the permanent left, not a gate, and is not touched here.

**Compatibility.** No snapshot field, resume key or fixture changes: `Destruction` was already carried by the CR 616 resume mirror, so a restore mid-order sees the cleared flag. No closure route is added.

**Tests.** `effects/destruction_redirect_test.go`, for Liesa and for Rest in Peace: with the exile ordered first, a shielded Bear is exiled and a Bear Umbra's Bear is exiled; with the regeneration shield or umbra armor ordered first, the Bear stays (tapped, shield spent, for the shield; the Aura destroyed, for umbra); a restore at the prompt keeps the order a real choice. `simultaneous_replacements_test.go`'s ordering, not-written and Fumigate restore tests use a real regeneration shield on the Needle in place of the no-op probe the 2026-10-29 amendment above used.

**Back-out**, restored: dropping the `endDestructionOnRedirectLocked` call fails the exile-first tests for both a shield and umbra armor, the restore test, the Liesa ordering test and the Fumigate restore test.

## Amendment 2026-10-29 — a finality counter is an engine rule (#4575)

CR 122.1h: "One or more finality counters on a permanent create a single replacement effect that stops the permanent from going to the graveyard. That effect is 'If this permanent would be put into a graveyard from the battlefield, exile it instead.'" The rule lived only in the two catalog cards that print a finality counter (Grim Repriser, Proctor of Potential), each as a self-replacement on its own `Spec`, so a counter that another card put on a permanent did nothing. Grim Reaper, Lethal Legionnaire returns a card with one.

**The built-in.** `finalityCounterReplacement` (`game/finality_counters.go`) joins `Game.BuiltinReplacements` beside the shield counter's two effects (CR 122.1c, #2000), appended last because a CR 616 prompt names a built-in by its index. Its `AppliesTo` is "a move off the battlefield to a graveyard of a permanent that has a finality counter", read from the live permanent. `Replace` sets the destination to exile. It covers every way a permanent is put into a graveyard (destroy, sacrifice, state-based actions, a wipe's leg, the legend rule), a non-creature permanent, and a token. It is registered once, so any number of counters is one replacement, as CR 122.1h says.

**Ordering.** Not preemptive and not `PureCancel`. The permanent's controller orders it against every other replacement that applies (CR 616.1), through the one gather: a Rest in Peace, a Liesa, a regeneration shield, umbra armor, a Darksteel Colossus. `AppliesTo` also reads `ev.NewZone`, so after another replacement has sent the move anywhere but a graveyard it is no longer applicable (CR 616.1f), exactly as `GraveyardBecomesExile` does. A regeneration chosen first cancels the move and the counter stays on the permanent; the counter chosen first redirects the move to exile, which `runReplaceLocked` already treats as the end of the destruction (the #4526 amendment above), so the shield is not spent. A wipe gathers it per leg like any other built-in; it needs no departed source, since the permanent it reads is the leg's own.

**The trigger-independence check** sets the built-in aside on a board with no finality counter (`anyFinalityCounterLocked`), as it does the shield counter's.

**The cards.** `game.CounterFinality` is the counter's name (and is in `KnownCardCounters`); the cards' `"finality"` string is that constant. Grim Repriser and Proctor of Potential keep only the other half of what they print, "enters with a finality counter" when it comes from a graveyard, which is a property of their own entry; their exile half and `rfMiscAFinalityExile` are gone, and the stale CR 122.1b citation (it is 122.1h) went with them. Grim Reaper puts the counter on with `ZoneEntryOptions.EntersWithCounters` through the CR 506.3c put-attacking door (`putAttackingWithFinality`), so the counter is on the permanent as it enters.

**Compatibility.** No snapshot field changes and no fixture is edited: the registry is rebuilt by `NewGame`, and a restore mid-order names the built-in by its index. The effect-key ledger gains three keys (`body grim-reaper-lethal-legionnaire/return`, `payunless pay-unless/grim-reaper-lethal-legionnaire-return` and `option option-pick/put-attacking-from-graveyard-finality`). No closure route is added; the built-in is a new element of an existing slice.

**Tests.** `effects/finality_counters_test.go`: a creature given the counter by another effect is exiled when destroyed or sacrificed, and its leave event names exile, not the graveyard; one without it goes to the graveyard; a non-creature permanent; Wrath of God over three finality creatures and two plain ones; a token with the counter (and without it); the order against Rest in Peace (exiled either way, no second prompt), against a regeneration shield (counter first exiles and spends no shield; shield first keeps the creature and the counter) and against a Darksteel Colossus (its shuffle first leaves the counter nothing to replace); the order prompt as a restore point and the rule on a restored table; and Grim Reaper end to end (pay, target, tapped and attacking with the counter, exiled when it dies; declined; no creature card). The Grim Repriser and Proctor of Potential tests (`reality_fracture_fra_creature_b_more_test.go`, `reality_fracture_fra_misc_a_test.go`) pass unchanged.

**Back-out**, restored: not registering the built-in fails every test above and the Repriser and Proctor tests. Dropping the `ev.NewZone` read fails the Darksteel Colossus order. Dropping `EntersWithCounters` from the put-attacking door fails Grim Reaper's end to end.

## Amendment 2026-10-30 — connive is an event a replacement can apply to (#4589)

CR 701.50a: "To do so, that permanent's controller draws a card, then discards a card. If a nonland card is discarded this way, that player puts a +1/+1 counter on the conniving permanent." Leader, Super-Genius prints "If a creature you control would connive, instead you draw a card, then that creature connives" (CR 614.1a). Connive had no window, so nothing could replace it.

**The event.** `Game.ConniveForEffect(controller, creature, n, then)` (`game/connive_action.go`) opens a CR 614 window on a `RepEventKeywordAction` with the new `KeywordActionConnive`, the learn shape (#3525) with a count: `KeywordActionCount` is the N of "connive N", the conniving permanent is the event's `Source` and the player who controls it as it connives (CR 701.50b) the `Actor`. A connive 0 is no event (CR 701.50e) and opens nothing. The new `ReplacementEvent.ConniveExtraDraws` is the cards drawn before the connive; it is the only event field added.

**The tail.** The draw, the discard and the counter are the catalog's, and their discard continuations differ per card (Cyclonus converts after the counter), so the caller hands in a `KeyedTail` that the window runs once it has settled: `Tail.N` is the settled count, the outcome's `Amount` the extra draws and its only ID the conniving permanent. A connive that did not happen (a null replacement, CR 614.10, or a count replaced down to nothing) runs the same tail with `N` left at 0, so the rest of the sentence it was part of (the next creature of a `ConniveEach` chain, Cyclonus's "Then if its power is 5 or greater, convert it") still runs. The event holds data only, so a window that waits on a CR 616 ordering prompt is a restore point; no closure and no `Game` field is added.

**Leader's replacement** (`effects.DrawACardThenConniveInstead`) is a plain `Replace`: `ConniveExtraDraws++`, leaving the count alone: "that creature connives" refers back to the connive being replaced, so a connive X is replaced by a card and then the same connive X (CR 701.50d). The engine applies each replacement once to an event (CR 614.5), so one Leader is one extra card however the connive is made, and a second Leader is a second effect and a second card (CR 616.1f). It applies when the conniving creature's controller is Leader's controller, so not to an opponent's creature and not under an opponent's Leader. After the draws, the connive runs and `EventConnived` is emitted once, as before (CR 701.50f).

**Callers.** `ConniveEach` (every chain, one window per creature), `ConniveX`, Ledger Shredder (now `ConniveEach` on itself; its old discard continuation stays registered for a saved prompt that names it) and Cyclonus, the Saboteur (a registered tail; the draw and the discard keep their `ThenSteps`, so a draw's dredge prompt still parks the discard).

**Snapshot:** additive in v9: `replacementResume.event.conniveExtraDraws`, omitted when zero (`-update-shape`, no fixture edited). **Ledger:** `tail connive/each`, `tail connive/x`, `tail cyclonus/connive` and `steps then-steps/cyclonus-connive-draw-and-discard`. **Closure ratchet:** unchanged.

**Tests.** `game/connive_action_test.go` (the tail told the printed count, a replacement's extra draws and count, a null replacement, connive 0, an ordering prompt answered both ways) and `cards/effects/leader_super_genius_test.go` (a creature of yours draws two and counters, a land discard, an opponent's creature and an opponent's Leader, Leader itself, a two-creature chain, two Leaders, connive X, a creature that left, Leader gone, Iron Monger triggering once, a restore at the discard, the beginning-of-combat trigger, Ledger Shredder and Cyclonus).

**Back-out**, restored: dropping `ConniveExtraDraws++` fails the draw-count tests; dropping the `ev.Actor` check fails the opponent's-creature and opponent's-Leader tests; making `ConniveX` skip the window fails the connive X test.

## Amendment 2026-11-25 — a mana-production replacement that asks for a colour (#6210)

Pulse of Llanowar: "If a basic land you control is tapped for mana, it produces mana of a color of your choice instead of any other type." Harvest Mage: "Until end of turn, if you tap a land for mana, it produces one mana of a color of your choice instead of any other type and amount." §5ab made `RepEventProduceMana` the one kind that can never pause, because CR 605.3b gives a mana ability no point inside it where a player could be asked anything. A replacement that asks for a colour looked like it needed exactly that pause.

Owner decision (2026-11-24, on #6210): build it, with the colour chosen **as part of the tap**, not by a paused replacement. CR 106.12b says the replacement "modifies the mana production event while such an ability is resolving and producing mana", so the choice belongs to the tap that produces it. The window still never pauses:

- **The replacement writes a marker.** `game.ManaOfChosenColor` is one entry of `ManaColors` per mana "of a color of your choice". `produceManaLocked` resolves every marker to one colour before anything reaches a pool, so the marker is never in a pool, an event or a snapshot. Pulse keeps the amount, and Harvest Mage makes one mana. `effects.TappedForManaProducesAColorOfYourChoice` is the catalog replacement. The scoped kind `landManaOfChosenColor` (`LandsYouTapProduceOneManaOfAColorOfYourChoiceThisTurnForEffect`) is Harvest Mage's until-end-of-turn record. It is an on-disk identity and data, like Hall of Gemstone's `landManaIsColor`.
- **A tap by hand** whose production the window would turn into the marker asks the five-colour pick a Birds of Paradise asks (`activateManaAbilityLocked`). The same five colours are published to name up front (`ManaAbilityColorOptions`, `validateUpfrontManaColors`). The picked colour is what the production asks for, and the marker resolves to it. The pick already exists on the wire, in the client and for the bot seat, so no new prompt was needed.
- **The auto-tapper.** The planner prices the land as a five-colour source (`priceProducedSlotsLocked`), and the executor asks the land for the colour its ledger still needs most (`steerChosenColorLocked`). With Pulse, a Swamp pays {G}.

Several replacements in one window are still applied in gather order (§5ab). Contamination after Pulse makes {B}, and Pulse after Contamination makes the chosen colour. Neither order needs a prompt.

ADR 0150's Rhystic Cave stays out: its question is "unless any player pays {1}", asked of other players. That is not a choice the tapping player can make as part of the tap.

Tests (`internal/cards/effects/tests/m/mana_color_of_choice_test.go`): with the Pulse shape, the auto-tapper pays {G} with a Swamp, a hand tap asks for a colour and makes the one picked, a colour named up front needs no pick, and another player's Swamp still makes {B}. With Harvest Mage's record, a Swamp named red makes one {R}.

## Amendment 2026-11-30 — a draw replacement whose body draws, and a one-shot draw from a linked pile (S82, #5458)

Three cards replace a draw with something that includes a draw, or with a card from a pile. None of the shapes above could
say them, and every one is additive.

- **A body that draws: the modified event.** Breathstealer's Crypt: "If a player would draw a card, instead they draw a
  card and reveal it. If it's a creature card, that player discards it unless they pay 3 life." Enduring Renewal: "If you
  would draw a card, reveal the top card of your library instead. If it's a creature card, put it into your graveyard.
  Otherwise, draw a card." The draw in the body is the modified event (CR 614.6). CR 614.5 gives the replacement that made
  it no second opportunity, but every other draw replacement may still apply to it: a second Crypt, a dredge, Enduring
  Renewal. So the body can call neither the raw draw (it would skip them) nor an ordinary draw (it would apply itself
  forever). `DrawDone.DrawModified` (`game/draw_modified.go`) performs the draw as an amount replacement's descendant is
  performed (`pendingDraw`): one individual draw for the same player in its own CR 614 window, inheriting the CR 614.5
  history of the replaced draw, this body's own effect included (`drawInsteadRun.applied`, captured as the body is
  recorded). The rest of the instruction follows it (CR 121.6b).
- **A rider on the card the modified draw drew.** "... and reveal it. If it's a creature card, ..." is about the card the
  modified draw actually drew. `RegisterDrawAfter` registers a rider; `DrawModified` hands it to the descendant draw
  (`pendingDraw.after`, `ReplacementEvent.drawAfter`), and once that draw has drawn a card the riders run with it, in
  order, before the tail, each with a `done` that holds the later riders and the tail (`parkedDraw.riders`). A modified
  draw that is itself replaced draws nothing of its own, and its riders pass on to the draw that replaced it, innermost
  first: two Crypts reveal the card twice and ask twice, which is what applying the second to the first's modified event
  means. A draw from an empty library runs no rider.
- **A one-shot draw from a linked pile.** Mangara's Tome: "{2}: The next time you would draw a card this turn, instead put
  the top card of the exiled pile into its owner's hand." It is Urabrask's record (`next_draw_exile_top.go`) with another
  body: the scoped kind `nextDrawFromLinkedPile` names the drawer and, in `Objects[0]`, the object whose pile it reads.
  The pile is the cards in exile linked to that object (CR 406.6, 607.2a), in their exile order, top last; nothing
  reorders exile, so that order is the pile's, and it is in every snapshot. `ShuffleExiledWithForEffect` randomizes it in
  place (CR 701.24a) from the game's keyed shuffle stream. The body moves the top card to its owner's hand, which is not
  a draw; an empty pile replaces the draw with nothing. The pile object's epoch rides the recorded body
  (`drawInsteadRun.epoch`, `DrawDone.SourceEpoch`), so a Tome that left and returned has no pile (CR 400.7).
- **"Play with your hand revealed"** (Enduring Renewal) is ADR 0199's derived reveal with one more scope,
  `game.HandRevealYou`: the controller's own hand. Appended to the enum, so the existing values keep their numbers.
- **Snapshot.** Additive: `drawAfter` on a paused replacement event, `after` on a pending draw, `applied` and `epoch` on a
  recorded draw-instead body, and `drawer`, `replacedApplied`, `replacedAfter`, `riders`, `riderCard` and `sourceEpoch`
  on a parked draw frame, all omitempty and recorded in `v9.txt`. Riders are registered keys (`drawafter <key>` in the
  effect-key ledger). No func reachable from `Game`.
- **Tests.** `game/draw_modified_test.go` (one draw with the rider, another replacement still applying to the modified
  draw, a rider holding the rest of a draw across a snapshot, the pile's one-shot and its stale-epoch refusal, the pile
  shuffle), and each card's tests (two Crypts ask twice; "draw two" waits on the first card's question).
- **Cards.** Breathstealer's Crypt, Enduring Renewal and Mangara's Tome (Full).

## Amendment 2026-11-30 (S82, #5458): a mana colour replacement over every spell and ability you control

**The card.** False Dawn: "Until end of turn, spells and abilities you control that would add colored mana instead add that much white mana. Until end of turn, you may spend white mana as though it were mana of any color."

**The rules.** CR 614.1a ("instead") makes the first sentence a replacement, and CR 106.12b names its event: a spell or ability producing mana. CR 106.1b: colourless is not a colour. CR 609.4b: "as though it were mana of any color" changes how the player may pay, not the cost or the mana.

**The gap.** Hall of Gemstone's `landManaIsColor` reaches only lands tapped for mana, and "spend as though any color" was a permanent's printed static only (`CardDef.AnyColorSpend`).

**Decision.** Two `ScopedEffect` kinds, plain data, until end of turn (`game/mana_color_replacement.go`):

1. `manaYouAddIsColor` (a replacement, `Player`, `Colors[0]`) applies to every `RepEventProduceMana` whose producing spell or ability that player controls: the source permanent's controller, the source spell's controller, or else the player the mana is for. It rewrites every coloured mana to `Colors[0]` with Hall of Gemstone's rewrite. Every production reaches `produceManaLocked`, so lands, creatures, spells ("Add {B}{B}{B}") and triggered mana abilities are all covered, and the auto-tap planner's preview walks the same window.
2. `spendColorAsAnyColor` (a rules gate, `Player`, `Colors[0]`) is folded into `spendGrantLocked` beside the printed statics as a one-colour grant (`From`), so it reaches every payment and affordability probe and leaves the shown price alone.

**Snapshot impact.** Two new mod kinds; a binary from before refuses a file naming them (the safe direction). No new fields.

**Cards.** False Dawn ships `full`. Tests: `game/mana_color_replacement_test.go`, `effects/tests/ex/false_dawn_test.go`.

## Amendment 2026-11-30 (S82, #5458): a land mana type replacement for one player, colourless included

**The card.** Deep Water: "{U}: Until end of turn, if you tap a land you control for mana, it produces {U} instead of any other type."

**The rules.** CR 614.1a ("instead") makes it a replacement, and CR 106.12b names its event: a land's mana ability with {T} in its cost (CR 106.12) producing mana. CR 106.1b: "There are six types of mana: white, blue, black, red, green, and colorless." The card says "type", so colourless mana is replaced as well.

**The gap.** Hall of Gemstone's `landManaIsColor` reaches every player's lands and leaves colourless alone; False Dawn's `manaYouAddIsColor` is per player but reaches every spell and ability and also leaves colourless alone.

**Decision.** One `ScopedEffect` kind, plain data, until end of turn (`game/land_mana_type_replacement.go`): `landManaIsTypeForPlayer` (a replacement, `Player`, `Colors[0]`) applies to a `RepEventProduceMana` with `ManaFromTap` whose source is a land that player controls as it is tapped, and rewrites every mana of the production, of any type, to `Colors[0]`, one for one. Registration checks it with False Dawn's player-and-colour rule. The auto-tap planner's preview walks the same window (`priceProducedSlotsLocked`), so a Wastes under Deep Water is booked as {U}.

**Snapshot impact.** One new mod kind; a binary from before refuses a file naming it (the safe direction). No new fields.

**Cards.** Deep Water ships `full`. Tests: `game/land_mana_type_replacement_test.go`, `effects/tests/cr/deep_water_test.go`.

## Amendment 2026-12-01 (S82, #5631): a shield with a counter rider is its own built-in

**The card.** Matopi Golem: "{1}: Regenerate this creature. When it regenerates this way, put a -1/-1 counter on it."

**The rules.** CR 701.19a: "If the effect of a resolving spell or ability regenerates a permanent, it creates a replacement effect that protects the permanent the next time it would be destroyed this turn." Each shield is its own replacement effect, and CR 616.1 gives the affected object's controller the choice when two or more apply ("chooses one to apply"; CR 616.1e: "Any of the applicable replacement and/or prevention effects may be chosen"). "Regenerates this way" is true only when this ability's shield is the one applied.

**The gap.** §5p made every shield one built-in, a count on the permanent, so two shields never prompted. Skeleton Scavengers' seam (`RegenerateWithCounterRiderForEffect`) added `Card.RegenerationCounterShields` and spent a rider shield first whenever one was up. For the Scavengers' +1/+1 counter that was the order its controller wants; for the Golem's -1/-1 counter it was not, and the Golem shipped with the caveat "If it also has a regeneration shield from another source, it still gets the -1/-1 counter when it regenerates."

**Decision.** The shields are split in two built-ins by what they carry. `regenerationShieldReplacement` applies while the permanent has a shield without a counter rider (`RegenerationShields - RegenerationCounterShields > 0`) and spends one with no rider (Debt of Loyalty's gain-control rider and Soldevi Sentry's drawer still ride these). The new `regenerationCounterShieldReplacement` applies while it has a counter-rider shield and spends one, announcing `EventRegenerated` with Amount 1. A permanent with one kind of shield has one applicable effect and asks nothing, as before; with both kinds up, the ordinary CR 616 prompt asks its controller which shield the destruction uses. "It can't be regenerated" (CR 701.19c) gates both through the shared `regenerationShieldTargetLocked`, and neither shield is spent. `spendRegenerationRiderLocked` (Debt of Loyalty) now counts only the plain shields left.

**Snapshot impact.** None: no new field or kind. The counts were already written, and built-ins are registered by `NewGame`, not serialised. A table waiting on the shield choice is a restore point, as every CR 616 prompt with a shield is.

**Cards.** Matopi Golem ships `full`. Skeleton Scavengers' controller is now asked when another source's shield is up beside its own, as CR 616.1 says. Tests: `game/regeneration_counter_shield_test.go`, and the Golem's two-shield tests in `effects/tests/s82m/s82_old_b785_cards_test.go`.

## Amendment 2026-12-23 (S75, #7549): different cards that make the same change

**The problem.** §5a skips the CR 616.1 prompt for pure cancels and for copies of one catalog slot. Kismet beside Thalia, Heretic Cathar, Rest in Peace beside Leyline of the Void, or The Ozolith beside Winding Constrictor still asked, although every order gives the same event. The engine can't see that: two cards' `Replace` functions are two closures.

**Decision.** `ReplacementEffect.Modification` is a declaration in the `PureCancel` mould: `Replace` makes this one change and nothing else. The values are `ModifyEntersTapped()`, `ModifyExileInstead()`, `ModifyAdd(n)` (counters or damage) and `ModifyMultiply(n)` (counters, damage or tokens). `applyReplacementsLocked` has a third exception: when every applicable effect declares the SAME value, factor and amount included, the gathered order is applied one effect per pass, as the other two are (CR 616.1f).

Leaving it unset is always safe and costs a prompt. Setting it on an effect that does more settles a real choice without asking, so the limits are:

- **A mixed window still prompts with everything listed.** A +1 beside a doubler, or one undeclared effect. (Two different factors prompted here too until #7929; see below.)
- **A "may" is never skipped** (`asksItsOwnQuestion`), nor is an effect with a `Then`, an `EntryController`, `Prevention`, `RedirectsDamage`, `ActsOnItsSource` or `Preemptive`, whatever it declares.
- **A self-replacement is never skipped**: one flagged `SelfReplacement`, or one a card has on its own entry. (Its own plain entry effect joined the #7745 skip in #7931: see the amendment at the end. A tapland under Kismet no longer asks.)
- **An effect that reads the amount is asked again.** Mijo, the Bull doubles damage only when a source would deal exactly 2, so beside another doubler the order decides whether it applies. The engine re-asks every effect's `AppliesTo` on a copy of the event as 1, 2, … of the others would leave it, and prompts if one would drop out.
- **Exile with anything attached is not a plain exile**: a counter (Dauthi Voidwalker), a link to the exiling card, a token (Kalitas, Traitor of Ghet). Neither is a creation that adds a token of its own.

**What holds it true.** `TestReplacementModificationsAreWhatReplaceDoes` (`effects/tests/r/replacement_modification_test.go`) runs every declared `Replace` in the catalog, granted ones included, over events of each kind and compares the whole event with what the declaration says. It runs with no game, so a `Replace` that reads or writes the table fails too.

**Left out.** Draw and mill multipliers are not declared: the issue's families don't include them, and they keep prompting. Life was left out here too until #7930: see "Life" below.

**Changes to an entry that commute (#7745, 2026-12-24).** `ModifyEntersWithCounters(kind, n)` declares "enters with N additional counters of that kind" (Bramblewood Paragon, Metallic Mimic, Grumgully, Tayam's vigilance counter). Entering tapped and adding counters to an entry don't affect each other, so a window that holds only those two changes, in any mix, gives one entry in every order. Authority of the Consuls beside Bramblewood Paragon is the case. `commutingEntryModificationsLocked` is a fourth skip, with the same limits as the third: every effect is declared and `interchangeable`, and none is a card's own entry effect. Because an effect can stop applying once another has changed the entry (CR 616.1f), every order of at most six effects is played on a copy of the event, with each `AppliesTo` asked as that order reaches it. If one would be skipped in some order, the prompt is asked. (A card's own "enters with counters" was left undeclared until #7931.)

**Multipliers that commute, and adders that commute (#7929, 2026-12-24).** Multiplying commutes, and so does adding, so a window whose effects are all declared multipliers (`ModifyMultiply`, any factors), or all declared flat adders (`ModifyAdd`, any amounts), gives one amount in every order. Twinflame Tyrant's double beside Fiery Emancipation's triple is six times the damage whichever goes first; Torbran's +2 beside Tor Wauki's +1 is three more. The audit on #7929 found 9 such prompts in 24 games, each with the suggestion "every order gives the same result". `commutingAmountModificationsLocked` is a fifth skip, with #7745's limits: every effect is `interchangeable` (no prevention, redirection, rider, question or card's own entry effect), at most six effects, and every order is played on a copy of the event with each `AppliesTo` asked as the order reaches it, so Mijo, the Bull ("exactly 2") beside Tor Wauki still prompts. A multiplier beside an adder, or a multiplier beside Gisela's halving, still prompts.

**Life (#7930, 2026-12-24).** `ModifyAdd(n)` and `ModifyMultiply(n)` also apply to a life event's signed `LifeDelta`. The plain life replacements declare them: "you gain twice that much life" (Rhox Faithmender, Boon Reflection, The Wind Crystal and the other `YouGainTwiceThatMuchLife` cards, but not Alhammarret's Archive: the snapshot corpus's `life_order` board is the prompt between it and Rhox Faithmender, and a fixture is never edited, #522), "that much life plus 1" (Leyline of Hope, Angel of Vitality and the other `LifeGainBecomes` +1 cards) and Bloodletter of Aclazotz's doubled loss. So Boon Reflection beside Rhox Faithmender gains four times as much without a prompt. A gain turned into a loss (Plague Drone, Tainted Remedy, Rain of Gore) is not a fixed change of the amount and stays undeclared. The catalog test runs every declaration on gains and losses.

**Snapshot impact.** None. The declaration is catalog data. A table saved at a prompt that would no longer open restores with it open, and the answer applies as before (the `amass_army_order_cast_batch` fixture).

## Amendment 2026-12-23 (S75, #7556): the prompt suggests an order

**The problem.** §5's prompt opens on an empty list. The effects are often arithmetic (a doubler and a +1, a doubler and "prevent half"), and the best order for the player asked can be worked out.

**Decision.** `suggestReplacementOrderLocked` (`game/replacement_order_suggest.go`) works out a suggestion as the prompt opens, as the trigger pre-sort does for a trigger order (ADR 0018, #6689). It plays every order of the prompt's effects on a copy of the event, by the modification each declares, asking each effect's `AppliesTo` as it is reached. The view sends the best order and one line: "least damage: 4 instead of 5". The client opens the list on it, with the same "Auto-order" and "Clear order" as a trigger order. A player can still place every effect by hand, and the answer is validated as before.

**Which result is best.** The chooser is the affected player (CR 616.1), and the suggestion is for them:

- **Damage: the least.** The chooser is the player dealt it, or the controller of the permanent dealt it, so halving and preventing go before doubling, and doubling goes before "plus 2". An attacker's Gisela doesn't get to add Torbran's 2 first: the defender orders them.
- **Damage to a permanent: the least, when another player's source deals it.** Nothing is suggested for a battle, or for a permanent that has, or wears something that has, a trigger that watches damage (Boros Reckoner).
- **Counters that help: the most.** +1/+1 and loyalty on a permanent; energy, experience and tickets on a player.
- **Counters that hurt, put there by somebody else: the fewest.** -1/-1 and stun on a permanent; poison and rad on a player.
- **Life: the most for the player whose life changes** (#7930). They are the chooser (CR 616.1), so more life gained, or less lost, is better: Leyline of Hope's +1 goes before Rhox Faithmender's doubling, "most life: 8 instead of 7" from a gain of 3.
- **Every order the same**: the listed order is suggested, and the line says so.

Anything else gets no suggestion: another counter, an effect that isn't declared (a gain turned into a loss), more than six effects, or redirections that would deal the damage to different recipients. No rule here guesses.

**New declarations.** `ModifyHalve()`, `ModifyPrevent(n)` and `ModifyRedirect()` join the #7549 values, so Gisela, Ghosts of the Innocent, "prevent 1 of that damage" and Palisade Giant can be played out. A partial prevention or a redirection still never counts toward skipping the prompt (a shield that prevents all of the damage does since #7932, and a partial prevention beside a shield with no additional effect since #10376). The catalog test covers the first two; a redirection finds its recipient on the board, so Palisade Giant's is played in `replacement_order_suggest_test.go`.

**The bot.** `Config.OrderDamageReplacements` (#7460) reads the option labels and takes the least damage summed over amounts 1 to 10. It isn't changed. The suggestion has the same direction on the event's real amount.

**Snapshot impact.** None. The suggestion lives on the prompt's transient frame and is worked out again when a restore rebuilds it.

## Amendment 2026-12-23 (S75, #7572): state-based actions wait for a paused combat damage event

**The problem.** §5ae holds the CR 704.3 boundary while a *resolution* is paused on one of its prompts. Combat damage is a turn-based action, so nothing held it: one creature's damage waited on its CR 616 order while the rest of the step landed and the state-based actions ran. Angrath's Marauders died there, and its doubling was gone when the order was answered. A Watchful Radstag took 8 instead of 16 and lived.

**Decision.** The boundary also waits for an open prompt that a damage event is paused on (`game/damage_pause.go`). In a combat damage step it waits for a paused life or counter event too, since lifelink, infect and wither are results of that damage (CR 120.3). All of the step's damage is dealt at once (CR 510.2), so nothing dies, and no trigger goes on the stack, until the last order is answered. Keeping a copy of the source for the answer (as #4521 does for simultaneous exits) was rejected: it would save the doubling but still let creatures die in two sweeps.

If the chooser leaves the game, their prompt goes with them and `concedeLocked` runs the boundary it was holding.

**Snapshot impact.** None. The hold is read off the open prompts, so a restore and an undo have it too.

## Amendment 2026-12-24 (S75, #7931): a permanent's own plain entry effect

**The problem.** The #7549 and #7745 skips refused any effect a permanent has on its own entry. So Orzhov Basilica under Thalia, Kalonian Hydra under Blind Obedience and every other tapland under Kismet asked for an order, although the permanent enters the same way whichever goes first. The owner decided that the prompt is skipped when the own effect is plain.

**Decision.** An own entry effect may declare its `Modification` and joins `commutingEntryModificationsLocked`. The helpers declare it: `SelfEntersTapped()`, `SelfEntersTappedWithCounters` (a new value, `ModifyEntersTappedWithCounters(kind, n)`), `B10EntersWithCounters`, `OldB031SelfEntersWithCounters` and `FadingEntersTapped`, and so do Arixmethes, Mossborn Hydra, Reyhan and unleash.

- **Plain means unconditional, mandatory and printed.** Check lands, reveal lands, shock lands, "if you played it from your hand", counts from X or from the board, two kinds of counter in one effect, and every "may" stay undeclared and still ask.
- **Unleash keeps its question.** The other effects are applied first, so its "may" is asked by itself and no order is.
- **An effect that appears or drops out still prompts.** With an own effect in the window, every set of effects that could already have been applied is tried on a copy of the event and the replacements are gathered again. If one is gone, or a new one applies, the prompt is asked: Gond Gate untaps a Guildgate that Kismet taps, so there the order matters.
- **Counter doublers are not in this window.** Counters an entry carries are placed after it, in a window of their own (Doubling Season), and the doubler counts all of them in any order.

**What holds it true.** The catalog test also requires a declared own effect to apply to every entry of its own permanent, tapped or not and from any zone, and to no other permanent's. `replacement_own_entry_test.go` (`effects/tests/r`) enters the cards of the issue's table without a prompt, then takes the declaration away and answers the prompt in every order: each gives the same permanent.

**Snapshot impact.** None. A table saved at a prompt that would no longer open restores with it open.

## Amendment 2026-12-24 (S75, #7932): one shield that prevents all of the damage

**The problem.** Nine Lives beside Angrath's Marauders asked its controller for an order once per attacker. The damage is all prevented whichever goes first, and Nine Lives gets one counter per source either way. Take the Bait beside Torbran is the same. The owner decided that the shield is applied first and no prompt is asked.

**Decision.** `ReplacementEffect.PreventsAll` declares a mandatory "prevent that damage" whose additional effect (CR 615.5), if it has one, does the same thing however much was prevented. `preventAllShieldLocked` skips the prompt when exactly one effect in a damage window declares it and every other one is a declared, `interchangeable` change of the amount (`ModifyAdd`, `ModifyMultiply`, a halving that isn't a prevention).

What still asks:

- **A second prevention effect**, whole or partial. Gisela's "prevent half, rounded up" takes all of 1 damage, and then Nine Lives gets no counter. Two whole shields differ in whose additional effect runs. (#10376 narrows the partial case: see its amendment.)
- **A charged, budgeted, optional or next-time shield**, and a shield counter: using one up is a choice.
- **A redirection** (Palisade Giant), or any effect that isn't declared.
- **An additional effect that reads the amount.** Immortal Coil exiles a card for each 1 damage prevented.
- **A trigger that reads the amount.** While something on the battlefield watches damage being prevented (CR 615.13; Selfless Squire), doubling first is worth more.
- **An amount that changes the window.** Every order the other effects could be applied in before the shield is played on a copy of the event, at most six effects in all, and the replacements are gathered again each time. If the shield stops applying (one for "3 or less" damage), or another effect starts to, the prompt is asked.

Damage that can't be prevented (CR 615.12) needs no case: the shield is applied and prevents nothing, its additional effect happens, and the rest of the window goes on.

**Where it is declared.** `PreventAllDamageDealtTo`, the statics whose `Replace` only cancels the damage (Fog Bank, General's Kabuto), and the standing "prevent all" records a spell makes (Fog, Take the Bait). `PreventionStatic.ThenIsFixed` declares it for a shield with an additional effect: Nine Lives, the Phantoms, Oathsworn Knight, Unbreathing Horde, Undergrowth Champion, Ironscale Hydra, Weeping Angel, Outfitted Jouster and Khârn the Betrayer.

**What holds it true.** `TestPreventsAllIsWhatTheShieldDoes` (`effects/tests/r/replacement_prevent_all_test.go`) runs every declared `Replace` over amounts from 1 to 23 with no game and expects no damage left. It also lists by name the cards that declare it beside an additional effect, so a new one is read by a person. The same file plays the issue's pairs without a prompt, then takes the declaration away and answers the prompt in every order.

**Snapshot impact.** None. The declaration is catalog data, or is worked out from the shield's record as it is gathered.

## Amendment 2026-12-24 (S75, #7946): a token creation suggests the most tokens

**The problem.** The #7556 suggestion covers damage and counters only. Xorn's "instead create those tokens plus an additional Treasure token" beside Doubling Season opened the CR 616.1 prompt with nothing suggested, and the order matters: Xorn first makes four Treasures, Doubling Season first makes three. The trig39 audit on #7946 found it in 1 of 104 prompts; Peregrin Took, Jolene and Quina have the same shape beside Doubling Season, Parallel Lives, Anointed Procession, Mondrak or Primal Vigor.

**Decision.** A new declaration, `ModifyAddTokens(token, n)`, says "those tokens plus N additional <token>": a new group of N of the printed token appended to the creation. Xorn, Jolene and `effects.PlusAnAdditionalTokenReplacement` (Peregrin Took, Quina) declare it, and the catalog test holds each to its `Replace`. On a token creation, `suggestTokenOrderLocked` (`game/replacement_token_suggest.go`) plays every order of the prompt's effects, if every one is a declared multiplier or a declared token adder, and suggests the order with the most tokens: "most tokens: 4 instead of 3". The chooser is the player the tokens are created under (CR 616.1). Two adders and no doubler suggest the listed order, with "every order gives the same result".

**Limits.** A token adder is declared only for a token its controller is plainly better off having more of (a Treasure, a Food, a 1/1 Frog). Nothing is suggested if:

- an effect is not declared: Chatterfang's "that many Squirrels", Academy Manufactor's rewrite;
- the count of a kind that no adder makes changes with the order;
- the order with the most tokens doesn't also have the most of every kind.

A token adder never counts toward skipping the prompt (`interchangeable`).

**Snapshot impact.** None. The declaration is catalog data, and the suggestion is worked out again when a restore rebuilds the prompt.

## Amendment 2026-12-25 (S75, #8182, #8183): CR 616.1c, a copy is applied before the window's other effects

**The problem.** ADR 0102 added CR 616.1b's tier (a change of the entering controller goes first), but nothing did CR 616.1c: "If any of the replacement and/or prevention effects would cause an object to become a copy of another object as it enters the battlefield, one of them must be chosen." A Clone or Phyrexian Metamorph beside Kismet or Authority of the Consuls opened a CR 616.1 order prompt with no suggestion, and it listed the other effect first, so taking the listed order applied it before the copy.

**Decision.** `entryCopyTier` runs after `entryControlTier`. When any gathered effect makes the object enter as a copy, only those are candidates on that pass, and the rest are gathered again against the copy (CR 614.12, 616.1f). Two or more copies (a Clone under Essence of the Wild) are still ordered by the affected player. A `CopySelector` is always in the tier. A copy whose `Replace` sets `EntersAsCopyOf` declares `ReplacementEffect.EntersAsCopy`: Essence of the Wild and Infinite Reflection (`effects.enterAsCopyOf`), Mystic Reflection's record (`ModNextEntersAsCopies`), The Inspector Inspector and The Zabulous Cosplayer.

**The filters read the copy (#8183).** Once the copy is chosen, `entryOverwriteViewLocked` (ADR 0210's CR 614.12 view) covers the entry too, so `LookupCardForEffect` answers every later filter with the permanent as the copy it will be. Before this, a Phyrexian Metamorph copying Sol Ring entered tapped under Authority of the Consuls in either order, because Authority read the artifact creature on the stack. About 30 catalog filters read the entering card that way, and none of them changes.

**Snapshot impact.** None. The tier is decided on each pass, and `EntersAsCopy` is catalog data.

## Amendment 2026-12-28 (S75): "reveals … then puts those cards into their graveyard" is not a mill

**The problem.** §5v, §5z and §5aa put Consuming Aberration on the same `until` run as Helm of Obedience, so Bruvac the Grandiloquent doubled every card of it, "whenever a player mills" saw it, and the run stopped at the land that ARRIVED, not the land that was revealed. Only Helm says "mills". CR 701.17a is about the word, and Bruvac's ruling says so: "If a player is instructed to put a card into their graveyard without using the word 'mill,' Bruvac's ability doesn't apply." Later cards copied the Aberration.

**Decision.** A card whose Oracle text has no "mill" doesn't use a mill primitive to fill a graveyard.

- The run is measured and revealed once, and exactly the revealed cards are put into the graveyard as one move through `PutCardsIntoGraveyardKeyedForEffect`. `effects.RevealUntilLandsIntoGraveyard` is that for "until they reveal N land cards": Consuming Aberration, Balustrade Spy, Undercity Informer, Destroy the Evidence, Mirko Vosk, Mind Funeral and Mind Grind.
- Hermit Druid, Tunnel Vision, Neurok Familiar, Shapeshifter's Marrow and Largepox put their cards there through the same door.
- Helm of Obedience, and every other card that says "mill", is unchanged, and so is the per-repetition window of §5aa.

**What stays.** Each card still goes through the CR 614 route: Rest in Peace exiles it, a leg that waits on a prompt holds the rest, and a commander is offered the command zone (CR 903.9a, ADR 0115). The move emits `EventZoneMove` from library to graveyard, so "put into a graveyard from a library" still triggers, once for the run when it says "one or more".

**Snapshot impact.** None. The keys `until/four-land-cards`, `until/n-land-cards`, `each-player/mill-until-land-step` and `then/largepox-mill` stay registered. A table saved in the middle of an old run finishes that run as the mill it started.

## Amendment 2026-12-31 (S75, #10376): a plain shield beside partial preventions

**The problem.** Take the Bait beside Gisela, Blade of Goldnight's "prevent half that damage, rounded up" asked for an order on every attacker's damage: 23 prompts in one turn on seed 22516000, each with one answer. The #7932 amendment kept every second prevention asking, for Nine Lives beside Gisela. That reason needs a rider on the shield, and Take the Bait has none.

**Decision (the owner's, 2026-12-31).** When the window's one shield (`PreventsAll`) has no additional effect at all, `preventAllShieldLocked` also counts a partial prevention that is nothing more than its declared reduction (`preventsPartlyPlainly`: `ModifyHalve` or `ModifyPrevent`, mandatory, no additional effect, no budget or charge, no redirection). The shield is applied first and nothing is asked. Every order prevents all of the damage (CR 616.1e, 616.1f): the shield first leaves the partial nothing, and the partial first leaves the shield the rest, or leaves nothing if it took it all. Only which effect gets the credit differs, and nothing on the table reads that.

What still asks: a partial prevention beside a shield with an additional effect (Nine Lives); a partial prevention with an additional effect, a budget or a charge ("prevent the next N", CR 615.7); a redirection; and anything while a CR 615.13 watcher is on the battlefield (Selfless Squire), as before.

**What holds it true.** `TestOnePreventAllShieldIsAppliedFirst` (`game/replacement_order_skips_test.go`) has the asking and the skipping cases, `TestTakeTheBaitBesideGisela` (`effects/tests/r/replacement_prevent_all_test.go`) plays the real cards, and `TestSeed22516000TakeTheBaitBesideGiselaAsksNoOrder` (`botarena`, gated on the dump) replays the issue's deal: 23 prompts before, none after, and Gisela's doubling beside Torbran is still asked 5 times.

**Snapshot impact.** None. The rule is worked out from the effects as they are gathered.
