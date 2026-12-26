# A returned saver is worth the creature it protects (#6699, S75)

`Config.ReturnPricesSaver` (`return_saver.go`). A graveyard return priced
Mother of Runes as a bare 1/1. Nothing read her "{T}: Target creature you
control gains protection from the color of your choice until end of turn",
so in `judged-aa250e96-1445-s1` (#3615 judged22) Sun Titan's return took
Esper Sentinel (+5.65) over her (+1.85). From the next turn she keeps Sun
Titan out of the azorius-counters seat's Path and Pongify once every turn
cycle, and the judge picked her.

A saver is read the way `attack_keeps_savers.go` reads one on the
battlefield (`savesPurpose`): an activated row whose declared purpose grants
a target protection, hexproof, shroud or indestructible until end of turn,
or declares a `protect` or `survive` answer. Its cost has to be {T} alone,
so the save is free each turn cycle. A graveyard card's rows carry no parsed
cost, so the cost is the row label's text before its `: `.

With the switch on, returning such a creature adds `returnSaverShare` (0.2
for each of the `engineTurns` turn cycles, 0.4) of the bot's best other
creature that is not already hexproof or shroud. It adds nothing when the
bot has no such creature, no live opponent, or a saver of its own already
on the battlefield. `BaselineConfig()` turns it off, and
`heuristic-without:ReturnPricesSaver` seats today's heuristic without it.

The window passes now and leaves `known-misses/`, by a thin margin: Mother
of Runes 5.81 (her 1/1 and 0.4 of Sun Titan's 9.90) over Esper Sentinel 5.65.
Sentinel's price is unchanged. It still counts its draw on half of each
opponent's turn cycles, as Rhystic Study's does, and Knight of the White
Orchid's land trigger still declares no purpose. Both are left on #6699.

Tests: `TestReturnPricesSaver` (heuristic) and `TestReturnPricesSaver6699`
(suite), which fails with the switch off. Measurements:
[../bot-measurements/6699-a-returned-saver.md](../bot-measurements/6699-a-returned-saver.md).
