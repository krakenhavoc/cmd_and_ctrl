# Removal held through a chip attack (#7608, S75)

Held removal is let go at a pick in combat with the bot, by both
`hold_removal.go` and `keep_answers.go`. With `Config.HoldThroughChip`
(`hold_chip_attack.go`, on; off in `BaselineConfig`) an attacker at the bot
is no such pick while its hit costs the bot no more than `PassThreshold` on
the life curve (`attackerSaved`): one or two power well above
`DangerLife`. The spell stays on offer after a pump and in the end step
before the bot's turn. An attacker is still answered when the bot blocks
it, when the attack is lethal, or when its hit may do more than its power:
infect, toxic, double strike, a triggered row of its own or of an
attachment that is declared as a combat damage trigger, or one that does
not say when it fires. A death trigger says so (`dies` on its row).
With `Config.ChipSkipsNonHitRows` (#9030, on; off in `BaselineConfig`) so
do an enters row (`enters`), an enrage row (`damaged_payoff`) and an
Equipment row whose `host_trigger` is another event than `combat_damage`.
Before it, Putrefy went at a lone 1/3 Aftermath Analyst attacking the bot
at 40 life, because the Analyst's enters mill was read as a hit trigger
(seed 24600300, turn 4).
When the card has a much better pick held, it still goes at that one
(`BestPickInCombat`). Before, Infernal Grasp went at a 1/1 Goldvein Hydra on
turn 2 at 40 life.
`heuristic-without:HoldThroughChip` turns it off.
