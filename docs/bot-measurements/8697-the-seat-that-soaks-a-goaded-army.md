# The seat that soaks a goaded army stays alive (#8697)

`Config.GoadBufferSeat` (`goad_buffer.go`), measured against
`heuristic-without:GoadBufferSeat`. In judged23's `judged-ac9f6b48-1319-s0` Taunt
from the Rampart had goaded heuristic1's 43 power at a bot on 39. Nelly Borca's 2
and Tectonic Giant's 3 were already declared at heuristic3 on 8, which could not
block, and the Giant's trigger in its damage mode makes the 8. With two opponents
left, a creature the bot goaded has to attack the other one (CR 701.15b), so
killing heuristic3 turns that army at the bot. With the switch on, such a seat
(one of two opponents left while the other controls goaded creatures whose power
reaches the bot's life) gets no push and no margin. An attack that brings it to
lethal, counting what is declared there with the declared attack triggers, is left
out: the spare attacker goes at heuristic1. A modal trigger's
damage-to-each-opponent bullet that would kill it is charged `LethalBonus`, so the
Giant's other mode, a card to play, is taken. That is the "one plan over the
attack and the mode choice" the known-miss note asked for. A small attack at a
buffer with life to spare is kept (`TestBufferSafeMovesKeepsAnAttackWithLifeToSpare`,
and `TestGoadedOpponentIsNoCrackBack` still passes).

bot226, develop `405d940444`, 2026-12-27 UTC, the `work/s82-cards` dump with its
35 `reversible_card` printings flattened. 0 stalls in every run.

| measurement | games | result |
|---|---:|---|
| head to head on the mkc precon table (Nelly Borca's `mkc-blame-game`, with Taunt from the Rampart), seeds 1000–1031 | 64 | 32 / 64, 50.0% (38.1–61.9), Elo +0; pairs same policy both 0, split 32; every deck's wins identical |
| head to head on the curated tables, seeds 1000–1023, with #8699's `AttackCopyEntry` off too | 144 | 72 / 144, 50.0% (41.9–58.1), Elo +0; every deck's wins identical |
| `boteval strength --seeds 6` (curated) against the pin `7f9090ce8b6f` | 36 | 21 / 36, 58.3% (42.2–72.9), Elo +58; pairs 6 / 3, 9 split: identical to develop, game for game |
| strength suite | | develop 2762 / 2956, the branch 2763 / 2956 (pinned 909), 0 new misses |

The buffer case did not come up in these games: the wins are identical deck by
deck. So the games show no regression, and the position is the evidence.
`TestGoadBuffer8697Position` (suite) and `TestGoadBufferIsNotFinished` pass only
with the switch on. `TestGoadBufferReadsTheGoadedArmy` holds the buffer's reading:
no goad, or the bot's life above the army's power, and there is none.
`TestBufferBulletCostIsTheKill` holds the mode pick's charge: 3 to each opponent
kills heuristic3 with the 5 declared, 2 does not, and with the switch off neither
costs anything.
