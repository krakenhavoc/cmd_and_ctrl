package heuristic

import (
	"math"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// shield_option.go is #9908's Config.ShieldOptionValue: a team shield in
// hand is worth what it would save from a sweep, not only a card.
//
// A spell that shields the bot's whole side (Heroic Intervention, Teferi's
// Protection, Flawless Maneuver, Dawn's Truce) was cast whenever its save
// cleared Weights.Hand (shieldCastValue). In seed 288205, turn 14,
// group-hug cast Heroic Intervention to save two of seven 1/2 Spider
// tokens from combat damage while the last opponent held five cards: the
// hand a wipe comes from.
//
// An earlier attempt (bot294's KeepShields) kept a save below a fixed bar,
// counter_threat.go's 4.0 × threatsToCome, whatever the board. Here the
// card's price is what keeping it is worth: the bot's side a sweep would
// take (each creature's permanentValue) times the chance one of the
// opponents' cards in hand is a sweep (shieldSweepShare per card). The
// shield is cast when the save now clears the larger of that and
// Weights.Hand. So a big board facing full hands keeps it for small saves,
// and a small board, or empty hands, spends it as before. It is not
// charged under a sweep on the stack (the moment it was kept for), nor for
// a lethal save, nor a shield cast from anywhere but hand or command zone.

// shieldSweepShare is the chance one unseen card in an opponent's hand is
// a sweep the shield answers: a Commander deck plays three to six wipes
// among about 65 spells.
const shieldSweepShare = 0.07

// shieldOption is what keeping the team shield for a sweep is worth: q ×
// the bot's creatures, q the chance the opponents' hands hold a sweep.
// Zero with the switch off, for a shield that neither protects nor makes
// indestructible (a team pump answers no sweep), with a sweep already on
// the stack, or with nothing in the opponents' hands.
func (p *Policy) shieldOption(st *state, card *protocol.CardView, saved float64) float64 {
	if !p.cfg.ShieldOptionValue || saved >= shieldLethalSave || card.Purpose == nil ||
		!card.Purpose.Declares("survive") && !card.Purpose.Declares("protect") || p.sweepOnStack(st) {
		return 0
	}
	hand := 0
	for _, o := range st.opps {
		hand += o.Hand
	}
	if hand == 0 {
		return 0
	}
	var stake float64
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == st.me && isCreature(c) {
			stake += st.permanentValue(c)
		}
	}
	q := 1 - math.Pow(1-shieldSweepShare, float64(hand))
	return q * stake
}

// sweepOnStack reports whether an item on the stack sweeps one of the
// bot's creatures.
func (p *Policy) sweepOnStack(st *state) bool {
	if len(st.view.StackItems) == 0 {
		return false
	}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || !isCreature(c) {
			continue
		}
		if t, ok := st.threatsTo(c, p.cfg.RemovalConfidence); ok && t.sweep {
			return true
		}
	}
	return false
}
