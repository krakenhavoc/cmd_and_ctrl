# First strikers in the trample bound (#6729, S75)

From the same 220 endgame games as
[the lifelink blockers](6727-lifelink-blockers-in-a-kill.md). In B
seed 7134, round 6, seven tramplers with 30 power faced a seat on 12
with Aurelia, Sram and two 2-power first strikers. At least 19 got
through however it blocked. The bound read 9, so the bot sent one
creature on a two-turn race. The pass that followed is the strength
position `first-strike-trample-9e7806c6-949-s1`.
`first_strike_team_test.go` pins it, and also first strikers that do kill a
trampler together. In `trample_decide_test.go` the first striker that
stops a 7/7 Wurm now has the power to kill it.

Measured on develop `800e46342` plus the change, 2026-12-17 UTC, decks
from the `work/s82-cards` dump (35 `reversible_card` printings
flattened), lockstep, turn budget 60, Wilson 95% intervals:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head, `boteval strength --tables all --baseline heuristic-nopushfixes` | 1000–1011 | 120 | 59 / 59, 50.0% (41.1–58.9), Elo +0, 2 draws | none: 59 split, 1 with a draw |
| `boteval strength --seeds 12`, against the pin | 1000–1011 | 72 | 44 / 28, 61.1% (49.6–71.5), Elo +79 (−3 to +160) | 9 current, 1 pinned, 26 split |

The head to head is an exact mirror. None of the three situations came
up on these deals. They came up three times in 220 mined games. The
change is kept for the decisions it fixes, with no regression in the
games or the suite: 545 of 659 on develop `738d6a5e0` with the three
new positions, the pin 369.

| head to head, `boteval strength --tables all --baseline heuristic-nofirststriketeam` | 1000–1011 | 120 | 59 / 59, 50.0% (41.1–58.9), Elo +0, 2 draws | none: 59 split, 1 with a draw |
| `boteval strength --seeds 12`, against the pin | 1000–1011 | 72 | 45 / 27, 62.5% (51.0–72.8), Elo +89 (+7 to +171) | 10 current, 1 pinned, 25 split |

The head to head is an exact mirror, because the board did not come up
on these deals. The change is kept for the decision it fixes, with no
regression in the games or the suite. The suite is 547 of 661 on develop
`390be4825` with the new position, the pin 370.
