# A trampler kills a planeswalker past its blockers (#9180, S75)

`Config.TramplersKillWalkers` (`attack_walker_trample.go`). The price of an
attack at a planeswalker let one block keep all the loyalty, trample or not,
and the certain kill that goes ahead of an attrition plan (`sureWalkerKill`,
#7611) skipped every attacker that can be blocked. So in seed 9100100, round 6,
Kalonian Hydra went at a player on 29 past Elspeth, Sun's Champion on 4
loyalty with three 1/1 Soldiers, and her −3 destroyed it on her next turn.

Now a kill also counts as certain when the attacker's power, less the lethal
damage of every creature that could block it, all of them in front of it at
once, still covers the loyalty left. Then:

- the power is read as the attacker's own attack trigger leaves it: the Hydra
  is a 4/4 until its attack doubles its counters;
- first strikers that could together kill it before it deals damage make the
  kill uncertain;
- the attack is worth the planeswalker, less the attacker where a block, or all
  the blockers together, would kill it;
- it goes ahead of an attrition plan, as #7611's kill does, and after an all-in
  kill or a two-turn race;
- where a block would kill the attacker, the price of a gang attack (#7332) still
  counts when it is higher;
- once an attacker certain to kill it is declared, a trampler or one that nothing
  there can block, no other is sent at the same planeswalker.

Other tramplers that need each other to finish one are still priced as a gang
(#7332), where a block stops all of an attacker. Tricks and flash blockers are
not foreseen. `BaselineConfig()` turns the switch off;
`heuristic-without:TramplersKillWalkers` seats today's heuristic without it.
