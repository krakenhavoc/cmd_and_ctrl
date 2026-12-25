# A regrowth of a card castable from the graveyard (#7579, S75)

`Config.RegrowthSkipsCastable` (`castable_regrowth.go`). Greenwarden of
Murasa, Eternal Witness, Timeless Witness and Phyrexian Reclamation return
a graveyard card to the hand, and their rows declare no purpose, so every
card was priced by `cardValue`. The bot took back what it could already
cast from where it was: Woe Strider's escape over Cemetery Reaper and
Exhume (bot40, seed 7750006 turn 8), a creature under Muldrotha's
permission over Exhume and Mulch (7750005 turn 7), and Phyrexian
Reclamation's {1}{B} and 2 life for a Llanowar Elves Muldrotha could cast
(7750109 turn 8). The view says which cards the seat can cast from their
zone (`castable_here`, or an alternative-cost offer). Such a card of the
bot's own is already worth `FuelRecast` of a card in hand where it is
(fuel.go), so a return to the hand adds 1 − `FuelRecast` of its price.
That covers an undeclared pick of the bot's own graveyard card
(`cardTargetValue`) and a declared `to_hand` entry (`returnedToHandValue`).
`BaselineConfig()` turns it off; `heuristic-without:RegrowthSkipsCastable`
seats today's heuristic without it.
