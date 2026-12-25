# An attachment on a creature that leaves this turn (#7865, S75)

`Config.PriceLeavingHosts` (`host_leaves.go`; off =
`heuristic-without:PriceLeavingHosts`). In seed 7862001, turn 11, the bot paid
three equips after combat to move its Equipment onto Echoing Assault's token,
which was sacrificed at the end step. The server now sends what a waiting
delayed trigger takes away (`delayed_triggers[].removes`), and an equip or a
buff Aura on such a creature is worth this turn's attack only.

Measured on develop `bb5e82b693` with this change, lockstep, rotation, turn
budget 60, Wilson 95% intervals. The binary also logged every equip or buff
Aura offered on a creature with a declared removal.

| head to head against `heuristic-without:PriceLeavingHosts` | seeds | games | result | such offers |
|---|---|---:|---|---:|
| blc-animated-army, blc-family-matters, m3c-graveyard-overdrive, m3c-tricky-terrain | 1000–1005 | 12 | 6 / 6 | 0 |
| blc-animated-army, lcc-ahoy-mateys, lcc-veloci-ramp-tor, otc-quick-draw | 1000–1005 | 12 | 6 / 6 | 0 |
| blc-animated-army in all four seats | 7862000–7862007 | 16 | 8 / 8 | 0 |
| `--tables precon` (six tables) | 7862000–7862002 | 36 | 18 / 18 | 4 |
| **all** | | 76 | **38 / 38, 50.0% (39.0–61.0)** | 4 |

Strength suite: 2391 of 2751 before and after, with the same misses. No frozen
view carries the new field.

All four offers were Lightning Greaves onto Rolling Hamsphere after combat, with
Echoing Assault's sacrifice waiting: the issue's own case. The switch declined
each. The log counts pricings, so they may be fewer than four windows. No game's
winner changed, and the case is too rare for these games to show an effect
either way. The issue's own window (three equips in a row) was not replayed.

`TestNoEquipMoveOntoATokenAboutToBeSacrificed` (`internal/botarena`) rebuilds one
of its moves, Basilisk Collar onto the token, on a real engine, and fails with
the switch off. The change is kept because the declined move buys nothing: the
attachment falls off before anything can use it.

**Against the pin.** `boteval strength --seeds 24`, the curated tables, seeds
1000–1023, 144 games each. The batch is this change with #7544, #7635, #7638 and
#7854, on develop `5cd172783d`.

| build | result against the pin | stalls |
|---|---|---:|
| the batch | 88 / 143, 61.5% (53.4–69.1), Elo +82 | 1 |
| develop `5cd172783d` | 90 / 144, 62.5% (54.4–70.0), Elo +89 | 0 |

The stall is one crowded game (seed 1008, third table) that ran past the
10-minute wall clock on attack planning. Alone, with a longer clock, both builds
finish it with the same winner on turn 16. The run took 483 s on develop and
673 s on the batch.
