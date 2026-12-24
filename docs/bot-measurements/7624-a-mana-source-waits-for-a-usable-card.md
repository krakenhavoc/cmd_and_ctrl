# A mana source waits for a card the bot can use (#7624)

`ManaSourceWaitsForUse` ([bot.md](../bot.md)) keeps Commander's Sphere
(`judged-e52e798a-1208-s2`) and Atzocan Seer (`judged-e920c565-1340-s0`)
while the turn's mana is spent. Their `known-misses.txt` lines are gone.
`mana_source_wait_internal_test.go` holds each window with the switch on and
off, the later windows of the same turn cycle, and the other direction: mana
or a land drop for the card, and removal on the stack.

| measurement (seeds from 1000, or 2000 for LCC; both seatings) | games | result |
|---|---:|---|
| head to head against `heuristic-without:ManaSourceWaitsForUse`, precon tables | 24 | 12 / 24 (Wilson 31.4%–68.6%), all 12 pairs split |
| the same, wide tables | 16 | 8 / 16 (28.0%–72.0%), all 8 pairs split |
| the same, the LCC precon table (Atzocan Seer's deck) | 8 | 4 / 8 (21.5%–78.5%), all 4 pairs split |
| against the pin, wide tables | 16 | 8 / 16 (28.0%–72.0%) |

The suite is 2174 of 2637 (2172 before, pin 787); no other position changes
between pass and miss.

The games say nothing about strength. In the head to heads both seatings of
every deal ended on the same turn with the same deck winning. A counter in the
LCC and pin runs (24 games) found the rule met by 292 priced moves, but in the
games none of those moves cleared the bar to be made: the source was already
priced to stay. Only the two suite windows did. So the change is rare, the
runs show no harm, and the case for it is the judged windows and the rule
itself.
