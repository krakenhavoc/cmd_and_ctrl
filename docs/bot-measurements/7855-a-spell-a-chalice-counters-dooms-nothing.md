# A spell a Chalice trigger counters dooms nothing (#7855, S75)

`TriggeredAbility.CountersEventSpell` declares a cast trigger that counters
the spell that triggered it. `StackItemView.counters_spell` names that
spell. `Config.DoomSkipsCounteredSpells` (`doom_countered.go`; off =
`heuristic-without:DoomSkipsCounteredSpells`) leaves that spell out of the
dying-anyway doom read unless it can't be countered.

| measurement | result |
|---|---|
| strength suite | 2392 / 2751 on develop `bb5e82b69` and on the branch (pin 821), no position changed |
| head to head, switch on vs off, two seats each, rotated, seeds 7855000–7855011, turn budget 40, judged59's table `m3c-tricky-terrain, mkc-deadly-disguise, lcc-blood-rites, blc-peace-offering` (lcc-blood-rites has Chalice of the Void) | 12 / 24, 50.0% (29.9–70.1), pairs 0 same / 12 split, 0 stalls |
| `boteval strength --seeds 4` vs the pin (curated) | 15 / 24 (62.5%, 42.7–78.8), Elo +89, pairs 5 / 2 same, 5 split; all 24 games identical to develop `bb5e82b69` |

The first run reported four stalls on seeds 7855005 and 7855006. They were
the 10-minute per-game wall clock on a loaded machine (each ran 11 to 12
minutes while the tests and the linter shared its four cores). Replayed alone
with `-wall 30m`, all four finish: 7855005 at turn 8 and 7855006 at turn 12,
each split by seat. Develop plays the same four deals to the same winners on
the same turns. The table above counts the replays.

No difference is detectable in games. The case for the switch is the
real-engine test, `TestChaliceCountersSwordsSoTheBearsAreNotDyingAnyway`
(`botarena/chalice_doom_test.go`). With the switch on, the bot keeps the
Bears that Swords to Plowshares targets under a Chalice trigger. With it
off, it sacrifices them to Viscera Seer "dying anyway".
