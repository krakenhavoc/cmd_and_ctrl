package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Raccoon — Creature — Raccoon {G}, 1/2 (Unknown Event, S82 gap7 f067, #6479):
//
//	"You may forage during your turn. (To forage, exile three cards from your
//	 graveyard or sacrifice a Food. You can do this as many times as you want.
//	 There's no benefit, really, but this l'il guy sure appreciates it. He'd
//	 probably like it if you drew him, too.)"
//
// A permission to pay a forage (CR 701.61a) on your own turn, any number of times,
// for no effect of its own: an activated ability whose only cost is Forage(),
// restricted to its controller's turn. Paying it emits EventForage, so "whenever
// you forage" payoffs see it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e4811593-e061-46b0-b9fe-8a7c239cfabc",
		Name:         "Raccoon",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:     "You may forage during your turn.",
			Purpose:   game.Purpose{Answers: game.AnswerValue},
			Cost:      effects.Forage(),
			Condition: effects.DuringYourTurn(),
			Effect:    func(*game.Game, *game.StackItem) error { return nil },
		}},
	})
}
