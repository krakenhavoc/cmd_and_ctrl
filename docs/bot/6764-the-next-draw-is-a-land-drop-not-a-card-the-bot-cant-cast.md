# The next draw is a land drop, not a card the bot can't cast (#6764, S75)

Ordering its own library's top (Brainstorm's put-back, Ponder), the bot put
the better card first whether or not it could cast it. With
`Config.LandOnTopOfUncastable` (`top_order.go`) a top card whose mana value is
more than the bot's mana sources is worth nothing there when a land lies under
it and the hand holds no other land, so the land is drawn first.
`DrawFitsMana` (#7331) already prices a card three or more mana out of reach
as a late land; this rule adds the cards one or two short.
`BaselineConfig()` turns it off; `heuristic-topuncastable` seats today's
heuristic without it.
