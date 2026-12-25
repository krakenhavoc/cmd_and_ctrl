package heuristic

// activation_return_cost.go is #8069's Config.ActivationReturnsTokenCost.
//
// A cast's return-a-permanent additional cost is charged selfReturnCost
// (moves.go, #5247), but an activated ability's "Return a land you control
// to its owner's hand" (activateParams.ReturnIDs, #1213) was charged
// nothing, so every "(returning X)" variant of one activation tied and the
// enumerator's first one was taken. In #3615 judged71 (seed 7171204, round
// 6) that was Wonderscape Sage returning the Forest Dryad token Jyoti had
// just made, for the same draw a tapped Island gives.
//
// A token put into a hand ceases to exist (CR 111.7), so it costs its
// whole permanentValue, as selfReturnCost charges it. A returned card is
// left free: whether a land back in hand costs anything turns on the land
// drops left and what the row does with it, which the row's own price
// already weighs. Ninjutsu prices its returned attacker itself
// (ninjutsu.go) and never reaches this.

// activationReturnCost is what returning ids to pay an activated
// ability's cost gives up: each token's whole value. Zero when the
// Config does not price it.
func (p *Policy) activationReturnCost(st *state, ids []string) float64 {
	if !p.cfg.ActivationReturnsTokenCost {
		return 0
	}
	var v float64
	for _, id := range ids {
		if c := st.bf[id]; c != nil && c.IsToken {
			v += st.selfReturnCost(c)
		}
	}
	return v
}
