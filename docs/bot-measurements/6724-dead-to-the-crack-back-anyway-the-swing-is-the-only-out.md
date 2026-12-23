# Dead to the crack-back anyway: the swing is the only out (#6724, #6791, S75)

`judged-127a9d40-2445-s0` (Kynaios and Tiro at 7 life against the last
opponent on 1, whose 7/7 land, Atraxa and 3/2 kill the bot whichever one
Kynaios blocks) and `judged-74ce2d84-1903-s1` (Hakbal at 11 against 14
flying power, the last opponent on 4): the bot passed, pricing each
attacker by what it would be worth at home. `Config.DeadAnywayAttacks`
(`dead_anyway.go`) sends every attacker with power at the last opponent
when the crack-back kills the bot whatever stays home and the swing could
kill unblocked. Both positions pass and leave `known-misses.txt`;
`TestDeadAnywaySwings` fails with the switch off. Off in
`heuristic-nodeadanyway`.
