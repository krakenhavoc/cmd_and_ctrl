package cardssh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Shelkin Brownie — Creature — Ouphe {1}{G}, 1/1 (Legends, S82 OLD b865, #5639):
//
//	"{T}: Target creature loses all "bands with other" abilities until end of
//	 turn."
//
// Every "bands with other ..." token on the target is removed in layer 6 for
// the turn (RemoveKeywordPrefixesMod, game/bands_with_other.go); plain banding
// stays.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "507ce455-bd02-49f9-bf64-4b2d21ffe0ea",
		Name:         "Shelkin Brownie",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Target creature loses all \"bands with other\" abilities until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerRestrict},
			Cost:    effects.TapCost(),
			Targets: effects.TargetCreature("target creature"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				target := effects.FirstLegalBattlefieldTarget(ctx)
				if target == uuid.Nil {
					return nil
				}
				return effects.UntilEndOfTurn(ctx, target, nil, "Shelkin Brownie — loses all \"bands with other\" abilities",
					game.RemoveKeywordPrefixesMod(game.KeywordBandsWithOtherPrefix))
			},
		}},
	})
}
