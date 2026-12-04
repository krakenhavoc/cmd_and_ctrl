package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lackey Recycler — Artifact — Contraption (Unstable, S82 GAP7 f148,
// #6479):
//
//	"Whenever you crank this Contraption, put target creature card from
//	 your graveyard on top of your library."
//
// The put goes through the shared exit primitive (PutChosenTargetOnTopOfLibrary),
// so a commander card gets the CR 903.9 offer; a target that left in
// response is skipped (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5ba61e0b-67c9-4514-8cca-6194f1a49cb3",
		Name:         "Lackey Recycler",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverYouCrankThis("Lackey Recycler", effects.PutChosenTargetOnTopOfLibrary),
				effects.TargetCardInGraveyard("target creature card from your graveyard", effects.Creature(), effects.YouOwn())),
		},
	})
}
