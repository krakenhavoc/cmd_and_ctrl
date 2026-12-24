# The race's defender trades and gangs up (#7544, #7545)

`Config.RaceDefenderTrades`, `Config.AttritionPricesCommander` and
`Config.RaceFindsGangKill`, described in [bot.md](../bot.md). Each row is
`boteval strength --no-suite --seeds 8 --seed 7544000` on the otc, mkc and
m3c precon tables, today's heuristic against itself with one switch off,
both seatings, rotated, lockstep, 48 games.

| switched off | result | pairs won both ways (with / without the switch) |
|---|---|---|
| `heuristic-racenotrades` | 23 / 48, 47.9% (34.5–61.7), Elo -14 | 0 / 1 |
| `heuristic-attritionfreecommander` | 25 / 48, 52.1% (38.3–65.5), Elo +14 | 2 / 1 |
| `heuristic-racegangblind` | 22 / 48, 45.8% (32.6–59.7), Elo -29 | 0 / 2 |

The games can't tell any of the three from noise, in either direction.

The suite passes 2086 of 2532 against 2080 of 2528 before: the four new
`bad-attack` positions, `judged-d7e96574-2344-s0` and
`judged-f4d2233b-1161-s1`. No position is lost.
