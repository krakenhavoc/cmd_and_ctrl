# Dead to the crack-back anyway: the swing is the only out (#6724, #6791, S75)

With one opponent left, the attack price weighs what each attacker is
worth at home (`keepValue`) and what a block costs it, and both assume
the bot lives to use what it keeps. `Config.DeadAnywayAttacks` (on,
`dead_anyway.go`) drops that assumption when it is false: when the
crack-back with every creature the bot can still keep home kills it
(`crackBackThreat`'s killers: the opponent swings everything, each
blocker stops one attacker), and the swing's unblocked power reaches the
opponent's life, every attacker with power goes at that opponent, the
biggest first. A misblock is then the bot's only way to win. A seat that
can't lose life or take damage is left alone, as is an attack that pays
a tax. `judged-127a9d40-2445-s0` (Kynaios and Tiro at 7 against Atraxa, a
7/7 land and a 3/2) and `judged-74ce2d84-1903-s1` (Hakbal at 11 against
14 flying power) pass with it. `BaselineConfig()` turns it off;
`heuristic-nodeadanyway` seats today's heuristic without it.
