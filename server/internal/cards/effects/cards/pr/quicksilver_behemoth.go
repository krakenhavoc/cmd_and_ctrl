package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Quicksilver Behemoth — Creature — Beast {6}{U}, 4/5 (Darksteel, S82 OLD gap
// batch d067, #5605):
//
//	"Affinity for artifacts
//	 When this creature attacks or blocks, return it to its owner's hand at end
//	 of combat. (Return it only if it's on the battlefield.)"
//
// Myr Enforcer's affinity as a self cost modifier (CR 702.41a), and Phantom
// Whelp's one trigger on either event that schedules the return for this combat's
// end of combat step (CR 511.2, 603.7), naming this object so a Behemoth that
// left and came back is left alone (CR 400.7).
//
// No simplification.
func init() {
	const label = "Quicksilver Behemoth — return it to its owner's hand at end of combat"
	effects.Register(effects.Spec{
		OracleID:     "799f31fc-3b6f-419a-8e70-b41c8e97f000",
		Name:         "Quicksilver Behemoth",
		Completeness: effects.CompletenessFull,
		SelfCostModifiers: []game.CostModifier{
			effects.AffinityFor("Affinity for artifacts", effects.Artifact()),
		},
		Triggered: []game.TriggeredAbility{
			effects.OnAny([]game.EventKind{game.EventAttack, game.EventBlock}, effects.ThisAttacksOrBlocks, label,
				effects.OldD067ReturnToHandAtEndOfCombat(label)),
		},
	})
}
