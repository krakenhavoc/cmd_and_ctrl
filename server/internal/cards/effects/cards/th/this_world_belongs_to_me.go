package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// This World Belongs to Me — Scheme (Archenemy: Nicol Bolas, GAP7 batch f224,
// seam S7-19, #6479):
//
//	"When you set this scheme in motion, draw two cards. You may play an
//	 additional land this turn."
//
// The draw, then Azusa's Many Journeys' extra land drop for the turn.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "15d9d687-f353-4f30-981c-677485a57367",
		Name:         "This World Belongs to Me",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion("This World Belongs to Me — draw two cards; you may play an additional land this turn",
				func(g *game.Game, item *game.StackItem) error {
					if err := (effects.DrawCards{Player: item.Controller, N: 2}).Apply(effects.NewContext(g, item)); err != nil {
						return err
					}
					g.GrantAdditionalLandPlayForEffect(item.Controller, 1)
					return nil
				}),
		},
	})
}
