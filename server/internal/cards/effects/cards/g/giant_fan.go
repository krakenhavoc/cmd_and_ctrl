package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Giant Fan — Artifact {4} (Unglued, S82 gap8 g024, seam S8-12, #6479):
//
//	"{2}, {T}: Move a counter from one permanent onto another. If the second
//	 permanent refers to any kind of counter, the moved counter becomes one
//	 of those counters. Otherwise, it becomes a +1/+1 counter."
//
// MoveACounterBecomingAKindItRefersTo: nothing is targeted; the controller
// chooses the two permanents and the kind as the ability resolves (CR
// 122.5). "Refers to" reads the second permanent's oracle text (S8-12's
// counter kinds, reminder text included), through its oracle ID, so a copy
// refers to what its original does.
//
// No simplification.
var giantFanMove = effects.MoveACounterBecomingAKindItRefersTo("Giant Fan",
	"choose-cards/s82-gap8-giant-fan-from", "choose-cards/s82-gap8-giant-fan-onto",
	"option-pick/s82-gap8-giant-fan-kind", "option-pick/s82-gap8-giant-fan-becomes")

func init() {
	effects.Register(effects.Spec{
		OracleID:     "5e91120b-3375-44bb-8e6b-6dc05082eb41",
		Name:         "Giant Fan",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}, {T}: Move a counter from one permanent onto another. If the second permanent refers to any kind of counter, the moved counter becomes one of those counters. Otherwise, it becomes a +1/+1 counter.",
			Purpose: game.Purpose{Answers: game.AnswerPump},
			Cost:    effects.Plus(effects.ManaCost("{2}"), effects.TapCost()),
			Effect:  giantFanMove,
		}},
	})
}
