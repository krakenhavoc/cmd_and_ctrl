# Board wipes

A purpose's `sweep` names what it removes (`matches`), how (`destroy`,
`exile`, `bounce`, `damage`, `minus`, `sacrifice`) and, for damage and
−N/−N, how much. With `PriceSweeps` on, a wipe is worth the change it
makes to the bot's own score (`sweepValue`):

```
ScoreEval(with the swept permanents removed) − ScoreEval(now) − Hand
```

`ScoreEval` weighs the opposition by `OpponentMean` and `OpponentMax`,
so a wipe into the table's leader is worth a lot, and a wipe into the
bot's own winning board is worth less than nothing.
Heads-up the last opponent is counted once, as the bot's own board is
([#8116](8116-heads-up-the-last-opponent-counts-once.md)).

- A destroy sweep spares an indestructible permanent.
- Damage and −N/−N spare a creature whose toughness is above the amount.
- A bounce takes half a permanent's value, because it comes back, and
  all of a token's.
- A sweep marked `partial` takes half of each permanent it matches,
  because the view does not say which ones it spares.
- `opponents_only` spares the bot's own permanents.
- `keeps_one_of_each_type` (#7399, #3615 judged37: Liliana, Dreadhorde
  General's −9) is a sacrifice of all permanents, declared `partial`, in
  which each affected player keeps one permanent of each type. With
  `Config.PriceKeepOneOfEach` (`keep_one.go`) it takes every permanent but
  each player's most valuable artifact, battle, creature, enchantment,
  land and planeswalker, instead of half of each. `BaselineConfig()` turns
  it off; `heuristic-keeponeflat` seats today's heuristic without it.
- `returns` (#7682) is what the sweep gives the players whose permanents it
  takes. With `Config.PriceSweepReturns` (`sweep_returns.go`) each player's
  loss is less by it: a creature token at its body, a card at `Hand`, a land
  at `ManaSource`, for each permanent taken (half for a `partial` sweep) or
  once with `per_player`. `total_power_counters` is one token as big as the
  power that player lost. Oversimplify, priced as a clean wipe (+12.52),
  leaves each opponent a Fractal of all the power it took, so the bot plays
  Island for Kodama of the East Tree instead (`judged-bbfde25a-920-s3`, with
  the declaration on its card). An opponent's sweep on the stack is read the
  same way, and the tokens block a swing planned after the bot's own.
  `BaselineConfig()` turns it off; `heuristic-without:PriceSweepReturns`
  seats today's heuristic without it.
  [Measurement](../bot-measurements/7682-what-a-sweep-gives-back.md).
- A counted amount (`amount_counted`, #6703) is counted on today's board
  with `CountSweeps` on (`sweep_count.go`): the bot's permanents of
  `count_subtype` (Olivia's Wrath's Vampires, Mutilate's Swamps), its
  artifact creatures (Battle of Wolf 359), its domain (Planar Despair,
  Drag to the Bottom's 1 plus), the power of the creature the move
  targets (Showstopping Surprise, Chandra's Ignition), or its own
  graveyard: the card types
  among its cards (Deluge of Doom) or its permanent cards (Terror Tide),
  round 11 (#6755). Swarmyard Massacre counts and spares any of four
  subtypes, plus the 2 Squirrels it makes first (#7974). The sweep then
  spares what it names:
  `spares_subtype` (the Wrath's Vampires) and, with `spares_target`, the
  creature it targets. Before, these sweeps read the move's X, which they
  announce none of, and removed nothing.
- `damages_opponents` (Chandra's Ignition, Soul Immolation, #7655): with
  `Config.PriceSweepOpponentDamage` on (`sweep_opponent_damage.go`), the
  sweep's X or counted damage to each opponent is priced by `giftsValue`,
  as every declared damage is: the points, the premium for a seat in danger,
  `LethalBonus` for a seat it kills. The kill search counts it as damage to
  each opponent, and lets the creature that `spares_target` spares attack
  after the sweep. Off in `BaselineConfig()`;
  `heuristic-without:PriceSweepOpponentDamage` seats today's heuristic
  without it. [Measurement](../bot-measurements/7655-a-decking-mill-and-a-sweeps-damage.md).
- A triggered sweep on the stack (#7803, judged56) is read where a spell's
  is, with `Config.StackTriggerSweeps` (`trigger_sweep.go`): the "dying
  anyway" share of a sacrifice and the doom a permanent is first seen
  under. `aiseat.TriggeredItemSweep` reads the item's row's own `sweep`
  (a saga chapter), or else its source's card-level sweep when that
  source has one bare triggered row and the item names it (Bane of
  Progress, Whiptongue Hydra). Layer A's value-only rule escalates under
  such an item. Before, Bane of Progress's enters trigger doomed nothing,
  and the bot passed a free sacrifice outlet with its artifacts about to
  die. `BaselineConfig()` turns it off;
  `heuristic-without:StackTriggerSweeps` seats today's heuristic without
  it. [Measurement](../bot-measurements/7803-a-triggered-sweep-dooms-what-it-takes.md).

A wipe gets no `SpellFloor`.
