# #7696: Selective Obliteration names the colour it keeps (data57)

**Change.** `Config.PriceColorKeep` (`aiseat/heuristic/color_keep.go`; off =
`heuristic-without:PriceColorKeep`). The prompt in question is a benefit
`choose_color` prompt whose source on the stack is a partial exile or destroy
sweep of all permanents: Selective Obliteration's declared
`Sweep{all_permanents, exile, Partial}`. It is now priced by the
`permanentValue` of the bot's own permanents of exactly that one colour, and the
hand's need only breaks ties. Before, `colorChoiceValue`'s benefit arm let the
hand lead, and its board share counted a multicoloured permanent under each of
its colours. But Selective Obliteration exiles a multicoloured permanent
whatever its controller names.

**The miss.** data57's seed 7800205, turn 5 (`m3c-eldrazi-incursion,
otc-quick-draw, blc-squirreled-away, lcc-explorers-of-the-deep`):

- Seat 2 named green for the green cards in its hand and lost its mono-black
  9/10 Fandaniel. Its black-green Hazel went either way.
- Seat 3 named green and lost its mono-blue Benthic Biomancer.

Replayed on the branch, seat 2 names black and seat 3 names blue (`keep B`,
`keep U`).

| run | decks | seeds | games | result | Wilson 95% | pairs (on / off / split) |
|---|---|---|---:|---|---|---|
| head to head, switch on vs off, both seatings, rotated, lockstep, `GOMAXPROCS=1` | otc-quick-draw, blc-squirreled-away, lcc-explorers-of-the-deep, m3c-eldrazi-incursion | 7801000–7801015 | 32 | 16 / 32 | 33.6–66.4% | 0 / 0 / 16 |
| | m3c-eldrazi-incursion, otc-most-wanted, blc-family-matters, dsc-endless-punishment | 7801100–7801115 | 32 | 16 / 32 | 33.6–66.4% | 0 / 0 / 16 |
| | mkc-deep-clue-sea, m3c-eldrazi-incursion, lcc-ahoy-mateys, otc-desert-bloom | 7801200–7801215 | 32 (1 draw) | 18 / 31 | 40.8–73.6% | 2 / 0 / 13 |
| **all** | | | 96 | **50 / 95, 52.6%** | 42.7–62.4% | 2 / 0 / 45, 1 with a draw |
| `boteval strength --seeds 8` (curated) vs the pin, develop `2e34ff8ee` | | 1000–1007 | 48 | 32 / 48, 66.7% | 52.5–78.3% | 11 / 3 / 10 |
| the same, branch | | 1000–1007 | 48 | 32 / 48, 66.7% | 52.5–78.3% | 11 / 3 / 10 |

The strength games are identical on develop and on the branch: all 48 have the
same winner on the same turn. Suite: 2223 / 2664 on both (pin 796), no new miss.

**What the games cannot show.** Selective Obliteration is one card in one
99-card deck, so few of the 96 games cast it. The head to head says only that
the switch costs nothing measurable. The replay and
`TestSelectiveObliterationKeepsTheMonoBlackFandaniel` (which fails with the
switch off) show the decision itself.

Kept: it removes a clearly wrong decision, with no regression in the games or
in the suite.
