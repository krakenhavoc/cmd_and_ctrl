package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Smelt // Herd // Saw — a split card with THREE halves (Mystery Booster 2 playtest, S82 gap7
// batch f042, #6479):
//
//	Smelt {R} Instant: "Destroy target artifact."
//	Herd {5}{G} Sorcery: "Create three 2/2 green Elk creature tokens."
//	Saw {1}{B} Sorcery: "Destroy target creature. Its controller creates two 1/2 red Half
//	 creature tokens."
//
// Each half registers under its face's catalog key ("<oracle>", "#1", "#2"), as There // They're //
// Their's do. Saw reads the creature's controller before the destroy (Beast Within's order), so
// the tokens go to whoever controlled it as it died; a creature that left in response fizzles the
// whole spell (CR 608.2b).
//
// No simplification.
func init() {
	const oracle = "5db492f2-21c0-4eee-843a-509fa0d3a327"
	effects.Register(effects.Spec{
		OracleID:     oracle,
		Name:         "Smelt",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPermanent("target artifact", effects.Artifact()),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.DestroyChosenPermanent(ctx.Game, item)
		},
	})
	effects.Register(effects.Spec{
		OracleID:     oracle + "#1",
		Name:         "Herd",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 3, CreatureTokens: 3},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.CreateToken{Template: effects.TokenCard("2/2 green Elk"), N: 3}.Apply(ctx)
		},
	})
	effects.Register(effects.Spec{
		OracleID:     oracle + "#2",
		Name:         "Saw",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		Purpose: game.Purpose{
			Targets: game.ForTargets(effects.RemovalReturning(0, game.TargetReturn{CreatureTokens: 2, TokenPower: 1, TokenToughness: 2})),
			Answers: game.AnswerRemove,
		},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetCard {
				return nil
			}
			target := item.Targets[0].ID
			controller, ok := effects.ControllerOfTarget(ctx, target)
			if !ok {
				return nil
			}
			if err := (effects.DestroyTarget{Target: target}).Apply(ctx); err != nil {
				return err
			}
			return effects.CreateToken{Controller: controller, Template: effects.TokenCard("1/2 red Half"), N: 2}.Apply(ctx)
		},
	})
}
