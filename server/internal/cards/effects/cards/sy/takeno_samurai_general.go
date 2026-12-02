package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Takeno, Samurai General — Legendary Creature — Human Samurai {5}{W}, 3/3
// (Champions of Kamigawa, #5603):
//
//	"Bushido 2
//	 Each other Samurai creature you control gets +1/+1 for each point of
//	 bushido it has."
//
// Each recipient is counted by its own bushido points, printed or granted,
// read as the layer pass reaches layer 7c (OldD119BushidoPoints).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f995e0cc-b2bd-41c3-8c08-c8873312cebe",
		Name:         "Takeno, Samurai General",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{effects.Bushido(2, "Takeno, Samurai General")},
		Static: []game.StaticAbility{{
			Label:     "Each other Samurai creature you control gets +1/+1 for each point of bushido it has.",
			Layer:     game.Layer7PT,
			SubLayer:  game.SubLayer7C_Modify,
			AppliesTo: effects.TribeFilter{Tribes: []string{"Samurai"}, Others: true, YoursOnly: true}.Matches,
			Apply: func(c *game.Characteristic, target *game.Card, _ *game.Game, _ *game.Card) {
				n := effects.OldD119BushidoPoints(*target)
				c.Power += n
				c.Toughness += n
			},
		}},
	})
}
