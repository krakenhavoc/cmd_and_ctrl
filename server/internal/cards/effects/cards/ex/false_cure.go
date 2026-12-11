package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// False Cure — Instant {B}{B} (Onslaught):
//
//	"Until end of turn, whenever a player gains life, that player loses 2
//	 life for each 1 life they gained."
//
// Vizkopa Guildmage's "whenever you gain life this turn" delayed trigger
// (CR 603.7b), widened to every player: it fires on each life-gain event
// and the player who gained loses twice that amount.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "fc4c969d-408c-46d1-8dba-fabecc2c30ce",
		Name:         "False Cure",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.DelayedOnEvent{
				Label:     "False Cure — that player loses 2 life for each 1 life they gained",
				On:        []game.EventKind{game.EventChangeLife},
				Condition: falseCureGainCondition,
				Body:      falseCureLoseBody,
				Repeats:   true,
			}.Apply(ctx)
		},
	})
}

var (
	falseCureGainCondition = game.DelayedCondition("s82-old-d043/false-cure-a-player-gains-life",
		func(ev game.Event, _ *game.DelayedTrigger, _ *game.Game, _ game.EffectParams) bool {
			return ev.Kind == game.EventChangeLife && ev.Amount > 0
		})
	falseCureLoseBody = game.SimpleDelayedBody("s82-old-d043/false-cure-lose-twice",
		func(g *game.Game, item *game.StackItem) error {
			if item.Trigger == nil {
				return nil
			}
			ev := item.Trigger.Event
			return g.ChangePlayerLifeForEffect(item.SourceCardID, ev.Target, -2*ev.Amount)
		})
)
