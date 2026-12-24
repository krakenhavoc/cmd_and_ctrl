# The crack-back reads beginning-of-combat counters (#7692, S75)

`Config.CrackBackCombatCounters` (`crack_back_combat.go`, [bot.md](../bot.md)):
an opponent's attackers in the crack-back carry the +1/+1 counters its declared
`your_combat` rows will put on them (Ouroboroid's own power, Hakbal's one on
each Merfolk), through its counter doublers.
`heuristic-without:CrackBackCombatCounters` turns it off. Measured on develop
`a430b365a8`, the c2-k batch and the change. Both arms carry the new card
declarations, so the games compare the switch alone.

Lockstep, rotation, turn budget 60, `GOMAXPROCS=4`, `--block-grace 0`, no think
deadline, both seatings of each deal, no stalled game.

| table | seeds | games | with / without | deal pairs (with / without / split) |
|---|---|---:|---|---|
| mono-red-aggro, boros-voltron, simic-ramp, gruul-counters (Ouroboroid) | 7692000–7692023 | 48 | 24 / 24 | 0 / 0 / 24, every pair on the same turn |
| lcc-blood-rites, lcc-explorers-of-the-deep (Hakbal), lcc-ahoy-mateys, lcc-veloci-ramp-tor | 7692100–7692123 | 48 | 24 / 24 | 0 / 0 / 24, 6 pairs on a different turn |
| **all** | | **96** | **48 / 48, 50.0% (40.2–59.8)** | **0 / 0 / 48** |

Each deal was won by the same deck in both seatings, whichever arm held it. The
games can't tell the switch from no change: the interval allows ten points
either way. Ouroboroid was cast in 3 of the 24 curated deals, and none of them
went differently. Hakbal was cast in all 24 precon deals, and his rows changed
the length of six at most.

Strength suite: 2405 / 2751 with the switch on and off, no new miss and no new
pass. No position's move changes. One gives a different reason, a dearer
blocker (judged-90083d92-1256-s3, +3.24 against +3.28).

**judged-1023ce24-1342-s0 is still a known miss.** With the counters read,
the opponent's three attackers grow to 27, 27 and 21, but Falkenrath Noble, Mentor of
the Meek and a Vampire token are untapped and chump all three without Kokusho,
so keeping Kokusho home is worth the same as before and the attack stays at
+2.75. What the judges value there, Kokusho's own death trigger as a block, is
a separate price, and no weight was tuned to it.

**Sangromancer** (the same issue, `Config.BlockDeathTriggers`): no judged
position shows an `opponent_creature_dies` life gain, and these games hold no
card that declares one. The unit tests in `block_opposing_deaths_test.go` are
the evidence.

Kept because it removes a wrong read of the board with no regression.
`crack_back_combat_test.go` pins a blocker that stays home from a team that
doubled counters grow (it attacks with the switch off).
