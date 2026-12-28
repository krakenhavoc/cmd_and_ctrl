package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Gate to Phyrexia — Enchantment {B}{B} (Antiquities, S82 OLD b888, #5640):
//
//	"Sacrifice a creature: Destroy target artifact. Activate only during your upkeep and only once each
//	 turn."
//
// The sacrifice is a cost chosen as the ability is announced; the window and the once-a-turn limit are both
// checked at announcement (CR 602.1b).
//
// No simplification.
func init() {
	const label = "Sacrifice a creature: Destroy target artifact. Activate only during your upkeep and only once each turn."
	effects.Register(effects.Spec{
		OracleID:     "bbb005de-bbba-458e-87c1-912a004e80da",
		Name:         "Gate to Phyrexia",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:     label,
			Purpose:   game.Purpose{Answers: game.AnswerRemove | game.AnswerSacOutlet, DestroysTarget: true},
			Cost:      effects.SacrificeACreature(),
			Targets:   effects.TargetPermanent("target artifact", effects.Artifact()),
			Condition: effects.OldB888DuringYourUpkeepAndOncePerTurn(label),
			Effect:    effects.DestroyChosenPermanent,
		}},
	})
}
