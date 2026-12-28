package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Two by Four — Instant {1}{U} (Mystery Booster 2 playtest, #5465):
//
//	"Choose one or both —
//	 • Put a base power 4 counter on target creature.
//	 • Put a base toughness 4 counter on target creature."
//
// A base power 4 counter sets the creature's base power to 4 in layer 7b
// at the moment it is put on, overriding earlier sets and overridden by
// later ones (the card's rulings; game/base_pt_counters.go). Pumps and
// +1/+1 counters still apply on top. Each bullet has its own target, which
// may be the same creature.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "cf526a2c-e0db-43f6-b237-9b19e2ad4ff3",
		Name:         "Two by Four",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerPump | game.AnswerRemove},
		Modes: effects.ChooseN("Choose one or both", 1, 2,
			effects.ModeDoing("Put a base power 4 counter on target creature.",
				effects.Beneficial(effects.TargetCreature("target creature")),
				effects.CounterOnTheModesTarget(game.BasePowerCounter(4))),
			effects.ModeDoing("Put a base toughness 4 counter on target creature.",
				effects.Beneficial(effects.TargetCreature("target creature")),
				effects.CounterOnTheModesTarget(game.BaseToughnessCounter(4))),
		),
	})
}
