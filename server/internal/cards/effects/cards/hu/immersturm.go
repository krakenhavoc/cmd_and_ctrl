package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Immersturm — Plane — Valla (Planechase, S82 seam S8-08, #6479):
//
//	"Whenever a creature enters, that creature's controller may have it deal
//	 damage equal to its power to any target of their choice.
//	 Whenever chaos ensues, exile target creature, then return it to the
//	 battlefield under its owner's control."
//
// A plane (ADR 0216 slice 4). The first ability is Pandemonium's
// (effects.ThatCreaturesControllerMayHaveItDealDamage): the planar controller
// controls it, the entering creature's controller chooses the target (CR
// 603.3d) and whether to deal the damage. The chaos ability (CR 311.7)
// blinks the target back under its owner's control as a new object (CR
// 400.7), which enters and so triggers the first ability again.
//
// No simplification.
const immersturmName = "Immersturm"

func init() {
	effects.Register(effects.Spec{
		OracleID:     "ece3b5ed-3c07-4586-bf99-72bc1aa6ccef",
		Name:         immersturmName,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.ThatCreaturesControllerMayHaveItDealDamage(immersturmName),
			effects.Targeting(
				effects.FlickersItsTarget(effects.WheneverChaosEnsues(immersturmName+" — exile target creature, then return it to the battlefield under its owner's control",
					effects.FlickerFirstLegalTargetUnderOwner)),
				effects.TargetCreature("target creature")),
		},
	})
}
