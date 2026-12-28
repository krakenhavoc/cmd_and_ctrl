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

The head-to-head is pending: it will be run once for #9463, #9468 and #9470
together.

## Not covered

- The game was not replayed.
- Token doubling is not priced as part of an engine, in a cost or in an edict.
- No position was added to the strength suite: its recipe takes a window captured
  from a game.
