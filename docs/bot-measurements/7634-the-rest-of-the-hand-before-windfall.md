# The rest of the hand before Windfall (#7634, S75)

`Config.PlanHandDiscardsLast` (`plan_hand_discard.go`): a spell that declares
`discards_hand` goes after every other cast of a turn plan. Only the order
moves; no price changes.

| measurement (develop `1fa492f90` plus this change) | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:PlanHandDiscardsLast`, wide table (selesnya-tokens, azorius-counters, golgari-reanimator, mardu-vampires) | 9200–9211 | 24 | 12 / 24 |
| the same, precon table (otc-most-wanted, otc-desert-bloom, otc-grand-larceny, otc-quick-draw) | 9200–9211 | 24 | 13 / 24 |
| both | | 48 | 25 / 48, 52.1% (38.3–65.5), pairs 1 / 0 / 23 split, 0 stalls |

`GOMAXPROCS=1`, both seatings. azorius-counters holds Windfall and
otc-quick-draw Pyretic Charge.

**How often it matters.** The spell was in a chosen plan 11 times in 48 games.
With the switch on it was last in all 7. With it off it was first in 3 of 4:
Pyretic Charge before Stella Lee, Wild Card, Pyretic Charge before Harmonic
Prodigy, and Windfall before Brainstorm and Ponder.

`judged-f9fb3936-1329-s3` stays a known miss, because its frozen view predates
the field. `TestWindfallGoesAfterTheRestOfTheHand` runs its board with the field
declared: the bot chooses Windfall with the switch off, and one of the judge's
casts with it on.

**Left out.** An instant the plan holds for the end step is still discarded if
the plan also casts the wheel. The price of a wheel doesn't count the hand it
throws away.
