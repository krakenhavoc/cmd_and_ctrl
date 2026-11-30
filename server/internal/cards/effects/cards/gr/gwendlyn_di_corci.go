package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Gwendlyn Di Corci — Legendary Creature — Human Rogue {U}{B}{B}{R}, 3/5
// (Legends, S82 OLD b866, #5639):
//
//	"{T}: Target player discards a card at random. Activate only during your
//	 turn."
//
// The discard is random (CR 701.9b), not a choice, and the target is
// re-checked at resolution. The timing is an activation condition (CR 602.5b)
// read by the view and the legal enumerator alike. A tap ability, so summoning
// sickness applies.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "de44e7c8-01f9-44f9-9716-9e8a5b82b1ff",
		Name:         "Gwendlyn Di Corci",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:     "{T}: Target player discards a card at random. Activate only during your turn.",
			Purpose:   game.Purpose{Answers: game.AnswerRestrict},
			Cost:      effects.TapCost(),
			Targets:   effects.TargetPlayer("target player"),
			Condition: effects.DuringYourTurn(),
			Effect:    effects.OldB866TargetPlayerDiscardsAtRandom,
		}},
	})
}
