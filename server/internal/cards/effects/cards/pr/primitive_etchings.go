package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Primitive Etchings — Enchantment {2}{G}{G} (Scourge, S82 gap batch d029,
// #5608):
//
//	"Reveal the first card you draw each turn. Whenever you reveal a
//	 creature card this way, draw a card."
//
// Rowen's first-draw reveal with a creature card in place of a basic land
// card: the first card its controller draws each turn is revealed (CR 701.20a)
// as it is drawn, and a creature card among them draws one more card, which is
// the turn's second and so never revealed itself.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "dddda9a2-dc59-446d-bfc4-3240d12a3654",
		Name:         "Primitive Etchings",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.RevealFirstDrawThenDrawIf("Primitive Etchings", func(c game.Card) bool { return c.IsCreature() }),
		},
	})
}
