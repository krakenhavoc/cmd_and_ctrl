package heuristic

import (
	"sort"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// outlet_payoffs.go is Config.OutletFeedsPayoffs (#6699): a permanent
// that is the bot's first free sacrifice outlet is worth the death
// payoffs it feeds.
//
// outletCastValue (#6595) prices an outlet that makes mana (Ashnod's
// Altar) by the tokens it can sacrifice. Any other outlet was its body.
// With Dictate of Erebos and Syr Konrad out, the bot put back Plague
// Belcher and left Carrion Feeder, whose two sacrifices take both of the
// last opponent's blockers (judged-3654fe08-2089-s0).
//
// Each of the bot's cheapest creatures, up to outletFodderCap, is worth
// sacrificing for what its death pays less the creature itself: the
// drains of the bot's death_payoff rows, and for each of its edict rows
// the next cheapest creature of each opponent, whose own death the rows
// that see every creature's death drain for too.

// outletFeedsValue is what permanent c adds by being the bot's first
// free sacrifice outlet. Zero for a card that is none, and when the bot
// already has one.
func (p *Policy) outletFeedsValue(st *state, c *protocol.CardView) float64 {
	if !p.cfg.OutletFeedsPayoffs || !p.cfg.DeathDrains || !hasSacrificeOutlet(c) {
		return 0
	}
	var own, every, edicts int
	var fodder []float64
	victims := map[string][]float64{}
	for _, b := range st.bfCards() {
		if b.Controller != st.me {
			if isCreature(b) {
				victims[b.Controller] = append(victims[b.Controller], st.permanentValue(b))
			}
			continue
		}
		if b.Unimplemented || b.InstanceID == c.InstanceID {
			continue
		}
		if hasSacrificeOutlet(b) {
			return 0
		}
		payoff := deathExtraTriggers(b) > 0
		for _, r := range deathDrainRows(b) {
			n := r.each*len(st.opps) + r.target
			own += n
			if r.any {
				every += n
			}
			payoff = true
		}
		for i := range b.AbilityRows {
			if r := &b.AbilityRows[i]; r.Kind == "triggered" && r.Purpose != nil && r.Purpose.DeathPayoff && isEdict(r.Purpose) {
				edicts++
				payoff = true
			}
		}
		if isCreature(b) && !b.IsCommander && !payoff {
			fodder = append(fodder, st.permanentValue(b))
		}
	}
	if own+edicts == 0 || len(st.opps) == 0 {
		return 0
	}
	for _, v := range victims {
		sort.Float64s(v)
	}
	sort.Float64s(fodder)
	mult := st.deathMultiplier(c)
	var total float64
	for i, f := range fodder[:min(len(fodder), outletFodderCap)] {
		gain := p.cfg.DamageToOpponent * float64(own*mult)
		for _, o := range st.opps {
			vs := victims[o.ID]
			for k := i * edicts * mult; k < min((i+1)*edicts*mult, len(vs)); k++ {
				gain += vs[k]/float64(len(st.opps)) + p.cfg.DamageToOpponent*float64(every)
			}
		}
		if gain <= f {
			break
		}
		total += gain - f
	}
	return max(total-p.outletPriced(st, c), 0)
}

// outletPriced is what outletCastValue already gives an outlet that only
// makes mana (Ashnod's Altar) for feeding the bot's death payoffs, so the
// same deaths are not paid for twice.
func (p *Policy) outletPriced(st *state, c *protocol.CardView) float64 {
	v, ok := p.outletCastValue(st, c)
	if !ok {
		return 0
	}
	return v - st.w.utilityPermanentValue(c)
}
