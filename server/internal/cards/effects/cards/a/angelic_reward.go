package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Angelic Reward — Enchantment — Aura {3}{W}{W} (Arena Beta, S82 gap7 f083, #6479):
//
//	"Enchant creature
//	 Enchanted creature gets +3/+3 and has flying."
//
// Arcane Flight's shape at +3/+3: a pump and a flying grant on the enchanted
// creature, both gone when the Aura leaves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "699380f9-a032-4838-baf1-1575f37eb642",
		Name:         "Angelic Reward",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static:       []game.StaticAbility{effects.PumpAttached(3, 3), effects.GrantToAttached("flying")},
	})
}
