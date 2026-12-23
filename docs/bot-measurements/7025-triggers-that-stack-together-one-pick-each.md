# Triggers that stack together, one pick each (#7025, S75)

With `SpreadTriggerPicks` a trigger of the bot's own does not aim at a pick
an item of its own already takes, on the stack or announced in the pending
batch (`spread_triggers.go`). `spread_triggers_test.go` pins the issue's
three windows: Hullbreaker Horror's second bounce goes at Meren once the
first is announced at Mondrak (53010 B turn 28), Omnath's second 3 at
Elspeth once the first kills The Eternal Wanderer (53106 A turn 47), and
Coercive Recruiter's second steal at Hakbal once the first takes Thassa
(54106 A turn 29). `heuristic-nospreadtriggers` repeats each pick.

Develop `4d39eb5f7` plus this change, 2026-12-21 UTC, the `work/s82-cards`
dump with its 35 `reversible_card` printings flattened, lockstep, rotation,
turn budget 60:

| run | tables | seeds | games | result | deals won both seatings |
|---|---|---|---:|---|---|
| head to head, `--baseline heuristic-nosacpunishers` | precon blc (the Apothecary's table) | 91000–91023 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0 | none: 24 split |
| head to head, the same | precon blc | 91024–91119 | 192 | 95 / 97, 49.5% (42.5–56.5), Elo −4 (−53 to +45) | 1 current, 2 baseline, 93 split |
| the issue's deal against the pin | precon blc | 54000 | 2 | 1 / 1; `heuristic-nosacpunishers` 0 / 2, as filed | the swapped seating flips to current |
| against the pin, this change | mixed M1–M8 | 93000–93003 | 64 | 33 / 31, 51.6% (39.6–63.4), Elo +11 | 5 current, 4 pinned, 23 split |
| against the pin, develop (`heuristic-nosacpunishers`), same deals | mixed M1–M8 | 93000–93003 | 64 | 33 / 31, every game the same | the same |

Strength suite: 915 of 1038, the same as develop, no new miss. The window is
rare (one deck holds the Apothecary), so the games cannot tell; the change
is kept for the game it stops throwing away. The auto-tapper already spends
a source that sacrifices itself last (`autotap.go` `lastResort`), so a
Treasure is cracked only when nothing else pays.
| head to head, `--baseline heuristic-nospreadtriggers` | wide B (Omnath, Hullbreaker), precon lcc (Coercive Recruiter) | 94000–94047 | 192 | 96 / 96, 50.0% (43.0–57.0), Elo +0; wide B 49 / 47, lcc 47 / 49 | 2 current, 2 baseline, 92 split |
| against the pin, this change | mixed M1–M8 | 93000–93003 | 64 | 33 / 31, 51.6% (39.6–63.4), Elo +11 | 5 current, 4 pinned, 23 split |
| against the pin, develop, same deals | mixed M1–M8 | 93000–93003 | 64 | 33 / 31, every game the same | the same |

Strength suite: 915 of 1038, the same as develop, no new miss. The games
cannot tell; the change is kept for the fizzled triggers it removes.
Threaten clauses (Coercive Recruiter) still declare no purpose, so a God
below devotion is still priced as a creature to steal: left on #7025.
