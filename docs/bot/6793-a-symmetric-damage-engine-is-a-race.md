# A symmetric damage engine is a race (#6793, S75)

`Config.PriceSymmetricDamage` (`symmetric_damage.go`). Descent into
Avernus puts two counters on itself in its controller's upkeep, then
each player makes that many Treasures and takes that much damage. The
heuristic saw an enchantment that makes Treasures, so the group-hug seat
cast it at 27 life against 32, 30 and 38 (En-9043, judged wrong blind),
at 14 heads-up against 27 and at 10, and died to it. The card now
declares `upkeep_damage_each_player_grows` (2): the damage at the bot's
k-th upkeep is 2k, k(k+1) in all, the same for every player, so whoever
has the least life dies first. The cast is refused when the bot dies at
an upkeep no later than some live opponent (`upkeepsToDie`); at the
table's highest life it is priced as before. `BaselineConfig()` turns
it off; `heuristic-freedamage` seats today's heuristic without it.

`Config.AnswerSymmetricDamage` (`symmetric_damage.go`, #6793's second
slice) prices a Descent already on the table, the bot's own or an
opponent's. From the counters on it now, the damage at its controller's
k-th upkeep is counters + 2k. When that kills the bot no later than some
live opponent, removing it (a removal target, `cardTargetValue`, or a
sweep that takes it, `sweepValueFor`) is worth `LethalBonus`, the price
of a seat, while the bot dies within two of those upkeeps, falling off as
2/k past them. A Descent the bot outlasts keeps its old price.
`BaselineConfig()` turns it off; `heuristic-keepdescent` seats today's
heuristic without it.
