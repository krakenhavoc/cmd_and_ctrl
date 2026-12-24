# A survive row that saves nothing (#6789, S75)

`Config.SurviveSavesByThreat` is described in [bot.md](../bot.md), beside
`PriceSaveOthers`. Found by #3615's round 11 (lost games on the wide
tables): at wide table D seed 9062 (first seating), turn 6, seat 2 answered
Deadly Rollick on Mondrak, Glory Dominus with an indestructible counter
(Cat and Human sacrificed), then took a second counter for two Myr and 4
life with the keyword already on (+2.16), and Mondrak was exiled anyway.
`judged-02bbdce9-1019-s2` is the second activation, hand-labelled by CR
122.1b (pass). The pin takes the counter; develop passes it since #6810
(`ShieldsStand`: the first counter resolved after the Rollick arrived), and
so does this change, by the keyword already on. The two rules overlap here
only: `ShieldsStand` reads this turn's log, and this change also covers a
keyword the creature had before the threat (a counter from an earlier turn,
a printed indestructible) and an exile sweep, which the unit tests
reproduce.
The first activation, `judged-02bbdce9-1012-s2`, stays a known miss: the
wire does not say Deadly Rollick exiles.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-fullsurvive`, tables A–E | 1000–1015 | 160 | 79 / 79, 50.0% (42.3–57.7), Elo +0, 2 draws | none: 79 split, 1 with a draw |
| `boteval strength --tables wide` against the pin, this change | 1000–1015 | 64 | 34 / 28, 54.8% (42.5–66.6), Elo +34 (−52 to +120), 2 draws | 7 / 4 |
| the same, develop `98c3df32e` | 1000–1015 | 64 | 34 / 28, identical | 7 / 4 |

An exact mirror in both runs: the window did not come up on these deals.
It is kept for the clearly wrong decision it removes. The suite gains the
new position and changes nothing else (develop `1c531734b`: 671 of 833,
this change 672 of 834, the pin 414 both).
