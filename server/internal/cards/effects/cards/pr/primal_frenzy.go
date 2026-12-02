package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Primal Frenzy — Enchantment — Aura {G} (Odyssey, S82 gap batch d019, #5613):
//
//	"Enchant creature
//	 Enchanted creature has trample."
//
// A layer 6 keyword grant to the enchanted creature (GrantToAttached).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "705b4da3-d463-4808-b79c-dc0c1830945a",
		Name:         "Primal Frenzy",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static:       []game.StaticAbility{effects.GrantToAttached("trample")},
	})
}
