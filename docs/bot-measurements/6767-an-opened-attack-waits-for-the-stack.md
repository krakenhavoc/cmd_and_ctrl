# An opened attack waits for the stack (#6767, S75)

`Config.OpensAttackOnEmptyStack` (`hold_removal.go`, described in
[bot.md](../bot.md)). judged17's `judged-4871e3e6-1443-s2` (mardu-vampires,
seed 96800, round 9): with its own Chaos Warp on the stack at Baneslayer
Angel, in its own precombat main phase, the bot cast Abrade at heuristic3's
3/3 Cazur (+2.80), released by the attack Cazur's removal opens, with Abrade's
best pick Arahbo (+3.60) held. Priority comes back in the same main phase
once the Warp resolves, so the opened attack now releases the cast only
with the stack empty. The position passes and leaves `known-misses.txt`;
unit tests `TestOpenedAttackWaitsForTheBotsOwnSpell` (fails with the switch
off) and `TestOpenedAttackOnAnEmptyStackIsCastNow`. #6696's
`cast_own_stack_test.go` cast its Murder for the attack it opens, so its
tests now turn this switch off to keep showing their own.

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, curated tables A–C, lockstep, rotation, turn budget
60, Wilson 95% intervals, no stalls, develop `26468e061` (roll-up 26) plus
both #6767 branches unless a row says otherwise, 2026-12-22 UTC.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-opensonstack`, on develop `a27a19a08` | 147100–147123 | 144 | 69 / 75, 47.9% (39.9–56.0), Elo -14 | 0 current, 3 baseline, 69 split |
| the same, a second batch | 147500–147523 | 144 | 72 / 72, 50.0% (41.9–58.1), Elo +0 | 0 current, 0 baseline, 72 split |
| **both** | | **288** | **141 / 147, 49.0% (43.2–54.7), Elo -7** | **0 current, 3 baseline, 141 split** |
| earlier, on develop `42a4048f4` | 147100–147123, 147300–147323 | 288 | 144 / 144, 50.0% (44.3–55.7) | 1 current, 1 baseline, 142 split |
| `boteval strength` against the pin, this change | 147200–147207 | 48 | 32 / 16, 66.7% (52.5–78.3), Elo +120 | 10 current, 2 pinned, 12 split |
| the same deals, develop `26468e061` | 147200–147207 | 48 | 32 / 16, 66.7% (52.5–78.3), Elo +120 | 10 current, 2 pinned, 12 split |
| strength suite | | 1233 positions | 1090 (develop 1089): `judged-4871e3e6-1443-s2` passes, no new miss | |

Against the pin every game has the same winner as develop; three end a
turn sooner or later. The head to head cannot tell the change from noise:
the three deals the old policy won in both seatings are inside the
interval, and the second batch and the earlier 288 games are mirrors. The
change is kept for the judged decision it fixes, with no regression in
games or the suite.
