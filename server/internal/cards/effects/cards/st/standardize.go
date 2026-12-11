package cardsst

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Standardize — Instant {U}{U} (Onslaught, S82, #5610):
//
//	"Choose a creature type other than Wall. Each creature becomes that type
//	 until end of turn."
//
// Unnatural Selection's prompt (the type is named as the spell resolves, Wall
// refused) over every creature on the battlefield as the type is named
// (CR 611.2c): each is set to that creature type (CR 205.1a; the card types
// stay) until end of turn.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2d4e0e0f-7167-40a4-ad76-2d5b45223eaa",
		Name:         "Standardize",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			ctx.Game.QueueCreatureTypeChoiceThenForEffect(game.CreatureTypePrompt{
				Chooser:  item.Controller,
				Source:   item.SourceCardID,
				Question: "Standardize — choose a creature type other than Wall",
				Except:   []string{"Wall"},
				ThenTail: ctx.ItemTail(standardizeTypeChosen),
			})
			return nil
		},
	})
}

// standardizeTypeChosen makes every creature the chosen type until end of
// turn. An on-disk key: never renamed, never reused.
var standardizeTypeChosen = effects.CreatureTypeChosen("then/s82-old-d052-standardize-type-chosen", func(ctx *effects.Context, t string, _ game.TailOutcome) error {
	return effects.UntilEndOfTurn(ctx, uuid.Nil, effects.Creature(), "Standardize — each creature becomes a "+t+" until end of turn",
		game.SetCreatureTypesMod(t))
})
