# Seize the Day's combat is priced by its attacks (#8300)

`Config.PriceOneTargetUntaps` against `heuristic-without:PriceOneTargetUntaps`,
bot235, develop `f4e4bc1b9` plus the branch, 2026-12-27 UTC.

Seize the Day ("Untap target creature. After this main phase, there is an
additional combat phase followed by an additional main phase. Flashback {2}{R}")
declared nothing, so it sat at the sorcery proxy whatever the board and whatever it
targeted. It now declares `ExtraCombat: 1` with a new additive
`extra_combat_attackers` value, `one_target`, and `extra_combat_cast.go`'s
`extraCombatValue` prices it through #8287's attack pricing
(`extra_combat_one_target.go`). The attackers in the added combat are the bot's
creatures still untapped (they stayed home, or have vigilance) plus the one the
cast names, which `valueOfCast` reads from the move. An opponent's creature adds no
attacker. Cast before combat it adds nothing and waits: the untap has nothing to do,
and whatever swings in the added combat is tapped for the turn's own, so after
combat the same creatures swing and the target as well.

Positions (`extra_combat_one_target_test.go`): after a 6/6 and two 2/2s attacked, a
seat on 6, Seize the Day goes at the 6/6 over a vanilla 4/4 for the same mana; with
the switch off the 4/4 is cast. Before combat it waits. Overpowering Attack's price
doesn't move with the switch.

No arena deck plays the card, so the head to head ran with a local, uncommitted
`mono-red-aggro` that swaps Coruscation Mage for Seize the Day:
`boteval strength --current heuristic --baseline heuristic-without:PriceOneTargetUntaps
--tables 'mono-red-aggro,mono-green-stompy,mono-white-weenie,esper-control;mono-red-aggro,gruul-counters,orzhov-aristocrats,simic-ramp'
--seeds 24 --seed 23500000 --turn-budget 40`, two chairs of each, every deal in
both seatings, lockstep, rotation, the `work/s82-cards` dump with its 35
`reversible_card` printings flattened.

| tables | games | switch on wins | Wilson 95% | deals won by the same side in both seatings (on / off) | split |
|---|---:|---:|---|---|---:|
| the two lineups above | 96 | 48, 50.0% | 40.2–59.8 | 0 / 0 | 48 |

0 stalls, 0 draws, mean turns of a win 10.2 on both. Every deal split: one card in
99 is seldom drawn and cast after combat in a 10-turn game. The suite is 2764 / 2958
with 0 new misses.

`boteval strength --seeds 4 --no-suite` against the pin `7f9090ce8b6f`: 14 / 24,
58.3% (38.8–75.5), Elo +58, pairs 4 / 2, 6 split, identical to develop
`f4e4bc1b9` game for game (24 of 24).
