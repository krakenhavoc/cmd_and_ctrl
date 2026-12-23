package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// doomed_cast.go: #7461 (#3615 judged44), Config.PriceDoomedCasts.
//
// judged-d1c33589-1332-s3 (seed 7501510, round 9, lcc-ahoy-mateys): with
// its own Marauding Raptor out ("Whenever another creature you control
// enters, this creature deals 2 damage to it"), the bot cast Malcolm,
// Keen-Eyed Navigator (2/2), which died at once, and then Benthic
// Biomancer (1/1), which died too, over a castable Pitiless Plunderer
// (1/4) and Seafloor Oracle (2/3). #7183 taught the bot that a creature
// token whose toughness the bot's own entering damage reaches dies as it
// enters (doomedTokenBody, empty_activations.go, reading the Raptor's
// declared entering_damage); a creature spell's body was still priced as
// if it stayed.
//
// Under the switch a nontoken creature cast whose printed toughness that
// damage reaches, and which is not indestructible, gives back what
// resolvedValueFor counted for its lasting body, as temporaryBodyDelta
// does for an evoked one: its permanent value at the summoning-sick
// share. What the card does as it enters or dies is priced elsewhere and
// is kept. A creature with no printed toughness (an X/X that enters with
// counters) is left alone.

// doomedCastDelta is what a creature cast loses under PriceDoomedCasts
// when it dies to the bot's own entering damage: minus its lasting body,
// and 0 otherwise.
func (p *Policy) doomedCastDelta(st *state, card *protocol.CardView) float64 {
	if !p.cfg.PriceDoomedCasts || card == nil || card.IsToken || !isCreature(card) || card.Toughness <= 0 {
		return 0
	}
	if hasKeyword(card, "indestructible") {
		return 0
	}
	if d := st.enteringDamage(); d <= 0 || d < card.Toughness {
		return 0
	}
	return -st.w.permanentValue(card) * st.w.SickCreature
}
