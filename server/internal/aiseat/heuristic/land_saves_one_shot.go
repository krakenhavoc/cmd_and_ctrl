package heuristic

import (
	"fmt"
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// land_saves_one_shot.go is #8642's Config.LandBeforeOneShotMana: a cast
// that its repeatable mana can't pay for waits for the turn's untapped
// land drop, so the land pays in place of a Treasure.
//
// A cast priced above the land drop is made first: a commander from the
// command zone is often worth more than the land (+9.76 against +8.03).
// When the untapped lands and rocks don't cover its cost, the auto-tapper
// sacrifices a Treasure, and the land is played right after. judged103's
// games had it twice in 71 casts made before a land drop that turn:
// Dragonlord Ojutai with four lands and two Treasures (seed 10300100,
// round 5), and Blaster Hulk with four lands, Arcane Signet and two
// Treasures that make two mana each under Goldspan Dragon (seed 10300305,
// round 5). The land first keeps one Treasure in each.
//
// With the switch on, in the bot's own main phase with the stack empty,
// a decision that casts a spell whose cost the bot's repeatable mana does
// not pay (manaAvailable, which leaves the one-shot sources out) plays
// instead the best land drop that enters untapped, adds mana and is
// priced above the pass threshold. The cast is decided again in the next
// window. Three cases keep the cast first: a landfall payoff is on offer,
// so the land waits to set it off (as FetchBeforeCasts keeps it, #6903);
// the cast discards or otherwise spends that land; and the bot has no
// one-shot mana to save. An X spell is LandBeforeX's (#6902), which runs
// first.
func (p *Policy) landBeforeOneShotMana(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	if !p.cfg.LandBeforeOneShotMana || !st.sorcerySpeed || d.Index < 0 || d.Index >= len(moves) ||
		moves[d.Index].Kind != legal.KindCast || len(st.generalVals) != len(moves) || len(st.view.Stack.Cards) > 0 {
		return d, false
	}
	if len(st.oneShotUnits()) == 0 || st.landfallCastOnOffer(moves) {
		return d, false
	}
	m := moves[d.Index]
	cp := decode[castParams](m.Params)
	card := st.castSource(cp.InstanceID)
	if card == nil {
		return d, false
	}
	cost, ok := st.planCastCost(m, card, cp)
	if !ok || cost.total() == 0 {
		return d, false
	}
	mm := p.manaModel(st)
	now := st.manaAvailable(mm)
	if _, paid := payMana(slices.Clone(now), cost, nil); paid {
		return d, false
	}
	spent := map[string]bool{}
	for _, ids := range [][]string{cp.DiscardIDs, cp.AltCostIDs, cp.ExileFromHandIDs, cp.RevealIDs} {
		for _, id := range ids {
			spent[id] = true
		}
	}
	best, bestVal := -1, p.cfg.PassThreshold
	for i := range moves {
		if moves[i].Kind != legal.KindLand || st.generalVals[i] <= bestVal {
			continue
		}
		id := decode[castParams](moves[i].Params).InstanceID
		c := st.castSource(id)
		if c == nil || spent[id] || !p.landEntersUntapped(st, c) ||
			len(st.withUntappedLand(c).manaAvailable(mm)) <= len(now) {
			continue
		}
		best, bestVal = i, st.generalVals[i]
	}
	if best < 0 {
		return d, false
	}
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("land drop before the cast, so it pays in place of a Treasure (%s) (+%.2f)", d.Reason, bestVal)}, true
}
