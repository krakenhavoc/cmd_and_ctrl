package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Citanul Druid — Creature — Human Druid {1}{G}, 1/1 (Antiquities, S82 OLD b886, #5640):
//
//	"Whenever an opponent casts an artifact spell, put a +1/+1 counter on this creature."
//
// One trigger per artifact spell an opponent casts; the spell's type is read as it is cast, and the
// counter goes on the Druid only while it is still that permanent.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0d292575-c4ff-427a-953a-abc89e40caa6",
		Name:         "Citanul Druid",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, effects.AnOpponentCast(effects.Artifact()), "Citanul Druid — put a +1/+1 counter on this creature",
				effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1})),
		},
	})
}
