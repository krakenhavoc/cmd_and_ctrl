package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// HONK! — Instant {G} (Unknown Event, S82 gap7 batch f058, #6479):
//
//	"Choose one —
//	 • The Goose is Loose — Destroy target artifact or enchantment. Its controller
//	   creates a Food token.
//	 • The Goose Laid an Egg — Put a +1/+1 counter on target creature. You create a
//	   Food token."
//
// Impossible Choice's destroy-then-the-controller-creates, read before the
// destroy (CR 608.2h), and a counter with a Food for the caster.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f1eb4732-2d96-4398-bc0e-0560b4e3ea3a",
		Name:         "HONK!",
		Purpose:      game.Purpose{Answers: game.AnswerPump | game.AnswerRemove},
		Completeness: effects.CompletenessFull,
		Modes: effects.ChooseOne(
			effects.ModeDoing("The Goose is Loose — Destroy target artifact or enchantment. Its controller creates a Food token.",
				effects.TargetPermanent("target artifact or enchantment", effects.Or(effects.Artifact(), effects.Enchantment())),
				honkGooseIsLoose),
			effects.ModeDoing("The Goose Laid an Egg — Put a +1/+1 counter on target creature. You create a Food token.",
				effects.Beneficial(effects.TargetCreature("target creature")),
				honkGooseLaidAnEgg),
		),
	})
}

// honkGooseIsLoose destroys the target and gives its controller, read before it
// goes (CR 608.2h), a Food token.
func honkGooseIsLoose(_ *game.StackItem, ctx *effects.Context, occ int) error {
	t, ok := effects.ModeTarget(ctx, occ)
	if !ok || t.Kind != game.TargetCard {
		return nil
	}
	controller, ok := effects.ControllerOfTarget(ctx, t.ID)
	if !ok {
		return nil
	}
	if err := (effects.DestroyTarget{Target: t.ID}).Apply(ctx); err != nil {
		return err
	}
	return effects.CreateToken{Controller: controller, Template: effects.FoodToken(), N: 1}.Apply(ctx)
}

// honkGooseLaidAnEgg puts a +1/+1 counter on the target, if it is still legal
// (CR 608.2b), and gives the caster a Food token either way.
func honkGooseLaidAnEgg(_ *game.StackItem, ctx *effects.Context, occ int) error {
	if target, ok := effects.ModeTarget(ctx, occ); ok && target.Kind == game.TargetCard {
		if err := (effects.AddCounter{Target: target.ID, Kind: game.CounterPlusOne, N: 1}).Apply(ctx); err != nil {
			return err
		}
	}
	return effects.CreateToken{Controller: ctx.Controller(), Template: effects.FoodToken(), N: 1}.Apply(ctx)
}
