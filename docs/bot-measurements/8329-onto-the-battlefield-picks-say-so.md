# Onto-the-battlefield picks say so (#8329, bot141)

bot141 (#3615, round 11 A) measured the 61 declarations on develop `06163a87d`
(roll-up 96), the catalog change at the branch's first commit. There is no
`Config` switch, so develop's binary is the "off" side. See
[`../bot/8329-onto-the-battlefield-picks-say-so.md`](../bot/8329-onto-the-battlefield-picks-say-so.md).

| measurement | result |
|---|---|
| guard (`cards/effects/tests/o/onto_battlefield_destination_test.go`) | it reads 61 declared prompts and the 4 on its named list. With Show and Tell's destination removed it fails, naming the file and the question |
| card tests | Show and Tell's pick declares `battlefield`; Soul of Windgrace's and each of Thieves' Auction's declare `battlefield_tapped` |
| arena, four `heuristic` seats, `blc-animated-army, blc-family-matters, blc-peace-offering, blc-squirreled-away` (Arthur, Marigold Knight, in `blc-family-matters`, is the one arena card on the list), seeds 14130000–023, `--rotate --lockstep --block-grace 0 --oracle-text`, turn budget 60, `GOMAXPROCS=2`, flattened `work/s82-cards` dump, develop vs the branch | 24 of 24 games played out the same: the same deck won on the same turn, 0 stalled. Arthur was cast 6 times on both |
| `boteval strength --seeds 4 --parallel 2` (curated tables) against the pin `7f9090ce8b6f`, develop `06163a87d` vs the branch | identical game for game: 16 / 24 (66.7%, 46.7–82.0%), Elo +120, pairs 5 / 1, 6 split, 0 stalls |
| strength suite | 2675 / 2878 on both (pinned 884), with 0 new misses |

None of the curated, wide or precon decks plays Show and Tell, Hypergenesis,
Eureka or the other own-hand puts the issue names. So the games can't show the
fix: the bot naming a free permanent where it used to name nothing. The
heuristic's reading of a declared `battlefield` pick over its own hand is
#2680's (`puts.go`), already tested. Kept because each prompt now says what it
does, the guard keeps new prompts honest, and no game or suite position
changed.
