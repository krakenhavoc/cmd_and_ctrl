# #8336: six planar prompts

`Config.PriceBlackMarketModes`, `PriceTwoStreamsChoice` and
`PriceCircusReturns` (`planar_prompts.go`). Off is
`heuristic-without:PriceBlackMarketModes+PriceTwoStreamsChoice+PriceCircusReturns`.
Ketria's counter is priced by #7834's `PriceKeywordCounters`, now that
`effects.PutChosenCounterOn` marks its options. Both seats run the same
catalog, so that part can't be split by a head to head. The entry is
[docs/bot/8336-…](../bot/8336-six-planar-prompts-priced-by-what-they-make.md).

All runs: `boteval arena --planechase --oracle-text`, lockstep, rotation,
`--block-grace 0`, turn budget 40, `GOMAXPROCS=1`, and the `work/s82-cards` dump
with its `reversible_card` printings flattened. The code was measured on develop
`06163a87d` (roll-up 96), then rebased onto `81543a512` (roll-up 98).

| measure | develop / off | branch / on |
|---|---|---|
| bot139's third table (`otc-grand-larceny, blc-family-matters, mkc-deadly-disguise, m3c-creative-energy`, seeds 1390200–207), all four seats on, decision log `all`: High and Dry Black Market's prompts | 7 of 7 took the first option, "1 card drawn, 1 Shapeshifter" (bot139's #8336 table) | 7 prompts (game `4f9153b7` turn 8, `b448425e` turn 4); 4 took Treasures for the hand's dearest card ("5 Treasures" once, "2 Treasures, 1 Shapeshifter" three times), 3 kept the card and Shapeshifter |
| the same games: Ketria's counter | always vigilance | 6 prompts (game `7617fea8` turns 10–11); menace once, vigilance 5 times (vigilance wins the tie at the lasting-keyword floor) |
| the same games: Two Streams Facility | always green anchor | 4 prompts (game `b448425e` turn 2), all green anchor: no creatures yet and lands in hand, which is right |
| head to head, on vs off, two seats each, both seatings, rotation: `m3c-tricky-terrain, otc-quick-draw, lcc-ahoy-mateys, dsc-jump-scare` (1420100–107), `blc-squirreled-away, mkc-revenant-recon, dsc-miracle-worker, lcc-veloci-ramp-tor` (1420200–207), `m3c-graveyard-overdrive, mkc-deep-clue-sea, blc-family-matters, dsc-endless-punishment` (1420300–307) | 22 of 44 decided | 22 of 44 decided, 50.0% (35.8–64.2%); 4 draws (deals 1420105 and 1420303, both seatings); pairs won by the same policy in both seatings 0, split 22; 0 stalls |
| `boteval strength --seeds 4` against the pin (no Planechase, so the three switches never fire) | 16 / 24 (66.7%, 46.7–82.0%), Elo +120, pairs 5 / 1 / 6 split | the same, game for game |
| strength suite | 2675 / 2878 (pin 884), 0 new misses | 2675 / 2878, 0 new misses |

In the head to head, every deal went to the same chair in both seatings. The
three prompts are rare (a plane has to come up, and Circus of the Sun, The Pit
and Interplanar Tunnel didn't in these games), so the games can't show a win
rate change. The switches are kept because they remove clearly wrong answers
(the same mode bundle whatever the hand, a counter the creature already has,
a free return for cards declined), and nothing regressed.
