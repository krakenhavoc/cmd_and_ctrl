# A share of each player's life (#8333, bot141)

bot141 (#3615, round 11 A) measured `Config.PriceLifeShareLoss` on develop
`06163a87d` (roll-up 96), the fix at the branch's first commit. See
[`../bot/8333-a-share-of-each-players-life.md`](../bot/8333-a-share-of-each-players-life.md).

| measurement | result |
|---|---|
| unit tests (`life_share_loss_test.go`) | in bot138's seed 13820002 round 9 window (bot at 16, one opponent at 26) the encore goes from +1.20 to +3.18. The Marauder cast (+4.06) is still chosen. Into an opponent at 1 after combat, the encore is chosen with the switch on and not with it off. The bot's own third costs more at 6 life than at 16. A cast from hand at 30 into three opponents at 30 is worth more with the switch on |
| head to head, two on and two off (`heuristic-without:PriceLifeShareLoss`), both seatings, `lcc-ahoy-mateys, blc-squirreled-away, otc-most-wanted, mkc-blame-game` (the table with Dire Fleet Ravager, in `otc-most-wanted`), seeds 14100000–031, `--rotate --lockstep --block-grace 0 --oracle-text`, turn budget 60, `GOMAXPROCS=1`, flattened `work/s82-cards` dump | on 32 / 128 seat-games, 25.0% (Wilson 18.3–33.2); off 32 / 128, the same. Of the 32 deals, 0 went to on in both seatings, 0 to off in both, and 32 split. 31 deals played out the same game, the same deck winning on the same turn, and 0 stalled |
| Dire Fleet Ravager in those games | cast in 9 of 11 offers on, 9 of 19 off; its encore was taken in 1 of 6 offers on, 0 of 7 off |
| `boteval strength --seeds 4 --parallel 2` (curated tables) against the pin `7f9090ce8b6f`, develop `06163a87d` vs the branch | identical game for game: 16 / 24 (66.7%, 46.7–82.0%), Elo +120, pairs 5 / 1, 6 split, 0 stalls |
| strength suite | 2675 / 2878 on both (pinned 884), with 0 new misses |

Kept because it removes a clearly wrong price, an enters trigger that takes 9
from an opponent read as nothing, with no regression. The win rate can't move
much: one deck of four plays the card, and the Ravager is cast more often
rather than differently.
