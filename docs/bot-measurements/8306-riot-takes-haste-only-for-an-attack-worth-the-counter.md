# Riot takes haste only for an attack worth the counter (#8306, S75)

`Config.RiotPricesHaste` (`riot_price.go`, read in `riot.go`'s `riotValue`; off
is `heuristic-without:RiotPricesHaste`). Found by bot136 (#3615): 16 all-heuristic
four-seat games on develop `f7b774095` (roll-up 94 + #8296). The settings were
`--rotate --lockstep --block-grace 0`, turn budget 40, `--oracle-text`,
`GOMAXPROCS=1` and decision log `all`, with the `work/s82-cards` dump with its
`reversible_card` printings flattened. Table
`atraxa-superfriends, gruul-counters, selesnya-tokens, golgari-reanimator`, seeds
1361000–1361007.

## The miss

All 8 riot entries took haste. Three of those creatures never attacked:
Grumgully, the Generous and Taurean Mauler (seed 1361006, turn 10) and Gyre Sage
(seed 1361002, turn 15).

## Measurement

| run | games | result |
|---|---:|---|
| head to head, two `heuristic` vs two `heuristic-without:RiotPricesHaste`, both seatings, `atraxa-superfriends, gruul-counters, selesnya-tokens, golgari-reanimator` (seeds 8306100–115) and `gruul-counters, esper-control, boros-voltron, simic-ramp` (8306200–215), branch on develop `f7b774095` | 64 | switch on 32 / 64, 50.0% (Wilson 38.1–61.9). Deals won by the same policy in both seatings: on 1, off 1, split 30. In 26 of 32 deals the same deck won on the same turn in both seatings. gruul-counters won 1 of 32 under each policy. 0 stalls |
| `boteval strength --seeds 4 --parallel 1` (curated) against the pin `7f9090ce8b6f`, develop `f7b774095` and the branch | 24 each | identical game for game: 15 / 24, 62.5% (42.7–78.8), Elo +89, pairs 5 (4 / 1) / 7 split, 0 stalls |
| strength suite | — | 2665 / 2870 on both |

**Verdict:** kept. The games can't tell it from noise. Riot appears only in
gruul-counters (Rhythm of the Wild), and that deck rarely wins these tables. The
games show no regression, and the change removes a clearly wrong decision: a
counter is given up for good for an attack that isn't made.
