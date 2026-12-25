# What a creature cast does besides its body (#7653, S75)

A creature cast was priced by its card's size, keywords and declared enters
purpose, so of two creatures the bot took the better body. Five switches price
what five judged positions missed. `BaselineConfig()` turns each off, and
`heuristic-without:<Switch>` seats today's heuristic without it.

- `Config.PriceEnterEdicts` (`enter_edict.go`): an enters trigger that makes
  each player or each opponent sacrifice a creature (Merciless Executioner) is
  worth each opponent's cheapest creature that qualifies, less the bot's own
  cheapest when it sacrifices too. It is read off the row's label.
- `Config.PriceCountedBodies` (`cast_size.go`): a creature whose size is a
  count is cast at that count. It reads `size_counts` and the Tarmogoyf
  family's card types in all graveyards. Off the battlefield the view gives
  such a card no size. Pyrogoyf's damage as it enters is still not priced: the
  view does not say when its row fires.
- `Config.PriceOffspring` (`offspring.go`): a paid offspring cost is worth its
  1/1 copy and the copy's own enters effect. A legendary copy keeps only that
  effect. The turn plan still counts only the unpaid cast, so a second spell
  worth more than the copy gets the mana.
- `Config.ExtraBodiesBlock` (`extra_blockers.go`): at `Weights.DangerLife` or
  less, each copy or declared token a creature cast brings adds the crack-back
  it stops, 3.00 at most.
- `Config.PriceAttackDoubling` (`attack_doubling.go`): Kalonian Hydra's attack
  trigger is worth half of one doubling of the counters it enters with and
  those on the bot's creatures.
