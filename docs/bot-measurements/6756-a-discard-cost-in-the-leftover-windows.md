# A discard cost in the leftover windows (#6756, S75)

Thrill of Possibility ("as an additional cost, discard a card; draw two")
was cast in 8 of 61 seat-games that held it on the new precon tables
(#6782). Its price already charges the discarded card
(`DiscardCostByCard`), and the best discard was priced above passing in
51 end-step windows, but ADR 0126 §5's leftover bar refused any move
with a non-mana cost, so it needed the instant bar (1.50).
`Config.LeftoverDiscardCasts` lets a cast whose only cost besides mana is
that discard take `LeftoverThreshold`; `heuristic-noleftoverdiscards`
seats the old rule. Anything else beside the discard (a sacrifice) keeps
the normal bar. Two strength positions (`leftover-discard-*`, area
`mana`) pass; develop and the pin pass instead.

Measured on develop `98c3df32e`, the m3c precon table (Graveyard
Overdrive and Creative Energy run it), both seatings, lockstep,
rotation, Wilson 95%:

| run | seeds | games | result | deal pairs won both ways (this / other) |
|---|---|---:|---|---|
| head to head against `heuristic-noleftoverdiscards` | 1000–1023 | 48 | 24 / 24, 50.0% (36.4–63.6) | 0 / 0 |
| against the pin | 1000–1011 | 24 | 15 / 9, 62.5% (42.7–78.8) | 3 / 0 |
| develop against the pin, same deals | 1000–1011 | 24 | 15 / 9, 62.5% (42.7–78.8) | — |
| all-heuristic, seeds 32000–32011: seat-games that held it and cast it | | 12 | 3 of 7 (develop 1 of 7) | |

The games cannot separate it from noise; it is kept because it removes a
clearly wrong decision with no regression in the suite (626 of 744, the
pin 398) or the games.

| head to head against `heuristic-reshield` | 1000–1023 | 48 | 24 / 24, 50.0% (36.4–63.6) | 0 / 0 |
| against the pin | 1000–1011 | 24 | 15 / 9, 62.5% (42.7–78.8) | 3 / 0 |
| develop against the pin, same deals | 1000–1011 | 24 | 15 / 9, 62.5% (42.7–78.8) | — |

The window did not come up in these deals. It is kept because it removes
a clearly wrong decision and a stall with no regression in the suite
(625 of 743 before the rebase, the pin 398) or the games.
