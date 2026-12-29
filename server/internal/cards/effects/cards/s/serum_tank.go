package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Serum Tank — Artifact {3} (Mirrodin, #5606):
//
//	"Whenever this artifact or another artifact enters, put a charge counter
//	 on this artifact.
//	 {3}, {T}, Remove a charge counter from this artifact: Draw a card."
//
// One trigger over every artifact that enters, whoever controls it, itself
// included (an artifact is read on its post-layer types as it enters). The
// counter goes on the Tank only if it is still on the battlefield as the
// trigger resolves. The draw ability pays a charge counter as part of its
// cost, so it cannot be activated with none.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "62a3f892-11cf-4064-8186-381ae0f9aa23",
		Name:         "Serum Tank",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WithEntryArtifact(effects.On(game.EventETB, func(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
				c, ok := g.LookupCardForEffect(ev.CardID)
				return ok && c.IsArtifact()
			}, "Serum Tank — put a charge counter on this artifact",
				effects.Do(effects.CounterOnThis{Kind: game.CounterCharge, N: 1})), false),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}, {T}, Remove a charge counter from this artifact: Draw a card.",
			Purpose: game.Purpose{Draws: 1, Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.Plus(effects.ManaCost("{3}"), effects.TapCost()), effects.RemoveCountersFromThis(game.CounterCharge, 1)),
			Effect:  effects.Do(effects.DrawCards{N: 1}),
		}},
	})
}
