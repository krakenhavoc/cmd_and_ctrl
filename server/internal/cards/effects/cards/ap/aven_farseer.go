package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Aven Farseer — Creature — Bird Soldier {1}{W}, 1/1 (Scourge, S82 older-set
// gap d025, #5608):
//
//	"Flying
//	 Whenever a permanent is turned face up, put a +1/+1 counter on this
//	 creature."
//
// Aphetto Runecaster's watch on any permanent turned face up, putting a
// counter on the Farseer as it resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "4591e1e5-5cac-4812-80e0-67c1237862d3",
		Name:            "Aven Farseer",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventTurnedFaceUp, effects.OldD025APermanentWasTurnedFaceUp,
				"Aven Farseer — put a +1/+1 counter on this creature",
				effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1})),
		},
	})
}
