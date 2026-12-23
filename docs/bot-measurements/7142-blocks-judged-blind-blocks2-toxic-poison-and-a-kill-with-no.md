# Blocks, judged blind (blocks2): toxic poison and a kill with no damage to spare (#7142, S75)

**Windows.** Both of #7142's windows from blocks1's blind audit (above):
t17w09 (seed 142701, round 6, seat 1), no block of Bloodroot Apothecary
(3/3, toxic 2) at 4 poison, and t15w04 (seed 142510, round 11, seat 1),
two Elephants on a 5/5 Psychosis Crawler with four blue mana open and
the Elemental left home. blocks1's lineups and decision logs were not
kept, so the frozen views could not be re-captured. Each window is a
hand-built `judged` / `block` position cut down to the facts the review
gave: `blocks2-toxic-apothecary-s0` and `blocks2-spare-kill-crawler-s0`.
Both fail on `feat/bot-r11-blocks1-1` (`47a347a6c`) and pass with the
change, and `TestBlocks7142Positions` holds each to its switch. The
suite goes from 1020 to 1022 of 1149, with no other position changed;
the pin passes 479 (it misses both).

**The changes.** `Config.BlockToxicPoison` and `Config.BlockSpareKill`
(`block_poison.go`); the rules are in
[bot.md](../bot.md#toxic-poison-and-a-kill-with-damage-to-spare-7142-blocks2-s75).
`block_poison_test.go` fails with each switch off.

**Games.** Decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened, lockstep, rotation, turn budget
60, Wilson 95% intervals, no stalls. The two head-to-head tables hold
every arena deck with Bloodroot Apothecary or Psychosis Crawler:
blc-animated-army, blc-squirreled-away, atraxa-superfriends,
azorius-counters; and blc-peace-offering, mkc-blame-game,
mkc-deep-clue-sea, dsc-endless-punishment.

| run | tables | seeds | games | result | deals won both seatings |
|---|---|---|---:|---|---|
| head to head against `heuristic-blockignorespoison` | the two above | 160000–160015 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0 | 0 / 0, 32 split |
| head to head against `heuristic-blockexactkills` | the two above | 160100–160115 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0 | 0 / 0, 32 split |
| `boteval strength --seeds 8` against the pin, with the change | curated | 160200–160207 | 48 | 28 / 20, 58.3% (44.3–71.2), Elo +58 | 7 / 3, 14 split |
| the same, `feat/bot-r11-blocks1-1` | curated | 160200–160207 | 48 | 29 / 19, 60.4% (46.3–73.0), Elo +73 | 8 / 3, 13 split |

Against the pin, 45 of 48 games have the same winner on both builds; of
the three flips, two went to the build without the change. In 8
all-heuristic games with decision logs on the two tables (seeds
162000–162003), 62 block declarations held a block, and neither rule
decided one. The windows are too rare for the games to tell. The
changes are kept because each removes a clearly wrong decision, with no
regression in the games or the suite.
