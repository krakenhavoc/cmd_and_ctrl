package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// clamp_loss.go is what the creature a clamp kills costs the bot (#7243).
//
// Config.ClampDropsTemporary: a keyword the creature has only until end of
// turn is not lost with it. Localized Destruction left a 1/1 Human token
// indestructible, and the 2.20 that added priced Skullclamp's equip onto it
// at −1.25 (data26, 3-seat 56603 A). The view names those keywords
// (CardView.temporary_keywords). Off, as the arena's
// `heuristic-clamptempkept`, they are charged.

// withoutTemporaryKeywords is c as it will be next turn: without the
// keywords an effect gave it until end of turn.
func withoutTemporaryKeywords(c *protocol.CardView) *protocol.CardView {
	if c == nil || len(c.TemporaryKeywords) == 0 {
		return c
	}
	bare := *c
	bare.Abilities = nil
	for _, a := range c.Abilities {
		if !foldedIn(c.TemporaryKeywords, a) {
			bare.Abilities = append(bare.Abilities, a)
		}
	}
	return &bare
}

func foldedIn(list []string, s string) bool {
	for _, k := range list {
		if strings.EqualFold(k, s) {
			return true
		}
	}
	return false
}

// clampLoss is what the bot gives up when a clamp kills c.
func (p *Policy) clampLoss(st *state, c *protocol.CardView) float64 {
	if p.cfg.ClampKeepsEquipment {
		c = st.withoutEquipmentGrants(c)
	}
	if p.cfg.ClampDropsTemporary {
		c = withoutTemporaryKeywords(c)
	}
	return st.sacrificeLoss(p.cfg, c)
}
