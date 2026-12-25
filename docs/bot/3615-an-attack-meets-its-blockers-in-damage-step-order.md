# An attack meets its blockers in damage-step order (#3615, S75)

`attackValue` priced an attack against each blocker the defender could
put in front of it by asking `kills` both ways, power against toughness
as though both creatures dealt damage at once. Combat damage comes in
two steps (CR 510.4), so a first striker that destroys its blocker
takes nothing back, a double striker deals its power twice (CR
702.4b), and an attacker a first-striking blocker destroys deals
nothing. In the curated-deck logs that read Jegantha (5/5) into
Baneslayer Angel (5/5, first strike) and Adeline (8/5) into Aurelia
(6/4, double strike) as trades; each attacker died and killed nothing.

With `Config.AttackStrikeOrder` (`strike_order.go`) each one-blocker
exchange is read by the block side's own questions, `gangKills` and
`losses`, asked of a group of one. `heuristic-nostrikeorder` turns it
off in the arena; `BaselineConfig` leaves it off.
