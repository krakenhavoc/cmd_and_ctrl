# A mana creature's mana, and a token's death that pays more (#7732, #7723, S75)

Two prices `blockLossValue` left out, each its own switch, both on:

- **A blocker's mana** (`Config.BlockPricesManaCreatures`,
  `block_mana_creature.go`). `blockerLoss` priced a blocker by its body
  and rows, and a mana ability is neither, so at 40 life the bot chumped
  a 5/9 Salt Road Patrol with Gyre Engineer ({T}: add {G}{U}) for 0.45
  against 5 life worth 0.60 (`judged-051f7e10-2480-s1`). A blocker the
  bot loses now also costs its repeatable mana: `killedManaValue`, as
  #6763's `KillPricesManaCreatures` prices an opposing one's kill, while
  the bot still needs it, and `SpareManaSourceCost` once its other
  sources cover what its hand and commander want (`manaIsSpare`, the
  test `spare_mana.go`'s rocks use). So Elvish Mystic beside eight lands
  still chumps to keep Lord Windgrace off 2 (`blocks1-keep-windgrace-s0`),
  and a chump that keeps the bot alive outweighs either price.
- **A token's death that pays more than the token**
  (`Config.BlockDeathSurplus`, `block_death_surplus.go`). A lost blocker
  cost `max(loss - ownDeathCredit, 0)`: a death payoff could make the
  death free but never worth having. Under the bot's own Butcher of
  Malakir, a 1/1 Vampire token would not chump a 7/6 at 34 life
  (`judged-c4dd01c6-1379-s0`): the two edicts counted for nothing past
  the token's 0.87, and the 7 life lost to the counter Elenda gets. A
  creature token that is not a commander is now charged its loss less
  the credit even below zero, once, as one of the deaths the block adds.
  A card and a commander keep the floor, and a token dearer than its
  payoff is still charged the rest.

`heuristic-without:BlockPricesManaCreatures` and
`heuristic-without:BlockDeathSurplus` seat today's heuristic without each;
`BaselineConfig()` turns both off. Measurements:
[7732](../bot-measurements/7732-block-prices-mana-creatures.md),
[7723](../bot-measurements/7723-block-death-surplus.md).
