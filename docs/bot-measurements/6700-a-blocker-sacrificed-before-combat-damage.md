# A blocker sacrificed before combat damage (#6700, S75)

`judged-babdf269-1398-s1` (round 9): in the declare blockers step the
bot sacrificed its blocking Meren of Clan Nel Toth to Umbral Collar
Zealot for one surveil. Meren dies in combat anyway, which is why
sacrifice.go's "dying anyway" bar took it. But dying now, it fired the
attacking seat's Cordial Vampire before damage: a +1/+1 counter on each
of five unblocked Vampires at the bot. `Config.EarlyDeathGrowth`
(`early_death_growth.go`) keeps such a sacrifice off that bar when an
opposing `death_payoff` row that sees any creature die declares
`team_counters` and its controller has a matching attacker at the bot that
nothing blocks or that tramples. The position passes; its known-misses
line is removed. `TestBlockerIsNotSacrificedIntoCordialVampire` fails with
the switch off. Off in `heuristic-earlydeaths`. Yahenni's own counter is
not declared, so it is not counted.

Develop `4d39eb5f7` plus this change, 2026-12-21 UTC, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened,
lockstep, rotation, turn budget 60, Wilson 95% intervals, no stalls. The
mixed tables are #3615 round 12's M1–M8 as explicit `--tables` lineups.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-searchdecks`, curated A–C | 91000–91023 | 144 | 72 / 72, 50.0% (41.9–58.1), Elo +0 | 0 / 0, 72 split |
| `boteval strength` against the pin, mixed M1–M8 | 93000–93003 | 64 | 33 / 31, 51.6% (39.6–63.4), Elo +11 | 5 current, 4 pinned, 23 split |
| the same deals, `heuristic-searchdecks` against the pin | 93000–93003 | 64 | 33 / 31, the same; every game the same winner, one on another turn | 5 / 4, 23 split |
| strength suite | | 1038 positions | 915, no new miss; the pin 457 | |

The rule did not fire in these games: a library a few cards from empty is
rare inside the turn budget. It is kept for the clearly wrong pick it
removes, with no change in games or the suite.
| head to head against `heuristic-noblocktargetdrains`, mixed M1–M8 | 86000–86007 | 128 | 64 / 64, 50.0% (41.5–58.5), Elo +0 | 0 / 0, 64 split |
| `boteval strength` against the pin, mixed M1–M8 | 85000–85003 | 64 | 30 / 64, 46.9% (35.2–58.9), Elo −22 | 3 current, 5 pinned, 24 split |
| the same, develop's behaviour | 85000–85003 | 64 | 30 / 64, 46.9% (35.2–58.9), Elo −22 | 3 current, 5 pinned, 24 split |
| strength suite | | 1038 positions | 915, the same as develop, no new miss (pin 457) | |

Against the pin every game has develop's winner; one (M7 seed 85000,
second seating) ends on turn 13 instead of 22. The games cannot tell; the
change is kept for the combat it no longer calls survivable.
