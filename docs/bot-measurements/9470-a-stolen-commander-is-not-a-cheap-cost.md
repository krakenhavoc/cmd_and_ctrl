# A stolen commander is not a cheap cost (#9470, S75)

2026-12-28 UTC, develop `7ab36e2a2` plus the branch. Switch:
`Config.SacrificeCostKeepsEngines` (`heuristic/sacrificed_engine_cost.go`, in
`config_permanents.go`; off = `heuristic-without:SacrificeCostKeepsEngines`). On in
`DefaultConfig`, off in `BaselineConfig`.

Seed 13570101, turn 9: at 33 life the bot sacrificed Chatterfang, Squirrel General,
an opponent's commander it had stolen with New Blood, as the X=1 of Chatterfang's own
"{B}, Sacrifice X Squirrels" to kill Warkite Marauder, a 2/1.

## Cause

Not a discount for being borrowed, which the issue suspected: `sacrificeCost`
charged Chatterfang its whole board value, and nothing in it reads the owner. Two
things were missing:

- `OutletChargesCommander` (#8554) adds the commander's worth only for a commander
  the bot owns.
- What a creature makes (`engineLoss`) was charged in an edict's pick, not in a
  cost.

Both are now charged. A stolen commander costs `CommanderBonus` (1.50) and one
`CommanderTax` (1.00), the charge for the bot's own never cast before. On this board
that charge does all the work: `engineLoss` reads zero for Chatterfang, whose token
doubling is not declared as a yield.

## Tests

`TestHeuristicKeepsAStolenCommanderFromASmallKill` builds the board on the engine. The
bot passes, and with the switch off it makes the logged move. The charge is 2.50 and
the logged price was +2.20, **so the real window passes by about 0.30**; a dearer
target than the Marauder would still be worth it.

Guards, in `TestSacrificedStolenCommanderIsCharged`: a commander stolen for good is
charged, this turn or earlier. One stolen until end of turn, or that a waiting
trigger sacrifices at the end step, is priced as before, and so is a stolen
creature that is no commander and makes nothing.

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
- Token doubling is not priced as part of an engine, in a cost or in an edict.
- No position was added to the strength suite: its recipe takes a window captured
  from a game.
