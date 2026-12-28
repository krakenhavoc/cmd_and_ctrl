# A commander shrunk this turn is not the cheapest to give up (#9463, S75)

2026-12-28 UTC, develop `7ab36e2a2` plus the branch. Switch:
`Config.FuelReadsLastingBody` (`heuristic/lasting_fuel.go`, in
`config_answers.go`; off = `heuristic-without:FuelReadsLastingBody`). On in
`DefaultConfig`, off in `BaselineConfig`.

Seed 13570302, turn 8: Finality had put the bot's commander Ulalek, a 2/5, at -2/1
until end of turn when Artisan of Kozilek's Annihilator 2 asked for two
permanents. All 12 pairs offered held Ulalek, and the bot gave it up with Thought
Vessel, keeping eight lands.

## Cause

The enumerator orders the bot's permanents by `CostFuelPrice` and offers the first
`MaxExpansionPerSource` (12) pairs of that order. The price read the shrunk body
and charged no recast, so Ulalek came first and was in every pair. The pick among
the pairs (`ownPermanentsValue`) had the same two gaps, but by then there was
nothing better to pick.

The wire did not say how long a size change lasts. `CardView` now carries
`temporary_power` and `temporary_toughness` (`game.TemporaryPTForEffect`), beside
`temporary_keywords`.

## Tests

`TestHeuristicPaysAnnihilatorWithLandsNotItsShrunkCommander` builds the board on
the engine with the runner's own ordering hooks:

| switch | pairs offered with Ulalek | given up |
|---|---|---|
| off | 12 of 12 | Ulalek and a land |
| on | 1 of 12 | two lands |

Two parts of that board are the test's, not the issue's:

- **Ulalek is tapped.** The issue does not say. Untapped, the -2/1 body is priced
  1.05 against a land's 1.00, and the bug does not show.
- **Two of the lands are Wastes.** With eight coloured basics and the switch on the
  bot keeps Ulalek but gives up a land and Thought Vessel, not two lands, because
  the color a land makes is charged on top (`landGiveUpColors`). That charge is
  left alone.

Guards, in `heuristic/lasting_fuel_test.go`: a shrunk commander that removal is
exiling is still cheaper than a land; the price is the unshrunk body's and grows
with the tax; a temporary growth keeps its price.

## Strength

| run | result |
|---|---|
| `strength --no-games`, all three switches on | 2776 / 2965 |
| the same with all three off | 2776 / 2965, the same misses |

The three were not run one by one. **The suite shows no difference**: it has no
position that turns on this.

**Head to head**, the six switches of #9463, #9465, #9466, #9467, #9468 and #9470 on
against all six off, partial card dump, seeds 9463000–9463023, 0 stalls:

| table | games | switches on | 95% CI |
|---|---:|---:|---|
| `blc-peace-offering`, `m3c-tricky-terrain`, `m3c-eldrazi-incursion`, `otc-quick-draw` | 48 | 25 (52.1%) | 38.3%–65.5% |
| `mkc-deadly-disguise`, `mkc-blame-game`, `lcc-blood-rites`, `lcc-veloci-ramp-tor` | 48 | 24 (50.0%) | 36.4%–63.6% |
| both | 96 | 49 (51.0%) | 41.2%–60.8% |

No difference detected. In 45 of the 48 deals the same chair won both seatings, so the
switches rarely decided a game, and how often each one fired was not counted.

## Not covered

- The game was not replayed.
- "Has base power and toughness 0/1 until end of turn" (Warkite Marauder) is not in
  the new fields, so such a creature is still priced at 0/1. Nor is a shrink on a
  creature whose power and toughness are switched or fixed.
- An edict's pick (`sacrificeLoss`) still reads the shrunk body, though it already
  charged the commander's recast.
- No position was added to the strength suite: its recipe takes a window captured
  from a game.
