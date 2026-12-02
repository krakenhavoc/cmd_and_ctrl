package cardsp

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Petals of Insight — Sorcery — Arcane {4}{U} (Champions of Kamigawa, S82 OLD gap
// batch d116, #5603):
//
//	"Look at the top three cards of your library. You may put those cards on the
//	 bottom of your library in any order. If you do, return Petals of Insight to its
//	 owner's hand. Otherwise, draw three cards."
//
// A look (CR 701.20), so only you see the three; the yes/no is asked as the spell
// resolves. On a yes the spell is marked to go to its owner's hand instead of its
// graveyard as its resolution ends (Pulse of the Grid's exit,
// MarkResolvingSpellReturnsToHandForEffect), then the cards that are still on top go
// to the bottom in the order you choose. On a no you draw three cards, taking the
// same three cards you looked at.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1eb88d87-e024-47fe-bd63-0eac69c106f6",
		Name:         "Petals of Insight",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 3, Answers: game.AnswerValue},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			player := ctx.Controller()
			looked := ctx.Game.LookAtTopOfLibraryForEffect(player, 3)
			return effects.MayChoice{
				Player:   player,
				Question: "Petals of Insight — put those cards on the bottom of your library in any order? (If you do, return it to your hand; otherwise draw three cards.)",
				YesLabel: "Put them on the bottom and return Petals of Insight",
				NoLabel:  "Draw three cards",
				Then:     petalsOfInsightAnswer,
				Carry:    looked,
			}.Apply(ctx)
		},
	})
}

// petalsOfInsightAnswer is the answer to the "may": a yes returns the spell to hand
// and orders what is still on top onto the bottom; a no draws three. An on-disk
// key: never renamed, never reused.
var petalsOfInsightAnswer = effects.MayYesNo("confirm/s82-gap5-d116-petals-of-insight",
	func(ctx *effects.Context, r game.ConfirmAnswer) error {
		ctx.Game.MarkResolvingSpellReturnsToHandForEffect(ctx.Source())
		rest := effects.CardsStillInALibrary(ctx.Game, append([]uuid.UUID(nil), r.Carry...))
		if len(rest) == 0 {
			return nil
		}
		return effects.TakeRestOnBottomInAnyOrder(ctx.Game, effects.TakeFromLibraryResult{Player: r.Chooser, Source: r.Source, Rest: rest})
	},
	func(ctx *effects.Context, _ game.ConfirmAnswer) error {
		return effects.DrawCards{Player: ctx.Controller(), N: 3}.Apply(ctx)
	})
