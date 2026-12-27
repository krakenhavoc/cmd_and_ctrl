package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Embolden — Instant {2}{W} (Odyssey, S82 gap batch d013, #5613):
//
//	"Prevent the next 4 damage that would be dealt this turn to any number of
//	 targets, divided as you choose.
//	 Flashback {1}{W}"
//
// Remedy's divided prevention with a total of 4 and Earth Rift's graveyard
// cast. The division is announced with the targets (CR 601.2d); each target
// still legal as it resolves gets a shield for its share (CR 615.7), and one
// that has gone takes no share, which is not moved to another (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "9904873c-7669-4485-b380-f28ff529b45c",
		Name:             "Embolden",
		Purpose:          game.Purpose{EmptyWhen: game.EmptyWithoutTargets, Answers: game.AnswerPrevent},
		Completeness:     effects.CompletenessFull,
		Targets:          effects.TargetAny().WithCount(0, 0).Dividing(effects.Divide(4)),
		CastableZones:    []game.ZoneKind{game.ZoneGraveyard},
		AlternativeCosts: []game.AlternativeCost{effects.Flashback("{1}{W}")},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.RprB04PreventDividedDamage("Embolden — prevent the next damage this turn")(ctx.Game, item)
		},
	})
}
