# A tap cost that sends the blockers away (#6791, S75)

At 10 life, in the beginning of combat, Captivating Vampire tapped all
five of the bot's Vampires to steal a 2/3 (#3615 round 11, Ds-9009 seq
2223, `judged-f3367ff6-2223-s0`). The five taps were charged a flat
blocker each (1.5 in all), and not the attack they gave up, because the
step was not the precombat main phase; the bot took 8 on the backswing.
`Config.TapKeepsBlockers` (`tap_keep.go`) charges an activation the
crack-back's cost with every creature it taps (its own {T} source, crew,
waterbend, "tap untapped creatures you control") taken from the bot's
blockers together, as `AttackKeepsBlockers` (#6608) charges an attacker.
What the taps were already charged (the flat blocker and the attack given
up) counts toward it, so a creature costs the larger of its attack and its
defence, not both. A creature tapped in the beginning of combat on the
bot's turn now gives up its attack, as in the precombat main phase (the
attackers are declared later, CR 508.1a). Off in `BaselineConfig` and as
the arena's `heuristic-notapkeep`. `TestATapCostPaysForTheBlockersItTaps`
pins the judged window, which now scores the activations below −20.

| run | tables | seeds | games | result | deals won both seatings (this / other / split) |
|---|---|---|---:|---|---|
| head to head, `--baseline heuristic-notapkeep` | A, B | 1000–1031 | 128 | 64 / 64, 50.0% (41.5–58.5), Elo +0 | 0 / 0 / 64 |
| head to head, `--baseline heuristic-notapkeep` | wide (D, E) | 1000–1031 | 128 | 61 / 59, 8 draws, 50.8% (42.0–59.6), Elo +6 | 1 / 0 / 59, 4 with a draw |
| against the pin | A, B | 1000–1031 | 128 | 86 / 42, 67.2% (58.7–74.7), Elo +124 | 27 / 5 / 32 |

On tables A and B the head to head is an exact mirror (every deck won
the same games either way; mono-white-weenie 12 / 12, mono-green-stompy
6 / 6), so the run against the pin is develop's on the same deals. On the
wide tables it changed one deal, won both ways by the change with
mardu-vampires (17 / 16). The 8 draws are table E games that hit the
wall clock in both seatings. The change is kept for the judged decision it
fixes, with no regression in games or the suite (825 of 1006 on develop
`a732e6c8d`, one more than develop).
