# An edict spares the creature that holds an opponent's card (#9468, S75)

2026-12-28 UTC, develop `7ab36e2a2` plus the branch. Switch:
`Config.ChargeFreedExiles` (`heuristic/freed_exiles.go`, in
`config_permanents.go`; off = `heuristic-without:ChargeFreedExiles`). On in
`DefaultConfig`, off in `BaselineConfig`.

Seed 13570501, turn 10: The Eldest Reborn and its copy took two creatures of the
bot's. It gave up Bronzebeak Foragers, which held an opponent's Florian, Voldaren
Scion in exile, and kept Charismatic Conqueror, a 0/1 without abilities under
Darksteel Mutation. Florian came back.

## Cause

The exile was priced when the Foragers were cast and never again. No price of
giving up the bot's own permanent read the open return that `delayed_triggers`
lists for it. Now the edict's pick, a sacrifice as a cost, the enumerator's order,
an `own_permanents` pick and the holder's death in combat all do.

## Tests

`TestHeuristicKeepsTheForagersThatHoldAnOpponentsFlorian` plays both picks on the
engine, with the exile made by the card's own effect:

| switch | sacrificed | Florian |
|---|---|---|
| off | the Foragers among the two | back |
| on | Charismatic Conqueror, Tributary Instructor | in exile |

Guards: with a Florian of the bot's own the two picks are the same with the switch
on and off (`TestHeuristicChargesNothingForItsOwnExiledCard`), and
`TestFreedExilesPrice` holds the price at zero for the bot's own card, a token
that is gone, a card bound for a graveyard, a return at an end step and another
permanent's return, and that the holder's death in combat is charged the same.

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
- A return tied to another object than the permanent that made it is not read.
- A creature the bot's own Sower holds is still left out of an edict's price.
- No position was added to the strength suite: its recipe takes a window captured
  from a game.
