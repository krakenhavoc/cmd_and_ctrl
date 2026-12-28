# A bot never concedes its Two-Headed Giant teammate's game (#9441, S75)

2026-12-28 UTC, develop `61f5669da` plus #9306 and this change. Switch:
`Config.ConcedeSparesTeammate` (`heuristic/concede.go`, in `config_general.go`; off =
`heuristic-without:ConcedeSparesTeammate`). On in `DefaultConfig`, off in
`BaselineConfig`.

At a Two-Headed Giant table a team leaves together when one player concedes
(CR 810.8b). The concede rule read only the bot's own hand and creatures, so a bot with
nothing left at 3 life conceded for a teammate with a full board. Now it doesn't
concede while a teammate is in the game. Free-for-all and Emperor tables play as
before.

`TestHeuristicNeverConcedesItsTeammatesGame` plays that board through the production
runner: a team at 3 life, the bot with only lands, its teammate with three 5/5s. With
the switch off the team loses by concession; with it on, both are still in at round 8.

## Games

`arena --two-headed-giant --rotate --lockstep --block-grace 0 --turn-budget 40`, two
seats with the switch against two without, on a partial card dump (the arena decks'
cards, their tokens and the basics).

| decks | seeds | with the switch | concessions |
|---|---|---|---:|
| `boros-voltron`, `izzet-spellslinger`, `orzhov-aristocrats`, `simic-ramp` | 9441001–9441024 | 14 / 24 | 0 |
| `mono-red-aggro`, `gruul-counters`, `esper-control`, `orzhov-aristocrats` | 9441002–9441025 | 12 / 24 | 0 |

**No game ended by a concession**: of the 96 seats that lost, 92 lost to life and 4 to
commander damage. The switch only stops a concession, so it changed nothing here and
the split is chance. The evidence for it is the test.
