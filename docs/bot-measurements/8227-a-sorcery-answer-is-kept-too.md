# A sorcery answer is kept too (#8227, S75)

`Config.KeepSorceryAnswers` (`keep_sorcery.go`, read in `keep_answers.go`'s
`keepsAnswer`; off = `heuristic-without:KeepSorceryAnswers`). On in
`DefaultConfig`, off in `BaselineConfig`.

**What changes.** `keepsAnswer` (#6626) waits with an instant that
removes an opposing permanent priced below `KeepAnswerThreat` (4.0),
shared among the instant answers in hand, while an opponent still holds
a card. A sorcery was cast at the first pick over `PassThreshold`. With
the switch a targeted sorcery is kept by the same test. Damage picks and
casts that open this turn's attack aren't kept. The bar is shared among
the sorcery and instant answers in hand. A kept sorcery is held removal
to `decideGeneral`, so the mana goes to development. `holdup.go` keeps
mana open only for an instant, so none is held for it.

**The windows** (bot120's audit, 72 four-seat precon games on develop
`4b7e45a1b`). In those games, 16 of the 29 targeted sorcery removal
casts were priced under 4.0, 10 of them in rounds 1–4. The audit deals
were replayed on the branch with the same lockstep seeds:

| seed | develop | branch |
|---|---|---|
| 12018007 R2, seat 3 (orzhov-aristocrats) | Damn's single-target mode at Common Crook 2/2 (+3.78) | Zulaport Cutthroat. Damn goes at Summon: Ixion the next round (+7.72) |
| 12018007 R4, seat 1 (golgari-reanimator) | Feed the Swarm at Zulaport Cutthroat 1/1 (+1.40) | Feed the Swarm at Inspiring Overseer (+4.55) |
| 12012003 R2, seat 0 (mardu-vampires) | Feed the Swarm at Walking Ballista (+2.97) | the same. Vandalblast is a second sorcery answer, so the bar is 2.0 |

The replayed deals of both audit tables (12012000–003, 12018000–007) had
the same winners. 12018007 ended a round later.

| run | games | branch wins | share (95% CI) | deals the same both seatings | suite |
|---|---:|---:|---|---|---|
| head to head vs `heuristic-without:KeepSorceryAnswers`, two seats each, both seatings, `--rotate --lockstep --block-grace 0`, turn budget 40, `GOMAXPROCS=1`: `esper-control, orzhov-aristocrats, mardu-vampires, jund-landfall`, seeds 8227100–115 | 32 | 15 | 46.9% (30.9–63.6%) | 14 of 16 | — |
| the same, `golgari-reanimator, esper-control, dsc-death-toll, orzhov-aristocrats`, seeds 8227200–215 | 32 | 16 | 50.0% (33.6–66.4%) | 15 of 16 | — |
| both tables | 64 | 31 | 48.4% (36.6–60.4%) | 29 of 32 | — |
| `boteval strength --seeds 4 --parallel 1` vs the pin `7f9090ce8b6f`, develop `4b7e45a1b` | 24 | 15 | 62.5% (42.7–78.8%), Elo +89 | pairs 5 (4/1) / 7 split | 2630 / 2848 |
| the same, branch | 24 | 14 | 58.3% (38.8–75.5%), Elo +58 | pairs 4 (3/1) / 8 split | 2630 / 2848 |

The tables were chosen for their targeted sorceries (Feed the Swarm,
Damn, Vindicate). The switch changed 3 of 32 deals. In two of them the
same deck won either way, and in one (8227115) the switch-off policy
won both seatings. Against the pin, 23 of 24 games were the same, and
one (table 2, seed 1001, swapped) went from a current win in round 10
to a baseline win in round 13. The suite is the same, with no new miss.
Both measurements are noise, in either direction. The change is kept
because it removes a clearly wrong decision (a round-2 Damn spent on a
2/2) and loses nothing beyond noise. Holding a sorcery costs tempo in a
way holding an instant doesn't, so a later measurement that finds it
losing should turn it off.

Tests (`aiseat/heuristic`, `keep_sorcery_test.go`):
`TestASorceryAnswerIsKeptForARealThreat` keeps the sorcery at a 1/1 and
casts it at a 6/6 flyer, and also casts it at the 1/1 when no opponent
holds a card. `TestAKeptSorceryLetsTheBotDevelop` casts the two-drop
instead. Each fails with the switch off.
