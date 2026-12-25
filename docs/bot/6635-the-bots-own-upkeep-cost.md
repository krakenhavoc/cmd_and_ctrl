# The bot's own upkeep cost (#6635, S75)

A mana "unless you pay" was paid whenever it could be, which is right for
an opponent's tax nothing weighs and wrong for the bot's own upkeep: a
Mystic Remora on four age counters (cumulative upkeep, CR 702.24a)
tapped every land and left one mana with seven cards in hand
(`judged-6a5b4daa-711-s1`). With `Config.PriceOwnUpkeep` (on,
`upkeep_cost.go`) a mana "unless you pay" that the bot's own permanent
asks in the bot's own upkeep is weighed as an opponent's draw-step tax
is (`tax_before_main.go`): the mana it can make now, plus a land drop,
is filled with the casts in its hand, worth most first, once with the
cost paid and once without. The decline loses the permanent, at what
sacrificing it costs (`sacrificeLoss`); when paying costs the turn's
casts more, the bot declines. `BaselineConfig()` turns it off;
`heuristic-paysupkeep` seats today's heuristic without it. The
measurement is in
[the measurement](../bot-measurements/6635-the-bots-own-upkeep-cost.md).
