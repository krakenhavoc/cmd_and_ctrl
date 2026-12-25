# A drain by devotion (#6724, S75)

Gray Merchant of Asphodel's enters drain ("each opponent loses X life,
where X is your devotion to black") declared nothing, so the kill search
(`lethal_search.go`) and the finisher price (`finisher.go`) never saw
it: with the last opponent on 3 and four black pips on the board, the
bot recast Syr Konrad and lost (#3615 round 9, A 5008 sw). The card now
declares `Purpose.DevotionDrain` (`"B"`, refused off the
card or outside WUBRG), and with `Config.DevotionDrains` (on,
`devotion_drain.go`) the bot counts it as CR 700.5 does once the card is
on the battlefield: the colour's symbols in the mana costs of its
permanents, the card's own included. The count is each opponent's loss
in the kill search, and the drain's price is Exsanguinate's
(`xDrainCastValue`). `BaselineConfig()` turns it off;
`heuristic-nodevotiondrains` seats today's heuristic without it.
