package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// crack_mana.go is judged81's Config.TakeKeepsCrackMana (#3615): an
// activation in the bot's own turn does not spend the mana a one-shot
// crack waiting for the turn's leftover window needs, when the crack is
// worth more there.
//
// A Clue's draw is a one-shot source's row (one_shot.go). Outside ADR
// 0126 §5's leftover windows it pays its source's board value, so it
// waits for the bot's last main phase or the end step before its turn,
// where #6759 cracks it for nothing. Nothing kept that mana for it. In
// judged81's seed 8181207 (round 11, precombat main) the mkc-deep-clue-sea
// seat had an empty hand, three Clues and four open mana. Each Clue's
// draw priced −0.40 there (+1.20 once free), and Tocasia's Dig Site's
// "{3}, {T}: Surveil 1." (+0.50) took three of the four mana. No Clue was
// cracked before the seat untapped, and Morska, Undersea Sleuth and
// Tireless Tracker lost the counters a second draw gives.
//
// So with the switch on, in the bot's own turn outside a leftover window,
// an untargeted activation of a noncreature permanent, priced below the
// best such crack's leftover price, waits when paying it leaves too little
// mana for the crack. A cast keeps its price: the turn plan weighs casts
// against each other, and a creature cast now attacks sooner. So does a
// row with a target or a sacrifice, or a creature's own row: an equip
// or a pump counts in this turn's combat, which its flat price does not
// show (Sword of the Animist's lethal equip, attach_pick_test.go, is
// +0.90). A crack of another one-shot source is not held back either,
// since it is the same kind of move.

// waitingCrack is the best one-shot crack on offer that waits for a
// leftover window of this turn, and its price there: its value now plus
// the board value its source pays outside that window.
func (p *Policy) waitingCrack(st *state, moves []legal.Move, vals []float64) (int, float64) {
	if !p.cfg.TakeKeepsCrackMana || !p.cfg.CrackOneShots || !st.myTurn || st.leftover || len(vals) != len(moves) {
		return -1, 0
	}
	best, bestVal := -1, 0.0
	for i, m := range moves {
		if m.Kind != legal.KindActivate {
			continue
		}
		src := st.bf[decode[activateParams](m.Params).SourceCardID]
		if !st.oneShotSource(src) || p.crackedFree(st, src) || (p.cfg.OneShotAnswersWait && st.oneShotAnswer(src)) {
			continue
		}
		v := vals[i] + p.selfSacrificeCost(st, src)
		if v > p.cfg.LeftoverThreshold && (best < 0 || v > bestVal) {
			best, bestVal = i, v
		}
	}
	return best, bestVal
}

// takeSpendsCrack reports whether moves[take], an activation priced
// takeVal, leaves the waiting crack moves[crack] (priced crackVal in its
// leftover window) unpayable when the crack is worth more.
func (p *Policy) takeSpendsCrack(st *state, moves []legal.Move, take int, takeVal float64, crack int, crackVal float64) bool {
	if take < 0 || crack < 0 || take == crack || moves[take].Kind != legal.KindActivate || takeVal >= crackVal {
		return false
	}
	ap := decode[activateParams](moves[take].Params)
	src := st.bf[ap.SourceCardID]
	// An equip, a pump or any other row aimed at something, and a
	// creature's own row, can count in this turn's combat, which a flat
	// activation price does not show (Sword of the Animist's lethal equip
	// is +0.90).
	if src == nil || isCreature(src) || st.oneShotSource(src) || len(ap.Targets) > 0 || len(ap.SacrificeIDs) > 0 {
		return false
	}
	return p.takeSpendsWaiting(st, moves, take, takeVal, crack, crackVal)
}
