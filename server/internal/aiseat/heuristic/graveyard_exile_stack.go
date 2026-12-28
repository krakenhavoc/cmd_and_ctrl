package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// graveyard_exile_stack.go is Config.ExileAnswersStackPick (#9671, #8362
// look-ahead): a single-card graveyard exile in response to an opposing
// stack item aimed at the card.
//
// A whole-graveyard exile already read the stack (graveyardExileHold's
// stackAimsAtGraveyard, #8219). A single-card one (Scavenging Ooze, Lion
// Sash, Cling to Dust) priced every opposing nonland card at FuelIdle, so
// with Animate Dead on the stack at a 2/2 creature card, the bot's Lion
// Sash exiled the 6/6 beside it at the same +1.60 and the reanimation
// resolved. With the switch on, the card a stack item aims at is worth
// stackGraveyardPick plus its mana value more: the exile answers it.
//
// Fair play (ADR 0247 §3): the stack and graveyards are public.

// stackAimsAtCard is what exiling graveyard card c answers on the stack:
// stackGraveyardPick plus c's mana value for each opposing stack item
// aimed at it, zero when none is.
func (st *state) stackAimsAtCard(c *protocol.CardView) float64 {
	if c == nil {
		return 0
	}
	var v float64
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Controller == st.me || st.mate(it.Controller) {
			continue
		}
		for _, t := range it.Targets {
			if t.ID == c.InstanceID {
				v += stackGraveyardPick + float64(manaValue(c.ManaCost, 0))
			}
		}
	}
	return v
}
