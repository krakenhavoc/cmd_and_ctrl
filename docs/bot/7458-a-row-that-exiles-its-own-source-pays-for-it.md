# A row that exiles its own source pays for it (#7458, S75)

`moves.go` charged a row that sacrifices its source (`selfSacrificeCost`)
and one that returns it to hand or puts it on the bottom of its library
(`selfReturnCost`, #2028). A row whose cost exiles its own source from the
battlefield ("Exile this enchantment: …", `exile_self` on a permanent) was
charged nothing. Enhanced Surveillance's "Exile this enchantment: Shuffle
your graveyard into your library." declares only `value`, so it priced the
flat `ActivateBase` (+0.50) with the enchantment free. In judged44 the bot
exiled it to shuffle two lands and Pile On into an 82-card library
(`judged-c371cfdd-1103-s2`). With `Config.ChargeExileSelf` (on,
`exile_self_cost.go`) such a row of the bot's own pays `selfSacrificeCost`
for the source, as a sacrifice of it does: its value, scaled by the chance
it is dying anyway, and nothing for a one-shot cracked with mana that would
go unused. As #4318, #7079 and #7438 did for a sacrifice, the charge needs
a source with another job: a creature, or a permanent with a static
ability row. Hourglass of the Lost's undeclared exile row is that card's
job and keeps its proxy (`TestHourglassWithCountersKeepsItsPrice`). A row
that also sacrifices its source is left to the sacrifice rule, and a card
exiled from a graveyard or a hand pays nothing here.
`BaselineConfig()` turns it off, and `heuristic-freeexileself` seats
today's heuristic without it.
