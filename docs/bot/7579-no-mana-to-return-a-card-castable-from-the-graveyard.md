# No mana to return a card castable from the graveyard (#7579, S75)

Phyrexian Reclamation paid {1}{B} and 2 life to return a creature Muldrotha
already let the bot cast from the graveyard. Its row now declares `to_hand`,
and with `Config.ReturnRowSkipsCastable` (`castable_return_row.go`) an
activation that does nothing else ranks below the pass when every pick is
castable from the graveyard now (`castable_here`, or an alternative cost on
offer). Outside the bot's turn Muldrotha's permission is shut, so the view
does not say so and the row keeps its price. `BaselineConfig()` turns it off;
`heuristic-without:ReturnRowSkipsCastable` seats today's heuristic without it.
