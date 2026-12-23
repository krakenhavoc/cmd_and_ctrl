# Lifelink blockers in a kill (#6727, S75)

From 220 all-heuristic four-seat games with decision logs, mined for
the endgame (44 on each of tables A–E, seeds 7000–7043, 7100–7143,
7200–7243, 7300–7343 and 7400–7443, develop `800e46342`, lockstep,
rotation, turn budget 60; no stall, no game reached the budget). The
bot called 7 swings in 6 games a kill that a lifelink block undid:
Wurmcoil Engine under an Overrun "lethal line" (A 7003 R9), Teval twice
(B 7104 R7 and R8), three lifelink tokens (C 7226 R9) and Atraxa three
turns running (E 7409 R8–R10). In B 7104 R8 the trim stopped after
three 2/2s at a seat on 2, with fourteen more at home; that window is
the strength position `lifelink-block-0de28516-1272-s1`.
`lifelink_blocks_test.go` pins the trim and the push.

Measured on develop `800e46342` plus the change, 2026-12-17 UTC, decks
from the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened, lockstep, turn budget 60, Wilson 95% intervals:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head, `boteval strength --tables all --baseline heuristic-nolifelinkblocks` | 1000–1015 | 160 | 78 / 80, 49.4% (41.7–57.1), Elo −4 (−58 to +50), 2 draws | 1 current, 2 baseline, 76 split |
| `boteval strength --seeds 16`, against the pin | 1000–1015 | 96 | 59 / 37, 61.5% (51.5–70.6), Elo +81 (+10 to +152) | 14 current, 3 pinned, 31 split |

No stall. The head to head is noise: a lifelink blocker in front of a
near-kill comes up a few times in a hundred games. The change is kept
for the decisions it fixes, with no regression in games or the suite
(544 of 657 on develop `d070af96b` with the new position, the pin 369). The change also passes `judged-f2248f18-1103-s0` (#6723), whose line leaves `known-misses.txt`: the two-turn race at current2 (24 now, 16 next turn against 40) no longer counts once current2's Teval, tapped now, blocks next turn for 6. The race goes at baseline1 instead, the seat the judge picked.
