package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Crypt Creeper — Creature — Zombie {1}{B}, 2/1 (Avacyn Restored, S82 OLD gap
// batch c018, #5570):
//
//	"Sacrifice this creature: Exile target card from a graveyard."
//
// Heap Doll's ability: the target is chosen as the ability is put on the stack
// (CR 602.2b), the sacrifice is a cost, and if the card is gone by resolution
// nothing happens.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "00b3971b-5bf7-4a3f-9607-6265f9af9098",
		Name:         "Crypt Creeper",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "Sacrifice this creature: Exile target card from a graveyard.",
			Purpose: effects.WithAnswers(effects.ForTargets(effects.ExilesFromGraveyard(0, "")), game.AnswerGraveyard),
			Cost:    effects.SacrificeThis(),
			Targets: effects.TargetCardInGraveyard("target card from a graveyard"),
			Effect:  effects.ExileFirstLegalCardTarget,
		}},
	})
}
