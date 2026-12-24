package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// exposed_loyalty.go is Config.PriceExposedLoyalty (#7720): a minus
// loyalty ability is charged for the planeswalker it leaves within reach
// of an opposing attacker.
//
// costValue charges a minus ability its counters at one price each,
// however few are left. Grist, the Hunger Tide on 3 used its −2 on a small
// creature for a flat 1.34 sacrifice payoff, against 0.90 for the +1 that
// takes it to 4 (judged-4781eba2-1292-s1); Ugin, the Ineffable on 4 used
// its −3 on Erdwal Illuminator, a 1/3, and stayed at 1
// (judged-3c0bc43a-729-s1). On both boards no opposing creature had the
// power to take the walker down in one hit before the ability, and every
// opponent had one after it.
//
// The charge is what the planeswalker is still worth after the ability,
// the permanent the next swing takes (CR 306.8, 704.5i), times how much
// more likely the ability makes it that some opponent takes it: each
// opponent with an attacker of enough power is given exposedChance of
// sending it there and getting through, and the walker is lost if any one
// does. A creature the
// ability itself targets is left out of the reach, so a −3 that kills the
// one creature able to hit the walker is not charged. An opponent already
// able to finish the walker at its present loyalty adds nothing: the
// ability does not change that risk. Blockers are not counted; a flyer
// or a second attacker gets past one, and exposedChance stands for them.

// exposedChance is the chance an opponent with an attacker able to finish
// the walker sends it and gets through.
const exposedChance = 0.5

// exposedLoyaltyCost is what m's minus loyalty cost adds for leaving its
// planeswalker within one attacker's reach.
func (p *Policy) exposedLoyaltyCost(st *state, m legal.Move) float64 {
	if !p.cfg.PriceExposedLoyalty || m.Kind != legal.KindActivate || m.Cost == nil || m.Cost.Loyalty >= 0 || len(st.opps) == 0 {
		return 0
	}
	src := st.bf[m.Source.String()]
	if src == nil || src.Controller != st.me || !isType(src, "planeswalker") {
		return 0
	}
	have := src.Counters["loyalty"]
	after := have + m.Cost.Loyalty
	if after <= 0 {
		// costValue already charges the whole permanent.
		return 0
	}
	skip := map[string]bool{}
	for _, t := range decode[activateParams](m.Params).Targets {
		skip[t.ID] = true
	}
	// The chance some opponent finishes the walker, after the ability
	// and as it stands now.
	safeAfter, safeNow := 1.0, 1.0
	for _, o := range st.opps {
		hit := st.biggestHit(o.ID, skip)
		if hit >= after {
			safeAfter *= 1 - exposedChance
		}
		if hit >= have {
			safeNow *= 1 - exposedChance
		}
	}
	risk := safeNow - safeAfter
	if risk <= 0 {
		return 0
	}
	worth := st.permanentValue(src) + st.w.loyaltyChange(src, m.Cost.Loyalty)
	if worth <= 0 {
		return 0
	}
	return risk * worth
}

// biggestHit is the greatest power among seat's creatures that can attack,
// those in skip left out.
func (st *state) biggestHit(seat string, skip map[string]bool) int {
	best := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != seat || !isCreature(c) || hasKeyword(c, "defender") || skip[c.InstanceID] {
			continue
		}
		best = max(best, combatPower(c))
	}
	return best
}
