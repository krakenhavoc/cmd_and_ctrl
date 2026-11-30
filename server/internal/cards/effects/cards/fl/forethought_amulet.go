package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Forethought Amulet — Artifact {5} (Legends, S82 OLD batch 867, #5639):
//
//	"At the beginning of your upkeep, sacrifice this artifact unless you pay
//	 {3}.
//	 If an instant or sorcery source would deal 3 or more damage to you, it
//	 deals 2 damage to you instead."
//
// The upkeep payment is the shared "sacrifice unless you pay". The damage
// clause is a replacement (CR 614.1a), not prevention: it reads the source as
// it was when it dealt the damage and applies only to damage dealt to the
// Amulet's controller.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0edf0988-9ed8-4fe6-aa47-4921870f05a8",
		Name:         "Forethought Amulet",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{effects.UpkeepSacrificeUnlessYouPay("Forethought Amulet", "{3}")},
		Replacements: []game.ReplacementEffect{effects.OldB867ForethoughtAmuletReplacement()},
	})
}
