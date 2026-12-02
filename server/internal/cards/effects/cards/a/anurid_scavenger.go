package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Anurid Scavenger — Creature — Frog Beast {2}{G}, 3/3 (Odyssey block, S82 gap
// d001, #5612):
//
//	"Protection from black
//	 At the beginning of your upkeep, sacrifice this creature unless you put a
//	 card from your graveyard on the bottom of your library."
//
// The upkeep tax paid in cards, from the controller's own graveyard alone
// (OwnGraveyardToLibraryBottomPayment); a graveyard with nothing in it can't pay
// (CR 118.3), so the creature is sacrificed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "8d4d70c4-0490-4239-ac8f-dd1d1a008f08",
		Name:            "Anurid Scavenger",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.ProtectionFromColor("B")},
		Triggered: []game.TriggeredAbility{
			effects.S82OldD001UpkeepSacrificeUnlessBottom("Anurid Scavenger", 1),
		},
	})
}
