package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wandering Mage — Creature — Human Cleric Wizard {W}{U}{B}, 0/3 (Alliances, #5634):
//
//	"{W}, Pay 1 life: Prevent the next 2 damage that would be dealt to target
//	 creature this turn.
//	 {U}: Prevent the next 1 damage that would be dealt to target Cleric or
//	 Wizard creature this turn.
//	 {B}, Put a -1/-1 counter on a creature you control: Prevent the next 2
//	 damage that would be dealt to target player or planeswalker this turn."
//
// Three prevention shields (CR 615.7), each charged to its one target. The
// third cost is blight 1 (CR 701.68a), as on Hatchet Bully.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ac9c81a1-f444-4051-b309-f1af1b5df12a",
		Name:         "Wandering Mage",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{W}, Pay 1 life: Prevent the next 2 damage that would be dealt to target creature this turn.",
				Purpose: game.Purpose{Answers: game.AnswerPrevent},
				Cost:    effects.Plus(effects.ManaCost("{W}"), effects.PayLife(1)),
				Targets: effects.TargetCreature("target creature"),
				Effect:  effects.PreventNextDamageToTheTarget("Wandering Mage", 2),
			},
			{
				Label:   "{U}: Prevent the next 1 damage that would be dealt to target Cleric or Wizard creature this turn.",
				Purpose: game.Purpose{Answers: game.AnswerPrevent},
				Cost:    effects.ManaCost("{U}"),
				Targets: effects.TargetCreature("target Cleric or Wizard creature", effects.AnySubtype("Cleric", "Wizard")),
				Effect:  effects.PreventNextDamageToTheTarget("Wandering Mage", 1),
			},
			{
				Label:   "{B}, Put a -1/-1 counter on a creature you control: Prevent the next 2 damage that would be dealt to target player or planeswalker this turn.",
				Purpose: game.Purpose{Answers: game.AnswerPrevent},
				Cost:    effects.Plus(effects.ManaCost("{B}"), effects.BlightN(1)),
				Targets: effects.TargetPlayerOrPlaneswalker(),
				Effect:  effects.PreventNextDamageToTheTarget("Wandering Mage", 2),
			},
		},
	})
}
