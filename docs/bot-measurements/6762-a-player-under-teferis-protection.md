# A player under Teferi's Protection (#6762, S75)

From the round-11 self-play scan (320 four-heuristic games on develop
`98c3df32e`, seeds 13000 upward on the curated, wide and precon tables,
decks from the `work/s82-cards` dump). After an opponent's Teferi's
Protection resolved, the bot kept attacking that player until their next
turn, seven declarations in 160 games of tables A–D, four of them "all-in
for the kill" (B 13106 round 8: Dragonlord Atarka and Jegantha at a
protected seat on 12, while an open seat on 18 took nothing). The view
said so (`life_total_locked`, `protection from everything` in the
player's `keywords`). `Config.ReadLockedLife` (`locked_life.go`) reads
both; the strength positions `locked-life-bf57e007-1318-s1` and
`-1405-s2` pin it, and the round-9 judged position
`judged-4e55b92c-1691-s1` (#6723), an Adeline swing at a protected seat,
now passes.

Measured on develop `98c3df32e` plus the change, 2026-12-17 UTC, lockstep,
turn budget 60, Wilson 95% intervals:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head, `boteval strength --tables curated --baseline heuristic-attacklocked` | 1000–1011 | 72 | 36 / 36, 50.0% (38.7–61.3), Elo +0 | none: 36 split |
| `boteval strength --seeds 8`, against the pin | 1000–1007 | 48 | 26 / 22, 54.2% (40.3–67.4), Elo +29 (−68 to +126) | 3 current, 1 pinned, 20 split |

The head to head is an exact mirror: no Teferi's Protection resolved
before an attack on these deals. The change is kept for the decision it
fixes, with no regression in the games or the suite: 668 of 831 on
develop `92e2f6c21` with the two new positions, the pin 414.
