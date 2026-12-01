package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Branching Bolt — Instant {1}{R}{G} (Archenemy, S82 OLD gap batch c020, #5580):
//
//	"Choose one or both —
//	 • Branching Bolt deals 3 damage to target creature with flying.
//	 • Branching Bolt deals 3 damage to target creature without flying."
//
// Run Ashore's "one or both" with a target clause on each bullet, each chosen as
// the spell is cast and re-checked as it resolves (CR 608.2b), the bullets
// resolving in printed order (CR 608.2c). Choosing both takes two targets, which
// can't be the same creature, since no creature both has and lacks flying.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "13f63b98-40b0-499b-bb5d-640b95a6ea1c",
		Name:         "Branching Bolt",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Modes: effects.ChooseN("Choose one or both", 1, 2,
			effects.ModeDoing("Branching Bolt deals 3 damage to target creature with flying.",
				effects.TargetCreature("target creature with flying", effects.HasKeyword("flying")),
				effects.DealFixedDamageToModesTarget(3)),
			effects.ModeDoing("Branching Bolt deals 3 damage to target creature without flying.",
				effects.TargetCreature("target creature without flying", effects.WithoutKeyword("flying")),
				effects.DealFixedDamageToModesTarget(3)),
		),
	})
}
