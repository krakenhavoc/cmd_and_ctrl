# A drain counted from the board is priced by the count (#7584)

`PriceCountedLifeLoss`, on by default. What it does is in [bot.md](../bot.md)
("A drain counted from the board is priced by the count").

Games: `boteval strength` against `heuristic-without:PriceCountedLifeLoss`, 16
deals played twice, seeds 7584000 to 7584015, at the four decks of the table the
issue's window came from. dsc-death-toll holds Ishkanah.

| Table | Games | Wins with | Wins without | Share (Wilson 95%) |
|---|---:|---:|---:|---|
| dsc-death-toll, m3c-creative-energy, mkc-deadly-disguise, blc-peace-offering | 32 | 16 | 16 | 50.0% (33.6–66.4%) |

No game stalled, and all 16 deals split between the two seatings. This shows no
harm at this size and cannot show a gain.

Strength suite: it passes with no known miss added or removed.
