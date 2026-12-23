# A chump's death grows the attacker before regular damage (#7477)

`Config.BlockEarlyGrowth` (`block_early_growth.go`; off =
`heuristic-without:BlockEarlyGrowth`) is the other half of the same window. The
Saproling chumping Edgar Markov (first strike) dies in the first combat
damage step, and Yahenni's "whenever a creature an opponent controls dies"
counter resolves before the second (CR 510.4, 510.3a), so Badger's and
Bello's 6 damage met a 7/7. The row now declares `fires:
opponent_creature_dies` with `source_counters` 1, as do six other cards
with the same trigger (ADR 0241), and a block is priced against each
attacker without first strike with the counters that the declared blocks'
first-step deaths put on it.

`TestNoGangBlockOnAnAttackerFirstStrikeDeathsGrow` and
`TestTeamCountersGrowTheBlockedAttacker` fail with the switch off.
`TestGoodGangBlocksAreStillMade` (no first striker, no growth row, an
attacker that can't have counters, a pair that kills it grown too) and
`TestAFirstStrikeGangBeatsTheGrowth` are the guards.

Develop `30d304d08` (after roll-up 54) plus both halves, decks from the
`all-cards` dump, lockstep, `--block-grace 0`. Both sides carry the
declarations; only the switch differs:

| measurement | seeds | games | result |
|---|---|---:|---|
| the audit's game, all four seats on, then all four off (turn budget 40) | 7550107 | 1 each | the window comes up again, the same up to it. On: Badger alone blocks Yahenni (+22.13). Off: Badger (+18.21), then Bello joins (+1.20) |
| all four seats on, then all four off, on the two tables with mardu-vampires above, rotated | 7477100–7477115 on each | 32 each | every game the same move for move: the switch changed no decision |
| head to head, both seatings, the same tables | 7477100–7477115 on each | 64 | 32 / 32; pairs 0 / 0 / 32 split |
| `boteval strength` against the pin, curated, switch on, then off | 7477200–7477207 | 48 | 26 / 48 both ways, 54.2% (40.3–67.4), Elo +29; every game the same winner on the same turn |

The suite is 2052 of 2502 both ways (pin 750), no new miss. The window is
rare and the games show no strength gain; the switch is kept because it
removes a clearly wrong block and changed nothing else in these games.
