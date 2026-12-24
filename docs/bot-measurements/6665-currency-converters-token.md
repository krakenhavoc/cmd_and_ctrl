# Currency Converter's row is worth the token it makes (#6665, S75)

`Config.PriceExiledCardTokens` (`exiled_card_tokens.go`; off =
`heuristic-without:PriceExiledCardTokens`). Currency Converter's "{T}: Put a
card exiled with this artifact into its owner's graveyard" makes a Treasure
for a land card and a 2/2 for any other. It was the flat `ActivateBase`, the
same as its {2} loot, so the bot looted with its last two lands over a free
2/2 (`judged-8dc05ac1-1055-s1`). The row declares the trade
(`exiled_card_for_token`) and is priced as the best token its exiled cards
make.

The judged position predates the declaration and the `exiled_with` link, so
its frozen view gained the keys a live view now sends for the Converter and
the card under it. It passes and leaves the known misses.
`TestAConverterRowIsWorthItsToken` compares the row with the switch on and
off.

Measured on develop `49d9f4dbb0` with this change, #7681, #7682 and #7684,
lockstep, rotation, turn budget 60, Wilson 95% intervals.

| run | seeds | games | result |
|---|---|---:|---|
| head to head against the switch off: mkc-revenant-recon, blc-family-matters, m3c-graveyard-overdrive, otc-grand-larceny | 666500–666505 | 12 | 5 / 7 |
| the same: mkc-revenant-recon, dsc-death-toll, blc-animated-army, lcc-blood-rites | 666500–666505 | 12 | 6 / 6 |
| **both tables** | | 24 | **11 / 13, 45.8% (27.9–64.9); pairs 0 / 1 / 11 split** |

No games against the pin were played. The games show no difference: one deal
of twelve went to the switch-off side both ways. The change is kept because
it fixes the judged window with no new miss in the suite.
