# Late attackers still face the defender's best block (#4316, S75)

With `Config.PriceOutnumberLoss`, outnumbering blockers does not make a
late attacker safe: if a legal single blocker can kill it without dying,
the attacker keeps the existing best-block loss price, including commander
recast cost. Earlier declarations do not reserve the defender's blocks.
The exact `lethalPush` matching still overrides the loss for a killing
swing, and the race and attrition planners keep their existing matching.
Surviving attackers retain the old outnumber price. This is a conservative
single-block guard; it does not solve a joint assignment of all blocks.
`heuristic-nooutnumber` restores only the previous late-attacker price.
