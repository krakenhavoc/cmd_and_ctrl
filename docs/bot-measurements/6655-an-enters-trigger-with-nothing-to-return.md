# An enters trigger with nothing to return (#6655, S75)

`Config.ChargeIdleReturns` (`idle_return.go`): a permanent that declares
`enters_returns_to_hand` is charged, when the bot's graveyard holds no
card of that kind, its trigger's row value and a later card discounted
one turn. `judged-c5e5ca43-668-s1` (Eternal Witness with an empty
graveyard over Three Visits) passes and leaves `known-misses.txt`. Its
frozen view was stamped with the new declaration and nothing else in it
changed. 49 cards declare it, and
`TestEntersReturnsToHandMatchesThePrintedCard` holds each to its printed
clause. `idle_return_test.go` holds the window, the body still cast when
nothing else is on offer, a graveyard with and without a match, and a
commander, which is never charged.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:ChargeIdleReturns`, curated | 7601000–7601007 | 48 | 25 / 48, 52.1% (38.3–65.5), Elo +14; pairs 1 / 0 / 23 split |
| the same on two tables whose decks hold these cards (simic-ramp, mono-green-stompy, m3c-tricky-terrain, dsc-death-toll; m3c-eldrazi-incursion, m3c-graveyard-overdrive, m3c-tricky-terrain, dsc-death-toll) | 7602000–7602007 | 32 | 16 / 32, 50.0% (33.6–66.4), Elo +0; pairs 0 / 0 / 16 split |
| `boteval strength --seeds 4` against the pin, develop `3fbdfe47d` then this branch | 7600000–7600003 | 24 | 17 / 24 on both, 70.8% (50.8–85.1), Elo +154; all 24 games the same winner on the same turn |

The suite is 2050 of 2502 (develop 2049, pin 750); no other position
changes. The games cannot tell it from noise. It is kept because it
removes a clearly wrong decision with no regression in the games or the
suite. Two windows that look alike are not fixed: The Master of Keys at
X=0 (`judged-2eb709a2-589-s1`), whose clause no other catalog card
prints, and Garruk's Uprising (`judged-9ee8978a-780-s1`), where the
Talisman and the Sphere are themselves priced below a pass.
