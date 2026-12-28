package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// late_small_body.go is #9162's Config.LateSmallBodies: what a small
// creature with nothing but its body is worth as the bot's next draw once
// the bot has the mana it wants.
//
// drawValue (scry_value.go) priced such a creature by its board price,
// however late it was: 1.45 for a 1/1, over the 1.00 of an unknown card
// (ScryKeep). In bot249's seed 24920003, turn 13, a surveil on thirteen
// sources kept Elvish Mystic on top. draw_fit.go (#7331) already sends a
// plain rock there down to a late land's price, but it skips creatures, and
// the Mystic is 1.45 without its mana too.
//
// Now a surveil prices a creature that is nothing but a small body as a
// late land, under the rock's condition: the sources reach LandsWanted and
// no card in hand is within drawReach. While the bot wants mana, a mana
// creature keeps its price.
//
// Only a surveil reads it. Its options say what their rows do (#7331), so
// Solemn Simulacrum is told from Elvish Mystic. A scry's, a clash's and an
// explored card's do not, and there every 2/2 looks like a plain one.

// smallBodyPower is the most power a body may have to be one the bot would
// not draw late.
const smallBodyPower = 2

// smallPlainBody reports whether c is a small creature that does nothing
// but attack, block and make mana, as far as the view says. A keyword
// (cycling is one), a row, a declared purpose, another face, a cost beside
// its mana cost, an {X}, or a card the engine doesn't implement rules it
// out. So does no toughness: the card sets its body as it enters (Primal
// Clay).
func smallPlainBody(c *protocol.CardView) bool {
	return c != nil && isCreature(c) && c.Toughness > 0 && c.Power <= smallBodyPower && c.Toughness <= smallBodyPower &&
		!c.Unimplemented && c.Purpose == nil && len(c.Faces) == 0 &&
		len(c.Abilities) == 0 && len(c.AbilityRows) == 0 &&
		len(c.ActivatedAbilities) == 0 && len(c.ZoneAbilities) == 0 &&
		len(c.AlternativeCosts) == 0 && len(c.OptionalCosts) == 0 && !strings.Contains(c.ManaCost, "{X}")
}

// lateSmallBodies is what binning the small plain bodies among a surveil's
// cards gains over surveilValue, which prices each as a draw at its board
// price.
func (p *Policy) lateSmallBodies(st *state, binned []*protocol.CardView) float64 {
	if !p.cfg.LateSmallBodies || !p.cfg.DrawFitsMana || !p.cfg.ScryBySources {
		return 0
	}
	sources := st.manaSources()
	if sources < st.landsWanted(p.cfg) || st.handWithinReach(sources) {
		return 0
	}
	late := st.w.ManaSource * 0.3
	var v float64
	for _, c := range binned {
		if smallPlainBody(c) {
			v += max(st.drawValue(p.cfg, withoutRows(c))-late, 0)
		}
	}
	return v
}
