package heuristic

// attrition_commander_trade.go is #7544's Config.AttritionKeepsCommander.
//
// An attrition exchange counts creatures: "no more of mine dead than of
// theirs", and a commander of mine that dies and is cast again (#2474)
// is not counted at all. So a swing that loses the bot's commander to a
// 1/1 deathtoucher passes as "1 of mine (1 cast again) for 1 of theirs"
// (otc 7610000 A, round 7: Olivia, Opulent Outlaw into Tower Winder),
// though the recast costs its mana value and its tax, and the commander
// comes back summoning sick.
//
// With the switch, an exchange in which a commander of mine dies is
// acceptable only when the defender's creatures that die with it are
// worth at least as much: CombatValue for each, plus CommanderTax for a
// commander on either side, the surcharge its next cast pays
// (commanderDeath, #2690). A defending commander cast again counts: it
// is the same trade as mine. So #2474's Wurm mirror, commander blocking
// commander, still passes.

// commanderTradedDown reports whether outcome o kills a commander of
// mine for less than it is worth.
func (st *state) commanderTradedDown(def *SeatEval, o outcome) bool {
	lost, gained := 0.0, 0.0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		switch {
		case o.mineDead[c.InstanceID] && c.IsCommander && c.Owner == st.me:
			lost += st.w.CombatValue(c) + st.w.CommanderTax
		case c.Controller == def.ID && o.theirLost[c.InstanceID]:
			gained += st.w.CombatValue(c)
			if c.IsCommander {
				gained += st.w.CommanderTax
			}
		}
	}
	return lost > 0 && gained < lost
}
