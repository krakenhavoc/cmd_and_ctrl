# A card exiled with its source, traded for a token (#6665, S75)

Currency Converter's "{T}: Put a card exiled with this artifact into its
owner's graveyard. If it's a land card, create a Treasure token. If it's a
nonland card, create a 2/2 black Rogue creature token." was the flat
`ActivateBase`, the same as its {2} loot, so the bot looted with its last
two lands over a free 2/2 (`judged-8dc05ac1-1055-s1`). The row now declares
the trade (`exiled_card_for_token`), and with `Config.PriceExiledCardTokens`
(on, `exiled_card_tokens.go`) it is worth the best token its exiled cards
make, the price its prompt's pick already had (`convert_pick.go`). The loot
declares its draw and its discard. `BaselineConfig()` turns the switch off.
