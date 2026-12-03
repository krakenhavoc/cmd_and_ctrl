package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Disemvowel — Sorcery {3}{B}{B} (Unfinity, S82 f159, #6479):
//
//	"Destroy target creature. That creature's controller loses 1 life for
//	 each unique vowel in the creature's name. (The vowels are A, E, I, O, U,
//	 and Y.)"
//
// The name and the controller are read before the destruction (CR 608.2h),
// so a creature that dies still costs its controller the life; the life is
// lost even when the creature is indestructible, as the two halves are
// separate instructions.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4149f964-38ab-44c3-b847-a2abfa5b9248",
		Name:         "Disemvowel",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			targets := ctx.LegalTargets()
			if len(targets) == 0 || targets[0].Kind != game.TargetCard {
				return nil
			}
			id := targets[0].ID
			victim, ok := ctx.Game.LookupCardForEffect(id)
			if !ok {
				return nil
			}
			loss := effects.UniqueVowelsInName(victim.Effective().Name)
			controller := victim.Controller
			if err := (effects.DestroyTarget{Target: id}).Apply(ctx); err != nil {
				return err
			}
			if loss <= 0 {
				return nil
			}
			return ctx.Game.ChangePlayerLifeForEffect(ctx.Source(), controller, -loss)
		},
	})
}
