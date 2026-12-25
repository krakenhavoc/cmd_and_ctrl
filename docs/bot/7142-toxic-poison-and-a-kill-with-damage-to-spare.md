# Toxic poison, and a kill with damage to spare (#7142, blocks2, S75)

A block priced what it stopped in life only. Toxic N gives a player the
attacker damages N poison counters as well (CR 702.164c), and infect's
damage to a player is poison instead of life (CR 702.90b).
`BlockSetSurvives` counted both when the bot would die this combat, but
short of that the counters were free: at 4 poison the bot let Bloodroot
Apothecary (3/3, toxic 2) through rather than trade Ramirez DePietro for
it.

`Config.BlockToxicPoison` (on, `block_poison.go`): the counters a block
keeps off the bot are priced on the poison track, from the bot's
counters plus what the other attackers give it. The price is the larger
of a poison payment's (`Weights.PoisonCostValue`) and the same share of
the bot's life, as the crack-back reads poison (at 30 life and 4
poison, two counters are a third of what is left, ten life). An infect
attacker's damage takes no life. A one-for-one is no longer "at a
comfortable total" (`BlockCardTradeCost`) once the poison the bot has,
with what the attackers give it as the blocks stand, leaves less of the
ten-counter track than `BlockCardTradeLife` is of 40 life (five counters
at 20). `heuristic-blockignorespoison` seats today's heuristic without
it.

`Config.BlockSpareKill` (on): a gang that kills its attacker with under
two toughness to spare, against a player with mana open and a card in
hand, is one pump or two draws (Psychosis Crawler) from killing nothing.
A blocker that makes the kill safe is worth `BlockTrickShare` of the
kill, less what the attacker's damage now takes from the gang that it
did not before: the Elemental joins two Elephants on a 5/5 Crawler with
four blue mana open. Tapped out or empty-handed, no blocker is added.
`heuristic-blockexactkills` seats today's heuristic without it.
`BaselineConfig()` turns both off.
