# Enumerating a cast from a zone that is not the hand (#673)

A bot casts from every zone the engine would accept a cast from —
hand, the command zone, its own graveyard, exile and the top of its
own library — at every price the engine would charge. Two questions,
and the enumerator asks the engine both rather than answering either
itself:

- **May this card be cast from here?** The card's own declaration
  (`game.CastableZonesFor` — flashback, escape, Gravecrawler) or a
  granted `game.CastPermission` ([ADR 0066](../decisions/0066-granted-cast-and-play-permissions.md)
  — Snapcaster, cascade, impulse exile, warp's recast, a foretold,
  suspended or madness-discarded card). The graveyard is walked on
  every decision, because
  a card's own flashback opens it with nothing granted; exile and the
  library are walked only when something has granted a permission,
  because nothing else can open them.
- **At what price?** `game.CastOffersForLocked` is the one list: a nil
  entry for the printed mana cost when the cast path allows a claim of
  nothing, plus every alternative cost claimable from that zone, in
  announce precedence and already filtered through
  `AlternativeCostPayableLocked`, the predicate the client's picker is
  filtered with too. One move per entry, so a flashed-back Faithless
  Looting and a
  hard-cast one are separate moves at separate prices — the same rule
  the optional costs follow. The enumerator walks it as
  `game.CastOfferGrantsForLocked` (#5081), which pairs each entry with
  the permission a cast claiming it is made under, and prices, times and
  holds each move to a per-type budget under that one: beside Muldrotha,
  Green Goblin's granted mayhem is cast under Goblin Formula and spends
  none of Muldrotha's types, whichever of the two came first.

A third question the same walk answers, and the reason an adventure
needed no code here: WHICH FACE. `Card.CastableFaces` offers both
halves of an adventure (CR 715.3) and of a modal DFC, and a grant that
names faces NARROWS the choice to exactly those (CR 715.4's "cast the
creature from exile") — `faceForCastLocked`'s own rule, so a half the
enumerator offers is a half the announce path accepts.

A zone the card PRICES must be paid for. A Faithless Looting in the
graveyard is never offered at the {R} in its corner, because
`validateCastPathLocked` would refuse that cast and the enumerator
must not offer a move the engine refuses.

The move label names the price and, when the price eats cards, what it
ate: `Cast Voracious Typhon from graveyard (Escape—{5}{G}{G}, Exile
four other cards from your graveyard, exiling Fuel 0, Fuel 1, …)`. The
life half of a pitch rides `Move.Cost.Life`, so a policy reading only
the wire payload does not price Force of Will as free.

## The card component of an alternative cost

Escape's "exile N other cards from your graveyard", Force of Will's
pitched blue card and Daze's returned Island are all one mechanism: a
COST paid in cards, named on the wire as `alt_cost_ids`. The
candidates come from `game.AltCostCandidatesLocked`, which shares its
per-card predicate with the announce validator, so a payment the
enumerator builds is a payment `CastSpell` accepts.

**Up to THREE payments are enumerated per offer** —
`legal.maxEnumeratedCostPayments`, beside `maxEnumeratedRepeats` and
for the same reason. It was ONE until #1013, and the cap was never the
real constraint: the missing EVALUATION was. [ADR
0033](../decisions/0033-ai-bot-seat.md) §1's corollary is that a variable
in a cost must not become an arity of the target cross product —
escape-five over a twenty-card graveyard is 15,504 payments, each
needing its own price — and the payments were indistinguishable to a
policy that priced the battlefield and the seats and valued a card in a
graveyard at nothing. It picked between them by index, so an Uro
escaping over a graveyard holding a second Uro, a Snapcaster target and
three lands ate whichever three were oldest.

Two things changed, and the corollary still holds.

**The payments are priced.** `aiseat.CostFuelPricer` is
`TargetOrderer`'s twin: an optional Policy extension the runner asks
for once per decision, threaded into the enumerator as
`legal.Options.OrderCostFuel`. It is a second hook rather than a second
meaning for the first because the two ask OPPOSITE questions — a
target order ranks the board by importance and the enumerator keeps the
TOP of it; a fuel price ranks a seat's own cards by what it would lose
and the enumerator spends the BOTTOM. A policy that answered one with
the other would pitch its best card every time. A policy with no
opinion gets `AltCostCandidatesLocked`'s zone order, byte-identical to
what it got before.

The heuristic's answer is `heuristic.fuelValue`
(`aiseat/heuristic/fuel.go`), in three cases:

| where the card is | what it is worth |
| --- | --- |
| in hand, or the command zone | `Weights.Hand` (the number `Evaluate` already charges per card in hand) plus what it would do if it resolved |
| a graveyard or exile, and the seat can still CAST it (escape, flashback, a granted impulse — read off the view's own `castable_here` / offer stamps) | `Config.FuelIdle` plus `Config.FuelRecast` × the same card-in-hand price: a real card, at a discount, because it needs its own cost and its own window |
| a graveyard or exile, and it is idle | `Config.FuelFloor` for a LAND, `Config.FuelIdle` for anything else. That gap is the whole of "eat the lands, not the spells" |
| on the battlefield (Daze's Island) | the same `boardValue` the rest of the evaluation uses |

Neither floor is zero: a card nobody can use today is still one
tomorrow's delve or flashback might want, and zero would make every
unreadable card the first thing a cost ate.

**Delve** (CR 702.66, [ADR 0100](../decisions/0100-delve-either-or-and-variable-sacrifice-costs.md)
owner decision 3) is priced out of the same fuel. A delve cast is
offered TWO payments, both drawn from the graveyard in the seat's
`OrderCostFuel` order: the FEWEST cards that make the cast affordable
at the largest X the seat can reach (the ordinary move, emitted per
target set — the empty payment when the pool already pays), and the
FULL budget, `min(CastPrice.DelveBudget, graveyard size)` cards,
offered once against the first announcement out of the leftover
budget, like an alternative-cost payment. Murktide Regent and
Soulflayer want the second. `valueOfCast` charges every delved card its
fuel price, exactly as it charges escape's exiles, so the policy
compares the two on what each spends. A seat that controls Teval,
Arbiter of Virtue ("Spells you cast have delve", ADR 0100 sub-PR 2)
gets the same two payments on every cast: the enumerator asks the one
`DelveForLocked`, which reads the grant off the battlefield.

With `Config.DelveSavesMana` (`delve_saves.go`, #7318) the bot pays a delve
spell it has decided to cast with the fuller delve when the saved mana has a
use this turn. `FuelIdle` charged each delved card for a use the policy cannot
see, and the saved mana was worth nothing, so Treasure Cruise was cast for
{7}{U} over thirteen dead cards. The swap needs two things. Nothing the bot can
see of its own may use its graveyard: no row that reads it, no card castable
from it, no other delve spell, no card in hand that targets a card there. And
the rest of the hand must be able to take more mana after the cheaper payment
than after the dearer one, counting the casts on offer that are worth making,
spare mana rocks, and instants held up. It chooses between payments only: a
delve spell the bot would not have cast stays uncast. `BaselineConfig()` turns
it off; `heuristic-delveflat` seats today's heuristic without it.

**Convoke and improvise** (CR 702.51a, CR 702.126a; #7706,
`legal/cast_taps.go`) are offered only where they are needed. A cast
that mana alone pays is offered as before, with no `tap_ids`: tapping
creatures to save mana is the caster's choice. A cast that mana alone
can't pay is offered once more with the permanents whose taps make it
affordable, taken in waterbend's payment order (#1310: free non-mana
artifacts first, then creatures that make no mana, then mana sources,
each tier in the seat's fuel order) and stopping as soon as the rest is
payable. A permanent whose tap would pay nothing (a green creature once
only {R} is left) is passed over, and the payment never names more than
CastSpell's tap budget (`game.CastTapBudgetForEffect`). Those
permanents are kept out of the cast's auto-tap. The arithmetic is the engine's
(`game.CastCostAfterTapsForEffect`, convoke's colour matching
included), so the engine accepts every move. Before this the move list
had no such cast at all, so the bot never convoked and the client's
hand, which gates its click on this list, greyed the card out.
`valueOfCast` charges each creature on `tap_ids` what tapping it costs
(`tapFuelValue`, as for New Blood's tap); a plain artifact costs
nothing. An {X} spell (Chord of Calling), an alternative or additional
cost, a hand exile, a "tap any number" cost and a waterbend, untap
convoke or chained tap cost are not offered a tap payment yet.

**And the extra payments spend no target budget.** They are offered in
a second pass, out of whatever `MaxExpansionPerSource` the target walk
did not use, against the FIRST announcement it made — the same spell
with the same targets at a different price, which is what they all
are. An Uro with no targets has eleven unspent and gets its
alternatives; a removal spell with an escape cost over a wide board
spends its budget on targets and gets none. The corollary is enforced
rather than restated.

ONE function answers both halves, and that is deliberate: the
enumerator reads it to decide which payment to OFFER, and
`valueOfCast` reads it to price the payment it was offered. A second
scorer for the ordering would eventually disagree with the first about
what an escape costs, and the bot would take a payment it then priced
as a mistake. It also closes #673's declared gap — a non-hand cast
still costs no card in HAND, and what it really spends is now the
alternative cost's own price rather than nothing.

## A cost whose COUNT the activator announces (#1213 / #1421)

"Sacrifice one or more artifacts" (Radiant Lotus), "Sacrifice X
Treasures" (Grim Hireling), and "Tap X untapped Foods" (Apothecary
White) are the third variable in a cost, after the card-shaped payment
above and multikicker's repeat. Unlike either, what varies is a NUMBER
the activator names at announce, and every value of it is the same
ability with the same target at a different size.

**Up to THREE counts are enumerated per ability** —
`legal.maxEnumeratedVariableCounts`, beside `maxEnumeratedCostPayments`
and `maxEnumeratedRepeats` and for the same reason: [ADR
0033](../decisions/0033-ai-bot-seat.md) §1's corollary that a variable in
a cost must not become an arity of the target/mode cross product. An
open count over a ten-artifact board is ten counts, and a budget spent
ten ways there would never reach a second target.

The counts offered are the SMALLEST ones — the clause's floor and the
two above it. Small is the conservative direction for a cost: it spends
the least board, and a policy that wants more can take the biggest of
the three. Inside each payment the permanents are already ordered
cheapest-to-keep first, by the same `Options.OrderCostFuel` hook the
card-shaped payments use, then by
`game.SacrificePaymentOrderForEffect`'s policy-neutral tie-break
(tokens, then lower mana value, then the ability's own source last). So
the counts NEST: a bot asked to sacrifice three eats the same two it
would have eaten to sacrifice two.

For a `CountFromX` sacrifice or tap-others clause the announced X IS
the count, so the move's `x_value` is the size of the payment it
carries rather than a value solved from the mana cost. The tap-others
enumerator uses the same three-count ceiling and nested, cheapest-first
payments. `effects.Register` refuses a cost that also puts `{X}` in its
mana component, or that has two CountFromX components, because one
announced number cannot pay two independently chosen counts. It also
refuses CountFromX on a mana ability, which has no X announcement.

The RETURN-to-hand component (`return_ids`) has no count to vary: every
printed clause returns exactly one permanent, and the enumerator offers
one move per candidate, cheapest-to-keep first, out of the ordinary
`MaxExpansionPerSource` budget.

## A waterbend payment (#1310 / #1311)

"Waterbend {8}: Transform Aang" and "Ward—Waterbend {4}" let the payer
tap untapped artifacts and creatures, each paying {1} of the generic
(CR 701.67a). A seat with no mana but a board of creatures can therefore
pay, and an enumerator that asked only "can the pool pay" would never
offer the move. `legal/waterbend.go` offers **one** payment, as crew
does: the permanents in the order the seat misses least — free ones
first (an artifact that is neither a creature nor a mana source, taken
whenever the budget allows), then creatures that make no mana (a
blocker spent each), then mana sources (tapping one for waterbend pays
what tapping it for mana would) — and the smallest prefix of that order
that makes the rest affordable. For "Waterbend {X}" it offers the
largest X the taps and the mana reach together, never below the printed
floor (Katara's "X can't be 0"). The heuristic prices each tapped
creature as a spent blocker, exactly as it prices a crew tap.
