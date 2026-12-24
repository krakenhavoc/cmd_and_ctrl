package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// loyalty_before_cast.go is Config.LoyaltyBeforeCast (#7088's follow-on
// to #7060): a free plus loyalty ability is activated before a cast in
// the bot's own main phase.
//
// free_before_hold.go makes the loyalty ability before a hold's pass. A
// cast that outranks the ability had the same flaw in another form: once
// #7088 priced Despark's exile at an indestructible Purphoros as the
// removal it is, the cast outbid Elspeth, Sun's Champion's +1 in
// free-before-hold-09be7838-1024-s1, and the +1 is the move the judge
// wanted first. A plus ability costs no mana and removes nothing, so
// making it first loses the cast nothing: the next window offers the
// cast again (CR 606.3 allows one loyalty ability per permanent per turn,
// at sorcery speed, so the ability is the one that can be lost).
//
// So in the bot's own sorcery-speed window, when the decision is an
// instant or a sorcery whose purpose declares no sweep (a wipe would kill
// the tokens a +1 makes), the best loyalty ability on offer with a positive loyalty cost,
// no mana and a price above PassThreshold goes first. A minus ability is
// left to the ordinary ranking: what it removes may be what the cast
// needs gone, or the walker may not survive it. So is a permanent spell,
// which a +1 may want on the battlefield first (Ajani's counter on the
// new creature, Anointed Procession before Elspeth's Soldiers).

// loyaltyBeforeCast returns the plus loyalty ability to activate before
// the cast d, and true, or d and false.
func (p *Policy) loyaltyBeforeCast(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	if !p.cfg.LoyaltyBeforeCast || !st.sorcerySpeed || d.Index < 0 || d.Index >= len(moves) || moves[d.Index].Kind != legal.KindCast {
		return d, false
	}
	cp := decode[castParams](moves[d.Index].Params)
	card := st.castSource(cp.InstanceID)
	if card == nil || isPermanentSpell(card) || len(castPurpose(card, cp).sweeps) > 0 {
		return d, false
	}
	vals := st.generalVals
	if len(vals) != len(moves) {
		return d, false
	}
	best := -1
	for i, m := range moves {
		if vals[i] <= p.cfg.PassThreshold || m.Cost == nil || m.Cost.Loyalty <= 0 || !st.loyaltyNoMana(m) {
			continue
		}
		if p.lootWaitsForCast(st, m, card) {
			// #7888 (land_fetch_loot.go): Cultivate's land is the
			// loot's discard.
			continue
		}
		if best < 0 || vals[i] > vals[best] {
			best = i
		}
	}
	if best < 0 {
		return d, false
	}
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("%s before the cast (+%.2f); %s", moves[best].Label, vals[best], d.Reason)}, true
}
