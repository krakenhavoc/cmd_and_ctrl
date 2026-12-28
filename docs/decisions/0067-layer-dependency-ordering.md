# ADR 0067 — Layer dependency ordering (CR 613.8) and effects that outlive their source (CR 613.6)

**Status:** Accepted · 2026-09-18 · S38 ("Layers: dependency ordering, ability grants, ability removal") · tracked on [#668](https://github.com/krakenhavoc/cmd_and_ctrl/issues/668), [#669](https://github.com/krakenhavoc/cmd_and_ctrl/issues/669) and [#670](https://github.com/krakenhavoc/cmd_and_ctrl/issues/670).
**Amended:** 2026-10-15 — Decision 2's removal bucket, for an effect that started in an earlier layer, and the timestamp of an effect that begins at a counter threshold ([#3862](https://github.com/krakenhavoc/cmd_and_ctrl/issues/3862)); see the amendment at the end.
2026-10-23 — layer 6 is ordered for a static that declares it reads an ability, Sephara, Sky's Blade's "other creatures you control with flying have indestructible" ([#2663](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2663)); see the amendment at the end.
2026-10-23 — a catalogued creature's printed keywords are the baseline and no longer a layer-6 row, so an older "loses flying" removes them ([#4236](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4236)); see the last amendment.
2026-12-01 — a static row may reuse the set an earlier-layer row of the same effect began with (`StaticAbility.SameSetAs`, CR 613.6), and a static's effect may outlive its source until end of turn with a live set (`StaticAbility.OutlivesSourceUntilEndOfTurn`, CR 611.3a), Titania's Song ([#5640](https://github.com/krakenhavoc/cmd_and_ctrl/issues/5640), umbrella [#5458](https://github.com/krakenhavoc/cmd_and_ctrl/issues/5458)); see the amendment at the end.
2026-12-28 — layer 4 counts the EXISTENCE of an effect as a dependency: a removal applies before an effect whose source it silences, Blood Moon before an older Urborg; see the last amendment.
**Numbering:** checked on 2026-09-18 against every remote branch after
`git fetch origin` (the AGENTS.md §4 loop over `git branch -r` +
`git ls-tree`). `0061`-`0064`, `0066` and `0069` exist; `0065`, `0067`
and `0068` do not. 0067 is taken here because 0065 and 0066 were
claimed by sprint-mates on the same day.
**Supersedes:** [ADR 0043](0043-copy-effects.md) §5's deferral of
dependency detection, and with it [ADR 0012](0012-layer-system.md)'s.
**Amends:** [ADR 0046](0046-layer-6-authoritative.md) §4 (the
ability-removal fixed point is gone, and the gather no longer silences
anything) and §5.
**Builds on:** [ADR 0039](0039-layer-4-authoritative.md) (layer 4 is
authoritative), [ADR 0046](0046-layer-6-authoritative.md) (layer 6 is),
[ADR 0036](0036-attachments.md) and
[ADR 0063](0063-durations-and-control.md).

## Context

CR 613 applies continuous effects in seven layers, and within a layer
CR 613.7 orders them by timestamp. `server/internal/game/layers.go`
has done exactly that since S16, and two things it did around that
were wrong.

**CR 613.8 was not implemented at all.** ADR 0012 and ADR 0043 §5
deferred dependency detection on the explicit grounds that "the
catalog contains no pair that can produce one". That premise died on
2026-09-13/14, when Maskwood Nexus (#404), Arixmethes, Slumbering Isle
(#480) and Song of the Dryads (#563) merged within a day of each
other. Five layer-4 pairs came out differently depending on which card
entered first:

| pair | timestamp-only result | rules result |
|---|---|---|
| Urborg, Tomb of Yawgmoth (older) + Song of the Dryads on a Sol Ring | `[Forest]`, {G} only | a Forest Swamp, {G} and {B} |
| Urborg (older) + a slumbering Arixmethes | no land subtypes, {G}{U} only | a Swamp too |
| Maskwood Nexus (older) + a Vehicle crewed later | not every creature type: no lord pump, no haste | every creature type |
| Maskwood Nexus (older) + The Warring Triad under eight graveyard cards | not a creature, yet still every creature type | not every creature type |
| Maskwood Nexus (older) + a slumbering Arixmethes | a land that is every creature type | not every creature type |

All five are the same shape: a type-ADD whose "applies to" reads a
card type or subtype, sharing layer 4 with a type-SET that writes one.
Crew is the ordinary case rather than the exotic one — the crew
effect is stamped when the ability resolves, so a Vehicle crewed with
a Nexus already out was wrong for all six catalogued Vehicles.

**CR 613.6 was implemented backwards.** ADR 0046 §4's recompute
iterated to a fixed point and, on the second pass, held a silenced
permanent out of the GATHER — so a source that lost its abilities in
layer 6 contributed nothing to layers 1-5 or 7 either. CR 613.6 says
the opposite: an effect that has started to apply "will continue to be
applied to the same set of objects in each other applicable layer …
even if the ability generating the effect is removed during this
process". Magus of the Moon's ruling (2021-03-19) is the sentence in
one card: "If Magus of the Moon loses its abilities, it continues to
turn nonbasic lands into Mountains."

**Song of the Dryads removed more than CR 305.7 removes.** Its loss
was modelled as a full layer-6 `LoseAllAbilities`, so a Sol Ring that
Boros Charm had made indestructible lost indestructible when the Song
landed on it, and a wrath destroyed a Forest the rules leave alive.

**"Is every creature type" was stored in the wrong place.** It rode
the `changeling` keyword in `Characteristic.Abilities`, so a layer-6
ability removal deleted a layer-4 type fact (against Maskwood Nexus'
2021-02-05 ruling) and a layer-4 subtype set failed to overwrite it
(against the same card's other ruling).

Everything below is one pass over `layers.go`, because the four are
one mechanism seen from four sides.

## Decision 1 — CR 613.8 detection is a trial application, judged on the instruction

`server/internal/game/layer_dependency.go` owns the whole of it.

**Detection.** Effect A depends on effect B, in the same bucket, when
applying B changes either

1. **what A applies to** — `A.AppliesTo(T)` differs between the world
   before B and the world after it; or
2. **what A does to the things it applies to** — A's `Apply`, run
   against **the same starting characteristic** in both worlds,
   produces a different result.

The fixed base in (2) is the load-bearing part and the reason this is
not an output diff. Urborg on a Command Tower that a Song has already
turned into a Forest produces a different characteristic than it would
have on the untouched Tower — and Urborg does not depend on the Song
there, because the Tower was a land either way and "append Swamp" is
the same instruction. CR 613.8a asks what the effect DOES, not what it
was done to; running A against an identical base in both worlds is how
the engine asks that question. `TestUrborgAndSongOnAnExistingLandStayIndependent`
is the assertion, and it is the test an output-diff detector fails.

**Ordering.** CR 613.8b and 613.8c, literally: take the first effect
in the timestamp-ordered list that depends on nothing else still
waiting, apply it, and recompute the relation. When every remaining
effect depends on another — a loop — CR 613.8c says to abandon
dependency for that bucket, and index 0 (the earliest timestamp) is
that. `TestDependencyLoopFallsBackToTimestampOrder` pins the
termination.

**Why not a declaration on the card.** ADR 0043 §5 priced the
alternative: a required "what I read / what I write" field on every
`StaticAbility` — ~1700 catalog entries — whose wrong answers are
invisible until two specific cards meet. A trial application asks the
rules' own question of the effects themselves and needs nothing from a
card file. The one thing a card file still declares is Decision 2's
`ContinuesAfterRemoval`, which is a different question.

**Scope: layer 4, and the reason is measured.** The machinery is
layer-agnostic; `dependencyOrderedLayers` is the one-line list of
buckets that pay for it. Layer 4 is in it because it is the only
bucket the catalog can build a dependency in — no catalogued layer-6
effect reads a keyword, and no 7c effect reads effective P/T.

On the committed 80-permanent benchmark board
(`cards/effects/bench_test.go`), turning it on for every layer costs
**more than ten times**: widening `dependencyOrderedLayers` to every
bucket takes `BenchmarkLayerRecompute_80perms` to ~570-745 µs, and
from 334 to 6794 allocations, because that board
carries ten Glorious Anthems in layer 7c and every one of the 90
ordered pairs is trial-applied on every recompute to discover what
the rules already guarantee — an anthem cannot change what another
anthem applies to. Adding a bucket to the list needs a catalogued pair
that wants it and a benchmark that says what it costs.

**Cost, layer 4.** O(N²) trials for a bucket of N effects, and each
trial is bounded by the number of objects the candidate DEPENDENCY
applies to — not by the size of the battlefield — because an effect
can only change what another sees on the objects it applies to. The
relation is computed once per bucket; if it is empty, the bucket falls
straight through to timestamp order and no further trials run.

Measured on the same 80-permanent board plus Urborg, Maskwood Nexus
and two attached Songs of the Dryads
(`BenchmarkLayerRecomputeLayer4Dependencies_80perms`, `-count=8
-benchtime=3000x`):

| board | before (develop `046ee617`) | after |
|---|---|---|
| `LayerRecomputeLayer4Dependencies_80perms` | 120.7-124.4 µs, 54 656 B, 758 allocs | 106.5-112.9 µs, 89 464 B, 666 allocs |
| `LayerRecompute_80perms` (no layer-4 effect) | 42.5-45.9 µs, 23 904 B, 333 allocs | 48.3-50.3 µs, 23 928 B, 334 allocs |

Two numbers, in opposite directions, and both are the decision.

On a board that HAS a layer-4 dependency the recompute got about **12%
faster**, because Decision 2 deleted the ability-removal fixed point
and the second full pass it used to run costs more than the trials do.
Bytes per op go up: a trial clones a characteristic per probe.

On a board that has none it got about **13% slower** — roughly 6 µs on
eighty permanents, which is the deliberately saturated case and about
ten times a normal Commander board. `applyOneEffectLocked` takes a
fast path when no effect in play can remove an ability (`st.track`
false), so the inner loop over (effect, object) is exactly the S16
one; the residue is the restructured pass itself and the one extra
allocation for `layerPassState`. Profiling attributes it inside
`printedCharacteristic` / `ParseTypeLine`, which this change does not
touch, so some of it is code layout rather than work. It was measured
against unchanged control benchmarks in the same binaries
(`HarvestTapEvent`, `HarvestETBEvent`, `CounterWithReplacementGather`,
all flat), so it is not global noise either.

That trade is accepted rather than hidden: the recompute runs on a
`layerVersion` bump, 50 µs on the worst board the repo benchmarks is
not a budget anybody is spending, and the alternative is four rules
bugs. If it ever matters, the residue is in the pass structure and not
in CR 613.8 — the dependency machinery does not run at all on that
board.

**Declared narrowings**, both stated rather than hidden:

- The probe objects are the ones the candidate dependency applies to.
  An effect whose `Apply` reads a board-wide count rather than its
  target ("+1/+1 for each artifact you control") can be changed by an
  effect that never touches the same object, and would be seen only if
  the two also share an object. No catalogued layer-4 effect is in
  that class, and the ones that count a board are in layer 7c, which
  is not dependency-ordered.
- The relation is recomputed after each application only while the
  bucket still has an edge. A bucket whose relation starts empty is
  applied in timestamp order without re-asking. If X does not change
  what Y does, applying X leaves Y's behaviour alone by definition, so
  an empty relation stays empty; the narrowing is that this is assumed
  rather than re-verified.

## Decision 2 — CR 613.6: a removal applies in its layer and reaches forwards only

The old rule was "a silenced permanent contributes nothing to any
layer". The new rule, in one sentence: **an ability removal is applied
in the layer it happens in, it cannot reach back into the layers that
have already run, and an effect that has already started applying
carries on into the later ones.**

Concretely, for an effect from a source the pass has silenced:

| bucket | what happens | why |
|---|---|---|
| before the removal's bucket | applies normally | the removal has not happened yet |
| the removal's own bucket | timestamp order decides, via `Card.HasLostAllAbilities` | two Song of the Dryads enchanting each other settle on "the earlier one wins" |
| after it | stops, **unless** the effect declares `ContinuesAfterRemoval` and the same source had already applied to that same object | CR 613.6 |

`ContinuesAfterRemoval` is an opt-in `bool` on `StaticAbility`. The
engine models one printed sentence as one static per layer, so it
cannot see on its own that "is a 0/1 Insect with indestructible and
loses all other abilities" is one continuous effect spanning layers 4,
6 and 7b. The flag says so, and it is set by the four attachment
helpers that build those sentences (`SetAttachedColors`,
`LoseAllAbilities`, `SetAttachedBasePT`). The default — `false` — is
right for a standalone ability, which simply stops existing: an
animated Glorious Anthem under a Humility gives nothing, because its
only applicable layer is after the removal.

The pairing with "the same source had already applied to that same
object" is CR 613.6's "the same set of objects". It is tracked in
`layerPassState`, whose maps are nil on every board with no
ability-removing effect on it.

**The fixed point is gone.** ADR 0046 §4's two-to-four passes existed
only so the gather could learn what to exclude; nothing excludes
anything at gather time any more, and a removal that reaches forwards
only is fully resolved by one walk of `layerOrder`. `maxLayerPasses`,
`sameCardSet` and `silencedSetLocked` are deleted.

**The enabling rule, CR 704.5p.** ADR 0046 §4 justified the old
gather-time silence with "a Song of the Dryads on a Mind Control gives
the creature back: layer 2 runs long before layer 6 could have told it
to". The outcome is right and the reason was not. The Song'd Control
Magic stops being an Aura, so it becomes **unattached** as a
state-based action (CR 704.5p; Song's 2014-11-07 ruling), and
"enchanted creature" then names nothing. That rule was not implemented
([#675](https://github.com/krakenhavoc/cmd_and_ctrl/issues/675)), and
without it a CR 613.6-correct layer 2 would have kept the creature
stolen — so `attachmentLegalLocked` learns it here: an attached
nonbattle, noncreature permanent that is neither an Aura, an Equipment
nor a Fortification is illegally attached, and `attachmentSBALocked`'s
existing non-Aura branch unattaches it and leaves it on the
battlefield. The two repros #675 names are pinned.

## Decision 3 — CR 305.7 is a layer-4 effect, and it removes the land's own text

"An effect that sets a land's subtype to one or more of the basic land
types" is one continuous effect with three clauses, all in layer 4:
the land's old land types go and the named ones replace them; it loses
the abilities generated from its rules text; and it gains the basic
land type's intrinsic mana ability.

`effects.SetsBasicLandType(applies, types, subtypes)` is that effect,
declaring `Layer4Type` **and** `RemovesAbilities`. Layer 4 is the
whole decision: a removal in layer 4 cannot touch a grant that lands
in layer 6, so an ability another effect gave the permanent survives
whenever it was given — which is CR 305.7's last sentence and Song of
the Dryads' 2014-11-07 ruling word for word. The intrinsic mana
ability is not declared at all: `ManaAbilitiesForCard` derives it from
the EFFECTIVE subtypes (CR 305.6), so it arrives with the type and
survives the same effect's removal, which is what the rule says.

`RemovesAbilities` is therefore no longer a layer-6-only declaration.
`LoseAllAbilities` stays exactly what it was — CR 613.1f's "loses all
abilities", in layer 6, for Darksteel Mutation and Kenrith's
Transformation, which print those words.

Song of the Dryads and Magus of the Moon are both
`SetsBasicLandType`; so is any future Blood Moon, Yavimaya or
Prismatic Omen.

## Decision 4 — "Every creature type" is a layer-4 fact, not a keyword

`Characteristic.AllCreatureTypes bool`, next to `Subtypes`.

The keyword was only ever storage — ~345 entries in `Subtypes` would
make the wire type line unreadable and every subtype loop quadratic —
but storing a layer-4 type in the layer-6 ability list leaked into the
rules answer in both directions. A removal emptied `Abilities` and
took the types with it; a later type SET left the keyword behind and
the Elk stayed a Goblin.

One storage, and both rulings fall out of where it lives:

- **Printed changeling** seeds the flag in `printedCharacteristic`,
  which is the layer-0 baseline the pass starts from. CR 702.73a is a
  characteristic-defining ability and CR 613.2 applies CDAs before
  every other effect in their layer, so the baseline IS "first in
  layer 4". One projection, one place, and the keyword stays in
  `Abilities` as the printed source of the flag.
- **A grant** (`AllCreatureTypesGrant`, `GrantAllCreatureTypesUntilEOT`)
  sets the same flag in layer 4.
- **A layer-4 subtype SET clears it**, through
  `Characteristic.SetSubtypes`, which is now the only way an effect
  replaces the subtype list. An ADD (`append`) deliberately does not
  go through it, because adding a type takes nothing away.
- `HasAllCreatureTypes` reads the flag on the battlefield and falls
  back to the printed keyword elsewhere, which is CR 113.6 for the
  grant and CR 702.73a's every-zone reach for the printed one.

**The wire.** The client's `changeling` badge is now a PROJECTION,
not storage: `viewOfAbilityBadges` appends the token when the
permanent is every creature type and does not already carry it, so a
Maskwood-granted creature still shows the badge and the engine still
stores the property once.

## Decision 5 — Nothing new is snapshotted

`Characteristic` is the layer engine's per-pass cache.
`snapshot_drift_test.go` classifies `Card.effective` as `rebuilt`
("restore forces a recompute"), and every field this ADR adds lives
there: `AllCreatureTypes` on the characteristic, and the removal
stamps and CR 613.6 bookkeeping in `layerPassState`, which does not
outlive a single pass. Undo, clone, snapshot and restore all get the
right answer by recomputing, and no schema version moves.
`TestCloneRecomputesTheSameLayerAnswer` says so.

## Consequences

- **Cards released from the AGENTS.md §7 (now docs/adding-cards.md) hold list.** Magus of the
  Moon ships in this change and is the CR 613.6 and CR 305.7 proof.
  Arcane Adaptation, Leyline of Transformation, Encroaching Mycosynth,
  Yavimaya, Cradle of Growth and Prismatic Omen are unblocked: each is
  a layer-4 type-add that reads a type other layer-4 effects write,
  which is now the resolved case rather than the broken one.
- **Caveats cleared** on Urborg, Tomb of Yawgmoth, Song of the Dryads,
  Arixmethes, Slumbering Isle, Maskwood Nexus and The Warring Triad.
  Urborg, Song of the Dryads and Arixmethes are `CompletenessFull`.
- The recompute is one pass again, which it has not been since S24.
- A new card whose static spans layers has one thing to get right that
  it did not before: `ContinuesAfterRemoval` on the later-layer
  halves. It only matters when the source is silenced, and the four
  attachment helpers already set it.

## Alternatives considered

- **A declared read/write set on every `StaticAbility`** — ADR 0043
  §5's design. Rejected on the cost it named: a required field on
  ~1700 entries, wrong invisibly.
- **A topological sort computed once per bucket.** Cheaper, and not
  what CR 613.8c says: the rule re-examines after each application,
  and the loop escape is defined in terms of that iteration.
- **Diffing the effect's output.** Simpler to write and wrong on the
  first negative case in the catalog (Urborg + Song on a Command
  Tower), which is why the trial holds the base fixed.
- **Keeping the ability-removal fixed point and limiting the gather
  exclusion to layers 6 and 7.** Two rules for one question, and it
  would still have broken CR 613.6's continuation. One rule, applied
  per layer, is the decision.
- **A sentinel subtype for "every creature type"** instead of a
  `bool`. It would make "a set clears it" free, and it would put a
  string nothing prints into the wire type line and into every
  subtype loop in the engine. The flag plus one funnel
  (`SetSubtypes`) buys the same property with no leak.

## Amendment (2026-10-15, #3862): an effect that started earlier carries on in the removal's own layer, and dates from when it began

Idol of False Gods reads "As long as this artifact has eight or more +1/+1 counters on it, it's a 0/0
creature in addition to its other types and it has annihilator 2." That is one continuous effect in
layers 4, 6 and 7b. Its 2024-06-07 ruling says: "If Idol of False Gods loses its abilities before
gaining its eighth +1/+1 counter, it will have annihilator 2; otherwise, it won't." The card shipped
with a caveat because Decision 2's table gets both halves of that wrong when the removal is older.

**1. The removal's own bucket.** Decision 2's middle row said that, in the removal's bucket,
"timestamp order decides, via `Card.HasLostAllAbilities`", and an effect of a source silenced
earlier in that bucket was skipped. That is right for an effect whose FIRST layer is the removal's
own (two Song of the Dryads), and wrong for one that has already started in an earlier layer. CR
613.6 says such an effect "will continue to be applied to the same set of objects in each other
applicable layer", and the removal's own layer is one of them. So the row now reads:

| bucket | what happens | why |
|---|---|---|
| the removal's own bucket | an effect that started applying to that object in an EARLIER bucket and declares `ContinuesAfterRemoval` applies, in timestamp order; any other effect of the silenced source is skipped | CR 613.6, and the earlier rule for the Songs |

`layerPassState.started` records the first bucket in which each (source, object) pair applied, and
`stillApplies` asks "started in an earlier bucket" instead of "the bucket is after the removal's".
The rows before and after are unchanged.

**2. The layer-6 pre-sort.** ADR 0093 Decision 3 orders a removal before every effect whose source it
applies to, because the removal changes that effect's existence (CR 613.8a). A continuing effect is
the exception. Once it has started in an earlier layer, the removal can no longer change its
existence, so the two are independent and keep timestamp order.
`orderRemovalsBeforeTheirVictimsLocked` skips an effect that declares `ContinuesAfterRemoval` and
whose source has started in an earlier bucket. The result is that a removal older than the effect
applies first and the annihilator is appended after it. A removal newer than the effect applies
after it and takes the keyword away.

**3. When the effect began.** "Older than the effect" is the ruling's measure. A plain reading of CR
613.7a would date the Idol's effect from the Idol's own timestamp, and then no removal that arrived
after the Idol could ever be older than it. The ruling dates it from the eighth counter.
`StaticAbility.StartsAtCounters` (`game.CounterThreshold{Kind, AtLeast}`) declares that. When a
counter placement takes the count from below the threshold to at or above it,
`stampCounterThresholdsLocked` records the moment in `Card.CounterStampedAt`, under a key of its own
(`"+1/+1>=8"`). When the count falls below the threshold, the record is deleted. A ninth counter
changes nothing, because the effect did not begin again. The gather gives each such static the later
of the source's timestamp and that moment (`staticTimestamp`). This is history the board cannot
recompute, so it is data:

- It rides the snapshot in the existing `counterStampedAt` map. The change is additive within v9,
  and an older binary never asks for the new key.
- It is cleared with the counters and on every zone change (CR 400.7).
- A threshold with no record (an older file, or a card that entered with its counters) sorts at the
  source's own timestamp, which is the earliest moment the effect could have begun.

The counter kinds that carry a threshold are indexed at registration
(`IndexCounterThresholds`). A placement of any other kind pays one map read.

**Cards.** Idol of False Gods is now Full. All three of its statics declare `StartsAtCounters`, and
the layer 6 and 7b ones declare `ContinuesAfterRemoval`. The Idol's ability chip shows the whole
sentence once, on the layer-4 row.

Pinned by `TestIdolOfFalseGodsKeepsAnnihilatorUnderAnOlderRemoval`,
`TestIdolOfFalseGodsThatLostItsAbilitiesBeforeTheEighthCounterHasAnnihilator`,
`TestIdolOfFalseGodsANinthCounterDoesNotOutrunALaterRemoval` and the existing
`TestIdolOfFalseGodsStaysACreatureWhenItLosesItsAbilities` and
`TestIdolOfFalseGodsBasePTOutlivesAnOlderRemoval` (`internal/cards/effects`).

## Amendment (2026-10-23, #2663): layer 6 is ordered for a static that reads an ability

Sephara, Sky's Blade reads "Other creatures you control with flying have indestructible." Her effect
applies to the creatures that have flying, and flying is added and removed in layer 6, her own
layer. Applying a "gains flying" or a "loses flying" changes what her effect applies to, so by CR
613.8a her effect depends on it, and by CR 613.8b it waits until that effect has applied, whatever
the timestamps. In timestamp order alone, a creature that gained flying from a later effect got no
indestructible, which is weaker than printed. A creature that lost flying to a later Gravity Sphere
kept indestructible, which is stronger than printed, so she was not shipped (#2030). The engine
gave every catalogued permanent's printed keywords a layer-6 row at that permanent's timestamp
(until #4236, which made them the baseline: see the last amendment), so the weaker case was not
rare: it was every catalogued flier that entered after her. Kwende, Pride
of Femeref ("Creatures you control with first strike have double strike") is the same shape. Its
2018-04-27 ruling says so: "If a creature you control gains first strike after Kwende has entered
the battlefield, that creature also gains double strike."

Decision 1's rule for adding a bucket is "a catalogued pair, plus a benchmark". Here is the pair.
The benchmark says why layer 6 still does not join `dependencyOrderedLayers`. The layer-6 bucket
held a printed keyword row for every catalogued permanent with a keyword (until #4236), so it
was the largest bucket on most boards. Almost none of its effects can depend on another, because they read nothing
that layer 6 writes.

**1. A declaration turns the trial on.** `StaticAbility.ReadsAbilities` says that the static's
`AppliesTo` (or `Apply`) reads the abilities of the objects it looks at. It does not say which
effects the static depends on. Decision 1's trial application, on a fixed base, still finds them,
but it is run only for the rows that declare it. Decision 1's argument against a declaration was
about a "what I read / what I write" field required on every static. This field is one bool, set
by the effects helper that builds the clause (`effects.WithKeywordHave`). An undeclared static
keeps timestamp order. That is a stated narrowing, and `TestAnUndeclaredReaderKeepsTimestampOrder`
pins it. `effects.Register` refuses the field outside layer 6, without `AppliesTo`, beside a removal
or a borrow, and over spells or cards off the battlefield. `GrantedStaticProblem` keeps it out of a
granted bundle.

**2. The order, inside the layer-6 bucket.** `applyGrantingBucketLocked` asks
`nextAbilityEffectLocked` which effect goes next before each application, while a reader is still
waiting. It picks the first effect in bucket order that depends on nothing still to apply. An
effect that does not read an ability depends on nothing, so it ends the scan with no trial. A
reader is applied once no remaining effect's trial changes whether it applies to one of that
effect's objects, or what it does to one. The question is asked again after every application (CR
613.8c). That matters because a reader often waits on an effect near the end of the bucket. The
effect a reader waited on at the previous step is tried first, so each step usually costs one
trial. This runs after ADR 0093 Decision 3's pre-sort and inside the same loop that inserts
granted layer-6 statics, so both of those orders still hold. Borrows still apply last (ADR 0155
Decision 4).

**3. Loops.** When every remaining effect is a reader waiting on another, CR 613.8b's last sentence
applies: "If several dependent effects form a dependency loop, then this rule is ignored and the
effects in the dependency loop are applied in timestamp order." `firstInDependencyLoopLocked`
computes the relation among those readers. It picks the earliest one that depends on itself through
the relation, meaning it is in a loop. A reader that only waits on a loop is not in it, and it waits
until the loop has applied. This amendment does not change layer 4, which still falls back to index
0 as Decision 1 describes. The two give different answers only when an effect that waits on a loop
is older than the loop.

**4. "Can't have."** A "can't have flying" (ADR 0038's amendment of 2026-09-28) is recorded on
`Characteristic.CantHave` during the bucket, and the flying is stripped only when the bucket ends.
A reader asks `game.HasKeywordItCanHave`, so it depends on the lockout the same way it depends on
a "loses". A creature that can't have flying gets nothing from Sephara, even when a newer effect
grants it flying.

**5. Nothing new is snapshotted.** The order is computed again on every pass, from the board.
`TestSepharasGrantSurvivesARestore` restores a table where the grant depends on a later catalogued
flier and on an until-end-of-turn flying grant.

**Cost.** Measured with `-count=6 -benchtime=3000x` on a shared host under load (load average about
40 on 24 cores), so the times below are ranges from one run. The allocation counts are exact.

| board | develop `1b1fea5ef` | this change |
|---|---|---|
| `LayerRecompute_80perms` (no reader) | 70-103 µs, 53 440 B, 335 allocs | 93-136 µs, 53 440 B, 335 allocs |
| `LayerRecomputeLayer6Readers_80perms`, the trial switched off | — | 135-143 µs, 58 016 B, 368 allocs |
| `LayerRecomputeLayer6Readers_80perms` | — | 214-267 µs, 120 128 B, 850 allocs |

On a board with no reader, the only new work is one walk of the layer-6 bucket to count readers.
Bytes and allocations are unchanged. The difference in times is within the run-to-run spread on
that host: in one run the same binary measured 67-81 µs. The readers board is the
80-permanent board with Sephara and Kwende under it, older than everything else, so they wait on all
ten Serra Angels' printed keyword rows. A Gravity Sphere newer than everything takes all their
flying away. That is the most a reader can be made to wait. There, the trial costs about 480
allocations and roughly 80-120 µs a pass on that host. Before the hint in §2 and before the trial cloned only the
objects the reader applies to, it measured 1 166 allocations and 229 712 B.

**Cards.** Sephara, Sky's Blade (with her ADR 0135 §1 tap cost, `TapInsteadPaying`) and Kwende,
Pride of Femeref, both Full.

Pinned by `TestAReaderWaitsForAGrantOfWhatItReads`, `TestAReaderWaitsForARemovalOfWhatItReads`,
`TestAReaderWaitsForACantHaveOfWhatItReads`, `TestAReaderWaitsForAnotherReader`,
`TestALayerSixDependencyLoopFallsBackToTimestampOrder`, `TestAnEffectWaitingOnALoopAppliesAfterIt`
and `TestAnUndeclaredReaderKeepsTimestampOrder` (`internal/game`), and by the Sephara and Kwende
tests in `internal/cards/effects/keyword_reading_grant_test.go`.

## Amendment (2026-10-23, #4236): a printed keyword is the baseline, not a layer-6 row

The #2663 amendment above says the engine "gives every catalogued permanent's printed keywords a
layer-6 row at that permanent's timestamp". That was true until #4236, and it was wrong. A catalogued
creature's `Spec.PrintedKeywords` reached the layer pass as a self-only layer-6 static at the
creature's own timestamp (`effects.buildDef`). A "loses flying" that was older than the creature
(Gravity Sphere, Mystic Decree, `effects.LoseKeywords`) sorted before that row, and the row put the
keyword back. Zahid, Djinn of the Lamp entering after a Gravity Sphere kept flying. That is stronger
than printed for two Full cards. ADR 0093 Decision 3's pre-sort did not help, because it orders a
"loses all abilities" removal before the effects of the objects it silences, and `LoseKeywords`
silences nothing.

**The rule.** CR 613.1 starts a card from "the values of the characteristics printed on that card"
and only then applies the layers. A printed keyword is one of those values. It is not an effect, so
it has no timestamp (CR 613.7), and no removal can sort before it. The engine already worked this way
for a card that arrives with the importer's `Card.Keywords`, and for the catalog's list too: the layer
baseline (`printedInputs.characteristicFrom`) merges `CatalogPrintedKeywords(key)` into
`Characteristic.Abilities`, with the layer-3 changed words and the CR 707.9d devoid mark applied.
The row was a second copy of the same list, applied again in layer 6.

**The fix.** `buildDef` no longer makes the row. The baseline is the only source, so:

- Any removal takes a printed keyword away, whatever its timestamp: "loses flying", "loses all
  abilities" (Darksteel Mutation, Humility's shape), "can't have". A grant that sorts after the
  removal gives the keyword back, as it does for a non-catalogued creature.
- ADR 0093 Decision 3 is unchanged. A "loses all abilities" still empties `Abilities` and sets
  `AbilitiesRemoved`; it now empties the printed keywords the same way instead of silencing the row.
- ADR 0067 Decision 2 (a removal and the effects of its victims) is unchanged. A creature's own
  keywords were never a continuous effect it generated, so nothing in the pre-sort changes.
- The #2663 amendment stands for what it ordered: a reader waits for a grant or a removal of what it
  reads. Its premise that a printed keyword arrives as an effect later than the reader is gone. A
  catalogued flier that enters after Sephara is a creature with flying in the baseline, and the
  trial finds nothing for her effect to wait on.

`StaticAbility.PrintedKeywordRow` is deleted. The trigger-independence check no longer special-cases
it, since there is no row to skip (`defBearsRules` reads `PrintedKeywords` as inert already).
`StaticAbility.Keywords` stays: a station card's `ThresholdKeywords` is a real static that is a
keyword line.

**Snapshots.** Nothing persisted changes. `Characteristic` is rebuilt by the pass, and the `Static`
count that a restore point records per card (`AbilityCounts`, #522) still counts the printed-keyword
line as one, in `catalogAbilityCounts`. Without that, every v7-v9 corpus fixture holding a keyworded
creature restores flagged manual ("fewer catalog abilities than captured"). With it, a record written
before this change and one written after it are the same number, in both directions of a deploy and
a rollback. The frozen fixtures are untouched.

**Cost.** The same `-count=6 -benchtime=3000x` run of `internal/cards/effects`, before and after, on
a shared host (load average 14 to 20). The times are the instrumented test binary's, and are for
comparison with each other only. Bytes and allocations are exact.

| board | before | after |
|---|---|---|
| `LayerRecompute_80perms` | 1.56-1.63 ms, 53 760 B, 355 allocs | 1.23-1.56 ms, 48 200 B, 341 allocs |
| `LayerRecomputeLayer4Dependencies_80perms` | 3.66-4.33 ms, 187 808 B, 709 allocs | 3.41-4.81 ms, 181 320 B, 693 allocs |
| `LayerRecomputeLayer6Readers_80perms` | 3.26-4.76 ms, 120 824 B, 880 allocs | 2.16-2.41 ms, 99 600 B, 703 allocs |

Every catalogued permanent with a keyword had one layer-6 effect for it, so the layer-6 bucket is
smaller on every board. On the readers board each reader used to wait on the ten Serra Angels' rows as
well as on the Sphere; now only on the Sphere.

**Pinned by** `TestGravitySphereRemovesACataloguedCreaturesPrintedFlyingInEitherOrder`,
`TestOlderMysticDecreeLeavesTheOtherPrintedKeywordsOfACataloguedCreature`,
`TestDarksteelMutationRemovesACataloguedCreaturesPrintedFlying`,
`TestAnOlderSphereStillTakesPrintedFlyingAfterARestore`, `TestPrintedKeywordsMakeNoStatic` and
`TestCardDefIsBuiltOnceAndCarriesNoKeywordStatic` (`internal/cards/effects`), and
`TestThePrintedKeywordLineStillCountsAsOneStatic` and `TestPrintedKeywordsBearNoRules`
(`internal/game`); `TestSnapshotCorpusRestores` holds the old restore points.

## Amendment (2026-12-01, #5640): one effect's set across its layers, and an effect that outlives its static source

Titania's Song (Antiquities, S82 umbrella #5458) reads: "Each noncreature
artifact loses all abilities and becomes an artifact creature with power and
toughness each equal to its mana value. If this enchantment leaves the
battlefield, this effect continues until end of turn." It needed two things the
layer pass did not have.

**1. CR 613.6's "same set of objects".**

> 613.6. If an effect should be applied in different layers and/or sublayers,
> the parts of the effect each apply in their appropriate ones. If an effect
> starts to apply in one layer and/or sublayer, it will continue to be applied
> to the same set of objects in each other applicable layer and/or sublayer,
> even if the ability generating the effect is removed during this process.

A catalog static is one row per layer, each with its own `AppliesTo`. When the
first part changes what the set's test reads ("noncreature" stops being true
once layer 4 has made the artifact a creature), the later rows had to guess,
and March of the Machines guesses with the printed type line: an artifact that
an earlier effect (or a dependency, CR 613.8) had already made a creature is
then wrongly sized by the later row. `StaticAbility.SameSetAs` names, by
`Label`, the earlier-layer row of the same static whose set this row reuses.
`bindSameSetRows` (`game/static_outlives_source.go`) wires the two once per pass,
on a copy of the gathered slice and only when such a row is in play; the named
row records each object it actually applied to, and the later row applies to
exactly those, never asking an `AppliesTo` of its own. A row is keyed by its
source, its timestamp and its label, so a live static and a continued one of
the same instance ID are two effects. `effects.Register` refuses a `SameSetAs`
that names no row, a row in the same or a later bucket, a chain, or a row that
also declares `AppliesTo` (`CheckOutlivingAndSameSetRows`). An unbound row
applies to nothing. Existing cards (March of the Machines, Opalescence, Spark
Rupture) are unchanged; moving them onto `SameSetAs` is follow-up work, not this
amendment's.

**2. An effect that outlives its static source until end of turn.**

> 611.3a A continuous effect generated by a static ability isn't "locked in";
> it applies at any given moment to whatever its text indicates.
>
> 611.3b The effect applies at all times that the permanent generating it is on
> the battlefield or the object generating it is in the appropriate zone.

The card overrides 611.3b for the rest of the turn. Owner decision, 2026-11-30,
option (a): the continuing effect is the same effect, so it keeps applying to
every noncreature artifact as artifacts come and go, not only to those it
affected as the enchantment left. CR 611.2c's lock is for effects of resolving
spells and abilities, and this one never resolved.

A static row declares `StaticAbility.OutlivesSourceUntilEndOfTurn` (every row
of the one ability). `battlefieldExitLocked`, which every battlefield exit runs,
calls `continueOutlivingStaticsLocked` while the source is still on the
battlefield; if its catalog key has such rows and it has not lost all its
abilities (a source that has lost them no longer has the text that says the
effect continues; a face-down one has no key), it registers one `ScopedEffect`:
scope `continuedStatic`, one `continueStatic` mod whose `Text` is the catalog
key, the source's layer timestamp (CR 613.7: the effect keeps its place), and
`UntilEndOfTurnDuration()`, so the existing sweep ends it in the cleanup step
(CR 514.2). The scoped adapter expands the record into the catalog's flagged
rows, each with its own `AppliesTo` and `Apply`, against a stub source with the
departed object's identity and controller, not live (no removal can silence
it). The record is data, a key and a timestamp, so clone, undo and a restore
point carry it; no closure is reachable from `Game`, and
`closure_fields.txt` is unchanged. Both identities are new on-disk values on an
existing field, so the snapshot schema is additive (#522): an older binary
refuses the unknown scope and mod kind. Registration and restore refuse a
`continueStatic` mod with no key, with any other field, under any other scope,
or a `continuedStatic` record carrying another mod (`continueStaticModProblem`);
a restore naming a key this binary has no outliving row for is refused
(`unknownContinuedStatic`). `effects.Register` refuses an outliving row that
declares another zone, a spell clause, a zone grant, an off-battlefield clause,
a designation gate or a counter threshold, which a departed source cannot
answer.

Tests: `internal/game/static_outlives_source_test.go`
(`TestStaticOutlivesSourceKeepsApplyingLiveUntilEndOfTurn`,
`TestStaticOutlivesSourceDoesNotBeginFromASilencedSource`,
`TestSameSetAsReusesTheSetTheEffectBeganWith`,
`TestStaticOutlivesSourceRoundTripsThroughASnapshot`, the refusals) and
`internal/cards/effects/tests/t/titanias_song_test.go` (the card, Full).

## Amendment 2026-12-28 — layer 4 existence (Blood Moon and an older Urborg)

The trial in Decision 1 asks what an effect applies to and what it does. CR
613.8a also names an effect's existence, and in layer 4 the static form of CR
305.7 (`SetsBasicLandType`) takes the abilities of the lands it applies to. An
Urborg, Tomb of Yawgmoth older than a Blood Moon therefore still made every
basic land a Swamp. Urborg's 2021-03-19 ruling says it "won't turn lands into
Swamps, no matter in what order those effects started to apply."

`addExistenceEdgesLocked` adds that edge to the layer-4 relation: an effect
waits for a removal that applies to its source. The exceptions are layer 6's
(ADR 0093 Decision 3): an effect that started in an earlier layer and continues
(CR 613.6) does not wait, and a loop falls back to timestamp order (CR 613.8b).
A board where nothing removes abilities does no extra work.
