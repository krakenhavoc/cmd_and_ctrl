# Ordering target expansion by threat (#687)

`legal.Options.MaxExpansionPerSource` is spent in candidate order, so
before this the answer to "which twelve of an opponent's twenty
permanents may the bot point a removal spell at" was whatever order
`LegalTargetsForEffect` happened to walk the battlefield in — and the
table leader's best creature could simply be absent from the move
list, at which point no policy could pick it. [ADR
0033](../decisions/0033-ai-bot-seat.md) §1 promised an ordering from the
start and it was not built until now.

**It is a hook, not a scorer in `legal`.** Ranking a board is a policy
question and `legal` may not import `aiseat` (which imports it), so
the enumerator takes `Options.OrderTargets` and the seat that wants an
order supplies one: `aiseat.TargetOrderer`, an optional Policy
extension the runner asks for once per decision. A policy with no
opinion pays nothing and gets exactly the enumeration it got before.

The heuristic implements it with the SAME functions it scores
everything else with — `Weights.Threat` for a seat (the one the attack
rotation ranks opponents with) and `Weights.boardValue` for a
permanent (the one `Evaluate` adds up, so #727's attachment roles and
every restriction discount apply). There is no second scorer to drift
from the first.

Two things it deliberately does not do:

- **It does not know what the spell is**, so it cannot prefer an
  opponent's creature for a Murder and your own for a Giant Growth.
  The ordering is by IMPORTANCE — the biggest objects on the table
  survive the cap, whoever controls them — and choosing among the
  survivors stays `Decide`'s job, where the spell is known. Its only
  power is to stop a target being dropped, and dropping the board's
  biggest permanent is wrong for every spell.
- **It prices nothing off the battlefield.** A spell on the stack and
  a card in a graveyard score zero, which keeps them in the engine's
  own candidate order. Those clauses have a handful of candidates and
  the cap does not bite on them. (A card in a graveyard is priced by
  the FUEL hook above, and deliberately not by this one: what a card
  is worth to SPEND and what it is worth to TARGET are different
  questions, which is why #1013 added a second hook rather than
  widening this one.)

The sort is stable, so equal scores keep the engine's order and two
enumerations of one board produce the same move list — which is what
makes a decision log replayable.

## The bot's own seat after its opponents (#6848, S75)

With twelve or more candidates for a spell's first clause, the capped
enumeration gives each first pick exactly one later pick, the first in
`TargetOrder`'s order. Players were ranked by `Threat`, the bot's own
seat included, so when the bot led the table every Arc Trail "creature
and …" pair ended at its own face: 12 of 40 casts in round 12 hit the
caster. With `Config.OwnSeatLast` (on) `TargetOrder` ranks the bot's own
seat after every opponent, so each first pick is paired with an
opponent first; the bot's own permanents keep their place (a pump's
pick is chosen among the survivors by `Decide`). The ordering, not
`legalStepSets`, is changed: it is the policy's view of which picks
matter, and it leaves the enumerator's budget rule alone. The kill
search also drops a card's option that damages the bot's own face when
another option of the same card reaches as far without it (M4 30422's
line sent Arc Trail's 2 at its caster while "heuristic2 and heuristic3"
was offered). `heuristic-ownseatfirst` turns it off; `BaselineConfig`
leaves it off. The strength position `burn-self-1055dffc-1444-s0`
(area `targeting`) is M1 seed 30107's round-8 window replayed on
develop: the bot leads at 32 life, its move list now pairs every
creature with an opponent, and it must kill Dire Fleet Daredevil rather
than aim Arc Trail at its own creatures. A position freezes the move
list, so the enumeration itself stays guarded by
`TestArcTrailOffersACreatureAndAnOpponent`.

With `Config.BeneficialOrdersOwnFirst` (on, #7854) the order knows a clause
that helps what it picks. The enumerator sets
`legal.TargetCandidate.Beneficial` from the clause's `Beneficial` flag, for a
spell's and an activated ability's clauses, and `TargetOrder` then ranks the
bot's own permanents and its own seat before every opponent's. Rootcast
Apprenticeship ("Choose three", judged59 seed 7990307) gets one or two offers
for each selection of modes, built from the first candidate of each clause:
every offer put its counters on an opponent's Hydra Broodmaster and nearly
every Squirrel went to an opponent, so the bot chose three artifact sacrifices
from a player with no artifact. Its counters and Squirrel clauses now declare
`Beneficial`. Clauses that declare nothing, or harm, keep their order.
`BaselineConfig` leaves it off; `heuristic-without:BeneficialOrdersOwnFirst`
turns it off.

## An "up to N targets" clause's fullest set (#6716, S75)

The ordering decides which single picks survive the cap, but the walk
spends the cap on every 1-set before any 2-set, so over a busy board a
multi-target clause was offered single picks only. Lord Windgrace's −11
("Destroy up to six target nonland permanents") destroyed one permanent
in four of the games #3615's round 9 lost to the pin, where six would
have won.

With `Config.FullestTargetSets` (on) the heuristic is an
`aiseat.FullestSetsOfferer`, and the runner sets
`legal.Options.FullestTargetSets`. A clause that takes two or more
targets is then also offered, ahead of the walk, its fullest set on each
side of the table: the opponents' best-ranked candidates, as many as it
takes, and the seat's own. `Decide` prices each set as it prices any
move, so the −11 names six opposing permanents and never its own
Windgrace. The enumerator half is [ADR 0033's amendment of
2026-12-17](../decisions/0033-ai-bot-seat.md#amendment-2026-12-17-6716-an-up-to-n-targets-clause-is-offered-its-fullest-set).
`heuristic-singletargets` seats today's heuristic without it; the
measurement is in
[the measurement](../bot-measurements/6716-an-up-to-n-targets-clauses-fullest-set.md).

## A wrapper forwards what it wraps (#1060)

Both hooks are **optional Policy extensions**, found by type assertion
on the policy the runner holds — and an assertion that answers false
is indistinguishable from a policy with no opinion. No error, no log
line, no failing test: the feature simply does not happen.

That is exactly what happened. Every shipped tier is the heuristic
inside a wrapper (`rules.Filter` for `heuristic`, `model.Policy` for
`assisted` and `strong`), neither wrapper forwarded either hook, and
both orderings were dead on every seat the lobby could create — for a
month, while the pin tests went on passing against a bare
`heuristic.New()` that no seat is ever given.

The fix is one mechanism rather than two forwarding methods. A wrapper
declares **what it wraps**, once:

```go
func (f *Filter) Unwrap() aiseat.Policy { return f.Inner }
```

and every lookup goes through `aiseat.Capability[T]`, which walks that
chain outward-in and takes the **outermost** implementer. Outward-in
is the whole of the semantics, and it is right in both directions: a
wrapper that implements an extension itself means to override it
(`rules.Filter` is a `Tracer`, and Layer A's own verdict is the one
that must be reported), and one that does not means to be transparent.
An optional interface added next year is forwarded by every wrapper
without anybody editing one.

`tiers/tiers.go` holds a compile-time assertion that each layer it
assembles is an `aiseat.Unwrapper`, so adding a wrapper to a tier
without teaching it the chain is a build failure rather than a feature
that quietly stops happening. The runtime half is
`TestEveryShippedTierForwardsItsOptionalHooks`, which builds every
tier through the factory and asks it everything the runner and the
enumerator will ask it.
