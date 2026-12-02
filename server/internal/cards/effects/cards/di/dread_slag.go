package cardsdi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dread Slag — Creature — Horror {3}{B}{R}, 9/9 (Dissension, S82 OLD gap d070,
// #5598):
//
//	"Trample
//	 This creature gets -4/-4 for each card in your hand."
//
// Geralf's Masterpiece's static (a layer 7c count of its controller's hand,
// re-read on every hand-size change: DependsOnHandSize).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "4fd87eb8-624b-48f4-b6f0-ee2e09f91387",
		Name:            "Dread Slag",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
		Static: []game.StaticAbility{{
			Label:             "This creature gets -4/-4 for each card in your hand.",
			Layer:             game.Layer7PT,
			SubLayer:          game.SubLayer7C_Modify,
			DependsOnHandSize: true,
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.InstanceID == source.InstanceID && source.Controller != uuid.Nil
			},
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
				n := effects.CardsInHand(g, source.Controller)
				c.Power -= 4 * n
				c.Toughness -= 4 * n
			},
		}},
	})
}
