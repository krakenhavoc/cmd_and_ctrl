package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Nantuko Blightcutter — Creature — Insect Druid {2}{G}, 2/2 (Torment,
// #5612):
//
//	"Protection from black
//	 Threshold — This creature gets +1/+1 for each black permanent your
//	 opponents control as long as there are seven or more cards in your
//	 graveyard."
//
// A layer 7c self-modifier (CR 613.4c) read live on every recompute: it
// applies only while the controller's graveyard holds seven cards, and its
// size is the count of black permanents the controller's opponents
// control right now.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "c40bd057-d1be-45e2-9ebf-4ab176195f17",
		Name:            "Nantuko Blightcutter",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.ProtectionFromColor("B")},
		Static: []game.StaticAbility{{
			Label:    "Threshold — gets +1/+1 for each black permanent your opponents control while there are seven or more cards in your graveyard.",
			Layer:    game.Layer7PT,
			SubLayer: game.SubLayer7C_Modify,
			AppliesTo: func(target *game.Card, g *game.Game, source *game.Card) bool {
				return target.InstanceID == source.InstanceID && effects.FraThresholdMet(g, source.Controller)
			},
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
				n := 0
				for _, p := range g.BattlefieldCardsForEffect() {
					if !g.SeesForEffect(source.Controller, &p) {
						continue
					}
					if g.IsOpponent(source.Controller, p.Controller) && p.HasColor(source.TextColor("B")) {
						n++
					}
				}
				c.Power += n
				c.Toughness += n
			},
		}},
	})
}
