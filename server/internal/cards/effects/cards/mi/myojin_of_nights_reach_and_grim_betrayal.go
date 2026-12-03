package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Myojin of Night's Reach and Grim Betrayal — Legendary Creature — Spirit
// {5}{B}{B}{B}, 10/4 (Unknown Event playtest, gap7 f064, #6479):
//
//	"Myojin of Night's Reach and Grim Betrayal enters the battlefield with an
//	 indestructible counter on it if you cast it from your hand.
//	 Remove an indestructible counter from Myojin of Night's Reach and Grim
//	 Betrayal: Each opponent discards their hand. Put onto the battlefield under
//	 your control all creature cards in all graveyards that were put there from
//	 anywhere this turn."
//
// Myojin of Grim Betrayal's entry clause and counter cost (the indestructible
// counter is a keyword counter, so the Myojin is indestructible while it has one),
// with Myojin of Night's Reach's discard in front of the return. The discard comes
// first as printed, so the creature cards each opponent discards are among the cards
// put into a graveyard this turn and come back with the rest, together under your
// control (a token is no card).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:                   "46376bc5-a18c-4986-99d7-b3707c516c23",
		Name:                       "Myojin of Night's Reach and Grim Betrayal",
		Completeness:               effects.CompletenessFull,
		EntersWithCountersFromCast: effects.NeoMyojinEntry(),
		Activated: []effects.ActivatedAbility{{
			Label:   "Remove an indestructible counter from Myojin of Night's Reach and Grim Betrayal: Each opponent discards their hand. Put onto the battlefield under your control all creature cards in all graveyards that were put there from anywhere this turn.",
			Cost:    effects.NeoRemoveIndestructible(),
			Purpose: game.Purpose{Answers: game.AnswerMakesBlocker},
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				for _, id := range ctx.Opponents() {
					if _, err := effects.DiscardWholeHand(g, id); err != nil {
						return err
					}
				}
				return effects.ReturnFromGraveyardTogether{
					Targets:    effects.NeoCreatureCardsPutIntoGraveyardsThisTurn(ctx),
					Controller: ctx.Controller(),
				}.Apply(ctx)
			},
		}},
	})
}
