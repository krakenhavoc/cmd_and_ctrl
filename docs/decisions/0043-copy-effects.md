# ADR 0043 — Copy effects: layer 1 is the copiable-value baseline

**Status:** Accepted · 2026-09-11 · S16.5
**Supersedes:** the Layer 1 deferral in [ADR 0012](0012-layer-system.md) §5.

## Context

ADR 0012 shipped the CR 613 layer engine with layers 1, 3 and 5 as
empty buckets in `layerOrder` and no card exercising them. Layer 1 —
copy effects — was deferred to S16.5 with a named trigger: *land it
when a Clone-class card enters the catalog*.

That trigger fired twice. Clone was added to a playtest deck and
[#335](https://github.com/krakenhavoc/cmd_and_ctrl/issues/335) reported it: "does not allow the selection of
any usable target and enters the battlefield as a 0/0." Both halves of
that sentence are one missing feature. The CR 614 replacement pipeline
had no way to express "as this enters, choose something", and the
layer engine had no way to express "this permanent's printed values
are somebody else's".

Two things about the engine changed in the meantime and both bear on
the design:

- **[ADR 0039](0039-layer-4-authoritative.md)** made the layer engine
  authoritative: `Card.IsCreature()` and friends read `Effective()`,
  so anything that rewrites a permanent's types is now visible to
  combat, SBAs and targeting rather than only to the wire.
- **[ADR 0034](0034-multi-face-cards.md)** introduced `SetFace`, which
  materialises one printed face's characteristics onto the flat
  printed fields of a `Card`. That is structurally the same operation
  a copy effect needs, with a different source.

## Decisions

### 1. A copy effect rewrites the copiable-value BASELINE, not a `Characteristic`

The obvious reading of "layer 1" is a `ContinuousEffect` at
`Layer1Copy` whose `Apply` overwrites the target's `Characteristic`.
It was rejected, because `Characteristic` carries Name, types,
colours, P/T and abilities — and a copy has to bring more than that:

- **the oracle ID.** Every catalog hook (ETB triggers, static
  abilities, replacements, activated and mana abilities, printed
  keywords) resolves through `CatalogKey`, which reads
  `Card.OracleID`. A copy that does not carry it is a Clone of Lord of
  Atlantis that grants nothing and a Clone of Blood Artist with no
  trigger — indistinguishable on the wire from a working one, which is
  the worst possible failure mode.
- **the printed P/T as PRINTED data.** `recomputeLayersLocked`
  deliberately does not run inside the SBA loop (ADR 0012 §1), so
  between a Clone entering and the next recompute the CR 704.5f
  state-based action would read the printed 0/0 and destroy it.
- **mana cost, colour identity, keywords, starting loyalty, layout
  and faces**, none of which `Characteristic` has a field for.

So `Card.applyCopy` writes the copied values into the flat printed
fields, exactly as `SetFace` writes a face's — and everything
downstream (the `Is*()` predicates, `printedCharacteristic`,
`CatalogKey`, `ManaAbilitiesForCard`, the view projection) is correct
without knowing a copy happened. CR 613.1a is satisfied by
construction: layer 1 is applied, and layers 2–7 then run on its
result. CR 707.2's "copiable values are the printed values as modified
by other copy effects" falls out too — `CopiableValuesOf` reads the
current printed fields, so a Clone of a Clone copies what that Clone
became.

`Layer1Copy` stays in `layerOrder` for the class this does not cover:
a copy effect with a DURATION and a timestamp of its own (Mirage
Mirror, Cytoshape). Those must be re-applied on every recompute and
ordered against other layer-1 effects. An entry copy never does — it
is settled once, as the permanent enters, and never changes again
while the permanent is on the battlefield.

### 2. `Card.PrintedSelf` holds the revert, cleared on battlefield leave

CR 400.7: a permanent that changes zones becomes a new object, and the
copy effect applied to the PERMANENT. A Clone that dies is a card
named Clone in its owner's graveyard.

`Card.PrintedSelf *PrintedValues` is the card's own printed values,
stashed on the first `applyCopy` and restored by the battlefield-leave
branch of the layer listener — the same place that already clears the
effective-characteristic cache, so the two halves of "this permanent
stopped existing" live together. A permanent that is already a copy
and becomes a copy of something else keeps its ORIGINAL `PrintedSelf`,
so it still reverts to the right card.

`PrintedValues` carries no closures, which is what lets it be
`carried` in the snapshot rather than `dropped`. The two
closure-bearing slices (`ManaAbilities`, `ActivatedAbilities`) are
copied onto the card separately — they exist only on tokens, and for
everything else they are re-derived from the copied oracle ID.

### 3. The copy choice is a replacement with a prompt inside it

`ReplacementEffect.CopySelector` is the third member of the family
`EntryLifeCost` started (the shockland's pay-2-life, ADR-less, in
`entry_choice.go`): the CR 614 apply-loop hits it, queues a
`PendingChoiceCopyTarget`, and bails with `errReplacementPending`. The
answer stamps `ev.EntersAsCopyOf` and the entry path materialises it
**before** `EventETB` — so the permanent never exists on the
battlefield as its own printed self, and every ETB trigger, its own
and every watcher's, sees the copy (CR 707.2).

The card's "except" clause is an edit to the values on their way in
(`Except`), not a knob on the engine: Sakashima's `SetName`,
Metamorph's `AddCardType("Artifact")`, Spark Double's
`RemoveSupertype("Legendary")`. All three are methods on
`PrintedValues`.

Declining is always legal. Every printed card in this class says "you
may", and an empty `card_ids` list is the decline on the wire.

### 4. Stack resolution became a resumable entry site

A shockland is *played*; a Clone is *cast*. The land-play branch was
the only `entryResumable` site, because the generic resume could not
reproduce two things stack resolution does: attaching a resolved Aura
to what it targeted (CR 303.4a) and queueing evoke's sacrifice trigger
(CR 702.74a). `ReplacementEvent.stackItem` carries the `StackItem`
across the pause and `executeEntryToBattlefieldLocked` does both.

That closed a latent bug older than this ADR and unrelated to copying:
**any** permanent spell whose entry drew two applicable replacements
would queue the CR 616 ordering prompt, bail with its `StackMeta`
entry already deleted, and never be pushed. The permanent was simply
lost. Nothing had hit it because no catalog pair had yet lined up on
one entry. `TestPausedPermanentEntryStillReachesTheBattlefield` pins
it.

### 5. Dependency detection (CR 613.8) stays deferred

The other half of [#159](https://github.com/krakenhavoc/cmd_and_ctrl/issues/159) is **not** shipped, and
this is the decision rather than an omission.

CR 613.8's rule — apply A before B when A's existence changes what B
does — needs every static ability to declare its dependency inputs
(what it reads, what it writes) and a topological sort with cycle
detection inside every layer bucket, on the hottest path in the
engine. The declaration is the expensive part: it is a new required
field on `StaticAbility` that every existing card and every future one
has to fill in correctly, and a wrong answer is invisible until two
specific cards meet.

Nothing has asked for it. The trigger #159 named for this half — a
playtester hitting an Opalescence + Humility-class pathology — has not
fired, and the catalog contains no pair that can produce one:
dependency only becomes observable when one static changes whether
another static APPLIES, and every static in the catalog today is an
anthem, a keyword grant, a type-add or a CDA, all of which commute
under timestamp order.

Shipping a speculative topological sort would mean adding a required
declaration to every card in the catalog to fix a bug no game can
currently produce. Pure timestamp ordering stays; the trigger stays
armed.

**Amended 2026-09-16 (the [#159](https://github.com/krakenhavoc/cmd_and_ctrl/issues/159)
closeout): the "no pair exists" premise is false, and has been since
the day this merged.** The paragraphs above are left as written, as
the record of why #414 did not build dependency ordering. Their
premise is not a reason to keep deferring it.

- **Type-adds do not commute with type-sets.** A type-add whose
  `AppliesTo` reads a type (Urborg, Tomb of Yawgmoth's "each land";
  Maskwood Nexus's "creatures you control") depends, under CR 613.8a,
  on any same-layer effect that writes that type. The catalog has
  type-*sets*: `SetAttachedTypes` (Song of the Dryads, Kenrith's
  Transformation, Darksteel Mutation), Arixmethes, Slumbering Isle's
  slumber, The Warring Triad's self type-strip, and crew's "becomes an
  artifact creature". Maskwood Nexus (#404) and Arixmethes (#480)
  merged on 2026-09-13, a few hours after #414. Song of the Dryads
  (#563) merged on 2026-09-14.
- **Reproduced on develop `7c1ae9b`** with throwaway probe tests
  (re-run 2026-09-16, not committed), all in layer 4. The rules result
  is the same whichever card entered first; the engine's result isn't:

  | pair | engine, in the wrong entry order | rules |
  |---|---|---|
  | Urborg (older) + Song of the Dryads (newer) on a Sol Ring | `[Forest]`, taps for {G} only | a Forest Swamp |
  | Urborg (older) + Arixmethes, slumbering (newer) | no subtypes, {G}{U} only | a Swamp too |
  | Maskwood Nexus (older) + a Vehicle crewed later | not every creature type: no lord pump, no haste from Goblin Chieftain | every creature type |
  | Maskwood Nexus (older) + The Warring Triad under eight graveyard cards | not a creature, yet still every creature type | not every creature type |
  | Maskwood Nexus (older) + Arixmethes, slumbering | a land that is every creature type | not every creature type |

  Crew is stamped when it resolves, so the Maskwood + Vehicle order is
  the usual one, for all six catalog Vehicles.
- **The engine already resolves one CR 613.8 case**: ability removal,
  by iterating to a fixed point ([ADR 0046](0046-layer-6-authoritative.md) §4).
  Part of that is itself wrong (see the note on ADR 0046 §4).
- **The cost argument is not settled either.** A required read/write
  declaration on every `StaticAbility` is one design, not the only one.

Tracked in [#668](https://github.com/krakenhavoc/cmd_and_ctrl/issues/668)
(an ADR, then CR 613.8 dependency ordering in layer 4) and
[#669](https://github.com/krakenhavoc/cmd_and_ctrl/issues/669) (ability
removal across layers, and Song of the Dryads' CR 305.7 loss), which
comes first.

**Superseded 2026-09-18 by [ADR 0067](0067-layer-dependency-ordering.md).**
This section's deferral is spent: CR 613.8 dependency ordering is
implemented for layer 4, detected by trial application rather than by
the declared read/write set this section priced and declined. Every
pair in the table above now comes out the same whichever card entered
first, the caveats are off Urborg, Song of the Dryads, Arixmethes,
Maskwood Nexus and The Warring Triad, and the AGENTS.md §7 (now docs/adding-cards.md) hold list
is released. The paragraphs above are left as written, as the record
of why #414 did not build it.

## Consequences

- Clone, Phyrexian Metamorph, Spark Double and Sakashima the Impostor
  work, and #335 closes.
- A copy inherits the copied card's catalog behaviour for free, which
  means every card added to the catalog from now on is also a card
  Clone can usefully copy.
- A permanent spell's entry can now pause for any prompt without
  losing the permanent.
- One new carried field on `Card` (`PrintedSelf`), one on
  `PendingChoice` (`CopyOptions`), one new `PendingChoiceKind`, one
  new `EventKind`.
- Not covered, declared: a copy effect with a duration (Mirage Mirror,
  Cytoshape); an "except" clause that GRANTS an ability rather than
  editing printed values (Sakashima's own return-to-hand ability); a
  declined Clone surviving as a 0/0, which is the engine's
  pre-existing printed-0-toughness SBA convention and not specific to
  copying.

## Amendment (2026-09-18, #920): a resolving spell keeps its stack metadata until resolution finishes

This ADR is about copying a PERMANENT as it enters; CR 707.10's copy
of a SPELL on the stack shipped separately in S30
(`server/internal/game/spell_copy.go`, #95). Both live here because
they share the copiable-value rule, and this amendment is about the
spell half.

**The bug.** `resolveTopOfStackLocked` deletes the resolving item's
`StackMeta` entry before it calls `OnResolve`, and
`resolveTopAbilityLocked` does the same. `CopySpellForEffect` finds
its source card and its announce-time choices through that map, so an
effect that says "that player may copy THIS spell" — CR 707.10, where
the copy is created by the resolving spell's own effect — found
nothing and did nothing. The whole Chain cycle prints that sentence;
Chain of Vapor is the card the #568 work stopped at.

**Decision: one slot on the game, `Game.resolving`**
(`server/internal/game/resolving_item.go`), holding the live
`*StackItem` and a VALUE copy of the card the stack held.

Two things are gone by the time the copy is actually made, and the
slot answers for both:

- the META, deleted above — the whole subject;
- the CARD, because the copy decision is a PROMPT. Chain of Vapor's
  "may sacrifice a land" pauses the resolution,
  `resolveTopOfStackLocked` carries on and routes the spell to its
  owner's graveyard, and the answer arrives afterwards. The copy is
  therefore built from last-known information. In the rules the spell
  is still on the stack at that moment — CR 608.2n puts it into the
  graveyard as the final step of its own resolution — and LKI is how
  that difference is spelled here.

**The lifetime is one event batch, and that is the terminal
outcome.** The slot is set when an item begins to resolve and cleared
by `beginEventBatchLocked`, which runs at exactly the two points where
play moves on (#829, CR 603.2c): the next resolution, and the cursor
entering a step. So it survives any number of paused continuations
belonging to the resolution that opened it — ADR 0013 §5's case — and
not one event past it. It is safe because a resolution-time prompt
BLOCKS the table (`choice_gate.go`): the cursor cannot walk past an
open copy decision, and nothing else can resolve under it.

A separate defer-clear at the end of `resolveTopOfStackLocked` was the
obvious alternative and is wrong for exactly this reason — the
function returns while the question is still open, so the clear would
land before the answer.

**It widens no other lookup.** `stackSpellLocked` falls through to the
slot only when the requested ID is the resolving item's own, so
Reverberate pointed at a spell that was countered in response still
gets `ErrCardNotFound`, which is the outcome its callers are written
for. The slot parks ABILITY items too, with no card, so that "the item
currently resolving" has one answer rather than a hole; nothing copies
an ability yet, and that remains its own seam.

**Snapshot classification.** `resolving` is `dropped` in
`snapshot_drift_test.go`, for the reason `enteringTokens` is: between
actions it is set only for a resolution paused on a prompt, and that
prompt's own resume frame is already counted in
`ContinuationCensus.ChoiceResumeFrames`. Its `*StackItem` carries an
`Effect` closure the snapshot could not represent anyway. `Clone`
SHARES the pointer rather than deep-copying it, because the paused
prompt's resume frame holds that same `*StackItem` (`may_choice.go`'s
contract) and a second copy would be an item the frame is not writing
through; the struct is replaced wholesale at each batch and never
mutated in place, so nothing can diverge.

**Cards.** Chain of Vapor (`CompletenessFull`) and Chain of Smog (one
caveat: the two cards discarded are random, which is `DiscardCards`
everywhere in the catalog and not this card's doing). Both give the
copy to the player who chose to make it, per CR 707.10b, which is what
lets the chain walk around the table.

## Amendment 2026-09-18 — an "except" clause may grant an ability and add a subtype (CR 707.9a, CR 707.9b) · Accepted · S45

The Consequences above declare "an 'except' clause that GRANTS an
ability rather than editing printed values" out of scope. That
deferral is spent. [#665](https://github.com/krakenhavoc/cmd_and_ctrl/issues/665)
lifts it; the paragraph is left as written, as the record of why the
original PR stopped where it did.

### What was actually missing

Not a grant mechanism — a place for the grant to LIVE. CR 707.9a's
second sentence is the hard half: an ability a copy effect grants is
part of the copiable values, so a later copy copies it. A closure
hanging off the replacement that made the copy cannot be copied again
and cannot be snapshotted. And every ability the engine reads is
found through `CatalogKey`, which after a copy is the COPIED card's
key, so a granted ability had nowhere to key on.

### Decision 6. The grant rides in `PrintedValues`, as a NAME

`PrintedValues.GrantedAbilities []string` holds catalog keys, not
closures, and `Card.GrantedAbilities` is the flat printed field it
materialises onto — the same pairing `Keywords` and `TypeLine`
already have. Everything else follows for free: `CopiableValuesOf`
copies it, so a Clone of a Phantasmal Image inherits the grant
(CR 707.9a); the snapshot carries it and `clone.go` deep-copies it,
because names serialise; `restorePrintedSelf` clears it on the way
out, because CR 400.7 makes the card in the graveyard the card again.

The abilities themselves are static catalog data, declared by the
card that grants them (`effects.Spec.Grants`, a list of
`AbilityGrant{Key, Triggered, Static, Activated}`) and filed in the
same `defs` map cards use, under `game.GrantKey(Key)`. That is the
shape [ADR 0064](0064-emblems.md) / #623 already uses for an emblem,
for the same reason: an object needs abilities the catalog can find,
and it is not a card. `Register` panics on an empty key, a duplicate
key, or a bundle with no abilities; the census still counts cards,
because a grant is not one.

### Decision 7. ONE lookup seam: the catalog KEY carries the grants

`CatalogKey(c)` is already the single place a `Card` becomes a
catalog answer — #940 put CR 708.2a's face-down silence there as an
empty return. A card carrying grants now returns a composite:

	no grants  →  "<oracle_id>"                       (unchanged)
	grants     →  "<oracle_id>|grant:<name>|grant:…"

and `catalogDef` answers a composite key by MERGING the card's
definition with each grant's (`game/copy_grants.go`). Nothing else in
the engine changed: the trigger harvester, the layer pass's static
gather, `ActivateCatalogAbility`, the replacement gather, the cost
modifiers and the view's auto bit all already went through those two
functions, so all of them see a granted ability without a reader of
their own. There is no second path to keep in sync, which is the
whole point of doing it at the key rather than beside it.

Three consequences worth stating:

- **Ability removal still wins.** `CatalogAbilityKey` returns `""`
  for a permanent under a CR 613.1f effect, before any of this is
  consulted, so "loses all abilities" takes the granted one too.
- **Face-down still wins.** `CatalogKey` returns `""` for a face-down
  permanent first (CR 708.2a): no text means no granted text.
- **A grant on a card with no catalog entry is the normal case.**
  Phantasmal Image copying an imported vanilla bear has exactly one
  ability, and it is the granted one, so `mergedCatalogDef` returns a
  definition even when the base lookup is nil.

Two sites read a catalog key as an IDENTITY rather than as a lookup
and now strip the suffix with `game.BaseCatalogKey`: `EmblemKey`
derivation (`game/emblem.go`) and the catalog's own `effects.Lookup`
of the Spec registry (`batch16_helpers.go`).

### Decision 8. `AddSubtype` / `RemoveSubtype` join the except-clause helpers

CR 707.9b's "it's an Illusion in addition to its other types" is an
ADD, not a SET: the copied Bear stays a Bear. The set form ("except
it's a 4/4 black Zombie") already lives in the token-copy template
(`retypedTypeLine`) and deliberately stays there.

### Cards

**Phantasmal Image** (new; caveat: the declined 0/0 survives, the
engine-wide printed-zero-toughness convention Clone also declares)
and **Sakashima the Impostor**, which drops its caveat and is now
Full.

### Still not covered

A copy effect with a DURATION (Mirage Mirror, Cytoshape) is
unchanged and still open — including the question this amendment
raises for it: when a timed copy effect ends, the grant ends with it,
because the grant is part of the copiable values the effect
installed. Granted MANA abilities have no slot (`AbilityGrant` names
three kinds), because no printed copy effect grants one and the
engine reads mana abilities off the card object as well as the
catalog, which would be a second seam. A granted ability's TEXT is
not projected onto the wire, so the client shows the copy's abilities
without it.

## Amendment 2026-09-18 — a copy of a permanent spell becomes a token as it resolves (CR 608.3f, CR 111.13) · Accepted · S45

A spell-copy rule (CR 707.10, `game/spell_copy.go`) rather than an
entry-copy one, but what it settles is a copiable-values question, so
it lands here with the rest of CR 707.
`resolveTopOfStackLocked` used to meet a resolving copy of a
permanent spell with an `EventEffectError` and cease it to exist:
"copying a permanent spell is not implemented". No catalog card
reached the guard, because every copy card in the S30 batch targets
an instant or sorcery. Double Major does.
[#666](https://github.com/krakenhavoc/cmd_and_ctrl/issues/666)
replaces the refusal with the rule.

### Decision 9. The copy becomes a created TOKEN, through the one creation path

*Amended 2026-11-20 (#4994): the token is NOT created, and takes no
creation window. See the amendment of that date at the end of this ADR.*

CR 608.3f: a resolving copy of a permanent spell does not put a
permanent card onto the battlefield — a token that is a copy of the
spell enters instead, and the copy ceases to exist (CR 111.13). The
old guard's reasoning was sound as far as it went: a second
card-shaped object carrying the original's oracle ID on the
battlefield is worse than nothing, because a bounce spell turns it
into a card in somebody's hand. A token is what makes it neither.

`resolvePermanentSpellCopyLocked` (`game/spell_copy.go`) takes the
copy off the stack FIRST — the creation can pause on a CR 616
ordering prompt, and a copy left on the stack whose `StackMeta` the
resolver has already deleted is an object nothing can resolve — and
then calls `CreateTokensThenForEffect`, [ADR 0061](0061-token-creation-and-discard-are-replaceable-events.md)
/ #923's ONE token-creation path. Everything that makes a token a
token follows from that and from nothing this change wrote:

- the CR 701.7b creation window opens, so **Doubling Season doubles
  it** and Academy Manufactor could rewrite it;
- the token then takes the ordinary battlefield entry
  (`enterBattlefieldThroughPipelineLocked`), so enters-tapped,
  enters-with-counters, `EventETB` and `fireETBHookLocked` all reach
  it and the entry can pause and resume;
- `Card.IsToken` is true because the template carries the Token
  supertype (`PrintedValues.MakeToken`), so CR 704.5d removes it from
  any zone but the battlefield and a bounce cannot make it a card.

The template is the spell's copiable values with the face settled the
way the ordinary permanent branch settles it, so CR 707.10g falls out:
a copy of a double-faced permanent spell is double-faced.

### Decision 10. The spell copy carries an "except" clause too, and it is the same one

`CopySpellForEffect` gains an `except func(*PrintedValues)`, and
`effects.CopySpell` an `Except` field — the SAME `PrintedValues` an
entering permanent's except clause edits (Decision 3). Double Major's
"except it isn't legendary if the spell is legendary" is
`v.RemoveSupertype("Legendary")` with no condition of its own,
because removing an absent supertype is a no-op.

It is applied where the copy is CREATED, before anything is queued,
rather than carried into the CR 707.10c re-target prompt: that
continuation crosses a snapshot and a closure cannot, so what the
frame carries is the already-edited card. The modification is
therefore on the copy from the moment it exists, is what the copy's
own copiable values say, and is still there on the token it becomes.

### Decision 11. What travels with the token, and what does not (CR 707.2)

The token is built from the copiable values and the Token supertype,
so three things that arrived alongside this work stay out of
`PrintedValues` on purpose:

- **`StackItem.Foretold`** (#987) — how the spell was CAST.
  `createSpellCopyLocked` builds the copy's meta field by field and
  does not carry it, which is right: a copy is created, not cast, so
  it was never cast from a foretold card.
- **`Card.FaceDownKind`** (#987) — an exile status, not a permanent's.
  It is not a `PrintedValues` field, so no copy and no token can be
  born face down. CR 707.2's face-down clause is the PERMANENT case,
  already handled by `printedCharacteristic`'s
  [ADR 0069](0069-face-down-objects.md) early return, and
  `FaceDownIsPermanent` is false for the exile kinds.
- **`PaidCost.OptionalCosts`** (#988) — what was PAID. Not a
  characteristic, and not on `PrintedValues`. But it does reach the
  token, because CR 707.10b copies the choices made when casting and
  CR 400.7d carries them onto the permanent: #988 puts them on the
  copy's stack item, and `resolvePermanentSpellCopyLocked` stamps
  `Card.PaidOptionalCosts` onto the template the way the ordinary
  permanent branch stamps it onto the entering card. A Double Major on
  a Wolfbriar Elemental kicked twice therefore makes a token that
  creates its own two Wolves. Without the stamp the copy silently
  makes none, which is the failure this decision exists to prevent.

`spell_copy_token_test.go` pins all three, and
`TestDoubleMajorsTokenCountsTheKicksTheCopyInherited` pins the third
end to end.

### Cards

**Double Major**, Full. It is the first card in the catalog to copy a
permanent spell at all.

### Still not covered

Copying an ABILITY (Lithoform Engine's other halves, Strionic
Resonator) is a different shape and still open. A token copy of an
AURA spell would enter attached to nothing and be put into the
graveyard by CR 704.5m — correct by accident rather than by design,
and no printed card in the catalog reaches it. X is not re-derived
for the token: the copy's `XValue` reaches its `OnResolve`, but a
creature whose printed P/T is defined by X has no characteristic-
defining ability in this engine to read it back.

## Amendment (2026-09-22, #1196): the copy's re-target is checked by the CR 115.7 gate

"You may choose new targets for the copy" is CR 707.10c, and CR 707.10c
is CR 115.7c by reference — the same sentence Deflecting Swat prints.
`resolveCopySpellTargetsLocked` used to check the answer with
`validateTargetsLocked`, the **announce** gate, which is stricter than
the rule in one direction and looser in another: it refused a target
the player left alone that had since become illegal (CR 115.7c allows
exactly that), and it accepted a different NUMBER of targets than the
original was announced with (CR 115.7 never changes the count).

It now calls `game.retargetCheckLocked` with `RetargetChooseNew` and
the copied item's targets as the "old" list — the same check the
stack-item retarget entry point runs. What stays separate is the
APPLICATION: a retarget rewrites `StackItem.Targets` in place, while a
copy still builds a new object from the answer
(`createSpellCopyLocked`), because the copy's characteristics are a
snapshot taken when the copy was created and the original may be gone.

See [ADR 0019's 2026-09-22 amendment](0019-structured-targeting.md)
for the gate itself.

## Amendment 2026-09-22 — copying an ABILITY on the stack (CR 707.10, CR 707.10a) · Accepted · S45

Issue [#1223](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1223).
"Still not covered", above, named copying an ability as a different
shape. It is not a different shape. It is the same rule with one
branch at the end, and this amendment is mostly the argument for why
almost nothing had to be written.

### What CR 707.10 actually distinguishes

Nothing in CR 707.10 is about spells. It says a copy of a spell or
ability is a new object with the original's characteristics and "any
choices made when casting or activating it" — modes, targets, X, the
value of a divided division, whether an optional additional cost was
paid — and CR 707.10a adds that the copy is created rather than cast,
activated or triggered.

The engine had all of that already, for spells. What it did not have
was somewhere to PUT an ability copy, because `createSpellCopyLocked`
pushes a `Card` into the stack zone and an ability has none: its
source permanent stays on the battlefield and the item is a `StackMeta`
entry alone.

### Decision 12. One copy path, one branch, and the branch is the last step

`copySpellFrame` is now `copyFrame`, `copySpellResume` is `copyResume`,
and `resolveCopySpellTargetsLocked` is `resolveCopyTargetsLocked`.
Everything before the final step — `offerCopyTargetsLocked`'s decision
whether to prompt at all, the CR 707.10c "you may choose new targets"
prompt, the submit gate, the #809 refresh that re-reads a frozen legal
set, the CR 800.4 departure rule — is written once and serves both
shapes. The ONE branch is `createCopyLocked`, on `item.Kind`:

```go
if item.Kind == StackItemSpell {
        g.createSpellCopyLocked(src, item, controller, targets)
        return
}
g.createAbilityCopyLocked(item, controller, targets)
```

The frame needed no new field. It already carried `src Card`, and for
an ability that is the SOURCE PERMANENT — which is the object
CR 702.16b tests targeting legality against, exactly as the copied
spell is for a spell copy. Nothing between the prompt and the branch
has to know which kind it is holding.

**#1196's gate comes along for free, and that is the payoff.** The
amendment above put `retargetCheckLocked` with `RetargetChooseNew`
into the copy's submit half, because CR 707.10c is CR 115.7c by
reference. That submit half is now the SHARED one, so an ability copy
is checked by the CR 115.7 gate without a line of its own: a target
the chooser left alone may stay even if it has become illegal, and the
NUMBER of targets cannot change, for a copied ability exactly as for a
copied spell. Neither amendment had to know about the other — the
shape is what made them compose.

`Game.CopyAbilityForEffect(itemID, controller, mayChooseNewTargets)` is
the entry point. `itemID` is a STACK ITEM id and not a card id, and
that is the whole reason `Event.StackItemID` exists: a permanent can
have several of its abilities on the stack at once, so naming the card
cannot say which one.

### Decision 13. CR 707.10a is said by omission, not by a flag

`createAbilityCopyLocked` emits no `EventActivateAbility` and no
`EventTrigger`. That is the same discipline `CopySpellForEffect`
already applies to `EventCast`, and for the same reason: a
"don't fire" flag is a thing every future watcher has to be taught to
read, while an event that was never emitted is a thing nothing can
see. Two bugs fall out of it for free — Rings of Brighthearth does not
trigger off its own copy, so the loop terminates, and a "whenever an
opponent activates an ability" watch cannot count one activation
twice.

A mana ability is unreachable for the same structural reason rather
than by a check: CR 605.3b keeps it off the stack entirely, so there
is no item id to hand in, and `CopyAbilityForEffect` answers
`ErrCardNotFound`. Rings of Brighthearth's printed "if it isn't a mana
ability" needs no predicate — it watches `EventActivateAbility`, and a
mana ability announces `EventManaAbilityActivated`.

### Decision 14. What travels, and the one judgement call

The copy carries the characteristics and the choices: kind, source,
label, `Effect`, the `targetSpec` and `modeSpec` the CR 608.2b
re-check reads, targets, modes, `XValue`, `Distribution`, the CR
603.12 reflexive `Payload`, and — the second half of #1223 —
`StackItem.Trigger`, the triggering event.

It does NOT carry `DoubledBy` (CR 603.2d attribution is about an extra
INSTANCE, not a copy), `Ordered` (a copy is put straight on the stack,
not through the APNAP queue), or any of the cast-time fields
(`HoldPriority`, `CastFromZone`, `AltCost`, `Foretold`, `FaceDown`,
`AltCostExiles`, `SplitSecond`), none of which is meaningful on an
ability item.

**The judgement call is `PaidCost`.** A spell copy carries only
`OptionalCosts` and zeroes the rest. An ability copy carries the whole
record MINUS the mana (`copiedPaidCost`): counters removed, counters
added, life paid, optional costs. The argument is the split #761 and
#789 already drew. The mana half is about a PAYMENT, and no payment
was made — the Dawnglow Infusion ruling, and `NoManaSpent()` being
true of a copy is right. The other fields are read back at resolution
as facts about the ANNOUNCEMENT, the way `XValue` is ("for each
counter removed this way"), and a copy that zeroed them would silently
resolve those clauses for nothing. `OnPaper` stays false alongside the
empty mana slice: a copy's record is KNOWN, and known to be nothing.

### Decision 15. Targeting an ability is `TargetSpec.Abilities`, on the card `TargetRefKind`

ADR 0065 listed "targeting an ABILITY on the stack" as open because
the stack ZONE holds spell cards. `TargetSpec.Abilities` opens the
`StackMeta` walk beside the zone walk, and `AbilityOK` narrows it
("target TRIGGERED ability you control"). The enumeration is ordered
by `Seq`, which is the order `resolveTopAbilityLocked` already uses,
so the picker's list is the stack's order and two runs of one game
cannot disagree.

**A chosen ability rides an ordinary `TargetRef{Kind: TargetCard}`
whose ID is the stack item's**, not a fifth `TargetRefKind`. The wire
projection, the client picker, `internal/legal`'s enumerator and the
CR 608.2b re-check all key on "a uuid that has to still be there",
which is exactly as true of an item as of a card; a new kind would
have had to be taught to every one of them to say the same thing. The
two id spaces do overlap by design — a spell item's id IS its card's
instance id — so the ability branch excludes `StackItemSpell` and a
clause that admits both still resolves each ref to exactly one thing.

The CR 702 keyword gate is deliberately not applied to an ability
candidate. An ability on the stack is neither a permanent nor a
player, so nothing about it can have hexproof, shroud or protection,
and running the check would be asking a question with no subject.

### Cards

Strionic Resonator, Lithoform Engine and Rings of Brighthearth ship
`full`; Weaver of Harmony's copy activation came off its caveat at the
same time ("from an enchantment source" is `AbilityFromSource`).

### Still not covered

Peter Parker's Camera (#395) and Gogo, Master of Mimicry (#396) copy
on a different axis again and are still open. A copy of an ability
whose source has left is judged against a source-less `TargetSource`
for its re-target prompt, which is the declared limitation ADR 0072 §2
already records for the CR 608.2b re-check.

## Amendment (2026-09-23, #1211): the ability-target clause is general targeting

Decision 14 above ("a chosen ability rides an ordinary
`TargetRef{Kind: TargetCard}`") was written for the copy family, which
was the only family that could use it. It is not a copy decision and
it no longer lives here: **`TargetSpec.Abilities` / `AbilityOK` are
the targeting vocabulary's**, and the whole of CR 115.4 — "counter
target activated or triggered ability", "target spell or ability" —
is written on them.

Nothing above changes. `AbilityOnStack` is still the copy family's
clause and still means "target activated or triggered ability"; what
joined it is `TargetSpellOrAbility`, a spec that sets `Zones:
{ZoneStack}` **and** `Abilities: true` so one clause enumerates both
halves of the stack, and a `StackItemPredicate` vocabulary that
narrows a spell and an ability with the same function.

The canonical statement is now
[ADR 0019's 2026-09-23 amendment](0019-structured-targeting.md#amendment-2026-09-23-1211-targeting-an-ability-on-the-stack-cr-1154);
read this section as the copy family's use of it.

## Amendment 2026-09-23 (#1255): a spell that left the stack is copied from last-known information (CR 608.2h)

Issue [#1255](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1255),
filed from [ADR 0086](0086-storm-and-the-turns-cast-order.md)
Decision 6. Builds on the #920 amendment above (`Game.resolving`) and
on #1206 / #1235 (`copyFrame`, `resolveCopyTargetsLocked`,
`createCopyLocked`), none of which changes.

### The line CR 608 draws

Two rules answer "what does a copy effect do when the spell it is about
has left the stack", and which one applies is decided by the **wording**
of the copy effect, not by the copy:

- **CR 608.2b** governs a copy effect that TARGETS the spell —
  Reverberate, Twincast, Dualcaster Mage, Lithoform Engine. The target
  is illegal once it has left the stack, and a spell or ability whose
  every target is illegal does nothing at all. The engine's CR 608.2b
  re-check already counters such an item before its effect runs, and
  `CopySpellForEffect`'s `ErrCardNotFound` is the backstop for a
  multi-target item.
- **CR 608.2h** governs a copy effect that NAMES the spell without
  targeting it — storm ("copy it"), Thousand-Year Storm, Doublecast and
  Galvanic Iteration ("copy that spell"). The effect uses the spell's
  last-known information, so the copies are made.

The #920 amendment already took one step down the second road: a
spell copying ITSELF ("copy this spell") reads `Game.resolving`, whose
card is last-known information once the copy decision has paused. This
amendment takes the rest of it, and keeps the first road where it was.

### Decision 16. A last-known-stack record, taken at the one exit choke point

`Game.lastKnownStack` (`server/internal/game/stack_lki.go`) holds a
VALUE copy of the card and stack item of every spell that leaves the
stack **without resolving** this turn. It is written by
`routeCardToZoneLocked` when the source zone is the stack — the path
every counterspell, every Remand-style return, every "exile target
spell" and airbend, and the sandbox's manual move all share — and
before the replacement pipeline runs, while the card and item are still
the spell's.

*Note, 2026-09-23 (#1318):* the condition used to be "the route has
`DropStackMeta` and the source zone is the stack". Only the counter,
return-to-hand and sandbox routes set that flag, so an airbent spell was
neither recorded here nor retired from `StackMeta`. The flag is gone and
the source zone decides both — see
[ADR 0013 §5ad](0013-replacement-effects.md).

Resolution is deliberately not a writer. The only effect that can name
a spell after it resolves is its own, and `Game.resolving` answers for
that. It is cleared at the turn boundary: every copy effect that names
a spell is a stack object created while the spell was on the stack, and
the stack is empty before a turn can end.

**Clone carries it; the snapshot does not.** `RestoreFrom` COPIES the
map rather than sharing it, unlike `resolving`, because the record is
inserted into in place and an undo snapshot can be restored twice. The
snapshot drops it with a census reason: every reader is a stack item or
delayed trigger whose behaviour is a closure (`ContinuationCensus.StackEffects`,
`.DelayedTriggerEffects`), so a snapshot that could need it is not a
restore point anyway.

### Decision 17. The lookup is a second entry point, chosen by the card

`CopyLastKnownSpellForEffect` finds the spell on the stack, then in the
resolving slot, then in the record; everything after the lookup is
`copySpellFromLocked`, the body `CopySpellForEffect` now shares.
`CopySpellForEffect` is unchanged and still strict. On the catalog side
the choice is `CopySpell.FromLastKnown`, set by the card file, because
the card's wording is the only thing that knows which rule applies —
a flag on the shared lookup would have to guess.

Nothing past the lookup needed to change, which is the #920 payoff:
the "except" clause, the CR 707.10c offer, `copyFrame` and
`createSpellCopyLocked` all work from value copies of the card and the
item, so a copy of a countered spell is built exactly like a copy of a
spell still on the stack — a new object with a fresh instance ID and
the original's targets, modes, X and optional-cost record.

### Cards

Grapeshot and Brain Freeze (through `Storm()`, and so every storm card:
Empty the Warrens, Flusterstorm, Tendrils of Agony), Thousand-Year
Storm, Doublecast and Galvanic Iteration. Reverberate is pinned
unchanged by `TestReverberateOnACounteredSpellCopiesNothing`.

### Still not covered

Breeches, the Blastmaker's reflexive "copy that spell" is the same
non-targeting shape and has not opted in; it is one field and a test,
filed as #1288. A spell that left the stack on an EARLIER turn cannot
be copied from last-known information — nothing in the catalog can ask.

*Note, 2026-09-23 (#1288):* Breeches has since opted in — Decision 19
below.

## Amendment 2026-09-23 (#1340, #1288): a copy that leaves the stack goes nowhere, and Breeches copies from last-known information

Issues [#1340](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1340)
(found while building [ADR 0090](0090-preparation-cards.md)) and
[#1288](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1288) (the
"Still not covered" line of the #1255 amendment above). Tracker #888.
No new ADR number: both are this ADR's copy path.

### Decision 18. The stack exit ends a copy; it does not land it

CR 707.10a: "If a copy of a spell is in a zone other than the stack, it
ceases to exist." CR 704.5e says the same as a state-based action. The
resolution frame has honoured that on both of ITS exits since S30
(resolve, and the CR 608.2b fizzle → `ceaseToExistLocked`). The OTHER
exits — counter, Remand-style return, "exile target spell", airbend,
the sandbox move — all reach `routeCardToZoneLocked`
(`server/internal/game/zone_route.go`) since #1318 / #1345, and it never
asked whether the spell was a copy. A countered Twincast copy was a real
Lightning Bolt in its controller's graveyard, and nothing removed it:
the CR 704.5d sweep looks at tokens, and the CR 704.5e sweep ADR 0090
added looks only at `Card.PrepareCopy`.

The fix is at the choke point, not in a sweep:

- `routeCardToZoneLocked` takes the last-known record (Decision 16) as
  before, fills the move's cause, and then — for a stack object whose
  item says `IsCopy` — goes straight to `executeZoneRouteLocked`
  **without opening the replacement window**. No replacement has a card
  to act on, and a copy must not pause on a prompt about a zone it will
  never reach. The concrete case is CR 903.9: `createSpellCopyLocked`
  copies the whole `Card`, `IsCommander` included, so a countered copy
  of a commander spell used to ask its owner about the command zone.
- `executeZoneRouteLocked` owns the drop (`spellCopyLeavesStackLocked`,
  `spell_copy.go`), before it resolves a destination, so the inline path
  and the resume path cannot drift and a departed owner cannot turn a
  drop into an error. The copy leaves the stack and its `StackMeta`
  record, and the route's continuation runs from the terminal outcome as
  it does for every exit — `ExileSpellThenForEffect`'s caller hears
  "not exiled", so Aven Interrupter plots nothing.
- **The event is the route's, minus the landing.** A counter still
  countered the copy (CR 701.6a), so a `Countered` route emits
  `EventCounterSpell` exactly as it does for a card. Every other route
  emits the ceasing-to-exist shape `ceaseToExistLocked` and
  `prepareCopyCeasesLocked` already use: `EventZoneMove` out of the
  stack with no `NewZone`. Never a move into a graveyard, hand or exile.
- **"Is this a copy" reads the resolving slot too** (`stackCopyLocked`).
  A copy whose own effect moves it has already had its `StackMeta` entry
  taken by the resolver while its card still stands on the stack; only
  #920's `Game.resolving` still knows it is a copy.

Why not the issue's other suggestion — mark the copy's `Card` and let a
CR 704.5e sweep remove it, the way ADR 0090 does for prepare copies: the
brief landing is observable. A copy that sits in a graveyard until the
next state-based check is seen by every "put into a graveyard from
anywhere" watcher in between, and by a `then` that reads the board. The
prepare copy keeps its sweep, because a prepare copy legitimately lives
outside the stack (in exile, CR 722.3c); a spell copy never does. A cast
prepare copy is `IsCopy` on the stack, so it now ceases at the exit too,
and the sweep stays its backstop for the other zones.

`exileStackObjectLocked` (`end_combat.go`, CR 724.2b) loses the `IsCopy`
branch it carried for the same reason: both of its routes end at
`routeCardToZoneLocked`, which now ends a copy — the resolving one
included — so the branch was a second copy of the rule.

### Decision 19. Breeches opts in to last-known information

Breeches, the Blastmaker's "when you win the flip, copy that spell"
names the spell and does not target it, so CR 608.2h governs, as
Decision 17 describes. `breechesCopyThatSpell` sets
`CopySpell.FromLastKnown`. A Bolt countered after the flip is won and
before the reflexive trigger resolves is copied from the record, with
its target, and the copy deals 3.

### Cards

Twincast, Grapeshot (storm), Aven Interrupter and Breeches, the
Blastmaker — `server/internal/cards/effects/spell_copy_exit_test.go` and
`breeches_the_blastmaker_test.go`. The engine shape is
`server/internal/game/spell_copy_exit_test.go`; the prepare copy is
`TestACounteredPrepareCopyCeasesToExist`.

### Still not covered

A copy of a commander spell still carries `IsCommander` on the stack
(`createSpellCopyLocked` copies the whole `Card`). CR 903.3 makes the
commander designation an attribute of the card, not a copiable value.
The one engine reader that mattered, the CR 903.9 exit, no longer sees
the copy; clearing the field on the copy is
[#1363](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1363).

## Amendment 2026-09-24 (#1574): "This ability can't be copied" is a fact on the stack item, refused at the one copy door

Issue [#1574](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1574),
found by slice E2 of the Edea deck ([#1565](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1565),
PR [#1577](https://github.com/krakenhavoc/cmd_and_ctrl/pull/1577)). Tracker #888.
No new ADR number: this is the ability-copy path of the 2026-09-22
amendment above.

Gogo, Master of Mimicry prints "{X}{X}, {T}: Copy target activated or
triggered ability you control X times. … This ability can't be copied".
E2 shipped half of the last sentence, as a predicate on Gogo's own target
clause that refused a Gogo activation. Nothing stopped Lithoform Engine,
Strionic Resonator or Rings of Brighthearth from copying one.

### Decision 20. `StackItem.Uncopyable`, set at activation, read by `CopyAbilityForEffect` alone

- **The declaration** is `ActivatedAbility.Uncopyable` (card side),
  projected onto `game.ActivatedAbilityShape.Uncopyable`, and
  `ActivateCatalogAbility` copies it onto the stack item it builds.
  A granted activated ability gets it the same way, because a grant
  is projected through the same `activatedShapes`.
- **The fact rides the ITEM**, not the catalog, for the reason
  `AltCostExiles` does (CR 400.7g): the ability belongs to the object
  that activated it, and that object may have left, turned over or
  lost the grant by the time something tries to copy it. It is
  carried by `Clone` and by the snapshot (`stackMeta[].uncopyable`,
  additive, zero value "copyable"), classified `carried` in the drift
  plan.
- **The refusal is in `CopyAbilityForEffect`**, before the CR 707.10c
  re-target prompt. That function is the one door every ability copy
  comes through: `createCopyLocked` is reached for an ability only from
  the offer this function opens, and every card-side copier (the
  `CopyAbility` primitive, so Lithoform Engine, Strionic Resonator,
  Weaver of Harmony, Virtue of Knowledge's adventure, Rings of
  Brighthearth and Gogo itself) calls it. One check, and no copier can
  be written that misses it.
- **It returns nil**, not an error. The copy effect resolved and made
  nothing, which is CR 101.2's "can't" beating "can". It is the
  posture `TransformPermanentForEffect` takes for a permanent that
  can't transform (ADR 0079 decision 4), and it keeps the catalog soak
  from reading a legal resolution as a card that threw.

### What it deliberately does NOT do: narrow a target clause

The issue proposed dropping an uncopyable item from `AbilityOnStack`'s
legal set. That is wrong twice. `AbilityOnStack` is also Stifle's
clause ("counter target activated or triggered ability"), and Gogo's
ability can certainly be Stifled. More basically, "can't be copied"
restricts what a copy effect DOES, not what it may target, which is how
"can't be countered" already works in this engine
(`spellCantBeCounteredLocked` is read at the counter, and Counterspell
may still target Supreme Verdict). So Lithoform Engine may target Gogo's
activation and pay for it, and the copy is not made, as on paper.

E2's `notAGogoActivation` predicate is removed for the same reason. It
was a stand-in for this flag, and it added a targeting restriction the
card does not print. A Gogo may now target another Gogo's activation
(for instance a Spark Double's copy of Gogo, which is not legendary), and the
copy is refused at the door. A Gogo can never target its own activation
anyway: the targets are chosen before the item is on the stack
(CR 115.5).

A triggered ability that printed the clause would set `Uncopyable` on
the item its `Build` returns, because the item IS the declaration
there. No `TriggeredAbility` field is added until a card needs one.

### Cards

Gogo, Master of Mimicry comes off its caveat and ships `full`.
Lithoform Engine, Strionic Resonator and Rings of Brighthearth are
unchanged and now refuse a Gogo activation. The tests are in
`server/internal/cards/effects/gogo_sephiroth_hooks_test.go`.

## Amendment 2026-09-28 (#1593): a copy effect with a duration (CR 707.2, CR 611.2, CR 613.1a, CR 613.7) · Accepted · S45

Issue [#1593](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1593).
Tracker #888. No new ADR number: Decision 1 above reserved `Layer1Copy`
for exactly this class, and the Consequences and the #665 amendment's
"Still not covered" both name it.

### What was missing

"This artifact becomes a copy of target artifact … until end of turn"
(Mirage Mirror) is a copy effect created by a resolving spell or ability
(CR 611.2) on a permanent that is ALREADY on the battlefield. Three
things separate it from an entry copy:

- it has a **timestamp** of its own (CR 613.7), so two of them on one
  permanent are ordered, and an entry copy is under both;
- it **ends**, and when it does the permanent is whatever it was
  underneath — for a Clone that is the Clone's entry copy, not Clone;
- the copied object may be a **card in a graveyard** (Shifting Woodland,
  Lazav) that can leave while the copy lasts.

Decision 1's reason for materialising a copy onto the flat printed
fields still holds for all of it: the oracle ID, the printed P/T the
CR 704.5f check reads between recomputes, and the mana cost, keywords,
layout and faces live on no `Characteristic`. So a duration copy is
materialised too. What changes is that it has to be re-derived, not
settled once.

### Decision 21. The effect is a `ScopedEffect` carrying the copied values BY VALUE

A duration copy is an ADR 0041 data record: a `ScopedEffect` whose one
mod is **`becomeCopy`** (`ModBecomeCopy`), with the copied
`PrintedValues` — the except clause already applied — in
`Mod.Copy` (exactly one entry; `copyModProblem` refuses anything else at
registration and at restore). The affected set is pinned per CR 611.2c,
the duration is an ADR 0063 `Duration`, and the sweep, the pin's garbage
collection, undo and the snapshot are the ones every other record has.
Nothing about it is a closure, so a game holding one is a restore point.

Values, never a reference. The copied card is read ONCE, as the effect
begins — Cytoshape's ruling says so — so exiling Shifting Woodland's
graveyard card, or shuffling away Lazav's, changes nothing. A record
whose values name a granted ability bundle this binary's catalog does
not register is refused at restore, exactly as a `grantAbilities` mod
naming one is.

`becomeCopy` has its own reader (`readerCopy`), so the layer-pass
adapter, the replacement gather and the block-rule walk all skip it.

### Decision 22. Layer 1 is applied BEFORE the pass, by a materialiser, in timestamp order

`materialiseDurationCopiesLocked` (`server/internal/game/duration_copy.go`)
walks the battlefield and, for each permanent, finds the duration copies
that apply to it. Each copy effect sets every copiable value, with its
own except clause folded in, so applying them in timestamp order on top
of the entry copy leaves exactly the values of the latest one; that is
what it writes. Ties keep registration order, as the layer pass sorts
ties. It runs:

- at the top of every layer recompute, after the duration sweep and
  before `layerPassLocked`, so layers 2–7 run on its result (CR 613.1a);
- whenever the sweep drops a record, so the cleanup step's revert is
  visible to the next reader of `Card.OracleID` rather than only to the
  next recompute;
- when a record is registered, so the resolving ability's own
  continuation already sees the copy.

It is idempotent (a permanent already carrying the right values is not
touched), bumps the layer version when it writes, and emits no event —
it runs inside the recompute, where a listener would read a half-built
board (#930). `BecomeCopyForEffect` emits `EventCopyApplied` per
permanent after it has materialised.

`Layer1Copy` stays in `layerOrder` as the layer's name; no layer-pass
effect is filed in it, and the header comments that called it "for
copies with a duration, not supported yet" are corrected.

### Decision 23. `Card.DurationCopyBase` is the second baseline

`PrintedSelf` is still the card's OWN values, what CR 400.7 restores on
battlefield leave. `DurationCopyBase` is new: the layer-1 baseline UNDER
the duration copies — the entry copy for a Clone, the card's own values
for anything else. The first duration copy stashes it (and sets
`PrintedSelf` too, if no entry copy had), and when no duration copy
applies any longer the materialiser writes it back and clears it,
dropping `PrintedSelf` as well when the baseline IS the card's own, so
`IsCopy` is false again. The battlefield-leave path clears it with
`PrintedSelf`.

It is the one piece of state that cannot be re-derived: once a Cytoshape
has overwritten a Clone's printed fields, nothing else on the board
remembers what the Clone had copied. So it is `carried` in the drift
plan, in the snapshot mirror (`durationCopyBase`, additive — absent is
what every older file correctly says), and deep-copied by `clone.go`.
No schema bump: a binary that predates it refuses any file with a live
duration copy anyway, because the `becomeCopy` kind and the `copy` key
are both unknown to it (ADR 0041 P4).

The card-carried mana and activated ability slices are cleared whenever
a duration copy changes a permanent's identity, in either direction.
Both are catalog-rebuildable, and the reader falls back to the catalog
under the NEW key when they are empty — a copied token's key comes with
its copied values (#521).

### Decision 24. Catalog hooks switch because the KEY switches

Nothing in the trigger harvester, the static gather, the replacement
gather, `ActivateCatalogAbility` or the mana-ability reader changed.
They all key on `CatalogKey`, which reads the flat `OracleID` and
`GrantedAbilities` the materialiser writes, so the copy's triggered,
static, activated and mana abilities are the permanent's while the copy
lasts and are gone the moment it ends. That was Decision 1's payoff for
entry copies, and it is the same payoff here. An except clause that says
"and it has this ability" (Unstable Shapeshifter, Lazav, Dimir
Doppelganger) is a Decision 6 grant in the stored values; a keyword
("except it has haste", Cursed Mirror) is the new
`PrintedValues.AddKeyword`, a copiable value like any other printed
keyword.

An INDEFINITE copy of a single permanent drops the older copy records
that name exactly that permanent: they are invisible for as long as the
new one lasts, which is as long as the permanent does. Without it an
Unstable Shapeshifter would carry one `PrintedValues` per creature it
ever saw enter.

### Decision 25. "As this enters … until end of turn" is an entry copy that is re-filed

Cursed Mirror's copy lands as the artifact ENTERS, so its ETB triggers
must be the copied creature's — an entry copy's job. But its end has to
be a record pinned to the object's entry stamp, and the stamp is written
by the zone-move listener, after the copy lands. So
`CopySelector.UntilEndOfTurn` lands it as an ordinary entry copy, and
`settleTimedEntryCopyLocked` re-files it between the zone-move event and
`EventETB`: the flat fields stay, `DurationCopyBase` becomes the card's
own values, and an until-end-of-turn record pinned to the stamped object
is registered. Nothing in between can revert it, because until the
record exists the permanent has no `DurationCopyBase` and looks like any
Clone.

### Cards

Shifting Woodland and Cursed Mirror come off their caveats and ship
`full`. Mirage Mirror, Cytoshape, Mirrorweave, Lazav, Dimir Mastermind
and Dimir Doppelganger are new and `full`. Unstable Shapeshifter is new
with one caveat (below). Card side: `effects.BecomeCopy`
(`become_copy.go`), `EntersAsCopyOfUntilEndOfTurn`, and
`game.OwnPrintedValues` for "that card" read as last-known information.
The engine tests are `server/internal/game/duration_copy_test.go`; the
card tests are `server/internal/cards/effects/duration_copy_test.go`.

### Still not covered

- **Last-known copiable values of a permanent.** Unstable Shapeshifter
  copies "that creature"; if it left the battlefield before the trigger
  resolved, the engine has only the card, so a creature that was itself
  a copy (a Clone) is copied as the card rather than as what it was
  copying. Declared as the card's caveat. Lazav and Dimir Doppelganger
  copy a CARD, whose last-known values are its own, so they are exact.
  *(Covered since: the 2026-12-28 amendment for #9424 and #9425.)*
- A duration copy on a **face-down** permanent has no printed card in the
  catalog that reaches it and is not specifically handled. *(A permanent
  that **transforms** under a copy was on this line too; the same
  amendment covers it.)*

## Amendment (2026-09-28, #1723): a third duration — CR 611.2b's "until your next turn"

The "Still not covered" list above named Shapesharer and said
`BecomeCopy` would take the duration as a field "and wait only for a
card batch." That deferral is spent.

`BecomeCopy.Indefinite bool` covered exactly two durations — "until
end of turn" (false, the zero value) and no stated duration at all
(true) — which was every printed card of the class through Mizzium
Transreliquat. Shapesharer's "{2}{U}: Target Shapeshifter becomes a
copy of target creature **until your next turn**" is CR 611.2b's third
duration, and it does not fit a bool: a card cannot say "until end of
turn AND until your next turn" by setting two flags, and the two are
easy to confuse in exactly the way that matters here — "until your
next turn" ends as that turn BEGINS (CR 500.1), "until end of turn"
ends at the cleanup the turn already has.

`Indefinite` is replaced with `Duration CopyDuration`, a three-value
enum (`CopyUntilEndOfTurn` — the zero value, so every card registered
before this change reads exactly as it did; `CopyIndefinite`;
`CopyUntilYourNextTurn`). `Apply` builds the `game.Duration` from it,
reading "your" off `ctx.Controller()` for the new case — the ability's
controller, per CR 611.2b — rather than adding a field to carry a
player ID nothing else on the struct needs. `game.UntilYourNextTurn` is
not a new engine kind: it already exists (`UntilYourNextTurnDuration`,
used by cast bans and cast-permission windows) and `durationExpiredLocked`
already handles it generically for any scoped effect, `BecomeCopyMod`
included. So this is entirely a catalog-side change — one field, one
switch in `become_copy.go` — with nothing new to teach the sweep, the
snapshot, or undo.

### Cards

**Shapesharer** (new, `CompletenessFull`): `Duration:
CopyUntilYourNextTurn`. Two target clauses (#764) — "target
Shapeshifter" (`OfCreatureType("Shapeshifter")`, which a changeling
card, this one included, always satisfies) and "target creature" —
read positionally with `ctx.ClauseTarget(0)` / `ClauseTarget(1)`, the
Bite Down shape. **Lazav, the Multifarious** (new, `CompletenessFull`)
also uses `BecomeCopy`, with `Duration: CopyIndefinite` — the same
shape as Lazav, Dimir Mastermind one Lazav over — but its actual seam
is the second half of [#1723](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1723):
an activated ability's target bound to its own announced X. See
[ADR 0019](0019-structured-targeting.md)'s amendment of the same date.

### Tests

`server/internal/cards/effects/shapesharer_test.go` pins the duration
itself: the copy survives the cleanup of the turn it was made on (an
`UntilEndOfTurn` copy would not) and reverts only once the controller's
own next turn begins, after every other seat at the table has had one.

## Amendment (2026-10-02, [#1735](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1735)): a candidate filter may read the spell the permanent is entering from

Mockingbird's candidate list is "any creature on the battlefield with mana
value less than or equal to the amount of mana spent to cast this creature" —
the first copy filter that depends on the CAST rather than on the board.
Decision 3's selector already had what it needed: `CopySelector.Candidates`
is handed the entry event, and decision 4 made that event carry the resolving
stack item across the pause. What it lacked was a way to read the item, which
is unexported.

`Game.EntryCastCountsForEffect(ev)` is that read, and it returns
`game.CastCounts` — the one vocabulary a CR 614.1c clause already uses, now
with `ManaSpent` — rather than the item itself. The selector's signature is
unchanged. On the catalog side, `effects.EntersAsCopyOfFromCast` is
`EntersAsCopyOf` with a candidate filter that also receives the `CastCounts`;
`EntersAsCopyOf` and every card built on it are untouched. An entry that is
not a resolving spell (reanimation, flicker, a token) reads the zero value,
which is what Mockingbird's text says about a Mockingbird that was not cast.

Mockingbird's except clause ("it's a Bird in addition to its other types and
it has flying") is decisions 6–8's `AddSubtype` and `AddKeyword`, so a Clone
that copies it is a flying Bird too. The mana half — what "spent" means, and
why a waived payment reads as zero — is
[ADR 0068's amendment of the same date](0068-the-mana-spent-on-a-spell.md#amendment-2026-10-02-1735-the-total-spent-read-inside-the-entry-window).

## Amendment (2026-10-13, [#3172](https://github.com/krakenhavoc/cmd_and_ctrl/issues/3172)): a spell copy has an event

A spell copy is created, not cast (CR 707.10), so it fires no `EventCast`, and "whenever you cast **or copy** an instant
or sorcery spell" (magecraft, CR 207.2c) had nothing to watch. `createSpellCopyLocked` now emits `EventSpellCopied`
(Actor the copy's controller, CardID the copy, Source the spell it copies) once the copy is on the stack. Nothing else
watches it, and the public log says nothing (the copy is on the stack the table is looking at). `magecraftEvents` and
`instantOrSorceryCastOrCopiedByYou` are the catalog side; Archmage Emeritus, Storm-Kiln Artist and Sedgemoor Witch use
them. A copy of an ability emits nothing. Cards that say "cast" only keep `instantOrSorceryCastByYou`.

Back-out: drop the emit; the magecraft cards stop seeing copies (`TestCavCMagecraftTriggersOnCopies` fails).

## Amendment (2026-10-13, #3172, cav-g2): "except it's an artifact" replaces the types

`PrintedValues.SetCardTypes(types...)` is the clause with no "in addition to its other types" (Machine God's Effigy: "except it's an
artifact … (It's not a creature.)"): the copy's card types become exactly `types`, supertypes are kept and subtypes go with the types
they belonged to (CR 205.3d). `AddCardType` stays the "in addition" form. The Effigy also takes a registered mana-ability grant
(`AbilityGrant.Mana`, already merged by the copy-grant path) so the copy has "{T}: Add {U}" besides the copied card's abilities.

Back-out: remove the `v.SetCardTypes("Artifact")` line; `TestMachineGodsEffigyCopiesACreatureAsANonCreatureArtifact` fails.

## Amendment (2026-10-19, [#4128](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4128)): "This spell can't be copied"

See Double prints "This spell can't be copied." Abilities had the equivalent since #1574 (`StackItem.Uncopyable`, refused in
`CopyAbilityForEffect`); a spell had none.

**Decision.** `Spec.CantBeCopied` (carried to `CardDef.CantBeCopied`, reached through the `CatalogCantBeCopied` hook beside
`CatalogCantBeCountered`) is a property of the spell's printed text, keyed by `CatalogKey`. It is read at the two doors a spell
copy comes through:

- `copySpellFromLocked`, shared by `CopySpellForEffect` and `CopyLastKnownSpellForEffect` (Twincast, Reverberate, storm, Casualty,
  every "copy target spell"), **before** the CR 707.10c "choose new targets" prompt, so nobody is asked to retarget a copy that
  will not exist. CR 101.2's "can't" wins: the copy effect resolves and does nothing, as a counterspell aimed at an uncounterable
  spell does.
- `createSpellCopyLocked`, the verb that builds the copy, so a path that never passes the first door (a resumed prompt) cannot make
  one; and `CopySpellKeepingTargetsForEffect` (Chef's Kiss), which reads the new top of the stack and would otherwise hand back
  the ORIGINAL spell, returns `ErrCardNotFound` ("the copy effect did nothing").

It is a catalog fact rather than a stamp on the stack item because the spell is the object that prints it and the verbs above
already hold the card; there is nothing to carry through a restore (the field is derived from the catalog each time).

**Card.** See Double, `full` (its other two parts are the conditional mode count, `OrUpToIf`, and the existing `CopySpell` and
`CreateTokenCopy`).

**Tests.** `cards/effects/roonb_cards3_test.go`: a Twincast aimed at See Double makes no copy and opens no prompt; the
keep-the-targets door refuses it; a Lightning Bolt through the same door IS copied (the control, so the refusals are the rider
talking).

Back-out: drop the guard in `copySpellFromLocked` and `TestRoonbSeeDoubleCantBeCopied` fails; drop it in
`CopySpellKeepingTargetsForEffect` and `TestRoonbSeeDoubleRefusesTheKeepTargetsCopyDoor` fails.

## Amendment (2026-10-24, [#4270](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4270)): the resolving slot survives a restore

The "Snapshot classification" paragraph of the #920 section says `resolving`
is `dropped`. It is carried now (ADR 0041's amendment of 2026-10-24): a keyed
prompt holds no resume frame, so a table waiting on Wandering Archaic's "copy
that spell?" is a restore point, and the copy reads the spell that already
resolved through this slot. `CopySpell` also logs, rather than silently
swallows, the case where the spell it was told to copy is nowhere (not on the
stack, not resolving, no last-known record): CR 608.2b makes that the right
outcome for a spell countered under an effect that targets it, and the log is
how a loss of the engine's own record shows up.

## Amendment (2026-10-24, [#4276](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4276)): a copy named from a prompt the table can walk past

`pay_unless` is the one prompt kind that does not stop the table
(`choice_gate.go`, ADR 0018 §6). Wandering Archaic's "they may pay {2}. If they
don't, you may copy that spell" therefore reproduced a loss with no restore
involved: the caster left the {2} question open, the Bolt resolved, the table
walked into the next step (which clears `Game.resolving`, one event batch of
life), and a decline followed by "yes" copied nothing. The spell was carried by
ID, but nothing held its card.

The copy now reads last-known information, which is what CR 608.2h says for an
effect that names an object that has left the zone it was expected in, and
Archaic's copy does not target (CR 608.2b does not apply). The trigger calls
`Game.HoldSpellForEffect(spellID)` as it resolves, which files the spell, still
on the stack, in `lastKnownStack` (the record #1255 keeps for a spell that
leaves without resolving); the answer's `CopySpell` sets `FromLastKnown`. The
record is carried by the snapshot already (`GameSnapshot.LastKnownStack`), so
there is no schema change, and a restore with the question open copies as well.
The turn boundary still clears the record, except for a spell an open prompt
names in its `OptionCarry`, so a question left open across a turn keeps its
spell. Only a pay-unless can be answered after the table moves on; every other
keyed prompt blocks, so no other caller that names the resolving spell has this
exposure. Mystic Remora, Rhystic Study, Esper Sentinel and Smothering Tithe read
nothing off the spell.

## Amendment (2026-11-02, [#4797](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4797)): enter as a copy of a card in a graveyard, and "when you do"

Sprint S76 (the Marvel's Spider-Man push, #4460). Body Double: "You may have
this creature enter as a copy of any creature card in a graveyard." Superior
Spider-Man adds an except clause and "When you do, exile that card." CR 707.2:
"When copying an object, the copy acquires the copiable values of the original
object's characteristics". A card in a graveyard is an object, and its copiable
values are its printed ones.

**Decision 1: the candidate list decides the zone.** `ResolveCopyTarget` found
the pick only on the battlefield (`battlefieldCardLocked`), so a graveyard card
a card's `Candidates` offered was silently declined. It now reads the pick
through `copySourceCardLocked`: the battlefield first, then a graveyard. There
is no flag: what a card may copy is what its `Candidates` returns (Clone's
creatures on the battlefield, `effects.anyCreatureCardInAGraveyard`'s creature
cards in every graveyard), re-evaluated when the answer arrives, so a card that
left the graveyard in response is declined like any stale pick. The entry path
reads the source's card-carried ability slices off the battlefield only, as
before; a graveyard card has none (only a token does).

**Decision 2: the except clause can name what it copies.** The copied object's
ID (`ReplacementEvent.copySourceID`) is now set before `Except` runs, and read
through `ReplacementEvent.CopySourceForEffect`. Superior Spider-Man's except
clause uses it to declare "When you do, exile that card" with
`QueueReflexiveTriggerAfterReplacedMoveForEffect` (ADR 0178's 2026-10-29
amendment, #4517): a CR 603.12 reflexive trigger the replacement creates,
created once the permanent has landed on the battlefield and not at all if the
entry is cancelled. An exit created its declared triggers in `runMoveTailLocked`;
an entry's finisher, `executeEntryToBattlefieldLocked`, did not, so it now calls
`queueReflexiveTriggersAfterMoveLocked` after the landing (a no-op for every
entry that declared none). Its body exiles the card only if it is still that object in
a graveyard (CR 400.7). The copy itself is settled before the trigger exists,
so exiling the card changes nothing about it. Nothing new is persisted: the
instruction already rides the paused event's frame.

The wire is unchanged: the copy_target prompt already inlines its candidates as
`options` through `LookupCardForEffect`, which finds a graveyard card, and the
client's sheet shows them (the board highlight covers only the ones on the
battlefield).

Tests: `cards/effects/graveyard_copy_cards_test.go` (Body Double offers creature
cards in every graveyard and nothing else, and copies one that stays put; Voq's
types and menace; Superior Spider-Man's name, 4/4 and types, the card exiled
only when the trigger resolves; declined, he is himself and exiles nothing) and
`game/copy_graveyard_source_test.go`.

Proof cards: Superior Spider-Man, Body Double, Voq, Torchbearer (Full).
Activated Sleeper ("put there from the battlefield this turn") and Invasion of
Amonkhet // Lazotep Convert need only their candidate filter and except clause.

## Amendment (2026-11-20, [#4994](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4994)): the token a copy of a permanent spell becomes is not created

Sprint S82. Owner decision, 2026-11-19: CR 111.13 and
[ADR 0061](0061-token-creation-and-discard-are-replaceable-events.md) win over
Decision 9. CR 111.13: "A copy of a permanent spell becomes a token as it
resolves. The token has the characteristics of the spell that became that
token. The token is not 'created' for the purposes of any replacement effects
or triggered abilities that refer to creating a token." CR 608.3f says the same
for "any rules or effects that refer to creating a token". Decision 9 sent the
token through the creation path, so Doubling Season doubled it, and ADR 0061
said it "must not reach `RepEventCreateTokens`". The two disagreed.

**Decision 9, amended: no creation window, and no creation event.**
`resolvePermanentSpellCopyLocked` (`game/spell_copy.go`) no longer calls
`CreateTokensKeyedForEffect`. `putSpellCopyTokenLocked` mints the one token from
the template and enters it through the staged token entry a created token takes
(`enterStagedTokensLocked`), with no `RepEventCreateTokens` window. So Doubling
Season, Parallel Lives, Academy Manufactor and every other "if you would create"
replacement never see it, and nobody is asked to order them.

Its arrival is announced as an `EventZoneMove` from no zone onto the
battlefield, with `Event.BecameToken` set, not as an `EventTokenCreated`. Every
"whenever you create a token" trigger (Mirkwood Bats) and the turn's
tokens-created tally (`PlayerTurnTally.TokensCreated`) watch
`EventTokenCreated`, so none of them counts it. Every reader that means
"entered" already reads a move onto the battlefield: the layer listener, Deep
Gnome Terramancer, and the trigger doublers. A spawned permanent's arrival is
the precedent for a move from no zone (#4763). The game log skips a spawn's
move, because `EventSpawned` already announced it. It tells this one as a
`token` line, because nothing else announces it. The token still gets its RNG
source ordinal, which `EmitEvent` used to stamp from `EventTokenCreated`.

**Unchanged: the entry.** The token takes the ordinary CR 614 entry window, so
enters-tapped and enters-with-counters effects still apply (Doubling Season
still doubles the counters an X creature's copy enters with). `EventETB` and
`fireETBHookLocked` still reach it, so its own enters abilities trigger. The
copy's alternative-cost riders, control records, Aura attach and sneak attack
still ride the same keyed tails (`engine/spell-copy-token`,
`engine/spell-copy-token-control`, `engine/spell-copy-token-alt-cost`).

**On disk.** A CR 616 prompt in the token's entry is a restore point: the run
of the entry (`tokenEntryRun`) carries `notCreated`, so a restored entry still
announces the arrival as a move. `notCreated` and `Event.became_token` are
additive in schema v9 (`snapshot_shape/v9.txt`). An older binary that drops
`notCreated` restores the entry correctly and announces the token as created,
which is what it did before this change. A file from before it has no paused
copy-token entry with the flag, and its paused creation window
(`ReplacementResumeCreateTokens`) still resumes as a creation, as it was written.

**Tests.** The restore tests that took their CR 616 pause from a Doubling
Season beside a Parallel Lives now take it from two entry replacements on the
token (`tokenEntryOrderProbeOracles` in
`cards/effects/closure_doors_token_restore_test.go`), with the frame
`ReplacementResumeMoveTail`. They are
`TestACopiedPermanentSpellIsARestorePointAtTheTokenOrderPrompt`,
`TestCensusS12AStolenPermanentSpellCopysTokenIsARestorePoint` and
`TestADashedSpellCopyKeepsItsRidersAcrossTheOrderPromptAndRestore`, and they
now expect one token, not four. In `double_major_test.go`,
`TestDoubleMajorsTokenIsNotDoubledByDoublingSeason` replaces the doubling case.
`TestDoubleMajorsTokenDoesNotTriggerAWheneverYouCreateAToken` pins Mirkwood
Bats and the tally, and the X-creature case expects one token with doubled
counters. In the engine, `game/spell_copy_not_created_test.go` pins the window,
the events, the tally and a strict restore in the middle of the entry.

## Amendment (2026-12-28, #9424, #9425): "becomes a copy" of a permanent that left, of one face, and on a double-faced card

**A permanent that has left.** `effects.BecomeCopy.OfObject` names the copied
permanent as an object. Its copiable values are read live, or as it last existed
(`PermanentInfo.Copiable`, CR 608.2h), so "this creature" that was itself a copy
gives what it was copying, and a token that has ceased to exist still has values.
`Of` alone still means a card where it is now, which is what "that card" says.

**One face.** `BecomeCopyForEffect` and the "enters as a copy of the chosen
creature" record cut the values they are given to the face that is up (CR 707.8).
The callers that pass last-known values or a card's own values have both faces in
hand, because a token copy needs them (CR 707.8a), and the copy used to transform.

**A double-faced card under a copy.** CR 712.9 asks what the permanent is
*represented by*, and its example transforms a Kruin Outlaw that is a copy of Elite
Vanguard. `game.OwnFaces` (`own_face.go`) reads the card's own layout, faces and
face up out of the values stashed under the copy. `CanTransform`, "can't be turned
face down" (CR 712.16), "double-faced", "transformed permanent" (CR 701.27g) and the
day/night rules ask it. Turning over changes the stash and leaves the shown values
alone, so the copy ends on the new face and an entry copy between the two stays.
`SingleFacedCopiableValuesOf` still asks about the values on show, so a Clone of a
werewolf can't transform. No new field: the stashes are already in the snapshot.

`EventTransform.Amount` is the face of the text the permanent shows. A copy of
Huntmaster of the Fells that transforms has transformed into Huntmaster of the Fells
(CR 701.27e).

Not covered: a token copy of a double-faced permanent that is itself a copy of
something else has one face, where CR 707.8a gives it two alike.

## Amendment (2026-12-28, #9429, #9430): an ability that was countered is copied from last-known information, and what a copy on the stack keeps

**Decision 17 for abilities.** "Copy that ability" (Rings of Brighthearth,
Illusionist's Bracers, Agrus Kos) names the ability without targeting it, so one
countered in response is copied as it last existed on the stack (CR 608.2h). The
Rings' 2020-11-10 ruling says the copy resolves "even if that ability is
countered". `CopyLastKnownAbilityForEffect` and
`CopyLastKnownAbilityRetargetedEachForEffect` are the second entry points, and the
card chooses with `CopyAbility.FromLastKnown`. `CopyAbilityForEffect` stays strict,
for a card that targets the ability (Lithoform Engine, Strionic Resonator) and for
Ulalek, which gathers what is on the stack.

The record is `Game.lastKnownAbilities` (`roll_cause.go`), which Clone and the
snapshot already carried. `counterAbilityLocked` now writes every ability to it,
not only an Attraction's visit. An ability with no catalog row is still not
recorded, because it can't be rebuilt from data. One that leaves because its
controller left the game is not recorded either, as a spell isn't.

**What a copy keeps (CR 707.10).** A spell copy also keeps the object an additional
cost chose or revealed and the creature type it named; an ability copy keeps the
cards its cost processed and the dice it rolled; and a division moves with its
target slots when the copies' targets are set for the player (CR 115.7f).

**The token of a copied permanent spell keeps its alternative cost** and the objects
that paid it (`CastProvenance.AltCost`, `AltCostObjects`), so "if its spectacle cost
was paid" is true of the token. The token was still not cast: "if they were cast
using web-slinging" and "was cast for its warp cost" also ask
`CastProvenance.WasCast`, and escape is not carried, because "escaped" means cast
from a graveyard (CR 702.138b).

## Amendment (2026-12-28, #9427): an "as this enters" ability that sets power and toughness is layer 1

CR 613.2a puts these abilities in layer 1a, and CR 208.2b and 707.2 make what they
determine copiable, the other characteristics included. The engine had the chosen
form of Primal Clay as gated layer 7b and 6 statics, and Molten Sentry's and
Dracoplasm's as layer 7b records, so a permanent that became a copy of one was a
0/0.

Decision 1 applies to them: `BecomeEntryFormForEffect` (`game/entry_form.go`) writes
the form onto the permanent's flat printed fields, with its own values in
`PrintedSelf`. A chosen form is catalog data (`effects.Spec.EntryForms`, by the
prompt's word); a coin, a roll and a sacrifice hand their numbers over. On a copy
with an end (Cursed Mirror, Vesuvan Shapeshifter) the form is a later copy record
with the same end. A Clone that enters as a copy of one has the copied form and then
makes its own choice (CR 707.5, 707.6), as the cards' rulings say.

An anchor word that sets no power and toughness stays as ADR 0071 has it: a
designation, not copiable. So does a word on a permanent saved before this change:
the cards keep their gated rows for it, and no snapshot shape changes.
