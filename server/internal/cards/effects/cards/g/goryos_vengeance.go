package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Goryo's Vengeance — Instant — Arcane {1}{B}:
//
//	"Return target legendary creature card from your graveyard to the
//	battlefield. That creature gains haste. Exile it at the beginning of
//	the next end step.
//	Splice onto Arcane {2}{B}"
//
// Whip of Erebos's return without its leave-the-battlefield redirect:
// the creature returns, gains haste, and the next end step's delayed
// trigger exiles it if it is still the object that returned.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3ea3c681-f0ad-45a2-bc25-2813efd8d560",
		Name:         "Goryo's Vengeance",
		Purpose:      game.Purpose{Answers: game.AnswerCombatGrant | game.AnswerMakesBlocker, Targets: game.ForTargets(effects.ReanimatesForTurn(0))},
		Completeness: effects.CompletenessFull,
		Splice:       effects.SpliceOntoArcane("{2}{B}"),
		Targets:      effects.TargetCardInGraveyard("target legendary creature card from your graveyard", effects.Creature(), effects.Legendary(), effects.YouOwn()),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			t, ok := effects.FirstLegalTarget(ctx)
			if !ok || t.Kind != game.TargetCard {
				return nil
			}
			return effects.ReturnForTheTurn{Target: t.ID, Name: "Goryo's Vengeance"}.Apply(ctx)
		},
	})
}
