package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Moment's Peace — Instant {1}{G} (Secret Lair Drop):
//
//	"Prevent all combat damage that would be dealt this turn.
//	 Flashback {2}{G} (You may cast this card from your graveyard for its flashback
//	 cost. Then exile it.)"
//
// Angelsong's Fog (a CR 615.1 prevention effect for the rest of the turn) with the
// shared Flashback alternative cost (CR 702.34): cast from the graveyard it goes to
// exile instead of anywhere else once it has resolved or been countered.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "b6d22228-a45e-4296-9ae2-1649e04b1c53",
		Name:             "Moment's Peace",
		Purpose:          game.Purpose{Answers: game.AnswerPrevent, PreventsOnlyCombatDamage: true},
		Completeness:     effects.CompletenessFull,
		CastableZones:    []game.ZoneKind{game.ZoneGraveyard},
		AlternativeCosts: []game.AlternativeCost{effects.Flashback("{2}{G}")},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.PreventAllCombatDamageThisTurn{Label: "Moment's Peace: prevent combat damage"}.Apply(ctx)
		},
	})
}
