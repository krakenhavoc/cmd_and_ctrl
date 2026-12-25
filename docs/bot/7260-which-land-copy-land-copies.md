# Which land Copy Land copies (#7260, S75)

A `copy_target` pick priced every untapped land alike, so Copy Land copied
the first one offered: a fifth Forest over the blue source the hand needed.
With `Config.PriceCopiedLand` (`copy_land.go`) a prompt that offers only
lands prices each as the bot's own: one mana source, one more for each mana
past the first it makes, `searchColorFit` for its colours, and a fifth of the
board price of its ability rows, leaving out the drawbacks ("Enters tapped.",
City of Brass's damage). A Tron piece counts what it would make beside the
bot's own pieces and what it adds to them, read from its mana row's label and
the bot's land types. A bounce land's second mana is not counted, since it
costs a land drop. A prompt that offers other permanents too keeps
the old price. `BaselineConfig()` turns it off;
`heuristic-copylandflat` seats today's heuristic without it.
