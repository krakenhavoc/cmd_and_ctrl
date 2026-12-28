package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// storm_copies.go is Config.PriceStormCopies (#8334, bot138): a storm
// spell's cast is priced with the copies storm makes of it.
//
// Storm copies a spell once for each other spell cast before it this
// turn, by any player (CR 702.40a), and two storm triggers count twice
// (CR 702.40b). The view carried no count, so a storm cast was priced as
// one copy whatever the turn had seen: Grapeshot at storm 5 (6 damage)
// at the price of the first spell's 1, and in bot138's games (seed
// 13800003, round 15) Grapeshot at storm 1 and then 3 at the same price.
// PlayerView.SpellsCastThisTurn now carries each seat's count
// (CastTally.Total; a copy is not cast, CR 707.10), and the sum is the
// storm count of a spell cast now.
//
// Each copy is priced at StormCopyWeight of what the spell itself is
// worth: its resolved value and its picks' harm, the two parts of the
// cast's price a copy repeats (not its costs, which a copy doesn't pay).
// A spell worth nothing, or worse, keeps its copies at nothing. At most
// StormCopyCap copies are priced. The turn plan's order (plan_storm.go)
// already casts the rest of the turn first, and stormLift prices the
// copies that order makes: one for each member cast before a storm member,
// so a plan can take a cheap cantrip for the count it adds. (A targeted
// cast is never a plan member, so this reaches only an untargeted storm
// spell, Elemental Eruption; castBeforeStorm moves a cast ahead of
// Grapeshot.)

// spellsCastThisTurn is how many spells every seat has cast this turn:
// the storm count of a spell cast now.
func (st *state) spellsCastThisTurn() int {
	if st.view == nil {
		return 0
	}
	n := 0
	for i := range st.view.Seats {
		n += st.view.Seats[i].SpellsCastThisTurn
	}
	return n
}

// stormCopiesValue is what storm's copies add to a cast of card worth
// effectV on resolution and targetV at its picks.
func (p *Policy) stormCopiesValue(st *state, card *protocol.CardView, effectV, targetV float64) float64 {
	if !p.cfg.PriceStormCopies || card == nil || card.Purpose == nil || card.Purpose.Storm <= 0 {
		return 0
	}
	count := st.spellsCastThisTurn()
	n := min(count*card.Purpose.Storm, p.cfg.StormCopyCap)
	per := (effectV + max(0, targetV)) * p.cfg.StormCopyWeight
	if per <= 0 {
		return 0
	}
	if count*card.Purpose.Storm < p.cfg.StormCopyCap {
		// The turn plan prices a copy for each member cast before it.
		if st.stormCopy == nil {
			st.stormCopy = map[string]float64{}
		}
		st.stormCopy[card.InstanceID] = max(st.stormCopy[card.InstanceID], per*float64(card.Purpose.Storm))
	}
	if n <= 0 {
		return 0
	}
	return float64(n) * per
}

// stormCopiesPriced is how many storm copies stormCopiesValue prices for
// a cast of card now, so the copy engines' copies share its cap.
func (p *Policy) stormCopiesPriced(st *state, card *protocol.CardView) int {
	if !p.cfg.PriceStormCopies || card == nil || card.Purpose == nil || card.Purpose.Storm <= 0 {
		return 0
	}
	return min(st.spellsCastThisTurn()*card.Purpose.Storm, p.cfg.StormCopyCap)
}

// stormLift is what the turn plan's members cast before a storm member
// add to it, in order: one copy each (Purpose.Storm copies, for two
// triggers), as castEngineLift prices an engine's yield off the members
// after it. A held instant is not cast this turn, and a land is not cast.
func stormLift(cands []*planCandidate, order []int, mask uint) float64 {
	var v float64
	before := 0
	for _, i := range order {
		if mask&(1<<i) == 0 {
			continue
		}
		c := cands[i]
		if c.stormCopy > 0 {
			v += float64(before) * c.stormCopy
		}
		if !c.instant && c.card != nil && !isLand(c.card) {
			before++
		}
	}
	return v
}
