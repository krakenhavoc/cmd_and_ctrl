# A hit that halves the bot's life, in a block (#6791, S75)

`judged-3b1af09b-2088-s1`: the bot on 14, a token copy of Shredder, Shadow
Master (5/5) attacking it, and Omnath, Locus of Rage (5/5) untapped.
Shredder's hit makes the player it damages lose half their life, rounded
up, so unblocked it takes 14 to 9 and then to 4. The block read only the
5 damage, called 9 survivable and took the hit. With
`Config.BlockHalvingHits` (`block_halving.go`; the row declares
`halves_life`, ADR 0241's amendment of 2026-12-21) the combat's loss is 10,
the bot is inside `BlockChumpLife`, and Omnath blocks. The frozen view's
Shredder rows carry the declaration, as a live view does (additive).
`TestOmnathBlocksShredder` fails with the switch off, and
`TestHalvingHitsLossAndSaved` pins the count: the damage first, then each
connecting halver halves what is left, and a block saves the halving only
when it stops the halver outright.

The suite goes from 917 of 1039 to 918 on develop `47423f476` (the pin
458 on both), and from 926 of 1040 to 927 on develop `7e6c6e377` (roll-up
16; the pin 463 on both), no new miss.

Measured 2026-12-21 UTC on develop `47423f476` plus the change, the dump
from `work/s82-cards` with its 35 `reversible_card` printings flattened,
lockstep, rotation, turn budget 60, both seatings of every deal, Wilson
95% intervals. The head to head is on the two tables that hold
dimir-ninjas (Shredder's deck): wide table E and mixed M5.

| run | tables | seeds | games | result | deal pairs (current / other / split) |
|---|---|---|---:|---|---|
| head to head, `--baseline heuristic-nohalvinghits` | wide E, mixed M5 | 96000–96011 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0 | 0 / 0 / 24 |
| against the pin, this change | mixed M1–M8 | 95000–95003 | 64 | 39 / 25, 60.9% (48.7–71.9), Elo +77 | 11 / 4 / 17 |
| against the pin, develop's behaviour, same deals | mixed M1–M8 | 95000–95003 | 64 | 39 / 25, 60.9% (48.7–71.9), Elo +77 | 11 / 4 / 17 |

Against the pin every game has the same winner on the same turn both
ways: the window is rare. The change is kept for the judged decision it
fixes, with no regression in games or the suite.
