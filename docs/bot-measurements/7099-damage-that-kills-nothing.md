# Damage that kills nothing, at a creature that pays for it (#7099)

`judged-3c6fa757-763-s1` and `judged-3b5d134f-1664-s1` were priced as
removal because the frozen views declare no damage: Contest of Claws with
Rampaging Ferocidon (3 power) at The Lord of Pain 5/5 at +8.80, over Play
Forest at +8.03, and Kaervek's 1 damage at Boros Reckoner 3/3 at +5.78,
over a player at +1.80. Kaervek's row has declared its damage since #7213.
Contest of Claws and 15 other plain bites now declare their biter. The same
boards with today's declarations are `bite-3c6fa757-763-s1` (the bite is
-1.20, and the bot plays the Forest) and `ping-3b5d134f-1664-s1` (the ping
goes at heuristic00, +0.25). The judged positions stay known misses, since
their views are frozen.

`Config.DamageFeedsPayoffs` (`damaged_payoff.go`, [bot.md](../bot.md)) then
prices the Reckoner pick at -0.60, not 0. No position turns on it alone:
`damaged_payoff_test.go` pins a ping with no player to pick, a kill,
protection and a bite.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:DamageFeedsPayoffs`, curated tables | 1000–1003 | 24 | 12 / 24, every table 4 / 8 |
| `boteval strength --seeds 4` against the pin, develop `3fbdfe47d` and the branch | 1000–1003 | 24 | 14 / 24 on both |
| strength suite | | 2504 positions | 2051 on the branch, the pin 750, no new miss |

The games are a smoke test. The change is kept because it removes two
clearly wrong decisions with no regression in the suite.
