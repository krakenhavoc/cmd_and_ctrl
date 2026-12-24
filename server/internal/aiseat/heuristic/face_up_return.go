package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// face_up_return.go is #7975's Config.PriceFaceUpReturns (data74, seed
// 7407301, turn 8).
//
// valueOfTurnFaceUp prices the turn-face-up special action at the flat
// SpecialActionValue plus what the card's Purpose.FaceUp declares.
// Den Protector's "when this creature is turned face up, return target
// card from your graveyard to your hand" declared nothing, so its
// megamorph flip was +1.10, under the "nothing worth doing" bar: seat 2
// passed its own end step with eight idle mana (Wilderness Reclamation)
// and Steelbane Hydra, Hydra Omnivore and Cultivate in its graveyard, and
// was offered the flip in 42 windows without taking it.
//
// The card now declares the return as Purpose.FaceUp's GraveyardReturn
// (any card, to hand). With the switch on, the flip is credited with the
// cards of that kind the bot's graveyard holds, up to the count, at
// Weights.Hand each, as graveyardReturnValue prices a Class level's
// return to hand. An empty graveyard adds nothing.

// faceUpReturnValue is what the graveyard return face-up purpose fu
// declares is worth to the bot.
func (p *Policy) faceUpReturnValue(st *state, fu *protocol.PurposeView) float64 {
	if !p.cfg.PriceFaceUpReturns || fu == nil || fu.GraveyardReturn == nil || !fu.GraveyardReturn.ToHand || st.seat == nil {
		return 0
	}
	return st.graveyardReturnValue(fu.GraveyardReturn)
}
