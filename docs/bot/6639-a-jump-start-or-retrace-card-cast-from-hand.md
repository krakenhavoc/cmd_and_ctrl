# A jump-start or retrace card cast from hand (#6639, S75)

`Config.PriceHandRecastDiscard` (`hand_flashback.go`, on; off in
`BaselineConfig` and the arena's `heuristic-nohandrecast`). The sibling of
`PriceHandFlashback` for the two graveyard casts that also discard a card:
a hand card carries `jump_start_cost` or `retrace_cost`
([protocol.md](../protocol.md#a-hand-cards-jump-start-and-retrace-costs-and-a-graveyards-dredge-6639-6900)).
The second cast pays its own card, so the cast from hand is credited
`FuelRecast` × what the card does when it resolves, without flashback's
`Weights.Hand` share: less than a flashback card, more than a card with
neither.
