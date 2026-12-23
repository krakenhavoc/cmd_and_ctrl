package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// sacrifice_return.go — data50: Spirit-Sister's Call's end-step trigger.
//
// "Choose target permanent card in your graveyard. You may sacrifice a
// permanent that shares a card type with the chosen card. If you do,
// return the chosen card from your graveyard to the battlefield …"
//
// The sacrifice is the own_permanents prompt sacrifice_payoff.go prices,
// but what it buys is the trigger's own target, which no other
// SacrificePayoff field names. Before, the row declared nothing, every
// answer scored 0 ("unrecognised choice") and "choose nothing" won: in
// data50's all-heuristic game 7510520 the dsc-miracle-worker seat
// declined 8 times, a 2/2 Horror token on offer for Ondu Spiritdancer.
// The row now declares SacrificePayoff.ReturnsTarget and, with
// Config.SacrificeReturnsTarget, the payoff is the returned permanent's
// value, priced as a declared reanimation prices its pick
// (reanimationValue): a creature's value, or a permanent's. The cost
// side is sacrificePayoffCost's, unchanged, so a token goes before a
// card and a commander keeps its tax.

// returnedTargetValue is what the resolving trigger of src returns: the
// graveyard card its stack item targets, as a permanent on the bot's
// side. Zero when the view shows no such item or card.
func (st *state) returnedTargetValue(src *protocol.CardView) float64 {
	if src == nil {
		return 0
	}
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.SourceCardID != src.InstanceID || it.Controller != st.me {
			continue
		}
		for _, t := range it.Targets {
			if t.Kind != "card" {
				continue
			}
			c := st.graveyard[t.ID]
			if c == nil || c.Owner != st.me {
				continue
			}
			if isCreature(c) {
				return st.w.CreatureValue(c)
			}
			return st.w.permanentValue(c)
		}
	}
	return 0
}
