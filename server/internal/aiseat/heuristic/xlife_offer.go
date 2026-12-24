package heuristic

import (
	"sort"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// xlife_offer.go is Config.OfferXLifeSteps (#6711): the bot asks the
// enumerator for the X values worth announcing for a sweep whose X is
// paid in life.
//
// The enumerator announces Toxic Deluge at the largest X the life
// allows, life - 1, and the bot chooses among moves, so with the life
// priced (xlife_sweep.go) it could only cast a Deluge at X=33 or not at
// all. In #3615's round 9 it paid 20 of 34 life for a sweep whose largest
// toughness on the board was 5 (seed 5003, judged-cb617918-1012-s2).
//
// Through aiseat.XOfferer (legal.Options.OfferX) the bot names each
// distinct toughness of a creature on the battlefield inside the move's
// open X range: the X that removes every creature of that toughness or
// less. The enumerator offers each as one more move of the same cast,
// and the move price (the sweep at that X less the life it pays) picks
// the smallest X that removes what the sweep is worth casting for. Off
// (the baseline and the arena's `heuristic-maxxlife`) the one largest X
// is offered, as before.

// XOfferer is implemented by Policy. See aiseat.XOfferer.
var _ aiseat.XOfferer = (*Policy)(nil)

// XOffer implements aiseat.XOfferer. Nil with Config.OfferXLifeSteps off.
func (p *Policy) XOffer(in aiseat.Input) legal.XOffer {
	if !p.cfg.OfferXLifeSteps {
		return nil
	}
	p.mu.Lock()
	st := p.newState(in)
	p.mu.Unlock()
	var toughness []int
	seen := map[int]bool{}
	if st.view != nil {
		for i := range st.view.Battlefield.Cards {
			c := &st.view.Battlefield.Cards[i]
			if !isCreature(c) {
				continue
			}
			if t := effectiveToughness(c); t > 0 && !seen[t] {
				seen[t] = true
				toughness = append(toughness, t)
			}
		}
	}
	sort.Ints(toughness)
	return func(card uuid.UUID, lo, hi int) []int {
		// #7548: castSource, not the bot's own hand: a free cast (Extract
		// Brain, cascade, discover, Diluvian Primordial) comes out of an
		// opponent's hand, exile, a graveyard or a library, and was asked
		// about here as an unknown card, so it kept the one largest X.
		c := st.castSource(card.String())
		if c == nil || !paysXLife(c) {
			return nil
		}
		sweepsX := false
		for _, s := range cardPurpose(c).sweeps {
			if s.AmountIsX {
				sweepsX = true
			}
		}
		if !sweepsX {
			return nil
		}
		var out []int
		for _, t := range toughness {
			if t >= lo && t <= hi {
				out = append(out, t)
			}
		}
		return out
	}
}
