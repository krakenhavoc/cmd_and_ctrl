package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// We Hope You Like Squirrels — Plane — Secret Lair (Secret Lair planes,
// GAP7 seam S7-02, #6479):
//
//	"At the beginning of each player's upkeep and whenever a player casts
//	 a spell, that player creates a 1/1 green Squirrel creature token.
//	 Whenever chaos ensues, put a +1/+1 counter on each Squirrel you
//	 control."
//
// A plane (ADR 0216 slice 4). The first ability is one ability with two
// trigger conditions, any player's upkeep and any player's cast; "that
// player" is the event's actor (the upkeep's active player, the caster).
// The planar controller controls the ability; the token is the other
// player's. "You" on the chaos ability is the planar controller.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7aac9628-f112-4840-91b4-7bb5cd896685",
		Name:         "We Hope You Like Squirrels",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.OnAny([]game.EventKind{game.EventBeginUpkeep, game.EventCast}, effects.AnyPlayer,
				"We Hope You Like Squirrels — that player creates a 1/1 green Squirrel creature token",
				effects.TriggeringPlayerCreates(effects.TokenCard("1/1 green Squirrel"), 1)),
			effects.WheneverChaosEnsues("We Hope You Like Squirrels — put a +1/+1 counter on each Squirrel you control",
				effects.Do(effects.PutCounterOnEachMatching{Match: effects.And(effects.Subtype("Squirrel"), effects.YouControl()), Kind: game.CounterPlusOne, N: 1})),
		},
	})
}
