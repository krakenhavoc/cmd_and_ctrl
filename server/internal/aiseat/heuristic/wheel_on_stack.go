package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// wheel_on_stack.go — #10247 (judged150): a card in hand is not held
// through a spell that takes every hand.
//
// Seed 15051601, round 11, seq 737: the opponent cast Memory ("Each
// player shuffles their hand and graveyard into their library, then
// draws seven cards"), and with it on the stack the bot passed, "hold
// for an opponent's turn: Cast Reality Shift targeting Genesis Hydra
// (+14.52)". Memory resolved, Reality Shift went into the library, and
// the Hydra attacked that turn. Every hold rule (hold_removal.go,
// eot_draws.go, flash_hold.go and the rest once_offered.go lists) waits
// for a later window on the premise that the card is still in hand then.
// A spell whose resolution takes every player's hand away breaks that
// premise just as a resolution_cast prompt does, so castOfferedOnce
// reads it: the cast is weighed now at its best pick, against the bar
// every other cast clears, and the hold price is not used.
//
// The spell says so itself: Purpose.EachPlayerLosesHand, declared on
// Timetwister, Memory, Echo of Eons, Windfall, Wheel of Fortune and the
// other rows whose resolution always shuffles or discards every hand.
// A spell already countered on the stack, or one whose ward trigger
// will counter it (doomWaits), takes nothing. Only a cast from the
// bot's hand is let go: a card in exile or the graveyard keeps its own
// window rules.

// stackTakesHands reports whether a spell on the stack that will resolve
// takes every player's hand away (Purpose.EachPlayerLosesHand).
func (st *state) stackTakesHands() bool {
	if st.view == nil {
		return false
	}
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Kind != "spell" || st.doomWaits(i) {
			continue
		}
		if card := st.stack[it.SourceCardID]; card != nil && spellTakesHands(card, it) {
			return true
		}
	}
	return false
}

// spellTakesHands reports whether the spell card on the stack, cast as
// item it, declares EachPlayerLosesHand: on the card (the face it was
// cast as) or on a mode it chose.
func spellTakesHands(card *protocol.CardView, it *protocol.StackItemView) bool {
	if card.Purpose != nil && card.Purpose.EachPlayerLosesHand {
		return true
	}
	if f := card.ActiveFace; f > 0 && f < len(card.Faces) && card.Faces[f].Purpose != nil && card.Faces[f].Purpose.EachPlayerLosesHand {
		return true
	}
	if card.Modes != nil {
		for _, m := range it.Modes {
			if m >= 0 && m < len(card.Modes.Options) {
				if p := card.Modes.Options[m].Purpose; p != nil && p.EachPlayerLosesHand {
					return true
				}
			}
		}
	}
	return false
}

// handGoneBeforeHold reports whether m casts a card from the bot's hand
// while a spell on the stack will take that hand (castOfferedOnce).
func (st *state) handGoneBeforeHold(m legal.Move, cp castParams) bool {
	if m.Kind != legal.KindCast || cp.FromZone != "" && cp.FromZone != "hand" {
		return false
	}
	return st.stackTakesHands()
}
