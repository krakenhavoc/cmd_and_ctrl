package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ravenform — Sorcery {2}{U} (Lost Caverns of Ixalan Commander):
//
//	"Exile target artifact or creature. Its controller creates a 1/1 blue
//	 Bird creature token with flying.
//	 Foretell {U} (...)"
//
// The controller is read before the exile, as Beast Within does, so the
// Bird goes to whoever controlled the permanent when the spell resolved.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "d3d61a6a-7870-44df-92e5-513dac2c2c3e",
		Name:           "Ravenform",
		Completeness:   effects.CompletenessFull,
		SpecialActions: []game.SpecialAction{effects.Foretell("{U}")},
		Targets:        effects.TargetPermanent("target artifact or creature", effects.Or(effects.Artifact(), effects.Creature())),
		Purpose:        game.Purpose{Answers: game.AnswerRemove, RemovesByExile: true, Targets: game.ForTargets(effects.RemovalReturning(0, game.TargetReturn{CreatureTokens: 1, TokenPower: 1, TokenToughness: 1}))},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetCard {
				return nil
			}
			target := item.Targets[0].ID
			controller, ok := effects.ControllerOfTarget(ctx, target)
			if !ok {
				return nil
			}
			if err := (effects.ExileTarget{Target: target}).Apply(ctx); err != nil {
				return err
			}
			return effects.CreateToken{Controller: controller, Template: effects.TokenCard("1/1 blue Bird with flying"), N: 1}.Apply(ctx)
		},
	})
}
