package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Grave Robbers — Creature — Human Rogue {1}{B}{B}, 1/1 (The Dark, S82 OLD
// b863, #5638):
//
//	"{B}, {T}: Exile target artifact card from a graveyard. You gain 2 life."
//
// Shadowfeed's exile of a card in a graveyard, narrowed to an artifact card,
// then the life. A target that is gone or no longer an artifact card in a
// graveyard makes the whole ability do nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6698b059-f1ed-4023-9d44-fbdf39fb159a",
		Name:         "Grave Robbers",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{B}, {T}: Exile target artifact card from a graveyard. You gain 2 life.",
			Purpose: game.Purpose{Answers: game.AnswerRemove},
			Cost:    effects.Plus(effects.ManaCost("{B}"), effects.TapCost()),
			Targets: effects.TargetCardInGraveyard("target artifact card from a graveyard", effects.Artifact()),
			Effect: effects.Do(
				effects.Instruction(func(ctx *effects.Context) error { return effects.ExileTargetCards(ctx.Game, ctx.Item) }),
				effects.GainLife{Amount: 2},
			),
		}},
	})
}
