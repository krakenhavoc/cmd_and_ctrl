# Sacrifice a land, or hand the creature over (#7496)

`Config.PriceControlTax` (`control_tax.go`): Custody Battle's upkeep pick
is priced by what each branch gives up. In data52's games the bot
sacrificed a land every upkeep to keep a 2/1 or a 1/1.
`control_tax_test.go` holds seed 7560102 A's turn-3 board (Knight of Glory
goes, the land stays), a 5/5 flier worth the land, a spare land out of
nine, and a prompt that declares nothing.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-controltaxpaid` on data52's table 1 (ta11c-03-rg, ta11c-05-wb, ta11c-15-wbg, ta11c-19-urg, which plays Custody Battle), both seatings, rotated, lockstep | 7560100–7560131 | 64 | 31 / 64, 48.4% (36.6–60.4); pairs 1 / 2 / 29 split; 6 of 32 deals play out differently |
| `boteval strength --seeds 8` against the pin, with the switch on and off | 1000–1007 | 48 | 26 / 48 on both, 54.2% (40.3–67.4), Elo +29, pairs 5 / 3 / 16; all 48 games the same winner on the same turn |

No suite position changes. The games cannot tell it from noise: it is one
card in one of the four decks. It is kept because it removes a clearly
wrong decision with no regression in the games or the suite.
