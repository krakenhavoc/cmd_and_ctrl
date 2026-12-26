package heuristic

// outlet_commander.go is Config.OutletChargesCommander (#8554): the bot's
// own commander, sacrificed to pay an activated ability's or a spell's
// cost, costs its recast.
//
// sacrificeCost (sacrifice.go) prices a permanent given to a cost by its
// board value, less the chance it dies anyway. For the bot's commander
// that is its body alone. The edict (sacrificeLoss), the "you may
// sacrifice" prompt (sacrificePayoffCost) and the alternative cost
// (#7976) already charge it CommanderBonus, the deck's best card, and
// the {2} of tax for each cast so far that its next cast pays again
// (CR 903.8). The outlet did not. In 9700304 round 6 the bot gave Teysa
// Karlov to Yawgmoth, Thran Physician for a card and a -1/-1 counter
// (+6.81), with Doomed Traveler in hand, and in 9700300 round 9 it did
// so the turn it recast her (+1.39).
//
// The charge is added at the two places that price a cost's sacrifice,
// an activation's and a cast's, and not in sacrificeCost itself: the
// prompt's price reads sacrificeCost and adds sacrificeLoss's surplus on
// top, so the commander is charged there once already. It is scaled by
// the chance the bot keeps the commander, so sacrificing it in response
// to removal or a wipe is still the use-it-or-lose-it move it was.

// outletCommanderCharge is what sacrificing `ids` to pay a cost adds for
// the bot's own commanders among them; zero with the switch off.
func (p *Policy) outletCommanderCharge(st *state, ids []string) float64 {
	if !p.cfg.OutletChargesCommander {
		return 0
	}
	var v float64
	for _, id := range ids {
		c := st.bf[id]
		if c == nil || !c.IsCommander || c.Owner != st.me || c.Controller != st.me {
			continue
		}
		keep := 1.0
		if p.cfg.SacrificeDyingAnyway {
			keep -= p.dyingAnyway(st, c)
		}
		if p.exiledAnyway(st, c) {
			keep = 0
		}
		charge := p.cfg.CommanderBonus + st.w.CommanderTax*float64(1+st.commanderCasts(c.InstanceID))
		v += keep * charge * st.sacrificeReturnKeep(p.cfg, c)
	}
	return v
}
