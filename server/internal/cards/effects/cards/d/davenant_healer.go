package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// D'Avenant Healer — Creature — Human Cleric Archer {1}{W}{W}, 1/2 (Time
// Spiral, S82 OLD gap batch d094, #5596):
//
//	"{T}: This creature deals 1 damage to target attacking or blocking
//	 creature.
//	 {T}: Prevent the next 1 damage that would be dealt to any target this
//	 turn."
//
// D'Avenant Archer's ping and Amulet of Kroog's one-point shield, each its own
// tap ability: both need the Healer untapped and out of summoning sickness
// (CR 302.6), and activating one taps it for the other.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "91770dc7-3de3-458f-a240-6540455fe05f",
		Name:         "D'Avenant Healer",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{T}: This creature deals 1 damage to target attacking or blocking creature.",
				Purpose: effects.ForTargets(effects.DamageToTarget(0, 1)),
				Cost:    effects.TapCost(),
				Targets: effects.TargetCreature("target attacking or blocking creature", effects.AttackingOrBlocking()),
				Effect:  effects.SourceDealsDamageToEachLegalTarget(1),
			},
			{
				Label:   "{T}: Prevent the next 1 damage that would be dealt to any target this turn.",
				Purpose: game.Purpose{Answers: game.AnswerPrevent},
				Cost:    effects.TapCost(),
				Targets: effects.TargetAny(),
				Effect:  effects.PreventNextOneDamageToTheTarget("D'Avenant Healer"),
			},
		},
	})
}
