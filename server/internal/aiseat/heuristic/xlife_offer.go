package heuristic

import (
	"sort"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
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

// XOffer implements aiseat.XOfferer: the X values of a pay-X-life sweep
// (Config.OfferXLifeSteps), of an enters steal bounded by X
// (Config.StealAtCheapestX, enter_steal_x.go), of a cast trigger that
// makes each player sacrifice X creatures (Config.PriceCastEdictX,
// cast_edict_x.go), of a card cycled for X (Config.PriceCycledPayoffs,
// cycled_targets.go), of an activation's energy X draw
// (Config.EnergyXDrawsToRoom, energy_x_draw.go) and of a cast whose
// targets' mana value the X bounds (Config.PriceBoundX, x_bound_cast.go).
// Nil with all six off.
func (p *Policy) XOffer(in aiseat.Input) legal.XOffer {
	if !p.cfg.OfferXLifeSteps && !p.cfg.StealAtCheapestX && !p.cfg.PriceCastEdictX && !p.cfg.PriceCycledPayoffs && !p.cfg.EnergyXDrawsToRoom && !p.cfg.PriceBoundX {
		return nil
	}
	p.mu.Lock()
	st := p.newState(in)
	p.mu.Unlock()
	life := p.xLifeOffer(st)
	return func(card uuid.UUID, lo, hi int) []int {
		// #8946 (energy_x_draw.go): an activation's source, whose energy
		// X draws.
		if src := st.bf[card.String()]; src != nil {
			if xs := p.energyXDrawOffer(st, src, lo, hi); len(xs) > 0 {
				return xs
			}
		}
		// #7548: castSource, not the bot's own hand: a free cast (Extract
		// Brain, cascade, discover, Diluvian Primordial) comes out of an
		// opponent's hand, exile, a graveyard or a library, and was asked
		// about here as an unknown card, so it kept the one largest X.
		c := st.castSource(card.String())
		// Priced as kicked: the hook is not told which costs the cast
		// pays, and an unkicked cast opens no X unless its own cost has one.
		if xs := p.stealXs(st, c, castParams{InstanceID: card.String(), OptionalCosts: []int{0}}, lo, hi); len(xs) > 0 {
			return xs
		}
		if xs := p.castEdictXs(st, c, lo, hi); len(xs) > 0 {
			return xs
		}
		// #8753 (cycled_targets.go): a card cycled for X.
		if xs := p.cycleXs(st, c, lo, hi); len(xs) > 0 {
			return xs
		}
		// #9783 (x_bound_cast.go): a cast whose targets the X bounds.
		if xs := p.boundXs(c, lo, hi); len(xs) > 0 {
			return xs
		}
		return life(c, lo, hi)
	}
}

// xLifeOffer is XOffer for a sweep whose X is paid in life.
func (p *Policy) xLifeOffer(st *state) func(c *protocol.CardView, lo, hi int) []int {
	if !p.cfg.OfferXLifeSteps {
		return func(*protocol.CardView, int, int) []int { return nil }
	}
	var toughness []int
	seen := map[int]bool{}
	if st.view != nil {
		for i := range st.view.Battlefield.Cards {
			c := &st.view.Battlefield.Cards[i]
			if !isCreature(c) {
				continue
			}
			// data197: and the toughness itself. A creature with
			// damage marked dies to its toughness less the damage, but
			// the sweep's price (sweepShare) reads a -X/-X kill against
			// the toughness, so with the smaller X alone a damaged 7/8
			// looked like it lived through every X but the cap.
			for _, t := range []int{effectiveToughness(c), c.Toughness} {
				if t > 0 && !seen[t] {
					seen[t] = true
					toughness = append(toughness, t)
				}
			}
		}
	}
	sort.Ints(toughness)
	return func(c *protocol.CardView, lo, hi int) []int {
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
