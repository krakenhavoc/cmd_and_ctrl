package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Cytoplast Root-Kin — Creature — Elemental Mutant {2}{G}{G}, 0/0 (Dissension,
// S82 OLD gap d070, #5598):
//
//	"Graft 4 (This creature enters with four +1/+1 counters on it. Whenever
//	 another creature enters, you may move a +1/+1 counter from this creature
//	 onto it.)
//	 When this creature enters, put a +1/+1 counter on each other creature you
//	 control with a +1/+1 counter on it.
//	 {2}: Move a +1/+1 counter from target creature you control onto this
//	 creature."
//
// Graft is DisGraft (Cytoplast Manipulator's entry replacement plus the graft
// trigger, CR 702.58a). The ETB trigger and the move are OldD070 helpers.
//
// No simplification.
func init() {
	const name = "Cytoplast Root-Kin"
	replacements, triggered := effects.DisGraft(name, 4)
	triggered = append(triggered, effects.WhenThisEnters(name+" — put a +1/+1 counter on each other creature you control with a +1/+1 counter on it",
		effects.OldD070PutACounterOnEachOtherCreatureWithOne))
	effects.Register(effects.Spec{
		OracleID:     "c9ed4397-e7b7-469c-94e3-8fc70d88664f",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Replacements: replacements,
		Triggered:    triggered,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}: Move a +1/+1 counter from target creature you control onto this creature.",
			Purpose: game.Purpose{Answers: game.AnswerPump},
			Cost:    effects.ManaCost("{2}"),
			Targets: effects.TargetCreature("target creature you control", effects.YouControl()),
			Effect:  effects.OldD070MoveAPlusOneCounterFromTargetOntoThis,
		}},
	})
}
