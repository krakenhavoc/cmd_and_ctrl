package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Auriok Glaivemaster — Creature — Human Soldier {W}, 1/1 (Darksteel, S82 OLD, #5605):
//
//	"As long as this creature is equipped, it gets +1/+1 and has first strike."
//
// Kitesail Apprentice's shape: a layer 7c pump and a layer 6 grant, both while an
// Equipment is attached to it.
//
// No simplification.
func init() {
	whileEquipped := func(target *game.Card, g *game.Game, source *game.Card) bool {
		return effects.SelfOnly(target, g, source) && effects.IsEquippedCreature(g, *target)
	}
	pump := effects.B16Anthem(whileEquipped, 1, 1)
	pump.Label = "As long as this creature is equipped, it gets +1/+1."
	strike := effects.KeywordGrant(whileEquipped, "first strike")
	strike.Label = "As long as this creature is equipped, it has first strike."
	effects.Register(effects.Spec{
		OracleID:     "77ec26f9-c7de-4bd8-bafb-8b9825891015",
		Name:         "Auriok Glaivemaster",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{pump, strike},
	})
}
