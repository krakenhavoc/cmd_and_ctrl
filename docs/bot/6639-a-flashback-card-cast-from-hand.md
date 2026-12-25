# A flashback card cast from hand (#6639, S75)

`Config.PriceHandFlashback` (`hand_flashback.go`, on; off in
`BaselineConfig` and the arena's `heuristic-nohandflashback`). A cast from
hand is charged the card it spends (`Weights.Hand`), but a card with
flashback goes to the graveyard as a cast again. The wire now says so: a
hand card carries `flashback_cost` when its printed flashback is mana alone
([protocol.md](../protocol.md#a-hand-cards-flashback-cost-6639)). The cast is
credited what `fuelValue` would price that graveyard card at, less the
floor every graveyard card has: `FuelRecast` × (`Weights.Hand` + what the
card does when it resolves). Before, Strike It Rich on turn 1 was priced
+0.10 and passed in the first main phase (`judged-7f1eb202-49-s2`, whose
frozen view predates the field and so stays a known miss); it is now
+1.48. The leftover window of the second main phase already cast it, so
the change is mostly when, not whether.
