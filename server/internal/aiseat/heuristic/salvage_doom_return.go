package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// salvage_doom_return.go is Config.SalvageNetsDoomReturn (#3615 data86):
// SalvageDoomedOwn (#7206, net_removal.go) prices Pongify at the bot's own
// permanent that an opponent's removal on the stack already takes at the
// return alone, the 3/3 Ape, because the permanent is lost either way.
// That is right under Mortify, which gives nothing back. It is wrong under
// a removal that hands the bot the same thing: Generous Gift leaves its
// target's controller a 3/3 Elephant, Beast Within a 3/3 Beast, Rapid
// Hybridization a 3/3 Lizard, Swords to Plowshares life and Path to Exile
// a land. Resolving the salvage first makes that removal fizzle, so the
// bot trades the removal's return for its own and pays a card for the
// swap.
//
// data86's seed 8686306, round 10: esper-control cast Generous Gift at
// simic-ramp's Uro, Titan of Nature's Wrath in dsc-endless-punishment's
// end step. simic-ramp answered with Pongify at its own Uro (+3.15):
// Uro died either way, the Ape replaced the Elephant, and Pongify was
// gone from a hand holding nothing else to cast.
//
// So the salvage is priced at its own return less the best return a
// dooming spell on the stack would have given the bot. Path to Exile's
// land is less than the Ape, so Pongify at a Solemn Simulacrum under
// Path (seed 8686303, round 6) still goes; Gift's Elephant is the Ape's
// equal, so Pongify under it is worth nothing and the bot passes. Only a
// spell's declared target entry is read, as castEntryFor reads it for
// stackHarmTo; an ability's pick declares no return.
//
// Off (the baseline and `heuristic-without:SalvageNetsDoomReturn`) the
// salvage keeps #7206's price.

// doomReturnValue is the most a spell on the stack that an opponent of
// permanent c's controller controls, and that targets c, gives that
// controller back through its declared return (Generous Gift's Elephant).
// Zero when no such spell declares a return.
func (p *Policy) doomReturnValue(st *state, c *protocol.CardView) float64 {
	if c == nil {
		return 0
	}
	best := 0.0
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Kind != "spell" || it.Controller == c.Controller {
			continue
		}
		card := st.stack[it.SourceCardID]
		if card == nil {
			continue
		}
		cp := castParams{AlternativeCost: it.AltCost, Modes: it.Modes}
		for _, ref := range it.Targets {
			if ref.ID != c.InstanceID {
				continue
			}
			e := castEntryFor(card, cp, targetRef{Slot: ref.Slot, Mode: ref.Mode})
			if e == nil || e.Returns == nil {
				continue
			}
			best = max(best, st.returnValue(c, e.Returns)+p.ownFaceDownReturn(st, c, e.Returns))
		}
	}
	return best
}
