package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Everythingamajig — Artifact {5} (Unfinity, the counters version; S82 gap8
// g024, seam S8-12, #6479):
//
//	"{2}, {T}: Move a counter from one permanent onto another. If the second
//	 permanent refers to any kind of counter, the moved counter becomes one
//	 of those counters. Otherwise, it becomes a +1/+1 counter.
//	 {3}, {T}: Put a +1/+1 counter on target creature.
//	 {4}, {T}: Proliferate."
//
// The first ability is Giant Fan's (MoveACounterBecomingAKindItRefersTo,
// with its own prompt keys). The others are Dragon Blood's and Karn's
// Bastion's.
//
// No simplification.
var everythingamajigMove = effects.MoveACounterBecomingAKindItRefersTo("Everythingamajig",
	"choose-cards/s82-gap8-everythingamajig-from", "choose-cards/s82-gap8-everythingamajig-onto",
	"option-pick/s82-gap8-everythingamajig-kind", "option-pick/s82-gap8-everythingamajig-becomes")

func init() {
	effects.Register(effects.Spec{
		OracleID:     "41beff6c-1496-4d74-a5d6-0459c2704072",
		Name:         "Everythingamajig",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{2}, {T}: Move a counter from one permanent onto another. If the second permanent refers to any kind of counter, the moved counter becomes one of those counters. Otherwise, it becomes a +1/+1 counter.",
				Purpose: game.Purpose{Answers: game.AnswerPump},
				Cost:    effects.Plus(effects.ManaCost("{2}"), effects.TapCost()),
				Effect:  everythingamajigMove,
			},
			{
				Label:   "{3}, {T}: Put a +1/+1 counter on target creature.",
				Purpose: game.Purpose{Answers: game.AnswerPump},
				Cost:    effects.Plus(effects.ManaCost("{3}"), effects.TapCost()),
				Targets: effects.TargetCreature("target creature"),
				Effect:  effects.PlusOneCounterOnTheTarget,
			},
			{
				Label:   "{4}, {T}: Proliferate.",
				Purpose: game.Purpose{Answers: game.AnswerPump},
				Cost:    effects.Plus(effects.ManaCost("{4}"), effects.TapCost()),
				Effect: func(g *game.Game, item *game.StackItem) error {
					return effects.Proliferate{}.Apply(effects.NewContext(g, item))
				},
			},
		},
	})
}
