package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// eot_draw_answers.go is Config.EndStepDrawKeepsAnswers (#9911): the
// main-phase hold of a lone draw instant (endStepDraw, eot_draws.go) is
// kept when casting the draw now would strand an answer in hand.
//
// endStepDraw holds a draw instant that is the turn's only cast for the
// end step before the bot's turn, with two exceptions: the land drop is
// open with no land in hand, so the draw may find this turn's land; or
// the draw leaves eotDrawSpare mana or more for what it finds. Neither
// asked what else was in hand. In bot285's audit, mono-blue-artifacts
// cast Fact or Fiction on seven open lands in its own main phase (seed
// 28510104, turn 6) and kept three, below the Aetherize in hand; and
// esper-control, at 5 life, cast it down to one land for the land drop
// (28510102, turn 14) with Aetherize, Go for the Throat, Counterspell and
// Mortify in hand.
//
// Held to the end step before the bot's turn, the draw's cards still come
// before its next turn (CR 502.3: nothing untaps until its untap step),
// and every answer stays castable through the opponents' turns. So with
// the switch on, both exceptions give way when the mana left after the
// draw pays for no instant-speed card in hand (another instant, or a card
// with flash) that the open mana pays now. A card that is itself held for
// that end step as a draw is not one: the two are cast there together or
// not. ADR 0126 §5's leftover window casts the draw in the end step if
// the answer was not needed, and HoldUpMana still weighs the answer's
// own hold as before.

// drawStrandsAnswer reports whether casting the draw instant draw now,
// from open mana with left over, leaves another instant-speed card in the
// bot's hand unpaid that open pays.
func (p *Policy) drawStrandsAnswer(st *state, draw *protocol.CardView, open, left []manaUnit) bool {
	if !p.cfg.EndStepDrawKeepsAnswers || st.seat == nil {
		return false
	}
	for i := range st.seat.Hand.Cards {
		c := &st.seat.Hand.Cards[i]
		if c.InstanceID == draw.InstanceID || !instantSpeed(c) || isLand(c) || c.CantCast != "" || c.ManaCost == "" {
			continue
		}
		if heldDrawCard(c) {
			continue
		}
		cost := parseManaCost(c.ManaCost, 0)
		// payMana reorders its units in place, and left shares open's.
		if _, ok := payMana(slices.Clone(open), cost, nil); !ok {
			continue
		}
		if _, ok := payMana(slices.Clone(left), cost, nil); !ok {
			return true
		}
	}
	return false
}

// heldDrawCard reports whether c, a card in hand, is a draw instant that
// endStepDraw would hold itself: an instant that draws and picks no
// target, as isEndStepDraw reads a cast of it with no choices made.
func heldDrawCard(c *protocol.CardView) bool {
	if !isType(c, "instant") || isPermanentSpell(c) {
		return false
	}
	ps := castPurpose(c, castParams{})
	return ps.drawsAny() && len(spellTargets(c, castParams{})) == 0 && ps.lands == 0
}
