# What the stack already does is not paid for twice (#9182, S75)

Three plays bought something an item already on the stack does. All three are in
`heuristic/doomed_twice.go`, are on in `DefaultConfig()` and off in
`BaselineConfig()`, and have their own switch and `heuristic-without:<Switch>` seat.

- `StackDoomReadsEachExile` (`config_stack.go`). Removal at a permanent that an
  enters trigger is exiling is worth nothing. The trigger is one whose source
  declares `enters_exiles_each_opponent`: Bronzebeak Foragers, Grasp of Fate.
- `TokenWaitsForSweep` (`config_timing.go`). An activation that only makes creature
  tokens waits while a sweep on the stack will take them, whoever cast it, and is
  made once the sweep has resolved. It does not wait when the row costs another
  permanent, when the bot is paid for deaths, or when the token may live: a partial
  sweep, one that spares a subtype, or damage under one of the bot's anthems.
- `CopyCountsOriginalSweep` (`config_bodies.go`). A copy of a sweep is priced on the
  board the original leaves. A second destroy is worth nothing. Damage and -N/-N add
  up, so a second Earth for 3 is paid for the 5/5 that only both kill. A copy of an
  opponent's one-sided sweep is paid for that opponent's board. When the original
  will be countered or picks a player, the copy keeps its whole price.

Measurements: [9182-what-the-stack-already-does.md](../bot-measurements/9182-what-the-stack-already-does.md).
