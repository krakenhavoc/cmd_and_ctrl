# The commander's clock and the lethal token engine (#6719, S75)

`boteval strength --no-suite --tables precon`, lockstep, rotation, turn
budget 60, no stalls.

| today's heuristic against | seeds | games | won | deal pairs won / lost / split |
|---|---|---:|---:|---|
| `heuristic-clockflat` | 7400–7403 | 48 | 24 | 0 / 0 / 24 |
| `heuristic-tokenengineflat` | 7400–7403 | 48 | 24 | 0 / 0 / 24 |
| the pin | 7200–7202 | 36 | 20 | 3 / 1 / 14 |

Every deal split, so the games show neither a gain nor a loss: the changes
are kept for the positions they correct. `Config.PriceCommanderClock` passes
`judged-719e8ad8-868-s3` (Loran takes Lightning Greaves off a two-hit
Adeline) and `judged-ef3b32d7-1969-s3` (Zinnia, not a Storm Crow token);
`Config.PriceLethalTokenEngine` passes `judged-155507c1-1321-s1` (Krenko
beside Purphoros at 6 life).
