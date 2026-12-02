package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Kirtar's Desire — Enchantment — Aura {W} (Odyssey, S82 gap batch d015,
// #5613):
//
//	"Enchant creature
//	 Enchanted creature can't attack.
//	 Threshold — Enchanted creature can't block as long as there are seven or
//	 more cards in your graveyard."
//
// A can't-attack restriction on the host, and a can't-block restriction that
// applies only while the Aura's controller has seven cards in their graveyard,
// read live as blockers are declared (CR 509.1b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4f21a664-96e3-49be-ba9f-4af4b6bd7475",
		Name:         "Kirtar's Desire",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Static: []game.StaticAbility{
			effects.RestrictAttached(game.CantAttack),
			effects.RestrictAttachedWhile(func(_ *game.Card, g *game.Game, source *game.Card) bool {
				return effects.FraThresholdMet(g, source.Controller)
			}, game.CantBlock),
		},
	})
}
