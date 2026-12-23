# A copy of an opponent's creature, and a sweep's aftermath (#7085, #7090, S75)

`Config.PriceForeignPermanentPicks` (`foreign_picks.go`) keeps an
`own_permanents` pick of a permanent the bot does not control from the
give-up price, and prices Benthic Anomaly's "choose one of those
creatures to copy" by the copy (54501 B T5).
`Config.PriceActivatedSweepDrains` charges an activated sweep the death
drains it sets off, and `Config.PriceSweepAftermath`
(`sweep_aftermath.go`) gives a sweep's price back its victims' death
tokens and charges the edicts their deaths set off, both times Teysa's
extra triggers (55205 B T16). `foreign_picks_test.go` and
`sweep_aftermath_test.go` cover them, each failing with its switch off.
`heuristic-nocopysweeps` turns all three off.

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, Wilson 95% intervals, no stalls,
2026-12-21 UTC. The head to heads ran on develop `7e6c6e377` plus the
three prices. The pin runs ran on `ae5257a38` (roll-up 18) plus this
branch, which is stacked on #7088's and #7086's
(`feat/bot-r11-sweeps1-1`). The mixed tables are #3615 round 12's M1–M8
as explicit `--tables` lineups.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-nocopysweeps`, precon | 103000–103007 | 96 | 48 / 96, 50.0% (40.2–59.8), Elo +0 | 0 / 0, 48 split |
| head to head against `heuristic-nocopysweeps`, mixed M1–M8 | 105000–105007 | 128 | 64 / 128, 50.0% (41.5–58.5), Elo +0 | 0 / 0, 64 split |
| `boteval strength` against the pin, mixed M1–M8, both branches | 106000–106003 | 64 | 33 / 64, 51.6% (39.6–63.4), Elo +11 | 8 current, 7 pinned, 17 split |
| the same, develop `ae5257a38` | 106000–106003 | 64 | 33 / 64, 51.6% (39.6–63.4), Elo +11 | 7 current, 6 pinned, 19 split |
| strength suite | | 1132 positions | 991, the same positions as develop, no new miss (pin 475) | |

Against the pin 8 of 64 games played differently. Two changed winner,
both on M7: seed 106001's first seating went to today's (the other
branch's change, as measured there), and seed 106003's second seating
went to the pin's, on turn 19 where develop won on turn 25 (this
branch's, as on the earlier base). The windows are rare: no deal of
either head to head was won twice by one side. The games cannot tell;
the change is kept for the decisions it fixes.
