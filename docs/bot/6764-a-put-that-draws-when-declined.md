# A put that draws when declined (#6764, S75)

"You may put a land card from your hand onto the battlefield. If you don't,
draw a card" (Hakbal of the Surging Soul, and Kynaios and Tiro of Meletis'
offer to an opponent) was answered as if "no" gave nothing, so the bot put
its ninth land instead of drawing. The prompt now carries `decline_draws`,
and `Config.PriceDeclineDraws` (`puts.go`) adds the draw to choosing
nothing: a card each at `Weights.Hand`, less an opponent's draw punishers,
refused when it would be the bot's life or its library can't cover it. A
land that a card in hand still needs (`rampFor`) is put as before. `BaselineConfig()`
turns it off; `heuristic-declinedrawsfree` seats today's heuristic without it.

Which land it is counts too. With `Config.PutSeesLandSubtype`
(`put_landfall.go`) a landfall row that pays only for a land subtype pays in
full for a land with it and nothing for one without, where every land offered
used to earn the row's average over the bot's lands. Hazezon, Shaper of Sand
now declares its two Sand Warriors for a Desert, so beside it a Desert is put
and a Mountain is kept for the card. `BaselineConfig()` turns it off;
`heuristic-putlandshare` seats today's heuristic without it.
