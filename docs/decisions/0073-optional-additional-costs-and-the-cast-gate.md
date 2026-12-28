# ADR 0073 — Optional additional costs and the announce-time cast gate

**Status:** Accepted
**Date:** 2026-09-18
**Sprint:** S42 — Casting from non-hand zones: granted permissions and alternative costs
**Issues:** [#664](https://github.com/krakenhavoc/cmd_and_ctrl/issues/664) (optional additional costs — kicker and buyback, including non-mana), [#760](https://github.com/krakenhavoc/cmd_and_ctrl/issues/760) (one announce-time cast gate). Tracker [#885](https://github.com/krakenhavoc/cmd_and_ctrl/issues/885).

**Numbering:** every remote branch was swept with the AGENTS.md §4 loop on
2026-09-18 — `git ls-remote --heads origin`, then `git ls-tree -r
--name-only <ref> docs/decisions/` over every fetched head. `0066`–`0072`
were taken (granted cast permissions, layer dependency ordering, the mana
spent on a spell, face-down objects, untap-step choices, designations,
protection); `0073` was the first free number, and the sweep was repeated
immediately before the push. `0005`, `0024`, `0029` and `0030` stay
permanently unused.

## Why these two are one ADR

They are the two halves of **CR 601.2b**, the announce step, and they are the
last two questions the cast path cannot ask.

- #664 is "may I pay *more* than the cost?" — a choice the caster makes while
  proposing the spell, which changes what the spell *does* rather than only
  what it costs.
- #760 is "may I cast this *at all*?" — a refusal the board or the card
  itself imposes at the same moment.

Both are read at announce, both must be visible to the bot enumerator and to
the client before the cast is dispatched, and both are facts that have to
survive onto the stack item. Shipping them apart would mean touching
`CastSpell`'s announce block, `legal.castMovesForCard`, `stampLegalTargets`
and the client's cast chain twice in the same sprint, with two chances to
disagree about the order the questions are asked in.

## Context

### Optional additional costs (#664)

`game.AdditionalCost` (`server/internal/game/additional_cost.go:27-65`) has
three components — `DiscardCards`, `Sacrifice *TargetSpec`, `PayLifeX` — and
every one of them is mandatory. [ADR 0021](0021-additional-costs.md) left the
optional ones out twice, on purpose: at `:118-121` and again at `:167-169`,
"they need a *choice* of whether to pay, which changes the spell's effect,
not just its price — that's a mode-plus-cost shape and wants its own
design."

Nothing in the tree says `kicker` or `buyback`. The consequences:

- **Constant Mists** ("Buyback—Sacrifice a land. Prevent all combat damage
  that would be dealt this turn.") is a {1}{G} Fog without it. Its buyback is
  **non-mana**, so it needs the choice on a `Sacrifice` component, not a new
  mana-only mechanism.
- **Kicker** (CR 702.33) reaches far more cards than buyback, and its payload
  is read in three different places: by the resolving spell (Burst
  Lightning), by an entering permanent's own trigger (Gatekeeper of Malakir's
  "when this enters, **if it was kicked**"), and by a count (Wolfbriar
  Elemental's multikicker, CR 702.33d).
- `docs/engine-seams.md` records 15 skipped cards against the row and the
  2026-09-16 audit attributes 32 / 47.

The three existing cost seams the design has to compose with:

| seam | file | what it settles |
|---|---|---|
| mandatory additional cost | `additional_cost.go` | paid **alongside** the mana cost, CR 601.2f |
| alternative cost | `alternative_cost.go` | paid **instead of** the mana cost, CR 118.9 |
| cost modifier | `cost_modifier.go` | increases and reductions applied **after** both, ADR 0048 |

### The cast gate (#760)

`Game.CastSpell` is the only entry point for a cast, and none of its gates
asks "is this player forbidden from casting this spell?". No `CantCast`,
`CastRestriction`, `CastCondition` or `ErrCantCast` exists. `restrictions.go`
carries per-permanent bits (`CantAttack`, `CantActivate`, …) and nothing that
speaks about a player.

Three separate kinds of "no" are waiting on one gate:

1. **Statics on permanents.** Rule of Law ("each player can't cast more than
   one spell each turn"), Grafdigger's Cage ("players can't cast spells from
   graveyards or libraries"), Rakdos, Lord of Riots ("you can't cast creature
   spells unless an opponent lost life this turn"). Each is a static ability
   of a battlefield permanent, read at cast time with the caster and the face
   already chosen — which is `CatalogCostModifiers` / `CostQuery`
   (`cost_modifier.go:197` / `:113`) exactly, one field different.
2. **A spell's own condition.** CR 205.4e's legendary sorcery ("you may cast
   this spell only if you control a legendary creature or planeswalker",
   Urza's Ruinous Blast), and the "cast only if" family generally.
3. **Bans with a duration** created by a resolving spell (Silence's "this
   turn", Reflector Mage's "until your next turn").

The two consumers that must agree with `CastSpell` or the client lies: the
bot enumerator `legal.castMoves` (`legal/cast.go:35`, which already keeps a
twin of the split-second check at `:37` for exactly this reason) and the
view's `CastableHere` stamp (`protocol/view.go:849-865`).

## Decisions

### 1. `Optional` is a flag on the existing component, not a new kind of cost

`game.AdditionalCost` gains four fields and keeps all three of its existing
components:

```go
Optional bool     // CR 601.2b: the caster chooses whether to pay this
Key      string   // "kicker", "multikicker", "buyback" — the wire and record identity
ManaCost string   // the mana half of the clause: "{4}", "{1}{W}", ""
Repeat   int      // CR 702.33d multikicker: the maximum number of times it may be paid
```

`DiscardCards`, `Sacrifice` and `PayLifeX` are unchanged and are what makes
Constant Mists' "Buyback—Sacrifice a land" a one-line card: it is the
`Sacrifice` component the engine has had since S21, with `Optional: true` on
it. A mandatory cost and an optional one are validated by the same function
and paid by the same function; the flag is the only difference, which is the
whole point of putting it there rather than inventing an `OptionalCost` type
that would have to grow its own copy of every component.

`ManaCost` is genuinely new — every mandatory additional cost in the catalog
is non-mana, and kicker is mana — and it belongs on the component because CR
601.2f adds additional costs to the total *cost*, not to a side channel.

**A card declares its optional costs in `Spec.OptionalCosts []game.AdditionalCost`,
a second slot beside the existing `Spec.AdditionalCost`.** One slot would
have been tidier and was rejected: `AdditionalCostFor` is read by the engine,
the enumerator, the view and ~20 card files as "the one mandatory cost", and
an optional cost must be *indexable* (the announcement names which ones were
paid). `Register` cross-checks the two slots so they cannot disagree — an
entry in `OptionalCosts` without `Optional: true` panics at boot, and so does
an `Optional: true` in the mandatory slot.

### 2. The choice is announced at CR 601.2b, as a list of indices

`CastSpellParams.OptionalCosts []int` — indices into the card's
`OptionalCosts` list. **Paying one N times is naming its index N times**, so
multikicker is `[0, 0, 0]` and needs no second field. `PaidCost.OptionalCosts`
records the same list, normalised to ascending order, and `KickedTimes()` is
`len(filter(indices))`.

Validated in `CastSpell` immediately after the mode check and **before**
targets, which is CR 601.2b before CR 601.2c and matters for its own sake: a
kicked spell may legally choose different targets from an unkicked one, so
the targeting gate has to be judged under the cost actually being announced.

Rejected: a map of key → count. A repeated index is one slice, orders
deterministically, clones by `append`, and serialises as `[]int` with no
custom marshaller — and a map would have let the same optional cost be named
under two spellings.

### 3. The mana half joins the cost where CR 601.2f puts it

`printedCostLocked` adds the chosen optional costs' `ManaCost` after the
alternative-cost swap and the commander tax, and **before** the cost
modifiers — so Thalia taxes a kicked spell once, and Trinisphere reads the
kicked total. One helper, `optionalCostManaLocked`, and the bot enumerator
calls it on the same inputs, so the price a bot is offered and the price the
engine charges cannot drift.

### 4. The non-mana half is paid at CR 601.2h with the mandatory cost

The caster's `discard_ids` and `sacrifice_ids` stay flat wire lists. The
engine builds **one ordered payment plan** — the mandatory cost first, then
each chosen optional cost in index order, once per payment — and walks the
flat lists against it. `validateAdditionalCostLocked` and
`payAdditionalCostLocked` take the plan instead of a single cost, so there is
still exactly one validator and one payer, and the ordering discipline
(validate everything, then pay, with the spell already on the stack) is
untouched. A Blood Artist still sees Gatekeeper of Malakir's kicker sacrifice
while the Gatekeeper is on the stack.

**A repeatable optional cost may only carry mana.** `Register` panics on a
`Repeat > 1` entry with a `Sacrifice`, `DiscardCards` or `PayLifeX`
component. This is not a simplification: every printed multikicker is a mana
cost, and the alternative — N independent card-shaped payments per cast —
would need a wire shape nothing asks for. `PayLifeX` is refused on an
optional cost outright, because it rides the shared `XValue` slot and two
claimants on one number is a bug waiting to be written.

### 5. "Was it kicked" is a paid-cost fact, read in exactly one place per consumer

- **At resolution**, `ctx.WasKicked()` / `ctx.KickedTimes()` read
  `item.Paid.OptionalCosts`. Both are sugar over the generic
  `ctx.OptionalCostTimes(key)`; a card that prints a differently-named
  optional cost uses the generic form and needs no new accessor.
- **At entry**, a permanent's own trigger cannot reach the stack item — the
  item is out of `StackMeta` before the ETB event is emitted, and a
  `TriggeredAbility.AppliesTo` receives only the game, the source and the
  event. So the resolution path **carries the record onto the permanent**:
  `Card.PaidOptionalCosts []int`, stamped in `resolveTopOfStackLocked` right
  after `MoveCard` and before the `EventZoneMove` / `EventETB` pair, which is
  the one moment that holds both the landed permanent and the item.
  `game.CardKickedTimes(card)` is the read, and Gatekeeper of Malakir and
  Wolfbriar Elemental are the two consumers.

  The field is per-instance and is cleared with the rest of them in
  `entry_tail.go`'s CR 400.7 reset, so a Gatekeeper that dies and is
  reanimated is not kicked.

This is the narrow, honest slice of #653's cast-provenance seam: the *paid
optional costs* travel, and `AltCost` still does not. Say so on #653 rather
than pretending the seam closed.

### 6. Buyback replaces the resolution destination, and only that one

CR 702.27a: "if the buyback cost was paid, put this card into its owner's
hand as it resolves instead of putting it into that player's graveyard."

`routeStackCardToGraveyardLocked` already takes the stack item because
flashback replaces the destination there (CR 702.34a). It gains a third
argument, `resolved bool`, and buyback is two lines inside it:

```go
if resolved && item.BuybackPaid() { r.Dst, r.DstOwner = ZoneHand, c.Owner }
```

`resolved` is true only at the resolution call site. The fizzle call site
("countered by game rules", CR 608.2b) and the defensive no-meta path pass
false, which is the rule and not a convenience: buyback says *as it
resolves*, so a bought-back Capsize whose target left in response still goes
to the graveyard, and a countered one does too (a counterspell never reaches
this function at all).

**Flashback wins over buyback** when a card somehow has both, because CR
702.34a replaces *every* exit and buyback replaces one of them. No printed
card has both; the precedence is written down so the branch order is a
decision rather than an accident.

The destination still goes through `routeCardToZoneLocked` — the #529 shared
stack-exit primitive — so CR 903.9's commander choice still applies to a
bought-back commander.

### 7. One gate function, two callers, one view stamp

```go
func (g *Game) CastGateLocked(caster uuid.UUID, card Card, zone ZoneKind, params CastSpellParams) error
```

`card` is the **face-materialised** copy (ADR 0034 stamps the face before any
announce gate runs), so the face rides the card rather than a fourth
parameter that could disagree with it.

It consults two sources, in this order:

1. **`CastRestriction`s contributed by battlefield permanents**, collected
   through `CatalogAbilityKey` so a permanent under a CR 613.1f
   ability-removing effect stops restricting — the same key
   `CostModifiersForCard` uses, for the same reason. The shape is
   `cost_modifier.go`'s with one field:

   ```go
   type CastRestriction struct {
       Label      string                 // "Rule of Law — each player can't cast more than one spell each turn"
       Forbids    func(q CastQuery) bool
       ActiveWhen Designation
   }
   ```

   `CastQuery` carries `Game`, `Card`, `Controller`, `Source`, `FromZone` and
   `OptionalCosts` — the same read-only-by-value discipline `CostQuery` has,
   for the same reason.

2. **The spell's own condition**, `Spec.CastCondition func(g *Game,
   controller uuid.UUID, card Card) bool`. The legendary-sorcery helper
   `LegendarySorcery()` is one call of it (CR 205.4e); Urza's Ruinous Blast is
   the proof card.

The gate returns `*CantCastError`, which wraps the new `ErrCantCast` sentinel
and carries the printed clause that refused it, so the client's toast names
the card rather than saying "invalid parameter". `ws.classifyActionError`
maps it the way it maps `ErrUnparseableCost`.

**Three call sites, one function:**

- `CastSpell`, at the point ADR 0066 named
  (`cast_permission.go:591-594`'s "#760 hook"): after the face, the source
  zone, the permission and the announce-time choices are settled, and before
  any cost is paid. Every free cast ends here too — cascade, a granted
  permission, an impulse grant — so CR 101.2's "can't beats may" falls out of
  the placement rather than needing a rule of its own.
- `legal.castMovesForCard`, once, so a bot is never offered a banned cast.
- `protocol.stampLegalTargets`, so `CastableHere` and the hand's cast button
  are already grey.

**Split second stays out of the gate.** It was tempting to absorb the
enumerator's twin at `legal/cast.go:37`, and it is wrong: split second
restricts *taking an action* (it blocks activations too) and correctly does
**not** block a land play, which is a special action (CR 702.61b). Folding it
into a per-card *cast* gate would either change the land rule or make the
gate carry an exception that has nothing to do with casting. The twin stays;
the gate is added beside it.

### 8. Cast counts, durations and what is deliberately not here

- Rule of Law reads the existing `CastTally{Total, Noncreature}`
  (`game.go:795-798`). **No nonartifact count is added** — Ethersworn
  Canonist is not in this PR's proof set and a count with no reader is a
  field to keep correct for nothing. It is one line when its card arrives.
- **Bans with a duration are out.** Silence and Reflector Mage need the
  turn-scoped and permanent-duration registries (#755); the gate's first
  source list is statics and conditions only. The `CastRestriction` shape
  takes a duration-carrying third source without changing its signature, and
  that is the extension point.
- **"Can't cast" for a chosen card name is out.** Meddling Mage and Nevermore
  need a choose-a-card-name prompt, which does not exist (`NamedTribe` and
  `ChosenColor` do; a name does not). Grafdigger's Cage is the zone-shaped
  proof card instead.
- **Suspend** (#655, #659) is not wired here, but the gate is a method on
  `*Game` taking a card and a zone, so a special action can call it. Nothing
  about it is bound to `CastSpell`.

### 9. Bots and the client

**Bots.** `castMovesForCard` enumerates the unkicked cast and, when the seat
can afford it, the cast with each single optional cost paid — and, for a
repeatable one, up to `min(Repeat, 3)` payments. Bounded on purpose: the
expansion is already modes × targets × cost payments, and an unbounded
multikicker would multiply it by the seat's mana. The policy is written in
`docs/bot.md`: *a bot considers paying each optional cost at most once, and a
repeatable one up to three times.* A non-mana optional cost is enumerated
with the same payment search the mandatory one uses.

**Client.** The optional costs are offered as toggles (and a stepper, for a
repeatable one) **inside the alternative-cost picker**, not as a fourth modal
in the chain. They are the same question asked at the same moment — "what am
I paying for this?" — and CR 601.2b announces them together. A card with
optional costs and no alternative costs opens the same modal with only the
add-ons showing. The choice rides the existing `CastChoices` bundle
(`targeting.ts`), which is what ADR 0021's "known debt" note asked for.

## Consequences

- Constant Mists, Capsize, Burst Lightning, Gatekeeper of Malakir, Wolfbriar
  Elemental and Rite of Replication ship; so do Urza's Ruinous Blast, Rakdos,
  Lord of Riots, Grafdigger's Cage and Rule of Law.
- `docs/engine-seams.md`: "Optional additional costs (kicker, buyback)",
  "\"Can't cast\" restriction gate" and "Legendary-sorcery cast-condition
  hook" move to Closed.
- ADR 0021's two "kicker is out" paragraphs get a dated amendment pointing
  here.
- `StackItem.Paid` is classified `carried` in `snapshot_drift_test.go`
  already; `PaidCost.OptionalCosts` and `Card.PaidOptionalCosts` join it, and
  `clonePaidCost` deep-copies the slice.
- Escalate and entwine are the same family and are **not** covered:
  escalate's cost is per *extra mode*, which is a mode-and-cost product the
  `[]int` announcement cannot express. When they arrive they extend §2 rather
  than replacing it.

## Alternatives considered

**A separate `OptionalCost` type keyed like alternative costs.** Rejected:
Constant Mists' buyback is a `Sacrifice` clause, and a new type would have
had to grow `DiscardCards`, `Sacrifice` and a validator that were already
written. The flag reuses all three.

**Kicker as a mode.** [ADR 0065](0065-modal-and-multi-target-clauses.md) is
explicit that "if kicked" is not a mode — a mode is a choice among printed
bullets with no price attached, and the engine's mode machinery has no cost
component. They share the announce step and nothing else.

**Buyback as a replacement effect registered at cast time.** Rejected: the
destination is already chosen in one function that already reads the stack
item for flashback. A second mechanism to answer the same question in the
same place is how flashback-and-buyback interactions become undefined.

**A `CantCast` bit on `Restriction`.** Rejected: the existing bits are
per-*permanent* and the restriction is per-*cast* — it has to see the spell,
the zone and the caster, which a bit on a battlefield card cannot. The
`CostQuery` shape already carries exactly those.

**Making the gate return a bool.** Rejected: the client has to say *which*
card refused the cast, and a bool would have meant a second call to find out.

---

## Note (2026-09-19, #719): the kicked record moved under `Card.Provenance`

§5 put the optional costs a spell was paid with onto the permanent it
becomes, as `Card.PaidOptionalCosts []int`, and gave the reason: an
entering permanent's own trigger cannot reach the stack item, so "when
this enters, **if it was kicked**" has nothing to read unless the
resolution path writes the fact down.

#653 reached the identical conclusion from the other direction a week
later, for "sacrifice it **unless it escaped**" (CR 702.138b), and
shipped `Card.Provenance CastProvenance{AltCost, FromZone}`. The two
fields had the same lifecycle, the same two clears (`MoveCard` and
`resetAsNewObjectLocked`), the same clone and snapshot handling, and
their stamps landed three lines apart in the same entry finisher. They
are one question — *how was the spell that became this permanent
cast?* — and CR 400.7d asks it once.

So #719's rebase folded the first into the second. `PaidOptionalCosts`
is now `Provenance.OptionalCosts`; the snapshot key `paidOptionalCosts`
is now `provenance.optionalCosts`. **Nothing else about §5 changes**:
the stamp is still made in the one moment that holds both the landed
permanent and the item, still before `EventETB` so the entry trigger
finds it, and still cleared on the way out (CR 400.7) so a reanimated
Gatekeeper of Malakir was not kicked.

The readers are untouched in shape — `CardKickedTimes`,
`CardPaidOptionalCost` and `OptionalCostTimesPaid` take the same
arguments and answer the same questions, and `ctx.WasKicked()` /
`ctx.KickedTimes()` still read the STACK ITEM for a resolving spell.
Only where the permanent-side ones look has changed.

A snapshot written before this note decodes `paidOptionalCosts` as an
unknown key and the permanent comes back unkicked. That is a one-deploy
window on a field that is a week old, and it errs weaker than printed.

---

## Amendment (2026-09-22, #1210): the ACTIVATION gate, and the chosen card name

§7 built one announce-time answer to "may this player cast this spell at
all?". This amendment builds its twin — "may this player activate this
ability at all?" (CR 602.5) — in the same shape, in a new file beside it,
and adds the one piece of state §7 named as missing and then went without.

### Why a twin and not a widened `CastGateLocked`

A cast and an activation share the *rule* (CR 101.2, "can't beats may") and
share nothing else. A cast has a spell, a source zone, a face and an
announcement; an activation has a source OBJECT that stays where it is, an
ability INDEX inside that object, and a CR 605.1a mana/non-mana split that no
cast has. Widening `CastQuery` to carry both would have made every field
optional and every restriction start by asking which of the two it was
looking at — which is how Rule of Law comes to have an opinion about
Pithing Needle.

So: `game/activation_gate.go`, `Game.ActivationGateLocked`, and a
field-for-field mirror of §7's shapes, because the shape is the part that
was right.

### 1. `ActivationRestriction`, `ActivationQuery`, `CantActivateError`

```go
type ActivationAbility struct {
    Label string // the ability's printed label, the activation record's key
    Mana  bool   // CR 605.1a: this ability is a mana ability
}

type ActivationQuery struct {
    Game       *Game             // read-only
    Card       Card              // the object whose ability is being activated
    Controller uuid.UUID         // the player activating it
    Source     Card              // the permanent contributing the restriction
    FromZone   ZoneKind          // where that object is (CR 113.6)
    Ability    ActivationAbility // which ability, and whether it is a mana one
}

type ActivationRestriction struct {
    Label      string
    Forbids    func(q ActivationQuery) bool
    ActiveWhen Designation
}
```

`Card` / `Controller` / `Source` / `FromZone` mean exactly what `CastQuery`'s
do, down to the "you" split: `Controller` is the "you" of the ACTIVATION,
`Source.Controller` the "you" of the ABILITY. Linvala restricts everybody
else's creatures; Cursed Totem restricts everybody's, its controller
included.

**`Ability.Mana` is on the query, not on the call site**, and that is the one
decision in this amendment worth arguing. It would have been a line shorter to
have `ActivateManaAbility` skip the gate — except Pithing Needle exempts mana
abilities ("…can't be activated **unless they're mana abilities**") and Cursed
Totem does not ("Activated abilities of creatures can't be activated", full
stop). The exemption is printed on the *card*, so it belongs to the
restriction, and a call site that decided it would make Cursed Totem
unwritable without a second gate. Both paths call the one function; the
restriction asks.

`CantActivateError{Reason, Source}` wraps the existing `ErrCantActivate`, so
every `errors.Is(err, ErrCantActivate)` in the tree — the Arrest and Faith's
Fetters checks, the auto-tapper's, the client's error mapping — still matches
and needed no change. That is the `CantCastError` / `ErrCantCast` shape
exactly.

### 2. Callers: four, and the fourth is the one §7 did not have

- `ActivateCatalogAbility`, after the CR 113.6 zone check (so the ability is
  the one the view published) and **before the timing check**, X, targets and
  every cost. A refused activation costs nothing. Before timing because "can't
  be activated" is the answer that will still be true next turn, where
  `ErrSorcerySpeedRequired` will not; that order is ours, not the rules'.
- `ActivateManaAbility`, at the same point relative to its own gates — after
  the ability is resolved, before the exhaust record and the condition.
- `legal.abilityMovesForSource` and `legal.manaMoves` — #544: a bot is never
  offered a move the engine refuses.
- **`gatherTapSources`** (`game/autotap.go`). The fourth caller, and the one
  the cast gate has no equivalent of: the auto-tapper does not go through
  `ActivateManaAbility` at all — `materializePlanLocked` taps the permanent
  and mints its mana directly — so a plan built without asking would tap a
  Birds of Paradise under a Cursed Totem and produce mana the rule forbids.
  It sits beside the `CanActivateManaAbilities`, sickness and `Condition`
  checks already there, each of which is in that loop for the same reason.

**`ProducibleManaLocked` (CR 106.7) deliberately does NOT ask.** "Could
produce" is a question about what the ability would do *if it resolved*, not
about whether it can be activated; a Reflecting Pool beside a Cursed-Totem'd
Birds still sees {G}. #1183's exhaust narrowing is declared in that file as
the one exception, and this amendment does not add a second.

### 3. The view stamp: `cant_activate` grows a reason

`cant_activate` already existed — as one of the snake_case tokens in
`CardView.Restrictions`, which is the per-permanent Arrest bit and says
nothing about *which* ability or *why*. The board-wide restriction is a fact
about an ability ROW, so the reason lands there:
`ActivatedAbilityView.CantActivate` and `ManaAbilityView.CantActivate`, both
the printed clause, both stamped from the same `ActivationGateLocked` the
engine and the enumerator call, both absent on nearly every row.

It is a sibling of `condition_unmet` and `exhausted` rather than a third
spelling of them, for the reason those two are separate from each other: the
three recover differently and the client says so. A condition may hold again
next turn; an exhaust never does until the object is new; a restriction ends
when somebody kills the artifact.

### 4. `Card.ChosenName` — the piece §7 named and skipped

§7's own file says it: *"A BAN ON A CHOSEN CARD NAME. Meddling Mage and
Nevermore need a choose-a-card-name prompt, and the engine has `NamedTribe`
and `ChosenColor` but no name."* Pithing Needle, Phyrexian Revoker and
Sorcerous Spyglass want the same prompt on the activation side.

`Card.ChosenName string`, built on #1007's `ChosenPlayer` pattern and on S26's
`NamedTribe` before it:

- `PendingChoiceCardName` (`choose_card_name`), queued from the permanent's
  as-enters hook — the same declared simplification
  `creature_type_choice.go` argues at length, and for the same reason (the CR
  614 pipeline pauses only for a LAND, and Pithing Needle is an artifact).
- Answered with `{card_name: "…"}`. **Free text, and validated only for
  shape** — trimmed, non-empty, length-capped. There is no vocabulary to
  validate against: CR 201.2 lets a player name *any* card name, including
  one in no deck at the table and one the server has never seen. That is the
  one place this differs from `NamedTribe`, whose 345-word CR 205.3m list the
  engine does own.
- The wire carries `name_options` — the names of cards in PUBLIC zones (the
  battlefield, every graveyard, the stack) — as a *convenience* for the
  picker, never as the legal set. Public zones only, so the option list
  cannot leak a hidden card; the free-text entry is the general answer.
- Per INSTANCE, carried by clone and by the snapshot (`chosenName`,
  classified `carried` in `snapshot_drift_test.go`), cleared when the
  permanent leaves the battlefield (CR 400.7) by the same two clears
  `ChosenPlayer` uses.
- **NOT copiable** (CR 706.2), and that falls out of where it lives rather
  than out of a rule anybody has to remember: `CopiableValuesOf` projects
  printed characteristics and never looks here, so a Clone of a Pithing
  Needle names its own card as IT enters.
- `CardNameMatches(c Card, name string)` is the one comparison, and it asks
  every FACE (CR 201.2b: naming one half of a split or a modal DFC names the
  card), case-insensitively on trimmed strings.

**Meddling Mage becomes buildable** — a `CastRestriction` reading
`ChosenNameOf(q.Source.InstanceID)` and nothing new — which is the item §7
left open. It is not written here; this amendment supplies the prompt, not
the card.

### Scope, stated

Out, and named so the next issue does not have to rediscover them:

- **A restriction with a DURATION** (Stifle-style, "activated abilities can't
  be activated this turn"). Same answer §7 gave for Silence: it wants #755's
  registries. A third source slots into `ActivationGateLocked` without
  changing its signature; that is the extension point.
- **Split second** stays out here exactly as it stays out of the cast gate —
  it restricts taking an ACTION, and both activation paths keep their own
  check beside the gate call.
- **Loyalty abilities.** CR 606.1 makes them activated abilities and the gate
  covers them, but no card in the catalog restricts them as a class; when one
  arrives it is a bool on `ActivationAbility`, not a second gate.
- **The per-permanent bits stay.** `CantActivate` / `CantActivateMana`
  (Arrest, Faith's Fetters) are a restriction on ONE permanent put there by
  an Aura attached to it, live on `Characteristic.Restrictions`, and are
  checked where they always were. Folding them into the gate would have made
  every restriction walk the battlefield to answer a question layer 6 already
  answered.

## Note (2026-09-22, #1195): the timing read sits BESIDE the gate, not inside it

§7 lists three callers of `CastGateLocked`. A fourth question is asked at the
same three places and is deliberately **not** folded into that function:
CR 307.1's "may this player begin to cast this card right now", answered by
`game.CastTimingOpenLocked` (`server/internal/game/cast_timing.go`,
[ADR 0066](0066-granted-cast-and-play-permissions.md)'s 2026-09-22
amendment).

The two stay apart because they are different answers to the player.
`CastGateLocked` says a cast is **banned** — Rule of Law, Grafdigger's Cage,
a legendary sorcery with no legend out — and the wire spells that
`cant_cast`, a printed clause the client renders as a refusal.
`CastTimingOpenLocked` says a cast is not open **yet**, which is the ordinary
state of every sorcery in every hand on somebody else's turn. Folding the
second into the first would put a `cant_cast` clause on half the cards in
play and make the field meaningless.

What they share is the placement, and that is the part worth copying: one
function, called by `CastSpell` before any cost is paid, by
`legal.castMovesPayingOptional` so a bot is never offered a cast the engine
refuses, and by `protocol.castStampsFor` so `castable_here` is the engine's
answer rather than a rule the client reimplemented. §8's "bans with a
duration are out" is also still true of the gate — the duration-carrying
statements this note points at are timing statements, not bans, and they
carry ADR 0063's `game.Duration`.

---

## Note (2026-09-22, [#1212](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1212)): the mana joined the optional costs on `Card.Provenance`

The note above folded `Card.PaidOptionalCosts` into `Card.Provenance` and gave
the argument: an entering permanent's own trigger cannot reach the stack item, so
"when this enters, **if it was kicked**" has nothing to read unless the resolution
path writes the fact down, and *how was the spell that became this permanent
cast?* is one question CR 400.7d asks once.

The same argument reached the mana a fortnight later. "When this creature enters,
**if mana from a Treasure was spent to cast it**" (Hired Hexblade) and "…**if
`{R}` was spent to cast it**" (Gruul Scrapper) are the identical shape with a
different clause, and `StackItem.Paid.Mana` died on the stack exactly as
`Paid.OptionalCosts` used to. So `CastProvenance` gained `Mana []ManaToken` and
`ManaOnPaper bool`, stamped in the same `stampCastProvenanceLocked`, three lines
from `OptionalCosts`, cleared in the same two places, carried by the same clone
and snapshot. **Nothing about §5 changes**; it has a sibling now.

Two consequences for this ADR's own record, both small:

- `PaidCost.ManaSpent()` — the token slice — is `PaidCost.ManaTokens()`.
  `ManaSpent` is now the name of the VIEW both homes hand out
  (`game.ManaSpent`, ADR 0068's 2026-09-22 amendment §A2), and the six colour
  accessors on `PaidCost` delegate to it rather than reimplementing it.
- `stampCastProvenanceLocked`'s "nothing to say, leave it zero" branch is
  narrower: a cast that spent any mana, or that the engine waived, now says so.
  Only a genuinely free cast from hand still falls through, and the zero record
  is what "no mana was spent to cast it" reads.

§5's readers are untouched in shape — `CardKickedTimes`, `CardPaidOptionalCost`
and `ctx.WasKicked()` take the same arguments and answer the same questions.

---

## Amendment (2026-09-22, #1213): three more cost components

**Sprint:** S44 — mana and cost components. Tracker [#887](https://github.com/krakenhavoc/cmd_and_ctrl/issues/887).

Three rows of [engine-seams.md](../engine-seams.md) were the same gap wearing
three hats — a **cost component** the vocabulary could not express:

| Row | Cards waiting | What was missing |
|---|---|---|
| Return-a-permanent-to-hand cost component | Quirion Ranger, Master Transmuter, Wirewood Symbiote | `AbilityCost` has no "return a permanent you control to its owner's hand" |
| Variable-count sacrifice cost | Radiant Lotus, Grim Hireling | the sacrifice clause is a fixed count; `Register` refuses `Min != Max` and `CountFromX` |
| Discard cost on a non-activated-ability surface | Mox Diamond, Skirge Familiar | `ManaAbilityCost` has no discard component |

They land together because they are one vocabulary. This ADR owns it: §1 said
an optional cost is `AdditionalCost` with a flag rather than a type of its own
*"for the reason ADR 0021 gave the sacrifice component"*, and the same
reasoning decides all three below. Nothing already decided here changes.

### Decision 1 — a return-to-hand cost is `TapOthersCost` one verb over

`game.ReturnToHandCost` (`server/internal/game/return_cost.go`) is
`TapOthersCost`'s shape exactly: `Count`, a `Filter` reusing the `TargetSpec`
vocabulary, `ExcludeSource` for the printed word "another", and a `Label` that
reads like the card. One options walk, one payability predicate, one
validator, one payer — the #544 invariant `counter_cost.go` and
`tap_others_cost.go` already keep, so the engine, the protocol view's picker
and the legal-move enumerator cannot disagree about which permanent pays.

Not a new kind of thing, and deliberately not folded into an existing one:

- **Not `SacrificeOther` with a destination.** A sacrifice is
  `sacrificePermanentLocked` — `EventSacrifice`, a dies-trigger, a CR 701.17a
  reading. A return is an ordinary battlefield exit to a hand. Sharing the
  field would have made every existing reader of a sacrifice clause ask "but
  where does it go".
- **Not `BounceToHandForEffect`.** That is the EFFECT verb (Azorius Chancery's
  trigger, Chain of Vapor). Paying a cost is not an effect, and the difference
  is observable: CR 601.2h / 602.2b pay an announcement's costs as **one
  indivisible step**, so the move may not stop on a CR 903.9 prompt with the
  ability half announced. The payer therefore sets `zoneRoute.MustSettleNow`
  — the same bit, for the same reason, that the cost discard sets (`zone_route.go`,
  "a discard paid as a COST"). A commander returned to its owner's hand as a
  cost goes to the hand without asking; CR 903.9 is a *may*, and a cost that
  cannot ask falls back to the ordinary result.
  *(2026-09-24, [#1397](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1397):
  no longer — the owner is asked before the payment begins and the return
  carries the answer; see
  [ADR 0013 §5af](0013-replacement-effects.md#5af-amendment-2026-09-24-a-commander-paid-as-a-cost-is-asked-before-the-payment-not-during-it).)*

Paid with the sacrifices, BEFORE the stack item is built, so a leaves-the-
battlefield trigger queued by the payment is drained by the closing
`runStateChecksLocked` and sits **above** the ability (CR 603.3b) — the order
`payCostSacrificesLocked` already establishes. The source may be a legal pick
when the filter admits it (Master Transmuter is an artifact and may return
itself), so the activation path drops its `source` pointer after the payment
exactly as it does after a sacrifice.

The component is declared on `AbilityCost` only. `AdditionalCost` and
`ManaAbilityCost` do **not** get a slot: no printed card pays a cast or a mana
ability with one, and ADR 0021's rule — a component earns its slot when a card
prints it — is the same rule that kept kicker out of this ADR's predecessor
for two sprints. `AbilityCost.Crew` and `ManaAbilityShape.AddCounter` show
both sides of that line; this one is on the "wait for the card" side.

### Decision 2 — a variable sacrifice count is an ANNOUNCEMENT, not a clause shape

`SacrificeCostCount` reads the count off the clause (#747: `Min == Max == N`).
The two printed variable forms are read off the ANNOUNCEMENT instead, and
`sacrifice_cost.go` grows one function that says which:

```go
SacrificeCostBounds(spec, x) (lo, hi int)   // hi == 0 means "no printed ceiling"
```

- **"Sacrifice one or more artifacts"** (Radiant Lotus) is `Min = 1`,
  `Max = 0`: a floor with no ceiling, settled by how many the activator names.
- **"Sacrifice X Treasures"** (Grim Hireling) is `CountFromX`: the bounds are
  the announced X on both sides, so naming a different number is a refused
  announcement rather than a cheap one.

`CountFromX` on a cost clause makes `AbilityCost.DemandsX()` true even when the
mana component has no `{X}` slot. That is the one sentence of `activated.go`
this amendment rewrites — *"X lives in the MANA component and nowhere else"* —
and it rewrites it the way the cast path already reads: `AdditionalCost.PayLifeX`
and waterbend's `TapPermanentsCost` are both an X outside the printed mana cost,
and Grim Hireling is the same thing on an ability. `XSlots()` is untouched and
still counts mana symbols only, so a `CountFromX` sacrifice adds **no generic
demand** — Grim Hireling's `{B}` stays `{B}` at every X.

**The count is recorded, not recomputed.** `PaidCost.Sacrificed` is how many
permanents the component actually took. Radiant Lotus's "three mana … for each
artifact sacrificed this way" is read at resolution, by which time the
artifacts are in graveyards and nothing on the board could count them — the
identical argument `CountersRemoved` was added under (#789), which is why it is
the same record and the neighbouring field rather than a second mechanism.
`Context.Sacrificed()` is the reader.

`effects.Register`'s guard narrows rather than disappears. Still refused, at
boot: a floor below one (a cost that can be paid with nothing is free),
`Max` below `Min` when a ceiling is printed, `AllowSame` (one permanent cannot
pay two sacrifices), `Players`, and — new — `CountFromX` **on a mana ability**,
which has no X to announce (CR 605.3b: there is no stack item to carry one).

**Last-known information is out of scope and stays on the row.** An effect that
reads the sacrificed permanents themselves ("the sacrificed creature's power")
needs LKI of a list, not a count; neither card on the row asks for it.

### Decision 3 — the discard component is declared once and owned by both ability kinds

`effects.ManaAbilityCost.DiscardCards *game.DiscardCost` is the component #660
put on `AbilityCost`, with the same validator and the same payer. This is not a
new decision so much as the fourth application of one already made three times
in this file's neighbourhood — `SacrificeOther`, `RemoveCounters`, `AddCounter`
and `TapOthers` are each one struct with two owners, for the stated reason that
"a card that printed it on a mana ability and on a CR 602 ability would be
paying one clause two ways otherwise".

It pays through `discardCardsLocked` with `DiscardCauseCost`: `EventDiscardCard`
fires once per card, the CR 614 window runs over the exit, madness sees it
(CR 702.35a), and CR 601.2h's indivisible step is expressed by `MustSettleNow`
on the route rather than by a second loop that knows not to prompt. There is no
new discard door, which is the whole point of having one.

**The auto-tapper never plans it.** `autoTapAbilityFor` already declines a life
cost, an add-a-counter cost and a tap-others cost on the same ground: the
planner spends no resource the player was not asked about, and which card to
pitch is a decision, not an inference. A hand-clicked Skirge Familiar is a mana
source; an auto-tapped one is not.

### What this does NOT decide

- **Mox Diamond.** Its discard is inside an entry REPLACEMENT — "you may
  discard a land card instead" — which is a card choice inside a replacement
  effect, a prompt seam rather than a cost component. It stays on the
  *Reveal-from-hand entry choice* row with the six reveal-lands.
- **Quirion Ranger and Wirewood Symbiote.** Both print "Activate only once each
  turn", and the engine counts an ability's RESOLUTIONS and TRIGGERS this turn
  (`TurnTally`) but not its ACTIVATIONS. Registering them without it would ship
  both cards stronger than printed (#259), so they stay on the
  *Per-source activations-this-turn count* row, which the return row already
  cross-references.

---

## Amendment (2026-09-23, [#1227](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1227)): what the returned permanent was attacking is a paid-cost fact

The #1213 amendment above shipped `AbilityCost.ReturnToHand` as
`TapOthersCost` one verb over. Ninjutsu (CR 702.49a) is the first card family
whose EFFECT has to know something about what the cost returned:

> Return an unblocked attacker you control to hand: Put this card onto the
> battlefield from your hand tapped and **attacking**.

and CR 702.49a's next sentence says attacking *the same player or planeswalker
that the returned creature was attacking*.

### Decision 4 — `PaidCost.ReturnedAttacking`

One field on the existing record, beside `CountersRemoved` (#789) and
`Sacrificed` (#1213), read back through `Context.ReturnedAttacking()`.

It is here rather than anywhere else because it is the same KIND of fact those
two are, and it is unrecomputable for a stronger reason than either. The
returned permanent's battlefield exit clears `Card.AttackingTarget`
(`zone.go`), and LKI carries no combat state — so one line after the bounce,
with the ability not yet even on the stack, nothing in the game can answer the
question. `payReturnToHandCostLocked` therefore reads the field BEFORE it
routes the card and hands the answer back to the announce path, which locks it
onto the stack item with the rest of the payment.

Three things that follow, and each is a decision rather than a detail:

- **It is recorded for every return cost**, not only ninjutsu's. Quirion
  Ranger's Forest is attacking nothing, so the field is `uuid.Nil` and the
  record simply says so. "The engine charged N" and "the card prints N" are
  different facts — `Sacrificed`'s own argument — and a record that only spoke
  up for the interesting case would make every reader ask which it was looking
  at.
- **It is the FIRST returned permanent that was attacking**, in the order the
  activator named them. No printed clause returns more than one, and the
  alternative — a slice, mirrored into the snapshot and the clone — would be
  shape for a card that does not exist.
- **It is not a bit on `ReturnToHandCost`.** The narrowing to "an unblocked
  attacker you control" is a PREDICATE on the clause's filter, so the one
  candidate walk (`ReturnToHandOptionsForEffect`) narrows the client's picker,
  the legal-move enumerator and the validator at once — the #544 invariant the
  #1213 amendment built the component around. A second bit on the component
  would have been a fourth reader with its own opinion.

`PaidCost.IsZero` grows the field so the sparse common case stays sparse, and
the record is copied by value like every other scalar on it.

---

## Note (2026-09-23, #1208): the activation TIMING read sits beside the activation gate

The 2026-09-22 note above says of the cast pair that `CastGateLocked` and
`CastTimingOpenLocked` stay apart because "banned" and "not yet" are different
answers to the player. The activation side now has the same pair, in the same
relationship: `game.ActivationTimingOpenLocked`
(`server/internal/game/activation_timing.go`,
[ADR 0066](0066-granted-cast-and-play-permissions.md)'s 2026-09-23 amendment)
answers CR 602.5d's and CR 606.3's "may this player begin to activate this
ability right now", and it is deliberately **not** folded into
`ActivationGateLocked`. `cant_activate` means a ban — Cursed Totem, Linvala,
Pithing Needle, Grand Abolisher — and putting a timing verdict there would put a
printed clause on every equip ability on somebody else's turn.

Three things in this amendment's own §1 changed to carry it, and all three are
additions rather than edits:

- **`ActivationAbility` grew `SorcerySpeed`, `Loyalty` and `Equip`.** `Loyalty`
  is the bool **Scope, stated** predicted for a future restriction on loyalty
  abilities as a class — *"a bool on `ActivationAbility`, not a second gate"* —
  arriving for the timing read first, and derived from
  `AbilityCost.Loyalty != nil` so a catalog entry still cannot forget CR 606.3.
  The gate reads none of the three: a ban does not care how fast the ability is.
- **`ActivationAbilityOf(shape)`** is now the one place an
  `ActivatedAbilityShape` becomes the identity both reads take, so the two
  cannot be handed different answers to "which ability is this". Both call sites
  in `ActivateCatalogAbility` and in `legal.abilityMovesForSource` build it once
  and pass it twice.
- **`ActivationQuery` is unchanged**, and that is the point: the timing
  statement's `Covers` predicate is handed the same query a restriction's
  `Forbids` is, with the same read-only contract, so a card file writes one
  vocabulary. `ActivationTiming` mirrors `ActivationRestriction` field for
  field (a printed `Label`, a predicate, an `ActiveWhen` designation gate) and
  `ActivationTimingsForCard` mirrors `ActivationRestrictionsForCard` line for
  line.

**The order at the announce is unchanged and still ours rather than the rules':**
`ActivateCatalogAbility` asks the CR 113.6 zone check, then the GATE, then the
timing read, then the exhaust record, then the CR 602.1b condition. The gate
still runs first because "can't be activated" is the answer that will still be
true next turn.

**§2's caller list gains a fifth, for the timing read only.** `ActivateLoyalty`
(`mutations.go`) is the sandbox manual loyalty verb — not a catalogued ability,
skipped by `internal/legal` by design — and it is still CR 606.3's window. A
statement about "loyalty abilities of planeswalkers you control" reaches a
planeswalker the catalog has never heard of, which is exactly the seat that verb
exists for, so it reads the same function. Its sorcery-speed check moved below
the battlefield lookup because the read needs the object; nothing else about
that verb's order changed.

**The view stamp is a sibling of §3's, not a spelling of it.**
`ActivatedAbilityView.timing_closed` is negative and `omitempty`, absent on
every instant-speed row, and it is what the client greys on;
`cant_activate` keeps its own meaning and its own reason string. The two
recover differently — a shut window opens next main phase, a ban ends when
somebody kills the artifact — which is the same argument §3 makes for
`cant_activate` being distinct from `condition_unmet` and `exhausted`.

## Amendment (2026-09-23, [#1310](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1310) / [#1311](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1311)): waterbend has three owners, and one of them is a prompt

**Sprint:** S44 — mana and cost components. Tracker [#887](https://github.com/krakenhavoc/cmd_and_ctrl/issues/887)
(costs) and [#883](https://github.com/krakenhavoc/cmd_and_ctrl/issues/883) (protection, which owns ward).
Deck tracker [#1306](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1306).

This ADR owns the cost vocabulary, and the #1213 amendment's rule is that a
component is ONE struct with one options walk, one budget, one validator and one
payer, however many surfaces carry it. Waterbend (CR 701.67a) is the next
component to test that rule, with two new surfaces at once. The activated
ability is [ADR 0020](0020-activated-abilities.md)'s amendment of the same date
(Decisions 32–34); this one records the vocabulary decision and the prompt.

### Decision 5 — `TapPermanentsCost` is the component, and the surface decides only where the mana lives

S22's `game.TapPermanentsCost` now has three owners — `Spec.TapCost` (a spell),
`AbilityCost.Waterbend` (an activated ability) and
`CounterUnlessPaidPrompt.Waterbend` (a pay-or-counter prompt) — and not a second
struct. What differs is only whether the waterbend mana is ADDED to what is owed
(a spell's additional cost) or already IS what is owed (an ability's cost, a
prompt's payment); in the second case `Extra` names the part of the cost the
taps may cover, which is CR 701.67b's rule written down. The shared arithmetic is
`game.WaterbendBudget` (the clause's generic, capped by what the priced cost
still charges) and `game.WaterbendReduced` (that many generic paid by tapping),
and the shared walk is `Game.WaterbendOptionsForEffect` — read by the validator,
the protocol view and the legal-move enumerator alike (#544).

### Decision 6 — "Ward—Waterbend {N}" is the pay-unless prompt with a tap list

The Unagi of Kyoshi Island's ward charged as a plain {4} would be HARDER to pay
than printed — the card stronger than it is, #259's wrong direction — so it
waited. `effects.WardWaterbend("{4}")` now queues the ordinary CR 118.12
`pay_unless` (it halts the stack while open, #951, exactly as `Ward {N}` does)
with the waterbend clause on its frame. `PendingChoice.PayTapCost()` reads it
back; the view ships it as `PendingChoiceView.tap_cost` (the `TapCostView` a
hand card's convoke already uses) and the "Pay" answer names the taps:
`resolve_choice { choice_id, apply: true, tap_ids }`, resolved by
`Game.ResolvePayUnlessWithTaps`. Four rules:

1. **"You control" is the PAYER.** The clause is `effects.Waterbend` — the one a
   spell uses — and the validator reads it for the chooser, so the taps come off
   the targeting player's board, never the warded permanent's controller's.
2. **The mana half is settled first; the taps happen only if it is.** A payment
   whose remainder cannot be funded degrades to a decline with nothing tapped —
   the CR 118.12 reading `ResolvePayUnless` already had for a "yes" that can't
   pay.
3. **The tapped permanents are out of the auto-tapper's reach**
   (`payCostLocked`'s exclusion set), so a mana creature cannot waterbend for {1} and
   then tap again for the rest (CR 118.3).
4. **A malformed tap list is REFUSED with the prompt left open** — taps on a
   prompt with no clause, on a decline, or naming a permanent that cannot pay. It
   is not read as a decline: a client bug must not cost the payer their spell,
   which is the posture every other cost validator already takes.

The enumerator (`legal/waterbend.go`) offers the "Pay" move only when some tap
list plus the pool can fund it, and the move carries that list — free artifacts
first, then creatures, then mana sources, the same order the activation half
uses. The client's pay-unless modal lists the chooser's waterbenders under the
Pay button when `tap_cost` is present.

### What this does NOT decide

- A ward whose cost MIXES waterbend with another component — no printed card.
- "Whenever a player waterbends" (CR 701.67c) — no catalog card asks; neither
  payment path emits an event for it.


---

## Amendment (2026-09-23, [#1297](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1297)): the exile-cards component gets its second owner and a pile

**Sprint:** S44 — mana and cost components. Tracker [#887](https://github.com/krakenhavoc/cmd_and_ctrl/issues/887).
The activation path is [ADR 0020](0020-activated-abilities.md)'s amendment of the
same date (Decisions 35–37); this one records the vocabulary decision.

### Decision 7 — `ExileCost` is one struct with two owners, and the pile is a field

#1283 added `game.ExileCost` ("Exile N cards from your hand") with one owner, a
mana ability. #1297 adds the CR 602 owner, `AbilityCost.ExileCards`, and applies
the #1213 rule this ADR keeps: a component is ONE struct with one options walk,
one validator and one payer, however many surfaces carry it. It is now the fifth
component with that shape after `SacrificeOther`, `RemoveCounters`, `TapOthers`
and `DiscardCards`.

The printed CR 602 form reads the graveyard far more often than the hand, so the
struct grew `From` — `ZoneHand` or `ZoneGraveyard` — rather than a sibling type.
Three consequences, each a decision:

- **The zero value is the hand.** `ExileCost.Zone()` reads an unset `From` as
  `ZoneHand`, so Cadaverous Bloom's declaration is untouched and a client that
  predates `exile_cost_zone` keeps resolving its options out of the hand.
- **The boot check is shared.** `checkExileCardsClause` refuses a zero or
  negative count and any pile but the hand and the graveyard, for both owners in
  one function, so the two cannot drift.
- **It is not a discard, in either pile.** The cards leave through the one exit
  primitive, fire no `EventDiscardCard`, and madness never sees them. That is
  why the wire keeps `exile_ids` apart from `discard_ids` on `activate_ability`
  exactly as #1283 kept them apart on `activate_mana_ability`, and why the
  validator refuses a card named to both (CR 118.3).

What an announcement exiled is a paid-cost fact (`PaidCost.Exiled`), beside
`Sacrificed` and `ReturnedAttacking` and for their reason: by resolution nothing
on the board says which card paid. It is cloned with the record and omitted from
the snapshot when empty.

### What this does NOT decide

- A variable exile count ("Exile X cards", "one or more", Capitoline Triad's
  total-mana-value threshold) — `ExileCost.N` is fixed. It is the variable
  sacrifice count's question (#1213 Decision 2), and should copy that shape when
  a card asks.
- An exile cost on a SPELL's additional cost (delve is not one — it is a cost
  REDUCTION, CR 702.66). No printed spell needs `AdditionalCost` to carry it.

---

## Amendment (2026-09-24, [#1421](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1421)): "Tap X" is the same announced-count vocabulary

Secluded Starforge and Apothecary White ask the question the #1213 amendment
left open: "Tap X untapped … you control". This is not a new cost system. It is
the fixed `TapOthersCost` from #758 using the announced-count convention that
variable sacrifice already established.

### Decision 8 — `TargetSpec.CountFromX` owns the variable width

`TapOthersCost.Count` stays the fixed-count field. For the variable form it is
zero and `TapOthersCost.Filter.CountFromX` is true. The shared
`TapOthersCostBounds(cost, x)` returns `Count / Count` for the old form and
`x / x` for the new one. The protocol view, payability check and validator all
read that function; the candidate walk remains `TapOthersOptionsForEffect`.
There is still one answer to which permanents are eligible, including the
existing CR 118.3 checks that the source cannot also pay `{T}` and that one
permanent cannot pay two cost components.

`AbilityCost.DemandsX()` now includes this clause even when the mana component
contains no `{X}`. `XSlots()` still counts mana symbols only, so picking three
Foods for Apothecary White announces X=3 without adding three generic mana.
The action carries both `tap_ids` and `x_value`; a mismatch refuses the whole
activation before anything taps. At resolution the effect reads the immutable
`StackItem.XValue`, never the current battlefield and never a recount of the
objects paid.

### Decision 9 — one announcement has one owner

Registration refuses an ability that combines variable tap-others with `{X}`
mana or with a variable sacrifice clause. Although those components could be
forced to share one number, their printed choices are independent and a single
`x_value` cannot express that honestly. Registration also refuses the variable
form on a mana ability: CR 605.3b skips the announcement step and leaves no
stack item to carry X.

### Decision 10 — the picker supplies X; bots offer three useful counts

The wire reuses `LegalTargetsView.count_from_x`, already understood by the
sacrifice picker. A human selects one or more eligible permanents; the client
sends the selection length as X and skips its separate numeric X prompt. X=0
is legal in the abstract but is a no-op for both proof cards, so the UI asks
for at least one pick and the legal-move enumerator omits zero. Bots offer the
smallest three useful counts, using the existing
`maxEnumeratedVariableCounts` cap, with nested cheapest-first payments so this
new dimension cannot consume the target/mode expansion budget.

---

## Amendment (2026-09-28, [#1703](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1703)): teamwork and blight are two more components of the optional cost

**Sprint:** S44 — Mana and cost components. Tracker [#887](https://github.com/krakenhavoc/cmd_and_ctrl/issues/887).
Related: [#1655](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1655) (the mode count
that reads the announcement), [ADR 0065](0065-modal-and-multi-target-clauses.md).

Two printed optional costs had no component to announce, so the cards that
print them (HULK SMASH!, Go Nuts!, Widow's Bite, Pyrrhic Strike …) were
waiting even after #1655 could read "if this spell was cast using teamwork,
choose both instead":

> **702.194a** Teamwork represents a static ability that functions while the
> spell with teamwork is on the stack. "Teamwork N" means "As an additional
> cost to cast this spell, you may tap any number of creatures you control
> with total power N or more." Paying a spell's teamwork cost follows the
> rules for paying additional costs in rules 601.2b and 601.2f–h.
>
> **701.68a** To "blight N" means to put N -1/-1 counters on a creature you
> control. **701.68b** If a player is given the choice to blight but is unable
> to put N -1/-1 counters on a creature they control …, they can't choose to
> blight.

Both are paid at CR 601.2h, so both are components of `game.AdditionalCost`
under §1's rule — a flag or a field on the one struct, never a second cost
type — and both are announced by index (§2) like a kicker.

### Decision 11 — teamwork is crew's sentence on a spell: `AdditionalCost.Teamwork`

`AdditionalCost.Teamwork int` is N. The caster names the creatures on
`CastSpellParams.TeamworkIDs` (`cast_spell.teamwork_ids`). CR 702.194a and
CR 702.122a say the same thing, so `validateTeamworkLocked`
(`game/teamwork_blight_cost.go`) reads what `validateCrewCostLocked` reads:
distinct creatures, on the battlefield, the caster's, **untapped** (CR 118.3),
with a total **effective** power (`CurrentPower` after a layer refresh) of at
least N. Overshooting is legal. There is **no summoning-sickness check**:
CR 302.6 restricts a creature's own `{T}` abilities, and tapping a creature to
pay a spell's cost is not that — convoke's and crew's reading, one keyword
over. A creature named to convoke / waterbend (`TapIDs`) cannot also be named
here. The short-power refusal is `ErrInsufficientTeamwork`, crew's twin.

The taps land with the spell on the stack (`payTeamworkLocked`, one
`EventTapCard` each), and the creatures are in `CastAutoTapExclusions`, so a
Llanowar Elves named to the team is not also tapped for the spell's mana.

It is a separate list from `TapIDs`, not a second use of it. Convoke's list
pays MANA and is bounded by the cost; teamwork's pays a power threshold and has
no mana effect at all. Folding them would make "I tapped this to pay {1}" and "I
tapped this for teamwork" indistinguishable.

### Decision 12 — blight is the counter-placement cost aimed at a chosen creature: `AdditionalCost.Blight`

`AdditionalCost.Blight int` is N. The caster names ONE creature they control
on `CastSpellParams.BlightIDs` (`cast_spell.blight_ids`). A creature that
**dies** of the counters is a legal choice and still pays — CR 701.68b refuses
the blight only when the counters cannot be *put* — and it dies at the cast's
closing state-based check with the spell on the stack.

**The counters go through the CR 614 counter window**, marked
`ReplacementEvent.CounterFromCost`, and settle without pausing (the
`mustSettleNow` posture every cost-shaped payment takes: CR 601.2h pays the
costs as one step). Which replacements apply is CR 614.16:

> Some replacement effects apply "if an effect would … put one or more counters
> on a permanent." These replacement effects apply if the effect of a resolving
> spell or ability … puts a counter on a permanent …

A cost payment is not the effect of a resolving spell or ability, so
**Doubling Season does not double a blight** (it reads the mark, beside its
existing `CounterFromCombatDamage` gate). A replacement that names no effect —
Winding Constrictor's and Vizier of Remedies' "if one or more counters would be
put", Vorinclex's "if you would put" — replaces the event and **does** apply:
that is the long-standing Devoted Druid + Vizier of Remedies ruling. Hardened
Scales watches only +1/+1 counters and never sees a blight. Whatever the window
settles on, the cost is paid.

This is a deliberate difference from `AbilityCost.AddCounter` (Devoted Druid,
#789) and the loyalty cost, which write their counters with
`applyCounterLocked` and so skip the window entirely. Their comments cite
CR 614.16 for Doubling Season, which is right, but skipping the window also
skips the replacements that CR 614.16 does not exclude, which the Druid +
Vizier ruling says apply. The blight does not repeat that, and the existing
two are left as they are here (see "What this does NOT decide").

### Decision 13 — both are optional, single, alone, and keyed

`effects.Teamwork(n)` and `effects.OptionalBlight(n)` are the only
constructors; `checkTeamworkBlight` refuses at boot: either component in the
mandatory slot, a wrong key (the resolution reads `TeamworkKey` /
`BlightKey`), a repeat, a component mixed with mana / discard / sacrifice / a
gift, two of either on one card, and teamwork beside convoke. The reads are
`ctx.UsedTeamwork()` (CR 702.194b) and `ctx.BlightPaid()`; once #1655's
`ModeConditionOnAnnouncement` is on develop, "choose both instead" is
`InsteadIf(2, UsedTeamwork)` / `InsteadIf(2, BlightPaid)`.

### Decision 14 — one walk each for the view, the enumerator and the validator

`Game.TeamworkOptionsForEffect` / `TeamworkPayableForEffect` and
`Game.BlightOptionsForEffect` are the candidate walks (#544). The hand card's
`optional_costs[i]` carries `teamwork` + `teamwork_options` (present-and-empty
when the untapped creatures' positive powers do not reach N) and `blight` +
`blight_options`. The enumerator makes ONE payment per announced set, never a
subset search: teamwork reuses `crewPayment` (greedy, biggest power first), and
blight goes on a creature that survives the counters if there is one, least
power first. A set it cannot pay is not announced, and the payment is checked
for affordability with those creatures excluded from the auto-tap plan. The
auto-tap preview reads `teamwork_ids` / `blight_ids` off its query string for
the same exclusion.

### What this does NOT decide

- **Mandatory and variable blight** — "blight 2 or pay {1}" (Wild Unraveling,
  Bogslither's Embrace) is a choice between two costs, and "blight X" (Soul
  Immolation) is a variable count bounded by toughness. Neither is this
  component.
- **Blight as an activated ability's cost or as an effect** — Dawnhand
  Dissident's "{T}, Blight 1:", the "you may blight 1. If you do" triggers.
  `AbilityCost` has no blight slot; the ADR 0021 rule applies.
- **"Becomes tapped to pay a teamwork cost"** (Agent Maria Hill) and "whenever
  you cast a spell using teamwork" (Virtual Assistant) — no event names the
  cost a tap paid.
- **The blighted creature** (CR 701.68c) — no card built here reads it, so it
  is not recorded.
- **Devoted Druid and the loyalty cost** keep `applyCounterLocked`. Moving them
  onto the window with `CounterFromCost` would fix Vizier / Winding Constrictor
  there too, and is its own change.

## Amendment (2026-09-28, [#1710](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1710)): Devoted Druid and the loyalty cost join the window too

**Sprint:** S44 — Mana and cost components. Tracker [#887](https://github.com/krakenhavoc/cmd_and_ctrl/issues/887).

The #1703 amendment above left one line of unfinished business: Devoted
Druid's "put a -1/-1 counter on this creature" cost (`payCounterAddLocked`,
`server/internal/game/counter_cost.go`) and a planeswalker's loyalty cost
(`server/internal/game/activated.go`'s catalogued path and
`mutations.go`'s `ActivateLoyalty` sandbox verb) both wrote the counter-map
mutation directly, bypassing the CR 614 window entirely. This was right
about Doubling Season — a cost is not the effect of a resolving spell or
ability (CR 614.16), so Doubling Season genuinely does nothing to either —
but wrong to conclude from that, that *no* replacement applies. A
replacement that names no effect replaces the EVENT, cost or not, and three
real cards depend on exactly that:

- **Vizier of Remedies + Devoted Druid** is the long-standing infinite-mana
  combo: "If one or more -1/-1 counters would be put on a creature you
  control, that many -1/-1 counters minus one are put on it instead" reduces
  the Druid's one counter to zero, so the untap ability costs nothing and
  can be activated indefinitely.
- **Winding Constrictor** on the Druid's cost: "If one or more counters
  would be put on an artifact or creature you control, that many plus one
  … are put on that permanent instead" names no effect and no counter kind,
  so it adds one to the Druid's -1/-1 placement the same as it would to any
  other.
- **Vorinclex, Monstrous Raider** on a +loyalty cost: "If you would put one
  or more counters on a permanent or player, put twice that many … instead"
  doubles a `+1` loyalty ability to `+2`.

### The loyalty ruling, checked

The task that opened this amendment asked explicitly to confirm, rather than
assume, that a loyalty cost's counters are not doubled by an effect-scoped
replacement — because "loyalty abilities are activated abilities whose cost
happens to be counters" is exactly the same shape as Devoted Druid's cost,
and it would be easy to get backwards. The Gatherer ruling on Doubling
Season settles it directly:

> If you activate an ability whose cost has you put loyalty counters on a
> planeswalker, the number you put on isn't doubled because those counters
> are put on as a cost, not as an effect. Planeswalkers will, however, enter
> the battlefield with double the normal number of loyalty counters, since
> that placement is an effect (the printed starting loyalty, stamped by the
> CR 613/ADR 0032 entry rule) rather than a cost.

(Gatherer, Doubling Season rulings; summarised via [tappedout.net's Doubling
Season and planeswalkers
Q&A](https://tappedout.net/mtg-questions/does-doubling-season-second-ability-work-for-planeswalkers-as-well/),
which quotes the same ruling.) This is the asymmetry ADR 0032 already builds
on the OTHER side — starting loyalty is stamped by the engine's own entry
rule, not by a catalog effect, and it goes through the ordinary counter
pipeline already, unaffected by this amendment — and it is now symmetric
with Devoted Druid's cost on this side too: **a loyalty ability's cost is a
cost, full stop, whether the counters are going up or down.** Doubling
Season does not touch a `+1` ability's counter, exactly as it does not touch
the Druid's -1/-1. A replacement that names no effect (Vorinclex) still
does, exactly as it still does for the Druid.

The Devoted Druid + Vizier of Remedies interaction needed no new research —
it is one of the best-known combo rulings in Modern — but is worth restating
in engine terms: the Druid's mana ability itself is untouched (Vizier says
nothing about mana), and the untap ability still goes on the stack as
printed (CR 602.2a); what changes is only what the untap ability's OWN cost
settles on once paid.

### Decision 15 — one helper, `payCostCounterLocked`, replaces two direct writes

`server/internal/game/counter_cost.go` gains `payCostCounterLocked(playerID,
cardID uuid.UUID, name string, delta int) (int, error)` — `blightLocked`'s
pattern (`teamwork_blight_cost.go`) generalised off the blight-specific
call, since both are "a cost places counters through the window, marked
`CounterFromCost`, settled now because a cost cannot pause (CR 601.2h /
602.2b)":

```go
func (g *Game) payCostCounterLocked(playerID, cardID uuid.UUID, name string, delta int) (int, error) {
	if delta == 0 {
		return 0, nil
	}
	return g.addCounterMustSettleNowLocked(&ReplacementEvent{
		Kind:            RepEventCounter,
		CounterTarget:   cardID,
		CounterName:     name,
		CounterDelta:    delta,
		CounterPlacer:   playerID,
		CounterFromCost: true,
	})
}
```

Three call sites move onto it:

- `payCounterAddLocked` (Devoted Druid's `AbilityCost.AddCounter`,
  `counter_cost.go`) — now returns `(int, error)`, the delta that actually
  landed, instead of assuming the printed `N`.
- The loyalty component of `payAbilityCostLocked`
  (`activated.go`, the catalogued CR 602 path).
- `ActivateLoyalty` (`mutations.go`, the sandbox manual-loyalty verb for the
  planeswalkers with no catalog entry). This one is not named in the issue
  body, which cites only the catalogued path, but it pays the identical
  cost with the identical (now-stale) reasoning in its own comment, and
  Vorinclex's card text does not care which verb a table used to activate a
  walker's ability. Leaving it on the old path would have made the fix
  depend on whether a planeswalker happened to be catalogued, which is not
  a distinction CR 606 or any of the three cards above draws.

**`playerID` rides onto `CounterPlacer`.** In every caller today the payer
is also the target's controller (you can only add a counter to your own
creature this way, and only a planeswalker's controller may activate its
loyalty ability, CR 606.3), so this makes no observable difference against
Vorinclex's existing fallback-to-controller reading
(`counterPlacerOrFallback`, `vorinclex_monstrous_raider.go`) — but it is the
CR 120.3d fact, it is the precedent `blightLocked` already set, and it costs
nothing to state explicitly rather than leave to a fallback.

**A negative delta (a "-3" loyalty ability) is unaffected.** Every
registered counter-placement replacement gates on `CounterDelta > 0`
(CR 614.1 / CR 122.6: "would be put" is a placement, not a removal), so a
minus ability's counters pass through the window and settle exactly as
printed — the window is opened, but nothing in it has anything to say about
a removal.

**The cost is paid whatever the window settles on.** `payCostCounterLocked`
returns the settled amount rather than an error when a replacement reduces
it to zero; `PaidCost.CountersAdded` now records what actually landed
(0 under Vizier, 2 under Winding Constrictor, 1 with nothing in play — see
`paid_cost.go`) instead of the printed `N`, matching `CountersRemoved` and
`Sacrificed`'s existing "record the fact, not the cost line" convention. The
ability itself — the untap, the `+1`/`-3` effect — resolves regardless,
because CR 118.3 was already checked before anything was spent
(`canPlaceCounterLocked`), and reducing a placement to nothing is not the
same as being unable to make it.

### What this closes and what it still doesn't decide

Closed: Devoted Druid's cost and both loyalty paths (catalogued and
sandbox) now see every counter-placement replacement that CR 614.16 does
not name, matching `blightLocked`'s #1703 behaviour exactly. `docs/engine-seams.md`'s
row for this gap (if any) should be updated or closed alongside.

Still open, and out of scope here for the same reasons #1703 gave:

- **A "counters can't be put on…" prohibition** (Solemnity, Melira) — still
  has no plug-in point beyond `canPlaceCounterLocked`'s stated single
  answer (not on the battlefield / not controlled).
- **The blighted creature, mandatory/variable blight, blight as an
  activated ability's cost** — #1703's own deferrals, untouched here.
- **A `Card.PaidLoyaltyDelta`-style provenance field** — no card built so
  far reads "how much loyalty did this activation actually add", so
  `PaidCost` grows no new field for it; `CountersAdded` already exists and
  needed only to start telling the truth.

## Note (2026-09-30, [#1732](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1732)): the plan's mandatory entry may be a chosen branch

[ADR 0100](0100-delve-either-or-and-variable-sacrifice-costs.md) sub-PR 3 adds
either/or additional costs. Two things here change shape, and nothing here
changes meaning:

- **§3's helper is plan-wide.** `AddOptionalCostMana` is replaced by
  `game.AdditionalCostMana(cost, mandatory, optional, chosen)`, which sums the
  mana of the whole `castCostPayments` plan — the chosen either/or branch's
  "pay {5}" and each announced optional payment — at the same CR 601.2f point.
  `printedCostLocked` is still its one caller, so the cast path, the preview
  and the enumerator still share one price.
- **§4's plan takes the announced branch as its mandatory entry.**
  `game.ChosenAdditionalCost` turns the card's cost and the announced
  `CostBranch` into the cost the plan pays, so the validator and the payer
  never learn that the card offered a choice.
- **The blight deferral above is half answered.** A MANDATORY blight exists as
  an either/or branch ("blight 2 or pay {1}", Wild Unraveling). A variable
  blight and blight as an activated ability's cost are still out.

## Note (2026-09-30, [#1732](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1732)): a variable sacrifice on a cast

The #1213 amendment gave an activated ability a variable sacrifice count and
kept casts out, because the plan's flat `sacrifice_ids` list gave a clause
with no printed width no way to be told apart from the next clause's payment.
[ADR 0100](0100-delve-either-or-and-variable-sacrifice-costs.md) sub-PR 4
answers that with a rule rather than a wire shape: **a cast's plan may hold at
most one variable sacrifice clause, and if it holds one, no other entry may
sacrifice.** `effects.Register` enforces it across the mandatory slot, the
either/or branches and `OptionalCosts`, and the variable clause — only ever
the mandatory one — takes the whole list. §4's plan, validator and payer are
otherwise unchanged. The #1213 guard ("a cost that can be paid with nothing is
free") still holds for abilities; on a cast, "sacrifice any number of" prints
zero as a legal count. Neither variable shape may sit in an optional cost:
no printed kicker or buyback has one.

## Amendment (2026-10-05, [#2153](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2153)): two kicker costs on one card

**Sprint:** S58 — Deck requests, October batch. Found landing Urborg Lhurgoyf
([#2100](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2100)).

> **702.33b** The phrase "Kicker [cost 1] and/or [cost 2]" means the same thing
> as "Kicker [cost 1]" and "Kicker [cost 2]."
>
> **702.33d** … If a spell has two kicker costs or has multikicker, it may be
> kicked multiple times.
>
> **702.33f** Objects with more than one kicker cost may also have abilities
> that each correspond to a specific kicker cost. They contain the phrases "if
> it was kicked with its [A] kicker" and "if it was kicked with its [B]
> kicker," where A and B are the first and second kicker costs listed on the
> card, respectively.

§1 made `Key` unique per card, so "Kicker {U} and/or {B}" could not be declared
as printed. Urborg Lhurgoyf worked around it with a `Multikicker("{B}", 1)`
relabelled "Kicker {B}" — right in behaviour, wrong in what it claimed to be,
and the roadmap's multikicker probe counted it.

### Decision 16 — the two kickers share `KickerKey`; the mana tells them apart

A card with two kicker costs declares **two entries keyed `KickerKey`**, in
printed order: `effects.Kickers("{U}", "{B}")` is exactly `Kicker("{U}"),
Kicker("{B}")`, which is CR 702.33b read literally. `Register` allows
`KickerKey` — and only `KickerKey` — to appear twice, and refuses a third
kicker or two kickers that do not each carry a different mana cost.

Nothing about payment changes, because nothing about payment ever read the
key: the announcement names indices (§2), each entry is a once-only cost, so
either, both or neither may be claimed, and the plan (§4), the price (§3), the
view, the client's toggles and the paid record all work per index already.
What the key is FOR is the readers, and sharing it gives them the right answers
for free: `KickedTimesPaid`, `ctx.KickedTimes`, `ctx.WasKicked`,
`ModeCountQuery.Kicked` and `CountersPerKick` all count indices whose key is
kicker, so both paid is "kicked twice" (CR 702.33d, Archangel of Wrath) with
no reader learning anything new.

The one new question is CR 702.33f's. `game.KickedWithPaid(card, paid, cost)`
finds the kicker whose `ManaCost` is `cost` and asks whether its index was
paid; `game.CardKickedWith` asks it of a permanent's carried record (CR
400.7d), `ctx.KickedWith` of a resolving spell, and `effects.ThisKickedWith`
is the intervening-if condition (CR 603.4) for a permanent's own enters
trigger. It is keyed by the printed cost because the oracle text names it that
way, and `Register`'s distinct-mana rule is what makes the cost always name one
kicker.

**Rejected: distinct keys per kicker** ("kicker", "kicker:{B}"). Every
existing reader compares `Key == KickerKey`; each would have had to learn the
family, and any one that did not would silently count a doubly kicked card as
kicked once — the stronger-than-printed failure turned into a weaker one, in a
place no test was looking. The wire `key` would also have grown new values.

**Rejected: a `Spec.KickerCosts` list.** A second slot for something
`OptionalCosts` already holds, with its own expansion into the index space the
announcement names. Two places to look for one card's kicker is exactly what §1
avoided by putting `Optional` on the existing component.

**Bots.** §9's "pay exactly ONE optional cost" gains one exception: on a card
with two kicker costs the enumerator also offers both together, one extra
announcement, priced and affordability-checked like any other. Other pairs of
different optional costs are still not enumerated.

**Wire.** None. `optional_costs` already carried one offer per index; two of
them now share `key: "kicker"`, which no client read for anything but a label
fallback.

**Copies.** Unchanged and now pinned: a CR 707.10 copy keeps the paid indices,
so a copy of a spell kicked with its second kicker reads "kicked with its [B]
kicker" and not [A], and a Double Major token of a permanent spell carries the
same record onto the battlefield.

## Amendment (2026-10-13, [#3232](https://github.com/krakenhavoc/cmd_and_ctrl/issues/3232)): a kicker whose cost is {X}, with a floor

"Kicker {X}" (Verdeloth the Ancient, Emblazoned Golem), "Kicker {X}{2}" (Kangee, Aerie Keeper) and "Kicker {X}. X can't
be 0." (Thieving Skydiver) are kickers whose mana half carries an {X}. Most of the machinery was already right:
`AdditionalCostMana` appends the kicker's `{X}` slots to the total at CR 601.2f, the pool multiplies the one announced
`XValue` into every slot, `Card.CastX()` carries it onto the permanent for an enters trigger (CR 107.3m), and CR 107.3b's
free-cast lock reads the PRINTED cost, which has no {X} here. Three things were missing, all about the announcement.

**1. A floor.** `AdditionalCost.MinX` is "X can't be 0" attached to the kicker (`effects.KickerX("{X}", 1)`; zero is no
floor). `OptionalCostsXFloor(optional, chosen)` is the largest `MinX` among the costs the caster chose, and the announce
gate in `castSpellLocked` refuses a cast under it with `ErrInvalidParam`, beside the other X checks (after the optional
choice is known to be in range, before targets). The floor is a property of the clause and not the card, for the reason
`AbilityCost.MinX` is on the cost: the printed sentence is attached to the kicker.

**2. An X only when kicked.** The {X} is the kicker's, so a caster who does not kick has no {X} in the cost they pay.
`validateOptionalCostX` refuses a non-zero X when the card offers an {X} optional cost, none is chosen, and nothing else
prices X (the printed or claimed cost has no {X}; no "pay X life", "blight X" or waterbend {X}). Without it an unkicked
announcement of X=5 would be recorded on the stack item and `Card.CastX` would carry a number nothing paid for.

**3. The readers that must agree.** The bot enumerator's X floor is `enumeratedXFloor(key, OptionalCostsXFloor(optional,
chosen))` for the expansion that pays the kicker, so a kicked move is never offered under it and is not offered at all
when X=1 is unaffordable; the unkicked expansion prices no {X} and announces none. The view stamps the floor on the offer
as `optional_costs[].x_min` (omitted at 0). The client asks for X once the kicker is among the chosen optional costs
(`hasXCost(card, altCost, optionalCosts)`), and the X picker opens at `optionalCostXFloor`.

`Register` refuses a negative `MinX`, a `MinX` on a cost whose mana has no {X}, and an {X} optional cost that repeats
(X is one announced number, so a multikicker cannot carry it).

Back-out: drop the `MinX` check in `castSpellLocked` and a kicked Thieving Skydiver at X=0 is accepted
(`TestThievingSkydiverKickedWithXZeroIsRefused`); drop `validateOptionalCostX`'s second rule and an unkicked X=2 is
accepted (`TestThievingSkydiverUnkickedChargesNoXAndHasNoTrigger`); drop the enumerator's floor and a kicked X=0 move is
offered and the dispatcher refuses it (`TestKickedSkydiverIsNeverOfferedAtXZero`); drop `x_min` and the view test fails.

Not covered: Emblazoned Golem also prints "Spend only colored mana on X. No more than one mana of each color may be spent
this way" (a distinct-colours cap with no shape, [ADR 0040](0040-mana-pipeline.md)), so it stays out.

Tests: `cards/effects/kicker_x_test.go`, `legal/kicker_x_test.go`, `protocol/optional_cost_x_min_view_test.go`,
`client/src/lib/kickerX.test.ts`.

## Amendment 2026-10-13: optional costs a permanent grants, and casualty (#3245)

Silverquill, the Disputant: "Each instant and sorcery spell you cast has casualty 1." Casualty (CR 702.153a) is an
optional sacrifice cost plus "when you cast this spell, if a casualty cost was paid for it, copy it". Here the cost comes
from a PERMANENT, not from the card, and the permanent may be the creature sacrificed to pay it.

**Decision.**

1. **A granted optional cost.** `CardDef.GrantedOptionalCosts []GrantedOptionalCost` (`Spells` filter, `Cost`, `Label`),
   built card-side with `effects.SpellsYouCastHave(label, spells, cost)`. `Game.OptionalCostsForCastLocked(caster,
   card)` is the card's own list followed by one entry per key granted by a permanent the caster controls, each marked
   `AdditionalCost.Granted`. Every CAST-TIME reader uses it: the enumerator (`legal/cast.go`), the cast view
   (`protocol.viewOfOptionalCosts`, which now takes the list), and `castSpellLocked`'s validation, targets and payment
   plan and `printedCostLocked`'s pricing. The announcement's index space is "printed, then granted", the same list
   everywhere. One grant per key; two Silverquills give one casualty cost.
2. **The record is keyed.** A paid granted cost is filed on `PaidCost.GrantedOptional []string` by its Key
   (`paidWithOptionalCosts`) and kept out of `PaidCost.OptionalCosts`, whose indices every RESOLUTION reader resolves
   against the card's own list. Kicker, buyback, mode counts and target swaps read exactly what they did before, and a
   grant whose source has since left still reads as paid. `GrantedOptionalTimesPaid(paid, key)` reads it.
3. **Casualty is the engine's.** `game.CasualtyKey` is the cost's key; `effects.Casualty(n)` is the cost (sacrifice a
   creature with power N or greater). The trigger is an engine keyword trigger like prowess (`game/casualty.go`): fired
   from `harvestCastFromStack` on the spell's own EventCast when the record shows casualty paid (by index or by key), one
   copy per payment, copied from last-known information with new targets offered, under the registered body
   `casualty/copy`. It belongs to the spell, so Silverquill sacrificed to pay its own grant still copies the spell. A
   card printing "Casualty N" declares only `OptionalCosts: []game.AdditionalCost{Casualty(N)}`.

**Not covered.** A granted cost that changes a spell's TARGETS or MODES (a granted gift or kicker with `WhenPaid`) would
need the resolution readers to see it; none exists. Convoke and other tap costs are not optional costs, so "spells you
cast from exile have convoke" (Hoarding Broodlord, Dazzling Theater) stays open.

**Snapshot impact.** `PaidCost.GrantedOptional` is additive (`grantedOptional`, omitted when empty). The body key
`casualty/copy` joins the effect-key ledger.

**Back-out.** Read the card's own list in `castSpellLocked` and the casualty cast is refused
(`TestSilverquillGivesAnInstantCasualtyAndCopiesIt`); fire the copy off the board instead of the record and
`TestSilverquillCanPayItsOwnCasualty` fails; drop the grant from the enumerator and `TestSilverquillCasualtyIsEnumerated`
fails.

Tests: `cards/effects/silverquill_test.go`.

## Amendment 2026-10-14: convoke a permanent grants (#2137, #3245)

Hoarding Broodlord: "Spells you cast from exile have convoke." Dazzling Theater: "Creature spells you cast have convoke."
Convoke is not an optional cost but a tap cost (`CardDef.TapCost`, S22), so it gets its own grant beside the one above.

**Decision.**

1. **`CardDef.GrantedTapCosts []GrantedTapCost`** (`Spells(g, caster, card, from ZoneKind)`, `Cost`, `Label`,
   `ActiveWhen`), built with `effects.SpellsYouCastHaveConvoke(label, filter)` and the `FromZone` / `SpellIs` filters. A
   Room door takes it as `Door.GrantedTapCosts` and gates it on the door (CR 709.5).
2. **`Game.TapPermanentsCostForCastLocked(caster, card, from)`** is the card's own tap cost when it has one, otherwise the
   first grant from a permanent the caster controls whose gate holds and whose filter accepts the card and the zone it is
   cast from. Two instances of convoke are redundant (CR 702.51b), and a card's own different tap cost (waterbend) wins.
   Every cast-time reader asks it: the optional-cost X check, the tap budget, `costAfterTapsLocked` (now given the
   caster), the convoked record and the cast view's `tap_cost`. The zone is `castZoneFromWire(params.FromZone)`.

**Not covered.** The move enumerator still never offers convoke taps (unchanged; it prices the printed cost).

**Snapshot impact.** None: the grant is catalog data and the payment records it already wrote.

Tests: `cards/effects/convoke_grant_test.go`.

## Amendment 2026-10-15: improvise, and giving it to the next spell (#3654)

Improvise (CR 702.126) is the same tap-permanents cost as convoke over artifacts: `effects.Improvise()` (key
`improvise`, pool "an untapped artifact you control", no colour clause), so a tapped artifact pays generic mana only and
the tap budget is the spell's generic alone (`tapPermanentsBudget`). A card prints it as `Spec.TapCost` (Kappa Cannoneer).

"The next spell you cast this turn has improvise" (Archway of Innovation) is `NextSpellPromise.Improvise`, a one-use
promise on the caster that lapses at end of turn. `TapPermanentsCostForCastLocked` offers `game.ImproviseTapCost` (wired
by the effects package at init) to the caster's next matching spell, ahead of the permanents' grants, so validation,
pricing and the cast view agree. The next spell cast spends the promise whether or not it improvised.

**Not covered.** As for convoke, the move enumerator never offers improvise taps; it prices the printed cost.

**Snapshot impact.** One new omitempty field on the promise payload (`improvise`); older snapshots read as false.

Tests: `cards/effects/improvise_test.go`.

**Native improvise cards (#3654).** The twenty-odd cards that print improvise declare `TapCost: Improvise()` and share the payment
code above; `effects.SpellsYouCastHaveImprovise` (beside the convoke grant) is the permanent's "noncreature spells you cast have
improvise" (Ironheart, Clever Champion). Tests: `cards/effects/improvise_cards_test.go`.


## Amendment 2026-10-19: an optional waterbend (#3999)

Secret of Bloodbending: "As an additional cost to cast this spell, you may
waterbend {10}." A waterbend cost (CR 701.67) was a mandatory tap cost on a
spell (`Spec.TapCost`, Waterbender's Restoration) or an ability's cost; an
optional one had no shape.

**The shape.** `AdditionalCost.Waterbend`, the tap clause
(`effects.Waterbend`), on an optional cost keyed `waterbend`
(`game.WaterbendKey`) whose `ManaCost` is the clause's own {N}. Built with
`effects.OptionalWaterbend("{10}")`. Chosen, the {N} joins the total at
CR 601.2f like a kicker's mana, so the modifiers, the auto-tapper, the
preview and the enumerator already price it.

**The taps.** A cast carries one tap cost and one `tap_ids` list.
`tapCostForCastParamsLocked` returns a chosen optional waterbend as that
tap cost, marked `InCost` as Hama's waterbend alternative cost is (#3989):
its {N} is already in the total, so each tapped artifact or creature pays
{1} of it, never the printed cost beside it (CR 701.67b), and the budget
is the waterbend's generic capped at what the modifiers leave. Unchosen,
the cast has no tap cost and a `tap_ids` is refused like any stray one.

**Register refuses** a waterbend clause in the mandatory slot or on an
either/or branch, one built by hand (another key, a mana cost that is not
the clause's, any other component, a repeat, an X), two on one card, one
beside a card's own tap cost, and an optional cost keyed `waterbend`
without a clause.

**Wire and client.** `OptionalCostView.tap_cost` is the offer's picker
(`TapCostView`, sized at {N}). The client's `tapCostFor(card, choices)` is
the card's own `tap_cost` or the chosen offer's, so the board opens its tap
picker for a chosen waterbend and sends the picks as `tap_ids`.

**Not covered.** As for convoke, the move enumerator offers the optional
cost but never offers taps for it; it prices the {N} as mana.

**Snapshot impact.** None: the choice is the existing optional-cost index,
and the clause is catalog data.

Tests: `cards/effects/secret_of_bloodbending_test.go`,
`cards/effects/the_dominion_bracelet_test.go` (the refusals),
`protocol/combat_control_view_test.go`, `client/src/lib/tapCost.test.ts`.

## Amendment 2026-10-19: a cast that owes more than one tap cost (#4177, #4172)

A cast used to carry ONE tap cost (`tapCostForCastParamsLocked`), so a spell cast for a waterbend cost (Hama, the Bloodbender's
permission, #3989) lost any convoke or improvise it had, its own, a permanent's grant (Hoarding Broodlord) or an improvise
promise (Archway of Innovation), and Waterbender's Restoration cast that way dropped its own `waterbend {X}`. A Hama cast of a
convoke spell could not pay a tax with a creature.

**The shape.** `TapPermanentsCost.Also` chains the other tap costs the same cast owes, as `TapCostRef` values (a key, a
waterbend's `{N}`, whether it is in the cost), not as costs: a cost holds a closure, and a field of its own type would be a
second route from `Game` to one (the closure ratchet). `tapCostFromRef` rebuilds each link with the constructor the catalog
used (`Convoke()`, `Improvise()`, `Waterbend(extra)`; `game.ConvokeTapCost`, `ImproviseTapCost` and `WaterbendTapCost` are
installed at init). `WithAlso` builds a chain as a new value and drops a second convoke or improvise (CR 702.51b).
`TapPermanentsCostForGrantLocked` chains the grant's waterbend (marked `InCost`) with the card's own or granted tap cost, and
`tapCostForCastParamsLocked` chains a chosen optional waterbend (#3999) in front of whatever else the cast owes.

**The wire is unchanged.** A cast still names one list of tapped permanents (`tap_ids`). The engine shares it between the
chained costs (`splitTapPayersLocked`): costs are served in order; each takes the permanents only it can use first, then the
ones the later costs want least (fewer colours first when a later cost is convoke), and only those that still reduce what it
owes; a tap that pays for nothing under any cost is refused. A waterbend's taps pay only its own `{N}` (CR 701.67b); convoke and
improvise pay any part of the total cost, a tax for instance (CR 702.51a, 702.126a). The same split prices the cast
(`tapPermanentsAdjustedLocked`), validates it (`tapChainPaysLocked`, with `tapChainBudget` bounding the list) and records who
convoked (`tapConvokersForCastLocked`, #3172).

**View.** `TapCostView.label` joins the labels ("Waterbend {3} + Convoke"), its options are the permanents any link accepts and
its `max` is the sum of the links' budgets: an affordance, as before; the server re-derives the real budget.

**Not covered.** The move enumerator still offers no taps for a tap cost (as for convoke). Two different convoke-like grants on
one spell are still one (`TapPermanentsCostForCastLocked` returns the first).

**Snapshot impact.** None: a tap cost is never stored.

Tests: `cards/effects/hama_chain_test.go`, `game/tap_cost_chain_test.go`. Back-out: return the grant's waterbend without
`WithAlso` in `TapPermanentsCostForGrantLocked` and five of the Hama chain tests fail.

## Amendment (2026-10-23, #1997): a second card name, and a cast and land-play ban by name

§8 left "can't cast for a chosen card name" out because there was no card-name prompt. #1210 built that prompt, and Null Chamber now uses it twice: "you and an opponent each choose a card name other than a basic land card name. Spells with the chosen names can't be cast and lands with the chosen names can't be played." `CardNamePrompt.SecondName` stores the opponent's answer as `Card.ChosenSecondName`. `CardNamePrompt.NotBasicLandName` refuses a basic land card's name (CR 201.4a). The ban is an ordinary catalog `CastRestriction` and `LandPlayRestriction` that reads both names live (`game.ChosenNamesOn`) and compares the face being cast or played (`game.SpellOrLandHasName`, CR 709.3b, 712.11c). The gate itself is unchanged. [ADR 0109](0109-rule-gates-land-types-mana-and-cost-components.md)'s amendment of 2026-10-23, second part, has the detail.

## Amendment 2026-10-30: an optional behold (#4642)

Hulk's Thunderclap and Hyperion's Atomic Vision: "As an additional cost to
cast this spell, you may behold a Gamma creature / a Hero", read back as "if
this spell's additional cost was paid" / "if a Hero was beheld". Behold
(CR 701.4a) was only a branch of a mandatory either/or cost (ADR 0100's
2026-10-07 amendment); `Register` refused it anywhere else.

**The shape.** `AdditionalCost.Reveal` (a `RevealCost` with `Behold` set) on
an optional cost keyed `behold` (`game.BeholdKey`), built with
`effects.OptionalBehold("a", "Hero")`. Nothing new in the engine's cast path:
the plan already walks every entry for its reveal component, so a taken offer
is validated by `validateRevealLocked` (exactly one card, from
`RevealCostOptionsForEffect`: a matching card in the caster's hand, or a
matching permanent they control) and paid by `payRevealLocked` (a hand card is
revealed to the table with the spell on the stack, a permanent is not). The
caster names the card on the existing `reveal_ids`.

**Reading it.** The announcement is the record: `PaidCost.OptionalCosts`
holds the offer's index like any kicker, so snapshots, undo and a CR 707.10
copy already carry it. `ctx.WasBeheld()` (`OptionalCostTimes(BeholdKey) > 0`)
is the read. It is deliberately not a look at the chosen card: CR 701.4b says
"if a [quality] was beheld" is true whatever the card has become by
resolution, and the engine does not store which card was chosen.

**The target that exists only when paid.** Thunderclap's third target is
`WhenPaid(OptionalBehold(...), clause)`, Falling Timber's shape: the paid cast
is announced against the printed two clauses plus the extra one (CR 601.2c),
and an unpaid cast cannot name it.

**Register refuses** an optional reveal under any key but `behold`, a malformed
behold (no reveal, not a behold, no creature type, a colour quality, a repeat,
mana or any other component beside it), two optional beholds on one card and
one beside a mandatory reveal / behold branch (a cast has one `reveal_ids`).

**Wire and client.** `OptionalCostView` gained `reveal`, `behold` and
`reveal_options` (additive), the same fields and the same engine walk as
`AdditionalCostView`'s; present-and-empty `reveal_options` means nothing to
behold and the offer is greyed (`optionalCostPayOptions`). Ticking the offer
opens the board's existing one-card reveal prompt (`castRevealCost` reads a
chosen optional offer as well as a chosen branch).

**The bot.** `revealPayment` takes the announced optional costs too: the
beholding form of a card is one more announced set, offered only to a seat with
a card to name, and it names the same card the branch form does (a permanent
before a hand card). The plain form is always walked on its own.

**Snapshot impact.** None: no new persisted field.

Tests: `cards/effects/optional_behold_test.go`, `legal/optional_behold_test.go`,
`protocol/optional_behold_view_test.go`, `client/src/lib/revealCost.test.ts`.

## Amendment 2026-11-30: a granted "pay any amount of mana" whose payments become counters (#5574, #5458)

Chorus of the Conclave: "As an additional cost to cast creature spells, you
may pay any amount of mana. If you do, that creature enters with that many
additional +1/+1 counters on it."

**The cost is a granted multikicker of {1}.** `effects.PayAnyAmountForCountersOnCreatureSpells`
is a `GrantedOptionalCost` (the 2026-10-13 amendment) over creature spells whose
cost is `ManaCost: "{1}"` with `Repeat: 99`, keyed `granted-any-amount-counters`
(`game.GrantedAnyAmountCountersKey`, an on-disk identity). "Any amount of mana"
N is announced as N payments (CR 601.2b) and joins the total as {N} generic at
CR 601.2f, so any mana pays it, and zero payments is declining it (CR 107.1c).
No new announcement field: the stepper, the validator, the pricing, the
auto-tapper and the bot's repeat enumeration are the multikicker's. The cap of
99 is the engine's, as `effects.Multikicker`'s is: an announcement must be
finite.

**The counters are an entry replacement read off the payment record.**
`game.grantedEntryCountersLocked` (granted_entry_counters.go), called from
`applyCastEntryCountersLocked` beside the spend riders and the next-spell
promises, adds one counter of the listed kind per entry of the resolving
spell's `PaidCost.GrantedOptional` whose key is in the table
`grantedOptionalEntryCounters` (CR 614.1c). It reads the spell, not the grantor,
so the counters arrive though Chorus has left the battlefield. A CR 707.10 copy
is not "that creature" the caster cast and gets none (its record keeps only the
keys with a granted entry trigger). The table is package data, not a route from
`Game`.

**Snapshot impact.** None: `PaidCost.GrantedOptional` already carries the key.

## Amendment 2026-11-30: two repeatable optional costs, and a target count from every payment (#5634, #5458)

Primitive Justice: "As an additional cost to cast this spell, you may pay
{1}{R} and/or {1}{G} any number of times. Destroy target artifact. For each
additional {1}{R} you paid, destroy another target artifact. For each
additional {1}{G} you paid, destroy another target artifact, and you gain 1
life."

**The costs.** Two optional costs under keys of their own
(`primitive-justice/1r`, `primitive-justice/1g`, on-disk identities), each a
mana-only cost with `Repeat` 20, the multikicker cap. Neither is kicker, so
neither takes the kicker keys, and nothing new was needed to declare them: the
key-uniqueness rule (§1) already allows any number of distinct keys, the
announcement repeats each index once per payment (CR 601.2b), the validator,
pricing and auto-tapper sum them, and the client's stepper is per offer. The
bot's policy (§9) still pays one repeatable cost at a time, so it never
announces both; it is never offered a cast it cannot pay.

**The count.** `TargetSpec.CountFromOptionalPayments` is CountFromKicks's
sibling: one target plus one for each payment of any optional cost, bound in
`bindCountFromKicks` (through `TargetSpecUnderOptionalCosts`, which the
announce, the CR 608.2b re-check, the view and the enumerator all read) before
targets are chosen (CR 601.2c). The wire ships `count_from_optional_payments`
and the picker adds the length of the announced optional costs.
`effects.CountedByOptionalPayments`; Register holds it to a spell's single
card-level clause on a card with an optional cost. The life is the card's own
read of `ctx.OptionalCostTimes(key)`.

**Snapshot impact.** None: the clause is catalog data.

## Amendment 2026-12-28: a plain convoke or improvise refuses a tap that pays for nothing (#9407)

A chain of tap costs refuses a tap that pays for nothing (2026-10-19, above). A lone convoke or improvise was held to its
budget only, so four white creatures could convoke a {2}{R}{R} spell with two of them tapped for nothing. CR 702.51a taps a
creature "rather than pay" a mana, so each one pays one. The cast now runs `tapsAllPay` (`tapCostPaysLocked`) for both and
refuses the list before anything is tapped. A creature that pays half of a `{2/B}`, a `{B/P}`, or a {B} that K'rrik would
let life pay is not useless. The client reads the auto-tap preview's `taps` and greys such a creature out; `internal/legal`
builds its payments from taps that each lower the cost, so it never sends one.
