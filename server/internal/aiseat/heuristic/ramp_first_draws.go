package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ramp_first_draws.go is Config.RampFirstBeforeDraws (#9040, bot249): it
// widens ramp_first.go's rule for the bot's turns 2 and 3 to a card-draw
// instant or sorcery that makes no body. That extends the owner's
// decision of 2026-12-21, which named small creatures and small removal.
//
// Seed 24400004, simic-ramp, turn 3: four mana, Harmonize (+2.40),
// Harrow (+0.80) and Simic Signet (+0.81) in hand, Tatyova (5) in the
// command zone. The bot cast Harmonize. Harrow then the Signet spend the
// same four mana (Harrow's lands enter untapped) and leave six sources
// for turn 4, so Tatyova and a 2-drop, not Tatyova alone; the three
// cards still come a turn later. Both are sorceries, so the order costs
// nothing else.
//
// A draw spell yields when it is an instant or a sorcery, not a
// commander, whose declared purpose draws cards and makes no land, token
// or tutor, and that targets nothing but players. ramp_first.go still
// needs a ramp cast priced above the bar with its premium open, so the
// draw keeps its place once the deficit is closed.

// rampFirstYieldsDraw reports whether c, cast with cp, is a draw spell
// that ramp goes ahead of.
func (p *Policy) rampFirstYieldsDraw(c *protocol.CardView, cp castParams) bool {
	if !p.cfg.RampFirstBeforeDraws || isCreature(c) || isPermanentSpell(c) {
		return false
	}
	if !isType(c, "sorcery") && !isType(c, "instant") {
		return false
	}
	ps := castPurpose(c, cp)
	if ps.draws <= 0 && !ps.drawsX && ps.drawsCounted == "" {
		return false
	}
	if ps.lands > 0 || ps.tokens > 0 || ps.tutors > 0 {
		return false
	}
	for _, t := range cp.Targets {
		if t.Kind != "player" {
			return false
		}
	}
	return true
}
