# A drain kill that ends with the outlet itself (#6724, S75)

judged34's `judged-298702df-1662-s0` (seed 840404, table 4, round 9): the
last opponent was on 2 and the bot had Carrion Feeder, Vindictive Vampire
and Typhoid Rats. The Rats and then the Feeder, both sacrificed to the
Feeder, are two Vampire triggers and the game. The bot passed, because the
drain count always keeps one outlet back. `Config.DrainCountsOutletDeath`
(`outlet_last_death.go`, described in
[bot.md](../bot.md#death-drains-6610-6595-s75)) counts the outlet's own death
last, when that move is on offer. The position passes and leaves
`known-misses.txt`. `outlet_last_death_test.go` holds the window and the
one after it, a seat one life out of reach, a "sacrifice another creature"
outlet and an opponent who gains a life per sacrifice.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:DrainCountsOutletDeath` on two aristocrats tables (mono-red-aggro, simic-ramp, mono-black-aristocrats, orzhov-aristocrats; lcc-blood-rites, mono-black-aristocrats, gruul-counters, orzhov-aristocrats) | 7610000–7610003 | 16 | 8 / 16, 50.0% (28.0–72.0), Elo +0; all 8 deals split |
| `boteval strength --seeds 4` against the pin, develop `3fbdfe47d` then this change | 7600000–7600003 | 24 | 17 / 24 on both, 70.8% (50.8–85.1), Elo +154; all 24 games the same winner on the same turn |

The suite is 2050 of 2502 against develop's 2049 (pin 750); no other
position changes. The games cannot tell it from noise. It is kept because
it takes a certain kill the bot passed on, with no regression in the games
or the suite.
