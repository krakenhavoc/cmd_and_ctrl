# Blocks that keep the blocker's worth or stop a hit (#7235, S75)

`Config.BlockSpendsSaves` and `Config.BlockStopsHits`
(`block_salvage.go`, [bot.md](../bot.md)). Of the four #7235 windows in
`known-misses.txt`:

| window | why it said no | now |
|---|---|---|
| `judged-4945f50a-1980-s1` | the Sloth charged in full (-7.80) with Divine Resilience in hand | passes, +2.82 |
| `judged-34cf072f-1598-s2` | the trade is +0.10, less 1.20 for a card traded; Orochi Soul-Reaver's hit trigger counted nothing | passes, +0.10 |
| `judged-0e1a1700-1397-s0` | Sakura-Tribe Elder charged in full, plus a card traded (-2.62) | still a miss, at -0.01: 0.24 for 2 life at 26, 0.25 for the body beyond the card; position dropped, see below |
| `judged-27e4ee25-1411-s1` | Curator Beastie already blocks and kills the only attacker, so each accepted move adds a second blocker for nothing | position dropped, see below |

Of the suite's 225 declare-blockers windows, only the first two choose
differently with the switches off, and neither block is a chump.

| measurement | seeds | games | result |
|---|---|---:|---|
| against the pin, the curated tables | 1000–1003 | 24 | 14 / 24, as develop `3fbdfe47d` |
| head to head against `heuristic-without:BlockSpendsSaves+BlockStopsHits`, same tables | 1000–1003 | 24 | 12 / 24 |

That is a smoke test and shows no gain.

## The windows left: positions dropped, no change

The owner dropped the four positions below from the suite on 2026-12-23:
three labels accept a pointless second blocker, and the fourth is a near tie.

The bot refuses no riskless killing block here. In both "free block"
windows, as in `judged-27e4ee25-1411-s1`, the bot's own earlier block
already kills the only creature attacking it that the offered blockers
can block, and the label accepts a second blocker on that same creature.

| window | already on the 1/1 Human | what the accepted block adds |
|---|---|---|
| `judged-5fd531cc-1117-s0` | Danitha Capashen, Paragon (2/2 first strike, lifelink) | nothing: Danitha kills the Human in the first-strike step, so Aurelia is blocking no creature when she would deal damage (CR 510.1d, 702.7b) and lifelink gains 0, not 7 |
| `judged-e22ef33b-1532-s1` | Goblin Maskmaker (1/2) | nothing: the Human dies and Maskmaker lives either way |

With that first blocker taken off a copy of the view, every one of these
blocks scores +0.99 alone and is taken.

`judged-0e1a1700-1397-s0` is a near tie, not a pricing error. The Elder
can be sacrificed for its land with or without the block, so what the
block spends is the 1/1 body. That is 1.45, and `BlockSpendsSaves` charges
only the 0.25 of it above a card (1.20). The 2 life saved at 26 is worth
0.24. A 3-power attacker is blocked at +0.11.

One gap showed up on the way: `decideBlock` does not price the life a
lifelink blocker gains. On the copy of `judged-5fd531cc-1117-s0`, Danitha
(2 life) and Aurelia (7 life) tie at +0.99 and the first move offered
wins.
