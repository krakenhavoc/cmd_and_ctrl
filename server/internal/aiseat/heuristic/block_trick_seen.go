package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// block_trick_seen.go is Config.BlockTrickSeen (#9626, #8362 look-ahead):
// trickRisk's chance of a pump on the attacker, read from what its
// controller has shown, as AttackTrickSeen (attack_trick_seen.go) reads
// the defender's.
//
// trickRisk (block_trade.go, #6797) charged a blocker that lives by one
// point a flat BlockTrickShare (0.25) of itself whenever the attacker's
// controller had a card in hand and a land open, with no colour gate: a
// mono-blue attacker with an Island open was charged the same as a
// Selesnya one with three Forests. The 44 arena decks hold 7 instant
// pumps or protection spells in 4,400 cards (#9545's count).
//
// With the switch on, the charge is gated on mayHoldPump (an open source
// of a pump colour the attacker's deck can hold), and its chance is
// seenTrickChance: 1 − (1 − q)^hand, q = AttackTrickCardShare +
// AttackTrickSeenShare·min(seen, AttackTrickSeenMax), seen being the
// tricks that seat has cast, milled or discarded this game (the memo
// noteTricks keeps).
//
// A prowess attacker keeps the flat share and no colour gate: any
// instant or sorcery grows it, not only a pump.
//
// Fair play (ADR 0247 §3): the hand count, untapped sources, commanders'
// colours, graveyards and the stack. No hand card, no library.

// blockTrickShare is the chance trickRisk gives a pump on atk, whose
// controller holds hand cards and has mana open.
func (p *Policy) blockTrickShare(st *state, atk *protocol.CardView, hand int) float64 {
	if !p.cfg.BlockTrickSeen || hasKeyword(atk, "prowess") {
		return p.cfg.BlockTrickShare
	}
	if !st.mayHoldPump(&SeatEval{ID: atk.Controller, Hand: hand}) {
		return 0
	}
	return p.seenTrickChance(atk.Controller, hand)
}
