package cardsw

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Where We're Going... — Instant {U} (Unknown Event, S82 gap7 f080, #6479):
//
//	"Put a flying counter on target creature or Vehicle.
//	 Draw a card."
//
// A Vehicle is a legal target whether or not it is crewed; the flying counter
// grants flying whenever the permanent is a creature (CR 122.1b). With its one
// target gone at resolution the spell does not resolve, so neither the counter
// nor the draw happens (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "bbb4643a-4bc6-4860-95e5-6f69cd1aebbe",
		Name:         "Where We're Going...",
		Completeness: effects.CompletenessFull,
		Targets: effects.Beneficial(effects.TargetPermanent("target creature or Vehicle", effects.Or(effects.Creature(),
			func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return c.HasSubtype("Vehicle") }))),
		Purpose: game.Purpose{Draws: 1, Answers: game.AnswerCombatGrant},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			for _, t := range item.Targets {
				if t.Kind != game.TargetCard || !ctx.IsTargetLegal(t) {
					continue
				}
				if err := (effects.AddCounter{Target: t.ID, Kind: game.CounterFlying, N: 1}).Apply(ctx); err != nil {
					return err
				}
			}
			return effects.DrawCards{Player: ctx.Controller(), N: 1}.Apply(ctx)
		},
	})
}
