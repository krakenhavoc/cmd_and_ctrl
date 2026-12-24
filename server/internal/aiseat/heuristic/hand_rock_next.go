package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// hand_rock_next.go is #7276's Config.HandRockNextTurn: the second half
// of SpareRockHandNeed (spare_rock_hand.go), a mana rock is not spare
// while the hand holds another one to cast.
//
// SpareRockHandNeed read only a rock castable in the window. Most of
// these windows come after the turn's mana is spent, when nothing in
// hand is castable: Commander's Sphere's free sacrifice drew a card with
// Mind Stone and two Tron lands in hand (judged-56f67695-1077-s3) and
// with Crowded Crypt, a four-drop and a three-drop in hand
// (judged-0625629c-1357-s3). With the switch on, a rock in hand the bot's
// other sources could cast on its next turn holds the draw as a castable
// one does (and only when it makes as much mana, HandRockMatchesMana).
//
// And the rock the draw waits for has to be cast, or the draw waits for
// nothing: judged-48e4bed4-1210-s3 kept Mind Stone for a castable Thought
// Vessel and then passed with both. idleRock would cast the Vessel, but
// its first-main veto (rockLeavesInstants) kept the mana for the dearest
// instant-speed row on offer, Folio of Fancies' "each player draws X
// cards", which combat never wants and the bot prices below passing.
// With the switch on such a row keeps no mana from the rock.
//
// A hand with no rock in it is read as before, so late in the game, with
// a hand the other sources cover, the rock is still cashed in.

// handRockNextTurn reports whether c, a rock in the bot's hand, is one
// its `others` mana could cast on its next turn.
func (p *Policy) handRockNextTurn(c *protocol.CardView, others int) bool {
	return p.cfg.HandRockNextTurn && c.ManaCost != "" && isPermanentSpell(c) && manaValue(c.ManaCost, 0) <= others
}

// feedsTheTable reports whether m activates a row that gives every player
// cards and that the bot prices no better than passing (value v). A row
// whose source is off the battlefield (cycled from hand, used from the
// graveyard) is not one: st.bf has no card for it (data58's crash).
func (p *Policy) feedsTheTable(st *state, m legal.Move, v float64) bool {
	if !p.cfg.HandRockNextTurn || m.Kind != legal.KindActivate || v > 0 {
		return false
	}
	ap := decode[activateParams](m.Params)
	src := st.bf[ap.SourceCardID]
	if src == nil {
		return false
	}
	row := activatedRow(src, ap.AbilityIndex)
	return row != nil && row.Purpose != nil && row.Purpose.EachPlayerDrawsX
}
