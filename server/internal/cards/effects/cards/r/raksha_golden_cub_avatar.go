package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Raksha Golden Cub Avatar — Vanguard (MTGO Vanguard, hand +1, life +9):
//
//	"Creatures you control get +0/+1.
//	 Equipped creatures you control get +1/+0 and have first strike."
//
// Three layered statics of a vanguard, working from its owner's command zone
// (CR 902.7, ADR 0232), over the creatures its owner controls: +0/+1 for
// every one, and +1/+0 with first strike for each that has an Equipment
// attached, read live (CR 301.5), so they follow an attach or an unattach.
// No simplification.
func init() {
	equipped := func(target *game.Card, g *game.Game, source *game.Card) bool {
		return target.IsCreature() && target.Controller == source.Controller && effects.IsEquippedCreature(g, *target)
	}
	toughness := effects.B16Anthem(effects.CreaturesYouControl, 0, 1)
	toughness.Label = "Creatures you control get +0/+1."
	power := effects.B16Anthem(equipped, 1, 0)
	power.Label = "Equipped creatures you control get +1/+0."
	first := effects.KeywordGrant(equipped, "first strike")
	first.Label = "Equipped creatures you control have first strike."
	effects.Register(effects.Spec{
		OracleID:     "245aed94-d7d3-4de6-967e-0deab7afc3a4",
		Name:         "Raksha Golden Cub Avatar",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{toughness, power, first},
	})
}
