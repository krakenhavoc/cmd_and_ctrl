package cardsp

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Power Level Analyzer — Artifact Creature {3} 0/0 (Unknown Event,
// S8-21):
//
//	"As Power Level Analyzer enters the battlefield, you and target
//	 opponent each secretly choose a number between 1 and 10, then
//	 reveal. Power Level Analyzer enters with a number of +1/+1 counters
//	 equal to the distance between the two numbers. If both players
//	 chose the same number, put seven +1/+1 counters on Power Level
//	 Analyzer instead."
//
// As it enters (CR 614.12) its controller chooses the opponent from those
// the Analyzer could target (hexproof, shroud and table-wide bars
// honoured, effects.TargetableOpponents).
// A secret choice round then asks the controller and that opponent for a
// number from 1 to 10 each, neither seeing the other's, and reveals both
// together. The Analyzer gets |a − b| +1/+1 counters, or seven when they
// match. With no opponent it could target, nobody chooses and it gets no
// counters. The prompts are asked from the AsEnters hook, the as-enters
// family's declared window (see Six-y Beast): they hold the resolution
// that put it there, so no state-based action sees a 0/0 first.
//
// A bot picks 1 for itself and 10 against it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "13e13155-93b1-49ee-9f18-4dd0d2b3dd06",
		Name:         "Power Level Analyzer",
		Completeness: effects.CompletenessFull,
		AsEnters: func(card *game.Card, ctx *effects.Context) error {
			sctx := effects.AsEntersStandIn(ctx.Game, card)
			only := effects.TargetableOpponents(sctx, card.Controller, card)
			if len(only) == 0 {
				return nil
			}
			return effects.ChoosePlayer{
				Only:     only,
				Question: "Power Level Analyzer — choose target opponent",
				ThenKey:  powerLevelAnalyzerOpponent,
			}.Apply(sctx)
		},
	})
}

// powerLevelAnalyzerOpponent starts the round. An on-disk key.
var powerLevelAnalyzerOpponent = effects.ChoosePlayerThen("option-pick/power-level-analyzer-opponent", func(ctx *effects.Context, opp uuid.UUID, _ []uuid.UUID) error {
	if opp == uuid.Nil {
		return nil
	}
	return effects.SecretChoices{
		Question: "Power Level Analyzer",
		Asks: []game.VoteAsk{
			effects.SecretNumberAsk(ctx.Controller(), "Power Level Analyzer — secretly choose a number between 1 and 10", 1, 10, 1),
			effects.SecretNumberAsk(opp, "Power Level Analyzer — secretly choose a number between 1 and 10 (it gets counters equal to the distance between the two numbers, or seven if they match)", 1, 10, 10),
		},
		Then: powerLevelAnalyzerRevealed,
	}.Apply(ctx)
})

// powerLevelAnalyzerRevealed puts the counters. An on-disk key.
var powerLevelAnalyzerRevealed = effects.VoteResultThen("secret/power-level-analyzer", func(ctx *effects.Context, r game.VoteResult) error {
	a, okA := effects.SecretNumberAnswer(r, 0)
	b, okB := effects.SecretNumberAnswer(r, 1)
	if !okA || !okB || !effects.SourceIsStillThisPermanent(ctx.Game, ctx.Item) {
		return nil
	}
	n := a - b
	if n < 0 {
		n = -n
	}
	if a == b {
		n = 7
	}
	if n == 0 {
		return nil
	}
	return ctx.Game.AddCounterByForEffect(ctx.Controller(), ctx.Source(), game.CounterPlusOne, n)
})
