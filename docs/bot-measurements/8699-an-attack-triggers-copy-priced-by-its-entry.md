# An attack trigger's token copy, priced by what its entry deals (#8699)

`Config.AttackCopyEntry` (`attack_copy_entry.go`), measured against
`heuristic-without:AttackCopyEntry`. In judged74's `judged-ea0a9fdb-1166-s2`
(seed 7474307, round 6) Satya, Aetherflux Genius stayed home at 9 life with
menace that no opponent could block. Her attack trigger's copy of the attacking
Pyrogoyf 5/6 sets off two rows as it enters, the copy's own and the Pyrogoyf's
"another Lhurgoyf", each dealing 5 to any target. Before this, only
`AttackCopyKill` read the copy, and only when one firing killed a seat. With the
switch on, each firing is priced at the better of its damage at an opponent and
the opposing creature it kills (as `enter_damage.go` prices an enters kill), and
the flat reserve below `ReserveLife` lets such an attacker be priced against its
`keepValue` instead of skipping it. In the window her attack triggers come to
+13.81 against −6.43 for the home, and she attacks heuristic1 (+10.06).

bot226, develop `405d940444`, 2026-12-27 UTC, the `work/s82-cards` dump with its
35 `reversible_card` printings flattened. 0 stalls in every run.

| measurement | games | result |
|---|---:|---|
| head to head on the m3c precon table (Satya's `m3c-creative-energy`), seeds 1000–1031 | 64 | 32 / 64, 50.0% (38.1–61.9), Elo +0; pairs same policy both 0, split 32; creative-energy 3 wins holding it vs 2 |
| head to head on the curated tables, seeds 1000–1023, with #8697's `GoadBufferSeat` off too | 144 | 72 / 144, 50.0% (41.9–58.1), Elo +0; every deck's wins identical |
| `boteval strength --seeds 6` (curated) against the pin `7f9090ce8b6f` | 36 | 21 / 36, 58.3% (42.2–72.9), Elo +58; pairs 6 / 3, 9 split: identical to develop, game for game |
| strength suite | | develop 2762 / 2956, the branch 2763 / 2956 (pinned 909), 0 new misses |

Every deal's two seatings split, so the games cannot tell the switch apart: the
decks decide them. The evidence is the position. `TestCopyEntry8699Position` (suite)
and `TestSatyaAttacksForTheCopysEntryDamage` show it passes only with the switch on.
`TestCopyEntryFiringsCountTheRowsTheCopySetsOff` holds the count of rows the copy
sets off. `TestCopyEntryNeedsACopyThatDealsDamage` is the guard: with no nontoken
Pyrogoyf to copy, she keeps the reserve as before.
