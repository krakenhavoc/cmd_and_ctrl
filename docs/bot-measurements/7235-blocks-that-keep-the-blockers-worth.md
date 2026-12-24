# Blocks that keep the blocker's worth or stop a hit (#7235, S75)

`Config.BlockSpendsSaves` and `Config.BlockStopsHits`
(`block_salvage.go`, [bot.md](../bot.md)). Of the four #7235 windows in
`known-misses.txt`:

| window | why it said no | now |
|---|---|---|
| `judged-4945f50a-1980-s1` | the Sloth charged in full (-7.80) with Divine Resilience in hand | passes, +2.82 |
| `judged-34cf072f-1598-s2` | the trade is +0.10, less 1.20 for a card traded; Orochi Soul-Reaver's hit trigger counted nothing | passes, +0.10 |
| `judged-0e1a1700-1397-s0` | Sakura-Tribe Elder charged in full, plus a card traded (-2.62) | still a miss, at -0.01: 0.24 for 2 life at 26, 0.25 for the body beyond the card |
| `judged-27e4ee25-1411-s1` | Curator Beastie already blocks and kills the only attacker, so each accepted move adds a second blocker for nothing | still a miss; the label needs a second look |

Of the suite's 225 declare-blockers windows, only the first two choose
differently with the switches off, and neither block is a chump.

| measurement | seeds | games | result |
|---|---|---:|---|
| against the pin, the curated tables | 1000–1003 | 24 | 14 / 24, as develop `3fbdfe47d` |
| head to head against `heuristic-without:BlockSpendsSaves+BlockStopsHits`, same tables | 1000–1003 | 24 | 12 / 24 |

That is a smoke test and shows no gain.
