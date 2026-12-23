# The cleanup discard offered cheapest first (#6592, S75)

A discard to hand size of more than one card was capped at twelve
subsets, spent in hand order, so every subset offered could hold the
same two spells: at ten lands, izzet-spellslinger discarded Aetherize,
Counterspell and a Mountain and kept an Island, because no subset of
three lands was on offer. The heuristic's score of each subset was
right; it chose among the wrong ones. `aiseat.DiscardPricer`
(`legal.Options.OrderDiscard`) now orders the hand cheapest to keep
first, by the price the score already used (`heuristic/discard_order.go`),
so the first subset offered is the one the score likes best.
`Config.OrderDiscards`; the arena's `heuristic-nodiscardorder` turns it
off.

30 all-heuristic games with decision logs, `boteval arena --rotate
--lockstep --block-grace 0`, 10 on each curated table (seeds 9100–9109,
9200–9209, 9300–9309), 2026-12-14 UTC, no stalls. A miss is a cleanup
discard at 7+ lands in play that pitches a spell while a land stays in
hand:

| build | cleanup discards | misses | spells pitched in misses |
|---|---:|---:|---:|
| develop `ad5fc7925` | 35 | 8 | 24 |
| with the order | 38 | 1 | 2 |

The one left is esper-control at exactly seven lands holding Dig Through
Time (eight mana): the Command Tower is its eighth mana, priced 3.1
against Force of Negation's 3.0, so the bot keeps it. Three multi-card
windows from the second run are in the strength suite
(`discard-dead-multi-*`). Head to head, `boteval strength --seeds 16
--baseline heuristic-nodiscardorder` (96 games, every deal in both
seatings): 47 of 96, 49.0% (39.2–58.8), Elo −7 (−76 to +62), 47 of 48
deal pairs split. A late discard rarely decides a game; the change
removes a wrong pick rather than winning more. Against the pin,
`boteval strength --seeds 24`: 71 of 144, 49.3% (41.3–57.4), Elo −5,
against develop's 72 of 144, 50.0% (41.9–58.1), on the same deals; the
suite 229 of 246 for both, the pin 204.
