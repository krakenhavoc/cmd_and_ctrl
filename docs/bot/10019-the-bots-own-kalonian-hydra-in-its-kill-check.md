# The bot's own Kalonian Hydra in its kill check (#10019, S75)

The kill checks (`lethalCombatWith`: the all-in push, `TrimLethalPush`, the
kill search) counted the bot's own "whenever this attacks" team pumps since
#6724 (`own_attack_pumps.go`, Goreclaw). They did not count Kalonian Hydra's
"double the +1/+1 counters on each creature you control", although its row
declares it (`self_attacks`, `doubles_team_counters`). That declaration priced
casting the Hydra (#7653) and removing an opponent's (#6921), and nothing else.

In look25's seed 2525100 (curated table 2, round 9) mono-green-stompy was on 7
life with the Hydra (8 counters), Goreclaw, Avenger of Zendikar and seven Plants
with two counters each. Undoubled, the swing put 31 through heuristic1's six
blockers only with all thirteen attackers, so the trim never secured the seat
and nothing stayed home. The swing dealt 61. The last opponent's 30 power then
faced an empty board.

With `Config.OwnAttackDoubling` (`own_attack_doubling.go`), while the swing is
still to come (`attackToCome`) and one of the bot's attackers carries such a
row, each attacker counts its +1/+1 counters again per row, net of -1/-1
counters. That happens before the team pumps, in the order the bot stacks the
triggers. Counter doublers (Doubling Season) are left out, so the count never
runs ahead of the board. In the window, the full swing reads 61, the game's
number, and the kill is secured after seven attackers. The other six stay home.

`BaselineConfig()` turns it off, and `heuristic-without:OwnAttackDoubling`
seats today's heuristic without it in the arena.
