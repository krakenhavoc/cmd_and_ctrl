# A God below its devotion (#6659, S75)

`Config.PriceGodDevotion` (`god_devotion.go`, on; off in `BaselineConfig`
and the arena's `heuristic-nogoddevotion`). A Theros God's "as long as
your devotion to <colours> is less than N, it isn't a creature" is
stamped on its static (`DevotionGateColors`, `DevotionGateThreshold`,
metadata the static never executes) and crosses as the card's
`creature_at_devotion`. The cast of a God was priced as the body its
printed type line names, so Heliod, Sun-Crowned was a three-mana 5/5
indestructible and outbid Adeline on curve. Now the bot counts its
devotion over its permanents' mana costs and the God's own (CR 700.5),
and below the threshold prices the cast as the card without the
creature type, power and toughness; its rows and statics are priced as
before.
