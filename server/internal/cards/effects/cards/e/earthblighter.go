package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Earthblighter — Creature — Human Cleric {1}{B}, 1/1 (Legions, S82 gap batch
// d032, #5609):
//
//	"{2}{B}, {T}, Sacrifice a Goblin: Destroy target land."
//
// Mana, the {T} and the sacrifice of one Goblin as the cost (CR 118.3, 701.21a);
// the Earthblighter is not a Goblin itself.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "86b8fdad-0025-4b6f-8527-23686820a5cd",
		Name:         "Earthblighter",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}{B}, {T}, Sacrifice a Goblin: Destroy target land.",
			Cost:    effects.Plus(effects.ManaCost("{2}{B}"), effects.TapCost(), effects.SacrificeN(1, "a Goblin", effects.HasSubtype("Goblin"))),
			Targets: effects.TargetPermanent("target land", effects.Land()),
			Purpose: game.Purpose{Answers: game.AnswerRemove | game.AnswerSacOutlet, DestroysTarget: true},
			Effect:  effects.DestroyFirstLegalTarget,
		}},
	})
}
