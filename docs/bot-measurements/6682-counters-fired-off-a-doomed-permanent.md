# Counters fired off a doomed permanent (#6682, S75)

`DoomedCounters` (`doomed_counters.go`, [bot.md](../bot/sacrifices.md)):
counters a cost removes from a permanent the bot is about to lose cost
their price times the chance of keeping it, and a row that fires them off
its own doomed source at nothing of the bot's own clears
`DoomedCounterBar` (−1.00). Develop `fc6fbe719` plus the change, curated
tables, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened, lockstep, rotation, turn budget 60,
2026-12-18 UTC, Wilson 95% intervals:

| run | seeds | games | current / other | share | pairs won both ways |
|---|---|---:|---|---|---|
| head to head, `--baseline heuristic-keepdoomedcounters` | 1000–1007 | 48 | 24 / 24, 50.0% (36.4–63.6) | 0 / 0 (exact mirror) |
| against the pin | 1000–1007 | 48 | 30 / 18, 62.5% (48.4–74.8), Elo +89 | 6 / 0 |
| develop against the pin, same deals | 1000–1007 | 48 | 30 / 18 | 6 / 0 |

The window (removal on the stack at a Ballista or a Hydra with counters)
did not come up in these deals. `doomed_counters_test.go` holds it: a 1/1
and a 3/3 Walking Ballista under an opponent's Murder ping (−0.34 against
`DoomedCounterBar`; −2.52 before), and with nothing at them they keep their
counters. The suite is 731 of 897, as on develop `6558dff72` after the rebase. Round 8's first try
(#6682's comment) charged the counters only the kept share but left the
dying-anyway bar at `LeftoverThreshold`, which the ping's own price
(−0.05 at an opponent on 40 life) did not clear; the lower bar is what
that comment's "a doomed source's own activation needs a floor" asked
for.
