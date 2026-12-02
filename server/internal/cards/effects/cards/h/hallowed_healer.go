package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Hallowed Healer — Creature — Human Cleric {2}{W}, 1/1 (Odyssey, S82 gap
// batch d014, #5613):
//
//	"{T}: Prevent the next 2 damage that would be dealt to any target this
//	 turn.
//	 Threshold — {T}: Prevent the next 4 damage that would be dealt to any
//	 target this turn. Activate only if there are seven or more cards in your
//	 graveyard."
//
// Pearl Shard's one-use shield on the target until end of turn (CR 615.7),
// twice: two rows, the second gated by threshold as an activation condition
// (CR 602.5b) at seven cards. Both tap the Healer, so only one can be used a
// turn.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b92f6adb-64c6-4692-af9d-af4241203722",
		Name:         "Hallowed Healer",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{T}: Prevent the next 2 damage that would be dealt to any target this turn.",
				Purpose: game.Purpose{Answers: game.AnswerPrevent},
				Cost:    effects.TapCost(),
				Targets: effects.TargetAny(),
				Effect:  effects.PreventNextDamageToTheTarget("Hallowed Healer", 2),
			},
			{
				Label:     "Threshold — {T}: Prevent the next 4 damage that would be dealt to any target this turn. Activate only if there are seven or more cards in your graveyard.",
				Purpose:   game.Purpose{Answers: game.AnswerPrevent},
				Cost:      effects.TapCost(),
				Condition: effects.GraveyardAtLeast(7, nil),
				Targets:   effects.TargetAny(),
				Effect:    effects.PreventNextDamageToTheTarget("Hallowed Healer", 4),
			},
		},
	})
}
