package heuristic

// tutor_hold.go is #10202's Config.HoldTutorWaits: holdUp (holdup.go)
// weighs a hand tutor's find against the instants it would leave
// uncastable at the part of the find that waiting a turn would lose, not
// the whole of it.
//
// #8457's PriceTutorCasts (tutor_cast.go) prices Diabolic Tutor's find at
// the best card the own-library model expects, about +3.00 for a 6-drop.
// In bot350's judged positions (#9968) esper-control then tapped out for
// it in its precombat main with Murder, Aetherize and Sphinx's Revelation
// in hand (judged-fa5d050d-442-s1, seed 3502316, turn 10), and with
// Counterspell, Withering Torment, Mystic Confluence and Fierce
// Guardianship (judged-b0ec6ca0-1089-s1, seed 3502204, game turn 24). The
// held Murder was worth 2.58 there, and the tutor 3.00. With the switch
// off the tutor was +0.60, so the same windows held the mana.
//
// A tutor is not a cast this turn makes or loses: the library still
// holds the card next turn, and Diabolic Tutor finds it then for the same
// mana. Waiting costs only the turn the found card comes a turn later. So
// in holdUp's comparison, the find's premium is worth holdRemovalShare of
// itself, the share holdUp already gives held removal's mana for the same
// reason (the card stays, only the window goes). Every set holdUp weighs
// counts a tutor at its flat price plus that share: the window's own
// line, the full set without a hold, and a set that casts the tutor
// beside one (in judged-b0ec6ca0-1089-s1, the tutor beside Withering
// Torment's 3 mana outbid Mystic Confluence's 5). Outside holdUp, and in
// a window with no instant to hold, the tutor keeps its whole price:
// judged-15429854-180-s1 (Demonic Tutor for an answer to Sheoldred)
// holds none and is left as it was.
//
// Only for a hold worth more than the tutor itself. In the first head to
// head, three deals went to the switch off in both seatings, each an
// early mono-black-aristocrats turn that held a cheap answer worth less
// than the tutor it skipped: Infernal Grasp (1.95) over Diabolic Tutor
// (2.50, seed 1020209, turn 4), Withering Torment (2.64) over Demonic
// Tutor (3.50, seed 1020203, turn 5), and Stroke of Midnight with Negate
// (2.27) over Orzhov Signet and Diabolic Tutor (seed 1020310, turn 5). The
// judged windows held Sphinx's Revelation (4.80) and Mystic Confluence
// (7.84) against a tutor of about 3.00.
//
// On in DefaultConfig; off in BaselineConfig and
// `heuristic-without:HoldTutorWaits`.

// tutorWaitLoss is what holding up mana instead of casting c this turn
// takes off c's price in holdUp's comparison: the part of its own-library
// find premium (tutorFindPremium) that waiting a turn keeps.
func (p *Policy) tutorWaitLoss(st *state, c *planCandidate) float64 {
	if !p.cfg.HoldTutorWaits || c == nil || c.card == nil || c.move.Kind == "" {
		return 0
	}
	cp := decode[castParams](c.move.Params)
	prem := p.tutorFindPremium(st, castPurpose(c.card, cp), c.card)
	return holdRemovalShare * prem
}

// withTutorsWaiting is cands with the price of each tutor worth less
// than waitFor (the best hold's value, bestHoldValue) less tutorWaitLoss,
// as copies, and the total taken off. A tutor worth more than every hold
// keeps its price: waiting a turn for less than the card it delays gives
// up more than it keeps.
func (p *Policy) withTutorsWaiting(st *state, cands []*planCandidate, waitFor float64) ([]*planCandidate, float64) {
	if !p.cfg.HoldTutorWaits {
		return cands, 0
	}
	out := make([]*planCandidate, len(cands))
	var off float64
	for i, c := range cands {
		out[i] = c
		if c.value >= waitFor {
			continue
		}
		if loss := p.tutorWaitLoss(st, c); loss > 0 {
			cc := *c
			cc.value -= loss
			out[i] = &cc
			off += loss
		}
	}
	return out, off
}

// bestHoldValue is the most any reserve holdUp could keep is worth
// (holdValue over holdAnchors), 0 when none is payable.
func (p *Policy) bestHoldValue(st *state, base []manaUnit, holds []holdCard) float64 {
	best := 0.0
	if !p.cfg.HoldTutorWaits {
		return best
	}
	for _, a := range holdAnchors(holds) {
		if !canPay(base, a.cost) || p.holdLosesMana(st, a.cost) {
			continue
		}
		best = max(best, holdValue(a, holds))
	}
	return best
}
