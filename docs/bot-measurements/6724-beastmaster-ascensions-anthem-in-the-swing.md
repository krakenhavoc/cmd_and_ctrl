# Beastmaster Ascension's anthem in the swing (#6724, S75)

`judged-1aa7416f-1626-s3`: Beastmaster Ascension on six quest counters,
five untapped creatures and a seat on 7 with three blockers. Attacking
with all five makes the seventh counter and every attacker at least 6/7,
so two unblocked ones kill. The bot read its 1/2 Spiders as they stood
and cast Austere Command on its own board. With `Config.CounterAnthems`
(`counter_anthem.go`; the trigger declares `counter_anthem`, ADR 0241's
amendment of 2026-12-21) the swing counts the +5/+5 the attack switches
on, `SweepAfterKill` holds the wrath, and the bot plays its land: "the
swing kills heuristic-pinned2: Austere Command waits for the second main
phase". The frozen view's Ascension row carries the declaration, as a
live view does (additive). `TestAscensionSwingsInsteadOfTheWrath` fails
with the switch off, and `TestCounterAnthemPumpsAtTheThreshold` pins the
count: only declared attackers add counters, an Ascension already at
seven adds nothing, and nothing is added once the attack is declared.

The suite goes from 917 of 1039 to 918 on develop `47423f476` (the pin
458 on both), and from 926 of 1040 to 927 on develop `7e6c6e377` (roll-up
16; the pin 463 on both), no new miss.

Measured 2026-12-21 UTC on develop `47423f476` plus the change, the dump
from `work/s82-cards` with its 35 `reversible_card` printings flattened,
lockstep, rotation, turn budget 60, both seatings of every deal, Wilson
95% intervals. The head to head is on the two tables that hold
selesnya-tokens (the Ascension's deck): wide table D and mixed M7.

| run | tables | seeds | games | result | deal pairs (current / other / split) |
|---|---|---|---:|---|---|
| head to head, `--baseline heuristic-nocounteranthems` | wide D, mixed M7 | 95000–95011 | 48 | 25 / 23, 52.1% (38.3–65.5), Elo +14 | 1 / 0 / 23 |
| against the pin, this change | mixed M1–M8 | 95000–95003 | 64 | 39 / 25, 60.9% (48.7–71.9), Elo +77 | 11 / 4 / 17 |
| against the pin, `heuristic-nocounteranthems` (develop's behaviour), same deals | mixed M1–M8 | 95000–95003 | 64 | 39 / 25, 60.9% (48.7–71.9), Elo +77 | 11 / 4 / 17 |

Against the pin every game has the same winner on the same turn both
ways: the window is rare. The change is kept for the judged decision it
fixes, with no regression in games or the suite.
