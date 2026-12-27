package heuristic

import (
	"sort"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// enter_removal.go is Config.PriceEnterRemoval (#7040): a creature whose
// enters trigger destroys or exiles a creature an opponent controls is
// priced with that removal.
//
// Ravenous Chupacabra's and Lamentation's "When this creature enters,
// destroy target creature an opponent controls" is a triggered row, and
// a cast (and, since #7009, an encore or unearth) was priced by the body
// and the card's declared enters purpose only, so the removal was left
// out. Lamentation's encore makes a token copy per opponent, each with
// the trigger: three removals on a four-seat table. The card now declares
// `enters_removes_creature` (and so does the encore row, since a
// graveyard card carried no purpose of its own on the wire then), and each
// removal is priced as a removal spell's pick on that creature
// (targetsValue), the best opposing creatures first, one each.
//
// Off (the baseline and the arena's `heuristic-noenterremoval`) the
// removal is left out, as before.

// enterRemovalValue is what n enters-trigger removals are worth: the
// removal prices of the n best creatures the opponents control, one
// each.
func (p *Policy) enterRemovalValue(st *state, n int) float64 {
	if !p.cfg.PriceEnterRemoval || n <= 0 || st.view == nil {
		return 0
	}
	var vals []float64
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		// #8643 (team_trigger_losses.go): not the teammate's either.
		if !p.opposingCard(st, c) || !isCreature(c) || st.passesAway(c) || st.ownPasser(c) {
			continue
		}
		if v := st.targetsValue(p.cfg, []targetRef{{Kind: "card", ID: c.InstanceID}}); v > 0 {
			vals = append(vals, v)
		}
	}
	sort.Sort(sort.Reverse(sort.Float64Slice(vals)))
	var v float64
	for i := 0; i < n && i < len(vals); i++ {
		v += vals[i]
	}
	return v
}

// entersRemoves is the removal a card's enters trigger declares.
func entersRemoves(c *protocol.CardView) int {
	if c == nil || c.Purpose == nil {
		return 0
	}
	return c.Purpose.EntersRemovesCreature
}

// graveyardRowRemoves is the removal the graveyard row the activation
// names declares for its card's enters trigger.
func (st *state) graveyardRowRemoves(cp activateParams) int {
	card := st.graveyard[cp.SourceCardID]
	if card == nil {
		return 0
	}
	for i := range card.ZoneAbilities {
		if r := &card.ZoneAbilities[i]; r.Index == cp.AbilityIndex && r.Purpose != nil {
			return r.Purpose.EntersRemovesCreature
		}
	}
	return 0
}
