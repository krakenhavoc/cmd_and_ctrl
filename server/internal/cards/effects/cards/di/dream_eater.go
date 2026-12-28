package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Dream Eater — Creature — Nightmare Sphinx {4}{U}{U}, 4/3:
//
//	"Flash
//	 Flying
//	 When this creature enters, surveil 4. When you do, you may return
//	 target nonland permanent an opponent controls to its owner's hand."
//
// The surveil is a keyed prompt, and the rest of the sentence is its tail
// (CR 603.12): once the cards are placed, a reflexive "when you do" trigger
// goes on the stack, targeting a nonland permanent an opponent controls, and
// the "may" is asked as it resolves. A surveil with an empty library looks at
// nothing and does not happen, so no reflexive trigger follows it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "4ec84bb3-796a-4074-ac9a-1bd277158896",
		Name:            "Dream Eater",
		Purpose:         game.Purpose{Answers: game.AnswerRemove | game.AnswerMakesBlocker},
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash", "flying"},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.WhenThisEnters("Dream Eater — surveil 4; when you do, you may return target nonland permanent an opponent controls to its owner's hand",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return effects.Surveil{Player: ctx.Controller(), N: 4, ThenTail: ctx.ItemTail(dreamEaterThen)}.Apply(ctx)
				}), game.Purpose{RemovesByBounce: true}),
		},
	})
}

// dreamEaterThen is "When you do, you may return target nonland permanent an
// opponent controls to its owner's hand", once the surveil is done. An
// on-disk key: never renamed, never reused.
var dreamEaterThen = effects.CardTail("then/dream-eater-reflexive-bounce", func(ctx *effects.Context, _ game.TailOutcome) error {
	r := effects.WhenYouDo("Dream Eater — you may return target nonland permanent an opponent controls to its owner's hand", dreamEaterBounceBody)
	r.Optional = "Return target nonland permanent an opponent controls to its owner's hand?"
	return r.Apply(ctx)
})

var dreamEaterBounceBody = game.ReflexiveBody("dream-eater/bounce",
	effects.SimpleBody(func(g *game.Game, item *game.StackItem) error {
		ctx := effects.NewContext(g, item)
		for _, t := range ctx.LegalTargets() {
			return effects.BounceToHand{Target: t.ID}.Apply(ctx)
		}
		return nil
	}),
	effects.ConstTargets(func() *game.TargetSpec {
		return effects.TargetPermanent("target nonland permanent an opponent controls", effects.Nonland(), effects.OpponentControls())
	}))
