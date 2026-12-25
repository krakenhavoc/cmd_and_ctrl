# A steal bounded by X is cast for the X it needs (#8259, S75)

Thieving Skydiver kicked takes "target artifact with mana value X or less". The
enumerator announced one X, the most the mana pays, and a policy only picks among
the moves it is given. So a Sol Ring cost all six mana, or the bot cast the
Skydiver unkicked.

With `Config.StealAtCheapestX` (on, `enter_steal_x.go`) any card that declares
`enters_steals_up_to_x`, on itself or on its kicker, is offered and priced at
more than one X. There is no check by card name; the Skydiver is the only card
that declares it today.

- **The moves.** The policy names the X values at which the steal takes something
  better than at every smaller X, through the hook Toxic Deluge uses
  ([#6711](6711-a-sweep-whose-x-is-paid-in-life.md)). The hook now also covers an X
  paid in mana. The enumerator checks that the mana pays each one.
- **The price.** The trigger's target is chosen after X is fixed (CR 603.3d), so
  each X is priced by the best permanent it could take now. An X past what that
  permanent needs costs 0.01 for each extra mana. That only breaks a tie: a larger
  X that takes something better keeps its price.
- **The turn plan.** The plan leaves out a cast with an optional cost, so it knew
  only the unkicked Skydiver and could prefer that, beside another spell, to a
  steal that left the mana for the same spell. It now tries the kicked cast at
  each X on offer, and counts the mana of a stolen rock as ramp.

The switch does nothing without `PriceEnterSteals`. `BaselineConfig()` turns it off,
and `heuristic-without:StealAtCheapestX` seats today's heuristic without it.
[Measurement](../bot-measurements/8259-a-steal-at-the-cheapest-x.md).
