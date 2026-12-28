package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Echo Tracer — Creature — Human Wizard {2}{U}, 2/2 (Duel Decks: Ajani vs.
// Nicol Bolas, S82 gap batch c014, #5555):
//
//	"Morph {2}{U}
//	 When this creature is turned face up, return target creature to its
//	 owner's hand."
//
// Morph is the keyword's declaration (CR 702.37). The target is chosen as the
// trigger goes on the stack (any creature, the Tracer included); a target that
// left is skipped (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "34efa2fe-95ef-4a06-9a84-97f03ec68908",
		Name:             "Echo Tracer",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{2}{U}")},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.Targeting(
				effects.WhenThisIsTurnedFaceUp("Echo Tracer — return target creature to its owner's hand", effects.BounceTheTargetToHand),
				effects.TargetCreature("target creature")), game.Purpose{RemovesByBounce: true}),
		},
	})
}
