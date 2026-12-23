# An idle rock past a move that waits for the end step (#6754, S75)

From the round-11 self-play scan (320 four-heuristic games on develop
`98c3df32e`, seeds 13000 upward on the curated, wide and precon tables,
decks from the `work/s82-cards` dump): a mana rock left in hand at the end
of the bot's own turn with mana open came up 15.9 times per 100 games. In
13 of the first 20 such windows `idleRock` was vetoed by a move it never
makes in main phase 2, an instant or an instant-speed activation that waits
for the end step (Syr Konrad's mill, Trostani's populate, Consider, Raise
the Alarm), and neither happened. `Config.IdleRockPastWaits`
(`idle_rock_waits.go`) lets such a move keep only its mana. The strength
positions `idle-rock-3be38077-1794-s0` (A 13017 round 9) and
`idle-rock-5e0604bc-1527-s2` (D 13330 round 11) pin it.

Measured on develop `98c3df32e` plus the change, 2026-12-17 UTC, lockstep,
turn budget 60, Wilson 95% intervals:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head, `boteval strength --tables all --baseline heuristic-rockvetoed` | 1000–1015 | 160 | 80 / 78, 50.6% (42.9–58.3), Elo +4 (−50 to +58), 2 draws | 2 current, 1 other, 76 split, 1 with a draw |
| `boteval strength --seeds 16`, against the pin | 1000–1015 | 96 | 58 / 38, 60.4% (50.4–69.6), Elo +73 (+3 to +144) | 13 current, 3 pinned, 32 split |

The head to head is inside the noise. Against the pin it scores the same 86 / 58 as develop
on the same deals. The change is kept for the decision
it fixes, with no regression in the games or the suite: 667 of 831 on
develop `92e2f6c21` with the two new positions (665 without the change,
both misses), the pin 414.
