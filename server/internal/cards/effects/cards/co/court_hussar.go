package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Court Hussar — Creature — Vedalken Knight {2}{U}, 1/3 (Commander 2011, S82 OLD
// gap batch c018, #5574):
//
//	"Vigilance
//	 When this creature enters, look at the top three cards of your library,
//	 then put one of them into your hand and the rest on the bottom of your
//	 library in any order.
//	 When this creature enters, sacrifice it unless {W} was spent to cast it."
//
// Two separate enters abilities, ordered by their controller (CR 603.3b).
// The look is Flash of Insight's look-and-take of three, and the sacrifice is
// Azorius Herald's (DisSacrificeUnlessSpent over what paid for the spell this
// permanent was, CR 400.7d, so a Hussar put onto the battlefield without being
// cast is sacrificed too). The auto-tapper is asked to spend {W} (WantsColors),
// an ordering and never a filter.
//
// No simplification.
func init() {
	const name = "Court Hussar"
	effects.Register(effects.Spec{
		OracleID:        "74fedfc4-3eb7-4845-9d3e-9d5243a0062a",
		Name:            name,
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"vigilance"},
		ReadsManaSpent:  game.ReadsOwnPayment,
		WantsColors:     []string{"W"},
		Purpose:         game.Purpose{Answers: game.AnswerValue},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters(name+" — look at the top three cards of your library, put one into your hand and the rest on the bottom in any order",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return effects.TakeFromLibraryToHand{
						Player: ctx.Controller(),
						Cards:  g.LookAtTopOfLibraryForEffect(ctx.Controller(), 3),
						Max:    1,
						Label:  name + " — put one of them into your hand",
						Key:    effects.TakeRestBottomAny,
					}.Apply(ctx)
				}),
			effects.DisSacrificeUnlessSpent(name, "W"),
		},
	})
}
