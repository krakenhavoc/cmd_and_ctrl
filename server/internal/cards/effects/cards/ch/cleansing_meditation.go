package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Cleansing Meditation — Sorcery {1}{W}{W} (Torment, S82 gap d002, #5612):
//
//	"Destroy all enchantments.
//	 Threshold — If there are seven or more cards in your graveyard, instead
//	 destroy all enchantments, then return all cards in your graveyard destroyed
//	 this way to the battlefield."
//
// Back to Nature's sweep, with Fumigate's "destroyed this way" tail when
// threshold holds as the spell resolves. The tail returns the destroyed
// permanents that are cards in the caster's graveyard, together (Replenish's
// entry), so an Aura chooses what it enchants as it enters (CR 303.4g).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "658bccf8-fe73-4d6a-b37b-7a58034e5e5d",
		Name:         "Cleansing Meditation",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepEnchantments, How: game.SweepDestroy}},
		OnResolve:    effects.S82OldD002CleansingMeditation,
	})
}
