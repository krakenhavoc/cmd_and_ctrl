package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Incubob — Sorcery {1}{B} (Unknown Event, S82 gap7 f171, #6479):
//
//	"Incubate Dark Confidant 1. (Create an Incubator Dark Confidant token
//	 with a +1/+1 counter on it and "{2}: Transform this artifact." It
//	 transforms into Dark Confidant, except it's also a Phyrexian.)
//	 Flashback {3}{B}, Pay 3 life."
//
// Incubate (CR 701.53a) with a named back face: the Incubator is the
// ordinary one, front up, entering with one +1/+1 counter through the
// creation's entry clause, and its back face is Dark Confidant as a
// Phyrexian, upkeep trigger and all (IncubatorDarkConfidantToken). Turned
// over with its counter it is a 3/2.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "eacb0f82-87ea-4f7c-9c06-6d7a96f7435b",
		Name:             "Incubob",
		Completeness:     effects.CompletenessFull,
		Purpose:          game.Purpose{Answers: game.AnswerValue},
		CastableZones:    []game.ZoneKind{game.ZoneGraveyard},
		AlternativeCosts: []game.AlternativeCost{effects.TorB1FlashbackPayingLife("{3}{B}", 3)},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			_, err := ctx.Game.CreateTokensForEffect(item.Controller, effects.RuleDefinedToken(effects.IncubatorDarkConfidantToken()), 1,
				game.TokenEntryOptions{Counters: map[string]int{"+1/+1": 1}})
			return err
		},
	})
}
