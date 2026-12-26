# A two-land search counts its first land for the second (#8412)

`SearchPickCountsEarlier` (`search_pick_sources.go`) prices a search that takes
two or more cards in one pick (Harrow, Hour of Promise) land by land. While
each land is priced, the lands before it in the pick count as the bot's sources
in `colorSources` and `landSources`, so `searchColorFit`, `searchBestColorFit`
and `searchShortColorFill` see a second Forest as the third green source, not
the second. data103's window (seed 10310500, round 2): otc-desert-bloom's
Harrow, beside Temple of Triumph, a Forest and a hand of Thrilling Discovery,
Thrill of Possibility, Abrade and Hazezon, took Forest Forest (+3.31) over
Forest Plains and Forest Mountain (+3.26). `search_pick_sources_test.go`
holds the window with the switch on (Forest Plains) and off (Forest Forest),
and a one-land search that is the same either way.

Measured on develop `0d46e8755` (roll-up 105), `--rotate --lockstep
--block-grace 0`, turn budget 40, `--oracle-text`, `GOMAXPROCS=1`, the
flattened `work/s82-cards` dump.

| measurement | games | result |
|---|---:|---|
| head to head against `heuristic-without:SearchPickCountsEarlier`, two Harrow tables (`blc-squirreled-away, otc-desert-bloom, lcc-ahoy-mateys, dsc-death-toll` on Planechase, seeds 10319000–015; `m3c-tricky-terrain, otc-desert-bloom, mkc-blame-game, lcc-veloci-ramp-tor`, 10319100–115), both seatings | 64 | 32 / 64, 50.0% (Wilson 38.1%–61.9%); same side won both seatings: on 0, off 0, split 32; 31 of 32 deals the same game; 0 stalls |
| `boteval strength --seeds 4` against the pin `7f9090ce8b6f` | 24 | 15 / 24, 62.5% (42.7%–78.8%), Elo +89; identical to develop game by game |
| strength suite | 2901 | 2696, as develop; no position changes |

The window is rare: a two-card search pick came up twice in data103's 24
games, both Harrows, so the games can't show a strength change. The case for
the switch is the window and the rule: a land's worth as a source depends on
the sources it joins, and the pick's other land is one of them.
