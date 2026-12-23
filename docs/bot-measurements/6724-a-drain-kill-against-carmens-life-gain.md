# A drain kill against Carmen's life gain (#6724, S75)

judged21's `judged-521bde34-1496-s3` (seed 176208, seat 3, turn 28): the
bot had Teysa Karlov, Bastion of Remembrance and Spawning Pit out and
Carrion Feeder in hand, against heuristic1 on 2 with Carmen, Cruel
Skymarcher. It sacrificed Teysa for a "2 each" drain kill; Carmen gave 1
back, heuristic1 sat on 1, and every later sacrifice netted nothing.
**The change**, `Config.DrainCountsSacrificeGain` (`sacrifice_gain.go`),
is in [bot.md](../bot.md#death-drains-6610-6595-s75): Carmen's row declares
`fires: opponent_sacrifice`, `life_gain: 1`, the drain count takes that
back for each creature it sacrifices, and a creature outlet can die to
another outlet. The bot now casts Carrion Feeder ("lethal line: Carrion
Feeder kills heuristic1 (0 to spare)"), and with the Feeder out it
sacrifices the Feeder before Teysa. The position's frozen view carries
Carmen's declaration (additive); it passes and leaves
`known-misses.txt`. `TestCarmensGainKeepsTeysa` (suite) and
`TestCarmensGainKeepsTeysaForTheDrain` and
`TestTheFeederDiesToThePitBeforeTeysa` fail with the switch off.

| run | tables | seeds | games | result | deals won both seatings |
|---|---|---|---:|---|---|
| head to head against `heuristic-blindsacgain` | judged21 table 12 (mono-white-weenie, lcc-blood-rites, dimir-ninjas, orzhov-aristocrats), curated C, the LCC precons, curated A | 220000–220007 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0 | 0 / 0, 32 split |
| `boteval strength --seeds 8` against the pin, with it | curated | 220100–220107 | 48 | 34 / 14, 70.8% (56.8–81.8), Elo +154 | 13 / 3, 8 split |
| the same, develop `6d270a474` | curated | 220100–220107 | 48 | 34 / 14, 70.8% (56.8–81.8), Elo +154 | 13 / 3, 8 split |
| strength suite | | | 1,449 positions | 1249 against develop's 1248; the pin 528; no new miss | |

All 48 games against the pin had the same winner on the same turn on
both builds, and the head to head split every deal: a drain kill into
Carmen is rare. The change is kept because it removes a clearly wrong
decision with no regression in games or the suite.
