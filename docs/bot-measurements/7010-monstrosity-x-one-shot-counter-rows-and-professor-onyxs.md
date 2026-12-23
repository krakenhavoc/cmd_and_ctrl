# Monstrosity X, one-shot counter rows and Professor Onyx's edict (#7010, #3615, S75)

`Config.PriceMonstrosityX` (`source_counter.go`),
`Config.OneShotCountersNotSinks` (`mana_sink.go`) and
`Config.PriceEdictRows` (`edict_row.go`); `heuristic-flatprecons3` turns
all three off. Found by #3615's third precon sweep: 102 all-heuristic
four-seat games on develop `2908e671d` (2026-12-21 UTC), the six precon
set tables, seeds 80000 + 100·t + g (g = 0–16), `--rotate --lockstep
--block-grace 0`, turn budget 60. Hydra Broodmaster's "{X}{X}{G}:
Monstrosity X." declared no counters, so its X was priced at the {X}
proxy (2.60 at X=4); priced by its X, it was still a mana sink that
`SinkManaLast` takes after every cast, and lost its main phase to a 1.69
cast. Zegana, Utopian Speaker's Adapt 4 (5.80) had the same fate. A
monstrosity or adapt row puts its counters once, so it is no longer taken
last; it still waits for the main phase and for the stack as a sink does
(`sink-on-stack-bd532d32-1098-s2`, Polukranos in the bot's draw step,
still passes). Professor Onyx's −3, "Each opponent sacrifices a creature
with the greatest power", priced −0.70 beside the +1's 0.90; it is now
priced by `edictValue`, each live opponent's least valuable creature (a
floor: Onyx takes the greatest power).

Rerun of the same deals (`boteval arena`, the dsc, m3c, lcc and otc
tables, 17 games each) with the change, against the sweep on develop:

| deck | row | develop: taken / windows (seat-games used of offered) | this change |
|---|---|---|---|
| dsc-death-toll | Professor Onyx, −3 | 0 / 32 (0 of 5) | 4 / 18 (3 of 5) |
| dsc-endless-punishment | Professor Onyx, −3 | 0 / 16 (0 of 3) | 2 / 12 (2 of 4) |
| m3c-tricky-terrain | Hydra Broodmaster, Monstrosity X | 0 / 27 (0 of 4) | 4 / 100 (4 of 4) |
| lcc-explorers-of-the-deep | Zegana, Utopian Speaker, Adapt 4 | 0 / 19 (0 of 4) | 1 / 17 (1 of 4) |
| otc-desert-bloom | Incubation Druid, Adapt 3 | 1 / 91 (1 of 5) | 4 / 90 (4 of 5) |
| dsc-endless-punishment | Giggling Skitterspike, Monstrosity 5 | 1 / 34 (1 of 5) | 4 / 31 (4 of 5) |

Once monstrous, Hydra Broodmaster's row stays on offer at its idle price
(−0.25), which is why its windows rose.

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, turn budget 60, Wilson 95%
intervals, no stalls, develop `2908e671d` plus this change. The mixed
tables are #3615 round 12's M1–M8.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-flatprecons3`, the dsc, m3c, lcc and otc precon tables | 1000–1007 | 64 | 33 / 31, 51.6% (39.6–63.4), Elo +11 (−73 to +95) | 1 / 0, 31 split |
| `boteval strength` against the pin, mixed M1–M8, this change | 82000–82003 | 64 | 34 / 30, 53.1% (41.1–64.8), Elo +22 (−63 to +106) | 7 / 5, 20 split |
| the same deals, develop against the pin | 82000–82003 | 64 | 34 / 30, the same; 62 of 64 games the same winner and turn, the other two the same winner a turn or two sooner (M4) | 7 / 5, 20 split |
| strength suite | | 1036 positions | 901, as develop (no new miss); the pin 455 | |

The games cannot tell the change from noise; it is kept for the clearly
wrong prices it removes (`TestMonstrosityXPricedByItsX`,
`TestMonstrosityXIsNotASink`, `TestOnyxEdictsThreeBigCreatures`).
