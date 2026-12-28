# A target that leaves by itself (#9465, S75)

2026-12-28 UTC, develop `0b5e98ee3` plus #9467's commit and this change. Switch:
`Config.TargetsPriceLifespan` (`heuristic/lifespan_target.go`, in `config_answers.go`;
off = `heuristic-without:TargetsPriceLifespan`). On in `DefaultConfig`, off in
`BaselineConfig`.

Card data: a partial dump (one printing of each arena deck's card, its tokens and the
basics). The issue's board came up on its seed.

## Board and cause

Seed 13570700, turn 6, m3c-eldrazi-incursion at 19 life with Ugin, the Ineffable at 4.

| Ugin's ability | off | on |
|---|---:|---:|
| -3 at Deep Forest Hermit, 2 time counters | **+7.24** | +0.85 |
| -3 at Exploration Broodship | +6.55 | **+6.55** |
| -3 at Ulvenwald Hydra | +5.21 | +5.21 |
| +1 | +2.29 | +2.29 |

As the issue says, nothing read the counters: the Hermit had its full price, most of it
its Squirrels' anthem. It had one turn of its controller's left.

The wire sent the time counters and vanishing's sacrifice trigger, but nothing for
fading: rows of a trigger that carries a keyword are left out. Fading's is now listed in
`ability_rows`, as cumulative upkeep's is, so a player also sees it on the tile's
ability chips. "Four turns" is a judgement, not a fitted number.

## Tests

`lifespan_target_internal_test.go`, on the recorded window:

- `TestRemovalSkipsTheVanishingHermit`: with the switch off the -3 goes at the Hermit;
  with it on, at the Broodship.
- `TestTargetPriceFollowsTheCountersLeft`: more counters, higher price; whole at 12, or
  once the abilities are lost.
- `TestTurnsLeftReadsVanishingAndFading`: 15 cases, the two keywords' last counters
  included.
- `TestVanishingCreatureThatDecidesTheGameKeepsItsPrice`: a next attack that kills the
  bot, an attack under way, the last blocker before a kill.
- `TestVanishingAndFadingAreListedAsRows` (`cards/effects/tests/ex`): every catalog card
  with either keyword lists its row.

## Strength suite

`strength --no-games`, 2968 positions with the new `vanishing-target-*`: 2778 on, 2777
off. The new position is the only one that changes.

**Head to head**, the six switches of #9463, #9465, #9466, #9467, #9468 and #9470 on
against all six off, partial card dump, seeds 9463000–9463023, 0 stalls:

| table | games | switches on | 95% CI |
|---|---:|---:|---|
| `blc-peace-offering`, `m3c-tricky-terrain`, `m3c-eldrazi-incursion`, `otc-quick-draw` | 48 | 25 (52.1%) | 38.3%–65.5% |
| `mkc-deadly-disguise`, `mkc-blame-game`, `lcc-blood-rites`, `lcc-veloci-ramp-tor` | 48 | 24 (50.0%) | 36.4%–63.6% |
| both | 96 | 49 (51.0%) | 41.2%–60.8% |

No difference detected. In 45 of the 48 deals the same chair won both seatings, so the
switches rarely decided a game, and how often each one fired was not counted.
