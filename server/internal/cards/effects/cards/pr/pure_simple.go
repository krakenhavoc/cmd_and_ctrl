package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Pure // Simple — split card {1}{R}{G} // {1}{G}{W} (Dissension, S82 gap batch
// d074, #5598):
//
//	Pure (Sorcery): "Destroy target multicolored permanent."
//	Simple (Sorcery): "Destroy all Auras and Equipment."
//
// Pure's target is judged as it is chosen and again as it resolves, colours
// read through the layers (Multicolored). Simple destroys every Aura and every
// Equipment on the battlefield together, whoever controls it (CR 700.4); an
// Aura is an enchantment and an Equipment an artifact, so it is declared as a
// partial sweep of both.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e119ba58-85e4-49ec-a2f8-3d094187c99d",
		Name:         "Pure",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets:      effects.TargetPermanent("target multicolored permanent", effects.Multicolored()),
		OnResolve:    effects.DestroyTheTargetPermanent,
	})
	effects.Register(effects.Spec{
		OracleID:     "e119ba58-85e4-49ec-a2f8-3d094187c99d#1",
		Name:         "Simple",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepArtifactsAndEnchantments, How: game.SweepDestroy, Partial: true}},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.DestroyAllMatching{Match: effects.Or(effects.And(effects.Enchantment(), effects.Subtype("Aura")), effects.And(effects.Artifact(), effects.Subtype("Equipment")))}.Apply(ctx)
		},
	})
}
