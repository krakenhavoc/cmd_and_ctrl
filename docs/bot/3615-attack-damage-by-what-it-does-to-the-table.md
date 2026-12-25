# Attack damage by what it does to the table (#3615, S75)

`Config.ThreatWeightedAttacks` prices an ordinary attack's damage by the
defender's part of the opponents' total threat (`threatDamageScale` in
`table_threat.go`): the number of opponents times the defender's share
of their `Score`, from 0.25 to 2.0 (it was 0.5 to 1.5 until #8030).
Three level opponents are 1 each. A point at a leader holding two
thirds of the threat is worth 2 of `DamageToOpponent`, and a point at a
seat with a twelfth of it 0.25. The wider clamp is the owner's choice
from #8030's measurement: a seat far behind (a casual human who
develops slowly) drew most of the table's combat damage, and a runaway
leader too little. Before
it, free damage at the seat with the emptiest board outbid an attack on
the seat running away with the game, and the eventual winner took a
small part of the other seats' damage. An all-in kill and an
unblockable lethal attack are not scaled, and races and attrition plans
keep their own pricing. The reason shows `(threat ×1.50)`.
`heuristic-nothreatdamage` turns it off in the arena; `BaselineConfig`
leaves it off.
